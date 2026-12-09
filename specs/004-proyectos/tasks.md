# Tasks: Proyectos

**Fecha**: 2026-12-09 · **Estado**: Propuesto, pendiente de aprobación de P-1…P-5 y diseño.
[Spec](spec.md) · [Plan](plan.md) · [Modelo](data-model.md) · [Contrato canónico](contracts/openapi.yaml)

## Backend

### Puerta de entrada y estado

Ninguna tarea está implementada ni aprobada por existir este documento. No ejecutar fases hasta que el usuario resuelva P-1…P-5 y apruebe spec/plan/contrato/ADR Proposed. Bajo P-1 A, fases 1–6 entregan núcleo operativo autónomo y rechazo explícito de capacidades monetarias; fases 7–9 **permanecen pendientes** hasta diseño, aprobación e implementación de dependencias. No cerrar SC financiero con un adaptador vacío. Elegir B/C en P-1 exige replanificar antes del primer commit de implementación.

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

**Objetivo**: cliente existente → proyecto numerado en etapa inicial → lista/ficha; contrato de 26 operaciones cargado y capacidades financieras deshabilitadas con rechazo real. Incluye solo esquema/infraestructura necesarios para este slice, no una fase de todas las capas sin comportamiento.
**Prueba independiente**: con dos tenants de 001–003 y ambos roles, alta y consulta sin 005–010; ningún saldo inventado.

- [ ] **T-004-B101 [T]** — Red: persistencia, referencia, número y primer alta desde API (US-1.1/1.6, FR-001/008/012/013, SC-003, ADR-034, INV-1/2/3).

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
| Catálogo de tablas/grants |RLS FORCE, tenant_id, FK compuestas, sin DELETE projects, columnas identidad inmutables |

**Green**: creación real con contador/referencias y resultado exacto; no fuentes financieras ni saldo en projects. **Refactor**: separar reglas/DTO, guardar orden de locks y no exportar store.
- [ ] **T-004-B102** — Implementar mínimo del slice y próxima migración libre de counter/projects/stage_changes, grants/policies/sqlc, lecturas InTx mínimas de settings/party (sin cambiar todavía retiro de rol/etapa), wiring/rutas de alta/lista/ficha. Cambios no hechos antes de B101 (mismas referencias).
- [ ] **T-004-B103 [T]** — Red: contract.Documents suma 004, todos refs resuelven, ninguna ruta duplicada; registro de rutas y matriz común HTTP (FR-012/SC-003/DD-13/ADR-014). La lista del slice debe respetar todos los filtros y parámetros que su contrato declara desde el primer PR cerrado; fase 2 amplía la prueba de concurrencia, cambios y búsqueda. **Green**: request/response 2xx/errores validados. **Refactor**: datos sintéticos y helpers existentes, no otro loader.
- [ ] **T-004-B104** — Registrar 004 en loader, barras de rutas/aislamiento y depguard project→settings/party/platform/authz; handlers operativos aún pendientes con enumeración temporal explícita en test como 003, sin devolver éxito ficticio. Completar lista/ficha prometidas por el slice (FR-007/014).
- [ ] **T-004-B105 [T]** — Red: cada ruta financiera instalada con proveedor unavailable: admin autorizado 409 sin llamadas mutantes; Operador en costos/ajustes/ongoing 403 antes de buscar; Project.capabilities false sin Money 0; proveedor instalado que falla no se transforma en unavailable ni cero (US-2.1, FR-004/005/010/012, INV-8/12). **Green**:26 rutas declaradas y tabla de pendientes operativos exacta. **Refactor**: un guard explícito reutilizable, sin nil ni NoLedgers mal usado.
- [ ] **T-004-B106** — Implementar interfaces/adaptadores unavailable y guards/DTO separados; registrar las rutas financieras con 409 real, no placeholders 200 (mismas referencias).

