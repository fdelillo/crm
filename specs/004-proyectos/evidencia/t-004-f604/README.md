# T-004-F604: performance de Proyectos

Informe de NFR-F3/4/5/6 para S-24 a S-27. **Corrida final completa y válida:
`2026-12-15T15-41-33.005Z-7f2905ae`**, sobre el commit `1d1a40e`, después del arreglo de notas.
La evidencia de T-004-F604 queda documentada con la excepción explícita DD-F24.
**T-004-F603 (dispositivo real), T-004-F605 y el cierre del checkpoint F6 permanecen pendientes.**
Las cinco corridas previas se conservan completas como antecedentes, con sus resultados
y el estado que tenían antes de la corrida final.
Los scripts no instrumentan la aplicación. Las cuentas, clientes, proyectos, notas y el adjunto
son sintéticos; email `example.test`, contraseña y cookies viven solamente en memoria.

## Resultado final

Fuentes: [estado final](datos/2026-12-15T15-41-33.005Z-7f2905ae/measurement-status.json),
[carga](datos/2026-12-15T15-41-33.005Z-7f2905ae/load.json),
[render](datos/2026-12-15T15-41-33.005Z-7f2905ae/render.json),
[interacciones](datos/2026-12-15T15-41-33.005Z-7f2905ae/interactions.json) y
[requests](datos/2026-12-15T15-41-33.005Z-7f2905ae/requests.json).
`measured:true`, `partial:false`, `failure:null` y `verdict.pass:true`; no faltan bloques ni
celdas, `incompleteStatistics:0` y `failedBudgetsOrRequests:0`. Las dos
`acceptedExceptions` corresponden exclusivamente a `dialog/feedback`, una por dataset:
ambas conservan `budget:100` y `pass:false`. DD-F24 es una excepción explícita de 004;
el presupuesto de feedback sigue siendo 100 ms.

`approvesF604:false` expresa que el arnés no aprueba la tarea por sí solo. Este informe
coteja todos los bloques, el inventario gzip y la identidad de lo servido; no cierra
F603, F605 ni el checkpoint F6.

### JS gzip del build medido

Fuente: [screen-chunks.json](datos/build/screen-chunks.json), mismo commit e inventario
que la corrida final. Los compartidos nuevos se cuentan una sola vez. El incremento sale de
`operational`; restando solo entrada y panel 001 (`floors`) serían 48.771 B, que también cumple.

| NFR-F5 / medición                                             |           Umbral |    Medido | Veredicto |
| ------------------------------------------------------------- | ---------------: | --------: | --------- |
| Entrada pública `/login`, JS acumulado                        | ≤ 200.000 B gzip | 199.100 B | Cumple    |
| Entrada + panel 001, JS acumulado                             | ≤ 250.000 B gzip | 239.155 B | Cumple    |
| Incremento operativo 004 (sin lo ya alcanzable desde 001–003) |  ≤ 80.000 B gzip |  36.146 B | Cumple    |
| S-24 Listado/tablero, chunk exclusivo                         |  ≤ 40.000 B gzip |   6.876 B | Cumple    |
| S-25 Alta, chunk exclusivo                                    |  ≤ 40.000 B gzip |   2.091 B | Cumple    |
| S-26 Ficha, chunk exclusivo                                   |  ≤ 40.000 B gzip |  12.367 B | Cumple    |
| S-27 Edición, chunk exclusivo                                 |  ≤ 40.000 B gzip |   3.513 B | Cumple    |

### Carga, render e interacción

Cada p75 proviene de veinte muestras, con cinco calentamientos excluidos. Se redondean
milisegundos a una cifra decimal cuando hace falta; los JSON conservan la precisión completa.
Load se mide solo con 100 proyectos: «No aplica» en 1.000 es parte del protocolo.
En tablero, s1–s3 son las columnas en el orden del fixture de cada dataset;
`render.json` conserva sus identificadores y series separadas. Las columnas no tienen
gate de 150 ms: ese presupuesto se aplica únicamente a la lista.

