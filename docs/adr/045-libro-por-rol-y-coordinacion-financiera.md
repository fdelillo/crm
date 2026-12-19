# ADR-045: Libro por rol y coordinación financiera sin segunda autoridad

**Status**: Proposed (producto P-1 B/P-2/P-6/P-8 A registrado; correcciones de revisiones de diseño 1 y 2 aplicadas; diseño 007 pendiente de revisión/aprobación)
**Fecha**: 2026-12-19
**Origen**: spec 007 FR-001/003/004/010/011/012; complementa ADR-031/035/042/043.

## Contexto

003 ya tiene roles estables, RoleBalances bajo party/role lock y retiro con saldo
bloqueado. 004 exige snapshot consistente bajo Project, fuente única y cero real
distinto de capacidad ausente. 006 propone OperationDraft/tombstone/comando comunes,
caja derivada, CashBook como única fila de caja bloqueable y un protocolo de anulación
Prepare → Validate → MarkVoided → Apply en el que solo cash escribe sus tablas. 005
consume un ApprovalLedger todavía provisional. Un libro duplicado en Project, dos
operaciones para un cobro o anular solo caja romperían esos límites.

PostgreSQL exige privilegio UPDATE sobre alguna columna para tomar un row lock. Las
tablas de hechos de 007, `operations` y sus tablas hermanas tienen solo SELECT/INSERT;
`party_roles` tiene UPDATE por columna (migración 00011) y DD-40 de 001/003 solo admite
FOR NO KEY UPDATE sobre ella.

## Decisión

Se propone ledger con PartyLedger único por tenant/party/role/currency y entradas
inmutables firmadas. Saldo y estado son derivados; mismo tombstone de operation
excluye todos los efectos. Cada cobro/pago crea una sola cabecera/tx y agrega caja
por PostInTx, incluyendo medios mixtos con ambos importes originales. Nunca tasa.

La decisión de producto P-1 B (2026-12-18) limita PartyOpening a customer/supplier:
residual confirmado no cero, una vigente por libro, sin caja/costo, corrección por
anulación y otra apertura. Employee/partner parten de cero, sin migración de
adelantos/aportes previos mediante saldo inicial. Intentarlo en un recurso propio
autorizado rechaza 422 validation_failed, FieldErrors role=invalid_value, sin hechos.
P-5 A mantiene cargos/pagos/adelantos y aportes/retiros reales, incluidos excedentes;
no requiere apertura para originarlos. Lenguaje, consulta y acumulados de A siguen
aplicando a todos los roles/monedas. Registrar estas respuestas no acepta este ADR.

**Locks.** La fila `party_roles` del rol de la operación es el mutex del saldo de rol y
el «lock de operación» de 007: cada operación propia tiene exactamente un rol. No se
agrega libro global CC, ni lock de operación, ni lock de cuenta. Orden: categorías UUID
→ parties UUID → party_roles → contador (alta 004) → projects UUID → CashBook (lo toma
cash) → hechos/audit/comando, siempre FOR NO KEY UPDATE. Ninguna query de ledger bloquea
tablas de 007, `operations` ni `cash_books`. Lectura de rol usa su mutex; SnapshotInTx
de proyecto usa Project ya tomado y no pide roles ni caja. Todo escritor que altere esos
agregados debe tomar sus respectivos locks. RoleBalances no toma locks nuevos y no
elimina RoleUsage. Vínculo histórico aun anulado sigue fijando cliente/moneda; archivo
no cancela dinero.

**Dueños.** operation.owner identifica al coordinador completo: ledger para sus propias
operaciones, project para ongoing/ajuste, quote para aprobación. 007 conserva las
fuentes/entradas/saldos, crea la cabecera con mandato tipado de ese coordinador;
004/005 completan revisión/cuotas/estado/audit/request en la misma tx. Esto propone
ampliar el catálogo de 006, sin editarlo como si ya estuviera aprobado. Aprobación
usa request completo de 005; correlación única en 007 impide doble efecto sin otro
recibo HTTP competidor. Cada dueño tiene una sola puerta de anulación: ledger por
`POST /operations/{id}/void` de 006; project y quote por sus rutas propias, y la ruta
de 006 responde 409 para ellos (delta propuesto a 006).

**Anulación.** ledger sigue el protocolo de 006 completo, también en operaciones sin
caja: PrepareVoidInTx → locks → guardas → ValidateVoidInTx (CashVoidPlan) →
MarkVoidedInTx (VoidToken) → ApplyVoidInTx, donde cash restaura cuentas archivadas,
sube revisiones y audita. ledger no escribe tablas de cash.

