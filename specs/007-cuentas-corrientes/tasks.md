# Tasks: Cuentas corrientes

## Backend

### Puerta de entrada y convenciones

**Diseño aprobado por el usuario (2026-12-19)**: spec/plan/modelo/contrato y
ADR-045…047. Decisiones de producto registradas: P-1 B, P-2…P-9 A e I-1 A.
Todos los casilleros abiertos. Primero se implementan las fases de 006 y 007; después
004 fase 7→fase 8→aprobación 005. 004 fase 9 consume costos entregados por 006/007.
No se edita ui.md ni se agrega sección Frontend.

**Contrato 0.2.0 (aprobado por el usuario el 2026-12-28, tras la revisión de la interfaz)**:
cambio aditivo de respuesta, sin tocar spec.md. `PrivateLedgerSummary.opening_payables`
expone el pendiente de la apertura acreedora del proveedor (R17 en fase 1, S23 en fase 2);
`Allocation.project`, heredado del contrato 0.2.0 de 006, se resuelve también en compras y
cargos (S24); el delta I-3 deja escrito que el id de cada cobro que lista 004 es el de
`CustomerReceipt` (P12). Sin ADR: no cambia ninguna decisión.

Una fase por invocación de backend-developer, modo completo del proyecto; cada
checkpoint requiere code-reviewer. Huecos de diseño vuelven al arquitecto/usuario,
nunca se deciden en código. Rama por fase desde main con PR; merge del usuario.
Si las dependencias no están en main, esperar su merge, no trabajar sobre una
versión desconocida ni instalar un proveedor vacío para pasar un checkpoint.

- IDs T-007-Bnnn; [T] antes de la tarea que implementa. Nombres por funcionalidad:
  receipts.go, TestReceipt_…, nunca fase/id/caso/revisión. Trazabilidad en comentario
  // T-007-B101 (Q1–Q8, R1–R16): …; no nombres de símbolos con T-007. Los ids de caso
  retirados (por ejemplo S8) no se reutilizan.
- Mayoría pruebas unitarias table-driven del dominio; sustituir Clock, repositorio
  de dominio y fronteras al probar una regla pura. En integración usar PostgreSQL 18,
  roles/RLS/locks/commit y servicios 006/007 reales; HTTP con sesión/CSRF reales.
  Los tests de locks y reconciliación corren con el rol de empresa (`crm_t_…`), no con
  el dueño de la base, para que un lock sin privilegio falle como en producción.
  Renderer real al probar PDF. Fault injection solo en ventana de fallo, no sustituir
  lo que se verifica.
- Barreras sincronizan carreras, sin sleeps/orden de suite. Parametrizar ARS/USD,
  ambos sentidos/signos. Datos sintéticos, sin contenido real ni secretos en salida.
- No duplicar las rutas canónicas 004/006. Cada fase registra sus operaciones propias; las
  de fases posteriores no van al router y figuran en `pendingOperations` hasta su fase
  (decisión del usuario, 2027-01-02; plan §7).
  Al cerrar fase 6 no queda operación propia sin implementar. Cheques reales 010,
  comprobantes del slot de 006 y activaciones 004/005 tienen gates propios y no se
  acreditan con mocks.

### Comandos reales y casos transversales

Makefile: make check = lint + go test -race ./... + go test -race -tags=integration ./...,
Docker/PostgreSQL 18 necesario para integración. Tests focalizados por nombre funcional
primero; después checkpoint completo. No npm ci/install ni tocar node_modules para
validar diseño. Redocly se corre con una instalación existente de `web/node_modules`
(en este repo o en otro worktree del mismo proyecto), con estos argumentos:

```sh
make check
web/node_modules/.bin/redocly lint specs/007-cuentas-corrientes/contracts/openapi.yaml --config web/redocly.yaml --extends recommended
git diff --check
```

Diseño de este turno: solo lint/Redocly/diff por orquestación; no tests ejecutables
nuevos ni benchmarks de funciones inexistentes. Implementación sí requiere todos
los checks de cada fase, evidencia y revisión independiente.

| Grupo | Red transversal, aplicar a cada comando/consulta correspondiente | Salida |
|---|---|---|
| Q1 formato | Unknown/trailing JSON/tipo/fracción/nulo indebido/fecha ilegible y multipart duplicado | 400 sin efecto; path sin valor. |
| Q2 límites | 0/−1/MAX_SAFE/MAX_SAFE+1, moneda desconocida, NUL/UTF-8/runas/espacios, 64 KiB−1/igual/+1 | Acepta límite o 422 semántica/413 bytes; no float. |
| Q3 pertenencia | Dos tenants y padre/hijo/categoría/rol/proyecto/cuenta cruzados, UUID inválido | 404 o lista vacía de filtro según contrato; sin ids ni datos ajenos. |
| Q4 autorización | Sin sesión/CSRF incorrecto, Operador con cuerpo inválido a privado, todos los roles de Party | 401/403 antes de lookup/body; customer permitido y DTO seguro. |
| Q5 repetición | Igual request/actor/semántica antes/después archivo/void; distinto actor/kind/target/plan; simultáneo | Un efecto/recibo, diferente 409; auditoría no duplicada. |
| Q6 fallo parcial | Falla en cada INSERT/audit/comando/pata y COMMIT incierto con presencia/ausencia/DB inaccesible | Rollback completo o resultado probado tras esperar la fila de reconciliación del comando (plan DD-3); unknown 503 conserva request/cuerpo. |
| Q7 SQL | RLS/FK tenant, UPDATE/DELETE hechos, cláusula de lock sobre tablas de 007/operations/cash_books desde ledger, rol existente/futuro, pool reusado | Sin fuga/escritura ajena; solo grants mínimos documentados; ninguna query de ledger bloquea tablas ajenas ni las propias. |
| Q8 aritmética | Prefijo fuera de rango aunque final quepa, total costos/proyecto, void que desborda, agregado previo corrupto | Alta 422/void 409 íntegro; corrupción 500+alerta, no recortar. |

