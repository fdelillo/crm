# Plan técnico (backend): Presupuestos

**Fecha**: 2026-12-17, alineado el 2026-12-27 con 006/007 aprobados, precisado el 2026-12-28 tras revisión · **Estado**: aprobado el 2026-12-28 · DD-16, INV-23/24 y ADR-048 aprobados por el usuario el 2026-12-28 tras la revisión del PR #155 · **Spec**: [005](spec.md).

## 1. Constitution Check

| Principio | Comprobación del diseño propuesto |
|---|---|
| I. Simplicidad primero | ✅ Un módulo quote en el monolito, editor de borrador y emisión explícita. Sin aceptación online, cola PDF, motor contable ni parsing de condiciones. P-1 B: 006/007 ya diseñados y aprobados (2026-12-19); falta volver a aprobar el conjunto 005 antes de implementación. quote no agrega tabla de operaciones ni de comprobantes: usa la Operation de 006 a través de 007. |
| II. Genérico por configuración | ✅ Unidades y catálogo de 002; nombres configurables; ningún material, rubro o etapa de aluminio codificado. |
| III. Aislamiento | ✅ tenant_id en cada tabla, filtros y FK compuestas, RLS forzada y rol de empresa. Público verifica capacidad criptográfica antes de entrar a un tenant; no usa rol con lectura global. |
| IV. Integridad del dinero | ✅ Centavos int64/Money, rango ADR-029, aritmética entera comprobada; sin tipo de cambio guardado. Libro de 007 único: la aprobación es una sola Operation común (dueño quote, tipo quote_approval) con fuente approved_quote y se anula entera por su tombstone (ADR-042/045). Una db.Tx para aprobación/anulación y cuotas de 004. |
| V. Spec Driven Development | ✅ Todo este conjunto es una propuesta. No modifica decisiones aprobadas de 004/006/007 ni ADR Accepted, no habilita implementación con preguntas sin resolver. Los deltas que pide a 004 y 007 se proponen para aprobación explícita. |
| VI. Tests primero | ✅ Fases Red/Green/Refactor; cálculos, libro, rollback, concurrencia, RLS y contrato con bordes reales. Ninguna sustitución cierra aprobación integral. |
| VII. Mobile-first | ✅ Contrato de agregado completo para una edición; 50 ítems por P-3 B; PDF y canales utilizables desde móvil. UI queda al frontend-architect, sin ui.md aquí. |
| Stack | ✅ Go REST/PostgreSQL/React-TypeScript/OpenAPI/S3/monolito. Solo nueva dependencia propuesta gopdf, ADR-040 (también candidata de ADR-047 de 007). |

No hay excepción constitucional. La aprobación del diseño y de los proveedores pendientes es una **puerta**, no una excepción al principio V.

## 2. Contexto técnico

Brownfield: Go 1.27, toolchain go1.27.5, módulo github.com/fdelillo/crm; chi/v5 5.3.2, pgx/v5 5.11.0, sqlc, goose, PostgreSQL 18, minio-go/v7 y ObjectStorage existentes. Tests nativos/table-driven, -race, PostgreSQL real mediante testcontainers; libopenapi y validator existentes. Makefile fija toolchain y define make check/lint/test/test-int. OpenAPI 3.1 canónico, errores RFC 9457 de 001, snake_case, UUIDv7, cookie __Host-crm_session y CSRF común. No se vuelve a elegir el stack.

Evidencia leída: internal/project/{project.go,links.go,update.go,archive.go}, internal/settings/{catalog.go,preferences.go}, internal/party/references.go, internal/tenant/{service.go,logo.go}, internal/platform/{db/db.go,objectstore/s3.go,ratelimit/ratelimit.go}, internal/authz/authz.go, internal/app/{api.go,root.go,routes_projects.go}, internal/testsupport/contract/contract.go y Makefile. En la alineación del 2026-12-27 (rama rebasada sobre main `2f85c24`): specs/006-cuentas-dinero y specs/007-cuentas-corrientes completas (aprobadas el 2026-12-19) y ADR-042…047 Accepted. Las firmas futuras **no existen por estar escritas en plan de 004, 006 o 007**. En la revisión del PR #155 (2026-12-28) se leyeron además cmd/crm/serve.go, internal/project/commercial_reference.go, internal/quote/{quote.go,service.go,http.go} y db/migrations/00017_quotes.sql de esa rama.

| Ya existe en el código | Solo diseñado o pendiente |
|---|---|
| project.CommercialLinks, IdentityChangeState, CurrencyChangeInput/Result, NoCommercialLinks | Proveedor de quote desde la fase 1 (DD-16, ADR-048) y del libro con 007. El PR #155 instala quote pero todavía compone NoCommercialLinks: lo corrige B108. |
| Update llama guarda/invalida dentro de misma tx y LockProject; historial de moneda y archivo operativos | Comportamiento real con presupuestos; tests T-004-B202/B502 todavía no certifican integración con 005. |
| settings.Money, MaxAmountCents, Unit y CatalogItem/QuoteDefaults | Copias de catálogo/defaults InTx para quote; API actual GetQuoteDefaults/ListCatalogItems abre su propia tx. |
| ObjectStorage Put/Get/Delete privado y protocolo de logo/adjuntos | Renderer, QuoteDocument, envío, enlaces públicos y todos los endpoints de 005. |
| Finance operativo solo lleva Balance; UnavailableFinance/Costs fallan explícitamente | Libro de 007 (diseño aprobado, sin código), snapshot financiero completo con Source, LockCommercialProjectInTx y ApplyQuoteApprovalInTx, 004 fases 7/8. |
| Ningún código de operation/cash/ledger | Diseños aprobados de 006/007: Operation (catálogo owner/kind con quote/quote_approval), OperationVoid, protocolo Prepare → Validate → MarkVoided → Apply, ApprovalLedger, ApprovalGuard, ProjectFinancialSource approved_quote, INV-20 de reconciliación. |
| quotes.manage a ambos roles | Pedido actual restringe aprobación/cancelación/revocación a Admin; requiere delta coordinado de 001 (ADR-041). |

La estructura y detalle siguen PR #119 (985a92c, 2026-12-09): spec refinada, research, data-model, plan, contrato, fases backend y ADR/glosario/modelo. Ese PR aprobó 004; **no aprueba 005**.

## 3. Resumen ejecutivo

quote es dueño de propuestas, copias de ítems, cálculos, documento emitido, retiro comercial, enlaces y solicitudes repetibles. La entrega autónoma permite armar, duplicar, calcular, previsualizar, emitir, compartir y retirar propuestas sin crear deuda. Envío congela un PDF y snapshot de identidad; el público recibe exclusivamente sus bytes mediante capacidad revocable. Aprobación y anulación se activan después de implementar 006/007 y 004 fases 7/8, con una única transacción que incluye libro y cuotas. Las respuestas del 2026-12-17 son **P-1 B, P-2 A, P-3 B, P-4 A y P-5 A**; están decididas, pero **005 sigue Borrador/propuesta y ADR-038–041 Proposed**. 006/007 quedaron aprobados el 2026-12-19; esta revisión cumple la vuelta a 005 que pedía P-1 B y falta aprobar **todo 005**, incluido el núcleo autónomo.

La vuelta a 005 (2026-12-27) contrastó sus puertos consumidores con los proveedores aprobados y aplica cinco ajustes: (1) **aprobar** consume el `ApprovalLedger` publicado por 007 §6, que crea la única Operation (dueño quote, tipo quote_approval), la fuente approved_quote y la entrada del cliente en la misma db.Tx; `ApplyQuoteApprovalInTx` de 004 solo verifica esa fuente en el snapshot y guarda cuotas, sin segunda autoridad financiera; (2) **anular** pasa por la única puerta de 005, que verifica `ApprovalGuard` bajo Project lock y pide a 007 la anulación íntegra por el protocolo de 006 (tombstone `OperationVoid`), más el retiro del plan de 004 (delta de F 8); (3) **toda reconciliación** de COMMIT incierto de 005 espera el Project existente, nunca una fila creada por el comando (INV-20 de 007), también al crear y duplicar; (4) «reimputar» se reemplaza por **anular y recargar**; (5) modelo, contrato, glosario e índice de ADR quedan coherentes con owners/kinds y fuentes de 006/007. Quedan dos preguntas de producto (spec, PA-1 y PA-2).

La revisión de Codex del 2026-12-28 agrega dos precisiones: el **reemplazo del borrador** (`PUT /quotes/{quoteId}`) entra al mismo protocolo de request_id, recibo y reconciliación esperando el Project que los demás comandos (§4.2, DD-2), y la **anulación** documenta cómo cumple la preparación de referencias antes de los locks de ADR-043 (§4.7, DD-15), lo que requiere una aprobación técnica explícita, AP-T1 (§14).

La revisión del PR #155 (2026-12-28) adelanta a la fase 1 el proveedor de vínculos de 004: desde que existen borradores, un cambio de moneda del proyecto los recodifica en la misma transacción, y la guarda de vínculos declara qué módulos cubre para que un despliegue mal compuesto no arranque (DD-16, ADR-048, aprobados).

Arquetipos: API de recursos y máquina de estados; integración S3, renderer local y enlaces a aplicaciones externas. Ningún webhook ni comunicación automática a clientes con P-5 A.

## 4. Arquitectura

### 4.1 Componentes y autoridad

```mermaid
graph TB
    U[Usuario con sesión] --> API[chi y authz]
    API --> Q[quote Service]
    Q --> QS[quote store sqlc]
    Q --> PR[project referencias y lock InTx]
    Q --> CAT[settings catálogo y defaults]
    Q --> PA[party contacto cliente]
    Q --> TEN[tenant identidad y logo]
    Q --> PDF[renderer gopdf local]
    Q --> S3[ObjectStorage privado existente]
    QS --> DB[(PostgreSQL y RLS)]
    PR --> DB
    Q --> LED[ledger 007 ApprovalLedger InTx]
    Q --> PLAN[ApplyQuoteApprovalInTx y retiro de plan de 004]
    LED --> OPB[operation 006 cabecera y tombstone]
    LED --> CB[cash 006 protocolo de anulación]
    LED --> DB
    PLAN --> DB
    OPB --> DB
    C[Cliente sin sesión] --> PUB[GET público con capacidad y rate limit]
    PUB --> Q
    Q --> URL[wa.me o mailto devueltos al usuario]
```

Sin imports de stores ajenos. Cada consumidor declara interfaces pequeñas; app las compone. project ya declara CommercialLinks y quote satisface su porción comercial; app combina con el proveedor de vínculos de 007. El adaptador compuesto hace OR de historia comercial y monetaria en **la misma tx**, sin ocultar errores. La composición también debe incluir cualquier versión histórica de plan de 004 mediante una frontera de lectura del propio módulo project, bajo la misma tx y sin nuevos locks superiores. No asumir que el libro de 007 es dueño de esa historia ni leer project.store desde quote. Esta disponibilidad es parte de la verificación de compatibilidad de 004 fase 8 antes de activar la fase financiera. Antes de 007 puede informar monetarios ausentes solo porque ese módulo nunca estuvo instalado; tras instalarlo no se puede volver al vacío. NoCommercialLinks deja de ser válido desde que 005 está instalado, aun con Finance.Available false. Debe ampliarse el guard de composición existente para rechazar una instalación de 005 con adaptador vacío. Cómo, y desde qué fase, lo fijan DD-16 y ADR-048: cada proveedor declara su cobertura (`LinkSource`), cada módulo instalado la exige en su constructor y el proveedor de quote se instala desde la fase 1.

quote **no importa** operation ni cash. Según 007 DD-7, ledger crea la única cabecera de la aprobación con el mandato tipado del coordinador quote y, al anular, recorre el protocolo de 006 (Prepare → Validate → MarkVoided → Apply) con referencias de caja vacías; quote solo llama a `ApprovalLedger` dentro de su db.Tx. Cómo se cumple la preparación previa a los locks en ese caso está en DD-15. Las operaciones de dueño quote no admiten comprobantes por el slot de 006 (409 en sus rutas): la evidencia comercial es el QuoteDocument.

### 4.2 Alta y edición — primer slice vertical

```mermaid
sequenceDiagram
    actor U as Operador o Admin
    participant Q as quote
    participant P as project
    participant D as PostgreSQL
    U->>Q: Crear con request_id y project_id
    Q->>D: BEGIN tenant y contador existente NO KEY UPDATE
    Q->>P: LockCommercialProjectInTx mismo tx
    Q->>D: Buscar replay antes de nueva alta
    alt proyecto ajeno o archivado
        Q->>D: ROLLBACK
        Q-->>U: 404 o 409
    else solicitud nueva válida
        Q->>D: Número borrador comando y auditoría
        Q->>D: COMMIT único
        alt respuesta de COMMIT incierta
            Q->>P: tx nueva de hasta 5 s espera el Project existente
            Q->>D: lookup del request bajo ese lock
            Q-->>U: 201 original, no registrado o 503 outcome unknown
        else confirmado
            Q-->>U: 201 Quote con totales comerciales
        end
    end
```

Defaults y referencias necesarios se leen antes de tomar locks inferiores. El accessor de proyecto es un **método nuevo propuesto**, de alcance operativo, implementable en fase 1 de 005 sin activar finanzas de 004: usa el lock existente dentro del módulo project, no abre otra tx ni toca un store ajeno desde quote. El nombre ya está definido como frontera futura en plan de 004§7; su implementación no certifica fase 8. Leer, crear o editar una propuesta no cambia el monto ni la revisión de proyecto; cada cambio real del agregado quote aumenta su propia revision. La revisión de proyecto se verifica en envío/aprobación.

