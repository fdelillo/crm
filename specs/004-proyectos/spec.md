# Spec: Proyectos

**Rama de diseño**: `docs/004-projects-design` · **Funcionalidad**: `004-proyectos`
**Creada**: 2026-09-27 · **Refinada**: 2026-12-09 · **Estado**: Propuesta, pendiente de aprobación
**Entrada**: Cada trabajo para un cliente es un proyecto que avanza por las etapas de su empresa. Reúne datos de obra, historial, notas y archivos; cuando existen los módulos financieros, reúne también monto, cobros, cuotas y costos.

Este documento y sus artefactos técnicos son una propuesta revisable. Las recomendaciones P-1 a P-6 permiten completar el diseño; **no son decisiones aprobadas ni autorización para implementar**. No cambian las specs aprobadas de 001–003. El plan identifica los cambios de integración que requieren aprobación y una fase propia.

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

### Propuesta 2026-12-09 — seis decisiones de producto pendientes

Cada pregunta se puede responder por separado con A, B, C o una variante. El diseño usa provisionalmente las seis opciones A para poder revisarlas; ninguna está aprobada.

**P-1 — Qué podrá usar primero la empresa.** ¿Preferís empezar pronto a organizar los trabajos o esperar a tener también el seguimiento del dinero?

[NEEDS CLARIFICATION: P-1 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Tablero primero (recomendada):** empezar con tablero, ficha de cada trabajo, etapas, fechas de entrega, notas, fotos y planos. Los presupuestos se podrán preparar y enviar al entregar esa función; su aprobación y los montos, cobros y saldos llegarán cuando esté listo el registro del dinero. Las cuotas y los costos se sumarán después de sus funciones necesarias. Mientras tanto se indicará que esos importes todavía no están disponibles. Consecuencia: la empresa ordena sus trabajos antes, pero durante un tiempo sigue consultando el dinero por fuera del sistema.
- **B — Todo junto:** esperar a que estén listos proyectos, presupuestos, cobros, saldos, cuotas y costos antes de empezar a usar proyectos. Consecuencia: el primer uso llega más tarde y la revisión inicial es mayor, pero no habrá una etapa de trabajo con la información repartida.
- **C — Dinero primero:** priorizar cuentas y cobros; luego entregar proyectos ya conectados al dinero, y agregar presupuestos y costos al completarlos. Consecuencia: se empieza antes a registrar dinero, pero el tablero, las notas y los planos de los trabajos se postergan.

**Recomendada: A**, porque permite resolver pronto el desorden de trabajos y archivos sin mostrar saldos inventados. Como consecuencia técnica, se conserva un documento de Proyectos con entregas sucesivas: primero lo operativo, después el registro del dinero y los cobros, luego las cuotas; la aprobación de presupuestos espera a esas piezas. B requiere coordinar una entrega conjunta; C cambia el orden de construcción.

**P-2 — Etapas y trabajos cerrados.** Una etapa es un paso del trabajo, como “En producción” o “Finalizado”. ¿Cómo querés corregir etapas y reabrir trabajos?

[NEEDS CLARIFICATION: P-2 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Correcciones libres con protección de los trabajos (recomendada):** permitir mover un trabajo a cualquier etapa disponible y reabrirlo, guardando quién hizo el cambio y cuándo. Una etapa que algún trabajo tiene actualmente, incluso archivado, se puede renombrar, recolorear o reordenar, pero no quitar ni cambiar de abierta a ganada o perdida. Las etapas que solo aparecen en la historia sí se pueden retirar. Consecuencia: para quitar una etapa primero hay que mover sus trabajos; cambiar su nombre nunca reescribe la historia. Cerrar no perdona deuda: si se conoce un saldo pendiente se advierte, y si todavía no se conoce se informa.
- **B — Traslado al quitar una etapa:** permitir quitar una etapa ocupada eligiendo otra a la que se moverán todos sus trabajos; mantener la reapertura y la deuda independiente del cierre. Consecuencia: limpiar etapas requiere menos pasos, pero una sola acción mueve muchos trabajos y debe dejar historia de cada uno.
- **C — Cierres definitivos:** no permitir reabrir un trabajo ganado o perdido ni cambiar la configuración de etapas usadas. Consecuencia: se reduce el riesgo de cambios posteriores, pero una clasificación equivocada exige intervención para corregirla; la deuda igualmente se conserva.

**Recomendada: A**, porque permite corregir errores habituales de una empresa chica y evita que un cambio de configuración cierre o reclasifique trabajos sin querer. Agrega un control de etapas en uso que hoy no existe.

**P-3 — Retirar trabajos y corregir cliente o moneda.** ¿Qué debe pasar cuando se cargó un trabajo por error o se eligió mal su cliente o su moneda?

[NEEDS CLARIFICATION: P-3 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Archivar y corregir temprano (recomendada):** retirar trabajos de las listas archivándolos, sin borrarlos; se podrán restaurar conservando su historia. Permitir cambiar cliente o moneda mientras no haya presupuesto aprobado, importe inicial de un trabajo en curso, adicionales, bonificaciones, cobros, cuotas ni costos. Si solo hay presupuestos borrador, cambiar su moneda sin convertir los precios y avisar que deben revisarse. Consecuencia: se corrigen errores antes de comprometer importes; después hay que anular o corregir las operaciones correspondientes. No se puede quitar a una persona su condición de cliente mientras tenga trabajos sin archivar, aunque estén cerrados. Archivar ese contacto sigue permitido; crear, reasignar, reabrir o restaurar trabajos exige primero tener al cliente activo.
- **B — Borrar los trabajos sin historia:** permitir borrar un trabajo mientras nada más lo use; archivar los demás. Agregar un procedimiento para cambiar de cliente después de aprobar, trasladando lo que debe. Consecuencia: se limpian altas equivocadas, pero hay dos formas de retirar trabajos y un nuevo procedimiento para transferir deuda.
- **C — Cliente y moneda fijos desde el alta:** archivar sin borrar, pero nunca permitir cambiar cliente o moneda; tampoco quitar la condición de cliente si alguna vez tuvo un trabajo. Consecuencia: las reglas son más rígidas y un error inicial obliga a archivar y cargar otro trabajo.

**Recomendada: A**, porque conserva la historia y permite corregir errores antes de afectar dinero. El trabajo tendrá nombre obligatorio y dirección, entrega y descripción opcionales; se podrá indicar una entrega pasada para registrar atrasos reales. El control para quitar la condición de cliente es un cambio propuesto respecto de la agenda actual.

**P-4 — Trabajos ya empezados y cuotas.** Al empezar a usar el sistema, ¿cómo querés cargar el importe acordado y lo cobrado antes, y cómo acordar las cuotas futuras?

[NEEDS CLARIFICATION: P-4 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Importes iniciales controlados y cuotas flexibles (recomendada):** solo el Administrador carga un trabajo en curso con importe acordado mayor que cero y cobrado previo entre cero y ese importe, en pesos o dólares, con la fecha a la que corresponden esos importes. Esto informa lo que resta cobrar sin volver a ingresar dinero a caja. Para corregir esos importes se anula la carga completa, con motivo, si no tiene operaciones posteriores vigentes; se conserva el trabajo archivado. Acordar entre 1 y 60 cuotas con fecha e importe, o porcentaje con hasta dos decimales. El porcentaje se convierte a un importe fijo al guardar, redondeado al centavo más cercano; un medio centavo se redondea hacia arriba. Consecuencia: los adicionales posteriores no cambian cuotas ya acordadas. Si las cuotas no suman el monto se avisa: el faltante se prevé para la entrega o, sin fecha, el mes actual; un exceso nunca aumenta la deuda. Lo ya cobrado cubre primero las cuotas más antiguas; reemplazar el plan no modifica cobros.
- **B — Admitir anticipos mayores y exigir que las cuotas cierren:** permitir que lo cobrado antes supere el monto acordado, dejando saldo a favor del cliente, y exigir que las cuotas sumen exactamente el monto. Consecuencia: se pueden migrar esos anticipos, pero habrá que corregir el plan cada vez que cambie el monto o el acuerdo no lo cubra completo.
- **C — Cuotas solo por importes y corrección inicial mediante nuevas operaciones:** cargar únicamente cuotas con importe fijo, sin porcentajes, y corregir una carga inicial con operaciones posteriores autorizadas, conservando la original. Consecuencia: se evitan redondeos y anulaciones completas, pero hay más carga manual y más movimientos para explicar un error inicial.

**Recomendada: A**, porque conserva los importes originales, evita contar dos veces el dinero que ya entró y admite acuerdos de cuotas incompletos. Cambiar el plan modifica lo esperado a futuro; no reescribe lo cobrado. Se puede anotar un equivalente informativo en la otra moneda, sin cambiar la deuda ni guardar una cotización del dólar.

**P-5 — Notas, fotos y planos.** ¿Qué querés guardar en la ficha del trabajo y quién puede retirarlo?

[NEEDS CLARIFICATION: P-5 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Bitácora simple y archivos privados (recomendada):** agregar notas de hasta 2.000 caracteres que no se editan ni borran; una corrección se agrega en otra nota. Aceptar fotos JPEG/PNG y planos PDF de hasta 15 MiB por archivo (15.728.640 bytes, aproximadamente 15,7 MB), con imágenes de hasta 12.000 píxeles por lado y 40 millones de píxeles en total para rechazar tamaños desmedidos. El autor o el Administrador puede retirar un archivo; ambos roles pueden leer notas y archivos, también en trabajos cerrados. Un trabajo archivado se consulta y permite retirar archivos, pero debe restaurarse para agregar contenido. Consecuencia: queda una historia sencilla y compartida; sueldos, costos y comprobantes financieros deben guardarse en sus secciones protegidas. Se conservan los archivos originales: una foto puede incluir ubicación u otros datos de la cámara, y se avisa al subirla. Los PDF se descargan para abrirlos; no se promete análisis de virus. No se fija por ahora un máximo de archivos por trabajo ni de cargas simultáneas.
- **B — Notas corregibles y revisión adicional de archivos:** permitir editar o retirar notas conservando sus versiones, y revisar archivos con una herramienta adicional antes de ofrecerlos. Consecuencia: hay más flexibilidad y controles, pero se demora la entrega y hay que mantener esa herramienta y la historia de versiones.
- **C — Solo notas y fotos:** conservar las reglas simples de A, pero no aceptar PDF. Consecuencia: se reduce la variedad de archivos que hay que controlar, pero los planos PDF deberán seguir guardándose fuera del sistema.

**Recomendada: A**, porque resuelve la bitácora pedida con límites de archivo y acceso privado, usando el almacenamiento ya disponible. Las cuotas de cantidad y los límites de tiempo de transferencia se decidirán si el uso o el alojamiento muestran que hacen falta; no bloquean esta primera entrega.

**P-6 — Qué ve el Operador sobre adicionales y bonificaciones.** El Operador puede aprobar presupuestos, registrar cobros y ver el saldo de los trabajos, pero no ve costos, sueldos ni margen. ¿Debe ver también cómo cada adicional o bonificación cambió el monto que se le cobra al cliente?

[NEEDS CLARIFICATION: P-6 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Detalle comercial completo, solo lectura (recomendada):** mostrar concepto, importe, fecha y autor de cada adicional o bonificación, si fue anulado y el motivo de esa anulación. Crear o anular estos ajustes sigue reservado al Administrador. Consecuencia: el Operador puede explicar al cliente el monto y el saldo sin pedir ayuda; se comparte también todo texto que el Administrador escriba en esos campos, por lo que se destinan a explicar el acuerdo con el cliente. El sistema no clasifica automáticamente su contenido; los costos, sueldos y finanzas de proveedores conservan sus secciones protegidas.
- **B — Solo el total:** mostrar al Operador el monto total, lo cobrado y el saldo, sin listar los ajustes ni sus conceptos o motivos. Consecuencia: se comparte menos detalle, pero debe consultar al Administrador para explicar una diferencia con el presupuesto.
- **C — Importes sin explicaciones:** mostrar tipo de ajuste, importe, fecha y estado de anulación, ocultando concepto, autor y motivo. Consecuencia: puede reconstruir la cuenta, pero no explicar por qué se hizo cada cambio.

**Recomendada: A**, porque la matriz vigente ya confía al Operador la aprobación de presupuestos, los cobros y los saldos de clientes. El detalle comercial explica esos importes; no le permite modificar ajustes ni acceder a costos, caja, sueldos o margen. La decisión queda pendiente: no se amplían permisos por el solo hecho de escribir esta propuesta.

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
5. **Dado** cambio de importe por ajuste, **entonces** las cuotas conservan sus centavos y aparece la diferencia. Al reemplazar o quitar el plan, los cobros y la deuda no cambian.
6. **Dado** cuota vacía, porcentaje con decimales no admitidos, cero, moneda distinta, suma desbordada o edición concurrente, **entonces** se rechaza íntegramente el plan sin perder el anterior.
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
- **FR-009**: Plan opcional con cuotas, aplicación por fecha, vencidos y advertencia por diferencia; puede guardarse junto con la aprobación de presupuesto en una operación atómica, además de editarse después desde el proyecto.
- **FR-010**: Alta en curso y su anulación segura, sin caja, solo Administrador.
- **FR-011**: Archivo/restauración sin borrado físico ni efectos sobre el dinero.
- **FR-012**: Aislamiento y permisos comprobados también en API directa; datos personales y archivos excluidos de logs.
- **FR-013**: Edición concurrente detectada y solicitudes de creación identificadas para evitar duplicados por reenvío.
- **FR-014**: La ficha del cliente de 003 puede consultar sus proyectos por el mismo filtro autorizado.
- **FR-015**: Lectura del detalle comercial de ajustes para Operador según P-6; creación y anulación solo Administrador, sin acceso a costos, caja o margen.

## Requisitos no funcionales propuestos

Son objetivos para verificar al implementar, no mediciones de este diseño. Se toma primero una medición base con datos sintéticos representativos: una empresa con 100 proyectos (abiertos, cerrados y archivados), 1.000 notas/cambios repartidos y lista de 20. Es una muestra de trabajo inicial propuesta, no una cuota de producto. 003 sirve de referencia de búsqueda con 10.000 terceros; esa cantidad no prueba que una pyme tenga 10.000 proyectos ni obliga a copiar su escala. Se amplía el ensayo solo si el uso esperado o esta medición lo justifican.

- **NFR-001**: una única sesión base de uso habitual con 50 solicitudes en total repartidas entre búsqueda/lista, ficha y cambio de etapa, PostgreSQL real, un usuario y entorno registrado. Al activar finanzas el recorrido incluye esa consulta. Objetivos p95 ≤ 300 ms operativo y ≤ 500 ms financiero, excluyendo archivos; registrar cantidad y latencias por operación, p95 observado y datos/entorno. Cierre: cumplir esas metas en la sesión; si fallan, diagnosticar/corregir y repetir lo afectado. No demuestra capacidad sostenida. Ampliar solo si el uso previsto o la medición lo justifica.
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

`Project`, `StageChange`, `Note`, `Attachment`, `ProjectAdjustment`, `PaymentSchedule`, `PaymentScheduleItem`; `Stage` y `PartyRole` son de 002/003. Libro, operación financiera y fuentes de costo son de 006/007, no tablas duplicadas de 004. Detalle en [data-model.md](data-model.md).

## Criterios de éxito

- **SC-001**: el dueño responde cuánto falta cobrar de un trabajo en ≤ 10 s desde celular, cuando 007 está activo; prueba de tarea con primer cliente y comparación con libro. En entrega autónoma identifica etapa/entrega del trabajo en ≤ 10 s; se reportan ambos resultados por separado.
- **SC-002**: margen coincide exactamente con monto y costos vigentes por moneda en los escenarios de integración, sin planillas; se verifica después de 006/007 y nunca se declara cumplido con un proveedor vacío.
- **SC-003**: crear, buscar y mover un proyecto funciona sin 005–010, con dos tenants y ambos roles; cero cruces en barridos automatizados.
- **SC-004**: archivo válido de límite se sirve solo a su empresa; tipos/límites indebidos y retiro ajeno siempre se rechazan; ningún costo llega al Operador en la captura JSON/logs.

## Supuestos y aprobación

Se asumen temporalmente las seis recomendaciones A; ARS/USD y roles siguen las specs aprobadas; no hay offline, links públicos ni miniaturas. La muestra y las metas de latencia son propuestas para una medición base, no resultados actuales. **P-1 a P-6 están abiertas y bloquean pasar a implementación.** No bloquean esta entrega de diseño solicitada. El usuario puede aprobar las recomendadas o indicar variantes; recién entonces se incorporan como decisiones resueltas y se ajustan plan, contrato, ADR y tareas juntos.
