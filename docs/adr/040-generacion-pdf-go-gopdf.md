# ADR-040: Generación local de PDF con adaptador Go y gopdf

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 005, 2026-12-28)
**Fecha**: 2026-12-17
**Origen**: spec 005 FR-005/SC-002, research R-6; dependencia nueva pendiente de aprobación.

Aprobado el 2026-12-28 junto con el conjunto 005 (P-3 B decidida). Antes de incorporar la dependencia se verifican versión, pin, licencia y fuente tipográfica, y se mide SC-002; si no cumple, vuelve a diseño.

## Contexto

PDF comercial con español, medidas, logo, tablas y páginas debe salir del backend Go sin servicio externo. La constitución fija S3 para archivos y requiere justificar bibliotecas. El objetivo<3s no tiene todavía medición. ADR-047 (Accepted, 007) propone el mismo adaptador gopdf para el estado de cuenta y el recibo de cobro, sin aprobar este ADR ni instalar la dependencia.

## Decisión propuesta

Se propone github.com/signintech/gopdf detrás de DocumentRenderer, con snapshot comercial tipado, sin recursos remotos ni interpretación HTML. El [proyecto primario](https://github.com/signintech/gopdf) documenta fuentes Unicode e imágenes; su [LICENSE](https://raw.githubusercontent.com/signintech/gopdf/master/LICENSE) es MIT. Se debe fijar versión y revisar dependencia gofpdi/licencias al incorporar, sin instalar nada durante diseño.

Fuente propuesta Noto Sans estática, archivo compatible fijado y embebido; su [OFL oficial](https://raw.githubusercontent.com/google/fonts/main/ofl/notosans/OFL.txt) declara SIL OFL 1.1. Incluir avisos y verificar archivo concreto antes de implementarlo. No se afirma licencia de cualquier TTF del equipo ni se descarga fuente en runtime.

## Fundamento

- Mantiene un solo binario y documento simple sin proceso/servicio PDF adicional.
- Puerto pequeño aísla layout y permite cambiar biblioteca sin cambiar documento histórico.
- PDF emitido se conserva como bytes; actualizaciones futuras no regeneran evidencia.
- Una sola biblioteca para los PDF de 005 y 007 evita dos dependencias con el mismo fin.

## Alternativas consideradas

- go-pdf/fpdf: GitHub archivado y [migrado a Codeberg](https://github.com/go-pdf/fpdf/commit/9dec53e); evaluar sucesor es otra selección, no se afirma que el proyecto completo esté abandonado.
- Chromium/wkhtmltopdf: plantillas HTML útiles, despliegue y superficie mayores que lo pedido.
- Servicio PDF remoto: introduce red y salida de datos comerciales sin requisito.
- Escribir PDF manualmente: costo/riesgo tipográfico innecesarios.

## Consecuencias

El adaptador debe resolver/poblar páginas, verificar acentos y medir latencia/memoria con fixtures. No se promete que biblioteca haga layout perfecto ni que SC-002 esté alcanzado. Se requieren pruebas textuales/visuales, licencia/pin de fuente y dependencias, y publicación completa medida <3 s con 50 ítems dentro de 65.536 bytes; incumplimiento vuelve al diseño. Se revisan y conservan 15 MiB/100 páginas confirmados por P-3 B: textos, 60 condiciones, logo y layout también dominan la salida; límites independientes del número de ítems, sin truncar ni prometer cabida de todos los máximos textuales. El módulo que implemente primero (005 o 007) incorpora la dependencia con ADR-026 y el otro reutiliza el mismo pin y fuente; cada uno conserva su propio puerto de renderer, sin importarse. Estado Proposed hasta aprobación explícita del conjunto y de biblioteca/fuente.
