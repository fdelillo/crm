# Plan técnico (backend): Cuentas corrientes

**Fecha**: 2026-12-18 · **Estado**: Proposed; P-1 B y P-2…P-9 A registradas.
Diseño completo pendiente de revisión y aprobación del conjunto.
**Spec**: [spec.md](spec.md) · **Contrato canónico**: [OpenAPI](contracts/openapi.yaml).

## 1. Constitution Check

| Principio | Estado y evidencia del diseño |
|---|---|
| I. Simplicidad | ✅ Libro de deudas, caja y costo separados; una acción monetaria confirma en un paso. Sin plan contable, bus, saldo cacheado ni microservicio. |
| II. Configuración | ✅ Categorías por clave y nombres/monedas existentes; ningún rubro codificado. ReferencePay no liquida nómina. |
| III. Aislamiento | ✅ tenant en tabla/query/FK, FORCE RLS, rol de empresa, HTTP/SQL/objetos cruzados en TDD. |
| IV. Dinero | ✅ Centavos int64 y moneda; ambos importes originales; sin tasa/float; hechos inmutables/tombstone común, saldo derivado y misma db.Tx. |
| V. SDD | ✅ Decisiones de producto P-1 B/P-2…P-9 A registradas; el diseño y ADR siguen propuestos. Aprobar el conjunto es gate obligatorio antes de implementar, sin excepción constitucional. |
| VI. Tests primero | ✅ Fases Red/Green/Refactor, SQL/locks/caja reales, contrato y recomputación independiente. |
| VII. Mobile-first | ✅ Medios mixtos en un comando, JSON acotado y paginación; SC-002 requiere frontend y usuario. Sin offline. |
| Stack/convenciones | ✅ Go/REST/PG/React-TypeScript/OpenAPI/S3, monolito, docs ES e identificadores EN, instantes UTC y día local. |

No se modifica la Constitución ni un ADR Accepted. ADR-045…047 son propuestas que
complementan ADR-031/035 y la base de 006 ADR-042/043; no los reemplazan.

## 2. Contexto real y evidencia

