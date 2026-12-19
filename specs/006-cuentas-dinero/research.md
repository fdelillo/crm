# Research: Cuentas de dinero (backend)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · **Fecha**: 2026-12-18 · **Actualizado**: 2026-12-19
**Estado**: Proposed, pendiente de revisión y aprobación del diseño. P-1…P-6 A son
decisiones registradas en la sesión 2026-12-18 de spec.md. Conserva íntegra sesión
2026-09-27. Se parte del borrador previo de spec/plan, sin reiniciar el diseño ni implementar software.

Criterios: respetar dinero inmutable, tres libros separados, atomicidad y aislamiento;
primer slice usable; no convertir el núcleo financiero en plataforma genérica. Fuentes
locales abiertas y snapshots read-only de refs locales. No librerías nuevas ni evaluación
de versiones. La corrección de concurrencia consulta documentación primaria de PostgreSQL 18
para verificar privilegios y snapshots, sin atribuir como propio el experimento de la revisión. Objetivos de latencia/volumen son propuestos, no resultados.

## R-1 Frontera 006/007 → P-1, DD-1/12, ADR-035/042

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **A elegida: caja autónoma + identidad común mínima** | Una acción caja+CC y una anulación, sin imponer tablas de CC | Pequeño módulo operation compartido; 007 debe revisar su participación antes de implementarla |
| B: esperar entrega conjunta 006/007 | Menos supuestos de frontera al entregar | Posterga caja usable y agranda coordinación/revisión |
| C: libro único financiero | Unifica vigencia/infraestructura | Cambia límites y autoridad ADR-035; requiere decisión explícita y diseño conjunto, no se asume |
| Dos operaciones coordinadas por mensajes | Desacopla ejecución | Descartada: se confirma una pata sin otra, contradice Constitución IV |

El usuario eligió 005 P-1 B el 2026-12-17: diseñar/aprobar primero 006/007 y volver luego a 005.
En 006, el usuario eligió P-1…P-6 A el 2026-12-18. El diseño sigue pendiente de revisión y
aprobación; diseña solo 006 y deja requisitos de 007, sin aprobar sus puertos/DDL. Cabecera/comandos/tombstone no son libro universal ni segunda fuente
de deuda. CashMovement pertenece 006; futuro LedgerEntry pertenece 007; mismo operation_id
y db.Tx. El dueño completo anula, nunca un hook después de confirmar ni una pata aislada.

006 publica además el catálogo cerrado de dueños, tipos y clasificaciones acordado con el
diseño de 007 (DD-12). Publicar no habilita: el CHECK de 006 solo acepta cash. La evaluación
completa está en «Deltas de integración de 007».

## R-2 Inmutabilidad y confirmación incierta → DD-3/8, ADR-042

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Tombstone append-only único + recibo por request/actor/huella** | Un estado de vigencia para todos los efectos; reenvío reproducible | Toda lectura debe respetar tombstone, comando se retiene sin expirar |
| Actualizar is_voided en cada movimiento | Consulta más local | Requiere coordinar varias marcas y grants UPDATE; riesgo parcialidad, se descarta |
| Operación inversa automática como anulación | Saldo neto puede coincidir | No expresa exclusión histórica/reportes ni guarda comercial; no cumple anular original |
| Reejecutar ante todo error de commit | Parece recuperar rápido | Puede duplicar dinero confirmado; descartado |

Código db.TxRunner ejecuta callback una vez y no clasifica inequívocamente commit vs
rollback. Patrón real project/attachment_upload.go: reconciliar con ctx independiente 5 s,
lock estable y request antes de elegir respuesta/limpieza. Se extiende a comandos monetarios,
sin cuerpo entero retenido, sin retry interno de negocio y sin devolver fracaso terminal
si no se comprobó. Un error técnico no crea operation.failed. Reenvío mantiene status y
recibo del comando, GET obtiene actualidad; Operador no recupera saldo de caja en recibo.

Race de replay: una solicitud pudo confirmar mientras la segunda espera referencias.
Las referencias nuevas deben bloquear/devolver estado, validar actividad solo tras lookup
final. Si un proveedor actual rechaza temprano, reconciliar request antes de reportar ese
rechazo. No usar RequireActiveCustomerInTx como si siempre permitiera este protocolo: hoy
rechaza antes de replay; cualquier nuevo puerto se define expresamente en su implementación.

## R-3 Consistencia derivada y locks → DD-2/4/7, ADR-043

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **CashBook por empresa y saldo calculado** | Fotos panel/archivo/transfer/void coherentes con runner real; escritores NO KEY UPDATE y lectores SHARE compatibles | Serializa escritores de cuentas independientes y publicaciones de comprobantes; medir contención, sin IO bajo lock |
| Locks solo cuenta | Más paralelo | Necesita protocolo adicional para panel y total por moneda |
| Saldo cacheado/materializado | Lectura barata | Más invariantes e invalidaciones, sin evidencia que lo exija |
| SERIALIZABLE global y callback retry | Consistencia declarativa | Afecta 001–004 y recuperaciones; no se cambia política global por 006 |

