# Spec: Cuentas de dinero y movimientos de caja

**Rama**: `006-cuentas-dinero`
**Creada**: 2026-09-27
**Estado**: P-1…P-6 A registradas (2026-12-18); refinamiento y diseño backend pendientes de revisión y aprobación
**Entrada**: La empresa necesita saber cuánto dinero tiene y dónde (efectivo, bancos,
billeteras virtuales), en pesos y en dólares, y registrar ingresos, gastos y
transferencias entre sus cuentas.

## Clarificaciones

### Sesión 2026-09-27

- P: ¿Hay fecha de cierre que bloquee cargas o anulaciones? → R: No. Solo el Administrador anula, sin límite de antigüedad.
- P: ¿Cómo se manejan los cheques? → R: Con una cartera de cheques; se modela con tipos especiales de cuenta de dinero (spec 010).

### Sesión 2026-12-18 — decisiones registradas

Las respuestas de 2026-09-27 se conservan. El usuario eligió las opciones A de
P-1…P-6 de la propuesta 2026-12-17, con el contenido que se transcribe debajo. Las
seis preguntas quedan resueltas. El refinamiento y el diseño backend siguen
pendientes de revisión y aprobación; estas respuestas no autorizan implementación.
La decisión del usuario en 005, P-1 B (2026-12-17), es diseñar/aprobar primero 006 y
007 y volver después a aprobar 005. Orden de implementación: 006/007 → 004 fase 7 →
004 fase 8 → aprobación de 005. Aquí se diseña exclusivamente 006.

#### P-1 — Frontera entre caja y cuentas corrientes

**Respuesta del usuario (2026-12-18)**: A.

¿006 incorpora la identidad común de operación necesaria para que un futuro cobro
genere caja y cuenta corriente en una sola confirmación y se anule entero?

| Opción | Efecto completo |
|---|---|
| **A — Elegida (2026-12-18)** | 006 entrega caja autónoma y una base mínima de operaciones compartida (identidad, autor, fecha, solicitud repetible y anulación). 007 conserva su libro de cuentas corrientes y autoridad financiera de proyectos (ADR-035), crea una sola operación y agrega sus efectos junto con caja en la misma transacción. 006 no implementa cobros, pagos, deuda ni tablas de cuenta corriente. Una anulación de una operación de 007 se delega íntegra al dueño; sin ese módulo se rechaza, nunca se anula solo caja. |
| B | Diseñar ambos módulos primero y entregar 006 solo junto con 007, cuya operación común sería prerrequisito. No habría primera caja usable independiente; se revisan las fases de entrega de 006 antes de implementarlas. |
| C | Unificar la implementación financiera en un módulo de libro común para caja y cuentas corrientes. Requiere aprobar explícitamente ese cambio de límites y un ADR que precise o reemplace ADR-035 antes de implementar; este diseño de 006 solo no lo autoriza. |

Decisión A: evita deuda ficticia o dos operaciones coordinadas por mensajes,
y permite revisar 006 sin congelar el DDL de 007. Incorporar la pequeña base común
es una decisión de alcance técnico registrada; el diseño sigue pendiente de revisión
y aprobación y no aprueba el contrato de 007.

#### P-2 — Saldo inicial y ciclo de vida de las cuentas

**Respuesta del usuario (2026-12-18)**: A.

| Opción | Efecto completo |
|---|---|
| **A — Elegida (2026-12-18)** | Saldo inicial con signo, incluido cero o negativo, y fecha obligatoria: representa una apertura, no un ingreso/gasto. Un inicial distinto de cero origina un movimiento inmutable por su valor absoluto y sentido; cero no crea movimiento. Para corregir, anular y registrar otra apertura, como máximo una vigente y sin movimientos anteriores a ella. Moneda modificable solo si nunca hubo movimientos ni una apertura explícita posterior al alta, aun anulados; tipo regular también queda fijo con historia. Archivo con saldo cero, restauración explícita y consultas históricas preservadas. Si anular deja saldo en una archivada se restaura en la misma operación; si su nombre está ocupado se rechaza íntegra hasta resolver el nombre. Caja efectivo sembrada sigue esas mismas reglas; no se recrea al archivarla ni cambia si cambia la moneda base. |
| B | Solo saldo inicial no negativo; resto igual a A. Un descubierto al migrar no se puede representar como apertura y exige revisar el proceso de migración. |
| C | Saldo inicial siempre cero; ingreso/egreso posterior expresa la apertura con una acción adicional, y moneda/tipo quedan fijos desde el alta. Cambia la Historia 1 y agrega un paso al uso. |

