# Modelo de datos: Presupuestos

**Fecha**: 2026-12-17, alineado el 2026-12-27 con 006/007 aprobados, precisado el 2026-12-28 tras revisión · **Estado**: aprobado el 2026-12-28; incorpora respuestas P-1 B, P-2 A, P-3 B, P-4 A y P-5 A. 006/007 quedaron aprobados el 2026-12-19; el conjunto 005 se aprobó el 2026-12-28. Las notas del 2026-12-28 sobre la implementación del PR #155 (§3.1, §3.2, §3.7, §8) registran lo que hizo el código; la recodificación de borradores (§6, §7) es parte de DD-16/ADR-048, aprobados el 2026-12-28.
DDL conceptual, no migraciones ejecutables. Tipos HTTP canónicos en [contracts/openapi.yaml](contracts/openapi.yaml); reglas de cálculo en plan §6. Desde el PR #155 (fase 1, migración `db/migrations/00017_quotes.sql`, que la revisión pide renumerar al siguiente número libre) existen app.quote_counters, app.quotes y app.quote_commands; el resto de las tablas llega con las migraciones de las fases que las escriben. Esquema app, UTC para instantes; date y zona copiada para vigencia comercial.

## 1. Diagrama ER

```mermaid
erDiagram
    Tenant ||--|| QuoteCounter : numera
    Tenant ||--o{ Quote : posee
    Project ||--o{ Quote : contiene
    Quote ||--o{ QuoteItem : copia
    CatalogItem o|--o{ QuoteItem : origen
    Quote ||--o{ QuotePaymentTerm : propone
    Quote o|--o{ Quote : duplicado_de
    Quote ||--o| QuoteDocument : emite
    QuoteDocument ||--|| QuoteLink : comparte
    Quote ||--o{ QuoteEvent : conserva
    Quote ||--o{ QuoteCommand : reconoce
    QuoteDocument ||--o{ QuoteApproval : registra
    Project ||--o{ QuoteApproval : fuente
    QuoteApproval ||--|| Operation : "owner quote de 006"
    Operation ||--o| OperationVoid : "tombstone de 006"
    Operation ||--|| ProjectFinancialSource : "approved_quote de 007"
    ProjectFinancialSource }o--|| QuoteDocument : "documento aprobado"
    Project ||--o{ PaymentSchedule : "acuerdo de 004"
    PaymentSchedule ||--o{ PaymentScheduleItem : "cuotas de 004"
```

Operation y OperationVoid son de 006 y ProjectFinancialSource (con su LedgerEntry) de 007, según sus diseños aprobados el 2026-12-19; 005 no los crea ni los escribe: 007 los construye con el mandato tipado de quote dentro de la tx de 005 (plan DD-13). La operación de una aprobación tiene owner quote y kind quote_approval, sin CashMovement. PaymentSchedule y sus items son de 004, no se crean desde 005. PartyRole customer sigue perteneciendo a 003 y el customer_id del proyecto es su referencia viva; QuoteDocument congela solo los datos de contacto que muestra el PDF.

## 2. Convenciones compartidas y límites propuestos

- Cada tabla de negocio lleva tenant_id uuid NOT NULL. IDs de recursos UUIDv7; número comercial int64 independiente y propio por tenant.
- Dinero <nombre>_cents bigint y <nombre>_currency text, CHECK 0..9007199254740991 y ARS/USD. Si opcional, ambos nulos o ambos presentes. La moneda de cada ítem/total coincide con la de quote; no numeric/money/float.
- Cantidad/medidas entero escalado a centésimas (1→100), rango 1..100000000 (0,01..1.000.000,00). API decimal string positivo con hasta 2 lugares; no decimal binario. No confundir escala de cantidad con centavos de dinero; los porcentajes conservan basis_points 0..10000.
- revision int64 entre 1 y MAX_SAFE. Numeración entre 1 y MAX_SAFE; no llenar huecos confirmados ni limitar a cuatro dígitos.
- Textos planos, trim donde corresponde y conteo por runas; rechazar NUL. title 1..120, descripción ítem 1..500, unit_label 1..20 para other, términos/observaciones/motivos≤2000; motivo requerido donde se declara. Hasta 50 ítems, 60 condiciones de pago. Body JSON ≤65.536 bytes UTF-8 reales (incluye estructura/escapes) puede limitar el contenido antes que el número de filas; no promete todos los máximos textuales simultáneos. PDF conserva topes independientes de 15 MiB/100 páginas tras revisar P-3 B, no una página por ítem.
- Fecha de creación/envío UTC; issued_on/valid_until date, document_timezone IANA 1..64 fijada al emitir. valid_until≥issued_on; validez 1..365 días. UI convierte instantes a zona de empresa; la vigencia documental usa su zona congelada.
- created_by/updated_by/closed_by/revoked_by/voided_by apuntan a usuarios de la misma empresa con FK compuesta; se conserva referencia aunque el usuario se desactive. No FK a sesión ni a datos personales mutables.
- Dato personal: nombre/contacto/documento/dirección de empresa/cliente, motivos y textos libres. Sensible comercial: precios/totales/condiciones. Secreto: key de firma fuera de tablas; firmas/URL no se almacenan. Key S3/digest internos no se exponen/loguean.

