# T-002-F604: reporte de performance (2026-12-04)

Spec 002, Fase F6. Requisitos: NFR-F1, NFR-F2 y NFR-F6 de `ui.md`, RF-1, RF-8 y ADR-030.

## Resumen

| NFR | Objetivo | Resultado | Veredicto |
|---|---|---|---|
| NFR-F1 | cada chunk de S-13 a S-19 ≤ 40 KB gzip | el mayor chunk propio de una pantalla pesa 7,79 KB (S-13); el mayor chunk compartido que usan, `schemas`, 19,61 KB | **Cumple** (ver la nota sobre la lectura acumulada) |
| NFR-F2 | LCP p75 de `/` ≤ 2,5 s con la espera de nombres | 2095 ms (sesión iniciada, 10 corridas); 2055 ms en `836c807`, antes de F501 | **Cumple**; la espera de nombres suma 40 ms |
| NFR-F6 | lista del catálogo con 1.000 ítems pintada en ≤ 500 ms (Android de gama media) | con CPU 4x: 1018 ms (navegación dentro de la app, p75) y 1815 ms (carga en frío, p75); solo el render tras la respuesta: 780 ms y 841 ms | **No cumple** |

Por la instrucción de la tarea, **no se aplicó ninguna salida**. La de NFR-F6 (RF-8: paginar en el
cliente) es una decisión de diseño y vuelve al arquitecto con estos números.

Revisión medida: `bb8905a` (`main`, con F501, F502 y el E2E de F601). Binario de esa revisión
(`make build`), SHA-256 `4a1b25e3…dd48d7` (lo registra `datos/lighthouse-anonimo/environment.json`).

## Condiciones comunes

| Dato | Valor |
|---|---|
| Máquina | Mac, Intel Core i7-1068NG7 a 2,3 GHz, 8 hilos, 16 GB, macOS 26.7.3 (x64) |
| Navegador | Chrome for Testing 156.0.8078.4 (el de Playwright 1.64.1), `--headless=new --no-sandbox` |
| Lighthouse | 13.5.0 (la versión exacta de `package.json`), `--preset=perf`, mobile, `throttlingMethod=simulate` (4x de CPU, RTT 150 ms, 1638,4 kbps) |
| Node | 26.8.1 en esta máquina (el proyecto fija 24.22.0; Lighthouse pide ≥ 22.19) |
| Servidor | el binario Go en `https://localhost:8443`, con PostgreSQL local en Docker |
| `benchmarkIndex` de Lighthouse | 2100 a 2800 (el runner de CI de T-F704 dio ~2400) |

## NFR-F1: tamaño gzip de los chunks (S-13 a S-19)

Método: `node scripts/record-build-assets.mjs` (el de T-F704 de 001: `vite build --manifest` y gzip
de cada archivo con `zlib.gzipSync`). Los datos completos, con SHA-256 de cada archivo, están en
`datos/build/` (`build-identity.json` y `manifest.json`). El mapa pantalla a chunk sale del
manifiesto con `scripts/chunks-por-pantalla.mjs`. KB = 1000 bytes, como imprime Vite.

| Pantalla | Chunk propio | Bytes | gzip (bytes) | gzip KB | ≤ 40 KB |
|---|---|---|---|---|---|
| S-13 Etapas | `StagesPage-B89MArBi.js` | 21.603 | 7.786 | 7,79 | sí |
| S-14 Categorías | `CategoriesPage-DIcHuKon.js` | 9.699 | 3.881 | 3,88 | sí |
| S-15 Catálogo | `CatalogPage-CVkBPAmo.js` | 3.874 | 1.803 | 1,80 | sí |
| S-16 Nuevo ítem | `CatalogItemNewPage-CXqG1akM.js` | 1.299 | 792 | 0,79 | sí |
| S-17 Editar ítem | `CatalogItemEditPage-CTwdYp2l.js` | 3.557 | 1.719 | 1,72 | sí |
| S-18 Nombres personalizados | `LabelsPage-v0HHN_Y3.js` | 7.110 | 3.187 | 3,19 | sí |
| S-19 Condiciones | `QuoteDefaultsPage-Bv5-2cCy.js` | 5.806 | 2.427 | 2,43 | sí |

Chunks compartidos que cargan esas pantallas (no están en el *bundle* de entrada ni en el cierre
del shell):