**Reconciliación del alta (INV-18, INV-20 de 007).** Crear y duplicar producen una fila Quote nueva y consumen número: ninguna de las dos filas sirve para esperar un COMMIT incierto. El Quote nuevo no es visible para otra tx hasta el COMMIT (un SELECT con lock devuelve cero filas sin esperar) y tras un ROLLBACK tampoco existe; el contador es de toda la empresa y haría esperar a todas las altas. La fila que se espera es el **Project**, que existía antes del comando y que este toma antes de su primera escritura. Para que eso sea cierto, el contador **existe antes del comando**: lo crea la migración de 005 para las empresas existentes y, para una empresa nueva, un `EnsureQuoteCounter` idempotente en una tx corta previa y separada, sin efecto de negocio ni auditoría; el comando solo lo bloquea (NO KEY UPDATE no es escritura) y lo incrementa después de tomar el Project. La reconciliación abre una tx nueva con contexto independiente de hasta 5 s, toma el Project con `LockCommercialProjectInTx` (que devuelve archivado sin rechazar) y busca el request: presencia devuelve el recibo, ausencia prueba rollback y permite reenviar el mismo request, y solo la espera agotada o la base caída dan 503 outcome unknown. Nunca se lee quote_commands sin esperar.

**Edición del borrador (PUT, command_kind replace).** PUT sustituye el contenido de un borrador con request_id y expected_revision; es un comando más del protocolo de recibos (DD-2). Sin request_id, un reintento con la revisión `n` ya confirmada como `n+1` recibiría 409 y no podría distinguir «se aplicó» de «no se aplicó»; por eso el campo es obligatorio. Secuencia: lookup temprano del request (un replay idéntico devuelve su recibo sin exigir draft, revisión actual ni proyecto activo); lectura sin lock del project_id inmutable del quote; referencias de catálogo de 002 antes de project (EXIST-5); `LockCommercialProjectInTx` → quote; lookup final bajo el Project; recién entonces validar draft, proyecto activo y revisión, reemplazar ítems y condiciones, recalcular, auditar y registrar el recibo en la misma tx. Ninguna escritura antes del Project (INV-18). Si la respuesta del COMMIT es incierta, la reconciliación es la del alta: tx nueva de hasta 5 s que toma el mismo Project y busca el request; presencia devuelve el recibo (con la revisión que dejó el comando), ausencia prueba rollback y el mismo request se puede reenviar y aplicar una sola vez, espera agotada da 503 outcome unknown. Un borrador nuevo usa descuento null, IVA none y payment_terms vacío; puede estar vacío; las tablas/API exigen consistencia de cada ítem existente. No hay autosave parcial de ítems con totales divergentes. El servidor recalcula todo y nunca acepta subtotal/neto/IVA/total calculados por cliente como autoridad.

### 4.3 Preparar PDF y emitir sin tx durante red/render

1. Autenticar y autorizar, validar el formato del comando y consultar primero su solicitud confirmada por tenant/request/actor/huella y pertenencia. Si ya existe idéntica, devolver el recibo sin exigir draft, revisiones actuales o proyecto activo y sin llamar branding, renderer ni S3. Otro cuerpo/actor produce 409. El recibo no reactiva enlaces; la lectura actual de quote es local a sus datos comerciales.
2. Solo para una solicitud nueva, leer revisión de quote/proyecto y snapshot tipado de empresa/cliente. El borrador ya tiene términos/validez propios: no reaplicar defaults de 002. Leer logo y materializar bytes fuera de la tx de publicación; si cambió durante la lectura y no se puede obtener, error recuperable sin emisión. Logo ausente explícito permite PDF sin logo; S3 roto no equivale a logo ausente.
3. Renderer recibe contenido y totales ya calculados, fecha candidata y vencimiento; pagina sin truncar y no interpreta HTML/URLs ni descarga recursos. Preview es efímero y no fija cliente ni crea documento/enlace.
4. Preparar PDF final, tamaño/digest y Put a una key exclusiva del intento fuera de la tx. No sobreescribir objetos. El candidato fija la fecha/instante de emisión, revalidado para el mismo día local al confirmar.
5. La tx final bloquea las referencias/roles antes de project y quote, pero difiere sus rechazos por archivo/actividad hasta reconocer el request. Primero, bajo el lock, vuelve a buscar el request: otro intento pudo haber confirmado mientras se renderizaba. Si existe idéntico, devolver su recibo antes de comprobar draft/revisiones actuales; compensar solo la key propia que se prueba no referenciada. Si aún es nuevo, comprobar cliente activo, estado no archivado, revisiones de proyecto/quote, identidad/moneda y día local; recién entonces insertar snapshot/documento/enlace, cambiar draft→sent y registrar comando/auditorías. Una única confirmación. HasEverSentQuote deriva de documentos confirmados incluso retirados; la emisión no cambia project.revision porque no muta su fila.
6. Rollback conocido permite intentar Delete del candidato. COMMIT incierto exige releer solicitud en otra tx después de tomar el mismo Project existente (INV-18); solo ausencia comprobada permite compensar ese intento. Resultado desconocido conserva objeto privado y devuelve 503. Nunca borrar el PDF ganador por compartir identidad lógica de presupuesto. Un replay confirmado con S3 caído, branding cambiado o revisiones posteriores sigue devolviendo éxito sin otra operación de red/render.

```mermaid
sequenceDiagram
    actor U as Usuario
    participant Q as quote
    participant R as Renderer local
    participant S as S3 privado
    participant D as PostgreSQL
    U->>Q: Emitir con request y revisiones
    Q->>R: Snapshot tipado y fecha candidata
    R-->>Q: PDF bytes
    Q->>S: Put key nueva del intento
    Q->>D: BEGIN referencias project quote
    Q->>D: Revalidar e insertar documento enlace estado audit
    alt falla una escritura
        Q->>D: ROLLBACK conocido
        Q->>S: Delete solo candidato no referenciado
        Q-->>U: Error recuperable sin envío parcial
    else COMMIT incierto
        Q->>D: tx nueva espera el Project y relee la solicitud
        Q-->>U: Resultado probado o 503 incierto
    else COMMIT confirmado
        Q-->>U: sent PDF y enlace para compartir
    end
```

Aplicación de ADR-011/036 y patrón de logo real, **sin copiar su logging de object_key**: los eventos de 005 nunca llevan claves ni error arbitrario de proveedor. Un objeto histórico emitido no se borra al descartar/cancelar/revocar; es evidencia comercial. No se incorpora al barrido de adjuntos retirados de ADR-037, cuyo dueño y consulta son distintos. Put fallido/compensación fallida puede dejar huérfano privado: inventario del proveedor, sin inventar un List en ObjectStorage.

### 4.4 Lectura pública y revocación

ADR-039 Proposed: token verificable HMAC-SHA256 con key dedicada de 32 bytes, propósito y versión cerrados; contiene locator tenant y link UUIDv7, más firma de 256 bits codificada base64url. La firma es la capacidad difícil de adivinar, el UUID no es un secreto. La key no es AUTH_HMAC_KEY y no se devuelve ni persiste en tablas de negocio. El link es reconstituible para replay sin guardar bearer en claro. Parsear longitud/formato y verificar firma en tiempo constante **antes** de abrir db.Tx o buscar empresa; tenant nunca viene de query/header adicional. HMAC incluye tenant, linkID y versión, con campos canónicos; modificar cualquier parte invalida. Solo el acceso a la fila del enlace/documento de ese tenant confirma vigencia. No hay bypass RLS/directorio privilegiado de tokens.

Ruta GET /api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf sin Authenticate, security vacía; no crea sesión ni usa cookies para otorgar acceso. No POST/PUT/approve público. 404 uniforme para firma/referencia inexistente/revocada/cancelada/invalidada; no redirige a login. GET válido deriva el documento de la fila; no acepta quote_id o object_key del solicitante. Fecha vencida no invalida acceso según P-2 A, pero jamás permite aprobación pública. Descarga como attachment application/pdf, nosniff, no-store, X-Robots-Tag noindex,nofollow,noarchive y Referrer-Policy no-referrer; sin ETag/304, rangos ni URLs S3 públicas. No incluye empresa/cliente en filename; usar PR-número.pdf.

Revocar exige quotes.links.revoke además de quotes.manage, request/revisión/motivo. Retiro efectivo es único y audita en misma tx. Se permite aun proyecto archivado; no reactiva el enlace, ni repetir envío/GET share lo recrea. Descargar ya iniciado puede terminar; toda nueva autorización posterior al COMMIT se rechaza. Un PDF descargado no es recuperable por el sistema. TTL de documentos/enlaces no se inventa: conservación histórica hasta política de retención futura aprobada.

### 4.5 Estados, retiro y moneda

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> sent: emisión confirmada
    draft --> discarded: decisión comercial
    draft --> cancelled: Admin con causa
    sent --> expired: día posterior a valid_until
    sent --> approved: Admin y capacidades reales
    expired --> approved: confirmación expresa y vigencia de identidad
    sent --> discarded: alternativa no elegida o retiro comercial
    expired --> discarded: retiro comercial
    sent --> cancelled: Admin con causa
    expired --> cancelled: Admin con causa
    approved --> sent: anular sin cobros ni ajustes vigentes
    discarded --> [*]
    cancelled --> [*]
```

expired es vista calculada de stored_status=sent, no escritura de scheduler. Si una aprobación anulada vuelve a sent con fecha pasada, la respuesta observable es expired; conserva sent_at/valid_until originales. No se extienden fechas para volver vigente un documento. approved no vence. discarded/cancelled no se rehabilitan; duplicar crea otra propuesta. La invalidación currency_change es propiedad irreversible ortogonal: stored_status sent puede verse expired o sent pero approvable=false, invalidated_at/reason presentes y enlace revocado. Nunca se confunde firma válida con documento aprobable.

**Proveedor real de CommercialLinks**: CheckIdentityChangeInTx consulta EXISTS de QuoteDocument (cualquier sent confirmado, aun discard/cancel) y el adaptador de 007 para HasCommittedLinks. Antes de 007 no hay hechos financieros pero sí puede haber sent. ChangeProjectCurrencyInTx, llamado por Update existente, no toma locks superiores ni abre otra tx: en project ya bloqueado ordena quotes por UUID, cambia currency de todos los draft sin convertir cents/medidas, recalcula tipos Money; invalida para siempre sent/expired de moneda anterior y revoca sus enlaces; conserva QuoteDocument y snapshot inmutable. Descartados/cancelados ya no son aprobables y sus documentos/enlaces conservan retiro. Marca quote.revision en cambios reales y audita ids/campos/causa codificada, jamás motivo libre. Vuelta de moneda no limpia invalidated_at; el siguiente presupuesto debe tener identidad/fechas propias. Resultado alimenta warnings existentes de 004. Cualquier falla vuelve al runner de 004 y revierte borradores, invalidaciones, enlaces, project.currency, historial, revisión y auditorías. La entrega es incremental y nunca vacía (DD-16): desde la fase 1 recodifica borradores y rechaza como error los estados que todavía no sabe tratar; la fase 2 suma ítems y descuento; la fase 3, los retiros; la fase 5, envíos e invalidación.

Archivar un proyecto conserva estados/documentos/enlaces existentes; no cancela ni genera dinero. Todos los comandos comerciales nuevos exigen proyecto activo, excepto cancelación/revocación y anulación correctiva según P-2. Restaurar no revive descartados/cancelados/links revocados. Para cliente erróneo: cancelar/anular con causa (si hay aprobación, primero su anulación integral), archivar y crear otro proyecto; el histórico HasEverSentQuote nunca vuelve false. No se transfiere deuda ni se edita el PDF.

### 4.6 Aprobación financiera — BLOQUEADA hasta implementar 006/007 y 004 F 7/F 8

Para solicitudes nuevas, disponibilidad efectiva exige: base operation/cash de 006 implementada, con el CHECK owner-kind ampliado por la migración de 005 para (quote, quote_approval); `ApprovalLedger` real de 007; 004 fase 7 (FinanceSnapshot con Source, fuente approved_quote aceptada, CommercialLinks compuesto) y fase 8 (`ApplyQuoteApprovalInTx`) aprobadas, implementadas y revisadas. Instalar 007 no basta para anunciar aprobación. Todas las rutas se registran desde el primer slice; approve/void responden 409 invalid_state y capabilities false antes de cualquier escritura. Error de proveedor instalado es 503, jamás capacidad falsa ni cero.

Antes de exigir capacidades o precondiciones de una aprobación nueva, reconocer una solicitud confirmada por actor/huella/pertenencia y devolver su recibo sin consultar proveedores. Repetir la búsqueda bajo lock antes de escribir.

Secuencia obligatoria para un comando nuevo (plan de 004§4.7, orden de ADR-043/045, contrato de 007 §6):

1. Permisos quotes.manage + quotes.approve + projects.manage. BEGIN de la única db.Tx de la empresa.
2. Locks en orden: party y rol customer del proyecto con `LockCustomerForQuoteInTx` (devuelve disponibilidad sin rechazar archivado) → Project con `LockCommercialProjectInTx` → quotes del proyecto por UUID. Nada se escribe antes de tomar el Project (INV-18). No se toma CashBook: aprobar no mueve caja.
3. Lookup final del request bajo esos locks; replay idéntico (incluye schedule y reference) devuelve su recibo.
4. Validar comando nuevo: documento emitido vigente por identidad/moneda (confirm_expired solo vence fecha, no invalidación), cliente activo, proyecto no archivado, revisiones esperadas, total>0, ningún approved vigente. `ApprovalGuardInTx` informa la fuente actual: `SourceKind` none permite seguir; ongoing o approved_quote responden 409 (PA-1 para ongoing). La guarda de 007 sigue siendo autoridad: `ApproveQuoteInTx` revalida la fuente única bajo el mismo Project.
5. `ApproveQuoteInTx(ApprovalFact)`: 007 crea, con el mandato tipado de quote y en esta tx, la única Operation (owner quote, kind quote_approval, effective_on = día local de la empresa según PA-2 default), la `ProjectFinancialSource` approved_quote (quote_id, document_id, base = total del QuoteDocument, referencia opcional, origin_module quote y origin_command_id = request_id con su huella financiera) y la entrada +total del libro customer en la moneda del documento, con su auditoría financiera. No crea CashMovement, costo ni `operation_commands`: el recibo HTTP es el de quote_commands y la correlación única `origin_module`+`origin_command_id` de 007 impide un segundo efecto sin recibo competidor. Devuelve `ApprovalOperation{OperationID, SourceID}`.
6. quote inserta QuoteApproval con ese operation_id, pasa el documento a approved, descarta alternativas draft/sent/expired y revoca sus enlaces (no reescribe discarded/cancelled) y registra sus eventos.
7. Siempre `ApplyQuoteApprovalInTx(ctx,tx,principal,projectID, QuoteApprovalInput{ExpectedRevision,ApprovalOperationID,Schedule})`, también sin plan. 004 lee `SnapshotInTx` (sin locks nuevos) y exige Source approved_quote con ese OperationID y QuoteID; materializa porcentajes sobre ese Amount, conserva el plan si se omite y aumenta la revisión de proyecto una sola vez.
8. Recibo en quote_commands y auditoría comercial de 005; las de 007 y 004 son propias, sin duplicarlas. Un COMMIT del runner único.

**Sin segunda autoridad financiera.** La deuda y el monto del proyecto viven solo en 007 (fuente y entradas, derivados por tombstone). quote guarda el total del documento como dato comercial que alimenta `ApprovalFact` y la identidad de operación, nunca saldo/cobrado ni una copia del monto vigente; 004 nunca recibe el monto desde quote: lo lee del snapshot de 007 en la misma tx. Si los totales divergen (documento vs base de la fuente) es un error de integridad 500, no un ajuste.

```mermaid
sequenceDiagram
    actor A as Admin
    participant Q as quote 005
    participant L as ledger 007 real
    participant P as project 004 real
    participant D as PostgreSQL
    A->>Q: Approve con request revisiones referencia plan opcional
    Q->>D: BEGIN rol customer project y quotes
    Q->>D: Replay o validar documento y estados
    Q->>L: ApprovalGuardInTx sin locks nuevos
    Q->>L: ApproveQuoteInTx con ApprovalFact
    L->>D: Operation quote_approval fuente approved_quote y entrada cliente
    Q->>D: Approved alternativas discard enlaces revocados
    Q->>P: ApplyQuoteApprovalInTx siempre mismo tx
    P->>L: SnapshotInTx fuente recién escrita
    P->>D: Plan opcional revision auditoría
    alt falla cuota libro o cualquier auditoría
        Q->>D: ROLLBACK de 005 007 004
        Q-->>A: Sin deuda ni plan parcial
    else válido
        Q->>D: recibo y COMMIT único
        alt respuesta de COMMIT incierta
            Q->>P: tx nueva de hasta 5 s espera el Project
            Q->>D: lookup del request de 005
            Q-->>A: Recibo probado, no registrado o 503 outcome unknown
        else confirmado
            Q-->>A: Resultado y project_revision
        end
    end