## 3. Tablas de la entrega autónoma

### 3.1 app.quote_counters

| Columna | Tipo/restricción | Responsabilidad |
|---|---|---|
| tenant_id | uuid PK y FK Tenant | Un contador por empresa. |
| last_number | bigint 0..MAX_SAFE, NOT NULL | Último número confirmado. |

**Implementación del PR #155 (2026-12-28).** La tabla real tiene PK `id` (uuid, default uuidv7) y la unicidad por empresa la da `UNIQUE (tenant_id)` (`quote_counters_tenant_id_key`), con la FK a la empresa y además `created_at`/`updated_at`. Es equivalente a la PK por tenant_id del diseño: una fila por empresa, nunca dos. El motivo, registrado en la migración, es que los barridos genéricos de las pruebas de aislamiento buscan por `id`, igual que en `project_counters`. Los grants de UPDATE son solo de `last_number` y `updated_at`.

Lock NO KEY UPDATE antes de project; alta/duplicación+incremento en la misma tx. Alta concurrente nunca MAX(number)+1. Si falla antes de COMMIT no queda número confirmado consumido; un número ya confirmado nunca se reutiliza aunque termine cancelado. Diseño no fiscal, no garantiza ausencia de huecos. No UPDATE de tenant ni DELETE.

**La fila existe antes de cualquier alta** (plan DD-5, INV-18): la migración de 005 la crea para las empresas existentes y, para una empresa nueva, `EnsureQuoteCounter` la inserta de forma idempotente en una tx corta previa y separada, sin efecto de negocio ni auditoría, sin cambiar migraciones aceptadas anteriores. El comando de alta solo la bloquea y la incrementa después de tomar el Project; nunca la crea. No es fila de espera de una reconciliación: es de toda la empresa.

### 3.2 app.quotes

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id | uuid, PK compuesta (tenant_id,id) | Empresa/UUID público. |
| project_id | uuid NOT NULL, FK compuesta Project | Proyecto dueño; no se mueve entre proyectos. |
| number | bigint 1..MAX_SAFE, UNIQUE tenant/number | Texto API PR-0001, PR-10000. |
| title | text 1..120 | Nombre de la propuesta/alternativa. |
| currency | text ARS/USD NOT NULL | Actual del draft; histórica al emitirse. |
| stored_status | text draft/sent/approved/discarded/cancelled | expired es derivado; nunca enum guardado. |
| revision | bigint 1..MAX_SAFE NOT NULL | Concurrencia del agregado completo. |
| duplicated_from_id | uuid nullable, FK compuesta Quote | Solo trazabilidad. Origen draft/sent/expired/discarded/cancelled o invalidado, intacto; destino siempre draft editable y sin compartir filas/objetos/enlaces. |
| validity_days | integer 1..365 | Copia editable de 002 antes de emisión. |
| terms,observations | text nullable≤2000 | Texto plano propio, no parser de porcentajes. |
| discount_kind | text none/percent/amount | Modalidades excluyentes. |
| discount_basis_points | integer nullable 0..10000 | Solo percent. |
| discount_input_cents | bigint nullable 0..MAX_SAFE | Solo amount, currency implícita y verificada por agregado. |
| vat_kind | text none/rate | Sin IVA distinto de 0 %. |
| vat_basis_points | integer nullable en 0/1050/2100 | Solo rate. |
| subtotal_cents,discount_cents,net_cents,vat_cents,total_cents | bigint 0..MAX_SAFE NOT NULL | Cálculos propios con currency de quote. No saldos financieros. |
| invalidated_at | timestamptz nullable | Irreversible por cambio de moneda de proyecto. |
| invalidation_code | text nullable currency_change | Con invalidated_at, ambos o ninguno. |
| invalidated_by | uuid nullable | Actor autorizado del cambio de 004. |
| created_by,updated_by | uuid NOT NULL FK usuario empresa | Autorías. |
| created_at,updated_at | timestamptz NOT NULL | UTC/microsegundos como convención existente. |

**Implementación del PR #155 (2026-12-28).** La PK real es `id`; `UNIQUE (tenant_id, id)` es el destino de las FK compuestas (equivalente a la PK compuesta del diseño) y `UNIQUE (tenant_id, id, project_id)` es el destino de la FK de quote_commands, que así no puede nombrar un proyecto que no es el del presupuesto. Además existe `quotes_draft_not_invalidated_chk` (un draft nunca está invalidado: se recodifica). Los grants de UPDATE por columna incluyen currency, revision, updated_by y updated_at, que es todo lo que necesita la recodificación de DD-16 en la fase 1.

