# Modelo de datos: Terceros

**Spec**: [`spec.md`](spec.md) · **Plan**: [`plan.md`](plan.md) · **ADR**: ADR-005, ADR-008, ADR-029, ADR-031, ADR-032
**Estado**: Aprobado (2026-12-04), junto con la spec y el plan.
**Revisión 2026-12-04 (PR #91, revisión 1 de Codex; decisiones del usuario)**: `party_phones` guarda la
**forma exacta** del número (`normalized_number`) y la unicidad dentro de un tercero es sobre ella; la
`match_key` (últimos 8 dígitos, o el número completo si tiene 6 o 7) queda solo para el aviso de
duplicados; `parties.email_search` hace que el email se busque sin acentos. La revisión 2 y la
variante de P-1 no cambian el esquema (los permisos no son RLS, §3.1).

DDL **conceptual**: define tablas, tipos, constraints, índices, políticas y privilegios. No es una
migración ejecutable: la migración goose la escribe quien implementa (T-003-B102), respetando esto.

Rigen las convenciones de [`data-model.md` de 001](../001-empresas-usuarios/data-model.md) (esquema
`app`, UUIDv7 con `DEFAULT uuidv7()`, `timestamptz` en UTC, textos con `CHECK (char_length(…))`,
enumerados como `text` + `CHECK`, sin triggers) y su **checklist para una tabla de empresa nueva**
(§6), que las tres tablas cumplen, con una excepción declarada (`party_phones` admite `DELETE`, §3.2).
Las de [`data-model.md` de 002](../002-configuracion/data-model.md) para dinero (ADR-029) y textos
(largo medido en runas sobre lo recibido; guardado sin espacios en los extremos; `NUL` rechazado; un
opcional vacío se guarda `NULL`, nunca `''`) también valen. Además:

- **Sin borrado físico de terceros ni de roles** (ADR-031, INV-3): un tercero se archiva
  (`archived_at`); un rol se quita (`removed_at`) y se reactiva en la misma fila.
- **Columnas derivadas**: `parties.search_name` y `parties.email_search` las escribe el servicio con
  `textsearch.Fold` (ADR-032); `party_phones.normalized_number` la escribe el servicio (forma exacta,
  DD-7); `parties.document_key` y `party_phones.match_key` son **columnas generadas** por la base
  (expresiones SQL inmutables, sin funciones propias).
- 🔒 = dato personal (§7).

---

## 1. Diagrama ER

```mermaid
erDiagram
    tenants ||--o{ parties : "agenda"
    parties ||--|{ party_roles : "cumple"
    parties ||--o{ party_phones : "teléfonos"

    parties {
        uuid id PK
        uuid tenant_id FK
        text name "1..120"
        text search_name "Fold(name), lo escribe el servicio"
        text kind "person | company"
        text tax_id "nullable, 7, 8 u 11 dígitos"
        text document_key "generada, 8 dígitos"
        text email "nullable, minúsculas, <= 254"
        text email_search "nullable, Fold(email)"
        text address "nullable, <= 300"
        text notes "nullable, <= 2000"
        timestamptz archived_at "nullable"
        timestamptz created_at
        timestamptz updated_at
    }
    party_roles {
        uuid id PK
        uuid tenant_id FK
        uuid party_id FK "inmutable"
        text role "customer | supplier | employee | partner, inmutable"
        timestamptz removed_at "nullable"
        bigint reference_pay_cents "nullable, solo employee"
        text reference_pay_currency "nullable, ARS | USD"
        text reference_pay_period "nullable, hour | day | week | fortnight | month"
        timestamptz created_at
        timestamptz updated_at
    }
    party_phones {
        uuid id PK
        uuid tenant_id FK
        uuid party_id FK
        int position "1..5, 1 = principal"
        text number "como se escribió, <= 30"
        text label "nullable, <= 30"
        text normalized_number "forma exacta, único por tercero"
        text match_key "generada, últimos 8 dígitos o todos"
        timestamptz created_at
    }
```

Relaciones **previstas** de las specs siguientes (no se crean en 003; ADR-031 §3):

| Desde (spec) | Hacia | FK |
|---|---|---|
| Cuenta corriente (007) | `party_roles` | `(tenant_id, party_id, role) → party_roles(tenant_id, party_id, role)` |
| Proyecto, cliente (004) | `party_roles` | `(tenant_id, customer_party_id, customer_role) → party_roles(…)` con `customer_role = 'customer'` fijo por `CHECK`, o `(tenant_id, party_id) → parties` más la verificación del rol bajo lock (lo decide 004) |
| Movimiento de caja, tercero opcional (006) | `parties` | `(tenant_id, party_id) → parties(tenant_id, id)`, nullable |
| Cheque: cliente de origen, proveedor endosatario (010) | `party_roles` | como 007 |

---

## 2. Tablas

### 2.1 `app.parties` — Tercero (`Party`)

| Columna | Tipo | Null | Constraint / default | Notas |
|---|---|:---:|---|---|
| `id` | `uuid` | no | PK, default `uuidv7()` | Identificador público, no secuencial (ADR-008) |
| `tenant_id` | `uuid` | no | FK → `tenants(id)` | |
| `name` | `text` | no | `char_length BETWEEN 1 AND 120` | 🔒 Nombre o razón social |
| `search_name` | `text` | no | `char_length BETWEEN 1 AND 480` | `textsearch.Fold(name)`; lo escribe el servicio en la misma sentencia que `name` (INV-5). El tope holgado cubre letras que al pasar a minúscula ocupan más de una runa |
| `kind` | `text` | no | `IN ('person','company')` | Tipo de tercero |
| `tax_id` | `text` | sí | `parties_tax_id_chk`: `tax_id ~ '^([0-9]{7,8}\|[0-9]{11})$'` | 🔒 Solo números: DNI (7 u 8) o CUIT/CUIL (11). El dígito verificador **no** se verifica (P-4) |
| `document_key` | `text` | sí | **generada**: `GENERATED ALWAYS AS (CASE WHEN tax_id IS NULL THEN NULL WHEN char_length(tax_id) = 11 THEN substr(tax_id, 3, 8) ELSE lpad(tax_id, 8, '0') END) STORED` | Clave de duplicados por documento (P-5): el DNI contenido en un CUIT/CUIL coincide con el DNI solo |
| `email` | `text` | sí | `char_length BETWEEN 3 AND 254` | 🔒 En minúsculas y sin espacios en los extremos (lo normaliza el servicio, como el email de usuario en 001), con sus acentos si los tiene. Es lo que se muestra y la clave del aviso de duplicados (igualdad exacta) |
| `email_search` | `text` | sí | `char_length BETWEEN 3 AND 1016`; `parties_email_search_pair_chk`: `(email IS NULL) = (email_search IS NULL)` | 🔒 `textsearch.Fold(email)`: el email sin acentos ("joão@example.test" → "joao@example.test"), solo para la búsqueda (P-6). Lo escribe el servicio en la misma sentencia que `email` (INV-5). Nunca se muestra |
| `address` | `text` | sí | `char_length BETWEEN 1 AND 300` | 🔒 Texto libre |
| `notes` | `text` | sí | `char_length BETWEEN 1 AND 2000` | 🔒 posible (texto libre del usuario) |
| `archived_at` | `timestamptz` | sí | | Archivado: fuera de listas y selectores por defecto (P-7) |
| `created_at` | `timestamptz` | no | default `now()` | |
| `updated_at` | `timestamptz` | no | default `now()` | Lo escribe la query con el reloj inyectable. Asignar o quitar un rol **no lo mueve** (decisión del usuario, 2026-12-08): ese cambio queda en `party_roles.updated_at`. Archivar o restaurar, con un cambio real, **sí** lo mueve (decisión del usuario, 2026-12-08); un no-op no (INV-10) |

Constraints e índices:

- `parties_tenant_id_id_key`: `UNIQUE (tenant_id, id)` — destino de las FK compuestas de
  `party_roles`, `party_phones` y de 006.
- `parties_search_name_idx`: `(tenant_id, search_name, id)` — orden alfabético de la lista y
  recorrido acotado por empresa de la búsqueda (ADR-032).
- `parties_email_idx`: `(tenant_id, email) WHERE email IS NOT NULL` — duplicados por email.
- `parties_document_key_idx`: `(tenant_id, document_key) WHERE document_key IS NOT NULL` —
  duplicados por documento.
- **Sin** índices únicos de email ni de documento: un duplicado es un aviso, no un error (P-5).

**Reglas que la base no sostiene** (las sostiene el servicio bajo `LockParty`): al menos un rol
activo (INV-1); al menos un teléfono o un email (INV-2), porque cruzan tablas.

**Locks**: `LockParty` (`FOR NO KEY UPDATE`), primera sentencia de toda escritura sobre un tercero
existente (editar, archivar, restaurar, asignar o quitar un rol). Es destino de FK: nunca
`FOR UPDATE` (DD-40 de 001, INV-7).

### 2.2 `app.party_roles` — Rol de tercero (`PartyRole`)

| Columna | Tipo | Null | Constraint / default | Notas |
|---|---|:---:|---|---|
| `id` | `uuid` | no | PK, default `uuidv7()` | |
| `tenant_id` | `uuid` | no | FK → `tenants(id)` | |
| `party_id` | `uuid` | no | FK `(tenant_id, party_id)` → `parties(tenant_id, id)` | **Inmutable** (sin privilegio `UPDATE`) |
| `role` | `text` | no | `IN ('customer','supplier','employee','partner')` | **Inmutable** |
| `removed_at` | `timestamptz` | sí | | `NULL` = rol activo. Quitar pone la fecha; volver a asignar la limpia (misma fila, ADR-031) |
| `reference_pay_cents` | `bigint` | sí | `BETWEEN 0 AND 9007199254740991` | Dato de referencia del empleado (FR-008, P-10), en centavos (ADR-029) |
| `reference_pay_currency` | `text` | sí | `IN ('ARS','USD')` | |
| `reference_pay_period` | `text` | sí | `IN ('hour','day','week','fortnight','month')` | Por hora, día, semana, quincena o mes |
| `created_at` | `timestamptz` | no | default `now()` | |
| `updated_at` | `timestamptz` | no | default `now()` | Lo mueven asignar, reactivar, quitar y cambiar el dato de referencia de este rol; no mueve `parties.updated_at` (decisión del usuario, 2026-12-08) |

Constraints e índices:

- `party_roles_tenant_id_id_key`: `UNIQUE (tenant_id, id)`.
- `party_roles_party_role_key`: `UNIQUE (tenant_id, party_id, role)` — una fila por tercero y rol;
  destino de las FK de 007 y 010 (ADR-031 §3).
- `party_roles_reference_pay_complete_chk`: los tres `reference_pay_*` son todos `NULL` o todos no
  `NULL` (INV-8).
- `party_roles_reference_pay_employee_chk`: `reference_pay_cents IS NULL OR role = 'employee'`.
- `party_roles_active_role_idx`: `(tenant_id, role, party_id) WHERE removed_at IS NULL` — filtro
  por rol de la lista ("clientes", "proveedores") y visibilidad del Operador.

El dato de referencia **se conserva** al quitar el rol de empleado y vuelve con él al reasignarlo.

**Locks**: `LockPartyRole` (`FOR NO KEY UPDATE`), después de `LockParty`, al quitar un rol y al
cambiar sus datos. Es el lock que 007 tiene que tomar antes de mover el saldo de una cuenta de ese
rol (ADR-031 §4, INV-7, INV-14).

### 2.3 `app.party_phones` — Teléfono de tercero (`PartyPhone`)

| Columna | Tipo | Null | Constraint / default | Notas |
|---|---|:---:|---|---|
| `id` | `uuid` | no | PK, default `uuidv7()` | No es destino de FK |
| `tenant_id` | `uuid` | no | FK → `tenants(id)` | |
| `party_id` | `uuid` | no | FK `(tenant_id, party_id)` → `parties(tenant_id, id)` | |
| `position` | `integer` | no | `BETWEEN 1 AND 5` | Orden; 1 = principal (P-3) |
| `number` | `text` | no | `char_length BETWEEN 1 AND 30` | 🔒 Como lo escribió el usuario, sin espacios en los extremos. Se usa para mostrar y para "Llamar" |
| `label` | `text` | sí | `char_length BETWEEN 1 AND 30` | Etiqueta libre ("Celular") |
| `normalized_number` | `text` | no | `party_phones_normalized_number_chk`: `normalized_number ~ '^\+?[0-9]{6,15}$'` | 🔒 **Forma exacta** del número (DD-7): `+` si `number` (sin espacios en los extremos) empieza con `+`, seguido de **todos** los dígitos de `number`, en orden, sin ningún otro carácter. No quita ceros, "15" ni prefijos de país: "011 4567-8901" → `01145678901`, "11 4567-8901" → `1145678901`, "+54 9 11 4567-8901" → `+5491145678901` |
| `match_key` | `text` | no | **generada**: `GENERATED ALWAYS AS (right(replace(normalized_number, '+', ''), 8)) STORED` | **Clave de aviso** de duplicados (P-5): los últimos 8 dígitos; si el número tiene 6 o 7 dígitos, `right` devuelve el número completo |
| `created_at` | `timestamptz` | no | default `now()` | |

Constraints e índices:

- `party_phones_position_key`: `UNIQUE (tenant_id, party_id, position)`.
- `party_phones_normalized_number_key`: `UNIQUE (tenant_id, party_id, normalized_number)` — el
  mismo número (misma forma exacta) no se repite dentro de un tercero. **No** impide dos números
  distintos que terminan en los mismos 8 dígitos ("+1 212 555 0199" y "+44 20 2555 0199"), ni dos
  formas del mismo número ("11 4567-8901" y "011 4567-8901", un caso raro e inofensivo). El
  servicio lo valida antes (`422`); el índice es la red.
- `party_phones_match_key_idx`: `(tenant_id, match_key)` — **no único**; solo para el aviso de
  duplicados entre terceros.

**Escritura**: los teléfonos de un tercero se **reemplazan completos** cuando el `PATCH` trae
`phones` y la lista cambió: `DELETE` de los del tercero y un `INSERT … SELECT FROM ROWS FROM
(unnest(…), …)` por conjuntos, dentro de la transacción y bajo `LockParty` (DD-7). No hay `UPDATE`.

El enlace de WhatsApp **no se guarda**: lo deriva el servicio de `normalized_number` al leer (DD-7),
así un cambio de regla no exige migrar datos.

---

## 3. Seguridad a nivel de base

### 3.1 Políticas

Las tres tablas: `ENABLE` + `FORCE ROW LEVEL SECURITY` y la política estándar `tenant_isolation`
(`FOR ALL TO PUBLIC`, `USING` y `WITH CHECK` `tenant_id = (SELECT app.current_tenant_id())`). Ninguna
política adicional: ningún rol de sistema las lee. La visibilidad y los permisos **por rol del
usuario** (Operador) no son RLS: el rol de PostgreSQL es por empresa, no por usuario (ADR-005); los
aplica el servicio (DD-5, INV-6).

### 3.2 Privilegios

`SELECT, INSERT` para `crm_tenant` llegan por los privilegios por defecto (migración `00001`).

| Tabla | `UPDATE` de `crm_tenant` (columnas) | `DELETE` | Roles de sistema |
|---|---|:---:|---|
| `parties` | `name`, `search_name`, `kind`, `tax_id`, `email`, `email_search`, `address`, `notes`, `archived_at`, `updated_at` | — | ninguno |
| `party_roles` | `removed_at`, `reference_pay_cents`, `reference_pay_currency`, `reference_pay_period`, `updated_at` | — | ninguno |
| `party_phones` | ninguna | **sí** | ninguno |

Notas:

- Las columnas generadas (`document_key`, `match_key`) no admiten `UPDATE` por definición.
- `id`, `tenant_id`, `created_at`, y `party_roles.party_id` y `party_roles.role` (claves de FK
  futuras) no se pueden actualizar (INV-4).
- **Excepción declarada al checklist**: `party_phones` es la primera tabla de empresa con `DELETE` y
  la segunda sin `UPDATE` (después de `audit_log`). Es contacto reemplazable, no historia: no es
  destino de FK ni dato financiero. El barrido T-B110 de 001 pasa a declarar
  `tablesWithCompanyDelete = [party_phones]` y `tablesWithoutCompanyUpdate = [audit_log,
  party_phones]` (T-003-B102).
- `FOR NO KEY UPDATE` exige `UPDATE` sobre alguna columna: `parties` y `party_roles` lo tienen;
  `party_phones` nunca se bloquea.
- El test T-B109 de 001 (privilegios de los roles de sistema) no cambia.

---

## 4. Consultas principales

Todas con `tenant_id = $1` explícito además de la RLS (INV-04 de 001). Nombres en
`internal/party/store/*.sql`.

| Query | Qué hace | Índice |
|---|---|---|
| `ListParties` | Lista y búsqueda (ADR-032): filtro de roles visibles (`EXISTS` sobre `party_roles` activos con `role = ANY($roles)`), `archived_at IS NULL` salvo `include_archived`, y si hay término: `search_name LIKE $pattern ESCAPE '\'` o `email_search LIKE $pattern ESCAPE '\'` o, con dígitos, `tax_id LIKE $digits_pattern` o `EXISTS` en `party_phones.normalized_number LIKE $digits_pattern` (el `+` inicial no interfiere: el patrón solo tiene dígitos). Orden: `(search_name LIKE $prefix_pattern) DESC, search_name, id`. `LIMIT $limit + 1 OFFSET $offset` | `parties_search_name_idx`, `party_roles_party_role_key` |
| `GetParty`, `ListPartyRoles`, `ListPartyPhones` | Ficha | PK, `party_roles_party_role_key`, `party_phones_position_key` |
| `ListRolesForParties` | Roles activos de una página de la lista (`party_id = ANY($ids)`), para no hacer una consulta por fila | `party_roles_party_role_key` |
| `PrimaryPhonesForParties` | Teléfono de posición 1 de una página | `party_phones_position_key` |
| `FindPartiesByPhoneKeys` (`match_key = ANY($keys)`), `FindPartiesByEmail` (`email = $email`), `FindPartiesByDocumentKey` | Posibles duplicados (P-5), con `id <> $exclude` opcional; incluyen archivados | `party_phones_match_key_idx`, `parties_email_idx`, `parties_document_key_idx` |
| `LockParty`, `LockPartyRole` | `FOR NO KEY UPDATE` | PK / `party_roles_party_role_key` |
| `InsertParty`, `UpdatePartyFields`, `SetPartyArchived` | Escrituras de `parties` (con `search_name` en la misma sentencia que `name`, y `email_search` en la misma que `email`) | — |
| `InsertPartyRoles` (por conjuntos), `ActivatePartyRole` (`INSERT … ON CONFLICT (tenant_id, party_id, role) DO UPDATE SET removed_at = NULL …`), `RemovePartyRole`, `SetPartyRoleReferencePay` | Escrituras de roles | `party_roles_party_role_key` |
| `DeletePartyPhones`, `InsertPartyPhones` (por conjuntos) | Reemplazo de teléfonos | `party_phones_position_key` |

`ActivatePartyRole` con `ON CONFLICT … DO UPDATE` toma el lock de la fila existente; corre después de
`LockParty`, así que no compite con otra escritura del mismo tercero.

---

## 5. Mapeo a Go

| Tabla | Tipo de dominio | Paquete | Notas de sqlc |
|---|---|---|---|
| `parties` | `party.Party`, `party.Summary` | `internal/party` | `uuid` → `github.com/google/uuid.UUID` (override de 001); nullables → `pgtype.Text` |
| `party_roles` | `party.RoleAssignment` | `internal/party` | `reference_pay_cents` → `pgtype.Int8` |
| `party_phones` | `party.Phone` | `internal/party` | — |

Como en 002, los enumerados no usan *overrides* hacia tipos de `party` (evita el ciclo
`party/store` ↔ `party`): el servicio convierte y valida al leer. Los structs de `store` no salen
del módulo. **Supuesto S-4** (plan): sqlc lee las columnas generadas de la migración y no las incluye
en los parámetros de `INSERT`.

---

## 6. Auditoría (catálogo de acciones de 003)

Mismas reglas que `data-model.md` §2.6 de 001: `data` lleva **exactamente** estas claves (lo
verifica el test de cada operación) y solo valores que arma el servidor. **Nunca** nombres,
documentos, teléfonos, emails, direcciones, notas ni importes del dato de referencia (INV-9: son datos
personales o texto libre). `target_type` = `party`, `target_id` = id del tercero.

| `action` | Actor | `data` |
|---|---|---|
| `party.created` | usuario | `{kind, roles}`: `roles` es la lista de roles asignados, en el orden `customer`, `supplier`, `employee`, `partner` |
| `party.updated` | usuario | `{fields}`: los que cambiaron, en el orden `name`, `kind`, `tax_id`, `phones`, `email`, `address`, `notes` |
| `party.role_assigned` | usuario | `{role}`: rol nuevo o reactivado |
| `party.role_updated` | admin | `{role, fields}`: datos de un rol activo que cambiaron (en 003, solo `["reference_pay"]` del empleado) |
| `party.role_removed` | usuario | `{role}` |
| `party.archived` | usuario | `{}` |
| `party.restored` | usuario | `{}` |

Sin cambios reales no hay fila (INV-10). Asignar un rol que ya está activo sin cambiar sus datos no
audita; reactivarlo con datos nuevos deja solo `party.role_assigned`. La consulta de posibles
duplicados no escribe ni audita: es una consulta (DD-21).

---

## 7. Datos personales y sensibles

| Dato | Dónde | Clasificación | Tratamiento |
|---|---|---|---|
| Nombre, documento (DNI/CUIT/CUIL), teléfonos, email, dirección | `parties`, `party_phones` | Personal si el tercero es una persona humana; comercial si es empresa | Aislado por empresa (RLS); `Cache-Control: no-store` en toda la API (DD-28 de 001); **nunca** en logs ni en `audit_log.data` (INV-9, INV-13). Los criterios de duplicados viajan en el cuerpo de un `POST` (DD-21), con el requisito de despliegue D-2 (ningún componente registra ese cuerpo); el término de búsqueda `q` viaja en la URL, con el requisito D-1 (ningún componente registra el *query string*) (plan §12.3) |
| Notas | `parties.notes` | Texto libre: puede contener datos personales | Igual que arriba; se muestra a usuarios de la empresa según la visibilidad del rol (DD-5) |
| Dato de referencia del empleado | `party_roles.reference_pay_*` | Laboral, sensible | Solo lo recibe quien puede dar de alta el rol de empleado (Administrador, INV-6) |
| `search_name`, `email_search`, `normalized_number`, `match_key`, `document_key` | derivados | Igual que su origen | Nunca salen en la API ni en logs |

**Retención**: indefinida mientras exista la empresa; archivar no borra (ADR-031 §6). La supresión a
pedido del titular (Ley 25.326) queda fuera del MVP (P-7); necesitaría anonimización con un ADR.

---

## 8. Migraciones de 003

| # | Archivo goose | Contenido | Tarea |
|---|---|---|---|
| 11 | `00011_parties.sql` | Las tres tablas (§2), RLS y privilegios (§3); `Down` las borra | T-003-B102 |

Sin *backfill*: no hay terceros previos. Sin cambios en tablas de 001 ni de 002 (el permiso nuevo
`suppliers.manage_contact` es código y contrato, no esquema: plan §8.2).
