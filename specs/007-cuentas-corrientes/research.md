# Research: Cuentas corrientes (backend)

**Fecha**: 2026-12-18 · **Estado**: Proposed; decisiones de producto registradas
P-1 B y P-2…P-9 A. El diseño completo sigue pendiente de revisión/aprobación.
[Plan](plan.md), [modelo](data-model.md) y [contrato](contracts/openapi.yaml) forman
un conjunto; registrar las decisiones no autoriza código ni acepta los ADR.

## R-1 Libro, saldo y mutex → P-1, ADR-031/035/045

| Alternativa | Evaluación |
|---|---|
| **Libro por rol/moneda, saldo derivado y mutex party_role** | Preserva identidad estable de 003 y evita sumar empleado/socio o ARS/USD; rol ya serializa retiro vs movimiento. Project lock protege sus propios snapshots. |
| Saldo cacheado en Party/Project | Añade autoridad paralela/invalidación; no justificado por volumen y contrario al límite ADR-035. |
| LedgerBook global por empresa | Es consistente, pero serializa roles independientes e introduce lock nuevo; rol existente basta para este agregado. |
| Una fila de balance mutable por moneda | Lectura barata; más invariant/caché y pérdida de prefijos/historia si se usa como autoridad. No recomendada. |

Evidencia: party/roles.go NonZeroBalances se llama tras LockPartyRole, archivo no
bloquea por saldo; project.Finance.SnapshotInTx bajo LockProject no toma roles.
Todo escritor/void de un proyecto toma su lock; sin ello, READ COMMITTED con varias
queries no es snapshot consistente. Reusar mutex de rol no autoriza tomarlo después
de Project. Q1–Q8/B103/B401/B601 prueban ambas direcciones y ausencia de write skew.

Signo único positivo=tercero debe; negativo=empresa debe; 0 «Saldado». APISignedMoney
canónico, etiqueta derivada. Apertura residual firmada sin caja/costo, un vigente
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
Un proyecto por cobro mantiene contrato original; multiproyecto/reimputación/devolución
sería alcance adicional P-2 C. Confirmar crédito se revalida bajo rol/Project; no
se filtra saldo caja por negative_balance al Operador.

## R-3 Comandos y COMMIT incierto → FR-010, ADR-042/045

TxRunner real no reintenta callback ni demuestra qué ocurrió ante error Commit.
project/attachment_upload.go enseña reconciliación bajo lock/request con contexto
independiente 5 s, sin asumir rollback. Se extiende a dinero: presencia de recibo con
actor/huella prueba commit; ausencia después de mutex raíz prueba rollback; sin
prueba 503 y conservar request/cuerpo. No contra-movimiento automático ni failed.

Alternativas descartadas: retry callback ante todo error puede duplicar dinero;
recibo con saldo/revisión caja filtra al Operador y cambia al volver a leer;
expirar solicitudes financieras permite duplicar reenvío antiguo; hash JSON de mapa
sin versión/normalización puede cambiar semántica histórica. Huella incluye todos
campos semánticos y presencia, sin body/tasa retenidos. Los puertos de referencias
deben dejar replay antes de rechazar archivo; RequireActiveCustomerInTx actual
rechaza demasiado pronto, por eso se propone nuevo lock+disponibilidad explícito.

Para 004 request financiero se completa después de toda escritura/revisión root;
para 005 su QuoteCommand conserva contenido íntegro incluidas cuotas/referencia.
007 correlaciona origen+command, no finaliza aprobación con un recibo competidor.
Los puertos provisionales remotos son requisitos consumidores, no autoridad técnica
sobre 007; su revisión y aprobación conjunta siguen obligatorias.

## R-4 Compra, FIFO, categorías y anulaciones → P-3/P-4/P-6, ADR-046

| Alternativa | Evaluación |
|---|---|
| **Aplicaciones inmutables con ambos extremos vigentes** | Explica pendiente por compra y conserva pago a cuenta al void del origen. |
| Re-FIFO ante cada alta/void | Reasigna historia y decisiones sin acción del usuario; P-4 C no recomendada. |
| Solo saldo proveedor sin aplicación | No resuelve FR-006 ni compras proyectadas 009. |
| Vencimiento como antigüedad | Cambia criterio elegido «compra más antigua»; vencimiento se usa en consulta/proyección, no FIFO. |
| UPDATE aplicación al void | Borra explicación de qué se canceló; no necesario si vigencia se deriva. |