```

Reenvío idéntico devuelve la identidad/resultado de aprobación confirmado sin otra deuda ni reemplazo de cuotas, incluso si el plan cambió luego; resultado lleva revisiones **del comando**, no promete ser la ficha actual. La pantalla puede releer después. Mismo request con otro plan/cuerpo/actor devuelve 409; no lo trata como nuevo comando. Nueva aprobación con revisión vieja o dos simultáneas: un ganador; una sola fuente/deuda. COMMIT incierto se reconcilia por solicitud de 005 esperando el Project existente (tabla de 007 DD-3), sin replay automático del callback. Test real final de 005 es obligatorio; sustitutos usados para contrato unitario de 004 no lo cierran.

Mover etapa sigue siendo una elección explícita posterior de 004 con su nueva revisión. El resultado ofrece next_stage_id si existe y es apropiada, pero aprobar no la mueve implícitamente; evitar meter una acción no confirmada en el mismo comando. Si el usuario exige movimiento en un paso, debe agregarse a la propuesta y al protocolo transaccional antes de implementar.

### 4.7 Anulación de aprobación — BLOQUEADA hasta el delta de retiro de 004 F 8 (AP-T1 decidida a)

**Una sola puerta.** La aprobación tiene dueño quote: se anula solo por `POST /quotes/{quoteId}/void-approval`. `POST /operations/{id}/void` de 006 responde 409 invalid_state para owner quote después de movements.void y pertenencia, sin tombstone, comando ni auditoría (006 DD-8, V9). quote no implementa `VoidOwner` de 006.

Admin con quotes.manage + projects.manage + quotes.approve + movements.void (007 DD-7 exige projects.manage + movements.void y quote agrega quotes.approve). Secuencia de un comando nuevo, en la misma db.Tx:

1. Lookup temprano y **preparación sin locks de las referencias propias** (DD-15): quote, su project_id inmutable, el customer del proyecto (fijo desde la primera emisión, INV-6) y la aprobación vigente con su operation_id. Esas filas determinan todos los niveles superiores de la anulación. Después, locks rol customer → Project → quotes por UUID (mismo orden que aprobación y cobros); lookup final bajo Project.
2. Validar que approval_id es la aprobación vigente del quote (sin cierre) y las revisiones esperadas, y que las referencias preparadas coinciden con las bloqueadas; si no, 409 (una aprobación ya anulada o reemplazada no es no-op en esta ruta: el estado del presupuesto ya cambió). Nunca se toma un rol o Project distinto del preparado.
3. `ApprovalGuardInTx(projectID)` bajo el Project ya tomado: `SourceKind` approved_quote y `SourceOperationID` = operation_id de la aprobación; si difieren es violación de integridad entre módulos (500 + alerta), no conflicto de usuario. `HasActiveReceipts` (EXISTS de cobros vigentes imputados, incluidos los compensados por rechazo de 010; no collected neto) → 409 hasta **anular y recargar** cada cobro; `HasActiveAdjustments` → 409 hasta anular los ajustes en 004 (P-4 A). Cobros y ajustes anulados no bloquean; costos no bloquean ni se tocan. Un cobro concurrente toma el mismo Project, así que la guarda no puede quedar obsoleta antes del COMMIT.
4. `VoidQuoteApprovalInTx(VoidApprovalFact)`: 007, dueño de la guarda, la revalida y recorre el protocolo de 006: `PrepareVoidInTx` devuelve referencias de caja **vacías por construcción** (la aprobación nunca publica caja), por eso corre ya bajo los locks de 005 sin descubrir niveles superiores; si no fueran vacías, ErrIntegrity antes de Validate (DD-15, delta defensivo a 007) → `ValidateVoidInTx` (cash toma CashBook; orden projects → quotes → CashBook de ADR-043) → `operation.MarkVoidedInTx` (tombstone único con motivo/autor/UTC) → `ApplyVoidInTx` (sin efectos de caja). La fuente approved_quote y su entrada dejan de contar por vigencia derivada; no hay UPDATE ni entrada inversa, ni caja de 006.
5. `RetireQuoteApprovalInTx` (delta propuesto de 004 F 8, §7): lee `SnapshotInTx` en esta tx y exige que la fuente de esa operación ya no esté vigente; cierra el plan vigente como removed con autor/UTC conservando versiones, cuotas y base (si no había plan, no cierra nada); aumenta project.revision una vez y audita en 004. No borra ni edita versiones anteriores y no reinterpreta `ApplyQuoteApprovalInTx` como anulación.
6. quote cierra QuoteApproval (misma tx que el tombstone), vuelve a sent conservando documento/fecha (observable expired si corresponde), registra el evento approval_voided con motivo, el recibo y su auditoría. COMMIT único; COMMIT incierto se reconcilia esperando el Project.

quote no reactiva otras alternativas ni enlaces revocados; si el propio enlace estaba activo puede seguir leyendo el mismo PDF (P-2 A), y si estaba revocado no se reabre. Se conserva reference de la aprobación anulada en su registro histórico; una nueva aprobación informa otra referencia opcional. Se puede reaprobar el mismo documento si sigue válido según moneda/identidad; se crea nueva operación de 007 y nueva identidad de aprobación, nunca se desanula un movimiento. Por historia de aprobación/plan, HasCommittedLinks sigue true (no filtra anulados) y bloquea cambiar cliente/moneda aun después de anular. Anular toma CashBook un instante aunque no haya caja: se acepta a cambio del protocolo único (ADR-042).

## 5. Invariantes

### 5.1 Existentes que se preservan

| ID | Garantía y evidencia real | Aplicación de 005 |
|---|---|---|
| EXIST-1 | db.TxRunner liga empresa una vez con SET LOCAL, no reintenta callback ni expone Commit | Puertos InTx reciben misma tx; una confirmación; reconciliación por comando. |
| EXIST-2 | RLS/rol empresa y FK compuestas, ADR-005/031/034 | Ninguna consulta global de negocio; token verifica tenant antes de rol. |
| EXIST-3 | links.go separa HasEverSentQuote de HasCommittedLinks | Historia de documentos y de libro/planes, sin sustituir por estados actuales. |
| EXIST-4 | Update de 004 llama ChangeProjectCurrencyInTx bajo LockProject antes de currency/history/audit | Proveedor real de 005 propaga todo error al mismo runner; no confirma parcial. |
| EXIST-5 | NO KEY UPDATE/orden referencias→project y guardas sin lock inverso; DD-40 de 001/003 | quote no toma settings/party después de project; ningún FOR UPDATE en FK; quotes se bloquean después de projects y antes de CashBook (ADR-043). |
| EXIST-6 | Money de 002/ADR-029 hasta MAX_SAFE; Finance no inventa cero | Valor propio quote compatible y Money compartido en contrato, math/big para intermedios. |
| EXIST-7 | outbox/Mailer existentes no prueban soporte de PDF adjunto | P-5 A solo mailto enlace; B requiere diseño nuevo y no se simula. |
| EXIST-8 | objectstore privado, Put antes de referencia y COMMIT incierto en logo/adjunto | Snapshot PDF y compensación conservadora; no URL prefirmada ni borrado por error genérico. |
| EXIST-9 | authz matriz estática, logging patrón/no body y contrato.Documents 001–004 | Delta permisos coordinado, rutas públicas fuera de Authenticate, agregar 005 al loader en implementación. |
| EXIST-10 | project.NewService no arranca con el proveedor financiero instalado y `Links` igual a NoCommercialLinks (project.go:111, 004/DD-5, fail closed) | Se preserva y se generaliza (ADR-048): con Finance disponible exige cobertura de ledger; quote.NewService exige cobertura de quotes. El chequeo por tipo deja de ser suficiente en cuanto `Links` es el proveedor de quote. |

### 5.2 Nuevas

| ID | Propiedad verificable | Prueba responsable |
|---|---|---|
| INV-1 | Tenant en filas/referencias; acceso público exacto solo documento del enlace | B101/B501/B601 |
| INV-2 | Número único tenant, request confirmado único, nunca reutilizar número confirmado | B101/B301 |
| INV-3 | Cálculo entero exacto, redondeo por ítem, descuento≤subtotal y total dentro MAX_SAFE | B201/B202 |
| INV-4 | Catálogo/defaults son copias; sin cambio persistido ni actualizaciones retroactivas | B201/B401 |
| INV-5 | Documento emitido único/inmutable, PDF no cambia por logo/identidad posteriores | B401/B501 |
| INV-6 | Primera emisión confirmada fija cliente para siempre | B503/B703 |
| INV-7 | Cambio de moneda atómico recodifica draft e invalida enviados, revoca links sin rehabilitar | B107/B203 (borradores), B303 (retiros), B503/B703 (enviados) |
| INV-8 | Documento/enlace/estado solo confirmados después de Put; incertidumbre no borra evidencia | B501/B502 |
| INV-9 | Solo Admin aprueba/anula/cancela/revoca; Operador ve precios comerciales sin finanzas sensibles | B101/B501/B601/B701 |
| INV-10 | Ninguna aprobación sin base 006 con catálogo quote, ApprovalLedger de 007 y frontera de 004 F 7/F 8 reales; fallo instalado nunca falso cero | B105/B701 |
| INV-11 | Aprobación+alternativas+Operation única+fuente+deuda+cuotas+auditorías en una tx, replay incluye plan | B701/B703 |
| INV-12 | Una fuente vigente por proyecto (autoridad 007 bajo Project) y un approved por proyecto (defensa 005); reintento no duplica movimientos ni reemplaza plan | B701/B703 |
| INV-13 | Void exige ausencia de cobros vigentes y de ajustes vigentes por existencia (ApprovalGuard bajo Project), no neto cero; anulación íntegra por el tombstone único; plan retirado conserva versiones | B801/B803 |
| INV-14 | Revisión obsoleta no pisa cambios; todos los escritores financieros del proyecto toman su lock | B203/B503/B703/B803 |
| INV-15 | Público sin sesión ni mutación, revocado falla 404 antes de S3, sin cache/indexación | B501/B601 |
| INV-16 | Logs/audit sin importes/textos/token/firma/key/telefono/email/digest/URL | B601/B602 |
| INV-17 | expired derivado no muta en GET ni cambia fechas, inválido por moneda jamás aprobable | B301/B503/B703 |
| INV-18 | Todo comando de 005 que persiste efectos (incluido el PUT de borrador) lleva request_id y recibo, toma el Project existente antes de su primera escritura y lo retiene hasta el fin; la reconciliación de COMMIT incierto espera ese mismo Project antes de buscar el request. Nunca espera el Quote nuevo ni el contador, y el contador existe antes del comando (INV-20 de 007). | B101/B203/B301/B501/B703/B803 |
| INV-19 | Owner quote/kind quote_approval: la única puerta de anulación es void-approval; la ruta común de 006 responde 409 sin efectos y el slot de comprobantes de 006 no admite quote | B703/B803 |
| INV-20 | La vigencia de una aprobación deriva del tombstone de su Operation; el cierre de QuoteApproval se escribe en la misma tx que el tombstone, cierre ⇔ tombstone, y nunca se desanula | B801/B803 |
| INV-21 | Sin segunda autoridad financiera: quote no guarda saldo ni monto vigente; 004 lee el monto del snapshot de 007; base de la fuente = total del documento aprobado | B701/B703 |
| INV-22 | La anulación prepara sin locks las referencias propias que fijan todos sus niveles superiores; las de caja de una quote_approval son vacías y, si no lo fueran, se aborta antes de CashBook; ningún lock de proyecto/rol/cuenta se toma después de CashBook (DD-15, ADR-043) | B803 |
| INV-23 | Con 005 instalado, la guarda `project.CommercialLinks` cubre quotes; con el libro instalado, cubre ledger. Ningún despliegue que instale un módulo capaz de crear vínculos compone NoCommercialLinks ni un proveedor que no lo cubra: el proceso no arranca (DD-16, ADR-048) | B107 (CL-13) |
| INV-24 | Al confirmar cualquier transacción, todo draft tiene la moneda actual de su proyecto, también en sus ítems y descuento por importe: el alta la lee bajo el Project lock y el cambio de moneda de 004 recodifica los drafts en su misma transacción (DD-16) | B107/B203/B301/B303 |

No se altera autoridad monetaria ni archivo de 004. Se propone el cambio explícito de permisos de 001, la nueva semántica local de 005 P-2…P-5, los deltas de 004 F 7/F 8 de §7, el delta aditivo de 004 de ADR-048 y el delta defensivo a 007 de DD-15. Ningún ADR Accepted se edita.

## 6. Decisiones locales (DD-n)

### DD-1 — Partición y capacidades → P-1, ADR-035

P-1 B exigía primero diseñar/aprobar 006/007 (hecho el 2026-12-19) y luego revisar/aprobar el conjunto 005 antes de ejecutar cualquier fase; esta revisión del 2026-12-27 aplica la compatibilidad y queda pendiente esa aprobación. Núcleo fases 1–6 autónomo en su entrega técnica; approval false y void_approval false hasta proveedores completos. Rutas futuras registradas con x-dependencies y rechazo 409 después de autorización/pertenencia, antes de escribir. No dar por aprobado un presupuesto comercial sin deuda; estado sent es suficiente hasta activación.

### DD-2 — Agregado y concurrencia

quote revision int64 segura desde 1, PUT completo con revisión y nombres funcionales. request_id UUID del cliente para create/duplicate/replace/send/discard/cancel/revoke/approve/void; huella SHA256 de representación tipada/normalizada incluye tenant, actor, comando, recurso, revisiones, referencia y presencia/contenido íntegro del plan; para replace, el contenido completo del borrador. Ausente no equivale a plan vacío/null. Mismo request idéntico guarda resultado comercial del comando; diferente 409. No se loguea huella. Una corrección nueva de draft con contenido idéntico y revisión actual es no-op (sin audit/revision) que registra igual su recibo con la revisión vigente; revisión vieja sigue 409.

Orden global de 004/ADR-043 conservado: tenant_settings si se necesita lock → parties UUID → party_roles → quote counter (alta/duplicación) → projects UUID → quotes UUID → CashBook (solo al anular, lo toma cash) → documento/link/operación → auditorías. Preparación PDF/logo sin conexión abierta; lecturas de catálogo/defaults no adquieren locks tardíos. Cambiar catálogo no cambia copias existentes; copia al seleccionar puede diferir de catálogo actual y es esperable. No retener lock de proyecto durante red ni render.

**Fila que espera cada reconciliación (INV-18).** Regla de 007 INV-20: una fila confirmada antes de la tx original y tomada por ella antes de su primera escritura.

| Comando de 005 | Fila que espera | Por qué sirve / filas descartadas |
|---|---|---|
| create, duplicate | Project (el del pedido o el del origen duplicado) | Existe antes y se toma antes de escribir. Descartadas: el Quote nuevo (invisible hasta el COMMIT, inexistente tras ROLLBACK) y el contador (de toda la empresa; además no debe nacer en esa tx). |
| replace (PUT de borrador) | Project del presupuesto | Ya existía y se toma antes de reemplazar ítems/condiciones. El Quote también existía, pero el Project es la fila común a todos los comandos de 005 y evita un segundo protocolo. |
| send, discard, cancel, revoke_link | Project del presupuesto | Ya existía; se toma después de referencias/rol y antes de escribir. |
| approve, void_approval | Project del presupuesto | Tabla de 007 DD-3. No CashBook: quote no lo bloquea por su cuenta y el Project retenido prueba que terminó toda la tx, caja incluida. |

La reconciliación usa contexto independiente de hasta 5 s, el accessor de project que no rechaza archivado, y no vuelve a tomar rol ni contador.

**Cobertura del protocolo (revisión 2026-12-28).** Todo endpoint de 005 que persiste efectos lleva request_id y recibo: create, duplicate, replace, send, discard, cancel, revoke_link, approve y void_approval. No lo llevan, por no persistir nada, preview (PDF efímero, sin S3 ni estado), GET pdf, GET share (no crea ni renueva enlaces) y el GET público. `EnsureQuoteCounter` es una tx técnica idempotente sin efecto de negocio: repetirla tras una respuesta perdida es inocuo. `ChangeProjectCurrencyInTx` corre dentro del comando Update de 004 y su resultado incierto lo resuelve 004 como dueño de ese comando; 005 no agrega recibo propio.

### DD-3 — Ítems y catálogo → P-3

Unidades mismas de settings: unit/square_meter/linear_meter/hour/other; other requiere etiqueta 1..20. Cantidad y medidas se exponen como string decimal canónico positivo, hasta 2 decimales, mínimo 0,01 y máximo 1.000.000; almacenadas como entero escalado 100 bigint (rango 1..100000000). Nunca JSON number fraccional ni float. square_meter exige width_m/height_m y prohíbe length_m; linear_meter exige length_m y prohíbe width/height; otras prohíben medidas. No convertir una dimensión ausente en 1 silenciosamente. Ítem libre o selección de catalog_item_id activo: la selección copia name/description/unit/unit_label/precio si compatible; usuario puede editarlos. Se guarda referencia opcional y copia de todo lo usado. Catálogo archivado no se ofrece a nuevas selecciones; ítems ya copiados siguen válidos y duplicables. No importar store de 002 ni mover ahora Money a plataforma.

Ayuda de conversión: cliente usa precio de referencia de 002 y un valor transitorio o ambos importes como ayuda; solo envía unit_price final con moneda proyecto. Si no hay referencia compatible exige precio final. No hay endpoint de cotización ni campo exchange_rate/conversion_rate en tablas, payloads, auditoría o huellas persistidas. El presupuesto no es en sí una operación financiera entre monedas: el precio de referencia sigue en catálogo en su moneda y el precio acordado se copia en la del proyecto.

### DD-4 — Cálculo → P-3, ADR-029

Especificación matemática, no implementación: base de ítem = cantidad × precio unitario; m² agrega ancho × alto y lineal agrega longitud. Escala 100 por cada factor cantidad/medida: denominador 100 para otras unidades, 10000 para lineal y 1000000 para m²; 0,01 × 0,01 × 0,01 conserva base 0,000001 hasta multiplicar precio. Redondear una vez cada ítem a centavo con mitad hacia arriba; subtotal = suma de líneas redondeadas. discount_cents = importe o redondeo(subtotal×basis_points/10000); net = subtotal−discount; tax = redondeo(net×vat_basis_points/10000) salvo none; total = net+tax. **Descuento siempre antes de IVA.** Descuento omitido/null equivale a ninguno, porcentaje 0/importe 0 no altera; nunca dos modalidades. Vat none distinto de rate 0; admitidas 1050/2100. Cero en referencia/precio/ítem válido, total positivo para emisión/aprobación. No redondear superficie intermedia ni sumar valores sin redondear. Multiplicaciones/acumulación usan enteros comprobados (math/big estándar donde haga falta), validan cada salida 0..MAX_SAFE antes de persistir/responder; overflow 422 atómico. Formatos decimales sin exponentes/signos/separadores; campo inválido 422 invalid_format, JSON number en string 400.

### DD-5 — Numeración y búsqueda

Counter por tenant bajo NO KEY UPDATE, incrementado en misma tx que alta; no MAX(number)+1 ni secuencia global. La fila del contador existe antes del comando (DD-2, INV-18): migración para empresas existentes y `EnsureQuoteCounter` idempotente en tx previa separada para una nueva; el comando de alta nunca la crea. UNIQUE tenant/number, continúa PR-10000. Rollback no consume alta confirmada; cancelación/descarte conserva número. No prometer correlativo fiscal sin huecos. UUIDv7 de recurso independiente. Lista solo por proyecto, number DESC,id DESC; limit 1..100 default 20, offset 0..1000000 y has_more por limit+1. Filtro status enum calculado incluye expired, no busca textos personales ni agrega q. GET quote autoriza proyecto/tenant sin joins a otros roles.

### DD-6 — Documento y fechas → P-2, ADR-038

Corregir enviado = **duplicar → editar → enviar**. POST duplicate ya satisface la aclaración del usuario y admite draft/sent/expired/discarded/cancelled e invalidado por moneda. Crea un draft editable en el mismo proyecto activo con todos los ítems (IDs nuevos), título, descuento, IVA, validez en días, condiciones estructuradas y textos copiados; no vuelve a leer defaults ni precios del catálogo. Otro UUID/número/created_at, sin documento/enlace/aprobación/referencia monetaria de aprobación ni motivos de retiro/invalidation heredados. Al enviarlo tendrá sent_at/issued_on/valid_until propios, nunca los del original. El origen queda intacto incluso después del nuevo envío; su descarte/cancelación es una acción explícita con permisos/causa, no parte de duplicate. Un comando combinado introduciría el retiro automático de una alternativa que el usuario no pidió, por eso no es necesario ni abre una pregunta adicional.

Si la moneda original difiere de la actual, recodifica todos los Money copiados (incluido descuento por importe) sin convertir sus centavos y recalcula totales. Responde warning **draft_quotes_currency_changed**, reutilizando el aviso de revisión de precios de 004; no se persiste tipo de cambio ni se exige un nuevo paso de aprobación de precios. El aviso pertenece al resultado confirmado del comando, se conserva en QuoteCommand y su replay aun si después cambia la moneda. Condiciones de fecha fija se copian como condición comercial; no se confunden con el vencimiento del documento nuevo.

Validez copiada 1..365 de 002 al crear salvo edición explícita. created_at propio del nuevo quote; sent_at UTC de emisión; issued_on y valid_until fechas de empresa con timezone copiada al emitir. valid_until = issued_on + validity_days; válido inclusive ese día; expired desde siguiente día local usando zona congelada de emisión para estabilidad documental. Cambiar timezone de empresa después no reescribe validez del enviado; filtro/approve usa esa zona del documento. Esta precisión de día pertenece a P-2 A. Previsualización es efímera/sin S3 y muestra borrador; emisión tiene objeto único+snapshot tipado. No OCR/HTML headless ni imágenes de ítems.

### DD-7 — Tokens y revocación → ADR-039

Capacidad firmada de lectura con key dedicada y versión, verificación antes de tenant. Endpoint get share solo entrega el mismo enlace activo, no rota ni reactiva. Replays reproducen firma sin persistir token completo. Rotación ordinaria conserva key anterior mientras haya enlaces activos de esa versión; rotación por incidente puede invalidar masivamente y requiere notificación operativa, sin prometer reemisión automática. No reutilizar secretos de sesión, ni concatenaciones ambiguas. Solo operaciones autenticadas generan enlaces; no hay acceso público a cabecera/lista/cliente.

### DD-8 — Permisos → pedido actual, ADR-041

**Decisión confirmada: Operador no puede aprobar; solo Administrador aprueba.** La separación técnica de permisos y el resto de la matriz siguen propuestos: quotes.manage/projects.manage ambos roles para recursos; quotes.approve Admin para aprobación; quotes.cancel Admin para cancelación; quotes.links.revoke Admin para revocación; void exige además movements.void, coherente con la ruta propia que pide 007 DD-7. Descartar es una decisión comercial accesible ambos, con motivo opcional para draft pero obligatorio para sent/expired por trazabilidad; no sustituye cancelación correctiva de cliente erróneo. DTOs de quote contienen precios propios sin saldos/costos/márgenes; nadie obtiene movimientos de 007 por acceder al presupuesto. capabilities del servidor por permiso/estado/dependencia; no inferir permisos mirando string role en handler. Matriz FR-007 de 001 y enum Permission deben actualizarse coordinados en fase 1 tras aprobación del diseño 005 y del delta técnico; la exclusión del Operador de aprobar ya está confirmada; este cambio documental no los edita.

### DD-9 — Condiciones comerciales y pago → P-4

terms y observations texto plano 0..2000, defaults de 002 se copian a terms. payment_terms opcional estructurado de 1..60 líneas, basis_points 1..10000 cada una y suma 10000, description 0..120 y vencimiento fixed_date/approval_offset/delivery_offset (offset 0..3650 días); sin mezcla de modos. Se puede omitir por completo (lista vacía). Precarga de aprobación genera solo borrador cliente de ScheduleDraft; el usuario resuelve fechas y confirma. El POST approve acepta schedule con exactamente las variantes ScheduleAmountInput/SchedulePercentInput del contrato de 004, sin expected_revision interno; el expected_project_revision exterior alimenta 004. No se envía texto libre a un parser. 004 acepta suma cuotas distinta del monto y advierte diferencia: no se endurece ni se ajusta su redondeo sin aprobación de 004. approval_offset parte de la fecha efectiva de la aprobación (PA-2).

### DD-10 — Canales → P-5

P-5 A: send registra que el documento quedó emitido, no aceptación del destinatario ni entrega verificada. get share responde public_pdf_url, whatsapp_url y email_url opcionales según contacto actual de 003 (teléfono principal derivado); se construyen con URL encoding y destinatario validado, sin arbitrariedad de esquema/header CRLF. No servidor→WhatsApp ni servidor→SMTP, sin envío automático. email_url usa mailto con enlace; no adjunta bytes. Alternativas con adjunto analizadas en research. Número inválido/ausente deja whatsapp_url null, email ausente deja email_url null; copiar enlace/descargar siguen disponibles. Usuarios controlan envío en su aplicación.

### DD-11 — Anulación y fuente → P-4, ADR-042/045

Historial quote_approvals append-only con cierre único voided_at/by; operation_id con FK compuesta a la Operation de 006 fijando owner quote, nunca updates de amount/entry. La vigencia la decide el tombstone de esa operación (INV-20): el cierre de quote_approvals es una marca comercial escrita en la misma tx que el tombstone, que existe para el UNIQUE parcial sin JOIN a una tabla ajena (el mismo motivo por el que 007 descarta índices parciales con JOIN a tombstone). El motivo vive en el tombstone (autoridad de 006) y en el evento approval_voided de 005, que lo muestra como historia comercial; quote_approvals no guarda una tercera copia. UNIQUE parcial por quote y proyecto evita dos aprobaciones vigentes. No es un segundo libro. Libro asegura única fuente base vigente incluso ongoing; proyecto ongoing no se puede convertir aprobando encima (PA-1). Para adoptar otra base primero resolver su operación original en el módulo dueño según diseño de 007, no consolidar aquí deuda nueva silenciosa. Historial de aprobación/plan mantiene compromiso para 004 aunque se anule.

### DD-12 — Contrato y límites

[contracts/openapi.yaml](contracts/openapi.yaml) es canónico para API y tipos cliente, no ui.md ni structs derivados. Referencias Money/Problem/responses de 001; Schedule inputs de 004. Rutas adicionales sin colisiones; no duplica `/operations/{id}/void` ni `/operations/{id}/attachments` de 006. JSON actual máximo 65.536 bytes se conserva con 50 ítems. Los caracteres se cuentan por runas, pero el cuerpo por bytes UTF-8 reales, incluidos estructura y escapes JSON: 50 descripciones de 500 caracteres de cuatro bytes ya suman 100.000 bytes sin el resto de campos. Por eso 50 ítems no garantiza que todos los textos/60 condiciones máximos entren; el límite de cuerpo independiente manda y se comunica 413. No aumentar globalmente el tamaño. Pruebas de 65.535/65.536/65.537 bytes, Unicode y escapes, y de 49/50/51 ítems con cuerpos que aíslen cada límite; perf de 50 ítems con textos distribuidos y payload ≤64 KiB. No generar código ni configurar loader en diseño; fases de implementación agregan 005 a contract.Documents y pruebas de rutas. No editar web/redocly.yaml aquí.

### DD-13 — Coordinación con Operation y ApprovalLedger → ADR-042/045

quote es el coordinador completo (owner) de la aprobación, pero no escribe tablas de operation, cash ni ledger: 007 crea la cabecera con el mandato tipado de quote y aplica el protocolo de anulación. Así hay un solo camino de código para guardas de deuda (las de 007) y un solo dueño de la puerta (005). quote_commands sigue siendo el recibo HTTP del request completo (plan y referencia incluidos); 007 solo guarda la correlación origin_module+origin_command_id y su huella financiera, sin `operation_commands` ni otro recibo que pudiera confirmar una aprobación sin cuotas. La migración de la fase 7 de 005 amplía el CHECK owner-kind de 006 con (quote, quote_approval) y agrega las FK de `project_financial_sources.quote_id/document_id` hacia sus tablas, como delegan los diseños aprobados de 006/007; antes de eso la base rechaza esas filas.

Alternativas descartadas: que quote cree la cabecera y llame directamente a operation/cash (dos módulos escribiendo hechos financieros y guardas duplicadas); que la ruta común de 006 despache también al dueño quote (dos puertas con permisos y guardas distintas, rechazado en 006/007 M-3); registrar un `operation_commands` además de quote_commands (recibo competidor que podría confirmar deuda sin plan).

### DD-14 — Proyecto con fuente ongoing → PA-1 A (decidida 2026-12-28)

Un proyecto dado de alta en curso ya tiene fuente base vigente y anular esa fuente lo archiva de forma terminal (007 DD-7). El diseño permite crear, enviar, duplicar y retirar presupuestos en él, pero approve responde 409 invalid_state y capabilities.approve=false con motivo de fuente existente, sin escribir. Cualquier otra conducta (p. ej., que aprobar cree un ajuste addition) es una decisión de producto abierta y requiere delta a 004/007; no se implementa por convención.

### DD-15 — Preparación de referencias de la anulación antes de los locks → ADR-042/043, 006 §7, 007 §4.6/§6 — requiere aprobación técnica AP-T1

**Contexto.** ADR-043 («Anulación prepara todas las referencias inmutables sin locks, toma niveles en orden y revalida. No descubre luego otro proyecto/rol superior»), el protocolo de 006 §7 (paso 1) y los diagramas de 006 §4 y 007 §4.6 ubican `PrepareVoidInTx` antes de los locks superiores. Pero 007 §6 publica `VoidQuoteApprovalInTx` como una sola llamada que recibe «locks superiores ya tomados» y ejecuta `PrepareVoidInTx` adentro. 005 no puede cumplir el texto literal con esas firmas: no puede llamar a `VoidQuoteApprovalInTx` antes de sus locks (la guarda y la revalidación de 007 necesitan el Project tomado, y el lookup final de 005 ocurre bajo el Project) ni llamar a `cash.PrepareVoidInTx` por su cuenta (DD-13: quote no importa cash). Hoy no hay deadlock posible porque las referencias de caja de una quote_approval son vacías, pero el protocolo queda formalmente incompatible.

**Decisión propuesta.** La preparación previa a los locks se cumple en dos partes, sin cambiar ninguna firma de 007:

1. **Referencias del dueño (005), antes de los locks y sin locks.** En la misma db.Tx, después del lookup temprano, 005 lee el quote, su project_id inmutable, el customer del proyecto (fijo desde la primera emisión, INV-6; toda aprobación tiene documento emitido) y la aprobación vigente con su operation_id. Esas filas fijan **todos** los niveles superiores que la anulación necesita: rol customer, Project y quotes del proyecto. Se revalidan bajo lock (§4.7 paso 2); si no coinciden, 409 o integridad 500, nunca un lock superior nuevo.
2. **Referencias de caja (006), dentro de `VoidQuoteApprovalInTx`, ya bajo los locks.** Para owner quote/kind quote_approval son vacías por construcción: la aprobación nunca publica CashMovement (`ApproveQuoteInTx` no llama a PostInTx; 007 §4.6 y data-model §4). Una lista vacía no agrega proyecto, rol ni cuenta que bloquear, así que ejecutar `PrepareVoidInTx` en ese punto no descubre ningún nivel superior tarde y preserva la propiedad que ADR-043 protege. CashBook lo toma `ValidateVoidInTx` después de projects y quotes, en el orden total.
3. **Guarda defensiva (delta a 007, parte de AP-T1).** Si `PrepareVoidInTx` devolviera referencias no vacías para una operación owner quote/kind quote_approval, `VoidQuoteApprovalInTx` responde ErrIntegrity **antes** de `ValidateVoidInTx`, sin tomar CashBook ni otro lock; 005 hace rollback total y responde 500 con alerta. Así la excepción no puede volverse un lock fuera de orden si un cambio futuro llegara a publicar caja en una aprobación.

**Por qué es una excepción y necesita aprobación.** El texto de ADR-043/006 dice «Prepare antes de locks»; acá el Prepare de caja corre después. La equivalencia descansa en que las referencias de caja de la aprobación son vacías, una propiedad del diseño aprobado de 007 que la base no garantiza con un CHECK. Se pide al usuario elegir: **(a, recomendada)** aceptar esta precisión como aplicación de ADR-043 (no cambia la propiedad, solo el punto de llamada de una preparación vacía) junto con el delta defensivo a 007, registrándola en el ADR de 005 que corresponda al aprobar el conjunto; o **(b)** considerarla contraria a ADR-043 y escribir un ADR nuevo que precise ADR-043 para operaciones sin caja, o pedir la alternativa A de debajo.

**Alternativas descartadas.**

- A. Que 007 publique una frontera separada (p. ej. un `PrepareQuoteApprovalVoidInTx` que devuelva un handle opaco con las referencias, consumido después por `VoidQuoteApprovalInTx`) y que 005 la llame antes de sus locks. Cumple el texto, pero cambia una firma aprobada de 007 §6 y agrega un tipo y un handle solo para transportar listas vacías: un cambio mayor que el problema.
- B. Que quote llame a `cash.PrepareVoidInTx` directamente (adaptado en app). Rompe DD-13 (quote no importa cash) y crea un segundo consumidor del protocolo de caja.
- C. Llamar a `VoidQuoteApprovalInTx` antes de los locks de 005. Imposible: la guarda de 007 y el lookup final de 005 necesitan el Project tomado.

**Consecuencias.** Ninguna firma cambia; el orden queda verificable con pg_locks (B803); 007 suma una guarda defensiva. La validez de este DD depende de que la aprobación nunca mueva caja: si eso cambiara, vuelve a diseño y este DD deja de aplicar.

### DD-16 — Recodificación de borradores desde la fase 1 → ADR-048, 004 P-3/DD-5, US-4.8 — aprobado por el usuario el 2026-12-28

**Contexto.** La revisión del PR #155 (fase 1) encontró que la composición instala `quote.Service` pero deja `project.Deps.Links` en `NoCommercialLinks{}`, cuyo `ChangeProjectCurrencyInTx` no hace nada. Un borrador creado en un proyecto en ARS queda en ARS cuando un Administrador cambia el proyecto a USD; en la fase 2 se le cargarían precios en ARS, y la conexión prevista para la fase 3 (B303/B304) no corrige los borradores ya desfasados. §4.1 ya decía que `NoCommercialLinks` deja de valer desde que 005 está instalado: el orden de las tareas contradecía el plan.

**Decisión aprobada (2026-12-28).** quote instala su proveedor de `project.CommercialLinks` (`quote.ProjectLinks`) en la fase 1 (B107/B108), con la cobertura declarada y verificada al arrancar de ADR-048. El proveedor crece por fases, pero nunca responde «sin vínculos» por lo que todavía no sabe tratar:

| Presupuestos del proyecto | `ChangeProjectCurrencyInTx` | `CheckIdentityChangeInTx` | Desde |
|---|---|---|---|
| draft con moneda distinta de la nueva | Recodifica sin convertir centavos: currency, revision+1, updated_by/updated_at y una auditoría `quote.currency_recoded` por draft. Desde la fase 2 también ítems y descuento por importe. `DraftsChanged` = true. | No fija cliente ni moneda. | Fase 1 (ítems: fase 2) |
| draft con la moneda nueva | Sin cambios (con INV-24 no existe; si existiera, no se toca). | No fija nada. | Fase 1 |
| discarded o cancelled | Sin cambios ni auditoría: no son aprobables y duplicarlos ya recodifica (DD-6); sus documentos/enlaces conservan su retiro. | Fijan el cliente solo si alguna vez se enviaron (EXISTS de documento, fase 5). | Fase 3 |
| sent o expired | Hasta B503, error (estado no soportado) que revierte todo el Update. Desde B503, invalidación irreversible y revocación de enlaces; `SentQuotesInvalidated` = true. | Hasta B503, error; desde B503, `HasEverSentQuote` = true. | Fase 5 |
| approved | Siempre error de integridad: es inalcanzable, porque una aprobación crea vínculos comprometidos (`HasCommittedLinks` del libro) y 004 responde 409 antes de llamar. | Hasta B503, error; luego aporta `HasEverSentQuote`. `HasCommittedLinks` lo informa el libro, no quote. | Fase 7 |
| aprobación anulada (vuelve a sent) | No llega: `HasCommittedLinks` sigue true para siempre por la historia y 004 responde 409. | Igual que sent. | Fase 8 |

`HasCommittedLinks` de quote es siempre false: los vínculos monetarios son de 006/007, y ADR-048 impide que el libro esté instalado sin que la guarda los cubra.

Reglas de ejecución, todas ya implícitas en EXIST-4/EXIST-5 y DD-2:

1. Corre en la transacción de `Update` de 004, después de `LockProject` (y del lock del cliente nuevo si también cambia el cliente). Toma solo filas de app.quotes del proyecto, FOR NO KEY UPDATE en orden de UUID (projects → quotes, ADR-043). No toma tenant_settings, contador, party ni party_roles, no llama a `Projects` (volvería a entrar en project) y no abre otra transacción.
2. No deja recibo en quote_commands: el dueño del comando es 004 (DD-2). Tampoco cambia la firma del puerto: por eso la auditoría de quote no lleva IP ni user agent (data-model §7).
3. Valida la entrada (monedas distintas, ARS/USD) aunque 004 ya lo garantice. Todo error se propaga envuelto y el runner de 004 revierte moneda, historial, revisión, auditorías y borradores juntos.
4. El replay de un alta confirmado antes del cambio devuelve su recibo original y el quote actual (moneda nueva, revisión siguiente); un PUT con la revisión anterior recibe 409, porque el contenido cambió.

```mermaid
sequenceDiagram
    actor A as Admin
    participant P as project Update 004
    participant L as quote ProjectLinks
    participant D as PostgreSQL
    A->>P: PATCH moneda USD con motivo y revisión
    P->>D: BEGIN y LockProject
    P->>L: CheckIdentityChangeInTx misma tx
    L->>D: estados no soportados del proyecto
    L-->>P: sin envíos ni vínculos comprometidos
    P->>L: ChangeProjectCurrencyInTx de ARS a USD
    L->>D: drafts del proyecto por UUID con NO KEY UPDATE
    L->>D: currency revision y auditoría quote.currency_recoded
    L-->>P: DraftsChanged
    P->>D: moneda historial revisión y auditoría de 004
    alt falla una escritura de quote o de 004
        P->>D: ROLLBACK de los dos módulos
        P-->>A: error sin cambios
    else todo válido
        P->>D: COMMIT único
        P-->>A: 200 con warning draft_quotes_currency_changed
    end
