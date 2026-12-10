# Tasks: Proyectos

**Fecha**: 2026-12-09 · **Estado**: Diseño backend aprobado por el usuario; implementación pendiente.
[Spec](spec.md) · [Plan](plan.md) · [Modelo](data-model.md) · [Contrato canónico](contracts/openapi.yaml)

## Backend

### Puerta de entrada y estado

P-1…P-6 A y precisiones de cliente/moneda/versiones, spec, plan, contrato y ADR-034…036 están aprobados el 2026-12-09. Ninguna tarea está implementada por existir este documento. Bajo P-1 A, fases 1–6 entregan núcleo operativo autónomo y rechazo explícito de capacidades monetarias; fases 7–9 **permanecen pendientes** hasta diseño, aprobación e implementación de dependencias. No cerrar SC financiero con un adaptador vacío.

Cada invocación de backend-developer implementa **una fase**, modo completo según .claude/dev-mode, una rama creada desde main y un PR. El usuario hace merge. Toda fase pasa por code-reviewer independiente y su checkpoint antes de avanzar; hallazgo de diseño vuelve al arquitecto y no se resuelve cambiando diseño en código. Este cambio solo diseña: no crea fuente, migración, script, test ejecutable, configuración ni commit.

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

- [ ] **T-004-B101 [T]** — Red: persistencia, referencia, número y primer alta desde API (US-1.1/1.4/1.5/1.6/1.8, FR-001/007/008/012/013/014, SC-003, ADR-034, INV-1/2/3).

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
- [ ] **T-004-B102** — Implementar mínimo del slice y próxima migración libre de counter/projects/stage_changes, grants/policies/sqlc, lecturas InTx mínimas de settings/party (sin cambiar todavía retiro de rol/etapa), normalización Fold/EscapeLike, columnas/índices de búsqueda y referencias por lote; wiring/rutas de alta/lista/ficha con todos los parámetros declarados. Cambios no hechos antes de B101 (mismas referencias).
- [ ] **T-004-B103 [T]** — Red: contract.Documents suma 004, todos refs resuelven, ninguna ruta duplicada; registro de rutas y matriz común HTTP (FR-012/SC-003/DD-13/ADR-014). La lista del slice debe respetar todos los filtros y parámetros que su contrato declara desde el primer PR cerrado; no se pospone ningún filtro/búsqueda a fase 2. x-delivery-phase del contrato distingue la entrega funcional de cada operación de su registro para desarrollo. **Green**: request/response 2xx/errores validados. **Refactor**: datos sintéticos y helpers existentes, no otro loader.
- [ ] **T-004-B104** — Registrar 004 en loader, barras de rutas/aislamiento y depguard project→settings/party/platform/authz; handlers operativos aún pendientes con enumeración temporal explícita en test como 003, sin devolver éxito ficticio. Completar lista/ficha prometidas por el slice (FR-007/014).
- [ ] **T-004-B105 [T]** — Red: cada ruta financiera instalada con proveedor unavailable: admin autorizado 409 sin llamadas mutantes; Operador en costos/crear ajustes/ongoing 403 antes de buscar; lectura de ajustes con balances.view recibe 409 si no hay proveedor (P-6 A); Project.capabilities financieras false sin Money 0; proveedor instalado que falla no se transforma en unavailable ni cero (US-2.1, FR-004/005/010/012, INV-8/12). **Green**:28 rutas declaradas y tabla de pendientes operativos exacta. **Refactor**: un guard explícito reutilizable, sin nil ni NoLedgers mal usado.
- [ ] **T-004-B106** — Implementar interfaces/adaptadores unavailable y guards/DTO separados; registrar las rutas financieras con 409 real, no placeholders 200 (mismas referencias).

**Checkpoint**: make check y Redocly pasan; test HTTP demuestra 201→GET mismo proyecto y ambos tenants, permisos y guard unavailable. code-reviewer sin hallazgos bloqueantes. No activar ninguna operación monetaria.

### Fase 2 — Edición, avance y guardas de referencias

**Objetivo**: agregar edición concurrente, cambios de etapa, consulta del historial y control de etapas/clientes usados. La lista completa y el filtro de ficha 003 ya se entregaron en fase 1; aquí solo se verifica su actualización tras estas mutaciones.
**Prueba independiente**: buscar con acento/número/dirección, mover/reabrir, corregir datos y verificar que 002/003 no pueden invalidar referencias.

