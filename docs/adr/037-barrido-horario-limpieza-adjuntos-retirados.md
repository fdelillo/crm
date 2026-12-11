# ADR-037: Barrido horario por empresa que limpia los adjuntos retirados con limpieza pendiente

**Status**: Accepted (aprobado por el usuario, 2026-12-10: opción A del planteo de la revisión 2 del PR #132)
**Fecha**: 2026-12-10 (redacción final 2026-12-11, antes del primer commit)
**Origen**: revisión 2 de Codex del PR #132, hallazgo P2 1; spec 004 NFR-004; plan 004 §12.2, §18 y §19. Complementa
ADR-036 sin reemplazarlo. Aplica ADR-001, ADR-005, ADR-010 y ADR-024 sin cambiarlos. Cambia una firma documentada en el
plan de 001 §11.1 (`app.PeriodicTasks`) y la descripción de `outbox.PeriodicTask` en esa misma sección.

## Contexto

ADR-036 decide que retirar un adjunto confirma primero la referencia como retirada (`removed_at`) y después borra el objeto
del almacén. Si el Delete falla, el archivo ya es inaccesible y la fila queda con la limpieza pendiente
(`object_deleted_at IS NULL`), "identificable para reintento por tenant".

NFR-004 pide que una limpieza física fallida se alerte y se reintente dentro de 7 días. Hoy eso se cumple solo cuando el
Delete falla con el proceso vivo: queda el evento `attachment_cleanup_failed`, que trae empresa, proyecto y archivo, y un
Administrador reenvía el `DELETE`. Hay un caso que no queda cubierto: si el proceso termina **entre el COMMIT del retiro y el
Delete** (por una caída o porque el apagado corta el pedido al vencer `ShutdownTimeout`), no hay evento ni contador. Ese
pendiente solo aparece en la lista administrativa **de su proyecto**, y nada indica qué proyecto revisar. Un archivo retirado,
que puede tener datos personales, se queda en el *bucket* sin plazo.

Fuerzas en tensión:

- Plan 004 §12.2 aprobado: "sin worker ni privilegio global nuevo" y "no se pone una limpieza de todos los tenants en un
  scheduler sin diseñar su inventario/autorización".
- data-model §5 aprobado: "ninguna query de worker/sistema nueva ni BYPASSRLS". Contar los pendientes de todas las empresas
  de una vez necesita leer `project_attachments` sin empresa, y eso pide un *grant* y una *policy* nuevos para `crm_worker`.
- Ya existe lo necesario para no pedir permisos nuevos:
  - `ListTenantIDs` (`tenant/store/provisioning.sql`, `crm_worker`, con excepción en `queryrules`), usada por la reprovisión.
    Devuelve solo `tenants.id`.
  - El patrón de ADR-005: primero un rol de sistema que ve solo columnas de ruteo, después el rol de cada empresa. La
    reprovisión lo aplica en transacciones separadas; el `Dispatcher` del outbox, en la misma con `AsTenant`.
  - Las `outbox.PeriodicTask` que el `Dispatcher` de `crm serve` corre en serie con su apagado ordenado
    (`identity.Cleanup`, `outbox.Stats`, `tenant.RoleInventory`).
  - `ObjectStorage.Delete`, que es idempotente: una clave que no existe no es error (`objectstore/s3.go`).
  - `MarkProjectAttachmentObjectDeleted`, condicionada a `removed_at IS NOT NULL AND object_deleted_at IS NULL`.
  - El índice `project_attachments_cleanup_idx (tenant_id, removed_at, id) WHERE removed_at IS NOT NULL AND
    object_deleted_at IS NULL` (migración 00015), que ya está creado y ninguna consulta usa todavía.
  - Los privilegios del rol de empresa sobre la tabla: `SELECT` y `UPDATE (object_deleted_at)`, que ya usa el retiro HTTP.

## Decisión

Se agrega una tarea periódica del módulo `project`, el **barrido de limpieza de adjuntos**. Una vez por hora visita cada
empresa con el rol de esa empresa y limpia los adjuntos retirados cuyo objeto sigue en el almacén. No usa *grant*, *policy*,
migración ni rol nuevos.

1. **Dónde corre.** Es una `outbox.PeriodicTask` (`Name() = "attachment_cleanup_sweep"`, `Every() = 1 h`) registrada en
   `app.PeriodicTasks`. La corre el `Dispatcher` que ya existe en `crm serve`, el mismo proceso que construye el
   `ObjectStorage` y el `project.Service` de la API. La primera corrida es en la primera vuelta del `Dispatcher` después de
   arrancar, porque corre enseguida toda tarea que todavía no corrió. El `Dispatcher` anota la hora de la corrida aunque
   falle: una corrida fallida se repite a la hora siguiente, no antes. No se crea un proceso, una cola ni un *scheduler*
   aparte.
2. **Inventario de empresas.** `project` declara un puerto chico del lado consumidor, `CompanyDirectory` (un solo método,
   `CompanyIDs`). Lo satisface `*tenant.Service` con `ListTenantIDs` en una `InSystemTx(crm_worker)`, que devuelve solo
   `tenants.id`; la reprovisión pasa a usar ese mismo método. `project` no importa `tenant` ni su *store* (ADR-001): los
   conecta `internal/app`.
3. **Autorización.** Cada empresa se procesa en sus propias `InTenantTx`, con el rol de esa empresa y RLS forzada, y con los
   mismos privilegios que ya usa el pedido HTTP de retiro: `SELECT` y `UPDATE (object_deleted_at)`. Es la fase 2 del patrón de
   ADR-005. Una transacción nunca pasa de una empresa a otra. El barrido es un actor de sistema sin usuario y solo puede tres
   cosas: leer filas retiradas de la empresa en curso, borrar el objeto de una fila **ya retirada** por su clave conocida y
   escribir `object_deleted_at` una vez. No retira archivos, no lee su contenido (no hace Get) y no audita: la limpieza física
   es técnica, igual que en el retiro HTTP, y lo que se audita es el retiro, que ya tiene su entrada
   `project.attachment_removed`. `object_deleted_at` es el registro de que el objeto se borró.
4. **Qué hace en cada empresa.**
   - Una `InTenantTx` de lectura toma (a) la cantidad de filas retiradas sin `object_deleted_at` y el `removed_at` más viejo
     entre ellas, y (b) si el borrado de la corrida sigue habilitado (punto 7), las candidatas: `removed_at <= ahora − 15 min`,
     de la más vieja a la más nueva (`removed_at, id`) y como mucho 50. Las dos consultas filtran `tenant_id = @tenant_id` y se
     espera que el planificador use el índice parcial `project_attachments_cleanup_idx`.
   - Cada candidata se limpia como dice el punto 5, fuera de esa transacción.
   - Si al menos una marca afectó una fila, otra `InTenantTx` corta vuelve a leer (a). La muestra de la empresa es la última
     lectura de (a).
   - Una empresa sin pendientes cuesta una sola transacción.
   - Los 15 minutos de gracia separan al barrido del retiro que todavía está en curso, que termina su propio Delete y su marca
     en a lo sumo 5 + 5 s. La gracia es una medida de eficiencia, no de corrección: la corrección sale de las invariantes de
     abajo.
5. **Qué hace con cada fila.** Delete por la clave conocida, con el mismo plazo de 5 s que ya usa la limpieza (independiente
   de la cancelación) y a través del `ObjectStorage` medido del servicio. Solo si el almacén lo confirma, una `InTenantTx`
   corta ejecuta `MarkProjectAttachmentObjectDeleted` (`object_deleted_at = GREATEST(ahora, removed_at)` con
   `WHERE ... object_deleted_at IS NULL`), con su propio plazo de 5 s independiente de la cancelación. Esa transacción no toma
   `LockProject`: el único lock es el de fila implícito del `UPDATE`. Es lo mismo que hace hoy la limpieza del pedido
   (`finishCleanup`). Una fila retirada solo puede hacer una transición más (de `object_deleted_at` nulo a un valor), y el
   `WHERE` condicionado garantiza que pase una sola vez.
6. **Fallas.** Un Delete fallido es **recuperable**: la fila no avanza a ningún estado terminal y la corrida siguiente lo
   reintenta. Ninguna falla del barrido es un rechazo definitivo.
   - **Delete fallido.** La fila sigue pendiente, sin perder ni cambiar nada. El log registra `attachment_cleanup_failed` con
     `phase=sweep` y `reason` (`unavailable` o `error`), con los ids de empresa, proyecto y archivo y nunca la clave. Suben
     `delete/failed` (o `delete/canceled` si venció el plazo) en `attachment_transfer_total` y `delete_failed` en
     `attachment_cleanup_sweep_total`.
   - **Fallas seguidas.** Con 3 Delete fallidos seguidos (la cuenta se reinicia con cada Delete confirmado y sigue de una
     empresa a la siguiente), el barrido deja de borrar por el resto de la corrida, porque lo más probable es que el almacén esté
     caído. Igual termina de medir todas las empresas.
   - **Marca fallida después de un Delete confirmado.** `attachment_cleanup_failed` con `phase=sweep_record` y
     `record_failed` en el contador. La corrida siguiente vuelve a borrar, lo que no hace daño porque el Delete es idempotente,
     y marca la fila.
   - **Falla de una empresa** por privilegio o por un error de la base que no es de disponibilidad (por ejemplo, le falta el
     rol). Queda aislada: las demás se procesan igual. Suma `company_failed` y las *gauges* de esa corrida se publican como
     `-1`.
   - **Base no disponible** (`db.ErrUnavailable`) en cualquier empresa. Corta la corrida entera, porque las demás fallarían
     igual. Así una caída de PostgreSQL deja una línea, no una por empresa. Mismo criterio que ADR-024 §6.
   - **Falla de `CompanyIDs`.** No se toca ninguna empresa y las *gauges* quedan en `-1`.
   - En los tres últimos casos `Run` devuelve el error centinela `project.ErrAttachmentCleanupSweepIncomplete`, de texto fijo.
     Nunca devuelve el texto crudo de la base, porque el `Dispatcher` registra el error tal cual (`periodic task failed`).
7. **Límites por corrida.** 50 filas por empresa, 60 s de presupuesto para el borrado (medidos con el `Clock` inyectado) y
   corte después de 3 fallas seguidas. Cuando se corta el borrado, las empresas que faltan se siguen midiendo. Las empresas
   se visitan en el orden de `tenants.id` a partir de un cursor en memoria. Si el borrado se cortó, la corrida siguiente
   empieza por la empresa **siguiente** a la del corte, que queda última. Así ninguna empresa queda siempre al final, y una
   empresa con claves que fallan siempre no deja sin limpieza a las demás. Al reiniciar el proceso, el barrido empieza por la
   primera.
8. **Medición.** Vuelven las dos *gauges*, muestreadas por el barrido igual que `outbox_oldest_pending_seconds` y
   `tenant_roles_missing`. `/debug/vars` nunca consulta la base.
   - `attachment_cleanup_pending`: suma de las muestras de las empresas, es decir, las filas retiradas sin
     `object_deleted_at` que quedan después de la limpieza de cada una. Incluye las que están dentro de la gracia.
   - `attachment_cleanup_oldest_pending_seconds`: `ahora − min(removed_at)` de esas filas, calculado al leer la métrica para
     que avance entre corridas. Vale 0 si no hay pendientes.
   - Las dos valen `-1` antes de la primera corrida completa, si `CompanyIDs` falla, si falla una empresa, si la base no está
     disponible o si la corrida se cancela. No se publica un número parcial, porque subestimaría lo que mide la alerta.
   - El contador `attachment_cleanup_sweep_total` tiene las claves `cleaned`, `delete_failed`, `record_failed` y
     `company_failed`, iniciadas en 0. `cleaned` sube solo cuando la marca afectó una fila.
   - Las métricas son de cada proceso. Con varias réplicas, cada una publica su propia muestra. Ninguna clave lleva ids.
     El constructor publica su instancia como fuente de las *gauges*, igual que `NewStats` y `NewRoleInventory`.
9. **Concurrencia.** No hay coordinación entre réplicas: ni *advisory lock*, ni columna de reserva, ni `FOR UPDATE`. Dos
   barridos simultáneos (o un barrido y un `DELETE` reenviado por un Administrador) pueden borrar el mismo objeto dos veces sin
   daño, y solo una marca afecta la fila. Si una marca afectó cero filas, otro actor ya la había limpiado: no es un error y no
   se cuenta.
10. **Apagado ordenado.** El barrido mira el contexto antes de cada empresa y de cada fila. El Delete y la marca que estén en
    curso terminan con su propio plazo (5 + 5 s, `context.WithoutCancel`), así nunca queda un registro a medias. La corrida
    cancelada devuelve `context.Canceled`, que el `Dispatcher` registra como `canceled`. El peor caso, unos 10 s, entra en
    `ShutdownTimeout` (25 s), que `crm serve` espera por el `Dispatcher`.
11. **Logs.**
    - Una línea de resumen por corrida, `event=attachment_cleanup_sweep`, con `outcome` (`complete`, `incomplete` o
      `canceled`), cantidad de empresas, `cleaned`, `failed`, `pending`, `stopped` (`none`, `budget` o `store`) y
      `duration_ms`, sin ids.
    - Una línea por empresa que falla (`outcome=company_failed`), con `tenant_id` y una `reason` de vocabulario cerrado
      (`unavailable`, `canceled`, `privilege` o `error`, sacada de `db.MapError`), nunca el texto crudo del error.
    - Los eventos del barrido no llevan `request_id` (no hay pedido) ni generan `project_trace`.
    - Ningún log lleva clave, *digest*, contenido ni nombre de archivo.
12. **Operación.** La señal principal deja de ser la revisión manual por proyecto y pasa a ser la *gauge*.
    - `attachment_cleanup_oldest_pending_seconds > 86400` (24 h, unas 23 corridas sin poder limpiar): investigar el almacén y
      los eventos `phase=sweep`.
    - Más de 518400 (6 días): escalar antes de que venza el plazo de 7 días de NFR-004.
    - `-1` durante más de 2 h: el barrido no completa. Mirar `company_failed`, `tenant_roles_missing` y la disponibilidad de
      PostgreSQL.
    - Eventos `phase=sweep` repetidos para el mismo `attachment_id` mientras otros se limpian: falla propia de esa clave (por
      ejemplo, retención u *object lock* del proveedor). Se revisa con el proveedor.
    - Mientras no exista un sistema de alertas (está pendiente en el registro de verificaciones de
      `docs/operacion-despliegue.md`), la revisión diaria consiste en leer esas *gauges* en `/debug/vars`.
    - El procedimiento manual del runbook (listar con `include_removed=true` y reenviar el `DELETE`) queda como respaldo.

Invariantes que el diseño sostiene (se rompen sin que falle la compilación):

1. El retiro es irreversible: ningún camino vuelve `removed_at` a nulo. El barrido solo es seguro porque una fila retirada nunca
   vuelve a estar activa. El *grant* `UPDATE (removed_at)` del rol de empresa no lo impide: lo sostiene el código. Si algún día
   se agrega "restaurar adjunto", hay que rediseñar el barrido antes.
2. El barrido nunca borra el objeto de una fila con `removed_at IS NULL` ni de una fila que no ve bajo el rol de su empresa.
3. `object_deleted_at` se escribe solo después de un Delete confirmado, una sola vez y nunca antes de `removed_at`.
4. Toda consulta del barrido sobre `project_attachments` lleva `tenant_id = @tenant_id` y corre con el rol de la empresa. La
   única consulta sin empresa es `ListTenantIDs`.
5. El barrido no retiene una conexión ni un lock de la base mientras habla con el almacén.
6. Una clave de objeto nunca se reutiliza (`UNIQUE (object_key)`, clave UUIDv7 nueva en cada intento de subida). Por eso
   reintentar el Delete de una clave conocida, aunque sea días después, solo puede borrar el objeto de ese archivo.
7. Las *gauges* publican la muestra de todas las empresas o `-1`, nunca una cuenta parcial.

El barrido preserva INV-13 e INV-14 del plan de 004 porque solo lee estado confirmado. Un retiro cuyo COMMIT quedó incierto
(`project_commit_uncertain` con `outcome=unknown`) también se resuelve sin riesgo: si se confirmó, la fila se ve retirada y se
limpia; si no, sigue activa y no se toca.

Cobertura de NFR-004 con esta decisión: con el proceso corriendo, el almacén disponible y los pendientes dentro de los límites
por corrida, todo pendiente (sea por una caída o por un Delete fallido) se limpia dentro de los 75 minutos posteriores al retiro
(15 de gracia más 60 de período). Si el proceso estuvo caído más tiempo, se limpia en la primera corrida después del arranque.
Si hay más de 50 pendientes en una empresa, se vacían a razón de al menos 50 por hora y por proceso. Si el almacén sigue
fallando, el plazo de 7 días pasa a ser un objetivo **vigilado**: aviso a las 24 h y escalamiento a los 6 días.

No cubre los huérfanos de un Put sin fila (fases `compensation` y `surplus`). Esos objetos no tienen referencia retirada, ADR-036
los acepta y detectarlos necesita un inventario del proveedor.

## Fundamento

- Es la única opción planteada que cierra la brecha completa sin pedir permisos nuevos. Encuentra el pendiente que no dejó
  evento, porque recorre las empresas en vez de esperar una señal.
- Reutiliza piezas que ya existen y están probadas: el `Dispatcher` con su apagado, `ListTenantIDs`, `InTenantTx`, el Delete
  idempotente, la marca condicionada y el índice parcial. Lo nuevo es una tarea, dos consultas por empresa, dos *gauges*, un
  contador y un puerto de un método.
- data-model §5 se cumple tal como está escrito: no hay consulta de sistema nueva, ni *grant*, ni *policy*, ni `BYPASSRLS`. Las
  consultas nuevas corren con el rol de cada empresa. Lo único que cambia es el propósito documentado de `ListTenantIDs` (su
  motivo en `queryrules`).
- Además automatiza el reintento de los Delete fallidos con evento, que hasta ahora dependía de un Administrador, y recupera
  las *gauges* que se habían retirado.
- La seguridad no depende de coordinar réplicas ni de la gracia. Depende de propiedades ya garantizadas por la base y el
  almacén: retiro irreversible, clave nunca reutilizada, Delete idempotente y `UPDATE` condicionado. Así no hace falta un lock
  distribuido ni una migración.

## Alternativas consideradas

- **A'. Barrido de la empresa disparado por su propio tráfico** (después de un pedido del módulo, como mucho una vez por hora,
  por empresa y por proceso, con la sesión ya autorizada). Descartada:
  - Una empresa sin pedidos durante 7 días no se barre, así que igual habría que acotar NFR-004 para ese caso.
  - Suma trabajo después de terminar el pedido (`WithoutCancel`, un plazo propio y un *throttle* en memoria) en el camino
    caliente, y el apagado tiene que esperarlo.
  - No puede publicar una *gauge* global.