```

**Despliegue.** Resuelto: B107/B108 entraron en main junto con la fase 1 (PR #155). Lo que sigue es el criterio previo a ese merge. Lo recomendado es implementar B107/B108 dentro del PR #155, antes de su merge: así nunca existe una base con borradores desfasados y no hace falta reparar datos. Si #155 se mergea antes, rige transitoriamente el camino (a) de la revisión: 005 no se despliega a una base con datos persistentes hasta que B108 esté en main, y antes de habilitarlo se comprueba que ningún draft tenga una moneda distinta de la de su proyecto (runbook §12.2).

**Alternativas descartadas.**

- (a) Solo registrar que 005 no se despliega a datos reales antes de la fase 3: control de proceso que ningún test verifica, contradice §4.1 y deja la fase 2 cargando precios sobre borradores posiblemente desfasados (ADR-048). Queda únicamente como resguardo transitorio si #155 se mergea sin B108.
- Rechazar el cambio de moneda mientras haya borradores (409): contradice 004 P-3 y US-4.8.
- No guardar la moneda del draft y derivarla del proyecto al leer: rompe el modelo aprobado (cada Money lleva su moneda, ADR-029), los CHECK de ítems y la comparación con la moneda del documento al emitir.
- Una auditoría por proyecto en lugar de una por draft: la convención es target quote/id, y el historial de cada presupuesto quedaría sin su cambio de moneda.
- Recodificar en la fase 3 con un barrido de los borradores desfasados: repara después en lugar de impedir, y no sabe qué precios se cargaron sobre la moneda equivocada.

**Consecuencias.** La fase 1 suma un proveedor pequeño (tres consultas y una auditoría), un cambio aditivo en project (ADR-048) y el ajuste de las composiciones y dobles de prueba que hoy usan NoCommercialLinks con quote (lista en B108). B303/B304 y B503/B504 pasan de «conectar» a «extender» el proveedor. INV-7 queda cubierto para borradores desde la fase 1 e INV-24 es verificable en cada caso.

## 7. Modelo de datos e interfaces

[data-model.md](data-model.md) manda sobre DDL conceptual; contrato manda sobre HTTP. Tablas propuestas quote_counters, quotes, quote_items, quote_payment_terms, quote_documents, quote_links, quote_commands, quote_approvals y quote_events. Sin tabla propia de deuda/cuotas/caja/saldo/operación.

Firmas de diseño — **no existen salvo project.CommercialLinks, settings.Money y ObjectStorage ya indicados**. context.Context primero y errores como valores; interfaces definidas por su consumidor evitan imports cíclicos.

```go
// Declaradas por quote, satisfechas por servicios proveedores o adaptadores app.
type Projects interface {
    LockCommercialProjectInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ProjectReference, error)
    // ADR-048: quote.NewService exige CoversLinksOf(project.LinkSourceQuotes).
    CoversLinksOf(project.LinkSource) bool
    QuoteApprovalAvailable() bool
    ApplyQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.QuoteApprovalInput) (project.QuoteApprovalResult, error)
    // Delta propuesto a 004 F 8: no existe ni está aprobado.
    QuoteApprovalRetireAvailable() bool
    RetireQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.QuoteApprovalRetireInput) (project.QuoteApprovalRetireResult, error)
}
type CatalogReferences interface {
    QuoteDefaultsInTx(context.Context, db.Tx, uuid.UUID) (settings.QuoteDefaults, error)
    CatalogSnapshotsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]CatalogSnapshot, error)
}
type CustomerDocuments interface {
    LockCustomerForQuoteInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (CustomerQuoteReference, error)
    DocumentContactInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (CustomerDocumentContact, error)
}
type CompanyDocuments interface {
    BrandingDocument(context.Context, authz.Principal) (BrandingSnapshot, error)
}
// Mismas firmas que publica el plan aprobado de 007 §6; app adapta el ledger.
type ApprovalLedger interface {
    Available() bool
    ApproveQuoteInTx(context.Context, db.Tx, authz.Principal, ApprovalFact) (ApprovalOperation, error)
    ApprovalGuardInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ApprovalGuard, error)
    VoidQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, VoidApprovalFact) error
    HasCommittedProjectLinksInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