**Checkpoint**: make check y Redocly pasan; test HTTP demuestra 201→GET mismo proyecto y ambos tenants, permisos y guard unavailable. code-reviewer sin hallazgos bloqueantes. No activar ninguna operación monetaria.

### Fase 2 — Lista, edición, avance y guardas de referencias

**Objetivo**: filtros/búsqueda completa, edición concurrente, historia y control de etapas/clientes usados; hacer operables proyectos en ficha 003 mediante filtro customer_id.
**Prueba independiente**: buscar con acento/número/dirección, mover/reabrir, corregir datos y verificar que 002/003 no pueden invalidar referencias.

- [ ] **T-004-B201 [T]** — Red para US-1.2–1.8, FR-002/007/013/014, P-2/P-3, DD-3/4/5/7, ADR-034.

| Caso | Resultado esperado |
|---|---|
| q por contenido sin acento, literal%/_, número P-0001/1 |Coincide nombre/dirección/número correcto, sin expansión de comodines; no buscar datos ajenos |
| Filtros customer/stage/status/archive/overdue combinados |Intersección exacta y paginación limit+1/has_more; UUID válido ajeno lista vacía |
| Lecturas de 20 proyectos con clientes/etapas distintos |Consultas por lote, sin N+1 ni roles extra de Party |
| PATCH opcional ausente/null, obligatorio null, sin campo |Conservar/limpiar;400;400; nombres normalizados y búsqueda actualizada |
| PATCH mismo valor |Mismo updated_at/revision, cero audit |
| Revision vieja/cambio cliente concurrente |409 antes de sobrescribir; no tomar referencias fuera de orden |
| Mover etapa válida, misma, eliminada/ajena |200 y evento/revision; no-op sin evento;409/404 |
| Cerrar won/lost con monto/deuda conocidos |Advertencia si saldo positivo, cierre permitido y libro igual |
| Cerrar sin finanzas; reabrir cliente inactivo |Warning financial_unavailable; reapertura 409 |
| Entrega ayer/hoy/null en zona de empresa y cierre/archivo |Solo open no archivado con fecha<hoy se destaca |

**Green**: semántica exacta sin estado closed/overdue persistido. **Refactor**: reglas puras de filtro/normalización, traducción de errores única.
- [ ] **T-004-B202** — Implementar búsqueda Fold/EscapeLike, columnas/índices y batch references, edición/etapa/historial snapshots y expected_revision (mismas referencias).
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

**Checkpoint**: make check, Redocly y concurrencia focalizada pasan; búsquedas con volumen básico y todos filtros; code-reviewer revisa guardas y orden de locks. Cambios de comportamiento de 002/003 requieren P-2/P-3 ya resueltas, no aprobarlos en el PR por inferencia.

### Fase 3 — Notas y lectura de historial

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

**Green**: solo rutas GET/POST notas y GET history; no editar/borrar notas. **Refactor**: reducir helpers de paginación comunes sin plataforma genérica nueva prematura.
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
| Dos slots ocupados y tercer upload |429 Retry-After 1, no leer/retener archivo entero |
| 99→100 archivos; dos altas simultáneas desde 99 |Uno o dos según cupo final, nunca 101 activos; sobrante compensado |
| Actor autor/admin/otro Operador solicita retirar |204/204/403; permiso administrativo por matriz, no permiso de costos |
| Proyecto cerrado/archivado |Se admite/409 para alta; retiro autorizado permitido en ambos |
| GET de bytes sin sesión/ajeno/retirado con ETag |401/404/404 antes de 304 |
| include_removed por Administrador u Operador |Incluye retirados y cleanup_pending con settings.manage; Operador recibe 403 antes de listar |
| ETag coincide activo |304 sin Get S3, private,no-cache |
| Bytes imagen/PDF |MIME fijo,nosniff,inline/attachment,nombre generado; no key/digest/filename original |

