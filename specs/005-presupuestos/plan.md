# Plan técnico (backend): Presupuestos

**Fecha**: 2026-12-17 · **Estado**: propuesta pendiente de aprobación · **Spec**: [005](spec.md).

## 1. Constitution Check

| Principio | Comprobación del diseño propuesto |
|---|---|
| I. Simplicidad primero | ✅ Un módulo quote en el monolito, editor de borrador y emisión explícita. Sin aceptación online, cola PDF, motor contable ni parsing de condiciones. P-1 B: diseñar/aprobar primero 006/007 y volver a aprobar el conjunto 005 antes de implementación. |
| II. Genérico por configuración | ✅ Unidades y catálogo de 002; nombres configurables; ningún material, rubro o etapa de aluminio codificado. |
| III. Aislamiento | ✅ tenant_id en cada tabla, filtros y FK compuestas, RLS forzada y rol de empresa. Público verifica capacidad criptográfica antes de entrar a un tenant; no usa rol con lectura global. |
| IV. Integridad del dinero | ✅ Centavos int64/Money, rango ADR-029, aritmética entera comprobada; sin tipo de cambio guardado. Libro de 007 único, una db.Tx para aprobación/anulación y cuotas de 004. |
| V. Spec Driven Development | ✅ Todo este conjunto es una propuesta. No modifica decisiones aprobadas de 004/ADR Accepted, no habilita implementación con preguntas sin resolver. Puertos nuevos rotulados como diseño. |
| VI. Tests primero | ✅ Fases Red/Green/Refactor; cálculos, libro, rollback, concurrencia, RLS y contrato con bordes reales. Ninguna sustitución cierra aprobación integral. |
| VII. Mobile-first | ✅ Contrato de agregado completo para una edición; 50 ítems por P-3 B; PDF y canales utilizables desde móvil. UI queda al frontend-architect, sin ui.md aquí. |
| Stack | ✅ Go REST/PostgreSQL/React-TypeScript/OpenAPI/S3/monolito. Solo nueva dependencia propuesta gopdf, ADR-040. |

No hay excepción constitucional. La aprobación del diseño y de los proveedores pendientes es una **puerta**, no una excepción al principio V.

## 2. Contexto técnico

Brownfield: Go 1.27, toolchain go1.27.5, módulo github.com/fdelillo/crm; chi/v5 5.3.2, pgx/v5 5.11.0, sqlc, goose, PostgreSQL 18, minio-go/v7 y ObjectStorage existentes. Tests nativos/table-driven, -race, PostgreSQL real mediante testcontainers; libopenapi y validator existentes. Makefile fija toolchain y define make check/lint/test/test-int. OpenAPI 3.1 canónico, errores RFC 9457 de 001, snake_case, UUIDv7, cookie __Host-crm_session y CSRF común. No se vuelve a elegir el stack.

Evidencia leída: internal/project/{project.go,links.go,update.go,archive.go}, internal/settings/{catalog.go,preferences.go}, internal/party/references.go, internal/tenant/{service.go,logo.go}, internal/platform/{db/db.go,objectstore/s3.go,ratelimit/ratelimit.go}, internal/authz/authz.go, internal/app/{api.go,root.go,routes_projects.go}, internal/testsupport/contract/contract.go y Makefile. Las firmas futuras **no existen por estar escritas en plan de 004**.

| Ya existe en el código | Solo diseñado o pendiente |
|---|---|
| project.CommercialLinks, IdentityChangeState, CurrencyChangeInput/Result, NoCommercialLinks | Proveedor real quote/libro; hoy composición sin ambos usa NoCommercialLinks. |
| Update llama guarda/invalida dentro de misma tx y LockProject; historial de moneda y archivo operativos | Comportamiento real con presupuestos; tests T-004-B202/B502 todavía no certifican integración con 005. |
| settings.Money, MaxAmountCents, Unit y CatalogItem/QuoteDefaults | Copias de catálogo/defaults InTx para quote; API actual GetQuoteDefaults/ListCatalogItems abre su propia tx. |
| ObjectStorage Put/Get/Delete privado y protocolo de logo/adjuntos | Renderer, QuoteDocument, envío, enlaces públicos y todos los endpoints de 005. |
| Finance operativo solo lleva Balance; UnavailableFinance/Costs fallan explícitamente | Libro de 007, snapshot financiero completo, LockCommercialProjectInTx y ApplyQuoteApprovalInTx, 004 fases 7/8. |
| quotes.manage a ambos roles | Pedido actual restringe aprobación/cancelación/revocación a Admin; requiere delta coordinado de 001 (ADR-041). |

La estructura y detalle siguen PR #119 (985a92c, 2026-12-09): spec refinada, research, data-model, plan, contrato, fases backend y ADR/glosario/modelo. Ese PR aprobó 004; **no aprueba 005**.

## 3. Resumen ejecutivo

quote es dueño de propuestas, copias de ítems, cálculos, documento emitido, retiro comercial, enlaces y solicitudes repetibles. La entrega autónoma permite armar, duplicar, calcular, previsualizar, emitir, compartir y retirar propuestas sin crear deuda. Envío congela un PDF y snapshot de identidad; el público recibe exclusivamente sus bytes mediante capacidad revocable. Aprobación y anulación se activan después de 006/007 y 004 fases 7/8, con una única transacción que incluye libro y cuotas. Las respuestas del 2026-12-17 son **P-1 B, P-2 A, P-3 B, P-4 A y P-5 A**; están decididas, pero **005 sigue Borrador/propuesta y ADR-038–041 Proposed**. Primero se diseñan y aprueban 006/007; después se vuelve a revisar y aprobar **todo 005**, incluido el núcleo autónomo.

La vuelta a 005 debe contrastar sus puertos consumidores de libro con los proveedores aprobados de 006/007: firmas y tipos, autoridad de fuentes y operaciones, guardas de cobros/ajustes e historia, idempotencia y reconciliación de COMMIT, errores/capacidades, orden de locks y revisión/atomicidad con 004. Se revisarán ApprovalFact/Operation/Guard, CommercialLinks compuesto, aprobación/anulación y delta de retiro de plan de 004, modelo/FK, contrato, escenarios TDD, dependencias y ADR afectados. **Los puertos son requisitos consumidores para diseñar 006/007 y están sujetos a ajuste cuando estos se aprueben**; no son contratos impuestos a sus dueños.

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
    Q --> LED[libro de 007 InTx pendiente]
    Q --> PLAN[ApplyQuoteApprovalInTx de 004 pendiente]
    LED --> DB
    PLAN --> DB
    C[Cliente sin sesión] --> PUB[GET público con capacidad y rate limit]
    PUB --> Q
    Q --> URL[wa.me o mailto devueltos al usuario]
