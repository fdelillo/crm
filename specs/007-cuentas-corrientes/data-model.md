# Modelo de datos: Cuentas corrientes

**Fecha**: 2026-12-19 · **Estado**: Aprobado por el usuario (2026-12-19) con spec, plan y
ADR-045…047; producto P-1 B/P-2…P-9 A/I-1 A.
**Actualización 2026-12-28 (contrato 0.2.0, aditivo, aprobada por el usuario)**: lectura
derivada del pendiente de la apertura acreedora (§3.3), identidad del cobro en la
proyección de 004 (§3.5) y nombres de proyecto en las imputaciones (§5). Sin columnas,
tablas ni índices nuevos.
DDL conceptual, no migración ejecutable ni esquema actual. [OpenAPI](contracts/openapi.yaml)
manda sobre HTTP; [plan](plan.md) sobre protocolos y propietarios.

## 1. ER y fronteras

```mermaid
erDiagram
    Tenant ||--o{ PartyLedger : aisla
    PartyRole ||--o{ PartyLedger : tiene_por_moneda
    PartyLedger ||--o{ LedgerEntry : registra
    Operation ||--o{ LedgerEntry : agrupa
    Operation ||--o| OperationVoid : excluye
    Operation ||--o{ SettlementPart : contiene
    SettlementPart ||--|| CashMovement : publica
    Operation ||--o| CustomerReceipt : origina
    Operation ||--o| Purchase : origina
    Operation ||--o| SupplierPayment : origina
    Operation ||--o| SupplierCreditApplication : origina
    Operation ||--o| EmployeeCharge : origina
    Operation ||--o| EmployeePayment : origina
    Operation ||--o| PartnerMovement : origina
    Operation ||--o| PartyOpening : origina
    Operation ||--o{ PaymentApplication : crea
    SupplierPayment ||--o{ PaymentApplication : origen_credito
    PartyOpening ||--o{ PaymentApplication : origen_o_destino
    Purchase ||--o{ PaymentApplication : destino_deuda
    Purchase ||--o{ LedgerCostAllocation : genera
    EmployeeCharge ||--o{ LedgerCostAllocation : genera
    Project ||--o{ LedgerCostAllocation : recibe
    Project ||--o{ ProjectFinancialSource : fuente_historica
    Operation ||--o| ProjectFinancialSource : origina
    Project ||--o{ ProjectAdjustment : modifica
    Operation ||--o| ProjectAdjustment : origina
    Operation ||--o| CashAttachment : evidencia_slot_006
```

Operation/Command/Void son de 006; CashMovement/MoneyAccount y el slot de comprobantes
(CashAttachment) de cash 006; Party/Role de 003; Project/plan de cobros de 004;
Quote/Document/Command de 005 futuro. FK cruzada no autoriza leer store ajeno.
LedgerEntry no apunta a cuota ni a una única pata de caja: una operación admite
múltiples partes y entradas. Una compra de contado comparte operación entre Purchase y
SupplierPayment; anulación siempre íntegra.

## 2. Convenciones comunes

- Esquema app, PK UUIDv7, tenant_id NOT NULL y UNIQUE(tenant_id, id). FK compuestas
  por tenant a toda referencia; no ON DELETE CASCADE/SET NULL. Referencias históricas
  nunca se borran. FK a party_roles por (tenant_id, party_id, role), clave real de 003.
- Importe bigint centavos con moneda ARS/USD; positivos 1…MAX_SAFE, firmados
  −MAX_SAFE…MAX_SAFE, MAX_SAFE=9.007.199.254.740.991. Cero permitido en fuente/previo,
  no en LedgerEntry/medios/costo/aplicación. No numeric/money/float/tasa/cotización.
- effective_on date del día de empresa; instantes timestamptz UTC microsegundos.
  created_at/actor histórico por operación; no copiar contacto/nombre del tercero.
- Vigente = operación sin OperationVoid; una aplicación requiere origen, destino y
  operación creadora vigentes. No flags voided mutables por tabla. Estado se deriva, no
  se almacena saldo ni pendiente.
- Textos UTF-8 sin NUL, límites en runas antes de trim; conceptos/motivos 1…2.000,
  comprobante 0…120, descripción requerida de devengo 1…2.000. Nunca texto de usuario
  como log/audit.Data. Motivo financiero vive en OperationVoid inmutable.
