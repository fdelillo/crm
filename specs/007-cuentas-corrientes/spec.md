# Spec: Cuentas corrientes (clientes, proveedores, empleados, socios)

**Rama**: `007-cuentas-corrientes`
**Creada**: 2026-09-27
**Estado**: Decisiones de producto registradas (2026-12-18); diseño backend pendiente de revisión y aprobación del conjunto
**Entrada**: La empresa necesita saber quién le debe y a quién le debe. Cada tercero
tiene una cuenta corriente por rol y moneda, alimentada por cobros, compras, pagos,
cargos a empleados, aportes y retiros de socios. Ver la
[tabla de efectos](../../docs/modelo-dominio.md#efectos-de-cada-operación).

## Clarificaciones

### Sesión 2026-09-27

- P: ¿Cómo se aplican los pagos a proveedores? → R: Automáticamente a las compras más antiguas, con opción de elegir a cuáles.
- P: ¿Cómo se carga una compra? → R: Importe total más foto o PDF del comprobante; sin detalle de ítems.
- P: ¿Se pueden usar cheques en cobros y pagos? → R: Sí, de terceros (recibir, endosar) y propios (spec 010).

### Sesión 2026-12-18 — decisiones registradas

La sesión anterior se conserva íntegra. El usuario eligió **P-1 B** y **P-2…P-9 A**,
estas últimas tal cual están escritas debajo. Cada respuesta se registra en su
pregunta; las opciones conservan el alcance evaluado. Estas decisiones autorizan
su propagación documental, pero **el diseño completo sigue pendiente de revisión y
aprobación**: no habilitan implementación ni aceptan ADR-045…047 o deltas de otros
módulos. Las opciones se agrupan por decisión completa para evitar elecciones
incompatibles.

El usuario decidió en 005 P-1 B (2026-12-17) diseñar/aprobar primero 006/007 y
volver después a aprobar 005. En 006 eligió P-1…P-6 A: caja autónoma y base común
de operación; 007 conserva su libro y la autoridad financiera de proyectos de
ADR-035, crea una sola operación caja+CC y confirma en una transacción. No se
reabre esa elección ni se aprueban por consecuencia los detalles de 007.

#### P-1 — Apertura, consulta y lenguaje del saldo

| Opción | Efecto completo |
|---|---|
| A | Un libro por tercero/rol/moneda, con cero conocido aun sin movimientos; positivo «Te debe», negativo «Le debés», cero «Saldado», sin sumar monedas ni roles. Un saldo inicial general firmado por rol/moneda, distinto de cero, fecha hasta hoy, como máximo uno vigente; corregir anulando y registrando otro. Es solo el remanente no representado por proyectos en curso, compras o cargos históricos. Se identifica expresamente como residual y se confirma esa exclusión, sin afirmar que el sistema pueda detectar duplicaciones externas. Historial por fecha de negocio/registro/id; acumulado de todo el libro aunque haya filtros; consulta a fecha usa vigencia actual, sin reconstrucción bitemporal. |
| **B — Elegida** | Apertura solo de clientes/proveedores; empleados/socios empiezan en cero. Resto A; impide migrar adelantos/aportes previos. |
| C | Sin saldo inicial general: exigir documentos/aperturas de proyecto para toda migración. Aumenta carga histórica y reduce el supuesto original. |

**Respuesta registrada (2026-12-18): B.** Saldo inicial general solo para clientes y
proveedores; empleados y socios empiezan en cero y no migran adelantos/aportes
previos mediante saldo inicial. Se conserva todo el resto de A: libro por rol/moneda,
signos y lenguaje, corrección por anulación+nueva apertura, acumulado completo y
consulta a fecha con vigencia actual.

B permite migrar el remanente de clientes/proveedores y mantiene saldos siempre
derivados. La apertura no mueve caja, no crea costo ni compras pendientes ficticias;
una cuenta de proveedor con saldo inicial acreedor puede pagarse a cuenta sin
inventar una compra para la aplicación FIFO. P-5 A sigue permitiendo cargos, pagos,
adelantos, aportes y retiros reales: parten de cero y generan sus propios efectos,
sin usar una apertura para simular migración.

#### P-2 — Cobro, a cuenta y excedentes

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Un cobro para un proyecto del cliente con fuente vigente, o sin proyecto «a cuenta» en moneda elegida. De 1 a 20 medios regulares distintos, cada uno con su importe real; si su moneda difiere, también cuánto cancela en la moneda del libro. Todos los importes cancelados suman exactamente el total del cobro. A cuenta no cubre automáticamente proyectos/cuotas. Exceder saldo de proyecto o del libro exige confirmación expresa de saldo a favor, comprobada otra vez al guardar. No se agregan reimputaciones ni devoluciones monetarias en esta entrega: error de imputación se corrige anulando y registrando otro cobro. |
| B | Solo un medio por cobro; resto A. Mixtos se difieren y un usuario debe fraccionar una acción. |
| C | Un cobro puede distribuirse entre varios proyectos y saldos a cuenta, con reasignaciones posteriores. Requiere ampliar aplicaciones, revisiones y protocolo de cheques antes de implementar. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A conserva una sola acción para medios mixtos y evita asignar dinero a un proyecto sin
decisión del usuario. «Confirmar saldo a favor» no garantiza saldo de caja ni revela
información financiera de otras clases de terceros al Operador.

#### P-3 — Compras, cargos y costos originales

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Total positivo, moneda, fecha, categoría de egreso no reservada y descripción; número de comprobante/vencimiento opcionales en compra. Hasta 100 proyectos distintos, cerrados permitidos y archivados rechazados al cargar, de cualquier moneda. Un único modo por pedido: importes o porcentajes enteros en puntos base, materializados con mitad hacia arriba por fila. Cada costo positivo, suma no supera origen; cero/exceso por redondeo se rechaza sin repartir residuo. Compra de contado y pago directo a empleado crean devengo y cancelación por igual total del libro en una sola operación, con costo solo en el devengo. |
| B | Solo importes exactos, sin porcentajes; resto A. |
| C | Un solo proyecto y misma moneda que el origen. Reduce FR-005 y el margen multimoneda de 004. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A usa las mismas reglas observables de imputación de 006. El pago de una compra/cargo
previo no crea otro costo; cambiar distribución implica anular el origen y cargarlo
de nuevo. El importe no imputado sigue siendo gasto de la empresa, sin costo de proyecto.

#### P-4 — Aplicación a compras y categoría sugerida

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Aplicación automática a compras vigentes pendientes del proveedor en la moneda del libro, por fecha de compra/registro/id, nunca por vencimiento. Solo compras con fecha no posterior al pago. Selección explícita permite importes parciales y omitir compras; suma aplicada no supera pago ni pendientes, resto queda a cuenta. Un anticipo no se aplica solo al cargar una compra futura. Al anular compra, sus aplicaciones dejan de consumir el pago y este queda a favor, sin reasignación automática a otras compras; al anular pago se reabren las compras. Categoría sugerida: si cancela una sola compra, su categoría activa; si hay varias/ninguna o está archivada, supplier_payments. El usuario puede elegir otra de egreso activa o aceptar sugerencia, resuelta al confirmar. |
| B | Aplicación siempre manual; cambia la respuesta FIFO de 2026-09-27. |
| C | Recalcular todas las aplicaciones históricas ante cada alta/anulación, incluyendo anticipos. Reduce tareas manuales pero cambia qué compra se pagó sin una decisión explícita. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A conserva evidencia estable de aplicación. La consulta previa es una sugerencia, no
reserva pendientes; un pago nuevo recalcula bajo concurrencia y una selección que ya no
cabe se rechaza íntegra. Anular no hace desaparecer el pago ni modifica su caja.

#### P-5 — Empleados y socios

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Cargo al empleado aumenta «Le debés», pago lo reduce y excedente es adelanto «Te debe», sin liquidación ni aplicaciones por jornal. ReferencePay de 003 es ayuda, nunca cargo automático. Pago directo crea cargo/pago por igual total, no es un adelanto disfrazado. Socio: aporte aumenta caja y «Le debés»; retiro reduce caja y ese saldo, pudiendo quedar «Te debe». Sin costo, utilidades, interés ni conversión automática. Cada acción monetaria acepta 1…20 medios y ambos importes originales cuando corresponda; saldo de caja negativo se permite con advertencia solo al Admin. |
| B | Impedir pagos/retiros superiores al saldo adeudado; elimina adelantos y limita retiros de la Historia 3/4. |
| C | Añadir asignación de pagos a cargos, liquidación y distribución de utilidades. Fuera del MVP declarado. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A completa las historias existentes con la misma convención de signo para los cuatro
roles y evita cálculos de nómina que el producto no ofrece.

#### P-6 — Correcciones y fuentes de proyecto

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Se entrega toda Historia 6. Cobro/pago/compra/cargo/aporte/retiro y atajos se anulan completos con motivo, sin límite de antigüedad, sin editar hechos. Compra/cargo anulados retiran sus costos; pagos previos siguen vigentes a cuenta. Apertura en curso se anula solo sin cobros, ajustes u otros efectos de proyecto posteriores vigentes; archiva el proyecto y no se restaura. Aprobar/anular presupuesto se coordina en 005: una fuente vigente, aprobación bloqueada por fuente ongoing; anulación bloqueada por existencia de cobros vigentes y ajustes vigentes, aunque cobrado neto sea cero. Costos no bloquean ni desaparecen al anular aprobación. |
| B | Entregar correcciones solo cuando estén 004/005; las operaciones propias nuevas de 007 tendrían que esperar también para ser corregibles. |
| C | Habilitar anulación parcial o deducir guardas del saldo neto. Contradice integridad/ADR-035 y no es alternativa implementable bajo la constitución vigente. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A respeta lo aprobado de 004 y la política ya decidida P-4 A de 005, sin aprobar sus
puertos provisionales. El retiro de cuotas al anular aprobación requiere delta de 004;
no se simula desde el libro. Las guardas de cheques/conciliación se aplican en la misma
confirmación y pueden rechazar una anulación hasta resolver dependencias.

#### P-7 — Comprobantes, resumen y compartir

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Un comprobante privado vigente por operación propia de 007 (foto JPEG/PNG o PDF hasta 15 MiB; imágenes hasta 12.000 por lado y 40 M píxeles), adjuntado después de guardar dinero con solicitud separada y repetible, en la misma pantalla futura. Solo Admin sube/lee/retira evidencia; nunca se usa adjunto operativo de proyecto. Recibo simple no fiscal de cobro y estado de cuenta se generan como PDF autenticado descargable, ambos roles solo para clientes; Admin para otros roles. Compartir es descargar y elegir WhatsApp desde el dispositivo: sin envío backend ni enlace público nuevo. PDF de consulta refleja una foto consistente y fecha de emisión, no se conserva como documento fiscal. |
| B | Misma evidencia privada, resumen solo en pantalla; diferir PDF y comprobante simple, reduciendo Historias 1.7/5.2. |
| C | Documento congelado, enlace público revocable y envío automático. Requiere nuevo alcance de identidad pública, retención y mensajería. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A satisface compartir sin crear otro acceso público financiero. Falla de adjunto no
revierte ni repite dinero confirmado; una operación anulada conserva su evidencia.

#### P-8 — Cheques y entrega acumulada

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | 007 entrega medios regulares mixtos y frontera transaccional para 010. Cheque de terceros/propio/endoso exige diseño, aprobación e implementación de 010, que define sus payloads y estados; antes se rechaza explícitamente el medio cheque sin confirmar ninguna parte. Con 010, los medios se publican juntos en la misma operación; rechazos son hechos nuevos, no anulaciones. No se declara completa la aceptación de cheques de 007 hasta esa integración real. |
| B | Esperar 010 para entregar cualquier cobro/pago de 007. Posterga caja+CC regular sin aumentar su exactitud. |
| C | Implementar un cheque mínimo dentro de 007. Duplica responsabilidad de 010 y congela un diseño ajeno. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A respeta el orden ya aclarado en 010 (después de 006/007). La reserva de extensión no
aprueba DDL ni contrato de cheques; nunca se ignora silenciosamente un medio desconocido.

#### P-9 — Fechas, límites y aceptación

| Opción | Efecto completo |
|---|---|
| **A — Elegida** | Día local de empresa y registro UTC; cargas comunes hasta mañana, saldos incluyen todo registrado; apertura general y en curso hasta hoy. Sin cierres. JSON hasta 64 KiB; historial 20 por defecto/100 máximo; 20 medios/100 aplicaciones explícitas/100 imputaciones. Aplicación automática puede cubrir más compras sin truncar y rechaza si su total no es representable; PDFs hasta 10.000 filas, 100 páginas o 15 MiB, exceso requiere acotar fechas y no devuelve documento truncado. API p95≤500 ms con 20.000 movimientos por empresa; PDF p95≤3 s con 1.000 filas, excluida transferencia. Son targets a medir, no resultados actuales. |
| B | Prohibir toda fecha futura; resto A. Cambia alineación con caja 006. |
| C | Sin límites explícitos ni targets. No permite verificar carga/recursos ni experiencia. |

**Respuesta registrada (2026-12-18): A**, tal cual está escrita en esta pregunta.

A acota recursos y deja historial completo paginado. SC-001 requiere conciliación
con planillas del primer cliente y SC-002 prueba móvil real; ningún lint los acredita.

## Alcance y lenguaje del diseño

Cuenta corriente expresa deuda por rol y moneda; «a cuenta» es dinero sin asignación
a un proyecto/compra, no otra cuenta. La convención interna es saldo positivo=tercero
debe, negativo=empresa debe. Socios muestran además aportado/retirado/neto por moneda;
empleados/socios parten de cero y no admiten saldo inicial general.

Incluye libro, aperturas residuales, cobros, compras/pagos, empleados, socios,
aplicaciones, costos originales, anulaciones, consultas/PDF y comprobantes bajo
P-1 B y P-2…P-9 A. Las aperturas generales son solo de clientes/proveedores.
Provee fronteras ongoing/ajustes/aprobación; sus rutas son de 004/005 y
se activan en sus fases. Fuera: nómina, stock, ítems de compra, interés, utilidades,
factura fiscal, reasignaciones/devoluciones, API bancaria, reportes 009 y UI.
Cheque real espera 010; importación 008 no genera dinero por subir un extracto.

## Escenarios de usuario y pruebas

### Historia 1: Cobrar a un cliente (Prioridad: P1)

**Por qué esta prioridad**: el cobro de señas y saldos es el ingreso principal.

**Prueba independiente**: registrar una seña para un proyecto y ver que baja su saldo
pendiente y sube la caja.

**Escenarios de aceptación**:

1. **Dado** un cliente con un proyecto aprobado, **cuando** un usuario registra un cobro
   con fecha, cuenta de dinero de destino, importe y proyecto, **entonces** la cuenta
   de dinero aumenta y la cuenta corriente del cliente y el saldo del proyecto disminuyen.
2. **Dado** un proyecto en USD, **cuando** se cobra en una cuenta en ARS, **entonces**
   el usuario indica el importe recibido (ARS 1.200.000) y **cuántos dólares
   representa** (USD 1.000). La caja en ARS sube ARS 1.200.000 y el saldo del proyecto
   baja USD 1.000. Vale igual a la inversa (proyecto en ARS cobrado en USD).
3. **Dado** un cobro en otra moneda, **mientras** el usuario carga los importes,
   **entonces** el sistema muestra el tipo de cambio implícito (≈ 1.200 ARS/USD) como
   control para detectar errores de tipeo. Ese valor no se guarda.
4. **Dado** un mismo proyecto, **entonces** puede recibir cobros en ARS y en USD, en
   cualquier combinación; todos se descuentan del saldo en la moneda del proyecto.
5. **Dado** un cobro sin proyecto, **entonces** se registra "a cuenta" del cliente y
   disminuye su saldo general.
6. **Dado** un cobro mayor que el saldo pendiente, **entonces** el sistema lo advierte
   y, si se confirma, el cliente queda con saldo a favor.
7. **Dado** un cobro, **cuando** se desea, **entonces** se puede compartir un
   comprobante simple (no fiscal) por WhatsApp.
8. **Dado** un cobro, **entonces** el medio puede ser una cuenta de dinero, uno o más
   cheques (ver [010](../010-cheques/spec.md)) o una combinación.
9. **Dado** un proyecto con plan de cobros, **entonces** el cobro se aplica a sus
   cuotas en orden de fecha (ver [004](../004-proyectos/spec.md)).

### Historia 2: Compras y pagos a proveedores (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** un proveedor, **cuando** el Administrador registra una compra con fecha,
   número de comprobante (opcional), importe total, moneda, categoría, vencimiento
   (opcional), foto o PDF del comprobante (opcional)
   y descripción, **entonces** la deuda con el proveedor aumenta ("Le debés").
2. **Dado** una compra, **cuando** se imputa total o parcialmente a uno o más
   proyectos, **entonces** suma a sus costos.
3. **Dado** un proveedor con deuda, **cuando** se registra un pago desde una cuenta de
   dinero, **entonces** la caja disminuye y la deuda baja. El pago se aplica a las
   compras pendientes más antiguas, salvo que el usuario elija a cuáles.
4. **Dado** una compra pagada en el momento, **cuando** se usa "Compra de contado",
   **entonces** en un solo paso se registran la compra y el pago.
5. **Dado** una compra en USD pagada desde una cuenta en ARS, **entonces** el usuario
   indica el importe pagado en ARS y cuántos USD cancela, con la misma ayuda visual
   del tipo de cambio implícito.

### Historia 3: Empleados: cargos, pagos y adelantos (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** un empleado, **cuando** se registra un cargo (ej. "Jornales semana 12",
   importe, categoría), **entonces** aumenta lo que la empresa le debe.