Constraints conceptuales: descuento none sin entradas, percent solo basis_points, amount solo input_cents; vat none con basis_points null/vat_cents=0; vat rate con valor admitido; net=subtotal−discount, total=net+vat, discount≤subtotal. La escritura de currency de un draft recodifica todos sus Money sin convertir cents. La coherencia intertabla de moneda/estado/documento se verifica bajo project+quote lock y tests reales, no se promete un CHECK con SELECT que PostgreSQL no soporta. **Un draft siempre tiene la moneda actual de su proyecto** (INV-24): el alta la lee bajo el Project lock y el cambio de moneda de 004 recodifica los drafts en su misma transacción (plan DD-16).

Duplicar copia título, todos los ítems con IDs nuevos, descuento, IVA, validity_days, condiciones y textos a un borrador editable, en moneda vigente del proyecto; no reaplica catálogo/defaults. Si la moneda difiere, mantiene los centavos de precios y descuento por importe sin conversión, recalcula totales y conserva el aviso draft_quotes_currency_changed en el comando. Otro UUID/número/created_at, revision inicial; sin invalidación, retiros, aprobación o documento/enlace heredados. Su envío y vencimiento se fijarán al emitirlo. El original y sus fechas permanecen intactos; corregir enviado = duplicar → editar → enviar.

stored_status=approved exige aprobación vigente/documento existente por protocolo y UNIQUE de §4; sent exige documento; draft no tiene documento/invalidation. Invalidación no cambia PDF ni borra status histórico: approvable=false para siempre, incluso si currency de proyecto vuelve. Discard/cancel no limpian invalidación. No DELETE de quotes. UPDATE permitido solo a columnas de estado/revisión/campos draft por el servicio; identity/tenant/number/project/created inmutables por grants. Inmutabilidad de contenido tras emisión es regla del servicio bajo lock, no se afirma que el rol SQL discrimina Admin/Operador. Las filas de quotes son subrecurso comercial bloqueable (ADR-043): se toman después de projects y antes de CashBook.

Índices:

| Índice | Motivo |
|---|---|
| UNIQUE(tenant_id,number) | Número propio de empresa. |
| (tenant_id,project_id,number DESC,id DESC) | Lista/paginación por proyecto. |
| (tenant_id,project_id,stored_status,id) | Guardas de moneda, alternativas y estado sin escaneo global; también la selección de drafts a recodificar. |
| UNIQUE parcial(tenant_id,project_id) WHERE stored_status=approved | Defensa contra dos propuestas aprobadas del proyecto; fuente de 007 tiene su propia guarda. |

No índice de búsqueda sobre textos/contactos, fuera del alcance.

### 3.3 app.quote_items

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id,quote_id | UUID, PK compuesta y FK Quote | Ítem propio. |
| position | integer 1..50, UNIQUE tenant/quote/position | Orden visual explícito. |
| catalog_item_id | uuid nullable FK compuesta CatalogItem | Origen opcional; nunca precio vivo. |
| description | text 1..500 NOT NULL | Copia editable de catálogo o libre. |
| unit | text unit/square_meter/linear_meter/hour/other | Mismos valores 002. |
| unit_label | text nullable 1..20 | Requerido solo other, nulo para resto. |
| quantity_scaled | bigint 1..100000000 | Cantidad exacta a escala 100. |
| width_scaled,height_scaled,length_scaled | bigint nullable mismo rango | m² exige ancho/alto y ninguna longitud; lineal exige longitud y sin ancho/alto; otras sin medidas. |
| unit_price_cents,unit_price_currency | bigint 0..MAX_SAFE + ARS/USD | Precio final propio en moneda quote. |
| subtotal_cents,subtotal_currency | bigint 0..MAX_SAFE + ARS/USD | Línea redondeada, ambas monedas iguales. |

PK(tenant_id,id), UNIQUE(tenant_id,quote_id,id) para referencias documentales si se necesitan; FK no permite catálogo/quote de otro tenant. PUT reemplaza filas solo en draft bajo lock, con orden asignado por servidor. Id opcional de entrada conserva solo un ítem ya perteneciente a ese quote; nuevo ítem recibe UUID de servidor. No se aceptan totals ni position arbitraria por encima del array; posición se asigna desde orden del request. Después de emitir, no UPDATE/DELETE por servicio; QuoteDocument conserva copia adicional inmutable. Copiar de un catálogo posteriormente archivado no invalida ítem ya copiado; selección nueva de archivado devuelve 409, ajeno 404. Duplicar conserva sus copias aunque catálogo ya no esté ofrecido, no lo consulta como nueva selección. La recodificación de un draft por cambio de moneda del proyecto actualiza unit_price_currency y subtotal_currency de sus ítems sin tocar los centavos (DD-16, desde la fase 2).

