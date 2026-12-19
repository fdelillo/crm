# Research: Cuentas corrientes (backend)

**Fecha**: 2026-12-19 · **Estado**: Proposed. Decisiones de producto registradas:
P-1 B, P-2…P-9 A e I-1 A. Correcciones de las revisiones de diseño 1 y 2 aplicadas. El
diseño completo sigue pendiente de revisión/aprobación. [Plan](plan.md),
[modelo](data-model.md) y [contrato](contracts/openapi.yaml) forman un conjunto;
registrar las decisiones no autoriza código ni acepta los ADR.

## R-1 Libro, saldo y mutex → P-1, ADR-031/035/045

| Alternativa | Evaluación |
|---|---|
| **Libro por rol/moneda, saldo derivado y mutex party_role** | Preserva identidad estable de 003 y evita sumar empleado/socio o ARS/USD; rol ya serializa retiro vs movimiento. Project lock protege sus propios snapshots. |
| Saldo cacheado en Party/Project | Añade autoridad paralela/invalidación; no justificado por volumen y contrario al límite ADR-035. |
| LedgerBook global por empresa | Es consistente, pero serializa roles independientes e introduce lock nuevo; rol existente basta para este agregado. |
| Una fila de balance mutable por moneda | Lectura barata; más invariant/caché y pérdida de prefijos/historia si se usa como autoridad. No recomendada. |

Evidencia: party/roles.go NonZeroBalances se llama tras LockPartyRole, archivo no
bloquea por saldo; project.Finance.SnapshotInTx bajo LockProject no toma roles.
`party/store/roles.sql` toma `party_roles` FOR NO KEY UPDATE y su comentario ya
anticipa que es el lock del libro de 007; `00011_parties.sql` otorga UPDATE por
columna sobre `party_roles` al rol de empresa, condición que PostgreSQL exige para
cualquier row lock. Todo escritor/void de un proyecto toma su lock; sin ello, READ
COMMITTED con varias queries no es snapshot consistente. Reusar mutex de rol no
autoriza tomarlo después de Project. Q1–Q8/B103/B401/B601 prueban ambas direcciones y
ausencia de write skew.

Lectores del libro: se mantienen en FOR NO KEY UPDATE. FOR SHARE dejaría a dos lectores
del mismo rol en paralelo, pero DD-40 de 001 (extendida por 003 y ADR-031) la prohíbe
sobre `parties`/`party_roles` y `internal/testsupport/queryrules/rowlocks_test.go` la
hace fallar. Si la medición muestra contención, el cambio va como delta a 003.

Signo único positivo=tercero debe; negativo=empresa debe; 0 «Saldado». APISignedMoney
canónico, etiqueta derivada. Apertura residual firmada sin caja/costo, una vigente
por libro customer/supplier; excluye migración ongoing y documentos previos
representados. P-1 B fue elegida frente a la apertura para los cuatro roles de A:
se acepta que empleados/socios partan de cero y que adelantos/aportes previos no
se migren mediante saldo inicial. Conserva lenguaje, consulta y corrección de A.
No prometer detectar doble carga externa: confirmación explícita es el límite.

Apertura employee/partner autorizado: 422 validation_failed, FieldErrors role=invalid_value,
sin efecto ni libro nuevo. El enum Role sigue admitiendo los cuatro roles para
consulta; no se vuelve desconocido un rol válido para esconder este rechazo. Se
reusan ErrorCode/FieldError de 001 (sin nuevo enum ni delta de 001 por esta decisión).

## R-2 Una acción, varios medios → P-2/P-8, ADR-042/043/045

| Alternativa | Evaluación |
|---|---|
| **OperationDraft único y PostInTx** | Caja 006 y CC 007 conservan autoridad/moneda propias; todos medios/audit/comando confirman juntos. |
| Dos operaciones o HTTP interno | Puede confirmar caja sin deuda o viceversa; descartado por Constitución IV. |
| Libro único universal | Cambia límites; usuario eligió 006 P-1 A libros separados/base común, no se reabre aquí. |
| Solo un medio | P-2 B reduce alcance mixto y obliga fraccionar una acción; no recomendada. |
| Cheque mínimo dentro 007 | Duplica 010 no diseñado; reservar extensión y rechazar íntegro hasta integración 010. |