FIFO solo proveedor/moneda y fecha compra≤pago; orden fecha/registro/id estable.
Explícita puede dejar resto a cuenta; anticipos no se aplican solos a compra futura.
Al void compra no reasignar pago, y void pago no retirar costo de compra. Atajos
devengo+cancelación mismo total/operación, no pago FIFO de compras anteriores.

Categoría sugerida única compra activa→su categoría, otras→supplier_payments por
clave; archivo fuerza fallback. Se fija al confirmar, no cambia costo original.
La dependencia de categorías podría invertir locks si se descubre tras FIFO bajo
rol. Se elige preflight/revalidación y 409 si falta categoría candidata bloqueada,
frente a bloquear todas categorías del tenant o tomar lock tardío. Se acepta el
conflicto concurrente para respetar ordenADR-043 y no reejecutar callbacks.

## R-5 Costos al origen y empleados/socios → P-3/P-5, ADR-035/046

Compra/cargo/gasto directo 006 devengan costo en moneda original; pago no agrega
otro. 0…100 proyectos, cerrado permitido/archivado no, modo uniforme amount o
percentage, puntos base 1…10000 y mitad arriba.101 centavos×50%+50% resulta 102:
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

Fuentes consultadas:004 plan §4.5/4.7/DD-4/8/9/§7, tasks F 7–F 9, ADR-035; 005 plan
en origin/docs/005-quotes-design §4.6/4.7/§7, research R-1/2/10 y modelo de aprobación.
FinanceSnapshot real solo Balance; ApplyQuoteApprovalInTx y RetireQuoteApprovalInTx
no existen por estar diseñados. Orden decidido:006/007→004 F 7→F 8→aprobación 005.

ongoing+ajustes sin caja y fuente única rompen ciclo de entrega sin deuda ficticia.
P-4 aprobada de 004 exige base ongoing estrictamente positiva; cero corresponde
al monto derivado después de una bonificación, no a una apertura aceptable. Su
Historia 2 también bloquea void de apertura con costos posteriores vigentes de 006/007.
007 entrega proveedor antes de activar rutas 004; pruebas del proveedor bajo tx real
no acreditan aprobación 005. approved_quote se activa solo al existir quote/document
reales y FK/validaciones, callbacks root y cuotas completos. Omitir plan conserva
anterior; cambiar plan después no cambia replay del request de aprobación.

Void aprobación usa EXISTS(cobros vigentes) y ajustes vigentes, no balance/collected 0.
Cheque rechazado compensa neto pero no anula cobro original. Costos permanecen.
RetireQuoteApprovalInTx debe retirar plan/revisión en 004 con delta aprobado; 004
Restore necesita OpeningState, no deducir apertura anulada de saldo 0. Void ongoing
sin posteriores archiva y no permite restaurar; plan vigente debe retirarse por su
dueño en esa tx (delta explícito), no tocar tabla de cuotas desde 007.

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
medio cheque se rechaza entero.008 libera conciliación en tx al void, historia
preservada.009 consume pendientes/estados por puerto y debe diseñar sus agregados
multirrol/caja/monedas con consistencia propia; 007 no promete ese snapshot global.
Adaptador NeverInstalled válido solo si nunca hubo datos, no fallback ante falla.

## R-8 Evidencia y PDF → P-7/P-9, ADR-047

ObjectStorage actual Put/Get/Delete no List/presign. Patrón 004/006 de referencia
privada posterior a Put con compensación solo probada se conserva; adjunto project
compartido expondría costo al Operador. Slot propio y retiro/audit antes de Delete;
cleanup solo retirados conocidos, sin I/O bajo locks. Falla archivo no repite dinero.

PDF autenticado efímero desde snapshot, después cerrar tx: menos estado que enlace
público/documento fiscal congelado. Compartir implica descarga y acción del dispositivo,
sin automatizar mensajes. Alternativas navegador/headless/servicio remoto evaluadas
en ADR-047: mayor variación/proceso/red para tabla financiera sin requisito público.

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

Fechas de negocio local/registroUTC, mañana para comunes y hoy como máximo apertura;
as_of usa vigencia actual, no bitemporal. Prefijos y agregados seguros; no basta
comprobar último saldo. Enteros comprobados/math/big estándar, jamás SUM decimal como
modelo monetario ni float. Error previo de integridad falla completo, no recorte.

Targets propuestos p95 API≤500 ms/20.000 entradas, PDF≤3 s/1.000 filas; 20 warmups+200 muestras
posición 190 y entorno publicado, 5 escritores para mutex. Límites de recursos acotan
PDF/listas/body, no se usa resultado histórico 004 como benchmark 007. SC-001/002
requieren planillas/usuario/frontend. Sin nueva caché antes de medir consultas/lotes.

