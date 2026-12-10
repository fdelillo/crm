# Glosario

Términos del negocio (usados en specs e interfaz) y su nombre en el código.

| Término (ES) | Código (EN) | Definición |
|--------------|-------------|------------|
| Empresa | `Tenant` | Organización que usa el sistema. Sus datos están aislados de otras empresas. |
| Usuario | `User` | Persona que inicia sesión. Pertenece a una empresa con un rol. |
| Rol | `Role` | `admin` (Administrador) u `operator` (Operador). |
| Invitación | `Invitation` | Enlace de un solo uso, válido 7 días, para que un usuario invitado defina su contraseña. |
| Sesión | `Session` | Acceso iniciado desde un dispositivo; vence tras 24 h sin uso o 7 días, y se cierra al salir, al desactivar el usuario o al cambiar la contraseña. |
| Token de un solo uso | `UserToken` | Secreto enviado por email para verificar el email, restablecer la contraseña o aceptar una invitación. |
| Permiso | `Permission` | Capacidad concreta de la matriz de permisos de la spec 001 (FR-007), p. ej. `settings.manage`. |
| Plantilla de rubro | `IndustryTemplate` | Configuración inicial precargada (etapas, categorías, nombres, catálogo). |
| Configuración de la empresa | `TenantSettings` | Nombres personalizados y valores por defecto de los presupuestos de una empresa. |
| Nombre personalizado | `EntityLabel` | Singular, plural y género con que la empresa llama a Proyecto, Cliente o Presupuesto (ej. "Obra", "Obras", femenino). |
| Condiciones comerciales por defecto | `QuoteDefaults` | Texto libre y validez en días que se proponen al crear un presupuesto. |
| Archivar | `Archive` | Dejar de ofrecer una categoría, un ítem de catálogo o un tercero sin borrarlo; se puede restaurar. |
| Tercero | `Party` | Persona o empresa con la que se opera. Puede tener uno o más roles. |
| Agenda | `PartiesPage` (pantalla `/parties`) | Lista de los terceros de la empresa; se busca por nombre, teléfono, email o documento y se filtra por rol. El término no aparece en la URL de la SPA (ADR-033). |
| Alta de tercero | `PartyNewPage` (pantalla `/parties/new`) | Formulario para crear un tercero y sus roles, con aviso no bloqueante de posibles duplicados. |
| Ficha | `PartyPage` (pantalla `/parties/{partyId}`) | Pantalla de un tercero con sus datos, teléfonos ("Llamar", "WhatsApp") y roles; permite archivar o restaurar. Desde 004 y 007 suma proyectos y saldos. |
| Edición de tercero | `PartyEditPage` (pantalla `/parties/{partyId}/edit`) | Formulario para corregir los datos de contacto de un tercero; los roles se cambian en la ficha. |
| Cliente | `Customer` (rol de `Party`) | Tercero al que se le hacen proyectos. |
| Proveedor | `Supplier` (rol de `Party`) | Tercero al que se le compra. |
| Empleado | `Employee` (rol de `Party`) | Tercero que trabaja para la empresa. |
| Socio | `Partner` (rol de `Party`) | Dueño de la empresa que aporta o retira dinero. |
| Rol de tercero | `PartyRole` | Cliente, proveedor, empleado o socio que cumple un tercero. Se quita y se vuelve a asignar sin perder su historia; un tercero tiene siempre al menos uno. |
| Tipo de tercero | `PartyKind` | Persona o empresa. |
| Documento | `TaxID` | CUIT, CUIL o DNI de un tercero, guardado solo con sus números. |
| Teléfono principal | `PartyPhone` (posición 1) | El primero de los teléfonos de un tercero; el que se usa para WhatsApp. |
| Posible duplicado | `PossibleDuplicate` | Otro tercero con el mismo teléfono (últimos 8 números, o el número completo si tiene menos), email o documento. `PossibleDuplicatesNotice` lo muestra en el alta y la edición; se avisa, no impide guardar. |
| Dato de referencia del empleado | `ReferencePay` | Importe, moneda y período (hora, día, semana, quincena o mes) acordados con un empleado, como ayuda para cargar cargos. No genera movimientos. |
| Proyecto | `Project` | Trabajo para un cliente (ej. "Aberturas casa Pérez"). El nombre es configurable ("Obra", "Trabajo"). |
| Etapa | `Stage` | Estado de un proyecto dentro del pipeline configurable de la empresa. |
| Etapa inicial | — | La primera etapa del pipeline; siempre abierta. Los proyectos nuevos empiezan ahí. |
| Etapa de cierre | — | Etapa de tipo *ganado* o *perdido*; un proyecto en ella está cerrado. |
| Presupuesto | `Quote` | Propuesta económica de un proyecto. Un proyecto puede tener varias versiones. |
| Ítem de presupuesto | `QuoteItem` | Línea del presupuesto: descripción, medidas, cantidad y precio. |
| Catálogo | `CatalogItem` | Producto o servicio reutilizable con precio de referencia. |
| Categoría | `Category` | Clasificación de un ingreso o egreso (ej. "Vidrios", "Flete", "Alquiler"). |
| Categoría de sistema | `SystemCategory` (`Category` con `system_key`) | Categoría que usan las operaciones automáticas (ej. "Cobros de clientes"); se puede renombrar, no archivar. |
| Cuenta de dinero | `MoneyAccount` | Lugar donde está el dinero: caja efectivo, banco, billetera virtual. Tiene una sola moneda. |
| Movimiento de caja | `CashMovement` | Entrada o salida de dinero de una cuenta de dinero. |
| Transferencia | `Transfer` | Paso de dinero entre dos cuentas de dinero propias, incluso de distinta moneda. |
| Cuenta corriente | `PartyLedger` | Registro de lo que un tercero nos debe o le debemos, por rol y moneda. |
| Movimiento de cuenta corriente | `LedgerEntry` | Registro que modifica el saldo de una cuenta corriente. |
| Cobro | `CustomerReceipt` | Dinero que recibimos de un cliente. |
| Compra | `Purchase` | Comprobante de un proveedor que genera deuda a pagar. |
| Pago | `Payment` | Dinero que entregamos a un proveedor o empleado. |
| Cargo a empleado | `EmployeeCharge` | Monto devengado a favor del empleado (sueldo, jornales, horas). |
| Aporte | `Contribution` | Dinero que un socio pone en la empresa. |
| Retiro | `Withdrawal` | Dinero que un socio saca de la empresa. |
| Gasto directo | `DirectExpense` | Egreso sin tercero con cuenta corriente (ej. combustible, impuestos). |
| Ajuste de proyecto | `ProjectAdjustment` | Adicional o bonificación sobre el monto aprobado de un proyecto. |
| Imputación de costo | `CostAllocation` | Asignación total o parcial de un costo a uno o más proyectos. |
| Importe equivalente | `CounterAmount` | En una operación entre dos monedas, el importe en la otra moneda informado por el usuario (ej. los USD que cancela un cobro en ARS). |
| Equivalente de referencia | `ReferenceAmount` | Monto del proyecto expresado en la otra moneda al aprobarlo. Solo informativo. |
| Tipo de cambio implícito | — | Cociente entre los dos importes de una operación. Se muestra como ayuda y **no se guarda**. |
| Moneda base | `BaseCurrency` | Moneda principal de la empresa, usada para reportes consolidados. |
| Cheque | `Check` | Cheque físico o e-cheq, de terceros (recibido) o propio (emitido). |
| Cartera de cheques | `CheckPortfolio` (tipo de `MoneyAccount`) | Cheques de terceros en poder de la empresa. |
| Cheques propios a debitar | `IssuedChecksAccount` (tipo de `MoneyAccount`) | Cheques emitidos que el banco todavía no debitó. |
| Endoso | `Endorsement` | Entrega de un cheque de terceros a un proveedor como pago. |
| Rechazo | `CheckBounce` | Cheque no pagado por el banco. Revierte sus efectos con una operación nueva (no es una anulación). |
| Plan de cobros | `PaymentSchedule` | Cuotas acordadas con el cliente (fecha e importe), conservadas por versión al reemplazar o retirar. Opcional; no cambia la deuda. |
| Cuota | `PaymentScheduleItem` | Una línea del plan de cobros. |
| Proyecto en curso | `OngoingProject` (alta de `Project`) | Proyecto cargado al migrar, con monto acordado y cobrado previo, sin presupuesto. |
| Anulación | `Void` | Invalidación de un movimiento, con motivo. Revierte sus efectos sin borrarlo. |
| Extracto bancario | `BankStatement` | Archivo CSV/Excel con movimientos exportado del banco. |
| Conciliación | `Reconciliation` | Vinculación de una línea de extracto con un movimiento del sistema. |
| Adjunto | `Attachment` | Archivo (foto, plano, PDF) asociado a un proyecto. |
| Nota | `Note` | Comentario en la bitácora de un proyecto. |
| Auditoría | `AuditLog` | Registro de quién hizo qué y cuándo. |
| Mensaje saliente | `OutboxMessage` | Email pendiente de envío, guardado junto con la operación que lo originó. |

