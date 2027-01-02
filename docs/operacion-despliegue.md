# Operación del despliegue

Condiciones que un entorno con datos reales tiene que cumplir antes de habilitar una función, y el
registro de cómo se comprobó cada una. Se actualiza cuando cambia un componente de la cadena de
despliegue (proxy inverso, balanceador, CDN, *tracing* o APM, registros de acceso del proveedor).

El repositorio no tiene hoy proxy inverso, *tracing* ni APM configurados: solo el servidor de la
aplicación y `compose.yaml` de desarrollo. Cada componente que se agregue obliga a repetir las
verificaciones de este documento y a anotarlas en su registro.

## Terceros (spec 003): datos personales fuera de los registros (D-1 y D-2)

Diseño: [plan de 003](../specs/003-terceros/plan.md) §12.3, INV-13 y DD-21; [ADR-032](adr/032-busqueda-incremental-normalizada.md) §5.
Los dos requisitos valen para **cada** componente de la cadena: servidor de la aplicación, proxy inverso
o balanceador, CDN, *tracing* o APM, y registros de acceso del proveedor.

- **D-1 (URL)**: ningún componente registra el *query string* de las rutas bajo `/api/v1/parties`
  (la búsqueda es `GET /api/v1/parties?q=…`).
- **D-2 (cuerpos)**: ningún componente registra el cuerpo de las rutas de terceros que reciben datos
  personales: `POST /api/v1/parties`, `PATCH /api/v1/parties/{partyId}`,
  `PUT /api/v1/parties/{partyId}/roles/{role}` y `POST /api/v1/parties/possible-duplicates`.

Es condición para habilitar las rutas de terceros en un entorno con datos reales. Si un componente
registra algo de esto: desactivar ese registro, borrar lo registrado según la política de retención y
repetir la verificación (runbook en el plan, §12.2).

### Procedimiento de verificación por canario

Cuándo: antes de habilitar un entorno y después de cambiar cualquier componente de la cadena.
Quién: alguien con una sesión de **Administrador** de una empresa de prueba de ese entorno (el rol de
empleado solo lo asigna un Administrador). Con valores **inventados**, nunca datos reales.

1. **Elegir los canarios** con la fecha del día (`<AAAAMMDD>`). Son valores únicos y reconocibles; el
   documento y los teléfonos llevan también dígitos, porque el servidor y los componentes pueden
   registrar la forma normalizada:

   | Uso | Valor |
   |---|---|
   | D-1, término de búsqueda | `d1-canary-<AAAAMMDD>` |
   | D-2, duplicados: teléfono | `+99 555 0100 7731` |
   | D-2, duplicados: email | `d2-canary-<AAAAMMDD>@example.test` |
   | D-2, duplicados: documento | `20-99887766-5` |
   | D-2, alta: nombre, teléfono, email, documento, dirección, notas | `Canario D2 Alta`, `+99 555 0100 7732`, `d2-canary-alta-<AAAAMMDD>@example.test`, `20-99887755-4`, `Calle Canario 7733`, `nota-canario-d2-7734` |
   | D-2, edición: nombre, teléfono, email, dirección, notas | `Canario D2 Cambio`, `+99 555 0100 7735`, `d2-canary-cambio-<AAAAMMDD>@example.test`, `Pasaje Canario 7736`, `nota-canario-d2-7737` |
   | D-2, rol `employee`: dato de referencia | `amount_cents` `987654321` |

2. **Enviar los pedidos** (en este orden, con la sesión de prueba; `BASE` es el origen del entorno y
   `jar` el archivo de cookies de una sesión iniciada con `POST /api/v1/auth/login`):

   ```sh
   D=<AAAAMMDD>
   curl -sS -b jar "$BASE/api/v1/parties?q=d1-canary-$D"
   curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/parties/possible-duplicates" \
     -d "{\"phones\":[\"+99 555 0100 7731\"],\"email\":\"d2-canary-$D@example.test\",\"tax_id\":\"20-99887766-5\"}"
   curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/parties" \
     -d "{\"name\":\"Canario D2 Alta\",\"phones\":[{\"number\":\"+99 555 0100 7732\"}],\"email\":\"d2-canary-alta-$D@example.test\",\"tax_id\":\"20-99887755-4\",\"address\":\"Calle Canario 7733\",\"notes\":\"nota-canario-d2-7734\",\"roles\":[\"customer\"]}"
   # con el id del tercero creado:
   curl -sS -b jar -H 'Content-Type: application/json' -X PATCH "$BASE/api/v1/parties/$ID" \
     -d "{\"name\":\"Canario D2 Cambio\",\"phones\":[{\"number\":\"+99 555 0100 7735\"}],\"email\":\"d2-canary-cambio-$D@example.test\",\"address\":\"Pasaje Canario 7736\",\"notes\":\"nota-canario-d2-7737\"}"
   curl -sS -b jar -H 'Content-Type: application/json' -X PUT "$BASE/api/v1/parties/$ID/roles/employee" \
     -d '{"reference_pay":{"amount":{"amount_cents":987654321,"currency":"ARS"},"period":"day"}}'
   curl -sS -b jar -X POST "$BASE/api/v1/parties/$ID/archive"
   ```

   El tercero de prueba se archiva al terminar (último pedido).

