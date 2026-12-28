# ADR-038: Emisión inmutable de presupuestos y retiro comercial con historia

**Status**: Proposed
**Fecha**: 2026-12-17 (alineado el 2026-12-27 con 006/007 aprobados)
**Origen**: spec 005, P-2/P-4, DD-6/11/13. Complementa ADR-034/035/036 y consume ADR-042/045; no reemplaza decisiones aceptadas.

P-2 A y P-4 A están decididas el 2026-12-17; este ADR sigue Proposed. P-1 B exigía diseñar/aprobar 006/007 (hecho el 2026-12-19) y volver luego a revisar/aprobar todo 005 y sus ADR; la revisión del 2026-12-27 ajustó este ADR a esos diseños y queda pendiente su aprobación.

## Contexto

El cliente debe seguir viendo el PDF emitido aunque cambien logo, contacto o catálogo. El borrador permite alternativas, aprobación y anulación, y 004 ya exige cliente fijo desde primer envío e invalidación irreversible al cambiar moneda. Es necesario distinguir una propuesta descartada, una corrección con causa y un movimiento financiero anulado. 006 (ADR-042) fija una identidad común de operación con anulación íntegra por un tombstone único y un catálogo cerrado de dueños, en el que quote es dueño de quote_approval con su propia ruta de anulación; 007 (ADR-045) es la única autoridad de la deuda y de la fuente base del proyecto.

## Decisión propuesta

Se propone una emisión por Quote: contenido editable solo en draft, y QuoteDocument append-only con snapshot tipado y PDF privado S3 al enviar. Para cambiar un enviado se duplica a otra identidad/número/fechas. Se agrega cancelled terminal con causa obligatoria; discarded expresa alternativa no elegida. expired se deriva de sent y fecha local del documento, sin scheduler. Invalidación por moneda es una propiedad irreversible separada del estado; revoca acceso y nunca se limpia al volver a la moneda anterior.

La aclaración del usuario exige copia editable completa: duplicar sent/expired/discarded/cancelled/invalidado por moneda (también draft) copia ítems, descuento, IVA, condiciones y textos a otro draft con número/created_at propios y moneda vigente. Envío/vencimiento propios al emitirlo; sin documento/enlace/aprobación heredados. Otra moneda mantiene centavos sin convertir y advierte revisión como 004. El original queda intacto. Corregir enviado = duplicar → editar → enviar; el endpoint duplicate basta y no retira automáticamente el original. No se agrega una acción combinada con efectos comerciales no solicitados.

Aprobación y su anulación conservan historia comercial propia (QuoteApproval y eventos) ligada a **una única Operation de 006 con dueño quote y tipo quote_approval**, que 007 crea con el mandato de quote junto con la fuente approved_quote y la entrada del cliente, en la misma db.Tx que las cuotas de 004. No constituyen un segundo libro: quote no guarda saldo ni monto vigente. La vigencia de la aprobación deriva del tombstone de esa operación; la anulación se pide solo por la ruta propia de 005, verifica ApprovalGuard (cobros y ajustes vigentes por existencia) bajo Project lock y 007 la ejecuta por el protocolo de anulación de 006. Anular devuelve sent (expired si corresponde) y no reactiva alternativas. P-4 A decide retirar plan conservando historia, bloquear ajustes vigentes y no bloquear por costos; sigue pendiente aprobar e implementar el delta técnico de 004 F 8. Un cobro mal imputado se corrige anulándolo y recargándolo, no reimputándolo. Toda reconciliación de COMMIT incierto de 005 espera el Project existente, nunca una fila creada por el comando (INV-20 de 007).

## Fundamento

- Un documento estable hace inequívoco qué se propuso y qué monto se aprueba.
- Copia editable de catálogo/defaults desacopla la propuesta de cambios futuros.
- Vencimiento derivado evita estado atrasado o escrituras de lectura.
- Cancelación con causa satisface corrección exigida por 004 sin reasignar clientes ni borrar evidencia.
- Una sola operación con tombstone único hace imposible anular la deuda y conservar la aprobación, o al revés.

## Alternativas consideradas

- Revisar contenido enviado conservando versiones: útil, pero agrega otra identidad/versionado y reglas para elegir documento aprobable; opción P-2B.
- Cancelación como subtipo de discarded: conserva historia, mezcla error de carga y decisión comercial; opción P-2C.
- Regenerar PDF al leer: puede cambiar documento anterior; descartado.
- Scheduler que actualiza expired: innecesario sin avisos, más carreras y retrasos.
- Guardar deuda/monto financiero en quote: contradice autoridad de 007 y ADR-035.
- Que quote escriba directamente la cabecera y el tombstone de 006: dos módulos escribiendo hechos financieros y guardas duplicadas; 007 DD-7 reserva esa escritura al libro con mandato del coordinador.
- Anular la aprobación también por la ruta común de 006: dos puertas con permisos y guardas distintas; descartado por 006/007 (M-3).

## Consecuencias

Un documento adicional por emisión y posible blob huérfano privado por publicación fallida. Se preservan documentos retirados; revocar no elimina copias ya descargadas. El envío real usa compensación conservadora de ADR-036 y replay antes de render/precondiciones. Anular una aprobación toma CashBook un instante aunque no mueva caja (protocolo único de ADR-042). El contador de presupuestos debe existir antes del alta para que su reconciliación espere el Project. Aprobación sigue bloqueada hasta implementar 006/007 y 004 fases 7/8; este ADR no los aprueba. Las respuestas no implican aprobación global de 005 ni de este ADR.
