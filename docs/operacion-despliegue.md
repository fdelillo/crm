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

## Proyectos (spec 004): archivos adjuntos privados (D-2 y D-3)

Diseño: [plan de 004](../specs/004-proyectos/plan.md) §4.4 y DD-10 a DD-13, [ADR-011](adr/011-almacenamiento-archivos-s3.md) y [ADR-036](adr/036-adjuntos-privados-y-compensacion-s3.md).

- **D-2 (cuerpos)**: ningún componente de la cadena registra el cuerpo de `POST /api/v1/projects/{projectId}/attachments`
  (*multipart*: bytes del archivo, nombre original y `request_id`). El servidor de la aplicación registra solo la ruta como
  patrón; ni los bytes, ni el nombre, ni la clave del objeto, ni su *digest* aparecen en sus líneas ni en la auditoría.
- **D-3 (almacén y límites)**: el *bucket* es privado y no tiene URL pública ni firmada: los bytes salen siempre por
  `GET .../attachments/{attachmentId}/content`, que decide el acceso por empresa antes de leer el objeto. Un proxy, balanceador o CDN
  delante del servidor tiene que admitir cuerpos de hasta 15 MiB + 64 KiB en esa ruta, no *cachear* respuestas
  (`Cache-Control: private, no-cache`) y no reescribir el `ETag`.

### Retirar y reintentar la limpieza de un archivo por empresa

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
y `TestRemoveAttachmentWithALostCommitAnswer` (`internal/project`, con MinIO real) y
`TestProjectAttachmentsLeaveNoCanaryInTheServerLogNorTheAudit` (`internal/app`).

### Registro de verificaciones

| Fecha | Entorno | Componentes revisados | Resultado |
|---|---|---|---|
| 2026-12-08 | Local de pruebas: PostgreSQL 18 en contenedor de prueba (el mismo de los tests de integración), router y servicios reales de `internal/app`, servidor HTTPS de prueba (`apitest`), Go 1.27.4; código de `main` en `bab1e2d` más la rama de este cambio. No se usó la base de desarrollo. | **Servidor de la aplicación**: logger de `crm serve` (JSON, nivel por defecto) y middleware de producción (no local), capturado durante los pedidos de los pasos 1 y 2 y sus dos rechazos (11 líneas: un evento del registro de la empresa de prueba y 10 líneas de request, con un tercero de sondeo cuyo teléfono es el de la consulta de duplicados); los canarios del procedimiento (los de D-1, las cuatro rutas de cuerpo de D-2 con posibles duplicados, alta, edición y rol, y dos rechazos) buscados con el test y, por separado, con `grep -i -c` sobre el volcado del log. | **Cero apariciones**: 0 de 0 en cada canario buscado (`d1-canary-20261208`, `555 0100 773`, `5550100773`, `d2-canary`, `20-99887766-5`, `99887766`, `99887755`, `Canario`, `7733`, `7734`, `7736`, `7737`, `987654321`, `rechazado`, `example.test`). Cada línea de ruta de terceros lleva el patrón (`/api/v1/parties/{partyId}`) y no la URL. |
| 2026-12-08 | (sin entorno desplegado) | **Proxy inverso, CDN, *tracing* o APM, registros de acceso del proveedor**: no existen en el repositorio ni hay un entorno desplegado. | **Pendiente**: el procedimiento está escrito; se ejecuta en cuanto exista un entorno con esos componentes, antes de habilitar las rutas de terceros con datos reales. |
| 2026-12-10 | Local de pruebas: PostgreSQL 18 y MinIO en contenedores de prueba, router y servicios reales, logger JSON de `crm serve`. | **Servidor de la aplicación** (adjuntos de 004): subida con canario en bytes y nombre, subida rechazada con canario y retiro, buscados en el log y en la auditoría. | **Cero apariciones** del canario, del *digest* y de la clave del objeto, con el log no vacío (`TestProjectAttachmentsLeaveNoCanaryInTheServerLogNorTheAudit`). |
| 2026-12-10 | (sin entorno desplegado) | **Proxy inverso, CDN, *tracing* o APM, registros de acceso del proveedor, y límites de cuerpo de 15 MiB + 64 KiB en el proxy**: no existen ni hay un entorno desplegado. | **Pendiente**: se verifica antes de habilitar los adjuntos con datos reales. |
