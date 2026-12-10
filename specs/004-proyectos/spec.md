# Spec: Proyectos

**Rama de diseño**: `docs/004-projects-design` · **Funcionalidad**: `004-proyectos`
**Creada**: 2026-09-27 · **Refinada**: 2026-12-09 · **Estado**: Aprobada (2026-12-09)
**Entrada**: Cada trabajo para un cliente es un proyecto que avanza por las etapas de su empresa. Reúne datos de obra, historial, notas y archivos; cuando existen los módulos financieros, reúne también monto, cobros, cuotas y costos.

El usuario aprobó P-1 a P-6, opción A, con las precisiones de cliente/moneda y versiones de cuotas registradas el 2026-12-09. Spec y plan quedan aprobados. Las guardas de etapas de 002 y de rol cliente de 003 son parte de esa aprobación; su implementación está planificada en 004. Las dependencias 005–010 conservan su aprobación y entrega propias. Este cambio es solo de diseño.

## Glosario funcional

| Término | Significado |
|---|---|
| Proyecto (`Project`) | Un trabajo para un cliente, con número propio por empresa y una moneda. |
| Etapa (`Stage`) | Una etapa configurable de 002. Su tipo es abierto, ganado o perdido; el nombre no determina el tipo. |
| Cerrado | Proyecto en una etapa ganada o perdida. Archivar es una dimensión independiente. |
| Archivado | Proyecto retirado de las listas habituales, conservando su ficha y toda su historia. |
| Monto | Total aprobado o acordado inicialmente, más adicionales menos bonificaciones vigentes. No es dinero en caja. |
| Cobrado | Cobros vigentes imputados al proyecto, incluido lo cobrado previamente al sistema y sus compensaciones. Se expresa en la moneda del proyecto. |
| Saldo pendiente | Monto menos cobrado; puede ser negativo, en cuyo caso el cliente tiene saldo a favor. |
| Plan de cobros | Cuotas esperadas; no crea ni modifica la deuda ni registra cobros. |
| Costo | Imputación en el hecho que lo genera: compra, cargo a empleado o gasto directo; un pago no vuelve a generar costo. |

Los nombres visibles de Proyecto y Cliente se toman de 002; estos identificadores son estables. Ver [glosario general](../../docs/glosario.md).

## Contexto, objetivos y alcance

La empresa necesita responder qué trabajos están pendientes, dónde están sus medidas y cuándo se entregan. 004 debe aportar valor operativo aunque todavía no existan presupuestos o caja. Los importes financieros solo son útiles si coinciden con los movimientos que los originan; crear un saldo propio para adelantar la interfaz produciría dos autoridades incompatibles.

Dentro: alta, ficha, edición, numeración por empresa, búsqueda y filtros, etapa e historial, atraso, archivo/restauración, bitácora y adjuntos privados. Se diseñan también las capacidades propias del proyecto que necesitan 005–007: resumen comercial, ajustes, cuotas, alta en curso y consulta de costos. Sus dependencias están declaradas en P-1 y no se simulan con importes cero.

Fuera: implementar aprobación o versiones de presupuestos (005), cuentas/caja/gastos (006), libros y cobros/compras/cargos (007), importar extractos (008), reportes globales (009), cheques (010), seguimiento por tareas o empleados, calendario, stock, compartir adjuntos públicamente, editar archivos en línea, miniaturas/PDF generados por el servidor y trabajo offline. El frontend tiene diseño propio; este cambio no define pantallas ni crea `ui.md`.

## Clarificaciones

### Sesión 2026-09-27 (se conserva)

- P: ¿Cuándo nace la deuda del cliente? → R: Al aprobar el presupuesto, por el total.
- P: ¿Se acuerda un plan de pagos? → R: Sí, opcional: cuotas con fecha e importe, usadas para la proyección de cobros y para marcar vencidos. No cambia la deuda total.
- P: ¿El margen separa el IVA? → R: No, se calcula con importes totales.
- P: ¿Cómo se cargan los proyectos que ya están en curso al empezar? → R: Como proyecto en curso con monto acordado y cobrado previo, sin mover la caja.

### Sesión 2026-12-09

