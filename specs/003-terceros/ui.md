# UI (frontend): Terceros

**Spec**: [`spec.md`](spec.md) (Aprobada 2026-12-04) · **Plan backend**: [`plan.md`](plan.md) (Aprobado
2026-12-04) · **Fecha**: 2026-12-04 · **Autor**: `frontend-architect`
**Estado**: **Aprobado (2026-12-05).** El usuario aprobó el diseño con la opción A de P-F1 a P-F10
(registro en §24). ADR-033 pasó a *Accepted* el mismo día. H-1 a H-3 son observaciones sin cambio de
contrato (§25).
**Contrato consumido**: [`contracts/openapi.yaml`](contracts/openapi.yaml) **v0.1.0** (canónico de 003)
y el de 001 en **v0.7.0** (`suppliers.manage_contact`; lo sube T-003-B205). Si este documento y los
YAML difieren, mandan los YAML.

**Convención de identificadores** (plan DD-17): en este documento `DD-F`, `INV-F`, `BR-F`, `NFR-F`,
`S-F`, `P-F`, `H-` y `RF-` son **de 003**; los de 001 y 002 se citan con su spec ("INV-F01 de 001",
"DD-F17 de 002"). En el código, los comentarios citan `003/DD-F3`, `003/INV-F2`, y las tareas
`T-003-Fnnn`. Las pantallas y los componentes siguen la numeración del producto: 002 llegó a S-19 y
C-05, así que 003 empieza en **S-20** y **C-06**.

| Archivo | Contenido |
|---|---|
| `ui.md` (este) | Pantallas, rutas, permisos en la UI, modelo de estado, matriz de estados, errores, componentes, accesibilidad, `DD-F` |
| [`tasks.md`](tasks.md) §Frontend | Plan TDD del frontend (`T-003-F…`) |
| [`docs/adr/033`](../../docs/adr/033-datos-personales-fuera-de-la-url-de-la-spa.md) | Datos personales fuera de la URL de la SPA: el término de búsqueda vive en el estado del historial (*Accepted*, 2026-12-05) |
| [`ui.md` de 001](../001-empresas-usuarios/ui.md) y [`ui.md` de 002](../002-configuracion/ui.md) | Base que este documento no repite: sesión, guards, cliente HTTP, mapa de errores, tokens, terminología, lista no confirmada, foco |

Las alternativas de cada decisión están en la columna "Descartado" de §22.

### Registro de aprobación

| Fecha | Qué se aprobó |
|---|---|
| 2026-12-05 | El diseño completo, con P-F1 a P-F10 en la opción A (§24): "Agenda" en la barra entre Inicio y Ajustes (P-F1); teléfonos en texto libre con `type="tel"` (P-F2); aviso de duplicados a los 600 ms o al salir del campo, sin frenar (P-F3); "Restaurar y abrir" desde el aviso (P-F4); alta con Nombre, Teléfono, Email y Roles a la vista (P-F5); el único rol visible no se quita (P-F6); "Llamar" y "WhatsApp" en la fila (P-F7); "Ver más resultados" (P-F8); SC-001 medido en tres partes (P-F9); el término de búsqueda en el estado del historial, aprobado sabiendo que algunos navegadores lo guardan en disco (P-F10). ADR-033 pasa a *Accepted*; el glosario suma "Agenda" y "Ficha" |

**Cambios antes de la aprobación**:

| Fecha | Origen | Cambio |
|---|---|---|
| 2026-12-04 | Revisión 1 de Codex del PR #92 (el usuario aprobó corregir los cuatro hallazgos) | (1) **Rol oculto y archivar**: la indicación del único rol visible ya no promete que archivar va a funcionar cuando puede haber un rol oculto (`soleRoleHint`, BR-F6), y un `403` al archivar o restaurar reemplaza el botón por un aviso con el foco (BR-F7, §9.3, §13.1). (2) **Cola por tercero**: el test verifica que la segunda escritura no sale hasta que responde la primera, y por separado la caché después de cada respuesta (INV-F4). (3) **"Ver más" sin filas nuevas**: el foco va al encabezado "Resultados" (INV-F9, §14.1). (4) **Consola**: el E2E captura la consola con valores canario (NFR-F8). Además: S-F9 (pestaña duplicada y persistencia de `history.state`, sin dar nada por hecho), RF-10 y P-F10 con la nota de privacidad |
| 2026-12-05 | Revisión 2 de Codex del PR #92 (el usuario aprobó corregir los dos hallazgos) | (1) **`403` al restaurar desde C-06**: §13.1 distingue la ficha del aviso de duplicados, con la misma forma en las dos superficies (aviso neutro en lugar del botón, con el foco, sin toast) y el formulario intacto en C-06 (BR-F13, §11.1, §14.5, §15.4, C-06). (2) **Cola con `useRestoreParty`**: el test de la cola cubre también restaurar, con su mutación (INV-F4) |
| 2026-12-08 | Hueco detectado al implementar T-003-F101 (el usuario eligió la opción A) | **Contexto `'partyRestore'`**: el `403` de archivar y el de restaurar tienen textos distintos (§13.1), pero `messageForError(error, context)` no recibe la operación. Restaurar usa su propio contexto, `'partyRestore'` (en la ficha y en "Restaurar y abrir" de C-06), y `'partyArchive'` queda solo para archivar (§11.1 estado local, §13.1, §16.4 `ErrorContext`; T-003-F101) |
| 2026-12-08 | Decisión del usuario al revisar la Fase 3 del backend | **Tabulador en teléfonos**: dentro de un número, solo el carácter espacio separa; un tabulador u otro blanco es `invalid_format` (contrato v0.1.1). El cliente valida lo mismo (`phoneExactForm`, `phoneNumberProblem`, §13.2; T-003-F101) |
| 2026-12-08 | Revisión del PR #108 (T-003-F203) por `code-reviewer` (el usuario aprobó DD-F21 y DD-F22 el 2026-12-08) | (1) **Foco inicial de S-21 tras navegar** (DD-F21, INV-F13, §18.1): el efecto de `RootLayout` corre después que el de la pantalla y le sacaba el foco al nombre para darlo al `<h1>`. La pantalla declara su destino con `useInitialFocus` y `RootLayout` lo aplica (T-003-F205, nueva, se mergea antes que T-003-F203). `PartyPage` deja de enfocar su `<h1>` por su cuenta. Se anotan INV-F10, §13, §15 y §18 del `ui.md` de 001. (2) **`useCan('customers.manage')` como guard** (DD-F22, INV-F14): S-21 y S-22 no cortan con la sesión en caché; "Sin permiso" sale del `403` del servidor con la sesión releída, como ya hace S-20. §6.1, §6.2, §13.1, §14, §14.2 a §14.4, §16, §18, §20, §22, §23 y §27 ajustados |
| 2026-12-09 | Hueco detectado al implementar T-003-F402 (el usuario eligió las opciones recomendadas) | **C-11 en modo alta**: título "Agregar como empleado", ayuda "El dato de referencia es opcional.", Importe, Moneda (la base) y Período vacíos; un solo botón principal "Agregar como empleado" que manda `PUT …/roles/employee` con `{ reference_pay }` si se cargó un importe o con `{}` si quedó vacío; "Cancelar" (o Esc) cierra sin agregar el rol. **Empleado sin dato** (BR-F9): junto a "Sin dato de referencia", el botón "Cargar dato de referencia" abre C-11 en modo `edit` sin "Borrar dato de referencia"; con dato sigue "Cambiar dato de referencia" |
| 2026-12-09 | Cierre de T-003-F604 aprobado por el usuario | **DD-F23 (como DD-F18 de 002) / NFR-F4.** La serie final del render de una página de 20 filas fue de 233 ms p75 con CPU 4x, frente al objetivo de 100 ms; el usuario acepta el riesgo. Entre corridas con `memo`, el p75 varió de 219 a 233 ms; la línea base sin `memo` varió de 231 a 245 ms |

---

## 0. Contexto y validación del stack

**Brownfield.** El frontend de 001 está completo y el de 002 también, salvo la verificación manual
T-002-F603, que hace el usuario al final. El backend de 003 está aprobado y sin implementar. Detecté
en `web/package.json` (`main` `61b919b`): React 19.3.1, React Router 8.5.3 (modo *data*, sin
loaders), TanStack Query 5.104.3, openapi-fetch 0.17.0 con tipos de openapi-typescript 7.13.0, React
Hook Form 7.90.0 + Zod 4.6.7, shadcn/ui sobre `radix-ui` 1.8.1, Tailwind CSS 4.3.3, sonner 2.0.8,
lucide-react 1.57.0, Vitest 5.0.5 + Testing Library + MSW 3.0.3, Playwright 1.64.1 con
`@axe-core/playwright` 4.14.0, TypeScript 5.9.3 y Node 24.22.0. Checkpoint: `npm run check` (en
`web/`) y `make check-all`. **Diseño sobre eso, sin dependencias nuevas**: el único componente de
shadcn que falta (`checkbox`) lo genera su CLI sobre el paquete `radix-ui`, que ya está instalado.

Lo que 003 reutiliza tal cual (no se repite acá):

- De 001: `RequireSession` y la salida de sesión, el cliente `api` y `ApiError`, `messageForError`,
  `fieldErrorMessage` y `applyServerFieldErrors`, `useCan`, `useUnsavedChangesGuard`,
  `ConfirmDialog`, `FormAlert`, `LiveRegion`, `ErrorState`, `EmptyState`, `PageHeader`,
  `SubmitButton`, las colas de mutaciones con `scope` (DD-F33 de 001), los manejadores globales de
  `401` y `403`, `useDocumentTitle` y los tokens de §19.
- De 002: `useTerminology` y `byGender` (ADR-030), `FormDialog` (`ArchivedSection` no: ver DD-F12),
  `lib/money.ts` (`parseMoneyInput`, `formatMoney`), `lib/textLength.ts`, `lib/trimSpace.ts`,
  `api/listConfirmation.ts` (`isListUnconfirmed`) y el estilo de `aria-disabled` de los botones.
- `lib/cuit.ts` (`isValidCuit`, de 001) para advertir el dígito verificador (plan DD-8).

**Arquetipo**: *SPA con sesión*, con una pantalla de tipo *panel* (la agenda: búsqueda incremental,
filtros, paginación) y un *flujo de carga rápida* desde el celular (SC-001). Lo nuevo y transversal
son los **datos personales**: es la primera spec cuya UI muestra nombres, teléfonos, emails y
documentos de terceros, y la primera con búsqueda por texto (ADR-033).

**Rediseño visual previsto.** Como en 002, este documento diseña **comportamiento, semántica, foco,
estados y textos**. Los wireframes dicen qué hay y en qué orden, no cómo se ve. Ninguna decisión
depende de un color, una tipografía o un espaciado, salvo los mínimos de accesibilidad.

---

## 1. Resumen ejecutivo

Una sección nueva, **Agenda** (P-F1), en la barra de navegación entre Inicio y Ajustes, con cuatro
pantallas: la lista con búsqueda incremental y filtros por rol (S-20), el alta (S-21), la ficha
(S-22) y la edición de datos (S-23). El alta está pensada para el celular: nombre, teléfono y
"Guardar", con el rol de cliente ya elegido, un teclado de teléfono y el chunk precargado (SC-001).
El aviso de posibles duplicados aparece mientras se carga, arriba del botón "Guardar", y nunca frena
el envío. La ficha ofrece "Llamar" en cada teléfono y "WhatsApp" solo cuando el servidor manda
`whatsapp_number`; no muestra proyectos ni saldos hasta 004 y 007.

Los permisos en la UI salen de una función pura que replica la tabla §8.4 del plan con los
`permissions` de `/me`, en tres niveles por rol del tercero (ver, dar de alta o editar, retirar). Es
UX: el servidor responde `404` a lo que el usuario no ve y `403` a lo que no puede hacer, y la UI lo
maneja con textos que no revelan roles ocultos. Todo dato vive en la caché de TanStack Query; las
escrituras de un mismo tercero salen en una cola por tercero. El término de búsqueda **nunca** va en
la URL de la SPA: vive en el estado del historial (ADR-033); el rol y "incluir archivados" sí van en
la URL. Las listas cargan de a 20 con "Ver más resultados".

---

## 2. Constitution Check (frontend)

| Principio | Estado | Cómo se cumple |
|---|:---:|---|
| **I. Simplicidad** | ✅ | Cuatro pantallas y un aviso; el alta muestra tres campos y deja el resto en "Más datos". Sin store, sin librería nueva, sin máscara de teléfono. La regla de permisos es una tabla de cuatro filas. Sin arrastre, sin scroll infinito. |
| **II. Genérico por configuración** | ✅ | "Cliente" sale de los nombres personalizados (ADR-030, INV-F1 de 002) en filtros, insignias, botones y títulos. Proveedor, empleado y socio no son configurables (spec 002). Lo único específico es de país (teléfonos argentinos y CUIT/DNI, S-2 del plan). |
| **III. Aislamiento** | ✅ (N/A cliente) | Las claves nuevas de la caché caen con el `clear()` de la salida de sesión (INV-F03 y DD-F35 de 001). Ningún dato personal en la URL de la SPA ni en `localStorage`/`sessionStorage` (NFR-F09 de 001, ADR-033). |
| **IV. Integridad del dinero** | ✅ | El dato de referencia del empleado se carga con `parseMoneyInput` y se muestra con `formatMoney` (INV-F5 de 002), con moneda explícita y sin punto flotante. 003 no muestra saldos. |
| **V. SDD** | ✅ | Derivado de la spec aprobada, el plan y el contrato. Cada escenario Dado/Cuando/Entonces tiene su fila `[T]` en `tasks.md` §Frontend. |
| **VI. Tests primero** | ✅ | Todas las fases en TDD; la tabla de permisos del cliente se prueba con la misma tabla del plan (§8.4) que T-003-B301. |
| **VII. Mobile-first** | ✅ | Diseño base 360×640, mínimo 320 px; alta en una pantalla con `type="tel"`; "Llamar" y "WhatsApp" desde la fila de la agenda (P-F7); objetivos ≥ 44 px separados ≥ 8 px. |

---

## 3. Usuarios, contexto y lenguaje

| Perfil | Situación | Consecuencia |
|---|---|---|
| Administrador u Operador en la obra o en el taller | Celular en una mano, poca atención, a veces mala señal; "anotame a este cliente" | Alta de tres campos con el rol preelegido; teclado de teléfono; "Guardar" con Enter; nada se pierde si falla la red (el formulario conserva lo escrito) |
| Cualquiera que busca a quién llamar | Recuerda una parte del nombre o los últimos números | Búsqueda por contenido mientras escribe; "Llamar" y "WhatsApp" en la misma fila |
| Operador | Ve clientes y proveedores; los empleados y socios no existen para él (P-1) | Filtros y acciones calculados con sus permisos; textos de error neutros (INV-F10) |
| Administrador | Gestiona los cuatro roles y el dato de referencia del empleado | Las mismas pantallas con más opciones |

### Lenguaje de la interfaz (alineado con `docs/glosario.md` y plan §17)

| Concepto | Texto en la UI | No usar |
|---|---|---|
| La lista de terceros | "Agenda" (P-F1) | "Terceros" en textos visibles (sí en documentos y código), "Contactos" |
| Tercero (genérico, cuando no hay nombre) | "persona o empresa" ("No encontramos a esta persona o empresa.") | "tercero", "registro", "contacto" |
| Rol `customer` | `t.customer.singular` / `plural` ("Cliente", "Comitente"…) | El literal "cliente" (INV-F1 de 002) |
| Rol `supplier` / `employee` / `partner` | "Proveedor" / "Empleado" / "Socio" (plurales "Proveedores", "Empleados", "Socios") | "personal", "dueño" |
| Tipo `person` / `company` | "Persona" / "Empresa" | "física", "jurídica" |
| Documento | "CUIT o DNI" (campo); al mostrarlo, "CUIT o CUIL" (11 números) o "DNI" (7 u 8) | "tax id", "documento" solo |
| Teléfono principal | "Principal" (marca del primero) | "por defecto" |
| Etiqueta del teléfono | "Etiqueta" (ayuda: "Por ejemplo «Celular» o «Taller»") | "tipo" |
| Posible duplicado | "Posibles duplicados" (título del aviso); "Mismo teléfono", "Mismo email", "Mismo documento" | "duplicado" a secas (no está confirmado) |
| Archivar / Restaurar | "Archivar" / "Restaurar"; "Archivado" (marca); "Incluir archivados" (filtro) | "borrar", "eliminar", "dar de baja" como acción |
| Quitar un rol / agregar un rol | "Quitar rol" / "Agregar rol" | "eliminar rol" |
| Dato de referencia del empleado | "Dato de referencia"; períodos "Por hora", "Por día", "Por semana", "Por quincena", "Por mes" | "sueldo", "jornal" como etiqueta del campo (sí en la ayuda: "Por ejemplo el jornal o el sueldo acordado") |
| Ficha | "Ficha" solo en documentos; en la UI el título es el nombre | — |

---

## 4. Inventario de pantallas

| ID | Pantalla | Ruta | Acceso | Propósito | Historia |
|---|---|---|---|---|---|
| Shell *(cambia)* | Barra de navegación | — | Sesión | Suma "Agenda" entre "Inicio" y "Ajustes" (P-F1) | — |
| S-20 | Agenda | `/parties` | Sesión (`customers.manage`) | Buscar mientras se escribe, filtrar por rol, incluir archivados, llamar o escribir por WhatsApp, entrar a crear | Historia 1.2, 5.1, 5.2; FR-004, FR-006 |
| S-21 | Alta | `/parties/new` | Ídem | Crear un tercero con sus roles, con aviso de posibles duplicados | Historia 1.1, 1.3, 1.5, 3.1; SC-001 |
| S-22 | Ficha | `/parties/:partyId` | Ídem | Ver datos, teléfonos y roles; Llamar, WhatsApp; agregar y quitar roles; dato de referencia; archivar y restaurar | Historia 2, 3, 4, 5; FR-007, FR-008 |
| S-23 | Editar datos | `/parties/:partyId/edit` | Ídem | Corregir nombre, tipo, documento, teléfonos, email, dirección y notas | Historia 1.4, 1.3 |
| C-06 | Aviso de posibles duplicados | — (en S-21 y S-23) | Ídem | Muestra con quién coincide, cuántas coincidencias ocultas hay (Operador) y ofrece abrir o restaurar | Historia 1.3, P-5 |
| C-11 | Diálogo del dato de referencia | — (en S-22) | `party_finances.manage` | Cargar, cambiar o borrar el dato de referencia del empleado | Historia 3.4, P-10 |
| C-12 | Confirmaciones | — (en S-21, S-22, S-23) | Según la acción | Quitar un rol, sumar el rol de proveedor sin poder retirarlo, restaurar un duplicado y descartar lo cargado | Historia 4.2, 1.3, P-1 |

La lista completa de componentes, con sus props, está en §16.

**No se hace en 003** (non-goals): secciones de proyectos (004) y de saldos y movimientos (007) en la
ficha (P-9); fusionar duplicados; importar contactos; un enlace `mailto:` en el email (la spec pide
solo llamada y WhatsApp, FR-007); compartir una búsqueda por enlace (ADR-033); pasos nuevos en
"Primeros pasos" del panel; un selector de terceros para otras pantallas (lo diseña 004 cuando lo
necesite, y entonces mueve lo que haga falta a `api/` y `components/`, P-F19 de 001).

---

## 5. Mapa de navegación

```mermaid
flowchart TD
    NAV["Barra de navegación<br/>Inicio · Agenda · Ajustes"]
    LIST["S-20 Agenda<br/>/parties"]
    NEW["S-21 Alta<br/>/parties/new"]
    CARD["S-22 Ficha<br/>/parties/:partyId"]
    EDIT["S-23 Editar datos<br/>/parties/:partyId/edit"]
    DUP["C-06 Posibles duplicados"]
    ROLES["C-10 Roles, C-11 Dato de referencia,<br/>C-12 Confirmaciones"]
    EXT["Teléfono o WhatsApp<br/>(fuera de la app)"]

    NAV --> LIST
    LIST -->|"Nuevo, con el rol del filtro"| NEW
    LIST -->|"Cargar a lo buscado (sin resultados)"| NEW
    LIST -->|"nombre de la fila"| CARD
    LIST -->|"Llamar, WhatsApp"| EXT
    NEW -->|"guardado (replace)"| CARD
    NEW --> DUP
    EDIT --> DUP
    DUP -->|"Ver ficha"| CARD
    DUP -->|"Restaurar y abrir (replace)"| CARD
    CARD -->|"Editar"| EDIT
    EDIT -->|"guardado (replace) o volver"| CARD
    CARD --> ROLES
    CARD -->|"Llamar, WhatsApp"| EXT
    CARD -->|"Volver a la agenda"| LIST
```

**Botón atrás del navegador**: todas las pantallas son rutas reales. Al volver de una ficha a S-20,
la agenda recupera el término de búsqueda, el filtro y los resultados de la caché (ADR-033, §11).
S-21 y S-23 con cambios sin guardar piden confirmación al salir (`useUnsavedChangesGuard`, DD-F32 de
001). Guardar en S-21 o S-23 navega a la ficha con `replace`: atrás no vuelve a un formulario ya
enviado. Los diálogos no son rutas: atrás con un diálogo abierto vuelve a la pantalla anterior y el
diálogo se descarta (como DD-F6 de 002).

---

## 6. Rutas

### 6.1 Árbol (agrega a §6.1 de 001 y de 002)

