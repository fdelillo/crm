# ADR-042: Identidad común de operación y anulación íntegra entre libros

**Status**: Proposed
**Clarificaciones**: P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006;
el diseño sigue pendiente de revisión y aprobación.
**Fecha**: 2026-12-18
**Origen**: spec 006 FR-006/007, plan DD-1/3/8; complementa ADR-001/029/035/036.

## Contexto

Caja pertenece a 006, cuentas corrientes a 007 y el costo al hecho que lo origina. Un
cobro posterior debe aumentar caja y reducir deuda en una sola transacción y anularse
entero. 004 exige autoridad única del libro de 007 sobre finanzas de proyectos; 005
consume puertos de aprobación todavía provisionales. No se puede confirmar una pata
y esperar sincronizar la otra ni diseñar una tabla universal que cambie esos límites.

## Decisión

Se propone una base mínima internal/operation propiedad documental de 006: cabecera
inmutable (identidad, dueño, tipo, autor, fecha), comandos repetibles y anulación
append-only única por operación. CashMovement y LedgerEntry permanecen en módulos y
libros separados; ambos referencian esa identidad y consideran vigente lo que no tiene
tombstone. 006 no define ni implementa DDL/reglas de CC, compras o aprobaciones.

Cada acción tiene un dueño completo. cash construye/anula sus directos/aperturas/
transferencias/arqueos; 007 diseñará cobros/pagos con una única db.Tx y llama PostInTx
de caja sin abrir otra transacción ni crear otra operación. Dispatch de anulación
al dueño exige todos sus participantes y guardas. Falta de módulo que nunca se instaló
es capacidad ausente; datos de dueño instalado sin adaptador impiden arranque/operación,
nunca autorizan anulación parcial. 008 libera conciliaciones en la misma tx; 010
impone dependencias y trata rechazo como nuevo hecho, no tombstone del cobro original.

El dueño no recibe permiso para escribir tablas de otro módulo. Para anular efectos
de caja, tanto dueños externos como cash usan PrepareVoidInTx → ValidateVoidInTx →
ApplyVoidInTx de cash. El primer método reúne referencias inmutables antes de locks;
Validate toma CashBook tras los locks superiores, revalida y devuelve CashVoidPlan
opaco de esa tx/tenant/actor/operación. operation.MarkVoidedInTx inserta el tombstone
y devuelve VoidToken opaco con la misma identidad y evidencia de inserción nueva o
previa. Apply verifica plan/token bajo CashBook y aplica solo las tablas/audit de
cash: activity_revision una vez por cuenta, restauración de archivada si queda con
saldo, revision de la restauración y account.restored. Devuelve ids/revisiones y
advertencias para el recibo. El dueño aplica sus otros efectos y comando en esa tx;
cualquier error revierte incluso tombstone y restauración.

Plan/token no son UUID reconstruibles ni reutilizables fuera de su tx/actor/operación.
Repetir el mismo par en la misma tx recupera resultado sin repetir efectos; replay
y tombstone ya existente son no-op y conservan primera razón/autor. El dueño externo
nunca escribe money_accounts ni auditoría de cash. Una única ruta para anulaciones
propias y ajenas evita que 007 olvide invalidar arqueos o restaurar una cuenta. La
ruta HTTP común exige movements.void; cada dueño valida los demás permisos de su
operación completa, sin exigir permiso de caja a una operación sin caja.

Cada comando mutante tiene request_id, actor y huella tipada/versionada; el recibo
inmutable conserva ids/revisiones/status/advertencias sin saldo ni cuerpos sensibles.
Mismo request/cuerpo/actor recupera el resultado aunque luego se archive/anule; distinto
conflicto. COMMIT incierto se reconcilia en nueva tx bajo mutex estable y request;
solo prueba permite concluir commit/rollback. Si no se puede probar, 503 recuperable y
mismo request, sin retry automático del callback ni compensación de dinero inventada.

## Fundamento

- Mantiene una autoridad por hecho sin duplicar saldos en project ni en caja.
- Un tombstone común impide que una pata siga contando tras anular la acción completa.
- Interfaces InTx y dependencias Go directas conservan atomicidad del monolito.
- Resultado incierto describe transporte/confirmación, no una operación failed persistida.

## Alternativas consideradas

- Libro único polimórfico: aumenta conceptos y cambia frontera de ADR-035; requiere
  aprobación explícita y diseño conjunto, no lo decide 006 por su cuenta.
- Operaciones independientes caja/CC coordinadas por outbox: permite confirmaciones y
  anulaciones parciales, contradice Constitución IV.
- Cabecera y movimientos mínimos de CC en 006: invade 007 y congela su modelo sin revisión.
- Bloquear toda caja hasta construir 007: opción B de P-1, válida pero posterga primera
  entrega autónoma. La opción A elegida permite caja usable sin afirmar integración real de 007.
- Devolver cuentas a restaurar y delegar esas escrituras al dueño externo: viola
  ADR-001 y deja revisión/audit de caja sin autoridad; cash aplica sus efectos por puerto.
- Un hook de caja después de COMMIT: permite arqueo obsoleto y archivo con saldo en
  un estado confirmado; los efectos deben compartir la misma tx.
- Marcar cada fila voided con UPDATE: más estados que mantener, permite parcialidad;
  se prefiere evidencia append-only común y hechos sin UPDATE/DELETE.

## Consecuencias

Se gana correlación/anulación/reenvío únicos con costo de un módulo pequeño compartido
y disciplina de participantes. El SQL de lectura debe aplicar la misma vigencia. 007
revisa y aprueba la frontera antes de integrarla; 004 fases 7/8 y aprobación 005 esperan
sus implementaciones reales y tests conjuntos. Este ADR no reemplaza ADR-035 ni aprueba
007: P-1 A quedó registrada el 2026-12-18 y el diseño sigue pendiente de revisión y
aprobación antes de implementar. No modifica ADR Accepted.
