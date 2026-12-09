# T-003-F604: performance de la agenda

Medición final de NFR-F1 a NFR-F4 para S-20 a S-23. Los scripts no agregan instrumentación a la
aplicación. La identidad registrada acredita el commit y el binario de esta rama medidos; los
assets servidos coinciden con los embebidos en ese build.
La cuenta y los 220 terceros son sintéticos; el correo se genera en memoria con el dominio
reservado `example.test` y las credenciales y la sesión no se escriben a disco.

## Resultado

| NFR | Umbral | Medido | Veredicto |
|---|---:|---:|---|
| NFR-F1 — chunk propio de S-20 Agenda | ≤ 40 KB gzip | 3.633 B | **Cumple** |
| NFR-F1 — chunk propio de S-21 Alta rápida | ≤ 40 KB gzip | 2.502 B | **Cumple** |
| NFR-F1 — chunk propio de S-22 Ficha | ≤ 40 KB gzip | 5.414 B | **Cumple** |
| NFR-F1 — chunk propio de S-23 Editar tercero | ≤ 40 KB gzip | 2.518 B | **Cumple** |
| NFR-F2 — «Nuevo cliente» a foco en «Nombre» (p75) | ≤ 1.000 ms | 146 ms | **Cumple** |
| NFR-F2 — «Guardar» a pintura del `<h1>` (p75) | ≤ 1.000 ms | 451 ms | **Cumple** |
| NFR-F3 — última tecla a resultados pintados (p75) e INP al tipear | pintura ≤ 1.000 ms; INP ≤ 200 ms | pintura 568 ms; INP 32 ms | **Cumple** |
| NFR-F4 — respuesta de página a pintura de 20 filas (p75) | ≤ 100 ms | 233 ms | **No cumple; riesgo aceptado por DD-F23** |
| NFR-F4 — INP de «Ver más resultados» tras 10 páginas (p75) | ≤ 200 ms | 56 ms | **Cumple** |

Los valores de tiempo son p75: la octava observación de diez, ordenadas de menor a mayor
(rango más cercano). El detalle de muestras está en `datos/agenda/statistics.json`; la identidad
del build y los cuatro chunks están en `datos/build/`.

## Metodología

- **NFR-F1:** `vite build` con el manifiesto y gzip de los chunks propios de cada pantalla; el
  presupuesto se aplica a cada chunk propio, no a la suma de dependencias compartidas.
- **NFR-F2:** Chromium, viewport 412×915, CPU 4x y perfil Fast 4G de Puppeteer (165 ms, 8,1 Mbps
  de bajada y 1,35 Mbps de subida). Se descartó un calentamiento y se tomaron diez muestras de
  cada tramo, desde el toque hasta el foco inicial y desde Guardar hasta la pintura de la ficha.
- **NFR-F3:** mismas condiciones de navegador y red que NFR-F2, con 200 terceros coincidentes
  sembrados por API. Se incluye el debounce de 300 ms; el fin se marca cuando la fila objetivo y
  sus dos frames de pintura están presentes. El script escribe secuencias reales de teclado y
  prefiere Event Timing (`duration` máximo por interacción de teclado en el campo Buscar). Si
  Chromium no emite una entrada aplicable, registra como sustituto explícito el tiempo desde la
  última tecla hasta el siguiente frame pintado; ese proxy no se etiqueta como Event Timing.
- **NFR-F4:** CPU 4x y red local sin limitación para aislar la pintura tras la respuesta. Se midió
  una página de 20 filas con diez muestras. Después de cargar diez páginas (200 filas), se midió
  «Ver más resultados»; se usa Event Timing para INP cuando está disponible. Cada flujo descarta
  un calentamiento y toma diez muestras.
- Máquina: Mac x64, Intel Core i7-1068NG7 a 2,3 GHz, 8 hilos y 16 GB; Node 26.8.1; Chrome for
  Testing 156.0.8078.4. El detalle está en `datos/agenda/environment.json`.

## NFR-F4: interpretación del resultado

La serie final de pintura de la primera página tarda 233 ms p75 frente al objetivo de 100 ms.
Entre corridas con `memo`, el p75 varió de 219 a 233 ms; la línea base sin `memo` varió de 231 a
245 ms. DD-F23 acepta este riesgo; el requisito de interacción de «Ver más resultados» sí cumple:
56 ms p75 frente a 200 ms.
La medición del click-to-paint se conserva en `statistics.json` como diagnóstico adicional, no
como sustituto del INP observado por Event Timing.

## Archivos y validación

- `datos/build/`: manifiesto, identidad del build y mediciones de chunks por pantalla.
- `datos/agenda/`: entorno, commit de la corrida, hashes SHA-256 de los assets JS/CSS respondidos
  por el servidor (`served-assets.json`), datos sembrados, corridas, estadísticas y metadata del
  perfil.
- `trazas/nfr-f4-render.cpuprofile`: perfil CPU crudo de diagnóstico. Los `.trace.json` de Chrome
  (aprox. 1 MB cada uno) se eliminaron; no se conserva ninguna otra traza cruda.
- Reproducción desde la raíz del repositorio. Después de `make build`, iniciá o reiniciá en otra
  terminal el servidor de `https://localhost:8443` con `./bin/crm serve`, para que ejecute el binario
  recién construido desde este checkout. `build-identity.json`
  registra el commit observado por `git rev-parse HEAD`, el SHA-256 del binario y cada asset
  embebido. `environment.json` y `served-assets.json` registran el commit de la medición; el
  segundo además registra SHA-256 y tamaño de cada asset JS/CSS servido. Para comparar con
  `datos/build/build-identity.json`, quitá la barra inicial de cada ruta de `served-assets.json`
  (`/assets/...` corresponde a `assets/...`); las rutas normalizadas que aparecen en ambos deben
  coincidir también en SHA-256 y tamaño. Esto permite identificar el binario servido aun si el
  árbol de trabajo tiene cambios sin commit. `git rev-parse` solo lee el commit; los scripts no
  cambian referencias de Git.

  Ejecutá los comandos en este orden:

  ```sh
  make build
  mkdir -p specs/003-terceros/evidencia/t-003-f604/datos/build
  (cd web && node scripts/record-build-assets.mjs ../specs/003-terceros/evidencia/t-003-f604/datos/build)
  node specs/003-terceros/evidencia/t-003-f604/scripts/medir-chunks.mjs specs/003-terceros/evidencia/t-003-f604/datos/build
  node specs/003-terceros/evidencia/t-003-f604/scripts/medir-agenda.mjs specs/003-terceros/evidencia/t-003-f604/datos/agenda https://localhost:8443 --from=NFR-F3
  node web/scripts/validate-performance-evidence.mjs specs/003-terceros/evidencia/t-003-f604/datos
  ```

`--from=NFR-F3` reutiliza las estadísticas F2 ya existentes y mide F3 y F4 sin repetir F2. La
corrida renueva los artefactos de `datos/agenda/`; no copies los valores viejos de esta sección al
reporte nuevo sin revisar sus estadísticas y sus hashes.

El validador se aplica a `datos/`, donde están los artefactos JSON admitidos. El perfil `.cpuprofile`
no forma parte de ese árbol porque el validador no admite esa extensión; se conserva aparte como
artefacto de diagnóstico, siguiendo el criterio de T-002-F604 de resumir los perfiles y no incluir
trazas crudas en los datos validados. La metadata resumida está en
`datos/agenda/trazas/nfr-f4-render-profile-metadata.json`.