2. **Dado** un cargo, **cuando** se lo imputa a uno o más proyectos, **entonces** suma
   a sus costos de mano de obra.
3. **Dado** un empleado, **cuando** se le paga, **entonces** baja lo que se le debe. Si
   el pago supera la deuda, el excedente queda como **adelanto** ("Te debe").
4. **Dado** un pago sin cargo previo, **cuando** se usa "Pago directo", **entonces** se
   registran el cargo y el pago en un paso, con imputación opcional a proyectos.

### Historia 4: Socios: aportes y retiros (Prioridad: P2)

**Escenarios de aceptación**:

1. **Dado** un socio, **cuando** aporta dinero a una cuenta de la empresa, **entonces**
   la caja aumenta y crece su saldo aportado.
2. **Dado** un socio, **cuando** retira dinero, **entonces** la caja disminuye y
   disminuye su saldo aportado neto.
3. **Dado** la ficha del socio, **entonces** se muestran total aportado, total retirado
   y neto, por moneda.
4. **Dado** un pago a empleado, aporte o retiro desde una cuenta de dinero de otra
   moneda que la cuenta corriente, **entonces** el usuario informa ambos importes,
   igual que en un cobro.

### Historia 5: Consultar una cuenta corriente (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** un tercero, **cuando** se abre su cuenta corriente, **entonces** se ven los
   movimientos con fecha, concepto, importe, saldo acumulado y proyecto, por moneda.
