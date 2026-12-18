# ADR-045: Libro por rol y coordinación financiera sin segunda autoridad

**Status**: Proposed (producto P-1 B/P-2/P-6/P-8 A registrado; diseño 007 pendiente de revisión/aprobación)
**Fecha**: 2026-12-18
**Origen**: spec 007 FR-001/003/004/010/011/012; complementa ADR-031/035/042/043.

## Contexto

003 ya tiene roles estables, RoleBalances bajo party/role lock y retiro con saldo
bloqueado.004 exige snapshot consistente bajo Project, fuente única y cero real
distinto de capacidad ausente.006 propone OperationDraft/tombstone/comando comunes
y caja derivada.005 consume un ApprovalLedger todavía provisional. Un libro duplicado
en Project, dos operaciones para un cobro o anular solo caja romperían esos límites.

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

party_roles es mutex del saldo de rol; no se agrega libro global CC. Escritores/void
toman categorías→party/roles→projects UUID→operaciones→CashBook→cuentas. Lectura
de rol usa su mutex; SnapshotInTx de proyecto usa Project ya tomado y no pide roles
ni caja. Todo escritor que altere esos agregados debe tomar sus respectivos locks.
RoleBalances no toma locks nuevos y no elimina RoleUsage. Vínculo histórico aun
anulado sigue fijando cliente/moneda; archivo no cancela dinero.

operation.owner identifica al coordinador completo: ledger para sus propias
operaciones, project para ongoing/ajuste, quote para aprobación.007 conserva las
fuentes/entradas/saldos, crea la cabecera con mandato tipado de ese coordinador;
004/005 completan revisión/cuotas/estado/audit/request en la misma tx. Esto propone
ampliar el catálogo de 006, sin editarlo como si ya estuviera aprobado. Aprobación
usa request completo de 005; correlación única en 007 impide doble efecto sin otro
recibo HTTP competidor. Anulación de fuente pasa por su coordinador completo.

COMMIT incierto se prueba por solicitud bajo mismo mutex en tx nueva con presupuesto
5 s; callback no se reejecuta automáticamente. Si no hay prueba, 503 recuperable,
conservar request; no operación inversa ni estado failed artificial. Los recibos
de Operador no contienen saldo/revisión/advertencia de caja ni otros roles.

## Fundamento

- Reusa mutex/contratos reales de 003/004 y aislamiento default del TxRunner.
- Conserva una autoridad sobre cada hecho: deuda 007, caja 006, cuotas 004, aprobación 005.
- Dueño completo evita bypass de cobros/ajustes/cuotas al anular desde cualquier pata.
- La unicidad de source bajo Project y guardas de existencia no dependen de neto 0.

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
- Snapshot proyecto que toma rol después: invierte orden con escritores role→project,
  puede deadlock; se descarta y se prueba ausencia de locks superiores.
- owner ledger para cualquier fuente y void directo: no representa coordinación
  completa de estado comercial/cuotas; requeriría dispatch secundario implícito.
- Outbox financiero o callback de compensación después de Commit: permite patas
  parciales y contradice atomicidad.

## Consecuencias

Se gana atomicidad/autoridad clara y se acepta bloquear operaciones del mismo rol,
validar prefijos y mantener disciplina de locks en consumidores futuros. Catálogo
owner/kind de 006, interfaces de 004 y consumidor 005 requieren deltas aprobados antes
de activarlos. Este ADR no cambia ADR Accepted ni aprueba 005/010. Integración real
aprobación 005 espera 004 F 7/F 8 y su retiro de plan; no la acredita un doble del puerto.
