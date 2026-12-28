# Modelo de dominio

Modelo **conceptual** (no es el esquema de base de datos, que se define en cada
`plan.md`). Todas las entidades, salvo `Tenant`, pertenecen a una empresa.

Diseño de 007 (2026-12-18), con producto P-1 B/P-2…P-9 A e I-1 A, aprobado el
2026-12-19 y sin implementar: ver detalle en
[plan de cuentas corrientes](../specs/007-cuentas-corrientes/plan.md) y
[modelo de datos](../specs/007-cuentas-corrientes/data-model.md). La tabla conceptual
de efectos de abajo se conserva; esta nota precisa mecanismo y no declara código.

- Una acción caja+CC conserva una sola Operation de la base 006 y todos sus medios
  originales en la misma tx; libros separados, autoridad financiera de proyectos 007.
- PartyLedger usa tercero/rol/moneda; positivo «Te debe», negativo «Le debés», cero
  «Saldado». Aplicación de crédito a deuda no es otro movimiento/costo. Anular compra
  libera aplicación por vigencia y deja pago a favor sin reasignarlo a otra compra.
- Saldo a favor de proveedor (I-1 A): una acción explícita aplica pagos a cuenta,
  anticipos o pagos liberados a compras pendientes, sin caja ni cambio de saldo, y se
  anula completa. La apertura acreedora es la primera deuda en el orden automático y
  la deudora el primer crédito; crédito disponible − pendiente = saldo del proveedor.
- Costo al origen compra/cargo/gasto directo; pago/atajo no lo cuenta otra vez.
  Cuotas siguen siendo acuerdo de 004, cubierto desde cobrado neto sin aplicaciones
  duplicadas del libro. A cuenta no cubre proyectos/cuotas automáticamente.
- Anulación se representa con evidencia append-only única de la operación
  de 006; «marcar anulado» en el texto conceptual no implica UPDATE por cada fila.
  Coordinador completo es ledger para propios, project para apertura/ajuste y quote
  para aprobación, cada uno con una sola ruta de anulación: según el
  catálogo de 006.
- Fuente ongoing y ajuste no mueven caja. Anular aprobación requiere ausencia de
  cobros vigentes y ajustes vigentes (los anulados no cuentan); cheque rechazado con
  neto 0 no libera esa guarda. Apertura residual general solo customer/supplier,
  excluye lo ya representado por proyectos/compras. Employee/partner parten de cero,
  sin migración de adelantos/aportes previos mediante saldo inicial (P-1 B). P-5 A
  conserva sus operaciones reales y excedentes; no exige apertura ni permite simular
  hechos para migrar saldo. Socio conserva aportado/retirado/neto por moneda, sin
  campo de apertura anterior.

Vistas complementarias: [modelo conceptual por áreas](diagramas/08-dominio.html) y
[esquema físico actual](diagramas/09-esquema.html). El primero distingue el núcleo operativo actual de proyectos
y el negocio financiero especificado;
el segundo muestra las tablas que ya existen en las migraciones.

Flujos de negocio especificados: [ciclo comercial](diagramas/26-comercial.html),
[presupuestos](diagramas/27-presupuestos.html), [finanzas](diagramas/29-finanzas.html),
[monedas y anulación](diagramas/30-monedas-anulacion.html) y
[cheques](diagramas/31-cheques.html). Estas vistas no implican implementación ni aprobación
de las specs pendientes.

## Diagrama de entidades