**Green**: límites exactos y auth dentro de servicio, referencia privada. **Refactor**: reutilizar ObjectStorage y patrón del logo sin importar tenant ni duplicar adaptador S3.
- [ ] **T-004-B402** — Implementar tabla/meta, upload reader acotado, preflight, Put/tx/DTO, cupo y registro rutas, sin conexión retenida durante S3 (mismas referencias).
- [ ] **T-004-B403 [T]** — Red de fallas inyectadas y S3 real, DD-11/ADR-036.

| Falla/carrera | Resultado esperado |
|---|---|
| Put falla o request cancelado |Sin referencia; error recuperable y slot liberado |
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
| Cambiar cliente/moneda sin vínculos |200, referencias válidas; evento/audit apropiado |
| Fuente/cobro/ajuste/plan/costo vigente |409 sin transferir deuda ni convertir importes |
| Borradores 005 instalados |Cambio de moneda InTx sin convertir precios, warning; falla revierte todo |
| Adaptador instalado falla al consultar vínculos |Error recuperable; nunca asumir sin vínculos |
| Apertura anulada y restaurar |409; no revive deuda ni cambia origin |

**Green**: todas las mutaciones respetan archivo; errores sin efectos. **Refactor**: un guard de archivo usado por casos afectados, excepciones explícitas para consulta/retiro/anulación.
- [ ] **T-004-B502** — Implementar archivo/restauración y guardas de vínculos/moneda con adaptadores unavailable/empty solo donde composición demuestra módulo nunca instalado; pruebas de regresión de notas/archivos (mismas referencias).

**Checkpoint**: make check/Redocly, checks de idempotencia y guardas con proveedores sustituidos; code-reviewer. Cuando 005/007 activen vínculos reales, repetir estos escenarios en integración de fase 7; fake no cierra integración futura.

### Fase 6 — Aislamiento, logs, performance y cierre del núcleo

**Objetivo**: núcleo operable comprobado y 26 rutas registradas, financieras explícitamente deshabilitadas. No dar por completos SC-001 financiero ni SC-002.
**Prueba independiente**: escenario HTTP crear→buscar→mover→nota→archivo→archivar en dos empresas, con ambos roles y sin 005–010.

- [ ] **T-004-B601 [T]** — Red de escenario operativo, barridos HTTP/RLS/permisos y canarios de logs/audit, SC-003/004, FR-012, INV-1/7/12/15. Combinar ids padre/hijo de tenants distintos, ocultar cuerpos, nombres, direcciones, bytes, filename/key/digest y permisos de costos en todas respuestas. Incluir canario de margin-query aun deshabilitada para verificar pipeline no registra body. **Green**: cero fuga/parcial,26 operaciones exactas y sin pendingOperations al cerrar fase. **Refactor**: ampliar helpers de barrido existentes, no otra suite paralela.
- [ ] **T-004-B602** — Completar observabilidad/eventos/métricas/runbook y requisitos D-1/D-2/D-3 con canarios en componentes existentes del entorno; actualizar docs/operacion-despliegue.md en esa fase. Lo no desplegado se marca pendiente, nunca medido. Procedimiento administrativo de reintento de Delete por tenant y plazo de 7 días comprobado (mismas referencias).
- [ ] **T-004-B603 [T]** — Red de compuertas NFR-001/002 con fixtures de 10.000 proyectos y 100.000 notas/cambios,1.000 requests/operación por 3 corridas y 20 req/s. Medir p95≤300ms listas/ficha/etapa, memoria de upload≤20MiB/carga con 2 slots, sobrecarga≤2s sobre S3. Guardar entorno, planes SQL, datos sintéticos y resultados; no contar warmup como muestra (SC-003/004). **Green**: las tres corridas cumplen targets y conservan evidencia reproducible. **Refactor**: revisar fixtures y costo de medición sin cambiar umbrales para esconder un fallo.
- [ ] **T-004-B604** — Optimizar solo si hay evidencia de fallo; cambios de consulta/índice primero. Si requiere extensión pg_trgm o reordenar locks, volver al arquitecto/ADR y no incorporarlo silenciosamente. Refactor nombrado por funcionalidad (mismas referencias).
- [ ] **T-004-B605 [T]** — Red del escenario autónomo contra BuildAPIRouter real con contrato: ruta financiera 409 sin estado, DTO Project sin importes ficticios, lista filtrada por cliente 003 coherente (P-1, SC-003). Verificar reenvíos tras COMMIT incierto no duplican y archivo no altera libros sustituidos. **Green**: primer entregable útil y explícito. **Refactor**: eliminar solo pendingOperations del núcleo, no ocultar rutas faltantes.
- [ ] **T-004-B606** — Cerrar documentación viva del núcleo, estado de tareas y evidencia. No marcar fases 7–9 completadas; indicar capacidades y SC financieros pendientes.

