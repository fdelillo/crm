# Plan técnico (backend): Cuentas de dinero

**Spec**: [spec.md](spec.md) · **Fecha**: 2026-12-17 · **Autor**: backend-architect
**Estado**: Diseño pendiente de revisión y aprobación. P-1…P-6 A son decisiones
registradas en la sesión 2026-12-18 de spec.md; ADR-042…044 siguen Proposed.
Ningún documento habilita implementación por sí solo.

## 1. Constitution Check

| Principio | Estado y evidencia |
|---|---|
| I. Simplicidad | ✅ Caja en el monolito, una acción monetaria por pedido, sin contabilidad formal, colas financieras, caché de saldos ni servicio adicional. Foto posterior no duplica el gasto. |
| II. Configuración genérica | ✅ Categorías/monedas/nombres existentes, sin reglas por rubro. Caja efectivo en moneda base al alta. |
| III. Aislamiento | ✅ tenant_id en cada tabla/consulta; FK compuestas, FORCE RLS y rol de empresa. Barridos DB/HTTP/S3 reales previstos. |
| IV. Integridad del dinero | ✅ int64 + moneda, rango ADR-029, ambos importes originales, sin float/tasa guardada; saldo derivado, tombstone único e InTx completo. |
| V. SDD | ⚠️ P-1…P-6 A resueltas y registradas el 2026-12-18; el diseño sigue pendiente de revisión y aprobación de sus artefactos antes de implementar. Sin excepción constitucional. |
| VI. Tests primero | ✅ Cada fase lleva [T] Red/Green/Refactor y prueba de sus invariantes. SQL/locks reales; contrato canónico validado por borde. |
| VII. Mobile-first | ✅ JSON acotado, paginación y selector reducido; SC-001 requiere frontend posterior. Sin offline. |
| Stack/convenciones | ✅ Go/REST/PostgreSQL/React-TypeScript/OpenAPI/S3; monolito, docs ES/código EN, fechas UTC para instantes. |

No se solicita excepción constitucional. La señal de V es una puerta de revisión y
aprobación del diseño; las clarificaciones P-1…P-6 ya están resueltas. La tasa implícita es
solo visual: ni tabla, payload persistido, auditoría, huella retenida o log la guardan.

## 2. Contexto técnico

Brownfield sobre main `58fbdcd`, rama documental `docs/006-money-accounts-design`.
PR #119 (`985a92c`) y el diseño 004 son referencia de estructura y profundidad.
001–003 y el núcleo operativo 004 existen; 005–010 son diseños/borradores. 005 en
`origin/docs/005-quotes-design` propone puertos consumidores provisionales: no
constituyen contrato aprobado de 007 ni cambian este diseño por autoridad propia.

Stack abierto en go.mod: módulo github.com/fdelillo/crm, Go 1.27/toolchain 1.27.5,
chi 5.3.2, pgx 5.11.0, goose 3.28.0, minio-go 7.3.0, sqlc por tools.mod,
testing nativo/libopenapi. PostgreSQL 18 de README/fixtures. No nueva dependencia.
Makefile fija versión y `make check` = lint + unitarias -race + integración -race.

| Evidencia leída | Qué existe y qué exige el cambio |
|---|---|
| internal/settings/seeder.go, industrytemplate/catalog.go, tenant/service.go | Seed(ctx,tx,tenant,template) participa en el registro, cuatro escrituras de configuración. No crea cuentas; 006 compone sembrado de caja sin importar cash desde settings ni rehacer configuración. La firma Seed no trae moneda;
  cash usa un puerto BaseCurrencyInTx de tenant en esa tx, no supone ARS. |