### 3.4 app.quote_payment_terms

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id,quote_id | uuid, PK/FK compuestas | Condiciones estructuradas propias de 005. |
| position | integer 1..60 UNIQUE tenant/quote/position | Orden de la precarga. |
| description | text nullable≤120 | Ej. seña/entrega; texto de negocio sin significado automático. |
| basis_points | integer 1..10000 | Entero de centésimas de porcentaje. |
| due_kind | text fixed_date/approval_offset/delivery_offset | Base de fecha elegida. |
| due_date | date nullable | Solo fixed_date. |
| offset_days | integer nullable 0..3650 | Solo otros modos. |

Lista opcional vacía o 1..60 filas; si existe suma 10000 por regla del agregado. No importes materializados/cobros/coverage en esta tabla. Hasta aprobación no hay cuotas de 004. Si fecha de entrega falta, no se puede resolver delivery_offset sin fecha manual al aprobar; no se inventa hoy como fecha. PUT reemplaza condiciones solo draft; documento las congela y una duplicación copia reglas, no fechas de envío. Materialización la hace 004 con snapshot de 007, no esta tabla. Mismos permisos que quote y textos compartidos con cliente si salen en PDF.

### 3.5 app.quote_documents

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id,quote_id | uuid PK/FK Quote, UNIQUE tenant/quote_id | Una emisión por propuesta. |
| quote_revision | bigint 1..MAX_SAFE | Revisión de contenido validada al emitir. |
| customer_id | uuid FK compuesta Party customer | Identidad que fija el cliente histórico de 004. |
| currency | ARS/USD | Moneda histórica del documento. |
| snapshot_version | integer 1 | Discriminante del esquema tipado, evolucionable sin reescribir históricos. |
| snapshot | jsonb NOT NULL | Forma cerrada descrita debajo; solo datos comerciales necesarios. |
| total_cents,total_currency | bigint 1..MAX_SAFE+ARS/USD | Total congelado; autoridad comercial que alimenta ApprovalFact. La deuda la lleva solo 007. |
| object_key | text NOT NULL UNIQUE | Generada por servidor/intento, nunca URL ni entrada del usuario. |
| content_type | text const application/pdf | Tipo fijo. |
| byte_size | bigint 1..15728640 | Límite salida 15 MiB confirmado P-3 B, independiente del número de ítems. |
| page_count | integer 1..100 | Hasta 100 páginas confirmado P-3 B; textos/condiciones/logo también afectan paginación. |
| content_digest | bytea 32 NOT NULL | Integridad/reconciliación; no token/log/payload. |
| issued_on,valid_until | date NOT NULL | Propias de nueva emisión, no del original duplicado. |
| document_timezone | text IANA 1..64 | Zona comercial congelada. |
| sent_at | timestamptz NOT NULL | UTC del candidato confirmado dentro del mismo día local. |
| sent_by | uuid FK usuario | Emisor. |

Append-only: SELECT/INSERT, sin UPDATE/DELETE al rol aplicación. Snapshot más bytes se conserva incluso cancelación/descarte/invalidación/archivo. No borrar documento al revocar enlace ni usar cleanup_pending de adjuntos de 004. Históricos permanecen para auditoría y PDF inmutable; nueva versión de snapshot cambia solo futuras emisiones. Índice(tenant_id,customer_id,quote_id) opcional no necesario para guarda: guarda busca docs de quotes por project index. Nunca consultar documentos por customer solo para permitir reasignación (mismo customer en múltiples proyectos es correcto). UNIQUE(tenant_id,quote_id,id) o equivalente sirve de destino a la FK que la migración de 005 agrega desde `project_financial_sources(tenant_id, quote_id, document_id)` de 007.

Snapshot tipado/cerrado de diseño:

| Sección | Campos y tipos |
|---|---|
| company | name:string; tax_id/address/phone/email:string nullable según datos de 001/002; logo_included:boolean. Sin credenciales/logo key. |
| customer | id:uuid; name:string; tax_id/address/phone/email:string nullable; solo contacto customer permitido por 003. |
| project | id:uuid; number:string; name:string. Sin costo/margen/saldo/cobrado ni otros roles. |
| quote | id:uuid; number:string; title:string; created_at:date-time; issued_on/valid_until:date; currency:Currency; terms/observations:string nullable. |
| items | Lista ordenada con descripción, unit/unit_label, quantity/width_m/height_m/length_m strings exactos y Money precio/subtotal. Sin valores de conversión transitorios. |
| totals | Money subtotal/discount/net/vat/total; vat kind/rate y descuento tipado; todos misma currency. |
| payment_terms | Copia de condiciones estructuradas de 005, sin cobertura/pagos. |

