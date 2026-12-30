# Modelo de datos: Cuentas de dinero

**Estado**: Aprobado por el usuario (2026-12-19) con spec, plan y ADR-042…044.
P-1…P-6 A están registradas en la sesión 2026-12-18 de spec.md.
**Fecha**: 2026-12-18; deltas de 007 y revisión 2 incorporados el 2026-12-19. Lecturas del
contrato 0.2.0 (apertura vigente, etiquetas de tercero/proyecto, name_taken) incorporadas el
2026-12-28 sin cambiar tablas. DDL conceptual; no migración ejecutable ni tablas actuales.
[OpenAPI](contracts/openapi.yaml) es canónico para HTTP; este archivo define persistencia.

## 1. Diagrama ER

```mermaid
erDiagram
    Tenant ||--|| CashBook : serializa
    Tenant ||--o{ MoneyAccount : posee
    MoneyAccount ||--o{ CashOpening : conserva
    MoneyAccount ||--o{ CashMovement : registra
    Operation ||--o| OperationVoid : anula
    Operation ||--o{ OperationCommand : reconoce
    Operation ||--o{ CashMovement : agrupa
    Operation ||--o| CashOpening : origina
    Operation ||--o| CashCount : documenta
    Operation ||--o{ CashAttachment : evidencia
    CashMovement ||--o{ CashCostAllocation : imputa
    Project ||--o{ CashCostAllocation : recibe
    Category ||--o{ CashMovement : clasifica
    Party ||--o{ CashMovement : referencia
    Operation ||--o{ LedgerEntryFuture : compartida_con_007
```

LedgerEntryFuture es frontera futura, no tabla definida por 006. No existe FK caja → una
entrada única: un cobro puede tener varios medios. La identidad común agrupa cardinalidad
múltiple en ambos libros; un tombstone excluye todos los efectos.

## 2. Convenciones y reglas transversales

- Esquema app. Cada fila lleva tenant_id NOT NULL y FK a Tenant; PK UUIDv7, salvo
  CashBook cuya PK es tenant_id. Todas las tablas referenciables tienen UNIQUE(tenant_id, id).
  Cada FK a otro negocio incluye tenant_id; sin CASCADE/SET NULL ni borrado de hechos.
- Money = bigint en centavos 1…9.007.199.254.740.991 en movimientos; ARS/USD. Apertura,
  contado y derivados usan rango firmado −MAX_SAFE…MAX_SAFE. Ninguna columna numeric,
  float, rate, exchange_rate, cotización ni cuerpo JSON con tasas.
- effective_on es date del día local de empresa; instantes timestamptz UTC. Se valida
  hasta hoy local + 1 día, salvo arqueo solo hoy. Orden total effective_on, created_at, id.
  Fecha de apertura vigente es mínimo para nuevas operaciones de la cuenta.
- La vigencia es ausencia de OperationVoid por (tenant_id, operation_id). CashMovement y
  CashCostAllocation no tienen is_voided mutable. Autor/fecha/motivo se leen del tombstone.
- Los límites de texto se cuentan en runas sobre entrada recibida antes de trim, UTF-8
  válido y sin NUL. Nombre 1…120; descripción requerida 1…2.000 en directos; motivo 1…2.000.
- Toda respuesta monetaria valida rango; intermedios enteros comprobados. No limitar un
  agregado a una página. Ingreso/costo histórico de otra moneda no se convierte al guardar.
- Datos sensibles: nombres de cuenta, importes, saldos, motivos, descripciones, contado,
  referencias de tercero/proyecto, comprobantes, digests y claves S3. Solo acceso autorizado;
  no se copian a logs, métricas, trazas ni Data de auditoría genérica.

## 3. Base compartida de operación — ADR-042

### 3.1 app.operations