004 DD-4 ya exige Project lock para lecturas/escritores financieros y costos. Se preserva
settings → party → role → projects UUID → subrecursos propios bloqueables → CashBook.
No lock de operations ni de cuentas: el primero carece de UPDATE y el segundo es
redundante bajo CashBook. No se conserva revisión del libro; lock_anchor true con CHECK
y grant UPDATE limitado habilita el lock sin una escritura/revisión por comando.
El lector de costo bajo Project no toma CashBook, el panel bajo CashBook no toma Project:
sin inversión. NO KEY UPDATE respeta destinos FK y barrido vigente. Preparar referencias
inmutables de void antes de bloquear evita descubrir locks superiores al final.

Se validan todos los prefijos de cuenta y total actual por moneda, no solo saldo final.
Intermedios enteros comprobados, respuestas seguras hasta MAX_SAFE (ADR-029). Un subtotal
histórico de un conjunto de cuentas puede exceder rango sin que cada cuenta/default actual
sea inválido; opción elegida es 422 en as_of de consulta íntegra, sin recorte ni declarar
corrupción. Alternativa de limitar todos los subconjuntos/fechas en cada comando impone un
límite de negocio mucho más fuerte y cálculo costoso sin necesidad de caja cotidiana.
Caso Red M11: A +M día 1/−M día 3 y B +M retroactivo día 2; actual M, cada cuenta válida, histórico 2 M
rechaza 422. M12 prueba void equivalente y filtros archivo. Totales del panel usan todas las
cuentas filtradas, nunca solo la página; as_of usa vigencia actual, no bitemporalidad.

## R-4 Apertura, archivo y tipos especiales → P-2, DD-5

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **A elegida: Inicial firmado en hecho inmutable, cero sin movimiento** | Banco sobregirado migrable y saldo siempre derivado | Fecha mínima/apertura vigente y corrección por void, no importe editable |
| Inicial solo positivo | Valida fácil | No representa descubierto previo; P-2 B |
| Toda apertura como ingreso/gasto posterior | Menos subtipo | Clasifica mal apertura y agrega paso; P-2 C |
| Permitir moneda después de anular historia | Flexible | Reinterpreta hechos históricos; descartado |

Alta manual a cero guarda fecha original en cuenta y request, sin dinero artificial.
M-5 A (2026-12-18): la Caja efectivo sembrada guarda opening_date null, sin piso
hasta una apertura explícita vigente y permite retroactivos anteriores a alta/migración.
Ninguna acción cambia opening_date ni system_key después del alta, por lo que un CHECK de
fila exige que opening_date sea null en default_cash y solo en ella (data-model §4.2).
Anular esa apertura la deja sin piso, conservando hechos históricos. Apertura
explícita posterior guarda CashOpening incluso si cero; su historia fija identidad. Moneda/
tipo fijos con historia, aun anulada; nombre sí corregible. Archivo solo saldo cero bajo
mismo mutex, restauración explícita; no borrar. Void puede restaurar cuenta que recobra
saldo, íntegramente; si nombre ocupado 409 hasta corregirlo. No se impone antigüedad/cierre.

010 conserva dos tipos especiales: cartera por moneda, propios pendientes por banco. 006
los reserva y rechaza creación/post manual; 010 crea al usar cheques. No sembrar carteras en
006, no introducir FK bancaria incompleta sin diseño 010. Rechazo de cheque es hecho nuevo.

## R-5 Costos originales y porcentajes → P-3, DD-6, ADR-035

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **A elegida: 0…100 proyectos, importes o porcentajes uniformes, moneda original** | Cumple uno/varios proyectos y costo multimoneda de 004 | Redondeo independiente puede dar cero/exceso y requiere corregir input |
| Solo importes y moneda igual al proyecto | Menos cálculos | Quita porcentajes y caso de costos por moneda diferente, P-3 B |
| Solo un proyecto | Menos cardinalidad | Cambia FR-004 y casos de 004, P-3 C |
| Repartir residual automáticamente | Siempre cierra centavos | El usuario no informó esa distribución; se descarta para mantener importes auditables |
| Crear costo al pagar | Coincide con caja | Doble cuenta compra/cargo y pago, contradice modelo dominio |

Puntos base enteros 1…10000; mitad hacia arriba por fila, suma materializada ≤ gasto; 101 centavos
× 50 % × dos proyectos → 51+51, rechazo íntegro 422; 51+50 por importes válido. Sin float/tasa/conversión
al guardar. Proyecto cerrado permitido, archivado no para hecho nuevo; moneda diferente
permitida. Tercero opcional solo referencia de contacto, sin cliente obligatorio ni deuda.