- **A''. Reintentar cuando un Administrador lista los retirados de un proyecto.** Descartada: hay que saber qué proyecto
  mirar, que es justamente lo que falta en el caso sin evento.
- **B. *Gauge* global con `crm_worker`** (migración con `GRANT SELECT (tenant_id, removed_at, object_deleted_at)`, una
  *policy* de lectura para `crm_worker` y una excepción nueva en `queryrules`). Descartada:
  - Cambia data-model §5 con una consulta de sistema nueva sobre una tabla de empresa, y eso pide revisión de seguridad.
  - Solo detecta: sin ids no dice dónde mirar, y agregar ids amplía lo que ve el *worker*.
  - La limpieza sigue siendo manual.
- **C. Acotar NFR-004** (el plazo corre desde el primer `attachment_cleanup_failed`, y la caída entre el COMMIT y el Delete
  queda fuera). Sin código, pero descartada porque acepta retener sin plazo, en un caso raro y silencioso, un archivo retirado
  que puede tener datos personales. Además cambia un requisito aprobado. Era el camino a seguir si el usuario no quería una
  tarea periódica nueva.
- **Goroutine o *scheduler* propio fuera del `Dispatcher`.** No bloquearía el envío de emails mientras corre, pero suma un
  ciclo de vida y un apagado más para coordinar en `crm serve`. Con el presupuesto de 60 s y el corte por fallas, la pausa que
  le impone al outbox una vez por hora queda acotada y lejos de la alerta de 600 s de ADR-024. Se reconsidera si la medición
  muestra pausas mayores.
