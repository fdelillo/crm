# Research: Terceros (backend)

**Spec**: [`spec.md`](spec.md) · **Plan**: [`plan.md`](plan.md) · **Fecha**: 2026-12-04
**Estado**: Aprobado (2026-12-04), junto con la spec y el plan.
**Revisión 2026-12-04 (PR #91, revisión 1 de Codex; decisiones del usuario)**: R-5 separa la unicidad
exacta del teléfono de la clave de aviso y fija la regla de los números cortos; R-7 suma la columna
de búsqueda del email; R-10 pasa a `POST`; R-16 nuevo (por qué la búsqueda queda en `GET`).
**Revisión 2 y aprobación (2026-12-04)**: R-10 suma el requisito de despliegue de los cuerpos (D-2);
R-11 suma cómo se modela la variante de P-1 elegida por el usuario (permiso nuevo
`suppliers.manage_contact`).

Alternativas evaluadas por decisión. Criterios que se repiten (los de 001 y 002): (1) simplicidad
para un equipo con Go intermedio, (2) seguridad del aislamiento, de los datos personales y del
dinero, (3) una sola unidad desplegable, (4) no condicionar a las specs siguientes (004 a 010) ni a
la UI actual. Cada decisión estructural tiene su ADR; las locales, su `DD-n` en el plan.

---

## R-1 Dónde vive la agenda → DD-1

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Módulo `party` con tres tablas propias** | El nombre que anticipa ADR-001; 004 a 010 dependen de un módulo chico que no conoce identidad ni configuración | Un módulo más que cablear | **Elegida** |
| Dentro de `settings` | Ya existe y es "de la empresa" | Mezcla configuración (sin datos personales, sin borrado) con una agenda con datos personales y reglas propias; `settings` crecería con cada spec | Descartada |
| Un módulo por rol (`customer`, `supplier`…) | Separación por rol | Una persona con dos roles cruza módulos; la búsqueda y los duplicados son de la agenda completa | Descartada |

## R-2 Modelo de roles → DD-2, ADR-031

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Filas en `party_roles`, una por tercero y rol** | FK real hacia el rol para las cuentas corrientes de 007; datos propios del rol en su fila; agregar un rol nuevo es un valor del `CHECK` | Una tabla y un `JOIN` más | **Elegida** |
| Booleanos en `parties` (`is_customer`…) | Una tabla | Una FK no apunta a un booleano; datos del rol mezclados con el contacto | Descartada |
| Una tabla por rol | Tipos por rol | Duplica el contacto de una persona con dos roles; búsqueda sobre cuatro tablas | Descartada |
| `text[]` de roles | Compacto | Sin FK, sin datos por rol, sin `CHECK` simple por elemento | Descartada |

## R-3 Quitar un rol → DD-4, ADR-031

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Retiro lógico (`removed_at`) y reactivación de la misma fila** | Las cuentas de 007 siguen apuntando al rol; reasignar recupera la historia (P-8) | Filas de roles quitados | **Elegida** |
| `DELETE` de la fila | Simple en 003 | En 007 rompe las FK o borra historia financiera (`CASCADE`) | Descartada |
| Fila nueva en cada asignación (historial de asignaciones) | Guarda cada período | Las cuentas de 007 tendrían que elegir a qué asignación apuntar; la spec no pide el historial de asignaciones (la auditoría ya lo registra) | Descartada |

## R-4 Retiro de un tercero → DD-3, ADR-031, P-7

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Solo archivar (sin borrado físico)** | Un concepto; referencias de 004 a 010 siempre resolubles; igual que la configuración (ADR-028) | Conserva datos personales (la supresión necesitaría un ADR de anonimización) | **Elegida** |
| Borrar si no hay referencias, archivar si hay | Limpia los errores de carga | `party` no puede leer tablas de 004 a 010 (ADR-001): necesitaría un puerto por spec; el comportamiento cambia con la antigüedad de la empresa | Descartada |
| Borrado lógico (`deleted_at`) además de archivar | Separa "error de carga" de "ya no opero" | Dos conceptos para el usuario (principio I) | Descartada |

## R-5 Teléfonos → DD-7, P-3, P-5

Almacenamiento:

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Tabla `party_phones`, reemplazo completo de la lista** | Columnas tipadas con `CHECK` por teléfono; índice de duplicados por teléfono; el orden es una columna | Una tabla con `DELETE` (excepción al checklist, declarada) | **Elegida** |
| Columnas fijas `phone_1`…`phone_5` en `parties` | Sin tabla | Cinco índices para duplicados; validación repetida | Descartada |
| `jsonb` con los teléfonos + arreglo de claves con índice GIN | Una fila | Validación de forma solo en Go; `CHECK` sobre `jsonb` incómodos; sqlc con tipos genéricos | Descartada |
| Endpoints por teléfono (`POST/DELETE /parties/{id}/phones`) | Cambios finos | Más pedidos para editar una ficha; el formulario ya edita la lista completa (una pantalla) | Descartada |

Identidad del número dentro de un tercero (revisión 1 del PR #91):

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Unicidad por la forma exacta (`normalized_number`: `+` opcional y todos los dígitos)** | Impide cargar dos veces el mismo número escrito con otros separadores; nunca rechaza dos números distintos | Dos formas del mismo número ("11 4567-8901" y "011 4567-8901") se pueden guardar juntas (raro, inofensivo) | **Elegida** (decisión del usuario) |
| Unicidad por la clave de aviso (últimos 8 dígitos) | También ataja "011…" contra "11…" | Rechaza números distintos que terminan igual ("+1 212 555 0199" y "+44 20 2555 0199"): una heurística de aviso no puede bloquear | Descartada (era el diseño inicial; hallazgo de la revisión) |
| Unicidad por una forma E.164 calculada | Identidad real | Exige la tabla de códigos de área para quitar el "15" (ver abajo) | Descartada |
| Sin unicidad | Nada que validar | Permite el mismo número repetido en una ficha | Descartada |

Normalización, aviso de duplicados y WhatsApp:

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Texto libre; se guardan el número escrito y su forma exacta; aviso por los últimos 8 dígitos (el número completo si tiene 6 o 7); WhatsApp derivado al leer, solo con 8 dígitos o más y sin ambigüedad** | Carga rápida; el aviso cubre "011 15…", "+54 9 11…" y "11…"; los números cortos se comparan enteros; la regla de WhatsApp se puede corregir sin migrar | El "15" intercalado no da WhatsApp (solo "Llamar"); un número local de 6 o 7 dígitos tampoco | **Elegida** |
| Ignorar los números de menos de 8 dígitos en el aviso | Más simple | Un duplicado de un número corto válido no se avisaría (hallazgo de la revisión) | Descartada |
| Subir el mínimo a 8 dígitos | Una sola regla | Rechaza números locales cortos que existen (localidades chicas) | Descartada (decisión del usuario) |
| Convertir todo a E.164 al guardar | Un formato | Quitar el "15" exige la tabla de códigos de área argentinos (de 2 a 4 dígitos); un error de conversión guarda un número equivocado | Descartada |
| Carga estructurada (país, área, número, celular) | E.164 exacto | Cuatro campos por teléfono (SC-001) | Descartada (P-3 B) |
| Librería de teléfonos (p. ej. un port de libphonenumber) | Reglas de todos los países | Dependencia grande para un caso de un solo país; no verificada su precisión con el "15" argentino | Descartada |

## R-6 Documento → DD-8, P-4

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Solo dígitos, 7, 8 u 11; sin verificar el dígito verificador; clave de duplicados generada** | Ayuda sin bloquear (supuesto de la spec); duplicados DNI ↔ CUIT por una columna generada | Un CUIT con un error de tipeo se guarda (la UI lo advierte con `web/src/lib/cuit.ts`) | **Elegida** |
| Texto libre | Nunca molesta | Rompe la búsqueda por números y los duplicados | Descartada |
| Bloquear como 001 (`invalid_tax_id`) | Datos limpios | Contradice el supuesto de la spec | Descartada |
| Tipo de documento + número | Explícito | Un campo más; el largo ya distingue DNI de CUIT/CUIL | Descartada |

## R-7 Normalización para la búsqueda → DD-6, ADR-032

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **`textsearch.Fold` en Go + una columna de búsqueda por campo (`search_name`, `email_search`) escrita por el servicio** | Función pura probada sin base; independiente del *locale* de PostgreSQL; sin extensiones; el email se busca sin acentos y se sigue mostrando como se guardó | Cambiar la regla exige recalcular las columnas | **Elegida** |
| Buscar el email en minúsculas, sin columna propia | Una columna menos | "joao" no encuentra "joão@…": no cumple P-6 (hallazgo de la revisión 1) | Descartada |
| Guardar el email ya plegado (sin acentos) en `email` | Una columna | Se mostraría y se usaría un email distinto del que escribió el usuario | Descartada |
| Columna generada con una función SQL `IMMUTABLE` (`translate(lower(…))`) | La base la mantiene sola | `lower()` depende del *locale* de la base, que no está fijado; regla en SQL y tests en Go | Descartada |
| `unaccent` + función envoltorio `IMMUTABLE` | Estándar en PostgreSQL | `unaccent()` es `STABLE`; extensión en cada base | Descartada |
| `ILIKE` sin normalizar | Nada que mantener | No encuentra "Pérez" con "perez" | Descartada |

## R-8 Coincidencia y costo de la búsqueda → DD-6, ADR-032, P-6

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Contenido (`LIKE '%t%'`) acotado por empresa con índice B-tree `(tenant_id, search_name, id)`** | Lo que espera el usuario; teléfonos por los últimos números; costo proporcional a una empresa | Recorre las filas de la empresa (verificado por la compuerta T-003-B801) | **Elegida** |
| Prefijo de palabra | Usa índices B-tree | "4567" no encuentra "11 4567-8901"; obliga a tokenizar | Descartada (P-6 B) |
| `pg_trgm` (GIN) desde el principio | Escala a tablas grandes; acelera `LIKE '%x%'` (documentación de PostgreSQL) | Extensión sin necesidad con el volumen supuesto | Salida si la compuerta falla |
| Texto completo (`tsvector`) | Ranking | Prefijos, no contenido; teléfonos mal tokenizados | Descartada |

Orden de resultados: primero `search_name` que empieza con el término, después el resto, cada grupo
alfabético. Un ranking por similitud (trigramas) queda descartado: sin `pg_trgm`, no hay función
barata que lo calcule.

## R-9 Paginación → DD-19

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **`limit` (1..100, default 20) + `offset`, con `has_more` (pide `limit + 1`)** | Simple; funciona igual con y sin término; sin cuenta total | Con altas concurrentes puede repetir o saltear una fila entre páginas | **Elegida** |
| *Keyset* (cursor opaco por `search_name, id`) | Estable ante altas | Con el orden "prefijo primero" el cursor lleva tres valores; más difícil de probar | Descartada |
| Sin paginación | Mínimo | Una agenda de miles en un celular | Descartada |
| Cuenta total (`count(*)`) | La UI muestra "N resultados" | Una consulta más por pulsación de tecla | Descartada |

## R-10 Aviso de posibles duplicados → DD-9, DD-21, P-5

Forma de la consulta:

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Consulta aparte con `POST /parties/possible-duplicates` y los criterios en el cuerpo; el alta nunca falla por duplicado** | Teléfono, email y documento completos nunca quedan en una URL ni en registros de accesos; avisa mientras se carga; el alta queda en un pedido (SC-001); sin estado | Un `POST` que no escribe (se aclara en el contrato y en el plan; el CSRF de 001 lo cubre igual) | **Elegida** (decisión del usuario, revisión 1 del PR #91) |
| `GET` con los criterios en el *query string* | Lectura idiomática | Datos personales completos en la URL: cualquier proxy, *tracing* o registro de accesos que guarde la URI los persiste; depende de una configuración de despliegue | Descartada (era el diseño inicial; hallazgo de la revisión) |
| Alta en dos pasos: `409 possible_duplicate` y reenvío con confirmación | El servidor garantiza el aviso | Dos pedidos en el caso con duplicado; un `ErrorCode` nuevo que no es un error; el usuario se entera al final | Descartada |
| El alta devuelve los duplicados en la respuesta | Un pedido | Avisa cuando ya se creó el duplicado | Descartada |

Cómo se verifica que el cuerpo no queda registrado (revisión 2 del PR #91):

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Requisito de despliegue propio, D-2, con un cuerpo canario en `POST /parties/possible-duplicates` que no aparece en los registros de ningún componente** | Separado de D-1, cada uno con su canario y su ámbito (URL contra cuerpo); se verifica igual en cada entorno | Una verificación más en cada entorno | **Elegida** (decisión del usuario) |
| Ampliar D-1 para que cubra cuerpos | Un requisito menos | Mezcla dos condiciones distintas (no registrar la URL de una ruta y no registrar los cuerpos de otra) | Descartada |
| Afirmarlo sin verificar ("ningún componente registra cuerpos") | Nada que hacer | Un proxy o APM que registra cuerpos de `POST` no se detectaría (hallazgo de la revisión 2) | Descartada |

Teléfonos cortos en el aviso: ver R-5 (se comparan completos).

## R-11 Visibilidad y permisos por rol del tercero → DD-5, P-1

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Permiso base en la ruta (`customers.manage`) + reglas por rol del tercero en el servicio, con los permisos de la matriz (`authz.Can`)** | La matriz sigue siendo el único lugar que mapea rol → capacidad (ADR-013) | La regla fina vive en el servicio (ADR-013 lo admite) y necesita tests propios | **Elegida** |
| RLS por rol del usuario | En la base | El rol de PostgreSQL es por empresa, no por usuario (ADR-005); habría que pasar el rol del usuario por sesión de base | Descartada |
| Endpoints separados por rol (`/customers`, `/suppliers`…) | Permiso por ruta | Un tercero con dos roles aparece en dos recursos; la búsqueda es de la agenda | Descartada |

Cómo modelar la variante de P-1 aprobada (el Operador da de alta proveedores y edita su contacto,
pero no les quita el rol ni los archiva):

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Permiso nuevo `suppliers.manage_contact` (Administrador y Operador) para dar de alta el rol de proveedor y editar su contacto; `suppliers.view_contact` sigue siendo "ver"; retirar el proveedor sigue en `party_finances.manage`** | Cada permiso dice lo que permite; un permiso por fila de FR-007 (ADR-013); cambio aditivo: un valor más en el enum `Permission` del contrato de 001 (*minor*, v0.7.0) y en `/me`; el frontend no tiene mapas exhaustivos sobre `Permission`, así que solo se regeneran los tipos | Toca 001: spec (fila de FR-007), `internal/authz`, su test de matriz y el contrato; dos permisos que hoy tienen los mismos roles | **Elegida** |
| Reinterpretar `suppliers.view_contact` como "ver, dar de alta y editar el contacto" | Ningún cambio de código ni de enum; solo descripciones (contrato de 001 *patch*) | Un permiso llamado "ver" que habilita escrituras: un error de lectura de quien mantenga la autorización (o de un rol futuro de solo lectura) concede escrituras sin querer; renombrarlo después rompe el enum | Descartada |
| Permiso nuevo que reemplace a `suppliers.view_contact` (renombrarlo) | Un solo permiso para proveedores | Quitar un valor del enum es un cambio *major* del contrato de 001 | Descartada |
| Sin permiso: reglas por rol del usuario dentro de `party` (`if role == operator`) | Nada que tocar en 001 | Contradice ADR-013 ("no hay chequeo de rol por endpoint fuera de la matriz") | Descartada |

## R-12 Preparar la regla del saldo de 007 → DD-16, ADR-031

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Interfaz `party.RoleBalances` (en la transacción) con una implementación sin saldos en 003, y el protocolo de locks fijado** | 007 solo aporta la implementación y el código de error; la carrera queda resuelta desde ahora | Una interfaz con una sola implementación trivial hasta 007 | **Elegida** (lo pide el pedido de diseño) |
| Nada en 003 (como 002 con `StageUsage`) | YAGNI estricto | 007 tendría que modificar el caso de uso de `party` y decidir los locks sobre un código ya en producción | Descartada |
| Interfaz y código `role_has_balance` ya en 003 | Contrato completo | Un `ErrorCode` que nunca se emite en 003 obliga a tocar el contrato de 001 y el mapa exhaustivo del frontend sin uso | Descartada |

## R-13 Dato de referencia del empleado → DD-11, P-10

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Columnas en la fila del rol `employee`: `Money` + período** | Datos del rol en su fila (ADR-031); un `CHECK` impide ponerlos en otro rol | Tres columnas nulas en las demás filas | **Elegida** |
| Tabla `employee_profiles` | Separación | Una tabla para tres columnas | Descartada |
| Columnas en `parties` | Una tabla | Dato de un rol en el contacto: el Operador lo recibiría con la ficha de un cliente que también es empleado | Descartada |

## R-14 Edición parcial → DD-18

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **`PATCH` con `Patch[T]` propio de `party` (ausente vs. `null`); `phones` reemplaza la lista** | Mismo criterio que el catálogo de 002; la lista completa es lo que edita el formulario | Un genérico de tres líneas repetido en otro módulo | **Elegida** |
| Importar `settings.Patch` | Sin repetir | Acopla la agenda a la configuración por un tipo | Descartada |
| Mover `Patch[T]` a `platform` | Un solo tipo | Toca código de 002 ya revisado; "un poco de copia es mejor que un poco de dependencia" | Descartada (se puede hacer cuando haya un tercer usuario) |
| `PUT` completo | Sin ausente/`null` | Obliga a reenviar todos los campos en cada edición, también los que no cambiaron | Descartada |

## R-15 Roles en la API → DD-20

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **Subrecurso `PUT/DELETE /parties/{id}/roles/{role}`** | Idempotente; el permiso depende del rol de la ruta y se decide antes de buscar; el cuerpo del `PUT` lleva los datos del rol | Dos rutas más | **Elegida** |
| `roles` dentro del `PATCH` del tercero | Un endpoint | Mezcla datos de contacto con operaciones que en 007 consultan saldos; el permiso depende del contenido del cuerpo | Descartada |
| `POST /parties/{id}/roles` + `DELETE …/{role}` | Clásico | `POST` no idempotente para algo que es "que tenga este rol" | Descartada |

## R-16 El término de búsqueda en la URL → DD-21, ADR-032 §5

| Opción | A favor | En contra | Veredicto |
|---|---|---|---|
| **`GET /parties?q=…` y requisito de despliegue D-1 verificable (ningún componente registra el *query string* de `/api/v1/parties`)** | Convención de las listas (filtros y paginación en la query, como 001 y 002); un pedido por pausa de tecleo; el término es casi siempre parcial; el log de `httpx` ya no registra el *query string* | Depende de que cada despliegue cumpla D-1 (se verifica con un canario, plan §12.3) | **Elegida** (decisión del usuario) |
| `POST /parties/search` con el término en el cuerpo | Sin datos en la URL | Rompe la convención de lista; filtros y paginación en el cuerpo; un `POST` por pulsación | Descartada |
| `GET` sin requisito de despliegue (supuesto, como el S-7 inicial) | Nada que hacer | Un supuesto no verificado sobre datos personales (hallazgo de la revisión 1) | Descartada |