A conserva la suma de movimientos como única fuente de saldo y representa una
cuenta bancaria ya sobregirada. El signo del inicial no habilita importes negativos
en gastos, ingresos o transferencias. Se permite saldo negativo con advertencia
informativa, sin segundo pedido de confirmación. Renombrar siempre conserva historia.

#### P-3 — Imputación de gastos a proyectos

**Respuesta del usuario (2026-12-18)**: A.

| Opción | Efecto completo |
|---|---|
| **A — Elegida (2026-12-18)** | Hasta 100 proyectos distintos por gasto, todos de la empresa y no archivados al registrar; puede haber proyectos cerrados o de moneda diferente. Un pedido completo usa importes o porcentajes, sin mezcla; porcentaje en puntos base (0,01 %), materializado con redondeo de mitad hacia arriba por proyecto. Cada imputación resulta positiva y la suma no supera el gasto; si redondear excede el gasto o produce cero se pide corregir, sin repartir residuos silenciosamente. Se guarda la moneda original del gasto; no se convierten costos ni se guarda tipo de cambio. Un tercero opcional es referencia descriptiva, no genera deuda ni exige que sea cliente del proyecto. |
| B | Solo importes exactos y proyectos de la moneda del gasto; mantiene tope 100/empresa/archivo/tercero de A. Reduce errores pero quita porcentajes y costos en moneda distinta contemplados por 004. |
| C | Solo un proyecto por gasto, por importe. Requiere cambiar Historia 2/FR-004 y el consumidor de costos de 004; no es la opción elegida. |

A respeta el alcance de varios proyectos y la autoridad del hecho de costo. El margen
de 004 convierte solo al consultar con referencia transitoria; no convierte la imputación.
Las imputaciones no se editan: anular la operación y registrar otra corrige el gasto.

#### P-4 — Fechas, saldo acumulado y filtros

**Respuesta del usuario (2026-12-18)**: A.

| Opción | Efecto completo |
|---|---|
| **A — Elegida (2026-12-18)** | Fecha de negocio por día local de la empresa; se admite hasta mañana local y cualquier fecha pasada posterior o igual a la apertura vigente; la caja sembrada carece de piso hasta su apertura explícita, según M-5 A. El saldo actual incluye todo movimiento vigente registrado, incluso mañana. Consulta a fecha usa solo hechos hasta ese día con su estado de anulación actual (no reconstruye qué se sabía antes). Historial ordenado por fecha/instante de registro/id; acumulado usa toda la cuenta hasta cada fila, aunque filtros oculten otras filas. Anulados se pueden ver con motivo y aportan cero. |
| B | El saldo actual excluye fechas futuras; demás igual A. Requiere mostrar separado el dinero registrado para mañana para que no parezca perdido. |
| C | Prohibir fechas futuras y usar acumulado solo de las filas filtradas. Cambia el caso borde original y ese acumulado deja de representar saldo de cuenta. |

A vuelve verificable FR-005/SC-002 sin confundir un filtro con el libro completo.
Una anulación correctiva puede cambiar retrospectivamente saldos consultados a fecha;
no se promete auditoría bitemporal. Importación de 008 consumirá estas fechas sin
crear dinero por subir un archivo.

#### P-5 — Comprobantes privados y momento de adjuntarlos

**Respuesta del usuario (2026-12-18)**: A.

