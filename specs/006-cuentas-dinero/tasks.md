# Tasks: Cuentas de dinero

## Backend

### Puerta de entrada y estado

**Diseño aprobado por el usuario (2026-12-19)**: spec, plan, contrato y ADR-042…044.
P-1…P-6 A están registradas en la sesión 2026-12-18 de spec.md.
Todos los casilleros abiertos. Este documento solo planifica backend: no implementa ni
aprueba 007. Una fase por invocación de backend-developer; code-reviewer revisa
cada diff antes de cierre. Hallazgo de diseño vuelve al arquitecto y usuario, no se
resuelve inventando negocio en código. No hay sección de frontend ni ui.md en esta entrega.

**Contrato 0.2.0 (aprobado por el usuario el 2026-12-28, tras la revisión de la interfaz)**:
cambios aditivos de respuesta, sin tocar spec.md: `MoneyAccount.current_opening`,
`CashMovement.party`, `Allocation.project` y `409 name_taken` declarado en alta, renombre y
restauración. Tareas nuevas: B105–B108 cierran la Fase 1 (B105/B106 ajustan lo ya
implementado; B107/B108 dejan los puertos de etiquetas listos antes de la Fase 2); C10/C11 en
la Fase 2; M5/M7 ampliados y M13 en la Fase 3; V4 precisado. Sin ADR: no cambia ninguna
decisión, solo expone datos que el diseño ya derivaba (data-model §4.3 y §6).

Secuencia acordada en 005 P-1 B: diseñar/aprobar 006 y 007 → implementar 006/007 → 004 fase 7
→ 004 fase 8 → aprobación de 005. 006 se puede entregar autónoma bajo P-1 A; integrar
caja+CC no se acredita con un doble ni con dos transacciones. Estas fases no implementan
compras/cobros/pagos ni DDL de 007. 004 fase 9 consumirá costos junto con 007.

### Convenciones