1…20 cuentas regulares distintas, total de libro y original por medio; si monedas
difieren usuario indica settlement, si coinciden igualdad exacta sin exigir otro
campo en pantalla. Partes persistidas conservan ambos valores efectivos, nunca tasa.
Cuenta general sin proyecto no cubre cuotas ni reasigna automáticamente saldos.
Un proyecto por cobro mantiene contrato original; multiproyecto/devolución sería
alcance adicional P-2 C; una imputación equivocada se corrige anulando y volviendo a
cargar. Confirmar crédito se revalida bajo rol/Project; no se filtra saldo caja por
negative_balance al Operador.

Cobros mixtos y 004 (I-3): el contrato aprobado de 004 define `Receipt.received` como
un único Money. Un cobro de 007 puede llevar medios en ARS y USD, y sumar monedas está
prohibido. Se propone a 004 que `received` sea una lista de 1…20 Money en orden de
posición, sin datos de cuenta (el Operador ve esa ruta y no debe ver caja); `applied`
sigue en moneda del proyecto. Alternativas descartadas: mostrar solo el primer medio
(pierde dinero visible), un campo extra `additional_received` (dos formas para lo
mismo) o exponer las partes completas con cuenta (fuga de caja al Operador).

Recibo del cobro a cuenta (I-2): el Operador no puede ver el detalle privado de una
operación y no existía forma de llegar al id de un cobro sin proyecto. Se agrega
`source_id` obligatorio a cada fila del historial (con `kind` como enum cerrado), y
no un listado de cobros por cliente: el usuario ya está en el historial cuando quiere
reenviar un recibo, la misma referencia sirve para cada kind (incluida la apertura
acreedora que la selección explícita necesita) y no se agrega otra ruta paginada ni
otra superficie de permisos. Solo expone ids de documentos de un libro que el caller ya
puede leer.

## R-3 Comandos y COMMIT incierto → FR-010, ADR-042/045, N-2 de 006

TxRunner real no reintenta callback ni demuestra qué ocurrió ante error Commit.
project/attachment_upload.go enseña reconciliación bajo lock/request con contexto
independiente 5 s, sin asumir rollback. Se extiende a dinero: presencia de recibo con
actor/huella prueba commit; ausencia después de mutex raíz prueba rollback; sin
prueba 503 y conservar request/cuerpo. No contra-movimiento automático ni failed.

**N-2 (revisión 2 de 006).** El hallazgo: un dueño externo cuyo comando mueve caja no
puede probar rollback leyendo `operation_commands` sin esperar, porque la tx original
puede seguir en vuelo y el lector la vería «ausente». 006 resuelve su propio caso
esperando CashBook, pero ledger no puede bloquear `cash_books` (ADR-001: no se toca el
store ajeno) y 006 no publica un puerto de espera.

| Alternativa | Evaluación |
|---|---|
| **Esperar la fila `party_roles` del intento** | Elegida. El intento la tomó antes de cualquier escritura (también antes de CashBook) y la retiene hasta su fin; obtenerla prueba que la tx original terminó, caja incluida. Ya existe, ya es el mutex del libro, tiene el privilegio necesario y se toma por el puerto de party. Sin cambio en 006. |
| Pedir `AwaitCashBookInTx` a 006 | Funciona, pero agrega un puerto a 006 que solo serviría para esto, y la espera sería más amplia de lo necesario: toda la caja de la empresa en vez de un rol. Queda como alternativa si 007 llegara a tener comandos de caja sin rol. |
| Leer comandos sin esperar | Descartada: falso «ausente» y reenvío con otro request duplica el cobro. |
| Lock sobre la fila de `operations` | Descartada: `operations` tiene solo SELECT/INSERT, el rol de empresa no puede bloquearla, y la fila no existe si la tx original no llegó a insertarla. |

**Alta en curso (N-1 de la revisión 2 de 007).** Los ajustes, la aprobación y sus
anulaciones operan sobre un Project que ya existe y que su coordinador toma antes de
escribir: reconcilian con esa fila. El alta en curso no puede, porque crea el Project en la
tx que se quiere reconciliar. En READ COMMITTED, un `SELECT … FOR NO KEY UPDATE` solo
espera filas que su snapshot alcanza a ver; una fila insertada por una tx que no terminó no
se ve, la consulta devuelve cero filas enseguida y esa ausencia no prueba nada.

