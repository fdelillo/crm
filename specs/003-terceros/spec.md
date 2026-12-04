# Spec: Terceros (clientes, proveedores, empleados, socios)

**Rama**: `003-terceros`
**Creada**: 2026-09-27 · **Refinada**: 2026-12-04 (`backend-architect`; corregida con la revisión 1 del
PR #91: teléfonos cortos, unicidad exacta de teléfonos, WhatsApp con menos de 8 números y email sin
acentos)
**Estado**: Borrador, pendiente de aprobación
**Entrada**: Una agenda única de personas y empresas con las que se opera. Cada
tercero puede cumplir uno o más roles: cliente, proveedor, empleado o socio.

> **Cómo leer esta versión.** Las decisiones de producto que el borrador no fijaba están en
> "Clarificaciones propuestas" (P-1 a P-12), cada una con sus opciones y la recomendada. El cuerpo
> de la spec **ya está escrito con las opciones recomendadas**, y cada punto que depende de una
> pregunta lleva su marca (P-n). Si el usuario elige otra opción, se ajustan los puntos marcados con
> esa P antes de aprobar. Plan técnico: [`plan.md`](plan.md).

## Escenarios de usuario y pruebas

### Historia 1: Cargar y buscar clientes (Prioridad: P1)

**Por qué esta prioridad**: es la base de proyectos y presupuestos (004, 005).

**Prueba independiente**: dar de alta un cliente desde el celular con nombre y teléfono, y
encontrarlo después escribiendo parte de su nombre o los últimos números de su teléfono.

**Escenarios de aceptación**:

1. **Dado** un usuario (Administrador u Operador), **cuando** crea un cliente con al menos nombre
   y un teléfono o un email, **entonces** el cliente queda guardado y disponible para asignarle
   proyectos (004). Sin teléfono ni email, el sistema pide uno de los dos (P-2).
2. **Dado** una lista de clientes, **cuando** el usuario escribe parte del nombre, del teléfono,
   del email o del CUIT/DNI, **entonces** ve los resultados mientras escribe. La búsqueda no
   distingue mayúsculas ni acentos, ni en el nombre ni en el email ("perez" encuentra "Pérez",
   "pena" encuentra "Peña", "joao" encuentra "joão@…"), encuentra el texto en cualquier parte del
   nombre o del email, y los teléfonos y documentos se encuentran por sus números, sin importar
   guiones ni espacios. Primero aparecen los nombres que empiezan con lo escrito (P-6).
3. **Dado** un teléfono, email o documento que ya tiene otro tercero, **cuando** se lo carga en un
   tercero nuevo o al editar uno existente, **entonces** el sistema avisa del posible duplicado y
   muestra con quién coincide, pero permite continuar. El mismo teléfono escrito de otra forma
   ("011 15 4567-8901", "+54 9 11 4567-8901", "11 4567-8901") cuenta como el mismo; un teléfono
   corto, de 6 o 7 números, coincide solo con el mismo número completo (P-5).
4. **Dado** un cliente, **cuando** el usuario corrige sus datos (nombre, tipo, documento,
   teléfonos, email, dirección, notas), **entonces** se guardan; tiene que seguir teniendo al menos
   un teléfono o un email (P-2).
5. **Dado** un documento con un CUIT cuyo dígito verificador no es correcto, **cuando** se lo carga,
   **entonces** el sistema lo advierte pero permite guardarlo. Un documento que no tiene 7, 8 u 11
   números se rechaza con un mensaje claro (P-4).

### Historia 2: Ficha del tercero (Prioridad: P1)

**Por qué esta prioridad**: es donde se consulta a quién se llama, qué trabajos tiene y cuánto
debe; sin ficha la agenda no sirve en la obra.

**Prueba independiente**: abrir la ficha de un cliente, ver sus datos y sus roles, y tocar
"WhatsApp" y "Llamar". Proyectos y saldos se prueban con 004 y 007 (P-9).

**Escenarios de aceptación**:

1. **Dado** un tercero, **cuando** se abre su ficha, **entonces** se ven sus datos (nombre, tipo,
   documento, teléfonos con su etiqueta, email, dirección, notas) y sus roles.
2. **Dado** un cliente, **cuando** se abre su ficha, **entonces** se ven sus proyectos. *(Se
   implementa y se verifica en 004; hasta entonces la sección no aparece, P-9.)*