| NFR / medición p75                          |                Umbral |         100 proyectos | 1.000 proyectos | Veredicto                             |
| ------------------------------------------- | --------------------: | --------------------: | --------------: | ------------------------------------- |
| F3 — `/projects`, LCP                       |            ≤ 2.500 ms |            1.367,9 ms |       No aplica | Cumple                                |
| F3 — `/projects`, CLS                       |                 ≤ 0,1 | 0,0002586213644416498 |       No aplica | Cumple                                |
| F3 — `/projects/:id`, LCP                   |            ≤ 2.500 ms |            1.364,5 ms |       No aplica | Cumple                                |
| F3 — `/projects/:id`, CLS                   |                 ≤ 0,1 |                     0 |       No aplica | Cumple                                |
| F4 — lista de 20, render                    |              ≤ 150 ms |              135,4 ms |        146,3 ms | Cumple                                |
| F4 — tablero móvil, columna s1, render      | Registrar por columna |               72,3 ms |         71,1 ms | Registrado, sin gate                  |
| F4 — tablero escritorio, columna s1, render | Registrar por columna |                173 ms |          169 ms | Registrado, sin gate                  |
| F4 — tablero escritorio, columna s2, render | Registrar por columna |              168,5 ms |        163,6 ms | Registrado, sin gate                  |
| F4 — tablero escritorio, columna s3, render | Registrar por columna |              160,8 ms |        158,4 ms | Registrado, sin gate                  |
| F3 — teclear, Event Timing                  | INP objetivo ≤ 200 ms |                 40 ms |           40 ms | Cumple en la muestra controlada       |
| F4 — teclear, feedback                      |              ≤ 100 ms |               43,3 ms |         42,3 ms | Cumple                                |
| F3 — filtrar, Event Timing                  | INP objetivo ≤ 200 ms |                 24 ms |           24 ms | Cumple en la muestra controlada       |
| F4 — filtrar, feedback                      |              ≤ 100 ms |               25,7 ms |         28,4 ms | Cumple                                |
| F3 — abrir diálogo de etapa, Event Timing   | INP objetivo ≤ 200 ms |                184 ms |          176 ms | Cumple en la muestra controlada       |
| F4 — abrir diálogo de etapa, feedback       |              ≤ 100 ms |              187,8 ms |        178,8 ms | No cumple 100 ms; aceptado por DD-F24 |
| F3 — agregar nota, Event Timing             | INP objetivo ≤ 200 ms |                 80 ms |           80 ms | Cumple en la muestra controlada       |
| F4 — agregar nota, feedback                 |              ≤ 100 ms |               78,8 ms |         74,1 ms | Cumple                                |

**Márgenes estrechos:** lista con 1.000 proyectos, 146,3/150 ms (3,7 ms);
Event Timing del diálogo con 100 proyectos, 184/200 ms (16 ms); entrada pública,
199.100/200.000 B (900 B). Los 199.028 B del inventario histórico no son el resultado
del build final. Estos márgenes describen esta corrida, sin asegurar holgura ante otra carga.
Event Timing emulado no demuestra INP de campo ni prueba en dispositivo real; F603 sigue pendiente.

### Requests y contenidos de adjuntos

Los dieciocho escenarios tienen `pass:true`: un GET por query/página/columna solicitada,
sin extras, duplicados, ausencias ni errores HTTP. Los conteos incluyen sesión y shell,
según la colección exacta documentada más abajo; no son solo los pedidos de proyectos.
Los bytes son cuerpos de respuesta API registrados, no gzip del JS ni bytes de red totales.

| Escenario     | GET 100 | GET 1.000 | Respuesta API 100 (B) | Respuesta API 1.000 (B) | Contenido de adjuntos, cada dataset |
| ------------- | ------: | --------: | --------------------: | ----------------------: | ----------------------------------- |
| `list`        |       6 |         6 |                19.572 |                  19.592 | 0 requests / 0 B                    |
| `search`      |       7 |         7 |                35.332 |                  35.370 | 0 requests / 0 B                    |
| `filter`      |       7 |         7 |                35.350 |                  35.385 | 0 requests / 0 B                    |
| `page`        |       7 |         7 |                35.331 |                  35.368 | 0 requests / 0 B                    |
| `mobile`      |       6 |         6 |                19.616 |                  19.636 | 0 requests / 0 B                    |
| `desktop`     |       8 |         8 |                51.145 |                  51.206 | 0 requests / 0 B                    |
| `column`      |       9 |         9 |                66.905 |                  66.987 | 0 requests / 0 B                    |
| `detail`      |       4 |         4 |                 2.201 |                   2.202 | 0 requests / 0 B                    |
| `attachments` |       5 |         5 |                 2.601 |                   2.602 | 0 requests / 0 B                    |

NFR-F6 y §21 cumplen en ambos datasets, incluida la metadata de un adjunto real sin
descargar su contenido al montar listado, ficha o sección Archivos.

## Metodología

- **Gzip:** inventario del `web/dist` existente después de `npm run build` y de compilar Go.
  AST TypeScript de los ESM emitidos, sin modificar Vite ni reconstruir desde el script.
  Cierre de imports estáticos por ruta; las cuatro raíces 004 son explícitas. El incremento
  es la unión del acceso operativo menos los chunks ya alcanzables desde pantallas 001–003
  del mismo build; cada compartido se cuenta una vez. `screen-chunks.json` conserva raíces,
  cierres y bytes. Los pisos de entrada/panel se calculan por separado y no se sustituyen
  por el cierre ampliado de pantallas previas. KB se interpreta conservadoramente como 1.000 B.
  Decisión metodológica de la orquestación (no cambia umbrales): únicamente `import(e.module)` en
  `assets/lib-*.js`, runtime SSR `loadRouteModule` de `react-router` **8.5.3**,
  `dist/production/lib/dom/ssr/routeModules.js:12`; en esta SPA no carga chunks propios.
  Se valida la versión instalada antes del inventario; una versión distinta o cualquier otro
  dinámico no literal aborta. `build-identity.json` registra cada excepción con chunk, posición,
  expresión, motivo y origen. Se aplicó una: `assets/lib-DkitO8TJ.js:1:85985`, offset 85984
  (offset base cero; línea/columna base uno). No se cambió el grafo de los demás imports ni umbrales.