Todos los grupos forman parte del test Red de cada fase, no casilleros de prueba
genérica que un implementador pueda omitir. Query inválida 400, valor válido ajeno
de filtro lista vacía, recurso/padre/hijo ajeno 404. Permiso precede todo recurso.

### Fase 1 — Cobro a cuenta, apertura residual y libro por HTTP

**Dependencias**: 006 fases 1–4 implementadas y revisadas (cuentas, movimientos,
PostInTx, dispatch de dueños y protocolo Prepare/Validate/MarkVoided/Apply).
**Objetivo**: primer slice HTTP→servicio→BD→caja+CC con dinero corregible; libro
customer, apertura residual solo customer/supplier, consulta/RoleBalances reales y
reconciliación de COMMIT incierto. **Prueba independiente**: crear cliente, cargar
residual, cobrar a cuenta desde cuenta 006, ver caja y CC, pedir el recibo desde la
fila del historial y anular por operación.

- [x] **T-007-B101 [T]** — Red: US-1/5/6, FR-001/003/004/008…013,
  SC-003/004, P-1/2/6/9, ADR-029/031/042/043/045, INV-1…5/9/12…15/17/19,
  Q1–Q8 y tabla R (R1–R17). Unitarias signo/moneda/huella/rango/elegibilidad de
  apertura; integración con 006 real.

| Caso R | Entrada/condición | Esperado |
|---|---|---|
| R1 | Customer sin entradas, cada moneda/rol en Party multirrol | Ceros conocidos sin crear hechos; saldos de roles/monedas separados. |
| R2 | Apertura± customer/supplier ARS/USD, cero, otra vigente, confirm_residual false, fecha mañana | ±válida solo en esos roles sin caja/costo; demás 422/409; void y otra conserva historia. |
| R3 | Cobro a cuenta misma moneda, distinto moneda con ambos importes | Caja entrada original y CC−total exactos en una operación; no tasa. |
| R4 | 1/20/21 medios; cuentas duplicadas/especial/archivada; 20 medios en distintas monedas | 1…20 regulares distintas aceptadas; inválido 422/409; ninguna pata parcial. |
| R5 | Falta equivalente distinta moneda; redundante diferente misma moneda; suma cancelada≠total | 422 completo, sin conversión inventada ni float. |
| R6 | Cobro excede saldo sin/con confirm_credit; saldo cambia mientras espera | 409 sin confirmación; con confirmación crédito exacto, sin saldo caja al Operador. |
| R7 | A cuenta teniendo proyectos/deuda comercial | Solo ledger general cambia; cuotas/proyectos intactos. |
| R8 | Void cobro desde ruta 006 y apertura desde su operación; replay/otro request/otra razón; cobro sobre cuenta archivada con saldo 0 | Tombstone único, ambas patas fuera de cómputo; primer motivo/autor intactos, no desanular. La cuenta archivada se restaura y su activity_revision sube una sola vez, aplicado por cash en ApplyVoidInTx; ledger no escribe tablas de cash. |
| R9 | Falla caja/audit/comando y COMMIT incierto en cada punto | Un commit o ningún dinero parcial; reconciliación bajo el rol encuentra recibo o prueba ausencia. |
| R10 | Historial con filtro/offset/anulados y filas ocultas | Acumulado de toda moneda/rol, anulados 0; orden fecha/registro/id; consulta íntegra. |
| R11 | Fecha mañana y anterior a apertura caja; límites locales cerca medianoche | Mañana permitida, caja anterior apertura 422; Clock/Location coherentes. |
| R12 | Libro con 1.000 y con 20.000 entradas, referencias por lote | Sin Get por fila ni JOIN store ajeno; lote≤1.000, fallo de lote respuesta íntegra 503. |
| R13 | Admin intenta apertura± para employee/partner propios, cada moneda; Party multirrol con customer/supplier | 422 validation_failed con errors.field=role y errors.code=invalid_value; ningún libro/operación/entrada/caja/costo/comando/auditoría nuevo. Sin hechos el saldo sigue cero. Otro rol elegible no habilita este. |
| R14 | Mismo rechazo de apertura con Operador o tercero/rol ajeno/inexistente | 403 tras permiso o 404 por pertenencia/inexistencia, antes de revelar datos; no sustituir por el 422 del recurso autorizado. |
| R15 | N-2, con el rol de empresa: cobro a cuenta con barrera después de todas sus escrituras y antes de COMMIT, reteniendo rol y CashBook; reconciliación concurrente del mismo request. Variantes COMMIT, ROLLBACK y lock no obtenido en 5 s. Control: la misma lectura del comando sin esperar el rol | La reconciliación espera el lock del rol: tras COMMIT devuelve el recibo; tras ROLLBACK informa ausencia probada; sin lock 503 outcome unknown con el request conservado. La lectura de control sin espera ve «ausente» mientras el original está en vuelo, lo que documenta por qué está prohibida. Ninguna query de ledger bloquea `cash_books` ni `operations`. |
| R16 | I-2: Operador abre el historial de un cliente con un cobro a cuenta de ayer y una apertura | Cada fila trae source_id según su kind; con el de la fila del cobro, `GET /customer-receipts/{id}` y su documento responden 200 (documento en fase 5); `GET /ledger-operations/{id}` sigue 403. |
| R17 | Contrato 0.2.0: GET del libro supplier con apertura acreedora −500 ARS vigente; con apertura deudora +300 USD; sin apertura; con la acreedora anulada; libro employee; as_of anterior a la fecha de la apertura; libro customer | Acreedora: opening_payables con una fila ARS {opening_id = source_id de la fila de apertura del historial, operation_id, effective_on, amount 500, pending 500}; en esta fase no hay aplicaciones y pending = amount. Deudora, sin apertura, anulada, employee y as_of anterior: lista vacía. El DTO customer no tiene la propiedad. Una apertura vigente por moneda, nunca más de dos filas. |