Aprobadas por el usuario: **P-1 a P-6, opción A**, con las precisiones siguientes. Ya están incorporadas al cuerpo y al diseño técnico; las alternativas evaluadas quedan en [research.md](research.md).

- **P-1 — Tablero primero**: entregar primero ficha, tablero/lista, etapas, fechas, notas y archivos; activar después monto/cobros/ajustes, cuotas y costos con sus dependencias reales. La preparación y el envío de presupuestos pueden llegar antes que su aprobación, que espera al libro y a las cuotas. Una capacidad ausente se informa; nunca se muestra como saldo cero conocido.
- **P-2 — Correcciones libres con protección**: mover a cualquier etapa disponible y reabrir, con historia de quién/cuándo. No retirar ni cambiar el tipo de la etapa actual de ningún proyecto, incluso archivado; sí renombrar, recolorear o reordenar. Una referencia solo histórica no impide retirarla. Cerrar no perdona deuda: se advierte saldo pendiente conocido o información todavía no disponible. Se aprueba la guarda StageUsage de 002.
- **P-3 — Archivo y corrección temprana**: no borrar proyectos; archivar/restaurar preservando historia. Cliente y moneda se corrigen antes de vínculos comprometidos: sin fuente aprobada, apertura en curso, ajustes, cobros, cuotas ni costos. Con solo borradores se conserva esa corrección temprana; cambiar moneda recodifica esos borradores sin convertir precios y avisa que deben revisarse. **Desde el primer presupuesto enviado, el cliente del proyecto queda fijo**, aunque luego venza, se descarte o se cancele. Si era erróneo, cancelar/anular el presupuesto u operación correspondiente con motivo obligatorio, conservar esa causa y la historia, archivar el proyecto y crear otro para el cliente correcto; nunca transferir deuda ni reasignar el enviado. Archivar por sí solo no cancela operaciones ni sustituye ese motivo.
  **La moneda sí puede ajustarse con presupuestos enviados/vencidos** si siguen sin existir los vínculos monetarios anteriores: se guarda historial interno de moneda anterior/nueva, quién/cuándo y motivo obligatorio por cada cambio efectivo. En una sola operación se cambia la moneda, actualizan borradores sin conversión, se vuelven no aprobables los enviados/vencidos previos y se revocan sus enlaces. El documento enviado se conserva con su identidad original; volver a la moneda anterior no lo rehabilita. Se emite un presupuesto nuevo en 005, con sus propias fechas de creación, envío y vencimiento, sin heredar las anteriores. La guarda también conserva hechos monetarios originales aunque estén anulados y versiones de cuotas retiradas: no se relabelan importes ni se diseña una conversión de historia financiera en 004.
  No quitar el rol cliente mientras tenga proyectos no archivados, incluidos cerrados: se aprueba RoleUsage de 003, además de RoleBalances. Archivar el tercero sigue permitido; alta, reasignación, reapertura y restauración exigen cliente activo. Nombre del trabajo obligatorio; dirección, descripción y entrega opcionales, incluso entrega pasada.
- **P-4 — Importes iniciales controlados y cuotas flexibles con versiones**: solo Administrador carga proyectos en curso con monto positivo y cobrado previo entre cero y ese monto, ARS/USD y fecha efectiva; no mueve caja. Corrección por anulación completa con motivo si no hay posteriores vigentes; conserva proyecto archivado. Plan opcional de **1–60 cuotas**, cada una por importe positivo o porcentaje entre **0,01 % y 100,00 %**, con hasta dos decimales (1–10.000 puntos base). Materializar centavos al guardar, mitad hacia arriba; resultado cero se rechaza. Adicionales no recalculan lo acordado; diferencia de suma se advierte y proyección nunca supera saldo real. Cobrado cubre primero fechas más antiguas. **Reemplazar o quitar conserva cada versión anterior en solo lectura**, con fechas/importes originales, autor/fecha de creación y quién/cuándo la reemplazó o retiró; solo el plan vigente alimenta cobertura/proyección. No modifica cobros ni deuda. Equivalente informativo en otra moneda sin cotización persistida.
- **P-5 — Bitácora simple y archivos privados**: notas append-only de hasta 2.000 caracteres; corrección por otra nota. JPEG/PNG/PDF originales privados de hasta 15 MiB (15.728.640 bytes), imágenes hasta 12.000 px por lado y 40 millones de píxeles. Ambos roles leen; autor o Administrador retira archivos. Cerrado admite contenido; archivado solo consulta y retiro de adjuntos, requiere restaurar para agregar. Datos de cámara/ubicación pueden seguir en originales; PDF descargable, sin promesa de antivirus. Comprobantes financieros en secciones protegidas. Cuotas por cantidad, cargas simultáneas y tiempos nuevos se revisan ante uso o límites concretos del alojamiento.
- **P-6 — Detalle comercial completo al Operador, solo lectura**: concepto, importe, fecha, autor, estado y motivo de anulación de adicionales/bonificaciones. Crear/anular sigue reservado al Administrador. El texto escrito se comparte con Operador sin clasificación automática; no concede costos, sueldos, caja, proveedores ni margen.