```

Sin imports de stores ajenos. Cada consumidor declara interfaces pequeñas; app las compone. project ya declara CommercialLinks y quote satisface su porción comercial; app combina con el proveedor de vínculos de 007. El adaptador compuesto hace OR de historia comercial y monetaria en **la misma tx**, sin ocultar errores. La composición también debe incluir cualquier versión histórica de plan de 004 mediante una frontera de lectura del propio módulo project, bajo la misma tx y sin nuevos locks superiores. No asumir que el libro de 007 es dueño de esa historia ni leer project.store desde quote. Esta disponibilidad es parte de la verificación de compatibilidad de 004 fase 8 antes de activar la fase financiera. Antes de 007 puede informar monetarios ausentes solo porque ese módulo nunca estuvo instalado; tras instalarlo no se puede volver al vacío. NoCommercialLinks deja de ser válido desde que 005 está instalado, aun con Finance.Available false. Debe ampliarse el guard de composición existente para rechazar una instalación de 005 con adaptador vacío.

### 4.2 Alta y edición — primer slice vertical

```mermaid
sequenceDiagram
    actor U as Operador o Admin
    participant Q as quote
    participant P as project
    participant D as PostgreSQL
    U->>Q: Crear con request_id y project_id
    Q->>D: BEGIN tenant y contador NO KEY UPDATE
    Q->>P: LockCommercialProjectInTx mismo tx
    Q->>D: Buscar replay antes de nueva alta
    alt proyecto ajeno o archivado
        Q->>D: ROLLBACK
        Q-->>U: 404 o 409
    else solicitud nueva válida
        Q->>D: Número borrador y auditoría
        Q->>D: COMMIT único
        Q-->>U: 201 Quote con totales comerciales
    end
```

Defaults y referencias necesarios se leen antes de tomar locks inferiores. El accessor de proyecto es un **método nuevo propuesto**, de alcance operativo, implementable en fase 1 de 005 sin activar finanzas de 004: usa el lock existente dentro del módulo project, no abre otra tx ni toca un store ajeno desde quote. El nombre ya está definido como frontera futura en plan de 004§7; su implementación no certifica fase 8. Leer, crear o editar una propuesta no cambia el monto ni la revisión de proyecto; cada cambio real del agregado quote aumenta su propia revision. La revisión de proyecto se verifica en envío/aprobación.

PUT sustituye el contenido de un borrador con expected_revision. Un borrador nuevo usa descuento null, IVA none y payment_terms vacío; puede estar vacío; las tablas/API exigen consistencia de cada ítem existente. No hay autosave parcial de ítems con totales divergentes. El servidor recalcula todo y nunca acepta subtotal/neto/IVA/total calculados por cliente como autoridad.

### 4.3 Preparar PDF y emitir sin tx durante red/render

1. Autenticar y autorizar, validar el formato del comando y consultar primero su solicitud confirmada por tenant/request/actor/huella y pertenencia. Si ya existe idéntica, devolver el recibo sin exigir draft, revisiones actuales o proyecto activo y sin llamar branding, renderer ni S3. Otro cuerpo/actor produce 409. El recibo no reactiva enlaces; la lectura actual de quote es local a sus datos comerciales.
2. Solo para una solicitud nueva, leer revisión de quote/proyecto y snapshot tipado de empresa/cliente. El borrador ya tiene términos/validez propios: no reaplicar defaults de 002. Leer logo y materializar bytes fuera de la tx de publicación; si cambió durante la lectura y no se puede obtener, error recuperable sin emisión. Logo ausente explícito permite PDF sin logo; S3 roto no equivale a logo ausente.
3. Renderer recibe contenido y totales ya calculados, fecha candidata y vencimiento; pagina sin truncar y no interpreta HTML/URLs ni descarga recursos. Preview es efímero y no fija cliente ni crea documento/enlace.
4. Preparar PDF final, tamaño/digest y Put a una key exclusiva del intento fuera de la tx. No sobreescribir objetos. El candidato fija la fecha/instante de emisión, revalidado para el mismo día local al confirmar.
5. La tx final bloquea las referencias/roles antes de project y quote, pero difiere sus rechazos por archivo/actividad hasta reconocer el request. Primero, bajo el lock, vuelve a buscar el request: otro intento pudo haber confirmado mientras se renderizaba. Si existe idéntico, devolver su recibo antes de comprobar draft/revisiones actuales; compensar solo la key propia que se prueba no referenciada. Si aún es nuevo, comprobar cliente activo, estado no archivado, revisiones de proyecto/quote, identidad/moneda y día local; recién entonces insertar snapshot/documento/enlace, cambiar draft→sent y registrar comando/auditorías. Una única confirmación. HasEverSentQuote deriva de documentos confirmados incluso retirados; la emisión no cambia project.revision porque no muta su fila.
6. Rollback conocido permite intentar Delete del candidato. COMMIT incierto exige releer solicitud bajo el mismo project lock en otra tx; solo ausencia comprobada permite compensar ese intento. Resultado desconocido conserva objeto privado y devuelve 503. Nunca borrar el PDF ganador por compartir identidad lógica de presupuesto. Un replay confirmado con S3 caído, branding cambiado o revisiones posteriores sigue devolviendo éxito sin otra operación de red/render.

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
        Q->>D: Releer solicitud bajo mismo lock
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
    approved --> sent: anular sin cobros bajo guardas
    discarded --> [*]
    cancelled --> [*]
```

expired es vista calculada de stored_status=sent, no escritura de scheduler. Si una aprobación anulada vuelve a sent con fecha pasada, la respuesta observable es expired; conserva sent_at/valid_until originales. No se extienden fechas para volver vigente un documento. approved no vence. discarded/cancelled no se rehabilitan; duplicar crea otra propuesta. La invalidación currency_change es propiedad irreversible ortogonal: stored_status sent puede verse expired o sent pero approvable=false, invalidated_at/reason presentes y enlace revocado. Nunca se confunde firma válida con documento aprobable.

**Proveedor real de CommercialLinks**: CheckIdentityChangeInTx consulta EXISTS de QuoteDocument (cualquier sent confirmado, aun discard/cancel) y el adaptador de 007 para HasCommittedLinks. Antes de 007 no hay hechos financieros pero sí puede haber sent. ChangeProjectCurrencyInTx, llamado por Update existente, no toma locks superiores ni abre otra tx: en project ya bloqueado ordena quotes por UUID, cambia currency de todos los draft sin convertir cents/medidas, recalcula tipos Money; invalida para siempre sent/expired de moneda anterior y revoca sus enlaces; conserva QuoteDocument y snapshot inmutable. Descartados/cancelados ya no son aprobables y sus documentos/enlaces conservan retiro. Marca quote.revision en cambios reales y audita ids/campos/causa codificada, jamás motivo libre. Vuelta de moneda no limpia invalidated_at; el siguiente presupuesto debe tener identidad/fechas propias. Resultado alimenta warnings existentes de 004. Cualquier falla vuelve al runner de 004 y revierte borradores, invalidaciones, enlaces, project.currency, historial, revisión y auditorías.

Archivar un proyecto conserva estados/documentos/enlaces existentes; no cancela ni genera dinero. Todos los comandos comerciales nuevos exigen proyecto activo, excepto cancelación/revocación y anulación correctiva según P-2. Restaurar no revive descartados/cancelados/links revocados. Para cliente erróneo: cancelar/anular con causa (si hay aprobación, primero su anulación integral), archivar y crear otro proyecto; el histórico HasEverSentQuote nunca vuelve false. No se transfiere deuda ni se edita el PDF.

### 4.6 Aprobación financiera — BLOQUEADA

Para solicitudes nuevas, disponibilidad efectiva exige libro de 007 real, 004 fase 7 y fase 8 aprobadas/implementadas/revisadas con ApplyQuoteApprovalInTx real. 006 es prerrequisito del núcleo de 007 según su diseño pendiente. Instalar 007 no basta para anunciar aprobación. Todas las rutas se registran desde el primer slice; approve/void responden 409 invalid_state y capabilities false antes de cualquier escritura. Error de proveedor instalado es 503, jamás capacidad falsa ni cero.