**Green**: una OperationDraft/tx/cabecera, identidad/autor/fecha compartidas, hechos
inmutables y recibo seguro, todas filas RLS. **Refactor**: no extraer plataforma
monetaria sin necesidad ni duplicar saldo en Party/cash/project.
- [x] **T-007-B102** — Implementar modelo 007 del slice, ampliación cerrada de kinds
  ledger en operation/cash, puertos de roles con disponibilidad/replay, alta/consulta
  con source_id y anulación propia completa con el protocolo de 006, reconciliación
  bajo el rol, guard de apertura solo customer/supplier y mapeo 422
  validation_failed/role invalid_value, Commands/HTTP/Document registration (mismas refs).
  PrivateLedgerSummary.opening_payables (R17) se deriva de party_openings y la misma
  vigencia que el saldo, sin columna ni pendiente guardado (data-model §3.3/§3.7).
- [x] **T-007-B103 [T]** — Red: RoleBalances real con±ARS/USD, saldo neto de monedas
  que parece cero, retirar y reactivar mismo rol, anular con rol retirado/tercero
  archivado, carrera RemoveRole/cobro/void; RoleUsage no se reemplaza. Operador
  consulta supplier con permiso contacto, employee/partner, GET privado y selector
  cuenta de 006; todos 403 salvo cliente, sin fields sensibles ni warnings caja en
  CustomerCommandReceipt. JSON de cliente no admite partner_totals ni reference_pay.
  **Green**: no retiro con saldo por moneda, historia legible y no nuevo movimiento
  sobre referencia retirada; error proveedor 503, no vacío. **Refactor**: puerto
  consumidor/errores y guards centrales (FR-001/008/009, ADR-031, INV-9/12/15).
- [x] **T-007-B104** — Reemplazar NoLedgers por proveedor real, mantener RoleUsage;
  mapear error saldo 409 sin exponer balances privados, DTO/permisos/contrato y
  guardas de arranque. No activar FinanceSummary 004 todavía (mismas referencias).

**Checkpoint**: make check+Redocly+diff+code-reviewer, integración real 006/007 y
RoleBalances/RoleUsage, dinero de este slice corregible. Registrar capacidades
restantes como pendientes, no requerir mock de 005 ni aprobarla implícitamente.

### Fase 2 — Compras, pagos, aplicaciones, saldo a favor y costos originales

**Objetivo**: compra/pago/contado/aplicación de saldo completos, costos multiproyecto
y anulaciones. **Prueba independiente**: dos compras→pago parcial mixto→anular compra
y ver pago a favor/caja intacta→cargar otra compra y aplicarle el saldo a favor→anular
pago y verificar pendientes/costos. Requiere Project lock y proveedor de vínculos
históricos de 006, sin activar finanzas 004.

- [ ] **T-007-B201 [T]** — Red: US-2/6, FR-002…007/011/014/016, P-3/4/6, I-1 A,
  ADR-035/042/043/045/046, INV-3/5…9/13/14/18, Q1–Q8 y tabla S.