Texto del usuario que precisa P-3: «El cliente no se puede modificar, si hubo error de cliente se anula o se cancela indicando la causa. La moneda si se podría ajustar y cada cambio se puede dejar una especie de historial (para la empresa de cada cambio) además el nuevo presupuesto tendrá que tener su fecha de creado, fecha de enviado y fecha de vencimiento del mismo».

La precisión se aplica al caso de presupuestos enviados observado en revisión 2; antes de enviados se conserva P-3 A. Las fechas, cancelación/anulación y reemisión de presupuestos son un requisito de integración para el borrador de 005; no se diseña ni aprueba esa spec aquí.

## Escenarios de usuario y pruebas

### Historia 1: Crear, consultar y seguir trabajos (Prioridad P1)

**Como** Administrador u Operador **quiero** registrar y encontrar un trabajo para un cliente **para** seguir su entrega.
**Por qué**: es la unidad central, usable antes de presupuestos y finanzas.
**Prueba independiente**: crear cliente en 003, alta de proyecto, buscarlo, cambiar etapa y consultar historial por API sin módulos 005–010.

1. **Dado** cliente y rol cliente activos, **cuando** se crea proyecto con nombre, cliente y moneda ARS/USD, y opcionales dirección, fecha y descripción, **entonces** recibe un número correlativo por empresa (P-0001, sin reutilizar números confirmados) y la primera etapa activa de 002. No se elige una etapa inicial arbitraria.
2. **Dado** un proyecto, **cuando** se corrigen sus datos permitidos, **entonces** quedan guardados y auditados; una edición concurrente sobre una versión vieja se rechaza sin sobrescribir la otra.
3. **Dado** un proyecto activo, **cuando** se mueve a otra etapa activa, **entonces** queda historia con origen/destino, usuario y fecha. Repetir su etapa actual no crea historia ni auditoría.
4. **Dado** la lista, **cuando** se filtra por cliente, etapa, abierto/cerrado, archivado o atraso y se busca por nombre/número/dirección, **entonces** se ven resultados paginados. Cada etapa se puede consultar por separado para agrupar sin descargar toda la empresa.
5. **Dado** fecha de entrega anterior al día de la empresa y etapa abierta, **cuando** se consulta, **entonces** aparece atrasado. El día de entrega no está atrasado; cerrado o archivado no se destaca como atraso operativo.
6. **Dado** un cliente archivado, ajeno o con rol retirado, **cuando** se intenta un alta/reasignación, **entonces** no se crea nada y no se revela información de otra empresa.
7. **Dado** una etapa en uso, **cuando** se intenta eliminarla o cambiar su tipo en 002, **entonces** se impide con aviso; renombrar/reordenar no mueve proyectos ni cambia sus historiales.
8. **Dado** la ficha de un cliente de 003, **cuando** se solicitan sus proyectos, **entonces** se obtiene la misma lista filtrada por cliente; no se incrustan saldos ni costos en la respuesta de terceros.

