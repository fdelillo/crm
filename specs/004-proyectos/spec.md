# Spec: Proyectos

**Rama de diseño**: `docs/004-projects-design` · **Funcionalidad**: `004-proyectos`
**Creada**: 2026-09-27 · **Refinada**: 2026-12-09 · **Estado**: Propuesta, pendiente de aprobación
**Entrada**: Cada trabajo para un cliente es un proyecto que avanza por las etapas de su empresa. Reúne datos de obra, historial, notas y archivos; cuando existen los módulos financieros, reúne también monto, cobros, cuotas y costos.

Este documento y sus artefactos técnicos son una propuesta revisable. Las recomendaciones P-1 a P-5 permiten completar el diseño; **no son decisiones aprobadas ni autorización para implementar**. No cambian las specs aprobadas de 001–003. El plan identifica los cambios de integración que requieren aprobación y una fase propia.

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

### Propuesta 2026-12-09 — cinco decisiones de producto pendientes

Cada opción es un conjunto coherente; se puede responder con una variante. Las reglas del cuerpo asumen A en las cinco preguntas. No se presentan como respuestas del usuario.

**P-1 — Orden y autonomía frente al núcleo financiero.** ¿Cómo se entrega 004 sin aprobar, cobrar ni crear costos por su cuenta?