- **Coordinar réplicas con un *advisory lock* de sesión** (como `Reprovision`). Descartada: retiene una conexión durante toda
  la corrida, incluidos los Delete, y eso contradice "sin conexión retenida durante S3". No se necesita para la corrección.
- **Reservar filas con una columna de reserva o `FOR UPDATE SKIP LOCKED`.** Descartada: la columna pide una migración, y el lock
  tendría que mantenerse durante el Delete (otra vez una conexión retenida). Además `rowlocks_test` solo admite
  `FOR NO KEY UPDATE` en configuración y terceros.
- **Publicar una cuenta parcial cuando falla una empresa**, con una tercera *gauge* de empresas fallidas. Descartada por ahora:
  suma una métrica y obliga a leer dos para interpretar una. El caso que la motivaría (una empresa sin rol) ya alerta por
  `tenant_roles_missing`. Se reconsidera si un `-1` persistente tapa pendientes reales en operación.
- **Empezar siempre por la primera empresa, o reanudar en la empresa del corte.** Descartada: una empresa con tres claves que
  fallan siempre cortaría cada corrida en el mismo lugar y dejaría sin limpieza a todas las que vienen después.
- **Evento de intención antes del COMMIT, o el outbox transaccional.** Descartadas por las razones del planteo: la primera
  necesita alertas por ausencia en un sistema de logs que no existe, y el outbox es solo de email (ADR-010; generalizarlo es
  desproporcionado).