## Convención de signos en cuentas corrientes

- **Saldo positivo**: el tercero **nos debe** (deudor). Ej. cliente con saldo pendiente.
- **Saldo negativo**: **le debemos** al tercero (acreedor). Ej. proveedor con compras impagas.

En la interfaz nunca se muestran signos: se usan las leyendas "Te debe" y "Le debés".

## Términos de 004

Términos aprobados con spec y plan de Proyectos el 2026-12-09 (P-1…P-6 A y precisiones de cliente/moneda y versiones). StageUsage y RoleUsage amplían 002/003 según ADR-034; no implican implementación.

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Número de proyecto | `ProjectNumber` | Correlativo por empresa, mostrado P-0001; independiente del UUID público y sin reutilizar números confirmados. |
| Revisión de proyecto | `ProjectRevision` | Versión entera del agregado; una edición con versión vieja se rechaza para no sobrescribir otro cambio. |
| Capacidades del proyecto | `ProjectCapabilities` | Disponibilidad efectiva de resumen, lectura de ajustes (adjustment_history), creación de ajustes (adjustments), cuotas y costos según módulos instalados y permisos; falta de capacidad no equivale a importe cero. |
| Historial de etapas | `StageChange` | Evento inmutable con etapa de origen/destino, sus nombres/tipos al momento del cambio, autor y fecha. |
| Proyecto cerrado | `ClosedProject` | Proyecto cuya etapa actual es ganada o perdida; cerrar no anula deuda, cobros ni costos y se puede reabrir según P-2. |
| Proyecto archivado | `ArchivedProject` | Trabajo retirado de listas habituales, conservando etapa e historia financiera/operativa; independiente de que esté abierto o cerrado. |
| Atraso de entrega | `DeliveryOverdue` | Fecha estimada anterior al día de la empresa, solo para proyectos abiertos no archivados; derivado al consultar. |
| Operación inicial de proyecto | `OpeningOperation` | Hecho de 007 coordinado por el alta en curso de 004: aumenta deuda por monto acordado y la reduce por cobrado previo; no mueve caja ni crea presupuesto ficticio. |
| Resumen financiero del proyecto | `FinanceSnapshot` | Monto, cobrado neto y saldo en la moneda del proyecto, derivados de hechos vigentes en una misma transacción; separado de costos. |
| Aprobación con cuotas | `QuoteApprovalInput` / `ApplyQuoteApprovalInTx` | Frontera de 004 que consume 005 dentro de la misma transacción que presupuesto/deuda; valida fuente, guarda plan opcional y cambia revisión. Requiere fase 8 de 004 antes de activar aprobación 005. |
| Detalle comercial de ajustes | `Adjustment` | Concepto, importe, fecha, autor, estado y motivo de anulación comercial. Según P-6 A lo lee Operador con balances.view; crear/anular sigue reservado a Administrador. El texto escrito se comparte; no hay clasificación automática de datos sensibles. |
| Historial de moneda | `ProjectCurrencyChange` | Cambio efectivo de moneda anterior/nueva, autor, UTC y motivo; interno a la empresa, sin conversión ni reescritura de movimientos. |
| Versión de plan de cobros | `ScheduleVersion` | Acuerdo original con base/cuotas/autor/fecha, conservado al reemplazar o retirar con quién/cuándo lo cerró; solo vigente calcula cobertura/proyección. |
| Cobertura de cuota | `ScheduleCoverage` | Parte de una cuota cubierta por el cobrado neto del proyecto, aplicada por fecha y posición; se recalcula, no es otro movimiento. |
| Proyección de cobros | `CollectionProjection` | Distribución temporal del saldo real pendiente usando cuotas, entrega o mes actual; nunca supera ese saldo ni crea deuda. |
| Centésimas de porcentaje | `BasisPoints` | Porcentaje como entero: 5.000 representa 50 %. Se materializa a centavos al guardar cuotas, sin punto flotante. |
| Solicitud de comando | `CommandRequestID` | UUID del cliente para reconocer un reenvío del mismo comando y evitar duplicados; diferente del id técnico de logs y nunca autorización. |
| Limpieza pendiente de adjunto | `AttachmentCleanupPending` | Referencia ya retirada pero borrado físico S3 todavía no confirmado; no vuelve a permitir acceso normal. |