La firma real es project.CommercialLinks.CheckIdentityChangeInTx y devuelve
IdentityChangeState.HasCommittedLinks (internal/project/links.go:12–38), que cubre costo
histórico aun anulado. 006
instala proveedor compuesto de vínculos desde fase 2 sin activar FinanceSnapshot/Costs de 004.
El snapshot futuro para 004 suma todas las imputaciones vigentes por moneda y pagina items,
con error íntegro del proveedor; 004 fase 9 combinará fuentes 006/007. El aporte original de 006 por moneda
se comprueba antes de confirmar bajo Project lock. Eso no garantiza el agregado
conjunto de 006/007; antes de activar 004 fase 9 debe acordarse su validación en cada
escritor con puertos propios y Project locks (plan DD-4), incluido el caso donde
ambos aportes caben por separado pero juntos exceden MAX_SAFE. Rechazar la segunda
escritura 422 evita fabricar un agregado previo inválido que 004 B901 trata como 500.
El caso conjunto sigue pendiente de aprobación/implementación en 004/007, que aquí
no se editan. Pago no genera otra imputación.

## R-6 Fechas y filtros → P-4, DD-7

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **A elegida: Día local, hasta mañana; saldo actual todo registrado; acumulado toda cuenta** | Coincide con dinero registrado y no convierte filtros en otro saldo | Fecha futura corta ya cuenta, anulación cambia histórico consultado hoy |
| Excluir futuros del saldo actual | Interpreta «hoy» literalmente | Necesita dinero de mañana separado; P-4 B |
| Prohibir futuro y acumular solo filas filtradas | Consulta barata | Cambia caso borde original, acumulado deja de ser saldo real; P-4 C |

LocationInTx existe en tenant y se usa en 004. created_at UTC distingue registro de fecha
operativa. Historial tiene orden total fecha/created_at/id y acumulado ascendente aunque
responda descendente. Filtros/offset no garantizan snapshot entre páginas; cada respuesta
sí coherente. Consulta as_of limita fecha con tombstone actual; no promete auditoría de
qué se sabía en el pasado. 008 importará fechas, no creará dinero por subir un archivo.

## R-7 Comprobantes y S3 → P-5, DD-9, ADR-011/036/037/042

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **A elegida: Adjunto privado posterior y request separado, mismo flujo de pantalla futuro** | Dinero confirma atómico, upload puede recuperarse sin repetirlo | UI debe comunicar comprobante pendiente tras fallo de objeto |
| Solo foto | Menos MIME | Excluye PDF, P-5 B |
| Multipart con dinero/archivo en un paso | Una confirmación visual | Requiere revisar publicación/compensación antes de implementar, P-5 C |
| Reutilizar tabla de adjuntos de proyecto | Menos tabla | Ambos roles leen esos archivos; filtraría comprobante financiero, descartado |

Puerto ObjectStorage real solo Put/Get/Delete; no List ni presign. Se reutiliza almacén
privado, key distinta por intento y metadata propia de cash, para operaciones de dueño cash o
ledger. Sin conexión DB durante
Put/Get/Delete. Privacidad por auth/tenant antes de ETag 304. JPEG/PNG/PDF hasta 15 MiB y
límites de imágenes 12000/lado 40 M píxeles decididos en P-5 A, sin prometer escaneo antivirus ni OCR.
Retiro lógico/audit antes de Delete, unknown conserva blob y nunca compensa dinero. Un slot
vigente; anulación conserva evidencia. Tarea periódica del Dispatcher y CompanyDirectory
existentes reintentan retirados conocidos por empresa, presupuesto y resultado parcial
explícitos. Huérfanos sin fila requieren inventario restringido fuera del puerto actual.

## R-8 Arqueo y categorías → P-6, DD-10, ADR-028/044

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **A elegida: Historia 6 P3 última funcionalidad, regular activa, dos claves** | Cumple alcance de cuenta cualquiera y tipo fijo de categorías | Una clave nueva adicional y test de backfill/sembrado |
| Solo efectivo contado ≥ 0 | Flujo más simple | Reduce Historia 6, P-6 B |
| Postergar arqueo | Entrega menor | Se declara fuera y cambia fases/FR, P-6 C |
| Una categoría expense para todo | Solo una key | Contradice categoría de entrada para sobrante, descartada |

Se conserva clave cash_count_adjustment expense de ADR-028 y se agrega cash_count_surplus
income; ambas nombre inicial «Ajuste de arqueo», no se modifica ADR Accepted. Colisión de
nombre no identifica ni renombra categoría usuario. Preview no reserva; activity_revision
por cuenta evita confirmar foto obsoleta. Confirmar recalcula, diferencia 0 guarda constancia
sin fila monetaria, positivo/negativo mueve diferencia; no costo/CC. Arqueo solo hoy local,
anulación sin límite temporal. I-3 (aprobada 2026-12-18) fija esperado = saldo as_of
hoy local con vigencia actual, excluye mañana aunque el panel la incluya. Preview
solo recibe contado y devuelve effective_on; confirmar lo usa como control contra
medianoche además de activity_revision. Bases contadas/esperadas siguen inmutables.