Antes de exigir capacidades o precondiciones de una aprobación nueva, reconocer una solicitud confirmada por actor/huella/pertenencia y devolver su recibo sin consultar proveedores. Repetir la búsqueda bajo lock antes de escribir. Secuencia obligatoria de plan de 004§4.7 para un comando nuevo: permiso quotes.manage + quotes.approve + projects.manage; locks de referencias y roles (validación activa después del replay) → project NO KEY UPDATE → quotes UUID → operación de 007/auditoría. Bajo ese lock y revisiones, replay del request incluye schedule y reference; aprobar documento emitido vigente por identidad/moneda (confirm_expired solo vence fecha, no invalidación), única fuente base y ningún approved vigente. La deuda se registra en 007 por total de QuoteDocument, no total enviado por cliente. Alternativas draft/sent/expired se descartan y se revocan sus enlaces; no se reescriben ya discarded/cancelled. quote guarda aprobación histórica/operación. Siempre llamar ApplyQuoteApprovalInTx(ctx,tx,principal,projectID, QuoteApprovalInput{ExpectedRevision,ApprovalOperationID,Schedule}), también sin plan. 004 valida snapshot de fuente approved_quote recién escrita, materializa porcentajes sobre monto real, conserva plan si omitido y aumenta revisión de proyecto una sola vez. Auditoría comercial de 005, financiera de 007 y de cuotas/proyecto de 004 son propias, sin duplicarlas. Un COMMIT del runner único.

```mermaid
sequenceDiagram
    actor A as Admin
    participant Q as quote 005
    participant L as ledger 007 real
    participant P as project 004 real
    participant D as PostgreSQL
    A->>Q: Approve con request revisiones referencia plan opcional
    Q->>D: BEGIN tenant referencias project quotes
    Q->>D: Replay o validar fuente y estados
    Q->>L: ApproveQuoteInTx mismo tx
    Q->>D: Approved alternativas discard enlaces revocados
    Q->>P: ApplyQuoteApprovalInTx siempre mismo tx
    P->>L: Snapshot fuente recién escrita
    P->>D: Plan opcional revision auditoría
    alt falla cuota o cualquier auditoría
        Q->>D: ROLLBACK de 005 007 004
        Q-->>A: Sin deuda ni plan parcial
    else válido
        Q->>D: COMMIT único
        Q-->>A: Resultado y project_revision
    end
```

Reenvío idéntico devuelve la identidad/resultado de aprobación confirmado sin otra deuda ni reemplazo de cuotas, incluso si el plan cambió luego; resultado lleva revisiones **del comando**, no promete ser la ficha actual. La pantalla puede releer después. Mismo request con otro plan/cuerpo/actor devuelve 409; no lo trata como nuevo comando. Nueva aprobación con revisión vieja o dos simultáneas: un ganador; una sola fuente/deuda. COMMIT incierto se reconcilia por solicitud de 005, sin replay automático del callback. Test real final de 005 es obligatorio; sustitutos usados para contrato unitario de 004 no lo cierran.

Mover etapa sigue siendo una elección explícita posterior de 004 con su nueva revisión. El resultado ofrece next_stage_id si existe y es apropiada, pero aprobar no la mueve implícitamente; evitar meter una acción no confirmada en el mismo comando. Si el usuario exige movimiento en un paso, debe agregarse a la propuesta y al protocolo transaccional antes de implementar.

### 4.7 Anulación de aprobación — BLOQUEADA y delta de 004 pendiente

Admin con quotes.approve + movements.void, quotes.manage y projects.manage. Toma mismos locks que aprobación/cobros. La guarda la satisface 007 y pregunta **existencia de cobros vigentes imputados**, incluidos cobros con cheque compensados por rechazo de 010, no collected neto. Con cobros vigentes rechaza 409 hasta anular o reimputar; carrera cobro/anulación comparte lock project. P-4 A decide también bloquear ajustes vigentes; conservar costos y no tocar caja. VoidQuoteApprovalInTx de 007 anula la operación completa de aprobación con motivo/autor/UTC, deja su entrada inmutable fuera del cómputo, sin crear un saldo paralelo ni un ingreso/egreso de 006. Un método nuevo propuesto de project, RetireQuoteApprovalInTx, valida que la fuente anterior dejó de estar vigente, cierra plan vigente como removed conservando versiones y aumenta project.revision una vez. Ese delta no está aprobado ni existe en 004: debe incorporarlo su arquitecto con P-4 A ya respondida, antes de fase 8 de 005.

quote registra la anulación, vuelve a sent conservando documento/fecha y su historia de aprobaciones; el estado observable puede expired. No reactiva otras alternativas ni enlaces revocados; si el propio enlace estaba activo puede seguir leyendo el mismo PDF (P-2 A), y si estaba revocado no se reabre. Se conserva reference de la aprobación anulada en su registro histórico; una nueva aprobación informa otra referencia opcional. Se puede reaprobar el mismo documento si sigue válido según moneda/identidad; se crea nueva operación de 007 y nueva identidad de aprobación, nunca se desanula un movimiento. Por historia de aprobación/plan, HasCommittedLinks sigue true y bloquea cambiar cliente/moneda aun después de anular.

## 5. Invariantes

### 5.1 Existentes que se preservan

| ID | Garantía y evidencia real | Aplicación de 005 |
|---|---|---|
| EXIST-1 | db.TxRunner liga empresa una vez con SET LOCAL, no reintenta callback ni expone Commit | Puertos InTx reciben misma tx; una confirmación; reconciliación por comando. |
| EXIST-2 | RLS/rol empresa y FK compuestas, ADR-005/031/034 | Ninguna consulta global de negocio; token verifica tenant antes de rol. |
| EXIST-3 | links.go separa HasEverSentQuote de HasCommittedLinks | Historia de documentos y de libro/planes, sin sustituir por estados actuales. |
| EXIST-4 | Update de 004 llama ChangeProjectCurrencyInTx bajo LockProject antes de currency/history/audit | Proveedor real de 005 propaga todo error al mismo runner; no confirma parcial. |
| EXIST-5 | NO KEY UPDATE/orden referencias→project y guardas sin lock inverso | quote no toma settings/party después de project; ningún FOR UPDATE en FK. |
| EXIST-6 | Money de 002/ADR-029 hasta MAX_SAFE; Finance no inventa cero | Valor propio quote compatible y Money compartido en contrato, math/big para intermedios. |
| EXIST-7 | outbox/Mailer existentes no prueban soporte de PDF adjunto | P-5 A solo mailto enlace; B requiere diseño nuevo y no se simula. |
| EXIST-8 | objectstore privado, Put antes de referencia y COMMIT incierto en logo/adjunto | Snapshot PDF y compensación conservadora; no URL prefirmada ni borrado por error genérico. |
| EXIST-9 | authz matriz estática, logging patrón/no body y contrato.Documents 001–004 | Delta permisos coordinado, rutas públicas fuera de Authenticate, agregar 005 al loader en implementación. |

### 5.2 Nuevas

