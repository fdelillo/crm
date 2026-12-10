# Spec: Terceros (clientes, proveedores, empleados, socios)

**Rama**: `003-terceros`
**Creada**: 2026-09-27 · **Refinada**: 2026-12-04 (`backend-architect`; revisiones 1 y 2 del PR #91)
**Estado**: Aprobada (2026-12-04)
**Entrada**: Una agenda única de personas y empresas con las que se opera. Cada
tercero puede cumplir uno o más roles: cliente, proveedor, empleado o socio.

Las marcas (P-n) del cuerpo remiten a las clarificaciones aprobadas el 2026-12-04 (al final de la
sección "Clarificaciones"). Plan técnico: [`plan.md`](plan.md).

## Clarificaciones

### Sesión 2026-09-27

- P: ¿El Operador ve proveedores? → R: Sí, solo sus datos de contacto, sin saldos ni movimientos.
  *(Ampliada por P-1 el 2026-12-04: además los crea y edita sus datos de contacto.)*

### Sesión 2026-12-04

Aprobadas por el usuario: P-2 a P-12 con las opciones recomendadas del plan
([`plan.md`](plan.md) §14.2); P-1 con una variante propia. Ya están incorporadas al cuerpo de la spec.

- **P-1** (variante del usuario): el Operador ve los terceros que tienen rol de cliente o de
  proveedor, y de cada uno solo esos roles; los roles de empleado y socio y sus datos no le aparecen,
  y un tercero que solo es empleado o socio no existe para él. **Clientes**: los crea, edita sus
  datos, agrega o quita el rol de cliente, y archiva o restaura los terceros que solo son clientes.
  **Proveedores**: los crea (puede crear un tercero como proveedor), edita sus datos de contacto y
  puede sumarle el rol de proveedor a un tercero que ya ve; **no** puede quitar el rol de proveedor
  ni archivar o restaurar un tercero que lo tenga ("crear y editar un proveedor, no así borrarlo"),
  y no ve su cuenta corriente, saldos ni movimientos. Para eso la matriz de permisos de 001 suma la
  fila "Proveedores: alta y edición de datos de contacto" (permiso `suppliers.manage_contact`,
  Administrador y Operador; plan DD-5).
- **P-2**: para cualquier rol, nombre y al menos un teléfono o un email, al crear y al editar. Tipo
  persona o empresa (persona si no se indica). Dirección en un solo texto. Largos: nombre 120,
  dirección 300, notas 2.000, email 254.
- **P-3**: hasta 5 teléfonos con etiqueta libre; el primero es el principal (lista y WhatsApp de
  005). Se escriben libremente, con 6 a 15 números; sin "+" se interpretan como argentinos. Dentro
  de un tercero no se repite el mismo número (los mismos números, con el mismo "+" o sin él); dos
  números distintos que terminan igual sí. "WhatsApp" solo con 8 números o más y sin ambigüedad (con
  "+", o con código de área y número sin 0 ni 15, o lo mismo con un 0 adelante); si no, solo
  "Llamar".
- **P-4**: un campo opcional "CUIT o DNI", guardado solo con números; 7 u 8 (DNI) u 11 (CUIT/CUIL),
  si no se rechaza; el dígito verificador del CUIT se advierte pero no bloquea.
- **P-5**: posible duplicado por teléfono (últimos 8 números; un teléfono de 6 o 7 números se
  compara completo), email (sin distinguir mayúsculas) o documento (mismos números, o un DNI
  contenido en un CUIT/CUIL). El nombre no se compara. Se avisa mientras se carga y no impide
  guardar; incluye archivados. Al Operador, las coincidencias con terceros que no ve se le informan
  solo como cantidad.
- **P-6**: búsqueda por contenido en nombre y email, sin distinguir mayúsculas ni acentos (la "ñ"
  cuenta como "n"); con al menos 3 números, también en teléfonos y documentos. Primero los nombres
  que empiezan con lo escrito, después el resto alfabético. Sin archivados salvo que se pidan. De a
  20.
- **P-7**: los terceros no se eliminan, solo se archivan y restauran. Un archivado no se ofrece para
  operaciones nuevas (004 a 010), se puede editar, y se puede archivar con saldo (que sigue en la
  ficha y en los reportes). Archiva quien puede retirar todos los roles del tercero. Borrar o
  anonimizar datos personales a pedido queda fuera del MVP.
- **P-8**: quitar un rol conserva su historia; volver a asignarlo recupera la misma cuenta corriente.
  Un tercero tiene siempre al menos un rol (para darlo de baja, se archiva). Con saldo distinto de
  cero no se puede quitar y se muestra el saldo por moneda (lo aplica 007; antes no hay saldos).
  Desde 004 también rige la guarda de proyectos no archivados para customer (sesión 2026-12-09).
- **P-9**: 003 entrega la ficha con datos, roles, "Llamar" y "WhatsApp"; las secciones de proyectos
  (004) y de saldos y movimientos (007) no aparecen hasta que existan.
- **P-10**: dato de referencia del empleado opcional: importe, moneda (ARS o USD) y período (hora,
  día, semana, quincena, mes); solo lo ve el Administrador; precargarlo al registrar un cargo es de
  007, que tiene que agregar ese escenario.
- **P-11**: FR-003 y los escenarios 4.4 y 4.5 quedan como referencia; los saldos separados por rol se
  verifican en 007.
- **P-12**: historias ordenadas por prioridad, cada una con su porqué y su prueba independiente;
  FR-006 tiene la Historia 5 y FR-008 un escenario en la Historia 3.
- Contradicciones resueltas: "eliminar contra archivar" (P-7); "¿el Operador crea proveedores?"
  (P-1: sí, y edita sus datos de contacto, pero no los retira); "FR-008 sin consumidor en 007"
  (P-10: queda para el refinamiento de 007); "Te debe" en la ficha del cliente (se usan las dos
  leyendas de la convención de signos del glosario).

### Sesión 2026-12-09 — integración aprobada con 004

- **P-3 de 004, opción A**: no quitar customer con proyectos no archivados, incluso cerrados. RoleUsage se suma a RoleBalances, no lo reemplaza: archivar todos los proyectos libera uso, nunca saldo. No bloquea archivar el tercero; alta/reasignación/reapertura/restauración de proyectos requiere cliente activo. Roles/historia y permisos vigentes se conservan. Implementación y regresión pendientes en 004 T-004-B203/B204; no se declara existente ni se reabre el cierre de 003.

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

**Prueba independiente**: como Administrador, dar de alta un empleado con su jornal de referencia y
un socio; como Operador, dar de alta un proveedor, corregir su teléfono, comprobar que no puede
quitarle el rol de proveedor ni archivarlo, y que no ve al empleado ni al socio.

**Escenarios de aceptación**:

1. **Dado** un Administrador, **cuando** da de alta un proveedor, empleado o socio, **entonces** se
   crea con su rol y queda disponible para las operaciones de cuenta corriente (007).
2. **Dado** un Operador, **entonces** ve los datos de contacto de los proveedores, puede darlos de
   alta, editar sus datos de contacto y sumarle el rol de proveedor a un tercero que ya ve; no puede
   quitar el rol de proveedor ni archivar o restaurar un tercero que lo tenga; no ve su cuenta
   corriente; y no ve empleados ni socios (P-1; matriz de permisos en
   [001](../001-empresas-usuarios/spec.md), FR-007).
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
   distinto de cliente (proveedor incluido), **entonces** el sistema no lo permite (P-1, P-7).

### Casos borde

- Un tercero no se elimina: solo se archiva (P-7).
- Al quitar un rol que tiene saldo distinto de cero, el sistema lo impide y muestra el saldo por
  moneda. *(Lo aplica 007; antes no hay saldos. Desde 004, quitar customer también exige no tener proyectos no archivados, incluidos cerrados; P-8 y sesión 2026-12-09.)*
- Un tercero siempre tiene al menos un rol y al menos un teléfono o un email (P-2, P-8).
- Dos usuarios que editan el mismo tercero a la vez: cada cambio se guarda completo; gana el último
  y ninguno queda a medias.
- Un mismo teléfono (los mismos números, con el mismo "+" inicial o sin él) no se puede repetir
  dentro de un tercero. Dos teléfonos distintos que terminan en los mismos 8 números sí se pueden
  guardar en el mismo tercero; en terceros distintos generan el aviso de posible duplicado (P-3,
  P-5).
- Un tercero archivado se puede editar y se le pueden cambiar los roles; sigue archivado (P-7).
- Un Operador que suma el rol de proveedor a un cliente no puede después quitárselo: lo hace un
  Administrador (P-1).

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
  tercero: el Operador gestiona clientes; da de alta proveedores y edita sus datos de contacto, pero
  no les quita el rol ni los archiva; no ve cuentas corrientes de proveedores; y no ve empleados ni
  socios (P-1).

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
