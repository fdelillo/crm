# Plan técnico (backend): Cuentas de dinero

**Spec**: [spec.md](spec.md) · **Fecha**: 2026-12-17 · **Autor**: backend-architect
**Estado**: Aprobado por el usuario (2026-12-19), junto con 007. P-1…P-6 A son decisiones
registradas en la sesión 2026-12-18 de spec.md; ADR-042…044 están Accepted. El
2026-12-19 se incorporaron los deltas de integración de 007 y la revisión 2.
Sin implementación: se hace por fases según tasks.md.

## 1. Constitution Check

| Principio | Estado y evidencia |
|---|---|
| I. Simplicidad | ✅ Caja en el monolito, una acción monetaria por pedido, sin contabilidad formal, colas financieras, caché de saldos ni servicio adicional. Foto posterior no duplica el gasto. |
| II. Configuración genérica | ✅ Categorías/monedas/nombres existentes, sin reglas por rubro. Caja efectivo en moneda base al alta. |
| III. Aislamiento | ✅ tenant_id en cada tabla/consulta; FK compuestas, FORCE RLS y rol de empresa. Barridos DB/HTTP/S3 reales previstos. |
| IV. Integridad del dinero | ✅ int64 + moneda, rango ADR-029, ambos importes originales, sin float/tasa guardada; saldo derivado, tombstone único e InTx completo. |
| V. SDD | ✅ P-1…P-6 A resueltas el 2026-12-18; spec, plan y ADR-042…044 aprobados por el usuario el 2026-12-19. Sin excepción constitucional. |
| VI. Tests primero | ✅ Cada fase lleva [T] Red/Green/Refactor y prueba de sus invariantes. SQL/locks reales; contrato canónico validado por borde. |
| VII. Mobile-first | ✅ JSON acotado, paginación y selector reducido; SC-001 requiere frontend posterior. Sin offline. |
| Stack/convenciones | ✅ Go/REST/PostgreSQL/React-TypeScript/OpenAPI/S3; monolito, docs ES/código EN, fechas UTC para instantes. |

No se solicita excepción constitucional. La tasa implícita es
solo visual: ni tabla, payload persistido, auditoría, huella retenida o log la guardan.

## 2. Contexto técnico

Brownfield sobre main `58fbdcd`, rama documental `docs/006-money-accounts-design`.
PR #119 (`985a92c`) y el diseño 004 son referencia de estructura y profundidad.
001–003 y el núcleo operativo 004 existen; 005–010 son diseños/borradores. 005 en
`origin/docs/005-quotes-design` propone puertos consumidores provisionales: no
constituyen contrato aprobado de 007 ni cambian este diseño por autoridad propia.
El diseño de 007 (rama `docs/007-party-accounts-design`) se aprobó junto con este;
sus deltas a 006 se evaluaron uno por uno (research, «Deltas de integración de 007»).

Stack abierto en go.mod: módulo github.com/fdelillo/crm, Go 1.27/toolchain 1.27.5,
chi 5.3.2, pgx 5.11.0, goose 3.28.0, minio-go 7.3.0, sqlc por tools.mod,
testing nativo/libopenapi. PostgreSQL 18 de README/fixtures. No nueva dependencia.
Makefile fija versión y `make check` = lint + unitarias -race + integración -race.

| Evidencia leída | Qué existe y qué exige el cambio |
|---|---|
| internal/settings/seeder.go, industrytemplate/catalog.go, tenant/service.go y cmd/crm/serve.go | Seed(ctx, tx, tenant, template) participa en el registro, cuatro escrituras de configuración. No crea cuentas ni recibe moneda. Se amplía el contrato con SeedInput (TenantID, Template, BaseCurrency) construido por Register; app compone settings y cash antes de construir tenant.Service. No depende del servicio que se está construyendo ni supone ARS. |
| internal/settings/categories.go/references.go y migración 00010_company_configuration.sql | Category income/expense y tipo inmutable, cinco system_keys, archivo lógico y claves únicas. Hay referencias InTx de etapas, **no** de categorías financieras; se proponen nuevas firmas. |
| internal/project/project.go/links.go/http_financial.go | FinanceSnapshot real solo tiene Balance; Finance/Costs unavailable, CommercialLinks real y NoCommercialLinks explícito. No existen snapshot completo de costos ni ApplyQuoteApprovalInTx. `opening/void` y `adjustments/{adjustmentId}/void` ya están registradas con projects.manage + movements.void: son la ruta propia del dueño project. |
| internal/project/update.go y plan 004 DD-4/5 | LockProject y guarda histórica. Una imputación de 006 debe bloquear cambio de identidad aun anulada, sin activar resumen financiero de 007. |
| internal/platform/db/db.go | SET LOCAL rol ligado, db.Tx sin Commit, callback nunca reintentado tras comenzar; no expone clasificación fiable de COMMIT incierto. Reconciliar por comando. |
| internal/authz/authz.go | Matriz única de 16 permisos; Operador tiene customer_receipts.create/balances.view, no money_accounts.manage, party_finances.manage ni movements.void. RequirePermission recibe un solo permiso; no hay variante «cualquiera de». |
| internal/party/references.go/roles.go | NO KEY UPDATE y orden party → role; no importar store ni quitar RoleBalances cuando llegue 007. |
| internal/testsupport/queryrules/rowlocks_test.go | DD-40 limita a FOR NO KEY UPDATE configuración, terceros, proyectos, users y tenants. app.cash_books no está en esas listas ni es destino de FK: FOR SHARE es admisible ahí y solo ahí. |
| platform/audit, outbox y project/attachment_* | Auditoría dentro de tx; Dispatcher tiene tareas periódicas; S3 privado y protocolo conservador ya disponibles. Ningún outbox coordina dinero. |
| contract.Documents, app/route_contract_test.go, web/redocly.yaml | Solo 001–004 registrados hoy. Lint Go no acredita este YAML nuevo; implementación debe sumarlo al loader/router. |

**Arquetipo**: API de recursos + operaciones financieras inmutables + integración
S3 + comprobación periódica de consistencia. Sin integración bancaria externa.

## 3. Resumen ejecutivo

cash es autoridad de cuentas, movimientos e imputaciones de gastos directos. Una
pequeña base `operation`, conforme a P-1 A registrada, identifica la acción, su solicitud y
anulación, sin llevar cuentas corrientes ni reglas de sus saldos. 007 conserva el
libro/autoridad financiera de proyectos del ADR-035 y usa esa misma identidad al
registrar caja y cuenta corriente en una db.Tx. Cada saldo se calcula desde hechos
vigentes; un mutex corto por empresa mantiene consultas y escrituras consistentes
sin caché ni sincronización posterior. Cheques/importación/reportes se integran
por fronteras explícitas cuando tengan su diseño aprobado y código real.

## 4. Arquitectura

### 4.1 Componentes y propiedad

```mermaid
graph TB
    U[Admin u Operador autorizado] --> H[chi sesión CSRF permisos]
    H --> C[cash Service HTTP y store]
    H --> O[operation dispatch de anulación]
    O --> C
    O -. dueño futuro .-> L[ledger 007]
    L -. PostInTx misma operación .-> C
    C --> OP[operation cabecera comandos tombstone y catálogo de dueños]
    L --> OP
    C --> S[settings categorías InTx]
    C --> P[project referencias lock y vínculos]
    C --> PA[party referencia opcional]
    C --> A[platform audit]
    C --> D[platform db TxRunner]
    OP --> D
    D --> PG[(PostgreSQL FORCE RLS)]
    C --> F[ObjectStorage privado existente]
    F --> S3[(S3 o MinIO)]
    W[Dispatcher existente] --> CHECK[cash consistency y limpieza]
    CHECK --> C
```

Imports propuestos: cash → operation/project/settings/party/authz/platform;
ledger futuro → cash/operation/project/party/settings. operation → authz/platform,
jamás cash/ledger. project sigue sin importar cash: declara un puerto de vínculos
y app compone proveedores. Los stores solo consultan tablas propias; FK cruzadas
no autorizan JOIN de negocio ajeno. No agregado genérico de partida doble.

operation conoce un catálogo cerrado de dueños (DD-12): `cash` en 006; `ledger`,
`project` y `quote` al instalar sus consumidores; `check` queda para el diseño de 010.
No persiste callbacks, plugins o SQL libre. Su dispatcher recibe implementaciones
por interfaz. Un dueño desconocido o instalado sin adaptador falla cerrado antes
de escribir. Para abrir una cuenta con saldo cero no hace falta operación de dinero.

### 4.2 Primer slice — cuenta, apertura y recuperación

```mermaid
sequenceDiagram
    actor A as Administrador
    participant C as cash
    participant D as PostgreSQL
    A->>C: POST money-accounts con request e inicial
    C->>C: permiso JSON y valores
    C->>D: BEGIN tenant y buscar comando
    C->>D: lock cash_book NO KEY UPDATE
    C->>D: volver a buscar request
    alt mismo request actor y huella confirmado
        C-->>A: 201 mismo recibo sin nueva cuenta
    else nuevo pedido válido
        C->>D: cuenta y apertura si no cero y audit y comando
        C->>D: COMMIT
        alt respuesta de commit incierta
            C->>D: nueva tx mismo mutex y buscar request
            C-->>A: mismo recibo probado o 503 desconocido
        else confirmado
            C-->>A: 201 recibo con ids
        end
    end
    A->>C: GET cuenta e historial
    C->>D: cash_book FOR SHARE y leer hechos vigentes
    C-->>A: saldo y movimientos exactos
```

No saldo inicial mutable en money_accounts. Se almacena como operación opening y
movimiento positivo/dirección, salvo cero. La fecha del alta manual se conserva
en la cuenta como límite alternativo hasta una apertura posterior explícita. La caja
sembrada tiene opening_date null: no posee piso mientras no haya apertura vigente. Primer
slice incluye anular esa apertura para que el primer dinero ya sea corregible. Cada tipo
se entrega con su propia anulación completa: directos/costos en fase 2, transferencias
en fase 3 y arqueo en fase 6. Fase 4 consolida fronteras/guardas de participantes; no
es prerrequisito diferido para corregir gastos de fase 2.

### 4.3 Gasto, transferencia y costo

```mermaid
sequenceDiagram
    actor A as Administrador
    participant C as cash
    participant S as settings y party
    participant P as project
    participant D as PostgreSQL
    A->>C: gasto o transferencia con request
    C->>D: BEGIN tenant y lookup replay
    C->>S: categorías y tercero requeridos en orden
    C->>P: bloquear proyectos UUID y revalidar referencias
    C->>D: cash_book NO KEY UPDATE
    C->>D: lookup replay bajo mutex
    alt cuenta archivada categoría retirada o rango inválido
        C->>D: ROLLBACK
        C-->>A: 409 o 422 sin ningún efecto
    else nuevo pedido válido
        C->>D: operación movimientos imputaciones audit comando
        C->>D: COMMIT único
        C-->>A: recibo ids y advertencia si saldo negativo
    end
```