| internal/settings/categories.go/references.go y migración 00010_company_configuration.sql | Category income/expense y tipo inmutable, cinco system_keys, archivo lógico y claves únicas. Hay referencias InTx de etapas, **no** de categorías financieras; se proponen nuevas firmas. |
| internal/project/project.go/links.go/http_financial.go | FinanceSnapshot real solo tiene Balance; Finance/Costs unavailable, CommercialLinks real y NoCommercialLinks explícito. No existen snapshot completo de costos ni ApplyQuoteApprovalInTx. |
| internal/project/update.go y plan 004 DD-4/5 | LockProject y guarda histórica. Una imputación de 006 debe bloquear cambio de identidad aun anulada, sin activar resumen financiero de 007. |
| internal/platform/db/db.go | SET LOCAL rol ligado, db.Tx sin Commit, callback nunca reintentado tras comenzar; no expone clasificación fiable de COMMIT incierto. Reconciliar por comando. |
| internal/authz/authz.go | Matriz única de 16 permisos; Operador tiene customer_receipts.create/balances.view, no money_accounts.manage ni movements.void. |
| internal/party/references.go/roles.go | NO KEY UPDATE y orden party → role; no importar store ni quitar RoleBalances cuando llegue 007. |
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
    C --> OP[operation cabecera comandos y tombstone]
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

operation conoce un dueño estático `cash` y, en futuras entregas, `ledger`/`check`;
no persiste callbacks, plugins o SQL libre. Su dispatcher recibe implementaciones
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
    C->>D: lock cash_book y leer hechos vigentes
    C-->>A: saldo y movimientos exactos
```

No saldo inicial mutable en money_accounts. Se almacena como operación opening y
movimiento positivo/dirección, salvo cero. La fecha de apertura cero se conserva
en cuenta como límite inicial hasta una apertura posterior explícita. Primer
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
    C->>D: cash_book y cuentas UUID NO KEY UPDATE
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
toma únicamente su mutex/cuentas al nivel inferior. Ningún HTTP interno ni outbox.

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
    C->>D: mutex cuenta y movimiento caja en su moneda
    alt falla caja o CC o auditoría
        L->>D: ROLLBACK todo
        L-->>U: error sin cobro parcial
    else todo válido
        L->>D: COMMIT único
        L-->>U: recibo de cobro sin saldo caja al Operador
    end
    U->>O: Admin solicita anular operación
    O->>L: delegar al dueño completo
    L->>D: mismos locks guardas y tombstone audit comando
    L-->>U: operación completa anulada o ningún cambio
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
Voided a Committed: la corrección crea otra identidad.
 Una única fila
operation_voids excluye todos los efectos asociados por operación; no se actualiza
cada CashMovement/LedgerEntry. 007 debe usar esa misma definición de vigencia.
Antes de instalar 007, no pueden existir operaciones ledger legítimas. Si quedan
datos tras un despliegue anterior, arranque rechaza retirar su adaptador.

006 no decide FIFO/aplicaciones de compra, fuentes comerciales ni anulaciones de
aprobación: la guarda de dueño debe mantener sus reglas. No anular una pata de
cobro desde cash saltando el guard de ledger. No anular directamente operación
approved_quote saltando quote/project: 007 deberá coordinar el dueño comercial
correspondiente y las restricciones de 004/005 en su diseño.

### 4.5 Archivo y consulta consistente

Todo escritor de caja y todo lector de saldos toma cash_book por empresa con
NO KEY UPDATE. Así múltiples queries bajo READ COMMITTED ven una sola foto de
caja sin exigir cambiar TxRunner. Listar cuentas/saldos/totales usa ese lock y
lee datos por lotes; no hace un pedido por cuenta. Una operación de varios
proyectos toma primero todos sus proyectos, manteniendo snapshots de costos de 004.

Archivo comprueba saldo cero y expected_revision bajo ese mutex/cuenta, sin
concurrir con una entrada. Anular puede afectar una cuenta archivada: si dejaría
saldo distinto de cero, la restaura en esa misma tx y devuelve advertencia
`account_restored`; el archivo exige cero en todo estado confirmado. Este detalle
forma parte de P-2 A. Nunca se bloquea una anulación por antigüedad o fecha de cierre.

### 4.6 Arqueo

Vista previa de solo lectura recibe contado SignedMoney y fecha, devuelve saldo
actual/diferencia/version de actividad. Confirmar envía esos mismos datos y
expected_activity_revision; bloqueo cash_book+cuenta, recalcular, comparar versión,
crear operación cash_count y prueba del contado/saldo anterior/diferencia. Diferencia
cero conserva operación/arqueo sin movimiento cero; diferencia no cero produce un
movimiento con categoría sistema de su sentido. No genera ingreso operativo, costo
ni CC; 009 decidirá presentación de ajustes separada, no mezclarlos sin etiqueta.

### 4.7 Comprobante y fallos

Después de dinero confirmado, POST multipart a la operación cash, con request_id
y file, sin transacción abierta durante Put. Validar firma/tamaño/dimensiones,
guardar key nueva por intento, luego tx breve bajo operación para revalidar dueño,
slot vigente y request, insertar referencia/auditoría/comando y confirmar. Un
replay ya confirmado se responde antes de tocar S3. No se exige operación vigente:
la evidencia de una operación anulada sigue permitida, y no modifica su dinero.

```mermaid
sequenceDiagram
    actor A as Administrador
    participant C as cash
    participant S as ObjectStorage
    participant D as PostgreSQL
    A->>C: adjuntar a operación confirmada
    C->>D: preflight breve y replay
    C->>S: Put objeto privado de intento
    C->>D: BEGIN operación slot request referencia audit
    C->>D: COMMIT
    alt commit conocido
        C-->>A: 201 mismo comprobante
    else commit incierto
        C->>D: releer bajo operación y request
        alt rollback y ausencia de referencia probados
            C->>S: Delete solo objeto propio no referenciado
        else imposible probar
            C->>C: conservar blob privado y emitir señal segura
        end
        C-->>A: resultado probado o 503 recuperable
    end