## R-9 Caja efectivo y registro → DD-5/10, ADR-044

002 Historia 5 está retirada y delega explícitamente 006, sin configuración de monedas. Código
Seeder recibe template/tenant/tx, no BaseCurrency; settings.TemplateSeeder hace cuatro
escrituras, sin cuentas. Se amplía industrytemplate.Seeder con SeedInput (TenantID,
Template, BaseCurrency): Register ya dispone de la moneda validada. No lleva zona horaria
ni Clock: la caja sembrada no tiene fecha de apertura y created_at lo pone la base.
App construye settings.Seeder y cash.Seeder, los compone y luego crea tenant.Service.
Así no depende del servicio que recibe ese mismo seeder ni necesita setters tardíos.
Misma tx del registro. No suponer ARS ni importar
cash desde settings/tenant. Backfill propio de 006 crea CashBook/default_cash en todas las
empresas existentes, moneda base actual, cero sin operación ni piso de fecha hasta
apertura explícita vigente (M-5 A). Clave, no nombre, impide
recreación/duplicado y preserva renombres/archivo; cambiar base currency no convierte caja.

Alternativas: crear en settings invade módulo financiero; crear al primer uso deja empresas
sin cuenta y carreras; repetir plantilla destruye configuración. Se descartan. Se sigue
procedimiento ADR-028 con FORCE restaurado en la misma tx y grants/reprovision existentes.

## R-10 Permisos y exposición → DD-9/11, FR-008/013, ADR-013/035

Código authz confirma 16 permisos: Admin todos; Operador customer_receipts.create/balances.view,
pero no money_accounts.manage/party_finances.manage/financial_operations.manage/movements.void/
project_costs.view.
Sin permiso nuevo ni if role disperso. GET opciones solo id/name/tipo regular/moneda,
activa, paginación; no saldo/revisión/actividad/sistema/cheques ni filtro de fondos. Registrar
cobro lo decide 007, no este selector. balances.view no habilita caja; costs 004 requiere su
permiso. Comprobantes financieros no se mezclan con adjuntos operativos compartidos.

RequirePermission recibe hoy un solo permiso. Las rutas de comprobantes necesitan aceptar uno
de dos antes de buscar la operación, así que authz suma la variante RequireAnyPermission, sin
tocar la matriz. El permiso exacto lo exige después el servicio según el dueño.

Alternativas descartadas: ocultar saldo en UI conserva fuga JSON; DTO de cuenta con campos
null filtra esquema y facilita regresión; selector filtrado por fondos revela saldo por
inferencia. No se relaja autorización para recuperar replay o bytes 304.

## R-11 Contrato y fases → DD-11, ADR-014

OpenAPI 3.1 canónico, 41 schemas/21 operaciones/17 paths, Money/Currency/Problem/cookie/respuestas
reusadas de 001, SignedMoney local. No generar frontend ni editar configuración/loader en
este turno. En implementación primer slice registra 21 rutas y 006 en Documents/manifest;
rutas futuras 409 tras permiso/pertenencia, jamás 200 vacío, luego activan su fase. Última
fase no deja ninguna función propia pendiente. Cada tipo llega corregible: apertura 1,
directos+costos 2, transferencia 3, arqueo 6; fase 4 consolida participantes y robustez, no
pospone void requerido para cerrar fases previas. Una fase por invocación mantiene checkpoints
independientes y evita que B203 exija código futuro o tombstone manual.

OperationDraft propuesto es handle opaco ligado a la misma db.Tx/tenant/actor/owner de
CreateInTx, no un UUID arbitrario; PostInTx solo agrega patas de operación nueva del llamador.
Reuso en otra tx se rechaza y no se permite agregar efectos después de confirmar. Alternativa
solo UUID+convención no demuestra ese requisito en tests; se descarta como contrato débil.
Este handle es mínimo contrato, no framework de transacciones ni callback persistido.

## R-12 Lecturas de dominios ajenos por lote → DD-2, plan §7.1

Autoridad de vigencia es operation; cash/store no hace JOIN con sus tombstones ni consulta
categories/users. Operations.ValidityInTx entrega estado en lotes de hasta 1.000 ids distintos;
ReferencesInTx trae cabecera/tombstone de página. CategoriesInTx/AuthorsInTx nuevos resuelven
etiquetas/autoría histórica por lote sin locks; nunca LockCategories después de CashBook.
Bajo mutex de caja o Project de costos, cash Service compone y agrega sus propios hechos.
Fallo de lote aborta respuesta completa. Consistency usa otro puerto AuditFactsInTx con
hechos crudos del módulo operation y recomputa independientemente de su booleano normal.