- Columnas monetarias, conceptos, comprobantes y referencias son sensibles; solo
  DTO/permisos explícitos. No PII duplicada en recibos técnicos; actor/nombre actual se
  resuelve por proveedor identity.
- Ninguna tabla de esta spec recibe cláusulas de lock (FOR NO KEY UPDATE/SHARE): solo
  tienen SELECT/INSERT. La serialización usa `party_roles` (003) y `projects` (004),
  que tienen UPDATE por columna y por eso admiten row locks con el rol de empresa.

## 3. Tablas propias de ledger

### 3.1 app.party_ledgers

| Campo | Tipo y restricción |
|---|---|
| id, tenant_id, party_id | UUID; FK de party a su empresa |
| role | customer/supplier/employee/partner; FK compuesta a party_roles |
| currency | ARS/USD |
| created_at | UTC |

UNIQUE(tenant_id, party_id, role, currency). INSERT/SELECT, sin UPDATE/DELETE; no
balance ni revision monetaria. Se crea perezosamente bajo party/role lock al primer
hecho; una consulta sin fila devuelve cero conocido sin INSERT. Una reactivación
de rol usa el mismo libro. Índice único cubre lookup; no otro mutex LedgerBook.

### 3.2 app.ledger_entries

| Campo | Tipo y restricción |
|---|---|
| id, tenant_id, ledger_id, operation_id | UUID y FK compuestas |
| line_number | smallint positivo; UNIQUE(tenant_id, operation_id, line_number) |
| kind | customer_receipt/supplier_purchase/supplier_payment/employee_charge/employee_payment/partner_contribution/partner_withdrawal/party_opening/project_base/project_previous_collection/project_adjustment; futuros check_reversal requieren diseño 010 |
| source_id | UUID del documento de origen según kind (ver tabla debajo); NOT NULL |
| signed_amount_cents, currency | bigint firmado no cero; moneda igual a PartyLedger |
| effective_on, created_at | Fecha/UTC coherentes con Operation |
| project_id | UUID opcional; solo customer en hechos financieros de proyecto |
| description | Texto de concepto seguro para el rol autorizado |

| kind | source_id apunta a |
|---|---|
| customer_receipt | customer_receipts.id |
| supplier_purchase | purchases.id |
| supplier_payment | supplier_payments.id |
| employee_charge | employee_charges.id |
| employee_payment | employee_payments.id |
| partner_contribution, partner_withdrawal | partner_movements.id |
| party_opening | party_openings.id |
| project_base, project_previous_collection | project_financial_sources.id |
| project_adjustment | project_adjustments.id |

source_id es una referencia lógica dentro de la misma operación (la entrada y su
documento comparten operation_id); la coherencia kind↔tabla se verifica en el servicio
bajo locks y en la recomputación, no con una FK polimórfica. Es lo que permite pedir el
recibo de un cobro a cuenta desde la fila del historial (I-2).

INSERT/SELECT, sin UPDATE/DELETE. Signos: cobro−, compra−, pago proveedor+, cargo−,
pago empleado+, aporte−, retiro+, apertura± solo customer/supplier, base+, cobrado
previo−, ajuste±. Employee/partner no pueden tener kind party_opening (INV-17).
Moneda/proyecto/rol compatibles se verifican bajo locks del servicio; CHECK local
no promete integridad cruzada. Toda fuente base tiene importe positivo; previo 0
de ongoing no crea entrada 0. Ajustes pueden llevar monto resultante a cero.
Índices (tenant_id, ledger_id, effective_on, created_at, id), (tenant_id, operation_id),
(tenant_id, project_id, effective_on, created_at, id) para historia/snapshot.

### 3.3 app.party_openings

id/tenant/operation/ledger UUID, signed_balance_cents no cero y currency, effective_on,
description, residual_confirmed=true. UNIQUE operación; como máximo una vigente por
libro, guard bajo role lock (no índice parcial con JOIN a tombstone). Ninguna caja,
compra/cargo/costo. No establece cierre ni fecha mínima para historia comercial del
rol; la fecha es el corte residual informado, corrección por void+otra apertura.
Solo ledger customer/supplier; se valida la compatibilidad del rol bajo su mutex
antes de crear cualquier libro/operación/entrada. Employee/partner parten de cero y
rechazan apertura general con 422 validation_failed y FieldErrors role=invalid_value,
sin efectos ni auditoría nueva; no migran adelantos/aportes previos mediante apertura.
Un tercero con varios roles no extiende esta elegibilidad a los demás libros.
La referencia al rol vive en PartyLedger: el CHECK local de esta tabla no promete
validar una referencia cruzada; la regla de servicio y sus pruebas son obligatorias.
Su coexistencia con ongoing/compras documentadas exige confirmación explícita del
residual, no supuesta deduplicación externa. INSERT/SELECT sin UPDATE/DELETE.