```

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
| EXIST-5 | LockProject protege identidad y snapshots | Cada costo/anulación toma todos los proyectos antes de operación/caja. |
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
| INV-9 | Operador nunca recibe caja/costo/comprobante/saldo por selector, errores o recibos de 007 | B103/B203/B701 |
| INV-10 | Identidad de cuenta fija con cualquier historia; archivo solo saldo cero en estado confirmado | B301/B401 |
| INV-11 | Todo escritor respeta orden de locks; lectura panel y costos consistente bajo respectivos mutex | B201/B301/B403/B701 |
| INV-12 | Arqueo no confirma preview obsoleta, cero no produce movimiento, diferencia auditable | B601 |
| INV-13 | Historial/costos nunca permite cambiar identidad deproject aun anulado; no activa proveedor falso | B203 |
| INV-14 | Referencia de archivo activa tiene objeto publicado; resultado incierto conserva evidencia | B501/B503 |
| INV-15 | Ningún dato monetario/texto/tasa / key/digest se registra en infraestructura o auditoría genérica | B701 |
| INV-16 | Todos los saldos prefijos/totales expuestos están en rango SignedMoney; agregación entera comprobada | B301/B701 |
| INV-17 | Una Caja efectivo por tenant sembrada una vez; claves arqueo existentes renombradas no se pisan | B101/B601 |

No se cambia autoridad de CC ni operaciones financieras de proyecto del ADR-035.
La propuesta incorpora operación técnica compartida, guarda de costos en 004 y
sembrado en 001/002: son deltas explícitos de P-1/P-6 A registradas, sujetos a revisión
y aprobación del diseño.

## 6. Decisiones locales (DD-n)

### DD-1 — Dos libros y una operación → P-1, ADR-042

CashMovement propio de 006 y LedgerEntry futuro 007 son libros separados. operation
solo aporta cabecera/comandos/tombstone; no catálogo de asientos, JSON de efectos,
saldo universal ni cuentas polimórficas. Una operación cash tiene tipo opening,
direct_income, direct_expense, transfer o cash_count. Otros dueños se agregan por
migración y diseño de su spec, no enum que autorice desde ya todos los casos.

### DD-2 — Orden global de locks y consistencia → ADR-043

Tomar solo niveles necesarios: settings (tenant_settings si se usa, luego categorías
por UUID) → parties UUID y roles → contador deproject si alta futura → projects UUID
→ subrecursos comerciales/operación UUID → cash_book de empresa → money_accounts UUID
→ hechos propios/auditoría/comando. Solo NO KEY UPDATE en filas referenciables. No
lock tardío de settings/party/project después de cash_book. Snapshot de costos 004
ya tiene project lock y lee imputaciones sin tomar cash_book; escritores lo
respetan, no se produce ciclo lectorproject → cash_book/lectorpanel → project.

Plan de anulación obtiene previamente, sin locks, referencias inmutables de todos
los participantes; luego adquiere niveles en orden y revalida operación/guardas.
No descubre y bloquea proyectos adicionales después de tomar cash_book. Adjuntos
solo operación, no cash_book ni cuentas. Edición/archivo/restauración de cuenta
solo cash_book → cuenta. Consulta panel solo cash_book, sin bloquear operaciones o
proyectos después. No lock de tenant/user inventado por cash; Authenticate existente
revalida actor y su protocolo de 001 se preserva.

Mutex por tenant serializa incluso movimientos de cuentas diferentes: costo
consciente de simplicidad para pyme y permite comprobar totales por moneda seguros.
No es caché: cash_book guarda solo revisión de actividad, nunca centavos. Si la
medición demuestra contención se vuelve al diseño, no se cambia a cache en código.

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

Si runner devuelve error después de escrituras candidatas, nueva tx con presupuesto
5 s independiente de cancelación y mismo lock estable (cash_book, u operación para
archivo) espera fin anterior y busca comando. Presencia/huella prueba confirmación,
ausencia después de adquirir mutex prueba rollback. Si no se consigue lock/DB,
503 outcome unknown, conservar request/payload; usuario reenvía el mismo request.
No devolver falso fracaso definitivo ni compensar una operación monetaria inversa.
Un fallo antes de escribir es recuperable con el mismo pedido, sin estado failed.

### DD-4 — Dinero y rango

Money compartido 001, 0…9007199254740991; movimientos >0; SignedMoney local
−MAX_SAFE…MAX_SAFE para saldos/inicial/contado/diferencia. Transferencia positiva
en cada moneda sin cociente persistido. math/big estándar o suma/multiplicación
entera comprobada para intermedios; no SUM de importes como autoridad decimal.
Lectura de filas bigints y acumulación comprobada en Go permite evitar overflow
de bigint y tipos NUMERIC como modelo monetario.

Antes de confirmar, bajo cash_book, validar saldo final y cada prefijo cronológico
afectado por alta retroactiva/anulación; además total actual de todas las cuentas
por moneda. Rechazar 422 si un comando nuevo excede rango,409 si anulación no se
puede representar; jamás confirmar algo que después rompe el JSON. La misma regla
se impone al PostInTx de 007/010. Corrupción previa detectada en lectura es 500+alerta,
no se recorta importe ni se retorna éxito parcial. Una consulta histórica con filtro
de cuentas puede formar un subtotal fuera de rango aun cuando cada cuenta y total
actual son válidos; se rechaza esa consulta íntegra con 422 en as_of, no se declara
corrupción ni se devuelve subtotal recortado. Costos agregados siguen rango y
errores del contrato 004 al integrarlos; no limitar solo el tamaño de una página.

### DD-5 — Cuentas y apertura → P-2

Tipos regulares cash/bank/wallet/other; cheques third_party_checks/own_checks_pending
son reservados al futuro 010.006 rechaza crearlos o moverlos por API manual. Campo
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
La creación de cuenta a cero solo conserva opening_date en cuenta, sin operación.
Una apertura explícita, aun cero, fija identidad por historia; máximo una apertura
vigente por cuenta y su fecha no posterior al primer
movimiento ordinario vigente. Cargar retroactivo antes de apertura se rechaza 422;
anular apertura está permitido y deja historial, no fecha de cierre. Estado de
cuenta cero inicial usa opening_date del alta hasta una apertura nueva válida.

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
Historial descendente por effective_on,created_at,id; acumulado matemático en orden
ascendente equivalente. Filtros from/to/category/party/project/status son combinables,
acumulado usa filas ocultas y saldo actual independiente del rango. Proyecto filtra
movimientos con imputación o referencia aportada por 007, no suma costos como caja.
status all default, active/voided optativos; anulados aportan 0 y muestran motivo.
Paginación 20,1…100, offset≤1000000, has_more por limit+1; cambios entre páginas pueden
repetir/saltar filas, cada respuesta internamente consistente. as_of opcional en
panel/cuenta limita fecha con estado vigente hoy; no libro bitemporal ni cierre.

### DD-8 — Anulación y participantes → P-1, ADR-042

API canónica POST /operations/{operationId}/void; movimiento expone operation_id.
No endpoint DELETE movimiento ni anular una pata. operation_voids única por
tenant/operation, reason 1…2000, actor/UTC. Nuevo request sobre operación ya anulada
devuelve recibo no-op preservando primer motivo/autor, sin otra auditoría; mismo
request con motivo distinto 409. Una anulación directa quita costo derivadamente
por el mismo tombstone y bloquea projects implicados. Solo Admin movements.void.

008 debe proporcionar participante transaccional que devuelva líneas conciliadas
a pendiente conservando historia; usar misma tx y guard de movimiento vigente al
conciliar.006 incluye puerto explícito NeverInstalled y falla cerrado si hay
conciliaciones reales sin adaptador; no acceso a statement store ajeno.010 debe
aportar guard de dependencias de cheque y su propio dueño; rechazo no inserta
tombstone del cobro original. No un registro abierto de hooks tras Commit.

### DD-9 — Comprobantes → P-5

Un slot vigente por operación cash, filas históricas retiradas. Multipart una parte
request_id y una file, body ≤ 15 MiB+64 KiB; MIME por firma, no filename. JPEG/PNG hasta
12000/lado y 40M píxeles con DecodeConfig; PDF solo firma/tamaño, sin prometer antivirus
ni parseo completo. No nombre original persistido ni devuelto; key UUID privada por
intento, digest para huella, bytes fuera de logs. Descarga auth antes de ETag/304,
private,no-cache,nosniff,imagen inline/PDF attachment, filename servidor. Metadatos
no-store. Solo Admin money_accounts.manage; retiro también requiere ese permiso.
Comprobante de ledger futuro lo decide 007, no se mezcla en respuestas 006 por accidente.

Limpieza tras retiro: tarea `cash_attachment_cleanup` del Dispatcher, al arrancar y
cada hora, catálogo de empresas por tenant.ListTenantIDs/CompanyIDs, rol de cada
empresa, hasta 50 candidatas mayores de 15 min por tenant, máximo 60 s por tenant / 300 s
por corrida y Delete 5 s sin conexión retenida, cursor justo por tenant. Gauge total
o−1 si parcial; marca object_deleted_at solo tras Delete probado. No procesa objetos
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
}
type PartyReferences interface {
    LockPartyReferenceInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (PartyReference, error)
}
type Operations interface {
    FindCommandInTx(context.Context, db.Tx, CommandIdentity) (CommandLookup, error)
    CreateInTx(context.Context, db.Tx, NewOperation) (OperationDraft, error)
    RecordCommandInTx(context.Context, db.Tx, CommandIdentity, CommandReceipt) error
    GetInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (OperationState, error)
    ValidityInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]OperationValidity, error)
    ReferencesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]OperationReference, error)
    AuditFactsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (OperationAuditFacts, error)
    MarkVoidedInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, VoidInput) (VoidReceipt, error)
}
// Declarada por operation, satisfecha por cash y futuros dueños completos.
type VoidOwner interface {
    VoidOperation(context.Context, authz.Principal, uuid.UUID, VoidInput) (VoidReceipt, error)
}
// Declaradas por consumidor ledger 007; cash las satisface sin importar ledger.
type CashPosting interface {
    PostInTx(context.Context, db.Tx, authz.Principal, Posting) (PostingReceipt, error)
    PrepareVoidInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (CashVoidReferences, error)
    ValidateVoidInTx(context.Context, db.Tx, authz.Principal, CashVoidReferences) (CashVoidResult, error)
}
// Declarada por consumidor project; cash implementa y app combina con 007.
type DirectCosts interface {
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, CostPageFilter) (DirectCostSnapshot, error)
    HasCommittedProjectLinksInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
// Declarada por dueño de anulación;008 implementará tras aprobar su diseño.
type Reconciliations interface {
    Available() bool
    ReleaseCashMatchesInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID, uuid.UUID) error
}
type Authors interface {
    AuthorsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]AuthorReference, error)
}
type CompanySettings interface {
    BaseCurrencyInTx(context.Context, db.Tx, uuid.UUID) (string, error)
}
type CompanyDirectory interface {
    CompanyIDs(context.Context) ([]uuid.UUID, error)
}
```

