# ADR-046: Aplicaciones estables de pago y costos en el hecho de origen

**Status**: Proposed (producto 007 P-3/P-4/P-5/P-6 A registrado; diseño pendiente de revisión/aprobación)
**Fecha**: 2026-12-18
**Origen**: spec 007 FR-005/006/007/011/014, ADR-035, modelo de dominio.

## Contexto

El cliente ya eligió aplicar pagos a compras antiguas con selección opcional. Una
compra puede costear varios proyectos y pagarse después/en otra moneda. Si pagar
crea costo de nuevo, el margen duplica el devengo. Si anular una compra recalcula
FIFO de toda la historia, cambia qué compra canceló un pago sin decisión del usuario.

## Decisión

Se proponen PaymentApplication append-only por pago/compra/importe en moneda del
libro proveedor, con suma≤pago y≤pendiente de cada compra bajo party/role lock.
FIFO ordena fecha compra/registro/id, no vencimiento, solo compras no posteriores
al pago, mismo proveedor/moneda. Selección explícita permite parcialidad/resto a
cuenta. Anticipo no se aplica solo a compra nueva; no se ofrece reasignación en 007.

Aplicación computa solo si compra y pago siguen vigentes. Void compra deja pago
y caja vigentes a cuenta y conserva aplicación histórica; void pago reabre compras.
No se mueve aplicación a otra compra ni se escribe otro pago inverso. Compra de
contado aplica solo a su devengo dentro de la operación única, no a compras viejas.

El costo pertenece Purchase/EmployeeCharge o gasto directo 006 en moneda original,
0…100 proyectos, importes o porcentajes uniformes, mitad arriba, suma≤origen y
cada costo positivo. Nunca en pago, aporte, retiro ni transferencia. Guardas y
snapshots de costo usan Project lock; historia aun anulada bloquea cambio identidad.
004 F 9 compone fuentes 006/007 y convierte solo al consultar margen con referencia
transitoria. Ni CostAllocation ni aplicación guardan tasa.

Categoría de pago sugerida es la de una compra única si sigue activa; en otro caso
supplier_payments por clave. Elegida/sugerida se fija al confirmar y no reescribe
costo. Preflight toma categorías necesarias antes de rol; revalida candidato bajo
rol y rechaza 409 si necesitaría categoría nueva no bloqueada, sin lock tardío.

P-5 A queda registrada el 2026-12-18 sin cambios: cargo al empleado y pago/adelanto,
aporte/retiro de socio, con excedentes permitidos y sin liquidación/utilidades.
P-1 B limita únicamente el saldo inicial general: empleado/socio parte de cero y
no admite migración de adelantos/aportes previos mediante apertura. Las operaciones
reales conservan sus signos/medios/costos al origen; no se crea un devengo ni caja
ficticios para eludir la restricción. Socio expone aportado/retirado/neto por moneda
sin campo opening. Estas respuestas de producto no aceptan este ADR.

## Fundamento

- Pendiente y saldo general tienen significados distintos sin duplicar dinero.
- La evidencia explica pagos/anulaciones y reproduce historia sin re-FIFO oculto.
- Costo al origen mantiene margen antes de pagar y no lo duplica al cancelar deuda.
- La categoría de sistema sigue renombrable y tipo estable de ADR-028.

## Alternativas consideradas

- Solo saldo proveedor, sin aplicaciones: no permite compras pendientes ni proyección
  por vencimiento de 009; pierde FR-006.
- Re-FIFO de toda historia: simplifica recálculo pero reasigna decisiones anteriores;
  opción C de P-4 no recomendada.
- Aplicar por vencimiento: útil para tesorería pero contradice «compra más antigua»;
  vencimiento sigue siendo información/proyección.
- Aplicar anticipos al cargar compra: reduce pasos, cambia aplicación sin confirmar;
  requeriría nuevo caso de uso, no se introduce implícitamente.
- Guardar pendiente/saldo o UPDATE aplicaciones al void: más invariantes y pérdida
  de evidencia; se deriva desde hechos/tombstones.
- Costo al pagar/moneda proyecto convertida: duplica o posterga costo y pierde importe
  original; contradice modelo/ADR-035.
- Repartir residuos porcentuales automáticamente: asigna centavos no informados;
  se exige corregir por importes si mitad arriba produce cero/exceso.

## Consecuencias

Se aceptan anticipos explícitos sin reasignación automática y conflictos 409 ante
candidatas concurrentes; se gana explicación estable de cada pendiente/costo. 010
deberá diseñar liberación/compensación por parte rechazada con ambos importes
originales; no se fija su DDL aquí. 009 consume pendientes por puerto, no copia FIFO.