Alternativas descartadas: JOIN cash/store con tablas ajenas viola ADR-001; GetInTx por fila
convierte 20.000 operaciones en 20.000 queries; tomar categoría/autores después del mutex
invierte locks. Se acepta que un renombre concurrente produzca etiqueta de antes/después,
no un importe inconsistente: la foto fuerte prometida es de dinero y las referencias
conservan ids. Tests B101/B203/B701 instrumentan lotes acotados, sin N+1 ni locks superiores.

## R-13 Consistencia operable y performance → plan §7.1/12/13

Una tarea al arrancar/cada 24 h con CompanyDirectory y rol de cada empresa compara cálculo
canónico con recomputación independiente en una foto REPEATABLE READ READ ONLY sin row locks.
Nuevo puerto db.TenantReadSnapshots configura BEGIN antes de setRole y su primer SELECT;
no cambia InTenantTx ni configura aislamiento tarde en su callback. Conserva rol/SET LOCAL
y callback a lo sumo una vez. Se acepta retener versiones MVCC hasta su deadline frente
a bloquear comandos con CashBook durante todo el control. 20.000 movimientos por tenant,
60 s por tenant y 300 s por corrida son objetivos propuestos. Corrida parcial informa
gauge −1 y last_complete no avanza; cursor justo;
no datos globales por rol worker ni reparación automática. Alternativa comparar suma contra
saldo cacheado no aplica porque no existe caché; reutilizar mismo cálculo para certificarse
no es comprobación independiente. Anomalía es alerta y evaluación autorizada, no UPDATE de saldo.

PostgreSQL rechaza toda cláusula de lock de fila en una tx READ ONLY. Para que el panel y el
control usen el mismo cálculo, tomar CashBook y calcular son dos pasos distintos (N-1):

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Elegida: BalancesInTx calcula sin locks y quien llama coordina la tx** | Un solo cálculo para panel, escritores y control | Quien llama puede olvidar el lock; lo cubren la tabla de plan §7.1, A12 y B701 |
| Foto sin READ ONLY | Deja el lock dentro del lector | Pierde la garantía de que el control no escribe y retiene el mutex hasta 60 s |
| Dos cálculos, uno con lock y otro sin él | No separa responsabilidades | El control certificaría un código que el panel no usa |

Targets propuestos p95 ≤ 500 ms, 20 warmups + 200 muestras/p95 posición 190; cinco escritores concurrentes
para evaluar mutex. No se midió código inexistente. SC-001 < 20 s requiere frontend/usuario, no se
cierra con tiempo de API. M-3 conserva validación de todos los prefijos y total actual
por moneda. El recálculo completo de hechos/vigencia bajo CashBook será el primer
tramo a investigar si B703 supera 500 ms; optimizar lotes/índices y tx breve sin recortar
garantías ni introducir caché antes de medir.

## Evidencia local y discrepancias

| Archivo abierto | Hecho observado / consecuencia |
|---|---|
| AGENTS.md, CLAUDE.md, constitución 1.1.0 | Docs ES, Go/PG/REST, dinero entero, ambos importes, sin tasa, atomicidad/inmutabilidad |
| go.mod, Makefile, README.md | Go 1.27/toolchain 1.27.5, chi 5.3.2/pgx 5.11.0/goose 3.28.0, sqlc; make check real y PostgreSQL 18 |
| docs/vision.md, modelo-dominio.md, glosario.md | Tres libros, costo al origen y no pago; orden sugerido histórico no reemplaza decisión posterior 005 P-1 B |
| ADR 028/029/035; índice ADR | Claves de sistema con backfill y tipo fijo; Money/MAX_SAFE; 007 autoridad financiera, números 038–041 reservados por PR 151 |
| specs 002/spec.md Historia 5 y FR 004 | Caja efectivo delegada 006, ARS/USD siempre disponibles, arqueo agrega configuración por su migración |
| internal/settings/seeder.go/categories.go/text.go/references.go | Seeder sin caja; 5 keys, tipo fijo y lower(name) por índice de migración; hay StageReference InTx, no CategoryReference financiero |
| db/migrations/00010_company_configuration.sql | CHECK system_key/tipo; RLS FORCE, FK compuestas y UPDATE por columna; backfill restituye FORCE |
| internal/tenant/service.go/location.go/company_directory.go, industrytemplate/catalog.go | Registro llama Seeder en tx; moneda no viene en firma Seed; timezone e inventario por rol ya disponibles |
| internal/project/project.go/links.go/update.go/http_financial.go | FinanceSnapshot solo Balance, unavailable explícitos, guardas históricas y capacidades; rutas financieras registradas 409, incluidas las de anular alta en curso y ajustes |
| internal/party/references.go y authz/authz.go | Locks party → role, RequireActiveCustomer rechaza actividad antes; 16 permisos actuales, Operador sin caja/finanzas de terceros/costo/void; RequirePermission acepta uno solo |
| internal/testsupport/queryrules/rowlocks_test.go | Restringe locks de configuración, parties, projects, users y tenants; cash_books no figura, FOR SHARE es admisible |
| internal/platform/db/db.go | Callback máximo una vez, db.Tx no expone Commit, default isolation y sin prueba fiable del resultado de COMMIT |
| platform/audit/audit.go, outbox/dispatcher.go, objectstore/s3.go | Auditoría InTx, PeriodicTask existente, ObjectStorage solo Put/Get/Delete |
| project/attachment_upload.go y plan 004 DD-11 | Reconciliación 5 s independiente y conservación ante incertidumbre; patrón reutilizado |
| internal/testsupport/contract/contract.go, app/route_contract_test.go | Documents 001–004 y paridad de rutas; lint actual no incorpora 006 por arte de escribir YAML |
| specs 004 plan/tasks/research/data-model/contrato; ref 985a92c de PR #119 | Estructura, DD/INV/fases TDD, dependencias libro 006/007 → 004 fase 7 → F8 → 005; F9 costos/margen |
| specs 007/008/009/010/spec.md | Dos importes y cobro atómico; conciliación pendiente al anular; excluir transferencias/void en flujo; cuentas especiales y rechazo diferente de anulación |
| snapshot origin/docs/005-quotes-design plan/spec/research/model/tasks | P-1 B decidida; ApprovalLedger provisional, no contrato aprobado; anular aprobación exige guardas de 007/delta 004 |