| Caso S | Entrada/condición | Esperado |
|---|---|---|
| S1 | Compra sin/con número/vencimiento, total/categoría válida | CC−total, caja 0; una compra, pendiente total. Vencimiento anterior permitido. |
| S2 | 0/1/100/101 imputaciones, duplicado/modo mixto/proyecto ajeno/archivado/cerrado/otra moneda | 0…100 válido; inválidos 422/404/409; cerrado/otra moneda válido conservando origen. |
| S3 | 101 centavos y 50%+50%; 51+50 exactos; porcentaje 0/10001/resultado 0 | 102 rechaza; 101 exactos acepta; inválido 422 sin costo/caja/deuda parcial. |
| S4 | Pago automático: dos fechas y vencimientos invertidos/empatados, compra después del pago | Manda fecha compra/registro/id; compra posterior al pago se omite, mismo proveedor/moneda. |
| S5 | Selección explícita 0/100/101, duplicados/otra moneda/proveedor/exceso pendiente/suma>pago; compra posterior al pago | Vacío a cuenta; hasta 100 válido, compra posterior permitida en explícito; resto 422/404 sin pago parcial. |
| S6 | Pago mayor deuda, sin compras | Resto a cuenta, no compra ficticia ni ingreso; caja salida/CC+ exactas, sin costo. |
| S7 | Categoría omitida: una compra activa/varias/ninguna/archivada/solo apertura; categoría explícita | Una compra activa→su categoría, resto supplier_payments; elegida expense activa válida bloqueada antes del rol. Renombre no altera clave. La categoría de la compra se lee sin lock bajo el rol. |
| S8 | Retirado por M-5 | El 409 por categoría candidata ya no existe; el archivo concurrente se prueba en S21. |
| S9 | Compra contado con deuda antigua | Solo paga compra nueva por igual total, dos entradas/neto 0 y salida(s) con la categoría de la compra (M-7); costo una vez. |
| S10 | Anular compra pagada o pago parcial; volver a consultar aplicaciones | Origen/app inactiva por vigencia, pago/caja siguen a cuenta sin redistribuir; void pago reabre compras. |
| S11 | Anular contado por id de cualquier efecto | Toda operación/costo/caja/CC excluida, nunca solo compra o pago. |
| S12 | Anticipo previo y compra nueva posterior sin acción; más de 100 compras FIFO | Anticipo no se aplica solo; automático no trunca plan, totales de todas antes de paginar sugerencia. |
| S13 | I-1: pago a cuenta de 100.000 el 1/12, compra de 100.000 el 10/12, aplicar saldo a favor automático y explícito | Compra pendiente 0, crédito 0, saldo 0; ninguna entrada de libro, movimiento de caja ni costo nuevo; aplicación ligada al pago y a la compra. |
| S14 | I-1: compra 1.000 pagada, anulada y recargada por 1.100; aplicar el crédito liberado | Compra nueva pendiente 100 = −saldo; el pago, su caja y su eventual conciliación no se tocan. |
| S15 | I-1: apertura acreedora −500 y compra B −300 posterior; pago automático 500; variante con compra cargada con fecha anterior al corte de la apertura | 500 a la apertura, B pendiente 300, pendiente total 300 = −saldo. La apertura va primero aun en la variante (regla fija). |
| S16 | I-1: anular la aplicación de saldo; replay del mismo request; segundo void | Compras reabiertas y crédito disponible otra vez, sin reaplicarse solo; caja y saldo sin cambio; replay mismo recibo; segundo void no-op con primer motivo. |
| S17 | I-1 guardas: importe>crédito disponible, importe>pendiente total en automático, explícito con suma≠importe, compra anulada/de otro proveedor/otra moneda, apertura deudora como destino, 101 destinos | 422 íntegro sin filas (404 para ids ajenos). |
| S18 | I-1 orígenes: apertura deudora (anticipo migrado) y dos pagos con crédito; aplicar parte | Se consume primero la apertura deudora y después los pagos por fecha/registro/id; cada fila conserva su origen. |
| S19 | Anular el pago que financió una aplicación de saldo; anular la compra destino de una aplicación de saldo | Las filas de esa aplicación con el pago anulado dejan de contar y la compra se reabre, sin buscar otro crédito; con la compra anulada el crédito vuelve al pago. Nada se reasigna. |
| S20 | INV-18 en todos los casos anteriores | Crédito disponible − pendiente = saldo del libro proveedor por moneda. |
| S21 | M-5: archivar la categoría de la única compra en paralelo a un pago automático, con barreras en ambos órdenes | Sin 409 ni lock tardío: si el archivo confirmó antes de la lectura, supplier_payments; si no, la categoría de la compra. Ambos resultados válidos; ningún deadlock. |
| S22 | Sugerencia de aplicación de saldo con crédito 100 y dos compras pendientes de 50: (a) explícito con una sola compra por 50, sin `amount`; (b) igual con `amount` 50; (c) igual con `amount` 100; (d) automático sin `amount`; (e) explícito con lista vacía, destino sobre su pendiente o suma mayor que el crédito; (f) automático sin nada que aplicar; (g) explícito con 100 destinos y `limit` 20 | (a) y (b) devuelven `amount` 50; (c) y (e) 422; (d) 100; (f) `amount` 0 sin filas; (g) `amount` es la suma de los 100, no la de la página. En (a), (b), (d) y (g), enviar al comando el `amount` devuelto y la misma `application` da 201 sin modificar nada; la consulta no escribe filas. |
| S23 | Contrato 0.2.0: apertura acreedora −500 ARS; pago automático de 200 (va primero a la apertura); aplicación de saldo explícita de 100 con destino la apertura; anular el pago; consulta con as_of anterior a la aplicación de saldo; pagar el resto hasta 0 | opening_payables[ARS].pending pasa 500 → 300 → 200; tras anular el pago, 400; con as_of anterior a la aplicación de saldo, 300 (cuentan las aplicaciones cuya operación creadora tiene effective_on ≤ as_of, con vigencia actual); con pendiente 0 la fila sigue listada. En cada paso pending coincide con el pendiente de la apertura que usan el planificador (S15/S22) y SupplierPayables, y entra en INV-18 (S20). |
| S24 | Contrato 0.2.0 de 006 en esta spec: compra y cargo con imputaciones a un proyecto que después se renombra y se archiva; proveedor de etiquetas caído | Purchase.allocations[].project y PrivateOperation.allocations[].project = {id, number, name, archived} actuales, resueltos por lote con ProjectLabelsInTx de 006 (T-006-B107/B108), sin consulta por imputación; proveedor caído 503 de la respuesta entera. |

**Green**: pendiente/aplicaciones/categoría bajo rol y costos bajo Project, una
autoridad por hecho; la sugerencia y el comando dan el mismo importe. **Refactor**:
funciones puras sin FIFO duplicado en query/HTTP, un único planificador de aplicaciones
para pago, aplicación de saldo y sus sugerencias, no UPDATE de aplicaciones ni costo al
pagar. El pendiente de opening_payables sale del mismo cálculo de pendiente por destino.
- [ ] **T-007-B202** — Implementar compras/costos/aplicaciones generalizadas/pagos/
  atajo/aplicación de saldo a favor, endpoints de consulta/sugerencia, listado de
  aplicaciones por operación y anulaciones completas desde esta fase, manteniendo
  contratos/límites/RLS y categoría explícita bloqueada antes del rol (mismas refs).
  Incluye opening_payables con aplicaciones (S23) y Allocation.project en compras y
  cargos (S24).
- [ ] **T-007-B203 [T]** — Red: dos pagos compiten por pendiente, pago automático y
  aplicación de saldo compiten por la misma compra, compra retroactiva, compra/void vs
  pago, dos costos con proyectos en orden inverso, archivo/cambio identidad
  concurrente; void/rango/audit/restauración de cuenta 006 falla→sin cambio parcial.
  COMMIT incierto de un pago y de la anulación de un pago, con el rol de empresa:
  reconciliación espera el rol como R15. Snapshot costos bajo Project y links
  históricos aun void; Operador 403 para todo proveedor/costo. **Green**: una
  serialización válida, no sobreaplicar ni deadlock; CommercialLinks sigue compuesto
  sin Finance 004 falso. **Refactor**: lote/vigencia propia y locks ordenados
  (FR-005/006/014/016, SC-003, INV-6…9/13/14/18/19).
