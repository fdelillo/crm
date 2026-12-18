# ADR-046: Aplicaciones estables de pago y costos en el hecho de origen

**Status**: Proposed (producto 007 P-3/P-4/P-5/P-6 A e I-1 A registrados; diseño pendiente de revisión/aprobación)
**Fecha**: 2026-12-18
**Origen**: spec 007 FR-005/006/007/011/014/016, BR-05/BR-10, ADR-035, modelo de dominio.

## Contexto

El cliente ya eligió aplicar pagos a compras antiguas con selección opcional. Una
compra puede costear varios proyectos y pagarse después/en otra moneda. Si pagar
crea costo de nuevo, el margen duplica el devengo. Si anular una compra recalcula
FIFO de toda la historia, cambia qué compra canceló un pago sin decisión del usuario.

La revisión de diseño 1 mostró que, sin otra acción, un anticipo o un pago liberado
por anular una compra quedaba como crédito para siempre: la compra siguiente seguía
pendiente con saldo cero, y 009 proyectaría un pago esperado inexistente. La apertura
residual del proveedor tampoco participaba de las aplicaciones. El 2026-12-18 el
usuario eligió I-1 A: agregar «aplicar saldo a favor a compras».

## Decisión

Se proponen PaymentApplication append-only en moneda del libro proveedor, cada una con
la operación que la crea, un origen de crédito (pago o apertura deudora) y una deuda
destino (compra o apertura acreedora), nunca apertura→apertura. Por origen
Σ≤crédito y por destino Σ≤deuda, bajo party/role lock. Cuenta solo si origen, destino
y operación creadora siguen vigentes. Así, en cada libro proveedor, crédito disponible
− pendiente = saldo.

Pago automático: apertura acreedora primero (regla fija), después compras por fecha de
compra/registro/id, no vencimiento, solo deudas no posteriores al pago, mismo
proveedor/moneda. Selección explícita del pago: hasta 100 destinos, sin restricción de
fecha, parcialidad/resto a cuenta.

Aplicar saldo a favor: operación owner ledger sin caja, entradas ni costo, que solo crea
aplicaciones entre el crédito disponible y deudas pendientes. Modo automático (mismo
orden, sin restricción de fecha) o explícito (hasta 100 destinos que suman el importe).
Consume orígenes en orden fijo: apertura deudora y después pagos por fecha/registro/id.
Mismas guardas, lock de rol, idempotencia y anulación completa que un pago. Nunca se
ejecuta sola.

Void compra deja pago y caja vigentes a cuenta y conserva aplicación histórica; void
pago reabre compras, incluidas las cubiertas por una aplicación de saldo; void de una
aplicación de saldo reabre sus deudas y devuelve el crédito. Ninguna anulación mueve
aplicaciones a otra deuda ni escribe otro pago inverso. Compra de contado aplica solo a
su devengo dentro de la operación única, no a compras viejas, y su salida de caja lleva
la categoría de la compra.

El costo pertenece Purchase/EmployeeCharge o gasto directo 006 en moneda original,
0…100 proyectos, importes o porcentajes uniformes, mitad arriba, suma≤origen y
cada costo positivo. Nunca en pago, aporte, retiro, aplicación de saldo ni
transferencia. Guardas y snapshots de costo usan Project lock; historia aun anulada
bloquea cambio identidad. 004 F 9 compone fuentes 006/007 y convierte solo al consultar
margen con referencia transitoria. Ni CostAllocation ni aplicación guardan tasa.

Categoría de pago sugerida es la de la única compra cubierta si sigue activa; en otro
caso supplier_payments por clave. La explícita se bloquea antes del rol; la sugerida se
lee bajo el rol sin lock. Una categoría de sistema no se archiva, así que el respaldo
siempre existe, y archivar la de la compra en paralelo equivale a archivarla después
del pago. Elegida/sugerida se fija al confirmar y no reescribe costo.

P-5 A queda registrada el 2026-12-18 sin cambios: cargo al empleado y pago/adelanto,
aporte/retiro de socio, con excedentes permitidos y sin liquidación/utilidades.
P-1 B limita únicamente el saldo inicial general: empleado/socio parte de cero y
no admite migración de adelantos/aportes previos mediante apertura. Las operaciones
reales conservan sus signos/medios/costos al origen; no se crea un devengo ni caja
ficticios para eludir la restricción. Socio expone aportado/retirado/neto por moneda
sin campo opening. Estas respuestas de producto no aceptan este ADR.

## Fundamento

- Pendiente y saldo general tienen significados distintos sin duplicar dinero, y la
  igualdad crédito − pendiente = saldo los vuelve a unir de forma verificable.
- La evidencia explica pagos/anulaciones y reproduce historia sin re-FIFO oculto.
- La acción de saldo a favor resuelve el anticipo y la compra recargada sin violar P-4 A.
- Costo al origen mantiene margen antes de pagar y no lo duplica al cancelar deuda.
- La categoría de sistema sigue renombrable y tipo estable de ADR-028.

## Alternativas consideradas

- Solo saldo proveedor, sin aplicaciones: no permite compras pendientes ni proyección
  por vencimiento de 009; pierde FR-006.
- Re-FIFO de toda historia: simplifica recálculo pero reasigna decisiones anteriores;
  opción C de P-4 no recomendada.
- Aplicar por vencimiento: útil para tesorería pero contradice «compra más antigua»;
  vencimiento sigue siendo información/proyección.
- Aplicar anticipos solos al cargar compra (I-1 B): reduce pasos, cambia aplicación sin
  confirmar y contradice P-4 A; el usuario eligió la acción explícita.
- Netear el crédito solo en 009 (I-1 C): el pendiente por compra y la categoría sugerida
  seguirían mal.
- Tabla separada para las aplicaciones de saldo: dos lugares para la misma relación
  pago-compra y doble suma en el pendiente.
- Ordenar la apertura acreedora por su fecha junto con las compras: posible, pero el
  usuario la pidió primero; un corte residual de fecha reciente quedaría detrás de
  compras que ya representa.
- Guardar pendiente/saldo o UPDATE aplicaciones al void: más invariantes y pérdida
  de evidencia; se deriva desde hechos/tombstones.
- Preflight de categorías y 409 si el plan necesita otra: era correcto, pero agregaba
  un error y una prueba que no protegían ninguna garantía adicional.
- Costo al pagar/moneda proyecto convertida: duplica o posterga costo y pierde importe
  original; contradice modelo/ADR-035.
- Repartir residuos porcentuales automáticamente: asigna centavos no informados;
  se exige corregir por importes si mitad arriba produce cero/exceso.

## Consecuencias

Se aceptan anticipos que requieren una acción explícita para aplicarse y un modelo de
aplicaciones con columnas exclusivas de origen y destino; se gana explicación estable
de cada pendiente/costo y pendientes que cierran con el saldo. 010 deberá diseñar
liberación/compensación por parte rechazada con ambos importes originales; no se fija
su DDL aquí. 009 consume pendientes y crédito disponible por puerto, no copia FIFO.