Consistency usa entradas/aplicaciones/fuentes y AuditFacts crudos independientes de
Validity normal, bajo rol/Project por agregado, inicio/cada 24 h. No espejo de un
saldo materializado inexistente ni mismo cálculo para certificarse.60 s/tenant,
300 s global, cursor justo y parcial−1/last_complete preservada; sin reparación.

## Evidencia local, discrepancias y deltas

| Fuente | Qué se preserva / delta propuesto |
|---|---|
| Constitution/CLAUDE/AGENTS y guías backend completas | SDD, firmas no cuerpos, docs ES, solo md/contrato YAML autorizado. |
| docs/vision/modelo/glosario y ADR-001/028/029/031/035/042–044 | Tres libros, roles estables, dinero exacto y fuente única. Owner completo es ampliación propuesta, no cambio silencioso de 006. |
| PR 119 stat y 004 plan/tasks | Estructura/documentación/matriz invariantes/fases TDD y gates por capacidad. No se copian estados cerrados de otras fases. |
| code project/party/settings/authz/audit/db | Evidencia concreta en plan §2/5; métodos nuevos rotulados como diseño. No afirmar FinanceSnapshot completo implementado. |
| diseño 006 y reporte «Base y requisitos para diseñar 007» | PostInTx/OperationDraft/void/locks/batch mismos; no segunda operación ni alterar 006/ADR-042–044. |
| diseño 005 remoto PR 151 | Puertos provisionales, política void ya decidida, request root incluye cuotas; revisión 004/005 posterior requerida. |
|008/009/010 borradores | Sin auto dinero por importación, reportes separados, cheques después 007; gates propios. |

Hallazgos: docvisión/README tiene estados/orden sugerido histórico; no acredita
finanzas 004 ni cambia decisión 005 P-1 B. Documents y Redocly config registran 001–004;
crear YAML 007 no lo integra al runtime. No hay licencia de proyecto confirmada para
agregar info.license al contrato: conservar warning informativo como 006, no inventar.

Deltas específicos están en plan §10: catálogo 006 owners/kinds; 003 RoleBalances/error/
referencia replay; 004 Snapshot/OpeningState/root command/retire plan; 005 adaptador
de aprobación/void/huella/gates. No se editan esos diseños ni ADR Accepted en esta
corrida; se reportan para revisión/aprobación por sus arquitectos.

Otro delta explícito de 003: DD-16 anticipaba ErrorCode role_has_balance con saldos.
Se recomienda 409 invalid_state existente y mensaje seguro, evitando nuevo enum y
exposición de saldos privados en ese error. Requiere aprobación del cambio técnico
de 003/001, no se aplica silenciosamente por escribir 007.

## Verificaciones documentales reales

Ejecuta hilo orquestador por restricción del rol arquitecto; sin instalar paquetes,
sin git de escritura ni cambios de código/config/tests/node_modules.

| Check | Resultado comunicado |
|---|---|
| GOCACHE=/private/tmp/crm-007-go-cache make lint | Exit 0 comunicado por orquestación en esta ronda de decisiones: go vet OK, golangci-lint 0 issues, sqlc diff y sync-agents --check OK. Ejecutado durante edición documental, independiente de sus contenidos. Warnings de caché golangci fuera sandbox, sin fallo. |
| CLI existente Redocly lint 007 --config web/redocly.yaml --extends recommended | Exit 0 comunicado por orquestación tras guardar el contrato actualizado: válido en 91 ms, único warning info-license. No instalación; no se inventa licencia del proyecto. |
| git diff --check | Exit 0 comunicado por orquestación tras guardar los 12 documentos. Inventario restringido a los 12 archivos autorizados; sin rutas protegidas ni código/UI/config. |

Estos checks no prueban runtime 007/SC ni nuevas rutas/provider: todavía no existen.
make check se exige en implementación, no se presenta como corrido por esta entrega.

## Mantenimiento

Cambio de decisión actualiza P/DD/ADR/modelo/contrato/tasks juntos; si ADR Accepted,
nuevo ADR en vez de editar por conveniencia. Fuente externa se revalida/pinnea al
incorporar dependencia/font. Checks/reporte registran resultados reales y límites;
las respuestas de producto no aprueban por consecuencia el diseño completo ni los
deltas de sus consumidores. No surgieron preguntas nuevas de producto al propagar
P-1 B/P-2…P-9 A. El reporte de esta ronda es codex-007-diseno-decisiones-1.md.