| Opción | Efecto completo |
|---|---|
| **A — Elegida (2026-12-18)** | Un comprobante vigente por operación propia de 006, JPEG/PNG/PDF hasta 15 MiB, imagen hasta 12.000 por lado y 40 millones de píxeles. Se adjunta después de confirmar dinero, en la misma pantalla con un pedido separado y repetible. Falla de archivo informa comprobante pendiente; no duplica ni revierte el gasto confirmado. Solo Admin lee/sube/retira; retiro conserva metadatos y auditoría, puede adjuntar uno nuevo. Una anulación conserva evidencia legible. No se usan adjuntos operativos de proyectos para comprobantes financieros. |
| B | Solo foto JPEG/PNG con los mismos límites y protocolo de A, sin PDF. |
| C | El comprobante debe confirmarse junto con dinero en un único pedido multipart. Obliga a revisar API y protocolo de publicación/compensación antes de implementar; un fallo de archivo impide guardar el gasto. |

A reutiliza el almacén privado y la reconciliación conservadora de 004. La operación
de usuario que mueve dinero sigue siendo atómica; adjuntar evidencia posterior es
una acción propia que no mueve dinero. El frontend debe dejar visible ese resultado.

#### P-6 — Arqueo y categoría de sistema

**Respuesta del usuario (2026-12-18)**: A.

| Opción | Efecto completo |
|---|---|
| **A — Elegida (2026-12-18)** | Se incluye Historia 6 P3 como última fase de 006. Vista previa informa saldo contado/diferencia y versión de actividad de la cuenta; confirmación exige la misma versión, vuelve a calcular y registra ajuste por diferencia. Diferencia cero deja constancia de arqueo, sin movimiento cero. Disponible solo en cuentas regulares activas, permite contado con signo y no genera costo/CC. Se agregan dos claves de sistema (entrada/salida) con nombre inicial «Ajuste de arqueo», porque Category tiene tipo fijo ingreso/egreso; claves no archivables, renombrables, sembradas y backfill por migración conforme ADR-028. |
| B | Arqueo solo de efectivo y contado no negativo; resto igual A, incluyendo las dos categorías. Reduce alcance de la Historia 6 que hoy dice cualquier cuenta. |
| C | Postergar Historia 6 fuera de esta entrega. No se crean rutas ni categorías aún; se revisan FR/tasks antes de implementar y se declara la exclusión expresamente. |

A completa el cabo suelto P3 sin forzar una única categoría de egreso a clasificar
entradas. Se conserva la clave `cash_count_adjustment` anticipada por ADR-028 para
salidas y se registra además `cash_count_surplus` para entradas. P-6 A registra esta
ampliación; ADR-044 sigue Proposed, pendiente de revisión y aprobación, sin editar el
ADR Accepted ni aplicar un cambio a 002.

#### Correcciones aprobadas de la revisión de diseño (2026-12-18)

- **M-5, opción A**: Caja efectivo sembrada tiene saldo cero y ninguna fecha mínima
  hasta su primera apertura explícita. Puede registrar hechos anteriores al alta o a
  la migración. Una apertura explícita vigente fija el piso y no puede ser posterior
  al primer movimiento ordinario vigente; anularla devuelve a la caja sembrada el
  estado sin piso. Las cuentas creadas manualmente conservan la fecha de alta a cero
  como piso alternativo cuando no hay apertura vigente.
- **I-3**: el arqueo compara el contado contra el saldo a **hoy local de la empresa**,
  con vigencia de anulación actual y fecha efectiva hasta hoy inclusive. Excluye
  movimientos de mañana aunque el saldo actual del panel los incluya. El servidor
  determina la fecha de la vista previa; confirmar devuelve esa fecha como control
  para rechazar una vista del día anterior, además de comprobar la revisión.
- **M-3**: se conservan los controles de todos los prefijos cronológicos de cada
  cuenta y del total actual por moneda antes de registrar o anular. Su costo se mide
  sin recortar esas garantías. El total combinado de costos de fuentes 006/007 debe
  quedar cubierto por su contrato de integración antes de activar la vista de 004;
  la validación de 006 sola solo garantiza su propio aporte.

#### Precisiones de integración con 007 (2026-12-19, propuestas)