Transferencia: exactamente salida/entrada, cuentas distintas; iguales monedas
exigen mismos centavos, distintas conservan ambos. Categoría null y clasificación
`internal_transfer`; reportes de flujo no la interpretan como ingreso/egreso.
Gasto: una salida, categoría expense no reservada y cero…100 imputaciones.
Ingreso: una entrada, categoría income no reservada, sin costo. Una referencia a
tercero no registra cobro/pago ni toca su cuenta corriente.

### 4.4 Frontera 007 y anulación integral

007 crea **una** cabecera de operación con dueño ledger, registra sus hechos y
llama `cash.PostInTx` con la misma tx y operación, luego auditorías y comando
únicos. cash no abre tx ni confirma ni crea una segunda operación. La publicación
requiere que el llamador haya tomado referencias/roles/project en orden; cash
toma únicamente CashBook al nivel inferior. Las cuentas se revalidan bajo ese
lock, sin otro lock de fila redundante. Ningún HTTP interno ni outbox.

```mermaid
sequenceDiagram
    actor U as Usuario autorizado
    participant L as ledger 007 futuro
    participant C as cash 006
    participant O as operation
    participant D as PostgreSQL
    U->>L: cobrar con dos importes originales
    L->>D: BEGIN referencias role y project
    L->>O: nueva operación misma tx
    L->>D: entrada cliente en su moneda
    L->>C: PostInTx misma operación y tx
    C->>D: CashBook y movimiento de caja en su moneda
    alt falla caja o CC o auditoría
        L->>D: ROLLBACK todo
        L-->>U: error sin cobro parcial
    else todo válido
        L->>D: COMMIT único
        L-->>U: recibo de cobro sin saldo caja al Operador
    end
    U->>O: Admin solicita anular operación
    alt dueño project o quote
        O-->>U: 409 invalid_state sin efecto
    else dueño cash o ledger
        O->>L: delegar al dueño completo
        L->>C: PrepareVoidInTx antes de locks
        L->>D: locks superiores ordenados y guardas del dueño
        L->>C: ValidateVoidInTx toma CashBook y entrega CashVoidPlan
        L->>O: MarkVoidedInTx inserta tombstone y entrega VoidToken
        L->>C: ApplyVoidInTx con plan y token
        C->>D: revisiones restauraciones y audit propios de cash
        L->>D: liberar conciliación efectos propios audit y comando
        alt falla cualquier participante
            L->>D: ROLLBACK toda la anulación
            L-->>U: ningún efecto parcial
        else todos aplicados
            L->>D: COMMIT único
            L-->>U: operación completa anulada
        end
    end
```

Contrato futuro a 007, **no implementación ni aprobación de 007**.

```mermaid
stateDiagram-v2
    [*] --> Committed: operación y efectos confirmados
    Committed --> Voided: Admin anula entera con motivo
    Voided --> [*]
```

La ausencia tras rollback no es una operación fallida persistida. Un resultado incierto
es estado del intento del cliente y no una transición monetaria. No hay transición de
Voided a Committed: la corrección crea otra identidad. Una única fila
operation_voids excluye todos los efectos asociados por operación; no se actualiza
cada CashMovement/LedgerEntry. 007 debe usar esa misma definición de vigencia.
Antes de instalar 007, no pueden existir operaciones ledger legítimas. Si quedan
datos tras un despliegue anterior, arranque rechaza retirar su adaptador.

006 no decide FIFO/aplicaciones de compra, fuentes comerciales ni anulaciones de
aprobación: la guarda de dueño debe mantener sus reglas. No anular una pata de
cobro desde cash saltando el guard de ledger. Una operación de dueño project o quote
(alta en curso, ajuste, aprobación) tiene una sola puerta de anulación: la ruta de su
coordinador, con los permisos y guardas de 004/005. La ruta común responde 409 para
ellas y no duplica esas guardas (DD-8, DD-12).

### 4.5 Archivo y consulta consistente

Todo escritor toma cash_book con FOR NO KEY UPDATE. Los lectores de panel, ficha,
historial y vista previa toman FOR SHARE: pueden leer simultáneamente y excluyen
escritores durante sus consultas bajo READ COMMITTED. Listar cuentas/saldos/totales
lee por lotes, sin un pedido por cuenta. Ningún lector convierte SHARE en lock de
escritura. Una operación de varios proyectos toma primero todos sus proyectos,
manteniendo snapshots de costos de 004. El control diario usa una foto REPEATABLE
READ READ ONLY sin bloquear CashBook, conforme §12.2.

Quien toma el lock es el servicio de cada caso de uso, no el cálculo. El cálculo
canónico de saldos es una pieza aparte, sin cláusulas de lock, que recibe la db.Tx ya
coordinada (§7.1). Así el panel y el control diario ejecutan el mismo cálculo, aunque
solo el primero pueda bloquear CashBook.

Archivo comprueba saldo cero y expected_revision bajo ese mutex, sin
concurrir con una entrada. Anular puede afectar una cuenta archivada: si dejaría
saldo distinto de cero, la restaura en esa misma tx y devuelve advertencia
`account_restored`; el archivo exige cero en todo estado confirmado. Este detalle
forma parte de P-2 A. Nunca se bloquea una anulación por antigüedad o fecha de cierre.

### 4.6 Arqueo

Vista previa de solo lectura recibe contado SignedMoney. El servidor obtiene hoy
local con LocationInTx y Clock, y devuelve effective_on, saldo esperado a esa fecha,
diferencia y revisión de actividad. El esperado excluye movimientos de mañana y
usa la vigencia de anulación actual; no usa el saldo actual del panel. Confirmar
envía contado, effective_on devuelto y expected_activity_revision. Bajo CashBook
FOR NO KEY UPDATE compara día y revisión, vuelve a calcular a hoy y conserva
operación cash_count y constancia del contado/esperado/diferencia. Diferencia
cero conserva operación/arqueo sin movimiento cero; diferencia no cero produce un
movimiento con categoría sistema de su sentido. No genera ingreso operativo, costo
ni CC; 009 decidirá presentación de ajustes separada, no mezclarlos sin etiqueta.

### 4.7 Comprobante y fallos

Después de dinero confirmado, POST multipart a una operación de dueño cash o ledger,
con request_id y file, sin transacción abierta durante Put. Primero se lee la cabecera
y se valida el permiso que fija su dueño (DD-9), antes de decodificar el cuerpo o mirar
el slot. Validar firma/tamaño/dimensiones, guardar key nueva por intento, luego tx breve
bajo CashBook FOR NO KEY UPDATE para revalidar pertenencia, slot vigente y request,
insertar referencia/auditoría/comando y confirmar. Un replay ya confirmado se responde
antes de tocar S3. No se exige operación vigente: la evidencia de una operación anulada
sigue permitida, y no modifica su dinero.

```mermaid
sequenceDiagram
    actor A as Administrador
    participant C as cash
    participant S as ObjectStorage
    participant D as PostgreSQL
    A->>C: adjuntar a operación confirmada
    C->>D: cabecera y dueño
    alt dueño project o quote
        C-->>A: 409 invalid_state sin leer el archivo
    else falta el permiso del dueño
        C-->>A: 403 sin leer el archivo
    else autorizado
        C->>D: preflight breve y replay
        C->>S: Put objeto privado de intento
        C->>D: BEGIN CashBook NO KEY UPDATE slot request referencia audit
        C->>D: COMMIT
        alt commit conocido
            C-->>A: 201 mismo comprobante
        else commit incierto
            C->>D: CashBook NO KEY UPDATE y releer request
            alt rollback y ausencia de referencia probados
                C->>S: Delete solo objeto propio no referenciado
            else imposible probar
                C->>C: conservar blob privado y emitir señal segura
            end
            C-->>A: resultado probado o 503 recuperable
        end
    end
```

La publicación, el retiro y la reconciliación adquieren siempre la fila de
app.cash_books de esa empresa, sea cual sea el dueño de la operación: el comando es de
cash y no toca hechos del libro de 007. Nunca bloquean operations: su cabecera conserva
únicamente SELECT/INSERT. Esperar el mismo CashBook antes de buscar request prueba
que la publicación anterior terminó; una ausencia sin esa espera no prueba rollback.
La consulta de cabecera se hace por Operations, sin locks ni SQL ajeno. No hay IO S3
bajo CashBook ni conexión retenida durante Put/Get/Delete.

Retirar confirma removed_at/audit antes de Delete. Fallo Delete deja pendiente;
tarea de limpieza del mismo Dispatcher reintenta filas retiradas conocidas. Reusar
puerto ObjectStorage, no importar project ni aplicar a su tabla ajena. Get missing
con referencia activa es 503 y alerta de integridad. Nada de URL S3/presign pública.

## 5. Invariantes

### 5.1 Existentes

| ID | Garantía real | Preservación |
|---|---|---|
| EXIST-1 | db.Tx tenant ligado, SET LOCAL y callback no reintentado | Misma tx para todos los efectos; nunca Commit interno ni sistema global para leer negocio. |
| EXIST-2 | FK tenant/id y FORCE RLS, grants por columna | Todas las tablas nuevas siguen patrón; sin DELETE de hechos. |
| EXIST-3 | settings Category tipo / key estables y archivo | Referencia activa bajo NO KEY UPDATE; sin acceso a store ajeno. |
| EXIST-4 | party → role antes de project en 004 | Referencia descriptiva o contable antes de project; guardas de uso sin locks inversos. |
| EXIST-5 | LockProject protege identidad y snapshots | Cada costo/anulación toma todos los proyectos antes de CashBook. |
| EXIST-6 | UnavailableFinance/Costs distingue ausencia de falla | 006 no activa finanzas de 004; instala guarda histórica de costos independiente. |
| EXIST-7 | authz matriz, CSRF y NoStore de 001 | Mismos permisos y DTO reducido para selector. |
| EXIST-8 | audit en tx, logging por patrón sin cuerpos | Ningún importe, texto, motivo, digest ni key en audit genérico/log. |
| EXIST-9 | S3 compensado solo con prueba de rollback | Mismo protocolo para comprobantes; cero borrado por error ambiguo. |

### 5.2 Nuevas