No se editan ADR Accepted ni se declara obsoleta la autoridad de 007. Discrepancia explícita
del pedido sobre guardar tipo de cambio: Constitución IV/ADR 029 lo prohíben; diseño conserva
ambos importes informados y solo ayuda visual transitoria, sin pregunta para exceptuarlo.
README/visión aún describen núcleo 004/F6 con sus pendientes propios: no se altera estado de
implementación para hacer parecer que las finanzas están listas.

## Requisitos para el diseño de 007

1. Revisar P-1 A/ADR 042 y diseñar su libro con PartyLedger por tercero/rol/moneda, fuente
   base única de proyecto, ajustes/aperturas/receipts, aplicaciones FIFO y guardas propias.
   006 no fija DDL ni confirma puertos del consumidor 005.
2. Cobro/pago crean una sola operación con dueño completo, PostInTx usa OperationDraft y
   misma tx, ambos importes originales; ningún saldo de caja/costo en recibo Operador.
3. Locks settings → party → role → projects UUID → subrecursos propios bloqueables →
   CashBook y snapshot bajo Project; operations no se bloquea y no hay locks redundantes de cuentas,
   guardas RoleBalances/identidad histórica incluso anulada. Fallo instalado 503, no cero.
4. Anular entera por dueño conserva fuente/cobros/ajustes/planes/cheques y conciliación 008.
   Llama PrepareVoidInTx antes de locks, ValidateVoidInTx tras los locks superiores
   para obtener CashVoidPlan opaco bajo CashBook, MarkVoidedInTx para VoidToken del
   tombstone y ApplyVoidInTx para restauración/revisiones/audit de cash. Todo en la misma
   tx; nunca escribir money_accounts ni auditoría de cash desde ledger. Plan/token están
   ligados a tx/tenant/actor/operación; replay/no-op no repite efectos. El diseño corregido
   de 007 ya adopta este protocolo, también para operaciones sin caja con referencias vacías. La
   guarda de aprobación 005 se basa en existencia de cobros vigentes, no neto tras rechazo.
   Rechazo 010 es nueva compensación y no libera historia ni aprobación por neto 0.
5. Fuente ongoing y ajustes de 004 no mueven caja; costo solo compra/cargo/gasto original,
   no pago. 004 fase 9 combina fuentes originales por moneda sin doble contar y calcula margen
   con referencia de consulta transitoria. Antes de activar la vista, ambos escritores
   deben validar el total conjunto con Project locks y puertos en la misma tx, probar
   exceso combinado MAX_SAFE y carreras entre fuentes, y rechazar el segundo comando
   antes de confirmar. Esto es requisito pendiente de integración, no garantía de 006 sola.
   Aprobar 005 espera 004 fase 8 real y delta pendiente.
6. Diseñar idempotencia financiera/fuente y COMMIT incierto, vínculo con request de 005 sin
   duplicar operaciones ni cuotas; pruebas reales de rollback y carreras, no solo dobles.
   **Cada dueño externo reconcilia sus propios comandos esperando su propia fila superior**:
   `party_roles` en ledger, el Project en los coordinadores de 004/005, salvo el alta en curso,
   que espera el rol customer del pedido porque ella misma crea el Project. La fila debe
   existir confirmada antes de la tx original. Debe tomarla antes de
   cualquier escritura, también antes de llamar a PostInTx o ValidateVoidInTx, y retenerla
   hasta COMMIT o ROLLBACK. Obtenerla en la tx de reconciliación prueba que el intento
   terminó entero, caja incluida. No espera ni bloquea app.cash_books y 006 no publica un
   `AwaitCashBookInTx`. Leer el request sin esperar esa fila no prueba nada.