OperationDraft es un handle opaco de operation, obtenido solo al crear cabecera en
la misma db.Tx y ligado a esa instancia de tx/tenant/actor/dueño; no se reconstruye
desde un UUID ni se reutiliza en otra transacción. Posting exige ese handle.

Posting contiene la identidad de cabecera nueva, EffectiveOn, movimientos
ordenados {AccountID,Direction,Money,CategoryID?,PartyID?,ProjectID?} y clasificación
tipada compatible con dueño. PostInTx **no acepta** usuario arbitrario/tenant en
JSON, ni crea/anula cabecera, ni fija CC. Comprueba operación del mismo tenant,
no anulada y dueño autorizado, referencia cuenta/moneda, rango y no publicación
duplicada: UNIQUE(tenant,operation,line_number). Un grupo repetido debe ser idéntico
o conflicto; no agregar nuevas patas después de confirmar la operación. Su uso se
permite solo dentro de construcción de operación nueva por la aplicación.

CashVoidReferences trae ids inmutables de cuentas/movimientos/proyectos para plan de
locks; no saldos capturados como autoridad. ValidateVoidInTx corre tras locks
superiores y toma cash_book/cuentas, calcula estado hipotético y devuelve cuentas
a restaurar; el dueño inserta tombstone/restauraciones/audit en la misma tx. No
separa publicación del hecho de su anulación en otra confirmación. Reconciliaciones
008 lockea después de cuentas sin lock superior; conciliar deberá mismo orden.