9. **Dado** un proyecto con presupuesto enviado o vencido, **cuando** se intenta cambiar cliente, **entonces** se rechaza aun si fue descartado/cancelado; la corrección requiere cancelar/anular lo correspondiente con motivo y crear otro proyecto.
10. **Dado** presupuesto enviado/vencido sin vínculos monetarios comprometidos, **cuando** se cambia moneda con motivo, **entonces** quedan historia interna e invalidación de aprobación/revocación de enlaces en una operación; un fallo revierte todo. El nuevo presupuesto tiene fechas propias y volver a la moneda anterior no rehabilita el viejo.

### Historia 2: Monto, cobros, saldo y ajustes (Prioridad P1; requiere 007, y 005 para importes de presupuesto aprobado)

**Como** usuario con permiso de saldos **quiero** consultar lo acordado y lo cobrado **para** saber cuánto falta.
**Por qué**: es la primera pregunta comercial, pero debe responder el libro real.
**Prueba independiente**: con adaptadores de los módulos dependientes aprobados, aprobar un presupuesto, registrar un adicional y un cobro, y comparar resumen y movimientos; sin adaptadores, verificar rechazo explícito sin escritura.

1. **Dado** que falta una dependencia, **cuando** se consulta una capacidad monetaria, **entonces** se informa no disponible; la ficha operativa funciona y no presenta cero como un saldo conocido.
2. **Dado** el núcleo financiero activo y ningún presupuesto aprobado ni alta en curso, **entonces** monto/cobrado/saldo son cero en la moneda del proyecto y no se genera deuda por crear el trabajo.
3. **Dado** aprobación de un presupuesto en 005, **cuando** se incluye un plan de cobros opcional en ese mismo paso, **entonces** presupuesto aprobado, deuda del cliente, monto y cuotas se guardan en una sola operación: si falla cualquiera, no queda ninguno de esos cambios. Los porcentajes se calculan sobre el monto que se aprueba. Repetir la misma aprobación no duplica deuda ni reemplaza de nuevo las cuotas. Solo hay una fuente comercial base vigente.
4. **Dado** un proyecto con monto base, **cuando** quien tiene permiso de operaciones financieras registra adicional o bonificación con descripción e importe positivo, **entonces** se ajustan monto y cuenta corriente juntos; una bonificación no puede dejar monto negativo.
5. **Dado** cobros en cualquier moneda, **entonces** el resumen presenta monto, cobrado y saldo en moneda del proyecto y el detalle autorizado con ambos importes originales. El equivalente de referencia se muestra aparte y no calcula cobros.
6. **Dado** cobrado mayor que monto, **entonces** el saldo es negativo y el lenguaje es saldo a favor; no se recorta a cero. Con monto cero el porcentaje cobrado no se calcula.
7. **Dado** saldo positivo, **cuando** se cierra como ganado, **entonces** se advierte sin bloquear. Pasar a perdido conserva la deuda y ofrece la corrección financiera autorizada, sin hacerla automáticamente.
8. **Dado** un Operador, **cuando** consulta adicionales y bonificaciones, **entonces** ve concepto, importe, fecha, autor, estado y motivo de anulación comercial según P-6 A; no puede crearlos ni anularlos y no recibe costos, sueldos ni información de caja.
9. **Dado** un ajuste erróneo, **cuando** Administrador lo anula con motivo, **entonces** se revierten juntos sus efectos sin borrar ni editar importes originales; la regla de monto no negativo se verifica sobre el resultado.

### Historia 3: Plan de cobros (Prioridad P2; depende de monto y cobros reales)

**Como** usuario que gestiona proyectos **quiero** acordar cuotas **para** prever vencimientos sin crear otra deuda.
**Por qué**: un saldo total no explica cuándo se espera cobrarlo.
**Prueba independiente**: guardar dos cuotas, aplicar cobrado neto desde el proveedor del libro y verificar estados y advertencia de diferencia sin movimientos nuevos.

