# Modelo de datos: Proyectos

**Fecha**: 2026-12-09 · **Estado**: Aprobado por el usuario con spec y plan.
[Spec](spec.md) · [Plan](plan.md) · [Contrato canónico](contracts/openapi.yaml)

DDL **conceptual**, no migración ejecutable. Nombres `app.*`; UUIDv7 públicos generados por servidor; todas las filas con `tenant_id` y FK a empresa. Los tipos e índices se validan con PostgreSQL real durante implementación. No se crea ninguna tabla financiera paralela a 006/007.

## 1. Diagrama ER

`PARTY_ROLE`, `STAGE` y `USER` existen. `FINANCIAL_OPERATION` es una frontera futura de 007, no una tabla definida aquí. Los tres libros se mantienen separados.

```mermaid
erDiagram
    TENANT ||--o| PROJECT_COUNTER : numera
    TENANT ||--o{ PROJECT : posee
    PARTY_ROLE ||--o{ PROJECT : cliente
    STAGE ||--o{ PROJECT : actual
    PROJECT ||--o{ PROJECT_CURRENCY_CHANGE : moneda
    PROJECT ||--o{ STAGE_CHANGE : historial
    PROJECT ||--o{ NOTE : bitacora
    PROJECT ||--o{ ATTACHMENT : documenta
    USER ||--o{ NOTE : autor
    USER ||--o{ ATTACHMENT : autor
    PROJECT ||--o{ PAYMENT_SCHEDULE : versiones
    PAYMENT_SCHEDULE ||--|{ PAYMENT_SCHEDULE_ITEM : contiene
    PROJECT ||--o{ FINANCIAL_OPERATION : referencia_futura
    PROJECT {
        uuid id PK
        uuid tenant_id FK
        bigint number
        uuid customer_id FK
        text customer_role
        uuid stage_id FK
        text currency
        bigint revision
        text origin
        date estimated_delivery_date
        timestamptz archived_at
    }
    ATTACHMENT {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid author_user_id FK
        text object_key
        bigint size_bytes
        text content_type
        text sha256
        timestamptz removed_at
    }
    PAYMENT_SCHEDULE_ITEM {
        uuid id PK
        uuid tenant_id FK
        uuid schedule_id FK
        integer position
        date due_date
        bigint amount_cents
        text currency
        integer input_basis_points
    }
```

## 2. Tablas de la entrega autónoma

Convenciones compartidas: `id uuid PK`, `tenant_id uuid NOT NULL`, `created_at timestamptz NOT NULL` UTC y `UNIQUE(tenant_id,id)` en destinos de FK. Toda FK entre filas de negocio incluye tenant. No `ON DELETE CASCADE`. Campos públicos nunca son ids secuenciales de base. Textos recortados en Go; largos medidos sobre entrada antes de recortar, como 003. En opcionales vacío se normaliza a NULL.

### 2.1 `app.project_counters`

| Columna | Tipo / restricción |
|---|---|
| tenant_id | uuid PK, FK a tenants |
| last_number | bigint NOT NULL, 0..9.007.199.254.740.991 |
| created_at, updated_at | timestamptz NOT NULL |

Se crea de manera perezosa dentro de alta con conflicto resuelto por PK; bloqueo `FOR NO KEY UPDATE` antes de incrementar. Empieza en cero y asigna uno. La actualización y el proyecto son parte de la misma transacción. No se usa una secuencia global ni se reinicia al archivar. Sin rango fijo de cuatro dígitos: P-0001…P-9999…P-10000. Al agotar rango, 409 invalid_state sin rollover. Orden de locks: settings, parties, roles, counter, project cuando corresponda; altas no bloquean proyectos preexistentes.

### 2.2 `app.projects`