Brownfield, rama documental docs/007-party-accounts-design sobre b2e8577
(docs/006-money-accounts-design, PR #152). Referencia de profundidad PR #119,
git show 985a92c --stat: spec/plan/modelo/research/contrato/tasks/ADR de 004.
go.mod declara github.com/fdelillo/crm, Go 1.27/toolchain 1.27.5, chi 5.3.2,
pgx 5.11.0, goose 3.28.0, minio-go 7.3.0 y libopenapi; sqlc en tools.mod,
testing nativo/table-driven y PostgreSQL 18 de fixtures/README. No se cambia stack.
PDF propone gopdf tras puerto propio, misma candidata de ADR-040 de 005, sin
aprobar aquel ADR ni instalarla; procedencia y límites en research R-8/ADR-047.

| Fuente abierta | Hecho observado y consecuencia |
|---|---|
| internal/platform/db/db.go | Tx liga tenant, no expone Commit y callback corre una vez después de comenzar; aislamiento por defecto. Misma tx no basta para snapshot de múltiples consultas. |
| internal/party/roles.go y archive.go | RoleBalances.NonZeroBalances se invoca tras party/role lock; RoleUsage separado; archivo permitido con saldo. NoLedgers aún instalado no implementa libro. |
| internal/party/references.go | RequireActiveCustomerInTx toma party→role pero rechaza archivo antes de replay; se necesita nueva referencia que devuelve disponibilidad bajo lock sin rechazar anticipadamente. |
| internal/project/project.go/links.go/update.go/http_financial.go | FinanceSnapshot actual solo Balance; UnavailableFinance/Costs explícitos; CommercialLinks y guarda histórica reales; rutas monetarias son handlers de capacidad, no implementación financiera. |
| internal/project/usage.go | RoleUsage consulta proyectos no archivados sin locks propios. No se reemplaza con saldo ni se consulta store ajeno. |
| internal/settings/categories.go/references.go | Cinco claves actuales, tipo fijo, archivo lógico, NO KEY UPDATE. Referencias de categoría financieras son propuestas de 006, no APIs ya existentes. |
| internal/authz/authz.go | 16 permisos; Operador customer_receipts.create/balances.view y contacto proveedor, sin party_finances/manage caja/costos/anulación. Contacto proveedor no autoriza su libro. |
| platform/audit/audit.go, project/attachment_upload.go | Audit.Record en tx; patrón de reconciliación independiente 5 s y conservación ante COMMIT incierto. No registrar valores de negocio en audit.Data. |
| testsupport/contract/contract.go, Makefile | Documents carga 001–004 y rechaza ruta duplicada entre contratos; make check=lint+unitarias/integración -race. YAML nuevo exige lint específico. |
| 006 completo y reporte «Base y requisitos para diseñar 007» | OperationDraft ligado a tx/actor/tenant, PostInTx, Prepare/ValidateVoid, vigencia por lotes, caja derivada y orden ADR-043. No hay código de operation/cash aún. |
| 004 plan/tasks F 7–F 9, ADR-035 | 007 autoridad; fuente ongoing para romper ciclo, cuotas propiedad project, costo al origen y activación por capacidad. |
| origin/docs/005-quotes-design | ApprovalLedger es consumidor provisional. Anulación exige existencia de cobros/ajustes vigentes; RetireQuoteApprovalInTx es delta de 004 aún no aprobado. |
| 008/009/010 spec | Conciliación se libera en tx; reportes separan monedas y socios; cheque/rechazo requieren su propio diseño, no otro cobro al depositar. |

Arquetipo: API de recursos y operaciones inmutables + máquina de estados + integración
S3 y renderer local. No servicios financieros externos ni outbox de dinero.

## 3. Resumen ejecutivo

ledger lleva PartyLedger, entradas, compras, cargos, aplicaciones y costos de sus
orígenes. operation de 006 aporta identidad, comando repetible y tombstone; cash
publica sus movimientos en la tx de ledger. La fila party_roles existente serializa
el libro de un rol, mientras Project lock protege toda lectura/escritura financiera
de ese proyecto: no se agrega mutex global CC ni saldo en projects. Una acción con
varios medios tiene una operación y una confirmación, también al anular. 004/005
conservan coordinación comercial; 010/008 se activan con integración real posterior.

## 4. Arquitectura y flujos

### 4.1 Componentes y propiedad

```mermaid
graph TB
    U[Admin u Operador autorizado] --> H[chi sesión CSRF permisos]
    H --> L[ledger Service y store propios]
    H --> O[operation dispatch de anulación]
    O --> L
    O --> P[project coordinador 004]
    O --> Q[quote coordinador 005]
    P --> L
    Q --> L
    L --> OP[operation identidad comando tombstone]
    L --> C[cash PostInTx 006]
    L --> PA[party referencias y rol mutex]
    L --> S[settings categorías]
    L --> PR[project referencias lock]
    L --> A[audit InTx]
    L --> DB[(PostgreSQL FORCE RLS)]
    OP --> DB
    C --> DB
    L --> ST[ObjectStorage privado]
    L --> PDF[StatementRenderer local]
    CH[check 010 futuro] -. misma tx y operación .-> L
```

ledger → cash/operation/party/project/settings/platform/authz, nunca stores ajenos.
project declara interfaces consumidoras; app adapta métodos de ledger sin import
project→ledger. quote declara su puerto y usa adaptador app. operation no importa
ningún dueño. No se crea paquete genérico de contabilidad ni ORM.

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
        C->>D: CashBook y cuentas UUID y entradas
        alt falla una pata audit o comando
            L->>D: ROLLBACK completo
            L-->>U: error sin efecto parcial
        else válido
            L->>D: audit comando y COMMIT único
            L-->>U: ids sin saldo ni revisión de caja
        end
    end
```

Apertura residual: entrada firmada, ningún CashMovement ni costo. Como máximo una
vigente por rol/moneda de cliente/proveedor bajo rol; queda explícitamente separada
del detalle ongoing. Employee/partner empiezan en cero y no admiten esta apertura: un
intento autorizado sobre tercero/rol propio devuelve 422 validation_failed, con
errors.field=role y errors.code=invalid_value, sin operación, libro ni auditoría nueva.
Primer slice incluye anulación de apertura y cobro, integración real RoleBalances
y lectura del libro. No depende de aprobar 005 o activar rutas de 004.

### 4.3 Compra/pago/atajo y costo

```mermaid
sequenceDiagram
    actor A as Administrador
    participant L as ledger
    participant P as project
    participant C as cash
    participant D as PostgreSQL
    A->>L: compra de contado con costos y medios
    L->>D: BEGIN categorías party rol y projects UUID
    L->>P: LockCostProjectsInTx y revalidar
    L->>D: replay y operación única
    L->>D: Purchase entrada negativa y CostAllocation
    L->>D: SupplierPayment entrada positiva y aplicación a esa compra
    L->>C: PostInTx salida por cada medio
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

### 4.4 Fuentes, ajustes y coordinación de 004/005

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
positivo y 0≤previo≤monto, conforme P-4 aprobada de 004;
misma moneda, fecha≤hoy; la fuente guarda referencia opcional solo informativa.
Ajuste: additional/discount con importe positivo en moneda del proyecto; cambia
monto y deuda por igual, sin caja. Monto vigente nunca negativo; creación inválida
422, anular adicional que lo dejaría negativo 409. No se permite ajuste sin fuente.

Snapshot: amount=base vigente+ajustes firmados; collected=previo ongoing+cobros
vigentes imputados−compensaciones de rechazo; balance=amount−collected.
No hay fila por cuota ni suma de cobros a cuenta; fuente none devuelve ceros
conocidos solo con proveedor instalado y no con error. Collected puede ser firmado
por compensaciones; balance conserva saldo a favor, sin recortar a cero.

### 4.5 Anular completa y confirmar resultado incierto

```mermaid
sequenceDiagram
    actor A as Administrador
    participant O as operation
    participant R as dueño completo
    participant L as ledger
    participant C as cash
    participant D as PostgreSQL
    A->>O: POST operations/id/void con request y motivo
    O->>R: dispatch por owner
    R->>D: preparar referencias inmutables sin locks
    R->>D: BEGIN referencias rol projects operaciones en orden
    R->>L: guardas fuente aplicaciones rango y vigencia
    R->>C: ValidateVoidInTx bajo CashBook y cuentas
    alt dependencia o participante falla
        R->>D: ROLLBACK sin tombstone
        R-->>A: 409 o 503
    else válido
        R->>D: liberar conciliación tombstone audit comando
        R->>D: COMMIT
        alt respuesta de commit incierta
            R->>D: nueva tx mismo mutex raíz y lookup request
            R-->>A: resultado probado o 503 desconocido
        else confirmado
            R-->>A: único recibo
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
Rechazo 010 es otra operación committed con referencia al origen vigente.

## 5. Invariantes y concurrencia

### 5.1 Invariantes existentes preservadas

| ID | Garantía y evidencia real | Tratamiento |
|---|---|---|
| EXIST-1 | TxRunner tenant ligado/callback no reintentado, db.go | Un runner raíz; InTx sin Commit ni tx anidada. |
| EXIST-2 | party→role, RoleBalances y RoleUsage, roles.go | Todo escritor/anulación de ese rol toma su misma fila antes de project; NonZeroBalances no toma otro lock. |
| EXIST-3 | LockProject y CommercialLinks históricos, update.go/links.go | Todos los escritores de hechos/costos/void de proyecto toman su lock; snapshot lee sin roles/locks superiores. |
| EXIST-4 | Categoría tipo/key y NO KEY UPDATE, categories.go | Categorías/keys resueltas y bloqueadas antes de terceros; lecturas históricas por lote sin locks tardíos. |
| EXIST-5 | authz.Permissions única matriz | Sin permiso nuevo ni if role; DTO separados para clientes/finanzas privadas. |
| EXIST-6 | audit.Record en tx y logging por patrón | Audit por ids/acción/UTC; texto/importes en dominio, nunca en infraestructura. |
| EXIST-7 | UnavailableFinance no es cero | Activación 004 F 7/F 8/F 9 separada; instalado que falla devuelve error. |
| EXIST-8 | Protocolo S3 conservador de 004 | Adjuntos privados propios, compensación solo con rollback probado. |

### 5.2 Invariantes nuevas

| ID | Propiedad | Prueba |
|---|---|---|
| INV-1 | Libro único tenant/party_role/currency; ninguna suma mezcla roles/monedas. | B101/B601 |
| INV-2 | Saldo/prefijos derivados de entradas cuyo operation_id no tiene tombstone; hechos sin UPDATE/DELETE. | B101/B201/B601 |
| INV-3 | Una operación y db.Tx para todos los medios/entradas/costos/aplicaciones/audit/comando. | B101/B201/B301 |
| INV-4 | Mismo request/actor/semántica devuelve mismo recibo, diferente 409; no retry ciego tras COMMIT. | Todas fases |
| INV-5 | Cada settlement original conserva importe de caja y CC; suma CC=total, misma moneda implica igualdad. | B101/B201/B301 |
| INV-6 | Costos en moneda del origen, positivos/suma≤origen; pagar no crea costo. | B201/B301/B403 |
| INV-7 | Pendiente solo aplicaciones con ambos extremos vigentes; no reasignación silenciosa por void. | B201/B203 |
| INV-8 | Una fuente base vigente, amount≥0, balance=amount−collected; a cuenta no cambia proyecto. | B401/B403 |
| INV-9 | Snapshot de proyecto bajo Project, rol bajo party/role; escritores respetan ambos. | B103/B203/B401/B603 |
| INV-10 | Cobros vigentes bloquean void aprobación aunque neto cero; guard de ajustes independiente. | B401/B403 + integración real 005 |
| INV-11 | Ongoing/anulación/ajustes no mueven caja; vínculos históricos aun anulados fijan identidad. | B401/B403 |
| INV-12 | Operador solo cobros y libro/PDF cliente; cero caja/costos/márgenes/otros roles/adjuntos privados. | B103/B501/B601 |
| INV-13 | Dueño completo obligatorio para void y participantes 008/010; nunca caja sola. | B203/B401/B601 |
| INV-14 | Cada saldo/prefijo/pendiente/total de costo por moneda es representable ±MAX_SAFE, incluidos retroactivo/void. | B101/B203/B401/B601 |
| INV-15 | RoleBalances no permite retiro con saldo en ninguna moneda, incluso archivado; quitar/reactivar conserva libro. | B103/B401 |
| INV-16 | Referencia activa de archivo publicada; unknown conserva blob; PDF usa snapshot autorizado materializado antes de render. | B501/B503 |
| INV-17 | PartyOpening solo customer/supplier, residual no cero y una vigente por libro. Employee/partner parten de cero, sin apertura ni migración de adelantos/aportes previos por esa vía; sus operaciones reales P-5 A conservan excedentes/signos. | B101/B301/B601 |

### DD-1 — Locks sin nuevo mutex CC (ADR-045)

Orden total ADR-043: settings/categorías UUID → parties UUID → roles por party/role
→ contador si alta → projects UUID → operaciones/subrecursos UUID → CashBook →
money_accounts UUID → hechos/audit/comando. Solo niveles necesarios, NO KEY UPDATE.
El rol es estable aunque se retire, no se borran filas. Lectura de libro toma
party/role y conserva locks durante todas las queries; RoleBalances ya los recibe
tomados y no pide Project/CashBook. Una operación sin proyecto no bloquea proyectos.
Snapshot project ya tiene Project lock, no toma rol/caja/operación para leer hechos
y vigencia. No hay write skew: TODO escritor/void que modifica ese snapshot toma
Project antes de escribir; TODO escritor del saldo de rol toma rol. No se calcula
un snapshot fuerte combinado caja+CC en una respuesta de consulta independiente.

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
mínima por cada medio, sin backdatear antes de ella. Orden historia fecha/registro/id,
anulados aportan cero; filtros no recortan acumulado; as_of usa vigencia de hoy.
Paginación offset≤1.000.000/limit 1…100(default 20), cada respuesta consistente,
sin promesa de snapshot entre páginas ni bitemporalidad.

P-1 B restringe la apertura general a customer/supplier sin cambiar consulta/signos
de los cuatro roles ni la apertura en curso de proyectos de 004. La elegibilidad
se valida en el servicio bajo rol antes de crear hechos; no basta ocultar el botón.
Empleado puede generar adelanto con pago real y socio aportar/retirar desde cero
según P-5 A. No se inventan cargos, caja ni aportes para trasladar saldo anterior.
Totales de socio contienen aportado/retirado/neto por moneda; se elimina el campo
opening, porque no hay apertura previa que separar. En los hechos propios actuales,
net_contributed=contributed−withdrawn=−balance; consulta a fecha aplica igual corte.

### DD-3 — Comandos y resultado incierto

007 HTTP usa operation_commands de 006: request UUID/actor/kind/target/huella
tipada versionada/recibo mínimo. Huella incluye presencia/null, target, todos los
medios ordenados, importes, selección/mode/category y confirm_credit; no tasa ni
body retenido. lookup antes de estado y otra vez bajo party/role (o mutex raíz
project para comandos de coordinador). Refs bloquean/devuelven estado; validar
actividad tras replay. Si un proveedor existente rechaza antes, reconciliar en
nueva tx antes de entregar rechazo para no perder replay concurrente confirmado.
Índice único cubre requests simultáneos incluso entre kinds/targets distintos:
conflicto DB revierte intento completo y recupera comando, no reejecuta callback.

Error después de escrituras candidatas: tx nueva con contexto independiente≤5 s,
mismo mutex estable y request. Presencia con actor/huella prueba commit; ausencia
tras adquirir mutex prueba rollback; no poder probar→503 outcome unknown. No se
crea estado financiero failed ni se manda pago inverso para compensar incertidumbre.
Recibo no lleva saldo/costo/revisión de caja; warnings de caja solo Admin.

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

### DD-5 — FIFO, aplicaciones y categorías (ADR-046)

Compra pendiente = total−sum(aplicaciones con pago y compra vigentes), nunca negativo.
FIFO por fecha compra/created_at/id con fecha≤pago y misma moneda/proveedor. No se
convierte otra compra/moneda ni se aplica a saldo inicial residual sin documento.
Selección explícita hasta 100 compras distintas, importes positivos en moneda libro,
suma≤pago y cada una≤pendiente. Automático no limita a 100 ni trunca: puede tocar
todas las compras elegibles del dataset; se evalúa presupuesto de tiempo/rango.
Restante del pago queda a favor, sin fila/aplicación ficticia. Al cargar compra
futura no se consumen anticipos solos; una nueva función de reaplicación requiere
diseño/aprobación. Pago puede exceder deuda, sin requisito de confirm_credit de
clientes, con aviso a Admin. No hay aplicaciones a cargos de empleado en MVP.

Sugerencia de categoría se resuelve bajo locks con plan nuevo de aplicación. Como
no se pueden descubrir categorías superiores después del rol, preflight reúne las
categorías de compras candidatas y clave sistema; toma categorías UUID primero,
después rol y revalida conjunto. Si aparecieron candidatas nuevas con categoría
no bloqueada: 409 para releer, nunca lock tardío ni retry automático. Manual
bloquea categoría elegida y las referencias necesarias conocidas. Una compra
con categoría archivada usa supplier_payments; varias/ninguna también. category_id
omitida autoriza esa selección actual; presente exige expense activa no reservada
o supplier_payments. Categoría no altera costo ya devengado.

Atajo compra contado aplica solo a la compra recién creada por su total, con dos
entradas opuestas y salida(s) caja; no FIFO a compras viejas. Pago directo empleado
también dos entradas y un costo de cargo. Los subhechos de atajo no se anulan solos.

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

| Tipo | Autoridad financiera | Coordinador/operation.owner | Guarda para anular |
|---|---|---|---|
| Apertura residual/cobro/compra/pago/cargo/socio/atajos | ledger | ledger | Referencias/medios/rango/participantes; atajo entero. |
| ongoing | ledger | project | Fuente exacta y sin aprobación, cobros, ajustes, compensaciones ni costos posteriores vigentes (incluye fuentes 006/007); corregirlos por sus dueños antes. Cuotas vigentes se retiran por project en esa tx como delta propuesto. Archivo terminal, restauración rechaza opening_voided. |
| Ajuste proyecto | ledger | project | Monto posterior≥0, fuente vigente o corrección válida; project revisión/audit en tx. |
| Aprobación quote | ledger | quote | Fuente exacta vigente; ningún cobro imputado vigente (EXISTS, no collected=0), ningún ajuste vigente; costos se conservan; project retira plan/revisión en tx. |
| Rechazo/transición cheque futura | ledger y cash por sus efectos | check 010 | Guardas/transiciones/historia de 010; no tombstone del cobro original. |

La base 006 hoy propone owners cash/ledger/check. Delta propuesto explícito: ampliar
catálogo/dispatch con project y quote al entregar esas capacidades, para que owner
signifique coordinador completo y no solo tabla donde vive una entrada. No editar
ADR-042 ni registrar coordinador falso. 007 crea la única cabecera para el hecho
financiero con owner según esta tabla, usando mandato tipado de coordinador en la
misma tx. Un OperationDraft nuevo no se reconstruye desde UUID ni se reutiliza en
otra tx. No se agrega caja a ongoing/adjustment/approval. Métodos Void…InTx no se
publican como bypass HTTP: el dispatcher requiere dueño completo. Sin coordinador
nunca instalado 409; datos de dueño instalado sin adaptador impiden arranque; caída 503.

Anular compra con pagos conserva aplicaciones físicas; su vigencia derivada requiere
ambos extremos. Al anular pago, compras vuelven a pendiente; costo de compra no cambia.
Una compra de contado anulada quita ambos devengo/pago/costo/caja. void nuevo sobre
ya voided devuelve no-op preservando primer motivo/autor, sin otra auditoría; request
idéntico recupera primer recibo y request distinto con otro cuerpo no reescribe razón.

### DD-8 — Cheques 010, conciliación 008 y reportes 009

Contrato HTTP actual solo medio money_account. Cualquier cheque se rechaza 422/400
por esquema completo antes de escribir, nunca se descarta una parte y confirma resto.
010 extenderá unión discriminada/DTO y puertos con versión aprobada, locks de ambos
roles/customer/supplier antes de proyectos/cheques/operación/caja; publica todos los
medios con mismo handle. Cada parte retiene settlement original para que rechazo
reponga exactamente deuda sin convertir con tasa actual; rechazo reduce collected
pero cobro original sigue vigente para guarda aprobación. 010 define qué aplicaciones
se liberan al rechazar pago/cheque, con referencia a la parte y sin mover costos.
No implementar eso por convención antes de diseñar 010. Guard VoidDependencies
de cheque bloquea original con depósito/endoso/débito/rechazo posterior hasta resolver
operaciones dependientes, conforme su spec. NoLedgers/NeverInstalled no oculta datos.

008 concilia bajo mismo orden operación→CashBook→cuentas→líneas; anular llama
ReleaseCashMatchesInTx con movimientos implicados y tombstone_id antes del commit,
conservando historial y línea pendiente. ledger no consulta statement.store. Si falta
adaptador tras instalación, falla cerrado. 009 consume por puertos vigencia, pendiente
de compras y snapshot de rol/proyecto; debe diseñar consistencia entre múltiples roles
y caja y sus límites. No se entrega reporte/exportación de 009 aquí.

## 6. Contratos internos propuestos

Son firmas de diseño, **no métodos existentes**, salvo db.Tx, authz.Principal,
party.RoleBalances, project.Finance/CommercialLinks y ObjectStorage. Tipos de
proveedor no exponen sqlc; context primero y errores %w/errors.Is/As. Los DTO se
detallan en modelo/OpenAPI; no se escriben cuerpos de función.

```go
// ledger declara sus dependencias; cada módulo proveedor satisface su parte.
type Roles interface {
    LockRolesInTx(context.Context, db.Tx, uuid.UUID, []RoleKey) ([]RoleReference, error)
    RoleReferencesInTx(context.Context, db.Tx, uuid.UUID, []RoleKey) ([]RoleReference, error)
}
type Projects interface {
    LockCommercialProjectInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (ProjectReference, error)
    LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]ProjectReference, error)
}
type CashPosting interface {
    PostInTx(context.Context, db.Tx, authz.Principal, Posting) (PostingReceipt, error)
    PrepareVoidInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (CashVoidReferences, error)
    ValidateVoidInTx(context.Context, db.Tx, authz.Principal, CashVoidReferences) (CashVoidResult, error)
}
type ProjectLedger interface { // consumidor project, satisfecho por adaptador ledger
    Available() bool
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (FinanceSnapshot, error)
    OpenOngoingInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, OpeningInput) (uuid.UUID, error)
    AddAdjustmentInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, AdjustmentInput) (Adjustment, error)
    VoidOpeningInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, VoidInput) error
    VoidAdjustmentInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, uuid.UUID, VoidInput) (Adjustment, error)
    OpeningStateInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (OpeningState, error)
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
type StatementRenderer interface {
    RenderStatement(context.Context, StatementSnapshot) (PDFDocument, error)
    RenderReceipt(context.Context, ReceiptSnapshot) (PDFDocument, error)
}
```

Cash Posting/OperationDraft/Prepare/Validate/Operations/Categories/Authors son los
tipos publicados por diseño 006§7, adaptados en app sin importar ledger desde cash.
No segunda interfaz incompatible de PostInTx. Roles devuelve party_id/role/id/
archived/removed/reference_pay solo para employee autorizado; el proveedor lockea
todas las parties y luego todos los roles en orden, sin rechazar antes de replay.
RoleBalances.NonZeroBalances retorna []party.Balance no cero con la misma tx y sin
lock propio; ausencia de PartyLedger significa cero, fallo significa error.

FinanceSnapshot destino amplía la forma operativa de 004 con Source{none|ongoing|
approved_quote, OperationID, QuoteID?,DocumentID?,ReferenceAmount?}, Amount Money,
Collected/Balance SignedMoney y OpeningVoided bool en puerto de estado separado.
OpeningState = never_opened|active|voided; es consulta histórica sin efectos, bajo
Project lock, resuelve hueco Restore de 004 tasks F 5 sin inferirlo de balance cero.
ApprovalGuard = SourceOperationID, SourceKind, HasActiveReceipts, HasActiveAdjustments;
aplicado a todo proyecto, no solo a suma neta ni a una página. ApprovalFact contiene
origin_command_id/quote/document/project/customer/total/fecha/reference y mandato
owner quote. Unicidad de fuente vigente bajo Project; source rows son append-only.
VoidApprovalFact incluye operación exacta y motivo, autor del Principal, sin caja.

Todos los métodos Snapshot/Guard/Links/RoleBalances leen hechos/vigencia sin locks
superiores porque el llamador tiene Project o rol adecuado. Open/Add/Approve/void
InTx reciben mandato del coordinador, misma tx y locks superiores ya tomados; no
incrementan project.revision. ApplyQuoteApprovalInTx de 004 siempre ocurre después
de fuente escrita en esa tx; plan omitido conserva anterior. Firmas de tipos root
request/recibo y RetireQuoteApprovalInTx deben incorporarse mediante delta aprobado
de sus dueños, no implementarse improvisadamente en un adaptador.

## 7. HTTP, permisos y errores

OpenAPI manda sobre rutas/payload/límites; no duplicar /operations/{id}/void de 006
ni las rutas project de 004: Documents rechaza duplicados. x-integration-contracts
referencia esas rutas. 007 registra todas sus rutas desde slice inicial; rutas de
fases posteriores 409 tras permiso/pertenencia sin éxito ficticio, activadas por fase.

| Capacidad | Permiso de matriz actual | Operador |
|---|---|---|
| Cobro nuevo | customer_receipts.create | Sí, solo customer |
| Libro/historial/PDF cliente y recibo simple | balances.view | Sí, sin otras finanzas |
| Libros supplier/employee/partner, compras/aplicaciones | party_finances.manage | No |
| Operación propia no cobro; apertura residual solo customer/supplier | party_finances.manage + financial_operations.manage | No |
| Detalle privado de operación/evidencia | party_finances.manage | No |
| Anulación completa ruta 006 | movements.void y guardas del dueño | No |
| Adaptador finanzas/costos proyecto | projects.manage+balances.view / project_costs.view | Solo finanzas cliente, no costos |

Selector role inválido 404; role válido no customer para Operador 403 antes de buscar
tercero o decodificar. DTO ledger cliente no incluye otros roles/reference_pay/categoría
de egreso/costos, aunque ese Party tenga varios roles. GET operación privada 403 aun
si es un cobro propio; GET customer-receipt da proyección segura específica.

| Causa | HTTP/código común de 001 | Recuperación |
|---|---|---|
| Sesión/permiso/CSRF |401 unauthenticated /403 forbidden|Sin lookup/body protegido. |
| Ruta malformada, tenant/hijo ajeno |404 not_found|No revela pertenencia ni ids ajenos. |
| JSON desconocido/trailing/tipo/fracción |400 malformed_request|Corregir formato, ningún efecto. |
| Valores/moneda/cero/fecha/costo/aplicación |422 validation_failed|FieldErrors por path sin valor. |
| Apertura general para employee/partner de la empresa |422 validation_failed|errors.field=role, errors.code=invalid_value; solo customer/supplier. Sin operación/entrada/caja/costo/comando/auditoría ni creación de libro. |
| Revisión, crédito sin confirmar, fuente/archivo, request conflict o guarda void |409 invalid_state|Nada cambia; releer/resolver y enviar comando consciente. |
| Límite cuerpo/MIME |413 payload_too_large /415 unsupported_media_type|Sin publicación. |
| DB/almacén fallan, COMMIT no comprobable |503 service_unavailable|Recuperable, conservar request; no afirmar rollback. |
| Corrupción previa/grant/RLS/bug |500 internal|Alerta segura, no respuesta parcial ni recorte. |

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

Adjunto de operación owner ledger, una activa, historia conservada; no adjunto
operativo project ni evidencia de quote/opening coordinada por otro owner. POST
multipart request+file tras guardar dinero; límites P-7, ObjectStorage Put/Get/Delete
existente, key privada nueva por intento, sin filename original. Put sin conexión
DB; tx corta operación/slot/request/audit, replay antes de Put y bajo lock final.
COMMIT incierto se reconcilia bajo operación; borrar candidato solo si ausencia
de referencia propia y rollback probados. Retiro confirma removed/audit antes de
Delete; limpieza al inicio/cada hora, 50 filas de más 15 min por empresa, 60 s/tenant,
300 s corrida, Delete 5 s, cursor justo; solo filas retiradas conocidas, nunca List
inventado ni borrar blob activo porque operación esté anulada.

PDF: transacción de lectura con rol/Project lock materializa StatementSnapshot o
ReceiptSnapshot completo autorizado; termina tx antes de render. Estado de cuenta
lleva apertura del período, entradas del rango y saldo al cierre, todos misma moneda,
anulados identificados y contribución cero, fecha/emisor/tercero/rol. Recibo lleva
estado vigente/anulado, fecha, tercero/proyecto, total cancelado y medios originales
con id/nombre/moneda mínimos, sin saldo de cuenta/costo. No enlaces públicos ni S3
para PDF generado; descarga application/pdf attachment, nombre servidor genérico,
no-store/nosniff. Si excede filas/páginas/bytes 422 íntegro; no truncar. Renderer
recibe texto plano y formatos monetarios exactos de enteros, nunca convierte dinero
a float; biblioteca puede usar float para geometría de página, fuera del dominio.
Sin descargas de fuentes/URLs en runtime, Unicode/fuentes embebidas con licencia.

DB/InTx usa contexto/timeouts de infraestructura existente; no retries separados
en servicios locales, HTTP interno ni circuit breaker a PostgreSQL. S3 y renderer
respetan contexto del request; reconciliación/limpieza 5 s independientes de cancelación.
No proveedor remoto financiero; necesidad de backoff solo limpieza posterior a
retiro, mediante siguiente barrido, no reejecutando un pago.

## 9. Paquetes, seguridad y operación

```text
internal/ledger/
  ledger.go             valores, errores, puertos
  receipts.go           cobros, medios y reenvíos
  purchases.go          devengo proveedor, pendientes y aplicaciones
  employees.go          cargo, pago y atajo
  partners.go           aporte/retiro
  project_finance.go    fuentes, ajustes, snapshot y guardas
  costs.go              costos originales y vínculos históricos
  void.go               dueño ledger, guardas y planificación
  statements.go         consultas y snapshot PDF
  attachments.go        evidencia privada y limpieza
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
comprobante/digest/key/datos de terceros son sensibles; nunca logs/trazas/audit.Data.
Auditoría guarda ids/actor/acción/UTC/campos, hechos de dominio permiten reconstruir
qué dinero cambió. Firma/URL/importe en errores de proveedor no se propagan tal cual.