En un libro supplier, una apertura negativa (acreedora) es una deuda aplicable y una
positiva (deudora, anticipo migrado) es un crédito aplicable (§3.7). En customer no
participa de aplicaciones.

**Pendiente expuesto de la apertura acreedora (contrato 0.2.0)**: el resumen privado del
libro supplier (`PrivateLedgerSummary.opening_payables`) lista, por moneda, la apertura
acreedora vigente con `amount = |signed_balance_cents|` y `pending` = el pendiente
derivado de §3.7 para esa deuda (importe − Σ aplicaciones vigentes con
`target_opening_id` = esta apertura). Con el corte `as_of` cuentan la apertura si su
effective_on ≤ as_of y cada aplicación si la operación que la creó tiene effective_on ≤
as_of; la vigencia es la actual, igual que el saldo del mismo resumen. Una apertura
deudora, una anulada o un libro employee no producen fila; con pendiente 0 la fila sigue.
Es cálculo de lectura: no agrega columna, no guarda pendiente y usa la misma función de
pendiente por destino que el planificador de aplicaciones y SupplierPayables, de modo que
la cifra mostrada y la usada al pagar no pueden diferir.

### 3.4 app.customer_receipts

id/tenant/operation/ledger UUID, project_id nullable, total_cents positivo/currency,
description 1…2.000, credit_confirmed bool. UNIQUE(tenant_id, operation_id), ledger rol
customer. Para proyecto: cliente/moneda/fuente vigentes, no archivado; con project
null libro general de cliente y ninguna aplicación a cuotas/proyectos. Fecha/autor
por operación. No costo ni saldo de caja guardado. Índices por tenant/ledger/fecha
y tenant/project. Cada recibo tiene una entrada−total y 1…20 SettlementPart.

### 3.5 app.settlement_parts

| Campo | Tipo y restricción |
|---|---|
| id, tenant_id, operation_id | UUID/FK compuesta |
| position | 1…20 y UNIQUE(tenant_id, operation_id, position) |
| medium | money_account en 007; unión cheque se amplía solo al aprobar 010 |
| account_id, cash_movement_id | UUID a cash vía FK compuesta; movimiento confirmado en misma tx |
| cash_amount_cents, cash_currency | Positivo en moneda cuenta |
| settlement_amount_cents, settlement_currency | Positivo en moneda libro; ambos originales, no tasa |

UNIQUE(tenant_id, operation_id, account_id) para medios regulares y UNIQUE(tenant_id,
cash_movement_id), una parte↔un movimiento caja. Todas las partes misma moneda CC;
suma settlement=total del receipt/payment/partner. Si monedas iguales importes iguales;
distintas el usuario informa ambos. Constructor completa FK de cash_movement en el
mismo INSERT final tras PostInTx; no UPDATE posterior de parte ni operación pending
confirmada. Leer parte no toma lock de cuenta; cash expone referencias mínimas por
lote sin saldo, nunca su store desde ledger. La proyección de 004
`GET /projects/{id}/receipts` lista el `cash_amount` de cada parte en orden de
posición, sin la cuenta (delta I-3).

En esa proyección, el `id` de cada fila de cobro (status active/voided) es
`customer_receipts.id`: el mismo `receiptId` de `GET /customer-receipts/{receiptId}`, el
`id` de CustomerReceipt y el source_id de la fila customer_receipt del historial; su
`operation_id` es la operación del cobro. No se genera otro id para 004. Las filas
`compensating` son hechos de 010 (rechazo de cheque) y no son cobros de 007.

Cheques 010 necesitarán discriminador y referencia a su propio hecho/medio sin
forzar account_id de cuenta regular. Esta tabla no define todavía número, banco,
estado, CUIT ni DDL del cheque. Preservar settlement original por parte es requisito
para compensación exacta; no reconstruirlo con tasa actual ni repartir rechazo total
sin trazabilidad al medio. Migración/contrato 010 revisarán cardinalidades/FK.