Orden verificado en `internal/project/service.go` (Create) y 004/DD-4: tenant_settings →
party → rol customer → contador → INSERT del Project → etapas/auditoría. La primera
escritura es `EnsureProjectCounter`, posterior al rol. El diseño de 004 §4.5 mantiene las
referencias antes del contador también para el alta en curso.

| Alternativa para el alta en curso | Evaluación |
|---|---|
| **Rol customer del `customer_id` del pedido** | Elegida. Existe antes, quitar el rol no borra la fila, se toma antes de toda escritura y serializa solo a ese cliente. Es la misma fila que ya usa el libro. |
| Project nuevo | Descartada: es el defecto señalado. |
| `project_counters` | Descartada: `EnsureProjectCounter` la inserta en esa misma tx cuando es el primer proyecto de la empresa, y vuelve el mismo defecto. |
| `tenant_settings` | Existe antes y se toma primero, pero la espera incluiría a toda la empresa. |
| Unicidad de `request_id` mediante otro INSERT | El segundo INSERT sí esperaría al primero, pero obliga a volver a ejecutar el alta o a insertar un marcador para preguntar por ella. |

El lock se pide con el puerto que no rechaza archivados: `RequireActiveCustomerInTx`
devuelve error si el cliente se archivó después del COMMIT y ocultaría un alta confirmada.
La regla queda como INV-20 y vale para cualquier comando que cree su propia fila raíz. Se
revisaron los demás comandos de 007: los propios esperan `party_roles`, que nace con el
tercero; PartyLedger se crea con el primer movimiento pero no es mutex; los comprobantes
esperan el CashBook de 006, que existe antes del primer movimiento (modelo 006 §4.1).

Un comando futuro con dos roles (endoso 010) toma todos sus roles en el mismo orden.
Delta a 006: solo una aclaración opcional de DD-3/requisito 6 («cada dueño espera la fila
superior que su intento retuvo y que existía antes de él»). Delta a 004 F 7: protocolo del
alta en curso.

Alternativas descartadas para el resto del protocolo: retry callback ante todo error
puede duplicar dinero; recibo con saldo/revisión caja filtra al Operador y cambia al
volver a leer; expirar solicitudes financieras permite duplicar reenvío antiguo; hash
JSON de mapa sin versión/normalización puede cambiar semántica histórica. Huella
incluye todos campos semánticos y presencia, sin body/tasa retenidos. Los puertos de
referencias deben dejar replay antes de rechazar archivo; RequireActiveCustomerInTx
actual rechaza demasiado pronto, por eso se propone nuevo lock+disponibilidad
explícito.

Para 004 request financiero se completa después de toda escritura/revisión root;
para 005 su QuoteCommand conserva contenido íntegro incluidas cuotas/referencia.
007 correlaciona origen+command, no finaliza aprobación con un recibo competidor.
Los puertos provisionales remotos son requisitos consumidores, no autoridad técnica
sobre 007; su revisión y aprobación conjunta siguen obligatorias.

## R-4 Compra, FIFO, saldo a favor, categorías y anulaciones → P-3/P-4/P-6, I-1 A, ADR-046

| Alternativa | Evaluación |
|---|---|
| **Aplicaciones inmutables con origen, destino y operación creadora vigentes** | Explica pendiente por compra, conserva pago a cuenta al void del destino y permite una acción explícita que aplica crédito sin reescribir historia. |
| Re-FIFO ante cada alta/void | Reasigna historia y decisiones sin acción del usuario; P-4 C no recomendada. |
| Solo saldo proveedor sin aplicación | No resuelve FR-006 ni compras proyectadas 009. |
| Vencimiento como antigüedad | Cambia criterio elegido «compra más antigua»; vencimiento se usa en consulta/proyección, no FIFO. |
| UPDATE aplicación al void | Borra explicación de qué se canceló; no necesario si vigencia se deriva. |