- **LCP/CLS:** Lighthouse 13.5.0 sobre el binario HTTPS, móvil 412×915, CPU 4×, método
  `devtools`, latencia 165 ms, bajada 1.012.500 B/s y subida 168.750 B/s. Cada ruta tiene
  cinco calentamientos excluidos y veinte observaciones; las rutas nunca se mezclan.
  Se usan 100 proyectos. Se conservan configuración, entorno Lighthouse y advertencias por muestra.
  Cada navegación mide primera carga con caché fría: Lighthouse usa
  `disableStorageReset:false`; los calentamientos preparan el entorno, no la caché de la
  siguiente observación. Las corridas históricas usaron `disableStorageReset:true`
  (visita repetida) y no acreditan este protocolo nuevo de primera carga.
- **Render:** 100 y 1.000 proyectos en dos empresas, distribuidos uniformemente entre las
  cinco etapas genéricas. Cinco calentamientos y veinte muestras para cada variante:
  lista móvil de veinte filas, tablero móvil de una columna, tablero escritorio 1440×1000
  de tres columnas iniciales. Cada columna conserva su propia serie. CPU 4× y red local sin
  throttle: desde `PerformanceResourceTiming.responseEnd` hasta veinte links de proyecto
  presentes y dos `requestAnimationFrame`. Excluye transferencia y latencia API; incluye
  procesamiento JSON y presentación del cliente. Doble frame aproxima pintura; no es un
  timestamp del compositor ni un commit de React. Solo lista tiene el gate de 150 ms.
- **Interacción:** cinco calentamientos y veinte muestras por acción y volumen, con CPU 4×
  y `protocol.network`: latencia 165 ms, bajada 1.012.500 B/s y subida 168.750 B/s
  (no la red local sin throttle del bloque render). Tecleo por eventos de teclado CDP;
  filtro Estado con foco previo y tipeo de la inicial
  de la etiqueta visible de `value="open"` (typeahead nativo), sin flechas.
  La búsqueda conserva «sintético»: CDP `Input.dispatchKeyEvent` envía `keyDown`
  con `key`/`text`/`unmodifiedText` del carácter y su `keyUp`, para los nueve caracteres,
  incluida «é», con pausa de 20 ms. No usa `pressSequentially`, que inserta ese carácter
  sin `keydown` en la versión instalada. El contador esperado es nueve según el texto
  fijado en el protocolo (uno para filtro/diálogo/nota), independiente de `pending` o de
  lo observado. También se coteja la secuencia de teclas prevista: si falta un origen o
  feedback, se guarda incompleto con `feedbackMs:null`; nunca se aprueban ocho de nueve. Se espera
  explícitamente el cambio a `open`, con timeout de 10 s;
  click para abrir diálogo y para agregar nota. Event Timing con `interactionId > 0` y
  `durationThreshold:16`; máximo observado por secuencia. Sin entradas aplicables se guarda
  `null`, nunca cero ni un proxy de INP. Feedback de tecleo/filtro desde el `keydown`
  originante, incluyendo sus handlers y pintura; `input`/`change` solo detectan la
  respuesta visible. Feedback: Buscando…, cambio visible del select,
  diálogo presente o Agregando…, más dos frames. Se verifica completitud de todos los
  eventos de feedback esperados. El feedback no es la espera de respuesta final del servidor.
  Son observaciones controladas de interacción en Chromium emulado, no INP de campo ni
  evidencia de dispositivo físico: F603 permanece pendiente.
- **Requests/bytes:** escenarios lista, búsqueda asentada, filtro, segunda página, tablero
  móvil/escritorio, cuarta columna solicitada, ficha y sección Archivos con adjunto real.
  Todos los GET `/api/v1/` se comparan con la colección exacta de cada escenario
  (tabla siguiente), con queries normalizadas. Rechaza extras y ausencias, duplicados GET, lecturas por
  tarjeta de cliente/etapa/proyecto, falta de ficha o metadata y errores HTTP. Registra método,
  ruta/query sintética, status y bytes de respuesta. En fallos HTTP se agrega solamente
  `code`, `title`, `errors[].field/code` del problem, con valores sensibles saneados;
  nunca cuerpos de envío, cookies ni cabeceras. Un cuerpo no JSON se resume por tipo y bytes.
  Cualquier request de contenido de adjunto al montar falla, aun si devuelve cero bytes.
- **Estadística:** rango cercano `ceil(0,75×20)`, posición 15/20 ordenada. Solo serie con
  cinco calentamientos excluidos y veinte valores finitos produce p75. Gate incumplido,
  serie incompleta o N+1 causan salida 1. Solo `dialog/feedback` completo y fuera de
  presupuesto lleva `acceptedException: "DD-F24"`; conserva `budget:100`, p75 y `pass:false`.
  El veredicto lo enumera por ruta/p75/presupuesto en `acceptedExceptions`, sin sumarlo a
  `failedBudgetsOrRequests`. `dialog/eventTiming` >200 y cualquier otro feedback >100
  siguen fallando. DD-F24 no acepta series incompletas. Un resultado válido del bloque seleccionado no
  cierra otros bloques ni F604.