## Consecuencias

Lo que se gana:

- NFR-004 queda cubierto también en la caída entre el COMMIT y el Delete.
- Los Delete fallidos se reintentan solos.
- Vuelven las *gauges* `attachment_cleanup_pending` y `attachment_cleanup_oldest_pending_seconds`, y la *gauge* reemplaza a
  la revisión manual por proyecto.
- No hay permisos, migraciones ni dependencias nuevas.

Lo que se acepta a cambio:

- **Costo lineal en la cantidad de empresas.** Cada hora hay al menos una `InTenantTx` por empresa (dos cuando se limpió algo,
  más una por fila limpiada), cada una con su `SET ROLE`, cuyo costo crece con la cantidad de roles (ADR-005, nota (d)). A la
  escala supuesta es despreciable. Al llegar a los disparadores de ADR-005 sobre `tenant_roles_total` hay que revisar este
  barrido junto con el ADR sucesor de ADR-005.
- **Trabajo duplicado entre réplicas.** Es inofensivo. Cada réplica suma su Delete a `attachment_transfer_total`, pero `cleaned`
  no se duplica.
- **El outbox se pausa mientras corre el barrido**, porque las tareas corren en serie dentro del `Dispatcher`. En el caso normal
  son milisegundos; en el peor, unos 60 s de borrado más la medición, una vez por hora.