**Saldo a favor (I-1 A, decidido por el usuario el 2026-12-18).** Sin una acción
explícita, un anticipo, un pago a cuenta o un pago liberado por anular una compra
quedaban para siempre como crédito, mientras la compra siguiente seguía «pendiente»
para 009 aunque el saldo fuera cero. La acción «aplicar saldo a favor a compras» crea
solo aplicaciones, sin caja ni entradas, con las mismas guardas, lock, idempotencia y
anulación completa que un pago. Se consideraron: (B) aplicar el crédito solo al cargar
la compra (contradice P-4 A, que prohíbe reasignar sin acción); (C) mostrar pendientes
netos de crédito solo en 009 (pendiente por compra seguiría mal y la categoría
sugerida también). El usuario eligió A.

Generalización del modelo: la aplicación tiene origen (pago o apertura deudora) y
destino (compra o apertura acreedora), y la operación que la crea. La apertura
acreedora es una deuda y va primero en el orden automático como regla fija; la apertura
deudora es crédito y se consume primero. Con esto, crédito disponible − pendiente =
saldo del libro proveedor (INV-18), que la recomputación verifica. La regla «compra no
posterior al pago» queda solo para el pago automático: la selección explícita del pago
y la aplicación de saldo no restringen fechas. Alternativas de modelo descartadas: una
tabla separada de «aplicaciones de crédito» (dos lugares para la misma relación y
pendiente con doble suma); modelar la aplicación como pago y cobro ficticios de importe
cero o con caja (rompe signos e INV-5).

**Importe omitido en la sugerencia (N-2 de la revisión 2 de 007).** La consulta proponía
siempre el menor entre crédito y pendiente total. En explícito ese número no depende de lo
elegido: con crédito 100, dos compras de 50 y una sola elegida, devolvía 100 para un
destino de 50 y el comando lo rechazaba. Se define por modo: automático usa el menor de
ambos totales; explícito usa la suma de los destinos, y un `amount` enviado tiene que
coincidir con ella. Se descartó exigir `amount` en explícito: obligaría al cliente a sumar
un dato que ya está en `items`. Ignorar el que envíe escondería un error de pantalla.

Explícita puede dejar resto a cuenta; anticipos no se aplican solos a compra futura.
Al void compra no reasignar pago, y void pago no retirar costo de compra. Atajos
devengo+cancelación mismo total/operación, no pago FIFO de compras anteriores.

**Categoría sugerida (M-5).** Única compra activa→su categoría, cualquier otro
caso→supplier_payments por clave. La versión anterior hacía un preflight de categorías
candidatas y respondía 409 si el plan bajo rol necesitaba otra. Se simplifica: la
categoría explícita se conoce antes y se bloquea en su nivel; la sugerida se lee bajo el
rol **sin lock**. No se pierde garantía: una categoría de sistema no se archiva
(`internal/settings/categories.go`, ErrSystemCategory), así que el respaldo siempre
existe, y un archivo concurrente de la categoría de la compra equivale a un archivo
apenas posterior al pago, que no altera movimientos históricos (ADR-028). Desaparecen
el preflight, el 409 y el caso de prueba que lo cubría. La compra de contado usa la
categoría de la compra para su salida de caja (M-7), que ya se bloqueó al validarla.

## R-5 Costos al origen y empleados/socios → P-3/P-5, ADR-035/046

Compra/cargo/gasto directo 006 devengan costo en moneda original; pago no agrega
otro. 0…100 proyectos, cerrado permitido/archivado no, modo uniforme amount o
percentage, puntos base 1…10000 y mitad arriba. 101 centavos×50%+50% resulta 102:
rechazo íntegro; 51+50 por importes válido. Se descarta repartir residual oculto y
convertir a moneda proyecto al guardar; 004 margen convierte solo consulta con dos
importes de referencia transitorios, no tasa persistida.

Empleado cargo−/pago+, excedente adelanto; ReferencePay existente no es nómina.
Socio aporte−/retiro+, sin costo/utilidades. P-5 A queda elegida tal cual: los pagos
pueden generar adelantos y los retiros exceder lo aportado mediante operaciones
reales. Es compatible con P-1 B: empleado/socio parte de cero y no existe apertura
previa para migrar deuda/adelanto/aporte. No se simulan cargos o caja para importarla.
Se retira opening de PartnerTotals; aportado/retirado/neto por moneda derivan solo
de sus movimientos vigentes (neto=−balance para estos hechos), con mismo as_of.
Aplicaciones a cargos/liquidación/reparto utilidades son P-5 C
fuera de este MVP. Impedir excedentes eliminaría adelanto de historia existente.