1. **Dado** monto base vigente mayor que cero, **cuando** se guarda opcionalmente un plan con 1–60 cuotas, **entonces** quedan fecha e importe en moneda del proyecto; cada porcentaje se convierte a centavos sobre el monto vigente al guardar, no se reevalúa después.
2. **Dado** cobros vigentes netos, incluido cobrado previo, **entonces** se aplican primero a la fecha más antigua y, ante empate, al orden del plan. Una cuota cubierta es pagada; con cobertura parcial es parcial; sin cobertura es pendiente; parcial o pendiente con fecha anterior a hoy es vencida y conserva el importe cubierto.
3. **Dado** que se anula un cobro o se rechaza un cheque en 010, **cuando** cambia el cobrado efectivo, **entonces** se recalculan cuotas; el cobro original no se borra ni el plan inventa una nueva aplicación persistida.
4. **Dado** suma distinta del monto, **entonces** se advierte la diferencia con signo. Se proyecta solo saldo real pendiente: nunca dos veces el cobrado ni más que ese saldo. Con exceso de cuotas se limita la proyección al saldo, siguiendo el mismo orden.
5. **Dado** cambio de importe por ajuste, **entonces** las cuotas conservan sus centavos y aparece la diferencia. Al reemplazar o quitar el plan, los cobros y la deuda no cambian; la versión anterior se conserva en solo lectura con sus cuotas originales y quién/cuándo la reemplazó o retiró.
6. **Dado** cuota vacía, porcentaje fuera de 0,01–100,00 % o con más de dos decimales, cero, moneda distinta, suma desbordada o edición concurrente, **entonces** se rechaza íntegramente el plan sin perder el anterior.
7. **Dado** 009, **entonces** consume proyecciones y vencidos por interfaz del proyecto, sin duplicar estas reglas ni crear movimientos.

### Historia 4: Alta de proyectos en curso (Prioridad P1; depende de 007)

**Como** Administrador **quiero** cargar un trabajo iniciado antes del sistema **para** migrar su saldo sin volver a ingresar dinero.
**Por qué**: la empresa comienza con trabajos y señas ya existentes.
**Prueba independiente**: alta con monto y cobrado previo, comprobar movimientos de cliente y que no cambió ninguna cuenta de dinero.

1. **Dado** Administrador y núcleo disponible, **cuando** da de alta en curso con datos normales, monto positivo, cobrado previo y fecha efectiva, **entonces** crea proyecto en etapa inicial y una operación con movimiento cliente positivo por el monto y negativo por lo ya cobrado (sin movimiento cero), en la moneda del proyecto, todo en una transacción.
2. **Dado** lo anterior, **entonces** no hay presupuesto ficticio ni movimiento de caja. El saldo inicial general de ese cliente en 007 excluye esa misma deuda para no migrarla dos veces.
3. **Dado** un Operador, **cuando** intenta el alta en curso o anularla, **entonces** recibe denegación antes de consultar recursos.
4. **Dado** falla del segundo movimiento o auditoría, **entonces** no queda ni proyecto ni movimiento inicial parcial. Reenviar el mismo identificador de solicitud no duplica el alta.
5. **Dado** error en el alta inicial sin operaciones posteriores, **cuando** Administrador la anula con motivo, **entonces** se anulan ambos efectos y se archiva el proyecto. Con aprobación, ajustes, cobros o costos posteriores se bloquea hasta corregirlos por sus casos de uso; no se convierte en alta normal silenciosamente.

### Historia 5: Costos y margen (Prioridad P2; depende de 006/007)

**Como** Administrador **quiero** conocer los costos de un trabajo **para** evaluar su resultado.
**Por qué**: pagar una compra y comprar son hechos distintos; contar ambos duplica el costo.
**Prueba independiente**: imputar una compra, un cargo y un gasto; pagar la compra y verificar que no aumentó el costo.

1. **Dado** fuentes disponibles, **cuando** Administrador consulta, **entonces** ve costos vigentes por fuente y categoría, agrupados por moneda. Anulados no suman; pago de proveedor/empleado no suma costo nuevamente.
2. **Dado** costos solo en moneda del proyecto, **entonces** margen es monto menos costos; con monto cero el porcentaje es nulo. Se admiten márgenes negativos.
3. **Dado** costos de otra moneda, **entonces** no se suman entre monedas. Un consolidado requiere dos importes de referencia de consulta, uno ARS y otro USD; su razón solo se usa durante esa consulta, sin persistir ni registrar en logs.
4. **Dado** Operador, **cuando** pide costos/margen directamente o desde la ficha, **entonces** no obtiene ni costos, ni categorías/proveedores/empleados, ni totales, ni margen. La API responde denegación antes de buscar el proyecto.
5. **Dado** que falta una fuente requerida, **entonces** la consulta no presenta un costo parcial como total conocido: informa no disponible.