| Campo | Tipo conceptual y regla |
|---|---|
| id / tenant_id | UUID y pertenencia, inmutables |
| owner | text; 006 habilita solo cash. Otros dueños se agregan con diseño/migración propios (catálogo debajo) |
| kind | text; 006 habilita opening/direct_income/direct_expense/transfer/cash_count; CHECK pareja owner-kind |
| effective_on | date, común a todas las patas de esta acción |
| actor_user_id | UUID, FK compuesta a users; autor histórico, aunque se desactive |
| created_at | timestamptz, instante de confirmación documental |

INSERT/SELECT, sin UPDATE/DELETE. UNIQUE(tenant_id, id, owner) disponible si la FK de un
subtipo necesita fijar dueño. CreateInTx entrega OperationDraft opaco, ligado a la misma db.Tx/tenant/actor/owner;
PostInTx lo exige en vez de aceptar un UUID de operación anterior. Reutilizar handle
en otra tx se rechaza. El constructor es transaccional; no hay cabecera pending
confirmada ni publicación de nuevas patas luego de COMMIT. Transfer es exactamente dos
CashMovement; directos exactamente uno; opening/cash_count cero o uno según su valor.
El servicio valida cardinalidad bajo CashBook; no se promete un CHECK entre tablas.
Futuro 007 valida sus cardinalidades y fuente base, sin volver genérico el enum de 006.

**Catálogo acordado con 007** (plan DD-12). Vive en código; la base lo refleja solo para
los módulos instalados. El CHECK de 006 acepta únicamente las parejas de la primera fila:

| owner | kind | Migración que amplía el CHECK |
|---|---|---|
| cash | opening, direct_income, direct_expense, transfer, cash_count | 006 |
| ledger | party_opening, customer_receipt, supplier_purchase, supplier_payment, cash_purchase, supplier_credit_application, employee_charge, employee_payment, direct_employee_payment, partner_contribution, partner_withdrawal | 007, en la fase que entrega cada tipo |
| project | ongoing, project_adjustment | 007, con su coordinador de 004 |
| quote | quote_approval | 005, al instalar su coordinación |

owner nombra al coordinador completo, no a la tabla donde vive una entrada: la fuente de
un alta en curso está en el libro de 007, pero su dueño es project. check no figura hasta
el diseño de 010. Una cabecera ledger, project o quote puede no tener ningún CashMovement
y eso no es una inconsistencia.

### 3.2 app.operation_voids

| Campo | Tipo conceptual y regla |
|---|---|
| id / tenant_id / operation_id | UUID; UNIQUE(tenant_id, operation_id), FK compuesta a operations |
| actor_user_id / created_at | Autor y UTC de primera anulación |
| reason | text 1…2.000, sin NUL, causa financiera interna |

Solo INSERT/SELECT. No UPDATE/DELETE: ni motivo ni autor se reemplazan. Nuevo request
sobre anulación ya alcanzada registra recibo no-op, sin otro tombstone/auditoría y
preserva el primer motivo; mismo request con otro cuerpo es conflicto. Anulación de
007/010 solo la construye el dueño completo después de sus guardas. Las operaciones de
dueño project/quote usan esta misma tabla desde la ruta propia de su coordinador; la ruta
común las rechaza sin escribir aquí ni en operation_commands. No hay operaciones
inversas implícitas ni se usa esta tabla para rechazos de cheques.

### 3.3 app.operation_commands

| Campo | Tipo conceptual y regla |
|---|---|
| id / tenant_id / request_id | UUID; UNIQUE(tenant_id, request_id) global para comandos de esta base |
| actor_user_id | UUID histórico, parte de identidad |
| command_kind / target_type / target_id | Enumerados cerrados y UUID, incluso acciones sin Operation |
| operation_id | UUID opcional, FK compuesta; null para metadatos/alta cero/retiro de archivo |
| fingerprint_version / fingerprint | smallint versión + bytea SHA-256 de 32 bytes |
| receipt | JSONB cerrado y versionado por command_kind; solo ids, revisión del comando, advertencias y status |
| created_at | timestamptz UTC |