7. Acordar medios mixtos/cheques 010 y permisos según su spec. Los comprobantes de operaciones
   ledger usan el slot y las rutas de 006 con party_finances.manage, sin tabla ni rutas propias;
   project y quote quedan excluidos. Exponer puertos
   exactos al volver a 005, actualizar sus documentos/ADR antes de aprobarla.

## Deltas de integración de 007

Evaluación del 2026-12-19 de lo que el diseño de 007 pide a 006 y de la revisión 2. Cada
punto se contrastó con las garantías de 006 antes de aplicarlo. Ninguno se rechazó; cuatro
necesitaron una precisión para no debilitar una garantía existente.

| Punto | Resultado | Garantía de 006 que se cuidó | Precisión |
|---|---|---|---|
| (a) Tipos ledger y dueños project/quote con anulación propia | Aplicado: DD-8/12, INV-18, V9/V10 | Un enum no autoriza dueños futuros; toda anulación es del dueño completo | El catálogo se publica en código y contrato, pero el CHECK de 006 solo acepta cash. La ruta común responde 409 invalid_state a project/quote después de permiso y pertenencia, aun si ya estaban anuladas, sin comando, tombstone ni auditoría |
| (b) Clasificaciones de caja de 007 | Aplicado: DD-12, W1–W4 | INV-8, sin costo duplicado; locks superiores nunca después de CashBook | La compra de contado lleva la categoría de la compra. PostInTx comprueba la combinación y lee la categoría sin lock; que esté activa lo valida antes el dueño |
| (c) Slot de comprobantes para cash o ledger | Aplicado: DD-9, INV-19, F9–F11 | Permiso antes de buscar el recurso o leer el cuerpo; solo Admin (P-5 A) | Autorización en dos pasos: uno de los dos permisos y luego el exacto del dueño. Project/quote 409 |
| (d) Reconciliación por fila superior propia | Aplicado: DD-3, requisito 6, INV-21, W5 | Ausencia solo prueba rollback si se esperó al intento; ADR-001 | Vale únicamente si la fila ya existía antes del intento y el dueño la toma antes de toda escritura. No hace falta puerto nuevo |
| N-1 Cálculo separado del lock | Aplicado: DD-2, §7.1, INV-20, A12, B701 | Panel coherente y control sin bloquear escritores | El camino interactivo conserva FOR SHARE, ahora tomado por el servicio |

Alternativas descartadas:

- **Que la ruta común delegue también en project/quote**: daría dos puertas para el mismo
  efecto, con distintas guardas, y saltaría las validaciones comerciales de 004/005.
- **No-op para una operación project/quote ya anulada**: la respuesta dependería del estado
  y sugeriría que esa puerta sirve. Siempre 409.
- **Ampliar ya el CHECK con todas las parejas**: habilitaría filas sin módulo que las anule.
- **Exigir money_accounts.manage para todo comprobante**: pediría permiso de caja por una
  compra a crédito, que no mueve caja.
- **Publicar AwaitCashBookInTx**: no agrega prueba, porque la fila propia ya se retiene hasta
  el final, y no sirve para operaciones sin caja.

Nits de la revisión 2 aplicados: el diagrama del plan nombra CashBook y no un mutex de
cuenta; SeedInput no lleva zona ni Clock; CHECK de opening_date null solo en default_cash;
palabras y números separados en el contrato y en este documento.

## Verificaciones del diseño

### Ronda de integración con 007 (2026-12-19)

Se leyeron los documentos y el código citados en la tabla de evidencia. La revisión manual
del contrato cuenta 41 schemas, 21 operaciones y 17 paths, con toda referencia local y de 001
definida. El orquestador ejecutó sobre esta versión, el 2026-12-19, `make lint` (exit 0),
Redocly con `--extends recommended` (contrato válido, único warning `info-license`) y
`git diff --check` (exit 0). Los resultados siguientes son de rondas anteriores.

### Ronda inicial (2026-12-18)

Ejecución por hilo orquestador (restricción del rol arquitecto: no comandos). Resultados
comunicados el 2026-12-18, sobre cambios documentales; no tests nuevos ni implementación.

| Comprobación | Resultado observado |
|---|---|
| GOCACHE=/private/tmp/crm-006-go-cache make lint | Exit 0: gofmt/vet/golangci-lint 0 issues/sqlc diff/sync-agents --check; advertencias de caché default golangci bloqueada por sandbox, sin fallo del check |
| Redocly 2.64.0 externo, lint YAML 006 --config web/redocly.yaml | Exit 1: No rules were configured. Config local solo registra apis 001–004; no es error YAML |
| Mismo lint + --extends recommended | Exit 0: contrato válido; 1 warning info-license, no se inventó licencia ni se modificó configuración |
| Revisión independiente orquestada | Tres hallazgos importantes corregidos: subtotal as_of fuera de rango (422 íntegro), void de directos disponible fase 2 y puertos batch de vigencia/categorías/autores sin locks superiores/SQL ajeno; casos M11/M12, checkpoints independientes y plan §7.1 agregados |
| git diff --check y repetición Redocly tras cambios de contrato | Exit 0 ambos; Redocly conserva solo warning info-license. El orquestador verificó también nuevos archivos con diff --no-index --check: sin errores de whitespace (exit 1 por contenido nuevo, no fallo de check) |