DirectCostSnapshot: items paginados con operación/origen/fecha/importe/categoría,
totales de **todas** las imputaciones vigentes por moneda y has_more; no MoneyAccount,
saldo caja, contacto de empleados ni costo de un pago. HasCommitted… no filtra void.
Una futura interfaz ProjectCosts completa la define 004/007, no se afirma que existe.
Las proyecciones fuente 006 se agregan sin doble conteo con 007 en 004 fase 9.

### 7.1 Lecturas por lote sin invertir locks

Todos los métodos *InTx de lectura siguientes son contratos nuevos, sin lock, sin tx
propia y sin acceso desde cash/store a tablas ajenas. Cash consulta sus hechos y reúne
operation_ids distintos; Operations.ValidityInTx lee operations/tombstones en lotes de
hasta 1.000 ids y devuelve {OperationID,Exists,Voided}. Un id faltante frente a una FK
válida es integridad 500, no «vigente por defecto». No llamar GetInTx por movimiento.
Con 20.000 operaciones hay como máximo 20 lotes, no 20.000 consultas individuales.

ReferencesInTx resuelve en lote las cabeceras/tombstones de la página/operación autorizada
con kind/owner/effective_on/created_at/actor_id y void{ID,reason,actor_id,created_at};
no devuelve nombres ni importes de caja/CC. Para página 20/100, un lote. CategoriesInTx
lee id/name/type/system_key/archived para ids históricos incluso archivados, sin usar
LockCategoriesInTx después de CashBook/Project. AuthorsInTx, puerto nuevo satisfecho
por identity mediante composición app, resuelve ids/nombres de usuarios de la empresa,
incluidos desactivados, sin email/credenciales. La autoridad del nombre es su módulo;
no JOIN con users/categories desde cash/store ni snapshots de contacto inventados.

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
| POST /operations/{operationId}/void | Apertura fase 1, directos/costos fase 2, transferencia fase 3, participantes fase 4 y arqueo fase 6; siempre íntegra |200|1/2/3/4/6|
| GET/POST /operations/{operationId}/attachments | Historia / subir un comprobante vigente |200/201|5|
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
| PostgreSQL mediante db.TxRunner | Contexto del request y timeouts existentes; sin callback retries. Reconcilia en tx nueva≤5 s; unavailable 503, corrupción/privilegio inesperado 500. |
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
| Sesión/permiso/CSRF |401 unauthenticated/403 forbidden|Sin datos ni cambio; permiso antes de recurso/body.|
| ID ruta inválido o ajeno/hijo cruzado |404 not_found|Sin revelar existencia de otra empresa.|
| JSON tipo/fracción/desconocido/partes multipart |400 malformed_request|Sin efecto; corregir formato.|
| Semántica moneda/rango/importe 0/categoría/porcentaje/fecha |422 validation_failed|Sin efecto; FieldError por path sin valor.|
| Revisión vieja, archivo, request incompatible, dependencia o apertura existente |409 invalid_state|Rechazo de ese comando sin estado terminal; releer/corregir.|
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
| Crear/editar/archivar/restaurar cuenta | money_accounts.manage | No |
| Ingreso/gasto/transferencia/apertura/arqueo | money_accounts.manage + financial_operations.manage | No |
| Anular completa | movements.void (y lectura de caja para ruta 006) | No |
| Comprobante financiero | money_accounts.manage | No |
| Opciones para cobrar sin saldo | customer_receipts.create | Sí |
| Consultar costo a través 004 | projects.manage + project_costs.view | No |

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
  commands.go             lookup/recibo/huella versionada
  void.go                 dispatch, dueño obligatorio
  store/                  sqlc solo tablas operation