```mermaid
erDiagram
    Tenant ||--o{ User : tiene
    Tenant ||--o{ Party : tiene
    Tenant ||--o{ MoneyAccount : tiene
    Tenant ||--o{ Stage : configura
    Tenant ||--o{ Category : configura
    Tenant ||--o{ CatalogItem : configura

    Party ||--o{ PartyRole : "cumple roles"
    PartyRole ||--o{ PartyLedger : "una por moneda"
    PartyLedger ||--o{ LedgerEntry : registra

    Party ||--o{ Project : "es cliente de"
    Project }o--|| Stage : "está en"
    Project ||--o{ Quote : tiene
    Quote ||--o{ QuoteItem : contiene
    QuoteItem }o--o| CatalogItem : "basado en"
    Project ||--o{ Note : bitácora
    Project ||--o{ Attachment : adjuntos

    MoneyAccount ||--o{ CashMovement : registra
    CashMovement }o--o| LedgerEntry : "cancela / origina"
    CashMovement }o--o| Category : clasifica

    Purchase ||--o{ CostAllocation : imputa
    EmployeeCharge ||--o{ CostAllocation : imputa
    DirectExpense ||--o{ CostAllocation : imputa
    CostAllocation }o--|| Project : "costo de"

    Project ||--o{ PaymentScheduleItem : "plan de cobros"
    Check }o--|| MoneyAccount : "está en (cartera / a debitar)"
    Check ||--o{ CheckEvent : historial
    MoneyAccount ||--o{ BankStatement : importa
    BankStatement ||--o{ StatementLine : contiene
    StatementLine }o--o| CashMovement : concilia
```

## Conceptos clave

### Tres "libros" separados

1. **Cuentas de dinero** (`MoneyAccount` + `CashMovement`): dónde está la plata.
   Cada cuenta tiene **una sola moneda**. Los cheques usan dos tipos especiales de
   cuenta: "Cartera de cheques" y "Cheques propios a debitar".
2. **Cuentas corrientes** (`PartyLedger` + `LedgerEntry`): quién nos debe y a quién
   le debemos. Hay una por **tercero, rol y moneda**, así el saldo de un socio que
   también es empleado no se mezcla.
3. **Costos de proyecto** (`CostAllocation`): qué parte de cada gasto corresponde a
   cada proyecto, para calcular su margen.

Cada operación del usuario impacta uno o más de estos libros de forma **atómica**.

### Efectos de cada operación

| Operación | Cuenta de dinero | Cuenta corriente | Costo de proyecto |
|-----------|------------------|------------------|-------------------|
| Aprobar presupuesto | — | Cliente: **+ total** (nos debe) | — |
| Ajuste de proyecto (adicional / bonificación) | — | Cliente: **±** | — |
| Cobro a cliente | **Entrada** | Cliente: **−** | — |
| Compra a proveedor | — | Proveedor: **−** (le debemos) | Opcional |
| Pago a proveedor | **Salida** | Proveedor: **+** | — |
| Compra de contado (atajo) | **Salida** | Proveedor: compra y pago (neto 0) | Opcional |
| Aplicación de saldo a favor (proveedor, 007) | — | Proveedor: sin cambio de saldo; baja el pendiente de las compras elegidas y el crédito disponible por igual | — |
| Cargo a empleado (sueldo, jornal) | — | Empleado: **−** (le debemos) | Opcional |
| Pago a empleado (incluye adelantos) | **Salida** | Empleado: **+** | — |
| Pago directo a empleado (atajo) | **Salida** | Empleado: cargo y pago (neto 0) | Opcional |
| Aporte de socio | **Entrada** | Socio: **−** | — |
| Retiro de socio | **Salida** | Socio: **+** | — |
| Gasto directo (sin tercero) | **Salida** | — | Opcional |
| Ingreso directo (sin tercero) | **Entrada** | — | — |
| Transferencia entre cuentas | Salida origen + entrada destino | — | — |
| Saldo inicial general de cliente/proveedor (al migrar, P-1 B de 007) | — | Cliente/proveedor: **±** residual confirmado; empleado/socio parte de cero y no admite apertura | — |
| Alta de proyecto en curso (al migrar) | — | Cliente: **+ monto acordado** y **− cobrado previo** | — |
| Cobro con cheque de terceros | **Entrada** en Cartera de cheques | Cliente: **−** | — |
| Depósito / cobro de cheque | Transferencia: Cartera → banco o efectivo | — | — |
| Endoso de cheque a proveedor | **Salida** de Cartera de cheques | Proveedor: **+** | — |
| Pago con cheque propio | **Salida** de "Cheques propios a debitar" | Proveedor: **+** | — |
| Débito de cheque propio | Transferencia: banco → "Cheques propios a debitar" | — | — |
| Rechazo de cheque de terceros | **Salida** de donde esté el importe (cartera o banco); si estaba endosado, ninguna | Cliente: **+**; si estaba endosado, además Proveedor: **−** | — |
| Rechazo de cheque propio | **Entrada** en "Cheques propios a debitar" | Proveedor: **−** | — |
| Ajuste de arqueo | Entrada o salida por la diferencia | — | — |