Cada navegación y cada acción se asientan con contador propio de requests en vuelo y reloj
monotónico del proceso del arnés: cero requests en vuelo y 500 ms continuos desde el último
request/fin/fallo, con timeout de 30 s. La espera siempre inicia un intervalo nuevo, aunque
la página ya estuviera quieta antes de actuar; no usa `networkidle`. Las acciones que consultan
o escriben arman la espera de su respuesta exacta antes de pulsar/teclear y luego esperan ese
silencio. Abrir el diálogo no espera una API inexistente. Ninguna espera cambia los timestamps
capturados en la página.

La matriz obligatoria contiene load: dataset 100 × dos rutas × LCP/CLS; render: dos datasets ×
lista de una serie, móvil de una y escritorio de tres; interacciones: dos datasets × cuatro
acciones × Event Timing/feedback; requests: dos datasets × nueve escenarios. Vacíos, celdas
faltantes o cualquier error de ejecución fuerzan `verdict.pass:false`. `verdict.pass` evalúa
solo los bloques seleccionados; `partial:true` identifica una corrida con `--only` o `--from`
que omite bloques. `approvesF604:false` deja explícito que el arnés no aprueba F604 por sí solo:
faltan cotejo del build y revisión de la evidencia. Los diagnósticos no satisfacen gates.

### GET exactos por escenario

Cada ruta de esta tabla se permite **una sola vez**. `C` es el conjunto común
`/api/v1/me`, `/api/v1/tenant`, `/api/v1/settings/labels`. `S` agrega `/api/v1/stages`
y `/api/v1/parties?role=customer&limit=20&offset=0`. `Q` es
`/api/v1/projects?limit=20&offset=0`; el orden de parámetros es indiferente.
`p` es el proyecto sintético elegido y `s1`–`s4` son las primeras cuatro etapas de su fixture.

| Escenario     | GET permitidos                                                                            |
| ------------- | ----------------------------------------------------------------------------------------- |
| `list`        | C + S + Q                                                                                 |
| `search`      | C + S + Q + `/api/v1/projects?q=sint%C3%A9tico&limit=20&offset=0`                         |
| `filter`      | C + S + Q + `/api/v1/projects?status=open&limit=20&offset=0`                              |
| `page`        | C + S + Q + `/api/v1/projects?limit=20&offset=20`                                         |
| `mobile`      | C + S + `/api/v1/projects?stage_id=s1&limit=20&offset=0`                                  |
| `desktop`     | C + S + una consulta `/api/v1/projects?stage_id=sN&limit=20&offset=0` por s1, s2 y s3     |
| `column`      | C + S + una consulta `/api/v1/projects?stage_id=sN&limit=20&offset=0` por s1, s2, s3 y s4 |
| `detail`      | C + `/api/v1/projects/p`                                                                  |
| `attachments` | C + `/api/v1/projects/p` + `/api/v1/projects/p/attachments?limit=20&offset=0`             |

Justificación de cada lectura: `/me` resuelve sesión/permisos (`web/src/features/auth/session.ts`,
`useSession`); `/tenant` y `/settings/labels` proveen empresa y terminología del shell
(`web/src/app/AppShell.tsx`, `useTenant`/`useLabels`). `/stages` provee etapas y filtros de
S-24 (`web/src/features/projects/ProjectsPage.tsx`, `useStages`). La consulta de `/parties`
provee la primera página del selector de clientes, montado también en tablero
(`web/src/features/projects/useCustomerPicker.ts`, `useParties`). No resuelve clientes por tarjeta.
Q y sus variantes son la página inicial, búsqueda asentada, filtro, segunda página y páginas
de las etapas solicitadas (`web/src/api/projects.ts`, `useProjects` y
`web/src/features/projects/ProjectBoard.tsx`). La lectura de `/projects/p` provee
la ficha (`web/src/features/projects/ProjectPage.tsx`, `useProject`). Solo Archivos monta la
página de metadata (`web/src/api/projectAttachments.ts`, `useProjectAttachments`); ningún
escenario abre contenidos ni monta notas/historia/finanzas. Se contrastó esta lista con los
`requests.json` históricos de ambos datasets y con esos hooks. Cualquier otro GET, incluso
veinte `/projects/{id}/notes`, `/projects/{id}/attachments`, `/parties/{id}/projects` o
`/parties?id=...`, falla aunque cada URL sea única.

## Condiciones y precondición declarada antes de la corrida final

Después de sembrar **cada dataset**, antes de lanzar cualquier navegador, se exige
`os.loadavg()[0] <= 3.0` (promedio de carga de 1 minuto, valor absoluto, no porcentaje
ni normalizado por CPU). Si supera 3,0, se espera con sondeos de 5 s hasta un máximo
de 300.000 ms (5 minutos). Si sigue alto o el dato no es válido, la invocación termina
con salida 1, mensaje de precondición y registro de lo observado. El navegador de ese
dataset no se inicia. Una lectura de exactamente 3,0 permite continuar.

Se lanza un navegador nuevo por dataset, después del gate; se cierra antes de sembrar
el siguiente. El control cubre **Lighthouse/load** y también render/interactions/requests,
incluidas corridas parciales y diagnósticos. Load solo se mide en el dataset de 100.
La siembra puede elevar temporalmente la carga; por eso el control se realiza después.
El gate no se repite entre muestras ni aborta una serie si la carga sube después.