| Columna | Tipo / restricción | Sensibilidad |
|---|---|---|
| id, tenant_id | UUID y FK comunes | Identificadores internos de negocio |
| number | bigint NOT NULL, 1..MAX_SAFE; UNIQUE(tenant_id,number) | No secreto; nunca autorización |
| name | text NOT NULL, 1..120 | Puede identificar cliente/obra |
| search_name | text NOT NULL, 1..480, Fold(name) | Personal derivado |
| customer_id | uuid NOT NULL | Personal por relación |
| customer_role | text NOT NULL DEFAULT customer, CHECK = customer | Solo destino cliente |
| stage_id | uuid NOT NULL | Operativo |
| currency | text NOT NULL, ARS o USD | Comercial |
| address | text NULL, 1..300 | Personal/localización |
| search_address | text NULL, 1..1200; mismo NULL que address | Personal derivado |
| estimated_delivery_date | date NULL | Fecha de negocio, sin hora |
| description | text NULL, 1..2000 | Texto libre, puede ser personal |
| origin | text NOT NULL, normal u ongoing | Inmutable; ongoing solo al activar 007 |
| revision | bigint NOT NULL, 1..MAX_SAFE | Versión del agregado |
| request_id | uuid NOT NULL | Idempotencia de alta |
| request_actor_id | uuid NOT NULL | FK compuesta users(tenant_id,id) |
| request_hash | text NOT NULL, 64 caracteres hex SHA-256 | Huella del comando normalizado, no texto recuperable |
| archived_at | timestamptz NULL | Retiro lógico |
| created_at, updated_at | timestamptz NOT NULL UTC | Auditoría básica |

FK `(tenant_id,customer_id,customer_role) → party_roles(tenant_id,party_id,role)`; FK `(tenant_id,stage_id) → stages(tenant_id,id)`. Cliente activo y etapa no retirada se validan en proveedores bajo locks; la FK por sí sola no lo garantiza. `UNIQUE(tenant_id,request_id)` para creación, compartido entre alta normal y en curso; misma solicitud con otro actor/cuerpo da 409. Sin columnas `amount`, `collected`, `balance`, `cost`, `exchange_rate` ni `approved_quote_id`: la fuente comercial la provee el módulo financiero, con el presupuesto de 005 como origen de la operación de 007.

Índices conceptuales:

| Índice | Uso / motivo |
|---|---|
| (tenant_id,number DESC,id) | Lista por defecto estable; número exacto/formateado |
| (tenant_id,stage_id,number DESC,id) WHERE archived_at IS NULL | Columna del tablero por etapa |
| (tenant_id,customer_id,number DESC,id) | Proyectos de ficha de cliente, incluidos archivados cuando se solicitan |
| (tenant_id,search_name,id) | Cota por tenant y búsqueda normalizada; contenido escanea subconjunto, no promesa de seek por prefijo |
| (tenant_id,estimated_delivery_date,id) WHERE archived_at IS NULL | Fecha/atraso; abierto se valida contra tipos de etapa obtenidos del proveedor |

No índice por cada filtro: se revisan consultas lentas en la medición base. `closed` y `overdue` son derivados, no columnas que queden desactualizadas a medianoche.

### 2.3 `app.project_stage_changes`

| Columna | Tipo / restricción |
|---|---|
| id, tenant_id, project_id | UUID; FK compuesta projects |
| from_stage_id | UUID NULL; FK compuesta stages (NULL en creación) |
| to_stage_id | UUID NOT NULL; FK compuesta stages |
| from_name, from_type | text NULL, ambos o ninguno; límites 60 y enum open/won/lost |
| to_name, to_type | text NOT NULL, límites 60 y enum |
| actor_user_id | UUID NOT NULL, FK compuesta users |
| created_at | timestamptz UTC |

Solo INSERT/SELECT para runtime; snapshots operativos, sin contacto/importe. Primer evento desde NULL a etapa inicial; no evento si el destino es el actual. Índice `(tenant_id,project_id,created_at DESC,id DESC)`. Cambiar el nombre de la etapa no reescribe el historial. Se muestra autor desactivado por referencia histórica; nunca se bloquea ni borra users por este módulo.

### 2.4 `app.project_notes`

| Columna | Tipo / restricción |
|---|---|
| id, tenant_id, project_id | UUID, FK compuesta projects |
| author_user_id | UUID NOT NULL, FK compuesta users |
| body | text NOT NULL, 1..2000; texto plano |
| request_id, request_hash | uuid y SHA-256; UNIQUE(tenant_id,request_id) |
| created_at | timestamptz UTC |

Append-only según P-5: sin UPDATE/DELETE. La huella cubre project_id, autor y body normalizado. Texto personal fuera de auditoría/logs, escape al renderizar; no se acepta HTML enriquecido. Orden `created_at DESC,id DESC`, paginado. Guardar nota incrementa revision/updated_at de projects en la misma transacción.

### 2.5 `app.project_attachments`