3. **Buscar cada canario en los registros de cada componente**, durante la ventana de retención de ese
   componente, con una búsqueda de texto sin distinguir mayúsculas. Hay que buscar los valores como se
   enviaron y las formas que el componente pueda registrar (`d1-canary`, `d2-canary`, `canario`,
   `995550100773`, la clave de aviso de cada teléfono, que son sus últimos 8 dígitos: `01007731`, `01007732` y `01007735`, `99887766`, `99887755`, `987654321`, `7733` a `7737`):

   | Componente | Dónde buscar | Búsqueda |
   |---|---|---|
   | Servidor de la aplicación | Salida estándar (JSON) o el destino de logs del proceso `crm serve` | `grep -i -c -e 'd1-canary' -e 'd2-canary' -e 'canario' -e '99887766' -e '99887755' -e '9955501007' -e '987654321' -e '01007731' -e '01007732' -e '01007735' <registro>` |
   | Proxy inverso o balanceador | Registro de accesos y de errores; si registra cuerpos, la directiva que lo habilita (debe estar apagada) | la misma `grep` sobre cada archivo, más la revisión de su configuración de registro de URI y cuerpo |
   | CDN | Registros de entrega o de *edge* del proveedor | la búsqueda del propio panel, por URI y por cuerpo si el producto lo registra |
   | *Tracing* o APM | Atributos de *spans* y de transacciones (URL completa, cuerpo del request) | búsqueda en la herramienta por cada canario, y revisión de los atributos que captura por defecto |
   | Registros de acceso del proveedor de infraestructura | Registros de acceso del balanceador o de la plataforma | la búsqueda del propio panel o su exportación a archivo + `grep` |

   Resultado esperado: **cero apariciones** de cualquiera de los canarios en cualquiera de los componentes.

4. **Anotar** en el registro de abajo: fecha, entorno, componentes revisados y resultado. Un componente que
   no se pudo revisar se anota como pendiente, con el motivo; no cuenta como verificado.

### Verificación automática del servidor

El servidor de la aplicación se comprueba en cada `make check` con
`TestPartyRoutesLeaveNoCanaryInTheServerLog` (`internal/app/party_log_canary_integration_test.go`): usa el
logger de `crm serve` (JSON, nivel por defecto) y el middleware de producción, envía los cuerpos canario de
este procedimiento por las rutas del procedimiento (la búsqueda de D-1, las cuatro con cuerpo de D-2 y el archivo del tercero de prueba), más un `422` y un `400` con canarios, y comprueba que ninguno
aparece en lo que el servidor registra. Esto cubre solo al servidor: no sustituye la verificación de los
demás componentes.

## Proyectos (spec 004): contenido fuera de los registros (D-1 y D-2) y adjuntos privados (D-3)

Diseño: [plan de 004](../specs/004-proyectos/plan.md) §4.4, §12 y DD-10 a DD-13, [ADR-011](adr/011-almacenamiento-archivos-s3.md) y [ADR-036](adr/036-adjuntos-privados-y-compensacion-s3.md).
Como en 003, cada requisito vale para **cada** componente de la cadena; un componente que no existe se anota como no aplicable,
nunca como verificado por suposición.

- **D-1 (URL)**: ningún componente registra el *query string* de `GET /api/v1/projects` (la búsqueda `q` puede llevar nombres y
  direcciones; los filtros, ids de cliente y etapa).
- **D-2 (cuerpos)**: ningún componente registra los cuerpos de las rutas de proyectos: los JSON de alta (`POST /api/v1/projects`
  y `/projects/ongoing`), corrección (`PATCH /api/v1/projects/{projectId}`, con su motivo), etapa, archivo, notas
  (`POST .../notes`), las rutas financieras (ajustes, anulaciones, cronograma y `POST .../margin-query`, aunque hoy respondan
  `409`/`403` sin proveedor), y el *multipart* de `POST /api/v1/projects/{projectId}/attachments` (bytes del archivo, nombre
  original y `request_id`). El servidor registra solo la ruta como patrón; ni los bytes, ni el nombre, ni la clave del objeto, ni
  su *digest* aparecen en sus líneas ni en la auditoría.
- **D-3 (almacén y límites)**: el *bucket* es privado y no tiene URL pública ni firmada: los bytes salen siempre por
  `GET .../attachments/{attachmentId}/content`, que decide el acceso por empresa antes de leer el objeto. Un proxy, balanceador o CDN
  delante del servidor tiene que admitir cuerpos de hasta 15 MiB + 64 KiB en esa ruta, no *cachear* respuestas
  (`Cache-Control: private, no-cache`) y no reescribir el `ETag`.

### Procedimiento de verificación por canario (proyectos)

Igual al de terceros (cuándo, quién, valores inventados), con una empresa de prueba que tenga un cliente de prueba (`$CUSTOMER`).
Canarios del día (`<AAAAMMDD>`), distintos para el JSON y para el *multipart*:

| Uso | Valor |
|---|---|
| D-1, término de búsqueda | `d1-proyecto-<AAAAMMDD>` |
| D-2, alta: nombre, dirección, descripción | `Canario P Alta`, `Calle Canario 8811`, `descripcion-canario-8812` |
| D-2, corrección: nombre y motivo | `Canario P Cambio`, `motivo-canario-8813` |
| D-2, nota | `nota-canario-8814` |
| D-2, *margin-query* | importes `8815001` y `8815002` |
| D-2, archivo: nombre y contenido | `plano-canario-8816.pdf`, un PDF de prueba que contenga el texto `bytes-canario-8817` |