3. **Dado** un cliente, **cuando** se abre su ficha, **entonces** se ve su saldo por moneda con la
   leyenda "Te debe" o "Le debés". *(Se implementa y se verifica en 007; hasta entonces la sección
   no aparece, P-9.)*
4. **Dado** un proveedor, empleado o socio, **cuando** el Administrador abre su ficha,
   **entonces** ve su cuenta corriente por moneda y los últimos movimientos. *(Se implementa y se
   verifica en 007, P-9.)*
5. **Dado** un teléfono cargado, **cuando** se toca "Llamar", **entonces** se inicia la llamada;
   **cuando** se toca "WhatsApp", **entonces** se abre una conversación con ese número.
6. **Dado** un teléfono con menos de 8 números, o que no se puede convertir con seguridad al
   formato internacional (p. ej. con el "15" intercalado), **entonces** la ficha ofrece "Llamar"
   pero no "WhatsApp" (P-3).

### Historia 3: Proveedores, empleados y socios (Prioridad: P1)

**Por qué esta prioridad**: sin ellos no hay compras, pagos, cargos, aportes ni retiros (007).

**Prueba independiente**: como Administrador, dar de alta un proveedor, un empleado con su jornal
de referencia y un socio; como Operador, ver el proveedor sin poder editarlo y no ver al empleado
ni al socio.

**Escenarios de aceptación**:

1. **Dado** un Administrador, **cuando** da de alta un proveedor, empleado o socio, **entonces** se
   crea con su rol y queda disponible para las operaciones de cuenta corriente (007).
2. **Dado** un Operador, **entonces** ve los datos de contacto de los proveedores, pero no puede
   crearlos ni editarlos, no ve su cuenta corriente, y no ve empleados ni socios (P-1; matriz de
   permisos en [001](../001-empresas-usuarios/spec.md), FR-007).
3. **Dado** un tercero que es cliente y también empleado o socio, **cuando** lo abre un Operador,
   **entonces** lo ve como cliente, sin los roles de empleado o socio ni sus datos (P-1).
4. **Dado** un empleado, **cuando** el Administrador registra su dato de referencia (importe,
   moneda y período: por hora, día, semana, quincena o mes), **entonces** queda en su ficha como
   ayuda para cargar cargos (los cargos son de 007) (P-10).

### Historia 4: Varios roles para un mismo tercero (Prioridad: P2)

**Por qué esta prioridad**: evita cargar dos veces a la misma persona; es frecuente pero no
bloquea el uso diario.

**Prueba independiente**: a un proveedor ya cargado, agregarle el rol de cliente; quitarle después
el de proveedor; comprobar que sigue siendo el mismo tercero con sus datos.

**Escenarios de aceptación**:

1. **Dado** un tercero, **cuando** se le agrega otro rol, **entonces** sigue siendo el mismo
   tercero con los mismos datos y ahora cumple ambos roles.
2. **Dado** un tercero con varios roles, **cuando** se le quita uno, **entonces** deja de cumplirlo
   y los demás no cambian. Si se le vuelve a asignar, recupera su historia de ese rol (P-8).
3. **Dado** un tercero con un solo rol, **cuando** se intenta quitarlo, **entonces** el sistema lo
   impide y sugiere archivarlo (P-8).
4. **Dado** un socio que también cobra como empleado, **cuando** tiene ambos roles, **entonces**
   tiene dos cuentas corrientes separadas (socio y empleado). *(Se verifica en 007, P-11.)*
5. **Dado** un proveedor que también es cliente, **entonces** sus saldos como proveedor y como
   cliente se muestran por separado y no se compensan automáticamente. *(Se verifica en 007,
   P-11.)*

### Historia 5: Archivar y restaurar (Prioridad: P2)

**Por qué esta prioridad**: mantiene la agenda limpia (duplicados, terceros con los que ya no se
opera) sin perder historia.

**Prueba independiente**: archivar un cliente, comprobar que no aparece en la lista ni en la
búsqueda por defecto, encontrarlo pidiendo "incluir archivados" y restaurarlo.

**Escenarios de aceptación**:

1. **Dado** un tercero, **cuando** se lo archiva, **entonces** deja de aparecer en las listas y
   búsquedas por defecto, y no se ofrece para operaciones nuevas (proyectos, cobros, compras, en
   las specs 004 a 010); sus datos y su historia se conservan (P-7).
2. **Dado** un tercero archivado, **cuando** se pide ver los archivados, **entonces** aparece
   marcado como archivado; se puede abrir su ficha y restaurarlo.