SnapshotCost bajo Project reúne todas las imputaciones propias y totales completos
por moneda, no suma solo página; 004 compone 006/007. HasCommittedLinks no filtra void.
No se importa store ajeno ni se activa Finance 004 por tener solo costo implementado.

## R-6 Fuentes 004, aprobación 005 y dueño completo → P-6, ADR-035/045

Fuentes consultadas: 004 plan §4.5/4.7/DD-4/8/9/§7, tasks F 7–F 9, ADR-035, contrato
aprobado y `internal/project/http_financial.go`; 005 plan en origin/docs/005-quotes-design
§4.6/4.7/§7, research R-1/2/10 y modelo de aprobación. FinanceSnapshot real solo
Balance; ApplyQuoteApprovalInTx y RetireQuoteApprovalInTx no existen por estar
diseñados. Orden decidido: 006/007→004 F 7→F 8→aprobación 005.

ongoing+ajustes sin caja y fuente única rompen ciclo de entrega sin deuda ficticia.
P-4 aprobada de 004 exige base ongoing estrictamente positiva; cero corresponde
al monto derivado después de una bonificación, no a una apertura aceptable.

**Guarda de void ongoing (M-2).** El contrato de 004 habla de operaciones
«posteriores». Con fechas efectivas retroactivas (cobro cargado hoy con fecha anterior
al alta) «posterior» es ambiguo. Se define por existencia: cualquier otro efecto
vigente del proyecto bloquea, sin comparar fechas. Alternativas: comparar
effective_on (deja pasar un cobro retroactivo y la anulación borraría la deuda que ese
cobro cancela) o created_at (depende del orden de carga, no del negocio). Delta de
redacción a 004.

**Una puerta por dueño (M-3).** 004 ya registra `opening/void` y `adjustments/{id}/void`
con projects.manage + movements.void (`http_financial.go`); 005 tiene
`void-approval`. Si además `POST /operations/{id}/void` de 006 aceptara esas
operaciones, habría dos puertas con permisos distintos (la de 006 solo pide
movements.void) y dos caminos de guardas. Se elige que 006 responda 409 invalid_state
para dueños project/quote y que esos coordinadores no implementen VoidOwner. Delta a
006. Alternativa descartada: que 006 delegue y exija los permisos del coordinador
(duplica la lógica de autorización en el dispatch).

Void aprobación usa EXISTS(cobros vigentes) y ajustes vigentes, no balance/collected 0;
cobros o ajustes ya anulados no bloquean (I-6), mientras HasCommittedProjectLinks sí
los sigue contando para fijar cliente/moneda. Cheque rechazado compensa neto pero no
anula cobro original. Costos permanecen. RetireQuoteApprovalInTx debe retirar
plan/revisión en 004 con delta aprobado; 004 Restore necesita OpeningState, no deducir
apertura anulada de saldo 0. Void ongoing sin otros efectos archiva y no permite
restaurar; plan vigente debe retirarse por su dueño en esa tx (delta explícito), no
tocar tabla de cuotas desde 007.

Alternativas: libro mínimo en project viola autoridad; aprobar antes de libro y
sincronizar después confirma deuda incompleta; void con neto 0 ignora cobros vigentes;
owner ledger con bypass comercial permite dejar aprobación/plan vivos. Se propone
owner coordinador ledger/project/quote y mandato tipado para fuente, complementando
006 sin editar ADR-042–044. Los consumidores vuelven a aprobación antes de código.

## R-7 Privacidad y módulos futuros → P-8, FR-008/015

authz real: contacto de proveedor permite agenda al Operador, no finanzas; balances.view
habilita solo clientes/proyectos. CustomerLedgerSummary/CustomerCommandReceipt no
admiten propiedades de socio ni warnings/revisiones de caja. Detalle financiero/
comprobante son DTO/ruta Admin separadas. Ocultar UI, campos sensibles null en DTO
universal o selector según fondos serían fugas; se descartan. No permiso nuevo.

010 extenderá unión de medios y guardas manteniendo originales por parte, cliente/
proveedor y proyecto; rechazo hecho nuevo, depósito solo transferencia. Antes de 010
medio cheque se rechaza entero. 008 libera conciliación en tx al void, historia
preservada. 009 consume pendientes netos de todas las aplicaciones vigentes y crédito
disponible por un puerto (SupplierPayables) y debe diseñar sus agregados multirrol/
caja/monedas con consistencia propia; 007 no promete ese snapshot global. Adaptador
NeverInstalled válido solo si nunca hubo datos, no fallback ante falla.