- [ ] **T-004-B201 [T]** — Red para US-1.2–1.8, FR-002/007/013/014, P-2/P-3, DD-3/4/5/7, ADR-034.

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
- [ ] **T-004-B202** — Implementar edición/etapa/historial snapshots y su consulta, expected_revision y actualización de búsqueda/referencias al mutar; tabla append-only project_currency_changes y GET currency-history; guardas diferenciadas de cliente/moneda y coordinación InTx de 005 (si ausente, solo ausencia de vínculos demostrada por composición) (mismas referencias).
- [ ] **T-004-B203 [T]** — Red de guardas 003/002 y concurrencia, FR-002/012, EXIST-3/4/5, INV-4/7.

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
- [ ] **T-004-B204** — Agregar StageUsage/RoleUsage y sus implementaciones; preservar archivo de Party/RoleBalances/matriz, tests de regresión 002/003, locks del plan y changelog de integración de docs (mismas referencias).

**Checkpoint**: make check, Redocly y concurrencia focalizada pasan; búsquedas con volumen básico y todos filtros; code-reviewer revisa guardas y orden de locks. StageUsage de 002 y RoleUsage de 003 están aprobadas como parte de P-2/P-3 (2026-12-09); B203/B204 implementan el cambio y su regresión.

### Fase 3 — Notas y autores históricos

**Objetivo**: bitácora append-only paginada con autores históricos, sin archivos todavía.
**Prueba independiente**: agregar nota, releer orden y reenviar; desactivar autor no pierde historia.

- [ ] **T-004-B301 [T]** — Red: US-6.1, FR-006/012/013, P-5, INV-5/6/15/16.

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
- [ ] **T-004-B302** — Implementar tabla/query/servicio/rutas/DTO y auditoría; probar contra contrato y loader (mismas referencias).

**Checkpoint**: make check/Redocly y matriz común pasan; captura canario no encuentra texto en audit/log; code-reviewer.

### Fase 4 — Adjuntos privados y protocolo de fallas

**Objetivo**: subida, lista, bytes/ETag, retiro y reintento de limpieza, con S3 real y sin referencias rotas por compensación.
**Prueba independiente**: subir imagen/PDF sintéticos con MinIO de tests, descargar solo con tenant válido, retirar y comprobar inaccesibilidad aunque falle Delete.

- [ ] **T-004-B401 [T]** — Red reglas/HTTP de US-6.2–6.6, FR-006/012/013, P-5, ADR-011/036, INV-13/14.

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
- [ ] **T-004-B402** — Implementar tabla/meta, upload reader acotado, preflight, Put/tx/DTO y registro rutas, sin conexión retenida durante S3 (mismas referencias).
- [ ] **T-004-B403 [T]** — Red de fallas inyectadas y S3 real, DD-11/ADR-036.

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
- [ ] **T-004-B404** — Implementar reconciliación y limpieza idempotente por referencia conocida; metadata de limpieza y visibilidad administrativa de retirados para operación de reintento (mismas referencias). No nuevo worker/queue genérico sin diseño.

**Checkpoint**: make check/Redocly, tests S3 y todos puntos de fallos pasan; docs operativas incluyen procedimiento comprobado de retirar/reintentar por tenant y D-3; code-reviewer revisa COMMIT incierto y acceso antes de ETag.

### Fase 5 — Archivo y correcciones previas al compromiso

**Objetivo**: archivo/restauración seguros, guardar identidad histórica y permitir corrección de cliente/moneda cuando corresponde.
**Prueba independiente**: archivar trabajo con historia, consultarlo incluyendo archivados y restaurar sin cambiar número/dinero.

- [ ] **T-004-B501 [T]** — Red: US-7, FR-011/013, P-3, DD-5, INV-3/6/16.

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
- [ ] **T-004-B502** — Implementar archivo/restauración y completar guardas históricas de envío y vínculos/moneda de fase 2 para archivo; repetir coordinación InTx de invalidación/revocación con 005 con adaptadores unavailable/empty solo donde composición demuestra módulo nunca instalado; pruebas de regresión de notas/archivos (mismas referencias).

**Checkpoint**: make check/Redocly, checks de idempotencia y guardas con proveedores sustituidos; code-reviewer. Cuando 007 active vínculos reales, repetir estos escenarios en fase 7; los de envío/vencimiento/descarte/cancelación, revocación, reemisión con fechas propias y aprobación se verifican con 005 real en su propia fase. Un sustituto no cierra esa integración futura.

