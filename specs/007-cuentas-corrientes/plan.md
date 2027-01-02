# Plan técnico (backend): Cuentas corrientes

**Fecha**: 2026-12-19 · **Estado**: Aprobado por el usuario (2026-12-19), junto con 006;
P-1 B, P-2…P-9 A e I-1 A. ADR-045…047 Accepted. Sin implementación.
**Spec**: [spec.md](spec.md) · **Contrato canónico**: [OpenAPI](contracts/openapi.yaml).

## 1. Constitution Check

| Principio | Estado y evidencia del diseño |
|---|---|
| I. Simplicidad | ✅ Libro de deudas, caja y costo separados; una acción monetaria confirma en un paso. Sin plan contable, bus, saldo cacheado ni microservicio. Los comprobantes usan el slot de 006, sin un tercer subsistema. |
| II. Configuración | ✅ Categorías por clave y nombres/monedas existentes; ningún rubro codificado. ReferencePay no liquida nómina. |
| III. Aislamiento | ✅ tenant en tabla/query/FK, FORCE RLS, rol de empresa, HTTP/SQL/objetos cruzados en TDD. |
| IV. Dinero | ✅ Centavos int64 y moneda; ambos importes originales; sin tasa/float; hechos inmutables/tombstone común, saldo derivado y misma db.Tx. |
| V. SDD | ✅ Decisiones de producto P-1 B/P-2…P-9 A/I-1 A registradas; spec, plan y ADR-045…047 aprobados por el usuario el 2026-12-19, sin excepción constitucional. |
| VI. Tests primero | ✅ Fases Red/Green/Refactor, SQL/locks/caja reales, contrato y recomputación independiente. |
| VII. Mobile-first | ✅ Medios mixtos en un comando, JSON acotado y paginación; SC-002 requiere frontend y usuario. Sin offline. |
| Stack/convenciones | ✅ Go/REST/PG/React-TypeScript/OpenAPI/S3, monolito, docs ES e identificadores EN, instantes UTC y día local. |

No se modifica la Constitución ni un ADR Accepted. ADR-045…047
complementan ADR-031/035 y la base de 006 ADR-042/043; no los reemplazan.

## 2. Contexto real y evidencia

