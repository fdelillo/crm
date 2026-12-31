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
| Archivar | `Archive` | Dejar de ofrecer una categoría, un ítem de catálogo, un tercero o un proyecto sin borrarlo; se puede restaurar según las condiciones del recurso. |
| Tercero | `Party` | Persona o empresa con la que se opera. Puede tener uno o más roles. |
| Agenda | `PartiesPage` (pantalla `/parties`) | Lista de los terceros de la empresa; se busca por nombre, teléfono, email o documento y se filtra por rol. El término no aparece en la URL de la SPA (ADR-033). |
| Alta de tercero | `PartyNewPage` (pantalla `/parties/new`) | Formulario para crear un tercero y sus roles, con aviso no bloqueante de posibles duplicados. |
| Ficha | `PartyPage` (pantalla `/parties/{partyId}`) | Pantalla de un tercero con sus datos, teléfonos ("Llamar", "WhatsApp") y roles; permite archivar o restaurar. La sección de proyectos del cliente está implementada por 004 mediante `ProjectSummaryList`; los saldos siguen dependiendo de 007. |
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

Términos aprobados con spec y plan de Proyectos el 2026-12-09 (P-1…P-6 A y precisiones de cliente/moneda y versiones). Al corte `main` `c89a1db` (2026-12-15), el núcleo operativo y las guardas `StageUsage`/`RoleUsage` de 002/003 están implementados. El contrato también nombra conceptos financieros cuyo comportamiento sigue diseñado, pendiente de las fases 7–9 y sus módulos proveedores; se indica debajo. Los nombres de campos no implican tipos o componentes independientes.

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Número de proyecto | `Project.number` (`project.Project.Number` en Go) | Correlativo por empresa, mostrado P-0001; independiente del UUID público y sin reutilizar números confirmados. No se extrajo un tipo `ProjectNumber`. |
| Revisión de proyecto | `Project.revision` / `expected_revision` (`Revision` en Go) | Versión entera del agregado; una edición con versión vieja se rechaza para no sobrescribir otro cambio. No hay un tipo independiente `ProjectRevision`. |
| Capacidades del proyecto | `ProjectCapabilities` | Disponibilidad efectiva de resumen, lectura de ajustes (adjustment_history), creación de ajustes (adjustments), cuotas y costos según módulos instalados y permisos; falta de capacidad no equivale a importe cero. |
| Historial de etapas | `StageChange` | Evento inmutable con etapa de origen/destino, sus nombres/tipos al momento del cambio, autor y fecha. |
| Proyecto cerrado | `Project.closed` (`Closed` en Go) | Proyecto cuya etapa actual es ganada o perdida; cerrar no anula deuda, cobros ni costos y se puede reabrir según P-2. Es un estado derivado, no un tipo `ClosedProject`. |
| Proyecto archivado | `Project.archived` (`Archived` en Go) | Trabajo retirado de listas habituales, conservando etapa e historia financiera/operativa; independiente de que esté abierto o cerrado. `features/projects/archive.ts` define `isReadOnly` para su presentación. |
| Atraso de entrega | `Project.delivery_overdue` (`DeliveryOverdue` en Go) | Fecha estimada anterior al día de la empresa, solo para proyectos abiertos no archivados; derivado al consultar. |
| Operación inicial de proyecto | `OpeningOperation` (diseño, F7 pendiente) | Hecho de 007 coordinado por el alta en curso de 004: aumenta deuda por monto acordado y la reduce por cobrado previo; no mueve caja ni crea presupuesto ficticio. |
| Resumen financiero del proyecto | `FinanceSnapshot` (puerto Go) / `FinanceSummary` (contrato/alias TS) | Diseño de monto, cobrado neto y saldo derivados en una lectura, separado de costos. La implementación operativa del puerto solo lleva saldo para el aviso de cierre; se compone con `UnavailableFinance` hasta entregar el libro real de 007. No hay resumen monetario completo implementado por tener el tipo o la ruta. |
| Aprobación con cuotas | `QuoteApprovalInput` / `ApplyQuoteApprovalInTx` | Frontera de 004 que consume 005 dentro de la misma transacción que presupuesto/deuda; valida fuente, guarda plan opcional y cambia revisión. Requiere fase 8 de 004 antes de activar aprobación 005. |
| Detalle comercial de ajustes | `Adjustment` | Concepto, importe, fecha, autor, estado y motivo de anulación comercial. Según P-6 A lo lee Operador con balances.view; crear/anular sigue reservado a Administrador. El texto escrito se comparte; no hay clasificación automática de datos sensibles. |
| Historial de moneda | `CurrencyChange` (alias TS y entidad Go) | Cambio efectivo de moneda anterior/nueva, autor, UTC y motivo; interno a la empresa, sin conversión ni reescritura de movimientos. Lo muestran `ProjectCurrencyHistory` y `ProjectHistoryList`; no existe un tipo frontend `ProjectCurrencyChange`. |
| Versión de plan de cobros | `ScheduleVersion` | Acuerdo original con base/cuotas/autor/fecha, conservado al reemplazar o retirar con quién/cuándo lo cerró; solo vigente calcula cobertura/proyección. |
| Cobertura de cuota | `ScheduleCoverage` | Parte de una cuota cubierta por el cobrado neto del proyecto, aplicada por fecha y posición; se recalcula, no es otro movimiento. |
| Proyección de cobros | `CollectionProjection` | Distribución temporal del saldo real pendiente usando cuotas, entrega o mes actual; nunca supera ese saldo ni crea deuda. |
| Centésimas de porcentaje | `BasisPoints` | Porcentaje como entero: 5.000 representa 50 %. Se materializa a centavos al guardar cuotas, sin punto flotante. |
| Solicitud de comando | `request_id` (`RequestID` en Go) | UUID del cliente para reconocer un reenvío del mismo comando y evitar duplicados; diferente del id técnico de logs y nunca autorización. No se extrajo un tipo `CommandRequestID`. |
| Limpieza pendiente de adjunto | `Attachment.cleanup_pending` (`CleanupPending` en Go) | Referencia ya retirada pero borrado físico S3 todavía no confirmado; no vuelve a permitir acceso normal. El Administrador puede reintentar el retiro; el barrido horario de ADR-037 también lo reintenta. |