## R-8 Evidencia y PDF → P-7/P-9, ADR-047

**Comprobantes (M-4).** La versión anterior proponía tabla, protocolo S3, barrido,
métricas y cuatro rutas propias de comprobantes, copiando lo que 006 ya diseña para
sus operaciones. Se recorta: 006 tiene un slot por operación con la misma semántica
(un vigente, historia, retiro antes de Delete, compensación solo con rollback probado,
reconciliación bajo CashBook, limpieza del Dispatcher). Se pide a 006 un delta para que
el slot acepte operaciones de dueño ledger, con permiso decidido por el dueño
(party_finances.manage para ledger). No se pierde ninguna garantía de P-7 A; se
pierde autonomía de entrega (fase 5 depende del delta). Alternativas: mantener el slot
propio (dos subsistemas iguales con dos runbooks) o mover el slot a un paquete común
nuevo (abstracción prematura, cambia la propiedad de 006 ya revisada).

ObjectStorage actual Put/Get/Delete no List/presign. Adjunto project compartido
expondría costo al Operador; por eso project/quote quedan fuera del slot de 006.

PDF autenticado efímero desde snapshot, después cerrar tx: menos estado que enlace
público/documento fiscal congelado. Compartir implica descarga y acción del dispositivo,
sin automatizar mensajes. Alternativas navegador/headless/servicio remoto evaluadas
en ADR-047: mayor variación/proceso/red para tabla financiera sin requisito público.
Límites P-9 (M-8): 10.000 filas se cuentan antes de renderizar y acotan memoria; 100
páginas y 15 MiB se miden después; se aplica el primero que se alcanza y con el layout
real dominan las páginas. Se conservan los tres porque así los eligió el usuario; la
prueba de 10.000 filas ya no exige que esa foto produzca un PDF.