internal/cash/
  cash.go                 valores y puertos consumidores
  accounts.go             vida de cuenta y apertura
  movements.go            ingreso/gasto/transferencia y PostInTx
  allocations.go          reglas exactas e integración de costo
  void.go                 planificación/anulación cash e invariantes
  counts.go               arqueo preview/confirmación
  attachments.go          publicación/bytes/retiro
  consistency.go          revisión independiente sin reparar dinero
  periodic.go             consistencia y limpieza en Dispatcher
  references.go           selector/vínculos históricos/lectura para 004
  http.go                 DTO/errores/contrato
  store/                  sqlc solo tablas cash
internal/app/             composición, seeder compuesto, rutas/adaptadores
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

`cash_consistency` PeriodicTask al arrancar/cada 24 h; CompanyDirectory reutiliza
inventario existente. Por empresa, tx propia y cash_book, máximo 60 s/tenant,300 s total,
cursor justo retoma en siguiente corrida. Comparar cada saldo calculado por lector
canónico con recomputación independiente de movimientos+tombstones en orden; validar
monedas/rangos/prefijos, transferencias dos patas y apertura vigente única, sumas de
costos ≤ origen. No UPDATE/DELETE ni reparación automática. Sin caché, esta tarea prueba
implementación y corrupción/violación de invariantes, no compara dos saldos guardados.
Métrica última corrida completa UTC, empresas revisadas y anomalías; resultado
incompleto→−1/desconocido. No prometer que cada día revisó todo si agotó el presupuesto.
Alertar antigüedad>26 h para backlog y cualquier anomalía; revisar capacidad antes de
ampliar a muchas empresas, no declarar SC cumplido con una muestra parcial.