| ID | Propiedad verificable | Prueba responsable |
|---|---|---|
| INV-1 | Tenant en filas/referencias; acceso público exacto solo documento del enlace | B101/B501/B601 |
| INV-2 | Número único tenant, request confirmado único, nunca reutilizar número confirmado | B101/B301 |
| INV-3 | Cálculo entero exacto, redondeo por ítem, descuento≤subtotal y total dentro MAX_SAFE | B201/B202 |
| INV-4 | Catálogo/defaults son copias; sin cambio persistido ni actualizaciones retroactivas | B201/B401 |
| INV-5 | Documento emitido único/inmutable, PDF no cambia por logo/identidad posteriores | B401/B501 |
| INV-6 | Primera emisión confirmada fija cliente para siempre | B503/B703 |
| INV-7 | Cambio de moneda atómico recodifica draft e invalida enviados, revoca links sin rehabilitar | B503/B703 |
| INV-8 | Documento/enlace/estado solo confirmados después de Put; incertidumbre no borra evidencia | B501/B502 |
| INV-9 | Solo Admin aprueba/anula/cancela/revoca; Operador ve precios comerciales sin finanzas sensibles | B101/B501/B601/B701 |
| INV-10 | Ninguna aprobación sin libro de 007 y frontera de 004 fase 8; fallo instalado nunca falso cero | B105/B701 |
| INV-11 | Aprobación+alternativas+deuda+cuotas+auditorías en una tx, replay incluye plan | B701/B703 |
| INV-12 | Una fuente/approved por proyecto y reintento no duplica movimientos ni reemplaza plan | B701/B703 |
| INV-13 | Void exige ausencia cobros vigentes, no neto cero; mantiene inmutabilidad y plan histórico | B801/B803 |
| INV-14 | Revisión obsoleta no pisa cambios; todos los escritores financieros del proyecto toman su lock | B203/B503/B703/B803 |
| INV-15 | Público sin sesión ni mutación, revocado falla 404 antes de S3, sin cache/indexación | B501/B601 |
| INV-16 | Logs/audit sin importes/textos/token/firma/key/telefono/email/digest/URL | B601/B602 |
| INV-17 | expired derivado no muta en GET ni cambia fechas, inválido por moneda jamás aprobable | B301/B503/B703 |

No se altera autoridad monetaria ni archivo de 004. Se propone el cambio explícito de permisos de 001 y nueva semántica local de 005 P-2…P-5. Ningún ADR Accepted se edita.

## 6. Decisiones locales (DD-n)

### DD-1 — Partición y capacidades → P-1, ADR-035

P-1 B exige primero diseñar/aprobar 006/007 y luego revisar/aprobar el conjunto 005 antes de ejecutar cualquier fase. Núcleo fases 1–6 autónomo en su entrega técnica; approval false y void_approval false hasta proveedores completos. Rutas futuras registradas con x-dependencies y rechazo 409 después de autorización/pertenencia, antes de escribir. No dar por aprobado un presupuesto comercial sin deuda; estado sent es suficiente hasta activación.

### DD-2 — Agregado y concurrencia

quote revision int64 segura desde 1, PUT completo con revisión y nombres funcionales. request_id UUID del cliente para create/duplicate/send/discard/cancel/revoke/approve/void; huella SHA256 de representación tipada/normalizada incluye tenant, actor, comando, recurso, revisiones, referencia y presencia/contenido íntegro del plan. Ausente no equivale a plan vacío/null. Mismo request idéntico guarda resultado comercial del comando; diferente 409. No se loguea huella. Una corrección nueva de draft con contenido idéntico y revisión actual es no-op (sin audit/revision); revisión vieja sigue 409.

Orden global de 004 conservado: tenant_settings si se necesita lock → parties UUID → party_roles → quote counter (alta/duplicación) → projects UUID → quotes UUID → documento/link/operación → auditorías. Preparación PDF/logo sin conexión abierta; lecturas de catálogo/defaults no adquieren locks tardíos. Cambiar catálogo no cambia copias existentes; copia al seleccionar puede diferir de catálogo actual y es esperable. No retener lock de proyecto durante red ni render.

### DD-3 — Ítems y catálogo → P-3

Unidades mismas de settings: unit/square_meter/linear_meter/hour/other; other requiere etiqueta 1..20. Cantidad y medidas se exponen como string decimal canónico positivo, hasta 2 decimales, mínimo 0,01 y máximo 1.000.000; almacenadas como entero escalado 100 bigint (rango 1..100000000). Nunca JSON number fraccional ni float. square_meter exige width_m/height_m y prohíbe length_m; linear_meter exige length_m y prohíbe width/height; otras prohíben medidas. No convertir una dimensión ausente en 1 silenciosamente. Ítem libre o selección de catalog_item_id activo: la selección copia name/description/unit/unit_label/precio si compatible; usuario puede editarlos. Se guarda referencia opcional y copia de todo lo usado. Catálogo archivado no se ofrece a nuevas selecciones; ítems ya copiados siguen válidos y duplicables. No importar store de 002 ni mover ahora Money a plataforma.

Ayuda de conversión: cliente usa precio de referencia de 002 y un valor transitorio o ambos importes como ayuda; solo envía unit_price final con moneda proyecto. Si no hay referencia compatible exige precio final. No hay endpoint de cotización ni campo exchange_rate/conversion_rate en tablas, payloads, auditoría o huellas persistidas. El presupuesto no es en sí una operación financiera entre monedas: el precio de referencia sigue en catálogo en su moneda y el precio acordado se copia en la del proyecto.

### DD-4 — Cálculo → P-3, ADR-029

Especificación matemática, no implementación: base de ítem = cantidad × precio unitario; m² agrega ancho × alto y lineal agrega longitud. Escala 100 por cada factor cantidad/medida: denominador 100 para otras unidades, 10000 para lineal y 1000000 para m²; 0,01 × 0,01 × 0,01 conserva base 0,000001 hasta multiplicar precio. Redondear una vez cada ítem a centavo con mitad hacia arriba; subtotal = suma de líneas redondeadas. discount_cents = importe o redondeo(subtotal×basis_points/10000); net = subtotal−discount; tax = redondeo(net×vat_basis_points/10000) salvo none; total = net+tax. **Descuento siempre antes de IVA.** Descuento omitido/null equivale a ninguno, porcentaje 0/importe 0 no altera; nunca dos modalidades. Vat none distinto de rate 0; admitidas 1050/2100. Cero en referencia/precio/ítem válido, total positivo para emisión/aprobación. No redondear superficie intermedia ni sumar valores sin redondear. Multiplicaciones/acumulación usan enteros comprobados (math/big estándar donde haga falta), validan cada salida 0..MAX_SAFE antes de persistir/responder; overflow 422 atómico. Formatos decimales sin exponentes/signos/separadores; campo inválido 422 invalid_format, JSON number en string 400.

### DD-5 — Numeración y búsqueda

Counter por tenant bajo NO KEY UPDATE, incrementado en misma tx que alta; no MAX(number)+1 ni secuencia global. UNIQUE tenant/number, continúa PR-10000. Rollback no consume alta confirmada; cancelación/descarte conserva número. No prometer correlativo fiscal sin huecos. UUIDv7 de recurso independiente. Lista solo por proyecto, number DESC,id DESC; limit 1..100 default 20, offset 0..1000000 y has_more por limit+1. Filtro status enum calculado incluye expired, no busca textos personales ni agrega q. GET quote autoriza proyecto/tenant sin joins a otros roles.

### DD-6 — Documento y fechas → P-2, ADR-038