Ajustes técnicos del diseño conjunto. No agregan decisiones del usuario ni cambian
P-1…P-6; se aprueban junto con el resto del diseño de 006 y 007.

- **Comprobantes**: el usuario eligió para 007 el mismo comprobante privado por operación
  (007, P-7 A). Ambos módulos comparten un único lugar por operación y las mismas reglas
  de P-5 A. Sigue siendo solo del Administrador, con el permiso del módulo dueño.
- **Anulación**: cada operación se anula por un solo camino. Las de caja y las de cuentas
  corrientes, por la anulación común. El alta de un proyecto en curso, sus ajustes y la
  aprobación de un presupuesto, desde el proyecto o el presupuesto.
- **Compra de contado** de 007: su salida de caja lleva la categoría de la compra.

**No hay pregunta sobre guardar tipo de cambio**: la Constitución IV ya lo prohíbe.
Solo se guardan los dos importes informados. La tasa implícita se deduce como ayuda
visual y no aparece en datos persistidos, auditoría ni solicitudes retenidas.

## Alcance y lenguaje

Cuenta de dinero: dónde está la plata. Movimiento: una entrada o salida en una sola
cuenta y moneda. Operación: una acción confirmada que agrupa todos sus efectos.
Imputación: parte del costo original de un gasto, nunca de un pago. Anular retira del
cómputo todos los efectos sin borrar el hecho; un rechazo de cheque es otro hecho.

006 incluye cuentas, aperturas, ingresos/gastos directos, transferencias, consultas,
anulación completa, comprobantes y arqueo según las decisiones anteriores. No incluye
cobros/pagos/compras/cargos/socios de 007, cheques de 010, importación de 008,
reportes consolidados de 009 ni el frontend. 006 reserva los tipos especiales de
cuenta, pero **010 los crea al usar cheques**, no al instalar 006.

## Escenarios de usuario y pruebas

### Historia 1: Crear cuentas de dinero (Prioridad: P1)

**Por qué esta prioridad**: todo movimiento de dinero ocurre en una cuenta.

**Prueba independiente**: crear "Caja efectivo USD" con saldo inicial y verlo en el
listado de cuentas.

**Escenarios de aceptación**:

1. **Dado** un Administrador, **cuando** crea una cuenta con nombre, tipo (efectivo,
   banco, billetera virtual, otra), moneda y saldo inicial con fecha, **entonces** la
   cuenta aparece con ese saldo.
2. **Dado** una cuenta con movimientos, **entonces** su moneda no se puede cambiar.
3. **Dado** una cuenta que ya no se usa, **cuando** tiene saldo cero, **entonces** se
   puede archivar.
4. **Dado** el uso de cheques, **entonces** existen además dos tipos especiales de
   cuenta que crea el sistema: "Cartera de cheques" y "Cheques propios a debitar"
   (ver [010](../010-cheques/spec.md)). No se crean a mano.
5. **Dado** una empresa que se registra, **entonces** tiene una cuenta "Caja efectivo"
   de tipo efectivo en su moneda base. Las empresas que ya existían la reciben al
   implementarse esta spec. (Viene de la Historia 5 de la
   [spec 002](../002-configuracion/spec.md), aprobada el 2026-10-23: no hay
   configuración de monedas; ARS y USD están siempre disponibles.)

### Historia 2: Registrar gastos e ingresos directos (Prioridad: P1)

Egresos o ingresos que no afectan la cuenta corriente de un tercero (combustible,
impuestos, alquiler pagado en el momento, una venta de rezago).

**Escenarios de aceptación**:

1. **Dado** un Administrador, **cuando** registra un gasto con fecha, cuenta de dinero,
   importe, categoría y descripción, **entonces** el saldo de la cuenta disminuye.
2. **Dado** un gasto, **cuando** se lo imputa a uno o más proyectos (por importe o
   porcentaje), **entonces** suma a los costos de esos proyectos. La suma de lo
   imputado no puede superar el importe del gasto.
3. **Dado** un Administrador, **cuando** registra un ingreso directo con categoría,
   **entonces** el saldo de la cuenta aumenta.
