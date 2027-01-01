# Spec: Presupuestos

**Rama funcional**: `005-presupuestos`
**Rama de esta propuesta**: `docs/005-quotes-design`
**Creada**: 2026-09-27
**Estado**: Aprobada (2026-12-28), diseño backend; sin implementación. Alineada el 2026-12-27 con los diseños aprobados de 006 y 007 (2026-12-19).
**Entrada**: Un proyecto puede tener varios presupuestos (versiones o alternativas).
Cada uno tiene ítems con medidas, cantidades y precios, IVA opcional, y genera un PDF
con el logo de la empresa que se envía por WhatsApp o email. Al aprobar uno, se fija
el monto del proyecto.

## Clarificaciones

### Sesión 2026-09-27

- P: ¿El cliente puede aceptar el presupuesto desde el enlace? → R: No. El cliente confirma por WhatsApp o en persona y un usuario registra la aprobación. La propuesta de esta revisión precisa Administrador para esa acción.
- P: ¿Se carga un plan de pagos? → R: Sí, opcional, al aprobar. Vive en el proyecto (ver 004).

### Integración exigida por 004, aprobada el 2026-12-09

Esta anotación incorpora el requisito aprobado de 004 P-3 y revisión 2; **005 continúa Borrador**, sin diseño técnico ni aprobación de sus otros contenidos.

- Primer envío fija el cliente del proyecto. Si es erróneo, cancelar/anular el presupuesto u operación correspondiente con **causa obligatoria**, conservarla y crear otro proyecto para el cliente correcto; vencer/descartar/cancelar el enviado no habilita reasignar cliente del proyecto original.
- Cambio de moneda permitido por 004 (sin vínculos monetarios comprometidos): en la misma transacción y bajo lock de proyecto, actualizar borradores sin convertir sus precios y volver definitivamente no aprobables los enviados/vencidos de la moneda anterior, revocando sus enlaces y preservando el documento/identidad original. Fallo revierte también moneda/historial 004. Volver a moneda anterior no rehabilita el presupuesto.
- El presupuesto que se emite después es nuevo: **sus propias fechas de creación, envío y vencimiento**, sin reutilizar las del anterior. El requisito de FR-010 rige borradores/nuevas emisiones; los documentos enviados anteriores conservan su moneda histórica y quedan no aprobables.
- Aprobar exige que la propuesta siga vigente para la identidad/moneda actual. La excepción que permite aprobar un vencido con confirmación no se aplica a una propuesta invalidada por cambio de moneda. Cancelación/anulación y reemisión deben resolver motivo obligatorio; su modelo, estados y endpoints corresponden al futuro diseño de 005.
- Ese diseño debe probar envío/vencimiento/descarte/cancelación, ida y vuelta de moneda, revocación, nuevo presupuesto con fechas independientes y carrera con aprobación, con rollback de todos los módulos. No se habilita aprobación antes de 004 fase 8 y 007 ni se llama al PUT HTTP de cuotas: integrar ApplyQuoteApprovalInTx en la misma db.Tx (plan 004 §4.7).


### Sesión 2026-12-17

Respuestas del usuario aplicadas al diseño propuesto: **P-1 B, P-2 A, P-3 B, P-4 A y P-5 A**. Estas respuestas están decididas; 005 se aprobó el 2026-12-28 (spec, plan, tareas, contrato y ADR-038–041 Accepted). Primero se diseñan y aprueban 006 y 007; después se vuelve a revisar y aprobar el diseño completo de 005, incluido su núcleo autónomo. Se conserva íntegra la integración aprobada de 004 del 2026-12-09.

- **P-1 — R: B.** Diseñar y aprobar primero 006/007 y volver luego a aprobar el diseño de 005. Los puertos de libro consumidos por 005 son requisitos del consumidor para los diseños de 006/007, **sujetos a ajuste cuando estos se aprueben**. Al volver a 005 se revisarán firmas, datos, errores, idempotencia, fuente base única, cobros/ajustes vigentes, guardas históricas, locks, atomicidad y revisión compartida con 004; también aprobación/anulación, cuotas, contrato, modelo, tareas y ADR afectados. No se inicia implementación de 005 con esta respuesta.
- **P-2 — R: A.** Editar solo borradores; para modificar un enviado se duplica y envía un presupuesto nuevo. Se agrega estado terminal *cancelado* con causa obligatoria, separado de *descartado*. El vencimiento de *enviado* se calcula por el día de la empresa, sin tarea periódica; sigue consultable y solo Administrador puede aprobarlo confirmando explícitamente. Descartar un enviado/vencido exige motivo y cancelar siempre exige causa. Descartar/cancelar e invalidar por moneda revocan el enlace; vencer por sí solo no lo revoca. La revocación administrativa es irreversible para ese documento; para compartir otra propuesta se duplica. Conserva un documento por emisión e historia clara.
  **Aclaración textual del usuario:** «Se podría hacer que copie el presupuesto enviado así no se rehace todo, pero ahí podría cambiar el nuevo». Duplicar un enviado, vencido, descartado, cancelado o invalidado por moneda crea un **borrador nuevo y editable**, copiando todos los ítems, descuento, IVA, condiciones y textos; conserva también la posibilidad de duplicar borradores. Tiene UUID y número correlativo propios, fecha de creación propia y, cuando se envíe, envío y vencimiento propios. Usa la moneda vigente del proyecto; si difiere de la original, copia precios sin conversión y advierte que deben revisarse, igual que los borradores de 004. El original queda intacto. **Corregir un enviado = duplicar → editar → enviar**. La duplicación existente basta: retirar el original sigue siendo una acción explícita con sus permisos y causa, sin agregar una acción combinada.
