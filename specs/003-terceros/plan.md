# Plan técnico (backend): Terceros

**Spec**: [`spec.md`](spec.md) (Aprobada 2026-12-04) · **Fecha**: 2026-12-04 · **Autor**: `backend-architect`
**Estado**: **Aprobado (2026-12-04).** El usuario aprobó P-2 a P-12 con las opciones recomendadas y
P-1 con una variante propia: el Operador, además de gestionar clientes, **da de alta proveedores,
edita sus datos de contacto y suma el rol de proveedor** a un tercero que ve, pero **no quita el rol
de proveedor ni archiva o restaura** un tercero que lo tenga (§14.2). Para eso la matriz de permisos
de 001 suma un permiso, `suppliers.manage_contact` (DD-5, §8.2, T-003-B204/B205). ADR-031 y ADR-032
quedan *Accepted*.
**Revisión 1 (PR #91, Codex; decisiones del usuario, 2026-12-04)**: los teléfonos de 6 o 7 dígitos se
comparan completos en el aviso (DD-9); la unicidad de un teléfono es sobre su forma exacta
(`normalized_number`) y la clave de los últimos 8 dígitos queda solo para el aviso (DD-7, INV-12);
`whatsapp_number` es `null` con menos de 8 dígitos (DD-7); el email se busca sin acentos con
`email_search` (DD-6, INV-5); los duplicados se consultan con `POST` y la búsqueda `q` queda en `GET`
con el requisito de despliegue D-1 (DD-21, §12.3).
**Revisión 2 (PR #91, Codex; decisión del usuario, 2026-12-04)**: requisito de despliegue separado
**D-2** para los cuerpos de `POST /parties/possible-duplicates` (canario de cuerpo que no aparece en
ningún registro), en §12 y en T-003-B902.

**Estado de la implementación (2026-12-08)**: el backend de 003 está implementado (fases 1 a 9). Las 9
operaciones del contrato están registradas y la lista `pendingOperations` del test de rutas se eliminó
(T-003-B901, como 002 en T-002-B801). El escenario de SC-001 por la API es
`TestPartyAgendaThroughTheAPI` (`internal/app/party_agenda_scenario_integration_test.go`). Los requisitos de
despliegue D-1 y D-2 tienen su procedimiento y su registro de verificaciones en
[`docs/operacion-despliegue.md`](../../docs/operacion-despliegue.md): el servidor de la aplicación está
verificado (2026-12-08, entorno local de pruebas, cero apariciones); proxy, CDN, *tracing* o APM y registros
del proveedor siguen pendientes porque no existen todavía (§12.3). El frontend sigue su propia sección de
`tasks.md`.

Artefactos de esta spec:

| Archivo | Contenido |
|---|---|
| `plan.md` (este) | Contexto técnico, Constitution Check, arquitectura, invariantes, decisiones `DD-n`, errores, seguridad, paquetes, operación |
| [`research.md`](research.md) | Alternativas evaluadas por decisión |
| [`data-model.md`](data-model.md) | Tablas, DDL conceptual, índices de búsqueda y duplicados, RLS, privilegios, ER, auditoría, datos personales |
| [`contracts/openapi.yaml`](contracts/openapi.yaml) | Contrato HTTP **canónico** de 003 (OpenAPI 3.1, `$ref` a los componentes compartidos de 001) |
| [`tasks.md`](tasks.md) | Plan TDD: sección Backend (este arquitecto) y lugar de la sección Frontend (`frontend-architect`) |
| [`ui.md`](ui.md) | Diseño del frontend (`frontend-architect`; aprobado el 2026-12-05), con [ADR-033](../../docs/adr/033-datos-personales-fuera-de-la-url-de-la-spa.md) (*Accepted*) |
| [`docs/adr/031`](../../docs/adr/031-terceros-roles-como-filas-sin-borrado-fisico.md) | Agenda única con roles como filas, retiro lógico y contrato con las cuentas corrientes (*Accepted*) |
| [`docs/adr/032`](../../docs/adr/032-busqueda-incremental-normalizada.md) | Búsqueda incremental: normalización en Go, columna de búsqueda por campo, contenido acotado por empresa, requisitos de despliegue para URL y cuerpos (*Accepted*) |

Convención de identificadores (como DD-17 de 002): en este plan `DD-n`, `INV-n`, `S-n`, `R-n`, `D-n`
y `P-n` son de **003**. Las de 001 y 002 se citan con su spec ("DD-40 de 001", "INV-8 de 002"). En el
código, los comentarios citan `003/DD-5`, `003/INV-6` y las tareas `T-003-Bnnn`.

---

## 1. Contexto técnico

**Brownfield.** 001 y 002 están completas en backend (`main` en `2076459`); el frontend de 002 está en
curso. 003 agrega un módulo de dominio nuevo, `party`, que ADR-001 ya anticipa, y un paquete técnico
chico, `platform/textsearch` (ADR-032). No toca tablas de 001 ni de 002; **sí toca la matriz de
permisos de 001** (un permiso nuevo, aditivo: §8.2).

**Validación del stack**: detecté Go 1.27 (`toolchain go1.27.4`), chi v5.3.2, sqlc + pgx v5.11, goose
embebido, PostgreSQL 18 con un rol por empresa y RLS forzada, tests con `testing` nativo (sin
testify), `make check` como checkpoint y `make check-all` con el frontend. Diseño sobre eso. **003 no
agrega dependencias** (ni de Go ni extensiones de PostgreSQL).

| Aspecto | Decisión en 003 | Fuente |
|---|---|---|
| Módulo nuevo | `internal/party` (nombre de ADR-001) | DD-1 |
| Paquete técnico nuevo | `internal/platform/textsearch` (`Fold`, `EscapeLike`, `Digits`) | DD-6, ADR-032 |
| Persistencia | 3 tablas de empresa en `app`, migración `00011` | `data-model.md` |
| Modelo | Agenda única; roles como filas con retiro lógico; teléfonos en tabla propia con forma exacta única | DD-2, DD-4, DD-7, ADR-031 |
| Aislamiento | Checklist de `data-model.md` §6 de 001, con una excepción declarada (`party_phones` con `DELETE`) | ADR-005, §5.1 |
| Permisos | Matriz estática de 001 con **un permiso nuevo**, `suppliers.manage_contact` (Administrador y Operador); tres niveles por rol del tercero: ver, dar de alta/editar, retirar | DD-5, ADR-013, §8.2 |
| Dinero | Dato de referencia del empleado como `Money` + período | DD-11, ADR-029 |
| Contrato | Archivo propio de 003 con `$ref` a 001; **el contrato de 001 pasa a v0.7.0** (un valor en `Permission`) | DD-13, §8.2 |
| Errores | RFC 9457 existente; ningún `ErrorCode` ni código de campo nuevo | DD-12 |
| Datos personales en URL y cuerpos | Duplicados por `POST` con cuerpo (requisito D-2); búsqueda `q` en `GET` (requisito D-1) | DD-21, §12.3 |
| Integración con 007 | Interfaz `party.RoleBalances` + protocolo de locks; implementación sin saldos en 003 | DD-16, ADR-031 |

**Arquetipo**: API / servicio de recursos (CRUD con reglas de visibilidad y una búsqueda), que deja
preparado un punto de extensión para 007. No hay worker, integración externa ni archivos.

**Escala supuesta**: la de S-3 de 001 (~1.000 empresas, < 20 req/s, una instancia). Por empresa,
hasta ~10.000 terceros con hasta 5 teléfonos cada uno (S-1). La búsqueda incremental genera un
pedido por pausa de tecleo (la UI aplica un *debounce*; lo fija `ui.md`).

---

## 2. Constitution Check

| Principio | Estado | Cómo se cumple / justificación |
|---|:---:|---|
| **I. Simplicidad primero** | ✅ | Tres tablas y un módulo. Cargar un cliente es **un** pedido con nombre y teléfono (SC-001). Un solo concepto de retiro (archivar, P-7). Sin motor de búsqueda, sin caché, sin colas. Se descarta lo que la spec no pide: fusionar duplicados, detección por nombre, campos personalizados, carga estructurada de teléfonos. |
| **II. Genérico por configuración** | ✅ | Ningún código por rubro. El nombre "Cliente" ya es configurable (002, `EntityLabel`) y lo resuelve la UI (ADR-030). Lo único específico es de **país** (teléfonos argentinos, CUIT/DNI), coherente con un producto que opera en ARS; queda como supuesto S-2. |
| **III. Aislamiento entre empresas** | ✅ | Las 3 tablas: `tenant_id NOT NULL` con FK, FK compuestas entre ellas, RLS habilitada y forzada, `tenant_isolation`. Los barridos de catálogo y aislamiento de 001 las cubren solos; cada ruta nueva entra en los barridos HTTP de aislamiento y de permisos (T-B801/T-B802 de 001). Ninguna query de sistema. |
| **IV. Integridad del dinero** | ✅ | El único importe es el dato de referencia del empleado: `bigint` de centavos + moneda, los tres campos juntos (`CHECK`, ADR-029). No es un movimiento. 003 no calcula saldos; deja fijado cómo 007 impide quitar un rol con saldo sin carreras (DD-16, INV-14). Los roles y terceros no se borran: la historia de las cuentas de 007 queda siempre resoluble (ADR-031). |
| **V. Spec Driven Development** | ✅ | `spec.md` **aprobada** el 2026-12-04, con sus clarificaciones (P-1 a P-12) incorporadas al cuerpo. Los criterios Dado/Cuando/Entonces se trazan a tareas `[T]` (`tasks.md`). El cambio de la matriz de 001 que pide P-1 queda registrado en la spec de 001 (FR-007), el contrato de 001 y `authz`, juntos (ADR-013). |
| **VI. Tests primero** | ✅ | Todas las fases son TDD con `[T]` antes del código. El contrato se valida en cada test HTTP con el validador de 001, que pasa a cargar 001, 002 y 003. |
| **VII. Mobile-first** | ✅ | Búsqueda por contenido y por los últimos números del teléfono; respuestas paginadas de 20; "WhatsApp" listo para usar (`whatsapp_number`). Ninguna decisión depende de la UI actual. |
| **Stack** | ✅ | Go, PostgreSQL, OpenAPI, monolito modular. Sin dependencias nuevas. |
| **Convenciones** | ✅ | Documentación en español; tablas, columnas, rutas e identificadores en inglés con los nombres del glosario (`Party`, `PartyRole`, `Customer`…). Términos nuevos en §17. Fechas `timestamptz` en UTC. |

Ninguna excepción: el plan no está bloqueado por la constitución.

---

## 3. Resumen ejecutivo

Un módulo nuevo, `party`, es dueño de tres tablas: `parties` (datos de contacto, con columnas de
búsqueda normalizadas para el nombre y el email, y una clave de documento generada), `party_roles`
(una fila por tercero y rol, que se quita y se reactiva sin borrarse) y `party_phones` (hasta cinco
por tercero, reemplazados completos, únicos por su forma exacta). La búsqueda normaliza en Go
(minúsculas y sin acentos) y busca por contenido dentro de las filas de una empresa, sin extensiones
(ADR-032). El aviso de duplicados es una consulta aparte, por `POST` para que teléfono, email y
documento no viajen en la URL; el alta nunca falla por duplicado. La visibilidad y los permisos por
rol del tercero los decide el servicio con la matriz de 001, en tres niveles (ver, dar de alta o
editar, retirar); para la variante de P-1 la matriz suma `suppliers.manage_contact`. Nada se borra
físicamente salvo los teléfonos reemplazados (ADR-031). Para 007 queda una interfaz,
`party.RoleBalances`, que se consulta al quitar un rol dentro de la misma transacción y después del
lock de la fila del rol; en 003 no encuentra saldos.

---

## 4. Arquitectura

### 4.1 Componentes

```mermaid
graph TB
    subgraph Binario["Binario crm (serve)"]
        API["Router chi /api/v1<br/>no-store, CSRF, auth, RequirePermission"]
        APP["internal/app<br/>BuildAPIRouter, routes_parties.go"]
        AUTHN["identity.Authenticate"]
        AUTHZ["authz<br/>customers.manage en la ruta;<br/>Can por rol del tercero"]
        PARTY["party (nuevo)<br/>terceros, roles, teléfonos,<br/>búsqueda, duplicados"]
        PORT["party.RoleBalances<br/>(interfaz; 003 usa NoLedgers)"]
        TS["platform/textsearch (nuevo)<br/>Fold, EscapeLike, Digits"]
        AUD["platform/audit"]
        DBP["platform/db<br/>TxRunner"]
        LEDGER["ledger (spec 007, futuro)"]
    end
    PG[("PostgreSQL 18<br/>RLS forzada")]

    API --> AUTHN --> AUTHZ --> PARTY
    APP -.->|"cablea, inyecta NoLedgers"| PARTY
    PARTY --> PORT
    LEDGER -.->|"satisface en 007"| PORT
    PARTY --> TS
    PARTY --> AUD
    PARTY --> DBP
    DBP --> PG
```

**Reglas de dependencia** (se agregan a `depguard`, T-003-B104):

- `party` importa `platform/*` y `authz`. **No** importa `identity`, `tenant`, `settings`,
  `industrytemplate` ni `app`, ni el `store` de otro módulo. Declara su `RequestMeta{IP, UserAgent}`
  (como `settings`, DD-1 de 002).
- Ningún módulo existente importa `party` ni `party/store`. Las specs 004 a 010 que lo necesiten
  declaran su propia interfaz chica y la satisface `*party.Service` (ADR-001), o importan `party` si
  su plan lo decide en un solo sentido.
- `platform/textsearch` no importa nada del proyecto (regla `platform-has-no-domain`).
- El módulo de cuentas corrientes de 007 podrá importar `party` (dependencia `ledger → party`);
  `party` nunca lo importa: lo conoce solo por `party.RoleBalances` (ADR-031 §5).

### 4.2 Cargar un proveedor con aviso de duplicado, como Operador (Historias 1.3 y 3.2; DD-5, DD-9, DD-21)

```mermaid
sequenceDiagram
    autonumber
    actor U as Operador
    participant H as party HTTP
    participant S as party.Service
    participant DB as PostgreSQL

    U->>H: POST /parties/possible-duplicates {phones ["011 15 4567-8901"]}
    H->>H: CSRF (mismo origen), RequirePermission customers.manage, decodificar (400)
    H->>S: FindPossibleDuplicates(p, probe)
    S->>S: normalizar (forma exacta y clave de aviso)
    S->>DB: BEGIN, SET LOCAL ROLE crm_t_HEX
    S->>DB: FindPartiesByPhoneKeys (tenant_id, match_key)
    S->>DB: roles activos de las coincidencias
    S->>S: separar visibles y ocultas (canSee, DD-5)
    S-->>H: 1 visible ("Juan Pérez", cliente), 1 oculta
    H-->>U: 200 matches y hidden_match_count 1 (no-store, sin auditoría)
    Note over U: la UI avisa y el usuario decide continuar
    U->>H: POST /parties {name, phones, roles [supplier]}
    H->>H: decodificar (400) y canManage(operator, supplier) con suppliers.manage_contact (403 si no)
    H->>S: Create(p, in, meta)
    S->>S: validar campos y contacto (422)
    S->>DB: INSERT parties (search_name y email_search con Fold)
    S->>DB: INSERT party_roles por conjuntos
    S->>DB: INSERT party_phones por conjuntos (normalized_number)
    S->>DB: INSERT audit_log party.created
    S->>DB: COMMIT
    H-->>U: 201 Party
```

El alta es **un** pedido; la consulta de duplicados es opcional y no bloquea (P-5). Dos altas
simultáneas con el mismo teléfono se guardan las dos: es un aviso, no una regla.

### 4.3 Quitar un rol (Historia 4.2 y 4.3; DD-4, DD-5, DD-16, INV-1, INV-14)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant H as party HTTP
    participant S as party.Service
    participant B as RoleBalances
    participant DB as PostgreSQL

    A->>H: DELETE /parties/{id}/roles/supplier
    H->>H: RequirePermission customers.manage y canRetire(rol) (403 antes de buscar)
    H->>S: RemoveRole(p, id, supplier, meta)
    S->>DB: BEGIN y SET LOCAL ROLE crm_t_HEX
    S->>DB: LockParty (FOR NO KEY UPDATE)
    alt no existe, es de otra empresa o no es visible
        S-->>H: ErrNotFound
        H-->>A: 404 not_found
    else el rol no está activo
        S-->>H: sin cambios
        H-->>A: 204 (sin auditoría)
    else es el único rol activo
        S-->>H: ErrLastRole
        H-->>A: 409 invalid_state
    else se puede evaluar
        S->>DB: LockPartyRole (FOR NO KEY UPDATE)
        S->>B: NonZeroBalances(ctx, tx, tenant, id, supplier)
        alt hay saldo distinto de cero (solo desde 007)
            B-->>S: saldos por moneda
            S-->>H: RoleHasBalanceError
            H-->>A: 409 role_has_balance (lo agrega 007)
        else sin saldo (siempre en 003)
            B-->>S: ninguno
            S->>DB: UPDATE party_roles SET removed_at
            S->>DB: INSERT audit_log party.role_removed
            S->>DB: COMMIT
            H-->>A: 204
        end
    end
```

Un Operador que pide `DELETE …/roles/supplier` recibe `403` en el paso 2: retirar el proveedor exige
`party_finances.manage` (DD-5). Por qué en este orden: el lock de `parties` serializa todas las
escrituras del tercero (INV-1: dos bajas simultáneas de sus dos roles no lo dejan sin roles); el lock
de `party_roles` es el que 007 toma antes de mover el saldo de esa cuenta (ADR-031 §4), así que la
consulta de saldos ve un estado estable hasta el `COMMIT`.

### 4.4 Búsqueda incremental (Historia 1.2; DD-6, DD-21, ADR-032)

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant H as party HTTP
    participant S as party.Service
    participant DB as PostgreSQL

    U->>H: GET /parties?q=Pere&limit=20
    H->>H: validar query (400 si limit, offset, role o q son inválidos)
    H->>S: List(p, filter)
    S->>S: término = Fold(q), patrón = % + EscapeLike(término) + %
    S->>S: roles visibles del usuario (DD-5)
    S->>DB: ListParties (tenant_id, roles visibles, archivado, patrón sobre search_name y email_search, limit + 1)
    S->>DB: ListRolesForParties y PrimaryPhonesForParties (una consulta cada una)
    S-->>H: Page (has_more si vinieron limit + 1)
    H-->>U: 200 PartyList
```

`q` viaja en la URL: el log de request registra el patrón de ruta y no la URL, y el despliegue cumple
el requisito D-1 (§12.3).

### 4.5 Ciclo de vida

```mermaid
stateDiagram-v2
    direction LR
    state "Tercero" as P {
        [*] --> Activo
        Activo --> Activo: editar, asignar o quitar roles
        Activo --> Archivado: archivar
        Archivado --> Archivado: editar, asignar o quitar roles
        Archivado --> Activo: restaurar
    }
    state "Rol de un tercero" as R {
        [*] --> RolActivo: asignar
        RolActivo --> RolActivo: cambiar sus datos
        RolActivo --> Quitado: quitar (no es el último y sin saldo)
        Quitado --> RolActivo: volver a asignar (misma fila)
    }
```

Ni el tercero ni el rol tienen estado final: nada se borra (ADR-031).

### 4.6 Relación con las specs siguientes (que todavía no existen)

| Spec | Qué consume de 003 | Cómo, previsto (lo confirma su plan) | Qué le queda a esa spec |
|---|---|---|---|
| 004 Proyectos | Cliente y proyectos de la ficha (Historia 2.2) | FK compuesta a party_roles customer; referencias InTx de party y GET /projects?customer_id= | Aprobado 2026-12-09 (004 P-3 A/ADR-034): solo cliente/rol activos para nuevas asignaciones, reapertura/restauración. Locks parties→party_roles FOR NO KEY UPDATE, conforme regla ejecutable (reemplaza anticipación FOR SHARE). RoleUsage declarado por party, implementado por project con HasUnarchivedProjects(ctx,tx,tenant,party), EXISTS sin locks project. RemoveRole customer: LockPartyRole→RoleBalances→RoleUsage→escritura/audit, misma tx. No archivados incluye cerrados; true 409 invalid_state sin quitar rol. Archivo del tercero permitido; no elimina guard de saldo. Implementación 004 B203/B204. |
| 005 Presupuestos | Datos del cliente para el PDF; teléfono principal para "Enviar por WhatsApp" | `GET /parties/{id}`: `phones[0].whatsapp_number` (DD-7) | Decidir si el PDF copia los datos del cliente al emitirse (como copia el catálogo). Un teléfono principal sin `whatsapp_number` (corto o ambiguo) no permite el envío por WhatsApp |
| 006 Cuentas de dinero | Tercero opcional de un movimiento (FR-002 de 006) | FK compuesta nullable a `parties(tenant_id, id)` | Si se ofrecen terceros archivados en los filtros (sí, para consultar) |
| 007 Cuentas corrientes | Roles como destino de las cuentas; regla "no se quita un rol con saldo"; ficha con saldos; dato de referencia del empleado | FK `(tenant_id, party_id, role) → party_roles`; implementa `party.RoleBalances` y `internal/app` lo inyecta en lugar de `NoLedgers`; **toma `LockPartyRole` antes de mover el saldo** de una cuenta (ADR-031 §4, INV-7) | Agregar `role_has_balance` a `ErrorCode` (contrato de 001, *minor*, y el mapa del frontend en la misma rama, como DD-13 de 002), el `409` de `DELETE /parties/{id}/roles/{role}` con los saldos, y su mapeo en `party/http.go`. Decidir si se puede registrar un movimiento en un rol quitado o un tercero archivado. Precargar el dato de referencia al cargar un cargo (P-10; agregarlo a su spec). El Operador no ve la cuenta corriente de un proveedor aunque lo haya dado de alta (`suppliers.manage_contact` no incluye saldos; P-1) y ve saldos solo de clientes (`balances.view`) |
| 009 Reportes | Terceros por rol, también archivados | Por `party_roles` | Incluir archivados con saldo en "Te deben" / "Les debés" (P-7) |
| 010 Cheques | Cliente de origen y proveedor endosatario | Como 007 | — |

---

## 5. Invariantes

### 5.1 Invariantes de 001 y 002 que este diseño toca

| De | Qué garantiza | Cómo lo toca 003 | Efecto |
|---|---|---|---|
| INV-01, INV-07 de 001, checklist §6 | RLS forzada y `tenant_isolation` en toda tabla; FK compuestas | Las 3 tablas cumplen; `parties` y `party_roles` dejan `UNIQUE (tenant_id, …)` para las FK de 004 a 010 | Preserva |
| Checklist §6 de 001, punto 4, y barrido T-B110 | `DELETE` solo en tablas mutables; hoy ninguna tabla de empresa tiene `DELETE` | `party_phones` recibe `DELETE` (y ningún `UPDATE`) para reemplazar la lista | **Altera** la lista declarada del barrido (`tablesWithCompanyDelete = [party_phones]`, `tablesWithoutCompanyUpdate = [audit_log, party_phones]`), decisión DD-7 |
| INV-04 de 001 | Toda query filtra por `tenant_id` además de la RLS | Ninguna query de sistema; T-B112 recorre `party/store/*.sql` sin excepciones | Preserva |
| INV-12 de 001 | Permiso antes de buscar; ajeno → `404` | Permiso base en la ruta; las reglas por rol del tercero se deciden antes de buscar cuando dependen de la ruta o del cuerpo (rol a dar de alta o retirar), y después cuando dependen de los roles del tercero; un tercero no visible responde `404` igual que uno ajeno | Preserva y precisa (DD-5) |
| DD-30 de 001 (CSRF) | Todo método no seguro de origen cruzado recibe `403` | `POST /parties/possible-duplicates` es una consulta, pero es un `POST`: la protección CSRF global lo cubre igual | Preserva |
| ADR-013 y FR-007 de 001 | La matriz es el único lugar que mapea rol → capacidad; un permiso por fila de FR-007 | `party` mapea **rol del tercero** → permiso de la matriz y pregunta `authz.Can`. La variante de P-1 suma la fila "Proveedores: alta y edición de datos de contacto" y su permiso `suppliers.manage_contact` (Administrador y Operador), y aclara las filas vecinas | **Altera la matriz** (aditivo; el mecanismo de ADR-013 no cambia): spec de 001, `internal/authz` y contrato de 001 juntos (T-003-B204/B205) |
| DD-17 de 001 | Componentes compartidos en el contrato de 001 | Se usan por `$ref`; `Permission` suma un valor | **Altera el contrato de 001**: v0.7.0, *minor* (§8.2) |
| DD-40 de 001, INV-8 de 002 | Destinos de FK solo con `FOR NO KEY UPDATE`; nunca bloquear `tenants` ni `users` | `parties` y `party_roles` solo con `FOR NO KEY UPDATE`; `party` no bloquea tablas ajenas (regla de `rowlocks_test` extendida) | Preserva y extiende |
| INV-15, INV-32 de 001; DD-37 (5) | Auditoría append-only; `data` sin texto libre | Acciones nuevas con enumerados y listas de campos; nunca datos personales (INV-9) | Preserva |
| INV-21, INV-22 de 001 | `no-store` en toda la API | Rutas en el router existente, incluida la consulta de duplicados por `POST` | Preserva |
| DD-13 de 002 | El validador de tests carga una lista explícita de contratos y verifica que todos los `$ref` resuelvan | `contract.Documents` suma el de 003; se reintroduce `pendingOperations` para las 9 operaciones de 003 hasta implementarlas | Preserva |

### 5.2 Invariantes nuevas

Se rompen sin que falle la compilación; cada una tiene un test que la vigila.

| ID | Invariante | Dónde vive | Test |
|---|---|---|---|
| INV-1 | Entre transacciones confirmadas, todo tercero tiene **al menos un rol activo**. Toda escritura de roles corre bajo `LockParty` y cuenta los roles activos de la lista resultante, incluidos los que el usuario no ve | `party` (servicio) | T-003-B601 (incluida concurrencia) |
| INV-2 | Todo tercero tiene **al menos un teléfono o un email**, evaluado sobre el resultado de cada alta o edición bajo `LockParty` | `party` (servicio) | T-003-B301, T-003-B401 |
| INV-3 | Ninguna fila de `parties` ni de `party_roles` se borra físicamente: ningún rol de runtime tiene `DELETE` (ADR-031). `party_phones` es la única tabla de 003 con `DELETE` | Migración | T-003-B101, barrido T-B110 de 001 |
| INV-4 | `id`, `tenant_id` y `created_at` de las 3 tablas, y `party_roles.party_id` y `party_roles.role`, no se pueden actualizar (privilegio por columna) | Migración | T-003-B101 |
| INV-5 | `parties.search_name` = `textsearch.Fold(name)` y `parties.email_search` = `textsearch.Fold(email)` (o ambos `NULL`) después de cada escritura que toca `name` o `email`; cada columna de búsqueda se escribe en la misma sentencia que su campo | `party/store`, `CHECK` del par de email | T-003-B101 (par), T-003-B401 |
| INV-6 | **Visibilidad y permisos por rol del tercero**: ninguna respuesta incluye un tercero sin un rol visible para el usuario, un rol que no puede ver, ni el dato de referencia del empleado a quien no puede dar de alta ese rol; ninguna escritura pasa sin el nivel que corresponde (dar de alta o editar con `canManage`, quitar o archivar con `canRetire`). Todas las operaciones usan las mismas tres funciones puras (`canSee`, `canManage`, `canRetire`), que solo consultan `authz.Can` | `party` | T-003-B301 (funciones), barrido de visibilidad de T-003-B603 |
| INV-7 | Las filas de `parties` y `party_roles` solo se bloquean con `FOR NO KEY UPDATE`. Orden: `parties` → `party_roles` → escrituras → auditoría. `party` no bloquea tablas de otros módulos | `party/store` | Regla de `rowlocks_test` (T-003-B103) |
| INV-8 | El dato de referencia es un trío completo (centavos en `[0, 2^53 − 1]`, `ARS`\|`USD`, período) o nada, y solo en un rol `employee` | `CHECK`, `party.ReferencePay` | T-003-B101, T-003-B301 |
| INV-9 | El `data` de las acciones de auditoría de terceros solo lleva enumerados y listas de nombres de campos: nunca nombres, documentos, teléfonos, emails, direcciones, notas ni importes | `party` | Claves exactas en cada test de operación |
| INV-10 | Una escritura sin cambios reales no escribe, no audita y no mueve `updated_at` (editar con los mismos valores, archivar lo archivado, restaurar lo activo, asignar un rol activo sin cambios, quitar un rol inactivo). **Asignar o quitar un rol, con cambios, tampoco mueve `parties.updated_at`: solo `party_roles.updated_at`** (decisión del usuario, 2026-12-08). **Archivar o restaurar, con un cambio real, sí mueve `parties.updated_at`** (reloj inyectable, bajo `LockParty`; decisión del usuario, 2026-12-08) | `party` | T-003-B401, B601, B701 |
| INV-11 | Todas las rutas exigen `customers.manage`; un rol que el usuario no puede dar de alta (en el alta o al asignarlo) o retirar (al quitarlo) responde `403` antes de buscar; un tercero no visible, `404`; uno visible sin la regla de la operación, `403` | `internal/app`, `party` | T-003-B403, B503, B603, B703 y los barridos de T-B801/T-B802 de 001 |
| INV-12 | Un teléfono guardado tiene una **forma exacta** (`normalized_number`: `+` opcional seguido de 6 a 15 dígitos) que **no se repite dentro de un tercero**; la **clave de aviso** (`match_key`) son sus últimos 8 dígitos, o todos si tiene 6 o 7, y **nunca** se usa para rechazar. Las claves que calcula Go (`phoneMatchKey`, `documentKey`) son las mismas que generan las columnas | Migración, `party` | T-003-B101 (tabla de equivalencia Go ↔ SQL y números distintos con los mismos últimos 8), T-003-B301 |
| INV-13 | Ningún dato personal llega a los logs: `party` no agrega líneas de log con datos del request; el log de request no registra el *query string* ni el cuerpo; los criterios de duplicados nunca viajan en la URL; el despliegue cumple D-1 (URL) y D-2 (cuerpos) | `party`, `httpx` (existente), contrato, §12.3 | T-003-B403 y T-003-B503 (captura del log del servidor), verificación de D-1 y D-2 (§12.3, T-003-B902) |
| INV-14 | Quitar un rol consulta `RoleBalances` dentro de la misma transacción, **después** de `LockPartyRole`; si hay saldos, devuelve `RoleHasBalanceError` sin escribir ni auditar | `party` | T-003-B601 (con un `RoleBalances` sustituto) |
| INV-15 | Todo patrón `LIKE` que se arma con texto del usuario pasa por `textsearch.EscapeLike` y usa `ESCAPE '\'`; el término se normaliza con el mismo `Fold` que las columnas | `party` | T-003-B301, T-003-B401 (búsqueda de `%` y `_` literales) |

---

## 6. Decisiones locales (`DD-n`)

Las estructurales están en ADR-031 (roles y retiro lógico, contrato con 007) y ADR-032 (búsqueda).
Alternativas completas en `research.md`.

| ID | Decisión | Por qué | Trade-off |
|---|---|---|---|
| **DD-1** | **Módulo `party`** dueño de las 3 tablas. Importa `platform/*` y `authz`; declara su `RequestMeta`. Sus rutas las monta `internal/app` (`routes_parties.go`) dentro de un grupo con `identity.Authenticate`. `BuildAPIRouter` suma un parámetro `*party.Service`. | ADR-001 anticipa el nombre. Un módulo que no depende de identidad ni de configuración se prueba solo y no crea ciclos con 004 a 010. | Cambian las llamadas a `BuildAPIRouter` (tests, `serve.go`) y el texto de la mutación del guard de `crm serve`, como en 002 (R-7). |
| **DD-2** | **Agenda única con roles como filas** (`parties`, `party_roles` con `UNIQUE (tenant_id, party_id, role)`); los datos de un rol en su fila. | ADR-031: FK real hacia el rol para 007; una persona con dos roles es un registro. | Un `JOIN` en las lecturas; se resuelve con una consulta por página, no por fila (§11.2). |
| **DD-3** | **Archivar, nunca eliminar** (P-7). Un archivado no aparece en listas ni búsquedas por defecto (sí con `include_archived`); el aviso de posibles duplicados **sí** lo incluye, para ofrecer restaurarlo. Se puede editar y cambiarle roles. Archivar con saldo se permite. | Un concepto; referencias de 004 a 010 siempre resolubles (ADR-031). | Datos personales conservados; la supresión a pedido queda para un ADR futuro. |
| **DD-4** | **Quitar un rol es lógico** (`removed_at`) y volver a asignarlo reactiva la **misma fila** (`INSERT … ON CONFLICT … DO UPDATE SET removed_at = NULL`), con su dato de referencia (P-8). Nunca se queda sin roles (INV-1, `409 invalid_state`). | La cuenta de 007 sigue apuntando al rol; el usuario recupera la historia. | Quitar y volver a asignar no deja un período "sin rol" en los datos (sí en la auditoría). |
| **DD-5** | **Permisos por rol del tercero en tres niveles** (P-1 aprobada con la variante del usuario). Para cada rol del tercero, la matriz de 001 da tres permisos: **ver** (`seePermission`), **dar de alta / editar el contacto** (`managePermission`: crear un tercero con el rol, asignarlo, cambiar sus datos, editar el contacto a través de él) y **retirar** (`retirePermission`: quitar el rol, o archivar o restaurar un tercero que lo tiene). Tabla en §8.4: `customer` = `customers.manage` en los tres; `supplier` = `suppliers.view_contact` / **`suppliers.manage_contact`** (nuevo) / `party_finances.manage`; `employee` y `partner` = `party_finances.manage` en los tres. Todas las rutas exigen `customers.manage` (la tienen los dos roles). Visible = algún rol activo visible. Editar datos = `canManage` de algún rol activo; archivar/restaurar = `canRetire` de **todos** los roles activos. Tres funciones puras (`canSee`, `canManage`, `canRetire`) sobre `authz.Can`. | La variante del usuario separa "crear y editar un proveedor" de "borrarlo": hacen falta dos niveles distintos para el proveedor, y `suppliers.view_contact` no alcanza. Un permiso nuevo, aditivo, mantiene "un permiso por fila de FR-007" (ADR-013) y nombres que dicen lo que permiten; reinterpretar `suppliers.view_contact` como escritura dejaría un permiso "ver" que concede escrituras (research R-11). Un tercero oculto responde `404`, como uno ajeno: no revela nada. | Toca 001 (fila de FR-007, `authz`, contrato v0.7.0, tipos generados del frontend; §8.2). Dos permisos de proveedor que hoy tienen los mismos roles. Un Operador que suma el rol de proveedor a un cliente no puede quitárselo (lo hace un Administrador). La regla fina vive en el servicio y necesita su barrido propio (T-003-B603). |
| **DD-6** | **Búsqueda** (ADR-032, P-6): `textsearch.Fold` en Go; **una columna de búsqueda por campo de texto**, `search_name` (de `name`) y `email_search` (de `email`), escritas por el servicio en la misma sentencia que su campo; `LIKE` por contenido sobre `search_name` y `email_search`, y sobre `tax_id` y `party_phones.normalized_number` si el término es numérico (≥ 3 dígitos y, fuera de ellos, solo separadores); orden "empieza con" primero, después alfabético, desempate por `id`; patrón con `EscapeLike`. Sin extensiones. El email se sigue mostrando como se guardó (minúsculas, con sus acentos). | Independiente del *locale* de la base; probado sin base; costo acotado por empresa; "joao" encuentra "joão@…". | Recorre las filas de una empresa (compuerta T-003-B801); dos columnas derivadas que mantener; cambiar `Fold` exige recalcularlas. |
| **DD-7** | **Teléfonos** (P-3): tabla `party_phones`, hasta 5, posición 1 = principal. Se guardan `number` (como se escribió) y su **forma exacta**, `normalized_number`: `+` si `number` sin espacios en los extremos empieza con `+`, seguido de todos sus dígitos en orden (sin quitar ceros, "15" ni prefijos). **Unicidad** dentro de un tercero sobre `normalized_number` (`party_phones_normalized_number_key`; el servicio responde `422` antes). La **clave de aviso** `match_key` (columna generada: últimos 8 dígitos, o todos si son 6 o 7) solo sirve para el aviso de duplicados y no es única. El `PATCH` con `phones` reemplaza la lista (`DELETE` + `INSERT` por conjuntos) solo si cambió. **WhatsApp** derivado al leer, en Go (`Phone.WhatsAppNumber`), con las reglas en este orden: (1) menos de 8 dígitos → `null`; (2) con `+` → los dígitos tal cual (8 a 15); sin `+`: (3) 10 dígitos → `549` + dígitos; (4) 11 dígitos con `0` inicial → `549` + los 10 restantes; (5) 12 dígitos con `54` inicial → `549` + los 10 restantes; (6) 13 dígitos con `549` inicial → tal cual; (7) cualquier otro caso → `null`. Toda derivación no nula tiene de 8 a 15 dígitos, que es el patrón del contrato. | Carga libre y rápida; la unicidad nunca rechaza dos números distintos que terminan igual; el aviso es robusto ante "0", "15" y "+54 9"; la regla de WhatsApp se corrige sin migrar. | Dos formas del mismo número ("11 4567-8901" y "011 4567-8901") se pueden guardar en un tercero (raro, inofensivo). El "15" intercalado y los números de 6 o 7 dígitos no dan WhatsApp. `party_phones` es la primera tabla de empresa con `DELETE` (excepción declarada, §5.1). |
| **DD-8** | **Documento** (P-4): se aceptan dígitos, espacios, puntos y guiones (≤ 20 caracteres); se guardan solo los dígitos; 7, 8 u 11 dígitos o `422 invalid_format`; **sin** verificar el dígito verificador (la UI lo advierte con `web/src/lib/cuit.ts`). `document_key` generada: los dígitos 3 a 10 de un CUIT/CUIL o el DNI con ceros a la izquierda hasta 8. | Ayuda sin bloquear; detecta el DNI contenido en un CUIT. | Un CUIT de empresa (30-…) coincide con un DNI igual a sus dígitos centrales: falso positivo raro y solo un aviso. |
| **DD-9** | **Posibles duplicados** (P-5): `POST /parties/possible-duplicates` con un cuerpo `{phones (hasta 5), email, tax_id, exclude_party_id}` (DD-21). Cada teléfono válido (6 a 15 dígitos) se normaliza a su clave de aviso y se compara con `match_key`: con 8 o más dígitos, los últimos 8; **con 6 o 7, el número completo** (que solo coincide con otro número igual de corto). Email por igualdad con el email guardado (minúsculas); documento por `document_key`. Incluye archivados; hasta 10 visibles, alfabéticas, con `matched_on`; las ocultas solo se cuentan. Un valor que no se puede normalizar no coincide (no es error). | Avisa mientras se carga sin bloquear el alta (un pedido, SC-001); los números cortos válidos también se avisan. | Un cliente de la API que no consulta no avisa; el aviso es de la UI. |
| **DD-10** | **Datos y validación** (P-2): nombre 1..120 (obligatorio), `kind` (`person` por defecto), email ≤ 254 en minúsculas con la validación de formato de 001, dirección ≤ 300, notas ≤ 2.000; textos según las convenciones de 002 (largo en runas sobre lo recibido, sin espacios en los extremos, `NUL` rechazado, opcional vacío = `null`). La regla de contacto se informa como `phones` → `required`. Orden de evaluación: decodificar (`400`) → roles que se dan de alta o se retiran (`403`) → campos (`422`) → reglas con estado (`404`, `409`). Rutas de campo con índice (`phones.0.number`). | Una regla de contacto para todos los roles; `field` compatible con React Hook Form. | El mensaje de `phones` → `required` lo redacta la UI como "un teléfono o un email". |
| **DD-11** | **Dato de referencia del empleado** (P-10) en la fila del rol `employee`: `Money` (ADR-029) + período (`hour`, `day`, `week`, `fortnight`, `month`). Se envía al crear (`employee_reference_pay`) o con `PUT /parties/{id}/roles/employee`. Se conserva al quitar el rol. | Dato del rol en su fila; un `CHECK` impide ponerlo en otro rol. | Tres columnas nulas en los demás roles. |
| **DD-12** | **Errores**: ningún `ErrorCode` nuevo. `invalid_state` (`409`) con un solo significado: quitar el único rol activo. Validaciones con los códigos de campo existentes (`required`, `too_long`, `invalid_format`, `invalid_value`). El `409` por saldo (`role_has_balance`) lo agrega 007. | No tocar el mapa exhaustivo de errores del frontend sin necesidad. | El texto de `invalid_state` depende del endpoint en la UI (ya pasa en 001 y 002). |
| **DD-13** | **Contratos**: 003 tiene su archivo canónico (`specs/003-terceros/contracts/openapi.yaml`, v0.1.0) con `$ref` a 001. El contrato de 001 pasa a **v0.7.0** (*minor*): `suppliers.manage_contact` en `Permission` (§8.2), en T-003-B205, junto con `internal/authz` y la regeneración de los tipos del frontend (`web/src/api/generated/001.ts`, que exige `web/scripts/check-generated.mjs`). El frontend no tiene mapas exhaustivos sobre `Permission`, así que no hace falta otro cambio de UI en esa rama. `contract.Documents` suma el de 003; el test de rutas contra el contrato vuelve a admitir `pendingOperations` con las 9 operaciones de 003, que cada fase vacía y la Fase 9 deja en cero (como DD-13 de 002). | Un archivo por spec; el cambio de la matriz va junto en código, contrato y spec de 001 (ADR-013). | Editar el contrato de 001 desde otra spec (como 002); una rama que toca backend y un archivo generado del frontend. |
| **DD-14** | **Auditoría** de toda escritura (catálogo en `data-model.md` §6), con `data` limitado a enumerados y listas de campos (INV-9). La consulta de duplicados no audita. | Varias personas cargan la agenda; quitar un rol o archivar cambia qué ve el resto. | Más filas en `audit_log` (volumen despreciable). |
| **DD-15** | **Sin cambios, sin escritura** (INV-10), como DD-15 de 002. | Reintentos idempotentes y auditoría sin ruido. | El intento no queda en la auditoría (sí en el log de request). |
| **DD-16** | **Puerto hacia 007** (ADR-031 §4 y §5): `party.RoleBalances` con `NonZeroBalances(ctx, tx, tenantID, partyID, role)`; en 003, `party.NoLedgers` (no encuentra saldos) inyectado por `internal/app`. `RemoveRole` lo llama después de `LockPartyRole`; un resultado no vacío produce `*RoleHasBalanceError{Role, Balances}` sin escribir. En 003, `http.go` **no** lo mapea (inalcanzable con `NoLedgers`; caería en `500`); 007 agrega el código, el `409` y el mapeo. | Deja decidida la carrera "quitar rol" contra "registrar movimiento" antes de que exista 007, sin un `ErrorCode` que nunca se emite. | Una interfaz con una implementación trivial hasta 007; el error se prueba solo a nivel de servicio en 003. |
| **DD-17** | **Identificadores con prefijo de spec**: `T-003-Bnnn` (y `T-003-Fnnn`); en comentarios, `003/DD-n`, `003/INV-n`. | Como DD-17 de 002. | Identificadores más largos. |
| **DD-18** | **`PATCH` con `party.Patch[T]` propio** (ausente vs. `null`); `name`, `kind` y `phones` no admiten `null` (`400`); `phones` reemplaza la lista. `PATCH` lee con `LockParty`, mezcla, compara, valida el resultado (INV-2) y escribe solo si cambió. | Mismo criterio que el catálogo de 002 sin acoplar `party` a `settings` por un tipo de tres líneas. | Un genérico repetido (se puede mover a `platform` cuando haya un tercer usuario). |
| **DD-19** | **Lista paginada** por `limit` (1..100, default 20) y `offset` (0..10.000), con `has_more` (se piden `limit + 1`); sin cuenta total. Filtros `role` e `include_archived`. | Simple con y sin término; la búsqueda se refina escribiendo, no paginando. | Con altas concurrentes una fila puede repetirse o saltearse entre páginas. |
| **DD-20** | **Roles como subrecurso**: `PUT /parties/{id}/roles/{role}` (asignar, reactivar o cambiar datos; devuelve `Party`) y `DELETE /parties/{id}/roles/{role}` (devuelve `204`: el tercero puede dejar de ser visible para quien quitó el rol). | Idempotente; el permiso sale de la ruta y se decide antes de buscar. | Dos rutas más; la UI vuelve a pedir la ficha después de quitar un rol. |
| **DD-21** | **Datos personales en URL y cuerpos** (decisiones del usuario, revisiones 1 y 2 del PR #91). (a) La **consulta de posibles duplicados** usa `POST /parties/possible-duplicates` con los criterios en el cuerpo JSON. **Es una consulta**: no escribe, no audita, es idempotente y responde `200` con `Cache-Control: no-store`; como todo `POST`, uno de origen cruzado recibe `403` (CSRF, DD-30 de 001) y rigen `415` y `413`; un cuerpo mal formado es `400`. Requisito de despliegue **D-2**: ningún componente registra ese cuerpo. (b) La **búsqueda** sigue en `GET /parties?q=…`, con el requisito de despliegue **D-1**: ningún componente registra el *query string* de `/api/v1/parties`. Los dos se verifican con un canario en cada entorno (§12.3). | Los duplicados llevan identificadores **completos** por diseño y no son una lista: pasarlos al cuerpo no cuesta nada y los saca de cualquier registro de URIs; D-2 cubre el riesgo que queda (un proxy o APM que registre cuerpos). La búsqueda es la lista de terceros (filtros y paginación en la query, como 001 y 002), se pide en cada pausa del tecleo y su término es casi siempre parcial: mantener la convención de lista y controlar los registros con un requisito verificable es más simple que una forma de pedido distinta por lista (ADR-032 §5). | Un `POST` que no escribe (hay que leer el contrato para saberlo); cada despliegue tiene que verificar D-1 y D-2. |

---

## 7. Modelo de datos (resumen)

Detalle, DDL conceptual, privilegios y ER en [`data-model.md`](data-model.md).

| Tabla | Qué guarda | Retiro | Destino de FK futura |
|---|---|---|---|
| `parties` | Contacto: nombre y `search_name`, tipo, documento y `document_key`, email y `email_search`, dirección, notas | Archivado (`archived_at`) | Sí (006; y de `party_roles`, `party_phones`) |
| `party_roles` | Un rol por fila; dato de referencia del empleado | Quitado (`removed_at`), reactivable | Sí (004, 007, 010) |
| `party_phones` | Hasta 5 teléfonos: número, etiqueta, forma exacta (única por tercero), clave de aviso | Se reemplazan (`DELETE`) | No |

---

## 8. Contrato de API

### 8.1 Canónico

[`contracts/openapi.yaml`](contracts/openapi.yaml) (OpenAPI 3.1, **v0.1.0**). Si este plan y el YAML
se contradicen, **manda el YAML**. Reglas globales de 001 y 002 igual (base `/api/v1`, `no-store`,
`405` con `Allow`, `403` por CSRF, `413`, `415`, `5XX`). **Requisito previo**: el contrato de 001 en
v0.7.0 (T-003-B205), por `suppliers.manage_contact`.

| Método | Ruta | Propósito | Regla (DD-5) | Éxito | Errores propios |
|---|---|---|---|---|---|
| GET | `/parties` | Lista y búsqueda (`q`, `role`, `include_archived`, `limit`, `offset`) | solo visibles | 200 | 400 |
| POST | `/parties` | Crear | dar de alta cada rol pedido | 201 | 403, 422 |
| POST | `/parties/possible-duplicates` | **Consulta** de posibles duplicados (cuerpo: `phones` ×5, `email`, `tax_id`, `exclude_party_id`) | visibles + cuenta de ocultos | 200 | 400, 413, 415 |
| GET | `/parties/{partyId}` | Ficha | visible | 200 | 404 |
| PATCH | `/parties/{partyId}` | Editar datos | editar el contacto a través de algún rol activo | 200 | 403, 404, 422 |
| POST | `/parties/{partyId}/archive` | Archivar | retirar todos sus roles activos | 200 | 403, 404 |
| POST | `/parties/{partyId}/restore` | Restaurar | retirar todos sus roles activos | 200 | 403, 404 |
| PUT | `/parties/{partyId}/roles/{role}` | Asignar o cambiar datos del rol | dar de alta `role` (antes de buscar) | 200 | 403, 404, 422 |
| DELETE | `/parties/{partyId}/roles/{role}` | Quitar el rol | retirar `role` (antes de buscar) | 204 | 403, 404, 409 `invalid_state` |

Comunes: `401`; `403` (permiso base o CSRF); con body JSON, `400 malformed_request`, `413`, `415`. Un
`{partyId}` que no es UUID o un `{role}` desconocido responden `404`. `chi` resuelve el segmento
estático `/parties/possible-duplicates` antes que `/parties/{partyId}` solo para `POST`: sin el middleware
`postOnlyPossibleDuplicates` (`internal/party/http.go`, PR #101), un `GET` caería en `/parties/{partyId}` y daría `404`; con el
middleware, la ruta vigente responde `405` con `Allow: POST` (S-6), y lo fija un test de rutas.

### 8.2 Cambio en la matriz y en el contrato de 001 (v0.7.0, *minor*) — lo aplica T-003-B205

La variante de P-1 necesita un nivel de permiso para el proveedor que hoy no existe. Se agrega **un
permiso**, `suppliers.manage_contact`, con el mecanismo de ADR-013 (que no cambia).

**Spec de 001, FR-007** (edición registrada en el scratchpad de este diseño; se aplica con la
aprobación): la fila "Proveedores: datos de contacto (sin saldos ni movimientos)" se mantiene como
consulta; se agrega "Proveedores: alta y edición de datos de contacto (sin quitar el rol ni archivar)"
con ✔ para el Administrador y el Operador; y la fila "Proveedores (cuenta corriente), empleados y
socios" pasa a "Proveedores (cuenta corriente, quitar el rol, archivar), empleados y socios" (solo
Administrador, `party_finances.manage`).

**`internal/authz`**: `SuppliersManageContact Permission = "suppliers.manage_contact"`, en
`allPermissions` justo después de `SuppliersViewContact`, y en `operatorPermissions`. El test de la
matriz (`TestPermissionMatrixAndContract`) suma la fila y compara con el enum del contrato.

**Contrato de 001** (`specs/001-empresas-usuarios/contracts/openapi.yaml`):

```yaml
# info.version: 0.7.0
# Historial, línea nueva:
#   - 0.7.0: spec 003 (P-1). `suppliers.manage_contact` agregado a `Permission`: alta y edición de
#     los datos de contacto de proveedores (Administrador y Operador), sin quitar el rol ni
#     archivar. Es *minor* porque agrega un valor a un enum.
components:
  schemas:
    Permission:
      description: |
        # … la lista actual, con esta línea nueva después de suppliers.view_contact:
        - suppliers.manage_contact: proveedores, alta y edición de datos de contacto (sin quitar el
          rol ni archivar)
      enum:
        # … en el mismo orden que authz.allPermissions:
        - suppliers.view_contact
        - suppliers.manage_contact
        - party_finances.manage
        # …
```

**Impacto visible**: `GET /me` (`CurrentUser.permissions`, contrato de 001) devuelve un permiso más
para los dos roles; el esquema no cambia, solo crece el enum. En el frontend, `Permission` es un
tipo derivado del contrato (`web/src/api/types.ts`) sin mapas exhaustivos, así que solo se regeneran
los tipos (`npm run gen:api`) en la misma rama, porque `web/scripts/check-generated.mjs` falla si
quedan viejos. La UI usará `suppliers.manage_contact` para mostrar "Nuevo proveedor" y "Editar" en
proveedores (lo define `ui.md` de 003). Las vistas `docs/diagramas/07-permisos.html` y su
`manifest.json` se actualizan con el procedimiento de `docs/diagramas/README.md` (T-003-B902).

### 8.3 Significado de `invalid_state` (DD-12)

| Endpoint | `invalid_state` significa |
|---|---|
| `DELETE /parties/{id}/roles/{role}` | Es el único rol activo del tercero (contando los que el usuario no ve) |

### 8.4 Visibilidad y permisos por rol del tercero (DD-5, P-1)

| Rol del tercero | Ver (`seePermission`) | Dar de alta / editar contacto (`managePermission`) | Retirar: quitar el rol, archivar o restaurar (`retirePermission`) |
|---|---|---|---|
| `customer` | `customers.manage` | `customers.manage` | `customers.manage` |
| `supplier` | `suppliers.view_contact` | `suppliers.manage_contact` | `party_finances.manage` |
| `employee` | `party_finances.manage` | `party_finances.manage` | `party_finances.manage` |
| `partner` | `party_finances.manage` | `party_finances.manage` | `party_finances.manage` |

Resultado por rol de usuario:

| Rol del tercero | Administrador | Operador |
|---|---|---|
| `customer` | ve, da de alta, edita, retira | ve, da de alta, edita, retira |
| `supplier` | ve, da de alta, edita, retira | ve, da de alta, edita; **no retira** |
| `employee`, `partner` | ve, da de alta, edita, retira | no ve |

| Operación | Regla |
|---|---|
| Listar, buscar | Terceros con algún rol activo visible; de cada uno, sus roles visibles |
| Posibles duplicados | Coincidencias visibles con detalle; ocultas, solo contadas |
| Ver ficha | Visible, si no `404`. Dato de referencia del empleado solo si puede dar de alta `employee` |
| Crear | Dar de alta cada rol pedido, si no `403` (antes de validar campos) |
| Editar datos | Visible (`404`) y editar el contacto a través de algún rol activo (`403`) |
| Archivar, restaurar | Visible (`404`) y retirar **todos** los roles activos (`403`) |
| Asignar rol R (o cambiar sus datos) | Dar de alta R (`403`, antes de buscar) y tercero visible (`404`) |
| Quitar rol R | Retirar R (`403`, antes de buscar), tercero visible (`404`), no es el último rol (`409`) |

Para el Operador: puede sumarle el rol de cliente a un proveedor y el de proveedor a un cliente; puede
quitar el rol de cliente (si no es el último), pero no el de proveedor; archiva y restaura solo
terceros que son únicamente clientes.

---

## 9. Modelo de errores

### 9.1 Taxonomía (agrega a §9.1 de 001 y de 002)

| `code` | HTTP | Tipo | Cuándo | ¿Reintentar? |
|---|---|---|---|---|
| `invalid_state` | 409 | Rechazo definitivo | §8.3 | No; archivar en su lugar |
| `validation_failed` | 422 | Rechazo definitivo | Campos inválidos (lista exacta por operación en el contrato), incluido un teléfono con la misma forma exacta que otro del mismo tercero y un entero fuera de `int64` en `amount_cents` (decisión de 002) | No, corregir |
| `malformed_request` | 400 | Rechazo definitivo | JSON inválido o que no es un objeto, campo desconocido, tipo equivocado (incluido `null` en `name`, `kind` o `phones`), miembro repetido, `PATCH` vacío; query inválida (`limit`, `offset`, `role`, `include_archived`, `q` > 100); en la consulta de duplicados, más de 5 teléfonos, un texto más largo que su máximo o `exclude_party_id` que no es UUID | No |
| `forbidden` | 403 | Rechazo definitivo | Sin el permiso base; rol que no puede dar de alta o retirar; tercero visible sin la regla de la operación; `POST` de origen cruzado | No |
| `not_found` | 404 | Rechazo definitivo | No existe, es de otra empresa, **no es visible** para el usuario, id no UUID o rol de la ruta desconocido | No |
| `service_unavailable` | 503 | **Recuperable** | Base no disponible, `lock_timeout`/`statement_timeout` (sin cambios respecto de 001) | Sí, con backoff |
| `internal` | 500 | Bug | Violación de un `CHECK` o de `party_phones_normalized_number_key` que el servicio debió atajar; `RoleHasBalanceError` en 003 (inalcanzable con `NoLedgers`) | No |

Ninguna operación de 003 queda aplicada a medias: cada una es una transacción; un `5xx` deja el estado
como estaba.

### 9.2 Propagación

```
store (sqlc/pgx) ──► db.MapError ─────────► errores de party ──────────► party/http.go ─► httpx
  pgx.ErrNoRows      db.ErrNotFound          party.ErrNotFound              404 not_found
   (GetParty, LockParty: un tercero que el cliente nombra por id)
  —                  —                       party.ErrNotFound              404 not_found
   (tercero existente pero no visible para el usuario, DD-5)
  —                  —                       authz.ErrForbidden             403 forbidden
  —                  —                       party.ErrLastRole              409 invalid_state
  —                  —                       party.FieldErrors              422 validation_failed
  —                  —                       party.ErrMalformedChanges      400 malformed_request
  —                  —                       *party.RoleHasBalanceError     (sin mapeo en 003 → 500; 007: 409)
  23505 / 23514      (sin mapeo)             (no se traduce)                500 internal
  resto              como en 001                                            como en 001
```

- El servicio valida **antes** de escribir; los `CHECK` y los índices únicos son la red.
- `party/http.go` no reconoce errores de `platform/db`: lo que su mapa no reconoce lo responde
  `httpx.WriteDBError`, como 001 y 002 (§9.2 de 002).
- "No visible" y "no existe" son el mismo `ErrNotFound`: ninguna capa puede distinguirlos (INV-11).

### 9.3 Errores centinela (firmas)

```go
// internal/party
var (
    ErrNotFound         = errors.New("party: not found")                 // 404: no existe, otra empresa o no visible
    ErrLastRole         = errors.New("party: last active role")          // 409 invalid_state
    ErrMalformedChanges = errors.New("party: malformed changes")         // 400 malformed_request
)

// FieldErrors: ruta del campo (con índices, "phones.0.number") → código de campo del contrato.
// Nunca incluye el valor recibido.
type FieldErrors map[string]string

func (FieldErrors) Error() string

// RoleHasBalanceError lo devuelve RemoveRole cuando RoleBalances informa saldos (desde 007).
// No se escribe nada. En 003 es inalcanzable (NoLedgers) y http.go no lo mapea.
type RoleHasBalanceError struct {
    Role     Role
    Balances []Balance
}

func (*RoleHasBalanceError) Error() string
```

`authz.ErrForbidden` (existente) es el `403` del servicio, como en `settings`.

---

## 10. Seguridad

- **Autenticación**: la de 001 (sesión en cookie, `identity.Authenticate`).
- **Autorización** (A01, el riesgo principal de esta spec): permiso base en el grupo de rutas antes de
  leer el body; reglas por rol del tercero en el servicio con tres funciones puras sobre `authz.Can`
  (INV-6); un tercero oculto responde `404` como uno ajeno. Un **barrido de visibilidad y permisos**
  propio (T-003-B603) recorre las 9 operaciones como Operador con un tercero solo empleado, solo
  socio, solo proveedor, cliente + empleado, cliente + proveedor y solo cliente, y compara cada
  respuesta con la tabla de §8.4 (incluidos: el Operador crea y edita proveedores, pero recibe `403`
  al quitar su rol o archivarlos; la ausencia de `reference_pay` y de roles ocultos en el JSON). Los
  barridos de 001 (otra empresa y permisos) cubren cada ruta nueva.
- **Exposición de datos** (A01/A04): el Operador nunca recibe el dato de referencia del empleado ni
  los roles ocultos; dar de alta un proveedor no le da acceso a su cuenta corriente (007 la protege
  con `party_finances.manage`). `hidden_match_count` revela que un dato existe en un tercero oculto,
  dentro de la misma empresa (P-5, aceptado).
- **CSRF** (DD-30 de 001): `POST /parties/possible-duplicates` no escribe, pero es un `POST`
  autenticado por cookie y queda bajo la protección global de origen cruzado (`403`); la SPA lo usa
  desde el mismo origen.
- **Validación de entrada**: contrato con `additionalProperties: false`; largos en runas sobre lo
  recibido; `NUL` rechazado; enumerados cerrados; teléfonos y documentos con conjunto de caracteres
  cerrado; `amount_cents` entero de 0 a 2^53 − 1.
- **Inyección** (A03): solo sqlc, sin SQL dinámico; los patrones `LIKE` se escapan
  (`EscapeLike`, `ESCAPE '\'`, INV-15) para que un `%` del usuario no se convierta en comodín ni
  degrade la consulta.
- **Datos personales** (Ley 25.326): nombre, documento, teléfonos, email y dirección de personas.
  Aislados por empresa (RLS); `Cache-Control: no-store`; nunca en logs ni en auditoría (INV-9,
  INV-13). En la URL (DD-21): los criterios de duplicados **nunca** (van en el cuerpo de un `POST`,
  requisito D-2); el término de búsqueda `q` sí, con el requisito D-1. El log de request de `httpx`
  registra el patrón de ruta, no la URL ni el cuerpo (verificado en
  `internal/platform/httpx/middleware.go`); T-003-B403 y T-003-B503 lo fijan con una captura del log.
  Retención y supresión: §7 de `data-model.md`.
- **Contenido almacenado**: nombres, etiquetas, direcciones y notas son texto del usuario que se
  muestra en la SPA (React escapa) y, desde 005, en PDF y mensajes de WhatsApp, que deben tratarlo
  como no confiable (S-8 de 002 se extiende a terceros).
- **Enlaces**: `whatsapp_number` solo tiene dígitos (`^[0-9]{8,15}$`), así la UI arma
  `https://wa.me/{n}` sin riesgo de inyectar otra URL.

---

## 11. Estructura de paquetes

```
internal/
├── party/                         # módulo nuevo (DD-1)
│   ├── doc.go
│   ├── rules.go                   # Role, Kind, PayPeriod, Money, ReferencePay; canSee, canManage, canRetire (puro)
│   ├── contact.go                 # Phone, forma exacta y clave de aviso, documento, email, textos; WhatsAppNumber (puro)
│   ├── parties.go                 # Party, Summary, NewParty, Changes, Patch[T]; Create, Get, Update, Archive, Restore
│   ├── roles.go                   # RoleAssignment, RoleData, RoleBalances, NoLedgers, Balance; AssignRole, RemoveRole
│   ├── search.go                  # ListFilter, Page; List (usa textsearch)
│   ├── duplicates.go              # DuplicateProbe, Duplicates; FindPossibleDuplicates
│   ├── service.go                 # Service, NewService, RequestMeta, errores centinela, FieldErrors
│   ├── http.go                    # RegisterRoutes, DTOs, decodificación, mapeo de errores
│   └── store/
│       ├── parties.sql            # lecturas, locks y escrituras de terceros y teléfonos
│       ├── roles.sql              # roles
│       ├── search.sql             # ListParties, duplicados
│       └── (código generado por sqlc)
├── platform/textsearch/           # paquete técnico nuevo (ADR-032): Fold, EscapeLike, Digits
├── authz/                         # + SuppliersManageContact (T-003-B205, §8.2)
├── app/
│   ├── api.go                     # BuildAPIRouter(+ *party.Service)
│   └── routes_parties.go          # grupo con identity.Authenticate → party.RegisterRoutes
└── testsupport/contract/          # Documents suma el contrato de 003
db/migrations/00011_parties.sql
```

Por qué así en Go:

- **Lo puro separado por archivo, no por paquete** (`rules.go`, `contact.go`): las funciones quedan
  sin exportar y se prueban con tests del mismo paquete, sin base.
- **`textsearch` en `platform`**: no sabe qué es un tercero; 004 lo usa para buscar proyectos sin
  importar `party`.
- **La interfaz la declara quien la consume** (`party.RoleBalances`): `party` dice qué necesita de las
  cuentas corrientes; 007 la satisface sin que `party` la importe. Es el mismo patrón que
  `industrytemplate.Seeder` en 001/002.
- **El `db.Tx` explícito en la interfaz** hace visible que la consulta de saldos ocurre dentro de la
  transacción de quitar el rol (ADR-001 §4).
- **Un método en `Phone` (`WhatsAppNumber`)** en lugar de un campo guardado: el valor se deriva, no
  se almacena, y el compilador obliga a pasar por la regla.
- **Tres mapas rol → permiso en lugar de `if role == operator`**: el rol del usuario solo lo conoce
  `authz` (ADR-013); `party` pregunta por capacidades.

### 11.1 Interfaces y tipos que definen las fronteras (firmas)

```go
// ---------- internal/platform/textsearch (ADR-032) ----------
// Fold pasa a minúsculas, lleva las letras latinas con tilde, diéresis o virgulilla a su letra base
// (también ñ → n y ç → c), une espacios repetidos y quita los de los extremos.
func Fold(s string) string
// EscapeLike antepone '\' a '\', '%' y '_' para usar s dentro de un patrón LIKE … ESCAPE '\'.
func EscapeLike(s string) string
// Digits devuelve solo los dígitos ASCII de s, en orden.
func Digits(s string) string

// ---------- internal/authz (T-003-B205, §8.2) ----------
const SuppliersManageContact Permission = "suppliers.manage_contact" // admin y operator

// ---------- internal/party ----------
type Role string      // "customer" | "supplier" | "employee" | "partner"
type Kind string      // "person" | "company"
type PayPeriod string // "hour" | "day" | "week" | "fortnight" | "month"

const (
    RoleCustomer Role = "customer"
    RoleSupplier Role = "supplier"
    RoleEmployee Role = "employee"
    RolePartner  Role = "partner"
)

type Money struct {
    AmountCents int64  // [0, MaxAmountCents]
    Currency    string // "ARS" | "USD"
}
const MaxAmountCents int64 = 1<<53 - 1

type ReferencePay struct {
    Amount Money
    Period PayPeriod
}

type Phone struct {
    Number           string  // como lo escribió el usuario
    NormalizedNumber string  // forma exacta: "+" opcional y 6..15 dígitos (DD-7)
    Label            *string // nil = sin etiqueta
}
// WhatsAppNumber deriva el número internacional para wa.me según DD-7 (con menos de 8 dígitos,
// o si es ambiguo, devuelve false). Toda derivación tiene de 8 a 15 dígitos.
func (p Phone) WhatsAppNumber() (string, bool)

type RoleAssignment struct {
    Role         Role
    ReferencePay *ReferencePay // solo employee y solo si el usuario puede dar de alta ese rol
}

type Party struct {
    ID        uuid.UUID
    Name      string
    Kind      Kind
    TaxID     *string
    Phones    []Phone // posición 1 primero
    Email     *string // en minúsculas, como se guardó
    Address   *string
    Notes     *string
    Roles     []RoleAssignment // solo los visibles para quien pidió, en el orden de Role
    Archived  bool
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Summary struct {
    ID           uuid.UUID
    Name         string
    Kind         Kind
    Roles        []Role // visibles
    PrimaryPhone *Phone
    Email        *string
    Archived     bool
}

type PhoneInput struct {
    Number string  // sin normalizar
    Label  *string
}

type NewParty struct {
    Name                 string
    Kind                 Kind // "" = person
    TaxID                *string
    Phones               []PhoneInput
    Email                *string
    Address              *string
    Notes                *string
    Roles                []Role
    EmployeeReferencePay *ReferencePay
}

// Patch distingue un campo ausente (Set == false) de uno presente, incluido null.
type Patch[T any] struct {
    Set   bool
    Value T
}

type Changes struct { // PATCH /parties/{id}
    Name    Patch[string]       // null → 400 al decodificar
    Kind    Patch[Kind]         // null → 400
    TaxID   Patch[*string]      // null o "" → sin documento
    Phones  Patch[[]PhoneInput] // null → 400; [] vacía la lista
    Email   Patch[*string]
    Address Patch[*string]
    Notes   Patch[*string]
}

type RoleData struct { // cuerpo de PUT /parties/{id}/roles/{role}
    ReferencePay Patch[*ReferencePay] // solo employee; ausente = sin cambios; null = borrar
}

type ListFilter struct {
    Query           string // sin normalizar; el servicio aplica Fold
    Role            *Role
    IncludeArchived bool
    Limit           int // 1..100
    Offset          int // 0..10000
}
type Page struct {
    Items   []Summary
    HasMore bool
}

type MatchField string // "phone" | "email" | "tax_id"
// DuplicateProbe es el cuerpo de POST /parties/possible-duplicates (DD-9, DD-21), sin normalizar.
type DuplicateProbe struct {
    Phones  []string // hasta 5, como se escriben
    Email   *string
    TaxID   *string
    Exclude *uuid.UUID
}
type DuplicateMatch struct {
    Party     Summary
    MatchedOn []MatchField
}
type Duplicates struct {
    Matches          []DuplicateMatch // hasta 10, visibles
    HiddenMatchCount int
}

// ---------- Puerto hacia las cuentas corrientes (ADR-031, DD-16) ----------

// Balance es el saldo de una cuenta corriente en una moneda. Positivo: el tercero nos debe;
// negativo: le debemos (convención del glosario). Nunca cero en NonZeroBalances.
type Balance struct {
    AmountCents int64
    Currency    string
}

// RoleBalances la declara party y la satisface el módulo de cuentas corrientes (spec 007).
// RemoveRole la llama dentro de su transacción, después de LockPartyRole; la implementación lee
// con tx y no abre transacciones propias.
type RoleBalances interface {
    NonZeroBalances(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role Role) ([]Balance, error)
}

// NoLedgers es la implementación de 003: todavía no existen cuentas corrientes, así que nunca
// informa saldos. internal/app la reemplaza por la de 007.
type NoLedgers struct{}

func (NoLedgers) NonZeroBalances(ctx context.Context, tx db.Tx, tenantID, partyID uuid.UUID, role Role) ([]Balance, error)

// ---------- Servicio ----------
type RequestMeta struct {
    IP        netip.Addr
    UserAgent string
}

type Service struct{ /* runner db.TxRunner, audit audit.Recorder, balances RoleBalances, clock clock.Clock, logger *slog.Logger */ }

// NewService entra en pánico con una dependencia nil (como settings.NewService).
func NewService(runner db.TxRunner, recorder audit.Recorder, balances RoleBalances, c clock.Clock, logger *slog.Logger) *Service

func (s *Service) List(ctx context.Context, p authz.Principal, f ListFilter) (Page, error)
func (s *Service) Get(ctx context.Context, p authz.Principal, id uuid.UUID) (Party, error)
// FindPossibleDuplicates es una consulta: no escribe ni audita (DD-21).
func (s *Service) FindPossibleDuplicates(ctx context.Context, p authz.Principal, probe DuplicateProbe) (Duplicates, error)
func (s *Service) Create(ctx context.Context, p authz.Principal, in NewParty, meta RequestMeta) (Party, error)
func (s *Service) Update(ctx context.Context, p authz.Principal, id uuid.UUID, ch Changes, meta RequestMeta) (Party, error)
func (s *Service) Archive(ctx context.Context, p authz.Principal, id uuid.UUID, meta RequestMeta) (Party, error)
func (s *Service) Restore(ctx context.Context, p authz.Principal, id uuid.UUID, meta RequestMeta) (Party, error)
func (s *Service) AssignRole(ctx context.Context, p authz.Principal, id uuid.UUID, role Role, data RoleData, meta RequestMeta) (Party, error)
func (s *Service) RemoveRole(ctx context.Context, p authz.Principal, id uuid.UUID, role Role, meta RequestMeta) error

// RegisterRoutes registra las rutas de §8.1 dentro de un grupo que ya tiene identity.Authenticate;
// agrupa todas con authz.RequirePermission(authz.CustomersManage).
func RegisterRoutes(r chi.Router, s *Service, logger *slog.Logger)

// ---------- internal/app ----------
func BuildAPIRouter(users *identity.Service, companies *tenant.Service, configuration *settings.Service,
    parties *party.Service, c clock.Clock, logger *slog.Logger) chi.Router
func RegisterPartyRoutes(r chi.Router, users *identity.Service, parties *party.Service, logger *slog.Logger)

// ---------- internal/testsupport/contract (DD-13) ----------
var Documents = []string{
    "specs/001-empresas-usuarios/contracts/openapi.yaml",
    "specs/002-configuracion/contracts/openapi.yaml",
    "specs/003-terceros/contracts/openapi.yaml",
}
```

Funciones puras sin exportar (firmas; las prueba T-003-B301):

```go
func seePermission(r Role) authz.Permission    // 003/DD-5: ver el rol
func managePermission(r Role) authz.Permission // 003/DD-5: dar de alta el rol y editar el contacto a través de él
func retirePermission(r Role) authz.Permission // 003/DD-5: quitar el rol, archivar o restaurar
func canSee(user authz.Role, r Role) bool
func canManage(user authz.Role, r Role) bool
func canRetire(user authz.Role, r Role) bool
// normalizePhone valida el texto (caracteres admitidos, 6..15 dígitos) y devuelve el número sin
// espacios en los extremos y su forma exacta ("+" opcional + dígitos).
func normalizePhone(raw string) (number, normalized string, fieldCode string)
func phoneMatchKey(normalized string) string // últimos 8 dígitos o todos; ≡ columna generada match_key (INV-12)
func normalizeTaxID(raw string) (digits string, fieldCode string)
func documentKey(taxID string) string        // ≡ columna generada document_key (INV-12)
func normalizeEmail(raw string) (email string, fieldCode string) // minúsculas; email_search = textsearch.Fold(email)
func numericQuery(q string) (digits string, ok bool) // ≥ 3 dígitos y solo separadores (DD-6)
```

### 11.2 Queries con lock

Todas con `tenant_id` explícito (INV-04 de 001):

| Query | Archivo | Modo | Uso |
|---|---|---|---|
| `LockParty` | `party/store/parties.sql` | `FOR NO KEY UPDATE` sobre `parties` | Primera sentencia de editar, archivar, restaurar, asignar y quitar roles |
| `LockPartyRole` | `party/store/roles.sql` | `FOR NO KEY UPDATE` sobre `party_roles` | Después de `LockParty`, al quitar un rol y al cambiar sus datos; antes de `RoleBalances` (INV-14). Es el lock que 007 tiene que tomar antes de mover un saldo |

`ActivatePartyRole` (`INSERT … ON CONFLICT … DO UPDATE`) bloquea la fila existente como parte del
`UPDATE`; corre después de `LockParty`, así que no compite con otra escritura del tercero. La regla de
`rowlocks_test` acepta `ON CONFLICT … DO UPDATE` (no es un `FOR UPDATE` explícito); si la regla lo
rechazara, se agrega a sus excepciones con este motivo (T-003-B103).

---

## 12. Observabilidad y operación

### 12.1 Qué se registra

- **Logs de request**: los de 001 (`route` con el patrón chi, `status`, `duration_ms`, `tenant_id`,
  `user_id`), sin *query string* ni cuerpo. `party` **no agrega líneas de log** (INV-13): la traza de
  negocio es la auditoría.
- **Auditoría**: cada escritura (catálogo en `data-model.md` §6). La consulta de duplicados no audita.
- **Métricas**: ninguna nueva. La duración de `GET /parties` (búsqueda) se observa en el log de request
  por `route`.

### 12.2 Runbook: señal → qué mirar primero

| Señal | Causa probable | Qué mirar / hacer |
|---|---|---|
| Sube `duration_ms` de `GET /parties` en una empresa | La empresa superó el volumen supuesto (S-1) o falta el índice `parties_search_name_idx` | `SELECT count(*) FROM app.parties` como el rol de esa empresa; `EXPLAIN` de `ListParties` (debe usar el índice por `tenant_id`); comparar con el resultado de T-003-B801. Si el volumen lo justifica, la salida es `pg_trgm` (ADR-032 §6) con un ADR nuevo |
| `500` con `23505` en `party_phones_normalized_number_key` | El servicio dejó pasar dos teléfonos con la misma forma exacta en un tercero (bug) | Log del request (`err` con el nombre del índice); test que falta en T-003-B301 |
| `500` con `23514` en una escritura de terceros | El servicio dejó pasar algo que la base rechaza (bug): p. ej. un documento de 9 dígitos, un `email_search` sin `email`, o un dato de referencia en un rol que no es `employee` | `err` con el nombre del `CHECK` |
| `409 invalid_state` reiterado al quitar roles | Comportamiento esperado (INV-1): el usuario intenta dejar un tercero sin roles | Nada; la UI sugiere archivar |
| Un Operador reporta que "desapareció" un tercero | Le quitó el rol de cliente a un tercero que además es empleado o socio (DD-5) | Auditoría: `party.role_removed {role: customer}` del tercero; un Administrador puede reasignarlo |
| Un Operador no puede quitar el rol de proveedor ni archivar a un proveedor que cargó | Comportamiento esperado (P-1): retirar un proveedor es del Administrador | Nada; un Administrador lo hace |
| Aparece un nombre, teléfono o documento en un registro de accesos, de un proxy o de *tracing* | Un componente registra el *query string* de `/api/v1/parties` (D-1 incumplido) o el cuerpo de `POST /parties/possible-duplicates` (D-2 incumplido) | Desactivar ese registro en el componente, borrar lo registrado según la política de retención, repetir la verificación de D-1 y D-2 (§12.3) |

### 12.3 Operación y requisitos de despliegue D-1 y D-2

No hay tareas periódicas, archivos, roles de base ni configuración nuevos. La migración `00011` crea
las tablas sin *backfill*.

Dos requisitos de despliegue (DD-21; reemplazan al supuesto S-7 de la primera versión) son condición
para habilitar las rutas de terceros en un entorno con datos reales. Valen para **cada** componente
de la cadena: servidor de la aplicación, proxy inverso o balanceador, CDN, *tracing* o APM, y
registros de acceso del proveedor.

- **D-1 (URL)**: ningún componente registra el *query string* de las rutas bajo
  `/api/v1/parties`.
- **D-2 (cuerpos)**: ningún componente registra el cuerpo de las rutas de terceros que reciben datos
  personales: `POST /api/v1/parties`, `PATCH /api/v1/parties/{partyId}`,
  `PUT /api/v1/parties/{partyId}/roles/{role}` y `POST /api/v1/parties/possible-duplicates`.

**Verificación por canario** (antes de habilitar un entorno y después de cambiar cualquier componente
de la cadena), con una sesión de prueba de ese entorno:

1. D-1: `GET /api/v1/parties?q=<canario-url>`, con un valor único (p. ej. `d1-canary-<fecha>`).
2. D-2: un cuerpo de valores reconocibles y únicos (valores inventados, sin datos reales) en **cada**
   ruta de D-2: `POST /api/v1/parties/possible-duplicates` con
   `{"phones": ["+99 <canario-teléfono>"], "email": "d2-canary-<fecha>@example.test",
   "tax_id": "<canario-documento>"}`; `POST /api/v1/parties` que crea un tercero de prueba con
   otros valores canario (nombre, teléfono, email, documento, dirección y notas); `PATCH` de ese
   tercero con valores canario nuevos; y `PUT …/roles/employee` con un dato de referencia canario.
   El tercero de prueba se archiva al terminar.
3. Buscar **cada** canario en los registros de **cada** componente durante su ventana de retención.
   Resultado esperado: cero apariciones de cualquiera de los canarios.
4. Anotar fecha, entorno, componentes revisados y resultado en el documento de operación del
   despliegue (lo crea T-003-B902).

- **Servidor de la aplicación**: ya cumple los dos (el log de request registra el patrón de ruta, no
  la URL ni el cuerpo). Lo fijan automáticamente las capturas de log de T-003-B403 (D-1) y T-003-B503
  (D-2).
- **Hoy**: el repositorio no tiene proxy inverso ni *tracing* configurados (solo `compose.yaml` de
  desarrollo); la verificación vale para el servidor y se repite cuando se agregue cualquier
  componente.

---

## 13. Performance

| Operación | Target (servidor, p95) | Cómo |
|---|---|---|
| `GET /parties` con y sin `q` (búsqueda) | **< 100 ms** con 10.000 terceros y 20.000 teléfonos en la empresa | Recorrido acotado por `parties_search_name_idx`; tres consultas por página (lista, roles, teléfono principal); **compuerta T-003-B801**: la consulta `ListParties` con 10.000 terceros tiene p95 ≤ 50 ms en la base (texto y números, con y sin coincidencias) |
| `POST /parties/possible-duplicates` | < 50 ms | Índices `(tenant_id, match_key)`, `(tenant_id, email)`, `(tenant_id, document_key)` |
| `GET /parties/{id}` | < 50 ms | Tres lecturas por clave |
| Escrituras | < 100 ms | Una transacción corta; un lock de fila por tercero |
| SC-001 (alta desde el celular < 30 s) | Un solo pedido de alta; búsqueda inmediata | Escenario por la API en T-003-B901; la medición en el celular la hace el frontend |

Si la compuerta de T-003-B801 falla, la fase se detiene: la salida es un índice GIN `pg_trgm` sobre
`search_name` y `email_search` (y sobre `party_phones.normalized_number`), que vuelve al arquitecto
como ADR nuevo con la aprobación del usuario.

### 13.1 Resultado de la compuerta T-003-B801 (medida el 2026-12-08)

**Decisión: la regla se cumple, la compuerta pasa y no se aplica la salida `pg_trgm`.** No se cambió ningún índice ni consulta.

Cómo se midió (`TestPartySearchGate`, build tag `bench`, `internal/testsupport/perfbench`; fuera de `make check`):
PostgreSQL 18.6 en contenedor (la imagen fijada de T-B910), una empresa con 10.000 terceros y 20.000 teléfonos más 50
empresas con 2.000 terceros y 4.000 teléfonos cada una (110.000 y 220.000 en total), `VACUUM (ANALYZE)` después de
cargar; las consultas, como el rol de la empresa (RLS) y con el servicio real (`party.Service`); 20 llamadas de
calentamiento y 200 medidas por término, `limit` 20 (la consulta pide 21 filas). Los tiempos de "servicio" son la
llamada completa a `List` o a `FindPossibleDuplicates` (transacción, `SET ROLE` y las sentencias); los de "sentencia",
solo la consulta `ListParties` o las tres de duplicados. La regla se aplicó sobre el servicio, que es lo más estricto.
Corrida 1 (carga `uptime` de 1,69 a 1,82 durante toda la corrida; ninguna superó 6, así que nada se repitió):

| Medición | Coincidencias | Servicio p50 / p95 (ms) | Sentencia p50 / p95 (ms) | Umbral p95 | Primer índice del `EXPLAIN` |
|---|---:|---|---|---:|---|
| M-1 `mar` (muchas coincidencias) | 2.733 | 8,5 / 10,2 | 6,2 / 7,2 | 50 | `party_roles_active_role_idx` `(tenant_id, role, party_id)` |
| M-1 `zzqx` (sin coincidencias) | 0 | 3,9 / 4,2 | 2,9 / 3,0 | 50 | `party_roles_active_role_idx` |
| M-1 `4567` (4 dígitos) | 11 | 10,9 / 12,1 | 8,9 / 9,4 | 50 | `parties_tenant_id_id_key` `(tenant_id, id)` (bitmap) |
| M-1 `m` (prefijo de una letra) | 7.511 | 11,0 / 12,9 | 8,9 / 9,7 | 50 | `parties_tenant_id_id_key` (bitmap) |
| M-2 duplicados (5 teléfonos, email y documento) | — | 3,8 / 4,1 | 2,2 / 2,4 | 20 | `party_phones_match_key_idx`, `parties_email_idx`, `parties_document_key_idx` `(tenant_id, …)` |

Las corridas 2, 3 y 4 (las mismas condiciones, empresas nuevas cada vez) dieron el mismo veredicto. Servicio p95 en ms
(carga `uptime` de la corrida entre paréntesis):

| Corrida (carga) | `mar` | `zzqx` | `4567` | `m` | M-2 |
|---|---:|---:|---:|---:|---:|
| 1 (1,69–1,82) | 10,2 | 4,2 | 12,1 | 12,9 | 4,1 |
| 2 (1,45–1,83) | 9,9 | 4,2 | **41,7** | 13,2 | 6,0 |
| 3 (3,00–3,08) | 11,8 | 5,0 | 12,8 | 13,7 | 5,5 |
| 4 (2,59–2,79) | 9,8 | 4,7 | **45,1** | 12,5 | 5,1 |

`EXPLAIN (ANALYZE, BUFFERS)` de cada término, tal como lo envió el servicio, en
[`evidencia/t-003-b801/`](evidencia/t-003-b801/) (`run1` a `run4`: `explain-*.txt`, `results.json`, `log.txt`; las trazas
`trace-*.csv` quedaron fuera del repo). Resumen de la corrida 1:

- `mar`, `zzqx`: `Hash Right Semi Join` de los roles activos (índice `party_roles_active_role_idx` con `tenant_id` y `role`) con
  los terceros de la empresa (`Bitmap Index Scan` por `parties_tenant_id_id_key` y filtro `LIKE` sobre las filas de la
  empresa: 10.000 leídas); orden `top-N heapsort`. 406 y 281 *buffers* leídos, todos en caché.
- `4567`: igual, con el filtro numérico (`tax_id` y un `SubPlan` hasheado de `party_phones` por
  `party_phones_normalized_number_key`, con `tenant_id` primero); 573 *buffers*.
- `m`: `Hash Semi Join` con el mismo recorrido; 406 *buffers*.
- M-2: tres `Index Scan` con `tenant_id` primero (`party_phones_match_key_idx` y unión por clave, `parties_email_idx`,
  `parties_document_key_idx`); 0,08 a 0,11 ms de ejecución.

Condiciones de la regla: M-1 con p95 ≤ 50 ms en los cuatro términos (peor caso 45,1 ms); M-2 p95 ≤ 20 ms (peor caso
6,0 ms); todos los `EXPLAIN` empiezan por un índice cuya primera columna es `tenant_id`. Las cuatro corridas se hicieron con
carga baja (≤ 3,1).

**Observaciones que el diseño no esperaba (no cambian el veredicto):**
1. **El plan del término numérico no es estable.** En las corridas 2 y 4, el `EXPLAIN` de `4567` cambió a un `Nested Loop`
   que recorre los 9.677 roles activos y busca cada tercero por `parties_pkey` con un `SubPlan` de teléfonos por fila
   (66.981 *buffers*, 38,7 y 36,9 ms de ejecución) en lugar del `Hash Semi Join` de 7,3 ms de las corridas 1 y 3; el p95 del
   servicio sube a 41,7 y 45,1 ms, a 5 ms del umbral. Con los mismos datos y otros ids se eligió un plan o el otro; la causa probable es la
   muestra de `ANALYZE` y la estimación de 1 fila de `LIKE '%…%'` (no se verificó). Con una empresa más grande que S-1 este término es el primero que
   pasaría de 50 ms.
2. Ningún plan usa `parties_search_name_idx` (`(tenant_id, search_name, id)`): con `ORDER BY` por una expresión y un filtro
   por contenido, el recorrido por empresa se hace por `parties_tenant_id_id_key` y ordena con `top-N`. La cota de costo
   es la de la empresa (10.000 filas), como dice DD-6; el índice de nombre no aporta a esta consulta.

Estas dos observaciones quedan para el usuario y el arquitecto (por ejemplo, vigilar `4567` en el runbook de §12.2);
esta tarea no toma ninguna decisión sobre índices ni consultas.

---

## 14. Supuestos y preguntas

### 14.1 Supuestos

No son decisiones del usuario sino verificaciones.

| ID | Supuesto | Cómo se verifica | Impacto si es falso |
|---|---|---|---|
| S-1 | Por empresa: ≤ ~10.000 terceros, ≤ 5 teléfonos cada uno | Conversación con el primer cliente; compuerta T-003-B801 con ese volumen | `pg_trgm` (ADR-032 §6) |
| S-2 | Las empresas operan en Argentina: un teléfono sin `+` es argentino; documentos DNI/CUIT/CUIL | — (alcance del producto) | Un número de otro país sin `+` daría un `whatsapp_number` equivocado; habría que pedir el `+` o agregar el país de la empresa |
| S-3 | No hay terceros en producción que migrar | Estado de producción (P-1 de 001 abierta) | Una migración de datos aparte |
| S-4 | sqlc v1.31.1 lee columnas generadas (`GENERATED ALWAYS AS … STORED`) de la migración y no las incluye en los parámetros de `INSERT` | T-003-B102 (`make generate`) | Respaldo: columnas comunes escritas por el servicio con `CHECK (match_key = right(replace(normalized_number, '+', ''), 8))` y el equivalente para `document_key` |
| S-5 | La regla de `rowlocks_test` no confunde `INSERT … ON CONFLICT … DO UPDATE` con un `FOR UPDATE` | T-003-B103 | Excepción declarada en la regla, con el motivo de §11.2 |
| S-6 | *Corregido en la práctica*: chi resuelve el segmento estático `possible-duplicates` antes que `{partyId}` solo para `POST`. Sin el middleware `postOnlyPossibleDuplicates` de `internal/party/http.go` (PR #101), un `GET` a esa ruta caería en `GET /parties/{partyId}` y daría `404`; con el middleware, la ruta vigente responde `405` con `Allow: POST` | Test de rutas en T-003-B503 | Mover la ruta a `/party-duplicates` (cambio de contrato antes de publicarlo) |
| S-7 | *Reemplazado* por los requisitos de despliegue D-1 y D-2 (§12.3, DD-21): ya no es un supuesto sino una condición verificable para habilitar las rutas | — | — |
| S-8 | Los textos de terceros se tratan como no confiables en los PDF y mensajes de 005 (como S-8 de 002) | Plan de 005 | Inyección de contenido en el PDF |
| S-9 | Ningún test ni código existente fuera de `authz` fija la lista exacta de permisos de `/me` (aparte de `TestPermissionMatrixAndContract`) | T-003-B204 (búsqueda en los tests de `internal/app` y `web`) | Actualizar esas listas en la misma rama |

### 14.2 Preguntas (resueltas el 2026-12-04)

El usuario aprobó P-2 a P-12 con la opción recomendada y P-1 con una variante propia. Están
incorporadas al cuerpo de [`spec.md`](spec.md) y registradas en su sesión de clarificaciones del
2026-12-04.

| ID | Pregunta | Respuesta aprobada |
|---|---|---|
| **P-1** | Qué ve y hace el Operador según el rol del tercero | **Variante del usuario**: ve clientes y proveedores (solo esos roles); no ve empleados ni socios. Clientes: los crea, edita, agrega o quita el rol, archiva o restaura los que solo son clientes. Proveedores: los crea, edita su contacto y suma el rol a un tercero que ve; **no** quita el rol ni archiva o restaura un tercero que lo tenga; no ve su cuenta corriente. Implementación: tres niveles por rol (DD-5) y el permiso nuevo `suppliers.manage_contact` en la matriz de 001 (§8.2) |
| **P-2** | Datos mínimos | Nombre + teléfono o email para todos (A) |
| **P-3** | Teléfonos | Hasta 5, etiqueta libre, principal = el primero, únicos por forma exacta, WhatsApp con 8 dígitos o más y sin ambigüedad (A) |
| **P-4** | Documento | 7/8/11 dígitos, sin verificar el dígito verificador (A) |
| **P-5** | Posibles duplicados | Últimos 8 dígitos (o el número completo si tiene 6 o 7), email, DNI en CUIT; con archivados; ocultos contados (A) |
| **P-6** | Búsqueda | Contenido, sin mayúsculas ni acentos en nombre y email, números en teléfonos y documentos (A) |
| **P-7** | Archivar en vez de eliminar | Solo archivar; con saldo se permite; quien puede retirar todos los roles (A) |
| **P-8** | Quitar un rol | Lógico, reactivable, ≥ 1 rol, bloqueado con saldo desde 007 (A) |
| **P-9** | Ficha antes de 004 y 007 | Sin secciones hasta que existan (A) |
| **P-10** | Dato de referencia del empleado | `Money` + período (A) |
| **P-11** | FR-003 y saldos por rol | Quedan como referencia; se verifican en 007 (A) |
| **P-12** | Orden y forma de las historias | Por prioridad, con Historia 5 (A) |

---

## 15. Riesgos

| ID | Riesgo | Prob. | Impacto | Mitigación |
|---|---|:---:|:---:|---|
| R-1 | Una regla de visibilidad o de nivel de permiso olvidada en alguna operación expone empleados o socios al Operador, o le deja retirar un proveedor | Media | **Alto** (datos laborales y de socios; retiro de proveedores) | Tres funciones puras para todas las operaciones (INV-6); barrido de visibilidad y permisos de las 9 operaciones contra la tabla de §8.4 (T-003-B603), con mutaciones que lo hacen fallar |
| R-2 | La búsqueda por contenido no alcanza el target con una empresa grande | Baja (S-1) | Medio | Compuerta T-003-B801 antes de cerrar; salida `pg_trgm` definida (ADR-032); **medida el 2026-12-08: pasa** (peor p95 de 45,1 ms contra 50; el término numérico cambia de plan entre corridas, §13.1) |
| R-3 | 007 mueve saldos sin tomar `LockPartyRole` y un rol se quita con saldo | Media | Alto (principio IV) | ADR-031 §4 lo deja como compromiso de 007; INV-7 e INV-14; la matriz de mantenimiento obliga a 007 a revisarlos; 007 hereda el test de concurrencia de T-003-B601 con su implementación real |
| R-4 | La regla de WhatsApp deriva un número equivocado (p. ej. un fijo de otra provincia escrito con 10 dígitos que no tiene WhatsApp) | Media | Bajo | WhatsApp solo abre una conversación; el usuario ve el número. La regla vive en una función pura con tabla de casos (T-003-B301); cambiarla no exige migrar |
| R-5 | Falsos positivos de duplicados por la regla de 8 dígitos o del DNI dentro de un CUIT de empresa | Media | Bajo | Es un aviso que no bloquea; `matched_on` dice qué coincidió; la unicidad usa la forma exacta, no la clave de aviso |
| R-6 | Cambiar `textsearch.Fold` deja `search_name` y `email_search` desactualizados en las filas existentes | Baja | Medio | ADR-032: cambiarla exige una tarea que recalcule; la matriz de mantenimiento lo recuerda |
| R-7 | Cambios mecánicos en muchos tests (`BuildAPIRouter`) y en la mutación del guard de `crm serve` | Alta | Bajo | Una sola tarea los concentra (T-003-B203), como T-002-B205 |
| R-8 | Pedido de supresión de datos personales de un tercero | Baja | Medio | Fuera del MVP (P-7); ADR-031 §6 deja el camino (anonimización con ADR nuevo) |
| R-9 | Un `operationId` queda en `pendingOperations` sin ruta | Baja | Medio | La Fase 9 exige la lista vacía (T-003-B901) |
| R-10 | Un Operador quita el rol de cliente a un tercero que además es empleado y luego no lo encuentra | Baja | Bajo | Comportamiento correcto de P-1; queda en la auditoría (runbook §12.2); la UI puede advertir antes de quitar el último rol visible |
| R-11 | Un componente del despliegue (proxy, *tracing*, registro de accesos) registra el término de búsqueda `q` o el cuerpo de la consulta de duplicados con datos personales | Media | Medio | Requisitos D-1 y D-2 con verificación por canario en cada entorno (§12.3); fila del runbook |
| R-12 | El cambio del contrato de 001 (v0.7.0) deja viejos los tipos generados del frontend y `make web-check` falla | Alta (a propósito) | Bajo | La regeneración (`npm run gen:api`) va en la misma rama que T-003-B205; el checkpoint de la Fase 2 exige `make check-all` |
| R-13 | Un Operador suma el rol de proveedor por error y no puede quitarlo | Media | Bajo | Comportamiento aprobado (P-1); un Administrador lo quita; la UI puede pedir confirmación antes de sumar el rol |

---

## 16. Matriz de mantenimiento (documentación viva)

La actualización de la documentación va **en el mismo cambio** que el código.

| Cuando cambies… | También tenés que actualizar… |
|---|---|
| Un endpoint de terceros (ruta, payload, código) | `contracts/openapi.yaml` de 003 (versión) + §8 + las filas de aislamiento y permisos (T-B801/T-B802 de 001) + el barrido de visibilidad (T-003-B603) + `ui.md` de 003 |
| Qué datos personales viajan en una URL o en un cuerpo (parámetros de query o campos nuevos en rutas de 003) | DD-21 + los requisitos D-1/D-2 (§12.3) y su verificación + `data-model.md` §7 |
| Un componente de la cadena de despliegue (proxy, *tracing*, CDN) | Repetir la verificación de D-1 y D-2 (§12.3) y anotarla |
| Los niveles de permiso por rol del tercero (`seePermission`, `managePermission`, `retirePermission`) | Spec (P-1, con aprobación) + DD-5 + §8.4 + descripción del contrato de 003 + T-003-B301 y T-003-B603 |
| Un permiso de la matriz (p. ej. `suppliers.manage_contact`) | FR-007 de la spec de 001 + `internal/authz` y su test + contrato de 001 (`Permission`, versión *minor* si se agrega un valor) + tipos generados del frontend + `docs/diagramas/07-permisos.html` y `manifest.json` (ADR-013) |
| La normalización de búsqueda (`textsearch.Fold`) | ADR-032 + una tarea que recalcule `search_name` y `email_search` de todas las empresas + T-003-B301 + 004 si ya la usa |
| La forma exacta del teléfono, la clave de aviso o la regla de WhatsApp | DD-7 + spec (P-3/P-5) + columna generada `match_key` (migración nueva) y `phoneMatchKey` juntas (INV-12) + `normalizePhone` + T-003-B301 + el patrón de `whatsapp_number` del contrato |
| La normalización del documento o `document_key` | DD-8 + columna generada (migración) y `documentKey` juntas (INV-12) + T-003-B101 |
| El modelo de datos de terceros | `data-model.md` + migración nueva + `fixture.CompanyInserters` + listas de T-B107/T-B110 de 001 |
| Un lock nuevo sobre `parties` o `party_roles` | INV-7 + ADR-031 §4 + regla de `rowlocks_test` |
| `RoleBalances` o el orden de quitar un rol | ADR-031 + DD-16 + INV-14 + T-003-B601 + el plan de 007 |
| El catálogo de acciones de auditoría | `data-model.md` §6 + INV-9 + el test de la operación |
| La lista de contratos que valida el backend | `contract.Documents` + DD-13 + `web/redocly.yaml` (frontend) |
| Una spec que consume terceros (004 a 010) | §4.6 de este plan (marcar como resuelto) + su propio plan |
| Un término nuevo | `docs/glosario.md` |

---

## 17. Términos para el glosario

Aplicados en `docs/glosario.md` con el PR #91 (y aprobados con la spec).

| Término (ES) | Código (EN) | Definición |
|---|---|---|
| Rol de tercero | `PartyRole` | Cliente, proveedor, empleado o socio que cumple un tercero. Se quita y se vuelve a asignar sin perder su historia; un tercero tiene siempre al menos uno. |
| Tipo de tercero | `PartyKind` | Persona o empresa. |
| Documento | `TaxID` | CUIT, CUIL o DNI de un tercero, guardado solo con sus números. |
| Teléfono principal | `PartyPhone` (posición 1) | El primero de los teléfonos de un tercero; el que se usa para WhatsApp. |
| Posible duplicado | `PossibleDuplicate` | Otro tercero con el mismo teléfono (últimos 8 números, o el número completo si tiene menos), email o documento. Se avisa; no impide guardar. |
| Dato de referencia del empleado | `ReferencePay` | Importe, moneda y período (hora, día, semana, quincena, mes) acordados con un empleado, como ayuda para cargar cargos. No genera movimientos. |
| Archivar (ampliación) | `Archive` | También aplica a terceros: deja de ofrecerlos sin borrarlos; se pueden restaurar. |

---

## 18. Hallazgos al leer el repositorio

1. `docs/glosario.md` definía "Archivar" solo para categorías e ítems de catálogo; con 003 aplica
   también a terceros (edición aplicada en el PR #91).
2. La matriz de permisos de 001 dice "Proveedores: datos de contacto" sin aclarar si incluye el alta;
   el código lo modelaba como lectura (`suppliers.view_contact`). **Resuelto** (P-1, variante del
   usuario): el Operador da de alta y edita proveedores con un permiso nuevo,
   `suppliers.manage_contact`; la fila de FR-007 de 001 se aclara (§8.2).
3. La spec 007 no menciona el dato de referencia del empleado de FR-008 de 003 (P-10: queda para su
   refinamiento).
4. La spec 006 (FR-002) permite un tercero opcional en un movimiento de caja, mientras el modelo de
   dominio describe el "gasto directo" como "sin tercero con cuenta corriente". No es una
   contradicción para 003 (el FK previsto es a `parties`, sin rol), pero 006 tendrá que aclarar qué
   significa ese tercero.
5. El test de rutas contra el contrato ya no tiene `pendingOperations` (002 la eliminó al cerrar,
   T-002-B801); 003 la reintroduce para sus 9 operaciones (DD-13).
6. `docs/modelo-dominio.md` no tiene una sección de terceros: el diagrama ya muestra
   `Party → PartyRole → PartyLedger`. T-003-B902 agrega una sección corta (roles, archivo, saldo al
   quitar un rol).
7. (Revisión 1 del PR #91, Codex) Cinco inconsistencias internas del primer diseño, resueltas por
   decisión del usuario: teléfonos de 6 o 7 dígitos fuera del aviso; unicidad por la clave heurística
   de 8 dígitos; `whatsapp_number` fuera del patrón con números cortos internacionales; email sin
   búsqueda sin acentos; criterios de duplicados en la URL.
8. (Revisión 2 del PR #91, Codex) La verificación de despliegue cubría solo la URL; con los criterios
   de duplicados en el cuerpo de un `POST`, faltaba verificar que ningún componente registre cuerpos.
   Resuelto con el requisito D-2 (§12.3) y su paso en T-003-B902.
9. `web/scripts/check-generated.mjs` falla si los tipos generados del frontend quedan viejos: todo
   cambio del contrato de 001 (como la v0.7.0) va con la regeneración en la misma rama (R-12).

### Integración aprobada con 004 (2026-12-09)

RoleUsage agrega protección de trabajos no archivados a RemoveRole customer, después del lock y RoleBalances, sin locks ajenos ni imports party→project. No altera el puerto ni protocolo de ADR-031 Accepted. Constructor/composición reciben el proveedor de uso cuando 004 exista; instalación que falla no se degrada a sin uso. Error de uso 409 invalid_state ya disponible; no agrega ErrorCode. Archivo de terceros conserva 003 P-7 y permisos. La referencia de §4.6 se actualiza a NO KEY UPDATE, concordante con INV-7 y código real. Diseño aprobado; implementación/test real pendiente 004 fase 2 (B203/B204), regresión con libro en fase 7 (B703/B704).