3. **Dado** un tercero archivado, **cuando** se lo restaura, **entonces** vuelve a las listas con
   sus roles y datos.
4. **Dado** un tercero con saldo distinto de cero, **cuando** se lo archiva, **entonces** se
   archiva igual y el saldo sigue apareciendo en su ficha y en los reportes (007, 009) (P-7).
5. **Dado** un Operador, **cuando** intenta archivar o restaurar un tercero que tiene un rol
   distinto de cliente, **entonces** el sistema no lo permite (P-1, P-7).

### Casos borde

- Un tercero no se elimina: solo se archiva (P-7).
- Al quitar un rol que tiene saldo distinto de cero, el sistema lo impide y muestra el saldo por
  moneda. *(Lo aplica 007; antes de 007 no hay saldos y quitar un rol siempre se permite, P-8.)*
- Un tercero siempre tiene al menos un rol y al menos un teléfono o un email (P-2, P-8).
- Dos usuarios que editan el mismo tercero a la vez: cada cambio se guarda completo; gana el último
  y ninguno queda a medias.
- Un mismo teléfono (los mismos números, con el mismo "+" inicial o sin él) no se puede repetir
  dentro de un tercero. Dos teléfonos distintos que terminan en los mismos 8 números sí se pueden
  guardar en el mismo tercero; en terceros distintos generan el aviso de posible duplicado (P-3,
  P-5).
- Un tercero archivado se puede editar y se le pueden cambiar los roles; sigue archivado (P-7).

## Requisitos

### Requisitos funcionales

- **FR-001**: El sistema DEBE gestionar terceros con: nombre o razón social (obligatorio), tipo
  (persona o empresa), CUIT/CUIL o DNI (opcional), hasta 5 teléfonos con etiqueta opcional (el
  primero es el principal), email, dirección y notas. Todo tercero tiene al menos un teléfono o un
  email (P-2, P-3, P-4).
- **FR-002**: El sistema DEBE permitir asignar a un tercero uno o más roles: cliente, proveedor,
  empleado, socio; quitar un rol y volver a asignarlo. Un tercero tiene siempre al menos un rol
  (P-8).
- **FR-003**: El sistema DEBE mantener una cuenta corriente por **tercero, rol y moneda** (ver
  [007](../007-cuentas-corrientes/spec.md)). *003 deja el modelo de roles listo para esas cuentas;
  las cuentas las crea y verifica 007 (P-11).*
- **FR-004**: El sistema DEBE ofrecer búsqueda incremental por nombre, teléfono, email y documento,
  sin distinguir mayúsculas ni acentos (P-6).
- **FR-005**: El sistema DEBE advertir posibles duplicados por teléfono, email o documento, sin
  impedir guardar (P-5).
- **FR-006**: El sistema DEBE permitir archivar y restaurar terceros, y ocultar los archivados de
  las listas y búsquedas por defecto. Los terceros no se eliminan (P-7).
- **FR-007**: El sistema DEBE ofrecer enlace directo a WhatsApp y a llamada desde la ficha (P-3).
- **FR-008**: El sistema DEBE permitir registrar, para empleados, un dato de referencia opcional
  (importe, moneda y período; ej. jornal o sueldo acordado) como ayuda al cargar cargos (P-10).
- **FR-009**: El sistema DEBE aplicar la matriz de permisos de 001 (FR-007) según los roles del
  tercero: el Operador gestiona clientes, consulta los datos de contacto de los proveedores y no ve
  empleados ni socios (P-1).

### Entidades clave

- **Tercero (Party)**: nombre, tipo, documento, teléfonos, email, dirección, notas, archivado.
- **Rol de tercero (PartyRole)**: cliente, proveedor, empleado o socio; activo o quitado; para el
  empleado, el dato de referencia.
- **Teléfono de tercero (PartyPhone)**: número tal como se escribió, etiqueta opcional, orden (el
  primero es el principal).

## Criterios de éxito

- **SC-001**: Cargar un cliente nuevo desde el celular lleva menos de 30 segundos. *El backend lo
  habilita con un único pedido de alta y búsqueda inmediata (escenario automatizado por la API,
  plan §13); la medición en el celular la hace el frontend.*

## Supuestos

- Validar el dígito verificador del CUIT es una ayuda, no un bloqueo (P-4).
- No se importan contactos desde archivos en el MVP.
- Las empresas usuarias operan en Argentina: un teléfono sin "+" se interpreta como argentino
  (P-3).