[NEEDS CLARIFICATION: P-1 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Recomendada:** mantener una sola spec con entrega operativa autónoma (Historias 1, 6 y 7); sus rutas financieras tienen disponibilidad explícita y rechazan sin escribir hasta conectar sus dependencias. Activar las Historias 2–5 en fases posteriores: aprobación en 005, libros y cobros en 007, costos desde 006/007. Se aprueba hoy el diseño completo de las fronteras de 004; cada spec dependiente sigue necesitando diseño/aprobación propios.
- B: reordenar 006/007 antes de entregar toda 004 y después 005; evita capacidades pendientes pero posterga el tablero y exige diseñar el libro antes del proyecto.
- C: fusionar el diseño y entrega de 004/005/006/007; resuelve todo junto, con una revisión y un primer cambio mucho más grandes.

Fundamento: A respeta el orden de la visión y la tabla de efectos del dominio sin crear deuda paralela. **Cambia la partición de la entrega originalmente implícita: requiere respuesta antes de implementar.** Si se elige B o C, hay que replanificar fases y contratos, no cambiar la constitución.

**P-2 — Etapas y reapertura.** ¿Qué debe pasar con etapas en uso y proyectos cerrados?

[NEEDS CLARIFICATION: P-2 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Recomendada:** mover a cualquier etapa activa, incluso reabrir, registrando el cambio; cerrar no cancela deuda. Prohibir eliminar o cambiar el tipo de una etapa que sea la etapa actual de cualquier proyecto, incluso archivado; permitir renombrar, recolorear y reordenar. Las referencias solo históricas no bloquean el retiro lógico de la etapa. Advertir saldo positivo al cerrar como ganado cuando el resumen está disponible; antes indicar que el saldo no se puede verificar.
- B: permitir eliminar etapas en uso exigiendo trasladar todos sus proyectos a otra etapa en la misma operación; hace crecer 002 y necesita revisión de ese flujo.
- C: etapas ganada/perdida terminales sin reapertura y etapa usada totalmente ineditable; reduce flexibilidad para corregir trabajos.

Fundamento: A evita cierres masivos por cambiar el tipo en configuración y conserva la flexibilidad de una pyme. Introduce un control de uso en 002, hoy inexistente; el historial conserva los nombres/tipos al momento del cambio.

**P-3 — Retiro y cambios de identidad comercial.** ¿Cómo se corrigen un proyecto y su cliente/moneda?

[NEEDS CLARIFICATION: P-3 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Recomendada:** solo archivar/restaurar, nunca borrar proyectos. Nombre 1–120 caracteres; dirección opcional hasta 300; descripción hasta 2.000; fecha de entrega opcional sin restricción de pasado. Cambiar cliente o moneda solo antes de aprobación, alta en curso, ajustes, cobros, plan de cobros o costos. Con presupuestos borrador, 005 cambia su moneda sin convertir precios y devuelve advertencia. Quitar el rol de cliente se impide si hay proyectos no archivados, incluso cerrados; archivar el tercero conserva el comportamiento de 003 (no bloquea por proyectos). Para alta, reasignación, reapertura o restauración se exige un cliente activo con rol cliente activo.
- B: permitir borrar proyectos sin referencias y archivar el resto; permitir cambio de cliente después de aprobar solo mediante transferencia de deuda, que necesita otro caso de uso financiero.
- C: cliente y moneda inmutables desde el alta; quitar el rol cliente siempre se impide si tuvo algún proyecto.

Fundamento: A conserva la historia y permite corregir errores antes de comprometer dinero. Permite cerrar y consultar trabajos de un cliente archivado; no revela sus otros roles al Operador. Modifica la regla de retiro de rol de 003 solo con la aprobación de esta propuesta.

**P-4 — Importes, cuotas y migración de trabajos en curso.** ¿Qué precisión y correcciones se admiten?

[NEEDS CLARIFICATION: P-4 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Recomendada:** ARS/USD, centavos enteros, sin cambio de moneda con historia monetaria. Alta en curso solo Administrador: monto acordado mayor que cero, cobrado previo entre cero y ese monto, fecha efectiva y referencia opcional en la otra moneda; genera dos movimientos de cliente en 007 (el de cobrado previo se omite si es cero), ninguno de caja. No editar esos importes: corregir anulando la operación completa por Administrador cuando no tenga operaciones posteriores; la anulación conserva el proyecto archivado. Cuotas 1–60, con descripción opcional, fecha e importe positivo o porcentaje entero en centésimas de porcentaje; porcentaje calculado y congelado al guardar, redondeado al centavo más cercano, mitad hacia arriba. Las cuotas pueden no sumar el monto: se advierte; un faltante se proyecta en entrega o, sin fecha, en el mes actual; un exceso se advierte sin proyectar saldo negativo. Reemplazar el plan no modifica cobros históricos; la aplicación es derivada por fecha/posición, usando los cobros vigentes.
- B: admitir cobrado previo mayor que el monto para migrar anticipos a favor, y exigir que el plan coincida exactamente; cambia validaciones y proyecciones.
- C: permitir importes iniciales editables y cuotas dinámicas por porcentaje; descartada por ocultar cambios de deuda y vencimientos históricos.

Fundamento: A preserva operaciones inmutables, no duplica saldos iniciales de 007 y permite acuerdos reales no exactamente cuadrados. La edición del plan es un acuerdo futuro, no la modificación de un movimiento.

**P-5 — Bitácora, archivos y límites operativos.** ¿Qué se admite y quién lo retira?

[NEEDS CLARIFICATION: P-5 — elegir A, B, C o una variante; propuesta pendiente.]

- **A — Recomendada:** notas de 1–2.000 caracteres, solo agregar (sin edición/borrado en este MVP); imágenes JPEG/PNG y PDF, hasta **15 MiB = 15.728.640 bytes** por archivo; máximo 100 adjuntos activos por proyecto. Imágenes hasta 12.000 px por lado y 40 millones de píxeles. El autor o Administrador retira un archivo; las notas/archivos son operativos y los ven ambos roles, incluso en proyectos cerrados. Un archivado es de solo lectura hasta restaurarlo. No subir documentación de costos/sueldos a esa sección compartida: los comprobantes financieros viven en sus módulos protegidos. Bytes originales conservados, con posible EXIF; se informa al subir fotos. PDF descargable, sin vista embebida provista por el backend; imagen visible desde acceso autenticado. Sin cuota de almacenamiento global comercial en 004.
- B: agregar edición/borrado de notas y validar documentos con un servicio de análisis/miniaturas antes de publicarlos; más historia y dependencia externa.
- C: solo notas e imágenes, sin PDF; simplifica la entrada no confiable pero deja afuera planos PDF pedidos.

Fundamento: A reutiliza el camino privado S3 de 001 y da límites verificables. Conservar originales permite planos y medidas íntegros, pero conserva metadatos; esta decisión de privacidad sigue pendiente. La restricción de 100 archivos es nueva y requiere aprobación.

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

### Historia 2: Monto, cobros, saldo y ajustes (Prioridad P1; depende de 005/007)

**Como** usuario con permiso de saldos **quiero** consultar lo acordado y lo cobrado **para** saber cuánto falta.
**Por qué**: es la primera pregunta comercial, pero debe responder el libro real.
**Prueba independiente**: con adaptadores de los módulos dependientes aprobados, aprobar un presupuesto, registrar un adicional y un cobro, y comparar resumen y movimientos; sin adaptadores, verificar rechazo explícito sin escritura.

1. **Dado** que falta una dependencia, **cuando** se consulta una capacidad monetaria, **entonces** se informa no disponible; la ficha operativa funciona y no presenta cero como un saldo conocido.
2. **Dado** el núcleo financiero activo y ningún presupuesto aprobado ni alta en curso, **entonces** monto/cobrado/saldo son cero en la moneda del proyecto y no se genera deuda por crear el trabajo.
3. **Dado** aprobación de 005, **entonces** el monto del proyecto y la deuda en 007 cambian atómicamente por el total. Solo hay una fuente comercial base vigente.
4. **Dado** un proyecto con monto base, **cuando** quien tiene permiso de operaciones financieras registra adicional o bonificación con descripción e importe positivo, **entonces** se ajustan monto y cuenta corriente juntos; una bonificación no puede dejar monto negativo.
5. **Dado** cobros en cualquier moneda, **entonces** el resumen presenta monto, cobrado y saldo en moneda del proyecto y el detalle autorizado con ambos importes originales. El equivalente de referencia se muestra aparte y no calcula cobros.
6. **Dado** cobrado mayor que monto, **entonces** el saldo es negativo y el lenguaje es saldo a favor; no se recorta a cero. Con monto cero el porcentaje cobrado no se calcula.
7. **Dado** saldo positivo, **cuando** se cierra como ganado, **entonces** se advierte sin bloquear. Pasar a perdido conserva la deuda y ofrece la corrección financiera autorizada, sin hacerla automáticamente.
8. **Dado** un ajuste erróneo, **cuando** Administrador lo anula con motivo, **entonces** se revierten juntos sus efectos sin borrar ni editar importes originales; la regla de monto no negativo se verifica sobre el resultado.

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
3. **Dado** archivo fuera de tipo/límite, cuerpo multipart malformado, imagen inválida o proyecto con 100 archivos activos, **entonces** se rechaza antes de publicar una referencia. El nombre/extensión del usuario no determinan el tipo.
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
| BR-08 | Operador gestiona proyectos y consulta saldos de clientes, pero no costos/margen/caja/cuentas de proveedores/empleados/socios. Ajustes/alta inicial son operaciones financieras de Administrador. |
| BR-09 | Toda mutación con efecto registra autor/fecha en auditoría; ninguna repetición sin efecto agrega historia. |
| BR-10 | Una capacidad no instalada se distingue de cero y de una falla transitoria. No confirma una operación que no puede completar. |

## Requisitos funcionales

- **FR-001**: Alta de proyecto con cliente y moneda obligatorios y datos opcionales definidos en P-3.
- **FR-002**: Etapa actual e historial inmutable; control de etapas en uso de P-2.
- **FR-003**: Monto derivado de fuente comercial vigente y ajustes, con equivalente de referencia opcional sin efecto financiero.
- **FR-004**: Cobrado/saldo derivados del libro real, con ambos importes en cobros entre monedas y disponibilidad explícita.
- **FR-005**: Costos/margen solo Administrador, agrupados por moneda y consolidados solo con referencia transitoria.
- **FR-006**: Notas y adjuntos con límites, autorización y retiro auditado de P-5.
- **FR-007**: Lista paginada agrupable por etapa con búsqueda y filtros; atraso según fecha local de empresa.
- **FR-008**: Número correlativo por empresa sin reutilización confirmada.
- **FR-009**: Plan opcional con cuotas, aplicación por fecha, vencidos y advertencia por diferencia.
- **FR-010**: Alta en curso y su anulación segura, sin caja, solo Administrador.
- **FR-011**: Archivo/restauración sin borrado físico ni efectos sobre el dinero.
- **FR-012**: Aislamiento y permisos comprobados también en API directa; datos personales y archivos excluidos de logs.
- **FR-013**: Edición concurrente detectada y solicitudes de creación identificadas para evitar duplicados por reenvío.
- **FR-014**: La ficha del cliente de 003 puede consultar sus proyectos por el mismo filtro autorizado.

## Requisitos no funcionales propuestos

Son objetivos para verificar al implementar, no mediciones de este diseño. Muestra sintética: una empresa con 10.000 proyectos, 100.000 notas/cambios y 100 adjuntos por proyecto en los casos de límite; 20 req/s combinados, hasta 10 usuarios activos. Se ajusta el volumen si el usuario lo corrige.

- **NFR-001**: p95 ≤ 300 ms en lista de 20/ficha/cambio de etapa y ≤ 500 ms para consulta financiera, excluyendo transferencia de archivos; 1.000 solicitudes por operación, 3 corridas, PostgreSQL real, entorno y planes registrados.
- **NFR-002**: memoria adicional por subida ≤ 20 MiB, máximo 2 subidas simultáneas por proceso; sobrecarga del backend ≤ 2 s sobre la transferencia S3 local. Máximo 15 MiB de archivo y 64 KiB de envoltura. Transferencia completa cancelable con presupuesto de 60 s.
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

Se asumen temporalmente las cinco recomendaciones A; ARS/USD y roles siguen las specs aprobadas; no hay offline, links públicos ni miniaturas. Escala y presupuestos de NFR son propuestas de ensayo. **P-1 a P-5 están abiertas y bloquean pasar a implementación.** No bloquean esta entrega de diseño solicitada. El usuario puede aprobar las recomendadas o indicar variantes; recién entonces se incorporan como decisiones resueltas y se ajustan plan, contrato, ADR y tareas juntos.