```text
[RequireSession] → AppShell
├── parties                    PartiesPage       (S-20)
├── parties/new                PartyNewPage      (S-21)
├── parties/:partyId           PartyPage         (S-22)
└── parties/:partyId/edit      PartyEditPage     (S-23)
```

- Las cuatro rutas van **fuera** de `RequirePermission` y **sin guard propio** (DD-F2, DD-F22). Todas
  exigen `customers.manage` en el servidor (INV-11 del plan), y lo tienen los dos roles de la matriz
  (plan DD-5). El guard de 001 está fijado a `settings.manage`; parametrizarlo para un permiso que tiene
  todo usuario sería código muerto. Ninguna pantalla de 003 decide con `useCan('customers.manage')` si
  se muestra ni si pide sus datos: "Sin permiso" aparece solo después de un `403 forbidden` del
  servidor, cuando la sesión que relee el manejador global de 001 ya no tiene el permiso (INV-F14).
  S-20, S-22 y S-23 lo muestran tras su primera lectura; S-21, que no pide nada al abrir, al guardar.
- Parámetros de la URL de la SPA (ADR-033): `role` (`customer` | `supplier` | `employee` | `partner`)
  e `include_archived` (`1`) en `/parties`; `role` en `/parties/new` (rol preelegido). Ninguno es un
  dato personal. Un valor desconocido se ignora (S-20 muestra "Todos"; S-21 preelige el primer rol
  que el usuario puede dar de alta).
- Lo que **no** va en la URL: el término de búsqueda (estado del historial, `location.state`, como
  DD-F2 y DD-F9 de 001) y el nombre o teléfono que S-20 le pasa a S-21 para precargar
  (`location.state`). Lo vigila INV-F1.
- `:partyId` no se valida en el cliente: un id que no es UUID, de otra empresa o que el usuario no ve
  responde `404`, y la pantalla muestra su estado "No encontrado".
- Cada pantalla es un chunk propio cargado con `lazy`. S-20 precarga el de S-21 (DD-F14).

### 6.2 Guards y la autorización real

Sin cambios en los guards de 001 y ningún guard nuevo (DD-F22). `useCan('customers.manage')` aparece en
dos lugares y ninguno es un guard: la barra muestra "Agenda" con él, y las pantallas lo consultan
**después** de un `403` para elegir entre "Sin permiso" (la sesión releída ya no tiene el permiso) y el
manejo propio de ese `403` (en S-21, el de un rol que no puede dar de alta) (INV-F14).

> **La autorización real la hace el servidor** (ADR-013, INV-6 e INV-11 del plan). Que la UI oculte
> "Quitar rol" de un proveedor a un Operador es UX: si un cliente manipulado lo intenta, el servidor
> responde `403` y la UI lo maneja (§13). Lo que el usuario no puede ver no llega al navegador: el
> servidor filtra los terceros, los roles y el dato de referencia del empleado (plan §8.4).

---

## 7. Reglas de UI (`BR-F`)

| ID | Regla | Fuente |
|---|---|---|
| BR-F1 | Los filtros de rol de S-20 muestran "Todos" y los roles que el usuario **ve** (`canSee`, §9): el Operador ve "Todos", `{Clientes}` y "Proveedores"; el Administrador, además "Empleados" y "Socios". Un `role` en la URL que el usuario no ve se ignora. | P-1, plan §8.4 |
| BR-F2 | El botón de alta de S-20 nombra el rol del filtro: "Nuevo {cliente}" con "Todos" o con `{Clientes}`, "Nuevo proveedor", "Nuevo empleado", "Nuevo socio", y lleva ese rol preelegido a S-21 (`/parties/new?role=…`). Con un filtro de un rol que el usuario no puede dar de alta (no pasa con la matriz actual), el botón dice "Nuevo {cliente}". | Historia 1.1, SC-001 |
| BR-F3 | S-21 ofrece como roles los que el usuario puede **dar de alta** (`canManage`): Operador `{Cliente}` y "Proveedor"; Administrador los cuatro. Llega con un rol marcado (BR-F2) y exige al menos uno. | P-1, plan DD-5 |
| BR-F4 | "Editar" (S-22) aparece si el usuario puede editar el contacto a través de algún rol visible (`canEditContact`, §9). Con la matriz actual, siempre para los dos roles de usuario. Los roles no se editan en S-23: se cambian en la ficha. | Historia 1.4, plan §8.4 |
| BR-F5 | "Agregar rol" (S-22) lista los roles que el tercero no tiene activos y que el usuario puede dar de alta. Si quien suma "Proveedor" no puede retirarlo (sin `party_finances.manage`: el Operador), se pide confirmación: "Después, solo un administrador puede quitarle ese rol." (C-12). Sumar `{Cliente}` o "Socio" no pide confirmación; "Empleado" abre C-11 para cargar el dato de referencia, opcional. | P-1, plan R-13 |
| BR-F6 | "Quitar rol" aparece en un rol si el usuario puede retirarlo (`canRetire`) **y** el tercero tiene más de un rol visible. En el único rol visible no se ofrece; en su lugar, una indicación que no promete más de lo que la UI sabe (`soleRoleHint`, §9.3; llega con "Archivar", en T-003-F501): si el usuario ve todos los roles (`canSee` de los cuatro: entonces no hay roles ocultos) y puede retirar ese rol, "Para darlo de baja, archivalo."; si no ve todos los roles y puede retirar el visible, "Para darlo de baja, archivalo; si no te deja, pedíselo a un administrador." (puede haber un rol oculto que el usuario no puede retirar); si no puede retirar el rol visible (el Operador con un proveedor), "Para darlo de baja, pedíselo a un administrador." (P-F6). Quitar pide confirmación (C-12): "Conserva su historia: si se lo volvés a asignar, la recupera." | Historia 4.2, 4.3, P-8, P-F6 |
| BR-F7 | "Archivar" y "Restaurar" (S-22) aparecen si el usuario puede retirar **todos** los roles visibles del tercero (`canArchiveOrRestore`). Si un rol visible lo impide (el Operador con un proveedor), en su lugar: "Solo un administrador puede archivar a un proveedor." (o "restaurar", si está archivado). Si lo impide un rol que el usuario no ve, la UI no lo sabe de antemano: el servidor responde `403` y la ficha reemplaza el botón por el aviso "No podés archivar a esta persona o empresa. Para darlo de baja, pedíselo a un administrador." (o "restaurar … Pedíselo a un administrador."), que recibe el foco y queda mientras la ficha está abierta. El texto no menciona roles (§13.1, INV-F10, H-2). | Historia 5.5, P-1, P-7 |
| BR-F8 | Archivar no pide confirmación (se restaura desde la misma ficha, como DD-F9 de 002). Después de archivar, la ficha sigue abierta con el aviso de archivado (C-13) y "Restaurar". | Historia 5.1, P-7 |
| BR-F9 | El dato de referencia del empleado se muestra y se edita solo si llega en la respuesta (el servidor lo manda a quien puede dar de alta `employee`, el Administrador) y el usuario tiene `canManage('employee')`. Vacío: "Sin dato de referencia" con el botón "Cargar dato de referencia" (abre C-11 en modo `edit`, sin "Borrar dato de referencia"); con dato, "Cambiar dato de referencia". | Historia 3.4, P-10 |
| BR-F10 | Cada teléfono ofrece "Llamar" (`tel:`); "WhatsApp" (`https://wa.me/{whatsapp_number}`) solo si `whatsapp_number` no es `null`. Sin WhatsApp, el teléfono dice "WhatsApp no disponible para este número." y, a quien puede editar, "Para WhatsApp, escribilo con el código de área y sin el 15, por ejemplo 11 4567-8901." | Historia 2.5, 2.6, P-3, FR-007 |
| BR-F11 | El aviso de posibles duplicados (C-06) consulta el servidor 600 ms después del último cambio en un teléfono, el email o el documento, y enseguida al salir de ese campo, **solo** con criterios comparables: un teléfono con caracteres admitidos y de 6 a 15 números, un email con forma válida, un documento de 7, 8 u 11 números. Al editar (S-23), solo con los criterios que cambiaron respecto de los guardados, y excluyendo al tercero (`exclude_party_id`). Nunca frena "Guardar" ni pide confirmación (P-F3). | Historia 1.3, P-5, P-F3 |
| BR-F12 | Coincidencias que el usuario no ve (`hidden_match_count` > 0): "Además, hay {n} coincidencia(s) con alguien que no ves en tu agenda. Si creés que es la misma persona o empresa, consultá con un administrador." Sin nombres ni roles. | P-5 |
| BR-F13 | Una coincidencia archivada se marca "Archivado" y, si el usuario puede restaurarla (BR-F7 sobre sus roles visibles), ofrece "Restaurar y abrir": confirma que se descarta lo cargado (C-12), restaura y abre su ficha con `replace` (P-F4). Si el servidor rechaza la restauración con `403` (un rol que el usuario no ve), el formulario no se toca y "Restaurar y abrir" de esa coincidencia se reemplaza por un aviso neutro con el foco (§13.1). Toda coincidencia ofrece "Ver ficha". | Historia 1.3, 5, P-F4 |
| BR-F14 | La búsqueda pide al servidor 300 ms después de la última tecla, con el término sin espacios en los extremos; vacía equivale a sin búsqueda. La ayuda del campo dice: "Para buscar por teléfono o documento, escribí al menos 3 números." | Historia 1.2, P-6, ADR-032 |
| BR-F15 | Sin resultados para un término: "No encontramos «{término}»." con dos salidas: "Buscar también en archivados" (si no estaba marcado) y "Cargar a «{término}»" (lleva el término a S-21 como nombre, o como teléfono si tiene solo números y separadores, por `location.state`). | Historia 1.2, SC-001, ADR-033 |
| BR-F16 | Todo botón de envío queda deshabilitado con texto de progreso mientras la operación está en curso. Las escrituras de un mismo tercero van de a una (INV-F4): mientras una está pendiente, las otras acciones de la ficha quedan `aria-disabled` con su aspecto de deshabilitadas, y el botón de la acción en curso conserva el foco (DD-F17 de 002). | BR-F12 de 002 |
| BR-F17 | Salir de S-21 o S-23 con cambios sin guardar pide confirmación (textos del aviso de S-11 de 001). "Restaurar y abrir" (BR-F13) usa su propia confirmación y no la repite. | DD-F32 de 001 |
| BR-F18 | Un CUIT de 11 números con el dígito verificador incorrecto muestra, debajo del campo, "Revisá el CUIT: el último número no coincide. Podés guardarlo igual." (advertencia, no error; no frena el envío). Un documento que no tiene 7, 8 u 11 números es un error de campo. | Historia 1.5, P-4 |
| BR-F19 | Teléfonos del formulario: hasta 5 filas; la primera es "Principal"; "Usar como principal" la sube al primer lugar; "Agregar otro teléfono" desaparece con 5. Una fila sin número y sin etiqueta se ignora al enviar; con etiqueta y sin número es un error ("Escribí el número o quitá esta fila."). Dos filas con la misma forma exacta (los mismos números, con el mismo "+" o sin él) son un error en la segunda ("Ese número ya está en la lista."). | P-3, plan DD-7 |
| BR-F20 | Al enviar, el tercero necesita al menos un teléfono o un email: si falta, el error "Cargá al menos un teléfono o un email." va en el número de la primera fila y el foco va ahí. | P-2, plan DD-10 |
| BR-F21 | Un tercero archivado muestra en S-22 y S-23 el aviso C-13: "Está archivado: no aparece en la agenda ni se ofrece para operaciones nuevas. Podés editarlo y cambiar sus roles." En S-20, con "Incluir archivados", su fila lleva la marca "Archivado". | Historia 5.2, P-7 |
| BR-F22 | Si un campo de "Más datos" tiene un error al enviar (del cliente o del servidor), la sección se abre sola y el foco va al primer campo con error. | DD-F10 |
| BR-F23 | La ficha no muestra secciones de proyectos ni de saldos hasta 004 y 007 (P-9): ni títulos vacíos ni "Próximamente". | P-9 |

---

## 8. Requisitos no funcionales (`NFR-F`)

Siguen vigentes los NFR-F01 a NFR-F13 de 001 y los NFR-F de 002 que aplican a todas las pantallas
(NFR-F3, NFR-F4 y NFR-F5 de 002). Además:

| ID | Requisito | Valor | Cómo se mide |
|---|---|---|---|
| NFR-F1 | Presupuesto de JS | Cada chunk de S-20 a S-23 ≤ 40 KB gzip. **Objetivo** | Reporte de `vite build` (T-003-F604) |
| NFR-F2 | SC-001: alta desde el celular | (a) **Estructura**: desde S-20, "Nuevo {cliente}" → nombre → teléfono → "Guardar" (o Enter): 2 toques y 2 campos, sin elegir rol, **un** `POST`. (b) **Tiempo del sistema**: del toque en "Nuevo {cliente}" al campo "Nombre" enfocado ≤ **1 s**, y del toque en "Guardar" a la ficha con su `<h1>` ≤ **1 s**, p75, en Chromium con viewport 412×915, CPU 4x y red "Fast 4G" simulada. (c) **Persona**: cinco altas en un celular real, cada una **< 30 s**, desde "Inicio" hasta la ficha del cliente nuevo | (a) E2E (T-003-F601). (b) Script de T-003-F604: 1 calentamiento y 10 corridas, p75 = 8.ª de 10. (c) Protocolo de T-003-F603 (P-F9): lo hace el usuario con las pruebas manuales; se anotan los cinco tiempos y la mediana |
| NFR-F3 | Búsqueda incremental | INP ≤ 200 ms al tipear; resultados pintados ≤ **1 s** después de la última tecla (p75, mismas condiciones que NFR-F2 b), con el *debounce* de 300 ms incluido | Script de T-003-F604 sobre una empresa con 200 terceros sembrados por la API |
| NFR-F4 | Render de la lista | Una página de 20 filas se pinta ≤ 100 ms después de la respuesta (p75, CPU 4x); con 200 filas ya cargadas, "Ver más resultados" suma la página siguiente con INP ≤ 200 ms. 003 no virtualiza (DD-F4); la lección de NFR-F6 de 002 queda acotada por la paginación de a 20 | Script de T-003-F604 (como `render-catalogo.mjs` de 002). Serie final: 233 ms p75 con CPU 4x, frente al objetivo de 100 ms. Entre corridas con `memo`, el p75 varió de 219 a 233 ms; la línea base sin `memo` varió de 231 a 245 ms. Riesgo aceptado (DD-F23) |
| NFR-F5 | Objetivos táctiles | ≥ 44×44 CSS px en todo control, incluidos "Llamar", "WhatsApp", "Ver más resultados", los filtros (la tarjeta `<label>` entera) y las acciones de cada fila de teléfono; objetivos vecinos de una fila de la agenda y de una fila de teléfono separados ≥ 8 px (P-F3 de 002) | E2E con aserción de tamaño (T-003-F602) |
| NFR-F6 | Reflow y textos sin espacios | Sin scroll horizontal a 320 px. Nombres, emails, direcciones, notas, etiquetas y números largos sin espacios saltan de línea en cualquier punto (`overflow-wrap: anywhere`) en la fila de la agenda, el `<h1>` de la ficha, C-06, los diálogos y los toasts (§18 de 002) | E2E a 320 y 375 px con un tercero de nombre, email y notas de 120, 254 y 2.000 caracteres sin espacios (T-003-F602) |
| NFR-F7 | Largos | Los máximos del cliente se cuentan en *code points* (`countCodePoints`) y coinciden con el contrato: nombre 120, documento 20 caracteres recibidos, email 254, dirección 300, notas 2.000, número 30, etiqueta 30, búsqueda 100 | Unitarios (T-003-F101, T-003-F201) |
| NFR-F8 | Datos personales en el navegador | Ningún nombre, teléfono, email, documento ni término de búsqueda en la URL de la SPA (ADR-033), en `localStorage` ni en `sessionStorage` (NFR-F09 de 001), ni en la consola del navegador (`console.*` y errores no atrapados). Cubre el **cliente**; los registros del **despliegue** (URL y cuerpos de la API en el servidor, el proxy o el *tracing*) los cubren los requisitos D-1 y D-2 del plan (§12.3), que este NFR no reemplaza | Unitarios del hook de estado del historial (T-003-F102) + E2E que recorre la búsqueda, el alta y la ficha con valores canario ficticios y, después de cada paso, comprueba `page.url()`; captura además todos los mensajes de consola (`page.on('console')`, con el texto y los argumentos serializados) y los errores de página (`page.on('pageerror')`) desde el arranque, y falla si alguno contiene un canario (T-003-F601) |

---

## 9. Permisos en la UI: tres niveles por rol del tercero (P-1, plan DD-5 y §8.4)

### 9.1 Qué resuelve

El plan decide los permisos por **rol del tercero**, en tres niveles: **ver** el rol, **dar de alta
o editar** el contacto a través de él, y **retirarlo** (quitar el rol, archivar o restaurar). La UI
necesita las mismas respuestas para mostrar u ocultar filtros, botones y opciones de menú, sin
preguntar "¿es Operador?" (ADR-013: el rol del usuario solo lo interpreta la matriz).

### 9.2 Mecanismo

Una función pura sobre los `permissions` de `/me` (`useSession`, caché de 001) que replica la tabla
§8.4 del plan:

| Rol del tercero | `canSee` | `canManage` | `canRetire` |
|---|---|---|---|
| `customer` | `customers.manage` | `customers.manage` | `customers.manage` |
| `supplier` | `suppliers.view_contact` | `suppliers.manage_contact` | `party_finances.manage` |
| `employee` | `party_finances.manage` | `party_finances.manage` | `party_finances.manage` |
| `partner` | `party_finances.manage` | `party_finances.manage` | `party_finances.manage` |

Derivadas, sobre los roles **visibles** del tercero (`Party.roles` o `PartySummary.roles`, que el
servidor ya filtró):

| Derivada | Regla | Usa |
|---|---|---|
| `canEditContact(roles)` | algún rol con `canManage` | BR-F4 |
| `canArchiveOrRestore(roles)` | todos los roles con `canRetire` | BR-F7, BR-F13 |
| `removableRoles(roles)` | roles con `canRetire`, solo si hay más de uno (P-F6) | BR-F6 |
| `addableRoles(roles)` | roles no activos con `canManage` | BR-F5 |
| `visibleRoleFilters` | roles con `canSee` | BR-F1 |
| `manageableRoles` | roles con `canManage` | BR-F2, BR-F3 |

Firmas en §16.4. Los permisos llegan de `/me`, que el manejador global de `403` refresca (§12.4 de
001): si un Administrador le cambia el rol a alguien, la UI se ajusta en la próxima lectura de la
sesión.

### 9.3 Lo que la UI no puede saber (y no intenta adivinar)

- **Roles ocultos.** Para archivar, el servidor exige poder retirar **todos** los roles activos,
  incluidos los que el usuario no ve. Un Operador con un tercero que es cliente y empleado ve solo
  "Cliente" y la UI le ofrece "Archivar"; el servidor responde `403`. La UI no puede distinguir ese
  caso del de un tercero que es solo cliente, así que **ningún texto promete que archivar va a
  funcionar** cuando el usuario no ve todos los roles: la indicación del único rol visible dice
  "Para darlo de baja, archivalo; si no te deja, pedíselo a un administrador." (BR-F6). Si el
  servidor responde `403`, el botón se reemplaza por el aviso "No podés archivar a esta persona o
  empresa. Para darlo de baja, pedíselo a un administrador.", que recibe el foco y no menciona roles
  (BR-F7, §13.1, INV-F10). Es un caso raro y aceptado (H-2). Para el Administrador, que ve todos los
  roles, la indicación es exacta: "Para darlo de baja, archivalo."
- **El último rol.** El `409 invalid_state` de quitar un rol cuenta también los roles ocultos. Con
  P-F6 la UI nunca ofrece quitar el único rol visible, así que el Operador no puede hacer desaparecer
  de su agenda a alguien que además es empleado (R-10 del plan), y la UI no necesita distinguir
  "último rol" de "último rol visible".

**Vigilancia** (INV-F2): `abilities.test.ts` recorre la tabla §8.4 del plan con las listas de
`permissions` de `/me` del Administrador y del Operador (fixture de sesión según la matriz de 001
v0.7.0) y falla si algún nivel difiere. Ningún archivo de `features/parties/` compara
`session.user.role`.

---

## 10. Arquitectura

### 10.1 Capas y módulos (agrega a §9.1 de 001 y §10.1 de 002)

```mermaid
graph TB
    subgraph SPA["SPA (web/src)"]
        APP["app/<br/>router (rutas nuevas), AppShell (Agenda en la barra)"]
        subgraph PARTIES["features/parties/"]
            PAGES["PartiesPage, PartyNewPage,<br/>PartyPage, PartyEditPage"]
            PCOMP["components/<br/>PartyListItem, PartyForm, PhoneFieldList,<br/>PossibleDuplicatesNotice, PartyRoleList, ..."]
            PURE["abilities.ts, phones.ts, taxId.ts,<br/>schemas.ts, labels.ts (puros)"]
            PAPI["api.ts<br/>queries, mutaciones, cola por tercero"]
        end
        COMP["components/<br/>ConfirmDialog (+ returnFocusRef), FormDialog,<br/>ui/checkbox (nuevo)"]
        API["api/<br/>queryKeys (parties), types (alias de 003),<br/>schema (& Paths003), errorMessages (contextos y scopes)"]
        LIB["lib/<br/>useHistoryStateValue (nuevo), money, terminology,<br/>textLength, trimSpace, cuit"]
    end
    BACK["/api/v1 (party)"]
    APP --> PARTIES
    PAGES --> PCOMP
    PAGES --> PAPI
    PAGES --> PURE
    PAGES --> LIB
    PCOMP --> COMP
    PAPI --> API
    PURE --> LIB
    API --> BACK
```