En 004, `PaymentSchedule` es un acuerdo informativo versionado y con historia de cuotas original, no cuenta corriente; `ProjectAdjustment` y `OpeningOperation` son operaciones financieras inmutables del libro de 007, coordinadas sin crear un segundo saldo en `Project`. Los adjuntos operativos son compartidos con ambos roles; los comprobantes financieros conservan la protección del módulo propietario.

**Dependientes sin implementar**: aprobación con cuotas/`ApplyQuoteApprovalInTx`, ajustes comerciales reales, versiones/cobertura/proyección de cuotas, porcentajes y apertura financiera. Sus filas conservan el vocabulario aprobado del diseño; no acreditan F7–F9, 005–010 ni SC-001 financiero/SC-002. Fuentes operativas: `internal/project/`, `web/src/api/types.ts`, `web/src/api/generated/004.ts` y `web/src/features/projects/`; estado detallado en [tasks.md](../specs/004-proyectos/tasks.md#frontend).


## Términos de UI de 004

Diseño frontend de [ui.md de 004](../specs/004-proyectos/ui.md), aprobado por el usuario el 2026-12-10 con P-F1 a P-F4 en la opción A. Núcleo operativo implementado al corte `main` `c89a1db` (2026-12-15), con recorrido completo del Operador sin acreditar, y verificación manual/física de F603/F604 pendiente. No cambia los términos de dominio aprobados. Proyecto/Cliente/Presupuesto visibles usan nombres y género configurados por 002 (ADR-030). Las rutas y símbolos siguientes existen salvo donde se indica diseño dependiente; los archivos de componentes se enumeran en ui.md §16.

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Tablero de proyectos | `ProjectBoard` (S-24, `/projects`) | Vista de los trabajos por etapas configuradas, con páginas independientes y sin arrastre obligatorio. No es otro estado del proyecto ni un listado completo descargado de la empresa. |
| Lista de proyectos | `ProjectsPage` (S-24, `view=list`) | Vista única de los mismos trabajos/filtros con búsqueda y paginación. El término personal de búsqueda vive en history.state, fuera de la URL SPA (ADR-033). |
| Alta de proyecto | `ProjectNewPage` (S-25, `/projects/new`) | Formulario normal en una pantalla, con `ProjectForm` y `CustomerPicker`; crea el trabajo en la etapa inicial. El alta en curso S-28 sigue pendiente. |
| Tarjeta de proyecto | `ProjectCard` | Resumen operativo con número, nombre, cliente, etapa y entrega; sin monto/costos, que el contrato de lista no incluye. La dirección se despliega al tocar “Ver dirección” (P-F3 A aprobada). |
| Etapa del tablero en celular | `mobileStageId` | Selección de presentación para recorrer una etapa por vez (P-F2 A aprobada); distinta del filtro compartible stage_id. No cambia URL ni filtros al adaptar el ancho. |
| Trabajos cargados | `flattenProjects` / cantidad de filas visibles | Cantidad de tarjetas distintas recibidas en las páginas visibles de una lista/etapa. No es el total de proyectos; has_more indica si pueden pedirse otros. `LoadedProjects` no es un componente o tipo extraído. |
| Ficha de proyecto | `ProjectPage` (S-26, `/projects/{projectId}`) | Datos, etapa, historias, notas y archivos de un trabajo. Las secciones financieras solo se consultan con capacidades/permisos y dependencias reales. |
| Edición de proyecto | `ProjectEditPage` (S-27, `/projects/{projectId}/edit`) | Corrección de datos mediante `ProjectForm`, con revisión y confirmación/motivo para moneda; un conflicto conserva el borrador y permite revisar lo guardado. |
| Cambiar etapa | `ProjectStageChanger` / `ProjectStageDialog` (C-21) | Contenedor y diálogo separado que reciben etapas reales, avisan antes de cerrar y preservan el foco según origen. No es mover una etapa del pipeline. |
| Historial de proyecto | `ProjectStageHistory` / `ProjectCurrencyHistory` y `ProjectHistoryList` (C-22) | Contenedores de historias independientes de etapas y moneda; comparten presentación. No se extrajo un componente exportado `ProjectHistory`. |
| Notas del proyecto | `ProjectNotes` (C-23) / `ProjectNoteItem` | Contenedor y vista homónimos con nota append-only; cada fila memoizada conserva autor, fecha, texto y foco de paginación. |
| Archivos del proyecto | `ProjectAttachments` (C-24) | Contenedor y vista homónimos para metadata/subida/apertura/retiro de originales privados; los bytes se leen por acción explícita. |
| Archivo/restauración de proyecto | `ProjectArchiveTrigger`, `ProjectArchiveDialog`, `ProjectArchivedNotice`, `ProjectArchiveFailure` (C-25) | Símbolos de `features/projects/components/ProjectArchiveActions.tsx`, orquestados por `useProjectArchive` y `ProjectPage`. No existe un componente llamado `ProjectArchiveActions`. |
| Selector de cliente | `CustomerPicker` | Elección en el formulario de un tercero con rol cliente activo y no archivado; usa consultas de 003 y validación final del servidor, sin duplicar su alta. |
| Todavía no disponible | Aviso inline de `ProjectPage` | Mensaje de una función no activada para ese proyecto y permiso. No representa cero conocido ni una falla transitoria de un proveedor instalado. No se extrajo `CapabilityUnavailableNotice`; C-26…C-29 siguen pendientes. |
| Resultado de envío incierto | Estado de comando incierto; `isUncertainWrite` en `archive.ts` | El navegador no pudo confirmar si se guardó. Se conserva la solicitud/cuerpo o archivo en memoria para reenvío idéntico cuando el contrato lo admite; no equivale a rollback. `UncertainCommandOutcome` es el nombre conceptual del diseño, sin tipo independiente. |
| Actualizar datos para revisar | Acción de recarga; `ProjectEditReview` en edición | Acción tras conflicto o datos desactualizados que relee el estado autorizado sin sobrescribir automáticamente el borrador ni reenviar la operación. No se extrajo `ReloadForReview`. |
| Solo consulta del proyecto | `isReadOnly` (`features/projects/archive.ts`) | Presentación de un proyecto archivado: conserva historias y lectura; no recibe nuevas ediciones/notas/archivos. Retirar adjuntos sigue permitido. La restricción de ajustes/planes y excepción de anulación de apertura se activarán con las fases financieras. |
| Acuerdo anterior de cuotas | `ScheduleVersionView` (diseño, F8 pendiente) | Vista de solo lectura de las cuotas originales y autor/fechas de su versión, incluido quién/cuándo la reemplazó o retiró. No aplica cobertura histórica con cobros actuales. |
| Saldo a favor del proyecto | `ProjectCreditBalance` (concepto de diseño, F7 pendiente) | Presentación de un balance conocido negativo: muestra su magnitud con leyenda y moneda, preservando el valor firmado canónico; no se recorta a cero. No hay componente con ese nombre implementado. |

La navegación muestra el plural configurado de Proyecto (por defecto “Proyectos”); “Tablero” y “Lista” nombran vistas. Cerrar describe una etapa ganada/perdida y no cancela deuda; archivar describe retiro de listas y no reemplaza cancelación/anulación con motivo en el módulo propietario.

## Términos de caja (006)

P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006. Diseño aprobado el
2026-12-19, sin implementación ni cambio a autoridad de 007 (ADR-035).

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Bloqueo de caja de la empresa (detalle técnico) | `CashBook` | Fila estable sin saldo ni revisión; escritores NO KEY UPDATE y lectores SHARE coordinan cálculos de caja. No nombra la lista de movimientos del negocio. |
| Apertura de cuenta | `CashOpening` | Saldo inicial firmado con fecha; hecho inmutable que se corrige anulando y registrando otra apertura. |
| Anulación de operación | `OperationVoid` | Evidencia única de motivo/autor/UTC que excluye todos los efectos de una acción, sin editar movimientos. |
| Comando de operación | `OperationCommand` | Identidad request/actor/huella y recibo mínimo estable; recuperar no vuelve a mover dinero ni revela saldo a Operador. |
| Imputación de gasto directo | `CashCostAllocation` | Costo original de una salida directa en su moneda, por proyecto; pagar una deuda no lo repite. |
| Arqueo | `CashCount` | Constancia del contado frente al saldo a hoy local, excluyendo movimientos de mañana; confirma mismo día/revisión y genera ajuste si la diferencia no es cero. |
| Revisión de actividad | `ActivityRevision` | Versión de historia monetaria por cuenta; cambia con alta/anulación e invalida preview de arqueo. |
| Comprobante financiero de caja | `CashAttachment` | Evidencia privada posterior a la operación; fallo de archivo no vuelve a cargar dinero. |
| Opciones de cuenta para cobrar | `MoneyAccountOption` | Id/nombre/tipo regular/moneda de cuenta activa, accesible con customer_receipts.create sin saldo, actividad o historia. |

Operación común no significa libro único: caja es de 006, cuenta corriente y finanzas de proyecto de 007, costo del hecho que lo origina. Ambos importes entre monedas se conservan; ninguna tasa se guarda.

### Ciclo de vida y señales para reportes

Una cuenta regular se crea con una apertura explícita firmada y fechada; un saldo de
cero conserva la fecha como piso, pero no crea movimiento. La Caja efectivo sembrada
empieza en cero sin fecha de apertura. La apertura vigente es inmutable: se corrige
anulándola y registrando otra. El tipo y la moneda quedan fijos después de que hubo
movimientos o una apertura explícita, incluso si esos hechos luego se anulan. Una
cuenta puede archivarse solo en cero; al anular una operación que deja saldo en una
cuenta archivada, se restaura en la misma transacción. Los saldos negativos se
permiten y el recibo del comando devuelve `negative_balance`; restaurar una cuenta
archivada añade `account_restored`. Son avisos del resultado, no errores ni importes.

`CashMovement.classification` identifica el origen de cada movimiento y es la
clasificación estable que deben consumir los reportes de 009; no se infiere del texto
de la categoría. Los valores habilitados por 006 son:

| Clasificación | Operación | Efecto |
|---|---|---|
| `opening` | Apertura de cuenta | Entrada o salida según el signo inicial; no tiene categoría. |
| `direct_income` | Ingreso directo | Entrada con categoría de ingreso. |
| `direct_expense` | Gasto directo | Salida con categoría de egreso; puede tener imputaciones de costo. |
| `internal_transfer` | Transferencia | Salida de origen y entrada a destino; sin categoría. |
| `cash_count` | Ajuste de arqueo | Entrada o salida según la diferencia; usa la categoría de arqueo de su sentido y no crea costo. |

Los movimientos anulados permanecen visibles en el historial con su clasificación,
pero aportan cero al saldo y a las sumas de actividad vigente. Las clasificaciones
futuras de 007 se habilitan solo desde ese módulo y se distinguen de las cinco
anteriores.

## Términos de cuentas corrientes (007)

Producto registrado el 2026-12-18: P-1 B, P-2…P-9 A e I-1 A. Diseño y ADR-045…047
aprobados el 2026-12-19, sin implementación; no aprueba los deltas de 004/005/009/003/001
ni los cheques de 010.

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Libro por rol/moneda | `PartyLedger` | Un registro estable por tercero, rol y moneda; saldo derivado, incluso tras quitar/reactivar rol. |
| Apertura residual | `PartyOpening` | Saldo inicial general solo de cliente/proveedor, no representado por proyectos/compras históricos; sin caja/costo, no cero, confirmado residual y uno vigente por libro. Se corrige anulando y registrando otro. Empleado/socio parte de cero y no admite apertura para migrar adelantos/aportes previos (P-1 B). En proveedor, la acreedora es una deuda aplicable y la deudora un crédito aplicable. |
| Parte del medio de pago | `SettlementPart` | Importe original de caja y cuánto cancela en moneda del libro; varias partes pertenecen a una operación, sin tasa guardada. |
| Importe cancelado | `SettlementAmount` | Parte de un cobro/pago en moneda de CC; no conversión automática del importe movido en caja. |
| Pago a proveedor | `SupplierPayment` | Salida de caja y reducción de deuda de rol proveedor; sin costo nuevo. |
| Aplicación a deuda | `PaymentApplication` | Parte de un crédito del proveedor (pago o apertura deudora) asignada a una deuda (compra o apertura acreedora) de misma moneda, conservada; computa si origen, destino y la operación que la creó siguen vigentes. |
| Aplicación de saldo a favor | `SupplierCreditApplication` | Acción explícita que aplica crédito disponible del proveedor a deudas pendientes; solo crea aplicaciones, sin caja, entradas ni costo, y se anula completa. No cambia el saldo (I-1 A). |
| Pendiente de compra | `Purchase.pending` | Total menos aplicaciones vigentes; no saldo mutable ni antigüedad del vencimiento. |
| Crédito disponible | `AvailableCredit` | Parte de pagos y apertura deudora del proveedor no aplicada a deudas vigentes; con el pendiente cumple crédito − pendiente = saldo. |
| A cuenta | `OnAccount` | Saldo sin asignación a proyecto/compra; no cubre cuotas ni futuras compras automáticamente: en proveedor se aplica con la acción de saldo a favor. |
| Adelanto de empleado | `EmployeeAdvance` | Saldo positivo de rol empleado originado en pago mayor que deuda; no liquidación ni cargo automático. |
| Fuente financiera de proyecto | `ProjectFinancialSource` | Base ongoing o approved_quote del libro 007, una vigente por proyecto; no copia de saldo en Project. |
| Guarda de aprobación | `ApprovalGuard` | Fuente y existencia de cobros/ajustes vigentes bajo Project lock; neto cero no prueba ausencia de cobros y los anulados no bloquean. |
| Estado de apertura en curso | `OpeningState` | never_opened/active/voided; puerto para Restore 004, no inferido de balance 0. |
| Coordinador completo | `Operation.owner` | Módulo que confirma/anula toda acción: ledger para propios, project para ongoing/ajuste, quote para aprobación; cada uno con una sola ruta de anulación. Catálogo definido en 006. |
| Imputación de costo de libro | `LedgerCostAllocation` | Costo original de compra/cargo en su moneda, distinto del gasto directo de 006 y nunca del pago. |
| Comprobante privado de operación | `CashAttachment` (slot de 006) | Evidencia Admin posterior a operación confirmada, un slot vigente e historia retirada; 007 lo usa mediante delta a 006, sin tabla propia. No adjunto operativo compartido. |
| Resumen descargable | `StatementSnapshot` | Foto autorizada por rol/moneda materializada antes de render PDF; no documento fiscal ni enlace público. |

La presentación de saldo cero elegida es «Saldado»; positivo «Te debe», negativo
«Le debés». Socio muestra aportado/retirado/neto por moneda desde cero, sin campo de
apertura anterior. P-5 A conserva cargos/pagos/adelantos y aportes/retiros reales,
incluidos excedentes; P-1 B solo restringe saldo inicial general. A cuenta y
adelanto son situaciones del mismo libro, no cuentas nuevas.


## Términos propuestos de 005 — pendientes de aprobación

Esta sección describe el diseño propuesto con respuestas del 2026-12-17: P-1 B, P-2 A, P-3 B, P-4 A y P-5 A están decididas. 006/007 se aprobaron el 2026-12-19 y la revisión del 2026-12-27 alineó 005 con ellos; 005 y ADR-038–041 siguen pendientes de aprobación. No declara implementación ni reemplaza términos aprobados de 004, 006 o 007.

| Término (ES) | Código (EN) | Definición propuesta |
|---|---|---|
| Documento emitido | QuoteDocument | Snapshot comercial y PDF inmutables de una emisión; permanece tras retiro o cambio de moneda. |
| Duplicar presupuesto | DuplicateQuote | Copiar borrador/enviado/vencido/descartado/cancelado/invalidado a un borrador nuevo editable, con todos los ítems, descuento, IVA, condiciones y textos. Número y fechas propios, moneda vigente; si difiere, precios sin convertir con aviso de revisión como 004. Original intacto. Corregir enviado = duplicar → editar → enviar. |
| Enlace compartido | QuoteLink | Capacidad de lectura exclusiva del PDF, sin sesión y revocable por Admin; no permite aceptación online. |
| Condiciones de pago | QuotePaymentTerm | Porcentaje y regla de fecha propios de 005 para precargar cuotas al aprobar; diferentes de terms libre de 002. |
| Aprobación de presupuesto | QuoteApproval | Identidad comercial histórica vinculada a la única operación de la aprobación y al plan opcional de 004, confirmada en una db.Tx. No es otro libro ni saldo; su vigencia deriva del tombstone de esa operación. |
| Operación de aprobación | `Operation` owner quote, kind quote_approval | Identidad común de 006 que 007 crea con el mandato de quote junto con la fuente approved_quote y la entrada +total del cliente, sin caja ni costo. Se anula entera por su `OperationVoid`, solo desde la ruta propia de 005; la ruta común de 006 la rechaza. |
| Libro para aprobar | ApprovalLedger | Puerto que 005 declara y 007 satisface: crear, guardar y anular la operación de aprobación en la tx de 005, y responder si el proyecto tiene historia comprometida. No escribe cuotas ni recibos HTTP. |
| Fuente aprobada | `ProjectFinancialSource` kind approved_quote | Fuente base de 007 con presupuesto, documento y total aprobados; una vigente por proyecto. 004 la lee del snapshot para materializar cuotas; quote no guarda otra copia del monto. |
| Retiro del plan al anular | RetireQuoteApprovalInTx (delta de 004 F 8 propuesto) | Frontera de 004 que, en la tx de la anulación y con la fuente ya no vigente, cierra el plan vigente como retirado conservando versiones y aumenta la revisión del proyecto. No existe ni está aprobada. |
| Anular y recargar | — | Única corrección de un cobro mal imputado (007 no reimputa): anular el cobro y, si corresponde, registrarlo de nuevo a cuenta o en otro proyecto. Es lo que libera la guarda de cobros vigentes de una aprobación. |
| Reconciliación por el proyecto | INV-18 de 005 (INV-20 de 007) | Ante un COMMIT incierto, comprobar el request después de tomar el Project existente que el comando bloqueó antes de escribir; nunca el presupuesto nuevo ni el contador. |
| Recibo del comando | QuoteCommandReceipt | Resultado confirmado de request/actor/contenido; replay no repite emisión/deuda/plan aunque el estado actual cambie. Es el único recibo de aprobar/anular. |
| Cancelar presupuesto | CancelQuote | Retiro correctivo con causa obligatoria; estado cancelled propuesto, no libera cliente histórico ni borra documento. |
| Descartar alternativa | DiscardQuote | Decisión comercial de no usar una propuesta, conservando historia y revocando enlace. No sustituye cancelar un error de cliente. |
| Propuesta vencida | Quote.status expired | Vista de sent después de valid_until en zona del documento; no scheduler. Admin puede confirmar aprobación por fecha, nunca por invalidación de moneda. |
| Propuesta invalidada | Quote.invalidated_at | Invalidez irreversible por cambio de moneda de 004, separada del estado; impide aprobar incluso si vuelve la moneda anterior. |
| Cantidad exacta | DecimalQuantity | Cantidad/ancho/alto/longitud con hasta 2 decimales (P-3 B): string en API, entero escalado 100 en dominio/DB, rango 1..100000000 que representa 0,01..1.000.000. No es dinero flotante ni basis_points. Máximo 50 ítems. |

Está confirmado que Operador no puede aprobar; aprobación solo Admin. El resto de la matriz de ADR-041 sigue propuesto. 001 todavía describe aprobar dentro de quotes.manage para ambos roles: el delta coordinado de spec/contrato/authz queda pendiente para implementar el diseño aprobado, sin modificar 001 aquí. Los puertos de libro de 005 ya están alineados con el diseño aprobado de 007 (§6 de su plan); cualquier diferencia que aparezca al implementar vuelve a diseño.
