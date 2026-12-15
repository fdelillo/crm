# Pendientes del atlas

## Revisión de interacción

El usuario sugirió evaluar un loop continuo sin necesidad de pulsar Reproducir y pidió completar primero el contenido. Queda pendiente. Al retomarlo, mantener pausa, vista estática completa, movimiento reducido, impresión y funcionamiento sin JavaScript.

## Mantenimiento por funcionalidad

El catálogo inicial de 33 temas está cubierto. Las siguientes actualizaciones acompañarán el código real, la aprobación de specs/ADR y las decisiones pendientes de hosting y operación. Las vistas Especificado deberán revisarse cuando se implemente cada módulo.

Los pendientes del PR sobre ADR-026, DD-F31, exactitud de flujos, referencias permanentes, organización por áreas y anuncios accesibles fueron resueltos. La evidencia de las validaciones y de los checks remotos se informa en VALIDACION.md y en el PR.

**Páginas desactualizadas (2026-12-15)**: `10-entorno-local`, `19-ci` y `20-pruebas` todavía presentan el frontend, sus jobs de CI y sus E2E de navegador como previstos, aunque ya existen. También conservan textos viejos `02-arquitectura` (SPA embebida «prevista»), `07-permisos` (controles del frontend «previstos»), `14-recuperacion` (gestión del token por la SPA) y `18-contratos` (solo el contrato de 001). La lista sale de una búsqueda por palabras clave, no de releer las 38 páginas. El cierre documental de 004 (T-004-F605) no las actualizó; falta contrastarlas con `web/`, `specs/*/contracts/`, `Makefile` y `.github/workflows/ci.yml`.