type DocumentRenderer interface {
    Render(context.Context, DocumentSnapshot) (RenderedPDF, error)
}
type LinkSigner interface {
    Sign(tenantID, linkID uuid.UUID, version string) (string, error)
    Verify(tenantID, linkID uuid.UUID, version, signature string) bool
}

// Proveedor de quote para 004 (DD-16), en internal/quote/commercial_links.go. Satisface
// project.CommercialLinks y project.LinkCoverage (CoveredLinkSources = [quotes]); se construye
// con audit.Recorder y clock.Clock antes de project.NewService y no depende de Projects.
type ProjectLinks interface {
    project.CommercialLinks
    project.LinkCoverage
}

// Valores que quote entrega o recibe; el adaptador los traduce a los tipos de ledger.
type ApprovalFact struct {
    OriginCommandID uuid.UUID // request_id de quote_commands; correlación única en 007
    QuoteID         uuid.UUID
    DocumentID      uuid.UUID
    ProjectID       uuid.UUID
    CustomerID      uuid.UUID
    Total           Money     // total del QuoteDocument, moneda del documento
    EffectiveOn     time.Time // día local de la empresa, sin hora (PA-2)
    Reference       *Money    // opcional, otra moneda, informativa
}
type ApprovalOperation struct {
    OperationID uuid.UUID // Operation de 006, owner quote, kind quote_approval
    SourceID    uuid.UUID // ProjectFinancialSource approved_quote de 007
}
type ApprovalGuard struct {
    SourceOperationID    *uuid.UUID // nil si la fuente es none
    SourceKind           SourceKind // none, ongoing o approved_quote
    HasActiveReceipts    bool       // EXISTS de cobros vigentes imputados, no neto
    HasActiveAdjustments bool       // EXISTS de ajustes vigentes
}
type VoidApprovalFact struct {
    OriginCommandID uuid.UUID
    ProjectID       uuid.UUID
    OperationID     uuid.UUID // operación exacta de la aprobación vigente
    Reason          string    // 1..2000; autor = Principal
}