INSERT/SELECT. No expirar comandos financieros ni reutilizar request_id: un reintento
viejo debe seguir reconociéndose. No guardar body/importe/saldo/contado/motivo/key/digest
en receipt; fingerprint es derivado irreversible, no un cuerpo retenido. El digest de
archivo participa de huella pero queda solo en fila privada de adjunto cuando corresponda.
El catálogo de recibos es cerrado por constructor y validado por tests; no es bolsa de
respuestas arbitrarias. Reconciliación encuentra actor/huella/target/status e ids; GET
obtiene estado actual. Unicidad protege carreras aun entre kinds/targets distintos.

La ausencia de una fila solo prueba rollback si quien la busca esperó antes la fila que
retuvo el intento: CashBook en comandos de cash, la fila superior propia del dueño en los
demás (plan DD-3). Esta tabla nunca recibe cláusulas de lock.

Índices operations(tenant_id, created_at, id), operation_voids(tenant_id, operation_id)
y operation_commands(tenant_id, request_id). No buscar requests globalmente sin tenant.

## 4. Tablas propias de caja

### 4.1 app.cash_books

Una fila por empresa, PK/FK tenant_id, created_at UTC y lock_anchor boolean NOT NULL
con valor fijo true y CHECK true. No guarda saldo, revisión ni contador. Existe antes
del primer movimiento. El rol empresa recibe SELECT/INSERT y UPDATE únicamente sobre
lock_anchor para poder tomar row locks según PostgreSQL; no actualiza la columna en
cada comando ni puede cambiarla a false/null. No DELETE ni UPDATE tenant_id/created_at.

Es la fila concreta de coordinación: escritores y reconciliación de comandos de cash
toman FOR NO KEY UPDATE; lectores interactivos toman FOR SHARE y pueden coexistir. Es
suficiente para panel de varias consultas bajo READ COMMITTED coherente con
transferencia/void. No se bloquean filas de operations ni money_accounts. Comprobantes
también usan CashBook, con tx breve y sin IO S3 bajo lock. Costos usan Project lock, sin
adquirir CashBook. La comprobación diaria usa el nuevo runner de snapshot REPEATABLE READ
READ ONLY sin row locks (plan §12.2), no retiene este mutex por su presupuesto de 60 s.

El store expone la toma del lock como consultas separadas de las que calculan saldos.
Ninguna consulta de cálculo lleva cláusula de lock (plan §7.1). Solo cash bloquea esta
fila; un dueño externo llega a ella a través de PostInTx o ValidateVoidInTx.

### 4.2 app.money_accounts

| Campo | Tipo conceptual y regla |
|---|---|
| id / tenant_id | UUID + UNIQUE compuesto |
| name | text 1…120 normalizado; índice único (tenant_id, lower(name)) WHERE archived_at IS NULL |
| type | cash/bank/wallet/other; terceros/propios reservados third_party_checks/own_checks_pending |
| currency | ARS/USD; no cambio si hay movimiento o apertura explícita, aun anulado |
| system_key | null o default_cash; UNIQUE parcial(tenant_id, system_key), estable; no depende de nombre |
| opening_date | date nullable; fecha del alta de toda cuenta manual y su piso alternativo. null solo en default_cash sembrada, garantizado por CHECK; no es importe mutable |
| revision / activity_revision | bigint 1…MAX_SAFE; revisión de metadatos y de historia monetaria por cuenta |
| archived_at | timestamptz nullable; confirmación exige saldo vigente cero |
| created_at / updated_at / created_by | UTC y usuario nullable solo si migración/sembrado de sistema |

CHECK de fila para la apertura:

```sql
CHECK ((opening_date IS NULL) = (system_key IS NOT DISTINCT FROM 'default_cash'))
```

Es válido siempre porque la caja sembrada nace sin fecha, el alta manual exige una y
ninguna acción cambia después opening_date ni system_key: una apertura explícita se guarda
en cash_openings, no aquí. 010 decide la fecha de sus cuentas especiales o amplía este
CHECK en su migración.