- **Un `-1` puede tapar a las demás empresas.** Si una empresa falla en cada corrida (por ejemplo, porque le falta el rol, lo
  que ya alerta `tenant_roles_missing`), el `-1` esconde los pendientes de las otras hasta que se resuelva. Se elige la
  honestidad ("sin dato") en lugar de una cuenta parcial.
- **Bloqueo dentro de una empresa por claves que fallan siempre.** Las candidatas van de la más vieja a la más nueva. Si las
  tres más viejas de una empresa fallan siempre, las siguientes de esa empresa no se intentan hasta que se resuelvan. La
  rotación protege a las demás empresas, y la *gauge* de antigüedad lo muestra.
- **La muestra se actualiza una vez por hora.** La *gauge* de cantidad puede tener hasta una hora de atraso; la de antigüedad
  avanza en cada lectura.
- **Si el `Dispatcher` deja de correr**, la última muestra se congela. La antigüedad sigue creciendo si había pendientes, pero
  una muestra en 0 no avisa. Es el mismo límite que ya tienen las *gauges* del outbox, y no se agrega una métrica de
  "última corrida".
- **Se revierte una frase del plan de 004** (§12.2, "sin worker ni privilegio global nuevo" y "no se pone una limpieza de todos
  los tenants en un scheduler sin diseñar su inventario/autorización"). Este ADR es ese diseño. ADR-036 no cambia: su
  "pendiente identificable para reintento por tenant" ahora además se reintenta solo.
- **Cambian dos textos del plan de 001 §11.1**: la firma de `app.PeriodicTasks`, que recibe el servicio de proyectos y el
  directorio de empresas, y la descripción de `outbox.PeriodicTask`, que decía que cada `Run` abre "su propia
  `InSystemTx(RoleWorker)`" y ahora admite transacciones con el rol de una empresa. Cambian también el motivo de
  `ListTenantIDs` en `queryrules` y los tests que llaman a `app.PeriodicTasks`.
- **Cambiar los valores** (1 h, 15 min, 50, 60 s, 3, y los umbrales de 24 h y 6 días) es un ajuste operativo del plan de 004
  (§14, S-6), no un ADR nuevo. Sí cambian esta decisión: agregar un camino que reactive un adjunto retirado, que el barrido
  lea contenido o que obtenga un permiso nuevo.