| ID | Propiedad | Test responsable |
|---|---|---|
| INV-1 | tenant/rol/RLS/FK en cada cuenta, operación, movimiento, costo, comprobante y comando | B101/B103/B701 |
| INV-2 | Operación única; hechos sin UPDATE/DELETE, anulación append-only única y motivo obligatorio | B101/B401 |
| INV-3 | Saldo = suma con sentido de todos los movimientos sin operation_void; no saldo almacenado | B101/B201/B301/B701 |
| INV-4 | Moneda de movimiento = cuenta; importes positivos seguros; transferencias conservan ambos originales | B201/B301 |
| INV-5 | Reenvío no duplica; request de otro actor/cuerpo/kind/recurso es conflicto | B101/B201/B401/B501 |
| INV-6 | Gasto/costos/audit/comando y ambas patas de transferencia confirman o revierten juntos | B201/B301/B401 |
| INV-7 | Anulación de caja no elude participantes/reglas de 007/008/010; falta de adaptador falla cerrado | B403 y futura integración 007 |
| INV-8 | Costo en moneda original al devengo, suma≤gasto, jamás un pago crea costo | B201/B203 y 004 B901 |
| INV-9 | Operador nunca recibe caja/costo/comprobante/saldo por selector, errores o recibos de 007 | B103/B203/B501/B701 |
| INV-10 | Identidad de cuenta fija con cualquier historia; archivo solo saldo cero en estado confirmado | B301/B401 |
| INV-11 | Todo escritor respeta orden de locks; lectura panel y costos consistente bajo respectivos mutex | B201/B301/B403/B701 |
| INV-12 | Arqueo compara saldo a hoy local sin futuros; rechaza preview de otro día o actividad vieja, cero no produce movimiento, diferencia auditable | B601 |
| INV-13 | Historial/costos nunca permite cambiar identidad de project aun anulado; no activa proveedor falso | B203 |
| INV-14 | Referencia de archivo activa tiene objeto publicado; resultado incierto conserva evidencia | B501/B503 |
| INV-15 | Ningún dato monetario/texto/tasa / key/digest se registra en infraestructura o auditoría genérica | B701 |
| INV-16 | Todos los saldos prefijos/totales expuestos están en rango SignedMoney; agregación entera comprobada | B301/B701 |
| INV-17 | Una Caja efectivo por tenant sembrada una vez; claves arqueo existentes renombradas no se pisan | B101/B601 |
| INV-18 | Cada dueño tiene una sola puerta de anulación: la ruta común rechaza project/quote con 409 sin tombstone, comando ni auditoría | B401 |
| INV-19 | Un comprobante solo se lee, publica o retira con el permiso que fija el dueño de su operación; project/quote no usan el slot | B501 |
| INV-20 | El cálculo canónico de saldos no contiene cláusulas de lock; lo coordina quien lo llama y corre igual dentro de una tx READ ONLY | B101/B701 |
| INV-21 | La ausencia de un comando solo prueba rollback después de esperar la fila que su dueño retuvo: CashBook para cash, fila superior propia para dueños externos. Esa fila existe confirmada desde antes de la tx original | B101/B403/B501 |

No se cambia autoridad de CC ni operaciones financieras de proyecto del ADR-035.
El diseño incorpora operación técnica compartida, guarda de costos en 004 y
sembrado en 001/002: son deltas explícitos de P-1/P-6 A registradas, aprobados
con este diseño.

## 6. Decisiones locales (DD-n)

### DD-1 — Dos libros y una operación → P-1, ADR-042

CashMovement propio de 006 y LedgerEntry futuro 007 son libros separados. operation
solo aporta cabecera/comandos/tombstone; no catálogo de asientos, JSON de efectos,
saldo universal ni cuentas polimórficas. Una operación cash tiene tipo opening,
direct_income, direct_expense, transfer o cash_count. Otros dueños se agregan por
migración y diseño de su spec, no enum que autorice desde ya todos los casos. DD-12
publica el catálogo acordado con 007 y separa lo publicado de lo habilitado.

### DD-2 — Orden global de locks y consistencia → ADR-043

Tomar solo niveles necesarios: settings (tenant_settings si se usa, luego categorías
por UUID) → parties UUID y roles → contador de project si alta futura → projects UUID
→ subrecursos comerciales propios bloqueables → CashBook de empresa → hechos propios,
auditoría y comando. Todo recurso comercial debe nombrar su fila/privilegio en su
spec; 006 no inventa un nivel de lock sobre operations. Cabeceras, tombstones y
comandos conservan solo SELECT/INSERT y nunca reciben un SELECT con locking clause.

Escritores y reconciliadores de caja toman CashBook FOR NO KEY UPDATE; lectores
interactivos toman FOR SHARE, compatibles entre sí. No se toman locks de cuenta:
CashBook ya serializa toda mutación de cuentas del tenant. Se conserva únicamente
activity_revision de cada cuenta para arqueo, además de revision de metadatos.
CashBook no tiene contador ni incrementa nada por comando. Su lock_anchor boolean
constante true, con CHECK true y grant UPDATE solo de esa columna, habilita los locks
que PostgreSQL exige; ninguna operación de negocio actualiza esa columna.

Tomar el lock y calcular son dos responsabilidades. El cálculo canónico recibe una tx ya
coordinada y nunca pide FOR SHARE por dentro: PostgreSQL rechaza cualquier row lock en
una tx READ ONLY, y el control diario fallaría en su primera empresa (§7.1, §12.2).

Anulación prepara referencias inmutables antes de bloquear, adquiere todos los
proyectos en UUID ascendente y revalida guardas bajo los locks. No descubre proyectos
ni roles nuevos después de CashBook. Adjuntos toman solo CashBook, sin proyectos ni
cuentas adicionales; edición/archivo/restauración de cuenta también solo CashBook.
Panel/historial no bloquean después proyectos ni otras referencias. El lector de
costos de 004 conserva Project lock y no toma CashBook; no hay ciclo entre el lector
de proyecto y el de panel. Nunca usar FOR UPDATE fuerte en destinos FK ni promover
un lector SHARE a escritor.

La exclusión por empresa simplifica totales y consistencia, pero serializa escritores
de cuentas independientes y la breve publicación de comprobantes. Se mide esa
contención. La comprobación diaria usa un snapshot sin locks (§12.2), para no retener
el mutex durante el presupuesto de 60 s. No hay caché ni retry automático de negocio.
No se inventan locks tenant/user: Authenticate y su protocolo de 001 se preservan.

### DD-3 — Reenvíos y COMMIT incierto

Cada comando mutante recibe request_id UUID del cliente. operation_commands guarda
tenant/request únicos, actor, kind, versión de huella SHA256 tipada y recibo mínimo
inmutable (ids/revisiones/advertencias, no respuesta entera ni saldo). Incluir todos
los campos semánticos normalizados, rutas, presencia/null, porcentajes, orden de
imputación y digest de archivo cuando aplica. No retener cuerpo JSON ni tasa.

Lookup antes de validar estado actual; lookup otra vez bajo el mutex pertinente.
Los puertos bloquean y devuelven disponibilidad, sin rechazar actividad antes del replay
final. Si una referencia puede cambiar antes de alcanzar el mutex y provoca rechazo,
reconciliar el request en tx nueva antes de devolver ese rechazo: un concurrente
ya confirmado debe recuperarse aun si entretanto se archivó su categoría/cuenta.
Replay idéntico conserva status/recibo original aunque cuenta esté archivada,
operación anulada o haya cambiado saldo; GET es la lectura actual. Permiso/tenant
y actor siguen exigidos. Contenido distinto da 409. Índice único cubre comandos
concurrentes; conflicto de unicidad tras callback provoca rollback completo y
relectura, nunca una segunda ejecución automática de negocio.

Si runner devuelve error después de escrituras candidatas, se reconcilia en una tx nueva
con presupuesto de 5 s independiente de la cancelación. Reconcilia **el dueño que
registró el comando**, esperando la misma fila que el intento retuvo hasta terminar:

| Comando | Fila que se espera antes de buscar el request |
|---|---|
| Propio de cash, incluidos comprobantes de operaciones ledger | CashBook FOR NO KEY UPDATE |
| De un dueño externo, mueva caja o no (cobro, pago, compra, aplicación de saldo, su anulación) | Su fila superior propia; en 007, `party_roles` del rol |
| Alta de un proyecto en curso, coordinada por 004 | `party_roles` customer del `customer_id` del pedido; nunca el Project, que crea ese mismo comando |
| De un coordinador sobre un proyecto existente (ajuste, aprobación, sus anulaciones y la del alta en curso) | El Project |

La fila que se espera debe existir confirmada desde antes de la tx original. Una fila
creada por el propio comando no sirve: otra tx no la ve mientras el COMMIT está en vuelo,
y el SELECT con lock devuelve cero filas en vez de esperar.

La regla vale para un dueño externo porque toma su fila superior **antes de cualquier
escritura**, también antes de que cash tome CashBook en PostInTx o ValidateVoidInTx, y la
retiene hasta COMMIT o ROLLBACK. Obtenerla prueba que la tx original terminó entera, caja
incluida. Por eso un dueño externo no bloquea app.cash_books (ADR-001) ni necesita que
006 publique un puerto para esperarlo. El dispatcher de operation no reconcilia por su
cuenta: devuelve el resultado del dueño. operations nunca es ese mutex.

Presencia/huella prueba confirmación, ausencia después de adquirir la fila prueba
rollback. Leer operation_commands sin esperar no prueba nada: puede verse «ausente» con
el COMMIT en vuelo. Si no se consigue lock/DB, 503 outcome unknown, conservar
request/payload; usuario reenvía el mismo request. No devolver falso fracaso definitivo
ni compensar una operación monetaria inversa. Un fallo antes de escribir es recuperable
con el mismo pedido, sin estado failed.

### DD-4 — Dinero y rango

Money compartido 001, 0…9007199254740991; movimientos >0; SignedMoney local
−MAX_SAFE…MAX_SAFE para saldos/inicial/contado/diferencia. Transferencia positiva
en cada moneda sin cociente persistido. math/big estándar o suma/multiplicación
entera comprobada para intermedios; no SUM de importes como autoridad decimal.
Lectura de filas bigints y acumulación comprobada en Go permite evitar overflow
de bigint y tipos NUMERIC como modelo monetario.

Antes de confirmar, bajo cash_book, validar saldo final y cada prefijo cronológico
afectado por alta retroactiva/anulación; además total actual de todas las cuentas
por moneda. Rechazar 422 si un comando nuevo excede rango, 409 si anulación no se
puede representar; jamás confirmar algo que después rompe el JSON. La misma regla
se impone al PostInTx de 007/010. Corrupción previa detectada en lectura es 500+alerta,
no se recorta importe ni se retorna éxito parcial. Una consulta histórica con filtro
de cuentas puede formar un subtotal fuera de rango aun cuando cada cuenta y total
actual son válidos; se rechaza esa consulta íntegra con 422 en as_of, no se declara
corrupción ni se devuelve subtotal recortado. Costos agregados siguen rango y
errores del contrato 004 al integrarlos; no limitar solo el tamaño de una página.