No saldo inicial/current_balance guardado. Moneda/tipo tienen UPDATE por columna porque
se permiten sin historia; el guard transaccional bajo CashBook controla historia.
El CHECK de tipo y currency no reemplaza esa regla cruzada. system_key/opening_date/id/
tenant/created nunca actualizables. No DELETE. Nombre/archivo conservan referencias e
historia. Nueva entrada en cuenta archivada es 409; anular correctivamente sí puede
restaurarla entero. Si restauración requerida choca con un nombre activo, 409 de toda la
anulación hasta resolver el nombre; no se inventa otro nombre ni se elimina la restricción.

Errores del índice de nombre (contrato 0.2.0): el alta, el renombre de una cuenta activa y
la restauración explícita que chocan con él responden 409 name_taken, código de ErrorCode
de 001 desde su 0.6.0. Una cuenta archivada queda fuera del índice parcial, así que su
renombre nunca choca: es la salida para restaurarla. La anulación que debería restaurar
una cuenta con el nombre ocupado responde 409 invalid_state, porque se rechaza la
anulación y no un comando sobre la cuenta.

006 no ofrece crear/editar/mover por API regular tipos especiales. 010 deberá ampliar
las restricciones para una cartera por moneda y una cuenta pendiente por banco; no se
almacena bank_account_id provisional ni se crean esas cuentas al instalar 006.

### 4.3 app.cash_openings

id/tenant_id/operation_id/account_id UUID, signed_balance_cents bigint firmado,
currency ARS/USD, effective_on date. FK compuesta a operations/account; UNIQUE operación.
Solo INSERT/SELECT, sin UPDATE/DELETE. La misma fecha/moneda coinciden con cabecera/cuenta.
Apertura explícita no cero tiene exactamente un CashMovement por valor absoluto y sentido;
cero puede existir como operación/cash_opening sin movimiento. La creación original de
cuenta manual a cero solo conserva opening_date y comando, sin operación monetaria.

La caja sembrada no crea apertura ni fecha artificial: opening_date null permite
movimientos anteriores al alta/migración hasta una apertura explícita vigente.

Como máximo una apertura vigente por cuenta: guard bajo CashBook, validando
OperationVoid. No índice parcial basado en JOIN ni trigger. Se corrige anulando y creando
otra, fecha no posterior al primer movimiento ordinario vigente. Anular permite ausencia
de apertura; el piso alternativo de cuenta manual sigue siendo opening_date original.
En caja sembrada no hay piso cuando no existe apertura vigente. Todos los hechos
pasados se conservan, incluso si su fecha no cumple una apertura corregida posterior.

**Apertura vigente expuesta (contrato 0.2.0, MoneyAccount.current_opening)**. Es la fila de
cash_openings de la cuenta cuya operación no tiene OperationVoid, y se deriva al leer; no
hay columna ni estado materializado. Incluye la apertura del alta con importe distinto de
cero (effective_on = opening_date) y las de POST /opening, también las de valor cero.
Devuelve {operation_id, effective_on, balance = signed_balance_cents + currency}. Es null
cuando no hay fila vigente: alta a cero, caja sembrada sin apertura y después de anularla.
Es estado actual, como archived: no depende de as_of. Fecha mínima de la cuenta:
current_opening.effective_on, si no opening_date, si no ninguna. Se lee por lote para las
cuentas de la página: una consulta de cash_openings por account_id y vigencia con
ValidityInTx, sin JOIN ni Get por cuenta. Más de una fila vigente es integridad 500, nunca
se elige una. La guarda de POST /opening usa la misma derivación.

### 4.4 app.cash_movements