- Una empresa tiene como mucho unos 10.000 terceros (plan, S-1).

## Fuera de alcance (MVP)

- Fusionar dos terceros duplicados en uno (se archiva el sobrante).
- Detectar duplicados por nombre parecido.
- Eliminar o anonimizar los datos personales de un tercero a pedido (P-7).
- Campos personalizados, etiquetas o grupos de terceros.
- Validar el CUIT contra el padrón de ARCA.

## Clarificaciones

### Sesión 2026-09-27

- P: ¿El Operador ve proveedores? → R: Sí, solo sus datos de contacto, sin saldos ni movimientos.

### Clarificaciones propuestas (2026-12-04, pendientes de aprobación)

Cada pregunta tiene sus opciones y la recomendada. El cuerpo de la spec ya usa la recomendada
(marcas P-n). Detalle técnico de cada opción: [`plan.md`](plan.md) §14.2 y
[`research.md`](research.md).

#### P-1: Qué ve y qué hace el Operador según el rol del tercero

La matriz de 001 dice: clientes, "alta, edición, consulta"; proveedores, "datos de contacto (sin
saldos ni movimientos)"; empleados y socios, nada. No dice si el Operador crea proveedores ni qué
pasa con un tercero que tiene un rol que el Operador ve y otro que no.

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | El Operador ve los terceros que tienen rol de cliente o de proveedor, y de cada uno solo esos roles: los roles de empleado y socio y sus datos no le aparecen, y un tercero que solo es empleado o socio no existe para él. Crea terceros solo como clientes, edita los datos de los que son clientes, agrega o quita el rol de cliente, y archiva o restaura los que solo son clientes. Los proveedores los consulta, sin editarlos |
| B | Como A, pero el Operador también crea y edita proveedores (solo datos de contacto) |
| C | Estricta: el Operador no ve ningún tercero que tenga rol de empleado o socio, aunque también sea cliente |

**Por qué A**: es la lectura literal de la matriz y de la clarificación de 2026-09-27 ("ve" los
datos de contacto); los permisos ya existentes en el código (`suppliers.view_contact`) dicen lo
mismo. C impediría que un Operador cree un proyecto para un cliente que además es socio.

#### P-2: Datos mínimos y campos del tercero

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Para cualquier rol: nombre y al menos un teléfono o un email, al crear y al editar. Tipo persona o empresa (persona si no se indica). Dirección en un solo texto. Largos: nombre 120, dirección 300, notas 2.000, email 254 caracteres |
| B | Teléfono o email obligatorio solo para clientes; para los demás roles, solo el nombre |
| C | Solo el nombre, para todos |

**Por qué A**: una sola regla, que no cambia al agregar o quitar roles (con B, quitar el rol de
cliente cambiaría qué datos son obligatorios). El borrador ya la pide para clientes, y un tercero
sin forma de contacto no sirve en una agenda.

#### P-3: Teléfonos: cantidad, formato y WhatsApp

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Hasta 5 teléfonos por tercero, cada uno con una etiqueta opcional de texto libre ("Celular", "Oficina"). El primero es el **principal**: es el que usan la lista y el envío por WhatsApp de 005. Se escriben libremente (números, espacios, guiones, paréntesis, "+"), con 6 a 15 números. Un número sin "+" se interpreta como argentino. Dentro de un tercero no se repite el mismo número (los mismos números, con el mismo "+" o sin él); dos números distintos que terminan igual sí. "WhatsApp" se ofrece solo cuando el número tiene al menos 8 números y se puede llevar al formato internacional sin ambigüedad: con "+", o con código de área y número sin 0 ni 15 (10 números), o lo mismo con un 0 adelante; si no, solo "Llamar" |
| B | Carga estructurada: país, código de área, número y "es celular" |
| C | Un solo teléfono |

**Por qué A**: cargar es rápido (SC-001) y alcanza para el caso común (fijo y celular); B suma
cuatro campos por teléfono. El "15" intercalado no se puede quitar sin conocer todos los códigos
de área, y un número de 6 o 7 números es local y no alcanza para WhatsApp: en esos casos solo se
ofrece llamar. La unicidad se aplica al número exacto, porque comparar solo el final impediría
guardar dos teléfonos distintos que terminan igual.