| Chunk | gzip (bytes) | gzip KB | Lo usan |
|---|---|---|---|
| `schemas-p8WsqRne.js` | 19.609 | 19,61 | S-13 a S-19 (y Empresa) |
| `field-D3UYWmUr.js` | 15.472 | 15,47 | S-13, S-14, S-16 a S-19 |
| `select-CLW_iaD1.js` | 8.084 | 8,08 | S-13 |
| `radio-group-B-gqx2xd.js` | 2.594 | 2,59 | S-13, S-16, S-17, S-18 |
| `rules-CA8372qo.js` | 2.529 | 2,53 | S-15, S-16, S-17 |
| `CatalogItemForm-ByBzAhel.js` | 1.913 | 1,91 | S-16, S-17 |
| `FormDialog-CTdCurUX.js` | 1.602 | 1,60 | S-13, S-14 |
| los demás (< 1 KB cada uno) | | | ver `datos/build/build-identity.json` |

Para ubicar el techo, los chunks más pesados de todo el *build*: `index` 79,42 KB (entrada),
`errorMessages` 38,56 KB y `lib` 35,72 KB (los dos, del cierre de entrada y anteriores a 002),
`schemas` 19,61 KB, `field` 15,47 KB. Ningún chunk de 002 pasa de 40 KB.

**Nota sobre la lectura del objetivo.** NFR-F1 dice "cada chunk", y esa es la lectura que cumple. Si
se lo leyera como lo que descarga una pantalla en total (su chunk más los compartidos que todavía no
están en caché), la suma sería: S-13 57,76 KB, S-14 42,95 KB, S-15 26,73 KB, S-16 44,81 KB,
S-17 46,14 KB, S-18 42,09 KB y S-19 39,32 KB. Esas sumas incluyen `schemas` y `field`, que se
descargan una sola vez para todas las pantallas de Ajustes. No es el objetivo que escribe `ui.md`;
se informa para que el arquitecto lo sepa.

## NFR-F2: LCP de `/` con la espera de nombres

### Qué mide la CI y qué falta

`collect-performance-evidence.mjs` abre `/` **sin sesión**, y la app redirige a
`/login?next=%2F` (`finalDisplayedUrl` del reporte). Esa medición no ejercita la espera de nombres de
§9.3, porque sin sesión no hay `GET /settings/labels`. Por eso se midió además `/` **con sesión
iniciada**, que es el recorrido que toca RF-1.

### A. `/` con sesión iniciada: `bb8905a` contra `836c807` (antes de F501)

Método (`scripts/lighthouse-raiz-autenticada.mjs`): un Chrome por revisión, lanzado con
`chrome-launcher` y las mismas banderas que el colector; cada uno crea una cuenta nueva por la
interfaz (registro con "Genérico") y queda con la cookie de sesión en ese navegador (no se escribe a
ningún archivo). Lighthouse 13.5.0 se conecta por puerto, con la misma configuración del colector
(`perf-config`, mobile, `simulate`). Una corrida de calentamiento descartada y 10 corridas
**intercaladas** entre las dos revisiones (alternando quién va primero). Cada revisión corre con su
propio binario: `bb8905a` en `:8443` y `836c807` (compilado en otro *worktree*) en `:8444`. Percentil
p75 por rango más cercano: la 8.ª de las 10 ordenadas.

| Revisión | LCP simulado por corrida (ms) | Mediana | **p75** |
|---|---|---|---|
| `bb8905a` (con F501) | 2086, 2149, 1928, 2079, 2095, 2079, 2082, 2078, 2092, 2097 | 2084 | **2095** |
| `836c807` (sin F501) | 2052, 2055, 2053, 2044, 2061, 2060, 2046, 2043, 2037, 2052 | 2052 | **2055** |

Calentamiento descartado: 2082 ms (`bb8905a`) y 2116 ms (`836c807`).

| Dato | `bb8905a` | `836c807` |
|---|---|---|
| LCP observado (sin simular), mediana y p75 | 270 y 281 ms | 255 y 259 ms |
| FCP simulado, rango | 1728 a 1815 ms | 1799 a 1810 ms |
| CLS | 0,029 (las 10) | 0,029 (9 de 10; una dio 0) |
| TBT, mediana | 81 ms | 96 ms |
| `benchmarkIndex`, rango | 2237 a 2325 | 2236 a 2302 |