- [ ] **T-007-B204** — Componer vínculos históricos 007+006 y frontera costos para 004
  F 9, validar total completo por moneda y privacidades; publicar SupplierPayables
  para 009; registrar deltas, sin habilitar costos/margen 004 antes de su fase
  (mismas referencias). La cobertura ledger de vínculos de proyecto por ahora solo
  lee costos; falta ampliarla a cobros y ajustes. `pending` debe descontar
  `payment_applications`, también en `pending_only`, junto con el primer escritor de pagos.

**Checkpoint**: make check+Redocly+diff+code-reviewer. FIFO/atajos/aplicación de
saldo/void/costos con BD/caja/Project reales; ni pagos ni anulaciones reimputan costos
o reasignan aplicaciones solas.

### Fase 3 — Empleados, adelantos, aportes y retiros

**Objetivo**: terminar operaciones propias por rol, siempre corregibles.
**Prueba independiente**: cargo imputado→pago mayor→adelanto; pago directo→void;
aporte y retiro multimoneda del mismo Party empleado/socio sin mezclar libros.

- [ ] **T-007-B301 [T]** — Red: US-3/4/6, FR-001…005/008/009/011,
  P-1 B/P-3/5/6, ADR-029/031/042/045/046, INV-1…6/9/12…15/17, Q1–Q8.

| Caso E | Entrada | Esperado |
|---|---|---|
| E1 | Cargo válido con/sin costos y ReferencePay ausente/presente | CC−cargo/costos al origen; ningún cargo automático ni cálculo nómina. |
| E2 | Empleado parte de cero; pago real inferior/igual/mayor deuda o sin cargo, tras rechazo de apertura | CC+ y caja−, excedente adelanto positivo permitido por P-5 A, sin costo ni aplicaciones a cargos; no saldo inicial para migrar adelanto previo. |
| E3 | Directo con misma moneda u otra y varios medios | Cargo/pago mismo total libro, entrada−/+ y salidas exactas, costo una vez. |
| E4 | Aporte/retiro±efecto, retiro excede aportado, ARS/USD cruzados | Caja y CC según signos, ambos importes; no costo/utilidades/interés. |
| E5 | Tercero employee+partner y también customer/supplier, sin movimientos; intento de apertura y luego aporte/retiro reales | Empleado/socio empiezan en cero; apertura de esos roles 422 sin efectos. P-5 A conserva operaciones/excedentes reales y libros separados; socio aportado/retirado/neto por moneda, sin propiedad opening en PartnerTotals y neto=−balance. |
| E6 | Void cargo ya pagado/pago/aporte/retiro/directo, referencia archivada | Hechos relacionados completos, pago de cargo anterior sigue vigente; correctivo permitido sin desanular. |
| E7 | Falla segunda entrada/medio/costo/audit/commit incierto y replay | Nada parcial o recibo probado tras esperar el rol; un solo costo/movimiento/operación. |

**Green**: políticas simples del rol, mismas invariantes monetarias y permisos.
**Refactor**: compartir valor/validación de medio sin módulo contable genérico.
- [ ] **T-007-B302** — Implementar cargos/pagos/atajo/socios, subtipos/RLS,
  categorías por clave, consultas y void completo desde la fase (mismas refs).
- [ ] **T-007-B303 [T]** — Red: retiro de rol/archivo vs cargo/aporte/void, signos
  FR-009±0, categorías renombradas/archivadas/reservadas, 2 tenants/ambos roles,
  límite de 20 medios y agregados/costos fuera de rango; Operador no infiere rol
  privado por error/replay. **Green**: datos/DTOs exactos y privados, sin nuevo
  permiso de 001. **Refactor**: reglas del tipo en un lugar (FR-008/009, SC-004).
- [ ] **T-007-B304** — Completar contratos/rutas privadas, links/costos y
  documentación de signos/totales; no implementar nómina ni reportes 009.

**Checkpoint**: make check+Redocly+diff+code-reviewer, todas operaciones propias
por rol y anulaciones reales, advertencias de caja solo Admin y costo al origen.

### Fase 4 — Proveedor financiero de proyectos y coordinadores completos

**Objetivo**: entregar puertos fuente ongoing/ajuste/aprobación, snapshots/costos/
guardas y dispatch seguro que permitan 004 F 7/F 8 sin ciclo. **Prueba independiente**:
frontera InTx con project operativo/BD real, mandatos de coordinador controlados y
cobro 007 real sobre ongoing; fallo de callback raíz revierte Project/libro/caja.
El coordinador de prueba no acredita rutas ni fase 7/8 de 004 ni aprobación 005 real.

- [ ] **T-007-B401 [T]** — Red: US-1.1/1.9/6, FR-002/003/005/010…012/015,
  ADR-035/042/043/045, INV-4/8…11/13/14/20, Q1–Q8 y tabla P.

