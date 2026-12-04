# ADR-032: Búsqueda incremental por texto: normalización en Go, columna de búsqueda y búsqueda por contenido acotada por empresa

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 003, 2026-12-04)
**Fecha**: 2026-12-04 (corregido antes de aprobarse con las revisiones 1 y 2 del PR #91: una columna
de búsqueda por **cada** campo de texto buscable, incluido el email; el término en la URL con
requisito de despliegue; los identificadores completos en el cuerpo de un `POST`, con su propio
requisito de despliegue)
**Origen**: spec 003 (`specs/003-terceros/plan.md`, DD-6, DD-21; FR-004, P-6); lo pueden usar 004
(búsqueda de proyectos, FR-007 de 004) y las specs siguientes

## Contexto

La spec 003 pide buscar terceros "mientras se escribe", por nombre, teléfono, email y documento, sin
distinguir mayúsculas ni acentos, encontrando el texto en cualquier parte (P-6). Es la primera
búsqueda por texto del sistema; 004 pide otra (proyectos) y las listas de 006 y 007 filtran por
tercero.

Restricciones: PostgreSQL 18 con RLS forzada y un rol por empresa (ADR-005); toda consulta filtra por
`tenant_id`; sin dependencias nuevas salvo justificación; el volumen supuesto es de hasta ~10.000
terceros por empresa y ~1.000 empresas (S-1 del plan de 003, S-3 de 001). La base de desarrollo usa
la imagen oficial de PostgreSQL, pero el *locale* de la base de producción no está fijado en ningún
documento, y `lower()` de PostgreSQL depende de él para letras no ASCII. Los emails pueden tener
letras no ASCII (`net/mail` admite direcciones Unicode, y el email de usuario de 001 se valida con
él).

## Decisión