4. **Dado** un gasto, **cuando** se adjunta una foto del comprobante, **entonces** queda
   asociada al movimiento.

### Historia 3: Transferencias y cambio de moneda (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** dos cuentas de la misma moneda, **cuando** se transfiere un importe,
   **entonces** baja el saldo del origen y sube el del destino en el mismo importe.
2. **Dado** una cuenta en ARS y otra en USD, **cuando** se registra una compra o venta
   de dólares indicando el **importe que sale** y el **importe que entra** (ej. salen
   ARS 1.200.000, entran USD 1.000), **entonces** se registran ambos movimientos con
   esos importes. Mientras se carga, el sistema muestra el tipo de cambio implícito
   (≈ 1.200 ARS/USD) como control, sin guardarlo.
3. **Dado** una transferencia, **entonces** no aparece como ingreso ni gasto en los
   reportes de flujo de caja.

### Historia 4: Consultar movimientos y saldos (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** una cuenta, **cuando** se abre, **entonces** se ve su saldo actual y sus
   movimientos con saldo acumulado, filtrables por fecha, categoría, tercero y proyecto.
2. **Dado** el panel de cuentas, **entonces** se ve el saldo de cada cuenta y el total
   por moneda.

### Historia 5: Anular movimientos (Prioridad: P1)

**Escenarios de aceptación**:

1. **Dado** un movimiento, **cuando** un Administrador lo anula indicando un motivo,
   **entonces** deja de computar en saldos y reportes, se muestra tachado con el motivo
   y se revierten sus efectos asociados (cuenta corriente, imputaciones de costo).
2. **Dado** un movimiento que es parte de una operación compuesta (transferencia, cobro,
   pago), **cuando** se anula, **entonces** se anula la operación completa.
3. **Dado** un movimiento anulado, **entonces** no puede "desanularse": se registra uno nuevo.

### Historia 6: Arqueo (Prioridad: P3)

**Escenarios de aceptación**:

1. **Dado** una cuenta, **cuando** el Administrador ingresa el saldo real contado,
   **entonces** el sistema muestra la diferencia y, si se confirma, registra un
   movimiento de ajuste con categoría "Ajuste de arqueo". "Ajuste de arqueo" es una
   categoría de sistema que agrega esta spec (ver FR-004 de
   [002](../002-configuracion/spec.md) y ADR-028).

### Casos borde

- Un movimiento que deja una cuenta en saldo negativo se permite (ej. descubierto
  bancario), pero se advierte.
- Fechas futuras: se permiten hasta 1 día después de hoy para contemplar zonas horarias.
- Importes cero o negativos no se permiten; el sentido lo da el tipo de operación.

### Escenarios adicionales derivados de P-1…P-6 A

