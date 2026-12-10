# ADR-036: Adjuntos privados con referencia transaccional, retiro lógico y compensación conservadora de S3

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 004, 2026-12-09)
**Fecha**: 2026-12-09
**Origen**: spec 004 P-5, DD-10/DD-11; aplica ADR-011 Accepted sin editarlo.

## Contexto

001 ya tiene ObjectStorage Put/Get/Delete con minio-go, bucket privado, backend autenticado y reconciliación de COMMIT incierto para logo. 004 necesita muchos archivos por proyecto y retiro por autor/Administrador. PostgreSQL y S3 no comparten una transacción; un error de COMMIT no prueba rollback.

## Decisión

Se reutiliza exactamente ese puerto/adaptador y credenciales. Subida multipart por backend, un archivo JPEG/PNG/PDF de hasta 15MiB y 64KiB de envoltura; sin cuota de cantidad por proyecto, slots simultáneos ni nuevo plazo fijo de transferencia. Tipo por contenido, imágenes con dimensiones acotadas, nombres y claves generados en servidor. Bytes originales se conservan; no se afirma limpieza EXIF ni análisis antivirus. PDF se sirve como attachment con MIME fijo/nosniff; imágenes inline. Archivo operativo compartido no reemplaza comprobantes financieros protegidos.

Después de autorización preliminar sin retener conexión, se valida y hace Put. La transacción bloquea proyecto, comprueba estado de archivo/reenvío y confirma referencia y auditoría juntas. Rollback conocido permite Delete de compensación. COMMIT incierto obliga a releer bajo el mismo lock y solicitud; solo si prueba que el objeto no está referenciado se compensa. Resultado desconocido conserva el objeto y alerta, nunca lo borra a ciegas.

Retiro marca removed_at/autor y audita antes de Delete físico. Delete fallido no restaura acceso y deja un pendiente identificable para reintento por tenant. Referencias retiradas y autores se conservan; ningún endpoint entrega key, digest ni URL pública. Descargar valida pertenencia/actividad antes de If-None-Match; private,no-cache y ETag propio de UUID según ADR-011. Un Get iniciado antes del retiro puede terminar, pero todo pedido posterior se rechaza.

## Fundamento

- Aprovecha almacenamiento existente sin instalar librerías ni cambiar S3 compatible.
- Mantiene a PostgreSQL como autoridad de acceso; un blob huérfano privado es preferible a una referencia confirmada rota.
- request_id y huella de contenido hacen repetibles los envíos sin duplicar metadatos.
- Tope de bytes y dimensiones, lectura sin decodificar píxeles, cancelación y límites existentes del servidor protegen la entrada sin inventar cuotas para un hosting todavía no medido.

## Alternativas consideradas

- URLs prefirmadas: transferencias baratas pero modifican acceso/validación y requieren cuarentena/CORS; descartadas a esta escala.
- Borrar ante cualquier error de COMMIT: puede borrar un objeto confirmado; descartado.
- Guardar bytes en PostgreSQL: contradice almacenamiento decidido, aumenta backups.
- Nueva cola/servicio de archivos/antivirus: útil si cambian escala o requisitos, no justificado hoy; P-5 B permite elegirlo y rediseñar.
- PDF embebido en la SPA: mayor superficie para contenido activo; se recomienda descarga en 004.
- Borrado físico de metadatos: pierde autoría/huella de solicitud y dificulta reconciliar/reintentar limpieza.

## Consecuencias

El backend transfiere bytes y hay huérfanos posibles; no se promete atomicidad distribuida ni eliminación inmediata de backups. EXIF/contenido PDF son riesgos explícitos aceptados en P-5 A. El puerto no tiene List: detectar todos los huérfanos de Put fallidos requiere inventario operativo del proveedor, fuera de esta feature; los blobs retirados con fila sí se pueden reintentar por key conocida. Cuotas de cantidad/almacenamiento, slots y nuevos tiempos máximos quedan diferidos hasta necesidad comercial o saturación/límite concreto del hosting. Cambios de límites, tipos, exposición o análisis requieren revisar spec, contrato y controles en conjunto.