La salida de snapshot nunca es endpoint público. JSONB no es permiso para esquemas libres: versión/tipos/constraint de encabezado mínimo y validación completa del servicio; pruebas deserializan histórico. PDF ya incrusta el logo: no necesita conservar bytes de logo ni su key para volver a descargar. Un cambio de empresa/logo después no cambia snapshot/objeto. Get de documento ausente en S3 es error integridad 503; no recrear desde snapshot usando nueva tipografía como si fueran mismos bytes.

### 3.6 app.quote_links

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id,document_id | UUID PK/FK Document, UNIQUE tenant/document_id | Un enlace por documento según P-2 A. |
| key_version | text 1..16, formato cerrado | Versión de key externa que reproduce la firma. |
| created_by,created_at | uuid usuario + timestamptz UTC | Se confirman junto con la emisión. |
| revoked_at,revoked_by | timestamptz/uuid nullable, ambos | Cierre irreversible. |
| revocation_code | text nullable admin/discarded/cancelled/currency_change | Tipo cerrado, sin texto arbitrario en logs. |
| revocation_reason | text nullable 1..2000 | Motivo interno administrativo; causas automáticas remiten al evento asociado. |

Activo implica campos de retiro nulos. Revocado exige at/by/code; motivo explícito para revocación administrativa. La causa de cancelación se conserva en su evento. No se sobreescribe un retiro anterior por una invalidación posterior: el evento nuevo mantiene su causa propia. Grants de UPDATE solo sobre columnas de retiro; sin DELETE ni cambios de identidad/documento/key_version.

No hay token, firma o URL completa en DB. La key vive en configuración secreta. La capacidad incluye namespace quote-pdf, versión, tenantID y linkID codificados canónicamente con HMAC-SHA256. El solicitante no elige un algoritmo. La firma se verifica antes de entrar a un rol tenant.

La lectura comprueba link, documento y quote del mismo tenant. Un estado cancelado/descartado/invalidado falla cerrado aunque una inconsistencia dejara link activo. Vencimiento por fecha y archivo del proyecto no revocan por sí solos. La tx termina antes de transferir S3; un stream autorizado antes de la revocación puede completar.

### 3.7 app.quote_commands

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,request_id | uuid PK compuesta | Id del comando del cliente; no se recicla. |
| actor_user_id | uuid FK usuario | Replay exige mismo actor. |
| command_kind | create/duplicate/replace/send/discard/cancel/revoke_link/approve/void_approval | Semántica cerrada. replace es el PUT del contenido de un borrador. |
| quote_id,project_id | uuid FK compuestas | Recurso devuelto, también en alta/duplicación. |
| fingerprint_version | integer 1 | Versión de la representación tipada. |
| fingerprint | bytea 32 | SHA256 del contenido normalizado, sin logs/respuesta. |
| result_quote_revision,result_project_revision | bigint 1..MAX_SAFE | Revisiones al confirmar, distintas del estado actual. |
| document_id,approval_id,operation_id | uuid nullable | Resultado específico con FK propias; operation_id es la Operation de 006 de approve/void_approval. |
| result_status | estado comercial | Recibo estable del comando. |
| result_warning_code | text nullable schedule_difference/draft_quotes_currency_changed | Aviso confirmado de aprobación o duplicación con otra moneda; se conserva para replay, no se recalcula desde estado posterior. |
| created_at | timestamptz UTC | Confirmación. |

**Implementación del PR #155 (2026-12-28).** La tabla real tiene PK `id` (uuid, default uuidv7) y la unicidad del request la da `UNIQUE (tenant_id, request_id)` (`quote_commands_tenant_request_key`), equivalente a la PK compuesta del diseño: un request se registra una sola vez por empresa, y una colisión entre dos comandos se detecta por esa constraint. El motivo, registrado en la migración, es el mismo que en §3.1 (barridos de aislamiento por `id`). La FK del recurso es `(tenant_id, quote_id, project_id) → quotes (tenant_id, id, project_id)`. Las columnas document_id, approval_id y operation_id todavía no existen: llegan con las migraciones de las fases 5 y 7, que son las que escriben esos resultados. El CHECK de command_kind ya admite los nueve tipos y el de result_warning_code los dos avisos.

Append-only SELECT/INSERT. No se almacena payload completo ni respuesta con saldos. La huella incluye actor/tenant/comando/recurso/revisiones y contenido, incluido plan omitido o presente, referencia y motivo. No incluye fecha del servidor, branding posterior, resultado de render o valor transitorio de conversión. Así un reenvío idéntico no falla por cambios externos posteriores. Cambiar normalización exige conservar su versión para históricos. No se inventa TTL de deduplicación en el MVP. Es el único recibo HTTP de approve/void_approval: 007 no registra `operation_commands` para ellos, solo la correlación origin_module quote + origin_command_id = request_id en su fuente.