### 3.6 app.purchases

id/tenant/operation/ledger UUID; total_cents positivo/currency; category_id expense,
receipt_number nullable 0…120, due_on nullable date, description 1…2.000. Fecha de compra
por operation.effective_on; vencimiento puede ser anterior a fecha (comprobante ya
vencido al cargar), no ordena FIFO. UNIQUE(tenant_id, operation_id). Ledger supplier;
categoría no reservada activa al crear; histórico se resuelve aunque archivada.
No pendiente guardado. Índice (tenant_id, ledger_id, effective_on, created_at, id) requiere
conservar effective_on/created_at en esta fila de origen, iguales a Operation; evita
JOIN de negocio ajeno al ordenar FIFO. Índice (tenant_id, operation_id).

### 3.7 app.supplier_payments, app.supplier_credit_applications y app.payment_applications

**SupplierPayment**: id/tenant/operation/ledger UUID; total_cents positivo/currency,
category_id, category_mode suggested/explicit, application_mode automatic/explicit/
cash_purchase, description, effective_on date NOT NULL (fecha de negocio de la entrada y
orden estable del historial junto con created_at/id). UNIQUE operación; ledger supplier. 1…20 partes, entrada
+total, sin costo. Categoría se fija al confirmar, no cambia si se renombra o si
posteriormente se anula una compra. En cash_purchase la categoría es la de la compra
del atajo. Pago a cuenta puede tener 0 aplicaciones.

**Nota de implementación (2027-01-02)**: `effective_on` se persiste en `supplier_payments`
y el índice de historial usa `(tenant_id, ledger_id, effective_on, created_at, id)`.

**SupplierCreditApplication** (decisión I-1 A): id/tenant/operation/ledger UUID;
amount_cents positivo/currency (importe total aplicado), application_mode
automatic/explicit, description 1…2.000, effective_on (hoy local del servidor) y
created_at iguales a Operation. UNIQUE(tenant_id, operation_id); ledger supplier. Sin
entrada de libro, sin SettlementPart, sin costo, sin caja. Suma de sus aplicaciones =
amount. INSERT/SELECT sin UPDATE/DELETE.

**PaymentApplication** (generalizada):

| Campo | Tipo y restricción |
|---|---|
| id, tenant_id, ledger_id | UUID/FK compuestas; ledger supplier |
| operation_id | Operación que creó la aplicación: el pago, la compra de contado o la aplicación de saldo |
| source_payment_id, source_opening_id | Origen del crédito; exactamente uno no nulo; FK compuestas a supplier_payments / party_openings |
| target_purchase_id, target_opening_id | Deuda destino; exactamente uno no nulo; FK compuestas a purchases / party_openings |
| amount_cents, currency | Positivo, moneda del libro |
| created_at | UTC |

CHECKs: un solo origen, un solo destino y nunca apertura→apertura (en un libro no
puede haber a la vez una apertura vigente deudora y otra acreedora). UNIQUE NULLS NOT
DISTINCT (tenant_id, operation_id, source_payment_id, source_opening_id,
target_purchase_id, target_opening_id): un mismo par origen/destino puede repetirse en
operaciones distintas (por ejemplo, una aplicación parcial al pagar y otra posterior por
aplicación de saldo), pero no dentro de una operación. Índices por destino y por origen,
siempre prefijados por tenant, y (tenant_id, operation_id).

Reglas, todas bajo el lock del rol proveedor:

- Proveedor/libro/moneda iguales en origen, destino y aplicación.
- Una aplicación cuenta si no tienen tombstone su origen, su destino y su operación
  creadora. No hay tombstone propio ni estado mutable.
- Por origen: Σ aplicaciones vigentes ≤ importe del crédito (total del pago o apertura
  deudora). Por destino: Σ aplicaciones vigentes ≤ importe de la deuda (total de la
  compra o |apertura acreedora|).
- Restricción de fechas: solo para application_mode automatic de un pago, el destino
  debe tener fecha no posterior a la del pago (la apertura por su effective_on). La
  selección explícita del pago y la aplicación de saldo a favor no restringen fechas;
  el atajo de contado aplica a su propia compra en la misma fecha y operación.