// Delta propuesto a 004 F 8, tipos propiedad de project.
type QuoteApprovalRetireInput struct {
    ExpectedRevision    int64
    ApprovalOperationID uuid.UUID
}
type QuoteApprovalRetireResult struct {
    ProjectRevision   int64
    RetiredScheduleID *uuid.UUID // nil si no había plan vigente
}

// Delta aditivo a 004 (ADR-048), tipos propiedad de project. Las firmas de CommercialLinks no cambian.
type LinkSource string // LinkSourceQuotes "quotes", LinkSourceLedger "ledger"; 006 agrega "cash"
type LinkCoverage interface {
    CoveredLinkSources() []LinkSource
}
// project.Service agrega CoversLinksOf(LinkSource) bool, calculado en NewService.
```

ApprovalFact, ApprovalOperation, ApprovalGuard y VoidApprovalFact reproducen los campos que fija 007 §6 (ApprovalGuard = SourceOperationID, SourceKind, HasActiveReceipts, HasActiveAdjustments, ambos booleanos por existencia sobre todo el proyecto). ApprovalOperation nunca lleva snapshot sensible de caja/costos. 007 valida idempotencia financiera/fuente única y devuelve sus errores centinela (ErrNotFound, ErrInvalidState, ErrRequestConflict, ErrOutcomeUnknown, ErrCapabilityUnavailable, ErrIntegrity), que quote traduce con errors.Is/As; no toma lock superior después de project ni incrementa revisión de 004. El contrato exacto, límites y DDL de 007 son los de su diseño aprobado; un stub no resuelve la dependencia. El único comportamiento adicional que 005 pide a `VoidQuoteApprovalInTx` es la guarda defensiva de DD-15 (ErrIntegrity antes de ValidateVoidInTx si las referencias de caja no son vacías), sin cambio de firma.

CustomerQuoteReference es un tipo nuevo propuesto de party: devuelve identidad, contacto y disponibilidad después de bloquear party/role aun si están archivados/retirados. No usar RequireActiveCustomerInTx actual antes del lookup final, porque rechaza anticipadamente y puede impedir reconocer un envío concurrente ya confirmado. La validación de actividad se aplica solo a un comando nuevo, después del replay bajo project lock. Es la misma necesidad que 007 §10 registra como delta a 003 (referencia que devuelve disponibilidad bajo lock).

ProjectReference tiene ID/CustomerID/Currency/Revision/Archived/Origin; leer contacto del mismo customer se hace antes de project bajo protocolo de lectura preliminar/revalidación, o lectura sin nuevo lock; nunca se bloquea party después. **Delta propuesto a 004 F 8 (RetireQuoteApprovalInTx)**: misma db.Tx con Project ya tomado, sin COMMIT propio ni locks nuevos; lee SnapshotInTx y exige que la fuente approved_quote de ApprovalOperationID ya no esté vigente en esa tx (si sigue vigente, ErrInvalidState: 007 no anuló); cierra el plan vigente como removed con autor/UTC conservando cabecera, cuotas, base y versiones anteriores; si no hay plan vigente no cierra nada; incrementa project.revision una vez y audita en 004 (project.payment_schedule_removed cuando hubo plan). No recibe motivo (vive en el tombstone) ni reinterpreta ApplyQuoteApprovalInTx como anulación. **Delta propuesto a 004 F 7**: FinanceSnapshot con Source{none|ongoing|approved_quote, OperationID, QuoteID?, DocumentID?, ReferenceAmount?} según 007 §6, y CommercialLinks compuesto instalado aun sin quotes. Ambos deltas los aprueba el usuario junto con este conjunto; no se editan los documentos de 004 aquí.

**Precisión de ADR-048 sobre esos deltas (2026-12-28, aprobada).** El CommercialLinks compuesto de F 7 declara la unión de las coberturas de sus partes y, con el libro instalado, incluye `LinkSourceLedger`; `project.NewService` deja de comparar con NoCommercialLinks por tipo y exige esa cobertura cuando Finance está disponible. El compuesto delega `ChangeProjectCurrencyInTx` a todas sus partes (solo la de quote actúa) y combina resultados con OR, propagando el primer error. El delta de F 8 (`RetireQuoteApprovalInTx`) no cambia: una aprobación, vigente o anulada, deja `HasCommittedLinks` true y 004 rechaza el cambio de moneda antes de llamar al proveedor. El cambio aditivo en project (`LinkSource`, `LinkCoverage`, `CoversLinksOf`) se implementa en B108 de 005 y no modifica el contrato HTTP de 004.

## 8. Contratos HTTP e integración outbound

### 8.1 Inbound

Base /api/v1. Todas las rutas privadas quotes.manage y projects.manage; permisos extra por DD-8. IDs malformados/ajenos 404; query inválida 400; error de tipo/JSON/desconocido 400, formato/rango 422; campo requerido ausente 422 con código `required` (convención de 004 y del código de la fase 1). Sesión 401/permiso 403 antes de buscar; CSRF para mutaciones; no-store.

| Método/ruta | Propósito y respuestas específicas | Fase |
|---|---|---|
| GET /projects/{projectId}/quotes | Lista filtros status/paginación,200 | 1 |
| POST /projects/{projectId}/quotes | Crear borrador vacío con defaults y request,201/409 | 1 |
| GET /quotes/{quoteId} | Agregado con totales/capabilities/document metadata,200 | 1 |
| PUT /quotes/{quoteId} | Reemplazar contenido draft con request y recibo replace (QuoteResult),200/409/422 | 2 |
| POST /quotes/{quoteId}/duplicate | Nuevo draft mismo proyecto/moneda actual/número,201/409 | 3 |
| POST /quotes/{quoteId}/discard | Retiro comercial draft/sent/expired,200/409 | 3 |
| POST /quotes/{quoteId}/cancel | Cancelación correctiva Admin con causa,200/409 | 3 |
| POST /quotes/{quoteId}/preview | PDF borrador con revisión, sin request porque no persiste,200 PDF/409 | 4 |
| POST /quotes/{quoteId}/send | Emitir snapshot/enlace y fijar cliente histórico,200/409 | 5 |
| GET /quotes/{quoteId}/pdf | Copia emitida autenticada incluso retirada,200 PDF/404 | 5 |
| GET /quotes/{quoteId}/share | Mismo enlace activo y canales opcionales,200/409 | 5 |
| POST /quotes/{quoteId}/revoke-link | Admin revoca con causa,200/409 | 5 |
| GET /public/quotes/{tenantId}/{linkId}/{signature}/pdf | Solo PDF sin sesión,200/404/429 | 5 |
| POST /quotes/{quoteId}/approve | Admin, Operation quote_approval de 007 y cuotas de 004 transaccional,200/409 | 7 BLOQUEADA |
| POST /quotes/{quoteId}/void-approval | Admin con motivo; única puerta de anulación de owner quote,200/409 | 8 BLOQUEADA |

Todas declaran 503 recuperable (base, sesión, S3, proveedor instalado) y 500 bug. Las de JSON/body declaran 413/415/422; públicas 404/429, sin 401/403 como permiso de sesión. method 405 global Allow, salvo CSRF que puede interceptar antes. GET pdf privado de draft responde 404 documento inexistente; preview requiere draft activo. share sobre cancelled/discarded/invalidated/revocado 409 sin URL. Envío ya emitido con request nuevo 409; replay idéntico 200 conserva emisión aun con estado posterior, sin reactivar enlaces. Idempotencia del comando no implica autorizar lectura de una URL ya revocada. `POST /operations/{id}/void` y `/operations/{id}/attachments` de 006 responden 409 invalid_state para la operación de una aprobación; el contrato de 005 no las redefine.

La recodificación de DD-16 no agrega ruta ni cambia el contrato de 005: se observa en el PATCH de proyectos de 004, que ya declara el warning `draft_quotes_currency_changed`, y en la moneda y revisión del GET del presupuesto.

### 8.2 Outbound

| Integración | Contrato y errores |
|---|---|
| S3 existente | Put/Get/Delete ObjectStorage por credenciales actuales, key interna tenants/{id}/quotes/{quote}/{document-attempt}.pdf, MIME application/pdf. Sin red arbitraria/URL del usuario. Respetar contexto y timeout existente de request/servidor; limpieza/reconciliación de 5 s como patrón de 004. No retry automático de mutación de DB ni overwrite. Get missing con referencia activa 503 +alerta integridad; storage unavailable 503, sin 404 externo falso. |
| Logo/identidad | CompanyDocuments sobre tenant de 001/002; nombre, tax_id, address, phone, email permitidos según datos existentes, logo opcional y zona. No consultas a store ajeno. Snapshot materializado antes de render. No afirman APIs InTx que no existen. |
| Catálogo de 002 | Lecturas internas por interfaz propia, no HTTP; copy de unidad/descripción/reference_price opcional. Archivado solo impide nueva selección. Default de texto/validez se toma al crear. |
| Cliente de 003 | Documento de contacto solo customer, sin otros roles/reference pay/balances. WhatsApp deriva número principal con comportamiento de 003. Contacto cambiado no altera PDF emitido; get share puede usar destinatario actual. |
| wa.me/mailto | Solo URL entregada a navegador; no autenticación/headers/timeouts del backend porque no hace llamada. Error abrir app/envío cancelado no revierte la emisión ni demuestra recepción. RFC 6068 no define adjuntos MIME en body de mailto. |
| ApprovalLedger de 007 / project 004 | Llamadas internas misma tx, sin red, timeout/retry nuevo ni outbox financiero. Capacidad ausente 409; error temporal 503; ErrInvalidState/guardas 409; FieldErrors 422; ErrIntegrity (incluidas referencias de caja no vacías en una anulación, DD-15) o divergencia entre aprobación y fuente 500 con alerta, sin estado terminal añadido. |

## 9. Modelo de errores

Errores centinela nuevos quote.ErrNotFound/ErrInvalidState/ErrRequestConflict/ErrCapabilityUnavailable/ErrOutcomeUnknown/ErrDocumentMissing y FieldErrors compatibles; wrapping con %w/errors.Is/As sin exponer err.Error a cliente/log. No ampliar ErrorCode compartido para cada causa.

| Causa | HTTP/code | Efecto y recuperación |
|---|---|---|
| Sin sesión/permiso | 401 unauthenticated/403 forbidden | Sin consulta autorizada ni estado nuevo. |
| Recurso ajeno/id malformado/link inválido |404 not_found | Definitivo para esa petición; sin revelar causa de token. |
| Revisión vieja, archivo, transición inválida, request distinto, capacidad ausente, fuente existente (ongoing o approved_quote), cobros o ajustes vigentes, aprobación ya anulada |409 invalid_state | Rechazo sin escritura; releer/corregir contexto (anular y recargar cobros, anular ajustes en 004). No pasar a cancelled/failed. |
| Campos/rango/total cero/plan inválido, campo requerido ausente (incluido request_id) |422 validation_failed | Sin efecto, errors con paths indices cero sin valores. |
| JSON/formato de tipo/unknown, null en requerido, miembro repetido |400 malformed_request | Sin efecto. Decimal string semántico inválido 422. |
| Cuerpo/MIME |413 payload_too_large/415 unsupported_media_type | Sin efecto. |
| Rate limit público |429 rate_limited y Retry-After | Recuperable; sin lookup si límite IP superado. |
| DB/S3/render por recurso dependiente no disponible, o COMMIT no comprobable tras esperar el Project |503 service_unavailable | Estado preservado; posible COMMIT incierto requiere el mismo request. No auto-reintentar callback. |
| Bug renderer, RLS/grants inesperados, divergencia aprobación de 005 / fuente de 007, referencias de caja no vacías al anular una aprobación, o presupuesto en un estado que el proveedor de vínculos todavía no trata (DD-16) |500 internal | Alerta con código saneado; ninguna deuda parcial. En el cambio de moneda, el Update de 004 se revierte entero. |
| Cancelación/descarte válidos |200 transición explícita | Estos sí son retiros terminales, con causa/actor/UTC; no son errores temporales. |

## 10. Seguridad

BOLA/IDOR: tenant en toda FK/query; row-level security no reemplaza checks del handler; nested projectId siempre coherente con quoteId. Capacidad pública permite solo bytes del documento emitido, no DTO histórico. Token no confiere permisos financieros y cookie no sustituye firma. Un UUID de tenant válido por sí solo nunca es autorización. No almacenar firmas en logs/audit/trace y no registrar raw RequestURI ni query; proxy/CDN/APM deben redactar **todo el path** de /api/v1/public/quotes antes de producción. Un 404 sin ruta debe seguir ocultando path bruto por logging global existente. No analítica/recursos externos en descarga.

Límites iniciales propuestos: público por IP (IPv4 exacta/IPv6 /64) burst 20 +1/3s; después de firma válida por enlace burst 10 +1/6s; idleTTL≥hora y políticas existentes de ratelimit. El límite por enlace nunca crea buckets para firmas inválidas. Son cuotas por proceso, no defensa distribuida global; cuota de proxy si se escala y medición de cardinalidad en cierre. No CORS público permisivo ni bypass CSRF para métodos inseguros; no los hay. HSTS/HTTPS común. Firma solo formato canónico, comparación constante. Cryptographic keys fuera repo/config sensible protegida, arranque exige key/version cuando módulo público activo; no fallback vacío.

Auditoría funcional: creación/edición/copia/envío/descarte/cancelación/revocación/invalidación/recodificación/aprobación/anulación en tx, actor/UTC/ids y campos, sin texto/importes. Motivos viven en filas de evento comercial y en el tombstone de 006, no audit.Data. GET públicos no crean auditoría de negocio por cada descarga: métricas agregadas, sin IP/token/tenant como etiquetas; así polling/robots no generan escrituras de terceros. Leer documentos requiere autorización antes de S3, y revocar no borra evidencia. No datos de proveedores/socios/empleados ni costos en snapshot/PDF/respuestas/errores. Los mensajes de 409 por guarda dicen qué hay que corregir (cobros o ajustes vigentes) sin importes, saldos ni cuentas. Texto comercial libre puede contener datos sensibles introducidos por usuario: se muestra como texto compartido y no se clasifica mágicamente.

## 11. Estructura de paquetes

Árbol propuesto, no archivos existentes ni implementación:

```text
internal/quote/
  quote.go                 tipos, estados, errores y puertos consumidores
  service.go               casos de uso y runner
  calculations.go          reglas puras de cantidades/descuento/IVA
  documents.go             snapshot, preview/emisión y reconciliación
  links.go                 estado de acceso y firmas de enlace
  approvals.go             coordinación InTx de aprobación y anulación con 004/007
  reconcile.go             reconciliación de COMMIT incierto esperando el Project
  commercial_links.go      proveedor de CommercialLinks de 004 (desde la fase 1, DD-16)
  http.go                  adaptación contrato, permisos y errores
  pdf/                     adaptador gopdf de DocumentRenderer
  store/                   sqlc propio