### Historia 6: Bitácora y adjuntos (Prioridad P2)

**Como** Administrador u Operador **quiero** guardar notas, fotos y planos **para** tener el contexto del trabajo en obra.
**Por qué**: evita repartir medidas entre conversaciones y carpetas personales.
**Prueba independiente**: agregar una nota y un JPEG/PDF, descargar con sesión y retirar el archivo como autor; una empresa ajena no los ve.

1. **Dado** un proyecto no archivado, **cuando** se agrega una nota válida, **entonces** aparece con autor y fecha, más reciente primero; conserva al autor aunque luego se desactive su usuario.
2. **Dado** un archivo válido, **cuando** se sube desde cámara o selector, **entonces** se guarda privado y se devuelve una referencia autenticada, sin URL pública de S3 ni clave del bucket.
3. **Dado** archivo fuera de tipo, tamaño o dimensiones admitidos, cuerpo multipart malformado o imagen inválida, **entonces** se rechaza antes de publicar una referencia. El nombre/extensión del usuario no determinan el tipo.
4. **Dado** adjunto, **cuando** autor o Administrador lo retira, **entonces** desaparece del acceso normal y queda auditoría. Otro Operador no puede retirarlo. Un fallo de borrado físico no vuelve a publicar la referencia. El Administrador puede consultar los retirados y reintentar su limpieza por el mismo identificador.
5. **Dado** que S3 falla, **entonces** las notas y datos del proyecto siguen funcionando; subir/descargar informa error recuperable. Una confirmación de base incierta nunca provoca borrar un objeto que podría estar referenciado.
6. **Dado** archivo de otra empresa o retirado, **cuando** se solicita su contenido incluso con caché coincidente, **entonces** no se sirven bytes ni se confirma su existencia.

### Historia 7: Archivo y restauración (Prioridad P2)

**Como** usuario que gestiona proyectos **quiero** retirar trabajos de mis listas **para** mantener orden sin perder historia.
**Por qué**: un trabajo retirado puede seguir debiéndose y debe poder auditarse.
**Prueba independiente**: archivar proyecto con notas, buscarlo incluyendo archivados y restaurarlo sin perder número ni historia.

1. **Dado** un proyecto, **cuando** se archiva, **entonces** conserva etapa, monto, saldos, costos, cuotas, notas y archivos; no se borran ni anulan movimientos.
2. **Dado** un archivado, **entonces** se consulta pero no se edita ni recibe notas/archivos/ajustes/planes nuevos; las correcciones financieras/anulaciones siguen en el módulo propietario. Solo se permite retirar adjuntos por autor/Administrador y anular el alta inicial por Administrador.
3. **Dado** cliente activo con rol cliente activo, **cuando** se restaura, **entonces** vuelve a sus listas; si no, se pide resolver primero el cliente. Archivar/restaurar repetido no duplica auditoría.

## Reglas de negocio

| Regla | Definición |
|---|---|
| BR-01 | Todo dato y toda operación pertenece a exactamente una empresa. Un identificador ajeno nunca permite leer ni cambiar referencias. |
| BR-02 | Número de proyecto secuencial por empresa, independiente de UUID público; no se reutiliza tras archivo/anulación. Un fallo con rollback puede liberar un número nunca confirmado. |
| BR-03 | Etapa inicial es la primera abierta de 002; cerrado depende del tipo, no del nombre. Cierre y archivo no producen efectos financieros. |
| BR-04 | Solo cliente no archivado y rol cliente activo para nuevas asignaciones; las referencias históricas sobreviven a su retiro. |
| BR-05 | Moneda del proyecto explícita; monto/saldo/cobrado en esa moneda; importes en otra se muestran con su propia moneda. Ningún tipo de cambio persistido. |
| BR-06 | Aprobar, ajustar y dar de alta en curso modifican cuenta corriente en la misma transacción que el hecho; nunca duplican libros. Los movimientos originales no se editan ni borran. |
| BR-07 | Plan de cobros informativo y opcional; aplicación/proyección derivadas de cobrado neto vigente, sin movimientos ni intereses. |
| BR-08 | Operador gestiona proyectos y consulta saldos de clientes, pero no costos/margen/caja/cuentas de proveedores/empleados/socios. Crear o anular ajustes y el alta inicial son operaciones financieras de Administrador; el detalle comercial de ajustes se comparte con Operador según P-6 A. |
| BR-09 | Toda mutación con efecto registra autor/fecha en auditoría; ninguna repetición sin efecto agrega historia. |
| BR-10 | Una capacidad no instalada se distingue de cero y de una falla transitoria. No confirma una operación que no puede completar. |