- Orden automático de destinos: apertura acreedora primero; después compras por
  effective_on/created_at/id. Orden de orígenes en una aplicación de saldo: apertura
  deudora primero; después pagos por effective_on/created_at/id con crédito disponible.
- Sin UPDATE/DELETE ni re-FIFO. Void de compra conserva pago/partes/caja y libera su
  aplicación por cómputo, sin reasignar ese dinero a otra compra. Void de pago libera
  las deudas sin retirar costos. Void de aplicación de saldo libera sus filas. Ninguna
  anulación crea filas nuevas. Compuesto contado comparte operación: ambos extremos se
  excluyen juntos. Texto/categoría de pago no modifica categoría de devengo.

Pendiente derivado de una deuda = importe − Σ aplicaciones vigentes destino. Crédito
disponible de un origen = importe − Σ aplicaciones vigentes que lo consumen. En cada
libro supplier y moneda: Σ crédito disponible − Σ pendiente = saldo del libro
(INV-18), comprobado por la recomputación. El pendiente de la apertura acreedora se
expone en el resumen privado del proveedor (§3.3, contrato 0.2.0); el de cada compra ya
se exponía en sus consultas.

### 3.8 app.employee_charges y app.employee_payments

Charge: id/tenant/operation/ledger UUID, total positivo/currency, category_id expense
activa no reservada, description y effective_on/created_at coincidentes. Ledger
employee, entrada−total, 0…100 costos. ReferencePay no se copia salvo importe que el
usuario confirma; no se guardan período liquidado ni cálculo de horas/sueldo.

Payment: id/tenant/operation/ledger UUID, total positivo/currency, category_id fijo
employee_payments, description, kind payment/direct_payment. Entrada+total y 1…20
partes, sin aplicaciones a cargos ni costos del pago. DirectPayment contiene
EmployeeCharge y EmployeePayment mismo total/operación, dos entradas y costo del
cargo. Pago ordinario sin cargo es adelanto real si saldo queda positivo; atajo
directo no lo simula. Parte de cero sin apertura general, conforme P-1 B; P-5 A
conserva cargos/pagos/adelantos reales, sin transformar adelantos anteriores en
saldos iniciales. UNIQUE operación en cada tabla; INSERT/SELECT sin UPDATE/DELETE.

### 3.9 app.partner_movements

id/tenant/operation/ledger UUID, kind contribution/withdrawal, total positivo/currency,
description, category_id por clave partner_contributions/partner_withdrawals.
UNIQUE operación; entrada aporte−, retiro+, respectivas entradas/salidas caja.
Sin costo ni utilidades. Parte de cero sin apertura residual ni migración de
aportes previos mediante saldo inicial, conforme P-1 B. P-5 A mantiene aportes/
retiros reales y permite que el retiro exceda lo aportado. Totales aportado/retirado
son sumas vigentes del tipo y neto=aportado−retirado=−balance para estos hechos;
mismo corte as_of. PartnerTotals no tiene campo opening. Moneda/roles separados aun
si el socio también es empleado.

### 3.10 app.project_financial_sources

| Campo | Tipo y regla |
|---|---|
| id, tenant_id, project_id, operation_id, ledger_id | UUID/FK; cliente y moneda del proyecto bloqueado |
| kind | ongoing / approved_quote |
| base_amount_cents, currency | 1…MAX_SAFE en ambas variantes; monto resultante puede ser 0 por bonificación |
| previous_collected_cents | 0…base para ongoing; 0 para approved_quote |
| quote_id, document_id | Ambos UUID para approved_quote, ambos null en ongoing; FK tenant al instalar 005, no referencias huérfanas aceptadas por texto |
| reference_amount_cents, reference_currency | Ambos o ninguno, positivo en otra moneda, informativo |
| origin_module, origin_command_id, financial_fingerprint_version/hash | project/quote y UUID de comando raíz/huella financiera para idempotencia InTx |
| effective_on, created_at | Fecha≤hoy para ongoing; fecha aprobación para quote |