- **P-3 — R: B.** Cantidad, ancho, alto y longitud con hasta **2 decimales** y hasta **50 ítems**; resto igual a A: m² usa ancho × alto × cantidad; metro lineal usa longitud × cantidad; otras unidades usan cantidad. Cantidad/medidas estrictamente positivas; precio cero permitido; enviar/aprobar exige al menos un ítem y total positivo. Descripción 500 caracteres, título 120, textos generales 2.000 y salida PDF hasta 15 MiB/100 páginas. JSON hasta 65.536 bytes, independiente del máximo de ítems y del conteo de caracteres UTF-8. **El descuento siempre antes del IVA**: porcentual en centésimas de porcentaje o importe en moneda del proyecto, nunca ambos ni mayor al subtotal. Redondeo mitad hacia arriba por ítem a centavos; descuento porcentual e IVA se redondean una vez sobre sus bases; totales suman ítems ya redondeados. Dinero entero sin conversión a float. Se conservan los máximos de valor propuestos; el diseño técnico adapta escala y bordes a dos decimales.
- **P-4 — R: A.** Condiciones de pago opcionales estructuradas con descripción, porcentaje y vencimiento por fecha fija o desplazamiento desde aprobación/entrega; hasta 60 líneas, suma 100 % si se cargan. Son distintas del texto comercial libre de 002. Al aprobar se muestran fechas concretas editables y se envía plan opcional a 004; no se analiza texto ni se guarda cuota antes de aprobar. Si falta fecha de entrega, esa línea necesita fecha explícita. El redondeo por cuota es el de 004 y puede advertir una diferencia de centavos; no se fuerza un residual oculto. Anular sin cobros vigentes imputados revierte solo la operación de aprobación de 007, vuelve a enviado (o vencido derivado), conserva alternativas descartadas, retira el plan vigente conservando su historia y deja la referencia anterior como historia. Ajustes vigentes bloquean la anulación hasta corregirlos; costos no la bloquean. Mantiene coherencia sin dejar ajustes sin una fuente base.
- **P-5 — R: A.** Abrir el cliente de correo con destinatario, asunto y enlace al PDF; permitir descargar el PDF y adjuntarlo manualmente. WhatsApp usa el teléfono principal derivado por 003 y wa.me con mensaje codificado. Enviar registra emisión y disponibilidad del documento; no demuestra que se abrió la app ni que el destinatario lo recibió. Cumple el "PDF adjunto o su enlace" existente sin prometer adjuntos desde mailto.
- **Permisos — decisión confirmada:** el **Operador no puede aprobar presupuestos**; no es un supuesto. El resto de la matriz de ADR-041 sigue como propuesta. El delta correspondiente de spec/contrato/authz de 001 queda pendiente para la implementación coordinada, después de la aprobación del diseño; 001 no se modifica aquí.

### Alineación con 006/007 aprobados (2026-12-27)

006 (caja y base común `Operation`, ADR-042…044) y 007 (cuentas corrientes, ADR-045…047) quedaron aprobados el 2026-12-19. Esta revisión cumple la vuelta a 005 que exigía P-1 B y ajusta el diseño a esos proveedores sin decidir producto nuevo. 005 y ADR-038–041 quedaron aprobados el 2026-12-28. Las respuestas anteriores se conservan íntegras; lo que sigue precisa cómo se cumplen:

- **Aprobar es una sola acción anulable entera.** La deuda del cliente por el total del documento es una única operación común de 006 con dueño *presupuesto* (`quote`, tipo `quote_approval`), que 007 registra como fuente base `approved_quote` del proyecto. Aprobación comercial, alternativas descartadas, deuda, plan opcional de 004 y auditorías se confirman en una sola transacción. 005 no guarda saldo ni monto financiero propio y 004 calcula cuotas sobre el monto que 007 informa para esa operación.
- **Anular la aprobación** se hace solo desde la acción del presupuesto: la ruta común de anulación de operaciones de 006 la rechaza y remite aquí. Anula la operación completa con su motivo (evidencia única de 006), retira el plan de cobros vigente de 004 conservando todas sus versiones y vuelve el presupuesto a enviado (o vencido). Sigue bloqueada mientras exista cualquier cobro vigente imputado al proyecto o cualquier ajuste vigente, aunque el cobrado neto sea cero; costos no bloquean.
- **«Anular y recargar», no «reimputar».** 007 no ofrece reimputar cobros (P-2 A de 007): un cobro imputado por error se anula y, si corresponde, se registra otro cobro a cuenta o en otro proyecto. Ese es el único camino para liberar la guarda de cobros.
- **Respuesta perdida en cualquier comando.** Crear, duplicar, editar el borrador, enviar, descartar, cancelar, revocar, aprobar y anular reconocen su resultado esperando una fila que existía antes del comando (el proyecto) y nunca una que el propio comando crea, como exige INV-20 de 007. Si no se puede probar, el sistema informa resultado desconocido y conserva el mismo pedido para reenviarlo.
- El retiro del plan al anular es un **delta de 004 fase 8** que debe aprobar el usuario junto con este conjunto; sin él la anulación sigue no disponible.

