# Tasks: Proyectos

**Fecha**: 2026-12-09 · **Estado**: Diseño backend aprobado por el usuario; implementación de backend fases 1 (B101–B106, #121) y 2 (B201–B204, #123) en main y fase 3 (B301–B302) en el PR #125; fase 4 (B401–B404, adjuntos privados) implementada sobre la 3; fase 5 (B501–B502, archivo/restauración) implementada sobre la 4; fase 6 (B601–B606, cierre del núcleo operativo) implementada sobre la 5. El código del barrido de limpieza de adjuntos (B609–B610, ADR-037) está entregado por #134 y sus 24 casos se cotejaron fila por fila el 2026-12-15; fases 7–9 pendientes.
[Spec](spec.md) · [Plan](plan.md) · [Modelo](data-model.md) · [Contrato canónico](contracts/openapi.yaml)

## Backend

### Puerta de entrada y estado

P-1…P-6 A y precisiones de cliente/moneda/versiones, spec, plan, contrato y ADR-034…036 están aprobados el 2026-12-09. Al 2026-12-10 están implementadas las fases 1 (B101–B106) y 2 (B201–B204) de backend en main, la 3 (B301–B302) en el PR #125, la 4 (B401–B404) sobre la 3, la 5 (B501–B502) sobre la 4 y la 6 (B601–B606) sobre la 5; el resto de las tareas no. Bajo P-1 A, fases 1–6 entregan núcleo operativo autónomo y rechazo explícito de capacidades monetarias; fases 7–9 **permanecen pendientes** hasta diseño, aprobación e implementación de dependencias. No cerrar SC financiero con un adaptador vacío.

Cada invocación de backend-developer implementa **una fase**, modo completo según .claude/dev-mode, una rama creada desde main y un PR. El usuario hace merge. Toda fase pasa por code-reviewer independiente y su checkpoint antes de avanzar; hallazgo de diseño vuelve al arquitecto y no se resuelve cambiando diseño en código. La fase 1 de backend (B101–B106) está en main con la migración 00012; la fase 2 (B201–B204) agrega la migración 00013 y la fase 3 (B301–B302) la 00014; la fase 4 (B401–B404) la 00015; la fase 5 (B501–B502) no agrega migración (usa `archived_at` y su grant de la 00012) y la fase 6 (B601–B606) tampoco; las fases 7–9 siguen sin implementar.

### Convenciones

- IDs exclusivos T-004-Bnnn; [T] indica test escrito **antes** del código. Trazabilidad en comentario del test/código, no nombre de símbolo/archivo. Nombres funcionales (CreateProject, stages_integration_test.go), nunca phase/case/task.
- Red: escribir casos listados y comprobar que fallan por comportamiento ausente, no por setup roto. Green: implementar mínimo que los satisface. Refactor: mejorar nombres/duplicación/acoplamiento conservando verde. No escribir una batería que copie cada línea de implementación.
- Mayoría unitarias sobre reglas puras; sustituir Clock y puertos **solo al probar al consumidor**. No sustituir PostgreSQL al probar SQL/RLS/locks; no sustituir S3 al probar su protocolo/adaptador; no sustituir el permiso que se está probando. Escenarios HTTP críticos contra composición real y contract.Wrap existente.
- Errores comunes de toda ruta nueva se prueban una vez en matriz parametrizada: sesión ausente 401, permiso insuficiente 403 antes de recurso, id ruta inválido/ajeno 404, query inválida 400, JSON tipo/campo desconocido 400, media 415, body 413, enum/rango 422, método 405, CSRF 403, no-store. Se agregan errores específicos por fase. Los requests inválidos se validan como respuestas Problem, no contra esquema de request 2xx (ADR-014).
- Cada fase actualiza documento afectado en el mismo cambio, sin marcar aprobadas P-n por cuenta propia. No editar ADR Accepted; si aparece contradicción, detener y reportar.

### Comandos de validación reales

| Comando | Alcance / requisito |
|---|---|
| make check | Checkpoint obligatorio de cada fase: lint + unit -race + integración -race, PostgreSQL 18 real/Docker |
| make lint | gofmt/vet/golangci-lint/sqlc diff/sync agents; no valida solo un YAML nuevo no agregado al loader |
| go test -race ./internal/project/... | Unitarias del módulo una vez creado; no sustituye checkpoint global |
| go test -race -tags=integration ./internal/project/... ./internal/app/... ./db/... | Integración focalizada durante ciclo; Docker y servicios de pruebas reales |
| REDOCLY_TELEMETRY=off web/node_modules/.bin/redocly lint specs/004-proyectos/contracts/openapi.yaml --config web/redocly.yaml --extends recommended --format=stylish | Lint específico del contrato con CLI ya instalada; no instala ni regenera cliente |

Si sandbox limita caches, el operador puede fijar GOCACHE en carpeta temporal permitida como en el reporte de diseño. No atribuir éxito a un comando que no pudo ejecutarse. make web-check instala/build frontend y no pertenece a esta planificación backend. Un cambio futuro en contrato compartido requeriría coordinación frontend antes de darlo por verde; aquí no se amplía ErrorCode/Permission.

### Casos comunes de rango y aislamiento

Estas tablas son parte de los [T] de la fase que exponga el campo/ruta, no tareas de test adicionales sin implementación.

| Entrada / contexto | Resultado esperado |
|---|---|
| TenantA pide/edita recurso TenantB, incluidos ids hijos cruzados |404, ningún dato ni escritura ajena; SQL directo rechazado por RLS/FK |
| Fecha entrega hoy local, ayer local, null, paso de UTC a día local |Atrasado solo ayer si open y no archivado |
| 0, MAX_SAFE, MAX_SAFE+1, fracción, moneda no admitida |Semántica específica 0 según campo; máximo aceptado; fuera 422; fracción 400; enum 422 |
| Texto vacío/espacios, largo exacto/largo+1, null en requerido |required 422; frontera aceptada/exceso too_long 422; null 400 |
| Revisión vieja y dos comandos simultáneos con misma revisión |Uno confirma y uno 409, sin duplicar historia/auditoría |
| Request confirmado reenviado igual, distinto cuerpo/actor |Mismo recurso/status sin nuevo efecto; distinto 409 sin filtrar recurso ajeno |

### Fase 1 — Alta normal y ficha por HTTP (primer slice vertical)

**Objetivo**: cliente existente → proyecto numerado en etapa inicial → lista/ficha; contrato de 28 operaciones cargado y capacidades financieras deshabilitadas con rechazo real. **Alcance de lista completo desde esta fase**: limit, offset, q (nombre/dirección/número), customer_id, stage_id, status, archived y overdue; todos combinables y con sus errores. Incluye normalización/búsqueda y lecturas por lote. Las acciones de edición, avance, notas, adjuntos y archivo se construyen en sus fases siguientes; su presencia futura en el contrato no las declara listas ahora. Incluye solo esquema/infraestructura necesarios para este slice, no una fase de todas las capas sin comportamiento.
**Prueba independiente**: con dos tenants de 001–003 y ambos roles, alta y consulta sin 005–010; ningún saldo inventado.

- [x] **T-004-B101 [T]** — Red: persistencia, referencia, número y primer alta desde API (US-1.1/1.4/1.5/1.6/1.8, FR-001/007/008/012/013/014, SC-003, ADR-034, INV-1/2/3).

| Caso | Salida/falla que debe existir en Red |
|---|---|
| Cliente customer activo, nombre/currency válidos |201, número P-0001, origin normal, primera etapa open, revision 1, evento inicial y audit |
| Segunda alta distinta de mismo tenant; otra empresa |P-0002; otra puede P-0001, UUID distinto |
| 20 altas concurrentes mismo tenant |Números únicos, ninguno duplicado ni perdido por doble confirmación |
| Mismo request_id reenviado/se envía concurrentemente |Un proyecto/número/evento;201 mismo id |
| Mismo request con actor/cuerpo diferente |409, sin segundo proyecto |
| Tenant/cliente/role FK cruzados, SQL directo y HTTP |RLS/FK deniega/404; no creación ni auditoría |
| Cliente archivado/rol retirado frente a asignación concurrente |Una serialización válida o 409; nunca proyecto nuevo sobre referencia retirada |
| Falla de INSERT/audit/contador antes de COMMIT |Rollback total, contador/proyecto consistentes |
| Lista con q normalizado, literal%/_, número P-0001/1 y combinaciones de customer_id/stage_id/status/archived/overdue |Intersección exacta, orden number/id, limit+1/has_more; q no busca datos de terceros; UUID válido ajeno lista vacía, inválido 400 |
| Lista con clientes/etapas distintos y fechas local/UTC |Referencias por lote sin N+1 ni roles ocultos; atraso correcto, no persistido |
| Catálogo de tablas/grants |RLS FORCE, tenant_id, FK compuestas, sin DELETE projects, columnas identidad inmutables |

**Green**: creación real con contador/referencias y resultado exacto; no fuentes financieras ni saldo en projects. **Refactor**: separar reglas/DTO, guardar orden de locks y no exportar store.
- [x] **T-004-B102** — Implementar mínimo del slice y próxima migración libre de counter/projects/stage_changes, grants/policies/sqlc, lecturas InTx mínimas de settings/party (sin cambiar todavía retiro de rol/etapa), normalización Fold/EscapeLike, columnas/índices de búsqueda y referencias por lote; wiring/rutas de alta/lista/ficha con todos los parámetros declarados. Cambios no hechos antes de B101 (mismas referencias).
- [x] **T-004-B103 [T]** — Red: contract.Documents suma 004, todos refs resuelven, ninguna ruta duplicada; registro de rutas y matriz común HTTP (FR-012/SC-003/DD-13/ADR-014). La lista del slice debe respetar todos los filtros y parámetros que su contrato declara desde el primer PR cerrado; no se pospone ningún filtro/búsqueda a fase 2. x-delivery-phase del contrato distingue la entrega funcional de cada operación de su registro para desarrollo. **Green**: request/response 2xx/errores validados. **Refactor**: datos sintéticos y helpers existentes, no otro loader.
- [x] **T-004-B104** — Registrar 004 en loader, barras de rutas/aislamiento y depguard project→settings/party/platform/authz; handlers operativos aún pendientes con enumeración temporal explícita en test como 003, sin devolver éxito ficticio. Completar lista/ficha prometidas por el slice (FR-007/014).
- [x] **T-004-B105 [T]** — Red: cada ruta financiera instalada con proveedor unavailable: admin autorizado 409 sin llamadas mutantes; Operador en costos/crear ajustes/ongoing 403 antes de buscar; lectura de ajustes con balances.view recibe 409 si no hay proveedor (P-6 A); Project.capabilities financieras false sin Money 0; proveedor instalado que falla no se transforma en unavailable ni cero (US-2.1, FR-004/005/010/012, INV-8/12). **Green**:28 rutas declaradas y tabla de pendientes operativos exacta. **Refactor**: un guard explícito reutilizable, sin nil ni NoLedgers mal usado.
- [x] **T-004-B106** — Implementar interfaces/adaptadores unavailable y guards/DTO separados; registrar las rutas financieras con 409 real, no placeholders 200 (mismas referencias).

**Checkpoint**: make check y Redocly pasan; test HTTP demuestra 201→GET mismo proyecto y ambos tenants, permisos y guard unavailable. code-reviewer sin hallazgos bloqueantes. No activar ninguna operación monetaria.

### Fase 2 — Edición, avance y guardas de referencias

**Objetivo**: agregar edición concurrente, cambios de etapa, consulta del historial y control de etapas/clientes usados. La lista completa y el filtro de ficha 003 ya se entregaron en fase 1; aquí solo se verifica su actualización tras estas mutaciones.
**Prueba independiente**: buscar con acento/número/dirección, mover/reabrir, corregir datos y verificar que 002/003 no pueden invalidar referencias.

- [x] **T-004-B201 [T]** — Red para US-1.2–1.8, FR-002/007/013/014, P-2/P-3, DD-3/4/5/7, ADR-034.

| Caso | Resultado esperado |
|---|---|
| Editar nombre/dirección/cliente o mover etapa/fecha |La lista ya existente refleja búsqueda y filtros nuevos; no quedan valores de búsqueda o estados anteriores |
| PATCH opcional ausente/null, obligatorio null, sin campo |Conservar/limpiar;400;400; nombres normalizados y búsqueda actualizada |
| PATCH mismo valor |Mismo updated_at/revision, cero audit |
| Cambiar moneda sin vínculos, con motivo válido; falta motivo, motivo excesivo o solo motivo sin cambio |200 con historia anterior/nueva/autor/UTC, o 422 required/too_long/invalid_value sin cambios; ambos roles consultan currency-history, ajeno 404 |
| Historial de moneda y cambios concurrentes, reenvío revisión vieja, error de audit/historia |Un evento por cambio efectivo;409 o rollback completo, sin historia fantasma ni texto de motivo en logs/audit |
| Revision vieja/cambio cliente concurrente |409 antes de sobrescribir; no tomar referencias fuera de orden |
| Mover etapa válida, misma, eliminada/ajena |200 y evento/revision; no-op sin evento;409/404 |
| GET historial de creación/cambios, etapas renombradas, autor desactivado y páginas |Eventos en orden estable con snapshots originales; autores históricos resolubles sin roles/datos extra; sin N+1 |
| Cerrar won/lost con monto/deuda conocidos |Advertencia si saldo positivo, cierre permitido y libro igual |
| Cerrar sin finanzas; reabrir cliente inactivo |Warning financial_unavailable; reapertura 409 |
| Entrega ayer/hoy/null en zona de empresa y cierre/archivo |Solo open no archivado con fecha<hoy se destaca |

**Green**: semántica exacta sin estado closed/overdue persistido. **Refactor**: reglas puras de filtro/normalización, traducción de errores única.
- [x] **T-004-B202** — Implementar edición/etapa/historial snapshots y su consulta, expected_revision y actualización de búsqueda/referencias al mutar; tabla append-only project_currency_changes y GET currency-history; guardas diferenciadas de cliente/moneda y coordinación InTx de 005 (si ausente, solo ausencia de vínculos demostrada por composición) (mismas referencias).
- [x] **T-004-B203 [T]** — Red de guardas 003/002 y concurrencia, FR-002/012, EXIST-3/4/5, INV-4/7.

| Caso | Resultado esperado |
|---|---|
| Eliminar/cambiar tipo de etapa actual, incluso proyecto archivado |409 invalid_state, pipeline/proyecto sin cambios |
| Renombrar/recolorear/reordenar etapa actual |Permitido; no nuevo historial, snapshots viejos iguales |
| Eliminar etapa solo histórica sin referencias actuales |Retiro lógico permitido si cumple reglas pipeline 002 |
| Quitar customer con proyecto no archivado, incluso cerrado |409 sin quitar rol; RoleBalances sigue llamado según orden documentado |
| Quitar customer con proyectos solo archivados y sin saldo |Permitido si no es último rol; FK/proyecto resuelven historia |
| Quitar customer con saldo en sustituto RoleBalances |Sigue bloqueo financiero; no reemplazar por guard de proyecto |
| Crear/mover/restaurar mientras se elimina etapa o quita rol |Orden serial válido; cero referencias nuevas inválidas/deadlocks |
| Barrido de locks SQL / imports |NO KEY UPDATE, sin store ajeno ni lock de tenants/users por project |

**Green**: guards dentro de tx ajena y mismo mutex existente; sin transacción anidada. **Refactor**: interfaces pequeñas proveedor/consumidor, no leer projects desde stores ajenos.
- [x] **T-004-B204** — Agregar StageUsage/RoleUsage y sus implementaciones; preservar archivo de Party/RoleBalances/matriz, tests de regresión 002/003, locks del plan y changelog de integración de docs (mismas referencias).

**Checkpoint**: make check, Redocly y concurrencia focalizada pasan; búsquedas con volumen básico y todos filtros; code-reviewer revisa guardas y orden de locks. StageUsage de 002 y RoleUsage de 003 están aprobadas como parte de P-2/P-3 (2026-12-09); B203/B204 implementan el cambio y su regresión.

### Fase 3 — Notas y autores históricos

**Objetivo**: bitácora append-only paginada con autores históricos, sin archivos todavía.
**Prueba independiente**: agregar nota, releer orden y reenviar; desactivar autor no pierde historia.

- [x] **T-004-B301 [T]** — Red: US-6.1, FR-006/012/013, P-5, INV-5/6/15/16.

| Caso | Resultado esperado |
|---|---|
| Nota texto normal/largo 2.000 |201, autor/UTC, revision incrementada y audit sin body |
| Vacía/solo blancos/largo 2.001/null |422 required/too_long;null 400 |
| HTML/script en texto |Conservado como texto, no hay interpretación/registro de contenido |
| Reenvío mismo request aun si proyecto se archivó luego |Misma nota/201 sin nuevo audit/revision |
| Mismo request otro cuerpo/actor o project |409 sin revelar otro recurso |
| Proyecto cerrado/archivado/ajeno |Permitido/409/404 |
| Dos notas concurrentes |Ambas válidas, revisión monotónica, orden created_at/id estable |
| Autor desactivado, páginas e historial inicial |Autor resoluble, sin phone/email/rol; todas páginas sin N+1 |
| SQL directo UPDATE/DELETE note/history |Denegado por privilegios |

**Green**: GET/POST notas y regresión de GET history ya disponible desde fase 2; no editar/borrar notas. **Refactor**: reducir helpers de paginación comunes sin plataforma genérica nueva prematura.
- [x] **T-004-B302** — Implementar tabla/query/servicio/rutas/DTO y auditoría; probar contra contrato y loader (mismas referencias).

**Checkpoint**: make check/Redocly y matriz común pasan; captura canario no encuentra texto en audit/log; code-reviewer.

### Fase 4 — Adjuntos privados y protocolo de fallas

**Objetivo**: subida, lista, bytes/ETag, retiro y reintento de limpieza, con S3 real y sin referencias rotas por compensación.
**Prueba independiente**: subir imagen/PDF sintéticos con MinIO de tests, descargar solo con tenant válido, retirar y comprobar inaccesibilidad aunque falle Delete.

- [x] **T-004-B401 [T]** — Red reglas/HTTP de US-6.2–6.6, FR-006/012/013, P-5, ADR-011/036, INV-13/14.

| Entrada/contexto | Resultado esperado |
|---|---|
| JPEG/PNG/PDF válido; bytes exactos 15 MiB |201; MIME por contenido y tamaño, no filename |
| 0 bytes,15MiB+1,body 15 MiB+64KiB+1 |422/413/413 sin publicar referencia |
| SVG/GIF/HEIC/otro; extensión falsa; imagen truncada |415 o 422 imagen inválida, sin Put válido |
| Lado 12.000/12001, producto 40 M/40M+1, dimensiones 0 |Frontera aceptada; exceso 422, sin decode de píxeles |
| Partes duplicadas/extra, falta file/request |400; media equivocada 415 |
| Actor autor/admin/otro Operador solicita retirar |204/204/403; permiso administrativo por matriz, no permiso de costos |
| Proyecto cerrado/archivado |Se admite/409 para alta; retiro autorizado permitido en ambos |
| GET de bytes sin sesión/ajeno/retirado con ETag |401/404/404 antes de 304 |
| include_removed por Administrador u Operador |Incluye retirados y cleanup_pending con settings.manage; Operador recibe 403 antes de listar |
| ETag coincide activo |304 sin Get S3, private,no-cache |
| Bytes imagen/PDF |MIME fijo,nosniff,inline/attachment,nombre generado; no key/digest/filename original |

**Green**: límites exactos y auth dentro de servicio, referencia privada. **Refactor**: reutilizar ObjectStorage y patrón del logo sin importar tenant ni duplicar adaptador S3.
- [x] **T-004-B402** — Implementar tabla/meta, upload reader acotado, preflight, Put/tx/DTO y registro rutas, sin conexión retenida durante S3 (mismas referencias).
- [x] **T-004-B403 [T]** — Red de fallas inyectadas y S3 real, DD-11/ADR-036.

| Falla/carrera | Resultado esperado |
|---|---|
| Put falla o request cancelado |Sin referencia; error recuperable y reader cerrado |
| Auditoría/INSERT falla luego de Put, rollback probado |Delete compensación; sin referencia/audit parcial |
| COMMIT devolvió error pero confirmó |Relectura bloqueante prueba referencia; sin Delete,201 resultado correcto |
| COMMIT rollback probado o imposible comprobar |Compensa solo probado; desconocido conserva blob+evento sin datos |
| Dos reenvíos mismo request con blobs distintos |Una referencia/resultado, sobrante se borra solo si no referenciado |
| Retiro con COMMIT incierto confirmado/desconocido |Delete solo cuando retiro confirmado; no borrar referencia activa |
| Delete físico falla después de retiro |204, removed_at vigente, cleanup pendiente observable; reenvío DELETE reintenta |
| Get NoSuchKey de fila activa / S3 caído |503+alerta de integridad /503, sin 404 falso de proyecto |
| GET ya iniciado vs retiro |Transferencia iniciada puede terminar; toda nueva consulta 404 |

**Green**: probar adapter MinIO real para Put/Get/Delete y fake solo para inyectar momentos imposibles con red normal; no fake para demostrar compatibilidad S3. **Refactor**: máquina de resultados explícita, no bools que confundan callback/COMMIT/resultado final.
- [x] **T-004-B404** — Implementar reconciliación y limpieza idempotente por referencia conocida; metadata de limpieza y visibilidad administrativa de retirados para operación de reintento (mismas referencias). No nuevo worker/queue genérico sin diseño.

**Checkpoint**: make check/Redocly, tests S3 y todos puntos de fallos pasan; docs operativas incluyen procedimiento comprobado de retirar/reintentar por tenant y D-3; code-reviewer revisa COMMIT incierto y acceso antes de ETag.

### Fase 5 — Archivo y correcciones previas al compromiso

**Objetivo**: archivo/restauración seguros, guardar identidad histórica y permitir corrección de cliente/moneda cuando corresponde.
**Prueba independiente**: archivar trabajo con historia, consultarlo incluyendo archivados y restaurar sin cambiar número/dinero.

- [x] **T-004-B501 [T]** — Red: US-7, FR-011/013, P-3, DD-5, INV-3/6/16.

| Caso | Resultado esperado |
|---|---|
| Archivar activo open/won con costos/saldo en proveedor |Conserva etapa y hechos, cambia archivo/revisión/audit solo |
| Repetir archivo/restauración ya alcanzada |No-op sin nuevo audit ni rechazo por revisión vieja |
| Editar/nota/upload/plan/ajuste nuevo en archivado |409 sin cambio; consulta y retiro de adjunto siguen posibles |
| Restaurar con cliente activo/inactivo/ajeno |200/409/404 según referencia; no cambiar cliente automáticamente |
| Quitar rol customer después de archivar todos |Guarda de uso libera; saldo todavía bloquea 007 |
| Cambiar cliente/moneda sin enviados ni vínculos |200, referencias válidas; moneda exige motivo e historial, cliente no mueve deuda |
| Cliente con cualquier envío previo (enviado/vencido/descartado/cancelado) |409 permanente; cancelar/anular con motivo en dueño, archivar y crear otro proyecto; no libera cliente |
| Moneda con enviado/vencido pero sin vínculos monetarios |Una tx cambia moneda, recodifica borradores, invalida aprobación/revoca enlaces e inserta historia/revisión/audit; warning sent_quotes_invalidated |
| Moneda vuelve a la anterior luego de invalidar enviado |Presupuesto anterior sigue no aprobable y enlace revocado; nuevo requiere fechas propias en 005 |
| Cambio efectivo de moneda sin motivo, motivo vacío/excesivo; razón sin cambio efectivo |422 required/too_long/invalid_value; nada cambia |
| PATCH mismo valor sin motivo; reenvío con revisión vieja |No-op sin historia/audit;409 sin versión adicional |
| GET currency-history, archivado, páginas, autor desactivado, tenant ajeno |200 con anterior/nueva/motivo/autor/UTC en orden estable; historial conservado;404 ajeno |
| Falla invalidación/revocación/historia/audit o aprobación concurrente |Rollback de moneda/quotes/enlaces/historia; una serialización válida, nunca aprobado con identidad inválida |
| Fuente/cobro/ajuste/costo original, aun anulado, o versión de plan aun retirada |409 sin transferir deuda ni convertir importes históricos |
| Solo borradores 005 instalados |Cliente corregible; moneda InTx sin convertir precios, warning draft_quotes_currency_changed; falla revierte todo |
| Adaptador instalado falla al consultar vínculos |Error recuperable; nunca asumir sin vínculos |
| Apertura anulada y restaurar |409; no revive deuda ni cambia origin |

**Green**: todas las mutaciones respetan archivo; errores sin efectos. **Refactor**: un guard de archivo usado por casos afectados, excepciones explícitas para consulta/retiro/anulación.
- [x] **T-004-B502** — Implementar archivo/restauración y completar guardas históricas de envío y vínculos/moneda de fase 2 para archivo; repetir coordinación InTx de invalidación/revocación con 005 con adaptadores unavailable/empty solo donde composición demuestra módulo nunca instalado; pruebas de regresión de notas/archivos (mismas referencias).

**Estado de la fase 5 (implementada)**: archivo y restauración (`PUT`/`DELETE /projects/{projectId}/archive`), guard único `requireNotArchived` en corrección, cambio de etapa, notas y subida de adjuntos (consulta, historias y retiro de adjuntos siguen permitidos) y pruebas de que archivar/restaurar no altera las guardas de cliente/moneda de la fase 2. Lo que depende de módulos aún inexistentes **no** está cubierto y no lo cierra un sustituto: la fila "Apertura anulada y restaurar" (409) necesita que 007 diga si la fuente inicial fue anulada y el puerto `ProjectFinance` del plan §7 no tiene ese método; queda para la fase 7 (consulta al proveedor dentro de `Restore`, con la decisión del arquitecto sobre la firma). Un proveedor de vínculos instalado que falla se propaga como error (no se asume "sin vínculos"); su traducción a 503 `service_unavailable` queda para cuando exista un adaptador real, que debe devolver un error de frontera reconocible.

**Checkpoint**: make check/Redocly, checks de idempotencia y guardas con proveedores sustituidos; code-reviewer. Cuando 007 active vínculos reales, repetir estos escenarios en fase 7; los de envío/vencimiento/descarte/cancelación, revocación, reemisión con fechas propias y aprobación se verifican con 005 real en su propia fase. Un sustituto no cierra esa integración futura.

### Fase 6 — Aislamiento, logs, performance y cierre del núcleo

**Objetivo**: núcleo operable comprobado y 28 rutas registradas, financieras explícitamente deshabilitadas. No dar por completos SC-001 financiero ni SC-002.
**Prueba independiente**: escenario HTTP crear→buscar→mover→nota→archivo→archivar en dos empresas, con ambos roles y sin 005–010.

- [x] **T-004-B601 [T]** — Red de escenario operativo, barridos HTTP/RLS/permisos y canarios de logs/audit, SC-003/004, FR-012, INV-1/7/12/15. Combinar ids padre/hijo de tenants distintos, ocultar cuerpos, nombres, direcciones, bytes, filename/key/digest y permisos de costos en todas respuestas. Incluir canario de margin-query aun deshabilitada para verificar pipeline no registra body. **Green**: cero fuga/parcial,28 operaciones exactas y sin pendingOperations al cerrar fase. **Refactor**: ampliar helpers de barrido existentes, no otra suite paralela.
- [x] **T-004-B602** — Completar observabilidad/eventos/métricas/runbook y requisitos D-1/D-2/D-3 con canarios en componentes existentes del entorno; actualizar docs/operacion-despliegue.md en esa fase. Lo no desplegado se marca pendiente, nunca medido. Procedimiento administrativo de reintento de Delete por tenant y plazo de 7 días comprobado (mismas referencias).
- [x] **T-004-B603 [T]** — Red de aceptación NFR-001/002: una única sesión base de uso habitual, 20 solicitudes de calentamiento excluidas y 200 medidas por operación (lista/búsqueda, ficha y cambio de etapa, 600 medidas), secuenciales, con 100 proyectos y 1.000 notas/cambios sintéticos y lista de 20. Objetivo p95 operativo≤300ms; registrar latencias individuales, p50/p95/máximo y cantidad por operación, muestra y entorno PostgreSQL/CPU/memoria/toolchain; p95 por rango más cercano, posición 190 de 200. Término/filtros habituales fijos documentados; etapa alterna destinos válidos con revisión actual. Usar las cargas válida/excedida y cancelación ya verificadas en fase 4; observar memoria sin nueva suite ni gate de slots/tiempo. 003 T-003-B801/evidencia run2 es referencia de 200 muestras y calentamiento; sus 10.000 terceros no son supuesto de 10.000 proyectos (SC-003/004). **Green**: sesión cumple metas y deja evidencia; si falla, diagnosticar/corregir y repetir solo lo afectado. **Refactor**: no mantener fixtures de carga sostenida ni cuotas que el uso no pide; ampliar solo por volumen esperado o medición que lo justifique.
- [x] **T-004-B604** — Optimizar solo si hay evidencia de fallo; cambios de consulta/índice primero. Si requiere extensión pg_trgm o reordenar locks, volver al arquitecto/ADR y no incorporarlo silenciosamente. Refactor nombrado por funcionalidad (mismas referencias).
- [x] **T-004-B605 [T]** — Red del escenario autónomo contra BuildAPIRouter real con contrato: ruta financiera 409 sin estado, DTO Project sin importes ficticios, lista filtrada por cliente 003 coherente (P-1, SC-003). Verificar reenvíos tras COMMIT incierto no duplican y archivo no altera libros sustituidos. **Green**: primer entregable útil y explícito. **Refactor**: eliminar solo pendingOperations del núcleo, no ocultar rutas faltantes.
- [x] **T-004-B606** — Cerrar documentación viva del núcleo, estado de tareas y evidencia. No marcar fases 7–9 completadas; indicar capacidades y SC financieros pendientes.
- [x] **T-004-B607 [T]** — Red de cobertura del 503 del contrato v0.2.1 (plan §9 y §19; revisión 1 de Codex del PR #132; ADR-014). libopenapi-validator no rechaza un código no declarado, así que la validación por respuesta sola no basta. Casos: (1) estructural: cada una de las 28 operaciones del documento de 004 declara `500` y `503`; requiere un helper nuevo de `internal/testsupport/contract` que exponga los códigos declarados por operación (firma de diseño: `func (v *Validator) DeclaredStatuses(method, path string) ([]string, bool)`); en Red, contra v0.2.0, debe fallar exactamente en las 8 operaciones que no lo declaraban; (2) sesión irresoluble por `db.ErrUnavailable` en las 28 rutas → `503 service_unavailable` validado con el contrato, con línea de pedido y sin `project_trace` (plan §12.1); (3) dentro del módulo, `db.ErrUnavailable` y cancelación interna (`db.ErrCanceled` con el contexto del pedido vivo) en `listProjects`, `createProject`, `getProject`, una historia, `listProjectNotes`, `createProjectNote` y `listProjectAttachments` → 503 validado y `unavailable` en `project_operations_total`; (4) cancelación del cliente sigue sin respuesta 503 (regla de `WriteDBError`). No incluir 001–003 en el caso (1). **Green**: los cuatro grupos pasan; `web/src/api/generated/004.ts` regenerado con `npm run gen:api` en el mismo cambio y `make web-check` en verde. **Refactor**: un caso parametrizado por ruta junto a la matriz existente, sin suite paralela.
- [x] **T-004-B608 [T]** — La cancelación del cliente se clasifica como `client_canceled` en `project_operations_total` y en `project_trace` (plan §12.1 y §19; revisión 2 de Codex del PR #132; 001 plan §9.2). Firma de diseño: `func ClientCanceled(r *http.Request) bool` en `internal/platform/httpx`, que lee la marca que hoy pone `WriteDBError` y que `Logging` convierte en 499; devuelve `false` fuera de `Logging`. La marca se sigue escribiendo solo dentro de httpx. `observeOperations` la consulta en su `defer` con la precedencia de `Logging`: cancelado, luego pánico, luego status. No se agrega una heurística propia con `ctx.Err()`. Casos Red: (1) `TestProjectRoutesDoNotAnswerUnavailableWhenTheClientLeaves`, en las 7 rutas de `moduleRoutes()`: tomar el id de `X-Request-Id` del recorder; `<op>/client_canceled` +1, `<op>/ok` +0 y `<op>/unavailable` +0; con ese `request_id`, un `project_trace` con `outcome=client_canceled` y una línea de pedido con `status=499` y `event=client_canceled`; ningún log `ERROR`. Hoy falla porque suma `<op>/ok`. (2) Descarga cortada después del 200 en `getProjectAttachmentContent`, con la cadena de middleware de producción y un `ResponseWriter` de prueba que cancela el contexto y falla en `Write`: `getProjectAttachmentContent/client_canceled` +1, `/ok` +0, traza `client_canceled` y línea 499 con el mismo `request_id`. (3) Unitarios de httpx: `ClientCanceled` es `false` fuera de `Logging`, `false` sin marca, `true` después de `WriteDBError(db.ErrCanceled)` con el contexto cancelado y `false` después de `WriteDBError(db.ErrCanceled)` con el contexto vivo (eso es un 503 interno). (4) Tabla unitaria de la clasificación: cancelado con cualquier status, y también con pánico → `client_canceled`; pánico → `error`; 200 y 304 → `ok`; 409 → `conflict`; 503 → `unavailable`; 400/403/404/413/415/422 → `rejected`; 500 → `error`. (5) Regresión: la cancelación interna sigue siendo `unavailable` (B607 caso 3) y el pedido cancelado suma a su tramo de `project_operation_duration_ms`. **Green**: los cinco grupos pasan; `TestProjectMetricsCarryNoIdentifierNorContent` sigue en verde con la clase nueva; el runbook de `docs/operacion-despliegue.md` nombra el test nuevo en "Comprobado automáticamente". **Refactor**: una sola fuente de verdad para "el cliente se fue", la marca de httpx, sin duplicar la regla de `WriteDBError` en el módulo.
- [x] **T-004-B609 [T]** — Barrido horario que limpia los adjuntos retirados con limpieza pendiente (NFR-004, FR-006, ADR-036, ADR-037, INV-14, INV-18; plan §4.8 y §12.2; decisión del usuario del 2026-12-10). Firmas de diseño en plan §7: `project.CompanyDirectory`, `(*Service).AttachmentCleanupSweep`, `Name`/`Every`/`Run` y `ErrAttachmentCleanupSweepIncomplete`. Consultas sqlc nuevas en `internal/project/store/attachments.sql`: `ListAttachmentCleanupCandidates` y `AttachmentCleanupBacklog` (data-model §6), las dos con `tenant_id = @tenant_id` y sin excepción en `queryrules`. Valores como constantes sin exportar con los números de plan §14 S-6. Integración con PostgreSQL y MinIO reales, `faultStorage` sobre el almacén real y `Clock` falso. Solo se sustituyen el reloj, el almacén en el instante que se rompe y, para inyectar una falla de transacción, un decorador del `TxRunner` (como `cleanupRunner`). Nunca se sustituye el SQL, la RLS ni el protocolo S3 que se prueba. Casos Red en la tabla de abajo. Todos tienen que fallar por comportamiento ausente: hoy el barrido no existe y no compila. **Mutaciones obligatorias**, ejecutadas en una copia temporal (como en la revisión 2 de Codex) y con su resultado en la descripción del PR: M1 marcar la fila aunque el Delete falle → falla el caso 5; M2 candidatas sin ninguna condición sobre `removed_at` → falla el caso 3; M3 sin gracia (corte = ahora) → falla el caso 2. Recomendadas: M4 contar `cleaned` sin mirar las filas afectadas → falla el caso 14; M5 reanudar en la empresa del corte en vez de la siguiente → falla el caso 10. **Green**: los 15 casos pasan, las mutaciones obligatorias se detectan, `make check` en verde y `TestQueryRules` sin excepción nueva. **Refactor**: una sola función "Delete y marca" para el retiro (`finishCleanup`) y el barrido, con la fase como parámetro (`retirement`/`record` y `sweep`/`sweep_record`), sin duplicar `deleteObject`; el orden de visita es una función pura; nombres por funcionalidad, trazabilidad T-004-B609 en comentarios.

| # | Test (nombre funcional) | Preparación | Resultado esperado |
|---|---|---|---|
| 1 | `TestAttachmentCleanupSweepFinishesARetirementCutBeforeTheDelete` (caída entre COMMIT y Delete) | Empresa A con un adjunto subido a MinIO. `RemoveAttachment` con un `faultStorage` cuyo `beforeDelete` hace `panic`: el proceso deja de ejecutar después del COMMIT y antes de que el Delete llegue al almacén. El test recupera el `panic` y verifica el estado intermedio. Después, "otro proceso": un `project.Service` nuevo, sin fallas, sobre la misma base y el mismo MinIO, con el reloj en `removed_at + 15 min`, y `Run` | Estado intermedio: `removed_at` presente, `object_deleted_at` nulo, objeto presente (Get directo al almacén real), ningún `attachment_cleanup_failed` en el log y `attachment_transfer_total` `delete/*` sin cambios. Después de `Run`: Get directo → `ErrNotFound`, `object_deleted_at` = instante del reloj, `cleaned` +1, ningún `attachment_cleanup_failed`, resumen `outcome=complete cleaned=1` |
| 2 | `TestAttachmentCleanupSweepLeavesRetirementsWithinTheGraceAlone` | Retiro sin Delete (como el caso 1). Reloj en `removed_at + 14 min 59 s` y después en `+ 15 min` exactos | A los 14:59, ninguna llamada a Delete (`deleteKeys` vacío), la fila igual y la muestra de la empresa cuenta 1. A los 15:00 se limpia (frontera inclusiva `<=`) |
| 3 | `TestAttachmentCleanupSweepNeverTouchesActiveFiles` | En la misma empresa: un adjunto activo en el proyecto del retirado, otro activo en otro proyecto y uno ya limpiado (`object_deleted_at` presente), todos con más de 15 min | Ningún Delete de sus claves. Los activos siguen descargándose (`GET .../content` 200). El ya limpiado no se selecciona |
| 4 | `TestAttachmentCleanupSweepRetriesADeleteThatFailedBefore` | Retiro HTTP con `deleteErr = objectstore.ErrUnavailable` (evento `phase=retirement`). Almacén sano y reloj a +16 min | El barrido borra y marca; `cleaned` +1 |
| 5 | `TestAttachmentCleanupSweepKeepsTheRowPendingWhenTheDeleteFails` | Candidata elegible y `deleteErr = objectstore.ErrUnavailable` durante el barrido; después, otra corrida con el almacén sano | Primera corrida: fila pendiente, sin `object_deleted_at`, objeto presente, `attachment_cleanup_failed phase=sweep reason=unavailable` con `tenant_id`, `project_id` y `attachment_id`, sin la clave ni `attachments/` en el log; `delete/failed` +1 y `delete_failed` +1. Segunda corrida: limpia |
| 6 | `TestAttachmentCleanupSweepRecordsAConfirmedDeleteOnTheNextRun` | El decorador del `TxRunner` hace fallar con `db.ErrUnavailable` la `InTenantTx` de la marca; después, otra corrida sin falla | Primera: objeto borrado, fila pendiente, `attachment_cleanup_failed phase=sweep_record` y `record_failed` +1. Segunda: Delete idempotente (clave ausente → nil) y marca; `cleaned` +1 |
| 7 | `TestAttachmentCleanupSweepStopsDeletingAfterThreeFailuresInARow` | 5 candidatas en A y 2 en B (A primera por id), `deleteErr` permanente | Exactamente 3 llamadas a Delete, todas de A; ninguna de B. Resumen `stopped=store`; la muestra cuenta 7 (se midió todo) |
| 8 | `TestAttachmentCleanupSweepTakesAtMostFiftyOldestFirst` | 51 candidatas en una empresa con `removed_at` distintos | 50 Delete en orden (`removed_at`, `id`); queda pendiente la más nueva |
| 9 | `TestAttachmentCleanupSweepStopsAtTheDeleteBudget` | 3 candidatas; `beforeDelete` avanza el reloj falso 61 s | 1 Delete, resumen `stopped=budget`, medición completa (la muestra cuenta 2) |
| 10 | `TestAttachmentCleanupSweepDoesNotLetOneCompanyStarveTheOthers` + tabla unitaria del orden de visita | A (primera por id) con 3 claves que fallan siempre (`deleteErr` solo para esas claves) y B con 1 pendiente; dos corridas. Unitaria: ids `[a b c]` con cursor nulo → `a b c`; con cursor `b` → `b c a`; cursor que ya no existe → primera id mayor, con vuelta; lista vacía → vacía | B se limpia a más tardar en la segunda corrida y A sigue pendiente. La tabla pura pasa |
| 11 | `TestAttachmentCleanupSweepKeepsEachCompanyInItsOwnTransactions` | A y B con pendientes; el decorador del `TxRunner` registra, para cada `InTenantTx`, la empresa y las claves borradas en ese tramo | Cada clave borrada pertenece a la empresa de su transacción (prefijo `tenants/{tenant}/`); una consulta directa con el rol de A no ve filas de B; `TestQueryRules` en verde sin excepción nueva |
| 12 | `TestAttachmentCleanupSweepHoldsNoConnectionWhileTalkingToTheStore` | `beforeDelete` lee `acquiredConnections(t)` | 0 en cada Delete (NFR-002, invariante 5 de ADR-037) |
| 13 | `TestAttachmentCleanupSweepFinishesTheRowInFlightWhenCanceled` | 2 candidatas en A y 1 en B; `beforeDelete` de la primera cancela el contexto de `Run` | Esa fila queda borrada y marcada (Delete y marca con `WithoutCancel`); ningún Delete más; `Run` devuelve `context.Canceled`; resumen `outcome=canceled`; las *gauges* en `-1` |
| 14 | `TestAttachmentCleanupSweepCleansEachRowOnceAcrossReplicas` | Dos `project.Service` (dos réplicas) corren el barrido en paralelo sobre 10 filas, con una barrera en `beforeDelete` para que los dos borren la misma clave. Variante: barrido y `DELETE` HTTP reenviado a la vez sobre la misma fila | 10 filas limpias; el contador global `cleaned` sube exactamente 10; ningún evento de falla ni error. En la variante, una sola marca afecta la fila |
| 15 | Unitarios de la tarea | Construcción | `Name() == "attachment_cleanup_sweep"`, `Every() == time.Hour`; `AttachmentCleanupSweep(nil)` hace `panic` |

- [x] **T-004-B610 [T]** — Medición, registro y operación del barrido (ADR-037 §1, §2, §6, §8, §11 y §12; plan §12.1, §12.2 y §14 S-6; 001 plan §11.1). Firmas de diseño: `func (s *Service) CompanyIDs(ctx context.Context) ([]uuid.UUID, error)` en `internal/tenant` (con `ListTenantIDs` en `InSystemTx(RoleWorker)`; `Reprovision` pasa a usarlo) y `func PeriodicTasks(runner db.TxRunner, c clock.Clock, logger *slog.Logger, projects *project.Service, companies project.CompanyDirectory) []outbox.PeriodicTask` en `internal/app`. `crm serve` le pasa el mismo `projects` de la API y `companies`. Métricas en `internal/project` con el patrón de `outbox.Stats`: muestra inmutable en `atomic.Pointer`, instancia publicada por el constructor, `attachment_cleanup_pending` como `int64`, `attachment_cleanup_oldest_pending_seconds` como `float64` y `attachment_cleanup_sweep_total` como `expvar.Map` con sus cuatro claves en 0. El motivo de `ListTenantIDs` en `queryrules.DefaultExceptions` pasa a "crm_worker: list every company for reprovisioning and for the hourly attachment cleanup sweep (ADR-037); returns only tenants.id". Casos Red en la tabla de abajo. **Mutaciones**: M6 (obligatoria) quitar el barrido de `app.PeriodicTasks` → falla el caso 2; M7 (recomendada) publicar la muestra parcial cuando falla una empresa → falla el caso 4. **Green**: los 9 casos pasan; `TestCleanupDeletesOnlyExpiredRowsAsWorker` actualizado a la firma nueva y en verde; el runbook de `docs/operacion-despliegue.md` con las ediciones §B de `spec004-cleanup-sweep-edits.md` y los tests nuevos en "Comprobado automáticamente", en el mismo cambio. **Refactor**: `Reprovision` sin su copia de `ListTenantIDs`; ningún patrón de expvar nuevo; ningún log con texto crudo de la base.

| # | Test (nombre funcional) | Preparación | Resultado esperado |
|---|---|---|---|
| 1 | `TestCompanyIDsListsEveryCompanyAsWorker` (`internal/tenant`) | 3 empresas; el decorador del `TxRunner` lee `current_user`, `current_setting('role')` y `app.current_tenant_id()` dentro de la transacción | Los 3 ids ordenados; la transacción corre como `crm_worker`, sin empresa; `Reprovision` sigue en verde |
| 2 | `TestPeriodicTasksIncludeTheAttachmentCleanupSweep` (`internal/app`) | `PeriodicTasks` con un `project.Service` y un directorio reales; además, con `projects` o `companies` en nil | Nombres exactos `identity_cleanup`, `outbox_stats`, `tenant_role_inventory` y `attachment_cleanup_sweep`; `Every` del barrido = 1 h. Con nil: `panic` |
| 3 | `TestAttachmentCleanupGaugesAreSampledByTheSweep` (`internal/app`, `/debug/vars` del servidor de métricas) | Antes de la primera corrida; después, A con 2 pendientes (uno elegible y uno dentro de la gracia) y B sin pendientes; avanzar el reloj 10 min sin correr; por último, sin pendientes | Antes: `-1` y `-1`. Después de `Run`: `pending=1` (queda el de la gracia) y antigüedad = segundos desde su `removed_at`. Con el reloj +10 min: la antigüedad sube 600 sin otra corrida. Sin pendientes: `0` y `0` |
| 4 | `TestAttachmentCleanupGaugesAreUnknownWhenACompanyFails` | El decorador devuelve `db.ErrPrivilege` en la `InTenantTx` de B; A tiene un pendiente elegible | A se limpia; *gauges* en `-1`; `company_failed` +1; `errors.Is(err, ErrAttachmentCleanupSweepIncomplete)` y el texto del error no tiene el id de B ni texto de la base; log `outcome=company_failed tenant_id=<B> reason=privilege` |
| 5 | `TestAttachmentCleanupSweepStopsWhenTheDatabaseIsUnavailable` | `db.ErrUnavailable` en la `InTenantTx` de A (primera) con B y C detrás | Ninguna transacción de B ni de C; una sola línea `company_failed reason=unavailable`; *gauges* en `-1`; error centinela |
| 6 | `TestAttachmentCleanupGaugesAreUnknownWhenTheCompaniesCannotBeListed` | `CompanyIDs` falla | Ninguna `InTenantTx`; *gauges* en `-1`; error centinela |
| 7 | `TestAttachmentCleanupSweepLogsASummaryWithoutIdentifiers` | Corrida con una limpieza y una falla; canario en el nombre y en los bytes del archivo subido | Una línea `event=attachment_cleanup_sweep` con `outcome`, `companies`, `cleaned`, `failed`, `pending`, `stopped` y `duration_ms`, sin ids. Ni el canario, ni la clave, ni el *digest* en ninguna línea |
| 8 | Registro de métricas (`ops_integration_test`, `TestProjectMetricsCarryNoIdentifierNorContent`) | Proceso recién iniciado | `attachment_cleanup_pending`, `attachment_cleanup_oldest_pending_seconds` y `attachment_cleanup_sweep_total` publicadas; las cuatro claves del contador en 0; ninguna clave ni valor con ids o contenido |
| 9 | `queryrules` | Árbol real | `TestDefaultExceptionsCheckUnlistedAndStaleQueries` y `TestQueryRules` sin cambios en sus listas; ninguna excepción nueva; solo cambia el texto del motivo de `ListTenantIDs` |

**Checkpoint de B609–B610**: `make check` en verde (lint, unit `-race` e integración `-race` con PostgreSQL 18 y MinIO reales). Durante el ciclo: `go test -race -tags=integration -run 'AttachmentCleanup|PeriodicTasks|CompanyIDs|Cleanup|QueryRules' ./internal/project/... ./internal/app/... ./internal/tenant/... ./internal/testsupport/...`. Mutaciones M1, M2, M3 y M6 ejecutadas en una copia temporal, cada una con el nombre del test que falla, registradas en la descripción del PR. `git diff --check` limpio. `git diff main -- db/migrations` vacío y `DefaultExceptions` con un solo cambio de texto. Contrato sin cambios: Redocly no aplica. Revisión cruzada antes del merge. **Decisiones del usuario (2026-12-11)**: los valores de plan §14 S-6 y los umbrales de 24 h, 6 días y -1 por más de 2 h se aceptan tal como están; hasta tener alertas desplegadas la revisión diaria lee las gauges en `/debug/vars`, y las alertas reales se configuran antes de habilitar adjuntos con datos reales. **Criterio de hecho**: los 24 casos en verde; mutaciones obligatorias detectadas; ADR-037 en el índice; plan §12.2, tasks y runbook sin la brecha abierta de NFR-004; sin *grants*, *policies*, migraciones ni dependencias nuevas.

**Estado de B609–B610 (cotejo del 2026-12-15)**: hechas. El código entró en `main` por #134 (`05aab4a`). Se leyó cada test contra su fila y se corrieron todos con `-race`, PostgreSQL 18 y MinIO reales:

- **B609**: los 15 casos comprueban lo que pide su fila.
- **B610**: 6 de 9 casos estaban completos. El cotejo completó los otros tres: el caso 1 comprobaba que las empresas creadas estuvieran en la lista, pero no que la lista fuera completa y sin repetidos; el caso 5 revisaba una sola de las dos *gauges*; y el caso 8 comprobaba que las cuatro claves del contador existieran, pero no que arrancaran en 0 (`TestAttachmentCleanupMetricsOfAFreshProcess`, en un proceso propio).
- **Nombre**: lo que estas tablas llaman `TestQueryRules` es `TestRepositoryQueriesFilterByCompany` (`internal/testsupport/queryrules`), que recorre las consultas reales. El filtro `QueryRules` del comando del checkpoint no lo selecciona; `make check` sí lo corre.
- **Mutaciones**, repetidas en una copia temporal: M1 a M7 hacen fallar el test que indica su fila.
- **Límites**: #134 no cambió migraciones, contrato ni dependencias, y en `queryrules` cambió solo el texto del motivo de `ListTenantIDs`.

Siguen pendientes las alertas reales, que dependen de que exista un entorno desplegado (decisión del usuario del 2026-12-11, arriba).

**Estado de la fase 6 (implementada)**: las 28 rutas del contrato están registradas y nombradas por su operationId; `pendingOperations` y su test vacío ya no existen (`TestFourthContractDeclaresItsOperations`, `TestProjectRoutesAreNamedAfterTheirOperation`). Escenario independiente por API en dos empresas con ambos roles y sin 005–010 (`TestProjectWorkThroughTheAPI`), reenvíos tras COMMIT incierto de alta, nota y adjunto sin duplicar (`TestProjectCommandsResentAfterALostCommitAnswerAreNotRepeated`) y archivo/restauración sin tocar libros sustituidos (`TestProjectArchiveLeavesTheBooksAlone`). La matriz `TestIsolationHTTPMatrix` cruza proyecto, nota y adjunto de otra empresa con centinelas de contenido, y verifica que el Operador no lee costos, márgenes ni importes. Un solo canario de log y auditoría recorre las 28 rutas, incluida `margin-query` (`TestProjectRoutesLeaveNoCanaryInTheServerLogNorTheAudit`, que absorbe los canarios de notas y adjuntos). Observabilidad del plan §12.1 sobre expvar: contadores por operación y resultado, tramos de duración, transferencias y bytes, rechazos de capacidad, fallas de integridad y una traza `project_trace` por pedido; runbook y D-1/D-2/D-3 en `docs/operacion-despliegue.md`, con proxy/CDN/APM y alertas **pendientes** (no hay entorno desplegado). Medición base NFR-001 en [evidencia/t-004-b603/run1](evidencia/t-004-b603/run1/) (2026-12-10, 200 medidas por operación tras 20 de calentamiento, 100 proyectos, 700 notas y 300 cambios de etapa sintéticos; Intel i7-1068NG7 8 CPU, 16 GiB, Docker 8 CPU/7,75 GiB, PostgreSQL 18.6, Go 1.27.4): p95 lista/búsqueda 14,5 ms, ficha 13,1 ms, cambio de etapa 23,5 ms, todos ≤300 ms; por eso T-004-B604 no cambió consultas ni índices. NFR-002: el archivo de 15 MiB entra (201) y 15 MiB + 1 byte se rechaza (413), con unas 2,24 veces el cuerpo asignado por pedido, observado sin gate. **Huecos de diseño resueltos el 2026-12-10** (revisión 1 de Codex del PR #132, plan §19): la *gauge* `attachment_cleanup_pending` se retira del diseño y la limpieza fallida se observa con `delete/failed`, `attachment_cleanup_failed` y la revisión por empresa; `project_trace` es la traza del módulo y no incluye la autenticación; el contrato pasa a v0.2.1 con 503 en las 28 operaciones, cuya cobertura es T-004-B607 (hecha, cierra la fase). `project_finance_invariant_failed` llega con 007. **Siguen pendientes**: SC-001 financiero, SC-002, las capacidades monetarias (fases 7–9) y los dos huecos de la fase 5 anotados arriba. **Revisión 2 de Codex del PR #132** (plan §19): T-004-B608 (clase `client_canceled`) está hecha. La brecha con NFR-004 (una caída entre el COMMIT del retiro y el Delete) se cierra con ADR-037, opción A por decisión del usuario del 2026-12-10: barrido horario por empresa, sin migración; el código de T-004-B609 y T-004-B610 fue entregado por #134 y su cotejo está en la nota de estado anterior.

**Checkpoint**: make check y Redocly;28 rutas presentes, barridos y medición base con evidencia; revisión de code-reviewer y registro de cierre bajo la partición ya aprobada de P-1. La implementación parcial sigue teniendo contrato completo con errores verificables, no una deuda parcial confirmada.

### Fase 7 — Activar monto, cobros, ajustes y altas en curso (dependiente)

**Dependencias bloqueantes**: diseño, aprobación e implementación de 007 (libro, operaciones, anulación, idempotencia y locks) y de 006 para las cuentas que usa 007. No depende de aprobación de 005: esta esperará fase 8 (§4.7 del plan). Este plan no aprueba contratos internos futuros. No cerrar la fase con mocks ni NoLedgers.
**Objetivo**: conectar las capacidades de 004 al libro real, con una misma transacción y sin caja en apertura o ajuste.
**Prueba independiente**: alta en curso y anulación, ajuste y cobro de 007 sobre esa fuente; comparar el resumen con las operaciones originales. Fuente approved_quote permanece futura hasta activar aprobación de 005 con fase 8.

- [ ] **T-004-B701 [T]** — Red: US-2/4, FR-003/004/010/013/015, P-1/P-4/P-6, ADR-029/035, INV-8/9/10.

| Caso | Resultado esperado |
|---|---|
| Proyecto normal sin fuente base, con proveedor real | Ceros conocidos, source none, sin deuda ni caja. |
| 005 aún no implementado | La fuente disponible es none u ongoing; no se habilita aprobación ni se inventa approved_quote. |
| Adicional o bonificación vigente | Monto y deuda cambian juntos, sin caja; cero o moneda distinta se rechazan con 422. |
| Bonificación que dejaría monto negativo; anular adicional con el mismo efecto | 422 al crear o 409 al anular, sin efectos parciales. |
| Cobro en misma moneda, otra moneda o a cuenta sin proyecto | Solo el importe aplicado al proyecto afecta su resumen; conserva ambos importes originales; a cuenta no cubre estas cuotas. |
| Cobrado mayor que monto, monto cero, MAX_SAFE y desborde | Saldo a favor, porcentaje nulo con monto cero, límite exacto o error sin usar float. |
| Alta en curso ARS/USD, previo cero, parcial o igual al monto | Una operación +monto y -previo si es positivo; ninguna fila CashMovement. |
| Previo mayor que monto, negativo, moneda distinta o fecha futura | 422 sin proyecto ni movimientos. |
| Reenvío de alta/ajuste; falla del segundo registro o COMMIT incierto | Un solo efecto; rollback completo o resultado comprobable por request_id. |
| Operador pide alta en curso, crear ajuste, anulación o costos | 403 antes de consultar recurso; ningún dato protegido en error. |
| Operador lista ajustes con balances.view (P-6 A) | 200 con concepto, importe, fecha, autor y estado/motivo de anulación comercial; no costos/caja/margen ni datos de proveedores. capabilities.adjustment_history true y adjustments false si está instalado. |
| Anular apertura sin operaciones posteriores; con operaciones posteriores | Anulación completa y archivo no restaurable; 409 cuando hay posteriores vigentes. |
| Cambiar cliente/moneda mientras se ajusta o cobra | Una serialización válida o 409; nunca deuda de otro cliente ni cambio de moneda de historia. |
| Dependencia instalada falla | 503 o rollback; nunca convertir el fallo en cero conocido. |

**Green**: las integraciones reales cumplen la tabla de efectos del dominio y no duplican la deuda migrada en el saldo inicial general del cliente. **Refactor**: una autoridad por hecho; evitar sumas duplicadas entre project y ledger.
- [ ] **T-004-B702** — Conectar ProjectFinance al libro real. Coordinar apertura, ajustes, anulaciones, snapshot y recibos; activar capabilities y guardas de identidad. Los hechos y solicitudes financieras viven en 007, sin columnas de saldo en projects (mismas referencias).
- [ ] **T-004-B703 [T]** — Red: regresión de RoleBalances/RoleUsage de 003 y StageUsage de 002 con libro/locks reales, sin requerir aprobación 005. Incluir cliente archivado y cambio de identidad concurrente. Si 010 está instalado, el rechazo es una operación nueva que reduce el cobrado neto sin borrar el cobro original. **Green**: hechos y referencias quedan consistentes. **Refactor**: no duplicar la lógica del libro en un adaptador (US-2/4, SC-001).
- [ ] **T-004-B704** — Ajustar adaptadores mínimos y documentación de dependencias tras aprobar sus diseños; comprobar ausencia de ciclos y transacciones anidadas. Activar proveedores reales conservando las pruebas de capacidad ausente (mismas referencias).

**Checkpoint**: make check, Redocly e integración real 006/007 pasan, incluidos errores y concurrencia; revisión de code-reviewer sin anomalías de caja/libro. Se activa resumen/recibos/ajustes/apertura con fuente ongoing; cuotas y costos siguen deshabilitados y aprobación 005 pendiente.

### Fase 8 — Plan de cobros y proyecciones derivadas (dependiente)

**Dependencias**: fase 7, libro real y fuente base vigente (ongoing basta para probar sin 005). **Esta fase es prerrequisito de la aprobación de 005**, no al revés. 009 consume la interfaz; no hace falta implementar sus reportes.
**Objetivo**: guardar versiones consultables de cuotas acordadas sin otra deuda, recalcular cobertura/proyección y ofrecer ApplyQuoteApprovalInTx a la futura 005 para guardar el plan durante la aprobación.
**Prueba independiente**: guardar plan mixto de importes/porcentajes, consultar vencidos, cambiar cobrado y quitar el plan sin movimientos nuevos.

- [ ] **T-004-B801 [T]** — Red: reglas puras, persistencia y contrato; US-3, FR-009, P-4, DD-9, INV-9/11/16.

| Caso | Resultado esperado |
|---|---|
| Importe o basis_points 1/10000 válido, 0/10001 o fracción; ambos; 1, 60 o 61 cuotas | 0,01/100,00 % aceptados; fuera de rango 422/fracción 400; ambos se rechazan; límites de cantidad aceptados y exceso 422. |
| Un centavo al 50 %, mitad exacta y cálculo que da cero | Mitad hacia arriba produce un centavo; cero se rechaza; ningún float. |
| Suma menor, mayor o igual al monto; suma desbordada | Difference con signo, sin exigir igualdad; desborde 422. |
| Fechas empatadas y orden cambiado | Aplicación por fecha, posición e id; reemplazo conserva el criterio. |
| Cobrado cero, parcial, total, excedente o compensado | Estados derivados correctos; excedente fuera del plan; recalcular sin movimientos nuevos. |
| Cuota hoy y cuota ayer, ambas parcialmente cubiertas | Hoy partial; ayer overdue, con covered conservado. |
| Adicional o bonificación posterior | Cuotas conservan centavos; cambia diferencia y proyección. |
| Cuotas nominales exceden monto y hay cobros parciales | La proyección suma como máximo el saldo positivo; no duplica ni genera importes negativos. |
| Sin plan, sin entrega o cambio de mes en zona de empresa | Fallback del saldo a entrega o mes actual, con fecha local correcta. |
| Dos reemplazos con misma revisión o revisión obsoleta | Uno confirma y otro 409; versiones/item anteriores intactos, una sola vigente. |
| Reemplazar versión 1 por 2; GET history con páginas, ambos roles y ajeno |Versión 1 conserva base, fechas/importes/autor/UTC; ended_by/at y replaced;2 vigente. Sin cobertura histórica calculada;404 ajeno. |
| PUT idéntico vigente con revisión válida; falla cerrar/insertar/auditar |No-op sin nueva versión/audit; rollback íntegro, vigente anterior intacta. |
| Quitar plan ausente, presente o de proyecto archivado; crear luego otro |204 sin audit; cierre removed con autor/UTC y cuotas conservadas sin libro;409 mutación nueva archivada; nueva versión continúa secuencia. |
| Cobros ya registrados al reemplazar o retirar; SQL UPDATE items/DELETE plan/cambio de cierre ya escrito |No hay FK ni aplicación duplicada; se preservan importes/acuerdo; privilegios y protocolo rechazan edición/borrado y reescritura de cierre. |

**Green**: cobertura y proyección exactas con enteros seguros. **Refactor**: reglas puras sin algoritmo FIFO duplicado en HTTP o 009.
- [ ] **T-004-B802** — Implementar las dos tablas de versiones/items, RLS sin DELETE, cierre único y reemplazo atómico; endpoints GET/PUT/DELETE de vigente y GET history con snapshots originales (mismas referencias).
- [ ] **T-004-B803 [T]** — Red: frontera ApplyQuoteApprovalInTx de plan§4.7 con el snapshot financiero sustituido solo al probar 004: operación/source/moneda/revisión deben coincidir; porcentajes usan monto recién aprobado; plan omitido conserva anterior; falla de cuota/audit revierte revisión y plan en tx del llamador. Verificar que no abre tx ni toma locks superiores, y que lector 005 conserva responsabilidad de reenvío/COMMIT. Esto no demuestra aprobación 005 real. Además integrar con libro real el cobrado previo de apertura, cobros en ARS/USD, anulación y rechazo de 010 si está instalado; plan de cliente/proyecto archivado y cobertura contra libro real. Verificar que el plan no genera movimientos ni registra importes en auditoría. **Green**: todas las variaciones actualizan cobertura/proyección sin alterar deuda. **Refactor**: conservar una sola fuente de cobrado neto (US-3.2–3.7, FR-009, SC-001).
- [ ] **T-004-B804** — Implementar ApplyQuoteApprovalInTx, sus tipos/firma y guard de disponibilidad; compartir validación/materialización/guardado del plan con PUT, sin invocar HTTP ni abrir tx nueva. Conectar el proveedor al cobrado neto y publicar la interfaz de 009 con fecha, horizonte y as_of explícitos. Los escenarios nuevos de 009 vuelven a su diseño y aprobación propios; no se edita su borrador para simular aprobación (mismas referencias).

**Checkpoint**: make check y Redocly pasan; reglas de redondeo, zona horaria, plan sobre ongoing real y contrato InTx de 004 verificados; code-reviewer. Quitar plan no varía deuda y proyección coincide con saldo positivo. No se declara probada aprobación 005 real.

**Obligación del futuro plan de 005, fase de aprobación**: depender explícitamente de 004 fase 8 y 006/007, y agregar test [T] de integración real de presupuesto aprobado + alternativas descartadas + entrada cliente + cuotas + auditorías en la misma db.Tx. Casos: con/sin plan, porcentajes precargados, plan anterior, falla en cada escritura/auditoría con rollback de los tres módulos; reenvío idéntico sin duplicación ni nuevo reemplazo aun si luego se editó el plan; mismo request con plan diferente 409; dos aprobaciones simultáneas/revisión vieja, única fuente/deuda; COMMIT incierto reconciliado por solicitud de 005. También prueba cambio de cliente/moneda concurrente con aprobación; cliente fijo tras cualquier envío, cancelación/anulación por cliente erróneo con causa obligatoria, enviado/vencido invalidado y enlace revocado al cambiar moneda, sin rehabilitación al volver, reemisión con creación/envío/vencimiento propios y fallo en cada paso con rollback. Su checkpoint make check + code-reviewer no se cierra con mocks. Se registra aquí como requisito de integración pendiente: no se crea ni aprueba tasks.md de 005 en este cambio.

### Fase 9 — Costos, margen y aceptación financiera (dependiente)

**Dependencias**: fuentes de costo de 006/007 diseñadas, aprobadas e implementadas; fases 7 y 8. Los flujos de 010 se prueban al estar activados, sin inventar un servicio de cheques.
**Objetivo**: Administrador consulta costos/margen coherentes y Operador no recibe datos sensibles; verificar SC-001 financiero y SC-002.
**Prueba independiente**: imputar compra, cargo y gasto directo; pagar la compra, anular y consultar cada moneda sin contar el pago como otro costo.

- [ ] **T-004-B901 [T]** — Red: US-5, FR-005/012, SC-002/004, DD-8/12, INV-9/12/15.

| Caso | Resultado esperado |
|---|---|
| Compra, cargo y gasto devengado imputados | Total exacto por moneda, categoría y origen. |
| Pago de compra/cargo; compra anulada | Pagar no agrega costo; anular quita efectos de la imputación en la misma operación. |
| Más de 100 imputaciones | Items paginados; totales de todas las filas, sin sumar solo la página. |
| Moneda del proyecto, margen positivo/negativo y monto cero | Cálculo exacto y porcentaje nulo con monto cero. |
| Monedas mixtas sin referencia y con dos importes de referencia | Margin nulo sin referencia; conversión con mitad hacia arriba por agregado de moneda, sin persistencia. |
| Referencia cero, moneda incorrecta, desborde del comando o agregado previo inválido | 422 sin guardar importes; agregado previo inválido genera 500 y alerta. |
| Fuente de costo 006 o 007 falla | 503, nunca un total parcial o cero ficticio. |
| Operador pide costs/margin-query, incluso con cuerpo inválido | 403 antes de buscar/decodificar; no recibe costos, categorías, empleados ni margen. |
| Canario en referencia, descripción y body | Cero apariciones en aplicación y componentes del entorno verificado. |

**Green**: costos por devengo y autorización en servidor. **Refactor**: proyecciones explícitas sin nueva caché de saldos.
- [ ] **T-004-B902** — Conectar fuentes 006/007 y consulta por proyecto con snapshot consistente, margen transitorio y capabilities autorizadas (mismas referencias).
- [ ] **T-004-B903 [T]** — Red/evidencia de aceptación SC-001 financiero y SC-002: consultar monto, cobrado, saldo y margen en ≤10 s con primer cliente y comparar contra hechos vigentes. Medir consulta financiera en un bloque secuencial de 20 calentamientos excluidos+200 muestras (p95 posición 190), sin repetir operativa ya verificada salvo cambio; según NFR-001, con datos sintéticos, latencias/entorno y objetivo p95≤500ms; sin tasa sostenida ni corridas múltiples. Fuente ongoing cubre la aceptación independiente; approved_quote se verifica al activar la fase de aprobación 005, sin declararla probada antes. Incluir planes, archivo, rechazos y anulaciones aplicables. **Green**: metas verificadas con evidencia o limitación expresamente pendiente. **Refactor**: eliminar datos duplicados de fixtures, sin reducir cobertura (SC-001/002, NFR-001/003).
- [ ] **T-004-B904** — Cerrar trazabilidad y documentación viva; registrar límites del entorno y pruebas con usuarios. El frontend de SC-001 se verifica en la fase de su arquitecto/desarrollador; no se declara cumplido con solo la API (mismas referencias).

**Checkpoint**: make check, Redocly y escenarios financieros/barridos pasan; code-reviewer sin hallazgos bloqueantes. Si falta aceptación con usuario o frontend, reportar SC-001 pendiente sin declarar completa la funcionalidad.

### Trazabilidad

| Historia / criterio | FR / decisiones | Tareas de test y entrega |
|---|---|---|
| US-1 alta/lista/edición/avance; SC-003 | FR-001/002/007/008/013/014; P-2/P-3; ADR-034 | B101–106, B201–204, B605–606 |
| US-2 monto/cobros/ajustes; SC-001 | FR-003/004/015; P-1/P-4/P-6; ADR-029/035 | B105–106, B701–704, B903–904 |
| US-3 cuotas/proyección | FR-009; P-4; DD-9, plan§4.7 | B801–804; integración real final en aprobación 005 |
| US-4 apertura sin caja | FR-010; P-1/P-4; ADR-035 | B701–704 |
| US-5 costos/margen; SC-002 | FR-005/012; DD-12/ADR-035 | B901–904 |
| US-6 notas/archivos; SC-004; NFR-004 | FR-006/012; P-5; ADR-011/036/037 | B301–302, B401–404, B601–604, B609–610 |
| US-7 archivo y referencias; identidad/historia moneda US-1.9/1.10 | FR-011/013/016; P-3; ADR-034 | B501–502, B203–204 |
| Aislamiento/contrato/logs/NFR | FR-012/013; SC-003/004; ADR-005/014 | B101/103/105, B201/203, B401/403, B601–606, B901/903 |

No se agrega sección Frontend en este entregable. El frontend-architect escribirá su diseño y planificación después de aprobar contrato y alcance.


---

## Frontend

**Autor**: frontend-architect · **Fecha del diseño**: 2026-12-10 · **Estado al 2026-12-15**: aprobado por el usuario el 2026-12-10 (P-F1 a P-F4, opción A); núcleo operativo implementado en `main` `c89a1db`. F1–F5 y la implementación automatizada de F6 están entregadas; F603 y F604 conservan pendientes explícitos. Checkpoint F6 sin cerrar; F7–F9 dependientes sin implementar.
**Diseño**: [ui.md](ui.md) · contrato 004 v0.2.1 canónico (v0.2.1 del 2026-12-10 solo declara el 503 en todas las operaciones) · ADR-030/033/034/035/036, y arquitectura frontend vigente de 001–003.

La sección Backend anterior se conserva íntegra, incluido su cierre histórico que anunciaba este trabajo posterior. El usuario aprobó este frontend y P-F1 a P-F4, opción A, el 2026-12-10; el registro está en ui.md §24. No se cambia spec.md, plan.md, data-model.md, research.md ni OpenAPI.

### Estado, flujo y convenciones

F1–F5 están implementadas; F6 tiene recorrido, privacidad, accesibilidad automatizada y medición reproducible, con los faltantes de sus tablas conservados abiertos. F7–F9 son dependientes y no se cierran con capacidades false o fixtures. Una invocación de frontend-developer implementa **una fase** en modo completo según .claude/dev-mode. Cada cambio parte de main en rama con nombre de funcionalidad y un PR; merge por usuario. Toda fase pasa por code-reviewer antes de cerrarse. Un hueco de diseño vuelve al arquitecto, sin resolverlo editando spec/contrato o inventando lógica en código.

| Entrega | Evidencia de implementación en main | Estado de aceptación |
|---|---|---|
| F1 | #122, `48898f1`: lista, alta y ficha | Tareas ya marcadas; conserva su checkpoint |
| F2 | #124, `72de81e`: tablero, edición, etapas e historias; #128, `3659676`: textos aprobados de cierre | Tareas ya marcadas; enviados reales de 005 siguen dependientes |
| F3 | #130, `72b9951`: notas append-only | Tarea ya marcada |
| F4 | #131, `a00d646`: adjuntos privados | Tareas ya marcadas; Safari/dispositivo real pendiente en F603 |
| F5 | #135, `342d938`: archivo/restauración y regresiones 002/003 | F501 marcada tras cotejo por fila abajo |
| F6 | #136, `b43b0fb`: F601/F602; #137, `c89a1db`: arnés, arreglo de notas y evidencia F604 | F601 completada después con el recorrido completo del Operador; F602 completada después con DD-F22 en ficha/notas/archivos y la paginación de moneda; F603 manual pendiente; F604 por fila física; F605 documentada. Checkpoint pendiente |
| F7–F9 | Sin implementación financiera ni S-28/S-29/C-26…C-29 | Pendientes sus dependencias, SC-001 financiero y SC-002 |

**Evidencia histórica, sin repetir suites en este cierre documental**: CI de [#135](https://github.com/fdelillo/crm/actions/runs/48821347955), [#136](https://github.com/fdelillo/crm/actions/runs/49412487760) y [#137](https://github.com/fdelillo/crm/actions/runs/49588581211), consultado por la orquestación, terminó con `make check`, `make web-check`, `make build` y Playwright Chromium en verde. Los logs de #136/#137 registran los grupos `projects-operation` 4 passed, `projects-archive` 2, `projects-journey` 2, `projects-privacy` 3 y `projects-accessibility` 17. Esos resultados acreditan las corridas históricas de sus SHA, no una ejecución local actual, WebKit ni dispositivo físico. No se encontró evidencia de WebKit entre esas corridas consultadas. Los requisitos/checkpoints originales se conservan debajo y las notas de estado distinguen cobertura existente de aceptación pendiente.

- Identificadores `T-004-Fnnn`; [T] significa Red antes de código. Cada tarea [T] incluye su implementación mínima Green y Refactor, en la misma rama, como el modelo de 003. Nombres funcionales en archivos/símbolos, ids solo en comentarios de trazabilidad: `// T-004-F201 (004/INV-F3): ...`.
- Primera entrega F1 es un slice vertical real lista → alta → ficha, con contrato/cliente/ruta/API; no una biblioteca sin uso. F2 completa tablero/edición/etapas/historias y relación con terceros. No se muestran botones de acciones futuras antes de su entrega.
- Tests de componentes/pantallas preguntan por rol/nombre accesible/texto, nunca clase CSS/estado privado. Pantalla con router real createMemoryRouter y árbol de app; QueryClient nuevo por test, providers y sesión reales. Red interceptada por MSW en borde HTTP con onUnhandledRequest:error. Se sustituyen **solo red y reloj donde corresponda**, no hooks/queryClient/router/RHF/Zod/Radix/formatos/terminología.
- Fixtures sintéticas tipadas por generated/004 y contratos 001–003; sesiones reales de matriz. Variantes: dos tenants, ambos roles, etiquetas Proyecto→Obra y Cliente→Comitente, etapas con nombres engañosos (nombre Ganado con tipo open), cliente archivado/rol retirado, proyecto abierto/cerrado/archivado, capacidades false/parciales/completas y textos máximos sin espacios. No datos reales ni canarios en artefactos compartidos.
- Respuestas retenidas con gate() y finally que libera; no delay infinite. Debounce con timers falsos/userEvent advanceTimers; no sleeps reales para “esperar que pase”. Pruebas de race verifican orden observable HTTP y valor final/aviso, no estructura interna de caché como único resultado.
- Red falla por comportamiento faltante, no setup roto. Green pasa todos los casos y estados de ui.md §14 de esa superficie. Refactor conserva verde y no incorpora dependencias. Toda fase entrega su teclado, foco, carga/vacío/error y 320 px, F6 no los construye desde cero.
- Archivos previstos: ProjectsPage/ProjectNewPage/ProjectPage/ProjectEditPage.test.tsx, ProjectStage/ProjectHistory/ProjectNotes/ProjectAttachments/ProjectArchive/ProjectSchedule/ProjectCommercial/ProjectCosts.test.tsx, api.test.tsx, schemas/labels.test.ts. E2E projects-operation/projects-archive/projects-accessibility/projects-finance.spec.ts; cada spec declara cuántos registros e invitaciones gasta de la ráfaga por IP, y si no entra en un grupo de CI va en uno propio tras reiniciar el servidor. No nombres por fase, tarea o id de caso.
- Reutilizar abriendo lo indicado por ui.md §0; extracciones compatibles a api/ para lecturas compartidas, sin importar features hermanas ni copiar queries. Conservar pruebas anteriores 002/003 y prohibiciones de consola/storage/URL.

### Comandos reales y checkpoints

| Comando | Cuándo / alcance |
|---|---|
| `npm run gen:api` en web | F1 y cada cambio aprobado de contrato, nunca editar generated a mano |
| `npm run lint` | ESLint, Prettier y check-generated |
| `npm run typecheck` | tsc -b |
| `npm test` | Vitest/Testing Library/MSW/type tests |
| `npm run build` | Build y reporte gzip |
| `npm run check` en web | Checkpoint frontend de **cada fase**; incluye anteriores |
| `make check` desde raíz | Checkpoint obligatorio del flujo, backend real/Docker; no reemplazar por lint |
| `npm run e2e -- projects-operation.spec.ts` en web | Humo/flujo operativo contra binario HTTPS y servicios reales al entregar slice y ampliar funcionalidades |
| `npm run e2e -- projects-archive.spec.ts` en web | F5: archivo/restauración y regresión de UI de 002/003 contra el binario real. Con el servidor recién reiniciado (`node scripts/manage-e2e-server.mjs restart`) si antes corrió otro grupo: la ráfaga de registro por IP es 5 |
| `npm run e2e -- projects-accessibility.spec.ts` | F6 y regresión de superficies dependientes |
| `npm run e2e -- projects-finance.spec.ts` | F7–F9 con 006/007 reales y 005/010 solo al estar aprobados/instalados |
| `npx playwright test --project=webkit` | Verificación previa a liberar; navegador ya disponible, no instalar por reflejo |
| `git diff --check` | Todos los cambios; no sustituye checks funcionales |

`make web-check`/`make check-all` incluyen npm ci según Makefile. El checkpoint puede expresarse con `make check` + `npm run check` sobre dependencias existentes; ninguna tarea autoriza instalaciones ajenas a su fase. No afirmar éxito si falta Docker/certificados/navegador; registrar impedimento y dejar checkpoint pendiente. F605 es solo documentación: no ejecuta suites, compilaciones, generación de tipos ni instalaciones; el reporte distingue sus validaciones documentales de la evidencia histórica anterior.

### Dependencias y momentos de activación

| Fase frontend | Para merge necesita en main | Prueba independiente / limitación |
|---|---|---|
| F1 | 001–003 implementados; 004 backend fase 1 y contrato resoluble | Lista/alta/ficha normal real con capacidades financieras false |
| F2 | F1 y backend fase 2; guardas aprobadas 002/003 integradas | Tablero/edición/etapa/historias/relación cliente sin 005 |
| F3 | F2 y backend fase 3 | Nota append-only y autor real |
| F4 | F3 y backend fase 4, S3 privado/límites del entorno | Subida/descarga/retiro reales; sin miniaturas |
| F5 | F4 y backend fase 5 | Archivo/restauración, reglas de cliente e identidad |
| F6 | F1–F5 y backend fase 6 cerrado | Verificación operativa, no aceptación financiera |
| F7 | F6, backend fase 7 y libro de 007 con dependencias 006 aprobadas/implementadas | ongoing real, resumen/cobros/ajustes; approved_quote espera aprobación 005 |
| F8 | F7 y backend fase 8 | Plan/versiones real sobre ongoing; aprobación 005 no se acredita aquí |
| F9 | F8 y backend fase 9/fuentes 006–007 completas | Costos/margen/SC-002; 005 y rechazos 010 solo al activar sus integraciones reales |

Se puede preparar TDD con MSW según contrato antes de backend, pero no mergear ni cerrar prueba independiente con rutas inexistentes. Una capacidad global ongoing no existe: H-F4 se confirma con entrega real y manejo de POST 409; no se inventa probe. Casos precisos de H-F1/H-F2 mantienen fallback contractual hasta eventual cambio aprobado.

### Fase F1 — Primer slice operativo: lista, alta y ficha normal

**Objetivo**: ambos roles crean un trabajo numerado y lo encuentran/consultan contra API real, sin finanzas. Integración de contrato y extracciones mínimas se usan inmediatamente. En esta fase la presentación es Lista; Tablero/selector de vistas se agrega en F2, donde aplica la decisión P-F1 A aprobada. Filtros del contrato ya funcionan en la lista.
**Prueba independiente**: entrar desde navegación, elegir cliente activo, crear nombre/moneda/entrega, recibir número y ficha, buscar y volver conservando término. Otra empresa no ve ese recurso. No hay dinero ficticio.

- [x] **T-004-F101 [T] — Contrato y lecturas compartidas dentro del slice.** · US-1.1/1.4/1.6, FR-001/007/008/012/014, ADR-014/018/030/033, ui.md §0/6/10/12, INV-F1/2/7/11.

  **Red**:

  | Interacción / caso | Resultado observable esperado |
  |---|---|
  | Tipos 001–004, rutas repetidas y Money/Currency/Problem | paths disjuntos; alias de DTO provienen del canónico; un campo inexistente no compila |
  | Usar selector desde alta y agenda desde 003 | Misma lectura/claves/deduplicación, sin dos pedidos paralelos por misma combinación |
  | Compartir lectura stages con 002 | Configuración sigue con su cola/clave/confirmación; projects no importa feature hermana |
  | Sesión admin/operator y capability false | Núcleo visible; costos/margen no solicitados; aviso Todavía no disponible sin números |
  | Nombres Obra/Comitente y plural largo | Títulos/nav/estados/labels usan género y nombre configurado; barra cabe a 320 px con objetivos 44×44 y espacio real |
  | Client/server split | ESLint/fronteras siguen vigentes; componente compartido por props, sin hook de servidor copiado a store |

  **Green**: entrada 004 en generación y check-generated; api/projects.ts/parties.ts/stages.ts extraídos con imports compatibles, sin duplicación; alias/contextos de error/rutas y cuarto destino en shell usados por pantallas de F1. No cambio a políticas Accepted. **Refactor**: extraer solo lecturas realmente compartidas, reexport compatible si hace falta; evitar facades genéricas o un selector para todos los dominios.

- [x] **T-004-F102 [T] — Lista, filtros, búsquedas y selector de cliente.** · US-1.4/1.5/1.6, FR-007/012/014, SC-003, ADR-033, INV-F1/3/9/11, NFR-F2/6/7/8.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Entrar / primera carga / 200 items | Skeleton y anuncio; lista ordenada con número/nombre/cliente/entrega/etapa/moneda sin importe |
  | 200 sin items, con/sin filtros | Vacío con Nuevo o Limpiar filtros; archivados opcional sin inventar count |
  | 500/red inicial, 503 refetch y fallo Ver más | Reintentar propio, datos previos cuando existían, filtros intactos; no vacío falso |
  | Escribir q y esperar 299/300 ms, Enter/blur y navegar | useDebouncedValue/historial reales; pedido por término asentado; URL SPA jamás q/nombre/dirección |
  | Respuesta de término viejo llega después del nuevo | Solo combinación nueva se considera vigente; placeholder claramente actualizando, sin acciones de cambio |
  | Cliente/etapa/status/archived/overdue combinados, inválidos URL | Intersección enviada exacta; inválidos normalizados sin mandar query rota; defaults omitidos |
  | Ver más, página duplicada por offset, has_more true/false | Deduplicar por id; offset por páginas recibidas; no total inventado |
  | Ver más sin nuevas filas y sin más / con más; usuario mueve foco mientras carga | h2 Resultados / botón conservado, anuncio correcto; nunca robar foco movido |
  | Atrás desde ficha / otra pestaña por Link | Búsqueda/filtros/páginas recuperados según caché; enlace nuevo sin texto personal |
  | Selector de cliente: inicial/loading/empty/error/success/refetch | Solo customer activo no archivado; contacto permitido para distinguir; elegir no usa resultados placeholder |
  | Más clientes, Cargar en Agenda otra pestaña, volver y actualizar | Formulario de proyecto intacto; sin nombre/email en URL ni import de feature parties |
  | Teclado búsqueda/filtros/selector/Ver más, 320 px y texto largo | Orden lógico, labels/avisos anunciados, sin scroll horizontal; focus fallback del reintento |

  **Green**: ProjectsPage en Lista y C-17 con la matriz completa, hook de historial/debounce existentes, páginas 20 y selección autorizada. Cliente preseleccionado se relee por id; no texto suelto como referencia. **Refactor**: reusar deduplicación/patrón de lista sin copiar teléfonos/roles privados; aplanado estable si lo justifica perfil, sin memo por reflejo.

- [x] **T-004-F103 [T] — Alta normal y ficha mínima con respuesta confirmada.** · US-1.1/1.2/1.6, FR-001/008/012/013, SC-003, INV-F5/6/10/15/16, ui.md §14.2/14.3/17.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Nuevo, alta con cliente/moneda/nombre y opcionales | Foco declarado nombre o cliente; etapa informativa no editable; un POST, 201 siembra ficha y replace |
  | Nombre 0/1/120/121 y whitespace; dirección 300/301; descripción 2.000/2.001 code points | Validación/error accesible, sin contar UTF-16 como caracteres de negocio |
  | Fecha pasada/hoy/null y moneda base ARS/USD | Permitida fecha pasada, moneda explícita; no importe ni deuda creados por UI |
  | Referencia archivada/rol retirado/ajena o 422 por campo | Rechazo sin pérdida de borrador; no revela tenant/roles; resumen enlazado si múltiple |
  | Guardando y doble click/Enter | Solo un request_id/payload congelado; feedback, controles bloqueados |
  | Respuesta perdida después de confirmación y Reintentar mismo envío | Mismo request/cuerpo, mismo proyecto/número; no nueva alta implícita |
  | Error inicial de ficha/refetch/404/403 | Estado local correcto, Sin permiso tras /me actual, 404 neutro y salida a lista, último dato marcado en refetch |
  | 401 durante POST o lectura y respuesta vieja posterior | Salida central sin guard de dirty que la frene; nada de caché/File/borrador visible en otra sesión |
  | Atrás/cancelar/salir/recargar con dirty | Guard existente, sin storage de borrador; guardar no regresa a formulario enviado |
  | Capabilities false y Project sin importes | Avisos correctos, cero requests financieros, no ARS 0,00 falso |

  **Green**: S-25 y S-26 Datos completos con nombres/género, fecha/calendario, placeholders nulos y errores §13; useInitialFocus solo declara y RootLayout aplica. Sembrar ProjectResult, invalidar listas; no crear headers/cookies/tokens propios. **Refactor**: separar contenedor y ProjectForm, mantener firma por props y no resetear RHF por refetch.

**Checkpoint F1**: npm run check + make check + git diff --check, prueba independiente con API 004 fase 1 y humo projects-operation real, revisión code-reviewer. Foco/320 px/error no pendientes para F6. No se implementan acciones backend de fase 2 aún ausentes.

### Fase F2 — Tablero, edición, etapas, historias y relación con cliente

**Objetivo**: seguimiento operativo completo por etapas y corrección permitida, con historia de moneda y ficha de cliente enlazada.
**Prueba independiente**: tablero por etapas, buscar desde Lista, editar entrega/dirección, cambiar/reabrir etapa y consultar historia; cambiar moneda con motivo, consultar evento y volver a S-22 con lista filtrada. Sin 005 no se simulan enviados.

- [x] **T-004-F201 [T] — Tablero paginado y tarjeta adaptable.** · US-1.4/1.5, FR-007, DD-F4/5/12/13, INV-F3/9/11, P-F1/P-F2/P-F3 A aprobadas el 2026-12-10.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Activar Tablero, etapas reales reordenadas/renombradas | Columnas por posición/id, no por nombre; 1 query por etapa solicitada con todos los filtros |
  | Primeras 3 visibles / resto sin pedir; Cargar etapa | Solo se consultan solicitadas; no carga total ni count=0 de columna idle |
  | Columna loading/empty/error/success/refetch y fallo siguiente página | Estados independientes, otras columnas usables, mensajes completos y misma deduplicación |
  | view explícito List/Board, stage_id filtro, status closed/overdue | Mismo filtro y fuente; no agrupación local de una página global |
  | Todas en escritorio → estrechar → elegir etapa móvil → ensanchar | URL/filtros compartidos intactos; mobileStageId solo presentación, vuelven todas las columnas originales |
  | Etapa móvil retirada/reordenada al refetch | Fallback a activa válida con anuncio; no manda id retirado por herencia de posición |
  | Ver dirección por mouse/teclado; texto 300 sin espacios | Disclosure con nombre/estado, no card-botón anidada; nombre completo accesible |
  | Ver más al final/0 nuevas/error, foco ya movido | INV-F9 por columna y nombre contextual en LiveRegion |
  | Barra de 4 destinos/labels largos en 320 px, zoom 200 % | Objetivos 44×44 separados 8 px, contenido/foco no ocultos por altura real; sin scroll horizontal |

  **Green**: S-24 con variante de ancho local, tablero sin drag/scroll horizontal obligatorio; Lista se conserva. **Refactor**: no implementar otra máquina de páginas global; query key sin view, con stage_id y filtros completos; no contaminar ancho de 001–003.

- [x] **T-004-F202 [T] — Edición y corrección de identidad con concurrencia.** · US-1.2/1.9/1.10, FR-001/013/016, ADR-034, INV-F4/5/6/12/16, DD-F7/8/9/10.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Abrir S-27 loading/404/403/refetch/success; modificar/cancelar | H1 de llegada, formulario completo; dirty protegido y no sobrescrito por refetch |
  | Guardar sin cambios / limpiar dirección/fecha/descripción | Sin PATCH / null solo opcionales modificados; ausente conserva |
  | Cambiar cliente/moneda con historia incompleta u origin normal | Se ofrece con ayuda; no inferir permiso preventivo; servidor 409 conserva borrador |
  | Cambio efectivo moneda sin/con motivo, volver a original | Error requerido / confirmación informada y PATCH único; motivo omitido si no cambia |
  | Cancelar confirmación/confirmar; 422 por motivo | Foco a Moneda o error asociado, texto intacto, no modal anidado |
  | PATCH 200 warnings draft/sent | Ficha replace, avisos persistentes sin inventar números ni rutas de 005; currency-history invalidada |
  | 409 genérico, actualizar datos, hay edición remota | Texto neutro, no causa inventada; comparación/descartar explícitos; nunca auto-merge ni retry mutación |
  | Dos escrituras mismo proyecto con gate y misma revisión; otro proyecto | Segunda no sale hasta primera respuesta; luego conserva revisión obsoleta y puede 409; distinto proyecto no bloqueado globalmente |
  | GET viejo termina después de PATCH 200 más reciente | Ficha conserva revisión/valor confirmado; no resucita dato anterior |
  | Timeout sin request_id de PATCH | Releer para conocer estado, no inventar request_id ni reenviar automáticamente |

  **Green**: S-27, ProjectChanges tipado, cola compartida por proyecto, guards de dirty y errores; respuesta completa actualiza caché/invalida exactamente §11.3. **Refactor**: una función de invalidación por efecto, sin mutar revisión capturada; no relajar reglas de money ni crear flags can_change ficticios.

- [x] **T-004-F203 [T] — Cambio de etapa, historias y proyectos en S-22.** · US-1.3/1.7/1.8/1.9/1.10, US-2.7, FR-002/014/016, ADR-034/035, INV-F4/8/9/12, P-F4 A aprobada el 2026-12-10.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Abrir diálogo, lista etapas loading/error/no confirmada/success | Solo destinos activos; bloqueo explicado y Reintentar dentro; cancel/Esc funcionan antes de enviar |
  | Seleccionar etapa actual / distinta / renombrada de tipo open | No-op sin request ni toast falso / PUT con revisión / tipo de API decide cierre |
  | Cerrar ganado/perdido con saldo conocido positivo/negativo/cero o no disponible | Aviso dentro de “Cambiar etapa”, antes de guardar, según P-F4 A aprobada; no bloquea deuda ni llama anulación/caja; warnings servidor en ficha |
  | Reabrir con cliente activo/inactivo y 409 genérico | Precondición conocida explica, servidor autoridad; no restaura cliente automáticamente ni etiqueta otra causa |
  | StageMove junto a PATCH en cola (únicos comandos entregados en F2) | Misma serialización, revisión no remendada; controles bloqueados con foco seguro |
  | Cambiar etapa desde tarjeta y desaparecer la fila de la columna | Al confirmar, foco al h2 de columna origen; si no existe, h2 Resultados. No depender de que el trigger siga conectado; si el usuario movió foco fuera no se lo roba |
  | Histórico inicial/etapa renombrada, usuario desactivado, moneda sin eventos y eventos con motivo | Snapshots/autor/fecha preservados; moneda anterior/nueva literal sin conversión |
  | Historias idle/loading/empty/error/refetch/páginas | Dos listados separados, errores locales, orden/paginación canónicos, Ver más con foco por lista |
  | S-22 cliente activo/archivado/rol retirado y proyectos 20+ | Mismo GET projects filtrado; sin saldo/costo agregado a Party; alta solo si activo |
  | Ver todos/Nuevo desde S-22 | UUID en URL, selección releída; ningún nombre en URL ni import entre features |

  **Green**: C-21/C-22, navegación de secciones y S-22 con lecturas compartidas; fallback de foco al quitar disparador de columna o restaurar aviso. **Refactor**: compartir primitives con 002, no StageMove de orden de configuración; historia no mezcla páginas para inventar timeline.

**Checkpoint F2**: npm run check + make check + git diff --check y operación real sobre backend fase 2; regresión automatizada de 002 etapas/003 agenda/ficha/permisos/extracciones; E2E operativo ampliado; code-reviewer. Cliente fijo/cambio moneda con enviados se verifica realmente al integrar 005, no con ausencia del módulo.

### Fase F3 — Notas inmutables y revisión después de respuesta parcial

**Objetivo**: bitácora compartida con autor/fecha sin editar/borrar y recuperación segura de envío.
**Prueba independiente**: agregar nota a abierto y cerrado, verla como otro rol, volver al proyecto y consultar paginación. Archivado se ensaya con fixture hasta backend fase 5 real, luego regresión F5.

- [x] **T-004-F301 [T] — Compositor y lectura de notas.** · US-6.1/6.5, FR-006/013, P-5, INV-F4/5/6/8/9/15, ui.md §14.5.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Seleccionar Notas idle/loading/empty/success/error/refetch y Ver más falla | Mensajes/sección independientes, texto de compositor intacto, orden más reciente primero |
  | Nota 0/1/2.000/2.001 code points, solo blancos, texto HTML | Validación y escape literal; no HTML ni botones Editar/Borrar |
  | Agregar a proyecto abierto/cerrado/archivado | Permitido en primeros dos; último consulta sin compositor habilitado |
  | Doble click/Enter, respuesta perdida y mismo envío | Solo un intento activo; request_id/cuerpo iguales al reintentar, una nota confirmada |
  | NoteResult project_revision sin Project; GET viejo y fallo de sincronización | No inventar Project/revisión parcial; “se guardó pero no pudimos actualizar”, bloquea otra escritura con revisión hasta lectura confirmada |
  | 409/422/red/401 y cancelar navegación dirty | Borrador conservado o salida central; no retry automático al reconectar; resumen/foco correctos |
  | Autor desactivado, texto largo, 320 px, teclado/lector | Nombre/fecha preservados, saltos y wrapping; foco al textarea tras éxito y anuncio único |
  | Nota en cola detrás de etapa/PATCH (archivo se incorpora en F4) | No envía antes del comando previo; después todos invalidan el recurso correcto sin respuesta vieja que pise |

  **Green**: C-23 y hooks reales MSW, integración de revisión parcial y primer evento confirmado sin duplicación. **Refactor**: centralizar estado de intento congelado solo si ya tiene dos consumidores reales; no store ni cola persistente.

**Checkpoint F3**: npm run check + make check + git diff --check; E2E nota/ambos roles contra backend fase 3; code-reviewer. Formato de nota append-only visible, sin pruebas que inspeccionen nombre de useState.

### Fase F4 — Adjuntos privados, descarga y retiro

**Objetivo**: original privado con validación útil, resultado incierto recuperable y retirada sin fuga de acceso.
**Prueba independiente**: subir JPEG/PNG/PDF desde selector, descargar bytes con sesión, retirar como autor/admin y comprobar que otro Operador no lo retira ni otro tenant lo descarga.

- [x] **T-004-F401 [T] — Selección/subida/listado y resultado incierto.** · US-6.2/6.3/6.5/6.6, FR-006/012/013, SC-004, ADR-036, INV-F4/5/6/14/15, NFR-F11.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | idle/loading/empty/success/error/refetch/Ver más | Estados locales, metadata sin nombre original/S3/digest; cero descargas automáticas por fila |
  | Selector nativo JPEG/PNG/PDF, cámara cuando existe | Un archivo por request; no capture forzado que quite galería; ayuda original/ubicación/audiencia visible |
  | Bytes 0/límite exacto/exceso y tipo declarado; dimensiones rechazadas por backend | Ayuda inmediata por bytes; 413/415/422 apropiados, servidor decide firma/dimensiones |
  | Archivo permitido y multipart capturado | Solo file/request_id, boundary del navegador; sin canvas/compresión/saneamiento ni campos inventados |
  | Subiendo / doble click / cancelar / red perdida tras commit | Progreso indeterminado, un intento, cancelación no promete rollback; conserva File/id/payload para mismo envío |
  | Reintento idéntico vs cambiar archivo en incierto | Mismo resultado sin duplicado; no nuevo comando silencioso con contenido distinto |
  | Subida/retiro de archivo en cola con PATCH/StageMove/Nota ya entregados | Segundo comando espera la respuesta anterior, sin scope distinto ni revisión inventada; se prueban pares en ambos órdenes |
  | 201 AttachmentResult y fallo de GET de revisión | Archivo confirmado, aviso de sincronización, no segunda subida para “arreglar” lectura |
  | 409 archivado y 401 con respuesta tardía | Consulta/aviso coherente, salida central descarta File/blob/estado y no semilla a otra sesión |
  | Teclado/320 px, mensaje de error y éxito | Labels/ayuda legibles, selector como foco de retorno y anuncio contextual |

  **Green**: C-24 con carga cancelable y hooks reales, sin cuota comercial/timeouts/porcentaje inventados. **Refactor**: aislar intento de File y liberar referencias; no reutilizar pipeline de logo que cambia bytes.

- [x] **T-004-F402 [T] — Descarga autenticada, retiro y limpieza administrativa.** · US-6.4/6.6, US-7.2, FR-006/012, SC-004, INV-F9/14/15, ui.md §14.6.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Abrir imagen/PDF y verificar bytes en navegador | Lectura explícita misma API autenticada, PDF descarga con nombre generado, imagen abrible; sin iframe ni URL pública |
  | 401/403/404/503 contenido | Manejo central/aviso local, no abrir Problem como archivo; mantiene ficha usable |
  | Descarga anterior al retiro vs pedido posterior | Se admite terminar la primera según contrato; siguiente acceso rechazado incluso con ETag coincidente |
  | can_remove true/false como admin/autor/otro operador | Solo acciones autorizadas; confirmar no revela roles ni cambia autorización real |
  | DELETE 204, 403, 404; último/primero/medio archivo | Enlace quitado solo confirmado o tras no disponibilidad; foco siguiente/anterior/h2 y aviso sin body accidental |
  | Autor retira de archivado | Permitido, sin restaurar proyecto para hacerlo |
  | Mostrar retirados con/sin settings.manage | Solo admin envía include_removed; retirado nunca tiene link a contenido |
  | Reintentar limpieza 204 con cleanup_pending true después | No mensaje “borrado físico confirmado”; releer metadata y mostrar pendiente; request mismo attachmentId |
  | Object URL al abrir/cerrar/reemplazar/salir y sesión expirada | Revocación sin romper descarga viva; cero bytes guardados en caché/store/SW; respuesta tardía no publica archivo a otra sesión |
  | Pestaña bloqueada/descarga en Safari real | Alternativa explícita y resultado manual documentado; no declarar válido por jsdom |

  **Green**: api/projectAttachments.ts normaliza errores antes de generar Blob; controles, confirmación/foco y vista administrativa; E2E real de contenido privado y 304. **Refactor**: un dueño del ciclo de vida de cada Object URL, sin descargar al render ni guardar blobs en QueryCache.

**Checkpoint F4**: npm run check + make check + git diff --check; E2E archivos contra S3 real y backend fase 4, con archivo del límite/excedido y canarios seguros; D-3 backend/hosting aplicado o pendiente explícito, code-reviewer. No instalar visor/SDK/compresor ni introducir thumbs.

### Fase F5 — Archivo/restauración y cierre del comportamiento operativo

**Objetivo**: retirar de listas preservando consulta/historia, restaurar con referencias activas y aplicar solo lectura coherente.
**Prueba independiente**: archivar abierto y cerrado con notas/archivos, volver a lista, incluir/solo archivados, consultar historia/retirar archivo y restaurar manteniendo número/etapa.

- [x] **T-004-F501 [T] — Archivo, restauración y guardas operativas.** · US-7.1 a 7.3, US-1.6/1.9/1.10, FR-011/013/016, ADR-034, INV-F4/8/9/16.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Archivar desde el botón de la ficha (separado de Editar/Cambiar etapa), cancelar/confirmar y pending | ConfirmDialog correcto; PUT archive **con cuerpo** expected_revision; no motivo inventado, no caja/anulación; una escritura en cola |
  | 200 ProjectResult, abierto/cerrado/con saldo conocido o no disponible | Ficha conserva datos y etapa; aviso archivado recibe foco; sin campos editables ni nuevos contenidos |
  | Lista exclude/include/only y S-22 | Se invalidan todas las combinaciones, archivo sale/entra donde corresponde; no pérdida de ficha |
  | Restaurar cliente activo/archivado/rol retirado y etapa actual | DELETE archive **con cuerpo** expected_revision; servidor precondición, no restauración automática del tercero. Con cliente conocido inactivo “Restaurar” sigue disponible y lo describe la explicación de §14.7, distinta para archivado y para rol retirado (con ambos, la de archivado), con “Ver en Agenda”; el 409 usa el texto neutro y relee. Con ambas terminologías y ambos géneros (INV-F11) |
  | 409 genérico/restauración inicial anulada sin flag exacto | Mensaje neutro/releer, no causa inventada ni botón borrar; no reintento automático |
  | 403 acción/401/404/red incierta | 403: “No tenés permiso para hacer esto.” con foco y esa acción ya no se ofrece en la ficha abierta; 401: salida central; 404: la ficha deja de mostrar la caché en el acto y, con la relectura, “No encontramos {este proyecto}.”, también si la relectura falla (entonces el error de carga, nunca el nombre en caché); red/5xx: incierto, revisar estado antes de enviar otra acción |
  | Archivar/restaurar repetido/no-op; cola con todas las escrituras | Nada duplicado en interfaz; no enviar control ya alcanzado conocido; mismas claves/scope, segundo pedido espera |
  | Archivado: editar/etapa/nota/subir/plan/ajuste vs retirar archivo | Prohibidas las primeras, retiro permitido; consulta de historias/versiones no bloqueada |
  | Cambiar moneda en corrección temprana con errores/warnings; integración sin 005 | Conserva motivo/evento, no conversión ni enviado ficticio; casos con enviados esperan 005 real |
  | Teclado, trigger desaparece, restaurar devuelve nuevas acciones | Archivar: foco al aviso de archivado; restaurar: foco a “Archivar” (patrón 002/003); toast de §14.7 tras cada 200 que cambia el estado y ninguno en no-op o rechazo; nunca foco a un elemento desmontado |
  | Regresión de UI de 002 (StageUsage) y 003 (RoleUsage) | StagesPage.test.tsx: eliminar o cambiar el tipo de una etapa con 409 muestra la fila “409 etapa en uso” de §13.1. PartyRoles.test.tsx: quitar el rol de {cliente} con 409 muestra la fila “409 quitar rol de {cliente}”, con ambas terminologías; quitar otro rol con 409 conserva “No se puede quitar el único rol.” |

  **Green**: C-25 y política de solo consulta en todos los módulos operativos, actualización/invalidation de §11.3. **Refactor**: evitar condiciones divergentes por cada botón; compartir predicados derivados sin convertirlos en seguridad; no editar diseño de 003 para copiar sus reglas diferentes sobre archivados.

**Verificación por fila de F501 (2026-12-15)**: código en `features/projects/useProjectArchive.ts`, `archive.ts`, `api.ts`, `ProjectPage.tsx` y `components/ProjectArchiveActions.tsx` bajo `web/src/`. Las referencias siguientes son pruebas existentes leídas, con CI histórico #135 y regresión #136/#137; no pruebas ejecutadas por F605.

| Fila Red | Evidencia / resultado |
|---|---|
| Botón separado, cancelar/confirmar/pending y PUT con revisión | `ProjectArchive.test.tsx`: cancelar/Esc/teclado, cuerpo exacto, doble clic y controles pendientes; `projects-archive.spec.ts` primer recorrido real |
| 200 abierto/cerrado, saldo conocido/no disponible | `ProjectArchive.test.tsx`: conserva identidad/etapa, foco al aviso y cero consultas financieras en ambos casos de saldo |
| exclude/include/only y S-22 | `ProjectArchive.test.tsx`: invalida todas las claves/filtro de cliente y navega lista→archivo→ficha; E2E verifica desaparición y solo archivados |
| Restauración cliente activo/archivado/rol retirado | `ProjectArchive.test.tsx`: DELETE con revisión, ayudas y géneros; `projects-archive.spec.ts` rechazos reales y vuelta a Agenda sin restauración automática |
| 409 neutro, incluida apertura anulada sin flag | `ProjectArchive.test.tsx` cubre el rechazo genérico sin diagnosticar anulación ni reenviar. La anulación inicial **real** sigue pendiente de F7/007; no se acredita con este sustituto |
| 403/401/404 y resultado incierto | `ProjectArchive.test.tsx`: retira acción 403, salida central 401, descarta caché ante 404 incluso si falla relectura; red/500 exige revisar sin reenvío |
| No-op y cola | `archive.test.ts`, `ProjectArchive.test.tsx` y `api.test.tsx`: no-op sin toast/comando, cola común y revisión capturada tras/antes de otras escrituras |
| Solo consulta y retiro permitido | `ProjectArchive.test.tsx` y `projects-archive.spec.ts`: historias/notas existentes y retiro reales, sin alta de contenido; plan/ajuste permanecen sin habilitar hasta F7/F8 |
| Moneda temprana, errores/warnings y ausencia 005 | `ProjectEditPage.test.tsx`, `ProjectHistory.test.tsx` y `projects-operation.spec.ts`: motivo, confirmación, error, evento y warnings sin conversión. Enviados reales continúan esperando 005 |
| Teclado/foco/toasts | `ProjectArchive.test.tsx` y `projects-accessibility.spec.ts`: aviso tras archivar, Archivar tras restaurar, retorno conectado y toast solo tras cambio confirmado |
| StageUsage / RoleUsage 002/003 | `StagesPage.test.tsx`, `PartyRoles.test.tsx` y segundo E2E `projects-archive.spec.ts`: textos 409 y guardas reales; la lista API de abajo sigue siendo su referencia |

**Estado del checkpoint F5**: alcance operativo acreditado por #135 y regresiones Chromium posteriores; no activa 005 ni cierra el escenario financiero de apertura anulada. La verificación WebKit/dispositivo real pendiente se mantiene en F6.

**Checkpoint F5**: npm run check + make check + git diff --check; E2E `npm run e2e -- projects-archive.spec.ts` contra el binario real, con el servidor recién reiniciado (en CI, grupo `projects-archive`): archivar/restaurar, retirar desde archivado, restauración rechazada con cliente archivado y con rol retirado, y el tramo de regresión de abajo; code-reviewer. No declarar aprobada 005 por probar ausencia de vínculos.

**Regresión 002 StageUsage / 003 RoleUsage**:

- **API**: no se escriben tests nuevos; los que existen corren en make check. StageUsage: `TestStageInUseIsNotRetiredNorRetyped`, `TestStageEditsThatKeepProjectsWhereTheyAreDoNotAskTheGuard`, `TestStageGuardIsAskedUnderThePipelineLock`, `TestStageGuardFailureChangesNothing` (internal/settings/stage_usage_integration_test.go); `TestCurrentStageCannotBeRetiredOrChangeType` (proyecto archivado incluido), `TestStageInUseCanBeRenamedRecoloredAndReordered`, `TestStageThatOnlyHasHistoryCanBeRetired`, `TestStageGuardOnlyLooksAtItsOwnCompany`, `TestRetiringAStageAndPlacingProjectsIsSerial`, `TestRetiringAStageAndMovingWaitForThePipelineLock` (internal/project/reference_guards_integration_test.go). RoleUsage: `TestCustomerRoleInUseIsNotRemoved`, `TestOnlyTheCustomerRoleAsksTheProjects`, `TestRoleGuardIsAskedUnderTheRoleLock`, `TestRoleGuardFailureChangesNothing` (internal/party/role_usage_integration_test.go); `TestCustomerRoleWithUnarchivedProjectsIsNotRemoved`, `TestCustomerRoleWithOnlyArchivedProjectsCanBeRemoved`, `TestRoleGuardIsAboutTheCustomerOfTheCompany` (reference_guards); `TestArchiveFreesTheCustomerRoleAndRestoreBlocksItAgain`, `TestRestoreNeedsAnActiveCustomer` (internal/project/archive_integration_test.go). Durante el ciclo: `go test -race -tags=integration -run 'Stage(InUse|Edits|Guard|ThatOnlyHasHistory)|CurrentStageCannot|RetiringAStage|CustomerRole|RoleGuard|OnlyTheCustomerRole|ArchiveFreesTheCustomerRole|RestoreNeedsAnActiveCustomer' ./internal/settings/... ./internal/party/... ./internal/project/...`. La traducción a 409 por HTTP la ejercita el E2E.
- **UI (pantallas, MSW)**: StagesPage.test.tsx y PartyRoles.test.tsx con los textos de ui.md §13.1 (Red de F501, última fila).
- **UI (E2E real, en projects-archive.spec.ts)**: con un proyecto sin archivar en una etapa intermedia, eliminar esa etapa desde Ajustes → aviso “409 etapa en uso” y la etapa sigue; quitar el rol de {cliente} desde Agenda (el tercero también es proveedor) → aviso “409 quitar rol de {cliente}” y el rol sigue; archivar el proyecto → quitar el rol funciona y la ficha del proyecto muestra “Rol de {cliente} retirado” y la explicación de restaurar por rol.


### Fase F6 — Verificación operativa: E2E, accesibilidad, performance y documentación viva

**Objetivo**: demostrar el uso operativo con API/binario/S3 reales y dejar evidencia de límites; no declarar finanzas listas. Accesibilidad/errores ya entregados en fases anteriores se verifican, no se implementan por primera vez aquí.
**Prueba independiente**: Administrador y Operador completan el recorrido operativo desde celular, con datos/etapas configurados y otro tenant inaccesible; evidencia de SC-001 operativo separada de lo financiero.

- [x] **T-004-F601 [T] — Recorrido E2E operativo y privacidad de extremo a extremo.** · SC-003/004, SC-001 operativo, FR-001/002/006/007/008/011/012/013/014/016, INV-F1/6/8/14/15, NFR-F8/9.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Binario HTTPS con 001–004, dos tenants y ambos roles | Crear/buscar/editar/mover/nota/archivo/archivar/restaurar completa, sin mocks del API o S3 |
  | Cliente de 003 → proyecto → ficha → Agenda y atrás | Filtro/búsqueda conservados, relación correcta, ningún dato ajeno |
  | Buscar nombre/dirección canario, nota/motivo, selección de archivo, entrar/salir/recargar | URL SPA/path/query/hash y consola del navegador sin canarios; historia state según ADR-033 documentada sin volcar valores |
  | Capturar requests del Operador y datos recibidos | Cero llamadas de costos/margen/caja y cero campos/canarios sensibles en JSON permitido |
  | Storage/SW, terminar sesión y entrar con otra cuenta, respuesta demorada | Ningún dato de negocio/bytes/token almacenado ni contenido previo resucitado; Object URL revocado |
  | Sesión expira al guardar/descargar con dirty | Salida central, no confirmación que frene seguridad ni reenvío después del login |
  | Sin 005–010, Comercial/Cuotas y fila de tarjeta | Todavía no disponible, no saldo cero, no aprobación/cobro simulado |

  **Green**: projects-operation.spec.ts real y captura saneada de consola/URL/requests/descarga. D-1/D-2/D-3 se remiten a evidencia backend/hosting concreto, con componentes no existentes como no aplicable, nunca verificados por suposición. **Refactor**: helpers de preparación entre suites con datos ficticios, sin ampliar E2E de cada variación ya cubierta por MSW; no filtrar canarios al reporte.

**Verificación por fila de F601 (2026-12-16)**: el recorrido previsto se distribuyó entre `web/e2e/projects-operation.spec.ts`, `projects-journey.spec.ts` y `projects-privacy.spec.ts`, con preparación compartida en `projectsSupport.ts`. #136/#137 acreditan sus grupos Chromium reales. Lo que faltaba en ese corte, el recorrido completo como Operador, se agregó en un PR aparte con un test propio; la tarea se marca con él.

| Fila Red | Evidencia / resultado |
|---|---|
| HTTPS, dos tenants y ambos roles, recorrido completo | Cada rol tiene su test en `projects-journey.spec.ts`, con API y S3 reales y sin deducir nada de un permiso ni de un botón visible. **Administrador** (primero): crea/busca/corrige/mueve/anota/adjunta/archiva/restaura, y otra empresa no lee proyecto/nota/archivo. **Operador** (segundo): lee la nota del Administrador, abre su foto y descarga su PDF; después crea su proyecto, lo encuentra por nombre y por dirección, lo corrige, lo mueve, anota, adjunta, abre su archivo, archiva y restaura; el Administrador encuentra el resultado. De cada imagen se comprueba el tamaño que muestra la pestaña y, por separado, sus bytes pedidos a la API con la sesión del Operador, porque el navegador no entrega a la prueba el cuerpo de una respuesta leída como Blob; del PDF, los bytes descargados. `projects-operation.spec.ts` comprueba el 403 del Operador al retirar un archivo ajeno |
| Cliente→proyecto→Agenda y atrás | Tercer test de `projects-journey.spec.ts`: cliente y relación correctos, filtros/término conservados al volver |
| Canarios de búsqueda/formularios/nota/motivo/archivo | Primer test de `projects-privacy.spec.ts`: URL/consola/storage limpios, recarga y vuelta; `history.state` documenta solo claves, sin volcar valores |
| Requests y JSON del Operador | Segundo test de `projects-privacy.spec.ts`: cero rutas financieras/costos/margen/caja y cero campos/importe sensible en respuestas permitidas |
| Storage/SW, cambio de cuenta y respuesta tardía, Object URL | `storedText`/`expectNothingStored` y tercer test de privacidad: local/session storage, IndexedDB, Cache Storage, cookie de sesión fuera de JS; respuesta liberada después del cambio de cuenta; URL viva antes de logout y revocada después |
| Expiración al guardar/descargar con dirty | Tercer test de privacidad: salida central inmediata, URL viva revocada, sin guard de salida ni reenvío/relectura durante ventana observada tras login |
| Sin 005–010 ni ceros ficticios | Segundo test de privacidad: Comercial/Cuotas/Costos sin capacidad, aviso, tarjeta sin importes, sin aprobación/cobro simulado; Operador no monta Costos |

**Límite de F601**: demuestra el recorrido completo de ambos roles y la privacidad del navegador, en Chromium. No acredita WebKit ni un dispositivo real, ni el tiempo de tarea del primer usuario (F603), SC-001 financiero o SC-002. D-1/D-2 del servidor y D-3 están documentados en [operación del despliegue](../../docs/operacion-despliegue.md#proyectos-spec-004-contenido-fuera-de-los-registros-d-1-y-d-2-y-adjuntos-privados-d-3): verificación local con PostgreSQL/MinIO en contenedores, servicios/logger reales; proxy/CDN/APM, registros del proveedor, límites del proxy y alertas siguen pendientes sin entorno desplegado. Backend fase 6 y barrido ADR-037 están implementados (#132/#134), sin sustituir esa verificación del hosting.

- [x] **T-004-F602 [T] — Axe y navegación por teclado/320 px automatizada.** · NFR-F1/2/7, INV-F9/10/11/12, ui.md §18/19.

  **Red**:

  | Superficie / interacción | Esperado |
  |---|---|
  | S-24 a S-27, cada sección remota y C-17/C-21/C-25 | axe sin serious/critical y sin violaciones AA conocidas; headings/landmarks/labels coherentes |
  | Tablero/lista/selector/confirmación/Ver más/archivar/retirar | Orden completo por teclado, Esc/Cancelar donde corresponde y foco de retorno conectado |
  | Última página con filas / sin nuevas filas / error de página | Destinos y anuncios exactos de INV-F9, también por columna/historia/archivos |
  | Cambiar etapa desde tarjeta y desaparecer de columna | Foco a h2 de columna origen; si ya no está, h2 Resultados; no body ni salto si persona ya movió foco |
  | Todos estados de error/carga/vacío/refetch y 403/404 con trigger retirado | Alertas legibles/acciones accesibles, no foco perdido ni doble anuncio |
  | 320 px, zoom 200 %, nombre/dirección/nota largos, Obra/Comitente y plural largo | Sin overflow horizontal; barra reserva altura real; objetivos ≥44×44 y separación ≥8 px, input 16 px |
  | Movimiento reducido, foco cerca de barra inferior y diálogo alto | Sin contenido o foco tapado; animación no obligatoria ni trampa de scroll |

  **Green**: projects-accessibility.spec.ts sobre pantallas/diálogos con estados reales o controlados en borde cuando sea imprescindible provocar fallo; las acciones críticas se verifican además en binario real. Contrastes de pares de tokens usados documentados, no “AA” por pasar axe. **Refactor**: assertions por semántica y rectángulos de objetivos, no clases CSS; reutilizar helper de foco sin ocultar fallos de primitivas.

**Verificación por fila de F602 (2026-12-15)**: implementación automatizada de #136, 17 casos Chromium pasados en CI #136/#137. Los dos faltantes de ese corte (DD-F22 fuera de la lista y la paginación del historial de moneda) se completaron en un PR aparte, con cuatro casos más: 21 en total. La tarea se marca con ellos; lo que exige un dispositivo o lector real sigue en F603.

| Fila Red | Evidencia / resultado |
|---|---|
| S-24…S-27, secciones y C-17/C-21/C-25, axe | `projects-accessibility.spec.ts`: escaneo por ambos roles de rutas, secciones y capas; reglas WCAG 2.2 AA sin excepciones. `src/test/projectTokenContrast.test.ts`: 14 pares de texto ≥4,5:1 y 4 de borde/ring ≥3:1 desde tokens reales |
| Teclado, Esc/Cancelar y retorno | Casos de orden de lista/filtros, selector, etapa, archivo/retiro y confirmaciones; foco conectado. DD-F23 en `components/ui/textarea.tsx` y su test, con un registro único de la última entrada en `lib/inputModality.ts` |
| Ver más, filas/no nuevas/error por superficie | Casos de lista, columna, historial de **etapas**, notas y archivos; anuncios/destinos de INV-F9, retiro de última fila; `lib/useListPaging.ts` compartido. El historial de **moneda** tiene su propio caso, igual al de etapas: página que falla, últimas filas y página de filas repetidas |
| Cambio de etapa que retira tarjeta | E2E de movimiento y `ProjectStageChange.test.tsx`: h2 columna/Resultados/vacío, no body y sin recuperar foco tras salida del usuario; vacío con/sin filtros enfocable |
| Carga/vacío/error/refetch y 403/404 | E2E y tests de pantalla cubren los estados/rechazos. DD-F22 en el aviso de recarga de ficha, notas y archivos: `components/RefreshErrorAlert.tsx` entrega el foco al h1 de la ficha o al h2 de la sección, también si la lista vuelve vacía; `ProjectRefreshFocus.test.tsx` cubre teclado, clic, reintento que vuelve a fallar, foco llevado a otro control y foco en body, y un E2E por superficie lo confirma en el navegador |
| 320 px, zoom, largos/terminología y targets | E2E mide reflow a 320 px y viewport equivalente a 400 %, ambos géneros, objetivos ≥44×44/separación y campos ≥16 px, incluidos diálogos portaleados. **No acredita zoom real 200 %**: queda en F603 junto al entorno real |
| Movimiento reducido, barra y diálogo alto | E2E camina controles a 320×640 y 320×256; diálogo alto scrollable, cero animaciones activas y textarea completo visible al Tab. |

**Fuera del alcance de F602**: ensayos reales, en F603; WebKit previo a liberar no demostrado por los CI consultados. Axe/contrastes no certifican toda WCAG AA ni lector de pantalla.

- [ ] **T-004-F603 [T/manual] — Accesibilidad real y prueba de tarea en celular.** · SC-001 operativo, NFR-F1/2/7/10/12, S-F4/7.

  **Red / protocolo antes de tocar implementación**:

  | Tarea manual | Evidencia que se registra |
  |---|---|
  | Primer cliente identifica etapa/entrega de un trabajo desde celular | Tiempo desde entrada al listado hasta respuesta correcta, objetivo ≤10 s; dispositivo/browser/condición y resultado, sin datos reales en reporte |
  | VoiceOver iOS y teclado completo; TalkBack/NVDA si entorno disponible | Lectura de formulario nombrado, etapa/cierre, búsqueda y Ver más, errores/resumen, notas, archivo/retirada y avisos de capacidad |
  | Safari real, seleccionar cámara/galería/PDF y descargar, teclado y barra | Permite todas opciones, original preservado, no pérdida de foco por teclado/barra ni promesa de porcentaje |
  | 320 px/landscape/zoom, etiquetas largas/reduced motion | Lectura/operación sin scroll horizontal o foco oculto |
  | Atrás/adelante/recargar/duplicar pestaña con término sintético | Qué conserva history.state en cada navegador; no afirmar que una pestaña duplicada siempre empieza vacía |

  **Green**: cada fila verificada con resultado o limitación explícita; faltantes siguen pendientes y no se declara verificación completa. El usuario puede hacer parte manual como 002/003; se conserva tarea abierta hasta evidencia. **Refactor**: corregir solo problema demostrado, repetir la interacción afectada, sin rediseño visual fuera de aprobación.

**Estado de F603 (2026-12-15)**: **pendiente en sus cinco filas**. No hay evidencia de primer cliente ≤10 s en celular real, lectores de pantalla, Safari/cámara/galería/PDF y teclado/barra reales, landscape/zoom real ni duplicación de pestaña en los navegadores requeridos. Las pruebas Chromium emuladas y Event Timing no sustituyen estos ensayos. SC-001 operativo no se declara aceptado por el recorrido automatizado.

- [ ] **T-004-F604 [T/perf] — Presupuestos de carga/render y prueba de interacción.** · NFR-F3/4/5/6, ui.md §21, SC-001 operativo.

  **Red / protocolo reproducible**:

  | Medición | Muestra / regla fijada antes de medir |
  |---|---|
  | Gzip del build | Reportar chunks públicos/panel previos y suma de incremento operativo 004 (compartidos nuevos una vez): ≤80 KB; chunk exclusivo ≤40 KB; pisos 001 de entrada/panel conservados |
  | LCP/CLS /projects y /projects/:id | 5 calentamientos excluidos +20 muestras por ruta sobre binario HTTPS, viewport/red/CPU 4× y entorno registrados; p75 por rango cercano posición 15/20. LCP≤2,5 s y CLS≤0,1; no mezclar rutas |
  | Render lista 20 / columnas iniciales | 5 calentamientos +20 muestras por variante, datos 100/1.000 distribuidos; p75 lista≤150 ms y latencia feedback≤100 ms; columnas registradas por separado, no atribuir latencia API al render |
  | Teclear, filtrar, abrir diálogo y agregar nota en dispositivo real | INP objetivo≤200 ms; registrar herramienta/trace/entorno y limitación de muestra. Lighthouse solo no demuestra INP |
  | Ausencia de N+1 y bytes | Un request por query/página asentada/columna solicitada, nunca por tarjeta; cero contenidos de archivos descargados al montar |

  **Green**: números, entorno y protocolo guardados; si falla, diagnosticar/corregir/repetir bloque afectado. Una excepción requiere decisión del usuario; la excepción de 003 no se traslada a 004. No cambiar umbral para aprobar la muestra. **Refactor**: usar profiler para corregir re-render costoso, no virtualización/librería por consejo genérico; no repetir toda batería con cada ajuste si no hay impacto.

**Verificación por fila de F604 (2026-12-15)**: [informe y evidencia originales](evidencia/t-004-f604/README.md), corrida final `2026-12-15T15-41-33.005Z-7f2905ae`, commit medido `1d1a40e` incorporado por #137. `measurement-status.json`: completa, sin fallos/celdas ausentes, `verdict.pass:true`, dos excepciones `dialog/feedback` DD-F24, `approvesF604:false` y `physicalDevice:"pending F603"`. La tarea se conserva **abierta por su fila de dispositivo real**, aun con los bloques automatizados completos.

| Fila Red | Evidencia / resultado |
|---|---|
| Gzip | `datos/build/screen-chunks.json`: entrada 199.100/200.000 B; panel 239.155/250.000 B; incremento operativo 36.146/80.000 B contando compartidos nuevos una vez; exclusivos S-24 6.876 B, S-25 2.091 B, S-26 12.367 B, S-27 3.513 B, todos ≤40.000 B. Identidad coincide con assets servidos y binario de la corrida |
| LCP/CLS por ruta | `load.json`, cinco calentamientos +20 muestras/ruta y caché fría: /projects p75 1.367,9 ms / 0,0002586213644416498; ficha 1.364,5 ms / 0; CPU 4×, red/viewport/entorno registrados. Cumple sin mezclar rutas |
| Render lista/columnas, 100/1.000 | `render.json`: lista 135,4/146,3 ms ≤150; móvil y tres columnas escritorio con series separadas, sin gate inventado para columnas; transferencia/latencia API excluidas. Feedback no modal ≤100 ms; diálogo 187,8/178,8 ms aceptado **solo** por DD-F24 |
| Teclear/filtrar/diálogo/nota en dispositivo real | `interactions.json` sí mide en **Chromium emulado** veinte muestras/acción/dataset con Event Timing: teclear 40/40 ms, filtrar 24/24, diálogo 184/176, nota 80/80, ≤200. **Pendiente dispositivo físico/INP real** con F603; no se acredita con Lighthouse ni con ese proxy |
| Requests/N+1/contenidos | `requests.json`: 18 escenarios (nueve por dataset), colección exacta por query/página/columna, sin extras/duplicados/ausencias/errores; cero requests y bytes de contenido de archivos al montar |

**Condiciones y límites**: máquina local macOS x64, i7-1068NG7/8 hilos/16 GiB; Node v26.8.1 observado (el proyecto fija 24.22.0), Chromium 156.0.8078.4, Playwright 1.64.1 y Lighthouse 13.5.0; binario HTTPS con PostgreSQL/MinIO reales, CPU 4× y load gate `load1 ≤3` sin bypass. `medir-proyectos.mjs` lo comprueba una vez después de preparar cada dataset, antes de sus bloques; `environment.json` registra el paso del gate con 2,897 y 2,781 para 100 y 1.000 proyectos. No exige carga sostenida ≤3 durante los bloques o cada muestra: `render.json` e `interactions.json` registran máximos de `load1` de 4,53 y 4,77 durante las muestras, respectivamente. Se conservan el veredicto guardado, las cinco corridas anteriores y sus fallos, sin recalcularlos. Márgenes estrechos: lista 1.000, 3,7 ms; Event Timing diálogo 100, 16 ms; entrada pública, 900 B. DD-F24 (usuario, 2026-12-15) no acepta Event Timing >200, feedback no modal >100 ni series incompletas; no se modificó ningún umbral. El arreglo de notas entrega `ProjectNoteItem` memoizado y reutilización de formateadores por zona sin cachear datos de negocio; su evidencia Red/Green y la corrida posterior están en el informe.

- [x] **T-004-F605 — Cierre documental y trazabilidad del núcleo.** · ui.md §25/27, todas las tareas F1–F6, ADR-030/033/034/035/036.

  Actualizar estado implementado/pendiente de ui/tasks, glosario, lectura de docs/atlas si la convención del proyecto lo exige y reporte de evidencia; registrar aprobaciones P-F y decisiones manuales sin atribuirlas al agente. Confirmar backend fase 6/operación de archivos/logs con referencias de entorno. Mantener F7–F9 pendientes si no existen dependencias, SC-001 financiero/SC-002 separados. No editar spec/ADR Accepted ni agregar aprobado a 005–010. Checklist documental se verifica en diff; esta tarea reversible no necesita tests que copien texto.

**Estado de T-004-F605 (2026-12-15)**: completado documentalmente sobre `main` `c89a1db`, siguiendo el precedente `5a7e671` de 003. ui.md conserva la historia del diseño y añade estado de rutas/componentes reales, límites DD-F22/DD-F23 y evidencia; esta sección verifica cada fila antes de marcar F501 y conserva F601–F604 abiertas por sus faltantes; glosario y docs/atlas distinguen núcleo operativo de finanzas dependientes. Backend operativo, logs y adjuntos se remiten a operación-despliegue y ADR-036/037 con su entorno local y hosting pendiente. P-F1 a P-F4 A y DD-F22/23/24 siguen atribuidas al usuario, sin duplicar aprobaciones. La revisión y validación del diff documental se registran en el reporte de F605; no se afirma una nueva corrida funcional ni se cierra aceptación completa de 004.

**Checkpoint F6**: npm run check + make check + git diff --check, E2E operativo/accesibilidad Chromium y WebKit previo a liberar; F604 con números/protocolo/entorno y metas cumplidas, o excepción explícita del usuario registrada; si falta entorno o la medición no se corrió, el checkpoint sigue pendiente. F603 manual puede quedar pendiente identificada como 003, sin declarar verificación completa; code-reviewer sin hallazgos bloqueantes. El núcleo no se declara completamente verificado mientras falten pruebas manuales requeridas. SC-001 financiero y SC-002 no se cierran aquí.

**Estado del checkpoint F6 (2026-12-16): pendiente.** CI histórico acredita backend/frontend/build y grupos Chromium; F604 acredita su matriz automatizada con DD-F24. Quedan todas las filas manuales F603, la interacción de F604 en dispositivo real y evidencia WebKit previa a liberar. SC-001 operativo espera la tarea real del primer usuario; SC-001 financiero y SC-002, F7–F9 con fuentes reales. Cerrar F605 o tener Chromium verde no elimina esos requisitos.

**Evidencia WebKit previa a liberar (2026-12-17)**: el [run 50172921842](https://github.com/fdelillo/crm/actions/runs/50172921842) (`workflow_dispatch`, `browser=webkit`, commit `9b055c6`, mergeado como #149 `5a91d60`) corrió los nueve grupos E2E en WebKit de Playwright sobre Linux: 56 tests, todos pasados. Para llegar ahí, #148 adaptó los specs (service worker bloqueado en el proyecto `webkit` salvo `pwa-lifecycle`, `pressTab` para el Tab de macOS) y dos PRs corrigieron fallas de la app que la corrida mostró: #146 (el aviso que tapaba la barra inferior, en los dos navegadores, 001/DD-F37; y el foco al quitar un rol, solo en WebKit) y #149 (12 px de los campos de texto bajo la barra, solo en WebKit, por `scroll-padding-bottom`). La corrida anterior sobre `main` (#148, run 49924777805) dio 55 de 56. Con esto queda cubierto el requisito de WebKit del checkpoint. WebKit de Playwright no es Safari: Safari y el dispositivo real siguen en F603 y F604, y el checkpoint F6 sigue pendiente por ellos.

### Fase F7 — Comercial y alta en curso, con libro real (dependiente)

**Dependencias**: backend fase 7 y 007/006 según tabla; diseño/aprobación propios de esas specs. Nada de esta fase se habilita en F1–F6. approved_quote solo se ensaya cuando aprobación 005 real existe; ongoing permite aceptar el slice sin fabricar presupuesto.
**Objetivo**: monto/cobrado/saldo reales, detalle comercial autorizado y apertura sin caja; Operador solo lectura de ajustes.
**Prueba independiente**: Administrador crea ongoing, compara resumen con libro, crea/anula ajuste con motivo; Operador ve concepto/importe/fecha/autor/estado/motivo sin botones ni costos/caja; no movimiento de caja inicial.

- [ ] **T-004-F701 [T] — Resumen/cobros/ajustes y capacidades.** · US-2.1 a 2.9, FR-003/004/015, SC-001 financiero, P-1/P-6 A, ADR-029/035, INV-F7/13, ui.md §9/14.9.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Capabilities false/parciales/true por función | Sin request si false; payment_schedule false aunque finance true; adjustment_history true/adjustments false de Operador |
  | Finance loading/empty conocido none/error/refetch/success | Sin cero ficticio; none disponible permite cero real, 503 conserva snapshot marcado, 409 relee Project antes de diagnosticar ausencia |
  | Saldo positivo/cero/negativo; collected firmado, null/>100 % basis_points | Leyendas y moneda exactas, Saldo a favor con magnitud, sin recorte ni float/división decimal, sin barra engañosa |
  | Recibido/aplicado ARS/USD, anulado/compensación | Ambos importes/monedas originales, orden/páginas; nada de caja ni botón de registro de 007 inventado |
  | Ajustes 20+, anulados, autor y motivo en Operador | Campos completos P-6 A, lista loading/empty/error/refetch/success; cero recursos de costo/margen/proveedor/empleado |
  | GET viejo después de ajuste confirmado | No reemplaza nuevo snapshot; invalidación de cuotas/margen, sin calcularlos localmente |

  **Green**: C-26 lecturas y helper firmado exacto, ampliación de presentación sin relajar formatMoney no negativo existente. Pruebas de centavo negativo/MAX_SAFE/magnitudes usan formatter real; sin una segunda autoridad de saldo. **Refactor**: separar lectura comercial de permisos de escritura; no importar helpers financieros de otras features fuera de frontera.

- [ ] **T-004-F702 [T] — Crear/anular ajuste con audiencia y revisión.** · US-2.4/2.8/2.9, FR-015/013, P-6 A, INV-F4/6/13/16.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Admin crea addition/discount; operador intenta por ruta/DOM | Control ausente a operador y API rechaza; admin formulario concepto/importe positivo/fecha con moneda fija |
  | Concepto vacío/límite, importe 0/exceso/fracción/otra moneda, bonificación excesiva | Errores de campo y autoridad servidor, sin saldo/monto optimista |
  | Ayuda audiencia y motivo de anulación | Informa compartir texto completo con Operador; no promete filtrar datos automáticamente |
  | Anular con/sin movements.void, razón vacía/válida, ya anulado | Permiso separado de adjustments; VoidRequest requerido; original preservado, no Editar/Borrar |
  | Archivado, sin fuente, 409/422/503/timeout/doble envío | Error accionable sin diagnosticar causa genérica; conserva mismo request/cuerpo ante incierto, revisión sin auto-remiendo |
  | 201/200 AdjustmentResult, refetch de detail falla | Resumen confirmado, invalidaciones, revisión no inventada y aviso de sincronización |
  | Teclado, error resumen, trigger de modal y 320 px | Foco de retorno seguro y controles mínimos; sin modal anidado |

  **Green**: formularios y comandos en scope común, sin llamadas a caja ni a 007 para duplicar el ajuste coordinado. **Refactor**: no duplicar UI de anulación en dos entidades sin compartir un formulario genuino; motivos nunca logs/URL.

- [ ] **T-004-F703 [T] — Alta en curso y anulación inicial.** · US-4, FR-010/013, ADR-035, INV-F6/8/13, ui.md §14.10, H-F4.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Entrar S-28 con sesión vieja/admin/operador | usePermissionCheck real revalida; operador no accede ni crea; no flag global invented ni probe de POST |
  | Nombre/cliente/moneda, fecha efectiva hoy/pasada/futura, agreed>0 y collected 0..agreed | Validación exacta, campo de referencia opcional en otra moneda, fecha no futura |
  | Ayuda sin caja/saldo inicial general, guardar | Un POST ongoing atómico, no POST normal seguido de escritura financiera |
  | 409 capacidad ausente/estado, 422, 503, resultado incierto | Formulario/solicitud preservados, no proyecto parcial confirmado ni retry automático |
  | 201 OngoingProjectResult y anulación con motivo | Ficha y finance confirmados; anulación retorna ProjectResult archivado, no restaura automáticamente ni convierte ongoing a normal |
  | Anular con posteriores o sin permiso, no flag opening_voided | Error contextual genérico; no terminal inventado ni acciones para forzar deuda |
  | Estado idle/loading/empty no aplicable/error/success, teclado y 320 px | Matriz completa y foco declarado solo de alta, sin estilos que corten campos |

  **Green**: S-28/C-28 con request/revisión/permisos del contrato y menú habilitado solo tras entrega F7; rechazo explícito si despliegue no disponible. **Refactor**: reutilizar campos operativos/money por props, no una “modalidad” de alta normal que pueda disparar dos transacciones.

**Checkpoint F7**: npm run check + make check + E2E projects-finance con ongoing/libro reales, comparar hechos y ausencia de caja, repetir a11y de superficies nuevas; SC-001 financiero tarea≤10 s con usuario o pendiente explícito. code-reviewer y git diff --check. No se cierra con MSW ni por leer ceros de capability false; integración approved_quote queda pendiente de 005.

### Fase F8 — Plan de cobros vigente e historial de versiones (dependiente)

**Dependencias**: F7 y backend fase 8 real. No necesita aprobar presupuestos ficticios: se prueba sobre ongoing. Aprobación con plan en 005 tiene su propia tarea/checkpoint de integración real futura.
**Objetivo**: acordar/reemplazar/quitar cuotas sin tocar deuda/cobros y consultar originales preservados.
**Prueba independiente**: guardar dos cuotas por importe/porcentaje, registrar cobro real y ver cobertura; reemplazar/retirar, consultar versiones originales y verificar saldo/libro intactos.

- [ ] **T-004-F801 [T] — Vigente, versiones y editor atómico.** · US-3.1 a 3.7, FR-009, P-4, INV-F4/8/9/13/16, ui.md §14.11/17.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | No capacidad vs GET vigente 404 y historia 200 vacía/no vacía | Tres estados distintos, sin plan vigente no implica perder historia ni saldo cero |
  | Idle/loading/refetch/error/success en ambas queries | Estados separados, error de historia no derriba vigente; páginas 20 por versión, textos y foco de Ver más |
  | Vigente paid/partial/pending/overdue, vencida parcialmente cubierta y fecha hoy | Usar covered/remaining/status servidor, moneda explícita; no FIFO local ni promesa de cobro por guardar cuota |
  | Editor 1/60/61 filas; fecha/concepto; amount 0/positivo/máximo, basis_points 1/10.000/fuera y más 2 decimales | Validación y modos exclusivos, error enlazado a fila; porcentaje por texto sin float, servidor materializa/redondea y puede rechazar cero |
  | Agregar/quitar fila, empate fechas y envío congelado con error items.N | Orden conservado para empate, foco siguiente/anterior/Agregar, índice se refiere a payload del intento |
  | Suma menor/igual/mayor/desbordada; ajuste posterior | Mostrar difference del backend y warning, no exigir igualdad ni recalcular centavos de cuotas guardadas |
  | Guardar completo y 409/422/503; refetch con dirty | Un PUT, no escritura por fila ni auto-replace; plan anterior intacto y borrador conservado |
  | Reemplazar/quitar y version siguiente luego retiro | Confirmación conserva historia/no deuda, 204 solo elimina vigente; numeración y cuotas históricas del servidor, sin Reactivar ni cobertura histórica |
  | Archivado/operador y mutación de plan | Ambos leen y pueden acordar si no archivado; no confundir cuotas con financial_operations.manage |
  | 320 px/zoom/teclado/error resumen 60 filas | Tarjetas/dl legibles, no tabla ancha obligatoria ni foco oculto; no arrastre requerido |

  **Green**: C-27/S-29 completos con tipos generados, scope de proyecto, Money positivo y helper de porcentaje exacto; invalidación detail/plan/history. **Refactor**: separar versión original de vista calculada, no un tipo con covered histórico opcional que filtre datos incorrectos.

- [ ] **T-004-F802 [T/E2E] — Plan real, proyección y frontera con aprobación futura.** · US-3.2/3.3/3.4/3.5/3.7, FR-009, SC-001, ADR-035.

  **Red**:

  | Flujo | Esperado |
  |---|---|
  | ongoing real con cobrado previo, cobro/anulación posterior y plan | Cuotas cambian cobertura según backend/libro, no se crean movimientos al reemplazar/quitar |
  | Proyección con cuotas menores/mayores, sin entrega y cambio de mes local | Mostrar ProjectionItem recibidos/fallback con moneda; total no excede saldo real positivo; no reconstrucción frontend |
  | Dos editores sobre revisión vieja y fallo de guardado | Uno confirma y otro conflicto, no perdió versión anterior ni deuda |
  | 005 aún no activa aprobación | Sin endpoint/botón inventado; ningún flujo hace aprobar seguido de PUT del plan |
  | 005 aprueba cuando su propia fase existe | Requisito de integración: un único comando de 005 con plan opcional y rollback/reenvío reales; marcar pendiente aquí hasta evidencia de su spec |

  **Green**: E2E real sobre ongoing; anotación explícita de qué parte sigue dependiente de 005/010. El rechazo de cheques se ensaya solo al entregar 010 real. **Refactor**: fixtures de acuerdo y libro separados; no escribir algoritmo de cobertura para “validar” una copia idéntica del frontend.

**Checkpoint F8**: npm run check + make check + E2E financiero real de cuotas/versiones y a11y S-29/C-27, code-reviewer y git diff --check. La aprobación con cuotas 005 no se declara integrada por pasar este checkpoint ni con sustitutos de 004.

### Fase F9 — Costos, margen y aceptación financiera completa (dependiente)

**Dependencias**: F8, backend fase 9 y fuentes de costos 006/007 completas y aprobadas. 005/010 se agregan a los escenarios solo cuando estén entregadas realmente.
**Objetivo**: Administrador consulta costos/margen exactos, Operador no recibe datos, aceptación financiera y documentación final sin resultados ficticios.
**Prueba independiente**: imputar compra/cargo/gasto, pagar sin costo nuevo, consultar distintas monedas y referencia transitoria; comparar todos los valores con hechos vigentes.

- [ ] **T-004-F901 [T] — Consulta autorizada y margen transitorio.** · US-5, FR-005/012, SC-002/004, INV-F7/13/15, ui.md §14.12.

  **Red**:

  | Interacción / caso | Esperado |
  |---|---|
  | Operador visita section=costs y cualquier navegación normal | Cero requests costs/margin-query, Sin permiso local si enlace directo; no datos ocultos descargados |
  | Admin capability false/true con fuente caída | Aviso ausencia / 503 sin total parcial ni costo cero ficticio |
  | CostView loading/empty conocido/refetch/error/success y 20+ filas | Totals de servidor de todas las imputaciones por moneda; no sumar página ni pagos duplicados |
  | Margin null con monedas mixtas, cero monto y valores negativos | Texto de referencia necesaria / porcentaje no aplicable / valor firmado exacto; no proyección inventada en CostView |
  | ARS/USD referencia positiva, 0/inválido/desbordado; consultar | POST sensible con CSRF, no URL/logs/almacenamiento ni tasa persistida; errores campos conservados |
  | Referencia cambia mientras hay resultado/pedido viejo | Resultado anterior marcado/no vigente, solo referencia actual se presenta; descartar al salir y no fuga entre proyectos/sesiones |
  | Pagar/anular costo y refrescar | Fuente de hecho, totales/margen cambian por backend, no nueva fila por pago |
  | Teclado/320 px/errores/contraste | Mínimos AA y foco seguro, tablas reflow, moneda siempre presente |

  **Green**: C-29 y consulta de margen con estado efímero, mismo cliente/error handler y permisos reales; no preview/conversión local ni enlace source_id de ruta no aprobada. **Refactor**: no copiar agregados a un store ni cachear por referencia monetaria serializada globalmente.

- [ ] **T-004-F902 [T/E2E/manual/perf] — Aceptación financiera y cierre documental.** · SC-001 financiero/SC-002/SC-004, NFR-F3/5/8/12, ui.md §21/27.

  **Red / protocolo**:

  | Verificación | Evidencia requerida |
  |---|---|
  | ongoing real, monto/cobrado/saldo, ajuste/anulación, cuotas/versiones y costos de hechos | Comparación exacta con libro/costos; cero caja inicial, saldo firmado correcto, ningún costo en captura Operador |
  | Primer usuario encuentra cuánto falta cobrar desde celular | Objetivo≤10 s, resultado separado de SC operativo y entorno/dispositivo registrados |
  | Margen por moneda y referencia, pagos/anulaciones | Coincidencia exacta SC-002; no prueba con proveedor vacío |
  | approved_quote y cheques | Solo con 005/010 aprobadas/implementadas; si faltan, límite pendiente explícito sin inventar operaciones |
  | Performance/a11y de nuevas superficies | Repetir solo rutas/métricas afectadas de F604, axe/teclado/320 px y prueba manual de importe/porcentaje/referencia; no repetir operativa intacta |
  | Privacidad de referencia/motivos y sesión expirada | URL/consola/storage sin canarios; POST y hosting verificados por evidencia de su entorno |

  **Green**: suites reales, mediciones/resultados o tareas manuales pendientes identificadas. Documentación de estado y matriz de mantenimiento al día; no marcar completa 004 si falta requisito de aceptación obligatorio. **Refactor**: simplificar fixtures y reporte sin reducir cobertura ni ocultar limitaciones.

**Checkpoint F9**: npm run check + make check, E2E real/capturas de permisos/SC financiero y evidencia manual/performance afectada, code-reviewer y git diff --check. Se cierra aceptación completa solo con fuentes reales y dependencias declaradas; un endpoint 409 unavailable no cumple la tarea.

### Trazabilidad (frontend)

| Historia / criterio | Requisitos / decisiones | Tareas |
|---|---|---|
| US-1.1/1.4/1.5/1.6, SC-003 | FR-001/007/008/012/013, ADR-030/033/034, INV-F1/3 | F101–F103, F201, F601–F604 |
| US-1.2/1.9/1.10, historial moneda | FR-001/013/016, P-3, DD-F9/10, INV-F4/5/16 | F202/F203/F501; integración real enviados en 005 |
| US-1.3/1.7, US-2.7 | FR-002, P-2, DD-F14/15, INV-F8/9/12 | F203/F602/F603 |
| US-1.8, ficha de cliente | FR-014, DD-F6/16, caché compartida | F101/F102/F203/F601 |
| US-6 notas | FR-006/013, P-5, INV-F4/5/6/8 | F301/F601/F602 |
| US-6 archivos, SC-004 | FR-006/012, ADR-036, INV-F9/14/15 | F401/F402/F601/F602/F603 |
| US-7 archivo/restauración | FR-011/013, ADR-034, INV-F8/9 | F501/F601/F602 |
| US-2 resumen/cobros/ajustes, SC-001 financiero | FR-003/004/015, ADR-035, P-6 A, INV-F7/13 | F701/F702/F902 |
| US-4 apertura | FR-010/013, P-4, INV-F6/8/13 | F703/F902 |
| US-3 cuotas/versiones/proyección | FR-009, P-4, INV-F4/8/9/13/16 | F801/F802; aprobación real 005 es propia de su spec |
| US-5 costos/margen, SC-002 | FR-005/012, ADR-035, INV-F7/13 | F901/F902 |
| Accesibilidad/320 px/foco | NFR-F1/2/7/10, 003/INV-F9, 004/INV-F9/10 | Cada fase y F602/F603; nuevas superficies F7–F9 |
| Bundle/render/LCP/CLS/INP | NFR-F3/4/5/6, DD-F1/4/12 | F604, F902 solo lo afectado |
| Privacidad/sesión/archivo y revisión | FR-012/013, NFR-F8/9/11, ADR-033/036, INV-F1/6/14/15 | F103/F202/F301/F401/F402/F601/F901 |
| P-F1/P-F2/P-F3/P-F4 A aprobadas el 2026-12-10 | DD-F4/5/13/14, S-F2 y ui.md §24 | F201/F203 implementadas por #124; las aprobaciones de producto no equivalen a aceptación manual ni financiera |

Ninguna fila sustituye la evidencia de checkpoints. Los cambios de diseño se aprueban antes de implementar, se registran en ui.md y en las tareas afectadas en el mismo cambio; los ADR Accepted no se editan para acomodar código. El desarrollo mantiene el reporte externo y la documentación de operación de las rutas afectadas según el plan backend, sin atribuir cumplimiento a componentes de infraestructura no inspeccionados.