### 12.3 Runbook

| Señal | Primer diagnóstico y acción |
|---|---|
| Commit unknown/cliente sin respuesta | Buscar tenant/request con lock de reconciliación; si hay recibo devolverlo; conservar request si no se puede probar. No reenviar con id nuevo ni crear contra-movimiento. |
| Saldo/transferencia/costo inconsistente | Alertar y restringir operación afectada; cotejar hechos/tombstones/audit en acceso autorizado, último despliegue y escritor de 007/010. No editar saldo ni borrar filas. Corrección por nuevo diseño/operación válida. |
| Mutex lento/deadlock | Revisar tiempos por nivel, orden project → operation → cash_book → cuentas; N+1/consultas sin índice y IO bajo lock. No reintentar callback a ciegas. |
| Selector muestra saldo o tipo especial | Incidente de autorización, deshabilitar ruta/exposición hasta corregir DTO y probar ambos roles. |
| Comprobante pending/missing | Separar Put/commit/Get/Delete; no borrar objeto si referencia activa; recuperar backup ante missing. Dinero confirmado no se vuelve a cargar. |
| Consistency incomplete o gauge −1 | Revisar inventario/DB/tenant/grants/backlog/última corrida completa; no interpretar como cero anomalías. |
| Void 409 operación externa | Consultar dueño/adaptadores y dependencias 010/008; no anular CashMovement solo. |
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
20000 movimientos/3 años,100 proyectos, categorías/tenants separados;20 calentamientos
y 200 muestras secuenciales por operación, p95muestra190, entorno/CPU/Go/PG declarados.
Medir panel/historial simple+filtros, gasto 100 imputaciones, transferencias/void
retroactivo con recomputación de prefijos, arqueo y contención 5 escritores por tenant.
Preservar exactitud antes que optimizar. Índices tenant/account/date y
tenant/project/operation, referencias por lote y sin transferencia S3 bajo DB lock.
Si falla 500 ms optimizar query/lotes antes de proponer caché o cambiar garantías.
SC-001<20 s se verifica luego con frontend/usuario real; no se deriva de p95 API.