| Caso P | Entrada/condición | Esperado |
|---|---|---|
| P1 | Project normal sin fuente, proveedor instalado; proveedor ausente/falla | none/ceros conocidos; ausente 409; instalado falla 503, nunca falso 0. |
| P2 | Ongoing monto positivo, previo 0/parcial/igual; monto derivado 0 tras bonificación | Una fuente/operación, entradas+monto/−previo si no 0, sin caja; snapshot exacto y porcentaje nulo si derivado 0. |
| P3 | Monto base 0, previo>monto/negativo/otra moneda/futuro o fuente vigente existente | 422/409 sin Project/deuda parcial; no doble saldo residual. |
| P4 | Ajuste addition/discount y void de addition que deja monto negativo | Monto/deuda cambian juntos; crear 422/void 409 sin parcial. |
| P5 | Cobro mismo cliente/proyecto, otra moneda, a cuenta, otro cliente/sin fuente/archivado; cobro mixto ARS+USD a proyecto USD leído por ReceiptsInTx | Solo proyecto válido cambia collected/balance; a cuenta no; inválido 404/409/422. ReceiptsInTx devuelve todos los medios con su importe y moneda y `applied` exacto, sin sumar monedas (I-3). |
| P6 | Dos fuentes/aprobaciones simultáneas, cambio cliente/moneda/archivo concurrentes | Project lock serializa, única fuente y moneda/cliente correctos o 409. |
| P7 | Void ongoing sin/con recibos/ajustes/compensación/costos 006/007 vigentes; cobro con fecha efectiva anterior al alta; cobro y ajuste ya anulados; cuotas existentes | Sin otros efectos vigentes permite coordinador retirar plan/archivar terminal; con cualquier otro efecto vigente, aun con fecha anterior al alta, 409 hasta corregir en su dueño (M-2); efectos anulados no bloquean. Nunca retirar costo silenciosamente. Restore recibe OpeningState. |
| P8 | ApprovalGuard: sin cobros; cobro vigente; cobro con rechazo neto 0; ajustes vigentes; **cobro anulado**; **ajuste anulado**; cobro anulado más otro vigente | EXISTS distingue cobros/ajustes vigentes; neto 0 no libera guard; cobro anulado o ajuste anulado → guarda libre (I-6); con uno anulado y otro vigente, bloquea. Sin 010 usar hechos de frontera controlados, integración real queda 010. |
| P8b | HasCommittedProjectLinks con cobro anulado como único vínculo | Sigue devolviendo true: fija cliente y moneda (caso inverso de I-6). |
| P9 | Void de fuente project/quote por `POST /operations/{id}/void`; owner ledger sin adaptador con datos | 409 invalid_state que remite a la ruta propia, sin tocar guardas ni tombstone (M-3); owner ledger faltante con datos impide arranque. |
| P10 | Snapshot bajo Project mientras cobro/void/costo/cambio rol compite | Foto coherente y ningún lock superior dentro de Snapshot/Guard/Links. |
| P11 | Ajuste, aprobación y sus anulaciones sobre un proyecto existente: falla fuente/segunda entrada/project audit/comando root y COMMIT incierto | Rollback de tx raíz o request probado por el coordinador tras esperar ese Project; fuente no duplica ni revisión de Project incrementada por 007. |
| P11a | Alta en curso con el rol de empresa: barrera después de todas las escrituras (Project, fuente, entradas, audit, comando) y antes de COMMIT; reconciliación concurrente del mismo request. Variantes: COMMIT; ROLLBACK; barrera retenida más de 5 s; primer proyecto de la empresa (contador creado en la misma tx); cliente archivado entre el COMMIT y la reconciliación. Control: `LockProject` del id nuevo durante la barrera | La reconciliación queda esperando el rol customer del pedido, no responde antes. Tras COMMIT devuelve el proyecto y la operación originales, también con el cliente archivado; tras ROLLBACK prueba la ausencia, no queda proyecto/número/fuente y el reenvío del mismo request crea uno solo; solo con la espera agotada da 503 outcome unknown y conserva el request. El primer proyecto se comporta igual. El control devuelve «sin filas» sin esperar, lo que documenta por qué el Project nuevo no sirve. |
| P11b | Falla el alta en curso antes y después de tomar el rol, sin llegar a COMMIT | Nada escrito; la reconciliación prueba ausencia y no confunde rechazo de referencia con resultado incierto. |
| P12 | I-3, identidad del cobro: ReceiptsInTx sobre un proyecto con un cobro vigente mixto y otro anulado | Cada fila de cobro lleva id = customer_receipts.id, el mismo `receiptId` de GET /customer-receipts/{receiptId} y el `id` de CustomerReceipt, y operation_id = su operación; con ese id getCustomerReceipt responde 200 para ambos (el anulado con void). Las filas compensating de 010 no son cobros de 007 y quedan fuera hasta 010. |

**Green**: proveedor cumple ADR-035 y 006 OperationDraft, aún sin activar 004/005; cada
reconciliación espera una fila anterior a su comando (INV-20).
**Refactor**: métodos InTx pequeños con locks explícitos, sin HTTP interno ni store ajeno.

P11a y P11b usan un coordinador de prueba que sigue el orden de locks de 004/DD-4 con
PostgreSQL, party y Project reales. 004 F 7 repite P11a con su servicio y su ruta: este
caso no acredita esa fase.
- [ ] **T-007-B402** — Implementar modelos/puertos/correlación de origen, snapshots,
  OpeningState, OpeningVoidGuard, guardas/links históricos, cobro de proyecto,
  ReceiptsInTx con medios e id del cobro de 007 (P12) y dueño ledger registrado. No FK activa a tablas 005
  inexistentes ni aprobación habilitada con ids sin validar; migración de 005 añade FK
  antes de activar approved_quote (mismas refs; data-model §3.10/plan §6/10).
- [ ] **T-007-B403 [T]** — Red contrato consumidor ApprovalLedger provisional:
  ApprovalFact mismos tenant/customer/project/quote/document/total/moneda/command,
  correlación igual recuperable/distinta 409, fuente ongoing bloquea aprobación.
  Void requiere operación exacta sin cobros vigentes ni ajustes vigentes; cobros y
  ajustes anulados no bloquean (I-6); costos permanecen. outer 005 conserva
  request+plan, libro no finaliza recibo root ni cambia revisión; fallar escritura
  posterior revierte fuente. PrepareVoid enumera refs inmutables antes de locks; 008
  simulado falla→ninguna parte void; 010 no instalado rechaza cualquier medio no
  regular. Anular un cobro sobre una cuenta archivada: la cuenta se restaura y su
  revisión sube una vez (I-4), en el mismo tx que el tombstone. **Green**:
  puertos/fallos seguros; **Refactor**: no confundir contratos de proveedor con
  integración 005/008/010 acreditada (FR-011/012/015).