Regla: **el costo se imputa en el hecho que lo genera** (compra, cargo o gasto
directo), nunca en el pago que lo cancela. Así no se cuenta dos veces.

### Multimoneda

- Monedas del MVP: **ARS y USD**. La empresa define una **moneda base** para
  reportes consolidados.
- **Moneda del proyecto**: se elige (ARS o USD) al crear el proyecto y es la moneda
  en la que se lleva su monto y su saldo. Todos sus presupuestos la heredan.
- **Equivalente de referencia**: al aprobar un presupuesto se puede anotar cuánto
  representa el monto en la otra moneda (ej. USD 1.000 ≈ ARS 1.200.000). Es solo
  informativo: no afecta saldos ni cobros.
- Un movimiento de caja siempre está en la moneda de su cuenta de dinero.
- Un cliente puede pagar un mismo proyecto en **ambas monedas**. Si un movimiento de
  caja cancela una cuenta corriente de **otra moneda**, el usuario informa los **dos
  importes**: lo que entra o sale de la caja y lo que cancela en la cuenta corriente.
  Ejemplo: se cobran ARS 1.200.000 y el usuario indica que cancelan USD 1.000; la
  cuenta de dinero en ARS sube ARS 1.200.000 y la cuenta corriente en USD baja
  USD 1.000.
- **No se registra tipo de cambio.** Mientras el usuario carga, el sistema muestra el
  tipo de cambio implícito (ej. "≈ 1.200 ARS/USD") como control visual para detectar
  errores de tipeo, pero no lo guarda.
- La misma regla aplica a pagos a proveedores, pagos a empleados, aportes y retiros de
  socios, y a la compra/venta de dólares entre cuentas propias (importe que sale e
  importe que entra).
- No hay diferencias de cambio automáticas. Los reportes consolidados usan un tipo
  de cambio que el usuario ingresa al consultarlos y que no se guarda.

### Inmutabilidad y anulación

- `CashMovement` y `LedgerEntry` no se editan ni se borran.
- **Anular** una operación marca todos sus registros como anulados (con motivo,
  usuario y fecha) y deja de computarlos en los saldos.
- Los datos descriptivos que no alteran importes (nota, descripción) se pueden editar
  y quedan en la auditoría.

### Configuración por empresa

| Elemento | Ejemplo carpintería de aluminio |
|----------|---------------------------------|
| Etapas | Presupuesto → Aprobado → En producción → Instalación → Finalizado · (Perdido) |
| Nombres | "Proyecto" → "Obra" (opcional) |
| Categorías de egreso | Perfiles de aluminio, Vidrios, Accesorios, Flete, Mano de obra, Alquiler, Servicios, Impuestos |
| Categorías de ingreso | Cobros de clientes (sistema), Otros ingresos |
| Catálogo | Ventana corrediza (m²), Puerta de abrir (u), Mampara de baño (u), Colocación (u) |

- **Etapa inicial**: la primera del pipeline (posición 1) y siempre de tipo abierto; los proyectos nuevos
  empiezan ahí. El pipeline tiene al menos una etapa *ganada*; la *perdida* es opcional (P-6 de la 002).
- **Categorías de sistema**: se identifican por clave (`system_key`), no por nombre: `customer_receipts`
  ("Cobros de clientes") y `partner_contributions` ("Aportes de socios") de ingreso; `supplier_payments`,
  `employee_payments` y `partner_withdrawals` de egreso. Se pueden renombrar, nunca archivar, y las
  operaciones automáticas las buscan por su clave.
- **Catálogo**: el precio de referencia es opcional; si existe, trae importe en centavos y moneda (ARS o
  USD) juntos. Una unidad `other` exige un nombre de unidad ("jornada"). Las categorías y los ítems del
  catálogo se archivan, no se borran.