En 004, `PaymentSchedule` es un acuerdo informativo versionado y con historia de cuotas original, no cuenta corriente; `ProjectAdjustment` y `OpeningOperation` son operaciones financieras inmutables del libro de 007, coordinadas sin crear un segundo saldo en `Project`. Los adjuntos operativos son compartidos con ambos roles; los comprobantes financieros conservan la protección del módulo propietario.


## Términos de UI de 004 (propuestos)

Diseño frontend de [ui.md de 004](../specs/004-proyectos/ui.md), 2026-12-10, pendiente de aprobación. No cambia los términos de dominio aprobados ni decide P-F1 a P-F4; las recomendaciones se usan como supuestos. Proyecto/Cliente/Presupuesto visibles usan nombres y género configurados por 002 (ADR-030).

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Tablero de proyectos | `ProjectBoard` (S-24, `/projects`) | Vista de los trabajos por etapas configuradas, con páginas independientes y sin arrastre obligatorio. No es otro estado del proyecto ni un listado completo descargado de la empresa. |
| Lista de proyectos | `ProjectsPage` (S-24, `view=list`) | Vista única de los mismos trabajos/filtros con búsqueda y paginación. El término personal de búsqueda vive en history.state, fuera de la URL SPA (ADR-033). |
| Tarjeta de proyecto | `ProjectCard` | Resumen operativo con número, nombre, cliente, etapa y entrega; sin monto/costos, que el contrato de lista no incluye. La forma de mostrar dirección queda en P-F3. |
| Etapa del tablero en celular | `mobileStageId` | Selección de presentación para recorrer una etapa por vez (supuesto P-F2); distinta del filtro compartible stage_id. No cambia URL ni filtros al adaptar el ancho. |
| Trabajos cargados | `LoadedProjects` | Cantidad de tarjetas distintas recibidas en las páginas visibles de una lista/etapa. No es el total de proyectos; has_more indica si pueden pedirse otros. |
| Ficha de proyecto | `ProjectPage` (S-26, `/projects/{projectId}`) | Datos, etapa, historias, notas y archivos de un trabajo. Las secciones financieras solo se consultan con capacidades/permisos y dependencias reales. |
| Selector de cliente | `CustomerPicker` | Elección en el formulario de un tercero con rol cliente activo y no archivado; usa consultas de 003 y validación final del servidor, sin duplicar su alta. |
| Todavía no disponible | `CapabilityUnavailableNotice` | Mensaje de una función no activada para ese proyecto y permiso. No representa cero conocido ni una falla transitoria de un proveedor instalado. |
| Resultado de envío incierto | `UncertainCommandOutcome` | El navegador no pudo confirmar si se guardó. Se conserva la solicitud/cuerpo o archivo en memoria para reenvío idéntico cuando el contrato lo admite; no equivale a rollback. |
| Actualizar datos para revisar | `ReloadForReview` | Acción tras conflicto o datos desactualizados que relee el estado autorizado sin sobrescribir automáticamente el borrador ni reenviar la operación. |
| Solo consulta del proyecto | `ReadOnlyProject` | Presentación de un proyecto archivado: conserva historias y lectura; no recibe nuevas ediciones/notas/archivos/ajustes/planes. Retirar adjuntos y anulación de apertura mantienen las excepciones aprobadas de 004. |
| Acuerdo anterior de cuotas | `ScheduleVersionView` | Vista de solo lectura de las cuotas originales y autor/fechas de su versión, incluido quién/cuándo la reemplazó o retiró. No aplica cobertura histórica con cobros actuales. |
| Saldo a favor del proyecto | `ProjectCreditBalance` | Presentación de un balance conocido negativo: muestra su magnitud con leyenda y moneda, preservando el valor firmado canónico; no se recorta a cero. |

La navegación muestra el plural configurado de Proyecto (por defecto “Proyectos”); “Tablero” y “Lista” nombran vistas. Cerrar describe una etapa ganada/perdida y no cancela deuda; archivar describe retiro de listas y no reemplaza cancelación/anulación con motivo en el módulo propietario.