## Requisitos funcionales

- **FR-001**: Alta de proyecto con nombre de 1–120 caracteres, cliente y moneda obligatorios; dirección opcional hasta 300, descripción hasta 2.000 y fecha de entrega opcional, incluso pasada. Correcciones según P-3.
- **FR-002**: Etapa actual e historial inmutable; control de etapas en uso de P-2.
- **FR-003**: Monto derivado de fuente comercial vigente y ajustes, con equivalente de referencia opcional sin efecto financiero.
- **FR-004**: Cobrado/saldo derivados del libro real, con ambos importes en cobros entre monedas y disponibilidad explícita.
- **FR-005**: Costos/margen solo Administrador, agrupados por moneda y consolidados solo con referencia transitoria.
- **FR-006**: Notas y adjuntos con límites, autorización y retiro auditado de P-5.
- **FR-007**: Lista paginada agrupable por etapa con búsqueda y filtros; atraso según fecha local de empresa.
- **FR-008**: Número correlativo por empresa sin reutilización confirmada.
- **FR-009**: Plan opcional versionado, con consulta del historial completo en solo lectura y cuotas, aplicación por fecha, vencidos y advertencia por diferencia; puede guardarse junto con la aprobación de presupuesto en una operación atómica, además de editarse después desde el proyecto.
- **FR-010**: Alta en curso y su anulación segura, sin caja, solo Administrador.
- **FR-011**: Archivo/restauración sin borrado físico ni efectos sobre el dinero.
- **FR-012**: Aislamiento y permisos comprobados también en API directa; datos personales y archivos excluidos de logs.
- **FR-013**: Edición concurrente detectada y solicitudes de creación identificadas para evitar duplicados por reenvío.
- **FR-014**: La ficha del cliente de 003 puede consultar sus proyectos por el mismo filtro autorizado.
- **FR-015**: Lectura del detalle comercial de ajustes para Operador según P-6; creación y anulación solo Administrador, sin acceso a costos, caja o margen.
- **FR-016**: Historial interno consultable de cambios efectivos de moneda, con anterior/nueva, autor, fecha y motivo; cliente fijo desde primer envío y no aprobación de propuestas anteriores según P-3.

## Requisitos no funcionales

Son objetivos para verificar al implementar, no mediciones de este diseño. Se toma primero una medición base con datos sintéticos representativos: una empresa con 100 proyectos (abiertos, cerrados y archivados), 1.000 notas/cambios repartidos y lista de 20. Es una muestra de trabajo inicial propuesta, no una cuota de producto. 003 sirve de referencia de búsqueda con 10.000 terceros; esa cantidad no prueba que una pyme tenga 10.000 proyectos ni obliga a copiar su escala. Se amplía el ensayo solo si el uso esperado o esta medición lo justifican.