Se mantienen todos los controles de rangos por decisión M-3 (2026-12-18). Su costo
incluye leer movimientos y resolver vigencia por lotes bajo CashBook. Si B703 supera
500 ms, ese recálculo completo es el primer tramo a medir y optimizar; no se recortan
prefijos ni el total por moneda desde la implementación.

006 valida sus costos originales vigentes por proyecto/moneda bajo Project lock;
no garantiza por sí sola el total combinado con compras/cargos de 007. Antes de
activar costos en 004 fase 9, los diseños de 004/007 deben cubrir ese límite común:
todos los escritores de costos adquieren los mismos Project locks y validan, por
puertos de cada fuente en la misma tx, la suma de todas las fuentes instaladas más
el cambio candidato. Un comando que excede MAX_SAFE se rechaza 422 antes de commit;
anular reduce costos. Proveedor instalado que falla da 503, nunca un cero sustituto.
El snapshot completo de 006 sirve como aporte a ese cálculo, no como validación de
007. La integración debe probar que dos fuentes válidas por separado que exceden
el límite juntas rechazan la segunda escritura, incluso concurrente y en ambos
órdenes. Hasta acordar/aprobar/implementar ese protocolo en los consumidores, la
vista combinada sigue sin activarse. No se cambia aquí el 500 de 004 para un agregado
previo inválido ni se convierte en 422 de lectura por analogía con as_of.

### DD-5 — Cuentas y apertura → P-2

Tipos regulares cash/bank/wallet/other; cheques third_party_checks/own_checks_pending
son reservados al futuro 010. 006 rechaza crearlos o moverlos por API manual. Campo
system_key `default_cash` identifica sembrado, no nombre; un renombre no duplica.
Nombre trim 1…120, único entre cuentas activas por tenant (normalización definida
por lower(name) de PostgreSQL, igual al índice de categorías); archivadas pueden repetir y restaurar debe resolver choque. Si una anulación requiere restaurar y el nombre está ocupado,
se rechaza toda la anulación con 409 hasta renombrar una de las cuentas; nunca se anula una pata.
Cuenta revision para metadatos/archivo y activity_revision para cualquier alta o
anulación que cambie saldo/historial. Abrir/transferir/void aumenta esta última una
vez por cuenta, no por fila. Historial de movimientos o apertura explícita, aun anulados, fija moneda/tipo.

POST /money-accounts incluye opening_balance SignedMoney y opening_date. Cero
no genera movimiento; saldo inicial no cero genera cabecera y movimiento. POST
opening permite corregir después de anular previa o agregar primer inicial a cuenta
de cero; cada apertura explícita se conserva en cash_openings, aun si es cero y no genera movimiento.
Toda cuenta manual conserva en opening_date la fecha de su alta; a cero, sin operación.
Caja efectivo sembrada guarda opening_date null: no se inventa una apertura en
la fecha de alta o migración. Ninguna acción modifica después ese campo, así que un
CHECK de fila puede exigir que sea null en default_cash y solo en ella (data-model §4.2).
Una apertura explícita, aun cero, fija identidad por historia; máximo una apertura
vigente por cuenta y su fecha no posterior al primer
movimiento ordinario vigente. Cargar retroactivo antes de apertura se rechaza 422;
anular apertura está permitido y deja historial, no fecha de cierre. Estado de
cuenta manual a cero usa opening_date del alta hasta una apertura nueva válida.
Caja sembrada sin apertura vigente no tiene fecha mínima y acepta hechos anteriores
al alta/migración. Una apertura explícita fija el piso mientras esté vigente; si
se anula vuelve a no haber piso, conservando toda la historia.

No edición de movimientos/descripciones/imputaciones. Nombre de cuenta y archivo
sí mutables con revisión, request y auditoría. Sistema base no cambia moneda por
cambiar tenant.base_currency. Archivar no recrea Caja efectivo. P-2 incluye restaurar
automáticamente cuentas archivadas que una anulación deja con saldo; operación
preserva archivo con saldo cero, recibo identifica cuentas restauradas.

### DD-6 — Categorías, tercero y costos → P-3

Directos usan categoría activa del sentido correcto; no permiten system_key:
evita que «Cobros de clientes» se use para dinero que no cancela deuda ni arqueo
manual. Referencia histórica por id conserva renombre/archivo. settings expone
referencia InTx de categoría y lookup de clave sistema, no un GET HTTP dentro de tx.
Tercero opcional activo de cualquier rol para Admin; no RoleBalance ni CC; se
bloquea party antes de proyectos. No se impone cliente=tercero de un gasto.

Imputaciones todas amount o todas basis_points 1…10000. Sin project duplicado;
centavos positivos en moneda de cuenta. Porcentaje mitad hacia arriba por fila;
suma de puntos≤10000 y suma materializada≤gasto; cero o excedente por redondeo 422.
Guardar modo/puntos opcionales y centavos materializados inmutables, sin conversión.
Proyecto no archivado al crear; cerrado permitido; una moneda diferente no lo bloquea.

`cash.HasCommittedProjectLinksInTx` incluye toda imputación histórica, aun anulada.
app lo combina con CommercialLinks de 004 y futuros 005/007 y versiones de cuotas
por proveedores propios; no reemplaza por NoCommercialLinks porque Finance=false.
Snapshot de costo se ofrece al puerto consumidor 004 con totales completos/página en
una foto bajo project lock, pero capacidades/rutas de costos 004 esperan su fase 9.

### DD-7 — Fechas e historial → P-4

effective_on date; created_at timestamptz UTC microsegundos. Fecha validada con
LocationInTx de tenant ya usada por 004 y Clock una vez; máximo hoy local+1 día.
Historial descendente por effective_on, created_at, id; acumulado matemático en orden
ascendente equivalente. Filtros from/to/category/party/project/status son combinables,
acumulado usa filas ocultas y saldo actual independiente del rango. Proyecto filtra
movimientos con imputación o referencia aportada por 007, no suma costos como caja.
status all default, active/voided optativos; anulados aportan 0 y muestran motivo.
Paginación 20, 1…100, offset≤1000000, has_more por limit+1; cambios entre páginas pueden
repetir/saltar filas, cada respuesta internamente consistente. as_of opcional en
panel/cuenta limita fecha con estado vigente hoy; no libro bitemporal ni cierre.

### DD-8 — Anulación y participantes → P-1, ADR-042

API canónica POST /operations/{operationId}/void para operaciones de dueño cash y
ledger; movimiento expone operation_id. No endpoint DELETE movimiento ni anular una
pata. operation_voids única por tenant/operation, reason 1…2000, actor/UTC. Nuevo request
sobre operación ya anulada devuelve recibo no-op preservando primer motivo/autor, sin
otra auditoría; mismo request con motivo distinto 409. Una anulación directa quita costo
derivadamente por el mismo tombstone y bloquea projects implicados. Solo Admin
movements.void.

Orden de la ruta común: sesión y movements.void → formato → cabecera por Operations (404
si no es de la empresa) → puerta que fija el catálogo → dispatch. Para dueño project o
quote responde 409 invalid_state, con mensaje seguro que indica usar la acción del
proyecto o del presupuesto, sin registrar comando, tombstone ni auditoría y sin evaluar
guardas. Responde igual si esa operación ya estaba anulada: no hay no-op por esta puerta.
project y quote no implementan VoidOwner; sus coordinadores insertan el mismo tombstone
con MarkVoidedInTx desde sus rutas.

008 debe proporcionar participante transaccional que devuelva líneas conciliadas
a pendiente conservando historia; usar misma tx y guard de movimiento vigente al
conciliar. 006 incluye puerto explícito NeverInstalled y falla cerrado si hay
conciliaciones reales sin adaptador; no acceso a statement store ajeno. 010 debe
aportar guard de dependencias de cheque y su propio dueño; rechazo no inserta
tombstone del cobro original. No un registro abierto de hooks tras Commit.

### DD-9 — Comprobantes → P-5

Un slot vigente por operación de dueño cash o ledger, filas históricas retiradas.
Multipart una parte request_id y una file, body ≤ 15 MiB+64 KiB; MIME por firma, no
filename. JPEG/PNG hasta 12000/lado y 40M píxeles con DecodeConfig; PDF solo
firma/tamaño, sin prometer antivirus ni parseo completo. No nombre original persistido
ni devuelto; key UUID privada por intento, digest para huella, bytes fuera de logs.
Descarga auth antes de ETag/304, private, no-cache, nosniff, imagen inline/PDF
attachment, filename servidor. Metadatos no-store. Retiro exige el mismo permiso que la
lectura.

El permiso lo fija el dueño de la operación:

| Dueño | Permiso | Operador |
|---|---|---|
| cash | money_accounts.manage | No |
| ledger (007, P-7 A) | party_finances.manage | No |
| project, quote | No admite comprobantes por esta ruta: 409 invalid_state | No |

La autorización tiene dos pasos. El middleware exige **al menos uno** de los dos
permisos antes de buscar la operación o leer el cuerpo: el Operador no tiene ninguno y
recibe 403 sin saber si el id existe. Después el servicio lee la cabecera y exige el
permiso exacto del dueño antes de mirar el slot, decodificar el archivo o responder 304.
Hace falta una variante RequireAnyPermission en authz; no agrega permisos ni cambia la
matriz. Un solo permiso de ruta habría obligado a pedir permiso de caja para el
comprobante de una compra, o a autorizar recién después de buscar el recurso.

cash conserva la tabla, el protocolo, la limpieza y la auditoría para ambos dueños, y
toma la disposición del catálogo de operation sin importar ledger. En 006 solo existen
operaciones cash; el slot sirve a ledger cuando 007 amplía la base. Project y quote
conservan la evidencia de sus propios módulos.

Limpieza tras retiro: tarea `cash_attachment_cleanup` del Dispatcher, al arrancar y
cada hora, catálogo de empresas por tenant.ListTenantIDs/CompanyIDs, rol de cada
empresa, hasta 50 candidatas mayores de 15 min por tenant, máximo 60 s por tenant / 300 s
por corrida y Delete 5 s sin conexión retenida, cursor justo por tenant. Gauge total
o −1 si parcial; marca object_deleted_at solo tras Delete probado. No procesa objetos
sin fila ni inventa List en ObjectStorage. Huérfanos de Put sin referencia se revisan
por inventario restringido del proveedor, igual límite que 004.

### DD-10 — Arqueo y sistema → P-6, ADR-044