- [ ] **T-007-B404** — Publicar adaptadores/tipos y matriz de activación para 004 F 7–F 9
  y volver a 005: ampliación Snapshot, RootCommand, OpeningState, reconciliación del alta
  en curso con el rol customer (INV-20), retiro de cuotas/revisión, Receipt.received como
  lista. Registrar qué métodos solo se activan tras delta aprobado de 004/005; no editar
  sus diseños ni cerrar sus checkpoints desde 007.

**Checkpoint**: make check+Redocly+diff+code-reviewer y proveedor 007 real bajo tx/
locks de pruebas de borde. Habilitar 004 F 7 exige su implementación y revisión;
aprobación/anulación 005 exige test real conjunto después 004 F 8/retire delta.
Ningún test con mandato/documento sustituidos certifica aprobación comercial 005.

### Fase 5 — PDF descargable y comprobantes por el slot de 006

**Dependencias**: delta de comprobantes de 006 (slot por operación con dueño ledger,
M-4) aprobado e implementado. Si 006 lo rechaza, la parte de comprobantes vuelve a
diseño antes de empezar esta fase.
**Objetivo**: Historia 1.7/5.2 y evidencia de compras completas. **Prueba
independiente**: confirmar compra→adjuntar comprobante por la ruta de 006→descargar/
retirar; cliente/Operador descarga recibo y resumen sin acceso a evidencia privada.

- [ ] **T-007-B501 [T]** — Red: US-1.7/2.1/5.2, FR-013, P-7/9,
  ADR-011/036/037/047, INV-12/16, Q1–Q7 y tabla D.

| Caso D | Entrada | Esperado |
|---|---|---|
| D1 | Comprobante de compra, pago, cargo y aplicación de saldo por `/operations/{id}/attachments` de 006: Admin con party_finances.manage; operación anulada | 201 con el protocolo de 006; anulada conserva evidencia; dinero intacto. |
| D2 | Operador, Admin sin party_finances.manage (si la matriz lo permitiera), operación project/quote | 403 por permiso del dueño; dueño project/quote rechazado por la ruta de 006 según su delta. |
| D3 | Fallo de archivo tras dinero confirmado | El dinero no se repite ni revierte; el reintento usa el mismo request de archivo. |
| D4 | Resumen customer ARS/USD rango/filtrado/anulados; supplier/employee/partner | Operador solo customer; snapshot monetario consistente bajo rol, apertura/cierre exactos por moneda. |
| D5 | Recibo mixto/anulado, nombres largos/acentos/ñ y paginación | PDF completo y marcado no fiscal/anulado; importes exactos, sin costo/saldo caja ni texto truncado. |
| D6 | M-8: foto con 10.000 y 10.001 filas | 10.001 → 422 antes de renderizar; 10.000 pasa el chequeo de filas (el documento puede igual superar páginas). |
| D7 | M-8: fixture de 1.000 filas; fixture que produce 101 páginas; documento de 15 MiB+1 byte | 1.000 filas genera PDF; 101 páginas o 15 MiB+1 → 422 íntegro pidiendo acotar rango, nunca PDF parcial. |
| D8 | Cambio libro después snapshot y durante render, render falla/cancela | PDF de foto materializada coherente con fecha; DB lock liberado, sin efecto monetario/documento público. |

**Green**: renderer real, extracción de texto y render/inspección visual de todas las
páginas de fixtures (incluye español/centavos/límites), sin documentos de datos reales;
comprobantes con 006 real y MinIO. **Refactor**: puerto pequeño de renderer, sin
importar quote/store ni prometer enlace público/SMTP.
- [ ] **T-007-B502** — Implementar PDF local tras fijar dependencia/fuente/licencias
  ADR-047, sin descarga runtime; headers privados y DTO seguro, comprobación de
  límites antes de entregar respuesta; registrar el dueño ledger en el slot de 006
  según su delta (mismas refs).
- [ ] **T-007-B503 [T]** — Red: PDF sin cuerpo/query/importe/texto en logs,
  proxy/APM/caché y errores 405/500; medición de páginas con el layout real para
  registrar cuántas filas entran en 100 páginas. **Green**: privacidad/operabilidad
  reales, **Refactor**: scheduler existente sin worker financiero nuevo (NFR-002/003).
- [ ] **T-007-B504** — Completar runbook, canarios y evidencia de PDF/cliente seguro.
  Compartir mediante descarga/dispositivo no se presenta como envío confirmado al
  destinatario (mismas referencias).

**Checkpoint**: make check+Redocly+diff+code-reviewer, flujo PG/renderer real con
evidencia visual y headers; comprobantes ledger con 006/MinIO real. SC-002 móvil
queda para frontend/usuario.

### Fase 6 — Consistencia, aislamiento, performance y cierre documental

**Objetivo**: exactitud operable y evidencias de targets, sin reclamar integraciones
ajenas. **Prueba independiente**: 20.000 entradas/1.000 terceros/100 proyectos/3 años,
recomputación independiente de rol/compra/proyecto con retroactividad/void y fallos.

- [ ] **T-007-B601 [T]** — Red: SC-001…004/NFR-001…004/todas INV, Q1–Q8.

