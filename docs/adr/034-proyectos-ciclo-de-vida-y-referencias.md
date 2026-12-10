# ADR-034: Ciclo de vida referenciable de proyectos y guardas de uso de configuración y clientes

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 004, 2026-12-09)
**Fecha**: 2026-12-09
**Origen**: spec 004, P-2/P-3, DD-3…DD-5; no modifica ADR Accepted.

## Contexto

002 retira etapas sin borrar filas y 003 conserva terceros y roles. 004 comienza a referenciarlos y debe evitar proyectos apuntando a una etapa no visible o a un cliente retirado durante el alta. Un cierre operativo no puede borrar deuda. El código vigente exige NO KEY UPDATE en destinos de FK y prohíbe leer stores ajenos.

## Decisión

Los proyectos se archivan/restauran, nunca se borran. Su estado cerrado deriva del tipo de etapa (won/lost), y se permite reabrir. La etapa actual de cualquier proyecto, incluso archivado, no se elimina ni cambia de tipo; solo una referencia histórica permite retirarla lógicamente. Nombres, colores y orden se pueden editar. Historial de cambios guarda snapshots de nombre/tipo y autor/fecha.

settings declara StageUsage y lo consulta bajo su lock tenant_settings antes de retirar/cambiar tipo. party declara RoleUsage y, después de LockPartyRole, bloquea quitar customer si tiene proyectos no archivados, incluidos cerrados. RoleBalances de 007 se conserva aparte: archivar un proyecto libera la guarda de uso, no un saldo pendiente. Archivar un tercero sigue permitido según 003; un proyecto existente conserva su historia, pero alta/reasignación/reapertura/restauración exige cliente y rol activos.

Cliente corregible solo antes de todo envío y sin vínculos comprometidos; desde primer presupuesto enviado queda fijo aun vencido/descartado/cancelado. Error de cliente: cancelar/anular lo correspondiente con motivo obligatorio en su dueño, archivar proyecto y crear otro; no transferir deuda. Moneda ajustable según P-3 sin vínculos monetarios comprometidos; guarda historial interno con anterior/nueva, autor/UTC y motivo obligatorio. En la misma tx 005 invalida aprobación de enviados/vencidos y revoca enlaces sin reescribir documentos; volver a moneda anterior no rehabilita. La reemisión y fechas propias de creación/envío/vencimiento quedan exigidas al borrador 005, sin diseñarlo aquí.

Los proveedores exponen métodos InTx, con NO KEY UPDATE y db.Tx explícito. Orden de referencia: tenant_settings → parties ordenadas por UUID → party_roles → proyecto. Guardas de uso hacen EXISTS sin bloquear proyectos. La numeración usa un contador por tenant, no UUID secuencial público.

## Fundamento

- Reutiliza las entidades decididas y no crea un pipeline por proyecto.
- Evita cambiar cientos de cierres al modificar el tipo de una etapa en configuración.
- La guarda de rol solo consulta projects; no necesita leer etapas ni crear ciclos de dependencia.
- Locks y chequeos dentro de la misma transacción eliminan la carrera entre validar y referenciar.
- No usar FOR UPDATE mantiene compatible el KEY SHARE que toma una FK; NO KEY UPDATE además respeta el barrido real del repositorio.

## Alternativas consideradas

- Borrar proyecto si no tiene movimientos: dos conceptos de retiro, consultas a todas las specs y más permisos; descartado por simplicidad.
- Trasladar todos los proyectos al retirar etapa: caso de uso masivo adicional, necesita diseño/aprobación separado; alternativa B de P-2.
- Permitir etapa actual retirada y agruparla aparte: conserva integridad pero degrada tablero/configuración; no recomendada.
- Permitir quitar cliente sin guarda: referencias históricas válidas, pero trabajos activos dejan de tener cliente operable.
- FOR SHARE como anticipa 003 §4.6: incompatible con rowlocks_test vigente; se respeta la invariante ejecutable y no se relaja silenciosamente.

## Consecuencias

Se conserva historia y se evitan cambios colaterales. Se acepta serialización breve por tenant al usar pipeline y por cliente al asignar trabajos. Hay que ampliar servicios y tests de 002/003 en una fase de integración, sin editar migraciones anteriores ni ADR-028/031 Accepted. P-2/P-3 fueron aprobadas; una decisión futura que cambie este ADR requiere otro que lo reemplace.