#### P-4: Documento (CUIT, CUIL o DNI)

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Un solo campo opcional, "CUIT o DNI". Se escribe con o sin guiones, puntos o espacios y se guarda solo con los números. Tiene que tener 7 u 8 números (DNI) u 11 (CUIT o CUIL); si no, el formulario lo rechaza. Un CUIT con el dígito verificador mal se advierte mientras se carga, pero se guarda |
| B | Nunca bloquea: texto libre de hasta 20 caracteres |
| C | Bloquea como el CUIT de la empresa en 001 (dígito verificador incorrecto = error) |

**Por qué A**: respeta el supuesto del borrador ("ayuda, no bloqueo") en lo que más se equivoca
la gente (el dígito verificador), y a la vez evita textos que no son un documento y que romperían
la búsqueda y el aviso de duplicados.

#### P-5: Qué es un posible duplicado y cuándo se avisa

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Coinciden: el **teléfono** si sus últimos 8 números son iguales (así "011 15 4567-8901" y "+54 9 11 4567-8901" coinciden); un teléfono de 6 o 7 números se compara **completo**; el **email** sin distinguir mayúsculas; el **documento** si los números son iguales o si un DNI está contenido en un CUIT/CUIL (números 3 a 10). El nombre no se compara. Se avisa mientras se carga, al completar el dato, y no impide guardar. Incluye los archivados (para ofrecer restaurarlo). Al Operador, las coincidencias con terceros que no puede ver se le informan solo como cantidad ("hay otro tercero con ese dato que no podés ver") |
| B | Como A, pero comparando los números completos (sin la regla de los 8 números ni la del DNI en el CUIT) |
| C | Como A, y además nombres parecidos |
| D | Como A, pero al Operador no se le dice nada de los terceros que no puede ver |

**Por qué A**: el mismo número se escribe de muchas formas en Argentina; comparar los últimos 8
números las cubre a casi todas, y un falso positivo es solo un aviso. Un número corto no tiene 8
números que comparar, así que se compara entero. El DNI dentro del CUIT es la forma más común de
cargar dos veces a la misma persona. El aviso de "no podés ver" evita que el Operador cree un segundo
tercero para un empleado que también es cliente (le pide al Administrador que le agregue el rol);
revela solo que el dato existe, dentro de la misma empresa. C da muchos falsos positivos y no lo pide
FR-005.

#### P-6: Búsqueda incremental

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Por contenido: encuentra el texto en cualquier parte del nombre o del email, en los dos sin distinguir mayúsculas ni acentos (la "ñ" cuenta como "n"; "joao" encuentra "joão@…"). Si lo escrito son números (al menos 3, ignorando espacios, guiones y paréntesis), busca también en teléfonos y documentos. Primero aparecen los nombres que empiezan con lo escrito y después el resto, en orden alfabético. Los archivados no aparecen salvo que se pidan. De a 20 resultados |
| B | Por comienzo de cualquier palabra ("per" encuentra "Juan Pérez", no "Lopereto") |
| C | Por comienzo del nombre completo |

**Por qué A**: es lo que la gente espera de un buscador en el celular, y con los teléfonos es
imprescindible (se recuerdan los últimos números). El orden pone primero lo más probable. Con el
volumen supuesto (S-1 del plan) no hace falta un motor de búsqueda.

#### P-7: Archivar en vez de eliminar

El borrador dice "un tercero con movimientos no se puede eliminar; solo archivar", lo que supone
que uno sin movimientos sí se elimina; FR-006 solo habla de archivar. Hay que elegir.

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Los terceros no se eliminan. Archivar oculta al tercero de listas, búsquedas y selectores de operaciones nuevas (004 a 010), conserva datos e historia y se puede deshacer (restaurar). Un archivado se puede editar. Se puede archivar con saldo distinto de cero: el saldo sigue en la ficha y en los reportes. Archiva quien puede gestionar todos los roles del tercero (el Operador, solo clientes puros, P-1). Borrar o anonimizar datos personales a pedido queda fuera del MVP |
| B | Eliminar si no tiene proyectos ni movimientos; archivar si tiene |
| C | Como A, pero sin permitir archivar con saldo distinto de cero |

**Por qué A**: un solo concepto, igual que las categorías y el catálogo de 002 (ADR-028). B obliga
a saber si el tercero tiene proyectos, presupuestos, movimientos o cheques (cuatro specs distintas)
y a explicar un error distinto en cada caso; además, su comportamiento cambiaría con la
antigüedad de la empresa. C bloquearía archivar a un proveedor al que se le debe un saldo chico
que nunca se va a pagar.

