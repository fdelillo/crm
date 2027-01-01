# Plan técnico (backend): Empresas, usuarios y roles

**Spec**: [`spec.md`](spec.md) · **Rama**: `001-empresas-usuarios` · **Fecha**: 2026-09-27
**Autor**: `backend-architect` · **Estado**: Aprobado (2026-09-29)
**Revisión 2026-09-27**: incorporadas las respuestas del usuario a P-2, P-3, P-4 y P-5 (§14.2).
**Revisión 2026-09-29 (posterior a la aprobación)**: incorporados los hallazgos H-1 a H-9 del
`frontend-architect` (`ui.md` §27), aprobados por el usuario, y las rutas de la SPA confirmadas.
Detalle en §18.
**Segunda revisión 2026-09-29**: hallazgos H-10 (HTTPS local con mkcert en desarrollo y E2E) y
H-11 (límite exacto del logo), resueltos por el usuario; re-codificación de todo JPEG en el
navegador confirmada. Cambian DD-11 y DD-24; se agregan DD-31, INV-23 e INV-24. Detalle en §18.
**Tercera revisión 2026-09-30**: cuatro decisiones previas a la Fase 2, aprobadas por el usuario:
código `method_not_allowed` (contrato v0.4.0), IP del cliente detrás de proxies (DD-32),
cancelaciones del cliente (`db.ErrCanceled`) y serialización de registros por el lock de
`GRANT crm_tenant` (DD-33); además, rutas exactas de las queries de sistema (§4.4). Se agregan
INV-25 e INV-26. Estado de la implementación y detalle en §18.
**Cuarta revisión 2026-09-30**: hallazgo de implementación en PostgreSQL 18.6 (primer
`SET ROLE` a una empresa recién aprovisionada desde otra conexión falla con `42501`) y decisión
del usuario sobre cómo defenderse: DD-34, INV-27, S-16, R-17, runbook §12.3, nota (b) en ADR-005
y research R-28. Detalle en §18.
**Quinta revisión 2026-10-01 (Accepted por el usuario)**: decisiones de la
revisión del PR fdelillo/crm#8 (Fase 2). Clasificación de fallos de entrega por causa y fase (solo
el rechazo del destinatario y los bugs son definitivos; los `5xx` de la conexión son errores de
configuración recuperables), formato saneado de `last_error`, presupuesto de tiempo del envío
frente a `idle_in_transaction_session_timeout` y aislamiento de fallos por mensaje del `Dispatcher`
(ADR-024 nuevo, nota en ADR-010, DD-35, INV-28 a INV-31); imagen de MinIO para desarrollo y tests
(DD-36, nota en ADR-011). Detalle en §18.
**Sexta revisión 2026-10-01 (Accepted)**: tercera revisión del PR fdelillo/crm#8 (HEAD 31fb773).
Política de credenciales en `audit_log.data` (DD-37, INV-32); `user_agent` acotado en cada escritura
(DD-38, INV-33); `last_error` sin texto del proveedor en la fase `data`, redacción de URLs y
secuencias tipo secreto, y código extendido leído del texto en todas las fases (ADR-025 nuevo, nota
en ADR-024, INV-30 reescrita); `RequestID` antes de `ClientIP` en la cadena común (DD-22, DD-32);
texto de DD-35 alineado con el código. Detalle en §18.
**Séptima revisión 2026-10-02 (*Accepted*, aprobada por el usuario)**: pendientes antes de la Fase 3. Credencial incrustada
en un texto de `audit_log.data` y `data` exacto del catálogo (DD-37 (4) y (5), INV-32 ampliada);
texto de DD-38 sobre `U+FFFD` alineado con el código; validación de request y response contra el
contrato con un helper de tests (`internal/testsupport/contract`, nota en ADR-014); el ajuste de
DD-36 que quedó sin aplicar en la Fase 2. Detalle en §18.
**Octava revisión 2026-10-04 (*Accepted*, aprobada por el usuario)**: revisión posterior a la Fase 5: tiempo de respuesta del pedido de reset aceptado como riesgo residual (DD-39, INV-13 precisado, R-7); corrección del 2026-10-05 tras la revisión del PR fdelillo/crm#12 (DD-9, DD-39, R-7; contrato v0.4.2). Detalle en §18.
**Novena revisión 2026-10-05 (*Accepted*, aprobada por el usuario)**: locks de la empresa y del usuario en la Fase 6. La query de INV-10 pasa de `FOR UPDATE` a `FOR NO KEY UPDATE`, y también el lock del usuario (Fase 6 y `GetTokenFlowUser` de la Fase 5) (DD-40 nueva, INV-10 alterada): `FOR UPDATE` chocaba con el `FOR KEY SHARE` con que PostgreSQL verifica las FK y producía deadlocks con el reset, el login y el cierre de sesión (el de la empresa, confirmado en CI). Sesión de un login concurrente con la desactivación: riesgo aceptado (DD-41 nueva, INV-11 precisada); corrección del 2026-10-06 tras la revisión del PR fdelillo/crm#13 (DD-9; `tasks.md` T-B601, T-B604, T-B605, T-B606). Detalle en §18.
**Décima revisión 2026-10-06 (*Accepted*, aprobada por el usuario el 2026-10-06)**: revisión del PR fdelillo/crm#15 (Fase 7). `COMMIT` de resultado incierto al subir el logo y lectura del logo con el objeto ausente (DD-42 nueva, INV-17 precisada); lock de la fila de `tenants` en `PATCH /tenant` y en el logo (DD-40 corregida, INV-34 nueva); semántica de `PATCH /tenant` (DD-43 nueva) y `Local` en el registro (DD-27); bucket de desarrollo (§10.5.1); contrato v0.4.3 (*patch*). Detalle en §18.
**Undécima revisión 2026-10-07 (*Accepted*)**: revisión del PR fdelillo/crm#16 (Fase 8). Sin cambios de decisiones, contrato ni código de producción: precisa lo que T-B801 a T-B803 verifican (cabeceras del `404` de un id ajeno, lecturas del operador, centinelas en cuerpo y cabeceras, sesión sin revocar de un desactivado, aplazamiento del worker como `crm_worker`, router de `crm serve`, conteo real) y la columna de tests de INV-11. Detalle en §18.
**Duodécima revisión 2026-10-08 (*Accepted*, aprobada por el usuario el 2026-10-08)**: pendientes de la revisión de cierre del PR fdelillo/crm#16 (Fase 8), aplicados en el paso 0 de la Fase 9 y en T-B903/T-B904. Servidor de métricas armado por `internal/app` (`app.NewMetricsServer`, mux propio, nunca `http.DefaultServeMux`) y `NewServer` sin handler nil (§11.1, §12.1); guard del router de `crm serve` con `go/types`, que cierra dos formas verificadas de esquivarlo y cubre los dos servidores; centinelas cortos y conteo por tipo en T-B801. `/readyz` lee la versión con `SELECT (version_id)` concedido solo a `crm_auth` (migración `00009`, `data-model.md` §3.5; INV-08 se preserva, INV-19 se precisa); las métricas que leen la base se muestrean cada 60 s y el inventario de roles suma `tenant_roles_missing` y `tenants_total` (§12.1, §12.4). Sin cambios de contrato, DD-22, ADR-002 ni INV-12. Detalle en §18.
**Decimotercera revisión 2026-10-08 (*Accepted*, aprobada por el usuario el 2026-10-08)**: T-B905 se detuvo porque su target medía la transacción de registro con la espera por el lock incluida (≈ 8 × la retención con un pool de 8). Se redefine §13 (retención sin contención con p95 < 140 ms; ráfaga de 10 con 0 `503`), DD-33 suma R-e (pool explícito en producción) y la re-medición T-B910 fija antes de medir qué se decide con cada resultado. Cumplir §13 pasa a ser condición para salir a producción, no para cerrar la Fase 9. Pendientes del PR fdelillo/crm#17: API exportada de la Fase 9 en §11.1, regla (5) del guard de T-B801 y costura `env.listen` con tests de `runServe` (T-B911). Detalle en §18 y en [`revision-13-t-b905.md`](revision-13-t-b905.md).
**Decimocuarta revisión 2026-10-08 (*Accepted*, aprobada por el usuario el 2026-10-08)**: resultado de T-B910 (cumple en las dos corridas) registrado en DD-33, §13, R-2 y R-15. La retención crece linealmente con la cantidad de roles: DD-33 suma R-f (techo de ~10.500 roles con P = 8), y los disparadores de §12.4 pasan a ser fracciones de ese techo sobre `tenant_roles_total` (ya no se repite T-B910 con 20.000 roles). Sin cambios de código de producción. Parte B (*Accepted*, aprobada por el usuario el 2026-10-08; revisión de código del PR fdelillo/crm#17): la regla (4) del guard de T-B801 reconoce el campo `env.listen` por su objeto y prohíbe otros tipos con la forma de `env`; regla (6) nueva (sin `unsafe`, `reflect` ni cgo en `cmd/crm`); mutaciones de T-B903 ratificadas. Detalle en §18 y en [`revision-14-t-b910.md`](revision-14-t-b910.md).
**Decimoquinta revisión 2026-10-10 (*Accepted*, aprobada por el usuario el 2026-10-10)**: pendientes no bloqueantes de la revisión final de código del PR fdelillo/crm#17 (Fase 9, mergeado en `main` en `b945373`), en un PR solo de tests y texto. La regla (4) del guard de T-B801 prohíbe declarar parámetros de tipo en `cmd/crm`: un parámetro restringido a `env` o un alias genérico le daban a `env` un valor sin pasar por la regla. La sonda de `pg_stat_activity` de T-B911 suma un control positivo, y el autocontrol del tracer de T-B910 suma casos sintéticos. Sin cambios de decisiones, contrato, invariantes ni código de producción. Detalle en §18.
**Decimosexta revisión 2026-10-12 (*Accepted*, aprobada por el usuario el 2026-10-12)**: auditoría de seguridad de `b945373` (seis candidatos sin validar). Se arreglan: revalidación del actor bajo el lock de la empresa (DD-44, INV-35), cupo del hasher antes de la conexión del pool (DD-45, INV-36, nota en ADR-007), cupos de invitación por empresa y por IP (DD-48) y cupo global de registros con alerta de ritmo (DD-49). Decisiones del usuario con default: invitar exige email verificado (DD-46, INV-37; enmiendas a DD-4 y DD-13) y la reserva de un email por invitación como riesgo aceptado (DD-47; nota en DD-1). Contrato v0.5.0. Fase 10 en `tasks.md`. **Enmienda H-16 (2026-10-13, *Accepted*, decisión del usuario)**: sin cupo por usuario, el reenvío de la verificación responde `429 rate_limited` con `Retry-After` en lugar de `202` sin enviar (DD-46 (3)); el contrato sigue en v0.5.0. Detalle en §18 y en [`revision-16-auditoria.md`](revision-16-auditoria.md).

Artefactos de esta spec:

| Archivo | Contenido |
|---|---|
| `plan.md` (este) | Contexto técnico, Constitution Check, arquitectura, invariantes, errores, seguridad, paquetes, `DD-n` |
| [`research.md`](research.md) | Alternativas evaluadas por decisión |
| [`data-model.md`](data-model.md) | Tablas, DDL conceptual, RLS, roles, ER, datos sensibles |
| [`contracts/openapi.yaml`](contracts/openapi.yaml) | Contrato HTTP **canónico** (OpenAPI 3.1) |
| [`tasks.md`](tasks.md) | Plan TDD (sección Backend) |
| [`ui.md`](ui.md) | Diseño del frontend (`frontend-architect`) |
| [`revision-13-t-b905.md`](revision-13-t-b905.md) | Decimotercera revisión: diagnóstico de T-B905, target redefinido, T-B910 y reglas de decisión; pendientes del PR #17 (§11.1, guard, T-B911) |
| [`revision-14-t-b910.md`](revision-14-t-b910.md) | Decimocuarta revisión: resultado de T-B910, curva lineal, techo de ADR-005 (DD-33 R-f) y disparadores de §12.4 |
| [`revision-16-auditoria.md`](revision-16-auditoria.md) | Decimosexta revisión: auditoría de seguridad de `b945373`, verificación de los seis candidatos, DD-44 a DD-49 y alternativas de producto |
| [`docs/adr/`](../../docs/adr/README.md) | ADR-001 a ADR-014: decisiones base del proyecto; ADR-019: SPA embebida; ADR-024: fallos de entrega del outbox; ADR-025: saneamiento de `last_error` (Accepted); ADR-026: vulnerabilidades de dependencias con govulncheck (Accepted); ADR-027: vulnerabilidades de dependencias npm del frontend (Accepted) |

---

## 1. Contexto técnico

Proyecto que empezó **greenfield**: las Fases 0, 1 y 2 del backend ya están mergeadas y la Fase 3
está por empezar (§18). Esta es la primera spec, así que además de diseñar la funcionalidad fija
las decisiones base del proyecto (ADR-001 a ADR-014).

| Aspecto | Decisión | Fuente |
|---|---|---|
| Lenguaje | Go **1.27**; la versión exacta es la línea `toolchain` de `go.mod` (go1.27.5 por GO-2026-7037, 7038, 7039, 7049, 7051 y 7052; antes go1.27.4 por GO-2026-6859 y go1.27.3 por GO-2026-6809, commit `2e704fd`), que el `Makefile` fuerza con `GOTOOLCHAIN` (ADR-026, nota 2026-10-14) | Constitución + verificación |
| Base de datos | PostgreSQL **18**, último *minor* (debe incluir el arreglo de CVE-2026-14666; el comportamiento de DD-34 se observó en 18.6) | ADR-005 |
| Router HTTP | `github.com/go-chi/chi/v5` (v5.3.2) para la API (`/api/`); mux raíz de la librería estándar que reparte entre API, ops y SPA | ADR-002 (decisión del usuario), DD-22 |
| Acceso a datos | `sqlc` (generador) + `github.com/jackc/pgx/v5` (`pgxpool`) | ADR-003 (decisión del usuario) |
| Migraciones | `github.com/pressly/goose/v3`, SQL versionado embebido con `embed.FS` | ADR-004 (decisión del usuario) |
| Aislamiento | **Un rol de PostgreSQL por empresa** + RLS forzada + filtro explícito | ADR-005 (decisión del usuario) |
| Sesiones | Tabla `sessions` + token opaco en cookie `__Host-crm_session`, siempre `Secure`; 24 h de inactividad / 7 días máximo | ADR-006 (decisión del usuario), DD-24 |
| CSRF | `net/http.CrossOriginProtection` (Go ≥1.25) con *deny handler* problem+json + `SameSite=Lax` + JSON obligatorio | ADR-006, DD-30 |
| IP del cliente | `X-Forwarded-For` solo desde proxies de `TRUSTED_PROXIES` (vacía por defecto), en un único middleware | DD-32 |
| Contraseñas | argon2id (`golang.org/x/crypto/argon2`), formato PHC | ADR-007 |
| Identificadores | UUIDv7 (`uuidv7()` de PG 18 y `github.com/google/uuid` en Go) | ADR-008 |
| Errores HTTP | RFC 9457 `application/problem+json` con `code` estable | ADR-009 |
| Email | Outbox transaccional + worker en el mismo binario; puerto `Mailer`, adaptador SMTP con `github.com/wneessen/go-mail`; clasificación de fallos por causa, `last_error` saneado y presupuesto de envío de 20 s | ADR-010, ADR-024, ADR-025, DD-35 |
| Archivos | S3 compatible (MinIO en desarrollo) con `github.com/minio/minio-go/v7` | ADR-011 |
| Tests | `testing` nativo, table-driven; integración con PostgreSQL real vía `testcontainers-go`; contrato con `libopenapi-validator` en un único helper (`internal/testsupport/contract`, séptima tanda); HTTP con `httptest.NewTLSServer` cuando hay cookie | ADR-012, ADR-014 |
| Autorización | Matriz estática rol → permisos (FR-007) en `internal/authz` | ADR-013 |
| Contrato | OpenAPI 3.1 canónico; handlers y DTOs escritos a mano; validación en tests | ADR-014 |
| Frontend servido | SPA embebida en el binario (paquete `web`, `go:embed`), mismo origen | ADR-019 (decisión del usuario) |
| Compresión | gzip solo para la SPA con `github.com/klauspost/compress/gzhttp` (dependencia aprobada por el usuario) | DD-29, ADR-019 |
| Zonas horarias | Base IANA embebida con `time/tzdata` (librería estándar) | DD-27 |
| Logs | `log/slog` (JSON) de la librería estándar | DD-12 |
| Vulnerabilidades de dependencias | `govulncheck` v1.9.0 (`golang.org/x/vuln`) fijado en `tools.mod`; `make vuln` (fuera de `make check`) en el workflow `vulncheck`: bloqueante en cada PR y en `main`, y una corrida diaria | ADR-026 |
| Rate limit | `golang.org/x/time/rate`, en memoria; clave por IP (IPv6 por /64) y, en rutas puntuales, por empresa (DD-48), por usuario (DD-46 (3)) o constante (DD-49) | DD-9, DD-32, DD-46, DD-48, DD-49 |
| Desarrollo local | PostgreSQL 18 + Mailpit + MinIO (`compose.yaml`; MinIO desde `ghcr.io/coollabsio/minio`, fijada por versión y digest, la misma imagen que los tests); **HTTPS local** con un certificado de `mkcert` (herramienta de desarrollo, no dependencia del binario); Vite con *proxy* de `/api` | ADR-010, ADR-011, ADR-019, DD-24, DD-36 |

**Validación del stack**: detecté un repo sin código, con la constitución fijando Go +
PostgreSQL + OpenAPI + monolito modular y las librerías que eligió el usuario. Diseño sobre eso.

**Escala supuesta** (S-3): hasta ~1.000 empresas, ~5 usuarios por empresa, tráfico pico
< 20 req/s, **una sola instancia** del binario. Todo lo que sigue está dimensionado para eso.

**Arquetipo**: API / servicio de recursos, con dos componentes secundarios: un **worker
asíncrono** (outbox de emails: idempotencia, reintentos, estados terminales) y una
**integración** con SMTP y S3 (timeouts y mapeo de errores). Además el binario sirve la SPA
como archivos estáticos embebidos (ADR-019).

---

## 2. Constitution Check

| Principio | Estado | Cómo se cumple / justificación |
|---|:---:|---|
| **I. Simplicidad primero** | ✅ | Se construye solo lo que pide la spec. Registro y aceptación de invitación son una sola pantalla y un solo request. Un único binario (API + worker + SPA). Sin colas externas, sin caché, sin microservicios. Las únicas adiciones fuera del texto literal de la spec son consecuencias necesarias, marcadas y **confirmadas por el usuario**: reemisión de invitación (DD-5), reactivación de usuarios (P-3), los ajustes H-1 a H-11, las cuatro decisiones de la tercera revisión y la defensa de DD-34 (§18). El TLS local es una herramienta de desarrollo (mkcert), no una dependencia del binario. |
| **II. Genérico por configuración** | ✅ | Las plantillas de rubro son **datos** embebidos (catálogo), no código por rubro. 001 define el catálogo mínimo (código y nombre) y el puerto `industrytemplate.Seeder`; el contenido lo define 002 (DD-3), con la restricción heredada R-c de DD-33. |
| **III. Aislamiento entre empresas** | ✅ / ⚠️ | Toda tabla de negocio tiene `tenant_id NOT NULL`, RLS habilitada y **forzada**, política por rol de empresa y filtro explícito en cada query (INV-01 a INV-07). Tests de aislamiento en BD y HTTP (Fases 1 y 8). Ninguna respuesta con datos de una empresa se reutiliza desde la caché del navegador sin revalidar (INV-21, H-2, H-7). El reintento de DD-34 no debilita el aislamiento: solo repite un cambio de rol que falló antes de ejecutar nada, y un `42501` en cualquier otro punto sigue siendo un bug (INV-19, INV-27). ⚠️ **Excepciones justificadas**: (a) `tenants` no tiene `tenant_id` porque *es* la empresa: su política usa `id`; (b) `login_throttles` no tiene `tenant_id` porque se indexa por email **exista o no la cuenta** (anti-enumeración, DD-7): no es dato de negocio ni pertenece a una empresa; solo lo ve el rol `crm_auth`; (c) las queries de roles de sistema viven en cuatro archivos con ruta exacta (§4.4) y se eximen del filtro por empresa una por una, por nombre. |
| **IV. Integridad del dinero** | ✅ (N/A) | 001 no maneja importes. `tenants.base_currency` es ISO 4217 restringido a `ARS`/`USD`. Quedan listas la auditoría append-only (`audit_log`) y la atomicidad por operación (`TxRunner`) que usarán las specs financieras; el checklist de tablas nuevas (`data-model.md` §6) ya prevé tablas inmutables sin `DELETE`. |
| **V. Spec Driven Development** | ✅ / ⚠️ | Plan derivado de `spec.md` y sus Clarificaciones; criterios Dado/Cuando/Entonces trazados a tareas `[T]` (`tasks.md`, tabla de trazabilidad). P-2 a P-5 están **resueltas** por el usuario (§14.2). ⚠️ Queda abierta P-1 (hosting): no bloquea el desarrollo, sí la elección del proveedor de producción. |
| **VI. Tests primero** | ✅ | Todas las fases son TDD. El contrato OpenAPI se valida con tests de contrato sobre cada respuesta de los tests HTTP (ADR-014). El comportamiento de PostgreSQL del que depende DD-34 lo vigila un test de reproducción que corre en `make check`. |
| **VII. Mobile-first** | ✅ | Sesiones con expiración por inactividad, payloads chicos, logo acotado en tamaño (el navegador achica las fotos grandes antes de subir), SPA comprimida con gzip y assets con caché inmutable. PWA servida desde el mismo origen que la API (S-2, ADR-019). |
| **Stack** | ✅ | Go, PostgreSQL, OpenAPI, monolito modular, S3 compatible, React servido por el mismo binario. Librerías registradas como ADR, como pide la constitución (`gzhttp` en ADR-019, aprobada en DD-29). |
| **Convenciones** | ✅ | Documentación en español; tablas, columnas, endpoints, rutas de la SPA e identificadores en inglés con nombres del glosario (`Tenant`, `User`, `Role`, `IndustryTemplate`, `AuditLog`). Fechas `timestamptz` en UTC; `tenants.timezone` para mostrar. Términos nuevos incorporados al glosario (§17). |

Ninguna excepción queda sin justificar: el plan no está bloqueado por la constitución.

---

## 3. Resumen ejecutivo

Un monolito modular en Go con dos módulos de dominio (`tenant` e `identity`) más un paquete
transversal de autorización (`authz`) y una capa de plataforma (`platform/*`). El binario sirve
también la SPA embebida: un mux raíz reparte `/api/` al router chi, `/healthz` y `/readyz` a ops
y todo lo demás al paquete `web`. La autenticación usa sesiones del lado servidor en PostgreSQL
con token opaco en cookie `HttpOnly`, lo que permite que desactivar un usuario corte su acceso en
el siguiente request. El aislamiento se apoya en tres capas: filtro explícito por `tenant_id`,
**RLS forzada con un rol de PostgreSQL por empresa** (cada transacción hace `SET LOCAL ROLE` al
rol de su empresa, y el rol de login no tiene ningún privilegio propio: si alguien se olvida de
cambiar de rol, la query falla en vez de filtrar datos), y tests automáticos que recorren todas
las tablas y todos los endpoints. Los flujos anteriores a conocer la empresa (registro, login,
reset, invitación, worker) usan **roles de sistema** que solo ven columnas de ruteo (`id`,
`tenant_id`, hashes) y luego pasan al rol de la empresa para todo lo demás. Los emails salen por
un outbox transaccional, así que nunca se manda un email de una operación que se deshizo.

---

## 4. Arquitectura

### 4.1 Componentes

```mermaid
graph TB
    subgraph Cliente
        SPA["PWA React<br/>(mismo origen)"]
    end

    subgraph Binario["Binario crm (serve)"]
        MW["Middlewares comunes<br/>IP del cliente, request id, recover,<br/>logging, cabeceras de seguridad,<br/>CrossOriginProtection"]
        ROOT["Mux raíz (internal/app)"]
        API["Router chi /api/<br/>no-store, rate limit"]
        OPS["ops<br/>/healthz /readyz"]
        WEB["paquete web<br/>SPA embebida, CSP, gzip"]
        AUTHN["identity.Authenticate<br/>(resuelve la sesión)"]
        AUTHZ["authz<br/>RequirePermission"]
        TEN["Módulo tenant<br/>registro, datos, logo"]
        IDN["Módulo identity<br/>login, sesiones, reset,<br/>invitaciones, usuarios"]
        TPL["industrytemplate<br/>catálogo + Seeder"]
        AUD["platform/audit"]
        OBX["platform/outbox<br/>Enqueue"]
        WRK["platform/outbox<br/>Dispatcher (goroutine)<br/>+ tareas periódicas"]
        DBP["platform/db<br/>TxRunner + SET LOCAL ROLE"]
        MAIL["platform/mailer<br/>puerto Mailer"]
        OBJ["platform/objectstore<br/>puerto ObjectStorage"]
    end

    PROXY["Proxy TLS del hosting<br/>(P-1, opcional)"]
    PG[("PostgreSQL 18<br/>RLS forzada<br/>rol por empresa")]
    S3[("S3 / MinIO")]
    SMTP[("SMTP / Mailpit")]

    SPA -->|"HTTPS + cookie"| PROXY
    PROXY -->|"X-Forwarded-For"| MW
    MW --> ROOT
    ROOT -->|"/api/"| API
    ROOT -->|"/healthz /readyz"| OPS
    ROOT -->|"todo lo demás"| WEB
    API --> AUTHN --> AUTHZ
    AUTHZ --> TEN
    AUTHZ --> IDN
    API -->|"rutas públicas"| TEN
    API -->|"rutas públicas"| IDN
    OPS --> DBP
    TEN -->|"interfaz AdminOnboarding"| IDN
    TEN --> TPL
    TEN --> OBJ
    TEN --> AUD
    IDN --> AUD
    IDN --> OBX
    TEN --> DBP
    IDN --> DBP
    AUD --> DBP
    OBX --> DBP
    WRK --> DBP
    WRK --> MAIL
    WRK -.->|"PeriodicTask registradas por internal/app"| IDN
    DBP --> PG
    OBJ --> S3
    MAIL --> SMTP
```

**Montaje (DD-22, H-1)**: la SPA **no** se registra en el router chi. `internal/app` arma un
`http.ServeMux` raíz con tres destinos: `/api/` → router chi (con su propio `NotFound` y
`MethodNotAllowed` en problem+json), `GET /healthz` y `GET /readyz` → ops, y `/` (todo lo demás)
→ `web.NewHandler`. Los middlewares comunes (IP del cliente, request id, recover, logging,
cabeceras de seguridad y `CrossOriginProtection`) envuelven al mux raíz, así que aplican a los tres
destinos; los middlewares propios de la API (`Cache-Control: no-store`, rate limit,
autenticación, autorización) viven dentro del router chi. Consecuencias: `chi.Walk` sobre el
router de la API ve **solo** rutas de la API (T-B801 y el test de rutas contra el contrato no
cambian), y un `/api/…` inexistente sigue siendo `404 problem+json`, nunca `index.html`.

Reglas de dependencia entre paquetes (se verifican con `depguard`, ver ADR-001):

- `platform/*` no importa ningún módulo de dominio ni `authz`.
- `authz` e `industrytemplate` solo importan `platform/*`.
- `identity` importa `platform/*` y `authz`. **Nunca importa `tenant`.**
- `tenant` importa `platform/*`, `authz`, `industrytemplate` e `identity` (solo tipos y errores).
  Usa `identity` a través de una interfaz chica que **declara él mismo** (`AdminOnboarding`,
  §11.1); el cableado con `*identity.Service` lo hace `internal/app` (composition root).
- `web` (en la raíz del repo, fuera de `internal/`, porque `go:embed` necesita que `dist` esté bajo
  el paquete) solo importa la librería estándar y `gzhttp`; ningún paquete salvo `internal/app` y
  `cmd/crm` importa `web`.
- Ningún paquete importa el `store` (código sqlc) de otro módulo: un módulo no lee tablas de otro.
  Esto vale también para las queries de sistema (§4.4): la limpieza de tablas de `identity` vive en
  `identity`, y el `Dispatcher` de `platform/outbox` la ejecuta como una `PeriodicTask` que le
  registra `internal/app` (así `platform` no importa dominio).

### 4.2 Roles de PostgreSQL (resumen; detalle en `data-model.md` §3 y ADR-005)

| Rol | LOGIN | Para qué | Privilegios |
|---|:---:|---|---|
| `crm_owner` | sí | Dueño del esquema; lo usa **solo** `crm migrate` | Dueño de tablas y funciones de `app`. Sin `BYPASSRLS` (la RLS forzada también lo alcanza) |
| `crm_app` | sí | Rol de login del pool en runtime | **Ninguno** sobre tablas. Miembro `SET TRUE, INHERIT FALSE` de los roles de sistema y de cada rol de empresa |
| `crm_tenant` | no | Rol grupo con los privilegios DML sobre tablas de empresa | `SELECT, INSERT` por defecto (`ALTER DEFAULT PRIVILEGES`); `UPDATE`/`DELETE` explícitos por tabla |
| `crm_t_<uuid hex>` | no | Un rol por empresa | Miembro `INHERIT TRUE, SET FALSE` de `crm_tenant`. Sin `BYPASSRLS`, no es dueño de nada |
| `crm_auth` | no | Flujos previos a conocer la empresa (login, sesión, tokens) | Solo columnas de ruteo (ver §4.4) + `login_throttles` |
| `crm_worker` | no | Worker de outbox, limpieza y listado de empresas para reaprovisionar | Solo columnas de cola de `outbox_messages`; `DELETE` de filas vencidas; `SELECT (id)` de `tenants` |
| `crm_signup` | no | Registro de empresa | Solo `EXECUTE` de `provisioning.provision_tenant_role(uuid)` |
| `crm_provisioner` | no | Dueño de la función `SECURITY DEFINER` que crea roles | `CREATEROLE`; `ADMIN` sobre `crm_tenant` |

### 4.3 Cómo corre una transacción de empresa

Toda operación de negocio corre dentro de `TxRunner.InTenantTx(ctx, tenantID, fn)`, que:

1. Toma una conexión del pool (conectada como `crm_app`) y abre `BEGIN`.
2. Cambia de rol: en **un solo viaje de red** manda la lectura de catálogo de DD-34
   (`SELECT 1 FROM pg_catalog.pg_auth_members LIMIT 0`) y `SET LOCAL ROLE crm_t_<hex>`
   (identificador derivado solo del UUID y saneado con `pgx.Identifier`). `SET LOCAL` se revierte
   solo al `COMMIT`/`ROLLBACK`, así que la conexión vuelve al pool como `crm_app` sin privilegios.
   Si **este** cambio inicial falla con `42501`, hace `ROLLBACK` y repite la transacción completa
   **una sola vez** (DD-34, INV-27); si vuelve a fallar, devuelve `db.ErrPrivilege`.
3. Ejecuta `fn`; todas las queries sqlc reciben además `tenant_id` como parámetro explícito.
4. `COMMIT` si `fn` devuelve `nil`; `ROLLBACK` en cualquier otro caso (incluido *panic*).

La misma función privada de cambio de rol (con la lectura de catálogo) la usan `InSystemTx`,
`Tx.AsTenant` y `Tx.AsSystem`, pero **sin** reintento.

Las políticas RLS no nombran roles: comparan `tenant_id` con `app.current_tenant_id()`, una
función que devuelve el UUID codificado en `current_user` si sigue el patrón `crm_t_<32 hex>`, o
`NULL` en cualquier otro caso (roles de sistema, `crm_owner`). Consecuencia deliberada: **cambiar
la estrategia de aislamiento (p. ej. a la alternativa con variable de sesión) solo cambia esa
función y `InTenantTx`**; las políticas y las queries quedan igual (ADR-005, reversibilidad).

### 4.4 Flujos previos a conocer la empresa (y por qué no son un bypass)

Patrón único: **fase 1** con un rol de sistema que solo resuelve *a qué empresa* pertenece algo,
viendo únicamente columnas de ruteo; **fase 2** con el rol de esa empresa para leer o escribir
cualquier dato de negocio, bajo RLS. Ambas fases pueden ir en la misma transacción: el `Tx`
permite `AsSystem` → `AsTenant`, pero **nunca dos empresas distintas en una transacción**
(INV-03).

| Flujo | Rol de fase 1 | Qué ve en fase 1 | Qué pasa en fase 2 (rol de empresa) | Por qué no es bypass |
|---|---|---|---|---|
| Registro | `crm_signup` | Nada (solo puede ejecutar la función de aprovisionamiento) | Crea el rol, `SET LOCAL ROLE` al rol nuevo e inserta empresa, admin, token, outbox, sesión y auditoría | Todas las escrituras pasan por la RLS de la empresa nueva |
| Resolución de sesión (cada request) | `crm_auth` | `sessions(id, tenant_id, token_hash)` | Valida revocación, vencimiento y estado del usuario; carga rol | La validación y los datos del usuario se leen bajo RLS |
| Login | `crm_auth` | `users(id, tenant_id, email)`, `login_throttles` | Lee hash, estado y rol; crea sesión; audita | `crm_auth` no puede leer `password_hash`, `name`, `role` ni `status` (privilegios por columna) |
| Pedir reset | `crm_auth` | `users(id, tenant_id, email)` | Según el estado: token de reset, reemisión de invitación (DD-20) o nada | Idem |
| Confirmar reset, verificar email, ver/aceptar invitación | `crm_auth` | `user_tokens(id, tenant_id, token_hash, purpose)` | Valida vencimiento/uso, escribe | Vencimiento, uso y usuario se validan bajo RLS |
| Worker de outbox | `crm_worker` | `outbox_messages(id, tenant_id, status, next_attempt_at, created_at)` pendientes; si la fase 2 falla, **aplaza** el mensaje moviendo solo `next_attempt_at`, en otra transacción (ADR-024 §6) | Lee destinatario y payload, envía, marca | Destinatario y contenido solo bajo RLS; el aplazamiento no lee ni escribe nada más |
| Limpieza periódica | `crm_worker` | Filas **vencidas** de `sessions`, `user_tokens` (salvo la invitación abierta de un invitado, DD-25), `outbox_messages` terminales, `login_throttles` | — | La política de `DELETE` solo alcanza filas vencidas |
| Reaprovisionar roles (ops) | `crm_worker` + `crm_signup` | `tenants(id)` | — | No toca datos de negocio |

**Rutas exactas de las queries de sistema** (las únicas que pueden omitir el filtro por
`tenant_id`; T-B112 exime **por ruta exacta y por nombre de query**: dentro de estos archivos solo se
saltean las queries sqlc listadas por nombre en `queryrules.DefaultExceptions`, cada una con su motivo;
cualquier otra query del archivo se revisa como las demás, y un nombre listado que no existe es
violación. Un archivo con el mismo nombre en otro lugar también es violación. Corrección de la revisión
del PR fdelillo/crm#7, 2026-09-30):

| Archivo | Rol | Qué contiene | Tareas |
|---|---|---|---|
| `internal/identity/store/auth_lookup.sql` | `crm_auth` | Fase 1 de login, pedido de reset, resolución de sesión y tokens (por igualdad exacta sobre una columna única); lecturas y escrituras de `login_throttles` | T-B308, T-B403, T-B503, T-B505, T-B605 |
| `internal/identity/store/cleanup.sql` | `crm_worker` | `DELETE` de filas vencidas de `sessions`, `user_tokens` y `login_throttles` (las políticas de `data-model.md` §3.4 acotan qué filas) | T-B902 |
| `internal/platform/outbox/store/worker.sql` | `crm_worker` | Tomar mensajes pendientes (`FOR UPDATE SKIP LOCKED`), aplazar un mensaje pendiente (`DeferMessage`, ADR-024 §6), limpiar mensajes terminales de `outbox_messages` y contar los pendientes con la fecha del más viejo (`PendingStats`, métricas de §12.1; duodécima tanda) | T-B212, T-B902, T-B904 |
| `internal/tenant/store/provisioning.sql` | `crm_worker` y `crm_signup` | `SELECT id FROM app.tenants` (reaprovisionamiento), los conteos del inventario de roles (`CountTenants` y `CountTenantsWithoutRole`, métricas `tenants_total` y `tenant_roles_missing`; `CountTenantRoles` solo lee `pg_catalog`; duodécima tanda) y la llamada a `provisioning.provision_tenant_role` (registro y reaprovisionamiento) | T-B304, T-B904, T-B907 |

Regla: cada módulo guarda las queries de sistema **sobre sus propias tablas** (ADR-001). Agregar
un archivo a esta tabla (p. ej. en una spec futura) es una decisión de diseño que actualiza esta
sección, `data-model.md` §3.4 y la lista de excepciones de T-B112 en el mismo cambio. Agregar una
query a uno de estos archivos exige agregar su nombre y su motivo a la excepción en el mismo cambio:
así la exención se revisa junto con la query (p. ej. un `SELECT id, email FROM app.users` sin filtro
en `auth_lookup.sql` no queda eximido por estar en ese archivo).

**Riesgo residual declarado**: un bug en una de las queries de fase 1 de `crm_auth` podría
listar `(id, tenant_id, email)` de usuarios de todas las empresas. Se acota con: queries de
fase 1 en un archivo propio (`identity/store/auth_lookup.sql`), todas por igualdad exacta sobre
una columna única, y un test que fija el conjunto de privilegios por columna de cada rol de
sistema (T-B109). La alternativa más fuerte (funciones `SECURITY DEFINER` por lookup) se evaluó
y se descartó por complejidad (research R-04b).

### 4.5 Flujos principales

#### Registro de empresa (Historia 1, FR-001, FR-002)

```mermaid
sequenceDiagram
    autonumber
    actor V as Visitante
    participant H as tenant HTTP
    participant S as tenant.Service
    participant I as identity (AdminOnboarding)
    participant DB as PostgreSQL
    participant W as Outbox worker

    V->>H: POST /api/v1/auth/signup
    H->>H: rate limit por IP (cuenta éxitos y rechazos) y validación del payload
    H->>S: Register(cmd)
    S->>S: zona horaria desconocida se reemplaza por la default (DD-27)
    S->>S: hash argon2id de la contraseña (fuera de la transacción)
    S->>DB: BEGIN, SET LOCAL lock_timeout 2s y SET LOCAL ROLE crm_signup
    S->>DB: SELECT provisioning.provision_tenant_role(tenant_id)
    alt otro registro tiene el lock de crm_tenant por más de 2 s
        DB-->>S: 55P03 lock_not_available
        S->>DB: ROLLBACK (no queda nada, ni el rol)
        H-->>V: 503 code service_unavailable y Retry-After 2 (DD-33)
    else lock obtenido
        S->>DB: SET LOCAL ROLE crm_t_HEX (rol recién creado)
        S->>DB: INSERT tenants
        S->>I: CreateFirstAdmin(tx, datos del admin)
        I->>DB: INSERT users (role admin, status active)
        alt email ya registrado en cualquier empresa
            DB-->>I: unique_violation en users_email_key
            I-->>S: ErrEmailTaken
            S->>DB: ROLLBACK (deshace empresa, usuario y también el rol)
            H-->>V: 409 code email_already_registered y suggested_action password_reset
        else email libre
            S->>DB: Seeder.Seed(plantilla) e INSERT user_tokens (verificación)
            S->>DB: INSERT outbox_messages (email de verificación)
            S->>DB: INSERT sessions y audit_log tenant.registered
            S->>DB: COMMIT (libera el lock de crm_tenant)
            H-->>V: 201 SessionInfo + Set-Cookie __Host-crm_session
        end
    end
    W->>DB: toma el mensaje pendiente (después del COMMIT)
    W->>W: envía por SMTP el enlace de verificación
```

El `409` dice explícitamente que ya existe un usuario con ese email y ofrece recuperar la
contraseña (P-4, DD-19, DD-21). No incluye empresa, nombre ni estado de la cuenta, y es el mismo
cualquiera sea el estado del usuario existente (`invited`, `active`, `disabled`). Desde la llamada
a `provision_tenant_role` hasta el `COMMIT` no hay ninguna E/S de red (INV-26, DD-33). El
`SET LOCAL ROLE` al rol recién creado corre en la **misma** conexión que lo creó, así que no le
afecta el problema de DD-34; el siguiente request (`GET /me`, en otra conexión) sí.

#### Primer uso de una empresa recién aprovisionada desde otra conexión (DD-34)

```mermaid
sequenceDiagram
    autonumber
    participant A as Conexión A (registro)
    participant DB as PostgreSQL
    participant B as Conexión B (InTenantTx)

    A->>DB: provision_tenant_role (GRANT crm_t_HEX TO crm_app) y COMMIT
    B->>DB: BEGIN
    B->>DB: un solo viaje con SELECT 1 FROM pg_auth_members LIMIT 0 y SET LOCAL ROLE crm_t_HEX
    alt la lectura de catálogo procesó la invalidación (caso normal)
        DB-->>B: OK
        B->>DB: fn(ctx, tx) y COMMIT
    else 42501 permission denied to set role
        DB-->>B: 42501
        B->>DB: ROLLBACK (todavía no se ejecutó nada de fn)
        B->>B: log WARN event set_role_retry y set_role_retry_total más 1
        B->>DB: BEGIN y el mismo viaje de nuevo (único reintento)
        alt el reintento funciona
            B->>DB: fn(ctx, tx) y COMMIT
        else vuelve a fallar
            B->>DB: ROLLBACK
            B-->>B: db.ErrPrivilege envuelto con el rol (500, INV-19)
        end
    end
```

#### Inicio de sesión con bloqueo (Historia 2, escenarios 1 y 2; FR-003, FR-008)

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant H as identity HTTP
    participant S as identity.Service
    participant P as PasswordHasher
    participant DB as PostgreSQL

    U->>H: POST /api/v1/auth/login
    H->>H: rate limit por IP
    H->>S: Login(email, password, ip, user agent)
    S->>P: Acquire, reserva un cupo antes de tomar una conexión (DD-45)
    S->>DB: BEGIN y SET LOCAL ROLE crm_auth
    S->>DB: SELECT login_throttles por email_hmac FOR UPDATE
    alt locked_until en el futuro
        S->>DB: COMMIT
        H-->>U: 429 code login_locked + Retry-After
    else sin bloqueo vigente
        S->>DB: SELECT id, tenant_id FROM users WHERE email
        alt email inexistente
            S->>P: Verify contra hash ficticio (mismo costo)
            S->>DB: registrar fallo y bloquear 15 min si llega a 5
            S->>DB: COMMIT
            H-->>U: 401 code invalid_credentials
        else email existente
            S->>DB: SET LOCAL ROLE crm_t_HEX
            S->>DB: SELECT password_hash, status, role
            S->>P: Verify(password, hash)
            alt contraseña incorrecta o usuario invitado
                S->>DB: audit_log auth.login_failed
                S->>DB: SET LOCAL ROLE crm_auth y registrar fallo
                S->>DB: COMMIT
                H-->>U: 401 code invalid_credentials
            else contraseña correcta y usuario desactivado
                S->>DB: audit_log auth.login_rejected_disabled
                S->>DB: COMMIT
                H-->>U: 403 code account_disabled
            else contraseña correcta y usuario activo
                S->>DB: INSERT sessions y audit_log auth.login_succeeded
                S->>DB: SET LOCAL ROLE crm_auth y borrar login_throttles
                S->>DB: COMMIT
                H-->>U: 200 SessionInfo + Set-Cookie
            end
        end
    end
```

El quinto fallo seguido responde `401` y deja `locked_until = now + 15 min`; el sexto intento
(con cualquier contraseña) recibe `429`. El comportamiento es **idéntico** exista o no el email
(DD-7). Aunque el registro ahora confirma la existencia de un email, el login **se mantiene no
enumerable** por defensa en profundidad (DD-19). La fila de `login_throttles` se toma con
`FOR UPDATE`: intentos concurrentes contra el mismo email se serializan y el límite de 5 es exacto.
El cupo del hasher se reserva **antes** de abrir la transacción y la derivación usa ese cupo (DD-45,
INV-36): ningún login espera el semáforo con una conexión del pool tomada.

#### Recuperación de contraseña (Historia 2, escenario 3; FR-004)

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant H as identity HTTP
    participant S as identity.Service
    participant DB as PostgreSQL
    participant W as Outbox worker

    U->>H: POST /api/v1/auth/password-reset (email)
    H->>S: RequestPasswordReset(email)
    alt sin cupo por email (DD-9)
        S->>S: vuelve sin abrir la transacción
    else con cupo
        S->>DB: BEGIN, SET LOCAL ROLE crm_auth, buscar usuario por email
        alt email inexistente
            S->>S: no hace nada más
        else email registrado
            S->>DB: SET LOCAL ROLE crm_t_HEX, leer el usuario FOR NO KEY UPDATE (estado, DD-40)
            alt usuario activo
                S->>DB: revocar tokens de reset previos e INSERT user_tokens (1 h)
                S->>DB: INSERT outbox_messages (email con enlace de reset) y auditoría
            else usuario invitado
                S->>DB: reemitir invitación (token 7 días), outbox con enlace de invitación y auditoría
            else usuario desactivado
                S->>S: no escribe nada
            end
        end
        S->>DB: COMMIT
    end
    H-->>U: 202 siempre (mismo cuerpo en todos los casos)
    W->>U: email con enlace de un solo uso

    U->>H: POST /api/v1/auth/password-reset/confirm (token, nueva contraseña)
    H->>S: ConfirmPasswordReset(token, password)
    S->>DB: BEGIN, SET LOCAL ROLE crm_auth, buscar token por hash
    alt token inexistente, vencido, usado o revocado
        S->>DB: ROLLBACK
        H-->>U: 400 code token_invalid
    else token válido
        S->>DB: SET LOCAL ROLE crm_t_HEX
        S->>DB: UPDATE users password_hash y marcar token usado
        S->>DB: revocar todas las sesiones del usuario y audit_log
        S->>DB: SET LOCAL ROLE crm_auth y borrar login_throttles del email
        S->>DB: COMMIT
        H-->>U: 204 (el usuario inicia sesión con la nueva contraseña)
    end
```

El caso "usuario invitado" existe porque el `409` del registro ahora sugiere "recuperar la
contraseña" a cualquiera cuyo email ya exista, incluido quien todavía no aceptó su invitación
(DD-20).

#### Invitación y aceptación (Historia 3, escenarios 1 y 2; FR-005, FR-008)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    actor O as Invitado
    participant H as identity HTTP
    participant Z as authz
    participant S as identity.Service
    participant DB as PostgreSQL

    A->>H: POST /api/v1/users/invitations (email, role)
    H->>Z: RequirePermission settings.manage
    alt el usuario es Operador
        Z-->>A: 403 code forbidden
    else sin cupo de invitaciones de la IP o de la empresa, en ese orden (DD-48)
        H-->>A: 429 code rate_limited y Retry-After
    else es Administrador
        H->>S: Invite(principal, email, role)
        S->>DB: BEGIN, SET LOCAL ROLE crm_t_HEX y lock de tenants (FOR NO KEY UPDATE, DD-40)
        S->>DB: releer sesión y actor bajo el lock (DD-44)
        alt sesión revocada o vencida, o actor no activo
            H-->>A: 401 code unauthenticated
        else actor sin settings.manage
            H-->>A: 403 code forbidden
        else email del actor sin verificar (DD-46)
            H-->>A: 403 code email_not_verified
        else email ya es usuario activo o desactivado, o existe en otra empresa
            DB-->>S: usuario existente o unique_violation
            H-->>A: 409 code email_taken
        else email ya invitado en esta empresa
            S->>DB: revocar token anterior, nuevo token 7 días, outbox, audit user.invitation_reissued
            S->>DB: si el rol pedido es otro, UPDATE role y audit user.role_changed (DD-26)
            H-->>A: 200 User (status invited, rol pedido)
        else email libre
            S->>DB: INSERT users (status invited), token 7 días, outbox, audit user.invited
            S->>DB: COMMIT
            H-->>A: 201 User (status invited)
        end
    end

    O->>H: POST /api/v1/auth/invitations/preview (token)
    H-->>O: 200 nombre de la empresa, email y rol
    O->>H: POST /api/v1/auth/invitations/accept (token, nombre, contraseña)
    H->>S: AcceptInvitation(...)
    S->>DB: BEGIN, crm_auth busca token, luego SET LOCAL ROLE crm_t_HEX
    alt token inválido, vencido o usuario ya no invitado
        H-->>O: 400 code token_invalid
    else token válido
        S->>DB: UPDATE users (active, nombre, hash, email verificado)
        S->>DB: marcar token usado, INSERT sessions, audit user.invitation_accepted
        S->>DB: COMMIT
        H-->>O: 201 SessionInfo + Set-Cookie
    end
```

#### Desactivación con cierre de sesiones (Historia 3, escenarios 3 y 4)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    actor X as Usuario desactivado
    participant M as identity.Authenticate
    participant H as identity HTTP
    participant S as identity.Service
    participant DB as PostgreSQL

    A->>M: POST /api/v1/users/{id}/deactivate (cookie)
    M->>DB: resolver sesión (crm_auth) y validarla (rol de empresa)
    M->>H: principal admin en el contexto
    H->>S: Deactivate(principal, id)
    S->>DB: BEGIN, SET LOCAL ROLE crm_t_HEX
    S->>DB: SELECT tenants WHERE id FOR NO KEY UPDATE (serializa cambios de admins, DD-40)
    Note over S,DB: DD-44 relee sesión y actor bajo ese lock y responde 401 o 403 si ya no lo autorizan
    S->>DB: SELECT users WHERE tenant_id AND id FOR NO KEY UPDATE
    alt no existe en esta empresa (incluye ids de otra empresa)
        H-->>A: 404 code not_found
    else es el último Administrador activo
        S->>DB: ROLLBACK
        H-->>A: 409 code last_admin
    else desactivable
        S->>DB: UPDATE users status disabled
        S->>DB: UPDATE sessions SET revoked_at WHERE user_id (todas)
        S->>DB: revocar tokens pendientes y audit_log user.deactivated
        S->>DB: COMMIT
        H-->>A: 200 User (status disabled)
    end

    X->>M: cualquier request con su cookie anterior
    M->>DB: sesión revocada o usuario no activo
    M-->>X: 401 code unauthenticated y cookie borrada
```

La **reactivación** (P-3, confirmada) sigue el mismo patrón: `RequirePermission(settings.manage)`,
lock de `tenants` (`FOR NO KEY UPDATE`, DD-40), búsqueda del usuario con `FOR NO KEY UPDATE` (`404` si no es de la empresa), transición según la tabla
de §4.6 (`409 invalid_state` si no está `disabled`), y auditoría `user.reactivated` en la misma
transacción. Las sesiones revocadas al desactivar **no** se reabren. Las cuatro operaciones (invitar,
cambiar rol, desactivar y reactivar) releen la sesión y al actor después del lock de la empresa y
antes de buscar al usuario (DD-44, INV-35).

#### Subida del logo (Historia 4; DD-11, DD-31)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant H as tenant HTTP
    participant S as tenant.Service
    participant O as ObjectStorage
    participant DB as PostgreSQL

    A->>H: PUT /api/v1/tenant/logo (multipart, parte file)
    H->>H: MaxBytesReader de 2162688 bytes y MultipartReader
    alt cuerpo o archivo sobre el límite
        H-->>A: 413 code payload_too_large (deja de leer)
    else falta la parte file o hay partes inesperadas
        H-->>A: 422 file required o 400 malformed_request
    else archivo leído (hasta 2097152 bytes en memoria)
        H->>S: SetLogo(principal, bytes)
        S->>S: firma PNG o JPEG, DecodeConfig hasta 2000 x 2000 y decodificación completa
        alt tipo no permitido
            H-->>A: 415 code unsupported_media_type
        else imagen ilegible o dimensiones excedidas
            H-->>A: 422 file invalid_value
        else válida
            S->>O: Put(clave nueva) antes de la transacción
            S->>DB: BEGIN, LockTenant FOR NO KEY UPDATE (lee la clave anterior), UPDATE tenants logo, audit tenant.logo_updated, COMMIT
            alt COMMIT confirmado
                S->>O: Delete(clave anterior) con WithoutCancel y 5 s, si falla WARN
                H-->>A: 200 Tenant
            else falla la función de la transacción (ROLLBACK seguro)
                S->>O: Delete(clave nueva) con WithoutCancel y 5 s
                H-->>A: error según 9.2
            else falla el COMMIT (resultado incierto, DD-42)
                S->>DB: otra transacción con LockTenant, WithoutCancel y 5 s
                alt la fila tiene la clave nueva
                    S->>O: Delete(clave anterior)
                    H-->>A: 200 Tenant
                else la fila tiene otra clave o ninguna
                    S->>O: Delete(clave nueva)
                    H-->>A: error según 9.2
                else la relectura falla
                    S->>S: no borra nada, log WARN logo_commit_uncertain
                    H-->>A: error según 9.2
                end
            end
        end
    end
```

#### Cliente que corta la conexión a mitad de un request (§9.2, R-27)

```mermaid
sequenceDiagram
    autonumber
    actor C as Cliente
    participant H as handler
    participant S as servicio
    participant DB as PostgreSQL

    C->>H: request
    H->>S: operación con r.Context()
    S->>DB: query
    C-->>H: cierra la conexión (el contexto se cancela)
    DB-->>S: context.Canceled
    S-->>H: db.ErrCanceled (la transacción hizo ROLLBACK)
    alt r.Context().Err() distinto de nil
        H->>H: no escribe respuesta; log INFO event client_canceled status 499
    else la cancelación vino de otro lado (apagado del proceso)
        H-->>C: 503 code service_unavailable
    end
```

### 4.6 Máquinas de estado

#### Estado del usuario (`users.status`)

```mermaid
stateDiagram-v2
    [*] --> active : registro de empresa (primer Administrador)
    [*] --> invited : Administrador invita
    invited --> invited : Administrador reinvita (puede cambiar el rol) o el invitado pide reset
    invited --> active : invitado acepta con token válido
    invited --> disabled : Administrador desactiva
    active --> disabled : Administrador desactiva (no es el último Administrador activo)
    disabled --> active : Administrador reactiva y el usuario tiene contraseña
    disabled --> invited : Administrador reactiva y el usuario nunca tuvo contraseña (invitación nueva)
```

- El **rol** (`admin`/`operator`) es ortogonal al estado. Se puede cambiar en usuarios `invited` y
  `active` (con `PUT /users/{id}/role` o, para `invited`, reinvitando con otro rol); en `disabled`
  responde `409 invalid_state` (DD-26). Bajar a Operador al último Administrador **activo** se
  rechaza con `409 last_admin` (INV-10); los invitados no cuentan como Administradores activos.
- Entrar a `disabled` revoca en la misma transacción todas las sesiones y los tokens pendientes
  (INV-11). Salir de `disabled` (reactivar) no reabre sesiones: el usuario vuelve a iniciar
  sesión.
- Toda transición la ejecuta un Administrador y queda auditada (`user.invited`,
  `user.invitation_reissued`, `user.invitation_accepted`, `user.deactivated`,
  `user.reactivated`, `user.role_changed`); la reemisión disparada por un pedido de reset se audita
  con actor `NULL`.
- No hay estado terminal ni borrado: los usuarios no se eliminan (la auditoría los referencia).
- La tabla de transiciones (`estado × acción → estado | error`) vive en `identity/user.go` y es
  la única fuente de verdad en el código (T-B605).

#### Estado de una invitación (derivado de `users.status` + `user_tokens`)

```mermaid
stateDiagram-v2
    [*] --> pending : Administrador invita o reactiva sin contraseña (token 7 días)
    pending --> accepted : invitado acepta con token válido
    pending --> expired : pasan 7 días sin aceptar
    pending --> superseded : reinvitación del Administrador o pedido de reset del invitado
    expired --> superseded : reinvitación del Administrador o pedido de reset del invitado
    pending --> revoked : Administrador desactiva al usuario invitado
    expired --> revoked : Administrador desactiva al usuario invitado
    superseded --> [*]
    revoked --> [*]
    accepted --> [*]
```

No hay tabla `invitations`: la spec modela "invitado" como estado del `User`, y la invitación es
el token de propósito `invitation` (DD-1). Una invitación vencida no cambia de fila: su estado se
deriva de `expires_at`, y se conserva mientras el usuario siga invitado para que la API pueda
informar cuándo venció (`User.invitation_expires_at`, DD-25). Reinvitar crea una invitación nueva
(DD-5, DD-20).

#### Estado de un mensaje del outbox

```mermaid
stateDiagram-v2
    [*] --> pending : se encola en la transacción de la operación
    pending --> sent : SMTP acepta el mensaje
    pending --> pending : error recuperable (reintento con backoff), aplazado por un fallo del Dispatcher o apagado a mitad del envío
    pending --> failed : rechazo del destinatario, bug de plantilla o payload, o se agotan los intentos
    sent --> [*]
    failed --> [*]
```

Un apagado a mitad del envío (`context.Canceled`) deja el mensaje exactamente como estaba:
`pending`, sin sumar `attempts` ni mover `next_attempt_at` (§9.4). Un **aplazamiento** (falla
`AsTenant`, `GetMessage` o el marcado; ADR-024 §6) solo mueve `next_attempt_at`: no suma
`attempts` ni escribe `last_error`, porque no hubo intento de entrega. Qué es "error recuperable",
"rechazo del destinatario" o "bug" lo define ADR-024 §1 (aplicado en §9.4).

---

## 5. Invariantes del diseño

Propiedades que se rompen **sin que falle la compilación**. Cada una tiene al menos un test que
la vigila.

| ID | Invariante | Dónde vive | Test |
|---|---|---|---|
| INV-01 | Toda tabla del esquema `app` tiene RLS **habilitada y forzada**. Toda tabla con columna `tenant_id` la tiene `NOT NULL` y tiene la política `tenant_isolation` (`tenant_id = app.current_tenant_id()`, `USING` y `WITH CHECK`). | Migraciones | T-B107, T-B110 |
| INV-02 | `crm_app` no tiene ningún privilegio sobre tablas: toda query fuera de `InTenantTx`/`InSystemTx` falla con `permission denied` (falla cerrada). | Bootstrap + migraciones | T-B103, T-B107 |
| INV-03 | Una transacción se asocia como máximo a **una** empresa: `Tx.AsTenant` con otra empresa devuelve `ErrTenantAlreadyBound`. `SET ROLE` solo existe como `SET LOCAL` dentro de `platform/db`. | `platform/db` | T-B103, T-B011 |
| INV-04 | Toda query sqlc sobre una tabla de empresa filtra por `tenant_id` con parámetro explícito, además de la RLS. Las únicas excepciones son las queries listadas por nombre de los cuatro archivos de §4.4 (ruta exacta). | `*/store/*.sql` | T-B112, T-B804 |
| INV-05 | Los roles de sistema solo tienen privilegios sobre las columnas de ruteo declaradas en `data-model.md` §3.4; nunca sobre columnas de negocio. | Migraciones | T-B109 |
| INV-06 | Ningún rol de runtime tiene `BYPASSRLS`, `SUPERUSER` ni es dueño de tablas. Solo `crm_owner` es dueño, y no se usa en runtime. | Bootstrap + función de aprovisionamiento | T-B101, T-B107 |
| INV-07 | Toda FK entre tablas de empresa es **compuesta** con `tenant_id` (`(tenant_id, user_id) → users(tenant_id, id)`): la base impide referencias entre empresas. | Migraciones | T-B108 |
| INV-08 | Las vistas se crean con `security_invoker = true`. Las únicas funciones `SECURITY DEFINER` viven en el esquema `provisioning`, con `search_path` fijo y `EXECUTE` revocado a `PUBLIC`. | Migraciones | T-B107 |
| INV-09 | Tokens de sesión y de un solo uso se guardan solo como SHA-256; el valor en claro existe únicamente en la cookie o en el email. El payload del outbox se borra al pasar a `sent` o `failed` (lo obliga un `CHECK`). | `identity`, `outbox` | T-B205, T-B211, T-B307 |
| INV-10 | Cada empresa tiene siempre al menos un Administrador **activo**. Toda operación de administración de usuarios (invitar, reinvitar con o sin cambio de rol, cambio de rol, desactivación, reactivación) empieza con `SELECT id FROM app.tenants WHERE id = $1 FOR NO KEY UPDATE` y recién después bloquea al usuario, también con `FOR NO KEY UPDATE`: orden empresa → usuario → tokens (DD-40). Las filas de `tenants` y de `users` nunca se bloquean con `FOR UPDATE`, ni en estas queries ni en otras: chocaría con el `FOR KEY SHARE` con que PostgreSQL verifica cada FK hacia esas tablas y produciría deadlocks con login, reset, verificación y cierre de sesión. Esos flujos no toman el lock de la empresa (no pueden bajar la cuenta); la aceptación de invitación tampoco lo necesita y, si lo toma, lo toma antes que al usuario. | `identity.Service` | T-B601, T-B603, T-B604 (con concurrencia y la regresión de DD-40) |
| INV-11 | Pasar un usuario a `disabled` revoca en la **misma transacción** todas las sesiones y tokens pendientes que existen al desactivar; la resolución de sesión verifica en cada request que el usuario siga `active`. Una sesión creada por un login concurrente que leyó `active` antes de la desactivación puede quedar sin revocar (riesgo aceptado, DD-41): no autentica mientras el usuario no esté `active`. | `identity` | T-B307, T-B604 (desactivar con sesiones y tokens, desactivar un invitado, R4, R5), T-B802 (cookie de un desactivado con la sesión sin revocar, por HTTP) |
| INV-12 | La autorización por permiso se decide **antes** de buscar el recurso y no depende de su existencia. Un recurso de otra empresa responde `404`, nunca `403`. | `authz`, handlers | T-B207, T-B801, T-B802 |
| INV-13 | Login y pedido de reset responden igual (status, cuerpo, bloqueo y costo de hash) exista o no el email, y cualquiera sea su estado. Se mantiene aunque el registro confirme la existencia de un email (DD-19). El tiempo de respuesta **del pedido de reset** no está cubierto: depende del estado de la cuenta y se acepta como riesgo residual (DD-39, R-7). El del login sí, porque lo domina el costo de hash (`VerifyDummy`). | `identity.Service` | T-B402, T-B404, T-B501, T-B506 |
| INV-14 | El registro es atómico: rol de PostgreSQL, empresa, admin, configuración de plantilla, token, outbox, sesión y auditoría se crean todos o ninguno. | `tenant.Service` | T-B303 |
| INV-15 | `audit_log` es append-only: el rol de empresa solo tiene `SELECT, INSERT`. | Migraciones | T-B107, T-B209 |
| INV-16 | Ningún email se envía dentro del request: toda notificación se encola en el outbox dentro de la transacción de la operación. | `identity`, `outbox` | T-B211, T-B303, T-B601 |
| INV-17 | La base nunca referencia un objeto de logo inexistente: se sube a S3 **antes** del `COMMIT`; el objeto anterior se borra solo **después** de un `COMMIT` confirmado, y el nuevo solo si es seguro que la fila no lo referencia (`ROLLBACK` seguro, o relectura **con lock** después de un `COMMIT` de resultado incierto; DD-42, décima tanda). Ante la duda, el objeto queda huérfano: un huérfano se acepta, una referencia rota no. | `tenant.Service` | T-B703 |
| INV-18 | Los tests de integración se conectan como `crm_app`, nunca como superusuario (un superusuario ignora la RLS y haría pasar los tests de aislamiento en falso). | `internal/testsupport/pgtest` | T-B009 |
| INV-19 | Una violación de RLS o de privilegio (`SQLSTATE 42501`) es un bug: se responde `500`, se loguea con `level=ERROR` y `security_event=rls_violation`, nunca se traduce a `403`/`404`. La única excepción acotada es el reintento de INV-27. Precisión (duodécima tanda): `/readyz`, cuyo contrato solo tiene `200` y `503`, responde `503` ante un `42501` (la instancia queda no lista, nunca lista), con el mismo log `ERROR` y `security_event=rls_violation`. | `platform/db`, `platform/httpx`, `internal/app` (`/readyz`) | T-B105, T-B903 |
| INV-20 | El `409 email_already_registered` del registro nunca incluye datos de la cuenta existente (empresa, nombre, estado, fechas) y es idéntico byte a byte (salvo `instance`) cualquiera sea el estado del usuario existente. | `tenant` HTTP | T-B305 |
| INV-21 | Ninguna respuesta con datos de una empresa se reutiliza desde la caché del navegador sin preguntarle al servidor: todo `/api/v1` lleva `Cache-Control: no-store`, salvo `GET /tenant/logo`, que lleva `private, no-cache` con un `ETag` distinto por objeto (y por lo tanto por empresa). | Router chi, `tenant` HTTP | T-B203, T-B705, T-B801 |
| INV-22 | Una ruta bajo `/api/` nunca llega al handler de la SPA (un `/api/…` inexistente es `404 problem+json`), y la SPA nunca queda registrada en el router chi. | `internal/app` (mux raíz) | T-B004, T-F007 |
| INV-23 | La cookie de sesión se emite **siempre** como `__Host-crm_session` con `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/` y sin `Domain`, en todos los entornos: no existe configuración que la emita de otra forma, y `APP_BASE_URL` siempre es `https://` (DD-24). | `platform/config`, `identity` HTTP | T-B002, T-B305, T-B404 |
| INV-24 | Ningún logo guardado supera 2 097 152 bytes ni 2000×2000 px, ni es de otro tipo que PNG o JPEG, y su imagen se puede decodificar entera (desde el 2027-01-01, para los logos que se suben), lo haya subido la SPA u otro cliente: el servidor valida por sí mismo y no depende de que el navegador haya achicado o vuelto a codificar la imagen (DD-11, DD-31). | `tenant` (HTTP y servicio) | T-B703, T-B705 |
| INV-25 | La IP del cliente sale **solo** de `httpx.ClientIP` (DD-32): ningún otro código lee `X-Forwarded-For`, `Forwarded` ni `X-Real-IP`, y `X-Forwarded-For` se ignora por completo si la conexión no viene de un proxy de `TRUSTED_PROXIES`. Logs, rate limit, `sessions.ip` y `audit_log.ip` usan ese valor. | `platform/httpx` | T-B011, T-B219 |
| INV-26 | La transacción de registro corre con `lock_timeout = 2s` y no hace E/S de red entre `provision_tenant_role` y el `COMMIT` (DD-33): la espera por el lock de `crm_tenant` termina en un `503` reintentable, nunca en un `500` ni en un `statement_timeout`. | `tenant.Service` | T-B303, T-B905, T-B910 |
| INV-27 | Todo cambio de rol en `platform/db` manda, en el mismo viaje de red, la lectura de catálogo de DD-34 antes del `SET LOCAL ROLE`. Un `42501` en el cambio de rol se reintenta **solo** si es el `SET LOCAL ROLE` inicial de `InTenantTx`, **una** vez y **antes** de ejecutar `fn` (que por lo tanto corre como mucho una vez). En cualquier otro punto (`InSystemTx`, `AsTenant`, `AsSystem`, dentro de `fn`) se propaga como `db.ErrPrivilege` (INV-19). | `platform/db` | T-B103 |
| INV-28 | Un fallo de entrega solo pasa un mensaje a `failed` antes de agotar los intentos si es atribuible **al mensaje**: rechazo del destinatario (`5xx` en RCPT TO o DATA con código extendido `5.1.x`/`5.2.x`, o `550`/`551`/`553` en RCPT TO sin código extendido; dirección inválida antes de conectar; el código extendido es el que informa el servidor o, si no lo informa, el del comienzo del texto con la misma clase que el básico, ADR-025 §3) o bug (plantilla, payload o asunto inválidos). Ningún fallo de la fase de conexión (TCP, TLS, saludo, EHLO, STARTTLS, AUTH) ni de MAIL FROM es definitivo (ADR-024 §1). | `platform/outbox`, `platform/mailer` | T-B211, T-B213 |
| INV-29 | Un `Handle` dura como máximo `outbox.SendBudget` = 20 s, y `SendBudget` + 10 s ≤ `idle_in_transaction_session_timeout` de `crm_app` (30 s): PostgreSQL nunca corta la transacción del worker por un SMTP lento. El adaptador SMTP usa 5 s por etapa de go-mail y `WithoutRset()` (4 ventanas de *deadline* = 20 s) (DD-35). | `platform/outbox`, `platform/mailer`, bootstrap | T-B211, T-B213 |
| INV-30 | `last_error` y los logs del worker nunca contienen el destinatario, el token ni el payload: el único texto de un fallo de entrega que se guarda o se loguea es `DeliveryError.LastError()`. Garantía estructural: en la fase `data` (la única en la que el servidor ya recibió el contenido con el enlace) no se usa el texto del proveedor y el detalle es `response text omitted`. Defensa adicional en todas las fases: todo campo que contenga `@`, `://` o una secuencia de 20 o más caracteres de `[A-Za-z0-9+/=_-]` → `[redacted]`; una línea; ≤ 1000 caracteres (ADR-024 §3, ADR-025 *Accepted*). El `error` original de una entrega nunca se loguea (el de go-mail incluye el destinatario). | `platform/outbox`, `platform/mailer` | T-B211, T-B213 |
| INV-31 | Un fallo atribuible a un mensaje (`AsTenant`, `GetMessage` o el marcado) no frena a los demás: el `Dispatcher` aplaza **ese** mensaje (solo `next_attempt_at`, como `crm_worker`, en otra transacción) y sigue con el lote. Solo terminan el ciclo: la base no disponible, la cancelación, un fallo del aplazamiento y un fallo de entrega en la fase de conexión (ADR-024 §4, §6). | `platform/outbox` | T-B211 |
| INV-32 | `audit_log.data` nunca contiene una credencial: `audit.Recorder.Record` valida `Data` **antes** de escribir (y antes de mirar `tx`) y rechaza con `audit.ErrSecretInData` toda clave o valor que la política de DD-37 reconoce como credencial, también **incrustada en un texto** (DD-37 (4), séptima tanda, *Accepted*), y con `audit.ErrUnsupportedData` todo valor de un tipo que la verificación no puede recorrer. El error nombra la ruta de la clave, nunca el valor. Además (DD-37 (5)), el `data` de cada operación auditada tiene **exactamente** las claves de su acción en el catálogo de `data-model.md` §2.6. | `platform/audit`, cada servicio que audita | T-B209 (política); T-B303 (catálogo del registro) y, en las Fases 4 a 7, el test de cada operación auditada |
| INV-33 | Escribir una columna `user_agent` (`sessions`, `audit_log`) nunca hace fallar la operación: todo valor pasa por `httpx.NormalizeUserAgent` (UTF-8 válido, sin `NUL`, ≤ 512 runas) en cada escritor, `audit.Recorder.Record` e `identity` al crear la sesión (DD-38). | `platform/httpx`, `platform/audit`, `identity` | T-B209, T-B303 |
| INV-34 | Toda transacción que escribe la fila de `tenants` fuera del registro (`PATCH /tenant`, subir o quitar el logo) empieza con `LockTenant` (`SELECT … FROM app.tenants WHERE id = $1 FOR NO KEY UPDATE`) y lee bajo ese lock lo que mezcla y la clave del logo anterior (DD-40, DD-42): dos `PATCH` concurrentes no pierden campos, y subidas o bajas concurrentes del logo dejan en el storage solo el objeto que la fila referencia (salvo los huérfanos aceptados de DD-42). | `tenant.Service` | T-B702, T-B703 (concurrencia, mecanismo E de T-B604), T-B604 (regla R0) |
| INV-35 | Toda operación de administración de usuarios (invitar y reinvitar, cambiar rol, desactivar, reactivar) relee la sesión y al actor **después** de tomar el lock de la empresa de INV-10 y **antes** de buscar al objetivo. Exige sesión vigente (no revocada ni vencida) y usuario `active`; si no, `401`. Exige `authz.Can(rol leído, settings.manage)`; si no, `403` (DD-44). Como toda baja de rol o de estado toma ese mismo lock, ninguna operación confirmada después de una baja usa la autoridad que esa baja quitó. | `identity.Service` | T-B1001 |
| INV-36 | Ningún flujo espera el semáforo del hasher con una conexión del pool tomada. Los que derivan dentro de una transacción (login, aceptación de invitación, confirmación de reset) reservan el cupo con `Hasher.Acquire` **antes** de abrirla y derivan con el `Slot` (DD-45). Las conexiones retenidas por derivaciones son como mucho H (4) < P (8, DD-33 R-e). | `identity`, `platform/password` | T-B1003 |
| INV-37 | Ninguna invitación nueva ni reemitida por un Administrador sale de un actor con el email sin verificar. El chequeo va después de INV-35 y antes de buscar el email. La reemisión por un pedido de reset (DD-20) no tiene actor y no cuenta. | `identity.Service` | T-B1009 |
| INV-38 | *(Decimonovena tanda, P-6.)* La línea de request lleva `tenant_id` y `user_id` si y solo si `identity.Authenticate` resolvió la sesión de ese request. `Authenticate` es el único llamador de `httpx.SetLogPrincipal`. Las rutas públicas, ops, la SPA y los requests sin sesión válida nunca los llevan, aunque traigan una cookie válida. Nunca se loguean el `SessionID`, la cookie ni un id `uuid.Nil`. | `platform/httpx`, `identity` | T-B912 |

---

## 6. Decisiones locales de esta feature (`DD-n`)

Las decisiones estructurales están en `docs/adr/` (ADR-001 a ADR-014; la SPA en ADR-019; los fallos del outbox en ADR-024). Estas
son locales a 001.

| ID | Decisión | Por qué | Trade-off |
|---|---|---|---|
| **DD-1** | El "usuario invitado" es una fila de `users` con `status = invited`, sin nombre ni contraseña; la invitación es un `user_tokens` de propósito `invitation`. No hay tabla `invitations`. | La spec define `invitado` como estado del `User`; una sola lista de usuarios; menos conceptos. | Un email invitado queda reservado globalmente hasta que se acepte o se desactive. *Corrección (decimosexta tanda, Accepted 2026-10-12)*: desactivarlo **no** lo libera. Así lo fijan el contrato (`inviteUser`: `email_taken` también para un usuario desactivado) y el código. El email queda reservado mientras exista la fila. Riesgo aceptado en DD-47. |
| **DD-2** | Email **único global** (`users_email_key`) y normalizado (trim + minúsculas). | Un usuario pertenece a una sola empresa (Clarificaciones); el login es por email sin elegir empresa. | Cuando se permitan varias empresas por usuario habrá que separar identidad y membresía (fuera del MVP). |
| **DD-3** | Plantillas de rubro: catálogo embebido en el binario (código, nombre, versión) + puerto `industrytemplate.Seeder` invocado **dentro** de la transacción de registro. En 001 el seeder no precarga nada: se registra el código y la versión en `tenants`; 002 implementa la precarga, **con la restricción R-c de DD-33**. | Principio II (datos, no código por rubro); atomicidad; 001 no invade 002. | Hasta 002, "se precarga la configuración" (Historia 1.1) se cumple solo en el registro del código de plantilla. |
| **DD-4** | Registro y aceptación de invitación inician sesión en el mismo response (`201` + cookie). La verificación de email **no bloquea nada** (P-2, resuelta): `/me` expone `email_verified` y la UI muestra un aviso hasta verificar. | SC-001 (panel en < 3 min); una pantalla. | Una cuenta puede operar con email no verificado. *Enmienda (decimosexta tanda, Accepted 2026-10-12: el usuario aprobó DD-46)*: la verificación habilita **invitar**; todo lo demás sigue sin bloquearse. |
| **DD-5** | Invitar un email que ya está `invited` **en la misma empresa** reemite la invitación (revoca el token anterior, crea uno nuevo de 7 días) y responde `200`. Si el rol pedido es distinto, además lo cambia (DD-26). | Sin esto, una invitación vencida deja el email reservado sin salida. No agrega endpoint. | Reinvitar y "reenviar" son la misma acción. |
| **DD-6** | Contraseñas: mínimo 10 caracteres, máximo 128, sin reglas de composición; se rechazan si son iguales al email. | Las guías actuales desaconsejan reglas de composición; 128 acota el costo del hash. | Algunas guías recientes piden mínimos mayores para contraseñas de un solo factor (verificar la revisión vigente de NIST SP 800-63B); se prioriza la carga desde el celular. |
| **DD-7** | Bloqueo: contador por **HMAC-SHA256(email normalizado)** en `login_throttles`, exista o no la cuenta. 5 fallos seguidos → `locked_until = now + 15 min`; los intentos durante el bloqueo no lo extienden ni verifican contraseña; al vencer se reinicia el contador; un login exitoso o un reset de contraseña lo borra. | Bloqueo indistinguible para emails inexistentes; HMAC evita guardar en claro emails que no son usuarios. Se mantiene tras P-4 (DD-19). | Cualquiera puede bloquear 15 min una cuenta ajena (aceptado por la spec); se acota con rate limit por IP (DD-9). |
| **DD-8** | Login de usuario `disabled` con contraseña **correcta** → `403 account_disabled`; con contraseña incorrecta → `401` genérico. Usuario `invited` → siempre `401` genérico. | Quien conoce la contraseña merece saber por qué no entra; no filtra nada a quien no la conoce. | — |
| **DD-9** | Rate limit en memoria por IP (token bucket, `golang.org/x/time/rate`): cada cupo es una **ráfaga** más una **reposición**. **Signup: 5 de ráfaga y 1 cada 12 min por IP (≈5/h sostenido), contando éxitos y rechazos** (es la mitigación principal de la enumeración aceptada en DD-19); login: 20 de ráfaga y 1 cada 3 s (≈20/min); password-reset: 5 de ráfaga y 1 cada 12 min (≈5/h; un solo cupo por IP para el pedido y la confirmación, a propósito: decisión del usuario del 2026-10-05, que registra lo que ya hacía el código) y, además, por email 3 de ráfaga y 1 cada 20 min (≈3/h); email-verification: 20 de ráfaga y 1 cada 3 min (≈20/h; un solo cupo por IP para confirm y resend, también a propósito y por la misma decisión); invitations/preview y accept: 20 de ráfaga y 1 cada 3 min (≈20/h; un solo cupo por IP para preview y accept, también a propósito: decisión del usuario del 2026-10-06, tras la revisión del PR #13, que registra lo que ya hace el código; una aceptación normal gasta 2 pedidos y cada rechazo uno más, así que desde una misma IP entran unas 10 aceptaciones seguidas y después una cada 6 min). Las tasas "≈/h" y "≈/min" son la reposición sostenida, **no** un máximo por ventana: con ráfaga B y una reposición cada Δ, en una ventana de duración T entran como mucho B + ⌊T/Δ⌋ pedidos (signup: hasta 10 en una hora; login: hasta 40 en un minuto; reset por email: hasta 6 en una hora, unos 72 por día sostenido). Una clave inactiva no se descarta antes de una recarga completa, así que la limpieza no regala ráfagas extra (`ratelimit.NewLimiter`). Texto aclarado en la revisión del PR #12 (2026-10-05), sin cambio de valores. Excedido → `429 rate_limited` + `Retry-After`. La IP es la de `httpx.ClientIP` y, en IPv6, la clave es el prefijo /64 (DD-32). | Una sola instancia (S-1); cero infraestructura extra. Los cupos compartidos (reset, verificación, invitación) limitan un **flujo**, no una ruta: separarlos duplicaría lo que una IP puede hacer contra el mismo flujo sin que ningún uso legítimo lo necesite. En invitaciones el cupo no frena adivinar tokens (tienen 256 bits); frena el abuso de dos rutas sin autenticación, una de las cuales (`accept`) calcula argon2id. | Con varias instancias el límite es por instancia; invitados que aceptan detrás de un mismo NAT (una oficina) comparten el cupo de invitaciones: la ráfaga alcanza para unas 10 aceptaciones seguidas y se recarga entera en 1 h, más que el equipo completo de una empresa típica (S-3: ~5 usuarios); si aparece `429` en esas rutas con uso legítimo, se sube la ráfaga en vez de separar los cupos; un atacante con muchas IPs enumera más rápido (se detecta con la métrica de DD-19). Los valores son constantes en el código (`internal/app/api.go`, `BuildAPIRouter`, para los cupos por IP y los de la decimosexta tanda; `internal/identity/login.go` para el de reset por email), no configuración: cambiarlos requiere un release. *Corrección (decimosexta tanda)*: decía `cmd/crm/serve.go`; las constantes viven en `BuildAPIRouter`. *Decimosexta tanda (Accepted 2026-10-12)*: invitar y reactivar suman un cupo por empresa y otro por IP (DD-48), y el registro suma un cupo global (DD-49). *Enmienda H-16 (Accepted 2026-10-13)*: el reenvío de la verificación suma un cupo por usuario (DD-46 (3)), que corre después de este cupo por IP y de autenticar. El cupo por IP de verificación no cambia (valores, clave, compartido con confirm, antes de autenticar), y si se agotan los dos responde el de IP. |
| **DD-10** | Sesión: expira a las **24 h sin uso** o a los **7 días** desde el login por defecto, lo que ocurra primero (P-5, elección del usuario); ambos plazos son configurables. `last_seen_at` se actualiza como máximo cada 5 minutos. La cookie usa `Max-Age` calculado desde el `expires_at` de esa sesión (`604800` segundos por defecto). | Ventana de exposición corta ante un dispositivo perdido o compartido en obra/taller. | Quien no usa la app un día vuelve a iniciar sesión; la expiración por inactividad tiene una tolerancia de hasta 5 min. |
| **DD-11** | Logo: solo PNG y JPEG (detección por *magic bytes*, no por extensión ni `Content-Type`), archivo de **hasta 2 097 152 bytes (2 MiB)** y 2000×2000 px, subido como `multipart/form-data` (límites exactos y del cuerpo en DD-31, H-11). Se sirve por el backend (`GET /tenant/logo`) con `Content-Type` fijo y `nosniff`, sin URLs prefirmadas, con la política de caché de DD-23. Clave: `tenants/{tenant_id}/logo/{uuidv7}.{png\|jpg}`. El navegador achica las fotos grandes y **vuelve a codificar todo JPEG** antes de subirlo (decisiones del usuario sobre el frontend, DD-F11 y DD-F21 de `ui.md`); **los límites del backend no cambian** y el servidor valida por sí mismo sin depender de eso (INV-24). Los bytes validados se guardan **sin modificar**: el servidor no quita metadatos EXIF ni aplica la orientación (R-13). | SVG permite scripts; las librerías de PDF (005) soportan PNG/JPEG; servir por backend mantiene el bucket privado y sin CORS. Desde el 2027-01-01 la imagen se decodifica completa al subirla, solo para comprobar que está sana: un logo dañado dejaría sin vista previa a todos los presupuestos de la empresa (005, plan §4.3). Las dimensiones se validan antes, con el encabezado, para acotar la superficie de DoS. | El backend transfiere los bytes del logo (volumen despreciable); un cliente que no sea la SPA puede subir un JPEG con EXIF. |
| **DD-12** | Logs estructurados con `log/slog` en JSON; cada request lleva `request_id`, `tenant_id`, `user_id`, `route`, `status`, `duration_ms` e `ip` (la de `httpx.ClientIP`, DD-32). `route` es el patrón chi en la API, `ops` en health checks y `spa` en el resto (nunca la URL cruda). Nunca se loguean contraseñas, tokens, cookies ni payloads del outbox. *Enmienda (decimonovena tanda, Accepted: P-6 aprobada por el usuario el 2026-10-16)*: el código nunca escribió `tenant_id` ni `user_id` (revisión del PR #34); los escribe T-B912. Precisión: van solo en los requests cuya sesión resolvió `identity.Authenticate`, que los anota con `httpx.SetLogPrincipal` (INV-38). Sin sesión válida y en las rutas públicas no aparecen. La línea lleva además `method` y `event` (`request` o `client_canceled`). | Librería estándar; operable. | Sin trazas distribuidas (un solo proceso). |
| **DD-13** | Verificación de email: token de 48 h; reenviable con `POST /auth/email-verification/resend` (autenticado). Aceptar una invitación marca el email como verificado (el token llegó a ese email). | Cierra Historia 1.3 sin bloquear el uso. | 48 h es un supuesto. *Enmienda (decimosexta tanda, Accepted 2026-10-12, con DD-46)*: confirmar un reset también marca el email como verificado si no lo estaba (el token llegó a ese email), y el reenvío tiene un cupo por usuario de 3 de ráfaga y 1 cada 20 min. |
| **DD-14** | Los enlaces de los emails llevan el token en el **fragmento** (`{APP_BASE_URL}{APP_LINK_*}#token=…`), y la SPA lo envía en el body de un `POST`. Rutas confirmadas por el usuario (en inglés): `APP_LINK_RESET=/reset-password`, `APP_LINK_VERIFY=/verify-email`, `APP_LINK_INVITATION=/accept-invitation`; son los defaults de la configuración. | El fragmento no viaja al servidor ni en `Referer`: el token no queda en logs de acceso ni de proxies. | Si `ui.md` cambia una ruta, cambia el default y T-B002/T-B213. |
| **DD-15** | `tenants.base_currency` se fija al registrarse y **no se edita** en 001; `timezone` sí (default `America/Argentina/Buenos_Aires`, o la que envíe el navegador al registrarse; ver DD-27). | La Historia 4 no incluye moneda base; cambiarla tiene efectos en reportes (009). | Si se quiere editar, se agrega en 009 con su análisis. |
| **DD-16** | CUIT opcional; si se informa, 11 dígitos con dígito verificador válido (módulo 11); se guarda sin guiones. | Evita errores de tipeo en los PDF (005). | Validación específica de Argentina: es del país, no del rubro (no afecta el principio II). |
| **DD-17** | El contrato de 001 es la fuente canónica de los componentes compartidos (`Problem`, `ValidationProblem`, `ErrorCode`, `Role`, `Permission`); las specs siguientes los referencian con `$ref` a este archivo. | Un solo lugar para el modelo de errores y los permisos. | Hace falta un paso de *bundle* para que el frontend genere tipos de todas las specs juntas (lo resuelve `ui.md` §11.4). |
| **DD-18** | Toda comparación de vencimientos en queries recibe `now` como parámetro desde `clock.Clock` (no usa `now()` de SQL). Excepción: las políticas de limpieza de `crm_worker`, que usan `now()` a propósito. | Tests deterministas de vencimientos (15 min, 1 h, 24 h, 48 h, 7 días) sin dormir ni manipular el reloj del sistema. | Un parámetro más en esas queries. |
| **DD-19** | **Enumeración aceptada solo en el registro** (P-4). El `409` de `POST /auth/signup` confirma que existe un usuario con ese email (sin ningún otro dato). **Login y pedido de reset se mantienen no enumerables** (INV-13, DD-7): mismas respuestas, hash ficticio, bloqueo por HMAC y `202` constante. Se registra `security_event=signup_email_exists` y la métrica `signup_email_exists_total` para detectar enumeración masiva. | Defensa en profundidad: el registro es el oráculo más lento (5/h por IP, formulario completo, argon2id por intento); simplificar login (20/min) o reset daría oráculos 240 veces más rápidos. Mantener la uniformidad no cuesta nada: ya está diseñada y probada. | Quien quiera saber si un email tiene cuenta puede averiguarlo por el registro, de a pocos por IP. Aceptado por el usuario. |
| **DD-20** | Un pedido de reset para un usuario **`invited`** reemite su invitación (revoca el token anterior, token nuevo de 7 días, email de invitación) en lugar de enviar un enlace de reset; para un usuario **`disabled`** o un email inexistente no se envía nada. La respuesta es siempre `202`. Auditoría `user.invitation_reissued` con actor `NULL` y `data.trigger = "password_reset_request"`. | Coherencia con DD-19: el registro sugiere "recuperar la contraseña" también a quien todavía no aceptó su invitación; sin esto, ese usuario no recibiría nada. Reusa la plantilla y la lógica de reinvitación (DD-5). | Un invitado puede renovar su invitación por su cuenta (solo le llega a su propio email; rate limit 3/h por email). El usuario `disabled` no recibe explicación: debe hablar con su Administrador. |
| **DD-21** | Mismo error de dominio (`identity.ErrEmailTaken`), **distinto `code` HTTP por endpoint**: registro → `409 email_already_registered` con `suggested_action: "password_reset"`; invitación → `409 email_taken` sin acción sugerida. | Semánticas distintas para la UI: el visitante probablemente ya tiene cuenta y puede recuperarla; el Administrador no puede recuperar la cuenta de otra persona. | Dos códigos para la misma condición de base; el mapeo vive en el `http.go` de cada módulo. |
| **DD-22** | **Mux raíz** (H-1): `internal/app` arma un `http.ServeMux` con `/api/` → router chi, `GET /healthz` y `GET /readyz` → ops, `/` → `web.NewHandler(dist)`. Los middlewares comunes (request id, IP del cliente, recover, logging, cabeceras de seguridad, `CrossOriginProtection`, en ese orden; DD-32) envuelven al mux raíz; `no-store`, rate limit, autenticación y autorización quedan dentro de chi. `/api` sin barra final lo redirige el propio `ServeMux` a `/api/`. El `MethodNotAllowed` de chi responde `405 method_not_allowed` con `Allow` (§9.2). | Registrar la SPA como `/*` en chi rompería T-B004, T-B801 y el test de rutas contra el contrato, y convertiría un `/api/…` inexistente en `index.html`. | Un nivel más de ruteo; dos formas de declarar rutas (stdlib para 3 destinos fijos, chi para la API). |
| **DD-23** | **Caché del logo** (H-2): `GET /tenant/logo` responde `Cache-Control: private, no-cache` y `ETag: "<uuid del objeto>"` (el UUIDv7 de `logo_object_key`, distinto por subida y por empresa). Con `If-None-Match` igual responde `304` sin leer S3. Acepta un parámetro de query opcional `v` que el servidor **ignora** (lo usa la UI para cambiar la URL cuando cambia el logo: `?v={id}-{updated_at}`). | La URL es la misma para todas las empresas: con `max-age` un celular compartido mostraba el logo de la empresa anterior o el viejo tras reemplazarlo. `no-cache` obliga a revalidar siempre; el `ETag` hace que revalidar cueste un `304` sin bytes. | Un request de revalidación por carga del logo (liviano: solo lee la fila de la empresa). |
| **DD-24** | **HTTPS en todos los entornos; TLS propio solo en modo local** (H-3, **revisada por H-10**; decisión del usuario). `APP_BASE_URL` debe ser `https://` (cualquier `http://` es error de configuración) y la cookie es siempre `__Host-crm_session` con `Secure` (INV-23): se **eliminan** la excepción `http://localhost` y la variable `COOKIE_SECURE`. **Modo local** = el host de `APP_BASE_URL` es `localhost` o `127.0.0.1`. Solo en modo local se aceptan `TLS_CERT_FILE` y `TLS_KEY_FILE` (las dos o ninguna): con ellas `crm serve` escucha **HTTPS** en `HTTP_ADDR` con ese certificado (de `mkcert`, §10.5.1); sin ellas escucha HTTP plano (producción detrás del proxy TLS del hosting; `curl` y tests en desarrollo). En modo local **no** se envía `Strict-Transport-Security`. *Versión anterior (reemplazada)*: aceptaba `http://localhost`/`127.0.0.1` con `COOKIE_SECURE=true` y afirmaba que se podía desarrollar con Chrome o Firefox. | Chrome/Chromium rechaza una cookie `__Host-` servida por `http://localhost` y Safari rechaza `Secure` allí (H-10, R-23): la regla anterior no daba sesión en esos navegadores ni en los E2E de Chromium. Con HTTPS local la cookie es la misma que en producción en todos los navegadores, y sin excepciones no hay combinación de variables que emita la cookie sin `Secure`. El TLS de producción es del hosting (P-1): aceptar un certificado solo en modo local evita desplegar uno de desarrollo por error. HSTS en `localhost` podría forzar HTTPS en otros proyectos del desarrollador (S-13). | Instalar mkcert y generar el certificado una vez por equipo (`make dev-certs`), y la CA también en el job de E2E. Sin `TLS_*`, el navegador no tiene sesión en desarrollo (a propósito). |
| **DD-25** | **`User.invitation_expires_at`** (H-4): para un usuario `invited` es el vencimiento de su **última** invitación, **aunque ya haya pasado**; para los demás estados, `null`. La limpieza periódica no borra la invitación abierta de un usuario invitado (solo invitaciones usadas o revocadas, `data-model.md` §3.4). | La UI muestra "Invitación vencida" y ofrece reenviar; sin la fecha no puede distinguir vencida de vigente. | Una fila de `user_tokens` por invitado que nunca aceptó queda sin limpiar mientras siga invitado (volumen despreciable). |
| **DD-26** | **Rol de un invitado** (H-5): reinvitar con otro rol **cambia el rol** (auditoría `user.invitation_reissued` con `data.role` y, además, `user.role_changed {from, to}`); `PUT /users/{id}/role` vale para usuarios `invited` y `active`; para `disabled` responde `409 invalid_state` (se reactiva primero). Todas estas operaciones toman el lock de `tenants`; los invitados no cuentan como Administradores activos, así que cambiar el rol de un invitado nunca dispara `last_admin`. | El Administrador corrige el rol de una invitación sin desactivar y volver a invitar; FR-008 exige auditar todo cambio de rol. | Dos filas de auditoría para una reinvitación con cambio de rol. |
| **DD-27** | **Zona horaria en el registro** (H-6): si `timezone` falta o no es una zona IANA conocida (incluidos `""` y `Local`, que `time.LoadLocation` acepta sin ser nombres IANA; nota de la décima tanda, 2026-10-06, DD-43), el registro usa `America/Argentina/Buenos_Aires` en lugar de responder `422`, y lo loguea (`level=INFO`, `event=signup_timezone_defaulted`, sin datos personales). `PATCH /tenant` sigue respondiendo `422 invalid_timezone` (ahí el campo es visible). El binario importa `time/tzdata` (en `cmd/crm`) para conocer todas las zonas aunque el contenedor no tenga `/usr/share/zoneinfo`. | El usuario no puede corregir un campo que no ve; sin `tzdata` embebido, `time.LoadLocation` fallaría para todas las zonas en imágenes mínimas. | Una empresa de otra zona que llega con un navegador mal configurado arranca en la zona por defecto (la corrige en Datos de la empresa); el binario crece unos cientos de KB. |
| **DD-28** | **`Cache-Control: no-store` en toda la API** (H-7): un middleware del router chi lo pone en **todas** las respuestas de `/api/v1` (JSON, problem+json y `204`); la única excepción es `GET /tenant/logo` (`200` y `304`), que usa DD-23. | `/users` y `/tenant` tienen datos personales; en un dispositivo compartido nada de la API debe quedar en la caché del navegador. | Ninguno práctico: la SPA ya cachea en memoria con TanStack Query. |
| **DD-29** | **Cabeceras y compresión de la SPA** (H-8): se adoptan las reglas de ADR-019 / `ui.md` §21.2 (tabla en §10.7). Se **aprueba** `github.com/klauspost/compress/gzhttp` para comprimir con gzip **solo** el handler de la SPA (HTML, JS, CSS, manifest), con el umbral por defecto (1 KB). La API **no** se comprime. Si el hosting pone un proxy que comprime, se quita. | La librería estándar no trae compresión HTTP; `gzhttp` es mantenida, maneja `ETag` y tipos ya comprimidos. Comprimir solo estáticos públicos evita tener que analizar ataques tipo BREACH sobre respuestas con datos personales, y las respuestas JSON de 001 son chicas. | Una dependencia más (aprobada por el usuario) y CPU por request de la SPA (bajo: pocos usuarios, archivos chicos). |
| **DD-30** | **Rechazo de CSRF en problem+json** (H-9): `CrossOriginProtection.SetDenyHandler` responde `403 problem+json` con `code: forbidden` y loguea `security_event=csrf_rejected` (con `ip` y `route`, sin cuerpo). | El frontend trata cualquier `403` con el mismo mapa de errores; el texto plano por defecto caía como "respuesta inesperada". | La UI no distingue un rechazo de CSRF de un permiso faltante (no debería ocurrir con la SPA en el mismo origen). |
| **DD-31** | **Límites exactos de la subida del logo** (H-11, decisión del usuario). Archivo ≤ `LogoMaxBytes` = **2 097 152 bytes** (2 MiB), medido sobre el contenido de la parte `file`. Cuerpo `multipart/form-data` completo ≤ `LogoMaxBodyBytes` = **2 162 688 bytes** (archivo + 64 KiB para *boundary*, encabezados de la parte y nombre de archivo), aplicado con `http.MaxBytesReader` antes de leer. El handler lee con `r.MultipartReader()` **exactamente una** parte `file`: otra parte o una segunda `file` → `400 malformed_request`; sin `file` o vacía → `422` (`file`, `required`). La parte se lee con un tope de `LogoMaxBytes + 1` bytes en memoria: si se llega al byte extra → `413 payload_too_large` sin leer el resto. `tenant.Service.SetLogo` recibe los bytes, vuelve a verificar el tamaño (defensa en profundidad), valida el tipo por firma (`415`) y las dimensiones con `image.DecodeConfig` y, si están dentro del límite, decodifica la imagen completa con `image.Decode` para rechazar una cortada o dañada (precisado el 2027-01-01); en los dos casos el error es `422`, `file`, `invalid_value`. Las constantes viven en `internal/tenant` y **no son configurables**: son parte del contrato. | El cliente necesita un número exacto al que apuntar; medir el archivo y no el cuerpo hace que el límite no dependa del nombre de archivo ni del *boundary* que elige el navegador; `MultipartReader` evita archivos temporales en disco y partes inesperadas (R-24). | Hasta ~2 MiB en memoria por subida concurrente, más la imagen decodificada mientras se valida: con 2000×2000 px, unos 32 MB para un PNG de 16 bits por canal y hasta unos 96 MB para un JPEG progresivo en CMYK (medido con Go 1.27), irrelevante a la escala S-3 y solo al alcance de un Administrador; tres lugares que mantener alineados: constantes, contrato y la constante del cliente en `ui.md` (matriz §16). |
| **DD-32** | **IP del cliente detrás de proxies** (decisión del usuario, 2026-09-30). Variable `TRUSTED_PROXIES`: lista de CIDR separada por comas, **vacía por defecto** (no se confía en ningún proxy). `0.0.0.0/0`, `::/0` y un CIDR inválido son error de arranque. Un único middleware, `httpx.ClientIP`, **segundo** de la cadena común, inmediatamente después de `httpx.RequestID` (sexta tanda, 2026-10-01, *Accepted*: antes era el primero y el aviso `bad_forwarded_for` salía sin `request_id`; `RequestID` no lee la IP), calcula la IP y la deja en el contexto como `netip.Addr`; la usan el log (`ip`), el rate limit (DD-9), `sessions.ip` y `audit_log.ip` (INV-25). Algoritmo: (1) si `RemoteAddr` no está en `TRUSTED_PROXIES`, la IP es `RemoteAddr` y `X-Forwarded-For` se ignora; (2) si está, se recorre `X-Forwarded-For` de **derecha a izquierda** (varias cabeceras se concatenan en orden) salteando las IPs de confianza: la primera que no es de confianza es la del cliente; (3) si todas son de confianza o no hay cabecera, se usa la de más a la izquierda que sea válida o, si no hay, `RemoteAddr`; (4) si aparece una entrada mal formada antes de encontrar la del cliente, se usa `RemoteAddr` y se loguea `WARN` (`event=bad_forwarded_for`, con `request_id`; nunca el valor de la cabecera). Se normaliza con `netip.Addr.Unmap()` y sin puerto. Solo se lee `X-Forwarded-For` (no `Forwarded` ni `X-Real-IP`). Clave del rate limit: la IPv4 completa; en IPv6, el prefijo **/64**. | Detrás del proxy del hosting, `RemoteAddr` es el proxy: el rate limit por IP sería global (un atacante agota el cupo de todos) y logs y auditoría quedarían con una IP inútil. Tomar la IP de la izquierda deja que el cliente la invente. Configurable sin conocer todavía el hosting (P-1). Un cliente IPv6 controla al menos un /64 y podría rotar direcciones para esquivar el límite. | Una variable más que configurar al desplegar; si se olvida detrás de un proxy, el rate limit por IP vuelve a ser global (runbook §12.3). Clientes detrás del mismo NAT (p. ej. celulares de una operadora) comparten cupo, igual que antes. |
| **DD-33** | **Serialización de registros por el lock de `GRANT crm_tenant`** (decisión del usuario, 2026-09-30; nota en ADR-005). Desde PostgreSQL 16, el `GRANT crm_tenant TO crm_t_<hex>` de `provision_tenant_role` toma un lock sobre `crm_tenant` hasta el fin de la transacción: los registros concurrentes esperan uno detrás de otro. Se acepta con cuatro restricciones: **R-a** la transacción de registro hace `SET LOCAL lock_timeout = '2s'` antes de aprovisionar; `55P03 lock_not_available` → `db.ErrUnavailable` → `503 service_unavailable` con `Retry-After: 2`, sin crear nada (ni el rol); métrica `signup_lock_timeout_total`. **R-b** desde `provision_tenant_role` hasta el `COMMIT` no hay E/S de red (argon2 antes, email por outbox, nada de S3), y la **retención del lock**, medida sin contención con 10.000 roles, tiene **p95 < 140 ms** (§13, T-B910). Decimotercera revisión: antes decía "p95 < 250 ms" medido con registros concurrentes, y esa medida sumaba la espera en el lock a la retención. **R-c** (restricción heredada para el plan de 002): el `Seeder` corre dentro de esa transacción (INV-14) solo con SQL por conjuntos y dentro del presupuesto de R-b; si el sembrado de 002 no entra, el plan de 002 lo rediseña (p. ej. estado "configuración pendiente" y siembra idempotente después del `COMMIT`). **R-d** `crm tenants reprovision-roles` usa **una transacción por empresa** y no corre en paralelo consigo mismo (advisory lock de sesión; la segunda ejecución termina con un mensaje claro). **R-e** (decimotercera revisión) el pool de runtime tiene un tamaño explícito en producción (`pool_max_conns` en `DATABASE_URL`; 8, el valor medido) que cumple (P − 1) × retención p95 ≤ `lock_timeout` / 2 = 1 s. Así, con todo el pool ocupado por registros, el último espera como mucho la mitad del `lock_timeout`. Con más de una instancia, P es la suma de los pools (S-1). El default de pgxpool (el mayor entre 4 y la cantidad de CPU) depende del host y no se usa en producción. **R-f** (decimocuarta revisión, *Accepted*, aprobada por el usuario el 2026-10-08) **techo conocido**: la retención crece linealmente con la cantidad de roles `crm_t_*` (T-B910, M-1: 7,4–9,2 ms de p50 por cada 1.000), así que el diseño tiene un techo. Con P = 8, el target de R-b deja de cumplirse alrededor de **10.500 roles** (estimación conservadora; rango 10.500–15.000); con P = 16 (dos instancias de 8), alrededor de 3.600–6.600. Disparadores sobre `tenant_roles_total` (§12.4): al **50 %** del techo conservador (hoy 5.000), el arquitecto escribe el ADR que reemplaza a ADR-005 (*Proposed*, alternativa B recomendada) y se planifica su fase; al **75 %** (hoy 8.000), ese ADR tiene que estar en producción, o el usuario decide seguir con un ADR que lo registre. El techo y los disparadores se recalculan con la pendiente medida en la clase de instancia de producción (P-1) y cada vez que cambia P. **Números de T-B910** (2026-10-08; PostgreSQL 18.6, 10.000 roles, P = 8, Docker Desktop en macOS; dos corridas): retención p95 de 133,6 y 96,3 ms; ráfaga de 10, 0 `503` en 50 registros; ráfaga de 50, 0 `503` en 250, con `GET /me` durante la ráfaga en p95 de 43,6 y 42,6 ms (máximo 3,6 s); primer `SET ROLE` en otra conexión después de un registro, p95 de 32,6 y 27,7 ms; `set_role_retry_total` = 0. Desglose y curva: `revision-14-t-b910.md`. | No se puede evitar sin romper INV-14 (el rol necesita la membresía antes de insertar sus filas). A la escala del MVP los registros son raros y la transacción dura milisegundos; lo que hay que evitar es que una espera termine en `500` o que una transacción larga (reprovisión en bloque, sembrado pesado) frene todos los registros. | Un pico de registros simultáneos puede dar algunos `503` reintentables; hay que vigilar la duración de la transacción de registro. T-B910 cumplió (decimocuarta tanda) y el costo quedó medido: cada registro paga cuatro operaciones lineales en la cantidad de roles (dos `GRANT` y dos `SET ROLE`); de ahí el techo de R-f. Al llegar a sus disparadores: alternativa B de ADR-005 (recomendada) o *pool* de roles pre-creados (research R-04c). |
| **DD-34** | **Primer `SET ROLE` a una empresa recién aprovisionada desde otra conexión** (hallazgo de implementación y decisión del usuario, 2026-09-30; nota (b) en ADR-005; research R-28). **Evidencia**: en PostgreSQL 18.6, después del `COMMIT` que crea `crm_t_<hex>` y lo concede a `crm_app` con `SET TRUE`, el primer `SET LOCAL ROLE crm_t_<hex>` desde **otra** conexión del pool a veces falla con `42501 permission denied to set role`. Hipótesis del desarrollador (no verificada en el código de PostgreSQL, S-16): la lista de roles "SET-ables" que cada backend guarda en caché (`roles_is_member_of`, `acl.c`) todavía no procesó la invalidación de la membresía nueva. El test `TestTxRunner_NewCompanyIsUsableOnAnyConnectionRightAfterProvisioning` (registros concurrentes) daba **64 a 105 fallas en 600** primeros usos. En producción: "me registro, el siguiente request cae en otra conexión y recibo un `500`". **Dos defensas**: **(1) lectura previa de catálogo** (commit e3d990b): la función privada de `platform/db` que cambia de rol manda en **un solo viaje de red** `SELECT 1 FROM pg_catalog.pg_auth_members LIMIT 0; SET LOCAL ROLE …`. Leer el catálogo hace que el backend procese las invalidaciones pendientes antes del chequeo. Vale para todo cambio de rol (`InTenantTx`, `InSystemTx`, `AsTenant`, `AsSystem`) y para los fixtures de test. Medido: **0 fallas en 1800** en la reproducción y 0 en 8 corridas de la suite de integración. **(2) Un único reintento en `InTenantTx`**: si el `SET LOCAL ROLE` inicial a un rol de empresa falla con `42501` **antes** de ejecutar `fn`, hace `ROLLBACK` y repite la transacción completa (nuevo `BEGIN`, el mismo viaje de (1)) **una** vez. Registra log `WARN` `event=set_role_retry` con `tenant_id` y `outcome` (`recovered` o `failed`, sin datos personales) y suma a la métrica `set_role_retry_total`. **Nunca** reintenta: después de que `fn` empezó, en `InSystemTx`, en `tx.AsTenant`/`tx.AsSystem` a mitad de transacción, ni ante otro SQLSTATE (p. ej. `22023`, rol inexistente en PostgreSQL 18, que es el caso de §12.4). Si el reintento también falla, devuelve `db.ErrPrivilege` envuelto con el nombre del rol y el paso (`set role crm_t_…`), así el `ERROR` de INV-19 distingue un cambio de rol denegado de una violación de RLS dentro de una query (INV-27). | **(1) sola** depende de un comportamiento interno no documentado de PostgreSQL (R-17). **(2) sola** cubre solo `InTenantTx` y paga un viaje fallido en cada primer uso. Juntas, (1) resuelve el caso en todos los caminos y (2) es la red si (1) deja de alcanzar en otra versión. **El reintento es seguro solo en ese punto**: la transacción todavía no ejecutó nada (solo `BEGIN` y el cambio de rol que falló), así que el `ROLLBACK` no deshace trabajo, `fn` corre como mucho una vez y ningún efecto externo quedó hecho. Después de `fn`, un `42501` puede ser una violación real de RLS (INV-19) y reintentar repetiría efectos. En `InSystemTx` las membresías son fijas desde el bootstrap, así que un `42501` es un bug. En `AsTenant` la transacción ya ejecutó la fase 1 y reintentar exigiría repetir `fn`. | Una sentencia más por cambio de rol, en el mismo viaje de red (costo a confirmar en T-B905). Dependencia de un detalle interno de PostgreSQL, vigilada por el test de reproducción (corre en `make check`) y por la métrica. **Cobertura parcial del reintento**: el camino `InSystemTx(crm_auth) → AsTenant` (resolución de sesión, login, tokens) queda cubierto **solo** por (1), y es justamente el del `GET /me` que sigue al registro. Si (1) fallara ahí, el usuario vería un `500` hasta el siguiente request. Salida estructural si R-17 se materializa: *pool* de roles pre-creados (la membresía se concede mucho antes del primer uso) o alternativa B de ADR-005. |
| **DD-35** | **Presupuesto y contextos del envío** (M7 de la revisión del PR #8; **Accepted**; ADR-024 §5; INV-29). En el `Dispatcher`, la transacción de cada mensaje corre con `context.WithoutCancel(ctxDelCiclo)` y `Handle` recibe `context.WithTimeout(ctxDelCiclo, outbox.SendBudget)`, con `SendBudget = 20 s`. El ciclo revisa `ctxDelCiclo` antes de tomar cada mensaje. En el adaptador SMTP: `gomail.WithTimeout(5 * time.Second)` y `gomail.WithoutRset()`; si `DialAndSendWithContext` devuelve error pero `Msg.IsDelivered()` es `true`, devuelve `nil`; si el contexto recibido ya terminó cuando `DialAndSendWithContext` vuelve, devuelve `ctx.Err()` tal cual (`context.Canceled` o `context.DeadlineExceeded`) y no lo clasifica. Quien convierte el presupuesto vencido en `DeliveryError{Cause: network, Phase: unknown, Detail: "timeout"}` es el `Dispatcher` (`classifyHandleResult`), y solo si el contexto del ciclo sigue vivo; si el ciclo terminó, es una cancelación (texto alineado con el código en la sexta tanda, 2026-10-01; el comportamiento no cambia). El timeout de apagado del proceso es ≥ 25 s (T-B909). | go-mail v0.8.1 respeta el `context` solo durante el *dial* (verificado en `client.go`); el resto de la conversación lo acotan *deadlines* que se renuevan por etapa. Con 10 s y `RSET` eran hasta 5 ventanas (50 s) contra los 30 s de `idle_in_transaction_session_timeout`: un corte de sesión deja el mensaje `pending` sin sumar intentos y se reenvía sin fin. `WithoutCancel` en la transacción hace que un envío que terminó bien durante el apagado se marque `sent` en vez de reenviarse. | Un proveedor que tarde más de 5 s en una etapa produce un reintento (y un duplicado si ya había aceptado); el apagado puede esperar hasta 20 s un envío en curso; tres valores acoplados (5 s, 20 s, 30 s) que vigilan dos tests (INV-29). |
| **DD-36** | **Imagen de MinIO en desarrollo y tests** (M10 de la revisión del PR #8; **Accepted**; nota 2026-10-01 en ADR-011; research R-30). `compose.yaml` y los tests de integración usan **la misma** referencia: `ghcr.io/coollabsio/minio:RELEASE.2025-10-15T17-29-55Z@sha256:<digest del índice multiplataforma de ese tag>`. Las referencias de imagen de los contenedores de desarrollo y test (PostgreSQL, Mailpit, MinIO) viven como constantes en `internal/testsupport/containers`; un test unitario verifica que `compose.yaml` declara exactamente las mismas. | `quay.io/minio/minio` responde `401` a todo pull anónimo desde el 2026-09-24/25 (el fallo del entorno de Codex no era del entorno), `minio/minio` desapareció de Docker Hub y el proyecto MinIO dejó de publicar imágenes (repositorio archivado en abril de 2026). La recompilación de la última versión oficial es reproducible (tag de versión + digest), incluye el arreglo de CVE-2025-62506 y conserva el arranque de MinIO (`server /data`, `MINIO_ROOT_*`). Con una sola fuente de las referencias, desarrollo y tests no divergen. | Imagen de un tercero, congelada y sin parches futuros: aceptable porque en desarrollo solo escucha en `127.0.0.1` y en tests es efímera; producción usa otro servicio S3 (P-1). Si desaparece, respaldo `cgr.dev/chainguard/minio` por digest o copia propia en GHCR (R-18). |
| **DD-37** | **Credenciales en `audit_log.data`** (tercera revisión del PR #8, P1; *Accepted*; INV-32). Política: **rechazar**, nunca redactar. `audit.Recorder.Record` valida `Entry.Data` antes que nada (también antes de mirar `tx`) y recorre todos los niveles. **(1) Tipos admitidos**: hojas `string`, `bool`, `int`, `int32`, `int64`, `uuid.UUID`, `time.Time` y `nil`; contenedores `map[string]any`, `map[string]string`, `[]any` y `[]string`. Cualquier otro (structs, punteros, `[]byte`, `json.RawMessage`, `float64`, otros tipos de mapa o de slice) → `audit.ErrUnsupportedData`. **(2) Claves**: se normalizan a minúsculas quitando todo lo que no sea letra o dígito (`Set-Cookie` → `setcookie`, `X-API-Key` → `xapikey`, `api_key` → `apikey`). Es credencial si **contiene** `password`, `passwd`, `passphrase`, `secret`, `token`, `authorization`, `cookie`, `apikey`, `privatekey`, `credential`, `signature`, `csrf` o `xsrf`, o si **es igual** a `auth`, `session`, `sessionid`, `sid`, `otp` o `pin` (`session` va por igualdad porque el catálogo usa `sessions_revoked`). **(3) Valores** (todo `string`, también dentro de listas y mapas): es credencial si, sin espacios en los extremos, empieza con `Bearer `, `Basic ` o `Digest ` (sin distinguir mayúsculas); si tiene forma de JWT (empieza con `eyJ` y son tres segmentos base64url separados por `.`); o si son exactamente 43 caracteres del alfabeto base64url (el `raw` de `securetoken.New`). **Error**: `audit.ErrSecretInData` envuelto con la ruta (`audit: data.headers.Authorization: …`), **nunca** con el valor; no se inserta nada y el llamador propaga el error (la operación falla con `500`: es un bug que los tests de la operación detectan). **(4) Valores, dentro del texto** (séptima tanda, 2026-10-02, ***Accepted***; cierra el hueco que señaló la última revisión del PR #8: un enlace `…/reset-password#token=<43 caracteres>` bajo una clave inocua pasaba): además de (3), en todo `string` es credencial **(a)** una secuencia maximal de letras, dígitos, `_` o `-` seguida (con espacios opcionales) de `=` o `:` que, evaluada con la regla de claves de (2), es una clave de credencial (`#token=…`, `?access_token=…`, `Authorization: …`, `Cookie: …`, `pin: …`); y **(b)** una secuencia maximal de **exactamente 43** caracteres base64url en cualquier posición (el `raw` de `securetoken` incrustado; la regla de 43 de (3) queda como caso particular). Mismo error que (3), sin el valor ni la clave incrustada. **(5) Convención del catálogo** (séptima tanda, ***Accepted***): `data` lleva solo valores que arma el servidor según el catálogo de `data-model.md` §2.6 (enumerados, nombres de campos, contadores, ids); nunca enlaces, cabeceras, mensajes de error ni texto libre escrito por un usuario. Un texto del usuario que haya que conservar (p. ej. el motivo de una anulación, principio IV) vive en la tabla de dominio de la operación y la auditoría lo referencia con `target_type`/`target_id`. El test de cada operación auditada verifica que `data` tenga **exactamente** las claves de su acción (T-B303 en la Fase 3). | El catálogo de `data` (`data-model.md` §2.6) es cerrado y chico: una credencial ahí siempre es un bug. Rechazar lo hace visible en el primer test de la operación; redactar lo esconde y deja la estructura (p. ej. un volcado de cabeceras) en una tabla append-only que nadie puede limpiar. Cerrar los tipos es lo que hace completa la verificación: un struct o un `[]byte` se serializarían sin ser inspeccionados. Comparar claves normalizadas cubre las variantes de las cabeceras HTTP (`Set-Cookie`, `X-Api-Key`). Séptima tanda: el riesgo realista no es un usuario que tipea un token, sino un bug del servidor que mete en `data` algo que tiene a mano: el enlace del email (el payload del outbox lo arma la misma operación que audita en el registro, el reset y la invitación), una cabecera o un mensaje de error. Esas formas traen la clave pegada al valor (`#token=`, `Authorization:`) o el `raw` de 43 caracteres, y (4) las reconoce **reusando** las reglas de (2) y (3), sin vocabulario nuevo. La regla de 20 o más caracteres de ADR-025 §2 no se traslada porque acá la acción es rechazar, no redactar: en `last_error` un falso positivo tapa una palabra; acá produce un `500` en una operación legítima, y esa regla rechazaría valores del propio catálogo (`password_reset_request`, 22 caracteres, es el `trigger` de `user.invitation_reissued`) y valores comunes del dominio (un UUID como texto, un CBU de 22 dígitos, una clave de S3). (5) es el control principal: si `data` tiene exactamente las claves del catálogo, una credencial no tiene por dónde entrar; la validación de `Record` es la red para lo que los tests no cubren. | Es una lista de denegación: una credencial con un nombre no previsto (p. ej. `pw`) pasa si su valor no tiene una de las formas de (3); una clave legítima que contenga una palabra de la lista (p. ej. `token_count`) se rechaza y hay que renombrarla. Un bug que los tests no cubran produce un `500` en producción en vez de una fila con un secreto. Alternativa descartada: lista blanca de claves por acción (exhaustiva, pero obliga a registrar en `platform/audit` el catálogo de cada módulo y cada spec futura tocaría la plataforma; se reevalúa si aparece un caso que la lista de denegación no cubre). Séptima tanda: (4) sigue siendo una heurística. Pasan una credencial incrustada sin palabra clave delante y de un largo distinto de 43 (p. ej. un token de terceros de 40 caracteres en prosa), una contraseña en prosa, un JWT incrustado sin clave delante, la contraseña de una URL `usuario:clave@host` y las formas codificadas (`token%3D…`). Rechaza, en cambio, un texto legítimo con `password:` o `pin:` delante de algo (p. ej. un motivo escrito por un usuario): por eso (5) deja el texto libre fuera de `data`. Alternativas descartadas en la séptima tanda: **aceptarlo como limitación documentada sin cambiar la regla** (ninguna ruta de 001 escribe texto libre hoy, pero el enlace con el token está en el mismo código que audita, y la regla cuesta pocas líneas y ningún falso positivo en el catálogo); **la regla de 20 o más caracteres de ADR-025 §2** (falsos positivos dentro del catálogo, arriba); **restringir `Data` al catálogo en `platform/audit`** (es la lista blanca ya descartada; se reemplaza por la verificación del catálogo en el test de cada operación, que no acopla la plataforma con los módulos). |
| **DD-38** | **`user_agent` acotado en cada escritura** (tercera revisión del PR #8, P3; *Accepted*; INV-33). `httpx.NormalizeUserAgent(raw string) string`: (1) cada **byte** que no forma parte de una secuencia UTF-8 válida → un `U+FFFD` (es lo que produce `range` sobre un `string` en Go, que avanza un byte por error: `"\xff\xfe"` → dos `U+FFFD`; un carácter de 3 bytes truncado a 2 → dos; no es la semántica de `strings.ToValidUTF8`, que reemplaza cada tramo inválido por uno solo; cada `U+FFFD` cuenta como una runa para (3); texto precisado en la séptima tanda, 2026-10-02, sin cambio de comportamiento); (2) se quitan los `U+0000`; (3) se conservan las primeras **512 runas** (`httpx.MaxUserAgentRunes`, igual al `CHECK (char_length(user_agent) <= 512)` de `sessions` y `audit_log`), sin agregar `…` y sin cortar un carácter. Vacío → `NULL`. La aplican **los dos escritores** de la columna: `audit.Recorder.Record` (sobre `Entry.UserAgent`, venga de donde venga) e `identity` al insertar en `sessions` (`CreateSession`). Los handlers pasan `r.UserAgent()` sin tocarlo. | El User-Agent lo elige el cliente: con 513 caracteres el `INSERT` fallaba y revertía la operación auditada (registro, login, invitación). Los bytes que no son UTF-8 también hacen fallar el `INSERT` (`22021`), y `net/http` los acepta en el valor de una cabecera (*obs-text*); PostgreSQL tampoco admite `NUL` en `text`. El dato es informativo: perder la cola de un User-Agent anómalo no cuesta nada. Normalizar en el escritor, y no en el handler, cubre a cualquier llamador (tests, CLI, otros módulos). | Un User-Agent de más de 512 caracteres se guarda incompleto. Dos escritores que tienen que llamar a la misma función (un test en cada uno: T-B209 y T-B303). Alternativas descartadas: ampliar o quitar el `CHECK` (un cliente escribiría kilobytes por request en una tabla append-only); responder `400` a un User-Agent largo (castiga a un cliente legítimo por un dato que no usa nadie); normalizar solo en el handler (un escritor nuevo que no pase por él volvería a fallar). |
| **DD-39** | **Tiempo de respuesta del pedido de reset: riesgo residual aceptado** (revisión posterior a la Fase 5, 2026-10-04; ***Accepted***, aprobada por el usuario el 2026-10-04; octava tanda de §18; descripción del canal y punto (3) corregidos tras la revisión del PR #12, 2026-10-05, sin cambio de la decisión: ver la corrección al final de la octava tanda). `POST /auth/password-reset` es uniforme en status, cabeceras y cuerpo (`202` vacío, INV-13), pero **no** en tiempo. El trabajo depende del estado de la cuenta, en tres caminos: con email inexistente, abre la transacción como `crm_auth`, busca el email (`LookupUserByEmail`) y vuelve; con usuario `disabled`, además cambia al rol de la empresa (`tx.AsTenant`) y lee la fila del usuario con lock (`GetTokenFlowUser`, `FOR NO KEY UPDATE` desde DD-40; `crm_auth` no puede leer `status`, §4.4) antes de volver; con usuario `active` o `invited`, además escribe (revocar el token abierto, insertar el nuevo, encolar el email, auditar; el invitado también lee el nombre de la empresa) y hace `COMMIT`. Un pedido sin cupo por email (DD-9) vuelve antes de abrir la transacción, cualquiera sea el estado. No se agrega piso de tiempo, ni procesamiento fuera del request, ni trabajo ficticio, ni un test de tiempos. **Condiciones de revisión** (si se cumple alguna, se aplica la alternativa B): (1) DD-19 se reemplaza y el registro deja de confirmar la existencia de un email; (2) hay más de una instancia: los cupos de DD-9 pasan a ser por instancia y las muestras que entran a la transacción se multiplican por la cantidad de instancias que reciben pedidos. | (1) **Argumento principal.** Sobre la existencia de un email, el canal no le da al atacante nada que el registro no le dé mejor: el `409` de signup la confirma en una sola respuesta, determinista, idéntica para cualquier estado (INV-20), con la misma configuración de cupo por IP que el reset (5 de ráfaga y 1 cada 12 min; DD-9, DD-19) y sin mandarle nada a la víctima; por el reset hay que medir tiempos con el ruido de la red, y cada muestra del camino de escritura le envía un email al dueño de la cuenta. Por eso, que el tiempo separe `disabled` de inexistente no agrega nada: esa diferencia revela existencia, y eso ya lo dice el `409`. (2) Lo único que agrega es el estado de una cuenta que existe: `active`/`invited` contra `disabled` y, con una diferencia menor (una lectura más), `invited` contra `active`. Saber que una cuenta está desactivada, o que su invitación está pendiente, no da acceso a nada (un invitado siempre recibe `401` en el login, DD-8). (3) **Argumento secundario.** Las muestras están acotadas, pero no por hora: el cupo por email de DD-9 (3 de ráfaga y 1 cada 20 min) deja entrar a la transacción como mucho 3 + ⌊T/20 min⌋ pedidos por email en una ventana T (6 en una hora, unos 72 por día sostenido); el resto vuelve sin abrirla, igual para todos los estados. Eso frena el muestreo y hace visible el ataque contra una cuenta `active`/`invited` (a su dueño le llega un email por cada muestra), pero no lo impide: en días se juntan cientos de muestras, para una diferencia que no está medida (la decisión no se apoya en su tamaño ni en esta cota). (4) INV-13 nunca prometió el tiempo del reset (habla de costo de hash, y el reset no hashea). El login sí lo iguala (`VerifyDummy`) porque ahí la diferencia la domina argon2id y el cupo por IP es mucho mayor (20 de ráfaga y 1 cada 3 s, DD-9). (5) Una sola instancia (S-1) y principio I: cada alternativa agrega un mecanismo para cerrar un canal redundante. | Un atacante paciente, con días de muestras por email (y muchas IPs si quiere barrer muchos emails), puede separar los tres caminos: `active`/`invited`, `disabled` e inexistente (y quizá `invited` de `active`). Mientras rija DD-19, la parte que revela existencia es redundante con el registro; lo que queda expuesto es el estado (`disabled` contra `active`/`invited`). Alternativas descartadas: **(A) responder `202` y hacer el trabajo fuera del request** (goroutine o cola): iguala el tiempo de verdad, pero un fallo de base pasa de `500` a un `202` sin email y sin señal para nadie; sin una cola acotada, una ráfaga crea goroutines sin límite; el apagado ordenado de la Fase 9 (T-B909) tendría que esperar esos trabajos o perderlos; y T-B501 deja de poder afirmar el estado al volver de la llamada. Usar el outbox como cola obliga a encolar también los pedidos de emails inexistentes: guardaría en claro emails que no son usuarios (lo que DD-7 evita con HMAC) y no hay `tenant_id` que ponerles (`outbox_messages.tenant_id` es `NOT NULL`). **(B) Piso de tiempo** (responder recién N ms después de recibir el pedido): barato, pero solo iguala si N supera la cola de latencia del camino lento (un `COMMIT` lento lo atraviesa), retiene cada pedido N ms y necesita una espera con reloj inyectable para no frenar los tests. Es la salida prevista si se cumple una condición de revisión. **(C) Trabajo ficticio en el camino rápido** (una transacción de escritura descartable): imita la forma, no el costo (sin outbox ni auditoría reales), y escribe en la base por cada email inexistente. |
| **DD-40** | **Locks sobre las filas de `tenants` y `users`: `FOR NO KEY UPDATE`, nunca `FOR UPDATE`** (Fase 6, deadlock confirmado en CI con PostgreSQL 18; ***Accepted***, aprobada por el usuario el 2026-10-05; el lock del usuario, también el 2026-10-05, tras la verificación de la novena tanda de §18). **Empresa**: la query de INV-10 es `SELECT id FROM app.tenants WHERE id = $1 FOR NO KEY UPDATE` (`LockUsersTenant` en la rama de la Fase 6) y reemplaza al `FOR UPDATE` que pedían INV-10, §4.5 y research R-16. **Usuario**: toda query que bloquea filas de `users` usa `FOR NO KEY UPDATE`: la de la Fase 6 (`LockManagedUser`, antes `GetManagedUserForUpdate`) y `GetTokenFlowUser` de la Fase 5 (pedido y confirmación de reset, verificación y su reenvío; ajuste aplicado en el PR de la Fase 6). Los `UPDATE` de `users` de 001 (estado, rol, contraseña, verificación) no cambian columnas con índice único y ya toman ese modo implícito; el login lee sin lock (DD-41). **Orden de locks de la Fase 6**: (1) la empresa; (2) el usuario objetivo; (3) las filas que la operación actualiza (sus tokens y sesiones); (4) las inserciones (usuario invitado, token, outbox, auditoría), cuyas FK toman `FOR KEY SHARE` sobre la empresa y sobre los usuarios referidos (objetivo y actor), compatible con (1) y (2). Las Fases 3 a 5 no bloquean la empresa: `throttle → usuario → token` (confirmación de reset; el login escribe al usuario solo si rehashea) o `usuario → token` (pedido de reset, verificación y su reenvío). **Quién toma el lock de la empresa**: las operaciones de un Administrador que cambian rol o estado o reinvitan (invitar, reinvitar, cambio de rol, desactivación, reactivación). Ninguna baja de Administradores activos escapa: solo el cambio de rol de un admin activo a `operator` y la desactivación de un admin activo bajan la cuenta, y las dos lo toman. Invitar crea un `invited` (no cuenta); reinvitar cambia el rol de un `invited` (no cuenta); reactivar sube o deja igual; aceptar una invitación solo sube (`invited` → `active`) y no lo necesita (contar de menos mientras alguien acepta solo hace más conservador el `last_admin`), pero si lo toma, lo toma **antes** que al usuario; el registro crea la empresa (fila nueva, invisible hasta el `COMMIT`, DD-33); login, reset y verificación no cambian rol ni estado, y las Fases 7 a 9 no escriben `users` (la limpieza borra sesiones y tokens). **Regla para lo que sigue**: ninguna transacción bloquea filas de `tenants` ni de `users` con `FOR UPDATE`, ni explícita ni implícitamente (`DELETE`, que ningún rol de runtime tiene sobre esas tablas; `UPDATE` de una columna con índice único, `tenants.id`, `users.id` o `users.email`, que 001 no hace; `FOR UPDATE` sin `OF` en un `JOIN` que las incluya), ni con `FOR SHARE` (no hace falta). Las queries que bloquean `tenants` son dos, las dos en `FOR NO KEY UPDATE`: la de INV-10 y `LockTenant` de la Fase 7 (`SELECT … FROM app.tenants WHERE id = $1 FOR NO KEY UPDATE`, que además devuelve las columnas que la operación lee; INV-34). *Corrección (décima tanda de §18, 2026-10-06, revisión del PR #15; la decisión no cambia: es un segundo uso del mismo modo)*: este texto decía que la única era la de INV-10 y que la Fase 7 tomaría el lock solo "si necesita leer con lock la clave del logo anterior"; pero `PATCH /tenant` lee, mezcla y reescribe la fila, y sin el lock dos `PATCH` concurrentes pierden un campo (medido en la revisión: 299 de 300 rondas), y dos subidas concurrentes dejan objetos huérfanos. **Orden de locks de la Fase 7** (`PATCH /tenant`, subir y quitar el logo): (1) `LockTenant`, primera sentencia de la transacción, que lee bajo el lock lo que la operación mezcla o la clave del logo anterior; (2) el `UPDATE` de la fila, que ya tiene el lock (lo hace **antes** de cualquier otra escritura); (3) la auditoría, cuyas FK toman `FOR KEY SHARE` sobre la empresa (propia) y sobre el actor (compatible con un `FOR NO KEY UPDATE` sobre él). Nunca bloquea `users`. Sin ciclos: espera solo por la empresa, como primer lock y sin tener otro, y quien la retiene (la administración de usuarios u otra escritura de la Fase 7) no espera nada de lo que ella tenga. | `FOR NO KEY UPDATE` conflictúa consigo mismo (y con `FOR SHARE` y `FOR UPDATE`): dos operaciones de administración de la misma empresa se siguen serializando, que es lo que INV-10 necesita para contar Administradores activos sin carrera (R-16), y los flujos que tocan al mismo usuario también. No conflictúa con `FOR KEY SHARE`, el lock con que PostgreSQL verifica cada FK al insertar (hacia `tenants`: `users`, `sessions`, `user_tokens`, `outbox_messages`, `audit_log`; hacia `users`: `sessions`, `user_tokens` y el actor de `audit_log`; tabla de conflictos de locks de fila, PostgreSQL 18 §13.3.2). Con `FOR UPDATE` en la empresa se formaba el ciclo reproducido en CI: la confirmación de reset bloquea al usuario → la administración bloquea la empresa → espera al usuario → la FK de la auditoría del reset espera `KEY SHARE` sobre la empresa → `40P01` (igual con el pedido de reset, el reenvío de verificación y el login con rehash). Con `FOR UPDATE` en el usuario, el cierre de sesión (actualiza su sesión y después audita: `KEY SHARE` sobre el usuario) formaba otro ciclo con la desactivación y con la confirmación de reset, que bloquean al usuario y después actualizan sus sesiones. Con la confirmación ya existía en `main`, con una ventana del largo del hash argon2. Ninguna fila de `tenants` ni de `users` cambia de clave ni se borra, así que `FOR UPDATE` no protegía nada que `FOR NO KEY UPDATE` no proteja. **Sin ciclos**: el `KEY SHARE` de las FK no espera nunca (nadie toma `FOR UPDATE` sobre esas filas); una operación de administración espera por la empresa sin tener otro lock (es el primero de su transacción) y después, a lo sumo, por el usuario objetivo o por una fila de sus sesiones o tokens. Esas filas las retiene un flujo que no espera nada que la operación tenga (el que tiene tokens del usuario ya tiene al usuario; el cierre de sesión, que tiene su sesión, solo pide `KEY SHARE`), así que termina primero. **Privilegio**: `FOR NO KEY UPDATE`, como `FOR UPDATE`, exige `UPDATE` sobre al menos una columna y aplica las políticas `USING` de `UPDATE` (docs de `SELECT` y de `CREATE POLICY`). `crm_tenant` ya tiene `UPDATE` sobre `tenants` y `users` (`data-model.md` §3.4) y `tenant_isolation` es `FOR ALL`: no cambia ningún privilegio. | Un `UPDATE` de la fila de `tenants` que no cambia `id` (Fase 7) toma `FOR NO KEY UPDATE` implícito y se serializa con la administración de usuarios de la misma empresa: se acepta (con `FOR UPDATE` pasaba lo mismo; las dos son acciones de un Administrador, raras y de milisegundos; no frena logins ni afecta a otras empresas). El modo de tres queries pasa a ser parte del diseño: volver a `FOR UPDATE` reintroduce un deadlock sin que falle la compilación (lo vigilan la regresión y la regla estática R0 de T-B604). Alternativas descartadas: **que login, reset y verificación tomen primero la empresa** (un solo orden para todos, pero agrega contención a cada login de la empresa y cambia código de fases cerradas); **que el cierre de sesión bloquee primero al usuario** (cambia la Fase 4 y suma un lock a cada cierre, para conservar un `FOR UPDATE` que no protege nada); **advisory lock por empresa** (tampoco choca con las FK, pero ya se descartó en R-16 y no agrega nada frente a `FOR NO KEY UPDATE`); **`SERIALIZABLE`** (descartado en R-16); **reintentar ante `40P01`** (esconde un error de diseño detrás del `deadlock_timeout` y de reintentos en cada operación). |
| **DD-41** | **Sesión creada por un login concurrente con la desactivación: riesgo residual aceptado** (novena tanda de §18; ***Accepted***, aprobada por el usuario el 2026-10-05; INV-11 precisada). El login lee el estado del usuario sin lock (`GetLoginUser`). Si lee `active` y una desactivación concurrente bloquea al usuario, revoca sus sesiones y confirma antes de que el login inserte la suya, la sesión nueva queda sin revocar y su `auth.login_succeeded` queda después de `user.deactivated` en la auditoría. No autentica: `ResolveSession` exige `status = active` en cada request y responde `401` antes de tocar `last_seen_at`. No se agrega ningún lock al login. Lo caracteriza T-B604 (R5); el orden inverso, en el que la desactivación ve la sesión y la revoca, lo fija R4. | No da acceso mientras el usuario esté `disabled` (la segunda mitad de INV-11 ya era la defensa); la ventana es la de un login (verificar la contraseña y escribir). Cerrarla obliga a cambiar la Fase 4 o a sumar otro orden de locks. | Si el usuario se reactiva antes de que esa sesión venza por inactividad (24 h desde el login, porque `ResolveSession` no actualiza `last_seen_at` al rechazar), la sesión vuelve a autenticar, a diferencia de las revocadas (P-3). Se acepta: quien la tiene conocía la contraseña, que la reactivación conserva, y un reset de contraseña la revoca. La fila queda en `sessions` hasta que la borra la limpieza (T-B901). Alternativas descartadas: **`GetLoginUser … FOR SHARE`** (serializa login y desactivación del mismo usuario; cambia la Fase 4); **que la desactivación tome el throttle del email antes que al usuario** (cierra la carrera sin tocar la Fase 4, pero mete `crm_auth` en la administración de usuarios y agrega un orden de locks más que mantener frente al reset). |
| **DD-42** | **Logo: `COMMIT` de resultado incierto, lock y lectura con el objeto ausente** (décima tanda de §18, revisión del PR #15; ***Accepted***, aprobada por el usuario el 2026-10-06; INV-17 precisada, INV-34). **(1) Escritura**: `SetLogo` sube `K_nuevo` antes de la transacción (sin cambio); la transacción hace `LockTenant` (lee `K_viejo`), el `UPDATE` de las columnas del logo y `updated_at`, y la auditoría. **(2) Resultado**: (a) confirmada → borra `K_viejo`; (b) la **función** de la transacción devolvió error (incluido un fallo antes de ejecutarla, DD-34) → el `ROLLBACK` es seguro: borra `K_nuevo` y devuelve el error; (c) la función terminó y el runner igual devolvió error (el `COMMIT`: resultado incierto) → **relectura**: otra transacción con `LockTenant`, que espera a la original si sigue abierta; si la fila tiene `K_nuevo`, sigue como (a) y devuelve el `Tenant` leído; si tiene otra clave o ninguna, como (b); si la relectura falla, no borra nada y devuelve el error original. En (c), log `WARN` `event=logo_commit_uncertain` con `outcome` ∈ {`committed`, `rolled_back`, `unknown`}. **(3) Contexto propio**: la relectura y todo `Delete` posterior a la transacción usan `context.WithTimeout(context.WithoutCancel(ctx), 5 s)`; un `Delete` que falla → `WARN` `event=logo_delete_failed` con `object_key` y `reason` ∈ {`replaced`, `compensation`}, y el objeto queda huérfano. **(4) `RemoveLogo`**: `LockTenant` (lee `K_viejo`), `UPDATE` a `NULL`, auditoría; borra `K_viejo` solo después de un `COMMIT` confirmado; ante un `COMMIT` incierto no borra nada; sin logo no escribe ni audita (no hay `content_type` que registrar) y responde igual (idempotente). **(5) Columnas**: `Update` no escribe las del logo; `SetLogo` y `RemoveLogo` solo esas y `updated_at`. **(6) Lectura**: `GetLogo` lee la clave en una transacción sin lock y, después del `COMMIT`, compara `If-None-Match` (DD-23) y llama a `Get`. Ante `ErrNotFound` relee la clave **una** vez: sin logo → `ErrLogoNotFound` sin log; otra clave → compara `If-None-Match` con el `ETag` nuevo y hace **un** `Get` más (otro `ErrNotFound` → `ErrLogoNotFound`, sin más intentos); la misma clave → log `ERROR` `event=logo_object_missing` (`tenant_id`, `object_key`) y `ErrLogoNotFound` (`404`). Storage no disponible → `503` (§9.1). Un corte del cliente durante la copia → `client_canceled` (§9.2). | pgx devuelve error de `Commit` cuando el contexto se cancela o la conexión se corta mientras espera la respuesta, aunque el servidor haya confirmado: compensar a ciegas borraba un objeto referenciado (INV-17). El caso más común es el cliente que cancela, por eso la relectura no puede usar el contexto del request. La relectura necesita **lock**: si el `COMMIT` todavía está en curso en el servidor, una lectura sin lock ve `K_viejo` y borraría `K_nuevo` un instante antes de que el `COMMIT` lo haga visible; `LockTenant` espera a que la transacción original termine (confirmada o abortada) y lee el resultado. Las claves no se reusan (UUIDv7 por subida): si después de esa espera la fila no tiene `K_nuevo`, nadie lo va a referenciar. Distinguir (b) de (c) evita la relectura cuando el `ROLLBACK` es seguro. En la lectura, un `Get` sin objeto es casi siempre un reemplazo concurrente (el objeto viejo se borra recién después de un `COMMIT` confirmado, así que una relectura sin lock ya ve la clave nueva); si la clave no cambió, INV-17 se rompió y ese log es la única señal. | Una transacción más y hasta 5 s de espera, solo en el camino de error incierto; si la transacción original quedó colgada (conexión cortada sin aviso), la relectura vence y no borra nada. Los huérfanos siguen siendo posibles (falla un `Delete` o la relectura) y se aceptan, sin barrido automático (runbook §12.3). Una lectura con el objeto ausente hace hasta dos lecturas de la fila y dos `Get`. Alternativas descartadas: **compensar siempre** (lo que pedía T-B703: rompe INV-17 con el `COMMIT` incierto); **relectura sin lock** (propuesta de la revisión: deja abierta la carrera con el `COMMIT` en curso); **no compensar nunca después de la función**, sin relectura (simple y seguro, pero deja `K_nuevo` huérfano cuando el `COMMIT` no llegó a enviarse, porque pgx no lo envía si el contexto ya terminó, y responde error aunque la subida se haya confirmado); **subir el objeto después del `COMMIT`** (rompe INV-17 por construcción); **barrido periódico de huérfanos** (listar el bucket y compararlo con `tenants`: más código y un rol que lea todas las empresas, para un volumen despreciable; se reevalúa con los adjuntos de 004); en la lectura, **retener la transacción durante el `Get`** (E/S de red con una transacción abierta) o **reintentar sin límite**; **`500` ante el objeto ausente** (no le da al usuario nada que hacer y la UI cae igual a las iniciales; la señal operativa es el log `ERROR`). |
| **DD-43** | **Semántica de `PATCH /tenant`** (décima tanda de §18; ***Accepted***, aprobada por el usuario el 2026-10-06; contrato v0.4.3, *patch*). **(1) `null`**: borra un campo opcional (`legal_name`, `tax_id`, `address`, `phone`, `email`). En `name` y `timezone`, que el contrato no declara nullable, es un error de tipo → `400 malformed_request` sin `errors`, como `name: 123` (lo resuelve el handler al decodificar). **(2) Textos**: se recortan los espacios de los extremos; los largos se miden sobre el valor recibido (como el `maxLength` del contrato) y se guarda el valor recortado. `name` vacío después del recorte → `422` (`name`, `required`). Un opcional vacío o solo con espacios se guarda `NULL`, igual que `null`: ninguna columna de contacto de `tenants` guarda `''`. **(3) Zona horaria**: válida = `time.LoadLocation` sin error **y** distinta de `""` y de `Local` (Go acepta las dos: `""` es UTC y `Local` es la zona del servidor; ninguna es un nombre IANA). La misma función (`validTimezone(name string) bool`, en `internal/tenant`) la usan el registro (inválida → default y log, DD-27) y el `PATCH` (inválida → `422 invalid_timezone`). **(4) Sin cambios**: los valores normalizados se comparan con la fila leída bajo `LockTenant`; `fields` de `tenant.updated` lista solo las columnas cuyo valor cambia, en el orden de `data-model.md` §2.1. Si ninguna cambia: sin `UPDATE`, sin auditoría, `updated_at` igual, y `200` con el `Tenant` vigente. | (1) Una sola regla para el decodificador: un valor de otro tipo es un request mal formado (§9.1), y `422` queda para valores bien tipados pero inválidos; la SPA nunca manda `null` en esos campos (`ui.md` §13.11). (2) Con `''` y `NULL` la API tendría dos formas de "vacío" que cada consumidor (la UI, los PDF de 005) tendría que tratar igual; `tax_id: ""` daba `422` por el formato cuando quien lo manda quiere borrar el CUIT. El largo antes del recorte es el que fija el contrato canónico. (3) Con `Local`, el registro guardaba un valor que el `PATCH` rechazaba: la empresa no podía reenviar su propia zona; además `Local` depende de dónde corre el servidor (en un contenedor suele ser UTC), no de la empresa. (4) Igual que asignar el mismo rol (T-B603): sin cambio no hay nada que auditar, y avanzar `updated_at` cambiaría sin motivo la URL del logo de la UI (`?v={id}-{updated_at}`). | Un cliente que no sea la SPA no puede guardar un texto vacío a propósito (no tiene sentido en estos campos). Un `PATCH` sin cambios no deja rastro en la auditoría (el log de request sí). Un nombre rodeado de espacios cuyo total pasa de 120 se rechaza aunque recortado entre (el registro mide después del recorte; solo difiere en requests que ya violan el contrato y no se toca). No hay despliegues (P-1 abierta): una empresa de desarrollo con `Local` lo corrige con un `PATCH`, sin migración. Alternativas descartadas: **`422 required`/`invalid_timezone` para `null`** (lo que hizo la implementación: da un error de campo para un request que el contrato ya declara inválido y deja dos reglas para los errores de tipo); **guardar `''`** o **rechazarlo con `422`**; **normalizar `Local` al default en el `PATCH`** (el campo es visible: cambiarlo en silencio confunde); **aceptar `Local` en los dos lados** (depende del servidor); **auditar con `fields: []`** (ruido en una tabla append-only). |
| **DD-44** | **Revalidación del actor bajo el lock de la empresa** (decimosexta tanda, *Accepted* 2026-10-12; auditoría `admin-actor-authorized-outside-tenant-lock`; INV-35). Invitar y reinvitar, cambiar rol, desactivar y reactivar llaman a `requireActor` en la sentencia siguiente a `LockUsersTenant`, antes de buscar al objetivo o el email. `requireActor` relee con `GetSessionUser(Principal.TenantID, Principal.SessionID)` y exige dos cosas. Primero, que la sesión sea de `Principal.UserID` y esté vigente según `sessionValid` (la misma regla que `ResolveSession`: no revocada, no vencida por plazo absoluto ni por inactividad, usuario `active`); si no, `identity.ErrUnauthenticated` → `401`, que borra la cookie. Segundo, `authz.Can(rol leído, authz.SettingsManage)`; si no, `authz.ErrForbidden` → `403`. `SessionID == uuid.Nil` → `401` (falla cerrada). Cada rechazo deja un log `WARN` `security_event=actor_revalidation_failed` con `tenant_id`, `user_id` y `reason` ∈ {`session`, `status`, `permission`}. No agrega locks: es un `SELECT` sin `FOR`. **Fuera de alcance**: las escrituras de la Fase 7 (no conceden autoridad: como mucho producen una escritura de datos de la empresa, autorizada al empezar el request y auditada), `ListUsers` (solo lee) y las revocaciones que no toman el lock de la empresa (cierre de sesión, reset). **Regla para las specs siguientes**: toda operación que concede o restaura autoridad revalida al actor bajo el lock de la empresa. | `Authenticate` y `RequirePermission` deciden con el rol leído en otra transacción, antes del handler, y el body de un `PUT` se lee después. Quien controla una sesión de admin puede retener un request, esperar a que lo bajen o lo desactiven, y soltarlo para volver a ascenderse, reactivarse o invitar a otro admin. La auditoría lo verificó en la fuente, y `TestRoleChangesAndLastAdmin` afirmaba el ascenso con un `Principal` viejo. Toda baja de rol o de estado toma el mismo lock (INV-10, DD-40): leer después de tomarlo es el punto de linealización; leer antes solo achica la ventana. ADR-013 ya prevé reglas más finas en el servicio, siempre consultando la matriz. | Una lectura más por cada operación de administración, que son raras. Alternativas descartadas: **bloquear también al actor** (no gana nada, porque el lock de la empresa ya serializa sus bajas, y suma un lock al orden de DD-40); **revalidar solo el usuario, sin la sesión** (deja pasar el caso de desactivar y reactivar durante el request, y duplica la regla de sesión vigente); **cancelar los requests en curso al desactivar** (necesita un registro de requests por sesión en memoria y no sirve con varias instancias); **aceptar como en DD-41** (DD-41 acepta una sesión que no autentica; acá se recupera autoridad). |
| **DD-45** | **Cupo del hasher antes que la conexión del pool** (decimosexta tanda, *Accepted* 2026-10-12; auditoría `login-argon2-inside-db-transaction`; INV-36; nota en ADR-007). `password.Hasher` suma `Acquire(ctx) (Slot, error)`. `Slot` tiene `Hash`, `Verify` y `VerifyDummy` sin contexto, que no esperan el semáforo, y `Release()` idempotente. Todo flujo que deriva dentro de una transacción (`Login`, `AcceptInvitation`, `ConfirmPasswordReset`) reserva el cupo **antes** de abrirla, lo suelta con `defer` y deriva solo con el `Slot`. `Hasher.Hash`, `Verify` y `VerifyDummy` quedan para quien no retiene conexiones (el registro). Si `Acquire` falla (contexto cancelado), el flujo vuelve sin tocar la base. Orden de recursos: cupo del hasher → conexión del pool → locks de filas (DD-40). | Hoy el login abre la transacción, bloquea el throttle y **después** espera el semáforo (4 cupos) con la conexión tomada; la aceptación y el reset hacen lo mismo. Con P = 8 (DD-33 R-e), 8 logins simultáneos ocupan el pool entero, y todo request autenticado de cualquier empresa espera, porque `ResolveSession` abre una transacción en cada request. Una sola IP alcanza con la ráfaga de 20 de DD-9. ADR-007 aceptó latencia en el login bajo ataque, no en toda la aplicación. Con el orden fijo, las conexiones retenidas por derivaciones son como mucho H = 4, y quedan P − H para el resto. DD-7 (throttle `FOR UPDATE`, límite de 5 exacto) e INV-13 no cambian. | Cambia la interfaz de `password.Hasher` y los dobles de test que la implementan: los instrumentados de T-B604 pasan a interceptar el `Slot`. Varios intentos simultáneos contra el mismo email toman cupo y esperan el throttle, así que un ataque concentrado en un email reduce el paralelismo del login, y solo el del login. P tiene que seguir siendo mayor que H (§16). Alternativas descartadas: **verificar fuera de la transacción en dos fases** (rompe la exactitud de DD-7 o reescribe la Fase 4); **un semáforo propio en `identity`** (dos semáforos para un solo recurso; dentro de la transacción todavía puede esperar al del registro); **un pool separado** (cambia la cuenta de P de DD-33 R-e); **un plazo en la espera** (acota, pero no desacopla); **aceptar** (el efecto alcanza a todas las empresas y arreglarlo es barato). |
| **DD-46** | **Invitar exige email verificado** (decimosexta tanda, *Accepted* 2026-10-12: **decisión del usuario**, opción B; auditoría `signup-unverified-global-email-claim`; INV-37; enmiendas a DD-4 y DD-13). (1) `Invite` exige el `email_verified_at` del actor, leído en la fila de DD-44, después de revalidar y **antes** de buscar el email: `identity.ErrEmailNotVerified` → `403 email_not_verified`. (2) Confirmar un reset completa `email_verified_at` si era nulo (el token llegó a ese email, igual que en DD-13). (3) El reenvío de la verificación tiene un cupo por usuario en memoria: 3 de ráfaga y 1 cada 20 min, con la clave `Principal.UserID`. Es un middleware (`ratelimit.MiddlewareBy` con `userKey` de `internal/app`) que corre después del cupo por IP de DD-9 y de `Authenticate`, antes del handler, y cuenta todo pedido que llega hasta él. Sin cupo responde `429 rate_limited` con `Retry-After` (los segundos, redondeados hacia arriba, hasta el próximo token de ese cupo) y no llama a `ResendEmailVerification`: no encola nada ni revoca el enlace vigente. Con los dos cupos agotados responde el de IP, con su `Retry-After`, sin gastar el cupo por usuario. *Enmienda H-16 (Accepted 2026-10-13, decisión del usuario).* *Versión del 2026-10-12 (reemplazada)*: el cupo vivía en `ResendEmailVerification` y sin cupo respondía `202` sin enviar. (4) El email de verificación avisa que confirmarlo le da acceso a quien creó la cuenta: si quien lo recibe no la creó, no lo confirma. `Reactivate` no lleva el chequeo, porque un actor sin verificar no puede tener a nadie que reactivar (lo caracteriza T-B1009). | El registro reclama el email global (DD-2) y da una sesión de admin sin probar que el email es propio (DD-4). Con eso, el atacante invita a un admin suyo; cuando el dueño real sigue el reset que sugiere el `409` (DD-19, DD-21), hereda una empresa donde el atacante conserva acceso, o queda sin salida si el admin del atacante lo desactivó. Sin poder invitar, el atacante no puede sumar a nadie: el reset le devuelve la cuenta al dueño (y la verifica) y revoca la única sesión del atacante. (3) y (4) acotan el único camino de vuelta: que el dueño confirme la verificación de una cuenta que no creó. | El dueño tiene que verificar su email antes de invitar (un clic, una sola vez). Contrato v0.5.0 (`email_not_verified`) y una clarificación en la spec (Historia 3.1). Residuales (R-23): si el dueño confirma el email del atacante, vuelve el pre-secuestro (salida: opción C, verificar con la sesión del dueño); quien recupera por el reset hereda nombre, plantilla y moneda base (DD-15); el email queda reclamado hasta ese reset. Alternativas: **A** aceptar; **C** B más verificar con la sesión del dueño (cambia `confirmEmailVerification` y la UI de `/verify-email`); **D** registro en dos pasos (rehace la Fase 3, revierte P-2 y cambia SC-001). Detalle en `revision-16-auditoria.md` §3. *Enmienda H-16 (Accepted 2026-10-13)*: el `429` del reenvío no reabre ninguna enumeración. La ruta es autenticada, la clave es el usuario de la sesión y el cupo corre antes de mirar si el email está verificado, así que solo le dice a quien tiene la sesión algo de su propia cuenta. INV-13 y DD-39 son del reset, que es público y por email, y sigue con `202`. El cupo por IP de DD-9 no cambia. Trade-off: con los dos cupos agotados, la primera espera (la de IP, ≤ 180 s) puede quedarse corta, porque `Retry-After` es "no antes de". Alternativas descartadas: **mantener el `202`** (la UI no puede decir cuánto esperar, DD-F30); **un error tipado en el servicio**, como `LockedError` (otro tipo y otro mapeo para la misma respuesta que ya escribe `ratelimit`; tiene sentido cuando la clave sale del body); **el mayor de los dos `Retry-After`** (exige autenticar antes del cupo por IP o consultar un cupo sin gastarlo). Detalle en `revision-16-auditoria.md` §3.7. |
| **DD-47** | **Reserva de un email ajeno por invitación: riesgo aceptado** (decimosexta tanda, *Accepted* 2026-10-12: **decisión del usuario**, opción A; auditoría `invite-reserves-global-email-without-ownership`; R-20; corrige DD-1). Un Administrador puede invitar el email de un tercero y dejarlo invitado o desactivarlo. Mientras exista la fila, ese email no se puede registrar en otra empresa (DD-2), y si está desactivado, el reset no envía nada (DD-20). No se cambia el código ni el contrato. | No da acceso a ningún dato ni a ninguna cuenta: es una denegación dirigida del alta de una dirección concreta. Quien la hace queda identificado (`user.invited` y `user.deactivated` con actor y empresa), necesita una sesión de admin (con DD-46, además, un email verificado), y DD-48 le impide hacerlo en volumen. La salida de fondo ya está anunciada en DD-2: separar identidad y membresía cuando un usuario pueda estar en varias empresas. | La víctima no tiene salida por sí misma, y hoy no hay herramienta para liberar el email (runbook §12.3). Disparadores: el primer caso real o la spec de varias empresas por usuario. Alternativa descartada por ahora: **liberar el email al desactivar a un invitado que nunca aceptó**. Borrar la fila o actualizar `users.email` toma `FOR UPDATE` implícito, que DD-40 prohíbe por los deadlocks con las FK; además cambia P-3 y el contrato, y no cubre el email que solo queda invitado. |
| **DD-48** | **Cupos de invitación por empresa y por IP** (decimosexta tanda, *Accepted* 2026-10-12; los valores son **decisión del usuario**: los propuestos; auditoría `unthrottled-admin-invitations-starve-global-queue`; R-22). `POST /users/invitations` y `POST /users/{userId}/reactivate` comparten dos cupos. **Por empresa**: 10 de ráfaga y 1 cada 6 min (≈10/h; como mucho 20 en una hora y unos 250 por día), con la clave `tenant_id` del `Principal`. **Por IP**: 20 de ráfaga y 1 cada 3 min (≈20/h; unos 500 por día), con la clave de DD-32. Corren después de `Authenticate` y `RequirePermission` y antes de decodificar el body, primero el de IP y después el de empresa, y cuentan éxitos y rechazos (también el `403 email_not_verified` de DD-46, que decide el servicio). Un `429` por IP no gasta el cupo de la empresa; uno por empresa sí gasta el de IP, que ya lo admitió. *Aclaración post-implementación (2026-10-14, Accepted)*: el texto no fijaba el orden; se fija el del código, con el criterio de DD-46 (3) y DD-49: un `429` de una IP compartida (una oficina, un NAT) no le consume a la empresa su cupo, que es el más chico. Excedido: `429 rate_limited` con `Retry-After`. `platform/ratelimit` suma `KeyFunc` y `MiddlewareBy`; como no puede importar `authz`, la clave por empresa la arma `internal/app`. | Cualquiera se registra y puede invitar sin límite. Cada invitación, y cada reinvitación al mismo email, encola un mensaje, y el `Dispatcher` drena como mucho 10 por ciclo de 2 s (≈5/s, cota del código, no medida), en orden global y sin justicia entre empresas. Los mensajes de seguridad de las demás empresas esperan detrás, y el remitente del producto sirve para correo masivo con el nombre de empresa que elige el atacante, con riesgo de que se suspenda la cuenta SMTP para todos. El cupo es por flujo y no por ruta, como en DD-9, porque reactivar a un invitado también emite una invitación. Con S-3 (unos 5 usuarios por empresa), la ráfaga de 10 cubre al equipo completo. Efecto secundario: acota el oráculo de `409 email_taken` de la invitación (DD-21). | Una empresa grande que invita a más de 10 personas de una vez espera la reposición; si eso aparece con uso legítimo, se sube la ráfaga. Los cupos son en memoria y por instancia (S-1). Alternativas: **solo por empresa** (no acota a quien crea muchas empresas); **prioridad en el outbox** (diferida a R-22: necesita una columna visible para `crm_worker` y un índice); **un cupo diario en la base** (una query más por invitación); **deduplicar los pendientes por destinatario** (no cubre muchos destinatarios). |
| **DD-49** | **Cupo global de registros y alerta de ritmo** (decimosexta tanda, *Accepted* 2026-10-12: **decisión del usuario**, opción B; auditoría `signup-unbounded-persistent-tenant-roles`; R-21; DD-33 R-f). `POST /auth/signup` suma, **después** del cupo por IP de DD-9, un cupo con clave constante: 30 de ráfaga y 1 por minuto (≈60/h; como mucho unos 1.470 por día). Cuenta como el de IP: antes de decodificar, y un `429` por IP no lo gasta. Excedido: `429 rate_limited` con `Retry-After`, la métrica `signup_global_limited_total` y un log `WARN` `event=signup_global_limited` (con `ip`, sin email). Alerta al desplegar (P-1): `tenants_total` sube más de 20 en una hora, o `signup_global_limited_total` > 0 (§12.3, §12.4). | Cada registro confirmado deja un rol `crm_t_*` permanente (no hay borrado), y el costo de cada registro, y del primer `SET ROLE` de cada conexión, crece con la cantidad de roles (DD-33 R-f). El cupo por IP admite 125 registros por día por clave: con 40 claves se llega al primer disparador de R-f en un día, y un /56 de IPv6 tiene 256. Los disparadores de §12.4 miran el total, no el ritmo. El cupo global convierte un daño permanente, que crece con los prefijos del atacante, en uno temporal y acotado que se ve solo. La cuenta vale para cualquier valor: claves necesarias para bloquear = ritmo global / ritmo por clave; crecimiento máximo por día ≈ ritmo global × 24 h. | **Palanca de denegación** (R-21): quien sostenga 60/h desde 12 claves deja sin registro a los usuarios legítimos mientras dure el ataque; se responde bloqueando en el proxy. El cupo es por instancia (S-1). Alternativas: **A** solo la alerta; **C** B más clave /56 para el registro en IPv6 (supuesto sin verificar sobre las asignaciones de los proveedores); **D** registro en dos pasos (DD-46, opción D); **E** purga de empresas abandonadas sin verificar (borra roles y empresas; se evalúa junto con la alternativa B de ADR-005, que es la salida estructural planificada para el disparador del 50 %). |
| **DD-50** | **Nivel de log del `503` de la SPA sin compilar** (decimoctava tanda, *Accepted*: aprobada por el usuario el 2026-10-16, `ui.md` P-F15; H-17 de `ui.md`, revisión de F0). `httpx` suma `WithStatusLogLevel(status, level, next)` (§11.1): anota en el request que, si la respuesta final que registra `Logging` tiene ese `status`, la línea sale con `level`. `spaUnlessAPI` (`internal/app/root.go`) la aplica solo a la rama de `RootDeps.SPA`, con `503` y `slog.LevelWarn`, junto a `WithRoute("spa", …)` y después del desvío de `/api%2F…` a la API. Precedencia del nivel en `Logging`: cliente que cortó (`INFO`, `499`) > `panic` (`ERROR`) > `SetLogLevel` > `WithStatusLogLevel` > el de siempre (`ERROR` para `5xx`, `INFO` para el resto). Así, cualquier otro `5xx` de la SPA sigue en `ERROR`, y la API y ops no cambian. No se agrega ningún envoltorio del `ResponseWriter`: el estado sale del `statusWriter` de `Logging`. No cambian `web.NewHandler` ni su firma (§11.1), `cmd/crm/serve.go` (T-B801), `RootDeps`, `NewRootHandler` ni la regla `depguard` `web-imports-only-stdlib-and-gzhttp`. Supuesto que vigila T-F011: el único `503` de `web.NewHandler` es el de "interfaz no compilada" (`ui.md` §21); `http.ServeContent` y `gzhttp` no emiten `503`. | En el modo "Solo backend" (§10.5.1) el `503` es el estado esperado, y cada pedido del navegador dejaba un `ERROR` que tapa los errores reales (A09, §10.3). El stub anterior (`app.SPAUnavailableHandler`) ya logueaba `WARN`. `web` no puede llamar a `SetLogLevel` (`depguard`), y quien envuelve a la SPA no sabe el estado antes de que responda: la regla tiene que mirar el estado final, que `Logging` ya tiene. Relajar `depguard` por un nivel de log acoplaría el paquete embebido a `httpx`. | En producción, un binario sin `make web-build` deja `WARN` por pedido en vez de `ERROR`; lo delatan `http_requests_total{status="503"}`, la línea con `route=spa` (runbook §12.3) y la app inutilizable, y ninguna alerta depende del nivel. Si `web` sumara otro `503`, también saldría en `WARN` (lo vigila T-F011). `httpx` exporta una función más. Alternativas: **A** (propuesta de H-17) decorador del `ResponseWriter` en `spaUnlessAPI` que llama a `SetLogLevel` al ver el `503`: suma un segundo `statusWriter` en `app`, y con solo `Unwrap` corta el `Flush` de `gzhttp`, que hace una *type assertion* directa de `http.Flusher` (v1.19.2); **B** parámetro `onUnbuilt func(*http.Request)` en `web.NewHandler` (cambia la firma de §11.1 y `serve.go`, que vigila T-B801); **C** permitir que `web` importe `httpx` (rompe la frontera de `depguard`); **D** decidir al construir (necesita el `fs.FS` en `app` y cambia `serve.go`); **E** `WARN` solo en modo local (`NewRootHandler` o `RootDeps` tendrían que recibir el modo: cambia §11.1 y los tests que arman el mux raíz, para un nivel que no alimenta ninguna alerta); **F** dejar `ERROR`. |

---

## 7. Modelo de datos (resumen)

Detalle completo en [`data-model.md`](data-model.md).

| Tabla | Qué guarda | `tenant_id` | Borrado |
|---|---|:---:|---|
| `tenants` | La empresa: nombre, datos fiscales y de contacto, logo, moneda base, zona horaria, plantilla | (es `id`) | Nunca |
| `users` | Usuarios: email, nombre, hash, rol, estado | ✔ | Nunca |
| `sessions` | Sesiones: hash del token, vencimientos (24 h sin uso / 7 días), revocación | ✔ | Limpieza 30 días después de vencer |
| `user_tokens` | Tokens de un solo uso: verificación, reset, invitación | ✔ | Limpieza 30 días después de vencer, salvo la invitación abierta de un invitado (DD-25) |
| `outbox_messages` | Emails pendientes/enviados | ✔ | Limpieza 30 días después de `sent`/`failed` |
| `audit_log` | Auditoría append-only | ✔ | Nunca |
| `login_throttles` | Contador de intentos por HMAC de email | ✘ (ver Constitution Check) | Limpieza 24 h sin fallos |

---

## 8. Contrato de API

**Canónico**: [`contracts/openapi.yaml`](contracts/openapi.yaml) (OpenAPI 3.1, versión 0.5.0; corregido en la decimosexta tanda: decía 0.4.0). Los
tipos del cliente se derivan de él; los handlers Go se escriben a mano y los tests validan cada
request y response contra el contrato (ADR-014; cómo se aplica, en su nota 2026-10-02: la response
siempre, el request cuando la respuesta es `2xx`, y los `404`/`405` globales contra `Problem`). Si
este plan y el YAML se contradicen, **manda el YAML** y este plan está desactualizado. DD-34 no
cambia el contrato: si el reintento no alcanza, la respuesta sigue siendo el `500 internal` que ya
describe.

Base: `/api/v1`. Cookie de sesión: `__Host-crm_session`, siempre `Secure`. Todas las respuestas de
la API llevan `Cache-Control: no-store`, salvo el logo (DD-28, DD-23).

| Método | Ruta | Propósito | Auth | Permiso | Éxito | Errores |
|---|---|---|---|---|---|---|
| GET | `/industry-templates` | Plantillas para el formulario de registro | — | — | 200 | 429 |
| POST | `/auth/signup` | Registrar empresa + admin (inicia sesión) | — | — | 201 | 409 `email_already_registered`, 415, 422, 429 (por IP o global, DD-9, DD-49), 503 (con `Retry-After`, DD-33) |
| POST | `/auth/login` | Iniciar sesión | — | — | 200 | 401 `invalid_credentials`, 403 `account_disabled`, 422, 429 `login_locked`/`rate_limited` |
| POST | `/auth/logout` | Cerrar la sesión actual | opcional | — | 204 | — |
| POST | `/auth/password-reset` | Pedir enlace de reset (o reemisión de invitación, DD-20) | — | — | 202 | 422, 429 |
| POST | `/auth/password-reset/confirm` | Definir nueva contraseña | — | — | 204 | 400 `token_invalid`, 422, 429 |
| POST | `/auth/email-verification/confirm` | Verificar email | — | — | 204 | 400 `token_invalid`, 429 |
| POST | `/auth/email-verification/resend` | Reenviar verificación | sí | — | 202 | 401, 429 (por IP, DD-9, o por usuario, DD-46 (3)) |
| POST | `/auth/invitations/preview` | Ver datos de una invitación | — | — | 200 | 400 `token_invalid`, 429 |
| POST | `/auth/invitations/accept` | Aceptar invitación (inicia sesión) | — | — | 201 | 400 `token_invalid`, 422, 429 |
| GET | `/me` | Usuario (incluido `email_verified`), empresa y permisos de la sesión | sí | — | 200 | 401 |
| GET | `/tenant` | Datos de la empresa | sí | — | 200 | 401 |
| PATCH | `/tenant` | Editar datos de la empresa | sí | `settings.manage` | 200 | 401, 403, 422 |
| GET | `/tenant/logo` | Imagen del logo (`?v=` opcional e ignorado; `If-None-Match`) | sí | — | 200 / 304 | 401, 404 |
| PUT | `/tenant/logo` | Subir/reemplazar logo (archivo ≤ 2 097 152 bytes, cuerpo ≤ 2 162 688, DD-31) | sí | `settings.manage` | 200 | 400, 401, 403, 413, 415, 422 |
| DELETE | `/tenant/logo` | Quitar logo | sí | `settings.manage` | 204 | 401, 403 |
| GET | `/users` | Listar usuarios de la empresa | sí | `settings.manage` | 200 | 401, 403 |
| POST | `/users/invitations` | Invitar (o reinvitar, con cambio de rol si corresponde) | sí | `settings.manage` | 201 / 200 | 401, 403 (`forbidden`, o `email_not_verified` con DD-46), 409 `email_taken`, 422, 429 (DD-48) |
| PUT | `/users/{userId}/role` | Cambiar rol (usuarios `invited` o `active`) | sí | `settings.manage` | 200 | 401, 403, 404, 409 `last_admin`/`invalid_state`, 422 |
| POST | `/users/{userId}/deactivate` | Desactivar | sí | `settings.manage` | 200 | 401, 403, 404, 409 `last_admin`/`invalid_state` |
| POST | `/users/{userId}/reactivate` | Reactivar (P-3, confirmado) | sí | `settings.manage` | 200 | 401, 403, 404, 409 `invalid_state`, 429 (DD-48) |
| GET | `/healthz` | Liveness (fuera de `/api/v1`, en el mux raíz) | — | — | 200 | — |
| GET | `/readyz` | Readiness: BD alcanzable y migraciones al día (mux raíz) | — | — | 200 | 503 |

Todas las rutas pueden responder `5XX` (`500 internal`, `503 service_unavailable`); las que
reciben JSON, además `400 malformed_request` y `415`; los métodos no seguros, `403 forbidden` si
`CrossOriginProtection` los rechaza (DD-30); cualquier ruta existente con un método que no admite,
`405 method_not_allowed` con la cabecera `Allow` (regla global del contrato).

Las rutas de la SPA (`/`, `/login`, `/reset-password`, `/settings/users`, …) no son parte del
contrato: las sirve el paquete `web` fuera de `/api/` (DD-22, ADR-019).

---

## 9. Modelo de errores

Formato: RFC 9457 `application/problem+json` (ADR-009). Campos: `type` (URI relativa
`/problems/{code}`), `title` (en español, genérico), `status`, `detail` (opcional, en español,
sin datos internos), `instance` (request id), **`code`** (estable, en inglés: es lo que usa el
frontend), en validaciones `errors[]` con `{field, code}` y, cuando la UI puede ofrecer una
salida, **`suggested_action`** (enum estable; en 001 solo `password_reset`).

### 9.1 Taxonomía

| `code` | HTTP | Tipo | Cuándo | ¿Reintentar? |
|---|---|---|---|---|
| `malformed_request` | 400 | Rechazo definitivo | JSON inválido, un cuerpo que no es un objeto JSON (`null`, array, escalar; lo resuelve `httpx.DecodeJSON`, 2026-11-20), campos desconocidos, un valor de otro tipo que el del contrato (incluido `null` en un campo que no lo admite, p. ej. `name` o `timezone` en `PATCH /tenant`, DD-43); multipart mal formado o con partes distintas de una sola `file` (DD-31) | No, corregir |
| `validation_failed` | 422 | Rechazo definitivo | Payload bien formado pero inválido (email, contraseña corta, CUIT, zona horaria en `PATCH /tenant`; logo sin archivo, ilegible o de más de 2000×2000 px con `field = file`) | No, corregir |
| `unsupported_media_type` | 415 | Rechazo definitivo | Falta `Content-Type: application/json`, o logo no PNG/JPEG | No |
| `payload_too_large` | 413 | Rechazo definitivo | Body > límite: logo con archivo > 2 097 152 bytes o cuerpo multipart > 2 162 688 bytes (DD-31); JSON > 64 KB | No |
| `unauthenticated` | 401 | Rechazo definitivo | Sin sesión, sesión inválida, vencida o revocada | Iniciar sesión |
| `invalid_credentials` | 401 | Rechazo definitivo | Email o contraseña incorrectos (mensaje único) | Sí, con otros datos |
| `account_disabled` | 403 | Rechazo definitivo | Usuario desactivado con contraseña correcta | No |
| `forbidden` | 403 | Rechazo definitivo | Operador en recurso de Administrador, o request de origen cruzado rechazado por `CrossOriginProtection` (DD-30) | No |
| `not_found` | 404 | Rechazo definitivo | No existe **o es de otra empresa**; ruta inexistente bajo `/api/` | No |
| `method_not_allowed` | 405 | Rechazo definitivo (error de programación del cliente) | La ruta existe bajo `/api/` pero no con ese método; lleva la cabecera `Allow` con los métodos que sí admite | No, corregir el cliente |
| `email_already_registered` | 409 | Rechazo definitivo | **Registro** con un email que ya tiene usuario. `title`: "Ya existe un usuario con ese email"; `detail`: "Ya existe un usuario con ese email. ¿Querés recuperar la contraseña?"; `suggested_action: "password_reset"` (DD-19, DD-21, INV-20) | No; ofrecer recuperar la contraseña |
| `email_taken` | 409 | Rechazo definitivo | **Invitación** con un email que ya tiene usuario (en esta u otra empresa) | No, otro email |
| `email_not_verified` | 403 | Rechazo definitivo | **Invitación** de un Administrador que todavía no verificó su email (DD-46) | No; verificar el email y reintentar |
| `last_admin` | 409 | Rechazo definitivo | Desactivar o bajar al último Administrador activo | No |
| `invalid_state` | 409 | Rechazo definitivo | Transición no válida (p. ej. reactivar un activo, cambiar el rol de un desactivado) | No |
| `token_invalid` | 400 | Rechazo definitivo | Token inexistente, vencido, usado o revocado (un solo código para no filtrar cuál) | No, pedir otro |
| `login_locked` | 429 | **Recuperable** | Bloqueo de 15 min vigente | Sí, después de `Retry-After` |
| `rate_limited` | 429 | **Recuperable** | Límite por IP, por empresa (invitaciones, DD-48), por usuario (reenvío de la verificación, DD-46 (3)) o global (registro, DD-49). *Corrección (enmienda H-16)*: decía también "por email", pero el cupo por email del reset responde `202` sin enviar (INV-13) y el bloqueo por email del login es `login_locked` | Sí, después de `Retry-After` |
| `service_unavailable` | 503 | **Recuperable** | BD no disponible, timeout de BD, S3 caído al subir o al leer el logo (DD-42), espera por el lock del registro vencida (`55P03`, con `Retry-After`, DD-33), cancelación interna (apagado del proceso) | Sí, con backoff |
| `internal` | 500 | Bug | Error no previsto, incluida violación de RLS (INV-19) y un cambio de rol denegado que el reintento de DD-34 no resolvió (o que no se reintenta, INV-27) | No automático |

**Cliente que se fue** (el contexto del request está cancelado): no hay `code` ni respuesta; el
servidor no escribe nada y lo registra como `status=499` solo en el log (§9.2, R-27).

### 9.2 Propagación

```
store (sqlc/pgx) ──► platform/db.MapError ──► errores de dominio ──► handler ──► httpx.WriteProblem
   pgx.ErrNoRows        db.ErrNotFound          identity.ErrUserNotFound       404 not_found
   23505 + constraint   db.ErrUniqueViolation   identity.ErrEmailTaken         409 email_already_registered (signup)
                                                                               409 email_taken (invitación)
   42501 (RLS/priv)     db.ErrPrivilege         (no se traduce)                500 internal + alerta
   conexión / timeout   db.ErrUnavailable       (no se traduce)                503 service_unavailable
   55P03 (lock_timeout) db.ErrUnavailable       (no se traduce)                503 service_unavailable + Retry-After (registro)
   context.Canceled     db.ErrCanceled          (no se traduce)                cliente se fue: sin respuesta, log INFO 499
                                                                               cancelación interna: 503 service_unavailable
```

- Orden de clasificación en `MapError`: primero `errors.Is(err, context.Canceled)` →
  `ErrCanceled` (aunque el error también traiga `57014`); después `context.DeadlineExceeded`,
  errores de conexión y `57014` (`statement_timeout`) → `ErrUnavailable`; `55P03` →
  `ErrUnavailable`; `42501` → `ErrPrivilege`; `23505` → `ErrUniqueViolation`. La firma no cambia
  (`MapError(err error) error`): la decisión "¿el cliente se fue?" la toma la capa HTTP mirando
  `r.Context().Err()`, no `platform/db`.
- **`42501` en el cambio de rol** (DD-34, INV-27): el reintento vive **dentro** de
  `InTenantTx`, antes de que el error llegue a `MapError`; lo que sale de ahí (si el reintento
  también falló, o si el `42501` vino de `InSystemTx`/`AsTenant`/`AsSystem`) es un
  `db.ErrPrivilege` envuelto con el paso y el nombre del rol, y sigue el camino normal de INV-19.
- `httpx` escribe el problem+json y tiene el mapeo por defecto de los errores de `platform/db`,
  el `404`/`405` del router chi y el rechazo de CSRF (DD-30). Ante `db.ErrCanceled`:
  si `r.Context().Err() != nil` no escribe cuerpo, marca `status=499` para el log de request
  (`level=INFO`, `event=client_canceled`, métrica `http_client_canceled_total`) y **nunca** loguea
  `ERROR`; si no, responde `503 service_unavailable`.
- **`405` y la cabecera `Allow`** (verificado en el código de chi v5.3.2, `mux.go`: el manejador
  de `405` por defecto de chi agrega `Allow`, pero un manejador propio registrado con
  `MethodNotAllowed` se invoca **sin** la lista de métodos, porque `Context.methodsAllowed` no es
  exportado). El manejador propio del router de la API arma `Allow` preguntándole al router, para
  cada método de una lista fija (`GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`),
  `router.Match(chi.NewRouteContext(), método, r.URL.Path)`, y responde `405` problem+json con
  `code: method_not_allowed`. Es lo que ya hace `internal/app/root.go`; solo cambia el `code`
  (antes `malformed_request`). Un método que chi no conoce (p. ej. `FOO`) llega al mismo manejador
  y recibe la misma respuesta. Fuera de `/api/`, el `405` lo dan el `ServeMux` (ops) y el handler
  de la SPA, en texto plano.
- El único lugar que conoce códigos HTTP es la capa HTTP de cada módulo (`http.go`), a través de
  una tabla de mapeo **por endpoint** cuando el mismo error de dominio tiene distinto significado
  para la UI (DD-21).
- En la subida del logo, el `*http.MaxBytesError` del cuerpo y el tope de lectura de la parte se
  mapean a `413` en `tenant/http.go`; `ErrLogoTooLarge` del servicio también (DD-31).
- Después de la parte `file`, el handler de la subida lee el resto del cuerpo hasta el final, con
  el mismo `MaxBytesReader`, **antes** de llamar al servicio: DD-31 limita el cuerpo completo, y
  sin esa lectura un epílogo después del *boundary* de cierre no se cuenta (décima tanda).
- En la descarga del logo las cabeceras ya salieron cuando se copia el cuerpo: si la copia falla
  con `r.Context().Err() != nil`, es un cliente que se fue (`INFO`, `event=client_canceled`,
  `status=499` en el log, como arriba); cualquier otro error a mitad de la copia se loguea `WARN`
  `event=logo_stream_failed` (ya no hay problem+json posible). Ninguno es `ERROR` (décima tanda).
- Los errores se envuelven con `fmt.Errorf("...: %w", err)` para conservar la causa en los logs;
  la respuesta HTTP nunca incluye el mensaje envuelto.
- Fuera de `/api/`, el handler de la SPA responde texto plano (`404` de un archivo inexistente,
  `405`, `503` sin `index.html`): no son respuestas de la API y no usan problem+json (ADR-019).

### 9.3 Errores centinela (firmas)

```go
// internal/platform/db
var (
    ErrNotFound           = errors.New("db: not found")
    ErrUniqueViolation    = errors.New("db: unique violation")   // envuelto en *ConstraintError
    ErrPrivilege          = errors.New("db: insufficient privilege or RLS violation") // incluye SET ROLE denegado (DD-34)
    ErrUnavailable        = errors.New("db: unavailable")        // conexión, timeouts, 57014, 55P03
    ErrCanceled           = errors.New("db: canceled")           // context.Canceled (el cliente se fue o apagado)
    ErrTenantAlreadyBound = errors.New("db: transaction already bound to another tenant")
)
type ConstraintError struct {
    Constraint string
    Err        error // ErrUniqueViolation u otro
}

// internal/identity
var (
    ErrInvalidCredentials = errors.New("identity: invalid credentials")
    ErrAccountDisabled    = errors.New("identity: account disabled")
    ErrEmailTaken         = errors.New("identity: email taken") // signup → email_already_registered; invitación → email_taken
    ErrTokenInvalid       = errors.New("identity: token invalid")
    ErrLastAdmin          = errors.New("identity: last active admin")
    ErrInvalidTransition  = errors.New("identity: invalid status transition") // incluye cambiar el rol de un disabled
    ErrUserNotFound       = errors.New("identity: user not found")
    ErrUnauthenticated    = errors.New("identity: unauthenticated")              // también la revalidación del actor de DD-44 (401)
    ErrEmailNotVerified   = errors.New("identity: actor email not verified")     // invitar sin email verificado → 403 email_not_verified (DD-46)
)
type LockedError struct{ RetryAfter time.Duration }

// internal/tenant
var (
    ErrUnknownTemplate     = errors.New("tenant: unknown industry template")
    ErrLogoTooLarge        = errors.New("tenant: logo too large")                                   // 413
    ErrLogoUnsupportedType = errors.New("tenant: logo type not allowed")                             // 415
    ErrLogoInvalidImage    = errors.New("tenant: logo is not a valid image or exceeds dimensions")  // 422 file invalid_value
    ErrLogoNotFound        = errors.New("tenant: no logo")
)

// internal/authz
var ErrForbidden = errors.New("authz: forbidden") // también la revalidación del actor de DD-44 (403)

// internal/platform/outbox (ADR-024; reemplaza a PermanentError)
type Cause string

const (
    CauseNetwork   Cause = "network"   // recuperable, WARN
    CauseTransient Cause = "transient" // recuperable, WARN (respuesta 4xx)
    CauseConfig    Cause = "config"    // recuperable, ERROR (nuestra configuración o la cuenta del proveedor)
    CauseRecipient Cause = "recipient" // definitivo, WARN
    CauseBug       Cause = "bug"       // definitivo, ERROR
)

func (c Cause) Permanent() bool      // true solo para CauseRecipient y CauseBug
func (c Cause) LogLevel() slog.Level // slog.LevelWarn o slog.LevelError según ADR-024 §1

type Phase string

const (
    PhaseCompose    Phase = "compose"    // antes de conectar: plantilla, payload, direcciones, asunto
    PhaseConnection Phase = "connection" // TCP, TLS, saludo, EHLO, STARTTLS, AUTH
    PhaseMailFrom   Phase = "mail_from"
    PhaseRcptTo     Phase = "rcpt_to"
    PhaseData       Phase = "data"       // DATA, contenido y respuesta de fin de datos
    PhaseUnknown    Phase = "unknown"
)

// DeliveryError describe un fallo de entrega; lo devuelven el Mailer y el Handler.
type DeliveryError struct {
    Cause    Cause
    Phase    Phase
    SMTPCode int    // 0 si no hubo respuesta SMTP
    Enhanced string // código extendido "d.d.d" (RFC 3463) o ""
    Detail   string // texto del proveedor o descripción local; LastError lo sanea y, en la fase data, no lo usa (ADR-025)
    Err      error  // causa original: nunca se loguea ni se persiste (puede tener el destinatario)
}

func (e *DeliveryError) Error() string     // igual a LastError(): un log descuidado no filtra nada
func (e *DeliveryError) Unwrap() error     // Err
func (e *DeliveryError) LastError() string // "<causa> <fase>[ <código>[ <extendido>]]: <detalle>", saneado, ≤ 1000 caracteres

// SendBudget acota cada Handle (DD-35, INV-29). SendBudget + 10 s ≤ idle_in_transaction_session_timeout de crm_app.
const SendBudget = 20 * time.Second

// internal/platform/httpx
type SuggestedAction string
const SuggestedPasswordReset SuggestedAction = "password_reset"
// WriteProblem acepta opciones; una de ellas agrega suggested_action al problem+json.
func CSRFDenyHandler(log *slog.Logger) http.Handler // 403 problem+json code forbidden (DD-30)
func MethodNotAllowed(w http.ResponseWriter, r *http.Request) // 405 code method_not_allowed; Allow lo fija el llamador
```

### 9.4 Errores del worker (recuperable vs definitivo)

**Quinta revisión (2026-10-01, Accepted)**: la clasificación canónica está en ADR-024 §1–§3; esta
sección la aplica al `Dispatcher`. El adaptador SMTP y el handler de plantillas devuelven un
`*outbox.DeliveryError` (§9.3) con causa y fase.

**Sexta tanda (2026-10-01, *Accepted*)**: ADR-025 cambia tres piezas de ADR-024: en la fase `data`,
`last_error` no lleva texto del proveedor (`response text omitted`); la redacción alcanza también a
URLs y secuencias tipo secreto; y, si el servidor no informa el código extendido, se lee del
comienzo del texto en todas las fases (con control de clase). La tabla de causas no cambia; sin
`ENHANCEDSTATUSCODES`, un `550 5.7.1` en RCPT TO pasa de `recipient` a `config`.

| Causa | Clase | Log por intento | Resumen (regla completa en ADR-024 §1–§2) |
|---|---|---|---|
| `network` | Recuperable | `WARN` | Timeout (de una etapa o del presupuesto), conexión rechazada o cortada, DNS |
| `transient` | Recuperable | `WARN` | Toda respuesta `4xx`, en cualquier fase |
| `config` | Recuperable | `ERROR` | Todo `5xx` de la fase de conexión (saludo, EHLO, STARTTLS, AUTH); todo `5xx` de MAIL FROM; `5xx` de RCPT TO o DATA que no identifica al destinatario; TLS, STARTTLS o AUTH no disponibles; error no clasificado |
| `recipient` | **Definitivo** | `WARN` | `5xx` en RCPT TO o DATA con código extendido `5.1.x`/`5.2.x` (informado por el servidor o leído del comienzo del texto, ADR-025 §3); `550`/`551`/`553` en RCPT TO sin código extendido; dirección inválida antes de conectar |
| `bug` | **Definitivo** | `ERROR` | Plantilla inexistente, payload ilegible o incompleto, asunto inválido |

**Efecto de cada resultado de `Handle`**:

| Resultado | Efecto en el mensaje | Log |
|---|---|---|
| `nil` | `MarkSent`: `status = sent`, payload borrado, `last_error = NULL` | `INFO` `outcome=sent` |
| Recuperable y quedan intentos | `MarkRecoverable`: `attempts+1`, `next_attempt_at = now + backoff` (1, 5, 15, 60 min, 6 h, y 6 h en adelante), `last_error = LastError()` | Nivel de la causa, `outcome=retry` |
| Recuperable en el 8.º intento | `MarkFailed`: `status = failed`, payload borrado, `last_error` | `ERROR` `outcome=failed`, `reason=max_attempts` |
| Definitivo | `MarkFailed` al primer intento | Nivel de la causa, `outcome=failed` |
| Cualquier fallo en la fase `connection` | Lo de arriba según la causa **y** el ciclo termina sin intentar el resto del lote (ADR-024 §4) | — |
| Error que no es `DeliveryError` ni cancelación | Se trata como `DeliveryError{Cause: config, Phase: unknown, Detail: "unclassified handler error"}`; un `context.DeadlineExceeded` con el contexto del ciclo vivo, como `{network, unknown, "timeout"}` | `ERROR` con `err_type` (`%T`), nunca el texto del error |
| `context.Canceled` / `db.ErrCanceled`, o el contexto del ciclo cancelado | **Ninguno**: el mensaje queda exactamente como estaba (`pending`, sin sumar `attempts`, sin mover `next_attempt_at`, sin `last_error`); se reintenta en el próximo arranque | `INFO` `outcome=canceled` |
| SMTP aceptó pero el `COMMIT` falló | Reenvío posterior: **entrega al menos una vez** (aceptado; los enlaces son de un solo uso) | Ver la tabla siguiente |

**Fallos del `Dispatcher` fuera de la entrega** (aislamiento por mensaje, INV-31, ADR-024 §6):

| Paso que falla | Error | Efecto | Log |
|---|---|---|---|
| `LockDueMessage` | cualquiera salvo cancelación | Termina el ciclo | `ERROR` `event=outbox_cycle_failed`, `err` |
| `AsTenant` o `GetMessage` | `db.ErrUnavailable` | Termina el ciclo, sin aplazar | `ERROR` `event=outbox_cycle_failed`, `err` |
| `AsTenant` o `GetMessage` | cualquier otro (`db.ErrPrivilege`, `22023` rol inexistente, `db.ErrNotFound`, …) | `ROLLBACK`; aplaza en otra transacción; sigue con el lote | `ERROR` `outcome=deferred`, `step` ∈ {`as_tenant`, `get_message`}, `message_id`, `tenant_id`, `defer_seconds`, `err`; con `db.ErrPrivilege`, además `security_event=rls_violation` (INV-19) |
| Payload ilegible (JSON) | — | `MarkFailed` con `last_error = "bug compose: invalid payload"` | `ERROR` `outcome=failed` |
| `MarkSent`, `MarkRecoverable` o `MarkFailed` | `db.ErrUnavailable` | Termina el ciclo; el mensaje queda `pending` | `ERROR` `event=outbox_cycle_failed`, `err` |
| `MarkSent`, `MarkRecoverable` o `MarkFailed` | cualquier otro | `ROLLBACK`; aplaza en otra transacción; sigue con el lote (evita reenviar cada 2 s un mensaje que no se puede marcar) | `ERROR` `outcome=deferred`, `step=mark`, `err` |
| El aplazamiento (`DeferMessage`) | cualquiera | Termina el ciclo | `ERROR` `event=outbox_cycle_failed`, `err` |

- **Aplazar** (`DeferMessage`, `:execrows`, en `worker.sql`, como `crm_worker`): actualiza **solo**
  `next_attempt_at`, con tres condiciones: el `id`, `status = 'pending'` y que `next_attempt_at`
  siga siendo el valor leído por `LockDueMessage`. 0 filas = otro worker ya lo procesó; no es
  error. `LockDueMessage` devuelve además `next_attempt_at` y `created_at` (columnas que
  `crm_worker` ya puede leer). Su nombre se agrega a `queryrules.DefaultExceptions` (T-B112).
- **Demora**: `deferDelay(edad) = clamp(edad, 10 s, 15 min)`, con `edad = clock.Now() − created_at`
  (función pura con test propio; una edad negativa da 10 s). Para que sea determinista, `Enqueue`
  fija `created_at` y `next_attempt_at` con `clock.Now()` (DD-18; resuelve también el hallazgo M6 de
  los dos relojes).
- `err` va en el log **solo** para errores de base de datos y del `Dispatcher`; **nunca** el
  `error` de una entrega (INV-30): para eso están `error_cause`, `smtp_phase`, `smtp_code` y
  `last_error`. `Run` loguea `outbox_cycle_failed` con `err`.

**Contextos y presupuesto** (DD-35, INV-29): la transacción de cada mensaje corre con
`context.WithoutCancel(ctxDelCiclo)`; `Handle` recibe `context.WithTimeout(ctxDelCiclo,
outbox.SendBudget)` (20 s). Un apagado durante `Handle` cancela el *dial*; si go-mail ya estaba en
la conversación, `Handle` vuelve en ≤ 20 s: con éxito se marca `sent`; con `context.Canceled`, el
mensaje queda como estaba.

El cambio de rol de cada mensaje sigue siendo `InSystemTx(crm_worker)` → `AsTenant`, sin reintento
dentro de la transacción (INV-27). Un `42501` transitorio de DD-34 ahora aplaza el mensaje 10 s
(en vez de volver a tomarlo en el ciclo siguiente y frenar a los demás).

---

## 10. Seguridad

### 10.1 Autenticación y sesión

- Contraseñas: argon2id en formato PHC con parámetros mínimos de OWASP (m = 19 MiB, t = 2,
  p = 1), sal aleatoria de 16 bytes; *rehash* al iniciar sesión si los parámetros guardados son
  más débiles que los vigentes (ADR-007). La verificación corre bajo un **semáforo** de
  concurrencia (default 4) para que una ráfaga de logins no agote la memoria (19 MiB por hash). Quien
  deriva dentro de una transacción reserva el cupo antes de abrirla (DD-45, INV-36): ningún flujo
  espera el semáforo con una conexión del pool tomada.
- Token de sesión: 32 bytes de `crypto/rand`, base64url en la cookie; en la base, SHA-256.
- Cookie: `__Host-crm_session`; `HttpOnly; Secure; SameSite=Lax; Path=/`, sin `Domain`,
  `Max-Age` calculado desde `sessions.expires_at` (`604800` segundos con el plazo absoluto por
  defecto). `Secure` **siempre**, en todos los entornos:
  no hay variable que lo quite (INV-23, DD-24).
- Vencimiento por defecto: **24 h sin uso** o **7 días** desde el login, lo primero que ocurra
  (DD-10, P-5); `SESSION_IDLE` y `SESSION_ABSOLUTE` permiten otros plazos.
- Sin fijación de sesión: el token siempre lo genera el servidor al autenticar; una cookie
  entrante nunca se reutiliza como sesión nueva.
- Revocación: logout (esa sesión), reset de contraseña (todas las del usuario), desactivación
  (todas). Cambio de rol: no revoca, porque el rol se lee de la base en cada request, y las operaciones de
  administración de usuarios vuelven a leer sesión, rol y estado del actor bajo el lock de la empresa
  (DD-44): un request en curso de un admin recién bajado o desactivado no usa la autoridad que perdió. Reactivar no
  reabre sesiones revocadas.

### 10.2 CSRF

1. `http.CrossOriginProtection` (Go ≥ 1.25) envuelve el mux raíz: rechaza métodos no seguros de
   origen cruzado usando `Sec-Fetch-Site` y, si falta, comparando `Origin` con `Host`. Su *deny
   handler* responde `403 problem+json` con `code: forbidden` (DD-30).
2. `SameSite=Lax`: el navegador no manda la cookie en `POST` de otro sitio.
3. Los endpoints JSON exigen `Content-Type: application/json` (`415` si no): un formulario HTML
   de otro sitio no puede mandarlo sin *preflight* CORS, y la API no habilita CORS.

La capa 1 deja pasar requests sin `Sec-Fetch-Site` ni `Origin` (navegadores muy viejos, clientes
no navegador); las capas 2 y 3 cubren ese hueco. `PUT /tenant/logo` es `multipart` (enviable
desde un formulario), así que depende de las capas 1 y 2.

En desarrollo con el *proxy* de Vite, el navegador ve un solo origen (`https://localhost:5173`,
§10.5.1) y envía `Sec-Fetch-Site: same-origin`, que la capa 1 acepta sin configurar orígenes de
confianza.

### 10.3 Amenazas y mitigaciones

| Amenaza (OWASP 2021) | Vector concreto en 001 | Mitigación |
|---|---|---|
| A01 Broken Access Control | Leer o modificar usuarios/empresa de otra empresa por id (IDOR) | Filtro explícito + RLS con rol por empresa + FKs compuestas + `404` (INV-01..07, INV-12); tests de aislamiento en BD y HTTP (T-B110, T-B801..T-B804) |
| A01 | Operador invita, cambia roles, reactiva o edita la empresa | `RequirePermission(settings.manage)` por grupo de rutas; test de matriz (T-B207) y por endpoint (T-B802) |
| A01 | Dejar la empresa sin administrador por concurrencia | Lock `FOR NO KEY UPDATE` de la fila `tenants` (INV-10, DD-40) + tests concurrentes (T-B603, T-B604) + regresión del modo del lock (T-B604) |
| A01 | Datos de otra empresa desde la caché del navegador en un celular compartido (logo con URL fija, JSON cacheado) | `no-store` en toda la API (DD-28); logo con `private, no-cache` + `ETag` por objeto (DD-23); INV-21; tests T-B203, T-B705, T-B801 |
| A01 | Un reintento que tape una violación real de RLS | El reintento de DD-34 solo aplica al `SET LOCAL ROLE` inicial de `InTenantTx`, antes de ejecutar nada; un `42501` dentro de `fn` o en cualquier otro cambio de rol sigue siendo `500` + `rls_violation` (INV-19, INV-27, T-B103) |
| A02 Cryptographic Failures | Clave de la CA local de `mkcert` de un desarrollador (permite interceptar HTTPS de ese equipo) | La CA es por equipo, queda en el directorio de mkcert y nunca se versiona ni comparte; `.certs/` (certificado y clave del servidor de desarrollo) está en `.gitignore`; en CI la CA se crea en el runner y muere con él (R-14) |
| A07 Identification & Auth Failures | Fuerza bruta / *credential stuffing* | Bloqueo 5/15 min por email + rate limit por IP + argon2id |
| A07 | Evasión del rate limit por IP: el cliente escribe `X-Forwarded-For`, rota direcciones IPv6, o todo el tráfico llega con la IP del proxy (límite global) | IP solo desde `httpx.ClientIP`, XFF de derecha a izquierda y solo desde `TRUSTED_PROXIES` (vacía por defecto; `0.0.0.0/0` y `::/0` rechazados); clave /64 en IPv6 (DD-32, INV-25, T-B219) |
| A07 | Enumeración de cuentas | **Aceptada solo en el registro** (P-4, DD-19): `409 email_already_registered` confirma la existencia, sin otros datos (INV-20). Mitigación: rate limit de signup 5/h por IP contando rechazos (DD-9), costo de argon2id por intento, métrica y evento `signup_email_exists` para detectar barridos. Login y reset **siguen no enumerables** (INV-13): mensajes idénticos, hash ficticio, bloqueo también para emails inexistentes, `202` constante. El tiempo de respuesta del reset no se iguala: riesgo residual aceptado (DD-39, R-7) |
| A07 | Robo de sesión | `HttpOnly`, `Secure` siempre, `__Host-`, revocación inmediata, 24 h de inactividad / 7 días de vida |
| A07 | Token de reset/invitación filtrado | Un solo uso, vencimiento corto, hash en base, fragmento en el enlace (DD-14), borrado del payload del outbox (INV-09) |
| A03 Injection | SQL | Solo queries parametrizadas de sqlc; el único identificador dinámico (nombre de rol) se deriva de un UUID y se sanea con `pgx.Identifier`; la función de aprovisionamiento recibe `uuid` tipado y usa `format('%I')` |
| A03 | XSS en la SPA | CSP con `script-src 'self'` sin inline en todo documento HTML (§10.7, ADR-019); la cookie de sesión es `HttpOnly` |
| A03 | Inyección de cabeceras de email | Emails validados con `net/mail.ParseAddress` y sin `\r`/`\n`; el nombre del invitado no va en cabeceras |
| A04 Insecure Design | CSRF | §10.2 |
| A05 Security Misconfiguration | Errores con detalles internos | problem+json sin stack ni SQL; headers `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` en **todas** las respuestas (API, ops y SPA) y `Strict-Transport-Security` en todas salvo en modo local (DD-24); `Cache-Control: no-store` en toda la API (DD-28) |
| A05 | Cookie sin `Secure` o `http://` en producción | Imposible por construcción: `APP_BASE_URL` solo acepta `https://` y no existe variable que quite `Secure` (DD-24, INV-23, T-B002) |
| A05 | Certificado de desarrollo desplegado en producción | `TLS_CERT_FILE`/`TLS_KEY_FILE` solo se aceptan en modo local; con un `APP_BASE_URL` real, el binario no arranca (DD-24, T-B002) |
| A05 | `TRUSTED_PROXIES` sin configurar detrás del proxy del hosting | Default seguro (no se confía en nadie); el síntoma (todas las IPs iguales, `429` masivos) está en el runbook §12.3; paso obligatorio del despliegue en P-1 |
| A05 | Privilegios excesivos en BD | `crm_app` sin privilegios; roles por columna; `CREATEROLE` aislado en una función `SECURITY DEFINER` (§10.4). La lectura de catálogo de DD-34 no requiere privilegios nuevos: `pg_catalog.pg_auth_members` es legible por `PUBLIC` por defecto |
| A05 | SPA desactualizada o HTML cacheado como JS | `index.html` con `no-cache`; archivos inexistentes con extensión → `404` (nunca `index.html`); assets con hash `immutable` (§10.7) |
| A08 Software & Data Integrity | Subida de archivo malicioso (SVG con script, bomba de descompresión, cuerpo gigante) | Solo PNG/JPEG por *magic bytes*; archivo ≤ 2 097 152 bytes y cuerpo ≤ 2 162 688 bytes con lectura acotada (DD-31); `image.DecodeConfig` ≤ 2000×2000 antes de decodificar la imagen, que después se decodifica completa para rechazar una dañada; un JPEG con más de 100 pasadas (marcadores `SOS`) se rechaza antes de decodificarlo, al subirlo y al generar un PDF, porque un archivo chico con miles de pasadas ocupa muchos segundos de CPU (nota 2027-01-01 de ADR-011); se sirve con tipo fijo y `nosniff` (INV-24) |
| A09 Logging Failures | Falta de trazas de seguridad | `audit_log` (FR-008) + logs con `security_event` (login fallido, bloqueo, violación RLS, email existente en registro, CSRF rechazado) y la IP real del cliente (DD-32) |
| A09 (datos sensibles en trazas) | Una credencial o un token quedan en una traza que no se borra (`audit_log.data`, `outbox_messages.last_error`, logs del worker) | `audit.Recorder` rechaza credenciales por clave, valor y tipo, también incrustadas en un texto (p. ej. un enlace con `#token=…`; DD-37 (4), INV-32), y `data` lleva solo las claves del catálogo (DD-37 (5)); `last_error` sin texto del proveedor en la fase `data` y con redacción de `@`, URLs y secuencias tipo secreto (ADR-025, INV-30) |
| A09 | `ERROR` falsos que tapan bugs reales (clientes que cortan la conexión; `SET ROLE` denegados por la caché de PostgreSQL) | `db.ErrCanceled` → log `INFO` `client_canceled`, nunca `ERROR` (§9.2); el `42501` del cambio de rol se envuelve con el paso y el rol, y el reintento exitoso es `WARN` `set_role_retry`, no `ERROR` (DD-34) |
| A09 | Secretos en logs | Redacción de `password`, `token`, `Cookie`, `Set-Cookie`, payload del outbox |
| DoS de aplicación | Ráfaga de hashes, bodies grandes | Semáforo de argon2id, `http.MaxBytesReader` (JSON 64 KB, logo DD-31), timeouts de servidor (`ReadHeaderTimeout` 5 s, `ReadTimeout` 15 s, `WriteTimeout` 30 s), `statement_timeout` 5 s en `crm_app` |
| DoS de aplicación | Ráfaga de registros simultáneos que esperan el lock de `crm_tenant` y retienen conexiones del pool | `lock_timeout` 2 s + `503` con `Retry-After` (DD-33, INV-26), rate limit de signup (DD-9), transacción de registro corta (R-b) |
| A01 | Un administrador bajado o desactivado retiene un request (p. ej. el body de un `PUT`) y lo suelta después de la baja para volver a ascenderse, reactivarse o invitar a otro admin | Revalidación de la sesión y del actor bajo el lock de la empresa (DD-44, INV-35, T-B1001) |
| A07 | Registro con el email de un tercero: *squatting* y cuenta pre-secuestrada (el dueño real recupera por el reset una empresa donde el atacante conserva un admin) | Invitar exige email verificado, el reset verifica, cupo por usuario del reenvío y aviso en el email (DD-46, INV-37, T-B1009); residual en R-23 |
| A04 Insecure Design | Un Administrador reserva el email de un tercero invitándolo (y desactivándolo) | Riesgo aceptado (DD-47, R-20): queda auditado y lo acota DD-48; salida estructural en DD-2 |
| DoS de aplicación | Ráfaga de logins que esperan el semáforo de argon2id con conexiones del pool tomadas y dejan sin pool a todas las empresas | Cupo del hasher antes de la conexión (DD-45, INV-36, T-B1003) |
| DoS / abuso del remitente | Invitaciones sin límite: la cola global del outbox se desplaza y el remitente se usa para correo masivo | Cupos por empresa y por IP en invitar y reactivar (DD-48, T-B1005); señal `outbox_oldest_pending_seconds` (§12.3) |
| DoS persistente | Registros masivos desde muchos prefijos que dejan roles `crm_t_*` permanentes y acercan el techo de DD-33 R-f | Cupo global de registros y alerta de ritmo (DD-49, R-21, T-B1007) |
| A06 Vulnerable and Outdated Components | Una dependencia del binario, o la librería estándar de la versión de Go fijada, tiene una vulnerabilidad publicada que el código alcanza | `govulncheck` (ADR-026): bloqueante en PR y en `main`, corrida diaria sobre `main`, procedimiento de ADR-026 §4 y runbook §12.3; `toolchain` igual en `go.mod` y `tools.mod` (I-2); T-B1101 |

### 10.4 El riesgo de `CREATEROLE` y cómo se acota

- `CREATEROLE` lo tiene solo `crm_provisioner` (`NOLOGIN`). `crm_app` **no** es miembro de
  `crm_provisioner`: solo puede, vía `crm_signup`, ejecutar
  `provisioning.provision_tenant_role(p_tenant_id uuid)`.
- La función es `SECURITY DEFINER`, dueña `crm_provisioner`, con
  `SET search_path = pg_catalog, pg_temp`. Recibe un `uuid` (no texto libre), deriva el nombre
  `crm_t_<hex>`, crea el rol `NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION
  NOBYPASSRLS` si no existe, lo hace miembro de `crm_tenant` y concede su membresía a `crm_app`
  con `INHERIT FALSE, SET TRUE`. Es idempotente.
- Desde PostgreSQL 16 un rol con `CREATEROLE` solo administra roles sobre los que tiene
  `ADMIN OPTION` y no puede otorgar atributos que no tiene (p. ej. `BYPASSRLS`), así que ni
  siquiera la función podría crear un rol con bypass.
- `pg_hba.conf` acepta conexiones solo de `crm_app` y `crm_owner` (y el DBA), así que un rol
  creado indebidamente no puede usarse para conectarse.
- **Lo que no protege**: una inyección SQL con ejecución arbitraria bajo `crm_app` podría hacer
  `SET ROLE` a cualquier rol de empresa. Es el mismo límite que tiene la alternativa con variable
  de sesión; la defensa contra eso es no tener SQL dinámico (sqlc, T-B011).
- **Costos operativos**: el `GRANT crm_tenant` de la función serializa los registros concurrentes
  hasta el fin de cada transacción de registro (DD-33); y la membresía nueva que concede a
  `crm_app` no siempre la ve enseguida otra conexión del pool (DD-34).

### 10.5 Secretos y configuración

Variables de entorno (nunca en el repo, nunca en logs): `DATABASE_URL` (`crm_app`),
`DATABASE_MIGRATION_URL` (`crm_owner`, solo para `crm migrate`), `AUTH_HMAC_KEY` (≥ 32 bytes,
para `login_throttles`), `SMTP_HOST/PORT/USERNAME/PASSWORD/FROM`, `S3_ENDPOINT/BUCKET/ACCESS_KEY/
SECRET_KEY/USE_SSL`, `APP_BASE_URL` (obligatoria, `https://`), `APP_LINK_RESET` (default
`/reset-password`), `APP_LINK_VERIFY` (default `/verify-email`), `APP_LINK_INVITATION` (default
`/accept-invitation`), `SESSION_IDLE` (default `24h`), `SESSION_ABSOLUTE` (default `168h`),
`HTTP_ADDR` (default `:8080`), `METRICS_ADDR` (default `127.0.0.1:9090`), `TRUSTED_PROXIES`
(lista de CIDR separada por comas; default vacía, DD-32), y **solo en modo local**
`TLS_CERT_FILE` / `TLS_KEY_FILE` (rutas a archivos PEM). **`COOKIE_SECURE` no existe** (DD-24):
la cookie es siempre `Secure`.

Reglas de validación (DD-24). **Modo local** = el host de `APP_BASE_URL` es `localhost` o
`127.0.0.1` (cualquier puerto):

| `APP_BASE_URL` | Sin `TLS_*` | Con `TLS_CERT_FILE` y `TLS_KEY_FILE` |
|---|---|---|
| `https://<dominio real>` | válido (producción: el TLS lo termina el hosting; `crm serve` escucha HTTP plano en `HTTP_ADDR`) | **error**: TLS propio solo en modo local |
| `https://localhost[:puerto]` o `https://127.0.0.1[:puerto]` | válido (HTTP plano: tests y `curl`; un navegador no tendrá sesión) | válido: `crm serve` escucha **HTTPS** en `HTTP_ADDR` (desarrollo y E2E con navegador) |
| cualquier `http://` | error | error |

Además: solo una de las dos `TLS_*` → error que nombra la que falta; `APP_BASE_URL` sin esquema o
con otro esquema → error. Que los archivos existan y formen un par válido lo verifica `crm serve`
**al arrancar, antes de escuchar** (error que nombra la variable, nunca el contenido). En modo
local no se envía `Strict-Transport-Security` (DD-24).

Reglas de `TRUSTED_PROXIES` (DD-32):

| Valor | Resultado |
|---|---|
| Vacía o ausente | válido: no se confía en ningún proxy (`X-Forwarded-For` se ignora siempre) |
| `10.0.0.0/8,2001:db8::/32` (CIDR IPv4 e IPv6, con espacios opcionales alrededor de las comas) | válido |
| Una IP sin prefijo (`10.1.2.3`) | válido, equivale a `/32` (o `/128` en IPv6) |
| `0.0.0.0/0` o `::/0` (solos o dentro de la lista) | **error**: confiar en cualquiera hace falsificable la IP |
| Un CIDR inválido | error que nombra la variable y la posición del valor inválido |

#### 10.5.1 Desarrollo local y E2E con HTTPS (H-10)

**Una vez por equipo**: instalar `mkcert` (en Linux, también `certutil`: paquete `libnss3-tools`
o equivalente), correr `mkcert -install` (crea una CA local y la agrega a los almacenes de
confianza del sistema y de los navegadores) y `make dev-certs`, que genera
`.certs/localhost.pem` y `.certs/localhost-key.pem` para `localhost` y `127.0.0.1`. `.certs/`
está en `.gitignore`. La clave de la CA (`rootCA-key.pem`, en `mkcert -CAROOT`) **no se comparte
ni se copia al repo**: con ella se puede interceptar HTTPS de ese equipo (R-14).

| Modo | `crm serve` | El navegador abre | `APP_BASE_URL` |
|---|---|---|---|
| Binario completo (y E2E) | `HTTP_ADDR=:8443`, `TLS_CERT_FILE=.certs/localhost.pem`, `TLS_KEY_FILE=.certs/localhost-key.pem` | `https://localhost:8443` | `https://localhost:8443` |
| Vite + API | Igual que arriba | `https://localhost:5173` (Vite con `server.https` y el mismo certificado; *proxy* de `/api` a `https://localhost:8443` **sin** `changeOrigin`) | `https://localhost:5173` (los enlaces de email abren Vite) |
| Solo backend (`curl`, sin navegador) | Sin `TLS_*` (HTTP plano en `:8080`) | — | `https://localhost:8080` (los enlaces de email no se abren) |

En desarrollo `TRUSTED_PROXIES` queda vacía: el *proxy* de Vite corre en la misma máquina y la IP
que se registra es la de loopback, que es la correcta para ese entorno.

**Bucket de desarrollo** (décima tanda, 2026-10-06; T-B707). `compose.yaml` crea el bucket del
modo local (`S3_BUCKET`, default `crm-dev`) con el *healthcheck* del servicio `minio`, en forma
exec y sin shell: `mc mb --ignore-existing local/<bucket>`, con el alias `local` definido por la
variable `MC_HOST_local` del contenedor (`http://<MINIO_ROOT_USER>:<MINIO_ROOT_PASSWORD>@127.0.0.1:9000`,
con los mismos defaults). El servicio queda `healthy` solo cuando MinIO atiende **y** el bucket
existe, así que `docker compose up -d --wait` termina con el bucket listo, también después de
`down -v`. No se agrega ningún servicio ni imagen (DD-36 y el test de
`internal/testsupport/containers` no cambian). Descartado: un servicio `minio-init` de una sola
ejecución (Compose reporta error con `up --wait` cuando un contenedor de una sola ejecución
termina y ningún servicio depende de él; comportamiento reportado, no verificado en este repo, y
el README y los checkpoints usan `--wait`) y un paso manual en el README (hay que repetirlo
después de cada `down -v`). **Supuesto a validar** al implementar: la imagen de DD-36 trae `mc` (el
Dockerfile actual de coollabsio/minio lo copia en `/usr/bin/mc`; comprobar con
`docker run --rm --entrypoint mc <referencia> --version`). Si no lo trae, no se elige otra imagen
por cuenta propia: aviso al arquitecto (respaldo: el paso manual en el README).

Node no usa el almacén del sistema: para que el *proxy* de Vite (y cualquier script de Node que
llame al backend) confíe en el certificado, `NODE_EXTRA_CA_CERTS="$(mkcert -CAROOT)/rootCA.pem"`
(documentado por mkcert). La configuración de Vite y Playwright la define `ui.md` §21.3.

**En CI**:

- `make check` (backend) **no** necesita certificados: los tests HTTP que encadenan requests con
  la cookie usan `httptest.NewTLSServer`, cuyo cliente (`srv.Client()`) ya confía en el
  certificado de prueba (nota en ADR-012).
- **Job de E2E**: instalar `mkcert` (versión fijada, checksum verificado) y `certutil`;
  `mkcert -install`; `make dev-certs`; levantar `crm serve` como en el modo "Binario completo";
  `NODE_EXTRA_CA_CERTS` para el proceso de Playwright si lo necesita. La CA se crea en el runner y
  muere con él. Que Chromium y WebKit de Playwright confíen en esa CA es el supuesto S-12;
  respaldo: `ignoreHTTPSErrors`, solo si el service worker registra igual (T-F703).

### 10.6 Datos personales

Marcados en `data-model.md` §5: `users.email`, `users.name`, `sessions.ip`, `sessions.user_agent`,
`audit_log.ip`, `audit_log.user_agent`, `outbox_messages.recipient`/`payload`, datos de contacto de
`tenants` (el CUIT de un monotributista identifica a una persona) y, si conserva metadatos EXIF, el
logo (R-13). Secretos derivados: `users.password_hash`, `*.token_hash`. Las IP guardadas son las
del cliente según DD-32, nunca las del proxy.

### 10.7 Cabeceras y caché por tipo de respuesta (DD-22, DD-23, DD-28, DD-29; ADR-019)

| Respuesta | `Cache-Control` | Otras cabeceras | Compresión |
|---|---|---|---|
| Toda respuesta (API, ops, SPA) | — | `X-Request-Id`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Strict-Transport-Security` (**salvo en modo local**, DD-24) | — |
| `/api/v1/*` (JSON, problem+json, `202`, `204`) | `no-store` | — | No |
| `405` de `/api/v1/*` | `no-store` | `Allow` con los métodos que admite la ruta | No |
| `503` del registro por lock (DD-33) | `no-store` | `Retry-After: 2` | No |
| `GET /api/v1/tenant/logo` (`200`, `304`) | `private, no-cache` | `ETag`, `Content-Type` fijo (`image/png` o `image/jpeg`) | No (imagen ya comprimida) |
| `/healthz`, `/readyz` | `no-store` | — | No |
| `index.html` y el *fallback* de rutas de la SPA | `no-cache` | `Content-Security-Policy` (abajo) | gzip |
| `/assets/*` (nombre con hash) | `public, max-age=31536000, immutable` | — | gzip (JS, CSS) |
| `/sw.js`, `/manifest.webmanifest`, `/offline.html` | `no-cache` | tipos `text/javascript`, `application/manifest+json`, `text/html` + CSP | gzip |
| `/icons/*`, `/favicon.*` | `public, max-age=86400` | — | No |
| Archivo con extensión inexistente (fuera de `/api/`) | `no-store` | `text/plain`, `404` (nunca `index.html`) | — |

CSP de los documentos HTML (ADR-019):

```text
default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data:;
font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; object-src 'none';
base-uri 'none'; form-action 'self'; frame-ancestors 'none'
```

Las reglas del handler de la SPA (métodos, *fallback*, `503` sin `index.html`) son las de
`ui.md` §21.1; las prueba T-F007 (código Go, lo implementa `backend-developer`).

---

## 11. Estructura de paquetes

```
crm/
├── cmd/crm/                    # main: subcomandos `serve`, `migrate`, `tenants reprovision-roles`; importa time/tzdata
├── internal/
│   ├── app/                    # composition root: dependencias, mux raíz (API, ops, SPA), servidor HTTP o HTTPS local, arranca el worker y registra sus tareas periódicas
│   ├── platform/               # técnico, sin dominio
│   │   ├── config/             # env → struct tipado; valida al arrancar (DD-24, DD-32)
│   │   ├── db/                 # pgxpool, TxRunner/Tx, cambio de rol (con la lectura de catálogo y el reintento de DD-34), MapError, interfaz DBTX de sqlc
│   │   ├── httpx/              # problem+json, DecodeJSON, ClientIP, middlewares genéricos, security headers, CSRF deny, 405
│   │   ├── clock/              # Clock inyectable (tests de vencimientos, DD-18)
│   │   ├── ids/                # UUIDv7
│   │   ├── securetoken/        # generación de tokens aleatorios y su hash SHA-256
│   │   ├── password/           # Hasher argon2id (PHC) con semáforo
│   │   ├── ratelimit/          # token bucket por clave, en memoria; clave de IP (/64 en IPv6)
│   │   ├── audit/              # Recorder → audit_log
│   │   ├── outbox/             # Enqueue + Dispatcher (worker y tareas periódicas) + DeliveryError (ADR-024) + store/worker.sql
│   │   ├── mailer/             # puerto Mailer + adaptador SMTP (go-mail) con la clasificación de fallos de ADR-024; las plantillas viven en identity/emails
│   │   └── objectstore/        # puerto ObjectStorage + adaptador S3 (minio-go)
│   ├── authz/                  # Role, Permission, matriz FR-007, Principal, RequirePermission
│   ├── industrytemplate/       # catálogo embebido de plantillas (catalog.json) + puerto Seeder (002 lo completa)
│   ├── identity/               # módulo: usuarios, credenciales, sesiones, tokens, invitaciones
│   │   ├── user.go             # tipos User, Status, tabla de transiciones
│   │   ├── session.go          # tipos Session, políticas de vencimiento
│   │   ├── throttle.go         # política de bloqueo (función pura)
│   │   ├── service.go          # casos de uso
│   │   ├── cleanup.go          # tarea periódica de limpieza de sus tablas (PeriodicTask)
│   │   ├── middleware.go       # Authenticate: resuelve la sesión y deja el Principal en el ctx
│   │   ├── http.go             # handlers, DTOs, mapeo de errores a problem+json
│   │   ├── emails/             # plantillas es-AR embebidas (verificación, reset, invitación)
│   │   └── store/              # *.sql (incluidos auth_lookup.sql y cleanup.sql) + código generado por sqlc
│   ├── tenant/                 # módulo: empresa (registro, datos, logo)
│   │   ├── tenant.go           # tipo Tenant, validaciones (CUIT, zona horaria)
│   │   ├── logo.go             # límites del logo (DD-31), firma y dimensiones
│   │   ├── service.go          # Register, Update, SetLogo, RemoveLogo, GetLogo
│   │   ├── reprovision.go      # reaprovisionamiento de roles, una transacción por empresa (DD-33 R-d)
│   │   ├── http.go             # incluye la lectura acotada del multipart (DD-31)
│   │   └── store/              # *.sql (incluido provisioning.sql) + código generado por sqlc
│   └── testsupport/            # solo tests: pgtest, apitest (httptest.NewTLSServer + cookiejar), fixture, isolation, queryrules, reporules, containers (referencias de imágenes, DD-36), contract (validador del contrato con libopenapi-validator, T-B311; único paquete que importa esa librería), reprovision (integración de la reprovisión de roles, T-B906), perfbench (mediciones de T-B910; build tag `bench`, fuera de `make check`), sqlcspike (spike de sqlc)
├── web/                        # frontend (ADR-015, ADR-019); en Go, solo el paquete `web`:
│   ├── embed.go                #   //go:embed all:dist + NewHandler (T-F007/T-F008)
│   └── dist/                   #   build de Vite (ignorado por git salvo .gitkeep)
├── db/
│   ├── bootstrap/              # SQL de roles de clúster (lo corre el DBA una vez por clúster)
│   └── migrations/             # goose, SQL versionado; paquete Go con //go:embed
├── .certs/                     # solo desarrollo: certificado de mkcert (`make dev-certs`); ignorado por git
├── sqlc.yaml
├── Makefile                    # generate, lint, test, test-int, check, db-reset, dev-certs (+ web-build, build, check-all: T-F009)
├── compose.yaml                # dev: postgres:18, mailpit, minio (las mismas imágenes que internal/testsupport/containers, DD-36)
└── .github/workflows/ci.yml    # make check con Docker disponible (+ job de frontend y E2E: T-F009, T-F701)
```

Por qué así en Go (resumen de ADR-001):

- **Paquetes por dominio, no por capa técnica** (`identity/` en vez de `handlers/`, `services/`,
  `repositories/`): en Go un paquete es la unidad de encapsulamiento; agrupar por dominio deja
  lo interno sin exportar y evita paquetes "utils" que todos importan.
- **`internal/`**: el compilador impide que código fuera del módulo importe esos paquetes. La
  única excepción es `web`: `go:embed` solo embebe archivos que están en el directorio del
  paquete o debajo, y el build de Vite vive en `web/dist` (ADR-019, nota en ADR-001).
- **Interfaces del lado del consumidor**: `tenant` declara `AdminOnboarding` con solo los tres
  métodos que necesita de `identity`; `identity` no sabe que existe (en Go una interfaz se
  satisface sin declararlo). Así la dependencia va en un solo sentido y los tests de `tenant`
  pueden sustituirla si hiciera falta. Lo mismo con `outbox.PeriodicTask`: `platform/outbox` la
  declara, `identity` la satisface sin importarlo y `internal/app` las conecta.
- **`store/` por módulo**: sqlc genera un paquete por conjunto de queries; que cada módulo tenga
  el suyo hace visible (y verificable) qué tablas toca cada uno.
- **`db.Tx` explícito** en los métodos que participan de una transacción ajena: la firma dice
  que la operación es parte de algo atómico más grande (INV-14).
- **Mux raíz de la librería estándar + chi para la API**: el `ServeMux` alcanza para tres destinos
  fijos; chi sigue siendo el router de la API por los grupos con permisos y `chi.Walk` (ADR-002).
- **Límites del contrato como constantes, no como configuración** (`tenant.LogoMaxBytes`): una
  constante de Go no se puede cambiar en runtime, así que el límite es el mismo que publica el
  contrato en todos los entornos.
- **`netip.Addr` para la IP del cliente** (librería estándar): es un valor comparable, sin
  asignaciones, con `Unmap()` y prefijos (`netip.Prefix`) para `TRUSTED_PROXIES` y la clave /64.
- **El reintento de DD-34 vive dentro de `platform/db`, no en los servicios**: el llamador de
  `InTenantTx` no sabe que existe (la firma no cambia). Es el único lugar que sabe si `fn` ya
  empezó, que es justo la condición que hace seguro reintentar.
- **`*outbox.DeliveryError` es un tipo con datos, no un centinela** (ADR-024): un centinela
  (`errors.Is`) solo dice *qué* pasó; el `Dispatcher` necesita además la causa, la fase y el código,
  así que el adaptador devuelve un struct que implementa `error` y el `Dispatcher` lo recupera con
  `errors.As` aunque venga envuelto con `%w`. `Error()` devuelve el texto ya saneado: si alguien lo
  loguea por descuido, no sale el destinatario. La causa original queda en `Unwrap()` para los
  tests, nunca para los logs.
- **El validador del contrato es un helper de tests con errores como valores** (séptima tanda):
  `CheckResponse`, `CheckRequest` y `CheckSchema` devuelven `error` y no reciben `testing.TB`, así
  se pueden probar a sí mismos sin un `TB` falso; `Wrap` y `RequireRecorded` son los envoltorios
  finos que llaman a `t.Errorf`. Una dependencia de tests en un solo paquete (`depguard`) no llega
  al binario: `cmd/crm` nunca importa `testsupport`.

### 11.1 Interfaces que definen las fronteras (firmas)

```go
// ---------- internal/platform/config ----------
type TLSFiles struct {
    CertFile string // TLS_CERT_FILE
    KeyFile  string // TLS_KEY_FILE
}
type Config struct {
    // … resto de las variables de §10.5 (DATABASE_URL, SMTP_*, S3_*, APP_LINK_*, SESSION_*, …)
    AppBaseURL     *url.URL       // siempre https (DD-24)
    HTTPAddr       string         // HTTP_ADDR
    MetricsAddr    string         // METRICS_ADDR (default 127.0.0.1:9090): solo /debug/vars (§12.1)
    TLS            *TLSFiles      // nil salvo modo local con TLS_* (DD-24)
    TrustedProxies []netip.Prefix // TRUSTED_PROXIES; vacía = no se confía en nadie (DD-32)
}
func Load(getenv func(string) string) (Config, error) // valida las reglas de §10.5; no lee archivos
func (c Config) IsLocal() bool                        // host de APP_BASE_URL es localhost o 127.0.0.1

// ---------- internal/platform/httpx ----------
// ClientIP es el segundo middleware de la cadena común, después de RequestID (DD-32, INV-25):
// así el aviso bad_forwarded_for lleva request_id. logger es explícito (nunca slog.Default()).
func ClientIP(trusted []netip.Prefix, logger *slog.Logger) func(http.Handler) http.Handler
func ClientIPFrom(ctx context.Context) netip.Addr // siempre válida dentro de un request

// MaxUserAgentRunes es el CHECK (char_length(user_agent) <= 512) de sessions y audit_log (DD-38).
const MaxUserAgentRunes = 512
// NormalizeUserAgent: cada byte que no forma parte de una secuencia UTF-8 válida → un U+FFFD (lo
// que da range sobre un string), sin U+0000, primeras MaxUserAgentRunes runas (sin "…"). La
// llaman los dos escritores de user_agent (DD-38, INV-33).
func NormalizeUserAgent(raw string) string

// WithStatusLogLevel: si la respuesta final de next tiene status, la línea de Logging sale con
// level (DD-50). No aplica a un panic (ERROR) ni a un cliente que cortó (INFO, 499); SetLogLevel
// prevalece. No-op fuera de Logging. No envuelve el ResponseWriter. La usa spaUnlessAPI para el
// 503 de la SPA sin compilar.
func WithStatusLogLevel(status int, level slog.Level, next http.Handler) http.Handler

// SetLogPrincipal anota la empresa y el usuario de la sesión para la línea de Logging (DD-12;
// decimonovena tanda; INV-38). La llama solo identity.Authenticate, después de resolver
// la sesión. No-op fuera de Logging o si algún id es uuid.Nil. Recibe los ids y no el Principal:
// httpx no importa authz, y el SessionID no llega a la plataforma.
func SetLogPrincipal(r *http.Request, tenantID, userID uuid.UUID)

// ---------- internal/platform/ratelimit ----------
// IPKey devuelve la clave de rate limit de una IP: la IPv4 completa (/32) o el /64 de una IPv6.
func IPKey(ip netip.Addr) netip.Prefix

// KeyFunc extrae la clave del cupo de un request. ok == false es un bug de cableado (la ruta no
// tiene lo que la clave necesita): responde 500 (decimosexta tanda, DD-48).
type KeyFunc func(r *http.Request) (key string, ok bool)

// MiddlewareBy es Middleware con otra clave: por empresa (DD-48, la arma internal/app desde el
// Principal), por usuario (reenvío de la verificación, DD-46 (3) con la enmienda H-16; userKey
// de internal/app, después de Authenticate) o constante (cupo global del registro, DD-49).
// Middleware(l) equivale a MiddlewareBy(l, clave por IP).
func MiddlewareBy(limiter *Limiter, key KeyFunc) func(http.Handler) http.Handler

// ---------- internal/app ----------
type RootDeps struct {
    API       http.Handler // router chi montado en /api/ (con no-store, rate limit, auth)
    Liveness  http.Handler // GET /healthz
    Readiness http.Handler // GET /readyz
    SPA       http.Handler // web.NewHandler(dist); en tests del backend, un stub
}
// NewRootHandler arma el mux raíz y lo envuelve con los middlewares comunes (DD-22).
// CommonMiddleware recibe si el modo es local (omite HSTS, DD-24) y los proxies de confianza (DD-32).
func NewRootHandler(deps RootDeps, common CommonMiddleware) http.Handler
// NewServer arma el *http.Server con los timeouts de §10.3 y, si cfg.TLS != nil, carga el par de
// certificados antes de escuchar (error que nombra la variable si falla). Duodécima tanda: root nil
// → error (con Handler nil, net/http usaría http.DefaultServeMux, donde el init de expvar ya
// registró /debug/vars).
func NewServer(cfg config.Config, root http.Handler) (*http.Server, error)
// NewMetricsServer arma el *http.Server de la interfaz interna (Addr = cfg.MetricsAddr, §12.1;
// duodécima tanda): ServeMux propio con solo GET /debug/vars → expvar.Handler(); nunca
// http.DefaultServeMux, sin la cadena común y sin rutas de la API, ops ni SPA; timeouts de §10.3,
// sin TLS. No devuelve error: no carga archivos.
func NewMetricsServer(cfg config.Config) *http.Server
// Serve atiende srv en ln hasta que ctx se cancela y después lo apaga ordenadamente (plazo: T-B909).
// crm serve la llama una vez por servidor, cada una con su par: (NewServer, listener de HTTP_ADDR)
// y (NewMetricsServer, listener de METRICS_ADDR) (regla (4) de T-B801).
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, logger *slog.Logger) error
// ReadinessHandler responde GET /readyz (§12.2; duodécima tanda): una InSystemTx(RoleAuth) con
// ReadinessTimeout en total (incluye esperar una conexión del pool) lee db.SchemaVersion y la compara
// con expected. 200 {"status":"ok"} si son iguales; si no, 503 {"status":"unavailable"} y log
// event=readiness_failed con reason (nunca versiones en la respuesta). Nunca responde 500 (INV-19).
func ReadinessHandler(runner db.TxRunner, expected int64, logger *slog.Logger) http.Handler
const ReadinessTimeout = time.Second
// PeriodicTasks: las tareas que el Dispatcher corre además de enviar (T-B902, T-B904; decimotercera
// tanda): identity.Cleanup (1 h), outbox.Stats y tenant.RoleInventory (1 min) y, desde 004 (ADR-037,
// T-004-B610), el barrido de limpieza de adjuntos retirados (1 h), que construye
// projects.AttachmentCleanupSweep(companies). Es el único lugar que decide cuáles corren; crm serve
// las pasa a outbox.NewDispatcher con el mismo *project.Service que atiende la API (mismo
// ObjectStorage medido) y el *tenant.Service como directorio de empresas. projects y companies son
// obligatorios: nil hace panic al construir, para que el barrido nunca quede afuera en silencio.
func PeriodicTasks(runner db.TxRunner, c clock.Clock, logger *slog.Logger, projects *project.Service, companies project.CompanyDirectory) []outbox.PeriodicTask
// LogServerVersion: al arrancar, InSystemTx(RoleAuth) con plazo ReadinessTimeout; log INFO
// "database connected" con server_version (R-4). Si falla y no fue cancelación, WARN y el arranque sigue.
func LogServerVersion(ctx context.Context, runner db.TxRunner, logger *slog.Logger)
// ShutdownTimeout: presupuesto del apagado (T-B909, DD-35). Serve espera los requests en curso y
// crm serve espera al worker, cada uno como mucho este plazo.
const ShutdownTimeout = outbox.SendBudget + 5*time.Second // 25 s

// ---------- db/migrations (duodécima tanda) ----------
// ExpectedVersion: el mayor goose.NumericComponent de los .sql de fsys (en producción, FS). Error
// si no hay ninguno o si un nombre no tiene número. crm serve la calcula al arrancar.
func ExpectedVersion(fsys fs.FS) (int64, error)

// ---------- internal/platform/db (duodécima tanda) ----------
// SchemaVersion: SELECT max(version_id) FROM public.goose_db_version (la misma lectura que
// goose GetDBVersion), con el SELECT (version_id) que solo tiene crm_auth (data-model.md §3.5).
// ok=false si la tabla está vacía (max es NULL).
func SchemaVersion(ctx context.Context, q DBTX) (version int64, ok bool, err error)

// ---------- web (paquete en la raíz del repo) ----------
func DistFS() fs.FS                     // sub-FS "dist" del embed
func NewHandler(dist fs.FS) http.Handler // reglas de ui.md §21.1–21.2, gzip incluido (DD-29)

// ---------- internal/platform/db ----------
type DBTX interface { // la que genera sqlc para pgx/v5
    Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
    Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type SystemRole string

const (
    RoleAuth   SystemRole = "crm_auth"
    RoleWorker SystemRole = "crm_worker"
    RoleSignup SystemRole = "crm_signup"
)

type Tx interface {
    DBTX
    TenantID() (uuid.UUID, bool)
    AsTenant(ctx context.Context, tenantID uuid.UUID) error // ErrTenantAlreadyBound si ya hay otra empresa; sin reintento (INV-27)
    AsSystem(ctx context.Context, role SystemRole) error    // sin reintento (INV-27)
}

type TxRunner interface {
    // InTenantTx: si el SET LOCAL ROLE inicial falla con 42501, ROLLBACK y un único reintento de la
    // transacción completa antes de llamar a fn (DD-34, INV-27). fn corre como mucho una vez.
    InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(ctx context.Context, tx Tx) error) error
    InSystemTx(ctx context.Context, role SystemRole, fn func(ctx context.Context, tx Tx) error) error // sin reintento
}

// T-B907: lock de sesión no bloqueante en una conexión dedicada como crm_app, fuera del pool.
// Mantiene el lock durante fn; libera y cierra aun si fn falla, cancela o entra en panic.
// fn usa las transacciones ordinarias del TxRunner: una por empresa, confirmada antes de la siguiente.
type SessionLocker interface {
    WithSessionLock(ctx context.Context, key int64, fn func(context.Context) error) (acquired bool, err error)
}

func TenantRoleName(tenantID uuid.UUID) string // "crm_t_" + 32 hex
func MapError(err error) error                 // orden de clasificación en §9.2

// ---------- internal/platform/clock ----------
type Clock interface{ Now() time.Time }

// ---------- internal/authz ----------
type Role string // "admin" | "operator"
type Permission string

type Principal struct {
    TenantID  uuid.UUID
    UserID    uuid.UUID
    SessionID uuid.UUID
    Role      Role
}

func Can(role Role, p Permission) bool
func Permissions(role Role) []Permission
func PrincipalFrom(ctx context.Context) (Principal, bool)
func WithPrincipal(ctx context.Context, p Principal) context.Context
func RequirePermission(p Permission) func(http.Handler) http.Handler

// ---------- internal/platform/password ----------
// Slot es un cupo reservado del semáforo (DD-45). Sus métodos nunca esperan el semáforo: quien
// tiene un Slot puede derivar con una transacción abierta. Release es idempotente.
type Slot interface {
    Hash(plain string) (string, error)
    Verify(plain, encoded string) (ok bool, needsRehash bool, err error)
    VerifyDummy(plain string) // mismo costo, para emails inexistentes
    Release()
}

type Hasher interface {
    // Hash, Verify y VerifyDummy toman y sueltan un cupo cada vez: solo para quien no retiene una
    // conexión del pool (el registro hashea antes de su transacción).
    Hash(ctx context.Context, plain string) (string, error)
    Verify(ctx context.Context, plain, encoded string) (ok bool, needsRehash bool, err error)
    VerifyDummy(ctx context.Context, plain string)
    // Acquire espera un cupo o ctx.Done(). Todo flujo que deriva dentro de una transacción lo
    // llama antes de abrirla (INV-36).
    Acquire(ctx context.Context) (Slot, error)
}

// ---------- internal/platform/securetoken ----------
func New() (raw string, hash []byte, err error)
func Hash(raw string) []byte

// ---------- internal/platform/audit ----------
type Entry struct {
    TenantID    uuid.UUID
    ActorUserID *uuid.UUID
    Action      string // p. ej. "user.role_changed"
    TargetType  string
    TargetID    *uuid.UUID
    Data        map[string]any // tipos y claves según DD-37; solo claves del catálogo (DD-37 (5)); nunca credenciales (INV-32)
    IP          netip.Addr     // de httpx.ClientIPFrom (DD-32)
    UserAgent   string         // Record guarda httpx.NormalizeUserAgent(UserAgent) (DD-38)
}
// Record valida Data antes que nada, incluso antes de mirar tx (DD-37, también dentro del texto:
// DD-37 (4)). Errores, envueltos con la ruta de la clave y nunca con el valor: ErrSecretInData,
// ErrUnsupportedData; sin tx, ErrTxRequired.
type Recorder interface {
    Record(ctx context.Context, tx db.Tx, e Entry) error
}
var (
    ErrSecretInData    = errors.New("audit: data contains a credential")
    ErrUnsupportedData = errors.New("audit: data contains an unsupported type")
    ErrTxRequired      = errors.New("audit: transaction is required")
)

// ---------- internal/platform/outbox ----------
type Message struct {
    TenantID  uuid.UUID
    Kind      string // "email"
    Template  string // "email_verification" | "password_reset" | "invitation"
    Recipient string
    Payload   map[string]string
}
type Enqueuer interface {
    Enqueue(ctx context.Context, tx db.Tx, m Message) error
}
type Handler interface { // lo implementa identity/emails (plantillas + Mailer)
    // Devuelve nil, un *DeliveryError (§9.3, ADR-024, ADR-025) o ctx.Err() tal cual
    // (context.Canceled o context.DeadlineExceeded) si ctx terminó; el Dispatcher los clasifica
    // (DD-35). ctx trae el deadline de SendBudget (DD-35). Los errores de plantilla o
    // de payload son DeliveryError{Cause: CauseBug, Phase: PhaseCompose} con textos fijos.
    Handle(ctx context.Context, m Message) error
}
// PeriodicTask es una tarea de sistema que el Dispatcher corre cada Every(). La declara outbox
// (consumidor) y la satisfacen los módulos dueños de las tablas (p. ej. identity.Cleanup); las
// registra internal/app. Cada Run abre sus propias transacciones: InSystemTx(RoleWorker) para lo
// que ve todas las empresas por columnas de ruteo, e InTenantTx con el rol de una empresa para lo
// que lee o escribe filas de esa empresa (el barrido de adjuntos de 004, ADR-037). Ninguna
// transacción pasa de una empresa a otra ni queda abierta durante una llamada de red.
type PeriodicTask interface {
    Name() string
    Every() time.Duration
    Run(ctx context.Context) error
}

// ---------- internal/platform/mailer ----------
type Email struct {
    To       string
    Subject  string
    TextBody string
    HTMLBody string
}
type Mailer interface {
    // nil, *outbox.DeliveryError clasificado según ADR-024 §1–§2 y ADR-025 §3, o ctx.Err() tal cual
    // (context.Canceled o context.DeadlineExceeded) si ctx terminó: el adaptador no lo clasifica (DD-35).
    // Adaptador SMTP: gomail.WithTimeout(5 s) y gomail.WithoutRset() (DD-35, INV-29); devuelve nil
    // si Msg.IsDelivered() aunque falle el QUIT.
    Send(ctx context.Context, e Email) error
}

// ---------- internal/platform/objectstore ----------
type ObjectStorage interface {
    Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
    Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) // ErrNotFound
    Delete(ctx context.Context, key string) error                          // idempotente
}
type ObjectInfo struct {
    Size        int64
    ContentType string
}

// ---------- internal/industrytemplate ----------
type Template struct {
    Code    string
    Name    string
    Version int
}
func All() []Template
func Lookup(code string) (Template, bool)
type Seeder interface { // 001: implementación que no precarga nada; 002: precarga real (DD-33 R-c)
    Seed(ctx context.Context, tx db.Tx, tenantID uuid.UUID, t Template) error
}

// ---------- internal/identity ----------
type RequestMeta struct {
    IP        netip.Addr // de httpx.ClientIPFrom (DD-32)
    UserAgent string
    RequestID string
}
type NewAdmin struct {
    TenantID     uuid.UUID
    Name         string
    Email        string // ya normalizado
    PasswordHash string
}
type SessionResult struct {
    RawToken  string // solo para la cookie; nunca se loguea
    ExpiresAt time.Time
    Principal authz.Principal
}

// ---------- internal/tenant ----------
// Declarada por el consumidor (tenant); la satisface *identity.Service.
// Estos métodos participan de la transacción del registro: reciben tx, no abren una propia.
type AdminOnboarding interface {
    CreateFirstAdmin(ctx context.Context, tx db.Tx, in identity.NewAdmin) (userID uuid.UUID, err error) // identity.ErrEmailTaken
    CreateSession(ctx context.Context, tx db.Tx, p authz.Principal, meta identity.RequestMeta) (identity.SessionResult, error)
    IssueEmailVerification(ctx context.Context, tx db.Tx, tenantID, userID uuid.UUID) error // token + outbox
}

// Límites de la subida del logo (DD-31). Parte del contrato: no son configurables.
const (
    LogoMaxBytes     = 2_097_152             // 2 MiB: contenido de la parte `file`
    LogoMaxBodyBytes = LogoMaxBytes + 65_536 // 2 162 688: cuerpo multipart completo
    LogoMaxSide      = 2000                  // px por lado
)

// Transacción de registro (DD-33).
const SignupLockTimeout = 2 * time.Second // SET LOCAL lock_timeout antes de provision_tenant_role

// Update, SetLogo y RemoveLogo empiezan su transacción con LockTenant (FOR NO KEY UPDATE) y leen
// bajo ese lock lo que mezclan o la clave anterior (DD-40, INV-34).
// SetLogo(ctx, p authz.Principal, data []byte, meta identity.RequestMeta) (Tenant, error)
//   // ErrLogoTooLarge (len > LogoMaxBytes), ErrLogoUnsupportedType, ErrLogoInvalidImage
//   // Fallo de la transacción después del Put: DD-42 (ROLLBACK seguro, o COMMIT incierto con relectura)

// Reprovision recorre las empresas y llama a provision_tenant_role en una transacción por
// empresa; falla con un error claro si otra reprovisión tiene el advisory lock (DD-33 R-d).
// Decimotercera tanda: el db.TxRunner del Service tiene que implementar también db.SessionLocker.
// Reprovision lo comprueba con una aserción de tipo y, si no, devuelve un error enseguida. Aceptado
// porque hay un solo llamador (crm tenants reprovision-roles); si aparece otro, pasa a parámetro explícito.
func (s *Service) Reprovision(ctx context.Context) (ReprovisionReport, error)
const ReprovisionLockKey int64 = 0x43524d525052 // clave del advisory lock de sesión (R-d)
type ReprovisionReport struct {
    Tenants int      // empresas recorridas
    Failed  []string // ids de las que fallaron (la reprovisión sigue con las demás)
}
// CompanyIDs devuelve los ids de todas las empresas, ordenados, con ListTenantIDs en una
// InSystemTx(RoleWorker): solo tenants.id. Satisface project.CompanyDirectory (004, ADR-037) y lo
// usa también Reprovision.
func (s *Service) CompanyIDs(ctx context.Context) ([]uuid.UUID, error)

// Logo con validador de caché (DD-23): el ETag es el UUID del objeto.
type LogoResult struct {
    ETag        string        // `"<uuid>"`
    NotModified bool          // If-None-Match coincidió: no se leyó S3
    Body        io.ReadCloser // nil si NotModified
    ContentType string
    Size        int64
}
// GetLogo(ctx, p authz.Principal, ifNoneMatch string) (LogoResult, error)
//   // ErrLogoNotFound: sin logo, o el objeto falta en el storage después de una relectura (DD-42)

// ---------- Casos de uso de identity (abren su propia transacción) ----------
// Se muestran como interfaz para documentar la frontera; en el código es un struct concreto
// (*identity.Service) y cada consumidor declara la interfaz chica que usa.
type IdentityUseCases interface {
    Login(ctx context.Context, email, password string, meta RequestMeta) (SessionResult, error)
    Logout(ctx context.Context, rawToken string, meta RequestMeta) error
    ResolveSession(ctx context.Context, rawToken string) (authz.Principal, error)
    RequestPasswordReset(ctx context.Context, email string, meta RequestMeta) error // DD-20 para invitados
    ConfirmPasswordReset(ctx context.Context, rawToken, newPassword string, meta RequestMeta) error
    ConfirmEmailVerification(ctx context.Context, rawToken string, meta RequestMeta) error
    ResendEmailVerification(ctx context.Context, p authz.Principal) error
    Invite(ctx context.Context, p authz.Principal, email string, role authz.Role, meta RequestMeta) (u User, reissued bool, err error) // DD-26
    PreviewInvitation(ctx context.Context, rawToken string) (InvitationPreview, error)
    AcceptInvitation(ctx context.Context, rawToken, name, password string, meta RequestMeta) (SessionResult, error)
    ListUsers(ctx context.Context, p authz.Principal) ([]User, error) // incluye invitation_expires_at (DD-25)
    ChangeRole(ctx context.Context, p authz.Principal, userID uuid.UUID, role authz.Role, meta RequestMeta) (User, error) // invited o active (DD-26)
    Deactivate(ctx context.Context, p authz.Principal, userID uuid.UUID, meta RequestMeta) (User, error)
    Reactivate(ctx context.Context, p authz.Principal, userID uuid.UUID, meta RequestMeta) (User, error)
    Me(ctx context.Context, p authz.Principal) (MeView, error)
}
// identity.Cleanup satisface outbox.PeriodicTask: borra filas vencidas de sessions, user_tokens y
// login_throttles con las queries de identity/store/cleanup.sql (§4.4).
// outbox.Stats y tenant.RoleInventory satisfacen outbox.PeriodicTask (Every() = 60 s, crm_worker;
// duodécima tanda): muestrean los gauges de §12.1 que leen la base (PendingStats de
// outbox/store/worker.sql; CountTenants, CountTenantsWithoutRole y CountTenantRoles de
// tenant/store/provisioning.sql). /debug/vars nunca consulta la base; -1 = sin dato.
// Constructores (decimotercera tanda). NewStats y NewRoleInventory publican la instancia que crean
// como fuente de sus gauges de /debug/vars. expvar es global del proceso y gana la última construida:
// un test que construya dos ve la segunda.
func NewCleanup(runner db.TxRunner, logger *slog.Logger) *Cleanup // identity; "identity_cleanup", 1 h; logger nil → slog.Default()
func NewStats(runner db.TxRunner, clock clock.Clock) *Stats        // outbox; "outbox_stats", 1 min
func NewRoleInventory(runner db.TxRunner) *RoleInventory          // tenant; "tenant_role_inventory", 1 min

// ---------- internal/testsupport/apitest (solo tests) ----------
// Servidor HTTPS de prueba sobre el handler raíz real; el cliente trae un cookiejar y confía en el
// certificado de prueba (ADR-012, nota 2026-09-29).
type Server struct {
    URL    string
    Client *http.Client
}
func NewServer(t testing.TB, root http.Handler) *Server

// ---------- internal/testsupport/contract (solo tests; séptima tanda, T-B311/T-B312) ----------
// Valida requests y responses contra el contrato canónico con libopenapi-validator (ADR-014 y su
// nota 2026-10-02). Seguro para uso concurrente: serializa las validaciones internamente.
type Validator struct{ /* documento y validador cargados; campos no exportados */ }
func Load() (*Validator, error)       // sube hasta el go.mod y carga specs/001-empresas-usuarios/contracts/openapi.yaml
func Default(t testing.TB) *Validator // Load una vez por proceso; t.Fatal si falla
// CheckResponse: status, cabeceras declaradas y cuerpo contra la operación del request; un 404 o
// 405 fuera del contrato se valida contra Problem (el 405 exige Allow). Restituye resp.Body.
func (v *Validator) CheckResponse(req *http.Request, resp *http.Response) error
func (v *Validator) CheckRequest(req *http.Request) error         // restituye req.Body
func (v *Validator) CheckSchema(schema string, body []byte) error // contra components/schemas/<schema>
// Transport valida cada respuesta y, si es 2xx, también el request; report recibe cada error.
func (v *Validator) Transport(next http.RoundTripper, report func(error)) http.RoundTripper
func (v *Validator) Wrap(t testing.TB, c *http.Client) // reemplaza c.Transport; reporta con t.Errorf
func (v *Validator) RequireRecorded(t testing.TB, req *http.Request, rec *httptest.ResponseRecorder)
```

---

## 12. Observabilidad y operación

### 12.1 Qué se registra

| Señal | Dónde | Campos |
|---|---|---|
| Log por request | middleware común (`httpx.Logging`) | `request_id`, `method`, `route` (patrón chi en la API, `ops` o `spa` fuera de ella; nunca la URL cruda), `status` (`499` si el cliente cortó la conexión: nunca se envía), `event` (`request`, o `client_canceled` con el `499`), `duration_ms`, `ip` (de `httpx.ClientIP`, DD-32) y, solo si `identity.Authenticate` resolvió la sesión del request, `tenant_id` y `user_id` del `Principal` (INV-38; decimonovena tanda: los escribe T-B912). Sin sesión válida, en las rutas públicas, en ops y en la SPA, esas dos claves no aparecen |
| Evento de seguridad | `identity`, `tenant`, `db`, `httpx` | `security_event` ∈ {`login_failed`, `login_locked`, `login_disabled`, `signup_email_exists`, `csrf_rejected`, `rls_violation`, `privilege_error`, `actor_revalidation_failed` (DD-44, `WARN`, con `user_id` y `reason` ∈ {`session`, `status`, `permission`})}, `tenant_id` si se conoce, `email_hmac` (nunca el email), `ip`. Un `429` no tiene evento propio: se ve en el log por request (`status=429`, `route`, `ip` y, con T-B912, `tenant_id` y `user_id` si la ruta es autenticada) y en `http_requests_total{status="429"}` (decimonovena tanda: antes listaba `rate_limited`, que ningún código emitía) |
| Evento operativo | `tenant`, `httpx`, `outbox`, `db` | `event` ∈ {`signup_timezone_defaulted` (DD-27), `signup_lock_timeout` (DD-33), `client_canceled` (`INFO`, §9.2), `bad_forwarded_for` (`WARN`, DD-32, con `request_id`; nunca el valor de la cabecera), `set_role_retry` (`WARN`, DD-34, con `tenant_id` y `outcome` ∈ {`recovered`, `failed`}), `logo_delete_failed` (`WARN`, DD-42, con `object_key` y `reason` ∈ {`replaced`, `compensation`}), `logo_commit_uncertain` (`WARN`, DD-42, con `outcome` ∈ {`committed`, `rolled_back`, `unknown`}), `logo_object_missing` (`ERROR`, DD-42, con `tenant_id` y `object_key`), `logo_stream_failed` (`WARN`, §9.2), `signup_global_limited` (`WARN`, DD-49, con `ip`)}, sin datos personales |
| Worker | `outbox` | `message_id`, `tenant_id`, `template`, `attempt`, `outcome` ∈ {`sent`,`retry`,`failed`,`canceled`,`deferred`}; en fallos de entrega: `error_cause`, `smtp_phase`, `smtp_code` (si hubo respuesta), `last_error` (texto saneado de ADR-024 §3 y ADR-025; nunca el `error` original) y `next_attempt_at`; intentos agotados: `reason=max_attempts`; aplazamientos: `step` ∈ {`as_tenant`,`get_message`,`mark`}, `defer_seconds`, `err`; fallo de ciclo: `event=outbox_cycle_failed` con `err`. Nivel según ADR-024 §1 y §9.4. Tareas periódicas: `task`, `deleted_rows`, `duration_ms` |
| Auditoría de negocio | `audit_log` | ver `data-model.md` §2.6 (acciones de FR-008 y más) |
| Métricas | `expvar` (stdlib) en `/debug/vars`, **solo** en la interfaz interna (`METRICS_ADDR`, default `127.0.0.1:9090`) | `http_requests_total{status}`, `http_client_canceled_total`, `login_failed_total`, `login_locked_total`, `signup_email_exists_total`, `signup_lock_timeout_total`, `set_role_retry_total`, `csrf_rejected_total`, `outbox_pending`, `outbox_oldest_pending_seconds`, `outbox_failed_total`, `outbox_delivery_errors_total{cause}` (ADR-024), `outbox_deferred_total`, `db_pool_acquire_wait_ms`, `tenants_total`, `tenant_roles_total` (roles `crm_t_*` del clúster), `tenant_roles_missing` (empresas sin rol), `signup_global_limited_total` (DD-49). Las que leen la base se muestrean cada 60 s y valen `-1` sin dato (párrafo siguiente; duodécima tanda) |

En el login, `login_failed_total` cuenta cada contraseña evaluada que termina en `invalid_credentials`, incluso para emails inexistentes y el quinto fallo. `login_locked_total` cuenta cada intento rechazado con `429 login_locked` mientras dura el bloqueo. Al quinto fallo se emite además un evento `login_locked` con `lock_started=true`, aunque esa respuesta todavía es `401`. Los eventos y contadores se emiten después del commit; incluyen el HMAC del email y la IP, nunca el email en claro. La publicación de `/debug/vars` en la interfaz interna corresponde a T-B904. El servidor lo arma `app.NewMetricsServer` (§11.1, duodécima tanda) con un `ServeMux` propio que solo tiene `GET /debug/vars` → `expvar.Handler()`: nunca `http.DefaultServeMux` (el `init` de `expvar` registra ahí `/debug/vars`, y un import de `net/http/pprof` agregaría sus rutas sin que nadie lo decida), sin la cadena común (sus requests no entran en el log por request ni en `http_requests_total`) y sin rutas de la API, de ops ni de la SPA. El mux raíz no registra `/debug/vars`: en `HTTP_ADDR` esa ruta llega a la SPA. `crm serve` escucha `HTTP_ADDR` y `METRICS_ADDR` antes de arrancar el worker (si alguna falla, no arranca y el error nombra la variable), y la misma señal apaga los dos servidores.

**Métricas que leen la base** (duodécima tanda): `outbox_pending`, `outbox_oldest_pending_seconds`, `tenants_total`, `tenant_roles_total` y `tenant_roles_missing` nunca consultan la base durante un scrape (un `expvar.Func` no recibe contexto: una base caída colgaría `/debug/vars`, y el ritmo del scraper dictaría la carga). Las muestrean cada 60 s, como `crm_worker`, dos `outbox.PeriodicTask` que registra `internal/app`: `outbox.Stats` (`PendingStats` de `outbox/store/worker.sql`: cantidad de pendientes y `created_at` del más viejo) y `tenant.RoleInventory` (`provisioning.sql`: `CountTenants`; `CountTenantsWithoutRole`, empresas cuyo `crm_t_<hex>` no está en `pg_catalog.pg_roles`, legible por `PUBLIC`; `CountTenantRoles`, roles `^crm_t_[0-9a-f]{32}$` del clúster). Guardan el último valor; `outbox_oldest_pending_seconds` se calcula al leer (reloj − fecha guardada; 0 sin pendientes). Hasta la primera muestra, o si la última falló, cada gauge vale `-1` (sin dato) y la falla queda en el log `ERROR` `task=<Name()>` (T-B901). Alternativa descartada: calcularlas en cada scrape con un *timeout* propio (sigue acoplando la base al scraper y suma una consulta por scrape y por métrica).

### 12.2 Health checks

- `GET /healthz`: 200 si el proceso atiende (no toca la base).
- `GET /readyz` (duodécima tanda): 200 si, en menos de 1 s en total (`app.ReadinessTimeout`, que
  incluye esperar una conexión del pool), una transacción como `crm_auth` lee la versión de la base
  (`db.SchemaVersion`: `SELECT max(version_id) FROM public.goose_db_version`, la misma lectura que
  goose) y es igual a la que espera el binario (`migrations.ExpectedVersion`: el mayor número de los
  `.sql` embebidos, calculado al arrancar). Si no, 503 con el mismo cuerpo `{"status":"unavailable"}`
  (nunca versiones en la respuesta: el endpoint es público) y log `event=readiness_failed` con
  `reason` ∈ {`unavailable`, `timeout`, `schema_mismatch` (con `db_version` y `expected_version`),
  `schema_unknown` (tabla vacía), `privilege`}: `WARN`, salvo `privilege`, que es `ERROR` con
  `security_event=rls_violation` (INV-19). Si el cliente corta, §9.2 (`499`). La lectura usa el
  `SELECT (version_id)` que solo tiene `crm_auth` (migración `00009`, `data-model.md` §3.5), no una
  función `SECURITY DEFINER` (INV-08). Entre `crm migrate up` y el reinicio, la instancia vieja
  responde 503: ver el orden de despliegue en §12.3. Al arrancar se loguea `server_version`
  (control de R-4 y de R-17), el modo de escucha (`listen=http` o `listen=https_local`, DD-24) y la
  cantidad de rangos de `TRUSTED_PROXIES` (`trusted_proxies=0` en desarrollo; en producción detrás
  de un proxy debería ser mayor a 0, DD-32).
- Ambos están en el mux raíz, fuera de `/api/` y fuera del handler de la SPA (DD-22).

### 12.3 Runbook: señal → qué mirar primero

| Síntoma | Señal | Qué mirar primero |
|---|---|---|
| Nadie recibe emails | `outbox_oldest_pending_seconds` > 600 | Logs del worker: `error_cause` y `last_error` de los `outcome=retry`; que el worker esté corriendo (log de arranque). `error_cause=network`: alcance del host SMTP (DNS, firewall, puerto). `error_cause=config`: fila siguiente. Muchos `outcome=deferred`: dos filas más abajo |
| Credenciales SMTP vencidas, IP bloqueada o remitente rechazado | Logs `ERROR` con `error_cause=config`; `outbox_delivery_errors_total{cause="config"}` sube | `last_error` (p. ej. `config connection 535 …` = credenciales; `config connection 554 …` en el saludo = IP del servidor en una lista de bloqueo; `config mail_from 5xx …` = remitente no verificado en el proveedor). Arreglar la configuración: los mensajes salen solos en su próximo intento (el backoff llega a 6 h); para no esperar, un DBA puede adelantar `next_attempt_at` de los pendientes. Si la caída duró más de ~19 h, los mensajes de ese período ya quedaron `failed`: los usuarios vuelven a pedir el enlace y el Administrador reinvita (ADR-024 §4) |
| Emails que nunca llegan a un usuario | `outbox_failed_total` sube | `last_error` del mensaje (consulta como DBA): `recipient …` = dirección inexistente o inválida; `bug …` = plantilla o payload (bug: abrir incidente); si el log dice `reason=max_attempts`, se agotaron los 8 intentos (ver las dos filas anteriores) |
| `last_error` termina en `response text omitted` | `last_error` o log del worker con `smtp_phase=data` | Es a propósito (ADR-025): en la fase `data` el texto del proveedor puede citar el enlace con el token y no se guarda. La causa la dicen los códigos (`5.7.1` política o reputación, `5.6.x` contenido, `5.3.4` tamaño, `5.1.x` dirección); el texto completo está en el panel o los logs del proveedor, buscando por la hora del log del intento |
| Mensajes aplazados una y otra vez | Logs `ERROR` `outcome=deferred`; `outbox_deferred_total` sube; `outbox_oldest_pending_seconds` crece | `step` y `err` del log. `step=as_tenant` con un rol `crm_t_…` inexistente = restore sin roles: `crm tenants reprovision-roles` (§12.4). `security_event=rls_violation` con una empresa registrada hace segundos = DD-34 (ver las filas de `rls_violation` y `set_role_retry`). `step=mark` = el marcado falla (revisar el `err`: constraint o privilegio; es un bug) |
| Todos los requests de una empresa dan 500 | log `role "crm_t_…" does not exist`; `tenant_roles_missing` > 0 | Restore sin roles: correr `crm tenants reprovision-roles` (§12.4); en la próxima muestra (60 s), `tenant_roles_missing` vuelve a 0 |
| `/readyz` responde 503 | log `event=readiness_failed` | `reason=schema_mismatch`: binario y base en versiones distintas (orden recomendado: desplegar el binario nuevo, que queda no listo, y después `crm migrate up`; la instancia vieja pasa a 503 en el mismo momento en que la nueva queda lista). `reason=privilege` (`ERROR`): la migración `00009` no está aplicada o alguien revocó el `SELECT (version_id)` de `crm_auth`. `reason=schema_unknown`: `public.goose_db_version` vacía (base sin migrar). `reason=unavailable` o `timeout`: la base o el pool (ver "Latencia alta generalizada") |
| Algún 500 con `security_event=rls_violation` | alerta inmediata | Es un bug de aislamiento: request id → handler → query. Tratar como incidente crítico (principio III). **Antes**, mirar si el error dice `set role crm_t_…` (paso de cambio de rol) y si la empresa se registró hace segundos: en ese caso es el problema de DD-34 (fila siguiente), no una fuga |
| `set_role_retry_total` > 0 **sostenido** (o eventos `set_role_retry` con `outcome=failed`, o `500` en el primer request después de registrarse) | `set_role_retry_total`; eventos `set_role_retry` | La lectura de catálogo de DD-34 dejó de alcanzar. ¿Cambió `server_version` (log de arranque)? Correr el test de reproducción de T-B103 contra esa versión exacta; ver R-17 y research R-28 (salidas: fijar el *minor* anterior, *pool* de roles pre-creados o alternativa B). Un valor aislado después de una ráfaga de registros se tolera: es la red funcionando |
| Muchos `429 login_locked` | `login_locked_total` | Ataque de fuerza bruta o bloqueo masivo; IPs en logs; ajustar rate limit |
| Muchos `429 rate_limited` de usuarios distintos a la vez; todas las IPs del log son iguales | `http_requests_total{status="429"}`; campo `ip` constante | `TRUSTED_PROXIES` sin configurar o sin el rango del proxy del hosting: el rate limit se volvió global (DD-32); ver `trusted_proxies=` en el log de arranque |
| IPs raras o privadas en el log y en la auditoría | eventos `bad_forwarded_for`; `ip` de un rango interno | El proxy reemplaza `X-Forwarded-For` en vez de agregar, o `TRUSTED_PROXIES` incluye un rango de más (S-14) |
| Posible barrido de emails por el registro | `signup_email_exists_total` crece sin registros exitosos equivalentes | IPs de los eventos `signup_email_exists`; bajar el límite de signup o bloquear en el proxy (DD-19) |
| Registros con `503` en ráfaga | `signup_lock_timeout_total` sube | Una transacción de registro larga (algo agregó E/S de red o un sembrado pesado después de aprovisionar, DD-33 R-b/R-c) o una reprovisión en curso en una sola transacción (R-d); un pool más grande que el límite de DD-33 R-e (`pool_max_conns`, o más instancias); `pg_stat_activity` filtrando `wait_event_type = 'Lock'` |
| Muchos `client_canceled` | `http_client_canceled_total` sube | Normal en redes móviles en poca cantidad; si crece junto con `duration_ms`, los clientes se van porque el servidor tarda (ver latencia) |
| `403 forbidden` en masa desde la SPA | `csrf_rejected_total` | El proxy o el hosting está cambiando `Host`/`Origin` o quitando `Sec-Fetch-Site`; revisar su configuración antes de tocar CSRF |
| La app muestra "La interfaz no está compilada" | `503` de la SPA; log `WARN` con `route=spa` y `status=503` (DD-50); `http_requests_total{status="503"}` | El binario se compiló sin `make web-build` (ADR-019). En el modo "Solo backend" (§10.5.1), o al abrir `:8443` en el modo "Vite + API", es lo esperado; en cualquier otro entorno, recompilar con `make build` |
| En desarrollo o E2E el navegador no guarda la sesión (todo da `401` después de ingresar) | `Set-Cookie` en la respuesta pero la cookie no aparece en el navegador | Que se abra `https://…` y no `http://`; que el navegador no muestre aviso de certificado (`mkcert -install`, o la CA en CI); que `crm serve` haya logueado `listen=https_local`; que `APP_BASE_URL` coincida con el origen abierto (§10.5.1) |
| `crm serve` no arranca con "TLS solo en modo local" | error de configuración | Se configuraron `TLS_*` con un `APP_BASE_URL` que no es `localhost`/`127.0.0.1`: en producción el TLS lo termina el hosting (DD-24) |
| `crm serve` no arranca por `TRUSTED_PROXIES` | error de configuración | Un CIDR mal escrito, o `0.0.0.0/0`/`::/0` (no se permite confiar en todos, DD-32) |
| Latencia alta generalizada | `duration_ms` p95, `db_pool_acquire_wait_ms` | Pool agotado (transacciones largas); `pg_stat_activity`: cada empresa aparece con su rol (`crm_t_…`), lo que ubica la empresa |
| Registro lento | `duration_ms` de `/auth/signup` | Costo de `GRANT` y `SET ROLE` con muchos roles (riesgo R-2). Crece linealmente (DD-33 R-f): en el bench, el signup da 158–201 ms de p95 con 10.000 roles y suma ~12–14 ms por cada 1.000 más. Espera por el lock de `crm_tenant` (DD-33); `tenant_roles_total` |
| `tenant_roles_total` llega a un disparador de DD-33 R-f (hoy 5.000 y 8.000, con P = 8) | `tenant_roles_total` (`-1` = sin muestra; no cuenta) | No es una falla: es el plazo para reemplazar ADR-005 (§12.4). Comparar `duration_ms` de `/auth/signup` con la curva de T-B910; si crece más rápido que lo previsto, adelantar el reemplazo |
| Un logo no se ve y la empresa tiene `has_logo: true` | log `ERROR` `event=logo_object_missing` | INV-17 rota: el objeto de `object_key` no está en el bucket. Mirar primero si alguien borró objetos a mano o hay una regla de ciclo de vida en el bucket; después los `logo_commit_uncertain` y `logo_delete_failed` de esa empresa (DD-42). Para el usuario: volver a subir el logo |
| Objetos huérfanos en el bucket | eventos `logo_delete_failed`, o `logo_commit_uncertain` con `outcome=unknown` | Aceptados (DD-42): no hay barrido automático. El `object_key` del log permite borrarlos a mano si el volumen importa, verificando antes que ninguna fila de `tenants` los referencie |
| En desarrollo, subir el logo da `503` | el storage responde que no existe el bucket | `docker compose ps` debe mostrar `minio` como `healthy`: su *healthcheck* crea el bucket de `S3_BUCKET` (§10.5.1) |
| Muchos `429` en `POST /users/invitations` o `…/reactivate` de una misma empresa | `http_requests_total{status="429"}`; logs con `route` y `tenant_id` | Si es uso legítimo (una empresa que da de alta a todo su equipo), subir la ráfaga de DD-48 (requiere un release). Si es abuso, mirar la auditoría `user.invited` de esa empresa (actor y destinatarios); si alguien usa la empresa como remitente masivo, que otro admin de la empresa desactive a ese admin, o bloquear su IP en el proxy |
| Demora en los emails, con la mayoría de los pendientes como invitaciones | `outbox_oldest_pending_seconds` crece; como DBA, los pendientes de `outbox_messages` por `template` y `tenant_id` | Una o varias empresas encolaron más de lo que drena el worker (≈10 por ciclo de 2 s). Los cupos de DD-48 lo acotan; si se repite con los cupos vigentes, aplicar la prioridad de R-22 |
| Registros en masa | `tenants_total` sube más de 20 en una hora, o `signup_global_limited_total` > 0 | IPs en los logs de `/auth/signup`; bloquear los prefijos en el proxy. Con el cupo global agotado, los registros legítimos reciben `429` mientras dure el ataque (DD-49, R-21). Comparar `tenant_roles_total` con los disparadores de §12.4 |
| Alguien dice que no puede registrarse (`409 email_already_registered`) y que el reset no le llega | Reporte de un usuario | Como DBA, buscar el email. Si es un `disabled` sin `password_hash` en otra empresa, es la reserva por invitación aceptada en DD-47 (R-20). Hoy no hay herramienta para liberarla: registrar el caso, que dispara su diseño |
| Rechazos de administración con `security_event=actor_revalidation_failed` | logs `WARN` | Un request de un admin que fue bajado o desactivado mientras corría (DD-44). Aislado es normal; si se repite para el mismo `user_id` después de su baja, revisar si su sesión estaba comprometida |
| El workflow `vulncheck` falla (email de la corrida diaria, o check rojo en un PR que no tocó dependencias) | job `govulncheck`: `make` termina con `Error 3` (hallazgo) o `Error 1` (error de la herramienta) | `Error 1`: red o vuln.go.dev; volver a correrlo con `workflow_dispatch`, nunca marcar el job como opcional. `Error 3`: el log trae el id `GO-…`, el módulo, la versión corregida y la traza. Librería estándar → subir `toolchain` en `go.mod` y `tools.mod` al *patch* corregido. Módulo → subirlo a la versión corregida. Sin corrección → ADR-026 §4. En una rama propia desde `main`, mergeada antes que los demás PRs. Si hay producción, desplegar: el binario desplegado sigue vulnerable hasta entonces |

### 12.4 Operación específica del rol por empresa

- **Backups**: `pg_dump` **no** incluye roles. El respaldo completo es `pg_dump` de la base +
  `pg_dumpall --roles-only` del clúster, o un backup físico/PITR del clúster (que sí los incluye).
- **Restore en otro clúster**: correr el bootstrap de roles, restaurar la base y ejecutar
  `crm tenants reprovision-roles` (idempotente: recrea `crm_t_*` para cada fila de `tenants` y sus
  membresías). Las políticas no nombran roles, así que no hay que tocarlas.
- **Reprovisión** (DD-33 R-d): una transacción por empresa (cada una toma y suelta el lock de
  `crm_tenant` en milisegundos, así que los registros no quedan frenados durante toda la corrida);
  si una empresa falla, la corrida sigue con las demás y el reporte final lista las fallidas; dos
  ejecuciones simultáneas no se permiten (la segunda termina con "otra reprovisión en curso").
- **Actualizar PostgreSQL** (DD-34, R-17): antes de subir el *minor* o el *major* en producción,
  correr `make check` con la imagen de la versión nueva (incluye el test de reproducción de
  T-B103); después del cambio, vigilar `set_role_retry_total`.
- **Un clúster por entorno**: los roles son globales al clúster; dos entornos en el mismo clúster
  compartirían (y mezclarían) roles `crm_t_*` (S-6).
- **Inventario** (duodécima tanda): `tenant_roles_missing` (empresas cuyo rol `crm_t_*` no existe)
  debe ser 0; mayor que 0 = alerta: esas empresas reciben `500`, y se corrige con
  `crm tenants reprovision-roles`. `tenant_roles_total` (roles `crm_t_*` del clúster) mayor que
  `tenants_total` − `tenant_roles_missing` indica roles sobrantes: otro entorno en el mismo clúster
  (S-6) o un restore parcial; no rompe nada, se investiga. Las tres métricas se muestrean cada 60 s
  (§12.1).
- **Crecimiento** (decimocuarta tanda, *Accepted*, aprobada por el usuario el 2026-10-08; R-2, DD-33 R-f): el costo de cada registro, y el
  del primer `SET ROLE` de cada conexión después de un registro, crece linealmente con la cantidad
  de roles `crm_t_*` (T-B910: la retención sube 7,4–9,2 ms de p50 por cada 1.000). Con P = 8, el
  target de retención de §13 deja de cumplirse alrededor de 10.500 roles (estimación conservadora).
  Se vigila `tenant_roles_total`, no `tenants_total`, porque el costo depende de los roles, incluidos
  los sobrantes. La alerta se configura en el monitoreo al desplegar (P-1):
  - **5.000** (50 % del techo): el arquitecto escribe el ADR que reemplaza a ADR-005 (*Proposed*,
    alternativa B recomendada, *pool* de roles como alternativa) y se planifica su fase.
  - **8.000** (75 %): ese ADR está implementado en producción; si no, el usuario decide seguir con
    un ADR que lo registre.
  - Los dos valores son fracciones del techo conservador. Se recalculan, junto con este texto y la
    alerta, cuando se mide la pendiente en la clase de instancia de producción (P-1: T-B910 M-1 y
    M-2 contra una instancia **descartable**, nunca contra el clúster de producción) o cuando cambia
    P (DD-33 R-e). Con dos instancias de 8, el techo baja a ~3.600–6.600: **no se agrega una
    instancia ni se agranda el pool sin recalcular**.
  - Ya no se repite T-B910 con 20.000 roles: el resultado es previsible (~180–240 ms de p95 contra
    140; decimocuarta tanda).
  - **Ritmo** (decimosexta tanda, DD-49): además de los dos valores, una alerta si `tenants_total`
    sube más de 20 en una hora o si `signup_global_limited_total` > 0. Los disparadores miden el
    total, y un ataque los cruza en días (125 registros por día por clave de IP), así que el ritmo
    es la señal temprana. Los roles de un ataque cuentan para los disparadores igual que los
    orgánicos.

---

## 13. Performance

| Operación | Target (p95, en servidor, sin red) | Cómo se sostiene |
|---|---|---|
| Requests autenticados de lectura (`/me`, `/tenant`, `/users`) | < 50 ms | Resolución de sesión por índice único `token_hash`; una transacción con dos cambios de rol (cada uno con la lectura de catálogo de DD-34 en el mismo viaje); tablas chicas |
| Revalidación del logo (`304`) | < 50 ms | Solo lee la fila de la empresa y compara el `ETag`; no toca S3 (DD-23) |
| Login | < 400 ms | Dominado por argon2id; el semáforo evita degradación por concurrencia |
| Registro (`/auth/signup`) | < 1 s | argon2id + `CREATE ROLE` + inserts. SC-001 (3 min) es de punta a punta y tiene margen de sobra |
| Retención del lock de `crm_tenant` (decimotercera revisión): desde el inicio de `provision_tenant_role` hasta el fin del `COMMIT`, **sin contención** (un registro por vez), con 10.000 roles | < 140 ms | Sin E/S de red dentro (DD-33 R-b); inserts por conjuntos. Sale de (P − 1) × retención ≤ `lock_timeout` / 2 con P = 8 (DD-33 R-e): 7 × 140 ms ≈ 1 s |
| Ráfaga de registros (decimotercera revisión): 10 simultáneos, 5 repeticiones | 0 `503` | Con la retención de la fila anterior y R-e, la espera máxima en el lock es ≤ 1 s, la mitad del `lock_timeout` (DD-33 R-a). Con 50 simultáneos se reportan, sin target, los `503`, la latencia de punta a punta (incluida la espera por el pool) y la de `GET /me` durante la ráfaga |
| Subida de logo (2 MiB) | < 2 s | Lectura acotada en memoria (DD-31) y subida a S3 antes de la transacción |
| Worker: demora de envío | 95 % de los emails despachados < 30 s tras el `COMMIT` | *Polling* cada 2 s, lote de 10, `FOR UPDATE SKIP LOCKED` |

Con sesiones de 24 h de inactividad (DD-10) habrá más logins que con el diseño anterior; a la
escala supuesta (S-3) sigue siendo un volumen chico para el semáforo de argon2id. Los objetivos de
carga de la SPA (tamaños gzip, LCP) son del frontend (`ui.md` §8, T-F704).

Los targets se verifican en la Fase 9 con un benchmark en un contenedor con **10.000 roles de
empresa** (T-B905 y, desde la decimotercera tanda, T-B910; riesgo R-2). Si `SET LOCAL ROLE` (con la
lectura de catálogo), las lecturas, el login, el registro, la retención del lock o la ráfaga de 10
superan los targets, se reabre ADR-005. Las opciones están en research R-04c y R-28, y qué se
decide con cada resultado, en §18 (decimotercera tanda). La corrida 1 de T-B905 midió la
transacción de registro con 10 simultáneos **incluida la espera en el lock**: 673 ms de p95 con un
pool de 8, ≈ 8 × la retención. Ese número no es la retención y queda como dato. Cumplir estos
targets es condición para salir a producción (ADR-005, consecuencia 1), no para cerrar la Fase 9.

**Resultado de T-B910** (decimocuarta tanda, *Accepted*, aprobada por el usuario el 2026-10-08; 2026-10-08; p95 de las corridas 1 y 2): retención 133,6 y 96,3 ms; ráfaga de 10, 0 `503`; `GET /me` 10,1 y 8,2 ms; logo `304` 7,2 y 6,0 ms; login 49,8 y 38,0 ms; signup 200,9 y 157,8 ms. Los targets se cumplen y la condición de salida a producción está cumplida. El margen de la retención es chico (4,6 % en la corrida 1) y se achica con cada empresa nueva: el techo, y lo que se hace al acercarse a él, están en DD-33 R-f y §12.4.

---

## 14. Supuestos y preguntas

### 14.1 Supuestos

| ID | Supuesto | Impacto si es falso |
|---|---|---|
| S-1 | Una sola instancia del binario en el MVP (API + worker + SPA) | Rate limit por instancia; el worker ya soporta varias instancias (`SKIP LOCKED`) |
| S-2 | La PWA se sirve desde el **mismo origen** que la API; el binario la embebe (ADR-019) | Con otro origen harían falta CORS con credenciales y cambiaría la estrategia CSRF (ADR nuevo) |
| S-3 | Escala: ~1.000 empresas, ~5 usuarios c/u, < 20 req/s | Revisar pool, R-2 y DD-33 si se esperan más de ~5.000 empresas (primer disparador de DD-33 R-f), registros en ráfaga o más de una instancia |
| S-4 | El hosting de PostgreSQL permite: un rol no superusuario con `CREATEROLE`, funciones `SECURITY DEFINER` y controlar `pg_hba` o equivalente | **Sin esto no se puede usar el rol por empresa** (P-1) |
| S-5 | La auditoría se conserva indefinidamente; no hay pantalla para consultarla en 001 | Se agrega en una spec futura |
| S-6 | Un clúster de PostgreSQL por entorno (dev, staging, prod) | Colisión de roles entre entornos |
| S-7 | `GET /users` sin paginación (pocas decenas de usuarios por empresa) | Agregar paginación por cursor |
| S-8 | `PATCH /tenant`: última escritura gana (sin `ETag`) | Un solo administrador suele editar estos datos |
| S-9 | Pedir reset para un usuario `disabled` o un email inexistente no envía nada; para un `invited` reemite la invitación (DD-20). La respuesta siempre es `202` | — |
| S-10 | Las rutas de la SPA para los enlaces de email son `/reset-password`, `/verify-email` y `/accept-invitation` (confirmadas por el usuario; defaults de `APP_LINK_*`, DD-14) | Si `ui.md` las cambia, se cambian los defaults |
| S-11 | El hosting no comprime las respuestas por su cuenta; si lo hace, se quita `gzhttp` (DD-29) | Doble compresión evitada quitando el wrapper |
| S-12 | *(Reescrito por H-10; el anterior suponía que Chrome aceptaba la cookie en `http://localhost`, y era falso.)* Tras `mkcert -install` (con `certutil` en Linux), Chrome, Firefox y Safari en desarrollo, y Chromium y WebKit de Playwright en CI, confían en el certificado de `localhost`. Lo valida la primera corrida de T-F701 | Respaldo en CI: `ignoreHTTPSErrors`, solo si el service worker registra igual (T-F703); si tampoco, volver al arquitecto |
| S-13 | Un navegador que recibe HSTS por HTTPS en `localhost` puede registrarlo y forzar HTTPS en otros proyectos locales (no verificado con fuente primaria) | Ninguno: omitir HSTS en modo local no tiene costo, así que se omite igual |
| S-14 | El proxy del hosting que se elija **agrega** su entrada a `X-Forwarded-For` (no la reemplaza por una sola IP) y sale desde rangos de IP conocidos y publicados | Si la reemplaza, el algoritmo de DD-32 igual toma la IP correcta (la de más a la derecha no confiable); si los rangos no se conocen, el rate limit por IP queda global y hay que moverlo al proxy (research R-17) |
| S-15 | pgx v5.11 devuelve `context.Canceled` (o un error que lo envuelve) al cancelarse el contexto de una query (observado en la Fase 1) | Si llegara solo como `57014`, la capa HTTP igual lo detecta por `r.Context().Err()`; `MapError` lo mapearía a `ErrUnavailable` y habría que agregar el caso |
| S-16 | La causa del `42501` de DD-34 es la caché de membresías por backend (`roles_is_member_of`) y leer un catálogo antes del `SET ROLE` hace que el backend procese las invalidaciones pendientes. Es la hipótesis del desarrollador, **consistente con la medición** (de 64–105/600 a 0/1800) pero **no verificada en el código de PostgreSQL** ni documentada por el proyecto | Si la causa es otra, la lectura de catálogo podría estar funcionando por casualidad (p. ej. por el tiempo que agrega): el test de reproducción y `set_role_retry_total` lo mostrarían; el reintento sigue cubriendo `InTenantTx`. El reporte upstream sugerido (research R-28) lo confirmaría |
| S-17 | El proveedor SMTP transaccional de producción responde cada etapa (conexión, saludo, AUTH, fin de datos) en menos de 5 s (DD-35) | Reintentos por timeout y posibles duplicados (el proveedor aceptó y la respuesta llegó tarde). Se mide al elegir el proveedor (P-1); si no alcanza, subir el timeout por etapa obliga a respetar INV-29 (menos ventanas o la alternativa del *lease* de ADR-024) |
| S-18 | `ghcr.io/coollabsio/minio:RELEASE.2025-10-15T17-29-55Z` sigue publicada y descargable sin login, arranca con `server /data` y las variables `MINIO_ROOT_*`, y responde en `/minio/health/ready` (reportado por otros proyectos en septiembre de 2026; lo confirma el test de T-B215) (DD-36) | Si desaparece o no arranca igual: respaldo `cgr.dev/chainguard/minio` por digest o copia propia en GHCR (R-18, research R-30) |

### 14.2 Preguntas

| ID | Pregunta | Estado | Respuesta / default |
|---|---|---|---|
| **P-1** | ¿Dónde se hostea PostgreSQL en producción, y permite `CREATEROLE` a un rol no superusuario, `SECURITY DEFINER` y restringir qué roles se conectan? | **Abierta. Bloquea elegir el hosting** (no bloquea empezar el desarrollo) | Default: PostgreSQL 18 (último minor) gestionado o autogestionado que lo permita, **verificado en la Fase 0 con el mismo script de bootstrap** (T-B012). Si el proveedor elegido no lo permite, se aplica la alternativa B de ADR-005 (rol único `crm_tenant` + `SET LOCAL app.tenant_id`), que solo cambia `app.current_tenant_id()` y `InTenantTx`. La comparación A/B suma tres argumentos de la implementación: el lock de `GRANT` (DD-33), la caché de membresías (DD-34) y el techo medido de A (DD-33 R-f: ~10.500 empresas con P = 8). **Al elegir la clase de instancia** (decimocuarta tanda, *Accepted*, aprobada por el usuario el 2026-10-08): medir la pendiente de R-f (T-B910 M-1 y M-2 contra una instancia descartable de esa clase) y recalcular los disparadores de §12.4. Si el horizonte del producto supera las ~5.000 empresas, aplicar B antes de salir a producción cuesta el mismo código y evita retirar roles vivos. **Paso obligatorio al desplegar detrás del proxy del hosting**: configurar `TRUSTED_PROXIES` con sus rangos de salida y verificar S-14 (DD-32); sin eso el rate limit por IP es global. **También al desplegar** (decimosexta tanda): configurar la alerta de ritmo de registros de DD-49 (§12.4). **Al elegir el hosting** (decimonovena tanda): fijar la retención de los logs, que llevan `ip` y, con T-B912, `user_id` (datos personales). |
| **P-2** | ¿La verificación de email bloquea algo? | **Resuelta** (default aceptado) | No bloquea nada; la UI muestra un aviso hasta verificar (`/me` expone `email_verified`). DD-4, DD-13. *Decimosexta tanda (Accepted 2026-10-12, decisión del usuario: opción B)*: con DD-46, la verificación habilita invitar; todo lo demás sigue sin bloquearse. |
| **P-3** | ¿El Administrador puede reactivar un usuario desactivado? | **Resuelta** (default aceptado) | Sí: `POST /users/{id}/reactivate`, solo Administrador (`settings.manage`), auditado (`user.reactivated`). Vuelve a `active` si tenía contraseña o a `invited` con invitación nueva si no. Contrato, §4.6, `data-model.md` §2.6 y T-B604/T-B606. |
| **P-4** | ¿Cómo responde el registro con un email ya existente? | **Resuelta** (el usuario ajustó el default) | `409` con `code: email_already_registered`, mensaje explícito "Ya existe un usuario con ese email. ¿Querés recuperar la contraseña?" y `suggested_action: password_reset`; sin empresa, nombre ni estado. Se acepta conscientemente que confirma la existencia del email. Login y reset siguen no enumerables. DD-19, DD-20, DD-21, INV-20. |
| **P-5** | Duración de la sesión | **Resuelta** (el usuario eligió otro valor) | **24 h de inactividad / 7 días de vida máxima**. DD-10, ADR-006. |
| **P-6** | ¿La línea de request de los requests autenticados lleva `tenant_id` y `user_id` (DD-12)? | **Resuelta** (el usuario, 2026-10-16; decimonovena tanda) | **Los dos** (alternativa (a)): `httpx.SetLogPrincipal` desde `identity.Authenticate`, INV-38, T-B912 en `chore/001-logging-followups`. Alternativas descartadas: solo `tenant_id` (c1) o corregir DD-12 sin código (b). Detalle y costos en §18, decimonovena tanda. |

---

## 15. Riesgos

| ID | Riesgo | Prob. | Impacto | Mitigación |
|---|---|:---:|:---:|---|
| R-1 | El hosting elegido no permite crear roles desde la aplicación | Media | Alto | P-1; spike T-B012 en Fase 0 con el bootstrap real; alternativa aislada en `app.current_tenant_id()` + `InTenantTx` |
| R-2 | Rendimiento con miles de roles: `crm_app` es miembro de **todos** los roles de empresa. En PostgreSQL 16 se reportaron `GRANT` y `SET ROLE` lentos (cálculo de membresías cuadrático con miles de roles), corregido luego en el código de catálogo; además cada registro invalida la caché de membresías de todos los backends. **Medido en PostgreSQL 18.6** (T-B910, decimocuarta tanda): el costo es lineal. Cada registro paga cuatro operaciones (dos `GRANT` y dos `SET ROLE`) de ~2,4–3,1 ms por cada 1.000 roles, y cada conexión paga una vez, en su primer request después de un registro, ~28–33 ms de p95 con 10.000 roles | Alta (medido) | Bajo a la escala supuesta; Medio cerca del techo | Targets de §13 cumplidos con 10.000 roles (T-B910); techo y disparadores de DD-33 R-f sobre `tenant_roles_total` (§12.4); recalcular con la pendiente de la clase de instancia de producción (P-1) y con cada cambio de P; salida: ADR que reemplace a ADR-005 (alternativa B) |
| R-3 | Re-planificación: PostgreSQL re-analiza las sentencias preparadas con RLS cuando cambia el rol actual, así que con muchas empresas alternando en el mismo pool se reutilizan menos planes | Alta | Bajo (a esta escala) | Medir en T-B905; las queries de 001 son simples |
| R-4 | CVE-2026-14666: planes cacheados que ignoraban cambios de membresía de roles en políticas RLS | — | Medio | Exigir el último *minor* de PostgreSQL 18 que incluye el arreglo; `server_version` logueado al arrancar |
| R-5 | Operación: backups sin roles, entornos en el mismo clúster, roles huérfanos | Media | Medio | §12.4: `reprovision-roles` (T-B906), métrica de inventario, S-6 |
| R-6 | Falsa sensación de seguridad: el rol por empresa no protege contra inyección SQL con ejecución arbitraria (mismo límite que la alternativa) | — | Alto si ocurre | sqlc sin SQL dinámico; test de repositorio T-B011; revisión de código |
| R-7 | Enumeración por tiempo en `password-reset`: el trabajo depende del estado de la cuenta, en tres caminos (DD-39). Email inexistente: busca el email y vuelve. Usuario `disabled`: además cambia al rol de la empresa y lee la fila del usuario con lock (`FOR NO KEY UPDATE`, DD-40). Usuario `active` o `invited`: además escribe (revocar, token, outbox, auditoría) y hace `COMMIT`. El tiempo puede distinguir los tres; un pedido sin cupo por email vuelve antes de abrir la transacción en todos | Baja | Bajo | **Aceptado** (DD-39). Respecto del registro (DD-19), que confirma la existencia para cualquier estado (INV-20), solo agrega el estado: `active`/`invited` contra `disabled`. Las muestras que entran a la transacción las acota el cupo por email de DD-9 (3 de ráfaga y 1 cada 20 min: como mucho 3 + ⌊T/20 min⌋ en una ventana T, 6 en una hora, unos 72 por día), no un máximo por hora; el cupo por IP no acota por email (con varias IPs manda el de email). Cada muestra del camino de escritura le manda un email al dueño de la cuenta. Se revisa si DD-19 se reemplaza o si hay más de una instancia; la salida prevista es un piso de tiempo (DD-39, alternativa B) |
| R-8 | Bloqueo malicioso de cuentas ajenas (5 intentos) | Media | Bajo | Aceptado por la spec; rate limit por IP; el reset de contraseña sigue funcionando y limpia el bloqueo |
| R-9 | Complejidad para el equipo (8 roles, bootstrap fuera de goose) | Media | Medio | ADR-004/005 explican el porqué; tests de catálogo detectan desvíos; `make db-reset` en desarrollo |
| R-10 | Dependencias con soporte OpenAPI 3.1 todavía jóvenes | Baja | Bajo | Validación en tests con `libopenapi-validator`; sin generación de servidor (ADR-014) |
| R-11 | Enumeración masiva de emails por el registro (aceptada en P-4) usando muchas IPs | Media | Bajo | Rate limit por IP contando rechazos, costo de argon2id por intento, métrica `signup_email_exists_total` y runbook (§12.3); si se vuelve un problema, CAPTCHA o límite en el proxy (spec futura) |
| R-12 | Un proxy del hosting reescribe `Host` u `Origin` y `CrossOriginProtection` rechaza la SPA | Baja | Medio | Evento `csrf_rejected` y runbook (§12.3); si hace falta, `AddTrustedOrigin` con el origen público (cambio de configuración, no de diseño) |
| R-13 | Un JPEG de logo subido por un cliente que no es la SPA conserva metadatos EXIF (ubicación, dispositivo) o una orientación sin aplicar | Baja | Bajo | Solo un Administrador de la empresa puede subirlo y solo lo ve esa empresa; la SPA siempre vuelve a codificar (DD-F21); el plan de 005 debe tratar la orientación del logo en el PDF; si hiciera falta limpiar en el servidor, se evalúa con las alternativas de research R-24 |
| R-14 | Se filtra la clave de la CA local de mkcert de un desarrollador | Baja | Medio (permite interceptar HTTPS de ese equipo) | CA por equipo, fuera del repo; `.certs/` en `.gitignore`; en CI la CA es efímera (§10.5.1) |
| R-15 | Registros concurrentes serializados por el lock de `GRANT crm_tenant` (DD-33): una transacción de registro larga, un sembrado pesado de 002 o una reprovisión en bloque frenan todos los registros | Media | Medio | R-a..R-d de DD-33; métrica `signup_lock_timeout_total` y runbook; retención sin contención y ráfagas de 10 y 50 medidas en T-B910 (cumplen con 10.000 roles: retención p95 de 96–134 ms, 0 `503` con 10 y con 50; la corrida 1 de T-B905 sumaba la espera a la retención); pool explícito (DD-33 R-e); techo y disparadores (DD-33 R-f); al llegar a ellos, alternativa B o *pool* de roles pre-creados (research R-04c) |
| R-16 | `TRUSTED_PROXIES` mal configurada al desplegar: vacía detrás de un proxy (rate limit global) o con rangos de más (IPs falsificables) | Media | Medio | Default seguro; `0.0.0.0/0`/`::/0` rechazados; `trusted_proxies=` en el log de arranque; runbook §12.3; paso obligatorio en P-1 |
| R-17 | **Comportamiento interno de PostgreSQL** (DD-34, S-16): el arreglo depende de que leer un catálogo procese las invalidaciones de membresía pendientes antes del chequeo de `SET ROLE`. No está documentado: un *minor* o *major* nuevo (o un proveedor con otra compilación) podría cambiarlo, y el `42501` volvería. Donde no hay reintento (`InSystemTx` → `AsTenant`: resolución de sesión, login, tokens, worker) se vería como un `500` en el primer request después de registrarse | Baja–Media | Alto (el primer uso de la app falla justo después de registrarse; falsa alerta de `rls_violation`) | El test de reproducción de T-B103 corre en `make check`: una regresión se detecta en CI al subir la imagen de PostgreSQL, antes de producción (§12.4, "Actualizar PostgreSQL"); métrica `set_role_retry_total` y runbook §12.3; el reintento de `InTenantTx` como red; reporte upstream sugerido (research R-28); salidas estructurales: *pool* de roles pre-creados (research R-04c) o alternativa B de ADR-005 (P-1) |
| R-18 | La imagen de MinIO de desarrollo y tests es una recompilación de un tercero de un proyecto archivado: puede dejar de publicarse y no recibe parches (DD-36) | Media | Bajo (solo desarrollo y tests; producción usa otro S3) | Digest fijo (si falla, falla a la vista, no en silencio); una sola fuente de la referencia (`internal/testsupport/containers`, verificada contra `compose.yaml`); respaldo `cgr.dev/chainguard/minio` o copia propia en GHCR; a largo plazo, reevaluar el servidor S3 de desarrollo (research R-30) |
| R-19 | La clasificación de fallos SMTP (ADR-024) se apoya en códigos estándar que cada proveedor usa a su manera: un rechazo definitivo real puede reintentarse 8 veces, o un rechazo de configuración caer en la regla del destinatario | Media | Bajo | Sesgo a recuperable (ADR-024 §1); `last_error` con código y texto del proveedor para ajustar la regla; casos de T-B213; revisar la regla con el proveedor elegido (P-1) |
| R-20 | Un Administrador reserva el email de un tercero invitándolo, y lo desactiva para que el reset no le llegue: esa persona no puede registrar su empresa (DD-47) | Baja | Medio para la víctima; nulo para los datos | **Aceptado** (DD-47). Queda auditado con actor y empresa, y lo acota DD-48 (con DD-46, además, exige email verificado). Disparadores: el primer caso real (se diseña la liberación) o la spec de varias empresas por usuario (DD-2) |
| R-21 | El cupo global de registros (DD-49) es una palanca de denegación: quien sostenga 60/h desde 12 claves de IP deja sin registro a los usuarios legítimos mientras dure el ataque | Baja | Medio (temporal) | Alerta de ritmo y `signup_global_limited_total` (§12.3); bloqueo en el proxy; el valor se recalcula con la cuenta de DD-49 si cambian los cupos por IP. Salida estructural del crecimiento de roles: alternativa B de ADR-005 |
| R-22 | El outbox no tiene justicia entre empresas ni prioridad para los mensajes de seguridad: aun dentro de los cupos de DD-48, muchas claves pueden demorar por minutos los emails de otras empresas | Baja | Bajo | Cupos de DD-48; `outbox_oldest_pending_seconds` (§12.3). Salida si se repite: prioridad por tipo de mensaje (columna visible para `crm_worker`, INV-05, `data-model.md` §3.4, T-B109) |
| R-23 | *(Con DD-46.)* Pre-secuestro residual: si el dueño de un email confirma la verificación de una cuenta que no creó, el atacante queda verificado y puede invitar. Además, quien recupera una cuenta reclamada hereda nombre, plantilla y moneda base | Baja | Alto si ocurre | Cupo por usuario del reenvío y aviso en el email (DD-46 (3) y (4)); `ListUsers` muestra a los demás admins. Disparador: un caso real → opción C de DD-46 (verificar con la sesión del dueño) |
| R-24 | Una vulnerabilidad publicada en una dependencia Go, o en la librería estándar, alcanzable desde el código, llega a producción o pasa sin verse entre PRs | Media | Variable (según la vulnerabilidad) | ADR-026: `make vuln` bloqueante en PR y en `main`, corrida diaria con aviso por email, runbook §12.3. El binario desplegado sigue vulnerable hasta el próximo despliegue. Residual: dependencias de test, herramientas de `tools.mod` y npm (T-F009) quedan fuera del escaneo |

---

## 16. Matriz de mantenimiento (documentación viva)

La actualización de la documentación va **en el mismo cambio** que el código.

| Cuando cambies… | También tenés que actualizar… |
|---|---|
| Un endpoint (ruta, payload, código de error) | `contracts/openapi.yaml` (canónico) + §8 de este plan + la tabla de rutas de T-B801/T-B802 + `ui.md` si la consume |
| Un `code` de error o un `suggested_action` | §9.1 + `components/schemas/ErrorCode` / `SuggestedAction` del contrato (versión *minor* si se agrega un valor) + mapeo en `platform/httpx` o en el `http.go` del módulo + `ui.md` (mapa de mensajes del frontend) |
| El mapeo de errores de PostgreSQL o de contexto (`MapError`) | §9.2/§9.3 + T-B105 + §9.4 si afecta al worker |
| El cambio de rol en `platform/db` (lectura de catálogo, reintento, dónde aplica) o la versión de PostgreSQL | DD-34 + INV-27 + §4.3 + §9.2 + S-16/R-17 + research R-28 + T-B103/T-B104 + nota (b) en ADR-005 (nota nueva fechada si cambia la defensa); al subir la versión de PostgreSQL, correr el test de reproducción con la imagen nueva (§12.4) |
| Una transición de estado de usuario o invitación, o las reglas de cambio de rol | §4.6 + DD-26 + la tabla de transiciones en `identity/user.go` + tests T-B601/T-B603/T-B604 + catálogo de auditoría de `data-model.md` §2.6 |
| El modo de un lock sobre filas de `tenants` o `users` (query de INV-10, `LockManagedUser`, `GetTokenFlowUser`), el orden de locks de la administración de usuarios o de los flujos de identidad, una FK nueva hacia `tenants` o `users`, o una transacción que escriba o bloquee la fila de `tenants` (Fase 7 o specs siguientes) | DD-40 + INV-10 + §4.5 (reset, invitación, desactivación y reactivación) + research R-16 (nota) + `data-model.md` §2.1, §2.2 y checklist de §6 + la regresión de DD-40 y la regla R0 de T-B604 (con `FOR UPDATE` tienen que seguir fallando) |
| Cómo lee el login al usuario, o qué revoca la desactivación | DD-41 + INV-11 + T-B604 (R4, R5) + DD-40 si se agrega un lock |
| La matriz de permisos | `authz` + tabla de T-B207 + `Permission` en el contrato + FR-007 (spec, con aprobación) + ADR-013 si cambia el mecanismo |
| El modelo de datos | `data-model.md` (tablas, ER, privilegios por rol) + migración nueva + lista de tablas de T-B107 |
| Una tabla de empresa nueva (cualquier spec) | Checklist de `data-model.md` §6; los tests de catálogo (T-B107..T-B110) la verifican solos |
| Privilegios o políticas de un rol de sistema | `data-model.md` §3.4 + test T-B109 + §4.4 de este plan |
| Un archivo de queries de sistema (agregar, mover o renombrar) | Tabla de rutas de §4.4 + `data-model.md` §3.4 + `queryrules.DefaultExceptions` y T-B112 |
| La duración de la sesión | DD-10 + ADR-006 (con ADR nuevo, ya aprobado) + defaults de `platform/config` + T-B002/T-B305/T-B307 + descripción de la cookie en el contrato |
| La postura de enumeración (registro, login, reset), incluido el tiempo de respuesta del reset | DD-19 + DD-39 + INV-13/INV-20 + R-7 + research R-15 + tests T-B305/T-B402/T-B404/T-B501/T-B506. Si se reemplaza DD-19 o se despliega más de una instancia, revisar DD-39. Si cambia un cupo de DD-9 (ráfaga o reposición), recalcular las cotas de DD-9, DD-39 (3) y R-7 |
| Las cabeceras de caché de la API o del logo | DD-23/DD-28 + INV-21 + §10.7 + contrato (`/tenant/logo`, descripción general) + T-B203/T-B705 + nota de ADR-011 si cambia la política para archivos |
| El montaje del mux raíz, las cabeceras o la CSP de la SPA | DD-22/DD-29 + §10.7 + ADR-019 + `ui.md` §21 + T-B004/T-F007 |
| Un `5xx` nuevo en `web.NewHandler`, o el nivel de log de una respuesta `5xx` esperada | DD-50 + §12.3 + `ui.md` §21 + T-F011 (filas de nivel) |
| Los campos de la línea de request, o quién llama a `httpx.SetLogPrincipal` | DD-12 + INV-38 + §11.1 + §12.1/§12.3 + T-B203 (fila del log de request) + T-B912 (filas y mutaciones; una ruta pública nueva suma su fila "sin las claves") |
| Las reglas de `APP_BASE_URL`, el TLS local (`TLS_*`), el HSTS por modo o los `APP_LINK_*` | DD-14/DD-24 + INV-23 + §10.5/§10.5.1 + T-B002/T-B004/T-B014 + nota en ADR-006 + `ui.md` §6.2/§21.3 + README (desarrollo) + job de E2E |
| La política de IP del cliente (`TRUSTED_PROXIES`, cabeceras leídas, clave de rate limit, posición de `ClientIP` en la cadena común) | DD-32 + DD-22 + INV-25 + §10.3/§10.5/§12.1/§12.3 + research R-25 + T-B002/T-B011/T-B219/T-B217 + `data-model.md` (columnas `ip`) + paso de despliegue en P-1 |
| La transacción de registro (qué hace después de aprovisionar, `lock_timeout`) o la reprovisión | DD-33 + INV-26 + §4.5 + §13 + nota en ADR-005 si cambia una restricción + T-B303/T-B905/T-B906/T-B910 + el plan de 002 (R-c) |
| `pool_max_conns` de producción, `lock_timeout` del registro o la cantidad de instancias | DD-33 R-a/R-e + §13 (la cuenta de la ráfaga) + T-B910 + T-B303 (si cambia `lock_timeout`) + **antes de desplegar**, el techo y los disparadores de DD-33 R-f, §12.4 y la alerta (con P = 16, el techo baja a ~3.600–6.600) |
| Los límites del logo (archivo, cuerpo, dimensiones, partes) | DD-11/DD-31 + INV-24 + contrato (`PUT /tenant/logo`, `PayloadTooLarge`) + `data-model.md` §2.1 + constantes de `internal/tenant` + T-B703/T-B705 + la constante del cliente en `ui.md` + nota en ADR-011 |
| Estrategia de aislamiento, sesiones, email, archivos | ADR nuevo que reemplace al vigente (nunca editar uno aceptado; solo notas fechadas de detalle) |
| El bootstrap de roles o la operación de backups | `db/bootstrap/` + §12.4 + ADR-004/005 + README (operación) |
| La clasificación de fallos de entrega, el formato o el saneamiento de `last_error`, o los niveles de log del worker | ADR-024 y ADR-025 (ADR nuevo si cambia la decisión) + §9.3/§9.4 + INV-28/INV-30 + §10.3 + §12.1/§12.3 + `data-model.md` §2.5 + T-B211/T-B213 |
| `SendBudget`, el timeout por etapa del adaptador SMTP, sus opciones de go-mail (`WithoutRset`), la versión de go-mail o `idle_in_transaction_session_timeout` de `crm_app` | DD-35 + INV-29 + ADR-024 §5 + `db/bootstrap/` + T-B211/T-B213 (los dos tests que fijan la relación) + timeout de apagado (T-B909). Al subir go-mail, volver a contar las ventanas de *deadline* en su código |
| El aplazamiento de mensajes del `Dispatcher` (cuándo, demora, query) | ADR-024 §6 + INV-31 + §4.4 + §9.4 + `data-model.md` §2.5 y §3.4 + `queryrules.DefaultExceptions` (`DeferMessage`) + T-B112/T-B211 |
| La imagen de un contenedor de desarrollo o de test (PostgreSQL, Mailpit, MinIO) | `internal/testsupport/containers` y `compose.yaml` en el mismo cambio (lo verifica un test) + DD-36 si es MinIO + nota en ADR-011 si cambia el servidor S3 de desarrollo |
| Las claves, los valores o los tipos que `audit.Recorder` rechaza (incluida la búsqueda dentro del texto de DD-37 (4)), o el catálogo de acciones de auditoría | DD-37 + INV-32 + `data-model.md` §2.6 (nota de `data`, catálogo y "Qué va en `data`"; verificar que ninguna clave ni valor nuevo del catálogo choque con la política) + T-B209 (casos de credenciales y de "sin falsos positivos") + el test de la operación que audita la acción (claves exactas: T-B303 y los de las Fases 4 a 7) |
| El límite o la normalización de `user_agent` | DD-38 + INV-33 + `httpx.MaxUserAgentRunes` + `CHECK` de `sessions` y `audit_log` (migración nueva) + `data-model.md` §2.3/§2.6 + T-B209/T-B303 |
| El orden de la cadena común de middlewares | DD-22 + DD-32 + §11.1 + T-B203/T-B204 |
| La forma de validar contra el contrato en los tests (respuestas globales, request solo en `2xx`, opciones del validador), la versión de `libopenapi-validator` o la cantidad de contratos (spec 002) | `internal/testsupport/contract` + T-B311 + nota de ADR-014 (ADR nuevo si cambia la decisión) + §8 + §11.1 + la regla `depguard` de la librería |
| La transacción de `PATCH /tenant` o del logo (lock, orden, columnas que escribe, compensación del objeto, contextos de la limpieza, relectura de `GetLogo`) | DD-40 + DD-42 + INV-17 + INV-34 + §4.5 (subida del logo) + §11.1 + §12.1/§12.3 + regla R0 de T-B604 (lista de queries que bloquean `tenants`) + T-B702/T-B703/T-B704 + checklist de `data-model.md` §6 |
| La semántica de `PATCH /tenant` (`null`, texto vacío, sin cambios, zona horaria) o la validación de la zona en el registro | DD-43 + DD-27 + contrato (`updateTenant`, `TenantUpdate`) + `data-model.md` §2.1 y §2.6 + T-B303/T-B701/T-B702/T-B705 + `ui.md` §13.11 si cambia lo que manda la SPA |
| El bucket de desarrollo o el *healthcheck* de `minio` en `compose.yaml` | §10.5.1 + T-B707 + README (Levantar todo) + `.env.example` |
| Cómo arranca o se apaga `crm serve` (servidores, listeners, worker, `env`) | Reglas (1) a (6) de T-B801 en el mismo PR + T-B911 + §11.1 (`internal/app`) + §9.4 |
| La versión de Go en `go.mod` | Antes de subirla, revisar si la versión nueva agrega formas de construir, convertir o asignar un valor, o de seleccionar un campo, que el guard de T-B801 no ve (la decimocuarta revisión encontró `new` con una expresión; la decimoquinta, los genéricos). Reglas (4) y (6) de T-B801 y sus mutaciones, en el mismo PR. Un *patch* (`1.27.x`, p. ej. por una vulnerabilidad de la librería estándar, ADR-026) no cambia el lenguaje y no necesita esa revisión. Siempre: la misma línea `toolchain` en `tools.mod` (ADR-026, I-2) |
| Una función, tipo o constante exportada de `internal/` que usa otro paquete | §11.1 en el mismo PR |
| `tenant_roles_total` llega a un disparador de DD-33 R-f (hoy 5.000 y 8.000) | §12.4: ADR que reemplaza a ADR-005 (al 50 %) o su fase en producción (al 75 %) |
| La clase de instancia de PostgreSQL de producción o su versión | Medir la pendiente (T-B910 M-1 y M-2 contra una instancia descartable) + techo y disparadores de DD-33 R-f + §12.4 + la alerta |
| Una operación nueva que concede o restaura autoridad (rol, estado, invitaciones; en el futuro, claves de API), o el lock con el que empieza la administración de usuarios | DD-44 + INV-35 + T-B1001 (sumar la operación a sus filas y mutaciones) |
| Un flujo nuevo que deriva una contraseña dentro de una transacción, la concurrencia del hasher (H) o `pool_max_conns` (P) | DD-45 + INV-36 (H < P) + T-B1003 + nota de ADR-007 + DD-33 R-e |
| Los cupos de invitación, el cupo global de registros o el cupo por usuario del reenvío de la verificación (valores, claves, orden, rutas que cubren, respuesta) | DD-48/DD-49/DD-46 (3) + DD-9 (cotas) + contrato (`429` y descripciones) + T-B1005/T-B1007/T-B1009 + §12.3/§12.4 (alerta) + R-21/R-22/R-23 + `ui.md` (§11.1, §13.13 y los textos de `rate_limited`) |
| Qué habilita la verificación del email, o qué la completa | DD-46 + DD-4/DD-13 + P-2 + INV-37 + contrato (`email_not_verified` y descripciones) + `data-model.md` §2.2 + spec (clarificación) + `ui.md` + T-B1009 |
| Una dependencia de `go.mod` (agregar, subir o bajar) | `make vuln` en verde en el mismo PR (lo corre el workflow `vulncheck`, ADR-026) |
| La versión de govulncheck, sus flags, el alcance del escaneo o el workflow `vulncheck` | ADR-026 (nota fechada, o ADR nuevo si cambia la decisión) + `Makefile` + `.github/workflows/vulncheck.yml` + controles y mutaciones de T-B1101 + §12.3 + README |
| El SHA de una action | El mismo SHA en todos los workflows (`ci.yml`, `vulncheck.yml`) |
| Una vulnerabilidad aceptada (alta, revisión o vencimiento) | `docs/seguridad/vulnerabilidades-aceptadas.md` + la exclusión de `make vuln`, en el mismo PR (ADR-026 §4) |
| Un término nuevo | `docs/glosario.md` |

---

## 17. Términos agregados al glosario

001 introduce estos términos. Se aprobaron el 2026-09-29 y ya están en `docs/glosario.md`:

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Invitación | `Invitation` | Enlace de un solo uso, válido 7 días, para que un usuario invitado defina su contraseña. |
| Sesión | `Session` | Acceso iniciado desde un dispositivo; vence tras 24 h sin uso o 7 días, y se cierra al salir, al desactivar el usuario o al cambiar la contraseña. |
| Token de un solo uso | `UserToken` | Secreto enviado por email para verificar el email, restablecer la contraseña o aceptar una invitación. |
| Permiso | `Permission` | Capacidad concreta de la matriz de FR-007 (p. ej. `settings.manage`). |
| Mensaje saliente | `OutboxMessage` | Email pendiente de envío, guardado junto con la operación que lo originó. |

"Modo local" (DD-24), "proxy de confianza" (DD-32), "tarea periódica" (`PeriodicTask`) y
"reintento del cambio de rol" (DD-34) son términos técnicos, no del dominio: no van al glosario.

---

## 18. Cambios posteriores a la aprobación (2026-09-29 a 2026-10-16)

### Estado de la implementación (2026-10-16)

- **2026-10-16 (decimonovena tanda)**: la revisión del PR #34 encontró que la línea de request no lleva `tenant_id` ni `user_id`, como pide DD-12 (ya pasaba en `main` antes del #34). La decimonovena tanda (abajo, *Accepted*, P-6 aprobada por el usuario) decide escribirlos en los requests autenticados (T-B912, `backend-developer`). Lo demás del backend de 001 sigue completo en `main` (`d0f0e4f`).
- **2026-10-16**: la decimoctava tanda (abajo, *Accepted*) elige el mecanismo de H-17 de `ui.md` (DD-50, T-F011; P-F15 aprobada por el usuario) y deja registrado qué error devuelve `runServe` cuando fallan los dos servidores (observación del PR #31, T-B911). El backend de 001 sigue completo en `main`.
- **2026-10-14**: la decimoséptima tanda (abajo, *Accepted* 2026-10-14) cierra la unidad bloqueada de la auditoría de `b945373` (CVE de dependencias) con ADR-026 y la Fase 11 de `tasks.md`, antes del frontend. La Fase 10 está en `main` desde el PR #20 (`e8112b7`).
- **2026-10-12**: la decimosexta tanda (abajo, *Accepted* 2026-10-12) responde a la auditoría de seguridad de `b945373` con la Fase 10 de `tasks.md`. Se implementa en una rama nueva desde `main`, después del merge de la decimoquinta.
- **2026-10-10**: las Fases 0 a 9 del backend están en `main` (la 9 con el PR fdelillo/crm#17, `b945373`). Los pendientes no bloqueantes de la revisión final de ese PR van en un PR solo de tests y texto (decimoquinta tanda, abajo).
- **2026-10-08 (cierre de la Fase 9)**: la Fase 9 está completa en `feat/001-backend-phase-9` (PR fdelillo/crm#17), con T-B910 cumplido en las dos corridas. La decimocuarta tanda (abajo) registra los números y el techo de ADR-005. El detalle está en `tasks.md` (Estado de la implementación).
- **2026-10-08**: las Fases 0 a 8 del backend están en `main` (`a06b8b8`). La Fase 9 está en `feat/001-backend-phase-9` (PR fdelillo/crm#17, borrador), detenida en T-B905; la decimotercera tanda (abajo) define cómo sigue. El detalle está en `tasks.md` (Estado de la implementación).
- **2026-10-05**: la Fase 6 está en curso en `feat/001-backend-phase-6` (PR fdelillo/crm#13, borrador), detenida antes del checkpoint por el deadlock de la novena tanda (abajo); se reanuda con esa tanda. El detalle está en `tasks.md` (Estado de la implementación).
- **2026-10-04**: las Fases 0 a 5 del backend están mergeadas en `main` (la 5 con el PR
  fdelillo/crm#11, fa22314). Antes de la Fase 6 se aplican los ajustes de la octava tanda (abajo)
  en `fix/001-phase-5-followups`. El detalle por fase está en `tasks.md` (Estado de la
  implementación).
- **2026-10-02**: las Fases 0, 1 y 2 del backend están mergeadas en `main` (la 2 con el PR
  fdelillo/crm#8, 2ff34be). La Fase 3 empieza en `feat/001-backend-phase-3`, después de los ajustes
  de la séptima tanda (abajo). Los puntos siguientes son el estado al 2026-09-30.
- **Fase 0 del backend**: implementada y **mergeada** (PR fdelillo/crm#6).
- **Fase 1 del backend**: implementada en la rama, **en revisión**, con arreglos en curso. Incluye
  la primera defensa de DD-34 (commit e3d990b); la segunda (reintento en `InTenantTx`) la está
  implementando el `backend-developer`.
- Las decisiones de la tercera tanda (abajo) tocan tareas ya implementadas: T-B002 y T-B004
  (Fase 0), T-B011 (Fase 0), T-B105 y T-B112 (Fase 1). La cuarta tanda toca T-B103 y T-B104
  (Fase 1). Se aplican como ajustes en la rama de la Fase 1 o al empezar la Fase 2; la lista está
  en la nota de revisión de `tasks.md`.

### Primera tanda (2026-09-29): H-1 a H-9

Hallazgos del `frontend-architect` (`ui.md` §27), aprobados por el usuario en su totalidad
(incluida la dependencia `gzhttp`), y decisiones del usuario sobre el frontend que afectan al
backend. Ninguno cambia una decisión aceptada de ADR-001 a ADR-014: son detalles que se registran
como `DD-n` y, donde corresponde, como **notas fechadas** en los ADR (regla de
`docs/adr/README.md`). Por eso no se creó un ADR nuevo.

| Hallazgo | Qué cambió | Dónde | ADR |
|---|---|---|---|
| H-1 Montaje de la SPA | Mux raíz: `/api/` → chi, ops, resto → `web` | DD-22, INV-22, §4.1, §11, §11.1; T-B004/T-B005/T-B011 | Notas en ADR-001 y ADR-002; decisión en ADR-019 |
| H-2 Caché del logo | `private, no-cache` + `ETag` por objeto; parámetro `v` ignorado; `304` | DD-23, INV-21, §10.7; contrato; T-B703/T-B705/T-B801 | Nota en ADR-011 |
| H-3 Desarrollo local | *(Reemplazado por H-10.)* `http://localhost`/`127.0.0.1` con `COOKIE_SECURE=true` | DD-24 (versión anterior) | Nota en ADR-006 (corregida por la del H-10) |
| H-4 Invitación vencida | `invitation_expires_at` informa la última aunque haya vencido; la limpieza la conserva | DD-25; contrato; `data-model.md` §2.4/§3.4; T-B606/T-B901 | — |
| H-5 Rol de un invitado | Reinvitar con otro rol lo cambia; `PUT …/role` para `invited`; `disabled` → `invalid_state` | DD-26, §4.6; contrato; `data-model.md` §2.6; T-B601/T-B603/T-B606 | — |
| H-6 Zona horaria del registro | Desconocida → default; `time/tzdata` embebido | DD-27; contrato; T-B303 | — |
| H-7 `no-store` | En toda la API salvo el logo | DD-28, INV-21, §10.7; contrato; T-B203 | — |
| H-8 Cabeceras y gzip de la SPA | Tabla de cabeceras y CSP; `gzhttp` aprobada solo para la SPA | DD-29, §10.7, §1 | Decisión en ADR-019 (la aprobación de la dependencia queda registrada acá) |
| H-9 Rechazo de CSRF | *Deny handler* problem+json `forbidden` | DD-30, §10.2, §9.1; T-B203 | Nota en ADR-006 |
| Rutas en inglés | Defaults de `APP_LINK_*` confirmados | DD-14, §10.5, S-10; T-B002/T-B213 | — |
| Logo grande | El navegador lo achica; los límites del backend no cambian | DD-11 | — |

### Segunda tanda (2026-09-29): H-10, H-11 y re-codificación de JPEG

| Hallazgo | Qué cambió | Dónde | ADR |
|---|---|---|---|
| H-10 Cookie `__Host-` en `http://localhost` | Chrome/Chromium la rechaza (Safari rechaza `Secure`), así que DD-24 y R-23 estaban mal. Decisión del usuario: **HTTPS local con mkcert** en desarrollo y E2E. `APP_BASE_URL` siempre `https://`; se eliminan la excepción `http://localhost` y `COOKIE_SECURE`; `TLS_CERT_FILE`/`TLS_KEY_FILE` solo en modo local; sin HSTS en modo local; tests HTTP con `httptest.NewTLSServer`; mkcert en el job de E2E | DD-24 (reescrita), INV-23, §10.1, §10.2, §10.3, §10.5, §10.5.1, §10.7, §11, §11.1, §12.2, §12.3, S-12, S-13, R-14; research R-23; T-B002, T-B004, T-B005, T-B014 (nueva), T-B203, T-B213, T-B305, T-B404 | Nota 2026-09-29 (b) en ADR-006 (corrige la nota de H-3); nota en ADR-012 |
| H-11 Tamaño exacto del logo | Archivo ≤ 2 097 152 bytes (2 MiB, decisión del usuario), medido sobre la parte `file`; cuerpo multipart ≤ 2 162 688 bytes; una sola parte `file`; errores por caso | DD-11, DD-31 (nueva), INV-24, §4.5 (diagrama de subida), §9, §10.3, §11.1, §13; contrato v0.3.1; `data-model.md` §2.1; research R-24; T-B703, T-B705, T-B706 | Nota 2026-09-29 (b) en ADR-011 |
| JPEG siempre re-codificado en el navegador | Confirmado por el usuario (DD-F21). **El backend no cambia**: sigue validando por sí mismo y guarda los bytes sin modificar; se documenta que no quita EXIF y el riesgo residual | DD-11, INV-24, R-13; `data-model.md` §5; research R-24 | Nota 2026-09-29 (b) en ADR-011 |

**Por qué no hay ADR nuevo tampoco en esta tanda**: H-10 no cambia la decisión de ADR-006 (sesión
en base, cookie `__Host-` `HttpOnly; Secure; SameSite=Lax`, tres capas de CSRF): corrige una regla
de configuración que era detalle (y que ya estaba registrada como nota) y **quita** una vía de
escape (`COOKIE_SECURE=false`), lo que endurece la decisión en vez de cambiarla. H-11 fija el valor
exacto de una regla que ADR-011 ya enunciaba ("≤ 2 MB") y cómo se mide. Ambas van como notas
fechadas que corrigen o precisan, sin editar el texto aceptado.

### Tercera tanda (2026-09-30): decisiones previas a la Fase 2

Surgieron durante la implementación y la revisión de las Fases 0 y 1; el usuario aprobó las
recomendaciones tal cual.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| `405` sin código propio | `method_not_allowed` en `ErrorCode` (antes se respondía `malformed_request`); cabecera `Allow` obligatoria. Verificado en chi v5.3.2 que un manejador de `405` propio no recibe la lista de métodos: se arma con `Mux.Match` (ya lo hace `internal/app/root.go`) | Contrato **v0.4.0** (regla global); §8, §9.1, §9.2, §9.3, §10.7; research R-26; T-B004 | — (el formato de ADR-009 no cambia) |
| IP del cliente detrás de proxies | `TRUSTED_PROXIES` (vacía por defecto), `httpx.ClientIP` como única fuente de IP, XFF de derecha a izquierda, `Unmap()`, rechazo de `0.0.0.0/0` y `::/0`, clave de rate limit /64 en IPv6; campo `ip` en el log de request (el plan ya lo pedía y faltaba en la implementación) | DD-32 (nueva), DD-9, DD-12, INV-25 (nueva), §1, §10.3, §10.5, §11, §11.1, §12.1–12.3, S-14, R-16, P-1 (paso de despliegue); research R-25; T-B002, T-B011, T-B203, T-B204, T-B217, T-B218, T-B219/T-B220 (nuevas) | — |
| Cliente que corta la conexión | `db.ErrCanceled`; sin respuesta y log `INFO` `client_canceled` con `status=499` si el cliente se fue; `503` si la cancelación fue interna; el worker no cuenta la cancelación como intento | §4.5 (diagrama), §4.6, §9.1–9.4, §12.1, §12.3, S-15; research R-27; T-B105, T-B106, T-B203, T-B204, T-B211, T-B908 | — |
| Lock de `GRANT crm_tenant` | Registros serializados desde PostgreSQL 16; se acepta con R-a (`lock_timeout` 2 s → `503` + `Retry-After`), R-b (sin E/S de red tras aprovisionar, p95 < 250 ms), R-c (restricción heredada para el plan de 002) y R-d (reprovisión con una transacción por empresa, sin ejecuciones simultáneas) | DD-33 (nueva), DD-3, INV-26 (nueva), §4.5, §9.1, §9.2, §10.3, §10.4, §11, §11.1, §12.1, §12.3, §12.4, §13, R-15; contrato (descripción del registro y `Retry-After` en `ServerError`); `data-model.md` §3.3; research R-04c; T-B105, T-B303, T-B304, T-B305, T-B905, T-B906, T-B907 | **Nota 2026-09-30 en ADR-005** (consecuencia de la alternativa elegida, no cambio de decisión) |
| Rutas de las queries de sistema | Cuatro archivos con ruta exacta, uno por módulo dueño de las tablas; la limpieza de tablas de `identity` pasa a `identity/store/cleanup.sql` y corre como `PeriodicTask` del `Dispatcher`; la query de T-B907 va en `tenant/store/provisioning.sql` | §4.1, §4.4 (tabla nueva), INV-04, §11, §11.1; `data-model.md` §3.3, §3.4 y checklist §6; research R-04b; T-B112, T-B902, T-B903, T-B907 | — (aplica ADR-001) |
| FK de `sessions`/`user_tokens` a `tenants` | Documentación alineada con lo implementado y con el checklist: `tenant_id → tenants(id)` en ambas | `data-model.md` §1, §2.3, §2.4 | — |

**Por qué no hay ADR nuevo en esta tanda**: ninguna de las cuatro cambia una decisión aceptada.
El código `405` agrega un valor a un enum cuyo formato fija ADR-009; la política de IP y las
cancelaciones son detalles de `platform/httpx` y `platform/db`; el lock de `GRANT` es una
consecuencia de la alternativa A de ADR-005 que se acota sin cambiarla (por eso va como nota
fechada, que además suma un argumento a la comparación con la alternativa B).

**Hallazgo para el desarrollador**: `queryrules.DefaultExceptions` hoy exime
`internal/platform/outbox/store/worker.sql` pensando en que ahí viva también la limpieza periódica.
Esa ruta se mantiene, pero solo para las queries de `outbox_messages`; la limpieza de `sessions`,
`user_tokens` y `login_throttles` va en `internal/identity/store/cleanup.sql` (ADR-001: un módulo
no lee ni borra tablas de otro), y hay que agregar esa ruta y `internal/tenant/store/provisioning.sql`
a la lista de excepciones (T-B112). Como la limpieza es de la Fase 9, no hay código que mover todavía.

### Cuarta tanda (2026-09-30): `SET ROLE` a una empresa recién aprovisionada

Hallazgo de la implementación de la Fase 1 (test de reproducción con registros concurrentes) y
decisión del usuario: mantener el arreglo aplicado y sumar el reintento.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| Primer `SET ROLE` desde otra conexión falla con `42501` (PostgreSQL 18.6) | (1) Lectura de catálogo en el mismo viaje que el `SET LOCAL ROLE`, en todo cambio de rol (commit e3d990b; de 64–105/600 a 0/1800). (2) Un único reintento en `InTenantTx` si el `SET ROLE` inicial falla con `42501` antes de ejecutar `fn`; nunca después de `fn`, ni en roles de sistema, ni en `AsTenant`; log `WARN` y métrica `set_role_retry` | DD-34 (nueva), INV-27 (nueva), INV-19 (excepción acotada), §4.3, §4.5 (diagrama nuevo y nota del registro), §8, §9.1–9.4, §10.3, §10.4, §11, §11.1, §12.1–12.4, §13, S-16, R-17, P-1, §16; research R-28; T-B103, T-B104 (y la métrica en T-B903, el costo en T-B905) | **Nota 2026-09-30 (b) en ADR-005** (otra consecuencia de la alternativa A; un argumento más para B) |

**Por qué no hay ADR nuevo**: la decisión de ADR-005 (rol por empresa) no cambia. DD-34 es un
detalle de cómo `platform/db` cambia de rol, y se registra como nota fechada en ADR-005 porque es
un costo de haber elegido A que la comparación con B (abierta en P-1) tiene que ver.

**Observación para el usuario (no bloquea)**: el reintento cubre `InTenantTx`, pero el primer
request después de registrarse (`GET /me`) resuelve la sesión con `InSystemTx(crm_auth)` →
`AsTenant`, un camino que por decisión no se reintenta. Ese camino queda cubierto solo por la
lectura de catálogo. Hoy alcanza (0/1800), pero si R-17 se materializa, es donde se vería primero.
Si se quisiera cubrirlo, la opción segura sería reintentar la transacción completa de
`ResolveSession`, que solo lee y no tiene efectos antes del `AsTenant`. No se diseña ahora.

Coordinación con la sección Frontend de `tasks.md`: T-F007 y T-F008 son código Go (paquete `web` y
cableado de la SPA en el mux raíz), las implementa `backend-developer` y dependen de T-B005 (mux
raíz con el punto de inyección `RootDeps.SPA`) y T-B204 (middlewares comunes). La numeración no
cambia.

Lo que la tercera tanda le pide al frontend (lo actualiza el `frontend-architect` en `ui.md` y en
su sección de `tasks.md`; este plan no lo toca):

- Un mensaje para `method_not_allowed` en el mapa exhaustivo de `ErrorCode` (T-F101 falla al
  compilar hasta que exista, a propósito) y la referencia al contrato v0.4.0 en T-F004.
- El `503` del registro puede traer `Retry-After` (DD-33): el mensaje de "Reintentar" puede usarlo.

La cuarta tanda no le pide nada al frontend: no cambia el contrato.

### Quinta tanda (2026-10-01): decisiones de la revisión del PR #8 (Fase 2) — **Accepted**

Estado: la Fase 2 está implementada en la rama `feat/001-backend-phase-2` (PR fdelillo/crm#8), en
revisión (`make check` en verde). La revisión dejó dos decisiones de diseño pendientes, que se
resuelven acá; rigen cuando el usuario las apruebe y se aplican en la misma rama.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| Clasificación de fallos SMTP (I2) | Solo son definitivos el rechazo del destinatario y los bugs. Todo `5xx` de la conexión (saludo, EHLO, STARTTLS, AUTH) o de MAIL FROM, y los `5xx` de RCPT TO o DATA que no identifican al destinatario, son `config`: recuperables y en `ERROR`. `outbox.DeliveryError` (causa + fase + código) reemplaza a `PermanentError` | §4.6, §9.3, §9.4, §11, §11.1, INV-28, §12.1, §12.3, R-19; `data-model.md` §2.5; research R-29; T-B211, T-B213, T-B214 | **ADR-024 (nuevo)**; nota 2026-10-01 en ADR-010 |
| `last_error` y logs (M1) | Formato `<causa> <fase>[ <código>[ <extendido>]]: <detalle>`, saneado en un solo lugar (tokens con `@` → `[redacted]`, una línea, ≤ 1000 caracteres); nivel de log por causa; el `error` original de una entrega nunca se loguea (el de go-mail incluye el destinatario) | §9.4, INV-30, §12.1; `data-model.md` §2.5; T-B211, T-B213 | ADR-024 §3 |
| Error de configuración persistente (`535`) | Recuperable y consume intentos (falla a las ~19 h); `ERROR` en cada intento; corte del ciclo ante fallos de conexión; métrica `outbox_delivery_errors_total{cause}` (Fase 9) y fila de runbook. Sin *circuit breaker* ni canal de alerta propio | §9.4, §12.1, §12.3; T-B211, T-B903 | ADR-024 §4 |
| Presupuesto del envío (M7) | `SendBudget` = 20 s alrededor de `Handle`; go-mail con 5 s por etapa y `WithoutRset` (4 ventanas); `SendBudget` + 10 s ≤ `idle_in_transaction_session_timeout` (30 s); transacción con `context.WithoutCancel`; `nil` si `IsDelivered()`; apagado ≥ 25 s | DD-35, INV-29, §9.4, §11.1, S-17; research R-29; T-B211, T-B213, T-B214, T-B908, T-B909 | ADR-024 §5 |
| Aislamiento por mensaje (I1) | Un fallo de `AsTenant`, `GetMessage` o del marcado aplaza **ese** mensaje (solo `next_attempt_at`, como `crm_worker`, con el privilegio que ya existía) con demora `clamp(edad, 10 s, 15 min)`, y el ciclo sigue; `Run` loguea el `err`. `Enqueue` fija `created_at` y `next_attempt_at` con el reloj inyectable (también resuelve M6) | §4.4, §4.6, §9.4, INV-31, §12.1, §12.3; `data-model.md` §2.5 y §3.4; T-B112 (`DeferMessage`), T-B211, T-B212 | ADR-024 §6 |
| Imagen de MinIO (M10) | `quay.io/minio/minio` ya no se descarga sin login (desde 2026-09-24/25) y MinIO no publica más imágenes. Compose y tests usan la misma: `ghcr.io/coollabsio/minio:RELEASE.2025-10-15T17-29-55Z@sha256:…`; las referencias de imágenes se centralizan en `internal/testsupport/containers`, con un test contra `compose.yaml` | DD-36, §1, §11, S-18, R-18; research R-30; T-B215, T-B216 | Nota 2026-10-01 en ADR-011 |

**Por qué un ADR nuevo y no una nota en ADR-010**: la regla "`5xx` → definitivo" es parte del
texto de la decisión aceptada (viñeta "Reintentos"), no un detalle que se precisa: el cambio invierte
su resultado para una familia de errores y fija una estrategia de errores (causas, formato
persistido, aislamiento) que sobrevive a esta fase. Por la regla de `docs/adr/README.md` va en un
ADR nuevo. Como el resto de ADR-010 no cambia, ADR-010 sigue `Accepted` con una nota que señala el
reemplazo parcial. La imagen de MinIO, en cambio, no cambia ninguna decisión de ADR-011 (S3
compatible, MinIO en desarrollo): va como nota fechada y `DD-36`.

**Invariantes**: se agregan INV-28 a INV-31. Se **altera**, de forma documentada, una propiedad que
`data-model.md` §3.4 afirmaba ("el worker no actualiza nada como `crm_worker`"): ahora aplaza
mensajes moviendo `next_attempt_at`, con el mismo privilegio y la misma política (T-B109 no cambia).
Se preservan INV-09 (el payload se borra solo al llegar a `sent` o `failed`; un mensaje aplazado
conserva el suyo mientras siga pendiente), INV-16, INV-19 (un `42501` en el worker se loguea como
`rls_violation` y no se traduce) e INV-27 (sin reintento dentro de la transacción: el aplazamiento
es otra transacción).

**Hallazgos de documentación**: (1) research R-11 y ADR-010 decían que go-mail ofrece "timeouts con
`context`"; en v0.8.1 el `context` solo acota el *dial* (corregido con notas en R-11 y en ADR-010).
(2) El árbol de §11 decía que `platform/mailer` hace el "render de plantillas", pero las plantillas
viven en `internal/identity/emails` (T-B214), que es lo correcto por ADR-001: corregido.

Esta tanda no le pide nada al frontend: no cambia el contrato.

### Sexta tanda (2026-10-01): tercera revisión del PR #8 (Fase 2) — **Accepted**

Estado: la Fase 2 sigue en revisión en `feat/001-backend-phase-2` (PR fdelillo/crm#8, HEAD
31fb773). Una revisión externa encontró cuatro puntos (P1–P4) y quedaban dos pendientes de la
revisión anterior. Se verificaron contra el código antes de decidir:

- **P1**, confirmado: `containsSecret` (`internal/platform/audit/audit.go`) solo reconoce claves que
  contienen `password` o `token`; `{"headers": {"Authorization": …}}` llega a `InsertAudit`. El test
  `TestRecordRejectsSecrets` pasa `tx = nil` y acepta cualquier error, así que el rechazo que
  observa es el de la transacción faltante.
- **P2**, confirmado: `sanitizeDetail` (`internal/platform/outbox/outbox.go`) solo redacta campos con
  `@`; una respuesta al fin de datos que cite el enlace con `#token=…` pasa intacta a `last_error` y
  a los logs.
- **P3**, confirmado: `Record` inserta `user_agent` sin acotarlo y la columna tiene
  `CHECK (char_length(user_agent) <= 512)` (migración 00007; igual en `sessions`, 00005). Además, un
  User-Agent con bytes que no son UTF-8 también hace fallar el `INSERT`.
- **P4**, confirmado: `NewCommonMiddleware` (`internal/app/root.go`) pone `ClientIP` antes que
  `RequestID`, y el aviso de `ClientIP` no incluye `request_id` (la convención del código es pasarlo
  explícito con `RequestIDFrom`). `RequestID` no lee la IP (genera un UUIDv7), así que se puede
  adelantar sin romper nada.
- **DD-35**: el adaptador devuelve `ctx.Err()` y quien construye el `DeliveryError` es el
  `Dispatcher` (`classifyHandleResult`); comportamiento equivalente, texto desalineado.
- **Código extendido**: confirmado en go-mail v0.8.1 (`senderror.go`) que `EnhancedStatusCode()`
  solo se completa si el servidor anuncia `ENHANCEDSTATUSCODES`.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| Credenciales en `audit_log.data` (P1) | Rechazo (nunca redacción) con la política de DD-37: tipos admitidos cerrados, clave normalizada contra una lista por contenido y otra por igualdad, valores `Bearer`/`Basic`/`Digest`, JWT o con el formato de `securetoken`; centinelas `ErrSecretInData`, `ErrUnsupportedData` y `ErrTxRequired`; la validación corre antes de mirar `tx` | DD-37, INV-32, §10.3, §11.1, §16; `data-model.md` §2.6; T-B209, T-B210 | — |
| Token en `last_error` (P2) | En la fase `data`, sin texto del proveedor (`response text omitted`); en todas, redacción de campos con `@`, `://` o 20 o más caracteres seguidos de `[A-Za-z0-9+/=_-]` | INV-30, §9.3, §9.4, §10.3, §12.1, §12.3, §16; `data-model.md` §2.5; T-B211, T-B212, T-B213, T-B214 | **ADR-025 (nuevo, Accepted)**; nota 2026-10-01 (b) en ADR-024 |
| User-Agent largo o inválido (P3) | `httpx.NormalizeUserAgent` (UTF-8 válido, sin `NUL`, ≤ 512 runas, sin `…`) en los dos escritores: `audit.Recorder.Record` e `identity` en `CreateSession` | DD-38, INV-33, §11.1, §16; `data-model.md` §2.3, §2.6; T-B209, T-B210, T-B303, T-B304 | — |
| `bad_forwarded_for` sin `request_id` (P4) | `RequestID` pasa a ser el primer middleware de la cadena común y `ClientIP` el segundo; el aviso lleva `request_id` | DD-22, DD-32, §11.1, §12.1, §16; T-B203, T-B204, T-B219 | — |
| Texto de DD-35 (pendiente de la revisión anterior) | El adaptador devuelve `ctx.Err()` tal cual; el `Dispatcher` convierte el presupuesto vencido en `{network, unknown, "timeout"}`. Sin cambio de comportamiento | DD-35, §11.1; T-B213 | — (ADR-024 §5 ya lo decía sin nombrar el componente) |
| Código extendido sin `ENHANCEDSTATUSCODES` (observación de la revisión anterior) | Se lee del comienzo del texto en todas las fases, solo si su clase coincide con la del código básico | INV-28, §9.4; T-B213, T-B214 | ADR-025 §3 |

**Por qué ADR-025 y no una nota en ADR-024**: la regla de saneamiento y la fuente del código
extendido son texto de la decisión aceptada de ADR-024 (§2 y §3), y el cambio invierte el resultado
de un caso (`550 5.7.1` sin `ENHANCEDSTATUSCODES` deja de ser definitivo). Por la regla de
`docs/adr/README.md` y la matriz §16, va en un ADR nuevo. Como el resto de ADR-024 no cambia,
ADR-024 sigue `Accepted` con una nota que señala el reemplazo parcial. **Por qué `DD` y no
ADR para P1, P3 y P4**: P1 y P3 precisan reglas que ya estaban en `data-model.md` ("`data` sin
secretos", "`user_agent` ≤ 512") sin cambiar ninguna decisión de un ADR; P4 cambia un detalle de
DD-32 (la posición del middleware), no su decisión (una sola fuente de IP, `TRUSTED_PROXIES`).

**Invariantes**: se agregan INV-32 (credenciales en `audit_log.data`) e INV-33 (`user_agent` nunca
hace fallar una operación). Se **reescribe** INV-30: la garantía para el token pasa a ser
estructural (fase `data`) y la redacción se amplía. Se preservan INV-25 (`ClientIP` sigue siendo la
única fuente de IP; lo único que corre antes es `RequestID`, que no la lee), INV-28 (lo definitivo
sigue siendo solo la regla del destinatario; cambia de dónde sale el código extendido) e INV-15.

**Hallazgos de documentación**: (1) §11.1 mostraba `ClientIP(trusted)`; el código recibe además el
`logger` (M4 de la primera revisión del PR #8): corregido junto con P4. (2) La nota de `data` en
`data-model.md` §2.6 ("nunca contraseñas ni tokens") y el caso de T-B209 ("clave `password` o
`token`") eran exactamente lo que el código implementaba: el hueco de P1 estaba en el diseño, no
solo en el código. (3) El comentario de `Mailer.Send` en `internal/platform/mailer/smtp.go` señala
la diferencia con DD-35; con DD-35 alineado, se reemplaza por una referencia (T-B214).

Esta tanda tampoco le pide nada al frontend: no cambia el contrato.

### Séptima tanda (2026-10-02): pendientes antes de la Fase 3 — *Accepted*

Estado: las Fases 0 a 2 del backend están mergeadas en `main` (la 2 con el PR fdelillo/crm#8,
2ff34be). La rama `feat/001-backend-phase-3` existe y no tiene código. Antes de que
`backend-developer` implemente la Fase 3 quedaban tres pendientes; se verificaron contra el código
de `main`:

- **Token incrustado en texto libre** (última revisión del PR #8, hecha con Codex sobre 1a06946),
  confirmado: `isCredentialValue` (`internal/platform/audit/audit.go`) mira solo el valor entero
  (`Bearer`/`Basic`/`Digest` al comienzo, un JWT entero, exactamente 43 caracteres base64url), así
  que `{"note": "see https://…/reset-password#token=<43>"}` llega a `InsertAudit`. Hoy ninguna ruta
  escribe ese caso.
- **Texto de DD-38**: `httpx.NormalizeUserAgent` (`internal/platform/httpx/useragent.go`) recorre el
  `string` con `range`, que da un `U+FFFD` por **cada byte** inválido (`useragent_test.go` ya lo
  fija: `"a\xff\xfeb"` → `"a��b"`). DD-38, T-B209 y el comentario de §11.1 decían "cada secuencia
  inválida", que se puede leer como la semántica de `strings.ToValidUTF8` (un reemplazo por tramo).
- **Validación de contrato**: `go.mod` no tiene `libopenapi-validator` ni hay un helper en
  `internal/testsupport` (el árbol de §11 nombraba un paquete "contrato" que no existe). El único
  control es el provisorio `TestProblemCodesMatchContract`.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| Credencial incrustada en un texto de `audit_log.data` | DD-37 (4): una clave de credencial seguida de `=` o `:`, o una secuencia de exactamente 43 caracteres base64url, **en cualquier posición** de un `string`, se rechaza con `ErrSecretInData` (reusa las reglas de claves y de 43 caracteres). DD-37 (5): `data` solo con valores del catálogo armados por el servidor; el texto libre del usuario vive en su tabla de dominio; el test de cada operación verifica las claves exactas. Alternativas descartadas: aceptarlo como limitación sin cambiar la regla, la regla de 20 caracteres de ADR-025 §2 (falsos positivos en el propio catálogo) y la lista blanca en `platform/audit` | DD-37, INV-32, §10.3, §11.1, §16; `data-model.md` §2.6; T-B209, T-B210 (ajustes al comienzo de la Fase 3), T-B303, T-B304 | — |
| `U+FFFD` por byte (DD-38) | Texto alineado con el código, sin cambio de comportamiento; casos que lo caracterizan en T-B209 | DD-38, §11.1; T-B209 | — |
| Validación de las respuestas contra el contrato (hueco diferido de T-B201/T-B004) | Helper `internal/testsupport/contract` con `libopenapi-validator` (T-B311/T-B312 nuevas, antes de T-B301): toda respuesta contra su operación; el request solo si la respuesta es `2xx`; `404`/`405` globales contra `Problem`; aserciones de `format`; `depguard` limita la librería a ese paquete. T-B201 y T-B004 pasan a validar con él | §1, §8, §11, §11.1, §16; T-B004, T-B201, T-B301, T-B305, T-B309, T-B311, T-B312 | **Nota 2026-10-02 en ADR-014** (*Accepted*) |
| DD-36 sin aplicar (hallazgo) | En `main`, `compose.yaml` usa `quay.io/minio/minio:latest`, el test de S3 usa `bitnamilegacy/minio@sha256:…` y no existe `internal/testsupport/containers`: el ajuste de T-B215/T-B216 de la quinta tanda no se aplicó. Decisión del usuario: aplicarlo obligatoriamente al comienzo de la Fase 3 | `tasks.md` (Estado de la implementación, T-B216, checkpoint de la Fase 3) | — (DD-36 no cambia) |

**Por qué `DD` y no ADR**: ampliar la regla de DD-37 y agregar la convención (5) no cambia ningún
ADR. ADR-025 §2 no se toca: su regla de 20 caracteres sigue valiendo para `last_error`, y se decide
explícitamente no trasladarla a `audit_log.data` (allá se redacta; acá se rechaza, y un falso
positivo es un `500`). La validación de contrato aplica ADR-012 y ADR-014 tal como están; la nota
en ADR-014 precisa cómo (request solo en `2xx`, respuestas globales) sin cambiar la decisión.

**Invariantes**: se **amplía** INV-32 (credencial incrustada en un texto y `data` exacto del
catálogo). Se preservan INV-15 (append-only), INV-30 (`last_error` no se toca) e INV-33 (sin cambio
de comportamiento). Ninguna invariante se altera: ningún llamador de `Record` en `main` (solo
tests) escribe valores que la regla nueva rechace, y la tabla "sin falsos positivos" de T-B209 lo
fija, incluido `password_reset_request`.

**Hallazgos de documentación**: (1) §1 decía que la Fase 1 estaba "implementada en su rama": las
Fases 0 a 2 están mergeadas (corregido). (2) El árbol de §11 nombraba un paquete "contrato" en
`testsupport` que no existía: ahora es `contract`, con firmas en §11.1. (3) El checkpoint de la
Fase 2 ("`docker compose up -d` levanta MinIO con la imagen de DD-36") no se cumple en `main` (fila
de DD-36 arriba).

**Otros puntos resueltos al revisar la Fase 3**:

- El contrato no declara `413 payload_too_large` en `POST /auth/signup` ni en los demás endpoints
  que reciben JSON, aunque `DecodeJSON` responde `413` con un body de más de 64 KB (T-B201, §9.1); §8
  tampoco lo lista en la regla general ("las que reciben JSON, además `400` y `415`"). Con la
  validación de T-B311 activa, un test que mande más de 64 KB a esos endpoints fallaría por status no
  declarado. El usuario aprobó el contrato 0.4.1, que declara `413`
  (`PayloadTooLarge`) en cada operación con body JSON y lo sume a la regla general de §8 (cambio
  *patch*: no agrega valores a ningún enum).
- El formato del catálogo de plantillas no estaba fijado: T-B302 lo fija en JSON embebido leído con
  `encoding/json` (sin YAML en código de producción).

Esta tanda no agrega valores a los enums del frontend; al generar los tipos desde el contrato v0.4.1 se incorpora la respuesta `413`.

### Octava tanda (2026-10-04): revisión posterior a la Fase 5 — *Accepted*

Estado: las Fases 0 a 5 del backend están mergeadas en `main` (la 5 con el PR fdelillo/crm#11,
fa22314, revisada con Codex). Una revisión posterior de `internal/identity/token_flows.go` encontró
dos detalles, y el usuario aprobó resolverlos antes de la Fase 6. Se verificaron contra el código de `main`:

- **Tiempo del pedido de reset**, confirmado: `RequestPasswordReset` devuelve `nil` en todos los
  casos (y el handler responde `202` sin cuerpo; T-B506 lo fija en
  `internal/app/phase5_integration_test.go`). Pero con email inexistente o usuario `disabled` hace una
  lectura y vuelve, mientras que con `active` o `invited` revoca, inserta el token, encola en el outbox y
  audita antes del `COMMIT`. INV-13 habla de costo de hash, que el reset no tiene: no se viola,
  pero tampoco cubría el tiempo, y R-7 lo aceptaba sin una decisión registrada.
- **Código muerto**, confirmado: en `issueToken`, `template := purpose` seguido de
  `if purpose == "invitation" { template = "invitation" }` no cambia nada. Los tres propósitos
  coinciden con los tres valores del `CHECK` de `outbox_messages.template` (`data-model.md` §2.5).

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| Tiempo de respuesta de `POST /auth/password-reset` | Riesgo residual **aceptado** y registrado como decisión, con dos condiciones de revisión (DD-19 reemplazada; más de una instancia). Sin cambio de comportamiento ni de contrato: el comentario de `RequestPasswordReset` pasa a decir qué es uniforme y qué no. Alternativas descartadas: responder `202` y procesar fuera del request, piso de tiempo (queda como salida) y trabajo ficticio en el camino rápido | DD-39 (nueva), INV-13 (texto precisado), §10.3 (A07), R-7, §16; T-B501, T-B503, T-B506 | — |
| `template` en `issueToken` | Se quita el `if` y se usa `purpose` como plantilla. Refactor sin cambio de comportamiento: los tests de T-B501, T-B502 y T-B504 ya buscan el mensaje por plantilla para los tres propósitos | `tasks.md` (ajustes posteriores a la Fase 5) | — |

**Por qué `DD` y no ADR**: la postura de enumeración es local a 001 (DD-19, DD-20). DD-39 la
precisa para un canal sin cambiar ninguna decisión de un ADR.

**Invariantes**: se **precisa** INV-13 (el tiempo del reset queda explícitamente fuera; lo que dice
del login no cambia). Se preservan INV-16 (el email del reset se sigue encolando en la transacción
del pedido) e INV-32 (el refactor no toca la auditoría). Ninguna se altera.

**Hallazgos de documentación**: (1) "Estado de la implementación" de esta sección decía Fases 0 a 2
al 2026-10-02: actualizado. (2) R-7 afirmaba que la diferencia "es de pocos ms" sin medición. DD-39
la trata como no medida y no se apoya en ese número. (3) research R-15 no menciona el tiempo de
respuesta; lo que dice sigue siendo correcto, DD-39 lo complementa y no se edita.

Esta tanda no le pide nada al frontend: no cambia el contrato.

#### Corrección (2026-10-05): revisión del PR #12

La revisión del PR fdelillo/crm#12 encontró dos errores en la **descripción** del canal de DD-39, verificados contra el código de `fix/001-phase-5-followups`. La decisión no cambia (sigue *Accepted*, aprobada por el usuario el 2026-10-04), y no cambian el código ni el contrato. El primer punto de esta tanda ("una lectura y vuelve") queda corregido por esta nota.

| Tema | Qué estaba mal | Qué se corrigió | Dónde |
|---|---|---|---|
| Cota de muestras | DD-39 (3) y R-7 decían "como mucho 3 muestras lentas por email y por hora" (R-7, además, "5/h por IP"). Los limitadores son token buckets (`internal/platform/ratelimit`): el de email (`internal/identity/login.go`) tiene ráfaga 3 y repone 1 cada 20 min, así que en una ventana T entran 3 + ⌊T/20 min⌋ pedidos (6 en una hora, unos 72 por día). DD-9 nombraba la tasa sostenida de cada cupo como si fuera un máximo por ventana | DD-9 dice ráfaga y reposición de cada cupo (los valores de `cmd/crm/serve.go` y `login.go`, sin cambio), la cota B + ⌊T/Δ⌋ y qué rutas comparten cupo. DD-39 (3) usa la cota correcta y pasa a argumento **secundario**: el principal es (1), la redundancia con el registro. R-7 igual. §16 pide recalcular estas cotas si cambia un cupo | DD-9, DD-39, R-7, §16; `tasks.md` T-B501 |
| Caminos del pedido de reset | DD-39, R-7, esta tanda y el diagrama de §4.5 agrupaban email inexistente y usuario `disabled`. Son tres caminos: inexistente (busca el email y vuelve); `disabled` (además `tx.AsTenant` y `GetTokenFlowUser` con `FOR UPDATE`, porque `crm_auth` no puede leer `status`, §4.4); `active`/`invited` (además la escritura y el `COMMIT`). El pedido sin cupo por email vuelve antes de abrir la transacción en los tres | DD-39, R-7 y el diagrama describen los tres caminos. La justificación se mantiene: separar `disabled` de inexistente revela existencia, que el `409` del registro ya confirma para cualquier estado (DD-19, INV-20); lo nuevo sigue siendo el estado (`active`/`invited` contra `disabled` y, con una diferencia menor, `invited` contra `active`), que no da acceso a nada | DD-39, R-7, §4.5 |

**Invariantes**: ninguna cambia. INV-13 ya dejaba fuera el tiempo del reset y no afirma cotas ni caminos.

**Decisiones del usuario (2026-10-05)**: (a) el pedido de reset y su confirmación comparten **un solo** cupo por IP, igual que `confirm` y `resend` de la verificación de email. Es lo que ya hacía el código (`internal/app/phase5.go`); el plan no lo había decidido y DD-9 ahora lo registra como deliberado. (b) El contrato pasa a **v0.4.2** (*patch*): la descripción de `POST /auth/signup` decía "5 intentos por hora por IP", un máximo por hora que no es tal (entran hasta 10 en una hora); ahora dice ráfaga y reposición. No cambia ningún esquema ni enum.

**Hallazgos de documentación, no corregidos en esta nota**: (1) resuelto por la decisión (b). (2) research R-15 cita "5/h", "20/min" y "3/h"; son las tasas sostenidas y lo que concluye no cambia (DD-9 ahora lo aclara). (3) DD-19, DD-20 y §10.3 (A07) citan esas tasas nominales sin afirmar una cota: alcanza con la aclaración de DD-9.

Esta corrección no le pide nada al frontend: el contrato v0.4.2 solo cambia una descripción, y los tipos generados no cambian.

### Novena tanda (2026-10-05): locks de la empresa y del usuario en la Fase 6 — *Accepted*

Estado: las Fases 0 a 5 del backend están en `main`. La Fase 6 (T-B601 a T-B607) está en curso en `feat/001-backend-phase-6` (PR fdelillo/crm#13, borrador) y se detuvo antes del checkpoint. Codex encontró el problema y lo reprodujo en CI con PostgreSQL 18 real. Se verificó contra el código de `main`, las migraciones y la documentación de PostgreSQL 18:

- **Deadlock entre INV-10 y las Fases 4 y 5**, confirmado: INV-10, el diagrama de desactivación de §4.5 y research R-16 pedían empezar con `SELECT … FROM tenants … FOR UPDATE` y después bloquear al usuario. Los flujos ya implementados bloquean primero al usuario (`GetTokenFlowUser … FOR UPDATE` en `RequestPasswordReset`, `withToken` y `ResendEmailVerification`; `UpdatePasswordHash` en el login que rehashea) y después insertan en `user_tokens`, `sessions`, `outbox_messages` o `audit_log`. Esas tablas (y `users`) tienen FK a `tenants` (migraciones 00004 a 00007), y PostgreSQL verifica cada FK con `SELECT … FOR KEY SHARE` sobre la fila de la empresa: incompatible con `FOR UPDATE`, compatible con `FOR NO KEY UPDATE`. El test diagnóstico `TestProposedTenantLockConflictsWithPasswordReset` (confirmación de reset detenida en `Hash` con el usuario bloqueado; otra transacción toma la empresa y espera al usuario) exigía un `40P01` y lo obtuvo.
- **Login**: en `main`, `Login` lee al usuario sin lock (`GetLoginUser`) y solo lo bloquea si rehashea. Con `FOR UPDATE` en la empresa, el login sin rehash no entraba en el ciclo pero esperaba a cualquier operación de administración de su empresa (su `INSERT` en `sessions` necesita `KEY SHARE`); el login con rehash sí entraba en el ciclo.
- **Privilegios**, verificados: `FOR NO KEY UPDATE` exige lo mismo que `FOR UPDATE` (`UPDATE` sobre la tabla y las políticas de `UPDATE`) y `crm_tenant` ya lo tiene sobre `tenants` (00003). No cambia ningún privilegio.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| Modo del lock de la empresa (INV-10) | `FOR UPDATE` → `FOR NO KEY UPDATE`. Queda escrito el orden de locks de la Fase 6 (empresa → usuario → tokens), quién toma el lock y por qué ninguna baja de Administradores activos lo esquiva, y la regla para lo que sigue: nunca `FOR UPDATE` sobre `tenants`, y la Fase 7 escribe la fila antes de tocar `users`. Sin cambio de privilegios. Alternativa descartada: que login, reset y verificación tomen primero la empresa | DD-40 (nueva), INV-10, §4.5 (invitación, desactivación y reactivación), §10.3 (A01), §16; `data-model.md` §2.1, §2.2 y checklist de §6; research R-16 (nota); `tasks.md` T-B605, T-B704 | — |
| Regresión del lock | El diagnóstico que exigía `40P01` se reemplaza por casos que exigen que el pedido de reset, la confirmación y el login terminen sin `40P01` contra una operación de administración, sin esperar mientras otra transacción tiene la empresa con la query de INV-10, más una regla estática sobre las queries. Con `FOR UPDATE` fallan | `tasks.md` T-B604 | — |
| Reinvitaciones concurrentes | La fila de T-B601 pedía "dos pares de filas de auditoría". Con un invitado `operator` y reinvitaciones como `operator` y `admin` son 3 o 4 filas según el orden. Ahora: siempre dos `user.invitation_reissued`, un `user.role_changed` por cada cambio real de rol, encadenados, y el rol final es el de la última reinvitación aplicada (interpretación aprobada) | `tasks.md` T-B601 | — |
| Limpieza en T-B606 | La fila que necesita la limpieza (invitación vencida hace 40 días) se difiere a T-B901, donde existe la limpieza (decisión ya tomada) | `tasks.md` T-B606, T-B901 | — |
| Modo del lock del usuario (decisión 1) | El usuario se bloquea con `FOR NO KEY UPDATE` en lugar de `FOR UPDATE`: en la Fase 6 (`GetManagedUserForUpdate`, renombrada `LockManagedUser`) y en `GetTokenFlowUser` (Fase 5, ajuste dentro del PR de la Fase 6). Cierra el deadlock entre el cierre de sesión y la desactivación o la confirmación de reset. Regresión con el cierre detenido entre `RevokeSession` y la auditoría; la regla estática cubre también `users` | DD-40, INV-10, DD-39 y R-7 (descripción del camino `disabled`), §4.5 (reset, desactivación, reactivación), §16; `data-model.md` §2.2 y checklist de §6; research R-16 (nota); `tasks.md` T-B503, T-B604, T-B605 | — |
| Login concurrente con la desactivación (decisión 2) | Riesgo residual aceptado: la sesión puede quedar sin revocar, pero no autentica mientras el usuario no esté `active`; si se lo reactiva dentro de las 24 h, vuelve a autenticar (aceptado). Caracterizado por un test | DD-41 (nueva), INV-11 (precisada), §16; `tasks.md` T-B604 (R5) | — |

**Por qué `DD` y no ADR**: INV-10 y su lock son locales a 001 (R-16 no tiene ADR). DD-40 cambia el modo de un lock de una decisión local sin tocar ADR-003 ni ADR-005. Lo que sí les sirve a las specs siguientes (toda tabla de empresa tiene FK a `tenants`, así que nadie bloquea esa fila con `FOR UPDATE`) queda en el checklist de `data-model.md` §6, que es lo que consulta cada spec. Si una spec futura necesitara serializar algo propio con la fila de `tenants`, eso sí merece un ADR. Decisión del usuario (2026-10-05, decisión 3): queda como DD-40 y DD-41 más el checklist de `data-model.md` §6, sin ADR.

**Invariantes**: se **altera** INV-10 (modo de los locks de empresa y usuario, y orden explícito; es la decisión de esta tanda, no un efecto colateral) y se **precisa** INV-11 (cubre las sesiones que existen al desactivar; la de un login concurrente queda como riesgo aceptado, DD-41). Se preservan INV-07 (las FK no cambian), INV-14 e INV-26 (el registro inserta una fila de `tenants` nueva y no bloquea filas existentes) e INV-16.

**Decisiones del usuario (2026-10-05)** sobre los hallazgos de esta verificación:

1. **Cierre de sesión contra desactivación o confirmación de reset del mismo usuario**: se adopta el default. `Logout` actualiza su sesión (`RevokeSession`) y después audita con el usuario como actor, cuya FK toma `FOR KEY SHARE` sobre su fila. `ConfirmPasswordReset` y la desactivación bloqueaban al usuario con `FOR UPDATE` y después actualizaban sus sesiones: ciclo y `40P01` (con la confirmación, ya en `main`, con una ventana del largo del hash argon2; no se reprodujo, lo reproducen L1 y L2 de T-B604 en Red). Ahora el usuario se bloquea con `FOR NO KEY UPDATE` en la Fase 6 (`LockManagedUser`) y en `GetTokenFlowUser` (Fase 5, ajuste dentro del PR de la Fase 6), con su regresión (DD-40).
2. **Login sin rehash contra desactivación**: se acepta como riesgo residual (DD-41) y se precisa INV-11. Lo caracteriza R5 de T-B604.
3. **DD o ADR**: DD-40 y DD-41 más el checklist de `data-model.md` §6, sin ADR.

**Hallazgos de documentación**: (1) el diagrama de desactivación de §4.5 no decía con qué lock se lee el usuario: corregido (`FOR NO KEY UPDATE`). (5) La corrección de la octava tanda y el primer punto de esta tanda dicen "`GetTokenFlowUser` con `FOR UPDATE`": era cierto en ese momento y no se edita (DD-39 y R-7 ya describen el modo nuevo). (2) research R-16 evaluó el lock sin considerar las FK: nota fechada; la evaluación no se edita. (3) el comentario de `withToken` y la entrada de la Fase 5 en `tasks.md` hablan del "orden del login `throttle → user → token`": el login no bloquea tokens y bloquea al usuario solo si rehashea. El orden sigue siendo compatible (no es un bug); no se corrige porque es código y una entrada histórica. (4) el encabezado de este plan no tenía la línea de la octava revisión: agregada.

Esta tanda no le pide nada al frontend: no cambia el contrato.

#### Corrección (2026-10-06): revisión del PR #13

La revisión del PR fdelillo/crm#13 (Fase 6) encontró tres huecos de diseño y verificación y un texto desactualizado. No cambian el código de producción, el contrato ni el texto de ninguna invariante.

| Tema | Qué faltaba | Qué se corrigió | Dónde |
|---|---|---|---|
| Cupo de invitaciones | El código usa un solo limitador por IP para `POST /auth/invitations/preview` y `POST /auth/invitations/accept` (20 de ráfaga y 1 cada 3 min). DD-9 daba el valor sin decir si el cupo era compartido, a diferencia de reset y verificación | Decisión del usuario: DD-9 lo registra como deliberado, con el criterio de la decisión (a) de la octava tanda: el cupo limita un flujo, no una ruta. Costo: una aceptación normal gasta 2 pedidos y cada rechazo uno más; detrás de un NAT entran unas 10 aceptaciones seguidas y después una cada 6 min (la ráfaga se recarga entera en 1 h), más que el equipo completo de una empresa típica (S-3). Si el `429` aparece en uso legítimo, se sube la ráfaga, no se separan los cupos. Alternativa descartada: un cupo por ruta (duplica lo que una IP puede hacer contra el flujo sin beneficio para el uso legítimo). Una fila nueva de T-B606 fija el cupo compartido con un test HTTP | DD-9; `tasks.md` T-B606 |
| Lock de la empresa en `Invite` | La fila "La reinvitación toma el lock de la empresa" de T-B601 no lo verificaba: `LockManagedUser` serializa dos reinvitaciones del mismo usuario con o sin ese lock. En `Invite` el lock no protege INV-10 (invitar no cambia la cuenta de Administradores activos): serializa la decisión de crear o reemitir para un mismo email. Sin él, dos invitaciones concurrentes de un email nuevo lo ven libre, las dos insertan y la segunda choca con `users_email_key` (`409 email_taken` falso) | Fila nueva en T-B601, determinista con el mecanismo E de T-B604; la fila existente se renombra según lo que verifica; T-B605 dice que `Invite` toma el lock antes de buscar el email | `tasks.md` T-B601, T-B605 |
| Verificación de INV-11 | T-B604 pedía "tokens pendientes revocados" sin armar tokens en el caso, y que un token deje de funcionar no prueba que se revocó (el estado `disabled` ya lo rechaza) | Las filas de desactivación arman tokens pendientes, usados, ya revocados y de otro usuario, y afirman `revoked_at` sobre la fila | `tasks.md` T-B604; INV-11 (columna de tests) |
| Texto de DD-9 | Decía "Valores ajustables por configuración", pero los valores son constantes en `cmd/crm/serve.go` e `internal/identity/login.go` y `config` no tiene variables de rate limit | Decisión del usuario: se corrige el texto para que diga que son constantes; no se agrega configuración | DD-9 |

**Invariantes**: se preservan INV-10, INV-11 e INV-16; ninguna se altera. La fila nueva de T-B601 es la primera que hace fallar un `Invite` sin el lock de INV-10 o con el lock tomado después de buscar el email.

Esta corrección no le pide nada al frontend: no cambia el contrato.

### Décima tanda (2026-10-06): revisión del PR #15 (Fase 7) — *Accepted*

Estado: las Fases 0 a 6 del backend están en `main`. La Fase 7 (T-B701 a T-B706) está en `feat/001-backend-phase-7` (PR fdelillo/crm#15, HEAD `c4650c9`). La revisión encontró dos huecos de diseño (el `COMMIT` de resultado incierto y la falta de tests que protejan `LockTenant`), un texto de DD-40 que la implementación desmintió, defensas sin test y decisiones que la implementación tomó sin respaldo del plan. Se verificó contra este plan, `data-model.md`, el contrato y el código de `main`; el de la rama, según la descripción de la revisión. **Pendiente de aprobación del usuario**.

| Tema | Qué cambió | Dónde | ADR |
|---|---|---|---|
| `COMMIT` de resultado incierto al subir el logo | T-B703 pedía borrar el objeto nuevo ante cualquier fallo de la transacción. pgx devuelve error de `Commit` si el contexto se cancela o la conexión se corta esperando la respuesta, aunque PostgreSQL haya confirmado: el objeto se borraba y la fila quedaba apuntándolo (INV-17 rota). Ahora: si el error salió de la función de la transacción, `ROLLBACK` seguro y se borra; si salió del `COMMIT`, relectura con `LockTenant` en otra transacción con contexto propio, y se borra solo si la fila no lo referencia; si la relectura falla, no se borra nada. La relectura **con lock** cierra una carrera que la propuesta de la revisión (relectura sin lock) dejaba abierta: con el `COMMIT` todavía en curso, una lectura sin lock ve la clave vieja y borra el objeto que el `COMMIT` está por hacer visible | DD-42 (nueva), INV-17 (precisada), §4.5, §11.1, §12.1, §12.3, §16; `tasks.md` T-B703, T-B704 | — |
| Lock de la fila en la Fase 7 | DD-40 decía que la única query que bloquea `tenants` era la de INV-10 y que la Fase 7 tomaría el lock solo para leer la clave anterior. El `PATCH` lee, mezcla y reescribe: sin lock pierde campos (299 de 300 rondas en la revisión) y las subidas concurrentes dejan huérfanos. Ahora `LockTenant` (`FOR NO KEY UPDATE`) es la primera sentencia de `PATCH`, subir y quitar el logo, con su orden de locks; la regla R0 la admite por nombre; una fila de concurrencia determinista (mecanismo E) por operación | DD-40 (corrección; la decisión no cambia), INV-34 (nueva), `data-model.md` §2.1; `tasks.md` T-B604 (R0), T-B702, T-B703, T-B704 | — |
| Lectura del logo con el objeto ausente | `GetLogo` podía dar un `404` transitorio si un reemplazo confirmaba y borraba el objeto entre la lectura de la clave y el `Get`, y un objeto faltante no dejaba rastro. Ahora: una relectura; si la clave cambió, un reintento; si no, `ERROR` `logo_object_missing` y `404` | DD-42 (6), §12.1, §12.3; `tasks.md` T-B703 | — |
| Defensas sin test | `WithoutCancel` en la limpieza posterior al `COMMIT`; lectura del cuerpo hasta el final después de la parte `file` (sin ella, un archivo chico con un epílogo de más de `LogoMaxBodyBytes` respondía `200`) | §9.2; `tasks.md` T-B703, T-B705, T-B706 | — |
| Bucket de desarrollo | `compose.yaml` no creaba `crm-dev`: subir el logo en local daba `503`. Ahora lo crea el *healthcheck* de `minio`. Descartados: servicio `minio-init` (rompe `up --wait`) y paso manual en el README (se repite tras cada `down -v`) | §10.5.1, §12.3, §16; `tasks.md` T-B707 (nueva) | — |
| `Local` como zona horaria | `time.LoadLocation("Local")` no falla: el registro guardaba `Local` y el `PATCH` lo rechazaba, así que esa empresa no podía reenviar su propia zona. Ahora una sola validación: `""` y `Local` no son nombres IANA; el registro cae al default (DD-27) y el `PATCH` responde `422` | DD-27 (nota), DD-43, `data-model.md` §2.1; `tasks.md` T-B303 (Fase 3), T-B701, T-B702, T-B705 | — |
| Semántica de `PATCH /tenant` | `null` en `name`/`timezone` → `400` (la implementación daba `422`); texto vacío en un opcional → `NULL` (guardaba `''`, y `tax_id: ""` daba `422`); sin cambios reales → sin escritura ni auditoría (auditaba `fields: []` y avanzaba `updated_at`); quitar el logo cuando no hay, sin auditoría | DD-43 (nueva), DD-42 (4), §9.1, contrato v0.4.3, `data-model.md` §2.1, §2.6; `tasks.md` T-B702, T-B703, T-B705 | — |
| `GET /tenant/logo` con S3 caído | `503` (ratificado: §9.1 solo lo decía para la subida) | §9.1; `tasks.md` T-B705 | — |

**Nits de la revisión**: (1) largo de `name` medido antes del recorte: el plan no lo decía; se ratifica (es el `maxLength` del contrato canónico; DD-43 (2)). (2) Texto vacío en opcionales: DD-43 (2). (3) CUIT `00000000000`: el plan es claro (DD-16 valida largo y dígito verificador, no el prefijo) y la SPA usa el mismo algoritmo (T-F601); se acepta, y validar el prefijo sería un cambio de DD-16 en backend y frontend a la vez. (4) `If-None-Match` por igualdad exacta: el plan es claro (DD-23, "igual"); un `W/"…"`, una lista o `*` reciben `200` con el cuerpo, nunca un `304` equivocado, y el navegador reenvía el `ETag` tal cual; se acepta. (5) `GetLogo` devolvía `db.ErrNotFound`: el plan es claro (§11.1, `ErrLogoNotFound`); es un desvío de la implementación y se corrige. (6) Corte del cliente durante la descarga: §9.2 cubría `db.ErrCanceled`, no la copia del cuerpo; se decide `INFO` `client_canceled` y `499`.

**Invariantes**: se **precisa** INV-17 (cuándo es seguro borrar el objeto nuevo) y se **agrega** INV-34 (lock y lectura bajo lock de las escrituras de la fila de `tenants`). Se preservan INV-10 (`LockTenant` usa el mismo modo y no toca `users`), INV-21 e INV-24.

**Código de fases anteriores**: T-B303 (Fase 3: `Register` con `Local` → default) y la regla R0 de T-B604 (Fase 6: admite `LockTenant`). Nada más cambia fuera de la Fase 7.

**Por qué `DD` y no ADR**: DD-42 y DD-43 son locales a la Fase 7. Lo que sirve a otras specs (cómo escribir un archivo y su fila sin referencias rotas) queda en el checklist de `data-model.md` §6, como hizo DD-40. Si los adjuntos de 004 necesitan otra cosa (p. ej. un barrido de huérfanos), eso sí merece un ADR.

**Decisiones del usuario** (aprobadas el 2026-10-06, todas con el default propuesto): (1) regla del `COMMIT` incierto con relectura **con lock** y respuesta de éxito si confirmó (DD-42 (2)): así; (2) objeto ausente en `GetLogo`: una relectura y un reintento, y `404` con `ERROR` (no `500`): así; (3) semántica de `PATCH /tenant` y contrato v0.4.3 (DD-43): así; (4) bucket por el *healthcheck* de `minio`: así (verificado: la imagen fijada trae `/usr/bin/mc`); (5) quitar el logo cuando no hay, sin auditoría: así.

**Hallazgos de documentación**: (1) el diagrama de la subida del logo (§4.5) no mostraba el lock ni los caminos de error: corregido. (2) T-B702 era un párrafo: pasa a tabla, sin perder casos. (3) §1 dice que la Fase 3 "está por empezar" y el estado de §18 quedó en la Fase 6: desactualizados, no se corrigen en esta tanda (el estado vive en `tasks.md`).

Esta tanda no le pide nada al frontend: el contrato v0.4.3 solo cambia descripciones, y la SPA ya manda `null` y solo los campos modificados (`ui.md` §13.11).

### Undécima tanda (2026-10-07): revisión del PR #16 (Fase 8) — *Accepted*

Estado: las Fases 0 a 7 del backend están en `main`. La Fase 8 (T-B801 a T-B805) está en `feat/001-backend-phase-8` (PR fdelillo/crm#16, HEAD `ccaf265`). La revisión de código no encontró bloqueantes ni fallas de aislamiento; encontró huecos en lo que T-B801 a T-B803 exigen verificar, que dejarían pasar regresiones sin que falle ningún test. Ninguno cambia una decisión, el contrato v0.4.3, DD-22, INV-12, el mecanismo de *rate limit* ni el código de producción: cambian `tasks.md`, la columna de tests de INV-11 y el código de test. Aprobada por el usuario el 2026-10-07.

| Tema | Qué faltaba | Qué se corrigió | Dónde |
|---|---|---|---|
| Cabeceras del `404` de un id ajeno (H1) | T-B801 exigía cuerpo idéntico al de un id inexistente, pero no cabeceras: una cabecera solo en el camino del id ajeno (`ETag`, `Retry-After`, `Content-Type`) delataría que el id existe | Cuerpo y **todas** las cabeceras idénticos, comparados sobre el router de la API con el mismo contexto de request (ninguna varía legítimamente; `Date` solo si la comparación pasara por un servidor real) | `tasks.md` T-B801 |
| Lecturas del operador (H2) | Las lecturas se verificaban solo como admin de `A` | Fila nueva: toda ruta `GET` con éxito para el operador según T-B802, **derivada** de esa tabla, como operador de `A` y sin datos de `B` | `tasks.md` T-B801 |
| Sesión sin revocar de un desactivado (H4) | El fixture creaba las sesiones de los desactivados antes de `Deactivate`, que las revoca: `ResolveSession` las rechazaba por `revoked_at` y el chequeo de estado de un desactivado no se ejercitaba por HTTP (sí en el servicio, con R5 de T-B604; el de un invitado, con su cookie) | Las cookies de los desactivados se crean después de `Deactivate`, con la precondición verificada; fila nueva de T-B802. No es imposible por diseño: DD-41 acepta ese estado, e INV-11 lo cubre con el chequeo de estado en cada request | `tasks.md` fixture común y T-B802; INV-11 (columna de tests) |
| Centinelas | El helper buscaba ids, emails, nombres y datos de empresa, solo en el cuerpo y solo en algunas filas | Tokens crudos, cookies, uuid del logo sin comillas y sufijo común; cuerpo y cabeceras de toda respuesta; excepción acotada del catálogo; test del helper | `tasks.md` T-B801 |
| Router de `crm serve` | `TestServeUsesSharedAPIRouter` solo detectaba llamadas sobre un identificador llamado `api` en `serve.go` | Tres reglas verificables sobre todo `cmd/crm`, con identificadores resueltos por declaración, y cinco mutaciones | `tasks.md` T-B801 |
| Aplazamiento del worker | T-B803 decía "cada `UPDATE` corre bajo el rol de su empresa", lo que contradice ADR-024 §6 (`DeferMessage` corre como `crm_worker` y sin `tenant_id`); el observador lo trataba como error | Lista cerrada de `UPDATE` por nombre de query; `DeferMessage` exige `crm_worker` sin empresa; un aplazamiento inyectado en el *wrapper* de test lo ejercita | `tasks.md` T-B803 |
| Conteo del checkpoint | "0 accesos cruzados" se imprimía como texto fijo y solo si el test pasaba | Contador real de detecciones y de verificaciones, impreso siempre | `tasks.md` T-B801 y checkpoint |

**Invariantes**: se preservan INV-11 (solo suma un test en su columna), INV-12, INV-21 e INV-31; ninguna se altera ni cambia de texto.

**Nota para las specs siguientes (H3)**: los casos con id de T-B801 son de usuarios. Cuando la spec 002 sume rutas con id de otro recurso, cada recurso necesita su propio caso de id ajeno; queda anotado en T-B801.

**Hallazgos de documentación**: (1) la fila del worker de T-B803 no se actualizó cuando ADR-024 §6 agregó el aplazamiento como `crm_worker` (quinta tanda): corregida. (2) El comentario de `e2e.New` afirma que las cookies de los usuarios inactivos tienen una fila de sesión válida; para los desactivados era falso: lo corrige el paso 1 de la undécima revisión de `tasks.md`.

Esta tanda no le pide nada al frontend: no cambia el contrato.

### Duodécima tanda (2026-10-08): pendientes de la revisión de cierre del PR #16, antes de la Fase 9 — *Accepted*

Estado: las Fases 0 a 8 del backend están en `main` (`a06b8b8`). La revisión de cierre del PR fdelillo/crm#16 dejó pendientes que el usuario decidió llevar al paso 0 de la Fase 9: un hueco de diseño (el guard que asegura que `crm serve` sirve el router que verifica T-B801 se esquivaba de dos formas, verificadas ejecutándolas con el test en verde) y dos precisiones de T-B801. Al revisarlo apareció la interacción con la Fase 9: `/debug/vars` en `METRICS_ADDR` es un segundo servidor HTTP que el guard no contemplaba. Antes de aplicarla se cerraron, dentro de la misma tanda, tres huecos de T-B903: cómo lee `/readyz` la versión de la base, cuándo se calculan las métricas que leen la base y qué mide el inventario de roles. Verificado contra este plan, `data-model.md`, `tasks.md`, el código de `main` y el de goose v3.28. Aprobada por el usuario el 2026-10-08.

| Tema | Qué faltaba | Qué se decide | Dónde |
|---|---|---|---|
| Guard: el valor `RootDeps` | La regla (1) seguía al router hasta la clave `API`, no al literal: `deps := app.RootDeps{…}` y `deps.API.(interface{ Get(…) }).Get(…)` antes de `NewRootHandler` agregaban una ruta sin que el test fallara | El literal va directamente como argumento de `NewRootHandler` y `cmd/crm` no declara valores de tipo `RootDeps`: nadie conserva una referencia al router | `tasks.md` T-B801, regla (1) |
| Guard: otro servidor | La regla (3) solo miraba asignaciones `x.Handler = …`: `_ = srv` y `app.Serve(ctx, &http.Server{Handler: otro}, …)` servían otro handler | `cmd/crm` no importa `net/http` (ni subpaquetes), `expvar` ni chi; ningún literal `http.Server` ni selección del campo `Handler`; el resultado de `NewServer` llega a `app.Serve` con la regla de un solo uso | T-B801, reglas (2) y (3) |
| Resolución de identificadores | El guard usaba `ast.Object` (deprecado; excepción de lint SA1019) | `go/types` con el importer `"source"` de la librería estándar; si el chequeo de tipos falla, el test falla. Respaldo si es lento o no resuelve cgo: importer `"gc"` con `go list -export` | T-B801 |
| Servidor de métricas | §12.1 decía "solo en `METRICS_ADDR`" sin decir quién arma el servidor; armarlo en `cmd/crm` chocaba con la regla (2) | `app.NewMetricsServer(cfg)`: `ServeMux` propio con solo `GET /debug/vars`, sin cadena común ni rutas de API, ops o SPA; `NewServer` rechaza un handler nil. Regla (4) del guard: dos `app.Serve`, cada una con el listener de su dirección | §11.1, §12.1; `tasks.md` T-B801 regla (4), T-B903, T-B904, T-B908 |
| Centinelas cortos | `ARS`/`USD` aparecían dentro de tokens base64url de `Set-Cookie` (alrededor de 1 de cada 3 200 corridas): falso acceso cruzado | Menos de 8 bytes → palabra completa, con delimitadores fuera de `[A-Za-z0-9_-]`; sufijo del fixture de 8 bytes o más | `tasks.md` T-B801 |
| Conteo | 18 240 verificaciones, más del 95 % búsquedas de texto: un total alto no prueba que se haya verificado algún estado | `sentinel_checks` y `state_checks` por separado; el test falla si alguno es 0 | `tasks.md` T-B801 y checkpoint de la Fase 8 |
| Versión de esquema en `/readyz` | §12.2 pedía comparar bajo `crm_auth` la versión de la base, pero `public.goose_db_version` no tenía privilegios de runtime (`data-model.md` y `TestMigrations_VersionTableInPublic` lo fijan) | `SELECT (version_id)` y `USAGE` de `public` solo para `crm_auth` (migración `00009`); `db.SchemaVersion` = `max(version_id)`, como goose; esperada = mayor versión embebida (`migrations.ExpectedVersion`); 1 s en total; `503` con `reason` en el log; un `42501` → `503` con el log de INV-19 | §11.1, §12.2, §12.3, INV-19 (precisada); `data-model.md` convenciones, §3.4, §3.5, §6; `tasks.md` T-B903, T-B904 |
| Métricas que leen la base | No se decía si se calculaban en cada scrape | Muestreo cada 60 s como `crm_worker` por dos `PeriodicTask` (`outbox.Stats`, `tenant.RoleInventory`); `/debug/vars` nunca consulta la base; `-1` sin dato | §4.4, §11.1, §12.1; `tasks.md` T-B903, T-B904 |
| Inventario de roles | `tenant_roles_total` era la cantidad de empresas: la diferencia que promete §12.4 no se veía | `tenant_roles_missing` (empresas sin rol; mayor que 0 = alerta) y `tenants_total`; `tenant_roles_total` pasa a contar los roles `crm_t_*` del clúster | §4.4, §12.1, §12.3, §12.4; `tasks.md` T-B903 |

**Por qué el servidor de métricas en `internal/app`**: es el composition root (§11) y ya arma el otro servidor; así `cmd/crm` sigue sin tocar `net/http` y el guard queda en cuatro reglas verificables. Alternativas descartadas: (a) armarlo en `serve.go` con `http.NewServeMux` y un literal `http.Server`: obliga a reabrir las reglas (2) y (3) justo donde estaban los esquives; (b) servir `/debug/vars` en el mux raíz filtrando por IP o por cabecera: contradice §12.1 (solo la interfaz interna) y dependería de `TRUSTED_PROXIES` (DD-32); (c) `Handler: nil` (`http.DefaultServeMux`): además de `/debug/vars` (que registra el `init` de `expvar`), expondría cualquier ruta que registre un import, p. ej. `net/http/pprof`. Trade-off aceptado: `NewServer` rechaza un handler nil (cambio mínimo en código ya mergeado), y el servidor de métricas se apaga con la misma señal sin esperar al worker (no hay métricas durante el último tramo del apagado, de 25 s como máximo; los logs del worker sí).

**Por qué prohibir el import de `net/http` en lugar de listar funciones**: una lista se esquiva con la próxima función que nadie listó (`ListenAndServe`, `Serve`, `DefaultServeMux`, un tipo propio con `ServeHTTP`). Ningún archivo de `cmd/crm` lo necesita hoy ni en la Fase 9: tampoco `crm tenants reprovision-roles` (T-B907), que no tiene HTTP.

**Por qué un privilegio de columna y no una función `SECURITY DEFINER`**: la función (primera propuesta de esta tanda) contradice INV-08 (las únicas `SECURITY DEFINER` viven en `provisioning`; lo fija `TestCatalog_SecurityDefinerFunctions`). Ponerla en `provisioning` obligaría a darle a `crm_provisioner`, el rol con `CREATEROLE`, lectura de la tabla de goose, y a `crm_auth` `USAGE` de ese esquema. Descartadas también: leer como `crm_owner` (el runtime no tiene esa credencial, ADR-004), quitar el chequeo de versión (se pierde la señal de un binario desplegado contra una base sin migrar) y una tabla espejo que cada migración actualice (depende de que nadie se olvide; duplica a goose). El privilegio cubre una columna de una tabla para un rol, sin código que corra con otros privilegios. Trade-off: un `42501` en `/readyz` no responde `500` (su contrato solo tiene `200` y `503`), así que INV-19 se precisa para ese endpoint y conserva el log. Consecuencia operativa, con "distinta" y no "menor": después de `crm migrate up`, la instancia vieja responde `503`; el orden recomendado es desplegar primero (la instancia nueva queda no lista) y migrar después (§12.3).

**Por qué agregar `tenant_roles_missing` en lugar de corregir §12.4**: una empresa sin rol recibe `500` en todos sus requests, y la métrica es la única señal antes de que lo reporte un usuario; cuesta una consulta por minuto. `tenant_roles_total` como cuenta real del catálogo es además lo que importa para R-2 (costo de `CREATE ROLE` con muchos roles) y deja ver roles sobrantes (S-6).

**Invariantes**: se preservan INV-05 (`version_id` no es una columna de negocio y queda declarada en `data-model.md` §3.4), INV-08 (ninguna función `SECURITY DEFINER` nueva), INV-12, INV-21 e INV-22; DD-22 y ADR-002 no cambian (el mux raíz y chi siguen iguales; `/debug/vars` no está en ninguno de los dos). Se **precisa** INV-19: `/readyz` responde `503` ante un `42501`, con el mismo log.

**Código de fases anteriores**: `app.NewServer` (rechaza un handler nil), `TestServeUsesSharedAPIRouter`, el helper y el contador de T-B801, y el snapshot de privilegios de T-B109 (ampliado al esquema `public`). Nada más cambia fuera de la Fase 9.

**Hallazgos de documentación**: (1) la entrada de la Fase 8 en "Estado de la implementación" de `tasks.md` y el `nolint` del guard dicen que la spec "permite expresamente" `go/ast`; la spec solo pedía identificadores "resueltos por su declaración". Lo corrige la entrada de la duodécima revisión (con `go/types` el `nolint` desaparece). (2) La undécima revisión no agregó su línea al encabezado de `tasks.md`: se agrega junto con la de esta tanda. (3) §4.4 atribuía `tenant_roles_total` a `SELECT id FROM app.tenants`: corregido.

Esta tanda no le pide nada al frontend: no cambia el contrato.

### Decimotercera tanda (2026-10-08): T-B905, medición del registro y pendientes del PR #17 — *Accepted*, aprobada por el usuario el 2026-10-08

Estado: las Fases 0 a 8 del backend están en `main`. La Fase 9 (`feat/001-backend-phase-9`, PR fdelillo/crm#17, borrador, HEAD `da0a416`) se detuvo en T-B905: la transacción de registro con 10 simultáneos dio 672,8 ms de p95 contra < 250 ms, con 0 `503` (con 50: 730,2 ms y 0 `503`). El resto de §13 se cumple con margen. En paralelo, la revisión de código del PR #17 dejó tres pendientes de diseño. El detalle, la verificación contra el código y las alternativas están en [`revision-13-t-b905.md`](revision-13-t-b905.md).

| Tema | Qué pasaba | Qué se decide | Dónde |
|---|---|---|---|
| Qué medía el target de T-B905 | La medición empieza después del `BEGIN` y del `SET ROLE crm_signup` y termina en el `COMMIT`: incluye la espera por el lock de `crm_tenant`, no la del pool. Con P = 8, lo medido es ≈ 8 × la retención, con 10 o con 50 (por eso dan casi igual), y con 10 muestras el p95 es el máximo. El registro HTTP sin contención (236 ms) sugiere un costo fuera de esa medición: hipótesis H-1, reconstruir las membresías de `crm_app` después de cada registro (research R-04c) | El target mezclaba la causa (la retención) con el efecto (la espera, que depende de P y de la ráfaga). Error de la tercera tanda. La corrida 1 queda como dato y no decide | T-B905 (nota) |
| Target | < 250 ms con 10 simultáneos | Retención sin contención con 10.000 roles: p95 < 140 ms, que sale de (P − 1) × retención ≤ `lock_timeout` / 2 con P = 8. Ráfaga de 10: 0 `503` en 5 repeticiones | §13, DD-33 R-b |
| Tamaño del pool | Sin fijar: default de pgxpool, el mayor entre 4 y la cantidad de CPU | DD-33 R-e: `pool_max_conns` explícito en producción (8) | DD-33, §12.3, §16 |
| Datos que faltaban | Retención aislada, desglose por sentencia, curva con N, primer uso después de un registro, espera en el pool y `GET /me` durante una ráfaga | T-B910: tracer de pgx en el bench, dos corridas, sin cambios de producción ni de diseño | `tasks.md` T-B910 |
| Fase 9 | Bloqueada por T-B905 | Se cierra con T-B910 reportada, cualquiera sea el veredicto. Cumplir §13 es condición para salir a producción | `tasks.md`, Fase 9 y checkpoint |
| API exportada de la Fase 9 (revisión del PR #17) | `app.PeriodicTasks`, `app.LogServerVersion`, `app.ShutdownTimeout`, `identity.NewCleanup`, `outbox.NewStats`, `tenant.NewRoleInventory`, `tenant.ReprovisionLockKey` y la firma de `Service.Reprovision` no estaban en §11.1 | Se documentan tal como están, con dos rasgos aceptados: los constructores de `Stats` y `RoleInventory` publican su instancia, y `Reprovision` exige que el runner implemente `db.SessionLocker` | §11.1, §16 |
| Guard de T-B801 con valores de función | `mk := app.NewMetricsServer; mk(cfg)` y `serve := app.Serve; serve(…)` daban 0 violaciones | Regla (5): esas cinco funciones solo se usan como llamada directa (todo uso en `Info.Uses` es el `Fun` de un `CallExpr`) | `tasks.md` T-B801 |
| Test de `runServe` | Sobrevivían dos mutaciones: quitar la espera del worker y quitar `stopServers()` después de cada `app.Serve` | Costura `env.listen` en `cmd/crm`. La regla (4) exige que los listeners salgan de ahí y que en producción valga `(&net.ListenConfig{}).Listen`. Tarea nueva T-B911 | `tasks.md` T-B801, T-B911; §16 |

**Reglas de decisión de T-B910** (fijadas antes de medir):

| Resultado | Decisión |
|---|---|
| T-1, T-2 y T-3 se cumplen en las dos corridas, y D-c y D-d no se disparan | Se mantiene ADR-005 con DD-33 (R-a a R-e) y DD-33 registra los números. T-B910 se repite con 20.000 roles antes de que `tenants_total` llegue a 5.000. Si se disparó D-b, se le propone al usuario un semáforo de registros en el proceso (O-4) |
| T-1 o T-3 no se cumplen | Se aplica la cláusula de ADR-005 ("Recomendación", punto 2): un ADR *Proposed* que lo reemplaza, con la alternativa B recomendada y el *pool* de roles pre-creados como alternativa. Decide el usuario y se abre una fase nueva. 001 no sale a producción hasta implementarla |
| T-1 se cumple y T-2 no; se disparan D-c o D-d; o una corrida cumple y la otra no | Volver al arquitecto con los datos |

**Por qué no se elige ahora entre mantener el diseño, el *pool* de roles o B**: con los datos de la corrida 1 no se puede saber si la retención es de ~85 ms y cumple con margen, o si es mayor y crece con N. Cambiar de modelo ahora sería decidir por un artefacto de la medición; mantenerlo, afirmar algo que nadie midió. T-B910 cuesta una corrida del arnés que ya existe; cualquiera de los cambios cuesta una fase.

**Por qué 140 ms no es mover el arco**: es más estricto que leer el target anterior como retención (250 ms), sale del `lock_timeout` (DD-33 R-a) y de P, y queda fijado antes de medir la retención.

**Invariantes**: se preservan INV-02, INV-03, INV-14, INV-22, INV-26 (suma T-B910 a su columna) e INV-27. DD-33 reformula R-b y suma R-e, sin código. ADR-005 no cambia de decisión: se le agrega la nota (c).

**Código de fases anteriores**: la parte A no toca código de producción. La parte B cambia `cmd/crm` (`env.listen`, que usa `runServe`) y el guard de T-B801 (Fase 8), en la rama de la Fase 9.

**Hallazgos de documentación**: (1) el "Estado de la implementación" de esta sección seguía en 2026-10-05; actualizado. (2) T-B905 le ponía el target a la cota superior de la retención medida con concurrencia. (3) §13 hacía una cuenta que depende del tamaño del pool sin fijarlo. (4) §16 no tenía fila para la API exportada nueva ni para el arranque de `crm serve`; agregadas.

Esta tanda no le pide nada al frontend: no cambia el contrato.

### Decimocuarta tanda (2026-10-08): resultado de T-B910 y techo de ADR-005 — *Accepted*, aprobada por el usuario el 2026-10-08

Estado: la Fase 9 está completa en `feat/001-backend-phase-9` (PR fdelillo/crm#17, HEAD `371b6b1`). T-B910 cumplió T-1, T-2, T-3 y `set_role_retry_total` = 0 en las dos corridas, sin disparar D-a a D-d. Se aplica la primera regla de decisión de la decimotercera tanda: se mantiene ADR-005 con DD-33. El detalle, la verificación de la curva y las alternativas están en [`revision-14-t-b910.md`](revision-14-t-b910.md).

| Tema | Qué se midió | Qué se decide | Dónde |
|---|---|---|---|
| Resultado | Con 10.000 roles: retención p95 de 133,6 y 96,3 ms (< 140); 0 `503` con 10 y con 50; T-3 con margen | ADR-005 se mantiene; la condición de salida a producción está cumplida | DD-33, §13, R-15, nota (d) en ADR-005 |
| H-1 | La retención crece linealmente: 7,4–9,2 ms de p50 por cada 1.000 roles. Cuatro operaciones de cada registro son lineales (dos `GRANT` y dos `SET ROLE`); el primer `SET ROLE` de cada conexión después de un registro cuesta 28–33 ms de p95 | Confirmada en el comportamiento, con una ampliación (los `GRANT` también son lineales). No verificada en el código de PostgreSQL | R-2, research R-04c y supuestos 15 y 16 |
| Techo | Con P = 8, T-1 deja de cumplirse alrededor de 10.500 roles (rango 10.500–15.000); con P = 16, en 3.600–6.600. Los `503` en ráfagas recién aparecen hacia 25.000–32.000 | DD-33 R-f | DD-33, §12.4 |
| Disparador | "Antes de 5.000, T-B910 con 20.000 roles" tiene un resultado previsible (~180–240 ms), no da plazo para implementar, ignora P y mide en un hardware que no es el de producción | Dos disparadores sobre `tenant_roles_total`, como fracciones del techo: 50 % (hoy 5.000) → ADR sucesor; 75 % (hoy 8.000) → sucesor en producción o ADR del usuario. Se recalculan con la pendiente de la clase de instancia de producción (P-1) y con cada cambio de P | §12.3, §12.4, §14.1 S-3, §14.2 P-1, §16 |

**Reemplaza** la segunda oración de la primera regla de decisión de la decimotercera tanda ("T-B910 se repite con 20.000 roles antes de que `tenants_total` llegue a 5.000"). El texto de esa tanda no se edita.

**Por qué no se adelanta el reemplazo de ADR-005**: el techo está a ~10× de la escala supuesta (S-3), y la incertidumbre más grande (la CPU de la instancia de producción) todavía no se puede medir. Escribir ahora el ADR sucesor sería decidir con datos de un hardware que no es el de producción; implementarlo, revertir la decisión del usuario por un problema que los datos ubican lejos.

**Invariantes**: se preservan todas (INV-14, INV-26 e INV-27 no cambian). DD-33 suma R-f, sin código. ADR-005 no cambia de decisión: nota (d).

**Código**: ninguno de producción.

**Parte B: revisión de código del PR fdelillo/crm#17 (HEAD `371b6b1`)** — *Accepted*, aprobada por el usuario el 2026-10-08:

| Tema | Qué pasaba | Qué se decide | Dónde |
|---|---|---|---|
| Regla (4) del guard | `isEnvListen` y el chequeo de literales reconocen `env.listen` por el nombre del tipo receptor. Compilan y pasan: campo promovido (j), tipo definido (k), conversión desde un literal anónimo (l), `new` con una expresión (m), asignación sin conversión desde un struct anónimo (n) y conversión de puntero (o) | El campo se reconoce por su objeto (`*types.Var` del `Underlying()` de `env`). Sin conversiones de `env`. Ningún otro tipo, con nombre o anónimo, con su mismo subyacente (`types.Identical`). Argumento de `new` como tipo | `tasks.md` T-B801 |
| `unsafe`, `reflect` y cgo | Con aritmética de punteros, memoria de C o `reflect` más `unsafe`, el campo se reescribe sin que el guard lo vea | Regla (6): `cmd/crm` no los importa. Alcance del guard: accidentes y refactors plausibles, no código hecho para esquivarlo, que cubre la revisión de código | `tasks.md` T-B801 |
| Edición del desarrollador en T-B903 (`8ca9dfb`) | Reescribió texto de diseño: la mutación `Handler: nil` y la de delegar en `http.DefaultServeMux` | Contenido correcto: se ratifica con texto exacto, también en la fila 3 del paso 0. El desarrollador no edita texto de diseño: lo reporta | `tasks.md` T-B903, paso 0 |
| Estado de la Fase 9 | "Checkpoint aprobado", escrito antes de la revisión | "Checkpoint completo en `<SHA>`". La aprobación es el merge del PR | `tasks.md`, entrada de la Fase 9 |
| Hallazgos de implementación | Lectura única de `pg_stat_activity` en T-B911; tracer sin el conjunto completo de etiquetas | T-B911 no cambia. El autocontrol de T-B910 exige las 14 etiquetas (no cambia los resultados: n = 100 en cada una) | `tasks.md` T-B910 |

La parte B solo cambia código de test (el guard y el tracer), en el PR #17 y antes del merge. Se preservan INV-22 y DD-22.

**Hallazgos de documentación**: (1) S-3 ponía el umbral para revisar DD-33 en "decenas de miles de empresas"; corregido. (2) §12.4 y §16 usaban `tenants_total` como variable del crecimiento, pero el costo depende de `tenant_roles_total`. (3) El "Estado de la implementación" de esta sección decía que la Fase 9 seguía detenida en T-B905; actualizado. (4) En `tasks.md`, el título "Estado de la implementación (2026-10-05)" tenía la fecha vieja; actualizado.

Esta tanda no le pide nada al frontend: no cambia el contrato.

### Decimoquinta tanda (2026-10-10): pendientes no bloqueantes de la revisión final del PR #17 — *Accepted* (aprobada por el usuario el 2026-10-10)

Estado: las Fases 0 a 9 del backend están en `main` (PR fdelillo/crm#17, `b945373`). La revisión final de código de ese PR dejó pendientes no bloqueantes que el usuario decidió cerrar en un PR chico, solo de tests y texto. Verificado contra `cmd/crm/serve_router_test.go` (`checkRouterComposition`), `cmd/crm/serve_router_revision14_test.go`, `cmd/crm/main.go` (`env`, `run`), `cmd/crm/serve.go`, `cmd/crm/phase9_serve_integration_test.go` (`TestPhase9RunServe`), `internal/testsupport/phase9bench/tracer_test.go` (`sampleIntervals`) y `tracer_integrity_test.go`, y contra la entrada de la Fase 9 de `tasks.md`.

| Tema | Qué pasaba | Qué se decide | Dónde |
|---|---|---|---|
| Guard: genéricos (regla (4)) | Las cláusulas de la decimocuarta tanda comparan tipos concretos. Un parámetro restringido a `env` (`func D[T env]`) admite el literal posicional `T{…, otro}` (r) y la conversión `T(x)` desde un `struct` que solo difiere de `env` en una etiqueta (s). Un alias genérico `type shape[F any] = struct{ …; listen F }` no es idéntico a `env`, pero su instanciación sí, y se asigna sin conversión (t). `tasks.md` afirmaba que no existía otro tipo "desde el cual asignarle un valor" | Los archivos no-test de `cmd/crm` no declaran parámetros de tipo (funciones, tipos ni alias genéricos). Instanciar genéricos de otros paquetes sigue permitido. Mutaciones (r), (s) y (t). Se corrige la frase de la regla (4), y `revision-14-t-b910.md` §B-1 recibe una nota | `tasks.md` T-B801, regla (4); `revision-14-t-b910.md` §B-1; §16 |
| Sonda de T-B911 | Las cuatro filas esperan `count = 0` en `pg_stat_activity` después de que `runServe` vuelve, pero nada prueba que la sonda vea alguna vez una conexión del proceso: si el `application_name` no llegara al servidor, pasaría en vacío | Control positivo: `count ≥ 1` antes del disparador, observado con reintentos hasta un plazo, después de un `GET /readyz` → `200` en el arranque | `tasks.md` T-B911 |
| Autocontrol del tracer de T-B910 | El código ya rechaza una muestra rechazada sin `rollback` y un error distinto de `db.ErrUnavailable`, pero ningún caso sintético lo fija | Casos sintéticos: rechazada sin `rollback`, con `commit` en lugar de `rollback`, con tres errores distintos de `503`, y el error envuelto aceptado | `tasks.md` T-B910 |
| Textos | `revision-14-t-b910.md` §B-5, y la fila 4 de la entrada de la decimocuarta parte B en `tasks.md`, justificaban el arreglo de la sonda con los 500 ms del SMTP, que son otra verificación. El paréntesis de la Fase 9 en `tasks.md` perdió la fecha | Se separan las dos verificaciones (marcado como corrección). Se restituye la fecha y se registra el merge | `revision-14-t-b910.md` §B-5; `tasks.md` |

**Por qué prohibir los parámetros de tipo:**

- **La propuesta del revisor no alcanza.** Revisar las restricciones con `types.IdenticalIgnoreTags` (recorrer `info.Defs` y tomar `TypeParam.Constraint()`; unas 25 líneas) cierra (r) y (s), pero no (t). El parámetro del alias es `F any`, su restricción no menciona `env`, y la instanciación se asigna sin conversión. Además, depende de recorrer el conjunto de tipos de cada restricción (uniones, interfaces embebidas, restricciones con nombre), un razonamiento que nadie va a volver a verificar. Es el mismo argumento con el que la regla (6) prohíbe `reflect`.
- **Restringir solo una parte enumera formas.** Restringir solo los parámetros con términos de tipo (`(*types.Interface).IsMethodSet()`) y prohibir los tipos y alias genéricos permitiría un `must[T any]` en `cmd/crm`. Pero son dos cláusulas que enumeran formas, y "una lista se esquiva con la próxima forma que nadie listó" (decimocuarta tanda, B-1).
- **Aceptar el riesgo era posible, pero no conviene.** Ninguna de las tres formas es plausible en un refactor de buena fe, así que el criterio del modelo de amenaza ("un escape nuevo recibe una regla si puede aparecer en código plausible") permitía dejarlo. Se descarta por tres razones:
  - cerrarlo cuesta unas 5 líneas y tres mutaciones;
  - `cmd/crm` hoy no declara ningún genérico, tampoco en los tests;
  - así la regla (4) puede afirmar sin salvedades que no hay otro tipo desde el cual darle un valor a `env`.

  Además, la prohibición cubre sin otra revisión lo que una versión futura de Go habilite para los parámetros de tipo. Por ejemplo, seleccionar un campo común a su conjunto de tipos (propuesta golang/go#48522), que hoy no está permitido.
- **Por qué dentro de la regla (4) y no como una (7).** Solo la regla (4) compara formas de tipos. Las reglas (1), (3) y (5) siguen objetos y llamadas que un parámetro de tipo no reproduce: el literal de `RootDeps` tiene que ser directamente el argumento de `NewRootHandler`, y las funciones protegidas solo se usan como llamada directa.
- **Trade-off aceptado.** Un helper genérico no puede vivir en `cmd/crm`: va a un paquete de `internal/` o se escribe sin genéricos. Fuera de `cmd/crm`, un genérico no alcanza a `env`, porque su campo `listen` no es exportado, y dos `struct` con campos no exportados de paquetes distintos nunca son idénticos.

**Por qué el control positivo va antes del disparador:** después de que `runServe` vuelve, `count = 0` es el resultado correcto, así que una primera lectura en 0 no distingue "se cerró" de "nunca se vio". Antes del disparador, el proceso tiene conexiones por construcción: el `GET /readyz` toma una del pool de runtime, y en las filas con SMTP el worker tiene una transacción abierta.

**Invariantes**: se preservan todas. INV-22 y DD-22 no cambian: el guard queda más estricto sin cambiar lo que garantiza. Ninguna firma de §11.1 cambia.

**Código**: ninguno de producción. Cambia código de test: el guard de T-B801, `TestPhase9RunServe` (T-B911) y el test sintético del tracer (T-B910, build tag `bench`).

**Hallazgos de documentación**: (1) la frase de la regla (4) de T-B801 era falsa con genéricos. (2) §B-5 de `revision-14-t-b910.md` y la fila 4 de la entrada de la decimocuarta parte B mezclaban la sonda de `pg_stat_activity` con los 500 ms del SMTP. (3) El paréntesis de la Fase 9 en `tasks.md` perdió la fecha y no registraba el merge. (4) El "Estado de la implementación" de este plan y el de `tasks.md` no registraban el merge de la Fase 9; actualizados.

**Lo que aprobó el usuario (2026-10-10; las cinco con el default):**

| # | Pregunta | Decisión |
|---|---|---|
| 1 | ¿Se cierra el escape por genéricos prohibiendo declarar parámetros de tipo en los no-test de `cmd/crm` (regla (4)), con las mutaciones (r) a (t)? Las alternativas eran la propuesta del revisor (deja abierta (t)) o aceptar el riesgo corrigiendo solo la frase | Sí, prohibir |
| 2 | ¿Control positivo de la sonda de T-B911 (`count ≥ 1` antes del disparador) con `GET /readyz` → `200` en el arranque? | Sí |
| 3 | ¿Casos sintéticos del tracer: sin `rollback`, `commit` en lugar de `rollback`, tres errores distintos de `503` y el error envuelto aceptado? | Sí |
| 4 | ¿Se corrigen con una marca visible §B-5 de `revision-14-t-b910.md` y la fila 4 de la entrada de la decimocuarta parte B, y §B-1 recibe una nota en lugar de reescribirse? | Sí |
| 5 | ¿Un PR solo de tests y texto, en una rama nueva desde `main` (`test/001-phase-9-followups`)? | Sí |

Esta tanda no le pide nada al frontend: no cambia el contrato.

### Decimosexta tanda (2026-10-12): auditoría de seguridad de `b945373` — *Accepted* (aprobada por el usuario el 2026-10-12)

Estado: las Fases 0 a 9 están en `main` (`b945373`), y la decimoquinta tanda se implementa en `test/001-phase-9-followups`. Una auditoría de seguridad de solo lectura de fuente (skill `security-audit`, perfil standard) dejó 0 vulnerabilidades confirmadas, 6 candidatos sin validar, 1 rechazado y 1 unidad bloqueada (CVE de dependencias, sin red). Verifiqué los seis traces contra el código y los seis son correctos. La validación dinámica que la auditoría no pudo hacer pasa a ser el Red de la Fase 10, en CI. El detalle, con las alternativas y la verificación línea por línea, está en [`revision-16-auditoria.md`](revision-16-auditoria.md).

| Candidato | Qué pasaba | Qué se decide | Dónde |
|---|---|---|---|
| Actor fuera del lock | La administración de usuarios autoriza con el rol leído antes del handler. Un admin bajado o desactivado con un request retenido se vuelve a ascender, se reactiva o invita a otro admin. `TestRoleChangesAndLastAdmin` afirmaba ese comportamiento | Relectura de la sesión y del actor después del lock de la empresa (**arreglo**) | DD-44, INV-35; §4.5, §9.3, §10.1, §10.3, §12.1, §12.3, §16; T-B1001, T-B1002 |
| Argon2 dentro de la transacción | El login (y la aceptación y el reset) espera el semáforo del hasher con una conexión tomada. Con P = 8 y H = 4, una ráfaga de logins deja sin pool a todas las empresas | Cupo del hasher antes de la conexión: `Hasher.Acquire` y `Slot` (**arreglo**) | DD-45, INV-36; §4.5, §10.1, §10.3, §11.1, §16; nota en ADR-007; T-B1003, T-B1004 |
| Registro con un email ajeno | *Squatting* y pre-secuestro: el registro reclama el email global sin probar que es propio, y el reset le da al dueño una empresa con un admin del atacante | **Decisión del usuario (2026-10-12): B**: invitar exige email verificado, el reset verifica, cupo por usuario del reenvío y aviso en el email | DD-46, INV-37, enmiendas a DD-4, DD-13 y P-2; R-23; contrato v0.5.0; `data-model.md` §2.2; spec (clarificación); T-B1009, T-B1010 |
| Invitación que reserva un email | Invitar (y desactivar) el email de un tercero le impide registrarse. DD-1 decía que desactivar lo liberaba | **Decisión del usuario (2026-10-12): A**: riesgo aceptado, DD-1 corregida, runbook y disparador | DD-47, nota en DD-1, R-20, §12.3 |
| Invitaciones sin límite | Cada invitación encola un mensaje sin límite, el outbox drena ≈5/s en orden global y el remitente sirve para correo masivo | Cupos por empresa y por IP en invitar y reactivar (**arreglo**; valores aprobados por el usuario el 2026-10-12: los propuestos) | DD-48, DD-9, R-22; contrato (`429`); §12.3; T-B1005, T-B1006 |
| Roles por registros sin verificar | 125 registros por día por clave de IP; los roles son permanentes y acercan el techo de DD-33 R-f en días | **Decisión del usuario (2026-10-12): B**: cupo global de registros y alerta de ritmo | DD-49, R-21; contrato (descripción); §12.1, §12.3, §12.4, P-1; T-B1007, T-B1008 |

**Por qué el lock de la empresa y no otro.** Toda baja de rol o de estado ya lo toma (INV-10). Leer después de tomarlo ordena la autoridad del actor respecto de cualquier baja: es el punto de linealización. Leer antes solo achica la ventana (`revision-16-auditoria.md` §1.3).

**Por qué cambiar `password.Hasher` y no agregar un semáforo en `identity`.** El recurso es uno solo. Con el orden cupo del hasher → conexión → locks de filas (el mismo razonamiento de DD-40), nadie espera un recurso teniendo el otro, y el invariante se enuncia sin excepciones (§2.3 y §2.4 del documento de la revisión).

**Ningún ADR aceptado se contradice.** ADR-013 ya prevé reglas más finas que un permiso en el servicio (DD-44, DD-46). ADR-007 recibe una nota fechada: es una consecuencia, no un cambio de decisión.

**Invariantes**: se agregan INV-35, INV-36 e INV-37 (esta última, solo con DD-46). Se preservan INV-10 (la relectura no agrega locks), INV-11 (ahora también vale para los requests en curso), INV-12 (la relectura va antes de buscar el recurso), INV-13 (mismo costo de hash en todos los caminos) y DD-7 (el límite de 5 sigue siendo exacto).

**Código de fases anteriores**: `identity` (Fases 4 a 6), `platform/password` y `platform/ratelimit` (Fase 2), `tenant/http.go` (Fase 3) e `internal/app` (Fases 6 y 8). Cambian tests existentes: `TestRoleChangesAndLastAdmin` (afirmaba el hueco), `usersFixture` (pasa a usar una sesión real), los hashers instrumentados de T-B503 y T-B604 (interceptan el `Slot`) y, con DD-46, los fixtures que invitan.

**Hallazgos de documentación**: (1) DD-1 decía que desactivar un invitado libera su email; el contrato y el código dicen que no. (2) DD-9 ubicaba los cupos en `cmd/crm/serve.go`; viven en `internal/app/api.go`. (3) §8 citaba el contrato v0.4.0; estaba en v0.4.3. (4) ADR-007 no registraba el acoplamiento del semáforo con el pool.

**Lo que aprobó el usuario (2026-10-12; las ocho con el default):**

| # | Pregunta | Alternativas (costo) | Decisión |
|---|---|---|---|
| 1 | ¿Se revalidan la sesión y el actor bajo el lock de la empresa en invitar, cambiar rol, desactivar y reactivar (DD-44), cambiando el test que afirmaba el hueco? | Bloquear también al actor (sin ganancia); revalidar solo el usuario (deja pasar desactivar y reactivar durante el request); aceptar | Sí |
| 2 | ¿Se reserva el cupo del hasher antes de abrir la transacción (DD-45), sumando `Acquire` y `Slot` a `password.Hasher`? | Semáforo en `identity`; login en dos fases (rompe la exactitud de DD-7); pool separado (cambia DD-33 R-e); aceptar | Sí |
| 3 | Registro con un email ajeno: ¿A aceptar, B invitar exige email verificado (contrato v0.5.0, clarificación en la spec), C B más verificar con la sesión del dueño, o D registro en dos pasos? | A: sin costo, pre-secuestro posible. B: costo chico. C: costo medio y fricción al verificar. D: costo alto, revierte P-2 y cambia SC-001 | B |
| 4 | Invitación que reserva un email ajeno: ¿A aceptar con DD-1 corregida, B liberar el email al desactivar a un invitado que nunca aceptó, o C separar identidad y membresía? | A: solo texto. B: reabre DD-40 y P-3 y cambia el contrato. C: la spec de varias empresas por usuario | A |
| 5 | Cupos de invitación: ¿por empresa 10 + 1 cada 6 min y por IP 20 + 1 cada 3 min? | Solo por empresa; valores más altos; prioridad en el outbox (diferida, R-22) | Sí |
| 6 | Registros sin verificar: ¿A solo alerta, B cupo global de 30 + 1 por minuto con alerta, C B más clave /56, D dos pasos o E purga? | B: 12 claves sostenidas bloquean los registros mientras dure el ataque, a cambio de acotar el crecimiento a ≈1.470 por día | B |
| 7 | ¿Contrato v0.5.0 (con 3 = B) o v0.4.4 (sin 3 = B)? | — | v0.5.0 |
| 8 | ¿Fase 10 en una rama nueva desde `main` después del merge de la decimoquinta, con DD-46 como último paso? | — | Sí |

**Lo que le pide al frontend** (lo decide el `frontend-architect`; detalle en `revision-16-auditoria.md` §9): un mensaje para `email_not_verified` (T-F101 deja de compilar hasta tenerlo), el aviso con "Reenviar verificación" en la pantalla de invitar, y el `429` con `Retry-After` en invitar, reenviar invitación y reactivar. Contrato **v0.5.0**.

**Enmienda H-16 (2026-10-13, *Accepted*: decisión del usuario).** En la revisión 4 de `ui.md` (§27.2), el `frontend-architect` señaló que el reenvío de la verificación es autenticado. Por eso el `202` sin enviar de DD-46 (3) no protege ninguna enumeración y obliga a la UI a un texto genérico (DD-F30). El usuario lo sumó a la Fase 10 como enmienda de esta tanda, sin abrir otra. Sin cupo por usuario, la ruta responde `429 rate_limited` con `Retry-After`. El cupo pasa a ser un middleware (`MiddlewareBy` con `userKey`) que corre después del cupo por IP y de `Authenticate`. El cupo por IP de DD-9 no cambia y manda si se agotan los dos. No cambia ninguna invariante (INV-13 es del reset, que es público). El contrato sigue en **v0.5.0**: el `429` ya estaba declarado y v0.5.0 no está publicada. Toca DD-46, DD-9 (nota), §2, §8, §9.1 (que además decía "por email": corregido), §11.1 y §16; en `tasks.md`, T-B1009 (V8a a V8i), T-B1010 y la prueba independiente de la Fase 10; en el contrato, la descripción y el historial. Le pide al frontend retirar DD-F30 y mostrar la espera exacta (detalle en `revision-16-auditoria.md` §3.7).

### Decimoséptima tanda (2026-10-14): vulnerabilidades conocidas en dependencias Go — *Accepted* (aprobada por el usuario el 2026-10-14)

Estado: el backend de 001 está completo en `main` (`c7692bd`). La auditoría de `b945373` dejó una unidad bloqueada: el estado de CVE de `go.sum` y `tools.sum` no se evaluó porque no tenía red. El usuario decidió cerrarla antes del frontend, en un PR aparte, como recomendaba `revision-16-auditoria.md` §7. La decisión es estructural y vale para todas las specs, así que va en **ADR-026**. Acá queda el resumen.

| Tema | Decisión (ADR-026) |
|---|---|
| Herramienta | govulncheck v1.9.0 en `tools.mod`, corrido con `make vuln` |
| Alcance | Modo source sobre `./...`, nivel símbolo, sin `-test` ni tags. Fuera: el código de test, las herramientas (informadas una vez) y npm (T-F009) |
| Política | Bloqueante en PR y en `main`, más una corrida diaria sobre `main`; el aviso es el email de la corrida fallida; fuera de `make check` |
| Hallazgos | Se arreglan en un PR propio desde `main`, o en el mismo PR si los introdujo ese PR. Sin corrección: dejar de llamar al símbolo, reemplazar la dependencia o aceptar el riesgo (registro con vencimiento de 30 días como máximo) |
| Workflow | `vulncheck.yml`, `contents: read`, los mismos SHAs que `ci.yml`, sin caché |

**Invariantes**: no cambia ninguna de §5. ADR-026 agrega I-1 a I-4, propias del escaneo.

**Código**: nada de producción. Cambian `Makefile`, `tools.mod`/`tools.sum`, el workflow nuevo y el README, en la Fase 11 de `tasks.md` (T-B1101).

**Cambios en este plan**: §1, §10.3 (A06), §12.3, §15 (R-24), §16.

**Hallazgo de documentación**: la tabla "Comandos de validación" de `tasks.md` decía `go vet ./...`, pero el Makefile corre `go vet -tags=integration ./...`. Se corrige.

**Decisiones del usuario (2026-10-14, todas con su default)**:

| # | Pregunta | Alternativas | Decisión |
|---|---|---|---|
| 1 | ¿govulncheck v1.9.0 en `tools.mod`, aunque sube el `x/tools` de golangci-lint a v0.52.0? | `go run …@v1.9.0` (aislado, con la versión en el Makefile); la action oficial (`@latest`) | Sí, en `tools.mod` |
| 2 | ¿Alcance `./...`, modo source, nivel símbolo, sin tests? | Con `-test` y tags; modo binario; `-scan module` | Sí |
| 3 | ¿Bloqueante en PR y en `main`, más una corrida diaria, con aviso por email de la corrida fallida y fuera de `make check`? | (a) solo en PRs; (b) no bloqueante en PR; issue automático | Sí |
| 4 | ¿Un hallazgo ajeno al PR se arregla primero en un PR propio, y un riesgo aceptado exige registro con vencimiento de 30 días como máximo? | Arreglarlo en el PR que se puso rojo; aceptar sin vencimiento | Sí |
| 5 | ¿Fase 11 (T-B1101) en `chore/001-vulnerability-scan` desde `main`? | Sumarlo a la Fase 10, que ya está cerrada | Sí; el diseño va en la misma rama, antes de la implementación |

Esta tanda no cambia el contrato. Al frontend solo le pide coordinar T-F009, que define el escaneo de npm.

### Decimoctava tanda (2026-10-16): nivel de log del `503` de la SPA (H-17) y error de `runServe` (PR #31) — *Accepted* (aprobada por el usuario el 2026-10-16, `ui.md` P-F15)

Estado: el backend de 001 está completo en `main`. La enmienda de F0 del frontend (PR #30) trae H-17, T-F011 y P-F15, con una DD-50 propuesta por el `frontend-architect`. La revisé contra `internal/app/root.go`, `internal/platform/httpx/middleware.go`, `web/handler.go`, `cmd/crm/serve.go` (y el guard de T-B801) y `gzhttp/compress.go` en la versión fijada (v1.19.2). Al arreglar el test inestable del PR #31, el `backend-developer` observó además que `runServe` no siempre devuelve los dos errores cuando fallan los dos servidores.

| Tema | Qué pasaba | Qué se decide | Dónde |
|---|---|---|---|
| `503` de la SPA sin compilar (H-17) | `web.NewHandler` no puede llamar a `httpx.SetLogLevel` (`depguard`), y `Logging` escribe un `ERROR` por cada pedido del navegador en el modo "Solo backend" (§10.5.1). El stub anterior usaba `WARN` | `WARN` para el `503` de la SPA en todos los entornos (P-F15). Mecanismo: `httpx.WithStatusLogLevel`, aplicada por `spaUnlessAPI` solo a la rama de la SPA; `Logging` decide con el estado final que ya registra. Variante de la propuesta A: mismo lugar y mismo efecto, sin un segundo envoltorio del `ResponseWriter` | DD-50; §11.1, §16; §12.3 en el PR de T-F011; `tasks.md` T-F011 y coordinación; `ui.md` §21 y P-F15 |
| Error de `runServe` con dos fallas (PR #31) | Si un servidor falla mientras el otro cancela `serverCtx`, `http.Server.Serve` ve el apagado, devuelve `ErrServerClosed` y `app.Serve` lo traduce a `nil`: el `errors.Join` del bind de `METRICS_ADDR` (y el `serveErr` de `runServe`) no incluye ese error. El test lo afirmaba y fallaba de vez en cuando | Se acepta: `runServe` garantiza el error que disparó el apagado, no el de los dos. El PR #31 ya cambió el test | `tasks.md` T-B911 |
| Coordinación T-F009 ↔ ADR-026 | La fila seguía abierta | La resuelve ADR-027 (aprobado por el usuario el 2026-10-16, `ui.md` P-F13); la implementa T-F010 | `tasks.md`, coordinación con el frontend |

**Por qué no el decorador de la propuesta (A).** El decorador funciona: `spaUnlessAPI` está fuera de `gzhttp`, `gzhttp` escribe el estado demorado en su `Close` antes de volver, y con `Unwrap` el `http.ResponseController` sigue andando. Pero agrega en `app` un segundo `statusWriter` debajo del de `Logging`, y `gzhttp` no usa `Unwrap`: su `Flush` hace una *type assertion* directa de `http.Flusher` sobre el writer de abajo. Un decorador con solo `Unwrap` corta el `Flush` en silencio, y la fila de T-F011 que lo probaba usa una SPA sin `gzhttp`, así que no lo vería. Para evitarlo habría que copiar en `app` los métodos de `statusWriter`. `Logging` ya tiene el estado final: basta con decirle qué nivel usar para qué estado.

**Por qué `WARN` también fuera del modo local.** En producción, un binario sin `make web-build` deja la app inutilizable, y ninguna alerta de §12.3 depende del nivel `ERROR`. Lo siguen delatando `http_requests_total{status="503"}` y la línea con `route=spa`. Distinguir el modo exige pasárselo a `NewRootHandler` o a `RootDeps` (cambia §11.1 y todos los tests que arman el mux raíz) para un nivel que nadie consume.

**Por qué no se garantizan los dos errores.** El que se pierde es el de un servidor que falla cuando el otro ya disparó el apagado: el operador ve la causa primera (o el bind) y la acción no cambia. Garantizarlo exigiría envolver el listener en `app.Serve` y distinguir un error real del `Accept` de los que provoca el propio `Shutdown` al cerrar el listener, con costo de diseño y de test y sin ganancia operativa.

**Runbook (se aplica en el PR de T-F011, no antes).** La fila "La app muestra 'La interfaz no está compilada'" de §12.3 pasa a: señal, `503` de la SPA, log `WARN` con `route=spa` y `status=503` (DD-50) y `http_requests_total{status="503"}`; qué mirar, "El binario se compiló sin `make web-build` (ADR-019). En el modo 'Solo backend' (§10.5.1), o al abrir `:8443` en el modo 'Vite + API', es lo esperado; en cualquier otro entorno, recompilar con `make build`".

**Invariantes**: no cambia ninguna de §5. INV-22 se preserva: la regla va en la rama de la SPA, después del desvío de `/api%2F…` a la API, y T-F011 lo prueba. DD-12 no cambia (mismos campos, solo el nivel). Las reglas (1) a (6) de T-B801 no cambian: `cmd/crm` no se toca.

**Código**: T-F011 cambia `internal/platform/httpx/middleware.go` (función nueva y precedencia en `Logging`) e `internal/app/root.go`. Nada en `web`, `cmd/crm` ni `.golangci.yml`. El tema de `runServe` no cambia código de producción.

**Hallazgos de documentación**: (1) el título de §18 decía "a 2026-10-12" y el índice de ADR del encabezado no listaba ADR-027; se corrigen. (2) La nota de la revisión del PR #17 en `tasks.md` dice que el bind de métricas conserva "ambos errores con errors.Join": el código no lo garantiza. Queda como registro de esa revisión; la garantía real está en T-B911.

**Pregunta para el usuario** (`ui.md` P-F15), cerrada:

| # | Pregunta | Alternativas (costo) | Respuesta |
|---|---|---|---|
| P-F15 | ¿El `503` "La interfaz no está compilada" se loguea `WARN` en vez de `ERROR`, en todos los entornos (DD-50)? | `WARN` solo en modo local (cambia §11.1 y los tests del mux raíz); dejar `ERROR` (el modo "Solo backend" sigue llenando el log) | **Sí, `WARN` siempre** (el usuario, 2026-10-16) |

Con P-F15 aprobada, DD-50 queda *Accepted* y T-F011 se puede implementar. Esta tanda no cambia el contrato.

### Decimonovena tanda (2026-10-16): `tenant_id` y `user_id` en la línea de request (revisión del PR #34) — *Accepted* (P-6 aprobada por el usuario el 2026-10-16)

Estado: el backend de 001 está completo en `main` (`d0f0e4f`). La revisión del PR #34 encontró que DD-12 y §12.1 piden `tenant_id` y `user_id` en la línea de cada request, pero `httpx.Logging` escribe `request_id`, `method`, `route`, `status`, `event`, `ip` y `duration_ms`. Ya era así antes del #34: la fila "Log de request" de T-B203 lista `request_id`, `route`, `status`, `duration_ms` e `ip`, T-B204 solo nombra la `ip` y el `499`, y ninguna tarea pidió los otros dos. Lo verifiqué contra `internal/platform/httpx/middleware.go`, `internal/identity/middleware.go` (`Authenticate`), `internal/authz/authz.go`, `internal/platform/ratelimit/ratelimit.go`, `internal/app/root.go` y los logs de los servicios.

Dónde están hoy `tenant_id` y `user_id`:

| Señal | `tenant_id` | `user_id` | Qué cubre |
|---|---|---|---|
| `audit_log` (con `request_id` e `ip`) | Sí | El actor | Las escrituras auditadas (FR-008); no las lecturas ni los rechazos |
| `security_event=actor_revalidation_failed` (DD-44) | Sí | Sí | Solo ese rechazo |
| Eventos del login | Si se conoce | No (`email_hmac`) | Login |
| `set_role_retry` (DD-34), `logo_*` (DD-42), reprovisión | Sí | No | Esos eventos |
| Worker del outbox | Sí | No | Envíos, fuera de un request |
| Línea de request | No | No | — |

Sin esos campos en la línea, nada dice quién hizo una lectura (`GET /me`, `GET /users`, `GET /tenant`, el logo) ni de qué empresa o usuario son los `403`, `429` y `5xx` de las rutas autenticadas. `ratelimit.MiddlewareBy` responde el `429` sin loguear nada.

| Tema | Qué pasaba | Qué se decide | Dónde |
|---|---|---|---|
| Línea de request sin `tenant_id` ni `user_id` | DD-12 y §12.1 los piden; el código no los escribe y ningún test los pide | **Alternativa (a)**: `httpx.SetLogPrincipal(r, tenantID, userID)` anota los dos ids en el estado que `Logging` comparte con la cadena, como `SetRoute` y `SetLogLevel`. La llama **solo** `identity.Authenticate`, después de que `ResolveSession` devuelve el `Principal` y antes de `next`. `Logging` escribe las dos claves solo si se anotaron; si no, no aparecen (nunca vacías ni `uuid.Nil`) | DD-12 (enmienda), INV-38, §11.1, §12.1, §14.2 (P-6), §16; `tasks.md` T-B912 |
| `security_event=rate_limited` | §12.1 lo lista, pero ningún código lo emite y ninguna tarea lo pidió | Se corrige §12.1 sin código: un `429` se ve en la línea de request (`status=429`, `route`, `ip` y, con T-B912, los ids si la ruta es autenticada) y en `http_requests_total{status="429"}`. Un evento propio repetiría esa línea | §12.1 |

**Qué lleva la línea con T-B912.**
- Con la sesión resuelta por `Authenticate`, los dos ids, termine como termine el request: `200`, `403` de `RequirePermission`, `401` o `403` de la revalidación de DD-44 (los ids son los de la sesión que lo intentó, como en su evento), `429` de DD-46 (3) o DD-48, `5xx`, `panic` o `499`.
- Sin cookie, con una cookie inexistente, vencida o revocada (el `401` de `Authenticate`), o si falla la base al resolverla, ninguno de los dos.
- En las rutas públicas (`/auth/signup`, `/auth/login`, `/auth/logout`, reset y su confirmación, confirmación del email, vista previa y aceptación de invitaciones), en ops, en la SPA y en el `403` de CSRF, ninguno de los dos, aunque el request traiga una cookie válida, porque no pasan por `Authenticate`. El reenvío de la verificación sí pasa, y los lleva. Login, registro y aceptación crean una sesión, pero ese request no se autenticó con ella: la empresa y el usuario quedan en su auditoría, con el mismo `request_id`.

**Por qué (a) y no corregir DD-12 (b).**
1. DD-12 está aprobado con esos campos; lo que falla es el código. Con (b) se cambiaría una decisión aceptada para justificar un hueco de la implementación.
2. El runbook los usa. La fila de los `429` de `POST /users/invitations` o `…/reactivate` dice "logs con `route` y `tenant_id`": hoy el operador no puede saber qué empresa agotó el cupo de DD-48 sin consultar la auditoría como DBA, y esa consulta solo ve las invitaciones que pasaron, no los `429`. La fila de DD-44 dice "si se repite para el mismo `user_id` después de su baja, revisar si su sesión estaba comprometida": sin `user_id` en la línea, no hay forma de ver qué más hizo esa sesión, porque las lecturas no se auditan.
3. La auditoría cubre las escrituras. Ante una sesión robada, la pregunta "qué leyó" solo la contesta el log (A09, §10.3).
4. Es barato: una función exportada en `httpx`, una llamada en `identity` y dos UUID por línea autenticada. `depguard` no cambia: `identity` ya importa `httpx`, y `httpx` recibe dos `uuid.UUID`, porque no puede importar `authz` (`authz` importa `httpx`).

**Por qué solo desde `Authenticate`.** Es el único lugar que arma un `Principal`: `authz.WithPrincipal` no tiene otro llamador. Si los ids salieran de `Logging` o de un middleware común que leyera la cookie, una ruta pública con cookie (por ejemplo, el pedido de reset) quedaría ligada a una cuenta en el log, y se sumaría una consulta a la base por request. Con la llamada en `Authenticate`, las rutas públicas quedan fuera por construcción, y T-B912 lo prueba.

**Privacidad.** `tenant_id` identifica una empresa, no a una persona. `user_id` es un seudónimo: con la base se llega a la persona, así que es un dato personal, y la línea pasa a ser un registro de actividad por usuario (ruta, hora, IP). Se acepta por tres razones: los logs ya tienen la `ip` en cada línea y el `user_id` en los eventos de DD-44; no se suman el email, el nombre, el rol, el `SessionID` ni la cookie (la firma recibe solo los dos ids, así que el `SessionID` no puede llegar por esta vía); y es lo que DD-12 aprobó. Falta, aunque no es de esta tanda, una retención de logs definida: no la encontré en el plan, así que se suma a P-1 como paso al elegir el hosting.

**Alternativas descartadas.**
- **(b) Corregir DD-12** para que diga lo que hace el código, con la auditoría como fuente de empresa y usuario: sin código, pero hay que reescribir la fila de los `429` para que el operador consulte la base, y sigue sin ver lecturas y rechazos.
- **(c1) Solo `tenant_id`**: no suma datos personales, y alcanza para la fila de los `429` y para ubicar una empresa con problemas (latencia, `500` de una sola empresa). Se pierde la investigación de una sesión comprometida.
- **(c2) Otra línea desde `Authenticate`** ("sesión resuelta", con `request_id` y los ids): no toca `Logging`, pero duplica las líneas de los requests autenticados y obliga a unir por `request_id` en cada consulta.
- **(c3) Un `slog.Handler` que lea el `Principal` del contexto** y lo sume a toda línea: no sirve para la línea de request, porque `Logging` la escribe con su propio contexto, anterior a `Authenticate`. Además, `httpx` no puede importar `authz`, y `tenant_id` saldría dos veces en los eventos que ya lo tienen.
- **(c4) Pasarle el `Principal` entero a `httpx`**: no compila sin invertir la dependencia con `authz`, y llevaría el `SessionID` y el rol a la plataforma, con lo que loguearlos quedaría a un cambio de distancia.

**Invariantes**: se agrega INV-38. Las demás de §5 no cambian. INV-25 y DD-32: la `ip` sigue saliendo de `httpx.ClientIP`, y nada nuevo lee cabeceras ni `RemoteAddr`. DD-50: la precedencia del nivel no cambia, y los ids no dependen del nivel. INV-13 y DD-39: las rutas públicas no cambian, ni su respuesta ni su línea. Secretos: la cookie, el token y el `SessionID` siguen fuera del log (§10.3, A09).

**Código**: T-B912 cambia `internal/platform/httpx/middleware.go` (`SetLogPrincipal` y las claves en `Logging`) e `internal/identity/middleware.go` (la llamada en `Authenticate`). No se tocan `authz`, `ratelimit`, la cadena común (T-B204), `RootDeps`, `cmd/crm` ni `.golangci.yml`. No cambia el contrato.

**Runbook**: no cambia. Con T-B912, la fila de los `429` de invitaciones pasa a ser cierta.

**Cambios en este plan**: DD-12 (enmienda), §5 (INV-38), §11.1, §12.1 (log por request y evento de seguridad), §14.2 (P-1 y P-6), §16, §18.

**Hallazgos de documentación**: (1) DD-12 y §12.1 pedían `tenant_id` y `user_id`, pero T-B203 nunca los pidió y el código no los escribe; ya pasaba en `main` antes del PR #34. (2) §12.1 listaba `security_event=rate_limited`, que nada emite; se corrige. (3) DD-12 no nombraba `method` ni `event`, y §12.1 no nombraba `event`; se agregan. (4) El comentario de `httpx.Logging` dice "request_id, method, route, status and duration_ms": le faltan `ip` y `event`. Lo corrige T-B912. (5) El encabezado de `tasks.md` no tenía la línea de la decimoctava revisión; se agrega.

**Pregunta para el usuario**, cerrada:

| # | Pregunta | Alternativas (costo) | Respuesta |
|---|---|---|---|
| P-6 | ¿La línea de request de los requests autenticados lleva `tenant_id` y `user_id` (DD-12, T-B912)? | (c1) solo `tenant_id` (sin actividad por usuario en los logs; se pierde la fila de DD-44 del runbook); (b) corregir DD-12 sin código (el operador va a la auditoría como DBA, y lecturas y rechazos quedan sin rastro) | **Los dos (a)** (el usuario, 2026-10-16); T-B912 en `chore/001-logging-followups` |

Con P-6 aprobada, la enmienda de DD-12, INV-38 y T-B912 quedan *Accepted*. Esta tanda no cambia el contrato ni le pide nada al frontend.