### Fase 6 — Aislamiento, logs, performance y cierre del núcleo

**Objetivo**: núcleo operable comprobado y 28 rutas registradas, financieras explícitamente deshabilitadas. No dar por completos SC-001 financiero ni SC-002.
**Prueba independiente**: escenario HTTP crear→buscar→mover→nota→archivo→archivar en dos empresas, con ambos roles y sin 005–010.

- [ ] **T-004-B601 [T]** — Red de escenario operativo, barridos HTTP/RLS/permisos y canarios de logs/audit, SC-003/004, FR-012, INV-1/7/12/15. Combinar ids padre/hijo de tenants distintos, ocultar cuerpos, nombres, direcciones, bytes, filename/key/digest y permisos de costos en todas respuestas. Incluir canario de margin-query aun deshabilitada para verificar pipeline no registra body. **Green**: cero fuga/parcial,28 operaciones exactas y sin pendingOperations al cerrar fase. **Refactor**: ampliar helpers de barrido existentes, no otra suite paralela.
- [ ] **T-004-B602** — Completar observabilidad/eventos/métricas/runbook y requisitos D-1/D-2/D-3 con canarios en componentes existentes del entorno; actualizar docs/operacion-despliegue.md en esa fase. Lo no desplegado se marca pendiente, nunca medido. Procedimiento administrativo de reintento de Delete por tenant y plazo de 7 días comprobado (mismas referencias).
- [ ] **T-004-B603 [T]** — Red de aceptación NFR-001/002: una única sesión base de uso habitual, 20 solicitudes de calentamiento excluidas y 200 medidas por operación (lista/búsqueda, ficha y cambio de etapa, 600 medidas), secuenciales, con 100 proyectos y 1.000 notas/cambios sintéticos y lista de 20. Objetivo p95 operativo≤300ms; registrar latencias individuales, p50/p95/máximo y cantidad por operación, muestra y entorno PostgreSQL/CPU/memoria/toolchain; p95 por rango más cercano, posición 190 de 200. Término/filtros habituales fijos documentados; etapa alterna destinos válidos con revisión actual. Usar las cargas válida/excedida y cancelación ya verificadas en fase 4; observar memoria sin nueva suite ni gate de slots/tiempo. 003 T-003-B801/evidencia run2 es referencia de 200 muestras y calentamiento; sus 10.000 terceros no son supuesto de 10.000 proyectos (SC-003/004). **Green**: sesión cumple metas y deja evidencia; si falla, diagnosticar/corregir y repetir solo lo afectado. **Refactor**: no mantener fixtures de carga sostenida ni cuotas que el uso no pide; ampliar solo por volumen esperado o medición que lo justifique.
- [ ] **T-004-B604** — Optimizar solo si hay evidencia de fallo; cambios de consulta/índice primero. Si requiere extensión pg_trgm o reordenar locks, volver al arquitecto/ADR y no incorporarlo silenciosamente. Refactor nombrado por funcionalidad (mismas referencias).
- [ ] **T-004-B605 [T]** — Red del escenario autónomo contra BuildAPIRouter real con contrato: ruta financiera 409 sin estado, DTO Project sin importes ficticios, lista filtrada por cliente 003 coherente (P-1, SC-003). Verificar reenvíos tras COMMIT incierto no duplican y archivo no altera libros sustituidos. **Green**: primer entregable útil y explícito. **Refactor**: eliminar solo pendingOperations del núcleo, no ocultar rutas faltantes.
- [ ] **T-004-B606** — Cerrar documentación viva del núcleo, estado de tareas y evidencia. No marcar fases 7–9 completadas; indicar capacidades y SC financieros pendientes.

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
| US-6 notas/archivos; SC-004 | FR-006/012; P-5; ADR-011/036 | B301–302, B401–404, B601–604 |
| US-7 archivo y referencias; identidad/historia moneda US-1.9/1.10 | FR-011/013/016; P-3; ADR-034 | B501–502, B203–204 |
| Aislamiento/contrato/logs/NFR | FR-012/013; SC-003/004; ADR-005/014 | B101/103/105, B201/203, B401/403, B601–606, B901/903 |

No se agrega sección Frontend en este entregable. El frontend-architect escribirá su diseño y planificación después de aprobar contrato y alcance.