INSERT/SELECT sin UPDATE/DELETE ni status activo mutable. UNIQUE(tenant_id,
operation_id) y UNIQUE(tenant_id, origin_module, origin_command_id). Máximo una fuente
vigente por proyecto bajo Project lock; no índice parcial con JOIN a tombstone ni
unique histórico de project que impida reaprobar. Source vigente deriva tombstone.
Ongoing origin de Project queda histórico aunque fuente se anule; no «convertir» a
normal ni restaurar. Fuente anulada conserva referencia comercial e identidad.
007 no guarda monto/cobrado/saldo cacheado en Project ni en esta fila como agregado.
No FK pendiente a quote antes de instalar su schema: fase fuente quote añade FK
cuando tablas 005 existan; puerto falla capacidad antes de aceptar un id no comprobado.
Hasta entonces solo ongoing se persiste en producción, approved_quote permanece
contrato de proveedor probado con dependencia documental, no simulación aprobada.

La guarda para anular una fuente ongoing es la existencia de cualquier otro efecto
vigente del proyecto (aprobación, cobros, ajustes, compensaciones, costos 006/007),
sin comparar effective_on ni created_at con los de la fuente (M-2).

### 3.11 app.project_adjustments

id/tenant/operation/project/ledger UUID, kind addition/discount (mismos valores del
contrato aprobado de 004), amount positivo/currency, description, origin_command_id.
UNIQUE operación y origen/request del coordinador. Entrada±amount, no caja. Fuente
vigente necesaria, monto derivado≥0; void de addition también revalida monto restante.
No UPDATE/DELETE. Índices tenant/project/effective_on/created_at/id y operación.
Concepto/fecha/importe/autor/void son información comercial compartida con Operador
por decisión P-6 aprobada de 004; no agregar costo/proveedor al DTO de ajuste.

### 3.12 app.ledger_cost_allocations

id/tenant/operation/project UUID; origin_kind purchase/employee_charge y exactamente
una FK purchase_id/employee_charge_id; amount_cents positivo/currency original;
mode amount/percentage, basis_points nullable 1…10000, effective_on/created_at.
CHECK de origen exclusivo y puntos solo para percentage; índices únicos parciales
tenant/origen/project, índices tenant/project/effective_on/created_at/id y operación.
0…100 proyectos distintos por origen, un modo, suma≤origen; regla bajo todos los
Project locks ordenados. No convertir al guardar ni asociar pago; sin UPDATE/DELETE.
Categoría viene del origen inmutable. Costos vigentes solo si operación origen vigente;
HasCommittedProjectLinks no filtra void. Agregado original por moneda seguro bajo
Project lock; todas las fuentes 006/007 se validan al componer en 004 F 9.

### 3.13 Comprobantes: sin tabla propia (M-4)

007 no crea `ledger_attachments`. Los comprobantes de operaciones owner ledger viven en
el slot por operación de 006 (tabla de comprobantes de cash, §4.7 de su modelo), que
acepta dueño cash o ledger y deja el permiso al dueño (006 DD-9). Se mantienen las reglas de P-7 A: un slot vigente por operación, historia
retirada, Admin, sin nombre original/URL/key/digest en JSON ni auditoría, y la
operación anulada conserva su evidencia. Aprobaciones y hechos project conservan la
evidencia del módulo coordinador.

## 4. Ampliación de operation/cash de 006

Ampliar CHECK owner-kind cerrado: ledger para propios (party_opening, customer_receipt,
supplier_purchase, supplier_payment, cash_purchase, supplier_credit_application,
employee_charge, employee_payment, direct_employee_payment, partner_contribution,
partner_withdrawal); project para ongoing y project_adjustment; quote para
quote_approval cuando su coordinación esté instalada. project y quote quedan marcados
como «anulación por ruta propia» (M-3): el dispatch de 006 no los delega. No escribir
otra tabla operation en 007. operation_commands mantiene su unicidad tenant/request,
actor/huella/recibo mínimo cerrado; recibo 007 tiene ids (operación, recibo/compra/
pago/aplicación de saldo/cargo según comando) y warnings no sensibles, sin
importe/saldo/account_revisions. Root 005 conserva quote_commands completo y source
correlaciona origin_command_id, sin recibo monetario competidor.

cash_movements acepta clasificaciones de 007 con mismo OperationDraft/fecha, cuenta
moneda y categoría autorizadas. Prohíbe costo de pago; los costos propios de 007
solo en su tabla anterior. Una parte recibe movement_id de PostInTx misma tx.