Eventos ledger_command_committed/conflict/replayed, ledger_commit_uncertain,
ledger_invariant_failed, ledger_consistency_incomplete, ledger_attachment_missing/
cleanup_failed. expvar por kind/outcome/tramo cerrado, nunca tenant/tercero/importes
en etiquetas; latencias rol/project/caja/tx/render y contadores replay/unknown/
guardas. Trazas sin parámetros monetarios o texto. No I/O S3/render bajo locks.

Consistency: PeriodicTask del Dispatcher inicio/cada 24 h, inventario CompanyDirectory
existente y rol de cada tenant. Procesa cada rol/proyecto bajo su mutex, compara
cálculo canónico con entradas/aplicaciones/fuentes + OperationAuditFacts crudos
por otro camino; no mismo booleano/cálculo para certificarse. No necesita snapshot
global de toda empresa: cada agregado se valida bajo lock y registra cobertura.
20.000 entradas≤60 s/tenant y 300 s global son targets; cursor justo, parcial gauge−1,
last_complete no avanza. No UPDATE/DELETE/reparación de dinero. Falta tenant/rol/
lote es incompleto, nunca cero anomalías. Alerta cualquier anomalía o última
cobertura completa>26 h; corte/despliegue puede requerir intervención autorizada.

| Señal | Primer diagnóstico/acción |
|---|---|
| Commit unknown | Buscar comando bajo mismo rol/project; devolver recibo probado; conservar request si no hay prueba. No nuevo pago ni contra-movimiento. |
| Saldo/pendiente/costo no coincide | Cotejar hechos y tombstones con acceso autorizado, último escritor 006/007/010; no editar saldos ni borrar aplicaciones. |
| Void 409 | Ver fuente/cobros/ajustes y dependencias del dueño; resolver en su módulo, nunca anular solo CashMovement. |
| Espera/deadlock | Revisar categorías→party/role→project→operación→caja; ninguna query N+1 ni I/O bajo lock. |
| Missing comprobante | Separar referencia confirmada/Put/Get/Delete; recuperar objeto desde backup, no volver a registrar dinero. |
| Consistency parcial | Revisar inventario/roles/grants/presupuesto; no certificar empresa omitida. |
| Operador recibe caja/costos | Incidente de autorización: cerrar exposición, corregir DTO y volver a probar contrato/canarios. |