**replace (PUT del borrador, revisión 2026-12-28).** Es un comando con recibo como los demás: sin él, un reintento con la revisión `n` ya confirmada como `n+1` recibiría 409 y no se podría distinguir «se aplicó» de «no se aplicó». La huella incluye expected_revision y el contenido normalizado completo (título, validez, términos, observaciones, descuento, IVA, ítems en orden con sus ids de entrada y condiciones de pago). result_quote_revision es la revisión que dejó el comando y result_project_revision la del proyecto leída bajo lock (replace no la cambia); document/approval/operation quedan null y result_status es draft. Un reemplazo nuevo con contenido idéntico y revisión actual es no-op de contenido (sin auditoría ni aumento de revisión), pero **registra su recibo** con la revisión vigente, para que su replay y su reconciliación sean estables.

El lookup temprano del recibo sucede antes de precondiciones de un comando nuevo y de render/red. Se repite bajo project lock antes de revisar draft/revisiones: otro intento pudo haber confirmado mientras se preparaban bytes. SQL UNIQUE y lock hacen atómicos efecto y recibo. COMMIT incierto consulta ese recibo en una tx nueva **después de tomar el Project existente** (INV-18; nunca el Quote nuevo ni el contador), sin repetir lógica financiera. La respuesta separa receipt histórico de quote actual autorizado; el recibo no recrea enlaces ni reemplaza un plan editado después. Esta tabla nunca recibe cláusulas de lock. La recodificación de borradores por cambio de moneda no deja recibo en esta tabla: corre dentro del comando Update de 004, que es su dueño (plan DD-2).

### 3.8 app.quote_events

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id,quote_id | uuid PK/FK | Historia comercial. |
| kind | discarded/cancelled/currency_invalidated/approved/approval_voided/link_revoked | Hechos cerrados. |
| from_status,to_status | stored_status | Invalidación conserva estado; aprobación/void registran transición. |
| reason | text nullable 1..2000 | Obligatorio en cancelación, void, revocación Admin y descarte de enviado. En approval_voided es el mismo texto del tombstone de 006, escrito en la misma tx. |
| related_id | uuid nullable | Aprobación/enlace/evento referido, validado por tipo. |
| actor_user_id,created_at | uuid/timestamptz UTC | Autoría inmutable. |

Append-only. La causa original nunca se reemplaza por una posterior. Motivos personales/comerciales no van en audit.Data. GET públicos no insertan eventos. Quote puede mostrar el último retiro autorizado; no se promete una ruta de historia completa fuera del contrato. Auditoría técnica solo lleva ids, clase y campos. La recodificación de un borrador no es un hecho comercial de esta tabla: queda en la auditoría (§7) y en el historial de moneda de 004.

## 4. Historial de aprobaciones — fase financiera bloqueada

### 4.1 app.quote_approvals

| Columna | Tipo/restricción | Semántica |
|---|---|---|
| tenant_id,id,quote_id,project_id,document_id | uuid PK/FK compuestas propias | Una identidad comercial por aprobación. |
| operation_id | uuid NOT NULL, FK compuesta (tenant_id, operation_id, operation_owner) → operations(tenant_id, id, owner) de 006 | La Operation owner quote, kind quote_approval que crea 007. |
| operation_owner | text NOT NULL CHECK = quote | Columna constante que fija el dueño en la FK (UNIQUE(tenant_id,id,owner) de 006). |
| approved_by,approved_at | uuid/timestamptz UTC | Aprobador Admin. |
| reference_cents,reference_currency | bigint nullable 1..MAX_SAFE y otra moneda | Referencia opcional, sin efecto sobre deuda. |
| voided_at,voided_by | timestamptz/uuid nullable, ambos o ninguno | Marca de cierre escrita en la misma tx que el tombstone de la operación. |

El total histórico proviene del documento. No hay saldo, cobrado ni movimiento duplicados. UNIQUE(tenant_id,operation_id); UNIQUE parcial por (tenant_id,project_id) y por quote con voided_at IS NULL. El libro valida además fuente única contra ongoing; el índice de quote no puede garantizar la fuente de otro módulo.

**Vigencia (INV-20).** La autoridad sobre si la aprobación está anulada es el `OperationVoid` de su operación (ADR-042): motivo, autor y UTC viven allí. voided_at/voided_by son una marca comercial que se escribe en la misma tx que el tombstone y existe para que el UNIQUE parcial no necesite un JOIN con una tabla de otro módulo (007 descarta índices parciales con JOIN a tombstone por la misma razón). Cierre ⇔ tombstone se comprueba en las pruebas de integración; una divergencia es error de integridad 500, nunca se repara con UPDATE. La tabla no guarda el motivo: queda en el tombstone y en el evento approval_voided.

