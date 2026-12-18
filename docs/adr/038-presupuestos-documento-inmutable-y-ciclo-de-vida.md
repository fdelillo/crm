# ADR-038: Emisión inmutable de presupuestos y retiro comercial con historia

**Status**: Proposed
**Fecha**: 2026-12-17
**Origen**: spec 005, P-2/P-4, DD-6/11. Complementa ADR-034/035/036; no reemplaza decisiones aceptadas.

## Contexto

El cliente debe seguir viendo el PDF emitido aunque cambien logo, contacto o catálogo. El borrador permite alternativas, aprobación y anulación, y 004 ya exige cliente fijo desde primer envío e invalidación irreversible al cambiar moneda. Es necesario distinguir una propuesta descartada, una corrección con causa y un movimiento financiero anulado.

## Decisión propuesta

Se propone una emisión por Quote: contenido editable solo en draft, y QuoteDocument append-only con snapshot tipado y PDF privado S3 al enviar. Para cambiar un enviado se duplica a otra identidad/número/fechas. Se agrega cancelled terminal con causa obligatoria; discarded expresa alternativa no elegida. expired se deriva de sent y fecha local del documento, sin scheduler. Invalidación por moneda es una propiedad irreversible separada del estado; revoca acceso y nunca se limpia al volver a la moneda anterior.

Aprobación y su anulación conservan historia propia y operación de 007; no constituyen un segundo libro. Anular devuelve sent (expired si corresponde) y no reactiva alternativas. Política de retiro del plan y ajustes está pendiente de P-4 y del delta de 004 correspondiente.

## Fundamento

- Un documento estable hace inequívoco qué se propuso y qué monto se aprueba.
- Copia editable de catálogo/defaults desacopla la propuesta de cambios futuros.
- Vencimiento derivado evita estado atrasado o escrituras de lectura.
- Cancelación con causa satisface corrección exigida por 004 sin reasignar clientes ni borrar evidencia.

## Alternativas consideradas

- Revisar contenido enviado conservando versiones: útil, pero agrega otra identidad/versionado y reglas para elegir documento aprobable; opción P-2B.
- Cancelación como subtipo de discarded: conserva historia, mezcla error de carga y decisión comercial; opción P-2C.
- Regenerar PDF al leer: puede cambiar documento anterior; descartado.
- Scheduler que actualiza expired: innecesario sin avisos, más carreras y retrasos.
- Guardar deuda/monto financiero en quote: contradice autoridad007 y ADR-035.

## Consecuencias

Un documento adicional por emisión y posible blob huérfano privado por publicación fallida. Se preservan documentos retirados; revocar no elimina copias ya descargadas. El envío real usa compensación conservadora de ADR-036 y replay antes de render/precondiciones. Aprobación sigue bloqueada hasta 004 fase 8 y 007; este ADR no los aprueba. Pendiente de respuesta P-2/P-4 y aprobación del usuario.