Despliegue requiere schema esperado/grants de roles existentes y futuros, RLS FORCE,
coordinadores completos instalados, guardas reales (nunca NoLedgers con datos), objetos
privados y canarios proxy/CDN/APM/app incluyendo 405/500. No cachear datos financieros
en service worker. Condiciones propuestas a verificar, no hechos acreditados aquí.

## 10. Deltas y puertas de activación

| Dueño | Delta propuesto; no edición/aprobación de su diseño aquí |
|---|---|
| 006 | Catálogo kinds ledger y owners project/quote de fuentes; clasificaciones customer_receipt/supplier_payment/employee_payment/partner_contribution/withdrawal/cash_purchase/direct_employee_payment; PostInTx usa misma cabecera. Recibo 007 jamás expone account_revisions/negative_balance a Operador. No cambio de ADR-042–044 ni mutex nuevo. |
| 003 | Reemplazar NoLedgers por proveedor real; RoleUsage se conserva. Su plan DD-16 anticipó nuevo ErrorCode role_has_balance y respuesta con saldos:007 propone 409 invalid_state existente, mensaje seguro sin balances privados, como delta técnico pendiente de aprobación 003/001 antes de implementarlo. Referencia lock devuelve disponibilidad, no rechazo anticipado para replay. Anulación puede dejar saldo en rol retirado; se permite correctiva y se exige reactivar explícito para nuevo movimiento. |
| 004 F 7 | Ampliar FinanceSnapshot, OpeningStateInTx en Restore, coordenar request raíz/comando del libro y owner project, Open/Add/void reales. Instalar CommercialLinks compuesto incluso sin quotes. Fuentes none/ongoing; no approved_quote ficticio. |
| 004 F 8 | ApplyQuoteApprovalInTx lee fuente de esta tx; plan omitido conserva; no cuota/aplicación duplicada. Delta RetireQuoteApprovalInTx para anular aprobación/retirar plan y revisión necesita aprobación propia. Cierre de plan al void ongoing también es delta coordinador explícito; no leer su store desde 007. |
| 004 F 9 | Combinar costos 006/007 bajo Project lock, totales íntegros, referencia de margen transitoria; error de fuente 503, nunca parcial. |
| 005 PR 151 | Revisar ApprovalFact/Guard/Operation contra este proveedor, owner quote y request completo; fuente única, void EXISTS(cobros) y ajustes, referencia y cuotas mismo tx. Delta permisos de 005 no se concede aquí. Volver a aprobar todo 005 después de 006/007. |
| 008/009/010 | Interfaces y restricciones de §DD-8, cada módulo con su diseño/aprobación/gate; no implementar de anticipado ni certificar integración con doubles. |

