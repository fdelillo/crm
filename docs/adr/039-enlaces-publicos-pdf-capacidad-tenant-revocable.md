# ADR-039: Lectura pública de PDF por capacidad firmada y revocable por empresa

**Status**: Proposed
**Fecha**: 2026-12-17
**Origen**: spec 005, FR-014 propuesto, DD-7. Aplica aislamiento ADR-005 y almacenamiento ADR-011/036 sin editarlos.

Las respuestas del 2026-12-17 no aceptan este ADR: sigue Proposed. P-1 B exigía primero diseñar/aprobar 006/007 (aprobados el 2026-12-19); la revisión del 2026-12-27 no cambia esta decisión y queda pendiente revisar/aprobar el conjunto 005 y ADR-038–041.

## Contexto

Un cliente sin sesión necesita descargar exclusivamente su presupuesto. El Administrador puede revocar el acceso y el servidor debe recuperar el mismo enlace tras respuesta perdida, sin un directorio global privilegiado ni publicar S3. El UUID y el correlativo por sí solos no son secretos.

## Decisión propuesta

Se propone una capacidad HMAC-SHA256 de 256 bits con key dedicada de 32 bytes, namespace quote-pdf y codificación canónica de versión/tenant/linkID. Ruta pública contiene tenantId, linkId y signature, donde signature es versión pública, punto y firma base64url. No se guarda token/firma en tablas; key_version permite reconstituirlo para reenvíos. Se verifica formato y firma en tiempo constante antes de entrar con InTenantTx al único tenant firmado. No se usa AUTH_HMAC_KEY, rol global de negocio ni una cookie para autorizar esta descarga.

QuoteLink y estado/invalidation de Quote son la autoridad de revocación; solo GET de bytes del documento asociado, sin lista/DTO/aprobación. Admin revoca con causa, incluso archivado. Descarga no-store, attachment, nosniff, noindex/nofollow/noarchive y no-referrer; respuestas 404 indistinguibles y rate limits de IP/enlace con mecanismo existente. El path completo es secreto: redacción comprobada en proxy/APM/logs y sin analítica externa.

## Fundamento

- Firma vinculada al tenant elimina búsqueda privilegiada antes de identificar empresa.
- Reconstituir enlace evita persistir bearer en claro o repetir emisión para recuperar respuesta.
- Fila revocable controla solicitudes nuevas aun con PDF conservado.
- Algoritmo estándar y propósito cerrado, sin aceptar algoritmo del solicitante.

## Alternativas consideradas

- Random32bytes solo hash: token opaco simple, pero el secreto no es recuperable tras respuesta perdida sin un protocolo adicional de reemisión/cliente; alternativa válida si cambia ese requisito.
- Random cifrado en DB: recuperable, agrega cifrado/gestión de claves sin ventaja necesaria aquí.
- URL prefirmada S3: acceso ya entregado no obedece revocación por fila; descartado.
- UUID/número solos: adivinables o enumerables; descartado.
- Sesión del cliente: fuera de alcance, aceptación/usuarios externos no pedidos.

## Consecuencias

Key dedicada estable entre instancias y respaldada; arranque falla cerrado si falta. Rotación normal conserva claves de versiones activas; incidente puede invalidar masivamente y requiere operación explícita. No garantiza recuperar PDF descargados ni detener un stream autorizado antes de revocar. Rate limits son por proceso, no una cuota global distribuida. Esta propuesta no requiere escribir configuración en esta entrega documental. 007 (ADR-047) eligió no ofrecer enlaces públicos para sus PDF financieros; esta capacidad queda limitada al documento comercial de 005.