Corregir enviado = **duplicar → editar → enviar**. POST duplicate ya satisface la aclaración del usuario y admite draft/sent/expired/discarded/cancelled e invalidado por moneda. Crea un draft editable en el mismo proyecto activo con todos los ítems (IDs nuevos), título, descuento, IVA, validez en días, condiciones estructuradas y textos copiados; no vuelve a leer defaults ni precios del catálogo. Otro UUID/número/created_at, sin documento/enlace/aprobación/referencia monetaria de aprobación ni motivos de retiro/invalidation heredados. Al enviarlo tendrá sent_at/issued_on/valid_until propios, nunca los del original. El origen queda intacto incluso después del nuevo envío; su descarte/cancelación es una acción explícita con permisos/causa, no parte de duplicate. Un comando combinado introduciría el retiro automático de una alternativa que el usuario no pidió, por eso no es necesario ni abre una pregunta adicional.

Si la moneda original difiere de la actual, recodifica todos los Money copiados (incluido descuento por importe) sin convertir sus centavos y recalcula totales. Responde warning **draft_quotes_currency_changed**, reutilizando el aviso de revisión de precios de 004; no se persiste tipo de cambio ni se exige un nuevo paso de aprobación de precios. El aviso pertenece al resultado confirmado del comando, se conserva en QuoteCommand y su replay aun si después cambia la moneda. Condiciones de fecha fija se copian como condición comercial; no se confunden con el vencimiento del documento nuevo.

Validez copiada 1..365 de 002 al crear salvo edición explícita. created_at propio del nuevo quote; sent_at UTC de emisión; issued_on y valid_until fechas de empresa con timezone copiada al emitir. valid_until = issued_on + validity_days; válido inclusive ese día; expired desde siguiente día local usando zona congelada de emisión para estabilidad documental. Cambiar timezone de empresa después no reescribe validez del enviado; filtro/approve usa esa zona del documento. Esta precisión de día pertenece a P-2 A. Previsualización es efímera/sin S3 y muestra borrador; emisión tiene objeto único+snapshot tipado. No OCR/HTML headless ni imágenes de ítems.

### DD-7 — Tokens y revocación → ADR-039

Capacidad firmada de lectura con key dedicada y versión, verificación antes de tenant. Endpoint get share solo entrega el mismo enlace activo, no rota ni reactiva. Replays reproducen firma sin persistir token completo. Rotación ordinaria conserva key anterior mientras haya enlaces activos de esa versión; rotación por incidente puede invalidar masivamente y requiere notificación operativa, sin prometer reemisión automática. No reutilizar secretos de sesión, ni concatenaciones ambiguas. Solo operaciones autenticadas generan enlaces; no hay acceso público a cabecera/lista/cliente.

### DD-8 — Permisos → pedido actual, ADR-041

**Decisión confirmada: Operador no puede aprobar; solo Administrador aprueba.** La separación técnica de permisos y el resto de la matriz siguen propuestos: quotes.manage/projects.manage ambos roles para recursos; quotes.approve Admin para aprobación; quotes.cancel Admin para cancelación; quotes.links.revoke Admin para revocación; void exige además movements.void. Descartar es una decisión comercial accesible ambos, con motivo opcional para draft pero obligatorio para sent/expired por trazabilidad; no sustituye cancelación correctiva de cliente erróneo. DTOs de quote contienen precios propios sin saldos/costos/márgenes; nadie obtiene movimientos de 007 por acceder al presupuesto. capabilities del servidor por permiso/estado/dependencia; no inferir permisos mirando string role en handler. Matriz FR-007 de 001 y enum Permission deben actualizarse coordinados en fase 1 tras aprobación del diseño 005 y del delta técnico; la exclusión del Operador de aprobar ya está confirmada; este cambio documental no los edita.

### DD-9 — Condiciones comerciales y pago → P-4

terms y observations texto plano 0..2000, defaults de 002 se copian a terms. payment_terms opcional estructurado de 1..60 líneas, basis_points 1..10000 cada una y suma 10000, description 0..120 y vencimiento fixed_date/approval_offset/delivery_offset (offset 0..3650 días); sin mezcla de modos. Se puede omitir por completo (lista vacía). Precarga de aprobación genera solo borrador cliente de ScheduleDraft; el usuario resuelve fechas y confirma. El POST approve acepta schedule con exactamente las variantes ScheduleAmountInput/SchedulePercentInput del contrato de 004, sin expected_revision interno; el expected_project_revision exterior alimenta 004. No se envía texto libre a un parser. 004 acepta suma cuotas distinta del monto y advierte diferencia: no se endurece ni se ajusta su redondeo sin aprobación de 004.

### DD-10 — Canales → P-5

P-5 A: send registra que el documento quedó emitido, no aceptación del destinatario ni entrega verificada. get share responde public_pdf_url, whatsapp_url y email_url opcionales según contacto actual de 003 (teléfono principal derivado); se construyen con URL encoding y destinatario validado, sin arbitrariedad de esquema/header CRLF. No servidor→WhatsApp ni servidor→SMTP, sin envío automático. email_url usa mailto con enlace; no adjunta bytes. Alternativas con adjunto analizadas en research. Número inválido/ausente deja whatsapp_url null, email ausente deja email_url null; copiar enlace/descargar siguen disponibles. Usuarios controlan envío en su aplicación.

### DD-11 — Anulación y fuente → P-4

Historial quote_approvals append-only con cierre único voided_at/by/reason; FK lógica a operación de 007 por proveedor, nunca updates de amount/entry. UNIQUE parcial por quote y proyecto evita dos aprobaciones vigentes. No es un segundo libro. Libro asegura única fuente base vigente incluso ongoing; proyecto ongoing no se puede convertir aprobando encima. Para adoptar otra base primero resolver su operación original en el módulo dueño según diseño de 007, no consolidar aquí deuda nueva silenciosa. Historial de aprobación/plan mantiene compromiso para 004 aunque se anule.

### DD-12 — Contrato y límites

[contracts/openapi.yaml](contracts/openapi.yaml) es canónico para API y tipos cliente, no ui.md ni structs derivados. Referencias Money/Problem/responses de 001; Schedule inputs de 004. Rutas adicionales sin colisiones. JSON actual máximo 65.536 bytes se conserva con 50 ítems. Los caracteres se cuentan por runas, pero el cuerpo por bytes UTF-8 reales, incluidos estructura y escapes JSON: 50 descripciones de 500 caracteres de cuatro bytes ya suman 100.000 bytes sin el resto de campos. Por eso 50 ítems no garantiza que todos los textos/60 condiciones máximos entren; el límite de cuerpo independiente manda y se comunica 413. No aumentar globalmente el tamaño. Pruebas de 65.535/65.536/65.537 bytes, Unicode y escapes, y de 49/50/51 ítems con cuerpos que aíslen cada límite; perf de 50 ítems con textos distribuidos y payload ≤64 KiB. No generar código ni configurar loader en diseño; fases de implementación agregan 005 a contract.Documents y pruebas de rutas. No editar web/redocly.yaml aquí.

## 7. Modelo de datos e interfaces

[data-model.md](data-model.md) manda sobre DDL conceptual; contrato manda sobre HTTP. Tablas propuestas quote_counters, quotes, quote_items, quote_payment_terms, quote_documents, quote_links, quote_commands, quote_approvals y quote_events. Sin tabla propia de deuda/cuotas/caja/saldo. Esquema app, tenant/FK/RLS/grants por columna.

