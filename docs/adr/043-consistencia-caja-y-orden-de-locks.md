# ADR-043: Saldos derivados y orden de locks compartido de caja

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 006, 2026-12-19)
**Clarificaciones**: P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006.
**Fecha**: 2026-12-18 (precisiones de la revisión 2 incorporadas el 2026-12-19)
**Origen**: spec 006 FR-005/007, SC-002; plan DD-2/4/7; complementa ADR-029/031/035.

## Contexto

La Constitución exige saldos derivados y consistencia exacta. TxRunner usa aislamiento
por defecto: una transacción con varias lecturas no garantiza por sí sola una foto
coherente. 004 ya sincroniza lectores/escritores de costo/finanzas con LockProject;
003 fija party → role y 002 las referencias estables con NO KEY UPDATE. Transferir,
archivar a saldo cero, anular retroactivo y consultar panel deben coordinarse.

## Decisión

Se propone CashBook, una fila propia de cash por empresa, sin importes ni contador.
Su lock_anchor boolean es constante true (NOT NULL/CHECK true), con UPDATE solo de
esa columna para permitir row locks de PostgreSQL y sin UPDATE por comando. No se
agregan privilegios de UPDATE a operations, operation_voids ni operation_commands;
esas tablas son SELECT/INSERT y nunca son destino de locking clauses.

Escritores de caja, publicación/retiro/reconciliación de comprobantes toman esa fila
CashBook FOR NO KEY UPDATE. Lectores interactivos de panel/ficha/historial/preview
toman FOR SHARE y pueden coexistir entre sí, sin promover luego a escritura. El
mismo lock en publicación y reconciliación obliga a esperar la tx en vuelo antes
de interpretar ausencia de request como rollback. No se hace IO S3 bajo el lock.
Se calculan saldos desde movimientos sin tombstone y no se persiste caché. No locks
adicionales de money_accounts: CashBook ya excluye sus mutaciones; se conserva
activity_revision por cuenta para arqueo y revision de metadatos, no del libro.

El cálculo canónico de saldos está separado de la toma del lock. Recibe una db.Tx que
quien llama ya coordinó y no contiene ninguna cláusula de lock: el servicio interactivo
toma CashBook FOR SHARE y después calcula; un escritor toma FOR NO KEY UPDATE y calcula;
el control diario calcula dentro de su foto sin tomar ningún lock.

Orden total: settings/categorías UUID → parties/roles ordenados → contador de alta
si corresponde → projects UUID → subrecursos comerciales propios bloqueables →
CashBook → hechos/audit/comando. Una spec que necesite un subrecurso debe identificar
su fila y sus privilegios; operations no lo es. Anulación prepara todas las
referencias inmutables sin locks, toma niveles en orden y revalida. No descubre luego
otro proyecto/rol superior. PostInTx y ApplyVoidInTx respetan ese protocolo. Costos
de 004 se leen bajo Project lock sin CashBook; sus escritores toman todos los
proyectos en UUID ascendente antes de caja.

CashBook es el mutex de reconciliación de los comandos de cash. Un dueño externo
reconcilia los suyos con su propia fila superior, tomada antes de su primera escritura
(ADR-042), y nunca bloquea CashBook por su cuenta.

Bajo CashBook se comprueban saldos finales, todos los prefijos cronológicos afectados,
total actual por moneda y revisiones de cuentas. Esas validaciones se conservan por
M-3 (2026-12-18); se mide primero su recálculo completo si B703 supera 500 ms. Costos
propios de 006 se comprueban bajo Project; el control combinado con 007 es requisito
de integración pendiente de DD-4 y no garantía de 006 sola. Toda respuesta debe caber
en rango ADR-029; intermedios enteros comprobados, nunca float/numeric. Anulación
fuera de rango se rechaza íntegra; saldo negativo representable se permite y advierte.

La tarea diaria usa una tx REPEATABLE READ READ ONLY del rol empresa sin row locks.
PostgreSQL rechaza toda cláusula de lock de fila en una tx READ ONLY; por eso el
cálculo no puede tomarla por dentro. El nuevo puerto db.TenantReadSnapshots se
implementa en fase 7: fija opciones en BEGIN antes de setRole y su SELECT, preserva SET
LOCAL y callback a lo sumo una vez. No altera InTenantTx ni aislamiento global. Todos
los puertos de lectura usan esa misma tx y sus tablas propias. Recalcula
independientemente, sin bloquear caja hasta 60 s, sin reparar hechos ni presentar
corrida parcial como cero anomalías.

## Fundamento

- Es suficiente para escala pyme propuesta y compatible con TxRunner real sin cambiar
  aislamiento global de 001 ni añadir otro framework transaccional.
- Orden de Project locks por UUID evita inversiones reales entre costo e identidad.
  Quitar locks de cuentas evita coordinación redundante bajo el mismo mutex de empresa.
- SHARE permite lectores concurrentes; snapshot de consistencia evita retener el mutex
  durante la comprobación completa.
- No cachear elimina invalidaciones, escrituras dobles y reconciliación de importes.
- Validar prefijos evita que retroactividad deje un historial imposible de serializar.
- Un solo cálculo, con tres formas de coordinarlo, permite que el control diario
  verifique el mismo código que usa el panel y no una copia.

## Alternativas consideradas

- Solo locks por cuenta: reduce contención pero complica panel/totales por moneda y
  validación agregada; no es necesaria sin medición que rechace mutex por empresa.
- REPEATABLE READ/SERIALIZABLE global: cambia semántica y retries de todos los módulos;
  requeriría diseñar conflictos de serialización y COMMIT incierto más ampliamente.
- Saldo materializado en cuenta: válido constitucionalmente si coincide/recalcula,
  pero añade invariantes y no está justificado por evidencia de rendimiento.
- Lock de operations para comprobantes: requiere privilegio UPDATE en PostgreSQL y
  rompería su inmutabilidad. Se elige CashBook existente frente a una nueva fila por
  operación o reconciliación con INSERT ON CONFLICT; es más simple y ya cubre comandos
  monetarios, a cambio de serializar brevemente publicaciones del mismo tenant.
- Conservar revisión de CashBook: no la consume ningún contrato; solo agrega escritura
  y desborde innecesarios. Se mantiene únicamente la revisión útil por cuenta.
- Advisory locks por hash: evitan fila pero introducen claves/colisiones/protocolo
  distinto; fila tenant estable es visible y suficiente.
- SELECT sin locks porque suma una query: no cubre respuestas de varias consultas ni
  checks de archivo/transferencia/void concurrentes.
- Lector canónico que toma FOR SHARE por dentro: falla en la tx READ ONLY del control;
  quitar READ ONLY o volver a retener el mutex 60 s perdería lo que esa foto garantiza.

## Consecuencias

Se serializan escritores de cuentas independientes y publicaciones breves de
comprobantes en la misma empresa; los lectores SHARE son compatibles. Es un trade-off
consciente que se mide con cinco escritores y 20.000 movimientos, objetivos propuestos,
no rendimiento ya acreditado. Como el cálculo no se protege solo, llamarlo sin lock ni
foto daría una lectura incoherente: los únicos llamadores admitidos son los tres
descritos y B701 lo comprueba. No IO S3/HTTP bajo esos locks. Futuro cambio por contención
requiere revisión de snapshots/void/totales y ADR, no optimización silenciosa del código.