| Columna | Tipo / restricción |
|---|---|
| id, tenant_id, project_id | UUID, FK compuesta projects |
| author_user_id | UUID NOT NULL, FK compuesta users |
| object_key | text NOT NULL UNIQUE; generada tenants/{tenant}/projects/{project}/attachments/{uuidv 7}.ext |
| content_type | enum image/jpeg, image/png, application/pdf |
| size_bytes | bigint NOT NULL, 1..15.728.640 |
| sha256 | 64 hex del contenido, no ETag S3 |
| width, height | integer NULL para PDF, >0 para imagen; ≤12000 y producto ≤40.000.000 |
| request_id, request_hash | uuid/SHA-256; UNIQUE(tenant_id,request_id) |
| removed_at | timestamptz NULL |
| removed_by_user_id | uuid NULL FK compuesta users; ambos campos de retiro o ninguno |
| object_deleted_at | timestamptz NULL; solo tras retiro y Delete confirmado |
| created_at | timestamptz UTC |

No se guarda nombre/ruta original ni URL S3. Se ofrece nombre generado `attachment-{id}.jpg|png|pdf`. Metadata, bytes, digest y prefijo son sensibles; object_key/sha256 jamás salen en DTO ni logs. La huella de solicitud incluye contenido SHA-256, tamaño, MIME, project_id y autor; dos archivos idénticos con distinta solicitud son dos adjuntos válidos. No se agrega cuota de cantidad por proyecto en el MVP; el lock protege estado y reenvíos, no un cupo. Índice `(tenant_id,project_id,created_at DESC,id DESC) WHERE removed_at IS NULL`; índice de retirados sin limpieza (`project_attachments_cleanup_idx`), que usan el barrido horario y su medición por empresa (ADR-037). Solo se actualizan campos de retiro/limpieza. La fila no se borra; el blob sí puede retirarse tras COMMIT. Sin estado pending confirmado: Put precede la referencia.

### 2.6 `app.project_currency_changes`

| Columna | Tipo / restricción |
|---|---|
| id, tenant_id, project_id | UUID; FK compuesta projects |
| from_currency, to_currency | text NOT NULL ARS/USD; distintos |
| project_revision | bigint NOT NULL, 1..MAX_SAFE; UNIQUE(tenant_id,project_id,project_revision) |
| actor_user_id | UUID NOT NULL; FK compuesta users |
| reason | text NOT NULL, 1..2000, texto plano; motivo interno compartido con ambos roles de la empresa |
| created_at | timestamptz UTC NOT NULL |

Append-only, solo INSERT/SELECT, sin UPDATE/DELETE. Un evento por cambio efectivo, en la misma tx que proyecto, borradores e invalidación de enviados de 005. No evento para no-op ni para alta. Índice (tenant_id,project_id,created_at DESC,id DESC); paginado por GET currency-history, sin datos de otro tenant. No se copia reason a audit.data ni logs. Estas filas explican cambios operativos, no convierten ni reescriben movimientos monetarios. Se incorporan en fase 2 junto con PATCH; nunca se permite un cambio efectivo sin historia.

## 3. Plan de cobros (tablas propias de 004; activación dependiente)

Se crean en fase 8, antes de activar la aprobación de 005, y no como requisito de la primera entrega. Son datos de acuerdo, no movimientos. Datos iniciales de proyecto/bitácora no requieren backfill financiero.

### 3.1 `app.project_payment_schedules`

| Columna | Tipo / restricción |
|---|---|
| id, tenant_id, project_id | UUID; FK compuesta projects |
| version | bigint NOT NULL 1..MAX_SAFE; UNIQUE(tenant_id,project_id,version) |
| basis_amount_cents | bigint NOT NULL, 1..MAX_SAFE; base original de esa versión |
| currency | text NOT NULL ARS/USD, igual al proyecto al guardar |
| created_by_user_id | UUID NOT NULL; FK compuesta users |
| created_at | timestamptz UTC NOT NULL |
| ended_at | timestamptz NULL; cierre por reemplazo o retiro |
| ended_by_user_id | UUID NULL; FK compuesta users |
| end_reason | enum replaced/removed NULL; los tres campos de cierre juntos o todos NULL |

Cada guardado efectivo crea una versión, conservando las anteriores. Índice único parcial (tenant_id,project_id) WHERE ended_at IS NULL: como máximo una vigente. Quitar cierra la vigente como removed, sin borrar filas; reemplazar la cierra como replaced e inserta la nueva en la misma tx. Nuevo plan tras retiro continúa la numeración. El lock del proyecto serializa asignación de versión, cierre, creación y auditoría. Un PUT idéntico al plan vigente es no-op; revisión vieja sigue 409 para PUT. No hay huecos confirmados ni versiones nuevas por reenvío idéntico de aprobación 005.