Firmas de diseño — **no existen salvo project.CommercialLinks, settings.Money y ObjectStorage ya indicados**. context.Context primero y errores como valores; interfaces definidas por su consumidor evitan imports cíclicos.

```go
// Declaradas por quote, satisfechas por servicios proveedores o adaptadores app.
type Projects interface {
    LockCommercialProjectInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ProjectReference, error)
    QuoteApprovalAvailable() bool
    ApplyQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.QuoteApprovalInput) (project.QuoteApprovalResult, error)
    RetireQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, RetireApprovalInput) (ProjectRevisionResult, error)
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
type ApprovalLedger interface {
    Available() bool
    ApproveQuoteInTx(context.Context, db.Tx, authz.Principal, ApprovalFact) (ApprovalOperation, error)
    VoidQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, VoidApprovalFact) error
    ApprovalGuardInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ApprovalGuard, error)
    HasCommittedProjectLinksInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
type DocumentRenderer interface {
    Render(context.Context, DocumentSnapshot) (RenderedPDF, error)
}
type LinkSigner interface {
    Sign(tenantID, linkID uuid.UUID, version string) (string, error)
    Verify(tenantID, linkID uuid.UUID, version, signature string) bool
}
```

ApprovalFact exige command_id/quote_id/project_id/customer_id/document_id, Money total, fecha efectiva, referencia opcional positiva en otra moneda. ApprovalOperation lleva id y referencia fuente, nunca snapshot sensible de caja/costos. ApprovalGuard lleva fuente actual, presencia de cobros vigentes y ajustes vigentes, no deducida del neto. 007 valida idempotencia financiera/fuente y devuelve errores tipados; no toma lock superior después de project ni incrementa revisión de 004. Estos puertos de libro son requisitos consumidores para el diseño de 006/007, sujetos a ajuste al aprobarse esos proveedores y antes de volver a aprobar todo 005. El contrato exacto, límites y DDL de 007 se definen en su propio diseño; un stub no resuelve la dependencia.

CustomerQuoteReference es un tipo nuevo propuesto de party: devuelve identidad, contacto y disponibilidad después de bloquear party/role aun si están archivados/retirados. No usar RequireActiveCustomerInTx actual antes del lookup final, porque rechaza anticipadamente y puede impedir reconocer un envío concurrente ya confirmado. La validación de actividad se aplica solo a un comando nuevo, después del replay bajo project lock.

ProjectReference tiene ID/CustomerID/Currency/Revision/Archived/Origin; leer contacto del mismo customer se hace antes de project bajo protocolo de lectura preliminar/revalidación, o lectura sin nuevo lock; nunca se bloquea party después. RetireApprovalInput propuesto lleva ExpectedRevision/ApprovalOperationID/Reason y cierra plan; P-4 A está decidida, pero usar solo tras aprobación e implementación del delta de 004. No reinterpreta ApplyQuoteApprovalInTx como un método de anulación.

## 8. Contratos HTTP e integración outbound

### 8.1 Inbound

Base /api/v1. Todas las rutas privadas quotes.manage y projects.manage; permisos extra por DD-8. IDs malformados/ajenos 404; query inválida 400; error de tipo/JSON/desconocido 400, formato/rango 422. Sesión 401/permiso 403 antes de buscar; CSRF para mutaciones; no-store.

| Método/ruta | Propósito y respuestas específicas | Fase |
|---|---|---|
| GET /projects/{projectId}/quotes | Lista filtros status/paginación,200 | 1 |
| POST /projects/{projectId}/quotes | Crear borrador vacío con defaults y request,201/409 | 1 |
| GET /quotes/{quoteId} | Agregado con totales/capabilities/document metadata,200 | 1 |
| PUT /quotes/{quoteId} | Reemplazar contenido draft,200/409/422 | 2 |
| POST /quotes/{quoteId}/duplicate | Nuevo draft mismo proyecto/moneda actual/número,201/409 | 3 |
| POST /quotes/{quoteId}/discard | Retiro comercial draft/sent/expired,200/409 | 3 |
| POST /quotes/{quoteId}/cancel | Cancelación correctiva Admin con causa,200/409 | 3 |
| POST /quotes/{quoteId}/preview | PDF borrador con revisión,200 PDF/409 | 4 |
| POST /quotes/{quoteId}/send | Emitir snapshot/enlace y fijar cliente histórico,200/409 | 5 |
| GET /quotes/{quoteId}/pdf | Copia emitida autenticada incluso retirada,200 PDF/404 | 5 |
| GET /quotes/{quoteId}/share | Mismo enlace activo y canales opcionales,200/409 | 5 |
| POST /quotes/{quoteId}/revoke-link | Admin revoca con causa,200/409 | 5 |
| GET /public/quotes/{tenantId}/{linkId}/{signature}/pdf | Solo PDF sin sesión,200/404/429 | 5 |
| POST /quotes/{quoteId}/approve | Admin, libro de 004/007 transaccional,200/409 | 7 BLOQUEADA |
| POST /quotes/{quoteId}/void-approval | Admin con motivo,200/409 | 8 BLOQUEADA |

Todas declaran 503 recuperable (base, sesión, S3, proveedor instalado) y 500 bug. Las de JSON/body declaran 413/415/422; públicas 404/429, sin 401/403 como permiso de sesión. method 405 global Allow, salvo CSRF que puede interceptar antes. GET pdf privado de draft responde 404 documento inexistente; preview requiere draft activo. share sobre cancelled/discarded/invalidated/revocado 409 sin URL. Envío ya emitido con request nuevo 409; replay idéntico 200 conserva emisión aun con estado posterior, sin reactivar enlaces. Idempotencia del comando no implica autorizar lectura de una URL ya revocada.

### 8.2 Outbound

| Integración | Contrato y errores |
|---|---|
| S3 existente | Put/Get/Delete ObjectStorage por credenciales actuales, key interna tenants/{id}/quotes/{quote}/{document-attempt}.pdf, MIME application/pdf. Sin red arbitraria/URL del usuario. Respetar contexto y timeout existente de request/servidor; limpieza/reconciliación de 5 s como patrón de 004. No retry automático de mutación de DB ni overwrite. Get missing con referencia activa 503 +alerta integridad; storage unavailable 503, sin 404 externo falso. |
| Logo/identidad | CompanyDocuments sobre tenant de 001/002; nombre, tax_id, address, phone, email permitidos según datos existentes, logo opcional y zona. No consultas a store ajeno. Snapshot materializado antes de render. No afirman APIs InTx que no existen. |
| Catálogo de 002 | Lecturas internas por interfaz propia, no HTTP; copy de unidad/descripción/reference_price opcional. Archivado solo impide nueva selección. Default de texto/validez se toma al crear. |
| Cliente de 003 | Documento de contacto solo customer, sin otros roles/reference pay/balances. WhatsApp deriva número principal con comportamiento de 003. Contacto cambiado no altera PDF emitido; get share puede usar destinatario actual. |
| wa.me/mailto | Solo URL entregada a navegador; no autenticación/headers/timeouts del backend porque no hace llamada. Error abrir app/envío cancelado no revierte la emisión ni demuestra recepción. RFC 6068 no define adjuntos MIME en body de mailto. |
| Libro de 007/project 004 | Llamadas internas misma tx, sin red, timeout/retry nuevo ni outbox financiero. Ausencia 409; error temporal 503; rechazo definitivo 409/422 sin estado terminal añadido. |