Cerrar trabajos intensivos y dejar la máquina sin uso durante la medición. El gate es
una precondición de reproducibilidad, no demuestra ausencia de interferencia ni separa
CPU, I/O y planificación del sistema. En esta máquina hay 8 hilos lógicos.
`--skip-load-gate` permite omitirlo **explícitamente**: queda en
`environment.machineLoad.skipLoadGate`, en `gates[].bypass` y en cada observación con
`status:"bypass"`; `measurement-status.json` también conserva
`skipLoadGate:true` (o `false` si no se pidió). Esa corrida se debe identificar como realizada sin la precondición;
no usarla silenciosamente como la corrida final en condiciones controladas.

`environment.json` guarda `machineLoad` con umbral/espera/sondeo, `gates[]` por dataset
(con `observations[]`: fecha, tiempo transcurrido, los tres load averages y estado),
y `scopes[]` con `block`, `dataset`, `start/end` (`at`, `loadavg:[1,5,15 min]`).
Hay scopes de dataset completo, de cada bloque ejecutado y de cada muestra de render e
interacciones, incluidas las cinco de calentamiento. Las muestras incluyen además su
scope en `runs[].machineLoad`; variante/acción e iteración permiten correlacionarlo.
El fin se escribe mediante `finally`, incluso ante errores; una muestra fallida que
no alcanzó a producir métricas conserva su scope en el entorno y la corrida falla.
**La carga es un dato, nunca un filtro:** no se descarta, sustituye ni repite ninguna
muestra por su load average; solo se excluyen del p75 los cinco calentamientos previstos.

## Corridas previas

Lectura de `measurement-status.json`, `render.json`, `interactions.json`, `load.json`
y `requests.json` existentes, sin modificarlos ni recalcular un veredicto histórico.
Los p75 de la tabla se muestran redondeados a una cifra decimal cuando hace falta;
los JSON conservan toda la precisión. Fechas/ids en UTC. Todas las series presentes
están completas; `measured:true` solo significa que se ejecutaron los bloques seleccionados.
Las primeras cuatro corridas no tenían el nuevo gate ni carga por bloque/muestra. En ellas,
la condición de máquina tranquila/en uso y los rangos de carga son observaciones del usuario,
no lecturas conservadas en sus `environment.json`. La quinta sí conserva el gate y la carga
correlacionada por bloque/muestra.

| RUN_ID / bloques                                                                                | p75 fuera de umbral (ms), según JSON                                                                                                                                                 | Por qué no es la corrida final                                                                                                                   |
| ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `2026-12-15T01-17-10.677Z-5d54cfcd` — interactions, nocturna, máquina tranquila según usuario   | `dialog/feedback`: 100=179,4; 1.000=182,4 frente a ≤100. Event Timing del diálogo 176/176 cumple ≤200; los demás cumplen. Veredicto histórico: 2 fallos.                             | Parcial: faltan load/render/requests de esta invocación; anterior a DD-F24 y al registro/gate de carga. No se altera su veredicto original.      |
| `2026-12-15T01-40-47.060Z-091af2d3` — requests                                                  | Ningún fallo: 9 escenarios por dataset, todos con `pass:true`, cero contenidos de adjuntos. No hay p75 en este bloque.                                                               | Parcial: únicamente requests; no demuestra latencia ni reemplaza la corrida final.                                                               |
| `2026-12-15T12-48-22.454Z-d1ec25c2` — completa, máquina en uso; carga 5–6 según usuario         | Lista/100=154,8 frente a ≤150; `dialog/feedback` 100=171,0 y 1.000=254,7 frente a ≤100; `dialog/eventTiming` 1.000=256 frente a ≤200. Veredicto histórico: 4 fallos.                 | Incluye fallos fuera de DD-F24; carga sin registro correlacionable. Lista/1.000=144,0 cumple; notas cumplen; LCP/CLS y requests cumplen.         |
| `2026-12-15T13-20-03.745Z-024aabd5` — desde render, máquina en uso; carga 4,6–5,3 según usuario | `dialog/feedback` 100=173,7 y 1.000=224,4 frente a ≤100; `dialog/eventTiming` 1.000=224 frente a ≤200; `note/feedback` 1.000=175,9 frente a ≤100. Veredicto histórico: 4 fallos.     | Falta load y hay fallos fuera de DD-F24. **Lista/100=134,5 y lista/1.000=134,4 cumplen ≤150**: 134,5 no es un fallo.                             |
| `2026-12-15T14-34-04.557Z-305b255b` — completa, precondición de carga cumplida                  | Único incumplimiento: `note/feedback` 100=102,8 frente a ≤100; 1.000=96,4 cumple. Event Timing de nota 104/104 cumple ≤200. `dialog/feedback` 181,2/170,7 queda aceptado por DD-F24. | Corrida completa válida, con un fallo fuera de DD-F24; motivó el arreglo de notas. Cambió la aplicación después: debe repetirse toda la batería. |