1. **La normalización es una función pura de Go**, `textsearch.Fold`, en un paquete técnico nuevo
   `internal/platform/textsearch`: minúsculas (`strings.ToLower`), letras latinas con tilde,
   diéresis o virgulilla a su letra base (`á`→`a`, `ü`→`u`, `ñ`→`n`, `ç`→`c`, también mayúsculas), y
   espacios repetidos a uno, sin espacios en los extremos. El mismo paquete ofrece `EscapeLike` (para
   que `%`, `_` y `\` del usuario no actúen como comodines) y `Digits` (solo los números de un
   texto).
2. **Cada campo de texto buscable tiene su columna de búsqueda**, con el valor de `textsearch.Fold`,
   que el servicio escribe en la **misma sentencia** que el campo de origen. En `parties`:
   `search_name` (del nombre) y `email_search` (del email). El campo de origen se sigue guardando y
   mostrando como siempre (el email, en minúsculas y con sus acentos); la columna de búsqueda nunca
   sale en la API. El término de búsqueda se normaliza con la misma función. Los campos numéricos
   (teléfonos, documentos) se buscan por sus dígitos.
3. **Coincidencia por contenido** con `LIKE '%' || término || '%' ESCAPE '\'` sobre las columnas de
   búsqueda, **siempre** con `tenant_id = $1` y un índice B-tree que empieza por `tenant_id` y sigue
   por la columna de búsqueda principal: la consulta recorre solo las filas de una empresa. **Sin
   extensiones** (`pg_trgm`, `unaccent`).
4. **Orden**: primero los resultados cuyo campo principal empieza con el término, después el resto,
   cada grupo por la columna de búsqueda y el `id`. Paginación por `limit` y `offset` con `has_more`.
5. **El término viaja en el *query string*** de un `GET` de lista (convención de las listas). Como
   puede contener datos personales, el plan que adopte este ADR fija un **requisito de despliegue
   verificable**: ningún componente (servidor, proxy inverso, *tracing*, registro de accesos)
   registra el *query string* de esa ruta (en 003, el requisito D-1). Los criterios que identifican
   a una persona completa (teléfono, email o documento enteros, como los de la consulta de
   duplicados de 003) no van en la URL sino en el cuerpo de un `POST`, con su propio requisito
   verificable: ningún componente registra esos cuerpos (en 003, el requisito D-2).
6. **Compuerta de performance**: el plan que adopte este ADR mide la búsqueda con el volumen
   supuesto. Si una empresa supera ese volumen o la compuerta falla, la salida es un índice GIN de
   trigramas (`pg_trgm`) sobre las columnas normalizadas, con un ADR nuevo.

## Fundamento

- Una función pura de Go se prueba con una tabla, sin base, y da el mismo resultado en cualquier
  entorno: no depende del *locale* de la base ni de la volatilidad de funciones SQL.
- Normalizar al escribir hace que la consulta compare columnas ya preparadas, sin funciones por fila.
  Una columna por campo (y no una sola columna concatenada) mantiene el orden por nombre y permite
  saber qué campo coincidió.
- Con el filtro por empresa, el costo depende del tamaño de **una** empresa, no del de la tabla: con
  ~10.000 filas por empresa un recorrido acotado por índice es suficiente, y la compuerta lo verifica.
- Sin extensiones no hay que instalarlas en cada base ni coordinar su versión, y el bootstrap de
  roles (ADR-004) no cambia.
- Un paquete de `platform` no depende de ningún dominio: 004 lo reutiliza sin importar `party`.
- El término de búsqueda es lo que el usuario va tecleando (casi siempre parcial) y se pide en cada
  pausa del tecleo: un `GET` de lista es la forma natural y coincide con las listas de 001 y 002. El
  riesgo de que quede en un registro se controla con requisitos de despliegue verificables (uno para
  la URL y otro para los cuerpos), no con una forma de pedido distinta para cada lista.

## Alternativas consideradas

- **Extensión `unaccent` con una función envoltorio `IMMUTABLE`**: `unaccent()` es `STABLE` (depende
  de un diccionario), así que usarla en un índice o una columna generada exige declarar inmutable algo
  que no lo es; suma una extensión a cada base.
- **Función SQL `IMMUTABLE` con `translate(lower(…))` y columna generada**: todo en la base, pero
  `lower()` depende del *locale* (con `C` no pasa "Á" a "á") y la regla quedaría repartida entre la
  migración y los tests.
- **Normalizar solo el nombre y comparar el email en minúsculas**: no cumple "sin acentos" para un
  email Unicode ("joao" no encuentra "joão@…"); lo detectó la revisión 1 del PR #91.
- **Una sola columna con todos los campos concatenados**: una columna menos, pero pierde el orden por
  nombre y qué campo coincidió, y un término podría coincidir entre el final de un campo y el
  comienzo del siguiente.
- **`pg_trgm` desde el principio**: es una extensión *trusted* (la instala quien tenga `CREATE` sobre
  la base) y su índice GIN acelera `LIKE '%x%'` (documentación de PostgreSQL, módulo `pg_trgm`), pero
  es una dependencia de infraestructura que el volumen supuesto no necesita. Queda como salida.
- **Búsqueda de texto completo (`tsvector`)**: busca por palabras o prefijos, no por contenido;
  tokeniza mal teléfonos y documentos.
- **`ILIKE` sin normalizar**: "perez" no encuentra "Pérez".
- **Buscar con `POST` y el término en el cuerpo**: saca el término de la URL, pero rompe la
  convención de las listas (paginación y filtros como query) y no elimina el riesgo de los registros
  de cuerpos; se prefiere el requisito de despliegue.
- **Buscar en el cliente** (descargar la agenda completa): datos personales de toda la agenda en cada
  celular y transferencia innecesaria en redes móviles.

## Consecuencias

- Ganás: una búsqueda predecible y probada sin base; ninguna dependencia nueva; un mecanismo
  reutilizable.
- Aceptás: una columna derivada por campo buscable, que su servicio tiene que mantener (lo vigila un
  test por entidad); **cambiar `Fold` obliga a recalcular las columnas existentes** (una tarea de
  migración con el mismo código Go); `Fold` solo cubre letras latinas (suficiente para un producto en
  español); la búsqueda por contenido recorre las filas de la empresa, aceptable hasta el volumen
  supuesto y con salida definida si se supera; cada despliegue tiene que verificar que no registra ni
  el *query string* de las rutas de búsqueda ni los cuerpos con identificadores completos.