Orden sin ciclo: diseñar/aprobar 006/007 → implementar 006/007 →004 F 7 →004 F 8
→aprobación 005 (F 9 costos según dependencias). Fases 007 prueban proveedor InTx
con BD real sin requerir rutas financieras de 004 ni 005; eso no acredita su futura
integración. Aprobar/anular 005 exige pruebas reales 005+007+004+006 al activarse;
010 exige test mixto/compensación real después. No cerrar con adapters unavailable.

## 11. Performance, riesgos y mantenimiento

NFR/spec son targets, no benchmarks actuales. Dataset 1.000 terceros/100 proyectos/
20.000 entradas/3 años, 20 warmups+200 muestras secuenciales/p95 posición 190,5 escritores
con barreras, entornoCPU/Go/PG publicado. Medir cobro 20 medios, FIFO con muchas
compras, 100 costos, void retroactivo, libro 20 filas/filtros y PDF 1.000 filas. Índices
tenant/rol/moneda/fecha y batch de referencias; optimizar consultas antes de saldo
cacheado o cambio de aislamiento. SC-001 planillas/SC-002 móvil requieren usuario.

| Riesgo | Mitigación/trade-off |
|---|---|
| Aplicación FIFO/categoría descubierta tarde | Preflight/revalidación, 409 si cambió conjunto; más conflictos antes que locks inversos. |
| Duplicar apertura residual/ongoing | Confirmación explícita de exclusión, separación visible; sistema no certifica planilla externa. |
| Guardas del neto confunden cheque rechazado | EXISTS de recibos vigentes y compensaciones separadas, test específico. |
| Contrato 006 aún Proposed | Gate conjunto antes de implementar; deltas enumerados, ninguna edición silenciosa. |
| Fuente escrita sin cuota/comando outer | Puertos misma tx y tests de fallo por escritura; integración 005 gate propio. |
| Serializar todo un rol y cálculos de prefijos | Simple, medir 5 escritores; no S3/render bajo lock ni filas ilimitadas por respuesta. |
| Evidencia posterior/PDF confundidos con dinero | Recibo monetario estable, archivo request separado y error independiente; PDF sin nuevos efectos. |

| Cuando cambie | Actualizar en mismo cambio |
|---|---|
| Endpoint/payload/permisos/errores | OpenAPI 007, plan §7, tareas/contrato/rutas y tipos derivados en frontend. |
| Vigencia/comandos/owner/locks | ADR-045/046 y 042/043 mediante nuevoADR si Accepted, modelo y consumidores 004/005/006008010. |
| FIFO/costo/fuente/guardas | spec P/BR/escenarios, research/modelo/tasks y adaptadores de 004/005. |
| Dinero/moneda/rango | ADR-029 y esquemas Money, prefijos/targets/consistency; nunca float. |
| PDF/evidencia/limpieza | ADR-047, contratos/seguridad/runbook y verificación visual/MinIO. |
| Disponibilidad/orden de entrega | x-delivery-phase, tasks estados, capacidades y reportes; sin declarar implementado lo diseñado. |

Decisiones canónicas registradas en spec: P-1 B y P-2…P-9 A, sin nuevas preguntas
de producto por su propagación. Diseño completo y ADR-045…047 siguen pendientes
de revisión/aprobación; deltas §10 siguen propuestos. Checks reales de esta ronda
y archivos en research y reporte codex-007-diseno-decisiones-1.md; sin ui.md ni
código/config/tests.