Anular conserva referencia, documento, actor y operación. Reaprobar crea fila y operación nuevas, nunca desanula un movimiento. Grants de UPDATE solo para voided_at/voided_by, sin cambio de importe/identidad/fecha y sin DELETE.

### 4.2 Fronteras de 004/006/007 que no se duplican

- 007 crea, con el mandato de quote y en la tx de 005, la Operation (owner quote, kind quote_approval, sin caja), la ProjectFinancialSource approved_quote (quote_id, document_id, base = total del documento, referencia, origin_module quote, origin_command_id, huella financiera) y la entrada +total del libro customer en la moneda del documento. Fuente y entrada son append-only y su vigencia deriva del tombstone.
- La anulación la ejecuta 007 por el protocolo de 006 (Prepare → Validate con CashBook → MarkVoided → Apply) con referencias de caja vacías; solo cash escribe tablas de cash y no hay nada que restaurar. Las referencias propias de quote (proyecto, cliente, aprobación y operación) se leen antes de los locks; el Prepare de caja corre dentro de `VoidQuoteApprovalInTx`, ya bajo los locks de 005, porque sus listas son vacías por construcción (plan DD-15, aprobación técnica AP-T1 pendiente). Las guardas (cobros y ajustes vigentes por existencia, bajo Project) son de 007, expuestas por ApprovalGuard.
- ApplyQuoteApprovalInTx de 004 verifica en SnapshotInTx la fuente approved_quote recién escrita con esa operación. Plan omitido conserva vigente; presente cierra/reemplaza versión preservando centavos e historia. LedgerEntry no referencia una cuota: cobertura es derivada.
- P-4 A está decidida: retirar plan con historia y bloquear ajustes vigentes al anular, sin bloqueo por costos. RetireQuoteApprovalInTx sigue siendo un delta propuesto de 004 F 8 (plan §7): exige la fuente ya no vigente en la tx, cierra el plan vigente como removed conservando versiones y aumenta la revisión una vez. No se cambia el enum o contrato de 004 sin aprobación de ese delta.
- El recibo de 005 permite replay después de editar el plan: no aplica otro reemplazo sobre el plan actual.

## 5. RLS y privilegios

Cada tabla sigue ADR-005: ENABLE/FORCE RLS y policy tenant_id=app.current_tenant_id en USING/WITH CHECK. Grants mínimos por el mecanismo de roles de empresa existente. FK compuestas para proyecto, usuarios, catálogo, documento, operación de 006 y relaciones propias; UNIQUE referenciados adecuados. Sin BYPASSRLS, consultas globales de libro ni directorio privilegiado de enlaces.

Público verifica HMAC y liga el tenant con InTenantTx. Si un locator firmado no encuentra empresa/rol/enlace, responde 404 uniforme sin registrar path/token; una falla real de DB sigue siendo 503 saneada. El locator sin firma nunca permite entrar al tenant.

| Tabla | Permisos normales propuestos |
|---|---|
| counters | SELECT/INSERT/UPDATE last_number, sin DELETE. INSERT solo por EnsureQuoteCounter/migración. |
| quotes | SELECT/INSERT/UPDATE de columnas declaradas; identidades y creación inmutables, sin DELETE. |
| items/terms | SELECT/INSERT/UPDATE/DELETE mediante protocolo de draft; son contenido comercial, no movimientos. |
| documents/commands/events | SELECT/INSERT, sin UPDATE/DELETE. |
| links | SELECT/INSERT/UPDATE solo retiro único, sin DELETE. |
| approvals | SELECT/INSERT/UPDATE solo voided_at/voided_by, sin DELETE. |

La prueba RLS usa SQL real como tenants A/B y crm_app. Admin/Operador se autorizan en authz, no en roles SQL distintos dentro del mismo tenant. Los grants no condicionan UPDATE/DELETE de ítems a draft: esa regla se aplica bajo lock en servicio y se verifica por integración. La inmutabilidad de movimientos pertenece a las garantías propias de 006/007.

## 6. Consultas y locks por dueño

