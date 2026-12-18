# ADR-043: Saldos derivados y orden de locks compartido de caja

**Status**: Proposed
**Clarificaciones**: P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006;
el diseño sigue pendiente de revisión y aprobación.
**Fecha**: 2026-12-18
**Origen**: spec 006 FR-005/007, SC-002; plan DD-2/4/7; complementa ADR-029/031/035.

## Contexto

La Constitución exige saldos derivados y consistencia exacta. TxRunner usa aislamiento
por defecto: una transacción con varias lecturas no garantiza por sí sola una foto
coherente. 004 ya sincroniza lectores/escritores de costo/finanzas con LockProject;
003 fija party → role y 002 las referencias estables con NO KEY UPDATE. Transferir,
archivar a saldo cero, anular retroactivo y consultar panel deben coordinarse.

## Decisión

Se propone CashBook, una fila por empresa sin importes, como mutex NO KEY UPDATE de
todo escritor y lector de saldos de caja. Se calculan desde movimientos sin tombstone,
no se persiste caché. Panel/ficha/historial mantienen ese lock para todas sus lecturas
y resuelven referencias sin locks superiores. El costo de un proyecto se lee bajo su
Project lock sin tomar CashBook; sus escritores toman todos los proyectos antes de caja.

Orden total cuando corresponda: settings/categorías UUID → parties/roles ordenados →
contador de alta si existe → projects UUID → operaciones/subrecursos UUID → CashBook
→ money_accounts UUID → hechos/audit/comando. Anulación prepara referencias inmutables
sin locks, toma niveles en orden y revalida. No descubrir después otro proyecto/rol que
haya que bloquear por encima. PostInTx y futuros módulos respetan el mismo protocolo.

Bajo mutex se comprueban saldos finales, prefijos cronológicos afectados, totales
actuales por moneda y rango de revisiones. Agregados de costos se comprueban bajo
Project lock. Todo resultado debe caber en rango firmado seguro de ADR-029; intermedios
son enteros comprobados, sin float/numeric. Una anulación fuera de rango se rechaza
íntegra; saldo negativo representable se permite y advierte. Tarea de consistencia
recalcula independientemente, nunca repara hechos ni presenta una corrida parcial
como cero anomalías.

## Fundamento

- Es suficiente para escala pyme propuesta y compatible con TxRunner real sin cambiar
  aislamiento global de 001 ni añadir otro framework transaccional.
- Orden y locks por UUID evitan inversiones entre costo, identidad de proyecto y caja.
- No cachear elimina invalidaciones, escrituras dobles y reconciliación de importes.
- Validar prefijos evita que retroactividad deje un historial imposible de serializar.

## Alternativas consideradas

- Solo locks por cuenta: reduce contención pero complica panel/totales por moneda y
  validación agregada; no es necesaria sin medición que rechace mutex por empresa.
- REPEATABLE READ/SERIALIZABLE global: cambia semántica y retries de todos los módulos;
  requeriría diseñar conflictos de serialización y COMMIT incierto más ampliamente.
- Saldo materializado en cuenta: válido constitucionalmente si coincide/recalcula,
  pero añade invariantes y no está justificado por evidencia de rendimiento.
- Advisory locks por hash: evitan fila pero introducen claves/colisiones/protocolo
  distinto; fila tenant estable es visible y suficiente.
- SELECT sin locks porque suma una query: no cubre respuestas de varias consultas ni
  checks de archivo/transferencia/void concurrentes.

## Consecuencias

Se serializa incluso caja de cuentas independientes en la misma empresa. Es un trade-off
consciente que se mide con cinco escritores y 20.000 movimientos, objetivos propuestos,
no rendimiento ya acreditado. No IO S3/HTTP bajo esos locks. Futuro cambio por contención
requiere revisión de snapshots/void/totales y ADR, no optimización silenciosa del código.
