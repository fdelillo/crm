# Research: Presupuestos (backend)

**Fecha**: 2026-12-17, alineado el 2026-12-27 con 006/007 aprobados, precisado el 2026-12-28 tras revisión · **Estado**: propuesta con respuestas decididas P-1 B, P-2 A, P-3 B, P-4 A y P-5 A. 005 y ADR-038–041 se aprobaron el 2026-12-28; 006/007 quedaron diseñados/aprobados el 2026-12-19 y esta revisión ajusta 005 a ellos (R-13). R-14 (revisión del PR #155, 2026-12-28) sostiene DD-16 y ADR-048, propuestos. Las alternativas históricas se conservan para justificar cada elección. Ninguna selección instala dependencias o habilita código. Arquitectura y resultados en [plan.md](plan.md), casos en [tasks.md](tasks.md).

## R-1 Partición y orden de diseño → P-1, DD-1, ADR-035

**Problema**: visión propone 004→005 antes del núcleo financiero; aprobar 005 exige deuda de 007 y cuotas de 004. Leer solo el borrador de 005 produciría un ciclo o un presupuesto aprobado sin cuenta corriente.

| Alternativa | Evaluación |
|---|---|
| A, recomendación inicial no elegida | Diseñar 005 completo, entregar núcleo comercial, diseñar/aprobar 006/007 antes de fase financiera; permite presupuesto/PDF temprano sin libro paralelo. |
| **B, decidida 2026-12-17** | Diseñar/aprobar 006/007 antes de volver a revisar y aprobar todo 005; menor incertidumbre de puertos a costa de postergar entrega comercial. |
| C | Revisión/entrega coordinada grande; simplifica planificación conjunta y aumenta tamaño/espera. |

Dependencia **ya decidida por 004**: 006/007 → 004 fase 7→ 004 fase 8 → aprobación de 005. No es una pregunta reabierta. Plan de 004§4.7 y obligación después del checkpoint de fase 8 exigen pruebas reales de tres módulos, replay con plan y rollback de cada escritura/auditoría; tasks de 005§fase 7 lo enumera. 007 es autoridad del libro; 006 de caja y de la identidad común Operation; 010 rechazo es operación compensatoria distinta de anulación; 009 consume proyección de 004 y 008 no crea movimientos sin confirmación. No se inventa diseño físico de esos módulos aquí. La primera parte de B está cumplida: 006/007 aprobados el 2026-12-19. La revisión de firmas/tipos/errores, idempotencia y COMMIT incierto, fuente única, guardas/historia de cobros y ajustes, locks/atomicidad/revisión con 004, aprobación/anulación/cuotas y artefactos afectados se hizo el 2026-12-27 y se resume en R-13. Falta la aprobación del conjunto, que abarca también el núcleo autónomo.

## R-2 Frontera con código real de 004 → DD-2, DD-11

project/links.go define CommercialLinks y dos guardas históricas. Update ya lo invoca en su tx tras LockProject y antes de cambiar moneda/historial. Archive solo retira operativamente, no cancela presupuesto ni deuda. NoCommercialLinks es ausencia deliberada de módulos nunca instalados, no adaptador resiliente.

Se recomienda satisfacer ese puerto desde 005 y combinar en app con vínculos de 007; los métodos InTx no toman settings/party después de project. Leer store ajeno, llamar servicios HTTP o comenzar otra tx rompe aislamiento/atomicidad. Accessor comercial de project y ApplyQuoteApprovalInTx todavía están **diseñados**, no implementados. El primero se puede entregar como frontera operativa al integrar 005; el segundo y las cuotas requieren 004 fase 8. Desde qué fase se satisface el puerto y cómo se verifica la cobertura: R-14.

Anular aprobación necesita una frontera nueva de retiro de plan/revisión de 004; no basta invocar ApplyQuoteApprovalInTx al revés. Se propone RetireQuoteApprovalInTx como delta de 004 F 8 (plan §7: exige la fuente ya no vigente en la tx, cierra el plan como removed conservando versiones, revisión +1) y se bloquea la fase de anulación hasta aprobar su delta; 007 §10 registra la misma necesidad. Esta documentación no edita plan de 004 Accepted.

## R-3 Estados y emisión inmutable → P-2, ADR-038

| Opción | Motivo |
|---|---|
| **A, decidida 2026-12-17** | Enviados inmutables, duplicación para cambiar; cancelled explícito y invalidación monetaria ortogonal; expired calculado. Un documento por emisión simplifica lo que el cliente vio. |
| B | Revisiones editables de enviados requieren más identidad de documento/enlace y reglas para elegir versión aprobada. |
| C | Descartado con subtipo cancelación conserva datos, pero mezcla alternativa comercial no elegida y corrección de error. |

Un scheduler que escriba expired genera retrasos, más locks y carreras sin requisito de notificación automática. Fecha local derivada en cada lectura/aprobación evita la demora; no se actualizan revision/auditoría al consultar. Si se requirieran avisos de vencimiento, constituirían otro caso de uso. Vencimiento por sí solo no revoca lectura (P-2 A); invalidación/cancelación/descarte sí. Cliente fijo desde cualquier emisión, incluso terminal; volver a moneda anterior no rehabilita enviados anteriores.

El usuario aclaró: «Se podría hacer que copie el presupuesto enviado así no se rehace todo, pero ahí podría cambiar el nuevo». El POST duplicate ya crea draft editable y admite enviado/vencido/descartado/cancelado/invalidado (además de draft); copia ítems, descuento, IVA, condiciones y textos, con número y fechas propios y moneda vigente. Si cambia moneda, copia centavos sin convertir y avisa revisión de precios como 004 (draft_quotes_currency_changed); original intacto. Corregir enviado = duplicar → editar → enviar. No hace falta acción combinada: duplicar y retirar el original automáticamente mezclaría una copia editable con una decisión comercial/correctiva de permisos y causa distintos, no pedida. Se conservan descarte/cancelación separados; no se inventa pregunta de producto.

## R-4 Precisión y redondeo → P-3, DD-3/4, ADR-029

Money existe en settings/catalog.go, int64 centavos y rango seguro MAX_SAFE; contrato compartido de 001. Se reutiliza su forma, no se introduce decimal para dinero. Cantidad/medidas son razones exactas distintas del dinero: string decimal en API y entero escalado 100 en dominio/DB. **P-3 B decidida**: hasta 2 decimales, 50 ítems y resto A. Mínimo 0,01 y máximo 1.000.000 (entero 1..100000000); porcentajes conservan escala 10000, distinta de cantidad. Se acepta menor precisión y máximo de líneas a cambio de carga más acotada. A (4 decimales/100 ítems) y C (6/300) no se eligieron; float sigue descartado por redondeos dependientes del binario. Intermedios pueden usar math/big estándar y validación antes de persistir; no se afirma que multiplicar int64 directamente sea seguro.

Ejemplos de prueba sin datos personales: ítem de 1 centavo×0,5→1 centavo (mitad arriba); dos ítems con ese resultado suman 2, no 1 redondeando al final. Descuento porcentual sobre subtotal ya redondeado, IVA sobre neto después del descuento; none distinto de 0. Importes finales siempre 0..MAX_SAFE y emisión total>0. Copiar catálogo conserva precio final propio; conversión transitoria no se guarda ni audita. No se extrae un paquete money mientras no haya operaciones compartidas reales.

Se revisaron los límites derivados: cuerpo 65.536 bytes UTF-8 reales se conserva (estructura y escapes incluidos), aunque 50×500 caracteres de cuatro bytes ya superan ese máximo; 413 por cuerpo y 422 por 51 ítems se prueban aislados. Se conservan 15 MiB/100 páginas porque P-3 B confirma el resto A y salida depende también de textos, 60 condiciones, logo y layout, no solo de filas. No se reduce a 50 páginas. Medición SC-002 pasa a 50 ítems dentro de cuerpo, con pruebas de bordes de bytes, páginas, precisión, acumulación y máximos monetarios. No hay benchmark que garantice esos topes.

## R-5 Número y reenvíos → DD-5

Contador por tenant con NO KEY UPDATE y UNIQUE, como proyectos, en misma tx de alta. MAX(number)+1 pierde carreras; secuencia global mezcla empresas y se aparta de la convención; correlativo fiscal sin huecos no es requisito. UUIDv7 público independiente. Repetir request/actor/cuerpo devuelve recibo confirmado, no un segundo número. Misma solicitud con plan diferente 409. Hash versionado de representación tipada, sin mapa JSON no determinista, conserva semántica histórica.

A diferencia de `EnsureProjectCounter` de 004, que puede crear su contador dentro del alta, la fila de quote_counters debe existir antes del comando (R-13, alternativa C-2): así el alta no escribe nada antes de tomar el Project que espera su reconciliación.

## R-6 PDF Go, licencia y fuentes → P-3, ADR-040

Se consultaron fuentes primarias el 2026-12-17; no se tomó una afirmación de un blog como garantía técnica. Recomendación **provisional**: github.com/signintech/gopdf, detrás de DocumentRenderer. Su [README del proyecto](https://github.com/signintech/gopdf) documenta incorporación de fuentes Unicode e imágenes JPEG/PNG y su [licencia original](https://raw.githubusercontent.com/signintech/gopdf/master/LICENSE) es MIT. Su [go.mod](https://raw.githubusercontent.com/signintech/gopdf/master/go.mod) declara gofpdi como dependencia; debe revisarse/pinnearse junto con su licencia al implementar, no ignorarla porque no se use importación de PDFs. ADR-047 (Accepted, 007) propone el mismo adaptador para sus PDF financieros sin aprobar ADR-040; quien implemente primero incorpora la dependencia con ADR-026 y el otro reutiliza ese pin.

| Alternativa | Ventaja | Costo/razón para no recomendarla aquí |
|---|---|---|
| gopdf, propuesta | Biblioteca Go con capacidad necesaria para texto/logo | Layout/paginación son responsabilidad del adaptador; medir y probar, no prometer render automático perfecto. |
| go-pdf/fpdf | API de documento de nivel alto y licencia MIT | El [repositorio GitHub](https://github.com/go-pdf/fpdf) está archivado y su [commit de migración](https://github.com/go-pdf/fpdf/commit/9dec53e) dirige a Codeberg; no se afirma abandono del proyecto completo. Evaluar sucesor antes de elegirlo sería otra decisión. |
| Chromium/headless o wkhtmltopdf | Plantillas HTML reutilizables | Proceso/binario extra, fuentes/recursos externos y despliegue mayor; no requerido por documento simple. |
| Servicio PDF remoto | Reduce layout local | Dependencia de red, datos comerciales fuera y costo/operación; no justificado por volumen declarado. |
| Implementar PDF a mano | Sin dependencia | Complejidad de tipografía/paginación/formato ajena al dominio; riesgo innecesario. |

Fuente tipográfica propuesta Noto Sans estática, embebida con licencia: el [OFL del repositorio Google Fonts](https://raw.githubusercontent.com/google/fonts/main/ofl/notosans/OFL.txt) declara SIL OFL 1.1 y permite embedding bajo condiciones. No se descarga en runtime ni se asume que cualquier TTF del equipo se redistribuye. Hay que fijar archivo estático compatible, versión/hash/procedencia y avisos al implementar; comprobar caracteres ñ/acentos/monedas/m². No se ha verificado aquí un binario de fuente ni benchmark. Si se elige otro archivo debe verificarse su licencia propia.

El logo ya se valida PNG/JPEG ≤2 MiB y ≤2000 por lado en tenant/logo.go. BrandingDocument es una frontera propuesta para materializar datos/logo desde el dueño, no una API existente. Cambiar logo mientras se lee puede producir error recuperable, jamás cambiar un PDF emitido. SC-002 <3 s sigue objetivo completo de generación/publicación; medir end-to-end y separar render/lectura logo/Put/tx, sin descontar etapas para declarar éxito.

## R-7 Snapshot S3 y confirmación incierta → ADR-011/036, DD-6

ObjectStorage actual solo Put/Get/Delete y usa minio-go; no tiene List, firma pública ni adjuntos de correo. Reutilizarlo y el patrón Put→referencia/audit→COMMIT del logo/adjunto es consistente. Bytes congelados más snapshot tipado preservan evidencia; regenerar al descargar puede cambiar logo, fuentes o layout y se descarta. Guardar PDF en DB duplica almacenamiento decidido y agranda backups.

S3 y PostgreSQL no comparten transacción. Compensar solo rollback probado; frente a COMMIT incierto, releer request en tx nueva después de tomar el Project existente (INV-18) y conservar objeto ante duda. Key distinta por intento impide que compensación perdedora borre PDF confirmado por otra solicitud. Cancelar/revocar conserva documento histórico; no se conecta al barrido ADR-037 de adjuntos retirados porque su política es otra. Huérfanos privados sin referencia pueden requerir inventario operativo del proveedor, ya admitido por ADR-036; no se finge una API List nueva.

## R-8 Público sin sesión, claves y revocación → ADR-039

| Alternativa | Evaluación |
|---|---|
| HMAC de tenant/link/versión con key dedicada, recomendada provisional | Capacidad de 256 bits, verificable antes de DB, reconstituible para replay y revocable por fila; exige proteger/rotar key dedicada. |
| Random 32 bytes y solo hash | Excelente token opaco, pero no puede recuperar secreto tras respuesta perdida para el mismo request sin protocolo adicional. Se podría elegir aceptación explícita de reemisión o secreto cliente, ninguno requerido. |
| Random cifrado en DB | Replay recuperable, incorpora cifrado en reposo y otra gestión de keys sin necesidad. |
| URL prefirmada S3 | Descarga eficiente, revocación inmediata por fila no gobierna URL ya entregada; se aparta de ADR-036. |
| UUID/número sin secreto o login del cliente | Primero adivinable; segundo introduce sesión/usuarios del cliente fuera del MVP. |

No se inventa algoritmo criptográfico: HMAC-SHA256 estándar con codificación cerrada/dominio quote-pdf y comparación constante. Firma y tenant vinculados; locator no es autorización sin firma. Verificación antes de entrar al rol evita directorio privilegiado de tokens. Link válido pero revocado/inválido por estado produce 404, ninguna sesión. No-store/noindex/referrer y redacción del path en proxy/APM son verificaciones de despliegue, no garantías de que receptor no copie un PDF. Rate limiter existente soporta IP y clave; límites iniciales propuestos se miden y son por proceso.

## R-9 Canales y email con adjunto → P-5, DD-10

La [guía oficial WhatsApp click-to-chat](https://faq.whatsapp.com/5913398998672934) describe wa.me con número internacional y texto codificado. 003 ya deriva número WhatsApp del teléfono principal; no usar a ciegas formato de presentación con signos. Abrir el chat no prueba envío ni entrega; la emisión queda registrada cuando PDF/enlace se confirman.

[RFC 6068§2](https://www.rfc-editor.org/rfc/rfc6068#section-2) define body de mailto como primer cuerpo text/plain, no MIME general para adjuntos. P-5 A, decidida por el usuario, usa destinatario/asunto/texto con enlace; descargar/adjuntar manualmente satisface alternativa de adjunto. B enviaría PDF desde backend con SMTP/outbox, pero puerto Mailer actual no demuestra ese soporte; habría que diseñar attachment metadata, carga S3 al worker, límite de bytes, conservación/reintentos y privacidad. C deja todo manual. Web Share API puede ofrecer compartir archivo según navegador, no sustituye contrato universal de adjuntar en cualquier cliente de correo; no se promete en backend 005.

## R-10 Condiciones y cuotas → P-4, DD-9

Texto libre QuoteDefaults.Terms de 002 es deliberado; no se parsea ni transforma retrospectivamente. Condiciones estructuradas propias de 005 guardan porcentaje y regla de vencimiento para precarga. API de aprobación envía ScheduleDraft con fechas concretas e inputs exactos de 004, que materializa sobre snapshot de la operación de 007 recién creada. Omitir plan conserva vigente; enviar null/vacío no significa quitarlo. Cuotas resultantes pueden diferir por redondeo de 004; no asignar residual oculto ni forzar igualdad que 004 no exige.

Anulación: saldo neto cero no prueba ausencia de cobros vigentes (p. ej. cheque compensado por rechazo). Consultar existencia del hecho vigente (ApprovalGuard de 007). No existe reimputación de cobros (007 P-2 A): un cobro mal imputado se anula y, si corresponde, se recarga a cuenta o en otro proyecto; solo eso libera la guarda. P-4 A decidida retira plan conservando historia, bloquea ajustes vigentes y conserva costos y alternativas; B (plan sin proyección) y C (retiro manual previo) no se eligieron. La política ya está resuelta; la frontera técnica de retiro de 004 sigue necesitando su delta aprobado e implementación, sin inventarla en código. Referencia opcional solo informativa en otra moneda, no tipo de cambio ni instrucción de cobro.

## R-11 Permisos comerciales → pedido explícito, ADR-041

Hallazgo verificado: FR-007 de 001 y Permission de 001 describen quotes.manage incluyendo aprobar a ambos roles; código authz otorga ese permiso a ambos. **Confirmado por el usuario: Operador no puede aprobar presupuestos, aprobación solo Admin.** El resto de la matriz sigue propuesto (incluidas anulación/cancelación/revocación). Se propone separar permisos estáticos quotes.approve, quotes.cancel y quotes.links.revoke, mantener quotes.manage de ambos para armar/enviar/ver precios y movements.void para anular. Cambiar 001 requiere spec/contrato/matriz y tests juntos al implementar, después de aprobar el conjunto y el delta técnico; no editar Accepted ADR-013 ni usar if role dispersos. No se pregunta si Operador ve costos: visión/ADR-035 ya los excluyen y DTO/PDF lo respetan. 007 DD-7 pide para la ruta propia de anulación projects.manage + movements.void y que quote agregue quotes.approve: coincide con esta matriz.

## R-12 Validación y convenciones → DD-12

PR #119 incorporó 18 archivos con 5302 inserciones/169 eliminaciones; 004 incluye contrato, modelo, plan, research, spec refinada, tasks backend, ADR-034–036 e impacto documental. 005 adopta el conjunto y convención; no copia estados de implementación ni aprobación. Documentos Markdown y contracts/*.yaml solamente; no código, tests ejecutables ni configuración para validar.

Makefile actual: make lint hace gofmt/vet/golangci/sqlc y sync de agentes; no lee todo OpenAPI nuevo. contract.Documents y web/redocly.yaml registran 001–004. CLI usada en 004: Redocly recomendado con config web/redocly.yaml; ejecutar sobre 005 explícito. No npm ci/install y ningún cambio a node_modules. Runner/CLI ya instalada puede reutilizarse desde otro worktree en lectura, anotando ruta/versión real.

Convención de errores por campo verificada en el código el 2026-12-28 (R-14): un miembro requerido ausente, incluido `request_id`, es 422 `validation_failed` con código `required` (`internal/quote/http.go` del PR #155 y las notas de 004, `project_notes_integration_test.go`); null en un requerido, otro tipo, miembro desconocido o repetido es 400 `malformed_request`.

## R-13 Alineación con 006/007 aprobados (2026-12-27) → DD-2/5/11/13/14/15, ADR-042/043/045

**Problema**: los puertos de libro de 005 eran requisitos consumidores provisionales. 006 y 007 se aprobaron con un catálogo de dueños, un protocolo de anulación, una regla de reconciliación (INV-20) y deltas explícitos para 005 (007 §10, fila «005 PR 151»). Hay que comprobar cada punto y ajustar 005 sin decidir producto nuevo.

| Punto de 007 §10 / 006 | Situación en 005 antes | Ajuste aplicado |
|---|---|---|
| ApprovalFact/Guard/Operation contra el proveedor | Firmas iguales; ApprovalGuard sin campos fijados | Tipos copiados de 007 §6 (SourceOperationID, SourceKind, HasActiveReceipts, HasActiveAdjustments); errores centinela de 007 traducidos por quote. |
| owner quote y request completo | Operación «de 007» sin dueño ni kind | Operation owner quote/kind quote_approval creada por 007 con mandato de quote; quote_commands es el único recibo; correlación origin_module+origin_command_id en la fuente (DD-13). |
| Fuente única y ApplyQuoteApprovalInTx | Ya en una db.Tx | Se explicita sin segunda autoridad: 004 lee el monto del snapshot; quote no guarda saldo; divergencia = 500 (INV-21). |
| void EXISTS(cobros vigentes) y ajustes vigentes | Guarda descrita | ApprovalGuard bajo Project lock y revalidación por 007; anulación íntegra por tombstone de 006 con el protocolo completo, CashBook incluido (§4.7). |
| Anulación solo por su ruta propia (M-3) | Ruta propia ya existía | La ruta común de 006 responde 409; INV-19; casos I-21 y B801. |
| Aprobar y anular reconcilian con el Project | Implícito | Explícito en §4.6/§4.7 y DD-2. |
| Crear presupuesto espera una fila anterior a él (INV-20) | Sin regla; el contador podía nacer en la tx | INV-18: espera el Project, contador preexistente (C-2 debajo); casos B101/B301. |
| «reimputar» → «anular y recargar» | «reimputar» en spec/plan/tasks/research/contrato | Reemplazado; BR-07 y escenario US-4.6/4.11. |
| Retiro de plan de 004 F 8 | Delta mencionado | Firma y reglas del delta en plan §7; fase 8 bloqueada hasta aprobarlo. |
| Toda reconciliación por request (INV-20), revisión de Codex 2026-12-28 | El PUT de borrador no tenía request_id ni recibo: un COMMIT incierto no se podía reconciliar y el reintento daba 409 por revisión vencida | replace entra al protocolo (command_kind, huella, recibo, fila de espera Project; plan §4.2/DD-2, contrato, casos B203). Se verificó la cobertura: ningún otro comando mutante tenía el hueco; preview y los GET no persisten nada. |
| Preparación de referencias antes de los locks (ADR-043, 006 §7), revisión de Codex 2026-12-28 | 005 tomaba sus locks y después llamaba a VoidQuoteApprovalInTx, que ejecuta Prepare adentro | Referencias propias preparadas sin locks antes del primer lock; Prepare de caja vacío por construcción dentro de 007, con guarda defensiva; excepción documentada en DD-15 con aprobación técnica AP-T1 pendiente y prueba de orden en B803. Alternativa de frontera separada en 007 descartada por cambiar una firma aprobada. |

Alternativas evaluadas para la fila que espera la reconciliación del alta:

| Alternativa | Evaluación |
|---|---|
| C-1 El Quote nuevo | Descartada: invisible para otra tx hasta el COMMIT (el SELECT con lock devuelve cero filas sin esperar) e inexistente tras ROLLBACK; no distingue los dos casos (mismo motivo que 007 descarta el Project nuevo del alta en curso). |
| **C-2 El Project, con contador preexistente** | Elegida: el Project existe antes y se toma antes de la primera escritura. El contador se crea por migración/EnsureQuoteCounter en tx previa, así el alta no escribe antes del Project. Costo: un paso idempotente extra para empresas nuevas. |
| C-3 El contador de presupuestos | Descartada: puede no existir (mismo problema que `project_counters` en 007) y serializa todas las altas de la empresa. |
| C-4 tenant_settings | Descartada: existe antes, pero haría esperar a toda la empresa por un solo proyecto. |

Alternativas para el motivo de la anulación: guardarlo en quote_approvals además del tombstone y del evento (tres copias del mismo texto personal; descartada); leerlo de 006 para mostrar la historia comercial (nuevo puerto de lectura solo para presentación; descartada); **tombstone como autoridad y evento comercial como historia mostrada, escritos en la misma tx** (elegida, DD-11).

Preguntas de producto que esta alineación encontró; el usuario las resolvió el 2026-12-28 aceptando los defaults (A): PA-1 (aprobar en un proyecto en curso, cuya fuente solo se anula archivándolo para siempre) y PA-2 (fecha de la aprobación). Ver spec. Aprobación técnica que tampoco decide: AP-T1 (plan DD-15).

## R-14 Vínculos comerciales con presupuestos instalados (revisión del PR #155, 2026-12-28) → DD-16, ADR-048, INV-23/24

**Problema**: el PR #155 (fase 1) instala `quote.Service` en `cmd/crm/serve.go` y deja `project.Deps.Links` en `NoCommercialLinks{}`. Con eso, un borrador en ARS queda en ARS cuando el proyecto pasa a USD: `Update` llama a `ChangeProjectCurrencyInTx` (`internal/project/update.go:207`), pero el proveedor no hace nada y el PATCH responde sin `draft_quotes_currency_changed`. La revisión pidió elegir entre (a) registrar que 005 no se despliega a datos reales antes de la fase 3 y (b) adelantar a la fase 1 lo mínimo.

Evidencia leída en la rama del PR: `links.go` (puerto y `NoCommercialLinks`), `project.go:90-121` (comentario de `Deps.Links` y el chequeo por tipo de la línea 111, que solo actúa con Finance disponible), `commercial_reference.go` (el alta lee la moneda del proyecto bajo `LockProject`), `quote/service.go` (el alta usa `ref.Currency` del lock), `quote/quote.go` (`Projects` consumidor, sin vínculos), `00017_quotes.sql` (grants de UPDATE por columna que ya incluyen currency, revision, updated_by y updated_at; `quotes_draft_not_invalidated_chk`; índice `(tenant_id, project_id, stored_status, id)`), y las tres composiciones que instalan quote con `NoCommercialLinks` (`serve.go`, `fixture/e2e/scenario.go`, `quote/env_integration_test.go`). En main no hay código de cash, ledger ni operation. 006 (plan DD-6, T-006-B204) prevé su propio proveedor de vínculos componible con Finance no disponible.

| Alternativa | Evaluación |
|---|---|
| (a) No desplegar a datos reales antes de la fase 3 | Descartada como solución: control de proceso no verificable, contradice plan §4.1, deja la fase 2 cargando precios sobre borradores posiblemente desfasados y no evita el desfase en bases de desarrollo o staging persistentes. Queda como resguardo transitorio solo si #155 se mergea sin B108. |
| **(b) Proveedor de quote desde la fase 1, con cobertura declarada** | Elegida (propuesta): en la fase 1 un borrador no tiene dinero propio, así que recodificar es cambiar moneda y revisión y auditar; no hace falta migración. Cuesta un proveedor pequeño, un cambio aditivo en project y ajustar composiciones y dobles. |
| (b') Solo la guarda («quote exige Links distinto de NoCommercialLinks») sin recodificar | Descartada: no corrige el desfase y además deja pasar un `Links` de solo caja (006) sin recodificación. |
| Chequeo por tipo extendido a quote | Descartada: deja de detectar el libro sin guarda en cuanto `Links` es el proveedor de quote; por eso ADR-048 cambia el chequeo a cobertura declarada. |
| Rechazar el cambio de moneda con borradores | Descartada: contradice 004 P-3 y US-4.8 aprobados. |
| Derivar la moneda del draft del proyecto al leer | Descartada: rompe el modelo aprobado (cada Money lleva su moneda) y la comparación con el documento al emitir. |

Conclusión: se confirma la recomendación (b). No se encontró motivo para contradecirla; el único matiz es que (b) por sí sola no alcanza con 006 en paralelo si la guarda sigue preguntando por el tipo, de ahí ADR-048. El contrato HTTP no cambia: el warning ya existe en el PATCH de 004.

## Evidencia local y discrepancias

| Fuente | Conclusión y efecto |
|---|---|
| links.go/update.go/Archive | Guarda histórica y tx actual lista para proveedor; integración real de 005 pendiente, no cerrarla con tests sustituidos de 004. |
| project.go | FinanceSnapshot tiene solo Balance y no hay ApplyQuoteApprovalInTx actual; fases financieras bloqueadas. El chequeo de composición de la línea 111 compara `Links` por tipo con NoCommercialLinks; ADR-048 lo reemplaza por cobertura declarada. |
| settings/catalog.go/preferences.go | Dinero/unidades/defaults reales reutilizables; métodos públicos abren tx propia, se necesita frontera InTx para la copia atómica donde corresponda. |
| tenant/logo.go/objectstore | Logo/storage existentes, no publicar key ni copiar log arbitrario del adaptador a 005. |
| authz/contrato de 001/spec 001 | Operador aprueba hoy en el diseño previo; delta explícito requerido por pedido actual. |
| contract.go/Makefile/redocly.yaml | Nuevo 005 no cubierto por make lint ni Documents todavía; lint específico indispensable. |
| specs/006 y 007 aprobadas, ADR-042…047 | Catálogo owner quote/kind quote_approval, protocolo de anulación, ApprovalLedger y INV-20 son diseño aprobado sin código; 005 los consume sin editarlos. 007 §6 recibe la anulación con locks ya tomados y ejecuta Prepare adentro, mientras ADR-043 y 006 §7 piden Prepare antes de locks: tensión resuelta para 005 en DD-15, pendiente de AP-T1. |
| docs/diagramas/27-presupuestos.html | En esta rama ya reemplaza «reimputar» por «anular y recargarlos», pero conserva contenido conceptual anterior sobre la aprobación (anular «revierte su movimiento de cuenta corriente» en vez de anular la operación entera por tombstone, y no menciona el bloqueo por ajustes vigentes); queda como hallazgo pendiente de actualizar. |
| PR #155, rama feat/005-quote-drafts (2026-12-28) | Composición de quote con NoCommercialLinks (R-14); PK `id` con UNIQUE equivalentes en quote_counters, quotes y quote_commands, registradas en data-model; `request_id` ausente 422, alineado en tasks.md. |

## Medición base y verificaciones del diseño

No hay benchmark/PDF/implementación de 005. Ninguna SC ni fase se declara cumplida por estos documentos.

- GOCACHE=/private/tmp/crm-005-design-go-cache make lint: ejecutado por hilo orquestador, **exit 0**, gofmt/vet, golangci-lint 0 issues, sqlc diff y sync-agents --check. Advertencias no fatales de cache de golangci-lint en ~/Library/Caches/golangci-lint por permisos del entorno.
- Redocly de 005 actualizado por estas decisiones: **exit 0**, contrato válido en 82 ms (última ejecución informada por el orquestador). CLI 2.64.0 reutilizada desde /Users/federicodelillo/Documents/Codex/crm-004-web-projects-performance/web/node_modules/.bin/redocly con la configuración web/redocly.yaml de este repo, REDOCLY_TELEMETRY=off y --extends recommended --format=stylish. Un warning info-license (línea 2): no se inventa licencia del proyecto. Sin instalaciones ni cambios a node_modules.
- git diff --check: **exit 0** por hilo orquestador después de las ediciones. La sección aprobada de 004 se conserva sin cambios y ADR-038–041 siguen Status Proposed. Revisión documental independiente de esta ronda en curso; resultado final en el reporte de decisiones.
- Alineación 2026-12-27: make lint, Redocly de 005 y git diff --check deben volver a correrse sobre este cambio; el resultado real se registra en el reporte de la ronda, no se da por hecho aquí.
- Precisión 2026-12-28 (contrato 0.1.3: request_id en QuoteReplace, PUT con QuoteResult, kind replace): Redocly de 005 y git diff --check deben volver a correrse; resultado real en el reporte de la ronda.
- Revisión del PR #155 (2026-12-28): cambio solo de Markdown (plan, tasks, data-model, research, ADR-048 e índice); el contrato no cambia. git diff --check debe correrse sobre este cambio; resultado real en el reporte de la ronda.
- make check no se corre para cerrar fases ni se declara hecho: entrega documental; cada implementación deberá pasarlo con PostgreSQL real y code-reviewer.

## Mantenimiento

Actualizar alternativa/fuente cuando cambie biblioteca/puerto/servicio; repetir verificación primaria de licencia y pin antes de incorporar dependencia. Cambios de P-n vuelven a spec/plan/modelo/contrato/tasks/ADR juntos; aprobar una respuesta no implica aprobar fases ni código. Cambios en el diseño aprobado de 006/007 que toquen ApprovalLedger, catálogo owner/kind, protocolo de anulación o reconciliación vuelven a R-13 (y a DD-15 si cambia dónde corre el Prepare). Cambios en el puerto CommercialLinks de 004, en la composición de vínculos o en qué estados trata el cambio de moneda vuelven a R-14, DD-16 y ADR-048. Resultado final de checks y archivos en /Users/federicodelillo/Documents/Codex/crm-progreso/codex-005-diseno-decisiones-1.md.