Lectura: el LCP simulado está dominado por la red simulada (FCP ~1,8 s); la espera de nombres
(`GET /settings/labels` en paralelo con el chunk del shell) suma ~40 ms de p75 simulado y ~22 ms de
p75 observado. El 2052 ms de 001 se reproduce en `836c807` (2055 ms). **Cumple NFR-F2: 2095 ms
contra 2500 ms.** El CLS de 0,029 es el mismo con y sin F501 (viene del panel, anterior a 002) y
está por debajo de 0,1.

### B. `/` sin sesión, como el colector de CI (continuidad con 001)

Comando: `node scripts/collect-performance-evidence.mjs` sobre `bb8905a` (14 corridas, 5 por ruta,
con calentamiento descartado). Datos en `datos/lighthouse-anonimo/`.

| Ruta | Corridas simuladas (ms) | Mediana | p75 |
|---|---|---|---|
| `/` (termina en `/login?next=%2F`) | 2100, 2130, 2200, 2203, 2230 | 2200 | **2203** |
| `/login` | 1950, 1952, 1952, 2044, 2046 | 1952 | 2044 |

El 2203 ms de `/` coincide con el de T-F704 de 001 (`/`: p75 2203). Las dos corridas
`devtools` de diagnóstico dieron 3361 y 3296 ms; no cuentan, como en 001.

## NFR-F6: la lista del catálogo con 1.000 ítems

### Método (`scripts/render-catalogo.mjs`, sin instrumentación en el código de producción)

1. Cuenta nueva por la interfaz (Administrador) y **1.000 ítems sembrados por `POST
   /api/v1/catalog-items`** de ese Administrador (nombres de 36 caracteres, descripción en 2 de cada
   3, unidades `unit`, `square_meter`, `linear_meter` y `hour`, precio en ARS y USD en 4 de cada 5).
   Los 1.000 están activos: es el caso que más filas pinta (los archivados quedan plegados). La API
   los devuelve en un cuerpo de 323.549 bytes y responde en ~20 a 27 ms.
2. Throttling de CPU de Chrome por CDP (`Emulation.setCPUThrottlingRate`) a **1x, 4x y 6x**; 4x es
   el multiplicador de CPU de Lighthouse mobile y es el proxy de un Android de gama media. Sin
   throttling de red (es `localhost`): el tiempo de red va aparte en la corrida de Lighthouse.
   Viewport de 412 × 823.
3. La marca de "pintada" la pone un script que inyecta Playwright (`addInitScript`): un
   `MutationObserver` que espera las 1.000 filas (`main ul > li`) y, al verlas, dos
   `requestAnimationFrame` seguidos (el segundo corre después del primer cuadro pintado con la
   lista); toma `performance.now()`. Además se leen del Performance API la respuesta de
   `GET /catalog-items` y las *long tasks*.
4. Dos recorridos, cada uno con 1 calentamiento descartado y 10 corridas:
   - **En frío**: carga directa de `/settings/catalog` con la caché del navegador desactivada. Se
     mide desde el inicio de la navegación (`timeOrigin`).
   - **Dentro de la app**: con el panel ya cargado, un clic en el enlace "Catálogo" de Ajustes. Se
     mide desde el clic. Es el recorrido normal del usuario.
5. Se informa también el **render tras la respuesta**: desde que termina `GET /catalog-items` hasta
   que la lista está pintada. Aísla el costo de React y del navegador del costo de red y de los
   chunks.

### Resultados (10 corridas por celda; ms; p75 = 8.ª de las 10 ordenadas)

| CPU | Recorrido | Pintada: mediana | **Pintada: p75** | Render tras la respuesta: p75 | Tarea larga más larga: p75 |
|---|---|---|---|---|---|
| 1x | dentro de la app | 293 | 298 | 173 | 83 |
| 1x | en frío | 423 | 431 | 166 | 85 |
| **4x** | **dentro de la app** | **1003** | **1018** | **780** | 393 |
| **4x** | **en frío** | **1733** | **1815** | **841** | 432 |
| 6x | dentro de la app | 1630 | 1673 | 1321 | 687 |
| 6x | en frío | 2640 | 2767 | 1274 | 670 |

Todas las corridas con 4x superan los 500 ms: la mejor "dentro de la app" fue 970 ms y la mejor
"en frío" 1668 ms. Aun contando solo el render, sin red ni descarga de chunks, 4x da 739 a 863 ms (según el recorrido).
Los valores por corrida están en `datos/catalogo-1000/runs.json`.

