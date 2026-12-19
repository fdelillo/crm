# ADR-042: Identidad común de operación y anulación íntegra entre libros

**Status**: Proposed
**Clarificaciones**: P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006;
el diseño sigue pendiente de revisión y aprobación.
**Fecha**: 2026-12-18 (deltas de integración de 007 incorporados el 2026-12-19)
**Origen**: spec 006 FR-006/007, plan DD-1/3/8/9/12; complementa ADR-001/029/035/036.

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

**Catálogo cerrado de dueños.** El dueño significa coordinador completo de la acción, no
la tabla donde vive una entrada. Cada dueño tiene una única puerta de anulación:

| Dueño | Puerta de anulación | Comprobante en el slot de la operación |
|---|---|---|
| cash, ledger | `POST /operations/{id}/void`, por dispatch al dueño | Admitido, con el permiso del dueño |
| project, quote | Ruta propia de su coordinador (004/005); la ruta común responde 409 | No admitido |

El catálogo describe el destino. La base solo acepta las parejas dueño-tipo de los
módulos instalados: 006 habilita cash, y cada consumidor amplía el CHECK con su propio
diseño aprobado y su migración. Todas las puertas usan el mismo tombstone único.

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
cualquier error revierte incluso tombstone y restauración. Una operación sin caja
recorre el mismo camino con referencias vacías: Apply no cambia ni audita nada de cash.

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

Reconcilia el dueño que registró el comando, esperando una fila que cumple dos
condiciones: existía confirmada antes de la tx original, y esa tx la tomó antes de su
primera escritura y la retuvo hasta terminar. Es CashBook para cash y el rol del tercero
para ledger. Para los coordinadores es el proyecto, salvo en el alta de un proyecto en
curso: ese comando crea el proyecto, así que espera el rol customer del pedido. Obtener la
fila prueba que la tx original terminó entera, también su parte de caja. Por eso ledger no
necesita bloquear CashBook ni 006 publica un puerto para esperarlo.

El slot de comprobantes es uno por operación y pertenece a cash (tabla, publicación,
retiro, reconciliación y limpieza) para operaciones de dueño cash o ledger. El catálogo
fija el permiso: money_accounts.manage para cash y party_finances.manage para ledger,
ambos exclusivos del Administrador en la matriz actual.

## Fundamento

- Mantiene una autoridad por hecho sin duplicar saldos en project ni en caja.
- Un tombstone común impide que una pata siga contando tras anular la acción completa.
- Interfaces InTx y dependencias Go directas conservan atomicidad del monolito.
- Resultado incierto describe transporte/confirmación, no una operación failed persistida.
- Una sola puerta por dueño evita dos caminos con guardas distintas para el mismo hecho.
- Un slot común evita una segunda tabla, protocolo S3 y barrido iguales en 007.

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
- Delegar también project y quote desde la ruta común: duplica la puerta que 004 ya
  registra con sus permisos y obliga a mantener y probar dos veces las mismas guardas.
- Comprobantes propios de 007: otra tabla, cuatro rutas y otra limpieza para la misma
  garantía; se descarta por costo sin beneficio.
- Puerto de cash para esperar CashBook desde otro dueño: innecesario si el dueño retiene
  su fila superior, y esperaría toda la caja de la empresa en vez de un solo rol.
- Esperar la fila que crea el propio comando: otra tx no la ve mientras el COMMIT está en
  vuelo, así que el SELECT devuelve cero filas en vez de esperar y no prueba nada.

## Consecuencias

Se gana correlación/anulación/reenvío únicos con costo de un módulo pequeño compartido
y disciplina de participantes. El SQL de lectura debe aplicar la misma vigencia. La
tabla de comprobantes de cash guarda evidencia de otro dueño, y publicarla serializa un
instante la caja de la empresa. Anular una operación sin caja también toma CashBook; se
acepta a cambio de un único protocolo. Un dueño que escriba antes de tomar su fila
superior, o que espere una fila creada por el mismo comando, invalidaría la
reconciliación: es una regla que cada spec debe probar. 007
revisa y aprueba la frontera antes de integrarla; 004 fases 7/8 y aprobación 005 esperan
sus implementaciones reales y tests conjuntos. Este ADR no reemplaza ADR-035 ni aprueba
007: P-1 A quedó registrada el 2026-12-18 y el diseño sigue pendiente de revisión y
aprobación antes de implementar. No modifica ADR Accepted.