## 14. Decisiones registradas y aprobaciones pendientes

Canónicas en spec: P-1 operación común/007; P-2 apertura/archivo/identidad; P-3
imputaciones y proyectos multimoneda; P-4 fechas/acumulado; P-5 comprobantes;
P-6 arqueo/categorías. Todas en opción A, registradas en la sesión 2026-12-18.
Las seis preguntas quedan resueltas; revisar y aprobar los artefactos sigue siendo
requisito antes de implementar.

007 debe diseñar/aprobar antes de implementar su integración y antes de activar 004
fases 7/8. Tras aprobar su diseño, 006 puede implementarse bajo P-1 A sin tablas CC,
pero no acreditar operación caja+CC solo con doble de prueba. No aprobar 005 con puertos
provisionales. Cheques 010
y extractos 008 tienen gates propios; interfaces NeverInstalled solo para módulos
que nunca tuvieron datos, no para ocultar fallas/desinstalaciones.

## 15. Riesgos

| Riesgo | Mitigación/trade-off |
|---|---|
| Frontera 006/007 congelada sin revisión 007 | Base mínima Proposed, requisitos de integración explícitos, volver a aprobar 005 después; no DDL deCC en 006. |
| Serialización de toda caja del tenant | Simplicidad/consistencia de agregados; medir contención 5, limitar tx y ningún IO bajo lock. |
| Redondeo porcentajes que excede gasto | Rechazo íntegro 422 explicado por P-3, usuario corrige por importes; no pérdida silenciosa de centavos. |
| Anular historia cambia saldo de cuenta archivada | Restaurar atómicamente con aviso bajoP-2, conserva archivo con saldo cero y sin restricción de antigüedad. |
| Comprobante separado confundido con gasto perdido | Recibo estable y estado visible al frontend; request de archivo distinto al monetario, no recargar dinero. |
| SQL suma/reporte cambia reglas de vigencia | Una definición de tombstone, pruebas independientes/consistency, consumidor 007/009 debe respetarla. |
| Costos 006 sin guard 004 | Guarda histórica compuesta desde fase 2, aunque resumen financiero siga unavailable. |
| Tarea parcial considerada consistente | Gauge−1/last_complete/backlog con alerta; no autocorrección de dinero. |

## 16. Matriz de mantenimiento

| Cuando cambie | Actualizar en mismo cambio |
|---|---|
| Endpoint/required/errores/permisos | OpenAPI 006, plan§8/9/10, contract/rutas, cliente derivado en su fase. |
| Vigencia/operación/void/puerto 007 | ADR-042, modelo y todos los consumidores 006/007/004/005/008/010; nuevo ADR si Accepted. |
| Locks/snapshot/rango/agregación | ADR-043, DD-2/4, data-model, casos concurrencia/prefijos y runbook. |
| Imputación/costo/moneda | P-3, DD-6, consumidor 004 fase 9 y contratos/research/test exactos. |
| Cuenta/apertura/arqueo/categorías | P-2/P-6, ADR-044, backfill/seeder/modelo y pruebas de 002/001. |
| Comprobante/limpieza/privacidad | P-5, protocolo/contrato/S3/periodic y operación despliegue/canarios. |
| Targets/entorno/chequeos | spec/tasks/evidencia/reporte, sin presentar medición histórica como actual. |

## 17. Integraciones pendientes y validación de diseño

004 fases 7–9 siguen pendientes;006 provee referencias/vínculos/costos, no llena
FinanceSnapshot operativo con supuestos. 005 plan/research/modelo/puertos en rama
remota leídos como antecedente provisional, su P-1 B decide orden, no DDL financiero.
008 necesita soltar conciliación en misma tx;009 clasificar apertura/transferencia/
arqueo y separar moneda;010 crear cuentas especiales y guardas de dependencias.

Resultados reales del lint/contrato/diff y limitaciones se registran en research y
en `/Users/federicodelillo/Documents/Codex/crm-progreso/codex-006-diseno-backend.md`.
No hay código/migraciones/tests ejecutables/ui.md ni aprobación global del diseño en
este entregable; P-1…P-6 A sí quedaron registradas el 2026-12-18. El índice ADR reserva
038–041 de PR #151 y agrega 042–044 Proposed.