**Checkpoint**: make check y Redocly;26 rutas presentes, barridos y compuertas con evidencia; revisión de code-reviewer y registro de cierre bajo la partición ya aprobada de P-1. La implementación parcial sigue teniendo contrato completo con errores verificables, no una deuda parcial confirmada.

### Fase 7 — Activar monto, cobros, ajustes y altas en curso (dependiente)

**Dependencias bloqueantes**: diseño, aprobación e implementación de 007 (libro, operaciones, anulación, idempotencia y locks), de 006 para las cuentas que usa 007 y de 005 para aprobar presupuestos. Este plan no aprueba sus contratos internos. No cerrar la fase con mocks ni NoLedgers.
**Objetivo**: conectar las capacidades de 004 al libro real, con una misma transacción y sin caja en apertura o ajuste.
**Prueba independiente**: alta en curso y anulación, aprobación de 005, ajuste y cobro de 007; comparar el resumen con las operaciones originales.

- [ ] **T-004-B701 [T]** — Red: US-2/4, FR-003/004/010/013, P-1/P-4, ADR-029/035, INV-8/9/10.

| Caso | Resultado esperado |
|---|---|
| Proyecto normal sin fuente base, con proveedor real | Ceros conocidos, source none, sin deuda ni caja. |
| Aprobar presupuesto desde 005 | Una fuente base vigente y entrada cliente +total en la misma tx; falla de entrada o auditoría revierte ambos módulos. |
| Adicional o bonificación vigente | Monto y deuda cambian juntos, sin caja; cero o moneda distinta se rechazan con 422. |
| Bonificación que dejaría monto negativo; anular adicional con el mismo efecto | 422 al crear o 409 al anular, sin efectos parciales. |
| Cobro en misma moneda, otra moneda o a cuenta sin proyecto | Solo el importe aplicado al proyecto afecta su resumen; conserva ambos importes originales; a cuenta no cubre estas cuotas. |
| Cobrado mayor que monto, monto cero, MAX_SAFE y desborde | Saldo a favor, porcentaje nulo con monto cero, límite exacto o error sin usar float. |
| Alta en curso ARS/USD, previo cero, parcial o igual al monto | Una operación +monto y -previo si es positivo; ninguna fila CashMovement. |
| Previo mayor que monto, negativo, moneda distinta o fecha futura | 422 sin proyecto ni movimientos. |
| Reenvío de alta/ajuste; falla del segundo registro o COMMIT incierto | Un solo efecto; rollback completo o resultado comprobable por request_id. |
| Operador pide alta en curso, ajuste, anulación o costos | 403 antes de consultar el recurso; ningún dato financiero sensible en el error. |
| Anular apertura sin operaciones posteriores; con operaciones posteriores | Anulación completa y archivo no restaurable; 409 cuando hay posteriores vigentes. |
| Cambiar cliente/moneda mientras se aprueba o cobra | Una serialización válida o 409; nunca deuda de otro cliente ni cambio de moneda de historia. |
| Dependencia instalada falla | 503 o rollback; nunca convertir el fallo en cero conocido. |