2. **Dado** una cuenta corriente, **cuando** se pide un resumen, **entonces** se genera
   un PDF compartible por WhatsApp (ej. estado de cuenta para el cliente).

### Historia 6: Anulaciones (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** un cobro, pago, compra, cargo, aporte o retiro, **cuando** un Administrador
   lo anula con motivo, **entonces** se revierten todos sus efectos (caja, cuenta
   corriente, imputaciones) en una sola transacción.
2. **Dado** una compra con pagos aplicados, **cuando** se anula, **entonces** los pagos
   quedan como saldo a favor de la empresa con ese proveedor.

### Casos borde

- Un cobro no puede imputarse a un proyecto de otro cliente.
- Un cobro en la misma moneda que el proyecto no pide importe equivalente.
- Una compra imputada a un proyecto de otra moneda: la imputación queda en la moneda
  de la compra (ver margen en [004](../004-proyectos/spec.md)).
- Los saldos se calculan por moneda: nunca se suman ARS y USD.

### Escenarios adicionales propuestos

| ID | Given / When / Then |
|---|---|
| US-1.10 | Dado un cobro mixto ARS/USD para un proyecto USD, cuando la suma de importes cancelados no coincide con total, entonces se rechaza completo sin ninguna entrada de caja/CC. Con importes válidos y falla en segunda pata o auditoría, todo revierte. |
| US-1.11 | Dado un saldo que cambió entre consultar y cobrar, cuando el nuevo cobro lo excede sin confirmación, entonces se rechaza; con confirmación expresa se conserva el excedente. Operador nunca recibe saldo/advertencia de caja. |
| US-1.12 | Dado un reenvío tras respuesta perdida, cuando request/actor/contenido coinciden, entonces se recupera mismo recibo aun después de anulación/archivo, sin otro efecto; si difieren, conflicto. |
| US-2.6 | Dadas dos compras con distinto vencimiento, cuando se paga automáticamente, entonces manda fecha de compra; si el pago antecede a la compra no se le aplica. Si una selección concurrente ya consumió pendiente, se rechaza íntegra. |
| US-2.7 | Dada compra anulada con pago aplicado, cuando se consulta, entonces compra/costo no cuentan y pago/caja siguen vigentes a favor, sin reasignar a otra compra. |
| US-2.8 | Dado costo de compra/cargo/gasto directo de 006, cuando se paga, entonces costos/margen de proyecto no se duplican; Operador no recibe sus categorías, empleados ni comprobantes. |
| US-3.5 | Dado ReferencePay de 003, cuando se consulta empleado, entonces puede precargar cargo sin generar uno automáticamente; cargo y pago directo confirman o revierten juntos. |
| US-4.5 | Dado tercero empleado y socio, cuando se registra aporte y adelanto, entonces sus libros siguen separados y su presentación usa el signo del libro de cada rol. |
| US-5.3 | Dado historial filtrado, cuando se pagina, entonces acumulados incluyen toda historia anterior; anulados aportan cero, se muestra primer motivo y no se mezclan monedas. |
| US-5.4 | Dado tercero/rol archivado o retirado, cuando Admin consulta historia, entonces la conserva; una operación nueva exige referencia activa y la anulación correctiva se permite con referencias archivadas. |
| US-5.5 | Dado un cliente/proveedor con remanente no representado, cuando Admin confirma saldo inicial residual no cero por moneda, entonces se crea como máximo uno vigente sin caja/costo; corregirlo exige anular y registrar otro. |
| US-5.6 | Dado un empleado/socio de la empresa, cuando Admin intenta un saldo inicial general, entonces se rechaza sin ningún hecho; empieza en cero y solo las operaciones reales de P-5 generan su saldo. Un tercero multirrol no habilita apertura en sus roles employee/partner por tener también customer/supplier. |
| US-6.3 | Dada aprobación con cheque rechazado y cobrado neto cero, cuando se intenta anular aprobación, entonces se rechaza por cobro original vigente. |
| US-6.4 | Dada compra de contado/pago directo, cuando se anula desde cualquiera de sus efectos, entonces se excluye toda operación y todos sus costos, no solo el pago. |
| US-6.5 | Dada operación conciliada o cheque con hechos posteriores, cuando se anula, entonces liberación/guardas ocurren en la misma transacción; falla de participante deja todo vigente. |

