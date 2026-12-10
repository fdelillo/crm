# Tasks: Terceros

**Spec**: [`spec.md`](spec.md) · **Plan**: [`plan.md`](plan.md) · **Modelo**: [`data-model.md`](data-model.md)
· **Contrato**: [`contracts/openapi.yaml`](contracts/openapi.yaml)
**Estado**: Aprobado (2026-12-04), junto con la spec (P-2 a P-12 con las opciones recomendadas; P-1
con la variante del usuario) y el plan.
**Revisiones del PR #91 (2026-12-04)**: la revisión 1 sumó los casos de teléfonos de 6 y 7 dígitos,
la unicidad por la forma exacta, `whatsapp_number` nulo con menos de 8 dígitos, el email acentuado en
la búsqueda y los duplicados por `POST`; la revisión 2, la verificación del requisito D-2 (cuerpos)
en T-003-B902. La variante de P-1 suma T-003-B204 y T-003-B205 (permiso `suppliers.manage_contact`
y contrato de 001 v0.7.0) y cambia las filas del Operador con proveedores.

---

## Backend

Autor: `backend-architect`. Implementa: `backend-developer`, **una fase por invocación**, en modo
completo (`.claude/dev-mode`).

### Integración con 004 aprobada (2026-12-09)

Cambio pendiente independiente de fases históricas completas: RoleUsage para customer, aprobado 004 P-3 A/ADR-034. Ejecutar **004 fase 2 T-004-B203 [T]/B204**, y repetir con libro real enB 703/B704. Red: proyecto no archivado abierto/cerrado bloquea 409; solo archivados permite si no último rol/saldo; RoleBalances conserva orden y sigue bloqueando; proveedor falla sin retirar/auditar; carrera asignación/archivo/retiro queda serializada. Green: LockParty→LockPartyRole→RoleBalances→RoleUsage, misma db.Tx, sin locks project ni import de store ajeno; archivar tercero sigue permitido. Refactor: interfaz consumidora pequeña, mapa invalid_state existente y matriz de permisos intacta. Checkpoint make check+Redocly+code-reviewer de 004; no marcar implementada la guarda por esta anotación.

### Estado de la implementación (2026-12-08)