Reglas de dependencia (las de §9.1 de 001, que vigila `importBoundaries.test.ts`):

- `features/parties/` no importa otras features salvo `features/auth/session`. No usa nada de
  `features/configuration/` (`usePendingFocus` resuelve un problema de listas que 003 no tiene,
  DD-F8). Cuando 004 necesite elegir un cliente, lo que comparta se mueve a `api/` o `components/`
  en su spec (P-F19 de 001).
- `components/` no importa `api/`: los componentes de presentación reciben los textos ya armados con
  la terminología y los permisos ya calculados.
- `lib/useHistoryStateValue.ts` depende solo de React Router; lo usará cualquier lista con búsqueda
  de 004 a 010 (ADR-033).

### 10.2 Invariantes del diseño (`INV-F`)

Propiedades que se rompen **sin que falle la compilación**. Cada una tiene su test.

| ID | Invariante | Test |
|---|---|---|
| INV-F1 | **Ningún dato personal en la URL de la SPA** (ADR-033). El término de búsqueda vive en `location.state` (`useHistoryStateValue`), y el nombre o teléfono precargado de S-21 también. La URL de la SPA solo lleva ids (UUID), `role` e `include_archived`. Se rompe si alguien pasa `q` a `useSearchParams` o arma un `to` con un dato del formulario | `useHistoryStateValue.test.tsx` (T-003-F102); `PartiesPage.test.tsx` (la URL del router de memoria después de buscar, T-003-F202); E2E con `page.url()` (T-003-F601) |
| INV-F2 | La tabla de permisos del cliente (`partyAbilities`) da el mismo resultado que §8.4 del plan para cada rol del tercero y cada rol de usuario; ninguna pantalla de 003 decide con `session.user.role` | `abilities.test.ts` (T-003-F101) + regla de revisión (ESLint `no-restricted-syntax` sobre `user.role` en `features/parties/`) |
| INV-F3 | Ningún texto visible de 003 escribe "cliente(s)": lo arma con `useTerminology()` (INV-F1 de 002 sin cambios; la vigilancia de 002 ya recorre `features/parties/`) | `terminologyLiterals.test.ts` (002) |
| INV-F4 | **Las escrituras de un tercero van de a una**: `PATCH`, `PUT` y `DELETE` de roles, archivar y restaurar comparten el `scope` `party:{id}` y la clave de mutación `['parties','write',id]`; cada respuesta se escribe en `['parties','detail',id]` dentro de la cola, cancelando antes las lecturas en vuelo de esa clave. Mientras `usePartyWritePending(id)` es verdadero, las demás acciones de escritura de S-22 quedan `aria-disabled` y "Guardar cambios" de S-23 queda deshabilitado (lección de `inItemQueue`, revisión 1 del PR #84 de 002) | `api.test.tsx` (hooks reales con MSW): con la primera escritura retenida, la segunda no llega a la red; al liberar la primera, sale la segunda; la caché tiene la respuesta de cada una, en orden, y al final la de la segunda. `PartyPage.test.tsx`: mientras una escritura espera, las demás acciones están `aria-disabled` (T-003-F401 y T-003-F501). El test de la cola cubre las cinco escrituras de la ficha: quitar un rol, archivar y restaurar, cada una retenida y seguida de otra escritura del mismo tercero, y el `PATCH` de S-23 (T-003-F204); una mutación que quita el `scope` de cualquiera de ellas hace fallar su fila |
| INV-F5 | Un `PATCH` de S-23 lleva solo las claves que cambiaron respecto de la **base del formulario** (el tercero con el que se inició o se reinició), nunca `null` en `name`, `kind` ni `phones`, y `phones` completo si cambió algo de la lista (números, etiquetas u orden). Si nada cambió, no sale ningún request. Una relectura posterior del tercero (refetch al enfocar) no cambia la base (INV-F9 y DD-F17 de 002) | `schemas.test.ts` (`partyChanges`, T-003-F201) + `PartyEditPage.test.tsx` (T-003-F204) |
| INV-F6 | Un error del servidor en `phones.N.*` se muestra en la fila del formulario que produjo el elemento N del pedido, no en la fila N del formulario: las filas vacías se descartan antes de enviar y `toPartyCreate` y `partyChanges` devuelven el mapa `phoneRows` | `schemas.test.ts` (T-003-F201) + `PartyNewPage.test.tsx` (un `422` en `phones.1.number` con una fila vacía en medio, T-003-F203) |
| INV-F7 | El aviso de duplicados nunca frena el alta ni la edición: "Guardar" no espera la consulta ni su error, y ninguna confirmación se interpone por haber coincidencias | `PossibleDuplicates.test.tsx` (guardar con la consulta retenida y con la consulta fallida, T-003-F301) |
| INV-F8 | La agenda muestra a cada tercero una sola vez aunque una fila se repita entre páginas (plan DD-19: con altas concurrentes, una fila puede repetirse): las páginas se unen por `id` conservando la primera aparición | `PartiesPage.test.tsx` (T-003-F202) |
| INV-F9 | El foco nunca queda en `<body>`: al quitar una fila de teléfono va al número de la fila que ocupa su lugar, o al de la anterior, o a "Agregar otro teléfono"; al usar un teléfono como principal, al número de esa fila en su lugar nuevo; al quitar un rol, a "Quitar rol" del rol siguiente, o del anterior, o a "Agregar rol"; tras archivar, a "Restaurar" de C-13; tras restaurar, a "Archivar"; tras un `403` en "Restaurar y abrir" de C-06, al aviso que reemplaza el botón en esa coincidencia; tras "Ver más resultados", el foco queda en ese botón; si el botón desaparece (no hay más), va al enlace de la primera fila nueva, y si la página no agregó filas (llegó vacía, o solo con filas repetidas, INV-F8), al encabezado "Resultados" (`<h2 tabIndex={-1}>`, siempre presente con la lista) | Tests de cada pantalla (T-003-F201, F202, F401, F501) |
| INV-F10 | Ningún texto revela roles ocultos: los de `403` y `404` en terceros son neutros (§13.1), el de `hidden_match_count` no dice qué rol ni quién (BR-F12), y la UI no tiene textos de "empleado" o "socio" fuera de lo que habilita `canSee` | `partyErrorMessages.test.ts` (T-003-F101) + tests de pantalla con sesión de Operador |
| INV-F11 | **Los resultados a la vista corresponden al término a la vista**: mientras se busca un término nuevo, la lista anterior se muestra marcada (`aria-busy`, "Buscando…"); si la lectura del término nuevo falla, la lista anterior no queda como si fuera el resultado: se reemplaza por el error con "Reintentar". Sale un pedido por término asentado (*debounce*); una respuesta vieja nunca pisa a una nueva (clave de query por término) | `PartiesPage.test.tsx` (T-003-F202) |
| INV-F12 | Los enlaces externos se arman solo con datos validados: `https://wa.me/` + `whatsapp_number` (que cumple `^[0-9]{8,15}$`; si no, no hay enlace) y `tel:` + "+" opcional y los dígitos de `number`. Nunca con texto libre del usuario sin pasar por esas funciones | `phones.test.ts` (T-003-F101) |
| INV-F13 | **El foco de llegada lo pone solo `RootLayout`**: ninguna pantalla ni componente de 003 llama a `focus()`, `setFocus` o `autoFocus` al montarse o cuando cambian sus datos. Un destino distinto del `<h1>` se declara con `useInitialFocus` (DD-F21, §18.1). Los movimientos de foco por una acción del usuario (INV-F9, errores al enviar) no cambian. Se rompe sin que falle la compilación si `PartyForm` vuelve a enfocar en un efecto propio (tras navegar, `RootLayout` se lo saca) o si `PartyPage` vuelve a enfocar su `<h1>` cuando cambia `party` (un refetch o una escritura le quita el foco a la acción, contra INV-F9) | `PartyNewPage.test.tsx` navegando desde S-20 y `PartyPage.test.tsx` con un refetch que trae datos nuevos (T-003-F203); `initialFocus.test.tsx` (T-003-F205) |
| INV-F14 | **"Sin permiso" sale del servidor**: en 003, `ForbiddenState` aparece solo si un pedido de la pantalla recibió `403 forbidden` **y** la sesión releída por el manejador global de 001 no tiene `customers.manage`. Ninguna pantalla corta con `useCan('customers.manage')` ni lo pasa al `enabled` de una query. Se rompe sin que falle la compilación si una pantalla vuelve a `if (!useCan(...)) return <ForbiddenState/>` o apaga su lectura con el permiso en caché | `PartiesPage.test.tsx`, `PartyNewPage.test.tsx`, `PartyPage.test.tsx` (T-003-F203); `PartyEditPage.test.tsx` (T-003-F204) |

---

## 11. Modelo de estado

### 11.1 Clasificación de cada pieza nueva

| Pieza | Categoría | Dónde vive | Notas |
|---|---|---|---|
| Páginas de la agenda (`PartyList[]`) | Server state | `['parties','list', { q, role, includeArchived }]` (`useInfiniteQuery`, `GET /parties`) | Una entrada por combinación de filtros; las páginas se unen por `id` (INV-F8) |
| Un tercero (`Party`) | Server state | `['parties','detail', id]` (`GET /parties/{id}`) | S-22 y S-23 se pueden recargar. No se siembra desde la lista: `PartySummary` no tiene todos los campos (DD-F18) |
| Posibles duplicados (`PossibleDuplicates`) | Server state | `['parties','duplicates', criterios]` (`POST /parties/possible-duplicates`, como query: es una consulta, plan DD-21) | Clave con los criterios normalizados en el cliente; `gcTime` 60 s |
| Permisos por rol del tercero | Derivado | `usePartyAbilities()` sobre `['session']` | No se guarda (§9) |
| Terminología | Derivado | `useTerminology()` (002) | |
| ¿Hay una escritura pendiente en este tercero? | Derivado | `usePartyWritePending(id)` = `useIsMutating({ mutationKey: ['parties','write',id] }) > 0` | Decide BR-F16 e INV-F4 |
| Término de búsqueda **asentado** | Client state en el historial | `location.state.partySearch` vía `useHistoryStateValue` (ADR-033) | Sobrevive a atrás/adelante y a recargar la pestaña; no va en la URL |
| Texto que se está tipeando en el buscador | Client local | `useState` de `PartiesPage` | Se asienta a los 300 ms (BR-F14) |
| Filtro de rol, incluir archivados | URL state | `?role=…&include_archived=1` en `/parties` | Compartible y recargable: no son datos personales |
| Rol preelegido del alta | URL state | `?role=…` en `/parties/new` | |
| Nombre o teléfono precargado del alta | Estado de navegación | `location.state.prefill` (BR-F15, ADR-033) | Se pierde al abrir en otra pestaña (aceptado) |
| Valores del formulario, errores, "Más datos" abierto | Client local | React Hook Form y `useState` | Valores iniciales copiados de la caché (permitido por INV-F01 de 001) |
| Diálogo abierto (C-11, C-12) y su disparador | Client local | `useState` de `PartyPage` / `PartyNewPage` | El disparador sirve para devolver el foco |
| ¿El servidor rechazó archivar o restaurar este tercero? | Client local | `useState` de `PartyPage` (`'archive' \| 'restore' \| null`) | Lo arma un `403` en `partyArchive` o `partyRestore` (BR-F7); reemplaza el botón por el aviso. Se pierde al salir de la ficha: la próxima vez se vuelve a ofrecer (la sesión se relee y los permisos pueden haber cambiado) |
| Coincidencias de C-06 cuya restauración rechazó el servidor | Client local | `useState` de `PartyNewPage` / `PartyEditPage` (conjunto de ids) | Lo arma un `403` en "Restaurar y abrir" (BR-F13); en esa coincidencia, el botón se reemplaza por el aviso, también si la consulta de duplicados se repite y la vuelve a traer. Se pierde al salir del formulario |
| Texto de las regiones vivas (resultados de la búsqueda, "Se agregaron 20…", duplicados encontrados) | Client local | `LiveRegion` de cada pantalla | INV-F19 de 001 |

Sin store ni Context nuevo. Ningún dato de terceros se copia fuera de la caché (INV-F01 de 001).

### 11.2 Configuración de las queries

| Query | `staleTime` | Otras opciones | Por qué |
|---|---|---|---|
| `['parties','list', …]` | 30 s (el de 001) | `placeholderData: keepPreviousData`; `getNextPageParam`: `has_more ? offset + 20 : undefined`; `limit` 20 | Mientras se tipea, la lista anterior queda a la vista (INV-F11); otra persona puede cargar terceros: el refetch al enfocar los trae |
| `['parties','detail', id]` | 30 s | — | Ídem |
| `['parties','duplicates', …]` | 30 s | `gcTime` 60 s; `enabled` solo con criterios comparables (BR-F11) | La consulta es idempotente (plan DD-21); reintentos de 001 (red y `503`) |

Reintentos, `networkMode` y manejadores globales: los de §10.2 de 001, sin cambios. Toda respuesta
llega con `Cache-Control: no-store`: la única copia de los datos personales en el cliente es la
memoria de TanStack Query, que se vacía al cerrar la sesión.

### 11.3 Claves e invalidación

```ts
// src/api/queryKeys.ts — se agrega
parties: {
  all: ['parties'] as const,
  lists: ['parties', 'list'] as const,
  list: (filters: PartyListFilters) => ['parties', 'list', filters] as const,
  detail: (id: string) => ['parties', 'detail', id] as const,
  duplicatesAll: ['parties', 'duplicates'] as const,
  duplicates: (probe: PossibleDuplicatesQuery) => ['parties', 'duplicates', probe] as const,
  write: (id: string) => ['parties', 'write', id] as const,   // mutationKey (INV-F4)
},
```

| Mutación | Endpoint | Efecto en la caché |
|---|---|---|
| Crear | `POST /parties` | `setQueryData(detail(id), respuesta)`; `invalidateQueries(lists)` y `removeQueries(duplicatesAll)`, sin esperar (S-21 navega a la ficha: ninguna lista tiene observadores) |
| Editar datos | `PATCH /parties/{id}` | Cola del tercero. `cancelQueries(detail(id))` y `setQueryData(detail(id), respuesta)`; `invalidateQueries(lists)` y `removeQueries(duplicatesAll)`, sin esperar |
| Asignar rol o cambiar sus datos | `PUT /parties/{id}/roles/{role}` | Cola del tercero. `cancelQueries` + `setQueryData(detail(id), respuesta)`; `invalidateQueries(lists)` |
| Quitar rol | `DELETE /parties/{id}/roles/{role}` (`204`) | Cola del tercero. Si al tercero en caché le queda al menos un rol visible sin ese: `cancelQueries` + `setQueryData(detail(id), sin ese rol)` e `invalidateQueries(detail(id))` en segundo plano. Si no le quedaría ninguno (solo con una ficha vieja): `invalidateQueries(detail(id))` esperado; si responde `404`, rige §13.1. Siempre `invalidateQueries(lists)` (DD-F8) |
| Archivar / restaurar | `POST /parties/{id}/archive` / `restore` | Cola del tercero. `cancelQueries` + `setQueryData(detail(id), respuesta)`; `invalidateQueries(lists)` y `removeQueries(duplicatesAll)` |
| `404` en cualquier operación por id | — | `removeQueries(detail(id))` + `invalidateQueries(lists)` |
| `409 invalid_state` al quitar un rol | — | `invalidateQueries(detail(id))` (la ficha estaba vieja) |
| `422` | — | Nada (el formulario conserva lo escrito) |

**¿Hace falta la "lista no confirmada" de 002?** (DD-F15 a DD-F17 de 002). Revisado caso por caso:
en 003 ninguna decisión se toma con una lista que una lectura dejó vieja. Las acciones sobre un
tercero están en su ficha, no en la lista, así que nada desaparece de la agenda por una acción hecha
en ella y no hay un destino de foco que elegir sobre filas viejas. La ficha se confirma con la
respuesta de cada escritura (todas devuelven `Party`), salvo quitar un rol, que responde `204` y se
resuelve en DD-F8 sin depender de una relectura. Si la relectura de la agenda falla al volver de una
ficha, se ve la agenda de antes (un archivado todavía listado, por ejemplo) hasta la próxima lectura
buena; abrir esa fila lee la ficha del servidor. Es el mismo riesgo aceptado que RF-11 de 002 (RF-9
de este documento).

### 11.4 Concurrencia

- **Entre usuarios** (spec, casos borde): `PATCH` y `PUT` son *last-write-wins*, sin versión ni
  `ETag` en el contrato. Cada cambio se guarda completo y gana el último. La UI muestra siempre lo
  que respondió el servidor y reinicia el formulario con la respuesta. Como el `PATCH` lleva solo lo
  que la persona tocó (INV-F5), dos personas que cambian campos distintos no se pisan; si las dos
  cambian los teléfonos, gana la lista del último (la lista viaja completa, plan DD-18).
- **Dentro de la pestaña**: las escrituras de un tercero van en cola (INV-F4). Sin cola, archivar y
  enseguida sumar un rol podían responder en otro orden y dejar en la caché `archived: false` para un
  tercero archivado, el defecto que 002 encontró en el catálogo.
- **Búsqueda**: un pedido por término asentado; la clave de query incluye el término, así que una
  respuesta vieja nunca se escribe donde se lee la nueva. TanStack Query cancela la lectura de un
  término que dejó de observarse (S-F1).
- **Doble toque**: botones deshabilitados (o `aria-disabled`) mientras su operación está pendiente
  (BR-F16).

---

## 12. Contrato de consumo del API

### 12.1 Endpoints consumidos

| Método | Ruta (`/api/v1`) | Pantallas | Hook | Respuesta | Fase del backend |
|---|---|---|---|---|---|
| GET | `/me` | Todas (permisos) | `useSession`, `usePartyAbilities` | `SessionInfo` (`permissions` con `suppliers.manage_contact`) | 2 (contrato de 001 v0.7.0) |
| GET | `/settings/labels` | Todas (nombre de "Cliente") | `useTerminology` | `Labels` | 002 |
| GET | `/parties?q&role&include_archived&limit&offset` | S-20 | `useParties` | `PartyList` | 4 |
| POST | `/parties` | S-21 | `useCreateParty` | `Party` (201) | 4 |
| GET | `/parties/{partyId}` | S-22, S-23 | `useParty` | `Party` | 4 |
| PATCH | `/parties/{partyId}` | S-23 | `useUpdateParty` | `Party` | 4 |
| POST | `/parties/possible-duplicates` | S-21, S-23 (C-06) | `usePossibleDuplicates` | `PossibleDuplicates` | 5 |
| PUT | `/parties/{partyId}/roles/{role}` | S-22 (C-10, C-11) | `useAssignPartyRole` | `Party` | 6 |
| DELETE | `/parties/{partyId}/roles/{role}` | S-22 (C-10) | `useRemovePartyRole` | — (204) | 6 |
| POST | `/parties/{partyId}/archive` | S-22 | `useArchiveParty` | `Party` | 7 |
| POST | `/parties/{partyId}/restore` | S-22, C-06 | `useRestoreParty` | `Party` | 7 |

"Fase del backend": una ruta solo se consume en `main` después de mergeada esa fase (tabla de
coordinación de `tasks.md`). Los tests con MSW no la necesitan. **Canónico**: el contrato de 003; los
tipos del cliente son derivados y nunca se escriben a mano.

### 12.2 Tipos derivados

```ts
// src/api/types.ts — se agrega (alias de los tipos generados; nunca escritos a mano)
import type { components as C003 } from './generated/003';
type S3 = C003['schemas'];

export type Party = S3['Party'];
export type PartySummary = S3['PartySummary'];
export type PartyList = S3['PartyList'];
export type PartyRole = S3['PartyRole'];          // 'customer' | 'supplier' | 'employee' | 'partner'
export type PartyKind = S3['PartyKind'];          // 'person' | 'company'
export type PayPeriod = S3['PayPeriod'];          // 'hour' | 'day' | 'week' | 'fortnight' | 'month'
export type ReferencePay = S3['ReferencePay'];
export type Phone = S3['Phone'];
export type PhoneInput = S3['PhoneInput'];
export type RoleAssignment = S3['RoleAssignment'];
export type PartyCreate = S3['PartyCreate'];
export type PartyUpdate = S3['PartyUpdate'];
export type RoleAssign = S3['RoleAssign'];
export type PossibleDuplicatesQuery = S3['PossibleDuplicatesQuery'];
export type PossibleDuplicates = S3['PossibleDuplicates'];
export type PossibleDuplicate = S3['PossibleDuplicate'];
export type MatchField = S3['MatchField'];        // 'phone' | 'email' | 'tax_id'
export interface PartyListFilters { q: string; role: PartyRole | null; includeArchived: boolean }
```

Formas (el valor es el tipo):

```json
{ "id": "string (uuid)", "name": "string (1..120)", "kind": "person | company",
  "tax_id": "string (7, 8 u 11 dígitos) | null",
  "phones": [ { "number": "string (1..30)", "label": "string (1..30) | null",
                "whatsapp_number": "string (8..15 dígitos) | null" } ],
  "email": "string (..254) | null", "address": "string (..300) | null", "notes": "string (..2000) | null",
  "roles": [ { "role": "customer | supplier | employee | partner",
               "reference_pay": { "amount": { "amount_cents": "integer", "currency": "ARS | USD" },
                                  "period": "hour | day | week | fortnight | month" } } ],
  "archived": "boolean", "created_at": "ISO-8601 string", "updated_at": "ISO-8601 string" }

{ "items": [ { "id": "string (uuid)", "name": "string", "kind": "person | company",
               "roles": ["PartyRole"], "primary_phone": "Phone | null",
               "email": "string | null", "archived": "boolean" } ],
  "has_more": "boolean" }

{ "matches": [ { "party": "PartySummary", "matched_on": ["phone | email | tax_id"] } ],
  "hidden_match_count": "integer (>= 0)" }
```

Los enumerados que la UI traduce a texto (`PartyRole`, `PartyKind`, `PayPeriod`, `MatchField`) se
mapean con `Record<Enum, …>`: un valor nuevo en el contrato **no compila** hasta tener su texto (como
`ErrorCode`, INV-F05 de 001). `PartyRole` con la terminología: `partyRoleLabels(t)` devuelve el
singular y el plural de `customer` desde `t.customer`.

### 12.3 Paso de *bundle* multi-spec (como §12.3 de 002)

1. `web/redocly.yaml` suma la entrada `'003'` (`root: ../specs/003-terceros/contracts/openapi.yaml`,
   salida `./src/api/generated/003.ts`).
2. `src/api/schema.ts`: `export type paths = Paths001 & Paths002 & Paths003`.
3. `schema.test-d.ts` afirma que las rutas de 001, 002 y 003 son disjuntas (`AssertDisjoint`) y que
   `Money` de `ReferencePay` es el de 001.
4. Requisito de orden: el contrato de 003 referencia componentes de 001 y requiere su v0.7.0; no se
   agrega a `web/redocly.yaml` hasta que el checkpoint de la Fase 2 del backend haya demostrado cero
   `$ref` sin resolver (T-003-B201) y el contrato de 001 esté en v0.7.0 en `main` (T-003-B205, que
   ya regenera `generated/001.ts`).

### 12.4 ¿El API manda algo que el cliente no debería ver?

Revisado contra el contrato: el servidor filtra los terceros no visibles (`404` y fuera de listas),
los roles que el usuario no ve y el dato de referencia del empleado a quien no puede dar de alta ese
rol (plan INV-6, barrido T-003-B603). `hidden_match_count` revela que un dato existe en un tercero
oculto dentro de la misma empresa: aceptado por P-5. Las respuestas no traen saldos ni movimientos.
**Sin hallazgos de filtración.** Del lado del cliente, la responsabilidad es no sacar esos datos de
la memoria: ni a la URL (ADR-033), ni al almacenamiento local, ni a la consola (NFR-F8).

---

## 13. Errores

### 13.1 Contextos nuevos de `messageForError` y textos

`ErrorContext` suma `'party'` (agenda, ficha, alta y edición), `'partyRole'` (asignar y quitar
roles, dato de referencia), `'partyArchive'` (archivar), `'partyRestore'` (restaurar, desde la ficha o desde
"Restaurar y abrir" de C-06) y `'partyDuplicates'` (consulta de duplicados). Archivar y restaurar
tienen contextos distintos porque sus textos de `403` difieren y `messageForError` no recibe la operación. El resto del mapa no cambia. Ningún código nuevo en `ErrorCode` (plan DD-12).

| `code` | Contexto | Título / descripción | Comportamiento |
|---|---|---|---|
| `not_found` | `party` | "No encontramos a esta persona o empresa." / "Puede que ya no esté en tu agenda o que el enlace esté mal." | S-22 y S-23: estado "No encontrado" con "Volver a la agenda"; S-21 no lo recibe. El texto es el mismo para "no existe", "otra empresa" y "no la ves" (INV-F10) |
| `not_found` | `partyRole`, `partyArchive`, `partyRestore` | Ídem | Diálogo cerrado; `removeQueries(detail)`; S-22 pasa a "No encontrado" |
| `forbidden` | `party` | Texto de 001 ("No tenés permiso para hacer esto." / "Si lo necesitás, pedíselo a un administrador.") | Manejador global (toast y relectura de la sesión). Si la sesión releída ya no tiene `customers.manage`, la pantalla pasa a "Sin permiso" (`ForbiddenState`; S-20 a S-23, INV-F14). Si lo tiene, la pantalla queda montada y, si se perdió el permiso de la acción, sin la acción (en S-21: `FormAlert` y casillas recalculadas) |
| `forbidden` | `partyRole` | "No tenés permiso para cambiar ese rol." / "Si hace falta, pedíselo a un administrador." | Toast; la ficha se relee |
| `forbidden` | `partyArchive` (archivar) o `partyRestore` (restaurar), en la **ficha** (S-22: "Archivar" o "Restaurar") | `partyArchive`: "No podés archivar a esta persona o empresa." / "Para darlo de baja, pedíselo a un administrador."; `partyRestore`: "No podés restaurar a esta persona o empresa." / "Pedíselo a un administrador." | **Sin toast**: el botón se reemplaza por ese aviso (`FormAlert` `warning`, anunciado), que recibe el foco (`tabIndex={-1}`) y queda mientras la ficha está abierta (§11.1). El manejador global relee la sesión. Es el caso de roles ocultos (§9.3, H-2): el texto no los menciona (INV-F10) |
| `forbidden` | `partyRestore`, en el **aviso de duplicados** (C-06: "Restaurar y abrir", en S-21 o S-23) | "No podés restaurar a esta persona o empresa." / "Pedíselo a un administrador." | La misma forma que en la ficha, en la coincidencia: C-12 se cierra; **sin toast**; "Restaurar y abrir" de esa coincidencia se reemplaza por el aviso (`FormAlert` `warning`, anunciado), que recibe el foco; "Ver ficha" sigue. **El formulario queda intacto** (valores, errores, "Más datos" y el aviso de salida). El rechazo se recuerda mientras el formulario está abierto (§11.1). No hay navegación. El manejador global relee la sesión. No menciona roles (INV-F10). Por qué la misma forma: en las dos superficies desaparece el botón que tenía el foco y la acción no va a funcionar en esta visita; un toast se pierde y dejaría el botón para repetir el mismo `403` |
| `invalid_state` | `partyRole` | "No se puede quitar el único rol." / "Para darlo de baja, archivalo." | Diálogo cerrado; toast; `invalidateQueries(detail)`. Con BR-F6 solo pasa con una ficha vieja. Sugerir archivar es correcto acá: el `409` dice que era el único rol activo, contando los ocultos, y quien quiso quitarlo puede retirarlo, así que también puede archivar. Desde 004 (P-3, RoleUsage), al quitar el rol customer el 409 también puede deberse a {proyectos} sin archivar: para ese rol rige 004/ui.md §13.1 “409 quitar rol de {cliente}”; para los demás, este texto |
| `invalid_state` | otros | Sin cambios (textos de 001 y 002) | |
| `validation_failed` | `party`, `partyRole` | "Revisá los datos marcados." | `applyServerFieldErrors` con el *scope* `party` o `referencePay` (§13.2) y el mapa `phoneRows` (INV-F6); campos desconocidos → error general "No pudimos guardar los datos." / "Recargá la página y probá de nuevo." |
| `malformed_request` | todos | Texto de 001, con `requestId` | Bug del cliente (p. ej. `null` en `phones` o un `PATCH` vacío: INV-F5 lo evita) |
| `payload_too_large`, `unsupported_media_type` | todos | Texto de 001 | Bug del cliente (los textos están acotados por los máximos) |
| `service_unavailable`, `internal`, red | todos | Textos de 001 | Formularios y diálogos conservan lo cargado y ofrecen reenviar; acciones de la ficha: toast; carga de pantalla: `ErrorState` con "Reintentar" |
| cualquiera | `partyDuplicates` | "No pudimos comprobar si ya está en la agenda." | Línea dentro de C-06 con "Reintentar"; **no** bloquea "Guardar" (INV-F7) |

Errores de carga: "No pudimos cargar la agenda." (S-20, primera carga), "No pudimos buscar
«{término}»." (S-20, término nuevo, INV-F11), "No pudimos cargar más resultados." (S-20, "Ver más",
`FormAlert` con "Reintentar" en el lugar del botón), "No pudimos cargar los datos." (S-22 y S-23),
siempre con la descripción de `messageForError` y "Reintentar".