Anulación: ledger sigue el protocolo de 006 en una sola tx. `PrepareVoidInTx` antes de
locks; `ValidateVoidInTx` toma CashBook y devuelve CashVoidPlan sin efectos;
`operation.MarkVoidedInTx` inserta el tombstone y devuelve VoidToken;
`ApplyVoidInTx` aplica en cash, y solo en cash, la subida de activity_revision una vez
por cuenta, la restauración de cuentas archivadas que quedan con saldo, su revision y
la auditoría account.restored. Un choque de nombre o cualquier error revierte todo,
tombstone incluido. Ledger nunca escribe money_accounts, cash_movements ni auditoría de
cash; tampoco UPDATE de CashMovement ni de LedgerEntry. OperationVoid único excluye
ambos libros. Las operaciones sin caja siguen el mismo protocolo con referencias de
caja vacías.

Slot de comprobantes: acepta operaciones owner ledger (§3.13).

El diseño de 006 ya incorpora estos deltas (2026-12-19); la migración de 007 los activa.

## 5. Privilegios, migración y consistencia

Todas las tablas ENABLE+FORCE RLS, USING/WITH CHECK tenant_id=app.current_tenant_id(),
grants tenant existentes/futuros y FK compuestas, sin BYPASS ni rol de negocio global.
Solo INSERT/SELECT en todas las tablas de esta spec, incluidas fuentes y aplicaciones;
ninguna recibe UPDATE ni cláusula de lock. Owner de migración puede alterar esquema,
runtime nunca UPDATE/DELETE de hechos. Sin triggers ni migraciones ejecutables en este
documento.

Primera migración 007 crea libro/entradas/aperturas/recibos/partes y amplía operación/
cash para ese slice. Fases siguientes añaden subtipos/costos/aplicaciones. No backfill
monetario automático desde configuración o Project: proyectos operativos sin fuente
siguen none/zero real; importación residual customer/supplier requiere comando
consciente. Employee/partner no se backfillean: parten de cero y generan saldo por
P-5 A. Proveedor real RoleBalances sustituye NoLedgers sin borrar RoleUsage; arranque
falla si schema/dueño/adaptador requerido falta, no degrada a saldo cero.

Consultas de rol bajo party/role; ProjectFinance/Costs bajo Project recibido, sin
locks superiores. Toda escritura/void respeta ambos mutex según referencias; FIFO y
aplicaciones solo rol, costos proyectos ordenados. Reconciliación de COMMIT incierto
toma, antes de buscar el request, una fila que existía antes del intento y que éste tomó
antes de escribir (DD-3, INV-20): party_roles en comandos propios, party_roles customer
del pedido en el alta en curso de 004, y el Project existente en ajuste, aprobación y sus
anulaciones. Nunca una fila creada por el mismo comando, sea Project nuevo, contador o
PartyLedger.
Validity/References/AuditFacts de operation y referencias históricas de
terceros/categorías/autores por lote≤1.000, sin JOIN de negocio ajeno. Error de lote
falla respuesta completa, nunca total parcial.
Desde el contrato 0.2.0 de 006, `Allocation.project {id, number, name, archived}` en
compras y cargos se resuelve con el mismo puerto `ProjectLabelsInTx` de 006 (su
data-model §6, T-006-B107/B108), un lote por respuesta y sin lock; 007 no define un
lector de nombres de proyecto propio.

Rango seguro en todos los prefijos del libro y snapshots de proyectos; operaciones
compuestas validan prefijos como grupo indivisible con orden de entradas estable,
no rechazar estado transitorio entre−compra/+pago de un atajo que nunca es visible.
Orden entre operaciones fecha/created_at/operation_id y line_number dentro de ellas;
API running_balance de cada entrada refleja contribución completa hasta esa línea,
también debe caber. Si un intermedio visible no cabe se rechaza completo. Saldos
por moneda, nunca convertir ni recortar. Recomputación usa hechos crudos y camino
independiente de vigencia normal, sin reparar ni declarar completo un barrido parcial.

## 6. Mantenimiento

Cambiar tipo/columna/índice/grant actualiza ER, plan/DD/invariantes, OpenAPI si expone
datos, tareas de DB/contrato/concurrencia y ADR estructural. Nuevo medio/dueño exige
diseño propio y pruebas reales; no extender enum para aceptar payload incompleto.
Rutas/datos de 004/005/006 permanecen en sus dueños, con delta aprobado antes de código.
Cambiar la regla de pendiente o de vigencia de aplicaciones (§3.7) actualiza también
`opening_payables` del contrato y los casos R17/S23; cambiar `Allocation` en 006 revisa
S24 de esta spec.