#### P-8: Quitar un rol

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Quitar un rol lo oculta, pero conserva su historia: si se le vuelve a asignar, el tercero recupera esa misma cuenta corriente con sus movimientos. Un tercero tiene siempre al menos un rol (para "darlo de baja" se archiva). Con saldo distinto de cero en ese rol, no se puede quitar y se muestra el saldo por moneda (lo aplica 007; antes de 007 no hay saldos y siempre se permite) |
| B | Quitar un rol lo borra; volver a asignarlo empieza de cero (solo se permite si nunca tuvo movimientos) |

**Por qué A**: la historia de una cuenta corriente no se pierde (principio IV), y el usuario no
tiene que entender por qué a veces puede quitar un rol y a veces no.

#### P-9: Qué muestra la ficha antes de que existan 004 y 007

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | 003 entrega la ficha con datos, roles, "Llamar" y "WhatsApp". La sección de proyectos llega con 004 y la de saldos y movimientos con 007; hasta entonces **no aparecen** (ni "$ 0" ni "próximamente"). Los escenarios 2.2 a 2.4 se verifican en 004 y 007 |
| B | Mostrar las secciones vacías con "Disponible próximamente" |
| C | Postergar toda la Historia 2 hasta 007 |

**Por qué A**: mostrar "$ 0" sería falso, y un "próximamente" no sirve al usuario; C deja la agenda
sin ficha durante tres specs. Es el mismo criterio que usó 002 (escenarios que "se verifican en
004").

#### P-10: Dato de referencia del empleado (FR-008)

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Opcional: importe, moneda (ARS o USD, explícita) y período (por hora, día, semana, quincena o mes). Solo lo ve el Administrador (como todo lo del empleado). 003 lo guarda y lo muestra; precargarlo al registrar un cargo es de 007, que tiene que agregar ese escenario |
| B | Importe y moneda, sin período |
| C | Texto libre ("$ 25.000 por día") |

**Por qué A**: el período distingue un jornal de un sueldo y deja un importe que 007 puede usar; la
moneda explícita la exige ADR-029. Un texto libre no se puede precargar. Hoy 007 no menciona este
dato: queda anotado para su refinamiento.

#### P-11: FR-003 y los saldos separados por rol dependen de 007

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | FR-003 y los escenarios 4.4 y 4.5 quedan en 003 como referencia: 003 garantiza el modelo (un rol por tercero, sobre el que 007 abre una cuenta por moneda) y verifica que los roles son independientes; los saldos separados se verifican en 007 |
| B | Mover FR-003 y esos escenarios a la spec 007 |

**Por qué A**: el lector de 003 entiende para qué sirven los roles, y la verificación queda donde
corresponde, como hizo 002 con los escenarios que dependían de 004.

#### P-12: Orden y forma de las historias

El borrador tenía la Historia 4 (P1) después de la 3 (P2), historias sin "Prueba independiente" ni
"Por qué esta prioridad", y FR-006 (archivar) y FR-008 sin escenarios.

| Opción | Qué significa |
|---|---|
| **A (recomendada)** | Ordenar por prioridad: la de proveedores, empleados y socios (P1) pasa a ser la 3 y la de varios roles (P2) la 4; cada historia lleva su porqué y su prueba independiente; FR-006 tiene su historia (Historia 5, P2) y FR-008 un escenario en la Historia 3 |
| B | Mantener la numeración y solo completar lo que falta |

**Por qué A**: las referencias cruzadas todavía no existen (la spec es un borrador), y el orden por
prioridad es el que sigue el plan de tareas.

### Contradicciones encontradas entre documentos

Se listan acá y no se resuelven por cuenta propia:

- **Eliminar contra archivar** (spec, casos borde, contra FR-006): resuelta por P-7.
- **Operador y proveedores** (matriz de 001: "datos de contacto"; Historia 3.1: "el Administrador
  da de alta un proveedor"): ¿el Operador crea proveedores? Resuelta por P-1.
- **FR-008 sin consumidor**: la spec 007 (Historia 3) no menciona el dato de referencia del
  empleado. P-10 propone que 007 lo agregue.
- **"Te debe" en la ficha del cliente** (borrador, Historia 2.1): un cliente con saldo a favor
  (007, Historia 1.6) muestra "Le debés". El cuerpo ya usa las dos leyendas (glosario, convención
  de signos); no cambia el alcance.