Cabecera y cuotas originales no se actualizan; solo se admite transición única de los campos de cierre de NULL a completos, nunca reapertura ni edición de un cierre. UPDATE condicionado a ended_at IS NULL; servicio y pruebas SQL verifican el protocolo. No DELETE en ninguna tabla de plan. No excepción a ADR-028 ni nuevas facultades de borrado. El máximo de 60 se aplica a las cuotas **de cada versión**, no al número de versiones. GET history conserva fechas/importes y creador/cierre, sin calcular cobertura histórica con cobros actuales; solo la vigente alimenta resumen y proyección.

### 3.2 `app.project_payment_schedule_items`

| Columna | Tipo / restricción |
|---|---|
| id, tenant_id, schedule_id | UUID, FK compuesta cabecera |
| position | integer NOT NULL, 1..60, UNIQUE(tenant_id,schedule_id,position) |
| description | text NULL, 1..120 |
| due_date | date NOT NULL |
| amount_cents | bigint NOT NULL, 1..MAX_SAFE |
| currency | text NOT NULL ARS/USD |
| input_basis_points | integer NULL, 1..10000; solo origen informativo del cálculo |
| created_at | timestamptz UTC |

La suma se valida con enteros amplios antes de insertar. Misma moneda en todas las cuotas y cabecera se garantiza en servicio y FK compuesta adicional `(tenant_id,schedule_id,currency)`; cabecera referencia moneda de proyecto mediante validación bajo lock (no FK que bloquee su corrección previa). Cada versión crea nuevos ids de cuota y conserva los anteriores; no hay FK desde cobros. INSERT de cabecera/items nuevos y cierre de la anterior es el reemplazo atómico. Cobertura/estado/vencido/diferencia no se persisten. Orden de aplicación `due_date,position,id`. La fecha de vencimiento es día local, no instante UTC.

## 4. Hechos financieros externos y formas de datos

No se fija el DDL de 005–010. Se fija qué debe garantizar su adaptador para 004 (ADR-035):

| Dato/operación | Forma exigida por 004 | Autoridad |
|---|---|---|
| Fuente base | none/approved_quote/ongoing; id de operación, Money base, Money de referencia nullable en otra moneda | Aprobación de 005 y operación de 007, o alta en curso de 007 |
| Ajuste | UUID, request_id, project_id, tipo addition/discount, descripción 1..2000, Money positivo, fecha efectiva, autor; voided_at/void_reason | Operación inmutable de 007 coordinada desde proyecto |
| Alta en curso | project_id, request_id, effective_date, agreed Money >0, collected_before Money 0..agreed misma moneda, reference Money nullable en otra moneda | Operación de 007, sin caja |
| Cuotas opcionales al aprobar | ApplyQuoteApprovalInTx(ctx,tx,principal,project_id,QuoteApprovalInput) verifica la fuente nueva de 007, materializa el plan y cambia revisión dentro de la tx de aprobación; fallo revierte también presupuesto/deuda; nil conserva plan | 005 coordina; 004 guarda cuotas; 007 conserva deuda (plan §4.7) |
| Totales | amount Money ≥0; collected SignedMoney; balance SignedMoney; fuente vigente y revisión financiera | Proveedor dentro del db.Tx del llamador |
| Cobros | id/fecha, received Money, applied SignedMoney en moneda de proyecto, estado/compensaciones | 007; 010 añade rechazos como nuevas operaciones |
| Costos | id de imputación/origen/categoría, Money en moneda de origen, vigente/anulado | 006/007, devengo; no pagos |

El listado de ajustes exige projects.manage + balances.view bajo P-6 A; el adaptador de 007 distingue esa lectura comercial de crear/anular y de leer su libro general. No impone financial_operations.manage para consultar este detalle autorizado. No añade campos de costos/caja/sueldos; los textos comerciales se comparten tal como se escribieron.

`SignedMoney.amount_cents` rango [-9.007.199.254.740.991,+9.007.199.254.740.991], moneda ARS/USD, ambos obligatorios. El agregado se controla antes de emitir respuesta: el int64 de almacenamiento no autoriza mandar un número inexacto para JavaScript. Un desborde esperado por comando es 422 invalid_value; un agregado preexistente fuera de rango es falla de integridad 500/internal con alerta, nunca truncamiento. `collected` admite compensaciones; la regla concreta de cada operación es de 007/010, y el adaptador no puede contar anulados ni duplicar rechazo y anulación.