```sh
D=<AAAAMMDD>
curl -sS -b jar "$BASE/api/v1/projects?q=d1-proyecto-$D&status=open"
curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/projects" \
  -d "{\"request_id\":\"$(uuidgen)\",\"name\":\"Canario P Alta\",\"customer_id\":\"$CUSTOMER\",\"currency\":\"ARS\",\"address\":\"Calle Canario 8811\",\"description\":\"descripcion-canario-8812\"}"
# con el id ($ID) y la revisión ($REV) del proyecto creado:
curl -sS -b jar -H 'Content-Type: application/json' -X PATCH "$BASE/api/v1/projects/$ID" \
  -d "{\"expected_revision\":$REV,\"name\":\"Canario P Cambio\",\"reason\":\"motivo-canario-8813\"}"
curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/projects/$ID/notes" \
  -d "{\"request_id\":\"$(uuidgen)\",\"body\":\"nota-canario-8814\"}"
curl -sS -b jar -F "request_id=$(uuidgen)" -F 'file=@plano-canario-8816.pdf;type=application/pdf' "$BASE/api/v1/projects/$ID/attachments"
curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/projects/$ID/margin-query" \
  -d '{"ars_reference":{"amount_cents":8815001,"currency":"ARS"},"usd_reference":{"amount_cents":8815002,"currency":"USD"}}'
# archivar al terminar, con la revisión que devolvió el último pedido:
curl -sS -b jar -H 'Content-Type: application/json' -X PUT "$BASE/api/v1/projects/$ID/archive" -d "{\"expected_revision\":$REV}"
```

Buscar en cada componente, sin distinguir mayúsculas, `d1-proyecto`, `canario`, `8811` a `8817`, `8815001`, `8815002` y
`plano-canario`; para el servidor:
`grep -i -c -e 'd1-proyecto' -e 'canario' -e '881[1-7]' -e '8815001' -e '8815002' <registro>`. Resultado esperado: **cero
apariciones**. Anotar en el registro de abajo como en 003.

### Verificación automática del servidor (proyectos)

En cada `make check`, `TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit` (`internal/app/project_log_canary_integration_test.go`)
usa el logger de `crm serve` (JSON, nivel por defecto) y el middleware de producción, llama a **las 28 rutas** del contrato de 004 con
canarios en la búsqueda, en cada cuerpo JSON (incluidas las 13 rutas financieras, que hoy responden `409`/`403`, y `margin-query`),
en los bytes y el nombre de un archivo, en reenvíos, conflictos y rechazos `400`/`415`/`422`, y comprueba: una línea por pedido
con el patrón de ruta (nunca la URL ni el *query*), una traza por pedido unida por su `request_id`, cero canarios (ni *digest* ni
clave del objeto) en el log y en la auditoría, con la auditoría y las notas efectivamente escritas. Cubre solo al servidor.

### Señales del módulo y runbook

Métricas en el servidor privado de métricas (`/debug/vars`, expvar, como el resto del proceso); ninguna clave lleva empresa,
usuario, proyecto, archivo ni contenido:

| Métrica | Claves |
|---|---|
| `project_operations_total` | `<operationId>/<ok\|rejected\|conflict\|unavailable\|error\|client_canceled>` (`client_canceled`: el cliente se fue; la línea de pedido del mismo `request_id` dice `499`) |
| `project_operation_duration_ms` | `<operationId>/<le_100ms\|le_300ms\|le_500ms\|gt_500ms>` (pedidos por tramo) |
| `attachment_transfer_total` | `<upload\|download\|delete>/<ok\|missing\|canceled\|failed>` |
| `attachment_transfer_bytes_total` | `<upload\|download>` |
| `attachment_cleanup_sweep_total` | `<cleaned\|delete_failed\|record_failed\|company_failed>` (barrido horario, ADR-037) |
| `attachment_cleanup_pending` | *Gauge* sin claves: archivos retirados con la limpieza pendiente en todas las empresas, muestreada por el barrido cada hora; `-1` sin dato |
| `attachment_cleanup_oldest_pending_seconds` | *Gauge* sin claves: antigüedad del pendiente más viejo, que avanza en cada lectura; `0` sin pendientes; `-1` sin dato |
| `project_capability_rejections_total` | `<finance\|costs>` |
| `project_integrity_failures_total` | `attachment_object_missing` |

Eventos del log (con el `request_id` técnico del pedido, nunca el de un comando): `project_trace` (una por pedido del módulo:
operación, resultado, duración y pasos `db:<committed|rolled_back|failed>`, `store_<upload|download|delete>:<resultado>` y
`provider_<finance|costs>:unavailable`, cada uno con su duración), `project_commit_uncertain`, `attachment_cleanup_failed`,
`attachment_object_missing` y `capability_unavailable`. Los ids de empresa, proyecto y archivo aparecen solo en esos eventos
operativos; nunca contenidos, claves ni importes.

`project_trace` cubre lo que pasa dentro del módulo; las llamadas a proveedores dentro de una transacción cuentan en su paso `db`.
La autenticación corre antes, en el middleware común: su tiempo es la diferencia entre `duration_ms` de la línea de pedido y el de
`project_trace` (mismo `request_id`). Un `401` o `503` al resolver la sesión aparece en la línea de pedido y en
`http_requests_total`, no en `project_trace` ni en `project_operations_total` (plan §12.1).

**Limpieza de archivos retirados: barrido horario** (ADR-037, decisión del usuario del 2026-12-10; plan §4.8, §12.1 y §12.2). Una
tarea periódica del proceso (`attachment_cleanup_sweep`, al arrancar y después cada hora) recorre las empresas. Con el rol de cada
una, borra el objeto de los archivos retirados hace más de 15 minutos que siguen con la limpieza pendiente, y lo registra. No usa
permisos nuevos: la lista de empresas sale de la consulta de la reprovisión, que solo ve sus ids. Así se limpian también los
pendientes que no dejaron evento (el proceso cayó entre la confirmación del retiro y el borrado), y los borrados fallidos se
reintentan solos. Cada corrida deja una línea `event=attachment_cleanup_sweep`, sin ids, con `outcome`, `cleaned`, `failed`,
`pending` y `stopped`. Un borrado fallido del barrido es `attachment_cleanup_failed` con `phase=sweep` (o `sweep_record` si falló
el registro), y una empresa que no se pudo procesar es `outcome=company_failed` con `tenant_id` y `reason`. Las *gauges*
`attachment_cleanup_pending` y `attachment_cleanup_oldest_pending_seconds` valen `-1` si la última corrida no pudo medir todas las
empresas. El plazo de 7 días de NFR-004 se mide desde el retiro, que es lo que muestra la *gauge* de antigüedad.
`project_finance_invariant_failed` se activa con el libro de 007 (fase 7).