Brownfield, rama documental docs/007-party-accounts-design rebasada sobre `8491c04`
(docs/006-money-accounts-design, PR #152, 006 corregida con merge OK en su ronda 2).
Referencia de profundidad PR #119, git show 985a92c --stat: spec/plan/modelo/research/
contrato/tasks/ADR de 004. go.mod declara github.com/fdelillo/crm, Go 1.27/toolchain
1.27.5, chi 5.3.2, pgx 5.11.0, goose 3.28.0, minio-go 7.3.0 y libopenapi; sqlc en
tools.mod, testing nativo/table-driven y PostgreSQL 18 de fixtures/README. No se cambia
stack. PDF propone gopdf tras puerto propio, misma candidata de ADR-040 de 005, sin
aprobar aquel ADR ni instalarla; procedencia y límites en research R-8/ADR-047.

| Fuente abierta | Hecho observado y consecuencia |
|---|---|
| internal/platform/db/db.go | Tx liga tenant, no expone Commit y callback corre una vez después de comenzar; aislamiento por defecto. Misma tx no basta para snapshot de múltiples consultas. |
| internal/party/roles.go, archive.go, store/roles.sql | RoleBalances.NonZeroBalances se invoca tras party/role lock; RoleUsage separado; archivo permitido con saldo. `LockPartyRole` toma `party_roles` FOR NO KEY UPDATE y su comentario ya la nombra como el lock que el libro de 007 toma antes de mover un saldo. Quitar un rol es lógico (`removed_at`): la fila no se borra. NoLedgers aún instalado no implementa libro. |
| db/migrations/00011_parties.sql | `party_roles` tiene `GRANT UPDATE (removed_at, reference_pay_*, updated_at)` al rol de empresa: PostgreSQL admite row locks sobre esa tabla con el rol de runtime. |
| internal/testsupport/queryrules/rowlocks_test.go | DD-40 de 001, extendida por 003: `parties`/`party_roles` y `projects` solo se bloquean FOR NO KEY UPDATE; FOR SHARE sobre ellas falla el test. |
| internal/party/references.go | RequireActiveCustomerInTx toma party→role pero rechaza archivo antes de replay; se necesita nueva referencia que devuelve disponibilidad bajo lock sin rechazar anticipadamente. |
| internal/project/service.go, store/projects.sql | El alta normal toma tenant_settings (`LockPipelineInTx`) y luego party/role customer (`requireCustomer`) antes de su primera escritura, que es `EnsureProjectCounter`; el contador puede nacer en esa misma tx y el Project se inserta al final. `LockProject` es un SELECT con lock: no espera una fila que todavía no se confirmó. |
| internal/project/project.go/links.go/update.go/http_financial.go | FinanceSnapshot actual solo Balance; UnavailableFinance/Costs explícitos; CommercialLinks y guarda histórica reales; rutas monetarias, incluidas `opening/void` y `adjustments/{id}/void`, son handlers de capacidad con permisos propios, no implementación financiera. |
| internal/project/usage.go | RoleUsage consulta proyectos no archivados sin locks propios. No se reemplaza con saldo ni se consulta store ajeno. |
| internal/settings/categories.go/references.go | Cinco claves actuales, tipo fijo, archivo lógico; una categoría de sistema no se archiva (`ErrSystemCategory`). Referencias de categoría financieras son propuestas de 006, no APIs ya existentes. |
| internal/authz/authz.go | 16 permisos; Operador customer_receipts.create/balances.view y contacto proveedor, sin party_finances/manage caja/costos/anulación. Contacto proveedor no autoriza su libro. |
| platform/audit/audit.go, project/attachment_upload.go | Audit.Record en tx; patrón de reconciliación independiente 5 s y conservación ante COMMIT incierto. No registrar valores de negocio en audit.Data. |
| testsupport/contract/contract.go, Makefile | Documents carga 001–004 y rechaza ruta duplicada entre contratos; make check=lint+unitarias/integración -race. YAML nuevo exige lint específico. |
| 006 corregida (`8491c04`) y reportes de corrección 1 y revisión 2 | OperationDraft ligado a tx/actor/tenant, PostInTx, protocolo de anulación Prepare → Validate → MarkVoided → Apply con CashVoidPlan/VoidToken, CashBook como única fila de caja bloqueable, sin locks de cuenta ni de operations, comprobantes bajo CashBook. No hay código de operation/cash aún. |
| 004 plan/tasks F 7–F 9, contrato aprobado, ADR-035 | 007 autoridad; fuente ongoing para romper ciclo, cuotas propiedad project, costo al origen y activación por capacidad. El alta en curso (`POST /projects/ongoing`) es de 004: crea el Project y su fuente en la misma tx. `Receipt.received` es un único Money; `Adjustment.kind` usa addition/discount. |
| origin/docs/005-quotes-design | ApprovalLedger es consumidor provisional. Anulación exige existencia de cobros/ajustes vigentes; RetireQuoteApprovalInTx es delta de 004 aún no aprobado; ruta propia `POST /quotes/{quoteId}/void-approval`. |
| 008/009/010 spec | Conciliación se libera en tx; reportes separan monedas y socios; 009 proyecta «pagos esperados» desde compras pendientes; cheque/rechazo requieren su propio diseño, no otro cobro al depositar. |

Arquetipo: API de recursos y operaciones inmutables + máquina de estados + integración
S3 (vía 006) y renderer local. No servicios financieros externos ni outbox de dinero.

## 3. Resumen ejecutivo

ledger lleva PartyLedger, entradas, compras, cargos, aplicaciones y costos de sus
orígenes. operation de 006 aporta identidad, comando repetible y tombstone; cash
publica sus movimientos en la tx de ledger y aplica sus propios efectos al anular. La
fila `party_roles` existente serializa el libro de un rol y es también la fila que se
espera para reconciliar un COMMIT incierto; el Project lock protege toda
lectura/escritura financiera de ese proyecto: no se agrega mutex global CC ni saldo en
projects. Una acción con varios medios tiene una operación y una confirmación, también
al anular. El saldo a favor de un proveedor se puede aplicar después a compras
pendientes con una acción sin caja. 004/005 conservan coordinación comercial y sus
rutas de anulación; 010/008 se activan con integración real posterior.

## 4. Arquitectura y flujos

### 4.1 Componentes y propiedad

```mermaid
graph TB
    U[Admin u Operador autorizado] --> H[chi sesión CSRF permisos]
    H --> L[ledger Service y store propios]
    H --> O[operation dispatch de anulación 006]
    H --> CA[cash comprobantes por operación 006]
    O --> L
    P[project coordinador 004] --> L
    Q[quote coordinador 005] --> L
    L --> OP[operation identidad comando tombstone]
    L --> C[cash PostInTx y protocolo de anulación 006]
    L --> PA[party referencias y lock de rol]
    L --> S[settings categorías]
    L --> PR[project referencias lock]
    L --> A[audit InTx]
    L --> DB[(PostgreSQL FORCE RLS)]
    OP --> DB
    C --> DB
    CA --> ST[ObjectStorage privado]
    L --> PDF[StatementRenderer local]
    CH[check 010 futuro] -. misma tx y operación .-> L
```

ledger → cash/operation/party/project/settings/platform/authz, nunca stores ajenos.
project declara interfaces consumidoras; app adapta métodos de ledger sin import
project→ledger. quote declara su puerto y usa adaptador app. operation no importa
ningún dueño. project y quote anulan sus fuentes por sus propias rutas; el dispatch de
006 solo despacha dueños ledger (y cash). Los comprobantes de operaciones ledger usan
el slot por operación de 006 (§8). No se crea paquete genérico de
contabilidad ni ORM.

### 4.2 Primer slice — apertura residual y cobro a cuenta

```mermaid
sequenceDiagram
    actor U as Usuario autorizado
    participant L as ledger
    participant PA as party
    participant O as operation
    participant C as cash
    participant D as PostgreSQL
    U->>L: cobro a cuenta con request y medios
    L->>D: BEGIN y lookup comando
    L->>PA: lock party y customer role sin rechazo anticipado
    L->>D: lookup final bajo rol estable
    alt replay idéntico
        L-->>U: recibo original sin nueva caja
    else solicitud nueva
        L->>L: validar rol activo fecha importes y crédito confirmado
        L->>O: CreateInTx OperationDraft único
        L->>D: recibo dominio y entrada cliente negativa
        L->>C: PostInTx misma tx y handle
        C->>D: CashBook NO KEY UPDATE y movimientos
        alt falla una pata audit o comando
            L->>D: ROLLBACK completo
            L-->>U: error sin efecto parcial
        else válido
            L->>D: audit comando y COMMIT único
            alt respuesta de COMMIT incierta
                L->>PA: tx nueva espera lock del mismo rol
                L->>D: lookup del request
                L-->>U: recibo probado o 503 outcome unknown
            else confirmado
                L-->>U: ids sin saldo ni revisión de caja
            end
        end
    end
```

Apertura residual: entrada firmada, ningún CashMovement ni costo. Como máximo una
vigente por rol/moneda de cliente/proveedor bajo rol; queda explícitamente separada
del detalle ongoing. Employee/partner empiezan en cero y no admiten esta apertura: un
intento autorizado sobre tercero/rol propio devuelve 422 validation_failed, con
errors.field=role y errors.code=invalid_value, sin operación, libro ni auditoría nueva.
Primer slice incluye anulación de apertura y cobro, integración real RoleBalances,
lectura del libro y reconciliación de COMMIT incierto. No depende de aprobar 005 o
activar rutas de 004.

### 4.3 Compra/pago/atajo y costo

```mermaid
sequenceDiagram
    actor A as Administrador
    participant L as ledger
    participant P as project
    participant C as cash
    participant D as PostgreSQL
    A->>L: compra de contado con costos y medios
    L->>D: BEGIN categoría de la compra y party rol
    L->>P: LockCostProjectsInTx UUID y revalidar
    L->>D: replay y operación única
    L->>D: Purchase entrada negativa y CostAllocation
    L->>D: SupplierPayment entrada positiva y aplicación a esa compra
    L->>C: PostInTx salida por cada medio con la categoría de la compra
    alt falla aplicación costo o caja
        L->>D: ROLLBACK de todos los libros
        L-->>A: ningún efecto parcial
    else válido
        L->>D: audit comando COMMIT
        L-->>A: una operación con compra y pago
    end
```

Pago ordinario no toma proyectos de compras que cancela: no cambia costo ni finanzas
de esos proyectos. Aplicaciones pertenecen al rol proveedor y son referencia interna
de compra, no imputación de costo. Anular compra sí toma sus proyectos para retirar
costos; no toma ni modifica cuentas de pagos anteriores, que siguen vigentes.

### 4.4 Aplicar saldo a favor a compras (decisión I-1 A)

```mermaid
sequenceDiagram
    actor A as Administrador
    participant L as ledger
    participant PA as party
    participant O as operation
    participant D as PostgreSQL
    A->>L: aplicar saldo a favor con request importe y modo
    L->>D: BEGIN y lookup comando
    L->>PA: lock party y supplier role
    L->>D: lookup final bajo rol
    L->>L: crédito disponible y deudas pendientes bajo rol
    alt excede crédito o pendiente o selección inválida
        L->>D: ROLLBACK
        L-->>A: 422 sin efecto
    else válido
        L->>O: CreateInTx operación sin caja
        L->>D: SupplierCreditApplication y aplicaciones
        L->>D: audit comando COMMIT
        L-->>A: recibo con ids
    end
```

No hay entrada de libro, movimiento de caja ni costo: el saldo del proveedor no cambia,
solo baja por igual el crédito disponible y el pendiente de las deudas elegidas.
Detalle de reglas en DD-5.

### 4.5 Fuentes, ajustes y coordinación de 004/005

```mermaid
sequenceDiagram
    actor A as Administrador
    participant Q as quote 005 futuro
    participant P as project 004
    participant L as ledger 007
    participant D as PostgreSQL
    A->>Q: aprobar con request revisión y plan opcional
    Q->>D: BEGIN referencias rol project y quotes
    Q->>Q: replay completo antes de validar nueva aprobación
    Q->>L: ApproveQuoteInTx con hecho comercial confirmado en tx
    L->>D: única fuente approved_quote y entrada cliente positiva
    Q->>P: ApplyQuoteApprovalInTx siempre
    P->>L: SnapshotInTx sin nuevos locks superiores
    P->>D: plan si presente revisión y audit
    alt falla presupuesto libro cuotas o audit
        Q->>D: ROLLBACK de 005 007 y 004
    else válido
        Q->>D: recibo y COMMIT único
    end
```

ongoing: 004 crea proyecto bajo contador/Project lock; 007 crea una operación con
+monto acordado y −cobrado previo si es positivo, sin caja. Monto estrictamente
positivo y 0≤previo≤monto, conforme P-4 aprobada de 004; misma moneda, fecha≤hoy; la
fuente guarda referencia opcional solo informativa. Ajuste: addition/discount (mismos
valores que el contrato aprobado de 004) con importe positivo en moneda del proyecto;
cambia monto y deuda por igual, sin caja. Monto vigente nunca negativo; creación
inválida 422, anular addition que lo dejaría negativo 409. No se permite ajuste sin
fuente.

El alta en curso crea el Project en la misma tx que puede quedar incierta, así que no
se reconcilia con ese Project sino con el rol customer del pedido, que existe desde
antes (DD-3, INV-20):

```mermaid
sequenceDiagram
    actor A as Administrador
    participant P as project 004
    participant PA as party
    participant L as ledger 007
    participant D as PostgreSQL
    A->>P: alta en curso con request y customer_id
    P->>D: BEGIN lookup del request y tenant_settings
    P->>PA: lock party y rol customer antes de toda escritura
    P->>D: lookup final contador e INSERT del Project
    P->>L: OpenOngoingInTx con mandato project
    L->>D: operación fuente y entradas del cliente
    P->>D: audit comando y COMMIT
    alt respuesta de COMMIT incierta
        P->>PA: tx nueva de hasta 5 s espera el rol customer del mismo pedido
        alt rol obtenido y request presente
            P-->>A: 201 con el resultado original
        else rol obtenido y request ausente
            P-->>A: no se registró y se puede reenviar el mismo request
        else presupuesto de espera agotado
            P-->>A: 503 outcome unknown y conservar el request
        end
    else confirmado
        P-->>A: 201 proyecto y operación inicial
    end
```

Snapshot: amount=base vigente+ajustes firmados; collected=previo ongoing+cobros
vigentes imputados−compensaciones de rechazo; balance=amount−collected.
No hay fila por cuota ni suma de cobros a cuenta; fuente none devuelve ceros
conocidos solo con proveedor instalado y no con error. Collected puede ser firmado
por compensaciones; balance conserva saldo a favor, sin recortar a cero.

### 4.6 Anular completa y confirmar resultado incierto

```mermaid
sequenceDiagram
    actor A as Administrador
    participant O as operation 006
    participant L as ledger dueño completo
    participant PA as party
    participant C as cash
    participant D as PostgreSQL
    A->>O: POST operations id void con request y motivo
    Note over O: dueño project o quote responde 409 y remite a su ruta propia
    O->>L: dispatch owner ledger
    L->>D: BEGIN y lookup de comando
    L->>C: PrepareVoidInTx referencias de caja sin locks
    L->>D: referencias propias inmutables sin locks
    L->>PA: lock party y rol de la operación
    L->>D: lookup final bajo rol
    L->>D: projects UUID de costos o del cobro
    L->>L: guardas fuente aplicaciones rango y vigencia
    L->>C: ValidateVoidInTx toma CashBook y devuelve CashVoidPlan
    L->>O: MarkVoidedInTx inserta tombstone y devuelve VoidToken
    L->>C: ApplyVoidInTx revisiones restauraciones y audit de cash
    alt falla guarda participante o auditoría
        L->>D: ROLLBACK completo incluido el tombstone
        L-->>A: 409 o 503 sin efecto
    else válido
        L->>D: liberación 008 audit comando y COMMIT
        alt respuesta de COMMIT incierta
            L->>PA: tx nueva espera lock del mismo rol
            L->>D: lookup del request
            L-->>A: recibo probado o 503 outcome unknown
        else confirmado
            L-->>A: recibo único
        end
    end
```

```mermaid
stateDiagram-v2
    [*] --> Committed: hechos audit y comando confirmados
    Committed --> Voided: dueño completo y motivo
    Voided --> [*]
```

No estado failed/pending confirmado, ni desanulación ni movimiento inverso automático.
Rechazo 010 es otra operación committed con referencia al origen vigente. Las
restauraciones de cuentas archivadas, las subidas de `activity_revision` y la
auditoría `account.restored` las aplica cash en `ApplyVoidInTx`; ledger nunca escribe
tablas de cash. Las operaciones de ledger sin caja (compra, cargo, apertura, aplicación
de saldo) siguen el mismo protocolo: `PrepareVoidInTx` devuelve referencias vacías y
Validate/Apply se llaman igual, como pide 006; se acepta el costo de tomar CashBook en
cada anulación (Admin, poco frecuente) a cambio de un único camino.

## 5. Invariantes y concurrencia

### 5.1 Invariantes existentes preservadas

| ID | Garantía y evidencia real | Tratamiento |
|---|---|---|
| EXIST-1 | TxRunner tenant ligado/callback no reintentado, db.go | Un runner raíz; InTx sin Commit ni tx anidada. |
| EXIST-2 | party→role, RoleBalances y RoleUsage, roles.go | Todo escritor/anulación de ese rol toma su misma fila antes de project; NonZeroBalances no toma otro lock. |
| EXIST-3 | LockProject y CommercialLinks históricos, update.go/links.go | Todos los escritores de hechos/costos/void de proyecto toman su lock; snapshot lee sin roles/locks superiores. |
| EXIST-4 | Categoría tipo/key y NO KEY UPDATE, categories.go | Categorías conocidas antes de los locks se bloquean antes de terceros; las que se descubren bajo el rol se leen sin lock, nunca con lock tardío. |
| EXIST-5 | authz.Permissions única matriz | Sin permiso nuevo ni if role; DTO separados para clientes/finanzas privadas. |
| EXIST-6 | audit.Record en tx y logging por patrón | Audit por ids/acción/UTC; texto/importes en dominio, nunca en infraestructura. |
| EXIST-7 | UnavailableFinance no es cero | Activación 004 F 7/F 8/F 9 separada; instalado que falla devuelve error. |
| EXIST-8 | Protocolo S3 conservador de 004/006 | Comprobantes en el slot de 006, compensación solo con rollback probado. |
| EXIST-9 | DD-40 de 001/003, rowlocks_test.go | `party_roles` y `projects` solo FOR NO KEY UPDATE, también en lecturas del libro. |

### 5.2 Invariantes nuevas

| ID | Propiedad | Prueba |
|---|---|---|
| INV-1 | Libro único tenant/party_role/currency; ninguna suma mezcla roles/monedas. | B101/B601 |
| INV-2 | Saldo/prefijos derivados de entradas cuyo operation_id no tiene tombstone; hechos sin UPDATE/DELETE. | B101/B201/B601 |
| INV-3 | Una operación y db.Tx para todos los medios/entradas/costos/aplicaciones/audit/comando. | B101/B201/B301 |
| INV-4 | Mismo request/actor/semántica devuelve mismo recibo, diferente 409; no retry ciego tras COMMIT. | Todas fases |
| INV-5 | Cada settlement original conserva importe de caja y CC; suma CC=total, misma moneda implica igualdad. | B101/B201/B301 |
| INV-6 | Costos en moneda del origen, positivos/suma≤origen; pagar no crea costo. | B201/B301/B403 |
| INV-7 | Pendiente solo cuenta aplicaciones con origen, destino y operación creadora vigentes; ninguna anulación reasigna aplicaciones. | B201/B203 |
| INV-8 | Una fuente base vigente, amount≥0, balance=amount−collected; a cuenta no cambia proyecto. | B401/B403 |
| INV-9 | Snapshot de proyecto bajo Project, rol bajo party/role; escritores respetan ambos. | B103/B203/B401/B603 |
| INV-10 | Cobros vigentes bloquean void aprobación aunque neto cero; cobros y ajustes anulados no bloquean; guard de ajustes independiente. | B401/B403 + integración real 005 |
| INV-11 | Ongoing/anulación/ajustes no mueven caja; vínculos históricos aun anulados fijan identidad. | B401/B403 |
| INV-12 | Operador solo cobros y libro/PDF cliente; cero caja/costos/márgenes/otros roles/comprobantes privados. | B103/B501/B601 |
| INV-13 | Dueño completo obligatorio para void y participantes 008/010; nunca caja sola. | B203/B401/B601 |
| INV-14 | Cada saldo/prefijo/pendiente/total de costo por moneda es representable ±MAX_SAFE, incluidos retroactivo/void. | B101/B203/B401/B601 |
| INV-15 | RoleBalances no permite retiro con saldo en ninguna moneda, incluso archivado; quitar/reactivar conserva libro. | B103/B401 |
| INV-16 | PDF usa snapshot autorizado materializado antes de render; comprobantes en el slot de 006 conservan su protocolo. | B501/B503 |
| INV-17 | PartyOpening solo customer/supplier, residual no cero y una vigente por libro. Employee/partner parten de cero, sin apertura ni migración de adelantos/aportes previos por esa vía; sus operaciones reales P-5 A conservan excedentes/signos. | B101/B301/B601 |
| INV-18 | En cada libro de proveedor y moneda: crédito disponible − deuda pendiente = saldo; por origen Σ aplicaciones vigentes ≤ crédito, por destino ≤ deuda. Aplicar saldo a favor no cambia saldo ni caja. | B201/B203/B601 |
| INV-19 | Todo comando o anulación propia de ledger toma la fila `party_roles` de su rol antes de cualquier escritura y la retiene hasta el fin de la tx; la reconciliación de un COMMIT incierto toma esa misma fila antes de buscar el request. ledger nunca bloquea `cash_books` ni `operations`. | B101/B203/B601 |
| INV-20 | La fila que espera una reconciliación existe confirmada desde antes de la tx original y esa tx la toma antes de su primera escritura. Nunca es una fila que el propio comando crea: el alta en curso espera el rol customer del pedido, no el Project nuevo ni el contador; ajuste, aprobación y sus anulaciones esperan el Project, que ya existía. | B401 + integración real 004 F 7 |

### DD-1 — Locks sin nuevo mutex CC (ADR-045)

Orden total de ADR-043, solo con filas que el rol de empresa puede bloquear:
settings/categorías UUID → parties UUID → `party_roles` por party/role → contador si
alta (coordinador 004) → projects UUID → CashBook (lo toma cash dentro de PostInTx o
ValidateVoidInTx) → hechos/audit/comando. Solo niveles necesarios, siempre FOR NO KEY
UPDATE (DD-40). No hay nivel «operaciones/subrecursos» para ledger: las tablas de hechos
de 007 (entradas, compras, pagos, aplicaciones, fuentes, ajustes, costos) solo tienen
SELECT/INSERT y nunca reciben una cláusula de lock; tampoco `operations`,
`operation_voids` ni `operation_commands`. Tampoco hay locks de cuentas de dinero: 006
los retiró porque CashBook ya serializa toda mutación de caja.

El «lock de operación» de 007 es la fila `party_roles` del rol de la operación: cada
operación propia tiene exactamente un rol (cobro customer; compra, pago, contado y
aplicación de saldo supplier; cargo, pago y directo employee; aporte y retiro
partner; apertura customer o supplier). Esa fila serializa altas, anulaciones y
reconciliaciones del libro. Las operaciones con dueño project o quote las serializa su
coordinador: ajustes, aprobación y anulaciones toman el Project ya existente; el alta en
curso todavía no tiene Project que bloquear, así que su fila común es el rol customer
del pedido, que 004 toma antes del contador y de insertar el Project.

El rol es estable aunque se retire, no se borran filas. Lectura de libro toma
party/role FOR NO KEY UPDATE y conserva el lock durante todas las queries;
RoleBalances ya los recibe tomados y no pide Project/CashBook. Dos lectores del mismo
rol se esperan entre sí: FOR SHARE daría la misma foto sin serializarlos, pero DD-40
de 001/003 (verificada por `rowlocks_test.go`) prohíbe otro modo sobre `party_roles`.
Si la medición de NFR-001 muestra contención por lectores, el cambio va como delta a
003, no por excepción local. Una operación sin proyecto no bloquea proyectos.
Snapshot project ya tiene Project lock, no toma rol/caja para leer hechos y vigencia.
No hay write skew: TODO escritor/void que modifica ese snapshot toma Project antes de
escribir; TODO escritor del saldo de rol toma rol. No se calcula un snapshot fuerte
combinado caja+CC en una respuesta de consulta independiente.

Preparar referencias del void sin locks: origen/pago/medios/proyectos/roles, luego
tomarlos todos en orden y revalidar. Las referencias financieras no cambian; si la
revalidación revela identidad distinta, 409, sin adquirir un lock superior tarde.
Queries de categorías/autores/vigencia son sin locks y por lotes≤1.000; etiquetas
pueden reflejar renombre concurrente, dinero no. ledger/store consulta solo sus
tablas; operation.ValidityInTx y AuditFactsInTx satisfacen vigencia/recomputación,
no JOIN contra tabla ajena ni Get por entrada.

### DD-2 — Dinero, rango y fechas

MAX_SAFE=9.007.199.254.740.991. Entradas firmadas no cero; medios/importes de
devengo y monto base de fuente positivos. Monto resultante puede ser cero por
bonificación; cobrado previo cero no crea una entrada cero.
Suma/multiplicación con enteros comprobados/math/big estándar, sin float/numeric
monetario ni tasa persistida. Antes de confirmar validar cada prefijo cronológico
del rol/moneda afectado y snapshot proyecto/costo agregado afectado; cash valida
sus propios prefijos/totales con su protocolo. 422 nuevo comando fuera de rango,
409 anulación, corrupción previa 500+alerta. Total por moneda de varios roles no
se expone aquí: 009 deberá diseñar su rango/consistencia, no sumar solo páginas.

effective_on date local, created_at UTC microsegundos; Clock una vez bajo lock.
Operaciones comunes hasta mañana local, apertura≤hoy; cash revalida su apertura
mínima por cada medio, sin backdatear antes de ella. La aplicación de saldo a favor no
recibe fecha: usa hoy local del servidor, porque no mueve saldo ni caja. Orden
historia fecha/registro/id, anulados aportan cero; filtros no recortan acumulado;
as_of usa vigencia de hoy. Paginación offset≤1.000.000/limit 1…100 (default 20), cada
respuesta consistente, sin promesa de snapshot entre páginas ni bitemporalidad.

P-1 B restringe la apertura general a customer/supplier sin cambiar consulta/signos
de los cuatro roles ni la apertura en curso de proyectos de 004. La elegibilidad
se valida en el servicio bajo rol antes de crear hechos; no basta ocultar el botón.
Empleado puede generar adelanto con pago real y socio aportar/retirar desde cero
según P-5 A. No se inventan cargos, caja ni aportes para trasladar saldo anterior.
Totales de socio contienen aportado/retirado/neto por moneda; se elimina el campo
opening, porque no hay apertura previa que separar. En los hechos propios actuales,
net_contributed=contributed−withdrawn=−balance; consulta a fecha aplica igual corte.

### DD-3 — Comandos y resultado incierto (incluye N-2 de la revisión 2 de 006)

007 HTTP usa operation_commands de 006: request UUID/actor/kind/target/huella
tipada versionada/recibo mínimo. Huella incluye presencia/null, target, todos los
medios ordenados, importes, selección/mode/category y confirm_credit; no tasa ni
body retenido. Lookup antes de estado y otra vez bajo la fila que serializa el comando:
party/role para los propios y el alta en curso, Project para ajustes, aprobación y sus
anulaciones. Refs bloquean/devuelven estado; validar actividad tras
replay. Si un proveedor existente rechaza antes, reconciliar en nueva tx antes de
entregar rechazo para no perder replay concurrente confirmado. Índice único cubre
requests simultáneos incluso entre kinds/targets distintos: conflicto DB revierte
intento completo y recupera comando, no reejecuta callback.

**Reconciliación de COMMIT incierto.** Si el runner devuelve error después de
escrituras candidatas, ledger abre una tx nueva con contexto independiente≤5 s y toma
**la misma fila `party_roles`** del intento (vía `Roles.LockRolesInTx` de party, nunca
SQL propio sobre tablas de party), con el mismo request. Esto resuelve N-2 de la
revisión 2 de 006 sin cambiar 006: un cobro, un pago o la anulación de un cobro mueven
caja, pero ledger no puede bloquear `cash_books` (ADR-001) y 006 no ofrece un puerto
para esperarlo. No hace falta: el intento original tomó la fila del rol antes de
cualquier escritura (también antes de que cash tomara CashBook) y la retuvo hasta su
COMMIT o ROLLBACK, así que obtener esa fila prueba que la tx original terminó entera,
caja incluida. Después:

- presencia del comando con actor/huella prueba commit y se devuelve su recibo;
- ausencia después de adquirir la fila prueba rollback; se informa que no se registró
  y el usuario puede reenviar el mismo request;
- si no se consigue la fila o la DB en el presupuesto: 503 outcome unknown,
  conservar request/payload. Nunca se lee `operation_commands` sin esperar: esa lectura
  puede ver «ausente» con el COMMIT original en vuelo y un reintento con otro request
  duplicaría el cobro.

Si un intento falló antes de tomar la fila del rol, no escribió nada y la ausencia es
correcta.

**Qué fila espera cada comando de coordinador.** La regla general (INV-20) es: una fila
confirmada antes de que empiece la tx original y tomada por ella antes de su primera
escritura. Una fila creada por el propio comando no sirve. Mientras el COMMIT está en
vuelo no es visible para otra tx, así que un SELECT con lock no la espera: devuelve cero
filas. Después de un ROLLBACK tampoco existe y su ausencia no distingue los dos casos.

| Comando y coordinador | Fila que espera la reconciliación | Por qué sirve |
|---|---|---|
| Alta en curso, 004 | `party_roles` customer del `customer_id` del pedido | Existe antes y no se borra; 004/DD-4 la toma antes del contador y del INSERT del Project. |
| Anular alta en curso, crear o anular ajuste, 004 | Project de la ruta | Ya existía; se toma antes de escribir. |
| Aprobar presupuesto y anular aprobación, 005 | Project del presupuesto | Ya existía; se toma después de las referencias y antes de escribir. |

La hace el coordinador con su request raíz y el mismo presupuesto de 5 s. Para el alta en
curso, además:

- el rol se toma con el `customer_id` del cuerpo original, no leyendo el Project, que
  puede no existir;
- se usa el puerto de party que devuelve disponibilidad sin rechazar (delta a 003): si el
  cliente se archivó después del COMMIT, `RequireActiveCustomerInTx` fallaría y taparía un
  alta ya confirmada;
- no se vuelve a tomar tenant_settings ni el contador: el rol alcanza;
- presencia, ausencia y 503 se interpretan igual que arriba. El 503 queda solo para el
  presupuesto agotado o la DB caída, nunca porque el Project no se encuentre.

Filas descartadas para ese caso: el Project nuevo (no visible); `project_counters`, porque
`EnsureProjectCounter` puede crearlo en la misma tx con el primer proyecto de la empresa y
se repetiría el problema; `tenant_settings`, que existe antes pero haría esperar a toda la
empresa por un solo cliente.

Revisados los demás comandos de 007, ninguno espera una fila que él mismo crea: los
propios usan `party_roles`, que nace con el tercero y no con la operación; PartyLedger,
que sí se crea con el primer movimiento, nunca es mutex; los comprobantes usan el CashBook
de 006, que pertenece a la empresa. La regla obliga también a 005 (crear presupuesto) y
010 (crear cheque) cuando diseñen sus altas.

Si 010 agrega operaciones con dos roles (endoso), la reconciliación toma todos los roles
del intento en el mismo orden. No se crea estado financiero failed ni se manda pago
inverso para compensar incertidumbre. Recibo no lleva saldo/costo/revisión de caja;
warnings de caja solo Admin.

004 ongoing/ajuste usa solicitud de libro, devuelve al coordinador resultado/ids;
el coordinador completa su revisión/audit y recibo compartido en la misma tx.
OpenOngoingInTx/AddAdjustmentInTx no confirman comando antes del coordinador.
Para 005, quote_commands sigue autoridad del request completo (incluye plan y
referencia); ledger registra correlación única origin_module+origin_command_id
y huella financiera, no otro recibo HTTP que pudiera confirmar aprobación sin
cuotas. Reenvío outer se resuelve antes de volver a llamar al libro. Compatibilidad
exacta del adaptador se revisa al volver a aprobar 005.

### DD-4 — Medios, cobro y excedente

Un receipt apunta a 0/1 proyecto; total en moneda libro/proyecto. 1…20 partes con
account_id distinto, cash_amount y settlement_amount opcional: si cash_currency
=ledger_currency se deduce igual y se rechaza equivalente redundante distinto;
si difieren se exige importe positivo de moneda libro. Suma settlement=total.
Se persisten ambos importes efectivos por parte, incluso cuando coinciden, sin
guardar tasa. PostInTx crea una fila caja por parte, categoría customer_receipts,
party/project autorizados; el costo queda vacío. Cobro con proyecto exige cliente
correcto, fuente vigente y proyecto no archivado; cerrado permitido. Sin proyecto
el libro customer de moneda elegida, nunca otro rol del mismo tercero.

Advertir excedente contra max(balance objetivo, 0) bajo lock, exige confirm_credit.
A cuenta compara saldo general de ese rol/moneda; proyecto compara su saldo. La
confirmación explícita permite conservar crédito, no cambia destino. Una corrida
Operador no recibe negative_balance de cash (sería oráculo de fondos), ni revisions
de cuenta, categorías de egresos u otros roles. El selector de cuentas es el de 006.

### DD-5 — Aplicaciones, saldo a favor y categorías (ADR-046, decisión I-1 A)

**Deudas y créditos de un libro de proveedor.** Deuda aplicable: cada compra vigente y
la apertura residual vigente con saldo negativo (acreedora). Crédito aplicable: cada
pago vigente y la apertura residual vigente con saldo positivo (deudora, un anticipo
migrado). Pendiente de una deuda = importe − Σ aplicaciones vigentes que la tienen como
destino, nunca negativo; crédito disponible de un origen = importe − Σ aplicaciones
vigentes que lo consumen. Una aplicación es vigente si su origen, su destino y la
operación que la creó no tienen tombstone. Moneda y proveedor siempre iguales; no se
convierte entre monedas. Con estas definiciones, en cada libro de proveedor
crédito disponible − pendiente = saldo (INV-18).

**Pago automático.** Primero la apertura acreedora pendiente, después las compras por
fecha de compra/created_at/id, nunca por vencimiento; solo deudas con fecha no
posterior a la del pago. La apertura va primero como regla fija (decisión I-1 A). No
limita a 100 ni trunca: puede tocar todas las deudas elegibles; se evalúa presupuesto
de tiempo/rango. Lo que sobra del pago queda a favor, sin fila ficticia.

**Selección explícita del pago.** Hasta 100 destinos distintos (compra o apertura
acreedora), importes positivos en moneda libro, suma≤pago y cada uno≤pendiente. Sin
restricción de fecha: el usuario elige conscientemente. Vacío = todo a cuenta.

**Aplicar saldo a favor (acción nueva).** Comando `SupplierCreditApplication`, owner
ledger, sin caja, sin entradas de libro y sin costo. Recibe proveedor, importe a aplicar
(moneda del libro) y modo: automático (mismo orden que el pago, sin restricción de
fecha) o explícito (hasta 100 destinos cuya suma es exactamente el importe). El crédito
se consume siempre en orden automático: primero la apertura deudora, después los pagos
por fecha/created_at/id con crédito disponible; el usuario elige deudas, no orígenes,
y cada fila conserva qué pago canceló qué compra. Guardas: importe≤crédito disponible
total y ≤ pendiente total (automático), cada destino≤su pendiente, destinos de ese
proveedor/moneda y vigentes; todo bajo el lock del rol proveedor. Exceso o selección
inválida: 422 íntegro, igual que la selección explícita del pago. Idempotente por
request. Se anula íntegra por el dispatch de 006 (owner ledger): sus aplicaciones
dejan de contar, las deudas vuelven a pendiente y el crédito vuelve a estar
disponible; nada se reaplica solo.

**Sugerencia de aplicación.** La consulta previa usa las mismas reglas y guardas que el
comando, con un importe opcional que se completa según el modo:

| Modo | Sin `amount` | Con `amount` |
|---|---|---|
| Automático | El menor entre crédito disponible y pendiente total; 0 sin filas si no hay nada que aplicar. | Ese importe; si supera el crédito o el pendiente, 422. |
| Explícito | La suma de los destinos elegidos. | Tiene que ser igual a esa suma; si no, 422. |

En explícito, una lista vacía, un destino inválido o por encima de su pendiente y una suma
mayor que el crédito disponible dan el mismo 422 que el comando. Así una sugerencia con
`amount` mayor que cero se confirma sin cambiarla: el cliente envía el `amount` devuelto
y la misma `application` que consultó, y el comando la acepta mientras el libro no haya
cambiado. Los items paginados son informativos, no hace falta reenviarlos. Con `amount` 0
no hay nada que confirmar.

**Anulaciones y reasignación.** Anular una compra deja sus aplicaciones inactivas: el
crédito vuelve a sus orígenes y queda a favor. Anular un pago deja inactivas todas las
aplicaciones que lo usan como origen, incluidas las creadas por una aplicación de
saldo: las deudas se reabren y no se busca otro crédito. Ninguna anulación crea,
mueve ni reasigna aplicaciones (P-4 A, FR-014). Al cargar una compra nueva no se
consumen anticipos solos: hace falta la acción explícita.

**Categoría del pago (M-5).** Si el usuario envía category_id, se bloquea en el nivel
de categorías antes del rol, porque se conoce antes de tomar locks; debe ser expense
activa no reservada o supplier_payments. Si la omite, la sugerencia se resuelve bajo el
rol después de calcular el plan y **sin lock de categoría**: si el plan cubre una sola
deuda y es una compra cuya categoría está activa (lectura por CategoriesInTx), se usa
esa; en cualquier otro caso supplier_payments por SystemCategoryInTx. Las categorías de
sistema no se archivan (`ErrSystemCategory`), así que el respaldo siempre existe. Que
alguien archive la categoría de la compra un instante después equivale a archivarla
después del pago: el archivo no altera movimientos históricos (ADR-028). Desaparecen
el preflight, el 409 por candidata nueva y el caso S8. Categoría no altera costo ya
devengado. Pago puede exceder deuda, sin requisito de confirm_credit de clientes, con
aviso a Admin. No hay aplicaciones a cargos de empleado en MVP.

**Compra de contado (M-7).** La salida de caja usa la categoría de la compra, que ya se
bloqueó al validar PurchaseDraft. FR-007 lo pide (cancela una sola compra) y así 009
no muestra «Materiales» pagados de contado como «Pagos a proveedores». El pago del
atajo aplica solo a la compra recién creada por su total, con dos entradas opuestas
y salida(s) caja; no FIFO a compras viejas. Pago directo empleado también dos entradas
y un costo de cargo; su salida usa employee_payments. Los subhechos de atajo no se
anulan solos.

### DD-6 — Costos y proveedores de 004

0…100 proyectos, modo uniforme amount/percentage, puntos 1…10000, suma puntos≤10000,
mitad arriba por fila y suma centavos≤origen; cero/exceso 422. Moneda del origen,
proyectos cerrados válidos/archivados no; guardar modo/puntos/centavos inmutables.
100 centavos×50%+50%=100; 101×50%+50%=102 rechaza; 51+50 exactos válidos.
SnapshotCostInTx bajo Project trae totales completos por moneda y página de items
de Purchase/EmployeeCharge; no JOIN a cash ni duplicar su gasto directo. App/004
F 9 compone fuentes cash y ledger sin doble conteo y falla íntegro si cualquiera
falla. Sus costos no se activan por instalar Balance actual de FinanceSnapshot.
HasCommittedProjectLinks incluye fuentes/ajustes/cobros/costos históricos aun
anulados; project agrega versiones de cuotas propias, quote sus envíos históricos.

### DD-7 — Fuentes, autoridad y dueños completos

| Tipo | Autoridad financiera | Coordinador/operation.owner | Ruta de anulación | Guarda para anular |
|---|---|---|---|---|
| Apertura residual/cobro/compra/pago/aplicación de saldo/cargo/socio/atajos | ledger | ledger | `POST /operations/{id}/void` de 006 | Referencias/medios/rango/participantes; atajo entero. |
| ongoing | ledger | project | `POST /projects/{id}/opening/void` de 004 | Fuente exacta y **ningún otro efecto vigente del proyecto**, sin importar su fecha efectiva ni de registro: aprobación, cobros, ajustes, compensaciones y costos 006/007. Corregirlos por sus dueños antes. Cuotas vigentes se retiran por project en esa tx como delta propuesto. Archivo terminal, restauración rechaza opening_voided. |
| Ajuste proyecto | ledger | project | `POST /projects/{id}/adjustments/{aid}/void` de 004 | Monto posterior≥0, fuente vigente o corrección válida; project revisión/audit en tx. |
| Aprobación quote | ledger | quote | `POST /quotes/{quoteId}/void-approval` de 005 | Fuente exacta vigente; ningún cobro imputado vigente (EXISTS sobre cobros no anulados, no collected=0), ningún ajuste vigente; costos se conservan; project retira plan/revisión en tx. |
| Rechazo/transición cheque futura | ledger y cash por sus efectos | check 010 | La que defina 010 | Guardas/transiciones/historia de 010; no tombstone del cobro original. |

**Una sola puerta por dueño (M-3).** Las operaciones con dueño project o quote se
anulan solo por la ruta de su coordinador, que exige sus propios permisos
(projects.manage + movements.void; quote agrega quotes.approve). Delta incorporado en 006:
el catálogo de dueños marca project y quote como «anulación por ruta propia» y
`POST /operations/{id}/void` responde 409 invalid_state para ellos, después de
movements.void y de comprobar pertenencia, sin tocar guardas ni datos. Así project y
quote no implementan `VoidOwner` de 006 y hay un solo camino de código y de tests por
guarda. «Posterior» en la guarda de ongoing se define como existencia, no como fecha
(M-2): un cobro cargado el 12/12 con fecha 5/12 sobre un alta del 10/12 bloquea igual.

El catálogo de 006 publica project y quote, que se habilitan
al entregar esas capacidades, para que owner signifique
coordinador completo y no solo tabla donde vive una entrada. No editar ADR-042 ni
registrar coordinador falso. 007 crea la única cabecera para el hecho financiero con
owner según esta tabla, usando mandato tipado de coordinador en la misma tx. Un
OperationDraft nuevo no se reconstruye desde UUID ni se reutiliza en otra tx. No se
agrega caja a ongoing/adjustment/approval. Métodos Void…InTx no se publican como bypass
HTTP. Owner ledger sin adaptador instalado con datos existentes impide arranque; caída
503.

Anular compra con pagos conserva aplicaciones físicas; su vigencia derivada requiere
origen, destino y operación creadora vigentes. Al anular pago, compras vuelven a
pendiente; costo de compra no cambia. Una compra de contado anulada quita ambos
devengo/pago/costo/caja. void nuevo sobre ya voided devuelve no-op preservando primer
motivo/autor, sin otra auditoría; request idéntico recupera primer recibo y request
distinto con otro cuerpo no reescribe razón.

### DD-8 — Cheques 010, conciliación 008 y reportes 009

Contrato HTTP actual solo medio money_account. Cualquier cheque se rechaza 422/400
por esquema completo antes de escribir, nunca se descarta una parte y confirma resto.
010 extenderá unión discriminada/DTO y puertos con versión aprobada, locks de ambos
roles/customer/supplier antes de proyectos/cheques/caja; publica todos los medios con
mismo handle. Cada parte retiene settlement original para que rechazo reponga
exactamente deuda sin convertir con tasa actual; rechazo reduce collected pero cobro
original sigue vigente para guarda aprobación. 010 define qué aplicaciones se liberan
al rechazar pago/cheque, con referencia a la parte y sin mover costos. No implementar
eso por convención antes de diseñar 010. Guard VoidDependencies de cheque bloquea
original con depósito/endoso/débito/rechazo posterior hasta resolver operaciones
dependientes, conforme su spec. NoLedgers/NeverInstalled no oculta datos.

008 concilia bajo el orden de 006 (por debajo de CashBook); anular llama
ReleaseCashMatchesInTx con movimientos implicados y tombstone_id antes del commit,
conservando historial y línea pendiente. ledger no consulta statement.store. Si falta
adaptador tras instalación, falla cerrado. 009 consume por puertos vigencia, deudas
pendientes de proveedores (compras y apertura acreedora, ya netas de todas las
aplicaciones vigentes, incluidas las de aplicación de saldo) y crédito disponible sin
aplicar, y snapshot de rol/proyecto; debe diseñar consistencia entre múltiples roles y
caja y sus límites. No se entrega reporte/exportación de 009 aquí.

## 6. Contratos internos

Son firmas de diseño, **no métodos existentes**, salvo db.Tx, authz.Principal,
party.RoleBalances, project.Finance/CommercialLinks y ObjectStorage. Tipos de
proveedor no exponen sqlc; context primero y errores %w/errors.Is/As. Los DTO se
detallan en modelo/OpenAPI; no se escriben cuerpos de función.

```go
// ledger declara sus dependencias; cada módulo proveedor satisface su parte.
type Roles interface {
    // Toma parties y party_roles FOR NO KEY UPDATE en orden, sin rechazar archivados; también la
    // usa la reconciliación, incluida la del alta en curso que coordina 004.
    LockRolesInTx(context.Context, db.Tx, uuid.UUID, []RoleKey) ([]RoleReference, error)
    RoleReferencesInTx(context.Context, db.Tx, uuid.UUID, []RoleKey) ([]RoleReference, error)
}
type Projects interface {
    LockCommercialProjectInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ProjectReference, error)
    LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]ProjectReference, error)
}
// Firmas publicadas por el diseño corregido de 006 (§7), sin cambios.
type CashPosting interface {
    PostInTx(context.Context, db.Tx, authz.Principal, Posting) (PostingReceipt, error)
    PrepareVoidInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (CashVoidReferences, error)
    ValidateVoidInTx(context.Context, db.Tx, authz.Principal, CashVoidReferences) (CashVoidPlan, error)
    ApplyVoidInTx(context.Context, db.Tx, authz.Principal, CashVoidPlan, VoidToken) (CashVoidResult, error)
}
type ProjectLedger interface { // consumidor project, satisfecho por adaptador ledger
    Available() bool
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (FinanceSnapshot, error)
    OpenOngoingInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, OpeningInput) (uuid.UUID, error)
    AddAdjustmentInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, AdjustmentInput) (Adjustment, error)
    VoidOpeningInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, VoidInput) error
    VoidAdjustmentInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, uuid.UUID, VoidInput) (Adjustment, error)
    OpeningStateInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (OpeningState, error)
    OpeningVoidGuardInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (OpeningVoidGuard, error)
    ReceiptsInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, PageFilter) (ReceiptPage, error)
    AdjustmentsInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, PageFilter) (AdjustmentPage, error)
}
type ApprovalLedger interface { // adaptar consumidor provisional de 005
    Available() bool
    ApproveQuoteInTx(context.Context, db.Tx, authz.Principal, ApprovalFact) (ApprovalOperation, error)
    ApprovalGuardInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ApprovalGuard, error)
    VoidQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, VoidApprovalFact) error
    HasCommittedProjectLinksInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
type OriginalCosts interface {
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, CostPageFilter) (CostSnapshot, error)
}
// Consumidor 009 futuro; ledger lo satisface bajo el lock del rol proveedor.
type SupplierPayables interface {
    PayablesInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, Currency) (SupplierPayablesSnapshot, error)
}
type StatementRenderer interface {
    RenderStatement(context.Context, StatementSnapshot) (PDFDocument, error)
    RenderReceipt(context.Context, ReceiptSnapshot) (PDFDocument, error)
}
```

Cash Posting/OperationDraft/Prepare/Validate/Apply/Operations/Categories/Authors son
los tipos publicados por diseño 006 §7, adaptados en app sin importar ledger desde
cash. No segunda interfaz incompatible de PostInTx. Roles devuelve party_id/role/id/
archived/removed/reference_pay solo para employee autorizado; el proveedor lockea
todas las parties y luego todos los roles en orden, sin rechazar antes de replay.
RoleBalances.NonZeroBalances retorna []party.Balance no cero con la misma tx y sin
lock propio; ausencia de PartyLedger significa cero, fallo significa error.

FinanceSnapshot destino amplía la forma operativa de 004 con Source{none|ongoing|
approved_quote, OperationID, QuoteID?,DocumentID?,ReferenceAmount?}, Amount Money,
Collected/Balance SignedMoney y OpeningVoided bool en puerto de estado separado.
OpeningState = never_opened|active|voided; es consulta histórica sin efectos, bajo
Project lock, resuelve hueco Restore de 004 tasks F 5 sin inferirlo de balance cero.
OpeningVoidGuard = SourceOperationID y HasOtherActiveEffects (aprobación, cobros,
ajustes, compensaciones, costos 007) por existencia, sin filtrar por fecha; 004 combina
los costos de 006 con su puerto. ApprovalGuard = SourceOperationID, SourceKind,
HasActiveReceipts, HasActiveAdjustments; ambos booleanos excluyen operaciones anuladas
y se aplican a todo el proyecto, no a una suma neta ni a una página. ApprovalFact
contiene origin_command_id/quote/document/project/customer/total/fecha/reference y
mandato owner quote. Unicidad de fuente vigente bajo Project; source rows son
append-only. VoidApprovalFact incluye operación exacta y motivo, autor del Principal,
sin caja. HasCommittedProjectLinks, en cambio, **no** filtra anulados: un cobro
anulado sigue fijando cliente y moneda.

ReceiptPage (para `GET /projects/{id}/receipts` de 004) devuelve por cobro sus medios
en orden de posición, cada uno con el importe recibido en su moneda, y `applied` en
moneda del proyecto; nunca un único importe recibido para un cobro mixto (delta I-3 a
004, §10). Cada cobro de ReceiptPage lleva como id el de customer_receipts (el `receiptId` de 007) y su operation_id. SupplierPayablesSnapshot trae, por proveedor y moneda, las deudas pendientes
(compras con vencimiento y apertura acreedora sin vencimiento) y el crédito disponible,
calculados con todas las aplicaciones vigentes. El resumen privado del proveedor expone el pendiente de su apertura acreedora (`opening_payables`, contrato 0.2.0) con la misma función de pendiente por destino; con as_of cuentan la apertura y las aplicaciones cuya operación creadora tiene effective_on ≤ as_of, con vigencia actual.

Todos los métodos Snapshot/Guard/Links/RoleBalances/Payables leen hechos/vigencia sin
locks superiores porque el llamador tiene Project o rol adecuado. Open/Add/Approve/void
InTx reciben mandato del coordinador, misma tx y locks superiores ya tomados; no
incrementan project.revision. ApplyQuoteApprovalInTx de 004 siempre ocurre después
de fuente escrita en esa tx; plan omitido conserva anterior. Firmas de tipos root
request/recibo y RetireQuoteApprovalInTx deben incorporarse mediante delta aprobado
de sus dueños, no implementarse improvisadamente en un adaptador.

## 7. HTTP, permisos y errores

OpenAPI manda sobre rutas/payload/límites; no duplicar `/operations/{id}/void` ni
`/operations/{id}/attachments` de 006, ni las rutas project de 004: Documents rechaza
duplicados. x-integration-contracts referencia esas rutas. Cada fase registra las rutas
que entrega; las de fases posteriores no se registran en el router y figuran en
`pendingOperations` (`internal/app/route_contract_test.go`) hasta su fase.

> **Cambio del 2027-01-02, decidido por el usuario**: reemplaza la regla anterior (todas las
> rutas registradas desde el primer slice, con 409 en las de fases posteriores). Nada las
> consume todavía y 005 ya sigue este criterio,
> salvo aprobar y anular la aprobación, que se registraron con 409 (T-005-B105).

| Capacidad | Permiso de matriz actual | Operador |
|---|---|---|
| Cobro nuevo | customer_receipts.create | Sí, solo customer |
| Libro/historial/PDF cliente y recibo simple | balances.view | Sí, sin otras finanzas |
| Libros supplier/employee/partner, compras/aplicaciones | party_finances.manage | No |
| Operación propia no cobro (incluida aplicación de saldo); apertura residual solo customer/supplier | party_finances.manage + financial_operations.manage | No |
| Detalle privado de operación | party_finances.manage | No |
| Comprobante de operación ledger (ruta 006, delta) | party_finances.manage, validado por el dueño | No |
| Anulación completa ruta 006, owner ledger | movements.void y guardas del dueño | No |
| Adaptador finanzas/costos proyecto | projects.manage+balances.view / project_costs.view | Solo finanzas cliente, no costos |

Selector role inválido 404; role válido no customer para Operador 403 antes de buscar
tercero o decodificar. DTO ledger cliente no incluye otros roles/reference_pay/categoría
de egreso/costos, aunque ese Party tenga varios roles. GET operación privada 403 aun
si es un cobro propio; GET customer-receipt da proyección segura específica. Cada fila
de historial trae `source_id`, el id del documento de origen según su kind (I-2): con
la fila de un cobro el Operador pide `GET /customer-receipts/{source_id}` y su PDF. Se
eligió la referencia en la fila, y no un listado de cobros por cliente, porque el
usuario ya está en el historial, la referencia sirve para todos los kinds (también el
id de la apertura acreedora para la selección explícita) y no agrega otra ruta
paginada ni otra superficie de permisos: solo expone ids de documentos del mismo libro
que el caller ya puede ver.

| Causa | HTTP/código común de 001 | Recuperación |
|---|---|---|
| Sesión/permiso/CSRF | 401 unauthenticated / 403 forbidden | Sin lookup/body protegido. |
| Ruta malformada, tenant/hijo ajeno | 404 not_found | No revela pertenencia ni ids ajenos. |
| JSON desconocido/trailing/tipo/fracción | 400 malformed_request | Corregir formato, ningún efecto. |
| Valores/moneda/cero/fecha/costo/aplicación/exceso de crédito o pendiente | 422 validation_failed | FieldErrors por path sin valor. |
| Apertura general para employee/partner de la empresa | 422 validation_failed | errors.field=role, errors.code=invalid_value; solo customer/supplier. Sin operación/entrada/caja/costo/comando/auditoría ni creación de libro. |
| Revisión, crédito sin confirmar, fuente/archivo, request conflict o guarda void | 409 invalid_state | Nada cambia; releer/resolver y enviar comando consciente. |
| Límite cuerpo/MIME | 413 payload_too_large / 415 unsupported_media_type | Sin publicación. |
| DB/almacén fallan, COMMIT no comprobable | 503 service_unavailable | Recuperable, conservar request; no afirmar rollback. |
| Corrupción previa/grant/RLS/bug | 500 internal | Alerta segura, no respuesta parcial ni recorte. |

El rechazo de apertura se evalúa tras permiso/pertenencia y antes de toda escritura;
Operador conserva 403 y recurso/rol ajeno o inexistente 404. Role conocido employee/
partner de la empresa no se transforma en rol desconocido ni capacidad pendiente: es
un rechazo definitivo de validación. No requiere nuevo ErrorCode en 001 ni amplía
los deltas propuestos de 003/001.

Errores centinela propios ErrNotFound/InvalidState/RequestConflict/OutcomeUnknown/
CapabilityUnavailable/Integrity y FieldErrors, traducidos al borde. Rechazo de un
comando inválido no crea estado terminal. Único terminal financiero es void válido.
Todos los endpoints declaran 503, incluidas lecturas con sesión/proveedor instalado.

## 8. Evidencia, PDF y resiliencia

**Comprobantes (M-4).** 007 no tiene tabla, protocolo S3, barrido, métricas ni rutas
propias de comprobantes. Usa el slot por operación de 006
(`/operations/{operationId}/attachments…`, tabla de comprobantes de cash, publicación,
retiro y reconciliación bajo CashBook, limpieza del Dispatcher), según
006 DD-9: el slot acepta operaciones de dueño cash o ledger; el permiso lo decide el dueño
(cash: money_accounts.manage; ledger: party_finances.manage), validado en el servicio
antes de leer el slot; project y quote no admiten comprobantes por esa ruta (conservan
la evidencia de su módulo). Se conservan todas las garantías de P-7 A: solo Admin, un
slot vigente por operación, archivo después del dinero con request propio, anulada
conserva evidencia, compensación S3 solo con rollback probado. La reconciliación de una
publicación espera CashBook, que es lo que hace 006; no depende del rol del tercero
porque un comprobante no toca hechos del libro. Gate: la fase 5 de 007 no empieza hasta
que 006 apruebe e implemente el delta; si 006 lo rechaza, este punto vuelve a diseño,
sin un plan B silencioso.

**PDF.** Transacción de lectura con rol/Project lock materializa StatementSnapshot o
ReceiptSnapshot completo autorizado; termina tx antes de render. Estado de cuenta
lleva apertura del período, entradas del rango y saldo al cierre, todos misma moneda,
anulados identificados y contribución cero, fecha/emisor/tercero/rol. Recibo lleva
estado vigente/anulado, fecha, tercero/proyecto, total cancelado y medios originales
con id/nombre/moneda mínimos, sin saldo de cuenta/costo. No enlaces públicos ni S3
para PDF generado; descarga application/pdf attachment, nombre servidor genérico,
no-store/nosniff. Límites P-9 (M-8): la foto se rechaza con 422 si supera 10.000
filas antes de renderizar (acota memoria); el documento se rechaza con 422 si el
layout supera 100 páginas o 15 MiB. Se aplica el primero que se alcanza; con el formato
real las páginas llegan antes que las filas. Nunca se trunca. Renderer recibe texto
plano y formatos monetarios exactos de enteros, nunca convierte dinero a float;
biblioteca puede usar float para geometría de página, fuera del dominio. Sin descargas
de fuentes/URLs en runtime, Unicode/fuentes embebidas con licencia.

DB/InTx usa contexto/timeouts de infraestructura existente; no retries separados
en servicios locales, HTTP interno ni circuit breaker a PostgreSQL. Renderer respeta
contexto del request; reconciliación 5 s independiente de cancelación. No proveedor
remoto financiero.

## 9. Paquetes, seguridad y operación

```text
internal/ledger/
  ledger.go             valores, errores, puertos
  receipts.go           cobros, medios y reenvíos
  purchases.go          devengo proveedor, pendientes y aplicaciones
  credit_applications.go aplicación de saldo a favor de proveedores
  employees.go          cargo, pago y atajo
  partners.go           aporte/retiro
  project_finance.go    fuentes, ajustes, snapshot y guardas
  costs.go              costos originales y vínculos históricos
  void.go               dueño ledger, guardas y planificación
  reconcile.go          reconciliación de COMMIT incierto bajo el rol
  statements.go         consultas y snapshot PDF
  consistency.go        recomputación independiente y tarea
  pdf/                  adaptador renderer local
  http.go               DTO/permisos/error y contrato
  store/                sqlc solo tablas ledger
internal/app/           composición de adaptadores y dueños
```

No código se crea en este turno. Nombres por funcionalidad, trazabilidad T-007
solo comentarios; interfaces pequeñas del consumidor evitan ciclos y explican
qué módulo puede escribir cada hecho. Grants por columna/RLS y JSON estricto,
tenant siempre Principal, TLS/bucket privado/backups existentes. Aplican BOLA/IDOR,
autorización de función y exposición de datos/cachés/logs, asignación masiva y
consumo de recursos; no recitar categorías sin relación. Textos/motivos/importe/
comprobante/datos de terceros son sensibles; nunca logs/trazas/audit.Data.
Auditoría guarda ids/actor/acción/UTC/campos, hechos de dominio permiten reconstruir
qué dinero cambió. Firma/URL/importe en errores de proveedor no se propagan tal cual.

Eventos ledger_command_committed/conflict/replayed, ledger_commit_uncertain,
ledger_commit_reconciled, ledger_invariant_failed, ledger_consistency_incomplete.
expvar por kind/outcome/tramo cerrado, nunca tenant/tercero/importes en etiquetas;
latencias rol/project/caja/tx/render y contadores replay/unknown/guardas/espera de
reconciliación. Trazas sin parámetros monetarios o texto. No I/O de render bajo locks.

Consistency: PeriodicTask del Dispatcher inicio/cada 24 h, inventario CompanyDirectory
existente y rol de cada tenant. Procesa cada rol/proyecto bajo su mutex, compara
cálculo canónico con entradas/aplicaciones/fuentes + OperationAuditFacts crudos
por otro camino; no mismo booleano/cálculo para certificarse. En libros de proveedor
verifica además crédito disponible − pendiente = saldo (INV-18). No necesita snapshot
global de toda empresa: cada agregado se valida bajo lock y registra cobertura.
20.000 entradas≤60 s/tenant y 300 s global son targets; cursor justo, parcial gauge−1,
last_complete no avanza. No UPDATE/DELETE/reparación de dinero. Falta tenant/rol/
lote es incompleto, nunca cero anomalías. Alerta cualquier anomalía o última
cobertura completa>26 h; corte/despliegue puede requerir intervención autorizada.

| Señal | Primer diagnóstico/acción |
|---|---|
| Commit unknown | Ver si la reconciliación esperó la fila que corresponde (rol para comandos propios y alta en curso, Project para ajustes y aprobación): latencia de espera, timeout; devolver recibo probado; conservar request si no hay prueba. No nuevo pago, alta ni contra-movimiento. |
| Saldo/pendiente/costo no coincide | Cotejar hechos, aplicaciones y tombstones con acceso autorizado, último escritor 006/007/010; no editar saldos ni borrar aplicaciones. |
| Void 409 | Ver fuente/cobros/ajustes y dependencias del dueño; si el dueño es project/quote, usar su ruta; resolver en su módulo, nunca anular solo CashMovement. |
| Espera/deadlock | Revisar categorías→party/role→project→CashBook; ninguna query N+1 ni I/O bajo lock. |
| Missing comprobante | Runbook de 006 (slot compartido); no volver a registrar dinero. |
| Consistency parcial | Revisar inventario/roles/grants/presupuesto; no certificar empresa omitida. |
| Operador recibe caja/costos | Incidente de autorización: cerrar exposición, corregir DTO y volver a probar contrato/canarios. |

Despliegue requiere schema esperado/grants de roles existentes y futuros, RLS FORCE,
coordinadores completos instalados, guardas reales (nunca NoLedgers con datos) y
canarios proxy/CDN/APM/app incluyendo 405/500. No cachear datos financieros en
service worker. Condiciones propuestas a verificar, no hechos acreditados aquí.

## 10. Deltas y puertas de activación

El delta de 006 ya está incorporado y aprobado en su diseño (2026-12-19). Los demás siguen
propuestos: los aprueba cada spec cuando se retome.

| Dueño | Delta; no edición de su diseño aquí |
|---|---|
| 006 | (a) Catálogo de kinds ledger, incluido `supplier_credit_application` sin caja, y owners project/quote marcados «anulación por ruta propia»: `POST /operations/{id}/void` responde 409 invalid_state para ellos tras movements.void y pertenencia (M-3). (b) Clasificaciones de caja customer_receipt/supplier_payment/employee_payment/partner_contribution/partner_withdrawal/cash_purchase/direct_employee_payment; PostInTx usa misma cabecera; la salida de una compra de contado lleva la categoría de la compra. (c) Slot de comprobantes por operación sin importar dueño cash/ledger, con permiso decidido por el dueño (money_accounts.manage o party_finances.manage); project/quote excluidos (M-4). (d) Aclaración opcional, no requerida, de DD-3 y del requisito 6 de research para N-2: un dueño externo cuyo comando mueve caja reconcilia esperando la fila superior que su intento retuvo y que existía antes de él (ledger: `party_roles`); nunca una fila creada por ese comando; no se pide `AwaitCashBookInTx`. Recibo 007 jamás expone account_revisions/negative_balance a Operador. Sin cambio de ADR-042–044 ni mutex nuevo. |
| 003 | Reemplazar NoLedgers por proveedor real; RoleUsage se conserva. Su plan DD-16 anticipó nuevo ErrorCode role_has_balance y respuesta con saldos: 007 propone 409 invalid_state existente, mensaje seguro sin balances privados, como delta técnico pendiente de aprobación 003/001 antes de implementarlo. Referencia lock devuelve disponibilidad, no rechazo anticipado para replay; la usan ledger y también project para reconciliar el alta en curso. Anulación puede dejar saldo en rol retirado; se permite correctiva y se exige reactivar explícito para nuevo movimiento. |
| 004 F 7 | Ampliar FinanceSnapshot, OpeningStateInTx en Restore, coordinar request raíz/comando del libro y owner project, Open/Add/void reales. Instalar CommercialLinks compuesto incluso sin quotes. Fuentes none/ongoing; no approved_quote ficticio. **COMMIT incierto del alta en curso (INV-20)**: `POST /projects/ongoing` conserva el orden de 004/DD-4 (rol customer antes del contador y del INSERT del Project) y, si el COMMIT queda incierto, reconcilia en tx nueva de hasta 5 s tomando el rol customer del `customer_id` del pedido, con el puerto de 003 que no rechaza archivados, y después busca el request; presencia devuelve el resultado original, ausencia permite reenviar y solo el presupuesto agotado da 503. Ajustes y anulaciones de 004 reconcilian con el Project existente. **I-3**: `Receipt.received` (un único Money) pasa a ser una lista `received` de 1…20 Money, uno por medio en orden de posición, sin cuenta de caja; `applied` sigue en moneda del proyecto. Sin ese cambio la ruta no puede representar un cobro mixto sin sumar monedas. `Receipt.id` de cada fila active/voided es el id de CustomerReceipt de 007 (mismo `receiptId` de `GET /customer-receipts/{receiptId}`); las filas compensating son de 010. **M-2**: la guarda de `opening/void` y el escenario 5 de la Historia 2 dicen «posteriores»; se propone redactarlo como «ningún otro efecto vigente del proyecto, sin importar su fecha». `Adjustment.kind` ya usa addition/discount y 007 lo adopta (M-6): sin delta. |
| 004 F 8 | ApplyQuoteApprovalInTx lee fuente de esta tx; plan omitido conserva; no cuota/aplicación duplicada. Delta RetireQuoteApprovalInTx para anular aprobación/retirar plan y revisión necesita aprobación propia. Cierre de plan al void ongoing también es delta coordinador explícito; no leer su store desde 007. |
| 004 F 9 | Combinar costos 006/007 bajo Project lock, totales íntegros, referencia de margen transitoria; error de fuente 503, nunca parcial. |
| 005 PR 151 | Revisar ApprovalFact/Guard/Operation contra este proveedor, owner quote y request completo; fuente única, void EXISTS(cobros vigentes) y ajustes vigentes, referencia y cuotas mismo tx. La anulación de aprobación queda solo en su ruta propia (M-3). Aprobar y anular reconcilian con el Project existente; crear un presupuesto debe esperar una fila anterior a él (INV-20). Delta permisos de 005 no se concede aquí. Corregir «reimputar» por «anular y recargar» al volver a 005. Volver a aprobar todo 005 después de 006/007. |
| 009 | «Pagos esperados» consume `SupplierPayables`: pendiente de cada compra (en su vencimiento o mes actual) y de la apertura acreedora (sin vencimiento, mes actual), ya netos de todas las aplicaciones vigentes, incluidas las de aplicación de saldo. El crédito disponible sin aplicar se informa aparte; 007 no lo descuenta solo de los pagos esperados, porque no sabe a qué compra irá. 009 decide la presentación. |
| 008/010 | Interfaces y restricciones de §DD-8, cada módulo con su diseño/aprobación/gate; no implementar de anticipado ni certificar integración con doubles. |

Orden sin ciclo: diseñar/aprobar 006/007 → implementar 006/007 → 004 F 7 → 004 F 8
→ aprobación 005 (F 9 costos según dependencias). Fases 007 prueban proveedor InTx
con BD real sin requerir rutas financieras de 004 ni 005; eso no acredita su futura
integración. Aprobar/anular 005 exige pruebas reales 005+007+004+006 al activarse;
010 exige test mixto/compensación real después. No cerrar con adapters unavailable.

## 11. Performance, riesgos y mantenimiento

NFR/spec son targets, no benchmarks actuales. Dataset 1.000 terceros/100 proyectos/
20.000 entradas/3 años, 20 warmups+200 muestras secuenciales/p95 posición 190, 5
escritores con barreras, entorno CPU/Go/PG publicado. Medir cobro 20 medios, FIFO con
muchas compras, aplicación de saldo automática, 100 costos, void retroactivo, libro 20
filas/filtros, lectores concurrentes del mismo rol y PDF 1.000 filas. Índices
tenant/rol/moneda/fecha y batch de referencias; optimizar consultas antes de saldo
cacheado o cambio de aislamiento. SC-001 planillas/SC-002 móvil requieren usuario.

| Riesgo | Mitigación/trade-off |
|---|---|
| Aplicación automática sobre muchas deudas | Cálculo bajo rol sin truncar, presupuesto medido; la consulta previa es sugerencia, no reserva. |
| Duplicar apertura residual/ongoing | Confirmación explícita de exclusión, separación visible; sistema no certifica planilla externa. |
| Guardas del neto confunden cheque rechazado | EXISTS de recibos vigentes y compensaciones separadas, tests con anulados y con rechazo. |
| Deltas M-3/M-4 de 006 que no se implementen como se diseñaron | Incorporados y aprobados en 006; las fases de 007 que los usan esperan su implementación. |
| Fuente escrita sin cuota/comando outer | Puertos misma tx y tests de fallo por escritura; integración 005 gate propio. |
| Serializar todo un rol (lectores incluidos) | Simple, medir 5 escritores y lectores; FOR SHARE requiere delta a 003. |
| Reconciliación que espera un rol muy ocupado | Presupuesto 5 s y 503 con el mismo request; nunca lectura sin espera. |
| Reconciliar con una fila creada por el mismo comando | INV-20 y tabla de filas en DD-3; prueba con barrera antes del COMMIT y ROLLBACK (P11a). |
| Evidencia posterior/PDF confundidos con dinero | Recibo monetario estable, archivo request separado y error independiente; PDF sin nuevos efectos. |

| Cuando cambie | Actualizar en mismo cambio |
|---|---|
| Endpoint/payload/permisos/errores | OpenAPI 007, plan §7, tareas/contrato/rutas y tipos derivados en frontend. |
| Vigencia/comandos/owner/locks/reconciliación | ADR-045/046 y 042/043 mediante nuevo ADR si Accepted, modelo y consumidores 004/005/006/008/010. |
| FIFO/aplicaciones/sugerencia/saldo a favor/costo/fuente/guardas | spec P/BR/escenarios, research/modelo/tasks, OpenAPI, ADR-046 y adaptadores de 004/005/009. |
| Dinero/moneda/rango | ADR-029 y esquemas Money, prefijos/targets/consistency; nunca float. |
| PDF/evidencia | ADR-047, contratos/seguridad/runbook y verificación visual; comprobantes con el dueño 006. |
| Disponibilidad/orden de entrega | x-delivery-phase, tasks estados, capacidades y reportes; sin declarar implementado lo diseñado. |

Decisiones canónicas registradas en spec: P-1 B, P-2…P-9 A e I-1 A. Diseño y
ADR-045…047 aprobados el 2026-12-19; los deltas §10 a otras specs siguen propuestos, salvo el de 006.
Checks y archivos de cada ronda en research y en los reportes
claude-007-diseno-correcciones-1.md y claude-007-diseno-correcciones-2.md; sin ui.md ni
código/config/tests.