No crear categoría única de expense para ajuste positivo. Mantener clave anticipada
`cash_count_adjustment` expense y sumar `cash_count_surplus` income, ambos nombre
inicial «Ajuste de arqueo», tipo / key fijos, renombrables/no archivables. Migración
de 006 amplía CHECK/enum y backfill en todas las empresas antes de activar arqueo;
settings.TemplateSeeder incluye ambas desde ese despliegue. Colisión con categoría
del usuario mismo nombre/tipo no se apropia: nombre inicial sistema «Ajuste de arqueo
(sistema)» y, si sigue ocupado, sufijo estable UUID corto hasta nombre libre, nunca
renombrar fila del usuario ni resolver por nombre. Un test cubre esa migración.

Preview no persiste tasa ni contado. Confirmar conserva contado/esperado/diferencia
en cash_counts; diferencia final segura, request completo. expected_activity_revision
pertenece a esa cuenta, no al libro entero para evitar conflictos por otra cuenta.
La preview no es reserva: una mutación de esa cuenta la invalida. Categoría elegida
por sentido; no hay importe 0 ni costo aun si el Admin pide project. Fecha del arqueo
es hoy local (no se usa para corregir meses anteriores); anular sí sin antigüedad.
El esperado se calcula como saldo as_of hoy, con vigencia actual, excluyendo mañana.
La preview recibe solo contado y devuelve effective_on; confirmar la devuelve como
control, no como elección de fecha. Si el día local cambió, responde 409 aunque la
revisión no haya cambiado: el esperado puede variar al llegar la fecha de un futuro.

### DD-11 — API/activación

OpenAPI 3.1 de 006 canónico, refs relativas 001 para Money/Currency/Problem/respuestas/
cookie. No enum de error ni permiso nuevo. Todas las rutas declaran 503. Loader de
contrato solo se actualiza en implementación. Registrar las 21 rutas desde el primer slice para mantener manifest/contrato: las
propias de fases posteriores responden 409 invalid_state hasta entregarse, después de
permiso y pertenencia; son disponibilidad de implementación, no operaciones financieras
incompletas confirmadas. Jamás 200 vacío; al cerrar 006 ninguna
operación propia queda pendiente. x-delivery-phase distingue disponibilidad real.

Selector GET /money-account-options exige customer_receipts.create, ambos roles,
solo cuentas regulares activas id/name/type/currency y has_more; sin saldo,
revision/activity/created/archived/system_key ni tipos de cheques. No filtrar por
«saldo suficiente» porque daría un oráculo. Usarlo no implementa cobrar de 007.

### DD-12 — Catálogo de dueños, tipos y clasificaciones → ADR-042

El catálogo es una tabla cerrada en código de `operation`, sin datos de base ni
callbacks. Publica lo acordado con el diseño de 007:

| Dueño | Tipos (kind) | Tipos sin caja | Puerta de anulación | Comprobante | Lo habilita |
|---|---|---|---|---|---|
| cash | opening, direct_income, direct_expense, transfer, cash_count | opening y cash_count de valor cero | Ruta común, dispatch | money_accounts.manage | 006 |
| ledger | party_opening, customer_receipt, supplier_purchase, supplier_payment, cash_purchase, supplier_credit_application, employee_charge, employee_payment, direct_employee_payment, partner_contribution, partner_withdrawal | party_opening, supplier_purchase, supplier_credit_application, employee_charge | Ruta común, dispatch | party_finances.manage | 007 |
| project | ongoing, project_adjustment | Ambos | Ruta propia de 004 | No | 007 con 004 fase 7 |
| quote | quote_approval | Todos | Ruta propia de 005 | No | 005, con 004 fase 8 |

Publicar no es habilitar. El CHECK dueño-tipo que crea 006 solo acepta las parejas de
cash; 007 y 005 lo amplían en su propia migración, después de su aprobación. Hasta
entonces la base rechaza esas filas. Arranque exige, para cada dueño con datos, VoidOwner
si su puerta es la ruta común, o su coordinador instalado si es ruta propia. check queda
fuera hasta el diseño de 010.

Una operación sin caja no llama PostInTx: su dueño crea la cabecera y registra el comando
por Operations. Al anularse sigue el protocolo completo con referencias vacías (§7). Su
GET común devuelve cash_effects vacío y complete_effects=false.

Clasificación de cada CashMovement según el tipo de su operación:

| Clasificación | Tipo de operación | Sentido | Categoría |
|---|---|---|---|
| opening | opening | in/out según signo | null |
| direct_income / direct_expense | igual | in / out | Activa del sentido, no reservada |
| internal_transfer | transfer | una out y una in | null |
| cash_count | cash_count | in/out según diferencia | cash_count_surplus / cash_count_adjustment |
| customer_receipt | igual | in | customer_receipts |
| supplier_payment | igual | out | expense no reservada elegida o sugerida por 007, o supplier_payments |
| cash_purchase | igual | out | **La categoría de la compra**, expense no reservada |
| employee_payment / direct_employee_payment | igual | out | employee_payments |
| partner_contribution / partner_withdrawal | igual | in / out | partner_contributions / partner_withdrawals |

La compra de contado lleva la categoría de la compra para que 009 muestre ese egreso
donde el usuario lo cargó y no como «Pagos a proveedores»; la clasificación cash_purchase
lo sigue distinguiendo de un gasto directo.

PostInTx exige que tipo, clasificación, sentido y clave o tipo de categoría correspondan
a esta tabla; una combinación distinta es error de programación del dueño, sin efectos.
Lee la categoría por CategoriesInTx, **sin lock** porque ya está bajo CashBook, y no
vuelve a exigir que siga activa: esa validación es del dueño, antes de llamar. Un archivo
concurrente equivale a uno inmediatamente posterior y el movimiento conserva su
referencia histórica. Los directos de 006 siguen bloqueando la categoría antes de caja
(DD-6). Ninguna clasificación de 007 crea imputaciones en cash_cost_allocations: sus
costos viven en el hecho que los origina (INV-8).

## 7. Modelo de datos e interfaces

[data-model.md](data-model.md) define entidades, constraints, grants y ER conceptual;
no es migración ejecutable. Clases de tablas: operation/commands/voids compartidas;
cash_books/accounts/openings/movements/cost_allocations/counts/attachments de 006. No CC ni
saldo cacheado. Los siguientes tipos/firmas son **nuevos contratos de diseño**, no
APIs existentes (salvo db.Tx, authz.Principal, ObjectStorage, audit.Recorder).

```go
// Declaradas por cash; cada proveedor satisface solo su frontera.
type Categories interface {
    CategoriesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]CategoryReference, error)
    LockCategoriesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]CategoryReference, error)
    SystemCategoryInTx(context.Context, db.Tx, uuid.UUID, string) (CategoryReference, error)
}
type Projects interface {
    LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]CostProjectReference, error)
    ProjectLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]ProjectLabel, error)
}
type PartyReferences interface {
    LockPartyReferenceInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (PartyReference, error)
    PartyLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]PartyLabel, error)
}
type Operations interface {
    FindCommandInTx(context.Context, db.Tx, CommandIdentity) (CommandLookup, error)
    CreateInTx(context.Context, db.Tx, NewOperation) (OperationDraft, error)
    RecordCommandInTx(context.Context, db.Tx, CommandIdentity, CommandReceipt) error
    GetInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (OperationState, error)
    ValidityInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]OperationValidity, error)
    ReferencesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]OperationReference, error)
    AuditFactsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (OperationAuditFacts, error)
    MarkVoidedInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, VoidInput) (VoidToken, error)
}
// Catálogo cerrado de operation (DD-12). Dueño desconocido devuelve error, nunca un default.
type VoidRoute string // dispatch | own_route
type OwnerPolicy struct {
    Owner                Owner
    VoidRoute            VoidRoute
    AcceptsAttachments   bool
    AttachmentPermission authz.Permission // vacío si AcceptsAttachments es false
}
type OwnerCatalog interface {
    OwnerPolicy(Owner) (OwnerPolicy, error)
}
// Declarada por operation, satisfecha por cash y futuros dueños completos con VoidRoute dispatch.
type VoidOwner interface {
    VoidOperation(context.Context, authz.Principal, uuid.UUID, VoidInput) (VoidReceipt, error)
}
// Interna de cash: cálculo canónico sin locks; quien llama ya coordinó la tx (§7.1).
type BalanceReader interface {
    BalancesInTx(context.Context, db.Tx, uuid.UUID, BalanceQuery) (BalanceSnapshot, error)
}
// Declaradas por consumidor ledger 007; cash las satisface sin importar ledger.
type CashPosting interface {
    PostInTx(context.Context, db.Tx, authz.Principal, Posting) (PostingReceipt, error)
    PrepareVoidInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (CashVoidReferences, error)
    ValidateVoidInTx(context.Context, db.Tx, authz.Principal, CashVoidReferences) (CashVoidPlan, error)
    ApplyVoidInTx(context.Context, db.Tx, authz.Principal, CashVoidPlan, VoidToken) (CashVoidResult, error)
}
// Declarada por consumidor project; cash implementa y app combina con 007.
type DirectCosts interface {
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, CostPageFilter) (DirectCostSnapshot, error)
    HasCommittedProjectLinksInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
// Declarada por dueño de anulación; 008 implementará tras aprobar su diseño.
type Reconciliations interface {
    Available() bool
    ReleaseCashMatchesInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID, uuid.UUID) error
}
type Authors interface {
    AuthorsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]AuthorReference, error)
}
// Nueva variante de authz: alcanza con uno de los permisos. No cambia la matriz.
func RequireAnyPermission(...authz.Permission) func(http.Handler) http.Handler
// Nuevo contrato de industrytemplate; Register ya conoce estos datos validados.
type SeedInput struct {
    TenantID uuid.UUID
    Template industrytemplate.Template
    BaseCurrency string
}
// Reemplaza Seed(ctx, tx, tenantID, template) en su fase de implementación.
type Seeder interface {
    Seed(context.Context, db.Tx, SeedInput) error
}
// Nuevo puerto de platform/db para consistencia; no existe en el runner actual.
type TenantReadSnapshots interface {
    InTenantReadSnapshot(context.Context, uuid.UUID, func(context.Context, db.Tx) error) error
}
type CompanyDirectory interface {
    CompanyIDs(context.Context) ([]uuid.UUID, error)
}
```

OperationDraft es un handle opaco de operation, obtenido solo al crear cabecera en
la misma db.Tx y ligado a esa instancia de tx/tenant/actor/dueño; no se reconstruye
desde un UUID ni se reutiliza en otra transacción. Posting exige ese handle.