| Caso final | Esperado |
|---|---|
| Cadena compras/pagos/aplicaciones de saldo/cargos/adelantos/socios/aperturas solo customer/supplier/cobros/void y fuentes | Recomputación por hechos crudos+AuditFacts independiente de Validity normal, todos saldos/prefijos/pendientes/créditos/costos exactos e INV-18 en cada libro proveedor. |
| Corrupción moneda/cardinalidad/huella/source/partes/app/apertura en rol no elegible o proveedor de lote falla | 500/alerta o 503 íntegro, nunca reparar hechos/saldo ni devolver parcial. |
| Consistency inicio/24 h, directorio/roles/cancel/presupuesto incompleto | Cobertura por agregado explícita, gauge−1/last_complete no avanza, cursor justo; sin reporte de cero anomalías falso. |
| HTTP/SQL todas rutas/roles/tenants y pool reutilizado | Cero acceso cruzado y campos privados; customer schemas estricto, no inferencia de fondos por warnings. |
| Void vs pago/cobro/archivo/RemoveRole/proyecto con locks en orden inverso de input | Serialización válida sin deadlock/doble efecto ni reintento ciego del callback. |
| Participante 008/010 nunca instalado vs instalado fallando/datos sin adaptador | Ausencia explícita o error/arranque cerrado; nunca anulación parcial/degradación a vacío. |
| Regla estática: queries de ledger/store | Ninguna cláusula de lock sobre tablas de 007, operations o cash_books; party_roles y projects solo vía puertos de sus módulos. |

**Green**: toda operación propia tiene tests reales de su anulación/reenvío y
consistency no se certifica con su mismo algoritmo. **Refactor**: puertos/batches
acotados, sin saldo mutable ni API genérica de asientos.
- [ ] **T-007-B602** — Implementar consistency y señales/alertas/readiness de
  módulos instalados, validación de grants/RLS y documentación operativa, sin
  autocorrección monetaria (mismas refs).
- [ ] **T-007-B603 [T]** — Red/evidencia de performance: 20 warmups+200 muestras
  secuenciales/p95 posición 190, API≤500 ms y PDF 1.000 filas≤3 s; cobro 20 medios,
  FIFO>100 compras, aplicación de saldo automática, 100 imputaciones, historial
  simple/filtros, lectores concurrentes del mismo rol, void retroactivo, 5 escritores
  concurrentes y barrido≤60 s/tenant. Publicar CPU/PG/Go/dataset/latencias y
  presupuesto 300 s; sin resultados inventados. SC-001 validar planillas con primer
  cliente, SC-002<20 s con frontend/usuario; si faltan, pendientes explícitos.
  **Green**: targets comprobados o limitación pendiente; **Refactor**: queries/
  índices/lotes antes de caches/cambiar garantías (SC-001…004, NFR-001…004).
- [ ] **T-007-B604** — Cerrar trazabilidad/contrato/rutas/documentación viva y
  evidencias; revisar compatibilidad futura 004/005/006/008/009/010. Mantener gates:
  aprobación/anulación 005 real y cheque 010 real no se acreditan por estos tests.

**Checkpoint**: make check+Redocly+diff+code-reviewer sin hallazgos bloqueantes;
SC-003/004 del backend probados. SC-001/002, frontend, despliegue/canarios fuera
del entorno y futuras integraciones siguen pendientes si no hay evidencia real.

### Trazabilidad y gates de integración

| Historia/objetivo | FR/SC | ADR/DD | Tests/entrega |
|---|---|---|---|
| US-1 cobro/a cuenta/mixtos/reconciliación | 001…004/008/009/010; SC-002…004 | 029/042/043/045; DD-3/4 | B101…104/B401…404 |
| US-2 compra/pago/contado/FIFO/saldo a favor | 002…007/011/014/016; SC-003 | 035/046; DD-5/6 | B201…204 |
| US-3 empleado/adelanto/directo | 001…005/008/009/011; SC-003/004 | 031/045/046; DD-5/6 | B301…304 |
| US-4 socio/aporte/retiro | 001…004/008/009/011 | 029/045; DD-4/5 | B301…304 |
| US-5 libro/resumen/evidencia/apertura customer-supplier | 001/008/009/013, BR-09, P-1 B; SC-001/004 | 045/047; DD-1/2, INV-17 | B101/103/B301/B501…504 |
| US-6 anulación/reenvío | 003/010…012/014/015; SC-003 | 035/042/043/045/046 | B101/201/203/301/401/403/601 |
| Fuentes 004/005/costos/cuotas | 002/005/010/012; SC-003 | 035/045/046; DD-3/6/7, INV-20 | B401…404; integración real en 004 F 7/F 8/F 9 y 005 aprobación |
| Exactitud/seguridad/performance | Todos NFR y SC | 013/029/043/045/047 | B103/203/303/503/601…604 |
| Contrato 0.2.0: pendiente de apertura acreedora, etiquetas de proyecto, id del cobro en I-3 (revisión UI 2026-12-28) | 002/006/008/013; SC-003 | 046; DD-5, INV-7/18 | B101/B102 (R17), B201/B202 (S23/S24), B401/B402 (P12) |

005 deberá probar aprobación+alternativas+deuda+plan+auditorías y anulación con
retiro de plan, fallos por escritura, replay con plan cambiado, revisiones/carreras
y COMMIT incierto con proveedores reales. 004 prueba ongoing/adjustments/OpeningState,
el COMMIT incierto del alta en curso (P11a con su ruta real) y receipts con medios mixtos
en F 7, cobertura de cuotas derivada en F 8 y costo/margen combinado en F 9. 010 prueba
cheque mixto, rechazo neto 0 con cobro vigente, dependencias y 008 liberación real. 009
prueba pagos esperados con aplicaciones de saldo. Ninguna marca de este archivo cierra
esos checkpoints ajenos ni aprueba sus specs.