### Terceros

Una sola agenda por empresa: cada persona o empresa con la que se trabaja es un `Party`, sin importar si es
cliente, proveedor, empleado o socio (spec 003).

- **Roles como filas**: el rol (`customer`, `supplier`, `employee`, `partner`) es una fila `PartyRole` del
  tercero, no un campo de su ficha. Un mismo tercero puede cumplir varios (un socio que también es empleado).
  Quitar un rol lo retira sin borrar la fila: se vuelve a asignar sin perder su historia. Un tercero tiene
  siempre al menos un rol y al menos un teléfono o un email.
- **Visibilidad y permisos por rol**: el Operador ve y maneja clientes y proveedores; los empleados y los
  socios los ve solo el Administrador, y un tercero sin un rol visible para el usuario responde como
  inexistente. El Operador da de alta y edita proveedores, pero no quita el rol de proveedor ni archiva
  o restaura un tercero que lo tenga.
- **Archivo**: archivar deja de ofrecer al tercero en la agenda sin borrarlo; se puede restaurar. Ninguna
  fila de terceros ni de roles se borra; solo los teléfonos de contacto se reemplazan.
- **Teléfono principal y WhatsApp**: el primer teléfono es el principal; el número de WhatsApp se deriva
  del teléfono cuando se puede, y es vacío si no.
- **Posibles duplicados**: al cargar, el sistema avisa si otro tercero comparte teléfono, email o
  documento; avisa, no bloquea.
- **Dato de referencia del empleado**: importe, moneda y período acordados, como ayuda para cargar cargos;
  no genera movimientos.
- **Quitar un rol con saldo** (desde la spec 007): si el tercero tiene saldo en la cuenta corriente de ese
  rol, no se puede quitar. Hasta 007 no hay cuentas corrientes, así que el puerto existe y no encuentra
  saldos.

### Proyectos

Un `Project` es un trabajo para un cliente de la agenda (spec 004). Hoy existe su **núcleo operativo**; lo que tiene
importes (monto acordado, cobros, ajustes, cuotas, costos y margen) espera a los módulos que los llevan.
El [estado de implementación y verificación](../specs/004-proyectos/tasks.md) distingue el núcleo F1–F5
implementado de los pendientes de F6: F603 manual,
interacción en dispositivo real de F604 y checkpoint. F7–F9, SC-001 financiero y SC-002 siguen abiertos.
El [atlas de proyectos](diagramas/28-proyectos.html) separa estos alcances.

- **Identidad**: cada proyecto tiene un número propio de su empresa (`P-0001`, `P-0002`…), correlativo y sin
  reutilizar. El cliente es un tercero con rol `customer`; la moneda (ARS o USD) se elige al crear.
- **Comandos repetibles**: el alta, la nota y la subida de un archivo llevan un `request_id` del cliente; repetir el
  mismo pedido (por ejemplo, tras una respuesta perdida) devuelve lo ya hecho, nunca un segundo proyecto, nota o archivo.
- **Revisión**: cada cambio del proyecto avanza su `revision`; corregir, mover de etapa, archivar o restaurar piden la
  revisión que el usuario vio, y si cambió en el medio responde conflicto en lugar de pisar el cambio ajeno.
- **Etapas e historia**: el proyecto está en una etapa del pipeline de la empresa (spec 002); cada movimiento queda en
  su historial con quién y cuándo. Cerrar (etapa ganada o perdida) no lo bloquea.
- **Correcciones**: nombre, dirección, descripción y fecha estimada de entrega se corrigen. El cliente y la moneda,
  solo mientras no haya vínculos de dinero comprometidos (spec 004, P-3); cada cambio efectivo de moneda pide motivo y
  queda en su propio historial.
- **Notas y archivos**: las notas son inmutables (hasta 2.000 caracteres). Los archivos (PDF, JPEG o PNG, hasta 15 MiB)
  son privados: se leen solo por la API, con la sesión de la empresa, y retirarlos los oculta sin perder quién y cuándo.