| Señal | Primera revisión / acción |
|---|---|
| `409` de finanzas y `capabilities` en `false` | Es lo esperado sin 007/009 instalados; no crear movimientos para rellenar el proyecto |
| `503` o `unavailable` en `project_operations_total` (los `503` al resolver la sesión están solo en `http_requests_total` y la línea de pedido) | Disponibilidad de PostgreSQL o del almacén y plazos; comprobar el estado por el mismo `request_id` antes de reenviar |
| `client_canceled` en `project_operations_total` | El cliente cortó antes de recibir la respuesta (línea `499`, `http_client_canceled_total`); no es una falla del servidor ni del almacén. En poca cantidad es normal (igual que en 001). Si crece junto con `gt_500ms`, los clientes se van porque el servidor tarda: ver la fila de duración |
| `project_commit_uncertain` con `outcome: unknown` | Releer el estado por el mismo pedido; conservar el objeto; nunca borrar por presunción de *rollback* |
| `attachment_cleanup_failed` o `delete/failed` crece; más de 10 fallos en 1 h | Más de 10 en 1 h apunta a credenciales o *bucket*. No hace falta actuar por cada evento: el barrido reintenta en la corrida siguiente. Si el mismo `attachment_id` se repite con `phase=sweep` mientras otros se limpian, la falla es de esa clave (retención u *object lock* del proveedor): revisarla con el proveedor |
| `attachment_cleanup_oldest_pending_seconds` mayor que 86400 (24 h) | El barrido no logra limpiar: estado del almacén, eventos `phase=sweep` y `stopped` en `attachment_cleanup_sweep`. Con el almacén sano, el procedimiento de abajo en la empresa de los eventos |
| `attachment_cleanup_oldest_pending_seconds` mayor que 518400 (6 días) | Escalar: está por vencer el plazo de 7 días de NFR-004 |
| `attachment_cleanup_pending` en `-1` por más de 2 h | El barrido no completa: líneas `company_failed` (`reason`), `tenant_roles_missing`, disponibilidad de PostgreSQL y `periodic task failed` con `task=attachment_cleanup_sweep` |
| `project_integrity_failures_total` crece (`attachment_object_missing`) | Incidente de datos: política de borrado o versionado del *bucket*, restaurar desde respaldo; no borrar la referencia |
| Conflictos `409` o duración `gt_500ms` suben | Orden de locks, transacciones largas, pasos `db` lentos en `project_trace`; ninguna conexión retenida durante el almacén |
| Un operador recibe un dato sensible | Incidente crítico: bloquear la liberación y revisar el DTO y el guard de la ruta |

### Retirar y reintentar la limpieza de un archivo por empresa

Es el **respaldo manual** del barrido horario. Se revisa **cada día** la *gauge* `attachment_cleanup_oldest_pending_seconds`
(mientras no haya alertas desplegadas, leyéndola en `/debug/vars`), y un pendiente se resuelve **antes de 7 días** desde su retiro;
si se pasa de ese plazo, se escala (plan §12.2). Este procedimiento hace falta cuando la *gauge* pasa de 24 h con el almacén sano, o
para resolver ya un archivo concreto. Los eventos `attachment_cleanup_failed` traen los ids de empresa, proyecto y archivo para
saber dónde mirar.

El retiro de un archivo (`DELETE .../attachments/{attachmentId}`) confirma primero la referencia como retirada y después borra el
objeto. Si el almacén falla en ese borrado, el archivo queda retirado (no se puede leer) y la limpieza queda pendiente: el servidor lo
registra como `attachment_cleanup_failed` (con ids, nunca la clave) y la lista administrativa lo muestra con `cleanup_pending: true`.

1. Con una sesión de Administrador de la empresa: `GET /api/v1/projects/{projectId}/attachments?include_removed=true`
   y buscar los elementos con `removed_at` y `cleanup_pending: true`.
2. Repetir `DELETE /api/v1/projects/{projectId}/attachments/{attachmentId}` de cada uno: responde `204`, no audita de nuevo, no
   cambia quién ni cuándo lo retiró, y reintenta el borrado del objeto.
3. Volver a listar: `cleanup_pending` pasa a `false` cuando el almacén confirmó el borrado. Si sigue en `true`, el almacén sigue
   fallando: revisar su estado y repetir.
4. Si el servidor registra `project_commit_uncertain` con `outcome: unknown` en una subida o un retiro, el resultado no se pudo
   comprobar y el objeto se conserva a propósito: repetir la misma solicitud (mismo `request_id` en la subida) lo resuelve; no borrar
   objetos a mano sin probar antes que la fila no existe.
5. Un `attachment_object_missing` indica una referencia activa cuyo objeto no está en el almacén: es un incidente de datos, no un
   estado normal; escalar sin retirar la referencia.