## 9. Modelo de errores

Errores centinela nuevos quote.ErrNotFound/ErrInvalidState/ErrRequestConflict/ErrCapabilityUnavailable/ErrOutcomeUnknown/ErrDocumentMissing y FieldErrors compatibles; wrapping con %w/errors.Is/As sin exponer err.Error a cliente/log. No ampliar ErrorCode compartido para cada causa.

| Causa | HTTP/code | Efecto y recuperación |
|---|---|---|
| Sin sesión/permiso | 401 unauthenticated/403 forbidden | Sin consulta autorizada ni estado nuevo. |
| Recurso ajeno/id malformado/link inválido |404 not_found | Definitivo para esa petición; sin revelar causa de token. |
| Revisión vieja, archivo, transición inválida, request distinto, capacidad ausente, fuente existente, cobros |409 invalid_state | Rechazo sin escritura; releer/corregir contexto. No pasar a cancelled/failed. |
| Campos/rango/total cero/plan inválido |422 validation_failed | Sin efecto, errors con paths indices cero sin valores. |
| JSON/formato de tipo/unknown |400 malformed_request | Sin efecto. Decimal string semántico inválido 422. |
| Cuerpo/MIME |413 payload_too_large/415 unsupported_media_type | Sin efecto. |
| Rate limit público |429 rate_limited y Retry-After | Recuperable; sin lookup si límite IP superado. |
| DB/S3/render por recurso dependiente no disponible |503 service_unavailable | Estado preservado; posible COMMIT incierto requiere request/relectura. No auto-reintentar callback. |
| Bug renderer o RLS/grants inesperados |500 internal | Alerta con código saneado; ninguna deuda parcial. |
| Cancelación/descarte válidos |200 transición explícita | Estos sí son retiros terminales, con causa/actor/UTC; no son errores temporales. |

## 10. Seguridad

BOLA/IDOR: tenant en toda FK/query; row-level security no reemplaza checks del handler; nested projectId siempre coherente con quoteId. Capacidad pública permite solo bytes del documento emitido, no DTO histórico. Token no confiere permisos financieros y cookie no sustituye firma. Un UUID de tenant válido por sí solo nunca es autorización. No almacenar firmas en logs/audit/trace y no registrar raw RequestURI ni query; proxy/CDN/APM deben redactar **todo el path** de /api/v1/public/quotes antes de producción. Un 404 sin ruta debe seguir ocultando path bruto por logging global existente. No analítica/recursos externos en descarga.

Límites iniciales propuestos: público por IP (IPv4 exacta/IPv6 /64) burst 20 +1/3s; después de firma válida por enlace burst 10 +1/6s; idleTTL≥hora y políticas existentes de ratelimit. El límite por enlace nunca crea buckets para firmas inválidas. Son cuotas por proceso, no defensa distribuida global; cuota de proxy si se escala y medición de cardinalidad en cierre. No CORS público permisivo ni bypass CSRF para métodos inseguros; no los hay. HSTS/HTTPS común. Firma solo formato canónico, comparación constante. Cryptographic keys fuera repo/config sensible protegida, arranque exige key/version cuando módulo público activo; no fallback vacío.

Auditoría funcional: creación/edición/copia/envío/descarte/cancelación/revocación/invalidación/aprobación/anulación en tx, actor/UTC/ids y campos, sin texto/importes. Motivos viven en filas de evento comercial, no audit.Data. GET públicos no crean auditoría de negocio por cada descarga: métricas agregadas, sin IP/token/tenant como etiquetas; así polling/robots no generan escrituras de terceros. Leer documentos requiere autorización antes de S3, y revocar no borra evidencia. No datos de proveedores/socios/empleados ni costos en snapshot/PDF/respuestas/errores. Texto comercial libre puede contener datos sensibles introducidos por usuario: se muestra como texto compartido y no se clasifica mágicamente.

## 11. Estructura de paquetes

Árbol propuesto, no archivos existentes ni implementación:

```text
internal/quote/
  quote.go                 tipos, estados, errores y puertos consumidores
  service.go               casos de uso y runner
  calculations.go          reglas puras de cantidades/descuento/IVA
  documents.go             snapshot, preview/emisión y reconciliación
  links.go                 estado de acceso y firmas de enlace
  approvals.go             coordinación InTx dependiente de 004/007
  commercial_links.go      proveedor de CommercialLinks de 004
  http.go                  adaptación contrato, permisos y errores
  pdf/                     adaptador gopdf de DocumentRenderer
  store/                   sqlc propio
internal/app/              composición real, rutas privadas/públicas y adaptador combinado de vínculos
internal/project/          accessor de lock y delta InTx aprobados, sin import quote
internal/settings/         lecturas snapshot/defaults declaradas por consumidor
internal/party/            contacto documental customer sin finanzas
internal/tenant/           branding snapshot sin publicar key
```

Interfaces pequeñas y tipos de valor del módulo; no repositorio genérico, ORM, bus de eventos ni extracción prematura de paquete money. Tests junto al comportamiento, nombres por funcionalidad (send_integration_test.go), nunca phase/review/T-005 en nombre. Trazabilidad en comentario. Archivo de 005 del contrato solo se registra en loader al implementar sus rutas.

## 12. Observabilidad y operación

### 12.1 Eventos y métricas

Eventos seguros: quote_command_committed, quote_command_conflict, quote_document_publish_failed, quote_commit_uncertain, quote_document_missing, quote_link_revoked y quote_currency_invalidated; request técnico, operación cerrada, outcome/stage/code y tenant/quote id solo en logs autenticados autorizados (sin etiquetas métricas de alta cardinalidad). Nunca err del proveedor tal cual. Métricas expvar con patrones existentes: duración render/publish/read y conteos por resultado cerrado, fallas de S3 por operación, resultado incierto, rechazo de capacidad y valid/invalid/ratelimited públicos. No etiquetas firma/URL/link/tenant/quote/cliente/importes. Traces por etapas preparadas/renderer/storage/tx, sin contenido ni huella.

### 12.2 Runbook

| Señal | Primer diagnóstico y acción |
|---|---|
| Publicación 503 antes de tx | Distinguir branding/render/Put por código; comprobar bucket/credenciales/logo; releer draft y repetir mismo request. |
| COMMIT unknown creciente | Consultar comando de empresa bajo mismo lock; devolver resultado si está confirmado. No borrar candidato ni repetir con request nuevo hasta resolver. |
| Documento referenciado ausente | Alertar integridad, revisar key por acceso restringido fuera logs, backups/S3; no regenerar silenciosamente desde datos actuales. |
| Público 404 | Verificar internamente estado del enlace/invalidación/cancelación y key-version, sin devolver diagnóstico al público. Revocado es resultado esperado. |
| Rate limit creciendo o memoria buckets | Revisar tasa/cardinalidad, IP confiable/trusted proxy y TTL; no quitar límite como solución. |
| Intento aprobación 409 por capacidad | Confirmar capacidad de 005, libro de 007 y 004 fase 8 reales; nunca habilitar stub para destrabar. |
| Deadlock/lock espera | Revisar orden de 004; cancelación 503 revierte. No retry con cuerpo viejo; investigar escritores de 007/010 que toman project después de operación. |
| PDF lento | Separar render/logo/Put, tamaño/ítems/concurrencia; medir contra SC-002 y volver a diseño si hace falta límite o cola. |