En `d1ec25c2`, diálogo/1.000 tiene ráfagas Event Timing 232, 256, 320, 384, 312,
384, 472 ms y vuelve después a valores del orden de 168–176. La coincidencia con uso de
máquina hace plausible interferencia del host, pero estas corridas no permiten asignar
causalidad ni cuantificar cuánto es interferencia y cuánto es aplicación. No se borran
ráfagas ni se recalcula el p75 sin ellas. DD-F24 acepta exclusivamente el feedback modal;
los Event Timing 256/224 y la nota 175,9 siguen siendo fallos.

La corrida completa `d1ec25c2` registró LCP p75 885,881 ms en `/projects` y 954,084 ms en
ficha; CLS p75 0,0002586213644416498 y 0 respectivamente. Son antecedentes, no números
para completar la tabla final.

En `305b255b`, `partial:false`, sin bloques/celdas faltantes ni estadísticas incompletas,
`skipLoadGate:false` y `failedBudgetsOrRequests:1`. El gate avanzó sin bypass con carga de
1 minuto 2,8696 (100 proyectos) y 2,9624 (1.000), ambas ≤3. LCP/CLS, render y requests
cumplieron; DD-F24 acepta solo los dos feedback de apertura modal, no el feedback de nota.

La serie de notas acumula elementos con cada envío; el feedback pasa de aproximadamente
78 a 103 ms conforme crece la lista, con variación y picos conservados. Esto motivó revisar
la aplicación. La causa de trabajo repetido se confirmó en `components/ProjectNotes.tsx`:
los `li` estaban inline, por lo que cambios de `body`, validación `submitted`,
`create.isPending` y `writeBusy` volvían a renderizar todas las notas. Además,
`formatDateTime` construía cuatro `Intl.DateTimeFormat` por llamada. La serie por sí sola
no cuantifica cuánto aporta cada costo ni demuestra el resultado del arreglo.

El arreglo autorizado extrae `ProjectNoteItem` con `memo` y props primitivas estables,
incluido el año actual de la empresa como dependencia temporal del memo, conservando marcado, `firstNewRef`/`firstNewId`, `tabIndex` y entrega de foco
a la primera nota nueva de “Ver más”. `formatDateTime` reutiliza sus cuatro configuraciones
por zona horaria, sin cachear fechas ni datos de negocio. Los tests escritos primero
fallaron por formatos repetidos al teclear/validar/enviar y por construir formateadores de
nuevo; después verifican que solo se formatea la nota agregada, que el foco de paginación
se conserva, que el año se actualiza al rerenderizar tras medianoche local y que fechas con/sin año y cambios de zona/año producen la misma salida.
La corrida final `7f2905ae`, con el arreglo aplicado, dio 78,8 y 74,1 ms: ya no hay
incumplimiento. No se reutilizaron estos números como resultado de la aplicación corregida.

El inventario histórico del 14/12/2026 (Argentina), anterior al arreglo de notas y conservado
en el historial de git, registró entrada
199.028 B gzip, panel 239.109 B, incremento 004 36.050 B; chunks exclusivos S-24 6.874 B,
S-25 2.095 B, S-26 12.248 B y S-27 3.519 B: todos cumplían sus presupuestos.

## Excepción DD-F24 — apertura de diálogos modales

Decisión explícita del usuario del 15/12/2026, registrada en [ui.md §22](../../ui.md).
Se acepta exceder **solo** el feedback de 100 ms en apertura de diálogos modales.
El INP objetivo/Event Timing ≤200 ms del diálogo y el feedback ≤100 ms de todas las
demás acciones siguen exigidos. El arnés limita la aceptación a `dialog/feedback`;
no acepta globalmente los objetos marcados ni otras métricas del diálogo.

Diagnóstico comunicado por `frontend-developer` con profiler: página/lista/tablero no
presentaron re-render costoso (~8 ms). El montaje modal de Radix concentra recálculos
forzados de layout por Presence, scroll-lock/hideOthers y FocusScope (~45 ms), además
de radios Radix dentro del formulario (~40 ms). Es evidencia diagnóstica separada,
no una descomposición aditiva exacta del p75 de producción.

| Sonda con 100 proyectos                | Feedback p75 (ms) |
| -------------------------------------- | ----------------: |
| Diálogo actual                         |               184 |
| Radios reemplazados por botones planos |               143 |
| Radios fuera del formulario            |               164 |
| FormDialog vacío                       |               124 |
| FormDialog vacío y `modal={false}`     |                94 |

Los botones planos y el cambio de ubicación no alcanzaron 100 ms; eliminar contenido
tampoco. Desactivar modalidad llegó a 94 ms a costa del comportamiento modal. Se
preservó el patrón accesible/modal y el contenido requerido en vez de adoptar esas
variantes; no hubo cambio de aplicación ni de librerías en esta preparación. Estas
son sondas informadas por el diagnóstico previo, no mediciones ejecutadas en esta tanda.

