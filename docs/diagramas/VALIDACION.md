# Validación del atlas

Fecha local: 2026-10-14. Revisión de referencia única: `9e6fc311b81221ea051710dc5af08ad244475170` (origin/main al iniciar esta corrección).

## Contenido y enlaces

- 33 temas, 38 páginas con diagramas, 59 figuras, 17 recorridos y 40 HTML en total.
- Cada figura actual y las partes actuales de las vistas mixtas se contrastaron contra esa revisión; [registro por figura](REVISION.md).
- 120 URLs únicas de GitHub fijadas al mismo SHA: 106 rutas distintas comprobadas con `git cat-file -e <SHA>:<ruta>`; 22 anclas de línea verificadas contra la longitud del blob del mismo SHA. Ninguna ruta ausente ni rango inválido.
- Enlaces internos y anclas comprobados. La carpeta anterior de referencias locales se eliminó y no queda ningún enlace hacia ella.
- Los 15 permisos se contrastaron con authz.go de la revisión. Las siete tablas y su DDL mantienen los mismos blobs de migraciones; se agregan las referencias de privilegios 00001 y readiness 00009.
- IDs SVG sin duplicados y máscaras de etiquetas sin solapar nodos. La figura de CI se revisó visualmente y no tiene texto fuera de nodos o viewBox.

## Self-check del plugin y adaptación explícita

Se ejecutó self_check sobre las 38 páginas. El validador original rechaza todos los hipervínculos externos y exige el controlador en inglés exacto: reporta los enlaces GitHub en 38 páginas y la localización de mensajes en las 17 interactivas. Son dos requisitos explícitos del usuario que reemplazan esas restricciones del plugin; no se informa un pase del validador original sin cambios.

El [validador reproducible](validar.py) vuelve a ejecutar todas las comprobaciones del plugin con dos adaptaciones acotadas: permite solo los hipervínculos GitHub ya verificados y compara el controlador completo contra la plantilla con los literales de estado traducidos. No permite recursos remotos ni cambios adicionales en el JavaScript. Resultado: **38/38**, sin incidencias estructurales, de seguridad, geometría o movimiento detectadas por self_check.

Desde la raíz del repositorio:

```sh
python3 docs/diagramas/validar.py --repo . --self-check /ruta/diagram-design/scripts/self_check.py
git diff --check
```

Sin --self-check, validar.py sigue comprobando enlaces internos, SHA, rutas Git, rangos de línea, recursos inline y conteos; no ejecuta las pruebas geométricas del plugin.

## Navegador

- Las 38 páginas se revisaron de nuevo en escritorio: sin texto fuera del viewBox o de los nodos, ni desbordamiento horizontal de página.
- Las 38 páginas se recorrieron a 390 × 844 px: sin desbordamiento de página; cada figura tiene su propio scroll horizontal.
- En las 17 secuencias: Siguiente, Inicio, Fin, flecha derecha, Reproducir y Pausar comprobados en escritorio. Fin deja visibles todos los elementos y los anuncios de paso/pausa están en español. A 390 px se repitieron Siguiente y Fin en las 17.
- Cobertura móvil: 33 filas y sin desbordamiento. Navegación entre índice, temas y detalles comprobada.
- Sin JavaScript, impresión y movimiento reducido tienen comprobación estructural del plugin; no se emularon esas preferencias en el navegador. Los literales de sus anuncios también están traducidos.

## Alcance y checks remotos

No se editaron plan, tasks, ui, ADRs ni contrato. Los enlaces del README general, visión, modelo de dominio e índice ADR se conservan. No se ejecutaron despliegues, migraciones ni operaciones financieras.

make check y make vuln son checks requeridos del PR; su resultado para el SHA final se consulta en GitHub y se informa al cerrar esta revisión. No se sustituye su resultado con la validación documental. El ruleset de main se contrastó por la API de GitHub.

La reproducción automática continua sigue pendiente por indicación del usuario. Las vistas Especificado conservan su estado; las máquinas de estados de negocio siguen siendo representativas.

## Actualización 2026-11-20 (spec 002)

