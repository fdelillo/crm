# UI (frontend): Empresas, usuarios y roles

**Spec**: [`spec.md`](spec.md) · **Rama**: `001-empresas-usuarios` · **Fecha**: 2026-09-29
**Autor**: `frontend-architect` · **Estado**: Revisión 3 aprobada por el usuario el 2026-10-12; Revisión 4 aprobada por el usuario el 2026-10-13 (P-F10: sí; P-F11: no); enmienda H-16 a la Revisión 4 aprobada por el usuario el 2026-10-13; enmienda DD-F31 *Accepted*, aprobada por el usuario el 2026-10-14; enmienda de versiones del 2026-10-15: React Router 8 por decisión del usuario, regla de versiones y excepción de TypeScript confirmadas por el usuario el 2026-10-15 (P-F12); enmienda de F0 del 2026-10-15: P-F13, P-F14 y P-F15 aprobadas por el usuario el 2026-10-16; enmienda de F1 del 2026-10-16: P-F16, P-F17 y P-F18 aprobadas por el usuario el 2026-10-16; enmienda de F3 del 2026-10-17: P-F19 aprobada por el usuario el 2026-10-17; enmienda de F4 del 2026-10-20: P-F20 aprobada por el usuario el 2026-10-20; enmienda de F6 del 2026-10-21: P-F21 aprobada por el usuario el 2026-10-21; enmienda de F6 del 2026-10-22: P-F22 aprobada por el usuario el 2026-10-22; mantenimiento de la documentación del 2026-10-22, sin cambios de diseño (PR de documentación aprobado por el usuario); enmienda de F7 del 2026-10-22: P-F23 aprobada por el usuario el 2026-10-22 (opción A y detalles (1) a (4)); revisión del PR #45 del 2026-10-23: P-F24 aprobada por el usuario el 2026-10-23 (los puntos (1) a (4), incluido `--destructive-hover`); ajustes de la implementación de P-F24 del 2026-10-23 (S-F16 refutado y su respaldo aplicado; la salida se borra al desmontarse el guard; el guard no lee la sesión durante una salida), revisados por `frontend-architect`, sin cambios de producto; revisión del PR #45 del 2026-10-23: P-F25 aprobada por el usuario el 2026-10-23: A, lista cerrada y corrida manual en WebKit de macOS (escrita por `frontend-architect`)
**Contrato consumido**: [`contracts/openapi.yaml`](contracts/openapi.yaml) **v0.5.0** (**canónico**; el diseño original se hizo contra v0.3.1; la Revisión 3, contra v0.4.3)
**Revisión 1 (2026-09-29)**: respuestas del usuario a P-F1 a P-F5 (§26) y resolución de los
hallazgos H-1 a H-9 por el backend (`plan.md` §18, DD-22 a DD-30, §10.7, contrato v0.3.0). Cambios:
el logo grande se achica en el navegador (§13.11.1, DD-F11, DD-F20, DD-F21); el registro ya no
reintenta sin zona horaria (DD-F10); el `403` de CSRF entra al mapa de errores (§12.2);
invitación vencida, rol de invitados y reinvitación con otro rol (§13.9, §13.10); distribución
alineada con el mux raíz y la tabla de cabeceras del plan (§21); piso de Chrome 112 (NFR-F02).
En esa revisión se reportaron H-10 (cookie `__Host-` en `http://localhost`) y H-11 (tamaño exacto
del límite del logo).
**Revisión 2 (2026-09-29)**: decisiones del usuario sobre H-10 (**HTTPS local con mkcert** en
desarrollo y E2E), H-11 (**2 MiB = 2 097 152 bytes del archivo**) y P-F6 (**todo JPEG se vuelve a
codificar**), ya incorporadas por el backend (`plan.md` DD-24 reescrita, DD-31, INV-23, INV-24,
§10.5.1, §18 segunda tanda; contrato v0.3.1). Cambios: desarrollo y E2E sobre HTTPS, sin
recomendar un navegador (§17, §21.3, DD-F23); sin HSTS en modo local (§21.2);
`LOGO_TARGET_MAX_BYTES` = 2 097 152, el límite exacto (§13.11.1, DD-F22); errores `422`/`400` del
logo por campo `file` (§12.2, §12.3); DD-F21 confirmada (§24); S-F3, P-F6, H-10 y H-11 cerrados
(§25–§27). **Hallazgo nuevo** H-12 (la prueba en un celular real necesita un origen HTTPS accesible
desde el teléfono), en §27.2.
**Revisión 3 (2026-10-12)**: realineación con el backend implementado (Fases 0 a 9 en `main`,
`b945373`; plan §18, tandas 3 a 15; contrato **v0.4.3**). Análisis completo en
[`ui-revision-3.md`](ui-revision-3.md). Ninguna operación ni esquema cambió de forma. Cambios:
`method_not_allowed` en el mapa de errores (§12.1, §12.2); `Retry-After` en el `503` del registro y
esperas cortas en segundos (§12.2, §13.1, DD-F25); tabla de límites de tasa con sus cupos
compartidos (§11.1); semántica de `PATCH /tenant` de DD-43 (§11.1, §13.11, INV-F15); `COMMIT`
incierto del logo de DD-42 resuelto releyendo la empresa (§10.3, §13.11, §14.4, DD-F26); mensajes
de campo según los códigos que el servidor emite de verdad (§12.3, DD-F24); zona guardada siempre
en el selector (DD-F27, S-F11). Sistema visual sin cambios. H-12 sigue abierto; nuevos H-13 a H-15
(§27.2). Preguntas P-F7 a P-F9 y lista de pantallas **dependientes de la revisión 16 del backend**
en §26.
**Revisión 4 (2026-10-13)**: addendum al contrato **v0.5.0** (decimosexta revisión del backend,
aprobada el 2026-10-12: DD-44 a DD-49, [`revision-16-auditoria.md`](revision-16-auditoria.md)).
Cierra la lista "Dependiente de la revisión 16" de la Revisión 3 y aplica P-F8 con el default
aprobado. Cambios: invitar exige el email confirmado (BR-F05, BR-F14 nueva; S-07, S-09 y S-10;
DD-F28; INV-F16); `email_not_verified` en el mapa de errores, distinto de `forbidden` (§12.2,
§12.4); `429` con `Retry-After` en invitar, reenviar invitación y reactivar, y cupos de DD-48 y
DD-49 en la tabla de límites (§11.1, DD-F29); el `429` del registro no distingue el cupo por IP del
global (§13.1, DD-F29); el reenvío de la confirmación tiene cupo por usuario y responde `202` sin
enviar (§13.5, §13.13, DD-F30); confirmar un restablecimiento también confirma el email (BR-F05).
Sistema visual sin cambios (el aviso nuevo reutiliza `FormAlert`). Preguntas nuevas P-F10 y P-F11
con default (§26); hallazgo H-16 (§27.2).
**Revisión 4, enmienda H-16 (2026-10-13)**: aprobada por el usuario el 2026-10-13. El backend
adoptó H-16 como enmienda de la decimosexta revisión ([`revision-16-auditoria.md`](revision-16-auditoria.md)
§3.7; plan DD-46 (3) y DD-9). El contrato sigue en v0.5.0 y los tipos generados no cambian: el
`429` del reenvío ya estaba declarado. Sin cupo por usuario (3 de ráfaga y 1 cada 20 min), el
reenvío de la confirmación responde `429 rate_limited` con `Retry-After` (hasta 1200 s) en lugar
de `202` sin enviar, y un `202` siempre envía (salvo con el email ya confirmado). Cambios: DD-F30
reemplazada, así que sale la línea "Si lo pediste varias veces, esperá unos 20 minutos." de C-01,
S-05 y el aviso W (§13.5, §13.9, §13.13); el `429` del reenvío viene del cupo por IP o del cupo por
usuario, y con los dos agotados el reintento puede traer una segunda espera, que la UI no promete
evitar (§11.1, §12.2, DD-F29); H-16 resuelto (§27.2). Sin cambios en P-F7 (el reset sigue con
`202`), DD-F25 (ya formatea 1200 s como "20 minutos") ni el sistema visual.
**Revisión 4, enmienda DD-F31 (2026-10-14, *Accepted*: aprobada por el usuario el 2026-10-14)**: el reenvío de la confirmación a un email
ya confirmado responde `202` sin enviar (contrato v0.5.0; `ResendEmailVerification`), y con un
`/me` viejo C-01, el aviso W y S-05 decían "Listo, te lo reenviamos". Tras el `202` se vuelve a
pedir `/me` y el texto sale de esa lectura; S-05 no ofrece reenviar si el email ya está confirmado
(DD-F31, INV-F17; §10.3, §11.1, §13.5, §13.9, §13.13, §15). Sin cambios en el backend ni en el
contrato. Además, el backend tiene las Fases 0 a 10 en `main` (`c7692bd`): §0, §11.1, §26, §27.1 y
RF-16 dejan de decir que la Fase 10 falta.
**Enmienda de versiones (2026-10-15)**: al arrancar la Fase F0, la regla "la última estable de
cada librería" chocó con dos *peer dependencies*. (1) **React Router 8** (8.4.0): el usuario
decidió adoptarlo en lugar de v7 (nota 2026-10-15 de ADR-017). Es la misma librería y el mismo
modo *data*, con las mismas APIs que usa este documento (`createBrowserRouter`, `lazy`,
`ErrorBoundary`, `useBlocker`, `<ScrollRestoration />`, `createMemoryRouter`). `RouterProvider` se
importa de `react-router/dom` y `react-router-dom` ya no existe. El middleware siempre activo y el
`context` nuevo de los loaders no tocan este diseño, que no usa `loader`, `action` ni `middleware`.
Pide React ≥ 19.2.7, Node ≥ 22.22.0 y `lib` ES2022, y el stack los cumple. (2) **TypeScript 5.9.3**
en lugar de 7.0.2: `openapi-typescript` 7.13.0 pide `typescript ^5.x` y `typescript-eslint` 8.71.2
pide `>=4.8.4 <6.1.0`. La regla pasa a "la última estable compatible con las *peer dependencies*
del conjunto, sin `--force` ni `--legacy-peer-deps`", con la excepción registrada en `tasks.md`
(Frontend, convenciones). Cambian §0, §22, §26 (P-F12, con default), §28 (RF-1), §29 y §30.
Ninguna pantalla, estado, regla ni caso de test cambia; T-F001 y T-F006 suman verificaciones.
Sistema visual sin cambios.
**Enmienda de F0 (2026-10-15; P-F13, P-F14 y P-F15 aprobadas por el usuario el
2026-10-16)**: tres pendientes de la implementación y
la revisión de F0 (`main` en `de4d951`). (1) **Vulnerabilidades de npm** (ADR-027 nuevo; resuelve la
fila T-F009 ↔ ADR-026): `make web-vuln` corre `npm audit` en dos pasadas. La de producción bloquea
desde `low`; la del árbol completo bloquea solo `critical` y lista el resto. Corre como job
`make web-vuln` del workflow `vulncheck` (PR, `main` y corrida diaria), obligatorio en el ruleset
de `main` una vez mergeado. Las excepciones van al registro de ADR-026. Las 7 altas de la cadena de
`shadcn` (`braces`, sin versión corregida) quedan informadas en el log y no bloquean. (2) **`401`
con cambios sin guardar** (DD-F32, INV-F18): el aviso de salida de S-11 nunca frena la navegación de
sesión vencida. Todo bloqueo de salida pasa por `useUnsavedChangesGuard`, y el login avisa que se
perdieron los cambios. (3) **Log del `503` de la SPA sin compilar** (H-17, para el
`backend-architect`): propuesta de bajarlo a `WARN` desde `internal/app`, sin tocar `web` ni
`depguard`. Cambian §5, §9.2, §12.4, §13.2, §13.11, §15.4, §21, §24, §25, §26, §27.2, §28, §29 y §30.
Tareas: T-F010 y T-F011 nuevas; cambian T-F103, T-F105, T-F301, T-F602 y T-F605. Sistema visual
sin cambios (la línea nueva del login reutiliza la zona C).
**Enmienda de F1 (2026-10-16; P-F16 aprobada por el usuario el 2026-10-16)**: dos huecos que
aparecieron al implementar T-F101/T-F102 (`api/errorMessages.ts`). (1) **`token_invalid` sin
variante de contexto**: §12.2 solo tenía los textos del restablecimiento, la verificación y la
invitación. Para `generic` y cualquier contexto sin variante propia: "Este enlace ya no sirve." /
"Pedí uno nuevo."; los tres textos específicos no cambian. (2) **`formatRetryAt` en F1**: el texto
de `login_locked` (§12.2) necesita la hora de §13.2 y el mapa de mensajes es de F1, pero el helper
estaba en T-F302 (F3). Pasa a T-F102, con la firma de §15.4 y las reglas de §13.2; T-F302 lo usa y
no lo reimplementa. Cambian §12.2, §15.4 y §26. Tareas: cambian T-F101, T-F102 y T-F302. Sistema
visual sin cambios.
**Enmienda de F1, P-F17 (2026-10-16; aprobada por el usuario el 2026-10-16)**: cuatro puntos de
`login_locked` que dejó abiertos P-F16. (1) Sin `Retry-After`, el texto va sin hora: "…Podés volver
a intentar en unos minutos o restablecer tu contraseña ahora." (2) `minutes` de `formatRetryAt` son
minutos de reloj entre ahora truncado al minuto y la hora mostrada, mínimo 1, así la hora y los
minutos no se contradicen; con 1, "(en 1 minuto)". (3) `LockedNotice` recibe `title` y
`description` ya armados por `messageForError(error, 'login')`, no una `Date`: una sola fuente del
texto. (4) INV-F12 se alinea con ADR-023: sin sesión se usa la zona del navegador. Cambian §9.2,
§12.2, §13.2, §15.1, §15.4 y §26. Tareas: cambian T-F101, T-F301 y T-F302. Sistema visual sin
cambios.
**Enmienda de F1, P-F18 (2026-10-16; aprobada por el usuario el 2026-10-16)**: cuatro puntos de la
revisión de código de F1 (vuelta 2). (1) **Refetch fallido de `/me` con la sesión en caché**:
`RequireSession` muestra el error a pantalla completa solo sin sesión en caché (`isLoadingError`);
si falla un refetch (`isRefetchError`), el shell y la pantalla siguen montados, sin aviso. (2) **Hora
estable de `login_locked`**: `ApiError` registra el instante de recepción (`receivedAt`) y
`messageForError` calcula la hora con ese instante, no con el reloj del render. (3) **DropdownMenu y
chunks**: DropdownMenu entra con el shell (menú del usuario) y `AppShell` se carga con `lazy` (grupo
2 de §23): `/login` no descarga Radix DropdownMenu. (4) **Título de la pantalla de error de
render**: "Algo salió mal al mostrar esta pantalla · CRM" y foco en su `<h1>`, también si falla el
chunk de la primera pantalla; sin sesión, toda pantalla termina en "· CRM", como ya decía §13.
Cambian §6.4, §11.3, §12.1, §13, §13.2, §15.4, §23 y §26. Tareas: cambian T-F005, T-F101, T-F102,
T-F104, T-F105, T-F106, T-F107, T-F301 y T-F302. Sistema visual sin cambios.
**Enmienda de F3, P-F19 (2026-10-17; aprobada por el usuario el 2026-10-17)**: cuatro puntos de la
revisión de código de F3 (PR #38). (1) **Queries compartidas en `api/`**: `useTenant` (con
`logoUrl`) vive en `api/tenant.ts` y `useIndustryTemplates` en `api/industryTemplates.ts`, porque las
usan el shell y más de una feature; `features/tenant/api.ts` y `features/auth/api.ts` las
reexportan. §9.1 mandaba lo compartido a `components/` o `lib/`, donde no puede vivir un hook de
red. (2) **Forma del catálogo**: `useIndustryTemplates` devuelve `{ items: IndustryTemplate[] }`,
como dice §11.1; §15.4 decía `IndustryTemplate[]`. (3) **Espera del `503` con `Retry-After`**: la
regla de DD-F25, la misma de `rate_limited` (menos de 60 s, "unos segundos"; 60 s, "1 minuto"; más,
`ceil(s/60)` minutos); sin cabecera, "unos minutos", como antes. §12.2 solo preveía "unos segundos"
o "unos minutos". (4) **Redacción de una fila de T-F101** (hora estable de `login_locked`, P-F18).
El código de F1 a F3 ya cumple los cuatro puntos. Cambian §9.1, §12.2, §15.4, §22 y §26. Tareas:
cambian T-F101, T-F107, T-F203 y T-F205. Sistema visual sin cambios.

**Enmienda de F4, P-F20 (2026-10-20; aprobada por el usuario el 2026-10-20)**: tres puntos de la
revisión 1 del PR #39. (1) **Marca del aviso C-01**: `crm.verifyBanner.dismissed` = `'true'`, clave
fija y sin el email (el código guardaba `email-verification-dismissed:{email}`, que sobrevivía al
logout). Vive en `lib/verifyBannerDismissal.ts` y la borran los mismos puntos que vacían la caché
por cambio de sesión (INV-F03), así otra cuenta en la misma pestaña ve su aviso. (2) **Props de
C-01 y del aviso W**: `resendStatus` y `errorMessage`, que es el objeto de
`messageForError(error, 'resendVerification')` tal cual (título obligatorio, descripción y, en W,
`retryable`), nunca un texto suelto: con uno solo se perdía el título del `429` (DD-F29). (3)
**INV-F19**: todo mensaje con anuncio cortés que aparece sin mover el foco se escribe en una
`LiveRegion` montada y vacía antes que su texto; los `role="alert"` pueden nacer con su texto.
Corrige C-01, S-05 y C-02, y fija W y "Preparando la imagen…". T-F705 suma NVDA, porque VoiceOver
anuncia igual las regiones que nacen con texto y no detecta el defecto. Cambian §8, §9.2, §10.1,
§13.5, §13.9, §13.11, §13.13, §15.1, §15.4, §17, §18, §22, §26 y §29. Tareas: cambian T-F106,
T-F404, T-F405, T-F406, T-F502, T-F505, T-F506, T-F603, T-F703 y T-F705. Sistema visual sin
cambios.

**Enmienda de F6, P-F21 (2026-10-21; aprobada por el usuario el 2026-10-21)**: huecos y desviaciones
de la implementación de F6 (PR #43) y los hallazgos 1 y 2 de su revisión 1. (1) **Textos**: diálogo
de "Quitar" ("¿Quitar el logo?") y aviso de salida ("Si salís ahora, se pierden los cambios que
todavía no se guardaron."; "Quedarme" / "Salir", destructivo), con su foco; región "Cargando los
datos de tu empresa"; secciones "Logo" y "Datos"; grupos "Argentina" y "Otras zonas". (2)
**DD-F27 revisada**: "Argentina" suma los seis nombres anteriores de las zonas del país
(`America/Buenos_Aires` y otros), porque algunos navegadores los listan en lugar de
`America/Argentina/*`; la zona guardada que `Intl` no lista va primera en su grupo. (3) **DD-F26
revisada**: una subida incierta solo es éxito si el logo vigente tiene los bytes enviados, porque
`updated_at` también cambia con un `PATCH` de otra sesión. (4) **Preparación del logo**: se lee el
archivo entero (≤ 20 MiB = 20 971 520 bytes) después de mirar su tamaño, como el servidor; la
escalera omite pasos repetidos y un paso que falla cuenta como que no entró; `resized` (y "Lo
achicamos") si el original rompía los límites o el primer paso no entró. (5) **Firmas**:
`LogoUploaderProps.error` es un `UserMessage` con `onRetry?`; `ConfirmDialogProps.cancelLabel?`;
`tenantQuery`; `lib/companyInitials.ts`; `features/tenant/timezones.ts`. `unknown` sigue siendo
`unsupported_format` (T-F604 sobre T-F603). Cambian §7, §9.1, §11.1, §13.11, §13.11.1, §14.4, §15.1,
§15.2, §15.4, §22, §24, §25, §26 y §29. Tareas: cambian T-F602, T-F603, T-F604 y T-F605. Sistema
visual sin cambios.

**Enmienda de F6, P-F22 (2026-10-22; aprobada por el usuario el 2026-10-22)**: hallazgos 1 y 2 de la
revisión 2 del PR #43. (1) **DD-F33 nueva e INV-F20**: los cambios de la empresa (`PATCH /tenant`,
`PUT` y `DELETE /tenant/logo`) salen de a uno, en el orden en que se pidieron (un `scope` compartido
de TanStack Query), y cada respuesta que se escribe en `['tenant']` cancela antes las lecturas en
vuelo. Con el logo subiéndose, una respuesta vieja del `PUT` podía pisar la del `PATCH` durante los
5 minutos de `staleTime`. Nada se bloquea y no hay textos nuevos: "Guardando…" o "Subiendo logo…"
aparecen desde el toque y el request sale cuando termina el anterior. (2) **DD-F27 revisada**: si la
zona guardada no está en la lista de `Intl`, la opción que es la misma zona con otro nombre no se
muestra; `ARGENTINA_LEGACY_ZONES` pasa a ser un mapa con los siete enlaces argentinos de IANA. (3)
§10.3 corrige la fila del error incierto del logo, que relee con `fetchQuery` y no invalida. S-F15
nuevo. Cambian §9.2, §10.3, §13.11, §14.4, §15.4, §24, §25, §26 y §29. Tareas: cambian T-F602,
T-F603 y T-F605. Sistema visual sin cambios.

**Mantenimiento de la documentación (2026-10-22; PR de documentación aprobado por el usuario)**:
correcciones que quedaron de la revisión del PR #43. No cambian comportamiento ni decisiones, así que
no llevan id de enmienda. (1) **Qué restaura `cancelQueries`**: en TanStack Query 5.104.3,
`setQueryData` escribe con `manual: true` y reemplaza el estado que restaura el `revert`, así que
cancelar antes o después de escribir deja la misma respuesta en la caché. S-F15 dice qué restaura
cada orden; DD-F33 e INV-F20 explican por qué se sigue cancelando antes y que, para las pruebas de
comportamiento, el orden inverso es un mutante equivalente; DD-F33 dice por qué no se agrega un test
que espíe el orden de las llamadas. (2) §15.4 documenta la firma real de `useTenant` (`enabled`, que
el shell apaga al cerrar sesión) y `logoVersion`. (3) §22 suma los archivos de código de
`features/tenant/` y de `src/test/` que no figuraban, y aclara que en `src/` el árbol no lista los
tests que viven junto al código. Cambian §9.2, §15.4, §22, §24, §25, §26 y §29. Tareas: cambia la
entrada "P-F22 implementada" de `tasks.md`. Sistema visual sin cambios.

**Enmienda de F7, P-F23 (2026-10-22; opción A y detalles (1) a (4) aprobados por el usuario el
2026-10-22)**: T-F702 encontró que un Operador al que otro Administrador desactiva
con la sesión abierta, al navegar sin recargar a `/settings/users`, veía "No tenés acceso a esta
sección" en lugar de "Tu sesión se cerró. Ingresá de nuevo para seguir.": `RequirePermission`
decidía solo con el permiso en caché y no pedía `/me`, aunque el backend ya había revocado la sesión
(DD-41). (1) **DD-F34 nueva e INV-F21**: si al entrar a una ruta con permiso (montaje del guard o
cambio de pathname) el permiso en caché está denegado, el guard relee `/me` una vez y se une a una
lectura que ya esté en curso. Hasta tener la respuesta muestra "Comprobando tu acceso…". Con `401`
va al login con `reason=session_expired` (§12.4), con el permiso muestra la pantalla, sin el permiso
"Sin permiso", y con un error de red o `5xx` una pantalla de error con "Reintentar". (2) §6.4.1 y
§14.5 nuevas con el contrato y la secuencia. (3) Se cierra el bloque Mermaid de §14.4, al que le
faltaba la línea de cierre y se tragaba el comienzo de §15. Cambian §6.4, §9.2, §10.1, §12.4, §13.9,
§14.4, §14.5, §15.3, §15.4, §17, §24, §26 y §29. Tareas: cambian T-F702 (la fila de la desactivación
queda más precisa, sin relajarse), T-F704 (evidencia del LCP de `/login`, sin cambiar NFR-F03) y
T-F707 (la corrección con sus tests), y la trazabilidad. Sistema visual sin cambios: el indicador
reutiliza el spinner de la pantalla de arranque.

**Revisión del PR #45, P-F24 (2026-10-23; aprobada por el usuario el 2026-10-23 (los puntos (1) a (4), incluido `--destructive-hover`))**: hallazgos de la revisión
de código de la parte de F7 que implementó Codex. (1) **`RequireSession` sin salida** (DD-F35 nueva,
INV-F22): el estado `wasAuthenticated` de `8d85615` esperaba una navegación que el manejador global
no hacía si la sesión desaparecía después de un `queryClient.clear()` que no era suyo (su marca era
por query), y la pantalla quedaba en "Cargando…" hasta recargar. Toda salida de sesión (vencida,
cerrada o tras restablecer la contraseña) pasa por una sola función, `exitSession`, con un solo
registro por `QueryClient` que dice si la pestaña presentó una sesión y cuál es la salida en curso;
`RequireSession` decide con ese registro y no con el estado del router (§6.4.2). (2) **Cerrar sesión
con cambios sin guardar**: el aviso de S-11 frenaba la navegación después del `204`, con la sesión
ya cerrada, y "Quedarme" dejaba la pantalla montada sin sesión (ya pasaba en `main`). El aviso va
**antes** del `POST /auth/logout`, y ninguna salida de sesión pasa por él (INV-F18 ampliada; §13.8).
(3) **Lighthouse**: la "Enmienda de versiones de F7", escrita por el implementador sin aprobación,
sale de este documento: Lighthouse es una herramienta de CI en su última estable, no una excepción a
la regla de versiones. Queda en T-F704, con versión exacta en `package.json`. (4) **Hover del
botón**: `--primary-hover` y `--destructive-hover` (§19.1, INV-F23) en lugar de `hover:bg-blue-700`
y de la opacidad sobre el color base, que baja el contraste del texto a ~4,3:1. Cambian §6.1, §6.4,
§6.4.1, §6.4.2 (nueva), §9.2, §10.1, §12.4, §13.4, §13.8, §15.3, §15.4, §19.1, §22, §24, §25, §26,
§28 y §29. Tareas: cambian las convenciones (versiones) y T-F704; T-F707 suma dos bloques, y cambia
la trazabilidad. Ningún test existente cambia. Sistema visual: dos tokens nuevos de hover; el aviso
de cerrar sesión reutiliza `ConfirmDialog` con los textos del de S-11.

**Ajustes de la implementación de P-F24 (2026-10-23; revisados por `frontend-architect`, sin
cambios de producto)**: tres desvíos del texto que encontró la implementación, aceptados. (1)
**S-F16 refutado**: con el chunk de `/login` pendiente, la promesa de una navegación interrumpida se
resuelve recién cuando llega el chunk. La salida termina con `router.subscribe` (`navigation.state
=== 'idle'`), y la promesa queda de respaldo. (2) **Llegada al login**: el router publica `/login`
antes de que React desmonte la pantalla protegida, así que la salida se borra cuando se desmonta el
último `RequireSession`, no cuando el router publica la ruta. (3) **Sin lecturas durante una
salida**: `RequireSession` se parte en dos, y la parte que lee `['session']` no existe mientras hay
una salida, así que no sale ningún `GET /me` hasta el login. Además, `clear()` ya cancela las
lecturas en vuelo (sin `cancelQueries` antes de la salida), y `ConfirmDialog` entra al chunk del
shell. Cambian §6.4.2, §9.2 (INV-F22), §10.1, §15.4, §23, §24 (DD-F35), §25 (S-F16), §28 (RF-19) y
§29. Tareas: cambian T-F707 (G1, G6, tests existentes, mutaciones y refactor) y la trazabilidad.
Ningún test existente cambia.

**Revisión del PR #45, P-F25 (2026-10-23; aprobada por el usuario el 2026-10-23: A, lista cerrada y corrida manual en WebKit de macOS)**: en WebKit de macOS, el
JPEG del logo que vuelve a codificar la SPA sale con un `APP1`/`Exif` de 76 bytes que agrega el
codificador de Apple (ImageIO). No trae datos de la foto: la orientación ya está en los píxeles y el
GPS no sobrevive. Pero INV-F13 dice "nunca conserva metadatos", y el celular real es Safari de iOS,
con el mismo codificador. El E2E de T-F706 lo detecta en macOS. En CI (Chromium y WebKit de Linux)
pasa, porque esos codificadores no agregan nada. **DD-F36 (nueva)**: `encodeBitmap` pasa todo JPEG
por `withoutJpegMetadata` (`logo/jpegMetadata.ts`, pura), que antes del primer `SOS` deja solo `APP0`
(JFIF), `APP2` (ICC) y `APP14` (Adobe). INV-F13 conserva su sentido y se precisa. Cambian BR-F13,
INV-F13, §13.11.1, §15.4, §22, §24 (DD-F21 y DD-F36), §25 (S-F7 y S-F17, nuevo), §26 (P-F25), §28
(RF-9) y §29; `research.md` suma una fila. Tareas: T-F706 suma aserciones y una corrida en WebKit de
macOS, T-F707 suma un bloque, y cambian "qué se sustituye" y la trazabilidad. Ningún test existente
cambia.

| Archivo | Contenido |
|---|---|
| `ui.md` (este) | Pantallas, navegación, rutas, modelo de estado, matriz de estados de UI, errores, componentes, accesibilidad, sistema visual, PWA, distribución, `DD-F…` |
| [`research.md`](research.md) §Frontend | Alternativas evaluadas (`R-F01…`) |
| [`tasks.md`](tasks.md) §Frontend | Plan TDD del frontend (`T-F…`) |
| [`docs/adr/`](../../docs/adr/README.md) | ADR-015 a ADR-023: decisiones base del frontend |

---

## 0. Contexto y validación del stack

**Greenfield en frontend**: no hay código ni `package.json`. El backend de 001 está
**implementado** (Fases 0 a 10 en `main` al 2026-10-14, `c7692bd`; ADR-001 a ADR-014, ADR-024 y
ADR-025, y las dieciséis tandas del §18 del plan: la decimosexta, con la enmienda H-16, es la Fase
10, que entró con el PR #20, `e8112b7`) y su contrato OpenAPI (v0.5.0) es la restricción más dura
de este diseño.

Diseño sobre este stack (decisiones del usuario marcadas con **(u)**; el resto son defaults
propuestos, cada uno con su ADR):

| Aspecto | Decisión | ADR |
|---|---|---|
| Lenguaje | React + TypeScript (constitución). TypeScript **5.9.3**, excepción a la regla de versiones mientras `openapi-typescript` y `typescript-eslint` no acepten TS ≥ 6 (enmienda de versiones, 2026-10-15; `tasks.md`, Frontend, convenciones) | — |
| Build | Vite (última estable, ≥ 8), SPA sin SSR, código en `web/` | ADR-015 |
| Componentes y estilos | **shadcn/ui (sobre Radix) + Tailwind CSS v4 (u)** | ADR-016 |
| Router | **React Router v8 en modo SPA/librería (u)**, variante *data* (`createBrowserRouter`; `RouterProvider` de `react-router/dom`). v8 desde el 2026-10-15 (u); el diseño original era sobre v7 | ADR-017 (nota 2026-10-15) |
| Server state y cliente | **TanStack Query v5 + openapi-fetch, tipos con openapi-typescript (u)** | ADR-018 |
| Distribución | **SPA embebida en el binario Go (`go:embed`), mismo origen que `/api/v1`; proxy de Vite en desarrollo (u)**; montaje, cabeceras y gzip aprobados (plan DD-22, DD-29); **desarrollo y E2E sobre HTTPS local con mkcert (u, H-10, plan DD-24)** | ADR-019 |
| PWA | Manifest + service worker mínimo escrito a mano, sin offline | ADR-020 |
| Formularios | React Hook Form + Zod | ADR-021 |
| Tests | Vitest + Testing Library + MSW; Playwright para E2E (Chromium en cada PR, WebKit antes de liberar) | ADR-022 |
| Idioma y formato | es-AR sin librería de i18n; `Intl` con la zona horaria de la empresa; dinero en centavos formateado sin `float` | ADR-023 |

**Arquetipo**: *SPA con sesión* (rutas protegidas, server state, navegación) con un componente de
*flujos por enlace* (reset, verificación, invitación: la pantalla arranca desde un email con un
token de un solo uso). El panel inicial de 001 es mínimo: las specs siguientes lo llenan.

---

## 1. Resumen ejecutivo

Una SPA React servida por el mismo binario Go que la API, desde el mismo origen, así la cookie de
sesión (`HttpOnly`) viaja sola y el cliente nunca toca un token. Todo dato del servidor vive en la
caché de TanStack Query y se obtiene con un cliente tipado (openapi-fetch) cuyos tipos se generan
del contrato canónico; no hay store global. Un único manejador convierte cualquier `401
unauthenticated` en "tu sesión se cerró" y vuelve al login recordando la pantalla. Cada `code` de
error del contrato tiene su mensaje en español rioplatense y su comportamiento, y el compilador
obliga a cubrir los códigos nuevos. La interfaz es mobile-first (barra de navegación inferior en el
celular, lateral en escritorio), accesible (WCAG 2.2 AA) e instalable como PWA, con un service
worker que **nunca** cachea la API y solo muestra una página de "sin conexión". El logo se prepara
en el navegador (se achica si hace falta y se le quitan los metadatos de la foto) antes de subirlo;
los límites del servidor siguen siendo la autoridad. Desarrollo y E2E corren sobre HTTPS local, así
la cookie es la misma que en producción en cualquier navegador.

---

## 2. Constitution Check (frontend)

| Principio | Estado | Cómo se cumple |
|---|:---:|---|
| **I. Simplicidad** | ✅ | Registro y aceptación de invitación en **una pantalla** cada uno. Sin store global, sin i18n, sin SSR, sin librería de PWA ni de imágenes (el logo se procesa con APIs nativas del navegador). Invitar es una página simple (no un modal). Mensajes en lenguaje de negocio ("Tu sesión se cerró", no "401"). |
| **II. Genérico por configuración** | ✅ | El rubro se elige de `GET /industry-templates` (datos). Ninguna pantalla tiene texto o lógica de un rubro. |
| **III. Aislamiento** | ✅ (N/A cliente) | El cliente no decide nada de aislamiento. Al cerrar o perder la sesión se **vacía toda la caché** (INV-F03). El logo usa una URL versionada y el backend lo revalida siempre con un `ETag` por objeto (DD-23 del plan), así un celular compartido no muestra el logo de otra empresa. |
| **IV. Integridad del dinero** | ✅ (N/A en 001) | 001 no muestra importes. ADR-023 fija para las specs siguientes: centavos enteros + moneda, formateo sin aritmética de punto flotante, nunca se suman monedas distintas en el cliente. |
| **V. SDD** | ✅ | Diseño derivado de `spec.md` + `plan.md` + contrato. Escenarios Dado/Cuando/Entonces trazados a tareas `[T]`. |
| **VI. Tests primero** | ✅ | Todas las fases del frontend son TDD; los tipos del cliente se derivan del contrato y el lint falla si están desactualizados. |
| **VII. Mobile-first / PWA** | ✅ | Diseño base 360×640, mínimo 320 px; objetivos táctiles ≥ 44 px; PWA instalable; **sin offline**; el logo acepta fotos del celular y las achica. |

---

## 3. Usuarios y contexto de uso

| Perfil | Dispositivo y situación | Consecuencia de diseño |
|---|---|---|
| Dueño que se registra (Administrador) | Celular, a veces en el taller, atención parcial; quiere entrar "ya" (SC-001: < 3 min) | Un solo formulario, 6 campos, teclado adecuado por campo, gestores de contraseñas y pegado permitidos |
| Administrador que gestiona usuarios y datos | Celular o PC de oficina | Listas como tarjetas en el celular; acciones con confirmación; lateral en escritorio; el logo puede ser una foto sacada con el celular |
| Operador invitado | Abre la invitación desde el email o WhatsApp en el celular | La invitación abre una pantalla que explica a qué empresa y con qué rol entra; define nombre y contraseña ahí mismo |
| Cualquiera en obra | Señal intermitente, sol, manos ocupadas | Aviso de "sin conexión", botones grandes, alto contraste, sin gestos obligatorios |

### Lenguaje de la interfaz (alineado con `docs/glosario.md`)

| Concepto (glosario) | Texto en la UI | No usar |
|---|---|---|
| Empresa (`Tenant`) | "empresa", "Datos de la empresa" | "tenant", "organización" |
| Usuario (`User`) | "usuario" | "cuenta" (salvo "cuenta" en "¿Ya tenés cuenta?") |
| Rol `admin` / `operator` | "Administrador" / "Operador" | "admin", "operator" |
| Estado `invited` / `active` / `disabled` | "Invitado" / "Activo" / "Desactivado" | "pendiente", "bloqueado" |
| Invitación | "invitación" | "link de acceso" |
| Sesión | "sesión" ("Cerrar sesión", "Tu sesión se cerró") | "token", "login" |
| Plantilla de rubro | Etiqueta "Rubro de tu empresa" + ayuda "Precargamos la configuración típica de tu rubro" | "template" |
| Moneda base | "Moneda base" + ayuda | "moneda funcional" |
| Verificación de email | "Confirmá tu email" | "verificar la dirección" |

---

## 4. Inventario de pantallas

| ID | Pantalla | Ruta | Acceso | Propósito | Historia |
|---|---|---|---|---|---|
| S-01 | Registro | `/signup` | Solo sin sesión | Crear empresa + primer Administrador eligiendo rubro y moneda base | US-1 |
| S-02 | Ingresar (incluye el estado **bloqueo temporal** y el de usuario desactivado) | `/login` | Solo sin sesión | Iniciar sesión | US-2.1, US-2.2 |
| S-03 | Olvidé mi contraseña | `/forgot-password` | Solo sin sesión | Pedir el enlace de restablecimiento (o la reemisión de la invitación, DD-20) | US-2.3 |
| S-04 | Restablecer contraseña | `/reset-password#token=…` | Público | Definir una contraseña nueva con el enlace del email | US-2.3 |
| S-05 | Confirmar email | `/verify-email#token=…` | Público | Verificar el email con el enlace | US-1.3 |
| S-06 | Aceptar invitación | `/accept-invitation#token=…` | Público | Ver a qué empresa invitan y definir nombre y contraseña | US-3.2 |
| S-07 | Panel inicial | `/` | Sesión | Bienvenida, empresa, rubro y primeros pasos | US-1 (prueba independiente) |
| S-08 | Ajustes | `/settings` | Sesión | Menú de ajustes según permisos + cerrar sesión | US-2 (cerrar sesión), FR-007 |
| S-09 | Usuarios | `/settings/users` | Sesión + `settings.manage` | Listar, cambiar rol, desactivar, reactivar, reenviar invitación | US-3, FR-005 |
| S-10 | Invitar usuario | `/settings/users/invite` | Sesión + `settings.manage` | Invitar (o reinvitar) un email con un rol | US-3.1 |
| S-11 | Datos de la empresa | `/settings/company` | Sesión + `settings.manage` | Editar datos fiscales y de contacto, zona horaria y logo | US-4 |
| S-12 | No encontrado | `*` | Público | Ruta inexistente | Casos borde |
| C-01 | Aviso "Confirmá tu email" (parte del shell) | — | Sesión | Recordar la verificación y reenviar el email (solo bloquea invitar, DD-46; P-2) | US-1.3 |
| C-02 | Aviso "Sin conexión" (parte del shell y de las pantallas públicas) | — | Todos | Avisar que no hay internet | VII |

"Sin permiso" no es una ruta: es un **estado** que muestra el guard de permiso en la misma URL
(caso borde de la spec: "recibe un error de permiso"). "Bloqueo temporal" tampoco: es un estado de
S-02 (DD-F17).

---

## 5. Mapa de navegación

```mermaid
flowchart TD
    EMAIL[/"Email con enlace (token en el fragmento)"/]
    SIGNUP["S-01 Registro<br/>/signup"]
    LOGIN["S-02 Ingresar<br/>/login"]
    FORGOT["S-03 Olvidé mi contraseña<br/>/forgot-password"]
    RESET["S-04 Restablecer<br/>/reset-password"]
    VERIFY["S-05 Confirmar email<br/>/verify-email"]
    ACCEPT["S-06 Aceptar invitación<br/>/accept-invitation"]
    PANEL["S-07 Panel<br/>/"]
    SETTINGS["S-08 Ajustes<br/>/settings"]
    USERS["S-09 Usuarios<br/>/settings/users"]
    INVITE["S-10 Invitar<br/>/settings/users/invite"]
    COMPANY["S-11 Datos de la empresa<br/>/settings/company"]

    LOGIN -->|"¿No tenés cuenta?"| SIGNUP
    SIGNUP -->|"¿Ya tenés cuenta?"| LOGIN
    LOGIN -->|"¿Olvidaste tu contraseña? (email prellenado)"| FORGOT
    SIGNUP -->|"409 email ya registrado, Recuperar contraseña"| FORGOT
    FORGOT -->|"Volver"| LOGIN
    SIGNUP -->|"201, sesión iniciada"| PANEL
    LOGIN -->|"200, vuelve a next o al panel"| PANEL
    EMAIL --> RESET
    EMAIL --> VERIFY
    EMAIL --> ACCEPT
    RESET -->|"204, ingresar con la nueva"| LOGIN
    RESET -->|"Enlace vencido, pedir otro"| FORGOT
    ACCEPT -->|"201, sesión iniciada"| PANEL
    ACCEPT -->|"Invitación vencida, pedir una nueva"| FORGOT
    VERIFY -->|"Con sesión"| PANEL
    VERIFY -->|"Sin sesión"| LOGIN
    PANEL <-->|"barra de navegación"| SETTINGS
    PANEL -->|"Primeros pasos (Administrador)"| COMPANY
    PANEL -->|"Primeros pasos (Administrador)"| INVITE
    SETTINGS --> USERS
    SETTINGS --> COMPANY
    USERS --> INVITE
    INVITE -->|"Enviada o cancelar"| USERS
    SETTINGS -->|"Cerrar sesión"| LOGIN
    PANEL -.->|"401 en cualquier pantalla con sesión"| LOGIN
```

**Botón atrás del navegador**:

- Todas las pantallas son rutas reales: atrás siempre vuelve a la pantalla anterior, con
  `<ScrollRestoration />` restaurando la posición.
- Tras registro, login y aceptación de invitación se navega con `replace`: atrás **no** vuelve al
  formulario.
- Tras cerrar sesión o perderla, `replace` al login; la caché ya está vacía, así que "atrás" hacia
  una pantalla con sesión vuelve a pedir `/me`, recibe `401` y redirige al login.
- En Invitar (S-10), "Cancelar" y el éxito vuelven a Usuarios con `navigate(-1)` si se llegó desde
  ahí, o con `replace` a `/settings/users` si se entró directo por URL.
- Datos de la empresa (S-11) con cambios sin guardar: al intentar salir se pide confirmación
  (`useUnsavedChangesGuard`, BR-F10, DD-F32). Mientras se prepara o sube el logo, salir también pide confirmación. Un `401` no la pide: va al login (§12.4).

---

## 6. Rutas

### 6.1 Árbol

```text
/                                   RootLayout            (toasts, aviso sin conexión, foco al cambiar de ruta, ErrorBoundary raíz)
├── [PublicOnly]                                          (con sesión → redirige a next o a "/")
│   ├── login                       LoginPage             ?next=<ruta interna>&reason=session_expired|password_changed|logged_out
│   ├── signup                      SignupPage
│   └── forgot-password             ForgotPasswordPage    (state: { email? })
├── reset-password                  ResetPasswordPage     #token=<token>   (APP_LINK_RESET)
├── verify-email                    VerifyEmailPage       #token=<token>   (APP_LINK_VERIFY)
├── accept-invitation               AcceptInvitationPage  #token=<token>   (APP_LINK_INVITATION)
├── [RequireSession] → AppShell                           (sin sesión → /login?next=<ruta actual>; salida de sesión: §6.4.2)
│   ├── (index)                     DashboardPage
│   ├── settings                    SettingsPage
│   └── [RequirePermission settings.manage]               (sin permiso → estado "Sin permiso" en la misma URL)
│       ├── settings/company        CompanyPage
│       ├── settings/users          UsersPage
│       └── settings/users/invite   InviteUserPage
└── *                               NotFoundPage
```

### 6.2 Enlaces de email (DD-14 del plan; rutas confirmadas por el usuario, P-F3)

| Variable del backend | Valor (default de la configuración) | Enlace completo que arma el backend |
|---|---|---|
| `APP_LINK_RESET` | `/reset-password` | `{APP_BASE_URL}/reset-password#token={token}` |
| `APP_LINK_VERIFY` | `/verify-email` | `{APP_BASE_URL}/verify-email#token={token}` |
| `APP_LINK_INVITATION` | `/accept-invitation` | `{APP_BASE_URL}/accept-invitation#token={token}` |

- El token es base64url (`A-Z a-z 0-9 - _`), así que no necesita codificarse en el fragmento.
- El fragmento **no viaja al servidor** ni en `Referer`: al pedir `/reset-password` el backend
  sirve `index.html` sin ver el token (DD-14).
- **Manejo en la SPA** (`useLinkToken`, DD-F2): al montar la pantalla se lee `token` del
  fragmento, se reemplaza la entrada del historial por la misma ruta **sin** fragmento y con el
  token en `history.state` (`navigate(pathname, { replace: true, state: { linkToken } })`). El token
  deja de verse en la barra de direcciones y en el historial, no se puede copiar por error al
  compartir la URL, y sobrevive a una recarga en la misma pestaña. Se envía **solo** en el body de
  un `POST` (contrato). Nunca se loguea ni se guarda en `localStorage`/`sessionStorage`.

### 6.3 Parámetros y reglas

| Parámetro | Dónde | Regla |
|---|---|---|
| `next` | query de `/login` | Ruta interna a la que se vuelve tras ingresar. Solo se acepta si empieza con `/`, no empieza con `//` ni `/\`, y no contiene esquema (`safeNextPath`, INV-F07: evita *open redirect*). Si no es válida, se usa `/`. |
| `reason` | query de `/login` | `session_expired` (401 global), `password_changed` (tras restablecer), `logged_out` (tras cerrar sesión). Solo elige un aviso; valores desconocidos se ignoran. |
| `state.email` | `location.state` de `/forgot-password` | Email prellenado desde Ingresar o desde el `409` del Registro. **Nunca** por query string: la URL de la SPA se pide al servidor y quedaría el email en logs de acceso (DD-F9). |
| `state.linkToken` | `location.state` de las pantallas de enlace | Ver §6.2. |

### 6.4 Guards (UX, no seguridad)

> **La autorización real la hace el servidor en cada endpoint** (ADR-013). Los guards solo evitan
> mostrar pantallas que igual fallarían. Un usuario que manipule el cliente para ver una pantalla
> de Administrador recibe `403` del backend y no ve datos.

| Guard | Lee | Mientras carga | Sin sesión / sin permiso | Error de red o `5xx` |
|---|---|---|---|---|
| `RequireSession` | `['session']` | Pantalla de arranque (marca + spinner con `aria-busy`), sin parpadeo del login | *(Revisión del PR #45, §6.4.2)* Si la pestaña no presentó ninguna sesión (o ya llegó al login): `<Navigate to="/login?next=<ruta actual>" replace>`, sin `reason`. Si presentó una, o hay una salida de sesión en curso: pantalla de arranque hasta que la salida llega al login, nunca una espera sin salida | Sin sesión en caché (primera carga, `isLoadingError`): estado de error a pantalla completa con "Reintentar". Con la sesión en caché (falla un refetch, `isRefetchError`; en TanStack Query v5 `isError` es `true` en los dos casos): el shell y la pantalla siguen montados, sin aviso, y el próximo refetch (foco, montaje) vuelve a intentar (§12.5, P-F18) |
| `PublicOnly` | `['session']` | Renderiza el formulario (el `GET /me` anónimo es rápido; no se bloquea la pantalla) | Con sesión → `<Navigate to={safeNextPath(next)} replace>` | Renderiza el formulario (el error de sesión no impide ingresar) |
| `RequirePermission` | `session.permissions` | *(Enmienda de F7, DD-F34)* Si al entrar (montaje o cambio de pathname) el permiso en caché está denegado: "Comprobando tu acceso…" (spinner, `role="status"`, `aria-busy`) mientras relee `/me` una vez (§6.4.1). Con el permiso concedido no hay espera: ya hay sesión | Después de la relectura: `401` → §12.4 (login con `reason=session_expired`); sin el permiso → estado **Sin permiso** en la misma URL: "No tenés acceso a esta sección" + "Pedile a un administrador si lo necesitás" + botón "Volver al inicio"; con el permiso (rol ascendido) → la pantalla | Si falla la relectura (red o `5xx`, después de los reintentos de §10.2): "No pudimos comprobar tu acceso" + el mensaje de `messageForError(error, 'generic')` + "Reintentar" (relee otra vez) + "Volver al inicio". Sin conexión, la relectura queda en pausa con el indicador y C-02 (§12.1) |

Si `['session']` pasa de un usuario a `null` (por ejemplo, un refetch al volver a la pestaña
después de 24 h), se trata igual que el `401` global (§12.4): caché vacía y login con
`reason=session_expired`. *(Revisión del PR #45)* Lo hace la salida de sesión única de §6.4.2,
también cuando la sesión falta después de un `clear()` que no hizo el manejador.

#### 6.4.1 Relectura de `/me` al entrar sin permiso (DD-F34, INV-F21; enmienda de F7)

"Sin permiso" es el único estado de una ruta protegida que no hace ningún request. Si el permiso
está concedido, la pantalla pide sus datos y un `401` la saca (§12.4). Si está denegado, la caché
puede estar mostrando el permiso de una sesión que el servidor ya cerró (por ejemplo, otro
Administrador desactivó al usuario, DD-41), y nada se lo avisa al cliente. Por eso el guard relee
`/me` una vez antes de mostrar "Sin permiso".

**Disparo.** Una relectura por **entrada**. Una entrada es el montaje de `RequirePermission` o un
cambio de `location.pathname` mientras sigue montado: pasar de `/settings/company` a
`/settings/users` es otra entrada y relee otra vez. La relectura se hace solo si al entrar el permiso
en caché está **denegado**. Si estaba concedido, esa entrada no relee nunca, aunque el permiso se
pierda después: esa pérdida ya viene de una lectura del servidor (el refetch al enfocar, o
`invalidateQueries` tras un `403 forbidden`, §12.4), y la pantalla pasa directo a "Sin permiso".
Un re-render por otra causa (la caché de la empresa, un toast, el foco) no es una entrada.

**Una sola request.** La relectura es un `refetch` de la query `['session']` con
`cancelRefetch: false`. Si ya hay un `GET /me` en curso (el refetch al enfocar, una invalidación, el
doble efecto de `StrictMode` en desarrollo), se une a él en lugar de cancelarlo o de mandar otro
(TanStack Query 5.104.3, `Query.fetch`). Usa la `queryFn` de `useSession`, que mapea el `401` a
`null` (DD-F4). No tiene reintentos propios: valen los de §10.2 (hasta 2, solo con red o `503`). No
hay *polling*.

**Mientras relee.** En el lugar de la pantalla, dentro del shell, se ve el indicador "Comprobando tu
acceso…": `role="status"`, `aria-busy="true"`, nombre accesible "Comprobando tu acceso", spinner
`aria-hidden` con `motion-reduce:animate-none` y sin `<h1>`. Nunca se ven "Sin permiso" ni la
pantalla. No es `SessionLoader`, porque `AppShell` ya pone el `<main>`. Sin conexión, la query queda
en pausa: el indicador sigue, C-02 avisa y la relectura sale sola cuando vuelve la red (§12.1).

**Resultado.**

| Respuesta de `GET /me` | Qué ve el usuario |
|---|---|
| `401 unauthenticated` (sesión revocada o vencida) | `['session']` pasa a `null` y la transición de arriba hace el resto: `clear()` y login con `next=<ruta>` y `reason=session_expired`, con "Tu sesión se cerró. Ingresá de nuevo para seguir." (§12.4). Desde que empieza la salida, `RequireSession` muestra la pantalla de arranque hasta que aparece el login (§6.4.2); nunca se ve "Sin permiso" |
| `200` con el permiso (rol ascendido) | La pantalla de la ruta |
| `200` sin el permiso | "Sin permiso" (`ForbiddenState`) |
| Red o `5xx`, después de los reintentos de §10.2 | `<h1>` "No pudimos comprobar tu acceso" (`PageHeader`), `ErrorState` con `messageForError(error, 'generic')` (título, descripción y, en `500`, `requestId`, como `RequireSession`), "Reintentar" y el enlace "Volver al inicio". "Reintentar" vuelve al indicador y relee con las mismas reglas. No se muestra "Sin permiso", que sin la lectura podría ser falso |

**Foco y título.** El indicador no tiene `<h1>`, así que el foco y `document.title` cambian recién
con el resultado (`RootLayout`, INV-F10): van al `<h1>` de "Sin permiso", de la pantalla o del
error. Después de "Reintentar" el botón desaparece y el foco va al `<h1>` nuevo, con el mismo
mecanismo que la recuperación de `RequireSession`.

**Por qué `reason=session_expired`.** Ese valor lo pone la transición a `null`, no el guard.
`/me` responde `401 unauthenticated` igual cuando el usuario fue desactivado que cuando la sesión
venció (DD-44), así que el cliente no puede distinguirlos, y "Tu sesión se cerró" es cierto en los
dos casos. Si el usuario está desactivado y prueba ingresar, el login responde `403
account_disabled` con su propio texto (§12.2). `logged_out` y `password_changed` serían falsos, y
cualquier otro valor no muestra aviso (§6.3).

**Lo que no cambia.**

- La carrera de `RequireSession` con las navegaciones al login: el guard está debajo de
  `RequireSession`, que muestra `SessionLoader` mientras hay una salida de sesión en curso *(desde la
  revisión del PR #45, con el registro de §6.4.2 y no con el estado del router)*.
- El manejo del `403 forbidden` (§12.4) y "Sin permiso" en la misma URL.
- La autorización, que sigue en el servidor (ADR-013).
- El Administrador no hace ningún request de más: tiene el permiso concedido al entrar.

**Límites aceptados.**

- Una ruta sin `RequirePermission` y sin requests propios, como Ajustes, no se entera de la
  revocación hasta el próximo request o el refetch al enfocar (§17).
- Una entrada directa a una ruta denegada (recarga, URL escrita a mano o login con `next`) hace dos
  `GET /me` seguidos: el de `RequireSession` y la relectura.

Secuencia en §14.5.

#### 6.4.2 Salida de la sesión (DD-F35, INV-F22; revisión del PR #45)

Una **salida de sesión** es lo que pasa cuando la sesión se pierde o se cierra: se vacía la caché y
se navega al login con un `reason`. La hace una sola función, `exitSession(client, reason)`
(`lib/sessionExit.ts`). La sigue un solo registro por `QueryClient` con dos datos: si la pestaña
**presentó una sesión** (`['session']` tuvo un usuario desde que cargó o desde la última llegada al
login) y cuál es la **salida en curso**, si hay una. El registro no guarda `SessionInfo` (INV-F01).
Antes, "estaba autenticado" vivía en dos lugares que no coincidían: el guard lo recordaba por
instancia y el manejador por query. Después de un `clear()` que no hacía el manejador, la pantalla
quedaba en "Cargando…" sin que nadie navegara.

**Qué hace `exitSession`.** Si ya hay una salida en curso, nada: gana la primera, y por eso un `401`
durante el logout no cambia `logged_out` por `session_expired`. Si no hay ninguna, en este orden:

1. Lee `hasUnsavedChanges()`.
2. Registra la salida (`to`, `state`, `navigating`).
3. Ejecuta `queryClient.clear()` y `clearVerifyBannerDismissed()` (INV-F03). `clear()` también
   cancela en silencio las lecturas en vuelo (TanStack Query 5: `QueryCache.remove` →
   `Query.destroy` → `cancel({ silent: true })`). Por eso nadie hace un `cancelQueries` antes de la
   salida *(ajuste de la implementación)*: abriría una espera en la que la salida todavía no está
   registrada y un `401` podría empezar otra.
4. Navega con `replace`.

*(Ajustado en la implementación; S-F16 refutado)* **Cuándo termina.** La salida termina cuando el
router vuelve a `idle` (`router.subscribe`, `navigation.state === 'idle'`), mirando
`router.state.location`. La promesa de `router.navigate` no alcanza: con el chunk de `/login`
cargando, la de una navegación interrumpida se resuelve recién cuando llega el chunk. Queda de
respaldo para un router sin `subscribe` (el doble de `sessionErrors.test.ts`) y para una navegación
que termina en el mismo tick, antes de que exista la suscripción. Con el router en `idle`:

- **Llegó a `/login`.** Si no queda montado ningún componente que siga el registro
  (`useSessionLifecycle`, que solo usa `RequireSession`), la salida se borra y la pestaña queda sin
  sesión presentada. Si queda alguno, se borra cuando se desmonta el último. El router publica
  `/login` antes de que React desmonte la pantalla protegida. Si la salida se borrara en ese
  momento, el guard todavía montado vería "sin sesión y sin ninguna presentada" y pediría
  `/login?next=…` sin `reason`.
- **Terminó en otra ruta** (otra navegación la interrumpió, por ejemplo Atrás mientras carga el
  login): la salida queda `stalled`.

| Quién la empieza | Cuándo | `reason` | `next` | `state.unsavedChangesLost` |
|---|---|---|---|---|
| Manejador global (§12.4) | `401 unauthenticated` en cualquier request, o `['session']` recibe `null` con una sesión presentada (refetch, relectura de DD-F34) | `session_expired` | La ruta actual | Si había un guard de cambios activo (DD-F32) |
| `RequireSession` | No hay sesión, la pestaña presentó una y no hay salida en curso | `session_expired` | La ruta actual | Igual |
| `useLogout` | `204` de `POST /auth/logout` | `logged_out` | — | Nunca: con cambios, el usuario ya confirmó antes del `POST` (§13.8) |
| `useConfirmPasswordReset` | `204` del restablecimiento | `password_changed` | — | Nunca |

```mermaid
stateDiagram-v2
    [*] --> SinSesion
    SinSesion --> Presentada : session con un usuario
    Presentada --> Saliendo : exitSession
    SinSesion --> Saliendo : exitSession
    Saliendo --> SinSesion : llega a /login y se desmonta el guard
    Saliendo --> Trabada : otra navegacion la interrumpe
    Trabada --> Saliendo : RequireSession la retoma
```

**`RequireSession`.** Decide con el registro y con `['session']`, nunca con el estado del router. La
salida queda registrada antes del `clear()`, así que el guard no tiene que adivinar si el router ya
publicó la navegación. *(Ajustado en la implementación)* Tiene dos partes:

- La externa mira solo el registro. Con una salida, muestra la pantalla de arranque y no monta nada
  más.
- La interna (`GuardedSession`) es la única que lee `['session']`, y existe solo sin salida.

Por eso **durante una salida nadie lee la sesión**. No sale ningún `GET /me` hasta que el login
monta `PublicOnly`, y una respuesta tardía o vieja no puede volver a marcar "presentó una sesión" en
medio de la salida. Si la marcara, al llegar al login quedaría en `false` con un usuario en la
caché.

Se aplica la primera fila que corresponde:

| Situación | Qué muestra |
|---|---|
| Salida `navigating` | La pantalla de arranque (`SessionLoader`), aunque la caché todavía tenga la sesión: ninguna pantalla se dibuja con la caché vaciándose |
| Salida `stalled` | La pantalla de arranque, y retoma la salida (`resumeSessionExit`): mismo `to` y mismo `state` |
| `isPending` | La pantalla de arranque |
| `isLoadingError` | Error a pantalla completa con "Reintentar" (§6.4, sin cambios) |
| Con sesión | La pantalla |
| Sin sesión, con una sesión presentada | La pantalla de arranque, y `exitSession(client, 'session_expired')` desde un efecto |
| Sin sesión y sin ninguna presentada | `<Navigate to="/login?next=<ruta actual>" replace>`, sin `reason` (primera carga, o Atrás después de llegar al login) |

Ninguna fila espera algo que nadie va a hacer: una salida termina en el login o queda `stalled`, y
una salida `stalled` se retoma.

**Cambios sin guardar.** Ninguna salida pasa por el aviso de S-11: `useUnsavedChangesGuard` deja
pasar las tres URL de salida (`isSessionExitRedirect`, INV-F18). Para cerrar sesión, el aviso va
**antes** del `POST` (§13.8). Después del `204` la sesión ya no existe, y "Quedarme" no conservaría
nada que se pudiera guardar.

**Qué reemplaza.** En `RequireSession`, el estado `wasAuthenticated` y la rama que miraba
`useNavigation`. En el manejador, la marca por query (`WeakSet`) y la bandera `redirecting`. Las
comprobaciones del manejador sobre la ruta actual y una navegación pendiente a `/login` se quedan.

**Límites aceptados.** Desde que empieza una salida, la pantalla de arranque reemplaza al shell hasta
que se pinta el login (lo que tarda su chunk). *(Ajustado en la implementación)* El primer `GET /me`
después de una salida es el de `PublicOnly` en el login, como antes de esta revisión. Si el servidor
todavía responde una sesión, `PublicOnly` lleva a `next` (§6.4). Si algo frenara siempre la
navegación a `/login`, la salida quedaría trabada (RF-19). Hoy no pasa: el único bloqueador deja
pasar las URL de salida (INV-F18), y uno que viva debajo de `RequireSession` se desmonta al empezar
la salida.

---

## 7. Reglas de UI (`BR-F`)

| ID | Regla | Fuente |
|---|---|---|
| BR-F01 | Acciones por usuario en S-09 según su estado (tabla de §13.9). | FR-005, plan §4.6, DD-26 |
| BR-F02 | Si el usuario es el **único Administrador activo** (se cuenta en la lista: `role=admin` y `status=active`; los invitados no cuentan), "Cambiar a Operador" y "Desactivar" aparecen **deshabilitadas** con el motivo visible ("Tiene que quedar al menos un administrador activo"). Es UX: el servidor responde `409 last_admin` igual. | US-3.4, INV-10 |
| BR-F03 | La fila del usuario actual dice "(vos)". Bajarse a Operador o desactivarse a uno mismo pide una confirmación con advertencia explícita ("Vas a perder el acceso a Ajustes" / "Se va a cerrar tu sesión"). | US-3.3 |
| BR-F04 | La navegación muestra solo lo que el rol puede usar (`session.permissions`). En Ajustes, el Operador ve su nombre, email y rol, y "Cerrar sesión". | FR-007, ADR-013 |
| BR-F05 | *(Revisión 4)* Con `user.email_verified = false` se muestra el aviso C-01 en todas las pantallas con sesión; se puede ocultar hasta cerrar el navegador. Lo único que bloquea es **invitar** (BR-F14, DD-46); el resto de la aplicación no depende de la confirmación. El aviso desaparece cuando `/me` trae `email_verified = true`: al confirmar desde el enlace (S-05) y también después de restablecer la contraseña, porque confirmar un restablecimiento confirma el email (DD-46 (2), contrato v0.5.0). | P-2, DD-4, DD-13, DD-46 |
| BR-F06 | Tras registrarse o aceptar una invitación se entra directo al panel (la sesión viene en la respuesta). Tras restablecer la contraseña se va al login con aviso (el backend no inicia sesión y cierra las demás). | DD-4, plan §4.5 |
| BR-F07 | `next` solo acepta rutas internas (§6.3). | INV-F07 |
| BR-F08 | Invitar un email que ya estaba invitado en la empresa (respuesta `200`) muestra "Ya estaba invitado: le reenviamos la invitación"; si el rol elegido era otro, el mensaje lo dice ("…como Administrador"), porque el backend también cambia el rol. | DD-5, DD-26 |
| BR-F09 | La moneda base se muestra en Datos de la empresa como **solo lectura** ("No se puede cambiar"). | DD-15 |
| BR-F10 | Todo botón de envío queda deshabilitado y con texto de progreso mientras la operación está en curso (sin doble envío). Salir de Datos de la empresa con cambios sin guardar, o mientras se prepara o sube el logo, pide confirmación. | Casos borde |
| BR-F11 | Si el email de una invitación rechazada con `409 email_taken` coincide con un usuario **desactivado** de la lista, se sugiere "Es de {nombre}, que está desactivado. Podés reactivarlo desde la lista". | DD-21 |
| BR-F12 | Al aceptar una invitación con otra sesión abierta en el navegador se avisa: "Tenés una sesión abierta como {email}. Si aceptás, se va a cerrar." | Casos borde |
| BR-F13 | Un logo que supera los límites del servidor (tamaño o dimensiones) se achica en el navegador antes de subirlo; un JPEG siempre se vuelve a codificar para aplicar la orientación y quitar los metadatos de la foto (ubicación GPS, modelo del celular), y el archivo que se sube tampoco lleva los metadatos que agrega el navegador al codificar *(revisión del PR #45, P-F25)*. El usuario ve "Preparando la imagen…" y, si se achicó (el original superaba los límites o hubo que bajar calidad o resolución para que entrara), "Lo achicamos para que pese menos"; un JPEG que solo se volvió a codificar muestra "Logo actualizado." (P-F21). El servidor sigue siendo quien acepta o rechaza. | P-F2, P-F6, DD-11, DD-31, DD-F20, DD-F21, DD-F36 |
| BR-F14 | *(Revisión 4, P-F8)* Con `user.email_verified = false`, todo lo que emite una invitación aparece **deshabilitado con el motivo visible** ("Confirmá tu email para invitar a tu equipo.") y el botón "Reenviar email de confirmación" al lado (aviso W, `VerifyToInviteNotice`): "+ Invitar" y el "Invitar" del estado vacío (S-09), "Invitá a tu equipo" (S-07), "Reenviar invitación" de un invitado y "Reactivar" de un desactivado que nunca aceptó (S-09); S-10 muestra el aviso en lugar del formulario. Mismo patrón que BR-F02. Es UX: el servidor decide (`403 email_not_verified`, §12.2) y la UI maneja su rechazo (INV-F06). | DD-46, INV-37 (plan), DD-F28 |

---

## 8. Requisitos no funcionales del frontend (`NFR-F`)

| ID | Requisito | Valor | Cómo se mide |
|---|---|---|---|
| NFR-F01 | Viewport | Diseño base 360×640; sin scroll horizontal desde **320 CSS px** (WCAG 1.4.10) | Playwright a 320 px en cada pantalla (T-F702) |
| NFR-F02 | Navegadores mínimos | Chrome/Edge ≥ **112**, Safari/iOS ≥ 16.4, Firefox ≥ 128. El piso lo fijan Tailwind v4 (Chrome 111, Safari 16.4, Firefox 128) y `createImageBitmap` con orientación EXIF (`imageOrientation: 'from-image'`: Chrome 112, Firefox 111, Safari 16) para el logo. Samsung Internet basado en Chromium ≥ 112 (supuesto S-F4) | `build.target` explícito; E2E en Chromium y WebKit |
| NFR-F03 | LCP | ≤ 2,5 s (p75) en `/login` y `/` | Lighthouse *mobile* (red y CPU simuladas) sobre el binario, T-F704 |
| NFR-F04 | INP / CLS | INP ≤ 200 ms; CLS ≤ 0,1 | Lighthouse + inspección manual en un Android de gama media |
| NFR-F05 | Presupuesto de JS (gzip) | Ruta pública (`/login`): ≤ 200 KB. Hasta ver el panel: ≤ 250 KB acumulados. Cada chunk de ruta de Ajustes: ≤ 40 KB (incluida la preparación del logo). **Objetivos, no mediciones** | Reporte de `vite build` (tamaños gzip) en T-F704 |
| NFR-F06 | Accesibilidad | WCAG 2.2 AA | axe en E2E por pantalla + checklist manual (T-F702, T-F705) |
| NFR-F07 | Objetivos táctiles | ≥ 44×44 CSS px, separados ≥ 8 px (WCAG 2.5.8 pide 24) | Revisión visual + tokens |
| NFR-F08 | Texto | Cuerpo 16 px; inputs ≥ 16 px (evita el zoom automático de iOS); zoom del navegador nunca bloqueado | Tokens + E2E |
| NFR-F09 | Almacenamiento local | Ningún dato de negocio ni token en `localStorage`, `IndexedDB` ni Cache Storage. `sessionStorage` solo para marcas de UI (aviso ocultado, recarga por versión nueva), con clave fija y valor booleano: ningún email ni otro dato de la sesión en la clave o en el valor (P-F20) | Revisión + test de SW (T-F703) |
| NFR-F10 | Seguridad del documento | CSP con `script-src 'self'` sin scripts inline (ADR-019, plan §10.7) | E2E sin violaciones de CSP (T-F702) |
| NFR-F11 | Instalable | Chrome Android: "Instalar app"; iOS: "Agregar a inicio" con ícono y nombre "CRM" (provisorios, P-F1) | T-F703 + prueba manual (necesita un origen HTTPS accesible desde el teléfono, H-12) |
| NFR-F12 | SC-001 | Registro en una pantalla, 6 campos, 1 request | E2E cronometrado (< 10 s automatizado) + prueba con un usuario real (< 3 min) |
| NFR-F13 | Preparación del logo | Una foto de celular de 12 MP (≈ 4000×3000, 3–6 MB) queda lista para subir en ≤ 3 s en un Android de gama media; el procesamiento nunca decodifica imágenes de más de 25 MP. **Objetivo, no medición** | E2E con fixture (T-F706) + prueba manual en el celular (checkpoint F6, H-12) |

---

## 9. Arquitectura

### 9.1 Capas y módulos

```mermaid
graph TB
    subgraph Navegador
        subgraph SPA["SPA React (web/src)"]
            MAIN["main.tsx<br/>wiring: QueryClient + Router + SW"]
            APP["app/<br/>router, guards, AppShell,<br/>queryClient, ErrorBoundary"]
            subgraph FEAT["features/ (por dominio)"]
                AUTH["auth/<br/>signup, login, logout, reset,<br/>verify, invitación, sesión"]
                DASH["dashboard/"]
                USERS["users/"]
                TEN["tenant/<br/>datos, logo y su preparación"]
            end
            SHARED["components/ (compartidos)<br/>components/ui/ (shadcn)"]
            API["api/<br/>client (openapi-fetch), errors,<br/>errorMessages, types generados,<br/>queries compartidas (tenant, rubros)"]
            LIB["lib/<br/>format, cuit, safeNextPath,<br/>linkToken"]
        end
        CACHE[("Caché de TanStack Query<br/>(en memoria)")]
        SW["sw.js<br/>solo navegación → offline.html"]
        CANVAS["createImageBitmap + canvas<br/>(APIs del navegador)"]
    end
    subgraph Binario["Binario crm (mismo origen)"]
        ROOT["Mux raíz (DD-22)<br/>middlewares comunes + CSRF"]
        STATIC["web.NewHandler<br/>(go:embed web/dist, gzip)"]
        APIV1["/api/ (chi, no-store)"]
    end

    MAIN --> APP --> FEAT
    FEAT --> SHARED
    FEAT --> API
    FEAT --> LIB
    TEN --> CANVAS
    APP --> API
    API <--> CACHE
    API -->|"fetch same-origin + cookie"| ROOT
    MAIN -->|"GET /, /assets/*"| ROOT
    ROOT --> APIV1
    ROOT --> STATIC
    SW -.->|"no intercepta /api ni assets"| ROOT
```

Reglas de dependencia (se verifican con `no-restricted-imports` de ESLint, T-F001):

- `components/ui/` (shadcn) y `components/` no importan `api/`, `features/` ni `app/`: son
  **presentación pura** (todo por props).
- `features/X` no importa `features/Y` salvo `features/auth/session` (sesión y permisos, que son
  transversales). Si otra feature necesita algo de una hermana, se mueve según lo que sea:
  presentación, a `components/`; una función o un hook sin red, a `lib/`; una query o una mutación,
  a `api/` *(enmienda de F3, P-F19)*. Un hook de red no puede ir a `components/`, que no importa
  `api/`, ni a `lib/`, que reúne funciones y hooks sin red (§22).
- *(Enmienda de F3, P-F19)* **Queries compartidas**: las que usan el shell o más de una feature
  viven en `api/`, un archivo por recurso: `api/tenant.ts` (`useTenant` y `logoUrl`) y
  `api/industryTemplates.ts` (`useIndustryTemplates`). El `api.ts` de la feature dueña las reexporta
  (`features/tenant/api.ts`, `features/auth/api.ts`), así sus pantallas siguen importando de su
  feature; el shell (`app/AppShell`) y las demás features (el panel) las importan de `api/`.
- Solo `api/` llama a `fetch`/openapi-fetch (excepción: la subida del logo y su comprobación de
  DD-F26 en `features/tenant/api.ts`; P-F21). Los componentes usan hooks de su feature o las queries compartidas de
  `api/`.
- Solo `features/tenant/logo/canvas.ts` usa `createImageBitmap` y `<canvas>` (el adaptador que se
  sustituye en jsdom, §13.11.1).
- `api/generated/` es derivado: nunca se edita a mano.

### 9.2 Invariantes del diseño (`INV-F`)

Propiedades que se rompen **sin que falle la compilación**. Cada una tiene un test que la vigila.

| ID | Invariante | Test |
|---|---|---|
| INV-F01 | Ningún dato del servidor se copia a un store, Context, `useState` ni almacenamiento del navegador: se lee de la caché de TanStack Query. (Los formularios copian valores **iniciales** a React Hook Form; eso es estado de edición, no una segunda fuente de verdad.) | Revisión + T-F104 |
| INV-F02 | Todo `401` con `code = unauthenticated` en cualquier query o mutación dispara el mismo manejador global; `401 invalid_credentials` (login) **nunca** lo dispara. | T-F104, T-F301 |
| INV-F03 | Cerrar sesión, perderla (401) o iniciar una sesión nueva (login, registro, aceptar invitación) ejecuta `queryClient.clear()` **antes** de mostrar la pantalla siguiente y, en el mismo punto, borra la marca del aviso C-01 (`clearVerifyBannerDismissed`, §10.1; enmienda de F4, P-F20): lo ocultado en una sesión no pasa a la siguiente. | T-F104, T-F303, T-F405, T-F505 |
| INV-F04 | Toda mutación actualiza o invalida las queries que afecta (tabla §10.3). Ninguna pantalla muestra un dato que la mutación dejó viejo. | Tests de cada pantalla |
| INV-F05 | Los tipos de requests y responses salen de `api/generated/` (derivados del contrato). No hay interfaces de API escritas a mano. El mapa de mensajes es `Record<ErrorCode, …>`: si el contrato agrega un `code`, **no compila** hasta tener mensaje. | `npm run typecheck`, T-F004, T-F101 |
| INV-F06 | Ocultar una opción por permiso es UX: ninguna regla de autorización vive solo en el cliente; toda acción la valida el servidor y la UI maneja su `403`. | T-F104, T-F502 |
| INV-F07 | `next` solo redirige a rutas internas. | T-F103 |
| INV-F08 | El token de un enlace de email solo existe en el fragmento al llegar, luego en `history.state` y en el body del `POST`; nunca en query string, logs, `console`, `localStorage` ni en claves de caché persistentes. | T-F401 |
| INV-F09 | El service worker no intercepta ni cachea `/api/*` ni los assets de la app; su única caché es la página `offline.html`. | T-F703 |
| INV-F10 | Al cerrar un diálogo o menú, el foco vuelve al control que lo abrió; al cambiar de ruta, el foco va al `<h1>` de la pantalla nueva. *(Ampliada por 003/DD-F21)* Salvo que la pantalla declare otro destino con `useInitialFocus` (`lib/initialFocus.ts`): entonces `RootLayout` enfoca ese destino, también en la carga del documento. Sin declaración, nada cambia. | T-F106, T-F503, T-003-F205 |
| INV-F11 | Todo campo tiene `<label>` asociado; todo error de campo está enlazado con `aria-describedby`; los errores generales se anuncian (`role="alert"`). | Tests por rol/nombre accesible + axe |
| INV-F12 | Ningún componente formatea fechas o dinero por su cuenta: usa `lib/format` con la zona horaria de la empresa (ADR-023). Sin sesión no hay empresa: S-02 (hora de reintento, `formatRetryAt`) y la vista previa de una invitación usan la zona del navegador, como dice ADR-023 (enmienda de F1, P-F17). | Revisión + T-F501, T-F101 |
| INV-F13 | Lo que la UI sube como logo es PNG o JPEG, ≤ 2000 px por lado y ≤ `LOGO_TARGET_MAX_BYTES` (2 097 152 bytes, el límite exacto del archivo en el servidor, DD-31); un JPEG subido nunca lleva metadatos: se vuelve a codificar (DD-F21) y, *(revisión del PR #45, P-F25; DD-F36)* del resultado, se quitan los segmentos que agrega el codificador del navegador. Antes del primer `SOS` quedan solo `APP0` (`JFIF`), `APP2` (`ICC_PROFILE`) y `APP14` (`Adobe`), y ningún `COM`. El cliente usa los mismos límites que el servidor, que igual decide (INV-24 del plan). Se rompe sin que falle la compilación si `encodeBitmap` deja de pasar el JPEG por `withoutJpegMetadata`, si la lista de lo que queda crece sin revisar DD-F36, o si un JPEG que no se puede recorrer sube tal cual en lugar de contar como un paso que no entró | T-F604, T-F706, T-F707 (`jpegMetadata.test.ts`, `canvas.test.ts`) |
| INV-F14 | El logo se muestra siempre con la URL versionada `/api/v1/tenant/logo?v={id}-{updated_at}` (parámetro `v` del contrato, ignorado por el servidor): al cambiar el logo o la empresa, cambia la URL. | T-F603 |
| INV-F15 | *(Revisión 3)* El body de `PATCH /tenant` solo lleva claves de `TenantUpdate` que cambiaron; `name` y `timezone` nunca van como `null`; `base_currency` nunca va (DD-43; el servidor responde `400` ante una clave desconocida o un `null` en esos campos). | T-F602 |
| INV-F16 | *(Revisión 4)* El manejador global de `403` (§12.4) dispara **solo** con `code = forbidden`. El `403 email_not_verified` (DD-46) lo maneja la pantalla que invitó: nunca muestra "Sin permiso" ni "No tenés permiso para hacer esto.". Se rompe sin que falle la compilación si el manejador pasa a mirar `status === 403`. | T-F104, T-F504 |
| INV-F17 | *(Enmienda DD-F31)* Ningún texto dice que se reenvió la confirmación sin una lectura de `/me` posterior al `202` que traiga `email_verified = false`. Se rompe sin que falle la compilación si el hook vuelve a resolver con el `202` solo o lee `/me` de la caché. | T-F404, T-F405, T-F502 |
| INV-F18 | *(Enmienda de F0, DD-F32; ampliada en la revisión del PR #45, DD-F35)* Ninguna navegación de salida de sesión (`session_expired`, `logged_out` o `password_changed`; §6.4.2, §12.4) queda frenada por un aviso de cambios sin guardar. La URL sale siempre de `sessionExitPath` (con `session_expired`, de `sessionExpiredLoginPath`), y todo bloqueo de salida usa `useUnsavedChangesGuard`, que deja pasar `isSessionExitRedirect`: `useBlocker` no se importa en ningún otro archivo (`no-restricted-imports`). Se rompe sin que falle la compilación si un formulario usa `useBlocker` directo, si el manejador o el logout arman la URL a mano, o si el bloqueador vuelve a dejar pasar solo `session_expired`. | T-F103, T-F602, lint (T-F605), T-F707 (cerrar sesión con cambios, `CompanyUnsavedChanges.test.tsx`) |
| INV-F19 | *(Enmienda de F4, P-F20)* Todo mensaje con anuncio cortés (`role="status"` o `aria-live="polite"`) que aparece sin mover el foco se escribe en una región que ya estaba en el DOM, vacía, desde que se montó su contenedor: cambia el contenido, nunca el nodo. La región es `LiveRegion` (§15.1), una por lugar donde aparece el mensaje, y no contiene otra región viva; mientras la acción está pendiente se vacía, así un resultado igual al anterior se vuelve a anunciar. Excepciones: un error con `role="alert"` (`FormAlert` de error, `FieldError`, `LockedNotice`) puede montarse con su texto; un mensaje presente al entrar a la pantalla no se anuncia (se lee después del `<h1>`, INV-F10); los toasts los anuncia `sonner`, cuyo contenedor está siempre montado. Se rompe sin que falle la compilación si un componente monta `{texto && <p aria-live="polite">…}` o un `FormAlert` de éxito junto con su texto. | T-F106, T-F404, T-F405, T-F502, T-F603 (la región existe vacía antes del mensaje y es el mismo nodo después) + T-F705 (lector de pantalla, con NVDA) |
| INV-F20 | *(Enmienda de F6, P-F22)* La caché `['tenant']` no retrocede: una respuesta leída o confirmada antes que otra que ya se escribió nunca la reemplaza. Los cambios de la empresa (`PATCH /tenant`, `PUT` y `DELETE /tenant/logo`) comparten la cola `TENANT_CHANGES_SCOPE`: cada uno sale después de la respuesta del anterior, y así el orden de las respuestas es el de los `COMMIT`. La mutación que escribe su respuesta cancela antes las lecturas de `['tenant']` en vuelo (DD-F33). Se rompe sin que falle la compilación si una de esas mutaciones pierde el `scope`, si una mutación nueva escribe `['tenant']` sin él, o si la respuesta se escribe sin cancelar. Cancelar **después** de escribir no la rompe con TanStack Query 5.104.3 (el `revert` restaura la respuesta recién escrita, S-F15), pero eso depende de un detalle interno de la librería: el orden es el de DD-F33, cancelar y después escribir. | T-F602, T-F603. El orden de la cancelación no lo fija ninguna prueba de comportamiento (para lo que queda en la caché, el inverso es un mutante equivalente en 5.104.3, S-F15) y no se agrega un test que espíe el orden de las llamadas (DD-F33): lo cuidan DD-F33, la revisión de código y §29 |
| INV-F21 | *(Enmienda de F7, DD-F34)* Si una entrada a una ruta con permiso (montaje de `RequirePermission` o cambio de pathname) empieza con el permiso en caché denegado, el guard no muestra "Sin permiso" hasta que termine un `GET /me` de esa entrada, iniciado al entrar o ya en curso; mientras tanto se ve "Comprobando tu acceso…". Cada entrada así hace como mucho un `GET /me`, más los reintentos de §10.2, y una entrada con el permiso concedido no hace ninguno. Se rompe sin que falle la compilación si el guard vuelve a decidir solo con `useCan`, si relee en cada render, si usa `invalidateQueries` o `refetch()` con `cancelRefetch: true` (cancela la lectura en curso y manda otra) o si relee cuando el permiso se pierde sin una entrada nueva | `routeGuards.test.tsx` (T-F707); `UsersPage.test.tsx` (un solo `/me` al bajarse el rol a uno mismo); fila de la desactivación de T-F702 |
| INV-F22 | *(Revisión del PR #45, DD-F35)* Ninguna pantalla protegida queda esperando una navegación que nadie hace. Con una salida de sesión en curso, `RequireSession` muestra la pantalla de arranque, y la salida termina en `/login` o se retoma. Sin sesión, sale: con `session_expired` si la pestaña presentó una, sin `reason` si no. "La pestaña presentó una sesión" y "hay una salida en curso" viven en un solo registro por `QueryClient`, que escriben solo `lib/sessionExit.ts` (`exitSession`, la reanudación y la llegada al login) y la llegada de un usuario a `['session']`; ninguna otra pieza (guard, manejador, hook) guarda su propia copia. Un `401` o un `null` durante una salida no cambian su `reason`. *(Ajustado en la implementación)* Durante una salida nada lee `['session']`: `RequireSession` no monta su parte que usa `useSession`. `useSessionLifecycle` se usa solo dentro de `RequireSession`, y su suscripción cambia solo al montar y desmontar: la salida que llegó al login se borra cuando se desmonta el último componente que lo usa. Uno que siguiera montado en el login la dejaría registrada para siempre: el próximo login vería la pantalla de arranque y `exitSession` no volvería a actuar. Se rompe sin que falle la compilación si un guard o un hook vuelve a recordar "estaba autenticado" por su cuenta, si algo hace `clear()` por fin de sesión y navega sin `exitSession`, si el guard vuelve a decidir con el estado del router, si vuelve a leer la sesión durante una salida o si otro componente usa `useSessionLifecycle` | `routeGuards.test.tsx`, "leaving the session" (T-F707; G1: `/me` una sola vez); revisión (dónde se usa `useSessionLifecycle`); `CompanyUnsavedChanges.test.tsx` (cerrar sesión con cambios); `logout.test.tsx`; `logoutMenuRace.test.tsx`; `session.test.tsx` |
| INV-F23 | *(Revisión del PR #45, P-F24 (4))* Los componentes pintan con los tokens de §19.1, también en `hover`, `focus` y `disabled`: ninguna clase usa la paleta de Tailwind con escala (`blue-700`, `red-600`, `slate-500`…). Un estado con texto encima usa su token opaco, no el color base con opacidad. Se rompe sin que falle la compilación si un componente vuelve a escribir un color de la paleta (lo frena `no-restricted-syntax`) o si un `hover` con texto usa `/90` (no lo frena el lint: lo cuidan la revisión y T-F705) | `colorTokens.test.ts` y `npm run lint` (T-F707); contraste en T-F705 |

---

## 10. Modelo de estado

### 10.1 Clasificación de cada pieza

| Pieza | Categoría | Dónde vive | Notas |
|---|---|---|---|
| Sesión: usuario, empresa resumida, permisos (`SessionInfo`) | Server state | Query `['session']` (`GET /me`; también se siembra con la respuesta de signup, login y accept) | `null` = anónimo (el `401` de esta query se mapea a `null`, DD-F4) |
| Datos de la empresa (`Tenant`) | Server state | Query `['tenant']` | Encabezado (nombre, logo), panel y S-11 |
| Lista de usuarios (`User[]`) | Server state | Query `['users']` | Solo Administrador |
| Plantillas de rubro | Server state | Query `['industry-templates']` | Pública; cambia muy poco |
| Vista previa de invitación | Server state | Query `['invitation-preview', token]` | `POST` de solo lectura (el token viaja en el body); `gcTime` corto |
| Permiso "¿puede X?" | Derivado | `useCan(p)` lee `['session']` | No se guarda |
| Entrada ya comprobada por el guard de permiso y error de su relectura (DD-F34) | Client local | Estado de `usePermissionCheck`, dentro de `RequirePermission` | Se reinicia en cada entrada (pathname). No copia la sesión: el permiso se sigue leyendo de `['session']` (INV-F01) |
| Sesión presentada en la pestaña y salida de sesión en curso (DD-F35, revisión del PR #45) | Client global | Registro por `QueryClient` en `lib/sessionExit.ts`, leído con `useSessionLifecycle()` | Un booleano y la salida (`to`, `state`, `navigating` o `stalled`). Nunca `SessionInfo` (INV-F01). Lo escriben `exitSession` y la llegada de un usuario a `['session']`; se borra cuando la navegación llegó a `/login` y ya no queda montado ningún `RequireSession` (§6.4.2) |
| ¿Es el único admin activo? | Derivado | `countActiveAdmins(users)` | No se guarda |
| ¿Puede invitar? (revisión 4, BR-F14) | Derivado | `useInviteBlockedReason()` lee `session.user.email_verified` | No se guarda |
| `next`, `reason` | URL state | Query string de `/login` | |
| Email prellenado, token del enlace | Estado de navegación | `location.state` | No es URL: no debe quedar en logs |
| Valores de formularios, errores de campo | Client local | React Hook Form dentro de la pantalla | |
| Diálogo de confirmación abierto, acción pendiente | Client local | `useState` del contenedor | |
| Preparación del logo en curso (`processing`), error del cliente | Client local | `useState` de `CompanyPage` | El archivo preparado no se guarda: se sube y se descarta |
| Mostrar/ocultar contraseña | Client local | `PasswordInput` | |
| Hay conexión | Client global (del navegador) | `useOnlineStatus()` sobre `online`/`offline` | No es un store: se lee del navegador |
| Aviso de verificación ocultado | Client local persistido | `sessionStorage` (`crm.verifyBanner.dismissed` = `'true'`; `lib/verifyBannerDismissal.ts`) | Solo una marca booleana: clave fija, sin el email ni otro dato de la sesión. Vale para la sesión de la pestaña: la borran los puntos de INV-F03 (cerrar sesión, `401`, login, registro, restablecer contraseña, aceptar invitación), así otra cuenta en la misma pestaña ve su aviso. Si otra pestaña cambia de cuenta sin pasar por `null`, la marca queda (sin coordinación entre pestañas, §17) (enmienda de F4, P-F20) |
| Toasts | Client global | `sonner` (`<Toaster/>` en `RootLayout`) | Librería traída por shadcn |

**No hay store global** (ni Context propio de datos): la única información que varias ramas
necesitan (sesión, permisos, empresa) es server state y ya la comparte la caché (ADR-018). El
registro de la salida de sesión (DD-F35) no es un store de datos: guarda si la pestaña presentó una
sesión y la salida en curso, nunca datos del servidor, como el contador de cambios sin guardar de
DD-F32.

### 10.2 Configuración de TanStack Query

| Opción | Valor | Por qué |
|---|---|---|
| `staleTime` por defecto | 30 s | Datos que cambian poco; evita refetch en cada montaje |
| `['session']` | `staleTime` 60 s; `refetchOnWindowFocus`: `'always'` mientras `user.email_verified = false`, `true` después (función de la query, TanStack Query v5) | Detecta sesiones vencidas al volver a la app. *(Revisión 4, DD-F28)* Con el email sin confirmar, cada vuelta a la pestaña pide `/me` aunque no hayan pasado los 60 s: si el usuario lo confirmó en otra pestaña, "Invitar" se habilita sin recargar |
| `['tenant']` | `staleTime` 5 min | Cambia solo desde S-11 (que actualiza la caché) |
| `['industry-templates']` | `staleTime` 1 h | Catálogo estático |
| `['invitation-preview', token]` | `retry: false`, `gcTime` 0, `refetchOnWindowFocus: false` | Un token inválido no mejora reintentando |
| `retry` de queries | Hasta 2 reintentos **solo** si el error es de red o `503`; nunca en `4xx`, `429` ni `500` | Reintentar un rechazo definitivo no sirve (ADR-009) |
| `retry` de mutaciones | 0 | Los `POST` no son idempotentes |
| `networkMode` de queries | `online` (por defecto) | Sin conexión se pausan y se reanudan solas al volver |
| `networkMode` de mutaciones | `always` | Sin conexión fallan enseguida con un mensaje claro, en vez de quedar "enviando" indefinidamente (DD-F19) |
| `QueryCache.onError` / `MutationCache.onError` | Manejador global de `401 unauthenticated` y de `403 forbidden` (§12.4) | Un único lugar (INV-F02) |

Toda respuesta de `/api/v1` llega con `Cache-Control: no-store` (DD-28 del plan): la única caché
de datos del servidor en el cliente es la memoria de TanStack Query.

### 10.3 Claves de caché e invalidación

```ts
// src/api/queryKeys.ts — contrato de claves (la única fuente de nombres de claves)
export const queryKeys = {
  session: ['session'] as const,
  tenant: ['tenant'] as const,
  users: ['users'] as const,
  industryTemplates: ['industry-templates'] as const,
  invitationPreview: (token: string) => ['invitation-preview', token] as const,
};
```

| Mutación | Endpoint | Efecto en la caché |
|---|---|---|
| Registrarse | `POST /auth/signup` | `clear()` → `setQueryData(session, respuesta)` |
| Ingresar | `POST /auth/login` | `clear()` → `setQueryData(session, respuesta)` |
| Aceptar invitación | `POST /auth/invitations/accept` | `clear()` → `setQueryData(session, respuesta)` |
| Cerrar sesión | `POST /auth/logout` | `clear()` (tras el `204`) |
| Restablecer contraseña | `POST /auth/password-reset/confirm` | `clear()` (el backend cerró todas las sesiones de ese usuario) |
| Confirmar email | `POST /auth/email-verification/confirm` | `invalidateQueries(session)` |
| Reenviar verificación | `POST /auth/email-verification/resend` | Tras el `202`, vuelve a pedir `/me` (ignora el `staleTime`) y espera la respuesta: el resultado sale de esa lectura (DD-F31) |
| Pedir restablecimiento | `POST /auth/password-reset` | — |
| Editar empresa | `PATCH /tenant` | *(P-F22)* En la cola de cambios de la empresa (DD-F33): `cancelQueries(tenant)` y después `setQueryData(tenant, respuesta)` + `invalidateQueries(session)` (nombre en `TenantSummary`). Si nada cambió de verdad, la respuesta trae el mismo `updated_at` (DD-43 (4)) y la URL del logo no cambia |
| Subir / quitar logo | `PUT` / `DELETE /tenant/logo` | *(P-F22)* Los dos en la cola de cambios de la empresa (DD-F33). `PUT`: `cancelQueries(tenant)` y después `setQueryData(tenant, respuesta)` (nuevo `updated_at` → nueva URL del logo); `DELETE`: `invalidateQueries(tenant)`, que cancela la lectura en vuelo y vuelve a pedir (`cancelRefetch`), esperado dentro de la mutación, así que el cambio siguiente de la cola sale después; ambos `invalidateQueries(session)` (`has_logo`) |
| Invitar / reenviar | `POST /users/invitations` | Reemplaza o agrega el `User` devuelto en `['users']` + `invalidateQueries(users)` |
| Cambiar rol / desactivar / reactivar | `PUT …/role`, `POST …/deactivate`, `POST …/reactivate` | Reemplaza el `User` devuelto en `['users']` + `invalidateQueries(users)`; si el afectado es el usuario actual, `invalidateQueries(session)` |
| Cualquier `404`/`409 invalid_state` en acciones de usuario | — | `invalidateQueries(users)` (la lista estaba vieja) |
| `403 email_not_verified` al invitar o al reenviar una invitación (revisión 4) | — | `invalidateQueries(session)`: si `/me` confirma `email_verified = false`, la pantalla pasa al estado de BR-F14 (DD-46, DD-F28) |
| `429 rate_limited` al invitar, reenviar o reactivar (revisión 4) | — | Nada: no cambió ningún dato (el cupo de DD-48 corta antes de leer el body) |
| `5xx` o error de red en `PUT`/`DELETE /tenant/logo` (revisión 3) | — | *(Corregido en P-F22; así desde F6, P-F21)* Relectura con `fetchQuery({ ...tenantQuery, staleTime: 0 })`, que escribe la caché, + `invalidateQueries(session)`, y la pantalla decide por lo que lee (DD-42, DD-F26). Va dentro de la mutación, así que la cola de DD-F33 también la ordena |

---

## 11. Contrato de consumo del API

**Canónico**: `specs/001-empresas-usuarios/contracts/openapi.yaml` **v0.5.0** (el diseño original se
hizo contra v0.3.1; diferencias hasta v0.4.3 en [`ui-revision-3.md`](ui-revision-3.md) §2; las de
v0.5.0, en §11.1 y en la Revisión 4 de la cabecera). Los tipos del
cliente se **generan** de él (ADR-018); si este documento y el YAML difieren, manda el YAML y este
documento quedó desactualizado. Convención de los ejemplos: el valor es el tipo.

### 11.1 Endpoints consumidos

| Método | Ruta (`/api/v1`) | Pantallas | Hook | Tipo de respuesta |
|---|---|---|---|---|
| GET | `/industry-templates` | S-01, S-07 | `useIndustryTemplates` | `{ items: IndustryTemplate[] }` |
| POST | `/auth/signup` | S-01 | `useSignup` | `SessionInfo` (201) |
| POST | `/auth/login` | S-02 | `useLogin` | `SessionInfo` (200) |
| POST | `/auth/logout` | S-08, menú de escritorio | `useLogout` | — (204) |
| POST | `/auth/password-reset` | S-03 | `useRequestPasswordReset` | — (202) |
| POST | `/auth/password-reset/confirm` | S-04 | `useConfirmPasswordReset` | — (204) |
| POST | `/auth/email-verification/confirm` | S-05 | `useConfirmEmailVerification` | — (204) |
| POST | `/auth/email-verification/resend` | C-01 | `useResendEmailVerification` | — (202) |
| POST | `/auth/invitations/preview` | S-06 | `useInvitationPreview` | `InvitationPreview` |
| POST | `/auth/invitations/accept` | S-06 | `useAcceptInvitation` | `SessionInfo` (201) |
| GET | `/me` | Guards, shell, todas las pantallas con sesión | `useSession` | `SessionInfo` |
| GET | `/tenant` | Shell (nombre y logo), S-07, S-11 | `useTenant` | `Tenant` |
| PATCH | `/tenant` | S-11 | `useUpdateTenant` | `Tenant` |
| GET | `/tenant/logo?v={id}-{updated_at}` | Shell, S-11 (como `<img src>`) | — (lo pide el navegador; `logoUrl()` arma la URL). *(P-F21)* `useUploadLogo` también lo pide, sin caché HTTP, solo para comprobar una subida incierta (DD-F26) | `image/png` o `image/jpeg` (`200`) o `304` |
| PUT | `/tenant/logo` | S-11 | `useUploadLogo` | `Tenant` |
| DELETE | `/tenant/logo` | S-11 | `useDeleteLogo` | — (204) |
| GET | `/users` | S-09, S-10 (para BR-F11) | `useUsers` | `{ items: User[] }` |
| POST | `/users/invitations` | S-10, S-09 (reenviar) | `useInviteUser` | `User` (201 nuevo / 200 reemitida, con el rol pedido) |
| PUT | `/users/{userId}/role` | S-09 | `useChangeUserRole` | `User` (vale para `invited` y `active`; `disabled` → `409 invalid_state`) |
| POST | `/users/{userId}/deactivate` | S-09 | `useDeactivateUser` | `User` |
| POST | `/users/{userId}/reactivate` | S-09 | `useReactivateUser` | `User` |

No se consumen `/healthz` ni `/readyz`.

**Límites de tasa** (plan DD-9; los cupos por IP se verificaron en `internal/app/api.go` el
2026-10-12; los de DD-48, DD-49 y DD-46 (3) son de la decimosexta revisión y del contrato v0.5.0, y
los implementó la Fase 10 del backend: verificados en `internal/app/api.go` el 2026-10-14). Son constantes del backend, no configuración. Cada cupo es
una ráfaga más una reposición; excedido → `429 rate_limited` con `Retry-After` en segundos. Los
cupos compartidos limitan un **flujo**: un pedido en una pantalla gasta cupo de la otra. Cuando una
ruta tiene dos cupos (por IP y global, por empresa y por IP, o por IP y por usuario en el reenvío
de la confirmación), **el contrato no dice cuál se agotó** y la UI tampoco lo distingue: la acción
del usuario es la misma y `Retry-After` ya trae cuánto esperar (DD-F29). Si se agotaron los dos,
responde uno con su espera y, al reintentar, puede llegar el `429` del otro con la suya:
`Retry-After` significa "no antes de", no promete éxito. Por eso cada `429` muestra su propia
espera y ningún texto promete que el reintento funcione: dicen "Esperá {espera} y probá de nuevo."
(enmienda H-16).

| Cupo (clave) | Ráfaga y reposición | Rutas que lo comparten | `Retry-After` típico | Qué ve la UI |
|---|---|---|---|---|
| Registro (por IP; /64 en IPv6) | 5, 1 cada 12 min (cuenta éxitos y rechazos) | `POST /auth/signup` | hasta 720 s | "Hubo muchos intentos de registro seguidos." + minutos (DD-F29) |
| Registro, global (todas las IPs; revisión 4) | 30, 1 por minuto; corre después del de IP y un `429` por IP no lo gasta (DD-49) | `POST /auth/signup` | hasta 60 s | El mismo texto, con "unos segundos" o "1 minuto" (DD-F25). Durante un ataque puede frenar registros legítimos (R-21 del plan): lo cargado se conserva |
| Ingreso (por IP) | 20, 1 cada 3 s | `POST /auth/login` | hasta 3 s | "Esperá unos segundos…" (DD-F25). Distinto de `login_locked` (15 min por email) |
| Contraseña (por IP) | 5, 1 cada 12 min | `POST /auth/password-reset` y `…/confirm` (S-03 y S-04) | hasta 720 s | Minutos |
| Contraseña, por email | 3, 1 cada 20 min | `POST /auth/password-reset` | — (no hay `429`: responde `202` igual y no envía; DD-9, DD-39) | La línea de P-F7 en S-03 |
| Verificación (por IP) | 20, 1 cada 3 min | `…/email-verification/confirm` y `…/resend` (S-05, C-01 y el aviso W de S-07, S-09 y S-10) | hasta 180 s | Reenvío: "Ya te lo mandamos hace poco." + minutos. Confirmación: "Hiciste muchos intentos seguidos." |
| Reenvío de la verificación, por usuario (revisión 4; enmienda H-16) | 3, 1 cada 20 min (DD-46 (3)); corre después del de IP y de autenticar, y un `429` por IP no lo gasta | `POST …/email-verification/resend` | hasta 1200 s | El mismo texto que la fila anterior: "Ya te lo mandamos hace poco." + la espera, hasta "20 minutos" (DD-F25). Con los dos cupos agotados responde primero el de IP (≤ 180 s) y, al reintentar, puede llegar este con su espera. Un `202` siempre envía, salvo con el email ya confirmado, caso que la UI distingue releyendo `/me` (DD-F31; DD-F30 reemplazada) |
| Invitación, lado invitado (por IP) | 20, 1 cada 3 min | `POST /auth/invitations/preview` y `…/accept` (S-06: una aceptación gasta 2) | hasta 180 s | Minutos |
| Invitación, lado Administrador, por empresa (revisión 4) | 10, 1 cada 6 min; cuenta éxitos y rechazos y lo comparten **todos** los Administradores de la empresa (DD-48) | `POST /users/invitations` y `POST /users/{userId}/reactivate` (S-10, y "Reenviar invitación" y "Reactivar" de S-09) | hasta 360 s | "Por ahora no podemos enviar más invitaciones." + minutos (DD-F29) |
| Invitación, lado Administrador, por IP (revisión 4) | 20, 1 cada 3 min (DD-48) | Las mismas dos rutas | hasta 180 s | El mismo texto |
| Sin cupo | — | `GET /industry-templates` (el contrato declara `429`; el código no limita, H-14), `/me`, `/tenant*`, `GET /users`, `PUT /users/{userId}/role`, `POST /users/{userId}/deactivate`, `POST /auth/logout` | — | Un `429` igual se maneja con el texto general |

Cambios de contrato posteriores a v0.3.1 que el cliente consume: `method_not_allowed` en
`ErrorCode` (v0.4.0; `405` con `Allow`, regla global); `Retry-After` opcional en los `5XX` (v0.4.0;
el registro lo manda con `2`, DD-33); `413 payload_too_large` declarado en toda operación con body
JSON de más de 65 536 bytes (v0.4.1; la SPA no llega a ese tamaño); texto del cupo del registro
(v0.4.2); semántica de `PATCH /tenant` (v0.4.3, abajo). *(Revisión 4)* v0.5.0: `email_not_verified`
en `ErrorCode` (`403` propio de `POST /users/invitations`, con `code` ∈ {`forbidden`,
`email_not_verified`}); `429` en `POST /users/invitations` y `POST /users/{userId}/reactivate`;
descripciones del cupo global del registro, del cupo por usuario del reenvío, de que confirmar un
restablecimiento confirma el email y de que `email_verified = false` deshabilita invitar (`getMe`).
Ningún esquema de request ni de response cambió, y `SuggestedAction` sigue igual. *(Enmienda
H-16, sin cambio de versión)* La descripción de `resendEmailVerification` pasa a decir que sin cupo
por usuario responde `429` con `Retry-After`, y que con los dos cupos agotados responde el de IP. El
`429` (`RateLimited`) ya estaba declarado, así que los tipos generados no cambian.

**Logo y caché** (contrato v0.4.3, sin cambios desde v0.3.1; DD-23, DD-42): `GET /tenant/logo` responde `Cache-Control: private,
no-cache` con un `ETag` distinto por objeto (y por empresa); el navegador revalida en cada uso y
recibe `304` sin cuerpo si no cambió. El parámetro de query `v` (string, máx. 100 caracteres) lo
ignora el servidor: la UI lo arma como `encodeURIComponent(`${tenant.id}-${tenant.updated_at}`)`
(≈ 64 caracteres) para que el `<img>` cambie de URL apenas cambia el logo. `If-None-Match` lo
maneja el navegador solo; la UI no lo envía a mano. Si el objeto del logo falta, el servidor
responde `404` (DD-42 (6)); si el almacenamiento está caído, `503`: en los dos casos el `<img>`
falla y se muestran las iniciales, sin mensaje de error (§13.11).

**Subida del logo** (contrato v0.4.3, sin cambios desde v0.3.1; plan DD-31): `PUT /tenant/logo` con `multipart/form-data`
y **una sola parte** `file`. El archivo puede pesar hasta **2 097 152 bytes** (2 MiB, medidos
sobre el contenido de la parte `file`) y medir hasta 2000×2000 px; el cuerpo completo, hasta
2 162 688 bytes (el margen de 64 KiB es para el *boundary* y los encabezados de la parte). Errores:
`413 payload_too_large` si se supera cualquiera de los dos límites; `415 unsupported_media_type`
si no es PNG ni JPEG; `422 validation_failed` con `field: file` y `code: required` (falta la parte
o está vacía) o `code: invalid_value` (la imagen no se puede leer o supera 2000×2000);
`400 malformed_request` si el multipart está mal formado o trae partes extra. El servidor guarda
los bytes sin modificarlos y **no** quita EXIF (INV-24 del plan): eso lo hace la SPA (DD-F21).

**Resultado incierto de la subida** (plan DD-42, revisión 3): si la confirmación en la base queda en
duda (se cortó la conexión esperando el `COMMIT`), el servidor relee la empresa y responde `200` si
el logo quedó guardado; si no puede saberlo, devuelve el error original (`5xx`) aunque el logo
pueda haber quedado guardado. Por eso, ante un `5xx` o un error de red en `PUT` o
`DELETE /tenant/logo`, la UI vuelve a pedir `GET /tenant` y decide por lo que lee; en la subida,
además compara los bytes del logo vigente con los enviados, porque `updated_at` también cambia con
un `PATCH /tenant` de otra sesión (DD-F26, P-F21).
`DELETE` sin logo responde `204` sin escribir nada (idempotente).

**Edición de la empresa** (contrato v0.4.3, plan DD-43, revisión 3): solo se modifican los campos
presentes; en los opcionales, `null` o un texto vacío borran el dato; `name` y `timezone` **no**
admiten `null` (`400 malformed_request`); una clave que no está en `TenantUpdate` (por ejemplo
`base_currency`) también da `400`, porque el servidor rechaza campos desconocidos; los textos se
guardan sin los espacios de los extremos; una zona vacía o `Local` responde
`422 invalid_timezone`; si nada cambia, la respuesta es `200` con la empresa tal cual y **sin**
tocar `updated_at` (la URL del logo no cambia). Para la UI: reintentar un `PATCH` es seguro
(INV-F15, §13.11).

**¿El API manda algo que el cliente no debería ver?** Revisado: `User` no incluye hashes, tokens
ni sesiones; `InvitationPreview` muestra nombre de empresa, email y rol solo a quien tiene el token
(correcto: es el destinatario); el `409 email_already_registered` no trae datos de la cuenta
(INV-20). Sin hallazgos de filtración.

### 11.2 Tipos derivados

```ts
// src/api/types.ts — alias de los tipos generados; nunca se escriben a mano
import type { components } from './generated/001';
type S = components['schemas'];

export type SessionInfo = S['SessionInfo'];
export type CurrentUser = S['CurrentUser'];
export type TenantSummary = S['TenantSummary'];
export type Tenant = S['Tenant'];
export type TenantUpdate = S['TenantUpdate'];
export type User = S['User'];
export type UserStatus = S['UserStatus'];         // 'invited' | 'active' | 'disabled'
export type Role = S['Role'];                     // 'admin' | 'operator'
export type Permission = S['Permission'];
export type IndustryTemplate = S['IndustryTemplate'];
export type Currency = S['Currency'];             // 'ARS' | 'USD'
export type InvitationPreview = S['InvitationPreview'];
export type Problem = S['Problem'];
export type ValidationProblem = S['ValidationProblem'];
export type FieldError = S['FieldError'];
export type FieldErrorCode = FieldError['code'];
export type ErrorCode = S['ErrorCode'];
export type SuggestedAction = S['SuggestedAction'];
export type SignupRequest = S['SignupRequest'];
export type LoginRequest = S['LoginRequest'];
export type PasswordResetRequest = S['PasswordResetRequest'];
export type PasswordResetConfirmRequest = S['PasswordResetConfirmRequest'];
export type InvitationAcceptRequest = S['InvitationAcceptRequest'];
export type InvitationRequest = S['InvitationRequest'];
export type TokenRequest = S['TokenRequest'];             // revisión 3: confirmar email (antes escrito a mano)
export type RoleChangeRequest = S['RoleChangeRequest'];
```

Ejemplo de forma (el valor es el tipo):

```json
{
  "user": { "id": "string (uuid)", "name": "string", "email": "string (email)", "role": "admin | operator",
            "status": "invited | active | disabled", "email_verified": "boolean" },
  "tenant": { "id": "string (uuid)", "name": "string", "base_currency": "ARS | USD",
              "timezone": "string (IANA)", "has_logo": "boolean" },
  "permissions": ["string (Permission)"]
}
```

### 11.3 Cliente HTTP y normalización de errores

```ts
// src/api/client.ts — firma (openapi-fetch)
import type { paths } from './schema';
export const api: import('openapi-fetch').Client<paths>;
// baseUrl = `${window.location.origin}/api/v1` (absoluta: funciona también en jsdom/MSW, supuesto S-F2)
// credentials: 'same-origin' (por defecto de fetch): el navegador manda la cookie sola.

// src/api/errors.ts — firmas
export type ApiErrorKind = 'problem' | 'network' | 'unexpected';

export interface ApiError extends Error {
  readonly kind: ApiErrorKind;          // problem: problem+json válido; network: sin respuesta; unexpected: respuesta no problem+json (p. ej. 502 HTML de un proxy)
  readonly status: number | null;       // null si no hubo respuesta
  readonly code: ErrorCode | null;      // null si kind ≠ 'problem'
  readonly problem: Problem | null;
  readonly fieldErrors: FieldError[];   // [] salvo validation_failed
  readonly suggestedAction: SuggestedAction | null;
  readonly retryAfterSeconds: number | null; // cabecera Retry-After (legible: mismo origen): 429 y, desde v0.4.0, algunos 503 (registro, DD-33)
  readonly requestId: string | null;    // problem.instance, para soporte
  readonly receivedAt: number;          // Date.now() al normalizar (respuesta recibida o fetch rechazado); base de Retry-After en login_locked (P-F18)
}

export function toApiError(input: { response?: Response; body?: unknown; cause?: unknown }): ApiError;
export function isApiError(value: unknown): value is ApiError;
/** Devuelve data o lanza ApiError. Todas las queryFn/mutationFn pasan por acá. */
export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T;
/** true para errores de red y 503 (se reintentan); false para el resto. */
export function isRetryable(error: unknown): boolean;
```

Subida del logo (`PUT /tenant/logo`, `multipart/form-data`): función `putTenantLogo(file: File):
Promise<Tenant>` en `features/tenant/api.ts`. Si el tipo generado del body (`file: string`) no
acepta un `File`, esa única función usa `fetch` nativo con `FormData` (sin fijar `Content-Type`,
para que el navegador ponga el *boundary*) y la misma normalización `toApiError`. El `FormData`
lleva **solo** la parte `file` (cualquier otra parte da `400`, DD-31). El archivo que recibe es
siempre el resultado de `prepareLogo` (§13.11.1), nunca el original sin revisar.

### 11.4 Paso de *bundle* multi-spec (DD-17 del plan)

A partir de 002, cada spec tiene su contrato y referencia los componentes compartidos de 001 con
`$ref` externo. El frontend genera **un archivo de tipos por spec** y los combina por
intersección:

1. `web/redocly.yaml` declara una entrada `apis` por spec (`root: ../specs/NNN-…/contracts/openapi.yaml`,
   `x-openapi-ts.output: ./src/api/generated/NNN.ts`).
2. `npm run gen:api` corre `openapi-typescript`, que lee `redocly.yaml` y resuelve los `$ref`
   externos (supuesto S-F1, se valida en T-F004 con un contrato de prueba que referencia a 001).
   **Si no los resolviera**, el mismo script agrega un paso previo `redocly bundle` a
   `web/.api-bundle/NNN.yaml` (ignorado por git) y las entradas apuntan ahí.
3. `src/api/schema.ts` combina: `export type paths = Paths001 & Paths002 & …`. Los componentes
   compartidos se importan siempre desde `generated/001`.
4. Un test de tipos (`schema.test-d.ts`) afirma que las claves de `paths` de cada spec son
   **disjuntas** (una ruta en dos specs sería un error del contrato) y que los tipos clave
   (`SessionInfo`, `ErrorCode`) son los esperados.
5. Los archivos generados **se versionan** (se revisan en el PR) y `npm run lint` falla si
   regenerarlos produce diferencias.

Agregar una spec = una entrada en `redocly.yaml` + un `&` en `schema.ts`.

---

## 12. Errores

### 12.1 Taxonomía y comportamiento general

| Clase | Detección | Qué ve el usuario | ¿Se reintenta solo? |
|---|---|---|---|
| Sin conexión | `navigator.onLine = false` o `fetch` rechaza (`kind: 'network'`) | Aviso C-02 arriba ("Sin conexión. Revisá tu internet.") + en la acción: "No hay conexión. Revisá tu internet y probá de nuevo." | Queries: se pausan y reanudan al volver la conexión. Mutaciones: no, botón "Reintentar" |
| `4xx` de validación (`422`) | `code = validation_failed` | Error debajo de cada campo (`fieldErrors`) + foco en el primero | No |
| `401 unauthenticated` | Manejador global | Login con "Tu sesión se cerró. Ingresá de nuevo para seguir." | No |
| `403 forbidden` | Manejador global + pantalla | Mensaje de permiso; se refresca la sesión (el rol pudo cambiar). También lo usa el backend para rechazar un request de origen cruzado (CSRF, DD-30); con la SPA en el mismo origen no debería ocurrir | No |
| `403 email_not_verified` | Por pantalla (revisión 4; nunca el manejador global, INV-F16) | Solo al invitar o reenviar una invitación con el email sin confirmar (DD-46): aviso "Confirmá tu email para invitar a tu equipo." con "Reenviar email de confirmación"; se refresca la sesión | No |
| `404` | Por pantalla | Recurso de lista: "Ese usuario ya no está en tu empresa" + refresco. Ruta: S-12 | No |
| `405` | `method_not_allowed` (contrato v0.4.0) | Como `malformed_request`: "No pudimos procesar el pedido." + `requestId`. Es un bug del cliente (método equivocado); con los tipos generados no debería ocurrir | No |
| `409` | Por `code` | Mensaje específico (§12.2) | No |
| `429` | `login_locked` / `rate_limited` + `Retry-After` | Hora a partir de la cual se puede reintentar | No (el usuario decide) |
| `503` | `service_unavailable` | "El servicio no está disponible…" + "Reintentar"; con `Retry-After` corto (registro con muchos pedidos simultáneos, DD-33), "Probá de nuevo en unos segundos" (DD-F25) | Queries: hasta 2 veces con *backoff*. Mutaciones: no (tampoco el registro, DD-F25) |
| `500` | `internal` | "Algo salió mal de nuestro lado…" + código de referencia (`requestId`) | No |
| Respuesta no problem+json | `kind: 'unexpected'` | Mensaje genérico según status (5xx como `503`, 4xx como `internal`) | Según status |
| Error del cliente al preparar el logo | `prepareLogo` devuelve `{ ok: false, reason }` | Mensaje en el control del logo (§13.11.1); no hay request | No |
| Error de render | `ErrorBoundary` de la ruta raíz | "Algo salió mal al mostrar esta pantalla" + "Recargar" + "Ir al inicio"; `document.title` = "Algo salió mal al mostrar esta pantalla · CRM" y foco en su `<h1>`, también si falla el chunk de la primera pantalla (reemplaza a `RootLayout`, que no está montado; P-F18) | No |
| Chunk inexistente tras un deploy | `vite:preloadError` | Recarga automática una vez por sesión (marca en `sessionStorage`); si vuelve a fallar, "Hay una versión nueva de la app" + "Actualizar" | Una vez |

### 12.2 Mapa `code` → mensaje (es-AR) → comportamiento

Se implementa como `Record<ErrorCode, …>` (INV-F05). El texto depende del **contexto** de la
pantalla cuando hace falta; la tabla muestra el texto por defecto y las variantes.

| `code` | HTTP | Título (y descripción) | Comportamiento |
|---|---|---|---|
| `malformed_request` | 400 | "No pudimos procesar el pedido." / "Recargá la página y probá de nuevo." · Logo: "No pudimos subir el logo." / "Recargá la página y probá de nuevo." | Error general del formulario (logo: en el control del logo). Es un bug del cliente (en el logo, un multipart mal armado o con partes extra, DD-31; en `PATCH /tenant`, un `null` en `name`/`timezone` o una clave fuera de `TenantUpdate`, DD-43 e INV-F15): muestra `requestId` |
| `validation_failed` | 422 | "Revisá los datos marcados." | `fieldErrors` → `setError` por campo (nombres = propiedades del contrato, `snake_case`) + foco en el primero. Campos desconocidos → error general. Logo: el error de `field: file` va al control del logo con el texto de §12.3 |
| `unsupported_media_type` | 415 | Logo: "El logo tiene que ser una imagen PNG o JPG." · Resto: como `malformed_request` | Logo: error en el control de archivo |
| `payload_too_large` | 413 | Logo: "La imagen sigue pesando más de lo permitido. Probá con otra imagen del logo." · Resto (body JSON de más de 65 536 bytes, declarado en toda operación desde el contrato v0.4.1; ningún formulario de 001 llega a ese tamaño): como `malformed_request` | Idem. No debería pasar: el cliente nunca sube más de 2 097 152 bytes (DD-F22); si pasa, los límites del cliente y del servidor se desalinearon (RF-6) |
| `unauthenticated` | 401 | En el login: "Tu sesión se cerró. Ingresá de nuevo para seguir." + ayuda "Las sesiones se cierran solas después de 24 horas sin uso o a los 7 días." | **Global** (§12.4) |
| `invalid_credentials` | 401 | "El email o la contraseña no son correctos." | En S-02: se conserva el email, se vacía la contraseña y se enfoca. **No** dispara el manejador global |
| `account_disabled` | 403 | "Tu usuario está desactivado." / "Pedile a un administrador de tu empresa que lo reactive." | En S-02: aviso persistente; no es "sin permiso" (no invalida sesión: no hay) |
| `forbidden` | 403 | "No tenés permiso para hacer esto." / "Si lo necesitás, pedíselo a un administrador." | Global: `invalidateQueries(session)`; la pantalla muestra el mensaje o el guard pasa a "Sin permiso". Mismo tratamiento si el origen fue el rechazo de CSRF (DD-30): la UI no los distingue y no hace falta (§27, H-9 resuelto). Solo con `code = forbidden`: el `403 email_not_verified` de invitar no es falta de permiso y no pasa por acá (INV-F16, revisión 4) |
| `not_found` | 404 | Acciones de usuario: "Ese usuario ya no está en tu empresa. Actualizamos la lista." · Logo (`GET`): sin mensaje (se muestran iniciales) · Resto: "No encontramos lo que buscás." | Refresca la lista afectada |
| `method_not_allowed` | 405 | "No pudimos procesar el pedido." / "Recargá la página y probá de nuevo." | Error general del formulario o de la sección, con `requestId`. Es un bug del cliente (la ruta existe con otro método; la respuesta trae `Allow`). Agregado en la revisión 3 (contrato v0.4.0) |
| `email_already_registered` | 409 | "Ya existe un usuario con ese email." / "¿Querés recuperar la contraseña?" | Si `suggested_action = password_reset`: botón **"Recuperar contraseña"** → `/forgot-password` con el email en `location.state` (DD-F18). Botón secundario "Usar otro email" enfoca el campo email |
| `email_taken` | 409 | "Ese email ya tiene un usuario en el sistema." / "Usá otro email." | Error en el campo email de S-10; BR-F11 si es un desactivado de la empresa |
| `email_not_verified` | 403 | "Confirmá tu email para invitar a tu equipo." / "Te mandamos un enlace cuando te registraste. Si no lo encontrás, pedí uno nuevo." | *(Revisión 4, contrato v0.5.0, DD-46)* Solo `POST /users/invitations` (invitar en S-10 y "Reenviar invitación" en S-09). **No** es `forbidden`: no dispara el manejador global ni el estado "Sin permiso" (INV-F16). S-10: `FormAlert` de advertencia con "Reenviar email de confirmación" (el aviso W), y lo cargado se conserva; S-09: toast con el mismo texto. En los dos, `invalidateQueries(session)`: si `/me` confirma `email_verified = false`, la pantalla pasa al estado de BR-F14. Con BR-F14 no debería ocurrir (la UI ya deshabilita): llega con la caché vieja o con un cliente manipulado |
| `last_admin` | 409 | "Tiene que quedar al menos un administrador activo." / "Nombrá a otra persona como administrador antes de hacer este cambio." | Cierra el diálogo, toast de error, refresca la lista |
| `invalid_state` | 409 | "El estado de este usuario cambió mientras tanto. Actualizamos la lista." | Refresca la lista |
| `token_invalid` | 400 | Reset: "Este enlace ya no sirve." / "Vence a la hora o ya se usó. Pedí uno nuevo." · Verificación: "Este enlace de confirmación ya no sirve." / "Vence a las 48 horas o ya se usó." · Invitación: "Esta invitación ya no es válida." / "Venció, ya se usó o la reemplazó una más nueva." · *(Enmienda de F1, P-F16)* `generic` y cualquier contexto sin variante propia: "Este enlace ya no sirve." / "Pedí uno nuevo." | Estado de "enlace inválido" de la pantalla con su salida (§13). En 001 solo lo devuelven el restablecimiento, la verificación y la invitación: el texto genérico es el respaldo del `Record` (INV-F05) |
| `login_locked` | 429 | "Por seguridad, pausamos el ingreso con este email." / "Hubo varios intentos fallidos. Podés volver a intentar a las {HH:MM} (en {n} minutos) o restablecer tu contraseña ahora." (con `n` = 1, "(en 1 minuto)") · *(Enmienda de F1, P-F17)* Sin `Retry-After` (o con un valor que no es un entero): "Hubo varios intentos fallidos. Podés volver a intentar en unos minutos o restablecer tu contraseña ahora." | S-02 pasa al estado Bloqueado (DD-F17) y `LockedNotice` muestra este texto (§15.1). `{HH:MM}` y `{n}` salen de `formatRetryAt` (§15.4) con las reglas de §13.2 (enmienda de F1, P-F16 y P-F17) |
| `rate_limited` | 429 | "Hiciste muchos intentos seguidos." / "Esperá {espera} y probá de nuevo." · *(Revisión 4, DD-F29)* Registro (`signup`): "Hubo muchos intentos de registro seguidos." / "Esperá {espera} y probá de nuevo. No se creó nada: podés reintentar con los mismos datos." · Invitar, reenviar invitación y reactivar (`invite`, `userAction`): "Por ahora no podemos enviar más invitaciones." / "Hay un límite de invitaciones y reactivaciones seguidas para cuidar el envío de emails. Esperá {espera} y probá de nuevo." · Reenvío de la confirmación (`resendVerification`): "Ya te lo mandamos hace poco." / "Esperá {espera} y probá de nuevo." | Error general (S-10: `FormAlert`, y lo cargado se conserva; S-09: toast, el diálogo de "Reactivar" se cierra y la lista no se vuelve a pedir, porque nada cambió). Sin reintento automático ni botón bloqueado durante la espera (DD-F25). `{espera}` según `Retry-After` (DD-F25): menos de 60 s → "unos segundos"; 60 s → "1 minuto"; más → "{n} minutos" con `n = ceil(s / 60)`; sin cabecera → "unos minutos". Los cupos (algunos compartidos entre pantallas o entre Administradores) están en §11.1; el texto no dice cuál se agotó porque el contrato no lo distingue. Con dos cupos agotados, el reintento puede traer otro `429` con otra espera (reenvío de la confirmación: primero ≤ 180 s del cupo por IP y después hasta 1200 s del cupo por usuario; enmienda H-16). Cada `429` muestra su propia espera y ningún texto promete que el reintento funcione |
| `service_unavailable` | 503 | "El servicio no está disponible en este momento." / "Probá de nuevo en {espera}." (en el registro, además: "No se creó nada: podés reintentar con los mismos datos.") · *(Enmienda de F3, P-F19)* `{espera}` según `Retry-After`, con la regla de DD-F25 que usa `rate_limited`: menos de 60 s → "unos segundos" (el `503` del registro con muchos pedidos simultáneos manda `Retry-After: 2`, DD-33); 60 s → "1 minuto"; más → "{n} minutos" con `n = ceil(s / 60)`; sin cabecera → "unos minutos" | Botón "Reintentar"; conserva lo cargado en el formulario; sin reintento automático de mutaciones (DD-F25) |
| `internal` | 500 | "Algo salió mal de nuestro lado." / "Probá de nuevo. Si sigue pasando, avisanos con este código: {requestId}." | Botón "Reintentar"; conserva lo cargado |
| (sin respuesta) | — | "No hay conexión." / "Revisá tu internet y probá de nuevo." | Botón "Reintentar"; conserva lo cargado |

### 12.3 Errores de campo (`FieldError.code`) → texto

| Código | Texto por defecto | Variantes por campo |
|---|---|---|
| `required` | "Completá este campo." | `industry_template_code`: "Elegí el rubro de tu empresa." · `base_currency`: "Elegí la moneda base." · `file` (logo): "Elegí una imagen para el logo." (no debería pasar: la UI nunca sube un archivo vacío) |
| `invalid_format` | "El formato no es válido." | `email`: "Ingresá un email válido, por ejemplo nombre@empresa.com" · `tax_id`: "El CUIT tiene 11 números (podés escribirlo con o sin guiones)." |
| `too_short` | "Es demasiado corto." | `password`: "La contraseña tiene que tener al menos 10 caracteres." |
| `too_long` | "Es demasiado largo (máximo {n} caracteres)." | `n` sale de las constantes del contrato por campo (`name`/`company_name` 120, `legal_name` 200, `address` 300, `phone` 50, `email` 254, `password` 128). `password`: "La contraseña puede tener hasta 128 caracteres." El servidor solo lo emite para `password` (en los textos usa `invalid_value`, abajo); el cliente lo usa en todos (Zod) |
| `invalid_value` | "Revisá este dato." (revisión 3; antes "Elegí una opción de la lista.") | DD-F24, según el campo: `name`, `company_name` → "Tiene que tener entre 1 y {n} caracteres." (el servidor usa este código para vacío y para largo) · `legal_name`, `address`, `phone` → "Es demasiado largo (máximo {n} caracteres)." · `base_currency` → "Elegí la moneda base." · `role` → "Elegí un rol." · `password` (solo Ingresar) → "Ingresá tu contraseña (hasta 128 caracteres)." · `file` (logo) → "No pudimos leer la imagen o mide más de 2000 × 2000 px. Probá con otra imagen del logo." |
| `invalid_tax_id` | "El CUIT no es válido. Revisá los números." | |
| `same_as_email` | "La contraseña no puede ser igual a tu email." | |
| `unknown_template` | "Elegí un rubro de la lista." | Además se refresca `['industry-templates']` |
| `invalid_timezone` | "Elegí una zona horaria de la lista." | Solo en S-11 (`PATCH /tenant`), también para una zona vacía o `Local` (DD-43). En el registro no existe: una zona desconocida se reemplaza por la default sin error (DD-27 del plan) |

**Qué código emite el servidor por campo** (verificado en el código el 2026-10-12; el contrato no lo
documenta, H-13): `name` y `company_name` del registro y `name` de la aceptación → `invalid_value`
si están vacíos, pasan el máximo o tienen `NUL`; `base_currency` faltante → `invalid_value`;
`industry_template_code` faltante → `unknown_template`; `password` →
`too_short`/`too_long`/`same_as_email` (en Ingresar, `invalid_value`); emails → `invalid_format`;
`role` → `invalid_value`; en `PATCH /tenant`, `name` vacío → `required` y largo → `invalid_value`,
opcionales largos → `invalid_value`, CUIT → `invalid_format`/`invalid_tax_id`. Tabla completa en
[`ui-revision-3.md`](ui-revision-3.md) §4.1. El cliente valida antes de enviar, así que estos `422`
solo aparecen si cliente y servidor se desalinean (RF-6).

### 12.4 Sesión vencida (`401`) y permisos (`403`) globales

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant P as Pantalla (p. ej. Usuarios)
    participant Q as TanStack Query
    participant H as Manejador global
    participant R as Router
    participant API as /api/v1

    U->>P: abre la pantalla después de 24 h sin uso
    P->>Q: useUsers()
    Q->>API: GET /users (cookie)
    API-->>Q: 401 problem+json code unauthenticated y cookie borrada
    Q->>H: QueryCache.onError(ApiError)
    alt code es unauthenticated
        H->>Q: queryClient.clear()
        H->>R: navigate a /login con next y reason session_expired, replace
        R-->>U: Ingresar con el aviso "Tu sesión se cerró"
        U->>API: POST /auth/login
        API-->>U: 200 SessionInfo + cookie nueva
        U->>R: vuelve a next (Usuarios), datos pedidos de nuevo
    else code es forbidden
        H->>Q: invalidateQueries session
        Q->>API: GET /me
        API-->>Q: 200 con el rol actual
        P-->>U: estado Sin permiso (el guard ya no ve settings.manage)
    else otro código
        P-->>U: estado de error de la pantalla
    end
```

Detalles:

- El manejador se inyecta al crear el `QueryClient` (`createAppQueryClient({ onUnauthenticated,
  onForbidden })`), así no depende de importar el router y se prueba solo.
- Dispara con **cualquier** query o mutación salvo la propia `['session']` (que mapea `401` a
  `null`) y salvo los endpoints públicos (`/auth/login`, `/auth/signup`, etc.), cuyos `401`
  tienen otro `code`.
- *(Revisión 4)* El manejador de `403` dispara solo con `code = forbidden` (INV-F16).
  `POST /users/invitations` también responde `403` con `code = email_not_verified` (DD-46): no es
  falta de permiso, lo muestra la pantalla que invitó (§12.2) y no pasa por `onForbidden`. Un
  `401` en una acción de administración porque al actor lo desactivaron mientras tanto (DD-44) es
  un `401 unauthenticated` más: vuelve al login.
- Si varias queries fallan a la vez, la navegación ocurre una sola vez: la primera empieza la salida
  de sesión y las siguientes la encuentran en curso (DD-F35). Una salida que ya empezó no cambia de
  `reason`.
- `next` = ruta + query de la pantalla actual (sin fragmento).
- *(Enmienda de F7, DD-F34)* El `401` también puede llegar por la relectura de `/me` que hace
  `RequirePermission` cuando se entra con el permiso en caché denegado (§6.4.1, §14.5). Es la
  transición a `null` de §6.4 y termina igual: login con `reason=session_expired`.
- **Lo que se pierde** (DD-F5): si el `401` llega al **enviar** un formulario, lo cargado se
  pierde en 001 (formularios de ≤ 7 campos); `next` devuelve a la misma pantalla. Las specs con
  formularios largos (005 presupuestos, 007 operaciones) definen en su `ui.md` un borrador en
  `sessionStorage`; ADR-006 pedía definirlo acá: para 001 se acepta la pérdida.
- *(Enmienda de F0, DD-F32, INV-F18)* **Con cambios sin guardar**: el aviso "Tenés cambios sin
  guardar" de S-11 no frena esta navegación. Sería un aviso sobre una sesión muerta, y con
  "Quedarme" cada query que se vuelve a pedir traería otro `401`. La URL sale de
  `sessionExpiredLoginPath` y el guard la reconoce con `isSessionExpiredRedirect`. Si había un guard
  activo (`hasUnsavedChanges()`, que se lee **antes** de navegar), la navegación lleva `state: {
  unsavedChangesLost: true }` y el login suma "Los cambios que no habías guardado se perdieron.".
  Si el aviso estaba abierto, se cierra. `next` es la pantalla actual, no el destino que el aviso
  había frenado.
- *(Revisión del PR #45, DD-F35)* El manejador no vacía la caché ni navega por su cuenta: llama a
  `exitSession(client, 'session_expired')`, la misma función del logout y del restablecimiento
  (§6.4.2). El `null` de `['session']` lo dispara si la pestaña presentó una sesión, aunque la query
  sea nueva después de un `clear()`.

### 12.5 Límites de error (*error boundaries*)

- Uno en la ruta raíz (`ErrorBoundary` de React Router): errores de render y de carga de chunks.
- Los errores de datos **no** van a boundaries: cada pantalla los muestra en su matriz de estados
  (queries sin `throwOnError`).

---

## 13. Pantallas

Convenciones de todas las pantallas:

- Un solo `<h1>` por pantalla (en `PageHeader`), foco al `<h1>` al llegar (INV-F10; una pantalla de alta puede declarar otro foco inicial, 003/DD-F21) y
  `document.title` = "{Pantalla} · {Empresa o 'CRM'}": `{Pantalla}` es el texto del `<h1>`, y sin
  sesión en caché va "CRM". La pantalla de error de render (§12.1) usa siempre "· CRM": el
  *boundary* raíz reemplaza a `RootLayout`, así que fija su título y su foco sin leer la caché (P-F18).
- Formularios: validación del cliente **al enviar** y, después del primer intento, al cambiar cada
  campo (`mode: 'onSubmit'`, `reValidateMode: 'onChange'`), ADR-021. Errores debajo del campo con
  `aria-describedby`; error general en un `FormAlert` con `role="alert"` arriba del botón.
- Botón primario a lo ancho en el celular, alto 44 px, texto de progreso mientras envía
  ("Creando cuenta…").
- Leyenda de los wireframes: `[___]` campo, `( )`/`(•)` opción, `[ Botón ]`, `⋮` menú de acciones,
  letras = zonas descritas debajo.

### 13.1 S-01 Registro (`/signup`) · US-1, FR-001, FR-002, SC-001

```text
┌──────────────────────────────────┐
│ A  [ícono app]                   │
│ B  Creá tu cuenta                │
│    Registrá tu empresa y empezá  │
│    a usar el sistema.            │
│ C  ── Tus datos ──────────────── │
│    Tu nombre                     │
│    [____________________________]│
│    Email                         │
│    [____________________________]│
│    Contraseña          [Mostrar] │
│    [____________________________]│
│    Mínimo 10 caracteres.         │
│ D  ── Tu empresa ─────────────── │
│    Nombre de la empresa          │
│    [____________________________]│
│    Rubro de tu empresa           │
│    Precargamos la configuración  │
│    típica de tu rubro.           │
│    ( ) Carpintería de aluminio   │
│    ( ) Genérico                  │
│    Moneda base                   │
│    (•) Pesos (ARS)  ( ) Dólares  │
│    La usamos para totales y      │
│    reportes. No se puede cambiar │
│    después.                      │
│ E  [! Aviso de error general   ] │
│ F  [        Crear cuenta        ]│
│ G  ¿Ya tenés cuenta? Ingresá     │
└──────────────────────────────────┘
```

A: ícono de la app. B: `<h1>` y bajada. C y D: `<fieldset>` con `<legend>`. E: `FormAlert`
(solo si hay error general). F: botón primario. G: enlace a `/login`.

| Campo | Propiedad del contrato | Control | Reglas en el cliente (replican el contrato) | `autocomplete` |
|---|---|---|---|---|
| Tu nombre | `name` | `input` | requerido, trim, 1–120 | `name` |
| Email | `email` | `input type=email` | requerido, trim + minúsculas, formato email, ≤ 254 | `email` |
| Contraseña | `password` | `PasswordInput` | 10–128, distinta del email (sin reglas de composición, DD-6) | `new-password` |
| Nombre de la empresa | `company_name` | `input` | requerido, trim, 1–120 | `organization` |
| Rubro de tu empresa | `industry_template_code` | `RadioGroup` con `items` de `/industry-templates` | requerido (sin opción preseleccionada) | — |
| Moneda base | `base_currency` | `RadioGroup` | `ARS` (preseleccionada) o `USD` | — |
| (oculto) | `timezone` | — | `Intl.DateTimeFormat().resolvedOptions().timeZone`, sin validar en el cliente: si el backend no la conoce, usa `America/Argentina/Buenos_Aires` sin error (DD-27); se corrige después en S-11 | — |

| Estado | Qué ve el usuario |
|---|---|
| Carga | Formulario visible de inmediato; el grupo "Rubro" muestra 2 *skeletons* de opción mientras llega `/industry-templates`; "Crear cuenta" deshabilitado hasta que carguen |
| Vacío | `items` vacío (no debería pasar): en el grupo Rubro "No pudimos cargar los rubros." + "Reintentar" |
| Error | Rubros: error en línea en el grupo con "Reintentar" (el resto del formulario sigue usable). Envío: §12.2 (`409` con "Recuperar contraseña", `422` por campo (§12.3: el servidor usa `invalid_value` en nombre y empresa), `429` con "Hubo muchos intentos de registro seguidos. Esperá {espera} y probá de nuevo. No se creó nada: podés reintentar con los mismos datos." (revisión 4: cupo por IP de 5 y 1 cada 12 min, o cupo global de 30 y 1 por minuto, DD-49; el contrato no dice cuál, y el texto sirve para los dos, DD-F29), `503` con `Retry-After` (registros simultáneos, DD-33) con "Probá de nuevo en unos segundos. No se creó nada: podés reintentar con los mismos datos." (DD-F25), `503`/`500`/red con "Reintentar" conservando lo cargado). Ningún `429` ni `503` se reintenta solo |
| Enviando | Botón "Creando cuenta…" deshabilitado; campos `readOnly` |
| Éxito | `201` → caché con la sesión → `replace` a `/` + toast "¡Listo! Tu empresa quedó creada." + aviso C-01 de verificación |
| Sin permiso | N/A |
| Sesión vencida | N/A (con sesión vigente, `PublicOnly` redirige al panel) |

### 13.2 S-02 Ingresar (`/login`) · US-2.1, US-2.2, FR-003

```text
┌──────────────────────────────────┐        Estado Bloqueado (misma ruta)
│ A  [ícono app]                   │        ┌──────────────────────────────────┐
│ B  Ingresá a tu cuenta           │        │ Por seguridad, pausamos el       │
│ C  [i Tu sesión se cerró. …    ] │        │ ingreso con este email.          │
│    Email                         │        │ Hubo varios intentos fallidos.   │
│    [____________________________]│        │ Podés volver a intentar a las    │
│    Contraseña          [Mostrar] │        │ 14:35 (en 15 minutos) o          │
│    [____________________________]│        │ restablecer tu contraseña ahora. │
│    ¿Olvidaste tu contraseña?     │        │ [ Restablecer contraseña       ] │
│ D  [! El email o la contraseña…] │        │ [ Volver a intentar            ] │
│ E  [          Ingresar          ]│        └──────────────────────────────────┘
│ F  ¿No tenés cuenta? Registrá tu │
│    empresa                       │
└──────────────────────────────────┘
```

C: aviso según `reason` (`session_expired`: "Tu sesión se cerró. Ingresá de nuevo para seguir.", más "Los cambios que no habías guardado se perdieron." si `location.state.unsavedChangesLost` es `true` (DD-F32);
`password_changed`: "Listo, cambiaste tu contraseña. Ingresá con la nueva."; `logged_out`:
"Cerraste sesión."). D: error general. "¿Olvidaste tu contraseña?" lleva el email escrito en
`location.state`.

```mermaid
stateDiagram-v2
    [*] --> Formulario
    Formulario --> Enviando : Ingresar
    Enviando --> Exito : 200
    Enviando --> Formulario : 401 invalid_credentials (contraseña vaciada, mensaje)
    Enviando --> Desactivado : 403 account_disabled
    Enviando --> Bloqueado : 429 login_locked
    Enviando --> Formulario : 429 rate_limited, 503, 500 o red (mensaje)
    Bloqueado --> Formulario : Volver a intentar
    Bloqueado --> [*] : Restablecer contraseña (va a S-03)
    Desactivado --> Formulario : cambiar datos
    Exito --> [*] : replace a next o al panel
```

| Estado | Qué ve el usuario |
|---|---|
| Carga | Formulario inmediato (la comprobación de sesión no bloquea la pantalla) |
| Vacío | N/A |
| Error | §12.2: `invalid_credentials` (mensaje único, nunca dice si el email existe), `account_disabled` (aviso persistente), `rate_limited`, `503`/`500`/red |
| Bloqueado | Panel de la derecha. Hora = ahora + `Retry-After`, en la zona del navegador, redondeada al minuto siguiente (una hora exacta no se mueve). Minutos = los de reloj entre ahora truncado al minuto y esa hora, mínimo 1 (14:20:30 + 900 s → "a las 14:36 (en 16 minutos)"). El texto se arma con el instante en que llegó el `429` (`ApiError.receivedAt`), no con el reloj del render: un re-render posterior muestra la misma hora (P-F18); sin `Retry-After`, va sin hora (§12.2; enmienda de F1, P-F17). "Volver a intentar" siempre habilitado (reintentar durante el bloqueo no lo extiende, DD-7). "Restablecer contraseña" lleva el email (el reset levanta el bloqueo) |
| Enviando | "Ingresando…" |
| Éxito | `clear()` + sesión en caché → `replace` a `safeNextPath(next)` |
| Sin permiso / Sesión vencida | N/A (el aviso de sesión vencida es la zona C) |

### 13.3 S-03 Olvidé mi contraseña (`/forgot-password`) · US-2.3, FR-004, DD-20

```text
┌──────────────────────────────────┐   Estado Enviado
│ ← Volver                         │   ┌──────────────────────────────────┐
│ Recuperá tu contraseña           │   │ Revisá tu email                  │
│ Te mandamos un enlace para crear │   │ Si {email} tiene un usuario, en  │
│ una nueva.                       │   │ unos minutos te llega un enlace  │
│ Email                            │   │ para crear una contraseña nueva  │
│ [____________________________]   │   │ (o tu invitación, si todavía no  │
│ [ Enviar enlace ]                │   │ la aceptaste). El enlace vence   │
└──────────────────────────────────┘   │ en 1 hora.                       │
                                       │ Revisá también el correo no      │
                                       │ deseado.                         │
                                       │ [ Volver a Ingresar ]            │
                                       │ ¿No llegó? Pedilo de nuevo       │
                                       └──────────────────────────────────┘
```

| Estado | Qué ve el usuario |
|---|---|
| Carga / Vacío | N/A (el email puede venir prellenado desde `location.state`) |
| Error | `422` email inválido en el campo; `429` "Hiciste muchos intentos…" (el cupo por IP es el mismo que el de S-04: 5 y 1 cada 12 min, §11.1; la revisión 16 no lo cambió); `503`/`500`/red con "Reintentar" |
| Enviando | "Enviando…" |
| Éxito | Siempre el mismo texto neutro ante `202` (el backend responde igual exista o no el email, INV-13); el foco va al título "Revisá tu email". "Pedilo de nuevo" vuelve al formulario con el email cargado. La respuesta puede tardar distinto según la cuenta (DD-39): la UI no mide ni muestra ese tiempo, y nada de lo que muestra depende de él. Después de 3 pedidos del mismo email el backend sigue respondiendo `202` pero no envía hasta pasados 20 min (DD-9): por eso el estado Enviado suma "Si ya lo pediste varias veces, esperá unos 20 minutos antes de pedirlo de nuevo." (P-F7, aprobada el 2026-10-12) |
| Sin permiso / Sesión vencida | N/A |

### 13.4 S-04 Restablecer contraseña (`/reset-password#token=`) · US-2.3

```text
┌──────────────────────────────────┐
│ Creá una contraseña nueva        │
│ Nueva contraseña       [Mostrar] │
│ [____________________________]   │
│ Mínimo 10 caracteres.            │
│ Al guardarla se cierran tus      │
│ sesiones abiertas en otros       │
│ dispositivos.                    │
│ [ Guardar contraseña ]           │
└──────────────────────────────────┘
```

Sin campo "repetir contraseña": el control de mostrar/ocultar cumple esa función con un campo menos
(DD-F16). `autocomplete="new-password"`.

| Estado | Qué ve el usuario |
|---|---|
| Sin token en la URL ni en `history.state` | "Este enlace está incompleto." / "Abrilo de nuevo desde el email o pedí uno nuevo." + "Pedir un enlace nuevo" (→ S-03) |
| Carga | N/A (no hay vista previa: el token se valida al enviar) |
| Error | `token_invalid` → estado Enlace inválido: "Este enlace ya no sirve. Vence a la hora o ya se usó." + "Pedir un enlace nuevo". `422` (`too_short`, `too_long`, `same_as_email`) en el campo; `429` (mismo cupo por IP que S-03, §11.1), `503`, `500`, red |
| Enviando | "Guardando…" |
| Éxito | `204` → salida de sesión (`exitSession`, `password_changed`, DD-F35): `clear()` → `replace` a `/login?reason=password_changed` |
| Sin permiso / Sesión vencida | N/A (si había una sesión del mismo usuario, el backend la cerró; por eso `clear()`) |

### 13.5 S-05 Confirmar email (`/verify-email#token=`) · US-1.3, DD-13

```text
┌──────────────────────────────────┐   Éxito
│ Confirmá tu email                │   ┌──────────────────────────────────┐
│ Tocá el botón para confirmar     │   │ ¡Listo! Tu email quedó           │
│ que este email es tuyo.          │   │ confirmado.                      │
│ A Si no creaste una cuenta con   │   │ [ Ir al inicio ] / [ Ingresar ]  │
│   este email, no lo confirmes:   │   └──────────────────────────────────┘
│   confirmarlo le daría acceso a  │
│   quien la creó.                 │
│ [ Confirmar mi email ]           │
└──────────────────────────────────┘
```

Confirmación con **botón** y no automática al abrir (DD-F3). A: párrafo de texto (revisión 4,
P-F10) que repite el aviso que DD-46 (4) agrega al email de confirmación (T-B1010). Como confirmar
pide un toque, esta pantalla es la última oportunidad de no confirmar una cuenta que creó otra
persona.

| Estado | Qué ve el usuario |
|---|---|
| Sin token | "Este enlace está incompleto." + con sesión y el email sin confirmar: "Reenviar email de confirmación"; con sesión y el email ya confirmado: "Tu email ya está confirmado. No hace falta otro enlace." + "Ir al inicio" (DD-F31); sin sesión: "Ingresar" |
| Inicial (con token) | Título, bajada, el párrafo A y "Confirmar mi email". Ningún `POST` hasta tocar el botón |
| Error | `token_invalid`: "Este enlace de confirmación ya no sirve. Vence a las 48 horas o ya se usó." + con sesión y el email sin confirmar: "Reenviar email de confirmación" (resultado en la misma pantalla con los textos de C-01, §13.13: `202` con "Listo, te lo reenviamos…" o, si `/me` releído ya trae el email confirmado, el toast de DD-F31, la variante siguiente y el foco al `<h1>`; `429`, del cupo por IP o del cupo por usuario, con "Ya te lo mandamos hace poco." y la espera); con sesión y el email ya confirmado: "Tu email ya está confirmado. No hace falta otro enlace." + "Ir al inicio", sin "Reenviar" (DD-F31); sin sesión: "Ingresá y pedí uno nuevo desde el aviso" + "Ingresar". `429` (cupo por IP compartido con el reenvío, §11.1), `503`, `500`, red |
| Enviando | "Confirmando…" |
| Éxito | `204` → `invalidateQueries(session)`; con sesión "Ir al inicio", sin sesión "Ingresar". No dice "ya podés invitar", porque el `204` no dice de quién era el token: el enlace puede ser de otra cuenta que la de la sesión abierta. El aviso C-01 y BR-F14 se actualizan solos con `/me` |
| Sin permiso / Sesión vencida | N/A (funciona con o sin sesión) |

Anuncios (INV-F19; enmienda de F4, P-F20): la pantalla monta desde el inicio dos `LiveRegion`
vacías. Debajo del título, la del resultado de confirmar ("¡Listo! Tu email quedó confirmado.");
al pie, la del resultado del reenvío ("Listo, te lo reenviamos…" o "Si todavía no lo
confirmaste…"). Las dos llevan un `FormAlert` con `announce={false}`. Cada error va una sola vez,
en un `FormAlert` de error (`role="alert"`). "Tu email ya está confirmado. No hace falta otro
enlace." no lleva región: al entrar se lee después del `<h1>`, y tras el reenvío lo anuncia el
toast (DD-F31).

### 13.6 S-06 Aceptar invitación (`/accept-invitation#token=`) · US-3.2, DD-1, DD-4

```text
┌──────────────────────────────────┐
│ A  Te invitaron a                │
│    Aberturas Norte               │  ← tenant_name
│    como Operador                 │  ← role (el vigente: una reinvitación puede haberlo cambiado)
│    La invitación vence el 6/10.  │  ← expires_at (zona del navegador)
│ B  [! Tenés una sesión abierta …]│  (BR-F12, solo si hay sesión)
│    Email                         │
│    [juan@…          ] (solo lect.)│
│    Tu nombre                     │
│    [____________________________]│
│    Contraseña          [Mostrar] │
│    [____________________________]│
│ C  [    Aceptar invitación     ] │
└──────────────────────────────────┘
```

| Estado | Qué ve el usuario |
|---|---|
| Sin token | "Este enlace está incompleto." / "Abrilo de nuevo desde el email." |
| Carga | *Skeleton* de la zona A y del formulario (`POST /auth/invitations/preview`) |
| Error de vista previa | `token_invalid`: "Esta invitación ya no es válida. Venció, ya se usó o la reemplazó una más nueva." + "Si todavía no la aceptaste, pedí una nueva con tu email" (→ S-03: el backend reemite la invitación, DD-20) + "¿Ya tenés usuario? Ingresá". `429` (cupo por IP compartido con la aceptación, §11.1; sin formulario hasta reintentar), `503`/red con "Reintentar" (la revisión 16 no cambió este cupo) |
| Error al aceptar | `token_invalid` (venció entre la vista previa y el envío) → mismo estado inválido. `422` por campo: `name` llega como `invalid_value` y `password` como `too_short`/`too_long`/`same_as_email` (§12.3; `same_as_email` se valida también en el cliente con el email de la vista previa). `429` (una aceptación gasta 2 pedidos del cupo compartido, §11.1) |
| Enviando | "Aceptando…" |
| Éxito | `201` → `clear()` → sesión en caché → `replace` a `/` + toast "¡Bienvenido/a a {empresa}!" |
| Sin permiso / Sesión vencida | N/A |

### 13.7 S-07 Panel inicial (`/`) · US-1 (prueba independiente)

```text
┌──────────────────────────────────┐
│ H [logo] Aberturas Norte         │  ← shell (encabezado)
│ V [Confirmá tu email: …  Reenviar ×]│ ← C-01 si corresponde
│ B  Hola, Ana                     │
│    ┌──────────────────────────┐  │
│    │ Aberturas Norte          │  │
│    │ Rubro: Carpintería de    │  │
│    │ aluminio                 │  │
│    │ Moneda base: Pesos (ARS) │  │
│    └──────────────────────────┘  │
│ P  Primeros pasos (solo Admin.)  │
│    [> Completá los datos de tu  ]│
│    [  empresa (para los         ]│
│    [  presupuestos)             ]│
│    [> Invitá a tu equipo        ]│
│ N  [ Inicio ]      [ Ajustes ]   │  ← barra inferior (shell)
└──────────────────────────────────┘
```

| Estado | Qué ve el usuario |
|---|---|
| Carga | Saludo con el nombre de `['session']` (ya cargada por el guard); tarjeta de empresa en *skeleton* hasta `['tenant']` y `['industry-templates']` |
| Vacío | N/A. Si el código de rubro no está en el catálogo, se muestra el código tal cual |
| Error | Tarjeta de empresa: "No pudimos cargar los datos de tu empresa." + "Reintentar" (el resto de la pantalla sigue) |
| Éxito | Como el wireframe. El Operador ve la tarjeta sin "Primeros pasos". *(Revisión 4, BR-F14)* Administrador con `email_verified = false`: "Invitá a tu equipo" no es un enlace. Aparece deshabilitado, con el aviso W debajo ("Confirmá tu email para invitar a tu equipo." + "Reenviar email de confirmación", §13.9); "Completá los datos de tu empresa" sigue igual. Cuando `/me` trae `email_verified = true` (por ejemplo, al volver de confirmar en otra pestaña, DD-F28), pasa a ser el enlace normal |
| Sin permiso | N/A (todos los roles ven el panel) |
| Sesión vencida | §12.4 |

### 13.8 S-08 Ajustes (`/settings`) · FR-007, US-2

```text
┌──────────────────────────────────┐
│ Ajustes                          │
│ ┌──────────────────────────────┐ │
│ │ Ana Pérez                    │ │
│ │ ana@… · Administrador        │ │
│ └──────────────────────────────┘ │
│ Tu empresa        (solo Admin.)  │
│ [> Datos de la empresa         ] │
│ [> Usuarios                    ] │
│                                  │
│ ──────────────────────────────── │
│ [  Cerrar sesión               ] │  ← separado, estilo destructivo suave
└──────────────────────────────────┘
```

| Estado | Qué ve el usuario |
|---|---|
| Carga / Vacío | N/A (usa `['session']`) |
| Error | Cerrar sesión con error de red: toast "No pudimos cerrar la sesión. Revisá tu conexión." y se queda (la cookie sigue válida en el servidor: no se finge un cierre) |
| Enviando | "Cerrando sesión…" |
| Éxito | `204` → salida de sesión (`exitSession`, `logged_out`, DD-F35): `clear()` → `replace` a `/login?reason=logged_out`. Desde el `204` hasta que aparece el login se ve la pantalla de arranque (§6.4.2) |
| Sin permiso | El Operador no ve la sección "Tu empresa" (BR-F04) |
| Sesión vencida | §12.4 |

En escritorio, "Cerrar sesión" también está en el menú del usuario de la barra lateral.

*(Revisión del PR #45, P-F24 (2))* **Con cambios sin guardar** (un `useUnsavedChangesGuard` activo,
`hasUnsavedChanges()`; hoy solo S-11, a la que se llega con el menú de escritorio), "Cerrar sesión"
abre primero el aviso de salida. Es un `ConfirmDialog` con el título y la descripción del aviso de
S-11 ("Tenés cambios sin guardar. ¿Salir igual?" / "Si salís ahora, se pierden los cambios que
todavía no se guardaron."), los botones "Quedarme" y "Cerrar sesión" (destructivo) y el mismo foco
inicial que el de S-11.

- **"Quedarme"**: cierra el aviso sin mandar nada, y el foco vuelve al botón del menú del usuario
  (INV-F10).
- **"Cerrar sesión"**: manda el `POST`. Con el `204`, la salida no vuelve a preguntar (INV-F18) y el
  login no suma la línea de cambios perdidos, porque el usuario eligió descartarlos.
- **Si el `POST` falla**: el toast de error, y la pantalla sigue con lo escrito, como sin cambios.

El aviso se abre con el menú ya cerrado, para que el foco no se pierda entre los dos componentes de
Radix. Antes de esta revisión, el aviso de S-11 frenaba la navegación después del `204`, y
"Quedarme" dejaba la pantalla montada sin sesión.

### 13.9 S-09 Usuarios (`/settings/users`) · US-3, FR-005, FR-008

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Usuarios              [+ Invitar]│
│ ┌──────────────────────────────┐ │
│ │ Ana Pérez (vos)          [⋮] │ │
│ │ ana@…                        │ │
│ │ Administrador · [Activo]     │ │
│ ├──────────────────────────────┤ │
│ │ juan@…                   [⋮] │ │
│ │ Operador · [Invitado]        │ │
│ │ La invitación vence el 6/10, │ │
│ │ 14:30                        │ │
│ ├──────────────────────────────┤ │
│ │ pedro@…                  [⋮] │ │
│ │ Operador · [Invitado]        │ │
│ │ La invitación venció el 20/9.│ │
│ │ Reenviala para que pueda     │ │
│ │ entrar.                      │ │
│ ├──────────────────────────────┤ │
│ │ Luis Gómez               [⋮] │ │
│ │ luis@…                       │ │
│ │ Operador · [Desactivado]     │ │
│ └──────────────────────────────┘ │
└──────────────────────────────────┘
```

Lista semántica (`<ul>`) de tarjetas en todos los tamaños (una sola estructura; en escritorio se
ensancha). Estado con texto, no solo color. El menú `⋮` es un `DropdownMenu` con nombre accesible
"Acciones para {nombre o email}". Nombres largos y emails largos hacen *wrap*
(`overflow-wrap: anywhere`), sin truncar.

**Email sin confirmar (revisión 4, BR-F14, P-F8)**: con `session.user.email_verified = false` la
pantalla suma, debajo del título, el aviso W. "+ Invitar" queda deshabilitado y descrito por el
aviso (`aria-describedby`):

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Usuarios              [+ Invitar]│  ← deshabilitado
│ W ! Confirmá tu email para       │
│   invitar a tu equipo.           │
│   Te mandamos un enlace a ana@…. │
│   Si no lo encontrás, pedí uno   │
│   nuevo.                         │
│   [ Reenviar email de          ] │
│   [ confirmación               ] │
│ ┌──────────────────────────────┐ │
│ │ Ana Pérez (vos)          [⋮] │ │
│ │ ana@…                        │ │
│ │ Administrador · [Activo]     │ │
│ └──────────────────────────────┘ │
│ Todavía sos el único usuario.    │
│ [ Invitar ]                      │  ← deshabilitado
└──────────────────────────────────┘
```

W: `VerifyToInviteNotice` (§15.1), un `FormAlert` de advertencia sin `role` propio (`announce={false}`, P-F20). Título:
"Confirmá tu email para invitar a tu equipo."; descripción: "Te mandamos un enlace a {email}. Si no
lo encontrás, pedí uno nuevo."; acción: "Reenviar email de confirmación"
(`POST /auth/email-verification/resend`). El resultado se escribe en la `LiveRegion` del aviso, montada vacía con él (INV-F19), siempre con título y descripción juntos (DD-F29; P-F20):
- `202` y `/me` releído con `email_verified = false` → "Listo, te lo reenviamos. Revisá también el
  correo no deseado." (enmienda H-16: un `202` siempre envía salvo con el email ya confirmado;
  DD-F30 reemplazada);
- `202` y `/me` con `email_verified = true` (se confirmó en otra ventana o dispositivo; el servidor
  no envió nada) → toast "Tu email ya está confirmado. No hace falta otro enlace."; el aviso
  desaparece, todo se habilita y el foco va al `<h1>` (DD-F31);
- `202` y `/me` falla → "Si todavía no lo confirmaste, te mandamos un enlace nuevo. Revisá también
  el correo no deseado.";
- `429` (cupo por IP o por usuario, §11.1) → "Ya te lo mandamos hace poco. Esperá {espera} y
  probá de nuevo." (hasta "20 minutos", DD-F25);
- red, `503` o `500` → el texto de §12.2 con "Reintentar".

Es el mismo aviso en S-07 y en S-10. Cuando `/me` trae `email_verified = true` (al volver a la
pestaña después de confirmar en otra, DD-F28), el aviso desaparece y todo se habilita sin recargar.

Este es el caso esperable. Con DD-46, el único Administrador sin confirmar es el que registró la
empresa, y todavía no pudo invitar a nadie, así que la lista lo tiene solo a él (T-B1009 V9). Las
acciones deshabilitadas de la tabla siguiente para invitados y desactivados solo aparecen con datos
anteriores a la Fase 10 del backend.

Vencimiento de invitaciones (DD-25 del plan, H-4 resuelto): para un `invited`,
`invitation_expires_at` es el vencimiento de su **última** invitación aunque ya haya pasado. Si es
futuro: "La invitación vence el {fecha}"; si pasó: "La invitación venció el {fecha}. Reenviala para
que pueda entrar." (fechas en la zona de la empresa). Si llegara `null` para un invitado (no
debería, según el contrato), no se muestra vencimiento.

**Acciones por estado (BR-F01 a BR-F03)**, calculadas por la función pura `availableUserActions`:

| Estado del usuario | Acciones | Confirmación |
|---|---|---|
| `active` + `admin` | "Cambiar a Operador", "Desactivar" (ambas deshabilitadas si es el único admin activo, con el motivo) | Sí, ambas |
| `active` + `operator` | "Hacer Administrador", "Desactivar" | Sí |
| `invited` | "Reenviar invitación" (deshabilitada con el motivo de BR-F14 si el email del actor no está confirmado), "Cambiar a Operador"/"Hacer Administrador" (DD-26: vale para invitados; nunca dispara `last_admin`), "Desactivar" (su invitación deja de funcionar) | Reenviar: no. Resto: sí |
| `disabled` | "Reactivar" (cambiar el rol de un desactivado no se ofrece: el backend responde `409 invalid_state`). Si nunca aceptó (`name = null`, S-F12) y el email del actor no está confirmado, queda deshabilitada con el motivo de BR-F14 (P-F8). El servidor no lo exige en `reactivate` (DD-46), pero reactivarlo le enviaría una invitación | Sí ("Si nunca aceptó la invitación, le enviamos una nueva") |

Textos de confirmación (`ConfirmDialog`, `AlertDialog` accesible):

| Acción | Título | Descripción | Botón |
|---|---|---|---|
| Hacer Administrador | "¿Hacer Administrador a {nombre}?" | "Va a poder ver toda la información de la empresa y gestionar usuarios." (invitado: "Cuando acepte la invitación, va a poder…") | "Hacer Administrador" |
| Cambiar a Operador | "¿Cambiar a {nombre} a Operador?" | "Deja de ver finanzas, reportes y ajustes." (propio: "Vas a perder el acceso a Ajustes.") | "Cambiar a Operador" |
| Desactivar | "¿Desactivar a {nombre}?" | "No va a poder ingresar y se cierran sus sesiones abiertas. Podés reactivarlo después." (invitado: "Su invitación deja de funcionar."; propio: "Se va a cerrar tu sesión.") | "Desactivar" (destructivo) |
| Reactivar | "¿Reactivar a {nombre}?" | "Va a poder ingresar de nuevo con su contraseña. Si nunca aceptó la invitación, le enviamos una nueva." | "Reactivar" |

Para un invitado, {nombre} es su email (`name` es `null` hasta que acepta).

| Estado | Qué ve el usuario |
|---|---|
| Carga | 3 tarjetas *skeleton* con `aria-busy` |
| Vacío | Solo está el usuario actual: debajo de su tarjeta, `EmptyState` "Todavía sos el único usuario." / "Invitá a alguien de tu equipo para que cargue clientes y proyectos." + "Invitar" (deshabilitado con el email sin confirmar, BR-F14) |
| Error | `ErrorState` "No pudimos cargar los usuarios." + "Reintentar" (con `requestId` en `500`) |
| Acción en curso | El ítem del menú y el botón del diálogo muestran progreso; el resto de la lista sigue usable |
| Éxito de acción | Diálogo cerrado, foco de vuelta al `⋮` de esa fila, toast: "{nombre} ahora es Administrador" / "…ahora es Operador" / "Desactivaste a {nombre}" / "Reactivaste a {nombre}" o "Le enviamos una invitación nueva a {email}" (si volvió a `invited`) / "Reenviamos la invitación a {email}" |
| Error de acción | `last_admin`, `invalid_state`, `not_found` según §12.2 (con refresco de la lista); `403 forbidden` → Sin permiso. *(Revisión 4)* "Reenviar invitación" o "Reactivar" → `429` (cupo compartido por empresa y por IP, DD-48): toast "Por ahora no podemos enviar más invitaciones." con la espera (DD-F29); el diálogo se cierra y la lista no se vuelve a pedir. "Reenviar invitación" → `403 email_not_verified`: toast con el texto de §12.2 y `/me` pedido de nuevo (nunca "Sin permiso", INV-F16) |
| Sin permiso | Guard: "No tenés acceso a esta sección" (Operador por URL, o Administrador al que le bajaron el rol mientras miraba). *(Enmienda de F7, DD-F34)* Si al entrar el permiso en caché ya estaba denegado, antes se ve "Comprobando tu acceso…" mientras se relee `/me` (§6.4.1): con un `401`, va al login en lugar de "Sin permiso" |
| Sesión vencida | §12.4. Si el Administrador se desactivó a sí mismo, el siguiente request da `401` y cae acá. También si otro Administrador lo desactivó mientras hacía una acción: el servidor relee al actor bajo el lock de la empresa y responde `401` (DD-44, revisión 4) |

### 13.10 S-10 Invitar usuario (`/settings/users/invite`) · US-3.1, DD-5, DD-21, DD-26

```text
┌──────────────────────────────────┐
│ ← Usuarios                       │
│ Invitar a alguien                │
│ Le mandamos un email para que    │
│ cree su contraseña. La invitación│
│ vence en 7 días.                 │
│ Email                            │
│ [____________________________]   │
│ Rol                              │
│ (•) Operador                     │
│     Carga clientes, proyectos,   │
│     presupuestos y cobros. No ve │
│     finanzas ni ajustes.         │
│ ( ) Administrador                │
│     Ve y gestiona todo.          │
│ [ Enviar invitación ]            │
│ [ Cancelar ]                     │
└──────────────────────────────────┘
```

| Estado | Qué ve el usuario |
|---|---|
| Carga / Vacío | N/A (formulario; `['users']` se usa solo para BR-F11 si ya está en caché) |
| Email sin confirmar (revisión 4, BR-F14) | Con `session.user.email_verified = false`: título y bajada de siempre, el aviso W de §13.9 **en lugar del formulario** (no se ofrece completar algo que no se puede enviar) y "Volver a Usuarios". Ningún `POST /users/invitations`. Cuando `/me` trae `email_verified = true` (DD-F28), aparece el formulario con "Operador" seleccionado, sin mover el foco |
| Error | `409 email_taken` en el campo email (+ BR-F11); `422` por campo (`email`: `invalid_format`; `role`: `invalid_value`, "Elegí un rol."); `429` con "Por ahora no podemos enviar más invitaciones." y la espera (cupo por empresa compartido con "Reactivar" y con los demás Administradores, y cupo por IP, DD-48; DD-F29), con lo cargado conservado; `403 email_not_verified` (la caché decía confirmado): `FormAlert` de advertencia con el texto de §12.2 y "Reenviar email de confirmación", lo cargado se conserva y se pide `/me` de nuevo (si confirma `false`, la pantalla pasa al estado anterior); `403 forbidden` → Sin permiso; `401` → §12.4 (también si al actor lo desactivaron mientras tanto, DD-44); `503`/`500`/red con "Reintentar" |
| Enviando | "Enviando…" |
| Éxito | `201`: vuelve a Usuarios + toast "Invitación enviada a {email}. Vence el {fecha}." · `200` con el mismo rol que tenía: "{email} ya estaba invitado: le reenviamos la invitación." · `200` con otro rol (se compara con `['users']` en caché; si no está, se usa el texto neutro anterior): "{email} ya estaba invitado: le reenviamos la invitación como {Rol}." |
| Sin permiso / Sesión vencida | Guard / §12.4 |

### 13.11 S-11 Datos de la empresa (`/settings/company`) · US-4, DD-11, DD-15, DD-16, DD-31

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Datos de la empresa              │
│ Se usan en los PDF de tus        │
│ presupuestos.                    │
│ L  ── Logo ───────────────────── │
│    [ imagen 96×96 o iniciales ]  │
│    PNG o JPG. Si la imagen es    │
│    muy grande, la achicamos.     │
│    [ Cambiar logo ] [ Quitar ]   │
│    (i) Preparando la imagen…     │  ← región aria-live
│ F  ── Datos ──────────────────── │
│    Nombre de la empresa *        │
│    [____________________________]│
│    Razón social                  │
│    [____________________________]│
│    CUIT                          │
│    [____________________________]│
│    11 números, con o sin guiones.│
│    Dirección                     │
│    [____________________________]│
│    Teléfono                      │
│    [____________________________]│
│    Email de contacto             │
│    [____________________________]│
│    Zona horaria                  │
│    [ America/Argentina/Buenos_… v]│
│    Moneda base: Pesos (ARS)      │
│    No se puede cambiar.          │
│ S  [ Guardar cambios ]           │
└──────────────────────────────────┘
```

- El logo se sube **al elegir el archivo** (acción independiente del formulario de datos), después
  de prepararlo en el navegador (§13.11.1). El control de archivo tiene `accept="image/png,image/jpeg"`.
- La imagen se muestra con `src` = `logoUrl(tenant)` = `/api/v1/tenant/logo?v={id}-{updated_at}`
  (INV-F14, DD-F12) y `alt="Logo de {empresa}"`; si falla, iniciales de la empresa.
- `PATCH` envía **solo los campos modificados** (`dirtyFields`); un campo opcional vaciado se
  envía como `null` (borra el dato, contrato). `name` y `timezone` nunca se envían como `null` (el
  nombre vacío lo frena la validación del cliente; la zona es un selector) y `base_currency` nunca
  se envía: cualquiera de los dos casos es un `400` (DD-43, INV-F15). Si nada cambió de verdad, el
  servidor responde `200` sin tocar `updated_at` (DD-43 (4)); por eso **reintentar es seguro**.
  CUIT: se valida formato y dígito verificador en el cliente (`isValidCuit`, mismo algoritmo y
  casos que T-B701) y se envía como se escribió, sin espacios en los extremos (el backend
  normaliza). Las formas válidas son las del servidor: 11 dígitos o `NN-NNNNNNNN-N`; guiones en
  otra posición → error de formato.
- Zona horaria: `Select` con dos grupos, "Argentina" primero y "Otras zonas" después, cada uno con
  las zonas de `Intl.supportedValuesOf('timeZone')` en el orden en que llegan. "Argentina" reúne las
  `America/Argentina/*` y los seis nombres anteriores de esas zonas que IANA conserva como enlaces
  (`America/Buenos_Aires`, `America/Catamarca`, `America/Cordoba`, `America/Jujuy`,
  `America/Mendoza`, `America/Rosario`), porque algunos navegadores listan la zona con el nombre
  anterior (S-F11). La zona guardada de la empresa está **siempre** en la lista, aunque `Intl` no la
  devuelva: va primera en su grupo y, *(P-F22)* si `Intl` lista la misma zona con otro nombre (por ejemplo `America/Buenos_Aires` para `America/Argentina/Buenos_Aires`, o al revés), ese otro nombre no se muestra: queda una sola opción, con el nombre guardado, y el campo no queda modificado sin que el usuario lo toque (DD-F27, revisada en P-F21 y P-F22). Una zona desconocida para el backend
  da `422 invalid_timezone` en el campo.
- *(Enmienda de F6, P-F21)* Las zonas L y F del esquema llevan su `<h2>`: "Logo" (una `<section>`
  nombrada con `aria-labelledby`) y "Datos" (el título del `<form>`, que se nombra con él).
- *(Enmienda de F6, P-F21)* "Quitar" pide confirmación (`ConfirmDialog`, como en §13.9): título
  "¿Quitar el logo?"; descripción "Vamos a mostrar las iniciales de tu empresa en su lugar. Podés
  subir otro logo cuando quieras."; botones "Cancelar" y "Quitar" (destructivo), que mientras
  espera dice "Quitando logo…" y deja los dos deshabilitados. Al abrir, el foco está en "Cancelar".
  Al cerrar, el foco va a "Cambiar logo" si se quitó ("Quitar" queda deshabilitado) y vuelve a
  "Quitar" si se canceló o falló (INV-F10).
- *(Enmienda de F6, P-F21)* Aviso de salida (`ConfirmDialog`): título "Tenés cambios sin guardar.
  ¿Salir igual?"; descripción "Si salís ahora, se pierden los cambios que todavía no se guardaron.";
  botones "Quedarme" (con el foco al abrir) y "Salir" (destructivo; sigue la navegación frenada).
  Vale para el formulario con cambios y para el logo en curso. Si sale mientras se **prepara** el
  logo, la preparación termina pero no se envía el `PUT`. Si sale mientras se **sube**, el `PUT`
  sigue: si responde bien, el toast "Logo actualizado." aparece en la pantalla siguiente; si falla,
  no se muestra nada y al volver se ve el logo anterior.
- *(Enmienda de F6, P-F22)* Los cambios de la empresa salen **de a uno**, en el orden en que se
  pidieron: guardar los datos, subir el logo y quitarlo (DD-F33, INV-F20). Ninguno se bloquea. Si
  se toca "Guardar cambios" mientras el logo se sube o se quita, el botón pasa enseguida a
  "Guardando…" (los campos quedan de solo lectura, como en cualquier guardado) y el `PATCH` sale
  cuando termina el logo. Si se elige un logo mientras se guardan los datos, se ve "Preparando la
  imagen…" y después "Subiendo logo…", y el `PUT` sale cuando termina el guardado. Cada cambio
  muestra su resultado (toast o mensaje) cuando responde, y uno que falla no frena al siguiente.
  Sin textos nuevos: mientras el guardado espera, "Subiendo logo…" está a la vista arriba.

| Estado | Qué ve el usuario |
|---|---|
| Carga | *Skeleton* de logo y campos, dentro de una `<section>` con nombre accesible "Cargando los datos de tu empresa" y `aria-busy="true"` (como "Cargando usuarios" de S-09; P-F21) |
| Vacío | Campos opcionales vacíos con su ayuda; logo con iniciales y "Todavía no subiste un logo" |
| Error de carga | `ErrorState` "No pudimos cargar los datos de tu empresa." + "Reintentar" |
| Error al guardar | `422` por campo (`invalid_tax_id`, `invalid_format`, `required` e `invalid_value` en el nombre, `invalid_value` en los opcionales largos, `invalid_timezone`; §12.3); `400` (bug del cliente, con `requestId`; INV-F15 lo evita); `503`/`500`/red con "Reintentar" y lo cargado intacto (reintentar es seguro, DD-43) |
| Preparando el logo | "Preparando la imagen…" en la `LiveRegion` de `LogoUploader`, montada vacía con el control (INV-F19, P-F20); "Cambiar logo" y "Quitar" deshabilitados |
| Error de logo | Del cliente (§13.11.1, sin request) · Del servidor (en el control del logo, §12.2–12.3): `413`, `415`, `422` con `field: file` (`invalid_value`: "No pudimos leer la imagen o mide más de 2000 × 2000 px…"; `required`), `400` (con `requestId`), `503`/`500`/red: primero se vuelve a pedir `GET /tenant`. Al quitar, es éxito si trae `has_logo: false`. Al subir, es éxito solo si trae `has_logo: true`, otro `updated_at` **y** el logo vigente (`GET /tenant/logo`, sin caché HTTP) tiene exactamente los bytes enviados: un `updated_at` nuevo no alcanza, porque también lo cambia un `PATCH` de otra sesión (P-F21). Si no, o si la comprobación falla, mensaje con "Reintentar" (DD-42, DD-F26) |
| Enviando | "Guardando…" / "Subiendo logo…" / "Quitando logo…". *(P-F22)* Si hay otro cambio de la empresa en curso, el texto aparece desde el toque y el request sale cuando ese termina (DD-F33) |
| Éxito | Toast "Guardamos los datos de la empresa." / "Logo actualizado." (si se achicó: "Logo actualizado. Lo achicamos para que pese menos.") / "Quitamos el logo."; el encabezado se actualiza sin recargar (nueva URL con `v`) |
| Cambios sin guardar | Al salir: "Tenés cambios sin guardar. ¿Salir igual?", con la descripción y los botones de arriba (`useUnsavedChangesGuard`, DD-F32; P-F21); también mientras se prepara o sube el logo. Un `401` no pide confirmación: va al login, que avisa que los cambios se perdieron (§12.4); *(P-F22)* lo que esperaba en la cola de DD-F33 no se envía. Un guardado o un logo ya pedidos (en curso o en la cola) no se cancelan al elegir "Salir": terminan, y su toast aparece en la pantalla siguiente |
| Sin permiso / Sesión vencida | Guard / §12.4 (DD-F5) |

#### 13.11.1 Preparación del logo en el navegador (P-F2, P-F6, DD-11, DD-31, DD-F11, DD-F20, DD-F21, DD-F22)

**Qué se resuelve**: una foto del logo sacada con el celular (3–6 MB, 4000×3000 px, con EXIF de
orientación y ubicación) tiene que poder subirse aunque el servidor acepte solo PNG/JPEG de hasta
**2 097 152 bytes** (2 MiB, medidos sobre el archivo, DD-31) y 2000×2000 px. Los límites del
servidor **no cambian** y siguen siendo la autoridad (INV-24 del plan); el cliente apunta
exactamente a ellos (DD-F22).

**Constantes** (`features/tenant/logo/limits.ts`):

| Constante | Valor | Por qué |
|---|---|---|
| `LOGO_MAX_SIDE` | 2000 px | Límite del servidor (DD-11), por lado |
| `LOGO_TARGET_MAX_BYTES` | **2 097 152 bytes** (el límite exacto del archivo, igual a `LogoMaxBytes` del backend) | El servidor mide el contenido de la parte `file` (DD-31), que es exactamente el `size` del archivo que prepara el cliente; los encabezados multipart tienen su propio margen de 64 KiB en el límite del cuerpo. Un margen extra no protege de nada y solo baja la calidad o re-codifica un PNG que el servidor aceptaría. Se compara con `≤` (el servidor acepta exactamente 2 097 152, T-B703/T-B705). DD-F22 |
| `LOGO_INPUT_MAX_BYTES` | 20 MiB (**20 971 520 bytes**; se compara con `>`) | Por encima no se lee ni se procesa (memoria del celular). En MiB, como el límite del servidor; el número no aparece en ningún texto (P-F21) |
| `LOGO_INPUT_MAX_PIXELS` | 25 000 000 (25 MP) | Decodificar más consume > 100 MB de memoria; una foto normal de celular tiene 12 MP |
| Escalera JPEG (`maxSide`, calidad) | (2000, 0,90) → (2000, 0,80) → (1600, 0,80) → (1200, 0,80) → (1000, 0,75) | Primero se baja calidad sin perder resolución; después resolución. A 1000 px y 0,75 un JPEG pesa bastante menos de 1 MB |
| Escalera PNG (`maxSide`) | 2000 → 1600 → 1200 → 1000 → 700 | PNG no tiene calidad. A 700×700 los píxeles sin comprimir (RGBA) ocupan 1 960 000 bytes, menos que el límite, así que el último paso prácticamente siempre entra |

Nunca se agranda una imagen: `maxSide` efectivo = `min(paso, lado mayor original)`. Los pasos que así
quedan iguales al anterior (mismo `maxSide` y calidad) se omiten: un PNG de 1500 px prueba 1500,
1200, 1000 y 700 (P-F21).

**Flujo**:

```mermaid
flowchart TD
    A["Archivo elegido"] --> B{"¿Pesa más de 20 MiB?"}
    B -->|"sí"| X1["Rechazo: demasiado grande para procesar"]
    B -->|"no"| C["Leer bytes y detectar el formato por su firma"]
    C --> D{"Formato"}
    D -->|"SVG"| X2["Rechazo: exportalo como PNG"]
    D -->|"GIF, WebP, HEIC u otro"| X3["Rechazo: tiene que ser PNG o JPG"]
    D -->|"PNG o JPEG"| E["Leer ancho y alto del encabezado"]
    E -->|"no se puede leer"| X4["Rechazo: no pudimos leer la imagen"]
    E --> F{"¿Más de 25 MP?"}
    F -->|"sí"| X1
    F -->|"no"| G{"¿PNG dentro de los límites?"}
    G -->|"sí"| U["Subir el original sin tocar"]
    G -->|"no, o es JPEG"| H["Decodificar una vez con createImageBitmap<br/>(aplica la orientación EXIF)"]
    H -->|"falla"| X4
    H --> I["Probar los pasos de la escalera:<br/>dibujar en canvas y codificar"]
    I -->|"algún paso entra"| U2["Subir la versión preparada"]
    I -->|"ninguno entra"| X5["Rechazo: no pudimos achicarla lo suficiente"]
```

Reglas:

- **Formato por firma, no por extensión ni `file.type`**: PNG `89 50 4E 47 0D 0A 1A 0A`; JPEG
  `FF D8 FF`; GIF `GIF8`; WebP `RIFF….WEBP`; HEIC/AVIF `ftyp` en el byte 4; SVG si el texto (tras
  BOM y espacios) empieza con `<?xml` o `<svg`, o `file.type` es `image/svg+xml`.
- **Dimensiones desde el encabezado**, sin decodificar: PNG del chunk `IHDR`; JPEG del primer
  marcador `SOF0`–`SOF15` (salvo `C4`, `C8`, `CC`). Son las dimensiones crudas: con orientación
  EXIF de 90° ancho y alto se invierten, pero el límite es igual para ambos lados. Se buscan en el
  archivo entero, que se lee recién después de saber que pesa ≤ 20 MiB, como hace el servidor con
  `image.DecodeConfig`: un JPEG puede traer más de 1 MiB de EXIF, XMP o ICC antes del `SOF` (P-F21).
- **PNG dentro de los límites** (≤ 2000 px por lado y ≤ 2 097 152 bytes): se sube el archivo
  original, byte a byte (sin pérdida, transparencia intacta).
- **JPEG: siempre se vuelve a codificar** (DD-F21, confirmada por el usuario en P-F6), aunque ya
  cumpla los límites. Así se aplica la orientación EXIF a los píxeles (un logo de foto nunca queda
  de costado en el PDF de 005) y se quitan los metadatos: una foto de celular trae ubicación GPS y
  datos del dispositivo que no deben terminar en un logo que se envía a clientes. El servidor no lo
  hace por su cuenta (guarda los bytes tal cual, INV-24 del plan): si lo sube otro cliente, el
  riesgo queda aceptado del lado del backend (R-13 del plan).
- *(Revisión del PR #45, P-F25; DD-F36)* **Sin metadatos del codificador**: volver a codificar
  quita los metadatos de la foto, porque el canvas solo recibe píxeles. Pero el codificador del
  navegador puede agregar los suyos: WebKit de macOS (ImageIO de Apple) escribe un `APP1`/`Exif` de
  76 bytes sin datos de la foto, y Chromium y WebKit de Linux no escriben ninguno. Por eso
  `encodeBitmap` pasa todo JPEG por `withoutJpegMetadata` (`logo/jpegMetadata.ts`, pura). Antes del
  primer `SOS` deja solo `APP0` (`JFIF`), `APP2` (`ICC_PROFILE`) y `APP14` (`Adobe`), que cambian
  cómo se decodifica la imagen, y quita los demás `APPn` y todo `COM`. Desde el `SOS` copia los bytes
  sin tocarlos. Si no hay nada que quitar, devuelve el mismo `Blob`. Si el JPEG no se puede recorrer
  hasta el `SOS`, el paso falla y cuenta como uno que no entró: nunca sube tal cual. El servidor sigue
  sin tocar los bytes (DD-11).
- **PNG que no cumple**: se vuelve a codificar como **PNG** (conserva la transparencia: el canvas
  arranca transparente y no se pinta fondo).
- **JPEG que no cumple**: se codifica como **JPEG** (no tiene transparencia; convertirlo a PNG lo
  haría más pesado).
- **Decodificación**: una sola vez por archivo, con `createImageBitmap(file, { imageOrientation:
  'from-image' })` (Chrome 112, Firefox 111, Safari 16: NFR-F02); cada paso de la escalera dibuja
  ese bitmap en un `<canvas>` del tamaño destino con `imageSmoothingQuality = 'high'` y codifica con
  `canvas.toBlob(tipo, calidad)`. Al terminar se libera (`bitmap.close()`).
- **Un paso "entra"** si el `Blob` resultante, ya sin metadatos (DD-F36), pesa ≤ 2 097 152 bytes (y,
  por construcción, su lado mayor es ≤ 2000). Si un paso falla al codificar (`toBlob` devuelve `null`
  o lanza, o *(P-F25)* su JPEG no se puede recorrer hasta el `SOS`), cuenta como
  que no entró y se prueba el siguiente; si no entra ninguno, `cannot_shrink` (P-F21).
- **Resultado**: un `File` (`logo.png` o `logo.jpg`, el nombre no importa: el servidor genera la
  clave) que va a `putTenantLogo` como única parte `file`. El servidor vuelve a validar tipo,
  tamaño y dimensiones. `resized` es verdadero si hubo que achicar: el original superaba los
  límites o el primer paso de la escalera no entró. Un JPEG que entra al primer paso (solo se volvió
  a codificar, DD-F21) da `resized: false` y el toast "Logo actualizado." (BR-F13; P-F21).
- **Sin dependencias**: todo con APIs del navegador (DD-F20). Sin *Web Worker*: `toBlob` ya es
  asíncrono y la UI muestra "Preparando la imagen…".

Mensajes (en el control del logo, `role="alert"`; no hay request):

| Motivo (`LogoRejectReason`) | Texto |
|---|---|
| `svg` | "No podemos usar logos en SVG. Exportalo como PNG desde el programa donde lo tenés y subilo de nuevo." |
| `unsupported_format` | "El logo tiene que ser una imagen PNG o JPG." |
| `unreadable` | "No pudimos leer la imagen. Probá con otro archivo PNG o JPG." |
| `too_large_to_process` | "La imagen es demasiado grande para prepararla en este dispositivo. Probá con una captura de pantalla del logo o con una imagen más chica." |
| `cannot_shrink` | "No pudimos achicar la imagen lo suficiente. Probá con otra imagen del logo." |

**Cómo se prueba**: las funciones puras (firma, dimensiones, plan, escalera, incluidos los bordes
2 097 152 / 2 097 153 bytes) con tablas de bytes en Vitest (T-F604); la pantalla con el adaptador
de canvas sustituido, porque jsdom no tiene `createImageBitmap` ni canvas (T-F603); el adaptador
real con imágenes de verdad en Playwright, Chromium y WebKit (T-F706). *(Revisión del PR #45,
P-F25)* `withoutJpegMetadata` se prueba con tablas de bytes. `encodeBitmap` se prueba en jsdom con
el codificador del navegador sustituido (`getContext` y `toBlob` del prototipo de
`HTMLCanvasElement`) por uno que devuelve un JPEG con el `APP1` de WebKit de macOS (T-F707). El CI
corre WebKit de Linux, cuyo codificador no agrega metadatos, así que ahí el E2E no distingue si
`encodeBitmap` los quita. La corrida de T-F706 en WebKit de macOS se hace a mano antes de liberar y
se reporta.

### 13.12 S-12 No encontrado (`*`)

"No encontramos esta página." + "Ir al inicio" (lleva a `/`, que manda al login si no hay sesión).
Sin shell.

### 13.13 Shell (`AppShell`) y avisos

```text
Celular (< 1024 px)                          Escritorio (≥ 1024 px)
┌──────────────────────────────────┐         ┌────────────┬───────────────────────────────┐
│ H [logo] Aberturas Norte         │         │ [logo]     │ V [Confirmá tu email …      ] │
│ O [Sin conexión. Revisá …      ] │         │ Aberturas  │                               │
│ V [Confirmá tu email … Reenviar ×]│        │ Norte      │  <contenido, máx. 768 px>     │
│                                  │         │            │                               │
│   <contenido>                    │         │ > Inicio   │                               │
│                                  │         │ > Ajustes  │                               │
│                                  │         │            │                               │
│ N  [⌂ Inicio]      [⚙ Ajustes]   │         │ Ana Pérez ▾│                               │
└──────────────────────────────────┘         └────────────┴───────────────────────────────┘
```

H: encabezado con logo (o iniciales) y nombre de la empresa (`['tenant']`, con *fallback* a
`session.tenant.name` mientras carga). O: C-02 (`role="status"`). V: C-01. N: barra inferior fija
con íconos **y** texto, respetando `env(safe-area-inset-bottom)`; el contenido reserva ese alto y
`scroll-padding-bottom` para que el foco nunca quede tapado (WCAG 2.4.11). Enlace "Saltar al
contenido" como primer elemento enfocable. El menú del usuario (escritorio) tiene nombre, rol y
"Cerrar sesión".

**C-01 Aviso "Confirmá tu email"** (BR-F05): "Confirmá tu email: te mandamos un enlace a
{email}." + "Reenviar" + botón "Ocultar" con nombre accesible ("Ocultar" lo esconde en esta pestaña
hasta que cambie la sesión, §10.1; P-F20). Resultado de "Reenviar":
- `202`: se vuelve a pedir `/me` ("Enviando…" sigue hasta la respuesta) y el texto sale de esa
  lectura (DD-F31): con `email_verified = false`, "Listo, te lo reenviamos. Revisá también el correo
  no deseado." (enmienda H-16: un `202` siempre envía, salvo con el email ya confirmado; DD-F30
  reemplazada); con `email_verified = true` (confirmado en otra ventana o dispositivo; el servidor no
  envió nada), toast "Tu email ya está confirmado. No hace falta otro enlace.", el aviso desaparece
  y el foco va al `<h1>`; si `/me` falla, "Si todavía no lo confirmaste, te mandamos un enlace
  nuevo. Revisá también el correo no deseado.";
- `429` (cupo por IP o por usuario, §11.1; el contrato no dice cuál): "Ya te lo mandamos hace
  poco." (título) + "Esperá {espera} y probá de nuevo." (descripción), siempre los dos (DD-F29,
  P-F20). `{espera}` va de "unos segundos" a "20 minutos"
  (DD-F25). Con los dos cupos agotados, el primer `429` trae la espera del cupo por IP (≤ 180 s)
  y, al reintentar, puede llegar otro con la del cupo por usuario: cada uno muestra su espera y
  ninguno promete que el reintento funcione;
- red, `503` o `500`: título y descripción de §12.2 (contexto `resendVerification`); "Reenviar"
  sigue habilitado (P-F20).

El resultado, también el de error, se escribe en una sola `LiveRegion` (`role="status"`) que está
en el aviso, vacía, desde que aparece. Mientras dice "Enviando…" se vacía, así un resultado igual
al anterior se vuelve a anunciar (INV-F19; P-F20). En S-07, S-09 y S-10 convive con el
aviso W de BR-F14, que tiene su propio "Reenviar email de confirmación" (P-F11). Desaparece solo
cuando `/me` trae `email_verified = true`, también después de restablecer la contraseña
(DD-46 (2)).

**C-02 Aviso "Sin conexión"**: aparece con el evento `offline`, desaparece con `online`. El texto se
escribe en una `LiveRegion` que `RootLayout` mantiene montada, y vacía mientras hay conexión
(INV-F19; P-F20).

---

## 14. Secuencias principales

### 14.1 Ingresar con bloqueo por intentos (US-2.1, US-2.2)

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant L as S-02 Ingresar
    participant Q as TanStack Query
    participant API as /api/v1

    U->>L: email y contraseña, Ingresar
    L->>L: validación del cliente (formato, requeridos)
    L->>Q: login.mutate(datos)
    L-->>U: botón Ingresando y campos de solo lectura
    Q->>API: POST /auth/login
    alt 200 SessionInfo + cookie
        Q->>Q: clear y setQueryData session
        L-->>U: replace a next o al panel
    else 401 invalid_credentials
        L-->>U: El email o la contraseña no son correctos, contraseña vaciada y enfocada
    else 403 account_disabled
        L-->>U: Tu usuario está desactivado, pedile a un administrador
    else 429 login_locked con Retry-After
        L-->>U: estado Bloqueado con la hora y Restablecer contraseña
    else 503, 500 o sin conexión
        L-->>U: mensaje con Reintentar, datos conservados
    end
```

### 14.2 Registro con email ya registrado (US-1.2, DD-19, DD-21)

```mermaid
sequenceDiagram
    autonumber
    actor V as Visitante
    participant S as S-01 Registro
    participant API as /api/v1
    participant F as S-03 Olvidé mi contraseña

    V->>S: completa los 6 campos, Crear cuenta
    S->>API: POST /auth/signup con timezone del navegador
    alt 201 SessionInfo
        S-->>V: panel con toast y aviso de verificación
    else 409 email_already_registered con suggested_action password_reset
        S-->>V: Ya existe un usuario con ese email y botón Recuperar contraseña
        V->>F: Recuperar contraseña (email en location.state)
        V->>F: Enviar enlace
        F->>API: POST /auth/password-reset
        API-->>F: 202
        F-->>V: Revisá tu email (texto neutro)
    else 429 rate_limited por IP o global, con Retry-After
        S-->>V: Hubo muchos intentos de registro seguidos, esperá y reintentá, no se creó nada
    end
```

### 14.3 Invitación de punta a punta (US-3.1, US-3.2)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    actor O as Invitado
    participant UI as SPA
    participant API as /api/v1
    participant M as Email

    Note over A,UI: con email_verified false, S-10 muestra el aviso en lugar del formulario (BR-F14)
    A->>UI: S-10 email y rol Operador, Enviar invitación
    UI-->>A: botón Enviando y campos de solo lectura
    UI->>API: POST /users/invitations
    alt 201 User invitado
        UI-->>A: vuelve a Usuarios, toast con vencimiento
    else 200 User (ya estaba invitado, rol actualizado si cambió)
        UI-->>A: toast Ya estaba invitado, reenviamos
    else 409 email_taken
        UI-->>A: error en el campo email (y sugerencia de reactivar si corresponde)
    else 403 email_not_verified
        UI-->>A: aviso Confirmá tu email para invitar, con Reenviar email de confirmación
        UI->>API: GET /me
    else 429 rate_limited con Retry-After
        UI-->>A: Por ahora no podemos enviar más invitaciones, esperá n minutos, datos conservados
    end
    API-->>M: el worker envía el enlace con el token en el fragmento
    O->>UI: abre /accept-invitation con el token
    UI->>UI: useLinkToken mueve el token del fragmento a history.state
    UI->>API: POST /auth/invitations/preview (token en el body)
    UI-->>O: skeleton mientras espera
    alt 200 InvitationPreview
        UI-->>O: Te invitaron a empresa como Operador, formulario
        O->>UI: nombre y contraseña, Aceptar invitación
        UI->>API: POST /auth/invitations/accept
        alt 201 SessionInfo + cookie
            UI->>UI: clear y setQueryData session
            UI-->>O: panel con toast de bienvenida
        else 400 token_invalid
            UI-->>O: Esta invitación ya no es válida, pedir una nueva
        end
    else 400 token_invalid
        UI-->>O: Esta invitación ya no es válida, pedir una nueva por email
    end
```

### 14.4 Subir un logo desde una foto del celular (US-4, P-F2)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as S-11 Datos de la empresa
    participant L as prepareLogo
    participant C as Canvas del navegador
    participant API as /api/v1

    A->>P: Cambiar logo, elige foto JPEG de 5 MB 4000x3000
    P-->>A: Preparando la imagen (botones deshabilitados)
    P->>L: prepareLogo(file)
    L->>L: firma JPEG, dimensiones del encabezado, plan de re-codificación
    L->>C: createImageBitmap con orientación EXIF
    loop pasos de la escalera hasta que entre en 2097152 bytes
        L->>C: dibujar a maxSide y codificar JPEG con calidad
        C-->>L: blob
    end
    alt algún paso entra en el límite
        L-->>P: ok con File preparado y resized true
        P-->>A: Subiendo logo
        P->>API: PUT /tenant/logo multipart con una sola parte file
        alt 200 Tenant con updated_at nuevo
            P-->>A: toast Logo actualizado, lo achicamos; img con nueva URL v
        else 413, 415, 422 file o 400
            P-->>A: mensaje en el control del logo
        else 5xx o sin red
            P->>API: GET /tenant
            API-->>P: Tenant vigente
            opt has_logo true y updated_at distinto del de antes
                P->>API: GET /tenant/logo sin cache HTTP
                API-->>P: bytes del logo vigente
            end
            P-->>A: Logo actualizado si son los bytes enviados, si no mensaje con Reintentar
        end
    else ninguno entra o no se puede leer
        L-->>P: ok false con el motivo
        P-->>A: mensaje en el control del logo, sin request
    end
```

*(Enmienda de F6, P-F22)* Guardar los datos mientras el logo se sube (DD-F33, INV-F20). Al revés
(elegir un logo mientras se guardan los datos) es simétrico: el `PUT` espera al `PATCH`.

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as S-11 Datos de la empresa
    participant Q as Cola de cambios de la empresa
    participant API as /api/v1

    A->>P: elige un logo, ya preparado
    P->>Q: subir logo
    Q->>API: PUT /tenant/logo
    P-->>A: Subiendo logo
    A->>P: cambia el teléfono y toca Guardar cambios
    P->>Q: guardar datos
    P-->>A: Guardando, campos de solo lectura
    Note over Q,API: el PATCH espera en la cola, todavía no salió
    alt el PUT responde 200 o un error que no es 401
        API-->>Q: respuesta del PUT
        Q-->>P: si es 200 cancela lecturas en vuelo y escribe la respuesta, toast o mensaje del logo
        Q->>API: PATCH /tenant con phone
        API-->>Q: Tenant con el teléfono nuevo y el logo vigente
        Q-->>P: cancela lecturas en vuelo y escribe la respuesta, la más nueva
        P-->>A: toast Guardamos los datos de la empresa
    else el PUT responde 401
        API-->>Q: 401 unauthenticated
        Q-->>P: clear de la caché, que vacía también la cola
        P-->>A: login con Los cambios que no habías guardado se perdieron, el PATCH no sale
    end
```

### 14.5 Entrar a una sección de Administrador con el permiso denegado en caché (DD-F34, T-F702)

El Operador tiene la app abierta en el panel, y otro Administrador lo desactiva desde otro
navegador. El backend revoca su sesión (DD-41), pero la caché del Operador todavía tiene su
`SessionInfo`. Contrato completo en §6.4.1.

```mermaid
sequenceDiagram
    autonumber
    actor O as Operador
    participant R as Router
    participant G as RequirePermission
    participant Q as TanStack Query
    participant H as Manejador global
    participant API as /api/v1

    O->>R: navega a /settings/users sin recargar
    R->>G: monta el guard con el permiso en caché denegado
    G-->>O: Comprobando tu acceso
    G->>Q: refetch de session sin cancelar una lectura en curso
    Q->>API: GET /me
    alt sesión revocada o vencida
        API-->>Q: 401 unauthenticated
        Q->>H: session pasa a null
        H->>Q: queryClient.clear()
        H->>R: navigate a /login con next y reason session_expired, replace
        R-->>O: Ingresar con el aviso Tu sesión se cerró
    else 200 con settings.manage
        API-->>Q: SessionInfo con el permiso
        G-->>O: la pantalla de la ruta
    else 200 sin settings.manage
        API-->>Q: SessionInfo sin el permiso
        G-->>O: No tenés acceso a esta sección
    else red o 5xx después de los reintentos de la query
        API-->>Q: error
        G-->>O: No pudimos comprobar tu acceso, con Reintentar y Volver al inicio
    end
```

---

## 15. Componentes

Presentación (sin red, todo por props) en `src/components/`; contenedores (páginas y secciones
que usan hooks) en cada feature. Los componentes de `components/ui/` son los de shadcn tal como los
genera su CLI (se ajustan solo tokens y variantes).

### 15.1 Presentación compartida

```ts
// src/components/PageHeader.tsx
export interface PageHeaderProps {
  title: string;                 // <h1 tabIndex={-1}> que recibe el foco al navegar
  description?: string;
  back?: { to: string; label: string };   // "← Ajustes"
  actions?: React.ReactNode;     // p. ej. botón "Invitar"
}

// src/components/PasswordInput.tsx — controlado por el formulario (ref reenviada)
export interface PasswordInputProps
  extends Omit<React.ComponentProps<'input'>, 'type'> {
  autoComplete: 'current-password' | 'new-password';
  // Estado interno: visible/oculta. Botón "Mostrar"/"Ocultar" con aria-pressed y aria-controls.
}

// src/components/SubmitButton.tsx
export interface SubmitButtonProps {
  pending: boolean;              // deshabilita y muestra pendingLabel + spinner (aria-hidden)
  children: React.ReactNode;     // "Crear cuenta"
  pendingLabel: string;          // "Creando cuenta…"
  variant?: 'default' | 'destructive';
}

// src/components/FormAlert.tsx — role="alert" si variant = error; si no, role="status"; sin role con announce = false (P-F20)
export interface FormAlertProps {
  variant: 'error' | 'warning' | 'info' | 'success';
  title: string;
  description?: string;
  requestId?: string | null;     // "Código: …" para soporte
  action?: { label: string; onClick: () => void };
  secondaryAction?: { label: string; onClick: () => void };
  announce?: boolean;            // por defecto true; false = sin role: dentro de un LiveRegion o como contenedor que tiene uno (aviso W) (INV-F19, P-F20)
}

// src/components/LiveRegion.tsx — INV-F19 (enmienda de F4, P-F20)
// <div role="status" aria-atomic="true"> que se monta con su contenedor y no se desmonta mientras
// el contenedor vive: lo que cambia es children. Vacía no se ve ni ocupa lugar. Nunca contiene
// otro role="status" ni role="alert".
export interface LiveRegionProps {
  children?: React.ReactNode;    // null / undefined / false = región vacía
  className?: string;            // posición en el layout; el estilo del mensaje va en el hijo
}

// src/components/ErrorState.tsx — error de carga de una sección o pantalla
export interface ErrorStateProps {
  message: { title: string; description?: string; retryable: boolean; requestId?: string }; // un UserMessage de messageForError, por estructura: components/ no importa api/ (§9.1; P-F20)
  onRetry?: () => void;
  retrying?: boolean;
}

// src/components/EmptyState.tsx
export interface EmptyStateProps {
  title: string;
  description?: string;
  action?: { label: string; to: string } | { label: string; onClick: () => void };
}

// src/components/ForbiddenState.tsx — sin props: texto fijo + "Volver al inicio"

// src/components/ConfirmDialog.tsx — AlertDialog de shadcn; controlado desde afuera
export interface ConfirmDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;   // al cerrar, Radix devuelve el foco al disparador
  title: string;
  description: string;
  confirmLabel: string;
  pendingLabel: string;
  cancelLabel?: string;                    // por defecto "Cancelar"; "Quedarme" en el aviso de salida de S-11 (P-F21)
  destructive?: boolean;
  pending: boolean;                        // deshabilita confirmar y cancelar
  onConfirm: () => void;
}

// src/components/LockedNotice.tsx (S-02)
export interface LockedNoticeProps {
  title: string;                 // login_locked de messageForError(error, 'login'), §12.2 (P-F17)
  description: string;           // con hora y minutos, o sin hora si no llegó Retry-After
  onResetPassword: () => void;
  onRetry: () => void;
}

// src/components/EmailVerificationBanner.tsx (C-01) — un solo LiveRegion para el resultado (INV-F19, P-F20)
/** Estado del reenvío; lo comparten C-01 y el aviso W. 'unknown': 202 sin poder releer /me (DD-F31);
 *  'already_verified' no llega: el aviso se desmonta. */
export type EmailVerificationNoticeStatus = 'idle' | 'pending' | 'sent' | 'unknown' | 'error';
export interface EmailVerificationBannerProps {
  email: string;
  resendStatus: EmailVerificationNoticeStatus;
  errorMessage?: { title: string; description?: string };  // messageForError(error, 'resendVerification') tal cual, sin desarmar; se muestra con resendStatus = 'error', título y descripción juntos (DD-F29, P-F20)
  onResend: () => void;
  onDismiss: () => void;          // el contenedor marca crm.verifyBanner.dismissed (useVerifyBannerDismissed, §15.4)
}

// src/components/VerifyToInviteNotice.tsx (aviso W: S-07, S-09, S-10; revisión 4, BR-F14, P-F8)
// FormAlert variant="warning" announce={false} con título, descripción, la acción de reenviar y un
// LiveRegion para el resultado (INV-F19, P-F20). Los controles deshabilitados de BR-F14 lo
// referencian con aria-describedby={id}.
export interface VerifyToInviteNoticeProps {
  id: string;                    // destino de aria-describedby de "+ Invitar" e "Invitá a tu equipo"
  email: string;                 // session.user.email
  resendStatus: EmailVerificationNoticeStatus;  // de EmailVerificationBanner.tsx (DD-F31)
  errorMessage?: { title: string; description?: string; retryable: boolean };  // messageForError(error, 'resendVerification') tal cual; "Reintentar" solo si retryable (P-F20)
  onResend: () => void;          // también el "Reintentar" de red, 503 o 500
}

// src/components/OfflineBanner.tsx (C-02) — sin props; usa useOnlineStatus()

// src/components/AppBrand.tsx — logo o iniciales + nombre
export interface AppBrandProps {
  name: string;
  logoSrc: string | null;        // null → iniciales; si no, logoUrl(tenant)
}
```

### 15.2 Presentación por feature

```ts
// src/features/users/components/UserListItem.tsx
export interface UserListItemProps {
  user: User;
  isCurrentUser: boolean;                        // agrega "(vos)"
  actions: UserActionAvailability[];             // de availableUserActions
  timeZone: string;                              // session.tenant.timezone, para la fecha de vencimiento
  pendingAction: UserAction | null;
  onAction: (action: UserAction) => void;
}

// src/features/users/components/UserStatusBadge.tsx
export interface UserStatusBadgeProps {
  status: UserStatus;                            // texto siempre visible, no solo color
  invitationExpiresAt: string | null;            // ISO-8601; pasada → "La invitación venció el …" (DD-25)
  timeZone: string;
  now?: Date;                                    // inyectable para tests
}

// src/features/users/rules.ts — funciones puras (BR-F01..03)
export type UserAction = 'makeAdmin' | 'makeOperator' | 'deactivate' | 'reactivate' | 'resendInvitation';
export interface UserActionAvailability {
  action: UserAction;
  enabled: boolean;
  disabledReason?: 'last_admin' | 'email_not_verified';   // revisión 4: BR-F14 (resendInvitation; reactivate si name = null)
  requiresConfirmation: boolean;
  selfWarning?: 'lose_settings_access' | 'end_own_session';
}
export function countActiveAdmins(users: User[]): number;
export function availableUserActions(
  user: User,
  ctx: { currentUserId: string; activeAdminCount: number; actorEmailVerified: boolean }, // revisión 4
): UserActionAvailability[];

// src/features/auth/components/IndustryTemplatePicker.tsx
export interface IndustryTemplatePickerProps {
  templates: IndustryTemplate[] | undefined;
  status: 'pending' | 'error' | 'success';
  onRetry: () => void;
  value: string | undefined;
  onChange: (code: string) => void;
  error?: string;                                // texto del error de campo
  name: string;                                  // "industry_template_code"
}

// src/features/auth/components/CurrencyPicker.tsx
export interface CurrencyPickerProps {
  value: Currency;
  onChange: (value: Currency) => void;
  error?: string;
  name: string;                                  // "base_currency"
}

// src/features/tenant/components/LogoUploader.tsx
export interface LogoUploaderProps {
  companyName: string;
  logoSrc: string | null;                        // logoUrl(tenant); null si has_logo = false
  pending: 'processing' | 'upload' | 'remove' | null; // "Preparando la imagen…" / "Subiendo logo…" / "Quitando logo…"
  error: UserMessage | null;                     // del cliente (logoRejectMessage, §13.11.1) o del servidor (messageForError(error, 'logo') o fieldErrorMessage('file', …), §12.2–12.3), como objeto: título y, si los hay, descripción, requestId y retryable. features/ puede importar api/ (§9.1) (P-F21)
  onSelectFile: (file: File) => void;            // el contenedor prepara (prepareLogo) y sube
  onRemove: () => void;                          // el contenedor pide confirmación
  onRetry?: () => void;                          // "Reintentar" solo si error.retryable y está definido: repite la última subida o baja (P-F21)
}
```

### 15.3 Contenedores y shell

| Componente | Responsabilidad | Hooks que usa |
|---|---|---|
| `RootLayout` | `<Outlet/>`, `<Toaster/>`, `<OfflineBanner/>`, `<ScrollRestoration/>`, foco al `<h1>` al cambiar de ruta (o al destino declarado con `useInitialFocus`, 003/DD-F21) | `useLocation` |
| `RequireSession`, `PublicOnly`, `RequirePermission` | Guards (§6.4). `RequirePermission` además relee `/me` cuando se entra con el permiso en caché denegado (§6.4.1, DD-F34). `RequireSession` sigue la salida de sesión (§6.4.2, DD-F35) | `useSession`, `useCan`, `usePermissionCheck`, `useSessionLifecycle` |
| `AppShell` | Encabezado, avisos, navegación inferior/lateral, `<main id="main">`, "Cerrar sesión" del menú con su aviso (§13.8) | `useSession`, `useTenant`, `useCan`, `useResendEmailVerification`, `useLogoutRequest` |
| `SignupPage`, `LoginPage`, `ForgotPasswordPage`, `ResetPasswordPage`, `VerifyEmailPage`, `AcceptInvitationPage` | Pantallas S-01..S-06 | los de §15.4 |
| `DashboardPage`, `SettingsPage`, `UsersPage`, `InviteUserPage`, `CompanyPage`, `NotFoundPage` | Pantallas S-07..S-12 | los de §15.4; `CompanyPage` además `prepareLogo` |

### 15.4 Hooks y funciones (firmas)

```ts
// features/auth/session.ts
export function useSession(): UseQueryResult<SessionInfo | null, ApiError>;  // 401 → null
export function useCurrentSession(): SessionInfo;   // solo dentro de RequireSession; lanza si no hay
export function useCan(permission: Permission): boolean;
/** Enmienda de F7, DD-F34 (§6.4.1, INV-F21): estado de acceso de una entrada a una ruta con permiso.
 *  entryKey = location.pathname; un entryKey nuevo (o el montaje) es una entrada nueva.
 *  - 'granted' siempre que el permiso en caché esté concedido.
 *  - Si al entrar está denegado, relee /me una vez: refetch de ['session'] con cancelRefetch: false,
 *    que se une a una lectura en curso. Hasta que termina: 'checking' (también con la query en pausa
 *    sin conexión). Un re-render no relee.
 *  - Si al entrar estaba concedido, esa entrada no relee nunca: si el permiso se pierde, pasa directo
 *    a 'denied'.
 *  - Sin sesión en caché (null, o la caché recién vaciada): 'checking'. Decide RequireSession; el 401
 *    lo maneja la transición a null (§6.4).
 *  - retry: vuelve a 'checking' y relee con las mismas reglas.
 *  Guarda solo la entrada comprobada y el error de su relectura, nunca la sesión (INV-F01). */
export type PermissionCheck =
  | { status: 'granted' }
  | { status: 'checking' }
  | { status: 'denied' }
  | { status: 'failed'; error: ApiError; retry: () => void };
export function usePermissionCheck(permission: Permission, entryKey: string): PermissionCheck;
/** Revisión 4 (BR-F14, DD-46): 'email_not_verified' si session.user.email_verified = false; null si no.
 *  Es UX: el servidor decide (403 email_not_verified). */
export function useInviteBlockedReason(): 'email_not_verified' | null;
/** Revisión 4: se mueve acá desde features/auth/api.ts porque lo usan el shell (C-01), S-05, S-07,
 *  S-09 y S-10, y features/X solo puede importar features/auth/session (§9.1). */
/** DD-F31: tras el 202 vuelve a pedir /me (ignora staleTime) y resuelve con esa lectura: 'sent' si
 *  email_verified sigue en false; 'already_verified' si es true (el servidor no envió nada; el toast
 *  lo muestra el onSuccess del hook y no el de mutate, porque el aviso que lo pidió puede haberse
 *  desmontado); 'unknown' si /me falló. */
export type ResendVerificationOutcome = 'sent' | 'already_verified' | 'unknown';
export function useResendEmailVerification(): UseMutationResult<ResendVerificationOutcome, ApiError, void>;

// features/auth/api.ts (mutaciones y queries de auth)
// useIndustryTemplates: vive en api/industryTemplates.ts y este módulo la reexporta (enmienda de F3, P-F19)
export function useSignup(): UseMutationResult<SessionInfo, ApiError, SignupRequest>;
export function useLogin(): UseMutationResult<SessionInfo, ApiError, LoginRequest>;
export function useLogout(): UseMutationResult<void, ApiError, void>;   // 204 → exitSession(client, 'logged_out') (DD-F35)
/** "Cerrar sesión" del menú del shell y de S-08 (§13.8; revisión del PR #45). request(): con hasUnsavedChanges()
 *  abre el aviso (confirming = true) sin mandar nada; si no, manda el POST. confirm() manda el POST desde el aviso;
 *  cancel() lo cierra sin mandar nada. */
export function useLogoutRequest(): {
  logout: UseMutationResult<void, ApiError, void>;
  confirming: boolean;
  request: () => void;
  confirm: () => void;
  cancel: () => void;
};
export function useRequestPasswordReset(): UseMutationResult<void, ApiError, PasswordResetRequest>;
export function useConfirmPasswordReset(): UseMutationResult<void, ApiError, PasswordResetConfirmRequest>; // 204 → exitSession(client, 'password_changed')
export function useConfirmEmailVerification(): UseMutationResult<void, ApiError, TokenRequest>;
// useResendEmailVerification: en features/auth/session.ts desde la revisión 4
export function useInvitationPreview(token: string | null): UseQueryResult<InvitationPreview, ApiError>; // deshabilitada si token = null
export function useAcceptInvitation(): UseMutationResult<SessionInfo, ApiError, InvitationAcceptRequest>;

// features/tenant/api.ts
// useTenant y logoUrl: viven en api/tenant.ts y este módulo los reexporta (enmienda de F3, P-F19)
// Privada del módulo: TENANT_CHANGES_SCOPE = { id: 'tenant' }, la cola de los cambios de la empresa (DD-F33, INV-F20; P-F22).
// Las tres mutaciones de abajo la llevan como `scope`: cada una sale cuando terminó la anterior.
export function useUpdateTenant(): UseMutationResult<Tenant, ApiError, TenantUpdate>;   // scope: TENANT_CHANGES_SCOPE; en onSuccess, cancelQueries(tenant) y después setQueryData con la respuesta (P-F22)
export function useUploadLogo(): UseMutationResult<Tenant, ApiError, File>;   // recibe el File ya preparado. Ante 5xx o red relee la empresa y, si has_logo y updated_at cambiaron, compara los bytes del logo vigente con el File (DD-F26, P-F21). scope: TENANT_CHANGES_SCOPE; en onSuccess, cancelQueries(tenant) y después setQueryData (P-F22)
export function useDeleteLogo(): UseMutationResult<void, ApiError, void>;   // scope: TENANT_CHANGES_SCOPE; en onSuccess, await invalidateQueries(tenant) (P-F22)

// features/tenant/logo/sniff.ts — puras
export type SniffedImageType = 'png' | 'jpeg' | 'gif' | 'webp' | 'heic' | 'svg' | 'unknown';
export function sniffImageType(bytes: Uint8Array, declaredType?: string): SniffedImageType;
export function readImageSize(bytes: Uint8Array, type: 'png' | 'jpeg'): { width: number; height: number } | null;

// features/tenant/logo/plan.ts — puras
export type LogoRejectReason = 'svg' | 'unsupported_format' | 'unreadable' | 'too_large_to_process' | 'cannot_shrink';
export interface EncodeAttempt { maxSide: number; quality?: number }       // quality solo para JPEG
export type LogoPlan =
  | { action: 'upload_original' }
  | { action: 'reencode'; format: 'image/png' | 'image/jpeg'; attempts: EncodeAttempt[] }
  | { action: 'reject'; reason: LogoRejectReason };
export function planLogoProcessing(input: {
  type: SniffedImageType; byteSize: number; width: number | null; height: number | null;
}): LogoPlan;
export function fitWithin(width: number, height: number, maxSide: number): { width: number; height: number };

// features/tenant/logo/canvas.ts — adaptador del navegador (se sustituye en jsdom)
export function decodeImage(file: Blob): Promise<ImageBitmap>;             // imageOrientation: 'from-image'
export function encodeBitmap(
  bitmap: ImageBitmap,
  options: { maxSide: number; format: 'image/png' | 'image/jpeg'; quality?: number },
): Promise<Blob>;   // con 'image/jpeg', el Blob de toBlob pasado por withoutJpegMetadata (el mismo Blob si no había nada que quitar); rechaza si toBlob da null o lanza, o si el JPEG no se puede recorrer (DD-F36, P-F25)

// features/tenant/logo/jpegMetadata.ts — pura; no usa Blob ni nada del navegador (DD-F36, INV-F13; revisión del PR #45, P-F25)
/** Quita los segmentos de metadatos antes del primer SOS. Deja solo APP0 que empieza con 'JFIF\0', APP2 con
 *  'ICC_PROFILE\0' y APP14 con 'Adobe'; quita todo otro APPn y todo COM, y descarta los bytes de relleno (FF FF).
 *  Desde el primer SOS copia sin mirar. Si no quita nada, devuelve la misma instancia.
 *  Lanza si no empieza con SOI, si un largo es < 2 o pasa el final, si llega a EOI o al final sin SOS, o si
 *  donde va un marcador no hay FF. */
export function withoutJpegMetadata(bytes: Uint8Array): Uint8Array;

// features/tenant/logo/prepareLogo.ts — orquesta: tamaño → leer el archivo entero → firma → plan → decodificar una vez → escalera
// Un archivo de más de LOGO_INPUT_MAX_BYTES se rechaza sin leerlo; el resto se lee entero, como image.DecodeConfig del servidor (P-F21)
export type PrepareLogoResult =
  | { ok: true; file: File; resized: boolean; reencoded: boolean }   // reencoded: no es el original. resized: hubo que achicar (el original superaba los límites o el primer paso de la escalera no entró); decide el texto de BR-F13 (P-F21)
  | { ok: false; reason: LogoRejectReason };
export function prepareLogo(
  file: File,
  deps?: { decodeImage: typeof decodeImage; encodeBitmap: typeof encodeBitmap },  // inyectables para tests
): Promise<PrepareLogoResult>;

// features/tenant/timezones.ts — DD-F27 (revisada en la enmienda de F6, P-F21 y P-F22)
/** Los siete enlaces argentinos del archivo backward de IANA: nombre anterior → zona actual.
 *  America/Buenos_Aires → America/Argentina/Buenos_Aires; America/Catamarca y America/Argentina/ComodRivadavia → America/Argentina/Catamarca;
 *  America/Cordoba y America/Rosario → America/Argentina/Cordoba; America/Jujuy → America/Argentina/Jujuy;
 *  America/Mendoza → America/Argentina/Mendoza (P-F22). */
export const ARGENTINA_LEGACY_ZONES: ReadonlyMap<string, string>;
export interface TimeZoneGroups { argentina: string[]; others: string[] }
/** "Argentina" = America/Argentina/* + las claves de ARGENTINA_LEGACY_ZONES; el resto en "Otras zonas"; cada grupo en el orden de Intl.
 *  La zona guardada que Intl no lista va primera en su grupo, y la opción de Intl que es la misma zona con otro nombre
 *  (las dos llevan a la misma zona actual por ARGENTINA_LEGACY_ZONES) no se incluye (P-F22). */
export function timeZoneGroups(saved: string, supported?: readonly string[]): TimeZoneGroups; // supported: Intl.supportedValuesOf('timeZone') por defecto

// features/users/api.ts
export function useUsers(): UseQueryResult<User[], ApiError>;
export function useInviteUser(): UseMutationResult<{ user: User; reissued: boolean }, ApiError, InvitationRequest>; // reissued = status 200
export function useChangeUserRole(): UseMutationResult<User, ApiError, { userId: string; role: Role }>;
export function useDeactivateUser(): UseMutationResult<User, ApiError, { userId: string }>;
export function useReactivateUser(): UseMutationResult<User, ApiError, { userId: string }>;

// app/queryClient.ts
export interface AppQueryClientOptions {
  onUnauthenticated: () => void;   // limpia y navega (§12.4)
  onForbidden: () => void;         // invalida la sesión
}
export function createAppQueryClient(options: AppQueryClientOptions): QueryClient;

// api/tenant.ts — query compartida (enmienda de F3, P-F19): la usan el shell, S-07 y S-11 (§9.1)
/** Opciones de useTenant (clave, queryFn y staleTime de 300 s). Las mutaciones del logo releen la empresa
 *  con fetchQuery({ ...tenantQuery, staleTime: 0 }) (DD-F26; P-F21). */
export const tenantQuery: ReturnType<typeof queryOptions<Tenant>>;
/** enabled, true por defecto, va tal cual a la query. Solo lo usa el shell (AppShell): lo apaga desde que se toca
 *  "Cerrar sesión" hasta desmontarse, con logout.isPending o un estado local que se prende en el toque y se apaga
 *  solo si el logout falla. Tras el 204, useLogout vacía la caché (clear) y navega a /login, que carga con lazy:
 *  mientras tanto el shell sigue montado y, sin enabled, su useTenant volvería a pedir /tenant; el 401 de esa
 *  lectura dispararía el manejador global (§12.4) y podría pisar reason=logged_out con session_expired.
 *  isPending solo no alcanza: vuelve a false cuando termina la mutación, antes de que se complete la navegación.
 *  El panel (S-07) y S-11 lo llaman sin argumentos. Lo fijan logout.test.tsx y logoutMenuRace.test.tsx. */
export function useTenant(options?: { enabled?: boolean }): UseQueryResult<Tenant, ApiError>;
/** La v de la URL del logo (id-updated_at). La usan logoUrl y la comprobación de bytes de useUploadLogo, así
 *  la comprobación pide el mismo logo que muestra la pantalla (DD-F26, P-F21). */
export function logoVersion(tenant: Pick<Tenant, 'id' | 'updated_at'>): string;
/** `/api/v1/tenant/logo?v=<encodeURIComponent(id-updated_at)>` o null si no hay logo (INV-F14). */
export function logoUrl(tenant: Pick<Tenant, 'id' | 'updated_at' | 'has_logo'>): string | null;

// api/industryTemplates.ts — query compartida (enmienda de F3, P-F19): la usan S-01 y S-07 (§9.1)
export function useIndustryTemplates(): UseQueryResult<{ items: IndustryTemplate[] }, ApiError>; // la forma del contrato (§11.1), sin transformar

// api/errorMessages.ts
export interface UserMessage {
  title: string;
  description?: string;
  retryable: boolean;
  requestId?: string;
}
export type ErrorContext =
  | 'signup' | 'login' | 'passwordReset' | 'resetConfirm' | 'verifyEmail'
  | 'invitationPreview' | 'invitationAccept' | 'users' | 'userAction' | 'invite'
  | 'tenant' | 'logo' | 'resendVerification' | 'generic';   // resendVerification: revisión 4 (C-01, S-05, aviso W)
export function messageForError(error: unknown, context: ErrorContext): UserMessage;
export function fieldErrorMessage(field: string, code: FieldErrorCode): string;
export function logoRejectMessage(reason: LogoRejectReason): string;      // textos de §13.11.1
/** Pasa los FieldError del servidor a React Hook Form; devuelve los que no corresponden a ningún campo. */
export function applyServerFieldErrors<T extends FieldValues>(
  setError: UseFormSetError<T>, fieldErrors: FieldError[], knownFields: ReadonlyArray<Path<T>>,
): FieldError[];

// lib/sessionExpiredRedirect.ts — DD-F32, DD-F35: única fuente de las URL de salida de sesión
/** '/login?next=<pathname+search codificado>&reason=session_expired' (sin fragmento, §12.4). */
export function sessionExpiredLoginPath(from: Pick<Location, 'pathname' | 'search'>): string;
export function isSessionExpiredRedirect(to: Pick<Location, 'pathname' | 'search'>): boolean;
export type SessionExitReason = 'session_expired' | 'logged_out' | 'password_changed';
/** session_expired → sessionExpiredLoginPath(from); logged_out y password_changed → '/login?reason=<reason>', sin next. */
export function sessionExitPath(reason: SessionExitReason, from: Pick<Location, 'pathname' | 'search'>): string;
/** true si `to` es /login con una de las tres reason de salida (la usa useUnsavedChangesGuard, INV-F18). */
export function isSessionExitRedirect(to: Pick<Location, 'pathname' | 'search'>): boolean;
export interface SessionExpiredLoginState { unsavedChangesLost?: true }   // location.state de /login

// lib/sessionExit.ts — DD-F35, INV-F22 (revisión del PR #45): la única salida de sesión; un registro por QueryClient (§6.4.2)
export interface SessionExit {
  to: string;                          // sessionExitPath(reason, router.state.location al empezar)
  state?: SessionExpiredLoginState;    // { unsavedChangesLost: true } solo con session_expired y hasUnsavedChanges()
  status: 'navigating' | 'stalled';    // stalled: su navegación terminó fuera de /login
}
export interface SessionLifecycle {
  presented: boolean;                  // ['session'] tuvo un usuario desde la carga o desde la última llegada a /login
  exit: SessionExit | null;
}
/** Lo que la salida necesita del router: el de createBrowserRouter/createMemoryRouter o el doble de sessionErrors.test.ts. */
export interface SessionExitRouter {
  state: {
    location: Pick<Location, 'pathname' | 'search'>;
    navigation?: { state?: string };   // el router real lo tiene (createSessionErrorHandlers también lee navigation.location)
  };
  navigate: (to: string, options: NavigateOptions) => Promise<void>;
  /** El router real lo tiene; el doble de sessionErrors.test.ts, no (S-F16, ajuste de la implementación). */
  subscribe?: (
    listener: (state: { location: Pick<Location, 'pathname' | 'search'>; navigation: { state?: string } }) => void,
  ) => () => void;
}
/** La llama createSessionErrorHandlers. Sin router registrado, exitSession lanza (error de programación). */
export function attachSessionExitRouter(client: QueryClient, router: SessionExitRouter): void;
/** Si ya hay una salida, no hace nada. Si no: lee hasUnsavedChanges(), registra la salida, clear() (que cancela
 *  en silencio las lecturas en vuelo), clearVerifyBannerDismissed() y router.navigate(to, { replace: true, state }).
 *  Termina con el router en idle (subscribe; la promesa de navigate, de respaldo: S-F16). Si router.state.location
 *  es /login, exit = null y presented = false: enseguida o, con un useSessionLifecycle montado, cuando se desmonta
 *  el último. Si no, status = 'stalled'. */
export function exitSession(client: QueryClient, reason: SessionExitReason): void;
/** Con una salida stalled, vuelve a navegar a su `to` con su `state` (status = 'navigating'). Si no, nada. */
export function resumeSessionExit(client: QueryClient): void;
/** La llama la suscripción de createAppQueryClient cuando ['session'] recibe un usuario. */
export function markSessionPresented(client: QueryClient): void;
export function sessionLifecycleOf(client: QueryClient): SessionLifecycle;   // fuera de React: QueryCache y manejador
export function useSessionLifecycle(): SessionLifecycle;                     // useSyncExternalStore sobre el cliente de useQueryClient(), con un subscribe estable; solo dentro de RequireSession (INV-F22)

// lib/unsavedChanges.ts — DD-F32, INV-F18: único archivo que importa useBlocker
/** Bloquea la salida si `when` es true y el destino no es una salida de sesión (isSessionExitRedirect, DD-F35).
 *  Mientras está montado con `when` = true, hasUnsavedChanges() devuelve true. */
export function useUnsavedChangesGuard(when: boolean): Blocker;
export function hasUnsavedChanges(): boolean;   // lo leen exitSession antes de navegar y "Cerrar sesión" antes del POST (§13.8)

// lib/verifyBannerDismissal.ts — enmienda de F4, P-F20: marca del aviso C-01 (§10.1)
/** sessionStorage['crm.verifyBanner.dismissed'] = 'true'. Clave fija, sin email ni otro dato de la sesión (NFR-F09). */
export function useVerifyBannerDismissed(): [dismissed: boolean, dismiss: () => void];
/** La llaman los mismos puntos que ejecutan queryClient.clear() por cambio de sesión (INV-F03). */
export function clearVerifyBannerDismissed(): void;

// lib/*
export function safeNextPath(raw: string | null): string;                 // '/' si no es interna
export function useLinkToken(): string | null;                            // §6.2
export function useOnlineStatus(): boolean;
export function useDocumentTitle(title: string): void;
export function isValidCuit(raw: string): boolean;                        // 11 dígitos + módulo 11
export function companyInitials(name: string): string;                    // lib/companyInitials.ts: primera letra de las dos primeras palabras, en mayúsculas; logo ausente en AppBrand y LogoUploader (P-F21)
export function formatDateTime(iso: string, timeZone: string, now?: Date): string; // "6/10, 14:30" (año si difiere)
export function formatRetryAt(retryAfterSeconds: number, now: Date): { time: string; minutes: number }; // reglas de §13.2 (minutes: de reloj, mínimo 1; P-F17); T-F102 (F1, P-F16): lo usa messageForError (login_locked) con now = new Date(error.receivedAt), nunca new Date() (P-F18)
```

---

## 16. Formularios y validación

- **Principio**: la validación del cliente es UX inmediata; **la del servidor es la autoridad**.
  Toda regla replicada en el cliente sale del contrato (longitudes, formato, enum) o de un `DD`
  del plan (DD-6 contraseña, DD-11/DD-31 logo, DD-16 CUIT) y tiene su test; ninguna regla vive
  solo en el cliente.
- Esquemas Zod por formulario en la feature (`features/auth/schemas.ts`, etc.). Cada esquema se
  declara contra el tipo del contrato (`satisfies z.ZodType<SignupRequest>` o equivalente): si el
  contrato cambia un campo, **no compila**.
- Los nombres de los campos del formulario son las propiedades del contrato (`snake_case`), así
  los `FieldError.field` del `422` se aplican directo con `setError` (`applyServerFieldErrors`).
  El logo no es un campo de React Hook Form: su `422` (`field: file`) lo muestra el control del
  logo (§13.11).
- Normalización antes de enviar: `trim` en textos; email en minúsculas (el backend igual
  normaliza).
- Cuándo se valida: al enviar; tras el primer intento, al cambiar el campo (el error se va apenas
  se corrige). Nunca se valida en cada tecla antes del primer envío.
- Foco: tras un envío fallido, al primer campo con error (React Hook Form lo hace por defecto; se
  mantiene tras aplicar errores del servidor).

| Formulario | Reglas del cliente | Solo el servidor decide |
|---|---|---|
| Registro | Requeridos; email; contraseña 10–128 y ≠ email; longitudes | Email existente (`409`), rubro válido, zona horaria (con default) |
| Ingresar | Email con formato; contraseña 1–128 | Credenciales, bloqueo, desactivado |
| Olvidé mi contraseña | Email | Todo lo demás (respuesta neutra) |
| Restablecer | Contraseña 10–128 | Token; `same_as_email` (el cliente no conoce el email) |
| Aceptar invitación | Nombre 1–120; contraseña 10–128 y ≠ email de la vista previa | Token |
| Invitar | Email; rol | Email en uso (`409`); email del Administrador confirmado (`403 email_not_verified`, DD-46: la UI solo lo anticipa con BR-F14); cupo (`429`, DD-48) |
| Datos de la empresa | Nombre 1–120; longitudes; email de contacto; CUIT (formato: 11 dígitos o `NN-NNNNNNNN-N`, + dígito verificador); nunca `null` en nombre ni zona y nunca `base_currency` (INV-F15) | Zona horaria válida (tampoco vacía ni `Local`); todo lo anterior otra vez |
| Logo | Formato por firma, dimensiones y peso (§13.11.1), con los mismos límites exactos que el servidor (≤ 2000 px, ≤ 2 097 152 bytes) | Tipo real, peso, dimensiones y forma del multipart (DD-11, DD-31) |

---

## 17. Autenticación en el cliente

- **Dónde vive la sesión**: en la cookie `__Host-crm_session` (`HttpOnly`, siempre `Secure`,
  `SameSite=Lax`; INV-23 del plan), que el navegador envía sola a `/api/v1` porque la SPA es del
  mismo origen (ADR-006, ADR-019). **El cliente nunca lee, guarda ni envía un token de sesión.**
  No hay `Authorization` ni `localStorage`.
- **Qué sabe el cliente**: `SessionInfo` en la caché (`['session']`), para mostrar nombre, empresa
  y opciones. Es información de presentación, **no** una prueba de identidad.
- **Autorización**: la hace el servidor en cada request. Los permisos de `/me` solo ocultan
  opciones (ADR-013, INV-F06).
- **Vencimiento**: 24 h sin uso o 7 días (DD-10). El cliente no lleva un reloj propio: se entera
  por el `401` del siguiente request, por el refetch de `/me` al volver a la pestaña (§12.4) o por la
  relectura de `/me` al entrar a una ruta con el permiso en caché denegado (§6.4.1, DD-F34). No hay
  refresco silencioso: la política del backend no lo contempla (la sesión se extiende sola con el
  uso, hasta los 7 días).
- **CSRF**: lo resuelve el backend (`Sec-Fetch-Site`/`Origin`, `SameSite=Lax`, JSON obligatorio;
  un rechazo responde `403 problem+json forbidden`, DD-30). El cliente solo tiene que mandar
  `Content-Type: application/json` (openapi-fetch lo hace) y nunca llamar a la API desde otro
  origen.
- **Al salir**: `POST /auth/logout` → `queryClient.clear()` y borrar la marca del aviso C-01
  (`crm.verifyBanner.dismissed`, INV-F03; enmienda de F4, P-F20) → login. No hay nada más que
  limpiar: no se guardan datos en el navegador (NFR-F09), la API responde `no-store` y el service
  worker no la cachea.
- **Varias pestañas**: sin coordinación en el MVP; cada pestaña se entera en su próximo request o
  al recibir el foco.
- **Desarrollo local**: siempre sobre HTTPS con un certificado de `localhost` de una CA local de
  mkcert (§21.3, DD-24 del plan, H-10 resuelto). La cookie es la misma que en producción en
  Chrome, Firefox y Safari; no hay variante de desarrollo de la cookie ni forma de emitirla sin
  `Secure`.

---

## 18. Accesibilidad (WCAG 2.2 AA)

| Tema | Decisión | Criterio |
|---|---|---|
| Semántica | HTML nativo primero (`<form>`, `<fieldset>`, `<legend>`, `<button>`, `<ul>`, `<nav>`, `<main>`); Radix aporta los patrones ARIA de diálogos, menús y radios | 1.3.1, 4.1.2 |
| Teclado | Todo operable con teclado; orden de foco = orden visual; menús `⋮` con flechas, Esc y Enter; diálogos atrapan el foco y lo devuelven al cerrar (INV-F10) | 2.1.1, 2.4.3 |
| Foco visible | Anillo de foco de 2 px con el token `ring` (contraste ≥ 3:1), nunca `outline: none` sin reemplazo | 2.4.7, 2.4.11 |
| Foco no tapado | La barra inferior fija reserva su alto, y `scroll-padding-bottom` ese alto más 1 rem (WebKit acerca el cursor de un campo, no su caja: sin el margen, 12 px del campo quedaban bajo la barra); los toasts no tapan controles enfocados | 2.4.11 |
| Saltar navegación | "Saltar al contenido" al inicio | 2.4.1 |
| Cambio de ruta | Foco al `<h1>` (o al destino que declare la pantalla, 003/DD-F21) + `document.title` por pantalla | 2.4.2, 2.4.3 |
| Formularios | `<label>` visible en cada campo (nunca solo *placeholder*); ayuda persistente con `aria-describedby`; errores de campo junto al campo y enlazados; error general `role="alert"`; requeridos marcados | 1.3.1, 3.3.1, 3.3.2 |
| Autenticación accesible | Se permite pegar y usar gestores de contraseñas (`autocomplete` correcto); sin CAPTCHA ni pruebas cognitivas | 3.3.8 |
| Entrada redundante | El email escrito pasa a "Olvidé mi contraseña" (Ingresar y Registro) | 3.3.7 |
| Cambios dinámicos | Resultados en una `LiveRegion` (`role="status"`) montada y vacía antes del mensaje (INV-F19, P-F20); toasts en el contenedor de `sonner`, siempre montado; errores en `role="alert"`, que pueden montarse con su texto; *skeletons* con `aria-busy`; "Preparando la imagen…" anunciado | 4.1.3 |
| Contraste | Texto ≥ 4,5:1; bordes de campos e íconos con significado ≥ 3:1 (tokens §19) | 1.4.3, 1.4.11 |
| Color | Estados de usuario con texto; errores con ícono + texto | 1.4.1 |
| Tamaño de objetivos | ≥ 44×44 CSS px | 2.5.8 (supera) |
| Reflow y zoom | Sin scroll horizontal a 320 px; zoom del navegador permitido (sin `maximum-scale`) | 1.4.10, 1.4.4 |
| Movimiento | Animaciones cortas y funcionales; `prefers-reduced-motion` las desactiva | 2.3.3 (buena práctica) |
| Idioma | `<html lang="es-AR">` | 3.1.1 |
| Imágenes | Logo con `alt="Logo de {empresa}"`; íconos decorativos junto a texto con `aria-hidden` | 1.1.1 |
| Subida de archivo | El control "Cambiar logo" es un `<input type="file">` con etiqueta visible y ayuda de formatos; se opera con teclado | 1.3.1, 2.1.1 |

**Lo que no se garantiza automáticamente**: axe detecta una parte de los problemas; la
navegación con lector de pantalla (TalkBack/VoiceOver en el celular, NVDA en escritorio) se
verifica a mano en T-F705 con un checklist. Los anuncios de INV-F19 se verifican también con NVDA:
el fallo conocido de las regiones que nacen con texto se reportó en NVDA y JAWS, mientras VoiceOver
las anuncia igual, así que VoiceOver solo no lo detecta; los tests estructurales de INV-F19 son la
garantía si no hay NVDA (P-F20). Nada de 001 queda por debajo de AA a sabiendas.

---

## 19. Sistema visual

Estilo: plano y sobrio (catálogo `ui-ux-pro-max`: "CRM & Client Management" → *Flat Design +
Minimalism*, azul profesional). Tema **solo claro** en el MVP (DD-F13, confirmado P-F4): mejor
legibilidad al sol; las variables de shadcn dejan el tema oscuro para después sin tocar
componentes.

### 19.1 Tokens de color (variables CSS de shadcn)

Valores en hex para leerlos; el archivo de estilos puede expresarlos en OKLCH equivalentes.
Contrastes calculados contra el fondo indicado (a verificar con herramienta en T-F705).

| Token | Valor | Uso | Contraste |
|---|---|---|---|
| `--background` | `#F8FAFC` | Fondo de la app | — |
| `--foreground` | `#0F172A` | Texto principal | 17:1 sobre `background` |
| `--card` / `--popover` | `#FFFFFF` | Tarjetas, menús, diálogos | — |
| `--card-foreground` / `--popover-foreground` | `#0F172A` | Texto sobre tarjetas | 17,8:1 |
| `--primary` | `#2563EB` | Botón primario, enlaces, selección | 5,2:1 sobre blanco |
| `--primary-foreground` | `#FFFFFF` | Texto sobre `primary` | 5,2:1 |
| `--primary-hover` *(revisión del PR #45)* | `#1D4ED8` | Fondo del botón primario en `hover`, con texto `primary-foreground` | 6,7:1 con texto blanco |
| `--secondary` | `#F1F5F9` | Botones secundarios | — |
| `--secondary-foreground` | `#0F172A` | Texto sobre `secondary` | 16:1 |
| `--muted` | `#F1F5F9` | Fondos atenuados, *skeletons* | — |
| `--muted-foreground` | `#475569` | Texto secundario, ayudas | 7,2:1 sobre `background` |
| `--accent` | `#EFF6FF` | Hover/ítem activo de navegación | — |
| `--accent-foreground` | `#1E40AF` | Texto del ítem activo | 8,1:1 sobre `accent` |
| `--destructive` | `#DC2626` | Acciones destructivas, errores | 4,8:1 sobre blanco |
| `--destructive-hover` *(revisión del PR #45)* | `#B91C1C` | Fondo del botón destructivo en `hover`, con texto blanco | 6,5:1 con texto blanco |
| `--border` | `#E2E8F0` | Separadores decorativos | (decorativo) |
| `--input` | `#64748B` | Borde de campos | 4,8:1 sobre blanco (≥ 3:1, 1.4.11) |
| `--ring` | `#2563EB` | Anillo de foco | 5,2:1 |
| `--success` (propio) | `#047857` | Texto/íconos de éxito, estado "Activo" | 5,5:1 sobre blanco |
| `--success-muted` (propio) | `#ECFDF5` | Fondo de éxito | — |
| `--warning` (propio) | `#92400E` | Texto de avisos (C-01, "Invitado", invitación vencida) | 7:1 sobre `warning-muted` |
| `--warning-muted` (propio) | `#FFFBEB` | Fondo de avisos | — |

*(Revisión del PR #45, P-F24 (4); INV-F23)* Los componentes usan solo estos tokens, también en
`hover`, `focus` y `disabled`, y nunca un color de la paleta de Tailwind (`blue-700`). Un estado con
texto encima tiene su token opaco: `bg-primary/90` o `bg-destructive/90` sobre blanco bajan el
contraste del texto a ~4,3:1, menos que AA. Los dos tokens de `hover` se exponen como colores de
Tailwind (`bg-primary-hover`, `bg-destructive-hover`), como `--success`. `#1D4ED8` y `#B91C1C` son el
escalón siguiente del mismo azul y del mismo rojo (`--primary` es `#2563EB`; `--accent-foreground`,
`#1E40AF`).

### 19.2 Tipografía, espaciado y forma

| Token | Valor | Uso |
|---|---|---|
| `font.sans` | Fuente del sistema: `ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif` (DD-F14) | Todo (0 KB de descarga) |
| `text.sm` | 14 px / 20 px | Ayudas, metadatos |
| `text.base` | 16 px / 24 px | Cuerpo, inputs, botones |
| `text.lg` | 18 px / 28 px | Títulos de sección |
| `text.xl` | 20 px / 28 px | `<h1>` en celular |
| `text.2xl` | 24 px / 32 px | `<h1>` en escritorio |
| `font.weight` | 400 cuerpo, 500 etiquetas y botones, 600 títulos | |
| `numeric` | `tabular-nums` en cifras (fechas, y dinero en specs siguientes) | |
| `space` | Escala de 4 px de Tailwind; separación entre campos 16 px; entre secciones 24–32 px; márgenes laterales 16 px (celular), 24 px (≥ 768) | |
| `--radius` | 0,5 rem (8 px) | Botones, campos, tarjetas |
| `shadow` | Solo `shadow-sm` en tarjetas y `shadow-lg` en diálogos/menús | |
| `size.touch` | 44 px de alto mínimo en botones, campos e ítems de menú y navegación | NFR-F07 |
| `icon` | lucide-react (el set de shadcn), 20 px en navegación, 16 px junto a texto, trazo 2 | |
| `motion` | 150–200 ms, solo opacidad/transform; desactivado con `prefers-reduced-motion` | |
| `z` | contenido 0, barra inferior 40, avisos 50, menús/diálogos 100 (los de Radix), toasts 200 | |

### 19.3 Breakpoints y *responsive*

| Breakpoint (Tailwind) | Ancho | Cambio |
|---|---|---|
| base | < 640 px (diseño en 360; soporta 320) | Una columna; botón primario a lo ancho; barra inferior |
| `sm` | ≥ 640 px | Formularios públicos centrados, ancho máx. 28 rem (448 px) |
| `md` | ≥ 768 px | Márgenes de 24 px; lista de usuarios con más datos por fila |
| `lg` | ≥ 1024 px | Barra lateral (240 px) en lugar de la inferior; contenido máx. 48 rem (768 px) |

Metadatos del documento: `<meta name="viewport" content="width=device-width, initial-scale=1,
viewport-fit=cover">` (sin bloquear el zoom), `<meta name="theme-color" content="#2563EB">`,
`<html lang="es-AR">`, `<noscript>Para usar la app tenés que activar JavaScript.</noscript>`.

---

## 20. PWA

| Pieza | Decisión (ADR-020) |
|---|---|
| Manifest (`/manifest.webmanifest`) | `id: "/"`, `name: "CRM"` y `short_name: "CRM"` (provisorios, P-F1 resuelta), `lang: "es-AR"`, `start_url: "/"`, `scope: "/"`, `display: "standalone"`, `background_color: "#F8FAFC"`, `theme_color: "#2563EB"`, íconos genéricos provisorios 192 y 512 (`any`) + 512 `maskable`; `apple-touch-icon` 180 en `index.html` |
| Service worker (`/sw.js`) | Escrito a mano, ~30 líneas, sin librerías. **Solo** atiende navegaciones (`request.mode === 'navigate'`) fuera de `/api/`: va a la red y, si la red falla, responde `offline.html` desde su caché |
| Qué cachea | Únicamente `offline.html` (autocontenida: CSS inline, sin scripts, ícono SVG inline) en la caché `crm-offline-v1` |
| Qué **nunca** cachea | `/api/*` (ni siquiera la intercepta), `index.html`, `/assets/*` (los cachea el navegador por HTTP con `immutable`), el logo, el manifest, `sw.js` |
| Registro | En `main.tsx`, solo en producción, después de `load`: `navigator.serviceWorker.register('/sw.js', { scope: '/' })` |
| Actualización | `skipWaiting()` + `clients.claim()`: como el SW no sirve código de la app, activarlo enseguida no produce versiones mezcladas. Cambiar `offline.html` = subir el número de la caché y borrar las viejas en `activate` |
| Offline | **No hay** funcionamiento offline (constitución VII). Sin conexión: aviso C-02 en la app abierta; al navegar o abrir la app instalada, `offline.html` ("Sin conexión. Para usar la app necesitás internet." + enlace "Reintentar" a `/`) |
| Botón "Instalar" propio | No en el MVP: se instala desde el menú del navegador (Chrome) o "Agregar a inicio" (iOS). Tener un *fetch handler* real mantiene la elegibilidad para la sugerencia automática de Chrome |

---

## 21. Distribución y build (ADR-019; plan DD-22, DD-24, DD-29, §10.5.1, §10.7)

- `web/` contiene la SPA; `npm run build` genera `web/dist/`. El paquete Go `web` (en la raíz del
  repo, fuera de `internal/`, porque `go:embed` necesita que `dist` esté bajo el paquete) embebe
  `dist` con `//go:embed all:dist` y expone `web.DistFS() fs.FS` y `web.NewHandler(dist fs.FS)
  http.Handler`. `web/dist/` está en `.gitignore` salvo `web/dist/.gitkeep`, para que el backend
  compile sin haber compilado el frontend; sin `index.html`, el handler responde `503` "La
  interfaz no está compilada (correr `make web-build`)".
- **Montaje** (DD-22, INV-22): `internal/app` arma un `http.ServeMux` raíz: `/api/` → router chi
  (con su `NotFound`/`MethodNotAllowed` en problem+json y `Cache-Control: no-store`), `GET
  /healthz` y `GET /readyz` → ops, `/` → `RootDeps.SPA`. Hasta T-F008, `RootDeps.SPA` es un stub
  que responde `503` con el mismo texto (hoy `app.SPAUnavailableHandler()`, en `cmd/crm/serve.go`); T-F008 lo reemplaza por `web.NewHandler(web.DistFS())` dentro del mismo literal `RootDeps`, con el guard de `crm serve` de T-B801 en verde y el ajuste de `cmd/crm/main_test.go` (H-15).
  Los middlewares comunes (request id, recover, logging, cabeceras de seguridad y
  `CrossOriginProtection`) envuelven al mux raíz, así que aplican también a la SPA. `/api` sin barra
  lo redirige el `ServeMux` a `/api/`. `chi.Walk` ve solo la API.
- **Compresión** (DD-29, aprobada por el usuario): `github.com/klauspost/compress/gzhttp` envuelve
  **solo** el handler de la SPA (umbral por defecto de 1 KB); la API no se comprime.
- **Log del `503` sin compilar** *(enmienda de F0, H-17; decide el backend, P-F15)*: hoy sale como
  `ERROR`, porque `web` no puede llamar a `httpx.SetLogLevel` (`depguard`). La propuesta (plan DD-50,
  *Accepted*, P-F15; mecanismo elegido por el `backend-architect` el 2026-10-16) es `WARN` siempre, con una regla por estado de `httpx` que `internal/app` aplica solo a la SPA, sin cambiar `web` ni `depguard` (T-F011).
- **Vulnerabilidades de npm** *(enmienda de F0, ADR-027, aprobado por el usuario el 2026-10-16,
  P-F13)*: `make web-vuln` (fuera
  de `make web-check`) corre `npm audit` en dos pasadas. La de producción bloquea desde `low`; la del
  árbol completo bloquea solo `critical`. Corre en el job `make web-vuln` del workflow `vulncheck`.
  La pasada de producción depende de la clasificación de ADR-027 §2: el JavaScript que llega a
  `dist` va en `dependencies`; las herramientas y lo que solo aporta CSS, en `devDependencies`.

### 21.1 Reglas del handler de la SPA

| Request | Respuesta |
|---|---|
| Método distinto de `GET`/`HEAD` | `405` |
| Ruta bajo `/api/` | Nunca llega (la atiende la API, INV-22) |
| Archivo existente en `dist` (`/assets/…`, `/sw.js`, `/manifest.webmanifest`, `/icons/…`, `/offline.html`) | El archivo, con las cabeceras de §21.2 |
| Ruta con extensión de archivo que no existe (`/assets/viejo-abc123.js`) | `404` texto plano, `Cache-Control: no-store` (**nunca** `index.html`: evita servir HTML como JS y cachearlo) |
| Cualquier otra ruta (`/`, `/login`, `/settings/users`, `/reset-password`) | `index.html` con `200` |

### 21.2 Cabeceras

**Fuente única**: la tabla de `plan.md` §10.7 (la verifican los tests Go de T-B203 y T-F007). La
de abajo es la parte de la SPA, idéntica a §10.7 al 2026-09-29 (segunda tanda del plan incluida) y verificada de nuevo el 2026-10-12 (revisión 3: §10.7 solo sumó filas de la API, el `405` con `Allow` y el `503` del registro con `Retry-After: 2`);
si alguna vez difieren, **manda §10.7** (es lo que el servidor implementa y prueba) y este
documento se actualiza en el mismo cambio.

| Recurso | `Cache-Control` | Otras | gzip |
|---|---|---|---|
| Toda respuesta (heredadas del mux raíz) | — | `X-Request-Id`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Strict-Transport-Security` (**salvo en modo local**: host de `APP_BASE_URL` `localhost` o `127.0.0.1`, DD-24) | — |
| `index.html` (y el *fallback*) | `no-cache` | `Content-Security-Policy` (abajo) | Sí |
| `/assets/*` (nombre con hash) | `public, max-age=31536000, immutable` | | Sí (JS, CSS) |
| `/sw.js` | `no-cache` | `Content-Type: text/javascript` | Sí |
| `/manifest.webmanifest` | `no-cache` | `Content-Type: application/manifest+json` | Sí |
| `/offline.html` | `no-cache` | Misma CSP | Sí |
| `/icons/*`, `/favicon.*` | `public, max-age=86400` | | No |
| Archivo con extensión inexistente | `no-store` | `text/plain`, `404` | — |

**CSP** de los documentos HTML (igual a §10.7):

```text
default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data:;
font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; object-src 'none';
base-uri 'none'; form-action 'self'; frame-ancestors 'none'
```

- `script-src 'self'` sin `unsafe-inline`: el build de Vite no genera scripts inline; ningún
  script de terceros.
- `style-src 'unsafe-inline'`: algunas piezas de Radix (bloqueo de scroll de los diálogos) y de
  sonner insertan `<style>` en tiempo de ejecución.
- `img-src blob:` para una vista previa local de imágenes; `data:` para íconos embebidos en CSS. La
  preparación del logo usa `createImageBitmap` y `<canvas>` sobre el `Blob` del archivo: no carga
  nada por URL, así que no necesita nada más de la CSP.
- Sin `upgrade-insecure-requests`: no está en §10.7 y no hace falta (la SPA solo pide recursos de
  su mismo origen, que es HTTPS en todos los entornos donde hay un navegador).
- El servidor de desarrollo de Vite **no** aplica CSP (usa scripts inline para HMR): la CSP se
  prueba en E2E contra el binario (NFR-F10).
- Sin HSTS en modo local (DD-24): el navegador del desarrollador no registra HSTS para `localhost`
  y no fuerza HTTPS en otros proyectos locales (S-13 del plan). T-F007 prueba ambos modos.

### 21.3 Desarrollo local y E2E con HTTPS (plan DD-24, §10.5.1; H-10 resuelto)

La cookie de sesión es siempre `__Host-crm_session` con `Secure` (INV-23 del plan) y
`APP_BASE_URL` siempre es `https://`: no existe `COOKIE_SECURE` ni una variante de desarrollo de la
cookie. Por eso **el navegador trabaja siempre sobre HTTPS**, también en desarrollo y en E2E, con
un certificado de `localhost` emitido por una CA local de **mkcert**. Así la cookie es la misma
que en producción en Chrome, Firefox y Safari (supuesto S-12 del plan), y no hace falta elegir un
navegador para desarrollar.

**Una vez por equipo** (el README lo documenta, T-B014 y T-F009): instalar mkcert (en Linux,
también `certutil`), correr `mkcert -install` (crea la CA local y la agrega a los almacenes de
confianza del sistema y de los navegadores) y `make dev-certs` (genera `.certs/localhost.pem` y
`.certs/localhost-key.pem` en la raíz del repo, ignorados por git). En la shell donde se corre
Node: `export NODE_EXTRA_CA_CERTS="$(mkcert -CAROOT)/rootCA.pem"`. La clave de la CA
(`rootCA-key.pem`) **no se comparte ni se copia al repo** (R-14 del plan).

| Modo | `crm serve` | Frontend | El navegador abre | `APP_BASE_URL` | Para qué |
|---|---|---|---|---|---|
| **Vite + API** | `HTTP_ADDR=:8443`, `TLS_CERT_FILE=.certs/localhost.pem`, `TLS_KEY_FILE=.certs/localhost-key.pem` | `cd web && npm run dev` | `https://localhost:5173` | `https://localhost:5173` (los enlaces de email abren Vite) | Desarrollo con recarga en caliente |
| **Binario completo** (y E2E) | Igual que arriba | `make build` (SPA embebida) | `https://localhost:8443` | `https://localhost:8443` | Igual que producción: CSP, service worker, cabeceras (sin HSTS: modo local); lo usa el E2E |
| Solo backend | HTTP plano en `:8080`, sin `TLS_*` | — | — (`curl`) | `https://localhost:8080` | Del backend; un navegador no tendría sesión |

**Configuración de Vite** (`web/vite.config.ts`, T-F006):

| Opción | Valor | Por qué |
|---|---|---|
| `server.https` | `cert` y `key` leídos de `../.certs/localhost.pem` y `../.certs/localhost-key.pem` | El mismo certificado que usa `crm serve`; el navegador confía en él por `mkcert -install` |
| Certificados ausentes | `npm run dev` termina con "Faltan los certificados de desarrollo: corré `make dev-certs` (ver README)." | Error accionable en vez de un *stack trace* |
| `server.port` / `server.strictPort` | `5173` / `true` | `APP_BASE_URL` apunta a ese puerto: si Vite eligiera otro en silencio, los enlaces de email abrirían otra cosa |
| `server.proxy['/api']` | `target: 'https://localhost:8443'`, **sin** `changeOrigin`, con la verificación del certificado activada (sin `secure: false`) | Sin `changeOrigin`, el backend ve `Host: localhost:5173`, igual al `Origin` del navegador: `CrossOriginProtection` lo trata como mismo origen (T-B203). La verificación funciona porque Node confía en la CA por `NODE_EXTRA_CA_CERTS`; apagarla escondería una configuración rota (DD-F23) |
| `NODE_EXTRA_CA_CERTS` | Exportada en la shell antes de `npm run dev` y `npm run e2e` | Node no usa el almacén del sistema (lo documenta mkcert) y lee esa variable solo al arrancar el proceso: no se puede fijar desde `vite.config.ts` |

**E2E** (T-F701): Playwright contra el binario en `https://localhost:8443` (`use.baseURL`), sin
`ignoreHTTPSErrors`. En CI, el job sigue la receta de plan §10.5.1: mkcert de versión fijada con
checksum verificado, `certutil`, `mkcert -install`, `make dev-certs`, `crm serve` como en "Binario
completo" y `NODE_EXTRA_CA_CERTS` para el proceso de Playwright. La CA se crea en el runner y muere
con él. Que Chromium y WebKit de Playwright confíen en esa CA es el supuesto **S-12** del plan: se
valida en la primera corrida de T-F701. Respaldo: `ignoreHTTPSErrors` solo para el navegador que
falle y **solo si** T-F703 muestra que el service worker se registra igual; si no, se vuelve al
arquitecto.

**Diagnóstico rápido** (complementa la fila del runbook del plan, "el navegador no guarda la
sesión"):

| Síntoma | Causa probable | Qué hacer |
|---|---|---|
| El navegador muestra un aviso de certificado | Falta `mkcert -install`, o ese navegador no usa el almacén donde mkcert instaló la CA (mkcert documenta Firefox solo en macOS y Linux) | `mkcert -install` y reiniciar el navegador |
| `npm run dev` arranca, pero toda llamada a `/api` falla y la consola de Vite muestra un error de certificado | Falta `NODE_EXTRA_CA_CERTS` en la shell de `npm run dev` | Exportarla y reiniciar Vite |
| Se ingresa y enseguida todo da `401` | Se abrió un origen distinto del de `APP_BASE_URL`, o `crm serve` no está en HTTPS | Abrir exactamente `https://localhost:5173` (o `:8443` en modo binario); verificar el log `listen=https_local` |

**Celular**: `localhost` no es accesible desde el teléfono y el modo local de DD-24 no acepta la IP
de la red local, así que la prueba en un celular real (checkpoint F6, NFR-F11, NFR-F13, S-F8)
necesita otro origen HTTPS: hallazgo **H-12** (§27.2).

---

## 22. Estructura de carpetas

```text
.certs/                         # raíz del repo, ignorada por git: localhost.pem y localhost-key.pem (make dev-certs, T-B014)
web/                            # también es el paquete Go `web` (embed.go)
├── index.html                  # documento base (lang, viewport, manifest, theme-color, noscript)
├── package.json                # scripts: dev, gen:api, lint, typecheck, test, build, check, e2e
├── vite.config.ts              # server.https con ../.certs, strictPort, proxy /api → https://localhost:8443 (sin changeOrigin), build.target, alias @/
├── tsconfig*.json              # strict, noUncheckedIndexedAccess, alias @/*, target/lib ES2022 o posterior (React Router 8)
├── eslint.config.js            # typescript-eslint, react-hooks, jsx-a11y, no-restricted-imports (§9.1)
├── components.json             # configuración de shadcn (Radix, lucide, alias)
├── redocly.yaml                # una entrada por spec → src/api/generated/NNN.ts (§11.4)
├── playwright.config.ts        # baseURL https://localhost:8443; Chromium (cada PR) y WebKit
├── embed.go                    # package web: //go:embed all:dist, DistFS(), NewHandler() (ADR-019)
├── handler.go / *_test.go      # reglas §21.1–21.2 y sus tests (T-F007/T-F008, Go)
├── dist/                       # build (ignorado por git salvo .gitkeep)
├── public/
│   ├── manifest.webmanifest
│   ├── sw.js                   # service worker mínimo (ADR-020)
│   ├── offline.html
│   └── icons/                  # 180, 192, 512, 512-maskable, favicon (provisorios)
├── e2e/                        # Playwright: flujos críticos + axe + PWA + logo
│   └── fixtures/               # imágenes de prueba del logo (sin datos reales)
└── src/
    ├── main.tsx                # wiring: QueryClient + RouterProvider (de react-router/dom) + registro del SW
    ├── styles/globals.css      # Tailwind + tokens (§19)
    ├── app/                    # router.tsx (árbol §6.1), queryClient.ts, RootLayout, AppShell, guards/, ErrorBoundary
    ├── api/                    # client.ts, errors.ts, errorMessages.ts, queryKeys.ts, types.ts, schema.ts,
    │                           #   tenant.ts e industryTemplates.ts (queries compartidas, §9.1; P-F19)
    │   └── generated/          # 001.ts … (derivado, no se edita)
    ├── features/
    │   ├── auth/               # signup, login, logout, forgot/reset, verify, accept-invitation, session.ts, schemas.ts, api.ts
    │   ├── dashboard/          # DashboardPage
    │   ├── users/              # UsersPage, InviteUserPage, rules.ts, components/, api.ts
    │   └── tenant/             # CompanyPage (carga y error), CompanyEditor (formulario, TimeZoneSelect y guard de salida),
    │       │                   #   useLogoActions.ts (preparar, subir y quitar el logo), api.ts, schemas.ts (zod del
    │       │                   #   formulario y armado del PATCH, INV-F15), timezones.ts (DD-F27), components/LogoUploader
    │       └── logo/           # limits.ts, sniff.ts, plan.ts, canvas.ts (adaptador), prepareLogo.ts, jpegMetadata.ts (DD-F36)
    ├── components/             # presentación compartida (§15.1)
    │   └── ui/                 # generados por shadcn
    ├── lib/                    # utils (cn), format, cuit, safeNextPath, linkToken, onlineStatus, verifyBannerDismissal (P-F20), companyInitials (P-F21), sessionExit (DD-F35)
    └── test/                   # setup.ts, msw/ (server, handlers), fixtures.ts, renderApp.tsx, queryClient.ts (cliente
                                #   de test), unhandledRequests.ts, harness.test.tsx, importBoundaries.test.ts (reglas de
                                #   no-restricted-imports, §9.1, INV-F18); de S-11: company.ts (handlers y ayudas de la
                                #   pantalla), gate.ts (retiene una respuesta, DD-F33), imageBytes.ts (encabezados de
                                #   imagen hechos a mano), nodeFiles.ts (File y FormData de Node para el multipart)
```

Los tests viven junto al código que prueban (`LoginPage.test.tsx` junto a `LoginPage.tsx`,
`logo/plan.test.ts` junto a `logo/plan.ts`), y el árbol de `src/` no los lista: muestra el código de
cada carpeta. La excepción es `test/`, que se lista entero porque sus archivos son la infraestructura
de los tests. Las carpetas de
`features/` usan los nombres del glosario (`tenant`, `users`); `auth` agrupa sesión y credenciales.
La preparación de imágenes vive en `features/tenant/logo/` porque solo la usa el logo; si 004
(adjuntos) la necesita, se mueve a `lib/image/`. Las queries que usan el shell o más de una
feature viven en `api/` y la feature dueña las reexporta desde su `api.ts` (§9.1; enmienda de F3,
P-F19). S-11 reparte sus tests de pantalla por tema: `CompanyPage.test.tsx`, `CompanyLogo.test.tsx`,
`CompanyUnsavedChanges.test.tsx` y `CompanyChangeOrder.test.tsx` (la cola de DD-F33). Se nombran acá
porque, salvo el primero, no llevan el nombre de un archivo de código.

---

## 23. Performance

- **Code splitting por ruta** (`lazy` de React Router): (1) pantallas públicas; (2) shell +
  panel; (3) cada pantalla de Ajustes por separado. `AppShell` se carga con `lazy` (P-F18): Radix
  DropdownMenu entra con el shell (menú del usuario, §13.13) y Usuarios lo reusa (menú `⋮`); Radix
  Dialog y la preparación del logo solo entraban con Usuarios y Datos de la empresa. *(Revisión del
  PR #45, ajuste de la implementación de P-F24)* Desde el aviso de cerrar sesión con cambios sin
  guardar (`ConfirmDialog`, §13.8), Radix AlertDialog, y con él Dialog, del que depende, entra con el
  shell; la preparación del logo sigue fuera. Ninguno llega a las pantallas públicas. T-F704 mide si
  el chunk del shell sigue dentro de NFR-F05; si se pasa, volver al arquitecto (alternativa: cargar
  el aviso con `lazy` al abrirlo).
- **Sin fuentes web** (DD-F14) ni imágenes pesadas: el LCP de `/login` es texto.
- **Precarga**: al tocar un enlace de navegación, React Router descarga el chunk de la ruta
  mientras navega; no se precarga nada más.
- **Listas**: la de usuarios tiene decenas de filas (S-7 del plan): sin virtualización ni
  memoización especial.
- **Caché HTTP**: assets con hash `immutable` 1 año; `index.html` revalida siempre; gzip en la SPA.
- **Logo**: se decodifica una sola vez; los pasos de la escalera solo vuelven a dibujar y codificar
  (NFR-F13). El logo mostrado revalida con `304` (DD-23): pocos bytes por pantalla.
- Números de §8 (NFR-F03..F05, F13) son **objetivos**; se miden en T-F704/T-F706 y se reportan.

---

## 24. Decisiones locales (`DD-F`)

| ID | Decisión | Por qué | Trade-off |
|---|---|---|---|
| **DD-F1** | Rutas en inglés (`/login`, `/reset-password`, `/settings/users`). **Confirmada por el usuario (P-F3).** | Coherencia con endpoints e identificadores en inglés (constitución); sin tildes ni `ñ` en URLs | Las URLs de los emails no están en español |
| **DD-F2** | El token del enlace se mueve del fragmento a `history.state` al montar la pantalla | No queda visible en la barra ni en el historial; no se comparte por error; sobrevive a recargar la pestaña | Abrir el mismo enlace en otra pestaña funciona (vuelve a leer el fragmento); una pestaña "duplicada" puede no tenerlo |
| **DD-F3** | Confirmar email con botón, no automáticamente al abrir | Evita que el doble montaje de React en desarrollo o un escáner de enlaces consuma el token | Un toque más |
| **DD-F4** | `['session']` mapea `401` a `null` (anónimo) en vez de error | Las pantallas públicas preguntan "¿hay sesión?" sin disparar el manejador global | La transición usuario → `null` se detecta aparte (§6.4) |
| **DD-F5** | Un `401` al enviar un formulario pierde lo cargado en 001; `next` devuelve a la pantalla | Formularios de ≤ 7 campos | Las specs con formularios largos definen su borrador |
| **DD-F6** | Invitar es una página (`/settings/users/invite`), no un modal | Funciona con el botón atrás, se puede enlazar desde el panel, menos manejo de foco | Un cambio de pantalla |
| **DD-F7** | Cambio de rol como acción con confirmación, no como selector en la fila | Evita cambios por un toque accidental en el celular | Un paso más |
| **DD-F8** | "Reenviar invitación" = `POST /users/invitations` con el email y el rol actuales | Es la semántica de DD-5; sin endpoint nuevo | — (H-5 resuelto: reinvitar con otro rol cambia el rol, DD-26) |
| **DD-F9** | Datos entre pantallas (email) por `location.state`, nunca por query string | La URL de la SPA se pide al servidor: el email quedaría en logs de acceso | Se pierde al abrir en otra pestaña |
| **DD-F10** | *(Revisada 2026-09-29)* El registro envía la zona horaria del navegador tal cual, sin validarla ni reintentar: si el backend no la conoce, usa la default sin error (DD-27). La versión anterior (reintento sin `timezone` ante `422`) queda descartada | El backend resolvió H-6; un request menos y nada de lógica de reintento | Una empresa con navegador mal configurado arranca en Buenos Aires y lo corrige en S-11 |
| **DD-F11** | *(Revisada 2026-09-29, P-F2)* Un logo que supera los límites del servidor se **achica en el navegador** antes de subir (§13.11.1). Se rechazan SVG, GIF, WebP, HEIC y otros formatos con un mensaje que dice qué hacer | Pedido del usuario: las fotos del celular tienen que poder subirse; los límites del servidor no cambian | Más código en el cliente, probado en tres niveles (T-F603, T-F604, T-F706) |
| **DD-F12** | El encabezado y S-11 muestran el logo con `logoUrl(tenant)` (`?v={id}-{updated_at}`) | Con el `ETag` por objeto y `no-cache` del servidor (DD-23) nunca se ve un logo viejo o de otra empresa; `v` hace que el `<img>` cambie apenas cambia el logo | Una revalidación (`304`) por uso |
| **DD-F13** | Solo tema claro en el MVP. **Confirmada por el usuario (P-F4).** | Uso a pleno sol; la mitad de verificación de contraste | Sin modo oscuro |
| **DD-F14** | Fuente del sistema | 0 KB, LCP más rápido, se ve nativa | Aspecto distinto entre Android, iOS y Windows |
| **DD-F15** | Navegación: barra inferior (< 1024 px) con "Inicio" y "Ajustes"; lateral en escritorio | Alcance del pulgar; escala hasta 5 destinos | Con 2 ítems la barra se ve vacía hasta 003 |
| **DD-F16** | Sin campo "repetir contraseña"; con mostrar/ocultar | Un campo menos (principio I); los gestores de contraseñas completan | Un error de tipeo se descubre al ingresar (se resuelve con "Olvidé mi contraseña") |
| **DD-F17** | El bloqueo por intentos es un estado de `/login`, no una ruta | Conserva el email y el contexto | — |
| **DD-F18** | Desde el `409` del registro se navega a S-03 con el email prellenado (no se envía el pedido automáticamente) | Reusa una pantalla con sus estados; el usuario confirma el email antes de enviar | Dos toques en vez de uno |
| **DD-F19** | Mutaciones con `networkMode: 'always'` | Sin conexión fallan enseguida con mensaje claro | El usuario reintenta a mano |
| **DD-F20** | La preparación del logo usa solo APIs del navegador: firma y dimensiones leídas de los bytes (funciones puras), `createImageBitmap` con orientación EXIF, `<canvas>` y `toBlob`; escalera fija de tamaños y calidades; PNG se mantiene PNG (transparencia) y JPEG se mantiene JPEG; sin *Web Worker* | Sin dependencias; las decisiones viven en funciones puras que se prueban con tablas; lo que depende del navegador es un adaptador chico | La escalera es fija (no busca la calidad óptima); el procesamiento corre en el hilo principal salvo la codificación |
| **DD-F21** | Todo JPEG se vuelve a codificar aunque ya cumpla los límites. **Confirmada por el usuario (P-F6).** *(Revisión del PR #45, P-F25)* Volver a codificar quita los metadatos de la foto; los que agrega el codificador del navegador los quita DD-F36 | Aplica la orientación EXIF a los píxeles (el logo nunca queda de costado en el PDF de 005, que puede ignorar EXIF) y quita la ubicación GPS y los datos del celular de una imagen que termina en documentos enviados a clientes; el servidor no lo hace (INV-24 del plan) | Una re-codificación con calidad 0,90 (pérdida mínima) aun cuando no hacía falta achicar |
| **DD-F22** | *(Nueva, revisión 2)* `LOGO_TARGET_MAX_BYTES` = **2 097 152 bytes**, el límite exacto del archivo en el servidor (DD-31), sin margen; se compara con `≤` | El servidor mide el contenido de la parte `file`, que es el `size` exacto del archivo preparado; los encabezados multipart tienen su propio margen de 64 KiB en el límite del cuerpo. Un margen extra solo bajaría la calidad o re-codificaría un PNG que el servidor acepta | Si el backend cambia el límite, el cliente tiene que cambiar la constante en el mismo PR (matriz §29); si no, un `413` lo delata (RF-6) |
| **DD-F23** | *(Nueva, revisión 2)* Desarrollo con Vite sobre HTTPS con el mismo certificado de mkcert que `crm serve`; *proxy* a `https://localhost:8443` sin `changeOrigin` y **con** verificación de certificado (Node confía por `NODE_EXTRA_CA_CERTS`); `strictPort` | Es la receta del plan (§10.5.1) llevada a la configuración de Vite; verificar el certificado hace visible una configuración rota en vez de esconderla | Un paso más por equipo (exportar la variable) |
| **DD-F24** | *(Nueva, revisión 3)* Variantes de `invalid_value` y `too_long` por campo en `fieldErrorMessage` (§12.3); texto por defecto de `invalid_value`: "Revisá este dato." | El servidor usa `invalid_value` para vacíos y largos en campos de texto (H-13); "Elegí una opción de la lista" era incorrecto ahí. Descartado: pedir al backend que cambie a `required`/`too_long` (cambia comportamiento probado; queda como alternativa de H-13) | Más filas en el mapa; en nombre y empresa el texto cubre vacío y largo a la vez |
| **DD-F25** | *(Nueva, revisión 3)* Esperas cortas en segundos: `Retry-After` < 60 → "unos segundos"; 60 → "1 minuto"; más → `ceil(s/60)` minutos; sin cabecera → "unos minutos". El `503` del registro con `Retry-After` no se reintenta solo | El login por IP (1 cada 3 s) y el `503` del registro (`Retry-After: 2`, DD-33) daban "Esperá 1 minutos". Sin reintento automático, como el resto de las mutaciones (§10.2). Descartado: reintentar solo tras `Retry-After` (seguro según el contrato, pero otro camino que solo aparece con registros simultáneos) | Un toque más en un caso raro |
| **DD-F26** | *(Nueva, revisión 3; revisada en la enmienda de F6, P-F21)* Ante `5xx` o error de red en `PUT`/`DELETE /tenant/logo`, se vuelve a pedir `GET /tenant` (sin `staleTime`). **Quitar**: es éxito si trae `has_logo: false`. **Subir**: es éxito solo si trae `has_logo: true`, un `updated_at` distinto del de antes **y** el logo vigente (`GET /tenant/logo`, sin caché HTTP) tiene exactamente los bytes del archivo enviado (mismo tamaño y contenido: el servidor los guarda sin tocarlos, INV-24 del plan). Si falta cualquiera de las tres cosas, o la comprobación falla, es el error original con "Reintentar" | DD-42: el servidor puede devolver el error original aunque el `COMMIT` haya confirmado. `updated_at` cambia con cualquier modificación de la empresa (un `PATCH /tenant` de otra sesión, contrato `Tenant`), así que solo no prueba que el logo nuevo se guardó (revisión 1 del PR #43). Descartado: solo invalidar (mensaje de error con el logo nuevo en pantalla); `has_logo` y `updated_at` solos (la versión anterior: da por guardado el logo viejo si otra sesión editó un dato); reconciliar solo si ningún otro campo cambió (no ve otra subida concurrente); comparar el `ETag` de antes y de después (un `GET` más en cada subida, y otra subida también lo cambia); un campo propio del logo en `Tenant` (cambio de contrato y de backend para un camino de error) | Un `GET /tenant` y, si hace falta, un `GET /tenant/logo` de hasta 2 MiB, solo en el camino de error. Si otra sesión subió el mismo archivo, cuenta como éxito, y está bien. "Reintentar" con el logo ya guardado es seguro: vuelve a dejar el mismo logo |
| **DD-F27** | *(Nueva, revisión 3; revisada en la enmienda de F6, P-F21 y P-F22)* El selector de zona horaria incluye siempre la zona guardada de la empresa (primera en su grupo si `Intl` no la lista) y agrupa en "Argentina" las `America/Argentina/*` y los nombres anteriores de esas zonas. `ARGENTINA_LEGACY_ZONES` (`features/tenant/timezones.ts`) tiene los siete enlaces argentinos del archivo `backward` de IANA, cada uno con su zona actual: `America/Buenos_Aires` → `America/Argentina/Buenos_Aires`; `America/Catamarca` y `America/Argentina/ComodRivadavia` → `America/Argentina/Catamarca`; `America/Cordoba` y `America/Rosario` → `America/Argentina/Cordoba`; `America/Jujuy` → `America/Argentina/Jujuy`; `America/Mendoza` → `America/Argentina/Mendoza`. *(P-F22)* Si la zona guardada no está en la lista, la opción de `Intl` que es la misma zona con otro nombre (las dos llevan a la misma zona actual) no se muestra: queda una sola, con el nombre guardado | S-F11: Node 24 y Chrome 146 listan `America/Buenos_Aires` y no `America/Argentina/Buenos_Aires` (el default del backend). Con el prefijo solo, la zona principal del país quedaba en "Otras zonas"; con la zona guardada agregada, se veían dos Buenos Aires (revisión 2 del PR #43), y al revés en un navegador que liste los nombres actuales. Los enlaces de `backward` no se quitan ni se renombran. Se muestra el nombre guardado porque es el valor del formulario: el campo no queda modificado sin que el usuario lo toque y ningún `PATCH` lleva la zona si no la eligió (INV-F15). El backend acepta los dos nombres (`time.LoadLocation` con `time/tzdata`, DD-27). Descartado: solo el prefijo (la primera versión); mostrar las dos (la versión de P-F21: el usuario no sabe cuál elegir) o con una aclaración en la etiqueta (dos opciones para la misma elección); mostrar el nombre de `Intl` en lugar del guardado (el valor del formulario deja de ser el del servidor); una tabla alias → canónico para todas las zonas (otra lista para todo IANA, por un caso que solo se vio en Argentina); deducir la equivalencia con `resolvedOptions().timeZone` (lo que devuelve para un alias varía entre motores y versiones: es S-F11); agrupar por desfase horario (`Intl` no dice el país y otros países tienen −03:00) | Fuera de Argentina, una zona guardada con un nombre que el navegador no lista puede aparecer junto a su equivalente (la guardada, primera en "Otras zonas"). Si IANA agrega una zona argentina fuera de `America/Argentina/` o un enlace argentino nuevo, hay que sumarlo (§29) |
| **DD-F28** | *(Nueva, revisión 4; aplica P-F8)* Invitar con el email sin confirmar. La UI lo sabe por `session.user.email_verified` (`/me`, contrato v0.5.0), con `useInviteBlockedReason()`. Deshabilita con el motivo visible todo lo que emite una invitación (BR-F14) y pone al lado el aviso W con "Reenviar email de confirmación"; S-10 muestra el aviso en lugar del formulario. `['session']` usa `refetchOnWindowFocus: 'always'` mientras el email no está confirmado, así una confirmación hecha en otra pestaña habilita todo al volver, sin recargar. El `403 email_not_verified` lo maneja la pantalla (INV-F16) y refresca la sesión. "Reactivar" a un desactivado que nunca aceptó también se deshabilita (P-F8) aunque el servidor no lo exija en esa ruta, porque reactivarlo envía una invitación | Con DD-46, invitar depende de un dato que `/me` ya trae. Anticiparlo evita un formulario que siempre falla y le dice al usuario cómo salir. Sin el refetch al enfocar, si vuelve de confirmar antes de que pasen los 60 s de `staleTime`, el botón sigue deshabilitado. Descartado: (a) dejar todo habilitado y mostrar solo el `403` (el usuario completa un formulario para enterarse); (b) ocultar "Invitar" (no sabe que existe ni cómo habilitarlo); (c) una pantalla aparte "confirmá primero" (más navegación para un aviso); (d) `'always'` para todos los usuarios (un `/me` por cada vuelta a la pestaña, sin necesidad) | Un `/me` por cada vuelta a la pestaña mientras el email no esté confirmado (solo el fundador, hasta que hace un clic); dos botones de reenvío en S-07, S-09 y S-10 mientras C-01 esté visible (P-F11); una confirmación hecha en otro dispositivo se ve recién al enfocar o recargar |
| **DD-F29** | *(Nueva, revisión 4; ampliada por la enmienda H-16)* Textos de `rate_limited` por contexto, ciertos para cualquier cupo que se haya agotado: registro "Hubo muchos intentos de registro seguidos." (+ "No se creó nada…"); invitar, reenviar invitación y reactivar "Por ahora no podemos enviar más invitaciones." (+ el motivo: cuidar el envío de emails); reenvío de la confirmación "Ya te lo mandamos hace poco.". La UI no distingue el cupo por IP del global (registro), el de la empresa del de la IP (invitaciones) ni el cupo por IP del cupo por usuario (reenvío de la confirmación, enmienda H-16) | El contrato no los distingue y la acción del usuario es la misma: esperar y reintentar. `Retry-After` ya trae la diferencia que le importa (cuánto esperar, DD-F25). "Hiciste muchos intentos" es falso con el cupo global (el visitante puede haber hecho uno solo) y con el de la empresa (lo puede haber gastado otro Administrador). Descartado: pedir al backend un código o un dato que diga qué cupo se agotó (un valor más en `ErrorCode` para el mismo comportamiento) | El texto no explica por qué (otro Administrador, un ataque en curso). Durante un ataque al registro (R-21 del plan), el visitante legítimo solo ve "esperá". Con dos cupos agotados, la primera espera puede quedarse corta: al reintentar llega otro `429` con la del otro cupo (en el reenvío de la confirmación, primero ≤ 180 s del de IP y después hasta 1200 s del de usuario). Los textos dicen "probá de nuevo" y no prometen que funcione |
| **DD-F30** | ***Reemplazada por la enmienda H-16** (2026-10-13, §27.2): sin cupo por usuario el servidor responde `429` con `Retry-After`, así que la línea se retiró de C-01, S-05 y el aviso W, y la espera sale exacta en "Ya te lo mandamos hace poco." (§13.13). Versión reemplazada:* *(Nueva, revisión 4; mismo criterio que P-F7, aprobada)* El resultado "Listo, te lo reenviamos" del reenvío de la confirmación (C-01, S-05, aviso W) suma "Si lo pediste varias veces, esperá unos 20 minutos." | Con DD-46 (3), después de 3 reenvíos el servidor responde `202` sin enviar hasta pasados 20 min. Sin la línea, el usuario reintenta y cree que el sistema anda mal. Descartado: contar los reenvíos en el cliente (no ve los de otras pestañas ni dispositivos) | Una línea más en el aviso, aunque sea el primer reenvío. Si el backend adopta H-16 (`429` con `Retry-After`), la línea se va y la espera sale exacta |
| **DD-F31** | *(Nueva, enmienda del 2026-10-14; Accepted, aprobada por el usuario)* Tras el `202` del reenvío de la confirmación (C-01, aviso W, S-05), `useResendEmailVerification` vuelve a pedir `/me` ignorando el `staleTime` y el texto sale de esa lectura: `email_verified = false` → "Listo, te lo reenviamos…"; `true` → toast "Tu email ya está confirmado. No hace falta otro enlace." y el aviso desaparece con la caché; `/me` falla → "Si todavía no lo confirmaste, te mandamos un enlace nuevo. Revisá también el correo no deseado.". Si el control con foco desaparece, el foco va al `<h1>` (destino de INV-F10). S-05 no ofrece "Reenviar" si la sesión ya tiene el email confirmado | El servidor responde `202` sin enviar si el email ya está confirmado (`resendEmailVerification`, v0.5.0). DD-F28 no cubre todos los casos: TanStack Query v5 relee con `visibilitychange`, no al pasar a otra ventana que sigue visible ni cuando se confirma desde otro dispositivo. Como la confirmación no se deshace, si `/me` después del `202` sigue en `false`, el servidor también vio `false` y pidió el envío: el texto es exacto sin tocar el contrato. Descartado: (a) releer `/me` antes de reenviar (queda la ventana entre el `GET` y el `POST`, y demora el envío); (b) un texto neutro siempre (deja el aviso viejo y "Invitar" deshabilitado hasta volver a la pestaña, y le quita certeza al caso normal); (c) que el servidor distinga el caso con otro estado o un cuerpo (cambia el contrato y lo decide el backend; `/me` da el mismo dato) | Un `GET /me` más por cada `202` (como mucho 3 cada 20 min por usuario, DD-46 (3)); "Enviando…" dura un viaje más; un resultado más en el hook y dos textos nuevos. Si `/me` falla después del `202`, el texto es neutro |
| **DD-F32** | *(Nueva, enmienda de F0, 2026-10-15; Accepted: aprobada por el usuario el 2026-10-16, P-F14)* La navegación de sesión vencida (§12.4 y la transición a `null` de §6.4) no se bloquea por cambios sin guardar. (1) La URL la arma siempre `sessionExpiredLoginPath(location)` y la reconoce `isSessionExpiredRedirect(location)`, las dos en `lib/sessionExpiredRedirect.ts`. (2) Ningún formulario usa `useBlocker` directo: usa `useUnsavedChangesGuard(when)` (`lib/unsavedChanges.ts`), que bloquea solo si `when` es verdadero y el destino no es una redirección de sesión vencida. S-11 pasa `when` = formulario con cambios **o** logo preparándose o subiendo (un solo guard por pantalla). (3) Mientras un guard está activo, `hasUnsavedChanges()` es verdadero. El manejador lo lee **antes** de navegar y, si es verdadero, pasa `state: { unsavedChangesLost: true }`. (4) Con `reason=session_expired` y ese `state`, la zona C del login suma "Los cambios que no habías guardado se perdieron.". (5) `next` es la pantalla donde estaba (`/settings/company`), no el destino que el aviso había frenado. Al volver, el formulario se arma con los datos del servidor (INV-F01) | Sin la excepción, "¿Salir igual?" aparece sobre una sesión muerta. "Quedarme" deja una pantalla con la caché vacía (rompe INV-F03), y cada query que se vuelve a pedir trae otro `401` y otro aviso. Con la regla en un solo hook, los formularios de 005 y 007 la heredan. El aviso del login responde "¿se guardó?" cuando el `401` llegó al tocar "Guardar". Descartado: (a) la excepción solo dentro de S-11 (cada formulario futuro tendría que acordarse, y la pérdida es muda); (b) seguir bloqueando y dejar elegir (pantalla sin sesión, bucle de `401`); (c) un borrador en `sessionStorage` (DD-F5 lo deja para 005 y 007; datos de la empresa en el almacenamiento del navegador); (d) un toast desde el bloqueador (efecto dentro de la función del bloqueador; el anuncio compite con el foco que va al `<h1>` del login); (e) la línea siempre que `reason=session_expired` (alarma en el caso común, donde no se perdió nada) | Un contador a nivel de módulo, fuera de React (estado del cliente, no del servidor: INV-F01 no aplica). Una regla de `no-restricted-imports` para `useBlocker`. Lo cargado se sigue perdiendo (DD-F5). `useBlocker` no cubre recargar ni cerrar la pestaña (eso no cambia) |
| **DD-F33** | *(Nueva, enmienda de F6, P-F22)* Los cambios de la empresa se envían de a uno: `useUpdateTenant`, `useUploadLogo` y `useDeleteLogo` comparten `scope: TENANT_CHANGES_SCOPE` (`features/tenant/api.ts`), y TanStack Query arranca cada uno cuando terminó el anterior, incluidos su relectura de DD-F26 y su `onSuccess`. Mientras espera, la mutación ya está pendiente (`isPending`): "Guardando…" o "Subiendo logo…" aparecen desde el toque y nada se bloquea. Antes de escribir su respuesta en `['tenant']`, la mutación cancela las lecturas de esa clave en vuelo: `await cancelQueries` y después `setQueryData`, en ese orden *(precisado en el mantenimiento del 2026-10-22)*. Un `401` vacía la caché (INV-F03) y lo que esperaba en la cola no se envía (S-F15) | Revisión 2 del PR #43: con el logo subiéndose, el formulario permitía guardar. `SetLogo` confirma y, antes de responder, borra el objeto anterior del almacenamiento, así que un `PATCH` que confirmaba después podía responder antes, y la respuesta tardía del `PUT` dejaba en la caché la empresa anterior durante los 5 min de `staleTime` (rompe INV-F04). Cada respuesta es la fila entera después de su `COMMIT`: en orden, la última siempre es la correcta. La cola es una opción de la librería instalada: sin estado, textos ni estados de pantalla nuevos. La cancelación cubre el mismo defecto con una lectura (el *refetch* al volver a la pestaña) que salió antes del `COMMIT` y llega después. Se cancela antes de escribir porque así el resultado no depende de qué restaura el `revert`: la caché vuelve al estado de antes de la lectura y la respuesta se escribe encima. En 5.104.3 el orden inverso da lo mismo, porque `setQueryData` pasa a ser el estado que restaura el `revert` (S-F15); pero es un detalle interno que el comentario público de `cancelQueries` no dice ("vuelve al estado de antes de la lectura"), y si una versión se ajusta a ese comentario, cancelar después devolvería la caché a la empresa de antes de la lectura. Descartado: (a) deshabilitar "Guardar cambios" mientras el logo está en curso, y "Cambiar logo" y "Quitar" mientras se guarda, a mano o con `useIsMutating` (dos estados deshabilitados que necesitan su motivo visible, como DD-F28; el usuario tiene que volver a tocar; no cubre la lectura en vuelo); (b) no dejar que una respuesta con `updated_at` más viejo reemplace a la de la caché (el RFC3339 de Go recorta los ceros finales y no se compara como texto; `Date.parse` con más de tres decimales queda fuera del formato que garantiza ECMAScript; habría que escribir un parser, y el orden depende de que coincidan los relojes de las instancias del servidor); (c) invalidar cuando termina la última mutación (`isMutating`) (la caché queda vieja hasta que responde el `GET`, y si falla, sigue vieja); (d) `invalidateQueries` en vez de `setQueryData` (un `GET` más por cambio, y hasta que responde el encabezado sigue con el dato anterior); (e) cancelar después de `setQueryData` (equivalente en 5.104.3, pero solo por el detalle interno de arriba) | Un guardado pedido durante una subida espera a que termine (en 3G, lo que tarde un logo de hasta 2 MiB), con "Guardando…" en el botón y "Subiendo logo…" a la vista. Una lectura cancelada que traía un cambio de otra sesión se pierde hasta la lectura siguiente. Si la relectura de una subida incierta se une a una lectura que salió antes del `COMMIT`, da "Reintentar" aunque se haya guardado: el lado seguro de DD-F26. Tras un `401`, la promesa de la mutación que esperaba no se resuelve (la pantalla ya se desmontó). Entre pestañas no hay cola. En 5.104.3 ninguna prueba de comportamiento fija el orden de la cancelación *(precisado en el mantenimiento del 2026-10-22)*: con "cancelar después de `setQueryData`" la caché y la pantalla terminan igual, así que para esas pruebas es un mutante equivalente (`tasks.md`, "P-F22 implementada"). Un test que espiara `cancelQueries` y `setQueryData` sí fijaría el orden, y no se agrega: afirmaría una secuencia interna del `QueryClient` que en esta versión no cambia nada de lo que se ve, contra las convenciones de los tests del frontend (se prueba lo que el usuario percibe; ADR-022). Tampoco hace falta para el caso en que el orden sí importe: si una versión restaura el estado de antes de la lectura también después de un `setQueryData` y el código tuviera el orden inverso, la caché volvería a la empresa de antes de la lectura, y eso lo ven "does not let a read in flight overwrite the PATCH response" y su par del `PUT`, que afirman que el logo queda con el `updated_at` de la respuesta. Lo cuidan esta decisión, la revisión de código y la fila de §29 sobre la versión de TanStack Query |
| **DD-F34** | *(Nueva, enmienda de F7, P-F23; *Accepted*: opción A y detalles (1) a (4) aprobados por el usuario el 2026-10-22)* `RequirePermission` relee `/me` una vez por entrada cuando el permiso en caché está denegado (§6.4.1, INV-F21). (1) **Entrada**: el montaje del guard o un cambio de `location.pathname` dentro de él. Si al entrar el permiso está concedido, esa entrada no relee nunca, aunque después lo pierda. (2) **Relectura**: `refetch` de `['session']` con `cancelRefetch: false`, que se une a un `GET /me` en curso, con la `queryFn` de `useSession`; un `401` llega como `null` y sigue la transición de §6.4. (3) **Mientras tanto**: "Comprobando tu acceso…", nunca "Sin permiso"; sin conexión, en pausa con C-02. (4) **Resultado**: `401` → §12.4 con `reason=session_expired`; con el permiso → la pantalla; sin el permiso → "Sin permiso"; red o `5xx` → "No pudimos comprobar tu acceso" + `ErrorState` con `messageForError(error, 'generic')` + "Reintentar" + "Volver al inicio" | Con el permiso concedido, la pantalla pide sus datos y un `401` la saca (§12.4). Denegado, no hay ningún request, y la UI le decía "No tenés acceso a esta sección" a alguien a quien el servidor ya había desconectado (T-F702, DD-41). Se relee al entrar porque es el único momento en que la UI va a afirmar algo con un dato que puede estar viejo. Una pérdida del permiso sin una entrada nueva ya viene de una lectura del servidor. `reason=session_expired` porque el `401 unauthenticated` de `/me` es igual por desactivación que por vencimiento (DD-44): "Tu sesión se cerró" es cierto en los dos casos, y si el usuario está desactivado, el login se lo dice (`403 account_disabled`). Un error de la relectura no cae en "Sin permiso", porque sin la lectura ese texto puede ser falso (por ejemplo, con un rol ascendido). Descartado: (a) relajar la aceptación de T-F702 (opción B, que el usuario descartó); (b) leer `/me` cada N segundos (un request periódico por pestaña para un caso raro; el usuario descartó el *polling*); (c) releer en cada navegación o con `refetchOnMount: 'always'` en el guard (un `/me` también para el Administrador, cuya pantalla ya se entera por sus propios requests); (d) mostrar "Sin permiso" y releer en segundo plano (muestra un estado falso y después lo cambia); (e) `invalidateQueries` o `refetch()` con `cancelRefetch: true` (cancela una lectura en curso y manda otra); (f) no releer si la sesión se leyó hace menos de N segundos, para ahorrar el segundo `/me` de una entrada directa (un número mágico, y la desactivación puede caer dentro de esa ventana); (g) un aviso del servidor en tiempo real, con SSE o WebSocket (infraestructura nueva para un caso del MVP); (h) un `reason` nuevo `account_disabled` (el cliente no lo sabe sin cambiar el contrato) | Una entrada directa a una ruta denegada (recarga, URL escrita a mano o login con `next`) hace dos `GET /me` seguidos, y "Sin permiso" aparece un viaje de red más tarde. Es un caso raro: el Operador no tiene enlaces a esas rutas (BR-F04). Una ruta sin `RequirePermission` y sin requests propios, como Ajustes, no se entera de la revocación hasta el próximo request o el refetch al enfocar (§17), igual que antes. El guard suma un estado local (la entrada comprobada y el error), que no copia la sesión (INV-F01). Sin conexión, el indicador queda hasta que vuelve la red, como cualquier query (§12.1) |
| **DD-F35** | *(Nueva, revisión del PR #45, P-F24; *Accepted*: aprobada por el usuario el 2026-10-23 (los puntos (1) a (4), incluido `--destructive-hover`))* Una sola salida de sesión (§6.4.2, INV-F22). (1) **Registro** por `QueryClient` en `lib/sessionExit.ts`: si la pestaña presentó una sesión (`['session']` tuvo un usuario desde la carga o desde la última llegada al login) y la salida en curso (`to`, `state`, `navigating` o `stalled`). No guarda datos del servidor. (2) **`exitSession(client, reason)`** es la única que vacía la caché por fin de sesión y navega al login: la usan el manejador global (`session_expired`), `RequireSession` (`session_expired`), `useLogout` (`logged_out`) y `useConfirmPasswordReset` (`password_changed`). Si ya hay una salida, no hace nada. (3) **Termina** cuando el router vuelve a `idle` *(ajustado en la implementación: con `router.subscribe`, porque S-F16 resultó falso; la promesa de `navigate` queda de respaldo)*. Si llegó a `/login`, el registro vuelve a "sin sesión presentada" cuando ya no queda montado ningún `RequireSession`: si fuera antes, el guard todavía montado pediría el login sin `reason`. Si terminó en otra ruta, queda `stalled` y `RequireSession` la retoma con el mismo destino y el mismo `state`. (4) **`RequireSession`** decide con el registro, no con el router: con una salida, pantalla de arranque, sin leer `['session']` *(ajustado en la implementación: la parte que usa `useSession` no se monta)*; sin sesión y con una presentada, sale con `session_expired`; sin sesión y sin ninguna presentada, `/login?next=` sin `reason`. (5) **Cerrar sesión con un guard de cambios activo** pregunta antes del `POST` (§13.8), y ninguna salida pasa por el aviso: amplía (1) y (2) de DD-F32 a las tres `reason` | `8d85615` agregó `wasAuthenticated` en el guard para que su `<Navigate>` sin `reason` no le ganara a la navegación del manejador cuando la sesión llega `null` antes de que el router publique la navegación pendiente. Pero "estaba autenticado" quedó en dos lugares que no coinciden: el guard lo recordaba por instancia y el manejador por query. Después de un `clear()` que no hizo el manejador, la query nueva traía `null`, el manejador no actuaba y el guard esperaba para siempre (revisión del PR #45). Con la salida registrada **antes** del `clear()`, el guard no necesita adivinar por el router si alguien está navegando: lo sabe. Como toda salida pasa por la misma función, un `401` o un `null` durante el logout no pueden convertir `logged_out` en `session_expired`. El aviso antes del `POST` es el único momento en que "Quedarme" todavía conserva algo: después del `204` la sesión ya no existe (el argumento de DD-F32). Descartado: (a) navegar desde el guard a `sessionExpiredLoginPath` cuando `wasAuthenticated` (siguen dos fuentes; ese `<Navigate>` pisa la navegación del manejador y pierde `unsavedChangesLost`, y si el router todavía no publicó la del logout, cambia `logged_out` por `session_expired`); (b) exponer el `redirecting` del manejador y esperar solo mientras dure (no cubre el logout ni el restablecimiento, y "terminó de redirigir" no dice si llegó); (c) que la marca del manejador sobreviva al `clear()` sin registrar la salida (el guard sigue sin distinguir "el router todavía no publicó" de "nadie navega"); (d) escribir `null` en `['session']` al salir para ahorrar el `GET /me` de la query nueva (ahorra un request y no resuelve la salida interrumpida; desde el ajuste de la implementación ese `GET /me` ya no sale, porque el guard no lee la sesión durante la salida); (e) una librería de máquinas de estado (tres estados no la justifican); (f) que el logout no pregunte y el login sume la línea de cambios perdidos (una pérdida que el usuario no eligió; cambia una fila existente de `LoginPage.test.tsx`) | Un registro más, fuera de la caché (estado del cliente, como el contador de DD-F32; INV-F01 no aplica), y una función que concentra cuatro salidas. Desde que empieza una salida, la pantalla de arranque reemplaza al shell hasta que se pinta el login (lo que tarda el chunk de `/login`), en lugar de dejar el shell con la caché vacía. *(Ajustado en la implementación)* Durante la salida no se lee la sesión: el primer `GET /me` es el del login. "Cerrar sesión" con cambios suma un diálogo. Que la salida termine depende de que el router publique `idle` al terminar cada navegación (S-F16, refutado en su forma original y reemplazado). Que se borre depende de que solo `RequireSession` use `useSessionLifecycle` (INV-F22). Si algo frenara siempre la navegación a `/login`, la salida quedaría trabada (RF-19, hoy no alcanzable) |
| **DD-F36** | *(Nueva, revisión del PR #45, P-F25; *Accepted*: aprobada por el usuario el 2026-10-23: A, lista cerrada y corrida manual en WebKit de macOS)* Todo JPEG que devuelve `encodeBitmap` sale sin segmentos de metadatos (§13.11.1, INV-F13). (1) `withoutJpegMetadata(bytes)` (`features/tenant/logo/jpegMetadata.ts`, pura) recorre los segmentos hasta el primer `SOS` y deja solo `APP0` con `JFIF\0`, `APP2` con `ICC_PROFILE\0` y `APP14` con `Adobe`. Quita todos los demás `APPn` (`APP1` Exif y XMP, `APP2` MPF, `APP13` IPTC, cualquier otro) y todo `COM`, y desde el `SOS` copia sin tocar. (2) Si no quita nada, devuelve la misma instancia, y `encodeBitmap` el mismo `Blob`: en Chromium y en WebKit de Linux los bytes no cambian. (3) Si los bytes no se pueden recorrer hasta el `SOS` (sin `SOI`, un largo fuera de rango, `EOI` o fin antes del `SOS`), lanza. `encodeBitmap` rechaza y el paso cuenta como uno que no entró (§13.11.1): un JPEG nunca sube sin pasar por la función. (4) La función corre en el adaptador, antes de comparar el tamaño, así que lo que se compara con `LOGO_TARGET_MAX_BYTES` es lo que se sube | El E2E de T-F706 en WebKit de macOS encontró en el JPEG guardado un `APP1`/`Exif` de 76 bytes, que agrega el codificador de Apple (ImageIO). No trae GPS ni orientación ni nada de la foto. Por su largo, es un IFD0 con un puntero a un IFD Exif de tres entradas, que coincide con lo que ImageIO suele escribir: espacio de color, ancho y alto *(inferido; lo confirma el volcado de T-F707)*. Hoy no filtra nada, pero INV-F13 dice "nunca conserva metadatos", y el celular real es Safari de iOS, con el mismo codificador. Quitar los segmentos **después** de volver a codificar no tiene el problema por el que research descartó borrarlos **en lugar de** volver a codificar (R-24 y "Metadatos y orientación de los JPEG"): la orientación ya está en los píxeles. La lista de lo que queda es cerrada, así que lo que agregue un codificador futuro en cualquier `APPn` o `COM` sale sin cambiar el código. `APP0`, `APP2` ICC y `APP14` quedan porque cambian cómo se decodifica la imagen: sin el perfil ICC o sin la marca de Adobe, los colores pueden cambiar. Descartado: (a) reformular INV-F13 a "sin metadatos de la foto" y cambiar la aserción del E2E por "sin GPS y sin orientación distinta de 1" (no lleva código, pero el criterio pasa a depender de lo que escribe cada versión de ImageIO, que el CI no ve; una versión que agregara el programa, la fecha o el modelo del equipo que sube pasaría; y relaja una aceptación existente); (b) quitar solo `APP1` (cubre el caso de hoy, no un `APP13`, un `COM` o un `APP2` MPF de una versión futura, por el mismo costo); (c) quitar también `APP2` ICC y `APP14` (los colores pueden cambiar si un codificador escribe un perfil que no es sRGB o una transformación de Adobe); (d) pedirle al codificador que no escriba metadatos (`toBlob` y `convertToBlob` solo reciben tipo y calidad); (e) un codificador JPEG en JS o una librería (otra dependencia, más lenta; DD-F20); (f) quitarlos en el servidor (DD-11: guarda los bytes tal cual, y el backend no cambia); (g) correr WebKit de macOS en CI (los runners de macOS no tienen Docker para el backend y cuestan más minutos); (h) llamar a la función en `prepareLogo` (cambia el *fake* de `prepareLogo.test.ts`, y el adaptador seguiría devolviendo bytes distintos según el navegador) | Una función pura propia que recorre segmentos de JPEG (unas 50 líneas, sin dependencias), y un test del adaptador con el codificador del navegador sustituido. Cada paso de la escalera JPEG lee su `Blob` entero (hasta unos pocos MB) para recorrerlo, y lo copia si quita algo: unos milisegundos frente a los 3 s de NFR-F13 *(estimado, no medido; T-F706 reporta el tiempo)*. Solo mira los segmentos antes del primer `SOS`: no ve un metadato entre barridos de un JPEG progresivo ni después del `EOI`, por ejemplo una segunda imagen MPF (S-F17). Los codificadores de canvas escriben JPEG secuencial, y T-F706 busca `Exif` y XMP en el archivo entero. Un JPEG mal formado que devuelva el codificador termina en `cannot_shrink` ("No pudimos achicar la imagen lo suficiente"), un texto inexacto para un caso que hoy no se alcanza. En CI, el E2E no ve la diferencia (WebKit de Linux no agrega metadatos): lo cuidan `canvas.test.ts` y la corrida de T-F706 en macOS antes de liberar |
| **DD-F37** | *(Nueva, 2026-12-16; *Accepted*: aprobada por el usuario el 2026-12-16)* Con la barra inferior (< 1024 px), los toasts se apoyan sobre ella, a 1 rem, y nunca tapan sus destinos. `--toast-bottom` (`styles/globals.css`) sale de `--bottom-nav-height`, la altura real que publica el shell; sin barra queda 1 rem más el área segura, y en escritorio 1,5 rem. `ui/sonner.tsx` la pasa a `offset` y a `mobileOffset`, porque la librería cambia de una a otra a los 600 px y la barra sigue hasta los 1024 | Los E2E en WebKit mostraron que el toast tapaba casi toda la navegación del celular unos 4 s después de cada acción, en los dos navegadores; con el puntero encima no se iba, y el aviso de versión nueva no se va solo. Descartado: mostrarlos arriba (tapan el encabezado y quedan lejos del pulgar) | El toast puede tapar por un momento el final del contenido, que se desplaza |

---

## 25. Supuestos

| ID | Supuesto | Estado | Se valida en | Si es falso |
|---|---|---|---|---|
| S-F1 | `openapi-typescript` (con `redocly.yaml`) resuelve `$ref` externos entre contratos de specs | **Validado** (cierre de F0, PR #28; `openapi-typescript` 7.13.0): el contrato de prueba `web/test-fixtures/openapi/999.yaml`, con un `$ref` externo a `Problem` de 001, genera `code: ErrorCode`, y el test de tipos de T-F004 lo comprueba. No hizo falta el respaldo: `gen:api` no lleva `redocly bundle` | T-F004 (contrato de prueba que referencia a 001) | — |
| S-F2 | openapi-fetch con `baseUrl` absoluta funciona en jsdom con MSW interceptando | **Validado** (cierre de F0, PR #28; jsdom 30.1.3 y MSW 3.0.3): MSW intercepta los requests con URL absoluta hechos con `fetch` y `Request` (test del harness de T-F003) y los del cliente de openapi-fetch con `baseUrl` absoluta (test del cliente de T-F005). No hizo falta el respaldo: sin `happy-dom`. MSW 3 cambia `onUnhandledRequest: 'error'` por `onUnhandledFrame: 'error'`, y el harness además hace fallar el test en `afterEach` si quedó un request sin handler | T-F003 | — |
| S-F3 | Los navegadores aceptan la cookie `__Host-crm_session; Secure` servida por `http://localhost` | **Refutado (Chrome y Safari) y ya no aplica**: el usuario eligió HTTPS local con mkcert (H-10, DD-24). Lo reemplaza S-12 del plan | Spike de T-F006 sobre HTTPS | — |
| S-F4 | Los usuarios tienen navegadores de NFR-F02 (celulares de los últimos ~4 años) | Abierto | Consultas de soporte | Tailwind v4 no funciona en navegadores más viejos: habría que volver a v3.4 (nuevo ADR) |
| S-F5 | Nombre e íconos de la app son provisorios ("CRM", íconos genéricos) | Confirmado por el usuario (P-F1) | — | Se cambian manifest e íconos, sin impacto en código |
| S-F6 | El backend ignora parámetros de query en `GET /tenant/logo` | **Resuelto**: el contrato declara `v` (DD-23) | — | — |
| S-F7 | `createImageBitmap(file, { imageOrientation: 'from-image' })` aplica la orientación EXIF en Chrome ≥ 112, Firefox ≥ 111 y Safari ≥ 16 (documentado; falta verlo con una foto real) | **Validado en Chromium y WebKit** (2026-10-23; revisión del PR #45, P-F25): con la foto de orientación 6, el logo guardado sale vertical en Chromium y WebKit de Linux (CI del PR #45) y en WebKit de macOS (corrida local). Firefox y Safari de iOS sin verificar (Safari de iOS, con H-12) | T-F706 (Chromium y WebKit) con una foto de orientación 6 | Leer la orientación del EXIF con una función pura y rotar en el canvas |
| S-F8 | En iOS, un `<input type="file" accept="image/png,image/jpeg">` entrega las fotos HEIC convertidas a JPEG | Abierto | Prueba manual en un iPhone (checkpoint F6; necesita un origen HTTPS accesible desde el teléfono, H-12) | Se rechazan con "tiene que ser PNG o JPG" (el usuario puede sacar una captura); evaluar aceptar HEIC en Safari, que lo decodifica |
| S-F9 | `canvas.toBlob('image/png')` conserva la transparencia y `toBlob('image/jpeg', q)` respeta la calidad pedida en los navegadores de NFR-F02 | Abierto | T-F706 | Ajustar la escalera |
| S-12 (plan) | Tras `mkcert -install`, Chrome, Firefox y Safari en desarrollo, y Chromium y WebKit de Playwright en CI, confían en el certificado de `localhost` | Abierto | Primera corrida de T-F701 (y spike de T-F006 en desarrollo) | Respaldo en CI: `ignoreHTTPSErrors` solo si el service worker se registra igual (T-F703); si no, volver al arquitecto |
| S-F10 | En Android, el reenvío de puertos de Chrome (`chrome://inspect`) a `localhost:8443` más la CA de mkcert instalada en el teléfono permiten probar el binario local con sesión (respaldo de H-12) | Abierto (no verificado) | Checkpoint F6, si no hay otro origen | Probar en el celular solo contra un entorno con dominio y HTTPS real |
| S-F11 | *(Revisión 3)* `Intl.supportedValuesOf('timeZone')` y `resolvedOptions().timeZone` devuelven nombres IANA canónicos (`America/Argentina/Buenos_Aires`) en los navegadores de NFR-F02. Un reporte de WebKit (bug 218542) muestra que Safari devolvía el alias `America/Buenos_Aires` | **Refutado en parte** (2026-10-21, P-F21): Node 24 lista `America/Buenos_Aires` en `supportedValuesOf` (418 zonas, reportado en la Fase F6). *(P-F22)* Chrome 146 verificado: las mismas 418; lista `America/Buenos_Aires`, `Catamarca`, `Cordoba`, `Jujuy` y `Mendoza` y no sus `America/Argentina/*` ni `America/Rosario`, y su zona por defecto es `America/Buenos_Aires` (evidencia S-1 en `tasks.md`). Firefox y Safari sin verificar | T-F602 (selector de DD-F27, con nombres anteriores en la lista simulada) y a mano en Chrome, Firefox y Safari (T-F705) | Cubierto: DD-F27 (revisada) agrupa los nombres anteriores en "Argentina" y muestra la zona guardada sin repetirla con otro nombre (P-F22); el registro funciona igual (el backend conoce los alias por `time/tzdata`) |
| S-F12 | *(Revisión 4)* Un usuario `disabled` con `name = null` nunca aceptó su invitación. El contrato solo dice "`null` mientras el usuario está invitado"; según `data-model.md` §2.2, `name` se completa al aceptar y desactivar no lo toca | Abierto | T-F501 y lectura de `Deactivate` en el código | "Reactivar" queda habilitado para ese usuario con el email sin confirmar. El servidor lo acepta igual (no exige la confirmación en `reactivate`): el efecto es solo una invitación que P-F8 quería evitar. Caso inalcanzable salvo con datos anteriores a la Fase 10 |
| S-F13 | *(Enmienda de F0)* Con el aviso de cambios sin guardar abierto (una navegación frenada), una navegación nueva que el bloqueador deja pasar se completa, el aviso desaparece y el bloqueador vuelve a `unblocked` (React Router 8.4.0; la documentación de `useBlocker` no cubre el caso) | Abierto | T-F602 | Volver al arquitecto. Opciones: `blocker.reset()` antes de navegar, o recarga completa al login (pierde el `state`) |
| S-F14 | *(Enmienda de F0)* `npm audit`, del npm del Node de `web/.nvmrc`, funciona solo con `package-lock.json`, sin `node_modules`, y termina con un código distinto de 0 si no puede consultar el registro. La documentación dice que necesita el lockfile, no que alcance solo con él | **Validado** (controles de T-F010, registrados en el PR #33): sin `node_modules`, `make web-vuln` sobre `main` dio 0, el mismo resultado que con `node_modules`; con el registro inalcanzable terminó con un código distinto de 0. No hizo falta el respaldo: el job no lleva `npm ci --ignore-scripts` y ADR-027 no necesita nota | Controles de T-F010 | — |
| S-F15 | *(Enmienda de F6, P-F22)* En TanStack Query 5.104.3, una mutación con el mismo `scope.id` que otra pendiente queda `pending` con `isPaused: true` y arranca cuando la anterior terminó (después de su `onSuccess` u `onError`), sin depender del foco ni de la red; una que falla no frena a la siguiente; `queryClient.clear()` vacía la cola y la que esperaba no se envía. `invalidateQueries` cancela la lectura en vuelo (`cancelRefetch: true`). `cancelQueries` cancela con `revert: true` por defecto, y lo que restaura depende de si ya hubo un `setQueryData` *(precisado en el mantenimiento del 2026-10-22)*: la lectura guarda al salir el estado de la query, y `setQueryData` escribe con `manual: true`, que reemplaza ese estado guardado por el recién escrito. Cancelar **antes** de `setQueryData` restaura el estado de antes de la lectura, y la respuesta se escribe encima; cancelar **después** restaura la respuesta recién escrita, no el estado de antes de la lectura. En los dos órdenes la caché termina con la respuesta y la lectura cancelada no escribe nada, así que ninguna prueba de comportamiento distingue el orden de DD-F33 (solo lo haría un test que espiara las llamadas, que no se agrega: DD-F33) | **Validado** (2026-10-22) por lectura del código instalado: `query-core/src/mutation.ts` (`execute`: `pending` con `isPaused`, `runNext` en el `finally`), `mutationCache.ts` (`canRun`, `runNext`, `clear`), `retryer.ts` (`start` espera con `canStart`, no con el foco), `queryClient.ts` (`cancelQueries`, `refetchQueries`; `setQueryData` llama a `setData` con `manual: true`) y `query.ts` (`fetch` guarda `#revertState` al salir y `onCancel` lo restaura; el *reducer* de `success` hace `#revertState = action.manual ? newState : undefined`: `src/query.ts:974`, `build/modern/query.js:502`). Qué restaura cada orden lo confirmaron el `frontend-developer` (mutante equivalente, `tasks.md`) y la revisión 3 del PR #43 | Filas de la cola de T-F602 y T-F603, que lo fijan ante una actualización, salvo qué restaura `cancelQueries` (ninguna prueba de comportamiento lo distingue: se relee `query.ts`, §29) | Volver al arquitecto: alternativa (a) de DD-F33 (deshabilitar los botones mientras hay otro cambio en curso). Si una versión restaura el estado de antes de la lectura también después de un `setQueryData` (lo que dice el comentario público de `cancelQueries`), el orden de DD-F33 sigue siendo correcto y el inverso deja de serlo |
| S-F16 | *(Revisión del PR #45, DD-F35)* En React Router 8.4.0, la promesa de `router.navigate` se resuelve también cuando otra navegación interrumpe la que estaba en curso (por ejemplo, Atrás mientras carga el chunk de `/login`) o cuando un bloqueador la frena, y en ese momento `router.state.location` ya es la ruta que quedó | **Refutado** (2026-10-23, implementación de P-F24). Con el chunk *lazy* de `/login` pendiente, la promesa de la navegación interrumpida se resuelve recién cuando llega el chunk (caso G2 de T-F707). Con un bloqueador, sí se resuelve enseguida (`navigate` vuelve después de `updateBlocker`). **Respaldo aplicado**: la salida termina con `router.subscribe`, cuando `navigation.state` vuelve a `idle`, mirando `state.location`. La promesa queda para un router sin `subscribe` y para una navegación que termina en el mismo tick. Leído en `router.js` de 8.4.0: toda navegación que termina pasa por `completeNavigation`, que publica `IDLE_NAVIGATION` con la ruta nueva; `navigate` publica `loading` en el mismo tick en que se lo llama (sin `getContext`, `patchRoutesOnNavigation` ni `dataStrategy`, que el proyecto no usa), así que ningún `idle` ajeno llega entre el pedido y el comienzo. Si llegara alguno, la salida quedaría `stalled` y se retomaría con la misma URL: una navegación de más, nunca una espera sin salida | G2 de T-F707 (sin la suscripción, falla: mutación 11) | Si una versión de React Router deja de publicar `idle` al terminar o interrumpir una navegación, o publica `loading` después de un `await`: volver al arquitecto |
| S-F17 | *(Revisión del PR #45, DD-F36)* Los codificadores JPEG de `canvas.toBlob` de los navegadores de NFR-F02 escriben sus segmentos de metadatos antes del primer `SOS`, y no escriben nada después del `EOI` ni entre barridos (JPEG secuencial, sin una segunda imagen MPF) | Abierto. Chromium y WebKit de Linux no escriben metadatos; WebKit de macOS escribe un `APP1` antes del `SOS` (2026-10-23) | T-F706: los bytes del logo guardado no contienen `Exif\0\0` ni el espacio de nombres XMP en ningún lugar, en Chromium y WebKit de Linux (CI) y en WebKit de macOS (a mano) | Volver al arquitecto. Alternativa: recorrer el archivo entero hasta el `EOI` (los barridos y los segmentos entre ellos) y descartar lo que venga después |

## 26. Preguntas

| ID | Pregunta | Estado | Respuesta |
|---|---|---|---|
| P-F1 | ¿Cómo se llama la app y hay ícono propio? | **Resuelta** | "CRM" e ícono genérico, provisorios (default aceptado) |
| P-F2 | ¿Achicamos en el navegador un logo que supera los límites? | **Resuelta (el usuario cambió el default)** | Sí: se achica antes de subir; los límites del servidor no cambian (§13.11.1, DD-F11, DD-F20) |
| P-F3 | ¿Rutas en inglés o en español? | **Resuelta** | Inglés; `APP_LINK_*` = `/reset-password`, `/verify-email`, `/accept-invitation` (DD-F1, DD-14) |
| P-F4 | ¿Modo oscuro? | **Resuelta** | No en el MVP (DD-F13) |
| P-F5 | ¿E2E en cada PR? | **Resuelta** | Playwright con Chromium en cada PR; WebKit antes de liberar |
| P-F6 | ¿Volvemos a codificar **todo** JPEG de logo (aunque cumpla los límites) para enderezarlo y quitarle la ubicación GPS y los datos del celular? | **Resuelta** | Sí (default aceptado): DD-F21. El backend no cambia y guarda los bytes tal cual (INV-24 del plan) |

Preguntas de la revisión 3 (detalle en [`ui-revision-3.md`](ui-revision-3.md) §8):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F7 | ¿Agregamos en "Revisá tu email" (S-03) la línea "Si ya lo pediste varias veces, esperá unos 20 minutos antes de pedirlo de nuevo"? (el backend responde igual pero no envía después de 3 pedidos del mismo email, DD-9) | **Cerrada 2026-10-12**: sí (default) | Sí, con ese texto; el número sigue al cupo de DD-9 |
| P-F8 | *Si la revisión 16 exige el email verificado para invitar*: ¿cómo se muestra? | **Cerrada 2026-10-12**: la revisión 16 lo exige (DD-46, opción B); se aplica el default | Deshabilitar "Invitar", "Invitá a tu equipo", "Reenviar invitación" y "Reactivar" de un invitado con el motivo visible y "Reenviar email de confirmación" al lado (patrón de BR-F02); el servidor decide igual |
| P-F9 | *Si la revisión 16 propone una prueba anti-bots en registro o ingreso*: ¿se agrega? | **Cerrada 2026-10-12**: la revisión 16 no la propone (usa un cupo global, DD-49); no | No en 001 (§18 promete "sin CAPTCHA" y la CSP solo admite scripts propios); si se decide igual, es un ADR |

Preguntas de la revisión 4 (2026-10-13):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F10 | ¿S-05 (Confirmar email) repite antes del botón el aviso que DD-46 (4) agrega al email: "Si no creaste una cuenta con este email, no lo confirmes: confirmarlo le daría acceso a quien la creó."? La confirmación pide un toque (DD-F3), así que esa pantalla es la última oportunidad de no confirmar una cuenta ajena | **Cerrada 2026-10-13**: sí (default) | **Sí**, con ese texto (ya escrito en §13.5) |
| P-F11 | Con el email sin confirmar, S-07, S-09 y S-10 muestran el aviso W de BR-F14 y, arriba, el aviso C-01 del shell: quedan dos botones de reenvío en la misma pantalla. ¿Se oculta C-01 en esas pantallas? | **Cerrada 2026-10-13**: no (default) | **No**: se dejan los dos. Para ocultarlo, el shell tendría que saber qué pantalla tiene el aviso (un `handle` por ruta), y el estado dura hasta que el fundador hace un clic. Además, C-01 se puede ocultar a mano |

Preguntas de la enmienda de versiones (2026-10-15):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F12 | ¿Se confirma la regla de versiones "la última estable compatible con las *peer dependencies* del conjunto, sin `--force` ni `--legacy-peer-deps`" y su excepción, TypeScript 5.9.3 en lugar de 7.0.2, hasta que `openapi-typescript` y `typescript-eslint` acepten TS ≥ 6? | **Cerrada: sí** (el usuario, 2026-10-15) | **Sí**. La alternativa es forzar la instalación: la generación de tipos del contrato y el lint correrían sobre un compilador que sus autores no soportan, y los tipos del contrato son la garantía principal entre frontend y backend (ADR-015). Cambiar `openapi-typescript` por otro generador reabre ADR-018 sin beneficio visible |

Preguntas de la enmienda de F0 (2026-10-15):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F13 | ¿Se aprueba ADR-027 (vulnerabilidades de npm)? La pasada de producción bloquea desde `low` y la del árbol completo solo con `critical`; corre en el workflow `vulncheck` (PR, `main` y diario), y el check `make web-vuln` pasa a ser obligatorio en el ruleset de `main` una vez mergeado | **Cerrada: sí** (el usuario, 2026-10-16) | **Sí**. Alternativas (ADR-027): solo producción (no ve lo crítico de las herramientas de CI y desarrollo) o el árbol completo desde `high` (hoy rojo por 7 avisos de `braces` sin corrección, con una excepción a renovar cada 30 días) |
| P-F14 | Con un `401` y cambios sin guardar en Datos de la empresa, ¿el login avisa "Los cambios que no habías guardado se perdieron." (DD-F32, puntos 3 y 4)? | **Cerrada: sí** (el usuario, 2026-10-16) | **Sí**. La excepción del aviso de salida (puntos 1 y 2) no es opcional: sin ella hay un bucle de `401`. Sin el aviso se ahorra el contador y algunas filas de test, pero el usuario vuelve al formulario sin sus cambios y sin saber por qué |
| P-F15 | ¿El `503` "La interfaz no está compilada" se loguea `WARN` en vez de `ERROR`, en todos los entornos (plan DD-50: regla por estado de `httpx`, aplicada solo a la SPA desde `spaUnlessAPI`; H-17)? | **Cerrada: sí** (el usuario, 2026-10-16; mecanismo elegido por el `backend-architect`) | **Sí**, `WARN` siempre: ninguna alerta depende del `ERROR`, y en producción lo delatan `http_requests_total{status="503"}`, la línea con `route=spa` y la app inutilizable. Alternativas: `WARN` solo en modo local (`NewRootHandler` o `RootDeps` tendrían que recibir el modo: cambia plan §11.1 y los tests que arman el mux raíz); dejar `ERROR` |

Preguntas de la enmienda de F1 (2026-10-16):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F16 | Dos huecos de T-F101/T-F102 (`api/errorMessages.ts`). (1) ¿Qué dice `token_invalid` en `generic` y en un contexto sin variante propia? (2) ¿`formatRetryAt` se adelanta a T-F102 (F1), ya que el texto de `login_locked` de §12.2 lo necesita y estaba en T-F302 (F3)? | **Cerrada: sí** (el usuario, 2026-10-16) | **Sí** a los dos. (1) "Este enlace ya no sirve." / "Pedí uno nuevo.": vale para cualquier enlace, sin el plazo que solo corresponde al restablecimiento. En 001 solo lo devuelven el restablecimiento, la verificación y la invitación, así que es el texto de respaldo del `Record` (INV-F05). Alternativas: reusar el texto del restablecimiento (el plazo de una hora es falso para otros enlaces) o el de `internal` (dice que algo falló de nuestro lado, y no es así). (2) Una sola implementación, con la firma de §15.4 y las reglas de §13.2; T-F302 la usa. Alternativas: un formato provisorio en F1 que T-F302 reemplaza (dos implementaciones de la misma regla) o dejar `login_locked` sin hora hasta F3 (T-F101 no puede verificar el texto de §12.2) |
| P-F17 | Cuatro puntos de `login_locked` que P-F16 dejó abiertos. (1) ¿Qué dice sin `Retry-After`? (2) ¿Cómo se calcula `minutes` de `formatRetryAt`, y con 1 se dice "1 minuto"? (3) ¿Qué recibe `LockedNotice`: la `Date` de §15.1, el resultado de `formatRetryAt` o el texto? (4) ¿INV-F12 admite la zona del navegador sin sesión? | **Cerrada: sí** (el usuario, 2026-10-16) | **Sí** a los cuatro. (1) "…Podés volver a intentar en unos minutos o restablecer tu contraseña ahora.", el "unos minutos" que DD-F25 usa sin cabecera. Alternativas: suponer 15 minutos (falso si el bloqueo ya venía corriendo) o el texto de `rate_limited` (pierde el estado Bloqueado y "Restablecer contraseña"). (2) Minutos de reloj entre ahora truncado al minuto y la hora mostrada, mínimo 1: a las 14:20:30 con 900 s, "a las 14:36 (en 16 minutos)", y quien mira el reloj (14:20) ve cuentas que cierran. Con 1, "(en 1 minuto)": el singular de DD-F25, sin su "unos segundos", porque acá ya hay una hora. Alternativa: `ceil(s/60)`, más simple pero un minuto desfasado de la hora mostrada. (3) `title` y `description` ya armados por `messageForError(error, 'login')`: una sola fuente del texto, y el caso sin cabecera sale solo. Son dos `string` porque `components/` no importa `api/` (§9.1). Alternativas: la `Date` (el componente rearma el texto y repite el caso sin hora) o `{ time, minutes }` (repite la frase y el singular). Costo: "en {n} minutos" no se actualiza si la pantalla queda abierta; la hora sigue siendo cierta. (4) ADR-023 ya usa la zona del navegador sin sesión; INV-F12 lo omitía. Se corrige su texto, sin ADR nuevo |
| P-F18 | Cuatro puntos de la revisión de código de F1 (vuelta 2). (1) Si falla un refetch de `/me` con la sesión en caché, ¿`RequireSession` muestra el error a pantalla completa? (2) ¿Cómo se garantiza que la hora de `login_locked` no cambie en cada render? (3) ¿Con qué chunk entra DropdownMenu, y el shell se carga con `lazy`? (4) ¿Qué `document.title` tiene la pantalla de error de render? | **Cerrada: sí** (el usuario, 2026-10-16) | **Sí** a los cuatro. (1) Pantalla completa solo con `isLoadingError`; un refetch fallido (red, `5xx`; el `401` ya es `null`) conserva el shell y la pantalla, **sin aviso**: la sesión mostrada es la última buena, el servidor autoriza igual, el próximo refetch reintenta solo, C-02 avisa si no hay red y cada pantalla muestra sus errores. Alternativas: la pantalla completa (desmonta el shell; en F6 perdería cambios sin guardar sin el aviso de DD-F32) o un aviso no bloqueante (texto sin acción útil y otra región `aria-live`). (2) `ApiError.receivedAt` (`Date.now()` en `toApiError`) y `formatRetryAt(s, new Date(error.receivedAt))`: el texto depende solo del error, que TanStack Query conserva hasta el próximo envío, y `Retry-After` se cuenta desde la recepción (RFC 9110). Alternativas: armarlo en `onError` y guardarlo en estado (depende de que cada llamador lo recuerde), `useMemo` (React no garantiza conservar el valor) o un parámetro `now` (le pasa el problema al llamador). (3) DropdownMenu entra con el shell (menú del usuario) y Usuarios lo reusa; `AppShell` con `lazy`, como pide el grupo (2) de §23, así `/login` (NFR-F05) no lo descarga. Costo: un chunk más al entrar al panel. Alternativa: shell estático y corregir solo el texto (el menú queda en el chunk de las pantallas públicas). (4) El `ErrorBoundary` raíz fija "Algo salió mal al mostrar esta pantalla · CRM" y enfoca su `<h1>`: reemplaza a `RootLayout`, que es quien fija título y foco, así que con cualquier error de render el título quedaba en "CRM" o en el de la pantalla anterior. Usa siempre "· CRM" para no depender de la caché. Sin sesión, `RootLayout` agrega "· CRM", como ya decía §13. Alternativas: solo el `<h1>` (sin el nombre de la app en pestañas ni en el historial) o la empresa si hay sesión en caché (otra dependencia del *boundary*) |

Preguntas de la enmienda de F3 (2026-10-17):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F19 | Cuatro puntos de la revisión de código de F3 (PR #38). (1) ¿Dónde viven las queries que usan el shell o más de una feature (`useTenant`, `useIndustryTemplates`), si §9.1 manda lo compartido a `components/` o `lib/`? (2) ¿Qué devuelve `useIndustryTemplates`: `{ items: IndustryTemplate[] }` (§11.1) o `IndustryTemplate[]` (§15.4)? (3) ¿Cómo se dice la espera de un `503` con `Retry-After` de 60 s o más, si §12.2 solo prevé "unos segundos" o "unos minutos"? (4) ¿Se aclara la fila de T-F101 que dice "el reloj del sistema en otra hora"? | **Cerrada: sí** (el usuario, 2026-10-17) | **Sí** a los cuatro. (1) En `api/`, un archivo por recurso: `useTenant` y `logoUrl` en `api/tenant.ts`, `useIndustryTemplates` en `api/industryTemplates.ts`. `features/tenant/api.ts` y `features/auth/api.ts` las reexportan, y el shell y el panel las importan de `api/`. `components/` no importa `api/` y `lib/` reúne funciones y hooks sin red, así que ninguno de los dos puede tener un hook de red; `api/` ya es la capa que habla con el servidor y la pueden importar `app/` y todas las features. (2) `{ items: IndustryTemplate[] }`, la forma del contrato, sin transformar; se corrige §15.4. (3) La regla de DD-F25, la misma de `rate_limited`: menos de 60 s → "unos segundos"; 60 s → "1 minuto"; más → `ceil(s/60)` minutos; sin cabecera → "unos minutos", como antes. El código ya la cumple (`api/errorMessages.ts` usa la misma función de espera para los dos códigos); T-F101 suma la fila que la fija. (4) Sí: `receivedAt` queda en 14:20 mientras el reloj del render avanza a 14:27, y las dos lecturas dicen 14:35 |

Preguntas de la enmienda de F4 (2026-10-20):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F20 | Tres puntos de la revisión 1 del PR #39 (F4). (1) ¿Qué clave usa la marca del aviso C-01, si el código guarda `email-verification-dismissed:{email}` y §10.1 dice `crm.verifyBanner.dismissed`, y la borra el logout? (2) ¿Qué forma tienen las props de error de C-01 y del aviso W, si `b2967dd` cambió §15.1 a dos textos sueltos y W todavía recibe uno solo? (3) ¿Se fija ya una regla para las regiones `aria-live` que nacen con su texto, o queda para T-F705? | **Cerrada: sí** (el usuario, 2026-10-20) | **Sí** a los tres. (1) Clave fija `crm.verifyBanner.dismissed` = `'true'` en `lib/verifyBannerDismissal.ts`, borrada junto con `queryClient.clear()` en los puntos de INV-F03: sin datos de la sesión en el navegador (NFR-F09, T-F703) y otra cuenta en la misma pestaña ve su aviso, que era lo que resolvía el email. Alternativas: clave fija sin borrado (una línea, pero si A ocultó el aviso, B no lo ve), el `user.id` como valor (identifica a la persona y sobrevive al logout) o estado en memoria (vuelve con cada recarga; cambia §10.1). Costo: si otra pestaña cambia de cuenta sin pasar por `null`, la marca queda. (2) `resendStatus` + `errorMessage` = el objeto de `messageForError(error, 'resendVerification')` tal cual, por estructura (`{ title; description? }` en C-01; con `retryable` en W), como `ErrorState`: el título es obligatorio por tipo y el llamador no puede elegir un solo campo. Alternativas: dos textos opcionales (el tipo no evita el bug y W necesita un tercer prop) o pasar el error crudo (`components/` no importa `api/`, §9.1). (3) INV-F19 ya, con `LiveRegion` compartido: lo cortés se escribe en una región montada y vacía antes del texto; los `role="alert"` pueden nacer con su texto. Se corrigen C-01, S-05 (F4) y C-02 (F1) en la rama del PR #39, y T-F705 suma NVDA. Alternativas: solo verificar en T-F705 (VoiceOver anuncia igual y no lo detecta; sin Windows no hay NVDA; F5 y F6 nacerían con el patrón actual), la regla sin componente (cada pantalla la reimplementa) o escribir el texto en el *tick* siguiente (depende del tiempo e inestable en tests) |

Preguntas de la enmienda de F6 (2026-10-21):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F21 | Huecos y desviaciones de la implementación de F6 (PR #43) y hallazgos 1 y 2 de su revisión 1. (1) Textos del diálogo de "Quitar", de la descripción y los botones del aviso de salida, de la región de carga, de las secciones y de los grupos del selector. (2) ¿Cómo agrupa DD-F27 los alias sin una tabla, y dónde va la zona guardada que `Intl` no lista? (3) ¿`unknown` es `unsupported_format` (T-F604) o "No pudimos leer…" (T-F603)? (4) ¿Un JPEG chico solo re-codificado dice "Lo achicamos"? (5) ¿`prepareLogo` necesita un `AbortSignal`? (6) Siete firmas de §15 que el código cambió. (7) ¿Cómo distingue DD-F26 la subida del logo de un `PATCH` concurrente? (8) ¿Se lee solo el primer MiB del archivo? | **Cerrada: sí** (el usuario, 2026-10-21) | **Sí** a todo. (1) Los del implementador, salvo dos: la descripción del aviso pasa a "Si salís ahora, se pierden los cambios que todavía no se guardaron." (la anterior era falsa con una subida en curso, que sigue) con "Salir" destructivo, y la región pasa a "…de tu empresa", como su error. (2) `America/Argentina/*` + los seis nombres anteriores que IANA conserva como enlaces; la zona guardada no listada, primera en su grupo. Alternativas: solo el prefijo (la zona principal en "Otras zonas"), una tabla alias → canónico (otra lista para todas las zonas) o el desfase (`Intl` no dice el país). (3) `unsupported_format`: con un archivo que no es imagen, lo accionable es "tiene que ser PNG o JPG"; se corrige T-F603. (4) No, salvo que el primer paso de la escalera no entre: ahí sí se bajó la calidad o la resolución. (5) No: la guarda de "montado" ya impide el `PUT`, y la preparación está acotada y no se puede abortar por dentro. (6) Se aceptan `UserMessage` + `onRetry?`, `cancelLabel?`, la escalera sin repetidos, el paso que lanza, 20 MiB, `tenantQuery` y `lib/companyInitials.ts`; se ajusta `resized`. (7) Comparar los bytes del logo vigente con los enviados, solo en el camino de error. Alternativas: un campo del logo en `Tenant` (contrato y backend), reconciliar si ningún otro campo cambió (no ve otra subida) o el `ETag` (un `GET` más en cada subida). (8) No: se mira `file.size` y se lee el archivo entero, como `image.DecodeConfig` del servidor; leer en tramos es más código por el mismo resultado |
| P-F22 | Hallazgos de la revisión 2 del PR #43. (1) Con el logo subiéndose se puede guardar, y una respuesta vieja del `PUT` puede pisar en la caché la del `PATCH`: ¿cómo se ordenan los cambios de la empresa? (2) Con la zona guardada `America/Argentina/Buenos_Aires` y un navegador que lista `America/Buenos_Aires`, el selector muestra las dos: ¿se deduplica? | **Cerrada: sí** (el usuario, 2026-10-22) | **Sí** a las dos. (1) DD-F33 e INV-F20: los tres cambios comparten una cola (`scope` de TanStack Query) y salen de a uno; cada respuesta que se escribe cancela antes las lecturas en vuelo. Nada se bloquea y no hay textos nuevos. Alternativas: deshabilitar los botones mientras hay otro cambio (dos estados con su motivo, y el usuario vuelve a tocar), comparar `updated_at` (un parser propio y relojes sincronizados), invalidar al final (caché vieja hasta el `GET`). (2) DD-F27 revisada: se oculta la opción que es la misma zona que la guardada con otro nombre; `ARGENTINA_LEGACY_ZONES` pasa a mapa con los siete enlaces argentinos de `backward`. Alternativas: mostrar el nombre de `Intl` (el valor del formulario deja de ser el del servidor), las dos con una aclaración, o dejarlo (el caso más común de Chrome) |

*(2026-10-22, mantenimiento de la documentación)* Sin pregunta nueva: las correcciones de la
revisión del PR #43 (qué restaura `cancelQueries` en cada orden, la firma de `useTenant` y los
archivos que faltaban en §22) no cambian ninguna decisión. Las registra el encabezado.

Preguntas de la enmienda de F7 (2026-10-22):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F23 | T-F702: un Operador al que otro Administrador desactiva con la sesión abierta navega sin recargar a `/settings/users` y ve "No tenés acceso a esta sección" en lugar del aviso de sesión cerrada, porque el guard decide con el permiso en caché y no pide `/me`. ¿Cómo se entera la UI, y con qué detalle? | **Aprobada** por el usuario el 2026-10-22: opción A, releer `/me` una vez al entrar a una ruta con el permiso en caché denegado, sin *polling* (descartó la B, relajar la aceptación); detalles (1) a (4) aprobados tal como se proponen | DD-F34 y §6.4.1. (1) **Entrada = montaje o cambio de pathname**: pasar entre dos rutas denegadas relee en cada una. Alternativa: una vez por montaje del guard (no relee al pasar de Datos de la empresa a Usuarios). (2) **Una entrada directa hace dos `/me`**, sin heurística de tiempo. Alternativa: no releer si la sesión se leyó hace menos de N segundos (un número mágico que la desactivación puede cruzar). (3) **Un error de la relectura muestra una pantalla de error con "Reintentar"**, no "Sin permiso". Alternativa: "Sin permiso" con el dato viejo, que puede ser falso. (4) **`reason=session_expired`**: el cliente no distingue la desactivación del vencimiento (DD-44) y el login dice "desactivado" si corresponde. Alternativa: un `reason` nuevo, que exige cambiar el contrato |

Preguntas de la revisión del PR #45 (2026-10-23):

| ID | Pregunta | Estado | Default propuesto |
|---|---|---|---|
| P-F24 | Revisión de código del PR #45 (la parte de F7 de Codex). (1) `RequireSession` queda en "Cargando…" sin salida si la sesión desaparece después de un `clear()` que no hizo el manejador: ¿cómo sale la UI de una sesión, con una sola fuente de verdad? (2) Cerrar sesión con cambios sin guardar: el aviso frena la navegación con la sesión ya cerrada (también en `main`). ¿Se corrige acá? (3) La enmienda de Lighthouse 13.5.0 la escribió el implementador y no está aprobada; `package.json` la tiene con `^`. (4) `hover:bg-blue-700` en el botón primario, fuera de los tokens | **Aprobada** por el usuario el 2026-10-23: los puntos (1) a (4) tal como se proponen, incluido `--destructive-hover` | (1) DD-F35 y §6.4.2: `exitSession` única y un registro por `QueryClient` (sesión presentada, salida en curso). `RequireSession` muestra la pantalla de arranque mientras hay una salida, la retoma si otra navegación la interrumpió, y sale con `session_expired` si la sesión presentada falta sin salida. Alternativas: (a) del revisor, navegar desde el guard con `sessionExpiredLoginPath` (dos fuentes de verdad; pierde `unsavedChangesLost` y puede pisar `logged_out`); (b) del revisor, esperar solo mientras el manejador redirige (cubre el manejador, no el logout). (2) **Sí, acá**: el aviso va antes del `POST`; "Quedarme" no cierra la sesión y ninguna salida pregunta (INV-F18 ampliada). Sin esto, que la salida no pregunte convierte el aviso roto en una pérdida muda. Alternativa: la salida no pregunta y el login suma "Los cambios que no habías guardado se perdieron." también con `logged_out` (cambia una fila existente de `LoginPage.test.tsx`, con excepción). (3) Sale de `ui.md` y de la tabla de excepciones de `tasks.md`, porque Lighthouse está en su última estable; queda como herramienta en T-F704, con `"lighthouse": "13.5.0"` exacta como el resto, y la convención de versiones lo dice. Alternativa: dejarla en `ui.md` como enmienda aprobada (no es una decisión de diseño). (4) `--primary-hover` `#1D4ED8` (6,7:1 con texto blanco) y `--destructive-hover` `#B91C1C` (6,5:1; `bg-destructive/90` da ~4,3:1); INV-F23 con una regla de ESLint contra la paleta de Tailwind. Alternativa: `hover:bg-primary/90` de shadcn (~4,3:1, no llega a AA) |
| P-F25 | Revisión del PR #45: en WebKit de macOS, el JPEG del logo sale con un `APP1`/`Exif` de 76 bytes que agrega el codificador de Apple, sin datos de la foto (ni GPS ni orientación). INV-F13 dice "nunca conserva metadatos EXIF", y el E2E falla en macOS; en CI (Chromium y WebKit de Linux) pasa. ¿Se quita en el cliente o se reformula el criterio? | **Aprobada** por el usuario el 2026-10-23: A, con la lista cerrada (`APP0`, `APP2` ICC y `APP14`) y la corrida manual de T-F706 en WebKit de macOS antes de liberar | **Se quita en el cliente** (DD-F36): `withoutJpegMetadata`, pura, deja solo `APP0` JFIF, `APP2` ICC y `APP14` Adobe antes del primer `SOS`, y `encodeBitmap` pasa por ella todo JPEG. INV-F13 conserva su sentido y se precisa. Ningún test existente cambia: el E2E suma dos aserciones y una corrida en WebKit de macOS antes de liberar. Detalles: (1) una lista cerrada de lo que queda, no "quitar `APP1`" (alternativa: quitar solo `APP1`, que no cubre otro segmento de una versión futura); (2) un JPEG que no se puede recorrer hace fallar el paso y nunca sube tal cual (alternativa: subirlo sin tocar, que rompe INV-F13 en silencio). Alternativa general: reformular INV-F13 a "sin metadatos de la foto" y relajar la aserción del E2E (no lleva código, pero el criterio depende de lo que escribe cada versión de ImageIO, que el CI no ve, y cambia un test existente) |

**Revisión 16 del backend: cerrada para la UI** (la lista "Dependiente de la revisión 16" de la
Revisión 3 queda resuelta en la Revisión 4):
- S-01 y §14.2: `429` del cupo global (DD-49, DD-F29); sin prueba anti-bots (P-F9).
- S-05 y C-01: cupo por usuario del reenvío (`429` con `Retry-After` desde la enmienda H-16;
  DD-F30 reemplazada); el reset confirma el email (BR-F05).
- S-10 y S-09: BR-F14, `email_not_verified`, `429` (DD-F28).
- S-03 y S-04: sin cambios (la revisión 16 no tocó sus cupos ni DD-39; P-F7 aprobada).
- S-06 y S-02: sin cambios.

*(2026-10-14)* La Fase 10 del backend (T-B1001 a T-B1010) está en `main` desde el PR #20
(`e8112b7`): las pruebas independientes de F2, F4 y F5 se hacen completas, también en lo que toca a
DD-46, DD-48 y DD-49 (`tasks.md`, Frontend, dependencias).

## 27. Hallazgos para el backend-architect

### 27.1 Resueltos (plan §18, contrato v0.3.1)

| ID | Hallazgo | Resolución del backend | Cómo lo usa el frontend |
|---|---|---|---|
| H-1 | Montaje de la SPA | Mux raíz (DD-22, INV-22); `web.DistFS`, `web.NewHandler`; stub `503` hasta T-F008 | §21; T-F007/T-F008 |
| H-2 | Caché del logo | `private, no-cache` + `ETag` por objeto; `v` declarado e ignorado; `304` (DD-23) | `logoUrl` con `v` (INV-F14, DD-F12) |
| H-3 | `APP_BASE_URL` en desarrollo | Primero `http://localhost` con `COOKIE_SECURE=true`; **reemplazado por H-10** | — |
| H-4 | Invitación vencida | `invitation_expires_at` informa la última aunque haya vencido (DD-25) | §13.9 "La invitación venció el …" |
| H-5 | Rol de invitados | Reinvitar con otro rol lo cambia; `PUT …/role` para `invited`; `disabled` → `invalid_state` (DD-26) | BR-F01, BR-F08, §13.9, §13.10 |
| H-6 | Zona horaria del registro | Desconocida → default sin error (DD-27) | DD-F10 revisada: sin reintento |
| H-7 | `no-store` en la API | En toda la API salvo el logo (DD-28) | §10.2, §17 |
| H-8 | Cabeceras y gzip de la SPA | Tabla §10.7; `gzhttp` aprobada solo para la SPA (DD-29) | §21.2 remite a §10.7; ADR-019 actualizado |
| H-9 | CSRF en problem+json | `403 forbidden` problem+json (DD-30) | §12.1–12.2: mismo tratamiento que cualquier `403 forbidden` |
| H-10 | Cookie `__Host-` en `http://localhost` (Chrome la rechaza; Safari rechaza `Secure`) | Decisión del usuario: **HTTPS local con mkcert**. `APP_BASE_URL` siempre `https://`; sin `COOKIE_SECURE`; `TLS_CERT_FILE`/`TLS_KEY_FILE` solo en modo local (`crm serve` en `:8443`); sin HSTS en modo local; `make dev-certs`; receta de CI (DD-24, INV-23, §10.5.1, T-B002, T-B004, T-B014) | §17, §21.2, §21.3, DD-F23; T-F006, T-F007, T-F009, T-F701 |
| H-11 | Tamaño exacto del límite del logo | Archivo ≤ 2 097 152 bytes (2 MiB), medido sobre la parte `file`; cuerpo ≤ 2 162 688; una sola parte `file`; errores `413`/`415`/`422 file`/`400` (DD-31, INV-24, contrato v0.3.1) | §11.1, §12.2–12.3, §13.11.1, DD-F22; T-F101, T-F603, T-F604, T-F706 |

Verificación de consistencia hecha el 2026-09-29 (revisión 2): la CSP y las cabeceras de §21.2 y
de ADR-019 coinciden con `plan.md` §10.7 (incluido HSTS solo fuera del modo local); el uso del logo
(`v`, `ETag`, `304`, `private, no-cache`) y los límites y errores de `PUT /tenant/logo` coinciden
con el contrato v0.3.1; los modos y puertos de §21.3 coinciden con plan §10.5.1.

Verificación de la revisión 3 (2026-10-12): el contrato v0.4.3 no cambia operaciones ni esquemas
respecto de lo que este documento asume (diferencias en [`ui-revision-3.md`](ui-revision-3.md) §2);
`plan.md` §10.7 sigue coincidiendo con §21.2 en la parte de la SPA; el código del backend
(`internal/app`, `internal/tenant`, `internal/identity`, `internal/platform/httpx`) confirma los
cupos de §11.1 y los códigos de campo de §12.3. No se pudo correr `git log -p` sobre el contrato
(sin shell): la lista de cambios sale del historial del propio contrato y de plan §18.

Verificación de la revisión 4 (2026-10-13), contra estas fuentes:
- `contracts/openapi.yaml` v0.5.0: historial, `ErrorCode`, `signup`, `confirmPasswordReset`,
  `confirmEmailVerification`, `resendEmailVerification`, `getMe`, `inviteUser`, `reactivateUser`,
  `CurrentUser`;
- `plan.md`: DD-4, DD-9, DD-13, DD-44 a DD-49 y la decimosexta tanda;
- `revision-16-auditoria.md` §9;
- la Fase 10 de `tasks.md` (T-B1005, T-B1007, T-B1009, T-B1010);
- `spec.md` (clarificación de la Historia 3.1).

El código del backend todavía no tiene la Fase 10 (sin `email_not_verified` ni los cupos nuevos en
`internal/`), así que los valores de §11.1 marcados "revisión 4" salen del plan y del contrato, no
del código. `SuggestedAction` no cambió. H-14 sigue abierto: la revisión 16 no lo tocó.

Verificación de la enmienda H-16 (2026-10-13), contra `revision-16-auditoria.md` §3.7, `plan.md`
DD-46 (3) y DD-9, la descripción de `resendEmailVerification` en `contracts/openapi.yaml` (sigue en
v0.5.0) y T-B1009 (V8a a V8i) en `tasks.md`: el `429` del reenvío ya estaba declarado (`RateLimited`,
con `Retry-After`), así que los tipos generados y T-F004 no cambian; el pedido de restablecimiento
sigue respondiendo `202` (P-F7 no cambia).

Verificación del 2026-10-14 (enmienda DD-F31), contra `main` (`c7692bd`, Fases 0 a 10): los cupos
de §11.1, incluidos los de la revisión 4, coinciden con `internal/app/api.go`;
`ResendEmailVerification` (`internal/identity/token_flows.go`) no emite token si el email ya está
confirmado o el usuario no está activo, y `RegisterRecoveryRoutes` (`internal/app/routes_recovery.go`)
responde `202` igual, como dice `resendEmailVerification`. El párrafo de la revisión 4 sobre el
código sin la Fase 10 queda como histórico.

### 27.2 Nuevos

| ID | Hallazgo | Propuesta | Impacto en el frontend |
|---|---|---|---|
| **H-12** (no bloquea; **sigue abierto** al 2026-10-12: no hay *staging* y plan P-1 sigue abierta) | La prueba en un **celular real** (checkpoint F6: subir una foto de la galería, S-F8 en iPhone, NFR-F13 en un Android de gama media; y NFR-F11, instalar la PWA) necesita un origen **HTTPS en el que confíe el teléfono y al que el teléfono llegue**. `localhost` no es accesible desde el celular, la CA de mkcert no está en el teléfono, y DD-24 solo permite TLS propio con `localhost`/`127.0.0.1` (con `https://192.168.x.x:8443` el backend sirve HTTP plano, T-B002). Hoy no hay ningún entorno donde hacer esa prueba | (a) **Recomendada**: un entorno de *staging* con dominio y HTTPS del hosting (el modo normal de producción; depende de P-1, S-6 del plan ya prevé *staging*). (b) Respaldo sin tocar DD-24, solo Android: reenvío de puertos de Chrome (`chrome://inspect` → *Port forwarding* `8443` → `localhost:8443`) y la CA de mkcert instalada en el teléfono, que mkcert documenta para Android e iOS (supuesto S-F10, no verificado). (c) Ampliar el modo local a IPs de la red local: **no la recomiendo** (más reglas en `platform/config`, certificados por IP, y abre el binario de desarrollo a la red); la decisión sería del backend | Checkpoint F6: la prueba en celular se hace con (a) o (b) si están disponibles; si no, queda pendiente y se reporta sin bloquear la fase (S-F8 y NFR-F13 siguen abiertos). T-F705 (TalkBack/VoiceOver) y NFR-F11 tienen la misma dependencia |
| **H-13** (no bloquea; revisión 3) | El contrato no dice qué `FieldError.code` usa cada campo, y el servidor usa `invalid_value` para textos vacíos o largos (registro, aceptación, opcionales de `PATCH /tenant`) y para `password` en el login | (a) **Recomendada**: documentarlo en la descripción de cada operación (contrato *patch*). (b) Alinear el servidor a `required`/`too_long`: cambia comportamiento probado | DD-F24 cubre los dos casos; con (b), T-F101 suma filas |
| **H-14** (documental; revisión 3) | `GET /industry-templates` declara `429` en el contrato, pero el código no le aplica limitador | Quitar el `429` del contrato o agregar el cupo | Ninguno: la UI trata el `429` igual en cualquier query |
| **H-15** (coordinación con T-F008; revisión 3) | `cmd/crm/main_test.go` exige `503` en `GET /login`. Con la SPA embebida, el resultado depende de si `web/dist` tiene `index.html` al correr `go test` | T-F008 ajusta el test: `503` sin `index.html`, `200` `text/html` con él | T-F008 |
| **H-16** (**resuelto** el 2026-10-13: el usuario adoptó (b) como enmienda H-16 de la revisión 16, `revision-16-auditoria.md` §3.7; revisión 4) | `POST /auth/email-verification/resend` responde `202` sin enviar cuando se agota el cupo por usuario (DD-46 (3)), igual que el pedido de restablecimiento por email. En el restablecimiento, el `202` uniforme protege contra la enumeración (INV-13). Acá la ruta es autenticada y el email es el de la sesión, así que un `429` no revelaría nada nuevo | (a) Dejarlo así: la UI usa la línea de DD-F30 (diseño hasta el 2026-10-13). (b) **Recomendada; adoptada como enmienda H-16**: `429 rate_limited` con `Retry-After` también en el cupo por usuario (contrato *patch*: el `429` ya está declarado). El usuario sabría cuánto esperar | Aplicado: DD-F30 reemplazada; C-01, S-05 y el aviso W sin la línea de los 20 minutos; `429` del cupo por IP o por usuario con la espera exacta, y dos esperas seguidas si se agotan los dos (§11.1, §12.2, §13.13, DD-F29); T-F101, T-F404, T-F405 y T-F502. El contrato no cambia de versión (v0.5.0) ni de tipos |
| **H-17** (no bloquea; revisión de F0, 2026-10-15) | `web.NewHandler` responde `503` "La interfaz no está compilada" sin llamar a `httpx.SetLogLevel`. No puede: la regla de `depguard` `web-imports-only-stdlib-and-gzhttp` se lo impide. Por eso `Logging` lo escribe como `ERROR`, mientras que el stub anterior (`app.SPAUnavailableHandler`) usaba `WARN`. En el modo "Solo backend" (plan §10.5.1) es el estado esperado y llena el log de `ERROR` | Propuesta para el `backend-architect` (texto en la DD-50 propuesta): un decorador en `spaUnlessAPI` (`internal/app/root.go`) que baja a `WARN` solo el `503` de la SPA. No cambian `web`, su firma, `serve.go` ni `depguard`; es lo que propuso el `backend-developer`. El `backend-architect` eligió el 2026-10-16 una variante sin decorador: `httpx.WithStatusLogLevel`, que `spaUnlessAPI` aplica solo a la SPA (plan DD-50). Aprobado por el usuario el 2026-10-16 (P-F15) | Ninguno en la SPA. T-F011 (la implementa el `backend-developer`); §21 |

Otros puntos menores (los dos **resueltos** al 2026-10-12, revisión 3: el índice de ADR ya muestra ADR-019 *Accepted* y el encabezado de `tasks.md` ya dice que la sección Frontend se actualizó en la segunda revisión):

- El índice `docs/adr/README.md` todavía muestra ADR-019 como "detalles Proposed"; sus detalles son
  `Accepted` desde la revisión 1 (nota fechada en el ADR).
- El encabezado de `tasks.md` (párrafos de revisión del backend) dice que "la sección Frontend no se
  tocó" en la segunda revisión; desde esta revisión 2 sí se actualizó (ver la nota de revisión de
  la sección Frontend).

## 28. Riesgos

| ID | Riesgo | Prob. | Impacto | Mitigación |
|---|---|:---:|:---:|---|
| RF-1 | Versiones del ecosistema (Vite 8, React Router 8, Tailwind v4, shadcn con `Field`, Zod 4 + resolvers) con incompatibilidades puntuales de tipos o de *peer dependencies*. TypeScript queda en 5.9.3 mientras `openapi-typescript` y `typescript-eslint` no acepten ≥ 6; ESLint y `@eslint/js` quedan en 9.39.5 mientras `eslint-plugin-jsx-a11y` 6.10.2 no acepte ESLint ≥ 10 | Media | Bajo | Versiones fijadas en `package-lock.json`, sin `--force` ni `--legacy-peer-deps`; T-F001/T-F002 verifican la combinación (`npm ci` y `npm ls --all` sin conflictos); el test de humo de T-F006 verifica el router en jsdom; la tabla de excepciones de `tasks.md` se revisa en cada actualización de dependencias |
| RF-2 | Tras un deploy, pestañas abiertas piden chunks que ya no existen | Alta | Bajo | `vite:preloadError` → recarga única; `index.html` `no-cache` |
| RF-3 | El usuario (nivel básico en React) se pierde entre librerías | Media | Medio | Pocas abstracciones propias, firmas en este documento, ADR con el porqué |
| RF-4 | La CSP rompe algo que en desarrollo funcionaba (Vite dev no aplica CSP) | Media | Medio | E2E contra el binario falla ante cualquier violación de CSP (NFR-F10) |
| RF-5 | Pérdida de lo cargado por un `401` al enviar | Baja en 001 | Bajo | DD-F5 |
| RF-6 | Deriva entre las reglas del cliente y del servidor (longitudes, CUIT, límites del logo) | Media | Bajo | Esquemas atados al tipo del contrato; tabla de casos de CUIT compartida con T-B701; la constante del logo es el límite exacto del servidor y T-F604 prueba 2 097 152 / 2 097 153 bytes; un `413` en producción lo delata (§12.2) |
| RF-7 | Presupuesto de JS superado | Media | Medio | Chunks por ruta; medición en T-F704 |
| RF-8 | Un celular de gama baja se queda sin memoria al decodificar una foto grande | Media | Medio | Tope de 25 MP y 20 MB antes de decodificar; una sola decodificación; mensaje que propone una captura del logo |
| RF-9 | Diferencias entre navegadores al codificar (tamaño de PNG, orientación EXIF; *(P-F25)* metadatos que agrega el codificador: WebKit de macOS escribe un `APP1`/`Exif`) | Media | Bajo | Escalera que termina bien por debajo del límite; E2E en Chromium y WebKit con fotos reales (T-F706); S-F7, S-F9; *(P-F25)* `withoutJpegMetadata` con una lista cerrada de segmentos (DD-F36), y T-F706 en WebKit de macOS a mano antes de liberar, porque el CI corre WebKit de Linux; S-F17 |
| RF-10 | *(Revisado)* Configuración local de HTTPS incompleta en un equipo (sin `mkcert -install`, sin `make dev-certs` o sin `NODE_EXTRA_CA_CERTS`): aviso de certificado, proxy de Vite caído o sin sesión | Media | Bajo | Mensaje de `vite.config.ts` si faltan los certificados; tabla de diagnóstico de §21.3; README (T-B014, T-F009). El riesgo anterior (sin sesión en Chrome sobre `http://localhost`) quedó cerrado por H-10 |
| RF-11 | Chromium o WebKit de Playwright no confían en la CA de mkcert en CI (S-12) | Media | Medio | Se ve en la primera corrida de T-F701; respaldo `ignoreHTTPSErrors` solo si T-F703 pasa |
| RF-12 | Se filtra la clave de la CA local (`rootCA-key.pem`) de un desarrollador | Baja | Medio | No se comparte ni se copia al repo; `.certs/` ignorado por git; en CI la CA es efímera (R-14 del plan) |
| RF-13 | La prueba en un celular real no se puede hacer por falta de un origen HTTPS accesible (H-12) | Alta hasta tener *staging* | Medio (S-F8 y NFR-F13 sin validar) | H-12: *staging* o reenvío de puertos en Android; se reporta como pendiente sin bloquear F6 |
| RF-14 | *(Revisión 3; cerrado en la revisión 4)* La revisión 16 del backend cambia registro, verificación, invitación o recuperación después de implementar F2, F4 o F5 | — | — | Cerrado: la revisión 16 se aprobó el 2026-10-12 y la Revisión 4 la incorpora antes de implementar esas fases |
| RF-16 | *(Revisión 4; el atraso quedó cerrado el 2026-10-14: la Fase 10 está en `main`)* La Fase 10 del backend se atrasa o cambia un valor (cupos de DD-48, DD-49 o DD-46 (3)) después de implementar F5 | Media | Bajo | Los textos dependen de `Retry-After` y no de los valores (DD-F25, DD-F29). El `403 email_not_verified` está en el contrato v0.5.0 y los tests con MSW no esperan al backend. La prueba independiente de F5 en esos puntos se hace con la Fase 10 en `main` |
| RF-15 | *(Revisión 3)* El selector de zona no muestra la zona guardada porque el navegador usa un alias (S-F11) | Baja | Bajo | DD-F27; T-F602 |
| RF-17 | *(Enmienda de F0)* `npm audit` no analiza alcance: un aviso de producción que no aplica bloquea un PR | Media | Bajo | ADR-027 §6: subir la dependencia, `overrides` o una excepción con vencimiento aprobada por el usuario |
| RF-18 | *(Enmienda de F0)* Un paquete que llega a `dist` queda en `devDependencies` y la pasada de producción no lo ve (ADR-027 I-2) | Baja | Medio | Convención de clasificación en `tasks.md`; revisión de cada PR que toca `package.json`; regla de ESLint como alternativa si pasa una vez |
| RF-19 | *(Revisión del PR #45, ajuste de la implementación de P-F24)* Algo frena siempre la navegación de una salida a `/login`: un bloqueador fuera de las rutas protegidas, o uno que deja de dejar pasar las URL de salida. La salida retomada vuelve a quedar `stalled` en el mismo tick y la pantalla de arranque queda sin salida (o, si el bloqueo se publicara más tarde, reintenta sin fin): rompe INV-F22 | Baja (hoy no alcanzable) | Alto (pantalla trabada hasta recargar) | INV-F18: `useBlocker` solo en `lib/unsavedChanges.ts` (lint), y ese bloqueador deja pasar `isSessionExitRedirect`. Un bloqueador debajo de `RequireSession` se desmonta al empezar la salida, así que frena como mucho el primer intento, que se retoma. Si aparece un bloqueador fuera de las rutas protegidas, volver al arquitecto (alternativa: un tope de reintentos y, al agotarlo, cargar `to` con una navegación completa del documento) |

---

## 29. Matriz de mantenimiento (documentación viva)

La actualización va **en el mismo cambio** que el código.

| Cuando cambies… | También tenés que actualizar… |
|---|---|
| El contrato (`openapi.yaml`) de cualquier spec | `npm run gen:api` (archivos generados en el mismo PR) + §11.1 si cambia un endpoint consumido + la matriz de estados de la pantalla afectada |
| Un `code` de error o `suggested_action` | `api/errorMessages.ts` (no compila sin él) + §12.2 |
| Un `FieldError.code` o una longitud del contrato | §12.3 + esquema Zod del formulario + su test |
| Un cupo de DD-9, o el código de error de campo que usa un endpoint (revisión 3) | §11.1 (tabla de cupos) + §12.3 (variantes) + `api/errorMessages.ts` + el test de la pantalla |
| Un cupo de DD-48 o DD-49, el cupo por usuario del reenvío (DD-46 (3); desde la enmienda H-16 responde `429` con `Retry-After`) o una regla que dependa de `email_verified` (revisión 4) | §11.1 (tabla de cupos y nota de los dos cupos agotados) + §12.2 (`rate_limited` por contexto) + C-01 (§13.13), el aviso W (§13.9) y S-05 (§13.5) si cambia el reenvío + BR-F14 y DD-F28 si cambia qué exige el email confirmado + `api/errorMessages.ts` + T-F101, T-F404, T-F405 y T-F501..T-F504. Si el reenvío volviera a responder `202` sin enviar, vuelve una línea como la de DD-F30 (reemplazada). Si el reenvío a un email ya confirmado deja de responder `202`, se revisa DD-F31 (y T-F404, T-F405, T-F502) |
| Una pantalla o su ruta | §4 inventario + §5 mapa + §6.1 árbol + guards |
| Un *path* de enlace de email | §6.2 + `APP_LINK_*` del backend (plan §10.5, DD-14) + E2E |
| Props de un componente compartido | §15 + sus usos |
| Dónde vive una pieza de estado o una clave de caché | §10 + `api/queryKeys.ts` + invariantes §9.2 |
| Una invalidación | §10.3 + test de la pantalla |
| Un token visual | §19 + `styles/globals.css` + verificación de contraste + INV-F23 (la regla de ESLint y `colorTokens.test.ts`, si cambia qué clases se aceptan) |
| Cabeceras, CSP o reglas del handler de la SPA | `plan.md` §10.7 (fuente) + §21 + ADR-019 (nuevo ADR si cambia la decisión) + test Go de T-F007 |
| Los límites del logo en el servidor (DD-11, DD-31) o su política de caché (DD-23) | §11.1 + §13.11.1 (constantes y escalera) + `features/tenant/logo/limits.ts` + T-F604/T-F706 |
| Lo que escribe el codificador JPEG de un navegador (una versión nueva de Safari o Chrome, otro navegador de NFR-F02) o qué segmentos deja `withoutJpegMetadata` | DD-F36 + INV-F13 + `features/tenant/logo/jpegMetadata.ts` y su tabla de T-F707 + el segmento de WebKit de `src/test/imageBytes.ts` si cambia el modelo + T-F706 en WebKit de macOS (a mano) + S-F17 |
| El HTTPS local, los puertos o `APP_BASE_URL` de desarrollo (plan DD-24, §10.5.1) | §21.3 + `vite.config.ts` + `playwright.config.ts` + job de E2E + README (sección de desarrollo) + T-F006/T-F701 |
| El service worker o el manifest | §20 + ADR-020 + T-F703 |
| Una decisión de ADR-015..023 | ADR nuevo que la reemplace o nota fechada si es una aclaración (nunca reescribir uno aceptado) |
| Cómo se construye o corre el frontend | README (sección de desarrollo) + §21.3 + comandos de `tasks.md` |
| Una versión mayor de una librería con ADR (p. ej. React Router 8), o una versión fijada por debajo de su última estable (hoy, TypeScript 5.9.3) | Nota fechada en su ADR + §0 + RF-1 + tabla de excepciones de `tasks.md` (Frontend, convenciones) + las tareas afectadas + `package-lock.json` en el mismo PR |
| Una dependencia npm (agregarla, subirla, quitarla o moverla entre `dependencies` y `devDependencies`) | Clasificación de ADR-027 §2 + `make web-vuln` en verde + tabla de versiones de `tasks.md` si queda por debajo de la última estable o lleva `overrides` + `docs/seguridad/vulnerabilidades-aceptadas.md` si cambia una excepción |
| Un formulario que pide confirmación al salir, o una URL de salida de sesión | `useUnsavedChangesGuard` (nunca `useBlocker` directo) + `lib/sessionExpiredRedirect.ts` (`sessionExitPath`, `isSessionExitRedirect`) + INV-F18 + DD-F32 + DD-F35 + el aviso antes de cerrar sesión (§13.8), si la pantalla nueva se alcanza con el menú del shell + el test de la pantalla (las filas de T-F602 y los casos de cerrar sesión de T-F707 como modelo) |
| Un mensaje que aparece sin mover el foco (resultado de una acción, aviso, progreso) | `LiveRegion` montada con su contenedor (INV-F19) + la fila "la región existe vacía antes y es el mismo nodo después" en el test de la pantalla + checklist de T-F705 |
| Una marca de `sessionStorage` | §10.1 + NFR-F09 (clave fija, valor booleano, sin datos de la sesión) + INV-F03 si depende de la sesión + T-F703 |
| Las zonas argentinas de IANA (una zona nueva fuera de `America/Argentina/`, o un enlace argentino nuevo en `backward`) | `ARGENTINA_LEGACY_ZONES` (nombre anterior → zona actual) en `features/tenant/timezones.ts` + DD-F27 + T-F602 |
| Lo que usa la reconciliación del logo (los campos de `Tenant`, el `ETag` de `/tenant/logo`, que el servidor guarde los bytes tal cual) | DD-F26 + §11.1 + §13.11 + §14.4 + `useUploadLogo` + T-F603 |
| Una mutación nueva que escribe `['tenant']`, o cómo escriben la caché las tres actuales | `TENANT_CHANGES_SCOPE` + `cancelQueries` antes de `setQueryData` (DD-F33) + INV-F20 + §10.3 + §15.4 + T-F602/T-F603 |
| La versión de TanStack Query | DD-F34 (que `refetch` con `cancelRefetch: false` se una a un `GET /me` en curso; lo fija la fila "un `GET /me` en curso al navegar" de `routeGuards.test.tsx`) + S-F15 (la cola por `scope`, `clear()` y qué restaura el `revert` de `cancelQueries` antes y después de un `setQueryData`: se relee `query.ts`, porque ninguna prueba de comportamiento distingue el orden de DD-F33) + DD-F33 e INV-F20 si cambia lo que restaura + las filas de la cola de T-F602 y T-F603 |
| Cómo se cierra sesión (`useLogout`, `useLogoutRequest`, la navegación al login o lo que el shell lee mientras tanto) | §13.8 (estados de "Cerrar sesión" y el aviso con cambios sin guardar) + el `enabled` de `useTenant` en §15.4 + §6.4.2 y DD-F35 (el logout sale por `exitSession`) + `logout.test.tsx`, `logoutMenuRace.test.tsx` y los casos de cerrar sesión de `CompanyUnsavedChanges.test.tsx` |
| Cómo se pierde o se cierra una sesión (una `reason` nueva, quién llama a `exitSession`, cuándo termina una salida, qué muestra `RequireSession`) | §6.4.2 + DD-F35 + INV-F22 + §12.4 + `lib/sessionExit.ts` y `sessionExitPath` en §15.4 + la zona C de S-02 (§13.2) si cambia un aviso + "leaving the session" de `routeGuards.test.tsx` + S-F16 si se actualiza React Router (que publique `idle` al terminar o interrumpir una navegación) + RF-19 si aparece otro bloqueador de navegación + INV-F22 si otro componente necesita `useSessionLifecycle` |
| El guard de permiso o cómo relee la sesión (qué es una entrada, `cancelRefetch`, el indicador, la pantalla de error) | §6.4 y §6.4.1 + DD-F34 + INV-F21 + §14.5 + `usePermissionCheck` en §15.4 + `routeGuards.test.tsx` + el `toHaveBeenCalledOnce` de `/me` en `UsersPage.test.tsx` (pérdida del permiso sin entrada nueva) + la fila de la desactivación de T-F702 |

## 30. Fuentes consultadas

- Tailwind CSS v4, navegadores soportados: <https://tailwindcss.com/docs/compatibility>
- Vite 8 (Rolldown) y `build.target` por defecto: <https://vite.dev/blog/announcing-vite8>, <https://vite.dev/config/build-options>
- Vite, manejo de errores de carga (`vite:preloadError`): <https://vite.dev/guide/build#load-error-handling>
- React Router, modos (declarativo, data, framework): <https://reactrouter.com/start/modes>
- React Router 8: guía de actualización desde v7, changelog (v8.0.0 a v8.4.0) y `RouterProvider` de `react-router/dom`: <https://reactrouter.com/upgrading/v7>, <https://reactrouter.com/changelog>, <https://reactrouter.com/api/data-routers/RouterProvider>
- *Peer dependencies* y `engines` (registro de npm, 2026-10-15): `react-router` 8.4.0 (`react`/`react-dom` ≥ 19.2.7, Node ≥ 22.22.0, ESM), `openapi-typescript` 7.13.0 (`typescript ^5.x`), `typescript-eslint` 8.71.2 (`typescript >=4.8.4 <6.1.0`): <https://registry.npmjs.org/react-router/latest>, <https://registry.npmjs.org/openapi-typescript/latest>, <https://registry.npmjs.org/typescript-eslint/latest>
- shadcn/ui, formularios con `Field` + React Hook Form: <https://ui.shadcn.com/docs/forms/react-hook-form>
- `@hookform/resolvers` con Zod 4 (desde 5.1.0): <https://github.com/react-hook-form/resolvers/releases>
- openapi-typescript con `redocly.yaml` (varias APIs): <https://openapi-ts.dev/cli>
- Redocly `bundle` y `join`: <https://redocly.com/docs/cli/commands/bundle>, <https://redocly.com/docs/cli/commands/join>
- Criterios de instalación de Chrome: <https://developer.chrome.com/blog/update-install-criteria>
- `Intl.NumberFormat` con strings como decimales exactos: <https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/NumberFormat/format>
- Cookies `Secure` y con prefijo en `http://localhost` por navegador (H-10): <https://github.com/httpwg/http-extensions/issues/2605>, <https://issues.chromium.org/issues/40202941>, <https://bugzilla.mozilla.org/show_bug.cgi?id=1618113>
- mkcert (almacenes de confianza soportados, `certutil` en Linux, Firefox solo en macOS y Linux, `NODE_EXTRA_CA_CERTS` para Node, CA en iOS y Android, advertencia sobre `rootCA-key.pem`): <https://github.com/FiloSottile/mkcert>
- Chrome DevTools, reenvío de puertos a un Android para abrir un servidor local (H-12): <https://developer.chrome.com/docs/devtools/remote-debugging/local-server>
- `npm audit` (umbral, `--omit`, necesita el lockfile; sin exclusión por id): <https://docs.npmjs.com/cli/v11/commands/npm-audit>
- Aviso GHSA-vfj7-8cjw-p6xm (`braces` ≤ 3.0.3; sin versión corregida al 2026-10-15): <https://github.com/advisories/GHSA-vfj7-8cjw-p6xm>
- React Router 8.4.0, `useBlocker` (función con `currentLocation`, `nextLocation` e `historyAction`; no cubre recargas): <https://reactrouter.com/api/hooks/useBlocker>
- OSV-Scanner, configuración (`ignoreUntil`, grupo `dev`), alternativa de ADR-027: <https://google.github.io/osv-scanner/configuration/>
- `createImageBitmap` y `imageOrientation: 'from-image'` (soporte: Chrome 112, Firefox 111, Safari 16): <https://developer.mozilla.org/en-US/docs/Web/API/Window/createImageBitmap>, <https://caniuse.com/mdn-api_createimagebitmap_options_imageorientation_parameter_from-image>, <https://html.spec.whatwg.org/multipage/imagebitmap-and-animations.html>