La serie de nota cambia el propio dato observado: `medir-proyectos.mjs` navega en cada
iteración a `fixture.projects[0].id?section=notes`, agrega una nota al mismo proyecto y
espera «Agregaste la nota.». `seed-projects.mjs` crea una nota inicial en ese proyecto
(índice 0); luego se agregan las 25 notas de calentamiento+medición, sin reiniciar el
proyecto entre muestras. El número de notas persistidas pasa de 1 a 26. En la serie
nocturna de 100, las 20 muestras medidas empiezan en 79,6 ms y terminan en 100,8 ms,
con valores finales de 105,2 y 106,3 ms; en 1.000 empiezan en 78,0 y terminan en 97,5,
con valores tardíos de 104,4 y 111,3. Hay una tendencia aproximada de 80 a 100–105 ms,
no monotonía. El crecimiento de notas es un factor plausible; no demuestra por sí
solo la causa del aumento de feedback. La API pagina notas a 20 y no se aisló ese
factor del tiempo de ejecución ni de la carga del host. El protocolo y las muestras
se conservan, sin cambiar de proyecto para mejorar el resultado.

## Entorno

Inventario gzip: Node v26.8.1, TypeScript 5.9.3, Vite 8.3.4, React Router 8.5.3;
HEAD `1d1a40eaf7bed64a43845061441745c5a602e651`, árbol sin cambios fuera de `datos/`; 103 assets inventariados.
Frontend y binario se recompilaron desde ese commit antes de inventariar. Identidad completa y
hashes en `datos/build/build-identity.json`.

Corrida final de navegador `2026-12-15T15-41-33.005Z-7f2905ae`, de 15:41 a 16:18 UTC, mismo commit
y binario (SHA-256 `24d4265497e4c05bbd9463c5d34f941a33a6e0ba92a364609fd48a3eebc61266`).
Chromium 156.0.8078.4, Playwright 1.64.1, Lighthouse 13.5.0; macOS (Darwin 25.6.0) x64, Intel Core
i7-1068NG7 a 2,3 GHz, 8 hilos, 16 GiB. Viewport, red y CPU son los del protocolo. La precondición de
carga avanzó sin bypass con 2,897 (100 proyectos) y 2,781 (1.000), ambas ≤ 3. `environment.json`
conserva `machineLoad` por bloque, dataset y muestra.

## Archivos y validación

- `scripts/performance.mjs`: protocolo, CLI, percentiles, presupuestos y control HTTP puros.
- `scripts/performance.test.mjs`: pruebas sin red ni navegador.
- `scripts/medir-chunks.mjs`: manifiesto e identidad/gzip del build existente.
- `scripts/build-identity.mjs`: identidad git compartida, excluyendo solo `datos/`.
- `scripts/seed-projects.mjs`: siembra secuencial por API, también CLI opcional independiente.
- `scripts/browser-observers.mjs`: observadores efímeros inyectados por el harness.
- `scripts/medir-proyectos.mjs`: ejecución y persistencia de bloques separados.
- `datos/build/`: `build-identity.json`, `manifest.json`, `screen-chunks.json` generados por
  la corrida gzip sobre el build existente; contiene la excepción SSR auditada y todos los gates en verde.
- `datos/RUN_ID/`: entorno, assets servidos, resumen de siembra, muestras por bloque
  y estado (la corrida final y cinco previas). Cada invocación tiene directorio nuevo; no pisa una corrida previa.
- `diagnostics/RUN_ID/`: perfiles `COUNT-VARIANT-ITERATION.cpuprofile` o trazas `.trace.json`
  opcionales. Trazas conservan solo campos temporales y categorías, sin `args`, URLs,
  cabeceras o cuerpos. Diagnóstico de una iteración, nunca cuenta para aprobar la muestra.

La identidad contiene commit observado, diff tracked SHA-256, estado del árbol, binario,
SHA-256/bytes/gzip de cada asset y hashes de los siete scripts. No commitear ni editar archivos versionados entre el inventario y la medición: cambia la identidad y la corrida aborta. Antes de medir se verifica
binario/árbol/scripts y todos los assets servidos contra ese inventario. `served-assets.json`
usa `/assets/...`; `build-identity.json` usa `assets/...`: normalizar la barra inicial para
comparar SHA-256 y tamaño. Si cambia la app o binario, reconstruir y regenerar el inventario.
Si solo cambian estos scripts/documentos, regenerar el inventario para registrar sus hashes y
el diff actuales, sin afirmar una recompilación.
El inventario y su validación comparten el helper `scripts/build-identity.mjs` y el mismo
pathspec: `git diff HEAD --binary -- . ':(exclude)specs/004-proyectos/evidencia/t-004-f604/datos'`.
Excluir únicamente la evidencia generada impide que escribir `datos/build/` invalide el propio
inventario; un cambio tracked fuera de `datos/` sigue invalidándolo. Los hashes de todos los
scripts (incluido el helper) se verifican por separado. El test lo demuestra ejecutando
`medir-chunks.mjs` real sobre una copia del build y binario existentes en un clon temporal con
`datos/build/` versionado, sin commits ni modificaciones del inventario del worktree.
Los hashes de assets verifican lo servido; no equivalen a leer el proceso remoto del servidor.