| Campo | Tipo conceptual y regla |
|---|---|
| id / tenant_id / operation_id / account_id | UUID, FK compuestas |
| line_number | integer 1…1000, UNIQUE(tenant_id, operation_id, line_number), estable por pata |
| direction | in/out; importe no lleva signo |
| amount_cents / amount_currency | bigint 1…MAX_SAFE y ARS/USD; moneda igual a cuenta |
| effective_on / created_at | date y UTC, iguales a operación al construir |
| classification | 006 habilita opening/direct_income/direct_expense/internal_transfer/cash_count; CHECK cerrado que 007 amplía con las suyas |
| category_id | UUID nullable, FK compuesta a categorías; tipo correcto al nuevo hecho |
| party_id / project_id | UUID nullable, FK compuestas; referencia descriptiva de tercero en directos; proyecto directo vía allocations |
| description | text 1…2.000 para directos; opcional en transferencia/apertura |

INSERT/SELECT, cero UPDATE/DELETE (incluso descripción). No columna status ni void_reason.
Directo exige categoría no sistema activa income/expense, transferencia/apertura sin
categoría, ajuste de arqueo exige su clave sistema del sentido. Referencias archivadas
se resuelven para historia. En 006 no se asigna project_id en directo: se deriva del
conjunto de imputaciones. El campo queda para hechos construidos por consumidor aprobado
007 y su forma exacta se revisará allí, no es permiso HTTP de 006.

Clasificaciones de 007, con el tipo de operación del mismo nombre (plan DD-12). Su
migración amplía el CHECK; 006 no las acepta:

| classification | direction | Categoría exigida por PostInTx |
|---|---|---|
| customer_receipt | in | Clave customer_receipts |
| supplier_payment | out | expense no reservada, o clave supplier_payments |
| cash_purchase | out | La categoría expense no reservada de la compra |
| employee_payment, direct_employee_payment | out | Clave employee_payments |
| partner_contribution | in | Clave partner_contributions |
| partner_withdrawal | out | Clave partner_withdrawals |

Los tipos party_opening, supplier_purchase, supplier_credit_application y employee_charge
no producen CashMovement. La correspondencia con la categoría cruza tablas, así que la
valida el servicio y no un CHECK. PostInTx la lee sin lock y no exige que siga activa: eso
lo validó el dueño antes, y un archivo concurrente no altera la historia.

Índices (tenant_id, account_id, effective_on, created_at, id) para historial/prefijos;
(tenant_id, operation_id) para lectura/void; (tenant_id, account_id, category_id, effective_on)
y (tenant_id, party_id, effective_on) para filtros. No índice por descripción sensible.
El saldo se deriva sumando entradas/salidas cuyos operation_id carecen de tombstone;
anulados se muestran con contribución cero y acumulado del resto de la cuenta.

### 4.5 app.cash_cost_allocations

id/tenant_id/movement_id/operation_id/project_id UUID y FK compuestas; amount_cents
1…MAX_SAFE + amount_currency; mode amount/percentage, basis_points nullable 1…10.000,
created_at UTC. UNIQUE(tenant_id, movement_id, project_id). CHECK mode exige puntos solo
para percentage. Constructor admite 0…100 proyectos distintos, todos no archivados,
modo único por pedido, moneda original del gasto, suma ≤ gasto. Cerrado permitido.
No costo para ingreso, transferencia, opening, cash_count ni ninguna clasificación de 007.
Guard real bajo todos los Project locks ordenados antes de CashBook; sin conversión ni
residuo oculto de redondeo. Cantidad/suma/redondeo son invariantes entre filas del servicio.

INSERT/SELECT, sin UPDATE/DELETE. Índice (tenant_id, project_id, effective_on) requiere
conservar effective_on date en esta fila, coincidente con operación, para páginas de
costos; índice (tenant_id, operation_id) para anulación. La guarda de identidad del
proyecto pregunta existencia histórica sin filtrar tombstone; la suma vigente sí lo
filtra. Pago nunca replica esta fila. El total agregado valida rango antes del commit
bajo Project lock: crear costo no deja el aporte de 006 fuera de MAX_SAFE; void reduce
costo, no convierte moneda. Esto no garantiza el total combinado de 006 y 007. La
activación de costos de 004 queda condicionada a que todos los escritores de ambas
fuentes comprueben el total conjunto bajo esos Project locks, usando puertos propios
en la misma tx, y rechacen 422 antes de confirmar el exceso (plan DD-4). No se cambia
en este diseño el 500 de 004 para un agregado previo inválido.

