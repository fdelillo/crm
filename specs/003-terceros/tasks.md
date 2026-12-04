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
  | | `"+54 9 11 4567-8901"`, `"(11) 4567.8901"`, `"11/4567-8901"` | forma exacta `"+5491145678901"`, `"1145678901"`, `"1145678901"` |
  | | `"123456"`, `"+123 456"`, `"45-67890"` (6 y 7 dígitos) | `"123456"`, `"+123456"`, `"4567890"` |
  | | `""`, `"   "` | `required` |
  | | `"12345"` (5 dígitos), `"1234567890123456"` (16) | `invalid_format` |
  | | `"11-4567-89O1"` (letra O), `"11 4567 8901 int 5"`, `"++54 11 4567"`, `"54+11 4567"` | `invalid_format` |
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
  | **Concurrencia (ADR-031 §4)**: una transacción del test que simula a 007 toma el lock de la fila del rol `supplier`; `RemoveRole supplier` en paralelo | `RemoveRole` espera (1 backend bloqueado en `pg_blocking_pids`) y termina después del `ROLLBACK` del test. Mutación: `RemoveRole` sin `LockPartyRole` no espera → falla |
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
  | Operador: `POST /parties` "J. Perez" con el mismo teléfono escrito así | `201` (el duplicado no bloquea) |
  | Operador: `POST /parties` "Vidriería Norte" con `roles: ["supplier"]`; `PATCH` de su teléfono (P-1) | `201`; `200` |
  | Admin: crea "Carlos Gómez" (`employee`, 2.500.000 ARS por día) y "Ana Ruiz" (`partner` y `employee`) | `201` cada uno |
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

*Reservado para el `frontend-architect`*, que escribe esta sección y `ui.md` de 003 ahora que la spec
y el plan están aprobados. Insumos: la tabla "Coordinación con la sección Frontend" de arriba (incluido
el permiso `suppliers.manage_contact`, cuyos tipos ya regenera la rama de T-003-B205), el contrato
`contracts/openapi.yaml`, ADR-015 a ADR-023, ADR-027 y ADR-030, y la medición de SC-001 (cargar un
cliente desde el celular en menos de 30 segundos), que corresponde a esta sección.