**Sesión vencida (`401`) a mitad del alta**: rige §12.4 de 001. Lo cargado se pierde (DD-F5 de 001:
no se guarda en el navegador, NFR-F8); el aviso de `/login` dice "Los cambios que no habías guardado
se perdieron." El alta tiene pocos campos (SC-001) y el riesgo es bajo.

### 13.2 Errores de campo: *scopes* `party` y `referencePay`

`FieldScope` suma `'party'` y `'referencePay'`. Para buscar el texto, la ruta se normaliza:
`phones.N.number` → `phones.number`, `phones.N.label` → `phones.label`;
`employee_reference_pay.…` y `reference_pay.…` → `amount`, `amount.amount_cents`, `amount.currency`,
`period`. Los máximos salen de la misma tabla que los mensajes (como `scopeMaximums` de 002).

| Scope | Campo | `required` | `too_long` | `invalid_format` | `invalid_value` |
|---|---|---|---|---|---|
| `party` | `name` | "Escribí el nombre." | "…(máximo 120 caracteres)." | — | "Revisá este dato." |
| `party` | `kind` | — | — | — | "Elegí persona o empresa." |
| `party` | `tax_id` | — | "…(máximo 20 caracteres)." | "Escribí 7 u 8 números (DNI) u 11 (CUIT o CUIL)." | — |
| `party` | `email` | — | "…(máximo 254 caracteres)." | "Ingresá un email válido, por ejemplo nombre@empresa.com" | — |
| `party` | `address` / `notes` | — | "…(máximo 300 caracteres)." / "…(máximo 2.000 caracteres)." | — | "Revisá este dato." |
| `party` | `phones` (lista) | "Cargá al menos un teléfono o un email." (en el número de la primera fila, BR-F20) | "Podés cargar hasta 5 teléfonos." (error general) | — | — |
| `party` | `phones.number` | "Escribí el número o quitá esta fila." | "…(máximo 30 caracteres)." | "Escribí entre 6 y 15 números. Podés usar espacios, guiones, puntos, paréntesis y un + al principio." | "Ese número ya está en la lista." |
| `party` | `phones.label` | — | "…(máximo 30 caracteres)." | — | "Revisá este dato." |
| `party` | `roles` | "Elegí al menos un rol." | — | — | — (`roles.N`: error general, bug) |
| `referencePay` | `amount` / `amount.amount_cents` | "Escribí el importe." | — | — | "El importe es demasiado grande." |
| `referencePay` | `amount.currency` | "Elegí la moneda." | — | — | "Elegí la moneda." |
| `referencePay` | `period` | "Elegí el período." | — | — | "Elegí el período." |

`knownFields` de S-21 y S-23 incluye las rutas con índice de 0 a 4 (`phones.0.number` …
`phones.4.label`); antes de aplicarlas, el índice del pedido se traduce a la fila del formulario con
`phoneRows` (INV-F6). El cliente valida lo mismo antes de enviar, así que estos `422` solo aparecen
si cliente y servidor se desalinean.

---

## 14. Pantallas

Convenciones de 001 (§13 de 001): un `<h1>` por pantalla con foco al llegar (salvo S-21, que declara
su foco inicial: DD-F21, §18.1), `document.title` =
"{h1} · {Empresa}", validación al enviar y después al cambiar, errores de campo con
`aria-describedby`, error general en `FormAlert` arriba del botón. Leyenda de los wireframes: `[___]`
campo, `( )`/`(•)` opción, `[ ]`/`[x]` casilla, `[ Botón ]`, letras = zonas. Los ejemplos usan una
empresa con los nombres por defecto ("Cliente") y datos ficticios.

### 14.1 S-20 Agenda (`/parties`) · Historia 1.2, 5.1, 5.2; FR-004, FR-006

```text
┌──────────────────────────────────┐
│ Agenda                           │
│ A [ + Nuevo cliente ]            │  ← enlace con aspecto de botón (BR-F2)
│ B Buscar                         │
│   [_____________________________]│  ← type="search"
│   Para buscar por teléfono o     │
│   documento, escribí al menos 3  │
│   números.                       │
│ F Mostrar                        │
│   (•) Todos   ( ) Clientes       │
│   ( ) Proveedores ( ) Empleados  │  ← Empleados y Socios: solo Admin.
│   ( ) Socios                     │
│   [ ] Incluir archivados         │
│ V (región viva: "20 resultados.  │
│    Hay más.")                    │
│ R Resultados                     │  ← <h2 tabIndex={-1}> (INV-F9)
│ L ┌──────────────────────────────┐ │
│   │ Juan Pérez                   │ │  ← el nombre es el enlace a la ficha
│   │ Cliente · Proveedor          │ │
│   │ 11 4567-8901 · Celular       │ │
│   │ [ Llamar ]   [ WhatsApp ]    │ │
│   └──────────────────────────────┘ │
│   ┌──────────────────────────────┐ │
│   │ Vidriería Norte              │ │
│   │ Proveedor                    │ │
│   │ 011 15 4321-0000             │ │
│   │ [ Llamar ]                   │ │  ← sin whatsapp_number
│   └──────────────────────────────┘ │
│   ┌──────────────────────────────┐ │
│   │ Laura Díaz      [Archivado]  │ │  ← solo con "Incluir archivados"
│   │ Cliente                      │ │
│   │ laura@example.test           │ │  ← sin teléfono: el email
│   └──────────────────────────────┘ │
│ M [ Ver más resultados ]         │
└──────────────────────────────────┘
```

- **A**: "Nuevo {rol del filtro}" (BR-F2), `Link` a `/parties/new?role=…`. Con la agenda vacía y sin
  búsqueda, lo repite el estado vacío.
- **B**: `<form role="search">` con `<label>` visible "Buscar", `type="search"`, `enterkeyhint="search"`,
  `autocomplete="off"`. Enter no navega ni envía nada (el *debounce* ya busca); Esc limpia (nativo).
  Mientras corre una búsqueda nueva, al lado del campo "Buscando…" (texto, `aria-hidden`; el estado
  lo anuncia V cuando llega el resultado).
- **F**: `RadioGroup` con `<legend>` "Mostrar" (BR-F1; opciones con la terminología) y la casilla
  "Incluir archivados" (F5 de `tasks.md`). Los dos cambian la URL con `replace` (no llenan el
  historial) y conservan el término asentado.
- **V**: `LiveRegion` que se monta vacía y anuncia, cuando llega el resultado de un término o filtro
  nuevo: "{n} resultados." / "{n} resultados. Hay más." / "Sin resultados para «{término}»." Nunca
  por cada tecla.
- **L**: `<ul>` en el orden del servidor (sin búsqueda, alfabético; con búsqueda, primero los que
  empiezan con el término). Cada fila (C-09): el nombre como enlace (objetivo ≥ 44 px), las
  insignias de roles visibles en texto, el teléfono principal con su etiqueta (o el email si no
  tiene teléfono), y "Llamar" y "WhatsApp" del principal (P-F7, BR-F10), con nombres accesibles
  "Llamar a {nombre}" y "WhatsApp a {nombre} (se abre en otra pestaña)". Vecinos separados ≥ 8 px.
- **M**: "Ver más resultados" solo con `has_more`. Mientras carga, "Cargando más…" y deshabilitado
  con `aria-disabled` (conserva el foco). Al terminar, V anuncia "Se agregaron {n} resultados." y el
  foco sigue en el botón; si ya no hay más, el botón desaparece y el foco va al enlace de la primera
  fila nueva (INV-F9). Si la página no agregó filas (con paginación por `offset`, otra persona pudo
  archivar o quitar terceros antes de esa posición, y la página llega vacía; o llega solo con filas
  repetidas, INV-F8): con `has_more` el foco sigue en el botón y V anuncia "No se agregaron
  resultados nuevos."; sin `has_more`, el botón desaparece, el foco va a R y V anuncia "No hay más
  resultados."
- **R**: `<h2>` "Resultados" con `tabIndex={-1}`, presente siempre que hay lista. Es el destino
  estable del foco cuando "Ver más" no deja nada a dónde ir (INV-F9). No está en los estados vacío,
  sin resultados ni error, donde no hay botón "Ver más".
- Al montar, S-20 precarga el chunk de S-21 (DD-F14).

| Estado | Qué ve el usuario |
|---|---|
| Carga (primera) | El buscador y los filtros, y debajo "Cargando la agenda" con 5 *skeletons* (`aria-busy`) |
| Vacío (sin búsqueda, "Todos", sin archivados) | `EmptyState` "Tu agenda está vacía." / "Cargá a tus clientes y proveedores para tenerlos a mano en la obra." + "Nuevo {cliente}" |
| Vacío por filtro de rol | `EmptyState` "No hay {proveedores} en tu agenda." + "Nuevo {proveedor}" |
| Sin resultados para un término | "No encontramos «{término}»." / "Probá con otra parte del nombre o con los últimos números del teléfono." + "Buscar también en archivados" (si no estaba marcado) + "Cargar a «{término}»" (BR-F15) |
| Buscando un término nuevo | La lista anterior, con `aria-busy="true"` y "Buscando…" junto al campo (INV-F11) |
| Error de carga (primera o término nuevo) | `ErrorState` "No pudimos cargar la agenda." o "No pudimos buscar «{término}»." + "Reintentar". El buscador y los filtros siguen activos |
| Error en "Ver más" | Las filas ya cargadas siguen; en lugar del botón, `FormAlert` "No pudimos cargar más resultados." + "Reintentar" (foco ahí) |
| Refetch (foco de la ventana, vuelta desde una ficha) | La lista a la vista, sin indicador. Si falla, se sigue viendo, sin aviso (§11.3, RF-9) |
| Éxito (Operador) | Filtros "Todos", `{Clientes}`, "Proveedores"; nunca empleados ni socios (los filtra el servidor) |
| Sin permiso (`403` en `GET /parties`) | `ForbiddenState` de 001 (no pasa con la matriz actual: los dos roles tienen `customers.manage`) |
| Sin conexión | Banner de 001 (C-02); la búsqueda queda en pausa y se reanuda al volver la red (`networkMode` `online`) |

### 14.2 S-21 Alta (`/parties/new`) · Historia 1.1, 1.3, 1.5, 3.1; SC-001

```text
┌──────────────────────────────────┐
│ ← Agenda                         │
│ Nuevo cliente                    │  ← según el rol preelegido (BR-F2)
│ N Nombre o razón social *        │
│   [_____________________________]│  ← foco inicial
│ T ── Teléfonos ───────────────── │  ← <fieldset>
│   Teléfono 1 · Principal         │
│   [_____________________________]│  ← type="tel"
│   Etiqueta (opcional)            │
│   [_____________________________]│
│   Por ejemplo «Celular». Para    │
│   WhatsApp, escribilo con el     │
│   código de área y sin el 15:    │
│   11 4567-8901.                  │
│   [ + Agregar otro teléfono ]    │
│ @ Email                          │
│   [_____________________________]│
│   Cargá al menos un teléfono o   │
│   un email.                      │
│ R ── Roles ───────────────────── │  ← <fieldset>, BR-F3
│   [x] Cliente    [ ] Proveedor   │
│   [ ] Empleado   [ ] Socio       │  ← solo Admin.
│ $ ── Dato de referencia ──────── │  ← solo con Empleado (T-003-F402)
│   (opcional) Importe · Moneda ·  │
│   Período                        │
│ M [ Más datos ▾ ]                │  ← disclosure (P-F5)
│   Tipo: (•) Persona ( ) Empresa  │
│   CUIT o DNI [________________]  │
│   Dirección  [________________]  │
│   Notas      [________________]  │
│ D ┌ Posibles duplicados ───────┐ │  ← C-06 (F3), solo con coincidencias
│   │ Juan Pérez · Cliente       │ │
│   │ Mismo teléfono             │ │
│   │ 11 4567-8901               │ │
│   │ [ Ver ficha ]              │ │
│   └────────────────────────────┘ │
│ E [! error general ]             │
│ [ Guardar ]                      │
└──────────────────────────────────┘
```

| Campo | Propiedad del contrato (ruta del formulario) | Control | Reglas en el cliente |
|---|---|---|---|
| Nombre o razón social | `name` | `input`, `autocomplete="off"`, `enterkeyhint="next"` | Obligatorio; `trimSpace`; 1–120 *code points* |
| Teléfono N | `phones.N.number` | `input type="tel"`, `autocomplete="off"`, `enterkeyhint` "done" en la última fila | BR-F19; caracteres: dígitos, espacios, `-`, `.`, `(`, `)`, `/` y un `+` inicial; 6–15 dígitos; ≤ 30 caracteres; forma exacta no repetida |
| Etiqueta N | `phones.N.label` | `input`, `autocomplete="off"` | Opcional; ≤ 30; vacía → `null` |
| Email | `email` | `input type="email"`, `autocomplete="off"` | Opcional; ≤ 254; formato con la regla de 001; se envía recortado (el servidor lo pasa a minúsculas) |
| Roles | `roles` | Casillas (`ui/checkbox`) | BR-F3; al menos uno |
| Dato de referencia | `employee_reference_pay` (`amount.amount_cents` guarda el texto, `amount.currency`, `period`) | `input inputmode="decimal"` + dos `RadioGroup` | Solo con Empleado; importe vacío = sin dato (`null`); con importe, `parseMoneyInput` (§17.2 de 002) y período obligatorio; moneda por defecto, la base de la empresa (`session.tenant.base_currency`) |
| Tipo | `kind` | `RadioGroup` | Por defecto "Persona" |
| CUIT o DNI | `tax_id` | `input inputmode="numeric"`, `autocomplete="off"` | Opcional; dígitos, espacios, puntos y guiones; ≤ 20; 7, 8 u 11 dígitos; advertencia de BR-F18 |
| Dirección | `address` | `input` | Opcional; ≤ 300 |
| Notas | `notes` | `textarea` (crece) | Opcional; ≤ 2.000, con contador "{n} de 2.000." en la ayuda (como S-19 de 002) |