**Green**: las integraciones reales cumplen la tabla de efectos del dominio y no duplican la deuda migrada en el saldo inicial general del cliente. **Refactor**: una autoridad por hecho; evitar sumas duplicadas entre project y ledger.
- [ ] **T-004-B702** — Conectar ProjectFinance al libro real. Coordinar apertura, ajustes, anulaciones, snapshot y recibos; activar capabilities y guardas de identidad. Los hechos y solicitudes financieras viven en 007, sin columnas de saldo en projects (mismas referencias).
- [ ] **T-004-B703 [T]** — Red: integración real de aprobación 005 y regresión de RoleBalances/RoleUsage de 003 y StageUsage de 002 con locks reales. Incluir cliente archivado y cambio de identidad concurrente. Si 010 está instalado, el rechazo es una operación nueva que reduce el cobrado neto sin borrar el cobro original. **Green**: hechos y referencias quedan consistentes. **Refactor**: no duplicar la lógica del libro en un adaptador (US-2/4, SC-001).
- [ ] **T-004-B704** — Ajustar adaptadores mínimos y documentación de dependencias tras aprobar sus diseños; comprobar ausencia de ciclos y transacciones anidadas. Activar proveedores reales conservando las pruebas de capacidad ausente (mismas referencias).

**Checkpoint**: make check, Redocly e integración real 005–007 pasan, incluidos errores y concurrencia; revisión de code-reviewer sin anomalías de caja/libro. Costos y cuotas todavía no se consideran cerrados.

### Fase 8 — Plan de cobros y proyecciones derivadas (dependiente)

**Dependencias**: fase 7, libro real y fuente base vigente. 009 consume la interfaz; no hace falta implementar sus reportes para verificar las reglas de 004.
**Objetivo**: guardar cuotas acordadas sin otra deuda y recalcular cobertura/proyección tras cobros o anulaciones.
**Prueba independiente**: guardar plan mixto de importes/porcentajes, consultar vencidos, cambiar cobrado y quitar el plan sin movimientos nuevos.

- [ ] **T-004-B801 [T]** — Red: reglas puras, persistencia y contrato; US-3, FR-009, P-4, DD-9, INV-9/11/16.

| Caso | Resultado esperado |
|---|---|
| Importe o basis_points válido; ambos; 1, 60 o 61 cuotas | Centavos materializados; ambos se rechazan; límites aceptados y exceso 422. |
| Un centavo al 50 %, mitad exacta y cálculo que da cero | Mitad hacia arriba produce un centavo; cero se rechaza; ningún float. |
| Suma menor, mayor o igual al monto; suma desbordada | Difference con signo, sin exigir igualdad; desborde 422. |
| Fechas empatadas y orden cambiado | Aplicación por fecha, posición e id; reemplazo conserva el criterio. |
| Cobrado cero, parcial, total, excedente o compensado | Estados derivados correctos; excedente fuera del plan; recalcular sin movimientos nuevos. |
| Cuota hoy y cuota ayer, ambas parcialmente cubiertas | Hoy partial; ayer overdue, con covered conservado. |
| Adicional o bonificación posterior | Cuotas conservan centavos; cambia diferencia y proyección. |
| Cuotas nominales exceden monto y hay cobros parciales | La proyección suma como máximo el saldo positivo; no duplica ni genera importes negativos. |
| Sin plan, sin entrega o cambio de mes en zona de empresa | Fallback del saldo a entrega o mes actual, con fecha local correcta. |
| Dos reemplazos con misma revisión o revisión obsoleta | Uno confirma y otro 409; el plan anterior no queda parcialmente borrado. |
| Quitar plan ausente, presente o de proyecto archivado | 204 sin audit, borrado atómico sin libro, o 409 para la mutación nueva de un archivado. |
| Cobros ya registrados al reemplazar o borrar items | No hay FK desde movimientos a cuotas ni aplicaciones persistidas que se pierdan. |