| ID | Given / When / Then observable |
|---|---|
| US-1.6 | Dada una empresa existente sin caja, al instalar 006 aparece exactamente una Caja efectivo en la moneda base, con saldo cero y sin piso de fecha hasta una apertura explícita; permite cargar un gasto anterior al alta/migración. Repetir la migración no la duplica ni toca su configuración. |
| US-1.7 | Dada una apertura negativa, al crear banco se registra salida por el valor absoluto; anularla mantiene la historia y deja de contarla. Apertura cero no crea entrada cero. |
| US-1.8 | Dada una cuenta con historia aun anulada, al intentar cambiar moneda o tipo se rechaza sin convertir movimientos. Archivar con saldo no cero se rechaza. |
| US-2.5 | Dado un gasto de 101 centavos y dos imputaciones del 50 %, al redondear 51+51 excede el gasto y se rechaza entero; por importes 51+50 se acepta. |
| US-2.6 | Dado un gasto ARS imputado a proyecto USD, al consultar costos se conserva ARS; un pago posterior no agrega otro costo. Operador no puede leer sus comprobantes/costos/caja. |
| US-2.7 | Dado un gasto confirmado cuya foto falla, al reenviar la foto con la misma solicitud se agrega un solo comprobante y no otro gasto. |
| US-3.4 | Dadas cuentas iguales o importes distintos en la misma moneda, al transferir se rechaza sin afectar ninguna; monedas diferentes aceptan ambos importes positivos exactos, sin guardar cociente. |
| US-4.3 | Dado un filtro que oculta movimientos, al ver acumulado se muestra saldo de toda la cuenta a esa fila, no solo la suma filtrada; el saldo del panel se obtiene en una misma foto consistente. |
| US-5.4 | Dado un COMMIT sin respuesta, al reenviar mismo request y contenido se recupera el resultado sin duplicar operación, movimientos, costos ni auditoría. Mismo request con contenido o actor diferente se rechaza. |
| US-5.5 | Dada una transferencia o cobro de 007, al anular desde cualquier pata se anula la operación completa; un fallo de cualquier participante revierte todo. Si falta participante instalado, error sin cambio parcial. |
| US-5.6 | Dado un movimiento conciliado por 008, al anular la operación la línea pasa a pendiente en la misma confirmación; sin 008 instalado no se inventa conciliación. |
| US-5.7 | Dada el alta de un proyecto en curso, un ajuste o la aprobación de un presupuesto, al intentar anularla por la anulación común se rechaza sin ningún cambio y se indica usar la acción del proyecto o del presupuesto. |
| US-6.2 | Dada una vista previa de arqueo, si se registra o anula dinero de esa cuenta antes de confirmar, o cambia el día local, se rechaza la confirmación obsoleta. El saldo esperado es a hoy local: con un gasto de mañana y contado igual al saldo a hoy, la diferencia es cero y se guarda arqueo sin movimiento. |

## Requisitos

### Requisitos funcionales

- **FR-001**: El sistema DEBE permitir cuentas de dinero con una única moneda (ARS o USD).
- **FR-002**: El sistema DEBE registrar movimientos con: fecha, cuenta, sentido
  (entrada/salida), importe, moneda, categoría, descripción, tercero y proyecto
  opcionales, usuario y adjunto opcional.
- **FR-003**: El sistema DEBE soportar transferencias entre cuentas propias. Si las
  monedas difieren, el usuario informa el importe de salida y el de entrada; no se
  registra tipo de cambio (Constitución, principio IV).
- **FR-004**: El sistema DEBE permitir imputar gastos directos a uno o más proyectos.
- **FR-005**: El sistema DEBE derivar los saldos de los movimientos no anulados
  (Constitución, principio IV).
- **FR-006**: El sistema DEBE implementar la anulación de operaciones completas, con
  motivo y auditoría.
- **FR-007**: Toda operación DEBE ejecutarse en una única transacción.
- **FR-008**: Los movimientos de caja solo son visibles para Administradores. Un
  Operador que registra un cobro elige la cuenta de destino, pero no ve su saldo.

Los siguientes requisitos precisan el borrador según P-1…P-6 A registradas; el
refinamiento sigue pendiente de revisión y aprobación. No cambian los permisos de
001 ni aprueban los módulos consumidores.

- **FR-009**: Un reenvío idéntico de una solicitud confirmada DEBE
  recuperar su resultado sin otro efecto, incluso después de archivo o anulación.
  La misma identidad con contenido/actor distinto DEBE rechazarse.
- **FR-010**: Las cuentas y sus referencias NO DEBEN borrarse. Archivo
  exige saldo cero bajo el mismo control de concurrencia que un movimiento; moneda
  y tipo NO cambian después de cualquier movimiento, aunque esté anulado.
- **FR-011**: Caja efectivo DEBE crearse una vez por empresa nueva o
  existente en la moneda base del alta. Los tipos de cheques solo los usa 010.
- **FR-012**: El arqueo confirmado DEBE volver a comprobar el saldo a hoy local,
  excluyendo movimientos de mañana, y rechazar una vista previa obsoleta por actividad
  o cambio del día local; su ajuste no genera costo ni cuenta corriente.
- **FR-013**: El comprobante DEBE ser privado por empresa y accesible
  solo para el Administrador, con el permiso del dueño de la operación: caja para las de
  006 y finanzas de terceros para las de 007. Una falla de publicación NO DEBE perder ni
  duplicar dinero ya confirmado. Su retiro no borra evidencia de la operación financiera.