- **Precarga y foco inicial**: `?role=` preelige el rol (BR-F2). `location.state.prefill` (BR-F15)
  llena el nombre o el primer teléfono. S-21 **declara** su foco inicial (DD-F21, §18.1): "Nombre o
  razón social" o, si llegó `prefill.name`, "Teléfono 1 · Principal". Lo aplica `RootLayout` al llegar
  desde S-20 ("Nuevo {cliente}" o "Cargar a «…»") y en la carga directa de la URL; `PartyForm` no
  enfoca por su cuenta (INV-F13). El `<form>` lleva como nombre accesible el texto del `<h1>`.
- **Envío**: `POST /parties` con `toPartyCreate` (filas vacías fuera, textos recortados, opcionales
  vacíos → `null`, `employee_reference_pay` solo con Empleado). Enter en cualquier campo de una
  línea envía (formulario nativo). Éxito: toast "Guardamos a «{nombre}»." y `replace` a
  `/parties/{id}`.
- **Duplicados**: C-06 entre "Más datos" y el error general, según BR-F11 (§14.5).
- Cambios sin guardar: aviso de salida (BR-F17).

| Estado | Qué ve el usuario |
|---|---|
| Inicial | Formulario con el rol preelegido y el foco en el nombre (en el teléfono si llegó `prefill.name`), también al llegar desde S-20 (DD-F21); "Más datos" cerrado |
| Enviando | "Guardando…" en el botón; campos de solo lectura; C-06 sigue visible |
| Error de campo (cliente o `422`) | Error junto al campo, foco al primero; si está en "Más datos", la sección se abre (BR-F22) |
| Error general (red, `503`, `500`) | `FormAlert` con "Reintentar"; lo cargado intacto |
| `403` | Si la sesión releída no tiene `customers.manage`: "Sin permiso" (`ForbiddenState`, INV-F14). Si lo tiene (un rol que no puede dar de alta; no pasa con la UI correcta): `FormAlert` con el texto de `forbidden`, las casillas recalculadas y lo cargado intacto |
| Sesión vencida | §13.1 (lo cargado se pierde) |
| Sin conexión | "Guardar" falla enseguida con "No hay conexión." (`networkMode` `always` de las mutaciones, DD-F19 de 001); lo cargado intacto |

### 14.3 S-22 Ficha (`/parties/:partyId`) · Historia 2, 3, 4, 5; FR-007, FR-008

```text
┌──────────────────────────────────┐
│ ← Agenda                         │
│ Juan Pérez            [ Editar ] │  ← <h1> + acción del PageHeader (BR-F4)
│ Persona · Cliente · Proveedor    │
│ W [i Está archivado: no aparece  │  ← C-13, solo archivado (BR-F21)
│     en la agenda ni se ofrece    │
│     para operaciones nuevas.     │
│     Podés editarlo y cambiar sus │
│     roles.       [ Restaurar ]]  │
│ T ── Teléfonos ───────────────── │  ← <h2>
│   11 4567-8901                   │
│   Celular · Principal            │
│   [ Llamar ]   [ WhatsApp ]      │  ← C-08
│   4321-5678                      │
│   Taller                         │
│   [ Llamar ]                     │
│   WhatsApp no disponible para    │
│   este número. Para WhatsApp,    │  ← la 2.ª frase solo a quien edita
│   escribilo con el código de     │
│   área y sin el 15.              │
│ D ── Datos ───────────────────── │  ← <dl>
│   CUIT o CUIL  20-12345678-3     │
│   Email        juan@example.test │
│   Dirección    Calle Falsa 123   │
│   Notas        Prefiere que lo   │
│                llamen de tarde.  │
│ R ── Roles ───────────────────── │  ← C-10
│   Cliente            [ Quitar ]  │
│   Proveedor          [ Quitar ]  │  ← Operador: sin "Quitar" en Proveedor
│   [ + Agregar rol ▾ ]            │
│ X ── ─────────────────────────── │
│   [ Archivar ]                   │  ← BR-F7; o el texto del Operador
└──────────────────────────────────┘
```

Con un empleado (Administrador), su fila de rol suma el dato de referencia:

```text
│   Empleado           [ Quitar ]  │
│   Dato de referencia:            │
│   ARS 25.000,00 por día          │
│   [ Cambiar dato de referencia ] │  ← abre C-11
```

- **Encabezado**: `<h1>` con el nombre; debajo, el tipo y las insignias de roles visibles (texto).
  `document.title` = "{nombre} · {Empresa}" (convención de 001; ver ADR-033, Consecuencias).
- **T**: un `<ul>` con cada teléfono en su orden; el primero dice "Principal" (P-3). C-08 por
  teléfono (BR-F10). "Llamar" es `<a href="tel:…">`; "WhatsApp" es `<a href="https://wa.me/…"
  target="_blank" rel="noopener noreferrer">` (la app ya manda `Referrer-Policy: no-referrer`, §21.2
  de 001). Nombres accesibles: "Llamar al {número}" y "WhatsApp al {número} (se abre en otra
  pestaña)". Sin teléfonos: la sección no aparece (tiene email, P-2).
- **D**: `<dl>` solo con los campos cargados; documento con `formatTaxId` ("20-12345678-3" o
  "12.345.678"); notas con sus saltos de línea. Todo con `overflow-wrap: anywhere` (NFR-F6).
- **R** (C-10, desde T-003-F401; en F2 la sección muestra los roles en texto, sin acciones): cada rol
  visible con "Quitar" (BR-F6) y, si es el único, la indicación de BR-F6 (`soleRoleHint`, desde
  T-003-F501); "Agregar rol"
  es un `DropdownMenu` con los roles de `addableRoles` (BR-F5; sin opciones, no aparece).
- **X** (desde T-003-F501): "Archivar" o "Restaurar" en C-13 (BR-F7, BR-F8).
- **Archivar**: `POST …/archive` → toast "Archivaste a «{nombre}». Aparece en la agenda con «Incluir
  archivados»." La ficha muestra C-13; el foco va a su "Restaurar". **Restaurar**: toast
  "Restauraste a «{nombre}»."; el foco va a "Archivar".
- **Agregar rol**: `PUT …/roles/{role}` con `{}` (o con `reference_pay` desde C-11) → toast
  "«{nombre}» ahora también es {rol en minúscula}." El foco vuelve a "Agregar rol" (o, si ya no
  quedan roles para agregar y el botón desaparece, a "Quitar rol" del rol agregado o al `<h2>`
  "Roles").
- **Quitar rol** (C-12): `DELETE …/roles/{role}` → toast "Le quitaste el rol de {rol} a «{nombre}»."
  Foco por INV-F9.
- Una escritura a la vez (BR-F16, INV-F4).
- El foco de llegada al `<h1>` lo pone `RootLayout` cuando el `<h1>` aparece (después del *skeleton*);
  la ficha no lo enfoca por su cuenta, tampoco cuando cambian sus datos (INV-F13).

| Estado | Qué ve el usuario |
|---|---|
| Carga | *Skeleton* "Cargando los datos" (`aria-busy`) con el enlace "← Agenda" ya visible |
| No encontrado (`404`) | `<h1>` "No encontramos a esta persona o empresa" + "Puede que ya no esté en tu agenda o que el enlace esté mal." + "Volver a la agenda" (≥ 44 px) |
| Error de carga | `ErrorState` "No pudimos cargar los datos." + "Reintentar" |
| Éxito activo | Como el wireframe |
| Éxito archivado | C-13 arriba, con "Restaurar" si el usuario puede (BR-F7) |
| Escritura en curso | El botón de la acción con su texto de progreso ("Archivando…", "Quitando…", "Agregando…"), `aria-disabled` y con el foco; las demás acciones de escritura `aria-disabled` |
| Error de una acción | Toast con §13.1; el foco sigue en el botón de la acción |
| Archivar o restaurar rechazado (`403`, rol oculto) | Sin "Archivar" (o sin "Restaurar"): en su lugar, el aviso de §13.1 con el foco. El resto de la ficha sigue igual |
| Refetch | Los datos a la vista, sin indicador |
| Sin permiso (`403` en `GET /parties/{id}` y la sesión releída sin `customers.manage`) | `ForbiddenState` de 001 (no pasa con la matriz actual). La consulta sale siempre: la ficha no decide con la sesión en caché (INV-F14) |
| Sin teléfonos | Solo la sección Datos con el email (P-2) |

### 14.4 S-23 Editar datos (`/parties/:partyId/edit`) · Historia 1.4, 1.3

El mismo formulario que S-21 (C-15) con todas las secciones abiertas, **sin** roles ni dato de
referencia (se cambian en la ficha, BR-F4). `<h1>` "Editar datos" y, debajo, el nombre guardado. Con
el tercero archivado, C-13 sin "Restaurar" (se restaura desde la ficha). Botón "Guardar cambios".

- **Base del `PATCH`**: el tercero con el que se inició el formulario (o con el que se reinició al
  guardar). `partyChanges` arma el `PATCH` mínimo (INV-F5). Sin cambios, el botón no envía nada y
  muestra el toast "No hay cambios para guardar." Éxito: toast "Guardamos los cambios de «{nombre}»."
  y `replace` a la ficha.
- **Duplicados**: C-06 solo con los criterios que cambiaron respecto de la base y con
  `exclude_party_id` (BR-F11).
- La regla de contacto (BR-F20) se evalúa sobre el resultado: vaciar el último teléfono sin email es
  un error en el cliente; si el servidor responde `phones` → `required` (otra persona borró el email
  entretanto), el mismo texto va en el primer número.

| Estado | Qué ve el usuario |
|---|---|
| Carga | Si el tercero está en caché (llegando desde la ficha), el formulario aparece de inmediato; si no, *skeleton* "Cargando los datos" |
| No encontrado / error de carga | Como S-22 |
| Enviando, error de campo, error general | Como S-21; `404` al guardar → estado "No encontrado" |
| Escritura pendiente en el tercero (archivar desde la ficha, en cola) | "Guardar cambios" deshabilitado hasta que termine (INV-F4) |
| Cambios sin guardar / sesión vencida | BR-F17 / §13.1 |
| Foco al llegar | El `<h1>` "Editar datos" (no declara foco inicial, §18.1) |
| Sin permiso | Como S-22 (INV-F14) |

### 14.5 C-06 Aviso de posibles duplicados (en S-21 y S-23) · Historia 1.3, P-5

```text
┌ Posibles duplicados ─────────────┐  ← <section> con <h2>
│ Ya hay datos iguales en tu       │
│ agenda. Revisalos antes de       │
│ guardar; podés guardar igual.    │
│ ┌──────────────────────────────┐ │
│ │ Juan Pérez                   │ │
│ │ Cliente · Mismo teléfono     │ │
│ │ 11 4567-8901                 │ │
│ │ [ Ver ficha ]                │ │
│ └──────────────────────────────┘ │
│ ┌──────────────────────────────┐ │
│ │ J. Perez        [Archivado]  │ │
│ │ Cliente · Mismo teléfono y   │ │
│ │ mismo email                  │ │
│ │ [ Restaurar y abrir ]        │ │  ← BR-F13 (F5)
│ │ [ Ver ficha ]                │ │
│ └──────────────────────────────┘ │
│ Además, hay 1 coincidencia con   │  ← BR-F12, solo con hidden_match_count > 0
│ alguien que no ves en tu agenda… │
└──────────────────────────────────┘
```

```mermaid
stateDiagram-v2
    direction LR
    [*] --> SinCriterios
    SinCriterios --> Esperando: un criterio pasa a ser comparable
    Esperando --> Consultando: 600 ms sin cambios o se sale del campo
    Esperando --> SinCriterios: ya no hay criterios comparables
    Consultando --> ConCoincidencias: 200 con matches o hidden_match_count
    Consultando --> Vacio: 200 sin coincidencias
    Consultando --> Error: red, 5xx o 4xx
    ConCoincidencias --> Esperando: cambian los criterios
    Vacio --> Esperando: cambian los criterios
    Error --> Consultando: Reintentar o cambian los criterios
```

| Estado | Qué ve el usuario |
|---|---|
| Sin criterios / esperando / vacío | Nada (no ocupa lugar) |
| Consultando por primera vez | Nada visible (la consulta tarda < 50 ms en el servidor; un indicador parpadearía) |
| Consultando con coincidencias a la vista | Las coincidencias anteriores, `aria-busy` |
| Con coincidencias | La sección del wireframe; la región viva de la pantalla anuncia una vez por conjunto nuevo: "Encontramos {n} posibles duplicados antes del botón Guardar." (o "…una coincidencia con alguien que no ves…") |
| Error | Una línea "No pudimos comprobar si ya está en la agenda." + "Reintentar" (botón chico, ≥ 44 px); no bloquea |
| Restauración rechazada (`403`) en una coincidencia | En esa coincidencia, el aviso "No podés restaurar a esta persona o empresa. Pedíselo a un administrador." en lugar de "Restaurar y abrir", con el foco; "Ver ficha" sigue; el formulario intacto (§13.1) |