Fuentes primarias verificadas 2026-12-18: [README gopdf](https://github.com/signintech/gopdf)
documenta embedding Unicode e imágenes; [licencia MIT](https://raw.githubusercontent.com/signintech/gopdf/master/LICENSE).
[go.mod](https://raw.githubusercontent.com/signintech/gopdf/master/go.mod) declara gofpdi
como dependencia; fijar versión/licencia transitiva antes de incorporar. Fuente
propuesta Noto Sans estática embebida, [licencia OFL 1.1](https://raw.githubusercontent.com/google/fonts/main/ofl/notosans/OFL.txt);
fijar archivo/hash/procedencia/avisos y probar compatibilidad de TTF antes del gate.
No se verificó un binario concreto ni performance; biblioteca no entrega layout
financiero por sí sola. Dinero se formatea con enteros/texto; float de geometría no
es dinero. No se instala nada ni se aprueba 005 ADR-040 al elegir candidato propio.

## R-9 Rango, fechas, performance y operación → P-9, ADR-029/043/045

Fechas de negocio local/registro UTC, mañana para comunes y hoy como máximo apertura;
la aplicación de saldo usa hoy del servidor. as_of usa vigencia actual, no bitemporal.
Prefijos y agregados seguros; no basta comprobar último saldo. Enteros
comprobados/math/big estándar, jamás SUM decimal como modelo monetario ni float. Error
previo de integridad falla completo, no recorte.

Targets propuestos p95 API≤500 ms/20.000 entradas, PDF≤3 s/1.000 filas; 20 warmups+200
muestras posición 190 y entorno publicado, 5 escritores para mutex. Límites de recursos
acotan PDF/listas/body, no se usa resultado histórico 004 como benchmark 007. SC-001/002
requieren planillas/usuario/frontend. Sin nueva caché antes de medir consultas/lotes.

Consistency usa entradas/aplicaciones/fuentes y AuditFacts crudos independientes de
Validity normal, bajo rol/Project por agregado, inicio/cada 24 h. No espejo de un
saldo materializado inexistente ni mismo cálculo para certificarse. 60 s/tenant,
300 s global, cursor justo y parcial−1/last_complete preservada; sin reparación.

## Evidencia local, discrepancias y deltas

| Fuente | Qué se preserva / delta propuesto |
|---|---|
| Constitution/CLAUDE/AGENTS y guías backend completas | SDD, firmas no cuerpos, docs ES, solo md/contrato YAML autorizado. |
| docs/vision/modelo/glosario y ADR-001/028/029/031/035/042–044 | Tres libros, roles estables, dinero exacto y fuente única. Owner completo es ampliación propuesta, no cambio silencioso de 006. |
| PR 119 stat y 004 plan/tasks | Estructura/documentación/matriz invariantes/fases TDD y gates por capacidad. No se copian estados cerrados de otras fases. |
| code project/party/settings/authz/audit/db, migraciones 00011, rowlocks_test | Evidencia concreta en plan §2/5; métodos nuevos rotulados como diseño. No afirmar FinanceSnapshot completo implementado. |
| diseño 006 corregido (`8491c04`), reporte de corrección 1 y revisión 2 | PostInTx/OperationDraft/protocolo de anulación con Apply/CashBook/batch mismos; no segunda operación ni alterar 006/ADR-042–044. |
| diseño 005 remoto PR 151 | Puertos provisionales, política void ya decidida, request root incluye cuotas; revisión 004/005 posterior requerida. |
| 008/009/010 borradores | Sin auto dinero por importación, reportes separados, cheques después 007; gates propios. |

Hallazgos: doc visión/README tiene estados/orden sugerido histórico; no acredita
finanzas 004 ni cambia decisión 005 P-1 B. Documents y Redocly config registran 001–004;
crear YAML 007 no lo integra al runtime. No hay licencia de proyecto confirmada para
agregar info.license al contrato: conservar warning informativo como 006, no inventar.

Deltas específicos están en plan §10: 006 catálogo owners/kinds con
supplier_credit_application, 409 para project/quote en su void, slot de comprobantes
por dueño y aclaración opcional de N-2; 003 RoleBalances/error/referencia replay; 004
Snapshot/OpeningState/root command/retire plan, reconciliación del alta en curso con el
rol customer, `received` como lista y redacción de la guarda de void ongoing; 005
adaptador de aprobación/void/huella/gates; 009 pagos esperados. No se editan esos diseños
ni ADR Accepted en esta corrida; se reportan para revisión/aprobación por sus
arquitectos.

Otro delta explícito de 003: DD-16 anticipaba ErrorCode role_has_balance con saldos.
Se recomienda 409 invalid_state existente y mensaje seguro, evitando nuevo enum y
exposición de saldos privados en ese error. Requiere aprobación del cambio técnico
de 003/001, no se aplica silenciosamente por escribir 007.

## Verificaciones documentales

El arquitecto trabaja sin herramienta de shell: en ninguna ronda corrió los checks él
mismo. La columna de la ronda 1 registra lo que informó la orquestación sobre `fb34d3b`;
la ronda 2 (2026-12-19) queda pendiente. Sin instalar paquetes, sin git de escritura ni
cambios de código/config/tests/node_modules.

| Check | Ronda 1 | Ronda 2 |
|---|---|---|
| GOCACHE=/private/tmp/crm-007-go-cache make lint | Pasó según la orquestación. | Exit 0, corrido por la orquestación el 2026-12-19. |
| web/node_modules/.bin/redocly lint specs/007-cuentas-corrientes/contracts/openapi.yaml --config web/redocly.yaml --extends recommended | Pasó según la orquestación; la revisión 2 informa un único warning info-license. | Contrato válido, único warning info-license (2026-12-19). |
| git diff --check | Pasó según la orquestación. | Exit 0 (2026-12-19). |

Estos checks no prueban runtime 007/SC ni nuevas rutas/provider: todavía no existen.
make check se exige en implementación, no se presenta como corrido por esta entrega.

## Mantenimiento

Cambio de decisión actualiza P/DD/ADR/modelo/contrato/tasks juntos; si ADR Accepted,
nuevo ADR en vez de editar por conveniencia. Fuente externa se revalida/pinnea al
incorporar dependencia/font. Checks/reporte registran resultados reales y límites;
las respuestas de producto no aprueban por consecuencia el diseño completo ni los
deltas de sus consumidores. Los reportes de cada ronda son
claude-007-diseno-correcciones-1.md y claude-007-diseno-correcciones-2.md.