Quedan dos preguntas de producto que esta revisión no decide (ver [Preguntas abiertas](#preguntas-abiertas)).

### Alternativas evaluadas en la propuesta inicial del 2026-12-17

Se conservan las opciones originales y sus recomendaciones como antecedente. Las respuestas de la sesión anterior gobiernan el diseño actualizado; las opciones no elegidas no son límites ni decisiones vigentes. La aprobación global de spec/plan/tasks/ADR sigue pendiente de la vuelta posterior a 006/007.

#### P-1 — ¿Cuándo diseñar 006/007 respecto de la aprobación de 005?

- **A (recomendada)**: revisar ahora el diseño completo de 005, entregar después su núcleo autónomo y diseñar/aprobar 006/007 antes de activar cualquier aprobación financiera. Orden de implementación obligatorio: 006/007 → 004 fase 7 → 004 fase 8 → 005 aprobación. Permite usar presupuestos/PDF sin fabricar un libro.
- **B**: diseñar/aprobar primero 006/007 y volver luego a aprobar el diseño de 005. Reduce incertidumbre de sus puertos, posterga el núcleo comercial.
- **C**: revisar 005–007 como una única entrega coordinada antes de implementar cualquiera. Facilita revisar todo junto, aumenta tamaño y espera.

Las tres respetan la dependencia ya aprobada: ninguna permite aprobar sin 004 fase 8 y 007 reales. Con B elegida, los puertos de libro de 005 son requisitos consumidores para el diseño de 006/007, sujetos explícitamente a ajuste al aprobarlos; su DDL y sus operaciones se deciden en sus propios diseños. No se aprueban 006–010 aquí.

#### P-2 — ¿Cómo se conservan y retiran las propuestas enviadas?

- **A (recomendada)**: editar solo borradores; para modificar un enviado se duplica y envía un presupuesto nuevo. Se agrega estado terminal *cancelado* con causa obligatoria, separado de *descartado*. El vencimiento de *enviado* se calcula por el día de la empresa, sin tarea periódica; sigue consultable y solo Administrador puede aprobarlo confirmando explícitamente. Descartar un enviado/vencido exige motivo y cancelar siempre exige causa. Descartar/cancelar e invalidar por moneda revocan el enlace; vencer por sí solo no lo revoca. La revocación administrativa es irreversible para ese documento; para compartir otra propuesta se duplica. Conserva un documento por emisión e historia clara.
- **B**: permitir editar enviados creando revisiones de documento y enlaces por revisión. Da flexibilidad, suma otro versionado y reglas para elegir qué versión se aprueba.
- **C**: bloquear edición de enviados como A, pero expresar cancelación dentro de *descartado* con un tipo de retiro en vez de un sexto estado. Reduce estados visibles, mezcla decisiones comerciales con correcciones por error.

En todas: primer envío fija históricamente el cliente; cancelación/anulación exige causa; invalidación por moneda es irreversible aun al volver a la anterior y preserva el PDF. Proyecto archivado permite lectura, revocación/cancelación y anulación correctiva, pero no altas, edición, duplicación, envío ni aprobación. Descartar un borrador es una mutación comercial y requiere proyecto activo.

#### P-3 — ¿Qué precisión, límites y reglas comerciales de cálculo se adoptan?

- **A (recomendada)**: cantidad, ancho, alto y longitud con hasta 4 decimales; m² usa ancho × alto × cantidad; metro lineal usa longitud × cantidad; otras unidades usan cantidad. Cantidad/medidas estrictamente positivas; precio cero permitido; enviar/aprobar exige al menos un ítem y total positivo. Hasta 100 ítems, descripción 500 caracteres, título 120, textos generales 2.000 y salida PDF de hasta 15 MiB/100 páginas. El cuerpo JSON conserva el límite de 65.536 bytes. Descuento general antes de IVA, porcentual en centésimas de porcentaje o importe en la moneda del proyecto, nunca ambos ni mayor al subtotal. Redondeo mitad hacia arriba por ítem a centavos; descuento porcentual e IVA se redondean una vez sobre sus bases; totales suman ítems ya redondeados. Evita ambigüedad y permite presupuestos habituales sin punto flotante.
- **B**: cantidades/medidas con 2 decimales y hasta 50 ítems, resto igual a A. Carga más limitada, menor precisión en medidas.
- **C**: precisión de 6 decimales y hasta 300 ítems, resto igual a A. Mayor alcance, requiere revisar límite de cuerpo, memoria, PDF y objetivo de latencia.

Los borradores nuevos empiezan sin descuento, sin IVA y sin condiciones estructuradas de pago. IVA informativo distingue *sin IVA*, 0 %, 10,5 % y 21 %: sin IVA muestra solo total o, si hay descuento, subtotal, descuento y total, nunca neto ni IVA; las otras opciones muestran neto/IVA/total, con subtotal y descuento si lo hay (precisado el 2027-01-01). Catálogo aporta copia editable, nunca una referencia viva al precio; si falta precio o está en otra moneda, se pide precio final. La ayuda de conversión es transitoria y guarda solo el precio resultante, nunca tipo de cambio.

#### P-4 — ¿Cómo se precargan cuotas y qué ocurre al anular la aprobación?

- **A (recomendada)**: condiciones de pago opcionales estructuradas con descripción, porcentaje y vencimiento por fecha fija o desplazamiento desde aprobación/entrega; hasta 60 líneas, suma 100 % si se cargan. Son distintas del texto comercial libre de 002. Al aprobar se muestran fechas concretas editables y se envía plan opcional a 004; no se analiza texto ni se guarda cuota antes de aprobar. Si falta fecha de entrega, esa línea necesita fecha explícita. El redondeo por cuota es el de 004 y puede advertir una diferencia de centavos; no se fuerza un residual oculto. Anular sin cobros vigentes imputados revierte solo la operación de aprobación de 007, vuelve a enviado (o vencido derivado), conserva alternativas descartadas, retira el plan vigente conservando su historia y deja la referencia anterior como historia. Ajustes vigentes bloquean la anulación hasta corregirlos; costos no la bloquean. Mantiene coherencia sin dejar ajustes sin una fuente base.
- **B**: precarga solo descripción/porcentaje; todas las fechas se ingresan al aprobar. Anular conserva el plan informativo vigente sin proyección hasta otra fuente válida; ajustes deben resolverse igual que A. Menos anclajes, mayor carga manual y más estados informativos.
- **C**: mismas condiciones estructuradas que A, pero anular exige retirar manualmente el plan y anular los ajustes antes. Menos efectos del comando, más pasos del usuario.

El bloqueo con cobros y la reversión de la entrada cliente son requisitos existentes, no opciones. Un rechazo de cheque no es una anulación de cobro: un cobro original aún vigente, aunque compensado por rechazo, sigue bloqueando; consultar existencia de cobros vigentes, no saldo neto cero. Anular cada cobro vigente imputado y, si corresponde, recargarlo a cuenta o en otro proyecto («anular y recargar»; 007 no ofrece reimputación) permite anular la aprobación si las demás guardas se cumplen. La política de ajustes/plan de esta pregunta requiere un delta aprobado de la frontera de 004 antes de implementar la fase de anulación; no se modifica su diseño aprobado por esta propuesta.

#### P-5 — ¿Qué alcance tiene el envío por email?

- **A (recomendada)**: abrir el cliente de correo con destinatario, asunto y enlace al PDF; permitir descargar el PDF y adjuntarlo manualmente. WhatsApp usa el teléfono principal derivado por 003 y wa.me con mensaje codificado. Enviar registra emisión y disponibilidad del documento; no demuestra que se abrió la app ni que el destinatario lo recibió. Cumple el "PDF adjunto o su enlace" existente sin prometer adjuntos desde mailto.
- **B**: envío desde el servidor con PDF adjunto mediante outbox y SMTP existentes. Requiere ampliar explícitamente su contrato actual (no soporta adjuntos por estar instalado), retención/reintentos del archivo, estado de entrega y límites; se diseña ese delta antes de implementarlo.
- **C**: descarga y apertura manual del correo, sin mailto precargado; el usuario adjunta el PDF. Menos automatización, más pasos y peor SC-001.

No se presume teléfono de WhatsApp o email cuando 003 no lo tiene: se permite copiar enlace y descargar, y se informa qué canal no está disponible. Revocar un enlace no recupera copias PDF ya descargadas ni adjuntos enviados.

#### Reglas y aceptación del diseño propuesto con las respuestas aplicadas

- **BR-01**: presupuesto y todos sus ítems tienen tenant y moneda coherentes; UUID público independiente del correlativo PR-0001. El correlativo continúa después de PR-9999 y no se reutiliza si fue confirmado; no se promete ausencia de huecos.
- **BR-02**: borrador editable; enviado y documento comercial inmutables. Duplicar borrador/enviado/vencido/descartado/cancelado/invalidado crea un borrador editable con todos los ítems, descuento, IVA, condiciones y textos, otro UUID/número/fecha de creación y moneda actual, sin reutilizar envío/vencimiento ni enlaces. Si cambia la moneda, precios copiados sin conversión con advertencia de revisión. El original no cambia; corregir enviado = duplicar → editar → enviar.
- **BR-03**: estados observables draft/sent/approved/discarded/expired/cancelled; expired deriva de sent y fecha local. Invalidación por cambio de moneda y revocación son propiedades separadas, no estados que rehabiliten una propuesta.
- **BR-04**: cada mutación pide revisión del presupuesto; envío/aprobación piden también revisión del proyecto. request_id distingue reenvío idéntico de otro comando y conserva su resultado confirmado; mismo id con otro actor/cuerpo/plan da conflicto.
- **BR-05**: **Confirmado: el Operador no aprueba; aprobación reservada a Administrador.** El resto de la matriz sigue propuesto: ambos arman, duplican, descartan borradores o enviados, generan PDF, envían y ven precios comerciales; Administrador anula aprobación, cancela con causa o revoca enlaces. Ningún DTO/PDF expone costos, margen, caja ni cuentas de proveedores/empleados/socios. El delta de la fila histórica FR-007, contrato y authz de 001 se aplicará coordinado al implementar el diseño aprobado, según ADR-041 Proposed; 001 no se modifica aquí.
- **BR-06**: aprobación y anulación financieras no están disponibles mientras falten sus proveedores reales; no se confirma una aprobación para crear deuda después ni se usa un mock en producción.
- **BR-07**: una aprobación es exactamente una operación financiera anulable entera; su anulación excluye todos sus efectos de deuda a la vez y no existe anulación parcial ni reimputación. Corregir un cobro mal imputado es anularlo y recargarlo.

Escenarios complementarios propuestos:

| Referencia | Dado / Cuando | Entonces |
|---|---|---|
| US-1.7 | Dos altas concurrentes en una empresa, o repetición de request | Números únicos; repetición idéntica conserva presupuesto; rollback no consume número confirmado. |
| US-1.8 | Ítem lineal, descuento máximo y tres opciones de IVA | Longitud por cantidad y bases/redondeos de P-3 exactos; descuento excesivo se rechaza sin guardar. |
| US-1.9 | Respuesta perdida al crear o duplicar (resultado incierto) | Se reconoce el presupuesto creado o se prueba que no se creó esperando el proyecto, nunca el presupuesto nuevo; reenviar el mismo pedido no crea un segundo número. Sin prueba, resultado desconocido y se conserva el pedido. |
| US-1.10 | Respuesta perdida al guardar la edición de un borrador | Reenviar el mismo pedido devuelve el resultado ya guardado, no un conflicto por revisión vencida; si se prueba que no se guardó, el reenvío lo guarda una sola vez. Sin prueba, resultado desconocido y se conserva el pedido. |
| US-3.6 | Falla render/S3 o cambian revisión/moneda durante envío | Ningún envío/enlace/cliente fijo parcial; documento no referenciado privado se compensa solo con rollback probado. |
| US-3.7 | Enlace sin sesión, inválido, revocado o de otra empresa | Solo PDF del documento autorizado; respuestas indistinguibles 404; ninguna acción de aprobación pública. |
| US-3.8 | Cambia empresa/logo/cliente después de emisión | Descarga del enviado devuelve la misma copia; vista previa de un nuevo borrador usa los datos actuales. |
| US-4.8 | Cambio de moneda con borradores y enviados/vencidos, y vuelta posterior | Borradores recodificados sin conversión; enviados históricos inválidos, enlaces revocados sin rehabilitación. |
| US-4.9 | Error de cliente en enviado/aprobado | Administrador cancela o anula con causa conservada, archiva y crea otro proyecto; jamás reasigna el original. |
| US-4.10 | Con/sin plan, plan previo, replay tras editar cuotas, dos aprobaciones y fallos de escritura/auditoría | Misma db.Tx de 005/007/004; una fuente/deuda y cuotas íntegras; fallo revierte todos; replay no reemplaza cuotas nuevamente. |
| US-4.11 | Sin cobros vigentes, con cobros, con cobro rechazado por cheque, o con cobros anulados y recargados a cuenta | Anular solo bajo las guardas de P-4; no basta collected=0; movimientos históricos íntegros y causa obligatoria. |
| US-4.12 | Ajuste vigente o anulado; anulación pedida por la ruta común de operaciones de 006 | Ajuste vigente bloquea hasta anularlo en 004 y uno anulado no; la ruta común rechaza y remite a la acción del presupuesto, sin efecto. |

Requisitos propuestos adicionales: **FR-012** edición/duplicación y estados según P-2; **FR-013** revisión y solicitudes repetibles; **FR-014** aislamiento del acceso público y revocación; **FR-015** cancelación/anulación con causa e historia; **FR-016** condiciones de pago estructuradas, cuotas de 004 en la misma aprobación; **FR-017** matriz de BR-05 y capacidades explícitas; **FR-018** copia inmutable y envío sin garantía de entrega externa; **FR-019** anulación íntegra de la aprobación (BR-07) con retiro del plan vigente conservando sus versiones, bloqueada por cobros o ajustes vigentes.

Medición propuesta: SC-001 se verifica con cinco ítems y un usuario representativo en celular, incluyendo abrir wa.me, con objetivo <5 min y resultado documentado; no se afirma logrado en diseño. SC-002 se verifica en fase autónoma con 50 ítems y textos distribuidos dentro de 65.536 bytes, logo de 2 MiB y concurrencia 5 sobre el entorno documentado: generación y publicación completas p95 <3 s, incluyendo lectura de logo, render, Put y confirmación. Los topes PDF de 15 MiB/100 páginas siguen independientes del número de ítems; textos, condiciones, logo y paginación deben probarse, sin afirmar que 50 ítems aseguren caber. Desglosar esos tiempos además del total; no excluir etapas para declarar cumplido SC-002. Si no cumple, volver al diseño antes de prometerlo. Lista/ficha objetivo propuesto p95 <500 ms con 10.000 presupuestos/tenant; accesos públicos y secretos no se registran en logs/proxy/analítica.

**Pendientes**: 006/007 ya están diseñados y aprobados (2026-12-19) y esta revisión alinea 005 con ellos. Falta que el usuario apruebe el conjunto 005 y ADR-038–041, el delta de 004 (fase 7: fuente `approved_quote` y vínculos compuestos; fase 8: retiro del plan al anular), el delta defensivo a 007 de la precisión técnica AP-T1 (plan DD-15; el usuario eligió el 2026-12-28 aceptar la excepción, sin cambiar firmas; bloquea la fase 8 hasta implementarlo) y la aplicación coordinada en 001. Quedan las dos preguntas de producto de [Preguntas abiertas](#preguntas-abiertas). La integración 004 aprobada conserva autoridad y no queda sustituida por estas respuestas.

## Escenarios de usuario y pruebas

### Historia 1: Armar un presupuesto (Prioridad: P1)

**Historia propuesta**: Como Operador o Administrador quiero armar una propuesta con medidas y precios para comunicar el costo del trabajo con claridad.

**Por qué esta prioridad**: es la tarea comercial más frecuente y la que más tiempo ahorra.

**Prueba independiente**: armar un presupuesto de 3 ítems desde el celular y ver el total.

**Escenarios de aceptación**:

1. **Dado** un proyecto, **cuando** se crea un presupuesto, **entonces** toma la
   moneda del proyecto y queda en estado *borrador* con numeración correlativa
   (ej. PR-0001).
2. **Dado** un presupuesto, **cuando** se agrega un ítem desde el catálogo, **entonces**
   se copian descripción, unidad y precio de referencia, que luego pueden editarse.
3. **Dado** un presupuesto, **cuando** se agrega un ítem libre, **entonces** se ingresan
   descripción, cantidad, unidad y precio unitario.
4. **Dado** un ítem con unidad m², **cuando** se ingresan ancho y alto (en metros),
   **entonces** la superficie se calcula como ancho × alto × cantidad y el subtotal
   como superficie × precio.
5. **Dado** un ítem del catálogo con precio en otra moneda que la del presupuesto,
   **entonces** el sistema pide un tipo de cambio para convertir el precio sugerido.
   Es solo una ayuda de cálculo: se guarda el precio resultante, no el tipo de cambio.
6. **Dado** un presupuesto, **cuando** se aplica un descuento general (porcentaje o
   importe), **entonces** se descuenta del subtotal.

### Historia 2: IVA informativo (Prioridad: P2)

**Historia propuesta**: Como Operador o Administrador quiero elegir IVA informativo para explicar neto, impuesto y total al cliente.

**Prueba independiente propuesta**: el mismo borrador muestra solo total con sin IVA (con descuento, también subtotal y descuento) y desglose con 0 %, 10,5 % y 21 %; una alícuota ajena se rechaza sin cambiarlo.

**Escenarios de aceptación**:

1. **Dado** un presupuesto, **cuando** se elige alícuota de IVA (0 %, 10,5 %, 21 % o
   "sin IVA"), **entonces** se muestran neto, IVA y total.
2. **Dado** un presupuesto "sin IVA" y sin descuento, **entonces** el PDF solo muestra
   el total; con descuento, porcentual o por importe, muestra subtotal, descuento y
   total, sin líneas de neto ni de IVA.

### Historia 3: PDF y envío por WhatsApp (Prioridad: P1)

**Historia propuesta**: Como Operador o Administrador quiero emitir y compartir el PDF para que el cliente vea una propuesta estable.

**Prueba independiente propuesta**: emitir una propuesta, abrir su PDF sin sesión y revocarlo como Administrador; después del retiro el mismo enlace ya no accede. Un fallo de publicación conserva el borrador.

**Escenarios de aceptación**:

1. **Dado** un presupuesto, **cuando** se genera el PDF, **entonces** incluye logo y
   datos de la empresa, datos del cliente, número y fecha, ítems con medidas,
   totales, condiciones comerciales y fecha de validez.
2. **Dado** un presupuesto, **cuando** se toca "Enviar por WhatsApp", **entonces** se
   abre WhatsApp con el teléfono del cliente y un mensaje con el enlace al PDF.
3. **Dado** un enlace compartido, **entonces** es de solo lectura, difícil de adivinar
   y el Administrador puede revocarlo.
4. **Dado** un presupuesto enviado, **entonces** pasa a estado *enviado* con la fecha de envío.
5. **Dado** un presupuesto, **cuando** se elige "Enviar por email", **entonces** se abre
   el cliente de correo con el PDF adjunto o su enlace.

### Historia 4: Versiones y aprobación (Prioridad: P1)

**Historia propuesta**: Como Administrador quiero registrar la alternativa acordada para fijar deuda y cuotas juntas; como usuario comercial quiero duplicar alternativas para compararlas.

**Prueba independiente propuesta**: con proveedores reales habilitados, aprobar una alternativa y comprobar una sola deuda y plan; fallar una cuota revierte todo. Un Operador recibe rechazo al intentar aprobar. Sin proveedores, la acción queda explícitamente no disponible.

**Escenarios de aceptación**:

1. **Dado** un presupuesto, **cuando** se lo duplica, **entonces** se crea una nueva
   versión editable en *borrador* con todos los ítems, descuento, IVA, condiciones y textos copiados,
   número y fechas propios y moneda vigente, conservando el original intacto. Se admite origen
   enviado, vencido, descartado, cancelado o invalidado por moneda, además de borrador;
   otra moneda conserva precios sin convertir y advierte revisión como 004.
2. **Dado** un proyecto con varios presupuestos, **cuando** un Administrador aprueba uno (permiso confirmado; Operador no puede), **entonces**
   queda *aprobado*, las demás alternativas activas pasan a *descartado*, el monto del proyecto se fija y la
   cuenta corriente del cliente aumenta por el total, todo como una única operación.
3. **Dado** la aprobación, **cuando** el usuario lo desea, **entonces** puede anotar el
   **equivalente de referencia** en la otra moneda (ej. USD 1.000 ≈ ARS 1.200.000).
   Es informativo: no genera movimientos ni se usa para calcular cobros.
   En el mismo paso se puede cargar el **plan de cobros** del proyecto (ver
   [004](../004-proyectos/spec.md)), precargado desde las condiciones comerciales si
   estas indican porcentajes (ej. 50 % seña, 50 % contra entrega).
   *Nota (2026-10-23)*: las condiciones comerciales por defecto de la
   [spec 002](../002-configuracion/spec.md) son texto libre. Las condiciones de pago
   con porcentajes que permiten esta precarga se definen en esta spec.
4. **Dado** un presupuesto aprobado, **entonces** no se puede editar. Para cambiarlo
   se registran adicionales/bonificaciones en el proyecto o se anula la aprobación.
5. **Dado** un presupuesto aprobado sin cobros vigentes imputados al proyecto ni ajustes
   vigentes, **cuando** un Administrador anula la aprobación indicando un motivo,
   **entonces** se anula entera la operación de aprobación (la cuenta corriente vuelve
   a no contar esa deuda), se retira el plan de cobros vigente conservando sus versiones
   y el presupuesto vuelve a *enviado* (o *vencido* si pasó su fecha).
6. **Dado** un presupuesto aprobado con cobros vigentes imputados, **cuando** se intenta
   anular la aprobación, **entonces** el sistema lo impide hasta anular esos cobros
   (y recargarlos a cuenta o en otro proyecto si corresponde); un cobro rechazado por
   cheque sigue vigente y bloquea.
7. **Dado** la aprobación, **entonces** el sistema ofrece mover el proyecto a la
   siguiente etapa.
8. **Dado** un presupuesto aprobado con ajustes vigentes del proyecto, **cuando** se intenta
   anular la aprobación, **entonces** el sistema lo impide hasta anular esos ajustes en el
   proyecto; los costos imputados no la impiden ni se anulan.

### Casos borde

- Un presupuesto vencido (fecha de validez pasada) se marca *vencido*, pero puede
  aprobarse si el Administrador lo confirma (P-2 A decidida), salvo invalidación por cambio de moneda de 004.
- Cambiar los datos de la empresa no altera los PDF ya generados: se guarda una copia
  del PDF al enviarlo.
- Los importes se redondean a 2 decimales por ítem; los totales se calculan sumando
  los ítems ya redondeados.
- Un proyecto dado de alta *en curso* (004) ya tiene su fuente base: se pueden armar y
  enviar presupuestos, pero aprobar uno se rechaza mientras esa fuente esté vigente, y
  anularla archiva el proyecto de forma terminal (007 DD-7). Qué ofrecer en ese caso es
  la pregunta abierta PA-1.
- Una respuesta perdida en cualquier comando se resuelve reenviando el mismo pedido; nunca
  con un pedido nuevo mientras el resultado sea desconocido.

## Requisitos

### Requisitos funcionales

- **FR-001**: El sistema DEBE permitir múltiples presupuestos por proyecto, con estados
  *borrador*, *enviado*, *aprobado*, *descartado*, *vencido* y *cancelado* según P-2 A.
- **FR-002**: El sistema DEBE permitir ítems del catálogo o libres, con descripción,
  cantidad, unidad, ancho, alto y longitud según unidad, precio unitario y subtotal.
  Hasta 50 ítems, cantidad/medidas positivas con hasta 2 decimales según P-3 B.
- **FR-003**: El sistema DEBE calcular automáticamente la superficie para unidades m²
  y la longitud para metro lineal.
- **FR-004**: El sistema DEBE permitir descuento general e IVA opcional; el descuento siempre se aplica antes del IVA, con bases y redondeos de P-3 B.
- **FR-005**: El sistema DEBE generar un PDF con la identidad de la empresa.
- **FR-006**: El sistema DEBE permitir compartir por WhatsApp (enlace `wa.me`) y por email mediante cliente de correo con destinatario, asunto y enlace; permite descargar PDF para adjuntarlo manualmente (P-5 A), sin garantía de entrega.
- **FR-007**: El sistema DEBE permitir un único presupuesto aprobado por proyecto.
- **FR-008**: La aprobación DEBE generar, de forma atómica y como una única operación
  anulable entera, el movimiento en la cuenta corriente del cliente en la moneda del presupuesto.
- **FR-009**: El sistema DEBE permitir duplicar presupuestos a un borrador nuevo editable con copia completa y original intacto según P-2 A; corregir enviado = duplicar → editar → enviar.
- **FR-010**: Los borradores y nuevas emisiones DEBEN usar la moneda del proyecto; los enviados conservan la moneda histórica, y un cambio de moneda los vuelve no aprobables según la integración 004 del 2026-12-09.
- **FR-011**: El sistema DEBE permitir registrar, al aprobar, un equivalente de
  referencia opcional en la otra moneda, sin efecto sobre saldos.

### Entidades clave

- **Presupuesto (Quote)**: número, proyecto, moneda (la del proyecto), estado, fecha, validez, descuento,
  alícuota IVA, condiciones, observaciones, totales.
- **Ítem (QuoteItem)**: descripción, ítem de catálogo de origen (opcional), unidad,
  cantidad, ancho, alto, precio unitario, subtotal, orden.
- **Aprobación (QuoteApproval)**: historia comercial de una aprobación, ligada a una
  única operación común de 006 (dueño presupuesto) cuya deuda lleva 007; no es saldo.

## Criterios de éxito

- **SC-001**: Un presupuesto de 5 ítems se arma y se envía por WhatsApp en menos de
  5 minutos.
- **SC-002**: El PDF se genera en menos de 3 segundos.

## Fuera del alcance propuesto

- Aceptación/firma online del cliente, facturación fiscal, stock e impuestos contables.
- Entrega certificada por WhatsApp/email, automatización de mensajes y cotizaciones externas.
- Editar documentos ya emitidos, trasladar deuda a otro cliente o reactivar una invalidación por moneda.
- Reimputar cobros o anular parcialmente una aprobación: 007 no lo ofrece; se anula y se recarga.
- Diseñar o implementar caja, libro financiero, reportes o cheques de las specs 006–010 dentro de esta propuesta. 006/007 ya están aprobados (2026-12-19); 005 solo consume sus puertos.

## Supuestos

- El PDF no es un comprobante fiscal.
- No hay firma ni aprobación online por parte del cliente en el MVP: la aprobación la
  registra un usuario de la empresa.
- La fecha de la aprobación es el día local de la empresa al confirmarla, sin fecha
  retroactiva (PA-2, decidida el 2026-12-28).

## Decisiones de producto pendientes de la alineación (resueltas el 2026-12-28)

El usuario aceptó las dos propuestas por defecto el 2026-12-28 (**PA-1 A, PA-2 A**). Ya no hay
preguntas de producto abiertas; las alternativas quedan como antecedente. 005 quedó aprobada
el 2026-12-28.

- **PA-1 — Presupuesto en un proyecto dado de alta en curso.** Hoy aprobar se rechaza
  porque el proyecto ya tiene fuente base, y anular esa fuente archiva el proyecto para
  siempre (007 DD-7); en la práctica, un proyecto en curso nunca puede aprobar un
  presupuesto. **Decidido (A, 2026-12-28)**: mantenerlo así; la acción aprobar aparece no
  disponible con su motivo, y si el cliente acepta un trabajo extra se registra un ajuste
  *adicional* en 004. Alternativa: que aprobar en ese caso cree un ajuste adicional en vez
  de una fuente base, lo que exige un delta a 007 y 004.
- **PA-2 — Fecha de la aprobación.** **Decidido (A, 2026-12-28)**: el día local de la empresa al
  confirmar, sin elegir otra; las condiciones «desde aprobación» parten de ese día.
  Alternativa: permitir una fecha anterior (hasta hoy) cuando el cliente aceptó días antes,
  con el mismo límite de fechas que 007 aplica a sus fuentes.