### 12.3 Requisitos de despliegue

D-1: proxy/app/CDN/APM no registran tokens, URLs completas, query, cuerpos, destinatarios, filename o bytes; canarios autenticados y públicos con secreto distinto verifican ausencia incluyendo 404/405/429/500. D-2: bucket privado, cifrado/transporte y políticas existentes de S3; ninguna URL pública/presign accesible. D-3: key de firma dedicada disponible y versión estable entre instancias, sin logs; plan de rotación/restauración de secretos con backups para reproducir enlaces vigentes. D-4: rol tenant/filtros/RLS tests y grants mínimos; no rol global nuevo para público. D-5: documentos no cacheados por service worker/proxy ni indexados; comprobar headers reales y CDN. Estas condiciones se verifican antes de producción, no se afirman por declararlas.

## 13. Performance y pruebas de carga

Objetivos propuestos por P-3: render PDF p95 <3 s y publicación total p95 <3 s medidos por separado, 50 ítems con textos distribuidos que caben ≤64 KiB, logo≤2MiB/dimensiones de 001, concurrencia 5, entorno/versiones declaradas y sin confundir promedio con percentil. SC-002 todavía **no medido**; el diseño no afirma capacidad/benchmark de gopdf. Lista/ficha p95 <500 ms con 10.000 quotes/tenant, list limit 100, documentos públicos p95 de autorización <200 ms excluye transferencia de S3. SC-001 requiere prueba de uso móvil <5 min y coordinación frontend posterior.

Render fuera de tx, lotes para referencias, índices tenant/project/number y estado, no N+1. Documentos congelados evitan regenerar en cada GET. Límite propuesto de salida de 15 MiB/100 páginas para detectar documento patológico (422 si datos exceden capacidad documentada, ningún envío); render sin recursos remotos. Estos topes quedan confirmados por P-3 B (resto igual a A) y se conservan tras revisar el máximo de 50 ítems: textos extensos, 60 condiciones, logo y saltos de página pueden dominar la salida. Son límites independientes; no se infiere una página por ítem ni se reduce el máximo a 50 páginas. Probar 15 MiB y 100 páginas exactos y cada exceso; el adaptador debe paginar sin truncar, detener el exceso y preservar el borrador. Todavía falta medición real de recursos/latencia y aprobación del conjunto. No se propone caché/worker extra sin evidencia. Pruebas de aislamiento/concurrencia reales son prioridad sobre microbenchmark local.

## 14. Supuestos y preguntas abiertas

Respuestas canónicas en [spec.md, sesión 2026-12-17](spec.md#sesión-2026-12-17): P-1 B, P-2 A, P-3 B, P-4 A, P-5 A, y prohibición confirmada de aprobación por Operador. No quedan preguntas nuevas de producto en esta ronda: duplicate existente permite copiar y editar sin retirar automáticamente el original. La matriz restante de ADR-041 y el conjunto de diseño siguen propuestos. La integración de 004 ya aprobada no se reabre.

Bloqueantes de toda implementación de 005: diseñar/aprobar primero 006/007, revisar los puntos de §3 y volver a aprobar spec/plan/tasks/ADR de 005; confirmar dependencia/licencia/fuente tipográfica ADR-040; coordinar delta de permisos de 001. Bloqueantes solo de fase 7: diseño aprobado y libro real de 006/007,004 fase 7/8 y protocolo compatible. Solo fase 8: delta RetireQuoteApprovalInTx de 004 aprobado/implementado según política P-4 A decidida; no inventarlo en código.

## 15. Riesgos y mitigación

| Riesgo | Mitigación y límite |
|---|---|
| Puertos financieros de 005 antes de diseñar 007 | Requisito consumidor provisional sujeto a ajuste al aprobar 006/007, gate P-1 B; volver a revisar/aprobar todo 005, incluido núcleo autónomo. No congelar DDL ajeno aquí. |
| Publicación no atómica PostgreSQL/S3 | Put previo, referencia transaccional y compensación solo con prueba; posibles huérfanos privados explícitos. |
| Filtración de enlace por logs/compartir | Token secreto, redacción end-to-end/canarios, no-store/referrer; destinatario puede reenviarlo, revocación no recupera copias. |
| gopdf no resuelve layout por sí solo | Adaptador pequeño y pruebas visuales/textuales de español/paginación; pin/dependencias/licencias/medición antes de entregar. |
| Cambio de permisos contra 001 actual | Hallazgo explícito y ADR-041 Proposed; actualización conjunta aprobada, tests matriz y no conceder Admin por ocultar botón. |
| Anulación con neto cero o plan alterado | Guard existencia de cobros, source y lock compartido; delta de 004 explícito, replays antes de retiro actual. |
| Contrato nuevo sin loader | Lint Redocly específico ahora; tasks agregan Documents/rutas luego; make lint solo no certifica YAML de 005. |

## 16. Matriz de mantenimiento

| Cuando cambie | Actualizar en el mismo cambio |
|---|---|
| Ruta/payload/permiso/error | OpenAPI de 005, tests contrato/rutas, plan§8/9, matriz de 001 si permiso nuevo y tipos cliente por frontend. |
| Unidad/precisión/redondeo/descuento/IVA/límite | P-3 aprobada, DD-3/4, data-model/contrato, escenarios B201/B202 y contenido PDF. |
| Estado/retiro/moneda/vigencia | reglas de spec, stateDiagram, ADR-038, CommercialLinks y casos de 004/005; no editar Accepted sin nuevo ADR. |
| Clave/ruta pública/cache/rate limits | ADR-039, contrato, runbook/deploy canarios, tests seguridad y rotación. |
| Snapshot/logo/layout/biblioteca | research/ADR-040, modelo de documento, fixtures y licencia/fuente; no regenerar emitidos. |
| Frontera aprobación/anulación de 007/004 | Sus diseños aprobados y 005§4.6/4.7, tasks B703/B803 reales y modelo-dominio. |
| Comandos/runner/registro de contrato | README/Makefile o loader en implementación, tasks y resultado real de checks. |

## 17. Glosario e impacto documental

Agregar sección propuesta de 005 en glosario/modelo-dominio distingue QuoteDocument, QuoteLink, QuoteApproval, PaymentTerms y cancelación de Void de movimiento. ADR-038–041 nuevos Proposed e índice actualizado; no editar ADR Accepted. No cambiar visión/spec 006–010 ni ui.md. La nota aprobada de 004 de spec 005 queda íntegra. Futuro delta de 001 y 004 solo tras aprobación explícita de sus cambios, no autorizado por escribirlos aquí.

## 18. Hallazgos y validación del diseño

- Confirmado: NoCommercialLinks es marcador real actual, no implementación de 005; FinanceSnapshot operativo no contiene monto/cobrado completos; ApplyQuoteApprovalInTx no existe aún.
- Confirmado: 001 permite aprobación a Operador; pedido actual exige Admin. Se documenta el cambio sin presentar como vigente.
- Confirmado: contract.Documents carga 001–004 y web/redocly.yaml registra 001–004; make lint no valida 005 nuevo. No se modifica configuración ni código en esta entrega.
- Validación del conjunto y resultados reales de esta ronda se registran en research y en /Users/federicodelillo/Documents/Codex/crm-progreso/codex-005-diseno-decisiones-1.md. La propuesta previa está en codex-005-diseno-backend.md. Sin benchmarks ni aprobación global de producto por diseño.