- **NFR-001**: una única sesión base secuencial con PostgreSQL real, un usuario y entorno registrado: 20 solicitudes de calentamiento excluidas y 200 muestras medidas por operación (lista/búsqueda, ficha y cambio de etapa; 600 medidas). Al activar finanzas, medir solo esa consulta con otras 20 de calentamiento y 200 medidas; no repetir la operativa ya verificada sin cambios. p95 por rango más cercano (posición 190 de 200 ordenadas), sin mezclar operaciones. Objetivos p95 ≤ 300 ms operativo y ≤ 500 ms financiero, excluyendo archivos; registrar cantidad y latencias por operación, p95 observado y datos/entorno. Cierre: cumplir esas metas en la sesión; si fallan, diagnosticar/corregir y repetir lo afectado. No demuestra capacidad sostenida. Ampliar solo si el uso previsto o la medición lo justifica.
- **NFR-002**: carga segura de JPEG/PNG/PDF de hasta 15 MiB, body hasta archivo + 64 KiB, dimensiones de imágenes de P-5 y lectura acotada sin decodificar píxeles. Cancelar con el contexto del pedido y los tiempos máximos ya configurados en servidor/despliegue; no retener conexión de base durante transferencia. Verificar un archivo del límite y uno excedido. No se agregan cuotas de archivos, de cargas simultáneas ni presupuesto fijo de transferencia en 004; se revisan con uso o límites concretos del alojamiento.
- **NFR-003**: 100 % de rutas cubiertas por contrato y barridos de aislamiento/permisos; ninguna escritura parcial ante fallas inyectadas y ninguna fuga en canarios de logs.
- **NFR-004**: notas, historial y metadatos conservados mientras exista la empresa; archivos retirados dejan de estar accesibles al confirmar el retiro. Limpieza física fallida se alerta/reintenta operativamente dentro de 7 días; retención legal/backup y disponibilidad/RPO/RTO de hosting siguen en operación de 001, sin promesa nueva de SLA en 004.

## Casos borde

- Dos altas del mismo tenant reciben números distintos; la misma solicitud reenviada conserva el resultado. Tenants distintos pueden tener P-0001.
- Dos cambios de etapa desde la misma revisión: uno confirma y otro recibe conflicto; no hay historia fantasma.
- Fin de mes, UTC contra día local, entrega hoy, fecha sin hora y sin fecha.
- Cambiar configuración mientras se crea/mueve un proyecto; quitar rol/archivar cliente mientras se asigna; dos reemplazos de plan simultáneos.
- Cero monto conocido frente a información financiera no disponible; cobrado superior al monto; bonificación excesiva; desbordes de sumas y porcentajes; moneda distinta.
- Subida válida con falla de auditoría, cancelación, confirmación incierta, objeto ausente, reenvío, límite exacto y retiro concurrente con descarga.
- Un Operador no puede inferir costos por filtros, contadores, errores, exportaciones o campos presentes en JSON.

## Entidades clave

`Project`, `ProjectCurrencyChange`, `StageChange`, `Note`, `Attachment`, `ProjectAdjustment`, `PaymentSchedule`, `PaymentScheduleItem`; `Stage` y `PartyRole` son de 002/003. Libro, operación financiera y fuentes de costo son de 006/007, no tablas duplicadas de 004. Detalle en [data-model.md](data-model.md).

## Criterios de éxito

- **SC-001**: el dueño responde cuánto falta cobrar de un trabajo en ≤ 10 s desde celular, cuando 007 está activo; prueba de tarea con primer cliente y comparación con libro. En entrega autónoma identifica etapa/entrega del trabajo en ≤ 10 s; se reportan ambos resultados por separado.
- **SC-002**: margen coincide exactamente con monto y costos vigentes por moneda en los escenarios de integración, sin planillas; se verifica después de 006/007 y nunca se declara cumplido con un proveedor vacío.
- **SC-003**: crear, buscar y mover un proyecto funciona sin 005–010, con dos tenants y ambos roles; cero cruces en barridos automatizados.
- **SC-004**: archivo válido de límite se sirve solo a su empresa; tipos/límites indebidos y retiro ajeno siempre se rechazan; ningún costo llega al Operador en la captura JSON/logs.

## Supuestos y aprobación

P-1 a P-6 están resueltas y el diseño backend queda aprobado el 2026-12-09, incluidos ADR-034/035/036 y guardas de integración de 002/003. No quedan preguntas de producto bloqueantes. ARS/USD y roles siguen las specs aprobadas; no hay offline, enlaces públicos de adjuntos ni miniaturas. Muestra y metas de latencia son objetivos futuros, no resultados medidos en este cambio. Implementación por fases según tasks.md; las dependencias conservan sus aprobaciones propias. Checkpoint documental del 2026-12-09: Redocly sin errores (1 aviso `info-license`, igual que 003), `make lint` y `git diff --check` en verde.
