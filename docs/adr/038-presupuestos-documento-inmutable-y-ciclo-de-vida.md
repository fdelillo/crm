# ADR-038: Emisión inmutable de presupuestos y retiro comercial con historia

**Status**: Proposed
**Fecha**: 2026-12-17
**Origen**: spec 005, P-2/P-4, DD-6/11. Complementa ADR-034/035/036; no reemplaza decisiones aceptadas.

P-2 A y P-4 A están decididas el 2026-12-17; este ADR sigue Proposed. P-1 B exige diseñar/aprobar 006/007 y volver luego a revisar/aprobar todo 005 y sus ADR.

## Contexto

El cliente debe seguir viendo el PDF emitido aunque cambien logo, contacto o catálogo. El borrador permite alternativas, aprobación y anulación, y 004 ya exige cliente fijo desde primer envío e invalidación irreversible al cambiar moneda. Es necesario distinguir una propuesta descartada, una corrección con causa y un movimiento financiero anulado.

## Decisión propuesta

Se propone una emisión por Quote: contenido editable solo en draft, y QuoteDocument append-only con snapshot tipado y PDF privado S3 al enviar. Para cambiar un enviado se duplica a otra identidad/número/fechas. Se agrega cancelled terminal con causa obligatoria; discarded expresa alternativa no elegida. expired se deriva de sent y fecha local del documento, sin scheduler. Invalidación por moneda es una propiedad irreversible separada del estado; revoca acceso y nunca se limpia al volver a la moneda anterior.

La aclaración del usuario exige copia editable completa: duplicar sent/expired/discarded/cancelled/invalidado por moneda (también draft) copia ítems, descuento, IVA, condiciones y textos a otro draft con número/created_at propios y moneda vigente. Envío/vencimiento propios al emitirlo; sin documento/enlace/aprobación heredados. Otra moneda mantiene centavos sin convertir y advierte revisión como 004. El original queda intacto. Corregir enviado = duplicar → editar → enviar; el endpoint duplicate basta y no retira automáticamente el original. No se agrega una acción combinada con efectos comerciales no solicitados.

Aprobación y su anulación conservan historia propia y operación de 007; no constituyen un segundo libro. Anular devuelve sent (expired si corresponde) y no reactiva alternativas. P-4 A decide retirar plan conservando historia, bloquear ajustes vigentes y no bloquear por costos; sigue pendiente aprobar e implementar el delta técnico de 004. Puertos del libro son requisitos consumidores para 006/007 sujetos a ajuste cuando estos se aprueben.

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
- Guardar deuda/monto financiero en quote: contradice autoridad de 007 y ADR-035.

## Consecuencias

Un documento adicional por emisión y posible blob huérfano privado por publicación fallida. Se preservan documentos retirados; revocar no elimina copias ya descargadas. El envío real usa compensación conservadora de ADR-036 y replay antes de render/precondiciones. Aprobación sigue bloqueada hasta 004 fase 8 y 007; este ADR no los aprueba. Las respuestas no implican aprobación global de 005 ni de este ADR.
