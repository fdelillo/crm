# Tasks: Empresas, usuarios y roles

**Spec**: [`spec.md`](spec.md) · **Plan**: [`plan.md`](plan.md) · **Modelo**: [`data-model.md`](data-model.md)
· **Contrato**: [`contracts/openapi.yaml`](contracts/openapi.yaml)
**Revisión 2026-09-27**: incorporadas P-2 a P-5 (tareas afectadas: T-B002, T-B201, T-B303, T-B305,
T-B307, T-B402, T-B501, T-B506, T-B604, T-B606, T-B903).
**Revisión 2026-09-29**: incorporados los hallazgos H-1 a H-9 del frontend (plan §18) en la
sección Backend (tareas afectadas: T-B002, T-B004, T-B005, T-B011, T-B203, T-B204, T-B213,
T-B303, T-B305, T-B601, T-B603, T-B605, T-B606, T-B702, T-B703, T-B705, T-B801, T-B901, T-B903).
La sección Frontend se revisó aparte (ver su nota de revisión).
**Segunda revisión 2026-09-29**: hallazgos H-10 (HTTPS local con mkcert) y H-11 (límite exacto del
logo) en la sección Backend (plan §18; tareas afectadas: T-B002, T-B004, T-B005, T-B013, T-B014
nueva, T-B203, T-B213, T-B305, T-B404, T-B703, T-B705, T-B706). La sección Frontend se actualizó en la misma ronda (ver su nota de revisión).
**Tercera revisión 2026-09-30**: decisiones previas a la Fase 2 aprobadas por el usuario (plan §18,
tercera tanda): código `method_not_allowed` (contrato v0.4.0), IP del cliente detrás de proxies
(DD-32, INV-25), cancelaciones (`db.ErrCanceled`), serialización de registros por el lock de
`GRANT crm_tenant` (DD-33, INV-26), rutas exactas de las queries de sistema y FK de
`sessions`/`user_tokens` alineadas en `data-model.md`. Tareas afectadas de la sección Backend:
T-B002, T-B004, T-B005, T-B011, T-B105, T-B106, T-B112, T-B203, T-B204, T-B211, T-B217, T-B218,
T-B219 y T-B220 (nuevas), T-B303, T-B304, T-B305, T-B901, T-B902, T-B903, T-B905, T-B906, T-B907,
T-B908. La sección Frontend no se tocó en esta revisión (lo que le pide el backend está en
"Coordinación con la sección Frontend").
**Cuarta revisión 2026-09-30**: primer `SET ROLE` a una empresa recién aprovisionada desde otra
conexión (`42501` en PostgreSQL 18.6): lectura de catálogo previa y un único reintento en
`InTenantTx` (plan DD-34, INV-27, R-17; research R-28). Tareas afectadas: T-B103 y T-B104 (y
menciones en T-B903 y T-B905). La sección Frontend no cambia: el contrato no cambia.
**Quinta revisión 2026-10-01** (**Accepted** por el usuario): decisiones de la
revisión del PR fdelillo/crm#8 (plan §18, quinta tanda): clasificación de fallos de entrega,
`last_error` saneado, presupuesto del envío y aislamiento de fallos por mensaje (ADR-024, DD-35,
INV-28 a INV-31); imagen de MinIO (DD-36). Tareas afectadas: T-B112, T-B211, T-B212, T-B213,
T-B214, T-B215, T-B216 (Fase 2, en el PR abierto) y T-B903, T-B908, T-B909 (Fase 9). La sección
Frontend no cambia: el contrato no cambia.
**Sexta revisión 2026-10-01** (*Accepted*): tercera revisión del PR fdelillo/crm#8 (plan §18, sexta
tanda): credenciales en `audit_log.data` (DD-37, INV-32), `user_agent` acotado (DD-38, INV-33),
`last_error` según ADR-025 (INV-30), `RequestID` antes de `ClientIP` (DD-22, DD-32), texto de DD-35.
Tareas afectadas: T-B203, T-B204, T-B209, T-B210, T-B211, T-B212, T-B213, T-B214, T-B219 (Fase 2,
en el PR abierto) y T-B303, T-B304 (Fase 3). La sección Frontend no cambia: el contrato no cambia.
**Séptima revisión 2026-10-02** (*Accepted*, aprobada por el usuario el 2026-10-02): pendientes
antes de la Fase 3 (plan §18, séptima tanda): credencial incrustada en un texto de
`audit_log.data` y `data` exacto del catálogo (DD-37 (4) y (5), INV-32), texto de DD-38 sobre
`U+FFFD` alineado con el código (sin cambio de comportamiento), validador del contrato para los
tests HTTP (T-B311 y T-B312 nuevas; cierra el hueco diferido de T-B201/T-B004; nota 2026-10-02 en
ADR-014), el ajuste de DD-36 que quedó sin aplicar en la Fase 2 (obligatorio al comienzo de la
Fase 3, decisión del usuario) y el contrato **v0.4.1** (`413 payload_too_large` declarado en toda
operación con body JSON, decisión del usuario). Tareas afectadas: T-B004, T-B201, T-B209, T-B210,
T-B215, T-B216 (ajustes al comienzo de la Fase 3) y T-B301, T-B302, T-B303, T-B304, T-B305,
T-B309, T-B311, T-B312 (Fase 3). La sección Frontend no cambia: el contrato 0.4.1 no agrega valores
a ningún enum (ver "Coordinación con la sección Frontend").
**Octava revisión 2026-10-04** (*Accepted*, aprobada por el usuario el 2026-10-04): revisión posterior a la Fase 5 (plan §18, octava
tanda): tiempo de respuesta del pedido de reset aceptado como riesgo residual (DD-39, INV-13
precisado, R-7) y código muerto en `issueToken`. Tareas afectadas: T-B501, T-B503, T-B506 (Fase 5,
ajustes antes de la Fase 6). La sección Frontend no cambia: el contrato no cambia.
**Corrección 2026-10-05** (revisión del PR #12; plan §18, al final de la octava tanda): DD-9, DD-39 y R-7 corregidos en su descripción (cada cupo es ráfaga + reposición, no un máximo por hora; el pedido de reset tiene tres caminos, no dos). La decisión de DD-39 no cambia; T-B501 precisa el caso del 4.º pedido. El cupo por IP compartido entre pedido y confirmación (reset) y entre `confirm` y `resend` (verificación) queda registrado como deliberado. Contrato **v0.4.2**: solo el texto del rate limit de signup (*patch*; el frontend no cambia). Sin cambio de código.
**Novena revisión 2026-10-05** (*Accepted*, aprobada por el usuario el 2026-10-05): locks de la empresa y del usuario en la Fase 6 (plan §18, novena tanda). La query de INV-10 y el lock del usuario pasan de `FOR UPDATE` a `FOR NO KEY UPDATE`, porque `FOR UPDATE` choca con el `FOR KEY SHARE` con que PostgreSQL verifica las FK y producía deadlocks con el reset, el login y el cierre de sesión (el de la empresa, confirmado en CI; DD-40, INV-10). La sesión de un login concurrente con la desactivación queda como riesgo aceptado (DD-41, INV-11). También: regresión que reemplaza al test diagnóstico (T-B604), fila de reinvitaciones concurrentes de T-B601 corregida, orden de escritura de la fila de `tenants` en la Fase 7 (T-B704) y caso de limpieza de T-B606 diferido a T-B901. Tareas afectadas: T-B503 (Fase 5, ajuste de `GetTokenFlowUser` dentro del PR de la Fase 6), T-B601, T-B604, T-B605, T-B606 (Fase 6, en curso), T-B704 (Fase 7), T-B901 (Fase 9). La sección Frontend no cambia: el contrato no cambia.
**Décima revisión 2026-10-06** (*Accepted*, aprobada por el usuario el 2026-10-06): revisión del PR fdelillo/crm#15 (Fase 7; plan §18, décima tanda): `COMMIT` de resultado incierto al subir el logo y lectura con el objeto ausente (DD-42, INV-17 precisada), `LockTenant` en `PATCH /tenant` y en el logo con sus tests de concurrencia (DD-40 corregida, INV-34 nueva), semántica de `PATCH /tenant` y `Local` en el registro (DD-43, DD-27), defensas sin test de la subida y bucket de desarrollo. Tareas afectadas: T-B303 (Fase 3), T-B604 (Fase 6, regla R0), T-B701 a T-B706 y T-B707 nueva (Fase 7). Contrato **v0.4.3** (*patch*: solo descripciones). La sección Frontend no cambia.
**Undécima revisión 2026-10-07** (*Accepted*): revisión del PR fdelillo/crm#16 (Fase 8; plan §18, undécima tanda): precisa lo que T-B801 a T-B803 verifican (cabeceras del `404` de un id ajeno, lecturas del operador, centinelas en cuerpo y cabeceras, sesiones sin revocar de los desactivados, aplazamiento como `crm_worker`, router de `crm serve`, conteo real). Tareas afectadas: fixture común, T-B801, T-B802, T-B803 y checkpoint de la Fase 8. La sección Frontend no cambia: el contrato no cambia. (Línea agregada en la duodécima revisión.)
**Duodécima revisión 2026-10-08** (*Accepted*, aprobada por el usuario el 2026-10-08): pendientes de la revisión de cierre del PR fdelillo/crm#16, aplicados en el paso 0 de la Fase 9 (plan §18, duodécima tanda): guard del router de `crm serve` con `go/types` que cubre también el servidor de métricas, armado por `internal/app` (`app.NewMetricsServer`); centinelas cortos y conteo por tipo en T-B801. Cierres para la Fase 9: `/readyz` lee la versión de la base con `SELECT (version_id)` concedido solo a `crm_auth` (migración `00009`), las métricas que leen la base se muestrean cada 60 s y el inventario de roles suma `tenant_roles_missing` y `tenants_total`. Tareas afectadas: T-B801 (Fase 8) y T-B903, T-B904, T-B908 (Fase 9). La sección Frontend no cambia: el contrato no cambia.
**Decimotercera revisión 2026-10-08** (*Accepted*, aprobada por el usuario el 2026-10-08): detención en T-B905 y pendientes de la revisión de código del PR fdelillo/crm#17 (plan §18, decimotercera tanda; [`revision-13-t-b905.md`](revision-13-t-b905.md)). Target de §13 redefinido (retención sin contención y ráfaga), DD-33 R-e, re-medición T-B910 con reglas de decisión, reglas (4) y (5) del guard de `crm serve` y tests de `runServe` (T-B911). Tareas afectadas: T-B801 (Fase 8, en la rama de la Fase 9), T-B905, T-B910 y T-B911 (nuevas), y la prueba independiente y el checkpoint de la Fase 9. La sección Frontend no cambia: el contrato no cambia.
**Decimocuarta revisión 2026-10-08** (*Accepted*, aprobada por el usuario el 2026-10-08): resultado de T-B910 registrado (plan §18, decimocuarta tanda; [`revision-14-t-b910.md`](revision-14-t-b910.md)). Se mantiene ADR-005, y la condición de salida a producción está cumplida. En lugar de repetir T-B910 con 20.000 roles, rigen el techo de ADR-005 (plan DD-33 R-f) y los disparadores sobre `tenant_roles_total` (plan §12.4). Tareas afectadas: T-B910 (resultado y autocontrol del tracer) y la condición de salida a producción. Parte B (revisión de código del PR fdelillo/crm#17, *Accepted*, aprobada por el usuario el 2026-10-08): T-B801 (regla (4) ampliada, regla (6) nueva, mutaciones (j) a (q)), T-B903 y la fila 3 del paso 0 de la Fase 9 (mutaciones ratificadas). Sin tareas nuevas ni cambios de código de producción: la parte B cambia el guard y el tracer, que son código de test. La sección Frontend no cambia: el contrato no cambia.
**Decimoquinta revisión 2026-10-10** (*Accepted*, aprobada por el usuario el 2026-10-10): pendientes no bloqueantes de la revisión final de código del PR fdelillo/crm#17 (Fase 9, mergeado en `main` en `b945373`; plan §18, decimoquinta tanda), en un PR solo de tests y texto. T-B801: la regla (4) prohíbe declarar parámetros de tipo en `cmd/crm` (mutaciones (r) a (t)), y se corrige su frase sobre "otro tipo", que era falsa con genéricos. T-B911: control positivo de la sonda de `pg_stat_activity`. T-B910: casos sintéticos del autocontrol del tracer. Textos: §B-5 de `revision-14-t-b910.md`, fila 4 de la entrada de la decimocuarta parte B y fecha de la entrada de la Fase 9. Sin tareas nuevas ni cambios de código de producción. La sección Frontend no cambia: el contrato no cambia.
**Decimosexta revisión 2026-10-12** (*Accepted*, aprobada por el usuario el 2026-10-12): auditoría de seguridad de `b945373` (plan §18, decimosexta tanda; [`revision-16-auditoria.md`](revision-16-auditoria.md)). Fase 10 nueva (T-B1001 a T-B1010): revalidación del actor bajo el lock de la empresa (DD-44), cupo del hasher antes de la conexión (DD-45), cupos de invitación (DD-48), cupo global de registros (DD-49) e invitar con email verificado (DD-46, opción B). Cambia un test existente (`TestRoleChangesAndLastAdmin`), y se adaptan los hashers instrumentados de T-B503 y T-B604. Contrato **v0.5.0**: ver "Coordinación con la sección Frontend".
**Decimoséptima revisión 2026-10-14** (*Accepted* (aprobada por el usuario el 2026-10-14)): vulnerabilidades conocidas en dependencias Go (plan §18, decimoséptima tanda; ADR-026), la unidad bloqueada de la auditoría de `b945373`. Fase 11 nueva (T-B1101): `make vuln` y el workflow `vulncheck`. No cambia código de producción ni el contrato. La sección Frontend recibe una fila de coordinación para T-F009 (npm).
**Decimoctava revisión 2026-10-16** (*Accepted*, aprobada por el usuario el 2026-10-16, `ui.md` P-F15): nivel de log del `503` de la SPA (plan DD-50; T-F011, en la sección Frontend, la implementa `backend-developer`) y qué error devuelve `runServe` con dos fallas (T-B911, solo texto). (Línea agregada en la decimonovena revisión.)
**Decimonovena revisión 2026-10-16** (*Accepted*, P-6 aprobada por el usuario el 2026-10-16): `tenant_id` y `user_id` en la línea de request (plan §18, decimonovena tanda; revisión del PR #34; INV-38). Tarea nueva T-B912, al final de la Fase 9, que implementa `backend-developer`. No cambia el contrato ni la sección Frontend.

---

## Backend

Autor: `backend-architect`. Implementa: `backend-developer`, **una fase por invocación**.

### Estado de la implementación (2026-10-12)

- **Fase 0**: implementada y mergeada (PR fdelillo/crm#6).
- **Fase 1**: implementada y mergeada.
- La tercera y la cuarta revisión tocan tareas ya implementadas. Se aplican como ajustes en la rama
  de la Fase 1 (si sigue abierta) o como primer cambio de la Fase 2, **antes** de T-B201, con
  `make check` en verde:

  | Tarea ya implementada | Fase | Ajuste |
  |---|---|---|
  | T-B002 / T-B003 | 0 | Variable `TRUSTED_PROXIES` (DD-32): filas nuevas de la tabla; `Config.TrustedProxies []netip.Prefix`; `.env.example` la documenta vacía, con un comentario que remite a plan §10.5 |
  | T-B004 / T-B005 | 0 | `405` de la API con `code: method_not_allowed` (antes `malformed_request`). El cálculo de `Allow` con `Match` ya está en `internal/app/root.go` y no cambia; log de arranque con `trusted_proxies` |
  | T-B011 | 0 | Regla nueva: las cabeceras de IP solo se leen en `internal/platform/httpx` (INV-25) |
  | T-B103 / T-B104 | 1 | (Cuarta revisión, DD-34) La lectura de catálogo antes del `SET LOCAL ROLE` ya está aplicada (commit e3d990b, con el test de reproducción); falta el reintento único en `InTenantTx` (lo está implementando el `backend-developer`) y los casos nuevos de T-B103 |
  | T-B105 / T-B106 | 1 | `db.ErrCanceled` y `55P03` → `db.ErrUnavailable`, con el orden de clasificación de plan §9.2 |
  | T-B112 | 1 | Lista exacta de las cuatro rutas de plan §4.4: `queryrules.DefaultExceptions` suma `internal/identity/store/cleanup.sql` y `internal/tenant/store/provisioning.sql` a las dos que ya tiene |

- **Fase 2**: implementada en `feat/001-backend-phase-2` (PR fdelillo/crm#8) y **mergeada** en
  `main` (2ff34be, 2026-10-02). La quinta y la sexta revisión se aplicaron en esa rama, **salvo** el
  ajuste de T-B215/T-B216 (DD-36): ver la tabla de la Fase 3. Las dos tablas siguientes quedan como
  historia de lo que se pidió en esa rama:

  | Tarea | Ajuste |
  |---|---|
  | T-B112 (Fase 1) | `queryrules.DefaultExceptions` lista `DeferMessage` en `internal/platform/outbox/store/worker.sql`, con el motivo "crm_worker: aplazar un mensaje pendiente cuya fase de empresa falló (ADR-024 §6)" |
  | T-B211 / T-B212 | Casos nuevos de T-B211 (marcados "Quinta revisión"); `DeliveryError` reemplaza a `PermanentError`; aislamiento por mensaje; contextos y presupuesto; `Enqueue` con el reloj inyectable |
  | T-B213 / T-B214 | Casos nuevos de T-B213 (servidor SMTP falso); adaptador con `WithTimeout(5 s)`, `WithoutRset()` e `IsDelivered()`; el handler de plantillas devuelve `DeliveryError{bug, compose}` |
  | T-B215 / T-B216 | Imagen de MinIO de DD-36 y paquete `internal/testsupport/containers` con su test contra `compose.yaml` |
  | T-B201 (pendiente) / T-B004 | La validación de las respuestas contra `Problem`/`ValidationProblem` del contrato con `libopenapi-validator` (ya elegido, ADR-012:38, ADR-014:22) no se implementó: el hueco viene de T-B004 (Fase 0). Se difiere al inicio de la Fase 3, donde T-B305 ya la exige ("contrato validado en cada respuesta"). Mientras tanto, `TestProblemCodesMatchContract` (`internal/platform/httpx`) es un control provisorio y más barato: compara el conjunto de claves de `problems` contra el enum `ErrorCode` del contrato, como `authz_test.go` ya hace con `Permission` |
  | T-B903 / T-B908 / T-B909 (Fase 9) | Métricas `outbox_delivery_errors_total{cause}` y `outbox_deferred_total`; envío que termina bien durante el apagado queda `sent`; timeout de apagado ≥ 25 s |

  **Sexta revisión (2026-10-01, *Accepted*)**, tercera revisión del PR (HEAD 31fb773). Se aplica en
  la misma rama una vez aprobada; los casos marcados "Sexta revisión" se escriben primero y deben
  fallar por la razón indicada en cada tarea:

  | Tarea | Ajuste |
  |---|---|
  | T-B209 / T-B210 | Política de credenciales de DD-37 (centinelas `ErrSecretInData`, `ErrUnsupportedData`, `ErrTxRequired`); `user_agent` con `httpx.NormalizeUserAgent` (DD-38) |
  | T-B203 / T-B204 / T-B219 | `RequestID` antes de `ClientIP`; el aviso `bad_forwarded_for` lleva `request_id` (DD-32) |
  | T-B211 / T-B212 | `LastError()`: sin texto del proveedor en la fase `data`; redacción de `://` y de secuencias de 20 o más caracteres (ADR-025 §1–§2) |
  | T-B213 / T-B214 | Código extendido leído del texto en todas las fases, con control de clase (ADR-025 §3); caso de *deadline* de DD-35; comentario de `Mailer.Send` |
  | T-B303 / T-B304 (Fase 3) | `CreateSession` normaliza `user_agent` (DD-38): se hace al implementar la Fase 3, no en este PR |

- **Fase 4** (2026-10-03): implementación de T-B401 a T-B405 en `feat/001-backend-phase-4`, desde el merge del PR #9. Login con bloqueo por HMAC del email, auditoría, rehash y sesión; logout idempotente; pruebas unitarias, de integración y HTTP con contrato. `make lint` y `make test` locales en verde; `make check` en CI en verde (Docker no está disponible en el equipo local). **Mergeada** en `main` con el PR fdelillo/crm#10 (f379160).

- **Fase 3** (2026-10-03): implementada en `feat/001-backend-phase-3`, creada desde `main`
  (2ff34be). **Séptima revisión (*Accepted*, aprobada por el usuario el 2026-10-02)**: antes de
  T-B301, en este orden y con `make check` en verde después de cada paso, se aplican estos ajustes.
  **Los cuatro son obligatorios.** Los casos marcados "Séptima revisión" se escriben primero; cada
  tarea dice si deben fallar (Red) o si caracterizan el comportamiento actual. El contrato ya está
  en **v0.4.1** (lo cambió esta revisión; no hay paso de código para eso): sus casos de `413` están
  en T-B201, T-B305 y T-B311.

  | Orden | Tarea | Ajuste |
  |---|---|---|
  | 1 | T-B209 / T-B210 (Fase 2) | DD-37 (4): una clave de credencial seguida de `=` o `:`, o una secuencia de 43 caracteres base64url, **dentro** de un texto (casos "Séptima revisión", fallan hoy); texto de DD-38 sobre `U+FFFD` alineado con el código (los casos nuevos de `NormalizeUserAgent` pasan sin cambios) |
  | 2 | T-B311 / T-B312 (nuevas, Fase 3) | Validador del contrato `internal/testsupport/contract` con `libopenapi-validator`: cierra el hueco diferido de T-B201/T-B004 (fila de la tabla de la Fase 2) |
  | 3 | T-B201 / T-B004 (Fases 2 y 0) | Sus casos de problem+json validan con `contract` (detalle en T-B312), incluido el `413` de un body JSON de más de 65 536 bytes. `TestProblemCodesMatchContract` se mantiene |
  | 4 | T-B215 / T-B216 (Fase 2; ajuste de la quinta revisión que no se aplicó; **obligatorio**, decisión del usuario del 2026-10-02) | Hoy en `main`: `compose.yaml` usa `quay.io/minio/minio:latest` (no se descarga sin login desde el 2026-09-24/25, DD-36), `internal/platform/objectstore/objectstore_integration_test.go` usa `bitnamilegacy/minio@sha256:…` (que T-B215 prohíbe) y no existe `internal/testsupport/containers`. Primero se escriben los casos de T-B215 marcados "Quinta revisión" (fallan hoy). Después: **(a) `compose.yaml`**: el servicio `minio` usa `ghcr.io/coollabsio/minio:RELEASE.2025-10-15T17-29-55Z@sha256:<digest>`, con el digest del **índice multiplataforma** de ese tag (`docker buildx imagetools inspect`); mantiene `command: server /data --console-address ":9001"` y pierde el comentario sobre `quay.io`. **(b) Test de S3** (T-B215): usa `containers.MinIO` en lugar de `bitnamilegacy/…`; ningún archivo del repo fuera de la documentación nombra `quay.io/minio`, `minio/minio:` ni `bitnamilegacy/`. **(c) `internal/testsupport/containers`**: constantes `Postgres` (`postgres:18`), `Mailpit` (`axllent/mailpit:v1.27`) y `MinIO` (la referencia de (a)); las usan `pgtest`, los dos tests que levantan Mailpit (`internal/identity/emails/emails_integration_test.go` e `internal/app/phase2_independent_integration_test.go`) y el de S3; su test unitario verifica que los `image:` de `postgres`, `mailpit` y `minio` en `compose.yaml` son exactamente esas constantes. Si el tag no se descarga sin login, no se elige otra imagen por cuenta propia: respaldo de DD-36 (`cgr.dev/chainguard/minio` por digest) y aviso al arquitecto. **Verificación**: `docker compose up -d` con **todos** los servicios, sin login a ningún registro, y `make check` en verde |

  La implementación de T-B301 a T-B312 pasó `make check`. El checkpoint independiente usó el
  binario real con PostgreSQL, Mailpit y MinIO levantados: `curl` devolvió `201`, el correo de
  verificación apareció en Mailpit y el registro repetido devolvió `409`. PostgreSQL se publicó
  temporalmente en `127.0.0.1:15432` porque el puerto 5432 del host ya estaba ocupado; no se
  modificó `compose.yaml` por este conflicto local.

- **Fase 5** (2026-10-04): T-B501 a T-B507 implementadas en `feat/001-backend-phase-5` y
  **mergeadas** en `main` con el PR fdelillo/crm#11 (fa22314). `make check` en CI en verde. Revisada
  con Codex: el orden de locks entre el login y la confirmación de reset (`throttle → user → token`)
  se corrigió en el mismo PR (`TestConcurrentLoginAndPasswordResetUseSameLockOrder`). Las Fases 3 y 4
  también están en `main`. **Checkpoint verificado el 2026-10-04** en `fix/001-phase-5-followups`
  (ver "Ajustes posteriores a la Fase 5" y el resultado más abajo): `make check` en verde y la
  prueba independiente (a) a (h) ejecutada con el binario real contra `docker compose`.

  **Ajustes posteriores a la Fase 5 (octava revisión, 2026-10-04, *Accepted*)**. Se aplican en
  `fix/001-phase-5-followups` (creada desde `main` en fa22314), antes de la Fase 6, en este orden y
  con `make check` en verde después de cada paso:

  | Orden | Tarea | Ajuste |
  |---|---|---|
  | 1 | T-B503 (refactor; sin Red) | En `issueToken` (`internal/identity/token_flows.go`) se borran la variable `template` y el `if purpose == "invitation"`, y `outbox.Message.Template` recibe `purpose`. **No hay test que deba fallar**: no cambia el comportamiento. La red de seguridad ya existe; correrla **antes** de tocar el código para confirmar que está en verde. En `internal/identity/token_flows_integration_test.go`, `deliveredToken` busca el mensaje por plantilla en `TestPasswordResetLifecycle` (`password_reset`), `TestPasswordResetInvitedAndUnknown` (`invitation`, reemisión de DD-20) y `TestEmailVerificationLifecycle` (`email_verification`). Si alguno deja de encontrar su mensaje después del cambio, el refactor rompió algo. **Refactor**: nada más en esa función |
  | 2 | T-B501 / T-B503 / T-B506 (DD-39; sin cambio de comportamiento) | El tiempo de respuesta **no** se iguala (DD-39): no se agrega piso de tiempo, ni procesamiento fuera del request, ni un test de tiempos (sería frágil y fijaría algo que la decisión no promete). Único cambio: el comentario de `RequestPasswordReset` dice qué es uniforme y qué no. Uniforme: el resultado `nil`, y el `202` sin cuerpo del handler en todos los estados (INV-13). No uniforme: el trabajo y el tiempo, que dependen del estado de la cuenta (riesgo aceptado, DD-39). **Tests**: `TestPasswordResetInvitedAndUnknown` y `TestPasswordResetEmailRateLimit` (T-B501) y `TestRecoveryHTTPContractAndUniformResponses` (T-B506) no cambian y siguen en verde. DD-39 aprobada por el usuario el 2026-10-04 |
  | 3 | Checkpoint de la Fase 5 (**verificado 2026-10-04**, resultado abajo) | `make check` en verde y la **prueba independiente** con el binario real y `docker compose up -d` (PostgreSQL, Mailpit, MinIO): (a) registrar una empresa; (b) `POST /api/v1/auth/password-reset` con su email → `202` sin cuerpo; (c) el email con el enlace aparece en Mailpit; (d) `POST /api/v1/auth/password-reset/confirm` con el token del fragmento `#token=` y una contraseña nueva → `204`; (e) la cookie de la sesión del registro da `401` en `GET /api/v1/me`; (f) login con la contraseña nueva → `200`, con la anterior → `401`; (g) registrar otra empresa y llevar a su administrador a `invited` con `psql` en el contenedor (solo para esta prueba, respetando `users_active_complete_chk`; hasta la Fase 6 no hay endpoint de invitación) y pedir reset → llega a Mailpit un email de **invitación** nuevo y ningún enlace de reset; (h) email inexistente → el mismo `202` vacío y nada nuevo en Mailpit. El resultado se reporta en esta sección, como el checkpoint de la Fase 3, incluidos los desvíos locales (p. ej. el puerto de PostgreSQL) |

  **Resultado del checkpoint de la Fase 5 (2026-10-04)**: pasos 1 y 2 aplicados (el paso 1 con
  `TestPasswordResetLifecycle`, `TestPasswordResetInvitedAndUnknown` y `TestEmailVerificationLifecycle`
  en verde antes de tocar el código) y `make check` en verde (lint, `go test -race` y
  `go test -race -tags=integration` de todos los paquetes). Prueba independiente con el binario
  real (`crm migrate up` y `crm serve`) contra `docker compose up -d --wait` (PostgreSQL, Mailpit,
  MinIO): (a) alta de empresa → `201` con cookie de sesión; (b) `POST /auth/password-reset` →
  `202`, `Content-Length: 0`; (c) en Mailpit, el email "Recuperá tu contraseña" con
  `/reset-password#token=...`; (d) confirm con ese token y contraseña nueva → `204`; (e) la
  cookie previa en `GET /me` → `401` (antes del reset daba `200`); (f) login con la nueva → `200`,
  con la anterior → `401`; (g) segunda empresa, su administrador llevado a `invited` con
  `UPDATE app.users SET status='invited', password_hash=NULL` como `postgres` (cumple
  `users_active_complete_chk`; sin choque con CHECK ni RLS) y reset → `202` vacío y un único
  email nuevo, "Invitación a tu empresa" con `/accept-invitation#token=...`, ningún enlace de
  reset; (h) email inexistente → el mismo `202` vacío, nada nuevo en Mailpit. Desvíos locales:
  el puerto 5432 del host estaba ocupado por otro contenedor, así que PostgreSQL se publicó en
  `127.0.0.1:15432` con un archivo de override fuera del repo (`!override` de `ports`), sin tocar
  `compose.yaml`; `APP_BASE_URL=https://localhost:8080` sin TLS (modo "backend only" de
  `.env.example`: HTTP plano, sin certificados); no se usó `.env`. Al terminar se bajaron los contenedores y volúmenes con `down -v`.

- **Fase 6** (2026-10-06): implementación completada en `feat/001-backend-phase-6` (PR fdelillo/crm#13), retomada con la **novena revisión** (*Accepted*, DD-40 y DD-41). `main` se incorporó mediante merge; en el único conflicto de esta sección ganó la entrada de `main`. T-B601 a T-B607 completas, con la fila de limpieza a 40 días de T-B606 diferida a T-B901 según la decisión aprobada.

  | Orden | Tarea | Resultado |
  |---|---|---|
  | 1 | T-B604 (Red) | R0 detectó las tres queries con `FOR UPDATE`; R1/R2/R4 detectaron inmediatamente backend bloqueado por la empresa con `pg_blocking_pids`; R3/L1/L2 recibieron `40P01`. R5 pasó desde el principio. Se borró `TestProposedTenantLockConflictsWithPasswordReset`. Mecanismos E/U/S/V, contexto de 20 s y sondeo cada 10 ms, sin `sleep` en el camino exitoso |
  | 2 | T-B503 | `GetTokenFlowUser` pasó a `FOR NO KEY UPDATE`, seguido de `make generate`. L2 y los tests existentes de la Fase 5, incluido `TestConcurrentLoginAndPasswordResetUseSameLockOrder`, pasaron sin cambiar esos tests |
  | 3 | T-B605 | `LockUsersTenant` y `LockManagedUser` usan `FOR NO KEY UPDATE`; mutaciones, protección del último admin y auditoría atómica completas. R0–R5/L1/L2 en Green. Las operaciones de administración toman empresa → usuario → tokens; la aceptación toma usuario → token, permitido por DD-40 |
  | 4 | T-B601 | 20 repeticiones de reinvitaciones de un operador como operator/admin; cadena exacta de roles, rol final, dos reemisiones, cambios reales y pares de auditorías con el mismo `xmin`; una invitación abierta de la última operación. Los otros cuatro casos de concurrencia también pasaron 20 repeticiones |
  | 5 | T-B606/T-B607 | Tabla HTTP completa con OpenAPI, estados, invitación vencida hace tres días, 403 previos a buscar recursos, 404 idénticos, conflictos, cookies y validaciones. Handlers conectados en `serve.go`; preview/accept comparten ráfaga 20 y reposición de 1 cada 3 min por IP. Limpieza a 40 días diferida a T-B901 |
  | 6 | Checkpoint | `make check` local completo en verde (lint, tests con `-race`, integración PostgreSQL 18, queryrules y reporules). CI: aprobado en [GitHub Actions](https://github.com/fdelillo/crm/actions/runs/37463948391) para `0a41d91` (código final). Prueba independiente: 8/8 pasos en verde |

  Durante Red, `make check` de los pasos 1 y 2 permaneció rojo por las queries pendientes de R0: no se ocultó la regresión para obtener un checkpoint verde artificial. La verificación completa de los pasos 3 y 4 pasó en una corrida conjunta después de adaptar el test previo de reinvitaciones al orden aprobado (ya no usa `occurred_at`) y aislar las filas que crea el fixture. Los pasos 5 y 6 también tuvieron `make check` completo en verde. La validación HTTP adicional tuvo su propio Red (código fuera del enum) y Green.

  **Prueba independiente**: binario real, `crm migrate up` y `crm serve`, contra `docker compose` con PostgreSQL, Mailpit y MinIO. (1) registro de A → 201 con cookie; (2) invitación operator → 201 y correo recibido; (3) reinvitación admin → 200, correo nuevo y token anterior → 400 `token_invalid`; (4) preview → 200 con admin, accept → 201 con cookie segura y `/me` → admin verificado; (5) segundo operador acepta y `/users` → 403; (6) desactivación → 200 y siguiente `/me` del operador → 401; (7) reactivación active → 200 y login con la contraseña original → 200; (8) bajar rol y desactivar al único admin → 409 `last_admin` en ambos. Para preparar (8), B se bajó a operator después de aceptar como admin. Desvíos locales: puerto PostgreSQL 15432 con override fuera del repo porque 5432 estaba ocupado; modo backend HTTP plano con `APP_BASE_URL=https://localhost:8080` y envío explícito de cookies en el cliente de prueba. Binario detenido y contenedores/volúmenes retirados con `down -v`.

  **Alcance sobre fases anteriores**: el único ajuste de concurrencia fue `GetTokenFlowUser`. Como pide T-B605, también se adaptaron mínimamente `issueToken`, `reissueInvitation` y `InsertUserToken` para el actor/creador de la invitación; sus llamadas anteriores conservan actor/creador nulos. No se modificaron login/logout/reset/verificación ni sus tests. Sin dependencias nuevas y sin otros cambios al diseño. El riesgo de R5 es el aceptado DD-41; no quedan huecos de diseño pendientes.

  **Correcciones tras la revisión del PR #13** (2026-10-06, base `6befd1d`): puntos 1 a 6 y los cuatro nits implementados. El email de 255 caracteres tuvo Red medido (`500`) y Green (`422`, `email: invalid_format`); `ValidEmail` se comparte entre Invite/login/reset, conservando la normalización y las respuestas de login/reset. T-B601 agrega la prueba determinista de dos invitaciones nuevas, creación + reemisión, un usuario, dos mensajes pendientes, auditorías exactas y una invitación abierta de la reemisión; el caso anterior se llama `reinvite_distinct_roles`. T-B604 afirma `revoked_at` de cada token pendiente y conserva los usados, ya revocados y del otro usuario. T-B606 verifica 10 preview + 10 accept intercalados con token inválido → 400 y el 21.º preview → 429 con `Retry-After`. El caso reactivate/deactivate afirma el estado final y el error de Deactivate. `withInvitation` consulta la tabla de transiciones; el actor de los helpers es explícito (`*uuid.UUID`), R2 selecciona el mensaje por la transacción de la invitación sin filtrar el rol, el email propio exige `ErrEmailTaken` y el token sustituido por reset se rechaza antes de aceptar el nuevo.

  **Aclaración aprobada por el usuario en esta sesión**: para la fila nueva de T-B601, el test cuenta bloqueos directos **o transitivos** mediante `pg_blocking_pids`, con contexto de 20 s y sondeo de 10 ms. PostgreSQL 18 encola los locks de tupla y mostró `T_admin → Invite 1 → Invite 2`; contar solo los bloqueos directos no llegaba a dos. Se conservan los locks y su orden. **Mutaciones comprobadas y restauradas**: quitar `LockUsersTenant` de Invite falla porque un pedido devuelve antes del ROLLBACK; moverlo después de buscar el email falla por `ErrEmailTaken`; quitar `RevokeDisabledUserTokens` falla por la invitación, el reset y la verificación pendientes con `revoked_at` nulo. Checkpoint local: `make check` completo en verde, incluido `-race`, PostgreSQL 18, queryrules y reporules. CI de las correcciones: `make check` aprobado para `85e6381` en [GitHub Actions](https://github.com/fdelillo/crm/actions/runs/37508150534); el último commit solo registra este resultado.

- **Fase 7** (2026-10-06): T-B701 a T-B707 completas en `feat/001-backend-phase-7`, creada desde `main` actualizado en `71f08a2`; PR [fdelillo/crm#15](https://github.com/fdelillo/crm/pull/15), abierto como borrador al primer push. Validaciones de CUIT con tabla y fuente oficial de ARCA (incluidos resultados 10/11 del módulo 11), nombre y timezone; PATCH parcial y nullable, rechazo de campos desconocidos y auditoría solo de nombres; logo PNG/JPEG por firma y DecodeConfig, límites exactos, EXIF intacto, UUIDv7/ETag, compensación y borrado después del COMMIT. Handlers y S3 conectados al binario; permisos antes del payload, MultipartReader acotado y políticas de caché del contrato. `Local` se rechaza en PATCH por no identificar una zona IANA; el registro aplica el default ante `Local` con `signup_timezone_defaulted` (DD-27/DD-43, décima revisión).

  **Verificación inicial**: Red de las operaciones faltantes y Green de las tablas; 20 mutaciones efectivas comprobadas y restauradas, incluidas las cinco obligatorias. Quitar tamaño o dimensiones, permitir CUIT/zonas/nombres inválidos, omitir null o permitir campos desconocidos, consultar S3 con ETag coincidente, omitir compensación, borrar antes del COMMIT (SetLogo y RemoveLogo), auditar antes del UPDATE, volver el lock nuevo a FOR UPDATE, quitar MaxBytesReader/permisos/control de partes, alterar caché, SSL, bytes del logo ajeno o el Content-Type de JPEG causaron fallos en sus tests. El fake observa Put/Get/Delete y una conexión separada observa el estado confirmado al borrar; un wrapper del Tx real verifica UPDATE tenants como primera escritura y auditoría después. R0 admite `LockUsersTenant` y `LockTenant` por nombre y ruta exacta, ambas con FOR NO KEY UPDATE. `make check` completo local en verde (lint, sqlc diff, -race, PostgreSQL 18, queryrules y reporules), repetido tras el ajuste de timezone. CI del código `576e30e` en verde en [GitHub Actions](https://github.com/fdelillo/crm/actions/runs/37530001293).

  **Prueba independiente**: binario real, PostgreSQL 18.6 y MinIO/Mailpit de compose, con curl en los 14 pasos: signup 201; PNG 200; CUIT 200 normalizado; invitación 201 y correo recibido; aceptación del operador 201; datos y logo 200; PATCH del operador 403; ETag vigente 304 sin cuerpo; reemplazo 200; ETag viejo 200 con bytes nuevos y otro ETag; archivo de 2 097 153 bytes 413; DELETE 204; GET con ETag viejo tras DELETE 404, nunca 304. Caché y nosniff verificados. Binario detenido y `down -v` completado, incluidos los dos volúmenes. Desvíos locales: proyecto compose `crm-phase7`, PostgreSQL 15432 por conflicto con 5432 (override fuera del repo); HTTP backend 18080 con APP_BASE_URL HTTPS y cookie explícita según DD-24; Ryuk deshabilitado solo local por fallos de puertos de Docker 29.7.2; cachés de Go/lint bajo /tmp por el sandbox. CI usa make check sin estos overrides.

  **Alcance**: se agregó la opción de storage al constructor de tenant, las variables S3 en config y el cableado de serve; el comentario de archivos de .env.example se actualizó. El control estático de locks de la Fase 6 se extendió con una excepción precisa para la query nueva. La décima revisión ajusta también la validación del timezone del registro de la Fase 3 y refuerza los tests de R0 de la Fase 6. Login/logout/reset/verificación y gestión de usuarios conservan sus cuerpos; sus regresiones siguen en verde. Sin dependencias nuevas, migraciones ni cambios a plan.md o al contrato; esta es la única entrada modificada en tasks.md.

  **Correcciones de la décima revisión** (tras `git pull` de `102fb27`, en los siete pasos aprobados): R0 recorre recursivamente `internal` y evalúa cada query nombrada de los `store/*.sql` (incluidas subqueries y locks de JOIN); su excepción precisa ya explicaba el Green inicial. Registro y PATCH comparten `validTimezone`. DD-43: null no nullable → 400, opcionales recortados vacíos → NULL, no-op sin UPDATE/auditoría/timestamp, fields en orden del modelo. DD-42: rollback seguro separado de COMMIT incierto; relectura con LockTenant, WithoutCancel y 5 s; committed/rolled_back/unknown, logs logo_commit_uncertain/logo_delete_failed/logo_object_missing; GetLogo relee una vez y usa ErrLogoNotFound. Tests E deterministas de dos PATCH, tres subidas, subida seguida de baja y COMMIT en vuelo, con bloqueos directos/transitivos y sin sleep. Limpieza con contexto cancelado e idempotencia sin escritura comprobadas. HTTP: epílogo acotado antes de Put, S3 caído → 503, corte de descarga → INFO client_canceled/499, otros fallos → WARN logo_stream_failed. Healthcheck exec de MinIO crea el bucket con mc mb --ignore-existing; mc verificado en la imagen fijada. README y .env.example alineados.

  **Checkpoint de las correcciones**: make check completo en verde después de cada uno de los siete pasos (lint, generación, -race, PostgreSQL 18, queryrules, reporules); 15 mutaciones adicionales detectadas y restauradas, incluidos cada LockTenant por separado, compensar siempre, contexto del request en Delete y omitir el epílogo. La selección de fields reales en un PATCH mixto ya pasaba en `102fb27`, comprobado contra ese código; se protege con una mutación que audita también el CUIT sin cambios. Prueba independiente repetida desde down -v/up --wait, sin crear el bucket a mano: los 14 pasos anteriores pasan; PATCH sin cambios → 200, Tenant/updated_at iguales, auditoría 7 → 7; tax_id vacío → 200, CUIT NULL también al releer como operador. Binario detenido y down -v completado. El primer CI de las correcciones detectó agotamiento del pool de cuatro conexiones en el test de tres subidas: T_admin y las tres transacciones ocupaban todo el pool y la observación no podía consultar pg_blocking_pids. Se reprodujo con cuatro conexiones y se corrigió el helper para observar desde una conexión crm_app independiente, sin cambiar timeouts ni agregar sleep; la misma configuración quedó verde y las tres mutaciones de locks se repitieron. Se conservan los desvíos locales documentados arriba; no hay dependencias, migraciones ni cambios de diseño.

  **Ajustes finales de la revisión corta** (base `7007a65`): M-B restaura los códigos por campo de `c4650c9`: timezone largo/NUL/UTF-8 inválido → invalid_timezone; email y tax_id largo/NUL/UTF-8 inválido → invalid_format. La comparación completa detectó además name de más de 120 espacios → required; legal_name, address, phone y los otros rechazos de name conservan invalid_value. Se mantienen los cambios de DD-43 (recorte, opcionales vacíos a NULL, límites sobre el texto recibido, null no nullable → 400). Red medido: 10 filas de servicio y 7 HTTP fallaron con invalid_value; Green: las 27 filas y las regresiones de DD-43 en verde con -race. M-A verifica al entrar que el pool alcance para T_admin más las llamadas en espera; T-B601 observa pg_blocking_pids con una conexión crm_app dedicada y el mismo aviso. Los helpers se mantienen paralelos, sin introducir una abstracción para sus resultados diferentes. El test de COMMIT en vuelo espera el PID con select contra ctx.Done y el resultado prematuro del servicio, con liberación del lock preparada antes de la espera. Los siete TestConcurrent* de tenant e identity pasaron -count=20 -race tanto con el pool por defecto (8) como con pool_max_conns=4 temporal solo en los pools de pgtest; override restaurado. Una cuarta llamada temporal con pool 4 falló al entrar: "app pool has 4 connections: insufficient for T_admin plus 4 waiting calls (need 5)"; el test completo tardó 2,57 s incluido el arranque de PostgreSQL, sin esperar los 20 s; mutación restaurada. Checkpoint make check completo en verde; sin cambios de diseño ni dependencias. No se repite la prueba independiente por indicación del usuario.

- **Fase 8** (2026-10-07): T-B801 a T-B805 implementadas en `feat/001-backend-phase-8`, desde `main` actualizado en `607b5cb`; PR [fdelillo/crm#16](https://github.com/fdelillo/crm/pull/16), abierto como borrador inmediatamente después del primer push. Modo completo, sin pendientes de implementación ni dependencias nuevas.

  | Tarea | Resultado |
  |---|---|
  | Fixture común | `internal/testsupport/fixture/e2e`: A/B con admin, operador, invitado, desactivado con contraseña y sin contraseña; cookies reales de todos, datos completos, logos PNG distintos y tokens vigentes de reset/verificación/invitación. Usa Register, Invite, AcceptInvitation, Deactivate, Update, SetLogo, CreateSession y los servicios de tokens; ningún INSERT manual. El subpaquete evita el ciclo que produciría importar los servicios desde el fixture de BD ya usado por tests internos de identity/outbox. Las cookies de los desactivados se crean con CreateSession después de Deactivate y se comprueba como su empresa que la sesión esté sin revocar y el usuario disabled (DD-41, INV-11). El storage es un falso en memoria del puerto ObjectStorage; las claves, escrituras de BD y streaming usan el servicio real |
  | T-B801 | Tabla explícita de 21 operaciones → casos; `chi.Walk` sobre `app.BuildAPIRouter`, el mismo router que usa `crm serve`. Comparación bidireccional con métodos/paths de OpenAPI v0.4.3: 21 operaciones de API y 21 del contrato, más 2 ops del mux raíz excluidas. Una ruta sin fila, una fila sin ruta, una operación sin implementar o una ruta fuera del contrato fallan nombrando método/ruta. Centinelas de la empresa ajena definidos por fila (B para A; A para los flujos públicos de B), buscados en cuerpo y nombres/valores de todas las cabeceras, incluso 202/204/304 y 404: todos los ids/emails/nombres, datos completos, timestamps, clave/ETag/uuid desnudo del logo, tokens crudos, cookies y sufijo expuesto del fixture. Solo se exceptúa el código de plantilla en el catálogo. El helper tiene seis casos propios y prueba la excepción acotada. Lecturas como admin y cuatro GET del operador derivados de T-B802; 404 con cuerpo y todas las cabeceras idénticos en los cinco estados; escrituras solo en A; tokens públicos de B con cookie A; ETag de B contra logo de A devuelve 200 con bytes/ETag de A para ambos roles. Snapshots completos de las seis tablas y de los objetos de storage, leídos como la empresa correspondiente con InTenantTx, incluida toda la auditoría |
  | T-B802 | Segunda tabla explícita: 21 endpoints × anónimo/operador/admin = 63 casos, estados literales. 403 con ids ajenos/inexistentes y payload malformado, antes de buscar/decodificar; recorrido ordenado; todas las rutas protegidas rechazan cookies de invitados y ambos desactivados de A y B, antes de ejecutar una operación que pueda reactivarlos |
  | T-B803 | Login de B persiste tenant_id B y su cookie devuelve B en /me; reset cambia solo el usuario de B y conserva todas las sesiones de A; reset del invitado reemite/revoca invitación y audita en B; ResolveSession devuelve el Principal de B. El worker usa el runner/Dispatcher reales: inmediatamente antes de cada UPDATE, la misma conexión consulta current_user, current_setting('role') y app.current_tenant_id(); compara rol, binding, parámetro y dueño persistido del mensaje. Lista cerrada por el nombre de query de sqlc: MarkSent, MarkRecoverable, MarkFailed y DeferMessage; regexp compiladas fuera de Exec. Se observan once marcados y un aplazamiento de B, una escritura por mensaje. El primer AsTenant(B) falla solo en el wrapper del test; DeferMessage exige current_user y role crm_worker, current_tenant_id nulo y transacción sin empresa. Como B se comprueba pending, attempts/last_error intactos y next_attempt_at adelantado, sin marcado en esa corrida. Reloj del dispatcher congelado después de crear el fixture para que ningún aplazado vuelva a vencer durante la prueba. El login comprueba EXISTS de su sesión sin revocar, usuario y rol/setting/tenant real de B |
  | T-B804 | Query de test con la misma proyección/JOIN/orden de ListManagedUsers pero sin WHERE tenant_id: solo los cinco usuarios de A. Se comprueba que la query no derive con respecto al SQL real. Query real con parámetro A: cinco; parámetro B bajo InTenantTx(A): cero |
  | T-B805 | No se encontró una falla de aislamiento del backend. Las fallas iniciales fueron del harness: email de fixture sin normalizar, multipart sin parte file y detección de UPDATE que no contemplaba el comentario inicial de sqlc; corregidas antes de Green. No se modificó lógica de negocio de fases anteriores |

  **Router compartido**: `internal/app/api.go`, `BuildAPIRouter(users, companies, clock, logger)`, contiene las mismas siete llamadas de registro, en el mismo orden, y los mismos cinco limitadores con sus ráfagas, reposiciones y tiempos de limpieza. `serve.go` solo reemplaza ese bloque por la llamada al composition root; mux raíz, cadena común, servicios y worker conservan su cableado. `TestServeUsesSharedAPIRouter` recorre todos los .go no-test de cmd/crm, resuelve las declaraciones locales con objetos de go/ast y los imports con ImportSpec: builder una vez hacia RootDeps.API, ausencia de chi/registradores net/http, root con único uso hacia NewServer sin wrappers ni asignaciones a Handler. Verificado con la suite existente y con los 14 pasos independientes de Fase 7 mediante el binario real: registro/cookie; PNG; CUIT normalizado; invitación/correo en Mailpit; aceptación del operador; datos; logo; PATCH del operador 403; ETag vigente 304 vacío; reemplazo; ETag viejo con bytes/ETag nuevos; 2 097 153 bytes 413; DELETE 204; GET después de borrar con ETag viejo 404. Caché/nosniff comprobados y bucket creado por el healthcheck de compose, sin intervención manual.

  **Red mediante mutaciones mínimas** (todas restauradas):

  | Mutación | Falla observada |
  |---|---|
  | Ruta GET /api/v1/isolation-probe registrada sin fila | TestIsolationRouteCoverage: missing isolation case y implemented route outside contract, ambos con GET y ruta |
  | Quitar WHERE tenant_id de ListManagedUsers (SQL real y generado) | La fila HTTP GET /users **sigue verde**: RLS mantiene solo A. TestIsolationDefenseInDepth falla: parámetro B bajo rol A devuelve 5, quería 0; TestRepositoryQueriesFilterByCompany también falla por el filtro ausente |
  | 404 distinto para los ids ajenos | TestIsolationHTTPMatrix/PUT /users/{userId}/role detecta diferencia byte a byte en los cinco estados. Para distinguir los controles durante la mutación se usaron los ids reales UUIDv7 frente al id inexistente UUIDv4 |
  | Quitar RequirePermission del grupo de usuarios | TestIsolationPermissionMatrix/GET /users/operator: 200 en lugar de 403 |
  | GetLogo devuelve 304 ante cualquier If-None-Match no vacío | TestIsolationHTTPMatrix/GET /tenant/logo: ETag de B devuelve 304 en lugar de 200 con bytes de A |
  | Verificación pública usa empresa de cookie A en vez del token B | TestIsolationHTTPMatrix/POST /auth/email-verification/confirm: 400 token_invalid en lugar de 204; la RLS impide leer el token B bajo A |
  | Worker vuelve a crm_worker antes de marcar | TestIsolationWorkerSessionRoles observa current_user/role=crm_worker y current_tenant_id nulo, en lugar del rol de la empresa; falla aunque el binding Go conserve la empresa |

  **Checkpoint**: `make check` local completo en verde: lint (0 issues), sqlc diff, tests con -race e integración PostgreSQL 18, queryrules y reporules. Suite Isolation con -race y pool de 4 en verde: `Isolation: covered routes=21/21; cross-company accesses=0; verifications=18240`. Prueba independiente `go test -tags=integration -run Isolation ./...` en verde con el pool por defecto; corrida con -v para el reporte visible. La prueba independiente de Fase 7 pasó 14/14. El primer CI del PR, `7f47693`, aprobó make check en [GitHub Actions](https://github.com/fdelillo/crm/actions/runs/37561133231). Los resultados del SHA final quedan en los [checks del PR](https://github.com/fdelillo/crm/pull/16/checks); el borrador se retira solo después de verificar ese CI.

  **Conexiones y desvíos locales**: fixture, requests y snapshots son secuenciales y usan como máximo una conexión del pool a la vez. El observador del worker usa su misma transacción: necesita 1 de las 4 conexiones del runner CI, sin conexión de observación adicional. Toda la suite `Isolation` se corrió con `-race` y `pool_max_conns=4` temporal solo en los DSN de pgxpool de pgtest; el override se restauró. El primer intento aplicó el parámetro también al DSN de migración database/sql y falló antes de los tests con parámetro desconocido; se corrigió el ensayo, sin cambiar pgtest en el PR. Prueba independiente de Fase 7: proyecto compose crm-phase8; puertos fuera del repo PostgreSQL 15432, SMTP 11025, Mailpit 18025, S3 19000/consola 19001 y API 18080; modo backend HTTP con APP_BASE_URL HTTPS y cookies explícitas según DD-24. down -v antes/después, sin tocar el contenedor PostgreSQL ajeno. Ryuk deshabilitado solo local por el entorno Docker Desktop; TestMain retira los contenedores de test. Cachés Go/lint bajo /tmp. Los 404 se comparan con un único contexto real de RequestID para conservar también instance sin normalizar cuerpos; el resto usa el harness HTTPS apitest y la cadena común completa. `go test` sin -v oculta los logs de tests exitosos: se ejecutó también con -v para dejar visible 21/21 y 0 accesos cruzados.

  **Alcance sobre fases anteriores**: extracción mecánica del registro de API de serve a app; extensión del validador existente de contrato para exponer sus operaciones; nuevo subpaquete de fixture y tests en el soporte de aislamiento existente. Login, logout, reset, verificación, invitaciones, permisos, queries de negocio, RLS, migraciones y almacenamiento S3 no cambiaron. Ningún cambio a plan.md, data-model.md ni OpenAPI; en tasks.md solo se agrega esta entrada de Fase 8 del estado de implementación.

  **Correcciones del PR #16 — undécima revisión** (2026-10-08, sobre `1b961ce`, documentación aprobada el 2026-10-07): aplicadas en los siete pasos y con `make check` completo en verde después de cada uno. Esta revisión solo cambia tests, soporte del fixture y esta entrada; producción, plan.md, data-model.md, contrato y dependencias permanecen intactos.

  | Paso | Cambio y verificación |
  |---|---|
  | 1 | Sesiones de ambos desactivados posteriores a Deactivate, precondiciones persistidas verificadas y comentario de New corregido; T-B802 cubre inactivos de ambas empresas y ordena las claves |
  | 2 | Centinelas ampliados en todas las respuestas/cabeceras; test independiente del helper; comparación completa de cabeceras 404. Comentario de duplicate_signup documenta sus cinco solicitudes frente a la ráfaga de cinco |
  | 3 | Lecturas del operador derivadas de los GET exitosos de T-B802, conjunto no vacío; logo con ETag ajeno devuelve bytes y ETag propios |
  | 4 | Red observado: el observador viejo rechazó DeferMessage por falta de predicado de empresa. Green: once marcados bajo sus roles y un aplazamiento como crm_worker, sin hooks nuevos. EXISTS de la sesión bajo rol B reemplaza la comparación tautológica |
  | 5 | Las tres reglas del router sobre todos los archivos de producción de cmd/crm. Las cinco mutaciones pasaban con el guard viejo y fallan con el nuevo, cada una con archivo y línea; renombrar api/root y el alias del import de app sigue verde |
  | 6 | Contadores reales de detecciones y verificaciones de centinelas, snapshots, 404, sesiones y logos; t.Cleanup imprime siempre, incluso después de Fatal. Fallan tanto una detección como cero verificaciones. El caso de ids de usuarios exige {userId}: otros recursos necesitan su caso propio (H3) |
  | 7 | Checkpoint completo e independiente Isolation: 21/21 rutas, 21 operaciones del contrato, 0 accesos cruzados y 18 240 verificaciones ejecutadas. Repetido con -race y pool_max_conns=4 temporal; DSN restaurado |

  | Mutación de la revisión (restaurada) | Falla observada |
  |---|---|
  | ResolveSession: status != active → status == invited | GET /me devuelve 200 en vez de 401 para ambos desactivados de A y B; también falla TestTenantLockRegressionR5 |
  | Cabecera X-Foreign-ID solo para UUIDv7 | PUT /users/{userId}/role: las cinco cabeceras 404 difieren; el contador imprime 5 detecciones |
  | Ningún GET exitoso para el operador en T-B802 | Falla por conjunto derivado vacío |
  | GetLogo acepta cualquier If-None-Match, fila del operador | 304 en vez de 200; imprime 1 detección aun al terminar con Fatal |
  | Alias r := api y r.Get | serve.go: uso adicional del objeto declarado, fuera de RootDeps.API |
  | Función local register(api) | serve.go: uso adicional del objeto del router |
  | API: wrap(app.BuildAPIRouter(...)) | serve.go: el resultado no llega directamente al campo API |
  | chi.NewRouter en otro archivo | phase8_router_probe.go: import chi prohibido, con línea del import |
  | app.NewServer(cfg, wrap(root)) | serve.go: el root no llega directamente al argumento de NewServer |
  | Una detección forzada, sin Error en la mutación | Reporte 1/21, 1 acceso cruzado, 414 verificaciones; falla exclusivamente el guard final que exige cero |
  | Omitir todos los casos de admin y operador | Reporte 0/21, 0 accesos y 0 verificaciones; falla por no ejecutar verificaciones |

  **Desvíos y hallazgos de esta revisión**: ninguno requiere cambiar producción y no se encontró una falla de aislamiento. El primer paso pidió un switch por lint y corrigió el orden del harness, que verificaba la cookie de un usuario después de reactivarlo. SA1019 se suprime solo en la declaración del mapa de objetos go/ast, mecanismo expresamente permitido por la spec; no se agregó dependencia. Tests de Fase 8, fixture y observación siguen usando como máximo una conexión simultánea; la observación no adquiere otra. Se mantienen las cachés de /tmp y Ryuk deshabilitado únicamente en local. El comando independiente sin -v pasa; se repite con -v para que Go muestre los conteos de los tests exitosos. Push y CI final verificables en los checks del PR #16.

- **Décima revisión (2026-10-06, *Accepted*: aprobada por el usuario)**: revisión del PR fdelillo/crm#15 (Fase 7, HEAD `c4650c9`; plan §18, décima tanda). Se aplica en `feat/001-backend-phase-7`, en este orden y con `make check` en verde después de cada paso. Los casos marcados "Décima revisión" se escriben primero. Cada uno dice si es Red (falla hoy) o si caracteriza código que ya está bien y se protege con una **mutación**: se aplica, el caso tiene que fallar, y se restaura (el resultado se reporta como en la Fase 6).

  | Orden | Tarea | Ajuste |
  |---|---|---|
  | 1 | T-B604 (Fase 6, regla R0) | R0 (a) admite `LockTenant` por nombre, además de la query de INV-10, las dos en `FOR NO KEY UPDATE`. Si R0 (a) pasa hoy con `LockTenant` en `internal/tenant/store`, primero averiguar por qué (debería recorrer `internal/*/store/*.sql`) |
  | 2 | T-B303 (Fase 3) | `timezone: "Local"` en el registro → default y `signup_timezone_defaulted` (Red: hoy se guarda `Local`). Usa la misma función de validación que el `PATCH` (DD-43) |
  | 3 | T-B701, T-B702, T-B705 (`PATCH`) | DD-43: `Local` y `""` (T-B701); texto vacío → `NULL`, `PATCH` sin cambios y `fields` solo con cambios reales (Red); `null` en `name`/`timezone` → `400` (Red); dos `PATCH` concurrentes (mutación: quitar `LockTenant` de `Update`) |
  | 4 | T-B703, T-B704 (logo, servicio) | DD-42: `COMMIT` confirmado con error, `COMMIT` que no ocurrió, relectura que falla y `COMMIT` en vuelo (Red); `GetLogo` con el objeto ausente, con un reemplazo entre la lectura y el `Get`, y `ErrLogoNotFound` en lugar de `db.ErrNotFound` (Red); subidas concurrentes y subida con baja (mutación: quitar `LockTenant` de `SetLogo` y de `RemoveLogo`); limpieza con el contexto cancelado (mutación: el contexto del request en el `Delete`); quitar el logo cuando no hay, sin auditoría (Red si hoy audita) |
  | 5 | T-B705, T-B706 (HTTP) | Epílogo de más de `LogoMaxBodyBytes` (mutación: quitar la lectura del resto del cuerpo); `GET /tenant/logo` con el storage caído → `503` (caracteriza); corte del cliente durante la descarga → `INFO` y `499` (Red: hoy `WARN`) |
  | 6 | T-B707 (nueva) | Bucket de desarrollo con el *healthcheck* de `minio` (plan §10.5.1) |
  | 7 | Checkpoint de la Fase 7 | `make check` en verde y la prueba independiente con `docker compose down -v && docker compose up -d --wait`, sin crear el bucket a mano |

- **Undécima revisión (2026-10-07, *Accepted*)**: revisión del PR fdelillo/crm#16 (Fase 8, HEAD `ccaf265`; plan §18, undécima tanda). Sin bloqueantes; cierra huecos de lo que T-B801 a T-B803 exigen verificar. Se aplica en `feat/001-backend-phase-8`, en este orden y con `make check` en verde después de cada paso. Los casos marcados "Revisión del PR #16" se escriben primero; cada uno dice si es Red o si caracteriza código correcto y se protege con una **mutación** (se aplica, el caso falla, se restaura).

  | Orden | Tarea | Ajuste |
  |---|---|---|
  | 1 | Fixture común, T-B802 | Cookies de los desactivados creadas después de `Deactivate`, con la precondición `revoked_at` nulo verificada en el fixture; fila nueva de T-B802 (caracteriza; mutación `row.Status == "invited"`). Se corrige el comentario de `e2e.New`, que hoy afirma una fila de sesión válida que para los desactivados no existe |
  | 2 | T-B801 | Centinelas ampliados en cuerpo y cabeceras de toda respuesta, con el test del helper; cabeceras en la comparación de los `404` (mutación: una cabecera solo cuando el id del path es UUIDv7, como en la mutación del `404` de esta fase) |
  | 3 | T-B801 | Fila de lecturas del operador derivada de T-B802 (caracteriza; el test falla si el conjunto derivado sale vacío) |
  | 4 | T-B803 | Observador con lista cerrada de `UPDATE` y `DeferMessage` como `crm_worker`, con el aplazamiento inyectado en el *wrapper* (Red: hoy el observador lo marca como error) |
  | 5 | T-B801 (`TestServeUsesSharedAPIRouter`) | Las tres reglas sobre `cmd/crm` (Red: hoy un alias del router, o la variable con otro nombre que `api`, pasan) |
  | 6 | T-B801, checkpoint | Contador real de accesos cruzados y de verificaciones (mutación: forzar una detección → el reporte imprime 1 y el test falla) |
  | 7 | Checkpoint de la Fase 8 | `make check` en verde y la suite `Isolation` con el reporte de los conteos |

- **Duodécima revisión (2026-10-08, *Accepted*: aprobada por el usuario el 2026-10-08)**: pendientes de la revisión de cierre del PR fdelillo/crm#16 (Fase 8, mergeado en `main` en `a06b8b8`; plan §18, duodécima tanda), llevados por el usuario al **paso 0 de la Fase 9**: se aplican en la rama de la Fase 9 antes de T-B901, en este orden y con `make check` en verde después de cada paso. Un hueco de diseño (el guard del router de `crm serve` se esquivaba de dos formas, y la Fase 9 agrega un segundo servidor HTTP) y dos precisiones de T-B801. El paso 3 adelanta de T-B903/T-B904 solo el armado del servidor de métricas, para que el guard nuevo cubra los dos servidores desde el principio. Los cierres de la misma revisión para la Fase 9 (versión de esquema de `/readyz` con la migración `00009`, métricas que leen la base muestreadas cada 60 s, inventario de roles) **no son pasos del paso 0**: son filas Red de T-B903 y trabajo de T-B904, en el orden normal de la fase, después de T-B901/T-B902 (las tareas de muestreo usan el registro de `PeriodicTask` de T-B902). Los casos marcados "Duodécima revisión" se escriben primero; cada uno dice si es Red o si caracteriza código correcto y se protege con una **mutación** (se aplica, el caso falla, se restaura). La entrada de estado de esta revisión corrige además lo que la de la Fase 8 dice del `nolint`: la spec no "permitía expresamente" `go/ast`, pedía identificadores "resueltos por su declaración"; con `go/types` el `nolint` desaparece.

  | Orden | Tarea | Ajuste | Red / mutación |
  |---|---|---|---|
  | 1 | T-B801 (helper de centinelas) | Centinelas de menos de 8 bytes buscados como palabra completa (delimitadores fuera de `[A-Za-z0-9_-]`); sufijo del fixture de 8 bytes o más, comprobado por el test del helper | Red: el test del helper con `ARS` dentro de un token base64url de `Set-Cookie` hoy lo detecta (falso acceso cruzado). Mutaciones: volver a `bytes.Contains` para los cortos → falla esa fila; quitar el delimitador derecho → falla la fila de `ARS` pegado a letras |
  | 2 | T-B801 (conteo) | Reporte con `sentinel_checks` y `state_checks` separados; el test falla si alguno es 0 | Red: hoy el reporte imprime un solo total. Mutaciones: contar toda verificación como de centinela → `state_checks=0`, falla; no contar las búsquedas de centinelas → `sentinel_checks=0`, falla |
  | 3 | T-B903/T-B904 (solo el servidor de métricas) | `app.NewMetricsServer(cfg)`; `app.NewServer` con `root` nil → error; `serve.go` escucha `HTTP_ADDR` y `METRICS_ADDR` antes de arrancar el worker y llama a `app.Serve` una vez por servidor | Red: `NewMetricsServer` no existe; `NewServer(cfg, nil)` hoy devuelve un servidor. Mutaciones: **el handler de métricas monta un router de la API en `/api/`** (o registra `/healthz`) → falla la fila de rutas de T-B903; `Handler: nil` → falla el chequeo explícito `srv.Handler != nil` (fila `app.NewMetricsServer(cfg)` de T-B903); `NewRootHandler` registra `/debug/vars` → falla la fila del mux raíz. *(Corregido en `8ca9dfb` y ratificado en la decimocuarta revisión, parte B.)* |
  | 4 | T-B801 (`TestServeUsesSharedAPIRouter`) | Reescrito con `go/types` y las reglas (1) a (4); sin `ast.Object` ni `nolint`; si el chequeo de tipos falla, el test falla | Red: los dos esquives de la revisión de cierre pasan hoy y tienen que fallar nombrando archivo, línea y regla: (a) `deps := app.RootDeps{API: app.BuildAPIRouter(...), …}` y `deps.API.(interface{ Get(string, http.HandlerFunc) }).Get("/api/v1/backdoor", h)` antes de `app.NewRootHandler(deps, …)`; (b) `_ = srv` y `app.Serve(ctx, &http.Server{Handler: otro}, ln, logger)`. Mutaciones: (a') `deps.Liveness = deps.API`, sin importar `net/http` → regla (1); (c) listeners intercambiados entre las dos llamadas a `app.Serve` → regla (4); (d) `metricsSrv.Handler = …` → reglas (3) y (4); las cinco mutaciones de la undécima revisión siguen fallando. Siguen en verde: renombrar variables, cambiar el alias del import de `app` y mover el cableado a otro archivo de `cmd/crm` |
  | 5 | Checkpoint del paso 0 | `make check` en verde; suite `Isolation` con `covered routes=21/21`, `cross-company accesses=0` y `sentinel_checks` y `state_checks` mayores que 0; `crm serve` real: `GET /debug/vars` en `METRICS_ADDR` → `200` JSON, `GET /api/v1/me` en `METRICS_ADDR` → `404`, `GET /debug/vars` en `HTTP_ADDR` → respuesta sin `memstats` | — |

- **Fase 9** (2026-10-09; checkpoint completo en `893b0f27470bdf2f1e6ad677ba20ec4be2cd965e`, después de la revisión del PR fdelillo/crm#17; mergeada en `main` con ese PR, `b945373`): trabajo sobre `feat/001-backend-phase-9` desde `3365e98`, sin rebase ni force-push. Paso 0.1 completo: centinelas menores de 8 bytes con ambos delimitadores fuera de `[A-Za-z0-9_-]`; sufijo real del fixture comprobado ≥ 8 bytes. Red: cinco falsos positivos (`ARS` en cookie, pegado a letras, `_` o `-`). Green y mutaciones restauradas: volver a `bytes.Contains` falla en esos cinco casos; quitar el delimitador derecho falla en `ARSx` y `ARS_`. `make check` completo en verde (127,115 s; lint 0 issues, generación, `-race`, integración PostgreSQL 18, queryrules y reporules).

  Paso 0.2 completo: reporte separado `sentinel_checks`/`state_checks`, ambos exigidos mayores que cero. Red: no existía el reporte tipado. Mutaciones restauradas: contar todo como centinela → `state_checks=0`; omitir centinelas → `sentinel_checks=0`; ambas hacen fallar el caso del reporte. `make check` completo en verde (89,830 s).

  Paso 0.3 completo: `NewMetricsServer` con mux privado (solo `GET /debug/vars`), timeouts y sin TLS; `NewServer` rechaza nil. Dos listeners/servidores, ambos ligados al contexto común antes de iniciar worker; una falla cancela al otro. Red: factory ausente y `METRICS_ADDR` ocupado aceptado. Mutaciones API en métricas, `/healthz`, handler nil y vars en mux raíz fallaron; restauradas. Tests del comando en verde; `make check` completo en verde (98,758 s).

  Paso 0.4 completo: guard con `go/types` (`Defs`, `Uses`, `Selections`, `Implicits`), sin `ast.Object` ni `nolint`, sobre todos los archivos de producción. Comprueba las cuatro reglas, variables de un solo uso, `RootDeps` (incluidos resultados sin nombre), fábricas de servidores y listeners por campo de `config.Config`. Un error de tipos detiene el análisis. Los dos esquives pasaron con el guard anterior; ambos fallan con el nuevo. Mutaciones ejecutadas sobre copias de las fuentes, con el mismo parser/chequeo de tipos/guard: alias de router y función local → regla 1; API envuelta → 1/2; chi en otro archivo → 2; root envuelto → 2/3; deps retenido con HTTP → 1/2, sin HTTP → 1; servidor ajeno → 2/3/4; listeners intercambiados → 4; campo Handler de métricas → 3/4. Cada fallo nombra archivo/línea/regla. En verde: renombrado, alias de import y cableado en otro archivo; error de tipos rechazado.

  **Supuesto del importer**: `source` resuelve correctamente bajo `-race`. Dentro de `make check` (232,044 s, en verde): guard 30,679 s unitario / 33,137 s integración; suite de mutaciones 46,57 s / 79,24 s. Se usa el respaldo autorizado `gc` con lookup de archivos de export de `go list -export -deps -json`, solo stdlib, por ese costo. Las reglas no cambian. Con `gc`: guard 154 ms, suite de mutaciones 1,15 s, `make check` completo 16,913 s (cachés reutilizadas), en verde.

  **Checkpoint del paso 0 completo**: `make check` en verde después de restaurar el pool temporal (12,123 s). `Isolation` con `-race`, `pool_max_conns=4` solo local y sin aplicarlo al DSN de migración: `covered routes=21/21; cross-company accesses=0; sentinel_checks=17841; state_checks=399`. Binario real y proyecto Compose `crm-phase9`: métricas `/debug/vars` → 200 JSON; métricas `/api/v1/me` → 404; HTTP `/debug/vars` → SPA 503, sin memstats/cmdline; SIGTERM → código 0. Puertos PostgreSQL 15439, SMTP 11029/Mailpit 18029, S3 19009/consola 19019, HTTP 18089 y métricas 19099; modo backend HTTP con base URL HTTPS (DD-24).

  **T-B901/T-B902 completas**: limpieza horaria por dueño de tabla como `crm_worker`, con las cuatro queries por nombre en queryrules, transacción y políticas RLS que protegen filas activas e invitaciones abiertas. Dos empresas, fechas de 40 días, revocación/reinvitación/aceptación/desactivación, throttles de 24 horas y estado HTTP de invitados verificados. Tareas con reloj inyectado, envío entre períodos, repetición después de error y rollback ante cancelación (INFO). Mutaciones restauradas: contexto de empresa → falla la observación de rol y permisos; política que permite borrar invitaciones abiertas → fallan la sonda RLS y la fecha DD-25; query de tokens sin filtro adicional → sigue verde, RLS conserva la invitación; ejecución anticipada → falla el conteo por período; cancelación en ERROR → falla el log. `make check` completo en verde; se corrigió la lista esperada de excepciones de queryrules, sin cambiar sus reglas.

  **T-B903/T-B904 completas**: `00009` concede solo USAGE de public y SELECT de version_id a crm_auth; SchemaVersion usa max como goose y ExpectedVersion valida los nombres embebidos. Readiness con plazo total de 1 s (pool incluido), no-store, estados JSON sin versiones, reasons unavailable/timeout/schema_mismatch/schema_unknown/privilege; INV-19 y cancelación durante la transacción → INFO/499. Snapshot T-B109 ampliado a public; no nueva función SECURITY DEFINER. PostgreSQL 18: public pertenece a pg_database_owner; Up/Down/Up reales como crm_owner pasan y Down revoca ambos permisos. Se corrigió el orden de cleanup del test (cerraba su conexión antes de restaurar).

  Métricas completas de §12.1 publicadas por sus productores. Stats e inventario cada 60 s como crm_worker, snapshots atómicos, cinco gauges -1 sin muestra o tras fallo; edad calculada al scrape con reloj; ninguna consulta durante scrape. Rol eliminado y restablecido modifica missing/total, tenants_total cuenta filas; queries por nombre con las excepciones previstas. Contadores de entrega/deferral solo después de commit; rollback no cuenta. Mutaciones restauradas: `<` → falla base más nueva; sin deadline → falla lock y espera del pool (4 s con límite externo del test); 500 ante privilege → falla REVOKE; query durante scrape → falla sonda de llamadas y gauges iniciales; omitir publicación → fallan cinco causas; contar rollback → falla contador. `make check` completo verde (154,976 s). El primer arranque local del contenedor del snapshot falló por puerto desaparecido; repetición en verde.

  **T-B906/T-B907 completas**: comando real con reporte JSON y error si hay empresas fallidas; listado como worker, provision como signup, una transacción confirmada por empresa. Lock de sesión no bloqueante, clave constante en tenant y conexión dedicada en db; nueva interfaz `SessionLocker.WithSessionLock` agregada únicamente a plan §11.1 (autorización de T-B907), sin cambiar TxRunner. Libera ante error, cancelación y panic. Falla intermedia de tres empresas: reporte 3/1, las otras dos confirmadas; idempotencia; segunda corrida rechazada; registro exitoso mientras se recorren 50 empresas. Pruebas en paquete aislado, sondas dedicadas, pico runtime ≤2 conexiones. Requests de A sin rol 500 y log con rol; B 200; acceso restaurado. Cambio en código anterior: el switch de rol inexistente (22023) ahora registra el rol y SQLSTATE sin datos de la query. Mutaciones restauradas: transacción única → empresa anterior invisible y 1 transacción en lugar de 3; sin advisory lock → segunda corrida termina sin error. Comando y liberación en verde; eliminado el test del placeholder. `make check` completo verde (151,487 s).

  **T-B908/T-B909 completas**: presupuesto compartido `app.ShutdownTimeout = outbox.SendBudget + 5 s` (25 s), para HTTP y espera del worker; cierre de conexiones si Shutdown agota el plazo. Red: presupuesto previo 15 s; luego request cancelado internamente generaba ERROR al devolver 503. Ahora cancelación interna conserva 503 con log INFO; worker cancelado no registra ERROR por cancelación. Tests sin sleep, con barreras de request/envío/Shutdown, métricas cerrada antes de liberar un envío que todavía puede terminar con éxito. Mensaje canceled conserva status/attempts/next_attempt_at/last_error/payload; nil del envío después de la señal confirma sent. Mutaciones restauradas: quitar los 5 s → falla presupuesto; log interno ERROR → falla ausencia de ERROR; marcar intento al cancelar → falla snapshot pending. Regresiones previas del worker verdes. Se reemplazó la espera temporal del test de servidor anterior por RegisterOnShutdown. No cambia el arranque ni los pares Serve/listener: las cuatro reglas del guard siguen vigentes y sus mutaciones pasan. `make check` completo verde (116,313 s).

  **Perfil local de cuatro conexiones**: Fase 9 completa y Isolation con `-race` y pool_max_conns=4 en todos los pools del harness, sin ese parámetro en ownerURL de migración; paquetes serializados localmente (`-p 1`), CI sin cambios. En verde (233,431 s): 21/21, 0, sentinel_checks=17841 y state_checks=399. Perfil restaurado; `make check` verde (17,330 s, cachés). Las sondas/bloqueos usan pgx.Connect dedicadas: readyz runtime 1 + blocker dedicado; pool exhaustivo 4 + sin blocker activo; reprovisión runtime máximo 2 + lock/supervisor dedicados; apagado runtime 1 + sonda dedicada. El test de rollback periódico usa una fila terminal de outbox, para no nombrar tablas de identity desde outbox ni siquiera en ese test.

  **T-B905 ejecutado, falló; retorno al arquitecto por ADR-005**: test con build tag bench, fuera de make check. Corrida única sobre el código de `60adc85bfea57ec847fdb2dc734c0eaa75ad2c65`, duración del test 830,79 s (proceso 836,415 s). PostgreSQL exacta 18.6 (Debian 18.6-1.pgdg13+2), imagen postgres:18, digest `postgres@sha256:5a5a84b19854a9ffaa54082c166ff4ec27473a361e496e5ea167f298f2da9722`; Go 1.27.1, darwin/amd64, 8 CPU, Docker Desktop con 7937 MB, pool normal de 8 conexiones. Se verificaron 10.000 empresas antes de medir. Register real y hash precalculado para la carga y las tandas; login y signup HTTP medidos con argon2id real, router y cadena común reales, sin red HTTP. SET ROLE incluye lectura de catálogo en el mismo viaje; conexión crm_app fresca; revalidación 304 sin almacenamiento. La duración de las tandas mide el callback de transacción hasta su commit, sin adquisición/BEGIN ni hash, e incluye SetSignupLockTimeout anterior a provision: es la cota superior del intervalo provision → commit que pide T-B905, no una medida aislada de retención del lock. Pool y targets intactos.

  | Operación | Muestras | p95 (ms) | Target §13 (ms) | Resultado / 503 |
  |---|---:|---:|---:|---|
  | Transacción de registro, 10 concurrentes | 10 | 672,822 | <250 y 0 respuestas 503 | **Falla p95; 0 respuestas 503** |
  | Transacción de registro, 50 concurrentes | 50 | 730,195 | Reportar, sin target numérico | 0 respuestas 503 |
  | SET LOCAL ROLE con catálogo | 190 | 1,087 | Sin target numérico propio | Reportado |
  | Conexión fresca crm_app | 30 | 11,164 | Sin target numérico propio | Reportado |
  | GET /api/v1/me | 200 | 10,241 | <50 | Cumple |
  | GET /api/v1/tenant/logo, 304 | 200 | 8,285 | <50 | Cumple |
  | POST /api/v1/auth/login | 80 | 53,735 | <400 | Cumple |
  | POST /api/v1/auth/signup | 60 | 236,475 | <1000 | Cumple |

  `set_role_retry_total`: recovered=0, failed=0, total=0. La falla del umbral concurrente detuvo el checkpoint; no se alteró el diseño, no se relajaron targets ni se repitió la corrida buscando aprobar. El contenedor del benchmark fue retirado por el harness. Log completo: `/tmp/crm-phase9-evidence/b905-benchmark.log`.

  **Estado histórico al detener T-B905, antes de la decimotercera revisión**: se ejecutó y aprobó la prueba real de Compose del paso 0, descrita arriba. La prueba final de readyz con down/up, los dos ciclos de muestreo tras borrar/restaurar un rol y SIGTERM con request en curso no se ejecutó: T-B905 impide avanzar al paso 6. Los casos equivalentes de integración y las mutaciones están en verde, pero no sustituyen esa prueba independiente. Por tanto no hay reason de un migrate down observado en un serve real de cierre; el test de REVOKE verifica reason=privilege. El PR #17 se mantiene borrador. `docker compose -p crm-phase9 ... down -v` completado: retirados PostgreSQL, Mailpit y MinIO, sus dos volúmenes y la red de prueba.

  **Verificación al detener**: `make check` completo volvió a pasar (10,911 s, cachés): lint 0 issues, generación sin diferencias, unitarios e integración PostgreSQL 18 con race, queryrules y reporules. El benchmark queda fuera de ese target y conserva su falla; este verde no aprueba T-B905 ni el checkpoint. CI del push anterior (`ac0225b`, run 37846934604) verde, 4 min 7 s; el trabajo de apagado, benchmark y este reporte se publica en el mismo PR borrador.

  **Alcance sobre fases anteriores**: helper y contadores de Isolation (Fase 8); guard de composición y arranque de serve (dos servidores/listeners); snapshot de privilegios T-B109; runner db (log de rol ausente y publicación de retries), httpx (contador de requests y nivel de cancelación interna), Dispatcher (periodicidad, snapshots/contadores y cancelación), cierre HTTP (presupuesto y barrera del test) y excepciones por nombre de queryrules. Sin dependencias nuevas, cambios al contrato ni a data-model.md. En plan.md cambió únicamente §11.1 para SessionLocker. La afirmación incorrecta del estado de Fase 8 se corrige dentro de esta entrada autorizada, sin editar su entrada anterior.

  **Corrección del estado de Fase 8**: la afirmación anterior de que la spec permitía expresamente `go/ast` era incorrecta: pedía identificadores resueltos por su declaración. El paso 0.4 reemplazó `ast.Object` por `go/types` y eliminó el `nolint`.

  **Desvíos locales**: acceso aprobado a caché Go y Docker; Ryuk falló durante el arranque (puerto `8080/tcp` desaparecido). `TESTCONTAINERS_RYUK_DISABLED=true` solo en el verificador local; no se cambia CI. Evidencia de corridas y mutaciones guardada temporalmente en `/tmp/crm-phase9-evidence`.

  **Reanudación desde 30bbb94, decimotercera revisión aprobada**: la corrida original de T-B905 y la detención anterior se conservan como historia; T-B910 decide la salida a producción y su resultado no bloquea el checkpoint de esta fase. Se omite el paso 0 opcional; la prueba independiente final se verifica sobre el HEAD final en el checkpoint de cierre.

  **Paso 1 completo — T-B801 y env.listen**: Red observado antes del arreglo: usos adicionales por valor de función (e) NewMetricsServer y (f) Serve, bien tipados, dieron violations=0; las aserciones nuevas fallaron. Se prohíbe cualquier uso de las cinco funciones que no sea Fun directo de CallExpr, desde Info.Uses. La regla (4) exige los dos listeners desde env.listen y una sola inicialización de ese campo en run, exactamente (&net.ListenConfig{}).Listen o new(net.ListenConfig).Listen. Mutaciones en copias, restauradas automáticamente: (e) → reglas 5/4, (f)/(g) → 5, (h) net.Listen y ListenConfig.Listen directo → 4, (i) reasignación y otro valor en run → 4; todas nombran archivo/línea/regla. Las anteriores (a)–(d), las cinco de la undécima revisión y los positivos renombrado/import alias/mover archivo siguen pasando. Guard real gc 190,96 ms; make check completo verde (23,338 s, lint 0 issues). Único cambio de producción de este paso: costura env.listen autorizada, sin cambiar la orquestación.

  **Paso 2 completo — T-B911**: antes de agregar los tests, quitar workerDone y stopServers de la API dejó la suite completa de cmd/crm verde (9,502 s y 9,222 s): Red por ausencia de detección. Cuatro filas nuevas contra PostgreSQL 18, listener real que inyecta Accept permanente, SMTP propio retenido y sondas pgx.Connect dedicadas. Cancelación durante SMTP comprobada por ≥500 ms; una segunda barrera en env.stdout, al log final del ciclo después de liberar la conexión, evita que defer pool.Close oculte la falta de espera por el Dispatcher. Al liberar, devuelve nil y pending intacto; cancelación idle nil. Fallas API/métricas envuelven el Accept, cierran ambas interfaces y terminan el worker. Mutaciones restauradas: sin stopServers API → fila 1 no vuelve, sin stopServers métricas → fila 2 no vuelve, sin workerDone → fila 3 devuelve antes de terminar Dispatcher, return nil → filas 1/2 pierden Accept. Runtime explícito 4, una conexión durante SMTP y supervisor dedicado. Sin cambios de producción adicionales. Lint pidió abreviar un selector del test; corregido. make check completo verde (22,420 s, 0 issues).

  **Paso 3 completo — revisión del PR #17**: sonda única registrada en http.DefaultServeMux original, sin sustituir la variable global; delegar con mux.Handle("/", http.DefaultServeMux) → sonda 200, falla (restaurado). La nota de Handler nil se corrige: falla srv.Handler == nil, no la sonda. Dispatcher distingue el error devuelto de ctx.Err(): Red con deferral db.ErrUnavailable y contexto cancelado perdía el err y solo emitía INFO; tareas con error real cancelaban y también ocultaban el err. Green exige ERROR con err, y conserva INFO solo para context.Canceled/db.ErrCanceled. Mutaciones restauradas de ambas clasificaciones → esos mismos fallos. Bind de métricas conserva METRICS_ADDR y ambos errores con errors.Join: Red/mutación anterior → solo "serving HTTP: API Accept failed". Centinelas entre espacios y pegados a dígitos agregados; mutaciones restauradas de dígitos/espacio → fallan sus nuevas filas. Nits: outcomeFields ya no tapa el parámetro, build tag bench en lint (0 issues, no otros arreglos necesarios), test CLI usa tenant.ReprovisionLockKey. Regresiones de métricas, cancelación, T-B911 y reprovisión verdes. make check completo verde (116,409 s). Cambios de producción autorizados: clasificación de errores del Dispatcher y conservación del error de bind; sin cambios a presupuesto, pool, lock_timeout o diseño.

  **Paso 4 completo — T-B910**: reemplazo del test T-B905 por instrumentación exclusiva del bench. Pool propio crm_app con pool_max_conns=8 explícito; QueryTracer y AcquireTracer, muestra/PID/etiqueta y tiempos monotónicos exportados a CSV. Autocontroles sintéticos y reales antes de medir: etiquetas, id, PID, exactamente un BEGIN/provision/COMMIT por éxito y no solapamiento en M-2. Mutaciones restauradas: omitir id → invalid trace event; omitir COMMIT → commit count=0. Los errores de registro conservan end_to_end/pool_wait/provision/callback y el 503; hold queda no medido si no existe COMMIT y se verifica un ROLLBACK. Ningún cambio de producción en este paso; pool runtime, lock_timeout y targets intactos. Dos corridas completas, cada una en un contenedor nuevo; ninguna corrida adicional para desempatar. M-3 es la aproximación explícita sin plpgsql ni SECURITY DEFINER. Todas las duraciones de las tablas están en ms, salvo duración del bloque en segundos. Los percentiles usan rango ceil.

  **Corrida 1**: `run=1 digest=postgres@sha256:5a5a84b19854a9ffaa54082c166ff4ec27473a361e496e5ea167f298f2da9722 container=83d06f79837b server_version=18.6 (Debian 18.6-1.pgdg13+2) go=go1.27.1 os=darwin arch=amd64 cpus=8 docker_memory_bytes=8322789376 pool_max_conns=8 trace=/tmp/crm-phase13-evidence/run1/trace-83d06f79837b.csv`.

  **M-1, corrida 1: curva de escala**. Cada celda de intervalos es p50 / p95; n=1.000 por bloque.

  | Empresas | Duración s | hold | provision | SET tenant | pre_callback | callback |
  | --- | --- | --- | --- | --- | --- | --- |
  | 1–1000 | 13,772 | 11,029 / 15,444 | 3,027 / 5,186 | 1,647 / 2,941 | 2,112 / 3,476 | 11,442 / 15,969 |
  | 1001–2000 | 25,500 | 19,222 / 27,098 | 8,347 / 12,025 | 4,360 / 6,158 | 4,952 / 6,918 | 19,679 / 27,953 |
  | 2001–3000 | 37,738 | 28,369 / 38,513 | 14,189 / 18,685 | 7,218 / 9,959 | 7,880 / 10,375 | 28,912 / 39,287 |
  | 3001–4000 | 51,675 | 39,935 / 49,404 | 21,198 / 27,233 | 10,745 / 13,355 | 10,822 / 14,297 | 40,492 / 50,036 |
  | 4001–5000 | 70,308 | 50,067 / 78,598 | 28,307 / 43,971 | 14,048 / 21,351 | 13,869 / 22,236 | 50,688 / 79,467 |
  | 5001–6000 | 79,733 | 59,186 / 74,205 | 34,361 / 44,157 | 16,844 / 21,822 | 16,744 / 22,858 | 59,767 / 75,236 |
  | 6001–7000 | 83,850 | 63,126 / 74,439 | 37,555 / 45,246 | 18,096 / 22,318 | 18,370 / 23,169 | 63,788 / 75,120 |
  | 7001–8000 | 98,610 | 73,726 / 89,308 | 45,095 / 55,011 | 21,322 / 26,160 | 21,593 / 28,077 | 74,382 / 89,839 |
  | 8001–9000 | 110,862 | 83,000 / 98,089 | 51,232 / 61,840 | 24,089 / 29,610 | 24,728 / 30,725 | 83,730 / 99,034 |
  | 9001–10000 | 129,118 | 95,899 / 114,922 | 59,567 / 72,273 | 27,950 / 35,424 | 29,419 / 38,016 | 96,578 / 115,660 |

  **M-2, corrida 1: 100 registros aislados, todos los intervalos y sentencias**. No se solapan los hold.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | callback | 100 | 102,865 | 134,388 | 208,141 |
  | end_to_end | 100 | 134,666 | 171,610 | 240,499 |
  | hold | 100 | 101,980 | 133,597 | 207,495 |
  | pool_wait | 100 | 0,002 | 0,006 | 0,016 |
  | pre_callback | 100 | 31,627 | 42,022 | 51,415 |
  | provision | 100 | 63,959 | 81,477 | 112,075 |
  | statement:GetUserEmail | 100 | 0,829 | 1,479 | 1,927 |
  | statement:InsertAudit | 100 | 0,967 | 2,016 | 2,662 |
  | statement:InsertFirstAdmin | 100 | 1,126 | 1,992 | 2,764 |
  | statement:InsertMessage | 100 | 1,030 | 1,933 | 2,410 |
  | statement:InsertSession | 100 | 0,985 | 2,247 | 4,079 |
  | statement:InsertTenant | 100 | 1,113 | 1,671 | 2,121 |
  | statement:InsertVerificationToken | 100 | 1,082 | 1,997 | 3,570 |
  | statement:ProvisionTenantRole | 100 | 63,959 | 81,477 | 112,075 |
  | statement:SetSignupLockTimeout | 100 | 0,744 | 1,150 | 1,349 |
  | statement:acquire | 100 | 0,002 | 0,006 | 0,016 |
  | statement:begin | 100 | 2,076 | 3,244 | 6,689 |
  | statement:commit | 100 | 0,611 | 1,085 | 1,420 |
  | statement:set_role:crm_signup | 100 | 29,361 | 39,370 | 48,223 |
  | statement:set_role:tenant | 100 | 29,699 | 37,466 | 112,783 |

  **M-3, corrida 1: cuerpo DDL, 50 transacciones con ROLLBACK**.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | CREATE_ROLE | 50 | 3,507 | 4,692 | 6,458 |
  | GRANT_crm_app | 50 | 31,666 | 36,292 | 41,246 |
  | GRANT_crm_tenant | 50 | 29,139 | 34,076 | 38,744 |

  **M-4, corrida 1: otro backend después del registro**. Siete conexiones reservadas fuerzan Register a la octava; primera y caliente tienen 140 muestras cada una. Cada uno de los 20 GET /me se hace después de su propio registro.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | first | 140 | 25,970 | 32,563 | 62,889 |
  | hot | 140 | 0,821 | 1,170 | 2,351 |
  | me_after_registration | 20 | 39,297 | 48,348 | 54,151 |

  **M-5, corrida 1: cinco ráfagas por tamaño**. La espera estimada en el lock resta el p50 de provision aislado M-2; es una estimación, no una sonda del lock.

  | Simultáneos | Muestras | 503 |
  | --- | --- | --- |
  | 10 | 50 | 0 |
  | 50 | 250 | 0 |

  Tamaño 10: intervalos (hold solo en registros confirmados).

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | callback | 50 | 436,299 | 588,564 | 640,181 |
  | end_to_end | 50 | 498,044 | 776,776 | 825,045 |
  | estimated_lock_wait | 50 | 329,865 | 484,288 | 534,805 |
  | hold | 50 | 435,198 | 583,972 | 639,003 |
  | pool_wait | 50 | 0,002 | 243,824 | 272,024 |
  | provision | 50 | 393,824 | 548,247 | 598,764 |

  Tamaño 50: intervalos (hold solo en registros confirmados).

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | callback | 250 | 565,502 | 638,787 | 712,581 |
  | end_to_end | 250 | 2027,466 | 3776,802 | 4127,521 |
  | estimated_lock_wait | 250 | 458,129 | 534,948 | 608,608 |
  | hold | 250 | 564,552 | 637,980 | 711,476 |
  | pool_wait | 250 | 1423,111 | 3159,150 | 3517,534 |
  | provision | 250 | 522,087 | 598,907 | 672,567 |

  GET /me durante las ráfagas de 50, corrida 1:

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | GET_me_during_50 | 202 | 8,032 | 43,635 | 3642,020 |

  **M-6, corrida 1: los ocho valores originales conservados, sin target del callback concurrente**.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | GET_logo_304 | 200 | 4,180 | 7,192 | 10,650 |
  | GET_me | 200 | 6,063 | 10,149 | 12,481 |
  | POST_login | 80 | 37,239 | 49,789 | 59,440 |
  | POST_signup | 60 | 164,636 | 200,875 | 300,622 |
  | crm_app_connect | 30 | 6,437 | 9,519 | 10,463 |
  | registration_tx_10 | 10 | 378,519 | 659,217 | 659,217 |
  | registration_tx_50 | 50 | 571,123 | 608,722 | 677,433 |
  | set_local_role_with_catalog | 190 | 0,418 | 0,910 | 1,217 |

  Calentamiento de SET LOCAL ROLE separado:

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | SET_role_warm | 10 | 0,591 | 1,001 | 1,001 |

  | Tanda original M-6 | 503 |
  | --- | --- |
  | 10 | 0 |
  | 50 | 0 |

  set_role_retry_total: `{"failed": 0, "recovered": 0, "total": 0}`.

  **Veredicto por target, corrida 1**.

  | Target | Valor p95 / conteo | Umbral | Veredicto |
  | --- | --- | --- | --- |
  | T-1 | 133,597 | <140 ms | Cumple |
  | T-2 | 0 / 50 | 0 respuestas 503 | Cumple |
  | T-3 / GET_me | 10,149 | <50 ms | Cumple |
  | T-3 / GET_logo_304 | 7,192 | <50 ms | Cumple |
  | T-3 / POST_login | 49,789 | <400 ms | Cumple |
  | T-3 / POST_signup | 200,875 | <1000 ms | Cumple |
  | Retry | 0 | 0 | Cumple |

  **Veredicto por regla, corrida 1**.

  | Regla | Valor (ms, conteo o ratio) | Se dispara | Consecuencia |
  | --- | --- | --- | --- |
  | D-a | 0,000 | No | Solo reportar |
  | D-b | 43,635 | No | Proponer semáforo si se dispara |
  | D-c | 32,563 | No | Decisión del arquitecto si se dispara |
  | D-d | 1,462 | No | Decisión del arquitecto si se dispara |

  **Corrida 2**: `run=2 digest=postgres@sha256:5a5a84b19854a9ffaa54082c166ff4ec27473a361e496e5ea167f298f2da9722 container=9fbdd6e54396 server_version=18.6 (Debian 18.6-1.pgdg13+2) go=go1.27.1 os=darwin arch=amd64 cpus=8 docker_memory_bytes=8322789376 pool_max_conns=8 trace=/tmp/crm-phase13-evidence/run2/trace-9fbdd6e54396.csv`.

  **M-1, corrida 2: curva de escala**. Cada celda de intervalos es p50 / p95; n=1.000 por bloque.

  | Empresas | Duración s | hold | provision | SET tenant | pre_callback | callback |
  | --- | --- | --- | --- | --- | --- | --- |
  | 1–1000 | 15,802 | 12,143 / 20,052 | 3,085 / 6,192 | 1,753 / 3,502 | 2,294 / 4,238 | 12,693 / 20,778 |
  | 1001–2000 | 27,220 | 20,747 / 28,772 | 8,522 / 13,133 | 4,523 / 6,923 | 5,094 / 7,915 | 21,341 / 29,359 |
  | 2001–3000 | 39,835 | 30,006 / 40,590 | 14,120 / 20,485 | 7,302 / 11,184 | 7,993 / 11,257 | 30,665 / 41,233 |
  | 3001–4000 | 47,575 | 35,586 / 44,229 | 17,889 / 24,221 | 9,287 / 12,349 | 10,116 / 13,611 | 36,284 / 44,739 |
  | 4001–5000 | 54,579 | 41,415 / 48,688 | 22,410 / 27,947 | 11,121 / 13,674 | 11,918 / 14,518 | 42,140 / 49,412 |
  | 5001–6000 | 65,285 | 48,480 / 59,243 | 27,567 / 34,483 | 13,452 / 16,262 | 14,473 / 17,900 | 49,180 / 60,093 |
  | 6001–7000 | 78,286 | 57,997 / 75,229 | 33,767 / 44,775 | 16,202 / 22,012 | 17,403 / 22,049 | 58,745 / 76,106 |
  | 7001–8000 | 87,810 | 64,536 / 82,839 | 38,612 / 49,072 | 18,316 / 24,519 | 19,768 / 25,189 | 65,267 / 83,839 |
  | 8001–9000 | 98,055 | 72,841 / 85,497 | 44,090 / 52,140 | 20,938 / 25,036 | 22,545 / 26,375 | 73,574 / 86,312 |
  | 9001–10000 | 109,692 | 80,649 / 99,110 | 49,684 / 62,361 | 23,411 / 29,170 | 25,118 / 31,621 | 81,376 / 99,980 |

  **M-2, corrida 2: 100 registros aislados, todos los intervalos y sentencias**. No se solapan los hold.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | callback | 100 | 86,370 | 96,994 | 130,626 |
  | end_to_end | 100 | 113,156 | 132,918 | 156,974 |
  | hold | 100 | 85,404 | 96,262 | 129,878 |
  | pool_wait | 100 | 0,002 | 0,003 | 0,007 |
  | pre_callback | 100 | 26,415 | 34,023 | 43,067 |
  | provision | 100 | 52,860 | 62,446 | 74,866 |
  | statement:GetUserEmail | 100 | 0,832 | 1,164 | 1,286 |
  | statement:InsertAudit | 100 | 0,923 | 1,485 | 1,839 |
  | statement:InsertFirstAdmin | 100 | 1,076 | 1,431 | 1,828 |
  | statement:InsertMessage | 100 | 0,931 | 1,374 | 1,721 |
  | statement:InsertSession | 100 | 0,974 | 1,411 | 1,755 |
  | statement:InsertTenant | 100 | 1,092 | 1,308 | 1,531 |
  | statement:InsertVerificationToken | 100 | 1,019 | 1,481 | 1,716 |
  | statement:ProvisionTenantRole | 100 | 52,860 | 62,446 | 74,866 |
  | statement:SetSignupLockTimeout | 100 | 0,736 | 0,953 | 1,769 |
  | statement:acquire | 100 | 0,002 | 0,003 | 0,007 |
  | statement:begin | 100 | 2,012 | 2,423 | 2,755 |
  | statement:commit | 100 | 0,621 | 0,887 | 1,073 |
  | statement:set_role:crm_signup | 100 | 24,400 | 31,399 | 40,458 |
  | statement:set_role:tenant | 100 | 24,767 | 27,149 | 43,546 |

  **M-3, corrida 2: cuerpo DDL, 50 transacciones con ROLLBACK**.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | CREATE_ROLE | 50 | 3,167 | 5,120 | 5,175 |
  | GRANT_crm_app | 50 | 27,138 | 43,371 | 56,164 |
  | GRANT_crm_tenant | 50 | 25,320 | 30,849 | 39,499 |

  **M-4, corrida 2: otro backend después del registro**. Siete conexiones reservadas fuerzan Register a la octava; primera y caliente tienen 140 muestras cada una. Cada uno de los 20 GET /me se hace después de su propio registro.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | first | 140 | 22,628 | 27,655 | 36,703 |
  | hot | 140 | 0,818 | 0,972 | 1,114 |
  | me_after_registration | 20 | 34,622 | 41,605 | 41,614 |

  **M-5, corrida 2: cinco ráfagas por tamaño**. La espera estimada en el lock resta el p50 de provision aislado M-2; es una estimación, no una sonda del lock.

  | Simultáneos | Muestras | 503 |
  | --- | --- | --- |
  | 10 | 50 | 0 |
  | 50 | 250 | 0 |

  Tamaño 10: intervalos (hold solo en registros confirmados).

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | callback | 50 | 384,881 | 568,378 | 625,108 |
  | end_to_end | 50 | 437,466 | 731,953 | 788,356 |
  | estimated_lock_wait | 50 | 297,623 | 479,986 | 531,312 |
  | hold | 50 | 383,947 | 567,630 | 622,796 |
  | pool_wait | 50 | 0,002 | 223,316 | 252,424 |
  | provision | 50 | 350,483 | 532,846 | 584,171 |

  Tamaño 50: intervalos (hold solo en registros confirmados).

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | callback | 250 | 490,427 | 555,175 | 636,684 |
  | end_to_end | 250 | 1759,577 | 3288,703 | 3549,918 |
  | estimated_lock_wait | 250 | 400,614 | 465,828 | 539,308 |
  | hold | 250 | 489,603 | 553,800 | 635,784 |
  | pool_wait | 250 | 1243,866 | 2736,773 | 3005,153 |
  | provision | 250 | 453,474 | 518,687 | 592,168 |

  GET /me durante las ráfagas de 50, corrida 2:

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | GET_me_during_50 | 198 | 8,527 | 42,631 | 3103,737 |

  **M-6, corrida 2: los ocho valores originales conservados, sin target del callback concurrente**.

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | GET_logo_304 | 200 | 3,067 | 5,950 | 9,951 |
  | GET_me | 200 | 5,097 | 8,194 | 11,582 |
  | POST_login | 80 | 33,328 | 38,032 | 51,032 |
  | POST_signup | 60 | 142,854 | 157,771 | 187,982 |
  | crm_app_connect | 30 | 6,049 | 7,532 | 7,948 |
  | registration_tx_10 | 10 | 330,973 | 524,373 | 524,373 |
  | registration_tx_50 | 50 | 506,059 | 541,529 | 594,687 |
  | set_local_role_with_catalog | 190 | 0,375 | 0,606 | 0,835 |

  Calentamiento de SET LOCAL ROLE separado:

  | Intervalo / sentencia | n | p50 ms | p95 ms | máx ms |
  | --- | --- | --- | --- | --- |
  | SET_role_warm | 10 | 0,358 | 0,748 | 0,748 |

  | Tanda original M-6 | 503 |
  | --- | --- |
  | 10 | 0 |
  | 50 | 0 |

  set_role_retry_total: `{"failed": 0, "recovered": 0, "total": 0}`.

  **Veredicto por target, corrida 2**.

  | Target | Valor p95 / conteo | Umbral | Veredicto |
  | --- | --- | --- | --- |
  | T-1 | 96,262 | <140 ms | Cumple |
  | T-2 | 0 / 50 | 0 respuestas 503 | Cumple |
  | T-3 / GET_me | 8,194 | <50 ms | Cumple |
  | T-3 / GET_logo_304 | 5,950 | <50 ms | Cumple |
  | T-3 / POST_login | 38,032 | <400 ms | Cumple |
  | T-3 / POST_signup | 157,771 | <1000 ms | Cumple |
  | Retry | 0 | 0 | Cumple |

  **Veredicto por regla, corrida 2**.

  | Regla | Valor (ms, conteo o ratio) | Se dispara | Consecuencia |
  | --- | --- | --- | --- |
  | D-a | 0,000 | No | Solo reportar |
  | D-b | 42,631 | No | Proponer semáforo si se dispara |
  | D-c | 27,655 | No | Decisión del arquitecto si se dispara |
  | D-d | 2,036 | No | Decisión del arquitecto si se dispara |

  **Veredicto conjunto / salida a producción**: T-1, T-2 y T-3 cumplen en ambas corridas; retries=0 en ambas. Ninguna regla D-a a D-d se dispara. Se cumple la condición de T-B910 para salir a producción con ADR-005 tal como está; no se requiere un ADR de reemplazo ni se propone el semáforo de D-b. Esto no despliega el servicio. La corrida 1 de T-B905 sigue conservada arriba y no se repitió. Las dos corridas T-B910 son las únicas corridas completas de la re-medición (procesos 780,113 s y 698,089 s). Los tres archivos del bench quedaron idénticos entre ambas corridas y el commit del paso. Logs y CSV: `/tmp/crm-phase13-evidence/step4-run{1,2}.log` y `/tmp/crm-phase13-evidence/run{1,2}/trace-*.csv`.

  make check del paso 4 completo en verde (129,528 s, lint 0 issues), después de las dos corridas.


  **Paso 5 completo — checkpoint de cierre**: make check completo en verde sobre el código terminado (paso 4: 129,528 s; lint 0 issues, generación, -race, integración PostgreSQL 18, queryrules y reporules); El make check de cierre para este reporte también pasó completo: 13,613 s, lint 0 issues. CI del código ea40ad3 verde, 3 min 21 s, run 37864537941 / job 113608009748. El CI del push de cierre y el SHA definitivo se registran en el PR #17 antes de retirarlo de borrador. Un commit por paso, sin rebase ni force-push: b05d321 (guard/costura), 7182c35 (T-B911), 8ca9dfb (revisión del PR), ea40ad3 (T-B910) y el commit de este checkpoint.

  Perfil local final de cuatro conexiones: suite Fase 9/Isolation con -race, -p 1, pool_max_conns=4 solo en el DSN de pgtest; DSN de migración intacto y cambio local restaurado. Resultado 14,803 s: covered routes=21/21; cross-company accesses=0; sentinel_checks=17841; state_checks=399. Las filas nuevas de runServe usan una conexión runtime durante SMTP más un supervisor pgx.Connect dedicado; la sonda del bind tampoco toma conexiones del pool. Los cálculos de readyz, reprovisión y apagado de la ejecución original siguen vigentes, descritos arriba.

  Prueba independiente con crm serve real y Compose: /readyz migrada 200, migrate down de 00009 → 503 con reason=privilege (Down revoca USAGE de public y SELECT por columna), migrate up → 200. JSON sin versiones y no-store. GET /debug/vars en METRICS_ADDR devuelve 200 JSON con las 17 métricas de §12.1; GET /api/v1/me allí da 404; /debug/vars en HTTP_ADDR no contiene memstats ni cmdline. Con dos empresas, DROP ROLE de A como superusuario → A=500, B=200, siguiente ciclo tenant_roles_missing=1; crm tenants reprovision-roles informa tenants=2 y failed=[] → A/B=200 y siguiente ciclo missing=0. B se consulta durante toda la espera y durante el comando (10 requests concurrentes, todos 200 en la prueba preparatoria). Son los dos ciclos de muestreo requeridos: uno tras borrar el rol y otro tras restaurarlo.

  SIGTERM: proceso nuevo para separar los ERROR provocados por las sondas de privilegios del log de apagado. Request real /me detenido por LOCK TABLE con conexión de superusuario dedicada; pg_stat_activity confirma la espera. La misma señal cierra métricas, se libera el lock y el request termina 200; serve sale con código 0 y no hay logs ERROR en ese proceso. La prueba preparatoria midió 0,038 s después de SIGTERM. Se repite la prueba completa sobre el HEAD final del cierre; stdout y logs en /tmp/crm-phase13-evidence/checkpoint-compose-final.log y /tmp/crm-phase9-evidence/independent-{serve,shutdown}.log. Cada ejecución termina con down -v: PostgreSQL, Mailpit, MinIO, los dos volúmenes y la red retirados.

  **Supuestos confirmados**: PostgreSQL 18.6, public pertenece a pg_database_owner; Up/Down/Up de 00009 como crm_owner pasan y Down deja los permisos anteriores, confirmado por las pruebas de migración y el reason=privilege real. No hay SECURITY DEFINER nueva. Importer source medido bajo -race en el paso 0 (30,679/33,137 s para el guard; mutaciones 46,57/79,24 s; make check 232,044 s). Se mantiene el respaldo autorizado gc con go list -export -deps -json; guard real de la revisión 13: 190,96 ms. T-B905 original conservada, T-B910 cumplida en ambas corridas, sin descartar ni repetir corridas para aprobar.

  **Desvíos de esta reanudación**: el primer perfil de cuatro conexiones duró 219,141 s y falló únicamente al arrancar el contenedor del test anterior TestRecordTransactionIsolationAndPrivileges: Docker agotó el plazo consultando el puerto; Fase 9 e Isolation pasaron en esa ejecución. Repetición tras terminar Compose: verde 14,803 s, sin arreglos a auditoría ni aumento de plazos. Log inicial preservado en /tmp/crm-phase13-evidence/checkpoint-pool4-first.log. TESTCONTAINERS_RYUK_DISABLED=true solo local, CI intacto. Puertos locales de Compose: PostgreSQL 15439, SMTP 11029, Mailpit 18029, S3 19009/19019, HTTP 18089 y métricas 19099. HTTP de desarrollo con las cookies enviadas explícitamente por el verificador; no se cambia el contrato de TLS. No se tocan producción, pool runtime, lock_timeout ni targets durante T-B910. La falta de COMMIT en un registro rechazado se informa como hold no medido; en estas dos corridas todos confirmaron (0 respuestas 503), por lo que todos los hold se midieron.

  Cambios autorizados a código anterior en esta reanudación: guard de Fase 8 y costura env.listen, dos filas del helper de centinelas, sonda del mux global original, clasificación de cancelaciones del Dispatcher, nombre outcomeFields, conservación de METRICS_ADDR en error de bind, constante del lock en el test CLI y build tag bench en lint. Cada arreglo de comportamiento tiene su mutación restaurada descrita en los pasos 1–4; los cambios de nombres/configuración son los nits solicitados. Fuera de esta entrada de estado solo se corrigió la nota Handler nil de T-B903 y del paso 0, autorizada expresamente por el usuario. Sin dependencias nuevas ni cambios al contrato, data-model.md o plan.md en los pasos retomados. La única edición de implementación previa a plan.md fue SessionLocker en §11.1, autorizada por T-B907; la revisión documental 30bbb94 pertenece al arquitecto.

  **Decimocuarta revisión, parte B — paso 1 completo (T-B801, regla 4)**: retomado por fast-forward desde 6054b72. Red en fuentes copiadas bien tipadas: j, k, l, m, n y o dieron violations=0; ninguna se caracterizó como detectada previamente. Green: el campo listen es el *types.Var de Underlying(env), comparado por identidad con Info.Selections.Obj y las claves de literales en Info.Uses. Conversiones de env/*env y tipos con su forma se rechazan; new exige IsType en su argumento. Cada mutación da archivo/línea/regla. Regresiones a–i y las cinco anteriores siguen detectadas; renombrado/import alias/mover cableado y new(net.ListenConfig).Listen válidos siguen verdes. Controles adicionales de alias, struct detrás de puntero y restricción de tipo: regla 4. Fuentes originales intactas; las mutaciones solo existen en copias. make check completo verde (21,219 s, lint 0 issues). Sin cambios de producción ni texto de diseño. Evidencia: /tmp/crm-phase14-evidence/step1-{red,green,check}.log.

  | Mutación | Red: violaciones | Green: violaciones | Regla |
  |---|---:|---:|---:|
  | j, campo promovido | 0 | 1 | 4 |
  | k, tipo definido | 0 | 4 | 4 |
  | l, conversión desde struct anónimo | 0 | 2 | 4 |
  | m, new con expresión | 0 | 1 | 4 |
  | n, asignación sin conversión | 0 | 1 | 4 |
  | o, conversión de puntero | 0 | 2 | 4 |


  **Decimocuarta revisión, parte B — paso 2 completo (T-B801, regla 6)**: p/q contra el guard original de 6054b72 dieron violations=0, bien tipadas. Caracterización después del paso 1: p ya tiene una violación de regla 4 (conversión desde *env a unsafe.Pointer), mientras q sigue en 0; no se oculta ese solapamiento. Green: p importa unsafe y q reflect → una violación de regla 6 cada una, con archivo/línea; control adicional import C → cgo.go:2, regla 6. Los imports prohibidos se rechazan antes del chequeo de tipos para que C no dependa del importer. Las restantes mutaciones y positivos del guard siguen verdes. Mutaciones en copias, guard original temporalmente restaurado solo para caracterizar el Red y luego restablecido al del paso 1. make check completo verde (20,797 s, lint 0 issues). Sin código de producción ni texto de diseño. Evidencia: /tmp/crm-phase14-evidence/step2-{baseline-red,red,green,check}.log.


  **Decimocuarta revisión, parte B — paso 3 completo (T-B910, autocontrol)**: Red: el control anterior aceptaba omitir o duplicar set_role:tenant y las ocho sentencias no ancla, y aceptaba tenant en una muestra rechazada. Green: éxito exige exactamente las 14 etiquetas de Register, una vez cada una; 503 exige las cinco ancla hasta ProvisionTenantRole y un rollback, sin commit ni etiquetas posteriores. Muestras con errores distintos de ErrUnavailable se rechazan. Mutación solicitada aplicada a la muestra sintética (no a la lista esperada): quitar set_role:tenant → falla por event count=13, required=14; restaurada. Log de measurements_test.go ahora acota la afirmación a las muestras trazadas de Register y declara el conjunto completo, en vez de afirmar cobertura de todas las sentencias a partir de las ancla. Autocontroles sintéticos y reales verdes; no se ejecutó TestPhase9Measurements ni se repitió T-B910.

  | CSV conservado de la corrida | Muestras confirmadas | Rechazadas | Eventos | M-2 | Resultado |
  |---|---:|---:|---:|---:|---|
  | 1, trace-83d06f79837b.csv | 10500 | 0 | 147000 | 100 | Exactamente 14 etiquetas, id/PID válidos, M-2 no solapado |
  | 2, trace-9fbdd6e54396.csv | 10500 | 0 | 147000 | 100 | Exactamente 14 etiquetas, id/PID válidos, M-2 no solapado |

  Autocontrol CSV ejecutado con -race sobre /tmp/crm-phase13-evidence/run{1,2}/trace-*.csv. El CSV no contiene los límites de Register/callback: se reconstruyen solo límites suficientes para verificar eventos e intervalos, sin recalcular los targets ni sus números. make check completo verde (11,609 s, lint 0 issues). Primer intento rojo solo por errorlint en la comparación de EOF, corregida a errors.Is; log inicial conservado. Evidencia: /tmp/crm-phase14-evidence/step3-{red,green,missing-tenant,csv,check,check-final}.log. Sin cambios de producción ni texto de diseño.


  **Decimocuarta revisión, parte B — paso 4 completo (T-B911)**: las cuatro filas usan ahora la misma sonda de pg_stat_activity con ticker de 20 ms y contexto de 3 s, en la conexión pgx.ConnectConfig dedicada de superusuario que ya existía. La ausencia de una fila de backend se espera hasta el plazo, en lugar de asumir que pgconn.Close espera a que el backend salga. No hay sleep fijo ni cambios al pool runtime explícito de cuatro conexiones. La retención SMTP de al menos 500 ms y la segunda barrera del log que detecta la falta de workerDone no cambian.

  Verificación exacta: go test -race -tags=integration -run TestPhase9RunServe -count=40 ./cmd/crm, con -v solo para registrar las filas: 40/40 iteraciones y 160/160 filas, exit=0, proceso 85,909 s. Desde antes de la primera iteración y hasta después de la última corrió en paralelo go test -race -tags=integration -count=1 ./...: exit=0, 120,007 s. Por tanto hubo carga durante todo el loop, sin recurrir al caché del fondo. Una corrida del fondo alcanzó para cubrirlo completo; no se agregaron repeticiones innecesarias. make check completo del paso 4 verde (19,997 s, lint 0 issues).

  | Mutación repetida, restaurada | Caso que falla | Evidencia |
  |---|---|---|
  | Quitar stopServers después de Serve API | api-fails | No vuelve dentro del plazo del test |
  | Quitar stopServers después de Serve métricas | metrics-fails | No vuelve dentro del plazo del test |
  | Quitar la espera de workerDone | cancel-sending | returned before Dispatcher finished, detectado por la barrera del log antes de la sonda |
  | Devolver nil por serveErr | api-fails y metrics-fails | Accept error lost |

  Hallazgo documental para el arquitecto, sin editar diseño: revisión-14-t-b910.md §B-5 vincula la lectura única de pg_stat_activity con el requisito de 500 ms. Son verificaciones distintas: esa lectura sucede después de volver runServe y comprueba el cierre de backends; los 500 ms se verifican mientras SMTP retiene y siguen cubiertos por sus barreras. Se aplicó el arreglo solicitado a la primera. Evidencia: /tmp/crm-phase14-evidence/step4-{loaded-40,load-1,no-api-stop,no-metrics-stop,no-worker-wait,return-nil,check}.log.


  **Decimocuarta revisión, parte B — paso 5 completo (cierre)**: checkpoint del código de tests en `893b0f27470bdf2f1e6ad677ba20ec4be2cd965e`, después de la revisión del PR fdelillo/crm#17. El commit siguiente agrega exclusivamente este cierre documental; su SHA final y el resultado del CI se entregan en el reporte del PR. La entrada no afirma aprobación: corresponde al merge. Se conserva la prueba independiente y las mediciones anteriores; no se repiten Compose ni T-B905/T-B910 porque esta parte B no cambia producción y ordena no repetir el bench.

  Un commit por paso: `ba93793` (regla 4), `e5f24b5` (regla 6), `65d454b` (tracer y CSV), `893b0f2` (sonda de apagado) y el commit documental de cierre. Diff contra `6054b72`: únicamente seis archivos de tests y esta entrada de Estado de la implementación. Mutaciones restauradas, sin dependencias nuevas, cambios de producción, pool, targets, contrato, data-model.md, plan, research o ADR. Se mantiene el importer gc autorizado, sin cambios al respaldo. TESTCONTAINERS_RYUK_DISABLED=true solo local; CI intacto. Desvíos/hallazgos limitados a la caracterización p ya detectada por regla 4 después del paso 1, el errorlint local corregido durante el paso 3 y la precisión documental sobre §B-5 descrita en el paso 4.

  Verificaciones finales: `make check` completo en verde sobre este cierre (4,823 s, lint 0 issues, generación, -race, integración PostgreSQL 18, queryrules y reporules; cachés de los pasos anteriores); push normal, sin rebase ni force-push. El SHA final y el CI del push quedan en el reporte entregado al usuario.


- **Decimotercera revisión (2026-10-08, *Accepted*, aprobada por el usuario el 2026-10-08)**: respuesta del arquitecto a la detención en T-B905 y a los pendientes de diseño de la revisión de código del PR fdelillo/crm#17 (plan §18, decimotercera tanda; detalle en [`revision-13-t-b905.md`](revision-13-t-b905.md)). La corrida 1 de T-B905 no se descarta ni se repite: queda como dato. Su target sumaba la espera en el lock a la retención (con P = 8, lo medido es ≈ 8 × la retención), así que no decide si ADR-005 cumple. Orden sobre `feat/001-backend-phase-9`, con `make check` en verde después de cada paso:

  | Orden | Tarea | Qué | Red / mutación |
  |---|---|---|---|
  | 0 | Prueba independiente (opcional, ya) | La de Compose descrita en la entrada de la Fase 9, como señal temprana. No reemplaza la del checkpoint | — |
  | 1 | T-B801 (reglas (4) y (5)) + costura `env.listen` | Regla (5): las cinco funciones del guard solo como llamada directa. Regla (4): listeners desde `e.listen`, con `(&net.ListenConfig{}).Listen` como único valor en `run` | Red: (e) y (f) dan hoy 0 violaciones. Las mutaciones (e) a (i) de T-B801 fallan nombrando archivo, línea y regla; las anteriores siguen fallando |
  | 2 | T-B911 | Tests de `runServe` | Red: hoy sobreviven quitar la espera de `workerDone` y quitar `stopServers()`. Se aplican las mutaciones de T-B911 |
  | 3 | T-B910 | Re-medición con desglose, dos corridas | Autocontroles del tracer; targets T-1 a T-3; reglas D-a a D-d reportadas |
  | 4 | Checkpoint de la Fase 9 | El texto nuevo, debajo de T-B911 | El veredicto de T-B910 no bloquea el cierre |

  El plan documenta en §11.1 la API exportada de la Fase 9, sin cambio de código. Si T-B910 cumple, DD-33 registra los números. Si no, el arquitecto escribe el ADR que reemplaza a ADR-005, y 001 no sale a producción hasta implementarlo.

- **Decimocuarta revisión (2026-10-08, *Accepted*, aprobada por el usuario el 2026-10-08)**: el arquitecto verificó las tablas de T-B910 (plan §18, decimocuarta tanda; detalle en [`revision-14-t-b910.md`](revision-14-t-b910.md)). Se aplica la primera regla de decisión: ADR-005 se mantiene y DD-33 registra los números. La retención crece linealmente con la cantidad de roles (7,4–9,2 ms de p50 por cada 1.000), así que DD-33 suma R-f: con P = 8, T-1 deja de cumplirse alrededor de 10.500 roles. En lugar de repetir T-B910 con 20.000 roles, rigen dos disparadores sobre `tenant_roles_total` (plan §12.4). La parte A no tiene tareas para el desarrollador y no bloquea el merge del PR fdelillo/crm#17. Los cambios de documentos van en la misma rama antes del merge.

  **Parte B** (*Accepted*, aprobada por el usuario el 2026-10-08; revisión de código del PR fdelillo/crm#17, HEAD `371b6b1`; detalle en [`revision-14-t-b910.md`](revision-14-t-b910.md), parte B). Se hace en la misma rama, antes del merge, con `make check` en verde después de cada paso:

  | Orden | Tarea | Qué | Red / mutación |
  |---|---|---|---|
  | 1 | T-B801, regla (4) | El campo `listen` por su objeto (`*types.Var` del `Underlying()` de `env`); sin conversiones de `env`; ningún otro tipo con su mismo subyacente; argumento de `new` como tipo | Red: hoy (j) a (o) dan 0 violaciones; si alguna ya falla, se reporta como caracterización. Las anteriores, de (a) a (i), siguen fallando |
  | 2 | T-B801, regla (6) | Sin `unsafe`, `reflect` ni `C` en los archivos no-test de `cmd/crm` | Red: hoy (p) y (q) dan 0 violaciones |
  | 3 | T-B910, autocontrol del tracer | Cada muestra confirmada tiene exactamente las etiquetas de `Register` | No se repite el bench. Si los CSV de las dos corridas siguen disponibles, el autocontrol nuevo se corre sobre ellos y se reporta; si no, se dice. Mutación: quitar `set_role:tenant` de una muestra sintética → falla |
  | 4 | T-B911, sonda de `pg_stat_activity` (la intermitencia apareció en la fila de cancelación con el SMTP retenido) | Hallazgo de implementación: la ausencia de conexiones después de que `runServe` vuelve se observa con reintentos hasta un plazo, no con una sola lectura de `pg_stat_activity` | La tarea no cambia. *(Corregido en la decimoquinta revisión: decía que T-B911 ya lo pedía "durante al menos 500 ms", que es otra verificación, la de que `runServe` no vuelve mientras el SMTP retiene.)* |
  | 5 | Cierre | `make check` en verde; paréntesis de la entrada de la Fase 9 con el SHA final | — |

  El desarrollador no edita texto de diseño (descripciones de tareas, reglas, mutaciones). Si encuentra uno incorrecto, lo reporta en su entrada de estado y lo corrige el arquitecto. La corrección de T-B903 de `8ca9dfb` queda ratificada en la parte B.

- **Decimoquinta revisión (2026-10-10, *Accepted*: aprobada por el usuario el 2026-10-10)**: pendientes no bloqueantes de la revisión final de código del PR fdelillo/crm#17 (Fase 9, mergeado en `main` en `b945373`; plan §18, decimoquinta tanda). Van en un PR chico **solo de tests y texto**, en una rama nueva desde `main` (`test/001-phase-9-followups`). No cambian el código de producción, el contrato, `data-model.md` ni los invariantes. Los textos de diseño de esta revisión (regla (4), T-B910, T-B911, §B-5, fecha de la Fase 9) ya están aplicados: el desarrollador no los edita. Orden, con `make check` en verde después de cada paso:

  | Orden | Tarea | Qué se agrega | Red o caracterización | Mutaciones que lo protegen |
  |---|---|---|---|---|
  | 1 | T-B801, regla (4) | Ningún archivo no-test de `cmd/crm` declara parámetros de tipo: ningún `*types.TypeName` de `info.Defs` tiene tipo `*types.TypeParam`. La violación nombra archivo, línea y regla (4) | Red: hoy (r), (s) y (t) pasan el chequeo de tipos y dan 0 violaciones. Si alguna no pasa el chequeo de tipos o ya da una violación de la regla (4), se reporta como caracterización y la mutación no se ajusta sin consultar. El código real sigue en verde: `cmd/crm` no declara genéricos | (r), (s) y (t) → regla (4). Siguen fallando (a) a (q) y los controles de alias, `struct` detrás de puntero y restricción. En verde: `_ = slices.Index([]string{}, "")` en `runServe` (genérico de otro paquete) |
  | 2 | T-B911, sonda de conexiones de runtime | Control positivo `count ≥ 1` inmediatamente antes del disparador, observado con reintentos hasta el plazo. `GET /readyz` → `200` en el arranque | Caracterización sobre el código: las cuatro filas siguen en verde. Red sobre la sonda: hoy, con el `application_name` desalineado, las cuatro filas pasan | Sonda desalineada → fallan las cuatro filas (control positivo). Quitar `defer pool.Close()` de `runServe` → fallan las cuatro filas (desaparición). Siguen las cuatro mutaciones de T-B911 |
  | 3 | T-B910, autocontrol del tracer | Casos sintéticos: rechazada sin `rollback`; rechazada con `commit` en lugar de `rollback`; etiquetas de rechazada con `db.ErrCanceled`, con `db.ErrPrivilege` y con un error sin centinela. Control de precisión: `db.ErrUnavailable` envuelto con `%w` se acepta | Caracterización: `sampleIntervals` ya los rechaza (paso 3 de la decimocuarta parte B). Si alguno se acepta, es Red y se reporta | Aceptar cualquier error como rechazo → fallan los tres de error distinto de `503`. No exigir `rollback` en una rechazada → falla "sin `rollback`". Aceptar `commit` o `rollback` como cierre de una rechazada → falla "con `commit` en lugar de `rollback`". No se repite el bench |
  | 4 | Cierre | `make check` en verde. `go test -tags=bench -run TestBenchTracerFullSetControls ./internal/testsupport/phase9bench/` en verde (fuera de `make check`; no usa contenedor). `go test -race -tags=integration -run TestPhase9RunServe -count=20 ./cmd/crm` en verde. Entrada de estado con "checkpoint completo en `<SHA>`" | — | — |

  **Paso 1 completo (2026-10-12) — T-B801, regla (4)**: Red observado: (r), (s) y (t) pasan el chequeo de tipos y dan 0 violaciones antes del cambio. El guard ahora rechaza cada `*types.TypeName` de `info.Defs` con tipo `*types.TypeParam`, nombrando archivo, línea y regla (4). Las tres mutaciones dan la falla esperada; se aplican a copias de las fuentes, sin dejar cambios de producción. Siguen detectándose (a) a (q), las cinco mutaciones originales y los controles de alias, struct detrás de puntero y restricción. Control positivo `_ = slices.Index([]string{}, "")` en una copia de `runServe`: verde. `make check` completo verde, lint 0 issues. Evidencia local: `/tmp/crm-revision15-evidence/step1-red.log`, `step1-guard-green.log`, `step1-check.log`. Desvío del harness: el primer fixture de (r) tenía un import `io` innecesario; se corrigió ese import sin ajustar la mutación de diseño y se volvió a observar Red. El primer intento de validación quedó bloqueado por la caché Go; se repitió con acceso autorizado a caché y Docker. Sin desvíos de diseño.

  **Paso 2 completo (2026-10-13) — T-B911**: Red de la sonda observado: el application_name desalineado dejaba las cuatro filas en verde antes del control positivo. Ahora el arranque exige `GET /readyz` → 200; inmediatamente antes del disparador se observa count ≥ 1, y después del retorno count = 0, ambos con reintentos cada 20 ms hasta 3 s, sin sleep fijo. Mutaciones aplicadas y restauradas individualmente: nombre desalineado → fallan las cuatro filas por el control positivo; sin `defer pool.Close()` → fallan las cuatro por desaparición; sin stopServers API → fila 1; sin stopServers métricas → fila 2; sin workerDone → fila 3; return nil → filas 1 y 2. Todas dieron la falla esperada. El harness de la mutación sin espera retira también el import time que queda sin uso; no cambia la mutación ni el diseño. `make check` completo verde (167,243 s), lint 0 issues. Evidencia y restauraciones: `/tmp/crm-revision15-evidence/step2-*.log`, `runs.jsonl` y `check-step2.log`. Sin cambios de producción retenidos ni desvíos de diseño. PR #18 abierto como borrador inmediatamente después del primer push (43eeacc); el bloqueo del índice Git retrasó el commit y push del paso 1 (90fca0e).

  **Paso 3 completo (2026-10-13) — T-B910**: caracterización confirmada: sampleIntervals rechaza una muestra sin rollback, con commit en lugar de rollback y con db.ErrCanceled, db.ErrPrivilege o error sin centinela; acepta db.ErrUnavailable envuelto con %w. Tres mutaciones aplicadas y restauradas: aceptar cualquier error → fallan los tres casos de error no-503; no exigir rollback → falla sin rollback; aceptar commit o rollback como cierre → falla commit en lugar de rollback. Todas dieron la falla esperada. El autocontrol y el tracer original quedan intactos; solo se agregan casos sintéticos. El primer make check detectó copylocks en los fixtures nuevos: se construyen muestras nuevas sin copiar sync.Mutex, y caracterización y mutaciones volvieron a verificarse. `make check` final completo verde (11,676 s), lint 0 issues. Evidencia: `/tmp/crm-revision15-evidence/step3-*.log`, `check-step3.log` (falla de lint), `check-step3-final.log` y `runs.jsonl`. No se repitió el bench. Sin desvíos de diseño.

  **Paso 4 completo (2026-10-13) — Cierre**: `make check` completo verde (5,246 s), lint 0 issues; `go test -tags=bench -run TestBenchTracerFullSetControls ./internal/testsupport/phase9bench/` verde, solo autocontrol sintético, sin contenedor ni benchmark; `go test -race -tags=integration -run TestPhase9RunServe -count=20 ./cmd/crm` verde (80 filas; paquete 36,219 s). Todas las mutaciones de los pasos 1 a 3 dieron la falla esperada y quedaron restauradas. Comparación con 43eeacc: solo cuatro archivos de test y estas cuatro entradas de estado; texto de diseño intacto. Evidencia: `/tmp/crm-revision15-evidence/check-step4.log`, `step4-tracer.log`, `step4-serve-count20.log` y `runs.jsonl`. checkpoint completo en `4929565587600e2e81b042415be107c06c4075b3` (commit de código probado; el commit de este paso solo registra el cierre). PR #18; se publica sin rebase ni force-push y permanece borrador hasta que el CI del SHA final esté verde. Sin desvíos de diseño.

  **Corrección post-revisión (2026-10-13) — PR #18**: el test de (r), (s) y (t) exige el diagnóstico específico de parámetros de tipo de la regla (4), comprueba las anclas de listenType en env, flag.NewFlagSet e imports, y declara los imports en la tabla. Comprobación en copia: sin la cláusula nueva y con listenType desalineado, (s) y (t) pasan en el test anterior y fallan en el corregido por "mutation did not change sources"; sin la cláusula sola, ambos fallan por ausencia del diagnóstico específico; con el ancla de flag desalineada, ambos fallan por fuente intacta. Todas las copias restauradas byte por byte; guard completo en verde. La sonda conserva el último count al vencer probeCtx: consulta forzada a timeout falla con count=0, sin "context deadline exceeded", y se restaura. `make check` completo verde, lint 0 issues; `go test -race -tags=integration -run TestPhase9RunServe -count=5 ./cmd/crm` verde (20 filas). Validación local con cachés bajo /tmp y Ryuk deshabilitado, como en las corridas previas. Evidencia: `/private/tmp/crm-pr18-post-review-evidence/`. Un único commit de los dos tests y esta línea de estado, sin cambios de producción ni de diseño.

  El desarrollador no edita texto de diseño (descripciones de tareas, reglas, mutaciones). Si encuentra uno incorrecto, lo reporta en su entrada de estado y lo corrige el arquitecto. La aprobación es el merge del PR: la entrada nunca dice "aprobado".

- **Decimosexta revisión (2026-10-12, *Accepted*: aprobada por el usuario el 2026-10-12)**: respuesta del arquitecto a la auditoría de seguridad de `b945373` (plan §18, decimosexta tanda; detalle en [`revision-16-auditoria.md`](revision-16-auditoria.md)). Nueva **Fase 10** (T-B1001 a T-B1010), en una rama nueva desde `main` después del merge de la decimoquinta (`fix/001-phase-10-security`). Orden, con `make check` en verde después de cada paso:

  | Orden | Tareas | Qué | Red |
  |---|---|---|---|
  | 1 | T-B1001, T-B1002 | Revalidación del actor (DD-44) | Hoy fallan S1, S2 y H1; `TestRoleChangesAndLastAdmin` cambia (afirmaba el hueco) |
  | 2 | T-B1003, T-B1004 | Cupo del hasher antes de la conexión (DD-45) | Hoy H1 da `AcquiredConns() == 2`; se adaptan los hashers instrumentados |
  | 3 | T-B1005, T-B1006 | Cupos de invitación (DD-48) y `ratelimit.MiddlewareBy` | Hoy Q2 y Q6 dan `201` |
  | 4 | T-B1007, T-B1008 | Cupo global de registros (DD-49) | Hoy G2 da `422` |
  | 5 | T-B1009, T-B1010 | Invitar con email verificado (DD-46, opción B) y enmienda H-16 | Hoy V1 da `201` |
  | 6 | Cierre | Checkpoint de la Fase 10 | — |

  El paso 5 va último para poder sacarlo sin rehacer nada. El desarrollador no edita texto de diseño; la aprobación es el merge del PR.

  **Enmienda H-16 (2026-10-13, *Accepted*: decisión del usuario)**: sin cupo por usuario, el reenvío de la verificación responde `429 rate_limited` con `Retry-After` en lugar de `202` sin enviar (plan DD-46 (3); [`revision-16-auditoria.md`](revision-16-auditoria.md) §3.7; `ui.md` §27.2). Cambian V8 y las mutaciones de T-B1009, T-B1010 y la prueba independiente de la Fase 10. El orden de los pasos no cambia y el contrato sigue en v0.5.0. Hoy V8b da `202` y encola (Red).

  **Paso 1 completo (2026-10-14) — T-B1001, T-B1002 (DD-44)**: Red observado antes de implementar: S1, S2, S3, S4, S5, S6 y S8 fallan en `TestActorRevalidationUnderTenantLock` (A vuelve a `admin`, se reactiva, invita; S4 da `ErrLastAdmin` porque B es el único admin activo; S8 da `ErrEmailTaken`), H1 y H2 dan `200` en `TestActorRevalidationHTTP`, y `TestRoleChangesAndLastAdmin` falla en la línea cambiada (`ErrLastAdmin` en lugar de `authz.ErrForbidden`). S7 es control y pasa. Implementado: `sessionValid` (regla única compartida con `ResolveSession`), `requireActor` en la sentencia siguiente a `LockUsersTenant` de `Invite` y de `withManagedUser`, log `WARN` `security_event=actor_revalidation_failed` con `reason`, y el mapeo de `ErrUnauthenticated` (`401` con la cookie borrada) y `authz.ErrForbidden` (`403`) en `writeUserError`. Mutaciones, cada una aplicada, vista fallar y restaurada: quitar la revalidación de `withManagedUser` → fallan S1, S2, S4 (y también S5, S6); revalidar antes de `LockUsersTenant` → S1, S2 (y también S4); revalidar solo el rol → S2, S4, S5; quitarla de `Invite` → S3, S8 (y también S6); quitar el mapeo de `writeUserError` → H1, H2. `usersFixture` arma el `Principal` con `SessionID = company.Rows["sessions"]`. **Desvíos y observaciones**: (1) H2: reactivar no lee el body, así que el body que se bloquea en el primer `Read` no retiene ese request; H2 lo retiene con un `TxRunner` de prueba que frena la primera `InTenantTx` posterior a `Authenticate` (después de la autorización, antes de la transacción del servicio); H1 usa el body, como dice la tarea. (2) Dos tests más cambian por DD-44 y la tarea solo lista `TestRoleChangesAndLastAdmin`: `TestConcurrentUserOperations` (el administrador que pierde la carrera ahora recibe `authz.ErrForbidden` en `demote` y `ErrUnauthenticated` en `deactivate`, no `ErrLastAdmin`; la cantidad de éxitos y la invariante de último administrador siguen igual; el `Principal` del invitado aceptado sale de `AcceptInvitation`) y `TestAdministratorSelfDeactivationAndRestoration` (la autodesactivación revoca la sesión del fixture, así que el administrador restaurado actúa con una sesión nueva de `CreateSession`). En `TestRoleChangesAndLastAdmin` se conserva la comprobación de `ErrLastAdmin` con el `Principal` de `u`. (3) Los tests nuevos de `internal/app` marcan como enviados sus mensajes pendientes al terminar: `TestPhase2EnqueueAndDeliverToMailpit` drena el outbox compartido y espera exactamente un mensaje en Mailpit, y `phase10_*` corre antes que `phase2_*` por orden de nombre. `make check` completo verde, lint 0 issues. Validación local con `TESTCONTAINERS_RYUK_DISABLED=true`.

  **Paso 2 completo (2026-10-14) — T-B1003, T-B1004 (DD-45)**: Red observado antes de implementar. P1 a P5 (`internal/platform/password`) fallaron contra un `Acquire` provisorio que devolvía error («not implemented»). Con el `Acquire` real y el `Login` todavía sin cambiar, `TestHasherSeatIsTakenBeforeTheConnection` dio: H1 `AcquiredConns() == 2` y el `ResolveSession` de otra empresa vence a los 250 ms («context deadline exceeded»), H2 y H3 lo mismo con la aceptación y el reset, H4 `AcquiredConns() == 2` con L2 esperando, H5 «Acquire calls: 2, want 1» y H6 sin llegar a esperar el cupo (el login bloqueado salía antes de derivar y el test venció a los 30 s); en todos, el hasher falso registró el uso de `Hasher.Hash`/`Verify`/`VerifyDummy`. Implementado: `Slot` y `Hasher.Acquire` (`Hash`, `Verify` y `VerifyDummy` del `Hasher` toman y sueltan un cupo con el mismo `Slot`), y `Login`, `AcceptInvitation` y `ConfirmPasswordReset` reservan el cupo antes de abrir la transacción y derivan con el `Slot`; el registro no cambia. Adaptados: `gatedLoginHasher` y `gatedResetHasher` sobrescriben `Acquire` y devuelven un `Slot` con la compuerta (ya sin `ctx.Done()`, porque los métodos del `Slot` no reciben contexto; los tests liberan la compuerta con `defer`), y los dos `countingHasher` implementan `Acquire`. Mutaciones, cada una aplicada, vista fallar y restaurada: `Acquire` dentro del callback de `InSystemTx` en `Login` → H1 (y H4, H6); lo mismo en `AcceptInvitation` → H2; en `ConfirmPasswordReset` → H3; `Login` llama a `s.hasher.VerifyDummy(ctx, …)` dentro de la transacción → H1 (el fake falla; también H2, H3, H4 y H6, que retienen el cupo con ese login); `Slot.Verify` vuelve a tomar el semáforo → P1; `Acquire` sin tomar el semáforo (y `Release` sin soltarlo, para no desbalancear) → `TestHashWaitsForAHeldSlot` (P5); `Release` no idempotente → P3. **Observaciones**: (1) en P3 la segunda `Release` va después de que otro `Slot` tomó el único cupo; con la `Release` no idempotente de la mutación, una segunda `Release` anterior a ese `Acquire` bloquearía el test sin fallarlo. (2) `AcceptInvitation` con token vacío vuelve `ErrTokenInvalid` antes de pedir el cupo. (3) El hasher falso de H1 a H6 deja pasar por la compuerta, sin cupo, los métodos del `Hasher` que usara un flujo por error, para que la falla sea inmediata y no un cuelgue. `make check` completo verde, lint 0 issues; `internal/testsupport/fixture/e2e` falló una vez solo por el arranque de Postgres («wait until ready … context deadline exceeded») y pasó al volver a correr el paquete solo.

  **Paso 3 completo (2026-10-14) — T-B1005, T-B1006 (DD-48)**: Red observado antes de implementar, en `TestInvitationQuotas` (router de `BuildAPIRouter`, reloj falso para los limiters, IPs de documentación por `RemoteAddr`): Q1+Q2, Q1b, Q4, Q5 y Q6 dan `201`/`200` donde esperan `429`; Q7 y Q8 pasan hoy (controles negativos: un `403` y un `401` no gastan cupo). Los tests unitarios de `ratelimit.MiddlewareBy` fallaron por compilación (símbolo inexistente). Implementado: `ratelimit.KeyFunc` y `ratelimit.MiddlewareBy` (`Middleware` pasa a ser `MiddlewareBy` con la clave por IP, mismo comportamiento: sin IP → `500`), `tenantKey` en `internal/app/phase6.go` y los dos limiters (10 + 1 cada 6 min por empresa; 20 + 1 cada 3 min por IP) construidos en `BuildAPIRouter`, aplicados con `With` a `POST /users/invitations` y `POST /users/{userId}/reactivate` después de `Authenticate` y `RequirePermission` y antes de decodificar el body. `RegisterUserRoutes` recibe los dos limiters (se adaptaron `phase6_test.go` y `phase6Server`). Mutaciones, cada una aplicada, vista fallar y restaurada: clave por IP en lugar de por empresa → Q1+Q2 (y Q1b, Q6, Q8); clave por usuario → Q1b; limiter después del trabajo y solo en los éxitos → Q1+Q2 (y Q1b, Q4, Q5); `reactivate` sin limiter → Q4; limiter antes de `RequirePermission` → Q7; sin el cupo por IP → Q6. **Decisiones menores**: (1) el cupo por IP corre antes que el de empresa, para que un `429` por IP no gaste el cupo de una empresa (mismo criterio que DD-46 (3) y DD-49); el texto de DD-48 no fija el orden. (2) La «mutación» de «después de decodificar y solo en los éxitos» se aplicó como «el cupo se gasta después del trabajo y solo en los éxitos», porque con la clave por empresa un limiter posterior al decode no se distingue de uno anterior con los bodies de Q1 (el `422` de Q1 es de validación del servicio, no de decodificación). **Tests existentes adaptados**: `TestIsolationHTTPMatrix` (caso `foreign_id`) llamaba al router `api` sin el middleware común, sin dirección de cliente; con el cupo por IP en `reactivate` daba `500` (cableado), así que envuelve `api` con `httpx.ClientIP` como lo hace producción. `make check` completo verde, lint 0 issues.

  **Paso 4 completo (2026-10-14) — T-B1007, T-B1008 (DD-49)**: Red observado antes de implementar, en `TestSignupGlobalQuota` (router de `BuildAPIRouter`, reloj falso, bodies inválidos con `422`): el 31.º registro desde una IP nueva da `422` en lugar de `429` (G2), tanto en la secuencia G1/G2/G3/G5 como en la de G4. Implementado: segundo limiter en `tenant.RegisterRoutes` (30 de ráfaga y 1 por minuto, clave constante, `ratelimit.MiddlewareBy`), construido en `BuildAPIRouter` y aplicado después del de IP y antes de decodificar; la métrica `signup_global_limited_total` (`expvar`, publicada junto a las demás de registro en `tenant/inventory.go`) y el log `WARN` `event=signup_global_limited` con `ip` y sin email. `RegisterRoutes` recibe los dos limiters (se adaptaron los dos servidores de test que la llaman) y `TestPhase9MetricNames` suma la métrica nueva. El runbook y la alerta de ritmo (§12.3, §12.4) ya estaban en el plan: no hay otro artefacto en el repositorio que cambiar. Mutaciones, cada una aplicada, vista fallar y restaurada: clave global por IP → G2 (y G4); cupo global antes que el de IP → G4; cupo global después de validar el body (gasta solo en los registros que se crean) → G2 (y G4); sin la métrica → G2; sin el log → G2. **Observación sobre G4**: tal como está escrito (6 pedidos de una IP *antes* de G1, y «G1 y G2 dan el mismo resultado»), los 5 pedidos de esa IP que sí pasan el cupo por IP gastan 5 de los 30 tokens globales, así que G1 daría `429` en su pedido 26 con una implementación correcta. El test lo implementa como la misma contabilidad: 5 pedidos de una IP más el `429` por IP (el 6.º), 25 pedidos más desde IPs distintas con `422`, y el siguiente da `429` global con la métrica en +1; con el cupo global antes que el de IP el 25.º ya da `429`, que es lo que detecta la mutación. G5 crea una empresa real (con su cupo repuesto) y marca sus mensajes como enviados al terminar, por el mismo motivo que en el paso 1. `make check` completo verde, lint 0 issues.

  **Paso 5 completo (2026-10-14) — T-B1009, T-B1010 (DD-46 opción B, enmienda H-16)**: Red observado antes de implementar (con `identity.ErrEmailNotVerified` ya declarado para que compilen los tests): V1 da `ErrEmailNotVerified` esperado y `nil` obtenido en el servicio y `201` por HTTP; V2 da `ErrEmailTaken` (servicio) y `201` (HTTP); V5 deja `email_verified_at` en `NULL`; V7 da `201` en la invitación del administrador sin verificar; V8b da `202` (y encola) donde espera `429`, y V8f/V8g/V8h fallan por el mismo motivo (sin cupo por usuario, el 4.º pedido de U4 da `202`); el aviso del email de verificación falta en `TestTemplatesReachMailpit` (con Mailpit real, por `docker`). V3, V4, V6 y V9 pasan antes del arreglo (V3 y V4 son controles del camino verificado, V6 y V9 caracterizaciones). Implementado: el gate en `Invite` con la fila de `requireActor` (después de DD-44 y antes de `FindInvitedEmail`), `ErrEmailNotVerified` → `httpx.CodeEmailNotVerified` en `writeUserError` (el código ya estaba en `main`), `SetResetPassword` completa `email_verified_at` con `COALESCE` (`sqlc generate`), el aviso en `email_verification.txt` y `.html`, y el cupo por usuario del reenvío: un `ratelimit.Limiter` de 3 de ráfaga y 1 cada 20 min, construido en `BuildAPIRouter` y pasado a `RegisterRecoveryRoutes`, que lo aplica con `ratelimit.MiddlewareBy(limiter, userKey)` después de `ratelimit.Middleware(verificationLimiter)` y de `identity.Authenticate`; `userKey` (`internal/app/phase5.go`, no exportada) devuelve `Principal.UserID` y sin `Principal` responde `500`. `ResendEmailVerification` no cambia. Mutaciones, cada una aplicada, vista fallar y restaurada: sin el gate → V1, V2, V7; el gate después del `INSERT` → V1 (HTTP) y V2; el reset no verifica → V5, V7; el reset pisa un `email_verified_at` existente → V6; sin el cupo por usuario → V8a a V8e, V8f/V8g y V8h (el primer fallo es V8b); el cupo responde `202` sin enviar → V8a a V8e, V8f/V8g y V8h; clave por IP → V8a a V8e, V8f/V8g y V8h; clave por empresa → V8d; `Retry-After` fijo de 20 min → V8a a V8e (V8c espera `900`) y V8f/V8g; orden `Authenticate` → cupo por usuario → cupo por IP → V8f/V8g; el cupo después de mirar `email_verified_at` (cuenta solo los envíos) → V8h; el `429` después de llamar al servicio → V8a a V8e (V8b). **Fixtures y tests existentes adaptados**: `usersFixture` confirma el email del administrador (y `unverifiedFixture` es la misma empresa antes de eso); `usersSignup` y `phase7Handler` confirman el email del fundador con el enlace del outbox, y `phase6Server` registra las rutas de recuperación para que `usersSignup` use la ruta real; `TestInvitationPreviewAcceptanceAndInvalidTokens/wrong_purpose` borra `email_verified_at` antes del reenvío (el reenvío solo emite un enlace a un usuario sin verificar); `fixture/e2e` verifica al administrador antes de invitar y, al terminar, lo deja sin verificar en las dos empresas, porque los casos `verification_confirm` y `verification_resend` de la Fase 8 necesitan un enlace pendiente de un usuario sin verificar; los dos tests que invitan con el administrador (el caso `invite` de la matriz de aislamiento y la fila `POST /users/invitations` de la matriz de permisos) lo verifican con `Scenario.VerifyAdmin`. `TestPhase9MetricNames` sin cambios en este paso. **Observación**: V7 y V8 se implementaron en `internal/app` (HTTP + servicios sobre `BuildAPIRouter`), donde están el registro, el reset y el router real; V1, V2, V3, V4, V5, V6 y V9 también están a nivel servicio en `internal/identity`. `make check` completo verde, lint 0 issues.

  **Paso 6 completo (2026-10-14) — Cierre**: `make check` completo verde sin caché (`GOFLAGS=-count=1`: 2 min 19 s; lint 0 issues; 54 paquetes con `ok`). Prueba independiente con `crm serve` real (binario compilado de este árbol, `TRUSTED_PROXIES=127.0.0.1/32`, `X-Forwarded-For` de documentación), sobre Compose con proyecto propio (`-p crm-phase10`, Postgres en `127.0.0.1:55432` porque el `5432` lo ocupa otro contenedor ajeno; Mailpit y MinIO con sus puertos de `compose.yaml`) y Mailpit real: (1) un administrador recién registrado invita y recibe `403 email_not_verified`; pide el reenvío 3 veces (`202`, 3 emails nuevos en Mailpit: 1 del registro más 3 = 4) y el 4.º da `429 rate_limited` con `Retry-After: 1199` y sin email nuevo; confirma su email con el enlace del último mensaje (`204`), invita y recibe `201`; el email de verificación real trae el aviso nuevo. (2) El mismo administrador sigue invitando: la ráfaga de 10 se agota en la novena invitación posterior al `201` (`429` con `Retry-After: 356`), porque el cupo cuenta éxitos y rechazos y el `403` de antes ya había gastado un token (2 + 8 = 10 tokens); la lectura «10 veces más y la 11.ª» de la prueba independiente no coincide con eso, sin cambiar el diseño (DD-48 dice que cuenta rechazos). (3) 31 registros con body inválido desde 31 IPs distintas: los 30 primeros dan `422`, el 31.º da `429` con `Retry-After: 60` y `signup_global_limited_total` pasa de 0 a 1 en `/debug/vars`, con el log `WARN` `event=signup_global_limited`; se esperaron 130 s antes para devolver los 2 tokens que gastaron los registros de la preparación. (4) Con dos administradores A y B de otra empresa, B baja a A (`200`) y el siguiente request de A a `/users`, con la misma cookie, da `403 forbidden`. La concurrencia de DD-44 y DD-45 no se reprodujo a mano (la prueban T-B1001 y T-B1003). La primera vez que se corrió el guion falló la preparación de (4) por un error de comillas del guion (no del servidor) y el bucket global quedó agotado por los 31 registros; se reinició `crm serve` (los cupos son en memoria) y se corrió de nuevo todo el guion, que es lo que se informa. Los contenedores y volúmenes de Compose se bajaron al terminar. Todas las mutaciones de los pasos 1 a 5 dieron la falla esperada y quedaron restauradas (ninguna copia `.mutbak` pendiente). Texto de diseño intacto: solo cambian código, tests, los queries de `identity/store` (`SetResetPassword`), las dos plantillas de `email_verification` y estas entradas de estado. checkpoint completo en `4d2dda764b932e1b6d69d42ceff9e9337d93546d` (commit de código probado; el commit de este paso solo registra el cierre). PR #20; se publica sin rebase ni force-push y permanece borrador hasta que el CI del SHA final esté verde.

  **Aclaraciones post-implementación (2026-10-14, *Accepted*: aprobadas por el usuario el 2026-10-14)**: respuesta del arquitecto a las observaciones de los pasos 1 a 6 y a la revisión del PR #20. Corrigen el texto de diseño; no cambian valores, contrato (sigue v0.5.0) ni código de producción. (1) **G4** (T-B1007): los pedidos de una IP que pasan su cupo gastan cupo global; G4 se reescribe con la contabilidad que ya implementa el test (5, el `429` por IP, 25 y el `429` global). (2) **Prueba independiente**: el `403 email_not_verified` gasta cupo de invitación, porque DD-48 corre antes del servicio y cuenta rechazos, y el gate no puede ir antes del cupo sin leer la verificación fuera del lock de la empresa (INV-37). El texto pasa a «8 más y la 9.ª»; Q7 aclara qué `403` no gasta. (3) **Orden de los cupos de DD-48**: primero IP, después empresa (DD-48, diagrama de invitar, T-B1006). (4) **Mutación de Q2**: se separa en «después de decodificar» y «solo en los éxitos». (5) **H2** (T-B1001): se retiene con un `TxRunner` de prueba, porque `reactivate` no lee body. (6) **Tests existentes que cambian**: se registran en T-B1001, T-B1006, T-B1008 y T-B1009; todos son consecuencia del diseño. (7) **Outbox compartido**: regla nueva en las convenciones (un test que corre el `Dispatcher` no asume un outbox vacío). (8) **`fixture/e2e`**: el admin termina sin verificar y `Scenario.VerifyAdmin` lo verifica para invitar (Fixture común de la Fase 8 y T-B1009). (9) **M-D1** (revisión del PR #20): las filas de concurrencia de T-B603 y T-B604 esperaban `ErrLastAdmin`, que DD-44 reemplazó por `authz.ErrForbidden` y `ErrUnauthenticated`; se corrigen. Con eso, `protectLastAdmin` ya no se ejercitaba bajo concurrencia: T-B1001 suma S9 y S10 (cada admin se aplica la operación a sí mismo; el perdedor pasa la revalidación y recibe `ErrLastAdmin`). La variante «A baja a B ∥ A se baja a sí mismo» se descartó porque, según el orden, da `authz.ErrForbidden`. **Cambios de test aprobados (C1 a C3)**: Q1 con un JSON mal formado (`400`); Q6 extendido para fijar el orden IP → empresa; `TestPhase2EnqueueAndDeliverToMailpit` con destinatario único, `RunOnce` hasta que su mensaje queda `sent` (con tope) y búsqueda en Mailpit solo de ese mensaje. **Lo hace el desarrollador en esta rama**: C1, C2 y C3; S9 y S10 de T-B1001; M-I1 (`settleOutbox` deja de tragar su error y falla el test en el `Cleanup`); M-I2 (S1 y S2 afirman el log `WARN` `security_event=actor_revalidation_failed` con `reason` = `permission` y `status`); los nits de la revisión. Su entrada de estado reporta, cada una con el caso que falla: limiter después de decodificar → Q2; empresa antes que IP → Q6; sin `protectLastAdmin` en `setUserRole` → S9; sin `protectLastAdmin` en `Deactivate` → S10; sin `LockUsersTenant` en `withManagedUser` → S9, S10. Para C3, en lugar de una mutación, reporta una comprobación: con un mensaje pendiente de otra empresa creado antes y sin `settleOutbox`, el test de la Fase 2 sigue en verde. `revision-16-auditoria.md` §5.4 y §6.5 quedan como registro de la propuesta original; las tablas vigentes son las de la Fase 10.

  **Corrección post-revisión (2026-10-14) — PR #20**: solo tests, más los nits de producción listados. Red: S9 y S10 pasan sin cambio de producción (caracterizan código correcto: el perdedor pasa la revalidación y recibe `ErrLastAdmin`), y quedan protegidos por mutaciones; Q1 con el `400`, Q6 extendido, S1/S2 con el log y el test unitario del `Slot` ya liberado pasan con el código actual, protegidos por las mutaciones de abajo. Mutaciones, cada una aplicada, vista fallar y restaurada: limiter después de decodificar → Q2 (también Q1b, Q4, Q5, Q6); cupo de empresa antes que el de IP → Q6; sin `protectLastAdmin` en `setUserRole` → S9; sin `protectLastAdmin` en `Deactivate` → S10; sin `LockUsersTenant` en `withManagedUser` → S9 y S10 (también S1, S2, S4); borrar el `WarnContext` → S1 y S2; `reason` fijo `session` → S1 y S2; quitar la comprobación `released` de `Slot.Hash` → `TestSlotFailsClosedAfterRelease`. Comprobación de C3 (sin mutación): con `settleOutbox` anulado, es decir con mensajes pendientes de otras empresas en el outbox compartido, el paquete `internal/app` completo pasa, incluido `TestPhase2EnqueueAndDeliverToMailpit`; restaurado. La API de Mailpit permite filtrar (`/api/v1/search?query=to:<destinatario>`, con `messages_count`). Cambios: `settleOutbox` falla el test en el `Cleanup` si no puede marcar los mensajes (M-I1); `slot` falla cerrado después de `Release` (`password.ErrSlotReleased`; `VerifyDummy` no hace nada); `ConfirmPasswordReset` corta con `ErrTokenInvalid` ante token vacío antes del `Acquire`; el chequeo de que el evento no lleva email usa ahora un body con email; comentarios en inglés, `requireRateLimitedProblem` sin parámetro sin uso, `requireProblem` renombrada `requireRetryAfter` (solo mira `Retry-After`), `nowNow` → `now`, y el comentario de `fixture/e2e` sobre el administrador sin verificar con invitados. `make check` completo verde sin caché (`GOFLAGS=-count=1`), lint 0 issues. Código probado en `3d941bdab9c7ab51544ffbe6d77da25efdffcf59`; el commit siguiente solo registra esta entrada.

- **Renombre por funcionalidad (2026-10-14, *Accepted*: aprobado por el usuario el 2026-10-14)**:
  archivos, tests, helpers y el paquete del bench nombrados por fase, revisión o id de caso pasan a
  nombrarse por funcionalidad (tabla en "Renombre por funcionalidad (2026-10-14)"; regla en las
  convenciones). Renombres: cinco archivos de producción de `internal/app` (`routes_*.go`), unos 40
  archivos de test, identificadores de test (incluida la tabla C, ids de caso), `phase9bench` →
  `perfbench` con sus variables de entorno `PHASE9_BENCH_*` → `PERFBENCH_*`, cadenas de fixture y
  los comentarios que quedarían falsos. **Único cambio de lógica (de test)**: el diseño del renombre
  encontró que `TestPhase2EnqueueAndDeliverToMailpit` depende del orden de los archivos (corre
  `RunOnce` con tope y su mensaje sale último entre los pendientes vencidos que dejan otros tests;
  si su archivo ordenara después de `isolation_*`, fallaría). El usuario decidió corregir el test en
  este mismo PR en lugar de elegir un nombre que conserve el orden: el test pasa a no depender de
  los pendientes ajenos (p. ej., su mensaje con `next_attempt_at` anterior a todos, o marcando los
  pendientes ajenos como hacen los tests de shutdown y de `runServe`; lo elige el desarrollador).
  Además: comentarios de trazabilidad (`// T-Bnnn (…): …`) en cada `Test*` renombrado, la regla en
  las definiciones de `backend-developer`, `frontend-developer` y `code-reviewer`, y el árbol de
  plan §11. Rama `refactor/001-feature-names` desde `main`. Commits: `git mv` puro (similitud 100 %),
  identificadores y comentarios, el arreglo del test, y documentación. Verificación: la lista de
  `go test -list` es la misma salvo los renombres; `make check` en verde sin caché;
  `go test -race -tags=integration -count=1 -shuffle=on ./internal/app/` en verde (al menos 3
  semillas); `go test -tags=bench -run TestBenchTracerFullSetControls ./internal/testsupport/perfbench/`
  en verde; grep sin `[Pp]hase[0-9]`, `PHASE9` ni `[Rr]evision1[345]` en `*.go` fuera de los usos de
  dominio.

  - **Renombre completo (2026-10-14)**: hecho en la rama `refactor/001-feature-names` (PR #21,
    borrador), en tres commits de código y sin tocar texto de diseño más que esta entrada.
    (1) `git mv` puro de los 5 archivos de producción y 34 de test de las tablas A y B más el
    directorio `phase9bench` → `perfbench` (4 archivos): 43 renombres, todos R100 en
    `git show --stat -M`. (2) Identificadores de las tablas B y C, cadenas de fixture
    (`"mailpit-"`, `"mailpit-token"`, `"run-serve-"`, `"@reprovision.test"`), `PERFBENCH_*`,
    `package perfbench_test`, los comentarios que quedaban falsos y el comentario de
    trazabilidad `// T-B…` en cada `Test*` renombrado (más todos los de `users_*`, `tenant_*` e
    `isolation_*` de `internal/app`); `settleOutbox` pasa a describirse como cortesía.
    (3) `TestOutboxDeliversEmailToMailpit`: su mensaje lleva `next_attempt_at = 1970-01-01`
    (UPDATE como superusuario tras encolarlo), así que `LockDueMessage` (orden por
    `next_attempt_at, id`) lo toma primero sin importar los pendientes ajenos ni el orden de
    los archivos; el bucle con tope de 50 `RunOnce` se conserva como red de seguridad.
    Verificación (código en `45efe7a`): con el archivo renombrado a `zz_…` (ordena último),
    `go test -race -tags=integration -count=1 ./internal/app/` en verde; con
    `-shuffle=1`, `-shuffle=20261014` y `-shuffle=777` en verde. `go test -list` (sin tags, con
    `integration` y con `bench`) antes (`e8112b7`) y después: idénticas una vez aplicados los
    renombres de las tablas B y C. `make check` con `GOFLAGS=-count=1` en verde (lint 0 issues);
    `go test -tags=bench -run TestBenchTracerFullSetControls ./internal/testsupport/perfbench/`
    en verde; `grep -rnE --include='*.go' '[Pp]hase[0-9]|PHASE9|[Rr]evision1[345]' .` sin
    resultados; `gofmt -l` vacío; todo `*_integration_test.go` lleva `//go:build integration`.
    Quedan `Phase 1` en comentarios de `db/bootstrap`, `testsupport/pgtest` y `sqlcspike`
    (con espacio, fuera del patrón y de las tablas; no se tocaron). Pendiente de revisión.

    - **Seguimiento de la revisión del PR #21 (2026-10-14)**: rama `chore/001-naming-followups`,
      solo comentarios, nombres y un helper de test; sin cambios de producción ni de texto de
      diseño más que esta entrada. (1) Comentario de `TestHeldTenantLockDoesNotBlockAuthFlows`
      corregido (no hay `AcceptInvitation`: R1 y R2 son pedidos de reset de un usuario activo y
      de uno `invited`, R4 es login). (2) Reescritos en presente los comentarios que contaban
      historia en `pgtest`, `db/bootstrap` (dos) y `sqlcspike`; ya no queda `Phase 1` en
      ningún `*.go`. (3) `newUnverifiedCompany` devuelve `signupFounder` (solo el administrador A);
      `twoAdminCompany`, con B, lo arma `newCompany`. (4) `queries.sql` dice "Phase-one routing
      lookup" y `queries.sql.go` se regeneró con sqlc. (5) Nits: doc duplicada de
      `queryrules_test.go`, comentarios de `tenant_integration_test.go`, `serve_router_env_test.go`
      (import de `C`), trazabilidad de `cancellation_errors`, `serve_metrics_bind` y
      `metrics_integration_test.go`. `TestOutboxDeliversEmailToMailpit` actualiza
      `next_attempt_at` con `runner.InTenantTx` (`crm_tenant` tiene UPDATE en `outbox_messages`,
      migración 00006), sin superusuario. Verificación: con el archivo renombrado a `zz_…`,
      `go test -tags=integration -count=1 ./internal/app/` en verde y el test de Mailpit en
      verde; archivo restaurado. (6) `TestSlotFailsClosedAfterRelease` cuenta las llamadas a
      `derive` de un `newHasher(1, params, derive)` y afirma 0 tras `Release` (Hash, Verify y
      VerifyDummy). Mutación: quitar el guard `released` de `VerifyDummy` hace fallar el test
      ("a released slot derived 1 times"); restaurado. `make check` con `GOFLAGS=-count=1` en
      verde; `gofmt -l` vacío; `grep -rnE --include='*.go' '[Pp]hase ?[0-9]' .` sin resultados.
      Pendiente de revisión.

- **Decimoséptima revisión (2026-10-14, *Accepted*: aprobada por el usuario el 2026-10-14)**: govulncheck en CI (ADR-026; plan §18, decimoséptima tanda). Nueva **Fase 11** (T-B1101), en `chore/001-vulnerability-scan` desde `main` (`c7692bd`), en un solo PR (el diseño va en el primer commit de la rama). Cierra la unidad bloqueada de la auditoría: la entrada de cierre informa el estado de `go.sum` (niveles símbolo, paquete y módulo) y el de `tools.sum` (modo binario). Si la primera corrida encuentra algo alcanzable que tiene corrección, se corrige en el mismo PR. Si no tiene corrección, el desarrollador frena y lo reporta, y el PR queda en borrador. También frena y reporta, sin tocar `.golangci.yml` ni el código, si golangci-lint no compila o da otro resultado con el `x/tools` que trae govulncheck. El desarrollador no edita texto de diseño; la aprobación es el merge del PR.

  - **Fase 11 completa (2026-10-14)**: T-B1101 en `chore/001-vulnerability-scan`. Checkpoint completo en `5fc46b7` (`make check` con `GOFLAGS=-count=1` en verde y 0 issues de lint sin tocar `.golangci.yml`; `make vuln` en verde). Pendiente de revisión.
    - **Pasos 1 a 4**: `tools.mod` con `tool golang.org/x/vuln/cmd/govulncheck` v1.9.0. Suben `x/tools` v0.50.0 → v0.52.0, `x/mod` v0.41.0 → v0.42.0, `x/sync` v0.23.0 → v0.24.0, `x/sys` v0.48.0 → v0.49.0 y, no previstos, `x/net` v0.59.0 → v0.61.0 y `x/text` v0.42.0 → v0.43.0; se suman `x/telemetry` (v0.0.0-20261010193011-f71dc92da45e) y `x/vuln` v1.9.0. Target `make vuln` con `VULN_DIR`, `.github/workflows/vulncheck.yml` según ADR-026 §5 y README.
    - **Paso 5 (a), primera corrida**: `make vuln` terminó con `Error 3`: 14 hallazgos alcanzables (nivel símbolo). Librería estándar con `go1.27.1`, corregidos en go1.27.2: GO-2026-6613, 6608, 6607, 6605, 6600, 6599, y los cinco de HTTP/2 (GO-2026-6617, 6612, 6611, 6610, 6603) que también están en `golang.org/x/net` v0.58.0 (corregido en v0.60.0). `golang.org/x/crypto` v0.55.0: GO-2026-6355 y GO-2026-6354 (corregidos en v0.56.0). `github.com/moby/go-archive` v0.2.0: GO-2026-6253 (corregido en v0.3.0, alcanzable desde `internal/testsupport/pgtest`). Todos tenían corrección y se arreglaron en este PR (ADR-026 §4): `toolchain` go1.27.1 → go1.27.2 en `go.mod` y `tools.mod` (I-2); `x/net` v0.60.0, `x/crypto` v0.57.0 (la pide `x/net` v0.60.0; v0.56.0 no alcanza), `go-archive` v0.3.0, y por `go mod tidy` `moby/sys/user` v0.4.1, `x/sys` v0.48.0 y `x/text` v0.42.0 en `go.mod`. Después: `make vuln` termina en 0, "No vulnerabilities found", con Go go1.27.2 y govulncheck v1.9.0.
    - **Paso 5 (b), informe de `go.sum`** (con los arreglos aplicados): símbolo, 0 hallazgos. Paquete: 0 hallazgos. Módulo: 1 hallazgo, GO-2026-5932 (`golang.org/x/crypto` v0.57.0, paquete `openpgp`, sin corrección): el código no importa `openpgp`, así que no es alcanzable ni requiere acción. El comando del diseño (`-scan module ./...`) no sirve: govulncheck dice "patterns are not accepted for module only scanning" (código 2), y `-scan module` a secas falla en la raíz del repo porque ahí no hay archivos Go (código 1). Se corrió sobre una copia del árbol en el directorio temporal, con un `main.go` que importa en blanco todos los paquetes no `main`, para que el análisis cubra los 79 módulos del grafo. Terminó con código 3 por ese único hallazgo.
    - **Paso 5 (c), informe de `tools.sum`** (`govulncheck -mode binary` sobre `sqlc` y `golangci-lint` compilados desde `tools.mod`, fuera del repo): `golangci-lint`, 0 hallazgos (código 0). `sqlc`, código 3: GO-2026-6443 (`google.golang.org/grpc` v1.83.1, corregido en v1.83.2; símbolo `transport.http2Server.HandleStreams`) y, a nivel paquete, GO-2026-6094 (`github.com/google/cel-go` v0.28.0, corregido en v0.30.0). Son herramientas de desarrollo fuera del alcance (ADR-026 §2); solo se informan. `golangci-lint` compila y su resultado no cambió con el `x/tools` nuevo.
    - **V1 a V5** (módulos temporales fuera del repo; "make" = código de salida de `make`, que es 2 cuando el comando falla): V1 (`x/text` v0.3.6, `language.Parse`): `Error 3`, GO-2021-0113 con la traza `main` → `language.Parse` (make 2). V2 (misma versión, solo `x/text/width`; `go list -deps` confirma que no llega a `language`): 0, con vulnerabilidades en módulos requeridos que no se llaman (4). V3 (`x/text` v0.43.0): 0. V4 (V1 con `HTTPS_PROXY=http://127.0.0.1:9`): `Error 1`, `proxyconnect tcp: dial tcp 127.0.0.1:9: connect: connection refused` (make 2). V5 (`make vuln` en la raíz): 0; muestra `Go: go1.27.2` y `Scanner: govulncheck@v1.9.0`.
    - **Mutaciones** (aplicadas, vistas y restauradas; `git status` limpio): `-format json -show …` falla por otra razón (el flag `-show` no es válido con json, `Error 2`); sin `-show`, `-format json` con V1 termina en 0 aunque emite 7 hallazgos, que es lo que I-1 evita. `-scan module` agregado tal cual: V2 termina con `Error 2` ("patterns are not accepted"); sacando también `./...`, V2 termina con `Error 3` (4 hallazgos de nivel módulo). Sin `-C $(VULN_DIR)`: V1 termina en 0, porque analiza el árbol del repo.
    - **CI**: el workflow se revisó leyendo: sin `continue-on-error` ni `|| true`, `contents: read`, `persist-credentials: false`, `cache: false`, los mismos SHAs que `ci.yml`. El log del job muestra las versiones de govulncheck, de Go y de la base.
    - **Unidad de la auditoría de `b945373` (CVE de dependencias)**: cerrada con este informe.
    - **Corrección post-revisión (2026-10-14) — PR #24** (hallazgo Mayor: `setup-go` v5 instala la última 1.27.x y, con `GOTOOLCHAIN=auto`, `toolchain` es un mínimo; ver la nota de ADR-026). Hecho: (1) el `Makefile` lee la línea `toolchain` de `go.mod` y exporta `GOTOOLCHAIN` para todos los targets; el guard es un `$(error …)` evaluado al leer el Makefile, así falla antes de cualquier target (y no hay que acordarse de declarar una dependencia en cada target nuevo) si `go.mod` no tiene `toolchain` o si `tools.mod` tiene otra; (2) `VULN_DIR = .`; (3) comentario de `ci.yml` corregido (sin cambiar SHAs ni otra línea). Controles en una copia temporal del árbol (borrada al final): V6 (`toolchain go1.27.1` en ambos archivos): `Go: go1.27.1`, `Error 3` (make 2), 11 hallazgos de la librería estándar (GO-2026-6617 entre ellos). V7 (`go.mod` go1.27.2, `tools.mod` go1.27.1): `Makefile:17: *** toolchain differs: go.mod=go1.27.2 tools.mod=go1.27.1`, make 2, govulncheck no corre; también sin `toolchain` en `go.mod`: `Makefile:14: *** go.mod has no toolchain line`, make 2. V8 (`VULN_DIR` del módulo V1 exportado en el entorno): `-C .`, `Go: go1.27.2`, "No vulnerabilities found", make 0. Mutación (sin `export GOTOOLCHAIN`, estado de V6; el Go instalado en esta máquina es go1.27.1, así que se simula el CI con `GOTOOLCHAIN=go1.27.2` en el entorno): V6 pasa a `Go: go1.27.2` y make 0, el verde en falso que el cambio evita. Local, en la rama: `make vuln` en 0 con `Go: go1.27.2`; `make check` con `GOFLAGS=-count=1` y 0 issues de lint; `TestGeneratedQueriesRunAgainstTheRealSchema` (`sqlcspike`) falló una vez porque Postgres no arrancó a tiempo en Docker (corría `make vuln` en paralelo) y pasó al re-correr el paquete. CI y SHA: ver el reporte del PR.
    - **Pendiente, después del merge**: una corrida `workflow_dispatch` de `vulncheck` sobre `main` en verde y la primera corrida programada, las dos registradas acá.

- **Decimonovena revisión (2026-10-16, *Accepted*: P-6 aprobada por el usuario el 2026-10-16)**: `tenant_id` y `user_id` en la línea de request (plan §18, decimonovena tanda; INV-38). Tarea nueva T-B912, en `chore/001-logging-followups`.

  - **T-B912 completa (2026-10-16)**: checkpoint con `GOFLAGS=-count=1`: `make lint` (0 issues), `make test` y `make test-int` (contra PostgreSQL 18 en testcontainers) en verde. Pendiente de revisión.
    - **Hecho**: `httpx.SetLogPrincipal(r, tenantID, userID)` anota los ids en el estado que `Logging` comparte con la cadena (`routeHolder` pasa a `requestState`, porque ya guarda más que la ruta); es no-op fuera de `Logging` y si alguno de los dos es `uuid.Nil`. `Logging` escribe `tenant_id` y `user_id` solo si se anotaron, una sola vez para los tres caminos (normal, `panic` y `499`). Su comentario lista ahora `request_id`, `method`, `route`, `status`, `event`, `ip`, `duration_ms` y los dos ids. `identity.Authenticate` la llama después de `ResolveSession` y antes de `next`; es su único llamador. Sin cambios en `authz`, `ratelimit`, la cadena común, `RootDeps`, `cmd/crm` ni `.golangci.yml`.
    - **Red**: con una función `SetLogPrincipal` vacía, fallaron las cinco filas de `TestLoggingPrincipal` que esperan los ids (`200`, segunda llamada, `panic`, `499`, `503` con `WARN`) y, en `TestRequestLogPrincipal`, las filas de `/me` con sesión, del `403` y del `429`. Las filas "sin las claves" y `TestSetLogPrincipalWithoutLogging` pasan sin implementación y las protegen las mutaciones.
    - **Mutaciones** (aplicadas, vistas y restauradas; `git status` limpio):

      | Mutación | Casos que fallan |
      |---|---|
      | Sin la llamada en `Authenticate` | `httpx`: ninguno (no la usa). API: `/me` con sesión, `403` del operador y `429` de la empresa |
      | La llamada en `authz.RequirePermission` y no en `Authenticate` | API: `/me` con sesión (el `403` y el `429` siguen en verde porque sí usan `RequirePermission`) |
      | `Logging` escribe las dos claves siempre, vacías si no se anotaron | `httpx`: "not annotated", "nil tenant" y "nil user". API: las filas sin cookie, cookie inexistente, sesión revocada, login, reset, logout, `/healthz` y SPA |
      | Sin el chequeo de `uuid.Nil` en `SetLogPrincipal` | `httpx`: "nil user writes neither key" (el `uuid.Nil` de empresa sigue sin escribirse porque `Logging` también lo descarta) |

    - **Revisión de lo reciente de la rama**: los comentarios y tests de `WithStatusLogLevel` del commit `4a958d6` (`TestWithStatusLogLevel*` en `httpx`, `TestRootSPALogLevel` en `app`) siguen en verde.

### Convenciones de esta sección

- `[T]` = tarea de test. Va **antes** de la tarea de código que la hace pasar, y el test debe
  fallar por la razón correcta antes de implementar (Red).
- Cada tarea lleva trazabilidad: historia (`US-n` = Historia n de la spec), `FR-`, `SC-`, `INV-`
  (plan §5), `DD-` (plan §6), `ADR-`, `P-` (respuestas del usuario, plan §14.2), `H-` (hallazgos
  del frontend, plan §18).
- Tests: paquete `testing` nativo, *table-driven*, sin testify (ADR-012). Unitarios junto al
  código (`*_test.go`). Integración con build tag `integration` (`//go:build integration`) y
  PostgreSQL 18 real vía `internal/testsupport/pgtest`.
- **Qué se sustituye y qué no** (ADR-012):

  | Se sustituye (fake en memoria) | Nunca se sustituye |
  |---|---|
  | `mailer.Mailer` en tests de servicio y HTTP | PostgreSQL (RLS, roles, constraints y locks son lo que se prueba) |
  | `objectstore.ObjectStorage` en tests de servicio y HTTP | El adaptador SMTP en su propio test (contra Mailpit) |
  | `clock.Clock` (tiempo controlado) | El adaptador S3 en su propio test (contra MinIO) |
  | `industrytemplate.Seeder` solo en el test de rollback (para forzar un fallo) y como *hook* para observar la transacción de registro (T-B303) | El router, el mux raíz y los middlewares en los tests HTTP (`httptest` sobre el handler real) |
  | El handler de la SPA (`RootDeps.SPA`) en los tests del backend, por un stub que registra lo que recibe | El paquete `web` en T-F007 (se prueba con `fstest.MapFS`) |
  | El resultado del primer `SET LOCAL ROLE` de `InTenantTx`, solo con un *hook* de test no exportado de `platform/db`, para forzar el `42501` de DD-34 de forma determinista (T-B103) | El comportamiento real de PostgreSQL que origina DD-34: lo prueba el test de reproducción contra el contenedor, sin *hooks* |

- **Tests HTTP con cookie** (H-10, nota en ADR-012): los que encadenan requests con la cookie de
  sesión (registro → `/me`, login → logout → `/me`) usan `internal/testsupport/apitest`:
  `httptest.NewTLSServer` sobre el handler raíz real + `srv.Client()` con un `cookiejar`. La cookie
  viaja por HTTPS como en producción y el cliente ya confía en el certificado de prueba: **ningún
  test necesita mkcert**. Los tests de un solo request siguen con `httptest.NewRecorder`. Como el
  `cookiejar` de Go no verifica el prefijo `__Host-`, los atributos de la cookie se afirman
  explícitamente sobre `Set-Cookie` (INV-23).
- **Contrato en los tests HTTP** (séptima revisión, ADR-014 y su nota 2026-10-02): todo test HTTP
  de la API valida contra el contrato con `internal/testsupport/contract` (T-B311/T-B312). Con
  `apitest`, `contract.Default(t).Wrap(t, srv.Client)` valida cada respuesta contra su operación y,
  si es `2xx`, también el request; con `httptest.NewRecorder`, `RequireRecorded`. Las tablas de las
  tareas no repiten "valida contra el contrato" en cada fila: vale para todas.
- **IP del cliente en los tests** (DD-32): `httptest` fija `RemoteAddr` en `192.0.2.1:1234`. Los
  tests que necesitan otra IP la fijan en `req.RemoteAddr` o configuran `TRUSTED_PROXIES` con ese
  rango y mandan `X-Forwarded-For`; siempre con direcciones de documentación (`192.0.2.0/24`,
  `198.51.100.0/24`, `203.0.113.0/24`, `2001:db8::/32`).
- Los tests de integración se conectan **como `crm_app`** (INV-18). Cada test crea sus propias
  empresas con UUID y emails aleatorios: pueden correr en paralelo (`t.Parallel()`) sobre el mismo
  contenedor sin limpiar tablas. Excepción: los tests que retienen el lock de `crm_tenant` (T-B303,
  T-B305, T-B906) no corren en paralelo con otros registros (`t.Parallel()` no, o un paquete
  propio), porque frenarían a los demás a propósito.
- Las queries que comparan vencimientos reciben `now` como parámetro desde `clock.Clock` (no usan
  `now()` de SQL), para poder controlar el tiempo en los tests (DD-18).
- **Outbox compartido** (Fase 10): los tests de un paquete comparten la base, y el `Dispatcher` lee
  los pendientes de todas las empresas. Un test que corre el `Dispatcher` contra esa base no asume
  un outbox vacío: usa un destinatario único, corre `RunOnce` hasta que su mensaje queda `sent`
  (con un tope) y busca en Mailpit solo ese mensaje. Los demás tests no tienen que limpiar el
  outbox (`settleOutbox` puede quedar; no es una regla).
- **Nombres por funcionalidad** (2026-10-14): archivos, funciones de test, subtests de primer
  nivel, helpers, tipos de test y paquetes se nombran por lo que hacen o prueban (dominio o
  componente: `routes_users.go`, `invitation_quotas_integration_test.go`, `TestSignupGlobalQuota`,
  `newUsersServer`), **nunca** por la fase, la tarea (`T-Bnnn`), la revisión ni el id de un caso de
  la tabla de una tarea (`Q1`, `R3`). La fase, la tarea y la revisión son historia del proyecto:
  viven en git y en este archivo, no en el código. No cuentan como fase los números que son
  identidad de un artefacto del dominio (la migración `00001`, la versión del contrato), la fase
  SMTP de ADR-024 (`outbox.PhaseData`, `smtp_phase`), las dos fases del patrón de búsqueda previa
  a conocer la empresa de plan §4.4 ("phase-one lookups") ni la etapa de una sonda dentro de un
  test (`waitRuntimeConnections`). Tampoco los comentarios: no cuentan la historia del proyecto
  ("arrives in Phase 1", "does not exist yet"); dicen el porqué vigente, en presente.
  - **Trazabilidad**: toda función `Test*` nueva, o que se renombra o modifica, lleva arriba un
    comentario con la tarea y los casos que cubre (los tests existentes lo reciben cuando se
    tocan), y una frase con el comportamiento: `// T-B1005 (Q1–Q8, DD-48): invitation and
    reactivation share one quota per company and one per IP.` Un subtest o una fila de tabla solo
    lleva comentario propio si su id de caso no está ya en su nombre. Un subtest puede empezar con
    el id del caso **seguido de una descripción** (`"Q4 reactivation and invitation share one
    company quota"`), porque así se filtra con `-run`; un subtest cuyo nombre es solo el id y que la
    lógica usa como discriminante (`R1`, `L2`) no se renombra en un refactor de nombres.
  - **Agrupación de los archivos de test**: un archivo por funcionalidad del paquete. El nombre es
    el del archivo de producción que prueba (`routes_users.go` → `routes_users_test.go`) o, si
    prueba un flujo que cruza archivos, el del flujo (`signup_integration_test.go`,
    `isolation_permissions_integration_test.go`). Los de integración llevan el sufijo
    `_integration_test.go` **y** `//go:build integration`; el bench, `//go:build bench`, en un
    paquete propio. Un test nuevo va al archivo de su funcionalidad; si no existe, se crea con ese
    criterio, nunca uno por fase.
  - **Orden**: `go test` corre los tests de un paquete en el orden de los archivos (léxico) y de
    declaración, pero ningún test depende de ese orden: si depende, es un bug del test y se
    corrige (no se elige el nombre del archivo para conservar un orden).
  - Las referencias históricas a nombres viejos (entradas de estado, plan §18, `revision-*.md`) no
    se editan: se resuelven con "Renombre por funcionalidad (2026-10-14)".

### Comandos de validación (los crea la Fase 0)

| Comando | Qué corre |
|---|---|
| `make generate` | `sqlc generate` |
| `make lint` | `gofmt -l` vacío, `go vet -tags=integration ./...`, `golangci-lint run` (incluye `depguard`), `sqlc diff` (código generado al día) |
| `make test` | `go test -race ./...` (unitarios; no necesita Docker) |
| `make test-int` | `go test -race -tags=integration ./...` (necesita Docker) |
| `make check` | `lint` + `test` + `test-int`. **Es el checkpoint de cada fase** |
| `make db-reset` | Solo desarrollo: recrea la base local y corre bootstrap + migraciones |
| `make dev-certs` | Solo desarrollo y job de E2E: genera `.certs/localhost.pem` y `.certs/localhost-key.pem` con `mkcert` (T-B014). **No** lo necesita `make check` |
| `make vuln` | `govulncheck` de `tools.mod` en modo source sobre `./...` (nivel símbolo, sin tests). Con `VULN_DIR=<dir>` analiza otro módulo; se usa solo en los controles de T-B1101. Necesita red (vuln.go.dev) y su resultado cambia con la base: **no** es parte de `make check`. Lo corre el workflow `vulncheck` (ADR-026) |

Los targets del frontend (`web-build`, `web-check`, `build`, `check-all`) los agrega T-F009; el
backend compila y testea sin el frontend gracias al marcador `web/dist/.gitkeep` (ADR-019).

### Coordinación con la sección Frontend

T-F007 (test del handler de la SPA) y T-F008 (paquete `web` y cableado en el mux raíz) son código
Go y los implementa `backend-developer`, pero están numeradas en la sección Frontend y **no se
duplican acá**. Dependen de:

| Tarea del frontend | Necesita del backend | Por qué |
|---|---|---|
| T-F006 (proxy de Vite y spike de la cookie) | T-B005 (TLS local en `serve`) y T-B014 (`make dev-certs`) | Con H-10 resuelto, Vite corre con `server.https` y hace *proxy* a `https://localhost:8443` (plan §10.5.1) |
| T-F007 | T-B005 (mux raíz con `RootDeps.SPA`) y T-B204 (middlewares comunes) | El test del mux completo verifica `/api/…` → problem+json, `/healthz` y las cabeceras comunes sobre la SPA (HSTS presente con configuración no local, DD-24) |
| T-F008 | T-B005, T-B204 y la aprobación de `gzhttp` (DD-29, ya aprobada) | Reemplaza el stub de `RootDeps.SPA` por `web.NewHandler(web.DistFS())` |
| T-F009 | T-B013 | Agrega targets y el job de frontend al Makefile y a la CI del backend |
| T-F701 (Playwright) | T-B014 y la receta de CI de plan §10.5.1 | El E2E corre contra `https://localhost:8443` con la CA de mkcert instalada en el runner (supuesto S-12) |
| T-F604/T-F605 (preparación del logo) | T-B706 (límites de DD-31) | `LOGO_TARGET_MAX_BYTES` puede ser el límite exacto del archivo, 2 097 152 bytes (H-11) |
| T-F004 (tipos del contrato) y T-F101 (mensajes por `code`) | Contrato **v0.4.0** (tercera revisión) | `ErrorCode` suma `method_not_allowed`: el mapa exhaustivo de T-F101 deja de compilar hasta que tenga su mensaje (a propósito). Lo actualiza el `frontend-architect` en su sección y en `ui.md` |
| T-F004 (tipos del contrato) y T-F101 (mensajes por `code`) | Contrato **v0.4.1** (séptima revisión) | Declara `413 payload_too_large` en las operaciones con body JSON. No agrega valores a `ErrorCode` ni cambia esquemas: el mapa de T-F101 compila igual y `ui.md` §12.2 ya cubre `payload_too_large` fuera del logo ("como `malformed_request`"). Cuando exista `web/`, `gen:api` regenera los tipos (incluyen la respuesta `413` nueva). Sin decisión de UI pendiente |
| T-F202 (pantalla de registro) | T-B305 (tercera revisión) | El `503` del registro puede traer `Retry-After: 2` (DD-33); el mensaje de "Reintentar" puede usarlo. Decisión del `frontend-architect` |
| T-F004 y T-F101 (tipos y mensajes), Fase F5 (usuarios e invitaciones) | Contrato **v0.5.0** (decimosexta revisión; T-B1005, T-B1009) | `ErrorCode` suma `email_not_verified`: T-F101 deja de compilar hasta tener su mensaje. `POST /users/invitations` puede responder `403 email_not_verified` (aviso y "Reenviar verificación"; `/me` ya trae `email_verified`) y `429 rate_limited` con `Retry-After`, igual que `POST /users/{userId}/reactivate`. "Reenviar invitación" usa la misma ruta que invitar (DD-5). Lo decide el `frontend-architect` en `ui.md` |
| T-F009 (CI del frontend) | ADR-026 (T-B1101) | El escaneo de vulnerabilidades del backend no cubre npm. **Resuelto** por ADR-027 (aprobado por el usuario el 2026-10-16, `ui.md` P-F13): `make web-vuln`, dos pasadas de `npm audit` en el workflow `vulncheck`, con la política de ADR-026. Lo implementa T-F010 (`frontend-developer`), no T-F009 |
| T-F011 (nivel de log del `503` de la SPA; la implementa `backend-developer`) | DD-50 (decimoctava revisión del plan) y `ui.md` P-F15 | `httpx.WithStatusLogLevel` y su uso en `spaUnlessAPI`. Toca `internal/platform/httpx` e `internal/app`; no toca `web`, `cmd/crm` ni `depguard`. P-F15 aprobada por el usuario el 2026-10-16 |

Orden sugerido: Fase 0 del backend completa → T-F007/T-F008 (en la misma rama o la siguiente) →
T-F009.

---

### Fase 0 — Esqueleto del monolito (Setup)

**Objetivo**: el binario compila, sirve `/healthz` desde el mux raíz (por HTTP plano o, en modo
local, por HTTPS), corre migraciones embebidas, genera código sqlc y hay un harness que levanta
PostgreSQL 18 real con los roles del proyecto. CI corre todo.

**Prueba independiente**: `make check` en verde en CI; `docker compose up` + `crm migrate up` +
`crm serve` y `curl /healthz` responde `200 {"status":"ok"}`; `curl /api/v1/no-existe` responde
`404` problem+json. Con los certificados de T-B014 y la configuración del modo "Binario completo"
(plan §10.5.1), `curl https://localhost:8443/healthz` **sin** `-k` responde `200`.

**T-B001 — Módulo Go y estructura de directorios** · ADR-001
- `go mod init github.com/fdelillo/crm` con Go 1.27. Árbol de `plan.md` §11 con paquetes vacíos
  (`doc.go` que explique la responsabilidad de cada uno en una línea).
- `cmd/crm` con subcomandos `serve`, `migrate {up|down|status}`, `tenants reprovision-roles`
  (este último vacío hasta la Fase 9), usando `flag` de la librería estándar. `cmd/crm` importa
  `_ "time/tzdata"` (DD-27).

**T-B002 [T] — Configuración** · ADR-001, ADR-006, plan §10.5, DD-10, DD-14, DD-24, DD-32, INV-23, INV-25, P-5, H-3, H-10
- **Red**:

  | Entrada (env) | Resultado esperado |
  |---|---|
  | Todas las variables obligatorias válidas, `APP_BASE_URL=https://crm.example` | `Config` poblado; `TLS == nil`; `IsLocal() == false`; defaults: `HTTP_ADDR=:8080`, `METRICS_ADDR=127.0.0.1:9090`, `SESSION_IDLE=24h`, `SESSION_ABSOLUTE=168h`, `APP_LINK_RESET=/reset-password`, `APP_LINK_VERIFY=/verify-email`, `APP_LINK_INVITATION=/accept-invitation`, `TrustedProxies` vacío |
  | Falta `DATABASE_URL` | error que nombra la variable |
  | `AUTH_HMAC_KEY` de menos de 32 bytes (decodificada) | error |
  | `APP_BASE_URL=https://localhost:8443`, `https://localhost:5173`, `https://127.0.0.1:8443` sin `TLS_*` | válido; `IsLocal() == true`; `TLS == nil` |
  | Esos mismos orígenes con `TLS_CERT_FILE` y `TLS_KEY_FILE` | válido; `TLS` con ambas rutas (la configuración **no** lee los archivos) |
  | `APP_BASE_URL=https://crm.example` con `TLS_CERT_FILE` y `TLS_KEY_FILE` | error: TLS propio solo en modo local |
  | Solo `TLS_CERT_FILE` o solo `TLS_KEY_FILE` (en modo local) | error que nombra la variable que falta |
  | `APP_BASE_URL=http://localhost:8080`, `http://127.0.0.1:8080`, `http://crm.example` | error (H-10: `http://` ya no se acepta en ningún caso) |
  | `APP_BASE_URL=https://localhost.crm.example` o `https://192.168.0.10:8443` | válido pero `IsLocal() == false` (solo `localhost` y `127.0.0.1` exactos) |
  | `COOKIE_SECURE` definida con cualquier valor | se ignora: no existe la variable y la cookie sigue siendo `Secure` (el `Config` no tiene ningún campo para desactivarlo) |
  | `APP_BASE_URL` sin esquema o con otro esquema (`ftp://…`) | error |
  | `APP_LINK_*` sin `/` inicial o con `#`/`?` | error que nombra la variable |
  | `SESSION_IDLE` > `SESSION_ABSOLUTE` | error |
  | Duración mal formada | error que nombra la variable |
  | `TRUSTED_PROXIES` ausente o vacía (tercera revisión) | válido; `TrustedProxies` vacío (no se confía en ningún proxy) |
  | `TRUSTED_PROXIES=10.0.0.0/8, 2001:db8::/32` (con y sin espacios alrededor de la coma) | válido; dos prefijos, uno IPv4 y uno IPv6 |
  | `TRUSTED_PROXIES=10.1.2.3` / `2001:db8::1` (IP sin prefijo) | válido; equivale a `10.1.2.3/32` / `2001:db8::1/128` |
  | `TRUSTED_PROXIES=0.0.0.0/0`, `::/0`, o cualquiera de los dos dentro de una lista válida | error que nombra la variable (confiar en todos hace falsificable la IP, DD-32) |
  | `TRUSTED_PROXIES=10.0.0.0/33`, `foo` o `10.0.0.0/8,,` | error que nombra la variable y la posición del valor inválido |
  | El error nunca incluye el **valor** de una variable secreta | aserción sobre el texto |
- **Green**: `config.Load(getenv func(string) string) (Config, error)` y `Config.IsLocal()` pasan la
  tabla.
- **Refactor**: una sola función de validación por campo; nada de variables globales; la
  detección de modo local en un solo lugar (la usan TLS y HSTS).

**T-B003 — Implementar `platform/config`**.

**T-B004 [T] — Mux raíz, servidor HTTP/HTTPS y harness `apitest`** · ADR-002, ADR-006, ADR-009, ADR-019, DD-12, DD-22, DD-24, DD-32, INV-22, H-1, H-10, research R-26
- **Red** (`httptest` sobre `app.NewRootHandler` con un router chi de prueba y un **stub** en
  `RootDeps.SPA` que responde `200 text/plain "spa"` y registra la ruta recibida):

  | Caso | Esperado |
  |---|---|
  | `GET /healthz` | `200`, `application/json`, `{"status":"ok"}`, `Cache-Control: no-store`; el stub no recibió nada |
  | `POST /healthz` | `405` (el `ServeMux` rechaza el método) |
  | `GET /api/v1/no-existe` | `404` `application/problem+json` con `code=not_found`; el stub **no** recibió nada |
  | `GET /api/v2/cualquier` y `GET /api/` | `404` problem+json (todo `/api/` es de chi) |
  | `DELETE /api/v1/<ruta que solo acepta GET>` (tercera revisión) | `405` `application/problem+json` con `code=method_not_allowed` y `Allow: GET` (exactamente los métodos registrados para esa ruta); `Cache-Control: no-store`; valida contra `Problem` del contrato v0.4.0 |
  | `PUT /api/v1/<ruta que acepta GET y POST>` | `405` `method_not_allowed`; `Allow` contiene `GET` y `POST` y nada más, en el orden fijo de la lista de plan §9.2 |
  | Método desconocido `FOO /api/v1/<ruta que solo acepta GET>` | la misma respuesta que el `DELETE` (chi lo manda al mismo manejador) |
  | `GET /api` (sin barra) | redirección a `/api/` del `ServeMux`; nunca llega al stub |
  | `GET /`, `GET /login`, `GET /settings/users`, `GET /assets/x.js` | los atiende el stub (ruta registrada igual a la pedida) |
  | Un handler de la API que hace *panic* | `500` problem+json `code=internal`, el proceso sigue vivo, log `ERROR` con `request_id` |
  | Un stub de SPA que hace *panic* | `500` (el recover es común), proceso vivo |
  | Toda respuesta (API, ops y SPA) con configuración **no local** | `X-Request-Id`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Strict-Transport-Security` |
  | Toda respuesta con configuración **local** (`APP_BASE_URL=https://localhost:8443`) | las mismas cabeceras **sin** `Strict-Transport-Security` (DD-24) |
  | Log de un request a la SPA | `route=spa` (no la URL cruda); a ops, `route=ops`; a la API, el patrón chi |
  | `app.NewServer` con `cfg.TLS` apuntando a un certificado y una clave generados en el test (`crypto/x509`, autofirmado para `127.0.0.1`; nada se versiona) | el servidor atiende por HTTPS: un cliente que confía en ese certificado recibe `200` en `/healthz`; log de arranque `listen=https_local` |
  | `app.NewServer` con `cfg.TLS` apuntando a archivos inexistentes o a un par que no coincide | error **antes** de escuchar, que nombra `TLS_CERT_FILE`/`TLS_KEY_FILE` y no incluye el contenido |
  | `app.NewServer` sin `cfg.TLS` | escucha HTTP plano; log `listen=http` |
  | Log de arranque (tercera revisión) | incluye `trusted_proxies` con la lista de CIDR configurada (no es secreta; vacía si no hay), para el runbook de plan §12.3 |
  | `apitest.NewServer(t, root)` con un handler de prueba que fija `__Host-x=1; Secure; HttpOnly; Path=/` y otro que la lee | el `Client` del harness la reenvía en el segundo request (HTTPS + `cookiejar`) |
- **Green**: `app.NewRootHandler(RootDeps, CommonMiddleware) http.Handler` con `http.ServeMux`
  (`/api/` → chi, `GET /healthz`, `GET /readyz`, `/` → SPA) envuelto por los middlewares
  comunes (HSTS según el modo); `app.NewServer(cfg, root)` con los timeouts de §10.3 del plan y
  TLS local cuando `cfg.TLS != nil`; `internal/testsupport/apitest.NewServer`; apagado ordenado
  con `context` al recibir SIGTERM. (Séptima revisión: la validación contra el contrato de los
  `404` y `405` de la API se hace con `contract.CheckResponse`, T-B311/T-B312, como ajuste al
  comienzo de la Fase 3.)

**T-B005 — Implementar el mux raíz, el router chi de la API (con `NotFound`/`MethodNotAllowed`
problem+json; el `405` con `code: method_not_allowed` y `Allow` calculado con `Match`, plan §9.2),
logging `slog` JSON, `app.NewServer` (HTTP plano o HTTPS local según `cfg.TLS`, DD-24), `apitest`
y `serve`**. Hasta T-F008, `serve` usa como `RootDeps.SPA` un handler que responde
`503 text/plain` "La interfaz no está compilada (correr `make web-build`)" (el mismo mensaje que
usará el paquete `web` sin `index.html`, ADR-019). Ajuste de la tercera revisión sobre lo ya
mergeado: `httpx.MethodNotAllowed` pasa de `CodeMalformedRequest` a `CodeMethodNotAllowed`; el
resto de `internal/app/root.go` no cambia.

**T-B006 — Bootstrap de roles y entorno local** · ADR-004, ADR-005, `data-model.md` §3.1
- `db/bootstrap/`: SQL idempotente que crea los roles de §3.1 con sus atributos y membresías
  (sintaxis de PostgreSQL ≥ 16: `GRANT ... WITH INHERIT FALSE, SET TRUE`), la base `crm` con dueño
  `crm_owner`, `REVOKE ALL ON DATABASE crm FROM PUBLIC`, `GRANT CONNECT` a `crm_app`, y los
  parámetros de `crm_app` (`statement_timeout`, `idle_in_transaction_session_timeout`).
- `compose.yaml` de desarrollo: `postgres:18` (último minor), Mailpit, MinIO; el bootstrap se
  monta como script de inicialización.

**T-B007 — goose embebido y migración 00001** · ADR-004
- Paquete `db/migrations` con `//go:embed *.sql`; `crm migrate` usa `goose.NewProvider` con ese
  `embed.FS` y `DATABASE_MIGRATION_URL` (rol `crm_owner`). Tabla de versiones en `public`.
- `00001_schemas.sql`: esquemas `app` y `provisioning` (este con `AUTHORIZATION crm_provisioner`),
  `REVOKE ALL ON SCHEMA public FROM PUBLIC`, privilegios por defecto (`data-model.md` §3.4) y
  `USAGE` de esquemas (§3.5). Con su `Down`.

**T-B008 — sqlc** · ADR-003
- `sqlc.yaml`: motor `postgresql`, `sql_package: pgx/v5`, esquema = `db/migrations`, un bloque
  por módulo (`internal/<módulo>/store`), overrides `uuid → github.com/google/uuid.UUID`,
  `inet → net/netip.Addr`.
- **Spike (supuesto 2 de `research.md`)**: una query de prueba sobre una tabla con `CREATE POLICY`
  y `GRANT` por columna en el esquema; `sqlc generate` sin errores. Reportar el resultado.

**T-B009 [T] — Harness de PostgreSQL real** · ADR-012, INV-18
- **Red** (`internal/testsupport/pgtest`, integración):

  | Caso | Esperado |
  |---|---|
  | `pgtest.Start(t)` | Levanta `postgres:18` una vez por paquete (`TestMain`), corre bootstrap como superusuario del contenedor y migraciones como `crm_owner` |
  | Pool devuelto por `pgtest.AppPool(t)` | `SELECT current_user, session_user` = `crm_app` |
  | Atributos del rol del pool | `rolsuper = false`, `rolbypassrls = false` (INV-18) |
  | `SELECT 1 FROM app.<cualquier tabla>` sin cambiar de rol | error `42501` (INV-02; con tablas desde la Fase 1) |
  | Docker no disponible | el test **falla** con mensaje claro (nunca `t.Skip` silencioso en CI) |
- **Green**: harness con `testcontainers-go` (módulo postgres); expone además `pgtest.OwnerPool`
  (solo para aserciones de catálogo, nunca para probar comportamiento).

**T-B010 — Implementar `internal/testsupport/pgtest`**.

**T-B011 [T] — Reglas de repositorio** · INV-03, INV-04, INV-22, INV-25, ADR-001
- **Red** (test Go que recorre el árbol de fuentes):

  | Regla | Caso que debe fallar |
  |---|---|
  | `SET ROLE`, `SET LOCAL ROLE`, `RESET ROLE` o `set_config('role'` solo en `internal/platform/db` | Archivo de fixture en `testdata/` con `SET ROLE` en otro paquete → detectado |
  | Ningún `fmt.Sprintf`/concatenación que arme SQL fuera de `platform/db` | Fixture con `"SELECT " + x` → detectado |
  | El router chi de la API no registra rutas fuera de `/api/` (no hay `Mount("/")`, `NotFound` hacia la SPA ni `/*`) | Fixture que registra la SPA en chi → detectado |
  | (Tercera revisión, INV-25) Los literales `"X-Forwarded-For"`, `"Forwarded"`, `"X-Real-IP"` (sin distinguir mayúsculas) y el acceso a `.RemoteAddr` solo aparecen en `internal/platform/httpx`; se excluyen los `_test.go` y `internal/testsupport` | Fixture con `r.Header.Get("X-Forwarded-For")` en otro paquete → detectado; otro con `r.RemoteAddr` fuera de `httpx` → detectado |
- `.golangci.yml` con `depguard`: reglas de `plan.md` §4.1 (platform no importa dominio;
  `identity` no importa `tenant`; nadie importa `*/store` de otro módulo; `web` solo importa la
  librería estándar y `gzhttp`; solo `internal/app` y `cmd/crm` importan `web`).
- **Green**: el test pasa sobre el código real y detecta los fixtures. El log de request que ya
  existe toma la IP de `httpx.ClientIPFrom` (T-B220), no de `RemoteAddr`.

**T-B012 [T] — Spike del rol por empresa** · ADR-005, P-1, supuesto 1 de `research.md`
- **Red** (integración, SQL directo como superusuario del contenedor para preparar):

  | Caso | Esperado |
  |---|---|
  | En **una** transacción de un rol con `CREATEROLE`: `CREATE ROLE r`, `GRANT r TO crm_app WITH SET TRUE`, luego (como `crm_app`) `SET LOCAL ROLE r` | Funciona sin `COMMIT` intermedio |
  | La misma transacción con `ROLLBACK` | El rol `r` no existe después |
  | Correr `db/bootstrap/` contra el PostgreSQL **candidato de producción** (fuera de CI, manual) | Sin errores de privilegios; reportar el resultado para cerrar P-1 |
- **Green**: resultado documentado en el reporte de la fase. Si el primer caso falla, **frenar**
  y volver al arquitecto: el registro atómico (INV-14) depende de esto.

**T-B013 — Makefile y CI** · ADR-012
- Targets de la tabla de comandos. `.github/workflows/ci.yml`: Go 1.27, Docker disponible,
  `make check`. Cachés de módulos. `make check` **no** instala mkcert ni genera certificados (los
  tests HTTP usan `httptest.NewTLSServer`). El job de E2E, con los pasos de mkcert de plan
  §10.5.1, lo agregan T-F009/T-F701. (T-F009 agrega después los targets y el job del frontend.)

**T-B014 — HTTPS local de desarrollo** · DD-24, H-10, plan §10.5.1, R-14
- `make dev-certs`: verifica que `mkcert` esté instalado (si no, mensaje con el enlace de
  instalación y el recordatorio de `certutil` en Linux), genera `.certs/localhost.pem` y
  `.certs/localhost-key.pem` para `localhost` y `127.0.0.1`; idempotente.
- `.gitignore`: `.certs/`.
- `.env.example` (sin secretos reales, solo marcadores) con los valores del modo "Binario
  completo" de plan §10.5.1 (`APP_BASE_URL=https://localhost:8443`, `HTTP_ADDR=:8443`,
  `TLS_CERT_FILE`, `TLS_KEY_FILE`) y, desde la tercera revisión, `TRUSTED_PROXIES=` vacía (en
  desarrollo no hay proxy).
- README, sección de desarrollo: instalar mkcert (y `certutil` en Linux), `mkcert -install`,
  `make dev-certs`, los tres modos de plan §10.5.1, `NODE_EXTRA_CA_CERTS`, y la advertencia de no
  compartir `rootCA-key.pem`.
- **Verificación** (manual, en el checkpoint): con esos valores, `crm serve` loguea
  `listen=https_local`; `curl https://localhost:8443/healthz` sin `-k` → `200`; Chrome abre
  `https://localhost:8443/healthz` sin aviso de certificado.

**Checkpoint Fase 0**: `make check` en verde local y en CI; resultados de los spikes T-B008 y
T-B012 reportados; verificación de T-B014 hecha. **No avanzar a la Fase 1 si T-B012 falla.** Con
la Fase 0 cerrada se pueden hacer T-F007/T-F008 (sección Frontend).

---

### Fase 1 — Fundacional A: base de datos y aislamiento

**Objetivo**: esquema completo de 001 con RLS forzada, rol por empresa, `TxRunner`, mapeo de
errores y los tests que vigilan las invariantes de aislamiento para **todas** las tablas
presentes y futuras.

**Prueba independiente**: con dos empresas creadas por SQL de fixture, un rol de empresa no ve,
no modifica y no inserta filas de la otra en ninguna tabla.

**T-B101 [T] — Funciones de mapeo y aprovisionamiento** · ADR-005, `data-model.md` §3.2–3.3
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `current_tenant_id()` como `crm_t_<hex de U>` | `U` |
  | `current_tenant_id()` como `crm_auth`, `crm_worker`, `crm_owner` | `NULL` |
  | `current_tenant_id()` con un rol `crm_t_xyz` (no hex de 32) | `NULL` |
  | `provision_tenant_role(U)` como `crm_signup` | Devuelve `crm_t_<hex>`; el rol existe `NOLOGIN`, sin `BYPASSRLS`/`CREATEROLE`/`SUPERUSER`; es miembro de `crm_tenant` con `INHERIT`; `crm_app` lo tiene con `SET TRUE, INHERIT FALSE` |
  | Llamarla dos veces con el mismo `U` | Mismo resultado, sin error (idempotente) |
  | Llamarla dentro de una transacción que hace `ROLLBACK` | El rol no existe |
  | Ejecutarla como `crm_app` sin `SET ROLE crm_signup` | `42501` |
  | Ejecutarla como `crm_auth` o `crm_worker` | `42501` |
  | `CREATE ROLE x` como `crm_app` o `crm_signup` | `42501` |
- **Green**: todos los casos pasan con la migración 00002.
- **Refactor**: nombres de rol derivados en un único lugar en Go (`db.TenantRoleName(uuid.UUID)`),
  con su propio test unitario de formato.

**T-B102 — Migración `00002_tenant_functions.sql`**: `app.current_tenant_id()` y
`provisioning.provision_tenant_role(uuid)` (la segunda creada con `SET LOCAL ROLE crm_provisioner`).

**T-B103 [T] — `TxRunner` y `Tx`** · INV-02, INV-03, INV-19, INV-27, ADR-005, DD-34, R-17
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `InTenantTx(A, fn)` y dentro `SELECT current_user` | `crm_t_<hex A>` |
  | Tras el `COMMIT`, la misma conexión física del pool | `current_user = crm_app` |
  | `fn` devuelve error | `ROLLBACK`; el error se devuelve envuelto (`errors.Is` funciona) |
  | `fn` hace *panic* | `ROLLBACK` y el *panic* se re-lanza |
  | `InSystemTx(RoleAuth)` → `AsTenant(A)` → `AsSystem(RoleAuth)` | Permitido; `current_user` acompaña cada paso |
  | `InTenantTx(A)` → `AsTenant(B)` | `ErrTenantAlreadyBound`; nada se ejecutó como `B` |
  | `InSystemTx(RoleAuth)` → `AsTenant(A)` → `AsTenant(B)` | `ErrTenantAlreadyBound` |
  | `AsTenant(A)` cuando el rol de `A` no existe | error envuelto que nombra el rol (runbook §12.3) |
  | Contexto cancelado durante `fn` | `ROLLBACK`, error de contexto |
  | Una query con el pool directo (sin `TxRunner`) sobre `app.users` | `42501` (INV-02) |
  | (Cuarta revisión, DD-34) **Reproducción** `TestTxRunner_NewCompanyIsUsableOnAnyConnectionRightAfterProvisioning`: registros concurrentes y, justo después de cada `COMMIT`, el primer `InTenantTx` de esa empresa en **cada** conexión del pool (600 primeros usos), **sin** *hooks* | 0 fallas. Corre en `make check`: es el detector de R-17 cuando cambia la imagen de PostgreSQL |
  | Cada cambio de rol (`InTenantTx`, `InSystemTx`, `AsTenant`, `AsSystem`), observado con un `pgx.QueryTracer` de test | la lectura de `pg_catalog.pg_auth_members` y el `SET LOCAL ROLE` salen en **una sola** llamada, en ese orden |
  | `InTenantTx(A)` con el primer `SET LOCAL ROLE` forzado a fallar con `42501` **una** vez (*hook* de test no exportado) | `ROLLBACK`, un reintento, `fn` ejecutada exactamente **una** vez y con `current_user = crm_t_<hex A>`; log `WARN` `event=set_role_retry` con `tenant_id` y `outcome=recovered`; `set_role_retry_total` +1 |
  | El mismo caso forzando `42501` en los **dos** intentos | `errors.Is(err, db.ErrPrivilege)`; el mensaje nombra el paso y el rol (`set role crm_t_…`); `fn` **nunca** se ejecutó; exactamente dos intentos; `outcome=failed` |
  | `fn` devuelve un `42501` (p. ej. un `INSERT` con el `tenant_id` de otra empresa, RLS) | **sin** reintento: `fn` corrió una sola vez; `ErrPrivilege`; `set_role_retry_total` sin cambios |
  | `InSystemTx(RoleAuth)` con el cambio de rol forzado a `42501` | sin reintento; `ErrPrivilege`; `fn` no se ejecutó |
  | `InSystemTx(RoleAuth)` → `AsTenant(A)` con `42501` forzado | sin reintento; `ErrPrivilege`; `ROLLBACK` |
  | `InTenantTx` de una empresa sin rol (`22023`) | sin reintento; el error nombra el rol (fila de arriba) |
  | Contexto cancelado entre el primer intento y el reintento | `ROLLBACK`, error de contexto, sin segundo intento |
- **Green**: `db.NewTxRunner(pool)` pasa la tabla.
- **Refactor**: `SET LOCAL ROLE` con `pgx.Identifier{...}.Sanitize()`; una sola función privada
  que cambia de rol (con la lectura de catálogo) y la usan todos los caminos; la decisión "¿se
  puede reintentar?" en un solo lugar de `InTenantTx`, no repartida.

**T-B104 — Implementar `platform/db` (`TxRunner`, `Tx`, `TenantRoleName`)**. Cuarta revisión
(DD-34, INV-27): la lectura de catálogo en la función privada de cambio de rol ya está aplicada
(commit e3d990b); falta el reintento único en `InTenantTx` (solo ante `42501` del `SET LOCAL
ROLE` inicial y antes de llamar a `fn`), el *hook* de test no exportado, el error envuelto con el
paso y el rol, el log `set_role_retry` y el contador `set_role_retry_total` (se publica en
`expvar` con el resto de las métricas, T-B904). Las firmas de `TxRunner` y `Tx` no cambian.

**T-B105 [T] — Mapeo de errores de PostgreSQL y de contexto** · INV-19, INV-26, plan §9.2, §9.4, DD-33, research R-27
- **Red** (unitario, con `*pgconn.PgError` construidos a mano):

  | Error de entrada | Salida |
  |---|---|
  | `pgx.ErrNoRows` | `errors.Is(err, db.ErrNotFound)` |
  | SQLSTATE `23505`, constraint `users_email_key` | `db.ErrUniqueViolation` y `*db.ConstraintError{Constraint:"users_email_key"}` |
  | SQLSTATE `42501` | `db.ErrPrivilege` (nunca `ErrNotFound`) |
  | Error de conexión, `57014` (statement timeout), `context.DeadlineExceeded` | `db.ErrUnavailable` |
  | SQLSTATE `55P03` (`lock_not_available`, vence `lock_timeout`) (tercera revisión) | `db.ErrUnavailable` |
  | `context.Canceled` solo, o envuelto con `fmt.Errorf("…: %w", …)` | `db.ErrCanceled` (y **no** `ErrUnavailable`) |
  | Un error que envuelve a la vez `context.Canceled` y un `*pgconn.PgError` `57014` (lo que devuelve pgx cuando cancela la consulta en el servidor porque se canceló el contexto) | `db.ErrCanceled`: `Canceled` se clasifica **primero** (plan §9.2) |
  | `57014` sin `context.Canceled` en la cadena | `db.ErrUnavailable` |
  | Otro SQLSTATE | se devuelve envuelto sin clasificar |
  | En todos los casos | `errors.Is(err, <error original>)` sigue funcionando sobre la salida (la causa se conserva) |
  | En la capa HTTP: `db.ErrPrivilege` | `500 internal` + log `ERROR` con `security_event=rls_violation` |
  | En la capa HTTP: `db.ErrUnavailable` | `503 service_unavailable` |
  | En la capa HTTP: `db.ErrCanceled` con el contexto del request cancelado (el cliente se fue) | **no** se escribe nada; log de request `level=INFO`, `event=client_canceled`, `status=499`; `http_client_canceled_total` +1; ningún log `ERROR` |
  | En la capa HTTP: `db.ErrCanceled` con el contexto del request **vivo** (cancelación interna, p. ej. apagado) | `503 service_unavailable` |
- **Green**: `db.MapError(error) error` y el mapeo por defecto de `httpx` pasan la tabla. Las filas
  de la capa HTTP se escriben acá y pasan con T-B202 (Fase 2).

**T-B106 — Implementar `db.MapError`** (el mapeo HTTP por defecto va en T-B202). Tercera revisión:
agrega `db.ErrCanceled` y el caso `55P03`, con el orden de clasificación de plan §9.2; la firma
`MapError(err error) error` **no** cambia (la pregunta "¿el cliente se fue?" la responde la capa
HTTP mirando `r.Context().Err()`, no `platform/db`).

**T-B107 [T] — Invariantes de catálogo** · INV-01, INV-02, INV-06, INV-08, INV-15
- **Red** (integración, consultas a `pg_catalog` con `OwnerPool`):

  | Aserción | Falla si… |
  |---|---|
  | Tablas esperadas en `app`: `tenants, users, sessions, user_tokens, outbox_messages, audit_log, login_throttles` | falta alguna (lista declarada en el test; cada spec la extiende) |
  | Toda tabla de `app`: `relrowsecurity` y `relforcerowsecurity` | alguna no los tiene |
  | Toda tabla con columna `tenant_id`: `NOT NULL` y política `tenant_isolation` con `USING` y `WITH CHECK` que referencian `current_tenant_id` | falta o difiere |
  | Dueño de toda tabla y función de `app` | ≠ `crm_owner` |
  | Roles `crm_app`, `crm_tenant`, `crm_auth`, `crm_worker`, `crm_signup`, `crm_t_*` | alguno con `rolbypassrls`, `rolsuper` o dueño de algo |
  | `crm_app` | tiene algún privilegio de tabla o columna **directo o heredado** (`has_table_privilege` como `crm_app`) |
  | Funciones `SECURITY DEFINER` | alguna fuera del esquema `provisioning`, sin `search_path` fijo, o con `EXECUTE` para `PUBLIC` |
  | Vistas en `app` | alguna sin `security_invoker = true` |
  | `crm_tenant` sobre `audit_log` | tiene `UPDATE`, `DELETE` o `TRUNCATE` |
- **Green**: pasa tras T-B111. **Es el test que protege a todas las specs futuras**: toda tabla
  nueva queda verificada sin escribir un test nuevo.

**T-B108 [T] — FKs compuestas** · INV-07
- **Red**: toda FK desde una tabla de `app` con `tenant_id` hacia otra tabla con `tenant_id`
  incluye `tenant_id` en ambos lados (consulta a `pg_constraint`). Fixture: insertar como
  `crm_owner` con `FORCE` desactivado **en una transacción de test que hace rollback** una sesión
  de `A` apuntando a un usuario de `B` → violación de FK. (Las FK simples `tenant_id → tenants(id)`
  de `sessions` y `user_tokens` apuntan a `tenants`, que no tiene `tenant_id`: no entran en esta
  regla; `data-model.md` §2.3/§2.4 quedó alineado en la tercera revisión.)
- **Green**: pasa tras T-B111.

**T-B109 [T] — Privilegios de los roles de sistema** · INV-05, plan §4.4
- **Red**: *snapshot* de `information_schema.column_privileges` y `table_privileges` para
  `crm_auth`, `crm_worker`, `crm_signup` comparado con la tabla de `data-model.md` §3.4 declarada
  en el test (incluidas las columnas `purpose`, `used_at` y `revoked_at` de `user_tokens` para
  `crm_worker`). Además, como `crm_auth`: `SELECT password_hash FROM app.users` → `42501`; como
  `crm_worker`: `SELECT payload FROM app.outbox_messages` y `SELECT token_hash FROM
  app.user_tokens` → `42501`.
- **Green**: pasa tras T-B111. Cambiar un privilegio de sistema obliga a cambiar este test y
  `data-model.md` (matriz de mantenimiento).

**T-B110 [T] — Aislamiento en base de datos (SC-002, nivel BD)** · FR-006, INV-01, principio III
- **Red** (integración): fixture con empresas `A` y `B` (roles aprovisionados; filas en **todas**
  las tablas de empresa, insertadas por cada rol de empresa). Para cada tabla con `tenant_id`
  (descubierta desde el catálogo), como rol de `A`:

  | Operación | Esperado |
  |---|---|
  | `SELECT *` sin `WHERE` | solo filas de `A` |
  | `SELECT ... WHERE id = <id de B>` | 0 filas |
  | `UPDATE ... WHERE id = <id de B>` (si tiene `UPDATE`) | 0 filas afectadas; la fila de `B` intacta (verificado como `B`) |
  | `DELETE ... WHERE id = <id de B>` (si tiene `DELETE`) | 0 filas afectadas |
  | `INSERT` con `tenant_id = B` | error de RLS (`42501`) |
  | `UPDATE` de una fila propia cambiando `tenant_id` a `B` | error de RLS |
  | `tenants`: `SELECT` | solo la fila de `A` |
  | Como `crm_auth`: `SELECT id, tenant_id, email FROM users` | ve ambas (esperado y documentado, §4.4); cualquier otra columna → `42501` |
- **Green**: pasa tras T-B111.

**T-B111 — Migraciones 00003 a 00008** · `data-model.md` §2–§3
- Tablas, constraints, índices, RLS habilitada y forzada, políticas y `GRANT` exactamente como
  en `data-model.md` (incluida la política `worker_cleanup` de `user_tokens` que conserva la
  invitación abierta, DD-25). Cada una con `Down`.

**T-B112 [T] — Queries con filtro explícito de empresa** · INV-04, plan §4.4, ADR-001
- **Red**: test que parsea cada `internal/*/store/*.sql` y, para toda query que referencie una
  tabla de empresa, exige un predicado `tenant_id = @tenant_id` (o `id = @tenant_id` en
  `tenants`). Excepciones **por ruta exacta** (tercera revisión) **y por nombre de query** (revisión
  del PR fdelillo/crm#7): en estos archivos solo se saltean las queries listadas por nombre, cada una
  con su motivo; el resto del archivo se revisa:

  | Archivo eximido | Motivo |
  |---|---|
  | `internal/identity/store/auth_lookup.sql` | `crm_auth`: login, reset, sesión y tokens antes de conocer la empresa |
  | `internal/identity/store/cleanup.sql` | `crm_worker`: limpieza de `sessions`, `user_tokens`, `login_throttles` vencidas |
  | `internal/platform/outbox/store/worker.sql` | `crm_worker`: tomar mensajes pendientes y limpiar los terminales de `outbox_messages` |
  | `internal/tenant/store/provisioning.sql` | `crm_worker`/`crm_signup`: listar `tenants.id` y aprovisionar roles |

  | Caso | Esperado |
  |---|---|
  | Fixture en `testdata/` sin filtro | detectado |
  | Fixture con el **mismo nombre** que una excepción pero en otro lugar (p. ej. `internal/tenant/store/auth_lookup.sql` o `internal/identity/store/worker.sql`) | detectado (la excepción es la ruta, no el nombre) |
  | Una excepción cuyo archivo todavía no existe (`cleanup.sql` y `provisioning.sql` llegan en fases posteriores) | no es error si no lista queries |
  | Query **no listada** en un archivo eximido (p. ej. `SELECT id, email FROM app.users;` en `auth_lookup.sql`) | detectada |
  | Nombre de query listado que no está en el archivo, o archivo inexistente con queries listadas | detectado |
  | Query eximida sin motivo | error de configuración |
- **Green**: `queryrules.DefaultExceptions` tiene exactamente las cuatro rutas, todavía sin queries
  listadas (cada fase agrega el nombre de la query que escribe); el detector
  funciona sobre los fixtures y se vuelve efectivo a medida que las fases siguientes agregan
  queries. Agregar una ruta es una decisión de diseño (plan §4.4, matriz §16).

**Checkpoint Fase 1**: `make check` en verde. `go test -tags=integration -run
'Catalog|Isolation|TxRunner|Provision' ./internal/platform/db/... ./db/...` en verde.

---

### Fase 2 — Fundacional B: plataforma HTTP y servicios transversales

**Objetivo**: todo lo que las historias usan y no es de ningún dominio: problem+json,
middlewares de seguridad, IP del cliente, tokens, hashing, autorización, auditoría, outbox con
worker, email y almacenamiento de objetos.

**Prueba independiente**: un mensaje encolado en una transacción de empresa llega a Mailpit;
un `POST` de origen cruzado es rechazado con problem+json; la matriz de permisos coincide con
FR-007; con `TRUSTED_PROXIES` apuntando al proxy de prueba, el log de request muestra la IP del
cliente y no la del proxy.

Antes de T-B201: los ajustes de la tercera y la cuarta revisión sobre las Fases 0 y 1 (tabla de
"Estado de la implementación").

**T-B201 [T] — problem+json y decodificación de JSON** · ADR-009, plan §9
- **Red** (unitario):

  | Caso | Esperado |
  |---|---|
  | `WriteProblem(w, r, code)` para cada `code` de §9.1 (incluido `method_not_allowed`) | status correcto, `Content-Type: application/problem+json`, `type=/problems/{code}`, `instance`=request id, `title` en español |
  | `WriteProblem` con la opción `SuggestedPasswordReset` | el cuerpo incluye `"suggested_action": "password_reset"`; sin la opción, el campo no aparece |
  | `WriteProblem(email_already_registered, SuggestedPasswordReset)` | `409`, `title` "Ya existe un usuario con ese email", `detail` "Ya existe un usuario con ese email. ¿Querés recuperar la contraseña?"; valida contra `EmailAlreadyRegisteredProblem` del contrato |
  | `WriteProblem(service_unavailable)` con la opción `RetryAfter(2 * time.Second)` | `503` con cabecera `Retry-After: 2`; sin la opción, sin cabecera |
  | `ValidationError` con dos campos | `422`, `errors` con `{field, code}` en orden estable |
  | `DecodeJSON` con JSON válido | struct poblado |
  | Campo desconocido | `400 malformed_request` (`DisallowUnknownFields`) |
  | Dos objetos JSON concatenados | `400` |
  | Body > 64 KiB (65 537 bytes) | `413 payload_too_large`; con 65 536 bytes se decodifica normalmente (el límite es inclusivo; contrato v0.4.1, séptima revisión) |
  | Sin `Content-Type: application/json` | `415` |
  | `Content-Type: application/json; charset=utf-8` | aceptado |
- **Green**: pasa la tabla; las respuestas validan contra `Problem`/`ValidationProblem` del
  contrato (séptima revisión: con `contract.CheckSchema`, T-B311/T-B312, como ajuste al comienzo
  de la Fase 3).

**T-B202 — Implementar `platform/httpx` (problem+json con `suggested_action` y `Retry-After` opcionales, DecodeJSON, mapeo por defecto de errores, incluido `db.ErrCanceled` de plan §9.2)**.

**T-B219 [T] — IP del cliente (`httpx.ClientIP`)** · DD-32, INV-25, plan §10.3, research R-25
(Numeración agregada en la tercera revisión; se hace **antes** de T-B203, porque todos los
requests de la cadena común pasan por `ClientIP`. Sexta revisión: `ClientIP` va segundo, después
de `RequestID`, DD-32.)
- **Red** (unitario, `httptest`; `trusted` = `198.51.100.0/24` y `2001:db8:ffff::/48` salvo que la
  fila diga otra cosa; el handler interno registra `httpx.ClientIPFrom(r.Context())`):

  | `RemoteAddr` | `X-Forwarded-For` | IP esperada |
  |---|---|---|
  | `203.0.113.5:4711` (no confiable) | `192.0.2.66` | `203.0.113.5` (la cabecera se ignora) |
  | `203.0.113.5:4711`, con `trusted` **vacío** | `192.0.2.66` | `203.0.113.5` |
  | `198.51.100.10:4711` (confiable) | (ausente) | `198.51.100.10` |
  | `198.51.100.10:4711` | `192.0.2.66` | `192.0.2.66` |
  | `198.51.100.10:4711` | `192.0.2.99, 192.0.2.66` (el cliente inventó la primera) | `192.0.2.66` (la de más a la derecha no confiable) |
  | `198.51.100.10:4711` | `192.0.2.66, 198.51.100.20` (dos proxies de confianza en cadena) | `192.0.2.66` |
  | `198.51.100.10:4711` | `198.51.100.30, 198.51.100.20` (todas de confianza) | `198.51.100.30` (la de más a la izquierda válida) |
  | `198.51.100.10:4711` | dos cabeceras: `192.0.2.99` y luego `192.0.2.66` | `192.0.2.66` (se concatenan en orden) |
  | `198.51.100.10:4711` | `192.0.2.66, basura` | `198.51.100.10` + log `WARN` `event=bad_forwarded_for` (sin el valor de la cabecera); (sexta revisión) con `httpx.RequestID` delante, como en la cadena común, el aviso lleva `request_id` igual a `httpx.RequestIDFrom` del contexto del handler |
  | `198.51.100.10:4711` | `basura, 192.0.2.66` | `192.0.2.66` (la entrada mala está a la izquierda del cliente: no se llega a leer) |
  | `198.51.100.10:4711` | `192.0.2.66:5555` | `192.0.2.66` (sin puerto) |
  | `198.51.100.10:4711` | `[2001:db8::7]:5555` | `2001:db8::7` |
  | `[::ffff:198.51.100.10]:4711` | `::ffff:192.0.2.66` | `192.0.2.66` (el `RemoteAddr` mapeado se reconoce como confiable y el resultado sale con `Unmap()`) |
  | `[2001:db8:ffff::1]:4711` (confiable IPv6) | `2001:db8:1::5` | `2001:db8:1::5` |
  | `203.0.113.5:4711` | con `Forwarded: for=192.0.2.66` y `X-Real-IP: 192.0.2.66` | `203.0.113.5` (solo se lee `X-Forwarded-For`) |
  | Cualquiera, `ClientIPFrom` dentro del middleware | `IsValid() == true` |
  | `ClientIPFrom` sobre un contexto sin el middleware | `netip.Addr{}` (`IsValid() == false`); el test documenta el comportamiento |
- **Green**: pasa la tabla.
- **Refactor**: el algoritmo es una función pura (`RemoteAddr`, valores de la cabecera, `trusted`
  → `netip.Addr`, error) con el middleware como envoltorio fino.

**T-B220 — Implementar `httpx.ClientIP` y `httpx.ClientIPFrom`** (plan §11.1). Es el único lugar
del código que lee `X-Forwarded-For` y `RemoteAddr` (INV-25, T-B011).

**T-B203 [T] — Middlewares de seguridad y observabilidad** · ADR-006, plan §10.2–10.3, §10.7, §9.2, DD-12, DD-24, DD-28, DD-30, DD-32, INV-21, INV-25, H-7, H-9, H-10
- **Red** (unitario, `httptest` sobre el mux raíz de T-B005 con stub de SPA):

  | Caso | Esperado |
  |---|---|
  | `POST /api/v1/...` con `Sec-Fetch-Site: cross-site` | `403 application/problem+json` con `code: forbidden` (*deny handler*, H-9); el handler de la API no se ejecutó; log `security_event=csrf_rejected` con `ip`; `csrf_rejected_total` +1 |
  | `POST` con `Origin` de otro host y sin `Sec-Fetch-Site` | `403` problem+json `forbidden` |
  | `POST` con `Sec-Fetch-Site: same-origin` | pasa |
  | `POST` con `Origin: https://localhost:5173`, `Host: localhost:5173` y `Sec-Fetch-Site: same-origin` (proxy de Vite con HTTPS local, plan §10.5.1) | pasa |
  | `GET` con `Sec-Fetch-Site: cross-site` | pasa (método seguro) |
  | **Toda** respuesta de `/api/v1/*`: `200` JSON, `201`, `202`, `204`, `4xx` (incluido el `405`) y `5xx` problem+json (H-7) | `Cache-Control: no-store` |
  | Un handler de prueba registrado como `GET /api/v1/tenant/logo` que fija su propio `Cache-Control` | el middleware no lo pisa (la excepción de DD-23 queda en manos del handler del logo) |
  | Toda respuesta (API, ops y SPA) con configuración no local | `Strict-Transport-Security`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` |
  | Toda respuesta con configuración local | `X-Content-Type-Options` y `Referrer-Policy` presentes; `Strict-Transport-Security` **ausente** (DD-24) |
  | Respuesta del stub de SPA | **sin** `no-store` agregado por la API (la caché de la SPA la decide `web`, T-F007) |
  | Log de un request con body `{"password": "..."}` y cookie de sesión | el log no contiene la contraseña, el token ni el header `Cookie` |
  | Log de request | contiene `request_id`, `route` (patrón chi, `ops` o `spa`), `status`, `duration_ms` e `ip` |
  | Log de request con `TRUSTED_PROXIES` = rango del `RemoteAddr` y `X-Forwarded-For: 192.0.2.66` (tercera revisión) | `ip=192.0.2.66`; sin proxies de confianza, `ip` = la de `RemoteAddr` |
  | (Sexta revisión, DD-32) Mux raíz con `NewCommonMiddleware` (`TRUSTED_PROXIES` = rango del `RemoteAddr`) y `X-Forwarded-For: 192.0.2.66, basura` | una línea `WARN` `event=bad_forwarded_for` cuyo `request_id` es igual a la cabecera `X-Request-Id` de la respuesta y al `request_id` de la línea de request; ninguna línea contiene `basura` |
  | Handler de la API que devuelve `db.ErrCanceled` después de que el cliente cortó (contexto del request cancelado) | no se escribe cuerpo; log de request `level=INFO`, `event=client_canceled`, `status=499`; `http_client_canceled_total` +1; **ningún** log `ERROR` (tampoco del recover) |
  | El mismo handler con el contexto del request vivo | `503 service_unavailable` |
- **Green**: pasa la tabla.

**T-B204 — Implementar middlewares** (comunes, en el mux raíz, en este orden: request id →
`httpx.ClientIP` (DD-32, T-B220; sexta revisión: va después de request id y su aviso
`bad_forwarded_for` lleva `request_id`) → recover → logging (con `ip` y el `499` de las cancelaciones) →
security headers (HSTS según el modo, DD-24) → `CrossOriginProtection` con
`SetDenyHandler(httpx.CSRFDenyHandler)`; de la API, dentro de chi: `no-store` → rate limit por
ruta → autenticación por grupo). `CommonMiddleware` recibe el modo local y
`cfg.TrustedProxies`.

**T-B205 [T] — Tokens y contraseñas** · ADR-007, INV-09, DD-6
- **Red** (unitario):

  | Caso | Esperado |
  |---|---|
  | `securetoken.New()` 1000 veces | 1000 valores distintos; 43 caracteres base64url (32 bytes); `hash` = SHA-256 del raw (32 bytes) |
  | `securetoken.Hash(raw)` | igual al hash devuelto por `New` |
  | `Hasher.Hash("…")` | string PHC `$argon2id$v=19$m=19456,t=2,p=1$…` con sal distinta cada vez |
  | `Verify` correcto / incorrecto | `true` / `false`, sin error |
  | `Verify` con hash de parámetros menores (`m=8192`) | `ok=true, needsRehash=true` |
  | `Verify` con string PHC corrupto | error (no `false` silencioso) |
  | `VerifyDummy` | tarda del mismo orden que `Verify` (tolerancia amplia; test marcado `-short` skip) |
  | 20 `Hash` concurrentes con semáforo de 4 | nunca más de 4 en curso (contador instrumentado) |
  | Validación de contraseña: 9 caracteres / 10 / 128 / 129 / igual al email | `too_short` / ok / ok / `too_long` / `same_as_email` |
- **Green**: pasa la tabla.

**T-B206 — Implementar `platform/securetoken`, `platform/password` y la validación de contraseña**.

**T-B207 [T] — Matriz de permisos y middleware** · FR-007, ADR-013, INV-12
- **Red** (unitario):

  | Caso | Esperado |
  |---|---|
  | `Can(admin, p)` para los 15 permisos | `true` |
  | `Can(operator, p)` | `true` exactamente para `customers.manage`, `projects.manage`, `quotes.manage`, `customer_receipts.create`, `balances.view`, `suppliers.view_contact`; `false` para los otros 9 (una fila por renglón de FR-007) |
  | `Can(Role("otro"), p)` | `false` |
  | `Permissions(role)` | coincide con la tabla y con el enum `Permission` del contrato (el test carga el YAML) |
  | `RequirePermission(p)` sin principal en el contexto | `401 unauthenticated` |
  | `RequirePermission(settings.manage)` con operador | `403 forbidden`; el handler interno **no** se ejecuta |
  | `RequirePermission(settings.manage)` con admin | llama al handler |
- **Green**: pasa la tabla.

**T-B208 — Implementar `internal/authz`**.

**T-B209 [T] — Auditoría** · FR-008, INV-15, INV-32, INV-33, DD-37, DD-38
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `Record` dentro de `InTenantTx(A)` | fila en `audit_log` con `tenant_id=A`, `request_id` del contexto |
  | `Record` con `Entry.TenantID = B` dentro de `InTenantTx(A)` | error (RLS); la transacción no deja fila |
  | `Record` y luego `ROLLBACK` de la operación | no queda fila (la auditoría es parte de la operación) |
  | `UPDATE`/`DELETE` sobre `audit_log` como rol de empresa | `42501` |
  | `Data` con clave `password` o `token` | error de programación (el Recorder las rechaza) |

  Sexta revisión (DD-37, INV-32). Todos los casos de credenciales corren **dentro de un
  `InTenantTx(A)` válido** y con un `Entry` válido salvo `Data` (el test actual pasa `tx = nil` y
  acepta cualquier error, así que no distingue el rechazo del secreto del de la transacción
  faltante). La función de la transacción **ignora** el error de `Record` y deja que la
  transacción haga `COMMIT`: así se demuestra que `Record` no insertó nada, no que la operación lo
  revirtió. Los valores secretos de prueba son largos y únicos (p. ej.
  `valor-secreto-de-prueba-<n>`) para poder buscarlos en el texto del error:

  | Caso | Esperado |
  |---|---|
  | Una clave por fila, con valor string: `password`, `new_password`, `passwd`, `passphrase`, `token`, `reset_token`, `Authorization`, `proxy-authorization`, `Cookie`, `Set-Cookie`, `secret`, `client_secret`, `api_key`, `X-API-Key`, `apiKey`, `private_key`, `credentials`, `signature`, `csrf_token`, `X-CSRF-Token`, `xsrf`, `auth`, `session`, `session_id`, `SID`, `otp`, `pin` | `errors.Is(err, audit.ErrSecretInData)`; el texto del error nombra la clave y **no** contiene el valor; 0 filas nuevas en `audit_log` después del `COMMIT` |
  | Anidadas: `{"headers": map[string]string{"Authorization": v}}`, `{"headers": map[string]any{"Set-Cookie": v}}`, `{"items": []any{map[string]any{"api_key": v}}}` | `ErrSecretInData`; el error incluye la ruta (`headers.Authorization`, `headers.Set-Cookie`, `items[0].api_key`) y no el valor |
  | Valores con clave inocua (`note`): `"Bearer abc.def"`, `"basic dXNlcjpwYXNz"`, `"  Digest username=x"`, un JWT (`eyJ…` en tres segmentos base64url), el `raw` de `securetoken.New()` | `ErrSecretInData` |
  | El `raw` de `securetoken.New()` como elemento de `{"fields": []string{"name", raw}}` | `ErrSecretInData` (las listas también se recorren) |
  | Tipos no admitidos: `struct{ A string }{}`, `[]byte("a")`, `json.RawMessage("{}")`, un `*string`, `map[string]int{}`, `float64(1)` | `errors.Is(err, audit.ErrUnsupportedData)`; 0 filas |
  | **Sin falsos positivos**: el `data` de cada acción del catálogo de `data-model.md` §2.6 con valores representativos (`{"industry_template_code": "generic"}`, `{"fields": []string{"name", "timezone"}}`, `{"content_type": "image/png"}`, `{"reason": "bad_password"}`, `{"sessions_revoked": int64(2)}`, `{"role": "operator", "trigger": "password_reset_request"}`, `{"from": "admin", "to": "operator", "status": "invited"}`, `{"to_status": "active"}`) y los tipos admitidos restantes (`bool`, `int`, `int32`, `uuid.UUID`, `time.Time`, `nil`) | una fila por caso |
  | `Data` limpio con `tx = nil` | `errors.Is(err, audit.ErrTxRequired)` |

  Séptima revisión (DD-37 (4), INV-32; *Accepted*): credencial **incrustada** en un texto bajo una
  clave inocua (el hueco que señaló la última revisión del PR #8). Se escriben primero y **fallan
  hoy** (la validación solo mira el valor entero), salvo la tabla "sin falsos positivos", que ya
  pasa y fija el comportamiento. `raw` es el de `securetoken.New()`.

  Integración, con el mismo esquema que los casos de la sexta revisión (`InTenantTx(A)` válido,
  `COMMIT` ignorando el error de `Record`):

  | `Data` | Esperado |
  |---|---|
  | `{"note": "see https://crm.example/reset-password#token=" + raw}` (el caso de la revisión) | `ErrSecretInData`; el error nombra `note` y no contiene `raw`, `token=` ni `://`; 0 filas después del `COMMIT` |
  | `{"items": []any{map[string]any{"note": "/accept-invitation#token=" + raw}}}` | `ErrSecretInData` con la ruta `items[0].note` |

  Unitarios (sin Docker; `package audit`, sobre la función no exportada que valida `Data`; un
  `map[string]any{"note": valor}` por fila salvo que diga otra cosa):

  | Valor | Esperado |
  |---|---|
  | `"token=valor-secreto-de-prueba-1"` | `ErrSecretInData` (clave incrustada; el valor no tiene forma de token) |
  | `"x reset_token = valor-secreto-de-prueba-2"` | `ErrSecretInData` (espacios antes del `=`) |
  | `"Authorization: Bearer valor-secreto-de-prueba-3"` | `ErrSecretInData` |
  | `"Cookie: __Host-crm_session=valor-secreto-de-prueba-4"` | `ErrSecretInData` |
  | `"X-API-Key:valor-secreto-de-prueba-5"` / `"pin: 1234"` | `ErrSecretInData` / `ErrSecretInData` (`pin` va por igualdad) |
  | `"reintentar con " + raw + " más tarde"` / `"(" + raw + ")"` | `ErrSecretInData` (secuencia de 43 incrustada) |
  | `{"fields": []string{"name", "ver " + raw}}` | `ErrSecretInData` con la ruta `fields[1]` |
  | En todas las filas anteriores | el texto del error no contiene `valor-secreto-de-prueba-<n>` ni `raw` |
  | **Sin falsos positivos**: `"password_reset_request"` (sin `=` ni `:`), `"Motivo: el cliente pidió anular el cobro de las 10:30"`, `"contraseña: cambiada"`, `"https://crm.example/settings?tab=users"`, `"sessions_revoked=2"`, `uuid.New().String()`, 22 dígitos seguidos (forma de un CBU), 64 caracteres hexadecimales (forma de un SHA-256), 42 y 44 caracteres base64url seguidos | sin error |

  Sexta revisión (DD-38, INV-33). Integración, `Record` dentro de `InTenantTx(A)`; después del
  `COMMIT` se lee `user_agent` de la fila:

  | `Entry.UserAgent` | Esperado |
  |---|---|
  | 513 caracteres ASCII | `Record` sin error (hoy falla el `CHECK` y revierte la operación); se guardan los primeros 512 |
  | 600 veces `ñ` (2 bytes cada una) | 512 runas (`char_length = 512`), UTF-8 válido |
  | `"Mozilla/5.0 \xff\xfe x"` (bytes que no son UTF-8) | sin error; se guarda `"Mozilla/5.0 �� x"`: un `U+FFFD` por **cada byte** inválido (DD-38; texto precisado en la séptima revisión, sin cambio de comportamiento) |
  | `"a\x00b"` | se guarda `"ab"` |
  | `""` | `user_agent IS NULL` |

  Unitario de `httpx.NormalizeUserAgent` (sexta revisión):

  | Entrada | Salida |
  |---|---|
  | `""` / 512 ASCII / 513 ASCII | `""` / igual / los primeros 512 |
  | 511 ASCII + `"ñ"` + `"x"` (513 runas) | 512 runas, terminando en `ñ` (nunca medio carácter) |
  | `"\xff"` / `"a\x00b"` | `"�"` / `"ab"` |
  | (Séptima revisión) `"a\xff\xfeb"` / `"\xe2\x82x"` (carácter de 3 bytes truncado a 2) | `"a��b"` / `"��x"`: un `U+FFFD` por byte, no por tramo (no es `strings.ToValidUTF8`). Caracteriza el comportamiento actual: pasa sin cambios de código |
  | Propiedad, sobre 1000 entradas aleatorias de bytes | `utf8.ValidString(out)`, sin `\x00`, `utf8.RuneCountInString(out) <= httpx.MaxUserAgentRunes` |
- **Green**: pasa la tabla.

**T-B210 — Implementar `platform/audit`**. Sexta revisión: `containsSecret` se reemplaza por la
validación de DD-37 (tipos admitidos, clave normalizada a minúsculas sin separadores contra las dos
listas, valores `Bearer`/`Basic`/`Digest`, JWT y formato de `securetoken`), que corre **antes** de
mirar `tx` y devuelve los centinelas de plan §11.1 envueltos con la ruta
(`fmt.Errorf("audit: data.%s: %w", ruta, ErrSecretInData)`), nunca con el valor; `ErrTxRequired`
reemplaza al `errors.New` actual; `Record` guarda `httpx.NormalizeUserAgent(e.UserAgent)` (DD-38),
función nueva de `platform/httpx` junto con la constante `MaxUserAgentRunes`. Séptima revisión
(DD-37 (4), *Accepted*): además de las reglas de valor de (3), cada `string` se recorre buscando
**(a)** toda secuencia maximal de letras, dígitos, `_` o `-` seguida de `=` o `:` (con espacios
opcionales en el medio), que se evalúa con la misma regla de claves de (2) (`isCredentialKey`); y
**(b)** toda secuencia maximal de **exactamente 43** caracteres de `[A-Za-z0-9_-]` (maximal: el
carácter anterior y el siguiente, si existen, no son de ese conjunto). La regla de (3) "son
exactamente 43 caracteres" queda como caso particular de (b) y se puede reemplazar por ella sin
cambiar ningún caso existente. El error es el mismo de (3) (`audit: data.<ruta>: ErrSecretInData`),
sin el valor ni la clave incrustada. Un recorrido por runas alcanza; si se usa `regexp`, se compila
una vez a nivel de paquete.

**T-B211 [T] — Outbox y worker** · ADR-010, ADR-024, ADR-025, INV-09, INV-16, INV-28, INV-29, INV-30, INV-31, DD-35, plan §9.4
- **Red** (integración, `Handler` falso configurable, `Clock` falso; los *hooks* de test no
  exportados del `Dispatcher` pueden forzar fallos en `GetMessage` y en el marcado):

  | Caso | Esperado |
  |---|---|
  | `Enqueue` en `InTenantTx(A)` + `COMMIT`, luego un ciclo del `Dispatcher` | el fake recibe 1 email; fila `sent`, `payload IS NULL`, `sent_at` puesto |
  | `Enqueue` + `ROLLBACK` | el worker no envía nada |
  | Fake devuelve `DeliveryError{Cause: network, Phase: data, Detail: "timeout"}` (quinta revisión) | `pending`, `attempts=1`, `next_attempt_at = now + 1 min`, `last_error = "network data: timeout"`; log `WARN` `outcome=retry` con `error_cause=network` y `smtp_phase=data` |
  | (Quinta revisión, M6) `Enqueue` con el `Clock` falso | `created_at` y `next_attempt_at` de la fila son exactamente `clock.Now()` (sin compensaciones de +1 s en los tests) |
  | Errores recuperables sucesivos | backoff 1, 5, 15, 60 min, 6 h (y 6 h en adelante) |
  | 8.º error recuperable | `failed`, `payload IS NULL`, `failed_at` puesto; log `ERROR` `outcome=failed`, `reason=max_attempts` |
  | (Quinta revisión) `DeliveryError{config, connection, 535, "5.7.8", "Authentication credentials invalid"}` | `pending`, `attempts=1`, `last_error = "config connection 535 5.7.8: Authentication credentials invalid"`; log **`ERROR`** `outcome=retry`, `error_cause=config`, `smtp_code=535`; **no** pasa a `failed` |
  | (Quinta revisión) Dos mensajes vencidos; el fake falla el primero en `Phase: connection` (cualquier causa) | el ciclo termina después del primero: el fake recibió **una** llamada; el segundo sigue intacto y lo toma el ciclo siguiente |
  | (Quinta revisión) Dos mensajes vencidos; el fake falla el primero con `DeliveryError{transient, rcpt_to, 452, "4.2.2", "Mailbox full"}` | recuperable con log `WARN`; el ciclo **sigue** y el segundo se envía |
  | (Quinta revisión) `DeliveryError{recipient, rcpt_to, 550, "5.1.1", "<persona@example.com>: User unknown"}` | `failed` al primer intento, `payload IS NULL`; `last_error = "recipient rcpt_to 550 5.1.1: [redacted] User unknown"`; log `WARN` `outcome=failed`; ni `last_error` ni el log contienen `@` |
  | (Quinta revisión) `DeliveryError{bug, compose, Detail: "unknown email template"}` | `failed` al primer intento; log **`ERROR`** |
  | (Quinta revisión) El fake devuelve `errors.New("x")` (no es `DeliveryError`) | recuperable con `last_error = "config unknown: unclassified handler error"`; log `ERROR` con `err_type`, sin el texto `x` |
  | (Quinta revisión) El fake devuelve `context.DeadlineExceeded` con el contexto del ciclo vivo | recuperable, `last_error = "network unknown: timeout"` |
  | (Quinta revisión) El fake captura el `ctx` que recibe | tiene *deadline* ≤ `now + outbox.SendBudget` (20 s) |
  | (Quinta revisión) Payload con JSON inválido (lo escribe el test como dueño de la tabla) | `failed`, `last_error = "bug compose: invalid payload"`; log **`ERROR`** (hoy sale en `WARN`) |
  | Mensaje con `next_attempt_at` futuro | no se toma |
  | Dos `Dispatcher` concurrentes con 20 mensajes | cada mensaje se envía **una** vez (`FOR UPDATE SKIP LOCKED`) |
  | Mensajes de `A` y `B` | cada uno se lee y marca bajo el rol de su empresa (`current_user` capturado por el fake vía hook de test) |
  | `UPDATE` que deja `sent` con payload | la base lo rechaza (`outbox_scrub_chk`) |
  | (Tercera revisión) El fake bloquea hasta que se cancela el contexto del `Dispatcher` y devuelve `context.Canceled` (apagado a mitad del envío) | el mensaje queda **exactamente** como estaba: `pending`, `attempts`, `next_attempt_at` y `last_error` sin cambios; log `INFO` con `outcome=canceled`; ningún log `ERROR`; en el próximo arranque se toma de nuevo |
  | (Quinta revisión, DD-35) El fake bloquea hasta que se cancela el contexto del `Dispatcher` y después devuelve **`nil`** (el envío terminó durante el apagado) | el mensaje queda `sent` (la transacción usa `context.WithoutCancel`); no se reenvía en el próximo arranque |
  | (Quinta revisión, DD-35) El contexto del `Dispatcher` ya está cancelado antes del ciclo | no toma ningún mensaje |
  | (Quinta revisión, INV-31) Mensaje viejo de una empresa `X` cuya fila de `tenants` existe pero su rol no (el test borra `crm_t_<X>` como superusuario del contenedor) + mensaje más nuevo de `A` | en el **primer** ciclo el de `A` queda `sent`; el de `X` sigue `pending`, con `attempts` y `last_error` sin cambios y `next_attempt_at = now + 10 s` (edad < 10 s); log `ERROR` `outcome=deferred`, `step=as_tenant`, con `err` |
  | (Quinta revisión) *Hook* que hace fallar `GetMessage` para un mensaje | aplazado como arriba, `step=get_message`; el lote sigue |
  | (Quinta revisión) *Hook* que hace fallar `MarkSent` con un error que no es `db.ErrUnavailable` | el mensaje queda `pending` y aplazado (`step=mark`); durante ese ciclo el fake recibió **una** sola llamada por ese mensaje |
  | (Quinta revisión) *Hook* que hace fallar `AsTenant` con `db.ErrUnavailable` | el ciclo termina; el mensaje **no** se aplaza (`next_attempt_at` sin cambios); log `ERROR` `event=outbox_cycle_failed` con `err` |
  | (Quinta revisión) Aplazar un mensaje que otro `Dispatcher` ya marcó `sent`, o cuyo `next_attempt_at` cambió | 0 filas, sin error |
  | (Quinta revisión) `Run` con un ciclo que falla | el log `outbox_cycle_failed` incluye `err` |
  | (Quinta revisión, INV-29) `SHOW idle_in_transaction_session_timeout` en una conexión de `crm_app` | ≥ `outbox.SendBudget + 10 s` |

  Unitarios (quinta revisión):

  | Caso | Esperado |
  |---|---|
  | `deferDelay(edad)` con edad −5 s / 0 / 9 s / 12 s / 14 min / 20 min | 10 s / 10 s / 10 s / 12 s / 14 min / 15 min |
  | `DeliveryError.LastError()` con y sin código, con y sin código extendido, y fase `unknown` | el formato exacto de ADR-024 §3 |
  | `Detail` con `\r\n`, tabulaciones y espacios repetidos | una sola línea, espacios simples, sin espacios en los extremos |
  | `Detail` con `<a@b.example>`, `a@b.example,` y `"a@b.example"` | cada token → `[redacted]`; el resultado no contiene `@` |
  | (Sexta revisión, ADR-025 §2) `Detail` con `https://crm.example/reset-password#token=<43 caracteres base64url>` | ese campo → `[redacted]`; el resultado no contiene `token=`, `://` ni el valor |
  | `Detail` con `#token=<43>` (sin esquema), con un token suelto de 43 caracteres seguido de `.`, y con un JWT | cada campo → `[redacted]` |
  | `Detail` `"id 0123456789abcdefghi"` (19 seguidos) y `"id 0123456789abcdefghij"` (20) | sin cambios / `"id [redacted]"` |
  | `Detail` `"Authentication credentials invalid"`, `"client host blocked"`, `"Mailbox full"` | sin cambios |
  | (Sexta revisión, ADR-025 §1) `DeliveryError{config, data, 554, "5.7.1", Detail: "Message rejected, URL https://crm.example/x#token=abc listed"}` | `LastError() = "config data 554 5.7.1: response text omitted"` |
  | `DeliveryError{recipient, data, 550, "5.1.1", Detail: "Recipient rejected"}` / `DeliveryError{network, data, 0, "", Detail: "timeout"}` | `"recipient data 550 5.1.1: response text omitted"` / `"network data: timeout"` (sin código SMTP, el detalle del vocabulario fijo se conserva) |
  | `Detail` de 2000 caracteres multibyte | exactamente 1000 runas, terminando en `…` |
  | `err.Error()` de un `*DeliveryError` | igual a `LastError()` |
  | `errors.As` sobre `fmt.Errorf("x: %w", deliveryErr)` | recupera el `*DeliveryError` |
  | `Cause.Permanent()` y `Cause.LogLevel()` para las 5 causas | `recipient` y `bug` definitivos; `config` y `bug` en `ERROR`; el resto `WARN` |
- **Green**: pasa la tabla. **Refactor**: backoff, `deferDelay` y la decisión "cancelación /
  recuperable / definitivo / aplazar / terminar el ciclo" como funciones puras con su propio test
  (plan §9.4); un único lugar arma los campos de log del worker.

**T-B212 — Implementar `platform/outbox` (`Enqueue`, `Dispatcher` con *polling* de 2 s y lote de 10, arranque y parada con `context`)**. Las queries del worker van en `internal/platform/outbox/store/worker.sql` (plan §4.4). Quinta revisión: `DeliveryError`, `Cause`, `Phase` y `SendBudget` según plan §9.3 (se borra `PermanentError`); `Enqueue` recibe el `clock.Clock` y fija `created_at` y `next_attempt_at` con `clock.Now()` (DD-18; resuelve M6); `LockDueMessage` devuelve también `next_attempt_at` y `created_at`; query `DeferMessage` (plan §9.4) y su nombre en `queryrules.DefaultExceptions`; `deferDelay`; transacción con `context.WithoutCancel` y `Handle` con `context.WithTimeout(…, SendBudget)` (DD-35). Sexta revisión (ADR-025 §1–§2): `LastError()` usa el detalle fijo `response text omitted` cuando `Phase == PhaseData && SMTPCode != 0`, y `sanitizeDetail` redacta además los campos con `://` o con 20 o más caracteres seguidos de `[A-Za-z0-9+/=_-]`.

**T-B213 [T] — Adaptador SMTP y plantillas** · ADR-010, ADR-024, ADR-025, DD-14, DD-24, DD-35, INV-28, INV-29, INV-30
- **Red** (integración contra Mailpit en contenedor; su API HTTP para leer lo recibido):

  | Caso | Esperado |
  |---|---|
  | Enviar `password_reset` con `{link}` y `APP_BASE_URL=https://crm.example` | llega a Mailpit con asunto en español, partes texto y HTML, enlace `https://crm.example/reset-password#token=…` (token en el **fragmento**, DD-14) |
  | Plantillas `email_verification` e `invitation` | enlaces `…/verify-email#token=…` y `…/accept-invitation#token=…`; nombre de empresa y rol en español ("Administrador"/"Operador"); sin campos vacíos |
  | `APP_BASE_URL=https://localhost:5173` | enlaces a `https://localhost:5173/…` (desarrollo con Vite y HTTPS local, plan §10.5.1) |
  | Destinatario con `\r\n` | `DeliveryError{recipient, compose}` antes de conectar |
  | SMTP inalcanzable (puerto cerrado) | `DeliveryError{network, connection}`, `LastError() = "network connection: connection refused"` |
- **Red** (quinta revisión, ADR-024; integración contra un **servidor SMTP falso en proceso**: un
  `net.Listener` que responde un guion fijo y registra los comandos recibidos; responde `250` a
  `NOOP`. Para los casos de AUTH, el servidor anuncia `AUTH CRAM-MD5` sin TLS, porque go-mail sin
  cifrado solo autodescubre SCRAM, NTLM o CRAM-MD5, y el test arma el adaptador con usuario y sin
  TLS con un constructor no exportado para tests; en producción la política TLS no cambia):

  | Guion del servidor falso | Esperado (`LastError()` del `*DeliveryError`) |
  |---|---|
  | Saludo `554 5.7.1 client host blocked` | `config connection 554 5.7.1: client host blocked`; `Cause.Permanent() == false` (el caso de la revisión) |
  | Saludo `421 4.3.2 Service not available` | `transient connection 421 4.3.2: Service not available` |
  | `EHLO` y `HELO` responden `550 not allowed` | causa `config`, fase `connection`, código `550` |
  | `AUTH` responde `535 5.7.8 Authentication credentials invalid` | `config connection 535 5.7.8: Authentication credentials invalid` (el caso de la revisión) |
  | `AUTH` responde `454 4.7.0 Temporary authentication failure` | `transient connection 454 4.7.0: Temporary authentication failure` |
  | Con usuario configurado y sin `AUTH` anunciado | causa `config`, fase `connection`, código 0, sin `@` |
  | `MAIL FROM` responde `550 5.7.1 Sender not authorized` | `config mail_from 550 5.7.1: Sender not authorized` |
  | `MAIL FROM` responde `451 4.3.0 Try again later` | `transient mail_from 451 4.3.0: Try again later` |
  | `RCPT TO` responde `550 5.1.1 <destinatario del mensaje>: User unknown`, con `ENHANCEDSTATUSCODES` anunciado | `recipient rcpt_to 550 5.1.1: [redacted] User unknown`; `Permanent() == true`; sin `@` |
  | `RCPT TO` responde `550 User unknown`, sin `ENHANCEDSTATUSCODES` | `recipient rcpt_to 550: User unknown` |
  | `RCPT TO` responde `554 5.7.1 Relay access denied` | `config rcpt_to 554 5.7.1: Relay access denied` (recuperable) |
  | `RCPT TO` responde `452 4.2.2 Mailbox full` | `transient rcpt_to 452 4.2.2: Mailbox full` |
  | Fin de datos responde `554 5.7.1 Message rejected` | `config data 554 5.7.1: response text omitted` (sexta revisión, ADR-025 §1: en la fase `data` no se usa el texto del proveedor) |
  | Fin de datos responde `550 5.1.1 Recipient rejected` | `recipient data 550 5.1.1: response text omitted` |
  | Fin de datos `250` y después cierra la conexión sin responder el `QUIT` | `nil` (entregado: `IsDelivered()`) |
  | Fin de datos `250` | el comando siguiente registrado es `QUIT`, no `RSET` (`WithoutRset`) |
  | Respuesta `5xx` de 3 líneas, 2000 caracteres y una dirección con `@` en el medio | `LastError()` en una línea, ≤ 1000 caracteres, sin `@` |
  | Acepta la conexión TCP y nunca manda el saludo | `network connection: timeout`, en ≤ 6 s (5 s por etapa + tolerancia) |
  | Responde bien hasta `DATA` (`354`) y nunca responde al fin de datos | `network data: timeout`, en ≤ 6 s después de enviar el contenido |
  | Contexto cancelado antes de llamar | `context.Canceled` (`errors.Is`), sin conectar |
  | Contexto cancelado mientras el servidor demora el saludo | cuando `Send` vuelve, devuelve `context.Canceled`, no un `DeliveryError` |
  | (Sexta revisión, DD-35) Contexto con *deadline* que vence mientras el servidor demora el saludo | `Send` devuelve `context.DeadlineExceeded` (`errors.Is`), no un `DeliveryError` (caracteriza el comportamiento actual: puede pasar sin cambios de código) |
  | (Sexta revisión, ADR-025 §3) `RCPT TO` responde `550 5.7.1 Relay access denied`, **sin** `ENHANCEDSTATUSCODES` | `config rcpt_to 550 5.7.1: Relay access denied`; `Permanent() == false` (hoy sale `recipient`) |
  | `RCPT TO` responde `550 5.1.1 <destinatario del mensaje>: User unknown`, sin `ENHANCEDSTATUSCODES` | `recipient rcpt_to 550 5.1.1: [redacted] User unknown` |
  | `RCPT TO` responde `554 5.1.1 Unknown user`, sin `ENHANCEDSTATUSCODES` | `recipient rcpt_to 554 5.1.1: Unknown user` |
  | `RCPT TO` responde `550 4.2.2 Mailbox full` (clase incoherente), sin `ENHANCEDSTATUSCODES` | `recipient rcpt_to 550: 4.2.2 Mailbox full` (el extendido se ignora; decide el `550`) |
  | Saludo `554 4.7.1 blocked` (clase incoherente) | `config connection 554: 4.7.1 blocked` |
  | (Sexta revisión, ADR-025 §1) Fin de datos responde `554 5.7.1 Message rejected, URL <el enlace del mensaje, con #token=…> listed` | `config data 554 5.7.1: response text omitted`; `LastError()` no contiene el token ni `token=` |
  | (Sexta revisión, ADR-025 §2) `MAIL FROM` responde `550 5.7.1 Sender not verified, see https://provider.example/help?id=1` | `config mail_from 550 5.7.1: Sender not verified, see [redacted]` |

  Unitarios (quinta revisión):

  | Caso | Esperado |
  |---|---|
  | Constantes del adaptador: 4 × timeout por etapa | ≤ `outbox.SendBudget` |
  | Regla del destinatario (fase, código, extendido): `rcpt_to 550 ""`, `rcpt_to 551 ""`, `rcpt_to 553 ""`, `rcpt_to 554 ""`, `rcpt_to 550 5.1.1`, `rcpt_to 550 5.2.2`, `rcpt_to 550 5.7.1`, `data 550 5.1.1`, `data 550 ""`, `mail_from 550 5.1.1`, `connection 550 5.1.1` | `recipient` solo para `rcpt_to 550 ""`, `rcpt_to 551 ""`, `rcpt_to 553 ""`, `rcpt_to 550 5.1.1`, `rcpt_to 550 5.2.2` y `data 550 5.1.1`; todos los demás `config` |
  | Errores de la fase de conexión: `net.Error` con `Timeout()`, `*net.DNSError`, `ECONNREFUSED`, `io.EOF`, error de certificado x509 | `network` (`timeout`, `dns lookup failed`, `connection refused`, `connection closed`) y `config` (`tls handshake failed`) |
  | Handler de plantillas con plantilla desconocida, token faltante o rol inválido | `DeliveryError{bug, compose}` con texto fijo; el texto no contiene el token |
  | (Sexta revisión, ADR-025 §3) Lectura del código extendido del texto, `(código, texto)` → `(extendido, resto)`: `(550, "5.1.1 User unknown")`, `(452, "4.2.2 Mailbox full")`, `(550, "4.2.2 Mailbox full")`, `(550, "User unknown 5.1.1")`, `(550, "5.1.1")`, `(550, "5.1.1234 x")`, `(550, "")` | `("5.1.1", "User unknown")`, `("4.2.2", "Mailbox full")`, `("", "4.2.2 Mailbox full")`, `("", "User unknown 5.1.1")`, `("5.1.1", "")`, `("", "5.1.1234 x")`, `("", "")` |
- **Green**: pasa la tabla.

**T-B214 — Implementar `platform/mailer` (go-mail) y las plantillas `identity/emails` (es-AR)**. Quinta revisión: clasificación de ADR-024 §1–§3 en el adaptador (`gomail.WithTimeout(5 * time.Second)`, `gomail.WithoutRset()`, `nil` si `Msg.IsDelivered()`); el detalle de un `SendError` se arma como dice ADR-024 §3 (sin `affected recipient(s)`); destinatario inválido → `recipient`, asunto inválido → `bug`, remitente inválido → `config`, todos en fase `compose`; el handler de plantillas devuelve `DeliveryError{Cause: CauseBug, Phase: PhaseCompose}` con textos fijos. Sexta revisión (ADR-025 §3, DD-35): una sola función lee el código extendido del comienzo del texto (forma `d.d.d` seguida de espacio o fin, y misma clase que el código básico) y la usan la fase `connection` y `classifySendError` cuando `EnhancedStatusCode()` está vacío; el comentario de `Mailer.Send` que señala la diferencia con DD-35 se reemplaza por una referencia a DD-35. La omisión del texto en la fase `data` y la redacción ampliada viven en `outbox.DeliveryError.LastError()` (T-B212), no en el adaptador.

**T-B215 [T] — Adaptador S3** · ADR-011, DD-36
- **Red** (integración contra MinIO en contenedor, con la imagen `containers.MinIO` de DD-36):

  | Caso | Esperado |
  |---|---|
  | `Put` + `Get` | mismos bytes y `ContentType` |
  | `Get` de clave inexistente | `objectstore.ErrNotFound` |
  | `Delete` de clave inexistente | sin error (idempotente) |
  | Endpoint caído | error envuelto clasificado como no disponible |
  | (Quinta revisión) Test unitario de `internal/testsupport/containers` que lee `compose.yaml` | el `image:` de los servicios `postgres`, `mailpit` y `minio` es exactamente `containers.Postgres`, `containers.Mailpit` y `containers.MinIO` |
  | (Quinta revisión) `containers.MinIO` | contiene `ghcr.io/coollabsio/minio:RELEASE.2025-10-15T17-29-55Z@sha256:`; ningún archivo del repo fuera de la documentación nombra `quay.io/minio`, `minio/minio:` ni `bitnamilegacy/` |
- **Green**: pasa la tabla.

**T-B216 — Implementar `platform/objectstore` (minio-go)**. Quinta revisión (DD-36): paquete `internal/testsupport/containers` con las constantes `Postgres` (`postgres:18`), `Mailpit` (`axllent/mailpit:v1.27`) y `MinIO` (`ghcr.io/coollabsio/minio:RELEASE.2025-10-15T17-29-55Z@sha256:<digest>`); `pgtest`, los dos tests que levantan Mailpit y el de MinIO usan esas constantes; `compose.yaml` usa las mismas referencias, mantiene `command: server /data --console-address ":9001"` y pierde el comentario sobre `quay.io`. El digest es el del **índice multiplataforma** de ese tag (lo obtiene el desarrollador con `docker buildx imagetools inspect`). Si ese tag no se puede descargar sin login, no se elige otra imagen por cuenta propia: se usa el respaldo de DD-36 (`cgr.dev/chainguard/minio` por digest) y se avisa al arquitecto para actualizar DD-36 y la nota de ADR-011. (Séptima revisión: este ajuste **no** se aplicó en la rama de la Fase 2; por decisión del usuario del 2026-10-02 se aplica, obligatorio, al comienzo de la Fase 3: paso 4 de la tabla de "Estado de la implementación".)

**T-B217 [T] — Rate limiter** · DD-9, DD-32, INV-25
- **Red** (unitario, reloj falso): 5 pedidos permitidos y el 6.º rechazado con `RetryAfter > 0`;
  claves independientes; recarga con el tiempo; limpieza de claves inactivas (sin crecer sin
  límite). Además (tercera revisión):

  | Caso | Esperado |
  |---|---|
  | `ratelimit.IPKey(192.0.2.7)` | `192.0.2.7/32` |
  | `IPKey(2001:db8:1:2:aaaa::1)` y `IPKey(2001:db8:1:2:bbbb::9)` | el mismo prefijo `2001:db8:1:2::/64` |
  | `IPKey(2001:db8:1:2::1)` y `IPKey(2001:db8:1:3::1)` | prefijos distintos |
  | `IPKey(::ffff:192.0.2.7)` | igual a `IPKey(192.0.2.7)` |
  | Middleware de rate limit (httptest con `ClientIP` delante): 5 requests desde `2001:db8:1:2::1` y el 6.º desde `2001:db8:1:2::ffff` | el 6.º recibe `429` (mismo /64) |
  | 5 requests desde `2001:db8:1:2::1` y 1 desde `2001:db8:1:3::1` | el último pasa (otro /64) |
  | Requests con el mismo `RemoteAddr` de un proxy de confianza y `X-Forwarded-For` de dos clientes distintos | cupos independientes (la clave sale de `ClientIPFrom`, nunca de `RemoteAddr`) |
- **Green**: pasa la tabla.

**T-B218 — Implementar `platform/ratelimit` (con `IPKey`) y el middleware por ruta** (`429
rate_limited` + `Retry-After`). La clave por IP es `IPKey(httpx.ClientIPFrom(ctx))` (DD-32). El
middleware consume el cupo **antes** de ejecutar el handler, así cuentan tanto los éxitos como
los rechazos (DD-9).

**Checkpoint Fase 2**: `make check` en verde. Quinta revisión: además, `docker compose up -d` levanta MinIO con la imagen de DD-36 sin login a ningún registro.

---

### Fase 3 — Historia 1: Registrar una empresa (P1) — primer slice vertical

**Objetivo**: un visitante se registra, queda logueado y ve su sesión en `/me`; el email de
verificación llega a Mailpit.

**Prueba independiente**: `POST /api/v1/auth/signup` → `201` + cookie → `GET /api/v1/me` con esa
cookie → `200` con rol `admin`, los 15 permisos y `email_verified: false`; en Mailpit hay un email
de verificación. Repetir el registro con el mismo email → `409 email_already_registered` con
`suggested_action: password_reset`.

Antes de T-B301: los cuatro ajustes de la séptima revisión (tabla "Fase 3" de "Estado de la
implementación"), en el orden de esa tabla.

**T-B311 [T] — Validador del contrato para los tests HTTP** · ADR-012, ADR-014 (nota 2026-10-02), principio VI, DD-17
(Numeración agregada en la séptima revisión, *Accepted* (aprobada por el usuario el 2026-10-02); se
hace **antes** de T-B301, porque T-B301, T-B305 y T-B309 validan contra el contrato con este
helper. Cierra el hueco diferido de T-B201/T-B004.)
- **Red** (unitario, sin Docker, en `internal/testsupport/contract`; servidores y respuestas de
  prueba armados a mano con `httptest`, sin el mux real; los casos usan los métodos que devuelven
  `error`, así no hace falta un `testing.TB` falso):

  | Caso | Esperado |
  |---|---|
  | `contract.Load()` desde el directorio del paquete | encuentra la raíz del módulo subiendo hasta el `go.mod`, carga `specs/001-empresas-usuarios/contracts/openapi.yaml` y `ValidateDocument()` no reporta errores (el contrato v0.4.1 es OpenAPI 3.1 válido) |
  | `GET /api/v1/industry-templates` → `200` `application/json` con un `items` válido | `CheckResponse` devuelve `nil` (el prefijo `/api/v1` de `servers` se quita para encontrar la operación) |
  | La misma respuesta con una propiedad de más en un item | error que nombra la propiedad (el esquema tiene `additionalProperties: false`) |
  | `POST /api/v1/auth/signup` → `409` `application/problem+json` con un cuerpo válido de `EmailAlreadyRegisteredProblem` | `nil`; el mismo cuerpo sin `suggested_action` → error |
  | `POST /api/v1/auth/signup` → `503` problem+json `service_unavailable` con `Retry-After: 2` | `nil` (la operación declara `5XX`); con `Retry-After: 0` → error (`minimum: 1`) |
  | `POST /api/v1/auth/signup` → `413` problem+json `payload_too_large` | `nil` (declarado desde el contrato v0.4.1); el mismo `413` en `GET /api/v1/industry-templates` → error (no declarado: esa operación no tiene body) |
  | `POST /api/v1/auth/signup` → `418` | error: status no declarado para la operación |
  | `POST /api/v1/auth/signup` → `409` con `Content-Type: application/json` | error: tipo de contenido no declarado para ese status |
  | `POST /api/v1/auth/logout` → `204` sin cuerpo | `nil` |
  | `DELETE /api/v1/industry-templates` → `405` problem+json `method_not_allowed` con `Allow: GET` | `nil` (respuesta global, contra `Problem`); sin `Allow` → error; con status `200` → error (método fuera del contrato) |
  | `GET /api/v1/no-existe` → `404` problem+json `not_found` | `nil` (respuesta global, contra `Problem`); un cuerpo sin `code` → error; con status `200` → error (ruta fuera del contrato) |
  | `CheckSchema("ValidationProblem", body)` con `errors` de `{field, code}` válidos / con un `code` fuera de `FieldErrorCode` | `nil` / error |
  | `CheckSchema("NoExiste", body)` | error que nombra el esquema |
  | Después de `CheckResponse` y de `CheckRequest` | el test puede leer los cuerpos completos (el helper los restituye) |
  | `CheckResponse`, `CheckRequest` y `Transport` reemplazan un body original | cierran el `ReadCloser` original después de copiarlo, también si la lectura falla; la copia sigue disponible para el caller |
  | `Transport` sobre un servidor de prueba: `POST /api/v1/auth/signup` con un cuerpo válido → `201` con `SessionInfo` y `Set-Cookie` | la función de reporte no se llamó |
  | `Transport`: el servidor de prueba acepta con `201` un request con un campo de más | se reporta un error **del request** (un `2xx` exige un request válido) |
  | `Transport`: el mismo request con campo de más → `400 malformed_request` | sin error del request (un no-`2xx` no valida el request); la respuesta sí se valida |
  | 20 validaciones concurrentes sobre el mismo `Validator` (`t.Parallel`) | sin carreras con `-race` |
- **Green**: pasa la tabla.
- **Refactor**: una sola función decide "operación del contrato o respuesta global (`404`/`405`)";
  los mensajes de error incluyen método, ruta y status.

**T-B312 — Implementar `internal/testsupport/contract`** (firmas en plan §11.1; séptima revisión,
*Accepted*).
- Dependencias: `github.com/pb33f/libopenapi` y `github.com/pb33f/libopenapi-validator`, ya
  elegidas en ADR-012 y ADR-014; la última versión estable al implementar (la de
  `libopenapi-validator` era v0.15.0, publicada el 2026-09-29) fijada en `go.mod` y reportada en
  el PR. Solo las importa este paquete: regla `depguard` nueva en `.golangci.yml` que prohíbe
  `github.com/pb33f/libopenapi` (y sus subpaquetes) en todo el repo salvo
  `**/internal/testsupport/contract/**`.
- Construcción: `libopenapi.NewDocument` + `validator.NewValidator(doc,
  config.WithFormatAssertions())`. Sin `WithStrictServerMatching` (el `servers` relativo `/api/v1`
  se resuelve quitando el prefijo), sin `WithoutResponseStatusValidation` y sin
  `WithoutSecurityValidation`. El documento se carga una vez por proceso (`sync.OnceValues`) y las
  validaciones se serializan con un `sync.Mutex`: no se asume que el validador sea seguro para uso
  concurrente.
- `CheckResponse`: lee, cierra el body original y restituye `resp.Body` (incluso cuando falla la
  lectura); si la librería informa que la ruta o el método no
  están en el contrato y el status es `404` o `405` con `application/problem+json`, valida el
  cuerpo con `CheckSchema("Problem", …)` y, en el `405`, exige `Allow`; en cualquier otro caso
  devuelve los errores de la librería unidos.
- `Transport`: copia y cierra el cuerpo original del request antes de enviarlo; con la respuesta, `CheckResponse`
  siempre y `CheckRequest` (sobre un clon con la copia del cuerpo) solo si el status es `2xx`.
  `Wrap(t, client)` reemplaza `client.Transport` por `Transport(client.Transport, t.Errorf…)`.
- `CheckSchema`: valida contra `components/schemas/<nombre>` con el validador de esquemas de la
  misma librería (paquete `schema_validation`).
- Si una respuesta que cumple el contrato falla por una limitación de la librería (p. ej. un
  `format`), **no** se apaga la opción ni se agrega una excepción: se frena y se avisa al
  arquitecto con el caso.
- **Ajuste de T-B201 y T-B004** (hueco diferido; tercer paso de la tabla de la Fase 3): en
  `internal/platform/httpx`, cada `WriteProblem` de T-B201 (incluido el `413` de un body JSON de
  más de 65 536 bytes) se valida con `CheckSchema("Problem")`, el `422` con
  `CheckSchema("ValidationProblem")` y el `409` de registro con
  `CheckSchema("EmailAlreadyRegisteredProblem")`; en `internal/app`, los `404` y `405` de T-B004
  con `CheckResponse`. `TestProblemCodesMatchContract` (`httpx`) y el test de `Permission` de
  `authz` se mantienen: controlan los enums sin armar respuestas (`payload_too_large` sigue en el
  enum `ErrorCode` y en `httpx.CodePayloadTooLarge`; el contrato v0.4.1 no cambia el enum).

**T-B301 [T] — Catálogo de plantillas y `GET /industry-templates`** · FR-002, DD-3
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `industrytemplate.All()` | contiene al menos `aluminum_carpentry` ("Carpintería de aluminio") y `generic` ("Genérico"), cada uno con versión ≥ 1 |
  | `Lookup("inexistente")` | `false` |
  | `GET /api/v1/industry-templates` | `200`, valida contra el contrato (`contract`, T-B311), sin cookie |
- **Green**: pasa la tabla. El catálogo se lee de un archivo de datos embebido, no de constantes
  por rubro en el código (principio II).

**T-B302 — Implementar `internal/industrytemplate` (catálogo + `Seeder` sin efecto) y el handler**.
Séptima revisión: el catálogo es `internal/industrytemplate/catalog.json`, embebido con
`//go:embed` y leído con `encoding/json` (`DisallowUnknownFields`) una sola vez; no se usa YAML en
código de producción. Un catálogo inválido (código vacío o repetido, nombre vacío, versión < 1)
hace fallar un test unitario del paquete, y en el binario produce un *panic* al primer uso (es un
error de compilación del catálogo, no de runtime).

**T-B303 [T] — Servicio de registro** · US-1, FR-001, FR-002, FR-008, INV-14, INV-16, INV-26, INV-32, INV-33, DD-2, DD-4, DD-13, DD-15, DD-27, DD-33, DD-37, DD-38, H-6
- **Red** (integración, `Mailer` real no interviene: se verifica el outbox):

  | Caso | Esperado |
  |---|---|
  | Datos válidos | Una empresa con `base_currency`, `timezone` (del request o default), `industry_template_code/version`; rol `crm_t_<hex>` creado; un usuario `admin`/`active` con email normalizado, hash argon2id y `email_verified_at` nulo; un token `email_verification` (48 h); un mensaje `email_verification` pendiente; una sesión; auditoría `tenant.registered` |
  | Email con mayúsculas y espacios | se guarda en minúsculas y sin espacios |
  | Email ya existente en otra empresa, con el usuario en cada estado (`invited`, `active`, `disabled`) | `identity.ErrEmailTaken` en los tres casos; **no** queda empresa, usuario, token, mensaje, sesión ni **rol** nuevos |
  | Dos registros concurrentes con el mismo email | exactamente uno tiene éxito; el otro `ErrEmailTaken` |
  | Plantilla inexistente | error de validación `unknown_template`; nada creado |
  | `Seeder` falso que falla | error; nada creado (incluido el rol) |
  | `timezone` `America/Argentina/Cordoba` / `Asia/Kathmandu` | se guarda tal cual (la base IANA embebida las conoce) |
  | `timezone` ausente, vacía, `Marte/Olympus`, de 64 caracteres inventados o `Local` (décima revisión, DD-27 y DD-43: `time.LoadLocation` acepta `Local` pero no es un nombre IANA; hoy se guarda `Local`) | la empresa se crea con `America/Argentina/Buenos_Aires`; log `event=signup_timezone_defaulted`; **sin** error (DD-27) |
  | `base_currency` fuera de ARS/USD | validación `invalid_value` |
  | Contraseña de 9 caracteres o igual al email | validación; **no** se calcula hash ni se abre transacción |
  | (Tercera revisión, DD-33) **10 registros concurrentes** con emails distintos | los 10 tienen éxito (ninguno `ErrUnavailable`): 10 empresas y 10 roles |
  | Una transacción de prueba (superusuario del contenedor) ejecuta `GRANT crm_tenant TO <rol de prueba>` y queda abierta 3 s; mientras, un `Register` | `Register` devuelve un error con `errors.Is(err, db.ErrUnavailable)` en ~2 s (entre 2 y 3 s; **nunca** los 5 s de `statement_timeout` ni un `ErrPrivilege`); no queda empresa, usuario, token, mensaje, sesión ni **rol** nuevos; después del `ROLLBACK` de la transacción de prueba, el mismo `Register` tiene éxito |
  | Dentro de la transacción de registro (observado con el `Seeder` falso como *hook*) | `current_setting('lock_timeout')` = `2s` |
  | Durante todo `Register` | los fakes de `Mailer` y `ObjectStorage` no registran **ninguna** llamada (el email sale por el outbox; R-b de DD-33) |
  | (Sexta revisión, DD-38; precisado en la séptima) `Register` con `RequestMeta.UserAgent` de 600 caracteres que incluye un byte `\xff` y un `\x00` | éxito; `sessions.user_agent` y el `audit_log.user_agent` de `tenant.registered` son **iguales** a `httpx.NormalizeUserAgent(entrada)`: 512 runas, UTF-8 válido, sin `NUL` |
  | (Séptima revisión, DD-38) `RequestMeta.UserAgent = ""` | `sessions.user_agent IS NULL` y `audit_log.user_agent IS NULL` |
  | (Séptima revisión, INV-32, catálogo de `data-model.md` §2.6) Datos válidos; se leen las filas de `audit_log` de la empresa nueva en `InTenantTx` | exactamente **una** fila: `action = tenant.registered`, `actor_user_id` = el admin creado, `target_type = tenant`, `target_id` = la empresa, `ip` = `RequestMeta.IP`, `request_id` = el del contexto (el test lo obtiene pasando por `httpx.RequestID`, como T-B209); `data` decodificado como `map[string]any` es **igual** a `{"industry_template_code": <código del request>}`: mismas claves y ninguna de más (se compara el mapa, no el texto JSON). `CreateSession` no audita (`auth.login_succeeded` es de `Login`, Fase 4) |
  | (Séptima revisión, INV-32) La misma fila | ni `data::text` ni `user_agent` contienen el `RawToken` de la sesión, el token de verificación en claro (leído del `payload` del mensaje pendiente), la contraseña ni el email |
  | (Séptima revisión, DD-37) `Register` con cada plantilla de `industrytemplate.All()` | éxito en todas; `data.industry_template_code` = su código (ningún código del catálogo choca con la política de DD-37) |
- **Green**: pasa la tabla.
- **Refactor**: el servicio de `tenant` no conoce SQL de `identity`; solo usa la interfaz
  `AdminOnboarding` (plan §11.1). Séptima revisión: la lectura de las filas de `audit_log` de una
  empresa queda como función del test; cuando la Fase 4 también la necesite, se mueve a
  `internal/testsupport/audittest` (no antes).

**T-B304 — Implementar `tenant.Service.Register` y en `identity`: `CreateFirstAdmin`,
`CreateSession`, `IssueEmailVerification`**. Sexta revisión (DD-38, INV-33): `CreateSession` guarda `httpx.NormalizeUserAgent(meta.UserAgent)` en `sessions.user_agent`. Tercera revisión (DD-33, INV-26): validación y hash
argon2 **antes** de abrir la transacción; al abrirla, `lock_timeout` con `tenant.SignupLockTimeout`
mediante `SELECT set_config('lock_timeout', @timeout, true)` (equivale a `SET LOCAL`), antes de
`provision_tenant_role`; ambas queries en `internal/tenant/store/provisioning.sql` (plan §4.4);
desde el aprovisionamiento hasta el `COMMIT`, solo SQL (nada de SMTP, S3 ni otra E/S de red).
Séptima revisión (INV-32, DD-37 (5)): `Register` audita `tenant.registered` con actor = el admin
creado, target `tenant` = la empresa, `Data` = un mapa con la única clave `industry_template_code`
(el código de la plantilla aplicada), e `IP` y `UserAgent` tomados de `meta` sin modificar (la
normalización es de `Record`). Un error de `Record` se propaga y revierte el registro (es un bug:
`500`). `CreateSession` no escribe auditoría.

**T-B305 [T] — `POST /auth/signup`** · US-1, SC-001, P-4, P-5, DD-9, DD-19, DD-21, DD-24, DD-27, DD-28, DD-33, DD-38, INV-20, INV-23, INV-26, ADR-014
- **Red** (integración HTTP con `apitest` (HTTPS + `cookiejar`), contrato **v0.4.1** validado en
  cada respuesta: séptima revisión, con `contract.Default(t).Wrap(t, srv.Client)` (T-B311), que
  valida cada respuesta contra su operación y, si es `2xx`, también el request; los casos de la
  tabla no repiten la aserción):

  | Caso | Esperado |
  |---|---|
  | Payload válido | `201` `SessionInfo`; `Set-Cookie: __Host-crm_session=…; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=604800` con la configuración por defecto, **sin** `Domain` (aserción explícita de cada atributo, INV-23); `Cache-Control: no-store` |
  | `SESSION_ABSOLUTE` menor o mayor que 7 días | La cookie usa el vencimiento real de `SessionResult.ExpiresAt`, sin fijar siete días |
  | `name` o `company_name` con `\u0000` | `422 invalid_value` para ese campo; no se calcula el hash ni se abre la transacción |
  | Registro válido y luego `GET /me` con el mismo cliente | `200`: la cookie viajó sola por HTTPS (el `cookiejar` la reenvió) |
  | Email existente | `409`, `code: email_already_registered`, `suggested_action: password_reset`, `title` "Ya existe un usuario con ese email", `detail` "Ya existe un usuario con ese email. ¿Querés recuperar la contraseña?"; valida contra `EmailAlreadyRegisteredProblem` |
  | Email existente de un usuario `invited`, `active` y `disabled` (tres cuentas distintas) | los tres cuerpos son **idénticos byte a byte** salvo `instance` (INV-20) |
  | Cuerpo del `409` | no contiene el nombre ni el id de la otra empresa, ni el nombre, id, rol o estado del usuario existente (búsqueda de esos valores en el cuerpo crudo) |
  | `409` | log con `security_event=signup_email_exists` e `ip`, sin el email en claro; `signup_email_exists_total` +1 |
  | `timezone: "Marte/Olympus"` | `201` (no `422`); `GET /tenant` muestra `America/Argentina/Buenos_Aires` |
  | Campo faltante / campo extra | `422` con `errors[].field` / `400 malformed_request` |
  | Sin `Content-Type` JSON | `415` |
  | (Séptima revisión, contrato v0.4.1) Body de **65 537 bytes**: un `SignupRequest` válido con espacios agregados al final | `413 payload_too_large` con `Cache-Control: no-store`; valida contra la operación (el `413` está declarado desde v0.4.1); no queda empresa, usuario ni rol nuevos. El mismo cuerpo con un espacio menos (**65 536 bytes**) → `201` (el límite es inclusivo) |
  | 6.º registro en una hora desde la misma IP | `429 rate_limited` con `Retry-After` |
  | 5 registros rechazados con `409` desde la misma IP y un 6.º con email nuevo | el 6.º recibe `429` (los rechazos consumen cupo, DD-9) |
  | (Tercera revisión) Con el lock de `crm_tenant` retenido como en T-B303 | `503` `code: service_unavailable` con `Retry-After: 2` y `Cache-Control: no-store`; valida contra `ServerError` del contrato v0.4.0; sin cookie; log `event=signup_lock_timeout` (sin email); `signup_lock_timeout_total` +1 |
  | (Séptima revisión, DD-38) `User-Agent` de 600 caracteres con un byte `\xff` | `201`; el handler pasa `r.UserAgent()` sin tocarlo (normalizan los escritores). Si el cliente o el servidor de Go rechazan esa cabecera, el caso se arma con `httptest.NewRequest` sobre el handler raíz, sin `apitest` |
- **Green**: pasa la tabla.

**T-B306 — Implementar el handler de signup** (mapeo `identity.ErrEmailTaken` →
`409 email_already_registered` + `SuggestedPasswordReset`, DD-21; `db.ErrUnavailable` que viene
de un `55P03` → `503` con `RetryAfter(tenant.SignupLockTimeout)`, DD-33).

**T-B307 [T] — Resolución de sesión (`identity.Authenticate`)** · ADR-006, INV-09, INV-11, DD-10, P-5
- **Red** (integración, `Clock` falso):

  | Caso | Esperado |
  |---|---|
  | Cookie válida | `Principal{TenantID, UserID, SessionID, Role}` en el contexto |
  | Sin cookie en ruta protegida | `401 unauthenticated` |
  | Token desconocido | `401` + cookie borrada |
  | Sesión revocada | `401` |
  | Uso cada 12 h durante 7 días (nunca 24 h sin uso) | sigue válida hasta los 7 días; a los **7 días + 1 s** desde el login → `401` |
  | **24 h + 1 s** sin uso | `401` |
  | 23 h 59 min sin uso y luego un request | válida; `last_seen_at` actualizado |
  | Uso dentro de los 5 min de `last_seen_at` | no escribe en la base |
  | Uso pasados 5 min | actualiza `last_seen_at` |
  | `expires_at` de una sesión nueva | `created_at + 7 días` |
  | Usuario `disabled` con sesión no revocada (fixture) | `401` (doble verificación) |
  | Rol cambiado en la base | el siguiente request trae el rol nuevo |
  | La base guarda solo el hash del token | `SELECT` como dueño: ningún valor de `token_hash` coincide con el raw |
- **Green**: pasa la tabla.

**T-B308 — Implementar `Authenticate` y `ResolveSession`**.

**T-B309 [T] — `GET /me`** · US-1, FR-007, P-2
- **Red**: admin → `200` con 15 permisos; operador → 6 permisos; `user.email_verified` refleja
  `email_verified_at`; sin cookie → `401`. Validado contra el contrato (`contract`, T-B311).

**T-B310 — Implementar `/me` y el cableado en `internal/app`** (grupos de rutas públicas y
autenticadas dentro de chi, worker arrancado por `serve`).

**Checkpoint Fase 3**: `make check` en verde + la prueba independiente ejecutada contra
`docker compose up -d` **completo** (todos los servicios, MinIO incluido con la imagen de DD-36
aplicada en el paso 4 de la séptima revisión, sin login a ningún registro): registro por `curl`,
email visible en Mailpit.

---

### Fase 4 — Historia 2: Iniciar y cerrar sesión, bloqueo (P1)

**Objetivo**: login con bloqueo 5/15 sin enumeración de cuentas; logout.

**Prueba independiente**: 5 contraseñas incorrectas → el 6.º intento (aun correcto) recibe
`429`; pasados 15 minutos, la contraseña correcta entra.

**T-B401 [T] — Política de bloqueo (función pura)** · US-2.2, DD-7
- **Red** (unitario): `nextThrottle(state, outcome, now) (state, locked bool, retryAfter)`

  | Estado previo | Resultado | Esperado |
  |---|---|---|
  | sin estado | fallo | `failed_count=1`, sin bloqueo |
  | 4 fallos | fallo | `failed_count=5`, `locked_until = now + 15 min` |
  | bloqueado hasta `t` | cualquier intento antes de `t` | rechazado, `retryAfter = t - now`, **no** extiende |
  | bloqueado hasta `t` | fallo en `t + 1 s` | contador reiniciado: `failed_count=1` |
  | 3 fallos | éxito | estado borrado |
- **Green**: pasa la tabla.

**T-B402 [T] — Servicio de login** · US-2.1, US-2.2, FR-003, FR-008, INV-09, INV-13, DD-8, DD-19
- **Red** (integración). El login **sigue siendo no enumerable** aunque el registro confirme la
  existencia de un email (DD-19):

  | Caso | Esperado |
  |---|---|
  | Email y contraseña correctos, usuario activo | sesión creada (`expires_at = now + 7 días`); auditoría `auth.login_succeeded`; `login_throttles` sin fila para ese email |
  | Contraseña incorrecta | `ErrInvalidCredentials`; auditoría `auth.login_failed`; contador +1 |
  | Email inexistente | `ErrInvalidCredentials` (mismo error); contador +1 para ese HMAC; se llamó a `VerifyDummy` |
  | 5 fallos seguidos con email **existente** y luego contraseña correcta | el 6.º devuelve `*LockedError` con `RetryAfter ≈ 15 min`; auditoría `auth.login_locked` al quinto |
  | 5 fallos seguidos con email **inexistente** y 6.º intento | mismo `*LockedError` (INV-13) |
  | Usuario `invited` (sin contraseña) | `ErrInvalidCredentials` |
  | Usuario `disabled`, contraseña correcta | `ErrAccountDisabled`; sin sesión |
  | Usuario `disabled`, contraseña incorrecta | `ErrInvalidCredentials` |
  | Hash con parámetros viejos y login correcto | `password_hash` reescrito con los parámetros actuales |
  | 10 intentos incorrectos **concurrentes** para el mismo email | exactamente 5 verifican contraseña; el resto recibe bloqueo (lock `FOR UPDATE`) |
  | Email con mayúsculas | normalizado antes del HMAC y la búsqueda |
- **Green**: pasa la tabla.

**T-B403 — Implementar `Login` y `Logout`**.

**T-B404 [T] — `POST /auth/login` y `POST /auth/logout`** · US-2, INV-13, INV-23
- **Red** (HTTP + contrato; los casos con cookie usan `apitest`):

  | Caso | Esperado |
  |---|---|
  | Login correcto | `200` `SessionInfo` + cookie con `Max-Age` calculado desde `SessionResult.ExpiresAt` (`604800` por defecto), `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, sin `Domain` (INV-23) |
  | Incorrecto / inexistente | `401 invalid_credentials`, **cuerpos idénticos byte a byte** salvo `instance` |
  | Bloqueado | `429 login_locked` + `Retry-After` en segundos |
  | Desactivado con contraseña correcta | `403 account_disabled` |
  | Logout con sesión | `204`, `Set-Cookie` que borra la cookie (`Max-Age=0`, mismos atributos, `Secure`); la cookie anterior da `401` en `/me`; auditoría `auth.logout` |
  | Logout sin cookie o con cookie inválida | `204` |
  | 21.º login en un minuto desde la misma IP | `429 rate_limited` |
- **Green**: pasa la tabla.

**T-B405 — Implementar handlers de login y logout**.

**Checkpoint Fase 4**: `make check` en verde.

---

### Fase 5 — Historia 2: Recuperar contraseña y verificar email (P1)

**Objetivo**: reset por email con enlace de un solo uso de 1 h (o reemisión de invitación para
invitados); verificación de email que no bloquea nada (P-2).

**Prueba independiente**: pedir reset → enlace en Mailpit → nueva contraseña → las sesiones
anteriores dan `401` y la nueva contraseña entra. Para un invitado, pedir reset → llega un email
de invitación nuevo.

**T-B501 [T] — Pedido de reset** · US-2.3, FR-004, INV-13, DD-19, DD-20, S-9
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | Usuario activo | token `password_reset` (vence en 1 h) + mensaje `password_reset` pendiente con enlace; auditoría `auth.password_reset_requested` |
  | Segundo pedido de un activo | el token anterior queda revocado; hay uno solo vigente |
  | Usuario `invited` | invitación reemitida: token `invitation` anterior revocado, uno nuevo de 7 días con `created_by_user_id` nulo, mensaje `invitation` pendiente; auditoría `user.invitation_reissued` con actor `NULL` y `trigger: password_reset_request`; **no** se crea token de reset (DD-20) |
  | Usuario `disabled` o email inexistente | no se crea nada |
  | En todos los casos anteriores | el servicio devuelve `nil` (mismo resultado, INV-13) |
  | 4.º pedido seguido para el mismo email (sin esperar la reposición: 3 de ráfaga y 1 cada 20 min, DD-9) | se ignora (rate limit por email) sin cambiar la respuesta |

  Fuera del alcance (octava revisión, DD-39): el tiempo de respuesta. No se escribe un test de
  tiempos: la decisión no promete igualarlo.
- **Green**: pasa la tabla.

**T-B502 [T] — Confirmación de reset** · US-2.3, INV-09, INV-11
- **Red** (integración, `Clock` falso):

  | Caso | Esperado |
  |---|---|
  | Token válido + contraseña válida | hash cambiado; token `used_at`; **todas** las sesiones revocadas (`password_reset`); `login_throttles` del email borrado; auditoría |
  | Token vencido (1 h + 1 s) | `ErrTokenInvalid` |
  | Token usado o revocado | `ErrTokenInvalid` |
  | Token de otro propósito (invitación, verificación) | `ErrTokenInvalid` |
  | Token inexistente | `ErrTokenInvalid` |
  | Usuario desactivado después de pedir el reset | `ErrTokenInvalid` (el token fue revocado al desactivar) |
  | Contraseña inválida | validación; el token **no** se consume |
  | Dos confirmaciones concurrentes del mismo token | exactamente una tiene éxito |
- **Green**: pasa la tabla.

**T-B503 — Implementar `RequestPasswordReset` (con DD-20) y `ConfirmPasswordReset`**. La
reemisión reutiliza la misma función interna que la reinvitación del Administrador (DD-5). Novena revisión (DD-40): `GetTokenFlowUser` (que también usan la verificación y su reenvío, T-B505) bloquea al usuario con `FOR NO KEY UPDATE`, nunca `FOR UPDATE`; el ajuste se aplica en el PR de la Fase 6 (Estado de la implementación) con la regresión L2 de T-B604.

**T-B504 [T] — Verificación de email** · US-1.3, DD-13, P-2
- **Red**: confirmar con token válido → `email_verified_at` puesto y auditoría; repetir con el
  mismo token → `ErrTokenInvalid`; token vencido (48 h) → `ErrTokenInvalid`; `resend` con email
  ya verificado → no crea nada; `resend` sin verificar → revoca el anterior y crea uno nuevo. Un
  usuario sin verificar puede usar todos los endpoints de 001 que su rol permite (P-2: no bloquea
  nada).

**T-B505 — Implementar verificación y reenvío**.

**T-B506 [T] — Endpoints de reset y verificación** · contrato, INV-13
- **Red**: `POST /auth/password-reset` → `202` sin cuerpo, con respuestas **idénticas** (status,
  headers relevantes y cuerpo vacío) para email de un usuario activo, invitado, desactivado e
  inexistente; `confirm` → `204` / `400 token_invalid` / `422`; `email-verification/confirm` →
  `204` / `400`; `resend` → `202` / `401` sin cookie. Todos validados contra el contrato. "Idénticas" no incluye el tiempo de respuesta (DD-39, octava revisión).

**T-B507 — Implementar los handlers**.

**Checkpoint Fase 5**: `make check` en verde + prueba independiente contra `docker compose`: **verificado el 2026-10-04** (pasos (a) a (h) en verde con el binario real; detalle y desvíos locales en "Estado de la implementación", "Ajustes posteriores a la Fase 5").

---

### Fase 6 — Historia 3: Invitar operadores y administrar usuarios (P2)

**Objetivo**: invitar, reinvitar (con cambio de rol si corresponde), aceptar, cambiar rol de
invitados y activos, desactivar (cerrando sesiones) y reactivar (P-3, confirmado), sin dejar
nunca la empresa sin Administrador y con todo auditado.

**Prueba independiente**: el admin invita a un operador; lo reinvita como administrador; el
invitado acepta y entra como Administrador; como otro operador, `/users` da `403`; el admin
desactiva a un usuario y el siguiente request de ese usuario da `401`; el admin lo reactiva y
vuelve a entrar con su contraseña.

**T-B601 [T] — Invitar y reinvitar** · US-3.1, FR-005, FR-008, INV-10, INV-16, DD-1, DD-5, DD-26, DD-40, H-5
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | Email nuevo, rol `operator` | usuario `invited`, `name` y `password_hash` nulos; token `invitation` de 7 días con `created_by_user_id`; mensaje `invitation` pendiente; auditoría `user.invited` |
  | Mismo email ya `invited` en la misma empresa, **mismo** rol | token anterior revocado, token nuevo; `reissued = true`; auditoría `user.invitation_reissued {role, trigger: admin}`; **sin** `user.role_changed`; sigue habiendo **un** usuario |
  | Mismo email ya `invited`, rol **distinto** (`operator` → `admin`) | además del caso anterior, `role = admin`; auditoría `user.role_changed {from: operator, to: admin, status: invited}` en la misma transacción (dos filas en total) |
  | Reinvitar como `operator` a un invitado `admin` siendo el creador el único admin activo | permitido (los invitados no cuentan para INV-10) |
  | Reinvitaciones concurrentes del mismo invitado con roles distintos (DD-26). Las serializa el lock del usuario (`LockManagedUser`): esta fila **no** detecta la falta del lock de la empresa en `Invite`; eso lo hace la siguiente | un invitado `operator` recibe dos reinvitaciones concurrentes, una como `operator` y otra como `admin` (20 repeticiones). En cada repetición: las dos tienen éxito; hay exactamente dos `user.invitation_reissued` (uno con `data.role = operator`, otro con `admin`) y un `user.role_changed` por cada cambio **real** de rol, con `from`/`to` encadenados según el orden en que se aplicaron. Si primero se aplicó la de `operator`: ningún `role_changed` por ella (mismo rol) y `operator → admin` por la segunda (3 filas en total). Si primero la de `admin`: `operator → admin` y después `admin → operator` (4 filas). El rol final es el de la última reinvitación aplicada; cada `user.role_changed` está en la misma transacción que el `user.invitation_reissued` de su reinvitación (p. ej., mismo `xmin`); queda **una** invitación abierta (la de la última) y la otra revocada. El orden se deduce de la cadena de auditoría y del rol final, no de `occurred_at` (con reloj falso puede coincidir, y con el default `now()` es el inicio de la transacción: la que esperó el lock pudo empezar antes) |
  | **Concurrencia, lock de la empresa en `Invite`** (INV-10, DD-40): dos `Invite` del mismo email **nuevo**, con el mismo rol, en la misma empresa. Mecanismo E de T-B604: `T_admin` toma la empresa con la query de INV-10 y la retiene; se lanzan las dos `Invite`; el test espera (sondeo de `pg_blocking_pids` cada 10 ms, contexto de 20 s) a que haya **dos** backends bloqueados por `T_admin`, y después `T_admin` hace `ROLLBACK`. Corre una vez: el mecanismo es determinista | Las dos quedan bloqueadas por `T_admin` antes de devolver (si alguna devuelve antes, el test falla con un mensaje que nombra INV-10 y DD-40: `Invite` no tomó el lock). Después, las dos tienen éxito y ninguna devuelve `ErrEmailTaken`: exactamente una con `reissued = false` y otra con `reissued = true` (`201` y `200` en HTTP, T-B606); **un** usuario `invited` con ese email y ese rol; auditoría: un `user.invited` y un `user.invitation_reissued {role, trigger: admin}`, sin `user.role_changed`; dos mensajes `invitation` pendientes (INV-16); **una** invitación abierta (la de la reemisión) y la de la creación, revocada. No se asume cuál de las dos crea: se identifica por el `reissued` que devolvió cada una. Sin el lock, las dos ven el email libre, las dos insertan y la segunda choca con `users_email_key` (`ErrEmailTaken`, un `409 email_taken` falso); con el lock tomado **después** de buscar el email, las dos quedan bloqueadas pero ya lo vieron libre y una termina en `ErrEmailTaken`: la fila falla en los dos casos |
  | Email de un usuario activo o desactivado de esta empresa | `ErrEmailTaken` |
  | Email de un usuario (cualquier estado) de **otra** empresa | `ErrEmailTaken` (sin datos de la otra empresa en el error) |
  | Rol `admin` en una invitación nueva | permitido |
  | Email inválido | validación |
- **Green**: pasa la tabla.

**T-B602 [T] — Ver y aceptar invitación** · US-3.2, DD-1, DD-4
- **Red** (integración, `Clock` falso):

  | Caso | Esperado |
  |---|---|
  | `Preview` con token vigente | nombre de la empresa, email, rol **actual** del usuario (el de la última reinvitación o cambio de rol), vencimiento |
  | `Accept` válido | usuario `active` con nombre y hash; `email_verified_at` puesto; token usado; sesión creada con el rol actual; auditoría `user.invitation_accepted` |
  | Token vencido (7 días + 1 s), reemplazado por reinvitación, o ya usado | `ErrTokenInvalid` (en `Preview` y en `Accept`) |
  | Token reemplazado por una reemisión disparada por pedido de reset (DD-20) | `ErrTokenInvalid`; el token nuevo sí funciona |
  | Usuario desactivado antes de aceptar | `ErrTokenInvalid` |
  | Contraseña inválida | validación; token no consumido |
  | Dos `Accept` concurrentes | uno solo tiene éxito |
- **Green**: pasa la tabla.

**T-B603 [T] — Cambio de rol y último Administrador** · US-3.4, FR-005, FR-008, INV-10, DD-26, H-5
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | Operador activo → admin | rol cambiado; auditoría `user.role_changed {from: operator, to: admin, status: active}` |
  | Invitado `operator` → `admin` y viceversa | permitido; auditoría con `status: invited`; la invitación vigente no cambia (mismo token y vencimiento) |
  | Usuario `disabled` → cualquier rol | `ErrInvalidTransition`; sin cambios ni auditoría |
  | Admin → operador habiendo otro admin activo | permitido |
  | Único admin activo → operador (incluido sobre sí mismo) | `ErrLastAdmin`; sin cambios |
  | Único admin activo + un invitado `admin`; bajar al activo | `ErrLastAdmin` (el invitado no cuenta) |
  | Dos admins activos + uno desactivado; bajar a uno de los activos | permitido; bajar al otro después → `ErrLastAdmin` (el desactivado no cuenta) |
  | Mismo rol que ya tiene | sin cambios, sin auditoría, sin error |
  | Id de otra empresa o inexistente | `ErrUserNotFound` |
  | **Concurrencia**: empresa con 2 admins; cada uno baja al otro a la vez (20 repeticiones) | en todas, exactamente una operación tiene éxito y la otra `authz.ErrForbidden` (*desde la Fase 10, DD-44*: quien pierde ya fue bajado y la revalidación lo rechaza antes de la regla del último admin; antes era `ErrLastAdmin`); siempre queda ≥ 1 admin activo. La regla del último admin bajo concurrencia la prueba S9 de T-B1001 |
- **Green**: pasa la tabla.

**T-B604 [T] — Desactivar y reactivar** · US-3.3, US-3.4, FR-005, FR-008, INV-10, INV-11, P-3, DD-40, DD-41
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | Desactivar un operador con 2 sesiones abiertas y, en `user_tokens` (los arma el fixture), un `password_reset` y un `email_verification` pendientes, un `password_reset` ya usado y uno ya revocado; además, un `password_reset` pendiente de **otro** usuario de la empresa | `disabled`; ambas sesiones con `revoked_reason = user_disabled`; los dos tokens pendientes con `revoked_at` puesto, afirmado sobre la fila (INV-11: que el token deje de funcionar no alcanza, porque el estado `disabled` ya lo rechaza); el usado, intacto (`used_at` igual y `revoked_at` nulo: tocarlo violaría `NOT (used_at IS NOT NULL AND revoked_at IS NOT NULL)` y la desactivación fallaría); el ya revocado conserva su `revoked_at`; el del otro usuario, intacto; auditoría `user.deactivated {sessions_revoked: 2}` |
  | El siguiente request con cualquiera de sus cookies | `401` |
  | Desactivar al único admin activo | `ErrLastAdmin` |
  | Un admin se desactiva a sí mismo habiendo otro admin | permitido; su sesión actual queda revocada |
  | Desactivar un usuario ya `disabled` | `ErrInvalidTransition` |
  | Desactivar un `invited` | `disabled`; su invitación abierta con `revoked_at` puesto, afirmado sobre la fila de `user_tokens` (INV-11; `PreviewInvitation` ya la rechaza por el estado, así que no prueba la revocación); auditoría `user.deactivated {sessions_revoked: 0}` |
  | **Concurrencia**: 2 admins se desactivan mutuamente a la vez | uno solo tiene éxito; el otro, `ErrUnauthenticated` (*desde la Fase 10, DD-44*: su sesión ya fue revocada; antes era `ErrLastAdmin`). La regla del último admin bajo concurrencia la prueba S10 de T-B1001 |
  | Reactivar un `disabled` con contraseña | `active`; auditoría `user.reactivated {to_status: active}` con actor = admin, en la **misma** transacción; sus sesiones viejas **siguen** revocadas; puede iniciar sesión con su contraseña |
  | Reactivar un `disabled` que nunca tuvo contraseña | `invited` con invitación nueva de 7 días (`created_by_user_id` = admin) y mensaje `invitation` encolado; auditoría `user.reactivated {to_status: invited}` **y** `user.invitation_reissued {trigger: reactivation}` (FR-008: toda invitación se audita) |
  | Reactivar un `disabled` sin contraseña **no** puede dejarlo `active` | la base lo impide (`users_active_complete_chk`) aun si el código lo intentara (test directo contra la constraint) |
  | Reactivar un `active` o `invited` | `ErrInvalidTransition`; sin auditoría |
  | Reactivar un id de otra empresa o inexistente | `ErrUserNotFound` |
  | Reactivar un admin desactivado | vuelve a contar como admin activo para INV-10 |
  | **Concurrencia**: un admin reactiva a X mientras otro desactiva a X (20 repeticiones) | las operaciones se serializan por el lock de `tenants`; el estado final es consistente con una de las dos órdenes y hay exactamente una fila de auditoría por operación exitosa |
  | Cualquier operación fallida | ninguna fila de auditoría |

- **Red, regresión de los locks de empresa y usuario** (novena revisión, DD-40, DD-41, INV-10, INV-11; integración contra PostgreSQL real). Reemplaza al test diagnóstico `TestProposedTenantLockConflictsWithPasswordReset` de la rama de la Fase 6, que exigía un `40P01` y se borra. Los flujos de las Fases 4 y 5 corren **reales** (`identity.Service`); el único cambio en ellos es el modo de `GetTokenFlowUser`. La operación de administración es una transacción del test, `T_admin` (`InTenantTx`), armada con las mismas queries de `store` que usa el servicio y en el mismo orden: la query de INV-10 (`LockUsersTenant`), `LockManagedUser` (antes `GetManagedUserForUpdate`) y las escrituras de la operación (desactivar: `SetManagedUserStatus` a `disabled`, `RevokeDisabledUserSessions`, `RevokeDisabledUserTokens`; cambiar rol: `SetManagedUserRole`). Así el test controla cuándo toma cada lock y conoce su `pg_backend_pid()`. Los mecanismos son deterministas y el camino que pasa no tiene `sleep`; "bloqueado por P" se detecta sondeando cada 10 ms, con un contexto de 20 s, `SELECT pid FROM pg_stat_activity WHERE P = ANY(pg_blocking_pids(pid))`:
  - **E (la empresa primero)**: `T_admin` toma la empresa con la query de INV-10 y la retiene; el flujo corre en otra goroutine. El test espera a que el flujo devuelva o a que aparezca un backend bloqueado por `T_admin`; lo segundo es un fallo inmediato. Con el flujo terminado, `T_admin` bloquea al usuario (no debe esperar), aplica la operación y hace `COMMIT`.
  - **U (el usuario primero)**: la intercalación del diagnóstico. El flujo se detiene con el hasher instrumentado (`Hash` bloquea hasta que el test lo libera) **después** de bloquear al usuario y antes de su primera inserción con FK. `T_admin` toma la empresa (no debe esperar), pide al usuario y el test confirma que espera (`wait_event_type = 'Lock'` de su pid). Después libera el hasher.
  - **S (la sesión primero)**: el cierre de sesión corre real con un `audit.Recorder` instrumentado que, en el `Record` de `auth.logout`, guarda `pg_backend_pid()` con la `tx` que recibe y bloquea hasta que el test lo libera; los demás `Record` pasan directo. El cierre queda detenido con la fila de su sesión actualizada (`RevokeSession`) y antes de la inserción de la auditoría (`KEY SHARE` sobre el usuario).
  - **V (el login detenido)**: el login se detiene en `Verify` del hasher instrumentado: ya leyó al usuario sin lock y todavía no insertó la sesión.

  Solo la confirmación de reset llama al hasher entre el lock del usuario y sus inserciones. El pedido de reset no hashea, y el login hashea **antes** de tocar al usuario. Por eso esos flujos usan E, que no necesita *hooks* y prueba algo más fuerte: el flujo termina sin esperar mientras la empresa está tomada.

  | Caso | Flujo real | Mecanismo y `T_admin` | Esperado |
  |---|---|---|---|
  | R0 | — (regla estática, unitario: junto a la regla de T-B112 o en `internal/identity/store`) | — | En las queries de `internal/*/store/*.sql`, una cláusula de lock sin `OF` en un `JOIN` cuenta para todas sus tablas. **(a)** Las únicas queries que bloquean filas de `app.tenants` son la de INV-10 (`LockUsersTenant`) y, desde la Fase 7, `LockTenant` (`internal/tenant/store`; INV-34, décima revisión), y las dos usan exactamente `FOR NO KEY UPDATE`: cualquier otra, o una de esas con otro modo, hace fallar la regla. **(b)** Toda query que bloquea filas de `app.users` usa exactamente `FOR NO KEY UPDATE` (ni `FOR UPDATE`, ni `FOR SHARE`, ni `FOR KEY SHARE`) |
  | R1 | `RequestPasswordReset` de un operador `active` | E; desactivar a ese usuario | el pedido devuelve `nil` sin que ningún backend quede bloqueado por `T_admin`; después `T_admin` termina con `nil`. Estado final: usuario `disabled`; el token `password_reset` que creó el pedido, revocado; un mensaje `password_reset` encolado; una auditoría `auth.password_reset_requested` |
  | R2 | `RequestPasswordReset` de un invitado `operator` (reemite la invitación, DD-20) | E; cambiar su rol a `admin` | el pedido devuelve `nil` sin bloqueo; `T_admin` termina con `nil`. Estado final: `invited` con `role = admin`; **una** invitación abierta (la reemitida; la anterior, revocada), que el cambio de rol no toca (T-B603); un mensaje `invitation` encolado con el rol que leyó el pedido (`operator`; `Preview` muestra el actual, T-B602); una auditoría `user.invitation_reissued {role: operator, trigger: password_reset_request}` |
  | R3 | `ConfirmPasswordReset` de un usuario `active` con una sesión abierta | U; desactivar a ese usuario | las dos terminan con `nil`, ninguna con `40P01`. Estado final: contraseña nueva (`Verify` la acepta); token usado; la sesión previa revocada con `revoked_reason = password_reset` (el reset terminó primero; `RevokeDisabledUserSessions` de `T_admin` afecta 0 filas); usuario `disabled`; sin fila de `login_throttles` para ese email; una auditoría `auth.password_reset_completed` |
  | R4 | `Login` exitoso de un operador `active` (sin rehash) | E; desactivar a ese usuario | el login devuelve la sesión sin bloqueo; `T_admin` termina con `nil`. Estado final: usuario `disabled`; la sesión creada por el login, revocada con `revoked_reason = user_disabled`; `ResolveSession` con ese token → no autenticado; una auditoría `auth.login_succeeded` |
  | R5 | (caracteriza DD-41; pasa desde el principio, no es Red) `Login` exitoso de un operador `active` (sin rehash) | V; `T_admin` desactiva y hace `COMMIT` sin esperar (el login solo tiene el throttle); el test libera `Verify` | las dos terminan con `nil`. Estado final: usuario `disabled`; la sesión del login **sin revocar**; `ResolveSession` con ese token → no autenticado; una auditoría `auth.login_succeeded`. Si después otra transacción del test lo reactiva (`SetManagedUserStatus` a `active`) dentro de las 24 h, `ResolveSession` lo autentica (consecuencia aceptada en DD-41) |
  | L1 | `Logout` de un operador `active` con una sesión | S; desactivar a ese usuario | `T_admin` toma la empresa y al usuario sin esperar, cambia el estado y su `RevokeDisabledUserSessions` queda bloqueado por el cierre (el test lo confirma con el pid del cierre); el test libera el *recorder*. Las dos terminan con `nil`, ninguna con `40P01`. Estado final: usuario `disabled`; la sesión revocada con `revoked_reason = logout` (la revocó el cierre; `RevokeDisabledUserSessions` no la vuelve a tocar); una auditoría `auth.logout` |
  | L2 | `Logout` de un usuario `active` con una sola sesión, y `ConfirmPasswordReset` real del mismo usuario | S; sin `T_admin` | con el cierre detenido, la confirmación bloquea throttle, usuario y token, hashea y su `RevokeUserSessions` queda bloqueado por el cierre (el test lo confirma con el pid del cierre); el test libera el *recorder*. Las dos terminan con `nil`, ninguna con `40P01`. Estado final: contraseña nueva; token usado; la sesión revocada con `revoked_reason = logout`; auditorías `auth.logout` y `auth.password_reset_completed {sessions_revoked: 0}` |

  **Si alguna de esas queries vuelve a `FOR UPDATE`, el test falla** (ese es su valor de regresión):
  - **Query de INV-10:** falla R0 (a). R1, R2 y R4 fallan porque la primera inserción del flujo con FK a `tenants` (`InsertUserToken`, `InsertSession`) espera `FOR KEY SHARE` detrás de `T_admin`: el test lo detecta, falla con un mensaje que nombra DD-40 y hace `ROLLBACK` de `T_admin` para no dejar goroutines colgadas (sin esa detección, R1 y R2 terminarían en `40P01` al pedir `T_admin` al usuario). R3 falla porque una de las dos recibe `40P01`.
  - **`LockManagedUser` o `GetTokenFlowUser`:** falla R0 (b), y L1 o L2 respectivamente terminan en `40P01`. El cierre pide `KEY SHARE` sobre un usuario bloqueado con `FOR UPDATE`, cuyo dueño espera la sesión del cierre.

  Cada caso corre una vez: el mecanismo es determinista. Al escribirlos, con las queries todavía en `FOR UPDATE`, R0 a R4, L1 y L2 tienen que fallar así (Red).
- **Green** (regresión): pasan R0 a R5, L1 y L2 con la query de INV-10, `LockManagedUser` y `GetTokenFlowUser` en `FOR NO KEY UPDATE`, sin otros cambios en los flujos de las Fases 4 y 5.
- **Green**: pasa la tabla.

**T-B605 — Implementar `Invite`, `PreviewInvitation`, `AcceptInvitation`, `ListUsers`,
`ChangeRole`, `Deactivate`, `Reactivate`**. Las transiciones de estado se expresan como una
tabla (`estado actual × acción → estado nuevo | error`) con su test unitario (incluye las dos
salidas de `reactivate` según tenga o no contraseña y el rechazo de `changeRole` en `disabled`),
y cada operación de cambio de rol o estado (incluida `Invite`, que toma el lock **antes** de buscar el email porque todavía no sabe si va a crear o a reemitir; lo verifica la fila de concurrencia del email nuevo de T-B601) empieza con el lock de la
fila `tenants` con la query de INV-10, `FOR NO KEY UPDATE` y nunca `FOR UPDATE` (DD-40, novena
revisión), y recién después bloquea al usuario, también con `FOR NO KEY UPDATE` (`LockManagedUser`, antes `GetManagedUserForUpdate`) (orden empresa → usuario →
tokens). `AcceptInvitation` no lo necesita (solo puede subir la cuenta de Administradores
activos); si lo toma, lo toma antes que al usuario. Ninguna query nueva bloquea `users` ni `tenants` con `FOR UPDATE` (regla R0 de T-B604). De las Fases 4 y 5 solo cambia el modo de `GetTokenFlowUser` (T-B503). `ListUsers` informa `invitation_expires_at` desde la invitación abierta
de cada invitado, aunque haya vencido (DD-25).

**T-B606 [T] — Endpoints de usuarios e invitaciones** · contrato, FR-005, FR-007, P-3, DD-25, DD-26, H-4, H-5
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | Admin: `GET /users` | `200` con invitados (con `invitation_expires_at`), activos y desactivados (con `invitation_expires_at: null`), en orden de alta |
  | Invitado cuya invitación venció hace 3 días (reloj falso) | `invitation_expires_at` = esa fecha pasada (no `null`) |
  | Invitado cuya invitación venció hace 40 días, después de correr la limpieza (T-B901) | **Diferida a T-B901** (novena revisión: la limpieza no existe hasta la Fase 9). Esperado allí: sigue informando la fecha (la limpieza conserva la invitación abierta) |
  | Operador en `GET /users`, `POST /users/invitations`, `PUT /users/{id}/role`, `POST .../deactivate`, `POST .../reactivate` | `403 forbidden` en todos; ningún cambio en la base ni en la auditoría |
  | Admin, `userId` inexistente o de otra empresa | `404 not_found` (idénticos) en `role`, `deactivate` y `reactivate` |
  | `userId` que no es UUID | `404` (no `400`: no revela formato de ids; el test valida solo la respuesta contra el contrato) |
  | Invitar nuevo / reinvitar con el mismo rol / reinvitar con otro rol | `201` / `200` / `200` con el rol nuevo en el cuerpo |
  | Invitar un email existente | `409 email_taken` **sin** `suggested_action` (DD-21) |
  | `PUT /users/{id}/role` sobre un invitado | `200` con el rol nuevo y `status: invited` |
  | `PUT /users/{id}/role` sobre un desactivado | `409 invalid_state` |
  | `POST /users/{id}/reactivate` sobre `disabled` con contraseña | `200` con `status: active` |
  | `POST /users/{id}/reactivate` sobre `disabled` sin contraseña | `200` con `status: invited` e `invitation_expires_at` a 7 días |
  | `POST /users/{id}/reactivate` sobre `active` o `invited` | `409 invalid_state` |
  | `409 last_admin`, `409 invalid_state` en `role`/`deactivate` | según T-B603..T-B604 |
  | `POST /auth/invitations/preview` y `accept` | `200` / `201` + cookie / `400 token_invalid` |
  | Cupo compartido (DD-9): desde una misma IP, 10 `preview` y 10 `accept` intercalados con un token inválido, y después un 21.º `preview` | los 20 primeros, `400 token_invalid`; el 21.º, `429 rate_limited` con `Retry-After` (con cupos separados, el 21.º pasaría) |
- **Green**: pasa la tabla.

**T-B607 — Implementar los handlers**.

**Checkpoint Fase 6**: `make check` en verde + prueba independiente.

---

### Fase 7 — Historia 4: Datos de la empresa y logo (P2)

**Objetivo**: el admin edita los datos de la empresa y sube el logo; cualquier usuario los ve; el
logo nunca se muestra desde la caché de otra empresa o de una versión anterior; la subida respeta
los límites exactos de DD-31 sea cual sea el cliente.

**Prueba independiente**: el admin sube un PNG y edita el CUIT; el operador ve el logo en
`GET /tenant/logo` y recibe `403` al intentar `PATCH /tenant`; con `curl`, un segundo `GET` con
`If-None-Match` responde `304`; tras reemplazar el logo, el mismo `If-None-Match` responde `200`;
con `curl`, un archivo de 2 097 153 bytes recibe `413`.

**T-B701 [T] — Validaciones puras de la empresa** · DD-16, DD-15
- **Red** (unitario):

  | Entrada | Esperado |
  |---|---|
  | CUIT con dígito verificador válido, con y sin guiones | normalizado a 11 dígitos |
  | CUIT con dígito verificador inválido | `invalid_tax_id` |
  | CUIT de 10 dígitos o con letras | `invalid_format` |
  | Casos del módulo 11 donde el resto da 10 o 11 | según la regla oficial (tabla de casos en el test, con fuente citada) |
  | `timezone` `America/Argentina/Cordoba` / `Marte/Olympus` | ok / `invalid_timezone` |
  | **Décima revisión** (DD-43): `timezone` `Local` o `""` (`time.LoadLocation` los acepta: `Local` es la zona del servidor y `""` es UTC) | `invalid_timezone`: no son nombres IANA. La misma función la usa el registro (T-B303) |
  | `name` vacío | `required` |
- **Green**: pasa la tabla.

**T-B702 [T] — Actualización de datos** · US-4, FR-008, DD-27, DD-40, DD-43, INV-34
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `PATCH` parcial | solo cambian los campos presentes; `updated_at` avanza; auditoría `tenant.updated` con la **lista de nombres** de los campos cuyo valor cambió (no los valores), en el orden de columnas de `data-model.md` §2.1 |
  | `null` en un campo opcional | lo borra (`NULL`) |
  | `base_currency` en el payload | `400 malformed_request` (campo desconocido) |
  | `timezone: "Marte/Olympus"` | validación `invalid_timezone` (acá **sí** es error, a diferencia del registro) |
  | **Décima revisión** (DD-43): `timezone: "Local"` | `invalid_timezone`; sin cambios ni auditoría |
  | **Décima revisión** (DD-43; Red): `legal_name`, `tax_id`, `address`, `phone` o `email` con `""` o solo espacios | se guarda `NULL`, igual que con `null` (nunca una cadena vacía); `tax_id: ""` no da `422` |
  | **Décima revisión** (DD-43; Red): `PATCH` cuyos valores, ya normalizados, son iguales a los guardados (p. ej. el mismo CUIT escrito con guiones) | ningún `UPDATE`: `updated_at` igual, **ninguna** auditoría; devuelve el `Tenant` vigente |
  | **Décima revisión** (DD-43; Red): `PATCH` con un campo igual al guardado y otro distinto | `fields` lista solo el distinto |
  | **Décima revisión, concurrencia** (INV-34, DD-40): dos `PATCH` en paralelo de la misma empresa, uno con `phone` y otro con `address`. Mecanismo E de T-B604: `T_admin` retiene la fila con `LockTenant` (o con la query de INV-10: mismo modo); el test espera (sondeo de `pg_blocking_pids` cada 10 ms, contexto de 20 s) a que haya **dos** backends bloqueados por `T_admin` de forma directa o transitiva (aclaración de la Fase 6) y hace `ROLLBACK`. Corre una vez | los dos tienen éxito y **los dos** valores quedan guardados; dos auditorías `tenant.updated` (`[phone]` y `[address]`). Sin `LockTenant`, o con la lectura antes del lock, los dos leen la fila vieja, el `UPDATE` de cada uno espera a `T_admin` y, si el `UPDATE` reescribe todas las columnas de datos (leer-mezclar-reescribir), el segundo pisa el campo del primero con el valor viejo: la fila falla. Pasa hoy: mutación y se restaura |
- **Green**: pasa la tabla.

**T-B703 [T] — Logo (servicio)** · US-4, DD-11, DD-23, DD-31, DD-40, DD-42, INV-17, INV-24, INV-34, H-2, H-11
- **Red** (integración con `ObjectStorage` falso instrumentado; `SetLogo` recibe `[]byte`):

  | Caso | Esperado |
  |---|---|
  | PNG válido de 1 MB | objeto guardado con clave `tenants/{A}/logo/{uuid}.png`; `logo_object_key` y `logo_content_type` actualizados; `updated_at` avanza; auditoría `tenant.logo_updated` |
  | PNG válido de **exactamente 2 097 152 bytes** (relleno con un chunk auxiliar) | aceptado |
  | Datos de **2 097 153 bytes** | `ErrLogoTooLarge`; el fake de S3 **no** recibió `Put` |
  | Reemplazar logo | objeto nuevo guardado **antes** del `COMMIT`; el viejo borrado **después**; clave (y por lo tanto `ETag`) distinta |
  | JPEG válido | aceptado |
  | JPEG válido con segmento EXIF (orientación y coordenadas ficticias) | aceptado; el `Put` recibió **exactamente** los mismos bytes (el servidor no modifica ni quita metadatos, DD-11) |
  | GIF, WebP, SVG (aunque la extensión o el `Content-Type` digan `png`) | `ErrLogoUnsupportedType` |
  | PNG de 2001×10 o con encabezado que declara 50000×50000 | `ErrLogoInvalidImage` (sin decodificar la imagen entera) |
  | PNG de 2000×2000 | aceptado |
  | Bytes truncados después de la firma PNG | `ErrLogoInvalidImage` |
  | `Put` falla | `503`; la fila de la empresa sin cambios |
  | La transacción falla **dentro** de su función después del `Put` (p. ej. el `audit.Recorder` del test devuelve error) | `ROLLBACK` seguro: el objeto nuevo se borra con un contexto propio (`WithoutCancel` + 5 s); la fila conserva la clave anterior y su objeto existe; ninguna auditoría. Si ese `Delete` falla: log `WARN` `event=logo_delete_failed`, `reason=compensation` (huérfano aceptado) |
  | **Décima revisión, `COMMIT` confirmado con error** (DD-42, INV-17; Red): un `db.TxRunner` del test delega en el real y, cuando el real confirma, cancela el contexto del request y devuelve un error de commit (`context.Canceled` envuelto) | la fila apunta a `K_nuevo` y **su objeto existe** (con la regla anterior se borraba: referencia rota); `K_viejo` borrado; `SetLogo` devuelve el `Tenant` con la clave nueva; log `WARN` `event=logo_commit_uncertain`, `outcome=committed` |
  | **Décima revisión, `COMMIT` que no ocurrió** (DD-42; Red): el runner del test ejecuta la función del servicio, fuerza el `ROLLBACK`, cancela el contexto del request y devuelve un error de commit | la relectura (con contexto propio) ve `K_viejo`: `K_nuevo` se borra; la fila y `K_viejo`, intactos; `SetLogo` devuelve el error; `outcome=rolled_back`. Si la relectura usara el contexto del request (cancelado), fallaría y `K_nuevo` quedaría huérfano: la fila falla |
  | **Décima revisión, relectura que falla** (DD-42; Red): como "`COMMIT` confirmado con error", y además la segunda llamada al runner (la relectura) devuelve `db.ErrUnavailable` | no se borra **nada**: la fila apunta a `K_nuevo` y su objeto existe; `K_viejo` queda huérfano; `SetLogo` devuelve el error original; `outcome=unknown` |
  | **Décima revisión, `COMMIT` en vuelo** (DD-42; Red): el runner del test corre la transacción real en otra goroutine; cuando la función del servicio termina, guarda el `pg_backend_pid()` de esa transacción (`P`), deja la transacción abierta (con la fila bloqueada) y le devuelve al servicio un error de commit | el test espera (sondeo de `pg_blocking_pids` cada 10 ms, contexto de 20 s) a que haya un backend bloqueado por `P` (la relectura en `LockTenant`) y recién entonces deja confirmar a la goroutine. Esperado: la relectura ve `K_nuevo`, su objeto existe, `outcome=committed`. Si `SetLogo` devuelve antes de que aparezca el bloqueo, el test falla con un mensaje que nombra DD-42 (la relectura no tomó el lock: vería `K_viejo` y borraría `K_nuevo` justo antes de que el `COMMIT` lo haga visible). Al terminar, la goroutine siempre se libera |
  | Borrar el objeto viejo falla | la operación igual responde éxito; log `WARN` `event=logo_delete_failed`, `reason=replaced` (objeto huérfano aceptado) |
  | **Décima revisión, limpieza con el contexto cancelado** (DD-42 (3)): el `Delete` del fake falla si `ctx.Err() != nil` y registra el *deadline* que recibió; el runner del test cancela el contexto del request apenas el real confirma y devuelve `nil` | `K_viejo` borrado: el `Delete` recibió un contexto vivo con *deadline* de 5 s como máximo. Pasa hoy: mutación (pasarle al `Delete` el contexto del request → falla) y se restaura |
  | **Décima revisión, subidas concurrentes** (INV-34, DD-40): empresa con logo `K_0`; 3 `SetLogo` en paralelo con PNG distintos. Mecanismo E de T-B604: `T_admin` retiene la fila con `LockTenant` (o con la query de INV-10: mismo modo); el test espera (sondeo cada 10 ms, contexto de 20 s) a que haya **3** backends bloqueados por `T_admin` de forma directa o transitiva y hace `ROLLBACK`. Corre una vez | las 3 tienen éxito; 3 auditorías `tenant.logo_updated`; en el storage queda **exactamente un** objeto bajo `tenants/{A}/logo/`, el que referencia la fila (`K_0` y los otros dos, borrados). Sin `LockTenant` en `SetLogo` (clave anterior leída sin lock), las tres leen `K_0` y lo borran, y quedan dos huérfanos: la fila falla. Pasa hoy: mutación y se restaura |
  | **Décima revisión, subida y baja concurrentes** (INV-34): empresa con logo `K_0`; con `T_admin` reteniendo la fila (mecanismo E) se lanza `SetLogo` y el test espera a que quede bloqueado; recién entonces lanza `RemoveLogo` y espera a que haya 2 bloqueados (directos o transitivos); `ROLLBACK` de `T_admin` | se aplican en orden de llegada (subida, baja): la fila sin logo y **ningún** objeto bajo `tenants/{A}/logo/`; auditorías `tenant.logo_updated` y `tenant.logo_removed`. Sin `LockTenant` en `RemoveLogo`, la baja lee `K_0` antes de esperar, pone `NULL` y borra `K_0`: el objeto de la subida queda huérfano y la fila falla. Supuesto a validar en Red: PostgreSQL atiende la espera por la fila en orden de llegada; si no resulta determinista, aviso al arquitecto en vez de agregar `sleep` |
  | `RemoveLogo` | columnas en `NULL`, `updated_at` avanza, objeto borrado, auditoría `tenant.logo_removed`; repetir → sin error, **sin** auditoría y sin mover `updated_at` (décima revisión, DD-42 (4): sin logo no hay `content_type` que auditar) |
  | `GetLogo` con `ifNoneMatch` vacío | `ETag = "<uuid de la clave>"`, cuerpo del objeto |
  | `GetLogo` con `ifNoneMatch` igual al vigente | `NotModified = true`; el fake de S3 **no** recibió `Get` |
  | `GetLogo` con un `ifNoneMatch` viejo o de otra empresa | cuerpo completo con el `ETag` vigente |
  | **Décima revisión** (plan §11.1): `GetLogo` sin logo | `ErrLogoNotFound` (no `db.ErrNotFound`) |
  | **Décima revisión, objeto ausente** (DD-42 (6), INV-17; Red): la fila tiene clave pero el test borró el objeto del fake | `ErrLogoNotFound`; log `ERROR` `event=logo_object_missing` con `tenant_id` y `object_key` (el test captura el logger) |
  | **Décima revisión, reemplazo entre la lectura y el `Get`** (DD-42 (6); Red): el fake, en el primer `Get`, corre un `SetLogo` real de la misma empresa (confirma y borra `K_viejo`) y después devuelve `ErrNotFound` | cuerpo de `K_nuevo` con su `ETag`; **sin** log `ERROR` |
  | Lo mismo con un `RemoveLogo` en lugar del `SetLogo` | `ErrLogoNotFound`, sin log `ERROR` |
- **Green**: pasa la tabla.

**T-B704 — Implementar `tenant.Service.Update`, `SetLogo`, `RemoveLogo`, `GetLogo`** y las
constantes `LogoMaxBytes`, `LogoMaxBodyBytes`, `LogoMaxSide` (plan §11.1). Novena y décima revisión (DD-40 corregida, DD-42, DD-43, INV-17, INV-34): `Update`, `SetLogo` y `RemoveLogo` empiezan su transacción con `LockTenant` (`FOR NO KEY UPDATE`, nunca `FOR UPDATE`) y leen bajo ese lock lo que mezclan o la clave del logo anterior; después hacen el `UPDATE` de la fila antes de cualquier otra escritura (`Update` no escribe las columnas del logo; `SetLogo` y `RemoveLogo`, solo esas y `updated_at`) y por último la auditoría. `SetLogo` resuelve un fallo de la transacción según DD-42: si el error lo devolvió su propia función, el `ROLLBACK` es seguro y borra `K_nuevo`; si apareció después (el `COMMIT`), relee la fila con `LockTenant` en otra transacción con contexto propio (`context.WithoutCancel` + 5 s) y, según la clave, sigue el camino confirmado (borra `K_viejo`, devuelve el `Tenant`) o el de `ROLLBACK` (borra `K_nuevo`); si la relectura falla, no borra nada. `RemoveLogo` no borra nada ante un `COMMIT` incierto y, sin logo, no escribe ni audita. Todo `Delete` posterior a la transacción usa ese contexto propio y loguea `WARN` `event=logo_delete_failed` si falla. `GetLogo` devuelve `ErrLogoNotFound` (no `db.ErrNotFound`) y, ante `ErrNotFound` del storage, relee la clave una vez (DD-42 (6)). `Update` aplica DD-43; la validación de la zona horaria es la misma función que usa `Register` (T-B303).

**T-B705 [T] — Endpoints de empresa** · contrato, FR-007, DD-23, DD-28, DD-31, INV-21, INV-24, H-2, H-7, H-11
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | `GET /tenant` como admin y como operador | `200`; `Cache-Control: no-store` |
  | `PATCH /tenant` | `200` admin, `403` operador, `422` CUIT inválido o `timezone` desconocida; `no-store` |
  | **Décima revisión** (DD-43; Red): `PATCH /tenant` con `name: null` o con `timezone: null` | `400 malformed_request` sin `errors` (el contrato no los admite: es un error de tipo, como `name: 123`); sin cambios |
  | **Décima revisión** (DD-43; Red): `PATCH /tenant` con `phone: ""` | `200` con `phone: null` |
  | **Décima revisión** (DD-43): `PATCH /tenant` con `timezone: "Local"` | `422` con `errors: [{field: timezone, code: invalid_timezone}]` |
  | `PUT /tenant/logo` multipart con un PNG válido | `200` (el `Tenant` devuelto tiene `updated_at` nuevo); `403` para el operador |
  | Parte `file` de **exactamente 2 097 152 bytes** con un nombre de archivo de 200 caracteres | `200` (el límite es del archivo, no del cuerpo) |
  | Parte `file` de **2 097 153 bytes** | `413 payload_too_large`; el handler dejó de leer: un lector instrumentado del cuerpo registra como máximo `LogoMaxBodyBytes` bytes leídos |
  | Cuerpo de más de 2 162 688 bytes (una parte `file` chica precedida de relleno en su encabezado o en el preámbulo) | `413 payload_too_large` |
  | **Décima revisión** (plan §9.2): parte `file` chica (PNG válido de 1 KB), *boundary* de cierre y un **epílogo** que lleva el cuerpo a `LogoMaxBodyBytes` + 1 bytes | `413 payload_too_large`; el fake de S3 **no** recibió `Put` (el handler lee el cuerpo hasta el final antes de llamar al servicio). Con un epílogo que lo deja en exactamente `LogoMaxBodyBytes` → `200`. Pasa hoy: mutación (quitar la lectura del resto del cuerpo → `200` en el primer caso) y se restaura |
  | Sin parte `file`, o con la parte `file` vacía | `422` con `errors: [{field: file, code: required}]` |
  | Parte `file` más otra parte `foo`, o dos partes `file` | `400 malformed_request` |
  | Cuerpo multipart mal formado (sin *boundary* de cierre) | `400 malformed_request` |
  | `Content-Type: application/json` | `415` |
  | GIF con `Content-Type: image/png` en la parte | `415 unsupported_media_type` |
  | PNG de 2001×10 | `422` con `errors: [{field: file, code: invalid_value}]` |
  | `GET /tenant/logo` | `200` con `Content-Type` exacto, `X-Content-Type-Options: nosniff`, `Cache-Control: private, no-cache`, `ETag` entre comillas; **sin** `no-store` |
  | `GET /tenant/logo?v=cualquier-cosa` | misma respuesta que sin `v` (el parámetro se ignora y es válido para el contrato) |
  | `GET /tenant/logo` con `If-None-Match` igual al `ETag` | `304` sin cuerpo, con `ETag` y `Cache-Control: private, no-cache` |
  | Reemplazar el logo y repetir con el `If-None-Match` anterior | `200` con los bytes nuevos y otro `ETag` |
  | Sin logo | `404` problem+json con `no-store` |
  | **Décima revisión** (plan §9.1, DD-42): `GET /tenant/logo` con el storage caído (el fake devuelve `objectstore.ErrUnavailable` en `Get`) | `503 service_unavailable` problem+json con `no-store` |
  | **Décima revisión** (plan §9.2; Red): el cliente corta la conexión durante la descarga (un `ResponseWriter` del test cancela el contexto del request y falla en `Write`) | ningún log `WARN` ni `ERROR`; log de request con `status=499` y `event=client_canceled` en `INFO` |
  | `DELETE /tenant/logo` | `204` con `no-store`; un `GET` posterior con el `If-None-Match` viejo → `404` (nunca `304`) |
- **Green**: pasa la tabla.

**T-B706 — Implementar los handlers** (en `tenant/http.go`: `http.MaxBytesReader` con
`LogoMaxBodyBytes`, `r.MultipartReader()` con exactamente una parte `file` leída con tope de
`LogoMaxBytes + 1` bytes, y el mapeo de errores de DD-31 y plan §9.2). Décima revisión: después de la parte `file`, el handler lee el resto del cuerpo hasta el final (con el mismo `MaxBytesReader`) **antes** de llamar al servicio: una parte más → `400`, superar `LogoMaxBodyBytes` → `413`. La descarga del logo trata un error de escritura con el contexto del request cancelado como `client_canceled` (`INFO`, `499`) y cualquier otro error a mitad de la copia como `WARN` `event=logo_stream_failed` (plan §9.2). El decodificador del `PATCH` distingue campo ausente de `null` y responde `400` ante `null` en `name` o `timezone` (DD-43).

**T-B707 — Bucket de desarrollo en `compose.yaml`** (décima revisión; plan §10.5.1). El servicio `minio` suma un *healthcheck* en forma exec que crea el bucket del modo local: `mc mb --ignore-existing local/${S3_BUCKET:-crm-dev}`, con `MC_HOST_local` en el `environment` del servicio, armado con `MINIO_ROOT_USER` y `MINIO_ROOT_PASSWORD` (los mismos defaults) y `127.0.0.1:9000`. No se agrega ningún servicio ni imagen: el test de `internal/testsupport/containers` no cambia. Primero se confirma que la imagen de DD-36 trae `mc` (`docker run --rm --entrypoint mc <referencia> --version`); si no lo trae, no se elige otra imagen: aviso al arquitecto. En el mismo cambio, el README ("Levantar todo": `--wait` deja el bucket creado) y `.env.example` (comentario de `S3_BUCKET`). **Verificación**: `docker compose down -v`, `docker compose up -d --wait` sin login a ningún registro, y en la prueba independiente de la Fase 7 la subida del logo responde `200` (antes, `503`).

**Checkpoint Fase 7**: `make check` en verde + prueba independiente con MinIO de `docker compose`.

---

### Fase 8 — Aislamiento entre empresas de punta a punta (SC-002, principio III)

**Objetivo**: demostrar con tests automáticos **0 accesos cruzados en todos los endpoints**, y que
el test falle solo si mañana se agrega un endpoint sin cubrir.

**Prueba independiente**: `go test -tags=integration -run Isolation ./...` en verde, con el
reporte de cobertura de rutas al 100 %.

**Fixture común** (`internal/testsupport/fixture`): empresas `A` y `B`, cada una con un admin, un
operador, un invitado, un desactivado con contraseña, un desactivado sin contraseña, logo y datos
completos; cookies de sesión de cada usuario (Revisión del PR #16: las de los dos desactivados se crean con `CreateSession` **después** de `Deactivate`, como la del invitado, y el fixture verifica que la fila de cada una tenga `revoked_at` nulo y el usuario esté `disabled`: así el rechazo depende del chequeo de estado de `ResolveSession` y no de la revocación; es el estado que deja DD-41, INV-11); tokens vigentes de reset, verificación e invitación
de cada empresa. *Desde la Fase 10 (DD-46)*: el admin de cada empresa termina **sin** verificar, como después de un registro, para que su token de verificación siga sirviendo a `verification_confirm` y `verification_resend`; un test que invita con ese admin llama antes a `Scenario.VerifyAdmin`, que fija `email_verified_at` sin consumir el enlace.

**T-B801 [T] — Matriz HTTP de aislamiento con cobertura de rutas** · SC-002, FR-006, INV-12, INV-21
- **Red**:
  - El test obtiene **todas** las rutas registradas con `chi.Walk` **sobre el router de la API**
    (el que `internal/app` monta en `/api/`; la SPA y ops no están en él, DD-22) y las compara con
    una tabla declarada `ruta → caso de aislamiento`. **Si existe una ruta sin caso, el test
    falla** (así se protege a las specs futuras). El mismo listado se compara con los `paths` del
    contrato (sin `/healthz` ni `/readyz`, que están en el mux raíz).
  - Casos por ruta (como admin de `A`, salvo la fila de lecturas del operador):

    | Tipo de ruta | Ataque | Esperado |
    |---|---|---|
    | Con `{userId}` (`role`, `deactivate`, `reactivate`) | usar ids de usuarios de `B` (cada estado) | `404`, cuerpo **y cabeceras** idénticos byte a byte a los de un id inexistente (Revisión del PR #16: todas las cabeceras, nombres y valores; se comparan sobre el router de la API con el mismo contexto de request, así que ninguna varía legítimamente; si la comparación pasara por un servidor real, la única excepción es `Date`, que escribe `net/http`); `B` sin cambios ni filas de auditoría nuevas (verificado como `B`) |
    | Sin id, lectura (`/me`, `/tenant`, `/users`, `/tenant/logo`) | — | solo datos de `A`: ningún centinela de `B` (ver abajo) aparece en el cuerpo ni en las cabeceras |
    | `GET /tenant/logo` con cookie de `A` e `If-None-Match` = `ETag` del logo de `B` | reuso de caché entre empresas en un dispositivo compartido | `200` con el logo de `A` (nunca `304`) (INV-21) |
    | Sin id, escritura (`PATCH /tenant`, `PUT/DELETE /tenant/logo`, `POST /users/invitations`) | — | modifica solo `A`; `B` sin cambios; la clave del logo empieza con `tenants/{A}/` |
    | Públicas con token (`/auth/*`) | token de `B` usado junto con la cookie de `A` | la operación afecta solo a `B` (la cookie no cambia la empresa del token); ninguna fila de `A` cambia |
    | `POST /auth/signup` con el email de un usuario de `B` | — | `409 email_already_registered` sin ningún dato de `B` (INV-20) |
    | Revisión del PR #16: lectura como **operador** de `A` (toda ruta `GET` que la tabla de T-B802 declara con éxito para el operador; hoy `/me`, `/tenant`, `/tenant/logo` y el catálogo) | el logo, también con `If-None-Match` = `ETag` de `B` | lo mismo que las filas de lectura de admin: solo datos de `A` y ningún centinela de `B` en cuerpo ni cabeceras (con la excepción del catálogo); el logo, `200` con los bytes y el `ETag` de `A` (nunca `304`). El conjunto se **deriva** de la tabla de T-B802, no de una lista aparte (una lectura nueva del operador queda cubierta sin editar esta fila), y el test falla si sale vacío |
  - **Centinelas de "ningún dato de la empresa ajena"** (Revisión del PR #16). La empresa ajena de cada fila es la que la operación no debe tocar ni mostrar: `B` en las filas autenticadas como `A` y en el registro con el email de `B`; `A` en las públicas con token o credenciales de `B` (incluido el login de un usuario de `B`), que viajan con la cookie de `A`. Centinelas de una empresa: su id; nombre, zona horaria, moneda, plantilla, fechas y datos de contacto; ids, emails y nombres no nulos de sus usuarios; la clave del logo, su `ETag` y el uuid del logo **sin comillas**; sus tokens crudos de reset, verificación e invitación; el valor de la cookie de cada uno de sus usuarios; y el sufijo común que el fixture agrega a todos sus textos (el fixture lo expone). Se buscan en bytes crudos en el cuerpo **y** en los nombres y valores de todas las cabeceras (incluidas `Set-Cookie`, `Location` y `ETag`) de **toda** respuesta de T-B801, también las `202` y `204` sin cuerpo y los `404` de ids ajenos. Única excepción: la respuesta del catálogo de plantillas (`/industry-templates`, pública y sin datos de empresa) contiene por construcción el código de plantilla de `B`; ahí se buscan todos los centinelas menos ese. **Centinelas cortos** (duodécima revisión): un valor de menos de 8 bytes (hoy la moneda, p. ej. `ARS`, y el código de plantilla `generic`; cualquier otro que el fixture agregue con menos de 8 bytes entra en la misma regla) se busca solo como palabra completa: el byte anterior y el siguiente están fuera de `[A-Za-z0-9_-]` (el alfabeto de base64url y de los UUID), o son el principio o el fin de la parte buscada (el cuerpo, un nombre de cabecera o un valor de cabecera, cada uno por separado). Los de 8 bytes o más se siguen buscando como subcadena. Motivo: un valor de 3 bytes aparece por azar dentro de los tokens aleatorios de `Set-Cookie` (falso acceso cruzado en alrededor de 1 de cada 3 200 corridas); uno de 8 bytes de base64url, en la práctica nunca. El sufijo común del fixture es el centinela que se busca **dentro** de otros textos: tiene al menos 8 bytes (el fixture ya lo cumple) y el test del helper lo comprueba. El helper tiene su propio test con respuestas armadas: un centinela en una cabecera, otro en el cuerpo, el uuid del logo sin comillas y el sufijo, cada uno detectado; y, para un centinela corto, detectado como valor JSON (`"ARS"`), como valor completo de una cabecera, como elemento de una lista (`ARS, USD`) y entre espacios en un texto, y **no** detectado dentro de un token base64url (`…xARSy…`, `…-ARS_…`) ni pegado a letras o dígitos.
  - **Conteo de accesos cruzados** (Revisión del PR #16): cada verificación de aislamiento de T-B801 (centinela encontrado, empresa ajena modificada, `404` distinto del de un id inexistente, sesión creada en otra empresa, logo o `ETag` de la otra empresa) suma 1 a un contador **cuando detecta**. El reporte imprime ese contador y las verificaciones ejecutadas **separadas por tipo** (duodécima revisión): `sentinel_checks` (cada búsqueda de un centinela en el cuerpo o en una cabecera) y `state_checks` (snapshots de la empresa ajena, comparaciones de los `404`, empresa de las sesiones creadas, logo y `ETag` propios, prefijo de la clave del logo), con el formato `Isolation: covered routes=N/M; cross-company accesses=D; sentinel_checks=S; state_checks=E`. Se imprime siempre, también si el test falla; el test falla si el contador no es 0, o si `sentinel_checks` o `state_checks` es 0 (un total alto, dominado por búsquedas de texto, no prueba que se haya verificado algún estado). Ningún número del reporte es un texto fijo.
  - **El router de `chi.Walk` es el que sirve `crm serve`, y solo en `HTTP_ADDR`** (Revisión del PR #16; reglas reescritas en la duodécima revisión). Test estático sobre **todos** los `.go` no-test de `cmd/crm` (no solo `serve.go`), con el paquete verificado por `go/types` (`types.Config.Check` con `importer.ForCompiler(fset, "source", nil)`; solo librería estándar): cada identificador se resuelve a su `types.Object` (`Info.Defs`, `Info.Uses`, `Info.Selections`), nunca por su nombre ni con `ast.Object` (deprecado; el test no lleva `nolint`). Si el chequeo de tipos devuelve cualquier error, el test falla: nunca decide sobre un paquete a medio resolver. *Variable de un solo uso*: variable local (declarada con `:=` o `var` dentro de una función; en una asignación de dos valores, la primera) cuyo objeto aparece exactamente una vez fuera de su declaración (una reasignación, un `_ = x`, un alias o una captura extra cuentan como apariciones), y esa aparición está en la posición que la regla permite. Reglas:
    (1) `app.BuildAPIRouter` se llama exactamente una vez; su resultado es directamente el valor de la clave `API` de un literal `app.RootDeps`, o una variable de un solo uso que aparece en esa clave. Todo literal de tipo `app.RootDeps` es **directamente** el primer argumento de `app.NewRootHandler` (sin variable intermedia), y ningún objeto declarado en `cmd/crm` (variable, parámetro, resultado o campo) tiene tipo `app.RootDeps` ni `*app.RootDeps`: nadie conserva una referencia al router después de entregarlo.
    (2) Ningún archivo no-test de `cmd/crm` importa `net/http` ni sus subpaquetes (`net/http/pprof`, `net/http/httptest`, `net/http/httputil`, …), `expvar`, ni `github.com/go-chi/chi/v5` ni sus subpaquetes. Ninguno los necesita: handlers y servidores los arma `internal/app`, y las métricas se publican en el paquete que las produce. Reemplaza la lista anterior (`http.NewServeMux`, `http.Handle`, `http.HandleFunc`) y además impide `http.ListenAndServe`, `http.Serve`, `http.DefaultServeMux` y handlers propios.
    (3) `app.NewRootHandler` se llama exactamente una vez y su resultado llega al segundo argumento de `app.NewServer`, directo o en una variable de un solo uso, sin envolverlo. `app.NewServer` se llama exactamente una vez y su `*http.Server` es una variable de un solo uso que aparece como argumento `srv` de una llamada a `app.Serve`. En `cmd/crm` no hay ningún literal compuesto de tipo `net/http.Server` (tampoco a través de un alias) ni ninguna selección del campo `net/http.Server.Handler`, de lectura o de escritura.
    (4) Servidor de métricas (T-B903, T-B904, plan §12.1): `app.NewMetricsServer` se llama exactamente una vez y su resultado es una variable de un solo uso que aparece como argumento `srv` de otra llamada a `app.Serve`. Hay exactamente dos llamadas a `app.Serve` y cada una recibe un par coherente: (servidor de `app.NewServer`, listener de `HTTP_ADDR`) o (servidor de `app.NewMetricsServer`, listener de `METRICS_ADDR`). El listener es una variable de un solo uso asignada desde una llamada al campo `listen` de un valor de tipo `env` (decimotercera revisión; antes, desde `(*net.ListenConfig).Listen` o `net.Listen`), cuyo argumento de dirección es directamente la selección del campo `HTTPAddr` o `MetricsAddr` de `config.Config`, respectivamente. Fuera de esas dos llamadas, el campo `env.listen` aparece una sola vez en los archivos no-test de `cmd/crm`: en el literal de `env` de `run`, con valor exactamente `(&net.ListenConfig{}).Listen` o `new(net.ListenConfig).Listen`, sin ninguna otra asignación ni lectura. Es la costura de T-B911: los tests de `runServe` arman su propio `env`. (Decimocuarta revisión, parte B, *Accepted*, aprobada por el usuario el 2026-10-08.) El campo se reconoce por su objeto, no por el nombre del tipo receptor: el guard toma el `*types.Var` del campo `listen` del `Underlying()` de `env` y lo compara con `info.Selections[sel].Obj()` en cada selección y con `info.Uses[clave]` en cada clave de un literal compuesto. Así cuentan también los accesos por un campo promovido (`struct{ env }`) y por un tipo definido a partir de `env`, que comparten ese objeto. Además, en los archivos no-test de `cmd/crm`: no hay conversiones a `env` ni a `*env`, ni desde ellos; la declaración de `env` es la única declaración de tipo, y su `struct` el único tipo `struct` escrito en el código (incluidos los anónimos, los que están detrás de un puntero y los de una restricción de tipo), cuyo subyacente es idéntico (`types.Identical`) al de `env`; y el argumento de `new` en el literal de `run` tiene que ser un tipo (`info.Types[arg].IsType()`), no una expresión (Go 1.27, la versión del proyecto, acepta una expresión en `new`). (Decimoquinta revisión, *Accepted*.) Ningún archivo no-test de `cmd/crm` declara parámetros de tipo: ningún objeto de `info.Defs` es un `*types.TypeName` cuyo tipo sea un `*types.TypeParam`. Eso excluye funciones, tipos y alias genéricos; instanciar genéricos de otros paquetes (p. ej. `slices.Index`) sigue permitido. Motivo: las cláusulas anteriores comparan tipos concretos, y un parámetro de tipo las esquiva sin nombrar a `env` ni escribir un `struct` idéntico al suyo. Un parámetro restringido a `env` (`func D[T env]`) admite el literal posicional `T{…, otro}` (el chequeo de literales posicionales solo mira el tipo `env`) y la conversión `T(x)` desde un `struct` que solo difiere de `env` en una etiqueta (no es `types.Identical` y la conversión no es "a `env`"). Un alias genérico (`type shape[F any] = struct{ …; listen F }`) no es idéntico a `env`, pero su instanciación sí, y se asigna a `env` sin conversión. Con esta cláusula y las anteriores, no hay ningún otro tipo, con nombre o anónimo, desde el cual asignarle o convertirle un valor a `env`. La versión de la decimocuarta revisión ("no existe otro tipo … desde el cual asignarle un valor") lo afirmaba sin esta cláusula, y con genéricos era falso.
    (5) (decimotercera revisión) Las cinco funciones que nombran las reglas (1), (3) y (4) (`app.BuildAPIRouter`, `app.NewRootHandler`, `app.NewServer`, `app.NewMetricsServer` y `app.Serve`) solo se usan como llamada directa: cada aparición de su `types.Func` en `Info.Uses` es exactamente el `Fun` de un `ast.CallExpr` (la selección `app.X`, o el identificador si el import es con punto), sin paréntesis de por medio. Cualquier otro uso es una violación (asignarla a una variable, pasarla como argumento, guardarla en un campo o en un literal, `reflect`), aunque las reglas (1) a (4) no vean ninguna llamada fuera de lugar. `go app.Serve(…)` y `defer app.Serve(…)` son llamadas directas.
    (6) (decimocuarta revisión, parte B, *Accepted*, aprobada por el usuario el 2026-10-08) Ningún archivo no-test de `cmd/crm` importa `unsafe`, `reflect` ni `C` (cgo). Las reglas (1) a (5) suponen que todo acceso a un valor pasa por el sistema de tipos. Con aritmética de punteros (`unsafe`, que además habilita `//go:linkname`), memoria de C, o `reflect` combinado con `unsafe`, el campo `env.listen` o una función protegida se alcanzan sin ninguna selección ni uso que el guard vea. `cmd/crm` no necesita ninguno de los tres. Alcance del guard: protege el invariante de accidentes y de refactors plausibles, no de código escrito para esquivarlo (ensamblador, editar el propio guard), que cubre la revisión de código. Un escape nuevo recibe una regla si puede aparecer en código plausible.
    Cada violación nombra archivo, línea y número de regla. Mutaciones que tienen que hacerlo fallar: las cinco de la undécima revisión (alias `r := api` y `r.Get(...)`, función local que recibe el router, `API: wrap(app.BuildAPIRouter(...))`, un router chi nuevo en otro archivo de `cmd/crm`, `app.NewServer(cfg, wrap(root))`); y, de la duodécima: (a) `deps := app.RootDeps{API: app.BuildAPIRouter(...), …}` con `deps.API.(interface{ Get(string, http.HandlerFunc) }).Get("/api/v1/backdoor", h)` antes de `app.NewRootHandler(deps, …)` (reglas (1) y (2)); (a') la misma idea sin `net/http`, `deps.Liveness = deps.API` (solo regla (1)); (b) `_ = srv` y `app.Serve(ctx, &http.Server{Handler: otro}, ln, logger)` (reglas (2), (3) y (4)); (c) los listeners intercambiados entre las dos llamadas a `app.Serve` (regla (4)); (d) `metricsSrv.Handler = …` (reglas (3) y (4)); y, de la decimotercera: (e) `mk := app.NewMetricsServer` y `mk(cfg)` (reglas (5) y (4)); (f) `serve := app.Serve` y `serve(serverCtx, srv, ln, logger)` (regla (5)); (g) `(app.Serve)(…)` (regla (5)); (h) un listener de `net.Listen` o de `(*net.ListenConfig).Listen` directo en `runServe` (regla (4)); (i) `e.listen = otro` en `serve.go`, o un valor distinto de `(&net.ListenConfig{}).Listen` en el literal de `env` de `run` (regla (4)); y, de la decimocuarta (parte B): (j) campo promovido: `w := struct{ env }{e}`, `w.listen = otro`, `e = w.env` (regla (4)); (k) tipo definido: `type env2 env`, `e2 := env2(e)`, `e2.listen = otro`, `e = env(e2)` (regla (4)); (l) conversión desde un literal anónimo: `e = env(struct{ …; listen func(context.Context, string, string) (net.Listener, error) }{…, listen: otro})` (regla (4)); (m) `new(net.ListenConfig{Control: c}).Listen` en el literal de `env` de `run` (regla (4)); (n) asignación sin conversión: `var s struct{ … }` con los campos de `env`, `s.listen = otro` y `e = s` (regla (4)); (o) `p := (*struct{ … })(&e)` y `p.listen = otro` (regla (4)); (p) `import "unsafe"` y una escritura del campo por `unsafe.Add(unsafe.Pointer(&e), off)` (regla (6)); (q) `import "reflect"` y `reflect.ValueOf(&e).Elem().FieldByName("listen")` (regla (6)); y, de la decimoquinta revisión (*Accepted*), (r) a (t). Las tres declaran el genérico a nivel de archivo, al final de `serve.go`, porque Go no admite funciones ni tipos genéricos locales, y las tres tienen que pasar el chequeo de tipos: (r) literal posicional de un parámetro de tipo: `func relisten[T env](e env) T { return T{e.getenv, e.stdout, e.stderr, otro} }` y, en `runServe`, `e = relisten[env](e)` (regla (4)); (s) conversión a un parámetro de tipo desde un `struct` que solo difiere de `env` en una etiqueta: `func conv[D env](s struct{ …; listen func(context.Context, string, string) (net.Listener, error) "x" }) D { return D(s) }` y, en `runServe`, `var s struct{ …el mismo… }`, `s.listen = otro` y `e = conv[env](s)` (regla (4)); (t) alias genérico: `type shape[F any] = struct{ …; listen F }` y, en `runServe`, `var s shape[func(context.Context, string, string) (net.Listener, error)]`, `s.listen = otro` y `e = s` (regla (4); la propuesta del revisor, que solo miraba las restricciones de los parámetros de tipo, no la cerraba). Siguen en verde: renombrar variables, cambiar el alias del import de `app`, mover el cableado a otro archivo de `cmd/crm`, armar otro `env` en un archivo `_test.go` (el guard no analiza los tests) y, desde la decimoquinta revisión, instanciar en `serve.go` un genérico de otro paquete (`_ = slices.Index([]string{}, "")`). Si el importer `"source"` no resuelve algún paquete (p. ej. con cgo bajo `-race`) o su duración no es aceptable en `make check`, se usa el importer `"gc"` con un `lookup` que abre los archivos de export de `go list -export -deps -json` (también solo librería estándar); las reglas no cambian. Si una fase posterior cambia cómo arranca `crm serve` (p. ej. T-B909), estas reglas se actualizan en el mismo PR.
  - **Nota para las specs siguientes** (H3, Revisión del PR #16): los casos con id de esta tabla son de **usuarios** (`{userId}`). Cuando la spec 002 sume rutas con id de otro recurso, cada recurso necesita su propio caso (ids de `B` en cada estado del recurso → `404` idéntico en cuerpo y cabeceras, `B` sin cambios), no reusar el de usuarios: la cobertura de rutas obliga a declarar una fila, no a que el caso elegido corresponda al recurso. Un caso de id ajeno que falle si la ruta no tiene el parámetro que espera lo haría verificable.
- **Green**: todas las filas pasan y la cobertura de rutas es total.

**T-B802 [T] — Matriz de permisos por endpoint** · FR-007, INV-12
- **Red**: para cada ruta de la tabla de T-B801 × {anónimo, operador, admin}: el status esperado
  (`401` / `403` / éxito) declarado en la tabla; el `403` se obtiene **aunque el id sea de otra
  empresa o no exista** (la autorización no depende de la existencia del recurso).
  - **Revisión del PR #16**: cada ruta protegida (las que la tabla declara `401` para el anónimo), con la cookie de cada usuario no activo de cada empresa (invitado, desactivado con contraseña y desactivado sin contraseña), responde `401` como el anónimo. Las sesiones de los dos desactivados existen **sin revocar** (fixture común): es el estado que deja un login concurrente con la desactivación (DD-41), y solo lo rechaza el chequeo de estado de `ResolveSession` (INV-11). Mutación: cambiar `row.Status != "active"` por `row.Status == "invited"` → fallan las cookies de los dos desactivados (y R5 de T-B604).

**T-B803 [T] — Aislamiento en flujos sin empresa conocida** · plan §4.4
- **Red**:

  | Caso | Esperado |
  |---|---|
  | Login de un usuario de `B` | la sesión creada tiene `tenant_id = B` y `/me` devuelve `B` |
  | Reset de un usuario de `B` | cambia solo ese usuario; sesiones de `A` intactas |
  | Pedido de reset del invitado de `B` | la invitación reemitida y su auditoría quedan en `B`; nada cambia en `A` |
  | Worker con mensajes de `A` y `B` | cada `UPDATE` de **marcado** corre bajo el rol de su empresa; ningún mensaje de `B` pasa por una transacción de `A` |
  | Revisión del PR #16: aplazamiento (`DeferMessage`, ADR-024 §6, INV-31) | El observador reconoce cada `UPDATE` por el nombre de la query de sqlc (el comentario inicial), contra una lista cerrada: las de marcado del outbox (rol de la empresa y `tenant_id` explícito, como en la fila anterior) y `DeferMessage`. Para `DeferMessage` exige `current_user` = `current_setting('role')` = `crm_worker`, `app.current_tenant_id()` nulo y la transacción sin empresa asociada; no cuenta como marcado ni entra en el control de empresa por transacción. Un `UPDATE` fuera de la lista hace fallar el test. Para ejercitarlo, el *wrapper* de test hace fallar el primer `AsTenant` hacia `B` (solo en el *wrapper*, sin *hooks* en producción): ese mensaje se aplaza **una** vez como `crm_worker`, queda `pending` con `attempts` y `last_error` sin cambios y no se marca en la corrida; los demás se marcan una vez cada uno |
  | `ResolveSession` con token de `B` | `Principal.TenantID = B` |

**T-B804 [T] — Defensa en profundidad demostrada** · INV-01, INV-04
- **Red**: una query **de test** idéntica a la de `ListUsers` pero **sin** `WHERE tenant_id`,
  ejecutada en `InTenantTx(A)`, devuelve solo usuarios de `A` (la RLS sostiene aunque falte el
  filtro); y la query real, ejecutada con un `tenant_id` de `B` como parámetro pero en
  `InTenantTx(A)`, devuelve 0 filas (el filtro y la RLS se combinan, no se contradicen).

**T-B805 — Correcciones** que surjan de T-B801..T-B804. Toda falla es un bug crítico (principio
III): se corrige antes de cerrar la fase, con su test de regresión.

**Checkpoint Fase 8**: `make check` en verde; el test T-B801 imprime el conteo de rutas cubiertas
(= total de rutas) y 0 accesos cruzados, los dos como conteos reales junto con las verificaciones ejecutadas por tipo, `sentinel_checks` y `state_checks`, ambas mayores que 0 (Revisión del PR #16 y duodécima revisión, ver T-B801).

---

### Fase 9 — Robustez y operación

**Objetivo**: el sistema se puede operar: limpia lo vencido, expone salud y métricas, se
restaura sin perder los roles, y su rendimiento con muchas empresas (y con registros
concurrentes) está medido.

**Prueba independiente**: con 10.000 empresas cargadas, T-B910 reporta los targets de `plan.md`
§13 (decimotercera revisión) con su veredicto; borrar un rol de empresa y correr
`crm tenants reprovision-roles` restablece el acceso. Decimotercera revisión: antes decía "los
targets de §13 se cumplen"; cumplirlos pasa a ser condición para salir a producción, no para
cerrar la fase.

**T-B901 [T] — Limpieza periódica** · `data-model.md` §3.4, DD-25, ADR-001, plan §4.4
- **Red** (integración): sesiones y tokens vencidos hace > 30 días, mensajes terminales de > 30
  días y `login_throttles` de > 24 h sin bloqueo vigente se borran **como `crm_worker`**; nada
  vigente o reciente se borra; un `DELETE` de `crm_worker` sobre una sesión vigente afecta 0 filas
  (la política lo impide aunque el código se equivoque). Invitaciones:

  | Token `invitation` vencido hace > 30 días | ¿Se borra? |
  |---|---|
  | Abierto (sin usar ni revocar) de un usuario `invited` | **No** (DD-25); un `DELETE` directo como `crm_worker` afecta 0 filas |
  | Revocado por una reinvitación | Sí |
  | Usado (invitación aceptada) | Sí |
  | Revocado por desactivación | Sí |

  **Novena revisión**, caso diferido de T-B606 (HTTP + contrato): con un invitado cuya invitación venció hace 40 días, después de correr la limpieza, `GET /users` sigue informando su `invitation_expires_at` con esa fecha (DD-25).

  Tareas periódicas (tercera revisión, `outbox.PeriodicTask`):

  | Caso | Esperado |
  |---|---|
  | `Dispatcher` con una `PeriodicTask` falsa de `Every() = 1h` y reloj falso | corre una vez por hora; entre medio el `Dispatcher` sigue enviando mensajes |
  | Una tarea que devuelve error | log `ERROR` con `task=<Name()>`; el `Dispatcher` sigue y la tarea vuelve a correr en el próximo período |
  | Apagado (contexto cancelado) durante una tarea | la tarea termina con `context.Canceled`, su transacción hace `ROLLBACK`, log `INFO` (no `ERROR`) |
  | `identity.Cleanup` | limpia `sessions`, `user_tokens` y `login_throttles` con las queries de `internal/identity/store/cleanup.sql` |
  | Limpieza de `outbox_messages` terminales | con las queries de `internal/platform/outbox/store/worker.sql` (ningún archivo de `outbox` nombra tablas de `identity`) |

**T-B902 — Implementar la limpieza** (tercera revisión: repartida por dueño de las tablas, ADR-001).
`identity.Cleanup` satisface `outbox.PeriodicTask` (una vez por hora) con sus queries en
`internal/identity/store/cleanup.sql`; la limpieza de mensajes terminales es parte del
`Dispatcher`, con sus queries en `internal/platform/outbox/store/worker.sql`; `internal/app`
registra las tareas. Las cuatro rutas de sistema ya están en `queryrules.DefaultExceptions`
(T-B112).

**T-B903 [T] — `/readyz` y métricas** · plan §12
- **Red**: base caída → `503 {"status":"unavailable"}`; versión de migración de la base ≠ la
  embebida → `503`; ok → `200`; `/debug/vars` solo escucha en `METRICS_ADDR` y expone las
  métricas de §12.1 (incluidas `signup_email_exists_total`, `csrf_rejected_total`,
  `signup_lock_timeout_total`, `http_client_canceled_total`, `set_role_retry_total` y, desde la
  quinta revisión, `outbox_delivery_errors_total{cause}` y `outbox_deferred_total`, ADR-024);
  `tenants_total`, `tenant_roles_total` (roles `crm_t_*` del clúster) y `tenant_roles_missing`
  (empresas sin rol), muestreadas como `crm_worker` con las queries de
  `internal/tenant/store/provisioning.sql` (duodécima revisión: antes `tenant_roles_total` era la
  cantidad de empresas, y un rol faltante no se veía; plan §12.4).
  - **`/readyz`** (duodécima revisión, plan §12.2). Integración contra PostgreSQL 18; los casos que bloquean o revocan algo son secuenciales (sin `t.Parallel()`) y restauran en `t.Cleanup`:

    | Caso | Esperado |
    |---|---|
    | Base migrada; `expected` = `migrations.ExpectedVersion(migrations.FS)` | `200 {"status":"ok"}` con `no-store` |
    | `expected` = versión real + 1 (binario más nuevo que la base) y real − 1 (base más nueva) | `503 {"status":"unavailable"}`; log `WARN` `event=readiness_failed`, `reason=schema_mismatch`, `db_version`, `expected_version`; ninguna versión en la respuesta |
    | Base caída (runner contra un puerto cerrado) | `503`, `reason=unavailable` |
    | `public.goose_db_version` con `LOCK TABLE … IN ACCESS EXCLUSIVE MODE` en otra transacción del test | `503`, `reason=timeout`, antes de 3 s (el plazo es 1 s, incluida la espera de una conexión del pool) |
    | `REVOKE SELECT (version_id) ON public.goose_db_version FROM crm_auth` (el estado de una base sin la migración `00009`) | `503`, nunca `500`; log `ERROR` `reason=privilege` con `security_event=rls_violation` (INV-19 precisada) |
    | El cliente corta la conexión durante el chequeo | como §9.2: `499`, `INFO` `client_canceled`; sin `WARN` ni `ERROR` |
    | `db.SchemaVersion` como `crm_auth` | igual a `GetDBVersion` del provider de goose como `crm_owner` |
    | `db.SchemaVersion` con la tabla vacía (en una transacción del test: `DELETE` como `crm_owner`, `SET LOCAL ROLE crm_auth`, llamada, `ROLLBACK`) | `ok=false`; el handler lo responde como `503` `reason=schema_unknown` |
    | `SELECT max(version_id) FROM public.goose_db_version` como `crm_app` sin `SET ROLE`, `crm_worker`, `crm_signup` y un `crm_t_*` | `42501` en los cuatro |
    | Privilegios de los roles de sistema (T-B109 ampliado al esquema `public`; Red: hoy el snapshot solo mira `app`) | `crm_auth`: además de lo de `data-model.md` §3.4, `USAGE` en `public` y `public.goose_db_version.version_id:SELECT`; `crm_worker`, `crm_signup`, `crm_app` y `PUBLIC`: nada en `public`. Las funciones `SECURITY DEFINER` siguen siendo solo `provisioning.provision_tenant_role` (T-B107 sin cambios, INV-08) |
    | `migrations.ExpectedVersion` | con `migrations.FS`, igual a la versión que registra el `Up` del harness; con un `fstest.MapFS` sin `.sql` o con un nombre sin número, error |

    Mutaciones: comparar con `<` en lugar de `≠` → falla la fila de base más nueva; quitar el plazo de 1 s → falla la fila del `LOCK`; responder `500` ante `db.ErrPrivilege` → falla la fila del `REVOKE`.
  - **Métricas que leen la base** (duodécima revisión, plan §12.1): nunca se consultan durante un scrape.

    | Caso | Esperado |
    |---|---|
    | `outbox.Stats.Run` con pendientes de `A` y `B` y mensajes terminales, reloj falso | `outbox_pending` = cantidad de pendientes; `outbox_oldest_pending_seconds` = reloj − `created_at` del pendiente más viejo, **calculado al leer** `/debug/vars` (avanzar el reloj sin correr la tarea lo aumenta); 0 sin pendientes |
    | `tenant.RoleInventory.Run`, test secuencial: se borra (como superusuario) el rol de una empresa del fixture, se corre la tarea, se vuelve a llamar a `provision_tenant_role` y se corre otra vez | `tenant_roles_missing` sube en 1 y `tenant_roles_total` baja en 1; después, los dos vuelven a su valor; `tenants_total` = filas de `tenants` de la base del paquete |
    | Antes de la primera muestra, o cuando la última falló (base caída) | los cinco gauges valen `-1`; log `ERROR` `task=<Name()>` (T-B901); `GET /debug/vars` responde sin esperar a la base (el test lo acota en 1 s) |
    | `Every()` de las dos tareas | 60 s |
    | Queries nuevas | `PendingStats`, `CountTenants` y `CountTenantsWithoutRole` figuran por nombre en `queryrules.DefaultExceptions` (T-B112 falla si falta una); `CountTenantRoles` solo lee `pg_catalog` y no necesita excepción |
  - **Servidor de métricas** (duodécima revisión; se adelanta al paso 0 de esta fase, ver "Estado de la implementación"). Tests de `internal/app` sobre el handler real, sin red:

    | Caso | Esperado |
    |---|---|
    | `app.NewMetricsServer(cfg)` | `Addr` = `cfg.MetricsAddr`; `Handler` no nil y distinto de `http.DefaultServeMux`; los timeouts de `NewServer` (plan §10.3); sin `TLSConfig` |
    | `GET /debug/vars` en su handler | `200` JSON con las variables publicadas (al menos `cmdline`, `memstats` y las de plan §12.1 que ya existan) |
    | Cada ruta de `chi.Walk` sobre `app.BuildAPIRouter` (parámetros reemplazados por un UUID) con su método; `GET /healthz`, `GET /readyz`, `GET /` | `404` del mux de métricas (`Content-Type` distinto de `application/problem+json`), nunca la respuesta de la API, de ops ni de la SPA |
    | `POST /debug/vars` | `405` |
    | Una ruta que el test registra en `http.DefaultServeMux` (sonda) | `404`: el handler de métricas no delega en el mux global (donde el `init` de `expvar` registra `/debug/vars` y donde caería `net/http/pprof`) |
    | `GET /debug/vars` en el mux raíz (`NewRootHandler` con el router real y la SPA *stub*) | llega a la SPA (el *stub* lo registra); la respuesta no contiene `"memstats"` ni `"cmdline"` |
    | `app.NewServer(cfg, nil)` | error, antes de escuchar (con `Handler` nil, `net/http` usaría `http.DefaultServeMux`, que en este binario ya expone `/debug/vars`) |
    | `crm serve` (función `run`) con `METRICS_ADDR` ocupado por un listener del test y `HTTP_ADDR` libre | no arranca: error que nombra `METRICS_ADDR` |

    Mutaciones (se aplican, el caso falla, se restauran): el handler de métricas monta un router de la API en `/api/` o registra `/healthz` → falla la fila de rutas; `Handler: nil` en `NewMetricsServer` → falla la fila de `app.NewMetricsServer(cfg)` (chequeo explícito `srv.Handler != nil`); el mux privado delega en `http.DefaultServeMux` (p. ej. `mux.Handle("/", http.DefaultServeMux)`) → falla la fila de la sonda registrada en el `http.DefaultServeMux` original; `NewRootHandler` registra `/debug/vars` → falla la fila del mux raíz; en `serve.go`, los listeners intercambiados entre las dos llamadas a `app.Serve` → falla la regla (4) de T-B801. *(Corregido por el desarrollador en `8ca9dfb` y ratificado en la decimocuarta revisión, parte B: la sonda detecta la delegación en el mux global, no un `Handler` nil.)*
  - `/readyz` sigue en el mux raíz (`HTTP_ADDR`, plan §12.2), nunca en el servidor de métricas: `app.ReadinessHandler` reemplaza a `app.ReadinessPlaceholder()` en `RootDeps.Readiness` sin cambiar ninguna regla del guard de T-B801.

**T-B904 — Implementar `/readyz` y `expvar`**. Duodécima revisión:
- **Servidor de métricas**: lo arma `internal/app` (plan §11.1, §12.1): `app.NewMetricsServer(cfg)` con un `http.ServeMux` propio que solo registra `GET /debug/vars` → `expvar.Handler()`, sin la cadena común; `app.NewServer` rechaza un handler nil. `serve.go` solo lo invoca: escucha `HTTP_ADDR` y después `METRICS_ADDR` antes de arrancar el worker (el error nombra la variable) y llama a `app.Serve` una vez por servidor, con el par de la regla (4) de T-B801. Si una de las dos llamadas a `app.Serve` termina con error mientras la otra corre, `crm serve` cancela el contexto común (se apagan el otro servidor y el worker) y devuelve ese error. Las métricas se publican en el paquete que las produce (como `login_failed_total` en `identity`): `cmd/crm` no importa `expvar` ni `net/http` (regla (2) de T-B801).
- **`/readyz`**: migración `00009_readiness_schema_version.sql` (`GRANT USAGE ON SCHEMA public` y `GRANT SELECT (version_id) ON public.goose_db_version` a `crm_auth`; el `Down` los revoca; `data-model.md` §3.5, §6); `migrations.ExpectedVersion`, `db.SchemaVersion` y `app.ReadinessHandler` (plan §11.1, §12.2), que reemplaza a `app.ReadinessPlaceholder()` en `RootDeps.Readiness`. `serve.go` calcula la versión esperada al arrancar con `migrations.ExpectedVersion(migrations.FS)`; si falla, no arranca.
- **Métricas que leen la base**: `outbox.Stats` (query `PendingStats` en `internal/platform/outbox/store/worker.sql`) y `tenant.RoleInventory` (`CountTenants`, `CountTenantsWithoutRole` y `CountTenantRoles` en `internal/tenant/store/provisioning.sql`; el nombre del rol se deriva igual que en `provision_tenant_role`, y la fila de T-B903 que borra un rol lo verifica), registradas por `internal/app` como tareas del `Dispatcher` (T-B902). Los nombres nuevos sobre `outbox_messages` y `tenants` se agregan a `queryrules.DefaultExceptions` en el mismo cambio (plan §4.4). No hace falta ninguna regla nueva de `queryrules` ni de `reporules`: la lectura de la versión es SQL constante de `platform/db` y no toca tablas de empresa; lo que la acota es el test de privilegios de T-B109 ampliado al esquema `public`.

**T-B905 — Benchmark con 10.000 empresas** · R-2, R-3, R-15, R-17, ADR-005, DD-33, DD-34, INV-26
- Script de carga (test con build tag `bench`, fuera de `make check`) que aprovisiona 10.000
  empresas en un contenedor con la versión exacta de producción y mide p95 de: `SET LOCAL ROLE`
  (incluida la lectura de catálogo de DD-34, que va en el mismo viaje), `GET /me`,
  `GET /tenant/logo` con `304`, `POST /auth/login`, `POST /auth/signup` y el tiempo de conexión de
  `crm_app`.
- **Registros concurrentes** (tercera revisión, DD-33): con los 10.000 roles creados, tandas de
  **10** y de **50** registros simultáneos. Se mide la duración de la transacción de registro con
  el hash de contraseña precalculado (argon2 fuera de la medición), que acota por arriba el tiempo
  que se retiene el lock de `crm_tenant`. Target: **p95 < 250 ms y 0 `503` con 10 concurrentes**;
  con 50 se reporta la cantidad de `503`.
- Al final de la corrida se reporta `set_role_retry_total` (esperado: 0; cualquier valor mayor se
  analiza con el runbook de plan §12.3).
- Comparar con `plan.md` §13. **Si algún target no se cumple, frenar y volver al arquitecto** (se
  reabre ADR-005; opciones ya analizadas en research R-04c y R-28).
- **Decimotercera revisión**: ejecutada el 2026-10-08 (corrida 1; ver "Estado de la
  implementación"). El target de registros concurrentes medía la espera en el lock más la
  retención, no la retención: queda como dato reportado, sin target. Los targets nuevos y el
  desglose los mide T-B910, que reemplaza este test y quita su `t.Fatal` por `registration_tx_10`.

**T-B906 [T] — Reaprovisionamiento de roles** · plan §12.4, DD-33 (R-d)
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | Con dos empresas, se borra el rol de `A` (como superusuario del contenedor) | los requests de `A` fallan con `500` y log que nombra el rol; `crm tenants reprovision-roles` recrea el rol y sus membresías; los requests de `A` vuelven a funcionar; `B` nunca se ve afectada |
  | Correrlo de nuevo | no cambia nada (idempotente) |
  | Tres empresas sin rol; la del medio falla (forzado con un *hook* de test en el paso por empresa) | la corrida sigue: las otras dos quedan con su rol (cada una en **su propia transacción**, ya confirmada); `ReprovisionReport{Tenants: 3, Failed: [<id del medio>]}`; el comando sale con código ≠ 0 y nombra el id que falló |
  | Dos ejecuciones simultáneas | la segunda termina enseguida con "otra reprovisión en curso" y código ≠ 0; la primera no se ve afectada |
  | Un registro (T-B303) lanzado mientras se reprovisionan 50 empresas | el registro tiene éxito: cada transacción de la reprovisión suelta el lock de `crm_tenant` al terminar |

**T-B907 — Implementar `crm tenants reprovision-roles` y `tenant.Service.Reprovision`** (plan
§11.1, §12.4): lista `tenants.id` como `crm_worker` con la query de
`internal/tenant/store/provisioning.sql` (plan §4.4) y llama a `provision_tenant_role` como
`crm_signup` en **una transacción por empresa**; durante toda la corrida sostiene un *advisory
lock* de sesión con una clave constante declarada en `internal/tenant`. Como el lock de sesión
necesita una conexión dedicada y las conexiones las maneja `platform/db`, la operación que lo
toma vive en `platform/db`: si hace falta una firma nueva, el desarrollador la propone en el PR
de la fase y se agrega a plan §11.1 en el mismo cambio (matriz §16).

**T-B908 [T] — Apagado ordenado** · plan §9.4, research R-27
- **Red**: SIGTERM con un request en curso y un mensaje en envío → el request termina, el mensaje
  queda `sent` o `pending` (nunca a medio actualizar), el proceso sale con código 0 antes del
  timeout de apagado. Tercera revisión: si el apagado cancela el envío, el mensaje queda `pending`
  con `attempts`, `next_attempt_at` y `last_error` sin cambios, log `INFO` `outcome=canceled`; un
  request cuyo contexto cancela el propio servidor (no el cliente) recibe `503`; en todo el
  apagado no hay logs `ERROR` por cancelaciones. Quinta revisión (DD-35): si el envío termina con
  éxito durante el apagado, el mensaje queda `sent` (no se reenvía al volver a arrancar), y el
  proceso espera un envío en curso hasta `outbox.SendBudget` antes de salir. Duodécima revisión: la
  misma señal apaga también el servidor de métricas (deja de atender al empezar el apagado y no
  espera al worker), sin logs `ERROR` por su cierre, y el proceso sale con código 0.

**T-B909 — Implementar el apagado ordenado del servidor y del worker**. Quinta revisión (DD-35): el timeout de apagado es ≥ 25 s (`outbox.SendBudget` + 5 s), porque go-mail no corta una conversación SMTP en curso al cancelarse el contexto.

**T-B910 — Re-medición con 10.000 empresas: retención del lock, ráfagas y desglose** · R-2, R-3, R-15, R-17, ADR-005, DD-33 (R-b, R-e), DD-34, INV-26 · decimotercera revisión
- **Alcance**: solo código de test en `internal/testsupport/perfbench/` (build tag `bench`, fuera de `make check`). Reemplaza a `TestPhase9Benchmark` de T-B905 y conserva sus mediciones: `registration_tx_10` y `registration_tx_50` se siguen reportando, sin target. No cambia el código de producción, `lock_timeout`, el pool de runtime, los targets ni el diseño. Si algo no se puede medir sin tocar producción, se reporta "no medido" y se sigue.
- **Entorno**:
  - El de la corrida 1: imagen por digest, `server_version` 18.6 verificada, 10.000 empresas con `Register` real, hash precalculado salvo en login y signup HTTP.
  - La medición usa un pool propio del bench como `crm_app`, con `pool_max_conns=8` **explícito** en el DSN.
  - En `ConnConfig.Tracer` va un tracer del bench que implementa `pgx.QueryTracer` y `pgxpool.AcquireTracer`. En pgx v5.11, `BEGIN` y `COMMIT` pasan por `Conn.Exec` y también se trazan; pgxpool usa el `AcquireTracer` si el tracer de la conexión lo implementa.
  - El log registra digest, `server_version`, Go, SO/arquitectura, CPU, memoria de Docker y `pool_max_conns`.
- **Instrumentación**:
  - Id de muestra: el bench lo pone en el contexto antes de llamar a `Register`. El tracer registra por evento el id de muestra, el PID del backend, una etiqueta y tiempos monotónicos.
  - Etiquetas: el nombre de sqlc (`-- name: X`); `set_role:crm_signup`, `set_role:crm_auth` y `set_role:tenant`, por el texto de `setRole`; `begin`, `commit` y `acquire`.
  - Intervalos por muestra:
    - `pool_wait`: lo que tarda el `acquire`;
    - `pre_callback`: del fin del `acquire` al fin de `set_role:crm_signup`;
    - `provision`: la sentencia `ProvisionTenantRole`, que con contención incluye la espera por el lock;
    - **`hold`**: del inicio de `ProvisionTenantRole` al fin del `commit`. Es la cota superior de la retención, porque incluye el `CREATE ROLE` que va antes del `GRANT`;
    - `callback`: como en la corrida 1;
    - `end_to_end`: de la llamada a `Register` a su retorno.
  - Autocontroles (el test falla si no se cumplen): toda sentencia de una muestra tiene etiqueta conocida y el id de muestra; cada muestra tiene exactamente un `begin`, un `ProvisionTenantRole` y un `commit`; en M-2, los `hold` de muestras distintas no se solapan. (Decimocuarta revisión, parte B, *Accepted*, aprobada por el usuario el 2026-10-08.) Además, cada muestra confirmada tiene exactamente las 14 etiquetas de la tabla M-2 de las corridas reportadas (`acquire`, `begin`, `set_role:crm_signup`, `SetSignupLockTimeout`, `ProvisionTenantRole`, `set_role:tenant`, `GetUserEmail`, `InsertTenant`, `InsertFirstAdmin`, `InsertVerificationToken`, `InsertMessage`, `InsertSession`, `InsertAudit` y `commit`), una vez cada una. Una muestra rechazada (`503`) tiene las etiquetas hasta `ProvisionTenantRole` y un `ROLLBACK`, sin `commit`. En las corridas reportadas, M-2 tiene n = 100 en cada una de las 14, así que sus resultados no cambian. (Decimoquinta revisión, *Accepted*.) Una muestra cuyo error no es `db.ErrUnavailable` (el que el registro traduce a `503`) hace fallar el autocontrol aunque sus etiquetas tengan la forma de una rechazada. La comparación es con `errors.Is`, así que el error envuelto vale. Además de los casos de la decimocuarta revisión (falta o duplicado de cada una de las 14 etiquetas; rechazada con `commit` o `set_role:tenant` de más), el test sintético del autocontrol cubre estos, que el autocontrol tiene que rechazar: una rechazada **sin** `rollback` (las cinco etiquetas hasta `ProvisionTenantRole` y nada más); una rechazada con `commit` **en lugar de** `rollback`; y las etiquetas de una rechazada con un error distinto de `503` (`db.ErrCanceled`, `db.ErrPrivilege` y un error sin centinela). Control de precisión: las etiquetas de una rechazada con `fmt.Errorf("…: %w", db.ErrUnavailable)` se aceptan. Mutaciones (se aplican al autocontrol, el caso falla y se restauran): aceptar cualquier error como rechazo → fallan los tres casos de error distinto de `503`; no exigir `rollback` en una rechazada → falla "sin `rollback`"; aceptar `commit` o `rollback` como cierre de una rechazada → falla "con `commit` en lugar de `rollback`".
- **Mediciones**:

  | Id | Qué | Cómo | Se reporta |
  |---|---|---|---|
  | M-1 | Curva de escala | Durante la carga de las 10.000, por bloque de 1.000 registros | p50/p95 de `hold`, `provision`, `set_role:tenant`, `pre_callback` y `callback` por bloque; duración de cada bloque |
  | M-2 | Registro aislado con 10.000 roles | 100 `Register` secuenciales después de la carga, sin otra actividad | p50/p95/máx de cada intervalo y de cada sentencia etiquetada |
  | M-3 | Cuerpo de `provision_tenant_role` | 50 transacciones por el pool de superusuario: `SET LOCAL ROLE crm_provisioner`; luego `CREATE ROLE`, `GRANT crm_tenant … WITH INHERIT TRUE, SET FALSE` y `GRANT <rol> TO crm_app WITH INHERIT FALSE, SET TRUE`, con los mismos atributos que la función y cada uno medido; `ROLLBACK` | p50/p95 por sentencia (aproximación: sin plpgsql ni `SECURITY DEFINER`) |
  | M-4 | Primer uso en otra conexión después de un registro | 20 veces: el bench toma 7 conexiones del pool de medición con `Acquire` y corre un `Register` (usa la 8.ª). En cada una de las 7 abre una transacción, mide dos veces seguidas el `setRole` de `crm_auth` (mismo texto que `platform/db`): la primera y la "caliente". Hace `ROLLBACK` y la libera. Además, 20 `GET /api/v1/me` por el router real, cada uno inmediatamente después de un registro | p50/p95/máx de la primera y de la caliente (140 muestras cada una); p95 del `GET /me` posterior a un registro |
  | M-5 | Ráfagas | 10 y 50 `Register` simultáneos (barrera como en la corrida 1), **5 repeticiones** de cada una. Entre repeticiones se espera a que el pool no tenga conexiones tomadas. Durante cada ráfaga de 50, una goroutine hace `GET /api/v1/me` secuenciales por el router real (mismo pool) desde la barrera hasta que vuelve el último `Register` | Por tamaño: muestras, cantidad de `503` y p50/p95/máx de `end_to_end`, `pool_wait`, `provision`, `hold` y `callback`. Espera estimada en el lock = `provision` − p50 de `provision` en M-2. `GET /me` durante la ráfaga: muestras y p50/p95/máx |
  | M-6 | Lo de la corrida 1 | Mismo método que T-B905 | Los mismos ocho valores; para `SET LOCAL ROLE`, además, las 10 muestras de calentamiento por separado; `set_role_retry_total` |

- **Corridas**: dos completas, cada una con un contenedor nuevo. Cada target se evalúa en las dos. No se agregan corridas para desempatar ni se repite una buscando aprobar.
- **Targets** (`plan.md` §13, decimotercera revisión). El test falla si alguno no se cumple en alguna de las dos corridas:

  | Id | Target |
  |---|---|
  | T-1 | `hold` de M-2: p95 < 140 ms |
  | T-2 | Ráfaga de 10 (M-5): 0 `503` en las 50 muestras |
  | T-3 | M-6, p95: `GET /me` < 50 ms, logo `304` < 50 ms, login < 400 ms, signup < 1000 ms |
  | — | `set_role_retry_total` = 0 (si no, runbook de plan §12.3) |

- **Reglas que se reportan sin hacer fallar el test** (línea `BENCH rule <id> triggered=<bool>`):

  | Id | Condición | Consecuencia (plan §18, decimotercera tanda) |
  |---|---|---|
  | D-a | Algún `503` con 50 simultáneos | Solo se reporta (DD-33 R-a) |
  | D-b | `GET /me` durante la ráfaga de 50: p95 > 1 s | Se le propone al usuario un semáforo de registros en el proceso |
  | D-c | M-4: primer `setRole` después de un registro con p95 > 250 ms | Volver al arquitecto |
  | D-d | M-1: el p95 de `hold` del bloque 9.001–10.000 dividido el del bloque 4.001–5.000 da > 2,5 | Volver al arquitecto (crecimiento más que lineal) |

- **Reporte**: va en la entrada de la Fase 9 de "Estado de la implementación": una tabla por medición y por corrida, y el veredicto por target y por regla. El desarrollador no decide ni cambia el diseño. Si T-1, T-2 o T-3 no se cumplen, o se dispara D-c o D-d, completa igual el checkpoint de la fase y lo reporta.
- **Resultado** (decimocuarta revisión, *Accepted*, aprobada por el usuario el 2026-10-08): T-1, T-2, T-3 y `set_role_retry_total` = 0 en las dos corridas; D-a a D-d sin disparar. Los números están en "Estado de la implementación" (entrada de la Fase 9) y en plan DD-33. **Si se repite** (al cerrar P-1, contra una instancia descartable de la clase de producción; plan §12.4):
  - alcanzan M-1 y M-2;
  - el bench tiene que aceptar un DSN externo (código de test, build tag `bench`);
  - sin superusuario, M-3 queda "no medido";
  - además del D-d con p95, se reportan el cociente de p50 de los mismos bloques y la pendiente de M-1 por mínimos cuadrados, que salen del CSV del tracer. En la corrida 1, el D-d con p95 dio 1,46 por un denominador atípico; el de p50, 1,92.

**T-B911 [T] — Tests de `runServe`: falla de un servidor y espera del worker** · T-B904, T-B908, T-B909, DD-35, plan §9.4 · decimotercera revisión
- **Costura**: `env` (`cmd/crm/main.go`) suma `listen func(ctx context.Context, network, address string) (net.Listener, error)`. `run` lo inicializa con `(&net.ListenConfig{}).Listen`, y `runServe` escucha `HTTP_ADDR` y `METRICS_ADDR` solo con `e.listen` (regla (4) de T-B801). Nada más cambia en `runServe`.
- **Qué error devuelve** (decimoctava revisión del plan; observación del PR #31): `runServe` garantiza el error del primer servidor que falla (o el del bind de `METRICS_ADDR`), no el de los dos, porque si el otro falla mientras se cancela `serverCtx`, `http.Server.Serve` ve el apagado y devuelve `ErrServerClosed`, que `app.Serve` traduce a `nil`; se acepta porque ese error es posterior al que disparó el apagado y no cambia qué hacer, y ningún test lo afirma.
- **Red** (integración en `cmd/crm`, contra el PostgreSQL del harness, con un SMTP de prueba propio del test y sin `t.Parallel()`):

  | Caso | Esperado |
  |---|---|
  | El `listen` del test envuelve listeners reales. Con los dos servidores atendiendo, el `Accept` de `HTTP_ADDR` pasa a devolver un error permanente | `runServe` vuelve antes de `app.ShutdownTimeout` con un error que envuelve el del `Accept` (`errors.Is`). Después, `METRICS_ADDR` no acepta conexiones y el `Dispatcher` terminó |
  | Lo mismo con el `Accept` de `METRICS_ADDR` | Simétrico: `HTTP_ADDR` deja de aceptar, el worker terminó y `runServe` devuelve el error |
  | Se cancela el contexto (equivalente a SIGTERM) con un mensaje del outbox en envío, contra un SMTP de prueba que acepta la conexión y retiene la conversación hasta que el test lo libera (menos que los 5 s por etapa de DD-35) | `runServe` **no** vuelve mientras el SMTP retiene (se verifica durante al menos 500 ms). Al liberarlo, vuelve con `nil` antes de `app.ShutdownTimeout`. El mensaje queda `sent` o `pending`, nunca a medio actualizar (T-B908) |
  | Se cancela el contexto sin trabajo en curso | `nil` |

- **Sonda de conexiones de runtime** (decimoquinta revisión, *Accepted*). Las cuatro filas verifican que, cuando `runServe` vuelve, no queda ninguna conexión del pool de runtime (en las filas 1 y 2 es parte de "el `Dispatcher` terminó"). El DSN del test lleva un `application_name` único por fila, y una conexión dedicada de superusuario, fuera del pool, cuenta las filas de `pg_stat_activity` con ese nombre. La sonda tiene dos fases, cada una observada con reintentos hasta un plazo (hoy 3 s), sin `sleep` fijo:
  - **Control positivo**, inmediatamente antes del disparador (el fallo del `Accept` o la cancelación del contexto): `count ≥ 1`. Si el plazo vence sin verlo, la fila falla, porque la sonda no ve las conexiones del proceso y la ausencia posterior no probaría nada. Para que haya una conexión en las cuatro filas sin depender del momento del worker, el arranque del test pide también `GET /readyz` en `HTTP_ADDR` y exige `200`: eso toma una conexión del pool de runtime, que el pool conserva ociosa. En las filas con SMTP, el worker además tiene una transacción abierta mientras el SMTP retiene.
  - **Desaparición**, después de que `runServe` vuelve: `count = 0` antes del plazo. `pgconn.Close` no espera a que termine el backend, que sale de `pg_stat_activity` un instante después: por eso no alcanza una lectura única.
  - El control positivo va antes del disparador, y no después de que `runServe` vuelve, porque a esa altura `count = 0` es el resultado correcto: una primera lectura en 0 no distingue "se cerró" de "nunca se vio".

- **Mutaciones** (se aplican, el caso falla y se restauran):
  - quitar el `stopServers()` después del `app.Serve` de la API → falla la fila 1 (el test acota la espera);
  - lo mismo con el de métricas → falla la fila 2;
  - quitar la espera de `workerDone` → falla la fila 3;
  - devolver `nil` en lugar de `serveErr` → fallan las filas 1 y 2;
  - (decimoquinta revisión) la sonda consulta un `application_name` distinto del que lleva el DSN → fallan las cuatro filas por el control positivo (sin él pasaban, porque la sonda veía 0 desde el principio);
  - (decimoquinta revisión) quitar el `defer pool.Close()` de `runServe` → fallan las cuatro filas en la desaparición.
- **Green**: las cuatro filas pasan. El guard de T-B801, con las reglas (4) y (5) nuevas, pasa sobre el código real y falla con sus mutaciones (e) a (i). `make check` en verde.

**Checkpoint Fase 9** (decimotercera revisión; antes decía "`make check` en verde + resultado de T-B905 reportado con los números"):
- `make check` en verde.
- La prueba independiente con `crm serve` real **sobre el HEAD final**: `/readyz` con migrate down/up, dos ciclos de muestreo después de borrar y restaurar un rol, y SIGTERM con un request en curso.
- T-B905 (corrida 1, ya reportada) y T-B910 reportada con su veredicto. El veredicto de T-B910 **no** bloquea el cierre de la fase: decide si 001 puede salir a producción con ADR-005 tal como está.

**Condición de salida a producción** (no es una condición de la fase; viene de ADR-005, consecuencia 1): T-1, T-2 y T-3 de T-B910 cumplidos en las dos corridas, sin que se disparen D-c ni D-d. Si no, tiene que estar implementado el ADR que reemplace a ADR-005, o una decisión del usuario que lo evite. **Cumplida** el 2026-10-08 (T-B910, dos corridas; decimocuarta revisión, *Accepted*, aprobada por el usuario el 2026-10-08). Desde entonces rigen el techo y los disparadores de plan DD-33 R-f y §12.4.

**T-B912 [T] — `tenant_id` y `user_id` en la línea de request** · plan DD-12 (enmienda), INV-38, §12.1, §12.3, P-6 · decimonovena revisión (*Accepted*, P-6; se agrega después del cierre de la Fase 9)
- Implementa: `backend-developer`, en `chore/001-logging-followups`. El código va en `internal/platform/httpx/middleware.go` (`SetLogPrincipal`, los ids en el estado del request y las claves en `Logging`) y en `internal/identity/middleware.go` (la llamada en `Authenticate`). No cambian `authz`, `ratelimit`, la cadena común (T-B204), `RootDeps`, `cmd/crm` ni `.golangci.yml`.
- **Firma** (plan §11.1): `func SetLogPrincipal(r *http.Request, tenantID, userID uuid.UUID)`. Anota los dos ids en el estado que `Logging` comparte con la cadena, el mismo de `SetRoute` y `SetLogLevel`. Es no-op fuera de `Logging`, y también si alguno de los dos es `uuid.Nil` (falla cerrada). `Logging` escribe `tenant_id` y `user_id` (texto canónico del UUID) solo si se anotaron, en los tres caminos de la línea: normal, `panic` y `499`. `identity.Authenticate` la llama con el `TenantID` y el `UserID` del `Principal`, después de que `ResolveSession` vuelve sin error y antes de `next`. Es su único llamador fuera de los tests (INV-38).
- **Red, `httpx`** (unitario: `Logging` con un logger que captura las líneas; en la fila del `panic`, con `Recover` afuera):

  | Caso | Esperado |
  |---|---|
  | `h` llama a `SetLogPrincipal(r, T, U)` y responde `200` | `tenant_id=T`, `user_id=U` |
  | `h` no la llama | La línea no tiene las claves `tenant_id` ni `user_id` (ausentes, no vacías) |
  | `h` la llama con `uuid.Nil` como empresa; en otro caso, como usuario | Sin ninguna de las dos claves |
  | `h` la llama dos veces con ids distintos | Los de la segunda llamada |
  | `h` la llama y hace `panic` | `500`, `ERROR`, con los dos ids |
  | `h` la llama y después llama a `WriteDBError` con `db.ErrCanceled` y el contexto del request cancelado | `499`, `INFO`, `event=client_canceled`, con los dos ids |
  | `h` la llama y responde `503` dentro de `WithStatusLogLevel(503, slog.LevelWarn, …)` | `WARN`, con los dos ids (DD-50 no cambia) |
  | `SetLogPrincipal` sin `Logging` alrededor | No hace `panic` y la respuesta no cambia |

- **Red, API** (integración en `internal/app`, con PostgreSQL real, `NewCommonMiddleware`, el router de la API y un logger que captura las líneas; los ids esperados salen del fixture, no de la respuesta):

  | Caso | Esperado |
  |---|---|
  | `GET /api/v1/me` con sesión válida | `200`; `tenant_id` y `user_id` de esa sesión |
  | `GET /api/v1/me` sin cookie, con una cookie inexistente y con la de una sesión revocada | `401`; sin las claves |
  | `POST /api/v1/users/invitations` con sesión de operador | `403` (`RequirePermission`); los ids del operador |
  | `POST /api/v1/users/invitations` de un admin con el cupo de su empresa agotado (DD-48) | `429`; `route=/api/v1/users/invitations` y el `tenant_id` de esa empresa (fila de plan §12.3) |
  | `POST /api/v1/auth/login` correcto, enviado con la cookie de otra sesión válida | `200`; sin las claves (ruta pública: la sesión nueva no autentica ese request) |
  | `POST /api/v1/auth/password-reset` con la cookie de una sesión válida del mismo email | `202`; sin las claves |
  | `POST /api/v1/auth/logout` con sesión válida | `204`; sin las claves |
  | `GET /healthz` y `GET /` (la SPA del test) con una cookie válida | Sin las claves |
  | Todas las filas anteriores | Ninguna línea del request contiene el valor de la cookie, el `SessionID` ni el email |

- **Mutaciones** (se aplican, el caso falla y se restauran):
  - sin la llamada en `Authenticate` → fallan las filas de `/me` con sesión, del `403` y del `429`;
  - la llamada en `authz.RequirePermission` en lugar de `Authenticate` → falla la fila de `/me` con sesión (esa ruta no usa `RequirePermission`);
  - `Logging` escribe las dos claves siempre, vacías si no se anotaron → fallan las filas "sin las claves";
  - sin el chequeo de `uuid.Nil` → falla la fila de `uuid.Nil`.
- **Green**: pasan las dos tablas y las mutaciones; `make check` en verde, sin cambios en `depguard`.
- **Refactor**: si el nombre `routeHolder` ya no describe lo que guarda, se renombra (no está exportado). Se corrige el comentario de `Logging` para que liste los campos reales (DD-12), incluidos `ip`, `event` y los dos ids.
- Mismo PR: la entrada de estado reporta las mutaciones, cada una con el caso que falla. El texto del plan (§11.1, §12.1, INV-38) ya va en el commit de diseño.

---

### Fase 10 — Endurecimiento tras la auditoría de seguridad (decimosexta revisión, *Accepted*)

**Objetivo**: cerrar los candidatos de la auditoría de `b945373` que se arreglan ([`revision-16-auditoria.md`](revision-16-auditoria.md)): revalidación del actor bajo el lock de la empresa (DD-44), cupo del hasher antes de la conexión del pool (DD-45), cupos de invitación (DD-48), cupo global de registros (DD-49) e invitar con el email verificado (DD-46, opción B). DD-47 (reserva de un email por invitación) es riesgo aceptado y no tiene tareas.

**Prueba independiente** (`crm serve` real con Compose y `TRUSTED_PROXIES=127.0.0.1/32`, para elegir la IP con `X-Forwarded-For` de documentación):
- un admin recién registrado invita y recibe `403 email_not_verified`; pide el reenvío de la verificación 3 veces (`202`, 3 emails nuevos en Mailpit) y el 4.º da `429 rate_limited` con `Retry-After`, sin email nuevo; confirma su email con el último enlace, invita y recibe `201` (solo con DD-46);
- el mismo admin sigue invitando con emails nuevos: 8 invitaciones más dan `201` y la 9.ª da `429 rate_limited` con `Retry-After` (la ráfaga de 10 de la empresa ya contó el `403 email_not_verified` y el primer `201`: DD-48 cuenta éxitos y rechazos);
- 31 registros con body inválido desde 31 IPs distintas: el 31.º da `429` y `signup_global_limited_total` = 1 en `/debug/vars`;
- con dos admins A y B, B baja a A y el siguiente request de A a `/users` da `403`.

La concurrencia de DD-44 y DD-45 la prueban T-B1001 y T-B1003; no se reproduce a mano.

**T-B1001 [T] — Revalidación del actor bajo el lock de la empresa** · FR-005, FR-008, INV-10, INV-11, INV-12, INV-35, DD-40, DD-44
- **Red** (integración contra PostgreSQL real, con el mecanismo E de T-B604). Una transacción del test, `T_B`, toma `LockUsersTenant` y aplica la baja del actor A con las queries de `store`. El test sondea `pg_blocking_pids` cada 10 ms, con un contexto de 20 s, hasta ver la operación de A bloqueada por `T_B`; después `T_B` hace `COMMIT`. La empresa tiene dos admins activos, A y B. El `Principal` de A sale de una sesión real (`CreateSession`) y se resolvió **antes** de la baja:

  | Caso | Esperado |
  |---|---|
  | S1 `T_B` baja a A a `operator`; A, con su `Principal` viejo, hace `ChangeRole(A → admin)` | `authz.ErrForbidden`; A sigue `operator`; la operación de A no deja auditoría. Hoy A vuelve a `admin` (Red) |
  | S2 `T_B` desactiva a A (estado, sesiones y tokens, como `Deactivate`); A hace `Reactivate(A)` | `identity.ErrUnauthenticated`; A sigue `disabled`; sin auditoría. Hoy A vuelve a `active` (Red) |
  | S3 `T_B` baja a A; A hace `Invite(email nuevo, admin)` | `authz.ErrForbidden`; ningún usuario, token, mensaje ni auditoría nuevos |
  | S4 `T_B` desactiva a A; A hace `Deactivate(B)` | `ErrUnauthenticated`; B sigue `active` |
  | S5 (secuencial) A cierra sesión (`Logout`) y después, con el `Principal` de esa sesión, hace `ChangeRole` de un operador | `ErrUnauthenticated`; sin cambios |
  | S6 `Principal` con `SessionID = uuid.Nil` | `ErrUnauthenticated` en las cuatro operaciones (falla cerrada) |
  | S7 control: A vigente | las cuatro operaciones responden como en T-B601, T-B603 y T-B604 |
  | S8 orden: A, ya degradado, invita el email de un usuario de **otra** empresa | `authz.ErrForbidden`, no `ErrEmailTaken` (la revalidación va antes de buscar el email) |
  | S9 último admin (M-D1): `T_B` baja a A a `operator` (A se bajó a sí mismo); B, con su `Principal` vigente, hace `ChangeRole(B → operator)` y el sondeo espera la operación de **B** | `ErrLastAdmin` (B pasa la revalidación y es el único admin activo); B sigue `admin`; la operación de B no deja auditoría |
  | S10 último admin (M-D1): `T_B` desactiva a A (estado, sesiones y tokens, como `Deactivate`); B hace `Deactivate(B)` y el sondeo espera la operación de B | `ErrLastAdmin`; B sigue `active` con su sesión vigente; sin auditoría |
  | H1 (HTTP, router real, `httptest.NewRecorder`) A manda `PUT /users/{A}/role` con `{"role":"admin"}` y un body que se bloquea en su primer `Read` y avisa por un canal; mientras tanto, B baja a A por HTTP (`200`); el test libera el body de A | `403 forbidden` (validado contra el contrato); A sigue `operator`. Control: un request nuevo de A a `GET /users` da `403` |
  | H2 (HTTP) A manda `POST /users/{A}/reactivate`. Como `reactivate` no lee body, lo retiene un `TxRunner` de prueba que, armado antes del request, frena la primera `InTenantTx` (la del servicio: `Authenticate` usa `InSystemTx`), ya pasados `Authenticate`, `RequirePermission` y los cupos de DD-48, y avisa por un canal; mientras tanto, B desactiva a A por HTTP (`200`); el test libera la transacción de A | `401 unauthenticated` con la cookie borrada (contrato); A sigue `disabled` |

  Cada caso concurrente corre una sola vez, porque el mecanismo es determinista.

  **Cambian tests existentes**: `TestRoleChangesAndLastAdmin` afirmaba el hueco. En las líneas 292 y 295, con `p` ya bajado a operador, esperaba `ErrLastAdmin` y un ascenso propio exitoso. Ahora las dos esperan `authz.ErrForbidden`, y el test vuelve a ascender a `p` con el `Principal` de `u` (admin activo desde la aceptación). `usersFixture` arma el `Principal` con `SessionID = company.Rows["sessions"]`. Si un test adelanta el reloj falso más allá de la vida de esa sesión y después administra usuarios, crea otra sesión con `CreateSession`. También cambian, porque la revalidación va antes de la regla del último administrador y no acepta sesiones revocadas (aclaración del 2026-10-14): `TestConcurrentUserOperations`, donde en `demote` y `deactivate` el administrador que pierde la carrera recibe `authz.ErrForbidden` y `ErrUnauthenticated` en lugar de `ErrLastAdmin` (la cantidad de éxitos y la invariante de último administrador no cambian; el `Principal` del invitado sale de `AcceptInvitation`, con su sesión), y `TestAdministratorSelfDeactivationAndRestoration`, donde la autodesactivación revoca la sesión del fixture (INV-11) y el administrador restaurado actúa con una sesión nueva de `CreateSession`.
- **Mutaciones** (se aplican, el caso falla y se restauran): quitar la revalidación de `withManagedUser` → S1, S2, S4; revalidar antes de `LockUsersTenant` → S1, S2 (la lectura todavía ve a A como admin); revalidar solo el rol → S2, S4, S5; quitarla de `Invite` → S3, S8; quitar el mapeo de `writeUserError` → H1, H2 (`500`); quitar `protectLastAdmin` de `setUserRole` → S9 (B queda `operator`, sin admins activos); quitarlo de `Deactivate` → S10; quitar `LockUsersTenant` de `withManagedUser` → S9, S10 (la operación de B no espera a `T_B` y el sondeo vence).
- **Green**: pasa la tabla.

**T-B1002 — Implementar DD-44**. `requireActor` y `sessionValid` (plan DD-44; la regla de sesión vigente pasa a ser una sola, compartida por `ResolveSession` y la revalidación), llamada en la sentencia siguiente a `LockUsersTenant` en `withManagedUser` y en `Invite`. `writeUserError` mapea `ErrUnauthenticated` → `401` (borra la cookie, como `Authenticate`) y `authz.ErrForbidden` → `403`. Log `WARN` `security_event=actor_revalidation_failed` con `reason`. No hay queries nuevas (`GetSessionUser` ya existe) ni locks nuevos (la regla R0 de T-B604 no cambia).

**T-B1003 [T] — Cupo del hasher antes de la conexión del pool** · FR-003, INV-13, INV-36, DD-7, DD-45, ADR-007
- **Red, unitario** (`internal/platform/password`, hasher real con concurrencia 1 y parámetros chicos):

  | Caso | Esperado |
  |---|---|
  | P1 `Acquire` → `s`; `s.Verify` de un hash válido, con un plazo de 2 s | termina con `ok = true` |
  | P2 `s.Hash` y `s.VerifyDummy` | terminan dentro del plazo; el hash verifica con `Hasher.Verify` después de `Release` |
  | P3 `s.Release()` dos veces | la segunda no hace nada; un `Acquire` posterior es inmediato |
  | P4 con el cupo tomado, `Acquire` con un contexto cancelado | devuelve `ctx.Err()` sin bloquear |
  | P5 con el cupo tomado por un `Slot`, `Hasher.Hash(ctx, …)` | espera hasta el `Release` (el `Slot` cuenta contra el mismo semáforo) |
- **Red, integración** (`internal/identity`). Usa un pool propio de **2** conexiones, armado con `pgtest.AppURL` y `pool_max_conns=2`, y un hasher falso de **1** cupo. Los métodos de su `Slot` esperan una compuerta que abre el test. El fake avisa por un canal cuando un `Acquire` queda esperando, y **falla el test** si un flujo de `identity` llama a `Hash`, `Verify` o `VerifyDummy` del `Hasher` (los métodos que esperan el semáforo):

  | Caso | Esperado |
  |---|---|
  | H1 el login L1 (email inexistente) entra a `VerifyDummy` con la compuerta cerrada; el login L2 (otro email inexistente) queda esperando en `Acquire` | Mientras esperan: `pool.Stat().AcquiredConns() == 1`, y un `ResolveSession` de una sesión válida de **otra** empresa, con plazo de 250 ms, la resuelve. Al abrir la compuerta: L1 y L2 → `ErrInvalidCredentials`, con un fallo en el throttle de cada email. Hoy `AcquiredConns() == 2` y el `ResolveSession` vence (Red) |
  | H2 igual que H1, pero el segundo flujo es `AcceptInvitation` con un token válido | `AcquiredConns() == 1` mientras espera; después, la aceptación termina bien |
  | H3 igual, con `ConfirmPasswordReset` | lo mismo |
  | H4 L2 esperando en `Acquire`; se cancela su contexto | L2 vuelve con `context.Canceled` sin haber tomado una conexión; no hay fila de throttle para su email ni auditoría; después, L1 termina normalmente |
  | H5 login correcto con un hash de parámetros más débiles (rehash) | un solo `Acquire`; el `Slot` hace un `Verify` y un `Hash`; el hash guardado tiene los parámetros vigentes |
  | H6 email bloqueado (5 fallos previos) y el cupo ocupado por otro login | mientras espera, no toma una conexión; cuando obtiene el cupo, `LockedError` sin derivar (el `Slot` no registra llamadas) |
- **Mutaciones**: `Acquire` dentro del callback de `InSystemTx` en `Login` → H1; lo mismo en `AcceptInvitation` o en `ConfirmPasswordReset` → H2 o H3; `Login` llama a `s.hasher.VerifyDummy(ctx, …)` dentro de la transacción → H1 (el fake falla); `Slot.Verify` vuelve a tomar el semáforo → P1 (vence el plazo); `Acquire` no cuenta contra el semáforo → P5; `Release` no idempotente → P3.
- **Tests existentes que se adaptan, sin cambiar lo que prueban**: `gatedLoginHasher` (`token_flows_integration_test.go`) y `gatedResetHasher` (`tenant_lock_integration_test.go`, mecanismos U y V de T-B604) sobrescriben `Acquire` y devuelven un `Slot` con la compuerta. Los dos `countingHasher` (`identity` y `tenant`) implementan `Acquire`. Si un hasher instrumentado no se adapta, su test se cuelga esperando `entered`: no pasa en silencio. `perfbench.prehashed` no cambia.
- **Green**: pasan las dos tablas, T-B402, T-B404 (DD-7 exacto con concurrencia) y T-B604 (R3, R5).

**T-B1004 — Implementar DD-45**. `Slot` y `Hasher.Acquire` (plan §11.1). `Login`, `AcceptInvitation` y `ConfirmPasswordReset` reservan el cupo antes de abrir la transacción, lo sueltan con `defer` y derivan solo con el `Slot`. El registro no cambia: hashea antes de su transacción, con `Hasher.Hash`.

**T-B1005 [T] — Cupos de invitación por empresa y por IP** · FR-005, DD-9, DD-48, INV-16
- **Red** (HTTP + contrato, reloj falso, router de `BuildAPIRouter` con los valores reales):

  | Caso | Esperado |
  |---|---|
  | Q1 Empresa A, un admin, alternando dos IPs: 10 `POST /users/invitations` (emails nuevos, una reinvitación, un email de otra empresa, un body con un valor inválido y un JSON mal formado) | cada uno con su respuesta normal (`201`, `200`, `409 email_taken`, `422`, `400 malformed_request`) |
  | Q1b como Q1, repartidos entre dos admins de la empresa A | lo mismo; la 11.ª de cualquiera de los dos da `429` |
  | Q2 la 11.ª, desde cualquiera de las dos IPs | `429 rate_limited` con `Retry-After`; ningún usuario, token, mensaje ni auditoría nuevos |
  | Q3 inmediatamente después, un admin de la empresa B desde una de esas IPs | `201` (los cupos por empresa son independientes; la IP todavía tiene cupo) |
  | Q4 empresa A sin cupo: `POST /users/{id}/reactivate` de un usuario desactivado | `429`; el usuario sigue `disabled`. Y al revés: con el cupo agotado solo por reactivaciones, una invitación da `429` (un solo cupo para el flujo) |
  | Q5 reloj + 6 min | entra una invitación más (`201`); la siguiente da `429` |
  | Q6 desde una sola IP, admins de tres empresas distintas mandan 21 invitaciones seguidas, en rueda; después, la empresa de la 21.ª invita desde otra IP | la 21.ª da `429` aunque su empresa tenga cupo (le quedan 3); desde la otra IP, 3 dan `201` y la 4.ª `429` (el `429` por IP no gastó cupo de la empresa) |
  | Q7 un operador manda 10 `POST /users/invitations` (`403`); después, el admin de su empresa invita 10 veces | las 10 del admin dan `201` (el `403 forbidden` de `RequirePermission` corre antes de los cupos y no gasta; el `403 email_not_verified` sí gasta, porque lo decide el servicio, DD-46) |
  | Q8 sin sesión | `401` sin gastar cupo |
- **Mutaciones**: clave por IP en lugar de por empresa → Q1; clave por usuario → Q1b; limiter después de decodificar → Q2 (el `400` de Q1 no gasta y la 11.ª da `201`); limiter que gasta solo en los éxitos, después del servicio → Q2 (no gastan el `409`, el `422` ni el `400`); `reactivate` sin limiter o con un cupo propio → Q4; limiter antes de `RequirePermission` → Q7; sin el cupo por IP → Q6; el cupo de empresa antes que el de IP → Q6 (la 3.ª desde la otra IP da `429`).
- **Green**: pasa la tabla.

**T-B1006 — Implementar DD-48**. `ratelimit.KeyFunc` y `ratelimit.MiddlewareBy`; `Middleware` pasa a ser `MiddlewareBy` con la clave por IP, sin cambio de comportamiento (lo cubren T-B217 y T-B606). En `internal/app`, `tenantKey` y los dos limiters en `BuildAPIRouter`, aplicados con `With` a las dos rutas, después de `Authenticate` y `RequirePermission`, primero el de IP y después el de empresa. Contrato: `429` en `inviteUser` y en `reactivateUser`. Tests existentes que se adaptan: `RegisterUserRoutes` recibe los dos limiters (`routes_users_test.go`, `newUsersServer`), y `TestIsolationHTTPMatrix` (caso `foreign_id`), que llamaba al router de la API sin el middleware común, lo envuelve con `httpx.ClientIP` como producción: sin dirección de cliente, la clave por IP de `reactivate` responde `500` (bug de cableado, `KeyFunc`).

**T-B1007 [T] — Cupo global de registros** · FR-001, DD-9, DD-33 R-f, DD-49
- **Red** (HTTP + contrato, reloj falso, router real; los bodies son inválidos y responden `422` sin crear empresas, para no crear roles en el test):

  | Caso | Esperado |
  |---|---|
  | G1 30 `POST /auth/signup` desde 30 IPs distintas (IPv4 y /64 de documentación) | `422` cada uno |
  | G2 el 31.º, desde una IP nueva | `429 rate_limited` con `Retry-After`; `signup_global_limited_total` = 1; log `WARN` `event=signup_global_limited` con la IP y sin el email |
  | G3 reloj + 1 min | entra uno más (`422`); el siguiente da `429` |
  | G4 (router nuevo, cupos vacíos) 6 pedidos desde una misma IP; después, 25 desde IPs distintas y uno más desde otra IP nueva | los 5 primeros dan `422` y el 6.º `429` por IP; los 25, `422`; el último, `429` global y `signup_global_limited_total` + 1. Los 5 que pasaron el cupo por IP gastaron 5 de los 30 tokens globales; el `429` por IP no gastó ninguno (si lo gastara, el 25.º ya daría `429`) |
  | G5 un registro válido después de G3, con el cupo global repuesto | `201` (el cupo global no cambia el camino feliz) |
- **Mutaciones**: clave global por IP → G2; el cupo global antes que el de IP → G4; el cupo global después de validar el body → G2; sin la métrica o sin el log → G2.
- **Green**: pasa la tabla. El test no corre en paralelo con otros registros (convención de T-B303).

**T-B1008 — Implementar DD-49**. Segundo limiter en `tenant.RegisterRoutes`, con clave constante, después del de IP (`MiddlewareBy` de T-B1006). Constantes en `BuildAPIRouter`. Métrica `signup_global_limited_total` (`expvar`) y el evento. `RegisterRoutes` recibe los dos limiters (se adaptan los servidores de test que la llaman) y `TestMetricsExposeExpectedNames` suma la métrica. El runbook y la alerta de ritmo ya están en el plan (§12.3 y §12.4).

**T-B1009 [T] — Invitar exige email verificado** *(DD-46, opción B)* · US-3.1, FR-005, DD-4, DD-9, DD-13, DD-46 (con la enmienda H-16), INV-37
- **Red** (integración de servicio y HTTP + contrato; V7 sigue el `validation_plan.local` de la auditoría):

  | Caso | Esperado |
  |---|---|
  | V1 un admin recién registrado (sin verificar) invita | `ErrEmailNotVerified` / `403 email_not_verified`; ningún usuario, token, mensaje ni auditoría |
  | V2 el mismo admin invita el email de un usuario de otra empresa | `403 email_not_verified`, no `409 email_taken` |
  | V3 confirma su email (con el token del outbox) e invita | `201` |
  | V4 un admin que llegó por una invitación aceptada | invita sin ningún paso más (DD-13) |
  | V5 `ConfirmPasswordReset` de un usuario sin verificar | `email_verified_at` = reloj; `/me` con `email_verified: true`; `auth.password_reset_completed` con las mismas claves de `data` que antes |
  | V6 `ConfirmPasswordReset` de un usuario ya verificado | `email_verified_at` sin cambios |
  | V7 (escenario de la auditoría) A registra `v@example.test` y no verifica; intenta invitar a `x@example.test` como admin → `403`; un registro de `v@` → `409 email_already_registered`; `RequestPasswordReset(v)` encola el reset; `ConfirmPasswordReset` | la sesión de A ya no resuelve (`ResolveSession` → no autenticado); `ListUsers` de esa empresa solo tiene a `v`; `v` invita → `201` |
  | V8a (HTTP + contrato, router de `BuildAPIRouter` con reloj falso, IPs elegidas como en T-B1005) U1 (admin de `fixture.NewCompany`, sin verificar, sesión real) manda 3 `POST /auth/email-verification/resend`, cada uno desde una IP distinta | `202` cada uno; 3 mensajes `email_verification` encolados para U1 |
  | V8b el 4.º, desde una IP nueva | `429 rate_limited` con `Retry-After: 1200`, validado contra el contrato; ningún mensaje ni token nuevos, y el token del 3.º sigue abierto (`revoked_at` nulo) |
  | V8c reloj + 5 min; U1 desde otra IP nueva | `429` con `Retry-After: 900` |
  | V8d inmediatamente después, U2 (otro usuario `active` de la **misma** empresa, sin verificar, del fixture de `identity`) desde la IP de V8c | `202` y un mensaje para U2 (la clave es el usuario, no la empresa ni la IP) |
  | V8e reloj + 15 min más (20 desde V8a); U1 | `202` y un mensaje más; el siguiente, `429` con `Retry-After: 1200` |
  | V8f (router nuevo, limiters vacíos) la IP X gasta su cupo con 20 `POST /auth/email-verification/confirm` con un token inválido (`400`); U3 (fundador de otra empresa, sin verificar) manda el reenvío desde X | `429` con `Retry-After: 180` (el del cupo por IP) y ningún mensaje. Después, U3 manda 3 desde la IP Y: `202` cada uno y 3 mensajes (el `429` por IP no gastó el cupo por usuario); el 4.º desde Y da `429` con `Retry-After: 1200` |
  | V8g los dos cupos agotados: U3 desde X, con el reloj de V8f | `429` con `Retry-After: 180` (manda el de IP, que corre antes de autenticar). Reloj + 3 min, U3 desde X: `429` con `Retry-After: 1020` (ahora el del usuario) |
  | V8h U4 (usuario `active` con `email_verified_at` no nulo) manda 4 | los 3 primeros dan `202` sin encolar; el 4.º da `429` (el cupo cuenta todo pedido autenticado, no solo los envíos; contrato) |
  | V8i U1 confirma con el token del último `202` de V8e | `204` (ningún `429` revocó un enlace) |
  | V9 caracterización: un admin sin verificar no tiene a nadie que reactivar | en una empresa recién registrada, `ListUsers` solo lo tiene a él, y `Reactivate` de cualquier id da `404` |
- **Mutaciones**: sin el gate → V1, V7; el gate después de `FindInvitedEmail` o del `INSERT` → V2; el reset no verifica → V5, V7; el reset pisa un `email_verified_at` existente → V6; sin el cupo por usuario del reenvío → V8b (`202`); el cupo responde `202` sin enviar (versión del 2026-10-12) → V8b; clave por IP (`ratelimit.Middleware` en lugar de `MiddlewareBy` con `userKey`) → V8b (el 4.º llega desde una IP nueva); clave por empresa o constante → V8d; `Retry-After` fijo de 20 min → V8c (espera `900`); orden `Authenticate` → cupo por usuario → cupo por IP → V8f (el `429` por IP gasta el cupo de U3 y el 3.º desde Y da `429`) y V8g (`1200` en lugar de `180`); el cupo dentro de `ResendEmailVerification` después de mirar `email_verified_at` (cuenta solo los envíos) → V8h; el `429` después de llamar al servicio (encola, o revoca el enlace vigente) → V8b, V8i.
- **Fixtures**: todo test que invita con el admin de `fixture.NewCompany` o con el de un registro nuevo tiene que verificar antes su email (`usersFixture`, los tests HTTP de la Fase 6, los fixtures de la Fase 8 y `fixture/e2e`). Los mismos tests lo muestran como Red. Cómo quedó (aclaración del 2026-10-14): `usersFixture` es `unverifiedFixture` (la empresa recién registrada) con `email_verified_at` fijado; `usersSignup` y `newTenantHandler` confirman el email del fundador con el enlace del outbox por la ruta real (por eso `newUsersServer` registra las rutas de recuperación); `TestInvitationPreviewAcceptanceAndInvalidTokens/wrong_purpose` borra `email_verified_at` antes del reenvío, porque el reenvío solo emite un enlace a un usuario sin verificar; `fixture/e2e` termina con los administradores sin verificar (Fixture común de la Fase 8), y los dos tests que invitan con ellos (el caso `invite` de la matriz de aislamiento y la fila `POST /users/invitations` de la matriz de permisos) llaman antes a `Scenario.VerifyAdmin`.
- **Green**: pasa la tabla.

**T-B1010 — Implementar DD-46** *(opción B)*. `ErrEmailNotVerified` y el gate en `Invite`, con la fila de `requireActor`, mapeado a `403 email_not_verified` (el `httpx.CodeEmailNotVerified` y su fila en `problems` ya están en `main` desde el PR fdelillo/crm#19, porque `TestProblemCodesMatchContract` exige que el código siga al contrato). `SetResetPassword` también completa `email_verified_at` si era nulo. Cupo por usuario del reenvío de la verificación (DD-46 (3) con la enmienda H-16): un `ratelimit.Limiter` de 3 de ráfaga y 1 cada 20 min, construido en `BuildAPIRouter` con los demás y pasado a `RegisterRecoveryRoutes`. Esa función lo aplica con `ratelimit.MiddlewareBy(limiter, userKey)` en `POST /auth/email-verification/resend`, **después** de `ratelimit.Middleware(verificationLimiter)` y de `identity.Authenticate`. `userKey` (`internal/app`, no exportada, como `tenantKey`) devuelve `Principal.UserID`; sin `Principal`, `ok == false` → `500` (bug de cableado). Sin cupo, el middleware responde `429 rate_limited` con `Retry-After` y el handler no corre: `ResendEmailVerification` no cambia. Depende de `MiddlewareBy` (T-B1006, paso 3). En el contrato cambia solo la descripción de `resendEmailVerification`: el `429` ya estaba declarado. Texto nuevo de `email_verification.txt` y `.html`: «Si no creaste una cuenta con este email, no abras el enlace: confirmarlo le daría acceso a quien la creó. Podés ignorar este mensaje.» Contrato v0.5.0.

**Checkpoint Fase 10**: `make check` en verde + la prueba independiente. La entrada de estado reporta las mutaciones de T-B1001, T-B1003, T-B1005, T-B1007 y T-B1009, cada una con el caso que falla.

---

### Fase 11 — Mantenimiento de seguridad: vulnerabilidades conocidas en dependencias Go (decimoséptima revisión, *Accepted*)

**Objetivo**: que `make vuln` y el workflow `vulncheck` (en PR, en `main` y una vez por día) bloqueen ante una vulnerabilidad alcanzable de la base de Go, en el código del módulo o en la librería estándar (ADR-026). Además, cerrar la unidad bloqueada de la auditoría de `b945373` informando el estado de `go.sum` y `tools.sum`.

**Prueba independiente**: los controles de T-B1101 sobre módulos temporales fuera del repo, y `make vuln` en verde sobre el árbol.

**T-B1101 — Escaneo de vulnerabilidades con govulncheck** · ADR-026 (I-1 a I-4), R-24, plan §10.3 (A06), §12.3; auditoría de `b945373` (unidad bloqueada)
- **Pasos**:
  1. `tools.mod`: agregar `golang.org/x/vuln/cmd/govulncheck` como `tool`, en v1.9.0, y actualizar `tools.sum`. Se espera que suban `golang.org/x/tools` (v0.50.0 → v0.52.0), `x/mod`, `x/sync` y `x/sys`, y que se sume `x/telemetry`; el PR lo lista. Las líneas `toolchain` de `go.mod` y `tools.mod` quedan iguales (I-2).
  2. `Makefile`: target `vuln` (en `.PHONY`), con la variable `VULN_DIR` (por defecto el directorio actual). Corre govulncheck desde `tools.mod` con `-C $(VULN_DIR) -show traces,version ./...`, en formato texto, sin `-test` ni `-tags`. No entra en `check`. Comentario: necesita red y remite a ADR-026. El comentario de las herramientas (línea 5) suma govulncheck.
  3. `.github/workflows/vulncheck.yml` como dice ADR-026 §5.
  4. README: fila `make vuln` en "Comandos" y govulncheck en la frase de herramientas que no se instalan.
  5. **Primera corrida e informe** (se hace una vez y va en la entrada de estado):
     - (a) `make vuln`;
     - (b) el nivel módulo de la app, solo como informe: `-scan module` no acepta patrones (`./...` da código 2) y en la raíz del repo, que no tiene archivos Go, falla con código 1; se corre sobre una copia del árbol en un directorio temporal, con un `main.go` en la raíz que importa en blanco los paquetes no-`main`, con `go tool -modfile=<repo>/tools.mod govulncheck -C <copia> -scan module` (*aclaración del 2026-10-14, tras la primera corrida*);
     - (c) las herramientas: compilar `sqlc` y `golangci-lint` desde `tools.mod` en un directorio temporal y correr `govulncheck -mode binary` sobre cada una, solo como informe.

     Lo que aparezca se trata según ADR-026 §4. Un hallazgo alcanzable con corrección se arregla en este PR: si es de la librería estándar, se sube `toolchain` en los dos archivos; si es de un módulo, se sube a la versión corregida y se corre `go mod tidy`. Si no tiene corrección, **frenar** y reportar. Los hallazgos de nivel módulo o paquete, y los de las herramientas, solo se informan.
- **Verificación**: controles sobre módulos temporales en el directorio temporal del sistema. Nunca se versionan (I-4). Cada uno tiene su propio `go mod tidy`.

  | Caso | Módulo temporal | Esperado |
  |---|---|---|
  | V1 alcanzable | `require golang.org/x/text v0.3.6`; `main` llama a `language.Parse` | `make vuln VULN_DIR=<dir>` termina con `Error 3`. La salida incluye `GO-2021-0113` (CVE-2021-38561) con la traza de `main` a `language.Parse` (puede listar además otros ids de `x/text`) |
  | V2 requerido pero no llamado | La misma versión; `main` usa solo un paquete de `golang.org/x/text` que no importa `language` (verificarlo con `go list -deps`; p. ej. `width`) | Termina en 0; el resumen menciona vulnerabilidades en módulos requeridos que el código no llama |
  | V3 versión corregida | Como V1, pero con la última `golang.org/x/text` | Termina en 0. Así se ve que lo que falla en V1 es la vulnerabilidad, no el armado del módulo |
  | V4 base inalcanzable | V1, con los módulos ya en caché y `HTTPS_PROXY=http://127.0.0.1:9` | Termina con `Error 1` y un error de conexión; nunca en 0 (I-1) |
  | V5 árbol | `make vuln` en la raíz | Termina en 0 después del paso 5; `-show version` muestra govulncheck v1.9.0 y la versión de Go de `toolchain` |
- **Mutaciones** (se aplican al target, se ve fallar el caso y se restauran): `-format json` → V1 termina en 0 (por eso el target usa texto, I-1); `-scan module` (sin `./...`, porque ese modo no acepta patrones) → V2 termina con `Error 3`; sin `-C $(VULN_DIR)` → V1 termina en 0, porque analiza el árbol y no el módulo de prueba.
- **Versión exacta de Go** (*nota del 2026-10-14*, ADR-026, nota 2026-10-14): el `Makefile` exporta `GOTOOLCHAIN` con la línea `toolchain` de `go.mod` para todos sus targets, con un guard que falla si `tools.mod` tiene otra o si falta; `VULN_DIR = .` (no `?=`). Controles, en una copia temporal del árbol: V6 bajar `toolchain` a go1.27.1 en `go.mod` y `tools.mod` → `make vuln` muestra `Go: go1.27.1` y termina con `Error 3` (GO-2026-6613 y los demás de la primera corrida); V7 `toolchain` distinto en `tools.mod` → el guard falla antes de correr govulncheck; V8 `VULN_DIR=<módulo V1>` exportado en el entorno → `make vuln` sigue escaneando el árbol (termina en 0). Mutación: quitar el `export GOTOOLCHAIN` → V6 termina en 0 si el Go instalado es más nuevo que go1.27.1 (en CI siempre lo es).
- **CI**: en el PR, el job `govulncheck` corre `make vuln` y su log muestra las versiones de govulncheck, de Go y de la base. El cableado de la falla se revisa leyendo el workflow (sin `continue-on-error` ni `|| true`). No se prueba con un commit vulnerable en el PR, por I-4.

**Checkpoint Fase 11**:
- `make check` en verde, con el `x/tools` nuevo y `make lint` en 0 issues sin tocar `.golangci.yml`.
- `make vuln` en verde.
- V1 a V5 y las tres mutaciones reportados, cada uno con su resultado.
- El CI del PR en verde, tanto en `ci` como en `vulncheck`.
- La entrada de estado informa el estado de `go.sum` y de `tools.sum` y da por cerrada la unidad de la auditoría.
- Después del merge: una corrida `workflow_dispatch` de `vulncheck` sobre `main` en verde, y la primera corrida programada, las dos registradas en la entrada de estado.

---

### Renombre por funcionalidad (2026-10-14)

Equivalencias para resolver las referencias históricas (entradas de estado, plan §18,
`revision-*.md`), que no se editan. Convención: "Nombres por funcionalidad" en las convenciones de
esta sección. Solo nombres, salvo el arreglo del test de Mailpit (entrada de estado del renombre).
No se renombran los usos de dominio de "phase": la fase SMTP (`outbox.Phase*`,
`classifyCodeInPhase`, `TestConnectionPhase…`, `…InDataPhase`, `smtp_phase`), la etapa de la sonda
en `waitRuntimeConnections`, los "phase-one lookups" de `queryrules` (plan §4.4) y
`TestMigration00001_*`.

**A. Producción (`internal/app`)**

| Viejo | Nuevo | Contenido |
|---|---|---|
| `phase3.go` | `routes_me.go` | `RegisterMeRoute` |
| `phase4.go` | `routes_auth.go` | `RegisterAuthRoutes` |
| `phase5.go` | `routes_recovery.go` | `RegisterRecoveryRoutes`, `requestMeta`, `userKey` |
| `phase6.go` | `routes_users.go` | `RegisterUserRoutes`, `tenantKey`, `writeUserError` |
| `phase7.go` | `routes_tenant.go` | `RegisterTenantRoutes` |

**B. Tests, helpers y paquete**

| Paquete | Archivo viejo → nuevo | Identificadores viejo → nuevo |
|---|---|---|
| `internal/app` | `common_phase2_test.go` → `common_middleware_test.go` | `TestPhase2CommonMiddleware` → `TestCommonMiddlewareCSRFSecurityHeadersAndCache`; `phase2Root` → `commonMiddlewareRoot` |
| `internal/app` | `phase2_independent_integration_test.go` → `email_delivery_integration_test.go` | `TestPhase2EnqueueAndDeliverToMailpit` → `TestOutboxDeliversEmailToMailpit`; `"phase2-"` → `"mailpit-"`; `"phase2token"` → `"mailpit-token"` |
| `internal/app` | `phase3_integration_test.go` → `signup_integration_test.go` | `TestPhase3SignupAndMe` → `TestSignupAndMeHTTP`; `phase3Server` → `newAuthServer`; `phase3ServerWithAbsolute` → `newAuthServerWithAbsolute`; `phase3ServerWithLoginClock` → `newAuthServerWithLoginClock` |
| `internal/app` | `phase4_integration_test.go` → `login_integration_test.go` | `TestPhase4LoginLockAndLogout` → `TestLoginLockAndLogoutHTTP`; `TestPhase4LoginIPRateLimit` → `TestLoginIPRateLimitHTTP` |
| `internal/app` | `phase5_integration_test.go` → `recovery_integration_test.go` | — |
| `internal/app` | `phase6_integration_test.go` → `users_integration_test.go` | `phase6Server` → `newUsersServer` |
| `internal/app` | `phase6_test.go` → `routes_users_test.go` | — |
| `internal/app` | `phase7_integration_test.go` → `tenant_integration_test.go` | `phase7Handler` → `newTenantHandler`; `TestTenantHTTPPatchRevisionSemantics` → `TestTenantHTTPPatchNullAndEmptySemantics` |
| `internal/app` | `phase7_validation_integration_test.go` → `tenant_validation_integration_test.go` | — |
| `internal/app` | `phase8_integration_test.go` → `isolation_http_integration_test.go` | — |
| `internal/app` | `phase8_flows_integration_test.go` → `isolation_flows_integration_test.go` | — |
| `internal/app` | `phase8_permissions_integration_test.go` → `isolation_permissions_integration_test.go` | — |
| `internal/app` | `phase9_cleanup_integration_test.go` → `cleanup_integration_test.go` | `TestPhase9Cleanup` → `TestCleanupDeletesOnlyExpiredRowsAsWorker` |
| `internal/app` | `phase9_metrics_test.go` → `metrics_server_test.go` | — |
| `internal/app` | `phase9_ops_integration_test.go` → `ops_integration_test.go` | `TestPhase9Readiness` → `TestReadinessHandler`; `TestPhase9MetricNames` → `TestMetricsExposeExpectedNames` |
| `internal/app` | `phase9_samples_integration_test.go` → `sampled_gauges_integration_test.go` | `TestPhase9SampledGauges` → `TestSampledGauges` |
| `internal/app` | `phase9_shutdown_integration_test.go` → `shutdown_integration_test.go` | `TestPhase9Shutdown` → `TestShutdownDrainsRequestAndDelivery` |
| `internal/app` | `phase10_actor_integration_test.go` → `actor_revalidation_integration_test.go` | `phase10Env` → `apiEnv`; `newPhase10Env` → `newAPIEnv`; `newPhase10EnvWithLogger` → `newAPIEnvWithLogger`; `phase10Company` → `twoAdminCompany` |
| `internal/app` | `phase10_invite_limits_integration_test.go` → `invitation_quotas_integration_test.go` | (usa `apiEnv`, `twoAdminCompany`) |
| `internal/app` | `phase10_signup_limit_integration_test.go` → `signup_global_quota_integration_test.go` | (usa `apiEnv`) |
| `internal/app` | `phase10_verified_integration_test.go` → `email_verification_integration_test.go` | (usa `apiEnv`) |
| `cmd/crm` | `phase9_bind_integration_test.go` → `serve_metrics_bind_integration_test.go` | `TestPhase9MetricsBindNamesAddressDespiteAPIFailure` → `TestRunServeMetricsBindErrorNamesAddressDespiteAPIFailure` |
| `cmd/crm` | `phase9_metrics_test.go` → `serve_metrics_test.go` | — |
| `cmd/crm` | `phase9_serve_integration_test.go` → `serve_integration_test.go` | `TestPhase9RunServe` → `TestRunServeStopsServersAndWorker`; `"phase9-serve-"` → `"run-serve-"` |
| `cmd/crm` | `phase9_tenants_integration_test.go` → `tenants_integration_test.go` | `TestPhase9ReprovisionCommand` → `TestReprovisionRolesCommand` |
| `cmd/crm` | `phase9_tenants_test.go` → `tenants_test.go` | — |
| `cmd/crm` | `serve_router_revision13_test.go` → `serve_router_indirect_use_test.go` | `TestRouterRevision13Mutations` → `TestRouterGuardIndirectUseAndListenMutations` |
| `cmd/crm` | `serve_router_revision14_test.go` → `serve_router_env_test.go` | `revision14EnvStruct` → `envStructSource`; `TestRouterRevision14Rule4Mutations` → `TestRouterGuardEnvAliasingMutations`; `TestRouterRevision14Rule6Mutations` → `TestRouterGuardForbiddenImportMutations` |
| `cmd/crm` | `serve_router_revision15_test.go` → `serve_router_generics_test.go` | `TestRouterRevision15TypeParameterMutations` → `TestRouterGuardTypeParameterMutations`; `TestRouterRevision15ExternalGenericInstantiation` → `TestRouterGuardAllowsExternalGenericInstantiation` |
| `internal/platform/outbox` | `phase9_cancel_error_integration_test.go` → `cancellation_errors_integration_test.go` | `TestPhase9CanceledCyclePreservesRealDeferralFailure` → `TestCanceledCyclePreservesRealDeferralFailure`; `TestPhase9CanceledTaskPreservesRealFailure` → `TestCanceledTaskPreservesRealFailure` |
| `internal/platform/outbox` | `phase9_metrics_integration_test.go` → `metrics_integration_test.go` | `TestPhase9DeliveryMetrics` → `TestDeliveryMetrics` |
| `internal/platform/outbox` | `phase9_periodic_integration_test.go` → `periodic_tasks_integration_test.go` | `TestPhase9PeriodicSchedulingAndFailure` → `TestPeriodicTaskSchedulingAndFailure`; `TestPhase9PeriodicCancellationRollsBack` → `TestPeriodicTaskCancellationRollsBack` |
| `internal/platform/db` | `session_lock_integration_test.go` (sin cambio) | `TestPhase9SessionLockReleased` → `TestSessionLockReleasedAfterErrorCancelOrPanic` |
| `internal/testsupport/isolation` | `phase8_integration_test.go` → `isolation_integration_test.go` | — |
| `internal/testsupport/reprovision` | `phase9_integration_test.go` → `reprovision_integration_test.go` | `TestPhase9Reprovision` → `TestReprovisionTenantRoles`; `"@phase9.test"` → `"@reprovision.test"` |
| paquete | `internal/testsupport/phase9bench/` → `internal/testsupport/perfbench/` | `package phase9bench_test` → `package perfbench_test`; `TestPhase9Measurements` → `TestPerformanceMeasurements`; `PHASE9_BENCH_TRACE_FILES`, `PHASE9_BENCH_ARTIFACT_DIR`, `PHASE9_BENCH_RUN` → `PERFBENCH_TRACE_FILES`, `PERFBENCH_ARTIFACT_DIR`, `PERFBENCH_RUN`; `TestPhase9Benchmark` (eliminado por T-B910) no tiene equivalente |

**C. Ids de caso en nombres de función**

| Archivo | Viejo → nuevo |
|---|---|
| `internal/identity/tenant_lock_integration_test.go` | `TestTenantLockRegressionE` → `TestHeldTenantLockDoesNotBlockAuthFlows`; `TestTenantLockRegressionR3` → `TestPasswordResetConfirmAndDisableBothCommit`; `TestTenantLockRegressionR5` → `TestLoginDuringDisableLeavesUnresolvableSession` |
| `internal/testsupport/queryrules/rowlocks_test.go` | `TestR0IdentityRowLocks` → `TestStoreQueriesUseAllowedRowLocks` |
| `internal/testsupport/queryrules/queryrules_test.go` | `TestDefaultExceptionsAreTheFourFilesOfPlanSection44` → `TestDefaultExceptionsAreTheFourSystemQueryFiles` |

---

### Trazabilidad

| Requisito / criterio / decisión | Tareas |
|---|---|
| FR-001 Registro autónomo | T-B303, T-B305 |
| FR-002 Plantillas | T-B301, T-B303 |
| FR-003 Email + contraseña, hash robusto | T-B205, T-B402, T-B404 |
| FR-004 Recuperar contraseña | T-B501, T-B502, T-B506 |
| FR-005 Invitar, desactivar, cambiar rol (+ reactivar, P-3) | T-B601..T-B606, T-B1001, T-B1005, T-B1009 |
| FR-006 Aislamiento | T-B101, T-B103, T-B107..T-B112, T-B801..T-B804 |
| FR-007 Matriz de permisos | T-B207, T-B309, T-B606, T-B705, T-B802 |
| FR-008 Auditoría (y reactivación, P-3) | T-B209, T-B303, T-B402, T-B501, T-B601, T-B603, T-B604 |
| US-1 (1, 2, 3) | T-B303 (1, 2), T-B305 (2), T-B303/T-B504 (3) |
| US-2 (1, 2, 3) | T-B402 (1, 2), T-B501/T-B502 (3) |
| US-3 (1, 2, 3, 4) | T-B601 (1), T-B602 (2), T-B604 (3), T-B603/T-B604 (4) |
| US-4 (1) | T-B702, T-B703, T-B705 |
| Casos borde (404 de otra empresa, 403 de operador) | T-B606, T-B801, T-B802 |
| SC-001 Panel en < 3 min | T-B305 (un request), T-B905 (latencia de signup, también con registros concurrentes), T-B910 (de punta a punta en ráfagas) |
| SC-002 0 accesos cruzados | T-B110, T-B801..T-B804 |
| P-2 Verificación no bloqueante (salvo invitar, DD-46) | T-B309, T-B504, T-B1009 |
| P-3 Reactivación | T-B604, T-B605, T-B606, T-B801 |
| P-4 `email_already_registered` + login/reset no enumerables (tiempo del reset fuera, DD-39) | T-B201, T-B305, T-B402, T-B404, T-B501, T-B506, T-B801 |
| P-5 Sesión 24 h / 7 días | T-B002, T-B305, T-B307, T-B402, T-B404 |
| H-1 Mux raíz (DD-22, INV-22) | T-B004, T-B005, T-B011, T-B801; T-F007, T-F008 |
| H-2 Caché del logo (DD-23, INV-21) | T-B703, T-B705, T-B801 |
| H-3 / H-10 HTTPS en todos los entornos, TLS local, sin HSTS en modo local (DD-24, INV-23) | T-B002, T-B004, T-B005, T-B013, T-B014, T-B203, T-B204, T-B213, T-B305, T-B404; T-F006, T-F701 |
| H-4 `invitation_expires_at` vencida (DD-25) | T-B605, T-B606, T-B901 |
| H-5 Rol de invitados (DD-26) | T-B601, T-B603, T-B605, T-B606 |
| H-6 Zona horaria del registro (DD-27) | T-B001, T-B303, T-B305, T-B702 |
| H-7 `no-store` en la API (DD-28) | T-B203, T-B305, T-B705 |
| H-8 Cabeceras y gzip de la SPA (DD-29) | T-B004 (cabeceras comunes); T-F007, T-F008 (CSP, caché, gzip) |
| H-9 CSRF en problem+json (DD-30) | T-B203, T-B204, T-B903 |
| H-11 Límites exactos del logo (DD-31, INV-24) | T-B703, T-B704, T-B705, T-B706 |
| DD-40 / DD-42 / INV-17 / INV-34 Lock de la fila de `tenants` en la Fase 7, `COMMIT` incierto y lectura del logo (décima revisión) | T-B604 (R0), T-B702, T-B703, T-B704, T-B705, T-B706 |
| DD-43 / DD-27 Semántica de `PATCH /tenant` y `Local` (décima revisión; contrato v0.4.3) | T-B303, T-B701, T-B702, T-B705 |
| Bucket de desarrollo (plan §10.5.1) | T-B707 |
| JPEG re-codificado en el navegador (DD-F21): el backend no depende de eso (DD-11, INV-24) | T-B703 |
| Rutas de la SPA en inglés (DD-14) | T-B002, T-B213 |
| `405` con `method_not_allowed` y `Allow` (contrato v0.4.0, research R-26) | T-B004, T-B005, T-B201, T-B203; T-F004, T-F101 (frontend) |
| DD-32 / INV-25 IP del cliente detrás de proxies (research R-25) | T-B002, T-B004, T-B011, T-B014, T-B203, T-B204, T-B217, T-B218, T-B219, T-B220 |
| Cancelaciones: `db.ErrCanceled`, `499` en el log, worker sin intento (research R-27) | T-B103, T-B105, T-B106, T-B202, T-B203, T-B211, T-B901, T-B908 |
| DD-33 / INV-26 Lock de `GRANT crm_tenant` (R-a..R-e; research R-04c; notas en ADR-005) | T-B105 (`55P03`), T-B201, T-B303, T-B304, T-B305, T-B306, T-B903, T-B905, T-B906, T-B907, T-B910 |
| DD-34 / INV-27 / R-17 Primer `SET ROLE` desde otra conexión: lectura de catálogo y reintento único (research R-28; nota (b) en ADR-005) | T-B103, T-B104, T-B903, T-B905, T-B910 |
| Arranque y apagado de `crm serve`: dos servidores, listeners, worker, guard de composición (decimotercera revisión) | T-B801, T-B903, T-B904, T-B908, T-B909, T-B911 |
| Rutas exactas de las queries de sistema (plan §4.4, INV-04, ADR-001) | T-B112, T-B212, T-B304, T-B902, T-B903, T-B907 |
| FK `tenant_id → tenants(id)` de `sessions` y `user_tokens` (`data-model.md` §2.3/§2.4) | T-B108, T-B111 |
| ADR-024 / INV-28 / INV-30 Clasificación de fallos de entrega y `last_error` saneado (research R-29) | T-B211, T-B212, T-B213, T-B214, T-B903 |
| ADR-025 / INV-30 `last_error` sin texto del proveedor en `data`, redacción ampliada y código extendido leído del texto | T-B211, T-B212, T-B213, T-B214 |
| DD-37 / INV-32 Credenciales en `audit_log.data` | T-B209, T-B210 |
| DD-37 (4) y (5) / INV-32 Credencial incrustada en un texto y `data` exacto del catálogo (séptima revisión) | T-B209, T-B210, T-B303, T-B304 |
| DD-38 / INV-33 `user_agent` acotado en cada escritura | T-B209, T-B210, T-B303, T-B304, T-B305 |
| DD-35 / INV-29 Presupuesto del envío frente a `idle_in_transaction_session_timeout` | T-B211, T-B213, T-B214, T-B908, T-B909 |
| INV-31 Aislamiento de fallos por mensaje del `Dispatcher` | T-B112, T-B211, T-B212 |
| DD-36 Imagen de MinIO en desarrollo y tests (research R-30) | T-B215, T-B216 (paso 4 obligatorio al comienzo de la Fase 3, séptima revisión) |
| ADR-014 (nota 2026-10-02) / principio VI Validación de request y response contra el contrato (séptima revisión) | T-B311, T-B312, T-B004, T-B201, T-B301, T-B305, T-B309 (y todo test HTTP de las Fases 4 a 8) |
| Contrato v0.4.1: `413 payload_too_large` en las operaciones con body JSON (séptima revisión) | T-B201, T-B305, T-B311; T-F004 (tipos regenerados, frontend) |
| DD-44 / INV-35 Revalidación del actor bajo el lock de la empresa (decimosexta revisión) | T-B1001, T-B1002 |
| DD-45 / INV-36 Cupo del hasher antes de la conexión del pool (nota en ADR-007) | T-B1003, T-B1004, T-B604 (hashers instrumentados) |
| DD-46 / INV-37 Invitar con email verificado; enmienda H-16 (`429` con `Retry-After` del cupo por usuario del reenvío) (contrato v0.5.0) | T-B1009, T-B1010 |
| DD-47 / R-20 Reserva de un email por invitación (riesgo aceptado) | T-B601 (fija el `409` de un desactivado) |
| DD-48 Cupos de invitación por empresa y por IP | T-B1005, T-B1006 |
| DD-49 / R-21 Cupo global de registros y alerta de ritmo | T-B1007, T-B1008 |
| ADR-026 / R-24 Vulnerabilidades conocidas en dependencias Go (unidad bloqueada de la auditoría de `b945373`) | T-B1101 |

---

## Frontend

Autor: `frontend-architect`. Implementa: `frontend-developer`, **una fase por invocación** (modo
en `.claude/dev-mode`). Diseño: [`ui.md`](ui.md) · ADR-015 a ADR-023.
**Revisión 2026-09-29**: respuestas del usuario a P-F1 a P-F5 y resolución de H-1 a H-9 por el
backend (plan §18). Tareas afectadas: T-F002 (piso Chrome 112), T-F006 (proxy sin `changeOrigin`,
S-F3 refutado para Chrome), T-F007/T-F008 (firmas `web.DistFS`/`web.NewHandler`, stub, gzip
aprobado), T-F202 (sin reintento por zona horaria), T-F502/T-F503/T-F504 (invitación vencida, rol
de invitados, reinvitación con otro rol), Fase F6 (preparación del logo: T-F603 a T-F605 nuevas o
reescritas), Fase F7 (T-F706 nueva: logo en navegadores reales; correcciones pasan a T-F707).
**Segunda revisión 2026-09-29**: decisiones del usuario sobre H-10 (HTTPS local con mkcert), H-11
(archivo ≤ 2 097 152 bytes) y P-F6 (todo JPEG se re-codifica), incorporadas por el backend
(plan DD-24, DD-31, §10.5.1; contrato v0.3.1). Tareas afectadas: comandos (`npm run dev` y
`npm run e2e` sobre HTTPS), tabla de dependencias, T-F004 (contrato v0.3.1), T-F006 (Vite con
`server.https`, proxy a `https://localhost:8443`, spike de la cookie en Chrome, Firefox y Safari),
T-F007 (HSTS según el modo), T-F009 (README y job de E2E con mkcert), T-F101 (errores `400`/`422`
del logo), T-F603/T-F604 (límite exacto 2 097 152), F7 (sin precondición de H-10; T-F701 con la
receta de CI y el supuesto S-12), T-F702/T-F703 (cookie real, respaldo `ignoreHTTPSErrors`),
T-F706, pruebas independientes de F0, F1, F2 y F6 (sin Firefox ni `http://`). Hallazgo nuevo H-12
(prueba en un celular real) en `ui.md` §27.2: no bloquea.
**Tercera revisión 2026-10-12** (`ui.md` Revisión 3; análisis en
[`ui-revision-3.md`](ui-revision-3.md)): realineación con el backend implementado (Fases 0 a 9 en
`main`; plan §18, tandas 3 a 15; contrato **v0.4.3**). Tareas afectadas: tabla de dependencias
(backend completo; lista "Dependiente de la revisión 16"), T-F004 (contrato v0.4.3,
`method_not_allowed`, `TenantUpdate`), T-F005 (`Retry-After` en `503`, `405`), T-F007 (`Allow` en
el `405` de la SPA), T-F008 (*stub* real, guard de T-B801, H-15), T-F101 (DD-F24, DD-F25), T-F202,
T-F301, T-F402 (P-F7), T-F504, T-F505, T-F601, T-F602 (INV-F15, DD-F27), T-F603 (DD-F26) y
trazabilidad. Sin tareas nuevas ni cambios de orden. Sistema visual sin cambios.
**Cuarta revisión 2026-10-13** (`ui.md` Revisión 4): addendum al contrato **v0.5.0** (decimosexta
revisión del backend, aprobada el 2026-10-12: DD-44 a DD-49). Cierra la lista "Dependiente de la
revisión 16". Tareas afectadas:
- tabla de dependencias;
- T-F004 (contrato v0.5.0);
- T-F101 (`email_not_verified`, `rate_limited` por contexto, DD-F29);
- T-F104 (INV-F16; refetch de la sesión al enfocar, DD-F28);
- T-F202 (`429` del cupo global);
- T-F402 (P-F7 aprobada);
- T-F404 (P-F10, DD-F30);
- T-F405 (DD-F30; el reset confirma el email);
- T-F406 (`useResendEmailVerification` pasa a `features/auth/session.ts`);
- T-F501 a T-F504 (BR-F14, `429` de DD-48, `403 email_not_verified`, `401` de DD-44);
- T-F506 (`VerifyToInviteNotice`, `useInviteBlockedReason`);
- prueba independiente de F4 y F5, T-F702 y trazabilidad.

Sin tareas nuevas ni cambios de orden. Sistema visual sin cambios.

**Enmienda H-16 (2026-10-13, aprobada por el usuario)** (`ui.md` Revisión 4, enmienda H-16;
[`revision-16-auditoria.md`](revision-16-auditoria.md) §3.7): sin cupo por usuario, el reenvío de
la confirmación responde `429 rate_limited` con `Retry-After` (hasta 1200 s) en lugar de `202` sin
enviar. DD-F30 queda reemplazada. Tareas afectadas: T-F101 (`Retry-After: 1200`), T-F404 y T-F405
(sin la línea de los 20 minutos; `429` del cupo por IP o por usuario; dos cupos agotados), T-F502
(aviso W), dependencias y prueba independiente de F4, y trazabilidad. No cambian T-F004 (el
contrato sigue en v0.5.0 y los tipos generados son los mismos), T-F402 (P-F7: el reset sigue con
`202`) ni T-F506. Sin tareas nuevas ni cambios de orden.

**Enmienda DD-F31 y estado del backend (2026-10-14, *Accepted*: aprobada por el usuario el 2026-10-14)** (`ui.md` Revisión 4, enmienda
DD-F31): (1) el reenvío de la confirmación a un email ya confirmado responde `202` sin enviar; con
un `/me` viejo, C-01, el aviso W y S-05 decían "Listo, te lo reenviamos". Tras el `202` se vuelve a
pedir `/me` y el texto sale de esa lectura (DD-F31, INV-F17), y S-05 no ofrece reenviar si el email
ya está confirmado. Sin cambios en el backend ni en el contrato. (2) Las Fases 0 a 10 del backend
están en `main`: se actualizan el estado de las dependencias y las pruebas independientes de F4 y
F5. Tareas afectadas: T-F404, T-F405, T-F406, T-F502 y trazabilidad. Sin tareas nuevas ni cambios
de orden.

**Enmienda de versiones (2026-10-15)** (`ui.md`, enmienda de versiones; nota 2026-10-15 de
ADR-017): al arrancar F0, la regla de versiones chocó con dos *peer dependencies*. (1) React
Router: la última estable es 8.4.0 y el usuario decidió adoptarla en lugar de v7 (misma librería,
mismo modo *data*; ningún test de F0 a F7 depende de algo que cambie en v8). (2) TypeScript: queda
en 5.9.3, la única versión que aceptan a la vez `openapi-typescript` y `typescript-eslint` sin
forzar la instalación. La regla pasa a "la última estable compatible con las *peer dependencies*
del conjunto", y la excepción queda registrada en las convenciones. El usuario confirmó la regla y
la excepción el 2026-10-15 (`ui.md` P-F12). Tareas afectadas:
convenciones (versiones), T-F001 (versiones, `tsconfig`, Node, verificación de dependencias) y
T-F006 (imports del router, sin `future` ni `middleware`, test de humo de navegación). Sin tareas
nuevas ni cambios de orden.

**Enmienda de F0 (2026-10-15; `ui.md` P-F13, P-F14 y P-F15 aprobadas por el usuario el
2026-10-16)** (`ui.md`, enmienda de F0;
ADR-027): (1) escaneo de vulnerabilidades de npm. ADR-027, nuevo, resuelve la fila T-F009 ↔ ADR-026.
T-F010 es nueva: `make web-vuln` y el job `make web-vuln` del workflow `vulncheck`. (2) Un `401`
con cambios sin guardar en S-11 ya no queda frenado por el aviso de salida (DD-F32, INV-F18).
Cambian T-F103 (URL de sesión vencida), T-F105, T-F301 (línea nueva del login), T-F602 y T-F605.
(3) Log del `503` de la SPA sin compilar: hallazgo H-17 para el `backend-architect`. T-F011 es
nueva y depende de su decisión (plan DD-50, propuesta). Convenciones: clasificación de
dependencias. Comandos: `make web-vuln`. Sin cambios de orden: T-F010 y T-F011 no bloquean F1, y
las filas nuevas de T-F103, T-F301 y T-F602 entran con su fase.

**Enmienda de F1 (2026-10-16; `ui.md` P-F16 aprobada por el usuario el 2026-10-16)** (`ui.md`,
enmienda de F1): dos huecos de T-F101/T-F102. (1) `token_invalid` en `generic` y en cualquier
contexto sin variante propia: "Este enlace ya no sirve." / "Pedí uno nuevo." (`ui.md` §12.2). (2)
`formatRetryAt` pasa de T-F302 a T-F102: se implementa en F1 con la firma de `ui.md` §15.4 y las
reglas de §13.2, porque el texto de `login_locked` lo necesita; T-F302 lo usa y no lo reimplementa.
Cambian T-F101 (filas nuevas), T-F102, T-F302 y la trazabilidad. Sin tareas nuevas ni cambios de
orden.

**Enmienda de F1, P-F17 (2026-10-16; `ui.md` P-F17 aprobada por el usuario el 2026-10-16)**
(`ui.md`, enmienda de F1, P-F17): `login_locked` sin `Retry-After` va sin hora; `minutes` de
`formatRetryAt` son minutos de reloj, mínimo 1, con "1 minuto" en singular; `LockedNotice` recibe
`title` y `description` de `messageForError` en vez de una `Date`; INV-F12 alineada con ADR-023
(zona del navegador sin sesión). Cambian T-F101 (filas nuevas, necesarias para cerrar F1), T-F301
(fila nueva), T-F302 y la trazabilidad. Sin tareas nuevas ni cambios de orden.

**Enmienda de F1, P-F18 (2026-10-16; `ui.md` P-F18 aprobada por el usuario el 2026-10-16)**
(`ui.md`, enmienda de F1, P-F18): (1) `RequireSession` muestra el error a pantalla completa solo sin
sesión en caché (`isLoadingError`); un refetch fallido conserva el shell, sin aviso. (2)
`ApiError.receivedAt`, y la hora de `login_locked` calculada con ese instante. (3) `AppShell` con
`lazy` (grupo 2 de `ui.md` §23). (4) Título "… · CRM" y foco en la pantalla de error de render; sin
sesión, toda pantalla termina en "· CRM". Cambian T-F005 (fila nueva, se implementa en F1), T-F101,
T-F102, T-F104, T-F105, T-F106, T-F107, T-F301, T-F302, el checkpoint de F1 y la trazabilidad. Sin
tareas nuevas ni cambios de orden. Los cuatro puntos se cierran en F1; la fila de T-F301 entra con F3.

**Enmienda de F3, P-F19 (2026-10-17; `ui.md` P-F19 aprobada por el usuario el 2026-10-17)**
(`ui.md`, enmienda de F3, P-F19): (1) las queries que usan el shell o más de una feature viven en
`api/` (`useTenant` y `logoUrl` en `api/tenant.ts`, `useIndustryTemplates` en
`api/industryTemplates.ts`), y `features/tenant/api.ts` y `features/auth/api.ts` las reexportan
(`ui.md` §9.1, §15.4, §22). (2) `useIndustryTemplates` devuelve `{ items: IndustryTemplate[] }`
(`ui.md` §11.1, §15.4). (3) La espera del `503` con `Retry-After` sigue DD-F25, como la de
`rate_limited` (`ui.md` §12.2). (4) Una fila de T-F101 aclara que `receivedAt` queda en 14:20
mientras el reloj del render avanza a 14:27. Cambian T-F101 (fila nueva del `503` y una fila
aclarada), T-F107, T-F203, T-F205 y la trazabilidad. El código de F1 a F3 ya cumple los cuatro
puntos: la fila nueva de T-F101 pasa sin cambiar código. Sin tareas nuevas ni cambios de orden.

**Enmienda de F4, P-F20 (2026-10-20; `ui.md` P-F20 aprobada por el usuario el 2026-10-20)**
(`ui.md`, enmienda de F4, P-F20): tres puntos de la revisión 1 del PR #39. (1) La marca del aviso
C-01 es `crm.verifyBanner.dismissed` = `'true'`, sin el email, en `lib/verifyBannerDismissal.ts`;
la borran los puntos de INV-F03. (2) `EmailVerificationBanner` y `VerifyToInviteNotice` reciben
`resendStatus` y `errorMessage`, que es el objeto de `messageForError(error,
'resendVerification')` tal cual, nunca un texto suelto (DD-F29). (3) INV-F19: los mensajes con
anuncio cortés se escriben en una `LiveRegion` montada antes que su texto. Cambian T-F106 (fila de
C-02), T-F404, T-F405 y T-F406, que se corrigen en la rama del PR #39; T-F502, T-F505 y T-F506
(F5); T-F603 (F6); T-F703 y T-F705 (F7), y la trazabilidad. Sin tareas nuevas ni cambios de orden.

**Enmienda de F6, P-F21 (2026-10-21; `ui.md` P-F21 aprobada por el usuario el 2026-10-21)**
(`ui.md`, enmienda de F6, P-F21): huecos y desviaciones de la implementación de F6 y hallazgos 1 y 2
de la revisión 1 del PR #43. (1) Textos y foco del diálogo de "Quitar" y del aviso de salida; región
"Cargando los datos de tu empresa". (2) DD-F27 revisada: "Argentina" suma los seis nombres
anteriores de las zonas del país. (3) DD-F26 revisada: una subida incierta solo es éxito si el
logo vigente tiene los bytes enviados. (4) `prepareLogo` lee el archivo entero después de mirar su
tamaño (≤ 20 971 520 bytes); `resized` también si el primer paso de la escalera no entró. (5)
`unknown` es `unsupported_format` (gana T-F604). Cambian T-F602, T-F603, T-F604, T-F605 y la
trazabilidad; se corrigen en la rama del PR #43. Sin tareas nuevas ni cambios de orden.

**Enmienda de F6, P-F22 (2026-10-22; `ui.md` P-F22 aprobada por el usuario el 2026-10-22)**
(`ui.md`, enmienda de F6, P-F22): hallazgos 1 y 2 de la revisión 2 del PR #43. (1) DD-F33 nueva e
INV-F20: los cambios de la empresa (`PATCH /tenant`, `PUT` y `DELETE /tenant/logo`) salen de a uno
por una cola compartida (`scope` de TanStack Query), y cada respuesta que se escribe en `['tenant']`
cancela antes las lecturas en vuelo. (2) DD-F27 revisada: si la zona guardada no está en la lista
de `Intl`, la opción que es la misma zona con otro nombre no se muestra; `ARGENTINA_LEGACY_ZONES`
pasa a mapa. Cambian T-F602, T-F603, T-F605 y la trazabilidad; se corrigen en la rama del PR #43.
Sin tareas nuevas ni cambios de orden.

**Enmienda de F7, P-F23 (2026-10-22; `ui.md` P-F23: opción A elegida por el usuario el 2026-10-22,
detalles (1) a (4) aprobados por el usuario el 2026-10-22)** (`ui.md`, enmienda de F7, P-F23): T-F702 encontró que un
Operador desactivado con la sesión abierta veía "Sin permiso" en lugar del aviso de sesión cerrada.
DD-F34 nueva e INV-F21: `RequirePermission` relee `/me` una vez por entrada cuando el permiso en
caché está denegado (§6.4.1, §14.5). La fila de la desactivación de T-F702 queda más precisa, sin
relajarse. T-F707 suma la corrección con sus tests (`web/src/app/guards/routeGuards.test.tsx`).
T-F704 suma la evidencia que hay que capturar sobre el LCP de `/login`, sin cambiar NFR-F03.
Cambian T-F702, T-F704, T-F707 y la trazabilidad; se corrigen en la rama del PR #45. Sin tareas
nuevas ni cambios de orden.

**Revisión del PR #45, P-F24 (2026-10-23; `ui.md` P-F24, aprobada por el usuario el 2026-10-23 (los puntos (1) a (4), incluido `--destructive-hover`))** (`ui.md`,
revisión del PR #45). (1) DD-F35 nueva e INV-F22: toda salida de sesión pasa por `exitSession`
(`lib/sessionExit.ts`), con un registro por `QueryClient`. `RequireSession` decide con ese registro y
nunca queda esperando una navegación que nadie hace (`ui.md` §6.4.2). (2) "Cerrar sesión" con cambios
sin guardar pregunta antes del `POST`, y ninguna salida pasa por el aviso (INV-F18 ampliada; `ui.md`
§13.8). (3) Lighthouse sale de la tabla de excepciones (está en su última estable) y de `ui.md`;
queda en T-F704 con versión exacta en `package.json`, y la convención de versiones ahora lo dice. (4)
`--primary-hover` y `--destructive-hover` (`ui.md` §19.1) e INV-F23, con una regla de ESLint. Cambian
las convenciones (versiones) y T-F704; T-F707 suma dos bloques, y cambia la trazabilidad. Se corrigen
en la rama del PR #45. Ningún test existente cambia. Sin tareas nuevas ni cambios de orden.

**Ajustes de la implementación de P-F24 (2026-10-23; `ui.md` §6.4.2, DD-F35, INV-F22, S-F16,
RF-19; revisados por `frontend-architect`, sin cambios de producto)**. Tres desvíos del texto,
aceptados:

1. S-F16 resultó falso con el chunk de `/login` pendiente. La salida termina con `router.subscribe`
   (`navigation.state === 'idle'`), y la promesa de `navigate` queda de respaldo.
2. La salida que llegó a `/login` se borra cuando se desmonta el último `RequireSession`, no cuando
   el router publica la ruta.
3. Durante una salida, `RequireSession` no lee `['session']` (se parte en dos), así que no sale
   ningún `GET /me` hasta el login. G1 y G6 de T-F707 se ajustan a eso.

Además, `useLogout` y `useConfirmPasswordReset` ya no esperan un `cancelQueries` antes de la salida
(`clear()` cancela las lecturas en vuelo), y `ConfirmDialog` entra al chunk del shell (lo mide T-F704
frente a NFR-F05). Cambian T-F707 (G1, G6, tests existentes, mutaciones y refactor) y la
trazabilidad. Ningún test existente cambia. Sin tareas nuevas ni cambios de orden.

**Revisión del PR #45, P-F25 (2026-10-23; `ui.md` DD-F36, INV-F13, S-F17; aprobada por el usuario el 2026-10-23: A, lista cerrada y corrida manual en WebKit de macOS)**. El JPEG del logo que codifica WebKit de macOS sale con un `APP1`/`Exif` de 76 bytes que
agrega el codificador de Apple, sin datos de la foto. El E2E de T-F706 falla en macOS y pasa en CI.
`encodeBitmap` pasa todo JPEG por `withoutJpegMetadata` (`features/tenant/logo/jpegMetadata.ts`),
que antes del primer `SOS` deja solo `APP0`, `APP2` ICC y `APP14` Adobe. T-F706 suma dos aserciones
y una corrida en WebKit de macOS antes de liberar, y T-F707 suma un bloque. Cambian "qué se
sustituye" y la trazabilidad. Ningún test existente cambia. Sin tareas nuevas ni cambios de orden.

### Convenciones de esta sección

- `[T]` = tarea de test. Va **antes** de la tarea de código que la hace pasar, y el test debe
  fallar por la razón correcta antes de implementar (Red).
- Trazabilidad: `US-n` (historia de la spec), `FR-`, `SC-`, `P-` (plan), `DD-` (plan), `BR-F`,
  `INV-F`, `DD-F`, `NFR-F`, `H-` (hallazgos) y secciones de `ui.md`; `ADR-`.
- **Nombres por funcionalidad** (misma regla que el backend, 2026-10-14): archivos, componentes,
  hooks, tests (`*.test.ts(x)` junto al código), specs de Playwright (`web/e2e/<flujo>.spec.ts`),
  handlers y fixtures de MSW se nombran por la funcionalidad o el recurso (`features/users/…`,
  `invite-user.spec.ts`, `usersHandlers`), **nunca** por la fase (`F5`), la tarea (`T-F502`), la
  revisión ni el id de un caso. Los `describe`/`it` describen el comportamiento que percibe el
  usuario. La trazabilidad va en un comentario arriba del `describe` o del `it`:
  `// T-F502 (BR-F14, DD-48): …`. Un `it` puede empezar con el id del caso seguido de la
  descripción.
- **Se prueba lo que el usuario percibe**: consultas por rol y nombre accesible
  (`getByRole('button', { name: 'Crear cuenta' })`), nunca por clase CSS ni estructura del DOM;
  nada de estado interno ni conteo de renders.
- Tests de pantalla con el **árbol de rutas real** (`createMemoryRouter`), un `QueryClient` nuevo
  por test y la red interceptada con **MSW**; handlers y fixtures tipados con los tipos generados
  del contrato y con datos ficticios.
- **Qué se sustituye y qué no** (ADR-022):

  | Se sustituye | Nunca se sustituye |
  |---|---|
  | La red, con MSW (`onUnhandledRequest: 'error'`) | Hooks de datos, `QueryClient`, router, React Hook Form, Zod |
  | El reloj (`vi.useFakeTimers` / `now` inyectado) donde hay horas | Componentes de shadcn/Radix (se usan a través de su accesibilidad) |
  | `window.location.reload` (espía) en el test de `vite:preloadError` | El backend en los E2E (Fase F7) |
  | `Intl.DateTimeFormat().resolvedOptions().timeZone` en el test del registro | Las funciones puras de preparación del logo (firma, dimensiones, plan) |
  | El adaptador de canvas del logo (`decodeImage`, `encodeBitmap`): como parámetro de `prepareLogo` en sus tests y con `vi.mock` del módulo `features/tenant/logo/canvas.ts` en los de pantalla (jsdom no tiene `createImageBitmap` ni canvas) | El adaptador de canvas real en los E2E (T-F706) |
  | *(P-F25)* El codificador del navegador (`getContext` y `toBlob` del prototipo de `HTMLCanvasElement`), solo en `features/tenant/logo/canvas.test.ts`, para probar lo que `encodeBitmap` hace con los bytes que devuelve | `withoutJpegMetadata` (la función pura que quita los metadatos), también dentro de ese test |
  | — | El certificado y la cookie en los E2E: HTTPS real con la CA de mkcert (`ui.md` §21.3) |

- En jsdom la barra inferior y la lateral están ambas en el DOM (no hay CSS aplicado): los tests
  eligen con `within(getAllByRole('navigation', …)[0])` o equivalente.
- Los tests con MSW **no** necesitan el backend ni certificados. La **prueba independiente** de
  cada fase sí: columna "Backend necesario" de la tabla de dependencias, y la preparación de HTTPS
  local de `ui.md` §21.3 (`mkcert -install`, `make dev-certs`, `NODE_EXTRA_CA_CERTS`). Cualquier
  navegador del piso de NFR-F02 sirve para desarrollar.
- Versiones *(enmienda de versiones, 2026-10-15)*: la última estable de cada librería
  **compatible con las *peer dependencies* del conjunto, sin `--force` ni
  `--legacy-peer-deps`**, al arrancar la Fase F0; fijadas en `package-lock.json` y escritas en
  `package.json` como versión exacta, sin `^` ni `~` *(precisado en la revisión del PR #45, P-F24
  (3))*; T-F001 reporta
  las versiones elegidas. Una librería que queda por debajo de su última estable se registra en
  esta tabla, con el motivo y la condición para revisarla; cada actualización de dependencias
  revisa la tabla:

  | Librería | Versión fijada | Última estable (2026-10-15) | Motivo | Se revisa cuando |
  |---|---|---|---|---|
  | `typescript` | 5.9.3 | 7.0.2 | (1) `openapi-typescript` 7.13.0 (la última) declara `peerDependencies.typescript: ^5.x`; (2) `typescript-eslint` 8.71.2 (la última) declara `>=4.8.4 <6.1.0`. 5.9.3 es la última versión que satisface las dos | `openapi-typescript` y `typescript-eslint` acepten TypeScript ≥ 6: se sube a la última que acepten las dos, en un PR propio con `npm run check` en verde |
  | `eslint` | 9.39.5 | 10.12.0 | `eslint-plugin-jsx-a11y` 6.10.2 (la última) declara `peerDependencies.eslint: ^3 \|\| ^4 \|\| ^5 \|\| ^6 \|\| ^7 \|\| ^8 \|\| ^9`; 9.39.5 es la última compatible | `eslint-plugin-jsx-a11y` acepte ESLint ≥ 10; se sube a la última compatible con `npm run check` en verde |
  | `@eslint/js` | 9.39.5 | 10.0.1 | `@eslint/js` 10.0.1 declara `peerDependencies.eslint: ^10.0.0`; se alinea con ESLint 9.39.5, limitado por `eslint-plugin-jsx-a11y` 6.10.2 | `eslint-plugin-jsx-a11y` acepte ESLint ≥ 10; se actualiza junto con ESLint y `npm run check` en verde |
- **Clasificación de dependencias** *(enmienda de F0, ADR-027 §2)*: va en `dependencies` todo
  paquete cuyo JavaScript llega a `web/dist`. Va en `devDependencies` lo que solo corre en desarrollo
  o en CI (build, tests, lint, generadores, el CLI de shadcn) y los paquetes que solo aportan CSS
  (`tailwindcss`, `tw-animate-css`, `shadcn`). Un archivo de `src/` que no es de test solo importa
  una `devDependency` si queda fuera del bundle de producción (hoy, las devtools de TanStack Query
  detrás de `import.meta.env.DEV`). La pasada de producción de `make web-vuln` depende de esta regla
  (I-2): se revisa en cada PR que toca `package.json`.

### Comandos de validación (los crea la Fase F0)

Se corren en `web/` salvo los de `make`.

| Comando | Qué corre |
|---|---|
| `npm run dev` | Vite en `https://localhost:5173` (`server.https` con `../.certs/`, `strictPort`) con *proxy* de `/api` a `https://localhost:8443` (sin `changeOrigin`, con verificación de certificado). Requiere `make dev-certs`, `crm serve` en HTTPS local con `APP_BASE_URL=https://localhost:5173` y `NODE_EXTRA_CA_CERTS` exportada (`ui.md` §21.3) |
| `npm run gen:api` | `openapi-typescript` con `redocly.yaml` → `src/api/generated/NNN.ts` |
| `npm run lint` | ESLint + `prettier --check` + verificación de que `gen:api` no produce diferencias |
| `npm run typecheck` | `tsc -b` |
| `npm test` | `vitest run --typecheck` (unitarios, pantallas con MSW y tests de tipos `*.test-d.ts`) |
| `npm run build` | `tsc -b && vite build` (imprime tamaños gzip de cada chunk) |
| `npm run check` | `lint` + `typecheck` + `test` + `build`. **Es el checkpoint de cada fase** (no necesita certificados) |
| `npm run e2e` | Playwright contra el binario en `https://localhost:8443` (`make build`, `make dev-certs`, `docker compose up`, `crm serve` en el modo "Binario completo" de plan §10.5.1; `NODE_EXTRA_CA_CERTS` exportada) |
| `make web-build` | `cd web && npm ci && npm run build` |
| `make web-check` | `cd web && npm ci && npm run check` |
| `make build` | `web-build` y después `go build` (binario con la SPA embebida) |
| `make check-all` | `make check` (backend) + `make web-check` |
| `make web-vuln` | *(Enmienda de F0, ADR-027)* `npm audit` en `web/`, en dos pasadas que corren siempre: producción (`--omit=dev`) bloquea desde `low`; el árbol completo bloquea solo `critical` y lista el resto. No instala nada. Necesita red y su resultado cambia con la base: **no** es parte de `make web-check` ni de `make check-all`. Lo corre el job `make web-vuln` del workflow `vulncheck`. `WEB_VULN_DIR=<dir>` (con `=`, como `VULN_DIR`) analiza otro proyecto; se usa solo en los controles de T-F010 |
| `make dev-certs` | (del backend, T-B014) genera `.certs/localhost.pem` y `.certs/localhost-key.pem` con mkcert |

### Dependencias con el backend

| Fase | Necesita del backend (prueba independiente) | Hallazgos |
|---|---|---|
| F0 | T-B005 (mux raíz con `RootDeps.SPA`, TLS local en `serve`) y T-B204 (middlewares comunes) para T-F007/T-F008; T-B014 (`make dev-certs`) para T-F006; T-B013 para T-F009 | H-1, H-8 y H-10 resueltos (DD-22, DD-29, DD-24) |
| F1 | T-B310 (`/me`) | — |
| F2 | T-B302, T-B306, T-B310; para ver el `429` del cupo global, T-B1008 (Fase 10) | H-3/H-10 resueltos (DD-24): HTTPS local en cualquier navegador. Revisión 16 incorporada (DD-49, DD-F29) |
| F3 | T-B405 | — |
| F4 | T-B507; `APP_LINK_*` con los defaults de DD-14; para el reset que confirma el email y el cupo por usuario del reenvío, T-B1010 (Fase 10) | Revisión 16 incorporada (DD-46 (2) y (3), con la enmienda H-16; DD-F30 reemplazada); P-F7 aprobada; P-F10 aprobada (sí, 2026-10-13) |
| F5 | T-B607; para el gate de invitar y los `429`, T-B1006 y T-B1010 (Fase 10) | H-4, H-5 resueltos (DD-25, DD-26). Revisión 16 incorporada (DD-44, DD-46, DD-48; P-F8 aplicada, DD-F28); P-F11 cerrada (no, 2026-10-13) |
| F6 | T-B706 (límites de DD-31); DD-42 y DD-43 (contrato v0.4.3) | H-2 y H-11 resueltos (DD-23, DD-31); **H-12 abierto** (prueba en un celular real): no bloquea |
| F7 | Fases 0 a 10 del backend (en `main`) + `compose.yaml` + T-B014 y la receta de CI de plan §10.5.1 | H-7, H-9, H-10 resueltos (DD-28, DD-30, DD-24); supuesto S-12 se valida en T-F701; los flujos de invitación de T-F702 confirman antes el email del Administrador (DD-46) |

**Estado del backend (2026-10-14)**: las Fases 0 a 10 están en `main` (`c7692bd`). La Fase 10
(decimosexta revisión con la enmienda H-16) entró con el PR fdelillo/crm#20 (`e8112b7`); los PR #21
(`b7544f3`) y #22 (`c7692bd`) renombraron por funcionalidad archivos y tests del backend sin
cambiar comportamiento (equivalencias en "Renombre por funcionalidad (2026-10-14)", sección
Backend). Las pruebas independientes de todas las fases F se hacen completas, con el gate de
invitar y los cupos nuevos.

**Revisión 16 incorporada** (`ui.md` Revisión 4, §26): la lista "Dependiente de la revisión 16" de
la tercera revisión queda cerrada. Todas las fases F se pueden implementar contra el contrato
v0.5.0, porque los tests con MSW no dependen de la Fase 10 del backend. P-F10 y P-F11 tienen
default y no bloquean.

- **Fase F0 completa (2026-10-15)**: T-F001 a T-F009 en `feat/001-frontend-skeleton`, desde `main` en `c96cfe0`. `make check-all` en verde. Prueba independiente hecha: binario en `https://localhost:8443` y Vite en `https://localhost:5173` sin aviso de certificado; los cinco `curl -I` sin `-k` traen las cabeceras de `ui.md` §21.1–21.2 y no traen HSTS. S-F1 y S-F2 aprobados sin respaldo. Spike de la cookie OK en Chromium y Chrome (`__Host-crm_session` con `Secure`, `HttpOnly` y `SameSite=Lax`) y también en Safari 26.6.2, probado por el usuario contra el binario en `https://localhost:8443`: `signup` 201 y `/me` 200; la cookie `__Host-crm_session` con `Secure`, `HttpOnly`, `SameSite=Lax`, dominio `localhost` y `Path=/`, y no se puede leer desde `document.cookie`. Firefox queda pendiente porque no está instalado. Excepciones de versiones: TypeScript 5.9.3, ESLint y `@eslint/js` 9.39.5. `npm audit` informa 7 vulnerabilidades altas, todas en la cadena de desarrollo del CLI de shadcn (braces/micromatch, GHSA-vfj7-8cjw-p6xm), sin dependencias de producción afectadas. Pendiente de revisión.
- **Enmienda de F0 (2026-10-15; P-F13 y P-F14 aprobadas el 2026-10-16)**: las 7 altas son de desarrollo y están por debajo de `critical`. Con ADR-027 se informan en el log y no bloquean; `braces` no tiene versión corregida. T-F010 (escaneo de npm) hecha en el PR #33; S-F14 validado (`ui.md` §25). T-F011 (log del `503` en `WARN`, DD-50) hecha en el PR #34.
- **Fase F1 completa (2026-10-16)**: T-F101 a T-F108 en `feat/001-frontend-session-shell`, desde `main` en `d0f0e4f` y con `main` en `d8526f8` incorporado. La empezó Codex y la terminó Claude Code. `make check-all` en verde. Enmiendas P-F16, P-F17 y P-F18 de `ui.md`, aprobadas por el usuario el 2026-10-16. Prueba independiente hecha en Chrome 146 contra el binario en `https://localhost:8443`, con TLS estricto y sin sustituir la API: sin sesión, `/settings/users` lleva a `/login?next=%2Fsettings%2Fusers` sin aviso; con un `signup` ficticio, la cookie `__Host-crm_session` tiene `Secure`, `HttpOnly` y `SameSite=Lax` y no se lee desde `document.cookie`; el shell y Ajustes se ven en 375 y 1440, con el foco en el `<h1>` y el título "{Pantalla} · {Empresa}"; al borrar solo esa sesión en la base, la navegación lleva a `/login?…&reason=session_expired` con "Tu sesión se cerró. Ingresá de nuevo para seguir."; el manifest no tiene errores de instalabilidad, `/sw.js` controla la página y la única caché es `crm-offline-v1` con `/offline.html`; sin red se ve la página offline en español. Con fallas simuladas solo sobre `/api/v1/me` y los chunks: un refetch fallido de `/me` conserva el shell (P-F18), y un `404` del chunk inicial recarga una vez y después muestra la pantalla de error con su título. El chunk de entrada pesa 141 kB gzip y no contiene Radix DropdownMenu (checkpoint de P-F18). Pendientes manuales del usuario: el menú "Instalar" de Chrome, Safari y el foco físico al volver a la pestaña. Pendiente de revisión.

---

### Fase F0 — Esqueleto del frontend (Setup)

**Objetivo**: existe `web/` con Vite + React + TypeScript, Tailwind + shadcn, router, TanStack
Query, tipos generados del contrato, cliente HTTP con errores normalizados, harness de tests con
MSW, lint; el desarrollo corre sobre HTTPS local; el binario Go embebe y sirve la SPA con las
cabeceras de `plan.md` §10.7; CI corre todo.

**Prueba independiente**: `make check-all` en verde en CI; `make build` + `crm serve` en el modo
"Binario completo" (plan §10.5.1) y abrir `https://localhost:8443/login` sin aviso de certificado
muestra la pantalla provisoria de Ingresar; `npm run dev` y abrir `https://localhost:5173/login`
muestra lo mismo con recarga en caliente; `curl -I` (sin `-k`) sobre `https://localhost:8443/`,
`/settings/users`, un asset con hash, un asset inexistente y `/api/v1/no-existe` devuelve las
respuestas de `ui.md` §21.1–21.2 (sin `Strict-Transport-Security`, porque es modo local).

**T-F001 — Proyecto `web/`, TypeScript y lint** · ADR-015, `ui.md` §9.1, §22
- Plantilla Vite React + TypeScript en `web/`; React 19 (≥ 19.2.7, piso de React Router 8);
  TypeScript **5.9.3** (excepción de las convenciones); `strict` y `noUncheckedIndexedAccess`;
  `target` y `lib` ES2022 o posterior en `tsconfig.app.json` (React Router 8 se publica en ES2022);
  alias `@/*`; `engines.node` y `.nvmrc` con Node LTS (≥ 22.22.0, piso de React Router 8); `npm`.
- ESLint (typescript-eslint, `react-hooks`, `jsx-a11y`, `no-console`) + Prettier. Reglas
  `no-restricted-imports` de `ui.md` §9.1: `components/**` no importa `@/api`, `@/features`,
  `@/app`; `features/X` no importa `features/Y` salvo `features/auth/session`; `fetch` solo en
  `src/api/**` y `features/tenant/api.ts` (subida del logo); `createImageBitmap` y canvas solo en
  `features/tenant/logo/canvas.ts`.
- `index.html` base: `lang="es-AR"`, viewport sin bloquear zoom, `theme-color`, `manifest`,
  `apple-touch-icon`, `<noscript>` (`ui.md` §19.3).
- `.gitignore`: `web/node_modules`, `web/dist/*` salvo `web/dist/.gitkeep`, `web/.api-bundle`
  (`.certs/` ya lo ignora T-B014).
- Reportar las versiones elegidas de Vite, React, TypeScript, Tailwind, CLI de shadcn, React
  Router, TanStack Query, openapi-fetch, openapi-typescript, React Hook Form, Zod,
  `@hookform/resolvers` (≥ 5.1), Vitest, MSW, Playwright (RF-1). Toda versión por debajo de su
  última estable tiene que figurar en la tabla de excepciones de las convenciones (hoy, solo
  TypeScript). React Router: 8.x, solo el paquete `react-router` (`react-router-dom` no existe en
  v8).
- **Verificación de dependencias**: `npm ci`, sin `--force` ni `--legacy-peer-deps`, termina sin
  conflictos de *peer dependencies*, y `npm ls --all` no marca ningún paquete como `invalid`.
- **Verificación**: un archivo de fixture en `components/` que importa `@/api/client` hace fallar
  `npm run lint` (se borra después de comprobarlo).

**T-F002 — Tailwind v4, shadcn/ui y tokens** · ADR-016, `ui.md` §19, NFR-F02, NFR-F07, NFR-F08
- `shadcn init` (base Radix, íconos lucide, alias). Variables de `ui.md` §19.1 (incluidas
  `--success*` y `--warning*`), fuente del sistema, `--radius`, regla global de
  `prefers-reduced-motion`, alto mínimo de 44 px en botones, inputs e ítems.
- Componentes: `button`, `input`, `label`, `field`, `radio-group`, `select`, `alert`,
  `alert-dialog`, `dropdown-menu`, `badge`, `card`, `skeleton`, `separator`, `sonner`.
- `build.target` explícito: `chrome112`, `edge112`, `firefox128`, `safari16.4`, `ios16.4`
  (NFR-F02: Chrome 112 por `createImageBitmap` con orientación EXIF).

**T-F003 [T] — Harness de tests con MSW** · ADR-022, supuesto S-F2
- **Red**:

  | Caso | Esperado |
  |---|---|
  | Un `Request` con URL absoluta (`${window.location.origin}/api/v1/me`) enviado con `fetch` en jsdom (lo que hace openapi-fetch) | MSW lo intercepta y devuelve el JSON del handler |
  | Un request sin handler | el test falla con un mensaje que nombra método y URL |
  | Dos tests seguidos | caché de Query, handlers de MSW (`resetHandlers`) y `sessionStorage` limpios entre tests |
  | `user-event` sobre un botón de shadcn | el click llega (smoke de la integración con Radix) |
- **Green**: `vitest.config` (jsdom, `setupFiles`), `src/test/setup.ts` (jest-dom, ciclo de MSW),
  `src/test/msw/server.ts` y `handlers.ts` (vacío), `src/test/fixtures.ts` con *builders* tipados
  (`buildSessionInfo`, `buildCurrentUser`, `buildTenant`, `buildUser`, `problem(code, status,
  extra)`) con datos ficticios.
- **Refactor**: ningún fixture con datos reales; *builders* con valores por defecto y
  `overrides`.
- Si S-F2 falla: probar `happy-dom` y reportar (no cambia código de la app).

**T-F004 [T] — Tipos generados del contrato y paso multi-spec** · ADR-018, ADR-014, DD-17, INV-F05, supuesto S-F1
- **Red** (tests de tipos `src/api/schema.test-d.ts` y un spike), contra el contrato **v0.5.0**:

  | Caso | Esperado |
  |---|---|
  | Tipo de la respuesta `200` de `paths['/me']['get']` | igual a `SessionInfo` |
  | `ErrorCode` | incluye `email_already_registered`, `email_taken`, `last_admin`, `token_invalid`, `payload_too_large`, `unsupported_media_type`, `method_not_allowed` (v0.4.0) y `email_not_verified` (v0.5.0) |
  | Respuestas de `paths['/users/invitations']['post']` y de `paths['/users/{userId}/reactivate']['post']` | incluyen `429` (v0.5.0, DD-48) |
  | `User['name']` | `string \| null` |
  | `TenantUpdate['name']` y `TenantUpdate['timezone']` | `string` opcional, sin `null` (DD-43: un `null` da `400`) |
  | `keyof TenantUpdate` | no incluye `base_currency` (DD-15; una clave de más da `400`) |
  | Respuestas de `paths['/auth/signup']['post']` | incluyen `413` (contrato v0.4.1) |
  | Parámetros de query de `paths['/tenant/logo']['get']` | incluyen `v?: string` |
  | Body de `paths['/tenant/logo']['put']` | `multipart/form-data` con la propiedad `file` (el test documenta el tipo generado; si no acepta un `File`, `putTenantLogo` usa `fetch` nativo, `ui.md` §11.3) |
  | `FieldErrorCode` | incluye `required` e `invalid_value` (los que usa el `422` del logo con `field: file`) |
  | Utilidad de tipos `AssertDisjoint<keyof Paths001, keyof PathsOtra>` con claves disjuntas | compila |
  | La misma utilidad con una ruta repetida (fixture de tipos) | error de compilación (`@ts-expect-error`) |
  | **Spike S-F1**: contrato de prueba `web/test-fixtures/openapi/999.yaml` con `$ref` externo a `Problem` de 001 generado con `gen:api` | el tipo generado tiene `code: ErrorCode`; si no, aplicar el respaldo `redocly bundle` (`ui.md` §11.4) y reportar |
  | Editar a mano `src/api/generated/001.ts` | `npm run lint` falla |
- **Green**: `web/redocly.yaml` (entrada `001` → `src/api/generated/001.ts`), script `gen:api`,
  `src/api/schema.ts` (`paths` combinados), `src/api/types.ts` (alias de `ui.md` §11.2), chequeo
  de actualización en `lint`. Archivos generados versionados.
- **Refactor**: el fixture del spike queda fuera de `redocly.yaml` de producción.

**T-F005 [T] — Cliente HTTP y normalización de errores** · ADR-018, ADR-009, `ui.md` §11.3, P-F18
- **Red** (unitario sobre `toApiError`/`unwrap`/`isRetryable` y cliente con MSW):

  | Respuesta o situación | Esperado |
  |---|---|
  | `409` problem+json `email_already_registered` con `suggested_action` | `kind: 'problem'`, `status: 409`, `code`, `suggestedAction: 'password_reset'` |
  | `422` `ValidationProblem` con 2 errores | `fieldErrors` con los 2, en orden |
  | `429 login_locked` con `Retry-After: 900` | `retryAfterSeconds: 900` |
  | `429` sin `Retry-After` | `retryAfterSeconds: null` |
  | *(P-F18)* `429 login_locked` y `fetch` que rechaza, con el reloj fijado (`vi.setSystemTime`) | `receivedAt` = ese instante en ms, en los dos casos |
  | `503` `service_unavailable` con `Retry-After: 2` (registro, DD-33, contrato v0.4.0) | `retryAfterSeconds: 2`; `isRetryable` → `true` |
  | `405` problem+json `method_not_allowed` con `Allow: GET` | `kind: 'problem'`, `code: 'method_not_allowed'` |
  | `500` con `instance` | `requestId` = `instance` |
  | `403` problem+json `forbidden` (como el rechazo de CSRF, DD-30) | `kind: 'problem'`, `code: 'forbidden'` |
  | `502` con cuerpo HTML | `kind: 'unexpected'`, `status: 502`, `code: null` |
  | problem+json con un `code` que no está en el enum | `kind: 'problem'`, `code: null`, `problem` conservado |
  | `fetch` rechaza (sin red) | `kind: 'network'`, `status: null` |
  | `unwrap` con `data` | devuelve `data` |
  | `isRetryable` | `true` para red y `503`; `false` para `500`, `429` y demás `4xx` |
  | `api.GET('/me')` con MSW | URL `${origin}/api/v1/me`, respuesta tipada |
  | `api.POST('/auth/login', …)` | `Content-Type: application/json`, body serializado |
- **Green**: `src/api/client.ts`, `errors.ts`, `queryKeys.ts` (`ui.md` §10.3).
- **Refactor**: `toApiError` no depende de React; fuera de su entrada solo lee el reloj, para `receivedAt` (P-F18).

**T-F006 — Esqueleto de rutas, providers y desarrollo con HTTPS local** · ADR-017, ADR-019, DD-24, DD-F23, `ui.md` §6.1, §10.2, §21.3, H-10
- Depende de T-B005 (TLS local en `serve`) y T-B014 (`make dev-certs`).
- `src/app/router.tsx` con el árbol completo de `ui.md` §6.1 y **pantallas provisorias** (solo su
  `<h1>`), guards provisorios que dejan pasar, `lazy` por grupo de rutas; `RootLayout` con
  `<Toaster/>` y `<ScrollRestoration/>`; `createAppQueryClient` con los defaults de `ui.md` §10.2
  (sin los manejadores globales, que llegan en F1); `main.tsx`; `src/test/renderApp.tsx`
  (`createMemoryRouter` con el mismo árbol). *(Enmienda de versiones)* React Router 8 (ADR-017,
  nota 2026-10-15): `createBrowserRouter` y `createMemoryRouter` sin opción `future` ni
  `getContext`; ninguna ruta declara `loader`, `action` ni `middleware`; `RouterProvider` se
  importa de `react-router/dom` en `main.tsx` y en `renderApp.tsx`, y todo lo demás de
  `react-router`.
- Test de humo: cada ruta del árbol muestra su `<h1>` provisorio; una ruta inexistente muestra
  "No encontramos esta página."; desde `/`, navegar a `/settings` con el router de memoria del
  test muestra el `<h1>` de Ajustes y volver atrás muestra el de la pantalla de inicio, sin errores
  en la consola. Es la prueba de que el router de datos de React Router 8 (paquete solo ESM,
  middleware siempre activo) funciona en Vitest con jsdom.
- `vite.config.ts` según la tabla de `ui.md` §21.3: `server.https` con `../.certs/localhost.pem` y
  `../.certs/localhost-key.pem`; si faltan, `npm run dev` termina con "Faltan los certificados de
  desarrollo: corré `make dev-certs` (ver README)."; `server.port: 5173` con `strictPort`;
  *proxy* de `/api` a `https://localhost:8443` **sin** `changeOrigin` (el `Host` sigue siendo
  `localhost:5173`, como espera T-B203) y **sin** `secure: false`.
- **Verificación manual**: sin `NODE_EXTRA_CA_CERTS`, `npm run dev` arranca pero el *proxy* falla
  con un error de certificado (se ve en la consola de Vite); con la variable exportada,
  `fetch('/api/v1/healthz')`… no existe bajo `/api` → `404` problem+json desde la consola del
  navegador en `https://localhost:5173` (demuestra que el *proxy* llega al backend por HTTPS).
- **Spike de la cookie** (manual, cuando el backend tenga T-B306; si no, en el checkpoint de F2):
  con `crm serve` en HTTPS local y `APP_BASE_URL=https://localhost:5173`, en
  `https://localhost:5173` registrarse con `fetch('/api/v1/auth/signup', …)` desde la consola y
  verificar que `fetch('/api/v1/me')` responde `200`, en **Chrome**, **Firefox** y, si hay una Mac,
  **Safari** (esperado: sí en los tres, S-12 del plan). En DevTools, la cookie
  `__Host-crm_session` aparece con `Secure`, `HttpOnly` y `SameSite=Lax`. Reportar el resultado de
  cada navegador; si alguno falla, revisar la tabla de diagnóstico de `ui.md` §21.3 antes de
  volver al arquitecto.

**T-F007 [T] — Handler Go de la SPA** · ADR-019, plan DD-22, DD-24, DD-29, §10.7, INV-22, DD-14, NFR-F10, `ui.md` §21
- Implementa: `backend-developer` (código Go, `testing` nativo, table-driven, ADR-012). Depende de
  T-B005 (mux raíz con `RootDeps.SPA`) y T-B204 (middlewares comunes). Firmas (plan §11.1):
  `func DistFS() fs.FS` y `func NewHandler(dist fs.FS) http.Handler` en el paquete `web` (raíz del
  repo). El handler recibe un `fs.FS` para probarlo con `fstest.MapFS` sin compilar el frontend.
- **Red** (unitario con `fstest.MapFS` + integración del mux raíz con `httptest`, usando
  `app.NewRootHandler` con `RootDeps.SPA = web.NewHandler(fs)`):

  | Request | Esperado |
  |---|---|
  | `GET /` | `200` `text/html`, `index.html`, `Cache-Control: no-cache`, CSP exacta de §10.7 |
  | `GET /settings/users`, `GET /reset-password` | `200` con `index.html` |
  | `GET /assets/index-abc123.js` (existe) | `200`, tipo JavaScript, `Cache-Control: public, max-age=31536000, immutable` |
  | `GET /assets/viejo-def456.js` (no existe) | `404` `text/plain`, `Cache-Control: no-store`, el cuerpo no contiene `<html` |
  | `GET /sw.js` / `GET /manifest.webmanifest` / `GET /offline.html` | `no-cache`; tipos `text/javascript` / `application/manifest+json` / `text/html` con CSP |
  | `GET /icons/icon-192.png` | `public, max-age=86400`; **sin** `Content-Encoding` aunque se pida gzip |
  | `HEAD /` | `200` sin cuerpo |
  | `POST /login` | `405` con `Allow: GET, HEAD` (RFC 9110; igual que el `405` de `/healthz` en el mux raíz) |
  | `GET /api/v1/no-existe` (mux completo) | `404` problem+json `code: not_found` (nunca `index.html`, INV-22) |
  | `GET /api/v1/me` con `Accept-Encoding: gzip` (mux completo) | **sin** `Content-Encoding: gzip` (la API no se comprime, DD-29) |
  | `GET /healthz` (mux completo) | `200` `{"status":"ok"}` del backend |
  | `dist` sin `index.html` (solo `.gitkeep`) | `503` `text/plain` "La interfaz no está compilada (correr `make web-build`)" |
  | Toda respuesta de la SPA con configuración **no local** (`APP_BASE_URL=https://crm.example`) | `X-Request-Id`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Strict-Transport-Security` (middlewares comunes) |
  | Toda respuesta de la SPA con configuración **local** (`APP_BASE_URL=https://localhost:8443`) | las mismas cabeceras **sin** `Strict-Transport-Security` (DD-24) |
  | `Accept-Encoding: gzip` en un asset JS, en `index.html` y en el manifest (de más de 1 KB) | `Content-Encoding: gzip` y `Vary: Accept-Encoding` (supuesto 6 del `research.md` del backend) |
  | `chi.Walk` sobre el router de la API | no incluye rutas de la SPA (T-B801 y el test de rutas contra el contrato siguen igual) |
- **Green**: pasa la tabla.
- **Refactor**: las reglas de caché en una tabla (extensión/prefijo → cabecera), no en `if`
  dispersos.

**T-F008 — Implementar el paquete `web` y conectarlo al mux raíz** · ADR-019, plan DD-22, DD-29
- Implementa: `backend-developer`. `web/embed.go` (`//go:embed all:dist`, `DistFS`), el handler
  (`NewHandler`, envuelto con `gzhttp` con el umbral por defecto), `web/dist/.gitkeep`; en
  `cmd/crm`/`internal/app`, reemplazar el stub de `RootDeps.SPA` (T-B005) por
  `web.NewHandler(web.DistFS())`. `depguard`: `web` solo importa la librería estándar y `gzhttp`
  (T-B011).
- *(Revisión 3)* El *stub* actual es `app.SPAUnavailableHandler()` (`internal/app/ops.go`), usado
  en `cmd/crm/serve.go`; se reemplaza **dentro del literal** `app.RootDeps{…}` que ya es argumento
  directo de `app.NewRootHandler`. El guard de `crm serve` (T-B801, reglas (1) a (6)) tiene que
  seguir en verde: `cmd/crm` importa `web` pero no `net/http`, y no declara valores de tipo
  `RootDeps` ni parámetros de tipo. `app.SPAUnavailableHandler` se conserva (lo usan los tests del
  backend).
- *(Revisión 3, H-15)* `cmd/crm/main_test.go` exige `503` en `GET /login` ("without a built
  SPA"). Con la SPA embebida, el resultado depende de si `web/dist` tiene `index.html` al correr
  `go test`: ajustar el test para aceptar `503` con el texto de "interfaz no compilada" si
  `web.DistFS()` no tiene `index.html`, o `200` `text/html` si lo tiene. `make check` tiene que
  pasar con y sin un `make web-build` previo.

**T-F009 — Makefile, CI y README del frontend** · ADR-019, ADR-022, DD-24
- Targets `web-build`, `web-check`, `build`, `check-all` (tabla de comandos). CI: job de frontend
  con Node LTS y caché de npm que corre `make web-check` (sin certificados); el job de backend no
  necesita el frontend (usa el marcador de `dist`); un job de build que corre `make build` y guarda
  el binario como artefacto para los E2E (el job de E2E con mkcert lo agrega T-F701). Depende de
  T-B013.
- `README`, sección de desarrollo (complementa lo que escribe T-B014: mkcert, `make dev-certs`,
  los tres modos): cómo correr `npm run dev` en `https://localhost:5173` con `crm serve` en
  `:8443` y `APP_BASE_URL=https://localhost:5173`; exportar `NODE_EXTRA_CA_CERTS` antes de
  `npm run dev` y `npm run e2e`; cómo correr el E2E local contra `https://localhost:8443`; la
  tabla de diagnóstico de `ui.md` §21.3. Sin recomendar un navegador en particular.

**T-F010 — Escaneo de vulnerabilidades de npm (`make web-vuln`)** · ADR-027 (aprobado por el usuario el 2026-10-16, `ui.md` P-F13), ADR-026 §3 y §5
- Implementa: `frontend-developer`, con P-F13 aprobada.
  1. `Makefile`: target `web-vuln` (en `.PHONY`) con las dos pasadas de ADR-027 §3. Las dos corren
     siempre, aunque falle la primera, y el target falla si falla cualquiera. Sin `npm ci`. La
     variable `WEB_VULN_DIR` (por defecto `web`) se fija con `=` y no con `?=`, como `VULN_DIR` (nota
     2026-10-14 de ADR-026, punto 2). Comentario: necesita red, no entra en `web-check` ni en
     `check-all`, remite a ADR-027.
  2. `.github/workflows/vulncheck.yml`: job `npm-audit`, nombre visible `make web-vuln`, según
     ADR-027 §5 (mismos SHA de `checkout` y `setup-node` que `ci.yml`; `persist-credentials: false`;
     sin caché; un solo paso; sin `continue-on-error` ni `|| true`).
  3. README: `make web-vuln` en la tabla de comandos y en el párrafo del workflow `vulncheck`.
- **Controles** (Red/Green). Los proyectos de prueba se arman en un directorio temporal fuera del
  repo y nunca se versionan (ADR-027 I-4):

  | Control | Esperado |
  |---|---|
  | `make web-vuln` sobre `main` | Código 0. El log de la segunda pasada lista las altas de `braces` (o lo que haya ese día) |
  | Lo mismo con `web/node_modules` borrado | Mismo resultado (S-F14). Si falla, el job agrega `npm ci --ignore-scripts` y se reporta |
  | Proyecto temporal con una dependencia de **producción** que tiene un aviso conocido `low` o `moderate` | Primera pasada ≠ 0; `make web-vuln` ≠ 0 |
  | Proyecto temporal con un aviso `high` solo en `devDependencies` | Las dos pasadas en 0; el aviso aparece en el log |
  | Registro inalcanzable (`--registry` a un puerto cerrado, o sin red) | ≠ 0 (I-1, S-F14) |
  | La primera pasada falla | La segunda corre igual y su salida está en el log |
- **Checkpoint**: el workflow `vulncheck` en verde en el PR, con los dos jobs. Después del merge, el
  usuario suma **`make web-vuln`** a los checks obligatorios del ruleset de `main`.

**T-F011 [T] — Nivel de log del `503` de la SPA sin compilar** · plan DD-50 (*Accepted* 2026-10-16: mecanismo del `backend-architect`, P-F15 aprobada por el usuario), H-17, `ui.md` §21, P-F15
- Implementa: `backend-developer`. El código va en
  `internal/platform/httpx/middleware.go` (`WithStatusLogLevel` y la precedencia de `Logging`, DD-50)
  y en `internal/app/root.go` (`spaUnlessAPI` la aplica solo a la rama de la SPA). No cambian
  `web/`, `cmd/crm/serve.go` (el guard de T-B801 sigue igual), `RootDeps` ni `.golangci.yml`. No se
  agrega ningún envoltorio del `ResponseWriter`.
- **Red, `httpx`** (`Logging` con un logger que captura las líneas, alrededor de
  `WithStatusLogLevel(503, slog.LevelWarn, h)`; con `Recover` afuera en la fila del `panic`):

  | Caso | Esperado |
  |---|---|
  | `h` responde `503` | `WARN`, `status=503` |
  | `h` responde `500` | `ERROR` |
  | `h` responde `200` y `404` | `INFO` |
  | `h` hace `panic` | `500`, `ERROR` |
  | `h` llama a `SetLogLevel(r, slog.LevelInfo)` y responde `503` | `INFO` (`SetLogLevel` prevalece) |
  | `h` responde `503` sin `Logging` alrededor | La respuesta no cambia y no hay `panic` |

- **Red, mux raíz** (`NewRootHandler` con `NewCommonMiddleware` y un logger que captura las líneas):

  | Caso | Esperado |
  |---|---|
  | `SPA = web.NewHandler(fstest.MapFS{})` (sin `index.html`), `GET /login` | `503`; línea del request con `level=WARN`, `route=spa`, `status=503` |
  | Lo mismo con `Accept-Encoding: gzip` | Igual (el `503` pasa por `gzhttp`) |
  | Lo mismo con `HEAD /` | `503` sin cuerpo, `WARN` |
  | `POST /login` sin `index.html` | `405`, `INFO` (sin cambio) |
  | SPA de prueba que responde `500` / que hace `panic` | `ERROR` / `500` y `ERROR` (sin cambio) |
  | `dist` con `index.html`, `GET /` | `200`, `INFO` |
  | `SPA = app.SPAUnavailableHandler()` | `503`, `WARN` (sin cambio) |
  | API de prueba que responde `503`: `GET /api/v1/x` y `GET /api%2Fv1%2Fx` | `503` de la API, `ERROR` (sin cambio: la regla es solo de la rama de la SPA, INV-22) |
  | Cabeceras y cuerpo del `503` | Idénticos a la fila de T-F007 |
- **Mutaciones** (se aplican, el caso falla y se restauran): la regla alrededor del mux entero, de
  la API o de todo `spaUnlessAPI` (antes del desvío de `/api%2F…`) → falla la fila de la API con
  `503`; condición `>= 500` en vez de `== 503` → fallan las filas del `500`; `SetLogLevel(r,
  slog.LevelWarn)` incondicional en `spaUnlessAPI` → fallan las filas de `200` y de `500`; sin la
  regla → fallan las filas de `WARN` sobre `web.NewHandler`.
- **Green**: pasan las dos tablas y las mutaciones; `make check` en verde, sin cambios en `depguard`
  ni en el guard de T-B801.
- **Refactor**: el nivel lo decide solo `Logging`; `spaUnlessAPI` declara la regla junto a
  `WithRoute("spa", …)`; nada en `web`.
- Mismo PR: la fila del runbook de plan §12.3 ("La interfaz no está compilada"), con el texto de la
  decimoctava tanda de plan §18.

**Checkpoint Fase F0**: `make check-all` en verde local y en CI; la prueba independiente ejecutada
(navegador y `curl` sobre HTTPS); resultados de los spikes S-F1 y S-F2 reportados (y el de la
cookie de T-F006, si el backend ya tiene T-B306).

---

### Fase F1 — Fundacional: errores, sesión, guards y shell

**Objetivo**: toda pantalla con sesión está protegida; un `401` en cualquier lado vuelve al login
con aviso; los permisos ocultan lo que no corresponde; el shell es navegable por teclado y la PWA
es instalable.

**Prueba independiente**: con el backend (T-B310) en HTTPS local, en cualquier navegador con la CA
de mkcert instalada: abrir `https://localhost:5173/settings/users` sin sesión redirige a
`/login?next=%2Fsettings%2Fusers`; con una sesión creada por `curl` (cookie pegada en el
navegador) se ve el shell; borrar la sesión en la base y navegar vuelve al login con "Tu sesión se
cerró"; Chrome ofrece "Instalar app" sobre el binario en `https://localhost:8443`.

**T-F101 [T] — Mensajes por `code` y por campo** · ADR-009, INV-F05, `ui.md` §12.2–12.3, §13.2, §15.4, P-F16, P-F17, P-F18, P-F19, INV-F12
- **Red**:

  | Caso | Esperado |
  |---|---|
  | Test de tipos: el mapa de mensajes es `Record<ErrorCode, …>` | un `ErrorCode` agregado en un fixture de tipos sin mensaje no compila |
  | `messageForError` para cada `code` de §12.2 en contexto `generic` | título y descripción de la tabla |
  | `token_invalid` en `resetConfirm`, `verifyEmail`, `invitationPreview` | los tres textos de §12.2 |
  | *(P-F16)* `token_invalid` en `generic` y en `login` (contexto sin variante propia) | "Este enlace ya no sirve." + "Pedí uno nuevo." |
  | *(P-F16)* `login_locked` con `retryAfterSeconds` 900 y `receivedAt` a las 14:20:00 hora local (P-F18; *(P-F19)* `receivedAt` queda en 14:20:00 mientras el reloj del render avanza a 14:27:00) | "Por seguridad, pausamos el ingreso con este email." + "Hubo varios intentos fallidos. Podés volver a intentar a las 14:35 (en 15 minutos) o restablecer tu contraseña ahora.", con el reloj en 14:20:00 y en 14:27:00: las dos lecturas dicen 14:35 |
  | *(P-F16, P-F17)* `formatRetryAt(900, now)` con `now` a las 14:20:00 hora local / a las 14:20:30 | `{ time: '14:35', minutes: 15 }` / `{ time: '14:36', minutes: 16 }` (minuto siguiente y minutos de reloj, `ui.md` §13.2) |
  | *(P-F17)* `formatRetryAt(10, now)` con `now` a las 14:20:30 / `formatRetryAt(60, now)` con `now` a las 14:20:00 | `{ time: '14:21', minutes: 1 }` / lo mismo |
  | *(P-F17)* `login_locked` con `retryAfterSeconds` 60 y `receivedAt` a las 14:20:00 hora local (P-F18) | "…Podés volver a intentar a las 14:21 (en 1 minuto) o restablecer tu contraseña ahora." |
  | *(P-F18)* El mismo error `login_locked` (900 s, `receivedAt` 14:20:00) con el reloj del sistema en 14:20:00 y después en 14:27:00 | el mismo texto las dos veces ("a las 14:35 (en 15 minutos)"): la hora sale de `receivedAt`, no del reloj |
  | *(P-F17)* `login_locked` sin `Retry-After` (`retryAfterSeconds: null`) | "Por seguridad, pausamos el ingreso con este email." + "Hubo varios intentos fallidos. Podés volver a intentar en unos minutos o restablecer tu contraseña ahora." |
  | `unsupported_media_type`, `payload_too_large` y `malformed_request` en `logo` | textos del logo ("No pudimos subir el logo." con `requestId` para el `400`) |
  | `rate_limited` con `retryAfterSeconds` 3 / 60 / 61 / 1800 / `null` | "unos segundos" / "1 minuto" / "2 minutos" / "30 minutos" / "unos minutos" (DD-F25) |
  | `service_unavailable` con `retryAfterSeconds` 2 en `signup` / sin cabecera | "Probá de nuevo en unos segundos." + "No se creó nada: podés reintentar con los mismos datos." / "Probá de nuevo en unos minutos." |
  | *(P-F19)* `service_unavailable` en `generic` con `retryAfterSeconds` 45 / 60 / 61 / 1800 | "Probá de nuevo en unos segundos." / "Probá de nuevo en 1 minuto." / "Probá de nuevo en 2 minutos." / "Probá de nuevo en 30 minutos." (DD-F25, la misma regla que `rate_limited`) |
  | `method_not_allowed` con `requestId` | "No pudimos procesar el pedido." + "Recargá la página y probá de nuevo." + código (contrato v0.4.0) |
  | `email_not_verified` en `invite`, `userAction` y `generic` (contrato v0.5.0; sin su fila, el mapa no compila) | "Confirmá tu email para invitar a tu equipo." + "Te mandamos un enlace cuando te registraste. Si no lo encontrás, pedí uno nuevo." |
  | `rate_limited` en `signup` con `retryAfterSeconds` 45 / 720 | "Hubo muchos intentos de registro seguidos." + "Esperá unos segundos y probá de nuevo. No se creó nada: podés reintentar con los mismos datos." / lo mismo con "12 minutos" (DD-F29) |
  | `rate_limited` en `invite` y en `userAction` con 360 | "Por ahora no podemos enviar más invitaciones." + "Hay un límite de invitaciones y reactivaciones seguidas para cuidar el envío de emails. Esperá 6 minutos y probá de nuevo." |
  | `rate_limited` en `resendVerification` con 300 / 1200 | "Ya te lo mandamos hace poco." + "Esperá 5 minutos y probá de nuevo." / lo mismo con "Esperá 20 minutos y probá de nuevo." (máximo del cupo por usuario, enmienda H-16) |
  | `internal` con `requestId` | la descripción incluye el código |
  | `kind: 'network'` | "No hay conexión." y `retryable: true` |
  | `kind: 'unexpected'` con `502` / `418` | como `service_unavailable` / como `internal` |
  | `fieldErrorMessage` para cada `FieldError.code` y cada variante por campo de §12.3, incluidas `file` + `required` y `file` + `invalid_value` | textos de la tabla |
  | `fieldErrorMessage` con `invalid_value` en `name`, `company_name`, `legal_name`, `base_currency`, `role`, `password` y en un campo sin variante; `too_long` en `password` | textos de DD-F24: "Tiene que tener entre 1 y 120 caracteres.", "Es demasiado largo (máximo 200 caracteres).", "Elegí la moneda base.", "Elegí un rol.", "Ingresá tu contraseña (hasta 128 caracteres).", "Revisá este dato.", "La contraseña puede tener hasta 128 caracteres." |
  | `logoRejectMessage` para cada `LogoRejectReason` | textos de §13.11.1 |
  | `applyServerFieldErrors` con un campo conocido y uno desconocido | `setError` en el conocido; devuelve el desconocido |
- **Green**: pasa la tabla.

**T-F102 — Implementar `api/errorMessages.ts`** (`messageForError`, `fieldErrorMessage`,
`logoRejectMessage`, `applyServerFieldErrors`) y `formatRetryAt` en `lib/` (firma de `ui.md` §15.4,
reglas de §13.2), que `messageForError` usa para `login_locked`. *(Enmienda de F1, P-F16: antes
estaba en T-F302.)* *(P-F18)* `ApiError.receivedAt` en `api/errors.ts`; `messageForError` arma la
hora de `login_locked` con `formatRetryAt(s, new Date(error.receivedAt))`, nunca con `new Date()`.

**T-F103 [T] — `safeNextPath` y la URL de sesión vencida** · INV-F07, BR-F07, INV-F18, DD-F32
- **Red**:

  | Entrada | Salida |
  |---|---|
  | `null`, `''` | `/` |
  | `/settings/users`, `/settings/users?x=1` | igual |
  | `//evil.example`, `/\evil.example`, `https://evil.example`, `javascript:alert(1)` | `/` |
  | `settings` (sin barra inicial) | `/` |
  | `/%2F%2Fevil.example` | `/` |
  | *(DD-F32)* `sessionExpiredLoginPath({ pathname: '/settings/company', search: '' })` | `/login?next=%2Fsettings%2Fcompany&reason=session_expired` |
  | `sessionExpiredLoginPath({ pathname: '/settings/users', search: '?x=1' })` | `next` = `/settings/users?x=1` codificado; `safeNextPath` de ese `next` lo devuelve igual |
  | `isSessionExpiredRedirect` con la salida de `sessionExpiredLoginPath` | `true` |
  | `isSessionExpiredRedirect` con `/login`, `/login?reason=logged_out`, `/settings`, `/settings?reason=session_expired` | `false` |
- **Green**: pasa la tabla.

**T-F104 [T] — Sesión, guards y manejadores globales** · ADR-017, ADR-018, INV-F01, INV-F02, INV-F03, INV-F06, BR-F04, `ui.md` §6.4, §12.4, §12.5, P-F18
- **Red** (pantallas con MSW):

  | Caso | Esperado |
  |---|---|
  | Ruta con sesión y `/me` pendiente | pantalla de arranque con `aria-busy`; no se ve el formulario de login |
  | `/me` → `401` al entrar a `/settings/users` | `/login?next=%2Fsettings%2Fusers`, **sin** aviso de sesión vencida |
  | `/me` → `200` en `/login` | redirige a `/`; con `?next=/settings/users`, a `/settings/users`; con `?next=//evil.example`, a `/` |
  | `/me` → `503` al entrar a una ruta con sesión (sin sesión en caché) | estado de error a pantalla completa con "Reintentar"; al reintentar con `200` se ve la pantalla |
  | *(P-F18)* Admin en `/settings` con la sesión en caché; pasados los 60 s de `staleTime`, un refetch de `/me` al enfocar la ventana → `503` hasta agotar los reintentos / error de red | el shell y "Ajustes" siguen montados (el mismo nodo `<h1>`, el foco no se mueve); no aparece el estado de error ni otro aviso; el refetch siguiente con `200` no cambia nada visible |
  | Operador en `/settings/users` | "No tenés acceso a esta sección" + "Volver al inicio"; **no** se pidió `GET /users` |
  | Admin en `/settings/users` y `GET /users` → `401 unauthenticated` | caché vacía; `/login?next=%2Fsettings%2Fusers&reason=session_expired` con "Tu sesión se cerró. Ingresá de nuevo para seguir." |
  | Dos queries responden `401` a la vez | una sola navegación |
  | Una mutación responde `401 unauthenticated` | mismo comportamiento |
  | `POST /auth/login` → `401 invalid_credentials` | no navega ni limpia la caché (INV-F02) |
  | Una query responde `403 forbidden` | se vuelve a pedir `/me`; con el rol nuevo sin `settings.manage`, el guard muestra "Sin permiso" |
  | Una mutación responde `403 forbidden` (p. ej. rechazo de CSRF, DD-30) | mensaje "No tenés permiso para hacer esto."; se vuelve a pedir `/me` |
  | Una mutación responde `403 email_not_verified` (DD-46) | no navega; no aparece "Sin permiso" ni "No tenés permiso para hacer esto."; el error llega a la pantalla (INV-F16) |
  | Sesión con `email_verified: false`; la pestaña vuelve a enfocarse a los 10 s (antes de los 60 s de `staleTime`) / lo mismo con `email_verified: true` | se vuelve a pedir `/me` / no se pide (DD-F28) |
  | `['session']` pasa de un usuario a `null` en un refetch al enfocar la ventana | igual que un `401` global (`reason=session_expired`) |
  | Tras el `401`, botón atrás del navegador | se vuelve a pedir `/me`; no se ven datos anteriores |
- **Green**: pasa la tabla.
- **Refactor**: un solo lugar decide "¿es `401 unauthenticated`?"; los guards no conocen la red.

**T-F105 — Implementar sesión y guards**: `features/auth/session.ts` (`useSession`,
`useCurrentSession`, `useCan`), `RequireSession` (error a pantalla completa solo con `isLoadingError`, P-F18), `PublicOnly`, `RequirePermission`,
`ForbiddenState`, manejadores de `createAppQueryClient` inyectados desde `main.tsx`,
`lib/safeNextPath.ts`, `lib/sessionExpiredRedirect.ts` (el manejador de §12.4 y la transición a
`null` de §6.4 arman la URL con `sessionExpiredLoginPath`; DD-F32).

**T-F106 [T] — Shell, Ajustes y accesibilidad base** · BR-F04, INV-F10, INV-F19, NFR-F06, `ui.md` §12.1, §13, §13.8, §13.13, §18, P-F18, P-F20
- **Red**:

  | Caso | Esperado |
  |---|---|
  | Admin en `/` | navegación con "Inicio" y "Ajustes" (ícono y texto); en Ajustes, su nombre, email y "Administrador", y los enlaces "Datos de la empresa" y "Usuarios" |
  | Operador en `/settings` | sin la sección "Tu empresa" |
  | Primer Tab al cargar | enfoca "Saltar al contenido"; Enter mueve el foco a `<main>` |
  | Navegar de Inicio a Ajustes | foco en el `<h1>` "Ajustes"; `document.title` = "Ajustes · {Empresa}" |
  | Ítem de navegación actual | `aria-current="page"` |
  | Encabezado | nombre de la empresa de `['tenant']`; mientras carga, `session.tenant.name`; sin logo, iniciales |
  | Evento `offline` / `online` | aparece / desaparece "Sin conexión. Revisá tu internet." dentro de una región `role="status"` que ya estaba en el DOM, vacía, antes del `offline` y sigue (vacía) después del `online`: el mismo nodo (*(P-F20)* INV-F19) |
  | Una pantalla que lanza un error al renderizar | "Algo salió mal al mostrar esta pantalla" con "Recargar" e "Ir al inicio" |
  | *(P-F18)* Falla el chunk de la primera pantalla (el `lazy` de `/` rechaza en la carga inicial) / una pantalla lanza al renderizar después de navegar desde Ajustes | `document.title` = "Algo salió mal al mostrar esta pantalla · CRM" (no "CRM" ni "Ajustes · {Empresa}"); foco en el `<h1>` |
  | *(P-F18)* Ruta inexistente sin sesión | `document.title` = "No encontramos esta página. · CRM" |
  | `vite:preloadError` la primera vez / la segunda | llama a `reload` (espía) y marca `sessionStorage` / muestra "Hay una versión nueva de la app" + "Actualizar" |
  | Ruta inexistente | "No encontramos esta página." + "Ir al inicio" |
- **Green**: pasa la tabla.

**T-F107 — Implementar el shell**: `RootLayout` (foco al `<h1>` al cambiar de ruta; `document.title`
con "· CRM" sin sesión, P-F18), `AppShell` (con `lazy` en `router.tsx`: grupo (2) de `ui.md` §23,
P-F18), navegación inferior y lateral, `SettingsPage` (sin "Cerrar sesión", que llega en F3),
`NotFoundPage`, `ErrorBoundary` raíz (fija su título con `useDocumentTitle` y enfoca su `<h1>`,
P-F18), manejo de `vite:preloadError`, `PageHeader`, `FormAlert`,
`ErrorState`, `EmptyState`, `AppBrand`, `OfflineBanner`, `useOnlineStatus`, `useDocumentTitle`,
`useTenant` (lectura) y `logoUrl`, en `api/tenant.ts`; `features/tenant/api.ts` los reexporta (`ui.md` §9.1, §15.4; P-F19).

**T-F108 — PWA base** · ADR-020, `ui.md` §20
- `public/manifest.webmanifest` (`name`/`short_name` "CRM"), íconos genéricos provisorios (P-F1),
  `public/sw.js` y `public/offline.html` según ADR-020; registro en `main.tsx` solo en producción.
  Verificación manual en el binario en `https://localhost:8443` (Chrome DevTools → Application:
  manifest sin errores, SW activo, Cache Storage con solo `crm-offline-v1`); la verificación
  automática es T-F703.

**Checkpoint Fase F1**: `npm run check` en verde + prueba independiente contra el backend + *(P-F18)* el chunk de entrada que genera `npm run build` no contiene Radix DropdownMenu (buscar `DropdownMenu` en el `index-*.js`).

---

### Fase F2 — Historia 1: Registrar una empresa (P1) — primer slice vertical

**Objetivo**: un visitante se registra desde el celular en una sola pantalla y llega al panel con
su empresa, rubro y moneda base.

**Prueba independiente**: con el backend (T-B306, T-B310) en HTTPS local y Mailpit, en cualquier
navegador con la CA de mkcert instalada: en `https://localhost:5173/signup` (o el binario en
`https://localhost:8443/signup`), completar el formulario → panel con "Hola, {nombre}" y el rubro
elegido; el email de verificación está en Mailpit con un enlace a `https://localhost:5173/…`;
repetir con el mismo email → "Ya existe un usuario con ese email." y "Recuperar contraseña". Spike
de la cookie (T-F006) reportado para Chrome, Firefox y, si hay, Safari.

**T-F201 [T] — Esquema del registro** · ADR-021, DD-6, `ui.md` §13.1, §16
- **Red** (unitario sobre el esquema Zod):

  | Entrada | Esperado |
  |---|---|
  | Todo válido | ok; email en minúsculas y sin espacios; textos con `trim` |
  | `name`/`company_name` vacíos o de 121 caracteres | `required` / `too_long` |
  | Email `ana@` | `invalid_format` |
  | Contraseña de 9 / 10 / 128 / 129 caracteres | `too_short` / ok / ok / `too_long` |
  | Contraseña igual al email (sin distinguir mayúsculas) | `same_as_email` |
  | Sin `industry_template_code` | `required` |
  | Test de tipos: el esquema produce un `SignupRequest` | compila; un campo renombrado en el contrato no compila |
- **Green**: pasa la tabla.

**T-F202 [T] — Pantalla de registro** · US-1.1, US-1.2, FR-001, FR-002, SC-001, P-4, DD-19, DD-21, DD-27, DD-F10, DD-F18, BR-F10, `ui.md` §13.1, §14.2
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Rubros pendientes | *skeletons* en "Rubro de tu empresa"; "Crear cuenta" deshabilitado |
  | Rubros → `503`, "Reintentar" → `200` | aparecen "Carpintería de aluminio" y "Genérico" |
  | Enviar vacío | un error debajo de cada campo requerido (textos de §12.3); foco en "Tu nombre"; ningún request |
  | Datos válidos | `POST /auth/signup` con el body del contrato (email normalizado, `base_currency: 'ARS'` por defecto, `timezone` = la del navegador tal cual, incluso si es un valor raro como `Etc/Unknown`); luego el panel, toast "¡Listo! Tu empresa quedó creada."; atrás no vuelve al formulario |
  | `409 email_already_registered` | alerta "Ya existe un usuario con ese email." con "Recuperar contraseña" (→ `/forgot-password` con el email prellenado) y "Usar otro email" (enfoca el email) |
  | `422` con `errors: [{field: 'company_name', code: 'invalid_value'}]` (lo que manda el servidor para un nombre vacío o largo, `ui.md` §12.3) | "Tiene que tener entre 1 y 120 caracteres." debajo de "Nombre de la empresa" y foco ahí |
  | `429 rate_limited` con `Retry-After: 720` (cupo por IP) / con `Retry-After: 45` (cupo global, DD-49; el contrato no los distingue) | "Hubo muchos intentos de registro seguidos." + "Esperá 12 minutos y probá de nuevo. No se creó nada: podés reintentar con los mismos datos." / lo mismo con "unos segundos"; los valores siguen cargados; un solo `POST` hasta tocar "Crear cuenta" de nuevo (DD-F29) |
  | `503` / sin red | mensaje con "Reintentar"; los valores siguen cargados |
  | `503` con `Retry-After: 2` (DD-33) | "Probá de nuevo en unos segundos. No se creó nada: podés reintentar con los mismos datos." + "Reintentar"; **ningún** reintento automático (un solo `POST` hasta tocar "Reintentar", DD-F25) |
  | Doble click en "Crear cuenta" | un solo `POST`; botón "Creando cuenta…" deshabilitado |
  | Completar todo con teclado (Tab, flechas en los radios, Enter) | se envía |
  | Visitante con sesión vigente | redirige a `/` |
  | Campos | todos encontrables por `getByLabelText`; `autocomplete` `name`, `email`, `new-password`, `organization`; ayuda de moneda base visible |
- **Green**: pasa la tabla.

**T-F203 — Implementar el registro**: `SignupPage`, `IndustryTemplatePicker`, `CurrencyPicker`,
`PasswordInput`, `SubmitButton`, `useSignup`, `useIndustryTemplates` (en `api/industryTemplates.ts`,
devuelve `{ items: IndustryTemplate[] }`; `features/auth/api.ts` lo reexporta, `ui.md` §9.1, §15.4,
P-F19), esquema de T-F201.

**T-F204 [T] — Panel inicial** · US-1 (prueba independiente), BR-F04, `ui.md` §13.7
- **Red**:

  | Caso | Esperado |
  |---|---|
  | Admin | "Hola, {nombre}"; tarjeta con la empresa, "Rubro: Carpintería de aluminio", "Moneda base: Pesos (ARS)"; "Primeros pasos" con "Completá los datos de tu empresa" y "Invitá a tu equipo" |
  | Operador | sin "Primeros pasos" |
  | `/tenant` pendiente | saludo visible; tarjeta en *skeleton* |
  | `/tenant` → `503` | "No pudimos cargar los datos de tu empresa." + "Reintentar" |
  | Código de rubro que no está en el catálogo | se muestra el código |
- **Green**: pasa la tabla.

**T-F205 — Implementar `DashboardPage`** (lee `useTenant` y `useIndustryTemplates` de `api/`, `ui.md` §9.1, P-F19).

**Checkpoint Fase F2**: `npm run check` en verde + prueba independiente (registro medido: < 3
min en una prueba manual, SC-001).

- **Fase F2 completa (2026-10-16)**: T-F201–T-F205 en `feat/001-frontend-company-signup`; commits `cee4b53`, `b5aa69a`, `5c90f6f`, `629770a`, `2216ada` y corrección de revisión `590d1f0`. Checkpoint global `GOFLAGS=-count=1 make check-all` en verde al reintento único: una falla previa fue la pérdida transitoria del contenedor Ryuk de Testcontainers y no se reprodujo; no se modificaron las bases del CRM ni el contenedor del otro proyecto en 5432. Tras la corrección, `npm run check` pasó en checkout principal: lint, formato, generación de API, TypeScript, 330 tests y 2 expected-fail preexistentes, y build. Prueba independiente en navegador integrado con HTTPS estricto/CA mkcert y backend/Postgres reales: alta ficticia, toast y panel en ~11 s; Mailpit recibió el email; segundo alta con el mismo email mostró el conflicto y la acción de recuperar contraseña. Revisión 1: controles táctiles/CTA móvil, selectores activos durante el envío y test de teclado incompleto; los tres se corrigieron en `590d1f0`. Revisión corta del delta: **aprobado**, sin hallazgos nuevos. Decisión del usuario: `email_verified: true` en el test Admin; no implementar `useInviteBlockedReason`, `VerifyToInviteNotice` ni reenvío; el enlace activo a `/settings/users/invite` y el usuario recién registrado sin verificar son el comportamiento esperado de F2 hasta BR-F14/T-F504 en F5; esta pregunta de diseño está cerrada. Nota/pending del entorno: el email independiente enlazó a `https://localhost:8443/` porque el servidor previo en 8443 siguió activo y comparte la cola de correo; verificar manualmente el origen `https://localhost:5173/` al repetir con ese proceso detenido, siguiendo el setup en el reporte del PR. Pendiente manual no bloqueante: Firefox no está instalado para el spike de cookie. PR #37: los cinco checks están verdes; mergeado en `cbbb7b5`.

---

### Fase F3 — Historia 2: Ingresar, bloqueo y cerrar sesión (P1)

**Objetivo**: ingresar con mensajes que no revelan si un email existe, bloqueo explicado con la
hora, y cierre de sesión que deja el dispositivo limpio.

**Prueba independiente**: con el backend (T-B405): 5 contraseñas incorrectas → el 6.º intento
muestra "Por seguridad, pausamos el ingreso…" con la hora; "Cerrar sesión" desde Ajustes vuelve al
login con "Cerraste sesión." y atrás no muestra datos.

**T-F301 [T] — Pantalla Ingresar** · US-2.1, US-2.2, FR-003, INV-13, INV-F02, DD-F17, `ui.md` §13.2, §14.1, P-F18
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Credenciales correctas sin `next` / con `next=/settings/users` / con `next=//evil.example` | `/` / `/settings/users` / `/`; atrás no vuelve al login |
  | `401 invalid_credentials` | "El email o la contraseña no son correctos."; email conservado; contraseña vacía y enfocada; sin navegación ni limpieza de caché |
  | `403 account_disabled` | "Tu usuario está desactivado." + "Pedile a un administrador de tu empresa que lo reactive." |
  | `429 login_locked` con `Retry-After: 900` y reloj en 14:20 | "…Podés volver a intentar a las 14:35 (en 15 minutos)…"; "Restablecer contraseña" lleva a `/forgot-password` con el email; "Volver a intentar" muestra el formulario |
  | *(P-F18)* `429 login_locked` con `Retry-After: 900` recibido a las 14:20; el reloj avanza a 14:27 y se fuerza un re-render (`rerender`) | sigue diciendo "a las 14:35 (en 15 minutos)" |
  | *(P-F17)* `429 login_locked` sin `Retry-After` | el mismo panel con "…Podés volver a intentar en unos minutos o restablecer tu contraseña ahora." y los dos botones |
  | `429 rate_limited` con `Retry-After: 3` (cupo por IP del login, DD-9) / con `Retry-After: 120` | "Esperá unos segundos y probá de nuevo." / "Esperá 2 minutos y probá de nuevo." (DD-F25) |
  | `reason=session_expired` / `password_changed` / `logged_out` / otro valor | el aviso correspondiente / ninguno |
  | *(DD-F32)* `reason=session_expired` con `state.unsavedChangesLost: true` / sin `state` / `reason=logged_out` con ese `state` | "Tu sesión se cerró. Ingresá de nuevo para seguir." + "Los cambios que no habías guardado se perdieron." / solo la primera línea / solo "Cerraste sesión." |
  | "¿Olvidaste tu contraseña?" con un email escrito | `/forgot-password` con ese email |
  | `503` / sin red | mensaje con "Reintentar"; datos conservados |
  | Campos | `autocomplete` `email` y `current-password`; se puede pegar en ambos |
  | Envío con Enter desde el campo contraseña | envía |
- **Green**: pasa la tabla.

**T-F302 — Implementar `LoginPage`, `LockedNotice` y `useLogin`**. `LoginPage` pasa a `LockedNotice`
el `title` y la `description` de `messageForError(error, 'login')` (`ui.md` §15.1; enmienda de F1,
P-F17): ninguno de los tres formatea la hora ni reimplementa `formatRetryAt` (T-F102, P-F16). `LoginPage` puede llamar a `messageForError` en el render: la hora es estable porque sale de `error.receivedAt` (P-F18).

**T-F303 [T] — Cerrar sesión** · US-2, INV-F03, `ui.md` §13.8, §17
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | "Cerrar sesión" en Ajustes → `204` | `POST /auth/logout`; `/login` con "Cerraste sesión."; al ir a `/` se vuelve a pedir `/me` (la caché quedó vacía) |
  | "Cerrar sesión" en el menú del usuario (navegación lateral) | mismo resultado |
  | Sin red | toast "No pudimos cerrar la sesión. Revisá tu conexión."; sigue en Ajustes con la sesión |
  | Mientras envía | "Cerrando sesión…" deshabilitado |
- **Green**: pasa la tabla.

**T-F304 — Implementar `useLogout` y los dos puntos de salida**.

**Checkpoint Fase F3**: `npm run check` en verde + prueba independiente.

**Fase F3 completa (2026-10-17)**: T-F301–T-F304 implementadas en
`feat/001-frontend-login-logout`; `GOFLAGS=-count=1 make check-all` y `npm run check` en
verde. Incluye el bloque de correcciones de F2: Dashboard conserva “Primeros pasos” durante
la carga/error de `/tenant`, Signup recupera foco/errores/doble envío y se reforzaron sus
tests y fixtures. Prueba independiente en Chromium con HTTPS estricto, backend actual y
Postgres local: registro ficticio `example.test`, link “Invitá a tu equipo” al placeholder
como se espera hasta F5, logout desde Ajustes con “Cerraste sesión.”, Atrás sin datos y cinco
claves incorrectas seguidas por el bloqueo del sexto intento con hora.
revisión 1 (Claude Code): no mergear; 1 bloqueante (logout desde el menú), 5 importantes y 2 menores, corregidos en 1c1d75a, aaf1ecd y bd35ae6.
logout conserva `logged_out` durante navegación pendiente, limpia caché antes del cambio de ruta y
no vuelve a consultar datos privados al regresar; LockedNotice anuncia y recibe foco, Retry devuelve
foco a contraseña; se cubren P-F18/DD-F32, caché/historial, cruces de permiso, accesibilidad y
doble envío en Signup/Login, CurrencyPicker, errores offline/vacíos y los cuatro umbrales P-F19.
revisión 2 (Claude Code): merge OK con menores; 1 importante y 2 menores de tests, corregidos en 66b5d89 y be2cfc9.
verificación final (Claude Code): merge OK en 24bd60b; PR #38 mergeado en b1d4678.

---

### Fase F4 — Historia 2.3 y 1.3: Recuperar contraseña y confirmar email (P1)

**Objetivo**: los enlaces de email funcionan de punta a punta sin exponer el token en la URL, y el
aviso de verificación permite reenviar el email.

**Prueba independiente**: con el backend (T-B507 y la Fase 10, en `main`) y los `APP_LINK_*` por
defecto (DD-14): pedir el restablecimiento, abrir el enlace de Mailpit, definir la contraseña nueva
e ingresar; reabrir el mismo enlace → "Este enlace ya no sirve."; confirmar el email desde su enlace
y ver desaparecer el aviso. Registrar otra empresa sin confirmar el email, restablecer su
contraseña e ingresar → sin aviso (el reset confirmó el email, DD-46). Con otra empresa sin
confirmar (enmienda H-16): tocar "Reenviar" del aviso cuatro veces → las tres primeras dicen
"Listo, te lo reenviamos…" y llegan tres emails a Mailpit; la cuarta dice "Ya te lo mandamos hace
poco. Esperá 20 minutos y probá de nuevo." y no llega ninguno más. Con una empresa más sin
confirmar (DD-F31): con el aviso visible, abrir el enlace de confirmación de Mailpit en una ventana
privada puesta al lado (las dos visibles, sin taparse) y confirmar; sin cambiar de pestaña en la
primera, tocar "Reenviar" → "Tu email ya está confirmado. No hace falta otro enlace.", el aviso
desaparece y no llega ningún email nuevo a Mailpit. Si el aviso desapareció antes de tocar
"Reenviar", el navegador marcó la primera ventana como oculta y la relectura de DD-F28 lo resolvió
antes: repetir con las ventanas sin superponerse.

**T-F401 [T] — Token de los enlaces (`useLinkToken`)** · DD-14, DD-F2, INV-F08, `ui.md` §6.2
- **Red**:

  | Caso | Esperado |
  |---|---|
  | Montar `/reset-password#token=abc-_123` | devuelve `abc-_123`; `location.hash` vacío; `location.state.linkToken` = `abc-_123` |
  | Volver a montar con ese `state` (recarga en la misma pestaña) | devuelve `abc-_123` |
  | Sin fragmento ni `state` / `#token=` vacío / `#foo=bar` | `null` |
  | En ningún momento | el token no aparece en `location.search`; `console` no fue llamado |
- **Green**: pasa la tabla.

**T-F402 [T] — Olvidé mi contraseña** · US-2.3, FR-004, INV-13, DD-20, `ui.md` §13.3
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Llegar con `state.email` | campo prellenado |
  | Enviar → `202` | "Revisá tu email" (foco ahí) con el texto neutro de §13.3; siempre igual, e incluye "Si ya lo pediste varias veces, esperá unos 20 minutos antes de pedirlo de nuevo." (P-F7, aprobada) |
  | Email inválido | error en el campo; sin request |
  | `429` (cupo por IP compartido con Restablecer, DD-9) | minutos de espera |
  | "¿No llegó? Pedilo de nuevo" | formulario con el email cargado |
  | Sin red | mensaje con "Reintentar" |
  | Con sesión vigente | redirige a `/` |
- **Green**: pasa la tabla.

**T-F403 [T] — Restablecer contraseña** · US-2.3, BR-F06, DD-F16, `ui.md` §13.4
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Sin token | "Este enlace está incompleto." + "Pedir un enlace nuevo" |
  | Contraseña de 9 caracteres | error; sin request |
  | Válida → `204` | body `{ token, password }` con el token del enlace; caché vacía; `/login?reason=password_changed` con "Listo, cambiaste tu contraseña. Ingresá con la nueva." |
  | `400 token_invalid` | "Este enlace ya no sirve." + "Vence a la hora o ya se usó. Pedí uno nuevo." + "Pedir un enlace nuevo" → `/forgot-password` |
  | `422 same_as_email` | error debajo del campo |
  | Campo | `autocomplete="new-password"`; "Mostrar"/"Ocultar" con `aria-pressed` |
- **Green**: pasa la tabla.

**T-F404 [T] — Confirmar email** · US-1.3, DD-13, DD-F3, DD-F31, INV-F17, INV-F19, `ui.md` §13.5, P-F20
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Montar la pantalla con token | ningún `POST` hasta tocar "Confirmar mi email"; antes del botón, "Si no creaste una cuenta con este email, no lo confirmes: confirmarlo le daría acceso a quien la creó." (P-F10) |
  | Confirmar sin sesión → `204` | "¡Listo! Tu email quedó confirmado." + "Ingresar" |
  | Confirmar con sesión → `204` | "Ir al inicio"; `/me` pedido de nuevo (`email_verified: true`); el texto de éxito no menciona invitar (el token puede ser de otra cuenta) |
  | `400 token_invalid` con sesión y `email_verified: false` | mensaje de §12.2 + "Reenviar email de confirmación" → `POST …/resend` → `202` y `/me` sigue en `email_verified: false`: "Listo, te lo reenviamos. Revisá también el correo no deseado.", sin la línea de los 20 minutos (DD-F30 reemplazada, enmienda H-16) / `429` con `Retry-After: 120`: "Ya te lo mandamos hace poco." + "Esperá 2 minutos y probá de nuevo." |
  | `400 token_invalid` o sin token, con sesión y `email_verified: true` | "Tu email ya está confirmado. No hace falta otro enlace." + "Ir al inicio"; no aparece "Reenviar email de confirmación" (DD-F31) |
  | `400 token_invalid` con sesión y `email_verified: false` en caché → "Reenviar" → `202`; `/me` → `email_verified: true` | toast "Tu email ya está confirmado. No hace falta otro enlace."; nunca "Listo, te lo reenviamos"; la pantalla pasa a la fila anterior y el foco va al `<h1>` (DD-F31, INV-F17) |
  | `400 token_invalid` sin sesión | mensaje + "Ingresar" |
  | Sin token | "Este enlace está incompleto." |
  | *(P-F20)* Con token → "Confirmar mi email" → `204` | "¡Listo! Tu email quedó confirmado." dentro de una región `role="status"` que ya estaba en el DOM, vacía, antes del click (el mismo nodo antes y después; INV-F19) |
  | *(P-F20)* `400 token_invalid` con sesión y `email_verified: false` → "Reenviar email de confirmación" → `202` y `/me` en `false` / `202` y `/me` → `500` | "Listo, te lo reenviamos…" / "Si todavía no lo confirmaste, te mandamos un enlace nuevo…" dentro de una región `role="status"` que existía vacía antes del click; ningún error aparece dos veces (INV-F19) |
- **Mutaciones** (se aplican, el caso falla y se restauran; DD-F31): ofrecer "Reenviar" sin mirar
  `email_verified` → falla la fila del email ya confirmado; mostrar el éxito con el `202` sin releer
  `/me` → falla la fila siguiente. *(P-F20)* Montar la región del éxito solo cuando hay texto → falla
  la fila de "Confirmar mi email" → `204` de INV-F19.
- **Green**: pasa la tabla.

**T-F405 [T] — Aviso "Confirmá tu email"** · US-1.3, P-2, BR-F05, DD-46 (3) con la enmienda H-16, DD-F29, DD-F31, INV-F03, INV-F17, INV-F19, `ui.md` §10.1, §13.13, P-F20
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `email_verified: false` | aviso con el email en todas las pantallas con sesión |
  | `email_verified: true` | sin aviso |
  | "Reenviar" → `202`; `/me` → `email_verified: false` | un `GET /me` después del `POST`, aunque no pasaron los 60 s de `staleTime`; "Enviando…" hasta que responde; después "Listo, te lo reenviamos. Revisá también el correo no deseado." en la región `role="status"` del aviso (INV-F19, P-F20); el texto no menciona esperar 20 minutos (DD-F30 reemplazada, enmienda H-16: un `202` siempre envía salvo con el email ya confirmado) |
  | Caché con `email_verified: false`, la pestaña siempre visible; "Reenviar" → `202`; `/me` → `email_verified: true` (confirmado en otra ventana o dispositivo) | nunca aparece "Listo, te lo reenviamos"; toast "Tu email ya está confirmado. No hace falta otro enlace."; el aviso desaparece y el foco va al `<h1>` de la pantalla (DD-F31, INV-F17) |
  | "Reenviar" → `202`; `/me` → `500` / sin red | "Si todavía no lo confirmaste, te mandamos un enlace nuevo. Revisá también el correo no deseado."; el aviso sigue visible (DD-F31) |
  | "Reenviar" → `429` con `Retry-After: 300` (cupo por IP o por usuario; el contrato no los distingue) | "Ya te lo mandamos hace poco. Esperá 5 minutos y probá de nuevo." |
  | "Reenviar" → `429` con `Retry-After: 1200` (cupo por usuario agotado) | "Ya te lo mandamos hace poco. Esperá 20 minutos y probá de nuevo." |
  | "Reenviar" → `429` con `Retry-After: 180`; "Reenviar" otra vez → `429` con `Retry-After: 1200` (los dos cupos agotados) | primero "Ya te lo mandamos hace poco." + "Esperá 3 minutos y probá de nuevo." y después "Ya te lo mandamos hace poco." + "Esperá 20 minutos y probá de nuevo.", cada uno en la región `role="status"` del aviso, que queda vacía mientras dice "Enviando…" (INV-F19, P-F20); "Reenviar" sigue habilitado; un solo `POST` por toque |
  | Ingresar después de restablecer la contraseña: la respuesta del login trae `email_verified: true` (DD-46 (2)) | sin aviso |
  | "Ocultar" | desaparece y sigue oculto al navegar y al volver a montar la app en la misma pestaña; `sessionStorage` tiene `crm.verifyBanner.dismissed` = `"true"` y ninguna clave ni valor contiene el email (*(P-F20)* NFR-F09); con `sessionStorage` vacío vuelve a aparecer |
  | *(P-F20)* "Ocultar" → "Cerrar sesión" (`204`) / "Ocultar" → una query responde `401 unauthenticated` / con `crm.verifyBanner.dismissed` en `sessionStorage`, ingresar (o registrarse) con una cuenta con `email_verified: false` | en los tres casos, `sessionStorage` sin `crm.verifyBanner.dismissed`; en el tercero, el aviso aparece con el email de esa cuenta (INV-F03) |
  | *(P-F20)* Aviso visible, antes de tocar "Reenviar" → cada resultado (`202` con `/me` en `false`, `202` con `/me` → `500`, `429`, `503`) | el aviso tiene una sola región `role="status"`, vacía antes del click; el resultado aparece en ese mismo nodo (INV-F19) |
  | *(P-F20)* "Reenviar" → `503` con `Retry-After: 60` | "El servicio no está disponible en este momento." + "Probá de nuevo en 1 minuto." (título y descripción juntos, DD-F29) |
  | Teclado | "Reenviar" y "Ocultar" alcanzables con Tab y con nombre accesible |
- **Mutaciones** (se aplican, el caso falla y se restauran; DD-F31): resolver `'sent'` con el `202`
  sin releer `/me` → falla la fila de `email_verified: true`; leer `/me` de la caché, o pedirlo
  respetando el `staleTime`, → falla la misma fila (MSW cuenta un solo `GET /me`); tratar el fallo
  de `/me` como `'sent'` → falla la fila de `/me` → `500`. *(P-F20)* Pasar `description ?? title`
  como un solo texto → fallan las filas de `429` y `503`; montar la región solo cuando hay texto →
  falla la fila de INV-F19; volver a poner el email en la clave → falla la fila de "Ocultar".
- **Green**: pasa la tabla.

**T-F406 — Implementar** `useLinkToken`, `ForgotPasswordPage`, `ResetPasswordPage`,
`VerifyEmailPage`, `EmailVerificationBanner` y sus hooks. `useResendEmailVerification` va en
`features/auth/session.ts` (revisión 4: lo usan también S-07, S-09 y S-10, `ui.md` §15.4) y
resuelve `ResendVerificationOutcome` releyendo `/me` tras el `202` (DD-F31). *(P-F20)*
`components/LiveRegion.tsx`, la prop `announce` de `FormAlert`, la región siempre montada de
`OfflineBanner` (INV-F19) y `lib/verifyBannerDismissal.ts`, con `clearVerifyBannerDismissed` junto
a cada `queryClient.clear()` por cambio de sesión (INV-F03).

**Checkpoint Fase F4**: `npm run check` en verde + prueba independiente.

**Fase F4 completa (2026-10-20)**: T-F401–T-F406 implementadas en `feat/001-frontend-email-links`; commits `43263c4`, `33b9f01`, `9a43312`, `6aff083`, `6332d20`, `3eb5404`, más la corrección `b2967dd` (`fix(001): show resend error titles and descriptions`). `GOFLAGS=-count=1 make check-all` pasó con Node 24: Go vet, golangci-lint, sqlc/sync, unitarios e integración con race, `web-check` (26 archivos; 413 passed, 2 expected-fail) y build. El primer intento válido de integración tuvo un timeout al provisionar un rol de tenant en Testcontainers; pasó en el reintento único. Una corrida intermedia con Node 26 tuvo un fallo de foco en un test existente de `LoginPage`; pasó con Node 24. Prueba independiente reportada por Claude Code: origen `https://localhost:5173`; reset de contraseña, reapertura del enlace rechazado, confirmación de email y reset que confirma email (DD-46) pasaron. En H-16, Mailpit contó 1→2→3→4 mensajes en los tres reenvíos exitosos y el cuarto fue limitado a 20 minutos sin email adicional. En DD-F31, con la primera página visible (`visibilityState === 'visible'`) al reenviar tras confirmar en la segunda ventana, el aviso desapareció con el texto de email ya confirmado y Mailpit recibió 0 emails extra. Hallazgo T-F405/DD-F29: el aviso mostraba solo la descripción y ocultaba el título del error 429. Corregido en `b2967dd` para mostrar título y descripción también en los demás errores; la mutación `description ?? title` hizo fallar 4/8 aserciones del test enfocado y, restaurado el código, pasó 8/8. Revisión 1 de Claude Code del PR #39: no mergear; 1 bloqueante, 5 importantes y 5 menores. El bloqueante se corrigió en `2f5cf54`; las correcciones restantes, en `e2e2cd3`. Las mutaciones de T-F404 (reenviar con sesión ya confirmada; omitir la relectura de `/me`), T-F405 (omitir la relectura, reutilizar caché fresca y tratar el error de `/me` como envío correcto) y `description ?? title` hicieron fallar sus tests sonda; restauradas las implementaciones correctas, la verificación enfocada pasó (77/77) y `npm run check` pasó con Node 24 (413 passed, 2 expected-fail). Revisión 2 de Claude Code del PR #39: merge OK con menores; corregidos en `897542f` y `10166df`. Se protegió el foco DD-F31 tras `already_verified` y al recibir un token inválido; al quitar temporalmente `resendResult === 'already_verified'`, el test del resultado de `/me` falló en `toHaveFocus()` (el foco quedó en `body`), y pasó restaurada la condición. Se añadieron la prueba 422 de Forgot, la protección de doble envío de S-05, el destino del enlace Reset, las aserciones de “Ir al inicio” y la precarga de módulos en tests de rutas/sesión. `npm run check` con Node 24 pasó: 26 archivos, 415 passed y 2 expected-fail.

---

**P-F20 implementada en F4 (2026-10-20; T-F106, T-F404, T-F405 y T-F406)**: marca fija de
`sessionStorage` y limpieza al cambiar de sesión; `EmailVerificationBanner` recibe los props
`resendStatus` y `errorMessage` intactos; `FormAlert announce`; regiones `LiveRegion` siempre
montadas para C-01, S-05 y C-02. En estado vacío usan `sr-only` para permanecer accesibles sin
reservar espacio visual. `npm test -- --run src/components/LiveRegion.test.tsx
src/app/shell.test.tsx src/components/EmailVerificationBanner.test.tsx
src/features/auth/VerifyEmailPage.test.tsx` con Node 24 pasó: 4 archivos, 45 tests.
Mutaciones ejecutadas y restauradas: (1) `LiveRegion` retorna `null` sin hijos; `LiveRegion.test.tsx`
falló al no encontrar `role="status"` en la carga vacía. (2) C-01 pasa
`description ?? title` como título y quita la descripción; los tests de `Retry-After` 300/1200 y
503 fallaron porque no encontraron el título. (3) la clave cambia a
`crm.verifyBanner.dismissed:persona@example.test`; la sonda de ocultar falló con `null` en
`sessionStorage.getItem('crm.verifyBanner.dismissed')` en vez de `"true"`. Restauradas las tres
mutaciones, el enfoque pasó 45/45. `npm run check` con Node 24 pasó: lint/Prettier, typecheck,
419 tests y 2 expected-fail de 421, build. Los cinco checks del PR #39 pasaron en CI: `make build` (1m32s), `make check` (10m02s), `make vuln` (35s), `make web-check` (1m12s) y `make web-vuln` (11s). El check `make vuln` detectó GO-2026-6809; se actualizó el toolchain de Go a 1.27.3 en `go.mod` y `tools.mod` (commit `2e704fd`). El push de ese parche dejó los cinco checks verdes.
Verificación final de Claude Code (cabeza `d0269c2`): merge OK con menores. Las tres mutaciones de P-F20 fallan donde corresponde; sacar cada `clearVerifyBannerDismissed()` (signup, login, logout, reset, `expireSession`) hace fallar su test; `make vuln` pasa en `d0269c2` y falla en `main` (`b1d4678`) por GO-2026-6809, que afecta go1.27.0 a go1.27.2. Prueba de navegador independiente sobre `d0269c2`: 1 passed (mismos flujos y conteos de Mailpit que en `ce1967c`). Seguimientos para un PR posterior: (1) `LiveRegion` decide el vacío con `children` y un array de expresiones falsas cuenta como contenido, así que en C-01 y en la región de reenvío de S-05 la región vacía no queda `sr-only` (contradice §15.1 y la frase de arriba); (2) "Tu email ya está confirmado. No hace falta otro enlace." en S-05 nace con `role="status"` y §13.5 dice que no lleva región (`announce={false}`); (3) en `VerifyEmailPage.test.tsx`, la aserción de "Ir al inicio" sigue duplicada y falta en "keeps the confirmation action for a token even when the signed-in email is verified"; (4) la línea de la revisión 1 de esta entrada omite "y 5 menores"; (5) `plan.md` sigue diciendo go1.27.2.
`revisión: merge OK con menores (Claude Code, 2026-10-20)`.

**Seguimientos F4 implementados (2026-10-21, `fix/001-live-region-followups`)**: `LiveRegion` detecta contenido renderizable para que C-01 y las dos regiones de S-05 vacías usen `sr-only`; el estado S-05 de email confirmado desactiva `FormAlert` y el test verifica que no aparezca una tercera región; la aserción de `Ir al inicio` quedó en el caso del token con sesión verificada. Commit frontend `b0e7924`. Las pruebas de cada cambio fallaron con su mutación y pasaron restauradas. `npm run check` con Node 24 pasó: 28 archivos, 419 tests y 2 expected-fail, typecheck y build. Las cuatro suites opcionales de timeouts pasaron 52/52 sin reproducir fallos; no se agregó precarga. Esta entrada también corrige el conteo de la revisión 1 a 1 bloqueante, 5 importantes y 5 menores y actualiza `plan.md` a Go 1.27.3 por GO-2026-6809.
Revisión de Claude Code (PR #40, cabeza `c816664`): merge OK. Mutaciones repetidas: volver a decidir el vacío con `children` hace fallar la región vacía de C-01 y la de S-05 (`sr-only`); quitar `announce={false}` del estado de email confirmado hace fallar el conteo de regiones de S-05; cambiar el destino de "Ir al inicio" tras la confirmación hace fallar los dos tests que lo verifican. `npm run check` con Node 24: 28 archivos, 419 passed y 2 expected-fail. Sin prueba de navegador: los cambios son de clase y semántica de las regiones, cubiertos por los tests. F4 quedó en `main` con el PR #39 (`9e87d90`).
`revisión: merge OK (Claude Code, 2026-10-21)`.

### Fase F5 — Historia 3: Usuarios e invitaciones (P2)

**Objetivo**: el Administrador invita, reenvía, cambia roles (también de invitados), desactiva y
reactiva desde el celular sin poder dejar la empresa sin administrador; el invitado acepta en una
pantalla.

**Prueba independiente**: con el backend (T-B607 y la Fase 10, en `main`). Antes: registrar la empresa, ver
en Usuarios "Confirmá tu email para invitar a tu equipo." con "+ Invitar" deshabilitado, confirmar
el email desde Mailpit en otra pestaña y, al volver, ver "+ Invitar" habilitado sin recargar.
Después: invitar a un operador, reinvitarlo como
Administrador (el toast lo dice), abrir su enlace en otra ventana privada, aceptar y ver el panel
con "Primeros pasos"; como un operador, `/settings/users` muestra "Sin permiso"; como admin,
desactivar a un usuario y ver que su ventana vuelve al login con "Tu sesión se cerró"; reactivarlo.

**T-F501 [T] — Reglas de acciones y fechas** · BR-F01, BR-F02, BR-F03, INV-F12, DD-26, ADR-023
- **Red** (unitario):

  | Entrada | Esperado de `availableUserActions` |
  |---|---|
  | `active`+`admin`, otro, 2 admins activos | `makeOperator` y `deactivate` habilitadas, con confirmación |
  | `active`+`admin`, 1 admin activo (él) | ambas deshabilitadas con `disabledReason: 'last_admin'` |
  | `active`+`admin`, es el usuario actual, 2 admins | `makeOperator` con `selfWarning: 'lose_settings_access'`; `deactivate` con `selfWarning: 'end_own_session'` |
  | `active`+`operator` | `makeAdmin`, `deactivate` |
  | `invited`+`operator` | `resendInvitation` (sin confirmación), `makeAdmin`, `deactivate` |
  | `invited`+`admin`, siendo el usuario actual el único admin activo | `makeOperator` **habilitada** (los invitados no cuentan para `last_admin`, DD-26), `resendInvitation`, `deactivate` |
  | `disabled` | solo `reactivate` (sin cambio de rol: el backend responde `invalid_state`) |
  | `invited`+`operator` con `actorEmailVerified: false` (las filas anteriores van con `true`) | `resendInvitation` deshabilitada con `disabledReason: 'email_not_verified'`; `makeAdmin` y `deactivate` sin cambios (BR-F14) |
  | `disabled` con `name: null` y `actorEmailVerified: false` / `disabled` con nombre y `actorEmailVerified: false` | `reactivate` deshabilitada con `disabledReason: 'email_not_verified'` (P-F8, S-F12) / `reactivate` habilitada (vuelve a `active` sin emitir invitación) |

  | Entrada | Esperado |
  |---|---|
  | `countActiveAdmins` con admins `active`, `invited` y `disabled` | cuenta solo `active` + `admin` |
  | `formatDateTime('2026-10-06T17:30:00Z', 'America/Argentina/Buenos_Aires', now=2026-09-29)` | "6/10, 14:30" |
  | Misma fecha con `now` en otro año | incluye el año |
- **Green**: pasa la tabla.

**T-F502 [T] — Lista de usuarios** · US-3, FR-005, FR-007, DD-25, DD-F29, INV-F19, `ui.md` §13.9, P-F20
- **Red**:

  | Caso | Resultado observable |
  |---|---|
  | `GET /users` pendiente | 3 *skeletons* con `aria-busy` |
  | Admin (vos), invitado vigente, desactivado | una tarjeta por usuario con nombre (o email si `name` es `null`), email, rol y estado **en texto**; "(vos)" en la propia; "La invitación vence el 6/10, 14:30" en la zona de la empresa |
  | Invitado con `invitation_expires_at` en el pasado | "La invitación venció el {fecha}. Reenviala para que pueda entrar." |
  | Invitado con `invitation_expires_at: null` (fuera de contrato) | sin texto de vencimiento; la tarjeta se ve igual |
  | Solo el usuario actual | "Todavía sos el único usuario." + "Invitar" |
  | `500` con `instance` | "No pudimos cargar los usuarios." + código + "Reintentar" |
  | Nombre de 120 caracteres | el texto completo está en el DOM (sin truncar) |
  | Sesión con `email_verified: false` (revisión 4, BR-F14) | aviso "Confirmá tu email para invitar a tu equipo." con "Te mandamos un enlace a {email}…" y "Reenviar email de confirmación"; "+ Invitar" deshabilitado, con `aria-describedby` que apunta al aviso; en el estado vacío, "Invitar" también deshabilitado |
  | "Reenviar email de confirmación" → `202` / `429` con `Retry-After: 120` / `429` con `Retry-After: 1200` | en la región `role="status"` del aviso (INV-F19): "Listo, te lo reenviamos. Revisá también el correo no deseado." (sin la línea de los 20 minutos, enmienda H-16) / "Ya te lo mandamos hace poco." + "Esperá 2 minutos y probá de nuevo." / lo mismo con "Esperá 20 minutos y probá de nuevo." |
  | Con el aviso visible, la pestaña vuelve a enfocarse y `/me` responde `email_verified: true` | el aviso desaparece y "+ Invitar" queda habilitado, sin recargar (DD-F28) |
  | "Reenviar email de confirmación" → `202`; `/me` → `email_verified: true` | toast "Tu email ya está confirmado. No hace falta otro enlace."; nunca "Listo, te lo reenviamos"; el aviso desaparece, "+ Invitar" queda habilitado y el foco va al `<h1>` (DD-F31) |
  | *(P-F20)* "Reenviar email de confirmación" → `503` con `Retry-After: 60` / sin red | "El servicio no está disponible en este momento." + "Probá de nuevo en 1 minuto." / el título y la descripción de `network` de §12.2; los dos con "Reintentar" (título y descripción siempre juntos, DD-F29) |
  | *(P-F20)* Aviso W visible, antes de reenviar → cualquier resultado | el aviso no tiene `role` propio; adentro hay una región `role="status"` vacía, y el resultado aparece en ese mismo nodo (INV-F19) |
- **Mutación** (P-F20): pasar a `VerifyToInviteNotice` un solo texto (`description ?? title`) → fallan las filas de `429` y `503`.
- **Green**: pasa la tabla.

**T-F503 [T] — Acciones sobre usuarios** · US-3.3, US-3.4, FR-005, P-3, DD-5, DD-26, DD-F7, DD-F8, INV-F04, INV-F10, `ui.md` §13.9
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Abrir el menú de un invitado con teclado (Enter, flechas) | "Reenviar invitación", "Hacer Administrador", "Desactivar"; nombre accesible "Acciones para {email}" |
  | Único admin activo (vos) | "Cambiar a Operador" y "Desactivar" deshabilitados con "Tiene que quedar al menos un administrador activo" |
  | "Hacer Administrador" a un activo → confirmar → `200` | `PUT /users/{id}/role` `{ role: 'admin' }`; toast "{nombre} ahora es Administrador"; la tarjeta muestra el rol nuevo; foco de vuelta en el botón de acciones de esa fila |
  | "Hacer Administrador" a un invitado → confirmar → `200` con `status: invited` | el diálogo decía "Cuando acepte la invitación, va a poder…"; toast "{email} ahora es Administrador"; sigue "Invitado" con el mismo vencimiento |
  | Menú de un desactivado | solo "Reactivar" (no hay cambio de rol) |
  | Cancelar o Esc en el diálogo | sin request; foco de vuelta en el botón |
  | `409 last_admin` | toast con el mensaje de §12.2; se vuelve a pedir la lista |
  | "Desactivar" a otro → `200` | toast "Desactivaste a {nombre}"; estado "Desactivado" |
  | Desactivarse a sí mismo (hay otro admin) → `200` | el diálogo advertía "Se va a cerrar tu sesión."; el request siguiente da `401` y se ve el login con aviso |
  | Bajarse a Operador → `200` | el diálogo advertía "Vas a perder el acceso a Ajustes."; `/me` pedido de nuevo; "Sin permiso" |
  | "Reactivar" → `200` `active` / `200` `invited` | "Reactivaste a {nombre}" / "Le enviamos una invitación nueva a {email}" |
  | "Reenviar invitación" → `200` | `POST /users/invitations` con su email y su rol actual; "Reenviamos la invitación a {email}" |
  | `404 not_found` / `409 invalid_state` | mensaje de §12.2 y lista pedida de nuevo |
  | `403 forbidden` | `/me` pedido de nuevo; "Sin permiso" |
  | Doble confirmación rápida | un solo request |
  | Sesión con `email_verified: false` y un invitado en la lista (datos anteriores a la Fase 10) | "Reenviar invitación" deshabilitado con "Confirmá tu email para invitar a tu equipo." (BR-F14) |
  | "Reenviar invitación" → `429` con `Retry-After: 360` | toast "Por ahora no podemos enviar más invitaciones." con "Esperá 6 minutos y probá de nuevo."; la lista **no** se vuelve a pedir; un solo request (DD-48, DD-F29) |
  | "Reactivar" → confirmar → `429` con `Retry-After: 180` | diálogo cerrado y foco de vuelta en el botón de acciones; toast con "Esperá 3 minutos…"; la tarjeta sigue "Desactivado" |
  | "Reenviar invitación" → `403 email_not_verified` (caché vieja) | toast "Confirmá tu email para invitar a tu equipo."; `/me` pedido de nuevo; **no** aparece "Sin permiso" (INV-F16) |
  | "Desactivar" a otro → confirmar → `401 unauthenticated` (al actor lo desactivaron mientras tanto, DD-44) | caché vacía; login con "Tu sesión se cerró." |
- **Green**: pasa la tabla.

**T-F504 [T] — Invitar** · US-3.1, DD-5, DD-21, DD-26, DD-46, DD-48, BR-F08, BR-F11, BR-F14, DD-F6, DD-F28, DD-F29, INV-F16, `ui.md` §13.7, §13.10, §14.3
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Abrir la pantalla | "Operador" seleccionado; descripción de cada rol visible |
  | Email inválido | error; sin request |
  | Enviar → `201` | vuelve a Usuarios; toast "Invitación enviada a {email}. Vence el {fecha}."; la lista incluye al invitado |
  | Enviar → `200` con el mismo rol que tenía en la lista | toast "{email} ya estaba invitado: le reenviamos la invitación." |
  | Enviar como Administrador → `200` a un invitado que figuraba como Operador | toast "{email} ya estaba invitado: le reenviamos la invitación como Administrador."; la lista muestra el rol nuevo |
  | `200` sin `['users']` en caché | texto neutro "{email} ya estaba invitado: le reenviamos la invitación." |
  | `409 email_taken` | "Ese email ya tiene un usuario en el sistema." en el campo; si es de un desactivado de la lista, "Es de {nombre}, que está desactivado. Podés reactivarlo desde la lista." |
  | "Cancelar" | vuelve a Usuarios |
  | `422` con `{field: 'role', code: 'invalid_value'}` | "Elegí un rol." en el grupo de rol (DD-F24) |
  | `429` con `Retry-After: 360` (cupo por empresa compartido con "Reactivar" y con los demás Administradores, DD-48) | "Por ahora no podemos enviar más invitaciones." + "Hay un límite de invitaciones y reactivaciones seguidas para cuidar el envío de emails. Esperá 6 minutos y probá de nuevo."; lo cargado se conserva; un solo `POST` (DD-F29) |
  | Sesión con `email_verified: false` al abrir la pantalla (BR-F14) | "Invitar a alguien" con el aviso "Confirmá tu email para invitar a tu equipo." y "Reenviar email de confirmación"; **sin** formulario; "Volver a Usuarios"; ningún `POST /users/invitations` |
  | Con el aviso, la pestaña vuelve a enfocarse y `/me` → `email_verified: true` | aparece el formulario con "Operador" seleccionado; el foco no se mueve (DD-F28) |
  | Enviar → `403 email_not_verified` (la caché decía confirmado) | aviso con el texto de §12.2 y "Reenviar email de confirmación"; `/me` pedido de nuevo; con `email_verified: false`, la pantalla pasa al estado sin formulario; nunca "Sin permiso" ni "No tenés permiso para hacer esto." (INV-F16) |
  | Panel (S-07) de un Administrador con `email_verified: false` | "Invitá a tu equipo" no es un enlace: aparece deshabilitado, con el aviso y "Reenviar email de confirmación"; "Completá los datos de tu empresa" sigue siendo un enlace |
- **Green**: pasa la tabla.

**T-F505 [T] — Aceptar invitación** · US-3.2, DD-1, DD-4, DD-20, BR-F12, INV-F03, `ui.md` §13.6, §14.3
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Sin token | "Este enlace está incompleto." |
  | Vista previa pendiente | *skeleton*; el `POST …/preview` lleva el token en el body y el token no se ve en la URL |
  | Vista previa `200` | "Te invitaron a {empresa} como Operador", vencimiento, email de solo lectura |
  | Vista previa `400 token_invalid` | "Esta invitación ya no es válida…" + "pedí una nueva con tu email" (→ `/forgot-password`) + "Ingresá" |
  | Contraseña igual al email de la vista previa | error; sin request |
  | Aceptar → `201` | caché vacía y sesión nueva; `/` con "¡Bienvenido/a a {empresa}!" |
  | Aceptar → `400 token_invalid` | estado "Esta invitación ya no es válida" |
  | Aceptar → `422` con `{field: 'name', code: 'invalid_value'}` / `{field: 'password', code: 'too_short'}` | "Tiene que tener entre 1 y 120 caracteres." en "Tu nombre" / "La contraseña tiene que tener al menos 10 caracteres." en "Contraseña" |
  | Vista previa → `429` con `Retry-After: 180` (cupo compartido con la aceptación, DD-9) | "Hiciste muchos intentos seguidos. Esperá 3 minutos y probá de nuevo." + "Reintentar"; sin formulario |
  | Con otra sesión abierta | "Tenés una sesión abierta como {email}. Si aceptás, se va a cerrar." |
  | *(P-F20)* Con `crm.verifyBanner.dismissed` en `sessionStorage`, aceptar → `201` | la marca se borró junto con la caché (INV-F03); si la sesión nueva tiene `email_verified: false`, el aviso C-01 aparece |
- **Green**: pasa la tabla.

**T-F506 — Implementar** `UsersPage`, `UserListItem`, `UserStatusBadge`, `ConfirmDialog`,
`InviteUserPage`, `AcceptInvitationPage`, `features/users/rules.ts`, `lib/format.ts`
(`formatDateTime`) y los hooks de `features/users/api.ts` y de invitación. Revisión 4:
`VerifyToInviteNotice` (con `resendStatus`, `errorMessage` = el objeto de `messageForError` tal
cual y un `LiveRegion` para el resultado; P-F20), `useInviteBlockedReason` (en
`features/auth/session.ts`), el contexto `actorEmailVerified` de `availableUserActions` y el paso
"Invitá a tu equipo" de `DashboardPage` con BR-F14. `useAcceptInvitation` llama a
`clearVerifyBannerDismissed` junto con `queryClient.clear()` (INV-F03, P-F20).

**Checkpoint Fase F5**: `npm run check` en verde + prueba independiente.

**Fase F5 completa (2026-10-21)**: T-F501–T-F506 implementadas en
`feat/001-frontend-users-invitations`; commits `0996df3`, `28d53d8`, `66f215a`, `0411e22`,
`c632e51` y `a36d3f4`. `GOFLAGS=-count=1 make check-all` pasó: Go, integración con race,
`web-check` (33 archivos; 457 passed y 2 expected-fail), lint, typecheck y build. Mutación de
`VerifyToInviteNotice` (`description ?? title`) ejecutada: fallaron sus 2 casos 429/503 y pasaron
restaurada. Prueba independiente parcial en navegador integrado por el coordinador, contra
`https://localhost:5173` con backend real en 8444 y Mailpit: alta ficticia y confirmación de email
(1 email); invitación como Operador (1), reenvío/cambio del invitado a Administrador (2 emails
acumulados para el mismo destinatario), aceptación desde `/accept-invitation` (token no visible en
la URL), toast “¡Bienvenido/a a Empresa Prueba F5!” y panel “Primeros pasos”. El Admin cambió a
ese usuario a Operador; al abrir `/settings/users`, la sesión mostró “No tenés acceso a esta
sección”. Admin desactivó al Operador (toast y fila “Operador · Desactivado”) y lo reactivó (toast
y fila “Operador · Activo”). La aceptación, el cambio de rol, la desactivación y la reactivación no
generaron emails. La prueba independiente del coordinador en IAB fue parcial. En la revisión 1,
Claude Code completó el flujo independiente con Playwright en Chrome 146: verificó DD-F28 al
volver a la pestaña (`visibilitychange` burbujeante y `+ Invitar` habilitado sin recargar) y el
cierre de la sesión simultánea de Operador, con redirección a login y aviso. PR #41:
https://github.com/fdelillo/crm/pull/41, abierto; `make check`, `make build`, `make web-check`,
`make vuln` y `make web-vuln` en verde. Revisión: pendiente (Claude Code).

**Revisión 1 de PR #41 (2026-10-21)**: no mergear; 4 importantes, 7 menores y 4 nits;
corregidos en `f4e7aa4` (18 archivos, +1066/−228). Red→Green: pruebas focales fallaron con las
regresiones originales o con mutaciones dirigidas y pasaron restauradas; `npm run check` con Node
24 pasó (33 archivos, 474 passed, 2 expected-fail, typecheck y build). Mutaciones: M3b, M4b, M5
(lock y `disabled` quitados conjuntamente), M7, M9, M10, M15, M16 y M17 detectadas; **M12
sobrevivió** porque el test perdía su caché con `gcTime: 0` (corregido en revisión 2). Se agregó
una prueba integrada de aceptación que verifica C-01 con la sesión sin confirmar; falla si la
respuesta de aceptación siembra una sesión confirmada. El test de carrera de sesión revocada
reproduce la ruta sin `reason=session_expired` y pasa con el guard preservando la navegación
pendiente; `logged_out` también se preserva para no pisar el destino de logout. La prueba
independiente `f5-e2e-claude/f5-independent.spec.ts`, con el `expect` de “Tu sesión se cerró”
restituido, corrió con Playwright en Chrome 146 y completó el flujo; verificó DD-F28 y la sesión
simultánea de Operador revocada. La corrida de IAB anterior fue parcial y no es la evidencia del
flujo completo. No se editó `ui.md`.

Firmas para `frontend-architect` (sin editar el diseño): `useInvitationPreview` conserva `useMutation`
para que el token no entre en `queryKey`; `UserListItem.onAction(action, trigger)` pasa el botón
disparador para devolver el foco al cerrar el diálogo; `VerifyToInviteNoticeProps.description` lleva
el detalle de `email_not_verified` sin duplicar el aviso; `EmptyStateProps` conserva la unión
discriminada de acciones y suma `disabled`/`ariaDescribedBy`; el loader temporal de `RequireSession`
preserva `reason` mientras navega a login. `useInviteUser` ahora devuelve
`{ user, reissued }`; los hooks de cambio de rol, desactivación y reactivación reciben `{ userId }`,
en línea con §15.4.

Revisión: pendiente (Claude Code); PR #41 sigue abierto y sin merge.

Seguimiento CI de Revisión 1: `make web-check` falló en UTC porque el test de vista previa de
invitación esperaba `09:00` de Buenos Aires usando implícitamente la zona de la máquina; Red
reproducida con `TZ=UTC` (render `12:00`). Se fijó explícitamente `America/Argentina/Buenos_Aires`
en el test manteniendo la aserción exacta `27/10, 09:00`; Green: prueba focal bajo `TZ=UTC` y
`npm run check` con Node 24 (33 archivos, 474 passed, 2 expected-fail, build). Seguimiento en
`2a1ed9b`; también forman parte de la trazabilidad `471785d` y `864445b`.

**Revisión 2 de PR #41 (2026-10-21)**: no mergear; 1 importante, 2 menores y 5 nits; corregidos
en `46a9b67` y el commit documental que registra esta entrada. Se añadieron pruebas por las filas
faltantes de T-F502/T-F503/T-F504, incluido lock y estado “Procesando…” por fila, y se fijó `gcTime`
para que M12 ejercite la caché. Red→Green: las pruebas nuevas fallaron con las mutaciones
correspondientes y pasaron restauradas. `npm run check` con Node 24 pasó: 33 archivos, 483 passed,
2 expected-fail, typecheck y build. Mutaciones repetidas: M3b, M4b, M5 (lock y `disabled` juntos),
M7, M9, M10, M12, M15, M16, M17, (d) lock global, (d') “Procesando…” global y (e') toast de
pantalla en 401: **todas detectadas**. Red→Green adicional cubrió el aviso S-10 tras `403
email_not_verified`: warning de §12.2 y acción de reenvío mientras el formulario está visible;
`/me=false` muestra BR-F14 sin descripción duplicada; `/me=true` descarta el aviso obsoleto y
conserva email/rol sin segundo POST ni toast; si el refetch falla, conserva el aviso. La decisión
fue consultada con `frontend-architect`, que indicó derivar el estado de `/me` como fuente de
verdad. No se repitió navegador (sin cambios a `RequireSession`, `expireSession` ni
`queryClient.ts`). Revisión: pendiente (Claude Code); PR #41 sigue abierto y sin merge.

**Revisión 3 de PR #41 (Claude Code, 2026-10-21, cabeza `6f9ea78`)**: merge OK con nits. Los
hallazgos importante y menores de la revisión 2 quedaron corregidos. Mutaciones repetidas acá, cada
una detectada por su test: M12, (d) lock global, (d') "Procesando…" global, (e') toast de pantalla
en `401`, S-10 sin descartar el aviso obsoleto con `/me` confirmado y S-10 sin el aviso de
advertencia. `npm run check` con Node 24: 33 archivos, 483 passed, 2 expected-fail, typecheck y
build. Prueba de navegador (revisión 2, `471785d`, Playwright en Chrome 146): flujo F5 completo con
"Tu sesión se cerró" y 9/9 de la reproducción corta de la carrera, en dev y en build de producción;
`46a9b67` no toca la lógica de sesión. Corrección al registro de la revisión 2: los 5 nits **no** se
aplicaron. `EmptyStateProps` sigue con campos opcionales en lugar de la unión discriminada;
`useVerifyToInviteNotice` mapea `already_verified` a `'sent'`; el `push` de `resendInvitation` sigue
duplicado en `rules.ts`; `useForm` sigue tipado solo con `z.input`; el loader de `RequireSession`
sigue duplicado. Quedan como seguimiento, junto con un nit nuevo: los tests de `401` de T-F503
simulan `onUnauthenticated` en vez de verificar el login con el aviso (cubierto por
`session.test.tsx` y por la prueba de navegador). Revisión: merge OK (Claude Code, 2026-10-21).

**Seguimientos de revisión 3 de F5 (2026-10-21)**: los cinco nits pendientes de la revisión 3 y el
test nuevo de `401` se corrigieron en `c4a78fa`, `b3fbf4a`, `18b7c62`, `616f344`, `8c712c1` y
`3f1c5ff` (seis commits funcionales). `npm run check` con Node 24: 34 archivos, 486 passed,
2 expected-fail, typecheck y build; suite focal: 8 archivos, 88 passed. El test real del handler
global primero falló al mutar temporalmente su callback (no abría login) y pasó al restaurarlo; el
caso de aviso `already_verified` también se probó en rojo y verde.

**Revisión de los seguimientos de F5** (Claude Code, 2026-10-21, cabeza `918c8ba`): merge OK con 2 nits. Mutaciones: `already_verified`
→ `'sent'` detectada; `EmptyState` con `to` opcional detectada por el `@ts-expect-error`; `expireSession`
sin navegar detectada por el test nuevo del `401`; `expireSession` sin `client.clear()` detectada por
4 tests de T-F104, pero no por el test nuevo. Nits: (1) en ese test, las aserciones de caché vacía
pasan aunque no se limpie nada, porque el cliente de test usa `gcTime: 0` y ninguna query tiene
observadores (la misma trampa que tenía M12); (2) `InvitationFormValues` (`schemas.ts:15`) quedó
exportado sin uso. `npm run check` con Node 24: 34 archivos, 486 passed, 2 expected-fail, typecheck y
build. Revisión: merge OK (Claude Code, 2026-10-21).

---

### Fase F6 — Historia 4: Datos de la empresa y logo (P2)

**Objetivo**: el Administrador edita los datos fiscales y de contacto y sube el logo, incluso
desde una foto del celular (que se achica y se endereza en el navegador), y el encabezado se
actualiza sin recargar.

**Prueba independiente**: con el backend (T-B706) y MinIO, en HTTPS local: cargar un CUIT válido;
subir una foto JPEG grande (> 2 MiB, > 2000 px, sacada con un celular y copiada a la computadora) y
ver "Preparando la imagen…", luego "Logo actualizado. Lo achicamos para que pese menos." y el logo
nuevo en el encabezado; subir un PNG con transparencia chico y verlo tal cual; cerrar sesión,
entrar con otra empresa en el mismo navegador y verificar que **no** se ve el logo anterior.
**En un celular real** (Android y, si hay, iPhone), elegir una foto de la galería: necesita un
origen HTTPS accesible desde el teléfono (hallazgo H-12, `ui.md` §27.2): un entorno de *staging*
si existe; si no, en Android, reenvío de puertos de Chrome (`chrome://inspect` → *Port
forwarding* `8443` → `localhost:8443`) con la CA de mkcert instalada en el teléfono (supuesto
S-F10). Valida S-F8 y NFR-F13; si no hay forma de hacerla, se reporta como pendiente.

**T-F601 [T] — CUIT** · DD-16, `ui.md` §13.11
- **Red**: la **misma tabla de casos que T-B701** (con la misma fuente citada): válido con y sin
  guiones (`NN-NNNNNNNN-N`) → `true`; guiones en otra posición (p. ej. `3-0123456789-1`) → `false`,
  como el servidor (revisión 3); dígito verificador inválido → `false`; 10 dígitos o letras → `false`; casos
  del módulo 11 con resto 10 u 11 según la regla oficial.
- **Green**: `lib/cuit.ts` (`isValidCuit`) pasa la tabla.

**T-F602 [T] — Datos de la empresa** · US-4, DD-15, DD-27, BR-F09, BR-F10, INV-F04, DD-F27, DD-F32, DD-F33, INV-F18, INV-F20, `ui.md` §12.4, §13.11, P-F21, P-F22
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | `GET /tenant` pendiente / `503` | *skeleton* en la región "Cargando los datos de tu empresa" con `aria-busy="true"` (*(P-F21)*) / "No pudimos cargar los datos de tu empresa." + "Reintentar" |
  | Datos cargados | campos con sus valores; "Moneda base: Pesos (ARS)" + "No se puede cambiar" (no editable) |
  | Sin cambios | "Guardar cambios" deshabilitado |
  | Cambiar solo el teléfono → Guardar | `PATCH /tenant` con `{ phone }` solamente |
  | Vaciar la razón social → Guardar | `{ legal_name: null }` |
  | CUIT con dígito verificador inválido | error en el campo; sin request |
  | `422 invalid_tax_id` / `422 invalid_timezone` del servidor | error en "CUIT" / en "Zona horaria" |
  | `200` | toast "Guardamos los datos de la empresa."; el encabezado muestra el nombre nuevo |
  | Salir con cambios sin guardar | "Tenés cambios sin guardar. ¿Salir igual?" con "Si salís ahora, se pierden los cambios que todavía no se guardaron." y el foco en "Quedarme" al abrir (*(P-F21)*); "Salir" (destructivo) navega, "Quedarme" no |
  | *(DD-F32)* Cambios sin guardar → "Guardar cambios" → `PATCH /tenant` `401 unauthenticated` | **sin** el aviso "Tenés cambios sin guardar"; `/login?next=%2Fsettings%2Fcompany&reason=session_expired` con "Tu sesión se cerró. Ingresá de nuevo para seguir." y "Los cambios que no habías guardado se perdieron." |
  | Cambios sin guardar y `['session']` pasa a `null` al enfocar la ventana | lo mismo |
  | Preparando el logo (adaptador de canvas pendiente) y `['session']` pasa a `null` | lo mismo; cuando el adaptador resuelve, no se envía `PUT /tenant/logo` |
  | Aviso "Tenés cambios sin guardar" abierto (tocó "Ajustes") y llega el `401` | el aviso se cierra; login con las dos líneas; `next` = `/settings/company`, no `/settings` (S-F13) |
  | Desde ese login, ingresar | vuelve a `/settings/company` con los datos del servidor; "Guardar cambios" deshabilitado |
  | `401` sin cambios sin guardar | login solo con "Tu sesión se cerró. Ingresá de nuevo para seguir." |
  | "Salir" en el aviso y después un `401` en otra pantalla | login sin la segunda línea (el guard ya no está activo) |
  | *(P-F21)* Zona horaria, con `Intl.supportedValuesOf('timeZone')` simulado como `America/Argentina/Cordoba`, `America/Buenos_Aires`, `America/Mendoza`, `America/Santiago`, `Europe/Madrid` | grupo "Argentina" primero, con `America/Argentina/Cordoba`, `America/Buenos_Aires` y `America/Mendoza` en ese orden; "Otras zonas" con `America/Santiago` y `Europe/Madrid` (DD-F27) |
  | La zona guardada de la empresa no está en `Intl.supportedValuesOf('timeZone')` (S-F11): `America/Argentina/Buenos_Aires` con la lista anterior / `Europe/Berlin` | aparece igual, seleccionada y primera en "Argentina" / primera en "Otras zonas" (DD-F27; *(P-F21)*). *(P-F22)* Con `America/Argentina/Buenos_Aires`, "Argentina" es `America/Argentina/Buenos_Aires`, `America/Argentina/Cordoba` y `America/Mendoza`: **ninguna** opción `America/Buenos_Aires`. Con `Europe/Berlin` no se oculta nada |
  | *(P-F22)* Zona guardada `America/Argentina/Buenos_Aires` que `Intl` no lista → cambiar solo el teléfono → Guardar | "Guardar cambios" deshabilitado al cargar; el `PATCH` lleva `{ phone }` solamente, sin `timezone` (el campo no quedó modificado; INV-F15) |
  | *(P-F22, unitario de `timeZoneGroups`)* Zona guardada `America/Rosario` con la lista anterior / `America/Buenos_Aires` con la lista `America/Argentina/Buenos_Aires`, `America/Argentina/Cordoba`, `Europe/Madrid` (un navegador con los nombres actuales) / `Asia/Kolkata` con una lista que tiene `Asia/Calcutta` | "Argentina": `America/Rosario`, `America/Buenos_Aires`, `America/Mendoza` (no aparece `America/Argentina/Cordoba`, la misma zona) / "Argentina": `America/Buenos_Aires`, `America/Argentina/Cordoba` (no aparece `America/Argentina/Buenos_Aires`) / las dos en "Otras zonas", `Asia/Kolkata` primera (fuera de Argentina no se deduplica) |
  | *(P-F22, unitario)* `ARGENTINA_LEGACY_ZONES` | exactamente los siete pares de DD-F27 |
  | `503` al guardar | mensaje con "Reintentar"; valores intactos |
  | *(P-F22)* Empresa con logo; elegir un PNG chico y retener la respuesta del `PUT` (el servidor ya confirmó) → cambiar el teléfono → "Guardar cambios" | el botón dice "Guardando…" enseguida y los campos quedan de solo lectura; **ningún** `PATCH` sale mientras el `PUT` no respondió; al soltar el `PUT`, sale el `PATCH` con `{ phone }`; toasts "Logo actualizado." y "Guardamos los datos de la empresa."; al final, el `src` del logo (S-11 y encabezado) tiene el `updated_at` de la respuesta del `PATCH`, la más nueva (DD-F33, INV-F20) |
  | *(P-F22)* Lo mismo, y el `PUT` responde `413` | mensaje del `413` en el control del logo; el `PATCH` sale igual y su toast aparece (uno que falla no frena al siguiente) |
  | *(P-F22)* Lo mismo, y el `PUT` responde `401 unauthenticated` | login con "Tu sesión se cerró. Ingresá de nuevo para seguir." y "Los cambios que no habías guardado se perdieron."; **ningún** `PATCH` enviado (S-F15) |
  | *(P-F22)* Empresa con logo; una relectura de `GET /tenant` en vuelo (disparada con `invalidateQueries(['tenant'])`, como "al enfocar la ventana"), retenida con la empresa anterior → cambiar el teléfono → Guardar → `200` → soltar la relectura | el `src` del logo sigue con el `updated_at` de la respuesta del `PATCH`; la relectura vieja no lo pisa (INV-F20) |
  | `503` al guardar → "Reintentar" → `200` con el mismo `updated_at` | toast "Guardamos los datos de la empresa."; la URL del logo no cambia (DD-43 (4): reintentar es seguro) |
  | Vaciar el nombre → Guardar | "Completá este campo."; ningún request (nunca `name: null`, INV-F15) |
  | Cualquier `PATCH` enviado en esta tabla | el body nunca incluye `base_currency` ni `null` en `name` o `timezone` (INV-F15) |
  | `422` con `{field: 'legal_name', code: 'invalid_value'}` / `{field: 'name', code: 'invalid_value'}` | "Es demasiado largo (máximo 200 caracteres)." en "Razón social" / "Tiene que tener entre 1 y 120 caracteres." en "Nombre de la empresa" (DD-F24) |
  | `400 malformed_request` con `instance` | error general "No pudimos procesar el pedido." con el código |
- **Mutaciones** (P-F22; se aplica cada una, el caso falla y se restaura): (1) quitar el `scope` de
  `useUpdateTenant` → falla la fila "retener la respuesta del `PUT`" (sale el `PATCH` con el `PUT`
  pendiente); (2) escribir la respuesta del `PATCH` sin `cancelQueries` → falla la fila de la
  relectura en vuelo; (3) agregar la zona guardada sin quitar su equivalente → falla la fila de
  `America/Argentina/Buenos_Aires` (aparece `America/Buenos_Aires`); (4) comparar los nombres en vez
  de la zona actual del mapa → fallan Rosario y el navegador con los nombres actuales.
- **Green**: pasa la tabla.

**T-F603 [T] — Logo en la pantalla y en el encabezado** · US-4, DD-11, DD-23, DD-31, DD-F11, DD-F12, DD-F22, DD-F26, DD-F33, BR-F13, INV-F10, INV-F14, INV-F20, `ui.md` §11.1, §13.11, §14.4, P-F21, P-F22
- **Red** (pantalla con MSW; el módulo `features/tenant/logo/canvas.ts` con `vi.mock`: `decodeImage`
  devuelve un bitmap falso con el tamaño pedido y `encodeBitmap` un `Blob` del tamaño que fija cada
  caso):

  | Interacción | Resultado observable |
  |---|---|
  | `has_logo: false` | iniciales + "Todavía no subiste un logo"; encabezado con iniciales |
  | `has_logo: true` | `<img alt="Logo de {empresa}">` con `src` = `/api/v1/tenant/logo?v=` + `encodeURIComponent(id-updated_at)` en S-11 y en el encabezado |
  | Elegir un PNG chico dentro de los límites | sin "Preparando…" visible más de un instante; `PUT /tenant/logo` multipart con **una sola** parte `file` con los **mismos bytes** del archivo; toast "Logo actualizado." |
  | Elegir un PNG de 1000×1000 de **exactamente 2 097 152 bytes** (encabezado real + relleno) | se sube tal cual (mismos bytes); los falsos del canvas no se llamaron |
  | Elegir un JPEG de 5 MB y 4000×3000 (bytes de fixture con encabezado real) | "Preparando la imagen…" en la región `role="status"` de `LogoUploader`, presente y vacía antes de elegir el archivo (el mismo nodo; INV-F19, P-F20); "Cambiar logo" y "Quitar" deshabilitados; luego "Subiendo logo…"; `PUT` con un archivo `image/jpeg` ≤ 2 097 152 bytes; toast "Logo actualizado. Lo achicamos para que pese menos."; `src` con el `updated_at` nuevo en S-11 y en el encabezado |
  | Elegir un SVG / un GIF / un WebP | mensaje de §13.11.1 para cada uno; **ningún** request |
  | *(P-F21)* Elegir un archivo con bytes que no son de ninguna imagen conocida (p. ej. texto con el nombre `logo.png`) | "El logo tiene que ser una imagen PNG o JPG." (`unsupported_format`, como T-F604 y `ui.md` §13.11.1); ningún request |
  | *(P-F21)* Elegir un PNG con la firma correcta y el encabezado cortado | "No pudimos leer la imagen. Probá con otro archivo PNG o JPG." (`unreadable`); ningún request |
  | El adaptador falla al decodificar | "No pudimos leer la imagen. Probá con otro archivo PNG o JPG."; ningún request |
  | Ningún paso de la escalera entra (el adaptador falso devuelve siempre 3 MB) | "No pudimos achicar la imagen lo suficiente…"; ningún request |
  | `413` / `415` del servidor | mensajes de §12.2 en el control del logo |
  | `422` con `errors: [{field: 'file', code: 'invalid_value'}]` / `[{field: 'file', code: 'required'}]` | "No pudimos leer la imagen o mide más de 2000 × 2000 px. Probá con otra imagen del logo." / "Elegí una imagen para el logo." en el control del logo (no en un campo del formulario de datos) |
  | `400 malformed_request` con `instance` | "No pudimos subir el logo." + "Recargá la página y probá de nuevo." + código |
  | `503` / sin red al subir, y el `GET /tenant` posterior trae el `updated_at` de antes | mensaje con "Reintentar" en el control del logo |
  | `503` / sin red al subir, el `GET /tenant` posterior trae `has_logo: true` y otro `updated_at`, y `GET /tenant/logo` devuelve los mismos bytes del archivo enviado (el `COMMIT` confirmó, DD-42) | toast "Logo actualizado."; sin mensaje de error; `src` con el `updated_at` nuevo (DD-F26; *(P-F21)*) |
  | *(P-F21)* `PUT` fallido + `PATCH` concurrente → no es éxito: la empresa ya tenía logo; `PUT` → `503` sin confirmar y, mientras tanto, un `PATCH /tenant` de otra sesión; el `GET /tenant` trae `has_logo: true` y otro `updated_at`, y `GET /tenant/logo` devuelve los bytes del logo anterior | mensaje con "Reintentar" en el control del logo; **ningún** toast "Logo actualizado."; "Reintentar" envía otra vez el mismo archivo (DD-F26) |
  | *(P-F21)* Lo mismo, pero `GET /tenant/logo` responde `503` / `404` / sin red | mensaje con "Reintentar"; ningún toast (sin comprobar no hay éxito) |
  | `503` al quitar, y el `GET /tenant` posterior trae `has_logo: false` | iniciales; toast "Quitamos el logo." (DD-F26; *(P-F21)* sin ambigüedad: no hay logo, lo haya quitado esta sesión u otra) |
  | *(P-F21)* `503` al quitar, y el `GET /tenant` posterior trae `has_logo: true` | el logo sigue; mensaje con "Reintentar"; el foco vuelve a "Quitar" |
  | Salir mientras se prepara o sube | pide confirmación (BR-F10). *(P-F21)* "Salir" mientras se prepara: navega y, cuando el adaptador resuelve, no se envía `PUT`. "Salir" mientras se sube (`PUT` pendiente): navega; cuando el `PUT` responde `200`, el toast "Logo actualizado." aparece en la pantalla nueva |
  | "Quitar" → confirmar → `204` | *(P-F21)* el diálogo dice "¿Quitar el logo?" / "Vamos a mostrar las iniciales de tu empresa en su lugar. Podés subir otro logo cuando quieras.", con el foco en "Cancelar" al abrir; mientras espera, "Quitando logo…" y los dos botones deshabilitados; después, iniciales, toast "Quitamos el logo." y el foco en "Cambiar logo" |
  | *(P-F21)* "Quitar" → "Cancelar" | el logo sigue; el foco vuelve a "Quitar" (INV-F10) |
  | *(P-F22)* Cambiar el teléfono → "Guardar cambios" con el `PATCH` retenido → elegir un PNG chico | "Subiendo logo…"; **ningún** `PUT` mientras el `PATCH` no respondió; al soltarlo, sale el `PUT`, aparece "Logo actualizado." y el `src` tiene el `updated_at` de la respuesta del `PUT`, la más nueva (DD-F33) |
  | *(P-F22)* `PATCH` retenido → "Quitar" → confirmar | "Quitando logo…"; ningún `DELETE` hasta que responde el `PATCH`; después, iniciales y "Quitamos el logo." |
  | *(P-F22)* Una relectura de `GET /tenant` en vuelo, retenida con la empresa anterior → elegir un PNG chico → `200` → soltar la relectura | el `src` sigue con el `updated_at` de la respuesta del `PUT`; la relectura vieja no lo pisa (INV-F20) |
  | La imagen falla al cargar (`404` del objeto ausente o `503` del almacenamiento, DD-42) | iniciales; ningún mensaje de error |
  | Control de archivo | etiqueta accesible "Cambiar logo"; `accept="image/png,image/jpeg"`; operable con teclado |
- **Mutación** (P-F21; se aplica, el caso falla y se restaura): dar por guardado el logo con
  `has_logo` y otro `updated_at`, sin comparar los bytes → falla la fila de "`PUT` fallido + `PATCH`
  concurrente".
- **Mutaciones** (P-F22): quitar el `scope` de `useUploadLogo` → falla "Guardar cambios con el
  `PATCH` retenido → elegir un PNG chico" (sale el `PUT` con el `PATCH` pendiente); quitar el
  `scope` de `useDeleteLogo` → falla "`PATCH` retenido → Quitar"; escribir la respuesta del `PUT`
  sin `cancelQueries` → falla la fila de la relectura en vuelo.
- **Green**: pasa la tabla.

**T-F604 [T] — Preparación del logo: funciones puras y orquestación** · DD-11, DD-31, DD-F20, DD-F21, DD-F22, BR-F13, INV-F13, H-11, `ui.md` §13.11.1, P-F21
- **Red** (unitario; bytes de prueba armados en el test, sin imágenes reales):

  | `sniffImageType` | Esperado |
  |---|---|
  | Firma PNG | `png` |
  | `FF D8 FF E0` y `FF D8 FF E1` (JFIF y EXIF) | `jpeg` |
  | `GIF89a` / `RIFF….WEBP` / `….ftypheic` | `gif` / `webp` / `heic` |
  | Texto `<svg …>`, con BOM y espacios antes, y `<?xml … ?><svg` | `svg` |
  | Bytes arbitrarios con `declaredType = 'image/svg+xml'` | `svg` |
  | Bytes arbitrarios, archivo vacío | `unknown` |

  | `readImageSize` | Esperado |
  |---|---|
  | PNG con `IHDR` de 3000×2000 | `{ width: 3000, height: 2000 }` |
  | JPEG con `APP1` (EXIF de 20 KB) antes de un `SOF0` de 4000×3000 | `{ width: 4000, height: 3000 }` |
  | JPEG progresivo (`SOF2`) | dimensiones correctas |
  | JPEG con un `DHT` (`C4`) antes del `SOF` | no lo confunde con un `SOF` |
  | Encabezado truncado | `null` |

  | `planLogoProcessing` | Esperado |
  |---|---|
  | PNG de 800×400 y 300 KB | `upload_original` |
  | PNG de 1000×1000 y **2 097 152** bytes | `upload_original` (el límite es inclusivo, igual que en el servidor) |
  | PNG de 1000×1000 y **2 097 153** bytes | `reencode` `image/png` con la escalera PNG |
  | PNG de 3000×3000 (o de 1500×1500 y 2,5 MB) | `reencode` `image/png` con la escalera PNG; ningún `maxSide` mayor al lado original; *(P-F21)* con 1500×1500, los pasos 1500, 1200, 1000 y 700 (sin repetir 1500) |
  | JPEG de 1200×800 y 200 KB | `reencode` `image/jpeg` (DD-F21) con primer paso (1200, 0,90) |
  | JPEG de 4000×3000 y 5 MB | `reencode` `image/jpeg` con la escalera JPEG completa |
  | Cualquier imagen de más de 25 MP o archivo de más de **20 971 520** bytes (*(P-F21)* 20 MiB; con exactamente 20 971 520 se procesa) | `reject` `too_large_to_process` |
  | `svg` / `gif` / `webp` / `heic` / `unknown` | `reject` `svg` / `unsupported_format` (los cuatro restantes) |
  | PNG o JPEG con `width: null` | `reject` `unreadable` |

  | `fitWithin` | Esperado |
  |---|---|
  | (4000, 3000, 2000) / (3000, 4000, 2000) / (800, 400, 2000) | (2000, 1500) / (1500, 2000) / (800, 400) |

  | `prepareLogo` (con `decodeImage` y `encodeBitmap` falsos inyectados) | Esperado |
  |---|---|
  | PNG dentro de los límites | `ok`, mismo `File`, `reencoded: false`; los falsos no se llamaron |
  | JPEG grande; el falso devuelve 2,4 MB, 2,1 MB y después 1,5 MB | `ok`, `resized: true`, archivo `image/jpeg` de 1,5 MB; `decodeImage` llamado **una** vez; `encodeBitmap` tres veces con los pasos de la escalera en orden |
  | JPEG grande; el falso devuelve **2 097 153** bytes y después **2 097 152** | `ok` con el segundo (el borde exacto entra) |
  | Ningún paso entra | `{ ok: false, reason: 'cannot_shrink' }` |
  | `decodeImage` rechaza | `{ ok: false, reason: 'unreadable' }` |
  | *(P-F21)* JPEG de 1200×800 y 200 KB; el falso devuelve 150 KB | `ok`, `reencoded: true`, `resized: false` (solo se volvió a codificar; BR-F13) |
  | *(P-F21)* JPEG de 1200×800 y 1,9 MB; el falso devuelve **2 097 153** bytes y después 1,5 MB | `ok`, `resized: true` (bajó la calidad para entrar; BR-F13) |
  | *(P-F21)* El primer paso lanza al codificar y el siguiente entra | `ok` con el siguiente; `encodeBitmap` llamado dos veces |
  | *(P-F21)* JPEG de 1,9 MB y 1200×800 con 1,2 MiB de segmentos `APPn` antes del `SOF` | `ok`: las dimensiones se leen del archivo entero, como el servidor |
  | *(P-F21)* Archivo de 20 971 521 bytes | `{ ok: false, reason: 'too_large_to_process' }` sin leer su contenido (ni `arrayBuffer` ni `slice` del archivo se llamaron) |
  | En todos los caminos con decodificación | el bitmap se cierra (`close` del falso llamado) |
  | Constante | `LOGO_TARGET_MAX_BYTES === 2_097_152` (igual a `LogoMaxBytes` del backend, DD-31); *(P-F21)* `LOGO_INPUT_MAX_BYTES === 20_971_520` |
- **Green**: pasa la tabla.
- **Refactor**: las constantes (`limits.ts`) en un solo lugar; `prepareLogo` sin ramas de formato
  que no estén en `planLogoProcessing`.

**T-F605 — Implementar** `CompanyPage`, `LogoUploader`, `useUpdateTenant`, `useUploadLogo`
(`putTenantLogo`, con una sola parte `file`), `useDeleteLogo`, `logoUrl`, `lib/cuit.ts`,
`features/tenant/logo/` (`limits.ts`, `sniff.ts`, `plan.ts`, `canvas.ts`, `prepareLogo.ts`); el
encabezado pasa a mostrar el logo. *(Enmienda de F0, DD-F32)* `lib/unsavedChanges.ts`
(`useUnsavedChangesGuard`, `hasUnsavedChanges`), usado una vez en `CompanyPage` con `when` =
formulario con cambios o logo en curso. El manejador de §12.4 pasa `state: { unsavedChangesLost:
true }` si `hasUnsavedChanges()` (leído antes de navegar). Regla `no-restricted-imports` que prohíbe
`useBlocker` de `react-router` fuera de `src/lib/unsavedChanges.ts` (INV-F18). *(Enmienda de F6,
P-F21)* `features/tenant/timezones.ts` (`ARGENTINA_LEGACY_ZONES`, `timeZoneGroups`), la
comprobación de bytes de `useUploadLogo` (DD-F26) y `lib/companyInitials.ts`. *(Enmienda de F6,
P-F22)* `TENANT_CHANGES_SCOPE` en `features/tenant/api.ts`, como `scope` de las tres mutaciones de
la empresa, y `cancelQueries(tenant)` antes de escribir la respuesta (DD-F33, INV-F20);
`ARGENTINA_LEGACY_ZONES` pasa a mapa y `timeZoneGroups` oculta el equivalente de la zona guardada
(DD-F27).

**Checkpoint Fase F6**: `npm run check` en verde + prueba independiente (la prueba en un celular
real, con su resultado para S-F8, S-F10 y NFR-F13, o reportada como pendiente por H-12).

**Fase F6 completa (2026-10-21)**: T-F601–T-F605 implementadas en
`feat/001-frontend-company-settings` (sale de `main` en `910e2bc`). Commits: `539714b` (`isValidCuit`,
T-F601), `e24701f` (`features/tenant/logo/*`, T-F604), `5a48ccb` (`CompanyPage`, `CompanyEditor`,
`LogoUploader`, hooks de `api.ts`, `useLogoActions`, T-F602/T-F603/T-F605), `66aabfa` (foco al cerrar
el diálogo de "Quitar"), `1280685` (test de la regla `useBlocker`, INV-F18) y `d10f2e1` (tests de
pantalla del logo y de sesión vencida). `npm run check` con Node 24: lint, formato, generación,
typecheck, 43 archivos de test, 628 passed y 2 expected-fail, y build. No se tocó Go ni el contrato,
así que no corrió `make check`. Enmienda DD-F32 de T-F605: el manejador de §12.4
(`hasUnsavedChanges()` leído antes de navegar), `lib/unsavedChanges.ts` y la regla `restrictedBlocker`
ya estaban hechos en F0; solo faltaba el test de la regla (agregado en `importBoundaries.test.ts`: 9
casos; rechaza `useBlocker` y su alias en `features/`, `app/`, `lib/`, `components/` y `api/`, y lo
permite en `lib/unsavedChanges.ts`). El encabezado ya mostraba el logo desde F3 (`AppBrand`); F6 lo
cubre con tests de `src` en S-11 y en el encabezado. S-F13 verificado en jsdom: con el aviso abierto,
el `401` completa la navegación al login, el aviso desaparece y `next` es `/settings/company`.

Mutaciones (aplicadas, test en rojo, restauradas): sin `setQueryData` en `useUpdateTenant`; `name`/
`timezone` como `null` en `buildTenantUpdate`; la reconciliación del logo sin comparar `updated_at`
(sobrevivió hasta que el caso "503 reemplazando un logo previo" se sumó a la tabla); sin la guarda de
"montado" en `useLogoActions` (el `PUT` salía con la sesión muerta); el guard sin el logo en curso;
`LiveRegion` montada solo con el mensaje; una segunda parte multipart; el toast sin la variante
"achicamos"; `useUnsavedChangesGuard` sin la excepción de sesión vencida; `hasUnsavedChanges()` siempre
falso; la regla `useBlocker` desactivada; sin `reset` tras guardar; sin reconciliación en `DELETE`;
`accept="image/*"`; el foco sin devolverse tras el diálogo (la primera versión de esta mutación estaba
mal armada y sobrevivió; la corregida fue detectada); CUIT sin dígito verificador; la zona guardada
fuera de la lista. En T-F601/T-F604: formato de guiones relajado, módulo 11 relajado, `<=` → `<` en el
borde de 2 097 152, `>=` en el límite de `planLogoProcessing`, sin `bitmap.close()`, `DHT` tomado como
`SOF`, el PNG tratado como JPEG. Las 24 fueron detectadas. Ninguna aserción depende de una caché vacía.

Desviaciones de las firmas de §15 (para el `frontend-architect`):
1. `LogoUploaderProps.error` pasa de `string | null` a `UserMessage | null` (título, descripción,
   `requestId`, `retryable`) y suma `onRetry?: () => void`. Con un `string` no se pueden mostrar el
   código de un `400` ni "Reintentar" en el control del logo, que T-F603 pide.
2. `ConfirmDialogProps` suma `cancelLabel?: string` (por defecto "Cancelar") para el "Quedarme" del
   aviso de cambios sin guardar.
3. `prepareLogo` lee solo el primer MiB del archivo para la firma y las dimensiones (no los 20 MB);
   un JPEG con más de 1 MiB de metadatos antes del `SOF` da `unreadable`. `PrepareLogoResult.resized`
   es verdadero solo si el original rompía los límites del servidor: un JPEG dentro de los límites que
   se vuelve a codificar (DD-F21) da `reencoded: true, resized: false` y el toast "Logo actualizado."
   sin "Lo achicamos". BR-F13 no distingue los dos casos; si se quiere otro texto, es una decisión de
   diseño.
4. `planLogoProcessing` omite los pasos de la escalera que repetirían el anterior al topar con el lado
   original (un PNG de 1500 px prueba 1500, 1200, 1000, 700). Un paso que lanza al codificar cuenta
   como "no entró". `LOGO_INPUT_MAX_BYTES` = 20 × 1024 × 1024.
5. `api/tenant.ts` exporta `tenantQuery` (las opciones de `useTenant`), que las mutaciones del logo
   usan para releer la empresa (DD-F26). `lib/companyInitials.ts` sale de `AppBrand`.

Huecos de diseño (decididos con el texto mínimo; confirmar o cambiar):
- Diálogo de "Quitar": no hay texto en §13.11. Usé "¿Quitar el logo?" / "Vamos a mostrar las
  iniciales de tu empresa en su lugar. Podés subir otro logo cuando quieras." / "Quitar" /
  "Quitando logo…".
- Descripción del aviso de cambios sin guardar: §13.11 solo da el título. Usé "Si salís ahora, vas a
  perder lo que cargaste.". Otros textos propios: región "Cargando los datos de la empresa", títulos
  de sección "Logo" y "Datos", grupos "Argentina" y "Otras zonas" del selector.
- DD-F27 pide agrupar en "Argentina" "los alias que devuelva `Intl`" y descarta una tabla de alias; sin
  tabla solo se puede agrupar por el prefijo `America/Argentina/`. Node 24 sí devuelve `America/Buenos_Aires`
  y otros alias en `supportedValuesOf` (418 zonas), así que quedan en "Otras zonas". La zona guardada
  que `Intl` no lista se agrega al principio de su grupo (S-F11 sigue sin verificarse en navegadores).
- T-F603 pide "No pudimos leer la imagen…" para "bytes que no son imagen", pero T-F604 manda `unknown`
  a `unsupported_format` ("El logo tiene que ser una imagen PNG o JPG."). Implementé T-F604 (y §13.11.1);
  "No pudimos leer…" sale con firma PNG/JPEG y encabezado ilegible, o si `decodeImage` falla.
- El arranque de la preparación no se puede cancelar: si la página se desmonta (sesión vencida o el
  usuario eligió "Salir"), `prepareLogo` termina pero el `PUT` no se envía. La firma de §15.4 no tiene
  `AbortSignal`.

Infraestructura de tests: `toast.dismiss()` global en `setup.ts` (los toasts de `sonner` viven en un
store de módulo y pasaban de un test al siguiente); *polyfills* de `hasPointerCapture` y
`scrollIntoView` para el `Select` de Radix. jsdom no puede pasar un `File`/`FormData` propios a
`fetch` de Node (el cuerpo multipart sale roto y MSW no lo parsea), así que los tests del logo
sustituyen `FormData` y `File` por los de Node (`src/test/nodeFiles.ts`); T-F706 sigue siendo quien
prueba el multipart real del navegador. Los casos "al enfocar la ventana" se ejercitan con
`invalidateQueries(['session'])`, el mismo camino de `['session']` pasando a `null`.

**Prueba independiente (Claude Code, 2026-10-21, Playwright en Chrome 146, `5520bac`)**: Vite dev en
`https://localhost:5173`, backend en 8444 con MinIO (`crm-dev`), un solo `crm serve`; pasó 2 de 2
corridas (una tercera cortó en el registro por la cuota de signup, `429`). Imágenes sintéticas:
una foto de 7 355 522 bytes, 4000×3000 con EXIF `Orientation=6`, y un PNG RGBA de 320×160 y
3128 bytes. CUIT con dígito inválido: error en el campo y ningún `PATCH`; CUIT válido
`20-12345678-6` guardado (el servidor lo devuelve normalizado, `20123456786`) y presente tras
recargar. "Tenés cambios sin guardar. ¿Salir igual?": "Quedarme" se queda en `/settings/company`
y "Salir" navega a `/settings`. Foto: la región de estado mostró "Preparando la imagen…" y
"Subiendo logo…", toast "Logo actualizado. Lo achicamos para que pese menos." en ~1,2 s; el
servidor guardó un JPEG de 1 063 742 bytes, 1500×2000 (vertical: la orientación EXIF se aplicó;
verificado a ojo) y sin segmento EXIF; el logo apareció en S-11 y en el encabezado sin recargar
(0 navegaciones). PNG chico: subido byte a byte (mismo SHA-256), toast "Logo actualizado.".
Cerrar sesión y registrar otra empresa en el mismo navegador: ningún `<img>` "Logo de …" en el
panel ni en S-11, "Todavía no subiste un logo", `GET /tenant/logo` → `404`. Celular real
(S-F8, S-F10, NFR-F13): **pendiente** por H-12 (no hay origen HTTPS accesible desde el teléfono
en este entorno). Arnés: `~/Documents/Codex/crm-progreso/f6-e2e/`. Revisión: pendiente (Codex).
*(P-F21)* Las desviaciones y los huecos de esta entrada, y los hallazgos 1 y 2 de la revisión 1 del
PR #43, los resuelve `ui.md` P-F21: se aceptan las desviaciones 1, 2, 4 y 5 (la regla de `resized`,
con un ajuste) y se rechaza el tope de 1 MiB de la 3.

**P-F21 implementada (2026-10-21)**: los cambios de código de la enmienda sobre F6, en
`feat/001-frontend-company-settings` (cabeza `fa73425`, la que aplicó P-F21 a `ui.md` y a este archivo).
Commits: `2ec2a7c` (textos y foco: región "Cargando los datos de tu empresa"; aviso de salida con la
descripción nueva y "Salir" destructivo; tests de T-F602/T-F603), `0ca3de9` (`ARGENTINA_LEGACY_ZONES` y
`timeZoneGroups`, DD-F27 revisada), `bdc3951` (`prepareLogo` lee el archivo entero tras mirar `file.size`;
`resized` también si el primer paso no entró; `useUploadLogo` compara los bytes del logo vigente,
DD-F26 revisada), `5fcd4a6` (test de "salir mientras se sube", hallazgo 3 de Codex) y `65ec917` (causa
del timeout de `CompanyPage.test.tsx`, abajo). Sin dependencias nuevas; no se tocó Go, el contrato ni
`ui.md`. Supuesto S-3 confirmado: `openapi-fetch` 0.17 deja pasar `parseAs: 'blob'` y `cache: 'no-store'`
en `GET /tenant/logo`, así que no hizo falta el `Request` alternativo. `logoVersion(tenant)` sale de
`logoUrl` en `api/tenant.ts` para que la comprobación pida la misma `v`.

Evidencia S-1 (verificada por el usuario): `Intl.supportedValuesOf('timeZone')` devuelve 418 zonas tanto
en Node 24.22.0 como en Chrome 146.0.7680.178. Las argentinas son `America/Argentina/La_Rioja`,
`Rio_Gallegos`, `Salta`, `San_Juan`, `San_Luis`, `Tucuman` y `Ushuaia`, más `America/Buenos_Aires`,
`America/Catamarca`, `America/Cordoba`, `America/Jujuy` y `America/Mendoza`. **No** aparecen
`America/Argentina/Buenos_Aires`, `Cordoba`, `Mendoza`, `Jujuy` ni `Catamarca`, ni `America/Rosario`. La
zona por defecto del navegador es `America/Buenos_Aires`. Con esto la sospecha de la propuesta se
confirma: el default del backend (`America/Argentina/Buenos_Aires`) no está en la lista y aparece primero
en "Argentina" como zona guardada. Firefox y Safari quedan para T-F705.

Mutaciones (aplicadas, test en rojo, restauradas):
- Quitar `ARGENTINA_LEGACY_ZONES` de `timeZoneGroups`: fallan 3 casos de `timezones.test.ts` y 2 de
  `CompanyPage.test.tsx` (el orden de las opciones y la zona guardada `Europe/Berlin`).
- Volver a la condición `has_logo && updated_at !==` sin comparar bytes: fallan los 4 casos nuevos
  ("`PUT` fallido + `PATCH` concurrente" y la comprobación que falla con `503`, `404` y error de red).
- Comparar solo el tamaño y no el contenido: falla el caso del `PATCH` concurrente (el logo anterior se
  sirve con el mismo tamaño que el enviado).
- Sacar el logo en curso de la condición del guard en `CompanyEditor.tsx` (`isDirty` solo): fallan "salir
  mientras se prepara" y "salir mientras se sube". Dejar solo `logo.pending === 'processing'` (el logo
  que se sube queda fuera): falla únicamente "salir mientras se sube".
Los cambios de `prepareLogo` (`resized`, archivo entero, 20 971 521 bytes sin leer) y las filas de foco
y textos se escribieron primero en rojo: los 3 casos nuevos de `prepareLogo.test.ts` y las aserciones de
la región y de la descripción del aviso fallaron antes del cambio. Las aserciones de foco del diálogo de
"Quitar" y del aviso ya pasaban (Radix pone el foco en "Cancelar"; el efecto de `66aabfa` devuelve el
foco): quedan como documentación ejecutable, S-2 confirmado. Ninguna aserción depende de una caché vacía:
la relectura usa `staleTime: 0` y el estado se lee del DOM.

Timeout de `CompanyPage.test.tsx`: **causa**, el `Select` de Radix renderiza sus ~400 `SelectItem` aunque
esté cerrado y `CompanyEditor` los volvía a renderizar en cada tecla (~60 ms por pulsación en jsdom; un
`fireEvent.change` solo costaba 46 ms). Tipear un CUIT de 15 caracteres llevaba ~0,9 s aislado y más de
5 s con los 40 archivos en paralelo. No eran las interacciones del `Select` abierto, ni `userEvent` sin
`delay: null` (se probó y no cambió nada: 3 de 3 corridas completas siguieron con timeout de 5 s, en
5117, 5213 y 5141 ms), ni las rutas lazy (`preloadCompanyModules` ya las precarga). **Arreglo**: el selector
pasa a `TimeZoneSelect`, un componente `memo` con su `Controller` adentro y `onPick` estable; una tecla en
otro campo ya no lo toca (~3 ms por pulsación, `fireEvent.change` 3 ms). Es una mejora real del producto,
no solo de los tests, y no se subió ningún timeout. Tiempos de `npx vitest run` completo, 3 corridas
seguidas, archivo `CompanyPage.test.tsx` (suma de sus 22 tests / test más lento): antes del arreglo, 34,6 s
y 4,2 s en 626 tests, y con 639 tests 3 de 3 corridas fallaron por timeout; después, 22,7 s / 1,7 s,
24,7 s / 2,3 s y 23,6 s / 1,9 s, las tres con 639/639 en verde (la suite entera pasó de ~39 s a ~36 s).

`npm run check` con Node 24.22.0, en verde: lint, formato, generación, typecheck, 43 archivos de test,
641 passed y 2 expected-fail (643 con los de tipos), y build. Antes de P-F21 eran 628 passed.

**Prueba independiente con P-F21 (Claude Code, 2026-10-21, Playwright en Chrome 146, `e9cc14d`)**: el
mismo flujo de arriba pasó 3 de 3 corridas, con un paso nuevo para el selector de zona. Con la zona
guardada `America/Buenos_Aires`, el grupo "Argentina" muestra las 12 zonas que lista Chrome (las 7
`America/Argentina/*` y `America/Buenos_Aires`, `America/Catamarca`, `America/Cordoba`, `America/Jujuy`
y `America/Mendoza`), y "Otras zonas" no incluye `America/Buenos_Aires`. Foto de celular: JPEG de
1 063 742 bytes, 1500×2000 y sin EXIF; PNG chico con el mismo SHA-256; otra empresa sin el logo
anterior. Celular real: sigue pendiente por H-12. Revisión: pendiente (Codex).
*(P-F22)* Los dos hallazgos de la revisión 2 del PR #43 (respuestas concurrentes que hacían
retroceder la caché de la empresa, y dos nombres para la misma zona en el selector) los resuelve
`ui.md` P-F22: DD-F33 e INV-F20 nuevas, DD-F27 revisada y S-F15.

**P-F22 implementada (2026-10-22)**: los cambios de código de la enmienda sobre F6, en
`feat/001-frontend-company-settings` (cabeza `bbcec96`, la que aplicó P-F22 a `ui.md` y a este archivo).
Commits: `847d08f` (cola de los cambios de la empresa: `TENANT_CHANGES_SCOPE` como `scope` de
`useUpdateTenant`, `useUploadLogo` y `useDeleteLogo`; `await cancelQueries` antes de `setQueryData` en los
dos `onSuccess` que escriben la caché; `CompanyChangeOrder.test.tsx` con 7 casos y el helper `gate()` movido
a `src/test/gate.ts`) y `71b2776` (`ARGENTINA_LEGACY_ZONES` pasa a mapa con los siete enlaces de `backward`;
`timeZoneGroups` oculta la zona de `Intl` que es la misma que la guardada). Sin dependencias nuevas; no se
tocó Go, el contrato ni `ui.md`. Los tests se escribieron primero y se vieron en rojo por la razón
correcta (el `PATCH` o el `PUT` salía con el otro retenido; la relectura vieja pisaba el `src`; aparecía
`America/Buenos_Aires` junto a la guardada). Los casos de la cola usan MSW en el borde HTTP: cada handler
confirma al **recibir** y responde con una foto de la fila, y un `gate()` retiene la respuesta. "No sale el
segundo request" se prueba dejando correr 60 ms con el primero retenido y mirando la lista de eventos del
servidor; ninguna aserción depende de la caché vacía (`gcTime: 0`): se lee el `src` con la pantalla montada.

Mutaciones de la cola (aplicadas, test en rojo, restauradas):

| Mutación | Casos que fallan |
|---|---|
| Quitar `scope` de `useUpdateTenant` | "holds the PATCH until the PUT answered", "still sends the PATCH when the PUT answers 413", "sends no PATCH when the PUT answers 401", "holds the PUT until the PATCH answered" y "holds the DELETE until the PATCH answered" (5 de 7) |
| Quitar `scope` de `useUploadLogo` | los mismos cuatro primeros (4 de 7); "holds the DELETE…" sigue en verde porque el `PATCH` y el `DELETE` aún comparten cola |
| Quitar `scope` de `useDeleteLogo` | "holds the DELETE until the PATCH answered" (1 de 7) |
| Dos `scope` distintos (`tenant-data` y `tenant-logo`) | 5 de 7: los de `PUT`/`PATCH` y el del `DELETE` |
| Quitar `cancelQueries` de `useUpdateTenant` | "does not let a read in flight overwrite the PATCH response" |
| Quitar `cancelQueries` de `useUploadLogo` | "does not let a read in flight overwrite the PUT response" |
| `cancelQueries` **después** de `setQueryData` | **Sobrevive, y es un mutante equivalente**: en `@tanstack/query-core` 5.104.3 `setQueryData` escribe con `manual: true` y el *reducer* guarda el estado nuevo como `#revertState` (`src/query.ts:974`; `build/modern/query.js:502`), así que el `revert: true` de una cancelación posterior restaura **esa** respuesta y no el estado de antes de la lectura: los dos órdenes dejan la respuesta en la caché. El código cancela antes de escribir, como pide DD-F33, que no depende de ese detalle. *(Mantenimiento de la documentación, 2026-10-22)* S-F15, DD-F33 e INV-F20 de `ui.md` ya dicen qué restaura cada orden y que ninguna prueba de comportamiento detecta esta mutación: para lo que queda en la caché y en pantalla es equivalente. Un test que espiara `cancelQueries` y `setQueryData` la detectaría, pero no se agrega porque fijaría una secuencia interna del `QueryClient` (DD-F33; convenciones de los tests del frontend, ADR-022) |

Mutaciones de las zonas (aplicadas, test en rojo, restauradas):

| Mutación | Casos que fallan |
|---|---|
| Anteponer la guardada sin filtrar la lista (lo de antes) | "puts the default of the backend first…", "puts a saved previous name first and hides…", "hides the previous name when the browser lists the current names" y el `it.each` de `CompanyPage` con `America/Argentina/Buenos_Aires` |
| Filtrar por nombre (`zone !== saved`) | los mismos cuatro |
| Traducir solo el lado de `saved` | "puts the default of the backend first…" y el `it.each` de `CompanyPage` |
| Traducir solo el lado de la lista | "puts a saved previous name first and hides…" (Rosario) y "hides the previous name when the browser lists the current names" |
| Quitar `America/Rosario` del mapa | "knows exactly the seven links…" y "puts a saved previous name first and hides…" |
| Quitar `America/Argentina/ComodRivadavia` del mapa | "knows exactly the seven links…" |
| Filtrar la equivalencia también cuando la guardada sí está en la lista | "hides nothing when the saved zone is listed" y los tres casos que ya cubrían la lista sin repetir (`groups the previous names…`, `does not repeat a zone…`, `groups the Argentine zones first…` de `CompanyPage`) |

El caso "zona guardada que `Intl` no lista → cambiar solo el teléfono → el `PATCH` es exactamente `{ phone }`"
ya pasaba antes del cambio (el valor del formulario siempre fue la zona guardada): queda como guarda de
INV-F15. Con dos toasts a la vez, sonner apila el primero y `toBeVisible()` falla; ese caso comprueba solo
que estén en el documento.

`npm run check` con Node 24.22.0, en verde: lint, formato, generación, typecheck, 44 archivos de test,
652 passed y 2 expected-fail (654 con los de tipos), y build. Antes de P-F22 eran 641 passed; la
suite entera tarda ~47 s y no se subió ningún timeout. Revisión: pendiente (Codex).

**Prueba independiente con P-F22 (Claude Code, 2026-10-22, Playwright en Chrome 146, `a4bad98`)**: el
flujo de arriba pasó 3 de 3 corridas, con dos pasos nuevos.
- **Cola:** se elige el PNG y se guarda un teléfono nuevo mientras sube. CDP retiene 1,5 s la
  respuesta del `PUT`, que el servidor ya confirmó: el caso de la revisión 2. Orden observado:
  `PUT` enviado, respuesta del `PUT`, `PATCH` enviado, respuesta del `PATCH`. Al salir a Ajustes y
  volver, dentro del `staleTime`, el teléfono es el nuevo y el logo tiene los bytes del PNG.
  - Mutación: sin el `scope` en `useUpdateTenant`, el `PATCH` sale antes de la respuesta del `PUT` y
    el paso falla.
- **Zona guardada que Chrome no lista:** se guarda `America/Argentina/Buenos_Aires` con un `PATCH`
  hecho desde la página. "Argentina" la muestra primera, no muestra `America/Buenos_Aires` y tiene 12
  opciones, como antes. Con la zona sin tocar, "Guardar cambios" sigue deshabilitado.

---

### Fase F7 — End-to-end, PWA, accesibilidad y performance (verificación)

**Estado T-F701 (2026-10-22)**: configuración Playwright, global setup estricto de CA/TLS y
servicios, helpers de accesibilidad/errores/email, fixtures sintéticos y job de CI implementados.
`npm run check`, `npx tsc --noEmit -p tsconfig.e2e.json` y generación de fixtures pasan. La
corrida E2E local pasó el global setup (compose y HTTPS con CA) pero Chromium no pudo iniciar
por `MachPortRendezvousServer … Permission denied (1100)` del sandbox macOS; S-12 queda pendiente,
sin fallback `ignoreHTTPSErrors`. La validación del job de CI queda para su ejecución en GitHub.

**Estado T-F702 (2026-10-22)**: agregado `web/e2e/critical-flows.spec.ts` con los flujos de
registro, sesión, verificación, invitaciones, permisos, recuperación y bloqueo; el helper de correo
filtra por destinatario. `npm run check`, `npx tsc --noEmit -p tsconfig.e2e.json` y `git diff --check`
pasan. La corrida E2E local no pudo evaluar los pasos: Chromium se detuvo al arrancar con
`MachPortRendezvousServer … Permission denied (1100)` del sandbox macOS; el workflow Chromium de CI
queda pendiente. WebKit aborta en este host (`Abort trap: 6`). El dispatch autorizado de
`ci.yml` (`browser=chromium`) respondió HTTP 422: GitHub no pudo parsear `.github/workflows/ci.yml`
porque `matrix.browser` no se reconoce en el `if` del job `e2e` (línea 100). No se evaluaron las
interacciones E2E en Chromium ni WebKit. Corregí el selector de navegador en el workflow para
construir una matriz dinámica desde el input manual (Chromium o WebKit), con Chromium solamente
para PR/push (`a5de9b8`). El segundo dispatch devolvió el mismo 422 con la expresión anterior:
GitHub valida `workflow_dispatch` desde el archivo de la rama por defecto, donde T-F701 aún no está
integrada. La corrida Chromium queda pendiente de que el flujo de la rama esté disponible para un
evento que evalúe esa versión; no se abrió PR ni se hizo merge.

**Actualización CI 2026-10-22**: GitHub rechazó los pushes con un error de archivo workflow antes
de crear jobs porque `jobs.e2e.if` usaba el contexto `matrix.browser`, no disponible en esa
condición. Eliminé el `if` inválido; la matriz dinámica conserva Chromium para push/PR y el
navegador seleccionado para `workflow_dispatch`. YAML, selección local de la matriz y
`git diff --check` pasan. Commit `3b349dafb835bd8381be89163e729c085c69a179`
(`fix(ci): remove invalid matrix job condition`) enviado. No se generó un run de esa revisión:
`ci.yml` limita `push` a `main`, y todavía no hay PR; el primer run de la corrección será al abrir
el PR. El check E2E requerido se llama `Playwright (chromium)`; no se cambió el ruleset.

**Actualización 2026-10-23 (T-F701 / S-12)**: el PR #45 se mergeó en `7dc66c4` (cabeza `29bbb1d`)
con los 6 checks verdes, incluido `Playwright (chromium)` (job `e2e` de `.github/workflows/ci.yml`,
cuyo nombre es `Playwright (${{ matrix.browser }})`). El dispatch de WebKit `39982289641` pasó en el
intento 2 (el primero falló por un espejo apt lento). **S-12 validado**: Chromium y WebKit abren
`https://localhost:8443` con la CA de mkcert instalada en el runner, **sin** el respaldo
`ignoreHTTPSErrors` (`playwright.config.ts` lo deja en `false`).

**Actualización 2026-10-23 (T-F702)**: los flujos críticos pasan en Chromium en el PR #45 y en
WebKit en el dispatch `39982289641`, con los tres cierres de T-F707 (reabrir el enlace de reset, CSP
con Zod `jitless` y errores de consola) y la relectura de `/me` (DD-F34). Ya no queda el bloqueo del
sandbox macOS de las entradas del 2026-10-22.

**Objetivo**: los flujos críticos funcionan de punta a punta sobre el binario real servido por
HTTPS local; la PWA, la CSP, la cookie de sesión real, la preparación del logo y la accesibilidad
están verificadas; los objetivos de performance están medidos. Esta fase **verifica y cierra
huecos**: cada pantalla ya llegó con sus estados y su accesibilidad.

**Prueba independiente**: `npm run e2e` en verde en CI (Chromium, contra `https://localhost:8443`
con la CA de mkcert del runner); corrida en WebKit reportada; reporte con tamaños de bundle,
métricas de Lighthouse y el resultado del supuesto S-12.

**T-F701 — Playwright y job de E2E** · ADR-022, DD-24, plan §10.5.1, S-12
- `playwright.config.ts`: Chromium en cada PR; WebKit en la corrida previa a liberar;
  `use.baseURL = 'https://localhost:8443'`; **sin** `ignoreHTTPSErrors` (ver respaldo abajo).
- *Global setup*: verifica, con Node y `NODE_EXTRA_CA_CERTS`, que `https://localhost:8443/healthz`
  responde `200` **sin** error de certificado y que `docker compose` está arriba; si falla, un
  mensaje que remite a `make dev-certs`, `mkcert -install` y la tabla de diagnóstico de `ui.md`
  §21.3.
- Helpers: leer emails y extraer el enlace desde la API HTTP de Mailpit (los enlaces apuntan a
  `https://localhost:8443/…`, porque `APP_BASE_URL` es ese origen); axe (`@axe-core/playwright`,
  reglas WCAG 2.x AA); captura de eventos `securitypolicyviolation` y errores de consola.
- **Job de E2E en CI** (receta de plan §10.5.1): instalar mkcert de una versión fijada con checksum
  verificado y `certutil`; `mkcert -install`; `make dev-certs`; `docker compose up`;
  `crm migrate up`; `crm serve` con `HTTP_ADDR=:8443`, `TLS_CERT_FILE`, `TLS_KEY_FILE` y
  `APP_BASE_URL=https://localhost:8443` (el binario viene del artefacto de T-F009);
  `NODE_EXTRA_CA_CERTS` para el proceso de Playwright. La CA se crea en el runner y muere con él;
  nunca se sube como artefacto.
- **Supuesto S-12** (se valida en la primera corrida): Chromium y WebKit de Playwright abren
  `https://localhost:8443` sin error de certificado. Si alguno falla: respaldo
  `ignoreHTTPSErrors: true` **solo para ese navegador** y **solo si** T-F703 muestra que el
  service worker se registra igual; si no, frenar y volver al arquitecto. El resultado va al
  reporte de la fase.
- Fixtures de imágenes en `web/e2e/fixtures/` generadas para la prueba (sin fotos reales de
  personas ni lugares): JPEG 4000×3000 de ~5 MB con EXIF de orientación 6 y coordenadas GPS
  ficticias; PNG 3000×3000 con zonas transparentes; PNG 800×400 < 1 MB; PNG ≤ 2000 px de entre
  1 900 000 y 2 097 152 bytes; SVG; GIF.

**T-F702 [T] — Flujos críticos** · SC-001, US-1..US-4, NFR-F01, NFR-F06, NFR-F10, P-5, INV-23 (plan)
- **Red**:

  | Flujo | Resultado observable |
  |---|---|
  | Registro → panel → cerrar sesión → ingresar → panel | cada paso visible; registro completo < 10 s automatizado (SC-001) |
  | Tras el registro, las cookies del contexto (`context.cookies()`) | `__Host-crm_session` con `secure: true`, `httpOnly: true`, `sameSite: 'Lax'`, `path: '/'` y dominio `localhost` sin punto inicial (es la cookie real, H-10) |
  | Registro con un email existente → "Recuperar contraseña" → enviar | "Revisá tu email"; llega el email |
  | Admin invita → enlace de Mailpit → invitado acepta → panel de Operador → `/settings/users` | "Sin permiso" |
  | Admin reinvita a un invitado con otro rol → el invitado acepta | entra con el rol nuevo |
  | Olvidé mi contraseña → enlace → contraseña nueva → ingresar; reabrir el enlace | éxito; "Este enlace ya no sirve." |
  | Admin desactiva al operador (otro contexto de navegador) → el operador, en el panel y sin recargar, navega a `/settings/users` (navegación del cliente; DD-F34) | login con "Tu sesión se cerró. Ingresá de nuevo para seguir." y URL `/login?next=%2Fsettings%2Fusers&reason=session_expired`; después de la desactivación sale un `GET /me` y responde `401` |
  | 5 contraseñas incorrectas → 6.º intento | estado Bloqueado con la hora |
  | En cada pantalla visitada | axe sin violaciones *serious*/*critical*; a 320 px de ancho, `scrollWidth ≤ innerWidth`; 0 violaciones de CSP; 0 errores de consola |
  | Cabeceras de `/` en el binario local | CSP de §10.7 presente; `Strict-Transport-Security` **ausente** (modo local, DD-24) |
  | Registro → Usuarios ("Confirmá tu email para invitar a tu equipo.", "+ Invitar" deshabilitado) → enlace de confirmación de Mailpit en otra pestaña → volver a la primera | "+ Invitar" habilitado sin recargar; invitar → "Invitación enviada" (DD-46, DD-F28) |
  | Registro sin confirmar el email → Olvidé mi contraseña → enlace → contraseña nueva → ingresar | panel **sin** el aviso "Confirmá tu email" (el reset confirmó el email, DD-46) |
- Desde la Fase 10 del backend, el Administrador de los flujos de invitación confirma su email
  (Mailpit) antes de invitar (DD-46).
- **Green**: todos los flujos pasan en Chromium; WebKit reportado.

**T-F703 [T] — PWA y service worker** · ADR-020, INV-F09, NFR-F09, NFR-F11
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `manifest.webmanifest` | campos de `ui.md` §20 (`name` "CRM"); los íconos responden `200` |
  | Tras cargar `/` en el binario | SW activo con `scope` `/` |
  | Contexto sin conexión → navegar a `/settings` | se ve "Sin conexión. Para usar la app necesitás internet." |
  | Cache Storage | solo `crm-offline-v1` con `offline.html`; ninguna URL `/api/` ni `/assets/` |
  | Sin conexión, `fetch('/api/v1/me')` desde la página | falla (el SW no lo sirve) |
  | Después de cerrar sesión | `localStorage` e IndexedDB sin datos; `sessionStorage` solo con marcas de UI que no dependen de la sesión (p. ej. `crm.preloadReloaded`): sin `crm.verifyBanner.dismissed` y sin ninguna clave ni valor que contenga el email de la sesión (*(P-F20)* NFR-F09, INV-F03) |
  | Solo si se aplicó el respaldo de S-12 (`ignoreHTTPSErrors`) en algún navegador | en ese navegador el SW también queda activo; si no, el respaldo no es válido y se vuelve al arquitecto |
- **Green**: pasa la tabla.

**T-F704 — Performance** · NFR-F03, NFR-F04, NFR-F05
- Reportar los tamaños gzip de `vite build` por chunk frente al presupuesto de NFR-F05 y
  Lighthouse *mobile* sobre el binario en `https://localhost:8443` en `/login` y `/` (LCP, CLS; INP
  en un Android de gama media a mano, con el origen de H-12). **Si un objetivo no se cumple, frenar
  y volver al arquitecto** con los números.
- **Herramienta** *(revisión del PR #45, P-F24 (3))*: Lighthouse 13.5.0, la última estable al
  2026-10-22 (pide Node ≥ 22.19; el proyecto usa Node 24.22.0), como `devDependency` con versión
  exacta (`"lighthouse": "13.5.0"`). Corre solo en CI y no llega a `web/dist` (ADR-027 §2). No es una
  excepción a la regla de versiones, así que no va en la tabla de las convenciones. Si se sube, se
  vuelve a medir NFR-F03 y NFR-F04 con la versión nueva en lugar de comparar con cifras de otra
  versión.
- **Estado 2026-10-22 (bundle dentro del presupuesto; métricas Lighthouse pendientes)**: con la
  alternativa aprobada de separar las páginas públicas de carga diferida y los esquemas por
  formulario, `vite build --manifest` mide el cierre de `/login` en 188,43 KB gzip (≤ 200 KB), el
  recorrido acumulado login → AppShell → Dashboard en 223,67 KB (≤ 250 KB), y el chunk compartido
  `schemas` en 37,42 KB (≤ 40 KB). La primera implementación cumple los tres presupuestos sin
  migrar Zod, React Hook Form ni zodResolver. Lighthouse no se repitió: la ejecución anterior no
  pudo iniciar Chrome 146 en macOS (`Permission denied (1100)` de Crashpad), por lo que LCP/CLS no
  están medidos; INP Android sigue pendiente.
- **Estado 2026-10-22 (LCP de `/login` fuera del objetivo; diagnóstico pendiente)**: Lighthouse
  13.5.0 *mobile* simulado en CI da en `/login` 2621, 2654 y 2674 ms (objetivo ≤ 2500), con CLS 0;
  en `/`, 2076 ms. El nodo LCP es el `<h1>` "Ingresá a tu cuenta"; FCP ~2130 ms, TTFB ~42 ms y
  *render delay* 431–544 ms. **NFR-F03 no cambia** y todavía no se elige ninguna optimización: la
  tarea se frena acá y vuelve al arquitecto con la evidencia de abajo. Hipótesis a confirmar o
  descartar: una cascada documento → bundle principal → chunk lazy de `/login` y sus dependencias.
- **Estado 2026-10-22 (NFR-F03 cumplido; aprobado por el usuario el 2026-10-22)**: con la evidencia
  de abajo (dispatch WebKit `39882672512` sobre `2295215`, 5 corridas *simulate* por ruta,
  intercaladas), `/login` da 2042, 2044, 2048, 2068 y 2953 ms (mediana 2048, **p75 2068**) y `/`, 1903,
  2197, 2202, 2203 y 2236 ms (mediana 2202, **p75 2203**), con CLS 0. La cascada hacia el chunk de
  `LoginPage` existe, pero no explica el desvío: el 2654 anterior venía de que `/login` se medía
  primero, con el runner frío
  (`benchmarkIndex` 1759 y `bootup-time` 1482 ms, contra 2424 y 416 ms en `/`, 13 s después). En
  esta corrida pasa lo mismo: la primera de `/login` (1794, 1201 ms) da 2953 y las otras cuatro
  (~2400, ~310 ms) dan ~2045. El JS crudo antes del LCP es casi el mismo (347 KB en un chunk, contra
  246 + 114 KB en paralelo). Lantern multiplica por 4 la CPU observada, así que el frío del runner
  pesa más que el código. En caliente, `/login` es más rápido que `/` (pregunta 5). Con el OK del
  usuario, el colector hace primero una corrida *simulate* de calentamiento por ruta, que guarda
  como evidencia pero excluye de la estadística (`discardedWarmup` en `statistics.json`). No se
  aplicó ninguna optimización. INP en un Android real sigue pendiente (H-12).
- **Evidencia a capturar**: misma revisión del binario, mismo runner y el mismo método de medición
  (`--preset=perf --form-factor=mobile --throttling-method=simulate`).
  1. Cinco corridas por ruta (`/login` y `/`), con `--output=json --output=html --save-assets`
     (confirmar el nombre del flag con `lighthouse --help` de 13.5.0). Cada corrida deja el LHR (JSON
     y HTML), el trace y el devtools log, y todo sube como artefacto (hoy el job sube solo el JSON).
  2. Datos del LHR de cada corrida:
     - `largest-contentful-paint` y `first-contentful-paint`.
     - `metrics`, con los valores observados además de los simulados.
     - `lcp-phases-insight`, `network-dependency-tree-insight` y `render-blocking-insight`.
     - `network-requests` (inicio, fin, bytes transferidos y descomprimidos, prioridad y tipo).
     - `bootup-time` y `mainthread-work-breakdown`.
     - `screenshot-thumbnails` y `final-screenshot` (filmstrip).
     - `environment.benchmarkIndex`.
  3. El `manifest.json` de `vite build --manifest` de la misma revisión, para saber qué chunk es cada
     request y qué cuelga del de `LoginPage`.
  4. El trace abierto en el panel Performance de Chrome DevTools: captura de las pistas de red y del
     hilo principal entre el FCP y el LCP, con el nombre de las tareas largas.
  5. Una corrida de diagnóstico por ruta con `--throttling-method=devtools`, solo para comparar con
     la simulación. No reemplaza la medición de NFR-F03.
- **Preguntas que la evidencia tiene que responder**:
  1. ¿Qué requests están antes del LCP de `/login`, en qué orden y en qué profundidad de cadena?
     ¿El chunk de `LoginPage` y sus dependencias se descubren recién cuando terminó de ejecutarse el
     bundle principal? ¿Cuántos KB gzip viajan antes del LCP?
  2. ¿Qué se pinta en el FCP si el `<h1>` llega ~500 ms después? ¿Qué muestra cada cuadro del
     filmstrip entre los dos?
  3. ¿Qué ocupa el hilo principal durante el *render delay*: qué script se evalúa, el render de
     React, tareas largas de qué archivo?
  4. ¿El pintado del `<h1>` espera algo que no sea JS: `GET /me` (`PublicOnly` no debería esperarlo,
     `ui.md` §6.4), el service worker, el manifest, los íconos o el CSS?
  5. ¿Por qué `/` (2076 ms) es más rápido que `/login`, si termina en el mismo `<h1>` y descarga más
     JS? ¿Cuál es su nodo LCP y cuándo se pinta?
  6. ¿Cuánto se separan el LCP simulado y el observado? ¿Cuánto varía el `benchmarkIndex` entre
     corridas?
  7. Con las cinco corridas por ruta, ¿cuál es la mediana y cuál el p75, que es la métrica de
     NFR-F03?

**T-F705 — Verificación manual de accesibilidad** · NFR-F06, NFR-F07, NFR-F08, INV-F19, `ui.md` §18, P-F20
- Checklist: todos los flujos solo con teclado; TalkBack (Chrome Android) y VoiceOver (Safari
  iOS) en registro, ingresar, usuarios y datos de la empresa (incluida la subida del logo y el
  anuncio "Preparando la imagen…"), con el origen HTTPS de H-12 (si no hay, VoiceOver de macOS y
  NVDA en escritorio, y el celular queda pendiente); zoom al 200 %; `prefers-reduced-motion`;
  contraste de cada par de tokens de §19.1 con una herramienta; objetivos táctiles ≥ 44 px; foco
  nunca tapado por la barra inferior. Resultado en el reporte de la fase, con cada hallazgo y su
  corrección.
- *(P-F20)* **Anuncios sin mover el foco (INV-F19)**, con NVDA (Firefox o Chrome en Windows)
  **además** de VoiceOver: VoiceOver anuncia igual las regiones que nacen con texto, así que solo
  NVDA muestra el defecto. Criterio de aceptación: con el foco quieto, cada mensaje se lee una vez,
  completo (título y descripción juntos), sin tocar nada más. (1) C-01: "Listo, te lo
  reenviamos…", "Si todavía no lo confirmaste…" y dos `429` seguidos (los dos se leen); (2) S-05:
  el éxito de confirmar y los dos resultados del reenvío; (3) C-02: "Sin conexión. Revisá tu
  internet." al cortar la red; (4) el aviso W y "Preparando la imagen…"; (5) un error `role="alert"`
  insertado (p. ej. `401 invalid_credentials` en Ingresar), para confirmar la excepción de
  INV-F19. Si uno no se lee, va a T-F707 con su test de regresión; si falla (5), los errores
  también pasan a una `LiveRegion`. Sin Windows con NVDA, el reporte dice "INV-F19 no verificada en
  NVDA" y la garantía queda en los tests estructurales.

**Estado T-F705 2026-10-22 (parcial; navegación de navegador y tecnología asistiva pendiente)**:
`PATH=/private/tmp/node-v24.22.0-darwin-x64/bin:$PATH npm run check` pasó (lint, formato,
generación, typecheck, 44 archivos Vitest: 652 pasaron, 2 expected-fail; build). La inspección
estática confirmó `prefers-reduced-motion`, viewport sin `maximum-scale`, `scroll-padding-bottom`
y reserva inferior de la app shell. La revisión con fórmula WCAG 2.x de luminancia relativa de
los valores hex de `globals.css` pasó todos los pares de §19.1: foreground/background 17,06:1;
card y popover foreground/fondo 17,85:1; primary y primary-foreground/primary 5,17:1;
secondary-foreground/secondary 16,30:1; muted-foreground/background 7,24:1;
accent-foreground/accent 8,01:1; destructive/blanco 4,83:1; input/blanco 4,76:1;
ring/blanco 5,17:1 y ring/background 4,94:1; success/blanco 5,48:1; warning/warning-muted
6,84:1. `border` es decorativo según §19.1. Se halló el botón de icono de acciones de usuario
de 36×44 CSS px (`size-9` más el mínimo global de alto); se corrigió a 44×44 (`size-11`) y se
añadió una aserción E2E de ancho/alto mínimo en el flujo de gestión de usuarios (regresión
T-F707). No pudo ejecutarse el navegador: con `PLAYWRIGHT_BROWSERS_PATH=/private/tmp/crm-f7-browsers`
y `NODE_EXTRA_CA_CERTS` de mkcert, Chromium abortó antes de navegar con
`MachPortRendezvousServer… Permission denied (1100)`. CUA informó sin apps ni browsers y `iab`
no estuvo disponible. Por eso teclado en flujos completos, zoom 200 %, reduced-motion visual,
tamaño/espaciado real de todos los targets y foco frente a la barra inferior siguen sin
evaluación visual; la evidencia CSS no los da por aprobados. TalkBack/Chrome Android, VoiceOver/
Safari iOS, VoiceOver macOS, NVDA/Windows, INP Android y H-12 en teléfono real quedan pendientes.
Para INV-F19: correr en NVDA/Firefox o Chrome y mantener el foco quieto mientras se prueban C-01,
S-05, C-02, aviso W/“Preparando la imagen…” y un `401 invalid_credentials`; cada anuncio debe
leerse completo una vez. En Android/iOS repetir registro, ingresar, usuarios y empresa/logo por
HTTPS de H-12; comprobar zoom 200 %, reduced-motion, targets de 44×44 separados ≥8 px y que el
foco no quede bajo la barra inferior. No se declara la checklist manual en verde.

**Estado T-F705 2026-10-23 (parcial; sin corrección de hallazgos por decisión del usuario)**: esta
máquina sí corre Playwright (Chromium y WebKit). Se armó una exploración fuera del repo
(`/private/tmp/crm-a11y-explore`, contra el binario real por HTTPS) y se inspeccionaron en
**Chromium** 81 combinaciones de pantalla y ancho (375, 320 y 640 px como equivalente de zoom 200 %),
incluidos menú de acciones, diálogos de desactivar, de quitar logo y de cambios sin guardar, con
capturas y `results.json` en `/private/tmp/crm-a11y-evidence/chromium/`. Resultado: **sin scroll
horizontal ni texto recortado** en ninguna pantalla, salvo el menú de acciones (hallazgo 3); el
resto de los hallazgos son de objetivos táctiles. WebKit no se exploró. El usuario decidió el
2026-10-23 cerrar F7 sin corregir hallazgos visuales ni de layout, porque hace las pruebas manuales
y la interfaz se rediseña al final; por eso no hay T-F707 de accesibilidad y ningún hallazgo tiene
test de regresión todavía. Hallazgos (todos en 375 px, Chromium):
1. `+ Invitar` (Usuarios) e `Invitar` (estado vacío) y `Cancelar` (Invitar usuario) son enlaces con
   aspecto de botón de 36 px de alto: la regla global de 44 px alcanza a `button` y `nav a`, no a
   `a[data-slot="button"]`. Arreglo previsto: sumar ese selector a la regla (NFR-F07, `size.touch`).
2. Los radios de rol, rubro y moneda se dibujan como píldoras de 16×44 en lugar de círculos, porque la
   misma regla de 44 px alcanza a `button[role="radio"]`; el objetivo real es la tarjeta `<label>`
   (≥ 44 px, ancho completo). Arreglo previsto: excluir `[role="radio"]` de la regla. Es una decisión
   visual: confirmar con el arquitecto.
3. El menú de acciones de un usuario con acción deshabilitada ("Tiene que quedar al menos un
   administrador activo") mide 462 px y sale del viewport de 375 y 320 px, con el texto cortado
   (1.4.10). Arreglo previsto: limitar el ancho a `--radix-dropdown-menu-content-available-width` y
   dejar que el motivo salte de línea.
4. Enlaces que no usan el patrón `inline-flex min-h-11 items-center` de las demás pantallas y miden
   17–18 px de alto: "Ir al inicio" (S-12 y pantalla de error de render), "Volver al inicio"
   (sin permiso y error al comprobar el acceso), y "Registrá tu empresa" / "Ingresá" (enlaces dentro
   de la frase de Ingresar y Registro).
5. **Para el arquitecto (diseño)**: NFR-F07 pide objetivos "separados ≥ 8 px", pero §13.8 dibuja las
   filas de Ajustes ("Datos de la empresa", "Usuarios") pegadas (0 px), igual que los ítems de los
   menús; todas miden ≥ 44 px. O se relaja NFR-F07 para listas agrupadas (WCAG 2.5.8 pide 24 px, no
   separación, si el objetivo es ≥ 24), o se separan las filas.
Las mediciones de separación entre controles tuvieron ruido (la barra inferior fija contra contenido
fuera de vista; ya corregido en el script, sin repetir la corrida). **Sin verificar** (el
script de teclado se detuvo en el registro por un error del propio script y no se repitió):
teclado de punta a punta (registro, ingresar, cerrar sesión, usuarios, datos de la empresa con
logo y "Quitar", recuperar contraseña), `prefers-reduced-motion`, foco frente a la barra inferior,
y toda la exploración en WebKit. **Siguen pendientes manuales**: VoiceOver macOS/iOS, TalkBack,
NVDA/Windows (INV-F19), INP en Android y H-12. No se declara la checklist en verde.

**Estado T-F705 2026-12-04 (hallazgos corregidos por la spec 002)**: los hallazgos 1, 2 y 3 se
corrigieron en los componentes compartidos con T-002-F103 de 002 (#77, `d43740c`; P-F2, DD-F13 de
`specs/002-configuracion/ui.md`): los enlaces con aspecto de botón miden 44 px, los radios conservan el
círculo y el objetivo es la tarjeta `<label>`, y el menú de acciones se limita al ancho disponible y su
texto salta de línea. El hallazgo 5 se resolvió en las filas de Ajustes con P-F3 (DD-F12 de 002, aprobada):
`SettingsLinkList` las separa ≥ 8 px. Los ítems de los menús de acciones siguen pegados, porque P-F3
decidió dejar los menús como están. Los fijan las filas de geometría de T-002-F103
(`web/e2e/touchTargets.ts`) y el E2E de T-002-F602 (`configuration-accessibility.spec.ts`), a 320 y
375 px. **El hallazgo 4 sigue abierto** ("Ir al inicio", "Volver al inicio" y los enlaces dentro de
frases, de 17–18 px), para el rediseño. Los pendientes manuales de arriba no cambian.

**T-F706 [T] — Preparación del logo en navegadores reales** · DD-F20, DD-F21, DD-F22, INV-F13, NFR-F13, S-F7, S-F9, `ui.md` §13.11.1
- **Red** (Playwright, Chromium y WebKit; cada caso sube por la UI y después descarga
  `/api/v1/tenant/logo` desde la página para inspeccionar lo que guardó el servidor):

  | Fixture | Esperado |
  |---|---|
  | JPEG 4000×3000, ~5 MB, EXIF orientación 6 y GPS | se sube; el logo guardado es JPEG ≤ 2 097 152 bytes (`LOGO_TARGET_MAX_BYTES`), **vertical** (alto > ancho: se aplicó la orientación), lado mayor ≤ 2000, **sin** segmento `APP1`/`Exif` (sin GPS); *(P-F25)* antes del primer `SOS`, sus únicos `APPn` son `APP0` (`JFIF`), `APP2` (`ICC_PROFILE`) y `APP14` (`Adobe`), sin `COM`, y el archivo entero no contiene los bytes `Exif\0\0` ni `http://ns.adobe.com/xap/1.0/` (búsqueda de bytes, sin parsear: S-F17); la anotación lista los segmentos encontrados; tiempo de preparación reportado (NFR-F13) |
  | PNG 3000×3000 con transparencia | se sube como PNG ≤ 2000 px y ≤ 2 097 152 bytes; el píxel de una esquina transparente tiene alfa 0 (se lee dibujando el logo guardado en un canvas de la página) |
  | PNG 800×400 < 1 MB | los bytes guardados son **idénticos** a los del archivo |
  | PNG ≤ 2000 px de entre 1 900 000 y 2 097 152 bytes | los bytes guardados son **idénticos** (sin margen: DD-F22) |
  | SVG / GIF | mensaje de §13.11.1; ningún `PUT` en la red |
- **Green**: pasa en Chromium y WebKit *(P-F25: también en WebKit de macOS, a mano antes de liberar y
  reportado, porque el CI corre WebKit de Linux, cuyo codificador no agrega metadatos)*; si S-F7
  falla en algún navegador (foto horizontal), frenar
  y volver al arquitecto con el resultado (respaldo previsto: leer la orientación del EXIF y rotar
  en el canvas).

**Estado T-F706 2026-10-22 (spec listo; ejecución conductual bloqueada por sandbox macOS)**:
`web/e2e/logo-preparation.spec.ts` cubre los cinco grupos de casos de la tabla mediante
filechooser real y la descarga del logo guardado desde la página; no retiene ni rehace el PUT.
`npm run check` y `tsc --noEmit -p tsconfig.e2e.json` pasan. Playwright no llegó a abrir una
página en Chromium (`MachPortRendezvousServer… Permission denied (1100)`) ni WebKit (`Abort trap:
6`). No se obtuvo evidencia Red/Green, byte-identidad en runtime, resultado de S-F7 ni tiempo
NFR-F13; ejecutar ambos proyectos en el runner Linux/PR.

**Actualización T-F706 2026-10-23**: en verde en Chromium (`Playwright (chromium)` del PR #45) y en
WebKit (dispatch `39982289641`, intento 2) sobre la cabeza `29bbb1d`. En WebKit de macOS hubo una
corrida manual correcta después de P-F25 (sin el `APP1`/`Exif` del codificador de Apple).

**T-F707 — Correcciones** que surjan de T-F702..T-F706, cada una con su test de regresión.

**Estado T-F707 2026-10-22 (test estabilizado; CI del PR #45 pendiente)**:
`session.test.tsx` precarga las rutas lazy en `beforeAll` y verifica el reenvío mediante la banda
real de AppShell, evitando duplicar el botón con un harness paralelo. MSW empieza con la sesión
no verificada y cambia a verificada al responder el POST; así la lectura posterior al reenvío cubre
el resultado confirmado sin que una lectura inicial reemplace la pantalla antes del clic. Una
corrida dirigida pasó; cinco corridas dirigidas simultáneas pasaron (5/5); `npm run check` pasó
(44 archivos Vitest, 652 pasaron, 2 expected-fail, typecheck y build). Esperar el check del PR #45
para evidencia CI.

**T-F707 — Relectura de `/me` al entrar sin permiso** · DD-F34, INV-F21, P-F23, DD-41, DD-44, `ui.md` §6.4.1, §12.4, §14.5. Corrige el hallazgo de T-F702: un Operador desactivado con la sesión abierta veía "Sin permiso" en lugar del aviso de sesión cerrada.
- **Red**: `web/src/app/guards/routeGuards.test.tsx`, archivo nuevo junto al guard. Es una prueba de
  integración con `renderApp`, las rutas reales de `appRoutes` y MSW en el borde HTTP. **No** se
  sustituyen `useSession`, `useCan` ni el guard. `GET /me` usa un `vi.fn` para contar requests y
  `gate()` para retener la respuesta. Como `session.test.tsx`, precarga los chunks lazy en
  `beforeAll` (auth, users, tenant, dashboard, AppShell), para que la carga de un chunk no se cruce
  con la respuesta retenida. Salvo que la fila diga otra cosa, se arranca en `/` con una sesión de
  Operador en caché y se entra con `router.navigate(...)`: es la navegación del cliente que hace el
  E2E.

  | Caso | Resultado observable |
  |---|---|
  | `/me` responde `401 unauthenticated`; navegar a `/settings/users` | login con "Tu sesión se cerró. Ingresá de nuevo para seguir."; URL `/login?next=%2Fsettings%2Fusers&reason=session_expired`; ningún `GET /users`; "No tenés acceso a esta sección" no aparece |
  | Lo mismo, con `/me` retenido | `status` "Comprobando tu acceso" con `aria-busy="true"`; no están "No tenés acceso a esta sección" ni el `<h1>` "Usuarios"; al soltar `/me`, lo de la fila anterior |
  | `/me` responde `200` sin `settings.manage` | "No tenés acceso a esta sección" con el foco en su `<h1>`; `document.title` "No tenés acceso a esta sección · Empresa de prueba"; exactamente **un** `GET /me` desde la navegación |
  | `/me` responde `200` con `settings.manage` (rol ascendido) | el `<h1>` "Usuarios"; "No tenés acceso a esta sección" nunca estuvo en el DOM |
  | `/me` responde `503`, o falla la red (el cliente de test usa `retry: false`) | `<h1>` "No pudimos comprobar tu acceso"; "El servicio no está disponible en este momento." o "No hay conexión.", según `messageForError(error, 'generic')`; "Reintentar"; enlace "Volver al inicio" con `href="/"`; no aparece "No tenés acceso…" |
  | Desde ese error, "Reintentar" (clic, y en otra corrida Tab + Enter) con `/me` → `200` sin el permiso | primero el indicador, después "No tenés acceso a esta sección" con el foco en su `<h1>`; un `GET /me` más |
  | Con "Sin permiso" a la vista, un re-render por otra causa (`setQueryData(['tenant'])` con otro nombre) | ningún `GET /me` más |
  | Desde "Sin permiso" en `/settings/users`, navegar a `/settings/company` y volver | un `GET /me` por cada entrada (2 más); "Sin permiso" en las dos |
  | Un `GET /me` en curso al navegar (lanzado con `invalidateQueries(['session'])` y retenido) | un solo `GET /me` en total; al soltarlo, ese resultado decide |
  | `renderApp(..., { strictMode: true })` y navegar | un solo `GET /me` para la entrada |
  | Sin conexión (`onlineManager.setOnline(false)`) al navegar | el indicador y ningún `GET /me`; al volver la conexión sale uno y decide |
  | Administrador (permiso concedido) en el panel, dentro del `staleTime`, navega a `/settings/users` | la pantalla, sin ningún `GET /me` |
- **Tests existentes**: no se tocan y tienen que seguir en verde, salvo esta excepción aprobada por el usuario el 2026-10-22: únicamente en `web/src/app/shell.test.tsx`, el escenario `moves focus to the heading when navigating between routes that reuse the same heading node` cambia la navegación de `/settings/users` → `/settings/company` a `/missing-page-a` → `/missing-page-b`; conserva todas sus aserciones. La excepción se limita a ese test y a ese escenario; el resto de los tests existentes no se toca.
  - `session.test.tsx`: en "does not mount an unauthorized page or request its data", "Sin permiso"
    llega ahora después de una relectura. En "refreshes permissions after forbidden" llega sin
    relectura, porque el permiso se pierde sin una entrada nueva. Los dos esperan con `findBy`.
  - `UsersPage.test.tsx`: el caso de cambiarse a uno mismo a Operador mantiene
    `expect(me).toHaveBeenCalledOnce()`, que pasa a ser la guarda de "sin entrada nueva no hay
    relectura" (INV-F21).
  - El test inestable conocido de `session.test.tsx` (el reenvío con la sesión ya confirmada) siembra
    un Administrador: entra con el permiso concedido y no suma ningún `GET /me`. Los casos nuevos van
    en un archivo propio para no agregarle tiempo ni requests a `session.test.tsx`.
- **Mutaciones**: se aplica cada una, algún caso tiene que fallar, y se restaura.
  1. El guard decide solo con `useCan`: falla la primera fila y la del rol ascendido.
  2. `refetch()` sin `cancelRefetch: false`: falla la del `GET /me` en curso.
  3. Relectura en cada render: falla la del re-render.
  4. Relectura también cuando el permiso se pierde sin entrada nueva: falla `UsersPage.test.tsx`.
  5. El error muestra "Sin permiso": falla la del `503`.
- **Green**: pasan la tabla, los tests existentes sin cambios y la fila de la desactivación de
  T-F702 en Chromium (WebKit, reportado).
- **Refactor**: revisar que:
  - el indicador comparta con `SessionLoader` solo el spinner, no el `<main>`;
  - `usePermissionCheck` guarde solo la entrada comprobada y el error de su relectura, nunca la sesión
    ni el permiso (INV-F01);
  - los nombres vayan por funcionalidad, con la trazabilidad en comentarios.

**T-F707 — Correcciones del cierre de T-F702 (2026-10-22)**. Con la relectura de `/me` en verde, la
corrida de T-F702 llegó más lejos y mostró tres desvíos. Ninguno cambia el diseño ni relaja una
aceptación; el test de regresión de cada uno es la propia fila de T-F702.
- **Reabrir el enlace de reset** (S-04, `ui.md`: "no hay vista previa: el token se valida al
  enviar"). El E2E esperaba "Este enlace ya no sirve." apenas abría el enlace usado, pero la pantalla
  lo dice recién al enviar. Ahora el paso envía una contraseña y exige `400 token_invalid` (solo el
  status y un código permitido, como el registro duplicado) antes del mensaje. Suma un `POST` al cupo
  de reset (3 de 5 por IP).
- **CSP y Zod** (NFR-F10, ADR-019). Zod 4 prueba `new Function` para decidir si compila los
  parsers; con `script-src 'self'` el navegador reporta esa prueba como violación aunque Zod atrape
  el error (8 en la corrida local). `web/src/lib/zodConfig.ts` activa `jitless`, y `main.tsx` lo
  importa antes que cualquier schema. Mutación: sin ese import, la fila "0 violaciones de CSP" falla.
- **Errores de consola** (T-F702: "0 errores de consola"). Chromium escribe "Failed to load
  resource" por cada `4xx`, también los que pide el contrato: `/me` sin sesión, la contraseña
  incorrecta, el email duplicado y el enlace usado. `captureBrowserDiagnostics` deja fuera solo esos
  avisos del navegador para `4xx` de `/api/v1/` del mismo origen. Un `5xx` o cualquier error que
  escriba la aplicación siguen contando.
- **Toasts antes de axe** (CI `39887682542` sobre `17ce783`, sin cambios de la app ni de E2E respecto
  de `2295215`, que había pasado). `expectNoAccessibilityViolations` contaba los toasts visibles y
  esperaba opacidad 1 en cada uno, pero uno que ya estaba saliendo (`data-removed="true"`) bajaba a 0
  y nunca llegaba. Ahora una sola espera con reintentos exige que no quede ningún toast saliendo y
  que los visibles tengan opacidad 1. No se saltea ningún escaneo.

**T-F707 — Salida de sesión única y cerrar sesión con cambios sin guardar** · P-F24 (1) y (2),
DD-F35, INV-F22, INV-F18, DD-F32, `ui.md` §6.4.2, §12.4, §13.8. Corrige el hallazgo de la revisión
del PR #45: con `8d85615`, `RequireSession` quedaba en "Cargando…" hasta recargar cuando la sesión
desaparecía después de un `clear()` que no había hecho el manejador global (por ejemplo, un logout
frenado por el aviso de S-11).
- **Red**: casos nuevos; los existentes no se tocan.
  - `web/src/app/guards/routeGuards.test.tsx`, `describe` nuevo "leaving the session", con el
    `startSession` y la precarga de chunks del archivo. Es integración con `renderApp`: el router, el
    `QueryClient`, los guards y los hooks son los reales, y MSW intercepta el borde HTTP. Para
    retener una salida antes de que el router la empiece, se espía `router.navigate` (`vi.spyOn`): si
    el destino es `/login`, la implementación espera un `gate()` y después llama a la original;
    cualquier otro destino pasa directo, y se registran todos. Si en React Router 8.4.0 `<Navigate>`
    no pasara por `router.navigate`, la aserción equivalente es la URL final más un
    `router.subscribe` que registre cada `location`.

    | Caso | Resultado observable |
    |---|---|
    | G1. Administrador en `/settings/users`; `/me` → `401`; `invalidateQueries(['session'])`; las navegaciones al login, retenidas | *(Ajustado en la implementación)* Con la navegación retenida: "Cargando la aplicación"; la URL sigue en `/settings/users`; `/me` se pidió una sola vez (la relectura que dio `401`: durante la salida nadie vuelve a leer la sesión); se pidió una sola navegación a `/login`, a `/login?next=%2Fsettings%2Fusers&reason=session_expired`. Al soltar: esa URL y "Tu sesión se cerró. Ingresá de nuevo para seguir.". Es la carrera que quiso evitar `8d85615`, ahora sin depender de los tiempos |
    | G2. Rutas propias (`routes`): `/other` (`<h1>` "Otra") y `/settings/users` bajo `RequireSession`, y `/login` *lazy* retenido con `gate()`; historial `['/other', '/settings/users']` con la sesión en caché; `/me` → `401`; `invalidateQueries(['session'])`; con la navegación al login en curso (`router.state.navigation.location.pathname === '/login'`), Atrás (`router.navigate(-1)`) | Mientras tanto, "Cargando la aplicación"; "Otra" nunca estuvo en el DOM; dos navegaciones a `/login`, las dos a `/login?next=%2Fsettings%2Fusers&reason=session_expired`. Al soltar el chunk: esa URL y el login. Nunca queda en el indicador |
    | G3. El mecanismo del hallazgo: Administrador en `/settings`; `/me` → `401`; `queryClient.clear()` sin salida; `router.navigate('/')` | `/login?next=%2F&reason=session_expired` con "Tu sesión se cerró. Ingresá de nuevo para seguir."; nunca queda en "Cargando la aplicación" |
    | G4. G3 con `renderApp(..., { onUnauthenticated: vi.fn() })`: el manejador global no actúa | Igual que G3: `RequireSession` sale solo (la fila "sin sesión, con una sesión presentada" de `ui.md` §6.4.2) |
    | G5. Desde el login de G1 (historial `/` → `/settings/users`, reemplazada por el login), Atrás | `/login?next=%2F`, sin `reason`; no aparece "Tu sesión se cerró…" |
    | G6. Administrador en `/settings`; "Cerrar sesión" (S-08) con `POST /auth/logout` → `204` y `/me` → `401`; con la navegación al login retenida, un `GET /tenant` que responde `401` *(ajustado en la implementación: durante la salida ya no sale un `GET /me` que haga de `401` tardío)* | Mientras está retenida, "Cargando la aplicación". Al soltar: `/login?reason=logged_out` con "Cerraste sesión."; un solo `POST /auth/logout`; una sola navegación pedida a `/login`, la de `logged_out`, y ninguna con `reason=session_expired` |

  - `web/src/features/tenant/CompanyUnsavedChanges.test.tsx`, casos nuevos al final (el escenario de
    la revisión). Administrador en `/settings/company` con "Teléfono" cambiado; "Cerrar sesión" desde
    el menú del usuario de escritorio. Las navegaciones a `/login` se registran con el espía de G1 o
    con `router.subscribe`.

    | Caso | Resultado observable |
    |---|---|
    | C1. Elegir "Cerrar sesión" | Aviso "Tenés cambios sin guardar. ¿Salir igual?" con "Quedarme" y "Cerrar sesión"; ningún `POST /auth/logout` |
    | C2. "Quedarme"; después ir a `/` y, en el aviso de S-11, "Salir" | El aviso se cierra y el foco vuelve al botón del menú del usuario (INV-F10); "Teléfono" conserva lo escrito; ningún `POST /auth/logout`. Después, el `<h1>` del panel; nunca "Cargando la aplicación" |
    | C3. "Cerrar sesión" en el aviso | Un `POST /auth/logout`; `/login?reason=logged_out` con "Cerraste sesión." y sin "Los cambios que no habías guardado se perdieron."; el aviso apareció una sola vez; una sola navegación a `/login` |
    | C4. "Cerrar sesión" en el aviso, con el `POST` fallando por red | Toast "No pudimos cerrar la sesión. Revisá tu conexión."; sigue en `/settings/company`, con lo escrito y la sesión en caché |

  - `web/src/lib/safeNextPath.test.ts`, donde ya se prueban `sessionExpiredLoginPath` e
    `isSessionExpiredRedirect`:

    | Entrada | Resultado |
    |---|---|
    | `sessionExitPath('session_expired', { pathname: '/settings', search: '?x=1' })` | Lo mismo que `sessionExpiredLoginPath` con ese `from` |
    | `sessionExitPath('logged_out', …)` y `sessionExitPath('password_changed', …)` | `/login?reason=logged_out` y `/login?reason=password_changed`, sin `next` |
    | `isSessionExitRedirect` con esas tres URL | `true` |
    | `isSessionExitRedirect` con `/login?reason=other`, `/login` y `/settings?reason=logged_out` | `false` |
- **Tests existentes**: no se tocan y siguen en verde. En particular:
  - `session.test.tsx`: "navigates only once when simultaneous queries lose the session", "treats
    session-to-null refresh as expiration", "keeps the expiration reason when a session refresh races
    a pending login chunk" y "clears protected data before replacing the route after query expiration
    and rechecks on Back".
  - `logout.test.tsx` y `logoutMenuRace.test.tsx`.
  - `sessionErrors.test.ts`: el manejador sigue sin actuar con una navegación al login pendiente. Su
    doble del router no tiene `subscribe`, así que ahí la salida se termina con la promesa de
    `navigate`, que queda de respaldo *(ajuste de la implementación: con el router real termina con
    `router.subscribe`, porque S-F16 resultó falso)*.
  - `logout.test.tsx`, "disables the logout action while the request is pending" *(ajuste de la
    implementación)*: su MSW sigue devolviendo la sesión después del logout. Con un `GET /me` durante
    la salida, `PublicOnly` rebotaba a `/` antes de mostrar el login (falló entre el 20 y el 33 % de
    las corridas). Sin lecturas durante la salida, el primer `GET /me` es el del login, y "Cerraste
    sesión." ya está a la vista cuando responde. El test no se toca.
  - `CompanyUnsavedChanges.test.tsx`.
  - `LoginPage.test.tsx`: la fila `logged_out` con `unsavedChangesLost` sigue sin la segunda línea.
  - `routeGuards.test.tsx`: "shows only the access indicator until a retained 401 completes" tiene
    que pasar 10 corridas seguidas de `npm test` completo, porque ya no depende de cuándo publica el
    router su navegación.
- **Mutaciones**: se aplica cada una, algún caso tiene que fallar, y se restaura.
  1. `RequireSession` ignora la salida en curso y, sin sesión, navega a `/login?next=…` sin `reason`:
     falla G1.
  2. Sin sesión, con una presentada y sin salida, `RequireSession` espera sin navegar (el
     `wasAuthenticated` de `8d85615`): falla G4.
  3. Esa misma fila navega sin `reason`: falla G4.
  4. "Presentó una sesión" se pierde con el `clear()` (vuelve a ser una marca por query): falla G3.
  5. Una salida `stalled` se trata como `navigating` (sin `resumeSessionExit`): falla G2.
  6. La salida se da por terminada con cualquier navegación, sin mirar que llegó a `/login`: falla
     G2.
  7. La salida no se borra al llegar al login: falla G5.
  8. `exitSession` reemplaza una salida en curso: fallan G6 y "navigates only once…".
  9. `useUnsavedChangesGuard` deja pasar solo `session_expired`: falla C3 (dos navegaciones a
     `/login`, la frenada y la retomada).
  10. "Cerrar sesión" manda el `POST` sin preguntar con un guard activo: falla C1.
  11. *(Ajustes de la implementación)* La salida termina solo con la promesa de `navigate`, sin
      `router.subscribe`: falla G2 (una sola navegación a `/login` hasta que llega el chunk).
  12. `RequireSession` monta la parte que lee `['session']` también con una salida: falla G1 (`/me`
      dos veces).
  13. La salida se borra apenas el router publica `/login`, sin esperar a que se desmonte el guard:
      tiene que fallar algún caso de "leaving the session" (una navegación a `/login?next=…` sin
      `reason`). El desarrollador reporta cuál. Si ninguno falla de forma determinista, volver al
      arquitecto con la corrida: hace falta un caso nuevo.
      *(Resultado)* En "leaving the session" ningún caso falla de forma determinista. Fallan
      "handles mutation unauthenticated by stable code" (`session.test.tsx`) y "logs out from
      Settings and does not restore the old session on Back" (`logout.test.tsx`) en 3 de 3 corridas,
      pero dependen de tiempos. El caso determinista es nuevo: `web/src/lib/sessionExit.test.tsx`,
      "keeps the exit after reaching /login until the last follower unmounts".
  14. `useSessionLifecycle` pasa a `useSyncExternalStore` una función de suscripción nueva en cada
      render (en lugar del `subscribe` estable del registro): falla `sessionExit.test.tsx`, "does not
      subscribe again on re-render, which would clear the exit early".
- **Green**: pasan las tablas, los tests existentes y `npm run check`, y la fila de la desactivación
  de T-F702 en Chromium (WebKit, reportado).
- **Refactor**: revisar que:
  - un solo lugar arme las URL de salida (`sessionExitPath`);
  - no queden `wasAuthenticated`, `useNavigation` en `RequireSession`, `authenticatedQueries` ni
    `redirecting`;
  - `lib/sessionExit.ts` no importe nada de `app/` ni de `features/`, y el registro no guarde
    `SessionInfo` (INV-F01);
  - *(ajustes de la implementación)* `useSessionLifecycle` se use solo en
    `app/guards/routeGuards.tsx`, con un `subscribe` estable por registro, y ninguna salida espere un
    `cancelQueries` antes de registrarse (INV-F22);
  - los nombres vayan por funcionalidad, con la trazabilidad en comentarios.

**T-F707 — Versión de Lighthouse y colores de hover** · P-F24 (3) y (4), INV-F23, `ui.md` §19.1.
- **Código**:
  - `web/package.json`: `"lighthouse": "13.5.0"`. Correr `npm install` sin cambiar la versión
    resuelta, con `package-lock.json` en el mismo commit; `make web-vuln` en verde.
  - `styles/globals.css`: `--primary-hover: #1d4ed8` y `--destructive-hover: #b91c1c`, expuestos como
    colores de Tailwind, igual que `--success`.
  - `components/ui/button.tsx`: `default` con `hover:bg-primary-hover`; `destructive` con
    `hover:bg-destructive-hover`.
- **Red**: `web/src/test/colorTokens.test.ts`, nuevo, con el método de `importBoundaries.test.ts`
  (`ESLint.lintText` con el `eslint.config.js` real, comprobando que la regla es `error` para el
  archivo):

  | Código | Resultado |
  |---|---|
  | `className="hover:bg-blue-700"` en `src/components/ui/probe.tsx` | `no-restricted-syntax` lo rechaza |
  | `'bg-red-600 text-white'` en `src/features/users/probe.ts` | Rechazado |
  | `` `text-slate-500 ${tone}` `` en `src/app/probe.tsx` | Rechazado |
  | `'hover:bg-primary-hover'`, `'bg-black/50'` (el fondo de los diálogos) y `'text-muted-foreground'` en `src/components/ui/probe.tsx` | Permitidos |

  La regla va en cada bloque de `no-restricted-syntax` que aplica a archivos de `src/` que no son de
  test, porque en *flat config* el último bloque que configura la regla reemplaza a los anteriores.
  El selector es una expresión regular sobre `Literal` y `TemplateElement` (sin `/`, como pide el
  helper `rx`).
- **Mutaciones**: volver a `hover:bg-blue-700` hace fallar `npm run lint`; quitar el selector hace
  fallar las tres primeras filas.
- **Green**: pasan la tabla y `npm run check`. T-F705 verifica con herramienta el contraste de los
  dos tokens con texto blanco (≥ 4,5:1).

**T-F707 — JPEG del logo sin los metadatos del codificador** · P-F25, DD-F36, DD-F21, INV-F13,
BR-F13, S-F17, `ui.md` §13.11.1. Corrige el hallazgo de T-F706 en WebKit de macOS: el JPEG guardado
traía un `APP1`/`Exif` de 76 bytes que agrega el codificador de Apple.
- **Antes del Red**: volcar en hexadecimal el encabezado (hasta el primer `SOS`) del JPEG que sale de
  WebKit de macOS (el logo guardado por T-F706) y adjuntarlo al PR, con la lista de etiquetas del
  `APP1` (`exiftool -v3` o equivalente).
  - Se espera un IFD0 con solo el puntero al IFD Exif y un IFD Exif con espacio de color, ancho y
    alto.
  - Si trae otra cosa (fecha, programa, modelo), o si queda un `APP2` ICC que no es un perfil estándar
    (sRGB o Display P3), reportarlo. Cambia la urgencia, no el diseño.
  - Ese segmento, con el ancho y el alto de la prueba, es el modelo de las tablas de abajo
    (`webkitExifSegment` en `src/test/imageBytes.ts`). Si no se puede volcar, se arma con esa
    estructura: `FF E1`, largo, `Exif\0\0`, TIFF `MM`, IFD0 con `0x8769`, IFD Exif con `0xA001` = 1,
    `0xA002` y `0xA003`.
- **Red**: casos nuevos; los existentes no se tocan.
  - `web/src/features/tenant/logo/jpegMetadata.test.ts`, nuevo. Es unitario, con bytes armados con
    `jpegBytes` de `src/test/imageBytes.ts`, que suma una opción para segmentos arbitrarios antes del
    `SOF` sin cambiar a sus llamadores actuales:

    | Entrada | Resultado |
    |---|---|
    | `SOI`, `APP0` `JFIF`, el `APP1` de WebKit, `DQT`, `SOF0`, `DHT`, `SOS` y datos | Los mismos bytes sin ese `APP1`: el tamaño baja exactamente lo que ocupa el segmento (marcador incluido). Lo demás queda en el mismo orden e idéntico, y desde el `SOS`, byte a byte |
    | Un `APP1` XMP (`http://ns.adobe.com/xap/1.0/\0`) | Se quita |
    | `APP13` (`Photoshop 3.0`), `APP3`, `APP15` y un `COM` | Se quitan |
    | `APP2` `ICC_PROFILE\0` y `APP14` `Adobe` | Se quedan, en su orden |
    | `APP2` `MPF\0` y un `APP0` que no es `JFIF\0` (`JFXX\0`) | Se quitan |
    | 20 `APP1` de 65 533 bytes (`app1Segments: 20`) | Se quitan los 20 |
    | Nada que quitar (`SOI`, `APP0` `JFIF`, `DQT`, `SOF0`, `DHT`, `SOS`) | La misma instancia (`toBe`) |
    | Bytes de relleno (`FF FF`) antes de un marcador | Se aceptan; el resultado no los conserva |
    | Después del `SOS`, los bytes `FF E1 00 10` y 14 más | No se tocan: desde el primer `SOS` se copia sin mirar |
    | Sin `FF D8` al principio; un segmento cuyo largo pasa el final; un largo menor que 2; `EOI` antes del `SOS`; termina sin `SOS`; un byte distinto de `FF` donde va un marcador | Lanza (una fila por caso) |

  - `web/src/features/tenant/logo/canvas.test.ts`, nuevo. En jsdom, con `getContext` y `toBlob` de
    `HTMLCanvasElement.prototype` sustituidos (`vi.spyOn`):
    - `getContext` devuelve un contexto con `drawImage` vacío;
    - `toBlob` devuelve los bytes que pide la fila;
    - el bitmap es un objeto con `width` y `height`.

    Es el borde con el navegador, como MSW con la red. `withoutJpegMetadata` no se sustituye.

    | Caso | Resultado |
    |---|---|
    | `format: 'image/jpeg'`; `toBlob` devuelve un JPEG con el `APP1` de WebKit | Un `Blob` `image/jpeg` sin ese `APP1` |
    | `format: 'image/jpeg'`; `toBlob` devuelve un JPEG sin metadatos (como Chromium) | El mismo `Blob` que devolvió `toBlob` |
    | `format: 'image/png'`; `toBlob` devuelve bytes PNG | El mismo `Blob` |
    | `format: 'image/jpeg'`; `toBlob` devuelve bytes que no son un JPEG | `encodeBitmap` rechaza |
    | `toBlob` devuelve `null` | Rechaza, como hoy |
    | Cada fila anterior | El canvas queda con `width` y `height` en 0 (el `finally` de hoy) |

  - `web/e2e/logo-preparation.spec.ts` (T-F706): dos aserciones nuevas después de la de
    `hasExifApp1`, que se queda.
    1. Los `APPn` antes del primer `SOS` del logo guardado son solo `APP0` `JFIF`, `APP2`
       `ICC_PROFILE` y `APP14` `Adobe`, sin `COM`. Una ayuda del archivo lista marcador e
       identificador.
    2. `preparedJPEG.body` no contiene `Exif\0\0` ni `http://ns.adobe.com/xap/1.0/` en ningún lugar.
       Es una búsqueda de bytes, sin parsear, y cubre lo que supone S-F17.

    La anotación de NFR-F13 lista los segmentos encontrados.
- **Tests existentes**: no se tocan.
  - `prepareLogo.test.ts` sigue igual, porque sustituye el adaptador entero: sus `Blob` de ceros
    nunca pasan por `withoutJpegMetadata`.
  - La aserción `hasExifApp1` del E2E se queda y vuelve a pasar en WebKit de macOS.
- **Mutaciones**: se aplica cada una, algún caso tiene que fallar, y se restaura.
  1. `encodeBitmap` no llama a `withoutJpegMetadata`: falla la primera fila de `canvas.test.ts` (en
     CI) y la aserción `hasExifApp1` del E2E en WebKit de macOS.
  2. Se quita solo `APP1` (una lista de lo que se quita, no de lo que queda): falla la fila de
     `APP13`, `APP3`, `APP15` y `COM`.
  3. Se quitan también `APP2` ICC y `APP14`: falla su fila.
  4. Con bytes mal formados devuelve la entrada sin tocar: fallan las filas de "Lanza" y la de bytes
     que no son un JPEG de `canvas.test.ts`.
  5. El PNG también pasa por la función: falla la fila del PNG (el `Blob` no es el mismo).
  6. Sigue recorriendo después del `SOS`: falla la fila "Después del `SOS`".
  7. Siempre copia, aunque no quite nada: fallan "la misma instancia" y "el mismo `Blob`".
- **Green**: pasan las tablas, los tests existentes y `npm run check`. T-F706 queda en verde en
  Chromium y WebKit en CI y en WebKit de macOS a mano (reportado, con el tiempo de NFR-F13).
- **Refactor**: revisar que:
  - `jpegMetadata.ts` no use nada del navegador (ni `Blob`): recibe y devuelve bytes;
  - el recorrido de marcadores no duplique el de `readImageSize` (`sniff.ts`): si comparten la forma de
    avanzar, un solo helper interno del módulo `logo/`, con cada llamador decidiendo si tolera o lanza;
  - los nombres vayan por funcionalidad, con la trazabilidad en comentarios.

**Checkpoint Fase F7**: `npm run check` y `npm run e2e` en verde (Chromium en CI; WebKit
reportado); reportes de T-F704, T-F705 y T-F706 adjuntos; resultado de S-12 (y del respaldo, si se
usó) reportado.

**Fase F7 completa (2026-10-23)**: T-F701 a T-F707 implementadas y mergeadas en el PR #45
(`7dc66c4`, cabeza `29bbb1d`). Checkpoint: `npm run check` en verde (Node 24) y los 6 checks del PR
en verde, incluido `Playwright (chromium)`; el dispatch de WebKit `39982289641` en verde (intento
2). S-12 validado: Chromium y WebKit abren `https://localhost:8443` con la CA de mkcert del runner
sin el respaldo `ignoreHTTPSErrors`. Reportes: T-F704 (bundle dentro del presupuesto; LCP p75
`/login` 2048 ms y `/` 2052 ms contra NFR-F03 ≤ 2500, con el calentamiento aprobado), T-F705 ("Estado
T-F705 2026-10-23": parcial) y T-F706 (verde en Chromium y WebKit de CI, y WebKit de macOS a mano
tras P-F25). **Pendientes manuales que no bloquean el cierre** (los hace el usuario y se retoman en
el rediseño final de la interfaz): VoiceOver macOS/iOS, TalkBack, NVDA/Windows (INV-F19), INP en
Android, H-12 (celular real) y lo de T-F705 sin verificar (teclado de punta a punta, `prefers-reduced-motion`,
foco frente a la barra inferior y la exploración en WebKit). **Hallazgos de T-F705 sin corregir**
(decisión del usuario del 2026-10-23: la interfaz se rediseña al final): ver "Estado T-F705
2026-10-23". Ninguno es de seguridad ni de contrato.

---

### Trazabilidad (frontend)

| Requisito / criterio / decisión | Tareas |
|---|---|
| FR-001 Registro autónomo | T-F201, T-F202, T-F702 |
| FR-002 Plantillas | T-F202, T-F204 |
| FR-003 Email + contraseña | T-F301 |
| FR-004 Recuperar contraseña | T-F402, T-F403, T-F702 |
| FR-005 Invitar, desactivar, cambiar rol (también de invitados), reactivar | T-F501..T-F504, T-F702 |
| FR-006 Aislamiento (del lado del cliente: caché vacía entre sesiones, logo por empresa) | T-F104, T-F303, T-F505, T-F603, T-F703 |
| FR-007 Matriz de permisos (UX) | T-F104, T-F106, T-F502, T-F702 |
| US-1 (1, 2, 3) | T-F202 (1, 2), T-F404/T-F405 (3) |
| US-2 (1, 2, 3) | T-F301 (1, 2), T-F402/T-F403 (3), T-F303 (cerrar sesión) |
| US-3 (1, 2, 3, 4) | T-F504 (1), T-F505 (2), T-F503 (3, 4) |
| US-4 (1) | T-F602, T-F603, T-F604, T-F706 |
| Casos borde (404 de otra empresa, 403 de operador) | T-F503 (404), T-F104, T-F502, T-F702 (403) |
| SC-001 Panel en < 3 min | T-F202, T-F702, checkpoint F2 |
| P-2 Verificación no bloqueante (salvo invitar, DD-46) | T-F405, T-F502, T-F504 |
| P-3 Reactivación | T-F503 |
| P-4 `email_already_registered` | T-F202, T-F702 |
| P-5 Sesión 24 h / 7 días (401 global) | T-F104, T-F702 |
| P-F2 Logo achicado en el navegador (DD-F11, DD-F20) | T-F603, T-F604, T-F706 |
| P-F6 (resuelta) / DD-F21 JPEG siempre re-codificado | T-F604, T-F706 |
| DD-14 Token en el fragmento | T-F401, T-F007 |
| DD-17 *Bundle* multi-spec | T-F004 |
| DD-23 Caché del logo (`v`, `ETag`) | T-F004, T-F603 |
| DD-25 / DD-26 Invitación vencida, rol de invitados | T-F501, T-F502, T-F503, T-F504 |
| DD-27 Zona horaria del registro | T-F202 |
| DD-30 `403` de CSRF | T-F005, T-F104 |
| ADR-006 (401 en cualquier request vuelve al login) | T-F104 |
| ADR-019 (SPA embebida, cabeceras, CSP, gzip) | T-F007, T-F008, T-F702 |
| ADR-020 (PWA sin offline) | T-F108, T-F703 |
| H-10 (resuelto) HTTPS local con mkcert, sin HSTS en modo local (DD-24, INV-23, DD-F23) | T-F006, T-F007, T-F009, T-F701, T-F702, T-F703 |
| H-11 (resuelto) Límites exactos del logo (DD-31, DD-F22) | T-F004, T-F101, T-F603, T-F604, T-F706 |
| H-12 Prueba en un celular real (abierto, no bloquea) | Checkpoint F6, T-F704, T-F705 |
| Contrato v0.4.0 (`method_not_allowed`, `Retry-After` en `503`) | T-F004, T-F005, T-F101, T-F202 |
| Contrato v0.4.3 / DD-43 (`PATCH /tenant`), INV-F15 | T-F004, T-F602 |
| DD-9 (cupos compartidos), DD-F25 | T-F101, T-F202, T-F301, T-F402, T-F505 |
| DD-39 (tiempo del reset), P-F7 | T-F402 |
| DD-42 (logo con `COMMIT` incierto), DD-F26 | T-F603 |
| DD-F24 (códigos de campo reales), H-13 | T-F101, T-F202, T-F504, T-F505, T-F602 |
| DD-F27 / S-F11 (zona guardada en el selector) | T-F602, T-F705 |
| H-15 (`main_test.go` y la SPA embebida) | T-F008 |
| Contrato v0.5.0 / DD-46 (invitar con el email confirmado), P-F8, BR-F14, DD-F28, INV-F16 | T-F004, T-F101, T-F104, T-F501..T-F504, T-F702 |
| DD-48 / DD-49 (cupos de invitación y cupo global del registro), DD-F29 | T-F004, T-F101, T-F202, T-F503, T-F504 |
| DD-46 (2) y (3) (el reset confirma el email; cupo por usuario del reenvío, con `429` y `Retry-After` desde la enmienda H-16), H-16 (resuelto), DD-F30 (reemplazada), P-F10 | T-F101, T-F404, T-F405, T-F502, T-F702 |
| DD-44 (`401` en una acción de administración) | T-F104, T-F503 |
| DD-F31 / INV-F17 (reenvío a un email ya confirmado: el texto sale de `/me` releído) | T-F404, T-F405, T-F406, T-F502 |
| ADR-027 (vulnerabilidades de npm), P-F13, S-F14 | T-F010 |
| DD-F32 / INV-F18 (`401` con cambios sin guardar), P-F14, S-F13 | T-F103, T-F105, T-F301, T-F602, T-F605 |
| H-17 / plan DD-50 propuesta (log del `503` de la SPA sin compilar), P-F15 | T-F011 |
| P-F16 (`token_invalid` sin variante de contexto; `formatRetryAt` en F1), `ui.md` §12.2, §13.2, §15.4 | T-F101, T-F102, T-F302 |
| P-F17 (`login_locked` sin `Retry-After`, minutos de `formatRetryAt`, props de `LockedNotice`), INV-F12 y ADR-023 (zona del navegador sin sesión) | T-F101, T-F102, T-F301, T-F302 |
| P-F18 (refetch fallido de `/me` con la sesión en caché; `ApiError.receivedAt`; `AppShell` con `lazy`; título de la pantalla de error de render y "· CRM" sin sesión), `ui.md` §6.4, §11.3, §12.1, §13, §13.2, §23 | T-F005, T-F101, T-F102, T-F104, T-F105, T-F106, T-F107, T-F301, T-F302 |
| P-F19 (queries compartidas en `api/`; catálogo `{ items }`; espera del `503` según `Retry-After`), `ui.md` §9.1, §12.2, §15.4, §22, DD-F25 | T-F101, T-F107, T-F203, T-F205 |
| P-F20 (marca del aviso C-01 fija y sin email, borrada en los puntos de INV-F03; props de C-01 y del aviso W con el objeto de `messageForError`; INV-F19, regiones corteses montadas antes que su texto), `ui.md` §8, §9.2, §10.1, §13.5, §13.9, §13.11, §13.13, §15.1, §15.4, §17, §18, §22, DD-F29 | T-F106, T-F404, T-F405, T-F406, T-F502, T-F505, T-F506, T-F603, T-F703, T-F705 |
| P-F21 (textos y foco del diálogo de "Quitar" y del aviso de salida; DD-F27 con los nombres anteriores de las zonas argentinas; DD-F26 con la comparación de bytes; lectura del archivo entero; `resized`; `unknown` como `unsupported_format`; firmas de `LogoUploader`, `ConfirmDialog`, `tenantQuery`, `companyInitials`), `ui.md` §7, §9.1, §11.1, §13.11, §13.11.1, §14.4, §15, §22, §24, §25 | T-F602, T-F603, T-F604, T-F605 |
| P-F22 (cola de los cambios de la empresa y cancelación de las lecturas en vuelo: DD-F33, INV-F20, S-F15; DD-F27 sin dos nombres para la misma zona), `ui.md` §9.2, §10.3, §13.11, §14.4, §15.4, §24, §25, §26, §29 | T-F602, T-F603, T-F605 |
| DD-F34 / INV-F21 (relectura de `/me` al entrar con el permiso en caché denegado), P-F23, `ui.md` §6.4.1, §14.5 | T-F707, T-F702 |
| DD-F35 / INV-F22 (salida de sesión única; cerrar sesión con cambios sin guardar, INV-F18 ampliada), INV-F23 (colores solo con tokens), P-F24, S-F16 (refutado; respaldo con `router.subscribe`), RF-19, `ui.md` §6.4.2, §13.8, §19.1, §23 | T-F707, T-F704 |
| DD-F36 (JPEG del logo sin los metadatos del codificador), INV-F13 precisada, BR-F13, P-F25, S-F17, S-F7 (validado en Chromium y WebKit), RF-9, `ui.md` §13.11.1, §15.4 | T-F707, T-F706 |
| NFR-F01..F13 | T-F002 (F02, F07, F08), T-F702 (F01, F06, F10, F12), T-F703 (F09, F11), T-F704 (F03..F05), T-F705 (F06..F08), T-F706 (F13) |