Pruebas independientes que completan las historias: US-2 compra de dos proyectos→pago
parcial→anulación de compra; US-3 cargo→pago mayor→saldo adelanto; US-4 aporte→retiro en
otra moneda con ambos importes; US-5 apertura→movimientos→historial/PDF por moneda;
US-6 anular cobro y atajo con fallo inyectado y comprobar los tres libros.

## Requisitos

### Requisitos funcionales

- **FR-001**: El sistema DEBE mantener una cuenta corriente por tercero, rol y moneda,
  cuyo saldo se deriva de sus movimientos vigentes.
- **FR-002**: El sistema DEBE soportar las operaciones: aprobación de presupuesto,
  ajuste de proyecto, cobro, compra, pago a proveedor, compra de contado, cargo a
  empleado, pago a empleado, pago directo a empleado, aporte y retiro.
- **FR-003**: Cada operación DEBE generar, de forma atómica, los registros indicados en
  la [tabla de efectos](../../docs/modelo-dominio.md#efectos-de-cada-operación).
- **FR-004**: Toda operación que vincule una cuenta de dinero y una cuenta corriente
  de distinta moneda DEBE registrar **ambos importes** informados por el usuario: el
  movido en la caja y el cancelado en la cuenta corriente. NO DEBE registrar tipo de
  cambio; solo lo muestra, implícito, como ayuda durante la carga.
- **FR-005**: El sistema DEBE permitir imputar compras y cargos a uno o más proyectos
  sin superar su importe.
- **FR-006**: El sistema DEBE aplicar los pagos a compras pendientes por antigüedad
  (FIFO) o según la selección del usuario.
- **FR-007**: El sistema DEBE sugerir como categoría del pago la de la compra que
  cancela si es una sola; si no, la categoría de sistema correspondiente.
- **FR-008**: El Operador solo puede registrar cobros de clientes y ver saldos de
  clientes y proyectos (ver [001](../001-empresas-usuarios/spec.md)).
- **FR-009**: El sistema DEBE mostrar los saldos con lenguaje llano: "Te debe" / "Le debés".

- **FR-010 (propuesto)**: Todo comando DEBE reconocer request/actor/contenido idénticos,
  sin duplicar efectos/auditoría; resultado de confirmación incierto exige reconciliar
  antes de afirmar éxito o fracaso y conservar la misma solicitud si no se puede probar.
- **FR-011 (propuesto)**: El sistema DEBE anular siempre la operación completa con
  motivo/autor/UTC y guardas de dueño; no desanular, editar ni borrar hechos financieros.
- **FR-012 (propuesto)**: El libro DEBE proveer finanzas de proyecto y saldos de rol en
  la transacción del consumidor, preservando autoridad única, fuente base y guardas
  históricas aun anuladas. Cobrado previo de ongoing no mueve caja ni duplica apertura.
- **FR-013 (propuesto)**: Los comprobantes DEBEN ser privados de Admin; PDF de cliente
  compartible DEBE contener solo datos del cliente/libro solicitado, sin caja/costos.
- **FR-014 (propuesto)**: Sugerencias y selecciones de aplicación DEBEN revalidarse al
  confirmar; anular compra/pago NO DEBE reasignar aplicaciones vigentes silenciosamente.
- **FR-015 (propuesto)**: Cheques DEBEN rechazarse completos hasta disponer de 010;
  al activarse se conserva atomicidad y rechazo como nuevo hecho compensatorio.

### Reglas de negocio propuestas

BR-01: saldo = suma firmada de entradas vigentes del libro; cero «Saldado».
BR-02: medios siempre positivos, moneda de cuenta; ambos importes si difieren, sin tasa.
BR-03: una operación agrupa todos sus hechos; tombstone único determina vigencia.
BR-04: costo al origen y moneda original, suma imputada≤origen; pago no crea costo.
BR-05: pendiente de compra = total menos aplicaciones cuyos pago y compra sigan
vigentes; excedente de pago queda a cuenta, no es ingreso de la empresa.
BR-06: cuotas son de 004 y se cubren por cobrado neto del proyecto en orden de fecha;
007 no guarda aplicaciones a cuotas ni permite que a cuenta cubra proyectos.
BR-07: RoleBalances impide retirar rol con cualquier saldo por moneda no cero;
RoleUsage de 004 sigue exigiendo ningún proyecto no archivado para customer.
BR-08: archivo de tercero/proyecto no borra deuda; historia y anulaciones correctivas
permanecen consultables. Nuevos efectos requieren referencias activas.
BR-09: saldo inicial general no cero, residual confirmado y uno vigente por libro,
solo customer/supplier; employee/partner parten de cero, sin migración de adelantos/
aportes previos mediante apertura. No limita los excedentes ni operaciones de P-5 A.

### Requisitos no funcionales propuestos

| ID | Target y forma de verificación |
|---|---|
| NFR-001 | API p95≤500 ms para comando/consulta de 20 filas; 20.000 entradas, 1.000 terceros, 100 proyectos y 3 años por tenant, 20 calentamientos+200 muestras por operación; cinco escritores concurrentes sin anomalía ni deadlock. Publicar entorno/versiones. |
| NFR-002 | PDF p95≤3 s con 1.000 filas; límites P-9, sin truncar ni guardar documento público. Medir snapshot/render separados. |
| NFR-003 | Dos tenants y dos roles por SQL/HTTP/objetos: cero lecturas/escrituras cruzadas, cero caja/costos/márgenes/proveedor/empleado/socio en respuestas Operador. |
| NFR-004 | Recomputación independiente al arrancar/cada 24 h, ≤60 s por empresa de 20.000 entradas, presupuesto global 300 s; corrida incompleta nunca se declara consistente. No reparación automática. |

### Entidades clave

- **Cuenta corriente (PartyLedger)**: tercero, rol, moneda.
- **Movimiento de cuenta corriente (LedgerEntry)**: cuenta corriente, fecha, tipo de
  operación, importe con signo en la moneda de la cuenta corriente, proyecto
  (opcional), operación de origen, estado. Si la operación involucró otra moneda, el
  importe en esa moneda está en el movimiento de caja vinculado.
- **Compra (Purchase)**: proveedor, fecha, comprobante, importe, moneda, categoría,
  vencimiento, saldo pendiente derivado.
- **Cargo a empleado (EmployeeCharge)**: empleado, fecha, concepto, importe, categoría.
- **Aplicación de pago (PaymentApplication)**: pago, compra, importe.

## Criterios de éxito

- **SC-001**: Los saldos de clientes y proveedores coinciden con los que la empresa
  llevaba en planillas al migrar (validado con el primer cliente).
- **SC-002**: Registrar un cobro desde el celular lleva menos de 20 segundos.

- **SC-003 (propuesto)**: En todos los escenarios transaccionales, saldos de rol,
  proyecto, compras y caja coinciden exactamente con recomputación independiente;
  cero operaciones parciales/duplicadas en concurrencia, anulación y COMMIT incierto.
- **SC-004 (propuesto)**: Operador completa cobro/consulta/PDF de cliente y recibe
  cero campos sensibles, verificado por contrato y canarios HTTP/log/auditoría.

SC-001/002 necesitan primer cliente/frontend: no se declaran alcanzados al diseñar
ni por un benchmark de API. PDF/cheques/capacidades 004/005 tienen gates propios.

## Supuestos

- Los saldos iniciales generales de clientes/proveedores al comenzar a usar el
  sistema se cargan como un movimiento residual de tipo "Saldo inicial", por la
  decisión P-1 B; empleados/socios empiezan en cero. Para clientes con proyectos en
  marcha se usa el alta de proyecto en curso (ver [004](../004-proyectos/spec.md)),
  así el saldo queda detallado por proyecto y se excluye del residual general.
- Las compras se cargan por importe total, sin detalle de ítems.
- No se calculan intereses por mora.
- No se reparten utilidades entre socios en el MVP.