Prueba de siembra sola del 14/12/2026 contra `https://localhost:8443`, con CA mkcert:
**intento 1 de un máximo de 2, salida 0**. Una cuenta, 10 clientes, 100 proyectos
verificados, 10 notas y 1 adjunto; 20 proyectos por cada una de las cinco etapas.
204 requests en **18.980 ms (18,98 s)**, separación de escrituras de 50 ms.
No se ejecutó el intento 2 ni la variante de 1.000, no se borraron datos. El resumen de esa
siembra se conservó fuera del repositorio sin credenciales. Esto valida la siembra chica,
no las mediciones de navegador ni el checkpoint F6.

Reproducción desde la raíz del worktree. Requiere dependencias ya disponibles, Chromium
instalado, `.env` local válido, PostgreSQL migrado, MinIO/bucket disponibles y certificados
mkcert en `.certs/`. No correr el CLI de siembra antes de medir: el medidor siembra y retiene
la sesión en memoria; la siembra independiente no permite reutilizarla.

Terminal A, en este orden:

```sh
cd "$(git rev-parse --show-toplevel)"
cd web && npm run build
cd ..
go build -o bin/crm ./cmd/crm
node specs/004-proyectos/evidencia/t-004-f604/scripts/medir-chunks.mjs specs/004-proyectos/evidencia/t-004-f604/datos/build
set -a
. ./.env
set +a
export APP_BASE_URL=https://localhost:8443
export HTTP_ADDR=:8443
export TLS_CERT_FILE=.certs/localhost.pem
export TLS_KEY_FILE=.certs/localhost-key.pem
export NODE_EXTRA_CA_CERTS="$(mkcert -CAROOT)/rootCA.pem"
docker compose up -d --wait
./bin/crm migrate up
./bin/crm serve
```

Reiniciar el servidor anterior antes del último comando para servir el binario recién compilado.
En terminal B:

```sh
cd "$(git rev-parse --show-toplevel)"
export NODE_EXTRA_CA_CERTS="$(mkcert -CAROOT)/rootCA.pem"
node specs/004-proyectos/evidencia/t-004-f604/scripts/medir-proyectos.mjs specs/004-proyectos/evidencia/t-004-f604/datos https://localhost:8443 --dry-run
node specs/004-proyectos/evidencia/t-004-f604/scripts/medir-proyectos.mjs specs/004-proyectos/evidencia/t-004-f604/datos https://localhost:8443
```

Repetición opcional: agregar `--only=render` para un bloque único o `--from=render` para render,
interacciones y requests. `--trace=render` o `--profile=render` generan diagnóstico separado,
sin combinar con `--from`/`--only`. También admiten `interactions` o `requests`; no `load`.
`--only=load` crea una sola cuenta/dataset de 100 y pasa un solo gate; no siembra ni
controla carga para 1.000. Las demás selecciones crean dos cuentas nuevas: respetar burst de altas por IP 5 y reposición
1/12 minutos, cuota global 30 y reposición 1/minuto. Ante 429 o resultado incierto se detiene
sin retry; respetar `Retry-After` antes de repetir. Ningún CLI reduce cuotas ni toca SQL.

Para diagnóstico de siembra sin navegador, `seed-projects.mjs OUTPUT ORIGIN --count=100`
crea una sola cuenta y 100 proyectos; `--count=1000` elige la variante grande. Sin `--count`
conserva ambas variantes y crea dos cuentas. `--dry-run` informa cuentas/datasets/archivos sin red.
No ejecutar esta prueba adicional como paso previo habitual de medición: consume cuentas y
la sesión no se puede reutilizar. Los clientes llevan emails `customer-N@example.test`,
válidos como único contacto por PartyCreate/003 e `internal/party/rules.go`.

Los errores de siembra y los HTTP del medidor identifican método, ruta sin query, status y
cuerpo problem saneado. Sin respuesta, status/body se indican `unavailable`; JSON inválido o
HTML no se vuelcan en crudo. Se excluyen detail, valores de campos, headers y propiedades ajenas
al diagnóstico; se ocultan contraseña de alta, cookies de sesión y tokens conocidos. No hay
reintentos automáticos. El medidor observa también descargas y mutaciones del contexto del
navegador; no hay URLs presignadas en este arnés, la subida es multipart por el backend.

Para usar el build existente sin recompilar la aplicación, el usuario debe regenerar la
identidad de scripts y del diff **después de terminar todas las ediciones/revisión**,
antes de medir. Este comando realiza el inventario/gzip y escribe `datos/build/`:

```sh
node specs/004-proyectos/evidencia/t-004-f604/scripts/medir-chunks.mjs specs/004-proyectos/evidencia/t-004-f604/datos/build
```

Si se desea conservar intacto también el inventario histórico, copiar primero `datos/build/`
a una ubicación de archivo elegida por el usuario. El medidor busca el inventario vigente
bajo `OUTPUT/build/`; no usar hashes de scripts antiguos para saltear su validación.
Los comandos de terminal A reconstruyen solo si se elige recompilar antes de inventariar.

Validación: `node --test` de `performance.test.mjs` desde la raíz, `node --check` de todos los
scripts y Prettier con `--config web/.prettierrc.json`. El arnés y el arreglo de notas tuvieron
revisión independiente antes de la corrida final. **T-004-F603, T-004-F605 y el checkpoint F6
permanecen pendientes.**