Fases 1 a 9 implementadas: **con la Fase 9 la sección Backend de 003 queda completa.**
T-003-B901: `TestPartyAgendaThroughTheAPI` recorre la tabla solo con la API (registro con `generic`,
Operador invitado, alta con un solo pedido, búsqueda, duplicados, proveedor, empleado y socio del
Administrador, visibilidad, roles, permisos de P-1 y archivo), sin cambios de código de producción;
`pendingOperations` se eliminó del test de rutas. Dos detalles de la tabla que el escenario resuelve:
Carlos Gómez y Ana Ruiz llevan un teléfono, porque todo tercero necesita un teléfono o un email
(P-2, INV-2), y el segundo alta lleva el teléfono escrito como en la consulta de duplicados.
T-003-B902: glosario (ya aplicado con el PR #91) y sección "Terceros" de `docs/modelo-dominio.md`;
procedimiento y registro de D-1 y D-2 en `docs/operacion-despliegue.md`, con el servidor verificado el
2026-12-08 (cero apariciones; `TestPartyRoutesLeaveNoCanaryInTheServerLog` lo repite en cada
`make check`) y los demás componentes pendientes por falta de entorno; atlas: `07-permisos` y
`manifest.json` con `suppliers.manage_contact`, nodo Terceros de `03-modulos` y las tres tablas en
`09-esquema`, validados con `docs/diagramas/validar.py`.

### Convenciones de esta sección

Rigen las de la sección Backend de [`tasks.md` de 001](../001-empresas-usuarios/tasks.md) y de
[002](../002-configuracion/tasks.md): `[T]` antes de su tarea de código y fallando por la razón
correcta; `testing` nativo, *table-driven*, sin testify; integración con `//go:build integration`,
PostgreSQL real y conexión como `crm_app`; contrato validado en todo test HTTP; IPs de documentación;
`now` inyectado; **nombres por funcionalidad**, nunca por fase o tarea, con la trazabilidad en el
comentario de cada `Test*`. Además:

- **Identificadores** (plan DD-17): `T-003-Bnnn`. En los comentarios del código:
  `// T-003-B601 (003/INV-1): two concurrent removals never leave a party without roles.`
  Las decisiones e invariantes de 003 se citan `003/DD-5`, `003/INV-6`; las de 002 con su prefijo
  (`002/DD-13`) y las de 001 sin prefijo, como hasta ahora.
- **Una tarea por rama.** La unidad de rama es una tarea `[T]` **junto con** su tarea de
  implementación (Red → Green en la misma rama). Ramas desde `main` con nombre por funcionalidad
  (p. ej. `feat/003-party-roles`), nunca por fase. Las ramas de una fase se mergean antes de empezar
  la siguiente. **T-003-B204 y T-003-B205** van en una rama que además regenera los tipos del
  frontend (`npm run gen:api`), porque `web/scripts/check-generated.mjs` falla si quedan viejos
  (plan DD-13, R-12); no hace falta otro cambio de UI en esa rama (no hay mapas exhaustivos sobre
  `Permission`).
- **Archivos de test por funcionalidad**: `internal/platform/textsearch/textsearch_test.go`;
  `internal/party/rules_test.go`, `contact_test.go`, `parties_integration_test.go`,
  `search_integration_test.go`, `duplicates_integration_test.go`, `roles_integration_test.go`,
  `role_locking_integration_test.go`, `archive_integration_test.go`, `http_test.go` (mapa de
  errores, sin base); `internal/authz/authz_test.go` (existente: la matriz);
  `db/migrations/parties_integration_test.go`; en `internal/app`,
  `parties_integration_test.go`, `party_duplicates_integration_test.go`,
  `party_roles_integration_test.go`, `party_visibility_integration_test.go`,
  `party_archive_integration_test.go` y el escenario de SC-001 en
  `party_agenda_scenario_integration_test.go`; la compuerta en
  `internal/testsupport/perfbench/party_search_bench_test.go`.
- **Qué se sustituye y qué no** (ADR-012):

  | Se sustituye | Nunca se sustituye |
  |---|---|
  | `clock.Clock` (tiempo controlado para `updated_at`) | PostgreSQL: RLS, privilegios por columna, `CHECK`, columnas generadas, índices únicos y locks son lo que se prueba |
  | `party.RoleBalances`: un sustituto que devuelve saldos o falla, **solo** en los tests de `RemoveRole` (INV-14); en el resto, `party.NoLedgers` | `authz.Can` y la matriz real (la visibilidad y los permisos se prueban con los permisos reales, incluido `suppliers.manage_contact`) |
  | `audit.Recorder` que falla, solo para probar que la operación se deshace | El router, los middlewares (incluido el CSRF) y el validador del contrato en los tests HTTP |

- **Concurrencia**: el "mecanismo E" de T-B604 de 001 (una transacción del test retiene el lock; el
  test sondea `pg_blocking_pids` cada 10 ms con contexto de 20 s hasta ver N backends bloqueados;
  `ROLLBACK`). Cada fila de concurrencia incluye la **mutación** que la hace fallar (se aplica, se ve
  fallar y se restaura).
- **Datos de prueba**: nombres, teléfonos, emails y documentos inventados (dominio `example.test`;
  CUIT de prueba calculados por el test, sin corresponder a personas reales).

### Comandos de validación

Los de 001 y 002: `make generate` (sqlc), `make lint`, `make test`, `make test-int`, **`make check`
(checkpoint de cada fase)**; `make check-all` corre también el frontend (obligatorio en el checkpoint
de la Fase 2, por el contrato de 001 v0.7.0). La compuerta de T-003-B801 corre con el build tag
`bench` (`internal/testsupport/perfbench`), fuera de `make check`, como T-B910 de 001 y T-002-B307.

### Coordinación con la sección Frontend

La sección Frontend y `ui.md` de 003 los escribe el `frontend-architect`. Lo que necesita del backend:

| Necesita | Del backend | Notas |
|---|---|---|
| Contrato de 003 en la generación de tipos | `contracts/openapi.yaml` v0.1.0 | Se consume después del checkpoint de la Fase 2 (todos los `$ref` resuelven). Una entrada nueva en `web/redocly.yaml` y un `& Paths003` en `src/api/schema.ts`. Rutas disjuntas de 001 y 002 |
| Permiso nuevo en `/me` | `suppliers.manage_contact` (contrato de 001 v0.7.0, T-003-B205) | Los tipos generados de 001 se regeneran en la rama de T-003-B205. La UI muestra "Nuevo proveedor" y "Editar" en proveedores con `suppliers.manage_contact`, y "Quitar rol de proveedor" y "Archivar" de un proveedor solo con `party_finances.manage` (plan §8.4) |
| Mapa de mensajes por `code` | Sin códigos nuevos | `invalid_state` tiene un significado nuevo en `DELETE /parties/{id}/roles/{role}` (último rol: sugerir archivar). `role_has_balance` llega con 007 |
| Mensajes por campo | Rutas con índice (`phones.0.number`, plan DD-10); `phones` → `required` significa "un teléfono o un email"; `phones.N.number` → `invalid_value` significa "ese número ya está en la lista" | Coincide con los nombres de campo de React Hook Form |
| Aviso de duplicados | `POST /parties/possible-duplicates` con un cuerpo JSON (Fase 5) | Es una consulta aunque sea `POST` (plan DD-21): la UI lo llama al completar teléfono, email o documento (con *debounce*), mismo origen (CSRF), y muestra `hidden_match_count` al Operador (P-5). Los teléfonos de 6 o 7 números se comparan completos |
| Búsqueda incremental | `GET /parties?q=` (Fase 4) | La UI aplica *debounce* y cancela el pedido anterior; `has_more` para "ver más". El email también se busca sin acentos |
| Dígito verificador del CUIT | No lo verifica el servidor (P-4) | Advertencia con `web/src/lib/cuit.ts` |
| WhatsApp y llamada | `phones[].whatsapp_number` (o `null`) y `phones[].number` | `https://wa.me/{whatsapp_number}`; `tel:` con `number` sin separadores. `null` con menos de 8 números o si es ambiguo: mostrar solo "Llamar" |
| Visibilidad | Las respuestas ya vienen filtradas; `/me` trae `permissions` | La UI oculta pestañas y acciones según `permissions` (UX); la autorización la hace el servidor. `DELETE` de un rol responde `204`: volver a pedir la ficha (puede dar `404` si el usuario ya no lo ve) |
| Nombre de "Cliente" | `GET /settings/labels` (002) | ADR-030 |
| Ficha sin proyectos ni saldos | — | P-9: esas secciones no aparecen hasta 004 y 007 |

**Disponibilidad de las rutas por fase** (una ruta solo se consume después de mergeada su fase):

| Fase | Rutas |
|---|---|
| 4 | `GET/POST /parties`, `GET/PATCH /parties/{partyId}` |
| 5 | `POST /parties/possible-duplicates` |
| 6 | `PUT/DELETE /parties/{partyId}/roles/{role}` |
| 7 | `POST /parties/{partyId}/archive`, `POST /parties/{partyId}/restore` |

---

### Fase 1 — Esquema y aislamiento de terceros (fundacional A)

**Objetivo**: las tres tablas existen con RLS forzada, privilegios por columna, `CHECK`, columnas
generadas e índices del modelo; los barridos de 001 las cubren con la excepción declarada de
`party_phones`; las reglas de fronteras y de locks las vigilan.

**Prueba independiente**: `crm migrate up` sobre una base con empresas de `main`; como el rol de una
empresa, `psql` inserta un tercero con un teléfono de forma exacta `0111545678901` y lee
`match_key = '45678901'`; un segundo teléfono `+12125550199` y un tercero `+442025550199` en el mismo
tercero se guardan (misma `match_key`, formas distintas); un `DELETE FROM app.parties` falla con
`42501`; `make check` en verde.

**T-003-B101 [T] — Tablas de terceros: catálogo, constraints, columnas generadas y privilegios** ·
INV-3, INV-4, INV-5, INV-8, INV-12, DD-2 a DD-4, DD-6 a DD-8, DD-11, ADR-031, checklist de
`data-model.md` §6 de 001
- **Red** (integración, `db/migrations/parties_integration_test.go` y los barridos de `db/invariants`):

  | Caso | Esperado |
  |---|---|
  | `expectedTables` de T-B107 de 001 | incluye `parties`, `party_roles`, `party_phones`; RLS habilitada y **forzada** en las tres |
  | Políticas | exactamente `tenant_isolation` en cada una |
  | Barrido T-B110 de 001 con los *inserters* nuevos | el rol de A no ve, no actualiza, no borra ni mueve filas de B en las tres; `tablesWithCompanyDelete` = `[party_phones]`; `tablesWithoutCompanyUpdate` = `[audit_log, party_phones]` (cambio declarado, plan §5.1) |
  | T-B109 de 001 | sin cambios: los roles de sistema no tienen nada sobre las tablas nuevas |
  | INV-4, como rol de empresa: `UPDATE … SET party_id`, `SET role` en `party_roles`; `SET id`, `SET tenant_id`, `SET created_at` en cada tabla | `42501` en cada caso |
  | INV-3: `DELETE` en `parties` y en `party_roles` | `42501` |
  | `DELETE` en `party_phones` de la propia empresa | ok |
  | `party_roles` con el mismo `(party_id, role)` dos veces / mismo rol en dos terceros | `23505` en `party_roles_party_role_key` / ok |
  | `role = 'owner'`, `kind = 'other'`, `reference_pay_period = 'year'`, `reference_pay_currency = 'EUR'` | `23514` en cada caso |
  | Dato de referencia incompleto (centavos sin moneda, o sin período) | `23514` en `party_roles_reference_pay_complete_chk` |
  | Dato de referencia en un rol `customer` | `23514` en `party_roles_reference_pay_employee_chk` |
  | `reference_pay_cents` = −1 / 9007199254740992 / 9007199254740991 / 0 | `23514` / `23514` / ok / ok |
  | `tax_id` `'123456'`, `'123456789'`, `'1234567890'`, `'20-12345678-6'` / `'1234567'`, `'12345678'`, `'20123456786'` | `23514` en `parties_tax_id_chk` / ok |
  | **INV-12, equivalencia Go ↔ SQL de `document_key`**: para cada documento de una tabla (`1234567` → `01234567`, `12345678` → `12345678`, `20123456786` → `12345678`, `30712345671` → `71234567`), insertar y leer la columna, y comparar con `documentKey` de Go | iguales en todas las filas |
  | `normalized_number` `'12345'`, `'1234567890123456'`, `'12a45678'`, `'++123456'`, `'12+3456'` / `'123456'`, `'+123456'`, `'123456789012345'`, `'+123456789012345'` | `23514` en `party_phones_normalized_number_chk` / ok |
  | **INV-12, equivalencia de `match_key`**: `normalized_number` `'123456'`, `'+1234567'`, `'12345678'`, `'1145678901'`, `'+5491145678901'` contra `phoneMatchKey` | iguales: `'123456'`, `'1234567'`, `'12345678'`, `'45678901'`, `'45678901'` (con 6 o 7 dígitos, el número completo) |
  | **INV-12, unicidad exacta**: dos teléfonos de un tercero con el mismo `normalized_number` (`'1145678901'` dos veces) / el mismo número en dos terceros | `23505` en `party_phones_normalized_number_key` / ok |
  | **INV-12, números distintos que terminan igual**: `'+12125550199'` y `'+442025550199'` en el mismo tercero (misma `match_key` `'25550199'`) | ok (la clave de aviso no es única) |
  | `'1145678901'` y `'+541145678901'` en el mismo tercero | ok (formas exactas distintas) |
  | Dos teléfonos de un tercero en la misma posición / `position` 0 y 6 | `23505` / `23514` |
  | `UPDATE app.party_phones …` como rol de empresa | `42501` (sin privilegio `UPDATE`) |
  | **INV-5, par del email**: `email` sin `email_search` / `email_search` sin `email` | `23514` en `parties_email_search_pair_chk` en ambos |
  | Textos fuera de rango: nombre de 121, `address` de 301, `notes` de 2001, `number` de 31, `label` de 31, `email` de 2 | `23514` en cada caso |
  | `party_phones` y `party_roles` que apuntan a un tercero de otra empresa (FK compuesta) | `23503` |
  | `DownTo` `00010` | las tres tablas no existen |
- **Green**: pasa la tabla.
- **Refactor**: que los nombres de constraints coincidan con `data-model.md` (los usan los mapeos de
  error y el runbook).

**T-003-B102 — Migración `00011_parties.sql`, *inserters* y listas esperadas** (según
`data-model.md` §2, §3 y §8). Un *inserter* por tabla en `fixture.CompanyInserters`, `expectedTables`,
las políticas esperadas y las dos listas del barrido T-B110 con un comentario que remite a plan §5.1.
`make generate` (sqlc) con las tablas nuevas: **verifica el supuesto S-4** (columnas generadas fuera
de los parámetros de `INSERT`); si no se cumple, se aplica el respaldo de S-4 y se anota en el plan.

**T-003-B103 [T] — Fronteras del módulo y modo de los locks** · DD-1, INV-7, ADR-001, DD-40 de 001
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `TestRowLockRuleScopes` (`queryrules/rowlocks_test.go`): `SELECT … FROM app.parties FOR UPDATE`, `FOR SHARE`, `FOR KEY SHARE`; lo mismo con `party_roles` | violación ("DD-40: party rows only FOR NO KEY UPDATE") |
  | Lo mismo con `FOR NO KEY UPDATE` | sin violación |
  | `INSERT INTO app.party_roles … ON CONFLICT (tenant_id, party_id, role) DO UPDATE SET removed_at = NULL` | sin violación (S-5); si la regla lo marca, excepción declarada con el motivo de plan §11.2 |
  | `TestStoreQueriesUseAllowedRowLocks` sobre el repositorio | sigue pasando |
  | `depguard`: mutaciones manuales, un archivo de `internal/party` que importa `internal/identity`, otro que importa `internal/settings`; uno de `internal/settings` que importa `internal/party`; uno de `internal/platform/textsearch` que importa `internal/party` | `make lint` falla en cada una; se restauran |
- **Green**: la regla de locks cubre las dos tablas y las mutaciones de `depguard` fallan.

**T-003-B104 — Regla de locks y reglas de `depguard`**: en `.golangci.yml`, `party` no importa
`identity`, `tenant`, `settings`, `industrytemplate` ni `app`; ningún módulo existente ni `platform/*`
importa `party` ni `party/store`; entradas "no-foreign-store" para el módulo nuevo y para los
existentes (comentario del archivo: "una entrada por módulo"); `platform-has-no-domain` suma
`internal/party`.

**Checkpoint Fase 1**: `make check` en verde + prueba independiente con `make db-reset`.

---

### Fase 2 — Contratos, permiso nuevo y esqueleto del módulo (fundacional B)

**Objetivo**: el validador de tests carga 001, 002 y 003, y **todos los `$ref` del contrato 003
resuelven**; la matriz de permisos tiene `suppliers.manage_contact` (código, contrato de 001 v0.7.0 y
tipos del frontend); el módulo `party` existe y está cableado (sin rutas todavía), con `NoLedgers`;
las 9 operaciones de 003 figuran como pendientes.

**Orden**: T-003-B201 + B202 → T-003-B203 → T-003-B204 + B205 (una rama, con la regeneración de los
tipos del frontend).

**Prueba independiente**: `make check-all` en verde (backend y frontend); el test de resolución de
referencias lista cero `$ref` sin resolver en el contrato 003; el test de rutas contra el contrato
lista las 9 operaciones de 003 como pendientes y ninguna de 001 ni de 002; `GET /me` de un Operador
incluye `suppliers.manage_contact`.

**T-003-B201 [T] — Validador con el contrato de 003 y operaciones pendientes** · DD-13
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `contract.Load()` | carga los tres documentos de `contract.Documents`; los tres pasan `ValidateDocument` |
  | Resolución completa del contrato 003 (respuestas, `Problem`, `Money`, `sessionCookie`) | la lista de `$ref` sin resolver está **vacía** |
  | Respuesta `200` de `getParty` con `reference_pay.amount.amount_cents: 1.5` | error (`Money` de 001 a través del `$ref`) |
  | Respuesta `200` de `getParty` con `phones[0].whatsapp_number: "+5491145678901"` / `"1234567"` (7 dígitos) / `null` | error (solo dígitos) / error (mínimo 8) / ok |
  | Respuesta `409` de `removePartyRole` con `code: "invalid_state"` / `code: "foo"` | ok / error |
  | `Operations()` | las de 001, las 20 de 002 y las 9 de 003 (lista exacta de `operationId`; `findPossibleDuplicates` es `POST /parties/possible-duplicates`) |
  | El test que cuenta las operaciones de 002 (`TestSecondContractDeclaresItsOperations`) | sigue en 20; uno nuevo cuenta 9 en el de 003 |
  | Test de rutas contra el contrato con las 9 operaciones de 003 en `pendingOperations` | pasa |
  | Una operación en `pendingOperations` que sí tiene ruta | falla ("remove it from pendingOperations") |
  | Una operación de 003 sin ruta y fuera de `pendingOperations` | falla ("contract route not implemented") |
- **Green**: pasa la tabla.

**T-003-B202 — `contract.Documents` con 003 y `pendingOperations`** en el test de rutas de
`internal/app` (reintroducida, con las 9 operaciones de 003; plan §18.5).

**T-003-B203 — Esqueleto del módulo `party` y cableado** · DD-1, DD-16. Paquete con `doc.go`,
`service.go` (`Service`, `NewService` que entra en pánico con una dependencia nil, `RequestMeta`,
errores centinela, `FieldErrors`), `roles.go` con `RoleBalances`, `Balance`, `NoLedgers` y
`RoleHasBalanceError`, y `http.go` (`RegisterRoutes` sin rutas todavía);
`internal/app/routes_parties.go`; `BuildAPIRouter` recibe `*party.Service`; `cmd/crm/serve.go` lo
construye con `party.NoLedgers{}`; se actualizan las llamadas existentes a `BuildAPIRouter` en los
tests y el texto de la mutación de `serve_router_mutations_test.go`, sin cambiar las reglas del
guard. Tests chicos: `NewService` con cada dependencia nil entra en pánico; `NoLedgers` no devuelve
saldos ni error para ningún rol.

**T-003-B204 [T] — Permiso `suppliers.manage_contact` en la matriz y en el contrato de 001** ·
P-1, DD-5, DD-13, ADR-013, FR-007 de 001, S-9
- **Red**:

  | Caso | Esperado |
  |---|---|
  | `TestPermissionMatrixAndContract` (`internal/authz/authz_test.go`) con la fila nueva `{suppliers.manage_contact, operator: true}` justo después de `suppliers.view_contact` | falla hasta que `authz` tenga el permiso, y falla si el orden de `allPermissions` no coincide con el enum del contrato de 001 |
  | `Can(operator, SuppliersManageContact)` / `Can(admin, …)` / `Can(Role("otro"), …)` | `true` / `true` / `false` |
  | `Can(operator, SuppliersViewContact)` / `Can(operator, PartyFinancesManage)` | `true` / `false` (sin cambios) |
  | `GET /me` como Operador y como Administrador (test HTTP existente de 001, contra el contrato) | `permissions` incluye `suppliers.manage_contact`; la respuesta valida contra el contrato de 001 v0.7.0 |
  | **S-9**: búsqueda de listas exactas de permisos en `internal/app/*_test.go` y `web/src/**/*.test.*` | las que fijen la lista completa de un rol se actualizan en esta rama (hoy solo `authz_test.go`; `DashboardPage.test.tsx` usa listas parciales) |
  | `make web-check` con los tipos de 001 sin regenerar | falla en `check-generated.mjs` (tipos viejos) hasta regenerarlos |
- **Green**: pasa la tabla.

**T-003-B205 — Implementar el permiso y el contrato de 001 v0.7.0** (plan §8.2):
`authz.SuppliersManageContact` en `allPermissions` (después de `SuppliersViewContact`) y en
`operatorPermissions`; en `specs/001-empresas-usuarios/contracts/openapi.yaml`, versión 0.7.0, línea
de historial, el valor en el enum `Permission` y su línea en la descripción; regeneración de
`web/src/api/generated/001.ts` (y de lo que `npm run gen:api` actualice) en la misma rama. La fila de
FR-007 de la spec de 001 ya se aplicó con la aprobación (edición del scratchpad); si no, va en esta
rama.

**Checkpoint Fase 2**: las tres condiciones, en este orden:
1. `make check-all` en verde (backend y frontend, incluidos `check-generated.mjs` y el typecheck).
2. Cero `$ref` sin resolver en el contrato 003. Recién con esto el contrato 003 se puede agregar a
   `web/redocly.yaml`.
3. Las 9 operaciones de 003 en `pendingOperations`.

---

### Fase 3 — Reglas puras: normalización, búsqueda, visibilidad y permisos (fundacional C)

**Objetivo**: las reglas que no necesitan base están implementadas y probadas: normalización de
búsqueda (`textsearch`), visibilidad y los tres niveles de permiso por rol, teléfonos (forma exacta,
clave de aviso y WhatsApp), documento, email, textos, dato de referencia y regla de contacto.

**Prueba independiente**: `go test ./internal/platform/textsearch/... ./internal/party/...` (sin
base) en verde.

**T-003-B301 [T] — Reglas puras** · DD-5 a DD-11, INV-2, INV-5, INV-6, INV-8, INV-12, INV-15,
ADR-032, P-1 a P-6, P-10
- **Red** (unitarios, sin base):

  | Regla | Entrada | Esperado |
  |---|---|---|
  | `textsearch.Fold` | `"  Juan   PÉREZ "` | `"juan perez"` |
  | | `"Peña"`, `"Ñandú"`, `"Müller"`, `"Ça"`, `"Àlex Ôtto"` | `"pena"`, `"nandu"`, `"muller"`, `"ca"`, `"alex otto"` |
  | | `"joão@example.test"`, `"JOÃO@Example.TEST"` | `"joao@example.test"` en los dos (P-6, `email_search`) |
  | | `""`, `"   "` | `""` |
  | | `"Ελλάδα"` (fuera del alfabeto latino) | solo minúsculas (`"ελλάδα"`): `Fold` no toca otras letras |
  | `textsearch.EscapeLike` | `` `50%_off\x` `` | `` `50\%\_off\\x` `` (cada `\`, `%` y `_` con `\` delante) |
  | `textsearch.Digits` | `"+54 (11) 4567-8901"` | `"541145678901"` |
  | `numericQuery` (P-6) | `"4567"`, `"11 4567-8901"`, `"(011) 4567"`, `"20-12345678-6"`, `"+54 911"` | sus dígitos, `true` |
  | | `"45"` (menos de 3), `"calle 123"`, `"juan"` | `false` |
  | `seePermission` / `managePermission` / `retirePermission` (DD-5) | cada rol | la tabla de plan §8.4 (`supplier`: `suppliers.view_contact` / `suppliers.manage_contact` / `party_finances.manage`) |
  | `canSee(operator, …)` | `customer`, `supplier` / `employee`, `partner` | `true` / `false` |
  | `canManage(operator, …)` (P-1) | `customer`, `supplier` / `employee`, `partner` | `true` / `false` |
  | `canRetire(operator, …)` (P-1) | `customer` / `supplier`, `employee`, `partner` | `true` / `false` |
  | `canSee`, `canManage` y `canRetire` de `admin` | los cuatro roles | `true` |
  | Rol de usuario desconocido (`authz.Role("x")`) | cualquier rol | `false` en las tres |
  | Mutación: `retirePermission(supplier)` = `suppliers.manage_contact` | la fila de `canRetire(operator, supplier)` falla |
  | `normalizePhone` (P-3, DD-7) | `" 011 15 4567-8901 "` | número `"011 15 4567-8901"`, forma exacta `"0111545678901"` |
  | | `"+54 9 11 4567-8901"`, `"(11) 4567.8901"` | forma exacta `"+5491145678901"`, `"1145678901"` |
  | | `"123456"`, `"+123 456"`, `"45-67890"` (6 y 7 dígitos) | `"123456"`, `"+123456"`, `"4567890"` |
  | | `""`, `"   "` | `required` |
  | | `"12345"` (5 dígitos), `"1234567890123456"` (16) | `invalid_format` |
  | | `"11-4567-89O1"` (letra O), `"11 4567 8901 int 5"`, `"++54 11 4567"`, `"54+11 4567"`, `"11/4567-8901"` (barra, decisión 2026-12-08, contrato v0.1.2) | `invalid_format` |
  | | 31 caracteres | `too_long` |
  | `phoneMatchKey` (clave de aviso) | `"0111545678901"`, `"+5491145678901"`, `"1145678901"` | `"45678901"` en los tres (P-5) |
  | | `"123456"`, `"+1234567"`, `"12345678"` | `"123456"`, `"1234567"`, `"12345678"` (con 6 o 7 dígitos, el número completo) |
  | `Phone.WhatsAppNumber` (DD-7, en el orden de sus reglas) | `"+123456"`, `"+1234567"`, `"123456"`, `"4567890"` (menos de 8 dígitos) | false en todos (regla 1) |
  | | `"+12345678"` (el mínimo con `+`) | `"12345678"`, true |
  | | `"+54 9 11 4567-8901"` | `"5491145678901"`, true |
  | | `"+1 (555) 010-0000"` | `"15550100000"`, true |
  | | `"11 4567-8901"` (10 dígitos), `"011 4567-8901"` (0 + 10) | `"5491145678901"`, true |
  | | `"54 11 4567-8901"` (12 con 54), `"549 11 4567-8901"` (13 con 549) | `"5491145678901"`, true |
  | | `"011 15 4567-8901"` (12 con 0: el "15" intercalado) | false |
  | | `"4567-8901"` (8 dígitos, sin `+` ni código de área) | false (regla 7) |
  | | `"0800 333 4444"` (11 dígitos con 0) | `"5498003334444"`, true: limitación aceptada de DD-7 (R-4), queda probada a propósito |
  | | Para cada entrada válida de esta tabla con resultado true | el resultado cumple `^[0-9]{8,15}$` (patrón del contrato) |
  | Lista de teléfonos | 6 elementos | `phones` → `too_long` |
  | | `"11 4567-8901"` y `"(11) 4567 8901"` (misma forma exacta) | `phones.1.number` → `invalid_value` |
  | | `"+1 212 555 0199"` y `"+44 20 2555 0199"` (formas distintas, misma clave de aviso) | ok (INV-12) |
  | | `"11 4567-8901"` y `"011 4567-8901"` (formas distintas del mismo número) | ok (DD-7, trade-off aceptado) |
  | | etiqueta `"  "` / de 31 caracteres / con `NUL` | `nil` / `phones.0.label` → `too_long` / `invalid_value` |
  | `normalizeTaxID` (P-4) | `"20-12345678-6"`, `"20.123.456.786"`, `" 12.345.678 "`, `"1234567"` | `"20123456786"`, `"20123456786"`, `"12345678"`, `"1234567"` |
  | | CUIT con dígito verificador incorrecto `"20-12345678-0"` | `"20123456780"`, sin error (P-4) |
  | | `"123456"`, `"123456789"`, `"1234567890"`, `"20-1234X678-6"` | `invalid_format` |
  | | 21 caracteres | `too_long` |
  | | `""`, `"  "` | `nil` (sin documento) |
  | `documentKey` | `"1234567"`, `"12345678"`, `"20123456786"` | `"01234567"`, `"12345678"`, `"12345678"` |
  | `normalizeEmail` | `" Juan@Example.TEST "` | `"juan@example.test"` |
  | | `" JOÃO@Example.test "` | `"joão@example.test"` (minúsculas, conserva el acento; su `email_search` es `"joao@example.test"`) |
  | | `"juan"`, `"juan@"`, `"@example.test"` | `invalid_format` (misma validación que el email de usuario de 001) |
  | | 255 caracteres | `too_long` |
  | Textos (nombre 120, dirección 300, notas 2.000) | como T-002-B301 (espacios, runas, `NUL`, opcional vacío) | `required` / `too_long` / `invalid_value` / `nil` |
  | `kind` | ausente / `"person"`, `"company"` / `"Person"` | `person` / ok / `kind` → `invalid_value` |
  | Roles de un alta | `[]` / `["customer","customer"]` / `["owner"]` | `roles` → `required` / `roles.1` → `invalid_value` / `roles.0` → `invalid_value` |
  | Dato de referencia (INV-8) | `{amount: (2500000, ARS), period: day}` | ok |
  | | `amount_cents` −1 / 9007199254740992 | `…amount.amount_cents` → `invalid_value` |
  | | `currency` `"ars"` / `""` | `invalid_value` / `required` |
  | | sin `period` / `period: "year"` | `required` / `invalid_value` |
  | | en un alta sin `employee` en `roles` | `employee_reference_pay` → `invalid_value` |
  | Regla de contacto (INV-2, P-2) | sin teléfonos y sin email / solo email / solo un teléfono | `phones` → `required` / ok / ok |
- **Green**: pasa la tabla.
- **Refactor**: una sola función de textos compartida por nombre, dirección, notas y etiquetas.

**T-003-B302 — Implementar las reglas puras** (`internal/platform/textsearch`, y en `internal/party`
`rules.go` y `contact.go`, sin acceso a datos).

**Checkpoint Fase 3**: `make check` en verde.

---

### Fase 4 — Historia 1: alta, ficha, edición y búsqueda (P1) — primer slice vertical por HTTP

**Objetivo**: un Operador o un Administrador crea un cliente (o, el Operador, un proveedor) en un
pedido, lo encuentra con la búsqueda incremental y lo edita; la visibilidad y los permisos por rol ya
rigen en listas, ficha, alta y edición.

**Prueba independiente**: con `curl` y la cookie de un Operador: `POST /parties` con nombre y un
teléfono como cliente; `GET /parties?q=perez` y `GET /parties?q=8901` lo encuentran; `PATCH` agrega un
email; un `POST` con `roles: ["supplier"]` responde `201` y uno con `roles: ["employee"]`, `403`.

**Decisión del usuario (2026-12-08)**: un tabulador (u otro blanco que no sea el espacio) dentro de
un teléfono es `invalid_format`; antes `normalizePhone` lo aceptaba y lo guardaba en `number`
(hallazgo de la revisión del PR #95). Contrato de 003 v0.1.1. Filas nuevas en T-003-B401, T-003-B403
y T-003-F101; el cambio de código es en `normalizePhone` (`internal/party/contact.go`).

**Decisión del usuario (2026-12-08, segunda)**: un teléfono no admite barras (`/`); una barra dentro
del número es `invalid_format`, aunque eso signifique otra versión del contrato y tocar código ya
mergeado. Contrato de 003 v0.1.2. La regla del término de búsqueda `q` no cambia (tolera barras).
Mismas filas en T-003-B401, T-003-B403 y T-003-F101; el cambio de código es el mismo `normalizePhone`.

**T-003-B401 [T] — Servicio: crear, leer, editar y buscar** · Historia 1 (1, 2, 4, 5), Historia 2.1,
Historia 3.2, FR-001, FR-004, FR-009, DD-5, DD-6, DD-7, DD-10, DD-15, DD-18, DD-19, INV-2, INV-5,
INV-6, INV-9, INV-10, INV-12, INV-15
- **Red** (integración; empresa con un Administrador y un Operador):

  | Caso | Esperado |
  |---|---|
  | `Create` como operador: "Juan Pérez", teléfono `"11 4567-8901"`, `roles [customer]` | ok; `kind` `person`; `search_name` = `"juan perez"` en la base (INV-5); un teléfono en posición 1 con `normalized_number` `"1145678901"`; auditoría `party.created {kind: person, roles: [customer]}` |
  | `Create` como operador con `roles [supplier]` / `[customer, supplier]` (P-1) | ok en los dos |
  | `Create` como operador con `roles [employee]` / `[customer, partner]` | `authz.ErrForbidden`; nada se escribe |
  | `Create` como admin con los cuatro roles y `employee_reference_pay` | ok; `roles` en el orden `customer, supplier, employee, partner`; auditoría con `roles` en ese orden |
  | `Create` sin teléfonos y sin email | `FieldErrors{phones: required}` |
  | `Create` con email y sin teléfonos | ok; `phones` vacío; `email_search` escrito (INV-5) |
  | `Create` con `"+1 212 555 0199"` y `"+44 20 2555 0199"` | ok; dos teléfonos (INV-12: la clave de aviso no impide) |
  | `Create` con `"11 4567-8901"` y `"11-4567-8901"` | `FieldErrors{phones.1.number: invalid_value}` |
  | `Create` con `"11\t4567-8901"` (tabulador) | `FieldErrors{phones.0.number: invalid_format}`; nada se escribe (decisión 2026-12-08) |
  | `Create` con `"11/4567-8901"` (barra) | `FieldErrors{phones.0.number: invalid_format}`; nada se escribe (decisión 2026-12-08, contrato v0.1.2) |
  | `Update` con `Phones` = `"11/4567-8901"` (barra) | `FieldErrors{phones.0.number: invalid_format}`; no se persiste ningún cambio (decisión 2026-12-08, contrato v0.1.2) |
  | `Create` con un documento con dígito verificador incorrecto | ok, guardado con sus dígitos (P-4) |
  | `Get` de un tercero propio / de otra empresa / inexistente | ok / `ErrNotFound` / `ErrNotFound` |
  | `Get` como operador de un tercero solo `employee` / solo `partner` | `ErrNotFound` (INV-6) |
  | `Get` como operador de un tercero `customer + employee` con dato de referencia | ok con `Roles = [customer]` y sin dato de referencia |
  | `Get` como operador de un tercero solo `supplier` | ok, `Roles = [supplier]` |
  | `Update` nombre a "Juan Pérez Gómez" | `search_name` = `"juan perez gomez"`; auditoría `party.updated {fields: [name]}` |
  | `Update` email a `"JOÃO@example.test"` | `email` = `"joão@example.test"`, `email_search` = `"joao@example.test"`; `{fields: [email]}` |
  | `Update` `email: null` de un tercero con teléfono | `email` y `email_search` `NULL` |
  | `Update` con los mismos valores (incluida la misma lista de teléfonos) | sin `UPDATE` ni `DELETE`, sin auditoría, `updated_at` igual (INV-10) |
  | `Update` `phones` con otra lista | los teléfonos se reemplazan en el orden recibido; `{fields: [phones]}` |
  | `Update` `phones: []` de un tercero sin email | `FieldErrors{phones: required}`; nada cambia |
  | `Update` `email: null` de un tercero sin teléfonos | `FieldErrors{phones: required}` |
  | `Update` como operador de un tercero solo `supplier` (P-1) | ok |
  | `Update` como operador de un tercero `supplier + employee` | ok (edita el contacto a través del rol de proveedor; la respuesta no muestra `employee`) |
  | `Update` como operador de un tercero solo `employee` | `ErrNotFound` |
  | `Update` con `Changes` vacío | `ErrMalformedChanges` |
  | **Concurrencia (INV-2)**: un tercero con un teléfono y un email; en paralelo, `Update {phones: []}` y `Update {email: null}` (mecanismo E, `T_admin` retiene `LockParty`) | exactamente una tiene éxito y la otra devuelve `FieldErrors{phones: required}`; el tercero conserva un contacto. Mutación: sin `LockParty` las dos pasan y queda sin contacto → falla |
  | `List` sin término (25 terceros) con `Limit 20` | 20 en orden de `search_name`, `HasMore` true; `Offset 20` → 5, `HasMore` false |
  | `List` "perez" con "Juan Pérez", "Pereyra Hnos." y "Ana Lopérez" | `["Ana Lopérez", "Juan Pérez"]`: ninguno empieza con "perez" (orden alfabético) y "Pereyra" no lo contiene |
  | `List` "per" con los mismos | `["Pereyra Hnos.", "Ana Lopérez", "Juan Pérez"]`: primero el que empieza con "per" |
  | `List` "PÉREZ", "perez", "Perez" | el mismo resultado |
  | **Email con acento (P-6)**: un tercero con email `"joão@example.test"`; `List` "joao", "JOÃO", "joão" | lo encuentra en los tres; la respuesta muestra `"joão@example.test"` |
  | `List` "8901" con teléfonos `"11 4567-8901"` y `"+54 9 11 4567-8901"` en dos terceros | los dos (el `+` de la forma exacta no interfiere) |
  | `List` "12.345.678" con un documento `"20123456786"` | lo encuentra (por dígitos) |
  | `List` "example.test" | los que tienen email en ese dominio |
  | `List` `"%"` y `"_"` con un tercero "50% Descuento" y otro "Aberturas" | `"%"` → solo "50% Descuento"; `"_"` → ninguno (INV-15) |
  | `List` como operador con terceros de los cuatro roles | solo los que tienen `customer` o `supplier`; `Roles` filtrados |
  | `List` como operador con `Role employee` | lista vacía |
  | `List` excluye archivados por defecto; `IncludeArchived` los incluye con `Archived` true (se archiva con SQL directo en el test: la operación es de la Fase 7) | — |
  | `List` de la empresa A con terceros de B que coinciden | nunca los de B |
  | Auditoría | `data` con claves **exactas**; nunca nombre, teléfono, email, documento, dirección ni notas (INV-9) |
- **Green**: pasa la tabla.
- **Refactor**: un único esqueleto "lock → leer → regla de visibilidad y permiso → validar el
  resultado → escribir → auditar" compartido por las escrituras.

**T-003-B402 — Implementar crear, leer, editar y buscar** (`parties.go`, `search.go`; queries
`InsertParty`, `InsertPartyRoles`, `InsertPartyPhones`, `GetParty`, `ListPartyRoles`,
`ListPartyPhones`, `LockParty`, `UpdatePartyFields`, `DeletePartyPhones`, `ListParties`,
`ListRolesForParties`, `PrimaryPhonesForParties`).

**T-003-B403 [T] — Endpoints de terceros** · contrato, FR-007 de 001, DD-5, DD-7, DD-10, DD-12,
INV-11, INV-13
- **Red** (HTTP + contrato; `apitest`):

  | Caso | Esperado |
  |---|---|
  | `POST /parties` válido como operador | `201` con `Party`; `phones[0].whatsapp_number` = `"5491145678901"` |
  | **Contrato en el mínimo aceptado (DD-7)**: `POST /parties` con teléfonos `"+123456"` (6 dígitos, el mínimo), `"123456"` y `"+12345678"` (8 dígitos) | `201`; la respuesta valida contra el contrato con `whatsapp_number` `null`, `null` y `"12345678"` |
  | `POST /parties` como operador con `roles: ["supplier"]` | `201` (P-1) |
  | `POST /parties` como operador con `roles: ["employee"]` y un nombre vacío | `403` (el rol se decide antes de validar campos, DD-10) |
  | `POST /parties` con `name: ""` / `kind: "other"` / `roles: []` / `roles: ["customer","owner"]` | `422` con `name`/`required`, `kind`/`invalid_value`, `roles`/`required`, `roles.1`/`invalid_value` |
  | `POST /parties` con `phones: [{number: "11 4567-8901"}, {number: "(11) 4567 8901"}]` | `422` con `phones.1.number`/`invalid_value` (misma forma exacta) |
  | `POST /parties` con `phones: [{number: "+1 212 555 0199"}, {number: "+44 20 2555 0199"}]` | `201` con los dos teléfonos |
  | `POST /parties` con 6 teléfonos | `422` con `phones`/`too_long` |
  | `POST /parties` con `phones: [{number: "11\t4567-8901"}]` | `422` con `phones.0.number`/`invalid_format` (contrato v0.1.1) |
  | `POST /parties` con `phones: [{number: "11/4567-8901"}]` | `422` con `phones.0.number`/`invalid_format` (contrato v0.1.2) |
  | `PATCH /parties/{id}` con `phones: [{number: "11/4567-8901"}]` | `422` con `phones.0.number`/`invalid_format`; el estado no cambia (contrato v0.1.2) |
  | `POST /parties` con un campo desconocido / `name: null` / `roles: "customer"` | `400 malformed_request` |
  | `POST /parties` con `employee_reference_pay.amount.amount_cents: 1.5` / `1e3` | `400` (token no entero, decisión de 002) |
  | `GET /parties/{id}` propio / otra empresa / `no-uuid` | `200` / `404` / `404` |
  | `GET /parties?limit=0`, `?limit=101`, `?offset=-1`, `?offset=10001`, `?role=owner`, `?include_archived=si`, `q` de 101 caracteres | `400` en cada caso |
  | `GET /parties?q=perez` | `200`, `Cache-Control: no-store` |
  | `PATCH /parties/{id}` con `{}` / `{"phones": null}` / `{"kind": null}` | `400` |
  | `PATCH` como operador de un proveedor / de un empleado | `200` (P-1) / `404` |
  | Body de más de 64 KiB / sin `Content-Type: application/json` / `POST` de origen cruzado | `413` / `415` / `403` |
  | **INV-13 (parte del servidor de D-1)**: capturar el log del servidor durante un `POST` y un `GET /parties?q=<canario>` con datos personales reconocibles | ninguna línea contiene el nombre, el teléfono, el email, el documento ni el canario del término de búsqueda |
  | Barrido de aislamiento (T-B801 de 001) para las 4 rutas | con ids de otra empresa, `404` y sin cambios en B |
  | Barrido de permisos (T-B802 de 001) | sin cambios de forma: el Operador tiene el permiso base; las reglas por rol las cubre T-003-B603 |
  | Test de rutas contra el contrato | `listParties`, `createParty`, `getParty`, `updateParty` salen de `pendingOperations` |
- **Green**: pasa la tabla.

**T-003-B404 — Implementar los handlers de terceros** (`party/http.go`: DTOs, decodificación que
distingue ausente de `null` con `Patch[T]`, validación de la query, orden decodificar → roles → campos,
mapeo de errores de plan §9.2; `RegisterRoutes` con `RequirePermission(CustomersManage)`).

**Checkpoint Fase 4**: `make check` en verde + prueba independiente con `curl`.

---

### Fase 5 — Historia 1.3: posibles duplicados (P1)

**Objetivo**: mientras se carga, la UI puede saber si un teléfono, email o documento ya está en otro
tercero, sin bloquear el alta y sin que esos datos viajen en la URL.

**Prueba independiente**: con `curl`, `POST /parties/possible-duplicates` con
`{"phones": ["011 15 4567-8901"]}` devuelve al cliente cargado con `"11 4567-8901"` y
`matched_on: ["phone"]`.

**T-003-B501 [T] — Servicio de posibles duplicados** · Historia 1.3, FR-005, DD-9, DD-21, P-5, INV-6,
INV-12
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | Teléfono `"011 15 4567-8901"` contra un tercero con `"+54 9 11 4567-8901"` | 1 coincidencia, `MatchedOn [phone]` |
  | **6 dígitos**: `"123-456"` contra un tercero con `"123456"` | coincide, `[phone]` |
  | **6 dígitos**: `"123456"` contra un tercero con `"98123456"` (8 dígitos que terminan en `123456`) | sin coincidencias (la clave del corto es el número completo; la del largo, `"98123456"`) |
  | **7 dígitos**: `"456-7890"` contra un tercero con `"4567890"` / con `"+4567890"` | coincide en los dos (la clave ignora el `+`) |
  | **7 dígitos**: `"4567890"` contra un tercero con `"11 4567890"` (9 dígitos) | sin coincidencias (clave `"14567890"`) |
  | **Números distintos que terminan igual**: `"+44 20 2555 0199"` contra un tercero con `"+1 212 555 0199"` | coincide, `[phone]` (es el falso positivo aceptado del aviso, R-5) |
  | Email `"JUAN@example.test"` contra `"juan@example.test"` | coincide, `[email]` |
  | Documento `"12.345.678"` contra un tercero con CUIT `"20123456786"` | coincide, `[tax_id]` |
  | Un tercero que coincide por teléfono y por email | una sola coincidencia, `MatchedOn [phone, email]` |
  | Teléfono `"4567"` o `"12345"` (menos de 6 dígitos) / `"11-45O7"` (caracteres no admitidos) / documento `"123"` / email `"juan@"` | sin coincidencias, sin error |
  | Sin ningún criterio | `Matches` vacío, `HiddenMatchCount` 0 |
  | `Exclude` con el id del tercero que coincide | sin coincidencias |
  | Un tercero archivado que coincide | aparece con `Archived` true |
  | Como operador, coincidencias con un cliente, con un proveedor y con un empleado | 2 en `Matches` (cliente y proveedor) y `HiddenMatchCount` 1 |
  | 12 terceros que coinciden | 10 en orden alfabético |
  | Un tercero de otra empresa con el mismo teléfono | nunca aparece ni se cuenta |
  | Hasta 5 teléfonos en la consulta | se comparan todos |
  | Es una consulta (DD-21) | ninguna fila nueva en `audit_log` ni cambios en las tablas de terceros |
- **Green**: pasa la tabla.

**T-003-B502 — Implementar `FindPossibleDuplicates`** (`duplicates.go`; queries
`FindPartiesByPhoneKeys`, `FindPartiesByEmail`, `FindPartiesByDocumentKey`).

**T-003-B503 [T] — Endpoint de posibles duplicados** · contrato, DD-21, S-6, INV-13
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | `POST /parties/possible-duplicates` con `{"phones": [...], "email": ..., "tax_id": ...}` | `200` con `PossibleDuplicates`, `Cache-Control: no-store` |
  | `{}` | `200` con `matches: []` y `hidden_match_count: 0` |
  | 6 teléfonos / `exclude_party_id: "no-uuid"` / `tax_id` de 21 caracteres / un campo desconocido / `phones: "123456"` / un cuerpo que no es un objeto | `400` en cada caso |
  | Sin `Content-Type: application/json` / cuerpo de más de 64 KiB | `415` / `413` |
  | **CSRF**: el mismo `POST` de origen cruzado | `403 forbidden` (DD-30 de 001) |
  | **S-6**: `POST /parties/possible-duplicates` no lo captura `/parties/{partyId}`; `GET /parties/possible-duplicates` | `200` del endpoint de duplicados / `405` con `Allow: POST` |
  | **INV-13 (parte del servidor de D-2)**: capturar el log del servidor durante la consulta con un cuerpo de teléfono, email y documento canario | ninguna línea contiene esos valores |
  | Barrido de aislamiento | la respuesta de A nunca incluye terceros de B |
  | Test de rutas contra el contrato | `findPossibleDuplicates` sale de `pendingOperations` |
- **Green**: pasa la tabla.

**T-003-B504 — Implementar el handler de posibles duplicados** (decodificación del cuerpo con
`httpx.DecodeJSON`; dentro del grupo con `RequirePermission(CustomersManage)`; sin auditoría).

**Checkpoint Fase 5**: `make check` en verde + prueba independiente.

---

### Fase 6 — Historias 3 y 4: roles, visibilidad, permisos y dato de referencia (P1 y P2)

**Objetivo**: el Administrador asigna y quita roles y registra el dato de referencia del empleado; el
Operador suma los roles de cliente y de proveedor y quita el de cliente, pero no el de proveedor; un
tercero nunca se queda sin roles; quitar un rol consulta `RoleBalances` en la transacción y bajo el
lock correcto; la visibilidad y los permisos por rol rigen en todas las operaciones existentes.

**Prueba independiente**: con `curl`, como Operador, agregar el rol de proveedor a un cliente e
intentar quitárselo (`403`); como Administrador, quitarle el de proveedor e intentar quitar el de
cliente (`409 invalid_state`); como Operador, ver que un empleado responde `404`.

**T-003-B601 [T] — Servicio de roles** · Historias 3.2, 3.4, 4.1 a 4.3, FR-002, FR-008, FR-009,
DD-4, DD-5, DD-11, DD-16, INV-1, INV-6, INV-7, INV-8, INV-10, INV-14
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `AssignRole` `customer` a un proveedor | ok, `Roles = [customer, supplier]`; `party.role_assigned {role: customer}` |
  | `AssignRole` de un rol ya activo sin datos | sin escritura ni auditoría (INV-10) |
  | `AssignRole` `employee` con `ReferencePay` (2.500.000 ARS por día) | ok; dato guardado; `party.role_assigned {role: employee}` |
  | `AssignRole` `employee` activo con otro `ReferencePay` | `party.role_updated {role: employee, fields: [reference_pay]}` |
  | `AssignRole` `employee` con `ReferencePay` `null` | dato borrado (los tres campos `NULL`) |
  | `AssignRole` `customer` con `ReferencePay` | `FieldErrors{reference_pay: invalid_value}` |
  | `RemoveRole` `supplier` de un tercero `customer + supplier` (admin) | `removed_at` puesto; `Roles = [customer]`; `party.role_removed {role: supplier}` |
  | `RemoveRole` del único rol activo | `ErrLastRole`; nada cambia |
  | `RemoveRole` de un rol no activo | sin escritura ni auditoría |
  | Quitar y volver a asignar `employee` | **la misma fila** (`id` igual), `removed_at` `NULL` y el dato de referencia conservado (DD-4) |
  | Como operador: `AssignRole` de `employee` o `partner`; `RemoveRole` de `supplier`, `employee` o `partner` (P-1) | `authz.ErrForbidden` antes de leer el tercero (un *spy* de `db.Tx` cuenta cero sentencias) |
  | Como operador: `AssignRole supplier` a un cliente (P-1) | ok, `Roles = [customer, supplier]` |
  | Como operador: `AssignRole customer` a un proveedor | ok |
  | Como operador: `AssignRole customer` o `supplier` a un tercero solo `employee` | `ErrNotFound` |
  | Como operador: `RemoveRole customer` de un tercero `customer + supplier` | ok; queda `[supplier]` y lo sigue viendo |
  | Como operador: `RemoveRole customer` de un tercero `customer + employee` | ok; ya no lo ve (`Get` → `ErrNotFound`) |
  | Como operador: `RemoveRole customer` de un tercero solo `customer` | `ErrLastRole` |
  | **INV-14**: `RoleBalances` sustituto que devuelve `[{150000, ARS}, {-2000, USD}]` | `*RoleHasBalanceError` con esos saldos; `removed_at` sigue `NULL`; sin auditoría |
  | **INV-14**: momento de la llamada | el sustituto recibe el `db.Tx` de la operación y, desde otra conexión, un `SELECT … FOR NO KEY UPDATE NOWAIT` de la fila del rol recibe `55P03` (el lock ya está tomado) |
  | `RoleBalances` que falla | la operación devuelve el error envuelto; nada cambia |
  | **Concurrencia (INV-1)**: tercero `customer + supplier`; `RemoveRole customer` y `RemoveRole supplier` en paralelo (admin; mecanismo E con `LockParty`) | exactamente una tiene éxito y la otra `ErrLastRole`; queda un rol. Mutación: sin `LockParty` quedan cero roles → falla |
  | **Concurrencia (ADR-031 §4)**: una transacción del test que simula a 007 toma el lock de la fila del rol `supplier`; `RemoveRole supplier` en paralelo | `RemoveRole` espera (1 backend bloqueado en `pg_blocking_pids`) y termina después del `ROLLBACK` del test. Además, mientras el lock ajeno está tomado `RoleBalances` no se llama, y cuando se llama recibe la misma transacción que tiene el lock (un `FOR NO KEY UPDATE NOWAIT` desde la `tx` recibida no falla). Mutación: `RemoveRole` sin `LockPartyRole` → falla, pero no por contar backends bloqueados (el `UPDATE removed_at` igual espera y se vería 1 en ambos casos): falla porque `RoleBalances` se llama mientras el lock ajeno sigue tomado |
  | Auditoría | claves exactas; sin el importe del dato de referencia (INV-9) |
- **Green**: pasa la tabla.

**T-003-B602 — Implementar `AssignRole` y `RemoveRole`** (`roles.go`; queries `LockPartyRole`,
`ActivatePartyRole`, `RemovePartyRole`, `SetPartyRoleReferencePay`).

**T-003-B603 [T] — Endpoints de roles y barrido de visibilidad y permisos** · Historia 3.2 y 3.3,
FR-009, DD-5, DD-20, INV-6, INV-11, R-1
- **Red** (HTTP + contrato):

  | Caso | Esperado |
  |---|---|
  | `PUT /parties/{id}/roles/customer` con `{}` | `200` con `Party` |
  | `PUT /parties/{id}/roles/employee` con `reference_pay` válido / con `amount_cents: -1` / sin `period` | `200` / `422` (`reference_pay.amount.amount_cents`) / `422` (`reference_pay.period`, `required`) |
  | `PUT /parties/{id}/roles/owner` / `DELETE …/roles/owner` | `404` |
  | `DELETE /parties/{id}/roles/supplier` válido (admin) / último rol | `204` / `409 invalid_state` |
  | `PUT` sin cuerpo / sin `Content-Type` | `400` / `415` |
  | **Barrido de visibilidad y permisos** (INV-6): como Operador, para cada tercero de la tabla (solo `employee`, solo `partner`, solo `supplier`, `customer + employee` con dato de referencia, `customer + supplier`, solo `customer`) y cada operación existente (`listParties` con y sin `q` que lo encuentre, `findPossibleDuplicates` por su teléfono, `getParty`, `updateParty`, `assignPartyRole` y `removePartyRole` con cada rol) | el status y el cuerpo de la tabla de plan §8.4: `404` para los ocultos; para el proveedor, `PATCH` `200`, `PUT …/roles/supplier` `200`, `DELETE …/roles/supplier` `403`; `403` para dar de alta `employee`/`partner`; nunca `employee`/`partner` en `roles` ni `reference_pay` en el JSON; el oculto contado en `hidden_match_count`. Mutaciones: `canSee` devuelve `true` para `employee` → falla; `canRetire(operator, supplier)` devuelve `true` → falla |
  | El mismo barrido como Administrador | todo visible y permitido |
  | Barrido de aislamiento (T-B801 de 001) para las 2 rutas | `404` con ids de otra empresa |
  | Test de rutas contra el contrato | `assignPartyRole` y `removePartyRole` salen de `pendingOperations` |
- **Green**: pasa la tabla.

**T-003-B604 — Implementar los handlers de roles** (decisión de permiso por el rol de la ruta antes
de buscar: dar de alta en `PUT`, retirar en `DELETE`; `DELETE` sin cuerpo).

**Checkpoint Fase 6**: `make check` en verde + prueba independiente.

---

### Fase 7 — Historia 5: archivar y restaurar (P2)

**Objetivo**: archivar oculta al tercero de listas y búsquedas sin borrar nada; restaurar lo devuelve;
el Operador solo archiva y restaura clientes puros (no proveedores).

**Prueba independiente**: archivar un cliente, no verlo en `GET /parties`, verlo con
`include_archived=true` y en la consulta de posibles duplicados, restaurarlo; como Operador, intentar
archivar un proveedor (`403`).

**T-003-B701 [T] — Servicio de archivo** · Historia 5, FR-006, DD-3, DD-5, P-1, P-7, INV-3, INV-10
- **Red** (integración):

  | Caso | Esperado |
  |---|---|
  | `Archive` de un cliente | `archived_at` puesto; fuera de `List` por defecto; `party.archived {}` |
  | `Archive` de uno archivado / `Restore` de uno activo | sin escritura ni auditoría |
  | `Restore` | `archived_at` `NULL`; vuelve a `List`; `party.restored {}` |
  | Un archivado en `FindPossibleDuplicates` | aparece con `Archived` true |
  | `Update`, `AssignRole` y `RemoveRole` sobre un archivado | permitidos; sigue archivado |
  | Como operador: `Archive` de un cliente puro / de un proveedor puro / de un `customer + supplier` / de un `customer + employee` | ok / `authz.ErrForbidden` / `authz.ErrForbidden` / `authz.ErrForbidden` (retirar **todos** los roles, incluidos los que no ve; P-1) |
  | Como operador: `Restore` de un proveedor archivado | `authz.ErrForbidden` |
  | Como operador: `Archive` de un tercero solo `employee` | `ErrNotFound` |
  | Las filas siguen existiendo (consulta directa como rol de empresa) | sí (INV-3) |
- **Green**: pasa la tabla.

**T-003-B702 — Implementar `Archive` y `Restore`** (query `SetPartyArchived`, bajo `LockParty`).

**T-003-B703 [T] — Endpoints de archivo** · contrato, INV-11
- **Red** (HTTP + contrato): `200` con `Party` en ambos; `403` (incluido el Operador con un proveedor)
  y `404` según la regla; el barrido de visibilidad y permisos de T-003-B603 suma `archiveParty` y
  `restoreParty`; barrido de aislamiento para las 2 rutas; las 2 operaciones salen de
  `pendingOperations`.
- **Green**: pasa la tabla.

**T-003-B704 — Implementar los handlers de archivo.**

**Checkpoint Fase 7**: `make check` en verde + prueba independiente.

---

### Fase 8 — Compuerta de performance de la búsqueda (robustez)

**Objetivo**: demostrar que la búsqueda por contenido sin extensiones cumple el target con el volumen
supuesto (ADR-032 §6, S-1).

**Prueba independiente**: la medición de T-003-B801, con su resultado anotado en el plan.

**T-003-B801 [T] [bench] — Compuerta: búsqueda con 10.000 terceros** · DD-6, ADR-032, S-1, R-2
- **Medición** (build tag `bench`, `internal/testsupport/perfbench`, fuera de `make check`):

  | Medición | Cómo | Se registra |
  |---|---|---|
  | M-1: `ListParties` con 10.000 terceros (nombres generados con acentos y apellidos repetidos, la mitad con email, algunos con acentos) y 20.000 teléfonos en una empresa, y otras 50 empresas con 2.000 terceros cada una | 200 consultas como el rol de esa empresa, con 4 términos (texto con muchas coincidencias, texto sin coincidencias, 4 dígitos, prefijo de una letra), `limit 21`, después de 20 consultas de calentamiento | p50 y p95 por término; `EXPLAIN (ANALYZE, BUFFERS)` de cada término |
  | M-2: `FindPossibleDuplicates` con 5 teléfonos, email y documento | 200 consultas | p50 y p95 |

- **Regla de decisión** (fijada antes de medir): pasa si M-1 tiene p95 **≤ 50 ms** en cada término,
  M-2 p95 ≤ 20 ms, y el `EXPLAIN` muestra que la consulta empieza por un índice con `tenant_id`.
  **Si falla**, la fase se detiene: la salida es `pg_trgm` (ADR-032 §6), que vuelve al arquitecto como
  ADR nuevo con aprobación del usuario, o una decisión explícita del usuario registrada en el plan.
- **Green**: resultado anotado en el plan con los números y la decisión.

**Checkpoint Fase 8**: la regla de decisión se cumple, o la decisión del usuario está registrada.

---

### Fase 9 — SC-001 de punta a punta y cierre

**Objetivo**: demostrar por la API el recorrido de la agenda (alta rápida, búsqueda, duplicado,
roles, visibilidad y permisos, archivo); dejar la documentación viva al día, incluidos los
procedimientos de los requisitos de despliegue D-1 y D-2.

**Prueba independiente**: el escenario de T-003-B901 en verde y la verificación de D-1 y D-2
anotada (T-003-B902).

**T-003-B901 [T] — Escenario de la agenda solo con la API** · SC-001, FR-001 a FR-009, INV-6, R-9
- **Red** (HTTP de punta a punta con `apitest`, un solo test):

  | Paso | Esperado |
  |---|---|
  | Registro con `generic`; un Operador invitado (flujo de 001) | `201` |
  | Operador: `POST /parties` con **solo** nombre "Juan Pérez", teléfono `"11 4567-8901"` y `roles: ["customer"]` (SC-001: un pedido) | `201`; `whatsapp_number` `"5491145678901"` |
  | Operador: `GET /parties?q=perez`, `?q=PÉREZ`, `?q=8901` | "Juan Pérez" en los tres |
  | Operador: `POST /parties/possible-duplicates` con `{"phones": ["011 15 4567-8901"]}` | 1 coincidencia, `matched_on: ["phone"]` |
  | Operador: `POST /parties` "J. Perez" con el mismo teléfono escrito `"011 15 4567-8901"` | `201` (el duplicado no bloquea) |
  | Operador: `POST /parties` "Vidriería Norte" con `roles: ["supplier"]`; `PATCH` de su teléfono (P-1) | `201`; `200` |
  | Admin: crea "Carlos Gómez" (`employee`, 2.500.000 ARS por día) y "Ana Ruiz" (`partner` y `employee`), cada uno con un teléfono (INV-2: teléfono o email) | `201` cada uno |
  | Operador: `GET /parties` | Juan Pérez, J. Perez y Vidriería Norte (con `roles: ["supplier"]`); ni Carlos ni Ana |
  | Operador: `GET` de Carlos | `404` |
  | Operador: `PUT /parties/{vidrieria}/roles/customer` | `200`, `roles: ["customer","supplier"]` |
  | Operador: `DELETE /parties/{vidrieria}/roles/supplier` / `POST /parties/{vidrieria}/archive` | `403` / `403` (P-1) |
  | Admin: `DELETE /parties/{vidrieria}/roles/supplier`; después `DELETE …/roles/customer` | `204`; `409 invalid_state` |
  | Operador: `POST /parties/{j-perez}/archive`; `GET /parties`; `GET /parties?include_archived=true`; `POST …/restore` | `200`; sin "J. Perez"; con "J. Perez" `archived: true`; `200` |
  | `pendingOperations` | vacía (y se borra la lista del test) |
- **Green**: pasa la tabla, sin cambios de código de producción en esta tarea.

**T-003-B902 — Documentación viva y requisitos D-1 y D-2** (plan §12.3, §16, §17):
- términos de §17 en `docs/glosario.md` (si no se aplicaron con la aprobación); en
  `docs/modelo-dominio.md`, una sección "Terceros" corta (roles como filas, archivo, quitar un rol con
  saldo desde 007);
- **el procedimiento de verificación de D-1 y D-2** en la documentación de operación del despliegue:
  (1) canario en `GET /api/v1/parties?q=<canario-url>`; (2) **cuerpos canario** con valores
  reconocibles e inventados en cada ruta de D-2: `POST /api/v1/parties/possible-duplicates`
  (teléfono, email `d2-canary-<fecha>@example.test` y documento canario), `POST /api/v1/parties` (un
  tercero de prueba con datos canario), `PATCH` de ese tercero y `PUT …/roles/employee` con un dato de
  referencia canario (plan §12.3; el tercero de prueba se archiva al terminar); (3) búsqueda de cada canario en los registros
  de **cada** componente de la cadena (servidor, proxy, APM o *tracing*, registros de acceso);
  resultado esperado: **cero apariciones**; con la primera verificación anotada (fecha, entorno,
  componentes, resultado) para el servidor;
- `docs/diagramas/07-permisos.html` y `docs/diagramas/manifest.json` con `suppliers.manage_contact`,
  según `docs/diagramas/README.md`;
- estado de la implementación en el plan y en esta sección; las vistas de `docs/diagramas/` que
  listen módulos o tablas.

**Checkpoint Fase 9**: `make check` en verde + la verificación de D-1 y D-2 anotada (cero
apariciones de los canarios en todos los componentes revisados).

---

### Trazabilidad

| Requisito / criterio / decisión | Tareas |
|---|---|
| FR-001 Datos del tercero (P-2, P-3, P-4) | T-003-B101, T-003-B301, T-003-B401, T-003-B403 |
| FR-002 Roles (P-8) | T-003-B101, T-003-B601..B604 |
| FR-003 Cuenta por tercero, rol y moneda | T-003-B101 (`party_roles_party_role_key` como destino de FK); cuentas: spec 007 |
| FR-004 Búsqueda incremental (P-6), incluido el email sin acentos | T-003-B301, T-003-B401, T-003-B403, T-003-B801 |
| FR-005 Posibles duplicados (P-5), incluidos los teléfonos de 6 y 7 dígitos | T-003-B301, T-003-B501..B504 |
| FR-006 Archivar y restaurar (P-7) | T-003-B701..B704 |
| FR-007 WhatsApp y llamada (P-3) | T-003-B301 (`WhatsAppNumber`), T-003-B201, T-003-B403 (mínimo aceptado) |
| FR-008 Dato de referencia del empleado (P-10) | T-003-B101, T-003-B301, T-003-B601, T-003-B603 |
| FR-009 Matriz de permisos por rol del tercero (P-1, variante del usuario) | T-003-B204, T-003-B205, T-003-B301, T-003-B401, T-003-B601, T-003-B603, T-003-B701, T-003-B703, T-003-B901 |
| FR-007 de 001 (fila nueva "Proveedores: alta y edición de datos de contacto") | T-003-B204, T-003-B205 |
| Historia 1 (1, 2, 4, 5) / (3) | T-003-B401, T-003-B403 / T-003-B501, T-003-B503 |
| Historia 2 (1, 5, 6) / (2) / (3, 4) | T-003-B401, T-003-B403 / spec 004 / spec 007 |
| Historia 3 (1 a 4) | T-003-B401, T-003-B601, T-003-B603, T-003-B701 |
| Historia 4 (1 a 3) / (4, 5) | T-003-B601, T-003-B603 / spec 007 |
| Historia 5 (1 a 3, 5) / (4) | T-003-B701, T-003-B703 / specs 007 y 009 (saldo visible) |
| SC-001 | T-003-B901 (por la API); medición en el celular: sección Frontend |
| SC-002 de 001 (0 accesos cruzados) en las rutas nuevas | T-003-B101 (base), T-003-B403, B503, B603, B703 (HTTP) |
| INV-1 | T-003-B601 |
| INV-2 | T-003-B301, T-003-B401 |
| INV-3, INV-4 | T-003-B101, T-003-B701 |
| INV-5 | T-003-B101 (par del email), T-003-B401 |
| INV-6 / DD-5 (tres niveles por rol) | T-003-B301, T-003-B401, T-003-B501, T-003-B601, T-003-B603, T-003-B701, T-003-B703 |
| INV-7 | T-003-B103, T-003-B601 |
| INV-8 / ADR-029 | T-003-B101, T-003-B301, T-003-B601 |
| INV-9 / DD-14 | Filas de auditoría de T-003-B401, B601, B701; T-003-B501 (la consulta no audita) |
| INV-10 / DD-15 | T-003-B401, B601, B701 |
| INV-11 | T-003-B403, B503, B603, B703 |
| INV-12 / DD-7 (forma exacta única, clave de aviso, WhatsApp) | T-003-B101, T-003-B301, T-003-B401, T-003-B403 |
| INV-13 / DD-21 / requisitos D-1 y D-2 | T-003-B403 (log del servidor, URL), T-003-B503 (log del servidor, cuerpo), T-003-B902 (procedimiento y verificación en todos los componentes) |
| INV-14 / DD-16 / ADR-031 §4 y §5 | T-003-B203, T-003-B601 |
| INV-15 | T-003-B301, T-003-B401 |
| DD-9 (teléfonos cortos, consulta por `POST`) | T-003-B501, T-003-B503, T-003-B901 |
| DD-13 contratos (003, 001 v0.7.0) y `pendingOperations` | T-003-B201, T-003-B202, T-003-B204, T-003-B205, T-003-B901 |
| ADR-032 / S-1 | T-003-B301, T-003-B401, T-003-B801 |
| DD-1 fronteras | T-003-B103, T-003-B104, T-003-B203 |
| S-4 (sqlc y columnas generadas) / S-5 (regla de locks) / S-6 (rutas de chi) / S-9 (listas de permisos en tests) | T-003-B102 / T-003-B103 / T-003-B503 / T-003-B204 |

---

## Frontend

Autor: `frontend-architect`. Implementa: `frontend-developer`, **una fase por invocación**, en modo
completo (`.claude/dev-mode`). Diseño: [`ui.md`](ui.md) (Aprobado, 2026-12-05) · ADR-033 (*Accepted*, 2026-12-05) · ADR-015 a ADR-023,
ADR-027 y ADR-030.

### Estado de la implementación (2026-12-09)

Fases **F1 a F5 implementadas** con sus checkpoints. En F6, T-003-F601 y T-003-F602 están
implementadas; T-003-F604 está medida y documentada abajo; T-003-F605 queda documentada en este
cierre. **T-003-F603 sigue pendiente**: el usuario hará las pruebas manuales de accesibilidad y
SC-001 en un celular real antes del cierre final, como T-002-F603. Por eso 003 no se declara
completamente verificada.

El atlas refleja las cuatro pantallas implementadas (S-20 a S-23), sus rutas y los componentes C-06,
C-10, C-11, C-12 y C-13. Glosario y ADR-033 están revisados; la documentación de implementación
queda cerrada con este cambio. Validaciones de documentación y checkpoint: ver reporte de
`T-003-F605` en `crm-progreso`.

### Aprobación y revisiones (2026-12-05 en adelante)

**Aprobado (2026-12-05)** junto con `ui.md`: el usuario aprobó P-F1 a P-F10 con la opción A
(`ui.md` §24) y ADR-033 pasó a *Accepted*. Ninguna fase empezada. Se empieza por **F1**, que se mergea
después del checkpoint de la Fase 2 del backend (contrato de 001 v0.7.0 y cero `$ref` sin resolver en
el de 003).

**Revisión 1 de Codex del PR #92 (2026-12-04)**, corregida antes de la aprobación: T-003-F501 suma la
indicación del único rol visible (que no promete que archivar funcione si puede haber un rol oculto) y
el escenario del Operador con un cliente con rol oculto y el `403` al archivar o restaurar;
T-003-F401 y T-003-F501 prueban la cola por tercero en `api.test.tsx` (la segunda escritura no sale
hasta que responde la primera, y la caché tras cada respuesta); T-003-F202 y T-003-F602 prueban con
teclado una página de "Ver más" sin filas nuevas; T-003-F601 captura la consola con valores canario;
T-003-F603 anota qué pasa al duplicar una pestaña (S-F9).

**Revisión 2 de Codex del PR #92 (2026-12-05)**, corregida antes de la aprobación: T-003-F501 suma
el `403` al restaurar desde el aviso de duplicados (Operador con un archivado con rol oculto: sin
toast, aviso neutro en lugar del botón con el foco y el formulario intacto) y la cola con
`useRestoreParty` en `api.test.tsx`, con las mutaciones que quitan el `scope` de restaurar y de
archivar.

Registro de lo aprobado:

| Fecha | Aprobado | Efecto en esta sección |
|---|---|---|
| 2026-12-05 | P-F1 a P-F10, todas A (`ui.md` §24); ADR-033 *Accepted* | Las fases F1 a F6 tal como están. P-F1: "Agenda" en T-003-F202 y el glosario aplicado (T-003-F605 solo lo revisa). P-F9: la medición de SC-001 en T-003-F601, T-003-F603 y T-003-F604. P-F10: `useHistoryStateValue` en T-003-F102 y S-F9 en T-003-F603 |
| 2026-12-08 | DD-F21 (foco inicial declarado por la pantalla, `ui.md` §18.1) y DD-F22 (sin el corte con `useCan('customers.manage')`, INV-F14), surgidas de la revisión del PR #108; las anotaciones del `ui.md` de 001 (INV-F10, §13, §15, §18); T-003-F205 como tarea aparte | Nueva T-003-F205 (rama `feat/screen-initial-focus`, se mergea antes que T-003-F203 / PR #108, que se rebasa sobre ella); filas nuevas y Green ajustado en T-003-F203; dos filas nuevas en T-003-F204; trazabilidad de INV-F13 e INV-F14 |

### Convenciones de esta sección

Rigen las de la sección Frontend de [`tasks.md` de 001](../001-empresas-usuarios/tasks.md) y de
[002](../002-configuracion/tasks.md): `[T]` con Red que falla por la razón correcta; **se prueba lo
que el usuario percibe** (consultas por rol y nombre accesible, nunca por clase ni por estado
interno); pantallas con el árbol de rutas real (`createMemoryRouter`), un `QueryClient` nuevo por
test y la red con MSW (`onUnhandledRequest: 'error'`); handlers y fixtures tipados con los tipos
generados y con datos ficticios; **nombres por funcionalidad**, nunca por fase o tarea; 003 no agrega
dependencias. Además:

- **Identificadores** (plan DD-17): `T-003-Fnnn`. En el código:
  `// T-003-F202 (003/INV-F11): results on screen always match the term on screen.` Las decisiones e
  invariantes de 003 se citan `003/DD-F3`, `003/INV-F2`; las de 002 con su prefijo (`002/INV-F13`) y
  las de 001 sin prefijo.
- **Una tarea por rama.** Cada tarea `[T]` incluye su implementación: Red → Green → Refactor en la
  misma rama, con nombre por funcionalidad desde `main` (p. ej. `feat/003-party-search`). Las ramas
  de una fase se mergean antes de empezar la siguiente.
- **Rutas del backend**: una fase que consume una ruta de 003 se puede desarrollar y probar con MSW
  antes, pero se **mergea** después de que su fase del backend está en `main` (tabla de dependencias).
- **Archivos de test por funcionalidad**: `features/parties/abilities.test.ts`, `phones.test.ts`,
  `taxId.test.ts`, `labels.test.ts`, `schemas.test.ts`, `PartiesPage.test.tsx` (agenda, búsqueda,
  filtros, "Ver más"), `PartyNewPage.test.tsx`, `PartyPage.test.tsx`, `PartyEditPage.test.tsx`,
  `PossibleDuplicates.test.tsx`, `PartyRoles.test.tsx`, `ReferencePay.test.tsx`,
  `api.test.tsx` (hooks de mutación reales con MSW: la cola por tercero y la caché tras cada respuesta),
  `PartyArchive.test.tsx`; `lib/useHistoryStateValue.test.tsx`, `lib/useDebouncedValue.test.ts`;
  `components/ConfirmDialog.test.tsx`; E2E en `web/e2e/parties-agenda.spec.ts` y
  `web/e2e/parties-accessibility.spec.ts`.
- **Qué se sustituye y qué no**: la tabla de 001 sin cambios. La red con MSW; nunca hooks de datos,
  `QueryClient`, router, React Hook Form, Zod ni Radix. Las funciones puras (`abilities.ts`,
  `phones.ts`, `taxId.ts`, `schemas.ts`, `labels.ts`, y `money.ts` y `terminology.ts` de 002) se usan
  **reales** en los tests de pantalla. Los *debounce* se prueban con los temporizadores falsos de
  Vitest y `userEvent.setup({ advanceTimers })`, nunca con esperas reales.
- **MSW sin pedidos retenidos** (lección del PR #85 de 002): un test que retiene una respuesta usa
  `gate()` y lo libera en un `finally`; ningún `delay('infinite')`.
- **Fixtures** (`src/test/parties.ts`): "Juan Pérez" (persona, cliente; "11 4567-8901" · Celular,
  `whatsapp_number` "5491145678901"; email `juan@example.test`; CUIT de prueba calculado por el test);
  "Vidriería Norte" (empresa, proveedor; "011 15 4321-0000", `whatsapp_number` `null`); "Laura Díaz"
  (cliente y proveedor; solo email); "Carlos Gómez" (empleado, dato de referencia ARS 25.000,00 por
  día); "Ana Ruiz" (socia y empleada); "J. Perez" (cliente, archivado, mismo teléfono que Juan escrito
  "011 15 4567-8901"); "Rosa Medina" (cliente y empleada: para el Operador, una clienta con un rol
  oculto, y el handler responde `403` si el Operador la archiva o la restaura, como el servidor); un
  generador de N terceros para la paginación. Los handlers aplican la
  visibilidad de plan §8.4 según la sesión del test (Operador: sin Carlos ni Ana, sin roles ocultos ni
  `reference_pay`), así los tests de pantalla prueban lo que de verdad le llega a cada rol. Sesiones de
  Administrador y de Operador con las listas de `permissions` de la matriz de 001 v0.7.0 (S-F3).
  Variante de nombres "renombrada" de 002 (Cliente → "Comitente"/"Comitentes", masculino).
- **E2E**: Chromium en cada PR y WebKit antes de liberar, contra el binario con HTTPS; axe en cada
  pantalla; un grupo nuevo del CI para los dos specs de 003 (T-003-F601).

### Comandos de validación

Los de 001 y 002, sin comandos nuevos: `npm run gen:api`, `npm run lint` (incluye la verificación de
los generados), `npm run typecheck`, `npm test`, `npm run build`, **`npm run check` (checkpoint de
cada fase)**, `npm run e2e`, `make web-check` y `make check-all`. `make check` corre solo el backend.

### Dependencias con el backend

| Fase | Para mergear necesita en `main` | La prueba independiente necesita | Hallazgos |
|---|---|---|---|
| F1 | Checkpoint de la Fase 2 del backend: contrato de 001 v0.7.0 con `generated/001.ts` regenerado (T-003-B205) y cero `$ref` sin resolver en el contrato de 003 (T-003-B201) | Backend de 001 y 002 | — |
| F2 | Fase 4 (`GET/POST /parties`, `GET/PATCH /parties/{partyId}`) | Fase 4 | H-1 (observación, sin cambio) |
| F3 | Fase 5 (`POST /parties/possible-duplicates`) | Fase 5 | — |
| F4 | Fase 6 (`PUT/DELETE /parties/{partyId}/roles/{role}`) | Fase 6 | H-3 (observación, sin cambio) |
| F5 | Fase 7 (`POST /parties/{partyId}/archive` y `…/restore`) | Fase 7 | H-2 (observación, sin cambio) |
| F6 | Fase 9 (`pendingOperations` vacía) | Backend de 003 completo | — |

Las fases 1 a 3 del backend las implementa Codex, cada una en su rama. Cuentan cuando están mergeadas en `main`, no antes. F1 se puede desarrollar en paralelo, pero se mergea recién con el checkpoint de la Fase 2 en `main` (T-003-B201 y T-003-B205). El trabajo contra MSW sigue el contrato, que es el canónico, no el estado de esas ramas.

---

### Fase F1 — Fundacional: contrato de 003 en el cliente, permisos, piezas puras y compartidas

**Objetivo**: los tipos de 003 se generan y se combinan con los de 001 y 002; existen la tabla de
permisos por rol del tercero, las piezas puras de teléfonos y documentos, los textos de error por
contexto y por campo, el hook del estado del historial (ADR-033), el *debounce* y los cambios
compatibles en `ConfirmDialog`. Todavía no se consume ninguna ruta de 003 ni hay pantallas nuevas.

**Prueba independiente**: `npm run check` en verde y, en el navegador contra el backend, las
pantallas de 001 y 002 se operan igual que antes (incluidas las confirmaciones de Usuarios y de
Etapas, con el foco de vuelta en su disparador).

**T-003-F101 [T] — Contrato de 003 en el cliente y piezas puras** · `ui.md` §9, §12.2, §12.3, §13,
§16.4; INV-F2, INV-F10, INV-F12, NFR-F7, DD-F6, DD-F15
- **Red**:

  | Pieza | Caso | Esperado |
  |---|---|---|
  | `schema.test-d.ts` | rutas de `Paths001`, `Paths002` y `Paths003` | disjuntas (`AssertDisjoint`); `paths` tiene `/parties`, `/parties/possible-duplicates`, `/stages` y `/me` |
  | `types.test-d.ts` | `ReferencePay['amount']`; `Permission` | `Money` de `generated/001`; `Permission` incluye `'suppliers.manage_contact'` |
  | `queryKeys` | `parties.list({ q: 'per', role: null, includeArchived: false })`, `parties.detail('x')`, `parties.write('x')` | `['parties','list',{…}]`, `['parties','detail','x']`, `['parties','write','x']` |
  | `partyAbilities` | cada fila de la tabla de plan §8.4, con las `permissions` de `/me` del Administrador y del Operador | los tres niveles iguales a la tabla. Operador: ve y maneja `customer` y `supplier`, retira solo `customer`, no ve `employee` ni `partner`. Administrador: todo |
  | | `visibleRoleFilters` / `manageableRoles` del Operador | `['customer','supplier']` / `['customer','supplier']` |
  | `canArchiveOrRestore` | Operador con `['customer']` / con `['customer','supplier']`; Administrador con `['supplier','employee']` | `true` / `false` / `true` |
  | `removableRoles` | Operador con `['customer','supplier']` / con `['customer']`; Administrador con `['supplier']` | `['customer']` / `[]` / `[]` (P-F6) |
  | `addableRoles` | Operador con `['customer']`; Administrador con `['customer']` | `['supplier']` / `['supplier','employee','partner']` |
  | `seesAllRoles` | Administrador / Operador | `true` / `false` |
  | `soleRoleHint` | Administrador con `['customer']`; Operador con `['customer']`; Operador con `['supplier']`; cualquiera con dos roles | `'archive'` / `'archiveOrAsk'` / `'ask'` / `null` (BR-F6) |
  | `canEditContact` | Operador con `['supplier']` | `true` |
  | `phoneExactForm` | `"11 4567-8901"`, `"+54 9 11 4567-8901"`, `" +1 (212) 555-0199 "`, `"011 15 4567-8901"`, `"123456"`, `"+123456789012345"` | `"1145678901"`, `"+5491145678901"`, `"+12125550199"`, `"0111545678901"`, `"123456"`, `"+123456789012345"` |
  | | `"12345"`, `"1234567890123456"`, `"11-4567-89x1"`, `"1 2+3456"`, `"+"`, `""`, `"11\t4567-8901"` (tabulador, decisión 2026-12-08), `"11/4567-8901"` (barra, decisión 2026-12-08) | `null` en todos |
  | `phoneNumberProblem` | `""`, 31 caracteres válidos, `"12345"`, `"11 4567-8901"` | `'required'`, `'too_long'`, `'invalid_format'`, `null` |
  | `telHref` | `"011 15 4567-8901"`, `"+54 9 11 4567-8901"` | `"tel:0111545678901"`, `"tel:+5491145678901"` |
  | `whatsAppHref` | `"5491145678901"` / `"1234567"` / `"549abc1234"` | `"https://wa.me/5491145678901"` / lanza / lanza (INV-F12) |
  | `taxIdProblem` | `"20-12345678-3"`, `"12.345.678"`, `"1234567"`, `"20 12345678 3"` | `null` |
  | | `"123456789"`, `"20/12345678/3"`, 21 caracteres | `'invalid_format'`, `'invalid_format'`, `'too_long'` |
  | `cuitCheckDigitWarning` | un CUIT de prueba válido con guiones / el mismo con el último dígito cambiado / un DNI de 8 | `false` / `true` / `false` |
  | `formatTaxId` | `"20123456783"` / `"12345678"` / `"1234567"` | `{ 'CUIT o CUIL', '20-12345678-3' }` / `{ 'DNI', '12.345.678' }` / `{ 'DNI', '1.234.567' }` |
  | `messageForError` | `not_found` con `'party'`, `'partyRole'`, `'partyArchive'`, `'partyRestore'` | "No encontramos a esta persona o empresa." con la descripción de `ui.md` §13.1 |
  | | `forbidden` con `'partyRole'` / `'partyArchive'` / `'partyRestore'` / `'party'` | los textos de §13.1 (`'partyArchive'` dice "archivar" y `'partyRestore'` dice "restaurar", sin "Para darlo de baja"); ninguno contiene "empleado", "socio" ni "otro rol" (INV-F10) |
  | | `invalid_state` con `'partyRole'` / con `'stage'` y `'users'` | "No se puede quitar el único rol." / sin cambios |
  | `fieldErrorMessage` | `('phones.3.number','invalid_value','party')`, `('phones.0.number','invalid_format','party')`, `('tax_id','invalid_format','party')`, `('notes','too_long','party')`, `('employee_reference_pay.amount.amount_cents','invalid_value','referencePay')`, `('reference_pay.period','required','referencePay')` | los textos de §13.2 |
  | | `('tax_id','invalid_format')` sin *scope* | el texto de 001, sin cambios |
  | `partyRoleLabels` | con `DEFAULT_LABELS` / con la variante "Comitente" | `customer`: "Cliente", "Clientes", "cliente" / "Comitente", "Comitentes", "comitente"; `supplier`: "Proveedor", "Proveedores", "proveedor" |
  | `describeMatch` | `['phone']`, `['phone','email']`, `['phone','email','tax_id']` | "Mismo teléfono", "Mismo teléfono y mismo email", "Mismo teléfono, mismo email y mismo documento" |
  | `labels.test-d.ts` | `partyKindLabels`, `payPeriodLabels`, `matchFieldLabels` | `Record` exhaustivo: quitar una clave no compila |
- **Mutaciones**: `canRetire('supplier')` atado a `suppliers.manage_contact` → falla la fila del
  Operador; `phoneExactForm` que descarta el `+` → falla `"+54 9 11 4567-8901"`.
- **Green (implementación)**: entrada `'003'` en `web/redocly.yaml` y `generated/003.ts`; `schema.ts`
  con `Paths001 & Paths002 & Paths003`; alias de `types.ts` (`ui.md` §12.2); `queryKeys.parties`;
  `features/parties/abilities.ts`, `phones.ts`, `taxId.ts`, `labels.ts`; contextos `'party'`,
  `'partyRole'`, `'partyArchive'`, `'partyRestore'` y `'partyDuplicates'` y *scopes* `'party'` y `'referencePay'` en
  `api/errorMessages.ts`.
- **Refactor**: que los máximos por *scope* salgan de la misma tabla que los mensajes; un solo patrón
  de caracteres admitidos para teléfono (lo usan `phoneExactForm` y `phoneNumberProblem`).

**T-003-F102 [T] — Piezas compartidas: estado del historial, *debounce*, foco de `ConfirmDialog` y
casilla** · ADR-033, INV-F1, NFR-F8, S-F2, `ui.md` §16.1, §16.4
- **Red**:

  | Pieza | Caso | Esperado |
  |---|---|---|
  | `useHistoryStateValue('partySearch', '')` en un router de memoria en `/parties?role=supplier` | sin estado / escribir `"per"` | `''` / `location.state.partySearch === 'per'`; `pathname` `/parties` y `search` `?role=supplier` sin cambios; el componente no se desmonta (un contador de montajes sigue en 1) |
  | | escribir `"per"`, navegar a `/parties/x` y volver (`navigate(-1)`) | el valor vuelve a ser `"per"` |
  | | escribir dos veces y después `navigate(-1)` | sale de `/parties` (el historial no creció: `replace`) |
  | | `location.state` con otras claves | se conservan |
  | `useDebouncedValue(v, 300)` con temporizadores falsos | cambios a 0, 100 y 250 ms; avanzar 299 / 300 ms desde el último | sigue el valor inicial / el último |
  | | `flush()` antes de los 300 ms | asienta enseguida |
  | `ConfirmDialog` con `returnFocusRef` | abierto desde un ítem de `DropdownMenu`; cerrar con "Cancelar" y con Esc | el foco va a `returnFocusRef` |
  | | sin `returnFocusRef` (usos de 001 y 002) | sin cambios: los tests existentes de Usuarios, Etapas y el cierre de sesión siguen en verde |
  | `ui/checkbox` dentro de una tarjeta `<label>` | rol, nombre y Space | `role="checkbox"` con el nombre de la etiqueta; Space alterna `aria-checked` |
- **Green (implementación)**: `lib/useHistoryStateValue.ts`, `lib/useDebouncedValue.ts`,
  `returnFocusRef` en `ConfirmDialog` con `lib/useOpenerFocus.ts`, `components/ui/checkbox.tsx` con
  el CLI de shadcn (la casilla no hereda el mínimo de 44 px: el objetivo es la tarjeta, DD-F13 de
  002). El resultado de S-F2 se anota en el PR.
- **Refactor**: que `FormDialog`, `BlockedActionDialog` y `ConfirmDialog` compartan
  `useOpenerFocus` sin copiar su lógica.

**Checkpoint Fase F1**: `npm run check` en verde + prueba independiente.

---

### Fase F2 — Historia 1: agenda, alta, ficha y edición (P1) — primer slice vertical (SC-001)

**Objetivo**: el Administrador y el Operador buscan en la agenda mientras escriben y filtran por rol;
cargan un cliente desde el celular con nombre y teléfono; lo ven en su ficha con "Llamar" y
"WhatsApp", y corrigen sus datos. La barra muestra "Agenda". Cada pantalla llega navegable por
teclado y con sus estados de carga, vacío y error.

**Prueba independiente**: contra el backend (Fase 4), en Chromium a 375 px: "Agenda" → "Nuevo
cliente" → "Juan Pérez" y "11 4567-8901" → Enter → la ficha con "Llamar" y "WhatsApp"
(`https://wa.me/5491145678901`); volver a la agenda; "perez", "PÉREZ" y "8901" encuentran a Juan;
editar el teléfono a "011 15 4567-8901" → la ficha muestra solo "Llamar" y la ayuda de WhatsApp. La
barra de direcciones nunca muestra "perez" ni el teléfono.

**T-003-F201 [T] — Formulario del tercero: esquema, payloads y filas de teléfono** · Historia 1.1,
1.4, 1.5; BR-F3, BR-F18, BR-F19, BR-F20; INV-F5, INV-F6; NFR-F7; DD-F15; `ui.md` §14.2, §16.4, §17
- **Red** (puro):

  | Caso | Esperado |
  |---|---|
  | `partyFormSchema({ mode: 'create', manageableRoles: ['customer','supplier'] })` con "Juan Pérez", "11 4567-8901" y `customer` | válido |
  | Nombre `""` / `"   "` / solo U+0085 / 121 *code points* / 120 "ñ" | `required` / `required` / `required` (`trimSpace`) / `too_long` / válido |
  | Sin teléfonos válidos y sin email | error en `phones.0.number` con "Cargá al menos un teléfono o un email." (BR-F20) |
  | Sin teléfono y con email `ana@example.test` | válido |
  | Filas `["11 4567-8901", "", "011 4567-8901"]` (la del medio sin etiqueta) | válido (la fila vacía se ignora) |
  | Fila con etiqueta "Taller" y sin número | `required` en `phones.N.number` ("Escribí el número o quitá esta fila.") |
  | `"11 4567-8901"` y `"11-4567-8901"` | `invalid_value` en la segunda ("Ese número ya está en la lista.") |
  | `"11 4567-8901"` y `"+54 11 4567-8901"` (terminan igual, formas distintas) | válido (plan DD-7) |
  | Etiqueta de 31; email `"ana@"`; email de 255 | `too_long`; `invalid_format`; `too_long` |
  | Documento `"123456789"` / un CUIT con el dígito verificador mal | `invalid_format` / válido (la advertencia es aparte, BR-F18) |
  | `roles: []` | `required` ("Elegí al menos un rol.") |
  | Con `employee`, importe `"25.000"` y sin período | `required` en `employee_reference_pay.period` |
  | Con `employee`, importe vacío | válido; `toPartyCreate` → `employee_reference_pay: null` |
  | Importe `"90.071.992.547.409,92"` | `invalid_value` ("El importe es demasiado grande.") |
  | `toPartyCreate` con filas `[A, vacía, B]` | `body.phones` = `[A, B]` (etiqueta vacía → `null`), `phoneRows` = `[0, 2]`; textos recortados; opcionales vacíos → `null`; `kind` `'person'` |
  | `toPartyCreate` sin `employee` pero con el dato de referencia cargado | sin `employee_reference_pay` |
  | `partyChanges(base, valores)` sin cambios | `body` `{}` |
  | Solo cambia el nombre / se vacía el email | `{ name }` / `{ email: null }` |
  | Cambia la etiqueta del segundo teléfono / se usa el segundo como principal | `{ phones: [lista completa] }` con `phoneRows` / `{ phones: [B, A] }` |
  | `duplicateProbe(valores, null)` con `"11 4567"` / `"11 45"` / email `"ana@example"` / documento `"1234567"` | `phones: ["114567"]` / sin teléfonos (`null` si no hay otro criterio) / sin email / `tax_id: "1234567"` |
  | `duplicateProbe` en edición: la base tiene `"11 4567-8901"`; los valores, ese y `"4321-5678"` | `{ phones: ["43215678"], exclude_party_id: base.id }` |
  | `duplicateProbe` en edición sin cambios en teléfonos, email ni documento | `null` |
  | `partyFormValues(null, { role: 'supplier', prefill: { phone: '8901 2345' } })` | `roles: ['supplier']`; `phones[0].number` `'8901 2345'` |
- **Mutaciones**: `toPartyCreate` que devuelve `phoneRows` con los índices del pedido → falla la fila
  `[A, vacía, B]`; `partyChanges` que manda `phones` siempre → falla "solo cambia el nombre".
- **Green (implementación)**: `features/parties/schemas.ts` (`ui.md` §16.4), con los esquemas
  declarados contra los tipos del contrato (`satisfies`).
- **Refactor**: una sola normalización de filas de teléfono para el esquema, `toPartyCreate`,
  `partyChanges` y `duplicateProbe`.

**T-003-F202 [T] — S-20 Agenda: búsqueda incremental, filtros, "Ver más" y "Agenda" en la barra** ·
Historia 1.2; FR-004; BR-F1, BR-F2, BR-F10, BR-F14, BR-F15; INV-F1, INV-F3, INV-F8, INV-F9, INV-F11;
DD-F1, DD-F3, DD-F4, DD-F5, DD-F13; S-F1, S-F6; P-F1, P-F7, P-F8, P-F10; `ui.md` §14.1, §15.2
- **Red** (`PartiesPage.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | El shell como Administrador y como Operador | la barra dice "Inicio", "Agenda", "Ajustes", en ese orden; "Agenda" lleva a `/parties` y queda marcada (`aria-current="page"`) |
  | Entrar a `/parties` (Administrador, 3 terceros) | `<h1>` "Agenda" con el foco; `document.title` "Agenda · {Empresa}"; "Cargando la agenda" y después la lista en el orden del servidor; la región viva anuncia "3 resultados." |
  | Fila con `whatsapp_number` / con `null` / sin teléfono y con email | "Llamar a Juan Pérez" (`tel:1145678901`) y "WhatsApp a Juan Pérez (se abre en otra pestaña)" (`https://wa.me/5491145678901`, `target="_blank"`, `rel="noopener noreferrer"`) / solo "Llamar a Vidriería Norte" / el email y ningún botón |
  | Insignias y botón con los nombres por defecto / con la variante "Comitente" | "Cliente · Proveedor" y "Nuevo cliente" / "Comitente · Proveedor" y "Nuevo comitente" |
  | Tipear "p", "pe", "per" en menos de 300 ms (temporizadores falsos) | un solo `GET /parties` con `q=per`, a los 300 ms del último; la URL del router no contiene "per" y `location.state.partySearch` es `"per"` (INV-F1) |
  | El `GET` de "per" retenido con `gate()` | la lista anterior con `aria-busy="true"` y "Buscando…"; al liberar, la nueva sin `aria-busy` y el anuncio |
  | El `GET` de "per" retenido y el usuario sigue hasta "pere" | la respuesta de "per", liberada después, no aparece; se ven los resultados de "pere" (INV-F11) |
  | Término nuevo con `503` (después de los reintentos de 001) | `ErrorState` "No pudimos buscar «per»." + "Reintentar"; la lista anterior ya no se ve; "Reintentar" trae los resultados |
  | Sin resultados para "zzz" | "No encontramos «zzz»." + "Buscar también en archivados" (no se ofrece hasta F5) + "Cargar a «zzz»" → `/parties/new?role=customer` con `location.state.prefill.name` `"zzz"`; la URL no contiene "zzz" |
  | Sin resultados para "8901 2345" | "Cargar a «8901 2345»" precarga el teléfono |
  | Agenda vacía sin búsqueda | `EmptyState` "Tu agenda está vacía." + "Nuevo cliente" |
  | Filtros como Operador / como Administrador | "Todos", "Clientes", "Proveedores" / además "Empleados" y "Socios" |
  | Elegir "Proveedores" | URL `?role=supplier` (`replace`); `GET` con `role=supplier` y el mismo término; el botón dice "Nuevo proveedor" y lleva a `/parties/new?role=supplier` |
  | `/parties?role=employee` como Operador | se ignora: "Todos" marcado y `GET` sin `role` |
  | `has_more: true` → "Ver más resultados" | `GET` con `offset=20`; se agregan 20; el foco sigue en el botón; anuncio "Se agregaron 20 resultados." |
  | "Ver más" que trae la última página | el botón desaparece y el foco va al enlace de la primera fila nueva (INV-F9) |
  | Con teclado (Tab hasta "Ver más resultados", Enter), la página siguiente llega **vacía** con `has_more: false` (otra persona archivó terceros antes de ese `offset`) | el botón desaparece; el foco va al `<h2>` "Resultados" (nunca a `<body>`); la región viva anuncia "No hay más resultados."; las filas cargadas siguen (INV-F9) |
  | Lo mismo con una página que solo trae filas repetidas (INV-F8) y `has_more: false` / `has_more: true` | el foco va al `<h2>` "Resultados" / el foco sigue en el botón y se anuncia "No se agregaron resultados nuevos." |
  | La segunda página repite un id de la primera | una sola fila (INV-F8) |
  | `503` en "Ver más" | las filas siguen; `FormAlert` "No pudimos cargar más resultados." + "Reintentar", con el foco |
  | Ir a una ficha y volver con atrás | el campo dice "per" y la lista sale de la caché, sin *skeleton* |
- **Green (implementación)**: `PartiesPage`, `PartySearchBar`, `RoleFilter` (sin la casilla de
  archivados, que llega en F5), `PartyListItem`, `RoleBadges`, `PhoneActions`; `useParties` y
  `flattenParties`; la ruta `parties` en `router.tsx`; "Agenda" en `AppShell` con
  `useCan('customers.manage')` y el ícono de S-F6; `src/test/parties.ts`. Si `e2e/shell-layout.spec.ts`
  fija los ítems de la barra, se actualiza en esta rama.
- **Refactor**: los textos de la región viva en una función pura; nada se formatea por fila más allá
  del texto que llega armado.

**T-003-F203 [T] — S-21 Alta rápida y S-22 Ficha en lectura** · Historia 1.1, 1.5, 2.1, 2.5, 2.6,
3.1; FR-001, FR-007; SC-001; BR-F2, BR-F3, BR-F10, BR-F17, BR-F18, BR-F19, BR-F20, BR-F22, BR-F23;
INV-F6, INV-F9, INV-F13, INV-F14; DD-F10, DD-F11, DD-F14, DD-F18, DD-F21, DD-F22; NFR-F2 (a), NFR-F2 (b);
P-F2, P-F5; `ui.md` §14.2, §14.3, §15.1, §18.1
- **Depende de T-003-F205**: el PR #108 se rebasa sobre ella antes del merge.
- **Red** (`PartyNewPage.test.tsx`, `PartyPage.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | `/parties/new?role=customer` como Operador | `<h1>` "Nuevo cliente"; foco en "Nombre o razón social"; casillas "Cliente" (marcada) y "Proveedor", sin "Empleado" ni "Socio"; "Más datos" cerrado; el teléfono es `type="tel"`; ningún request al abrir |
  | Como Administrador con `?role=employee` | `<h1>` "Nuevo empleado"; cuatro casillas con "Empleado" marcada |
  | SC-001: nombre, teléfono y Enter en el teléfono | **un** `POST /parties` con `name`, `phones: [{ number: "11 4567-8901", label: null }]`, `roles: ["customer"]`, `kind: "person"` y los opcionales en `null`; "Guardando…"; `201` → toast "Guardamos a «Juan Pérez»."; `replace` a `/parties/{id}` (atrás no vuelve al formulario); la ficha se pinta sin otro `GET` |
  | Enviar sin teléfono ni email | ningún request; error en "Teléfono 1" con "Cargá al menos un teléfono o un email." y el foco ahí |
  | Documento inválido con "Más datos" cerrado | la sección se abre y el foco va a "CUIT o DNI" (BR-F22) |
  | Un CUIT con el dígito verificador mal, al salir del campo | "Revisá el CUIT: el último número no coincide. Podés guardarlo igual." con `aria-invalid="false"`; "Guardar" envía |
  | Agregar dos filas y quitar la del medio | el foco va al número de la fila que ocupa su lugar; con 5 filas no está "Agregar otro teléfono" |
  | "Usar el teléfono 2 como principal" | pasa a "Teléfono 1 · Principal" y el foco va a su número |
  | `422` con `phones.1.number` `invalid_value` al enviar `[A, vacía, B]` | el error aparece en la tercera fila del formulario (la de B), no en la segunda (INV-F6) |
  | `422` con `phones` `required` | el texto de BR-F20 en la primera fila |
  | `503` al guardar / error de red | `FormAlert` con "Reintentar" / "No hay conexión." enseguida; en los dos, lo cargado intacto |
  | Salir con cambios sin guardar | el aviso de 001; "Quedarme" conserva todo |
  | Con `location.state.prefill.name` | el nombre precargado y el foco en el teléfono |
  | En S-20 (`/parties`), tocar "Nuevo cliente" | `/parties/new?role=customer`; `<h1>` "Nuevo cliente"; el foco en "Nombre o razón social", **no** en el `<h1>`, y sigue ahí después de un ciclo más (efectos y observador de `RootLayout`) (DD-F21) |
  | En S-20 sin resultados para "zzz", tocar "Cargar a «zzz»" | el nombre "zzz" y el foco en "Teléfono 1 · Principal" (DD-F21) |
  | En S-20 sin resultados para "8901 2345", tocar "Cargar a «8901 2345»" | el teléfono precargado y el foco en "Nombre o razón social" |
  | Las dos primeras con `strictMode: true` | igual |
  | Desde S-21 (llegado desde S-20), atrás | `<h1>` "Agenda" con el foco (la declaración de S-21 no queda vigente) |
  | La ficha, llegando desde la agenda (enlace de la fila) | `<h1>` con el nombre y el foco, puesto cuando aparece después del *skeleton* |
  | Entrada directa a `/parties/{id}` | el foco no se mueve (rige 001; INV-F13) |
  | Con la ficha a la vista y el foco en "Llamar al 11 4567-8901", un refetch (foco de la ventana) trae otro email | el email nuevo a la vista y el foco sigue en "Llamar al 11 4567-8901" (INV-F13) |
  | S-22 con la sesión sin `customers.manage` y `GET /parties/{id}` → `403 forbidden` | un `GET` de la ficha; después de releer `/me`, "No tenés acceso a esta sección" (INV-F14) |
  | S-22 con la sesión en caché sin `customers.manage` pero `GET /parties/{id}` → `200` | la ficha (no hay "Sin permiso" falso) |
  | S-21 con la sesión sin `customers.manage` | el formulario, ningún pedido al abrir; "Guardar" → `POST` `403` → releída `/me` sin el permiso → "No tenés acceso a esta sección" (INV-F14) |
  | S-21: `POST` `403` con la sesión releída que todavía tiene `customers.manage` | `FormAlert` con el texto de `forbidden`; lo cargado intacto; casillas recalculadas |
  | S-20 con la sesión sin `customers.manage` y `GET /parties` → `403` / con `GET` `200` | "No tenés acceso a esta sección" / la agenda (INV-F14; S-20 no cambia, se agrega la cobertura) |
  | Ficha con dos teléfonos (uno con `whatsapp_number`, otro sin), llegando desde la agenda | `<h1>` con el nombre y el foco; "Persona · Cliente"; "Principal" en el primero; "Llamar al 11 4567-8901" y "WhatsApp al 11 4567-8901 (se abre en otra pestaña)"; en el segundo, "WhatsApp no disponible para este número." y la ayuda para quien edita |
  | Datos | `<dl>` con "CUIT o CUIL 20-12345678-3", el email, la dirección y las notas con sus saltos de línea; los campos vacíos no aparecen |
  | Secciones de proyectos y saldos (P-9) | no hay ningún encabezado "Proyectos", "Saldos" ni "Cuenta corriente" |
  | Roles en la ficha (antes de F4) | los roles visibles en texto, sin "Quitar" ni "Agregar rol" |
  | `404` / error de carga | `<h1>` "No encontramos a esta persona o empresa" + "Volver a la agenda" / `ErrorState` "No pudimos cargar los datos." + "Reintentar" |
  | El Operador abre un proveedor | sus datos, sin `reference_pay` ni roles ocultos (el handler los omite como el servidor) |
  | Montar S-20 | se pide el chunk de S-21 (espía sobre la función `lazy` de la ruta) (DD-F14). Fila movida desde T-003-F202 (2026-12-08): la ruta `parties/new` y `PartyNewPage` nacen en esta tarea |
- **Green (implementación)**: `PartyNewPage`, `PartyForm`, `PhoneFieldList`, `PartyPage` (Teléfonos,
  Datos y Roles en texto), `useCreateParty`, `useParty`, rutas `parties/new` y `parties/:partyId`.
  S-20 suma la precarga del chunk de S-21 al montarse (DD-F14; movida desde F202 el 2026-12-08).
  `PartyForm` deja de enfocar al montarse (sin su efecto de foco) y declara con `useInitialFocus` el
  campo que le indica `PartyNewPage` (`initialFocus`); el `<form>` lleva el texto del `<h1>` como
  nombre (`formLabel`). `PartyPage` sin el efecto que enfoca su `<h1>`. Sin el corte con
  `useCan('customers.manage')` en `PartyNewPage` y `PartyPage`, y sin el permiso en el `enabled` de
  `useParty`; "Sin permiso" tras `403` + sesión releída, con la misma condición que `PartiesPage`
  (DD-F22).
- **Refactor**: `PartyForm` sin red ni rutas (todo por props); la ficha no conoce el formulario.

**T-003-F204 [T] — S-23 Editar datos** · Historia 1.4; BR-F4, BR-F17, BR-F20; INV-F4 (el `PATCH` en
la cola del tercero), INV-F5; DD-F19; `ui.md` §14.4
- **Red** (`PartyEditPage.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | "Editar" en la ficha | `/parties/{id}/edit`; `<h1>` "Editar datos" y el nombre debajo; todas las secciones abiertas, sin roles; el formulario aparece sin *skeleton* (caché) |
  | Entrada directa | *skeleton* "Cargando los datos" y después el formulario |
  | Cambiar solo el teléfono principal | `PATCH` con `{ phones: [...] }` y nada más; `200` → toast "Guardamos los cambios de «Juan Pérez»."; `replace` a la ficha con el número nuevo |
  | Guardar sin cambios | ningún request; toast "No hay cambios para guardar." |
  | Vaciar el único teléfono sin email | error de BR-F20, ningún request |
  | Una relectura al enfocar trae otro email; el usuario cambia solo el nombre | `PATCH { name }` (la base no cambió, INV-F5) |
  | `404` al guardar / `422` en `phones.0.number` | estado "No encontrado" / error en la fila |
  | Tercero archivado | el aviso de archivado sin "Restaurar"; se puede guardar |
  | Cambios sin guardar | el aviso de salida |
  | La mutación | `mutationKey` `['parties','write',id]` y `scope` `party:{id}` (inspección de la `MutationCache`) |
  | "Editar" en la ficha | el foco en el `<h1>` "Editar datos" (no declara foco inicial, §18.1) |
  | `GET` `403` con la sesión releída sin `customers.manage` | "No tenés acceso a esta sección" (INV-F14) |
- **Green (implementación)**: `PartyEditPage` con `PartyForm` en modo edición; `useUpdateParty` en la
  cola del tercero; ruta `parties/:partyId/edit`.
- **Refactor**: la preparación del formulario compartida entre S-21 y S-23.

**T-003-F205 [T] — Foco inicial declarado por la pantalla (`RootLayout`)** · INV-F10 de 001; DD-F21,
INV-F13; NFR-F2 (b); `ui.md` §16.1, §18.1
- **Orden**: rama propia desde `main` (`feat/screen-initial-focus`); se mergea **antes** que
  T-003-F203 (PR #108), que se rebasa y declara el foco de S-21 con esta pieza. Toca código de 001
  (`RootLayout`); ninguna pantalla de 001 ni de 002 cambia.
- **Red** (`app/initialFocus.test.tsx`, con `renderApp` y una pantalla de prueba inyectada con
  `protectedPage`, con un `<h1>` y un campo que declara con `useInitialFocus`):

  | Caso | Esperado |
  |---|---|
  | Desde Inicio, navegar a la pantalla de prueba | el foco en el campo, y sigue ahí después de que el observador procesa los cambios del DOM (un ciclo más); el `<h1>` sin `tabIndex`; `document.title` "{h1} · {Empresa}" |
  | Lo mismo con `strictMode: true` | igual |
  | La pantalla declara `null` / su resolutor devuelve `null` o un nodo desconectado | el foco en el `<h1>` |
  | Carga directa de la URL de la pantalla que declara (la sesión llega después de `SessionLoader`) | el foco en el campo |
  | Salir de la pantalla de error de render ("Ir al inicio") hacia la pantalla que declara | el foco en el campo |
  | Desde la pantalla que declara, navegar a "Ajustes" | el foco en el `<h1>` "Ajustes" (la declaración se retiró al desmontarse) |
  | En la pantalla que declara, su contenido se reemplaza en el lugar por otro `<h1>` con el foco en `<body>` | el foco en el `<h1>` nuevo (la declaración no aplica fuera de una entrada) |
  | Con el foco ya en el campo, un cambio posterior del DOM (un toast) | el foco no se mueve |
  | Los tests de INV-F10 de `shell.test.tsx` | verdes **sin modificarlos** |
- **Mutaciones**: `RootLayout` que ignora la declaración → falla la primera fila; que la aplica en el
  reemplazo en el lugar → falla esa fila; que no la retira al desmontar → falla "navegar a Ajustes"; que
  enfoca el `<h1>` en la carga directa sin declaración → falla "does not move focus on an initial load…"
  de `shell.test.tsx`.
- **Green (implementación)**: `lib/initialFocus.ts` (`useInitialFocus`, `declaredInitialFocusTarget`,
  mismo patrón que `lib/unsavedChanges.ts`); `RootLayout` consulta la declaración donde hoy enfoca el
  `<h1>` por una entrada y en la primera presentación de la carga.
- **Refactor**: una sola función decide el foco de llegada en `RootLayout`; el título sigue saliendo
  solo del `<h1>`.
- **Checkpoint**: `npm run check` (en `web/`) + `npm run e2e` (`configuration-accessibility.spec.ts`
  y los de 001, verdes sin cambios).

**Checkpoint Fase F2**: `npm run check` y `npm run e2e` en verde (los E2E existentes, incluida la
barra con tres ítems a 320 px) + prueba independiente.

---

### Fase F3 — Historia 1.3: posibles duplicados (P1)

**Objetivo**: mientras se carga o se edita un tercero, el aviso muestra con quién coinciden el
teléfono, el email o el documento, sin frenar el guardado; el Operador ve solo la cantidad de
coincidencias que no puede ver.

**Prueba independiente**: contra el backend (Fase 5): con Juan Pérez cargado, un alta con "011 15
4567-8901" muestra "Posibles duplicados: Juan Pérez · Cliente · Mismo teléfono" arriba de "Guardar";
"Guardar" crea el segundo igual. Como Operador, con un empleado de teléfono "11 2222-3333", cargar ese
teléfono muestra "Además, hay 1 coincidencia con alguien que no ves en tu agenda…", sin nombre.

**T-003-F301 [T] — C-06 Aviso de posibles duplicados en S-21 y S-23** · Historia 1.3; FR-005; P-5;
BR-F11, BR-F12, BR-F17; INV-F7, INV-F10; DD-F9; P-F3; `ui.md` §14.5, §15.1
- **Red** (`PossibleDuplicates.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | Tipear "11 4567-8901" (temporizadores falsos) | ningún `POST` antes de 600 ms desde el último cambio; uno a los 600 ms con `{ phones: ["1145678901"] }`, sin email ni documento |
  | Tipear y salir del campo antes de 600 ms | el `POST` sale enseguida |
  | Cambiar "11 4567-8901" por "11-4567-8901" | ningún `POST` nuevo (misma clave) |
  | "11 45" | ningún `POST` |
  | Email `ana@example.test` / `ana@` | `POST` con el email / ninguno |
  | Respuesta con una coincidencia | la sección "Posibles duplicados" antes de "Guardar", con "Juan Pérez", "Cliente · Mismo teléfono", su teléfono y "Ver ficha"; la región viva anuncia una vez "Encontramos 1 posible duplicado antes del botón Guardar." (la misma respuesta no se vuelve a anunciar) |
  | `matched_on: ['phone','email']` | "Mismo teléfono y mismo email" |
  | Operador con `hidden_match_count: 1` y `matches: []` | solo el texto de BR-F12, sin nombres ni roles; anuncio con "…una coincidencia con alguien que no ves…" |
  | Coincidencia archivada | la marca "Archivado"; sin "Restaurar y abrir" (llega en F5) |
  | "Guardar" con el `POST` de duplicados retenido (`gate()`, liberado en `finally`) | `POST /parties` sale igual y la pantalla navega a la ficha (INV-F7) |
  | "Guardar" con la consulta en `503` | "No pudimos comprobar si ya está en la agenda." + "Reintentar"; "Guardar" funciona |
  | "Ver ficha" con cambios sin guardar | el aviso de salida; "Salir" navega a `/parties/{id}` |
  | S-23: abrir sin tocar nada | ningún `POST` |
  | S-23: agregar "4321-5678" | `POST` con `phones: ["43215678"]` y `exclude_party_id` |
- **Green (implementación)**: `PossibleDuplicatesNotice`, `usePossibleDuplicates`, y en S-21 y S-23
  `duplicateProbe` con `useDebouncedValue(…, 600)` y `flush()` al salir de teléfono, email o
  documento.
- **Refactor**: la comparabilidad vive solo en `duplicateProbe` (el contenedor no la repite); el
  anuncio en una función pura.

**Checkpoint Fase F3**: `npm run check` en verde + prueba independiente.

---

### Fase F4 — Historias 3 y 4: roles y dato de referencia (P1, P2)

**Objetivo**: en la ficha se agregan y se quitan roles según los permisos de cada usuario; el
Administrador carga el dato de referencia del empleado en el alta y en la ficha; el Operador no ve
empleados ni socios, crea y edita proveedores y no puede quitarles el rol.

**Prueba independiente**: contra el backend (Fase 6): el Administrador crea "Carlos Gómez" como
empleado con ARS 25.000,00 por día, lo ve en la ficha, lo cambia a "por mes" y lo borra. El
Operador le suma "Cliente" a un proveedor (sin confirmación) y "Proveedor" a un cliente (con
confirmación); no ve "Quitar" en "Proveedor"; le quita "Cliente" a quien es cliente y proveedor; no ve
a Carlos en la agenda, y `/parties/{id de Carlos}` dice "No encontramos a esta persona o empresa".

**T-003-F401 [T] — C-10 Roles en la ficha: agregar, quitar y la cola por tercero** · Historia 3.2,
3.3, 4.1 a 4.3; FR-002, FR-009; P-1, P-8; BR-F5, BR-F6, BR-F16; INV-F4, INV-F9, INV-F10; DD-F7,
DD-F8, DD-F16, DD-F17; P-F6; `ui.md` §14.3, §15.3
- **Red** (`PartyRoles.test.tsx` y, para la cola, `api.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | Administrador, tercero cliente y proveedor | "Quitar" en los dos; "Agregar rol" con "Empleado" y "Socio" |
  | Operador, el mismo tercero | "Quitar" solo en "Cliente"; sin "Agregar rol" (no le queda ningún rol para dar de alta) |
  | Operador, tercero solo cliente | sin "Quitar" (la indicación para darlo de baja llega con "Archivar", en T-003-F501); "Agregar rol" con "Proveedor" |
  | El Operador suma "Proveedor" | C-12 "¿Sumar a «…» como proveedor?" con "Después, solo un administrador puede quitarle ese rol."; confirmar → `PUT /parties/{id}/roles/supplier` con `{}`; toast "«…» ahora también es proveedor."; el foco va al `<h2>` "Roles" (el botón "Agregar rol" desaparece y el rol nuevo no tiene "Quitar" para él) |
  | El Administrador suma "Proveedor" / "Socio" | sin confirmación; `PUT` con `{}` |
  | El Administrador quita "Proveedor" | C-12 con el texto de BR-F6; `DELETE`; `204` → la ficha sin "Proveedor" y el toast sin esperar el `GET` de fondo (retenido con `gate()`); el foco va a "Agregar rol" (a "Cliente", único rol visible, no se le ofrece "Quitar") |
  | `DELETE` → `409 invalid_state` | toast "No se puede quitar el único rol." / "Para darlo de baja, archivalo."; la ficha se relee; el foco en el botón |
  | `DELETE` → `403` | el toast neutro de `partyRole`; la sesión se relee |
  | Ficha vieja con un solo rol en caché y un `DELETE` de ese rol (forzado en el test) | no escribe la caché; relee; `404` → "No encontramos a esta persona o empresa" |
  | UI: "Quitar" Proveedor con el `DELETE` retenido (`gate()`, liberado en `finally`) | "Quitando…" `aria-disabled` con el foco; "Agregar rol" y el resto de las acciones de escritura `aria-disabled`; al responder, vuelven a estar disponibles (INV-F4, BR-F16) |
  | Cola (`api.test.tsx`, hooks reales con MSW y un `QueryClient` nuevo): `useRemovePartyRole(id).mutate({ role: 'supplier' })` con el `DELETE` retenido, y enseguida `useAssignPartyRole(id).mutate({ role: 'partner', body: {} })` | mientras el `DELETE` está retenido, el handler de MSW **no recibe** el `PUT` (el segundo pedido no sale); al liberar el `DELETE`, recién entonces llega el `PUT`; después de su `200`, `['parties','detail',id]` es la respuesta del `PUT` (sin proveedor, con socio) (INV-F4) |
  | Caché después de cada respuesta, en orden (mismo test, con el `PUT` también retenido) | después del `204` del `DELETE`, y antes de liberar el `PUT`, la ficha en caché ya no tiene proveedor (DD-F8); después del `200` del `PUT`, la caché es exactamente esa respuesta |
  | Mutación de la cola: quitarle el `scope` a `useAssignPartyRole` | la fila de la cola falla (el `PUT` llega mientras el `DELETE` está retenido); se ve fallar y se restaura |
  | Cancelar C-12 | el foco vuelve a "Quitar" (`returnFocusRef`) |
  | Ficha con la sesión del Operador | ningún texto "Empleado" ni "Socio" (INV-F10) |
- **Green (implementación)**: `PartyRoleList`, `useAssignPartyRole`, `useRemovePartyRole` (DD-F8),
  `usePartyWritePending`; los tres usos de `ConfirmDialog` con `returnFocusRef`.
- **Refactor**: el destino del foco al quitar un rol con `focusTargetAfterRemoval` de
  `lib/removalFocus.ts` (002), sin copiarlo.

**T-003-F402 [T] — Dato de referencia del empleado (alta y C-11)** · Historia 3.1, 3.4; FR-008; P-10;
BR-F9; INV-F5 de 002 (dinero); `ui.md` §14.2, §14.3, §16.3
- **Red** (`ReferencePay.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | Alta como Administrador con "Empleado" marcado | aparece "Dato de referencia (opcional)": Importe, Moneda (la base de la empresa marcada) y Período sin elegir |
  | Importe "25.000" y "Por día" | `POST` con `employee_reference_pay: { amount: { amount_cents: 2500000, currency: "ARS" }, period: "day" }` |
  | Importe vacío / desmarcar "Empleado" con importe cargado | `employee_reference_pay: null` / no se envía |
  | Importe "1.5" | 150 centavos (DD-F8 de 002) |
  | Ficha de un empleado con dato | "Dato de referencia: ARS 25.000,00 por día" (`formatMoney`) + "Cambiar dato de referencia" |
  | C-11: pasar a "Por mes" | `PUT /parties/{id}/roles/employee` con `{ reference_pay: { …, period: "month" } }`; el foco vuelve al disparador |
  | C-11: "Borrar dato de referencia" | `PUT` con `{ reference_pay: null }`; la ficha dice "Sin dato de referencia" |
  | "Agregar rol" → "Empleado" (Administrador) | C-11 en modo alta: vacío → `PUT` con `{}`; con datos → `PUT` con `{ reference_pay }` |
  | `422` en `reference_pay.amount.amount_cents` | "El importe es demasiado grande." en Importe |
  | Operador | sin "Empleado" entre los roles del alta; nunca ve el dato |
- **Green (implementación)**: `ReferencePayDialog`, `referencePaySchema`, `toReferencePay` y el
  grupo del dato de referencia en `PartyForm`.
- **Refactor**: un solo componente de campos del dato de referencia para el formulario y el diálogo.

**Checkpoint Fase F4**: `npm run check` en verde + prueba independiente.

---

### Fase F5 — Historia 5: archivar y restaurar (P2)

**Objetivo**: archivar y restaurar desde la ficha según los permisos; ver los archivados en la
agenda; retomar a un archivado desde el aviso de posibles duplicados.

**Prueba independiente**: contra el backend (Fase 7): el Operador archiva a "J. Perez" (solo
cliente) → aviso de archivado con el foco en "Restaurar"; no aparece en la agenda; con "Incluir
archivados" aparece marcado; lo restaura. En un proveedor, el Operador ve "Solo un administrador puede
archivar a un proveedor." Un alta con el teléfono de un archivado → "Restaurar y abrir" → su ficha,
restaurado.

**T-003-F501 [T] — Archivar y restaurar: ficha, agenda y aviso de duplicados** · Historia 5.1 a 5.3,
5.5, 1.3; FR-006; P-7; BR-F7, BR-F8, BR-F13, BR-F15, BR-F21; INV-F4, INV-F9, INV-F10; DD-F12,
DD-F20; P-F4; `ui.md` §14.1, §14.3, §14.5, §15.4
- **Red** (`PartyArchive.test.tsx`, `PartiesPage.test.tsx`, `PossibleDuplicates.test.tsx` y, para la
  cola, `api.test.tsx`):

  | Caso | Esperado |
  |---|---|
  | Operador, ficha de un tercero solo cliente | "Archivar"; tocar → `POST /parties/{id}/archive` sin confirmación; "Archivando…" `aria-disabled` con el foco; `200` → toast "Archivaste a «…». Aparece en la agenda con «Incluir archivados»."; el aviso de archivado con "Restaurar", que recibe el foco |
  | "Restaurar" | `POST …/restore`; toast "Restauraste a «…»."; el foco va a "Archivar" |
  | Operador, ficha de un cliente y proveedor | sin "Archivar"; "Solo un administrador puede archivar a un proveedor." |
  | Operador, archivado con "Proveedor" | el aviso sin "Restaurar", con "Solo un administrador puede restaurar a un proveedor." |
  | Indicación del único rol visible (BR-F6): Administrador con un tercero solo cliente / Operador con un tercero solo cliente / Operador con un tercero solo proveedor | "Para darlo de baja, archivalo." / "Para darlo de baja, archivalo; si no te deja, pedíselo a un administrador." / "Para darlo de baja, pedíselo a un administrador." |
  | **Operador con un cliente con rol oculto** ("Rosa Medina", cliente y empleada: el handler la devuelve solo como cliente y responde `403` al archivarla, como el servidor) | la ficha muestra solo "Cliente", sin "Quitar", con "Para darlo de baja, archivalo; si no te deja, pedíselo a un administrador." y "Archivar" |
  | La misma ficha: "Archivar" → `403` | ningún toast; el botón "Archivar" desaparece y en su lugar el aviso "No podés archivar a esta persona o empresa. Para darlo de baja, pedíselo a un administrador.", con el foco; ningún texto menciona "empleado", "socio" ni "otro rol" (INV-F10); la sesión se relee (manejador global); la caché del tercero no cambia |
  | Salir de esa ficha y volver a entrar | "Archivar" se ofrece de nuevo (el rechazo se recuerda solo mientras la ficha está abierta) |
  | Operador, archivado con rol oculto: "Restaurar" → `403` | el aviso "No podés restaurar a esta persona o empresa. Pedíselo a un administrador." en lugar del botón, con el foco |
  | `404` al archivar | estado "No encontrado" |
  | UI: "Archivar" con el `POST` retenido | "Archivando…" `aria-disabled` con el foco; "Agregar rol", "Editar" y "Quitar" `aria-disabled` hasta la respuesta (INV-F4) |
  | Cola (`api.test.tsx`): `useArchiveParty(id).mutate()` retenido y enseguida `useAssignPartyRole(id).mutate({ role: 'partner', body: {} })` | el `PUT` no llega a MSW mientras el `POST …/archive` está retenido; al liberarlo, sale el `PUT`; la caché tiene primero la respuesta del archivo (`archived: true`) y, después del `200` del `PUT`, esa respuesta (`archived: true` y con el socio) |
  | Cola (`api.test.tsx`): sobre un tercero archivado, `useRestoreParty(id).mutate()` con el `POST …/restore` retenido (`gate()`, liberado en `finally`), y enseguida `useAssignPartyRole(id).mutate({ role: 'partner', body: {} })` | mientras el `POST …/restore` está retenido, el handler de MSW **no recibe** el `PUT`; al liberarlo, recién entonces llega el `PUT` |
  | Caché después de cada respuesta, en orden (mismo test, con el `PUT` también retenido) | después del `200` de restaurar, y antes de liberar el `PUT`, `['parties','detail',id]` es la respuesta de restaurar (`archived: false`, sin el socio); después del `200` del `PUT`, la caché es exactamente esa respuesta (`archived: false` y con el socio). La respuesta de restaurar nunca pisa la del `PUT` |
  | Mutaciones de la cola: quitar el `scope` de `useRestoreParty`; quitar el `scope` de `useArchiveParty` | cada una hace fallar su fila de la cola (el `PUT` llega mientras la escritura anterior está retenida); se ven fallar y se restauran |
  | Ficha archivada | "Editar" y las acciones de roles siguen (BR-F21) |
  | Agenda: "Incluir archivados" | casilla con su etiqueta; URL `?include_archived=1` (`replace`); `GET` con `include_archived=true`; las filas archivadas con "Archivado"; el término se conserva |
  | Sin resultados para "perez" sin archivados | "Buscar también en archivados" marca la casilla y repite la búsqueda |
  | Aviso de duplicados con un archivado que el usuario puede restaurar | "Restaurar y abrir" → C-12 "¿Restaurar a «J. Perez» y descartar lo que cargaste?"; confirmar → `POST …/restore`; `replace` a su ficha sin el aviso de salida; toast "Restauraste a «J. Perez». Revisá sus datos." |
  | Archivado con "Proveedor" en el aviso, como Operador | sin "Restaurar y abrir"; "Ver ficha" sí |
  | "Restaurar y abrir" con `503` | toast; el formulario intacto; el foco vuelve a "Restaurar y abrir", que sigue disponible |
  | **Operador, archivado con rol oculto en el aviso de duplicados**: un alta con el teléfono de "Rosa Medina" archivada (el handler la devuelve solo como cliente, `archived: true`, y responde `403` a restaurarla, como el servidor) | la coincidencia muestra "Cliente", "Archivado", "Restaurar y abrir" y "Ver ficha" |
  | La misma coincidencia: "Restaurar y abrir" → confirmar → `403` | C-12 se cierra; **ningún toast**; no hay navegación; en esa coincidencia, "Restaurar y abrir" se reemplaza por "No podés restaurar a esta persona o empresa. Pedíselo a un administrador.", con el foco; "Ver ficha" sigue; ningún texto menciona "empleado", "socio" ni "otro rol" (INV-F10); el formulario conserva el nombre, el teléfono, el email y lo cargado en "Más datos", y salir sigue pidiendo confirmación; la sesión se relee (manejador global) |
  | Después del `403`, la consulta de duplicados se repite (cambia otro criterio) y vuelve a traer a "Rosa Medina" | sigue el aviso en lugar de "Restaurar y abrir" (§11.1); "Guardar" funciona |
  | "Restaurar y abrir" con `404` | toast "No encontramos a esta persona o empresa."; la consulta de duplicados se repite; el foco va al `<h2>` "Posibles duplicados" o, si la sección desaparece, a "Guardar"; el formulario intacto |
- **Green (implementación)**: `ArchivedPartyNotice` (implementado como `FormAlert` dentro de `PartyPage` y `PartyEditPage`, ver la nota de C-13 en `ui.md`), `useArchiveParty` y `useRestoreParty` en la cola
  del tercero, la casilla "Incluir archivados" en `RoleFilter`, la acción del estado sin resultados y
  `onRestore` en C-06, con el `403` recordado por coincidencia (`restoreDeniedIds`) mientras el
  formulario está abierto.
- **Refactor**: el texto de BR-F7 sale de una función pura sobre `abilities.ts`.

**Checkpoint Fase F5**: `npm run check` en verde + prueba independiente.

---

### Fase F6 — Verificación: end-to-end, accesibilidad, performance y documentación viva

**Objetivo**: la agenda funciona de punta a punta contra el binario; la accesibilidad y los
presupuestos de 003 están verificados y reportados; SC-001 está medido; la documentación queda al
día. No se construye nada nuevo: se cierran huecos.

**Prueba independiente**: los E2E de T-003-F601 y T-003-F602 en verde en el grupo nuevo del CI y los
reportes de T-003-F603 y T-003-F604 adjuntos.

**T-003-F601 [T] — E2E: la agenda de punta a punta (SC-001 estructural)** · SC-001, FR-001 a FR-009,
INV-F1, NFR-F2 (a), NFR-F8
- **Red** (Playwright contra el binario; `parties-agenda.spec.ts`, viewport 412×915):

  | Paso | Esperado |
  |---|---|
  | Registro con "Genérico" y un Operador invitado (flujo de 001) | panel |
  | Operador: "Agenda" → "Nuevo cliente" → "Juan Pérez" y "11 4567-8901" → Enter | 2 toques y 2 campos; **un** `POST /parties` (contado con `page.on('request')`); la ficha con "Llamar" y "WhatsApp" hacia `https://wa.me/5491145678901` |
  | Buscar "perez", "PÉREZ" y "8901" | Juan en los tres; `page.url()` nunca contiene "perez", "PÉREZ" ni "8901" (INV-F1) |
  | Alta con "011 15 4567-8901" | "Posibles duplicados" con Juan; se guarda igual; la ficha sin "WhatsApp" |
  | Operador: "Nuevo proveedor" "Vidriería Norte"; editar su teléfono | guardado; sin "Quitar" en "Proveedor" ni "Archivar" |
  | Administrador: "Carlos Gómez" empleado con ARS 25.000,00 por día; "Ana Ruiz" socia y empleada | fichas con sus datos |
  | Operador: la agenda; un alta con el teléfono de Carlos | sin Carlos ni Ana; "Además, hay 1 coincidencia con alguien que no ves…" sin nombre |
  | Operador: a "Vidriería Norte" le suma "Cliente"; archiva y restaura a un cliente | estados esperados |
  | Administrador: a "Vidriería Norte" le quita "Proveedor" | la ficha queda con "Cliente" |
  | `localStorage` y `sessionStorage` al final | sin nombres, teléfonos, emails ni términos de búsqueda (NFR-F8) |
  | **Consola** (NFR-F8): desde antes del primer `page.goto` y en las dos sesiones (Operador y Administrador), `page.on('console')` guarda el texto de cada mensaje y sus argumentos serializados (`jsonValue()`), y `page.on('pageerror')` cada error no atrapado. En el recorrido se usa además un tercero canario ficticio: nombre "Canario Consola", teléfono "11 5550-0199", email `canario-consola@example.test`, documento de prueba calculado, y la búsqueda "canariobusq" | ningún mensaje ni error contiene, sin distinguir mayúsculas, ninguno de los canarios, ni el teléfono escrito solo con dígitos ("1155500199"). Cubre la consola del **cliente**; los registros del despliegue los cubren D-1 y D-2 del plan (T-003-B902) |
- **Green**: pasa, sin cambios de código de producción (si hace falta uno, va con su test en esta
  rama). **CI**: un grupo nuevo de Playwright, `parties`, después de un `restart`, con
  `parties-agenda.spec.ts` y `parties-accessibility.spec.ts` (2 registros y 4 pedidos de invitación,
  dentro de 5 y 20), con la cuenta en el comentario de `ci.yml` y su código de salida sumado a la
  condición final (S-F8).

**T-003-F602 [T] — E2E de accesibilidad, tamaños y textos largos** · NFR-F06 de 001, NFR-F5,
NFR-F6, `ui.md` §18
- **Red** (`parties-accessibility.spec.ts`):

  | Caso | Esperado |
  |---|---|
  | axe en S-20 (con resultados, vacía y sin resultados), S-21 (con "Más datos" abierto y C-06 visible), S-22 (activa y archivada, con C-11 y C-12 abiertos) y S-23, como Administrador y como Operador | sin violaciones |
  | 320 y 375 px con un tercero de nombre de 120, email de 254 y notas de 2.000 caracteres sin espacios | sin scroll horizontal en la fila, la ficha, C-06, C-12 y el toast |
  | "Llamar", "WhatsApp", "Ver más resultados", filtros, casillas de roles, acciones de las filas de teléfono, "Quitar", "Agregar rol" | ≥ 44×44 px; la casilla ≤ 24 px con su etiqueta ≥ 44 px |
  | Fila de la agenda y fila de teléfono | objetivos vecinos separados ≥ 8 px |
  | Teclado: buscar, Tab hasta la primera fila, Enter; volver con Alt+← | foco en el `<h1>` de la ficha; al volver, el campo con el término |
  | Teclado: quitar un rol; "Ver más resultados" | el foco en el destino de INV-F9 |
  | Teclado, página vacía: 21 clientes sembrados por la API; la primera página muestra 20; desde una segunda sesión (`request` del Administrador) se archivan 2 de esos 20; Tab hasta "Ver más resultados" y Enter | la página siguiente llega vacía; el botón desaparece; el foco queda en el `<h2>` "Resultados" (`document.activeElement` no es `<body>`) |
- **Green**: pasa.

**T-003-F603 — Verificación manual de accesibilidad y medición de SC-001 en un celular real** ·
NFR-F2 (c), S-F4, S-F5, `ui.md` §18; P-F9
- **SC-001** (protocolo de NFR-F2 c): cinco altas en un celular real con la red móvil, con la sesión
  iniciada; empieza con la app abierta en "Inicio" y termina cuando la ficha del cliente nuevo muestra
  su nombre; cada vez, un nombre de dos palabras distinto y un celular con código de área. Se anotan
  los cinco tiempos (cada uno < 30 s), la mediana, el modelo del celular y el navegador.
- **Checklist**: S-20 a S-23 de punta a punta solo con teclado; VoiceOver en iOS y, si hay, TalkBack
  y NVDA: anuncios de la búsqueda (uno por resultado, no por tecla), del aviso de duplicados y de "Ver
  más"; quitar un rol (destino del foco); C-11 y C-12; el teclado que abren el teléfono, el documento
  y el importe (S-F4); "WhatsApp" y "Llamar" abren lo esperado (S-F5); zoom 200 %;
  `prefers-reduced-motion`; en Chrome de Android y Safari de iOS, buscar un término, duplicar la
  pestaña y anotar si la copia conserva la búsqueda, y cerrar y reabrir el navegador con restaurar la
  sesión y anotar lo mismo (S-F9: se anota, no se corrige). Resultado en el reporte de la fase, con cada hallazgo y su corrección (o
  su decisión); lo que no se pueda verificar se dice. No bloquea el resto: la hace el usuario con las
  pruebas manuales al final.

**T-003-F604 — Performance** · NFR-F1 a NFR-F4, DD-F14, RF-3, RF-7
- Tamaño gzip de cada chunk de S-20 a S-23 (`vite build`) ≤ 40 KB.
- NFR-F2 (b): con el binario y un script del reporte (como `render-catalogo.mjs` de 002), viewport
  412×915, CPU 4x y "Fast 4G": del toque en "Nuevo cliente" al campo "Nombre" enfocado, y del toque en
  "Guardar" al `<h1>` de la ficha; 1 calentamiento y 10 corridas, p75 = 8.ª de 10.
- NFR-F3: de la última tecla a los resultados pintados, con 200 terceros sembrados por la API.
- NFR-F4: render de una página de 20 después de la respuesta; con 10 páginas cargadas, el INP de "Ver
  más resultados".
- Reporte y datos en `specs/003-terceros/evidencia/t-003-f604/`, validados con
  `validate-performance-evidence.mjs` (sin trazas con sesión ni correos fuera de `example.test`). Si
  una medición no cumple, se vuelve al arquitecto con los números (como DD-F18 de 002); ningún cambio
  de producción sin una decisión.

**Estado de T-003-F604**: NFR-F1 cumple en S-20 a S-23 (3.617, 2.502, 5.413 y 2.518 B gzip); NFR-F2
cumple con p75 de 146 y 451 ms frente a 1.000 ms; la pintura de resultados de NFR-F3 da 592 ms p75
frente a 1.000 ms. NFR-F4: la primera página da 219 ms frente a 100 ms, riesgo aceptado por DD-F23;
el INP de «Ver más resultados» es 56 ms frente a 200 ms. El INP al tipear de NFR-F3 no tiene una
métrica separada en los artefactos. Reporte y mediciones: [`evidencia/t-003-f604/`](evidencia/t-003-f604/).

**T-003-F605 — Documentación viva** · `ui.md` §27, ADR-033
- `docs/glosario.md`: "Agenda" y "Ficha" ya están (aplicados con la aprobación del 2026-12-05);
  revisar que sigan describiendo lo implementado; estado de la
  implementación en `ui.md` y en esta sección; `docs/diagramas/24-frontend.html` y
  `docs/diagramas/25-navegacion.html` con las pantallas de 003 y su `manifest.json`, según
  `docs/diagramas/README.md`; ADR-033 en el índice con su estado.

**Estado de T-003-F605 (2026-12-09)**: hecho. El glosario incorpora los nombres de pantalla y sus
componentes; `ui.md` y esta sección registran la implementación y dejan T-003-F603 pendiente. Las
dos vistas del atlas, su índice, cobertura, README, manifest y validación reflejan las pantallas,
rutas y componentes de Terceros; el manifest añade el suplemento de fuentes. ADR-033 ya figuraba
como *Accepted* en `docs/adr/README.md`, así que no requirió cambio. `make lint` y el validador con
`--self-check` pasan; el detalle queda en el reporte de la tarea.

**Checkpoint Fase F6**: `npm run check` y los grupos de Playwright del CI en verde (WebKit por
`workflow_dispatch` antes de liberar) + reportes de T-003-F604 adjuntos. T-003-F603 puede quedar
pendiente hasta las pruebas manuales del final, como T-002-F603.

---

### Trazabilidad (frontend)

| Requisito / criterio / decisión | Tareas |
|---|---|
| FR-001 Datos del tercero (P-2, P-3, P-4) | T-003-F101, T-003-F201, T-003-F203, T-003-F204 |
| FR-002 Roles (P-8) | T-003-F401 |
| FR-004 Búsqueda incremental (P-6) | T-003-F202, T-003-F601 |
| FR-005 Posibles duplicados (P-5) | T-003-F201 (`duplicateProbe`), T-003-F301, T-003-F501 (restaurar) |
| FR-006 Archivar y restaurar (P-7) | T-003-F501 |
| FR-007 WhatsApp y llamada (P-3) | T-003-F101 (`telHref`, `whatsAppHref`), T-003-F202, T-003-F203 |
| FR-008 Dato de referencia del empleado (P-10) | T-003-F402 |
| FR-009 Permisos por rol del tercero (P-1) | T-003-F101 (`abilities.ts`), T-003-F202, T-003-F401, T-003-F501, T-003-F601 |
| Historia 1 (1, 2, 4, 5) / (3) | T-003-F201 a T-003-F204 / T-003-F301 |
| Historia 2 (1, 5, 6) / (2, 3, 4) | T-003-F203 / specs 004 y 007 (P-9: sin secciones) |
| Historia 3 (1 a 4) | T-003-F203, T-003-F401, T-003-F402 |
| Historia 4 (1 a 3) | T-003-F401 |
| Historia 5 (1 a 3, 5) | T-003-F501 |
| SC-001 | T-003-F203 (estructura), T-003-F601 (E2E), T-003-F604 (tiempo del sistema), T-003-F603 (celular real) |
| INV-F1 / ADR-033 | T-003-F102, T-003-F202, T-003-F601 |
| INV-F2 / DD-F6 | T-003-F101 |
| INV-F3 (terminología) | T-003-F202 (variante "Comitente"), `terminologyLiterals.test.ts` de 002 |
| INV-F4 / DD-F7 | T-003-F204, T-003-F401, T-003-F501 |
| INV-F5 | T-003-F201, T-003-F204 |
| INV-F6 / DD-F15 | T-003-F201, T-003-F203 |
| INV-F7 / DD-F9 | T-003-F301 |
| INV-F8 | T-003-F202 |
| INV-F9 | T-003-F202, T-003-F203, T-003-F401, T-003-F501, T-003-F602 |
| INV-F10 | T-003-F101, T-003-F301, T-003-F401, T-003-F501 |
| INV-F11 / DD-F5 | T-003-F202 |
| INV-F12 | T-003-F101 |
| INV-F13 / DD-F21 | T-003-F205, T-003-F203 |
| INV-F14 / DD-F22 | T-003-F203, T-003-F204 (S-20 cumple desde T-003-F202; cobertura sumada en T-003-F203) |
| DD-F8 (quitar un rol sin cuerpo) | T-003-F401 |
| DD-F14 (precarga de S-21) | T-003-F203, T-003-F604 |
| NFR-F1 a NFR-F4 | T-003-F604 |
| NFR-F5, NFR-F6 | T-003-F602 |
| NFR-F7 | T-003-F101, T-003-F201 |
| NFR-F8 | T-003-F102, T-003-F601 |
| S-F1 / S-F2 / S-F3 / S-F4, S-F5 y S-F9 / S-F6 / S-F8 | T-003-F202 / T-003-F102 / T-003-F101 / T-003-F603 / T-003-F202 / T-003-F601 |