**Green**: cobertura y proyección exactas con enteros seguros. **Refactor**: reglas puras sin algoritmo FIFO duplicado en HTTP o 009.
- [ ] **T-004-B802** — Implementar las dos tablas de plan, RLS, privilegios de DELETE documentados, reemplazo atómico y endpoints GET/PUT/DELETE (mismas referencias).
- [ ] **T-004-B803 [T]** — Red: cobrado previo de apertura, cobros en ARS/USD, anulación y rechazo de 010 si está instalado; plan de cliente/proyecto archivado y cobertura contra libro real. Verificar que el plan no genera movimientos ni registra importes en auditoría. **Green**: todas las variaciones actualizan cobertura/proyección sin alterar deuda. **Refactor**: conservar una sola fuente de cobrado neto (US-3.2–3.7, FR-009, SC-001).
- [ ] **T-004-B804** — Conectar el proveedor al cobrado neto y publicar la interfaz de 009 con fecha, horizonte y as_of explícitos. Los escenarios nuevos de 009 vuelven a su diseño y aprobación propios; no se edita su borrador para simular aprobación (mismas referencias).

**Checkpoint**: make check y Redocly pasan; reglas de redondeo, zona horaria y libro real verificadas; code-reviewer. Quitar el plan no varía deuda y la suma proyectada coincide con el saldo positivo.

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
- [ ] **T-004-B903 [T]** — Red/evidencia de aceptación SC-001 financiero y SC-002: consultar monto, cobrado, saldo y margen en ≤10 s con primer cliente y comparar contra hechos vigentes. Medir 20 req/s, p95 financiero ≤500 ms, 3 corridas del mismo perfil. Los fixtures son sintéticos. Incluir planes, archivo, rechazos y anulaciones aplicables. **Green**: metas verificadas con evidencia o limitación expresamente pendiente. **Refactor**: eliminar datos duplicados de fixtures, sin reducir cobertura (SC-001/002, NFR-001/003).
- [ ] **T-004-B904** — Cerrar trazabilidad y documentación viva; registrar límites del entorno y pruebas con usuarios. El frontend de SC-001 se verifica en la fase de su arquitecto/desarrollador; no se declara cumplido con solo la API (mismas referencias).

**Checkpoint**: make check, Redocly y escenarios financieros/barridos pasan; code-reviewer sin hallazgos bloqueantes. Si falta aceptación con usuario o frontend, reportar SC-001 pendiente sin declarar completa la funcionalidad.

### Trazabilidad

| Historia / criterio | FR / decisiones | Tareas de test y entrega |
|---|---|---|
| US-1 alta/lista/edición/avance; SC-003 | FR-001/002/007/008/013/014; P-2/P-3; ADR-034 | B101–106, B201–204, B605–606 |
| US-2 monto/cobros/ajustes; SC-001 | FR-003/004; P-1/P-4; ADR-029/035 | B105–106, B701–704, B903–904 |
| US-3 cuotas/proyección | FR-009; P-4; DD-9 | B801–804 |
| US-4 apertura sin caja | FR-010; P-1/P-4; ADR-035 | B701–704 |
| US-5 costos/margen; SC-002 | FR-005/012; DD-12/ADR-035 | B901–904 |
| US-6 notas/archivos; SC-004 | FR-006/012; P-5; ADR-011/036 | B301–302, B401–404, B601–604 |
| US-7 archivo y referencias | FR-011/013; P-3; ADR-034 | B501–502, B203–204 |
| Aislamiento/contrato/logs/NFR | FR-012/013; SC-003/004; ADR-005/014 | B101/103/105, B201/203, B401/403, B601–606, B901/903 |

No se agrega sección Frontend en este entregable. El frontend-architect escribirá su diseño y planificación después de aprobar contrato y alcance.