| Dueño | Consulta/mutación y locks |
|---|---|
| quote | Lista tenant/project con status calculado y limit+1. Mutaciones, incluido el reemplazo del borrador, toman project antes de quotes ordenados por UUID; counter (ya existente) antes de project solo en altas/duplicación. Reconciliación espera el Project. |
| project | Proveedor nuevo de LockCommercialProjectInTx usa su store y caller tx. Update ya llama CommercialLinks para identidad/moneda. Quote nunca importa project.store. |
| quote para 004 | Proveedor `ProjectLinks` instalado desde la fase 1 (plan DD-16, ADR-048), en la tx de Update con el Project ya bloqueado y sin locks superiores. Fase 1: bloquea en orden de UUID los drafts del proyecto cuya moneda difiere de la nueva y los recodifica (currency, revision+1, updated_by/at) con una auditoría por draft; desde la fase 2 también sus ítems y el descuento por importe. Un quote sent o approved del proyecto es error hasta que B503/B703 lo traten. Desde la fase 5, EXISTS de documento histórico para HasEverSentQuote e invalidación de enviados. Propaga todo error. |
| party/settings | Referencias y contactos por sus propios servicios. Lock de party/role siempre antes de project; lectura preliminar se revalida bajo project. |
| ledger 007 | Source/entrada/guardas/void en la misma tx; rol→project→hechos. Sin saldo paralelo ni snapshot de commits distintos. Snapshot/Guard/Links no toman locks superiores. |
| operation/cash 006 | Cabecera y tombstone de la operación los escribe 007 con mandato de quote; CashBook solo al anular, por ValidateVoidInTx, después de projects y quotes. quote no las consulta directamente. |
| público | Firma antes de DB; lookup tenant/link/document/quote; terminar tx antes de Get S3. No prometer interrupción de streams previos a revocar. |

Expired usa fecha actual en document_timezone. Filtro sent excluye expired. GET no toca revision/updated_at/audit. La guarda irreversible no se deduce solo de diferencia actual de moneda: puede haber ida y vuelta.

## 7. Auditoría y privacidad

Acciones propuestas: quote.created/content_updated/duplicated/sent/discarded/cancelled/link_revoked/currency_invalidated/currency_recoded/approved/approval_voided. Target quote/id; data con command id, recursos, revisión, campos y código cerrado. Sin fingerprint, precio, total, descripción, nombre, motivo, contacto, key, digest, firma, URL o referencia monetaria.

`quote.currency_recoded` (DD-16): una por draft recodificado, con actor = principal del Update de 004 y data {project_id, from_currency, to_currency, revision}. No lleva command_id (no hay recibo de 005), ni el motivo del cambio (vive en el historial de moneda de 004), ni IP/user agent, porque el puerto `ChangeProjectCurrencyInTx` no los recibe y no se cambia su firma: la correlación con `project.currency_changed`, que sí los lleva, es el project_id y el mismo instante de transacción.

Motivos viven en QuoteEvent/QuoteLink, en el tombstone de 006 para la anulación y en permisos de empresa. Auditoría comercial es de 005, proyecto/cuotas de 004 y financiera de 007/006; ninguna registra las otras como duplicados.

## 8. Mapeo a Go y migraciones

quote.Money compatible con settings.Money y contrato compartido de 001; sin extracción prematura de un paquete global. DecimalQuantity se decodifica de string hacia entero escalado; nunca float. sqlc/pgx usan int64 y timestamptz UTC en microsegundos. Snapshot se serializa con tipo cerrado versionado, no mapa arbitrario del usuario. Intermedios math/big estándar cuando corresponda y rango validado antes de escribir.

Migraciones futuras nuevas con nombres funcionales. No editar migraciones aceptadas de 001–004; la numeración real se obtiene al implementar. Ninguna fila approved se crea antes de los gates financieros. La migración del núcleo (PR #155) creó quote_counters, quotes y quote_commands, con el backfill de quote_counters; quote_items, quote_payment_terms, quote_documents, quote_links y quote_events llegan con las migraciones de las fases que las escriben, igual que hizo 004. La recodificación de DD-16 no necesita migración: usa columnas y grants que ya existen. La migración de la fase 7, delegada por los diseños aprobados de 006 (data-model §3.1) y 007 (data-model §3.10), amplía el CHECK owner-kind de `operations` con (quote, quote_approval), crea quote_approvals con su FK a operations y agrega las FK de `project_financial_sources(quote_id, document_id)` hacia quotes/quote_documents; antes de ella la base rechaza esas filas. DDL de operaciones/tombstone de 006, fuentes/entradas de 007 y cuotas de 004 permanece en sus módulos.

## 9. Mantenimiento

Cambiar campo/constraint/límite exige actualizar ER, plan, OpenAPI y casos TDD en el mismo cambio. Agregar un comando mutante exige su command_kind, su huella, su fila de espera en plan DD-2 y sus casos de reconciliación. Agregar una tabla con dinero a un draft exige extender la recodificación de DD-16 y sus casos. Cambiar snapshot conserva lector versionado y evidencia histórica. Cambiar firma/key exige ADR-039 y operación, sin reescribir documentos. Modificar source de 007, catálogo/tombstone de 006 o plan de 004 vuelve a sus diseños y pruebas reales. Nunca resolver un desajuste editando un movimiento o PDF emitido.