Se agregan dos figuras de esquema (configuración de la empresa), se actualiza el nodo Configuración de 03-modulos y se agrega la nota sobre `settings` en 04-fronteras: 61 figuras en 38 páginas. Esos contenidos se contrastaron contra main en `e5c8e355bb250a408d8d44c2987b6750c0e9b879` (revisión suplementaria; ver [REVISION.md](REVISION.md)). `validar.py` ahora acepta enlaces a esa segunda revisión. Los conteos esperados (38 páginas, 61 figuras, 17 recorridos) son constantes del propio validador, independientes del manifiesto; el validador exige además que los conteos del manifiesto coincidan con ellas. Ninguno de los dos se actualiza solo: si cambian los conteos del atlas, el validador falla hasta que se actualicen a mano las constantes de `validar.py` y los valores del manifiesto para que coincidan. Resultado con `--self-check`: 38/38 páginas sin incidencias; 122 URLs únicas, 108 rutas verificadas con `git cat-file -e` y 22 anclas de línea.

## Actualización 2026-12-08 (spec 003)

Se agrega una figura de esquema (terceros: `parties`, `party_roles` y `party_phones`, migración 00011), el nodo Terceros de 03-modulos pasa a actual y 07-permisos suma `suppliers.manage_contact` (16 permisos, 7 del Operador): 62 figuras en 38 páginas. Esos contenidos se contrastaron contra main en `bab1e2d51cda3d1a8534c2c04c456705c826a78e` (segunda revisión suplementaria, `supplement_commit_003` en el manifiesto). `validar.py` acepta ahora todas las claves `supplement_commit*` del manifiesto y sus constantes esperadas pasan a 38 páginas, 62 figuras y 17 recorridos.

Para T-003-F605, 24-frontend y 25-navegacion suman dos figuras estáticas que documentan la UI implementada de Terceros (64 figuras en total). Las rutas y componentes remiten al suplemento `fefd2451b8ceb8e745328211081650e1808d8bde` (`supplement_commit_003_frontend`). El validador estructural y `--self-check` pasan con 38 páginas, 64 figuras y 17 recorridos; las 38 páginas pasan las comprobaciones del plugin de geometría y accesibilidad.
Resultado con `--self-check`: 38/38 páginas sin incidencias; 125 URLs únicas, 111 rutas verificadas con `git cat-file -e` y 22 anclas de línea.

## Actualización 2026-12-15 (spec 004, T-004-F605)

Suplemento fijo `c89a1db5fcabc385abbf8ca7469e40ac80c8b1a7`
(`supplement_commit_004`). Se agregan seis figuras estáticas: una en 24-frontend, una en
25-navegacion, una en 28-proyectos y tres en 09-esquema para las seis tablas de 004.
Se actualizan estado y notas de 03/07/08/16/23, catálogo/cobertura, manifiesto y las
constantes esperadas del validador. Total: **33 temas, 38 páginas con diagramas,
70 figuras, 17 recorridos y 40 HTML**.

Comprobaciones ejecutadas desde la raíz, con el `self_check.py` de la instalación local
de Diagram Design 2.6 (la variable evita registrar una ruta personal):

```sh
python3 docs/diagramas/validar.py --repo .
python3 docs/diagramas/validar.py --repo . --self-check "$SELF_CHECK"
git diff --check
```

Resultados: los dos modos del validador terminan con salida 0 e `issues: []`;
344 enlaces internos, 192 URLs GitHub únicas, 178 combinaciones SHA/ruta verificadas
con `git cat-file -e`, 22 anclas de línea válidas. El self-check original conserva
0/38 pases por los enlaces GitHub y, en las 17 páginas interactivas, los literales en
español ya documentados. Con las dos adaptaciones acotadas existentes:
**38/38 páginas sin incidencias**. `git diff --check` sin salida (salida 0).

No se ejecutó revisión de navegador en este cierre: la revisión visual de octubre es
histórica y no valida las figuras nuevas. El pase del self-check es estructural,
geométrico y de accesibilidad según su alcance; no se atribuye inspección visual,
interacción manual, mobile ni producción. No se ejecutaron builds, instalaciones,
pruebas de aplicación ni despliegues como parte de la actualización del atlas.

F1–F5 y la automatización parcial de F6 tienen implementación. F601 (recorrido completo
por ambos roles), F602 (historial de moneda sin ensayo dedicado y DD-F22 en ficha/notas/archivos, PR aparte), F603, la interacción real
de F604 y el checkpoint F6 siguen pendientes. F604 conserva evidencia emulada y DD-F24,
sin alterar umbrales. F7–F9, SC-001 financiero y SC-002 no se cierran. El runbook de
archivos/logs distingue resultados locales de hosting/proxy y alertas pendientes;
`REVISION.md` registra las fuentes y sus límites.