## 5. RLS y privilegios

Por cada tabla nueva: ENABLE y FORCE ROW LEVEL SECURITY, policy tenant_isolation con USING y WITH CHECK `tenant_id = (SELECT app.current_tenant_id())`. Queries siempre filtran tenant además de RLS. `crm_app` no accede directamente; roles de tenant reciben permisos por `crm_tenant`. Ninguna query de worker/sistema nueva ni BYPASSRLS. El barrido de limpieza de ADR-037 no agrega ninguna: reusa ListTenantIDs como crm_worker (solo tenants.id), y sus consultas nuevas sobre project_attachments corren con el rol de cada empresa, filtran `tenant_id = @tenant_id` y usan solo SELECT y UPDATE (object_deleted_at), que ya están otorgados.

| Tabla | SELECT / INSERT | UPDATE permitido | DELETE |
|---|---|---|---|
| project_counters | Sí | last_number, updated_at | No |
| projects | Sí | name, search_name, customer_id, currency, stage_id, address, search_address, estimated_delivery_date, description, revision, archived_at, updated_at | No |
| project_stage_changes | Sí | Ninguno | No |
| project_notes | Sí | Ninguno | No |
| project_attachments | Sí | removed_at, removed_by_user_id, object_deleted_at | No |
| project_currency_changes (fase 2) | Sí | Ninguno | No |
| project_payment_schedules (fase dependiente) | Sí | ended_at, ended_by_user_id, end_reason, una sola vez | No |
| project_payment_schedule_items (fase dependiente) | Sí | Ninguno | No |

Nunca actualizar tenant_id/id/created_at, número, origen, actor/request/hash ni bytes de archivo. Autoría y prohibición de finanzas sensibles son controles de servicio, no una policy por rol de usuario: PostgreSQL conoce empresa, no admin/operator (ADR-005/013).

Los barridos de catálogo deben incorporar tablas sin UPDATE, incluidos cambios de moneda e items de todas las versiones; planes no reciben DELETE. Se amplía regla de locks para proyectos/counters, conservando NO KEY UPDATE. No se otorgan privilegios financieros porque existan rutas con proveedor deshabilitado.

## 6. Consultas y locks por dueño

| Dueño | Firma/concepto | Contrato |
|---|---|---|
| settings | LockPipeline/GetActiveStageInTx/ListStagesInTx | Lock tenant_settings NO KEY UPDATE, leer etapas activas y referencias históricas; no tocar projects |
| settings.StageUsage (implementa project) | HasCurrentProjects(ctx,tx,tenant,stage) | EXISTS en projects, incluye archivados; sin locks de projects |
| party | RequireActiveCustomerInTx/CustomerSummariesInTx | Lock parties y party_roles NO KEY UPDATE, comprobar archivo/rol; summaries por lote sin roles ocultos |
| party.RoleUsage (implementa project) | HasUnarchivedProjects(ctx,tx,tenant,party) | EXISTS de proyectos no archivados, incluidos cerrados; solo lee projects, sin tablas ajenas |
| project/store | LockProject | NO KEY UPDATE; revisa identity/revision después de locks de referencias |
| project/store | ListProjects | tenant + filtros + number DESC/id; limit+1; sin N+1 |
| project/store | FindByRequest | Antes de mutar para reenvíos y tras COMMIT incierto bajo lock |
| project/store | ListNotes/ListAttachments/ListStageChanges | tenant+project y paginación |
| project/store | ListAttachmentCleanupCandidates (ADR-037) | tenant + removed_at ≤ corte + object_deleted_at IS NULL; ORDER BY removed_at, id; LIMIT; devuelve id, project_id, object_key, removed_at; índice project_attachments_cleanup_idx; sin lock |
| project/store | AttachmentCleanupBacklog (ADR-037) | tenant + removed_at IS NOT NULL + object_deleted_at IS NULL; devuelve count (bigint) y min(removed_at) (timestamptz nullable); mismo índice; sin lock |
| project/store | MarkProjectAttachmentObjectDeleted (existente) | UPDATE condicionado a removed_at IS NOT NULL AND object_deleted_at IS NULL, GREATEST(now, removed_at); lo usan el retiro y el barrido; único lock, el de fila implícito; sin LockProject |
| tenant (satisface project.CompanyDirectory) | CompanyIDs(ctx) | InSystemTx(crm_worker) + ListTenantIDs existente; solo tenants.id; también lo usa Reprovision |
| project (consume quote) | ApplyQuoteApprovalInTx | Misma db.Tx/tenant y LockProject ya tomado; verifica operación approved_quote en snapshot de 007; plan, revisión y auditoría sin COMMIT propio; fase 8 precede aprobación 005 |
| finanzas | snapshot/guards/commands | db.Tx explícito; snapshot bajo LockProject, todos los escritores de hechos/costos usan el mismo lock; sin tx propia ni stores ajenos |