- Identificadores T-006-Bnnn; [T] antes de código con Red/Green/Refactor y trazabilidad.
  Nombres funcionales, nunca fase/tarea/revisión/caso: accounts.go, TestTransfer_…;
  trazabilidad solo en comentario (por ejemplo // T-006-B301 (M1–M8): …).
- Mayoría unitarias con Clock/audit/puertos sustituidos; integración usa PostgreSQL 18,
  roles/RLS/locks/commit reales, y HTTP con sesión/CSRF reales. No sustituir lo que se
  prueba: DB en persistencia, S3 en protocolo de objetos, providers en integración final.
  Dobles con fallos son útiles para orquestación, nunca evidencia de atomicidad real.
- Los casos con un dueño que no es cash usan un dueño de prueba. La fixture amplía los
  CHECK de dueño/tipo/clasificación solo en su base descartable, nunca en una migración.
- Tests no dependen del orden ni de sleeps para carreras; barreras coordinan punto de
  lock. Dinero exacto y moneda explícita; MAX_SAFE=9.007.199.254.740.991. Casos parametrizados
  ARS/USD y ambos sentidos. No datos reales ni claves/cuerpos en fixtures/log de salida.
- Primera fase es slice HTTP → servicio → PostgreSQL → respuesta con dinero corregible, no
  un setup horizontal. Agregar DTO/loader/rutas en la fase que los entrega, con contratos.

### Comandos reales y checkpoints

Makefile: make check = make lint + go test -race ./... + go test -race -tags=integration ./…;
Docker PostgreSQL 18 requerido para integración. make lint incluye gofmt lectura, vet,
golangci-lint, sqlc diff y sincronización de agentes. Dentro de cada fase, tests focalizados
se ejecutan por nombre funcional y luego make check. Redocly usa instalación existente:

```sh
make check
web/node_modules/.bin/redocly lint specs/006-cuentas-dinero/contracts/openapi.yaml --config web/redocly.yaml --extends recommended
git diff --check
```

No npm install/ci para validar documentación. Implementación futura registra 006 en
internal/testsupport/contract.Documents y rutas/manifest, según patrón 001–004; no
modificar generación frontend en fase backend. Cada checkpoint incluye code-reviewer,
trazabilidad y evidencia de comandos; si entorno impide prueba real se registra pendiente,
no se declara verde. En diseño solo lint/Redocly/diff, sin ejecutar tests de funciones
inexistentes ni escribir migraciones/tests ejecutables.

### Casos comunes obligatorios

| Grupo | Red a reutilizar donde aplica | Resultado |
|---|---|---|
| Q1 formato | Campo desconocido, repetido según JSON estricto vigente, trailing JSON, tipo/fracción/nulo indebido; fecha ilegible | 400, ningún efecto; detalle sin valor |
| Q2 límites | 0/−1/MAX_SAFE/MAX_SAFE + 1, moneda desconocida, texto vacío/NUL/UTF-8/espacios/runas, body 65535/65536/65537 bytes | Aceptar límite válido; 422 semántica, 413 body; jamás float |
| Q3 referencias | ID ruta inválido/ajeno, categoría/tercero/proyecto/cuenta de otra empresa e hijo cruzado | 404 de pertenencia; ningún dato ajeno |
| Q4 permisos | Sin sesión, CSRF ajeno, Operador con cuerpo inválido y UUID válido/ajeno | 401/403 antes de lookup/body protegido; selector explícito permitido |
| Q5 replay | Igual request/actor/cuerpo, distinto actor/target/kind/contenido, simultáneo, luego archivo/anulación | Un efecto/recibo estable; distinto 409; audit/comando no duplicados |
| Q6 atomicidad | Falla cada escritura/auditoría; COMMIT enviado sin respuesta, reconciliación falla o prueba ausencia | Rollback completo o resultado probado; unknown 503 conserva request |
| Q7 SQL | RLS entre 2 tenants, FK cruzadas, UPDATE/DELETE de hechos, SET ROLE reusado/pool, rol existente/futuro | Ninguna exposición/escritura cruzada; grants mínimos |
| Q8 rango | Final dentro pero prefijo o total por moneda excedido; costo agregado excedido; revisión agotada | Rechazo íntegro 422/409; corrupción previa 500+alerta, no respuesta parcial |

### Fase 1 — Cuenta, apertura y consulta por HTTP (primer slice vertical)

**Objetivo**: alta con apertura, Caja efectivo para nuevas/existentes, panel/ficha/historial,
selector sin saldo y anulación de apertura recuperables por HTTP. **Prueba independiente**:
registrar empresa, crear banco USD con apertura, ver saldo/movimiento, anular por operación
y reenviar cada request sin duplicar nada. Caja no espera CC ni presupuesto.

- [ ] **T-006-B101 [T]** — Red: US-1/4/5, FR-001/005/006/007/009/011/014, SC-002,
  ADR-029/042/043, INV-1/2/3/5/17/18/20/21; Q1–Q8 y tabla A. Unitarias de apertura/rango/huella y lectura por lotes de vigencia/referencias históricas;
  integración de DB/HTTP/sembrado/replay y primer camino de COMMIT incierto.

| Caso A | Entrada / condición | Salida esperada |
|---|---|---|
| A1 | Empresa nueva base ARS o USD, plantilla cualquiera; gasto con fecha anterior al alta en Caja efectivo | CashBook y una Caja efectivo cero en base, opening_date null y sin piso hasta apertura explícita; acepta retroactivo; configuración intacta y seeder compuesto construible sin tenant.Service |
| A2 | Empresas previas sin caja, gasto de diciembre tras migrar en enero, backfill repetido y renombre/caja archivada | Crear faltante por clave con opening_date null; acepta gasto anterior a migración. Apertura explícita (`createCashOpening`, Fase 3): fija piso mientras vigente; anularla devuelve ausencia de piso; en Fase 1 solo se prueba el piso de la apertura inicial del alta y su anulación. No duplicar/recrear ni pisar configuración |
| A3 | Alta inicial positivo/negativo/cero, fecha válida, monedas correctas | Cuenta+operación/apertura/movimiento de sentido exacto salvo cero; cero solo cuenta/comando |
| A4 | Fecha >mañana local, balance de otra moneda, nombre repetido activo | 422/409 sin cuenta/origen/audit parcial; el nombre repetido es 409 name_taken (contrato 0.2.0) |
| A5 | Historial 0/1/101 filas, límite 20/100, página 2 y filtros | Paginación estable dentro respuesta; acumulados de cuenta completa y saldo actual exacto |
| A6 | Panel de más cuentas que página y varias monedas | Totales de conjunto completo por moneda, ninguna suma ARS+USD |
| A7 | Anular apertura con motivo, replay, nuevo request anulación ya alcanzada | Tombstone único, saldo recalculado, motivo/autor primeros intactos, no desanulación |
| A8 | COMMIT incierto tras cuenta, audit o comando | Relectura con CashBook prueba mismo resultado o ausencia; unknown 503 si no puede probar |
| A9 | SeedInput con TenantID/Template/BaseCurrency, sin zona ni Clock; construir compuesto antes de tenant.Service; falla caja tras configuración o viceversa | Composición sin ciclo ni setters tardíos; registro entero revierte; no empresa configurada a medias |
| A10 | Panel/historial con múltiples operaciones y tombstones, categorías archivadas/autores desactivados | Validity/References/Categories/Authors por lote sin locks superiores ni SQL ajeno; ningún Get por fila; fallo de lote rechaza respuesta entera |
| A11 | SQL directo: default_cash con opening_date no null; cuenta manual con opening_date null; UPDATE de opening_date o system_key | CHECK rechaza las dos primeras; falta de privilegio rechaza el UPDATE |
| A12 | Panel, ficha, historial y vista previa con un escritor concurrente; consultas SQL del cálculo canónico | El servicio toma CashBook FOR SHARE antes de calcular y el escritor espera. Regla estática: ninguna consulta de cálculo de saldos lleva cláusula de lock; solo las de adquisición de CashBook la llevan |
| A13 | Insertar operations con pareja dueño-tipo distinta de las de cash, o cash_movements con clasificación de 007 | CHECK rechaza; el catálogo en código no habilita nada por sí solo |

**Green**: dinero exacto, cabecera/hechos/comando/audit atómicos, RLS/grants y API 21 rutas
por fases verificables; rutas de fase posterior registradas con 409 invalid_state hasta su entrega, después de
permiso/pertenencia, manteniendo manifest de 21 operaciones sin éxitos ficticios. **Refactor**: tipos pequeños,
separar cabecera de cash, ningún saldo mutable ni import store de otro módulo.
- [ ] **T-006-B102** — Implementar en su fase migración conceptual de operation/cash,
  catálogo cerrado de dueños (plan DD-12) con CHECK solo de cash, seeder compuesto en app y
  nuevo industrytemplate.SeedInput (TenantID/Template/BaseCurrency), más backfill, alta con apertura inicial/lectura
  y su void mínimo por el mismo protocolo Validate/Mark/Apply de plan §7, sin diferir
  restauraciones ni actividad de aperturas hasta fase 4. La apertura explícita sobre una cuenta existente (`createCashOpening`, `x-delivery-phase: 3`) NO se implementa en Fase 1: queda en Fase 3. Separar BalancesInTx, sin locks, de la
  adquisición de CashBook en el servicio (plan §7.1). Implementar puertos por lote de operation/settings/identity y agregación
  de servicio sin JOIN ajeno, conforme plan §7.1. Registrar contrato/capacidades existentes y mantener dueño completo
  desde primer dinero (mismas referencias; data-model §3/4.1–4.4/5).
- [ ] **T-006-B103 [T]** — Red: Q3/4/7 por HTTP/SQL y selector ambos roles, estados
  cash/bank/wallet/other activos/archivados/especiales, errores/405/500/503 y bytes JSON.
  Exigir exactamente id/name/type/currency/has_more, ningún balance/revisión/actividad/
  system_key. Sesión perdida falla cerrada. **Green**: Admin caja; Operador selector sin
  oráculo de fondos, no más permisos. **Refactor**: DTO reducido separado (FR-008/014,
  ADR-013, INV-1/9).
- [ ] **T-006-B104** — Implementar permisos/DTO selector y completar pruebas contrato,
  rutas/manifest y privacidad de primer slice; no registrar cobro ni activar Finance de 004.
- [x] **T-006-B105 [T]** — Red: contrato 0.2.0 sobre lo entregado en B101–B104. US-1/4,
  FR-001/005/014, DD-5, INV-3/17/20, data-model §4.3; tabla A (A14–A19). Unitarias de la
  derivación de apertura vigente; integración HTTP/DB de ficha, panel e historial.

| Caso A | Entrada / condición | Salida esperada |
|---|---|---|
| A14 | Alta con opening_balance positivo y negativo, ARS y USD; GET ficha y panel | current_opening = {operation_id de la operación opening del alta, effective_on = opening_date, balance = inicial firmado en la moneda de la cuenta}; operation_id es el mismo del movimiento de apertura del historial |
| A15 | Alta a cero; Caja efectivo sembrada en registro y creada por backfill | current_opening null; opening_date sin cambio (fecha del alta en manual, null en la sembrada) |
| A16 | Anular la apertura del alta; replay del mismo void; request nuevo sobre la ya anulada | current_opening null en ficha y panel; opening_date intacta vuelve a ser la fecha mínima; el no-op no altera nada |
| A17 | Panel de 100 cuentas mezclando apertura vigente, anulada y ausente; ficha con as_of anterior y posterior a la anulación | Una consulta de cash_openings por página y un lote de ValidityInTx, ningún Get por cuenta ni lock nuevo; current_opening no depende de as_of (estado actual, como archived) |
| A18 | Fixture SQL con dos cash_openings sin tombstone en una cuenta, o apertura cuya operación no existe | 500 con alerta de integridad, sin elegir una ni responder parcial |
| A19 | Bytes JSON de MoneyAccount (ficha y panel) y de CashMovement (historial y GET /operations/{id}) | Lista exacta de claves 0.2.0: current_opening siempre presente (objeto o null); party siempre presente y null en toda fila de Fase 1, que nunca tiene party_id; allocations vacío. contract.Documents valida contra 0.2.0 |

  **Green**: current_opening derivado de cash_openings + vigencia, sin columna nueva ni estado
  materializado; party null emitido sin consultar party mientras ninguna fila tenga
  party_id. **Refactor**: una sola definición de «apertura vigente», que en Fase 3 reutiliza la
  guarda de createCashOpening (M6) para no tener dos criterios.
- [x] **T-006-B106** — Implementar sobre el código de B102/B104, sin rehacerlo: lectura por
  lote de cash_openings de las cuentas pedidas más ValidityInTx; DTO MoneyAccount.current_opening
  y CashMovement.party; actualizar las listas exactas de claves de las pruebas de bytes
  existentes y registrar el contrato 0.2.0. Sin migración: cash_openings existe desde B102.
- [x] **T-006-B107 [T]** — Red: puertos de etiquetas por lote fuera de cash, consumidos desde la
  Fase 2 (data-model §6, plan §7.1). FR-005/014, INV-20; tabla A (A20–A22).

| Caso A | Entrada / condición | Salida esperada |
|---|---|---|
| A20 | PartyLabelsInTx con 0/1/1000 ids: terceros de cualquier rol o sin rol, archivados, con rol quitado | Una consulta por lote (lote vacío no consulta); id, nombre actual y archived; ningún contacto, dato fiscal, rol ni saldo |
| A21 | ProjectLabelsInTx con proyectos activos, archivados, cerrados y de origen ongoing | Una consulta por lote; id, number, nombre actual y archived; ningún cliente, moneda, etapa ni importe |
| A22 | Ids de otra empresa (rol de empresa con RLS), inexistentes, duplicados y 1001 ids | Ajeno e inexistente quedan fuera del resultado (el consumidor con FK lo trata como integridad 500); duplicado aparece una vez; más de 1000 es error de programación sin consulta; ninguna cláusula de lock (regla estática de A12) |

  **Green**: cada módulo satisface su puerto; cash declara las interfaces del consumidor y no
  hace JOIN con parties ni projects. **Refactor**: no reutilizar CustomerSummariesInTx de 004,
  que solo cubre clientes y expone role_active: es otra frontera.
- [x] **T-006-B108** — Implementar party.PartyLabelsInTx y project.ProjectLabelsInTx con sus
  consultas sqlc y la composición app hacia cash. Quedan conectadas al historial y a
  GET /operations en B202, cuando existen filas con party_id e imputaciones.

**Checkpoint**: make check + Redocly + diff + code-reviewer. Cuentas/apertura inicial/void/panel/selector
reales, backfill y registro atómicos, sin afirmar integración 007. Evidencia SC-002 inicial.
Forma 0.2.0 de MoneyAccount/CashMovement y puertos de etiquetas probados (B105–B108).

### Fase 2 — Ingreso, gasto e imputación original a proyectos

**Objetivo**: directos completos y costos originales atómicos, sin deuda ni activar resumen
financiero. **Prueba independiente**: gasto ARS en dos proyectos de distintas monedas,
ingreso separado, consulta hechos y guarda de identidad del proyecto aun al anular el gasto.

- [ ] **T-006-B201 [T]** — Red: US-2, FR-002/004/007/009, BR-01/03/06,
  P-3 A, ADR-029/035/042/043, INV-4/6/8/11/16; Q1–Q8 y tabla C, incluida anulación completa de gasto/ingreso por HTTP antes de cerrar esta fase.
  C10/C11 cubren las etiquetas del contrato 0.2.0.

| Caso C | Entrada / condición | Salida esperada |
|---|---|---|
| C1 | Gasto/ingreso positivos, categoría correcta activa no sistema | Una salida/entrada exacta, saldo y recibo; saldo negativo advierte y permite |
| C2 | Categoría sentido incorrecto, reservada, archivada o archivada mientras espera | 422/409 nuevo; replay concurrente confirmado recuperable antes de rechazo de referencia |
| C3 | Tercero opcional activo de cualquier rol, incluso distinto del cliente de proyecto | Solo referencia descriptiva; no deuda/RoleBalance ni nuevo costo de pago |
| C4 | 0/1/100/101 imputaciones, duplicado, mezcla de modos, proyecto ajeno/archivado | 0…100 válidas; exceso/duplicado/mezcla 422; ajeno 404; archivado 409 |
| C5 | Proyecto cerrado o de moneda distinta, importe total/parcial del gasto | Aceptar costo en moneda original; no conversión ni tasa |
| C6 | 101 centavos y dos 50 %; 51+50 por importes | 51+51 excede: 422 íntegro; 51+50 válido; ningún residual silencioso |
| C7 | Porcentaje 1/10000, 0/10001, sumas>10000, cálculo 0 o multiplicación amplia | Exacto mitad arriba o 422, nunca float/overflow; suma materializada≤gasto |
| C8 | Imputaciones por importe suma 0, suma>gasto, moneda distinta; aporte 006 al proyecto en MAX_SAFE/exceso | 422 sin salida ni costo para inválidos; entero máximo válido y total propio 006 seguro. Total conjunto 006/007 requiere protocolo de integración DD-4 antes de activar 004 |
| C9 | Fallo segunda imputación/audit, archivo proyecto/tercero concurrente | Nada parcial; una serialización válida con Project locks ordenados |
| C10 | Gasto con tercero y dos imputaciones; después renombrar y archivar el tercero y uno de los proyectos; ingreso sin tercero | Historial y GET /operations devuelven party {id, name, archived} y allocations[].project {id, number, name, archived} con los valores actuales; party null donde party_id es null; ids y hechos sin cambio |
| C11 | Página de 100 movimientos con terceros repetidos e imputaciones a muchos proyectos distintos; proveedor de etiquetas falla; FK válida cuyo id falta en el lote | Ids distintos en lotes de hasta 1000 por proveedor, sin Get por fila ni locks; fallo de un lote → 503 de la respuesta entera; id ausente → 500 de integridad, nunca nombre vacío ni fila parcial |

**Green**: gasto/costos siempre un commit, interfaz de categorías/party devuelve estado
sin rechazar replay antes de mutex final. **Refactor**: cálculo puro único y adaptadores
InTx sin store ajeno ni snapshot financiero ficticio.
- [ ] **T-006-B202** — Implementar directos y su anulación íntegra por HTTP (incluidas todas las imputaciones),
  referencias nuevas de settings/party/project,
  validaciones/materialización de imputaciones, constraints/RLS y autoría (mismas referencias).
  Conectar PartyLabelsInTx/ProjectLabelsInTx (B108) a historial y operación para CashMovement.party
  y Allocation.project (C10/C11).
- [ ] **T-006-B203 [T]** — Red: historia de costo fija cliente/moneda del proyecto aun
  tras void; carrera cambio de moneda/archivo vs gasto, dos gastos con proyectos orden
  inverso, total original por moneda en límite; snapshot paginado bajo Project lock suma
  todas las imputaciones y falla íntegro si proveedor falla. Instrumentar vigencia por
  lotes≤1000 y referencias de página sin nuevos locks; no consultar tablas de operation
  ni categorías/usuarios desde cash/store, tampoco Get por imputación. Operador nunca obtiene costos
  por GET caja/proyecto. **Green**: guarda compuesta CommercialLinks mantiene finanzas
  unavailable, ningún costo pago duplicado. **Refactor**: no usar NoCommercialLinks si ya
  hay costos (FR-004/008, ADR-035, INV-8/9/13/16).
- [ ] **T-006-B204** — Implementar proveedor de vínculos históricos/costos propio y composición
  app con proveedores existentes. Exponer frontera de costo para futura 004 fase 9, sin activar
  sus rutas/capabilities ni ampliar FinanceSnapshot operativo por suposición. Dejar requisito
  DD-4 para integración: ambos escritores 006/007 validan total combinado con puertos reales
  y Project locks antes de activar 004; segundo costo que lleva suma conjunta sobre MAX_SAFE
  debe rechazar 422 aun si cada aporte aislado cabe, en ambos órdenes y concurrente. No se
  acredita ese caso con el proveedor 007 inexistente ni se modifica su diseño en esta tarea.

**Checkpoint**: make check + Redocly + diff + code-reviewer; directos/replay/locks/guarda 004
reales y costos correctos. Crear gasto multiproyecto → anular por HTTP → intentar cambiar identidad
de proyecto debe rechazarse por vínculo histórico, sin tombstone manual ni código de fase futura. Costos/margen 004 y CC continúan pendientes de sus fases reales.

### Fase 3 — Transferencias, apertura corregida y ciclo de cuenta

**Objetivo**: ambas patas y ambas monedas atómicas; edición sin historia, archivo cero,
restauración y nuevas aperturas explícitas. **Prueba independiente**: transferencia ARS → USD,
reanular apertura y corregirla, archivar cuenta vacía, provocar carrera archivo/entrada.

- [ ] **T-006-B301 [T]** — Red: US-1/3/4, FR-001/003/005/007/010, P-2/P-4 A,
  ADR-029/042/043, INV-3/4/6/10/11/16; Q1–Q8 y tabla M.

| Caso M | Entrada / condición | Salida esperada |
|---|---|---|
| M1 | Transferencia misma moneda/importes iguales y cuentas distintas | Exactamente dos patas con una operación; suma moneda inalterada, no ingreso/gasto |
| M2 | Misma cuenta, distinta moneda de cuenta/payload, iguales monedas/importes desiguales | 422 sin ninguna pata |
| M3 | ARS → USD y USD → ARS con ambos importes exactos | Guardar solo importes originales, nunca cotización/float ni coste |
| M4 | Error segunda pata/audit y requests simultáneos de transferencia; dos gastos concurrentes con proyectos {P1, P2} y {P2, P1} (retomar C9/B203 con barreras) | Transferencia revierte/replay único. Instrumentar que ambos gastos adquieren proyectos en UUID ascendente antes de CashBook y finalizan sin deadlock; no atribuir esa garantía a locks de cuentas inexistentes |
| M5 | Renombre y cambio moneda/tipo sin historia; con movimiento/apertura explícita aun anulados; renombre de una activa al nombre de otra activa (también con otra mayúscula/minúscula); renombre de una archivada al nombre de una activa y de otra archivada | Cambio de tipo/moneda válido solo antes de historia; luego 409 invalid_state; nombre puede corregirse con revisión. Activa con nombre de otra activa 409 name_taken sin cambios. Archivada: PATCH 200 en ambos casos, porque una archivada no ocupa el nombre; revisión aumenta |
| M6 | Apertura explícita cero/no cero, otra vigente, fecha posterior al primer ordinario, corregida tras void | Cero conserva constancia sin fila 0; máximo una vigente; inválida 422/409; historia preservada. current_opening refleja cada paso: la nueva (también la de cero, sin fila en historial), null tras anularla; POST /opening con current_opening no null 409 invalid_state |
| M7 | Archivo saldo 0/no 0, entrada concurrente, restauración con nombre ocupado/revisión vieja; luego renombrar la archivada (PATCH → 200) y restaurar con la revisión devuelta | Solo cero atómico; conflicto conserva todo; no recrear default_cash. Restauración con nombre ocupado 409 name_taken; revisión vieja 409 invalid_state. Tras el PATCH 200 sobre la archivada, restaurar con la revisión nueva → 200, cuenta activa con el nombre nuevo y la otra activa intacta |
| M8 | Fecha hoy/mañana/hoy+2 en zona empresa, retroactivo anterior apertura | Acepta hoy/mañana, rechaza fuera; saldo actual incluye mañana |
| M9 | Filtro fecha/categoría/tercero/proyecto/estado oculta filas y hay anuladas | Acumulados de toda cuenta, anuladas 0, panel misma foto; as_of vigente hoy |
| M10 | Retroactivo o void deja prefijo de cuenta o total actual fuera de rango aunque saldo individual final cabe | Nuevo 422/void 409 íntegro; nunca respuesta monetaria insegura |
| M11 | M=MAX_SAFE; A +M día 1/−M día 3, B +M retroactivo día 2 | Comandos válidos; panel as_of día 2 include total 2 M rechaza 422 en as_of, sin parcial. Cuenta A/B a fecha válida por separado. Filtro que cabe responde exacto. |
| M12 | A +M día 1/−M día 2/−M día 3, B +M día 2; anular primera salida A | Void válido, total actual M; as_of día 2 total 2 M → 422 íntegro. Probar exclude/include/only con A archivada después de quedar 0 y ambas monedas separadas. |
| M13 | Transferencia que deja una cuenta en cero, se archiva y otra activa toma su nombre; anular la transferencia; renombrar la archivada (PATCH → 200) y reintentar la anulación con request nuevo | Primera anulación 409 invalid_state (no name_taken: se rechaza la anulación, no la cuenta) sin tombstone ni cambios; tras el renombre, 200 con account_restored y la cuenta activa con el nombre nuevo |

**Green**: prefijos/totales seguros y saldos derivados sin caché; archivo/revisión/actividad
coherentes. **Refactor**: una rutina de validación de post y lecturas sin N+1/locks superiores.
- [ ] **T-006-B302** — Implementar transferencias y su anulación completa por HTTP, incluida restauración
  atómica de cuentas que vuelven a tener saldo, edición/revisión/archivo/restauración,
  nueva apertura, consultas combinadas/as_of y verificación completa de rangos (mismas referencias).
  Errores de nombre según plan §9: name_taken en alta/renombre/restauración, invalid_state en la anulación.
- [ ] **T-006-B303 [T]** — Red: SQL intenta cambiar moneda histórica/cabecera/movimientos,
  cuenta especial por API manual, campos de tasa desconocidos, total panel sobre 2 monedas;
  canario en descriptions y filtros; límites de revisión. **Green**: privilegios protegen
  hechos y servicio invariantes cruzadas; especial se rechaza, exchange_rate 400.
  **Refactor**: documentar diferencia entre guard de aplicación y constraint DB (FR-003/010,
  INV-10/15/16 y data-model §4).
- [ ] **T-006-B304** — Completar validación contrato/manifest y documentación de ciclo de vida,
  avisos de saldo negativo y clasificaciones consumibles por 009, sin implementar reportes.

**Checkpoint**: make check + Redocly + diff + code-reviewer. No caché ni saldo inicial mutable,
transferencias atómicas sin tasa y archivo con saldo cero probado bajo carrera; todas consultas de 006 completas.

### Fase 4 — Fronteras de participantes y robustez de anulación

**Dependencias**: fase 1 ya anula apertura, fase 2 ya anula directos y todos sus costos,
fase 3 ya anula transferencias y restaura cuentas cuando corresponde. No se pospone dinero
corregible hasta esta fase.
**Objetivo**: consolidar dispatch/guards/robustez de las anulaciones existentes; protocolo PostInTx para futuro 007,
reconciliación 008/guardas 010 con ausencia explícita y falla cerrada. **Prueba independiente**:
anular desde id de una transferencia o gasto multiproyecto, comprobar todos los saldos/costos;
inyectar fallo del participante y observar cero cambio parcial.

- [ ] **T-006-B401 [T]** — Red: US-5, FR-006/007/009/010, BR-04,
  ADR-042/043, INV-2/5/6/7/10/11/18; Q1–Q8 y tabla V.

| Caso V | Entrada / condición | Salida esperada |
|---|---|---|
| V1 | Gasto con varios proyectos, transferencia o apertura/arqueo | Tombstone único; todas patas y costos dejan de contar; historia inmutable |
| V2 | Motivo vacío/>2000; Operador; ajeno; repetir mismo request/otro motivo | 422/403/404/409; no filtración ni cambio |
| V3 | Nuevo request sobre ya anulada | No-op conserva primera razón/autor, no otra auditoría |
| V4 | Cuenta archivada saldo 0 queda con saldo tras void | Restaurar en misma tx y advertir account_restored; si nombre ocupado 409 invalid_state de todo (M13) |
| V5 | Categoría/tercero/proyecto archivados, fecha muy antigua | Anulación correctiva permitida si demás guardas se cumplen; no cierre temporal |
| V6 | Falla guard/asiento/tombstone/audit/comando/restauración | Todos los efectos originales siguen vigentes, sin cambios parciales |
| V7 | Dos void concurrentes; void vs post/archivo/proyecto editado | Una serialización válida y un tombstone; mismo orden global |
| V8 | COMMIT incierto, consulta no puede tomar mutex o probar resultado | 503 recuperable, request conservado; al reintentar un solo void |
| V9 | Operación de dueño project y de dueño quote (base de prueba), vigente y ya anulada; la misma con Operador y desde otra empresa | 409 invalid_state en ambos estados, sin comando, tombstone, auditoría ni llamada a un VoidOwner; Operador 403 y otra empresa 404 antes de esa respuesta |
| V10 | Operación sin caja de un dueño de prueba con puerta dispatch | Prepare devuelve referencias vacías; Validate/Mark/Apply confirman un tombstone. Cero cambios de revisión, restauraciones o auditoría de cash; recibo con account_revisions vacío; no exige money_accounts.manage |

**Green**: una sola transición terminal y tombstone, corrección por identidad nueva;
**Refactor**: dueño completo explícito, sin hooks postCommit ni DELETE/UPDATE de dinero.
- [ ] **T-006-B402** — Consolidar anulación existente cash y dispatcher operation por dueño,
  con la puerta que fija el catálogo (plan DD-8/DD-12),
  guards y restauraciones/audit/recibo en misma db.Tx. Usar PrepareVoidInTx → ValidateVoidInTx
  (CashVoidPlan) → MarkVoidedInTx (VoidToken) → ApplyVoidInTx también para owner cash;
  ningún dueño externo escribe tablas de caja (plan §7, mismas referencias).
- [ ] **T-006-B403 [T]** — Red: PostInTx de un dueño de prueba en tx PostgreSQL real
  prueba rollback conjunto de cabecera/movimientos (no acredita integración 007).
  OperationDraft es opaco de misma tx; rechazar reutilización en otra tx, patas de una
  operación ya confirmada, tenant/owner inválidos y repetición de pata distinta.
  El mismo dueño de prueba registra una salida, compensa su saldo con otro hecho y
  archiva la cuenta a cero. Después anula la salida usando el protocolo completo
  Validate/Mark/Apply: la cuenta vuelve a tener saldo, cash la restaura, aumenta
  activity_revision **una vez por cuenta**, incrementa revision de restauración,
  audita account.restored una sola vez y devuelve ids/revisiones en el recibo.
  Probar replay/no-op, invocación repetida en misma tx y plan/token de otra operación,
  actor, tenant o tx; no duplicar audit/revisiones. Falla de restore/audit/comando o
  nombre ocupado revierte incluso el tombstone y los efectos del dueño. Desde fase 6,
  completar el mismo escenario con preview anterior a ese void y confirmar después
  de la restauración: HTTP 409 por activity_revision anterior; B601 lo retoma sin
  exigir código futuro para cerrar fase 4. Dueño desconocido/con datos sin adaptador
  falla cerrado. Participante 008 simulado falla → ningún efecto; NeverInstalled solo
  sin datos. Los tests con 007/008/010 reales quedan para sus propias fases. Agregar la
  tabla W.

| Caso W | Entrada / condición | Salida esperada |
|---|---|---|
| W1 | PostInTx con cada clasificación de plan DD-12 y su tipo, sentido y categoría correctos | Un movimiento por medio, sin imputaciones de costo |
| W2 | Tipo y clasificación que no corresponden; sentido inverso; categoría del otro tipo; clave de sistema equivocada | Error de integridad y rollback completo, sin cabecera ni movimiento |
| W3 | cash_purchase con la categoría expense de la compra; con supplier_payments | La primera se acepta y conserva esa categoría; la segunda se rechaza |
| W4 | Categoría validada por el dueño y archivada por otra tx antes de PostInTx | Se confirma; PostInTx no bloquea la categoría ni exige que siga activa. Un directo de 006 en la misma carrera conserva C2 |
| W5 | Dueño de prueba que toma su fila superior, llama PostInTx y queda con el COMMIT retenido por barrera; reconciliación concurrente en rol empresa | Espera la fila del dueño; al liberar COMMIT encuentra el comando y con ROLLBACK prueba ausencia, sin bloquear cash_books. Timeout 503. Una lectura de control sin esperar ve «ausente» durante el COMMIT en vuelo |
| W6 | Mismo escenario, pero la reconciliación intenta esperar una fila que creó el propio comando | Con el COMMIT retenido el SELECT con lock devuelve cero filas sin esperar. Documenta por qué esa fila no sirve; con la fila preexistente el resultado es el de W5 |

  **Green**: cash aplica sus cuentas/audit; dueño coordina una tx y ningún puerto hace
  Commit/tx nueva/lock superior. **Refactor**: interfaces del consumidor sin ciclos
  (P-1 A, FR-006/007/010/012, INV-7/8/10/11/12/21).

- [ ] **T-006-B404** — Publicar puertos/protocolo y guardas de arranque para dueños instalados:
  VoidOwner para los de puerta dispatch, coordinador para los de ruta propia;
  documentar requisitos 007/008/010. Conectar NeverInstalled solo en despliegue nunca instalado,
  conservar rutas externas bajo sus dueños y errores seguros, sin implementar esos módulos.

**Checkpoint**: make check + Redocly + diff + code-reviewer; operación propia íntegra real y
contrato InTx probado. Caja+CC 007, conciliación 008 y cheques 010 reales siguen pendientes.

### Fase 5 — Comprobantes privados y recuperación de objetos

**Objetivo**: foto/PDF posterior en misma pantalla funcional futura, con slot único, retiro
lógico y limpieza conservadora. El slot queda listo para el dueño ledger, que 007 habilita. **Prueba independiente**: confirmar gasto, fallar su archivo,
reenviar sin otro gasto, descargar con sesión, retirar y limpiar tras falla temporal S3.

- [ ] **T-006-B501 [T]** — Red: US-2.4/2.7, FR-013, P-5 A,
  ADR-011/036/037/042, INV-1/5/9/14/15/19/21; Q1–Q7 y tabla F.

| Caso F | Entrada / condición | Salida esperada |
|---|---|---|
| F1 | JPEG/PNG/PDF 1…15 MiB, imagen límites 12000/lado y 40 M píxeles | Publicar referencia privada y recibo tras Put y commit; no objeto público |
| F2 | Partes faltantes/repetidas/extra, archivo vacío/sobre tamaño, MIME falso, imagen inválida | 400/413/415/422 sin referencia; body con límite independiente |
| F3 | Operador/tenant ajeno/hijo cruzado/If-None-Match válido |403/404 antes de 304; jamás URL/key/digest/filename original |
| F4 | Mismo request/contenido/actor o contenido diferente, dos uploads slot | Mismo recibo/una activa o 409 sin pérdida; objeto perdedor solo borrar si no referenciado |
| F5 | Operación anulada, retirada evidencia, nuevo adjunto | Evidencia permitida/conservada, no afecta dinero; un slot vigente |
| F6 | Put falla, tx referencia/audit falla; COMMIT de publicación retenido por barrera en PG real con rol empresa y reconciliación concurrente | Reconciliación intenta mismo CashBook FOR NO KEY UPDATE y espera hasta liberar COMMIT; entonces ve referencia confirmada y no llama Delete del objeto activo en MinIO. Sin UPDATE/lock de operations. Rollback probado permite compensar solo intento no referenciado; timeout/unknown conserva blob y dinero previo intacto |
| F7 | Get missing con referencia activa; S3 down; PDF/imagen descarga |503+alerta integridad/mismo error recuperable; headers privados/nosniff/disposition correctos |
| F8 | Retiro confirmado, Delete falla, replay y tarea al reinicio/hora | Referencia inaccesible; cleanup_pending hasta Delete probado, fecha/autor primeros intactos |
| F9 | Operación ledger (base de prueba) con caja y sin caja; las cuatro rutas con party_finances.manage, y con un principal de prueba que solo tiene money_accounts.manage; caso inverso sobre una operación cash | Permiso del dueño: mismo protocolo, slot y limpieza que cash. Permiso equivocado: 403 antes de mirar el slot, leer el cuerpo o responder 304 |
| F10 | Operación project y quote (base de prueba), cuatro rutas | 409 invalid_state sin leer el archivo, sin objeto en MinIO, referencia, comando ni auditoría |
| F11 | Operador con UUID propio, ajeno e inexistente en las cuatro rutas | 403 idéntico en los tres, sin consulta de la operación |

**Green**: pruebas con MinIO real en Put/Get/Delete y DB real para publicación, fault injection
solo para ventanas de fallo. **Refactor**: reutilizar ObjectStorage/Dispatcher, sin store de
project ni IO bajo lock de BD ni listas inventadas de objetos.
- [ ] **T-006-B502** — Implementar publicación/lectura autenticada/retiro lógico,
  authz.RequireAnyPermission y permiso según OwnerPolicy (plan DD-9), tabla y límites;
  reconciliar COMMIT por CashBook/request (mismas refs).
- [ ] **T-006-B503 [T]** — Red: CompanyDirectory falla, falta rol de un tenant, limpieza parcial,
  timeout por empresa/global, >50 candidatas y cursor justo, objeto ausente idempotente,
  unknown sin fila y sin List; no borrar activo/anulado por error de inventario. Verificar
  gauges −1 parcial/última completa y máximo de budgets, dos tenants con S3. **Green**:
  solo retirados conocidos, reintento y observabilidad sin secretos. **Refactor**: compartir
  patrón de scheduler, no crear worker/cola financiera (ADR-037, INV-14/15).
- [ ] **T-006-B504** — Conectar tarea hourly y arranque, operaciones pendientes y runbook;
  documentar inventario manual restringido para huérfanos sin fila y límites del proveedor.

**Checkpoint**: make check + Redocly + diff + code-reviewer; protocolo probado con S3/PG reales,
incluida conservación ante COMMIT incierto y dinero no duplicado. Frontend y comprobantes de
operaciones ledger reales quedan pendientes de sus entregas.

### Fase 6 — Arqueo como operación y categorías de sistema

**Objetivo**: Historia 6 P3 completa con ajuste seguro. **Prueba independiente**: contar una
cuenta con faltante/sobrante/cero diferencia, invalidar preview con otro movimiento y anular
el ajuste sin borrar contado anterior. P-6 A quedó registrada el 2026-12-18;
la fase sigue sujeta a revisión y aprobación del diseño.

- [ ] **T-006-B601 [T]** — Red: US-6, FR-005/006/012, P-6 A, ADR-028/044,
  INV-3/12/17; Q1–Q8 y tabla K.

| Caso K | Entrada / condición | Salida esperada |
|---|---|---|
| K1 | Diferencia positiva/negativa/cero y contado firmado; saldo a hoy 100.000, gasto de mañana 30.000, contado 100.000 (también entrada futura y banco) | expected_balance es 100.000 a hoy aunque saldo actual sea 70.000; diferencia 0, constancia sin ajuste. Otros casos entrada/salida exacta; ninguna CC/costo |
| K2 | Preview y post/void concurrente misma cuenta (incluido dueño de prueba B403 con cuenta archivada/restaurada), otra cuenta sin cambio en esta | Misma cuenta invalida 409, revisión aumenta una vez por cuenta; otra no invalida activity_revision de esta. Completa subcaso arqueo de B403 |
| K3 | Preview solo contado; cliente envía effective_on extra; confirmación con día de preview anterior a medianoche sin cambio de revisión; movimiento futuro con contado igual al saldo a hoy | Preview con campo extra 400; preview válida devuelve hoy local y excluye mañana. Confirmación de otro día 409 sin arqueo; moneda ajena 422, especial/archivada 409. Futuros no producen ajuste ficticio |
| K4 | Cuenta/categoría renombradas, categoría usuario ocupa nombre sistema, backfill repetido | Buscar clave/sentido; no apropiarse/renombrar fila usuario; no duplicar claves |
| K5 | Nueva/existente empresa, arqueo de ambos sentidos; intento archivar/cambiar key/type | Ambas claves existen con tipos fijos; SQL y servicio rechazan alteración/archivo |
| K6 | Confirmar/void fallan en ajuste/constancia/audit/comando, anulación completa de arqueo por HTTP y replay después de void | Rollback íntegro o recibo confirmado, primer contado conservado |
| K7 | Diferencia excede SignedMoney pese a contados individuales válidos |422 íntegro, no float ni movimiento desbordado |

**Green**: diferencia recalculada con revisión bajo CashBook, categorías nuevas en registro
y backfill según ADR-028. **Refactor**: ajuste usa constructor de movimiento con clasificación
propia, no ingreso/gasto operativo artificial.
- [ ] **T-006-B602** — Implementar migración de categorías/sembrado y arqueos preview/create/list,
  vigencia derivada por operación, tipos/contrato y auditoría (mismas referencias).
- [ ] **T-006-B603 [T]** — Red: concurrencia arqueo vs archivo/transferencia/void, límites de
  zona horaria cerca de medianoche, consulta arqueos anulados y permisos de ambos roles.
  **Green**: snapshot histórico íntegro y caja coherente; **Refactor**: Clock una vez y
  LocationInTx, sin nueva configuración de monedas (FR-008/011/012, SC-002, INV-11/12).
- [ ] **T-006-B604** — Completar integración/clasificación de ajuste y documentación de
  categoría sistema y frontera 009; no implementar reportes ni editar ADR 028 Accepted.

**Checkpoint**: make check + Redocly + diff + code-reviewer; Historia 6 entregada y siembra
nueva/existente probada. No se deja P3 escondido como función inexistente al cerrar 006.

### Fase 7 — Consistencia, privacidad, performance y aceptación de caja

**Objetivo**: SC-002 verificable, contratos/aislamiento/operación completos, sin reclamar
SC-001 móvil antes de frontend/usuario. **Prueba independiente**: dataset sintético de 20.000
movimientos/100 cuentas/3 años, recomputación exacta de cada cuenta y fallos del barrido.

- [ ] **T-006-B701 [T]** — Red: SC-002, NFR-001…004, todas INV, Q1–Q8.

| Caso final | Resultado esperado |
|---|---|
| Cadena de apertura/directos/transferencias/void/arqueos con retroactividad | Recomputación independiente usa AuditFacts crudos distinto de Validity normal y coincide por cuenta/moneda y cada prefijo; máximo 20 lotes de vigencia para 20.000 operaciones, no una query por movimiento |
| Corrupción previa o escritor que viola moneda/cardinalidad/rango, sin saldo materializado | Anomalía/500+alerta segura, nunca reparar dinero ni entregar parcial |
| Barrido inicio/cada 24 h con TenantReadSnapshots nuevo, CompanyDirectory/rol/query falla o presupuesto agotado | BEGIN fija REPEATABLE READ READ ONLY antes de SELECT de setRole; todos los proveedores reciben misma db.Tx/rol tenant y ven una foto aunque un escritor confirme entre lotes. No row locks de CashBook ni operations; escrituras desde callback rechazadas. Sin proveedor/fallo: incompleto, gauge −1, last_complete no avanza; cursor justo |
| BalancesInTx real, el mismo que usa el panel, dentro de InTenantReadSnapshot en PostgreSQL 18 con rol empresa | Termina sin error y sin ninguna cláusula de lock; da los mismos saldos, prefijos y totales que el panel sobre los mismos hechos. Control negativo: pedir CashBook FOR SHARE en esa tx falla con «cannot execute SELECT FOR SHARE in a read-only transaction» |
| Camino interactivo de panel, ficha, historial y vista previa tras separar lock y cálculo | Sigue tomando CashBook FOR SHARE antes de calcular: un escritor concurrente espera hasta que el lector termina. Ningún otro llamador usa BalancesInTx sin lock ni foto |
| 2 tenants con todos los hijos, roles existentes/futuros, SQL/HTTP/S3 y pool reutilizado | Cero acceso cruzado y mínimos grants; selector exacto sin datos sensibles |
| Canarios en nombre/importe/descripción/motivo/archivo/query/contado | Cero aparición en app/proxy/CDN/APM/trazas/audit genérico; endpoint 405/500 incluido |
| Cinco escritores, dos lectores panel/historial y control diario de la misma empresa | Dos lectores FOR SHARE avanzan juntos y bloquean al escritor hasta terminar, sin promoción a escritor. Snapshot de control no retiene CashBook y permite confirmar comandos durante el barrido. Fotos coherentes, sin doble efecto; medir espera real por nivel |

**Green**: evidencia financiera y privacidad completa. **Refactor**: un cálculo canónico y
recomputación independiente no reutilizan el mismo código para certificarse a sí mismos.
- [ ] **T-006-B702** — Implementar nuevo db.TenantReadSnapshots.InTenantReadSnapshot con
  opciones de BEGIN, rol tenant y política de entrada pre-callback del runner; no alterar
  InTenantTx global ni SET TRANSACTION tardío. Conectarlo a consistency PeriodicTask, que llama
  BalancesInTx directamente y no el método interactivo que toma FOR SHARE, y señales/runbook/canarios de
  despliegue, readiness y reprovision conforme modelos; ninguna reparación automática.
- [ ] **T-006-B703 [T]** — Red/evidencia: 20 calentamientos + 200 muestras secuenciales por
  alta/ingreso/gasto 100 imputaciones/transfer/void/ficha/panel/historial (simple/filtros),
  dataset anterior. p95 posición 190 objetivo ≤500 ms sin IO archivos. Barrido ≤60 s por empresa,
  presupuesto 300 s global sin afirmar cobertura completa si parcial. Publicar entorno CPU/
  Go/PG y latencias; no fabricar resultados. SC-001<20 s exige frontend/usuario posterior.
  **Green**: metas o limitación explícita verificable; instrumentar como primer sospechoso
  el recálculo completo de prefijos, vigencia por lotes y total por moneda bajo CashBook.
  **Refactor**: optimizar lotes/índices
  antes de proponer caché o reducir consistencia (NFR-001/003, SC-001/002, ADR-043).
- [ ] **T-006-B704** — Cerrar contrato/manifest/trazabilidad/evidencias y documentación viva.
  Registrar pendientes reales 007/004/005/008/009/010 y de frontend/usuario; no activar
  capacidades financieras con mocks ni declarar esas specs aprobadas.

**Checkpoint**: make check + Redocly + diff + code-reviewer sin hallazgos bloqueantes;
SC-002 exactitud/barrido acreditados en alcance de 006, privacidad del despliegue verificada.
SC-001 y pruebas con usuario pendientes si aún falta frontend; reportarlo expresamente.

### Trazabilidad

| Historia / objetivo | FR / SC | ADR / DD | Pruebas |
|---|---|---|---|
| US-1 cuentas/aperturas/caja inicial | FR-001/010/011; SC-002 | ADR 029/043/044, DD-4/5 | B101/103/105/301/303 |
| US-2 directos/costos/comprobante | FR-002/004/007/013; SC-001/002 | ADR 035/036/042, DD-6/9 | B201/203/501/503 |
| US-3 transferencia/multimoneda | FR-003/007; SC-002 | ADR 029/042/043, DD-1/4 | B301/303/401 |
| US-4 saldos/historial | FR-005/008/014; SC-002 | ADR 043, DD-2/7/11 | B101/103/105/107/301/701/703 |
| US-5 anular/reintentar | FR-006/007/009 | ADR 042/043, DD-3/8/12 | B101/401/403/501 |
| US-6 arqueo | FR-012/011/005 | ADR 028/044, DD-10 | B601/603 |
| Integración con 007 (deltas a–d) | FR-006/007/009/013 | ADR 042/043, DD-3/8/9/12 | B101/401/403/501 |
| Aislamiento/seguridad/operación | NFR-001…004; SC-001/002 | ADR 005/013/043, plan §10/12/13 | B103/203/303/503/701/703 |
| Contrato 0.2.0: apertura vigente, etiquetas, name_taken (revisión UI 2026-12-28) | FR-001/005/014 | DD-5, data-model §4.3/§6, plan §7.1/§9 | B105/107/201 (C10/C11)/301 (M5/M6/M7/M13) |

Cambiar endpoint/modelo/locks/vigencia/participantes exige actualizar plan/modelo/research,
OpenAPI, esta tabla y pruebas relacionadas en el mismo cambio. Los checklists no sustituyen
aprobación de diseño ni code-reviewer. Este archivo no autoriza escribir código en este turno.
