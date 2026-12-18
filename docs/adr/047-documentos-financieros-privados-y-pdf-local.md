# ADR-047: Evidencia privada posterior y PDF financiero autenticado local

**Status**: Proposed (producto 007 P-7/P-9 A registrado; correcciones de revisión de diseño 1 aplicadas; diseño, delta a 006 y dependencia/fuente pendientes de aprobación)
**Fecha**: 2026-12-18
**Origen**: spec 007 Historias 1.7/2.1/5.2, FR-013; complementa ADR-011/036/037.

## Contexto

La empresa adjunta foto/PDF de compra y comparte recibos/resúmenes por WhatsApp.
Comprobante financiero no puede usar adjunto operativo de 004 visible al Operador.
PostgreSQL/S3 no comparten transacción. 006 ya diseña un slot de comprobantes por
operación (tabla, publicación tras Put, retiro antes de Delete, reconciliación bajo
CashBook, limpieza del Dispatcher), hoy limitado a operaciones de dueño cash. La primera
versión de este ADR duplicaba ese subsistema para el dueño ledger. 005 propone gopdf
para otro documento, pero ese ADR-040 sigue Proposed y no es dependencia ya instalada
o aprobada de 007.

P-7 A y P-9 A quedaron elegidas tal cual por el usuario el 2026-12-18. Esta
respuesta fija el alcance de evidencia/PDF/compartir y sus límites; el diseño
completo y la dependencia/fuente propuestas siguen pendientes de revisión/aprobación.

## Decisión

**Evidencia.** 007 no tiene tabla, rutas, barrido ni métricas de comprobantes. Usa el
slot por operación de 006 (`/operations/{operationId}/attachments…`) mediante un delta
propuesto a 006: el slot acepta operaciones de dueño cash o ledger y el permiso lo decide
el dueño (cash: money_accounts.manage; ledger: party_finances.manage); project y quote no
lo usan. Se conservan las reglas de P-7 A: una evidencia activa por operación,
JPEG/PNG/PDF hasta 15 MiB, Admin sube/lee/retira, dinero confirma antes, archivo es
acción posterior con request separado, anular dinero no borra evidencia, sin URL
pública/presign. La fase 5 de 007 depende de que 006 apruebe e implemente el delta; si
lo rechaza, este punto vuelve a diseño.

**PDF.** Recibo simple y estado de cuenta se generan desde snapshot completo autorizado;
materializar bajo mutex de rol, terminar tx y renderizar después. Descarga PDF
autenticada, no-store, attachment/nosniff; no publicación, envío backend ni enlace
público nuevo. Operador solo cliente y DTO estricto sin caja/costo/margen/otros roles.
Se muestran fecha de generación/estado de anulación; no es comprobante fiscal ni
documento emitido congelado de 005. Límites P-9: más de 10.000 filas se rechaza antes de
renderizar; más de 100 páginas o 15 MiB se rechaza después; nunca se trunca.

Se propone StatementRenderer con adaptador gopdf y fuente estática Noto Sans
embebida, versiones/hash/procedencia/avisos fijados al implementar y antes del gate
de fase 5. La biblioteca puede usar float para geometría; dinero llega como texto
calculado exactamente con enteros, jamás float. Sin descarga de fuentes/recursos
en runtime. No se importa quote ni se aprueba ADR-040 por consecuencia.

## Fundamento

- Un solo subsistema de comprobantes financieros, con un runbook y un barrido.
- Las garantías de P-7 A ya están en el diseño de 006; solo cambia quién autoriza.
- El [README primario gopdf](https://github.com/signintech/gopdf) documenta fuentes
  Unicode e imágenes JPEG/PNG; su [licencia](https://raw.githubusercontent.com/signintech/gopdf/master/LICENSE)
  declara MIT. Su [go.mod](https://raw.githubusercontent.com/signintech/gopdf/master/go.mod)
  incluye gofpdi, cuya versión/licencia debe revisarse al fijar la dependencia. La
  [licencia de Noto Sans](https://raw.githubusercontent.com/google/fonts/main/ofl/notosans/OFL.txt)
  declara SIL OFL 1.1. Fuentes consultadas 2026-12-18; no prueban un binario concreto,
  layout automático ni performance. Tests visuales/textuales, límites y medición de
  fase 5 deben acreditar el adaptador. No se inventa licencia del proyecto CRM.

## Alternativas consideradas

- Slot propio de 007 (versión anterior): misma semántica que 006 con tabla, rutas,
  barrido y métricas duplicados; descartado por simplicidad.
- Paquete común nuevo de comprobantes: abstracción prematura y cambio de propiedad de
  un diseño 006 ya revisado.
- Dinero+archivo en un multipart único: UX posible, más complejidad de publicación/
  recuperación; P-7 C cambia alcance y contrato, no recomendada.
- Reusar adjunto operativo project: filtra evidencia privada al Operador, descartada.
- PDF/link público congelado como 005: necesita capacidad/retención/revocación propias
  para estados financieros; alcance mayor sin requisito de acceso público.
- PDF en navegador: puede ser viable, pero el servidor no verifica contenido/permiso
  de documento ni garantiza la misma foto; se recomienda renderer local testeable.
- Chromium/headless/servicio remoto: proceso/red/datos externos adicionales para una
  tabla simple; no justificados por requisito/volumen.
- Implementar formato PDF a mano: trabajo de tipografía/paginación ajeno al dominio.
- Reutilizar directamente renderer quote: 005 no existe y congela documentos distintos;
  solo futura extracción tras repetición real y decisión aprobada.

## Consecuencias

Se acepta que evidencia pueda quedar pendiente después de dinero confirmado, que la
fase 5 dependa de un delta de 006 y que PDF refleje una consulta, no una emisión fiscal
inmutable. Se gana un único subsistema de comprobantes, privacidad, aislamiento de
fallos y sharing desde dispositivo sin comunicación a terceros. Una dependencia/font
adicionales requieren pin/avisos/verificación al implementar; ninguna instalación/
objeto/documento PDF se produce en este diseño.