- **Archivo**: archivar saca al proyecto del tablero y de la lista por defecto sin borrar nada; archivado se lee pero
  no acepta cambios, notas ni archivos nuevos. Se restaura. El dinero no decide ni cambia el archivo.
- **Sin importes inventados**: mientras no estén instalados 007 (cuentas corrientes) y los costos, el proyecto no muestra
  monto, saldo ni margen, sus `capabilities` dicen `false` y las rutas financieras responden que la capacidad no está
  disponible. El Operador nunca ve costos ni margen.

## Integración de caja 006 (diseño aprobado el 2026-12-19, sin implementar)

P-1…P-6 A están registradas en la sesión 2026-12-18 de spec 006. P-1 A conserva los tres libros anteriores y agrega identidad común `Operation`, cabecera/solicitud/anulación, sin convertir caja en autoridad de CC. CashMovement y LedgerEntry usan la misma operación cuando una acción afecta ambos y un `OperationVoid` append-only excluye todos sus efectos. El dueño completo coordina una sola db.Tx; cash aplica restauraciones, revisiones de actividad y auditoría de sus cuentas mediante ApplyVoidInTx, sin escrituras de tablas de caja desde otro dueño. Una transferencia se anula desde la operación, nunca una pata; un cobro de 007 no se anula solo desde caja. Rechazo de cheque sigue siendo nuevo hecho de 010.

La tabla de efectos se precisa según las decisiones registradas de 006, aprobadas con
su diseño; no aprueba 008–010:

| Operación de 006 | Cuenta de dinero | Cuenta corriente | Costo de proyecto |
|---|---|---|---|
| Apertura de cuenta | Entrada o salida según saldo inicial firmado; cero sin movimiento | — | — |
| Gasto directo con tercero descriptivo opcional | Salida | —; referencia de contacto no crea compra/deuda | Imputación opcional en moneda original, hasta el importe del gasto |
| Ingreso directo con tercero descriptivo opcional | Entrada | — | — |
| Transferencia entre monedas | Dos importes originales, sin guardar tasa | — | — |
| Arqueo | Ajuste por diferencia contra saldo a hoy local, sin movimientos de mañana; diferencia cero solo constancia | — | — |
| Anular operación | Sus movimientos dejan de contar todos juntos | Solo dueño 007 si participa, misma tx | Sus imputaciones dejan de contar, sin borrar historia |

Aunque el modelo conceptual permite corregir descriptivos con auditoría, 006 prevé movimientos/descripciones/imputaciones íntegramente inmutables: corregir = anular y registrar otro. No se edita el saldo de cuenta; siempre se deriva. La moneda y tipo de cuenta se fijan con cualquier historia monetaria, aun anulada. Archivo exige saldo cero; anulación puede restaurar la cuenta si vuelve a tener saldo y cumple unicidad de nombre, o rechazar íntegra hasta resolver el nombre.

Caja efectivo se siembra una vez a cero en moneda base del alta/backfill, sin fecha mínima hasta una apertura explícita vigente (M-5 A, 2026-12-18). Permite gastos anteriores a alta/migración; no se recrea por archivo/cambio de moneda base. Tipos especiales de cheques quedan reservados y 010 los crea cuando se usan. P-6 A registra dos claves de categoría de sistema por tipo fijo: cash_count_adjustment (egreso) y cash_count_surplus (ingreso), nombre inicial «Ajuste de arqueo». ADR-042…044 y los documentos de 006 quedaron Accepted/aprobados el 2026-12-19; nada de esta sección acredita código actual.

### Presupuestos — diseño aprobado de 005 (2026-12-28), sin implementar

Propuesta con respuestas del 2026-12-17 decididas: P-1 B, P-2 A, P-3 B, P-4 A y P-5 A. 005 se aprobó el 2026-12-28 y ADR-038–041 quedaron Accepted. 006/007 se aprobaron el 2026-12-19 y la revisión del 2026-12-27 alineó 005 con ellos; falta revisar/aprobar todo 005. Conserva la integración de 004 aprobada del 2026-12-09 y la autoridad financiera de 007 de ADR-035. No declara implementación ni aprueba 008–010.