Estos checks no validan runtime de 006: loader/rutas/código todavía no existen y make lint
solo acredita no romper controles actuales. No npm install/ci ni modificaciones node_modules,
operaciones git de escritura, migraciones, producción, tests ejecutables o ui.md.

Ese cierre correspondía a la revisión anterior. La revisión cruzada de la ronda 1
posterior pidió cambios I-1…I-3 y M-1…M-8; estas correcciones quedan **pendientes de
revisión final**, sin declarar cerrados los hallazgos por un nuevo revisor.

### Correcciones de la ronda 1 (2026-12-18)

Se verificó cada hallazgo contra los artefactos y el código. Todos se sostienen; se
aplican con las variantes de diseño explícitas de DD-2/4/5/10 y §7/12.2.

- I-1: la firma anterior solo validaba y delegaba restauraciones al dueño ajeno, en
  conflicto con ADR-001. ApplyVoidInTx aplica cuentas/revisiones/audit dentro de cash;
  B403 y K2 verifican dueño de prueba, cuenta archivada, revisión y arqueo viejo 409.
- I-2: operations era SELECT/INSERT; publicación/reconciliación ahora usan CashBook
  concreto. B501/F6 obliga a probar espera de COMMIT con rol tenant y MinIO reales.
- I-3: el saldo actual incluía mañana y el ajuste era hoy; esperado ahora es as_of hoy.
  K1/K3 incluyen futuros y el cambio de día; effective_on se quita solo de preview input
  y queda en confirmación como control de una preview del día correcto.
- M-1/M-2: lectores SHARE compatibles, control sin mutex mediante runner explícito de
  snapshot, sin revisión de CashBook ni locks redundantes de cuenta. M4 observa orden
  real de Project locks en dos gastos, sin atribuirlo a transferencias serializadas.
- M-3: se conserva el costo de validaciones, se retira la promesa sobre el agregado
  combinado de 004 y se registra su protocolo pendiente de integración en DD-4.
- M-4: el constructor real recibe seeder antes de existir tenant.Service; SeedInput
  entrega los datos ya conocidos por Register, sin puerto circular BaseCurrencyInTx. La
  ronda del 2026-12-19 le quitó la zona horaria, que ningún seeder usaba.
- M-5: decisión A aprobada en spec; opening_date nullable para la caja sembrada.
- M-6: alta no cero exige financial_operations.manage además de money_accounts.manage;
  middleware común void solo movements.void y guardas/permisos del dueño completo.
- M-7/M-8 y nits: comando portable con --extends recommended, sin ruta de equipo en
  plan/tasks, firma real CheckIdentityChangeInTx, redacción legible, tabla ADR unida,
  CashBook técnico en glosario y totals sin maxItems fijo de dos.

Fuentes primarias consultadas: [SELECT en PostgreSQL 18](https://www.postgresql.org/docs/18/sql-select.html)
confirma que las cuatro cláusulas de row lock requieren UPDATE sobre al menos una
columna. [Explicit Locking](https://www.postgresql.org/docs/18/explicit-locking.html)
confirma SHARE compatible con SHARE y conflictivo con NO KEY UPDATE; los locks
se liberan al terminar la tx. [SET TRANSACTION](https://www.postgresql.org/docs/18/sql-set-transaction.html)
exige fijar aislamiento antes del primer SELECT; por eso el nuevo runner configura
BEGIN antes de setRole. Se verificaron el código actual de setRole y su SELECT, y
la reconciliación por Project lock de project/attachment_upload.go:176–225. No se
repitió el experimento PG reportado por el revisor ni se ejecutó runtime de 006.

Checks comunicados por el orquestador para esa ronda: make lint exit 0 (gofmt/vet/
golangci 0 issues/sqlc diff/agentes sincronizados); advertencias de caché golangci
bloqueada por sandbox. Redocly 2.64.0 con --config web/redocly.yaml y
--extends recommended: exit 0, un warning info-license preexistente. git diff --check final tras retoques de redacción/casos cero/no-op: exit 0, comunicado
por el orquestador. Confirmó alcance de doce documentos y ADR-042…044 Proposed.
Ningún check acredita implementación de 006.

## Mantenimiento

Nueva alternativa/producto actualiza Clarificaciones y matriz DD/ADR/tasks antes de código.
Cambiar puertos/locks/vigencia exige revisión de consumidores 004/005/007/008/010 y pruebas
reales de integración al activarse. Cambiar contrato actualiza plan/modelo/cliente derivado
en su fase; observabilidad/targets requieren evidencia publicada y no resultados inventados.