Con la CPU sin throttling el render es de ~170 ms, así que con esta máquina el límite de 500 ms se
cruza en un throttling de ~3x. Lo que cuesta es montar 1.000 filas con `Link` y botones, no el
servidor ni la red.

### Lighthouse sobre `/settings/catalog` con los 1.000 ítems (referencia)

Mismo método que A (sesión iniciada, `simulate`, 1 calentamiento y 5 corridas; datos en
`datos/lighthouse-catalogo-1000/runs.json`). LCP simulado: 2113, 2119, 3764, 3764 y 3809 ms
(p75 3764 ms); TBT 228 a 313 ms. Bimodal: el LCP cae en el pintado de las filas en 3 de 5
corridas. Es una referencia: NFR-F2 solo exige el LCP de `/`.

### Veredicto

**NFR-F6 no se cumple en este proxy.** Con 4x de CPU la lista del catálogo con 1.000 ítems tarda
~1,0 s (clic) o ~1,8 s (carga directa) en pintarse, contra 500 ms. Según RF-8 y `ui.md` §21, la
salida es paginar en el cliente (la decide 005 junto con la búsqueda); no se aplicó.

## Limitaciones: qué es proxy y qué no se midió

- **No hay un dispositivo real.** Ni NFR-F6 ni el INP de 002 se midieron en un Android de gama
  media. El 4x de CPU de Chrome es un proxy. Esta máquina (i7 de 2020, Intel) es más rápida que un
  teléfono de gama media y el `benchmarkIndex` de Lighthouse da 2100 a 2800, por encima de lo que
  asume su calibración mobile; el 4x tiende a subestimar un Android real. Aun así no cumple.
- Chrome *headless* (`--headless=new`) rasteriza por software, sin GPU; el costo de pintado puede
  diferir de un Chrome de Android con GPU. El "render tras la respuesta" está dominado por
  JavaScript (las *long tasks* de 390 a 430 ms), que sí escala con la CPU.
- La marca de "pintada" (doble `requestAnimationFrame`) es una aproximación al primer cuadro con
  la lista; no es la métrica de Lighthouse ni Element Timing.
- Los chunks se midieron con `gzipSync` de Node, como T-F704; Vite imprime números algo distintos
  (otro nivel de compresión), por ejemplo `lib` 36,06 KB contra 35,72 KB aquí.
- NFR-F2 con sesión iniciada se midió con la API de Node de Lighthouse y una instancia de Chrome
  con la sesión; no corre en el job de CI (el colector no inicia sesión). El colector sigue
  midiendo `/` como redirección a `/login`; conviene que el arquitecto decida si el colector debe
  medir también `/` con sesión.
- Node 26.8.1 en lugar de 24.22.0, y una sola máquina; no se repitió en otro runner.

## Archivos

- `datos/build/`: `build-identity.json` (cada archivo con SHA-256, bytes y gzip) y `manifest.json`.
- `datos/lighthouse-anonimo/`: estadística, entorno, plan y resumen por corrida del colector de CI.
- `datos/lighthouse-raiz-autenticada/runs.json`: las 22 corridas de `/` con sesión (`label` `head` =
  `bb8905a`, `base` = `836c807`).
- `datos/lighthouse-catalogo-1000/runs.json`: Lighthouse sobre el catálogo con 1.000 ítems.
- `datos/catalogo-1000/runs.json`: las corridas de render de la lista.
- `scripts/`: los tres scripts usados. `chunks-por-pantalla.mjs DIR` lee los datos de
  `datos/build`; los otros dos se corren con `WEB_DIR=<ruta a web/>` y `NODE_EXTRA_CA_CERTS`
  apuntando a la CA de mkcert (`lighthouse-raiz-autenticada.mjs OUT RUNS etiqueta=URL ...`, con las
  variables `ROUTE` y `SEED`; `render-catalogo.mjs OUT URL ITEMS RUNS`). Dejan el servidor y las
  cuentas a cargo de quien las corre. No son parte del código de producción ni del CI.
- `datos/` pasó por `web/scripts/validate-performance-evidence.mjs` ("Safe to upload": sin
  credenciales ni *tokens*). No hay correos ni datos personales: las cuentas de prueba usan
  direcciones generadas con el dominio reservado `example.test` y no se guardan en los datos.