Comprobado automáticamente en cada `make check`: `TestRemoveAttachmentWhenTheDeleteFails`, `TestRemoveAttachmentRepeatedRetriesOnlyThePendingCleanup`
y `TestRemoveAttachmentWithALostCommitAnswer` (`internal/project`, con MinIO real),
`TestProjectOperationsAndTransfersAreCounted` (los contadores de transferencias y operaciones, `internal/app`) y
`TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit` (`internal/app`); y, para el cliente que se va,
`TestProjectRoutesDoNotAnswerUnavailableWhenTheClientLeaves` y `TestProjectAttachmentDownloadCutAfterTheHeadersIsClientCanceled`
(`internal/app`: `client_canceled` en el contador, la traza y la línea 499 con el mismo `request_id`).

Del barrido horario de limpieza (ADR-037), también en cada `make check`: en `internal/project` (MinIO y PostgreSQL reales),
`TestAttachmentCleanupSweepFinishesARetirementCutBeforeTheDelete` (la caída entre la confirmación del retiro y el borrado),
`TestAttachmentCleanupSweepKeepsTheRowPendingWhenTheDeleteFails`, `TestAttachmentCleanupSweepFinishesTheRowInFlightWhenCanceled`
(el apagado), `TestAttachmentCleanupSweepCleansEachRowOnceAcrossReplicas` (dos réplicas a la vez),
`TestAttachmentCleanupGaugesAreUnknownWhenACompanyFails` (las *gauges* en `-1`),
`TestAttachmentCleanupSweepStopsWhenTheDatabaseIsUnavailable` (la base caída: no sigue con las demás empresas) y, sin MinIO ni PostgreSQL,
`TestAttachmentCleanupMetricsOfAFreshProcess` (un proceso recién iniciado: el contador en 0 y las *gauges* en `-1`); en `internal/app`,
`TestAttachmentCleanupGaugesAreSampledByTheSweep` (las *gauges* en `/debug/vars`) y `TestPeriodicTasksIncludeTheAttachmentCleanupSweep`
(el barrido está entre las tareas de `crm serve`); y en `internal/tenant`, `TestCompanyIDsListsEveryCompanyAsWorker` (todas las empresas, una vez cada una).

## Presupuestos (spec 005): contenido y enlaces secretos fuera de los registros (D-1), almacén, claves y cachés (D-2 a D-5)

Diseño: [plan de 005](../specs/005-presupuestos/plan.md) §10, §12 y §13, [ADR-036](adr/036-adjuntos-privados-y-compensacion-s3.md),
[ADR-038](adr/038-presupuestos-documento-inmutable-y-ciclo-de-vida.md) y [ADR-039](adr/039-enlaces-publicos-pdf-capacidad-tenant-revocable.md). Como en 003 y 004, cada requisito vale para
**cada** componente de la cadena; un componente que no existe se anota como no aplicable, nunca como verificado por suposición.

- **D-1 (registros)**: ningún componente registra los cuerpos de las rutas de presupuestos, el *query string*, los destinatarios, el
  nombre del archivo ni sus bytes. La diferencia con 003 y 004 es la descarga pública,
  `GET /api/v1/public/quotes/{tenantId}/{linkId}/{signature}/pdf`: ahí **el secreto es la ruta**. Quien la tiene baja el PDF, así que
  un registro de acceso que guarda la URL guarda la llave. Cada componente tiene que omitir la línea o reemplazar todo lo que
  sigue a `/api/v1/public/quotes/`, también en `404`, `405`, `429`, `500` y `503`, y en el encabezado `Referer`.
- **D-2 (almacén)**: el *bucket* es el privado de ADR-011, sin URL pública ni firmada. Los PDF salen siempre por el servidor.
- **D-3 (claves de los enlaces)**: `QUOTE_LINK_KEYS` es un secreto propio, distinto de `AUTH_HMAC_KEY`, **igual en todas las
  instancias** y guardado junto con los respaldos: sin él, los enlaces abiertos dejan de abrir. Ver abajo.
- **D-4 (base)**: la descarga pública usa el rol de la empresa que dice la firma; no hay un rol global nuevo.
- **D-5 (cachés y buscadores)**: el servidor responde `Cache-Control: no-store`, `X-Robots-Tag: noindex, nofollow, noarchive`,
  `Referrer-Policy: no-referrer` y `X-Content-Type-Options: nosniff`, sin `ETag`, rangos ni `304`. Un proxy o CDN no puede guardar
  ninguna respuesta de `/api/` ni quitar o cambiar esos encabezados. El *service worker* (`web/public/sw.js`) no atiende `/api/`.
- **D-6**: se activa con la aprobación (fase 7).
- **D-7**: no se despliega sobre datos persistentes una versión sin la recodificación de borradores (plan DD-16).
- **Plazos de la descarga**: el servidor corta cualquier respuesta a los 30 s, salvo la descarga de un PDF emitido (pública o con
  sesión). Esa se corta si el cliente no toma nada durante 30 s o a los 10 minutos en total, lo que alcanza para 15 MiB desde 26 KiB/s. Un
  proxy, balanceador o CDN adelante tiene que admitir respuestas de hasta 15 MiB y 10 minutos en esas dos rutas; si corta antes, el
  cliente recibe un PDF incompleto. Al apagar el proceso, las descargas en curso tienen el mismo plazo que los demás pedidos: la que
  no termina se corta y el cliente la repite.

### Claves de los enlaces públicos

`QUOTE_LINK_KEYS` es una lista `versión:clave` separada por comas. La primera firma los enlaces nuevos y las demás solo abren los que ya
firmaron. Sin la variable, con una clave de otro largo, una versión repetida o una clave igual a la de sesión, `crm serve` no arranca.

Cada instancia escribe al arrancar `event=quote_link_keys_loaded` con sus versiones y una **marca** de 8 caracteres por clave
(`v1:3f9a…`). La marca no permite reconstruir la clave. **Las marcas tienen que ser iguales en todas las instancias**: la misma versión con otra marca es un
despliegue incompatible, porque los enlaces que firma una instancia dan `404` en la otra.

