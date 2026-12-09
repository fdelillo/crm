# ADR-035: Una autoridad financiera del proyecto y activación explícita de capacidades por dependencia

**Status**: Proposed
**Fecha**: 2026-12-09
**Origen**: spec 004 P-1/P-4, DD-1/DD-8/DD-9; complementa ADR-001/029/031 sin reemplazarlos.

## Contexto

004 precede presupuestos, caja y cuentas corrientes en la visión. Sin embargo su borrador pide deuda al aprobar, cobros reales, cuotas, costos y proyectos en curso sin caja. Duplicar esos saldos para adelantar una entrega rompe la tabla de efectos del modelo de dominio. Tampoco es correcto responder cero cuando el libro todavía no existe.

## Decisión

Se propone mantener una spec 004 con diseño completo y dos momentos de activación. El núcleo operativo (proyecto, etapa, bitácora, archivo, adjuntos) funciona sin 005–010. Las 26 rutas de su contrato se registran; las que necesitan finanzas declaran x-dependencies y responden 409 invalid_state sin escribir hasta instalar la capacidad. La ficha expone disponibilidad por permiso; ningún monto ficticio aparece como dato conocido. Un proveedor instalado que falla devuelve error recuperable, no se convierte en un proveedor vacío.

El libro de 007 es la autoridad sobre efectos monetarios y saldos. La aprobación de 005 registra la fuente comercial y el movimiento cliente en esa misma transacción. 004 coordina alta en curso y ajustes por un puerto transaccional, sin tocar tablas del libro: +monto/-cobrado previo, ninguna caja; ajuste ± en cliente, ninguna caja. No hay sincronización posterior ni outbox financiero. Se conserva la identidad de operación para anulación íntegra y reenvíos.

El plan de cobros es propiedad de project, mutable e informativo. Materializa centavos al guardar, y calcula cobertura/vencidos/proyección desde el cobrado neto vigente. No persiste aplicaciones duplicadas ni cambia deuda. Costos pertenecen al hecho que los origina en 006/007, nunca al pago. Su consulta por proyecto es un adaptador autorizado, separado de la ficha operativa.

## Fundamento

- Permite valor comercial temprano sin fabricar otro libro.
- Distingue falta deliberada de capacidad (409), falla transitoria (503) y cero real con libro disponible.
- db.Tx compartida hace atómica una operación entre módulos, conforme ADR-001.
- Separar consulta de costos impide filtrarlos a Operador en JSON, no depende de ocultarlos en pantalla.
- Las cuotas derivadas se recalculan con anulaciones/rechazos sin reparaciones manuales.

## Alternativas consideradas

- Reordenar 006/007 antes de entregar toda 004: válido, opción B de P-1, posterga tablero y requiere replanificar.
- Fusionar 004–007: válido, opción C, más alcance y revisión; no se asume aprobado.
- Guardar monto/cobrado/saldo y migrarlos después: descartado por doble autoridad y deuda/caja inconsistentes.
- Aprobar presupuesto sin deuda y completarla al instalar 007: operación financiera incompleta confirmada; descartada.
- Mantener rutas financieras sin registrar hasta después: contrato y rutas de una spec divergen; la propuesta elige rechazo explícito verificable y capacidades para la UI.
- Crear libro mínimo dentro de 004: invade 007 y encarece la migración.

## Consecuencias

P-1 requiere decisión del usuario sobre la partición. La entrega operativa no permite declarar SC-001 financiero ni SC-002 cumplidos. Las fases finales de 004 dependen de diseño y aprobación de 005–007; este ADR no aprueba sus detalles internos. El contrato establece formas y errores propios de 004 sin fijar DDL de operaciones, presupuestos o caja futuros. No se modifica la constitución ni se permiten movimientos editables.