Posting contiene la identidad de cabecera nueva, EffectiveOn, movimientos
ordenados {AccountID, Direction, Money, CategoryID?, PartyID?, ProjectID?} y clasificación
tipada compatible con dueño y tipo (DD-12). PostInTx **no acepta** usuario arbitrario/tenant en
JSON, ni crea/anula cabecera, ni fija CC. Comprueba operación del mismo tenant,
no anulada y dueño autorizado, referencia cuenta/moneda, rango y no publicación
duplicada: UNIQUE(tenant, operation, line_number). Un grupo repetido debe ser idéntico
o conflicto; no agregar nuevas patas después de confirmar la operación. Su uso se
permite solo dentro de construcción de operación nueva por la aplicación.

CashVoidReferences contiene TenantID, OperationID y todos los ids inmutables de
cuentas, movimientos y proyectos; incluye cuentas de aperturas/arqueos de valor cero
aunque no tengan CashMovement. Para una operación sin caja las listas están vacías: es un
resultado válido, no un error de integridad. No lleva saldos como autoridad. Es el plan de
referencias para adquirir locks superiores, no una autorización para tocar tablas.
Los efectos de la operación confirmada no pueden crecer después de COMMIT.

El dueño completo, incluidos los casos propios de cash, sigue este protocolo en
**una sola db.Tx**, sin Commit interno ni callback de negocio reintentado:

1. Buscar replay y preparar referencias propias/de cash antes de tomar locks. Adquirir
   settings/party/role/projects y cualquier fila propia bloqueable del dueño en orden.
   Un dueño externo toma su fila superior antes de toda escritura (DD-3).
2. ValidateVoidInTx toma CashBook FOR NO KEY UPDATE y lo conserva hasta fin de tx.
   Revalida pertenencia, operación por Operations, referencias completas y estado de
   anulación; calcula estado hipotético, rangos, revisiones y posibles restauraciones.
   Si ya estaba anulada devuelve un plan no-op sin volver a exigir estado activo ni
   recalcular una restauración anterior; conserva permisos y pertenencia.
   No restaura ni aumenta revisiones. Devuelve CashVoidPlan opaco ligado a la instancia
   de tx, tenant, actor, operación y referencias. Nunca bloquea operations o cuentas.
   Con referencias vacías toma igual CashBook y devuelve un plan sin cuentas; no exige
   money_accounts.manage, que es una guarda del dueño cash y no de este puerto.
3. El dueño valida sus demás dependencias y llama MarkVoidedInTx. Solo operation
   inserta el tombstone y devuelve VoidToken opaco ligado a esa misma tx/tenant/actor/
   operación y al tombstone persistido, con indicador de inserción nueva o ya existente.
   No se acepta un UUID arbitrario ni un token reconstruido de una tx anterior.
4. El dueño llama siempre ApplyVoidInTx con plan y token, también para operaciones
   propias de 006. cash comprueba sus vínculos y el tombstone mediante Operations bajo
   CashBook retenido; aplica exclusivamente sus tablas y auditoría: incrementa una vez
   activity_revision por cuenta afectada (también apertura/arqueo sin movimiento),
   restaura cada archivada que queda con saldo
   no cero, incrementa revision de la cuenta restaurada y audita account.restored.
   Un choque de nombre, revisión agotada, rango o audit fallido devuelve error y exige
   rollback completo. El estado posterior se valida con la operación ya excluida.
   Con un plan sin cuentas no escribe ni audita nada de cash.
5. El dueño aplica efectos propios y liberación de conciliación 008 en esa tx, audita
   la anulación completa y registra un comando con resultado compuesto. CashVoidResult
   aporta ids restaurados, revisiones resultantes y advertencias, sin saldos para un
   recibo compartible. Solo entonces el runner puede confirmar.

ApplyVoidInTx consume el plan/token una sola vez; repetir el mismo par en la misma tx
recupera el mismo resultado sin repetir revisiones/audit. Un token existente de una
anulación anterior es no-op: conserva primer motivo/autor, no restaura ni vuelve a
incrementar. Reusar plan o token en otra tx, otro actor, operación o tenant se rechaza.
La unicidad del tombstone es defensa final, no permiso para ignorar sus errores.
Un error de cualquier participante, incluso después de insertar tombstone, revierte
restauraciones, revisiones, liberación, audit y comando juntos. Ningún dueño externo
escribe money_accounts, cash_counts, cash_movements ni auditoría propia de cash.
Reconciliaciones de 008 solo pueden tomar locks por debajo de CashBook; su diseño
no debe descubrir entonces proyectos/roles adicionales.

La idempotencia entre transacciones la da operation_commands y el estado persistido,
no los handles en memoria. Un nuevo intento reconstruye referencias/plan bajo locks;
la reconciliación de COMMIT incierto busca el comando sin volver a aplicar efectos.

DirectCostSnapshot: items paginados con operación/origen/fecha/importe/categoría,
totales de **todas** las imputaciones vigentes por moneda y has_more; no MoneyAccount,
saldo caja, contacto de empleados ni costo de un pago. HasCommitted… no filtra void.
Una futura interfaz ProjectCosts completa la define 004/007, no se afirma que existe.
Las proyecciones fuente 006 se agregan sin doble conteo con 007 en 004 fase 9,
condicionada al control combinado de DD-4.

Seeder recibe SeedInput en el nuevo contrato de industrytemplate: Register pasa la
moneda base ya validada de Signup. App construye settings.TemplateSeeder y cash.Seeder
sin tenant.Service, los compone y recién después construye tenant.NewService con ese
compuesto. cash.Seeder necesita solo tx e input: la caja sembrada no tiene fecha de
apertura, así que no usa zona horaria ni Clock, y created_at lo pone la base. El
cash.Service de ejecución normal se construye después y puede consumir LocationInTx. La
ampliación de firma y sus adaptadores se planifica en B102 sin inicialización tardía ni
import cash desde tenant/settings.

### 7.1 Lecturas por lote sin invertir locks

Todos los métodos *InTx de lectura siguientes son contratos nuevos, sin lock, sin tx
propia y sin acceso desde cash/store a tablas ajenas. Cash consulta sus hechos y reúne
operation_ids distintos; Operations.ValidityInTx lee operations/tombstones en lotes de
hasta 1.000 ids y devuelve {OperationID, Exists, Voided}. Un id faltante frente a una FK
válida es integridad 500, no «vigente por defecto». No llamar GetInTx por movimiento.
Con 20.000 operaciones hay como máximo 20 lotes, no 20.000 consultas individuales.

**El cálculo canónico no toma locks.** BalanceReader.BalancesInTx calcula saldos, prefijos
y totales dentro de la db.Tx que recibe, y ninguna de sus consultas lleva FOR SHARE ni
otra cláusula de lock. Coordinar la tx es obligación de quien llama, y hay tres formas:

| Quién llama | Cómo coordina antes de calcular |
|---|---|
| Panel, ficha, historial, operación y vista previa de arqueo | El servicio toma CashBook FOR SHARE |
| Escritores, anulación y confirmación de arqueo | El servicio toma CashBook FOR NO KEY UPDATE |
| Control diario cash_consistency | Corre dentro de InTenantReadSnapshot, sin ningún lock |

La adquisición de CashBook es una consulta aparte del store. Si el lector tomara SHARE
por dentro, el control fallaría con «cannot execute SELECT FOR SHARE in a read-only
transaction». Quitar READ ONLY o retener el mutex 60 s no son salidas aceptables.

ReferencesInTx resuelve en lote las cabeceras/tombstones de la página/operación autorizada
con kind/owner/effective_on/created_at/actor_id y void{ID, reason, actor_id, created_at};
no devuelve nombres ni importes de caja/CC. Para página 20/100, un lote. CategoriesInTx
lee id/name/type/system_key/archived para ids históricos incluso archivados, sin usar
LockCategoriesInTx después de CashBook/Project. AuthorsInTx, puerto nuevo satisfecho
por identity mediante composición app, resuelve ids/nombres de usuarios de la empresa,
incluidos desactivados, sin email/credenciales. La autoridad del nombre es su módulo;
no JOIN con users/categories desde cash/store ni snapshots de contacto inventados.

Contrato 0.2.0: PartyLabelsInTx (party) y ProjectLabelsInTx (project) resuelven por lote ≤1.000, sin lock e incluidos archivados, id/nombre/archived del tercero e id/número/nombre/archived del proyecto para CashMovement.party y Allocation.project; satisfechos por composición app, sin JOIN desde cash/store; 007 reutiliza ProjectLabelsInTx. MoneyAccount.current_opening se deriva por lote de cash_openings de las cuentas de la respuesta más ValidityInTx, sin columna ni lock adicional; dos aperturas vigentes en una cuenta son ErrIntegrity (500). Fallo de cualquier lote: 503 íntegro.

Panel/historial/operación agregan en cash Service con mutex CashBook; costos bajo
Project lock consultan cash y vigencia por esos lotes sin tomar CashBook ni locks
superiores. Los escritores/void de efectos de caja y costos deben respetar el mismo
mutex relevante. Referencias de etiquetas se leen por lote sin lock; una renominación
concurrente puede mostrar nombre actual o anterior, no cambia hechos/saldos y no se
promete snapshot transaccional de todos los nombres de otros módulos. Se conservan ids.

Consistency usa AuditFactsInTx: consulta propia independiente del camino normal de
ValidityInTx, devuelve cabeceras y tombstones crudos de esos ids, con pertenencia y
actor ids, para recomputación independiente sin depender de su mismo booleano. No
separa operaciones de otra empresa ni cuenta consulta parcial como consistente.
Batch máximo 1.000 aplica a todos, sin query por fila ni listas sin límite. Pruebas
instrumentan proveedores/SQL para demostrar número de lotes y ausencia de JOIN ajeno;
fallo de cualquier lote/reference produce error íntegro, nunca totals parciales.

## 8. Contratos HTTP e integración

### 8.1 Inbound

Base /api/v1; [OpenAPI](contracts/openapi.yaml) manda en payload/required/límites.
Recibos mutantes incluyen identidad y revisiones de comando; GET recupera estado
actual. Nunca incluir saldo en recibo compartido que un Operador pueda recuperar.

