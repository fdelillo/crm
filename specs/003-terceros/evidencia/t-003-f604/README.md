# T-003-F604: performance de la agenda

Medición de NFR-F1 a NFR-F4 para S-20 a S-23. Los scripts no agregan instrumentación a la
aplicación. Las mediciones de navegador se hicieron con el binario de esta rama y `memo`.
La cuenta y los 220 terceros son sintéticos; el correo se genera en memoria con el dominio
reservado `example.test` y las credenciales y la sesión no se escriben a disco.

## Resultado

| NFR | Umbral | Medido | Veredicto |
|---|---:|---:|---|
| NFR-F1 — chunk propio de S-20 Agenda | ≤ 40 KB gzip | 3.617 B | **Cumple** |
| NFR-F1 — chunk propio de S-21 Alta rápida | ≤ 40 KB gzip | 2.502 B | **Cumple** |
| NFR-F1 — chunk propio de S-22 Ficha | ≤ 40 KB gzip | 5.413 B | **Cumple** |
| NFR-F1 — chunk propio de S-23 Editar tercero | ≤ 40 KB gzip | 2.518 B | **Cumple** |
| NFR-F2 — «Nuevo cliente» a foco en «Nombre» (p75) | ≤ 1.000 ms | 146 ms | **Cumple** |
| NFR-F2 — «Guardar» a pintura del `<h1>` (p75) | ≤ 1.000 ms | 451 ms | **Cumple** |
| NFR-F3 — última tecla a resultados pintados (p75) e INP al tipear | pintura ≤ 1.000 ms; INP ≤ 200 ms | pintura: 592 ms; INP no reportado | **Pintura cumple; INP al tipear no reportado** |
| NFR-F4 — respuesta de página a pintura de 20 filas (p75) | ≤ 100 ms | 219 ms | **No cumple; riesgo aceptado por DD-F23** |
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
  sus dos frames de pintura están presentes.
- **NFR-F4:** CPU 4x y red local sin limitación para aislar la pintura tras la respuesta. Se midió
  una página de 20 filas con diez muestras. Después de cargar diez páginas (200 filas), se midió
  «Ver más resultados»; se usa Event Timing para INP cuando está disponible. Cada flujo descarta
  un calentamiento y toma diez muestras.
- Máquina: Mac x64, Intel Core i7-1068NG7 a 2,3 GHz, 8 hilos y 16 GB; Node 26.8.1; Chrome for
  Testing 156.0.8078.4. El detalle está en `datos/agenda/environment.json`.

## NFR-F4: interpretación del resultado

La pintura de la primera página tarda 219 ms p75 frente al objetivo de 100 ms. DD-F23 acepta este
riesgo; el requisito de interacción de «Ver más resultados» sí cumple: 56 ms p75 frente a 200 ms.
La medición del click-to-paint se conserva en `statistics.json` como diagnóstico adicional, no
como sustituto del INP observado por Event Timing.

## Archivos y validación

- `datos/build/`: manifiesto, identidad del build y mediciones de chunks por pantalla.
- `datos/agenda/`: entorno, datos sembrados, corridas, estadísticas y metadata del perfil.
- `trazas/nfr-f4-render.cpuprofile`: perfil CPU crudo de diagnóstico. Los `.trace.json` de Chrome
  (aprox. 1 MB cada uno) se eliminaron; no se conserva ninguna otra traza cruda.
- Reproducción, desde la raíz del repositorio:

  ```sh
  mkdir -p specs/003-terceros/evidencia/t-003-f604/datos/build
  (cd web && node scripts/record-build-assets.mjs ../specs/003-terceros/evidencia/t-003-f604/datos/build)
  node specs/003-terceros/evidencia/t-003-f604/scripts/medir-chunks.mjs specs/003-terceros/evidencia/t-003-f604/datos/build
  node specs/003-terceros/evidencia/t-003-f604/scripts/medir-agenda.mjs specs/003-terceros/evidencia/t-003-f604/datos/agenda https://localhost:8443
  node web/scripts/validate-performance-evidence.mjs specs/003-terceros/evidencia/t-003-f604/datos
  ```

El validador se aplica a `datos/`, donde están los artefactos JSON admitidos. El perfil `.cpuprofile`
no forma parte de ese árbol porque el validador no admite esa extensión; se conserva aparte como
artefacto de diagnóstico, siguiendo el criterio de T-002-F604 de resumir los perfiles y no incluir
trazas crudas en los datos validados. La metadata resumida está en
`datos/agenda/trazas/nfr-f4-render-profile-metadata.json`.
