# Revisión de contenido por figura

Referencia única: `9e6fc311b81221ea051710dc5af08ad244475170` (origin/main al iniciar esta corrección). Fecha local: 2026-10-14.

Se contrastaron las figuras actuales y las partes actuales de las vistas mixtas con los objetos de esa revisión, antes de construir sus enlaces. Las 102 fuentes citadas inicialmente existen allí: 93 conservan el mismo blob Git que en la revisión anterior y nueve cambiaron (workflows CI, Makefile, README, índice ADR, go.mod, plan, tasks, ui y tools.mod). Se revisaron esos cambios y se incorporaron ADR-026, DD-F31 y sus nuevas fuentes. La comparación de objetos respalda que el código de identidad, aislamiento, outbox, logos y el DDL no cambió; los errores de explicación detectados se corrigieron igualmente.

La revisión semántica de las figuras se resume abajo. Actual se refiere a código/migraciones del SHA; Mixto identifica las partes implementadas y las previstas. Especificado sigue siendo diseño, sin ampliar su estado de aprobación. No se ejecutaron operaciones de negocio para esta revisión documental.

El ruleset de main se verificó con `gh api repos/fdelillo/crm/rules/branches/main`: PR requerido, make check y make vuln requeridos, reglas deletion y non_fast_forward. Esta configuración está fuera de Git y se observó durante esta revisión; la decisión está documentada en [ADR-026](https://github.com/fdelillo/crm/blob/9e6fc311b81221ea051710dc5af08ad244475170/docs/adr/026-vulnerabilidades-dependencias-govulncheck.md#L165-L170).

**Revisión suplementaria (2026-11-20)**: las figuras de configuración de 09-esquema, el nodo Configuración de 03-modulos y la mención de settings en la nota de 04-fronteras se contrastaron contra main en `e5c8e355bb250a408d8d44c2987b6750c0e9b879` (spec 002), porque la migración 00010 y el módulo settings no existen en la revisión de referencia. Las demás figuras siguen contrastadas contra la de referencia: re-fijar todo el atlas a main exige revisar las 37 fuentes que cambiaron desde entonces (workflows, Makefile, api.go, ops.go, root.go, specs y ui de 001, entre otras) y queda para la próxima revisión completa. `validar.py` acepta enlaces a ambas revisiones (`supplement_commit` en el manifiesto).

| Página / figura | Estado de la vista | Contraste y resultado |
|---|---|---|
| [01-contexto · Contexto del sistema](01-contexto.html) | Mixto | Se mantienen actores, límite CRM y servicios SMTP/S3; se distingue negocio previsto del backend actual. |
| [02-arquitectura · Arquitectura general](02-arquitectura.html) | Mixto | serve conserva API y worker, PostgreSQL/S3/SMTP; root conserva SPAUnavailableHandler 503 y SPA prevista. |
| [03-modulos · Mapa de módulos](03-modulos.html) | Mixto | tenant, identity, authz e industrytemplate existen; el nodo Terceros (party, spec 003) pasa a actual y se contrastó contra main en bab1e2d (revisión suplementaria); el nodo Configuración (settings, spec 002) pasa a actual y se contrastó contra main en e5c8e35 (revisión suplementaria). |
| [04-fronteras · Dependencias y fronteras](04-fronteras.html) | Actual | Se contrastan fronteras de imports y depguard; app compone, tenant consume identidad y ambos usan platform. La nota omite también settings (spec 002), que solo importa authz, industrytemplate y platform; esa mención se contrastó contra main en e5c8e35 (revisión suplementaria, `go list` de los imports de settings, tenant e identity). |
| [05-peticion · Recorrido de una petición](05-peticion.html) | Actual | PATCH repite authz.Can con el Principal y luego LockTenant, actualización y auditoría; DD-44 excluye releer actor/sesión en escrituras de empresa. |
| [06-aislamiento · Aislamiento entre empresas](06-aislamiento.html) | Actual | TxRunner, SET LOCAL ROLE, RLS forzada y reintento 42501 previo al callback permanecen iguales en esta revisión. |
| [07-permisos · Permisos compartidos](07-permisos.html) | Actual | 16 permisos y 7 del operador coinciden con authz.go (suppliers.manage_contact, spec 003, contrastado contra main en bab1e2d, revisión suplementaria); se agregan DD-48, DD-44 y la excepción GET /users. |
| [07-permisos · Permisos de administración](07-permisos.html) | Actual | 16 permisos y 7 del operador coinciden con authz.go (suppliers.manage_contact, spec 003, contrastado contra main en bab1e2d, revisión suplementaria); se agregan DD-48, DD-44 y la excepción GET /users. |
| [08-dominio · Modelo comercial](08-dominio.html) | Especificado | Modelo conceptual de negocio, sin afirmar tablas físicas ni implementación. |
| [08-dominio · Los tres libros financieros](08-dominio.html) | Especificado | Modelo conceptual de negocio, sin afirmar tablas físicas ni implementación. |
| [09-esquema · Empresa y usuarios](09-esquema.html) | Actual | Las siete tablas y sus DDL coinciden con las migraciones de referencia; se citan privilegios de 00001 y excepción de readiness de 00009. |
| [09-esquema · Sesiones y usuario](09-esquema.html) | Actual | Las siete tablas y sus DDL coinciden con las migraciones de referencia; se citan privilegios de 00001 y excepción de readiness de 00009. |
| [09-esquema · Tokens de un solo uso](09-esquema.html) | Actual | Las siete tablas y sus DDL coinciden con las migraciones de referencia; se citan privilegios de 00001 y excepción de readiness de 00009. |
| [09-esquema · Outbox por empresa](09-esquema.html) | Actual | Las siete tablas y sus DDL coinciden con las migraciones de referencia; se citan privilegios de 00001 y excepción de readiness de 00009. |
| [09-esquema · Auditoría y actor](09-esquema.html) | Actual | Las siete tablas y sus DDL coinciden con las migraciones de referencia; se citan privilegios de 00001 y excepción de readiness de 00009. |
| [09-esquema · Contadores de login](09-esquema.html) | Actual | Las siete tablas y sus DDL coinciden con las migraciones de referencia; se citan privilegios de 00001 y excepción de readiness de 00009. |
| [09-esquema · Configuración: nombres y etapas](09-esquema.html) | Actual | tenant_settings y stages coinciden con la migración 00010 de main en e5c8e35 (revisión suplementaria); el DDL completo está en el detalle. |
| [09-esquema · Configuración: categorías y catálogo](09-esquema.html) | Actual | categories y catalog_items coinciden con la migración 00010 de main en e5c8e35 (revisión suplementaria); el DDL completo está en el detalle. |
| [09-esquema · Terceros: agenda, roles y teléfonos](09-esquema.html) | Actual | parties, party_roles y party_phones coinciden con la migración 00011 de main en bab1e2d (revisión suplementaria); el DDL completo está en el detalle. |
| [10-entorno-local · Entorno local de desarrollo](10-entorno-local.html) | Mixto | Compose, loopback, TLS local y SPA ausente contrastados; se precisa toolchain go1.27.2; Vite sigue previsto. |
| [11-registro · Registro de empresa](11-registro.html) | Actual | Registro mantiene cupos IP/global, aprovisionamiento y atomicidad de usuario/token/outbox/auditoría. |
| [12-autenticacion · Ingreso y creación de sesión](12-autenticacion.html) | Actual | Cupo IP antes del body (20, 1/3 s), orden hasher/conexión, bloqueo y vigencia de sesión; limpiar throttle requiere activo con credencial válida. |
| [12-autenticacion · Bloqueo por intentos](12-autenticacion.html) | Actual | Cupo IP antes del body (20, 1/3 s), orden hasher/conexión, bloqueo y vigencia de sesión; limpiar throttle requiere activo con credencial válida. |
| [12-autenticacion · Vigencia de una sesión](12-autenticacion.html) | Actual | Cupo IP antes del body (20, 1/3 s), orden hasher/conexión, bloqueo y vigencia de sesión; limpiar throttle requiere activo con credencial válida. |
| [13-usuarios-aceptacion · Aceptar la invitación](13-usuarios-aceptacion.html) | Actual | Cupos preview/accept compartidos; invitar/reinvitar/cambiar rol/desactivar/reactivar: lock empresa → requireActor → lock objetivo; GET /users no revalida. |
| [13-usuarios · Emitir una invitación](13-usuarios.html) | Actual | Cupos preview/accept compartidos; invitar/reinvitar/cambiar rol/desactivar/reactivar: lock empresa → requireActor → lock objetivo; GET /users no revalida. |
| [13-usuarios · Estados del usuario](13-usuarios.html) | Actual | Cupos preview/accept compartidos; invitar/reinvitar/cambiar rol/desactivar/reactivar: lock empresa → requireActor → lock objetivo; GET /users no revalida. |
| [14-recuperacion-reset · Confirmar una contraseña nueva](14-recuperacion-reset.html) | Actual | Reset: cupo IP 429 y email 202 silencioso. Reenvío: 429 antes del servicio; 202 sin emitir/revocar para verificado o inactivo; emisión solo para activo no verificado. |
| [14-recuperacion-verificacion · Confirmar el email](14-recuperacion-verificacion.html) | Actual | Reset: cupo IP 429 y email 202 silencioso. Reenvío: 429 antes del servicio; 202 sin emitir/revocar para verificado o inactivo; emisión solo para activo no verificado. |
| [14-recuperacion · Solicitar recuperación](14-recuperacion.html) | Actual | Reset: cupo IP 429 y email 202 silencioso. Reenvío: 429 antes del servicio; 202 sin emitir/revocar para verificado o inactivo; emisión solo para activo no verificado. |
| [14-recuperacion · Estados de los tokens](14-recuperacion.html) | Actual | Reset: cupo IP 429 y email 202 silencioso. Reenvío: 429 antes del servicio; 202 sin emitir/revocar para verificado o inactivo; emisión solo para activo no verificado. |
| [15-outbox · Entregar un correo pendiente](15-outbox.html) | Actual | Dispatcher, claim en crm_worker, entrega bajo tenant, clasificación SMTP, intentos y limpieza de payload sin cambios. |
| [15-outbox · Estados del outbox](15-outbox.html) | Actual | Dispatcher, claim en crm_worker, entrega bajo tenant, clasificación SMTP, intentos y limpieza de payload sin cambios. |
| [16-archivos-lectura · Consultar el logo](16-archivos-lectura.html) | Actual | Logo privado, autorización, locks, rollback seguro y reconciliación con lock tras COMMIT incierto sin cambios. |
| [16-archivos · Subir o reemplazar el logo](16-archivos.html) | Actual | Logo privado, autorización, locks, rollback seguro y reconciliación con lock tras COMMIT incierto sin cambios. |
| [16-archivos · Reconciliar un COMMIT incierto](16-archivos.html) | Actual | Logo privado, autorización, locks, rollback seguro y reconciliación con lock tras COMMIT incierto sin cambios. |
| [17-backend · Estructura interna del backend](17-backend.html) | Actual | Estructura handler/servicio/store y db.Tx/TxRunner contrastada; ningún cambio de backend en #23/#24. |
| [18-contratos · Contrato de la API](18-contratos.html) | Mixto | Contrato canónico 001, validación HTTP y generación SQL contrastados; generación TS sigue prevista. |
| [18-contratos · Generación del acceso SQL](18-contratos.html) | Mixto | Contrato canónico 001, validación HTTP y generación SQL contrastados; generación TS sigue prevista. |
| [19-ci · CI actual del backend](19-ci.html) | Mixto | Dos workflows, triggers, cron UTC, privilegios mínimos, toolchain exacto, guard y falla cerrada contrastados con ADR-026/Makefile/workflows; ruleset consultado por API. |
| [19-ci · Build completo previsto](19-ci.html) | Mixto | Dos workflows, triggers, cron UTC, privilegios mínimos, toolchain exacto, guard y falla cerrada contrastados con ADR-026/Makefile/workflows; ruleset consultado por API. |
| [20-pruebas · Garantías por nivel de prueba](20-pruebas.html) | Mixto | Capas de pruebas actuales contrastadas con harness/contrato/invariantes; navegador frontend aún previsto. |
| [21-operacion · Preparación y arranque](21-operacion.html) | Mixto | Arranque, readiness 1 s, apagado y restauración conservados; se agrega runbook de vulncheck y aceptación con vencimiento máximo 30 días. |
| [21-operacion · Apagado ordenado](21-operacion.html) | Mixto | Arranque, readiness 1 s, apagado y restauración conservados; se agrega runbook de vulncheck y aceptación con vencimiento máximo 30 días. |
| [21-operacion · Restauración en otro clúster](21-operacion.html) | Mixto | Arranque, readiness 1 s, apagado y restauración conservados; se agrega runbook de vulncheck y aceptación con vencimiento máximo 30 días. |
| [22-observabilidad · Logs, métricas y auditoría](22-observabilidad.html) | Actual | Logs/expvar/auditoría contrastados; se precisan 00001/00007 y el alcance de 00009. |
| [23-trazabilidad · Desarrollo y trazabilidad](23-trazabilidad.html) | Actual | Se conserva trazabilidad SDD y se agregan make check + make vuln como checks requeridos. |
| [24-frontend · Arquitectura del frontend](24-frontend.html) | Especificado | Frontend sigue especificado; se incorpora DD-F31/INV-F17: releer /me tras 202, ignorar staleTime y resolver sent/already_verified/unknown. |
| [24-frontend · Actualizar datos y refrescar la vista](24-frontend.html) | Especificado | Frontend sigue especificado; se incorpora DD-F31/INV-F17: releer /me tras 202, ignorar staleTime y resolver sent/already_verified/unknown. |
| [25-navegacion · Mapa de navegación y acceso](25-navegacion.html) | Especificado | Navegación sigue especificada; S-05 con email confirmado no ofrece Reenviar. |
| [26-comercial · Circuito comercial completo](26-comercial.html) | Especificado | Circuito comercial conceptual contrastado con specs en borrador; no se atribuye implementación. |
| [27-presupuestos · Estados y versiones del presupuesto](27-presupuestos.html) | Especificado | Estados, aprobación y deuda conceptual contrastados; no se atribuyen endpoints ni tablas. |
| [27-presupuestos · Efectos de aprobar un presupuesto](27-presupuestos.html) | Especificado | Estados, aprobación y deuda conceptual contrastados; no se atribuyen endpoints ni tablas. |
| [28-proyectos · Etapas de un proyecto](28-proyectos.html) | Especificado | Etapas configurables y cierre con advertencia conforme a spec 004; sin enum implementado inventado. |
| [29-finanzas-compra · Registrar una compra y su costo](29-finanzas-compra.html) | Especificado | Compra genera deuda/costo; cobro cancela deuda y mueve caja atómicamente; diseño conceptual de specs 006/007. |
| [29-finanzas · Registrar un cobro de cliente](29-finanzas.html) | Especificado | Compra genera deuda/costo; cobro cancela deuda y mueve caja atómicamente; diseño conceptual de specs 006/007. |
| [30-monedas-anulacion · Cobro entre monedas](30-monedas-anulacion.html) | Especificado | Dos importes explícitos y anulación con trazabilidad conforme a specs; sin tasa persistida inventada. |
| [30-monedas-anulacion · Anular una operación completa](30-monedas-anulacion.html) | Especificado | Dos importes explícitos y anulación con trazabilidad conforme a specs; sin tasa persistida inventada. |
| [31-cheques · Cheques de terceros](31-cheques.html) | Especificado | Estados representativos de cheques y rechazo compensatorio, sin transición automática depósito/cobro inventada. |
| [31-cheques · Cheques propios](31-cheques.html) | Especificado | Estados representativos de cheques y rechazo compensatorio, sin transición automática depósito/cobro inventada. |
| [32-importacion · Importación y conciliación](32-importacion.html) | Especificado | Importación, duplicados y propuesta de conciliación conforme a spec 008; confirmación manual. |
| [33-reportes · Linaje de reportes y margen](33-reportes.html) | Especificado | Linaje conceptual de reportes; exclusión de anulados/transferencias y previsión de cheques sin duplicarlos. |

Las referencias precisas se encuentran al pie de cada página y en manifest.json. Sus rutas, SHA y rangos de líneas se verifican con `validar.py`, usando `git cat-file -e` y la longitud del blob en ese mismo SHA. No se descarga ni se genera una copia de las fuentes.

**Revisión suplementaria (2026-12-08)**: la fila `suppliers.manage_contact` de 07-permisos, el nodo Terceros de 03-modulos y las tres tablas de terceros de 09-esquema (migración 00011) se contrastaron contra main en `bab1e2d51cda3d1a8534c2c04c456705c826a78e` (spec 003). El resto del atlas sigue en la revisión de referencia hasta la próxima revisión completa.

## Suplemento 004 · cierre documental del núcleo (2026-12-15)

Revisión suplementaria fija: `c89a1db5fcabc385abbf8ca7469e40ac80c8b1a7`, registrada como
`supplement_commit_004` en `manifest.json`. Este registro actualiza solo el alcance de
004; las filas anteriores conservan el estado de sus revisiones históricas. No es una
revisión integral de 001–010 ni una aprobación de 005–010.

| Página / figura | Estado del suplemento | Contraste |
|---|---|---|
| `03-modulos` | Mixto | `internal/app/routes_projects.go` registra las 28 rutas; `internal/project/http_financial.go` mantiene 13 detrás de proveedores no disponibles. El grupo 004/005 distingue núcleo actual de presupuesto previsto. |
| `07-permisos` | Actual | Las rutas operativas exigen `projects.manage`; adjuntos agregan autor/Administrador y lectura administrativa de retirados. Costos conserva permiso exclusivo; la guarda precede a consulta/capacidad. |
| `08-dominio` | Mixto | Project y ProjectNote tienen implementación; monto/cobros/margen, Quote y los tres libros siguen conceptuales. El esquema físico se documenta por separado. |
| `09-esquema` · tres figuras de Proyectos | Actual | Migraciones 00012–00015: seis tablas nuevas; veinte en total, doce figuras en esta página. Campos y DDL contrastados; claves compuestas por empresa, FORCE RLS, historias/notas sin UPDATE/DELETE y retiro/limpieza de adjuntos por columnas autorizadas. Los destinos de FK omitidos se nombran en cada caption. |
| `16-archivos` / `16-archivos-lectura` | Actual, alcance separado | Las secuencias históricas siguen siendo del logo. Las notas nuevas describen Put/COMMIT/reconciliación, lectura autenticada, retiro y barrido de adjuntos reales según ADR-036/037, sin atribuir el barrido a huérfanos sin fila. |
| `23-trazabilidad` | Actual | Se enlazan tareas, diseño, evidencia backend y F604. El estado separa implementación operativa de pendientes de aceptación/verificación. |
| `24-frontend` y `25-navegacion` · figuras base de 001 | Actual dentro de página mixta | El router, los guards y las pantallas de acceso y administración de 001 existen en `web/src/app/router.tsx`; las figuras base pasan de especificadas a actuales. Reemplaza, para estas dos páginas, el estado «Especificado» de las filas históricas de arriba. |
| `24-frontend` · feature e inventario 004 | Actual dentro de página mixta | Router y archivos reales S-24 a S-27/C-17 a C-25. Se distinguen contenedores/vistas homónimos y exports de `ProjectArchiveActions.tsx`. C-26 a C-29 pendientes; aviso de capability inline, sin inventar componente. |
| `25-navegacion` · Proyectos | Actual dentro de página mixta | Cuatro rutas del router; listado/tablero por `view`, secciones en ficha, UUID/filtros no personales en URL y `projectSearch`/retorno en history.state. S-28/S-29 no se anuncian como rutas existentes. |
| `28-proyectos` · núcleo operativo | Mixto | Alta repetible y correcciones por revisión, etapas/historias, notas, adjuntos y archivo/restauración implementados. La figura de etapas original queda como ejemplo conceptual; cobros/cuotas/costos y alta en curso continúan dependientes. |

Límites de F6: núcleo F1–F5 implementado y automatización parcial de F6. F601 conserva pendiente el
recorrido operativo completo por ambos roles; F602/DD-F22, la recuperación de foco en
ficha/notas/archivos para un PR separado; F603 y F604, sus verificaciones en dispositivo real.
La evidencia Chromium emulada y la excepción DD-F24 no cierran el checkpoint F6.
F7–F9, SC-001 financiero y SC-002 siguen abiertos. F602 también conserva pendiente
la paginación del historial de moneda sin ensayo dedicado; reutilizar ProjectHistoryList
no demuestra esa variante.

Operación backend: `docs/operacion-despliegue.md`, sección Proyectos, procedimiento por
canario, verificación automática, señales/runbook, retiro/reintento y registro de
verificaciones. Las filas 2026-12-10 documentan entorno local con PostgreSQL 18/MinIO,
router y servicios reales, logger JSON/middleware de producción (el entorno no es
producción). Proxy/CDN/APM, límites del hosting y alertas están pendientes por no existir
entorno desplegado. La fila histórica del 10/12 sobre la gauge retirada precede a la
reincorporación explícita del 11/12 por ADR-037; no se reescribe ese resultado anterior.
Este cierre leyó esas evidencias y los tests, sin volver a ejecutar pruebas del producto.

La evidencia B603 corresponde a pedidos in-process con PostgreSQL 18 real, sin red/TLS,
200 medidas por operación y 20 calentamientos excluidos; F604 corresponde al entorno
Chromium emulado registrado en su README. Ninguna de las dos acredita producción,
WebKit ni dispositivo físico. La validación del atlas se registra por separado en
`VALIDACION.md`.

Las casillas B609/B610 y el texto de cierre backend de `tasks.md` siguen pendientes en
la revisión fuente, aunque #134 incorporó el barrido y su wiring. Este cierre documental
no vuelve a auditar sus 24 casos/mutaciones ni cambia esas casillas: confirma presencia
del código y las referencias operativas, sin declarar un checkpoint backend nuevo.

## Revisión suplementaria de frontend y CI · 2026-12-15

Revisión fija: `6b2db438e0c0c5625a1a09ec5b68d7d94c376e9b`, registrada como `supplement_commit_frontend_ci` en `manifest.json`.
Para estas ocho páginas reemplaza el estado y las notas de las filas históricas de arriba.

| Página | Estado | Contraste |
|---|---|---|
| `02-arquitectura` | Actual | `cmd/crm/serve.go` sirve la SPA con `web.NewHandler` y arranca el worker con las tareas de `app.PeriodicTasks`. Sin `index.html` en `web/dist`, `web/handler.go` responde 503. |
| `07-permisos` | Actual | `useCan` lee los permisos de la sesión; la matriz no cambia. |
| `10-entorno-local` | Actual | `web/vite.config.ts`: puerto 5173 con HTTPS y proxy de `/api` a 8443. Toolchain go1.27.5 en `go.mod`. |
| `14-recuperacion` | Actual | `useLinkToken` lee `#token=`, reemplaza la URL y conserva el token en el estado del historial. Las secuencias no cambian. |
| `18-contratos` | Actual | Cuatro contratos, un archivo de tipos por contrato, `check-generated.mjs` dentro de `npm run lint` y rutas disjuntas en `schema.test-d.ts`. |
| `19-ci` | Actual | Jobs, dependencias y tiempos de `ci.yml` y `vulncheck.yml`. Ruleset consultado por la API de GitHub el 2026-12-15: seis checks requeridos; Playwright (chromium) se agregó ese día. |
| `20-pruebas` | Actual | Se agrega el nivel de pantallas y componentes, y los E2E pasan a actuales, con Chromium en cada PR y WebKit solo a mano. |
| `23-trazabilidad` | Actual | Solo los checks requeridos: nombraba dos y son seis. El resto conserva la revisión del 2026-12-15 de T-004-F605. |