Un Quote es una alternativa de un proyecto, con ítems copiados del catálogo o libres. El borrador se edita; al emitir se conserva QuoteDocument con PDF/snapshot/cliente/moneda/fechas propios. Duplicar enviado/vencido/descartado/cancelado/invalidado (también borrador) copia todos los ítems, descuento, IVA, condiciones y textos a otro borrador editable con número/fechas propios y moneda vigente del proyecto. Si difiere la moneda, precios sin conversión y aviso de revisión como 004. El original queda intacto; corregir enviado = duplicar → editar → enviar. No se retira automáticamente el original. Estados previstos draft/sent/approved/discarded/expired/cancelled; expired se calcula y la invalidación por moneda es una propiedad irreversible separada. P-3 B limita cantidad/medidas a dos decimales y 50 ítems; descuento siempre antes de IVA y redondeo por ítem exacto sin float. Condiciones estructuradas de pago de 005 precargan, pero no crean cuotas antes de aprobar ni interpretan texto libre de 002.

La tabla de efectos conserva su regla aprobada: aprobar genera solo +total en cuenta corriente customer, ninguna caja ni costo. Duplicar, generar PDF, enviar, descartar, cancelar o revocar enlace no mueve ninguno de los tres libros. La aprobación es una única `Operation` de 006 con dueño quote y tipo quote_approval, que 007 crea con el mandato de quote junto con la fuente approved_quote y la entrada del cliente; QuoteApproval comercial de 005 y plan opcional de 004 se confirman en la misma db.Tx. 004 lee el monto de esa fuente (ApplyQuoteApprovalInTx), sin segunda autoridad financiera. Espera 006/007 y 004 fases 7/8 reales. Un proyecto dado de alta en curso ya tiene fuente base: en el diseño propuesto no se aprueba un presupuesto encima (pregunta PA-1 de la spec). No se aprueba ahora para crear deuda después.

Anular aprobación se pide solo desde la ruta propia de presupuestos (la anulación común de 006 la rechaza), exige ausencia de cobros y ajustes vigentes bajo el lock del proyecto y anula la operación completa por su tombstone; devuelve sent/expired con causa/historia. Un cobro mal imputado se corrige anulándolo y recargándolo a cuenta o en otro proyecto («anular y recargar»; no hay reimputación). Cobro original compensado por rechazo de 010 sigue vigente y bloquea; no basta cobrado neto cero. P-4 A decide retirar plan conservando versiones y bloquear ajustes vigentes; requiere delta técnico de 004 F 8 (retiro del plan) aprobado antes de implementación. No reactiva alternativas descartadas ni enlaces revocados, no altera costos ni caja y no desanula movimientos. Una nueva aprobación es otra operación. Ante una respuesta perdida, cada comando de presupuestos se reconcilia esperando el proyecto, nunca el presupuesto que acaba de crear.

Primer envío fija históricamente el cliente aunque luego venza/se descarte/cancele. Cliente erróneo exige cancelar/anular con causa, archivar y crear otro proyecto. Cambio de moneda de 004 permitido recodifica borradores sin convertir precios, invalida sent/expired y revoca enlaces en la misma tx que moneda/historial/auditoría; ida y vuelta no rehabilita. Documento histórico se conserva. HasCommittedLinks incluye fuentes/hechos originales aun anulados y todas las versiones de cuotas aun retiradas.

QuoteLink solo entrega bytes del documento por una capacidad secreta verificable y revocable; no acepta aprobación pública. Admin puede revocar aun archivado; no recupera archivos ya descargados. P-5 A decide WhatsApp/mailto con enlace y descarga para adjuntar manualmente: no prueban entrega ni adjuntan automáticamente PDF. Está confirmado que Operador no aprueba; el resto de la matriz sigue propuesto en ADR-041. Ambos roles ven precios comerciales sin costos/margen/caja o finanzas sensibles al Operador. El delta de spec/contrato/authz de 001 queda pendiente para implementar el diseño aprobado; 001 no se modifica aquí.