- **Crear**: `openssl rand -base64 32`, en el gestor de secretos del entorno; nunca en el repositorio, un chat ni un registro.
- **Rotar**: (1) desplegar en todas las instancias la clave nueva **al final** de la lista, para que todas la conozcan; (2) cuando todas
  muestran las mismas marcas, desplegarla **primera**; (3) dejar la anterior hasta que `quote_active_links_by_key_version` muestre `0` para
  su versión, y recién entonces quitarla. Un presupuesto enviado deja su enlace abierto hasta que se revoca, descarta, cancela o
  invalida, aunque haya vencido: la clave vieja puede hacer falta mucho tiempo.
- **Clave filtrada**: quien la tiene puede armar cualquier enlace del que conozca los ids. Poner una clave nueva y **quitar** la
  filtrada cierra a la vez todos los enlaces que firmó; no se pueden volver a abrir con otra firma para el mismo envío. Para compartirlos de nuevo hay que duplicar
  y enviar otra vez. Los PDF siguen disponibles con sesión.
- **Restaurar un respaldo**: la base no guarda ni la clave ni la firma. Restaurar también el secreto de la misma fecha; si no, aparece
  `quote_link_keys_missing`.

La tarea horaria `quote_link_key_check` (al arrancar y después cada hora) cuenta los enlaces abiertos por versión de clave, con el rol
de cada empresa, y registra `event=quote_link_keys_missing` con la versión y la cantidad si falta una clave en uso. No detecta la misma
versión con otra clave: para eso son las marcas.

### Procedimiento de verificación por canario (presupuestos)

Igual al de terceros (cuándo, quién, valores inventados), con una empresa, un cliente y un proyecto (`$PROJECT`) de prueba.

```sh
D=<AAAAMMDD>
# 1. Alta y contenido: $ID es el id que devuelve el alta.
curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/projects/$PROJECT/quotes?q=canario-consulta-$D" \
  -d "{\"request_id\":\"$(uuidgen)\",\"title\":\"canario-titulo-$D\"}"
curl -sS -b jar -H 'Content-Type: application/json' -X PUT "$BASE/api/v1/quotes/$ID" \
  -d "{\"request_id\":\"$(uuidgen)\",\"expected_revision\":1,\"title\":\"canario-titulo-$D\",\"validity_days\":5,\"terms\":\"canario-condiciones-$D\",\"observations\":null,\"discount\":null,\"vat\":{\"kind\":\"none\"},\"payment_terms\":[],\"items\":[{\"description\":\"canario-item-$D\",\"unit\":\"unit\",\"quantity\":\"1\",\"unit_price\":{\"amount_cents\":774455130,\"currency\":\"ARS\"}}]}"
# 2. Envío ($PREV es la revisión del proyecto) y enlace: guardar la URL en una variable, sin escribirla en ningún registro.
curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/quotes/$ID/send" \
  -d "{\"request_id\":\"$(uuidgen)\",\"expected_revision\":2,\"expected_project_revision\":$PREV}"
URL=$(curl -sS -b jar "$BASE/api/v1/quotes/$ID/share" | jq -r .public_pdf_url)
FIRMA=$(printf %s "$URL" | cut -d/ -f10)
# 3. Descarga pública: 200, encabezados, 404 con firma inventada, 405 y 429.
curl -sS -D - -o canario.pdf "$URL"
curl -sS -o /dev/null -w '%{http_code}\n' "$(printf %s "$URL" | sed "s/$FIRMA/canario-firma-$D/")"
curl -sS -o /dev/null -w '%{http_code}\n' -X POST "$URL"
for i in $(seq 1 12); do curl -sS -o /dev/null -w '%{http_code}\n' "$URL"; done
# 4. Cliente lento: más de 60 s y el archivo completo (usar un PDF de varios MB, con un logo pesado).
curl -sS --limit-rate 40K -o lento.pdf -w '%{http_code} %{size_download} %{time_total}\n' "$URL"
# 5. Cerrar el enlace y comprobar que nadie lo sirve de una caché.
curl -sS -b jar -H 'Content-Type: application/json' -X POST "$BASE/api/v1/quotes/$ID/cancel" \
  -d "{\"request_id\":\"$(uuidgen)\",\"expected_revision\":3,\"reason\":\"canario-motivo-$D\"}"
curl -sS -o /dev/null -w '%{http_code}\n' "$URL"
```

Esperar un minuto entre el paso 3 y el 4, porque la cuota del enlace (10 seguidas y una más cada 6 s) queda gastada. Buscar en cada componente
`canario`, `774455130`, el valor de `$FIRMA` y el id del enlace (`printf %s "$URL" | cut -d/ -f9`). Resultado esperado: **cero apariciones**; en el paso 3, los
encabezados de D-5 tal como los manda el servidor; en el paso 4, el tamaño completo; en el 5, `404`. Anotar en el registro de abajo.
El `500` y el `503` no se provocan en un entorno real: los cubre la prueba automática del servidor, y en los demás componentes se
comprueba que la regla de omisión no dependa del código de respuesta.

### Verificación automática del servidor (presupuestos)

