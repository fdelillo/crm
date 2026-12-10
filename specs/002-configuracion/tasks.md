# Tasks: Configuración por empresa

**Spec**: [`spec.md`](spec.md) · **Plan**: [`plan.md`](plan.md) · **Modelo**: [`data-model.md`](data-model.md)
· **Contrato**: [`contracts/openapi.yaml`](contracts/openapi.yaml)
**Estado**: Aprobado (2026-10-23), junto con la spec (P-1 a P-10 con las opciones recomendadas) y el
plan.

---

## Backend

Autor: `backend-architect`. Implementa: `backend-developer`, **una fase por invocación**, en modo
completo (`.claude/dev-mode`).

### Integración con 004 aprobada (2026-12-09)

Cambio pendiente, separado del cierre histórico de 002: StageUsage para retirar/cambiar tipo, aprobado por 004 P-2 A y ADR-034 Accepted. Se ejecuta en **004 fase 2, T-004-B203 [T] y B204**, sin reabrir ni marcar completas tareas nuevas de 002. Red: uso actual incluso archivado 409, histórico solo permite retiro, nombre/color/orden permitidos, carrera alta/movimiento/retiro bajo mismo mutex; error del proveedor revierte todo. Green: guarda en misma tx con LockTenantSettings NO KEY UPDATE, EXISTS propio de project, sin traslado masivo ni parámetro nuevo. Refactor: preservar regla pipeline, error invalid_state y frontera entre módulos. Checkpoint make check, Redocly y code-reviewer de esa fase.

### Estado de la implementación (2026-11-20)

