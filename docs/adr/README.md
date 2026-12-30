# Registro de decisiones de arquitectura (ADR)

Decisiones estructurales del proyecto. Formato: Contexto, Decisión, Fundamento, Alternativas
consideradas, Consecuencias.

Vistas relacionadas: [arquitectura general](../diagramas/02-arquitectura.html),
[fronteras entre módulos](../diagramas/04-fronteras.html),
[aislamiento entre empresas](../diagramas/06-aislamiento.html) y
[matriz de permisos](../diagramas/07-permisos.html). Cada vista incluye sus fuentes y revisión.

Flujos implementados: [registro](../diagramas/11-registro.html),
[autenticación](../diagramas/12-autenticacion.html),
[usuarios e invitaciones](../diagramas/13-usuarios.html),
[recuperación](../diagramas/14-recuperacion.html),
[outbox](../diagramas/15-outbox.html) y [logos](../diagramas/16-archivos.html).

Desarrollo y operación: [organización del backend](../diagramas/17-backend.html),
[contratos](../diagramas/18-contratos.html), [integración continua](../diagramas/19-ci.html),
[pruebas](../diagramas/20-pruebas.html), [operación y recuperación](../diagramas/21-operacion.html),
[observabilidad](../diagramas/22-observabilidad.html) y
[trazabilidad](../diagramas/23-trazabilidad.html). El
[frontend previsto](../diagramas/24-frontend.html) se presenta como diseño especificado.

Reglas:

- Numeración secuencial compartida por backend y frontend (`NNN-slug.md`); un número nunca se
  reutiliza.
- Un ADR **aceptado no se edita ni se borra**. Si la decisión cambia, se escribe un ADR nuevo que
  lo reemplaza y el anterior pasa a `Superseded by ADR-NNN`.
- Las decisiones locales a una feature van como `DD-n` en el `plan.md` de su spec.
- Estados: `Proposed` (pendiente de aprobación del usuario), `Accepted`, `Superseded by ADR-NNN`.

## Índice