En cada `make check`, `TestQuoteRoutesLeaveNoCanaryInTheServerLogNorTheAudit` (`internal/app/quotes_log_canary_integration_test.go`) llama a **las 15
operaciones** del contrato de 005 con canarios en textos, importes, motivos, *query* y rutas inventadas, con respuestas `400`, `401`, `403`, `404`, `405`, `409`,
`413`, `415`, `422`, `429`, `500` y `503`, y con errores del almacén y del generador que llevan un canario. Comprueba cero apariciones en el log,
en `/debug/vars` y en la auditoría, también de la firma, el enlace, la clave, la clave del objeto y su *digest*. Cubre **solo al servidor**.
Además: `TestQuotesHTTPSlowDownloadArrivesWhole` (15 MiB por HTTP/1.1 y HTTP/2 a un lector lento, con el plazo de las demás rutas intacto),
`TestQuotesHTTPFromFiveItemsToAClosedLink` (el recorrido completo, los mismos bytes después de cambiar empresa, logo y contacto, y los encabezados),
`TestPublicQuota…` y `TestPublicQuotasHaveABoundedMemory` (límites sin tocar la base y memoria acotada), `TestLinkKeyCheck` y `TestPublicLinksMarkTheirKeys` (claves), y
`TestDocuments_HoldNoConnectionWhileTheyWait` y `TestSendQuote_…` (`internal/quote`: caídas, cancelación, esperas y concurrencia).

### Señales del módulo y runbook (presupuestos)

Métricas en `/debug/vars`; ninguna clave lleva empresa, usuario, presupuesto, enlace, IP ni contenido:

| Métrica | Claves |
|---|---|
| `quote_operations_total` | `<operationId>/<ok\|rejected\|conflict\|rate_limited\|unavailable\|error\|client_canceled>` |
| `quote_operation_duration_ms` | `<operationId>/<le_200ms\|le_500ms\|le_3s\|gt_3s>`: hasta que empieza la respuesta; los bytes de un PDF van al ritmo del cliente |
| `quote_document_total` | `<preview\|send>/<ok\|too_large\|canceled\|branding_failed\|logo_failed\|render_failed\|put_failed\|uncertain\|compensation\|surplus>` |
| `quote_document_render_duration_ms` | `<le_300ms\|le_1s\|le_3s\|gt_3s>` |
| `quote_storage_total` | `<put\|get\|delete>/<ok\|missing\|canceled\|failed>` |
| `quote_document_download_total` | `<private\|public>/<ok\|missing\|unavailable\|interrupted\|timed_out>`, más `public/not_found` y `public/invalid`. `ok` es una descarga que empezó; si después se corta suma además `interrupted` o `timed_out` |
| `quote_document_downloads_in_progress` | *Gauge*: descargas en curso; cada una retiene una conexión con el almacén |
| `quote_commit_uncertain_total`, `quote_reconcile_wait_ms` | `<committed\|rolled_back\|unknown>` y `<le_100ms\|le_1s\|gt_1s>` |
| `quote_capability_rejections_total` | `<approve\|void_approval>` |
| `quote_integrity_failures_total` | `<document_missing\|link_key_missing>` |
| `quote_public_rate_limit_keys` | *Gauge*: `<ip\|link>`, cuotas en memoria |
| `quote_active_links_by_key_version` | *Gauge*: enlaces abiertos por versión de clave; `null` si la última corrida no pudo contar todas las empresas |

Cada pedido del módulo deja un `quote_trace` con el `request_id` de su línea: operación, resultado, tiempo hasta la respuesta, duración y los
pasos `db`, `branding`, `render`, `store_put`, `store_get` y `store_delete` con su resultado y duración. Un pedido sin sesión termina antes y solo tiene su línea.

Nombres de los eventos respecto del plan (§12.1): `quote_document_publish_failed` es `quote_document_failed` con `operation=send` y `stage`; `quote_link_revoked` es
`quote_command_committed` con `command=revoke_link`; `quote_currency_invalidated` está en la auditoría y no en el log, porque lo confirma la transacción de proyectos (004).
Los dos eventos de aprobación se activan con la fase 7.

| Señal | Primera revisión / acción |
|---|---|
| `sendQuote/unavailable` y `quote_document_failed` | `stage` dice qué falló: `branding` (logo o almacén), `render` o `put` (almacén, credenciales, *bucket*). El borrador queda intacto; repetir el **mismo** pedido |
| `previewQuotePDF` o `sendQuote` en `422` por `logo` | El logo guardado no se puede usar: un Administrador lo reemplaza o lo quita |
| `quote_commit_uncertain` con `outcome=unknown` | Ver `wait_ms`: la reconciliación espera el proyecto hasta 5 s. Repetir el mismo `request_id`; no borrar el objeto ni usar un pedido nuevo hasta saber el resultado |
| `409` después de una respuesta perdida | `quote_command_conflict` con `code=request_reused` es el mismo `request_id` con otro contenido; `code=state`, una revisión o un estado que ya cambió. Un pedido nuevo con la revisión vieja es un `409` esperado y no prueba que la edición se haya perdido |
| `quote_integrity_failures_total` `document_missing` (`quote_document_missing`) | Incidente de datos: el PDF emitido no está en el almacén o no tiene su tamaño. Restaurarlo del respaldo; **no** regenerarlo con los datos de hoy |
| `quote_link_keys_missing` o `link_key_missing` | Falta una clave en uso: volver a poner esa versión con su clave original. Comparar las marcas de `quote_link_keys_loaded` |
| Un cliente dice que su enlace da `404` | La respuesta es la misma por cualquier causa. Revisar con sesión: enlace revocado, presupuesto descartado, cancelado o invalidado por cambio de moneda, o la clave. Vencido **no** cierra el enlace |
| `public/invalid` o `rate_limited` suben, o crece `quote_public_rate_limit_keys` | Alguien prueba direcciones, o `TRUSTED_PROXIES` no está bien y todos comparten una IP. Las cuotas sin uso se borran solas en una o dos horas; no quitar el límite |
| `timed_out` o `interrupted` en las descargas | Clientes muy lentos o que cortan, o un proxy con un plazo más corto que el de arriba. Muchas `interrupted` con almacén sano apuntan al proxy |
| `quote_document_downloads_in_progress` alto y sostenido | Descargas lentas a la vez: no retienen conexiones de la base, sí del almacén y memoria |
| `quote_document_cleanup_failed` | Quedó un objeto privado que ningún presupuesto nombra. No se ve desde afuera; no hay barrido para esto (plan §4.3) |
| `quote_capability_unavailable` | Esperado hasta las fases 7 y 8: aprobar y anular responden `409`. No instalar proveedores ficticios para destrabar |
| `gt_3s` en `sendQuote` o `previewQuotePDF` | Ver en `quote_trace` si el tiempo está en `branding`, `render`, `store_put` o `db`, y comparar con la medición de abajo. Un límite o una cola vuelven al diseño |

