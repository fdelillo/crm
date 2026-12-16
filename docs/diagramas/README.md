# Atlas de diagramas del CRM

[Abrir índice](index.html) · [Cobertura](cobertura.html) · [Estilo](ESTILO.md) · [Revisión de contenido](REVISION.md) · [Validación](VALIDACION.md) · [Manifest](manifest.json)

33 temas, 38 páginas con diagramas, 70 figuras y 17 recorridos interactivos. Los 33 temas del catálogo inicial están cubiertos.

## Organización por área

- Arquitectura y seguridad: contexto, módulos, petición, aislamiento, permisos y datos.
- Flujos de identidad y servicios: registro, sesión, usuarios, recuperación, correo y logos.
- Desarrollo y operación: backend, contratos, CI, pruebas, runbook, observabilidad, trazabilidad y frontend base y núcleos de Terceros/Proyectos.
- Negocio: proyectos con núcleo operativo actual; ciclo comercial completo, presupuestos, finanzas, monedas, cheques, importación y reportes especificados.

## Abrir y navegar

Abrir `index.html` en un navegador o servir la carpeta como sitio estático. Cada HTML contiene CSS y SVG inline; no descarga fuentes tipográficas ni ejecuta servicios externos. GitHub muestra HTML como código. **Las referencias de código y diseño necesitan conexión**: son enlaces permanentes al repositorio público, con SHA y anclas de línea para los fragmentos.

- Controles: Anterior, Siguiente, Reproducir, Pausar y Reiniciar.
- Teclado dentro de un recorrido: flechas, Inicio, Fin, Espacio y R.
- Más de una secuencia por tema: el tema enlaza páginas de detalle.
- Anuncios de estado para lectores de pantalla en español rioplatense.
- Sin JavaScript, con movimiento reducido o al imprimir: figura completa.
- Captura estática: agregar `?motion=static` a una página con recorrido.

## Revisión y alcance

Una sola revisión de referencia: `9e6fc311b81221ea051710dc5af08ad244475170`, SHA de `origin/main` al revisar el PR. Se incorporan ADR-026 (CI, toolchain, hallazgos y checks requeridos) y DD-F31 (relectura de `/me` tras el reenvío). [Revisión por figura](REVISION.md).

- **Actual**: respaldado por código y migraciones de esa revisión.
- **Mixto**: combina piezas existentes y previstas, identificadas en figuras y notas.
- **Especificado**: diseño conceptual; no implica implementación ni aprobación de todos los detalles.

Las notas explican guardas, agrupaciones y omisiones. Las máquinas de estados de negocio son representativas; no sustituyen futuros planes ni una matriz exhaustiva de transiciones. El ruleset de main es configuración externa: se contrastó por la API de GitHub además de su documentación en ADR-026; no está versionado en el SHA.

El hosting de producción, su implementación operativa y las specs en borrador siguen pendientes del proyecto. No se ejecutan despliegues, migraciones ni operaciones de dinero.

## Mantenimiento

Excepciones vigentes. Terceros (spec 003): la fila `suppliers.manage_contact` de 07-permisos, el nodo Terceros de 03-modulos y las tres tablas de 09-esquema enlazan a una segunda revisión suplementaria, `bab1e2d51cda3d1a8534c2c04c456705c826a78e`, registrada como `supplement_commit_003` en el manifiesto; `validar.py` acepta todas las claves `supplement_commit*`. Configuración (spec 002): las figuras de configuración (spec 002: 09-esquema, el nodo Configuración de 03-modulos y la mención de settings en la nota de 04-fronteras) enlazan a una revisión suplementaria, `e5c8e355bb250a408d8d44c2987b6750c0e9b879`, registrada como `supplement_commit` en el manifiesto. Terceros (spec 003, frontend): 24-frontend y 25-navegacion enlazan a la revisión `fefd2451b8ceb8e745328211081650e1808d8bde`, registrada como `supplement_commit_003_frontend`; allí se documentan las pantallas y rutas implementadas. El atlas suma dos figuras estáticas (64 en total), sin modificar el número de páginas ni recorridos. El resto sigue en la revisión de referencia hasta la próxima revisión completa del atlas.

Cuando cambien arquitectura, contrato, permisos, migraciones o reglas financieras, actualizar figuras afectadas y todos sus enlaces a una nueva revisión única; registrar esa revisión en índice, manifest e informe de validación. Mantener el estilo de `ESTILO.md` y comprobar enlaces, accesibilidad, geometría y controles en escritorio y celular.

No servir estos HTML dentro de la SPA: sus estilos y scripts inline tienen una política de contenido distinta. Usar un sitio documental separado o archivos locales. [Pendientes de interacción](PENDIENTES.md).

## Actualización 004 · 2026-12-15

T-004-F605 incorpora el suplemento `c89a1db5fcabc385abbf8ca7469e40ac80c8b1a7` (`supplement_commit_004`): núcleo operativo en 03/07/08/09/16/23/24/25/28, seis tablas de migraciones 00012–00015 y seis figuras estáticas nuevas (70 figuras; 38 páginas; 17 recorridos). Las fuentes nuevas usan ese SHA; la revisión base y los suplementos anteriores conservan su alcance histórico.

004 tiene implementación F1–F5 y automatización parcial F6. F601 (recorrido completo por ambos roles), F603 manual, la interacción en dispositivo real de F604 y el checkpoint F6 siguen pendientes. F604 conserva evidencia emulada y DD-F24. F7–F9, SC-001 financiero y SC-002 siguen abiertos. Los controles locales de archivos/logs no acreditan producción: el registro de `docs/operacion-despliegue.md` conserva pendientes proxy/hosting/alertas. No se amplía la aprobación de 005–010. Ver [revisión de contenido](REVISION.md) y [validación ejecutada](VALIDACION.md).

## Actualización de frontend y CI · 2026-12-15

Siete páginas todavía presentaban como previstos el frontend, sus jobs de CI y sus E2E. Ahora describen el código de main en `6b2db438e0c0c5625a1a09ec5b68d7d94c376e9b` (`supplement_commit_frontend_ci`): 02, 07, 10, 14, 18, 19 y 20. Las páginas 02, 10, 18, 19 y 20 pasan de Mixto a Actual. La 19 y la 23 nombran los seis checks que exige main, con Playwright (chromium) agregado ese día. Los conteos no cambian: 38 páginas, 70 figuras y 17 recorridos. Las demás fuentes de esas páginas conservan su revisión original.