| ADR | Título | Estado | Origen |
|---|---|---|---|
| [001](001-monolito-modular.md) | Estructura del monolito modular (layout, módulos por dominio, fronteras) | Accepted | 001 |
| [002](002-router-http-chi.md) | Router HTTP con chi | Accepted | 001 |
| [003](003-acceso-a-datos-sqlc-pgx.md) | Acceso a datos con sqlc + pgx v5, sin ORM | Accepted | 001 |
| [004](004-migraciones-goose-y-bootstrap.md) | Migraciones con goose embebidas y bootstrap de roles fuera de goose | Accepted | 001 |
| [005](005-aislamiento-tenant-rol-por-empresa-rls.md) | Aislamiento con un rol de PostgreSQL por empresa y RLS forzada | Accepted | 001 |
| [006](006-autenticacion-sesiones-csrf.md) | Sesiones en PostgreSQL, cookie `__Host-` y protección CSRF | Accepted | 001 |
| [007](007-hashing-contrasenas-argon2id.md) | Hashing de contraseñas con argon2id | Accepted (nota 2026-10-12 sobre el orden semáforo → conexión: Accepted) | 001 |
| [008](008-identificadores-uuidv7.md) | Identificadores UUIDv7 | Accepted | 001 |
| [009](009-formato-errores-rfc9457.md) | Errores HTTP RFC 9457 con código estable | Accepted | 001 |
| [010](010-email-outbox-transaccional.md) | Emails con outbox transaccional, worker en el binario y puerto `Mailer` SMTP | Accepted (la clasificación de errores de "Reintentos" la reemplaza ADR-024; nota 2026-10-01) | 001 |
| [011](011-almacenamiento-archivos-s3.md) | Almacenamiento compatible con S3, subida vía backend | Accepted (nota 2026-10-01 sobre la imagen de MinIO: Accepted) | 001 |
| [012](012-estrategia-de-tests.md) | Estrategia de tests (TDD, PostgreSQL real, contrato, aislamiento) | Accepted | 001 |
| [013](013-autorizacion-matriz-permisos.md) | Autorización con matriz estática de permisos por rol | Accepted | 001 |
| [014](014-contrato-openapi-canonico.md) | Contrato OpenAPI 3.1 canónico, handlers a mano, validación en tests | Accepted (nota 2026-10-02 sobre cómo se aplica la validación: Accepted, aprobada por el usuario el 2026-10-02) | 001 |
| [015](015-frontend-stack-y-estructura.md) | Frontend: Vite + React + TypeScript en `web/`, carpetas por feature | Proposed | 001 (frontend) |
| [016](016-componentes-shadcn-tailwind.md) | Componentes con shadcn/ui (Radix) y estilos con Tailwind CSS v4 | Accepted (decisión del usuario; detalles Proposed) | 001 (frontend) |
| [017](017-router-react-router-spa.md) | Router con React Router v8 en modo SPA, variante *data* | Accepted (decisión del usuario; detalles Proposed; v8 desde el 2026-10-15, decisión del usuario: nota 2026-10-15) | 001 (frontend) |
| [018](018-server-state-tanstack-query-openapi.md) | Server state con TanStack Query, cliente openapi-fetch y tipos con openapi-typescript | Accepted (decisión del usuario; detalles Proposed) | 001 (frontend) |
| [019](019-distribucion-spa-embebida-go.md) | SPA embebida en el binario Go, mismo origen que la API | Accepted (decisión del usuario; detalles aceptados el 2026-09-29, ver nota) | 001 (frontend) |
| [020](020-pwa-service-worker-minimo.md) | PWA instalable con service worker mínimo, sin offline | Proposed | 001 (frontend) |
| [021](021-formularios-react-hook-form-zod.md) | Formularios con React Hook Form y Zod atado al contrato | Proposed | 001 (frontend) |
| [022](022-estrategia-de-tests-frontend.md) | Estrategia de tests del frontend (Vitest, Testing Library, MSW, Playwright) | Proposed | 001 (frontend) |
| [023](023-idioma-formato-fechas-dinero-frontend.md) | Idioma, formato de fechas y dinero en el frontend (es-AR, `Intl`, sin punto flotante) | Proposed | 001 (frontend) |
| [024](024-clasificacion-fallos-outbox-y-presupuesto-smtp.md) | Clasificación de fallos de entrega del outbox, presupuesto de tiempo del envío SMTP y aislamiento de fallos por mensaje | Accepted (ADR-025, *Accepted*, reemplaza el último párrafo de §2 y partes de §3; nota 2026-10-01 (b)) | 001 (revisión del PR #8) |
| [025](025-saneamiento-last-error-y-codigo-extendido.md) | `last_error` sin texto del proveedor después del contenido, redacción de secuencias tipo secreto y código extendido leído del texto en todas las fases | Accepted | 001 (tercera revisión del PR #8) |
| [026](026-vulnerabilidades-dependencias-govulncheck.md) | Vulnerabilidades conocidas en dependencias Go con govulncheck (bloqueante en PR y `main`, corrida diaria) | Accepted | 001 (auditoría de `b945373`, unidad bloqueada) |
| [027](027-vulnerabilidades-dependencias-npm.md) | Vulnerabilidades conocidas en dependencias npm del frontend con `npm audit` (producción desde `low`, árbol completo solo `critical`) | Accepted (decisión del usuario, 2026-10-16) | 001 (frontend, cierre de F0) |
| [028](028-configuracion-referenciable-sin-borrado-fisico.md) | Configuración por empresa referenciable: sin borrado físico, claves de sistema estables y alta por migración | Accepted (aprobado por el usuario con el plan de 002, 2026-10-23) | 002 |
| [029](029-representacion-del-dinero.md) | Representación del dinero en la base y en la API: centavos `bigint` + moneda, objeto `Money`, tope 2^53 − 1 | Accepted (aprobado por el usuario con el plan de 002, 2026-10-23) | 002 |
| [030](030-terminologia-configurable-en-la-interfaz.md) | Terminología configurable en la interfaz: nombres personalizados con género, hook `useTerminology` y espera de la lectura al arrancar | Accepted (aprobado por el usuario con `ui.md` de 002, 2026-10-26) | 002 (frontend) |
| [031](031-terceros-roles-como-filas-sin-borrado-fisico.md) | Terceros: agenda única con roles como filas, retiro lógico y contrato con las cuentas corrientes | Accepted (aprobado por el usuario con la spec y el plan de 003, 2026-12-04) | 003 |
| [032](032-busqueda-incremental-normalizada.md) | Búsqueda incremental por texto: normalización en Go, columna de búsqueda y búsqueda por contenido acotada por empresa | Accepted (aprobado por el usuario con la spec y el plan de 003, 2026-12-04) | 003 |
| [033](033-datos-personales-fuera-de-la-url-de-la-spa.md) | Datos personales fuera de la URL de la SPA: el término de búsqueda vive en el estado del historial | Accepted (aprobado por el usuario con `ui.md` de 003, 2026-12-05) | 003 (frontend) |
| [034](034-proyectos-ciclo-de-vida-y-referencias.md) | Proyectos referenciables, archivo, etapas en uso y guardas de cliente | Accepted (aprobado por el usuario, 2026-12-09) | 004 |
| [035](035-autoridad-financiera-y-capacidades-de-proyectos.md) | Autoridad única del libro y activación explícita de capacidades del proyecto | Accepted (aprobado por el usuario, 2026-12-09) | 004 |
| [036](036-adjuntos-privados-y-compensacion-s3.md) | Adjuntos privados, retiro lógico y compensación conservadora de S3 | Accepted (aprobado por el usuario, 2026-12-09) | 004 |
| [037](037-barrido-horario-limpieza-adjuntos-retirados.md) | Barrido horario por empresa que limpia los adjuntos retirados con limpieza pendiente | Accepted (decisión del usuario, 2026-12-10) | 004 (revisión 2 del PR #132) |
| [038](038-presupuestos-documento-inmutable-y-ciclo-de-vida.md) | Emisión inmutable de presupuestos y retiro con historia | Accepted (aprobado por el usuario, 2026-12-28) | 005 |
| [039](039-enlaces-publicos-pdf-capacidad-tenant-revocable.md) | PDF público por capacidad firmada y revocable por empresa | Accepted (aprobado por el usuario, 2026-12-28) | 005 |
| [040](040-generacion-pdf-go-gopdf.md) | Generación local PDF Go con gopdf | Accepted (aprobado por el usuario, 2026-12-28) | 005 |
| [041](041-permisos-comerciales-de-presupuestos.md) | Separación estática de permisos comerciales de presupuestos | Accepted (aprobado por el usuario, 2026-12-28) | 005 |
| [042](042-operaciones-compartidas-y-anulacion-integra.md) | Identidad común de operación y anulación íntegra entre libros | Accepted (aprobado por el usuario, 2026-12-19) | 006 |
| [043](043-consistencia-caja-y-orden-de-locks.md) | Saldos derivados y orden de locks compartido de caja | Accepted (aprobado por el usuario, 2026-12-19) | 006 |
| [044](044-caja-inicial-y-categorias-de-arqueo.md) | Caja efectivo por empresa y categorías de arqueo por sentido | Accepted (aprobado por el usuario, 2026-12-19) | 006 |
| [045](045-libro-por-rol-y-coordinacion-financiera.md) | Libro por rol y coordinación financiera sin segunda autoridad | Accepted (aprobado por el usuario, 2026-12-19) | 007 |
| [046](046-aplicaciones-de-pago-y-costos-al-origen.md) | Aplicaciones estables de pago y costos en el hecho de origen | Accepted (aprobado por el usuario, 2026-12-19) | 007 |
| [047](047-documentos-financieros-privados-y-pdf-local.md) | Evidencia privada posterior y PDF financiero autenticado local | Accepted (aprobado por el usuario, 2026-12-19) | 007 |
| [048](048-guarda-de-vinculos-comerciales-con-cobertura-declarada.md) | Guarda de vínculos comerciales del proyecto con cobertura declarada por módulo | Accepted | 005 (revisión del PR #155); delta de 004 |

Las respuestas de 005 del 2026-12-17 (P-1 B, P-2 A, P-3 B, P-4 A y P-5 A; Operador no aprueba confirmado) no aceptan ADR-038–041. P-1 B exigía diseñar/aprobar primero 006/007 (aprobados el 2026-12-19) y volver luego a revisar/aprobar todo 005 y sus ADR. La revisión del 2026-12-27 alineó 005 con ADR-042…047 sin editarlos: la aprobación es una única `Operation` de 006 con dueño quote y tipo quote_approval, creada por 007 con fuente approved_quote en la misma db.Tx que las cuotas de 004 (ADR-042/045); se anula entera por su tombstone, solo desde la ruta propia de 005 y tras `ApprovalGuard` bajo Project lock; toda reconciliación de 005 espera el Project existente (INV-20 de 007); quote toma sus filas después de projects y antes de CashBook (ADR-043); ADR-040 y ADR-047 comparten el adaptador gopdf candidato. Siguen propuestos ADR-038–041, el resto de la matriz de ADR-041 y los deltas de 004 F 7/F 8 (incluido el retiro del plan al anular).

Los ADR 001–014 quedaron `Accepted` el 2026-09-29, al aprobarse el plan de la spec 001.

Los ADR 015–023 (frontend) se escribieron el 2026-09-29 junto con `specs/001-empresas-usuarios/ui.md`.
Los marcados `Accepted` registran decisiones del usuario; sus detalles y los ADR `Proposed` quedan
pendientes de aprobación.

ADR-024 (2026-10-01) reemplaza solo la clasificación de errores de la viñeta "Reintentos" de
ADR-010; el resto de ADR-010 sigue vigente, por eso ADR-010 no pasa a `Superseded`.

ADR-025 (2026-10-01, `Accepted`) reemplaza solo tres piezas de ADR-024 (de dónde sale el código
extendido, el detalle de las respuestas de la fase `data` y la regla de redacción de `last_error`).
ADR-024 sigue `Accepted` en todo lo demás, con la misma forma de nota que se usó en
ADR-010; no pasa a `Superseded`.

La nota 2026-10-02 de ADR-014 (`Accepted`, aprobada por el usuario el 2026-10-02) precisa cómo se
aplica la verificación de contrato (request validado solo en respuestas `2xx`; `404`/`405` globales
contra `Problem`) sin cambiar la decisión.

ADR-026 (2026-10-14, `Accepted`, aprobada por el usuario el 2026-10-14) cierra la unidad bloqueada
de la auditoría de `b945373`. Aplica a todo el módulo Go; el escaneo de las dependencias del
frontend lo define T-F009.

ADR-027 (2026-10-15; aprobado por el usuario el 2026-10-16) define ese escaneo: `npm audit` en dos
pasadas (producción desde `low`, el árbol completo solo `critical`), en el mismo workflow `vulncheck`
y con el mismo registro de excepciones que ADR-026. ADR-026 no cambia.

La nota 2026-10-15 de ADR-017 (decisión del usuario) pasa React Router de v7 a v8 sin cambiar la
decisión: misma librería, mismo modo *data*, sin loaders, actions ni middleware.

ADR-028 y ADR-029 (`Accepted` el 2026-10-23, aprobados por el usuario junto con la spec y el plan de
002). ADR-028 fija cómo se retira y se referencia la configuración de cada empresa (sin borrado
físico, claves de sistema estables, alta de piezas de sistema por migración) para las specs 004 a
010; su primer uso fuera de 002 es "Ajuste de arqueo" en 006. ADR-029 fija la forma de un importe en
la base y en la API (centavos `bigint` + moneda, `Money` en los componentes compartidos de 001, tope
2^53 − 1); complementa del lado del servidor a ADR-023 (frontend, todavía *Proposed*) sin cambiarlo.
La validación del contrato en los tests pasa a cargar varios contratos (plan de 002, DD-13): es un
detalle de cómo se aplica ADR-014, que no cambia, y no se registró como nota en ADR-014.

ADR-030 (2026-10-23; `Accepted` el 2026-10-26, aprobado por el usuario junto con `ui.md` de 002)
fija cómo la interfaz usa los nombres personalizados de Proyecto, Cliente y Presupuesto: se leen de
la caché (`GET /settings/labels`), el contenido del shell espera esa lectura al arrancar y una
función pura resuelve género, artículos y minúsculas. Rige para toda pantalla con sesión de 003 a
010. Se apoya en ADR-023 (sin librería de i18n) sin cambiarlo.

ADR-031 y ADR-032 (2026-12-04; `Accepted` el 2026-12-04, aprobados por el usuario junto con la spec y
el plan de 003).
ADR-031 fija el modelo de terceros que referencian las specs 004 a 010: una agenda única con los roles
como filas (`party_roles`), sin borrado físico (un tercero se archiva, un rol se quita y se reactiva en
la misma fila), los destinos de FK, el protocolo de locks entre "quitar un rol" y "mover el saldo de su
cuenta corriente", y la interfaz `party.RoleBalances` que 007 va a satisfacer. Aplica a una entidad con
datos personales la misma idea que ADR-028 aplica a la configuración; ADR-028 no cambia. ADR-032 fija
cómo se busca por texto (normalización en Go con `platform/textsearch`, una columna de búsqueda por
campo de texto, coincidencia por contenido acotada por empresa, sin extensiones; el término viaja en
la URL con un requisito de despliegue verificable que impide registrarlo, y los identificadores
completos van en el cuerpo de un `POST` con otro requisito verificable para los cuerpos), con una
compuerta de performance y `pg_trgm` como salida; lo puede reutilizar 004.

La spec 003 (P-1, variante del usuario, 2026-12-04) suma a la matriz de permisos el permiso
`suppliers.manage_contact` (alta y edición de datos de contacto de proveedores, Administrador y
Operador), con su fila en FR-007 de 001 y el contrato de 001 v0.7.0. Es una aplicación del mecanismo
de ADR-013, que no cambia; la lista de 15 permisos de su "Decisión" es la de 001 y no se edita (ADR
aceptado). La matriz vigente es la de `internal/authz` y el enum `Permission` del contrato de 001.

ADR-033 (2026-12-04; `Accepted` el 2026-12-05, aprobado por el usuario junto con `ui.md` de 003) fija que ningún dato personal va en la URL
de la SPA: el término de búsqueda vive en el estado del historial (`location.state`) y los datos que
una pantalla le pasa a otra van por el estado de la navegación; en la URL quedan los ids y los
filtros que no son datos personales. Generaliza DD-F2 y DD-F9 de 001 para las búsquedas de 003 a 010.
No cambia ADR-032, que fija la URL de la API (el término de `GET /api/v1/parties`, con el requisito
de despliegue D-1).

ADR-034, ADR-035 y ADR-036 quedaron Accepted el 2026-12-09 con spec y plan 004: P-1…P-6 A, cliente fijo desde envío y moneda con historia/invalidez de propuestas anteriores, versiones preservadas de cuotas. StageUsage 002 y RoleUsage 003 forman parte de esa aprobación; se implementan en 004 fase 2. No se modifican ADR previamente aceptados ni se aprueban 005–010.

ADR-037 (2026-12-10; `Accepted` por decisión del usuario, opción A de la revisión 2 del PR #132) agrega un barrido horario por
empresa, tarea periódica del `Dispatcher` de `crm serve`, que limpia los objetos de los adjuntos retirados con limpieza pendiente y
devuelve las *gauges* de pendientes. Lista las empresas con `ListTenantIDs` como `crm_worker` y limpia con el rol de cada una, sin
permisos ni migraciones nuevos. Complementa ADR-036 sin reemplazarlo: el pendiente "identificable para reintento por tenant" ahora
también se reintenta solo. Revierte la frase "sin worker" del plan de 004 §12.2.

ADR-042…044 (2026-12-18) quedaron Accepted el 2026-12-19 con spec y plan de 006, aprobados junto con 007; no reemplazan ADR-028/029/035. Se reserva 038…041 de PR #151 para evitar reutilizar numeración de 005. La implementación de 007 debe probar su participación transaccional antes de activar finanzas de 004 o aprobación de 005.

ADR-045…047 (2026-12-18) quedaron Accepted el 2026-12-19 con spec y plan de 007,
aprobados junto con 006: libro por rol/moneda y coordinador completo con caja 006, aplicaciones
estables/costo al origen, evidencia/PDF privados. Producto registrado: P-1 B
(apertura general solo customer/supplier) y P-2…P-9 A, tal cual. No editan ni reemplazan ADR Accepted ni ADR-042…044 de 006; los
deltas de 004/005/009/003/001 se enumeran en plan 007 y siguen propuestos hasta que los
apruebe cada spec; el de 006 ya está incorporado en su diseño. La revisión de 005 del
2026-12-27 incorpora el delta que le corresponde en su propio diseño, todavía Proposed.

ADR-048 (2026-12-28, `Accepted`) nace de la revisión del PR #155 (005 fase 1): instalar presupuestos dejando
`NoCommercialLinks` en la composición hacía que un cambio de moneda del proyecto dejara los borradores en la moneda
anterior. Decide que la guarda `project.CommercialLinks` declara qué módulos cubre (`LinkSource`), que cada módulo
instalado capaz de crear vínculos exige su cobertura al arrancar (quote, el libro de 007 y, cuando exista, cash de 006),
que varios proveedores se combinan en app con un adaptador compuesto y que cada módulo instala su proveedor en la fase en
que puede crear su primer vínculo (para 005, la fase 1: plan 005 DD-16). Agrega un delta aditivo al código de 004 y
precisa el delta «CommercialLinks compuesto» de 004 F 7; no edita ADR-034/035/043 ni los documentos de 006/007.