### 4.6 app.cash_counts

id/tenant_id/operation_id/account_id UUID, UNIQUE operación; effective_on date de hoy
local, counted_cents/expected_cents/difference_cents bigints firmados y currency;
expected_cents es saldo con effective_on ≤ hoy local y vigencia actual, excluye mañana;
observed_activity_revision bigint; author_user_id, created_at UTC. Diferencia exacta
counted−expected y segura; diferencia cero no crea CashMovement. Solo INSERT/SELECT.
Preview recibe contado, devuelve effective_on del servidor y no persiste ni reserva.
Confirmación bajo CashBook compara día local y revisión de actividad, recalcula a hoy y registra en misma tx operación/arqueo/ajuste/categoría/audit/comando.
Anulación quita ajuste derivadamente pero conserva contado y foto anterior históricos.
Índice (tenant_id, account_id, created_at, id). No project_id, tercero ni costo.

### 4.7 app.cash_attachments

Slot de comprobantes de las operaciones de dueño cash y ledger. La tabla es de cash para
ambos: 007 no crea otra.

id/tenant_id/operation_id/author_user_id UUID, request_id y FK compuestas; object_key
text única privada, media_type JPEG/PNG/PDF, size_bytes 1…15.728.640, sha256 bytea 32;
width/height int nullable (ambos obligatorios para imagen, null para PDF), created_at;
removed_at/removed_by y object_deleted_at nullables. Unicidad parcial de slot vigente
(tenant_id, operation_id) WHERE removed_at IS NULL; UNIQUE(tenant_id, request_id).
CHECK dimensiones 1…12.000, producto ≤40.000.000 comprobado con entero amplio; MIME y
firma coherentes. Sin nombre original ni URL. Solo admite operaciones cuyo dueño acepta
comprobantes en el catálogo (cash y ledger; nunca project ni quote). Dueño, permiso y
tenant se comprueban por Operations antes de publicar, leer o retirar, aun si está anulada.
No se guarda una copia del dueño: es inmutable en la cabecera y se lee de ahí.

INSERT/SELECT; UPDATE solo removed_at/by, object_deleted_at, escritos una vez por protocolo.
No DELETE de fila. Reintento de retirar no cambia primera autoría/fecha. El acceso normal
a retirado es 404; metadata histórica para Admin conserva estado, jamás key/digest.
Tras publicar una referencia no se borra objeto sin comprobar retiro confirmado. Huérfano
no referenciado de COMMIT desconocido se conserva hasta prueba/inventario autorizado.
Índice parcial (tenant_id, removed_at, id) para limpieza de retirados sin object_deleted_at.
ObjectStorage no ofrece List; no se promete inventario automático de blobs sin fila.

## 5. RLS, privilegios y migración

Todas las tablas usan ENABLE + FORCE ROW LEVEL SECURITY, USING/WITH CHECK tenant_id =
app.current_tenant_id(), mismo patrón de 00010/00012. SELECT/INSERT al rol empresa según
patrón base, UPDATE exclusivamente columnas documentadas; sin grants DELETE de hechos,
commands ni evidencia. RLS se prueba con rol empresa, no solo como owner/bypass. Privilegios
no prueban invariantes entre filas: tests del servicio y coordinación de escritores son
necesarios, sin triggers ocultos.