### Medición de referencia (SC-002 y plan §13)

Evidencia: [`specs/005-presupuestos/evidencia/t-005-b603/`](../specs/005-presupuestos/evidencia/t-005-b603/README.md), con entorno, versiones, tamaños, cada latencia y los comandos.
**SC-002 sigue abierto**: esa corrida no usó el almacén real.

## Registro de verificaciones

| Fecha | Entorno | Componentes revisados | Resultado |
|---|---|---|---|
| 2026-12-08 | Local de pruebas: PostgreSQL 18 en contenedor de prueba (el mismo de los tests de integración), router y servicios reales de `internal/app`, servidor HTTPS de prueba (`apitest`), Go 1.27.4; código de `main` en `bab1e2d` más la rama de este cambio. No se usó la base de desarrollo. | **Servidor de la aplicación**: logger de `crm serve` (JSON, nivel por defecto) y middleware de producción (no local), capturado durante los pedidos de los pasos 1 y 2 y sus dos rechazos (11 líneas: un evento del registro de la empresa de prueba y 10 líneas de request, con un tercero de sondeo cuyo teléfono es el de la consulta de duplicados); los canarios del procedimiento (los de D-1, las cuatro rutas de cuerpo de D-2 con posibles duplicados, alta, edición y rol, y dos rechazos) buscados con el test y, por separado, con `grep -i -c` sobre el volcado del log. | **Cero apariciones**: 0 de 0 en cada canario buscado (`d1-canary-20261208`, `555 0100 773`, `5550100773`, `d2-canary`, `20-99887766-5`, `99887766`, `99887755`, `Canario`, `7733`, `7734`, `7736`, `7737`, `987654321`, `rechazado`, `example.test`). Cada línea de ruta de terceros lleva el patrón (`/api/v1/parties/{partyId}`) y no la URL. |
| 2026-12-08 | (sin entorno desplegado) | **Proxy inverso, CDN, *tracing* o APM, registros de acceso del proveedor**: no existen en el repositorio ni hay un entorno desplegado. | **Pendiente**: el procedimiento está escrito; se ejecuta en cuanto exista un entorno con esos componentes, antes de habilitar las rutas de terceros con datos reales. |
| 2026-12-10 | Local de pruebas: PostgreSQL 18 y MinIO en contenedores de prueba, router y servicios reales, logger JSON de `crm serve`. | **Servidor de la aplicación** (adjuntos de 004): subida con canario en bytes y nombre, subida rechazada con canario y retiro, buscados en el log y en la auditoría. | **Cero apariciones** del canario, del *digest* y de la clave del objeto, con el log no vacío (prueba de adjuntos, hoy absorbida por `TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit`). |
| 2026-12-10 | (sin entorno desplegado) | **Proxy inverso, CDN, *tracing* o APM, registros de acceso del proveedor, y límites de cuerpo de 15 MiB + 64 KiB en el proxy**: no existen ni hay un entorno desplegado. | **Pendiente**: se verifica antes de habilitar los adjuntos con datos reales. |
| 2026-12-10 | Local de pruebas: PostgreSQL 18 y MinIO en contenedores de prueba, router y servicios reales de `internal/app`, logger JSON de `crm serve` y middleware de producción, Go 1.27.4. No se usó la base de desarrollo. | **Servidor de la aplicación** (núcleo de 004, D-1 y D-2): las 28 rutas de proyectos con canarios en la búsqueda, en cada cuerpo JSON (alta, corrección, etapa, notas, archivo, las 13 financieras y `margin-query`) y en los bytes y nombre de un archivo, con reenvíos y rechazos; log y auditoría. Métricas publicadas buscadas aparte por ids y contenido. | **Cero apariciones** en log y auditoría (`TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit`, 104 líneas revisadas, 28 rutas con su patrón) y en `/debug/vars` (`TestProjectMetricsCarryNoIdentifierNorContent`). |
| 2026-12-10 | (sin entorno desplegado) | **Proxy inverso, CDN, *tracing* o APM, registros de acceso del proveedor** para D-1 y D-2 de proyectos; **alertas** sobre las métricas del módulo. | **Pendiente**: no existen esos componentes ni un entorno desplegado; el procedimiento está escrito y se ejecuta antes de habilitar proyectos con datos reales. La *gauge* `attachment_cleanup_pending` se retiró del diseño el 2026-12-10 (arriba) y ya no es un pendiente. |
| 2026-12-11 | (sin entorno desplegado) | **Alertas** de `attachment_cleanup_oldest_pending_seconds` (24 h y 6 días) y de `-1` por más de 2 h en las *gauges* de limpieza, que ADR-037 devuelve al diseño. | **Pendiente**: no hay sistema de alertas ni entorno desplegado; hasta entonces la revisión diaria lee las *gauges* en `/debug/vars`. |