- **FR-014**: El selector para cobrar DEBE devolver solo id, nombre,
  tipo regular y moneda de cuentas activas, sin saldo, historial, versión de
  actividad ni datos de cheques. El cobro se registra exclusivamente en 007.

### Reglas de negocio según las decisiones registradas

| Regla | Comportamiento |
|---|---|
| BR-01 | El importe de cada movimiento es positivo, seguro y de la moneda de su cuenta; el sentido determina signo. Apertura/contado son saldos con signo. |
| BR-02 | Una operación entre monedas conserva cada importe exacto; ninguna cotización es autoridad ni se guarda. Transferencia misma moneda exige igualdad. |
| BR-03 | Un gasto tiene cero o más imputaciones de costo en su moneda original; no se imputa ingreso, transferencia, apertura, arqueo ni pago. |
| BR-04 | Anular afecta toda la operación y sus participantes, requiere motivo, Admin y auditoría; no hay desanulación ni borrado ni reemplazo oculto por operación inversa. |
| BR-05 | Cada saldo incluye solo movimientos cuya operación no está anulada. Un saldo negativo válido se advierte y se permite. Nunca se suman monedas. |
| BR-06 | Una referencia archivada sigue visible en historia, pero no recibe hechos nuevos. Anulación correctiva se permite aunque sus referencias estén archivadas. |
| BR-07 | Una apertura vigente fija fecha mínima de movimientos nuevos. No hay cierre contable ni límite de antigüedad para anular. |
| BR-08 | Texto de movimiento e imputaciones quedan inmutables; para corregirlos se anula y registra de nuevo. La posibilidad conceptual de editar descriptivos no obliga a ofrecer esa acción en 006. |

### Requisitos no funcionales propuestos

| ID | Target y medición pendiente |
|---|---|
| NFR-001 | p95 ≤500 ms para alta/ingreso/gasto/transferencia/anulación, y ≤500 ms para ficha/historial de 20 filas, con 20.000 movimientos, 100 cuentas y 3 años por empresa; 20 calentamientos y 200 muestras por operación, entorno/versiones publicados. Transferencia de archivo excluida. |
| NFR-002 | Dos empresas y ambos roles probados por HTTP y SQL real; cero filas/importes/comprobantes ajenos y cero campos sensibles en selector Operador. |
| NFR-003 | Comprobación de consistencia al arrancar y cada 24 h; completa una empresa de 20.000 movimientos en ≤60 s y no modifica hechos ni fabrica saldos. Muestra incompleta se informa desconocida, nunca consistente. |
| NFR-004 | JSON hasta 64 KiB; historial paginado 1…100 (20 por defecto), hasta 100 imputaciones; límites de comprobante según P-5. Ningún contenido/importes/razón/clave de objeto en logs, trazas o auditoría genérica. |

### Entidades clave

- **Cuenta de dinero (MoneyAccount)**: nombre, tipo, moneda, saldo inicial, fecha de
  saldo inicial, archivada.
- **Movimiento de caja (CashMovement)**: ver FR-002; referencia a la operación que lo
  generó; estado (vigente/anulado), motivo de anulación.
- **Operación (Operation)**: agrupa los registros que genera una acción del usuario
  (ej. transferencia = 2 movimientos) para anularlos juntos.
- **Imputación de costo (CostAllocation)**: proyecto, importe, moneda.

## Criterios de éxito

- **SC-001**: Registrar un gasto desde el celular lleva menos de 20 segundos.
- **SC-002**: El saldo de cada cuenta coincide siempre con la suma de sus movimientos
  vigentes (verificado por tests y por una tarea de consistencia).

Medición: SC-001 requiere frontend y usuario real, no se cierra con latencia de API.
SC-002 incluye aperturas, transferencias, anulaciones, concurrencia, arqueo y
comparación independiente por moneda; la tarea no sustituye tests transaccionales.

## Supuestos

- Monedas del MVP: ARS y USD. El modelo admite agregar más monedas sin cambios de diseño.
- No hay cierre de períodos contables en el MVP.