Migración de primera fase: tablas operation/caja/aperturas, CashBook y Caja efectivo
para empresas existentes. Alta futura usa composición industrytemplate.Seeder en app:
primero settings.Seed, después cash.Seed. El nuevo SeedInput de industrytemplate
transporta TenantID, Template y BaseCurrency ya validados por Register; no lleva zona
horaria porque la caja sembrada no tiene fecha de apertura. App construye el seeder
compuesto antes de tenant.Service. La firma actual
Seed(ctx, tx, tenantID, template) se amplía en implementación, no se usa un puerto del
servicio todavía no construido ni se supone ARS. Sin tx/commit propio y sin importar
cash desde tenant/settings; error revierte alta completa. Sembrado y backfill son de
sistema, sin actor ficticio ni importe/operación cero, clave default_cash única.

Backfill en una tx owner desactiva FORCE solo en tablas necesarias, inserta lo faltante,
restaura FORCE antes de commit; repetir no duplica ni pisa renombres/configuración. Caja
en moneda base actual al migrar existentes; nuevas en base del alta. No recrear al archivar
ni al cambiar base currency. Categorías de arqueo se agregan en fase 6 por migración propia
ADR-028/044, con claves estables/colisiones de nombre resueltas sin apropiarse de fila ajena.
Readiness schema y reprovision de roles existentes/futuros se actualizan en implementación.

Las migraciones de 006 no incluyen dueños, tipos ni clasificaciones de 007/005. Cada
consumidor amplía en la suya los CHECK de operations y cash_movements que necesita.

## 6. Locks, consultas y consistencia

Orden propuesto ADR-043: settings/categorías UUID → parties/roles ordenados → contador
si corresponde → projects UUID → subrecursos comerciales propios bloqueables →
CashBook tenant → hechos/comando/audit. Solo niveles necesarios. La fila de cada
subrecurso debe definirse por su dueño; operations nunca se bloquea y conserva sus
grants SELECT/INSERT. No locks redundantes de money_accounts ni FOR UPDATE fuerte.
Anulación prepara referencias inmutables sin lock, toma niveles y revalida mediante
CashVoidPlan; operation inserta tombstone y entrega VoidToken; cash.ApplyVoidInTx
restaura cuentas, aumenta activity_revision una vez por cuenta y audita lo propio.
Plan/token son opacos y ligados a tx/tenant/actor/operación; replay/no-op no repite
esos efectos. El dueño externo solo coordina, nunca escribe tablas de caja (ADR-001).
Una operación sin caja sigue el mismo camino con referencias vacías: toma CashBook y no
cambia ninguna cuenta.

Panel/historial toma CashBook FOR SHARE, compatible con otros lectores. Escritores,
publicación/retiro/reconciliación de comprobante usan FOR NO KEY UPDATE en esa misma
fila. Lectura de costos de 004 conserva Project lock y el proveedor cash no toma
CashBook ni locks superiores. Consistency lee todos los lotes desde una única foto
REPEATABLE READ READ ONLY con rol tenant, sin locks de caja (plan §12.2). Las tres vías
llaman el mismo cálculo canónico, que recibe la tx ya coordinada y no bloquea nada por sí
mismo; dentro de READ ONLY PostgreSQL rechazaría hasta un FOR SHARE.

Antes del commit validar saldo final, todos los prefijos cronológicos afectados y total
actual por moneda de toda la empresa. Agregar retroactivo/void puede desbordar un prefijo
aunque saldo final quepa; rechazo íntegro 422 al alta/409 al anular. Agregados de costo se
validan bajo Project lock. Saldo negativo permitido con advertencia, sin saldo suficiente
como guarda. Revisión de actividad cambia una vez por cuenta afectada; void restaura si
necesario y devuelve revisión resultante por comando. Se rechaza overflow de revisión.

Stores solo consultan tablas propias: cash no hace JOIN con operations/operation_voids,
categories/users ni lee sus stores. Agregación/vigencia se coordinan en servicio con
Operations.ValidityInTx por ids distintos en lotes≤1.000, ReferencesInTx para detalles
de cabecera/tombstone de página y CategoriesInTx/AuthorsInTx para referencias históricas
por lote sin locks. Lectura de costo bajo Project usa mismo puerto de vigencia sin
CashBook. Todos los proveedores leen en la misma tx del llamador; cualquier lote
faltante/fallido aborta respuesta completa. Consistency obtiene OperationAuditFacts
crudos por otro camino de operation/store para recomputación independiente, no reutiliza
el booleano del lector normal. El lock relevante serializa escritores y void, no se
promete snapshot de renombres de categorías/autores ajenos; sí exactitud de dinero.