Fases 1, 2 y F0 implementadas. **Fase 8: T-002-B801 y T-002-B802 implementadas (2026-11-20), con lo que la
sección Backend de 002 queda completa**: el escenario "herrería" (`TestConfigureACompanyOfAnotherIndustryThroughTheAPI`)
registra una empresa con la plantilla `generic`, la configura solo con la API (nombres, etapas, categorías,
catálogo y condiciones, con valores exactos en cada `GET`) y comprueba que un Operador invitado lee los seis
`GET` (`200`) y recibe `403` en una escritura de cada recurso sin que cambie el estado; el código de producción
no cambió. `pendingOperations` se eliminó del test de rutas y la documentación viva (glosario, modelo de dominio
y atlas de diagramas) quedó al día. Checkpoint de la Fase 8 cumplido el 2026-11-20: `make check` en verde
(`reprovision` se reintentó solo por un timeout de arranque del contenedor de PostgreSQL) y el validador del
atlas (`docs/diagramas/validar.py`) sin incidencias. Fase 7: T-002-B701 a T-002-B704 implementadas (servicio y endpoints de
nombres y condiciones); checkpoint de la Fase 7 cumplido el 2026-11-19: `make check` en verde y la prueba
independiente con `curl` (servidor local con TLS, empresa "Genérico"): `PUT /settings/labels` con Proyecto
→ "Obra"/"Obras" femenino (`200`), `GET /settings/labels` como Operador invitado lo devuelve (`200`), y
`PUT /settings/quote-defaults` con 30 días y condiciones `"   "` guarda `terms: null` (`200`, igual en la
lectura del Operador). Además: el mismo `PUT` de nombres repetido no audita, sin `customer` →
`422 customer required`, un campo desconocido → `400`, `validity_days: "30"` → `400`, `validity_days: 400`
→ `422 invalid_value`, `terms: null` → `200`, los dos `PUT` como Operador → `403`, y auditoría
`settings.labels_updated {entities: [project]}`, `settings.quote_defaults_updated {fields: [validity_days]}`
y `{fields: [terms]}` por cada cambio de condiciones.
Fase 6: T-002-B601 a T-002-B604 implementadas (servicio y endpoints del
catálogo); checkpoint de la Fase 6 cumplido el 2026-11-18: `make check` en verde y la prueba independiente
con `curl` (servidor local con TLS, empresa "Genérico"): "Portón corredizo" creado (`201`, unidad `unit`,
`reference_price` `{"amount_cents":450000,"currency":"USD"}` como entero JSON), solo el precio cambiado a
480000 (`200`; nombre, unidad y `created_at` iguales en la lectura siguiente), archivado (`200`), ausente de
`GET /catalog-items` y presente con `archived: true` con `include_archived=true`; `amount_cents: 1.5` →
`400 malformed_request`. Además: 2^53 → `422 reference_price.amount_cents invalid_value`, precio sin importe
→ `422 required`, precio 0 → `201` con 0, `other` sin etiqueta → `422 unit_label required`,
`{"name": null}` → `400`, `{"reference_price": null}` → `200` sin precio, `include_archived=maybe` → `400`,
y auditoría `catalog_item.created {unit}`, `catalog_item.updated {fields: [reference_price]}`,
`catalog_item.archived`. Fase 5: T-002-B501 a T-002-B504 implementadas (servicio y endpoints de
categorías); checkpoint de la Fase 5 cumplido el 2026-11-18: `make check` en verde y la prueba independiente
con `curl` (servidor local con TLS, empresa "Genérico"): "Cobros de clientes" renombrada a "Cobranzas"
(sigue siendo de sistema, `customer_receipts`), `409 invalid_state` al archivarla, "Combustible" de egreso
creada (`201`) y archivada (`200`), ausente de `GET /categories` y presente con `archived: true` en
`GET /categories?include_archived=true`; además `400 malformed_request` con `type=foo` e
`include_archived=maybe`, `409 name_taken` con "cobranzas" de ingreso y auditoría `category.renamed`,
`category.created {type: expense}`, `category.archived`, `category.restored`, sin filas por los intentos
rechazados. Fase 4: T-002-B401 a T-002-B404 implementadas (servicio y endpoints de
etapas); checkpoint de la Fase 4 cumplido el 2026-11-18: `make check` en verde y la prueba independiente
con `curl` (servidor local con TLS, empresa "Genérico"): mover "En curso" a 1, crear "Instalación" en la
posición 4, antes de "Finalizado", `409 invalid_state` al eliminar "Finalizado" y, como Operador
invitado, `GET /stages` con el orden En curso, Presupuesto, Aprobado, Instalación, Finalizado, Perdido
y `403` al intentar crear. **Seguimiento de la Fase 4**: T-002-B405 y T-002-B406 implementadas
(plan DD-19, la fila de configuración que falta como error propio del servicio; hallazgo P3 de la revisión de
Codex del PR #64, decisión del usuario del 2026-11-18); checkpoint cumplido el 2026-11-18: `make check`
en verde y la prueba independiente con `curl` (servidor local con TLS; sin la fila de una empresa de
prueba, `POST /stages`, `DELETE` de una etapa existente y `DELETE` de un id inexistente dan
`500 internal`, con 3 líneas `ERROR` `settings_row_missing`, una por request, y `GET /stages` da
`200`; después se restauró la fila). Fase 3: T-002-B301 a T-002-B307 implementadas; la compuerta del
sembrado (T-002-B307), medida de nuevo con el *harness* corregido, **pasó en una corrida y falló en
la otra, y el usuario la aceptó el 2026-11-17** (abajo): la Fase 3 queda cerrada y la Fase 4 puede
avanzar. Supuestos
verificados al implementar: S-4 (`$ref` entre archivos en libopenapi, T-002-B203) y S-3 (sqlc con
arrays, T-002-B305, con `ROWS FROM`).

**Medición vigente de T-002-B307 (2026-11-17): una corrida pasa y la otra falla.** M-7 con el
*harness* corregido en la revisión de Codex del PR #62 (`adea360`): 10.000 empresas, 5 registros sin
medir por camino para calentarlos (quedan dados de alta, así que la medición empieza con 10.010 roles)
y 100 registros secuenciales en 50 parejas de `TemplateSeeder` real (plantilla `aluminum_carpentry`) y
`NoopSeeder`, con el orden alternado dentro de la pareja. Entorno de
T-B910: `postgres@sha256:5a5a84b19854a9ffaa54082c166ff4ec27473a361e496e5ea167f298f2da9722`, servidor
18.6, go1.27.4, darwin/amd64, 8 CPU, 8.322.793.472 bytes de memoria de Docker, un contenedor nuevo por
corrida (`317febeb7335` y `8fab38d2e998`). Valores en ms (p50 / p95; p95 por rango más cercano, el
tercer valor más alto de 50):

| | Corrida 1 | Corrida 2 | Condición |
|---|---|---|---|
| `seed` (real) | 4,54 / **7,34** | 4,20 / **6,68** | (1) p95 ≤ 10: cumple en ambas |
| `hold` (real) | 99,54 / 145,98 | 93,58 / 126,93 | |
| `hold` (noop) | 91,62 / 130,29 | 89,29 / 126,36 | |
| `hold` p95 real − noop | **+15,70** | **+0,58** | (2) ≤ 10: falla en la 1, cumple en la 2 |
| `hold` p95 real | **145,98** | **126,93** | (3) < 140: falla en la 1, cumple en la 2 |

Por la regla escrita, la corrida 1 falla por (2) y (3) y la corrida 2 pasa. Desglose de la corrida 1
desde su traza (p95): el intervalo `seed` (del inicio de la primera sentencia del sembrado al fin de la
última, con los huecos entre ellas) da 7,34 ms, y la suma de las duraciones SQL, 7,28; el `commit` dura lo mismo en
los dos grupos (0,90 y 0,99 ms); la diferencia está en `ProvisionTenantRole`, el `GRANT` que corre
antes de sembrar (96,76 ms en el grupo real contra 82,99 en noop), y la retención del grupo real sin
contar el sembrado ya da 140,68 ms. El p95 de la corrida 1 lo fijan pocos valores (los tres más altos
del grupo real son 268,9, 162,2 y 146,0 ms; el cuarto, 130,6). Lo que este diseño no permite
descartar: que el sembrado de un registro anterior (más escritura en la base) haya hecho más lento el
`GRANT` siguiente. En la corrida 2, `ProvisionTenantRole` da 79,82 y 81,83 ms.

Evidencia: `m7.json` y `log.txt` de cada corrida en
[`evidencia/t-002-b307/`](evidencia/t-002-b307/) (en los logs, las rutas locales se reemplazaron por `<dir>` y `~`); las trazas completas (`trace-*.csv`, 8 MB cada una)
quedaron fuera del repo, en la máquina del usuario. Se corre con
`PERFBENCH_ARTIFACT_DIR=<dir> go test -v -tags=bench -run '^TestSeedingCostGate$' -timeout 40m ./internal/testsupport/perfbench/`.

**Decisión del usuario (2026-11-17): la compuerta se acepta** (opción (b) de T-002-B307). DD-3 queda
como está: el sembrado sigue dentro de la transacción de registro y no se aplica la salida de R-c.
Motivo: la corrida 2 cumple las tres condiciones; el costo propio del sembrado cumple la condición (1)
en las dos corridas (p95 de 7,34 y 6,68 ms); y la falla de la corrida 1 se explica por la variación del
`GRANT` previo al sembrado en pocos registros, no por las sentencias del sembrado ni por el `commit`.
Riesgo aceptado: el efecto indirecto del sembrado sobre el `GRANT` siguiente, que esta medición no
separa. Alcance: la decisión no cambia los umbrales de la compuerta para corridas futuras (§16 del
plan: volver a correr T-002-B307 con sus tres condiciones si cambia el sembrado) ni el target de R-b de
001; la fila del *runbook* sobre la duración de `POST /auth/signup` (plan §12) sigue vigente para
producción. Reemplaza la decisión anterior del mismo día, que aceptaba la compuerta por (1) y (2)
porque el grupo noop superaba 140 ms; con el *harness* corregido ese motivo dejó de valer.

**Primera medición (2026-11-07), reemplazada.** Las dos corridas con el *harness* original (real
siempre antes que noop en cada pareja, sin calentar el camino real y sin exigir que `seed` empiece
dentro de `hold`) fallaron por la condición (3): `seed` p95 de 9,62 y 8,54 ms, `hold` p95 real de
166,11 y 164,84, noop de 164,50 y 176,97 (delta +1,61 y −12,13), con go1.27.3. Sus archivos estaban en
`/tmp` y se perdieron; quedan solo estos números. La condición (2) solo acota `real − noop` por arriba:
un delta negativo cumple, pero no muestra que el sembrado no cueste.

### Convenciones de esta sección

Rigen las de la sección Backend de [`tasks.md` de 001](../001-empresas-usuarios/tasks.md)
("Convenciones de esta sección"): `[T]` antes de su tarea de código y fallando por la razón correcta;
`testing` nativo, *table-driven*, sin testify; integración con `//go:build integration`, PostgreSQL
real y conexión como `crm_app`; contrato validado en todo test HTTP; IPs de documentación; `now`
inyectado; **nombres por funcionalidad**, nunca por fase o tarea, con la trazabilidad en el
comentario de cada `Test*`. Además:

- **Identificadores** (plan DD-17): `T-002-Bnnn`. En los comentarios del código:
  `// T-002-B401 (002/INV-2): two concurrent deletions never leave the pipeline without a won stage.`
  Las decisiones e invariantes de 002 se citan `002/DD-5`, `002/INV-2`; las de 001, sin prefijo,
  como hasta ahora.
- **Una tarea por rama.** La unidad de rama es una tarea `[T]` **junto con** su tarea de
  implementación (Red → Green en la misma rama: un test rojo no se mergea solo); las tareas sin
  `[T]` van solas. Ramas desde `main`, con nombre por funcionalidad (p. ej.
  `feat/002-stage-pipeline`), nunca por fase. Las ramas de una fase se mergean antes de empezar la
  siguiente. **Excepción**: T-002-B201, T-002-B202 y la tarea frontend T-002-F001 van en **una sola
  rama** (el cambio del enum compartido rompe el mapa exhaustivo del frontend, y `make check-all` no
  puede quedar en rojo entre ramas).
- **Archivos de test por funcionalidad**: `internal/settings/pipeline_test.go`,
  `stages_integration_test.go`, `categories_integration_test.go`, `catalog_integration_test.go`,
  `preferences_integration_test.go`, `http_test.go` (el mapa de errores, sin base); en `internal/app`, `settings_stages_integration_test.go`,
  etc., y `registration_seeding_integration_test.go` (usa `tenant` y `settings` a la vez, y DD-1 no
  deja que uno importe al otro, tampoco en tests); el escenario de SC-001 en
  `internal/app/configuration_scenario_integration_test.go`.
- **Qué se sustituye y qué no** (ADR-012):

  | Se sustituye | Nunca se sustituye |
  |---|---|
  | `clock.Clock` (tiempo controlado para `updated_at`) | PostgreSQL: RLS, privilegios por columna, `CHECK`, índices parciales y locks son lo que se prueba |
  | Un `db.Tx` envoltorio que **cuenta** sentencias o falla en la N-ésima, solo en los tests del sembrado (INV-10) | `settings.TemplateSeeder` en los tests de registro desde la Fase 3 (el `NoopSeeder` queda para los tests de 001 que no miran la configuración) |
  | `audit.Recorder` que falla, solo para probar que la operación se deshace | El router, los middlewares y el validador del contrato en los tests HTTP |

- **Concurrencia**: el "mecanismo E" de T-B604 de 001 (una transacción del test retiene el lock;
  el test sondea `pg_blocking_pids` cada 10 ms con contexto de 20 s hasta ver N backends bloqueados
  directa o transitivamente; `ROLLBACK`). Cada fila de concurrencia incluye la **mutación** que la
  hace fallar (se aplica, se ve fallar y se restaura), como en 001.

### Comandos de validación

Los de 001: `make generate` (sqlc), `make lint`, `make test`, `make test-int`, **`make check`
(checkpoint de cada fase)**, que corre `lint`, `test` y `test-int` del backend y **no** incluye el
frontend: el typecheck y los tests del frontend los corre `make web-check`, y `make check-all` corre
las dos suites. La medición de
T-002-B307 corre con el build tag `bench` (`internal/testsupport/perfbench`), fuera de `make check`,
como T-B910 de 001.

### Coordinación con la sección Frontend

La sección Frontend y `ui.md` de 002 los escribe el `frontend-architect`. Lo que necesita del
backend:

| Necesita | Del backend | Notas |
|---|---|---|
| Contrato de 002 en la generación de tipos | `contracts/openapi.yaml` v0.1.0 y **v0.6.0 de 001** (T-002-B202) | **T-002-B202 es requisito previo**: el contrato 002 no se agrega a `web/redocly.yaml` ni se consume antes de que B202 esté mergeada y el checkpoint de la Fase 2 haya demostrado que todos sus `$ref` resuelven. Después, una entrada nueva en `web/redocly.yaml` y un `& Paths002` en `src/api/schema.ts` (`ui.md` §11.4 de 001). Las rutas de 002 son disjuntas de las de 001 |
| Mapa de mensajes por `code` (`Record<ErrorCode, …>`, T-F101 de 001) | `name_taken` (409), contrato de 001 v0.6.0 | **T-002-F001**, en la **misma rama** que T-002-B202: regenera los tipos de 001, agrega el mensaje de `name_taken` al mapa y su test, y deja el typecheck del frontend en verde. La detalla el `frontend-architect` en la sección Frontend (el texto del mensaje es una decisión de UI). `invalid_state` tiene un significado por endpoint (plan §8.3) |
| `Money` | Componente compartido de 001 v0.6.0 (ADR-029) | Primera spec con importes: entran las funciones `formatMoney` y `parseMoneyInput` de ADR-023 |
| Nombres personalizados en toda la UI | `GET /settings/labels` (cualquier rol) | Singular, plural y **género** (`masculine`/`feminine`) para concordar ("Nueva obra"). Se piden al arrancar, junto con `/me` |
| Colores de etapa | Tokens `gray`, `blue`, `teal`, `green`, `yellow`, `orange`, `red`, `purple` (DD-7) | La UI decide el color real; el rediseño visual no toca la base |
| Lecturas para el Operador | Todas las `GET` de 002 (DD-11) | Las escrituras devuelven `403` al Operador; `/me` ya trae `permissions` (`settings.manage`) |
| Condiciones comerciales | `GET/PUT /settings/quote-defaults` | Texto libre (un área de texto); las condiciones de pago con porcentajes son de 005 |
| Registro | Sin cambios de contrato: elegir la plantilla ahora precarga la configuración | La UI puede mostrar qué trae cada plantilla con un texto propio (el contenido no se expone por `GET /industry-templates`) |

**Disponibilidad de las rutas por fase** (una ruta solo se consume después de mergeada su fase):

| Fase | Rutas |
|---|---|
| 4 | `GET/POST /stages`, `PATCH/DELETE /stages/{stageId}`, `POST /stages/{stageId}/move` |
| 5 | `GET/POST /categories`, `PATCH /categories/{categoryId}`, `POST /categories/{categoryId}/archive`, `POST /categories/{categoryId}/restore` |
| 6 | `GET/POST /catalog-items`, `GET/PATCH /catalog-items/{catalogItemId}`, `POST /catalog-items/{catalogItemId}/archive`, `POST /catalog-items/{catalogItemId}/restore` |
| 7 | `GET/PUT /settings/labels`, `GET/PUT /settings/quote-defaults` |

---

### Fase 1 — Esquema y aislamiento de la configuración (fundacional A)

**Objetivo**: las cuatro tablas existen con RLS forzada, privilegios por columna, `CHECK` e índices
del modelo; las empresas previas quedan con la configuración mínima (DD-4); los barridos de 001 las
cubren sin tests nuevos de aislamiento; las reglas de fronteras y de locks las vigilan.

**Prueba independiente**: sobre una base con empresas creadas por el binario actual de `main`,
`crm migrate up` deja a cada una con 1 fila de `tenant_settings`, 5 categorías de sistema y 5 etapas;
`make check` en verde.

**T-002-B101 [T] — Tablas de configuración: catálogo, constraints, privilegios y *backfill*** ·
INV-1, INV-3 a INV-7, DD-4 a DD-10, ADR-028, ADR-029, checklist de `data-model.md` §6 de 001
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `expectedTables` de T-B107 de 001 | incluye `tenant_settings`, `stages`, `categories`, `catalog_items`; RLS habilitada y **forzada** en las cuatro |
  | Políticas (test de políticas de 001) | exactamente `tenant_isolation` (`FOR ALL`, `USING` y `WITH CHECK` con `tenant_id`) en cada una; ninguna otra |
  | Barrido T-B110 de 001 con los *inserters* nuevos | el rol de A no ve, no actualiza, no borra ni mueve filas de B en las cuatro; `tablesWithCompanyDelete` sigue vacía; ninguna nueva en `tablesWithoutCompanyUpdate` |
  | T-B109 de 001 (privilegios de los roles de sistema) | sin cambios: `crm_auth`, `crm_worker`, `crm_signup` no tienen nada sobre las tablas nuevas |
  | INV-5, como rol de empresa: `UPDATE … SET type` y `SET system_key` en `categories`; `SET id`, `SET tenant_id`, `SET created_at` en cada tabla | `42501` en cada caso |
  | INV-3: `DELETE` en cada tabla | `42501` |
  | `categories` con `system_key = 'customer_receipts'` y `type = 'expense'` | `23514` en `categories_system_type_chk` |
  | `system_key = 'cash_count_adjustment'` (todavía no existe) | `23514` en `categories_system_key_chk` |
  | `UPDATE` de `archived_at` en una categoría de sistema | `23514` en `categories_system_not_archived_chk` |
  | Dos categorías con el mismo `system_key` en una empresa / en dos empresas | `23505` en `categories_system_key_key` / ok |
  | Dos etapas activas "Vidrios" y "vidrios" / con la primera eliminada (`deleted_at`) | `23505` en `stages_active_name_key` / ok |
  | Dos categorías "Flete": ambas `expense` activas / una `income` / una archivada | `23505` en `categories_active_name_key` / ok / ok |
  | `catalog_items` con precio sin moneda / moneda sin precio | `23514` (par) |
  | `reference_price_cents` = −1 / 9007199254740992 / 9007199254740991 / 0 | `23514` / `23514` / ok / ok |
  | `unit = 'other'` sin `unit_label` / `unit = 'hour'` con `unit_label` | `23514` / `23514` |
  | `color = 'pink'`, `type = 'closed'`, `unit = 'kg'`, `*_gender = 'neutral'`, `quote_validity_days` 0 y 366, `quote_terms = ''`, nombre de etapa de 61 caracteres | `23514` en cada caso |
  | Segunda fila de `tenant_settings` para la misma empresa | `23505` en `tenant_settings_tenant_id_key` |
  | ***Backfill*** (DD-4): con el `goose.Provider` de `db/migrations`, base migrada hasta `00009`, dos empresas creadas con `fixture.NewCompany` de antes de 002 (sin filas en las tablas nuevas), y después `UpTo` `00010` | cada empresa: 1 fila de `tenant_settings` (Proyecto/Proyectos, Cliente/Clientes, Presupuesto/Presupuestos, todos `masculine`; 15 días; `quote_terms` `NULL`); las 5 categorías de sistema con su tipo; 5 etapas "Genérico" en posiciones 1 a 5 con tipos `open, open, open, won, lost`; ninguna categoría propia ni ítem; `industry_template_version` sin cambios; `app.tenants` y las cuatro tablas con `FORCE` al terminar |
  | `DownTo` `00009` | las cuatro tablas no existen; `app.tenants` sigue con `FORCE` |
- **Green**: pasa la tabla.
- **Refactor**: que los nombres de constraints coincidan con `data-model.md` (los usa el mapeo de
  errores de las Fases 4 y 5).

**T-002-B102 — Migración `00010_company_configuration.sql`, *inserters* y listas esperadas** (según
`data-model.md` §2 a §4 y §8). Un *inserter* por tabla en `fixture.CompanyInserters` (una fila
válida cada uno; `tenant_settings` devuelve su `id`), `expectedTables` y la lista de políticas
esperadas. El *backfill* desactiva `FORCE` en `app.tenants` y en las cuatro tablas solo dentro de la
migración (ADR-004 §6). `make generate` no cambia todavía (sin queries).

**T-002-B103 [T] — Fronteras del módulo y modo de los locks** · DD-1, INV-8, ADR-001, DD-40 de 001
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `TestRowLockRuleScopes` (`queryrules/rowlocks_test.go`): `SELECT … FROM app.stages FOR UPDATE`, `FOR SHARE`, `FOR KEY SHARE`; lo mismo con `categories`, `catalog_items` y `tenant_settings` | violación ("DD-40: configuration rows only FOR NO KEY UPDATE") |
  | Lo mismo con `FOR NO KEY UPDATE` | sin violación |
  | `TestStoreQueriesUseAllowedRowLocks` sobre el repositorio | sigue pasando |
  | `depguard` (en `make lint`): mutación manual, un archivo de `internal/settings` que importa `internal/identity`; otra en `internal/tenant` que importa `internal/settings`; otra en `internal/platform/db` que importa `internal/settings` | `make lint` falla en cada una; se restauran |
- **Green**: la regla de `rowLockErrors` cubre las cuatro tablas y las mutaciones de `depguard`
  fallan.

**T-002-B104 — Implementar la regla de locks y las reglas de `depguard`**: en `.golangci.yml`,
`settings` no importa `identity`, `tenant`, `app` ni stores ajenos; `identity`, `tenant`,
`platform/*`, `authz` e `industrytemplate` no importan `settings` ni `settings/store`; entradas de
"no-foreign-store" para el módulo nuevo (comentario del archivo: "una entrada por módulo").

**Checkpoint Fase 1**: `make check` en verde + prueba independiente con `make db-reset` sobre una
base con una empresa previa.

---

### Fase 2 — Contratos, error nuevo y esqueleto del módulo (fundacional B)

**Objetivo**: el contrato de 001 está en v0.6.0 (`name_taken`, `Money`) con su código en `httpx` y
el mapa de mensajes del frontend al día (T-002-F001); el validador de tests carga 001 y 002 y **todos
los `$ref` del contrato 002 resuelven**; el módulo `settings` existe y está cableado (todavía sin
rutas); todas las operaciones de 002 figuran como pendientes.

**Orden y dependencias**: T-002-B201 + T-002-B202 + T-002-F001 (una sola rama) → T-002-B203 +
T-002-B204 → T-002-B205. **T-002-B202 es requisito previo de cualquier validación o consumidor del
contrato 002** (T-002-B203, la generación de tipos del frontend): hasta que se mergea, el `$ref` a
`Money` del contrato 002 apunta a un componente que no existe en el contrato de 001 (v0.5.0).

**Prueba independiente**: `make check-all` en verde (backend y frontend, incluido el typecheck); el test de
resolución de referencias de T-002-B203 lista cero `$ref` sin resolver en el contrato 002; el test de
rutas contra el contrato lista las 20 operaciones de 002 como pendientes y ninguna de 001.

**T-002-B201 [T] — `name_taken` y `Money` compartidos** · DD-12, DD-13, ADR-029
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `TestProblemCodesMatchContract` (existente) con `name_taken` en el enum del contrato de 001 | falla hasta que `httpx` tenga el código |
  | `httpx.WriteProblem(w, r, httpx.CodeNameTaken)` | `409`, `type` `/problems/name_taken`, `code` `name_taken`, `title` genérico en español |
  | `contract.CheckSchema("Money", …)` con `{amount_cents: 0, currency: ARS}` y `{9007199254740991, USD}` | ok |
  | Ídem con `9007199254740992`, `-1`, `1.5`, `"100"`, sin `currency`, `currency: "EUR"`, una propiedad extra | error en cada caso |
  | Test de `authz` contra el enum `Permission` del contrato | sin cambios |
  | Typecheck del frontend (`make web-check`) con los tipos de 001 regenerados | falla hasta T-002-F001 (el mapa `Record<ErrorCode, …>` no tiene `name_taken`) |
- **Green**: pasa la tabla.

**T-002-B202 — Contrato de 001 v0.6.0 y `httpx.CodeNameTaken`**: el fragmento de plan §8.2
(versión, línea de historial, `name_taken` en `ErrorCode`, `Money`); `CodeNameTaken` con su status y
título. Sin otros cambios en 001. **En la misma rama va T-002-F001** (sección Frontend): sin ella,
`make web-check` (y por lo tanto `make check-all`) queda en rojo. Es requisito previo de T-002-B203 y de cualquier consumidor del
contrato 002.

**T-002-B203 [T] — Validador con varios contratos, resolución completa de `$ref` y operaciones
pendientes** · DD-13, S-4, R-3. Depende de T-002-B202 mergeada.
- **Red** (unitarios del helper, más el test de rutas de `internal/app`):

  | Caso | Esperado |
  |---|---|
  | `contract.Load()` | carga los dos documentos de `contract.Documents`; los dos pasan `ValidateDocument` |
  | **Resolución completa**: un test recorre todas las referencias del contrato 002 cargado (internas y externas a 001: respuestas, `Problem`, `Money`, `securitySchemes`) | cada una resuelve a un nodo; la lista de `$ref` sin resolver está **vacía** |
  | Ídem con un contrato de 001 de *testdata* sin `Money` (como la v0.5.0) | `Load` falla nombrando la referencia sin resolver (`#/components/schemas/Money`) |
  | `$ref` externos: respuesta `409` de `POST /stages` con `code: "name_taken"` / con `code: "foo"` | ok / error (el enum de 001 se aplica a través del `$ref`) |
  | Respuesta `200` de `GET /catalog-items` con `reference_price.amount_cents: 1.5` | error (`Money` de 001 a través del `$ref`) |
  | `Operations()` | las operaciones de 001 más las 20 de 002 (lista exacta de `operationId`) |
  | `Documents` de *testdata* con dos contratos que declaran la misma ruta y método | `Load` falla nombrando la ruta y los dos archivos |
  | Contrato de *testdata* con un `$ref` a un archivo inexistente | `Load` falla |
  | Ruta que no está en ningún contrato | igual que hoy (`404`/`405` globales contra `Problem`) |
  | Test de rutas contra el contrato (T-B801 de 001) con las 20 operaciones de 002 en `pendingOperations` | pasa |
  | Una operación en `pendingOperations` que sí tiene ruta en el router | falla ("remove it from pendingOperations") |
  | Una operación de 002 sin ruta y fuera de `pendingOperations` | falla ("contract route not implemented") |
- **Green**: pasa la tabla. **Supuesto S-4** (libopenapi resuelve los `$ref` entre archivos):
  verificado acá. El helper activa `BasePath` y `AllowFileReferences` y la fila de resolución
  completa pasa sin el respaldo de fusión en memoria, que no hizo falta (plan §14.1, R-3).

**T-002-B204 — Implementar `contract.Documents`, la carga múltiple, la verificación de resolución de
`$ref` en `Load` y `pendingOperations`** (en el test de rutas de `internal/app`, con las 20
operaciones de 002).

**T-002-B205 — Esqueleto del módulo `settings` y cableado** · DD-1. Paquete con `doc.go`,
`service.go` (`Service`, `NewService` que entra en pánico con una dependencia nil, `RequestMeta`,
errores centinela, `FieldErrors`) y `http.go` (`RegisterRoutes` que todavía no registra nada);
`internal/app/routes_settings.go`; `BuildAPIRouter` recibe `*settings.Service`; `cmd/crm/serve.go` lo
construye; se actualizan las llamadas existentes a `BuildAPIRouter` en los tests (con `nil` donde hoy
pasan `nil`) y el texto de la mutación de `serve_router_mutations_test.go` que reproduce la llamada,
sin cambiar las reglas del guard. Un test chico: `NewService` con cada dependencia nil entra en
pánico.

**Checkpoint Fase 2**: las tres condiciones, en este orden:
1. `make check-all` en verde (`make check` del backend y `make web-check`, **incluido el typecheck y
   los tests del frontend**) con T-002-F001 (el mapa
   de mensajes tiene `name_taken`).
2. El test de resolución completa de T-002-B203 en verde: **cero `$ref` sin resolver** en el
   contrato 002. Recién con esto el contrato 002 se da por validado y puede consumirse (validador de
   los tests HTTP desde la Fase 4, `web/redocly.yaml`).
3. El test de rutas contra el contrato lista las 20 operaciones de 002 en `pendingOperations`.

---

### Fase 3 — Plantillas de rubro y sembrado en el registro (fundacional C; FR-006, Historia 1.1 de 001)

**Objetivo**: las reglas puras de la configuración existen y están probadas; las plantillas tienen
su contenido (versión 2) y lo cumplen; registrarse con cualquier plantilla deja la configuración
completa en la misma transacción; el costo está medido contra el presupuesto del lock de registro.

**Prueba independiente**: `POST /auth/signup` con `aluminum_carpentry` y, como el rol de esa
empresa, `psql` muestra 6 etapas, 14 categorías, 4 ítems y la fila de configuración; con `generic`,
5 etapas, 13 categorías y ningún ítem.

**T-002-B301 [T] — Reglas puras de la configuración** · DD-5, DD-7 a DD-10, INV-2, INV-7, P-6 a P-10
- **Red** (unitarios del paquete `settings`, sin base):

  | Regla | Entrada | Esperado |
  |---|---|---|
  | Texto obligatorio (máx. N) | `"  Obra  "` | `"Obra"` |
  | | `""`, `"   "` | `required` |
  | | N + 1 caracteres (contando runas; `"ñ"` × (N + 1)) | `too_long` |
  | | `"Obra"` seguido de N espacios (largo medido sobre lo recibido, como DD-43 (2) de 001) | `too_long` |
  | | con `NUL` | `invalid_value` |
  | Texto opcional | `""`, `"   "` | `nil` (sin valor) |
  | `validatePipeline` | `[]`, `[open]`, `[open, lost]` | `ErrPipelineRule` (sin `won`) |
  | | `[won, open]`, `[lost, open, won]` | `ErrPipelineRule` (primera de cierre) |
  | | `[open, won]`, `[open, won, lost]`, `[open, lost, won]`, `[open, open, won, won]` | ok |
  | Insertar en posición `p` (n etapas) | `p` = 1 y `p` = n + 1 | orden esperado, posiciones 1..n+1 |
  | | `p` = 0, `p` = n + 2 | `position` → `invalid_value` |
  | Mover de `a` a `b` | `b` = `a` | sin cambios (marca "no-op") |
  | | `b` fuera de 1..n | `position` → `invalid_value` |
  | | casos de subir, bajar, a la primera y a la última | orden esperado, posiciones densas |
  | Quitar | la primera, una del medio, la última | posiciones densas 1..n−1 |
  | Enumerados | cada valor válido de `StageType`, `Color`, `CategoryType`, `Unit`, `Gender`, `SystemKey` | ok |
  | | `"Open"`, `"pink"`, `"kg"`, `"neutral"`, `""` | `invalid_value` |
  | `Money` | `(0, ARS)`, `(9007199254740991, USD)` | ok |
  | | `(9007199254740992, ARS)`, `(-1, ARS)` | `reference_price.amount_cents` → `invalid_value` |
  | | `(100, "ars")`, `(100, "EUR")`, `(100, "")` | `reference_price.currency` → `invalid_value` (o `required` con `""`) |
  | Unidad | `other` + `"jornada"` | ok |
  | | `other` sin `unit_label` | `unit_label` → `required` |
  | | `hour` + `"x"` | `unit_label` descartado (`nil`) |
  | | `other` + 21 caracteres | `unit_label` → `too_long` |
  | Condiciones | `validity_days` 1 y 365 / 0 y 366 | ok / `validity_days` → `invalid_value` |
  | | `terms` `""` y `"   "` / 2001 caracteres | `nil` / `terms` → `too_long` |
  | Nombres | singular o plural vacío / de 41 caracteres / `gender` inválido | `project.singular` → `required` / `too_long` / `project.gender` → `invalid_value` (campos con ruta `entidad.campo`) |
  | Categorías de sistema | la tabla `systemCategories` | exactamente las 5 claves con el tipo y el nombre de `data-model.md` §4.1 |
- **Green**: pasa la tabla.

**T-002-B302 — Implementar las reglas puras** (`text.go`, `pipeline.go`, y los tipos y validaciones
de `categories.go`, `catalog.go` y `preferences.go`, sin acceso a datos).

**T-002-B303 [T] — Contenido de las plantillas** · FR-006, DD-2, INV-9, P-4
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `industrytemplate.All()` | dos plantillas en `version` 2 con **exactamente** el contenido de "Plantillas de rubro" de la spec (tabla esperada en el test: nombres, tipos, colores y orden de etapas; categorías por tipo; ítems con unidad; condiciones y validez; nombres por defecto) |
  | `parseCatalog` con un campo desconocido dentro de una etapa / una plantilla sin `stages` / `version` 0 | error en cada caso |
  | `GET /api/v1/industry-templates` | idéntica a la actual: solo `code` y `name` (contrato de 001 sin cambios) |
  | (en `settings`) cada plantilla de `All()` pasa las reglas de T-002-B301: pipeline válido, enumerados, largos, condiciones; nombres únicos (etapas entre sí; categorías por tipo, **incluidas las de sistema**) | ok; una plantilla de *testdata* con la primera etapa `won`, o con una categoría "Cobros de clientes" de ingreso, falla con un mensaje que nombra la plantilla y la regla |
  | INV-9: ningún archivo `.go` fuera de `_test.go`, `testdata/` e `internal/testsupport/` contiene los literales `"generic"` ni `"aluminum_carpentry"` | regla nueva en `internal/testsupport/reporules` (con un caso de *testdata* que la viola) |
- **Green**: pasa la tabla.

**T-002-B304 — Implementar `Template` con contenido y `catalog.json` v2** (plan §11.1; valores de
"Plantillas de rubro" de la spec). Los enumerados son *strings* en `industrytemplate` (no importa
`settings`).

**T-002-B305 [T] — Sembrado en el registro** · FR-006, DD-3, INV-1, INV-4, INV-10, INV-14 de 001
- **Red** (integración: `tenant.Service.Register` real con `settings.TemplateSeeder` real):

  | Caso | Esperado |
  |---|---|
  | Registrar con `aluminum_carpentry` | `tenant_settings`: nombres por defecto, 15 días, condiciones de la plantilla; 6 etapas con nombre, tipo, color y posiciones 1..6; 5 categorías de sistema + 9 de la plantilla con sus tipos; 4 ítems sin precio con su unidad; `tenant.registered` igual que antes; **ninguna** fila de auditoría de configuración |
  | Registrar con `generic` | 5 etapas; 5 + 8 categorías; 0 ítems; `quote_terms` `NULL` |
  | INV-10, con un `db.Tx` envoltorio que cuenta sentencias | **exactamente 4** en `Seed` con cada plantilla, y con una plantilla de *testdata* de 30 etapas y ningún ítem |
  | El envoltorio falla en la 3.ª sentencia | `Register` devuelve error; no existen la empresa, su rol, el usuario ni ninguna fila de configuración (INV-14 de 001) |
  | Las filas sembradas, vistas como el rol de otra empresa | no se ven (RLS) |
  | `GET /me` justo después de registrarse (otra conexión) | `200` (sin cambios de 001, DD-34 de 001) |
  | Test de rollback del registro de 001 (T-B303, *seeder* que falla) | sigue pasando |
- **Green**: pasa la tabla. **Supuesto S-3** (sqlc con arrays en `unnest`): verificado acá. sqlc
  rechaza `unnest` con varios argumentos y acepta `ROWS FROM (unnest(…), unnest(…), …)`, que es la
  forma usada; no hizo falta `:copyfrom` y INV-10 sigue en cuatro sentencias (plan §14.1).

**T-002-B306 — Implementar `TemplateSeeder`** (`seeder.go`, `store/seed.sql`) y cablearlo:
`serve.go` reemplaza `NoopSeeder` por `settings.NewTemplateSeeder(c)`; los entornos de test que
recorren el registro de punta a punta (`newAuthServer`, el escenario `fixture/e2e`) usan el real.
`cmd/crm/tenants.go` (reprovisión) sigue con `NoopSeeder`: nunca registra.

**T-002-B307 [T] [bench] — Compuerta: costo del sembrado en la retención del lock de registro** ·
DD-3, R-1, DD-33 R-b/R-c de 001
- **Medición** (build tag `bench`, en `internal/testsupport/perfbench`, entorno de T-B910 de 001 con
  10.000 empresas; corre fuera de `make check`):

  | Medición | Cómo | Se registra |
  |---|---|---|
  | M-7: sembrado con 10.000 roles | 100 registros secuenciales sin otra actividad, en 50 parejas de `TemplateSeeder` real (plantilla `aluminum_carpentry`, la más grande) y `NoopSeeder`, con el orden dentro de la pareja alternado (real-noop, noop-real, …); antes, 5 registros de cada camino sin medir para calentarlos, que quedan dados de alta (la medición empieza con 10.010 roles; revisión de Codex del PR #62); el *tracer* de T-B910 suma el intervalo `seed` y exige que esté dentro de `hold` | p50 y p95 de `seed` (solo los reales) y de `hold` por grupo |

- **Regla de decisión** (fijada antes de medir). La compuerta **pasa** solo si se cumplen las tres
  condiciones:
  1. `seed` p95 ≤ 10 ms;
  2. `hold` p95 (real) − `hold` p95 (noop) ≤ 10 ms;
  3. `hold` p95 (real) **< 140 ms** (target heredado de R-b de 001; R-c exige que el sembrado entre
     en ese presupuesto).

  **Si cualquiera falla**, la compuerta falla: la fase se detiene y no se avanza a la Fase 4 hasta
  que (a) se aplique la salida de R-c (research R-3, rediseño que vuelve al arquitecto y necesita
  aprobación), o (b) el usuario decida explícitamente otra cosa, con la decisión registrada en el
  plan. Ejemplo que **falla**: `seed` p95 = 8 ms, `hold` p95 (noop) = 133 ms y `hold` p95 (real) =
  141 ms (el delta cumple, el absoluto no).
- **Green**: resultado anotado en el plan (estado de la implementación) con los números de las dos
  corridas y la decisión (pasa, o la salida elegida).

**Checkpoint Fase 3**: `make check` en verde + T-002-B307 cumple las tres condiciones de su regla, o
la decisión explícita del usuario está registrada en el plan.

---

### Fase 4 — Historia 1: Etapas de proyecto (P1) — primer slice vertical por HTTP

**Objetivo**: el Administrador crea, renombra, cambia tipo o color, mueve y elimina etapas por la
API; las reglas del pipeline valen también con pedidos concurrentes; el Operador las lee.

**Prueba independiente**: con `curl` y la cookie de un Administrador de una empresa "Genérico":
mover "En curso" a la posición 1, crear "Instalación" antes de "Finalizado", intentar eliminar
"Finalizado" (`409 invalid_state`) y ver el orden final con `GET /stages` como Operador.

**T-002-B401 [T] — Servicio de etapas** · Historia 1 (1 a 5), P-2, P-6, DD-5, DD-6, DD-15, DD-18,
INV-2, INV-6, INV-8, INV-11 a INV-13
- **Red** (integración; empresa sembrada con `generic`: Presupuesto `open`, Aprobado `open`, En curso
  `open`, Finalizado `won`, Perdido `lost`):

  | Caso | Esperado |
  |---|---|
  | `ListStages` como admin y como operador | las 5, posiciones 1..5 |
  | `CreateStage` "Instalación" `open`, sin posición | posición 6; auditoría `stage.created {type: open, position: 6}` |
  | `CreateStage` con `position` 3 | queda en 3; las siguientes suben uno; densas |
  | `CreateStage` con `position` 0 / 7 (n + 2) | `FieldErrors{position: invalid_value}`; nada cambia |
  | `CreateStage` "presupuesto" | `ErrNameTaken` |
  | `CreateStage` con el nombre de una etapa eliminada | ok |
  | `CreateStage` `won` o `lost` en posición 1 | `ErrPipelineRule`; nada cambia |
  | Cualquier escritura como operador | `authz.ErrForbidden`; nada cambia |
  | `UpdateStage` nombre y color | ok; `stage.updated {fields: [name, color]}` |
  | `UpdateStage` con los valores actuales | sin `UPDATE`, sin auditoría, `updated_at` igual (INV-13) |
  | `UpdateStage` tipo de Finalizado (única `won`) a `open` | `ErrPipelineRule` |
  | `UpdateStage` tipo de Presupuesto (primera) a `won` | `ErrPipelineRule` |
  | `UpdateStage` En curso a `won`; después Finalizado a `open` | ok los dos |
  | `UpdateStage` con el nombre de otra activa | `ErrNameTaken` |
  | `UpdateStage` de una eliminada / de otra empresa / inexistente | `ErrNotFound` en los tres (indistinguibles) |
  | `DeleteStage` Aprobado | `deleted_at` puesto; las activas quedan 1..4; no aparece en `ListStages`; `stage.deleted {}` |
  | `DeleteStage` Finalizado (única `won`) | `ErrPipelineRule` |
  | `DeleteStage` Presupuesto con Aprobado `open` segunda | ok (Aprobado queda inicial) |
  | `DeleteStage` de la primera con pipeline `[open, won, lost]` | `ErrPipelineRule` |
  | `DeleteStage` dos veces | la segunda `ErrNotFound` |
  | `MoveStage` Perdido a 1 | `ErrPipelineRule` |
  | `MoveStage` En curso de 3 a 1 | `[En curso, Presupuesto, Aprobado, Finalizado, Perdido]`; `stage.moved {from: 3, to: 1}`; devuelve la lista |
  | `MoveStage` a la posición actual | lista sin cambios; sin auditoría |
  | `MoveStage` a 6 (n + 1) | `FieldErrors{position: invalid_value}` |
  | **Concurrencia (INV-2)**: pipeline con dos `won` (Finalizado y "Entregado"); `DeleteStage` de cada una en paralelo. Mecanismo E: `T_admin` retiene `LockTenantSettings`; el test espera 2 backends bloqueados y hace `ROLLBACK`. Corre una vez | exactamente una tiene éxito y la otra `ErrPipelineRule`; queda una `won`. Mutación: sin `LockTenantSettings` las dos pasan y quedan cero `won` → la fila falla |
  | **Concurrencia**: dos `CreateStage` al final en paralelo (mecanismo E) | posiciones 6 y 7, sin repetidos ni huecos. Mutación: sin el lock, las dos leen 5 y quedan dos en 6 → falla |
  | Auditoría | `data` con claves **exactas**; actor, `target_type` `stage`, `target_id`, IP y *user agent* |
- **Green**: pasa la tabla.
- **Refactor**: un único esqueleto lock → lista → regla pura → escritura → auditoría compartido por
  las cuatro escrituras (sin duplicar la secuencia).

**T-002-B402 — Implementar los casos de uso de etapas** (`stages.go`; queries `LockTenantSettings`,
`ListActiveStages`, `InsertStage`, `UpdateStageFields`, `SetStagePositions` en una sola sentencia,
`SoftDeleteStage`; mapeo de `23505` en `stages_active_name_key` a `ErrNameTaken`).

**T-002-B403 [T] — Endpoints de etapas** · contrato, FR-007 de 001, FR-008, DD-11, DD-12, INV-11
- **Red** (HTTP + contrato; `apitest`):

  | Caso | Esperado |
  |---|---|
  | `GET /stages` como admin y como operador | `200`, `Cache-Control: no-store` |
  | `POST /stages` válido | `201` con `Stage` |
  | `POST /stages` como operador, también con un body inválido | `403 forbidden` (el permiso se decide antes de leer el body) |
  | `POST /stages` con `name: ""` / `type: "closed"` / `color: "pink"` | `422` con `errors` `name`/`required`, `type`/`invalid_value`, `color`/`invalid_value` |
  | `POST /stages` con un campo desconocido / `position: "2"` | `400 malformed_request` |
  | `POST /stages` nombre repetido / `won` en posición 1 | `409 name_taken` / `409 invalid_state` |
  | `PATCH /stages/{id}` con `{}` / `{"name": null}` | `400 malformed_request` |
  | `PATCH` y `DELETE` con id de otra empresa / inexistente / `no-uuid` | `404` en los tres |
  | `DELETE /stages/{id}` válido / única `won` | `204` / `409 invalid_state` |
  | `POST /stages/{id}/move` válido / `{position: 0}` / `{position: 99}` | `200` con `StageList` / `422` / `422` (`position`, `invalid_value`) |
  | Body de más de 64 KiB / sin `Content-Type: application/json` | `413` / `415` |
  | `POST` de origen cruzado | `403 forbidden` (CSRF, DD-30 de 001) |
  | Barrido de aislamiento (T-B801 de 001): `isolationCases` para las 5 rutas | con ids de otra empresa, `404` y sin cambios en B |
  | Barrido de permisos (T-B802 de 001) | operador: `403` en `POST`, `PATCH`, `DELETE` y `move`; `200` en `GET` |
  | Test de rutas contra el contrato | las 5 operaciones de etapas salen de `pendingOperations` |
- **Green**: pasa la tabla.

**T-002-B404 — Implementar los handlers de etapas** (`settings/http.go`: DTOs, decodificación que
distingue ausente de `null`, mapeo de errores por endpoint según plan §8.3; `RegisterRoutes` agrupa
las escrituras con `RequirePermission(SettingsManage)`).

**Checkpoint Fase 4**: `make check` en verde + prueba independiente con `curl`.

#### Seguimiento de la Fase 4 — la fila de configuración que falta es un error propio del servicio

Origen: hallazgo P3 de la revisión de Codex del PR #64 y decisión del usuario del 2026-11-18 (plan
DD-19). El comportamiento visible no cambia (`500 internal` con `settings_row_missing`, como pide el
*runbook*); cambia quién clasifica el error: el servicio, no el handler mirando `db.ErrNotFound`.
T-002-B405 y T-002-B406 van en **una rama** con nombre por funcionalidad
(`fix/002-settings-row-missing-error`) y se mergean antes de empezar la Fase 5 (convención de ramas
por fase). La Fase 7 reusa el helper y el caso del mapa que deja esta rama.

**Prueba independiente**: en una base local, borrar como superusuario la fila de `tenant_settings`
de una empresa de prueba; `POST /stages` y `DELETE /stages/{id}` (también con un id inexistente)
responden `500 internal`, y el log del servidor tiene una línea `ERROR` con
`"event":"settings_row_missing"` por request; `GET /stages` sigue respondiendo `200`.

**T-002-B405 [T] — La empresa sin fila de configuración es un error propio, no un `db.ErrNotFound`** ·
DD-19, INV-1, INV-11, plan §9.2, §12.2
- **Red — servicio** (integración, `internal/settings/stages_integration_test.go`; empresa `generic`;
  la fila se borra con `pgtest.SuperuserPool`, porque ningún rol de runtime tiene `DELETE`, INV-3).
  Fija el sentinel en el servicio:

  | Caso | Esperado |
  |---|---|
  | Sin fila: `CreateStage`, `UpdateStage` (de una etapa activa), `DeleteStage` y `MoveStage` como admin | en las cuatro, `errors.Is(err, ErrTenantSettingsMissing)` verdadero; `errors.Is(err, ErrNotFound)` y `errors.Is(err, db.ErrNotFound)` **falsos**; las etapas (lista, posiciones y `updated_at`) y `audit_log` sin cambios |
  | Sin fila: `UpdateStage`, `DeleteStage` y `MoveStage` con un id inexistente | `ErrTenantSettingsMissing`, no `ErrNotFound`: el lock va antes de buscar la etapa |
  | Sin fila: cualquier escritura como operador | `authz.ErrForbidden` (el permiso se decide antes de tocar la base) |
  | Con fila (control): `UpdateStage` de un id inexistente | `ErrNotFound`; `errors.Is(err, ErrTenantSettingsMissing)` falso |

- **Red — mapa de errores** (unitario, `internal/settings/http_test.go`, mismo paquete, sin base):
  `writeSettingsError` con un `httptest.ResponseRecorder` y un logger JSON sobre un buffer. No pasa
  por el router, así que no valida el contrato: eso lo hace la tabla HTTP.

  | Error recibido | Respuesta | Log |
  |---|---|---|
  | `ErrTenantSettingsMissing` envuelto con `fmt.Errorf("…: %w", …)` | `500`, `code` `internal` | exactamente una línea `ERROR` con `"event":"settings_row_missing"` y la clave `request_id` |
  | `ErrNotFound` envuelto | `404 not_found` | ninguna con `settings_row_missing` |
  | `db.ErrNotFound` envuelto, sin traducir | `404 not_found` (lo responde `httpx.WriteDBError`, como en 001) | ninguna con `settings_row_missing` |
  | `db.ErrPrivilege` envuelto (control de que lo no reconocido sigue yendo a `WriteDBError`) | `500 internal` | `"security_event":"rls_violation"`; ninguna con `settings_row_missing` |

- **Red — HTTP** (integración, `internal/app/settings_stages_integration_test.go`): se amplía
  `TestStagesHTTPMissingSettingsRowIs500`, que hoy cubre solo `POST /stages`, mira solo el `code` y
  arma el router con `f.Logger` (que descarta). Pasa a armar `BuildAPIRouter` con un logger JSON
  sobre un buffer (como `ops_integration_test.go`) y a recorrer:

  | Caso (empresa A sin fila) | Esperado |
  |---|---|
  | `POST /stages`, `PATCH /stages/{id}`, `DELETE /stages/{id}` y `POST /stages/{id}/move` con el id de una etapa activa y bodies válidos | `500`, `code` `internal`, respuesta validada contra el contrato; una línea `ERROR` `"event":"settings_row_missing"` por request, con `request_id` no vacío; las etapas de A sin cambios |
  | `PATCH`, `DELETE` y `move` con un id inexistente | `500 internal`, no `404` |

- **Mutaciones** (cada una se aplica, se ve fallar y se restaura):

  | Mutación | La detecta |
  |---|---|
  | `lockTenantSettings` devuelve el error de la base sin traducir (`db.MapError` envuelto, como antes de DD-19) | servicio (sentinel falso, `db.ErrNotFound` verdadero) y HTTP (`404` en lugar de `500`) |
  | El sentinel envuelve también `db.ErrNotFound` (`%w` doble) | servicio (`errors.Is(err, db.ErrNotFound)` verdadero) |
  | El helper devuelve `ErrNotFound`, o el sentinel lo envuelve | servicio y HTTP (`404`) |
  | Se quita el caso de `ErrTenantSettingsMissing` del mapa | mapa y HTTP: `500` sin la línea `settings_row_missing` (lo responde el `default`) |
  | Se deja el caso de `db.ErrNotFound` en el mapa | mapa: el `db.ErrNotFound` sin traducir responde `500` con `settings_row_missing` |
  | `writeStages` busca la etapa antes de tomar el lock | servicio: con un id inexistente da `ErrNotFound` |

- **Green**: pasan las tres tablas y cada mutación se ve fallar.
- **Refactor**: que la traducción de la falta de fila quede en un solo lugar (el helper), sin un
  `errors.Is(…, db.ErrNotFound)` en `stages.go` ni en `http.go`; comentarios que citan `002/DD-19`.

**T-002-B406 — Implementar el error de la fila de configuración que falta** (plan DD-19, §9.3):
`ErrTenantSettingsMissing` junto a los demás centinelas de `service.go`; el helper
`lockTenantSettings` en `service.go` (sin fila → el sentinel, sin envolver el error de la base;
cualquier otro error → `db.MapError` envuelto, como hoy), y `writeStages` lo usa en lugar de llamar
a la query; en `http.go`, el caso del sentinel (línea `ERROR` `settings_row_missing` con `request_id`
y `err`, y `500 internal`) y fuera el caso de `db.ErrNotFound` junto con la importación de
`platform/db`; el comentario de `LockTenantSettings` en `store/queries.sql` pasa a decir que la falta
de fila la traduce `lockTenantSettings` a `ErrTenantSettingsMissing` (`make generate` lo copia a
`queries.sql.go`).

**Checkpoint del seguimiento**: `make check` en verde + prueba independiente.

---

### Fase 5 — Historia 3: Categorías de ingresos y egresos (P1)

**Objetivo**: el Administrador crea, renombra, archiva y restaura categorías; las de sistema se
renombran pero no se archivan; los nombres no se repiten por tipo.

**Prueba independiente**: con `curl`: renombrar "Cobros de clientes" a "Cobranzas", intentar
archivarla (`409 invalid_state`), crear "Combustible" de egreso, archivarla y verla solo con
`include_archived=true`.

**T-002-B501 [T] — Servicio de categorías** · Historia 3 (1 a 4), FR-003, FR-004, P-8, DD-8,
DD-15, INV-4 a INV-6, INV-13
- **Red** (integración; empresa `generic`):

  | Caso | Esperado |
  |---|---|
  | `ListCategories` sin filtros | no archivadas; orden: `income` primero; dentro de cada tipo, las de sistema y después las de la empresa, por nombre (lista exacta esperada) |
  | `ListCategories` con `type = expense` / con `IncludeArchived` | solo egresos / incluye archivadas con `Archived = true` |
  | `CreateCategory` "Combustible" `expense` | ok; `category.created {type: expense}` |
  | `CreateCategory` "flete" `expense` (existe "Flete") / "Flete" `income` / con el nombre de una archivada | `ErrNameTaken` / ok / ok |
  | `RenameCategory` "Cobros de clientes" → "Cobranzas" | ok; `SystemKey` igual; `category.renamed {}` |
  | `RenameCategory` al nombre de otra activa del mismo tipo / de una archivada | `ErrNameTaken` / ok |
  | `RenameCategory` de una archivada | ok |
  | `RenameCategory` con el mismo nombre | sin cambios ni auditoría |
  | `ArchiveCategory` propia | archivada; fuera de la lista por defecto; `category.archived {}` |
  | `ArchiveCategory` ya archivada | devuelve la categoría; sin auditoría |
  | `ArchiveCategory` de sistema | `ErrSystemCategory`; sin cambios |
  | `RestoreCategory` | activa; `category.restored {}` |
  | `RestoreCategory` cuyo nombre ya usa otra activa del mismo tipo | `ErrNameTaken` |
  | `RestoreCategory` de una activa | sin cambios ni auditoría |
  | Id de otra empresa / inexistente | `ErrNotFound` |
  | Escrituras como operador | `authz.ErrForbidden` |
  | **Concurrencia**: dos `CreateCategory` "Peajes" `expense` en paralelo | una ok, otra `ErrNameTaken` (lo resuelve el índice único, sin lock) |
  | **Concurrencia**: dos `ArchiveCategory` de la misma en paralelo (mecanismo E sobre `LockCategory`) | una sola auditoría (la segunda ve "ya archivada"). Mutación: leer sin `LockCategory` → dos auditorías → falla |
- **Green**: pasa la tabla.

**T-002-B502 — Implementar los casos de uso de categorías** (`categories.go`; queries
`ListCategories`, `InsertCategory`, `LockCategory`, `UpdateCategoryName`, `SetCategoryArchived`;
`23505` en `categories_active_name_key` → `ErrNameTaken`).

**T-002-B503 [T] — Endpoints de categorías** · contrato, DD-11, DD-12
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | `GET /categories`, `?type=income`, `?include_archived=true` | `200` según el filtro |
  | `GET /categories?type=foo` / `?include_archived=maybe` | `400 malformed_request` |
  | `POST /categories` válido / nombre repetido / `type: "other"` / sin `name` | `201` / `409 name_taken` / `422` / `422` (`name`, `required`) |
  | `PATCH /categories/{id}` válido / `{}` / `{"name": null}` | `200` / `400` / `400` |
  | `POST …/archive` de sistema / propia / ya archivada | `409 invalid_state` / `200` / `200` |
  | `POST …/restore` con nombre tomado | `409 name_taken` |
  | Ids de otra empresa, inexistentes o `no-uuid` en las rutas con id | `404` |
  | Barridos de aislamiento y de permisos (T-B801/T-B802 de 001) para las 5 rutas | como en T-002-B403 |
  | Test de rutas contra el contrato | las 5 operaciones salen de `pendingOperations` |
- **Green**: pasa la tabla.

**T-002-B504 — Implementar los handlers de categorías** con `writeSettingsError` (plan §9.2, DD-19):
sin casos para errores de `platform/db`; la categoría que no existe la traduce el servicio
(`LockCategory` sin fila → `ErrNotFound`).

**Checkpoint Fase 5**: `make check` en verde + prueba independiente.

---

### Fase 6 — Historia 4: Catálogo de productos y servicios (P2)

**Objetivo**: el Administrador gestiona ítems con unidad y precio de referencia opcional en
centavos y moneda; editar es parcial y seguro ante ediciones concurrentes; archivar los saca de la
lista activa.

**Prueba independiente**: con `curl`: crear "Portón corredizo" (unidad, USD 4.500,00 →
`amount_cents: 450000`), cambiarle solo el precio, archivarlo y verlo solo con
`include_archived=true`; un `amount_cents` con decimales responde `400`.

**T-002-B601 [T] — Servicio de catálogo** · Historia 4 (1, 3), FR-005, P-9, DD-9, DD-15, INV-7,
INV-13, ADR-029
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `CreateCatalogItem` sin precio, `square_meter` | ok; `ReferencePrice` nil; `catalog_item.created {unit: square_meter}` |
  | `CreateCatalogItem` con `{AmountCents: 123456, Currency: USD}` | guardado exacto (`reference_price_cents` 123456, `USD`) |
  | `CreateCatalogItem` con 9007199254740992 | `FieldErrors{"reference_price.amount_cents": invalid_value}` |
  | `CreateCatalogItem` `other` sin `UnitLabel` / `hour` con `UnitLabel` | `FieldErrors{unit_label: required}` / ok con `UnitLabel` nil |
  | `CreateCatalogItem` con descripción `""` | `Description` nil |
  | Dos ítems con el mismo nombre | ok los dos |
  | `UpdateCatalogItem` solo nombre | solo cambia el nombre; `catalog_item.updated {fields: [name]}` |
  | `UpdateCatalogItem` `Description` presente y nil / `ReferencePrice` presente y nil | se borran; `fields` las nombra |
  | `UpdateCatalogItem` precio `{0, ARS}` | guardado 0 (precio válido, no "sin precio") |
  | `UpdateCatalogItem` `unit` de `other` a `unit` | `unit_label` se borra; `fields: [unit, unit_label]` |
  | `UpdateCatalogItem` `unit` de `hour` a `other` sin `UnitLabel` | `FieldErrors{unit_label: required}` |
  | `UpdateCatalogItem` con los valores actuales | sin `UPDATE`, sin auditoría, `updated_at` igual |
  | `UpdateCatalogItem` sin ningún campo presente | `ErrMalformedChanges` |
  | **Concurrencia**: dos `UpdateCatalogItem` en paralelo (uno el nombre, otro el precio). Mecanismo E: `T_admin` retiene `LockCatalogItem`; 2 bloqueados; `ROLLBACK` | se guardan **los dos** cambios; dos auditorías. Mutación: leer sin lock y reescribir todas las columnas → uno pisa al otro → falla |
  | `ArchiveCatalogItem` / otra vez / `RestoreCatalogItem` / otra vez | archivado con auditoría / sin auditoría / activo con auditoría / sin auditoría |
  | Ítem archivado | `GetCatalogItem` ok; `UpdateCatalogItem` ok; fuera de la lista por defecto |
  | Id de otra empresa / inexistente | `ErrNotFound` |
  | Escrituras como operador | `authz.ErrForbidden` |
  Nota (2026-11-18): la fila original pedía `ErrMalformedChanges` con `Name` o `Unit` presentes y nulos,
  pero `Patch[string]` y `Patch[Unit]` no pueden llevar `null`. Por plan §9.1 un `null` donde no se admite
  es `400 malformed_request` al decodificar, como en etapas y categorías (`optional[T]`); lo cubre
  T-002-B603 (`{"name": null}` → `400`) y el servicio prueba en su lugar el `PATCH` sin campos.
- **Green**: pasa la tabla. (Historia 4.2, "cambiar el precio no modifica presupuestos", se verifica
  en 005: 002 no tiene presupuestos.)

**T-002-B602 — Implementar los casos de uso del catálogo** (`catalog.go`, `Patch[T]`; queries
`ListCatalogItems`, `GetCatalogItem`, `InsertCatalogItem`, `LockCatalogItem`,
`UpdateCatalogItemFields`, `SetCatalogItemArchived`).

**T-002-B603 [T] — Endpoints del catálogo** · contrato, ADR-029
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | `POST /catalog-items` válido con y sin `reference_price` | `201`; `amount_cents` sale como entero JSON (sin decimales ni exponente) |
  | `amount_cents: 1.5` / `"100"` / `9223372036854775808` (no entra en `int64`) | `400 malformed_request` |
  | `amount_cents: 9007199254740992` | `422` (`reference_price.amount_cents`, `invalid_value`) |
  | `reference_price` sin `amount_cents` / `amount_cents: 0` | `422` (`reference_price.amount_cents`, `required`) / `201` con precio cero (la falta del importe nunca se lee como 0) |
  | `currency: "EUR"` / `reference_price` sin `currency` | `422` (`reference_price.currency`, `invalid_value` / `required`) |
  | `unit: "other"` sin `unit_label` | `422` (`unit_label`, `required`) |
  | `PATCH` con `{"reference_price": null}` / `{"name": null}` / `{}` | `200` sin precio / `400` / `400` |
  | `GET /catalog-items/{id}` de un archivado / de otra empresa | `200` / `404` |
  | `GET /catalog-items?include_archived=maybe` | `400` |
  | `POST …/archive` y `…/restore` | `200` (idempotentes) |
  | Barridos de aislamiento y de permisos para las 6 rutas | como en T-002-B403 |
  | Test de rutas contra el contrato | las 6 operaciones salen de `pendingOperations` |
- **Green**: pasa la tabla.

**T-002-B604 — Implementar los handlers del catálogo** (DTO de `Money` con campos puntero para
distinguir faltante de cero; nunca `float64` en la decodificación). Errores con `writeSettingsError`,
sin casos para errores de `platform/db` (DD-19): `GetCatalogItem` y `LockCatalogItem` sin fila los
traduce el servicio a `ErrNotFound`.

**Checkpoint Fase 6**: `make check` en verde + prueba independiente.

---

### Fase 7 — Historias 6 y 2: Condiciones comerciales y nombres personalizados (P2, P3)

**Objetivo**: el Administrador define la validez y las condiciones por defecto (texto libre) de los
presupuestos y los nombres de Proyecto, Cliente y Presupuesto con su género; cualquier usuario los
lee.

**Prueba independiente**: con `curl`: `PUT /settings/labels` con Proyecto → "Obra"/"Obras"
femenino; `GET /settings/labels` como Operador lo devuelve; `PUT /settings/quote-defaults` con
30 días y condiciones vacías guarda `terms: null`.

**T-002-B701 [T] — Servicio de nombres y condiciones** · Historias 2 y 6, FR-002, FR-007, P-3,
P-10, DD-10, DD-15, DD-19, INV-1, INV-13
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `GetLabels` de una empresa recién registrada | los valores por defecto de la plantilla |
  | `ReplaceLabels` con `project = {Obra, Obras, feminine}` | guardado; `settings.labels_updated {entities: [project]}` |
  | `ReplaceLabels` con los valores actuales | sin `UPDATE` ni auditoría |
  | `ReplaceLabels` con un singular vacío / de 41 caracteres / género `neutral` | `FieldErrors` con `project.singular` `required` / `too_long` / `project.gender` `invalid_value` |
  | `GetQuoteDefaults` de `generic` / de `aluminum_carpentry` | `{15, nil}` / `{15, condiciones de la plantilla}` |
  | `ReplaceQuoteDefaults` `{30, "Seña del 50 %"}` | guardado como texto, sin interpretar; `settings.quote_defaults_updated {fields: [validity_days, terms]}` |
  | `ReplaceQuoteDefaults` con `terms` `"   "` | `terms` nil |
  | `ReplaceQuoteDefaults` con `validity_days` 0 | `FieldErrors{validity_days: invalid_value}` |
  | Escrituras como operador | `authz.ErrForbidden` |
  | Empresa sin fila de `tenant_settings` (borrada con `pgtest.SuperuserPool`, como T-002-B405): `GetLabels`, `GetQuoteDefaults`, `ReplaceLabels` y `ReplaceQuoteDefaults` | `ErrTenantSettingsMissing` en las cuatro; `errors.Is` con `ErrNotFound` y con `db.ErrNotFound` falsos; sin escritura ni auditoría (DD-19) |
  | **Concurrencia**: `ReplaceLabels` y `DeleteStage` de la misma empresa en paralelo (mismo lock, mecanismo E) | las dos confirman, una después de la otra; sin `40P01` |
- **Green**: pasa la tabla.

**T-002-B702 — Implementar los casos de uso de nombres y condiciones** (`preferences.go`; queries
`GetTenantSettings`, `UpdateLabels`, `UpdateQuoteDefaults`, con el lock primero a través de
`lockTenantSettings`, nunca con la query directa; la lectura de la fila pasa por un único helper junto
a `lockTenantSettings` que traduce la falta de fila al mismo `ErrTenantSettingsMissing`, DD-19).

**T-002-B703 [T] — Endpoints de nombres y condiciones** · contrato, FR-008, DD-19
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | `GET` de los dos recursos como admin y como operador | `200` |
  | `PUT /settings/labels` sin `customer` | `422` (`customer`, `required`) |
  | `PUT /settings/labels` con un campo desconocido | `400` |
  | `PUT /settings/quote-defaults` con `terms: null` / `validity_days: "30"` / `validity_days: 400` | `200` / `400` / `422` |
  | Las 4 rutas con la empresa sin fila de `tenant_settings` | `500 internal` y una línea `ERROR` `"event":"settings_row_missing"` por request (logger sobre un buffer, como T-002-B405) |
  | Barridos de aislamiento y de permisos para las 4 rutas | como en T-002-B403 (no tienen id: el barrido verifica que A nunca lee ni escribe la fila de B) |
  | Test de rutas contra el contrato | las 4 operaciones salen de `pendingOperations` (queda vacía) |
- **Green**: pasa la tabla.

**T-002-B704 — Implementar los handlers de nombres y condiciones** con `writeSettingsError`: el caso
de `ErrTenantSettingsMissing` ya existe (DD-19); sin casos nuevos ni para errores de `platform/db`.

**Checkpoint Fase 7**: `make check` en verde + prueba independiente.

---

### Fase 8 — SC-001 de punta a punta y cierre

**Objetivo**: demostrar que una empresa de otro rubro queda configurada solo con la API, sin código
específico; dejar la documentación viva al día.

**Prueba independiente**: el escenario de T-002-B801 en verde.

**T-002-B801 [T] — Escenario "herrería" solo con la API** · SC-001, FR-001 a FR-008, INV-9, R-9
- **Red** (HTTP de punta a punta con `apitest`, un solo test):

  | Paso | Esperado |
  |---|---|
  | Registro con `generic` | `201` |
  | `PUT /settings/labels` con Proyecto → "Trabajo"/"Trabajos" masculino | `200` |
  | Renombrar "En curso" → "En taller"; crear "Colocación" `open` en la posición 4; cambiar colores; mover "Aprobado" | `GET /stages` devuelve el orden y los valores esperados exactos |
  | Crear categorías "Hierros", "Pintura" y "Electrodos" de egreso; archivar "Alquiler" | lista por defecto exacta |
  | Crear "Reja de ventana" (`square_meter`, sin precio), "Portón corredizo" (`unit`, USD 450000) y "Soldadura" (`other`, "jornada", ARS 2500000) | lista exacta |
  | `PUT /settings/quote-defaults` | `200` |
  | Un Operador invitado (flujo de 001) lee los seis `GET` / intenta cualquier escritura | `200` / `403` |
  | `pendingOperations` | vacía (y se borra la lista del test) |
- **Green**: pasa la tabla, sin ningún cambio de código de producción en esta tarea.

**T-002-B802 — Documentación viva** (plan §16, §17): términos de §17 del plan en
`docs/glosario.md`; en `docs/modelo-dominio.md` ("Configuración por empresa"), la etapa inicial, las
categorías de sistema por clave y el precio opcional del catálogo; estado de la implementación en el
plan y en esta sección; las vistas de `docs/diagramas/` que listen módulos o tablas, según el
procedimiento de `docs/diagramas/README.md`.

**Checkpoint Fase 8**: `make check` en verde.

---

### Trazabilidad

| Requisito / criterio / decisión | Tareas |
|---|---|
| FR-001 Etapas ordenadas con tipo y color | T-002-B101, T-002-B301, T-002-B401..B404 |
| FR-002 Nombres personalizados | T-002-B101, T-002-B301, T-002-B701..B704 |
| FR-003 Categorías: crear, renombrar, archivar, restaurar | T-002-B101, T-002-B501..B504 |
| FR-004 Categorías de sistema | T-002-B101, T-002-B301, T-002-B305, T-002-B501 |
| FR-005 Catálogo con unidad, precio y moneda | T-002-B101, T-002-B301, T-002-B601..B604 |
| FR-006 Plantillas de rubro | T-002-B303..B307 |
| FR-007 Condiciones y validez por defecto | T-002-B101, T-002-B301, T-002-B701..B704 |
| FR-008 Lectura para todos, escritura solo Administrador | T-002-B403, B503, B603, B703, T-002-B801 |
| Historia 1 (1, 2, 4, 5) / (3, P-2) | T-002-B401, T-002-B403 / T-002-B401 (eliminar); mover proyectos: spec 004 |
| Historia 2 | T-002-B701, T-002-B703 |
| Historia 3 (1 a 4) | T-002-B501, T-002-B503 |
| Historia 4 (1, 3) / (2) | T-002-B601, T-002-B603 / spec 005 |
| Historia 6 | T-002-B701, T-002-B703 |
| Historia 1.1 de 001 (precarga de la plantilla) | T-002-B305 |
| SC-001 | T-002-B801 |
| SC-002 de 001 (0 accesos cruzados) en las rutas nuevas | T-002-B101 (base), T-002-B403, B503, B603, B703 (HTTP) |
| INV-1 | T-002-B101, T-002-B305; reacción a su violación (DD-19): T-002-B405, T-002-B701, T-002-B703 |
| INV-2 | T-002-B301, T-002-B401 |
| INV-3, INV-5 | T-002-B101 |
| INV-4 | T-002-B101, T-002-B305, T-002-B501 |
| INV-6 | T-002-B101, T-002-B401, T-002-B501 |
| INV-7 / ADR-029 | T-002-B101, T-002-B201, T-002-B301, T-002-B601, T-002-B603 |
| INV-8 | T-002-B103, T-002-B401, T-002-B501, T-002-B601 |
| INV-9 | T-002-B303, T-002-B801 |
| INV-10 / DD-3 / DD-33 R-b y R-c de 001 (incluida la retención absoluta p95 < 140 ms) | T-002-B305, T-002-B307 |
| INV-11 / DD-11 | T-002-B401, B403, B501, B503, B601, B603, B701, B703, T-002-B801 |
| INV-12 / DD-14 | Filas de auditoría de T-002-B401, B501, B601, B701 |
| INV-13 / DD-15 | T-002-B401, B501, B601, B701 |
| DD-4 *backfill* | T-002-B101 |
| DD-12 / DD-13 contratos, `name_taken` y resolución de `$ref` | T-002-B201..B204, T-002-F001 (frontend, misma rama que T-002-B202) |
| DD-19 fila de configuración que falta (`ErrTenantSettingsMissing`, `settings_row_missing`; hallazgo P3 de la revisión de Codex del PR #64) | T-002-B405, T-002-B406, T-002-B701, T-002-B702, T-002-B703 |
| ADR-028 | T-002-B101, T-002-B401 (borrado lógico), T-002-B501 |
| DD-1 fronteras | T-002-B103, T-002-B205 |

---

## Frontend

Autor: `frontend-architect`. Implementa: `frontend-developer`, **una fase por invocación**, en modo
completo (`.claude/dev-mode`). Diseño: [`ui.md`](ui.md) · ADR-030 (*Accepted*, 2026-10-26) · ADR-015
a ADR-023 y ADR-027 de 001.

### Estado (2026-12-04)

**Fase F1 completa (2026-11-25)**: T-002-F101 (#75, `b70e0e6`), T-002-F102 (#76, `2a57ead`) y
T-002-F103 (#77, `d43740c`) en `main`, cada una con "merge OK" de Codex. Ajustes de las revisiones:
T-002-F102 suma filas cerca de 2^53 − 1 en el parseo y en el formato porque la mutación a punto flotante
sobrevivía con las originales; T-002-F103 suma `returnFocusRef` a `FormDialog` y
`BlockedActionDialog` (`ui.md` §16.1: abiertos desde un ítem del menú `[⋮]`, que se desmonta, el foco
vuelve al `[⋮]` de la fila). S-F2 en Node 26.8.1 local: "ARS 4.500,00"; la validación en Chromium y
WebKit queda para las E2E de las pantallas con precios. Con T-002-F103 llegó también #74 (`d65a4ee`):
tres tests de 001 llegaban al shell sin atender `/tenant` ni `/me` autenticado y fallaban con Node 26.
Checkpoint cumplido el 2026-11-25: `npm run check` en verde en `main`, E2E en Chromium en los dos grupos
del CI contra el binario con HTTPS y una base nueva (las filas de geometría de T-002-F103 incluidas) y
capturas a 375 px: radios de Registro redondos, "+ Invitar" de 44 px, el menú de acciones de Usuarios
dentro del viewport con el texto que salta y "Datos de la empresa" y "Usuarios" separados. Para el
rediseño (no bloquea): el menú de acciones queda pegado a los bordes y tapa la barra inferior.

**Pendiente de 001 (2026-11-25, no bloquea)**: los esquemas Zod de 001 recortan con `z.string().trim()`
(`String.prototype.trim`), y el servidor recorta con `strings.TrimSpace` de Go: difieren en U+0085 y
U+FEFF. Ejemplo (revisión 2 de Codex del PR #78): un `company_name` que es solo U+0085 pasa la validación
del registro y el servidor lo rechaza con `required`. 002 recorta con `lib/trimSpace.ts` (T-002-F201,
`028d887`); alinear 001 queda como tarea aparte (decisión del usuario: anotarlo y seguir).

**Fase F2 completa (2026-12-01)**: T-002-F201 (#78, `028d887`) y T-002-F202 (#79, `a89fee2`) en
`main`, cada una con "merge OK" de Codex (la revisión 4 del #79, corta y solo del foco, sin hallazgos de
código). Ajustes de las revisiones: T-002-F201 recorta con `lib/trimSpace.ts` (el conjunto de
`unicode.IsSpace` de Go); T-002-F202 suma la altura máxima y el scroll del `DialogContent` compartido
(E2E `dialog-viewport.spec.ts`, que llega a «Cancelar» solo con Tab), el destino del foco elegido cuando
el `DELETE` sale de la cola (`onSend`), y la lista no confirmada (DD-F15, BR-F15, INV-F12: aviso con
"Reintentar" y acciones que dependen del orden deshabilitadas si la relectura falla) con
`useFocusHandoff` siguiendo la pertenencia del foco por eventos. Con el #79 llegó también #80
(`900778f`): dependencias del frontend actualizadas por advisories de `npm audit` del 2026-12-01.
Checkpoint cumplido: `npm run check` en verde, los seis checks del CI (Playwright incluido) y la prueba
independiente con teclado contra el backend (2026-11-25). Conocido (no bloquea): dos tests de
`StagesPage.test.tsx` ("counts an emoji…", "marks the name as taken…") pueden pasar el timeout con la
máquina cargada; en el CI pasan.

**Fase F3 completa (2026-12-02)**: T-002-F301 (#81, `430941a`) y T-002-F302 (#82, `69cec02`) en
`main`, cada una con "merge OK" de Codex. Ajustes de las revisiones: T-002-F301 lleva
`categoryTypeLabels` a la firma `{ one, section }` de `ui.md` §16.3. Antes de implementar T-002-F302,
el `frontend-developer` encontró en categorías el caso de la lista no confirmada de etapas. Se resolvió
con DD-F16, BR-F16, INV-F13 y RF-11: la condición, compartida en `api/listConfirmation.ts`; el chequeo de
nombre repetido que no bloquea sin lista confirmada; y el destino del foco elegido con la primera lista
confirmada. En el mismo PR, "Editar etapa" deja de bloquear en el cliente el nombre repetido y las
reglas del pipeline con la lista de etapas no confirmada (`StageSchemaContext.listConfirmed`). El
implementador ajustó el paso 2 de §14.3: el destino pendiente se reemplaza al mandar la acción. La
revisión 1 del #82 pidió cambios solo porque Playwright falló al descargar la imagen de MinIO; el rerun
pasó. Checkpoint cumplido: `npm run check` en verde, los seis checks del CI y la prueba independiente
en Chromium contra el binario con HTTPS (2026-12-01): el foco va a
«Flete» tras archivar «Combustible» y a "+ Agregar" de Egresos tras restaurarla con Archivadas vacía;
tras un restaurar rechazado por nombre repetido, vuelve a su `[⋮]`.

**Fase F4 completa (2026-12-03)**: T-002-F401 (#83, `8b81eca`) y T-002-F402 (#84, `836c807`) en
`main`, cada una con "merge OK" de Codex. T-002-F401 corrige dos celdas de `ui.md` §14.5. Antes de
T-002-F402 se extendió INV-F13 al catálogo (DD-F17, RF-12, §15.6): `usePendingFocus` compartido con
categorías; con Archivados vacía, el foco va a «+ Nuevo ítem»; «Restaurar» sigue activo con la lista no
confirmada porque restaurar es idempotente; «Restaurar» y «Archivar ítem» usan `aria-disabled` mientras
esperan. Las revisiones del #84 llevaron a una cola de escrituras por ítem (`inItemQueue`, un `WeakMap`
por `QueryClient`): no se solapan escrituras de S-17, ni al salir y volver a entrar; "Guardar ítem" se
deshabilita mientras archiva, y el texto de progreso se mantiene al reabrir S-17. El usuario rechazó
releer el ítem al entrar desde una lista confirmada (anotado en RF-12). Hubo cinco vueltas de revisión,
por encima del máximo de tres, autorizadas por el usuario. Checkpoint cumplido: `npm run check` en
verde, los seis checks del CI y la prueba independiente en Chromium contra el binario con HTTPS
(2026-12-03): "USD 4.500,00 por unidad", "ARS 25.000,00 por jornada", "Por unidad · Sin precio de
referencia", archivar y restaurar desde la lista (foco en «+ Nuevo ítem» con Archivados vacía) y
"4500.50" guardado como "USD 4.500,50 por unidad". Pendiente para las pruebas manuales: el teclado
numérico de un celular real.

**Fase F5 completa (2026-12-03)**: T-002-F501 (#85, `41deaef`) y T-002-F502 (#86, `d87af9a`) en
`main`, cada una con "merge OK" de Codex. T-002-F501 agregó en el shell un pestillo (`namesSettled`):
`<main>` espera solo la primera lectura de nombres, para cortar un bucle con `retryOnMount` y no perder
un formulario si una relectura falla (`ui.md` §9.3). La revisión 1 del #85 pidió medir el largo de los
nombres antes de recortar; se rechazó con argumento (todos los esquemas de 002 miden y mandan el valor
recortado) y Codex lo aceptó en la revisión 2: `toLabelsUpdate` y `toQuoteDefaultsUpdate` mandan los
valores recortados. En el #85 el CI falló por requests que escapaban de MSW 3 a la red cuando un test
abortaba en el cleanup una respuesta retenida (`delay('infinite')`); los tests que retienen una
respuesta usan `gate()` y lo liberan en un `finally`, y ya no queda ningún `delay('infinite')`. El
usuario aprobó las ayudas de "Cliente" ("Persona o empresa a la que le vendés.") y "Presupuesto"
("Propuesta de precio que le hacés a un cliente.") en S-18, que §14.6 no fijaba. Menor de Codex
pendiente: el *skeleton* "Cargando los nombres" de S-18 no tiene test (en una carga normal no se ve,
porque el shell espera los nombres). Checkpoint cumplido: `npm run check` en verde, los seis checks
del CI y la prueba independiente en Chromium contra el binario con HTTPS (2026-12-03): renombrar
Proyecto y Presupuesto cambia Ajustes, Etapas y Datos de la empresa sin recargar; al recargar `/` no
aparecen los nombres por defecto; 30 días y un texto de condiciones, vistos en solo lectura por un
Operador; con `/settings/labels` cortado la app arranca con los nombres por defecto. Para el
rediseño: a 375 px el toast queda tapado por la barra inferior.

**Fase F6 (2026-12-04; falta T-002-F603)**: T-002-F601 (#87, `bb8905a`), T-002-F602 (#88, `daff3bd`)
y T-002-F604 (#89, `df14e0d`) en `main`, cada una con "merge OK" de Codex, salvo la última vuelta del
#89 (ver abajo). T-002-F601 recorre la herrería de punta a punta sin cambios de producción; "Sin
permiso" es el nombre del estado del guard de 001, cuyo texto es "No tenés acceso a esta sección", y
el E2E comprueba que no aparezca ninguno de los dos. T-002-F602 encontró desbordes con textos largos
sin espacios y los corrigió en los diálogos compartidos y en S-19 (`ui.md` §18, "Textos sin
espacios"); el enlace "Volver al inicio" de la pantalla de acceso de 001 (18 px, hallazgo 4 de T-F705)
queda sin medir, para el rediseño. Los E2E de configuración corren en el CI en un tercer grupo de
Playwright tras un `restart`, por el límite de registros por IP (el comentario de `ci.yml` tiene la
cuenta). T-002-F604: NFR-F1 y NFR-F2 cumplen; NFR-F6 no cumple (619 ms tras el paso 1 de DD-F18) y
queda como riesgo aceptado hasta 005 por decisión del usuario; el colector de performance mide `/` con
sesión (en CI, p75 1965 ms). El #89 tuvo cinco vueltas: las cuatro de Codex (la cuarta autorizada por
el usuario por encima del máximo de tres) y un último arreglo de la limpieza del colector (escalar a
`SIGKILL`) que, por decisión del usuario, revisó el orquestador y se mergeó sin otra vuelta de Codex. WebKit: el job del CI
por `workflow_dispatch` pasó sobre la rama del #89 (runs `47346016804` y `47352846724`: E2E en WebKit,
Lighthouse con sesión y el validador de la evidencia). Pendiente para cerrar la fase: **T-002-F603**,
la verificación manual de accesibilidad, que hace el usuario al final con las pruebas manuales (no
bloquea el resto). Menores que quedan: el *skeleton* de S-18 sin test (de F5) y los dos tests de
`StagesPage.test.tsx` que fallan a veces por tiempo bajo carga ("counts an emoji…" y "marks the name
as taken…").

**Aprobado (2026-10-26)** junto con `ui.md`: el usuario aprobó P-F1 a P-F4 con las opciones
recomendadas ("ok sigamos con la recomendacion"; `ui.md` §24) y ADR-030 pasó a *Accepted*. Ninguna
fase empezada. Se empieza por **T-002-F001**, que va en la rama única de T-002-B201 y T-002-B202
(Fase 2 del backend). H-1 está resuelto del lado del backend (`ui.md` §25).

Registro de lo aprobado:

| Fecha | Aprobado | Efecto en esta sección |
|---|---|---|
| 2026-10-26 | P-F1: reordenar etapas sin arrastre ("Subir", "Bajar", "Mover a…") | T-002-F202 tal como está |
| 2026-10-26 | P-F2: corregir en los componentes compartidos los hallazgos 1, 2 y 3 de T-F705 de 001 | Entran en T-002-F103 (`ui.md` DD-F13) |
| 2026-10-26 | P-F3: separación ≥ 8 px en las listas nuevas y en Ajustes (NFR-F07 de 001 sin cambios) | T-002-F103 (`SettingsLinkList`) |
| 2026-10-26 | P-F4: los datos sembrados no se renombran solos | T-002-F502 (aclaración en S-18) |

Cambios posteriores a la aprobación (no cambian lo aprobado):

| Fecha | Origen | Efecto en esta sección |
|---|---|---|
| 2026-10-26 | Revisión 1 de Codex del PR #49: dos movimientos seguidos en filas distintas mandaban el segundo con una posición calculada sobre la lista vieja | `ui.md` DD-F14, BR-F14 e INV-F11: mientras hay una escritura de etapas pendiente, "Subir", "Bajar", "Mover a otra posición…" y el envío de "Nueva etapa" quedan deshabilitados. T-002-F202 suma las filas de movimientos seguidos y la cola cambia de caso; T-002-F103 suma `submitBlockedReason` en `FormDialog`; T-002-F603 suma la verificación con lector de pantalla (S-F6). P-F1 sin cambios |
| 2026-12-01 | Revisión 2 de Codex del PR #79: con el `POST` de una etapa confirmado y la relectura fallida, la pantalla seguía con la lista vieja y "Eliminar" elegía el foco sobre ella (lo mismo "Subir", "Bajar", "Mover a…" y la posición de "Nueva etapa"); y el E2E del diálogo llegaba a "Cancelar" con `focus()` y su comentario prometía teclado y tacto | Decisión del usuario: opción "Lista no confirmada". `ui.md` DD-F15, BR-F15, INV-F12 y S-F8 (cambian BR-F14, INV-F6, INV-F11 y DD-F14): aviso "No pudimos actualizar las etapas." con "Reintentar", acciones que dependen del orden deshabilitadas y la cola que no deja salir crear, mover ni eliminar con esa lista. T-002-F202 suma "Red — lista no confirmada", "Red — E2E del diálogo en un viewport bajo" (recorrido con Tab, comentario sin tacto), Green y Refactor; T-002-F603 suma la lista no confirmada y el desplazamiento táctil del diálogo |
| 2026-12-01 | Durante T-002-F302, antes de implementar: el `frontend-developer` frenó la tarea. Si falla la relectura que sigue a una escritura de categorías, la lista vieja bloqueaba sin request un alta que el servidor acepta (escenario A: «Combustible» archivada que sigue a la vista como activa) y el foco tras archivar podía ir a una fila ya archivada que después desaparecía (escenario B: foco en `<body>`, rompe INV-F6) | Decisión del usuario: "solución mínima", sin texto visible nuevo. `ui.md` DD-F16, BR-F16, INV-F13 y RF-11 (cambian INV-F6, INV-F12, S-F8, §11, §13.1, §14.3, §16, §17.1, §18 y §27; nueva §15.5). T-002-F302 suma "Red — lista de categorías no confirmada" y "Red — condición compartida y destino del foco", y cambian Green y Refactor: `api/listConfirmation.ts` (la condición de DD-F15 por clave de query; etapas pasa a usarla sin cambiar su comportamiento), las mutaciones de categorías esperan su relectura y `focusTargetAfterRemoval` suma `remainingIds`. En el mismo PR (decisión del usuario), seguimiento de T-002-F202: con la lista de etapas no confirmada, "Editar etapa" no chequea el nombre repetido en el cliente (`ui.md` BR-F15, punto 3); T-002-F302 suma "Red — seguimiento de T-002-F202" y una línea en Green. También en el mismo PR, el tipo: con la lista de etapas no confirmada, "Editar etapa" no evalúa en el cliente las reglas del pipeline (`ui.md` BR-F3 y BR-F15, punto 3); el seguimiento suma sus filas y `checkTakenName` pasa a ser `listConfirmed` |
| 2026-12-02 | Decisión del usuario antes de T-002-F402: extender INV-F13 al catálogo, con el criterio de DD-F16 (sin texto visible nuevo). En S-15, con la relectura fallida tras "Restaurar", dos restauraciones seguidas mandaban el foco a una tarjeta que desaparecía con la lista nueva (`<body>`, rompe INV-F6) | `ui.md` DD-F17 y RF-12 (cambian INV-F6, INV-F9, INV-F13, S-F8, §11, §14.4, §14.5, §16, §18, §20 y §27; nueva §15.6). T-002-F402 suma "Red — lista de ítems no confirmada", con restauraciones seguidas, relectura fallida, foco nunca en `<body>`, sembrado de S-17, base del `PATCH` y mutaciones que esperan su relectura con la clave exacta. Suma además filas en "Red", y cambian Green y Refactor: el destino de foco pendiente sale de `CategoriesPage` a `usePendingFocus`, sin cambiar S-14 |
| 2026-12-04 | T-002-F604 encontró dos cosas. Con 1.000 ítems, la lista del catálogo tarda 780 ms de render tras la respuesta con CPU 4x, y NFR-F6 pide 500 ms. Y el colector de CI mide `/` sin sesión, así que nunca ejercita la espera de nombres (NFR-F2) | Decisiones del usuario: (1) NFR-F6 se mide como render tras la respuesta, p75, CPU 4x, recorrido desde Ajustes; el tiempo desde el clic se informa sin objetivo. (2) "Optimizar el render" sin cambio visible, por pasos y con traza. Paso 1: traza de diagnóstico y caché del formateador por moneda. Paso 2: el `<a>` nativo con navegación delegada, solo si la traza muestra que `Link` pesa lo suficiente (criterio de DD-F18). Si sigue arriba de 500 ms, el riesgo queda aceptado hasta 005; no se pagina, y `content-visibility` queda descartado. `ui.md` DD-F18, INV-F14, S-F9 y RF-13; cambian NFR-F2, NFR-F6, RF-8, §16.4, §21 y §27. Si se aplica el paso 2, en ese mismo cambio se suman INV-F15 y se cambian §14.4, §16.3, §16.4, §20 y §27. T-002-F604 pasa a `[T]`, con el paso 1 (Red, Green y medición), el colector con sesión (Red y Green), el paso 2 condicional (Red, Green y medición), Refactor y checkpoint |

### Convenciones de esta sección

Rigen las de la sección Frontend de [`tasks.md` de 001](../001-empresas-usuarios/tasks.md)
("Convenciones de esta sección"): `[T]` con Red que falla por la razón correcta; **se prueba lo que
el usuario percibe** (consultas por rol y nombre accesible, nunca por clase ni por estado interno);
pantallas con el árbol de rutas real (`createMemoryRouter`), un `QueryClient` nuevo por test y la red
con MSW (`onUnhandledRequest: 'error'`); handlers y fixtures tipados con los tipos generados y con
datos ficticios; **nombres por funcionalidad**, nunca por fase o tarea; versiones y clasificación de
dependencias como en 001 (002 no agrega dependencias). Además:

- **Identificadores** (plan DD-17): `T-002-Fnnn`. En el código:
  `// T-002-F202 (002/INV-F3): stage writes leave one at a time.` Las decisiones e invariantes de 002
  se citan `002/DD-F5`, `002/INV-F3`; las de 001, sin prefijo.
- **Una tarea por rama.** Cada tarea `[T]` incluye su implementación: Red → Green → Refactor en la
  misma rama, con nombre por funcionalidad desde `main` (p. ej. `feat/002-stages-screen`). Las ramas
  de una fase se mergean antes de empezar la siguiente. Excepción: **T-002-F001 va en la rama única
  de T-002-B201 y T-002-B202** (convención de la sección Backend).
- **Rutas del backend**: una fase que consume una ruta de 002 se puede desarrollar y probar con MSW
  antes, pero se **mergea** después de que su fase del backend está en `main` (tabla de dependencias).
- **Archivos de test por funcionalidad**: `lib/money.test.ts`, `lib/terminology.test.ts`,
  `lib/textLength.test.ts`, `lib/removalFocus.test.ts`, `features/configuration/stages/pipeline.test.ts`,
  `StagesPage.test.tsx`, `StagesOrder.test.tsx` (la cola de etapas, los movimientos seguidos y la lista
  no confirmada),
  `CategoriesPage.test.tsx` (incluida la lista de categorías no confirmada),
  `api/listConfirmation.test.ts` (la condición de lista no confirmada, compartida),
  `catalog/schemas.test.ts`, `CatalogPage.test.tsx` (incluida la lista de ítems no confirmada),
  `CatalogItemPage.test.tsx`, `web/scripts/validate-performance-evidence.test.mjs` (el validador de
  la evidencia de performance, entorno `node`), `useListLinkNavigation.test.tsx` (solo si se aplica
  el paso 2 de DD-F18 en T-002-F604), `LabelsPage.test.tsx`, `QuoteDefaultsPage.test.tsx`,
  `app/terminologyLoading.test.tsx`, `test/terminologyLiterals.test.ts`; E2E en
  `web/e2e/company-configuration.spec.ts`, `web/e2e/configuration-accessibility.spec.ts` y
  `web/e2e/dialog-viewport.spec.ts` (el diálogo compartido en un viewport bajo).
- **Qué se sustituye y qué no**: la tabla de 001 sin cambios. La red con MSW; nunca hooks de datos,
  `QueryClient`, router, React Hook Form, Zod ni Radix. Las funciones puras nuevas
  (`pipeline.ts`, `money.ts`, `terminology.ts`, `removalFocus.ts`) se usan **reales** en los tests de
  pantalla. Nada nuevo se sustituye.
- **Fixtures** (`src/test/configuration.ts`): empresa "Genérico" con las etapas Presupuesto (`open`,
  `blue`), Aprobado (`open`, `teal`), En curso (`open`, `yellow`), Finalizado (`won`, `green`) y
  Perdido (`lost`, `gray`); las 5 categorías de sistema, "Otros ingresos" y 7 de egreso; sin ítems;
  nombres por defecto; validez 15 y sin condiciones. Variante "renombrada": Proyecto → "Obra"/"Obras"
  femenino, Cliente → "Comitente"/"Comitentes" masculino, Presupuesto → "Cotización"/"Cotizaciones"
  femenino. Variante "cuatro etapas" (para los movimientos seguidos): Presupuesto, Aprobado y En curso
  (`open`) y Finalizado (`won`), sin Perdido. Sesión de Administrador y de Operador.

### Comandos de validación

Los de 001, sin comandos nuevos: `npm run gen:api`, `npm run lint` (incluye la verificación de los
generados), `npm run typecheck`, `npm test`, `npm run build`, **`npm run check` (checkpoint de cada
fase)**, `npm run e2e`, `make web-check` y `make check-all`. `make check` corre solo el backend; el typecheck y los tests
del frontend los corre `make web-check`, y `make check-all` corre los dos (sección Backend,
"Comandos de validación").

### Dependencias con el backend

| Fase | Para mergear necesita en `main` | La prueba independiente necesita | Hallazgos |
|---|---|---|---|
| F0 | — (va en la rama única de T-002-B201 y T-002-B202) | — | H-1 **resuelto (2026-10-26)**: T-002-B202 nombra a T-002-F001 en la misma rama, y el punto 1 del checkpoint de la Fase 2 exige `make check-all`, con el typecheck y los tests del frontend (`ui.md` §25) |
| F1 | Checkpoint de la Fase 2 del backend completo: contrato de 001 v0.6.0 (`002.ts` referencia su `Money`) y cero `$ref` sin resolver en el contrato de 002 (T-002-B203) | Backend de 001 | — |
| F2 | Fase 4 (rutas de etapas) | Fases 3 y 4 (empresa sembrada y etapas) | — |
| F3 | Fase 5 (categorías) | Fase 5 | — |
| F4 | Fase 6 (catálogo) | Fase 6 | — |
| F5 | Fase 7 (nombres y condiciones) | Fase 7 | H-2 (rutas con punto en `FieldError.field`): **resuelto (2026-10-27)** en el contrato de 002 |
| F6 | Fase 8 (`pendingOperations` vacía) | Backend de 002 completo | — |

---

### Fase F0 — Contrato de 001 v0.6.0: `name_taken` en el mapa de errores (viaja con T-002-B202)

**Objetivo**: con el contrato de 001 en v0.6.0, el frontend compila y el mapa exhaustivo de errores
tiene el texto de `name_taken`; `make web-check` (typecheck y tests del frontend) y
`make check-all` siguen verdes en la rama única de T-002-B201, T-002-B202 y T-002-F001.

**Prueba independiente**: en esa rama, `make web-check` y `make check-all` en verde;
`web/src/api/generated/001.ts` trae `name_taken` en `ErrorCode` y el esquema `Money`.

**T-002-F001 [T] — `name_taken` en el mapa exhaustivo de errores** · plan DD-12, DD-13, §8.2;
INV-F05 de 001; `ui.md` §12.4, H-1 (resuelto)
- **Rama**: la rama única de T-002-B201 y T-002-B202, después del commit que sube el contrato de 001
  a v0.6.0.
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `npm run gen:api` con el contrato de 001 en v0.6.0 | `generated/001.ts` con `name_taken` en `ErrorCode` y el esquema `Money`; `npm run typecheck` **falla** en `api/errorMessages.ts` porque `Record<ErrorCode, …>` no tiene `name_taken` (el rojo esperado, el mismo que la última fila de T-002-B201) |
  | `messageForError(<409 problem+json con code name_taken>, 'generic')` | título "Ese nombre ya está en uso.", descripción "Elegí otro nombre.", `retryable: false`, sin `requestId` |
  | El mismo error con un contexto de 001 (`'users'`, `'tenant'`) | el mismo texto (las variantes de 002 entran con sus pantallas, T-002-F101) |
  | `errorMessages.test-d.ts` (exhaustividad del mapa) | sigue pasando con la clave nueva |
  | Mutación: quitar la entrada `name_taken` | no compila (se ve fallar y se restaura) |
- **Green**: la entrada `name_taken` en `errorMessages` con ese texto; `name_taken: true` en
  `knownCodes` (`api/errors.ts`), el otro mapa exhaustivo frente a `ErrorCode` (`satisfies
  Record<ErrorCode, true>`): decide si `toApiError` conserva el código recibido o lo trata como
  desconocido; `generated/001.ts` regenerado y versionado; `npm run check`, `make web-check` y
  `make check-all` en verde. Ningún otro cambio de frontend en esta rama.
- **Refactor**: nada (cambio mínimo, a propósito).

**Checkpoint Fase F0**: `make check-all` (punto 1 del checkpoint de la Fase 2 del backend), que
incluye `make web-check`, en verde en la rama única de T-002-B201, T-002-B202 y T-002-F001.

---

### Fase F1 — Fundacional: contrato de 002 en el cliente, dinero, terminología pura y componentes compartidos

**Objetivo**: los tipos de 002 se generan y se combinan con los de 001; existen las piezas puras
(dinero, terminología con los nombres por defecto, largos, destino del foco), los textos de error por
contexto y los componentes de presentación que usan las pantallas nuevas, con las correcciones
aprobadas en P-F2 y P-F3. Todavía no se consume ninguna ruta de 002.

**Prueba independiente**: `npm run check` en verde y, en el navegador contra el backend, las
pantallas de 001 se operan igual que antes, con los radios de Registro e Invitar redondos, "+ Invitar"
de 44 px de alto, el menú de acciones de Usuarios dentro del viewport a 375 px y las filas de Ajustes
separadas (P-F2, P-F3).

**T-002-F101 [T] — Contrato de 002 en el cliente y piezas puras** · `ui.md` §9.2, §11.3, §12.2,
§12.3, §13.1, §13.3, §16.4; INV-F6, INV-F10, NFR-F5, DD-F3, DD-F11, ADR-030
- **Red**:

  | Pieza | Caso | Esperado |
  |---|---|---|
  | `schema.test-d.ts` | rutas de `Paths001` y `Paths002` | disjuntas (`AssertDisjoint`); `paths` tiene `/stages` y `/me` |
  | `types.test-d.ts` | `CatalogItem['reference_price']` | `Money \| null`, con `Money` de `generated/001` |
  | `queryKeys` | `settings.stages`, `settings.catalogItem('x')` | `['settings','stages']`, `['settings','catalog-items','x']` |
  | `countCodePoints` | `"Obra"`, `"ñ"` × 60, `"👷"`, `""` | 4, 60, 1, 0 |
  | `focusTargetAfterRemoval` | `[a,b,c]` sin `b` / sin `c` / `[a]` sin `a` / id que no está | `c` / `b` / `null` / `null` |
  | `midSentence` | `"Obra"`, `"Orden de trabajo"`, `"Ñandú"` | `"obra"`, `"orden de trabajo"`, `"ñandú"` |
  | | `"OT"`, `"PyME"`, `"obra"`, `""` | sin cambios |
  | `byGender` | `('feminine', { masculine: 'Nuevo', feminine: 'Nueva' })` | `"Nueva"` |
  | `terminologyFrom(DEFAULT_LABELS).project` | — | `singular` "Proyecto", `plural` "Proyectos", `lower` "proyecto"/"proyectos", artículos `el`, `los`, `un`, `del`, `al` |
  | `terminologyFrom` con Proyecto = Obra/Obras femenino | — | `lower` "obra"/"obras"; artículos `la`, `las`, `una`, `de la`, `a la` |
  | `DEFAULT_LABELS` | — | igual a "Comunes a las dos plantillas" de la spec (tres masculinos) |
  | `useTerminology()` provisorio (sin red hasta T-002-F501) | render dentro del shell de test | devuelve `terminologyFrom(DEFAULT_LABELS)` y **no** hace ningún request |
  | `messageForError` | `name_taken` con `'stage'` / `'category'` / `'categoryRestore'` | los textos de `ui.md` §13.1 |
  | | `invalid_state` con `'stage'` / `'category'` | los textos de §13.1 |
  | | `invalid_state` con `'users'` y con `'generic'` | el texto de 001, sin cambios |
  | | `not_found` con `'stage'`, `'category'`, `'catalogItem'` / con `'users'` | los textos de §13.1 / el de 001 |
  | `fieldErrorMessage` | `('name','too_long','stage')` / `('name','too_long','catalogItem')` | "…(máximo 60 caracteres)." / "…(máximo 120 caracteres)." |
  | | `('name','invalid_value')` sin *scope* | "Tiene que tener entre 1 y 120 caracteres." (001 sin cambios) |
  | | `('project.singular','too_long','labels')`, `('validity_days','invalid_value','quoteDefaults')`, `('terms','too_long','quoteDefaults')`, `('unit_label','required','catalogItem')`, `('reference_price.amount_cents','invalid_value','catalogItem')` | los textos de §13.3 |
  | `applyServerFieldErrors` | con *scope* `catalogItem` y `knownFields` que incluye `reference_price.amount_cents` | `setError` en esa ruta, tipo `server`, con el texto del *scope*; devuelve `[]` |
- **Mutación**: `midSentence` que pasa a minúscula sin mirar el resto de la palabra → falla "OT".
- **Green (implementación)**: entrada `'002'` en `web/redocly.yaml` y `generated/002.ts`;
  `schema.ts` con `Paths001 & Paths002`; alias de `types.ts` (§12.2); `queryKeys.settings`;
  `lib/textLength.ts`, `lib/removalFocus.ts`, `lib/terminology.ts`; `api/labels.ts` con
  `useTerminology()` provisorio (sin query: la conecta T-002-F501); contextos nuevos de
  `ErrorContext` y `FieldScope` en `api/errorMessages.ts`.
- **Refactor**: que los máximos por *scope* salgan de una sola tabla (sin repetir números en cada
  variante).

**T-002-F102 [T] — Dinero: carga y formato sin punto flotante** · ADR-023, ADR-029, INV-F5, DD-F8,
S-F2, `ui.md` §17.2
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `parseMoneyInput`: cada fila de `ui.md` §17.2 | el resultado de la tabla, incluido `"90.071.992.547.409,91"` → 9007199254740991 y un centavo más → `too_large` |
  | `formatMoney(450000, 'USD')` | igual a `new Intl.NumberFormat('es-AR', { style: 'currency', currency: 'USD', currencyDisplay: 'code' }).format('4500.00')`; contiene "USD" y "4.500,00" (S-F2) |
  | `formatMoney(5, 'ARS')`, `formatMoney(0, 'ARS')` | contienen "0,05" y "0,00" |
  | `formatMoney(9007199254740991, 'ARS')` | contiene "90.071.992.547.409,91" (exacto) |
  | `formatMoney(-1, …)`, `formatMoney(1.5, …)`, `formatMoney(9007199254740992, …)` | lanza (error de programación: el contrato no lo admite) |
  | `formatMoneyInput(450050)` | `"4.500,50"` |
  | Ida y vuelta: `parseMoneyInput(formatMoneyInput(x))` para 0, 5, 99, 100, 123456, 9007199254740991 | `x` |
- **Mutación**: convertir con `Math.round(parseFloat(…) * 100)` → debe fallar al menos la fila de
  2^53 − 1; si no falla ninguna, se agrega una fila que lo haga antes de seguir.
- **Green (implementación)**: `lib/money.ts` (§16.4). Resultado de S-F2 (formato del código de
  moneda en Node del CI) anotado en el PR.
- **Refactor**: la conversión centavos ↔ texto decimal en una sola función interna.

**T-002-F103 [T] — Componentes compartidos y correcciones aprobadas en P-F2 y P-F3** · P-F2, P-F3
(aprobadas el 2026-10-26), NFR-F3, NFR-F4, DD-F12, DD-F13, BR-F14, RF-7, `ui.md` §14.1, §16.1, §18;
hallazgos 1, 2, 3 y 5 de T-F705 de 001
- **Red** (componentes con Testing Library; E2E con Playwright en Chromium):

  | Caso | Esperado |
  |---|---|
  | `FormDialog` abierto | `role="dialog"` con nombre = título; foco en el primer campo; Esc cierra y el foco vuelve al disparador |
  | `FormDialog` con `pending` | "Cancelar" y el envío deshabilitados; Esc no cierra; el botón dice el `pendingLabel` |
  | `FormDialog` con `submitBlockedReason` | el envío deshabilitado y descrito (`aria-describedby`) por la línea del motivo, visible; "Cancelar" y Esc siguen funcionando; lo escrito se conserva; sin el motivo, el envío vuelve a estar habilitado |
  | `BlockedActionDialog` | `role="alertdialog"` con título y descripción; un solo botón "Entendido", con el foco; al cerrar, el foco vuelve al disparador |
  | `ArchivedSection` con `count` 2 / 0 | botón "Ver archivadas (2)" con `aria-expanded="false"`; al activarlo, `true` y el contenido visible / nada en el DOM |
  | `SettingsLinkList` | una lista con un enlace por ítem, por nombre accesible |
  | `ReadOnlyNotice` | el texto visible, sin `role="status"` ni `role="alert"` |
  | E2E, 375 px: radios de rol (Invitar) y de moneda (Registro) | el control del radio mide ≤ 24 px de alto; su etiqueta, ≥ 44 px (hallazgo 2) |
  | E2E, 375 px: "+ Invitar" y "Cancelar" de Invitar (enlaces con aspecto de botón) | alto ≥ 44 px (hallazgo 1) |
  | E2E, 375 y 320 px: menú de acciones de un usuario con una acción deshabilitada | el menú cabe en el viewport (borde derecho ≤ ancho de la ventana) y su texto no se corta (hallazgo 3) |
  | E2E, 375 px: Ajustes como Administrador | "Datos de la empresa" y "Usuarios" miden ≥ 44 px y están separados ≥ 8 px (P-F3, hallazgo 5) |
- **Green (implementación)**: `components/ui/dialog.tsx` y `components/ui/textarea.tsx` con el CLI de
  shadcn; `FormDialog` (con `submitBlockedReason`), `BlockedActionDialog`, `ArchivedSection`,
  `SettingsLinkList`, `ReadOnlyNotice` (§16.1); S-08 usa `SettingsLinkList` en "Tu empresa"; P-F2
  (DD-F13): el radio no hereda el mínimo de 44 px de `globals.css` (su objetivo es la tarjeta),
  `a[data-slot="button"]` entra en la regla de 44 px, y `DropdownMenuContent` limita su ancho al
  disponible y deja saltar el texto.
- **Refactor**: que ninguna de las correcciones use clases de la paleta de Tailwind (INV-F23 de 001).

**Checkpoint Fase F1**: `npm run check` y `npm run e2e` en verde + prueba independiente.

---

### Fase F2 — Historia 1: Etapas (P1) — primer slice vertical

**Objetivo**: el Administrador ve el pipeline y agrega, edita (nombre, tipo, color), mueve y elimina
etapas con teclado y en el celular; las acciones que rompen las reglas se explican antes de enviar;
dos movimientos seguidos nunca usan una posición calculada sobre una lista vieja, y una lista que no se
pudo releer no se usa para mover, eliminar ni ubicar una etapa nueva; el Operador ve la
lista en solo lectura. Ajustes muestra la sección "Configuración" con su primer enlace.

**Prueba independiente**: con el backend (Fases 3 y 4), registrar una empresa "Genérico" y, solo con
teclado: Ajustes → "Etapas de los proyectos"; mover "En curso" dos veces hacia arriba (se anuncia
"Moviendo «En curso»…" y después la posición, y el foco sigue en su menú); "Subir" en "Finalizado" y
enseguida abrir el menú de otra fila: "Subir", "Bajar" y "Mover a otra posición…" aparecen
deshabilitados hasta que termina el primer movimiento; agregar "Instalación" antes de "Finalizado";
intentar eliminar "Finalizado" (aparece la explicación); cambiar "Perdido" a "Cierre ganado" y
entonces eliminar "Finalizado". Como un Operador invitado, la misma lista sin "+ Agregar etapa" ni
menús. A 320 px, sin scroll horizontal.

**T-002-F201 [T] — Reglas del pipeline en el cliente** · Historia 1.4 y 1.5, P-6, plan DD-5 y
T-002-B301, INV-F4, INV-F9, DD-F5, `ui.md` §16.4
- **Red** (unitarios; tipos abreviados `o`/`w`/`l`):

  | Función | Entrada | Esperado |
  |---|---|---|
  | `pipelineViolation` | `[]`, `[o]`, `[o, l]` | `no_won` |
  | | `[w, o]`, `[l, o, w]`, `[l]` | `first_not_open` (se evalúa primero la primera etapa) |
  | | `[o, w]`, `[o, w, l]`, `[o, l, w]`, `[o, o, w, w]` | `null` |
  | `afterDelete` (fixture Genérico) | Finalizado / Aprobado | `no_won` / `null`, con las demás en orden |
  | | Presupuesto (Aprobado `o` segunda) | `null` |
  | | la primera de `[o, w, l]` | `first_not_open` |
  | `afterMove` | Perdido a 1 / En curso de 3 a 1 / Finalizado a 5 | `first_not_open` / `null` con `[En curso, Presupuesto, Aprobado, Finalizado, Perdido]` / `null` |
  | `afterTypeChange` | Finalizado a `o` / Presupuesto a `w` / En curso a `w` | `no_won` / `first_not_open` / `null` |
  | `afterCreate` | `w` en 1 / `o` al final / `o` en 4 | `first_not_open` / `null` / `null` con la nueva en 4 |
  | `moveOptions` (Genérico, En curso) | — | 5 opciones; la 3 marcada `current`; etiquetas "1 (al principio)", "2 (después de «Presupuesto»)", …, "5 (al final)" |
  | `suggestStageColor` | colores del Genérico (`blue`, `teal`, `yellow`, `green`, `gray`) / los 8 usados | `orange` (el primero libre en el orden del contrato) / `gray` |
  | `stageChanges` | mismos valores / solo el nombre con espacios en los extremos / nombre y color | `{}` / `{ name }` sin espacios / `{ name, color }` (nunca `null`) |
  | `stageTypeLabels`, `stageColorNames` | cada valor del enum | su texto (`Record`: un valor nuevo no compila) |
- **Green (implementación)**: `features/configuration/stages/pipeline.ts` y `labels.ts`; tokens
  `--stage-*` en `globals.css` (`ui.md` §19.2) incluidos en `colorTokens.test.ts`.
- **Refactor**: que las cuatro funciones `after*` compartan el reordenamiento a posiciones 1..n.

**T-002-F202 [T] — Pantalla de etapas y entrada en Ajustes** · Historia 1 (1 a 5), FR-001, FR-008,
BR-F1 a BR-F5, BR-F12, BR-F14, BR-F15, INV-F3, INV-F6, INV-F8, INV-F11, INV-F12, INV-F19 de 001,
DD-F1, DD-F4 a DD-F6, DD-F10, DD-F14, DD-F15, S-F7, S-F8, `ui.md` §11.3, §13.1, §14.1, §14.2, §15.1,
§15.2, §15.4
- **Red** (pantalla con MSW, sesión de Administrador salvo que diga Operador):

  | Interacción | Resultado observable |
  |---|---|
  | Ajustes como Administrador / como Operador | sección "Configuración" con el enlace "Etapas de los proyectos"; el Operador la ve también, con "Podés consultarla; solo un administrador la cambia." |
  | `GET /stages` pendiente | región "Cargando las etapas" con `aria-busy` |
  | `200` (Genérico) | `<h1>` "Etapas de los proyectos"; lista ordenada de 5; "Presupuesto" con "Abierta · Etapa inicial"; "Finalizado" con "Cierre ganado"; el color no es el único dato |
  | `500` con `instance` | "No pudimos cargar las etapas." + código + "Reintentar" |
  | Operador | sin "+ Agregar etapa" ni botones "Acciones para …"; aviso "Solo un administrador puede cambiar las etapas."; nunca "Sin permiso" (INV-F8) |
  | Menú de la primera / de la última etapa (teclado: Enter, flechas) | sin "Subir" / sin "Bajar"; nombre accesible "Acciones para {nombre}" |
  | "Subir" en En curso → `200` con la lista nueva | la fila pasa a la posición 2; durante la espera, "Moviendo…" en la fila y "Moviendo «En curso»…" en la región viva (presente y vacía antes); con la respuesta, la misma región dice "«En curso» quedó en la posición 2 de 5."; el foco queda en "Acciones para En curso" |
  | "Subir" en Finalizado hasta la posición 1 (con En curso, Aprobado y Presupuesto arriba, hasta que la regla se rompería) | al intentar dejarla primera: diálogo "No se puede mover «Finalizado» ahí" con "Entendido" (foco); ningún request |
  | "Mover a otra posición…" → posición 1 para En curso → "Mover" | `POST …/move {position: 1}`; mismo resultado observable |
  | "Mover a otra posición…" sin cambiar la posición actual → "Mover" | ningún request; el diálogo se cierra |
  | "Eliminar" en Finalizado | diálogo "No se puede eliminar «Finalizado»" con el texto de `no_won`; ningún `DELETE` |
  | "Eliminar" en Aprobado → "Eliminar" → `204` | confirmación "¿Eliminar la etapa «Aprobado»?"; toast "Eliminaste la etapa «Aprobado»."; la lista se vuelve a pedir; el foco va a "Acciones para En curso" (la siguiente, INV-F6) |
  | Eliminar la última etapa de la lista (con otra `won` antes) | el foco va a la anterior |
  | "+ Agregar etapa" | diálogo "Nueva etapa": foco en "Nombre"; "Abierta" elegida; color "Naranja" (el primero libre); ubicación "Antes de «Finalizado»" |
  | Agregar "Instalación" → `201` | `POST /stages` con `{name, type: 'open', color: 'orange', position: 4}`; toast "Agregaste la etapa «Instalación»."; lista releída; foco de vuelta en "+ Agregar etapa" |
  | Agregar con nombre "presupuesto" | error "Ya hay una etapa con ese nombre." en "Nombre", sin request |
  | Agregar `won` en la posición 1 | error en "Tipo": "La primera etapa tiene que ser abierta…"; sin request |
  | Agregar → `409 name_taken` (otra persona lo creó) | error en "Nombre" con el texto de `stage`; foco ahí; lista releída |
  | Agregar con 61 caracteres (emoji cuenta 1) | error "…(máximo 60 caracteres)."; sin request |
  | "Editar" en Perdido → tipo "Cierre ganado" → `200` | `PATCH` con `{type: 'won'}` solamente; toast "Guardamos la etapa «Perdido»."; la fila dice "Cierre ganado" |
  | "Editar" sin cambios → "Guardar etapa" | ningún request; el diálogo se cierra |
  | "Editar" Finalizado (única ganada) → tipo "Abierta" | error en "Tipo": "Tiene que quedar al menos una etapa de cierre ganado."; sin request |
  | Eliminar → `409 invalid_state` (lista vieja) | diálogo cerrado; toast "No pudimos hacer ese cambio en las etapas." con la descripción de §13.1; lista releída |
  | Cualquier acción → `404` | toast "Esa etapa ya no existe. Actualizamos la lista."; lista releída |
  | Agregar → red caída / `503` | `FormAlert` en el diálogo con el texto de 001; lo escrito se conserva |
  | Agregar → `403 forbidden` (le bajaron el rol) | `/me` pedido de nuevo; con el permiso perdido, la pantalla queda en solo lectura (sin "Sin permiso") |
  | Doble activación de "Agregar etapa" en el diálogo | un solo `POST` |
- **Red — cola y movimientos seguidos** (`StagesOrder.test.tsx`, INV-F3, INV-F11, BR-F14;
  `test/gate.ts` de 001 retiene respuestas; fixture "cuatro etapas": Presupuesto, Aprobado y En curso
  abiertas, Finalizado ganada):

  | Caso | Esperado |
  |---|---|
  | **Dos movimientos rápidos en filas distintas**: "Subir" en Finalizado (respuesta retenida) y enseguida abrir con teclado el menú de En curso | sale un solo `POST /stages/{Finalizado}/move` con `{position: 3}`; en el menú de En curso, "Subir", "Bajar" y "Mover a otra posición…" están deshabilitados (`aria-disabled`) y activarlos no manda nada; "Editar" y "Eliminar" siguen habilitados; la región viva dice "Moviendo «Finalizado»…"; con el menú abierto, el foco está dentro del menú, en su primer ítem habilitado (manejo de foco de Radix, sin cambios), nunca en un ítem deshabilitado; el disparador "Acciones para En curso" sigue habilitado; `Escape` cierra el menú y el foco vuelve a ese disparador |
  | Se libera la respuesta (`[Presupuesto, Aprobado, Finalizado, En curso]`) | la lista muestra ese orden; la región dice "«Finalizado» quedó en la posición 3 de 4."; los movimientos vuelven a estar habilitados en todas las filas; el foco **no** salta a la fila movida: sigue en el disparador "Acciones para En curso", donde lo dejó el `Escape` |
  | Ahora "Subir" en En curso → `200` | el segundo `POST` lleva `{position: 3}` (calculada con la lista confirmada); orden final `[Presupuesto, Aprobado, En curso, Finalizado]`; en total salieron exactamente dos `POST …/move`, en ese orden |
  | Mutación: dejar los movimientos habilitados con una escritura pendiente (`useStageWritePending()` siempre en falso) | el segundo `POST` sale con `{position: 2}` (calculada sobre la lista vieja), el orden final es `[Presupuesto, En curso, Aprobado, Finalizado]` y fallan las dos filas anteriores |
  | "Subir" en Finalizado (respuesta retenida) y "+ Agregar etapa" con un nombre válido → "Agregar etapa" | el botón del diálogo está deshabilitado y descrito por "Esperá a que termine el cambio de orden."; lo escrito se conserva; ningún `POST /stages`. Con la respuesta del movimiento, el botón se habilita y el `POST /stages` lleva la posición calculada sobre la lista nueva |
  | "Subir" en Finalizado (respuesta retenida) y "Editar" en Aprobado → cambiar el nombre → "Guardar etapa" | el `PATCH` (por id, sin posición) sale recién cuando respondió el `move` (cola); la lista final tiene el orden del `move` y el nombre nuevo |
  | `GET /stages` en vuelo (foco de la pestaña) que responde después de un `move` | la lista queda con la respuesta del `move` (la lectura se canceló antes de escribir) |
  | Mutación: quitar el `scope` de `useUpdateStage` | falla la fila del `PATCH` en cola (sale antes de que responda el `move`) |
  | `useIsMutating` con una mutación esperando en la cola del `scope` (S-F7) | la cuenta incluye la que espera: los movimientos siguen deshabilitados hasta que termina la última escritura |
- **Red — lista no confirmada** (`StagesOrder.test.tsx`, BR-F15, INV-F6, INV-F11, INV-F12, DD-F15;
  revisión 2 de Codex del PR #79). Fixture Genérico salvo que diga otra cosa; "relectura fallida" = el
  `GET /stages` que sigue a la escritura responde `503`; `test/gate.ts` retiene respuestas. Para un
  refetch sin escritura, el test lo dispara con `queryClient.invalidateQueries` sobre el `QueryClient`
  que él mismo creó (no se sustituye nada):

  | Caso | Esperado |
  |---|---|
  | Agregar "Nueva" antes de «En curso» → `POST /stages` `201` con relectura fallida | el `POST` lleva `position: 3`; toast "Agregaste la etapa «Nueva»."; la lista sigue con las 5 de antes (sin "Nueva"); aparece el aviso con `role="alert"`, "No pudimos actualizar las etapas.", "Puede que la lista no esté al día. Hasta que se actualice, no podés agregar, mover ni eliminar etapas." y el botón "Reintentar"; el foco vuelve a "+ Agregar etapa" (el aviso no lo toma) |
  | Con la lista no confirmada, abrir con teclado el menú de Aprobado y activar con Enter "Eliminar" y "Subir" | "Subir", "Bajar", "Mover a otra posición…" y "Eliminar" deshabilitados (`aria-disabled`); activarlos no abre la confirmación ni manda nada; "Editar" habilitado; el disparador "Acciones para Aprobado" habilitado |
  | **Escenario de la revisión**: con la lista no confirmada, "Reintentar" → `GET` `200` `[Presupuesto, Aprobado, Nueva, En curso, Finalizado, Perdido]`; después "Eliminar" en Aprobado → "Eliminar" → `204` → `GET` `200` | durante la lectura, "Reintentando…" deshabilitado y el aviso sigue; con la respuesta, el aviso desaparece, la región viva dice "Actualizamos las etapas.", el foco pasa de "Reintentar" a "+ Agregar etapa" y los ítems se habilitan. Tras eliminar, el foco va a "Acciones para Nueva" (la siguiente en la lista confirmada), **no** a "Acciones para En curso" |
  | Mutación: `isStageListUnconfirmed` siempre en falso; "Eliminar" en Aprobado sin "Reintentar"; el `GET` posterior al `DELETE` responde `[Presupuesto, Nueva, En curso, Finalizado, Perdido]` | "Eliminar" está habilitado, sale el `DELETE` y el foco termina en "Acciones para En curso" (el defecto de la revisión): fallan la segunda fila y esta, que espera "ningún `DELETE`" |
  | Con la lista no confirmada, "Subir" en En curso; después "Reintentar" → `GET` `200` (lista con Nueva) y "Subir" en En curso → `200` | el primero no manda nada (ítem deshabilitado). Con la lista confirmada, el `POST …/move` lleva `{position: 3}` (En curso es la 4.ª), no `{position: 2}` (la que daba la lista vieja, que la dejaba arriba de Aprobado y de Nueva) |
  | Mutación: `movesBlocked` sin la condición de la lista no confirmada | con la lista vieja sale `POST …/move {position: 2}`: falla la fila anterior |
  | Con la lista no confirmada, "+ Agregar etapa" → nombre "Instalación" → "Agregar etapa"; después "Reintentar" dentro del diálogo → `GET` `200` | el diálogo abre; "Agregar etapa" deshabilitado y descrito por "Primero tiene que actualizarse la lista de etapas."; arriba, `role="alert"` "No pudimos actualizar las etapas." / "Para agregarla en el lugar correcto, primero tiene que actualizarse la lista. Lo que escribiste se conserva." con "Reintentar"; ningún `POST`. Con la lectura bien: el aviso se va, el foco pasa a "Agregar etapa", que se habilita; "Instalación" sigue escrito y el `POST` lleva la posición calculada con la lista nueva |
  | Revisión 3 de Codex del PR #79. El navegador saca el foco de "Reintentar" al deshabilitarlo (el test lo simula quitándolo del botón en el momento en que pasa a `disabled`). Con la lista no confirmada, "Reintentar" en la pantalla → `GET` `200` retenido y luego liberado | durante la lectura el foco está en `<body>`; con la lista confirmada el aviso se va y el foco pasa a "+ Agregar etapa" |
  | Lo mismo, con la relectura que vuelve a fallar (`503`) | el aviso sigue, "Reintentar" vuelve a estar habilitado y **tiene el foco** (no `<body>`) |
  | Lo mismo, la persona mueve el foco a otro control ("Acciones para Aprobado" con la lista confirmada por la relectura; "+ Agregar etapa" con la relectura fallida) mientras se lee | el foco se queda en el control elegido en los dos casos |
  | Lo mismo dentro del diálogo "Nueva etapa": la relectura falla de nuevo | "Reintentar" habilitado de nuevo con el foco (no el contenedor del diálogo) |
  | Lo mismo dentro del diálogo: la persona enfoca "Nombre" mientras se lee y la relectura funciona | el foco se queda en "Nombre" (no pasa a "Agregar etapa") |
  | `useFocusHandoff` (`useFocusHandoff.test.tsx`): el foco cae a `<body>` o a un contenedor `role="dialog"` con `tabIndex=-1` y el elemento desaparece; el foco pasa a otro control y el elemento desaparece; el elemento nunca tuvo el foco; la persona pulsa fuera (texto suelto) y el foco queda en `<body>` | `onGone` se llama una vez en los dos primeros; no se llama en los tres últimos |
  | Mutación: la pertenencia del foco se pierde con cualquier `focusin` fuera (también el del contenedor del diálogo) / se ignora el `pointerdown` de afuera / se quita la vuelta del foco a "Reintentar" | fallan, respectivamente, la fila del contenedor, la de "pulsa fuera" y las dos de "relectura que vuelve a fallar" |
  | Diálogo "Mover «En curso»" abierto; el test invalida la lista y el `GET` → `503` | "Mover" deshabilitado, descrito por su motivo, y el aviso con "Para moverla, primero tiene que actualizarse la lista." y "Reintentar"; ningún `POST …/move` |
  | **`DELETE` en cola** (fixture "cuatro etapas"): "Subir" en Finalizado (respuesta retenida); "Eliminar" en Aprobado → "Eliminar" (queda en la cola); el `move` responde `409 invalid_state` y la relectura falla | no sale ningún `DELETE`; la confirmación se cierra; toast "No eliminamos «Aprobado»: la lista de etapas no está al día. Actualizala con «Reintentar» y probá de nuevo." (además del toast del `409` de mover); el foco va a "Acciones para Aprobado"; aparece el aviso |
  | Mutación: quitar la comprobación de `useDeleteStage` al salir de la cola | sale el `DELETE` con la lista vieja: falla la fila anterior |
  | "Eliminar" en Aprobado → `204` con relectura fallida; después "Reintentar" → `GET` `200` `[Presupuesto, En curso, Finalizado, Perdido]` | toast "Eliminaste la etapa «Aprobado»."; Aprobado sigue en la lista (vieja) y aparece el aviso; el foco, sin dueño al cerrarse la confirmación, va a "Reintentar" (nunca `<body>`, INV-F6). Con la lectura bien, el foco va a "Acciones para En curso" (el destino elegido al salir de la cola) |
  | Con la lista no confirmada, "Editar" en Perdido → nombre "Descartado" → "Guardar etapa" → `PATCH` `200` con relectura fallida; después "Reintentar" → `GET` `200` | el `PATCH` sale (editar no se bloquea); toast "Guardamos la etapa «Descartado»."; después del `PATCH` sale un `GET /stages`; la fila sigue diciendo "Perdido", el aviso sigue y los cuatro ítems siguen deshabilitados. Con la lectura bien: la fila dice "Descartado" y todo vuelve |
  | Mutación: `useUpdateStage` escribe la respuesta con `setQueryData` aunque la lista no esté confirmada | el aviso desaparece y los ítems se habilitan sobre el orden viejo: falla la fila anterior (INV-F12) |
  | **Query inactiva**: "Eliminar" en Aprobado con el `DELETE` retenido; navegar a `/settings` con el router del test y liberar el `DELETE` (`204`); volver a `/settings/stages` con el `GET` retenido (`QueryClient` del test con `gcTime` mayor que 0, para que la caché sobreviva al desmontaje) | con la pantalla desmontada no sale ningún `GET`; al volver se ve la lista de antes (con Aprobado) y sale un `GET`; mientras está retenido, "Subir", "Bajar", "Mover a…" y "Eliminar" deshabilitados y sin aviso; con `503`, aparece el aviso; con `200`, la lista sin Aprobado y todo habilitado |
  | Sin red: `onlineManager.setOnline(false)` y el test invalida la lista | la lectura queda en pausa; aparece el aviso con "Reintentar"; los cuatro ítems deshabilitados |
  | Operador: el test invalida la lista y el `GET` → `503` | aviso "No pudimos actualizar las etapas." / "Puede que la lista no esté al día." con "Reintentar"; la lista de antes, sin menús ni "+ Agregar etapa" |
- **Red — E2E del diálogo en un viewport bajo** (`web/e2e/dialog-viewport.spec.ts`; revisiones 1 y 2
  de Codex del PR #79):

  | Caso | Esperado |
  |---|---|
  | "Nueva etapa" a 375 × 812 | el diálogo cabe en el viewport; su contenido tiene `overflow-y: auto` y es más alto que lo visible (sin cambios) |
  | Desde el foco inicial ("Nombre"), `Tab` hasta "Cancelar" y `Enter`. Sin `focus()` ni `scrollIntoViewIfNeeded` sobre "Cancelar"; tope de 15 pulsaciones; en cada una el foco sigue dentro del diálogo | "Cancelar" recibe el foco por teclado; ya enfocado, su caja está dentro del viewport (el navegador desplazó el contenido al enfocarlo); `Enter` cierra el diálogo |
  | El título después de desplazar | alcanzable (sin cambios) |
  | Comentario del test | dice lo que prueba (geometría, desplazamiento del contenido y recorrido con teclado) y no promete tacto: el E2E no hace gestos táctiles; el desplazamiento con el dedo queda en T-002-F603 |
- **Green (implementación)**: `StagesPage`, `StageListItem` (con `movesBlocked`), `StageForm`,
  `StageColorOption`, `features/configuration/stages/api.ts` (cola `STAGE_CHANGES_SCOPE`, clave
  `STAGE_MUTATION_KEY` y `useStageWritePending()`, §11.3, §16.4); ruta `settings/stages`; sección
  "Configuración" de S-08 con su primer enlace. Los textos con "proyectos" usan `useTerminology()`
  (todavía los nombres por defecto). Si S-F7 resulta falso, `useStageWritePending()` se calcula con
  el estado de las cuatro mutaciones y se anota en el PR. Lista no confirmada (`ui.md` DD-F15, §11.3,
  §13.1, §14.2, §16.2, §16.4): `isStageListUnconfirmed(client)`, `useStageListUnconfirmed()` y
  `StageListUnconfirmedError` en `api.ts`; crear, mover y eliminar comprueban la lista al salir de la
  cola (eliminar, antes de llamar a `onSend`) y fallan sin request; editar relee en vez de
  `setQueryData` con la lista no confirmada (INV-F12); `StageListItem` con `movesBlocked` (escritura
  pendiente o lista no confirmada) y `deleteBlocked`; aviso N en `StagesPage` (`FormAlert` `error`
  con `action`) con sus reglas de foco y el anuncio "Actualizamos las etapas."; `listOutdated` en
  `StageFormDialog` y `StageMoveDialog`; los toasts de §13.1. En `dialog-viewport.spec.ts`, el
  recorrido con Tab y el comentario sin tacto. Si S-F8 resulta falso, la condición se calcula con
  eventos de la `QueryCache` y se anota en el PR.
- **Refactor**: que el manejo de foco tras quitar o mover use `focusTargetAfterRemoval` y una sola
  función de refoco por id (que no mueve el foco si el usuario ya lo llevó a otro control); que
  `StagesPage` no tenga más de un estado de diálogo por tipo; que la condición de BR-F14 se lea en
  un solo lugar (`useStageWritePending()`) y la de BR-F15 también (`isStageListUnconfirmed`, que
  usan el hook y las mutaciones); que "¿esta acción está bloqueada?" se derive una sola vez en
  `StagesPage` para el menú y los dos diálogos.

**Checkpoint Fase F2**: `npm run check` en verde + prueba independiente.

---

### Fase F3 — Historia 3: Categorías (P1)

**Objetivo**: el Administrador agrega, renombra, archiva y restaura categorías de ingreso y egreso;
las del sistema se renombran y no se archivan; el Operador las consulta.

**Prueba independiente**: con el backend (Fase 5): renombrar "Cobros de clientes" a "Cobranzas" (su
menú no ofrece "Archivar"), agregar "Combustible" desde la sección Egresos, archivarla y verla en
"Ver archivadas", restaurarla. Crear otra "Combustible" mientras la primera está archivada y después
intentar restaurar la archivada: aparece el aviso de nombre repetido.

**T-002-F301 [T] — Reglas de presentación de categorías** · Historia 3, BR-F6, BR-F7, INV-F7,
DD-F7
- **Red** (unitarios):

  | Función | Caso | Esperado |
  |---|---|---|
  | `categorySections(categories)` | lista del servidor (Genérico con una archivada) | `{ income: [...], expense: [...], archived: [...] }`, cada una en el orden recibido |
  | `isDuplicateActiveName(categories, name, type, exceptId?)` | "flete" contra "Flete" activa de egreso / de ingreso / archivada / la misma categoría (renombrar sin cambiar) | `true` / `false` / `false` / `false` |
  | `categoryActions(category)` | propia activa / del sistema / archivada | `['rename','archive']` / `['rename']` / `['restore','rename']` |
  | `categoryActions` con `system: true` y `system_key` que el cliente no conoce (simulado) | — | `['rename']` (decide por `system`, INV-F7) |
  | `categoryTypeLabels` | `income`, `expense` | "Ingreso"/"Ingresos", "Egreso"/"Egresos" (`Record`) |
- **Green (implementación)**: `features/configuration/categories/rules.ts` y `labels.ts`.

**T-002-F302 [T] — Pantalla de categorías** · Historia 3 (1 a 4), FR-003, FR-004, FR-008, BR-F1,
BR-F6 a BR-F8, BR-F12, BR-F3 y BR-F15 (punto 3, seguimiento de T-002-F202), BR-F16, INV-F6, INV-F7, INV-F8,
INV-F13, DD-F6, DD-F7, DD-F9, DD-F16, `ui.md` §14.2 (C-03), §14.3 y §15.5
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Ajustes | enlace "Categorías de ingresos y egresos" en "Configuración" |
  | `GET /categories?include_archived=true` pendiente / `500` | "Cargando las categorías" / "No pudimos cargar las categorías." + "Reintentar" |
  | `200` (Genérico, "Alquiler" archivada) | `<h2>` "Ingresos" y "Egresos" con sus listas; "Del sistema" en las 5; "Ver archivadas (1)" cerrado |
  | Operador | sin "+ Agregar" ni menús; aviso de solo lectura; "Ver archivadas" se puede abrir |
  | Menú de "Cobros de clientes" | solo "Renombrar" |
  | "+ Agregar" de Egresos | diálogo "Nueva categoría de egreso" con "El tipo no se puede cambiar después."; sin selector de tipo; nombre accesible del botón "Agregar categoría de egreso" |
  | Agregar "Combustible" → `201` | `POST /categories {name: 'Combustible', type: 'expense'}`; toast "Agregaste la categoría «Combustible»."; lista releída; foco en "+ Agregar" de Egresos |
  | Agregar "flete" (existe "Flete" de egreso) | error "Ya hay otra categoría activa del mismo tipo con ese nombre." sin request |
  | Agregar → `409 name_taken` | el mismo error en el campo; foco ahí; lista releída |
  | Renombrar "Cobros de clientes" a "Cobranzas" → `200` | `PATCH {name: 'Cobranzas'}`; toast "Cambiaste el nombre a «Cobranzas»."; foco en el menú de esa categoría (por id, aunque cambie de lugar) |
  | "Archivar" en "Materiales" → `200` | sin confirmación; toast "Archivaste «Materiales». La encontrás en Archivadas."; "Ver archivadas (2)"; el foco va al menú de la categoría siguiente de Egresos (INV-F6) |
  | "Restaurar" en "Alquiler" (archivadas abiertas) → `200` | toast "Restauraste «Alquiler»."; vuelve a Egresos; con Archivadas vacía, la sección desaparece y el foco va a "+ Agregar" de Egresos |
  | "Restaurar" → `409 name_taken` | toast "No pudimos restaurarla: ya hay otra categoría activa del mismo tipo con ese nombre." + "Renombrá una de las dos y probá de nuevo."; sigue archivada |
  | "Archivar" → `409 invalid_state` (caché vieja: era del sistema) | toast "Las categorías del sistema no se pueden archivar."; lista releída |
  | Acción → `404` | toast "Esa categoría ya no está. Actualizamos la lista." |
  | Una categoría `system: true` con una clave nueva (006) | se muestra con "Del sistema" y solo "Renombrar"; ningún error (INV-F7) |
- **Red — lista de categorías no confirmada** (`CategoriesPage.test.tsx`, BR-F16, INV-F6, INV-F13,
  DD-F16; escenarios del `frontend-developer`). Fixture "categorías de prueba": Ingresos con las dos
  del sistema y «Otros ingresos»; Egresos con las tres del sistema y «Alquiler», «Combustible» y
  «Materiales» activas, en ese orden; Archivadas con «Peajes» (egreso). "Relectura fallida" = el
  `GET /categories?include_archived=true` que sigue a la escritura responde `503`; `test/gate.ts`
  retiene respuestas. Para una lectura sin escritura, el test llama a `queryClient.invalidateQueries`
  sobre el `QueryClient` que él mismo creó (como en T-002-F202; no se sustituye nada):

  | Caso | Esperado |
  |---|---|
  | "Archivar" en «Combustible» con el `POST …/archive` retenido | "Acciones para Combustible" sigue habilitado y con el foco (el menú se lo devolvió) mientras espera |
  | Se libera: `200` con relectura fallida | sale un `GET` después del `POST`; toast "Archivaste «Combustible». La encontrás en Archivadas."; «Combustible» sigue en Egresos y "Ver archivadas (1)" no cambia (lista vieja); ningún aviso ni texto nuevo en la pantalla, fuera del toast; el foco sigue en "Acciones para Combustible" (nunca `<body>`) |
  | **Escenario A**: después de la fila anterior, "+ Agregar" de Egresos → "Combustible" → "Agregar categoría" → `201` → `GET` `200` | ningún error en el cliente; sale `POST /categories {name: 'Combustible', type: 'expense'}`; toast "Agregaste la categoría «Combustible»."; Egresos con la nueva «Combustible» y la archivada en Archivadas; foco en "+ Agregar" de Egresos (el destino pendiente del archivado se descarta: el foco no estaba en `<body>`) |
  | Lo mismo, el servidor responde `409 name_taken` | error "Ya hay otra categoría activa del mismo tipo con ese nombre." en "Nombre", con el foco ahí; "Combustible" sigue escrito; sale un `GET` (lista releída) |
  | Escenario A, variante renombrar: "Renombrar" «Combustible» → "Gasoil" → `200` con relectura fallida; después "+ Agregar" de Egresos → "combustible" → "Agregar categoría" → `201` | toast "Cambiaste el nombre a «Gasoil»."; la fila sigue diciendo «Combustible»; el `POST` sale con `combustible`, sin error en el cliente |
  | Con la lista confirmada (sin escrituras previas), "+ Agregar" de Egresos → "combustible" | error "Ya hay otra categoría activa del mismo tipo con ese nombre." sin request (BR-F16: con la lista confirmada, el chequeo sigue bloqueando) |
  | Mutación: el chequeo de repetidos se consulta sin la condición (`duplicateCheckList` siempre con la lista) | no sale el `POST` del escenario A: falla esa fila |
  | Mutación: `duplicateCheckList` siempre en `null` | sale un `POST` con "combustible" y la lista confirmada: falla la fila anterior a la primera mutación |
  | **Escenario B**: "Archivar" en «Combustible» → `200` con relectura fallida; después "Archivar" en «Alquiler» → `200` → `GET` `200` (Egresos: las del sistema y «Materiales»; Archivadas: «Peajes», «Combustible» y «Alquiler») | el foco va a "Acciones para Materiales" (la siguiente de «Alquiler» en el orden al mandar que sigue en Egresos), **no** a "Acciones para Combustible" ni a `<body>` |
  | Mutación: elegir el destino al mandar la acción (`focusTargetAfterRemoval` sin `remainingIds`, sobre la lista vieja) | el foco va a "Acciones para Combustible" y, cuando esa fila desaparece, queda en `<body>`: falla la fila anterior |
  | "Archivar" en «Combustible» → `200` con relectura fallida; después "Archivar" en «Materiales» → `200` → `GET` `200` (Egresos: las del sistema y «Alquiler») | el foco va a "Acciones para Alquiler" (no hay siguiente; la anterior que sigue, salteando «Combustible») |
  | **Relectura que falla, después una lectura buena**: "Archivar" en «Combustible» → `200` con relectura fallida (el foco queda en "Acciones para Combustible"); el test invalida la lista → `GET` `200` sin «Combustible» en Egresos | el foco va a "Acciones para Materiales" (la siguiente en el orden guardado al archivar) |
  | Lo mismo, pero antes de la lectura la persona lleva el foco a "+ Agregar" de Ingresos | el foco se queda en "+ Agregar" de Ingresos |
  | Lo mismo, la lectura vuelve a fallar (`503`) | «Combustible» sigue en Egresos y el foco sigue en "Acciones para Combustible" |
  | "Restaurar" en «Peajes» (Archivadas abiertas) → `200` con relectura fallida; después el test invalida la lista → `GET` `200` (Archivadas vacía, «Peajes» en Egresos) | toast "Restauraste «Peajes»."; con la relectura fallida, «Peajes» sigue en Archivadas y el foco en "Acciones para Peajes"; con la lectura buena, la sección de archivadas desaparece y el foco va a "+ Agregar" de Egresos (nombre accesible "Agregar categoría de egreso") |
  | "Renombrar" «Materiales» → "Aceites" → `200` con relectura fallida; después el test invalida la lista → `GET` `200` («Aceites» antes de «Alquiler») | con la relectura fallida, la fila sigue diciendo «Materiales» y el foco está en su `[⋮]`; con la lectura buena, la fila cambia de lugar y el foco está en "Acciones para Aceites" (misma categoría, por id) |
  | "+ Agregar" de Egresos → "Fletes" → "Agregar categoría" → `201` con el `GET` posterior retenido | el botón sigue en "Agregando…" y el diálogo abierto hasta que el `GET` responde (la mutación espera su relectura, INV-F13); con la respuesta, toast y foco en "+ Agregar" de Egresos |
  | Mutación: una mutación de categorías no espera su `invalidateQueries` | falla la fila anterior |
- **Red — seguimiento de T-002-F202: nombre repetido y reglas del pipeline al editar una etapa con la lista no confirmada**
  (`StagesOrder.test.tsx`, BR-F15 punto 3; decisión del usuario en este PR). Fixture Genérico
  (Presupuesto, Aprobado, En curso, Finalizado, Perdido); "relectura fallida" como en "Red — lista no
  confirmada" de T-002-F202:

  | Caso | Esperado |
  |---|---|
  | "Eliminar" en Aprobado → "Eliminar" → `204` con relectura fallida; después "Editar" en En curso → nombre "Aprobado" → "Guardar etapa" → `PATCH` `200` → `GET` `200` `[Presupuesto, Aprobado, Finalizado, Perdido]` (la segunda es la ex En curso) | con la relectura fallida, Aprobado sigue en la lista y aparece el aviso N; en el diálogo, ningún error en "Nombre"; sale `PATCH /stages/{id de En curso} {name: 'Aprobado'}`; toast "Guardamos la etapa «Aprobado»."; con la lectura, la lista es la del servidor y el aviso desaparece |
  | Lo mismo, el servidor responde `409 name_taken` | error "Ya hay una etapa con ese nombre." en "Nombre", con el foco ahí; "Aprobado" sigue escrito; sale un `GET` (lista releída) |
  | Con la lista confirmada (sin escrituras previas), "Editar" en En curso → nombre "presupuesto" → "Guardar etapa" | error "Ya hay una etapa con ese nombre." sin request (con la lista confirmada, el chequeo sigue bloqueando) |
  | **Tipo**: "+ Agregar etapa" → nombre "Entregada", tipo "Cierre ganado", ubicación "Antes de «Finalizado»" → `POST` `201` con relectura fallida; después "Editar" en Finalizado → tipo "Abierta" → "Guardar etapa" → `PATCH` `200` → `GET` `200` `[Presupuesto, Aprobado, En curso, Entregada, Finalizado, Perdido]` (Finalizado abierta) | con la relectura fallida, la lista sigue sin Entregada (Finalizado es la única de cierre ganado) y aparece el aviso N; en el diálogo, ningún error en "Tipo"; sale `PATCH /stages/{id de Finalizado} {type: 'open'}`; toast "Guardamos la etapa «Finalizado»."; con la lectura, la fila de Finalizado dice "Abierta" y el aviso desaparece |
  | Lo mismo, el servidor responde `409 invalid_state` | el diálogo sigue abierto con el error general "No pudimos hacer ese cambio en las etapas." y la descripción de §13.1; "Abierta" sigue elegida; sale un `GET` (lista releída) |
  | Con la lista confirmada (sin escrituras previas), "Editar" en Finalizado (la única de cierre ganado) → tipo "Abierta" → "Guardar etapa" | error en "Tipo": "Tiene que quedar al menos una etapa de cierre ganado."; sin request (con la lista confirmada, BR-F3 sigue bloqueando) |
  | Mutación: `listConfirmed` siempre en `true` | no salen ni el `PATCH` del nombre ni el del tipo con la lista no confirmada: fallan la primera fila y la fila **Tipo** |
  | Mutación: `listConfirmed` siempre en `false` | con la lista confirmada salen un `PATCH` con "presupuesto" y otro con `type: 'open'`: fallan las dos filas "Con la lista confirmada" |
  | Mutación: `listConfirmed` apaga solo el chequeo del nombre (el pipeline se evalúa igual) | no sale el `PATCH` de la fila **Tipo**: falla esa fila |
  | "Nueva etapa" no tiene el caso (confirmación): después del `DELETE` con relectura fallida, "+ Agregar etapa" → nombre "Aprobado"; después "Reintentar" dentro del diálogo → `GET` `200` `[Presupuesto, En curso, Finalizado, Perdido]` → "Agregar etapa" → `201` | con la lista no confirmada, "Agregar etapa" deshabilitado (BR-F15, punto 2, sin cambios), sin `POST` y sin error en "Nombre"; con la lista confirmada, sale el `POST /stages` con `name: 'Aprobado'`, sin error en el cliente |
- **Red — condición compartida y destino del foco** (unitarios; DD-F16, INV-F6, INV-F12, INV-F13):

  | Función | Caso | Esperado |
  |---|---|---|
  | `isListUnconfirmed(client, key)` (`api/listConfirmation.test.ts`, con un `QueryClient` real) | query sin datos / primera lectura bien | `false` / `false` |
  | ídem | `invalidateQueries` con la query inactiva (sin observer: no lee) | `true` |
  | ídem | lectura que falla teniendo datos, sin invalidación previa | `true` |
  | ídem | después, una lectura que termina bien / un `setQueryData` sobre la lista invalidada | `false` / `false` |
  | ídem | invalidar `['settings','stages']` y mirar `['settings','categories']` | `false` (clave exacta) |
  | `useListUnconfirmed(key)` | montado; el test invalida la query y después una lectura termina bien | devuelve `true` y después `false`, con un render en cada cambio |
  | `focusTargetAfterRemoval(orderedIds, removedId, remainingIds)` (`lib/removalFocus.test.ts`) | `[a,b,c,d]` sin `b`, quedan `[a,d]` / `[a,b,c]` sin `c`, quedan `[a]` / `[a,b,c]` sin `b`, quedan `[]` / `[a,b,c]` sin `b`, quedan `[a,c]` | `d` / `a` / `null` / `c` |
  | `focusTargetAfterRemoval` sin `remainingIds` | las filas de T-002-F101 | sin cambios |
  | Regresión de etapas | `StagesOrder.test.tsx` y `StagesPage.test.tsx` sin tocarlos, con `isStageListUnconfirmed` y `useStageListUnconfirmed()` delegando en `isListUnconfirmed` | en verde |
- **Green (implementación)**: `CategoriesPage`, `CategoryListItem` (con `triggerRef`; el `[⋮]`
  nunca se deshabilita), diálogo de categoría (con `duplicateCheckList`, `ui.md` §16.3),
  `features/configuration/categories/api.ts` (las cuatro mutaciones esperan su `invalidateQueries`,
  §11.3); ruta `settings/categories`; enlace en S-08. Lista no confirmada (`ui.md` DD-F16, BR-F16,
  INV-F13, §14.3, §15.5): `api/listConfirmation.ts` con `isListUnconfirmed(client, queryKey)` y
  `useListUnconfirmed(queryKey)`, que es la condición que hoy está en `stages/api.ts`;
  `isStageListUnconfirmed` y `useStageListUnconfirmed()` pasan a llamarla con
  `['settings','stages']`, sin cambiar firma. `CategoriesPage` pasa `duplicateCheckList = null` con
  la lista no confirmada y lleva el destino de foco pendiente (uno solo) con el algoritmo de §14.3;
  `focusTargetAfterRemoval` suma `remainingIds` opcional (sin él, igual que antes). Seguimiento de
  T-002-F202 (`ui.md` BR-F15 punto 3, §14.2 C-03, §16.2): `StageSchemaContext` suma
  `listConfirmed` (con `false` no evalúa el nombre repetido ni las reglas del pipeline: `afterTypeChange`
  al editar y `afterCreate` al crear) y `StageFormDialog` le pasa `listOutdated === null`; nada más
  cambia en etapas.
- **Refactor**: compartir con etapas el patrón de fila con menú (sin un componente genérico si
  obliga a más de dos *props* de configuración); una sola función de refoco por id que no le quita el
  foco a un control que la persona eligió (como en `StagesPage`); la condición de lista no
  confirmada leída una sola vez en `CategoriesPage`, y ninguna definición de la condición fuera de
  `api/listConfirmation.ts`.

**Checkpoint Fase F3**: `npm run check` en verde + prueba independiente.

---

### Fase F4 — Historia 4: Catálogo (P2)

**Objetivo**: el Administrador crea, edita, archiva y restaura ítems con unidad y precio de
referencia opcional, sin punto flotante; el Operador consulta el catálogo.

**Prueba independiente**: con el backend (Fase 6): crear "Portón corredizo" (unidad, USD 4.500,00) y
"Soldadura" (Otra: "jornada", ARS 25.000), ver "USD 4.500,00 por unidad" en la lista, borrar el
precio de "Portón corredizo" (pasa a "Sin precio de referencia"), archivarlo y restaurarlo desde la
lista. En un celular con teclado numérico de punto, "4500.50" se guarda como 4.500,50.

**T-002-F401 [T] — Formulario de ítem: esquema, cambios y descripción del precio** · Historia 4.1,
P-9, BR-F9, BR-F10, INV-F5, INV-F9, INV-F10, DD-F8, DD-F11, `ui.md` §14.5, §16.3
- **Red** (unitarios):

  | Función | Caso | Esperado |
  |---|---|---|
  | `catalogItemSchema` | nombre vacío / 121 *code points* / 120 | `required` / `too_long` / ok |
  | | "Otra" sin nombre de unidad / con 21 / "Hora" con nombre de unidad | `unit_label` `required` / `too_long` / ok (se ignora) |
  | | importe `""` / `"4.500,50"` / `"abc"` / `"90.071.992.547.409,92"` | sin precio / 450050 / error de formato / "El importe es demasiado grande." |
  | `toCatalogItemCreate` | importe vacío / con importe y USD / descripción `"  "` / unidad "Hora" con etiqueta escrita | `reference_price: null` / `{ amount_cents: …, currency: 'USD' }` / `description: null` / sin `unit_label` |
  | `catalogItemChanges` | sin cambios | `{}` |
  | | solo el precio, de USD 4.500,00 a USD 5.000,00 | `{ reference_price: { amount_cents: 500000, currency: 'USD' } }` |
  | | importe borrado | `{ reference_price: null }` |
  | | de "Otra" (jornada) a "Unidad" | `{ unit: 'unit' }` (el servidor descarta `unit_label`) |
  | | de "Hora" a "Otra" con "jornada" | `{ unit: 'other', unit_label: 'jornada' }` |
  | | descripción borrada | `{ description: null }`; nunca `name: null` ni `unit: null` (INV-F9) |
  | `catalogItemFormValues` | `null` con moneda base USD / un ítem con precio | unidad "Unidad", moneda USD, importe vacío / importe `"4.500,00"` (con `formatMoneyInput`) |
  | `describeCatalogPrice` | sin precio, `square_meter` / USD 450000, `unit` / ARS 2500000, `other` "jornada" | "Por m² · Sin precio de referencia" / "USD 4.500,00 por unidad" / "ARS 25.000,00 por jornada" (con `formatMoney`) |
  | `catalogUnitLabels` | cada unidad | su texto (`Record`) |
- **Green (implementación)**: `features/configuration/catalog/schemas.ts` y `labels.ts`.

**T-002-F402 [T] — Pantallas del catálogo** · Historia 4 (1, 3), FR-005, FR-008, BR-F1, BR-F8 a
BR-F10, BR-F12, BR-F13, INV-F6, INV-F8, INV-F9, INV-F13, DD-F1, DD-F6, DD-F7, DD-F9, DD-F16, DD-F17,
RF-12, `ui.md` §11.3, §14.3 ("Destino del foco, paso a paso"), §14.4, §14.5 y §15.6
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Ajustes | enlace "Catálogo" en "Configuración" |
  | Lista vacía como Administrador / como Operador | "Todavía no hay ítems en el catálogo." con "Nuevo ítem" / sin el botón, con el aviso de solo lectura |
  | Lista con 3 ítems (uno archivado) | cada tarjeta con nombre y precio descrito; "Ver archivados (1)"; "+ Nuevo ítem" mide ≥ 44 px (aserción de estilo en E2E, T-002-F602) |
  | Operador | sin enlaces en los nombres; la descripción completa visible; sin "Restaurar" |
  | "+ Nuevo ítem" → completar → "Guardar ítem" → `201` | `POST` con el cuerpo de `toCatalogItemCreate`; `replace` a la lista (Atrás no vuelve al formulario); toast "Agregaste «Portón corredizo» al catálogo." |
  | Elegir "Otra" | aparece "Nombre de la unidad" con su ayuda; al volver a "Unidad", desaparece |
  | Importe "4500.50" | se guarda 450050 |
  | `422` con `reference_price.amount_cents` `invalid_value` | "El importe es demasiado grande." en "Importe"; foco ahí |
  | Abrir un ítem desde la lista (lista confirmada) | S-17 aparece sin *skeleton* (sembrado desde la lista); `<h1>` "Editar ítem" |
  | Entrar directo a `/settings/catalog/{id}` | *skeleton* "Cargando el ítem" y después el formulario |
  | `GET` → `404` | "No encontramos ese ítem" + "Volver al catálogo" |
  | Cambiar solo el precio → `200` | `PATCH` con solo `reference_price`; toast "Guardamos «Portón corredizo»." |
  | "Guardar ítem" sin cambios | ningún request; toast "No hay cambios para guardar." |
  | Cambiar el nombre y tocar "← Catálogo" | aviso "Tenés cambios sin guardar. ¿Salir igual?" ("Quedarme" con el foco) |
  | "Archivar ítem" → `200` | sin confirmación; toast "Archivaste «…». Lo encontrás en Archivados."; aviso "Este ítem está archivado…" con "Restaurar", que recibe el foco; lo escrito en el formulario se conserva |
  | "Restaurar" en el aviso → `200` | toast "Restauraste «…»."; el aviso desaparece; foco en "Archivar ítem" |
  | "Archivar ítem" con el `POST …/archive` retenido / después `503` | "Archivando…", `aria-disabled="true"` (no `disabled`) y con el foco / el error de §13.1; el foco sigue en "Archivar ítem", otra vez habilitado (nunca `<body>`) |
  | "Restaurar" de W con el `POST …/restore` retenido / después `503` | lo mismo con "Restaurando…" y el foco en "Restaurar" de W |
  | "Restaurar" en la lista de archivados → `200` | el ítem vuelve a la lista activa; foco en el "Restaurar" de la siguiente tarjeta de Archivados (INV-F6; los casos de la lista no confirmada, abajo) |
  | Operador en `/settings/catalog/new` | "Sin permiso" del guard de 001 |
  | Guardar → red caída | `FormAlert` "No hay conexión…" con "Reintentar"; lo escrito se conserva |
- **Red — lista de ítems no confirmada** (`CatalogPage.test.tsx` y `CatalogItemPage.test.tsx`;
  INV-F6, INV-F9, INV-F13, DD-F17). Fixture "catálogo de prueba": activos «Portón corredizo» (`unit`,
  USD 4.500,00), «Soldadura» (`other` "jornada", ARS 25.000,00) y «Ventana corrediza»
  (`square_meter`, sin precio). En Archivados, «Andamio», «Escalera», «Pintura», «Rodillo» y
  «Zócalo», en ese orden. Variante "un archivado": Archivados con «Pintura» sola. "Relectura fallida"
  = el `GET /catalog-items?include_archived=true` que sigue a la escritura responde `503`, y
  `test/gate.ts` retiene respuestas. Para una lectura sin escritura, el test llama a
  `queryClient.invalidateQueries` sobre el `QueryClient` que él mismo creó, como en T-002-F302. No se
  sustituye nada.

  | Caso | Esperado |
  |---|---|
  | "Ver archivados (5)" → "Restaurar Pintura" con el `POST …/restore` retenido | el botón dice "Restaurando…", tiene `aria-disabled="true"` (no `disabled`) y **conserva el foco**; activarlo otra vez con Enter no manda otro `POST` |
  | Se libera el `POST` (`200`) con el `GET` posterior retenido | el botón sigue en "Restaurando…" y con el foco hasta que el `GET` responde (la mutación espera su relectura, INV-F13) |
  | Se libera el `GET`: `200` (Archivados sin «Pintura») | toast "Restauraste «Pintura»."; «Pintura» en la lista activa; "Ver archivados (4)"; foco en "Restaurar Rodillo" (la siguiente) |
  | "Restaurar Pintura" → `200` con relectura fallida | sale un `GET` después del `POST`; toast "Restauraste «Pintura»."; «Pintura» sigue en Archivados y "Ver archivados (5)" no cambia (lista vieja); ningún aviso ni texto nuevo en la pantalla, fuera del toast; el foco sigue en "Restaurar Pintura", otra vez habilitado (nunca `<body>`) |
  | **Restauraciones seguidas** (el caso de DD-F17): después de la fila anterior, "Restaurar Escalera" → `200` → `GET` `200` (Archivados: «Andamio», «Rodillo», «Zócalo») | foco en "Restaurar Rodillo": la siguiente de «Escalera», en el orden al mandar, que sigue en Archivados (se saltea «Pintura»). **No** va a "Restaurar Pintura" ni a `<body>` |
  | Mutación: elegir el destino al mandar o sobre la lista vieja (`focusTargetAfterRemoval` sin `remainingIds`) | el foco va a "Restaurar Pintura" y, cuando esa tarjeta desaparece, queda en `<body>`: falla la fila anterior |
  | **Reemplazo al mandar**: "Restaurar Escalera" → `200` con relectura fallida; después "Restaurar Rodillo" → `200` → `GET` `200` (Archivados: «Andamio», «Pintura», «Zócalo») | foco en "Restaurar Zócalo" (el destino de «Rodillo») |
  | Mutación: el pendiente se reemplaza al responder y no al mandar | el pendiente de «Escalera» se resuelve con la lista de «Rodillo» y el foco va a "Restaurar Pintura": falla la fila anterior |
  | Las dos con la relectura fallida: "Restaurar Pintura" → `200` + `503`; "Restaurar Escalera" → `200` + `503`; después el test invalida la lista → `GET` `200` (Archivados: «Andamio», «Rodillo», «Zócalo») | mientras fallan, las dos tarjetas siguen en Archivados y el foco está en "Restaurar Escalera"; con la lectura buena, el foco va a "Restaurar Rodillo" |
  | Lo mismo, pero antes de la lectura la persona lleva el foco a "+ Nuevo ítem" | el foco se queda en "+ Nuevo ítem" |
  | Lo mismo, la lectura vuelve a fallar (`503`) | las dos tarjetas siguen y el foco sigue en "Restaurar Escalera" |
  | **Una que falla después de otra pendiente**: "Restaurar Pintura" → `200` con relectura fallida; "Restaurar Escalera" → `503` en el `POST`; después el test invalida la lista → `GET` `200` (Archivados: «Andamio», «Escalera», «Rodillo», «Zócalo») | toast de §13.1 para «Escalera»; el foco sigue en "Restaurar Escalera", otra vez habilitado. Con la lectura buena, «Pintura» sale de Archivados y el foco **se queda** en "Restaurar Escalera": el pendiente de «Pintura» se reemplazó al mandar y el de «Escalera» se borró al fallar |
  | Mutación: "Restaurar" `disabled` en lugar de `aria-disabled` | el foco cae en `<body>` mientras espera: fallan la primera fila y la anterior |
  | **Archivados queda vacía** (variante "un archivado"): "Restaurar Pintura" → `200` con relectura fallida; después el test invalida la lista → `GET` `200` (Archivados vacía) | con la relectura fallida, "Ver archivados (1)" y el foco en "Restaurar Pintura"; con la lectura buena, "Ver archivados" desaparece y el foco va a "+ Nuevo ítem" |
  | Con la relectura fallida, "Restaurar Pintura" otra vez | sale el `POST` (no se bloquea; el contrato responde `200` sin cambios) y el toast se repite (RF-12) |
  | Mutación: una mutación del catálogo no espera su `invalidateQueries` | falla la fila "Se libera el `POST` (`200`) con el `GET` posterior retenido" |
  | **Sembrado de S-17 con la lista no confirmada**: S-15 cargada (Portón en USD 4.500,00); el test invalida la lista → `GET` `503`; "Portón corredizo" → S-17, con `GET /catalog-items/{id}` → `200` en USD 5.000,00 (otra persona lo cambió) | *skeleton* "Cargando el ítem" y sale el `GET` del ítem; el formulario muestra "5.000,00" y nunca "4.500,00" |
  | Lo mismo con la lista confirmada (sin invalidar) | S-17 sin *skeleton*, con "4.500,00" (sembrado desde la lista) |
  | Mutación: sembrar siempre | el formulario aparece con "4.500,00": falla la fila del sembrado con la lista no confirmada |
  | **Base del `PATCH`**: S-17 de Portón (USD 4.500,00); cambiar el nombre a "Portón doble"; el test invalida `['settings','catalog-items', id]` → `GET` `200` con USD 5.000,00; "Guardar ítem" | sale `PATCH {name: 'Portón doble'}`, sin `reference_price`; el formulario se reinicia con la respuesta |
  | Lo mismo, pero en lugar de la lectura, "Archivar ítem" → `200` (la respuesta trae USD 5.000,00); después "Guardar ítem" | sale `PATCH {name: 'Portón doble'}`, sin `reference_price`; lo escrito se conservó al archivar |
  | Mutación: la base es la última lectura del ítem (`query.data`) | el `PATCH` lleva `reference_price` con 450000: fallan las dos filas anteriores |
  | **Escrituras desde S-17**: cambiar el precio → "Guardar ítem" → `PATCH` `200` | mientras S-17 sigue montada, no sale ningún `GET /catalog-items/{id}` ni `GET /catalog-items`: la entrada del ítem tiene la respuesta, y la lista, sin observadores, solo queda invalidada. Con "← Catálogo", sale el `GET` de la lista |
  | Mutación: invalidar la lista sin `exact` | sale un `GET /catalog-items/{id}` después del `PATCH`: falla la fila anterior |
  | Alta con la lectura de S-15 fallida: "Guardar ítem" en S-16 → `201`; en S-15, `GET` `503` | toast "Agregaste «…» al catálogo."; la lista que había, sin el ítem nuevo y sin aviso (RF-12) |
- **Green (implementación)**: `CatalogPage`, `CatalogItemNewPage`, `CatalogItemEditPage`,
  `CatalogListItem`, `CatalogItemForm`, `features/configuration/catalog/api.ts`; rutas de §6.1
  (las de escritura dentro de `RequirePermission`); enlace en S-08.
  - **Mutaciones** (`ui.md` DD-F17, INV-F9, INV-F13, §11.3, §14.4, §14.5, §15.6): las cuatro escriben
    la respuesta en `catalogItem(id)` y devuelven en `onSuccess` la promesa de
    `invalidateQueries(catalogItems)` con `exact: true`, como `reloadCategories`.
  - **Sembrado**: `useCatalogItem` siembra con `initialData` solo si
    `isListUnconfirmed(client, catalogItems)` es `false`.
  - **Botones que esperan**: `CatalogListItem` suma `restoreRef`; con `restorePending`, muestra
    "Restaurando…" con `aria-disabled` (no `disabled`) e ignora la activación. Lo mismo "Archivar
    ítem" y "Restaurar" de W en S-17.
  - **Destino del foco**: el destino pendiente (§14.3, pasos 2 a 5) sale de `CategoriesPage` a
    `features/configuration/usePendingFocus.ts` (firma en `ui.md` §16.4) y lo usan `CategoriesPage`
    y `CatalogPage`. Los tests de T-002-F302 no se tocan y siguen en verde.
  - **Base del `PATCH`**: `CatalogItemEditPage` calcula `catalogItemChanges` contra la base del
    formulario (el ítem con el que se inició o se reinició al guardar), no contra `query.data`.
  - **Condición**: ninguna definición nueva; se usan `useListUnconfirmed` e `isListUnconfirmed` de
    `api/listConfirmation.ts`, cuyo comentario pasa a nombrar también el catálogo.
- **Refactor**: una sola `CatalogItemForm` para alta y edición. La condición de lista no confirmada
  se lee una sola vez en `CatalogPage` y se pasa a `usePendingFocus`. No queda ninguna copia del
  algoritmo de §14.3 fuera del hook. El aspecto de `aria-disabled` igual al de `disabled` se define
  en un solo lugar, sin repetir clases en cada pantalla.

**Checkpoint Fase F4**: `npm run check` en verde + prueba independiente.

---

### Fase F5 — Historias 2 y 6: Nombres personalizados (terminología en toda la app) y condiciones (P3, P2)

**Objetivo**: la terminología se lee del servidor y se aplica en toda la interfaz con sesión,
incluidos los textos de 001; el Administrador edita los nombres (con género) y las condiciones por
defecto; el Operador los consulta.

**Prueba independiente**: con el backend (Fase 7): cambiar Proyecto por "Obra"/"Obras" femenino y
Presupuesto por "Cotización"/"Cotizaciones" femenino; sin recargar, Ajustes dice "Etapas de las
obras" y "Condiciones de las cotizaciones", y Datos de la empresa dice "Se usan en los PDF de tus
cotizaciones."; recargar `/` no muestra "Proyectos" ni un instante. Definir 30 días y un texto de
condiciones, y verlos como Operador. Con la red cortada solo para `/settings/labels`, la app arranca
con los nombres por defecto.

**T-002-F501 [T] — Terminología conectada: carga, espera y textos de 001** · Historia 2, P-3,
ADR-030, BR-F11, INV-F1, INV-F2, INV-F10, DD-F2, DD-F3, RF-5, `ui.md` §9
- **Red**:

  | Caso | Resultado observable |
  |---|---|
  | `test/msw/handlers.ts` sin handler de `GET /settings/labels` y el shell montado | un test de 001 que monta el shell falla por la petición no interceptada (el rojo de RF-5); con el handler por defecto (nombres de la plantilla), pasa |
  | Sesión presente, `/settings/labels` retenido | encabezado y navegación visibles; en `<main>`, el indicador de carga (`role="status"`); el contenido de la pantalla todavía no está (INV-F2) |
  | `/settings/labels` responde con "Obra" | `<main>` pinta la pantalla con "Obra"; nunca aparece "Proyecto" en el DOM antes |
  | `/settings/labels` → `500` | `<main>` pinta con los nombres por defecto, sin aviso |
  | `/settings/labels` → `401` | salida de sesión de 001 (`reason=session_expired`) |
  | Navegar a la app con la sesión ya en caché | `GET /settings/labels` sale una vez por usuario, en paralelo con el chunk del shell (la precarga del guard; no sale durante una salida de sesión, INV-F22 de 001) |
  | Usuarios (estado vacío) e Invitar (rol Operador) con la variante renombrada | "…para que cargue comitentes y obras." / "Carga comitentes, obras, cotizaciones y cobros. No ve finanzas ni ajustes." |
  | Datos de la empresa con la variante renombrada | "Se usan en los PDF de tus cotizaciones." |
  | Los mismos textos con los nombres por defecto | idénticos a los de 001 (los tests existentes de 001 pasan sin cambios) |
  | `terminologyLiterals.test.ts` (INV-F1) | pasa; con un archivo de *fixture* que tiene "Nuevo proyecto" en un JSX, falla nombrando el archivo |
  | Esquema de nombres: singular o plural vacío / 41 *code points* / emoji cuenta 1 | `required` / `too_long` / ok |
- **Green (implementación)**: `api/labels.ts` con `labelsQuery` y `useTerminology()` sobre la caché;
  precarga en `GuardedSession`; espera de `<main>` en `AppShell`; handler por defecto en
  `test/msw/handlers.ts`; los textos de §9.4 con `useTerminology()`; `terminologyLiterals.test.ts`;
  esquema de `features/configuration/labels/schemas.ts`.
- **Refactor**: que `useTerminology()` memoice por referencia de `Labels`.

**T-002-F502 [T] — Pantallas de nombres y condiciones** · Historias 2 y 6, FR-002, FR-007, FR-008,
P-10, P-F4 (aprobada), BR-F1, BR-F11, BR-F13, INV-F8, `ui.md` §14.6, §14.7, §15.3
- **Red**:

  | Interacción | Resultado observable |
  |---|---|
  | Ajustes | enlaces "Nombres personalizados" y "Condiciones de los presupuestos" |
  | S-18 como Administrador | tres grupos "Proyecto", "Cliente", "Presupuesto" con singular, plural y género; "Así se va a ver: «Nuevo proyecto», «Los proyectos cerrados»."; la aclaración de que los nombres de etapas y categorías ya cargados no cambian (P-F4) |
  | Cambiar Proyecto a "Obra", "Obras", Femenino | la vista previa dice "«Nueva obra», «Las obras cerradas»" sin enviar nada |
  | "Guardar nombres" → `200` | `PUT /settings/labels` con las tres entidades; toast "Guardamos los nombres."; sin recargar, `<h1>` de Etapas dice "Etapas de las obras" al navegar; la etapa sembrada "Presupuesto" conserva su nombre |
  | `422` con `project.singular` `too_long` | error "…(máximo 40 caracteres)." en el singular de Proyecto; foco ahí |
  | Salir con cambios | aviso de cambios sin guardar |
  | S-18 como Operador | "Proyecto: Obra / Obras, femenino" (texto, sin campos) y el aviso de solo lectura |
  | S-19 con 15 días y sin condiciones | "Validez" 15; "Condiciones comerciales" vacío; ayuda "0 de 2.000." |
  | Validez "0" / "366" / "abc" / "30" | error "Tiene que ser un número de días entre 1 y 365." en los tres primeros, sin request / ok |
  | Condiciones con 2.001 *code points* (pegadas) | se ve todo lo pegado; al guardar, error "…(máximo 2.000 caracteres)." sin request |
  | Condiciones "   " → "Guardar condiciones" → `200` | `PUT` con `terms: null`; toast "Guardamos las condiciones." |
  | S-19 como Operador | "Validez: 15 días" y "Sin condiciones por defecto." |
  | Título de S-19 con Presupuesto renombrado a "Cotización" femenino | "Condiciones de las cotizaciones"; bajada "Se proponen al crear una cotización. Cambiarlas no toca las que ya creaste." |
  | Guardar → `503` | `FormAlert` con "Reintentar"; lo escrito se conserva |
- **Green (implementación)**: `LabelsPage`, `EntityLabelFieldset`, `QuoteDefaultsPage`,
  `useReplaceLabels`, `features/configuration/quoteDefaults/api.ts` y su esquema; rutas
  `settings/labels` y `settings/quote-defaults`; enlaces en S-08.
- **Refactor**: que la vista previa use `terminologyFrom` y no arme concordancias propias.

**Checkpoint Fase F5**: `npm run check` en verde + prueba independiente.

---

### Fase F6 — Verificación: end-to-end, accesibilidad y performance

**Objetivo**: los flujos de configuración funcionan de punta a punta contra el binario; la
accesibilidad y los presupuestos de 002 están verificados y reportados; la documentación queda al
día. No se construye nada nuevo: se cierran huecos.

**Prueba independiente**: los E2E de T-002-F601 y T-002-F602 en verde y los reportes de T-002-F603
y T-002-F604 adjuntos.

**T-002-F601 [T] — E2E: una herrería configurada desde la interfaz** · SC-001, FR-001 a FR-008
- **Red** (Playwright, Chromium en cada PR y WebKit antes de liberar, contra el binario; un solo
  flujo en `company-configuration.spec.ts`):

  | Paso | Esperado |
  |---|---|
  | Registro con "Genérico" | panel |
  | Nombres: Proyecto → "Trabajo"/"Trabajos" masculino | Ajustes dice "Etapas de los trabajos" |
  | Etapas: renombrar "En curso" → "En taller"; agregar "Colocación" (abierta) antes de "Finalizado"; subir "Colocación" una vez; intentar eliminar "Finalizado" | orden final esperado; explicación de la acción bloqueada |
  | Categorías: agregar "Hierros", "Pintura" y "Electrodos" de egreso; archivar "Alquiler" | listas esperadas |
  | Catálogo: "Reja de ventana" (m², sin precio), "Portón corredizo" (unidad, USD 4.500,00), "Soldadura" (Otra "jornada", ARS 25.000) | tarjetas con el precio descrito |
  | Condiciones: 30 días y un texto | guardadas |
  | Un Operador invitado (flujo de 001) | ve las cinco pantallas en solo lectura; ninguna muestra "Sin permiso" |
- **Green**: pasa, sin cambios de código de producción (si hace falta uno, va con su test en esta
  rama).

**T-002-F602 [T] — E2E de accesibilidad y tamaños** · NFR-F06 de 001, NFR-F3, NFR-F4, `ui.md` §18
- **Red** (`configuration-accessibility.spec.ts`):

  | Caso | Esperado |
  |---|---|
  | axe en S-13 a S-19 y en los diálogos C-03, C-04 y C-05, como Administrador y como Operador | sin violaciones |
  | 320 y 375 px en cada pantalla, con el menú de acciones abierto en una fila de nombre largo | sin scroll horizontal; el menú dentro del viewport |
  | Botones, enlaces con aspecto de botón, disparadores de menú y etiquetas de opciones de 002 | ≥ 44×44 px |
  | Listas de enlaces y de tarjetas de 002 | objetivos vecinos separados ≥ 8 px (P-F3) |
  | Teclado: mover una etapa con el menú | el foco queda en "Acciones para {nombre}" de la misma etapa |
- **Green**: pasa.

**T-002-F603 — Verificación manual de accesibilidad** · NFR-F3, NFR-F7, S-F6, RF-9, RF-10, BR-F15, `ui.md` §18,
§19.2
- Checklist: S-13 y S-14 de punta a punta solo con teclado; VoiceOver (macOS o iOS) y, si hay, NVDA
  en mover (anuncios "Moviendo «…»…" y de posición), eliminar y archivar (destino del foco) y en los
  diálogos; dos movimientos seguidos en filas distintas: qué anuncia el lector en los ítems
  deshabilitados y si el recorrido con flechas los incluye (S-F6; si el estado no se anuncia, se
  aplica el respaldo de S-F6); zoom 200 %; `prefers-reduced-motion`; contraste de los tokens
  `--stage-*` con una herramienta; "Moviendo…" inmediato al toque en un celular, y cuánto se nota la
  espera entre dos movimientos con la red del celular (RF-9); la lista no confirmada (red cortada
  en las DevTools después de agregar una etapa): qué anuncia el lector al aparecer el aviso, los ítems
  deshabilitados y adónde va el foco al recuperarse; en un celular, desplazar "Nueva etapa" con el
  dedo hasta "Cancelar" (el E2E solo prueba el teclado). Resultado en el reporte de la fase, con
  cada hallazgo y su corrección (o su decisión). Lo que no se pueda verificar se dice ("no
  verificado en NVDA").

**T-002-F604 [T] — Performance** · NFR-F1, NFR-F2, NFR-F6, ADR-030, RF-1, RF-8, DD-F18, INV-F14, S-F9, RF-13
- Tamaño gzip de cada chunk de S-13 a S-19 (`vite build`); LCP p75 de `/` con la espera de nombres
  (como T-F704 de 001); render de la lista del catálogo con un *fixture* de 1.000 ítems en un Android
  de gama media (o el perfil de CPU de Lighthouse). Si el LCP de `/` pasa de 2,5 s, se aplica la
  salida de RF-1 y se vuelve al arquitecto.
- **Estado 2026-12-04 (NFR-F1 y NFR-F2 cumplen; NFR-F6 no cumple y el riesgo queda aceptado)**: sobre
  `bb8905a` y la rama, Lighthouse 13.5.0 mobile (`simulate`), Chrome 156 y el binario en
  `https://localhost:8443`. NFR-F1: el mayor chunk propio de S-13 a S-19 pesa 7,79 KB gzip (S-13) y el
  mayor compartido, `schemas`, 19,61 KB (≤ 40 KB). NFR-F2: `/` con sesión da LCP p75 **2095 ms**
  (10 corridas intercaladas; 2055 ms en `836c807`, antes de F501) y **2064 ms** en el colector con
  `rootSession` (corrida local de 5). NFR-F6: paso 1 de DD-F18 aplicado (un `Intl.NumberFormat` por
  moneda): el render tras la respuesta, p75 con 4x, baja de 780 a **619 ms**. Decisión del paso 2:
  R1 = 619 ms, W = 601,0 ms, L = 81,7 ms, L / W = 0,136 y proyección R1 × (1 − L / W) = 535 ms (> 500),
  así que **no se aplicó**. NFR-F6 no cumple; RF-8 queda como riesgo aceptado (decisión del usuario,
  2026-12-04), lo retoma 005. Tiempo desde el clic 855 ms y carga en frío 1503 ms (sin objetivo). El
  colector mide `/` con sesión y el validador rechaza trazas con sesión y correos reales. Todo es
  proxy en una máquina Intel de 2020, sin Android real. Reporte y datos:
  [`evidencia/t-002-f604/README.md`](evidencia/t-002-f604/README.md).
- **Decisiones del usuario (2026-12-04)** (`ui.md` DD-F18, INV-F14, S-F9, NFR-F2, NFR-F6, §21, RF-8,
  RF-13):
  1. NFR-F6 se mide como render tras la respuesta (p75, CPU 4x, recorrido desde Ajustes). El tiempo
     desde el clic se informa sin objetivo.
  2. "Optimizar el render" sin cambio visible (ni de interacción, textos, orden o foco), por pasos y
     con traza. El paso 1 siempre se aplica. El paso 2 entra solo con el criterio de DD-F18. Si después
     de los pasos aplicados sigue arriba de 500 ms, el riesgo queda aceptado y lo retoma 005. No se
     pagina, no se aplica `content-visibility` y no se aplica otra salida sin una decisión nueva.
  3. En la misma tarea, el colector de performance del CI mide además `/` con sesión iniciada
     (NFR-F2).

  Una sola rama desde `main`, nombrada por funcionalidad (p. ej. `perf/catalog-list-render`). El
  paso 2, si entra, va en la misma rama, después de la medición del paso 1.
- **Paso 1 — diagnóstico** (no es un test; lo pide S-F9). Con un *build* local de `main` que agrega
  los *sourcemaps* (`vite build --sourcemap` y el binario con ese `dist`; nada de eso se commitea),
  una corrida con 4x del recorrido "dentro de la app" con 1.000 ítems, grabando la traza de Chrome. En
  la ventana "render tras la respuesta" (desde que termina `GET /catalog-items` hasta la marca de
  pintada), se anotan cuatro valores: el reparto por categoría del resumen del panel Performance
  (*Scripting*, *Rendering* con estilo y *layout*, y *Painting*); el tiempo total de
  `Intl.NumberFormat` (construcción); el tiempo total de `Link` de React Router (su render con los
  *hooks*, sus efectos y su `ref`); y la duración de la ventana. Solo el resumen va al reporte; la
  traza cruda no se sube. Si DevTools no muestra los nombres originales, se dice, y el paso 2 se
  decide con el respaldo de S-F9.
- **Paso 1 — Red: formateador por moneda** (DD-F18, INV-F14):

  | Archivo | Caso | Esperado | Hoy |
  |---|---|---|---|
  | `lib/money.test.ts` | Módulo nuevo (`vi.resetModules()` e import dinámico) con `Intl.NumberFormat` espiado: `formatMoney` tres veces en ARS y dos en USD | El constructor se llama dos veces, una por moneda, con `'es-AR'` y `{ style: 'currency', currency, currencyDisplay: 'code' }`. Cada texto es igual al del oráculo `Intl` (S-F2) | Falla: cinco |
  | `lib/money.test.ts` | La tabla actual (0, 1 centavo, 4.500,00 y 2^53 − 1 exacto, en ARS y USD), corrida dos veces seguidas sobre el mismo módulo | El mismo texto en las dos pasadas: el formateador reutilizado no guarda estado | Pasa (caracterización) |
  | `CatalogPage.test.tsx` | 200 ítems activos (`buildCatalogItem`: dos monedas, precio en 4 de cada 5, sin descripción) servidos con `serveCatalog`, con `Intl.NumberFormat` espiado antes de montar | 200 tarjetas, cada una con su precio descrito (oráculo: `describeCatalogPrice`), y el constructor llamado **dos veces como mucho** | Falla: ~160 |
  | E2E sin cambios (`configuration-accessibility.spec.ts`, `company-configuration.spec.ts`) | axe en S-15 (Administrador y Operador), tamaños ≥ 44 px, separación ≥ 8 px y tarjetas con el precio descrito; Chromium en el PR y WebKit antes de liberar | En verde antes y después | Pasa |

  El test de pantalla usa 200 ítems y no 1.000: alcanza para distinguir "uno por fila" de "uno por
  moneda" y el test sigue rápido en jsdom. La cota de dos como mucho vale aunque otro test del archivo
  ya haya calentado el formateador (en ese caso, el constructor no se llama).
- **Paso 1 — Green**: `lib/money.ts` guarda en el módulo un `Intl.NumberFormat` por moneda, creado la
  primera vez que se formatea esa moneda. No se crea al importar el módulo: así no lo pagan las
  pantallas que no muestran importes, y el test puede espiar el constructor. Mismas opciones y misma
  entrada (el decimal exacto como texto). La firma de `formatMoney` no cambia; `formatMoneyInput`,
  `parseMoneyInput` y los componentes no se tocan.
- **Paso 1 — medición** (binario de la rama con `make build`; scripts del reporte):
  1. `render-catalogo.mjs OUT URL 1000 10`, con los mismos parámetros: 1x, 4x y 6x; en frío y
     dentro de la app; 412 × 823; 1 calentamiento y 10 corridas. En la misma máquina del reporte si
     se puede. Si no, se mide también `bb8905a` en la máquina nueva, intercalado, para comparar
     contra el mismo hardware.
  2. La traza del diagnóstico, repetida sobre la rama (con *sourcemaps*), con los mismos cuatro
     valores.
  3. El resultado va a una sección nueva del reporte ("Después del paso 1 de DD-F18"), con los datos
     en `datos/catalogo-1000-paso-1/`, validados con `validate-performance-evidence.mjs`.
  4. **Decisión del paso 2, con los números escritos en el reporte y en el PR**. R1 es el p75 del
     render tras la respuesta con 4x, dentro de la app; W, la duración de la ventana en la traza del
     paso 1; L, el tiempo total de `Link` en esa ventana. Se escriben R1, W, L, L / W y la proyección
     R1 × (1 − L / W).
     - Si R1 ≤ 500 ms, NFR-F6 cumple y el paso 2 no se aplica.
     - Si R1 > 500 ms, R1 × L / W ≥ 50 ms y R1 × (1 − L / W) ≤ 500 ms, se aplica el paso 2.
     - En cualquier otro caso, el paso 2 no se aplica: RF-8 queda como "riesgo aceptado (decisión del
       usuario, 2026-12-04), lo retoma 005", y se sigue con el colector y el checkpoint.
- **Colector de CI con sesión — Red** (NFR-F2, `ui.md` §9.3):

  | Archivo | Caso | Esperado | Hoy |
  |---|---|---|---|
  | `web/scripts/validate-performance-evidence.test.mjs` (Vitest con `// @vitest-environment node`; cada caso arma una carpeta temporal, corre el script con `node` y mira el código de salida y el mensaje) | Evidencia anónima como la de hoy | Pasa: "Safe to upload" | Pasa |
  | | Un `simulate-01-root-session-0.trace.json` o un `simulate-01-root-session-0.devtoolslog.json`, aunque estén limpios | Falla: las corridas con sesión nunca guardan trazas ni registros de protocolo | Falla: hoy pasa |
  | | Un `simulate-01-root-session.report.json` con una dirección de correo de un dominio que no es `example.test` (por ejemplo, en el *snippet* del elemento LCP) | Falla | Falla: hoy pasa |
  | | El mismo informe con `perf-<uuid>@example.test` | Pasa | Pasa |
  | | Rutas de paquetes y archivos con `@` que no son correos (`node_modules/@tanstack/…`, `icono@2x.png`) | Pasa: sin falsos positivos | Pasa |
  | | Una cabecera `Cookie` o `Set-Cookie` (en diccionario o en pares `{name, value}`) o un `associatedCookies` | Falla, sin cambios | Pasa |
  | Colector: corrida local contra el binario con HTTPS, como la del reporte, descrita en el PR | `node scripts/collect-performance-evidence.mjs DIR` | `statistics.json` con `rootSession`: 5 muestras, `finalPaths` todos `/` y `labelsRequested` verdadero en las 5. Ningún `*-root-session-0.trace.json` ni `*-root-session-0.devtoolslog.json`. El validador pasa | Falla: no hay `rootSession` |
  | | Las *cookies* del Chrome con sesión se borran después del registro (prueba a mano) | El colector falla con un mensaje de sesión perdida ("ended at /login") y no escribe estadísticas de `rootSession` | — |
- **Colector de CI con sesión — Green** (`web/scripts/collect-performance-evidence.mjs`,
  `validate-performance-evidence.mjs` y `ci.yml`; extiende T-F704 de 001):
  1. **Sesión, sin datos personales.** Antes de las corridas, el colector abre un Chrome propio con
     el mismo binario y las mismas banderas que la CLI (`chromium.executablePath()`,
     `--headless=new --no-sandbox`), con un puerto de depuración. Usa un perfil temporal fuera de la
     carpeta de evidencia, que se borra al terminar, en un `finally`. En ese Chrome crea una cuenta
     nueva por la interfaz, como el script del reporte: `/signup` con "Persona de prueba", la empresa
     "Empresa de prueba de performance", la plantilla "Genérico", un correo
     `perf-<uuid>@example.test` generado en memoria y una contraseña de prueba fija del script. No es
     un secreto: la cuenta vive solo en la base del job (en una corrida local, queda en la base de
     desarrollo). Después espera el panel, deja la pestaña en `about:blank` y cierra las demás. La
     *cookie* de sesión queda solo en ese perfil. El correo, la contraseña y la *cookie* no se
     escriben en ningún archivo, log ni argumento de línea de comandos. Hay un solo registro por
     corrida del job. Si el límite de registros por IP que ya gastaron los E2E lo impide (T-F702), el
     paso reinicia el servidor antes de medir, como se hace entre los dos grupos de Playwright.
  2. **Corridas.** El plan suma la ruta `root-session` (URL `https://localhost:8443/`), con 1
     calentamiento descartado y 5 corridas `simulate`, intercaladas con `login` y `root`. Los pares
     impares van en el orden `login`, `root`, `root-session`, y los pares al revés. Cada corrida usa
     la CLI de Lighthouse 13.5.0 con `--port` del Chrome con sesión y los mismos argumentos que las
     otras rutas (`--preset=perf`, `--form-factor=mobile`, `--throttling-method=simulate`,
     `--only-categories=performance`, salida JSON y HTML), **sin `--save-assets`**: la traza y el
     `devtoolslog` llevarían la *cookie* en las cabeceras de los requests, y el validador no limpia,
     falla. Si la CLI no se conecta al Chrome que ya existe (S-F9), se usa la API de Node de
     Lighthouse con la misma configuración, y se guardan el JSON y el HTML del informe. Las dos
     corridas de diagnóstico con `devtools` siguen siendo solo de `login` y `root`.
  3. **Comprobaciones por corrida** (cualquiera que falle hace fallar el paso): las de hoy (versión,
     método, auditorías requeridas y `benchmarkIndex`); que el *pathname* de `finalDisplayedUrl` sea
     `/` (si terminó en `/login`, la sesión se perdió: "session lost"); y que la auditoría
     `network-requests` tenga un request a `/api/v1/settings/labels`, que prueba que corrió la espera
     de §9.3.
  4. **Dónde queda.** Todo va a la misma carpeta de evidencia (`$RUNNER_TEMP/lighthouse-evidence`):
     `warmup-00-root-session.report.{json,html}`, `simulate-0N-root-session.report.{json,html}` y sus
     `.log`. `run-plan.json` y `runs.json` incluyen la ruta nueva. `statistics.json` suma
     `rootSession`, con `samples`, `medianLcpMs`, `p75LcpMs` (rango más cercano: la 4.ª de 5, como las
     otras rutas), `benchmarkIndex`, `observedLcpMs`, `discardedWarmup`, `finalPaths`,
     `labelsRequested` y `budgetMs: 2500` (NFR-F2). El resultado se informa y no bloquea, igual que
     `root` y `login`. Sube en el artefacto `lighthouse-mobile-reports` de siempre, después del
     validador.
  5. `environment.json`: las notas dicen qué rutas corren sin sesión (con el perfil anónimo de la
     CLI) y que `root-session` corre en un Chrome con una cuenta de prueba creada en el momento, sin
     trazas ni registros de protocolo.
  6. `capture-performance-panel.mjs` no cambia: abre las trazas de `login` y `root`, y `root-session`
     no tiene traza.
  7. `validate-performance-evidence.mjs` sigue fallando cerrado, sin limpiar nada: (a) falla si hay
     una traza o un `devtoolslog` de una corrida `root-session`; (b) falla con cualquier cadena con
     forma de correo (parte local y dominio con al menos un punto) cuyo dominio no sea
     `example.test`. Si el Red muestra falsos positivos, las excepciones son literales y comentadas,
     como el ejemplo de `Cookie` de la ayuda de la CLI. (c) Las reglas de hoy no cambian. El mensaje
     final menciona las reglas nuevas.
  8. `vitest.config.ts`: `include` suma `scripts/**/*.test.mjs` (el archivo declara el entorno
     `node`). Lo corre `npm test`, sin comandos nuevos.
- **Paso 2 (condicional) — enlace nativo con navegación delegada.** Se aplica solo si la decisión de
  la medición del paso 1 dio "se aplica". Si no, esta parte no se implementa: no entran
  `useListLinkNavigation`, ni la regla de ESLint, ni INV-F15, ni sus tests.
  - **Red**: primero las filas de caracterización, que pasan con `Link` y tienen que seguir pasando;
    después las que fallan.

    | Archivo | Caso | Esperado | Hoy |
    |---|---|---|---|
    | `CatalogPage.test.tsx` | Administrador: clic en «Portón corredizo» (activos) y en el nombre de un archivado | S-17 de ese ítem, sin recarga | Pasa (caracterización) |
    | | Administrador: Ctrl + clic en «Portón corredizo» | Sigue en S-15 y el clic no queda `defaultPrevented` | Pasa con `Link` (caracterización: fija la paridad) |
    | | Administrador: el nombre de cada tarjeta | Rol `link`, nombre accesible igual al nombre del ítem, `href` igual a `/settings/catalog/{id}` | Pasa (caracterización) |
    | | Operador | Sin enlaces y con la descripción, como hoy | Pasa (caracterización) |
    | `useListLinkNavigation.test.tsx` (router real con `createMemoryRouter`, rutas `/a` y `/b`; en `/a`, un `<a href="/b">` con el manejador) | Clic simple | La ubicación pasa a `/b` y el evento queda `defaultPrevented` | Falla: el hook no existe |
    | | Clic con Ctrl, con Meta, con Shift y con Alt (una fila cada uno) | La ubicación sigue en `/a` y el evento **no** queda `defaultPrevented`: lo resuelve el navegador | Falla |
    | | Clic con `button: 1`; enlace con `target="_blank"`; enlace con `download` | Igual que la fila anterior | Falla |
    | | Un `onClick` que envuelve al manejador y ya llamó a `preventDefault()` | La ubicación sigue en `/a` | Falla |
    | | Enter con el foco en el enlace (`user-event`) | La ubicación pasa a `/b` | Falla |
    | | Dos renders del componente que usa el hook | El manejador es la misma función | Falla |
    | ESLint (`npm run lint`) | `CatalogListItem.tsx` importa `Link` o `NavLink` de `react-router` | Error con el mensaje de DD-F18 / INV-F15 | Falla: la regla nueva sobre el código de ese momento es el Red |
  - **Green**:
    1. `features/configuration/catalog/useListLinkNavigation.ts`, con la firma de DD-F18. Estable
       entre renders: depende solo de `useNavigate()`. Navega a
       `event.currentTarget.getAttribute('href')` y replica la regla de `Link`: botón principal, sin
       modificadores, sin `download`, `target` vacío o `_self` y sin `defaultPrevented`. Sin
       `startTransition`, porque el router no usa `useTransitions`.
    2. `CatalogListItem`: suma la prop `onItemLinkClick`, requerida. El nombre pasa a ser un `<a>`
       con `href` igual a `/settings/catalog/{id}` (el mismo `to` de hoy), las clases de hoy y ese
       manejador. Ningún otro cambio de estructura, clases ni textos; sigue siendo de presentación.
    3. `CatalogPage`: un solo `useListLinkNavigation()` y el mismo manejador para las filas activas
       y las archivadas. `usePendingFocus`, `restoreRefFor` y `ArchivedSection` no cambian.
    4. `eslint.config.js`: en `CatalogListItem.tsx`, `no-restricted-imports` de `Link` y `NavLink`
       de `react-router`, con el mensaje "DD-F18 / INV-F15: the catalog row uses a native <a> with
       useListLinkNavigation". El bloque nuevo reemplaza las opciones de la regla para ese archivo,
       así que tiene que repetir las restricciones de la feature, como el bloque de
       `routeGuards.tsx`.
    5. Documentación viva en el mismo cambio: INV-F15 en §10.2; la fila del Administrador en §14.4;
       la prop en §16.3; la firma en §16.4; el archivo en §20; y en §27, las filas del router, de una
       segunda lista larga y de `Link` en la fila. En el estado de T-002-F604 se anota que el paso 2
       se aplicó, con R1, L / W y la proyección.
  - **Medición**: `render-catalogo.mjs` con los mismos parámetros y la traza, como en el paso 1.
    Además, para probar que no hay cambio visible: capturas de S-15 a 375 px en Chromium y WebKit,
    antes (rama con el paso 1) y después, con Administrador con 5 ítems y Archivados abierta, y con
    Operador. Se comparan píxel a píxel con una spec de Playwright local que no se commitea. La
    diferencia tiene que ser cero, o estar explicada en el PR. El resultado va a una sección nueva
    del reporte ("Después del paso 2 de DD-F18"), con los datos en `datos/catalogo-1000-paso-2/`.
- **Veredicto de NFR-F6** (en el reporte, con el último paso aplicado): **cumple** si el p75 del
  render tras la respuesta con 4x, dentro de la app, es ≤ 500 ms. El tiempo desde el clic y la carga
  en frío se informan sin objetivo. Si no cumple, RF-8 queda como "riesgo aceptado (decisión del
  usuario, 2026-12-04), lo retoma 005", y la tarea se cierra igual. Opcional y sin objetivo (RF-13):
  el INP de "Restaurar" con 4x, con 1.000 activos y un archivado.
- **Refactor**: que no quede en `src/` ningún `new Intl.NumberFormat` fuera de `lib/money.ts`; que el
  colector no duplique la configuración de la CLI entre rutas. Si se aplicó el paso 2: que
  `CatalogListItem` siga sin estado y sin red, y que `useListLinkNavigation` no se copie (si una
  segunda lista larga lo necesita, se mueve a `lib/`, según `ui.md` §27).
- **Checkpoint T-002-F604**: `npm run check` y `npm run e2e` (Chromium) en verde; el job de WebKit
  del CI con `rootSession` en `statistics.json` y "Safe to upload"; y el reporte con la sección de
  cada paso aplicado, la decisión del paso 2 con sus números y el veredicto de NFR-F6.

**T-002-F605 — Documentación viva** (`ui.md` §27): estado de cada fase en esta sección; `ui.md` con
lo que cambió al implementar (enmiendas con su aprobación); en `tasks.md` de 001, el estado de los
hallazgos de T-F705 que corrigió T-002-F103 (1, 2, 3 y 5; P-F2 y P-F3).
- **Estado 2026-12-04**: hecho. Estado de F1 a F6 en "Estado" (F6 sin T-002-F603); `ui.md` con la fila
  del registro y "Textos sin espacios" en §18 (T-002-F602), los overrides de `dialog.tsx` en §16.1 y §20,
  la fila de §27 con los módulos auxiliares de performance, y DD-F18 y lo demás de T-002-F604 (#89);
  en `tasks.md` de 001, "Estado T-F705 2026-12-04" (1, 2, 3 y 5 corregidos; 4 sigue abierto).

**Checkpoint Fase F6**: `npm run check` y `npm run e2e` en verde (Chromium; WebKit reportado);
reportes de T-002-F603 y T-002-F604 adjuntos.

---

### Trazabilidad (frontend)

| Requisito / criterio / decisión | Tareas |
|---|---|
| FR-001 Etapas ordenadas con tipo y color | T-002-F201, T-002-F202, T-002-F601 |
| FR-002 Nombres personalizados | T-002-F501, T-002-F502, T-002-F601 |
| FR-003 / FR-004 Categorías y categorías de sistema | T-002-F301, T-002-F302, T-002-F601 |
| FR-005 Catálogo con precio opcional | T-002-F102, T-002-F401, T-002-F402, T-002-F601 |
| FR-007 Condiciones y validez | T-002-F502, T-002-F601 |
| FR-008 Lectura para todos, escritura solo Administrador (UX) | T-002-F202, F302, F402, F502, T-002-F601, T-002-F602 |
| Historia 1 (1 a 5) | T-002-F201, T-002-F202 |
| Historia 2 / P-3 (toda la interfaz) | T-002-F101, T-002-F501, T-002-F502 |
| Historia 3 (1 a 4) | T-002-F301, T-002-F302 |
| Historia 4 (1, 3) | T-002-F401, T-002-F402 |
| Historia 6 | T-002-F502 |
| SC-001 (desde la interfaz) | T-002-F601 |
| Contrato de 001 v0.6.0 (`name_taken`, `Money`), H-1 (resuelto) | T-002-F001 |
| Contrato de 002 v0.1.0, *bundle* multi-spec | T-002-F101 |
| ADR-023 / ADR-029 dinero, INV-F5, DD-F8 | T-002-F102, T-002-F401 |
| ADR-030 terminología, INV-F1, INV-F2, DD-F2, DD-F3 | T-002-F101, T-002-F501, T-002-F604 |
| INV-F3 / DD-F10 cola de etapas | T-002-F202 |
| INV-F11 / DD-F14 / BR-F14 movimientos seguidos (revisión 1 de Codex del PR #49), S-F6, S-F7 | T-002-F103 (`submitBlockedReason`), T-002-F202, T-002-F603 |
| INV-F12 / DD-F15 / BR-F15 lista no confirmada (revisión 2 de Codex del PR #79), S-F8, RF-10 | T-002-F202, T-002-F603 |
| INV-F13 / DD-F16 / BR-F16 lista de categorías no confirmada (durante T-002-F302), RF-11 | T-002-F302, T-002-F402 (`usePendingFocus` compartido) |
| INV-F13 / DD-F17 lista de ítems no confirmada (antes de T-002-F402), RF-12 | T-002-F402 |
| INV-F4 / DD-F5 reglas del pipeline en el cliente | T-002-F201, T-002-F202 |
| INV-F6 foco tras quitar o mover | T-002-F101, T-002-F202, T-002-F302, T-002-F402, T-002-F602 |
| INV-F7 sin ramificar por `system_key` | T-002-F301, T-002-F302 |
| INV-F8 / DD-F1 solo lectura para el Operador | T-002-F202, F302, F402, F502, T-002-F601 |
| INV-F9 `PATCH` mínimo | T-002-F201, T-002-F401, T-002-F402 (base del formulario en S-17) |
| INV-F10 / NFR-F5 largos en *code points* | T-002-F101, T-002-F401, T-002-F501 |
| DD-F6 diálogos y páginas | T-002-F103, T-002-F202, T-002-F302, T-002-F402 |
| DD-F7 una lectura con archivados | T-002-F302, T-002-F402 |
| DD-F9 archivar sin confirmación | T-002-F302, T-002-F402 |
| DD-F11 / §13 errores por contexto y *scope* | T-002-F101, T-002-F202, T-002-F302, T-002-F402, T-002-F502 |
| P-F1 / DD-F4 reordenar sin arrastre (aprobada) | T-002-F202, T-002-F602, T-002-F603 |
| P-F2 / DD-F13 correcciones en componentes compartidos (hallazgos 1 a 3 de T-F705 de 001; aprobada) | T-002-F103, T-002-F602, T-002-F605 |
| P-F3 / DD-F12 `SettingsLinkList` y separación ≥ 8 px (hallazgo 5 de T-F705 de 001; aprobada) | T-002-F103, T-002-F602, T-002-F605 |
| P-F4 / BR-F11 datos sembrados sin renombrar (aprobada) | T-002-F502 |
| NFR-F1, NFR-F2, NFR-F6 | T-002-F604 |
| DD-F18 (paso 1 y paso 2 condicional) / INV-F14, S-F9, RF-13 | T-002-F604 |
| NFR-F3, NFR-F4 | T-002-F103, T-002-F602, T-002-F603 |
| NFR-F7 | T-002-F603 |
| RF-5 (handler por defecto de nombres) | T-002-F501 |
| RF-7 (cambios en pantallas de 001) | T-002-F103 |
| RF-9 (espera entre movimientos con red lenta) | T-002-F603 |