internal/app/              composición real, rutas privadas/públicas, adaptador ApprovalLedger y vínculos combinados
internal/project/          accessor de lock, cobertura de la guarda de vínculos (ADR-048) y deltas InTx aprobados, sin import quote
internal/settings/         lecturas snapshot/defaults declaradas por consumidor
internal/party/            contacto documental customer sin finanzas
internal/tenant/           branding snapshot sin publicar key
```

Interfaces pequeñas y tipos de valor del módulo; no repositorio genérico, ORM, bus de eventos ni extracción prematura de paquete money. quote no importa ledger, operation ni cash: app adapta. Tests junto al comportamiento, nombres por funcionalidad (send_integration_test.go), nunca phase/review/T-005 en nombre. Trazabilidad en comentario. Archivo de 005 del contrato solo se registra en loader al implementar sus rutas.

## 12. Observabilidad y operación

### 12.1 Eventos y métricas

Eventos seguros: quote_command_committed, quote_command_conflict, quote_document_publish_failed, quote_commit_uncertain, quote_commit_reconciled, quote_document_missing, quote_link_revoked, quote_currency_invalidated, quote_approval_guard_blocked y quote_approval_integrity_failed; request técnico, operación cerrada, outcome/stage/code y tenant/quote id solo en logs autenticados autorizados (sin etiquetas métricas de alta cardinalidad). Nunca err del proveedor tal cual. Métricas expvar con patrones existentes: duración render/publish/read y conteos por resultado cerrado, fallas de S3 por operación, resultado incierto, espera de reconciliación, rechazo de capacidad y de guarda (receipts/adjustments/source) y valid/invalid/ratelimited públicos. No etiquetas firma/URL/link/tenant/quote/cliente/importes. Traces por etapas preparadas/renderer/storage/tx, sin contenido ni huella.

### 12.2 Runbook

| Señal | Primer diagnóstico y acción |
|---|---|
| Publicación 503 antes de tx | Distinguir branding/render/Put por código; comprobar bucket/credenciales/logo; releer draft y repetir mismo request. |
| COMMIT unknown creciente | Ver si la reconciliación esperó el Project (latencia de espera, timeout de 5 s); devolver resultado si está confirmado. No borrar candidato ni repetir con request nuevo hasta resolver. Nunca concluir rollback sin haber tomado el Project. |
| PUT de borrador con 409 tras respuesta perdida | Confirmar que el cliente reenvió el mismo request_id (debe recibir el recibo replace); un request nuevo con la revisión vieja es 409 esperado y no prueba que la edición se haya perdido. |
| Documento referenciado ausente | Alertar integridad, revisar key por acceso restringido fuera logs, backups/S3; no regenerar silenciosamente desde datos actuales. |
| Público 404 | Verificar internamente estado del enlace/invalidación/cancelación y key-version, sin devolver diagnóstico al público. Revocado es resultado esperado. |
| Rate limit creciendo o memoria buckets | Revisar tasa/cardinalidad, IP confiable/trusted proxy y TTL; no quitar límite como solución. |
| Intento aprobación 409 por capacidad o fuente | Confirmar capacidad de 005, base 006 con catálogo quote, ApprovalLedger de 007 y 004 F 7/F 8 reales; si la fuente es ongoing es PA-1, no un fallo. Nunca habilitar stub para destrabar. |
| Anulación 409 por guarda | Ver cobros/ajustes vigentes del proyecto: anular y recargar cobros en 007, anular ajustes en 004. Si alguien intentó la ruta común de 006, usar void-approval. No anular CashMovement ni editar entradas. |
| Anulación 500 por referencias de caja no vacías (DD-15) | Incidente de integridad: la operación de una aprobación tiene caja, lo que el diseño prohíbe. No reintentar ni forzar; revisar qué escritor publicó caja con owner quote y volver a diseño antes de habilitar otra vez la anulación. |
| Divergencia aprobación/fuente (500) | Incidente de integridad entre 005 y 007: cotejar QuoteApproval, Operation, tombstone y fuente con acceso autorizado; no reparar con UPDATE. |
| El proceso no arranca con «does not read the links» o similar (ADR-048) | Composición incompleta: un módulo instalado no está cubierto por la guarda de vínculos de project. Componer su proveedor (o el adaptador compuesto) en serve.go; nunca volver a NoCommercialLinks para arrancar. |
| Cambio de moneda de proyecto con 500 (DD-16) | El proveedor de quote encontró un presupuesto en un estado que esta versión no trata (sent/approved antes de las fases 5/7) o falló una escritura; el Update se revirtió entero. Revisar con acceso autorizado los estados del proyecto; no forzar la moneda por SQL. |
| Borrador con moneda distinta de la de su proyecto | Violación de INV-24 (por ejemplo, datos creados con una versión sin B108). Inventariar los drafts afectados con acceso autorizado antes de habilitar 005 sobre esa base; corregirlos con un cambio de moneda del proyecto o recreándolos, nunca con UPDATE directo sin auditoría. |
| Deadlock/lock espera | Revisar orden rol → project → quotes → CashBook; cancelación 503 revierte. No retry con cuerpo viejo; investigar escritores de 007/010 que toman project después de operación. |
| PDF lento | Separar render/logo/Put, tamaño/ítems/concurrencia; medir contra SC-002 y volver a diseño si hace falta límite o cola. |

### 12.3 Requisitos de despliegue

D-1: proxy/app/CDN/APM no registran tokens, URLs completas, query, cuerpos, destinatarios, filename o bytes; canarios autenticados y públicos con secreto distinto verifican ausencia incluyendo 404/405/429/500. D-2: bucket privado, cifrado/transporte y políticas existentes de S3; ninguna URL pública/presign accesible. D-3: key de firma dedicada disponible y versión estable entre instancias, sin logs; plan de rotación/restauración de secretos con backups para reproducir enlaces vigentes. D-4: rol tenant/filtros/RLS tests y grants mínimos; no rol global nuevo para público. D-5: documentos no cacheados por service worker/proxy ni indexados; comprobar headers reales y CDN. D-6: al activar la fase 7, arranque exige el coordinador quote instalado si existen operaciones owner quote (006 DD-12) y el contador de presupuestos presente para cada empresa. D-7: 005 no se despliega a una base con datos persistentes sin B108 (DD-16); si alguna vez corrió sin él, ningún draft con moneda distinta de la de su proyecto. Estas condiciones se verifican antes de producción, no se afirman por declararlas.

## 13. Performance y pruebas de carga

Objetivos propuestos por P-3: render PDF p95 <3 s y publicación total p95 <3 s medidos por separado, 50 ítems con textos distribuidos que caben ≤64 KiB, logo≤2MiB/dimensiones de 001, concurrencia 5, entorno/versiones declaradas y sin confundir promedio con percentil. SC-002 todavía **no medido**; el diseño no afirma capacidad/benchmark de gopdf. Lista/ficha p95 <500 ms con 10.000 quotes/tenant, list limit 100, documentos públicos p95 de autorización <200 ms excluye transferencia de S3. SC-001 requiere prueba de uso móvil <5 min y coordinación frontend posterior.

Render fuera de tx, lotes para referencias, índices tenant/project/number y estado, no N+1. Documentos congelados evitan regenerar en cada GET. Límite propuesto de salida de 15 MiB/100 páginas para detectar documento patológico (422 si datos exceden capacidad documentada, ningún envío); render sin recursos remotos. Estos topes quedan confirmados por P-3 B (resto igual a A) y se conservan tras revisar el máximo de 50 ítems: textos extensos, 60 condiciones, logo y saltos de página pueden dominar la salida. Son límites independientes; no se infiere una página por ítem ni se reduce el máximo a 50 páginas. Probar 15 MiB y 100 páginas exactos y cada exceso; el adaptador debe paginar sin truncar, detener el exceso y preservar el borrador. Todavía falta medición real de recursos/latencia y aprobación del conjunto. No se propone caché/worker extra sin evidencia. Pruebas de aislamiento/concurrencia reales son prioridad sobre microbenchmark local. La anulación de aprobación toma CashBook un instante (protocolo único de 006): medirla junto con cobros concurrentes de la empresa, sin optimizarla antes de evidencia. La recodificación de DD-16 suma al PATCH de moneda una consulta por índice (tenant, project, stored_status) y una escritura más una auditoría por draft; no se fija objetivo propio porque el cambio de moneda es raro y su costo crece con los drafts de un solo proyecto.

## 14. Supuestos y preguntas abiertas

Respuestas canónicas en [spec.md, sesión 2026-12-17](spec.md#sesión-2026-12-17): P-1 B, P-2 A, P-3 B, P-4 A, P-5 A, y prohibición confirmada de aprobación por Operador. Alineación con 006/007 en [spec.md, 2026-12-27](spec.md#alineación-con-006007-aprobados-2026-12-27). Decididas el 2026-12-28: **PA-1 A** (presupuesto en proyecto en curso: se puede presupuestar y enviar, aprobar responde 409) y **PA-2 A** (fecha de aprobación = día local de la empresa al confirmar); ya no hay preguntas de producto abiertas. La matriz restante de ADR-041 y el conjunto de diseño siguen propuestos. La integración de 004 ya aprobada no se reabre.

Aprobación técnica **AP-T1**, decidida por el usuario el 2026-12-28 en la opción (a) (DD-15; el conjunto 005 sigue pendiente de aprobación): aceptar que, en la anulación de una aprobación, el `PrepareVoidInTx` de caja corra dentro de `VoidQuoteApprovalInTx`, ya bajo los locks de 005, porque sus referencias son vacías por construcción y las referencias propias que fijan los niveles superiores se preparan antes de los locks; e incorporar a 007 la guarda defensiva (ErrIntegrity antes de `ValidateVoidInTx` si no fueran vacías). **Default propuesto**: aceptar (opción a de DD-15). Alternativa: que 007 publique una frontera de preparación separada, lo que cambia una firma aprobada de 007 §6. 006/007 no se editan en este cambio.

Aprobados por el usuario el 2026-12-28: **DD-16 y ADR-048** (proveedor de vínculos de quote desde la fase 1 y cobertura declarada de la guarda, con su delta aditivo a 004). B107/B108 quedan autorizadas. Se recomienda implementarlas dentro del PR #155 antes de su merge; si se mergea antes, 005 no se despliega a una base con datos persistentes hasta que B108 esté en main (DD-16).

Supuestos técnicos de esta revisión: el contador de presupuestos se crea fuera del comando de alta (DD-5); el motivo de anulación vive en el tombstone y en el evento comercial (DD-11); una nueva solicitud de anulación sobre una aprobación ya anulada es 409 en la ruta de 005, no no-op (§4.7); un PUT de borrador no-op con request nuevo registra su recibo sin auditoría ni revisión nueva (DD-2); la auditoría de la recodificación no lleva IP ni user agent porque el puerto de 004 no los recibe y no se cambia su firma (DD-16).

Bloqueantes de toda implementación de 005: aprobar spec/plan/tasks/ADR de 005 revisados en esta ronda; confirmar dependencia/licencia/fuente tipográfica ADR-040; coordinar delta de permisos de 001. Bloqueantes solo de fase 7: implementación real de 006/007, deltas de 004 F 7 (Source approved_quote, CommercialLinks compuesto) y F 8 (ApplyQuoteApprovalInTx) implementados, (PA-1/PA-2 ya decididas). Solo fase 8: delta RetireQuoteApprovalInTx de 004 aprobado/implementado según política P-4 A decidida, y AP-T1 aprobada con su guarda defensiva implementada en 007; no inventarlos en código.

## 15. Riesgos y mitigación

| Riesgo | Mitigación y límite |
|---|---|
| Puertos de 005 que no coincidan con la implementación real de 006/007 | Firmas copiadas del plan aprobado de 007 §6; cualquier diferencia al implementar vuelve a diseño, no se resuelve en el adaptador. B703/B803 con módulos reales. |
| Publicación no atómica PostgreSQL/S3 | Put previo, referencia transaccional y compensación solo con prueba; posibles huérfanos privados explícitos. |
| Filtración de enlace por logs/compartir | Token secreto, redacción end-to-end/canarios, no-store/referrer; destinatario puede reenviarlo, revocación no recupera copias. |
| gopdf no resuelve layout por sí solo | Adaptador pequeño y pruebas visuales/textuales de español/paginación; pin/dependencias/licencias/medición antes de entregar. |
| Cambio de permisos contra 001 actual | Hallazgo explícito y ADR-041 Proposed; actualización conjunta aprobada, tests matriz y no conceder Admin por ocultar botón. |
| Anulación con neto cero o plan alterado | ApprovalGuard por existencia, source y lock compartido; tombstone único; delta de 004 explícito, replays antes de retiro actual. |
| Reconciliar esperando el Quote nuevo o el contador | INV-18 y tabla de DD-2; prueba con barrera antes del COMMIT, ROLLBACK y control que demuestra que el Quote nuevo no espera (B101). |
| Un comando mutante nuevo sin recibo (como lo estaba el PUT) | Cobertura del protocolo listada en DD-2; matriz de mantenimiento exige command_kind, huella y fila de espera para todo comando nuevo; casos comunes rechazan mutaciones sin request_id. |
| Excepción de preparación de la anulación (DD-15) | Guarda defensiva en 007 y prueba de orden con pg_locks (B803); si la aprobación llegara a mover caja, vuelve a diseño. |
| Divergencia entre QuoteApproval y fuente de 007 | Misma tx, cierre ⇔ tombstone, 500 con alerta y recomputación en pruebas; nunca reparación automática. |
| Contrato nuevo sin loader | Lint Redocly específico ahora; tasks agregan Documents/rutas luego; make lint solo no certifica YAML de 005. |
| Borradores desfasados por un despliegue sin B108 o por un módulo de vínculos no compuesto (006/007 en paralelo) | DD-16 en la fase 1, guarda de cobertura al arrancar (ADR-048, INV-23), INV-24 en cada caso de prueba y runbook para inventariar; B108 recomendado dentro del PR #155. La cobertura declarada no prueba que el proveedor lea lo que dice: lo verifican B107/B503/B703. |

## 16. Matriz de mantenimiento

| Cuando cambie | Actualizar en el mismo cambio |
|---|---|
| Ruta/payload/permiso/error | OpenAPI de 005, tests contrato/rutas, plan§8/9, matriz de 001 si permiso nuevo y tipos cliente por frontend. |
| Un comando mutante nuevo o el cuerpo de uno existente | command_kind y huella en data-model §3.7, enum kind de QuoteCommandReceipt, fila de espera y cobertura en DD-2, casos de replay/reconciliación en tasks. |
| Unidad/precisión/redondeo/descuento/IVA/límite | P-3 aprobada, DD-3/4, data-model/contrato, escenarios B201/B202 y contenido PDF. |
| Estado/retiro/moneda/vigencia | reglas de spec, stateDiagram, ADR-038, CommercialLinks y casos de 004/005; no editar Accepted sin nuevo ADR. |
| Un estado o una tabla con dinero que el cambio de moneda deba tratar | Tabla de DD-16, data-model §6/§7, proveedor `ProjectLinks` y casos B107/B203/B303/B503. |
| Un módulo nuevo que puede crear vínculos comerciales a un proyecto | ADR-048 (constante `LinkSource`, cobertura del proveedor, chequeo en su constructor, adaptador compuesto), EXIST-10/INV-23 y casos CL-13. |
| Clave/ruta pública/cache/rate limits | ADR-039, contrato, runbook/deploy canarios, tests seguridad y rotación. |
| Snapshot/logo/layout/biblioteca | research/ADR-040, modelo de documento, fixtures y licencia/fuente; no regenerar emitidos. |
| Frontera aprobación/anulación de 007/004 | Sus diseños aprobados y 005§4.6/4.7/§7, tasks B703/B803 reales, glosario y modelo-dominio. |
| Catálogo owner/kind, protocolo de anulación o reconciliación de 006/007 | ADR nuevo si toca ADR-042/043/045 Accepted, DD-2/DD-13/DD-15, INV-18…20/22, data-model §4 y tasks B101/B703/B803. |
| Que una aprobación pase a mover caja | DD-15 deja de aplicar: volver a diseño de 005/007 y a ADR-043 antes de implementar. |
| Comandos/runner/registro de contrato | README/Makefile o loader en implementación, tasks y resultado real de checks. |

## 17. Glosario e impacto documental

Agregar sección propuesta de 005 en glosario/modelo-dominio distingue QuoteDocument, QuoteLink, QuoteApproval, PaymentTerms y cancelación de Void de movimiento, y nombra la Operation owner quote, ApprovalGuard, la fuente approved_quote y «anular y recargar». ADR-038–041 nuevos Proposed e índice actualizado; no editar ADR Accepted. No cambiar visión/spec 006–010 ni ui.md. La nota aprobada de 004 de spec 005 queda íntegra. Futuro delta de 001, 004 y 007 solo tras aprobación explícita de sus cambios, no autorizado por escribirlos aquí. Las precisiones del 2026-12-28 no agregan términos nuevos al glosario: «Recibo del comando» y «Reconciliación por el proyecto» ya cubren el PUT. DD-16 tampoco: «recodificar» ya es el término de 004 para el borrador que cambia de moneda sin conversión. ADR-048 quedó Accepted el 2026-12-28.

## 18. Hallazgos y validación del diseño

- Confirmado: NoCommercialLinks es marcador real actual, no implementación de 005; FinanceSnapshot operativo no contiene monto/cobrado completos; ApplyQuoteApprovalInTx no existe aún.
- Confirmado: 001 permite aprobación a Operador; pedido actual exige Admin. Se documenta el cambio sin presentar como vigente.
- Confirmado: contract.Documents carga 001–004 y web/redocly.yaml registra 001–004; make lint no valida 005 nuevo. No se modifica configuración ni código en esta entrega.
- Alineación 2026-12-27: las firmas de ApprovalLedger de 005 ya coincidían con 007 §6; cambian sus tipos (ApprovalGuard con SourceKind/SourceOperationID), la coordinación (Operation owner quote, protocolo de anulación ejecutado por 007), la reconciliación (INV-18) y el delta de retiro de 004.
- Revisión de Codex del 2026-12-28 (pidió cambios sobre dd3bfe4): (1) el PUT de borrador no tenía request_id ni recibo, así que un COMMIT incierto no se podía reconciliar; se agrega replace al protocolo y se verificó que ningún otro comando mutante tenía el mismo hueco (DD-2); (2) la anulación tomaba los locks y recién después ejecutaba el Prepare de 007, contra el texto de ADR-043; se documenta como DD-15 con aprobación AP-T1 pendiente; (3) la nota sobre el diagrama estaba desactualizada (punto siguiente).
- Hallazgo documental: [docs/diagramas/27-presupuestos.html](../../docs/diagramas/27-presupuestos.html) ya reemplaza «reimputar» por «anular y recargarlos» en esta rama, pero todavía conserva contenido conceptual anterior sobre la aprobación (dice que anular «revierte su movimiento de cuenta corriente» en vez de anular la operación entera por tombstone, y no menciona el bloqueo por ajustes vigentes); queda pendiente actualizarlo. docs/modelo-dominio.md decía que ADR-042…044 eran Proposed: se corrige en este cambio.
- Revisión del PR #155 (2026-12-28, rama `feat/005-quote-drafts`): (1) instala quote con `NoCommercialLinks` en la composición, contra §4.1; se resuelve con DD-16, ADR-048 y B107/B108; (2) tasks.md y data-model.md no reflejaban lo ejecutado: se tildan B101–B106 y se registran en data-model §3.1/§3.2/§3.7 las PK `id` con sus UNIQUE equivalentes y las columnas de quote_commands que llegan en fases posteriores; (3) `request_id` ausente da 422 en el código y en las notas de 004, mientras tasks.md decía 400: vale 422 y se corrige tasks.md (el contrato no fijaba 400, no se toca). La renumeración de la migración la resuelve el PR, no este diseño.
- Validación del conjunto y resultados reales de las rondas previas se registran en research y en ~/Documents/Codex/crm-progreso/codex-005-diseno-decisiones-1.md. La propuesta previa está en codex-005-diseno-backend.md. Sin benchmarks ni aprobación global de producto por diseño.