El guard de rol solo necesita projects: no mezcla locks de settings dentro de RemoveRole. Se consulta después de LockPartyRole, junto a RoleBalances y en la misma transacción actual de party; implementa project.Service y lo inyecta app. El chequeo incluye cerrados no archivados (P-3), evitando una dependencia circular con settings. Archivar el proyecto libera este bloqueo de uso, pero nunca el bloqueo de saldo de 007.

## 7. Auditoría

`platform/audit` append-only en la misma transacción. Targets por UUID; nombres libres/archivos/campos monetarios no van en data.

| Acción | Target | data permitido |
|---|---|---|
| project.created / project.ongoing_created | project | origin, currency |
| project.updated | project | fields (lista cerrada de nombres) |
| project.stage_changed | project | from_stage_id, to_stage_id |
| project.archived / project.restored | project | objeto vacío |
| project.note_added | note | project_id |
| project.attachment_added | attachment | project_id, content_type, size_bytes |
| project.attachment_removed | attachment | project_id |
| project.currency_changed | project | currency_change_id, from_currency, to_currency (motivo solo en historial) |
| project.payment_schedule_replaced | project | previous_schedule_id nullable, schedule_id, version, item_count |
| project.payment_schedule_removed | project | schedule_id, version |
| project.adjustment_created / project.adjustment_voided | operación | project_id, kind (sin descripción/importe/motivo) |
| project.opening_voided | operación | project_id |

La auditoría identifica versiones sin duplicar importes; cada versión e items preservados aportan el acuerdo completo y sus autores/fechas. El motivo del cambio de moneda vive en project_currency_changes; la causa de cancelar/anular un presupuesto vive en 005 y es obligatoria. El motivo de anulación vive en la operación financiera, no en audit.data ni logs. Para ajustes de proyecto, P-6 A comparte ese motivo comercial y demás detalle con balances.view; crear/anular requiere los permisos financieros de Administrador. No se consultan datos de costos/sueldos/proveedores para esa respuesta; el texto libre se comparte tal como lo escribió su autor. No se duplica una auditoría por cada capa: 004 registra acción del proyecto; 007 registra hecho financiero según catálogo propio sin repetir la misma acción. Los lectores de auditoría financiera siguen protegidos por los permisos del propietario.

## 8. Mapeo a Go y migraciones

Tipos de valor `Project`, `StageChange`, `Note`, `Attachment`, `PaymentSchedule`; centavos int64, monedas string validadas, instantáneas time.Time UTC y fechas de negocio `Date` que representa YYYY-MM-DD sin hora (tipo local del módulo, no float ni timezone implícita). `Patch[T]` conserva ausente/null para dirección/fecha/descripción; campos obligatorios rechazan null. sqlc sigue privado en store.

La próxima migración libre al implementar agrega las cinco tablas del núcleo y sus grants/policies. No fijar el número 00012 como reserva si otro cambio lo ocupa antes. No hay backfill de proyectos; contador se crea perezosamente, no cambia signup 001. La migración posterior de planes depende de fase activada. La migración Down, solo desarrollo/despliegue autorizado, destruye historia y requiere evaluación operativa; no existe endpoint de borrado que la imite. No se editan migraciones 00010/00011 ya aplicadas.

## 9. Mantenimiento

Cada columna/constraint/índice/grant nuevo se refleja en migración, sqlc, barridos db/invariants, DTO de OpenAPI y tareas en el mismo cambio. Si se agrega una FK de operación financiera, su spec aporta el DDL y contrato de anulación que hoy no existe; no se inventa una FK polimórfica. Si cambia aplicación de cuotas, se actualizan spec, algoritmo en palabras del plan, pruebas de frontera y consumidor 009 juntos.