**COMMIT incierto.** Se prueba por solicitud en tx nueva con presupuesto 5 s, después
de tomar la misma fila que el intento original tomó antes de escribir y retuvo hasta su
fin. Obtenerla prueba que terminó, caja incluida; así ledger no necesita bloquear
CashBook ni pedir un puerto nuevo a 006 (resuelve N-2 de la revisión 2 de 006). Esa fila
tiene que existir confirmada desde antes del intento; una fila creada por el propio
comando no es visible para otra tx hasta su COMMIT y no sirve:

- comandos y anulaciones propios de ledger: `party_roles` de su rol;
- alta de proyecto en curso (coordina 004): `party_roles` customer del `customer_id` del
  pedido, que 004 toma antes del contador y de insertar el Project. Nunca el Project
  nuevo. Se toma sin rechazar clientes archivados después del COMMIT;
- ajuste, aprobación y sus anulaciones, y anular el alta en curso: el Project, que ya
  existía.

Callback no se reejecuta. Sin prueba, 503 recuperable, conservar request; no operación
inversa ni estado failed artificial. Los recibos de Operador no contienen saldo/revisión/
advertencia de caja ni otros roles.

## Fundamento

- Reusa mutex/contratos reales de 003/004 y aislamiento default del TxRunner.
- Conserva una autoridad sobre cada hecho: deuda 007, caja 006, cuotas 004, aprobación 005.
- Dueño completo con una sola puerta evita bypass de cobros/ajustes/cuotas al anular y
  duplicar guardas o permisos.
- La unicidad de source bajo Project y guardas de existencia no dependen de neto 0.
- Solo se bloquean filas que el rol de runtime puede bloquear; el mismo lock sirve para
  escribir, leer y reconciliar.
- Con una fila preexistente, la ausencia del request después de obtenerla prueba el
  rollback también cuando el comando crea su recurso raíz.

## Alternativas consideradas

- Apertura general también para employee/partner (P-1 A de 007): simplifica migrar
  adelantos/aportes anteriores, pero el usuario eligió B y acepta partir de cero
  en esos roles; no se traslada el saldo con hechos ficticios.
- Saldo en Party/Project: segunda autoridad y reconciliación de dinero sin necesidad;
  descartada por ADR-035/Constitución IV.
- Libro universal para caja y CC: cambia límites aprobados y requiere otro diseño;
  P-1 A de 006 conserva libros separados, no se reabre por este ADR.
- Mutex CC por tenant: consistente, pero agrega serialización y nuevo nivel de lock;
  party_role ya cumple agregado de rol y Project protege snapshots respectivos.
- Lock sobre `operations` o sobre filas de hechos: el rol de empresa no tiene UPDATE
  en esas tablas y el lock falla; darle UPDATE solo para bloquear abre una escritura que
  los hechos inmutables no deben admitir.
- FOR SHARE en lectores de rol: dejaría leer en paralelo, pero DD-40 lo prohíbe y su
  test falla; cambiarlo es un delta a 003.
- `AwaitCashBookInTx` en 006 para reconciliar: funciona, pero agrega un puerto solo para
  esto y espera toda la caja de la empresa en vez de un rol.
- Reconciliar el alta en curso con el Project nuevo: la fila no se ve hasta el COMMIT y
  tampoco existe tras un ROLLBACK, así que no se distinguen los dos casos. Con el contador
  de proyectos pasa lo mismo en el primer proyecto de la empresa, que lo crea en esa tx.
  `tenant_settings` existe antes, pero haría esperar a toda la empresa.
- Snapshot proyecto que toma rol después: invierte orden con escritores role→project,
  puede deadlock; se descarta y se prueba ausencia de locks superiores.
- owner ledger para cualquier fuente y void directo, o que 006 delegue también en
  project/quote: no representa coordinación completa de estado comercial/cuotas o
  duplica permisos y guardas en dos puertas.
- Outbox financiero o callback de compensación después de Commit: permite patas
  parciales y contradice atomicidad.

## Consecuencias

Se gana atomicidad/autoridad clara y se acepta bloquear operaciones y lecturas del
mismo rol, validar prefijos y mantener disciplina de locks en consumidores futuros.
Todo comando futuro que cree su recurso raíz debe nombrar qué fila anterior espera para
reconciliar. Una anulación sin caja también toma CashBook a través del protocolo único.
Catálogo owner/kind de 006, su respuesta 409 para project/quote, interfaces y
reconciliación del alta en curso de 004 y consumidor 005 requieren deltas aprobados antes
de activarlos. Este ADR no cambia ADR Accepted ni aprueba 005/010. Integración real
aprobación 005 espera 004 F 7/F 8 y su retiro de plan; no la acredita un doble del puerto.