| Método/ruta | Propósito | Éxito | Fase |
|---|---|---|---|
| GET/POST /money-accounts | Panel por moneda / crear con apertura |200/201|1|
| GET/PATCH /money-accounts/{accountId} | Saldo/ficha / nombre-moneda-tipo antes de historia |200|1/3|
| POST /money-accounts/{accountId}/opening | Nueva apertura corregida |201|3|
| POST /money-accounts/{accountId}/archive y /restore | Archivo 0/restaurar |200|3|
| GET /money-accounts/{accountId}/movements | Historial/acumulado/filtros |200|1|
| GET /money-account-options | Selector sin saldo para 007 |200|1|
| POST /cash-expenses y /cash-incomes | Directos y costo en gasto |201|2|
| POST /cash-transfers | Dos patas una operación |201|3|
| GET /operations/{operationId} | Cabecera/efectos de caja autorizados |200|1|
| POST /operations/{operationId}/void | Dueños cash y ledger; project/quote 409. Apertura fase 1, directos/costos fase 2, transferencia fase 3, participantes fase 4 y arqueo fase 6; siempre íntegra |200|1/2/3/4/6|
| GET/POST /operations/{operationId}/attachments | Historia / subir un comprobante vigente, con permiso del dueño; project/quote 409 |200/201|5|
| GET /operations/{operationId}/attachments/{attachmentId}/content | Bytes autenticados |200/304|5|
| DELETE /operations/{operationId}/attachments/{attachmentId} | Retiro lógico, no movimiento |204|5|
| POST /money-accounts/{accountId}/cash-count-preview | Consulta transitoria de diferencia |200|6|
| POST /money-accounts/{accountId}/cash-counts | Confirmar arqueo con revisión |201|6|
| GET /money-accounts/{accountId}/cash-counts | Historial arqueos incluso anulados |200|6|

GET operación expone solo cabecera tipada y caja; operaciones externas pueden
contener otras patas no expuestas en 006. Campo owner y complete_effects=false exige
consultar dueño para detalle integral. No confundir esta lectura parcial autorizada
con permiso de anular parcialmente. Toda anulación responde por dueño completo.

### 8.2 Outbound

| Integración | Contrato/timeout/reintento/error |
|---|---|
| PostgreSQL mediante db.TxRunner | Contexto del request y timeouts existentes; sin callback retries. Reconcilia en tx nueva ≤5 s; unavailable 503, corrupción/privilegio inesperado 500. |
| settings/party/project | InTx mismo tenant; sin HTTP, commit propio, timeout o retry separado. Rechazos 404/409/422; fallo 503, nunca ausencia ficticia. |
| ObjectStorage existente | Put/Get/Delete, key interna nueva `tenants/{id}/cash/{operation}/{attempt}`; credenciales/config existentes. Sin conexión DB durante IO, timeout request, limpieza/reconciliación 5 s. Missing activo 503 integridad, caído 503. |
| ledger 007/statement 008/check 010 futuros | Interfaces locales misma tx y niveles de lock explícitos; sin outbox financiero. Ausencia deliberada 409 para operación que los necesita; instalado fallando 503 sin anulación parcial. |
| Dispatcher/CompanyDirectory | Reusar PeriodicTask e inventario de tenants; cada empresa en su rol. No grants globales sobre hechos ni SMTP para mover dinero. |

## 9. Errores y recuperación

Cash ErrNotFound/ErrInvalidState/ErrRequestConflict/ErrOutcomeUnknown/
ErrCapabilityUnavailable/ErrIntegrity y FieldErrors nuevos, wrapping %w/errors.Is/As.
No ampliar ErrorCode 001; errores al cliente seguros, sin err.Error del proveedor.

| Causa | HTTP/code | Efecto y acción |
|---|---|---|
| Sesión/permiso/CSRF |401 unauthenticated/403 forbidden|Sin datos ni cambio; permiso antes de recurso/body. En comprobantes, el permiso exacto del dueño se exige tras leer la cabecera y antes del cuerpo.|
| ID ruta inválido o ajeno/hijo cruzado |404 not_found|Sin revelar existencia de otra empresa.|
| JSON tipo/fracción/desconocido/partes multipart |400 malformed_request|Sin efecto; corregir formato.|
| Semántica moneda/rango/importe 0/categoría/porcentaje/fecha |422 validation_failed|Sin efecto; FieldError por path sin valor.|
| Revisión vieja, archivo, request incompatible, dependencia o apertura existente |409 invalid_state|Rechazo de ese comando sin estado terminal; releer/corregir.|
| Nombre ocupado por otra cuenta activa (alta, renombre de activa, restauración) |409 name_taken|ErrorCode de 001 desde 0.6.0, no lo amplía. Sin efecto; renombrar una de las dos (una archivada se puede renombrar) y reintentar. La anulación que restauraría una cuenta con nombre ocupado responde 409 invalid_state.|
| Anular o adjuntar por la ruta común una operación de dueño project/quote |409 invalid_state|Definitivo para esta ruta, sin comando ni auditoría; usar la acción propia del proyecto o presupuesto.|
| Anulación que excedería rango, dependencia posterior de cheque/comercial |409 invalid_state|Toda operación sigue vigente; resolver causa en dueño.|
| Body/MIME |413 payload_too_large/415 unsupported_media_type|Sin referencia publicada.|
| DB/S3 temporal, cancelación interna, COMMIT no comprobado |503 service_unavailable|Recuperable; mismo request; no inferir rollback ni crear otro comando.|
| Error de programación/RLS/grant/corrupción previa |500 internal|Alerta segura, no responder importes parciales.|
| Void confirmado |200|Única transición terminal explícita; ninguna desanulación.|

No hay estado operation.failed para errores técnicos. Estados persistidos committed
y voided derivado del tombstone; operación ausente tras rollback no es terminal.
Un deadline/cancel del cliente puede impedir enviar respuesta, no garantiza rollback.

## 10. Seguridad y permisos

| Capacidad | Permiso de matriz 001 | Operador |
|---|---|---|
| Panel/ficha/historial/operación de caja | money_accounts.manage | No |
| Crear cuenta a cero / editar / archivar / restaurar | money_accounts.manage | No |
| Crear cuenta con apertura distinta de cero | money_accounts.manage + financial_operations.manage | No |
| Ingreso/gasto/transferencia/apertura/arqueo | money_accounts.manage + financial_operations.manage | No |
| Ruta compartida de anulación | movements.void; el dueño exige además sus permisos/guardas completos | No |
| Comprobante de operación cash | money_accounts.manage | No |
| Comprobante de operación ledger | party_finances.manage | No |
| Opciones para cobrar sin saldo | customer_receipts.create | Sí |
| Consultar costo a través 004 | projects.manage + project_costs.view | No |

Para crear cuenta, el middleware exige money_accounts.manage antes de lookup/body;
el servicio exige además financial_operations.manage si el inicial es distinto de
cero, antes de escribir. El contrato declara ese requisito condicional. La apertura
explícita mantiene ambos permisos. La ruta común de void solo exige movements.void
antes del dispatch; dueño cash exige además money_accounts.manage, y un dueño sin
caja aplica sus permisos propios sin exigir permiso de cuenta de dinero. Las rutas de
comprobantes exigen primero uno de los dos permisos posibles y después el del dueño
(DD-9); el contrato lo declara con x-permissions-any-of y x-owner-permissions.

Auth/permiso antes de lookup y decodificar; InTx valida pertenencia aunque handler
ya lo hizo. tenant desde Principal, nunca body/query. FK compuesta cubre referencias
cruzadas; RLS no reemplaza control de dueño/archivo. No `if role==admin` disperso.
El Operador no puede pedir saldo con balances.view, permiso para clientes/proyectos.

Datos sensibles: importes, saldos, costos, contado, descripciones, motivos,
comprobantes y referencias de terceros. Persistidos solo en su dominio, cifrado/
backups según despliegue, transporte TLS, bucket privado. Logs/audit genérico guardan
ids, actor, acción, UTC, categoría de resultado/campos cambiados; nunca valores
monetarios, texto libre, nombre del banco/cuenta, SHA ni key. Audit financiero
reconstruye qué por target operación y sus hechos inmutables, no copiando secretos.

Aplican BOLA/IDOR (tenant/padres), autorización de función (Operador), asignación
masiva (JSON estricto), consumo de recursos (64 KiB/archivo/listas), exposición de
datos en logs/cache. Sin URL arbitraria/HTML/OCR; texto plano no ejecutable. Canarios
de despliegue incluyen querys de filtros y cuerpos de arqueo, errores 404/405/500.

## 11. Estructura de paquetes

Árbol propuesto, no archivos creados por este diseño:

```text
internal/operation/       cabecera, comandos, estado y dispatch de dueño
  operation.go            tipos/puertos/errores
  owners.go               catálogo cerrado de dueños, tipos y puertas
  commands.go             lookup/recibo/huella versionada
  void.go                 dispatch, dueño obligatorio
  store/                  sqlc solo tablas operation
internal/cash/
  cash.go                 valores y puertos consumidores
  accounts.go             vida de cuenta y apertura
  balances.go             cálculo canónico de saldos, sin locks
  movements.go            ingreso/gasto/transferencia y PostInTx
  allocations.go          reglas exactas e integración de costo
  void.go                 planificación/anulación cash e invariantes
  counts.go               arqueo preview/confirmación
  attachments.go          publicación/bytes/retiro según dueño
  consistency.go          revisión independiente sin reparar dinero
  periodic.go             consistencia y limpieza en Dispatcher
  references.go           selector/vínculos históricos/lectura para 004
  http.go                 DTO/errores/contrato
  store/                  sqlc solo tablas cash
internal/app/             composición, seeder compuesto, rutas/adaptadores
internal/authz/           RequireAnyPermission, sin cambio de matriz
internal/settings/        referencias categoría InTx y nuevas claves de sistema
internal/project/         referencia/lock de costo y puerto consumidor, no cash import
internal/party/           referencia opcional propia, sin CC falsa
```

Interfaces pequeñas del consumidor evitan ciclos. No repositorio genérico, nuevo
paquete money compartido ni framework financiero. settings.Money/project.SignedMoney
siguen propios: coherencia de contrato no obliga a extraer plataforma prematuramente.
Nombres funcionales; T-006 solo en comentarios de trazabilidad, nunca archivos/tests.

## 12. Observabilidad y operación

### 12.1 Señales

Eventos cash_command_committed/conflict, cash_commit_uncertain, cash_invariant_failed,
cash_attachment_publish_failed/missing/cleanup_failed, cash_consistency_completed/
incomplete. Campos permitidos: request técnico/tenant/operation/account UUID en logs
restringidos, kind/outcome/stage/code cerrados. Métricas expvar actuales, etiquetas
solo operación / resultado / tramo: latencias comando/consulta, esperas de mutex,
comandos confirmados/replay/conflicto, fallas de consistencia/unknown y bytes S3.
Nunca tenant/id/cuenta/moneda+importe/texto como etiquetas de cardinalidad abierta.
Trazas tx/ref/project_lock/cash_lock/read/publish, sin parámetros sensibles.

### 12.2 Comprobación SC-002