- Cada coincidencia: nombre, roles visibles, qué coincidió (`matched_on` → "Mismo teléfono", "Mismo
  email", "Mismo documento", unidos con "y"), el teléfono principal o el email para reconocerla, la
  marca "Archivado" si corresponde, y las acciones.
- "Ver ficha": enlace a `/parties/{id}`; si hay cambios sin guardar, pide confirmación (BR-F17).
- "Restaurar y abrir" (F5, BR-F13): C-12 "¿Restaurar a «{nombre}» y descartar lo que cargaste?" con
  "Restaurar y abrir" / "Cancelar". Éxito: `replace` a su ficha, toast "Restauraste a «{nombre}».
  Revisá sus datos." Errores (en todos, el formulario queda intacto y no hay navegación):
  - `403`: el aviso neutro en lugar del botón, con el foco, sin toast (§13.1, fila de C-06).
  - Red, `503` o `500`: toast con el texto de §13.1; el foco vuelve a "Restaurar y abrir"
    (`returnFocusRef` de C-12), que sigue disponible.
  - `404` (la coincidencia ya no existe o dejó de ser visible): toast "No encontramos a esta persona o
    empresa."; la consulta de duplicados se repite; el foco va al `<h2>` "Posibles duplicados"
    (`tabIndex={-1}`) o, si la sección desaparece, a "Guardar".
- Hasta 10 coincidencias (las manda el servidor ordenadas). La sección no es una región viva: lo
  anuncia la `LiveRegion` de la pantalla con un resumen (§18).

---

## 15. Secuencias

### 15.1 Alta rápida desde el celular con aviso de duplicado (SC-001, Historia 1.1 y 1.3)

```mermaid
sequenceDiagram
    autonumber
    actor U as Operador (celular)
    participant L as S-20 Agenda
    participant F as S-21 Alta
    participant Q as TanStack Query
    participant API as /api/v1

    U->>L: toca "Nuevo cliente"
    Note over L,F: el chunk de S-21 ya se precargó al montar S-20 (DD-F14)
    L->>F: navega a /parties/new?role=customer
    F-->>U: foco en "Nombre o razón social", Cliente marcado
    U->>F: escribe el nombre y el teléfono
    F->>F: 600 ms sin cambios y el teléfono es comparable (BR-F11)
    F->>Q: usePossibleDuplicates(criterios)
    Q->>API: POST /parties/possible-duplicates
    alt hay coincidencias
        API-->>Q: 200 matches y hidden_match_count
        Q-->>F: C-06 arriba de Guardar y anuncio en la región viva
    else sin coincidencias
        API-->>Q: 200 vacío
    else la consulta falla
        API-->>Q: red o 5xx
        Q-->>F: línea con Reintentar, sin bloquear
    end
    U->>F: toca Guardar (o Enter)
    F->>Q: useCreateParty (no espera a C-06, INV-F7)
    Q->>API: POST /parties
    alt 201
        API-->>Q: Party
        Q->>Q: setQueryData(detail) e invalidate lists
        F->>U: replace a /parties/{id} y toast "Guardamos a «...»"
    else 422
        API-->>Q: validation_failed con errors
        Q-->>F: errores en los campos, fila del teléfono según phoneRows (INV-F6)
    else red o 5xx
        API-->>Q: error
        Q-->>F: FormAlert con Reintentar y lo cargado intacto
    end
```

### 15.2 Búsqueda incremental y volver de una ficha (Historia 1.2, ADR-033)

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant L as S-20 Agenda
    participant H as Historial (location.state)
    participant Q as TanStack Query
    participant API as /api/v1

    U->>L: escribe "pe"
    U->>L: escribe "per" antes de 300 ms
    L->>L: 300 ms sin teclas, término asentado "per"
    L->>H: replace con state.partySearch = "per" (la URL no cambia)
    L->>Q: useParties(q "per", role, includeArchived)
    Q->>API: GET /parties?q=per&limit=20
    Note over L: la lista anterior queda a la vista con aria-busy (INV-F11)
    alt 200
        API-->>Q: PartyList
        Q-->>L: resultados y anuncio "n resultados"
    else falla
        API-->>Q: red o 5xx
        Q-->>L: ErrorState "No pudimos buscar «per»" con Reintentar
    end
    U->>L: toca "Juan Pérez"
    L->>U: navega a /parties/{id}
    U->>L: botón atrás
    L->>H: lee state.partySearch = "per"
    L->>Q: misma clave, datos en caché
    Q-->>L: resultados de inmediato (refetch si están viejos)
```

### 15.3 Quitar un rol (Historia 4.2, 4.3; DD-F8)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as S-22 Ficha
    participant Q as TanStack Query
    participant API as /api/v1

    A->>P: "Quitar" en Proveedor (Juan es Cliente y Proveedor)
    P->>A: C-12 "¿Quitarle el rol de proveedor a «Juan Pérez»?"
    A->>P: confirma
    P->>Q: useRemovePartyRole (cola party:{id})
    Q->>API: DELETE /parties/{id}/roles/supplier
    alt 204
        API-->>Q: sin cuerpo
        Q->>Q: setQueryData(detail, sin supplier) e invalidate detail y lists en segundo plano
        P->>A: toast, foco a "Quitar" del rol vecino o a "Agregar rol" (INV-F9)
    else 409 invalid_state
        API-->>Q: era el único rol (ficha vieja)
        Q->>Q: invalidate detail
        P->>A: toast "No se puede quitar el único rol" y foco en el botón
    else 403 o 404
        API-->>Q: Problem
        P->>A: §13.1 (404 pasa la ficha a No encontrado)
    end
```

### 15.4 Restaurar un archivado desde el aviso de duplicados (Historia 1.3 y 5.3; P-F4)

```mermaid
sequenceDiagram
    autonumber
    actor U as Usuario
    participant F as S-21 Alta
    participant Q as TanStack Query
    participant API as /api/v1

    F-->>U: C-06 con "J. Perez" archivado y "Restaurar y abrir"
    U->>F: "Restaurar y abrir"
    F->>U: C-12 "¿Restaurar a «J. Perez» y descartar lo que cargaste?"
    U->>F: confirma
    F->>Q: useRestoreParty(id de J. Perez)
    Q->>API: POST /parties/{id}/restore
    alt 200
        API-->>Q: Party (archived false)
        Q->>Q: setQueryData(detail), invalidate lists, remove duplicates
        F->>U: replace a /parties/{id} sin el aviso de salida, toast "Restauraste a «J. Perez»"
    else 403
        API-->>Q: forbidden (rol oculto)
        F->>U: sin toast, aviso neutro en lugar de "Restaurar y abrir" con el foco, formulario intacto
    else red o 5xx
        API-->>Q: error
        F->>U: toast, foco de vuelta en "Restaurar y abrir", formulario intacto
    else 404
        API-->>Q: not_found
        Q->>Q: remove duplicates (la consulta se repite)
        F->>U: toast, foco al encabezado del aviso o a Guardar, formulario intacto
    end
```

---

## 16. Componentes

Presentación (sin red, todo por props) en `features/parties/components/` o en `components/`;
contenedores (páginas) en `features/parties/`. Los textos con terminología y los permisos los
calcula el contenedor.

### 16.1 Compartidos (cambios compatibles)

```ts
// src/components/ConfirmDialog.tsx — suma returnFocusRef (como FormDialog en T-002-F103). Abierto desde un ítem de
// DropdownMenu o desde un botón que desaparece, el foco va a returnFocusRef al cerrar; si no está, al elemento que
// tenía el foco al abrir, si sigue conectado (lib/useOpenerFocus.ts). Si la confirmación cambió de pantalla (la
// ruta (pathname) no es la del momento de abrir, p. ej. "Salir" sin guardar), no devuelve el foco: lo decide la
// pantalla nueva (el <h1>, §13 de 001). Ajuste de la revisión 2 del PR #96.
export interface ConfirmDialogProps { /* los de 001 */ returnFocusRef?: React.RefObject<HTMLElement | null> }

// src/lib/initialFocus.ts — 003/DD-F21. Mismo patrón que lib/unsavedChanges.ts: la pantalla declara, RootLayout lee y enfoca.
/** Declara el destino del foco inicial mientras el componente esté montado. `null` = sin declaración (rige el <h1>).
 *  Registra en un layout effect (antes del efecto de RootLayout del mismo commit) y retira la declaración al desmontarse.
 *  Se usa la última función recibida; su identidad no importa. Una sola declaración vigente por pantalla. */
export function useInitialFocus(resolveTarget: (() => HTMLElement | null) | null): void
/** Solo para RootLayout: el destino declarado si está conectado al documento; si no, null. */
export function declaredInitialFocusTarget(): HTMLElement | null

// src/components/ui/checkbox.tsx — CLI de shadcn sobre radix-ui (ya instalado). La casilla no hereda el mínimo de
// 44 px: el objetivo es la tarjeta <label> entera, como los radios (DD-F13 de 002).
```

### 16.2 Agenda

```ts
// C-14 features/parties/components/PartySearchBar.tsx — <form role="search"> con label, ayuda y "Buscando…"
export interface PartySearchBarProps {
  value: string;                         // lo que se tipea (estado local del contenedor)
  onChange: (value: string) => void;
  searching: boolean;                    // muestra "Buscando…" (aria-hidden)
}

// C-14 features/parties/components/RoleFilter.tsx — RadioGroup "Mostrar" + casilla "Incluir archivados"
export interface RoleFilterProps {
  options: ReadonlyArray<{ value: PartyRole | null; label: string }>;   // null = "Todos"; visibleRoleFilters (BR-F1)
  value: PartyRole | null;
  onChange: (value: PartyRole | null) => void;
  includeArchived: boolean;
  onIncludeArchivedChange?: (value: boolean) => void;   // sin él, la casilla no se muestra (antes de F5)
}

// C-09 features/parties/components/PartyListItem.tsx — <li>; nombre como <Link>, insignias, contacto principal, C-08
export interface PartyListItemProps {
  party: PartySummary;
  roleLabels: Record<PartyRole, string>;   // partyRoleLabels(t).singular
  linkRef?: React.Ref<HTMLAnchorElement>;  // foco tras "Ver más" (INV-F9)
}

// C-16 features/parties/components/RoleBadges.tsx — insignias en texto (nunca solo color)
export interface RoleBadgesProps { roles: readonly PartyRole[]; labels: Record<PartyRole, string>; archived?: boolean }
```

### 16.3 Formulario, duplicados, ficha y roles

```ts
// C-15 features/parties/components/PartyForm.tsx — campos de S-21 y S-23 dentro de un <form>; usa RHF del contenedor
export interface PartyFormProps {
  mode: 'create' | 'edit';
  form: UseFormReturn<PartyFormValues>;
  roleOptions: ReadonlyArray<{ value: PartyRole; label: string }>;   // manageableRoles; [] en edición
  showReferencePay: boolean;                // create + Empleado marcado + canManage('employee')
  moreOpen: boolean;                        // "Más datos" (create); siempre true en edit
  onMoreOpenChange: (open: boolean) => void;
  cuitWarning: boolean;                     // BR-F18
  canEditForWhatsAppHint: boolean;          // la ayuda de WhatsApp (siempre en el formulario)
  duplicates: React.ReactNode;              // C-06 armado por el contenedor
  generalError: UserMessage | null;
  submitLabel: string;                      // "Guardar" / "Guardar cambios"
  pendingLabel: string;                     // "Guardando…"
  pending: boolean;
  submitBlocked: boolean;                   // INV-F4 en S-23
  onSubmit: (values: PartyFormValues) => void;
  onRetry?: () => void;
  initialFocus?: 'name' | 'firstPhone';     // 003/DD-F21: lo elige PartyNewPage ('firstPhone' si llegó prefill.name); PartyForm lo
                                            // declara con useInitialFocus y nunca llama a focus() al montarse (INV-F13). S-23: sin valor
  formLabel: string;                        // nombre accesible del <form>: el texto del <h1> ("Nuevo cliente", "Editar datos")
}

// C-07 features/parties/components/PhoneFieldList.tsx — <fieldset> "Teléfonos" con useFieldArray('phones')
// Filas: "Teléfono {n}" (+ " · Principal" en la primera), "Etiqueta (opcional)", "Usar como principal" (filas 2..n),
// "Quitar teléfono {n}" (si hay más de una fila), "Agregar otro teléfono" (con < 5). Mueve el foco según INV-F9.
export interface PhoneFieldListProps { control: Control<PartyFormValues>; max: typeof MAX_PHONES }

// C-06 features/parties/components/PossibleDuplicatesNotice.tsx — §14.5
export interface PossibleDuplicatesNoticeProps {
  state:
    | { status: 'hidden' }                                    // sin criterios, esperando, vacío o primera consulta
    | { status: 'error'; retrying: boolean; onRetry: () => void }
    | { status: 'matches'; matches: readonly PossibleDuplicate[]; hiddenCount: number; refreshing: boolean };
  roleLabels: Record<PartyRole, string>;
  canRestore: (match: PossibleDuplicate) => boolean;          // archived && canArchiveOrRestore(roles) (BR-F13)
  onRestore?: (match: PossibleDuplicate, trigger: HTMLButtonElement) => void;   // sin él, no se ofrece (antes de F5)
  restorePendingId: string | null;                            // "Restaurando…" y aria-disabled en esa coincidencia
  restoreDeniedIds: ReadonlySet<string>;                      // 403 recordado (§11.1): aviso en lugar de "Restaurar y abrir"
  deniedNoticeRef: (partyId: string) => React.Ref<HTMLDivElement>;   // foco al aviso tras el 403 (INV-F9)
  headingRef: React.Ref<HTMLHeadingElement>;                  // <h2 tabIndex={-1}> "Posibles duplicados": foco tras un 404
}

// C-08 features/parties/components/PhoneActions.tsx — "Llamar" siempre, "WhatsApp" con whatsapp_number (BR-F10)
export interface PhoneActionsProps {
  phone: Phone;
  subject: string;                 // en la agenda, el nombre ("Llamar a Juan Pérez"); en la ficha, el número
  showWhatsAppHint: boolean;       // la frase "Para WhatsApp, escribilo…" (quien puede editar)
}

// C-10 features/parties/components/PartyRoleList.tsx — roles visibles con "Quitar" y "Agregar rol"
export interface PartyRoleListProps {
  roles: readonly RoleAssignment[];
  labels: Record<PartyRole, string>;
  removable: readonly PartyRole[];             // removableRoles (BR-F6)
  addable: readonly PartyRole[];               // addableRoles (BR-F5)
  soleRoleHint: SoleRoleHint | null;           // BR-F6: texto en el único rol visible; null antes de T-003-F501
  canEditReferencePay: boolean;                // canManage('employee') (BR-F9)
  pending: { action: 'add' | 'remove' | 'referencePay'; role: PartyRole } | null;
  blocked: boolean;                            // otra escritura del tercero pendiente (INV-F4): todo aria-disabled
  onRemove: (role: PartyRole, trigger: HTMLButtonElement) => void;
  onAdd: (role: PartyRole) => void;            // el contenedor decide confirmar (proveedor) o abrir C-11 (empleado)
  onEditReferencePay: (trigger: HTMLButtonElement) => void;
  removeRefs: (role: PartyRole) => React.Ref<HTMLButtonElement>;   // foco por rol (INV-F9)
  addRef: React.Ref<HTMLButtonElement>;
}

// C-11 features/parties/components/ReferencePayDialog.tsx — FormDialog con Importe, Moneda, Período
export interface ReferencePayDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  mode: 'assign' | 'edit';                     // assign: título y único botón "Agregar como empleado", ayuda "El dato de referencia es opcional."; vacío → onSubmit(null) → PUT {}; Cancelar no agrega el rol.
                                               // edit: "Cargar dato de referencia" (sin dato, sin Borrar) / "Cambiar dato de referencia"
  initial: ReferencePay | null;
  baseCurrency: Currency;
  pending: boolean;
  generalError: UserMessage | null;
  onSubmit: (value: ReferencePay | null) => void;   // null = sin dato (en edit, "Borrar dato de referencia" manda null)
  returnFocusRef?: React.RefObject<HTMLElement | null>;
}

// C-13 features/parties/components/ArchivedPartyNotice.tsx — FormAlert variant="warning" announce={false}
export interface ArchivedPartyNoticeProps {
  restore?: { pending: boolean; disabled: boolean; onRestore: () => void; buttonRef: React.Ref<HTMLButtonElement> };
  blockedReason?: string;                      // "Solo un administrador puede restaurar a un proveedor." (BR-F7)
}

// features/parties/labels.ts
export function partyRoleLabels(t: Terminology): Record<PartyRole, { singular: string; plural: string; lower: string }>;
export const partyKindLabels: Record<PartyKind, string>;                         // Persona, Empresa
export const payPeriodLabels: Record<PayPeriod, { option: string; per: string }>; // { option: 'Por día', per: 'por día' }
export const matchFieldLabels: Record<MatchField, string>;                       // teléfono, email, documento
/** "Mismo teléfono y mismo email". */
export function describeMatch(on: readonly MatchField[]): string;
```

> **Implementación de C-13 (T-003-F501):** no se extrajo `ArchivedPartyNotice`. El aviso es un `FormAlert variant="warning" announce={false}` escrito directamente en `PartyPage` (S-22, con "Restaurar" o el motivo de BR-F7) y en `PartyEditPage` (S-23). El texto y el comportamiento son los de BR-F21.

C-12 no es un componente nuevo: son tres usos de `ConfirmDialog` (quitar rol, sumar proveedor sin
poder retirarlo, restaurar un duplicado), con `returnFocusRef`.

### 16.4 Hooks y funciones (firmas)

```ts
// features/parties/abilities.ts — puro; replica plan §8.4 (003/DD-5). UX: el servidor decide (plan INV-6). INV-F2.
export const PARTY_ROLES: readonly PartyRole[];               // ['customer','supplier','employee','partner'] (orden del contrato)
export interface PartyAbilities {
  canSee(role: PartyRole): boolean;
  canManage(role: PartyRole): boolean;
  canRetire(role: PartyRole): boolean;
  visibleRoleFilters: readonly PartyRole[];
  manageableRoles: readonly PartyRole[];
}
export function partyAbilities(permissions: readonly Permission[]): PartyAbilities;
export function canEditContact(a: PartyAbilities, roles: readonly PartyRole[]): boolean;
export function canArchiveOrRestore(a: PartyAbilities, roles: readonly PartyRole[]): boolean;
export function removableRoles(a: PartyAbilities, roles: readonly PartyRole[]): PartyRole[];   // P-F6
export function addableRoles(a: PartyAbilities, roles: readonly PartyRole[]): PartyRole[];
/** true si el usuario ve los cuatro roles: entonces el tercero no tiene roles ocultos para él. */
export function seesAllRoles(a: PartyAbilities): boolean;
/** BR-F6. null si hay más de un rol visible. 'archive': ve todos los roles y puede retirar el visible.
 *  'archiveOrAsk': puede retirar el visible pero no ve todos (puede haber un rol oculto). 'ask': no puede retirarlo. */
export type SoleRoleHint = 'archive' | 'archiveOrAsk' | 'ask';
export function soleRoleHint(a: PartyAbilities, roles: readonly PartyRole[]): SoleRoleHint | null;
export function usePartyAbilities(): PartyAbilities;          // sobre useSession().data.permissions

// features/parties/phones.ts — puro (plan DD-7 del lado del cliente: solo validación y enlaces)
export const MAX_PHONES = 5;
/** Forma exacta: "+" si el texto recortado empieza con "+", seguido de todos los dígitos. null si tiene caracteres
 *  no admitidos o no queda entre 6 y 15 dígitos. Igual a normalized_number del servidor para todo texto válido. */
export function phoneExactForm(raw: string): string | null;
export function phoneNumberProblem(raw: string): 'required' | 'too_long' | 'invalid_format' | null;
/** "tel:" + "+" opcional + dígitos (INV-F12). */
export function telHref(number: string): string;
/** "https://wa.me/" + n; lanza si n no cumple ^[0-9]{8,15}$ (error de programación, INV-F12). */
export function whatsAppHref(whatsappNumber: string): string;

// features/parties/taxId.ts — puro (plan DD-8)
export function taxIdDigits(raw: string): string;
export function taxIdProblem(raw: string): 'too_long' | 'invalid_format' | null;   // caracteres, ≤ 20, 7/8/11 dígitos
// taxIdProblem recibe un documento no vacío: el esquema manda el documento en blanco como null (§14.2) y no lo valida.
/** true con 11 dígitos y isValidCuit(dígitos) falso (lib/cuit.ts, BR-F18). */
export function cuitCheckDigitWarning(raw: string): boolean;
export function formatTaxId(digits: string): { label: 'DNI' | 'CUIT o CUIL'; text: string };   // "12.345.678" / "20-12345678-3"

// features/parties/schemas.ts
export interface ReferencePayFormValues { amount: { amount_cents: string; currency: Currency }; period: PayPeriod | '' }
export interface PartyFormValues {
  name: string; kind: PartyKind; tax_id: string; email: string; address: string; notes: string;
  phones: Array<{ number: string; label: string }>;      // al menos una fila (vacía) en el formulario
  roles: PartyRole[];                                    // solo create
  employee_reference_pay: ReferencePayFormValues;        // solo create con employee
}
export function partyFormSchema(ctx: { mode: 'create' | 'edit'; manageableRoles: readonly PartyRole[] }): z.ZodType<PartyFormValues>;
/** phoneRows[i] = índice de la fila del formulario que produjo phones[i] del pedido (INV-F6). */
export interface PartyPayload<T> { body: T; phoneRows: readonly number[] }
export function toPartyCreate(values: PartyFormValues): PartyPayload<PartyCreate>;
/** Solo las claves que cambiaron respecto de base; body {} si nada (INV-F5). */
export function partyChanges(base: Party, values: PartyFormValues): PartyPayload<PartyUpdate | Record<string, never>>;
export function partyFormValues(party: Party | null, preset: { role: PartyRole | null; baseCurrency: Currency; prefill?: { name?: string; phone?: string } }): PartyFormValues;
/** Criterios comparables (BR-F11), normalizados: teléfonos en forma exacta, email recortado en minúsculas, documento en
 *  dígitos. Con base (edición), solo los que cambiaron y exclude_party_id. null si no queda ninguno. */
export function duplicateProbe(values: PartyFormValues, base: Party | null): PossibleDuplicatesQuery | null;
export function referencePaySchema(): z.ZodType<ReferencePayFormValues>;
export function toReferencePay(values: ReferencePayFormValues): ReferencePay | null;   // importe vacío → null

// features/parties/api.ts — todas las mutaciones por id: scope { id: `party:${id}` } y mutationKey parties.write(id) (INV-F4)
export function useParties(filters: PartyListFilters): UseInfiniteQueryResult<InfiniteData<PartyList, number>, ApiError>;
/** Las páginas unidas por id, primera aparición (INV-F8). */
export function flattenParties(data: InfiniteData<PartyList, number> | undefined): PartySummary[];
export function useParty(id: string): UseQueryResult<Party, ApiError>;
export function usePossibleDuplicates(probe: PossibleDuplicatesQuery | null): UseQueryResult<PossibleDuplicates, ApiError>;
export function useCreateParty(): UseMutationResult<Party, ApiError, PartyCreate>;
export function useUpdateParty(id: string): UseMutationResult<Party, ApiError, PartyUpdate>;
export function useAssignPartyRole(id: string): UseMutationResult<Party, ApiError, { role: PartyRole; body: RoleAssign }>;
/** DD-F8: con roles visibles restantes, escribe la ficha sin el rol; si no, relee y espera. */
export function useRemovePartyRole(id: string): UseMutationResult<void, ApiError, { role: PartyRole }>;
export function useArchiveParty(id: string): UseMutationResult<Party, ApiError, void>;
export function useRestoreParty(id: string): UseMutationResult<Party, ApiError, void>;
export function usePartyWritePending(id: string): boolean;

// lib/useHistoryStateValue.ts — ADR-033. Lee location.state[key]; escribir hace navigate(location, { replace: true,
// state: { ...location.state, [key]: value }, preventScrollReset: true }), conservando pathname y search.
export function useHistoryStateValue(key: string, initial: string): [value: string, setValue: (value: string) => void];

// lib/useDebouncedValue.ts — el valor después de `ms` sin cambios; flush() lo asienta ya (salir del campo, BR-F11)
export function useDebouncedValue<T>(value: T, ms: number): { value: T; flush: () => void };

// api/errorMessages.ts — cambia
export type ErrorContext = /* los de 001 y 002 */ | 'party' | 'partyRole' | 'partyArchive' | 'partyRestore' | 'partyDuplicates';
export type FieldScope = /* los de 002 */ | 'party' | 'referencePay';
```

---

## 17. Formularios y validación

La validación del cliente es UX inmediata y replica el contrato; **la del servidor es la autoridad**.
Ninguna regla vive solo en el cliente:

| Formulario | Reglas del cliente | Solo el servidor decide |
|---|---|---|
| Alta y edición (C-15) | Nombre 1–120; teléfonos (caracteres, 6–15 dígitos, ≤ 30, forma exacta no repetida, ≤ 5); etiqueta ≤ 30; email ≤ 254 con formato; documento (caracteres, ≤ 20, 7/8/11 dígitos); dirección ≤ 300; notas ≤ 2.000; al menos un teléfono o email; al menos un rol (alta) | Si el usuario puede dar de alta esos roles (`403`), la regla de contacto con datos nuevos (edición), `whatsapp_number` |
| Dato de referencia (S-21, C-11) | Importe con `parseMoneyInput` (0 a 2^53 − 1); moneda del enum; período obligatorio con importe | Que el rol sea `employee` y que el usuario pueda darlo de alta |
| Búsqueda | ≤ 100 caracteres (`maxLength` del campo: un término más largo no tiene sentido) | Todo lo demás |

- Esquemas Zod declarados contra el tipo del contrato (`satisfies`), como §16 de 001.
- Textos recortados con `lib/trimSpace.ts` (el conjunto de `unicode.IsSpace` de Go, T-002-F201), no
  con `String.prototype.trim`; largos en *code points* sobre el valor recibido (NFR-F7).
- Cuándo se valida: al enviar y, tras el primer intento, al cambiar (ADR-021). La advertencia del CUIT
  (BR-F18) aparece al salir del campo, no mientras se tipea.
- El cliente **no** replica la regla de WhatsApp (plan DD-7): el número que da WhatsApp lo decide el
  servidor al responder; la ayuda del campo explica la regla en una frase (P-F2).
- Los nombres de los campos del formulario son las rutas del contrato (`phones.0.number`,
  `employee_reference_pay.amount.amount_cents`), así los `FieldError.field` se aplican directo,
  traduciendo el índice con `phoneRows` (INV-F6).

---

## 18. Accesibilidad (WCAG 2.2 AA)

Rigen §18 de 001 y de 002. Lo propio de 003:

| Tema | Decisión | Criterio |
|---|---|---|
| Búsqueda | `<form role="search">` con `<label>` visible; resultados anunciados por una `LiveRegion` montada vacía, solo cuando llega el resultado de un término o filtro nuevo ("{n} resultados. Hay más."), nunca por tecla; la lista con `aria-busy` mientras busca | 1.3.1, 4.1.3 |
| Filtros | `RadioGroup` con `<legend>` "Mostrar"; la tarjeta `<label>` es el objetivo (≥ 44 px); la casilla "Incluir archivados" con su `<label>` | 1.3.1, 2.5.8 |
| Paginación | "Ver más resultados" es un botón (no scroll infinito): el pie de la página y la barra inferior siguen alcanzables con teclado; mientras carga queda `aria-disabled` y conserva el foco; al terminar, el foco sigue ahí o va a la primera fila nueva y se anuncia "Se agregaron {n} resultados."; si la página no agregó filas y ya no hay más, el foco va al `<h2>` "Resultados" y se anuncia "No hay más resultados." (INV-F9) | 2.1.1, 2.4.3, 4.1.3 |
| Acciones repetidas por fila | "Llamar" y "WhatsApp" con nombre accesible que contiene el visible y distingue la fila: "Llamar a Juan Pérez", "WhatsApp a Juan Pérez (se abre en otra pestaña)" | 2.4.4, 2.5.3 |
| Enlaces externos | WhatsApp abre otra pestaña y lo dice en el nombre accesible; `tel:` abre el marcador del sistema | 3.2.5 (buena práctica) |
| Insignias | Roles y "Archivado" en texto; nunca solo color | 1.4.1 |
| Formulario del alta | `<fieldset>`/`<legend>` en Teléfonos y Roles; cada teléfono rotulado "Teléfono {n}" (y "· Principal"); la ayuda de WhatsApp y la regla de contacto en `aria-describedby`; requeridos marcados; `type="tel"`, `type="email"` e `inputmode` para el teclado correcto; `autocomplete="off"` (son datos de otra persona: el navegador no debe proponer los del usuario) | 1.3.1, 1.3.5, 3.3.2 |
| Filas de teléfono | Agregar lleva el foco al número nuevo; quitar y "Usar como principal" lo mueven por INV-F9; "Quitar teléfono {n}" y "Usar el teléfono {n} como principal" como nombres accesibles | 2.4.3, 2.5.3 |
| "Más datos" | `<button aria-expanded aria-controls>`; el contenido sigue al botón en el orden de lectura; se abre solo si tiene un error (BR-F22) | 4.1.2, 3.3.1 |
| Aviso de duplicados | `<section>` con `<h2>` "Posibles duplicados" antes del botón "Guardar" (orden de lectura = orden visual); la `LiveRegion` de la pantalla anuncia un resumen una vez por conjunto nuevo; nunca roba el foco ni bloquea | 1.3.2, 4.1.3, 3.2.2 |
| Advertencia del CUIT | Texto junto al campo en `aria-describedby`, no como error (`aria-invalid` queda en `false`) | 3.3.1, 3.3.3 |
| Ficha | `<h2>` por sección (Teléfonos, Datos, Roles); datos en `<dl>`; C-13 sin rol al cargar la ficha (no interrumpe), y el resultado de archivar o restaurar en el toast | 1.3.1, 4.1.3 |
| Acciones de la ficha | Mientras una escritura espera, su botón queda `aria-disabled` con el foco y las demás `aria-disabled` (INV-F4, DD-F17 de 002); los disparadores de menú nunca se deshabilitan | 2.4.3, 4.1.2 |
| Diálogos | C-11 con `FormDialog` y C-12 con `ConfirmDialog` + `returnFocusRef` (abiertos desde menús o botones que desaparecen); Esc cierra salvo mientras envía | 2.4.3 |
| Textos sin espacios | `overflow-wrap: anywhere` en filas, `<h1>`, `<dl>`, C-06, diálogos y toasts; nunca scroll horizontal a 320 px (NFR-F6) | 1.4.10 |
| Teclado numérico real | `type="tel"` e `inputmode` se verifican a mano en un celular (S-F4, T-003-F603) | — |
| Foco inicial de S-21 | Declarado con `useInitialFocus` y aplicado por `RootLayout` (DD-F21, §18.1): el nombre, o el teléfono si llegó el nombre; el `<form>` lleva el nombre del `<h1>`. Las demás pantallas de 003, el `<h1>` | 2.4.3, 3.2.1 |

**Lo que no se garantiza solo**: axe en E2E por pantalla y por diálogo (T-003-F602) y la verificación
manual de T-003-F603 (teclado de punta a punta en S-20 a S-23, VoiceOver en iOS y, si hay, TalkBack y
NVDA en la búsqueda, el aviso de duplicados, "Ver más" y quitar un rol; 320 px y zoom 200 %). Nada
de 003 queda por debajo de AA a sabiendas.

### 18.1 Foco inicial declarado por la pantalla (DD-F21)

`RootLayout` (001) sigue siendo el único que mueve el foco al presentar una pantalla (INV-F10 de 001).
Una pantalla puede **declarar** otro destino con `useInitialFocus` (§16.1), y `RootLayout` lo usa en
lugar del `<h1>`. La pantalla nunca llama a `focus()` para su foco de llegada (INV-F13).

| Momento | Sin declaración (todas las de 001 y 002) | Declaración con destino conectado | Declaración sin destino conectado |
|---|---|---|---|
| Entrada: cambio de `pathname` o salida de la pantalla de error de render | Foco al `<h1>` (sin cambio) | Foco al destino; el `<h1>` no recibe foco ni `tabIndex` | Foco al `<h1>` |
| Carga del documento (la primera pantalla que aparece, sin navegación) | El foco no se mueve (sin cambio) | Foco al destino | El foco no se mueve |
| La pantalla se reemplaza en el lugar (p. ej. tras "Reintentar") | Foco al `<h1>` nuevo (sin cambio) | Ídem: la declaración no aplica fuera de una entrada | Ídem |
| `document.title` | Del `<h1>` | Del `<h1>` | Del `<h1>` |

- La declaración se registra en un *layout effect*, así existe antes del efecto de `RootLayout` del
  mismo commit (React corre los efectos del hijo antes que los del padre), y se retira al desmontarse:
  atrás desde S-21 vuelve al `<h1>` "Agenda".
- `RootLayout` la evalúa en el momento en que enfocaría el `<h1>`. Si el destino no está en el
  documento, sigue con el `<h1>`.
- **Quién puede declarar**: una pantalla cuyo único propósito es cargar datos y a la que se llega con
  una acción explícita de alta ("Nuevo …", "Cargar a …"). Hoy, solo S-21. Las pantallas de lectura, las
  listas y las de edición (S-23) siguen con el `<h1>`.
- Con el foco en el campo, el lector de pantalla no lee el `<h1>`: el `<form>` lleva su texto como
  nombre accesible (anuncio a verificar en T-003-F603 con VoiceOver de iOS y NVDA).
- Teclado del celular: en Safari de iOS, un `focus()` que no sale del gesto del usuario puede no abrir
  el teclado (S-F10). El foco igual queda en el campo correcto.

---

## 19. Sistema visual

Sin tokens nuevos. Insignias con el componente `badge` existente y los tokens de §19.1 de 001
(`secondary` para roles, `warning`/`warning-muted` para "Archivado", siempre con texto). Ningún color
de la paleta de Tailwind (INV-F23 de 001). La separación de §19.1 de 002 rige igual: lo que se diseña
ahora es estructura, foco, estados y textos; el aspecto lo decide el rediseño.

Ícono de "Agenda" en la barra: uno de lucide-react con el mismo tamaño que los de Inicio y Ajustes
(20 px, `aria-hidden`), por ejemplo `BookUser` (S-F6).

---

## 20. Estructura de carpetas (lo que se agrega)

```text
web/
├── redocly.yaml                         # + entrada '003'
└── src/
    ├── api/
    │   ├── generated/003.ts             # derivado (no se edita)
    │   ├── errorMessages.ts             # + contextos y scopes de §13
    │   ├── queryKeys.ts                 # + parties.*
    │   ├── schema.ts                    # paths = Paths001 & Paths002 & Paths003
    │   └── types.ts                     # + alias de 003
    ├── app/
    │   ├── router.tsx                   # rutas de §6.1
    │   ├── AppShell.tsx                 # "Agenda" en la barra (P-F1)
    │   └── RootLayout.tsx               # aplica la declaración de foco inicial (DD-F21)
    ├── components/
    │   ├── ConfirmDialog.tsx            # + returnFocusRef
    │   └── ui/checkbox.tsx              # CLI de shadcn
    ├── features/parties/                # agenda de terceros (spec 003)
    │   ├── PartiesPage.tsx              # S-20
    │   ├── PartyNewPage.tsx             # S-21
    │   ├── PartyPage.tsx                # S-22
    │   ├── PartyEditPage.tsx            # S-23
    │   ├── abilities.ts                 # §9 (puro)
    │   ├── phones.ts, taxId.ts          # puros
    │   ├── schemas.ts                   # formulario, payloads, criterios de duplicados
    │   ├── labels.ts                    # textos de enumerados con la terminología
    │   ├── api.ts                       # queries, mutaciones, cola por tercero
    │   └── components/                  # C-06 a C-16
    ├── lib/
    │   ├── useHistoryStateValue.ts      # ADR-033
    │   ├── useDebouncedValue.ts
    │   └── initialFocus.ts              # useInitialFocus (DD-F21)
    └── test/
        └── parties.ts                   # handlers MSW y fixtures de 003 (datos ficticios, tipos generados, visibilidad por sesión)
```

`features/parties/` usa el recurso del contrato (`/parties`). Cuando 004 necesite elegir un cliente,
lo que comparta (la query de la agenda, `PartyListItem`, `partyAbilities`) se mueve a `api/` o
`components/` en su spec (P-F19 de 001).

---

## 21. Performance

- **Code splitting**: un chunk por pantalla (S-20 a S-23). `RadioGroup`, `Dialog` y `DropdownMenu` de
  Radix ya están en otros chunks; `Checkbox` es chico. NFR-F1 lo mide.
- **SC-001**: S-20 precarga el chunk de S-21 al montarse (DD-F14), así "Nuevo {cliente}" no espera
  la descarga; el formulario no hace ningún request al abrirse (los nombres y la sesión ya están en
  caché). Guardar es un solo `POST` y la ficha se pinta con la respuesta (`setQueryData`), sin otro
  `GET`. NFR-F2 (b) lo mide.
- **Búsqueda**: *debounce* de 300 ms y un pedido por término; la lista anterior queda a la vista
  (`keepPreviousData`) para que tipear no haga parpadear la lista (CLS, NFR-F04 de 001). NFR-F3.
- **Listas**: páginas de 20 (DD-F4); sin virtualización. La lección de 002 (NFR-F6: 1.000 filas en
  780 ms con 4x) no se repite porque la agenda crece de a 20 por decisión del usuario ("Ver más").
  NFR-F4 mide 200 filas. Si molesta, `React.memo` en `PartyListItem` (la referencia de cada
  `PartySummary` se conserva entre páginas por el *structural sharing* de TanStack Query).
- **Sin trabajo extra por fila**: `PartyListItem` no crea formateadores ni hace búsquedas en la
  terminología por fila (las etiquetas llegan armadas, INV-F14 de 002 como criterio). El nombre como
  `Link` es aceptable con 20 a 200 filas (el costo por fila medido en 002 fue ≈ 0,1 ms con 4x).
- **Duplicados**: un pedido por conjunto de criterios asentado (600 ms o salir del campo); la clave
  normalizada evita pedidos por cambios de formato ("11 4567-8901" y "11-4567-8901" son la misma
  clave).

---

## 22. Decisiones locales (`DD-F`)

| ID | Decisión | Por qué | Descartado | Trade-off |
|---|---|---|---|---|
| **DD-F1** | "Agenda" como tercer ítem de la barra (celular) y de la barra lateral (escritorio), entre "Inicio" y "Ajustes" (P-F1) | Es la palabra con que la spec, los ADR y la gente describen la lista ("cargá su agenda"); "Terceros" es jerga contable; el lugar del medio deja "Ajustes" al final, donde ya está | (a) "Terceros" (glosario, pero poco familiar fuera de la contabilidad); (b) "Contactos" (choca con "datos de contacto" y no está en el glosario); (c) `{Clientes}` con la terminología (la lista también tiene proveedores, empleados y socios); (d) dentro de "Ajustes" (no es configuración: es uso diario) | Un término de UI nuevo para el glosario ("Agenda"). 004 a 010 suman ítems a la barra; con más de cinco, la decisión de agrupar la toma la spec que llegue a ese número |
| **DD-F2** | Rutas de 003 fuera de `RequirePermission` y sin guard propio (§6.1); "Sin permiso" sale del `403` del servidor (DD-F22) | Los dos roles tienen `customers.manage`; el guard está fijado a `settings.manage` y parametrizarlo sería código sin uso | (a) Parametrizar `RequirePermission` con `customers.manage` (cambia un guard compartido para un caso que no ocurre); (b) un guard propio de la feature | Si aparece un rol sin `customers.manage`, cada pantalla muestra "Sin permiso" después de su primer `403` (S-21, al guardar) y no por un guard |
| **DD-F3** | El término de búsqueda vive en `location.state` (ADR-033, P-F10); rol e "incluir archivados" en la URL | La URL de la SPA se pide al servidor al recargar y pasa por proxies, historial sincronizado y enlaces copiados; D-1 cubre solo `/api/v1/parties`. El estado del historial sobrevive a atrás y a recargar sin salir del navegador | Ver ADR-033 | La búsqueda no se comparte por enlace |
| **DD-F4** | Paginación con "Ver más resultados" (`useInfiniteQuery`, `offset`, de a 20) (P-F8) | Accesible con teclado y lector (el pie sigue alcanzable); un toque por página; encaja con `has_more` sin total (plan DD-19) | (a) Scroll infinito (el pie y la barra inferior se alejan al llegar; foco y anuncios difíciles; WCAG 2.1.1 y 2.4.3); (b) páginas numeradas (el contrato no da total; en el celular son objetivos chicos); (c) traer todo (hasta 10.000 terceros con datos personales, ADR-032 lo descartó) | Para llegar lejos hay que tocar varias veces; la búsqueda es el camino rápido |
| **DD-F5** | Búsqueda con *debounce* de 300 ms, `keepPreviousData` y un pedido por término | 300 ms separa ráfagas de tecleo sin que se note la espera; la lista no parpadea; las respuestas fuera de orden no se mezclan (clave por término) | (a) Sin *debounce* (un pedido por tecla: tráfico sin valor y anuncios en cascada); (b) 500 ms o más (se siente lento en la obra); (c) botón "Buscar" (la spec pide resultados mientras se escribe) | 300 ms de espera mínima |
| **DD-F6** | Permisos en la UI con una tabla pura que replica plan §8.4 sobre `permissions` de `/me` (§9) | Sin cambio de contrato; misma tabla que el backend (INV-F2); no pregunta por el rol del usuario (ADR-013) | (a) Que el servidor mande capacidades por tercero (`can_archive`, `can_edit`…; H-2): exacto incluso con roles ocultos, pero suma campos y un cálculo más por fila para un caso raro; (b) mostrar todo y manejar el `403` (botones que fallan siempre para el Operador); (c) ramificar por `session.user.role` (rompe ADR-013) | Dos copias de la tabla, atadas por un test; el caso de roles ocultos da un `403` con texto neutro |
| **DD-F7** | Cola por tercero: todas las escrituras de un tercero con `scope` `party:{id}` y `mutationKey` `['parties','write',id]`; respuestas escritas dentro de la cola (INV-F4) | La lección del catálogo de 002 (revisión 1 del PR #84): dos respuestas fuera de orden dejaban la caché con el estado equivocado | (a) Sin cola (respuestas fuera de orden); (b) deshabilitar toda la pantalla mientras escribe (pierde el foco); (c) optimista (el servidor puede rechazar por permisos) | Una acción espera a la anterior del mismo tercero (< 100 ms en el servidor) |
| **DD-F8** | Quitar un rol (`204` sin cuerpo): con roles visibles restantes, la ficha se actualiza en la caché quitando ese rol y se relee en segundo plano; si no quedaría ninguno, se relee y se espera, y un `404` lleva a "No encontrado" | El `DELETE` solo toca ese rol (contrato): quitarlo de la ficha es exactamente lo que confirmó el servidor, sin ordenar nada. Evita depender de una relectura que puede fallar (lección DD-F15 de 002) | (a) Esperar siempre la relectura (si falla, la ficha queda vieja con el rol quitado a la vista y el foco sin destino); (b) actualización optimista antes de la respuesta (el servidor puede responder `403` o `409`); (c) pedirle al backend que devuelva `Party` (lo descartó el plan DD-20: el tercero puede dejar de ser visible) | Una escritura de la caché armada en el cliente (acotada a sacar un elemento); la relectura en segundo plano la corrige si otra persona cambió algo |
| **DD-F9** | Duplicados como `useQuery` sobre el `POST`, con criterios normalizados en la clave, *debounce* de 600 ms y salida del campo (P-F3); C-06 arriba de "Guardar"; nunca bloquea | Es una consulta (plan DD-21): caché, reintentos y cancelación gratis; 600 ms espera a que el número esté completo; al salir del campo se consulta ya; arriba del botón, se ve antes de guardar | (a) Solo al salir del campo (en el celular, tocar "Guardar" es la salida: el aviso llegaría tarde); (b) solo al enviar, con "¿Guardar igual?" (un paso más en cada alta con coincidencia, contra SC-001; P-5 pide avisar mientras se carga); (c) una mutación (sin caché ni deduplicación) | Un pedido más por alta con datos comparables (< 50 ms en el servidor) |
| **DD-F10** | Alta en una pantalla: Nombre, Teléfono, Email y Roles a la vista; tipo, documento, dirección y notas en "Más datos" cerrado; en edición, todo abierto (P-F5) | SC-001: lo mínimo a la vista y el resto a un toque; el email también cumple P-2 y se usa seguido | (a) Todo a la vista (scroll largo en el celular antes de "Guardar"); (b) solo nombre y teléfono (el que tiene solo email tiene que abrir "Más datos"); (c) asistente por pasos (más toques, más estados) | Un control más ("Más datos"); un error en un campo oculto abre la sección (BR-F22) |
| **DD-F11** | Teléfonos en texto libre con `type="tel"`, sin máscara ni campos separados, y sin replicar la regla de WhatsApp en el cliente (P-F2) | El plan eligió carga libre (DD-7); una máscara se equivoca con fijos, internacionales y números con "15"; replicar DD-7 es otra copia de una regla que el backend puede cambiar sin migrar | (a) Texto libre + aviso en vivo "va a tener WhatsApp" (copia de DD-7 atada por un test, como INV-F4 de 002: útil, pero más código y una regla más para mantener alineada); (b) máscara argentina o campos país/área/número (lo descartó el plan) | El usuario se entera de que no hay WhatsApp en la ficha, no mientras carga (la ayuda del campo lo anticipa) |
| **DD-F12** | Archivados en la misma lista con la casilla "Incluir archivados" y la marca "Archivado"; archivar desde la ficha, sin confirmación; quitar un rol, con confirmación | La spec dice "incluir archivados" y el contrato tiene ese filtro; `ArchivedSection` de 002 necesita la lista completa en el cliente, que acá no existe (paginada); archivar se revierte desde la misma ficha (DD-F9 de 002); quitar un rol no tiene un "Restaurar" al lado y desde 007 depende de saldos | (a) Sección "Archivados" plegada como en 002 (exigiría otra lista paginada); (b) confirmar también archivar (un paso más para algo reversible); (c) no confirmar quitar un rol (un toque por error cambia qué ve el resto) | Dos criterios de confirmación en la misma ficha, cada uno con su motivo |
| **DD-F13** | "Llamar" y "WhatsApp" del teléfono principal en cada fila de la agenda (P-F7) | En la obra, "buscar y llamar" es el uso más común (Historia 2, "a quién se llama"); ahorra entrar a la ficha | (a) Solo en la ficha (un toque y una carga más por llamada); (b) un menú `[⋮]` por fila (un toque más y un menú por fila) | Tres objetivos por fila (nombre, Llamar, WhatsApp) separados ≥ 8 px: filas más altas |
| **DD-F14** | S-20 precarga el chunk de S-21 al montarse | NFR-F2 (b): el formulario abre sin esperar la red | (a) Precargar al tocar (el toque ya espera); (b) S-21 en el chunk de S-20 (agranda la agenda para quien solo busca) | Una descarga de ≤ 40 KB que puede no usarse |
| **DD-F15** | Errores de campo con *scopes* `party` y `referencePay`, rutas con índice normalizadas para el texto, y el mapa `phoneRows` del pedido a la fila (INV-F6) | Las llamadas de 001 y 002 no cambian; el índice del servidor es el del arreglo enviado, que no coincide con las filas si se descartan vacías | (a) No descartar filas vacías (el servidor respondería `required` en una fila que el usuario dejó vacía a propósito); (b) un mapa de alias por formulario | Un valor más que viaja con cada pedido (`phoneRows`) |
| **DD-F16** | El único rol visible no se puede quitar desde la UI; en su lugar, una indicación para darlo de baja que no promete que archivar funcione si puede haber un rol oculto (BR-F6, P-F6) | Para el Administrador es exacto (ve todos los roles); para el Operador evita que un tercero que además es empleado desaparezca de su agenda (R-10 del plan) y que el resultado revele un rol oculto | (a) Ofrecerlo con una advertencia "Puede que dejes de verlo" (el resultado distingue `409` de `204` y revela que hay un rol oculto); (b) ofrecerlo sin advertencia | Un Operador no puede quitarle el rol de cliente a alguien que además es empleado: lo hace un Administrador |
| **DD-F17** | Sumar el rol de proveedor sin poder retirarlo pide confirmación (BR-F5) | Lo sugiere el plan (R-13): el Operador no puede deshacerlo | (a) Sin confirmación (un toque por error obliga a pedirle a un Administrador); (b) no ofrecerlo al Operador (P-1 lo permite) | Un toque más para el Operador en ese caso |
| **DD-F18** | La ficha no se siembra con la fila de la agenda | `PartySummary` no tiene teléfonos completos, documento, dirección ni notas; mostrar media ficha y completarla después mueve el contenido (CLS) y la lección de DD-F17 de 002 desaconseja sembrar con listas que pueden estar viejas | (a) `placeholderData` con el nombre de la fila (el `<h1>` aparece antes, pero la ficha "salta" al completarse); (b) sembrar con la fila (datos incompletos como si fueran la ficha) | Un *skeleton* breve al entrar (< 50 ms en el servidor) |
| **DD-F19** | Edición en una pantalla propia (S-23), no en la ficha | El formulario tiene hasta 13 campos; en el celular una página con su "atrás" y su aviso de salida es más clara que editar en línea; reutiliza C-15 | (a) Edición en línea por sección en la ficha (más estados por sección); (b) un diálogo (13 campos en un diálogo en el celular) | Un toque más para editar |
| **DD-F20** | Un archivado que aparece como posible duplicado se restaura desde el aviso con "Restaurar y abrir", que confirma que se descarta lo cargado (P-F4) | Es el caso para el que el plan incluye archivados en el aviso (DD-3): retomar al que ya existía en vez de crear otro | (a) Solo "Ver ficha" y restaurar desde ahí (dos pasos y el aviso de salida); (b) restaurar sin salir del formulario (quedarían dos formularios con los mismos datos) | Una confirmación más; lo cargado se pierde (era un duplicado) |
| **DD-F21** | La pantalla **declara** su foco inicial con `useInitialFocus` (`lib/initialFocus.ts`) y `RootLayout` lo aplica en lugar del `<h1>`, tras navegar y en la carga del documento (§18.1). Solo S-21 declara | §14.2 y NFR-F2 (b) piden el foco en el nombre al abrir el alta, pero el efecto de `RootLayout` corre después que el de la pantalla y se lo sacaba para darlo al `<h1>` (revisión del PR #108; los tests entraban directo a la URL). Con la declaración, `RootLayout` sigue siendo el único que mueve el foco de llegada, nada cambia sin declaración, y el destino puede depender del estado (nombre o teléfono). Registro de módulo, como `lib/unsavedChanges.ts` | (a) Que `RootLayout` no mueva el foco si ya está dentro de `main`: implícito; no distingue el foco que puso la pantalla del que quedó en un nodo reutilizado (misma ruta, otros parámetros), y cualquier componente que se enfoca al montarse (`LockedNotice`) apagaría INV-F10 sin aviso; (b) `handle` de la ruta con "la pantalla se ocupa": estático (no elige nombre o teléfono) y deja dos responsables del foco; (c) Context de React provisto por `RootLayout`: igual comportamiento, pero un tercer mecanismo para señales pantalla → app; (d) enfocar con `setTimeout` o `requestAnimationFrame`: carrera, doble anuncio (`<h1>` y campo); (e) dejar el `<h1>` también en S-21: contra §14.2 aprobada y un toque más en SC-001 | Una pieza chica en `lib/` y un cambio en `RootLayout` (001). Quien usa lector de pantalla oye el campo y el nombre del formulario en lugar del `<h1>`. En iOS el teclado puede no abrirse solo (S-F10) |
| **DD-F22** | En 003, "Sin permiso" solo después de un `403` del servidor con la sesión releída sin `customers.manage` (INV-F14). Ninguna pantalla corta con `useCan('customers.manage')` ni lo usa para no pedir sus datos. S-20 ya lo hacía así (T-003-F202); S-21, S-22 y S-23 lo siguen | El servidor exige `customers.manage` en todas las rutas de 003 (INV-11 del plan) y es quien decide. Un corte con `useCan` decide con la sesión en caché, que puede estar vieja: mostraría "Sin permiso" a un usuario al que ya le dieron el permiso sin preguntarle al servidor, el defecto que 001 corrigió en su guard con la relectura de DD-F34 (INV-F21 de 001). En S-22 además apagaba la consulta, así que el servidor nunca podía desmentirlo. Con la matriz actual es código que solo corre en tests con sesiones inventadas | (a) Aceptar el corte con `useCan` en S-21 y S-22 (lo que hizo T-003-F203: "Sin permiso" falso con caché vieja, sin relectura, y un guard por pantalla, que DD-F2 (b) descartó); (b) `usePermissionCheck('customers.manage', pathname)` de 001 en cada pantalla o `RequirePermission` parametrizado (correcto, con relectura, pero es DD-F2 (a): código para un rol que no existe); (c) sacar también el `useCan` de S-20 (el `403` de la agenda quedaría en `ErrorState` y no en "Sin permiso", contra §14.1) | Con un rol futuro sin `customers.manage` que llega a `/parties/new` por URL (la barra no le muestra "Agenda"), ve el formulario y recibe "Sin permiso" recién al guardar; S-20, S-22 y S-23 hacen un pedido antes de mostrarlo. Si ese rol entra en la matriz, se revisa DD-F2 (opción a, con la relectura de DD-F34 de 001) |
| **DD-F23** | *(T-003-F604; cierre aprobado por el usuario, 2026-12-09)* Se conserva la memoización ya aplicada: `React.memo` en `PartyListItem` y `useMemo` en `PartiesPage`. La serie final de una página de 20 filas midió 233 ms p75 con CPU 4x, frente al objetivo de 100 ms de NFR-F4. Entre corridas con `memo`, el p75 varió de 219 a 233 ms; la línea base sin `memo` varió de 231 a 245 ms. El usuario acepta el riesgo | Aun con la memoización aplicada, el render medido supera el objetivo; como en DD-F18 de 002, se documenta el resultado y el riesgo aceptado | Cambiar la memoización ya aplicada o modificar el objetivo de NFR-F4 como parte de este cierre | NFR-F4 sigue midiendo por encima del objetivo; se conserva la memoización existente y quedan explícitos la brecha y el riesgo |

---

## 23. Supuestos (`S-F`)

| ID | Supuesto | Si es falso |
|---|---|---|
| S-F1 | En TanStack Query 5.104.3, una query cuyo `queryFn` consumió `signal` se cancela si pierde su último observador mientras lee (cambio de clave al tipear), y `keepPreviousData` muestra los datos de la clave anterior marcados como `isPlaceholderData` (**a validar** en T-003-F202) | La respuesta vieja igual no se muestra (está en otra clave): solo se pierde un pedido. Se documenta |
| S-F2 | En React Router 8.5.3, `navigate(location, { replace: true, state, preventScrollReset: true })` sobre la misma ruta actualiza `location.state` sin desmontar la pantalla ni mover el scroll, y `location.state` sobrevive a atrás/adelante y a recargar la pestaña (**a validar** en T-003-F102) | Respaldo: `window.history.replaceState` con el estado que React Router ya guarda, leyendo con `useLocation`; si tampoco, el término vive solo en memoria y se pierde al volver (se documenta) |
| S-F3 | Las listas de `permissions` de `/me` del Administrador y del Operador después de T-003-B205 son las de la matriz de 001 v0.7.0 (el Operador con `customers.manage`, `suppliers.view_contact` y `suppliers.manage_contact`, sin `party_finances.manage`) | INV-F2 falla con la lista real y se corrige el fixture o se vuelve al plan |
| S-F4 | `type="tel"` muestra el teclado de teléfono en Safari de iOS y Chrome de Android, e `inputmode="numeric"` el numérico (**a validar** a mano en T-003-F603) | Se ajusta `inputmode`; no cambia la lógica |
| S-F5 | `https://wa.me/{n}` abre la app de WhatsApp en el celular y WhatsApp Web en escritorio (**a validar** a mano en T-003-F603) | El enlace sigue siendo correcto; se documenta el comportamiento real |
| S-F6 | lucide-react 1.57.0 tiene un ícono adecuado para la agenda (p. ej. `BookUser`) (**a validar** en T-003-F202) | Se usa otro del mismo set |
| S-F7 | El índice de `phones.N.*` en los `422` es el del arreglo **enviado** (contrato: "índice del elemento, desde 0") | Lo confirma un test con MSW contra el ejemplo del contrato; si el backend usara otro criterio, H nuevo |
| S-F8 | Los grupos de E2E del CI caben en el límite de registros por IP con un grupo nuevo de 2 registros y 4 pedidos de invitación (§F6 de `tasks.md`) | Se parte en dos grupos con un `restart` más |
| S-F9 | **No verificado**: qué pasa con `location.state` al **duplicar** una pestaña y al restaurar la sesión del navegador. El estándar HTML no lo fija, y los navegadores pueden copiar o no el historial al duplicar. Sí se sabe que algunos guardan `history.state` en disco para restaurar la sesión (MDN, `History.pushState`). El diseño no depende de ninguno de los dos comportamientos: con o sin el término, la agenda funciona. Se comprueba en T-003-F603 en Chrome de Android y Safari de iOS (piso de NFR-F02 de 001), y se anota | Si al duplicar se copia el término, la pestaña nueva arranca con la búsqueda (sin efecto en la privacidad: no sale del navegador). Si no, arranca vacía (RF-10) |
| S-F10 | En Safari de iOS, un `focus()` que no sale de un gesto del usuario (llega después de navegar) puede dejar el campo enfocado **sin** abrir el teclado; en Chrome de Android, a verificar (**a validar** a mano en T-003-F603, junto con S-F4) | El foco sigue siendo correcto (teclado y lector); SC-001 en iOS puede necesitar el toque en el campo. Se anota en NFR-F2 (c) y no se agrega ningún truco de foco falso |

---

## 24. Decisiones del usuario (`P-F`)

**Aprobadas por el usuario el 2026-12-05**, todas con la opción A (la recomendada). Ya están
incorporadas al cuerpo del documento.

| ID | Pregunta | Decisión aprobada | Descartado | Dónde se aplica |
|---|---|---|---|---|
| **P-F1** | ¿Cómo se llama y dónde vive la lista de terceros en la navegación? | **A**: "Agenda", tercer ítem entre "Inicio" y "Ajustes" (barra inferior y lateral). Es la palabra que usan la spec y los ADR | B: "Terceros" (jerga contable); C: "Contactos" (choca con "datos de contacto"); D: `{Clientes}` con la terminología (la lista también tiene proveedores, empleados y socios) | DD-F1, §3, §4, §6, glosario |
| **P-F2** | ¿Cómo se escriben los teléfonos en el formulario? | **A**: texto libre con `type="tel"` y una ayuda fija ("con código de área y sin el 15"); la regla de WhatsApp queda solo en el servidor | B: texto libre con aviso en vivo de WhatsApp (copia de la regla DD-7 en el cliente); C: máscara o campos separados (país, área, número) | DD-F11, BR-F10, §14.2 |
| **P-F3** | ¿Cuándo se consulta y cómo se muestra el aviso de posibles duplicados? | **A**: 600 ms después del último cambio en teléfono, email o documento (solo con valores comparables) y al salir del campo; aviso arriba de "Guardar"; nunca frena | B: solo al salir del campo (en el celular llega tarde); C: solo al tocar "Guardar", con "¿Guardar igual?" (un paso más contra SC-001) | DD-F9, BR-F11, INV-F7, §14.5 |
| **P-F4** | ¿Cómo se ofrece retomar a un archivado que aparece como posible duplicado? | **A**: "Restaurar y abrir" en el aviso, con una confirmación que dice que se descarta lo cargado; un `403` deja el formulario intacto y un aviso neutro en lugar del botón | B: solo "Ver ficha" (se restaura desde la ficha); C: nada especial | DD-F20, BR-F13, §13.1, §14.5, §15.4 |
| **P-F5** | ¿Qué campos ve primero el alta rápida? | **A**: Nombre, Teléfono, Email y Roles (con el rol ya marcado) a la vista; el resto en "Más datos" | B: todos a la vista; C: solo Nombre y Teléfono, el email en "Más datos" | DD-F10, §14.2 |
| **P-F6** | ¿Se puede quitar el único rol **visible** de un tercero? | **A**: no; se indica cómo darlo de baja sin prometer que archivar funcione cuando puede haber un rol oculto (`soleRoleHint`) | B: sí, con la advertencia "Puede que dejes de verlo" (el resultado revela un rol oculto); C: sí, sin advertencia | DD-F16, BR-F6, §9.3 |
| **P-F7** | ¿"Llamar" y "WhatsApp" en la fila de la agenda? | **A**: sí, del teléfono principal | B: solo en la ficha | DD-F13, §14.1 |
| **P-F8** | ¿Cómo se pagina la agenda? | **A**: botón "Ver más resultados", de a 20 | B: scroll infinito (pie y barra inalcanzables con teclado); C: páginas numeradas (el contrato no da total) | DD-F4, §14.1, §18 |
| **P-F9** | ¿Cómo se mide SC-001 (menos de 30 segundos desde el celular)? | **A**: en tres partes: estructura en E2E (2 toques, 2 campos, 1 `POST`), tiempo del sistema en un script (≤ 1 s cada tramo, p75, CPU 4x) y cinco altas cronometradas en un celular real, que hace el usuario con las pruebas manuales al final | B: solo lo automatizado; C: solo la prueba manual | NFR-F2, T-003-F601, T-003-F603, T-003-F604 |
| **P-F10** | ¿Dónde vive el término de búsqueda para que sobreviva a volver de una ficha? | **A**: en el estado del historial (`location.state`), fuera de la URL de la SPA (ADR-033). **Aprobada sabiendo que** el término no sale del navegador pero puede persistir en el dispositivo: algunos navegadores guardan `history.state` en disco para restaurar la sesión (MDN, `History.pushState`), igual que el título de la ficha (el nombre del tercero). Qué pasa al duplicar una pestaña no está verificado (S-F9) | B: en la URL (`/parties?q=…`), ampliando D-1 a todas las rutas de la SPA; C: solo en memoria (se pierde al volver de la ficha) | DD-F3, INV-F1, ADR-033 |

---

## 25. Hallazgos para el `backend-architect`

| ID | Hallazgo | Opción recomendada | Estado |
|---|---|---|---|
| **H-1** | `PartySummary` no tiene el documento: cuando la búsqueda encuentra por CUIT o DNI, la fila no muestra por qué coincidió. | **Sin cambio**: sumar `tax_id` a cada fila de la lista manda más datos personales en cada búsqueda para un caso poco frecuente; la ficha lo muestra | Observación, no bloquea |
| **H-2** | La UI no puede saber si un tercero tiene roles ocultos que impiden archivarlo o restaurarlo: al Operador se le ofrece "Archivar" y el servidor responde `403` (§9.3). | **Sin cambio en el contrato**: la UI no promete que archivar funcione cuando el usuario no ve todos los roles (BR-F6) y maneja el `403` con un aviso neutro en lugar del botón (BR-F7). Alternativa, si molesta en la práctica: un booleano calculado por el servidor en `Party` (`can_archive`), que no dice qué rol lo impide | Observación, no bloquea |
| **H-3** | `DELETE /parties/{id}/roles/{role}` responde `204`: la UI quita el rol de la ficha en la caché y relee en segundo plano (DD-F8). | Sin cambio (lo decidió el plan, DD-20) | Observación, no bloquea |

No encontré endpoints, campos ni códigos faltantes para estas pantallas. La tabla "Coordinación con
la sección Frontend" de `tasks.md` alcanza: el permiso nuevo llega por `/me`, los `422` traen rutas
con índice, `whatsapp_number` viene listo y la consulta de duplicados es un `POST`.

**Hallazgos de documentación** (no son del backend): el plan de 003 (§1) dice que el frontend de 002
está "en curso"; está completo salvo T-002-F603. El plan (artefactos) dice que `ui.md` "no existe
todavía": lo corrige una edición de este diseño.

---

## 26. Riesgos

| ID | Riesgo | Prob. | Impacto | Mitigación |
|---|---|:---:|:---:|---|
| RF-1 | La tabla de permisos del cliente diverge de la matriz (un permiso nuevo o un nivel que cambia): botones que fallan con `403` u opciones válidas ocultas | Media | Medio | INV-F2 con la tabla del plan; matriz §27 (cambiar la matriz obliga a cambiar `abilities.ts` en el mismo PR) |
| RF-2 | El Operador ve "Archivar" en un tercero con un rol oculto y recibe `403` | Baja | Bajo | La indicación ya le avisa que puede no funcionar (BR-F6); el `403` reemplaza el botón por un aviso neutro con el foco (BR-F7, §13.1); lo prueba T-003-F501 con un cliente con rol oculto. H-2 deja la salida documentada |
| RF-3 | SC-001 no se cumple en un celular real (cambio de teclado, red lenta, toques de más) | Media | Medio | DD-F10, DD-F14, `type="tel"`, rol preelegido, Enter envía; NFR-F2 medido en tres partes (P-F9) |
| RF-4 | El aviso de duplicados genera muchos pedidos o anuncios mientras se tipea | Baja | Bajo | Solo criterios comparables, 600 ms, clave normalizada; un anuncio por conjunto nuevo |
| RF-5 | Dos personas editan los teléfonos del mismo tercero a la vez: gana el último y se pierde un número | Baja | Bajo | Aceptado por la spec (casos borde); el `PATCH` mínimo (INV-F5) evita pisar los campos que no se tocaron |
| RF-6 | Un error de servidor en un teléfono aparece en la fila equivocada | Media | Bajo | INV-F6 con test de una fila vacía en medio |
| RF-7 | Con muchas páginas cargadas, "Ver más" o un re-render se vuelven lentos (lección de NFR-F6 de 002) | Baja | Bajo | Páginas de 20; NFR-F4 mide 200 filas; salida `React.memo` (§21) |
| RF-8 | Tests con temporizadores falsos y MSW que dejan pedidos retenidos y fallan en el CI (lección del PR #85 de 002) | Media | Bajo | `gate()` liberado en `finally`, ningún `delay('infinite')`; el *debounce* se prueba con temporizadores controlados y `user-event` configurado para avanzarlos |
| RF-9 | Con la relectura de la agenda fallida al volver de una ficha, se ve la agenda de antes (un archivado listado, un nombre viejo) | Baja | Bajo | Nada se decide con la lista (§11.3); abrir la fila lee la ficha; relee al enfocar y al reconectar |
| RF-10 | La búsqueda arranca vacía al abrir la agenda desde un enlace o en otra pestaña (el estado del historial no viaja en los enlaces). Al duplicar una pestaña puede pasar lo mismo o no, según el navegador: no está verificado (S-F9) | Media | Bajo | Aceptado (ADR-033); el filtro de rol sí viaja en la URL; T-003-F603 anota el comportamiento real |
| RF-11 | Los E2E de 003 superan el límite de 5 registros por IP en el CI | Media | Bajo | Grupo nuevo después de un `restart` (S-F8, T-003-F601/F602), con la cuenta en el comentario de `ci.yml` |
| RF-12 | La regla de WhatsApp del servidor da un número que no tiene WhatsApp (fijo de 10 dígitos) | Media | Bajo | R-4 del plan: el enlace solo abre una conversación; el usuario ve el número |

---

### Estado de implementación (2026-12-09)

Las cuatro pantallas diseñadas en §4 están implementadas en `PartiesPage`, `PartyNewPage`,
`PartyPage` y `PartyEditPage`, en las rutas `/parties`, `/parties/new`, `/parties/:partyId` y
`/parties/:partyId/edit`. La navegación usa `location.state` para el término y los datos de
precarga, de acuerdo con ADR-033; la URL conserva solo identificadores y filtros no personales.
También están implementados C-06, C-10, C-11, C-12 y C-13. El atlas registra esta implementación.

T-003-F601, T-003-F602 y T-003-F604 tienen su estado en `tasks.md`. T-003-F603 —las pruebas
manuales de accesibilidad y la medición de SC-001 en un celular real— sigue pendiente hasta las
pruebas manuales finales. La spec no queda declarada completamente verificada.

## 27. Matriz de mantenimiento (documentación viva)

La actualización va **en el mismo cambio** que el código.

| Cuando cambies… | También tenés que actualizar… |
|---|---|
| Un endpoint de 003 (ruta, payload, código) | `contracts/openapi.yaml` de 003 → `npm run gen:api` → §12 + la matriz de estados de la pantalla (§14) + los handlers de `test/parties.ts` |
| Un permiso de la matriz o un nivel por rol del tercero (plan DD-5, §8.4) | `abilities.ts` y la tabla de `abilities.test.ts` (INV-F2) + §9 + BR-F1 a BR-F7 + los textos del Operador |
| `ErrorCode` o un enum que la UI traduce (`PartyRole`, `PartyKind`, `PayPeriod`, `MatchField`) | El `Record` correspondiente (no compila sin él) + §13 o §16 |
| `role_has_balance` (spec 007) | Texto en `errorMessages` (mapa exhaustivo) + C-12 de quitar rol con los saldos por moneda + §13.1 + §15.3 |
| Un largo máximo o un formato del contrato (teléfono, documento, email) | `phones.ts`, `taxId.ts`, `schemas.ts` + *scope* `party` (§13.2) + NFR-F7 |
| La regla de WhatsApp del servidor (plan DD-7) | La ayuda del campo y de la ficha (BR-F10) si cambia lo que hay que escribir; nada más (el cliente no la replica, DD-F11) |
| Una pantalla o ruta de 003, o un parámetro de su URL | §4, §5, §6 + ADR-033 si el parámetro pudiera llevar datos personales (INV-F1) |
| Dónde vive una pieza de estado o una clave de caché | §11 + INV-F4 |
| Una escritura nueva sobre un tercero | La cola por tercero (`scope` y `mutationKey`, INV-F4) + §11.3 + BR-F16 |
| El aviso de duplicados (criterios, momento, acciones) | BR-F11 a BR-F13 + `duplicateProbe` + §14.5 + P-F3/P-F4 registradas |
| La versión de TanStack Query | S-F1 (`signal` y `keepPreviousData`) + DD-F7 (cola con `scope`) + la nota de DD-F33 de 001 |
| La versión de React Router | S-F2 (`location.state` con `replace`) + `useHistoryStateValue.test.tsx` |
| Un texto con "Cliente" | Armarlo con `useTerminology()` (INV-F1 de 002, INV-F3) |
| La ficha suma proyectos (004) o saldos (007) | §14.3 + BR-F23 + P-9 de la spec (marcar como resuelto) + la matriz de estados |
| 004 necesita elegir un cliente | Mover la query de la agenda, `PartyListItem` o `abilities.ts` a `api/`/`components/` (§10.1, §20) |
| Un término de UI nuevo ("Agenda") | `docs/glosario.md` |
| `ci.yml` (grupos de E2E) | El comentario con la cuenta de registros por IP + S-F8 |
| Un `console.*` o un reporte de errores del cliente en `features/parties/` | Nunca con datos del tercero ni con el término (NFR-F8); la captura de consola con canarios de T-003-F601 lo vigila |
| La indicación del único rol o el manejo del `403` al archivar (BR-F6, BR-F7) | `soleRoleHint` y su tabla (T-003-F101) + el escenario del cliente con rol oculto (T-003-F501) + §9.3 |
| El foco de llegada de una pantalla (declarar o dejar de declarar `useInitialFocus`) | §18.1 (quién puede declarar) + la fila de la pantalla en §14 + su test **navegando desde la pantalla anterior**, no solo con la URL directa |
| `RootLayout` o `lib/initialFocus.ts` | §18.1 + INV-F10 de 001 + los tests de foco de `shell.test.tsx` y de T-003-F205 |
| Un rol de la matriz sin `customers.manage` | DD-F2 y DD-F22 (pasar a `RequirePermission` parametrizado, con la relectura de DD-F34 de 001) + §6.1 + INV-F14 |