Etiquetas de tercero y proyecto (contrato 0.2.0, CashMovement.party y Allocation.project).
Dos puertos de lectura por lote más, con las mismas reglas que CategoriesInTx/AuthorsInTx:
sin lock, en la tx del llamador, lotes de hasta 1.000 ids distintos, sin JOIN desde
cash/store. Cash los declara como consumidor; cada módulo dueño los satisface:

```go
// Declarado por cash en PartyReferences; lo satisface party (003).
PartyLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]PartyLabel, error)
// Declarado por cash en Projects; lo satisface project (004).
ProjectLabelsInTx(ctx context.Context, tx db.Tx, tenantID uuid.UUID, ids []uuid.UUID) ([]ProjectLabel, error)

type PartyLabel struct {
    ID       uuid.UUID
    Name     string // nombre actual, 1…120
    Archived bool
}
type ProjectLabel struct {
    ID       uuid.UUID
    Number   string // número visible actual, 1…32
    Name     string // nombre actual, 1…120
    Archived bool
}
```

Devuelven el estado actual de terceros de cualquier rol (o sin rol) y de proyectos
archivados o cerrados; nunca contacto, datos fiscales, roles, cliente, moneda ni importes.
Un id ajeno o inexistente no aparece en el resultado; si cash tenía la FK, esa ausencia
es integridad 500. Un fallo del proveedor aborta la respuesta entera (503), nunca un nombre
vacío. 007 reutiliza ProjectLabelsInTx para las imputaciones de sus compras y cargos, que
publican el mismo esquema Allocation. No son CustomerSummariesInTx de 004, que solo lee
clientes y expone el estado del rol.

Lectura as_of limita fecha efectiva con estado de anulación actual. Acumulados se calculan
sobre toda la cuenta, no sobre filtros ni página; saldo actual es independiente. Panel
devuelve totales del conjunto filtrado completo por moneda, aunque items esté paginado.
Si un subtotal histórico del conjunto filtrado de cuentas excede rango seguro, la
consulta entera devuelve 422 en as_of; no recorta, no entrega parcial y no declara
corrupción de hechos individuales válidos. No snapshot entre páginas ni bitemporalidad. Consistency recomputa sin modificar dinero,
reporta parcial/desconocido y nunca «consistente» cuando falla inventario o falta un tenant.

## 7. Auditoría y operación

Acciones account.created/updated/archived/restored; cash.opening_created/income_created/
expense_created/transfer_created/count_created/operation_voided; cash.attachment_added/
removed, también para comprobantes de operaciones ledger. Data solo ids, kind, nombres de
campos cambiados y códigos cerrados. La evidencia financiera de quién/cuándo/qué se
reconstruye desde hechos inmutables + tombstone, no desde copias de importes en audit_log.
No duplicar auditoría en replay/no-op ni registrar el rechazo de una puerta equivocada. Una
falla de audit revierte toda la mutación de dinero y comando.

## 8. Mantenimiento

Cambiar columnas/índices/privilegios exige actualizar este ER, plan DD-2…12, OpenAPI si
expone datos y casos de migración/concurrencia en tasks. Nuevo participante 007/008/010
actualiza su propio diseño y ADR-042/043 mediante aprobación; no se habilita por un enum.
No se modifica el esquema conceptual de 007 ni los ADR Accepted existentes en esta propuesta.
Cambiar la definición de apertura vigente (§4.3) o los puertos de etiquetas (§6) exige
actualizar MoneyAccount.current_opening, CashMovement.party y Allocation.project del
OpenAPI, plan §7/§7.1 y los casos A14–A22 y C10/C11 de tasks en el mismo cambio.