`cash_consistency` es PeriodicTask al arrancar y cada 24 h; CompanyDirectory reutiliza
el inventario existente. Por empresa usa una tx REPEATABLE READ READ ONLY con el rol
de esa empresa y **sin row locks** de CashBook, cuentas, proyectos ni operations.
Todos los lotes y ambos caminos de cálculo observan ese mismo snapshot. El presupuesto
es 60 s por empresa y 300 s total; cursor justo retoma en la siguiente corrida.

Se introduce el puerto explícito TenantReadSnapshots.InTenantReadSnapshot (§7),
satisfecho en platform/db durante fase 7. El runner fija aislamiento/acceso en BEGIN
mediante opciones de pgx **antes** de setRole, que hoy ya ejecuta SELECT sobre
pg_auth_members. No vale ejecutar SET TRANSACTION en el callback después de esa
consulta. Mantiene SET LOCAL, vínculo tenant, callback a lo sumo una vez y el único
retry de entrada pre-callback del runner actual; no cambia InTenantTx ni habilita
Commit desde db.Tx. Tampoco configura defaults de sesión que puedan fugar al pool.
La tarea exige este proveedor y falla explícitamente si falta; no cae silenciosamente
a READ COMMITTED ni toma el mutex por 60 s. cash sigue consultando solo sus tablas;
OperationAuditFacts/Validity se piden a operation con esa misma db.Tx.

Compara el cálculo canónico con recomputación independiente de movimientos y tombstones
en orden; valida monedas, rangos, prefijos, transferencias de dos patas, apertura
vigente única y suma de costos ≤ origen. No UPDATE/DELETE ni reparación automática.
Sin caché, prueba implementación/corrupción, no dos saldos materializados. Las
transacciones de snapshot pueden retener versiones MVCC y recursos hasta el deadline;
se miden duración y carga sin bloquear los escritores interactivos de caja.

El control invoca el mismo BalancesInTx que usa el panel, no una copia ni el método de
servicio que toma FOR SHARE antes de calcular. Dentro de esta tx READ ONLY cualquier
cláusula de lock de fila falla, por eso la separación de §7.1 es condición para que la
tarea funcione. La recomputación independiente no reutiliza ese cálculo.

Métrica última corrida completa UTC, empresas revisadas y anomalías; resultado
incompleto → −1/desconocido, last_complete no avanza. Alertar antigüedad >26 h y
cualquier anomalía. No declarar SC cumplido con una muestra parcial.

### 12.3 Runbook

| Señal | Primer diagnóstico y acción |
|---|---|
| Commit unknown/cliente sin respuesta | Buscar tenant/request con el lock de reconciliación del dueño (DD-3); si hay recibo devolverlo; conservar request si no se puede probar. No reenviar con id nuevo ni crear contra-movimiento. |
| Saldo/transferencia/costo inconsistente | Alertar y restringir operación afectada; cotejar hechos/tombstones/audit en acceso autorizado, último despliegue y escritor de 007/010. No editar saldo ni borrar filas. Corrección por nuevo diseño/operación válida. |
| Mutex lento/deadlock | Revisar tiempos por nivel, orden projects UUID → subrecursos propios → CashBook; N+1/consultas sin índice y IO bajo lock. No reintentar callback a ciegas. |
| Selector muestra saldo o tipo especial | Incidente de autorización, deshabilitar ruta/exposición hasta corregir DTO y probar ambos roles. |
| Comprobante pending/missing | Separar Put/commit/Get/Delete; no borrar objeto si referencia activa; recuperar backup ante missing. Dinero confirmado no se vuelve a cargar. Vale igual para operaciones ledger. |
| Consistency incomplete o gauge −1 | Revisar inventario/DB/tenant/grants/backlog/última corrida completa; no interpretar como cero anomalías. Si falla en la primera empresa con error de tx de solo lectura, una consulta del cálculo canónico lleva cláusula de lock. |
| Void 409 operación externa | Ver el dueño: project/quote se anulan por su ruta propia; en ledger revisar adaptadores y dependencias 010/008. No anular CashMovement solo. |
| Caja efectivo o categoría duplicada/faltante | Revisar migración/seeder/claves; preservar renombres y configuración existente. Nunca reconocer por texto. |

### 12.4 Despliegue

D-1: proxy/CDN/APM/app no registran body/query/importes/motivos/bytes/keys; canarios
reales antes de producción. D-2: bucket privado/HTTPS/backups de BD+objetos, no cache
de JSON sensible ni service worker financiero. D-3: migraciones antes de arranque,
readiness con schema esperado actualizado en implementación; backfill atómico y
FORCE RLS restaurado. D-4: nuevas tablas con grants a rol empresa existente y futuro,
sin privilegios globales de negocio. D-5: tareas Dispatcher/alertas probadas con
entorno real y muestra completa. Son requisitos, no verificaciones ya ejecutadas.

## 13. Performance y verificación

Targets NFR-001/003 de spec son propuestos y no medidos. Dataset 100 cuentas,
20000 movimientos/3 años, 100 proyectos, categorías/tenants separados; 20 calentamientos
y 200 muestras secuenciales por operación, p95 en la muestra 190, entorno/CPU/Go/PG declarados.
Medir panel/historial simple+filtros, gasto 100 imputaciones, transferencias/void
retroactivo con recomputación de prefijos, arqueo y contención 5 escritores por tenant.
Preservar exactitud antes que optimizar. Índices tenant/account/date y
tenant/project/operation, referencias por lote y sin transferencia S3 bajo DB lock.
Si supera 500 ms, instrumentar primero el recálculo completo de prefijos/vigencia/
total por moneda bajo CashBook y optimizar consultas/lotes/índices. M-3 conserva
estas garantías; recortarlas exige volver al diseño y no es decisión de implementación.
SC-001<20 s se verifica luego con frontend/usuario real; no se deriva de p95 API.

## 14. Decisiones registradas y aprobaciones pendientes

Canónicas en spec: P-1 operación común/007; P-2 apertura/archivo/identidad; P-3
imputaciones y proyectos multimoneda; P-4 fechas/acumulado; P-5 comprobantes;
P-6 arqueo/categorías. Todas en opción A, registradas en la sesión 2026-12-18.
Las seis preguntas quedan resueltas. También se registraron M-5 A (caja sembrada sin
piso), I-3 (arqueo a hoy) y M-3 (conservar rangos) el 2026-12-18. El usuario aprobó
006 y 007 juntas el 2026-12-19, después de la revisión final.

007 implementa su integración antes de activar 004
fases 7/8. 006 puede implementarse bajo P-1 A sin tablas CC,
pero no acreditar operación caja+CC solo con doble de prueba. No aprobar 005 con puertos
provisionales. Cheques 010
y extractos 008 tienen gates propios; interfaces NeverInstalled solo para módulos
que nunca tuvieron datos, no para ocultar fallas/desinstalaciones.

## 15. Riesgos

| Riesgo | Mitigación/trade-off |
|---|---|
| Frontera 006/007 que cambie al implementar 007 | Base mínima aprobada junto con 007, requisitos de integración explícitos, volver a aprobar 005 después; no DDL de CC en 006. |
| Catálogo publicado que se lee como permiso para usar dueños futuros | CHECK de 006 solo acepta cash; cada consumidor lo amplía en su migración aprobada (DD-12). |
| Serialización de escritores de caja del tenant | Simplicidad/consistencia de agregados; lectores SHARE compatibles y consistency sin mutex. Medir contención de cinco escritores y comprobantes; ningún IO bajo lock. |
| Dueño externo escribe antes de tomar su fila superior | Su reconciliación daría un falso «no se registró». Regla explícita en DD-3, prueba en B403 y obligación de prueba en cada spec consumidora. |
| Redondeo porcentajes que excede gasto | Rechazo íntegro 422 explicado por P-3, usuario corrige por importes; no pérdida silenciosa de centavos. |
| Anular historia cambia saldo de cuenta archivada | Restaurar atómicamente con aviso bajo P-2, conserva archivo con saldo cero y sin restricción de antigüedad. |
| Comprobante separado confundido con gasto perdido | Recibo estable y estado visible al frontend; request de archivo distinto al monetario, no recargar dinero. |
| SQL suma/reporte cambia reglas de vigencia | Una definición de tombstone, pruebas independientes/consistency, consumidor 007/009 debe respetarla. |
| Costos 006 sin guard 004 | Guarda histórica compuesta desde fase 2, aunque resumen financiero siga unavailable. |
| Tarea parcial considerada consistente | Gauge −1/last_complete/backlog con alerta; no autocorrección de dinero. |

## 16. Matriz de mantenimiento

| Cuando cambie | Actualizar en mismo cambio |
|---|---|
| Endpoint/required/errores/permisos | OpenAPI 006, plan §8/9/10, contract/rutas, cliente derivado en su fase. |
| Dueño, tipo, clasificación, puerta de anulación o permiso de comprobante | DD-12, ADR-042, enums de OpenAPI, CHECK del data-model y la spec del consumidor. |
| Vigencia/operación/void/puerto 007 | ADR-042, modelo y todos los consumidores 006/007/004/005/008/010; nuevo ADR si Accepted. |
| Locks/snapshot/rango/agregación/reconciliación | ADR-043, DD-2/3/4, §7.1, data-model, casos concurrencia/prefijos y runbook. |
| Imputación/costo/moneda | P-3, DD-6, consumidor 004 fase 9 y contratos/research/test exactos. |
| Cuenta/apertura/arqueo/categorías | P-2/P-6, ADR-044, backfill/seeder/modelo y pruebas de 002/001. |
| Comprobante/limpieza/privacidad | P-5, protocolo/contrato/S3/periodic, 007 §8 y operación despliegue/canarios. |
| Targets/entorno/chequeos | spec/tasks/evidencia/reporte, sin presentar medición histórica como actual. |

## 17. Integraciones pendientes y validación de diseño

004 fases 7–9 siguen pendientes; 006 provee referencias/vínculos/costos, no llena
FinanceSnapshot operativo con supuestos. 005 plan/research/modelo/puertos en rama
remota leídos como antecedente provisional, su P-1 B decide orden, no DDL financiero.
008 necesita soltar conciliación en misma tx; 009 clasificar apertura/transferencia/
arqueo y separar moneda; 010 crear cuentas especiales y guardas de dependencias.

Resultados reales del lint/contrato/diff y limitaciones se registran en
[research.md](research.md), sección Verificaciones del diseño. El reporte de la
ronda de correcciones se entrega por separado al usuario, sin rutas de equipo en
los documentos del proyecto.
No hay código/migraciones/tests ejecutables/ui.md en este entregable. El índice ADR reserva
038–041 de PR #151 y agrega 042–044, Accepted el 2026-12-19.
