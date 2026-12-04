# ADR-031: Terceros: agenda única con roles como filas, retiro lógico y contrato con las cuentas corrientes

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 003, 2026-12-04)
**Fecha**: 2026-12-04
**Origen**: spec 003 (`specs/003-terceros/plan.md`, DD-2, DD-3, DD-4, DD-16); lo usan las specs 004 a 010

## Contexto

La spec 003 crea la agenda de terceros: una persona o empresa puede ser a la vez cliente,
proveedor, empleado y socio. Las specs siguientes la van a **referenciar** con FK: el cliente de un
proyecto (004), el destinatario de un presupuesto (005), el tercero opcional de un movimiento de
caja (006), las cuentas corrientes **por tercero, rol y moneda** (007), los terceros de los
reportes (009) y el cliente de origen y el proveedor endosatario de un cheque (010).

La spec decide (P-7, P-8): los terceros no se eliminan, solo se archivan; quitar un rol conserva su
historia, y volver a asignarlo recupera la misma cuenta corriente; no se puede quitar un rol con
saldo distinto de cero. Esa última regla depende de 007, que todavía no existe, y es una carrera:
"quitar el rol" y "registrar un movimiento en la cuenta de ese rol" pueden ocurrir a la vez.

A diferencia de la configuración de 002 (ADR-028), un tercero **tiene datos personales** (nombre,
DNI, teléfonos, email, dirección).

Fuerzas: integridad referencial entre specs; historia financiera completa (principio IV); que el
módulo de terceros no lea tablas de otros módulos (ADR-001); que la regla del saldo se pueda
sostener cuando llegue 007 sin rediseñar 003.

## Decisión

1. **Agenda única con los roles como filas.** Una tabla `parties` con los datos de contacto y una
   tabla `party_roles` con una fila por tercero y rol (`UNIQUE (tenant_id, party_id, role)`, roles
   `customer`, `supplier`, `employee`, `partner`). Los datos propios de un rol viven en su fila (en
   003, el dato de referencia del empleado).
2. **Retiro lógico, sin borrado físico.** Ningún rol de runtime tiene `DELETE` sobre `parties` ni
   sobre `party_roles`. Un tercero se **archiva** (`archived_at`) y se restaura. Un rol se **quita**
   (`removed_at`) y, al volver a asignarlo, se reactiva **la misma fila**: las cuentas corrientes
   que la referencian siguen siendo las mismas.
3. **Destinos de FK para las specs siguientes** (FK compuestas con `tenant_id`, INV-07 de 001):
   - `parties(tenant_id, id)` cuando la referencia es al tercero sin rol (p. ej. el tercero opcional
     de un movimiento de caja de 006);
   - `party_roles(tenant_id, party_id, role)` cuando la operación pertenece a un rol: cuentas
     corrientes (007), cliente de un proyecto (004), cheques (010).
   Las columnas de esas claves (`party_id`, `role`) son inmutables por privilegio de columna.
4. **Protocolo de locks.** Las filas de `parties` y `party_roles` se bloquean solo con
   `FOR NO KEY UPDATE` (DD-40 de 001). Orden: `parties` → `party_roles`. **Toda operación que cambia
   el estado de un rol o el saldo de una cuenta corriente de ese rol toma primero el lock de su fila
   de `party_roles`.** Quitar un rol consulta los saldos **dentro de la misma transacción y después
   de ese lock**.
5. **Puerto hacia las cuentas corrientes.** `party` declara la interfaz que necesita
   (`party.RoleBalances`: los saldos distintos de cero de un rol, por moneda, leídos con el `db.Tx`
   de la operación). En 003 la satisface una implementación que no encuentra saldos (no existen
   cuentas corrientes); 007 aporta la real y `internal/app` la conecta. `party` no importa el
   módulo de cuentas corrientes.
6. **Datos personales.** Archivar conserva los datos personales. Si hiciera falta suprimirlos a
   pedido del titular, se resolverá con anonimización en un ADR nuevo (fuera del MVP).

## Fundamento

- Con los roles como filas, la cuenta corriente "por tercero, rol y moneda" tiene una FK real hacia
  el rol, y una persona con dos roles es **un** registro de contacto.
- El retiro lógico mantiene resolubles todas las referencias de 004 a 010 y evita que la regla
  dependa de saber si hay referencias en tablas de otros módulos (que `party` no puede leer).
- Reactivar la misma fila hace que "volver a asignar un rol" recupere su historia sin migrar nada.
- Con el lock de la fila del rol en ambos lados, "quitar el rol" y "registrar un movimiento" se
  serializan: la consulta de saldos ve todo lo confirmado y nada nuevo entra hasta el `COMMIT`.
  `FOR NO KEY UPDATE` choca consigo mismo pero no con el `FOR KEY SHARE` de las FK, así que las
  inserciones que solo referencian el rol no se bloquean (DD-40 de 001).
- La interfaz del lado del consumidor (ADR-001) evita el ciclo `party` ↔ cuentas corrientes: 007
  depende de `party`, y `party` solo conoce una interfaz propia.

## Alternativas consideradas

- **Booleanos en `parties`** (`is_customer`, `is_supplier`…): una FK no puede apuntar a un
  booleano; los datos propios de un rol quedan mezclados con los de contacto.
- **Una tabla por rol** (`customers`, `suppliers`…): una persona con dos roles duplica sus datos de
  contacto, y la búsqueda y los duplicados recorren cuatro tablas.
- **Roles en un `text[]` de `parties`**: sin FK posible hacia un rol, ni lugar para sus datos.
- **Borrar la fila del rol al quitarlo**: rompe las FK de las cuentas corrientes o, con
  `ON DELETE CASCADE`, borra historia financiera.
- **Eliminar terceros sin referencias** (`ON DELETE RESTRICT`): exige conocer referencias de cuatro
  specs, explica un error distinto según la antigüedad de la empresa y contradice el retiro único
  de ADR-028.
- **Que 007 decida sola si un rol se puede quitar** (sin puerto en 003): la operación es de `party`;
  sin puerto, 007 tendría que interceptar un caso de uso ajeno o duplicar el endpoint.
- **`SERIALIZABLE` o *advisory locks*** para la carrera del saldo: descartados en 001 (R-16) por
  reintentos y por no agregar nada frente al lock de una fila propia.

## Consecuencias

- Ganás: referencias siempre resolubles; la historia de cada rol sobrevive a quitarlo; la regla del
  saldo queda decidida (interfaz y locks) antes de que exista 007.
- Aceptás: las tablas acumulan terceros archivados y roles quitados; 004 a 010 tienen que tratar un
  tercero archivado o un rol quitado al ofrecer opciones (no se ofrecen para operaciones nuevas);
  **007 se compromete a tomar el lock de la fila del rol antes de mover el saldo de su cuenta** y a
  satisfacer `party.RoleBalances`; un pedido de supresión de datos personales necesita un ADR nuevo.
- Relación con ADR-028: aplica la misma idea (sin borrado físico, destinos de FK estables) a una
  entidad con datos personales; ADR-028 no cambia.
