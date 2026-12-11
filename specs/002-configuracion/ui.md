# UI (frontend): Configuración por empresa

**Spec**: [`spec.md`](spec.md) (Aprobada 2026-10-23) · **Plan backend**: [`plan.md`](plan.md) (Aprobado
2026-10-23) · **Fecha**: 2026-10-23 · **Autor**: `frontend-architect`
**Estado**: **Aprobado (2026-10-26).** El usuario aprobó el diseño con las opciones recomendadas de
P-F1 a P-F4 ("ok sigamos con la recomendacion", 2026-10-26; registro en §24). ADR-030 pasó a
*Accepted* el mismo día. H-1 quedó resuelto del lado del backend (§25).
**Contrato consumido**: [`contracts/openapi.yaml`](contracts/openapi.yaml) **v0.1.0** (canónico de 002)
y el de 001 en **v0.6.0** (`name_taken`, `Money`; lo sube T-002-B202). Si este documento y los YAML
difieren, mandan los YAML.

**Convención de identificadores** (plan DD-17): en este documento `DD-F`, `INV-F`, `BR-F`, `NFR-F`,
`S-F`, `P-F`, `H-` y `RF-` son **de 002**; los de 001 se citan con su spec ("INV-F01 de 001",
"NFR-F07 de 001"). En el código, los comentarios citan `002/DD-F3`, `002/INV-F2`, y las tareas
`T-002-Fnnn`. Las pantallas siguen la numeración del producto: 001 llegó a S-12, 002 empieza en S-13.

| Archivo | Contenido |
|---|---|
| `ui.md` (este) | Pantallas, rutas, terminología, modelo de estado, matriz de estados, errores, componentes, accesibilidad, `DD-F` |
| [`tasks.md`](tasks.md) §Frontend | Plan TDD del frontend (`T-002-F…`) |
| [`docs/adr/030`](../../docs/adr/030-terminologia-configurable-en-la-interfaz.md) | Terminología configurable en la interfaz (*Accepted*, 2026-10-26) |
| [`ui.md` de 001](../001-empresas-usuarios/ui.md) | Base que este documento no repite: sesión, guards, cliente HTTP, mapa de errores, tokens, PWA, distribución |

Las alternativas de cada decisión están en la columna "Descartado" de §22 (no se abre una sección
de `research.md` para el frontend de 002).

### Registro de aprobación

| Fecha | Qué se aprobó |
|---|---|
| 2026-10-26 | El diseño completo, con P-F1 a P-F4 en la opción recomendada (§24): reordenar sin arrastre (P-F1); corregir en los componentes compartidos, dentro de T-002-F103, los hallazgos 1, 2 y 3 de T-F705 de 001 (P-F2); mantener NFR-F07 de 001 con separación ≥ 8 px en las listas nuevas y en Ajustes (P-F3); los datos sembrados no se renombran solos (P-F4). ADR-030 pasa a *Accepted*. |

**Cambios posteriores a la aprobación** (no cambian lo aprobado):

| Fecha | Origen | Cambio |
|---|---|---|
| 2026-10-26 | Revisión 1 de Codex del PR #49 | **DD-F14, BR-F14 e INV-F11**: mientras hay una escritura de etapas pendiente, ninguna acción calcula una posición nueva ("Subir", "Bajar", "Mover a otra posición…" y el envío de "Nueva etapa" quedan deshabilitados hasta la respuesta). Antes, dos movimientos seguidos en filas distintas mandaban el segundo con una posición calculada sobre la lista vieja. Reordenar sigue siendo por menú y sin arrastre (P-F1 sin cambios). Se corrige además el texto de H-1 (§25): el checkpoint de la Fase 2 exige `make check-all`. |
| 2026-12-01 | Revisión 2 de Codex del PR #79 | **DD-F15, BR-F15, INV-F12 y S-F8; cambian BR-F14, INV-F6, INV-F11 y DD-F14** (decisión del usuario: opción "Lista no confirmada"). Si la relectura de las etapas falla, o la lista quedó invalidada sin una lectura que termine bien, la pantalla muestra el aviso "No pudimos actualizar las etapas." con "Reintentar" y deshabilita "Subir", "Bajar", "Mover a otra posición…", "Eliminar" y el envío de "Nueva etapa" y de "Mover" hasta que una lectura termine bien; crear, mover o eliminar que salen de la cola con esa lista no se envían. Antes, con el `POST` confirmado y el `GET` fallido, "Eliminar" elegía el foco (y "Subir" o "Bajar" la posición) sobre la lista vieja. "Editar" sigue disponible, pero su respuesta ya no se escribe sobre una lista no confirmada: se relee. §16.4 documenta además el `onSend` de `useDeleteStage` (destino del foco elegido al salir de la cola), que llegó con la revisión 1 del mismo PR. Nueva §15.4 |
| 2026-12-01 | Durante T-002-F302, antes de implementar (el `frontend-developer` frenó la tarea: el mismo caso de la revisión 2 de Codex del PR #79, en categorías) | **DD-F16, BR-F16, INV-F13 y RF-11; cambian INV-F6, INV-F12, S-F8, §11.1, §11.3, §11.4, §13.1, §14.3, §16.3, §16.4, §17.1, §18, §20 y §27; nueva §15.5** (decisión del usuario: "solución mínima", sin texto visible nuevo). Todas las escrituras de categorías terminan en `invalidateQueries(categories)`; si esa relectura falla, la lista vieja sigue a la vista, sin aviso. Con esa lista no confirmada (la misma condición que etapas, que pasa a definirse una sola vez por clave de query en `api/listConfirmation.ts`), el chequeo local de nombre repetido no bloquea: sale el request y decide el `409 name_taken`. El destino del foco tras archivar o restaurar se elige con la primera lista confirmada después de la respuesta, y no al mandar la acción. Antes, «Combustible» archivada con la relectura fallida bloqueaba sin request un alta de «Combustible» que el servidor acepta, y archivar una vecina mandaba el foco a la fila de «Combustible», que desaparecía con la lista nueva y dejaba el foco en `<body>`. Las cuatro escrituras de categorías esperan su relectura; `focusTargetAfterRemoval` suma `remainingIds` (opcional) y `CategoryListItem` suma `triggerRef`. En el mismo PR (decisión del usuario), seguimiento de T-002-F202 (cambian BR-F15, BR-F16, §13.1, §14.2, §16.2 y §17.1): con la lista de etapas no confirmada, el chequeo local de nombre repetido de "Editar etapa" no bloquea; sale el `PATCH` y el `409 name_taken` va al campo. Antes, eliminar «X» con la relectura fallida y después renombrar otra etapa a «X» quedaba bloqueado sin request. "Nueva etapa" no tiene el caso: su envío ya espera la lista confirmada y el chequeo corre al enviar, con la lista de ese momento. También en el mismo PR (decisión del usuario), lo mismo para el tipo: con la lista de etapas no confirmada, "Editar etapa" no evalúa en el cliente las reglas del pipeline (BR-F3, `afterTypeChange`); el `PATCH` sale y un `409 invalid_state` se explica con el texto de §13.2 (cambian además BR-F3, §13.2 y el campo "Tipo" de C-03). Antes, con una etapa de cierre ganado recién agregada y la relectura fallida, pasar «Finalizado» a "Abierta" quedaba bloqueado en el cliente aunque el servidor lo aceptaba. `checkTakenName` pasa a ser `listConfirmed`: un solo indicador para los dos chequeos |
| 2026-12-02 | Decisión del usuario antes de T-002-F402 (extender INV-F13 al catálogo, con el criterio de DD-F16: sin texto visible nuevo; con Archivados vacía, el foco va a "+ Nuevo ítem", y "Restaurar" sigue activo con la lista no confirmada, las dos con la opción recomendada) | **DD-F17 y RF-12; cambian INV-F6, INV-F9, INV-F13, S-F8, §11.1, §11.3, §11.4, §14.4, §14.5, §16.3, §16.4, §18, §20 y §27; nueva §15.6.** En S-15, "Restaurar" quita la tarjeta de Archivados; si la relectura de `['settings','catalog-items']` falla, la lista vieja la sigue mostrando, y con dos restauraciones seguidas el foco, elegido sobre esa lista, iba a una tarjeta que desaparecía con la lista nueva y quedaba en `<body>` (rompe INV-F6). Ahora el destino se elige con la primera lista confirmada desde la respuesta, con el algoritmo de §14.3, que sale de `CategoriesPage` a un hook compartido (`usePendingFocus`) sin cambiar S-14. Mientras espera, "Restaurar" queda `aria-disabled` (no `disabled`) y conserva el foco; si la relectura falla, el foco se queda ahí. Las cuatro mutaciones del catálogo esperan su `invalidateQueries`, con la clave exacta de la lista. S-17 se siembra con el ítem de la lista solo con la lista confirmada; si no, lo lee. La base del `PATCH` mínimo es el ítem con el que se inició o se reinició el formulario, no una lectura posterior ni la respuesta de archivar o restaurar. "Archivar ítem" y "Restaurar" de S-17 también quedan `aria-disabled` mientras esperan. Sin aviso ni acción bloqueada. El nombre repetido no aplica (P-9 permite nombres iguales) y archivar se hace desde S-17, donde nada desaparece |
| 2026-12-04 | T-002-F602 (E2E de accesibilidad y tamaños) | **Cambia §18 (fila "Textos sin espacios").** El E2E encontró desbordes con nombres o textos largos sin espacios a 320 y 375 px: el título y la descripción de los diálogos (`¿Eliminar la etapa «WWW…»?`), la columna de `DialogContent`, que crecía con el valor del Select de "Mover a otra posición…", y las condiciones comerciales en la solo lectura de S-19. Se corrigió en los componentes compartidos (`DialogTitle`, `DialogDescription`, `AlertDialogTitle` y `AlertDialogDescription` con `overflow-wrap: anywhere`; `DialogContent` con una sola columna `minmax(0, 1fr)`) y en S-19. Sin cambio de textos, tamaños ni ubicación. Lo fija `configuration-accessibility.spec.ts` |
| 2026-12-04 | T-002-F604. Decisiones del usuario: "optimizar el render", sin cambio visible; NFR-F6 se mide como render tras la respuesta; la optimización va por pasos y con traza; si no alcanza, el riesgo queda aceptado hasta 005, sin paginar. La misma decisión suma al colector de CI una medición de `/` con sesión iniciada | **DD-F18, INV-F14, S-F9 y RF-13; cambian NFR-F2, NFR-F6, RF-8, §16.4, §21 y §27.** Con 1.000 ítems, la lista del catálogo tardaba 780 ms de render tras la respuesta con CPU 4x, contra los 500 ms de NFR-F6. Casi todo ese tiempo era montar las filas. NFR-F6 fija cómo se mide: render tras la respuesta de `GET /catalog-items`, p75, CPU 4x, recorrido desde Ajustes. El tiempo desde el clic se informa sin objetivo. El render se optimiza por pasos, sin cambio visible, y cada paso se mide. Paso 1: una traza de diagnóstico y `formatMoney` con un `Intl.NumberFormat` por moneda, reutilizado (antes se creaba uno por llamada). Paso 2, condicional: el nombre de la fila como `<a href>` nativo, con un solo manejador de clic para la lista, en lugar de un `Link` por fila. Entra solo si la traza del paso 1 muestra que `Link` pesa lo suficiente para dejar el render en 500 ms o menos; el criterio está en DD-F18. Si después de los pasos aplicados sigue arriba de 500 ms, el riesgo queda aceptado y lo retoma 005 con la búsqueda. `content-visibility` queda descartado. Además, el colector de CI suma `/` con sesión iniciada: sin sesión, `/` redirige a `/login` y nunca medía la espera de nombres de §9.3 (NFR-F2). Las corridas con sesión no guardan trazas ni registros de protocolo. El validador de la evidencia falla si aparecen, o si hay una dirección de correo fuera de `example.test` |

---

## 0. Contexto y validación del stack

**Brownfield.** El frontend de 001 está completo (Fases F0 a F7 en `main`, PR #45). Detecté en
`web/package.json`: React 19.3.1, React Router 8.4.0 (modo *data*, sin loaders), TanStack Query
5.104.3, openapi-fetch 0.17.0 con tipos de openapi-typescript 7.13.0, React Hook Form 7.90.0 + Zod
4.6.7, shadcn/ui sobre `radix-ui` 1.8.1, Tailwind CSS 4.3.3, sonner 2.0.8, Vitest 5.0.5 + Testing
Library + MSW 3.0.3, Playwright 1.64.1 y TypeScript 5.9.3. Checkpoint: `npm run check` (en `web/`) y
`make check-all`. **Diseño sobre eso, sin dependencias nuevas**: los componentes de shadcn que faltan
(`dialog`, `textarea`) los genera su CLI sobre el paquete `radix-ui` que ya está instalado.

Lo que 002 reutiliza tal cual de 001 (no se repite acá): `RequireSession`, `RequirePermission` y la
salida de sesión (§6.4 de 001), el cliente `api` y `ApiError` (§11.3 de 001), `messageForError` y
`fieldErrorMessage` (§12 de 001, que 002 amplía), `useUnsavedChangesGuard` (DD-F32 de 001),
`ConfirmDialog`, `FormAlert`, `LiveRegion`, `ErrorState`, `EmptyState`, `PageHeader`,
`SubmitButton`, la cola de mutaciones con `scope` (DD-F33 de 001) y los tokens de §19 de 001.

**Arquetipo**: *SPA con sesión*, pantallas de configuración tipo "lista con acciones" (etapas,
categorías, catálogo) y dos formularios de una sola entidad (nombres, condiciones). Lo transversal
es la **terminología** (§9): a partir de 002, toda pantalla con sesión nombra a Proyecto, Cliente y
Presupuesto como los llama la empresa.

**Rediseño visual previsto.** El usuario va a rediseñar el aspecto de toda la app al final. Este
documento diseña **comportamiento, semántica, foco, estados y textos**; el aspecto queda en los
tokens y componentes existentes (§19). Los wireframes son estructurales: dicen qué hay y en qué
orden, no cómo se ve. Ninguna decisión de esta spec depende de un color, una tipografía o un
espaciado salvo los mínimos de accesibilidad (objetivos de 44 px, contraste).

---

## 1. Resumen ejecutivo

Cinco pantallas nuevas debajo de Ajustes (etapas, categorías, catálogo, nombres personalizados y
condiciones de los presupuestos), legibles por cualquier rol y editables solo por el Administrador:
el Operador ve las mismas pantallas en solo lectura, nunca "Sin permiso" (FR-008). Todo dato vive
en la caché de TanStack Query; los cambios de etapas salen en cola, como los de la empresa en 001,
porque el servidor reordena posiciones, y mientras uno está pendiente ninguna acción calcula una
posición nueva (DD-F14). Las reglas del pipeline se replican en una función pura
para **explicar antes** por qué un cambio no se puede hacer; el servidor sigue decidiendo. Reordenar
se hace con acciones de menú ("Subir", "Bajar", "Mover a…"), operables con teclado y lector de
pantalla, sin arrastre. Los nombres personalizados se aplican en toda la interfaz con un hook de
terminología que resuelve género, artículos y minúsculas (ADR-030), y reemplazan los textos de 001
que nombraban clientes, proyectos y presupuestos. El precio de referencia del catálogo es el primer
importe del sistema: entra `lib/money.ts` (ADR-023), sin punto flotante. El nuevo `name_taken` del
contrato de 001 v0.6.0 rompe a propósito el mapa exhaustivo de errores: su texto entra en la misma
rama que el cambio de contrato (T-002-F001).

---

## 2. Constitution Check (frontend)

| Principio | Estado | Cómo se cumple |
|---|:---:|---|
| **I. Simplicidad** | ✅ | Una pantalla por recurso; altas y renombres de etapas y categorías en un diálogo de la misma pantalla. Sin arrastre, sin librería nueva, sin store. El tipo de una categoría lo da el botón de su sección (un campo menos). Mensajes en lenguaje de negocio ("Tiene que quedar al menos una etapa de cierre ganado"). |
| **II. Genérico por configuración** | ✅ | Ninguna pantalla tiene texto de un rubro. Los sustantivos Proyecto, Cliente y Presupuesto salen de la configuración de la empresa (§9, INV-F1). La UI nunca ramifica por `system_key` ni por código de plantilla (INV-F7). |
| **III. Aislamiento** | ✅ (N/A cliente) | Las claves nuevas de la caché caen con el `clear()` de la salida de sesión (INV-F03 y DD-F35 de 001). |
| **IV. Integridad del dinero** | ✅ | El precio de referencia se carga y se muestra con `parseMoneyInput` y `formatMoney` por manipulación de texto (ADR-023), con el tope 2^53 − 1 de ADR-029. Nunca `parseFloat` ni división por 100 (INV-F5). "Sin precio" es `null`, nunca 0. |
| **V. SDD** | ✅ | Derivado de la spec aprobada, el plan y el contrato. Cada escenario Dado/Cuando/Entonces tiene su fila `[T]` en `tasks.md`. |
| **VI. Tests primero** | ✅ | Todas las fases TDD; las reglas del pipeline del cliente se prueban con la misma tabla que T-002-B301 del backend. |
| **VII. Mobile-first** | ✅ | Diseño base 360×640, mínimo 320 px; listas de tarjetas; menús y diálogos dentro del viewport (NFR-F4); objetivos ≥ 44 px, también en enlaces con aspecto de botón (NFR-F3). |

---

## 3. Usuarios, contexto y lenguaje

| Perfil | Situación | Consecuencia |
|---|---|---|
| Administrador que arma la configuración | Una vez al empezar (desde la plantilla) y retoques esporádicos; celular o PC | Listas cortas, acciones en un menú por fila, explicación antes de un cambio imposible |
| Operador | Necesita leer etapas, catálogo y condiciones para trabajar (004 y 005) | Las mismas pantallas, sin controles de edición, con un aviso que dice quién puede cambiarlas |
| Cualquiera, en toda la app | Lee "Obras" donde la empresa dice "Obras" | Terminología resuelta en un solo lugar (§9) |

### Lenguaje de la interfaz (alineado con `docs/glosario.md` y plan §17)

| Concepto | Texto en la UI | No usar |
|---|---|---|
| Etapa (`Stage`) | "etapa"; la lista: "etapas de {los proyectos}" | "pipeline" en textos visibles (sí en documentos), "estado" |
| Tipo `open` / `won` / `lost` | "Abierta" / "Cierre ganado" / "Cierre perdido" | "ganada", "cerrada" sola |
| Etapa inicial | "Etapa inicial" (marca de la primera) | "por defecto" |
| Categoría `income` / `expense` | "Ingreso" / "Egreso"; secciones "Ingresos" / "Egresos" | "debe/haber", "rubro contable" |
| Categoría de sistema | "Del sistema" | "protegida", "bloqueada" |
| Archivar / Restaurar | "Archivar" / "Restaurar"; sección "Archivadas" (categorías) y "Archivados" (ítems) | "borrar", "desactivar" |
| Ítem de catálogo (`CatalogItem`) | "ítem"; la pantalla: "Catálogo" | "producto" solo |
| Precio de referencia | "Precio de referencia"; vacío: "Sin precio de referencia" | "precio 0", "a cotizar" como dato |
| Unidad `unit` / `square_meter` / `linear_meter` / `hour` / `other` | "Unidad" / "m²" / "Metro lineal" / "Hora" / "Otra" | |
| Nombres personalizados (`Labels`) | "Nombres personalizados" | "etiquetas", "labels" |
| Condiciones por defecto (`QuoteDefaults`) | "Condiciones de {los presupuestos}": "Validez" y "Condiciones comerciales" | "términos" |

---

## 4. Inventario de pantallas

| ID | Pantalla | Ruta | Acceso | Propósito | Historia |
|---|---|---|---|---|---|
| S-08 *(cambia)* | Ajustes | `/settings` | Sesión | Suma la sección "Configuración", visible para todos los roles | FR-008 |
| S-13 | Etapas | `/settings/stages` | Sesión (escribe: `settings.manage`) | Ver el pipeline; agregar, editar (nombre, tipo, color), mover y eliminar etapas | Historia 1, FR-001 |
| S-14 | Categorías | `/settings/categories` | Sesión (escribe: `settings.manage`) | Ver ingresos y egresos; agregar, renombrar, archivar y restaurar | Historia 3, FR-003, FR-004 |
| S-15 | Catálogo | `/settings/catalog` | Sesión (escribe: `settings.manage`) | Ver los ítems activos y archivados; entrar a crear o editar | Historia 4, FR-005 |
| S-16 | Nuevo ítem | `/settings/catalog/new` | Sesión + `settings.manage` | Crear un ítem | Historia 4.1 |
| S-17 | Editar ítem | `/settings/catalog/:catalogItemId` | Sesión + `settings.manage` | Editar, archivar o restaurar un ítem | Historia 4.1, 4.3 |
| S-18 | Nombres personalizados | `/settings/labels` | Sesión (escribe: `settings.manage`) | Cómo llama la empresa a Proyecto, Cliente y Presupuesto | Historia 2, FR-002 |
| S-19 | Condiciones de los presupuestos | `/settings/quote-defaults` | Sesión (escribe: `settings.manage`) | Validez y condiciones comerciales por defecto | Historia 6, FR-007 |
| C-03 | Diálogos de etapa | — (en S-13) | Administrador | Nueva etapa, editar etapa, mover a otra posición | Historia 1 |
| C-04 | Diálogo de categoría | — (en S-14) | Administrador | Nueva categoría (de ingreso o de egreso), renombrar | Historia 3 |
| C-05 | Explicación de acción bloqueada | — (en S-13) | Administrador | Dice por qué no se puede eliminar, mover o cambiar el tipo, y qué hacer antes | Historia 1.4 |

"Solo lectura" no es una ruta ni un estado de guard: es la misma pantalla sin controles de edición,
calculada con `useCan('settings.manage')` (BR-F1).

**No se hace en 002** (non-goals): arrastrar para reordenar (P-F1), buscar o filtrar el catálogo
(plan DD-16: lo decide 005 si el catálogo crece), mostrar en el registro qué trae cada plantilla,
pasos nuevos en "Primeros pasos" del panel, mover proyectos al eliminar una etapa (004).

---

## 5. Mapa de navegación

```mermaid
flowchart TD
    PANEL["S-07 Panel<br/>/"]
    SETTINGS["S-08 Ajustes<br/>/settings"]
    STAGES["S-13 Etapas<br/>/settings/stages"]
    CATS["S-14 Categorías<br/>/settings/categories"]
    CATALOG["S-15 Catálogo<br/>/settings/catalog"]
    NEWITEM["S-16 Nuevo ítem<br/>/settings/catalog/new"]
    ITEM["S-17 Editar ítem<br/>/settings/catalog/:id"]
    LABELS["S-18 Nombres<br/>/settings/labels"]
    QD["S-19 Condiciones<br/>/settings/quote-defaults"]
    SD["C-03 Diálogos de etapa"]
    BD["C-05 Acción bloqueada"]
    CD["C-04 Diálogo de categoría"]

    PANEL <-->|"barra de navegación"| SETTINGS
    SETTINGS -->|"Configuración (todos)"| STAGES
    SETTINGS --> CATS
    SETTINGS --> CATALOG
    SETTINGS --> LABELS
    SETTINGS --> QD
    STAGES -->|"Agregar, Editar, Mover a (Admin.)"| SD
    STAGES -->|"acción que rompe el pipeline"| BD
    CATS -->|"Agregar, Renombrar (Admin.)"| CD
    CATALOG -->|"Nuevo ítem (Admin.)"| NEWITEM
    CATALOG -->|"nombre del ítem (Admin.)"| ITEM
    NEWITEM -->|"guardado o cancelar"| CATALOG
    ITEM -->|"guardado o volver"| CATALOG
```

**Botón atrás del navegador**: todas las pantallas son rutas reales. Los diálogos no son rutas: atrás
con un diálogo abierto vuelve a la pantalla anterior y el diálogo se descarta sin aviso (sus
formularios tienen 1 a 4 campos; DD-F6). S-16 y S-17 con cambios sin guardar piden confirmación al
salir (`useUnsavedChangesGuard`, DD-F32 de 001), igual que S-18 y S-19. Tras crear un ítem, S-16
navega a S-15 con `replace` (atrás no vuelve al formulario vacío).

---

## 6. Rutas

### 6.1 Árbol (agrega a §6.1 de 001)

```text
[RequireSession] → AppShell
├── settings                         SettingsPage           (cambia: sección "Configuración")
├── settings/stages                  StagesPage             (lectura para todos; escritura con settings.manage)
├── settings/categories              CategoriesPage         (ídem)
├── settings/catalog                 CatalogPage            (ídem)
├── settings/labels                  LabelsPage             (ídem)
├── settings/quote-defaults          QuoteDefaultsPage      (ídem)
└── [RequirePermission settings.manage]
    ├── settings/catalog/new             CatalogItemNewPage
    └── settings/catalog/:catalogItemId  CatalogItemEditPage
```

- Las cinco pantallas de lectura van **fuera** de `RequirePermission` (FR-008, P-5): el Operador las
  abre y ve solo lectura. Las dos de escritura del catálogo van dentro, como las de 001.
- `:catalogItemId` no se valida en el cliente: un id que no es UUID o de otra empresa responde `404`
  y la pantalla muestra su estado "No encontrado" (§14.5).
- Cada pantalla es un chunk propio cargado con `lazy` (grupo 3 de §23 de 001).

### 6.2 Guards

Sin cambios de comportamiento en los guards de 001. Un solo agregado en `RequireSession`: con la
sesión presente, precarga los nombres personalizados (§9.3, DD-F2). La precarga vive en la parte
interna (`GuardedSession`), que no existe durante una salida de sesión, así que no rompe INV-F22 de
001.

> **La autorización real la hace el servidor** (ADR-013, INV-11 del plan). Ocultar "Agregar etapa" a
> un Operador es UX: si un cliente manipulado lo intenta, el servidor responde `403` y la UI lo
> maneja (§13.1).

---

## 7. Reglas de UI (`BR-F`)

| ID | Regla | Fuente |
|---|---|---|
| BR-F1 | Con `settings.manage`, S-13 a S-19 muestran los controles de edición. Sin él, las mismas pantallas en solo lectura: sin botones de agregar, sin menús de acciones, formularios como texto, y un aviso informativo "Solo un administrador puede cambiar {esto}." (`FormAlert` `info`, sin anuncio). Nunca "Sin permiso" en esas rutas. | FR-008, P-5, plan DD-11 |
| BR-F2 | La primera etapa lleva la marca "Etapa inicial". Cada etapa muestra su tipo en texto ("Abierta", "Cierre ganado", "Cierre perdido") y su color con el nombre del color en texto en los selectores; el color nunca es el único dato. | Historia 1.4, P-6, P-7 |
| BR-F3 | Antes de enviar crear, cambiar el tipo, mover o eliminar una etapa, la UI evalúa las reglas del pipeline sobre la lista **resultante** (`pipelineViolation`, §16.4). Si se rompen, no manda nada: en el diálogo de edición o de alta, error en el campo; en "Eliminar" o "Subir/Bajar/Mover a", el diálogo C-05 con el motivo y qué hacer antes. Es UX: si la lista estaba vieja, el servidor responde `409 invalid_state` y la UI lo explica y refresca (§13.2). Excepción: al cambiar el tipo en "Editar etapa" con la lista no confirmada, no se evalúa nada en el cliente y decide el servidor (BR-F15, punto 3). | Historia 1.4, plan DD-5, INV-2 |
| BR-F4 | "Subir" no se ofrece en la primera etapa ni "Bajar" en la última (no hay nada que explicar: no existe el lugar). "Mover a otra posición…" se ofrece siempre que haya al menos dos etapas. | Historia 1.1 |
| BR-F5 | Eliminar una etapa pide confirmación y dice que no se puede recuperar. | Historia 1.3, P-2 |
| BR-F6 | Las categorías "Del sistema" se pueden renombrar y nunca muestran "Archivar". La UI lo decide con `category.system`, nunca con el valor de `system_key` (INV-F7). | Historia 3.3, FR-004 |
| BR-F7 | El tipo de una categoría lo fija el botón de su sección ("Agregar" en Ingresos crea un ingreso); el diálogo dice "El tipo no se puede cambiar después." y no ofrece cambiarlo. | Historia 3.1 |
| BR-F8 | Archivar una categoría o un ítem no pide confirmación (se puede restaurar); el resultado lo confirma un toast que dice dónde quedó ("La encontrás en Archivadas."). | Historia 3.2, 4.3 |
| BR-F9 | En un ítem, el precio de referencia es opcional: importe vacío = sin precio (`null`), y entonces la moneda no se envía. `0,00` es un precio válido y se muestra como tal. La moneda propuesta es la moneda base de la empresa. | Historia 4.1, P-9, plan DD-9 |
| BR-F10 | Con la unidad "Otra", aparece "Nombre de la unidad" (obligatorio, hasta 20 caracteres); con otra unidad no se muestra ni se envía. | Historia 4.1, P-9 |
| BR-F11 | Los textos de toda pantalla con sesión que nombran a Proyecto, Cliente o Presupuesto usan los nombres personalizados con su concordancia (§9). Los **datos** que contienen esas palabras (la etapa "Presupuesto", la categoría "Cobros de clientes") no cambian solos: los renombra el Administrador (P-F4, aprobada). | Historia 2, P-3, ADR-030 |
| BR-F12 | Todo botón de envío queda deshabilitado con texto de progreso mientras la operación está en curso; las acciones de una fila se deshabilitan mientras esa fila tiene una operación pendiente. | BR-F10 de 001 |
| BR-F13 | Salir de S-16, S-17, S-18 o S-19 con cambios sin guardar pide confirmación (textos del aviso de S-11 de 001). Los diálogos de etapa y categoría no la piden. | DD-F32 de 001, DD-F6 |
| BR-F14 | Mientras hay una escritura de etapas pendiente (crear, editar, mover o eliminar), "Subir", "Bajar" y "Mover a otra posición…" de **todas** las filas, y el botón de envío del diálogo "Nueva etapa", quedan deshabilitados; vuelven cuando la respuesta se escribió en la lista. "Editar" y "Eliminar" de las demás filas siguen disponibles (identifican la etapa por id y esperan en la cola), salvo "Eliminar" con la lista no confirmada (BR-F15). La región viva de la pantalla dice qué se está esperando ("Moviendo «{nombre}»…"). | DD-F14, revisión 1 de Codex del PR #49 |
| BR-F15 | **Lista no confirmada.** Si la lista de etapas quedó invalidada sin una lectura posterior que terminara bien, o la última lectura falló teniendo datos (`useStageListUnconfirmed()`, §11.3), la pantalla sigue mostrando la lista que tiene y: (1) muestra el aviso N "No pudimos actualizar las etapas." con "Reintentar" (§14.2), al Administrador y al Operador, salvo mientras hay una escritura de etapas pendiente (rige BR-F14) o corre una lectura que todavía no falló; (2) para el Administrador, "Subir", "Bajar", "Mover a otra posición…" y "Eliminar" de todas las filas, y el envío de "Nueva etapa" y de "Mover «{nombre}»", quedan deshabilitados hasta que una lectura termine bien; (3) "Editar" sigue disponible: no calcula posiciones ni elige vecinos. El nombre lo decide el servidor: con la lista no confirmada, el chequeo local de nombre repetido de "Editar etapa" no bloquea; el `PATCH` sale y, si el nombre está tomado, el `409 name_taken` va al campo (§13.1; la misma regla que BR-F16 en categorías). Con la lista no confirmada tampoco se evalúan en el cliente las reglas del pipeline sobre el tipo (BR-F3, `afterTypeChange`): el `PATCH` sale y, si las rompe, el servidor responde `409 invalid_state` y el diálogo lo explica con el texto de §13.2, conservando lo elegido. Crear, mover o eliminar que llegan a salir de la cola con la lista no confirmada no se envían, y la pantalla lo explica (§13.1) | DD-F15, revisión 2 de Codex del PR #79 (decisión del usuario, 2026-12-01) |
| BR-F16 | **Nombre repetido con la lista de categorías no confirmada.** Si la lista de categorías no está confirmada (la misma condición que BR-F15: la query `['settings','categories']` tiene datos y `state.isInvalidated`, §11.3), el chequeo local de nombre repetido de C-04 no bloquea: el envío sale y, si el nombre está tomado, el servidor responde `409 name_taken` y el campo muestra el mismo texto (§13.1). Con la lista confirmada bloquea sin request, como siempre. S-14 no muestra aviso ni deshabilita nada por esto: en categorías nada depende de posiciones (DD-F16). En S-13 rige lo mismo para "Editar etapa" (BR-F15, punto 3) | DD-F16, durante T-002-F302 (decisión del usuario, 2026-12-01: "solución mínima", sin texto visible nuevo) |

---

## 8. Requisitos no funcionales (`NFR-F`)

Siguen vigentes los NFR-F01 a NFR-F13 de 001. Además:

| ID | Requisito | Valor | Cómo se mide |
|---|---|---|---|
| NFR-F1 | Presupuesto de JS | Cada chunk de S-13 a S-19 ≤ 40 KB gzip (como las pantallas de Ajustes de 001). **Objetivo** | Reporte de `vite build`, T-002-F604 |
| NFR-F2 | LCP con la espera de nombres | `/` sigue ≤ 2,5 s p75 (NFR-F03 de 001; hoy 2052 ms) con la precarga y la espera de §9.3 | Lighthouse como T-F704 de 001, T-002-F604. En CI, cada corrida del job de WebKit mide además `/` con sesión iniciada (`rootSession` en `statistics.json`: 1 calentamiento y 5 corridas intercaladas, p75 = 4.ª de 5). Sin sesión, `/` redirige a `/login` y no ejercita la espera. El resultado se informa, no bloquea (T-002-F604) |
| NFR-F3 | Objetivos táctiles | ≥ 44×44 CSS px en **todo** control, incluidos los enlaces con aspecto de botón ("+ Nuevo ítem") y los enlaces sueltos ("← Ajustes"). En los grupos de opciones (tipo, color, unidad, género) el objetivo es la tarjeta `<label>` entera, no el círculo del radio. En las listas de enlaces y de tarjetas (Ajustes y las listas de 002), los objetivos vecinos quedan separados ≥ 8 px (NFR-F07 de 001 sin cambios, P-F3) | E2E con aserción de tamaño (T-002-F602) + T-002-F603 |
| NFR-F4 | Reflow | Sin scroll horizontal a 320 px; los menús de acciones y los diálogos caben en el viewport y su texto salta de línea (WCAG 1.4.10) | E2E a 320 y 375 px (T-002-F602) |
| NFR-F5 | Largos | Los máximos del cliente se cuentan en *code points* (`Array.from(texto).length`), como el servidor cuenta runas: un emoji cuenta 1 | Unitarios (T-002-F101) |
| NFR-F6 | Volumen | Listas sin paginación ni virtualización hasta los volúmenes de S-1 del plan (30 etapas, 200 categorías, 1.000 ítems). Con 1.000 ítems activos, la lista del catálogo se pinta en ≤ 500 ms **después de la respuesta** de `GET /catalog-items` (p75), con CPU 4x de Chrome como proxy de un Android de gama media. El tiempo desde el clic y la carga en frío se informan sin objetivo: suman la descarga del chunk y la red, que no dependen del volumen. **Objetivo, no medición.** *(2026-12-04, decisión del usuario)*: si no se cumple después de los pasos de DD-F18 que se apliquen, el riesgo queda aceptado y lo retoma 005 (RF-8). No se pagina en 002 | `render-catalogo.mjs` del reporte de T-002-F604: 1.000 ítems sembrados por la API, viewport 412 × 823, recorrido "dentro de la app" (clic en "Catálogo" desde Ajustes), 1 calentamiento y 10 corridas, p75 = 8.ª de 10. Se mide antes de DD-F18 y después de cada paso |
| NFR-F7 | Respuesta a mover | "Moviendo…" aparece en el mismo cuadro del toque (INP ≤ 200 ms); el orden nuevo, al llegar la respuesta | Inspección manual (T-002-F603) |

---

## 9. Terminología: nombres personalizados en toda la interfaz (Historia 2, P-3, ADR-030)

### 9.1 Qué resuelve

La empresa elige singular, plural y género de Proyecto, Cliente y Presupuesto. La interfaz tiene que
decir "Nueva obra", "Las obras abiertas", "Etapas de las obras", "Se usan en los PDF de tus
cotizaciones", sin que cada pantalla reimplemente la concordancia.

### 9.2 Mecanismo

```ts
// src/lib/terminology.ts — puro (sin red, sin React)
import type { Labels, GrammaticalGender } from '@/api/types';

export type TermEntity = 'project' | 'customer' | 'quote';

export interface EntityTerm {
  singular: string;                 // tal como lo escribió el Administrador: "Obra" (inicio de frase, títulos)
  plural: string;                   // "Obras"
  gender: GrammaticalGender;        // 'masculine' | 'feminine'
  lower: { singular: string; plural: string };   // medio de frase: "obra", "obras" (midSentence)
  article: {
    the: 'el' | 'la';               // el proyecto / la obra
    theP: 'los' | 'las';            // los proyectos / las obras
    a: 'un' | 'una';                // un presupuesto / una cotización
    ofThe: 'del' | 'de la';         // del proyecto / de la obra
    toThe: 'al' | 'a la';           // al cliente / a la comitente
  };
}
export type Terminology = Record<TermEntity, EntityTerm>;

/** Los nombres de las plantillas (spec, "Plantillas de rubro"): Proyecto/Proyectos, Cliente/Clientes,
 *  Presupuesto/Presupuestos, todos masculinos. Respaldo si la lectura falla (DD-F2). */
export const DEFAULT_LABELS: Labels;

/** Primera letra en minúscula solo si el resto de la primera palabra ya está en minúscula:
 *  "Obra" → "obra"; "Orden de trabajo" → "orden de trabajo"; "OT", "PyME" y "obra" quedan iguales. */
export function midSentence(text: string): string;

/** Elige la forma concordante: byGender(t.project.gender, { masculine: 'Nuevo', feminine: 'Nueva' }). */
export function byGender<T>(gender: GrammaticalGender, forms: { masculine: T; feminine: T }): T;

export function terminologyFrom(labels: Labels): Terminology;
```

```ts
// src/api/labels.ts — query compartida (la usan el shell y todas las features; §9.1 de 001, P-F19 de 001)
export const labelsQuery: ReturnType<typeof queryOptions<Labels>>;   // ['settings','labels'], GET /settings/labels, staleTime 5 min
export function useLabels(): UseQueryResult<Labels, ApiError>;
/** Siempre devuelve una terminología: la de la caché si hay datos; si la lectura falló, la de
 *  DEFAULT_LABELS. Solo se usa debajo de AppShell, que no pinta <main> hasta que la lectura terminó
 *  (DD-F2), así que nunca devuelve los nombres por defecto "mientras carga". */
export function useTerminology(): Terminology;
```

Uso en un componente (el texto vive en el componente, como pide ADR-023):

```ts
const t = useTerminology();
const title = `Etapas de ${t.project.article.theP} ${t.project.lower.plural}`;      // "Etapas de las obras"
const closed = byGender(t.project.gender, { masculine: 'cerrados', feminine: 'cerradas' });
```

### 9.3 Carga (DD-F2)

```mermaid
sequenceDiagram
    autonumber
    participant G as RequireSession (GuardedSession)
    participant Q as TanStack Query
    participant SH as AppShell (chunk lazy)
    participant API as /api/v1

    G->>Q: useSession
    Q->>API: GET /me
    API-->>Q: 200 SessionInfo
    G->>Q: prefetchQuery labels (una vez por usuario)
    par chunk del shell
        G->>SH: render Outlet, descarga el chunk
    and nombres
        Q->>API: GET /settings/labels
    end
    alt nombres en caché o la lectura terminó con error
        SH-->>SH: pinta header, nav y main con useTerminology
    else lectura todavía en curso
        SH-->>SH: header y nav, y en main el indicador de carga
    end
    opt la lectura falla (red o 5xx, después de los reintentos)
        SH-->>SH: main con DEFAULT_LABELS, sin aviso
    end
```

- El shell pinta el encabezado y la navegación de inmediato; solo `<main>` espera, con el mismo
  indicador de carga de la pantalla de arranque (`role="status"`, nombre accesible "Cargando").
  Desde 004 la navegación también usará nombres: entonces la espera incluirá la barra (lo decide
  004; hoy la barra solo dice "Inicio" y "Ajustes").
- `staleTime` 5 min y `refetchOnWindowFocus` por defecto: un cambio hecho por otro Administrador se
  ve al volver a la pestaña. `PUT /settings/labels` escribe la respuesta en la caché y toda la
  interfaz cambia sin recargar.
- Un `401` en la lectura dispara la salida de sesión de 001 como cualquier query (§12.4 de 001).
- `<main>` espera solo la **primera** lectura. Cuando termina, con datos o con error, el shell no
  vuelve a mostrar el indicador aunque la query regrese a `pending`: si falló, cada pantalla que monta
  la reintenta (`retryOnMount`), y sin ese pestillo el shell desmontaría la pantalla, que al volver a
  montarse reintentaría otra vez, sin fin. Tampoco se pierde lo escrito en un formulario si una
  relectura por foco de ventana falla. (Encontrado al implementar T-002-F501.)

### 9.4 Textos de 001 que pasan a usar la terminología

Relevado en `web/src` el 2026-10-23 (grep de "proyecto", "cliente" y "presupuesto"):

| Dónde | Texto actual | Texto con terminología (ejemplo "Obra", "Comitente" masc., "Cotización" fem.) |
|---|---|---|
| S-09 Usuarios, estado vacío (dos lugares en `features/users/pages.tsx`) | "Invitá a alguien de tu equipo para que cargue clientes y proyectos." | "…para que cargue `{customer.lower.plural}` y `{project.lower.plural}`." → "…comitentes y obras." |
| S-10 Invitar, descripción del rol Operador | "Carga clientes, proyectos, presupuestos y cobros. No ve finanzas ni ajustes." | "Carga comitentes, obras, cotizaciones y cobros. No ve finanzas ni ajustes." |
| S-11 Datos de la empresa, bajada (`CompanyPage` y `CompanyEditor`) | "Se usan en los PDF de tus presupuestos." | "Se usan en los PDF de tus cotizaciones." |

No los usan: las pantallas públicas (S-01 a S-06, sin sesión), los mensajes de error de
`errorMessages.ts` (ninguno nombra esas entidades) ni los emails (P-3). El wireframe de S-07 en
`ui.md` de 001 dice "Completá los datos de tu empresa (para los presupuestos)", pero el código dice
"Completá los datos de tu empresa": el documento de 001 quedó desactualizado (hallazgo de
documentación, sin cambio de código).

**Vigilancia** (INV-F1): `terminologyLiterals.test.ts` recorre `src/**/*.tsx` fuera de `*.test.*`,
`features/auth/` (pantallas públicas) y `features/configuration/labels/LabelsPage.tsx` (que nombra
los conceptos que se renombran), y falla si un literal de texto contiene
`/\b(proyecto|cliente|presupuesto)s?\b/i`.

---

## 10. Arquitectura

### 10.1 Capas y módulos (agrega a §9.1 de 001)

```mermaid
graph TB
    subgraph SPA["SPA (web/src)"]
        APP["app/<br/>router (rutas nuevas), RequireSession (precarga de nombres),<br/>AppShell (espera de nombres), SettingsPage"]
        subgraph CONF["features/configuration/"]
            ST["stages/<br/>StagesPage, diálogos, pipeline.ts, api.ts"]
            CA["categories/<br/>CategoriesPage, diálogo, api.ts"]
            CT["catalog/<br/>CatalogPage, ítem nuevo y edición,<br/>schemas.ts, api.ts"]
            LB["labels/<br/>LabelsPage"]
            QD["quoteDefaults/<br/>QuoteDefaultsPage, api.ts"]
            SHC["components/ (de la feature)<br/>ReadOnlyNotice, ArchivedSection"]
        end
        USERS["features/users, features/tenant<br/>(textos con terminología)"]
        COMP["components/<br/>SettingsLinkList, FormDialog,<br/>BlockedActionDialog, ui/dialog, ui/textarea"]
        API["api/<br/>labels.ts (query compartida), errorMessages (name_taken,<br/>contextos nuevos), queryKeys, types, schema (& Paths002)"]
        LIB["lib/<br/>terminology.ts, money.ts, textLength.ts, removalFocus.ts"]
    end
    APP --> CONF
    APP --> API
    CONF --> COMP
    CONF --> API
    CONF --> LIB
    USERS --> API
    USERS --> LIB
    API --> LIB
```

Reglas de dependencia (las de §9.1 de 001, que vigila `importBoundaries.test.ts`):

- `features/configuration/*` no importa otras features salvo `features/auth/session`. Lo que use una
  segunda feature (004 consumirá etapas; 005, catálogo y condiciones; 006, categorías) se mueve a
  `api/` cuando esa spec lo necesite (P-F19 de 001), no antes.
- Los nombres personalizados ya son compartidos (shell, users, tenant, configuration): su query vive
  en `api/labels.ts` desde el principio; la lógica pura, en `lib/terminology.ts`.
- `components/` no importa `api/`: los componentes de presentación reciben los textos ya armados con
  la terminología.

### 10.2 Invariantes del diseño (`INV-F`)

Propiedades que se rompen **sin que falle la compilación**. Cada una tiene su test.

| ID | Invariante | Test |
|---|---|---|
| INV-F1 | Ningún texto visible de una pantalla con sesión escribe "proyecto(s)", "cliente(s)" ni "presupuesto(s)": los arma con `useTerminology()` (§9.4). Se rompe si alguien escribe el literal | `terminologyLiterals.test.ts` (T-002-F501) |
| INV-F2 | `<main>` del shell no pinta su contenido hasta que la lectura de nombres terminó (con datos o con error), y `useTerminology()` nunca devuelve los nombres por defecto mientras hay una lectura en curso sin datos. Se rompe si el shell deja de esperar o si el hook devuelve el respaldo durante `isPending` | `terminologyLoading.test.tsx` (T-002-F501) |
| INV-F3 | Las mutaciones de etapas (crear, editar, mover, eliminar) comparten la cola `STAGE_CHANGES_SCOPE` y la clave de mutación `STAGE_MUTATION_KEY`: cada una sale cuando terminó la anterior. Toda escritura de una respuesta en `['settings','stages']` cancela antes las lecturas en vuelo de esa clave (como DD-F33 de 001). Se rompe si una mutación de etapas pierde el `scope` o la clave, o escribe sin cancelar | `StagesOrder.test.tsx` (T-002-F202) |
| INV-F4 | Las reglas del pipeline del cliente (`pipelineViolation` y las funciones `after*`) dan el mismo resultado que la tabla de T-002-B301 del backend para cada fila de esa tabla. Un cliente más estricto que el servidor impediría cambios válidos; uno más laxo solo produce un `409` explicado | `pipeline.test.ts` (T-002-F201) |
| INV-F5 | Ningún importe pasa por punto flotante: el texto del usuario se convierte a centavos solo con `parseMoneyInput`, y los centavos se muestran solo con `formatMoney` y `formatMoneyInput` (`lib/money.ts`). Ningún archivo fuera de `lib/money.ts` llama a `parseFloat`, `Number()` ni divide por 100 sobre un importe | `money.test.ts` (2^53 − 1 exacto, T-002-F102) + revisión |
| INV-F6 | Cuando el elemento con el foco desaparece por una acción del usuario (eliminar una etapa, archivar o restaurar una categoría o un ítem), el foco va a un destino definido: el disparador de acciones de la fila siguiente de la misma lista, o el de la anterior, o el botón de agregar de la sección (o el `<h1>` si no hay). Nunca queda en `<body>`. Al mover una etapa, el foco vuelve al disparador de esa misma etapa en su lugar nuevo, salvo que el usuario ya lo haya llevado a otro control mientras esperaba (no se le roba el foco). Al eliminar, el destino se elige cuando el `DELETE` sale de la cola y **solo sobre una lista confirmada** (BR-F15): si no lo está, el `DELETE` no sale y el foco vuelve al `[⋮]` de esa fila. Si el `DELETE` se confirmó pero la relectura falló, el foco, que quedó sin dueño al cerrarse la confirmación, va a "Reintentar" del aviso N; cuando una lectura confirma la lista, va al destino elegido. Si N desaparece con el foco en "Reintentar" y no hay un destino pendiente, el foco va a "+ Agregar etapa" (o al `<h1>`). Al archivar o restaurar una categoría (S-14), o al restaurar un ítem desde Archivados (S-15), el destino se elige **cuando llega la lista nueva**, no al mandar la acción: con la primera lista confirmada desde la respuesta (DD-F16, DD-F17), la siguiente del orden que tenía la sección de la fila al mandar la acción que siga estando en esa misma sección de la lista nueva; si no hay, la anterior; si no, "+ Agregar" de la sección de su tipo en S-14 o "+ Nuevo ítem" en S-15 (o el `<h1>`). Si la relectura falla, la fila sigue a la vista y el foco se queda en su control (el `[⋮]` en S-14, "Restaurar" en S-15) hasta que una lectura confirma la lista. El destino se aplica solo si en ese momento el foco está en `<body>` o en el control de esa fila (INV-F13, §14.3, §14.4) | `removalFocus.test.ts` + tests de pantalla (T-002-F202, T-002-F302, T-002-F402) |
| INV-F7 | La UI nunca ramifica por el valor de `system_key` ni por el código de plantilla: solo por `category.system`. Una clave de sistema nueva (006) no necesita cambios en el cliente | `CategoriesPage.test.tsx` (fila con una clave desconocida para el cliente) (T-002-F302) |
| INV-F8 | En las rutas de lectura de 002 el Operador nunca ve "Sin permiso": ve la pantalla en solo lectura. Un `403 forbidden` en una escritura deja la pantalla montada, refresca la sesión (manejador global de 001) y, si el permiso se perdió, la pantalla pasa a solo lectura | Tests de pantalla con sesión de Operador (T-002-F202, F302, F402, F502) |
| INV-F9 | Un `PATCH` de etapa o de ítem lleva solo las claves que cambiaron, y nunca `null` en `name`, `type`, `color` ni `unit`; si nada cambió, no sale ningún request (el contrato responde `400` a `{}` y a esos `null`). En S-17, "lo que cambió" se mide contra la **base del formulario**: el ítem con el que se inició o con el que se reinició al guardar. Nunca contra una lectura posterior del ítem (el refetch al enfocar) ni contra la respuesta de archivar o restaurar: si no, un campo que la persona no tocó viajaría con el valor que muestra el formulario y pisaría uno más nuevo del servidor (DD-F17) | `stageChanges` y `catalogItemChanges` (T-002-F201, T-002-F401); `CatalogItemPage.test.tsx` (T-002-F402): base del `PATCH` |
| INV-F10 | Los largos máximos del cliente se cuentan en *code points* (`countCodePoints`) y coinciden con los del contrato (etapa y categoría 60, ítem 120, descripción 1.000, unidad 20, nombres 40, condiciones 2.000) | `textLength.test.ts`, `schemas.test.ts` (T-002-F101, F401, F501) |
| INV-F11 | Toda posición que la pantalla de etapas envía (`move` o `position` al crear), y todo destino de foco tras eliminar, se calculó con la lista que dejó la **última escritura confirmada** y que una lectura (o la respuesta de mover) **confirmó**. Mientras `useStageWritePending()` es verdadero, "Subir", "Bajar", "Mover a otra posición…" y el envío de "Nueva etapa" están deshabilitados, así ninguna posición se calcula sobre una lista que la cola todavía va a cambiar (DD-F14). Mientras `useStageListUnconfirmed()` es verdadero, esos mismos y "Eliminar" también, y la cola no deja salir crear, mover ni eliminar: ninguna posición ni ningún vecino se calcula sobre una lista que una lectura fallida o una invalidación sin lectura dejó vieja (DD-F15). Se rompe sin que falle la compilación si alguna de esas acciones se habilita con una escritura pendiente o con la lista no confirmada, si una mutación de etapas deja de llevar `STAGE_MUTATION_KEY`, o si crear, mover o eliminar salen de la cola sin comprobar la lista | `StagesOrder.test.tsx` (T-002-F202): dos movimientos seguidos en filas distintas; agregar con la relectura fallida y después "Subir" y "Eliminar"; un `DELETE` en cola cuando la relectura falla (revisión 2 de Codex del PR #79); cada uno con su mutación |
| INV-F12 | La lista de etapas pasa a confirmada solo con una lectura completa que termina bien o con la respuesta de mover (la lista completa del servidor). Ninguna escritura parcial de la caché la confirma: con la lista no confirmada, la respuesta de editar **no** se escribe con `setQueryData` (eso pondría `isInvalidated` en `false` sobre un orden viejo, §11.3); la mutación relee la lista y espera esa lectura. La condición se calcula en un solo lugar para todas las listas (`isListUnconfirmed`, `api/listConfirmation.ts`, DD-F16); `isStageListUnconfirmed` y `useStageListUnconfirmed()` la aplican a `['settings','stages']`, y son las que usan el hook y las mutaciones de etapas. Se rompe sin que falle la compilación si alguien vuelve a escribir la etapa editada sobre una lista no confirmada o calcula la condición con otra señal (`isStale`, `isRefetchError`) | `StagesOrder.test.tsx` (T-002-F202): editar con la lista no confirmada y la relectura fallida, con su mutación (`setQueryData`) |
| INV-F13 | S-14, S-15 y S-17 no deciden nada con una lista no confirmada (`isListUnconfirmed` sobre `['settings','categories']` o `['settings','catalog-items']`, DD-F16, DD-F17). En S-14, el chequeo de nombre repetido bloquea sin request solo con la lista confirmada (BR-F16). El destino del foco tras archivar o restaurar una categoría, o tras restaurar un ítem desde S-15, se elige con la primera lista confirmada desde la respuesta, sobre el orden que tenía la sección al mandar la acción (INV-F6), con un solo algoritmo para las dos pantallas (`usePendingFocus`, §14.3, §16.4). S-17 se siembra con el ítem de la lista solo si la lista está confirmada; si no, lee el ítem. Las mutaciones de categorías y del catálogo esperan su `invalidateQueries` (las del catálogo, con la clave exacta de la lista). El control que tiene el foco mientras su acción espera nunca pasa a `disabled`: los `[⋮]` de S-14 no se deshabilitan, y "Restaurar" de S-15 y "Archivar ítem" y "Restaurar" de S-17 quedan `aria-disabled`; con la relectura fallida, el foco espera en ese control. Se rompe sin que falle la compilación si el chequeo se consulta sin la condición, si el destino se elige al mandar la acción o sobre la lista vieja, si S-17 se siembra con la lista no confirmada, si una mutación deja de esperar su relectura, si uno de esos controles pasa a `disabled` o si la condición se calcula fuera de `isListUnconfirmed` | `CategoriesPage.test.tsx` (T-002-F302): escenarios A y B del `frontend-developer`, la relectura que falla y sus mutaciones; `CatalogPage.test.tsx` y `CatalogItemPage.test.tsx` (T-002-F402): restauraciones seguidas con la relectura fallida, el sembrado de S-17 y sus mutaciones; `api/listConfirmation.test.ts` |
| INV-F14 | Ninguna fila de S-15 crea un formateador de importes: `formatMoney` reutiliza un `Intl.NumberFormat` por moneda, que se crea la primera vez que se formatea esa moneda (DD-F18, paso 1). Se rompe sin que falle la compilación si `formatMoney` vuelve a crear el formateador en cada llamada, o si un componente de la lista formatea importes con su propio `Intl.NumberFormat` | `money.test.ts` (un constructor por moneda) y `CatalogPage.test.tsx` (200 ítems, dos constructores como mucho) (T-002-F604) |

---

## 11. Modelo de estado

### 11.1 Clasificación de cada pieza nueva

| Pieza | Categoría | Dónde vive | Notas |
|---|---|---|---|
| Etapas activas (`Stage[]`) | Server state | `['settings','stages']` (`GET /stages`) | Orden del servidor (`position`) |
| Categorías, activas y archivadas (`Category[]`) | Server state | `['settings','categories']` (`GET /categories?include_archived=true`) | Una sola lectura; la pantalla separa por tipo y por `archived` (derivado). DD-F7 |
| Ítems, activos y archivados (`CatalogItem[]`) | Server state | `['settings','catalog-items']` (`include_archived=true`) | Ídem |
| Un ítem (`CatalogItem`) | Server state | `['settings','catalog-items', id]` (`GET /catalog-items/{id}`) | S-17 se puede recargar; con la lista en caché **y confirmada**, se siembra con `initialData` del ítem de la lista; con la lista no confirmada no se siembra y se lee (INV-F13, DD-F17) |
| Nombres personalizados (`Labels`) | Server state | `['settings','labels']` (`api/labels.ts`) | Precarga (§9.3) |
| Condiciones por defecto (`QuoteDefaults`) | Server state | `['settings','quote-defaults']` | |
| Terminología (`Terminology`) | Derivado | `useTerminology()` sobre `['settings','labels']` | No se guarda |
| ¿La acción rompe el pipeline? | Derivado | `pipelineViolation(after…(stages, …))` | No se guarda |
| ¿Hay una escritura de etapas pendiente? | Derivado | `useStageWritePending()` = `useIsMutating({ mutationKey: STAGE_MUTATION_KEY }) > 0` | No se guarda; decide BR-F14 (DD-F14) |
| ¿La lista de etapas está sin confirmar? | Derivado | `useStageListUnconfirmed()` = la query `['settings','stages']` tiene datos **y** su `state.isInvalidated` es `true` (§11.3). Se lee de la `QueryCache` (`getQueryState` + `getQueryCache().subscribe`), no de un estado propio ni del resultado del observer. Las mutaciones usan la misma función pura `isStageListUnconfirmed(client)` | No se guarda; decide BR-F15 (DD-F15). Junto con `query.isError` y `query.fetchStatus` decide si se ve el aviso N (§14.2) |
| ¿La lista de categorías está sin confirmar? | Derivado | `useListUnconfirmed(queryKeys.settings.categories)`: la misma condición y la misma función que etapas (`api/listConfirmation.ts`, §11.3) | No se guarda; decide BR-F16 y cuándo se resuelve el destino de foco pendiente de S-14 (INV-F13). No muestra nada en pantalla |
| ¿La lista de ítems está sin confirmar? | Derivado | `useListUnconfirmed(queryKeys.settings.catalogItems)` en `CatalogPage` (leída una vez); `isListUnconfirmed(client, queryKeys.settings.catalogItems)` en el `initialData` de `useCatalogItem` | No se guarda; decide cuándo se resuelve el destino de foco pendiente de S-15 y si S-17 se siembra (INV-F13, DD-F17). No muestra nada en pantalla |
| ¿Puede editar? | Derivado | `useCan('settings.manage')` | |
| Diálogo abierto (alta, edición, mover, eliminar, explicación) y fila de origen | Client local | `useState` de `StagesPage` / `CategoriesPage` | La fila de origen sirve para devolver el foco (INV-F6) |
| Destino de foco pendiente de S-14 y de S-15 (la fila, su sección y el orden de esa sección al mandar la acción) | Client local | Un `useRef` dentro de `usePendingFocus` (§16.4), uno por pantalla (`CategoriesPage`, `CatalogPage`). Hay uno solo por pantalla: la última acción lo reemplaza al mandarse | Lo registran archivar, restaurar o renombrar en S-14, y restaurar en S-15; queda armado cuando la mutación responde bien y se borra si falla; se resuelve con la primera lista confirmada (INV-F6, INV-F13, §14.3) y se pierde al salir de la pantalla |
| Sección "Archivadas" abierta | Client local | `ArchivedSection` | Se cierra al salir de la pantalla |
| Valores de formularios y errores | Client local | React Hook Form | Valores iniciales copiados de la caché (permitido por INV-F01 de 001) |
| Texto de la región viva de S-13 ("Moviendo «…»…", el resultado y "Actualizamos las etapas.") | Client local | Texto de la `LiveRegion` de S-13 | Cambia al empezar y al terminar cada movimiento, y cuando la lista sale de "no confirmada" (INV-F19 de 001, BR-F15) |

Sin store ni Context nuevo. Ningún dato de configuración se copia fuera de la caché (INV-F01 de 001).

### 11.2 Configuración de las queries

| Query | `staleTime` | Por qué |
|---|---|---|
| `['settings','labels']` | 5 min | Cambia solo desde S-18, que escribe la caché |
| `['settings','stages']`, `['settings','categories']`, `['settings','catalog-items']`, `['settings','catalog-items', id]`, `['settings','quote-defaults']` | 30 s (el de 001) | Otro Administrador puede cambiarlas; el refetch al enfocar las trae |

Reintentos, `networkMode` y manejadores globales: los de §10.2 de 001, sin cambios.

### 11.3 Claves e invalidación

```ts
// src/api/queryKeys.ts — se agrega
settings: {
  all: ['settings'] as const,
  stages: ['settings', 'stages'] as const,
  categories: ['settings', 'categories'] as const,
  catalogItems: ['settings', 'catalog-items'] as const,
  catalogItem: (id: string) => ['settings', 'catalog-items', id] as const,
  labels: ['settings', 'labels'] as const,
  quoteDefaults: ['settings', 'quote-defaults'] as const,
},
```

| Mutación | Endpoint | Efecto en la caché |
|---|---|---|
| Crear etapa | `POST /stages` | Cola de etapas. Al salir de la cola, si la lista no está confirmada, falla sin request (`StageListUnconfirmedError`, DD-F15). `invalidateQueries(stages)` y se espera (las posiciones de las demás cambiaron; la respuesta trae solo la nueva) |
| Editar etapa | `PATCH /stages/{id}` | Cola. Con la lista confirmada: `cancelQueries(stages)` y reemplaza la etapa en la lista con la respuesta (no cambia posiciones). Con la lista no confirmada: `invalidateQueries(stages)` y se espera, **sin** escribir la respuesta (INV-F12) |
| Mover etapa | `POST /stages/{id}/move` | Cola. Al salir, si la lista no está confirmada, falla sin request. `cancelQueries(stages)` y `setQueryData(stages, respuesta.items)`: la respuesta es la lista completa, así que confirma la lista aunque no lo estuviera |
| Eliminar etapa | `DELETE /stages/{id}` | Cola. Al salir, si la lista no está confirmada, falla sin request y sin llamar a `onSend`; si lo está, `onSend` recibe ese orden (INV-F6). `invalidateQueries(stages)` y se espera |
| `404` o `409 invalid_state` en etapas | — | `invalidateQueries(stages)` (la lista estaba vieja) |
| `409 name_taken` (etapa o categoría) | — | `invalidateQueries` de la lista (otra persona pudo haber creado ese nombre) |
| Crear, renombrar, archivar o restaurar categoría | `POST /categories`, `PATCH …`, `…/archive`, `…/restore` | `invalidateQueries(categories)` y se espera (el orden lo decide el servidor: tipo, sistema, nombre; no se reordena en el cliente). Si la relectura falla, la mutación igual termina bien y la lista queda no confirmada (DD-F16) |
| `404` en categorías | — | `invalidateQueries(categories)` |
| Crear ítem | `POST /catalog-items` | `setQueryData(catalogItem(id), respuesta)` + `invalidateQueries(catalogItems)` con la clave exacta, y se espera. Desde S-16 la lista no tiene observadores: la invalidación no lee (la espera no demora) y la lectura sale cuando S-15 se monta después del `replace` (DD-F17) |
| Editar, archivar o restaurar ítem | `PATCH …`, `…/archive`, `…/restore` | `setQueryData(catalogItem(id), respuesta)` + `invalidateQueries(catalogItems)` con la clave exacta (la entrada del ítem ya tiene la respuesta: no se relee), y se espera. Desde S-17 la lista no lee (sin observadores); restaurar desde S-15 sí: la mutación sigue pendiente ("Restaurando…") hasta que la relectura termina, bien o mal. Si falla, la mutación igual termina bien y la lista queda no confirmada (DD-F17) |
| `404` en un ítem | — | `removeQueries(catalogItem(id))` + `invalidateQueries(catalogItems)` con la clave exacta |
| Guardar nombres | `PUT /settings/labels` | `cancelQueries(labels)` y `setQueryData(labels, respuesta)`: toda la interfaz cambia |
| Guardar condiciones | `PUT /settings/quote-defaults` | `cancelQueries(quoteDefaults)` y `setQueryData` |

Las cuatro mutaciones de etapas esperan su `invalidateQueries` o hacen su `setQueryData` dentro de la
mutación, así `useStageWritePending()` vuelve a falso recién cuando la lista que se ve es la
confirmada por esa escritura (INV-F11).

**Cuándo la lista cuenta como confirmada** (DD-F15, INV-F12). Esperar el `invalidateQueries` no
alcanza: si la lectura falla, TanStack Query no rechaza esa promesa y conserva los datos anteriores; si
la query está inactiva (pantalla desmontada), la invalidación no lee y se resuelve con la caché vieja.
La lista **no está confirmada** mientras `['settings','stages']` tiene datos y su `state.isInvalidated`
es `true`. Cómo cambia ese campo en TanStack Query 5.104.3 (`query-core/src/query.ts`; S-F8):

| Evento sobre la query | `state.isInvalidated` | Qué significa para S-13 |
|---|---|---|
| `invalidateQueries`, activa o inactiva | `true` | Sin confirmar hasta que una lectura termine bien |
| Lectura que falla teniendo datos (acción `error`) | `true`, haya habido invalidación o no (un refetch al enfocar que falla también cuenta) | Sin confirmar; los datos viejos siguen en pantalla y `status` queda en `'error'` hasta un éxito |
| Lectura que termina bien (acción `success`) | `false` | Confirmada |
| `setQueryData` (acción `success` con `manual`) | `false` | Confirma **siempre**: por eso solo se usa con una lista completa del servidor (mover) y editar no escribe sobre una lista sin confirmar (INV-F12) |
| `cancelQueries` (con `revert`) | vuelve al valor de antes de esa lectura | Una lectura cancelada no confirma ni desconfirma |

No sirven las señales del observer: `isStale` es verdadero a los 30 s (`staleTime`) aunque nada
haya fallado, e `isRefetchError` no ve la invalidación sin lectura ni la pausa sin red.

**Categorías** (DD-F16). La tabla de arriba describe la query, no la pantalla: la misma condición
rige para `['settings','categories']`, y la calcula la misma función (`isListUnconfirmed(client,
queryKey)` en `api/listConfirmation.ts`, que etapas también usa). Las cuatro escrituras de categorías
esperan su `invalidateQueries`, como las de etapas. Cuando responden, si la relectura terminó bien,
la lista que hay en la caché ya es la confirmada; si falló, la lista queda sin confirmar y S-14 no la
usa ni para decidir un nombre repetido (BR-F16) ni para elegir el destino del foco (INV-F13). A
diferencia de S-13, no se bloquea nada y no hay aviso: ninguna escritura de categorías calcula
posiciones.

**Catálogo** (DD-F17). La misma condición, sobre `['settings','catalog-items']`. Cada escritura del
catálogo escribe la respuesta en `['settings','catalog-items', id]`, invalida la lista con la clave
exacta (la entrada del ítem ya tiene la respuesta del servidor y no se relee) y espera esa
invalidación. Desde S-16 y S-17 la lista no tiene observadores: la invalidación solo la marca, la
espera no demora y la lectura sale cuando S-15 se monta (una lista invalidada está *stale*).
Restaurar desde S-15 sí relee y espera esa lectura. Con la lista sin confirmar, S-15 no la usa para
elegir el destino del foco y S-17 no se siembra con ella (INV-F13). Como en S-14, no se bloquea nada
y no hay aviso.

### 11.4 Concurrencia

- **Entre pestañas o Administradores**: el contrato no tiene versión ni `ETag` en la configuración.
  El servidor serializa (lock por empresa en etapas, nombres y condiciones; por fila en categorías e
  ítems) y cada respuesta es el estado confirmado. La UI muestra siempre lo que respondió el
  servidor: si moví "En curso" a la posición 1 con una lista vieja, la lista que vuelve dice dónde
  quedó cada etapa y el anuncio usa esa respuesta ("quedó en la posición 1 de 6"). Un renombre
  simultáneo de la misma etapa: gana el último (aceptado, RF-3).
- **Nombres personalizados**: `PUT` completo. Si dos Administradores guardan a la vez, el segundo
  pisa lo que el primero cambió en otra entidad (RF-3; raro, sin `If-Match` en el contrato).
- **Dentro de la pestaña**: las escrituras de etapas salen en cola (INV-F3), así una respuesta vieja
  de "mover" no pisa una lista más nueva. La cola ordena las respuestas, pero no conserva la
  intención de un movimiento calculado sobre una lista que todavía va a cambiar: por eso, mientras
  hay una escritura de etapas pendiente, ninguna acción calcula una posición (DD-F14, INV-F11).
  Tampoco sobre una lista que una lectura fallida dejó sin confirmar (DD-F15): la cola ordena las
  escrituras, pero si la relectura de una falla, la siguiente que depende del orden no sale.
  "Editar" y "Eliminar" usan el id de la etapa y pueden esperar en la cola. Las de categorías y del
  catálogo no necesitan cola: cada una termina con una invalidación, y la última lectura gana. Si esa
  lectura falla en S-14 o en S-15, la pantalla no decide nada con la lista vieja (DD-F16, DD-F17): en
  S-14 el nombre repetido lo decide el servidor; en las dos, el foco espera una lista confirmada; y
  S-17 no se siembra con esa lista.
- **Doble toque**: botones deshabilitados mientras la mutación está pendiente (BR-F12).

---

## 12. Contrato de consumo del API

### 12.1 Endpoints consumidos

| Método | Ruta (`/api/v1`) | Pantallas | Hook | Respuesta | Fase del backend |
|---|---|---|---|---|---|
| GET | `/stages` | S-13 | `useStages` | `StageList` → `Stage[]` | 4 |
| POST | `/stages` | C-03 | `useCreateStage` | `Stage` (201) | 4 |
| PATCH | `/stages/{stageId}` | C-03 | `useUpdateStage` | `Stage` | 4 |
| DELETE | `/stages/{stageId}` | S-13 | `useDeleteStage` | — (204) | 4 |
| POST | `/stages/{stageId}/move` | S-13, C-03 | `useMoveStage` | `StageList` → `Stage[]` | 4 |
| GET | `/categories?include_archived=true` | S-14 | `useCategories` | `CategoryList` → `Category[]` | 5 |
| POST | `/categories` | C-04 | `useCreateCategory` | `Category` (201) | 5 |
| PATCH | `/categories/{categoryId}` | C-04 | `useRenameCategory` | `Category` | 5 |
| POST | `/categories/{categoryId}/archive` | S-14 | `useArchiveCategory` | `Category` | 5 |
| POST | `/categories/{categoryId}/restore` | S-14 | `useRestoreCategory` | `Category` | 5 |
| GET | `/catalog-items?include_archived=true` | S-15 | `useCatalogItems` | `CatalogItemList` → `CatalogItem[]` | 6 |
| POST | `/catalog-items` | S-16 | `useCreateCatalogItem` | `CatalogItem` (201) | 6 |
| GET | `/catalog-items/{catalogItemId}` | S-17 | `useCatalogItem` | `CatalogItem` | 6 |
| PATCH | `/catalog-items/{catalogItemId}` | S-17 | `useUpdateCatalogItem` | `CatalogItem` | 6 |
| POST | `/catalog-items/{catalogItemId}/archive` | S-17 | `useArchiveCatalogItem` | `CatalogItem` | 6 |
| POST | `/catalog-items/{catalogItemId}/restore` | S-15, S-17 | `useRestoreCatalogItem` | `CatalogItem` | 6 |
| GET | `/settings/labels` | Shell (todas), S-18 | `useLabels`, `useTerminology` | `Labels` | 7 |
| PUT | `/settings/labels` | S-18 | `useReplaceLabels` | `Labels` | 7 |
| GET | `/settings/quote-defaults` | S-19 | `useQuoteDefaults` | `QuoteDefaults` | 7 |
| PUT | `/settings/quote-defaults` | S-19 | `useReplaceQuoteDefaults` | `QuoteDefaults` | 7 |

"Fase del backend": una ruta solo se consume en `main` después de mergeada esa fase (tabla de
coordinación de `tasks.md`). Los tests con MSW no la necesitan.

**¿El API manda algo que el cliente no debería ver?** Revisado: la configuración no trae importes de
movimientos, saldos ni datos personales. El Operador ve los nombres de las categorías de egreso
("Retiros de socios"), sin importes: aceptado por el plan (DD-11). Sin hallazgos de filtración.

### 12.2 Tipos derivados

```ts
// src/api/types.ts — se agrega (alias de los tipos generados; nunca escritos a mano)
import type { components as C002 } from './generated/002';
type S2 = C002['schemas'];

export type Money = Schemas['Money'];                 // de generated/001 (v0.6.0)
export type Stage = S2['Stage'];
export type StageType = S2['StageType'];              // 'open' | 'won' | 'lost'
export type StageColor = S2['StageColor'];            // 8 tokens
export type StageCreate = S2['StageCreate'];
export type StageUpdate = S2['StageUpdate'];
export type Category = S2['Category'];
export type CategoryType = S2['CategoryType'];        // 'income' | 'expense'
export type CategoryCreate = S2['CategoryCreate'];
export type CatalogItem = S2['CatalogItem'];
export type CatalogUnit = S2['CatalogUnit'];
export type CatalogItemCreate = S2['CatalogItemCreate'];
export type CatalogItemUpdate = S2['CatalogItemUpdate'];
export type GrammaticalGender = S2['GrammaticalGender'];
export type EntityLabel = S2['EntityLabel'];
export type Labels = S2['Labels'];
export type QuoteDefaults = S2['QuoteDefaults'];
```

Formas (el valor es el tipo):

```json
{ "id": "string (uuid)", "name": "string (1..60)", "type": "open | won | lost",
  "color": "gray | blue | teal | green | yellow | orange | red | purple", "position": "integer (1..n)" }

{ "id": "string (uuid)", "name": "string (1..120)", "description": "string (..1000) | null",
  "unit": "unit | square_meter | linear_meter | hour | other", "unit_label": "string (..20) | null",
  "reference_price": { "amount_cents": "integer (0..2^53-1)", "currency": "ARS | USD" },
  "archived": "boolean", "created_at": "ISO-8601 string", "updated_at": "ISO-8601 string" }

{ "project": { "singular": "string (1..40)", "plural": "string (1..40)", "gender": "masculine | feminine" },
  "customer": "EntityLabel", "quote": "EntityLabel" }
```

Los enumerados que la UI traduce a texto (`StageType`, `StageColor`, `CategoryType`, `CatalogUnit`,
`GrammaticalGender`) se mapean con `Record<Enum, …>`: un valor nuevo en el contrato **no compila**
hasta tener su texto (como `ErrorCode`, INV-F05 de 001). `SystemCategoryKey` **no** se mapea
(INV-F7).

### 12.3 Paso de *bundle* multi-spec (aplica §11.4 de 001 por primera vez)

1. `web/redocly.yaml` suma la entrada `'002'` (`root: ../specs/002-configuracion/contracts/openapi.yaml`,
   salida `./src/api/generated/002.ts`).
2. `src/api/schema.ts`: `export type paths = Paths001 & Paths002`.
3. `schema.test-d.ts` afirma que las rutas de 001 y 002 son disjuntas (`AssertDisjoint`) y que
   `components['schemas']['Money']` de 001 es el que usan `CatalogItem` y sus requests.
4. Requisito de orden (sección Backend de `tasks.md`, Fase 2): el contrato de 002 referencia `Money`
   de 001, que existe desde v0.6.0 (T-002-B202), y no se agrega a `web/redocly.yaml` hasta que el
   checkpoint de la Fase 2 del backend haya demostrado cero `$ref` sin resolver en el contrato de 002
   (T-002-B203). La generación de `002.ts` es de la fase F1 de 002, que se mergea después de ese
   checkpoint.

### 12.4 Cambio del contrato de 001 a v0.6.0 (T-002-B202)

| Cambio | Efecto en el frontend | Dónde |
|---|---|---|
| `name_taken` en `ErrorCode` | `errorMessages: Record<ErrorCode, …>` deja de compilar al regenerar `generated/001.ts` (a propósito, INV-F05 de 001) | **T-002-F001**, en la rama única de T-002-B201, T-002-B202 y T-002-F001 |
| `Money` en `components.schemas` | Tipo nuevo en `generated/001.ts`; ningún cambio de código hasta F4 | T-002-F001 regenera; T-002-F102 lo usa |
| Versión `0.6.0` | `npm run lint` compara los generados con el contrato (`scripts/check-generated.mjs`): sin regenerar, falla | T-002-F001 |

**Texto de `name_taken` (T-002-F001)**, por defecto y para cualquier contexto sin variante:
título "Ese nombre ya está en uso.", descripción "Elegí otro nombre.", `retryable: false`. Las
variantes por contexto entran con su pantalla (§13.1).

---

## 13. Errores

### 13.1 Contextos nuevos de `messageForError` y textos

`ErrorContext` suma: `'stage'` (escrituras de etapas y lectura de la lista), `'category'` (lista,
crear, renombrar y archivar), `'categoryRestore'`, `'catalogItem'` (lista, ítem, crear, editar,
archivar, restaurar) y `'configuration'` (nombres y condiciones). El resto del mapa de §12.2 de 001
no cambia.

| `code` | Contexto | Título / descripción | Comportamiento |
|---|---|---|---|
| `name_taken` | por defecto (T-002-F001) | "Ese nombre ya está en uso." / "Elegí otro nombre." | Error general |
| `name_taken` | `stage` | "Ya hay una etapa con ese nombre." / "Elegí otro nombre." | En C-03: error en el campo "Nombre" (`setError`, tipo `server`) y foco ahí; se invalida la lista. En "Editar etapa" con la lista no confirmada es la única forma de detectar el repetido, porque el cliente no lo chequea (BR-F15, punto 3) |
| `name_taken` | `category` | "Ya hay otra categoría activa del mismo tipo con ese nombre." / "Elegí otro nombre." | En C-04: error en el campo "Nombre" y foco ahí; se invalida la lista. Con la lista de categorías no confirmada es la única forma de detectar el repetido, porque el cliente no lo chequea (BR-F16) |
| `name_taken` | `categoryRestore` | "No pudimos restaurarla: ya hay otra categoría activa del mismo tipo con ese nombre." / "Renombrá una de las dos y probá de nuevo." | Toast de error; la categoría sigue en Archivadas; se invalida la lista |
| `invalid_state` | `stage` | "No pudimos hacer ese cambio en las etapas." / "La primera etapa tiene que ser abierta y tiene que quedar al menos una de cierre ganado. Puede que otra persona las haya cambiado: actualizamos la lista." | Diálogo cerrado (si era eliminar o mover) o error general en C-03; `invalidateQueries(stages)`. Con BR-F3 solo aparece con una lista vieja o al editar con la lista no confirmada (BR-F15, punto 3); en ese caso, el error general de C-03 conserva lo elegido. Desde 004 (P-2, StageUsage) el 409 también aparece al eliminar o cambiar el tipo de una etapa en uso; la descripción vigente es la de 004/ui.md §13.1 “409 etapa en uso” |
| `invalid_state` | `category` | "Las categorías del sistema no se pueden archivar." | Toast; se invalida la lista. Con BR-F6 no debería ocurrir |
| `invalid_state` | `users`, `userAction` y por defecto | Sin cambios (texto de 001) | |
| `not_found` | `stage` | "Esa etapa ya no existe. Actualizamos la lista." | Diálogo cerrado, toast, `invalidateQueries(stages)` |
| `not_found` | `category`, `categoryRestore` | "Esa categoría ya no está. Actualizamos la lista." | Ídem con categorías |
| `not_found` | `catalogItem` | "Ese ítem ya no está en el catálogo." | S-17: estado "No encontrado" (§14.5); en acciones de lista, toast + invalidación |
| `validation_failed` | todos | "Revisá los datos marcados." | `applyServerFieldErrors` con el *scope* del formulario (§13.3); campos desconocidos (p. ej. `position`) → error general "No pudimos guardar el cambio." / "Actualizamos la lista: probá de nuevo." + invalidación |
| `forbidden` | todos | Texto de 001 | Manejador global (refresca la sesión); la pantalla pasa a solo lectura si el permiso se perdió (INV-F8). En S-16/S-17, el guard pasa a "Sin permiso" (001) |
| `malformed_request` | todos | Texto de 001, con `requestId` | Bug del cliente (p. ej. un `null` en `name` o un `PATCH` vacío: INV-F9 lo evita) |
| `service_unavailable`, `internal`, red | todos | Textos de 001 | Formularios y diálogos conservan lo cargado y ofrecen reenviar; acciones de fila: toast con el mensaje; listas: `ErrorState` con "Reintentar" |

Errores de carga de lista: título propio de la pantalla + descripción de `messageForError`:
"No pudimos cargar las etapas." / "…las categorías." / "…el catálogo." / "…los nombres
personalizados." / "…las condiciones de {los presupuestos}." con "Reintentar".

**Escritura no enviada por la lista no confirmada** (DD-F15; no es un código del API, lo genera el
cliente). Si crear, mover o eliminar salen de la cola con la lista no confirmada, la mutación falla
sin request con `StageListUnconfirmedError` (§16.4). No pasa por `messageForError` ni por el
manejador global:

| Acción | Qué ve el usuario | Foco |
|---|---|---|
| Eliminar | `ConfirmDialog` cerrado; toast "No eliminamos «{nombre}»: la lista de etapas no está al día. Actualizala con «Reintentar» y probá de nuevo."; el aviso N | Al `[⋮]` de la fila (la etapa sigue ahí) |
| Subir, Bajar, Mover a | Toast "No movimos «{nombre}»: la lista de etapas no está al día. Actualizala con «Reintentar» y probá de nuevo."; V se vacía | Al `[⋮]` de la fila |
| Nueva etapa | Ningún error más: el diálogo ya muestra el aviso de la lista no confirmada (C-03, §14.2) y conserva lo escrito. `StageFormDialog` no convierte este error en un `FormAlert` genérico | Se queda en el diálogo |

En la práctica solo el `DELETE` llega a este caso: es la única escritura que depende del orden y puede
esperar en la cola (BR-F14). En crear y mover es una defensa para una lectura que falla entre la
acción y el envío.

### 13.2 `invalid_state` en etapas: por qué un solo texto

El contrato usa `invalid_state` con un solo significado por endpoint (plan DD-12, §8.3) y no dice
cuál de las dos reglas se rompió. La UI ya explica la regla exacta **antes** de enviar (BR-F3, con
`pipelineViolation`), así que el `409` solo llega con una lista vieja (otra pestaña u otro
Administrador) o al editar una etapa con la lista no confirmada, donde la UI no evalúa las reglas
(BR-F15, punto 3). En ese caso, el texto nombra las dos reglas y la lista se refresca: con la lista
nueva, el próximo intento ya muestra la explicación exacta de C-05. No hace falta otro código.

### 13.3 Errores de campo con *scope* (cambio de firma compatible)

En 001 `fieldErrorMessage(field, code)` toma los máximos por nombre de campo (`name` = 120). En 002
el mismo nombre de campo tiene otros máximos (etapa y categoría 60; ítem 120) y los campos tienen
rutas con punto (`project.singular`, `reference_price.amount_cents`). Se agrega un parámetro
opcional, sin tocar las llamadas de 001:

```ts
export type FieldScope = 'stage' | 'category' | 'catalogItem' | 'labels' | 'quoteDefaults';
export function fieldErrorMessage(field: string, code: FieldErrorCode, scope?: FieldScope): string;
export function applyServerFieldErrors<T extends FieldValues>(
  setError: UseFormSetError<T>, fieldErrors: FieldError[], knownFields: ReadonlyArray<Path<T>>, scope?: FieldScope,
): FieldError[];
```

| Scope | Campo | `required` | `too_long` | `invalid_value` |
|---|---|---|---|---|
| `stage`, `category` | `name` | "Escribí un nombre." | "Es demasiado largo (máximo 60 caracteres)." | "Revisá este dato." (caracteres no permitidos) |
| `stage` | `type` / `color` | — | — | "Elegí un tipo." / "Elegí un color." |
| `catalogItem` | `name` | "Escribí un nombre." | "…(máximo 120 caracteres)." | "Revisá este dato." |
| `catalogItem` | `description` | — | "…(máximo 1.000 caracteres)." | "Revisá este dato." |
| `catalogItem` | `unit_label` | "Escribí el nombre de la unidad, por ejemplo «jornada»." | "…(máximo 20 caracteres)." | "Revisá este dato." |
| `catalogItem` | `reference_price.amount_cents` | — | — | "El importe es demasiado grande." |
| `catalogItem` | `reference_price.currency` | "Elegí la moneda." | — | "Elegí la moneda." |
| `labels` | `{entidad}.singular`, `{entidad}.plural` | "Escribí el nombre." | "…(máximo 40 caracteres)." | "Revisá este dato." |
| `labels` | `{entidad}.gender` | — | — | "Elegí el género." |
| `quoteDefaults` | `validity_days` | "Escribí la cantidad de días." | — | "Tiene que ser un número de días entre 1 y 365." |
| `quoteDefaults` | `terms` | — | "Es demasiado largo (máximo 2.000 caracteres)." | "Revisá este dato." |

Los nombres de los campos de los formularios son las rutas del contrato (React Hook Form admite rutas
con punto), así los `FieldError.field` se aplican directo; el contrato de 002 documenta esas rutas
(H-2, resuelto). El cliente valida lo mismo antes de enviar, así que estos `422` solo aparecen si cliente y
servidor se desalinean.

---

## 14. Pantallas

Convenciones de 001 (§13 de 001): un `<h1>` por pantalla con foco al llegar, `document.title` =
"{h1} · {Empresa}", validación al enviar y después al cambiar, errores de campo con
`aria-describedby`, error general en `FormAlert` arriba del botón. Leyenda de los wireframes: `[___]`
campo, `( )`/`(•)` opción, `[ Botón ]`, `[⋮]` menú de acciones, `●` muestra de color, letras = zonas.
Los ejemplos usan una empresa que renombró Proyecto a "Obra" (femenino).

### 14.1 S-08 Ajustes (cambia)

```text
┌──────────────────────────────────┐
│ Ajustes                          │
│ ┌──────────────────────────────┐ │
│ │ Ana Pérez                    │ │
│ │ ana@… · Administrador        │ │
│ └──────────────────────────────┘ │
│ E  Tu empresa      (solo Admin.) │
│ [> Datos de la empresa         ] │
│ [> Usuarios                    ] │
│ C  Configuración   (todos)       │
│    Podés consultarla; solo un    │  ← solo Operador
│    administrador la cambia.      │
│ [> Etapas de las obras         ] │
│ [> Categorías de ingresos y    ] │
│ [  egresos                     ] │
│ [> Catálogo                    ] │
│ [> Nombres personalizados      ] │
│ [> Condiciones de las          ] │
│ [  cotizaciones                ] │
│ ──────────────────────────────── │
│ [  Cerrar sesión               ] │
└──────────────────────────────────┘
```

- C: `<section>` con `<h2>` "Configuración" y una lista de enlaces (`SettingsLinkList`), visible
  para todos los roles. Cada fase de 002 suma su enlace cuando su pantalla existe.
- E y C usan el mismo `SettingsLinkList`: cada enlace mide ≥ 44 px de alto y los enlaces vecinos
  quedan separados ≥ 8 px (P-F3, aprobada). Hoy E los dibuja pegados: esto corrige el hallazgo 5 de
  T-F705 de 001 (T-002-F103).

### 14.2 S-13 Etapas (`/settings/stages`) · Historia 1, FR-001

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Etapas de las obras              │
│ El orden en que avanzan las      │
│ obras. Las nuevas empiezan en la │
│ etapa inicial.                   │
│ R [i Solo un administrador puede │  ← solo Operador
│     cambiar las etapas.        ] │
│ A [ + Agregar etapa ]            │  ← solo Administrador
│ N [! No pudimos actualizar las   │  ← solo con la lista no
│     etapas.                      │    confirmada (BR-F15)
│     Puede que la lista no esté   │
│     al día. Hasta que se         │
│     actualice, no podés agregar, │
│     mover ni eliminar etapas.    │
│     [ Reintentar ]             ] │
│ L 1. ┌───────────────────────────┐│
│      │ ● Presupuesto         [⋮] ││
│      │ Abierta · Etapa inicial   ││
│      └───────────────────────────┘│
│   2. ┌───────────────────────────┐│
│      │ ● Aprobado            [⋮] ││
│      │ Abierta                   ││
│      └───────────────────────────┘│
│   4. ┌───────────────────────────┐│
│      │ ● Finalizado          [⋮] ││
│      │ Cierre ganado             ││
│      └───────────────────────────┘│
│   5. ┌───────────────────────────┐│
│      │ ● Perdido             [⋮] ││
│      │ Cierre perdido · Moviendo…││  ← fila con operación pendiente
│      └───────────────────────────┘│
│ V (región viva: "Moviendo        │
│    «Perdido»…" mientras espera)  │
└──────────────────────────────────┘
```

- L: `<ol>` (la posición es la del orden de la lista; el número también se ve). La muestra de color
  es decorativa (`aria-hidden`); el tipo va en texto (BR-F2). Nombres largos saltan de línea
  (`overflow-wrap: anywhere`), sin truncar.
- `[⋮]`: `DropdownMenu` con nombre accesible "Acciones para {nombre}". Ítems: "Editar", "Subir",
  "Bajar", "Mover a otra posición…", "Eliminar" (BR-F4). Los ítems tienen solo su texto (ningún
  motivo adentro) y el menú cabe en el viewport (NFR-F4). Los disparadores `[⋮]` nunca se
  deshabilitan (así el foco nunca se pierde); mientras hay una escritura de etapas pendiente, adentro
  del menú "Subir", "Bajar" y "Mover a otra posición…" aparecen deshabilitados (BR-F14). Con la
  lista no confirmada, esos tres y "Eliminar" (BR-F15). "Editar" no se deshabilita por ninguna de
  las dos reglas.
- V: `LiveRegion` montada vacía con la pantalla (INV-F19 de 001). Al empezar un movimiento dice
  "Moviendo «{nombre}»…"; al terminar, "«{nombre}» quedó en la posición {n} de {total}." (sale de la
  respuesta del servidor). Ese primer anuncio es el motivo de que los movimientos estén
  deshabilitados mientras tanto.
- N: aviso de la lista no confirmada (BR-F15, DD-F15). `FormAlert` `variant="error"` (con
  `role="alert"`, como el error general de 001) y su `action`: título "No pudimos actualizar las
  etapas."; descripción "Puede que la lista no esté al día. Hasta que se actualice, no podés agregar,
  mover ni eliminar etapas." (Administrador) o "Puede que la lista no esté al día." (Operador, debajo
  de R); "Código: {requestId}" si la lectura fallida lo trae; botón "Reintentar" (`query.refetch()`;
  "Reintentando…" y deshabilitado mientras `query.isFetching`, como `ErrorState`). No es `ErrorState`
  (ese reemplaza a la lista y acá la lista sigue a la vista) ni `ReadOnlyNotice` (informativo, sin
  anuncio).
  - **Cuándo se ve**: `useStageListUnconfirmed() && !useStageWritePending() && (query.isError ||
    query.fetchStatus !== 'fetching')`. No aparece durante la relectura que espera una escritura
    (rige BR-F14), ni mientras corre la primera lectura de una lista invalidada que todavía no falló
    (al volver a la pantalla); sí durante un reintento después de un error (`isError` sigue en
    `true`) y sin red (`fetchStatus: 'paused'`).
  - **Foco**: si al aparecer N el foco está en `<body>` (p. ej. se cerró la confirmación de eliminar y
    la etapa sigue en la lista vieja), va a "Reintentar"; si está en otro control, no se mueve. Si N
    desaparece con el foco en "Reintentar", va al destino que esperaba una eliminación (INV-F6) y, si
    no hay ninguno, a "+ Agregar etapa" (o al `<h1>`).
  - **Al recuperarse**: N desaparece, V dice "Actualizamos las etapas." y los ítems vuelven. Un
    reintento que vuelve a fallar no se anuncia de nuevo (como `ErrorState` de 001).

| Acción | Antes de enviar | Request | Éxito | Foco |
|---|---|---|---|---|
| Agregar etapa | Diálogo C-03 "Nueva etapa". El envío espera a que no haya una escritura de etapas pendiente (BR-F14) y a que la lista esté confirmada (BR-F15) | `POST /stages` (con `position` si no es "Al final"), calculada con la lista confirmada | Toast "Agregaste la etapa «{nombre}»."; lista releída | Vuelve a "+ Agregar etapa" (INV-F10 de 001) |
| Editar | Diálogo C-03 "Editar etapa" con nombre, tipo y color actuales. Con la lista no confirmada, sin el chequeo local de nombre repetido ni las reglas del pipeline sobre el tipo (BR-F15, punto 3) | `PATCH` con lo que cambió; si nada cambió, cierra sin request (INV-F9) | Toast "Guardamos la etapa «{nombre}».". Con la lista no confirmada, la respuesta no se escribe sobre ella: la lista se relee (INV-F12) y la fila muestra el cambio cuando esa lectura termina bien | Vuelve al `[⋮]` de la fila |
| Subir / Bajar | Solo sin escrituras de etapas pendientes (BR-F14, DD-F14) y con la lista confirmada (BR-F15, DD-F15). `pipelineViolation(afterMove(…))`; si rompe → C-05 | `POST /stages/{id}/move` con `position ± 1`, calculada con la lista confirmada | Lista con la respuesta; "Moviendo…" en la fila y "Moviendo «{nombre}»…" en V mientras espera; resultado en V | Al `[⋮]` de la misma etapa en su lugar nuevo, si el foco seguía ahí o se perdió con el reordenamiento (INV-F6) |
| Mover a otra posición… | Solo sin escrituras de etapas pendientes (BR-F14) y con la lista confirmada (BR-F15). Diálogo C-03 "Mover «{nombre}»" con un selector de posición | Ídem con la posición elegida; la posición actual no manda nada | Ídem | Ídem |
| Eliminar | Solo con la lista confirmada (BR-F15). `pipelineViolation(afterDelete(…))`; si rompe → C-05; si no → `ConfirmDialog` | `DELETE /stages/{id}` (por id: si hay otra escritura pendiente, espera en la cola). Si al salir de la cola la lista no está confirmada, no sale (§13.1) | Toast "Eliminaste la etapa «{nombre}»."; lista releída. Si la relectura falla: N, y la etapa sigue a la vista hasta que una lectura termine bien | INV-F6: `[⋮]` de la fila siguiente, si no la anterior, si no "+ Agregar etapa", según el orden confirmado al salir de la cola. Si la relectura falla, el foco espera en "Reintentar" de N |

**Dos movimientos seguidos** (DD-F14). Con A, B y C abiertas y D de cierre ganado: "Subir" en D
manda la posición 3 y la fila de D dice "Moviendo…". Si antes de la respuesta se abre el menú de C,
"Subir", "Bajar" y "Mover a otra posición…" están deshabilitados y V ya dijo "Moviendo «D»…". Con la
respuesta, la lista queda A, B, D, C, V dice "«D» quedó en la posición 3 de 4." y los movimientos
vuelven a estar disponibles. Ahora "Subir" en C manda la posición 3 (calculada con la lista
confirmada) y el orden final es A, B, C, D. Sin esta regla, el segundo pedido salía con la posición 2,
calculada sobre la lista vieja, y C terminaba dos lugares más arriba de lo que pidió el usuario.

**Lista no confirmada** (DD-F15, BR-F15; revisión 2 de Codex del PR #79). Con el fixture Genérico
(Presupuesto, Aprobado, En curso, Finalizado, Perdido): agregar "Nueva" antes de «En curso» manda
`position: 3` y el servidor responde `201`, pero el `GET` que sigue falla. Toast "Agregaste la etapa
«Nueva»."; la lista que se ve sigue siendo la de antes (sin "Nueva") y aparece N. En los menús,
"Subir", "Bajar", "Mover a otra posición…" y "Eliminar" están deshabilitados; "Editar" no. Sin esta
regla, "Eliminar" en Aprobado mandaba el foco a «En curso» (la lista real es Presupuesto, Aprobado,
Nueva, En curso…, así que la siguiente es «Nueva»), y "Subir" en En curso mandaba `position: 2`
calculada sobre la lista vieja: En curso, que en la lista real está en el 4.º lugar, quedaba arriba
de Nueva y de Aprobado. Con "Reintentar" y una lectura que termina bien, la lista muestra "Nueva", N
desaparece, V dice "Actualizamos las etapas." y todo vuelve; recién entonces "Eliminar" en Aprobado
manda el foco a «Nueva».

**Al volver a la pantalla.** Si una escritura terminó con la pantalla desmontada, su invalidación no
leyó (query inactiva). Al volver, si la caché sigue (`gcTime`), se ve la lista de antes y sale la
lectura al montar (la lista invalidada está *stale*). Mientras esa lectura corre, los mismos ítems
están deshabilitados, sin N (dura una respuesta); si falla, aparece N.

**C-03 Nueva etapa / Editar etapa** (`FormDialog`, §16.1):

```text
┌──────────────────────────────────┐
│ Nueva etapa                  [×] │
│ Nombre                           │
│ [____________________________]   │
│ Tipo                             │
│ (•) Abierta                      │
│     Las obras siguen en curso.   │
│ ( ) Cierre ganado                │
│     Las obras en esta etapa se   │
│     consideran cerradas: se      │
│     hicieron.                    │
│ ( ) Cierre perdido               │
│     Se consideran cerradas: no   │
│     se hicieron.                 │
│ Color                            │
│ (•) ● Azul    ( ) ● Verde azulado│
│ ( ) ● Verde   ( ) ● Amarillo     │
│ ( ) ● Naranja ( ) ● Rojo         │
│ ( ) ● Violeta ( ) ● Gris         │
│ Ubicación          (solo al crear)│
│ [ Antes de «Finalizado»       v] │
│ E [! error general ]             │
│ [ Agregar etapa ] [ Cancelar ]   │
└──────────────────────────────────┘
```

- Nombre: obligatorio, ≤ 60 *code points*, sin espacios en los extremos; repetido (sin distinguir
  mayúsculas) con otra etapa **de la lista en caché** → "Ya hay una etapa con ese nombre." antes de
  enviar, solo con la lista confirmada (el servidor igual decide: `name_taken`). Con la lista no
  confirmada, "Guardar etapa" manda el `PATCH` sin ese chequeo (BR-F15, punto 3). En "Agregar etapa"
  esto no cambia nada: su envío ya espera la lista confirmada (BR-F15, punto 2) y el chequeo corre al
  enviar, con la lista de ese momento.
- Tipo: `RadioGroup` con descripción por opción (texto con terminología). Si el tipo elegido rompe
  el pipeline (`afterTypeChange` o `afterCreate`), error en el grupo al enviar: "La primera etapa
  tiene que ser abierta: es donde empiezan las obras nuevas." o "Tiene que quedar al menos una etapa
  de cierre ganado." (BR-F3). Solo con la lista confirmada: con la lista no confirmada, "Guardar etapa"
  manda el `PATCH` sin evaluarlo, y un `409 invalid_state` se muestra como error general con el texto
  de §13.1 y §13.2, conservando lo elegido (BR-F15, punto 3). En "Agregar etapa" no cambia nada, por
  lo mismo que en el nombre.
- Color: `RadioGroup` de 8 opciones, cada una con muestra y **nombre** ("Azul"). Al crear, el
  primero de la paleta que no usa ninguna etapa (`suggestStageColor`); si se usan todos, "Gris".
- Ubicación (solo al crear): `Select` con "Al final" y "Antes de «{nombre}»" por cada etapa. Por
  defecto, "Antes de «{primera etapa de cierre}»" si hay alguna; si no, "Al final".
- Botones: "Agregar etapa" / "Guardar etapa" (progreso "Agregando…" / "Guardando…") y "Cancelar".
  Foco inicial en "Nombre". Esc o "Cancelar" cierran sin request.
- Con una escritura de etapas pendiente (de otra fila), "Agregar etapa" queda deshabilitado y
  descrito (`aria-describedby`) por la línea "Esperá a que termine el cambio de orden." arriba del
  botón; lo escrito se conserva y el botón vuelve solo cuando la escritura termina (BR-F14). "Guardar
  etapa" (editar) no espera: no calcula posiciones.
- Con la lista no confirmada (BR-F15), "Agregar etapa" queda deshabilitado y descrito
  (`submitBlockedReason`) por "Primero tiene que actualizarse la lista de etapas." o, mientras corre
  una lectura que todavía no falló, "Esperá a que se actualice la lista de etapas.". Si la lectura
  falló, arriba de esa línea va un `FormAlert` `error` (`role="alert"`: N y V quedan fuera del diálogo
  modal) "No pudimos actualizar las etapas." / "Para agregarla en el lugar correcto, primero tiene que
  actualizarse la lista. Lo que escribiste se conserva." con "Reintentar" ("Reintentando…"). Con una
  lectura que termina bien, el aviso se va, el botón se habilita y, si el foco estaba en
  "Reintentar", pasa a "Agregar etapa". Si además hay una escritura pendiente, se muestra la línea de
  BR-F14 (la primera que se resuelve). "Guardar etapa" (editar) no se bloquea por esto.

**C-03 Mover a otra posición**: título "Mover «{nombre}»"; un `Select` "Posición" con "1 (al
principio)", "2 (después de «A»)", …, "{n} (al final)", con la actual marcada "(lugar actual)" y
seleccionada. Si la elegida rompe el pipeline, error en el campo con el texto de la regla. Botones
"Mover" / "Moviendo…" y "Cancelar". Con la lista no confirmada (si se perdió con el diálogo abierto,
p. ej. falla un refetch al enfocar), "Mover" queda bloqueado como "Agregar etapa": la misma línea y el
mismo aviso con "Reintentar", con la descripción "Para moverla, primero tiene que actualizarse la
lista.".

**C-05 Explicación de acción bloqueada** (`BlockedActionDialog`): un `AlertDialog` con un solo botón
"Entendido" (foco inicial), que al cerrarse devuelve el foco al `[⋮]` de la fila.

| Acción | Regla rota | Título | Descripción |
|---|---|---|---|
| Eliminar | `no_won` | "No se puede eliminar «{nombre}»" | "Tiene que quedar al menos una etapa de cierre ganado. Antes, marcá otra etapa como «Cierre ganado»." |
| Eliminar | `first_not_open` | "No se puede eliminar «{nombre}»" | "Después de eliminarla, la primera etapa sería «{siguiente}», que es de cierre. La primera tiene que ser abierta: antes, mové una etapa abierta al principio." |
| Subir, Bajar, Mover | `first_not_open` | "No se puede mover «{nombre}» ahí" | "La primera etapa tiene que ser abierta: es donde empiezan {las obras} nuevas." |

(Mover nunca rompe `no_won`. En el diálogo "Mover a", la regla rota se muestra como error del campo,
no con C-05.)

**Eliminar** (`ConfirmDialog`): título "¿Eliminar la etapa «{nombre}»?"; descripción "Sale de la
lista y no se puede recuperar. Si después la necesitás, creá una nueva."; botones "Cancelar" (foco
inicial) y "Eliminar" (destructivo, "Eliminando…").

| Estado | Qué ve el usuario |
|---|---|
| Carga | `<section aria-busy="true">` con nombre accesible "Cargando las etapas" y 4 tarjetas *skeleton* |
| Vacío | No debería ocurrir (el backend garantiza al menos una etapa ganada, INV-2 del plan). Si llega `items: []`: `EmptyState` "Todavía no hay etapas." y, para el Administrador, "+ Agregar etapa" |
| Error de carga | `ErrorState` "No pudimos cargar las etapas." + descripción de `messageForError(error, 'stage')` + "Reintentar" |
| Refetch | La lista sigue visible (dato *stale*), sin indicador. Si esa lectura falla, pasa a "Lista no confirmada" |
| Éxito (Administrador) | Como el wireframe, con "+ Agregar etapa" y `[⋮]` |
| Éxito (Operador) | Sin "+ Agregar etapa" ni `[⋮]`; con el aviso R |
| Operación pendiente | "Moviendo…", "Guardando…" o "Eliminando…" en la fila; sus acciones deshabilitadas. En **todas** las filas, "Subir", "Bajar" y "Mover a otra posición…" deshabilitados hasta la respuesta (BR-F14); "Editar" y "Eliminar" de las demás filas siguen usables y esperan en la cola (INV-F3), salvo "Eliminar" con la lista no confirmada. V dice qué se espera |
| Lista no confirmada (BR-F15) | La lista que había, con el aviso N y "Reintentar" (Administrador y Operador). Administrador: "Subir", "Bajar", "Mover a otra posición…" y "Eliminar" deshabilitados en todas las filas; "Editar" disponible, sin los chequeos locales de nombre repetido ni de reglas del pipeline (BR-F15, punto 3); "+ Agregar etapa" abre el diálogo con el envío bloqueado y su propio "Reintentar". Mientras corre la primera lectura de una lista invalidada (al volver a la pantalla), los mismos ítems deshabilitados, sin N. Con una lectura que termina bien, todo vuelve y V dice "Actualizamos las etapas." |
| Error de acción | §13.1 (`invalid_state`, `not_found`, `name_taken`, red, `5xx`); en un diálogo, `FormAlert` y lo cargado se conserva; en una acción de fila, toast; una escritura que no salió por la lista no confirmada, §13.1. Los movimientos vuelven a estar disponibles, salvo que falle la relectura que sigue al error ("Lista no confirmada") |
| Sin permiso | N/A (ruta de lectura, INV-F8). Un `403` en una escritura: toast de 001 y la pantalla pasa a solo lectura |
| Sesión vencida | §12.4 de 001 |

### 14.3 S-14 Categorías (`/settings/categories`) · Historia 3, FR-003, FR-004

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Categorías de ingresos y egresos │
│ Clasifican el dinero que entra y │
│ sale. Las «Del sistema» las usan │
│ los cobros y pagos que registra  │
│ la app: se pueden renombrar, no  │
│ archivar.                        │
│ I  Ingresos       [ + Agregar ]  │
│ ┌──────────────────────────────┐ │
│ │ Cobros de clientes       [⋮] │ │
│ │ Del sistema                  │ │
│ └──────────────────────────────┘ │
│ ┌──────────────────────────────┐ │
│ │ Otros ingresos           [⋮] │ │
│ └──────────────────────────────┘ │
│ G  Egresos        [ + Agregar ]  │
│ ┌──────────────────────────────┐ │
│ │ Pagos a proveedores      [⋮] │ │
│ │ Del sistema                  │ │
│ └──────────────────────────────┘ │
│ ┌──────────────────────────────┐ │
│ │ Materiales               [⋮] │ │
│ └──────────────────────────────┘ │
│ X [ Ver archivadas (2)       ▾ ] │
│ ┌──────────────────────────────┐ │
│ │ Alquiler                 [⋮] │ │
│ │ Egreso · Archivada           │ │
│ └──────────────────────────────┘ │
└──────────────────────────────────┘
```

- I y G: `<section>` con `<h2>` y `<ul>`, en el orden del servidor (sistema primero, después por
  nombre). "+ Agregar" tiene nombre accesible "Agregar categoría de ingreso" / "…de egreso" (incluye
  el texto visible, WCAG 2.5.3).
- `[⋮]` de una activa propia: "Renombrar", "Archivar". De una del sistema: solo "Renombrar"
  (BR-F6). De una archivada: "Restaurar", "Renombrar". Los `[⋮]` nunca se deshabilitan, tampoco
  mientras su fila tiene una operación pendiente (BR-F12 deshabilita los ítems del menú, no el
  disparador): al elegir un ítem, el menú devuelve el foco al `[⋮]`, y ahí espera la respuesta
  (INV-F13).
- X: `ArchivedSection`, botón con `aria-expanded` y `aria-controls`, cerrado al entrar; se oculta
  si no hay archivadas. Dentro, una `<ul>` con el tipo de cada una en texto.

**C-04 Nueva categoría / Renombrar**: `FormDialog` con un campo "Nombre" (obligatorio, ≤ 60). Al
crear, título "Nueva categoría de ingreso" (o egreso) y ayuda "El tipo no se puede cambiar
después." (BR-F7). Repetido con otra **activa del mismo tipo** en caché → "Ya hay otra categoría
activa del mismo tipo con ese nombre." antes de enviar, solo con la lista confirmada. Con la lista no
confirmada el envío sale y el repetido lo decide el servidor: `409 name_taken`, con el mismo texto en
el campo (BR-F16). El chequeo corre al enviar, con el estado que tiene la lista en ese momento.
Botones "Agregar categoría" / "Guardar nombre" y "Cancelar".

| Acción | Éxito | Foco |
|---|---|---|
| Agregar | Toast "Agregaste la categoría «{nombre}»." | Vuelve a "+ Agregar" de la sección |
| Renombrar | Toast "Cambiaste el nombre a «{nombre}»." | Vuelve al `[⋮]` de la fila (la fila puede cambiar de lugar por el orden; se refocaliza por id). Si la relectura falla, la fila no se mueve y el foco ya está en su `[⋮]`; si después una lista confirmada la cambia de lugar, se refocaliza por id (destino pendiente, ver abajo) |
| Archivar (sin confirmación, BR-F8) | Toast "Archivaste «{nombre}». La encontrás en Archivadas." | INV-F6 en la lista de su tipo, elegido cuando llega la lista nueva (INV-F13): la siguiente del orden que había al mandar la acción que siga en la sección; si no, la anterior; si no, "+ Agregar" de la sección. Si la relectura falla, el foco se queda en el `[⋮]` de la fila, que sigue a la vista |
| Restaurar | Toast "Restauraste «{nombre}»." | INV-F6 en la lista de archivadas, con la misma regla; si no queda ninguna vecina (Archivadas vacía), "+ Agregar" de la sección de su tipo. Si la relectura falla, el foco se queda en el `[⋮]` de la fila, dentro de Archivadas |

**Lista no confirmada** (DD-F16, BR-F16, INV-F13). Las escrituras de categorías esperan su
relectura (§11.3). Si esa lectura falla, se sigue viendo la lista de antes, sin aviso (decisión del
usuario: sin texto nuevo) y con todas las acciones disponibles, porque en categorías nada depende de
posiciones. Hay dos decisiones que no usan esa lista:

- *Nombre repetido* (escenario A del `frontend-developer`). Con «Alquiler», «Combustible» y
  «Materiales» en Egresos, "Archivar" en «Combustible» responde `200` y el `GET` que sigue, `503`.
  «Combustible» sigue a la vista entre las activas. "+ Agregar" de Egresos con «Combustible» manda
  el `POST` (BR-F16) y el servidor lo acepta (`201`); si de verdad estuviera repetido, el `409
  name_taken` pondría el mismo texto en el campo. Sin esta regla, el chequeo local bloqueaba sin
  request un alta válida. Lo mismo después de renombrar «Combustible» a «Gasoil» con la relectura
  fallida.
- *Foco tras archivar o restaurar* (escenario B). Con esa lista sin confirmar, "Archivar" en
  «Alquiler» → `200` → `GET` `200` (Egresos: las del sistema y «Materiales»): el foco va a
  «Materiales», la siguiente de «Alquiler» en el orden que había al mandar la acción que sigue en
  Egresos. Antes iba a «Combustible», que ya estaba archivada: su fila desaparecía con la lista
  confirmada y el foco quedaba en `<body>`. Si la que se archiva es «Materiales», la anterior que
  sigue es «Alquiler» («Combustible» se saltea).

**Destino del foco, paso a paso** (INV-F6, INV-F13):

1. Al elegir "Archivar" o "Restaurar", la pantalla guarda los ids de la sección de la fila en la
   lista que se ve: Ingresos o Egresos al archivar, Archivadas al restaurar.
2. Al mandar la acción, su destino reemplaza al pendiente anterior. Hay uno solo: el de la última
   acción. Queda armado cuando la mutación responde bien. Renombrar también registra uno, con la
   misma categoría como destino. Si la mutación falla, se borra: rige §13.1 y el foco sigue en el
   `[⋮]` de la fila. El reemplazo es al mandar y no al responder porque la mutación responde
   después de que se pinta su lista: un pendiente viejo (el de una acción cuya relectura falló) se
   resolvería con la lista de la acción nueva y le ganaría el foco. Por ejemplo, con [A, B, C, D, E],
   archivar B con la relectura fallida y después D llevaba el foco a C (el destino de B) en lugar
   de a E (revisión del implementador durante T-002-F302).
3. El pendiente se resuelve con la primera lista confirmada desde que quedó armado, después de
   pintarla (como `whenListSettled` en S-13). Si la relectura de la mutación terminó bien, es esa
   lista. Si falló, es la próxima lectura que termine bien: el refetch al enfocar la pestaña o al
   reconectar, o la relectura de otra escritura.
4. Si en ese momento el foco no está en `<body>` ni en el `[⋮]` de esa categoría, el pendiente se
   descarta sin mover nada: la persona eligió otro control.
5. Si es un renombre, o si la categoría sigue en la misma sección de la lista nueva (otra persona la
   devolvió), el foco va a su `[⋮]`, buscado por id. Si no, va al `[⋮]` de
   `focusTargetAfterRemoval(orden guardado, id, ids de esa sección en la lista nueva)`, es decir, a
   la siguiente que sigue o, si no hay, a la anterior. Si tampoco hay, va a "+ Agregar" de la
   sección del tipo de la categoría (o al `<h1>` si no hay botón).

Mientras la lista no se confirma, la fila sigue a la vista y el foco, que el menú devolvió a su
`[⋮]`, se queda ahí. Nunca queda en `<body>`.

| Estado | Qué ve el usuario |
|---|---|
| Carga | "Cargando las categorías" con *skeletons* por sección |
| Vacío por tipo | No ocurre para los tipos con categorías de sistema (siempre hay al menos una). Si una sección queda sin filas: "Todavía no hay categorías de {ingreso}." |
| Error de carga | `ErrorState` "No pudimos cargar las categorías." + "Reintentar" |
| Refetch | La lista sigue visible (dato *stale*), sin indicador. Si esa lectura falla, pasa a "Lista no confirmada" |
| Lista no confirmada (BR-F16, DD-F16) | La lista que había, **sin aviso** y con todas las acciones disponibles (Administrador y Operador ven lo mismo que con la lista confirmada). Cambian dos cosas: el nombre repetido no se chequea en el cliente (lo decide el `409`) y el foco de un archivado, un restaurado o un renombre espera una lista confirmada, en el `[⋮]` de la fila. Se sale con la próxima lectura que termine bien (refetch al enfocar o al reconectar, otra escritura) |
| Éxito (Operador) | Sin "+ Agregar" ni `[⋮]`; aviso "Solo un administrador puede cambiar las categorías."; la sección de archivadas se ve igual (lectura) |
| Error de acción | `name_taken` (en el diálogo o, al restaurar, toast), `invalid_state` (archivar una de sistema con caché vieja), `not_found`, red, `5xx` (§13.1) |
| Sin permiso / Sesión vencida | Como S-13 |

### 14.4 S-15 Catálogo (`/settings/catalog`) · Historia 4, FR-005

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Catálogo                         │
│ Productos y servicios que usás en│
│ tus cotizaciones. El precio es de│
│ referencia: cambiarlo no toca las│
│ cotizaciones ya hechas.          │
│ A [ + Nuevo ítem ]               │  ← enlace con aspecto de botón, ≥ 44 px
│ ┌──────────────────────────────┐ │
│ │ Ventana corrediza            │ │  ← el nombre es el enlace (Admin.)
│ │ Por m² · Sin precio de       │ │
│ │ referencia                   │ │
│ └──────────────────────────────┘ │
│ ┌──────────────────────────────┐ │
│ │ Portón corredizo             │ │
│ │ USD 4.500,00 por unidad      │ │
│ └──────────────────────────────┘ │
│ ┌──────────────────────────────┐ │
│ │ Soldadura                    │ │
│ │ ARS 25.000,00 por jornada    │ │
│ └──────────────────────────────┘ │
│ X [ Ver archivados (1)       ▾ ] │
└──────────────────────────────────┘
```

- `<ul>` en el orden del servidor (por nombre). Precio con `formatMoney` y unidad: "{precio} por
  {unidad}" ("por m²", "por metro lineal", "por hora", "por unidad", "por {unit_label}"); sin precio:
  "Por {unidad} · Sin precio de referencia".
- Administrador: el nombre es un enlace a S-17 (objetivo ≥ 44 px). Operador: sin enlaces; la tarjeta
  muestra además la descripción completa (salta de línea). Nombres repetidos están permitidos (P-9):
  dos tarjetas con el mismo nombre se distinguen por unidad, precio y descripción.
- X: archivados, con "Restaurar" como botón en la tarjeta (Administrador; nombre accesible
  "Restaurar {nombre}"). Mientras su restauración espera, el botón dice "Restaurando…" y queda
  `aria-disabled` con el aspecto de `disabled`, sin serlo: conserva el foco y una segunda activación
  no manda nada (BR-F12, DD-F17). Un `disabled` le quitaría el foco y lo mandaría a `<body>`.

**Foco tras "Restaurar"** (INV-F6, INV-F13, DD-F17). Es el algoritmo de §14.3 ("Destino del foco,
paso a paso"), con el mismo código (`usePendingFocus`, §16.4) y con Archivados como única sección:

1. Al tocar "Restaurar", la pantalla guarda los ids de Archivados en la lista que se ve.
2. Al mandar, su destino reemplaza al pendiente anterior. Queda armado si la mutación responde bien.
   Si falla, se borra, rige §13.1 (toast) y el foco sigue en ese "Restaurar", otra vez habilitado.
3. El pendiente se resuelve con la primera lista confirmada desde que quedó armado, después de
   pintarla.
4. Si en ese momento el foco no está en `<body>` ni en el "Restaurar" de ese ítem, se descarta.
5. Si el ítem sigue en Archivados (otra persona lo archivó de nuevo), el foco va a su "Restaurar".
   Si no, va al "Restaurar" de `focusTargetAfterRemoval(orden guardado, id, ids de Archivados en la
   lista nueva)`. Si no queda ninguna tarjeta (Archivados vacía, y "Ver archivados" desaparece), va a
   "+ Nuevo ítem" (o al `<h1>` si no está).

Mientras la lista no se confirma, la tarjeta sigue en Archivados y el foco se queda en su
"Restaurar". Nunca queda en `<body>`.

Ejemplo (el caso que motivó DD-F17). Archivados con «Andamio», «Escalera», «Pintura», «Rodillo» y
«Zócalo». "Restaurar" en «Pintura» → `200` → `GET` `503`, y «Pintura» sigue a la vista. "Restaurar"
en «Escalera» → `200` → `GET` `200`, con «Andamio», «Rodillo» y «Zócalo» en Archivados. El foco va a
"Restaurar Rodillo", la siguiente de «Escalera» que sigue en Archivados. Elegido sobre la lista vieja,
iba a "Restaurar Pintura", que desaparecía con la lista nueva y dejaba el foco en `<body>`.

Con el orden al revés, «Escalera» primero (relectura fallida) y después «Rodillo», el foco va a
"Restaurar Zócalo". El pendiente de «Escalera» se reemplazó al mandar «Rodillo» (§14.3, paso 2). Si
se reemplazara al responder, se resolvería antes con la lista de «Rodillo» y mandaría el foco a
"Restaurar Pintura".

**Lista no confirmada** (DD-F17, INV-F13, RF-12). Si la relectura que sigue a restaurar falla, se
sigue viendo la lista de antes, sin aviso (el mismo criterio que S-14, DD-F16: sin texto nuevo) y con
todas las acciones disponibles. Nada de S-15 depende de posiciones, y el nombre repetido no aplica
(P-9). Lo único que se decide con la lista es el destino del foco, que espera una lista confirmada.
Hasta una lectura buena se ve viejo:

- el ítem restaurado, que sigue en Archivados con su "Restaurar" (tocarlo de nuevo manda el `POST`,
  que responde `200` sin cambios, y repite el toast);
- "Ver archivados (n)", que no cambia.

Lo mismo pasa al volver de S-16 o S-17 si la lectura del montaje falla: falta el ítem nuevo, el
archivado sigue entre los activos o se ve el precio de antes, aunque el toast haya dicho otra cosa.

| Estado | Qué ve el usuario |
|---|---|
| Carga | "Cargando el catálogo" con 3 *skeletons* |
| Vacío (sin activos) | `EmptyState` "Todavía no hay ítems en el catálogo." / "Cargá los productos y servicios que más vendés para usarlos en tus cotizaciones." + "Nuevo ítem" (Administrador) |
| Error de carga | `ErrorState` "No pudimos cargar el catálogo." + "Reintentar" |
| Éxito (Operador) | Sin "+ Nuevo ítem", sin enlaces ni "Restaurar"; aviso "Solo un administrador puede cambiar el catálogo." |
| Restaurar en curso / error | "Restaurando…" en el botón, que queda `aria-disabled` y conserva el foco (no `disabled`, DD-F17) / toast con §13.1; el foco sigue en "Restaurar", otra vez habilitado |
| Refetch | La lista sigue visible (dato *stale*), sin indicador. Si esa lectura falla, pasa a "Lista no confirmada" |
| Lista no confirmada (DD-F17, INV-F13) | La lista que había, **sin aviso** y con todas las acciones disponibles (Administrador y Operador ven lo mismo que con la lista confirmada). Cambian dos cosas: el foco tras "Restaurar" espera una lista confirmada en ese "Restaurar", y S-17 no se siembra con esta lista (lee el ítem). Se sale con la próxima lectura que termine bien (refetch al enfocar o al reconectar, otra escritura) |

### 14.5 S-16 Nuevo ítem y S-17 Editar ítem · Historia 4.1, 4.3, P-9

```text
┌──────────────────────────────────┐
│ ← Catálogo                       │
│ Editar ítem                      │  ← "Nuevo ítem" en S-16
│ W [i Este ítem está archivado: no│  ← solo S-17 con archived = true
│     se ofrece en cotizaciones    │
│     nuevas.       [ Restaurar ]] │
│ Nombre *                         │
│ [____________________________]   │
│ Descripción                      │
│ [____________________________]   │
│ [____________________________]   │
│ Unidad                           │
│ (•) Unidad      ( ) m²           │
│ ( ) Metro lineal ( ) Hora        │
│ ( ) Otra                         │
│ Nombre de la unidad   (con Otra) │
│ [__________]                     │
│ Por ejemplo «jornada». Hasta 20  │
│ caracteres.                      │
│ P ── Precio de referencia ────── │
│    (opcional)                    │
│    Importe                       │
│    [__________]                  │
│    Moneda                        │
│    (•) Pesos (ARS) ( ) Dólares   │
│    Dejalo vacío si lo cotizás    │
│    cada vez. Usá coma para los   │
│    centavos: 4.500,50            │
│ E [! error general ]             │
│ [ Guardar ítem ]                 │
│ ──────────────────────────────── │
│ [ Archivar ítem ]   (solo S-17)  │
└──────────────────────────────────┘
```

| Campo | Propiedad del contrato (ruta del formulario) | Control | Reglas en el cliente |
|---|---|---|---|
| Nombre | `name` | `input` | Obligatorio, trim, 1–120 *code points* |
| Descripción | `description` | `textarea` | Opcional, ≤ 1.000; vacío → `null` |
| Unidad | `unit` | `RadioGroup` (5) | Obligatoria; por defecto "Unidad" |
| Nombre de la unidad | `unit_label` | `input` | Solo con "Otra": obligatorio, trim, ≤ 20 (BR-F10); con otra unidad no se envía: al editar, pasar de "Otra" a otra unidad manda solo `unit` y el servidor descarta `unit_label` |
| Importe | `reference_price.amount_cents` (guarda el texto; `toCatalogItemCreate` y `catalogItemChanges` lo convierten con `parseMoneyInput`) | `input` `inputmode="decimal"`, `autocomplete="off"` | Opcional; si tiene algo, `parseMoneyInput` (§17.2) |
| Moneda | `reference_price.currency` | `RadioGroup` | Por defecto, la moneda base (`session.tenant.base_currency`); solo se envía con importe (BR-F9) |

- **S-16**: `POST /catalog-items` con `reference_price` = `Money` o `null`. Éxito: `replace` a S-15 +
  toast "Agregaste «{nombre}» al catálogo."
- **S-17**: `PATCH` con las claves que cambiaron (`catalogItemChanges`, INV-F9): vaciar el importe
  manda `reference_price: null`; vaciar la descripción, `description: null`; pasar de "Otra" a otra
  unidad manda `unit` (el servidor descarta `unit_label`). Sin cambios, el botón no envía nada y
  muestra el toast "No hay cambios para guardar." Éxito: toast "Guardamos «{nombre}»." y se queda en
  la pantalla con los valores de la respuesta (el formulario se reinicia con ellos). La base de
  `catalogItemChanges` es el ítem con el que se inició el formulario o con el que se reinició al
  guardar. Una lectura posterior del ítem (el refetch al enfocar) o la respuesta de archivar o
  restaurar no la cambian (INV-F9, DD-F17). Ejemplo: con «Portón corredizo» abierto en USD 4.500,00,
  otra persona lo pasa a USD 5.000,00 y el refetch al volver a la pestaña lo trae. El formulario sigue
  mostrando 4.500,00, y cambiar solo el nombre manda `{name}`, sin `reference_price`. Al guardar, el
  formulario se reinicia con la respuesta y muestra 5.000,00.
- **Archivar ítem** (S-17, sin confirmación, BR-F8): `POST …/archive` → toast "Archivaste
  «{nombre}». Lo encontrás en Archivados." y se queda en S-17 con el aviso W; el foco va a
  "Restaurar" de W. **Restaurar** (W): `POST …/restore` → toast "Restauraste «{nombre}»."; el foco va
  a "Archivar ítem". Un ítem archivado se puede editar (contrato). Una sola escritura del ítem a la vez (BR-F12): mientras guardar, archivar o restaurar está en curso, las otras dos no se mandan; "Archivar ítem" y "Restaurar" quedan `aria-disabled` (tienen el foco mientras su acción espera), "Guardar ítem" y el "Reintentar" del error general quedan `disabled` mientras se archiva o se restaura (el foco no está en ellos; con el botón de envío deshabilitado, Enter en un campo no envía), y el texto de progreso es solo el de la acción en curso. La regla vale también entre pantallas: las escrituras de un ítem salen en cola por ítem desde S-15 o S-17 (`inItemQueue`, `catalog/api.ts`), la respuesta se escribe en `catalogItem(id)` dentro de la cola, y S-17 sabe si hay una escritura pendiente por la caché de mutaciones (`useCatalogItemWritePending(id)`), así que una S-17 reabierta mientras la anterior archivaba no manda otra (revisión 3 de Codex del PR #84). Antes: revisión 1 de Codex del PR #84: dos respuestas que llegaban en otro orden dejaban la caché con `archived: false` para un ítem archivado). Mientras esperan, "Archivando…" y
  "Restaurando…" quedan `aria-disabled` (no `disabled`) y conservan el foco. Si fallan, se muestra el
  error de §13.1 y el foco sigue en ese botón (INV-F6, DD-F17). Nada de esto depende de la lista: el
  aviso W y los dos botones salen de `archived` del ítem (`['settings','catalog-items', id]`).
- Cambios sin guardar: aviso de salida (BR-F13). Archivar o restaurar con cambios sin guardar no los
  descarta: el formulario conserva lo escrito (solo cambia `archived`).

| Estado | S-16 | S-17 |
|---|---|---|
| Carga | Formulario vacío de inmediato | Con la lista en caché y confirmada, el formulario aparece de inmediato (sembrado del ítem); si no hay lista o no está confirmada, *skeleton* "Cargando el ítem" mientras se lee el ítem (INV-F13, DD-F17) |
| No encontrado (`404`) | N/A | `<h1>` "No encontramos ese ítem" + "Puede que lo hayan borrado de la lista o que el enlace esté mal." + enlace "Volver al catálogo" (≥ 44 px) |
| Error de carga | N/A | `ErrorState` "No pudimos cargar el ítem." + "Reintentar" |
| Enviando | "Guardando…"; campos de solo lectura | Ídem; "Archivando…" / "Restaurando…" en su botón |
| Error al guardar | `422` por campo (§13.3); red, `503`, `500`: `FormAlert` con "Reintentar" y lo cargado intacto | Ídem; `404` → estado "No encontrado" |
| Sin permiso | Guard de 001 ("Sin permiso", con la relectura de DD-F34 de 001) | Ídem |
| Sesión vencida | §12.4 de 001 (lo cargado se pierde, DD-F5 de 001; el formulario tiene 6 campos) | Ídem |

### 14.6 S-18 Nombres personalizados (`/settings/labels`) · Historia 2, FR-002, P-3

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Nombres personalizados           │
│ Cómo llama tu empresa a lo que   │
│ hace. Los usamos en toda la app. │
│ Escribilos como van al principio │
│ de una frase («Obra»); en medio  │
│ de una frase los mostramos en    │
│ minúscula, salvo siglas («OT»).  │
│ P ── Proyecto ────────────────── │
│    Trabajo que hacés para un     │
│    cliente.                      │
│    Singular  [Obra_____________] │
│    Plural    [Obras____________] │
│    Género                        │
│    (•) Femenino (la, nueva)      │
│    ( ) Masculino (el, nuevo)     │
│    Así se va a ver: «Nueva obra»,│
│    «Las obras cerradas».         │
│ C ── Cliente ─────────────────── │
│    …                             │
│ Q ── Presupuesto ─────────────── │
│    …                             │
│ E [! error general ]             │
│ [ Guardar nombres ]              │
└──────────────────────────────────┘
```

- Tres `<fieldset>` con `<legend>` fija con el **concepto** ("Proyecto", "Cliente", "Presupuesto") y
  una ayuda que lo describe. Es el único archivo exceptuado de INV-F1.
- Debajo de la bajada, una línea aclara que los datos ya cargados no cambian solos (P-F4): "Los
  nombres de etapas y categorías que ya tenés (por ejemplo «Cobros de clientes») no cambian: si
  querés, renombralos en su pantalla."
- "Así se va a ver": texto calculado con `terminologyFrom` sobre los valores del formulario (no es
  región viva; se lee con el fieldset). Frases: proyecto «{Nuevo/Nueva} {singular}» y «{Los/Las}
  {plural} {cerrados/cerradas}»; cliente «{Nuevo/Nueva} {singular}» y «{plural} con saldo»; presupuesto
  «{Nuevo/Nueva} {singular}» y «{Los/Las} {plural} {vencidos/vencidas}».
- `PUT /settings/labels` con las tres entidades (contrato). Éxito: `setQueryData(labels)` → toda la
  interfaz cambia (el título de S-19 y los enlaces de S-08 incluidos); toast "Guardamos los
  nombres." y el formulario se reinicia con la respuesta.
- Operador: los tres conceptos como lista de definiciones ("Proyecto: Obra / Obras, femenino") y el
  aviso de solo lectura.

| Estado | Qué ve el usuario |
|---|---|
| Carga | Nunca se ve en una carga normal (los nombres ya están en caché por §9.3); si la lectura había fallado, *skeleton* "Cargando los nombres" mientras se reintenta |
| Error de carga | `ErrorState` "No pudimos cargar los nombres personalizados." + "Reintentar". (El resto de la app sigue con los nombres por defecto, DD-F2) |
| Enviando | "Guardando…" |
| Error al guardar | `422` por campo con rutas `project.singular`, etc. (§13.3); red/`5xx` con "Reintentar" |
| Cambios sin guardar | Aviso de salida (BR-F13) |
| Sin permiso / Sesión vencida | Solo lectura (INV-F8) / §12.4 de 001 |

### 14.7 S-19 Condiciones de los presupuestos (`/settings/quote-defaults`) · Historia 6, FR-007, P-10

```text
┌──────────────────────────────────┐
│ ← Ajustes                        │
│ Condiciones de las cotizaciones  │
│ Se proponen al crear una         │
│ cotización. Cambiarlas no toca   │
│ las que ya creaste.              │
│ Validez                          │
│ [15___] días                     │
│ Entre 1 y 365 días.              │
│ Condiciones comerciales          │
│ [____________________________]   │
│ [____________________________]   │
│ [____________________________]   │
│ Texto libre, hasta 2.000         │
│ caracteres. 54 de 2.000.         │
│ E [! error general ]             │
│ [ Guardar condiciones ]          │
└──────────────────────────────────┘
```

| Campo | Propiedad | Control | Reglas en el cliente |
|---|---|---|---|
| Validez | `validity_days` | `input` `inputmode="numeric"` (texto, no `type=number`), sufijo "días" en el `<label>` asociado | Obligatorio, entero de 1 a 365 |
| Condiciones comerciales | `terms` | `textarea` (crece con el contenido) | Opcional, ≤ 2.000 *code points*; vacío o solo espacios → `null`. Sin `maxlength` (cortaría un pegado sin avisar): el contador "{n} de 2.000." está en la ayuda (`aria-describedby`) y el exceso es un error al enviar |

- Título y bajada con la terminología del presupuesto.
- `PUT` con los dos campos. Éxito: toast "Guardamos las condiciones." Las condiciones de pago
  estructuradas son de 005 (spec, Historia 6): esta pantalla no interpreta el texto.
- Operador: "Validez: 15 días" y el texto de las condiciones con sus saltos de línea, o "Sin
  condiciones por defecto."

Estados: como S-18 (carga con *skeleton* "Cargando las condiciones", error de carga con
"Reintentar", envío, `422` por campo, cambios sin guardar, solo lectura).

---

## 15. Secuencias

### 15.1 Mover una etapa con el teclado (Historia 1.1)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador (teclado)
    participant P as StagesPage
    participant R as pipeline.ts
    participant Q as TanStack Query (cola de etapas)
    participant API as /api/v1

    A->>P: Enter en Acciones para En curso, flecha a Subir, Enter
    P->>R: pipelineViolation(afterMove(stages, id, 2))
    alt rompe la regla
        R-->>P: first_not_open
        P-->>A: C-05 con el motivo, foco en Entendido
    else válida
        P->>P: fila con Moviendo, región viva dice Moviendo En curso
        P->>Q: mutate move (scope y mutationKey de etapas)
        Note over P: mientras tanto Subir, Bajar y Mover a deshabilitados en todas las filas
        Q->>API: POST /stages/{id}/move {position}
        alt 200 StageList
            API-->>Q: lista nueva
            Q->>Q: cancelQueries y setQueryData
            P-->>A: lista reordenada, foco en Acciones para En curso, anuncio quedó en la posición 2 de 5, movimientos habilitados
        else 409 invalid_state (lista vieja)
            API-->>Q: problem invalid_state
            Q->>Q: invalidateQueries stages y espera la lectura
            P-->>A: toast con el texto de stage, lista releída, movimientos habilitados
        else red o 5xx
            P-->>A: toast con el mensaje de 001, la fila vuelve a su estado, movimientos habilitados
        end
    end
```

### 15.2 Eliminar la única etapa ganada (Historia 1.3 y 1.4)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as StagesPage
    participant R as pipeline.ts
    participant API as /api/v1

    A->>P: Eliminar en Finalizado
    P->>R: pipelineViolation(afterDelete(stages, finalizado))
    R-->>P: no_won
    P-->>A: C-05 No se puede eliminar Finalizado, marcá otra como Cierre ganado
    A->>P: Editar En curso, tipo Cierre ganado, Guardar
    P->>API: PATCH /stages/{id} {type won}
    API-->>P: 200 Stage
    A->>P: Eliminar en Finalizado
    P->>R: pipelineViolation(afterDelete(...))
    R-->>P: null
    P-->>A: ConfirmDialog Eliminar la etapa Finalizado
    A->>P: Eliminar
    P->>API: DELETE /stages/{id}
    alt 204
        API-->>P: sin cuerpo
        P-->>A: toast Eliminaste la etapa, foco en la fila siguiente
    else 409 invalid_state (otra persona cambió las etapas)
        API-->>P: problem invalid_state
        P-->>A: diálogo cerrado, toast con el texto de stage, lista releída
    end
```

### 15.3 Renombrar Proyecto a Obra y verlo en toda la app (Historia 2)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant L as LabelsPage
    participant Q as TanStack Query
    participant API as /api/v1
    participant O as Otras pantallas montadas después

    A->>L: Singular Obra, Plural Obras, Femenino, Guardar nombres
    L->>API: PUT /settings/labels {project, customer, quote}
    alt 200 Labels
        API-->>L: nombres guardados
        L->>Q: cancelQueries labels y setQueryData
        L-->>A: toast Guardamos los nombres
        A->>O: Ajustes, Etapas de las obras, Usuarios
        O->>Q: useTerminology (caché)
        O-->>A: textos con obras y concordancia femenina
    else 422 validation_failed
        API-->>L: errors con field project.singular
        L-->>A: error en Singular de Proyecto y foco ahí
    else red o 5xx
        L-->>A: FormAlert con Reintentar, lo escrito se conserva
    end
```

### 15.4 Agregar con la relectura fallida y después eliminar (Historia 1.2 y 1.3, DD-F15)

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as StagesPage
    participant Q as TanStack Query (cola de etapas)
    participant API as /api/v1

    A->>P: Agregar Nueva antes de En curso
    P->>Q: mutate create
    Q->>Q: sale de la cola, lista confirmada
    Q->>API: POST /stages {position 3}
    API-->>Q: 201 Stage
    Q->>API: GET /stages (invalidateQueries, se espera)
    API-->>Q: 503
    Q->>Q: conserva la lista vieja, isInvalidated true
    P-->>A: toast Agregaste la etapa Nueva, aviso N con Reintentar
    Note over P: Subir, Bajar, Mover a y Eliminar deshabilitados, Editar disponible
    A->>P: Reintentar
    P->>Q: refetch
    Q->>API: GET /stages
    alt 200 StageList
        API-->>Q: lista con Nueva
        Q->>Q: isInvalidated false
        P-->>A: aviso fuera, V dice Actualizamos las etapas, foco en Agregar etapa
        A->>P: Eliminar en Aprobado y confirmar
        P->>Q: mutate delete
        Q->>Q: sale de la cola, lista confirmada, onSend elige Nueva
        Q->>API: DELETE /stages/{id}
        API-->>Q: 204
        P-->>A: toast Eliminaste la etapa Aprobado, foco en Acciones para Nueva
    else red o 5xx otra vez
        API-->>Q: error
        P-->>A: el aviso sigue y Reintentar vuelve a estar habilitado
    end
```

```mermaid
stateDiagram-v2
    [*] --> Confirmada: primera lectura bien
    Confirmada --> NoConfirmada: invalidación o lectura que falla
    NoConfirmada --> Confirmada: lectura que termina bien o respuesta de mover
    NoConfirmada --> NoConfirmada: respuesta de editar (relee, no escribe)
    note right of NoConfirmada
        Subir, Bajar, Mover a y Eliminar deshabilitados
        envío de Nueva etapa y de Mover bloqueado
        crear, mover o eliminar que salen de la cola no se envían
        aviso N si no hay escritura pendiente ni una lectura que todavía no falló
    end note
```

Cada escritura que relee pasa por `NoConfirmada` mientras su lectura corre; ahí rige BR-F14 (la
escritura sigue pendiente) y N no se muestra.

### 15.5 Archivar una categoría con la relectura fallida y después agregar o archivar otra (Historia 3, DD-F16)

Escenario A: nombre repetido con la lista no confirmada (BR-F16).

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as CategoriesPage
    participant Q as TanStack Query
    participant API as /api/v1

    A->>P: Archivar en Combustible
    P->>P: guarda el orden de Egresos
    P->>Q: mutate archive
    Q->>API: POST /categories/{id}/archive
    API-->>Q: 200 Category
    Q->>API: GET /categories?include_archived=true (se espera)
    API-->>Q: 503
    Q->>Q: conserva la lista vieja, isInvalidated true
    P-->>A: toast Archivaste Combustible, la fila sigue en Egresos, foco en su menú
    Note over P: destino de foco pendiente, sin aviso
    A->>P: + Agregar de Egresos, nombre Combustible, Agregar categoría
    Note over P: lista no confirmada, el repetido no se chequea
    P->>Q: mutate create
    Q->>API: POST /categories
    alt 201 Category
        API-->>Q: la categoría nueva
        Q->>API: GET /categories?include_archived=true (se espera)
        API-->>Q: 200 CategoryList
        P-->>A: toast Agregaste la categoría Combustible, foco en + Agregar de Egresos
        Note over P: el pendiente se descarta, el foco no estaba en body
    else 409 name_taken
        API-->>Q: name_taken
        P-->>A: error en Nombre con el foco ahí, lo escrito se conserva, lista releída
    end
```

Escenario B: el destino del foco se elige con la lista confirmada (INV-F6, INV-F13). Egresos en
pantalla: las del sistema, «Alquiler», «Combustible» y «Materiales»; «Combustible» ya está archivada
en el servidor y su relectura falló.

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as CategoriesPage
    participant Q as TanStack Query
    participant API as /api/v1

    A->>P: Archivar en Alquiler
    P->>P: guarda el orden de Egresos, Alquiler, Combustible, Materiales
    P->>Q: mutate archive
    Q->>API: POST /categories/{id}/archive
    API-->>Q: 200 Category
    Q->>API: GET /categories?include_archived=true (se espera)
    alt 200 CategoryList
        API-->>Q: Egresos sin Alquiler ni Combustible
        Q->>Q: isInvalidated false
        P-->>A: toast Archivaste Alquiler, foco en Acciones para Materiales
    else red o 5xx
        API-->>Q: error
        P-->>A: toast Archivaste Alquiler, la fila sigue, foco en Acciones para Alquiler
        Note over P: el destino se elige con la próxima lista confirmada
    end
```

### 15.6 Restaurar dos ítems seguidos con la relectura fallida (Historia 4.3, DD-F17)

Archivados en pantalla: «Andamio», «Escalera», «Pintura», «Rodillo» y «Zócalo». El destino del foco
se elige con la lista confirmada (INV-F6, INV-F13; §14.4).

```mermaid
sequenceDiagram
    autonumber
    actor A as Administrador
    participant P as CatalogPage
    participant Q as TanStack Query
    participant API as /api/v1

    A->>P: Restaurar en Pintura
    P->>P: guarda el orden de Archivados, pendiente de Pintura
    P->>Q: mutate restore
    Note over P: Restaurando en el botón, aria-disabled, conserva el foco
    Q->>API: POST /catalog-items/{id}/restore
    API-->>Q: 200 CatalogItem
    Q->>API: GET /catalog-items?include_archived=true (se espera)
    API-->>Q: 503
    Q->>Q: conserva la lista vieja, isInvalidated true
    P-->>A: toast Restauraste Pintura, la tarjeta sigue en Archivados, foco en su Restaurar
    A->>P: Restaurar en Escalera
    P->>P: guarda el orden, con Pintura, y reemplaza el pendiente
    P->>Q: mutate restore
    Q->>API: POST /catalog-items/{id}/restore
    API-->>Q: 200 CatalogItem
    Q->>API: GET /catalog-items?include_archived=true (se espera)
    alt 200 CatalogItemList
        API-->>Q: Archivados con Andamio, Rodillo y Zócalo
        Q->>Q: isInvalidated false
        P-->>A: toast Restauraste Escalera, foco en Restaurar de Rodillo
    else red o 5xx
        API-->>Q: error
        P-->>A: toast Restauraste Escalera, las dos tarjetas siguen, foco en Restaurar de Escalera
        Note over P: el destino de Escalera se elige con la próxima lista confirmada
    end
```

---

## 16. Componentes

Presentación (sin red, todo por props) en `components/` o en `features/configuration/*/components/`;
contenedores (páginas) en cada subcarpeta. Los textos con terminología los arma el contenedor.

### 16.1 Presentación compartida (nueva)

```ts
// src/components/SettingsLinkList.tsx — S-08 (E y C). <ul> de enlaces; cada uno ≥ 44 px; vecinos separados ≥ 8 px (P-F3)
export interface SettingsLinkListProps {
  items: ReadonlyArray<{ to: string; label: string }>;
}

// src/components/FormDialog.tsx — Dialog de shadcn con un <form>; controlado desde afuera (C-03, C-04)
export interface FormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;  // al cerrar, el foco vuelve según returnFocusRef (INV-F10 de 001)
  title: string;
  description?: string;
  submitLabel: string;                     // "Agregar etapa"
  pendingLabel: string;                    // "Agregando…"
  pending: boolean;                        // deshabilita enviar y cancelar; Esc no cierra mientras tanto
  submitBlockedReason?: string;            // con texto, el envío queda deshabilitado y descrito por esta línea; cancelar y Esc siguen (BR-F14)
  onSubmit: React.FormEventHandler<HTMLFormElement>;
  children: React.ReactNode;               // campos + FormAlert de error general
  initialFocusRef?: React.RefObject<HTMLElement | null>;  // por defecto, el primer campo
  returnFocusRef?: React.RefObject<HTMLElement | null>;   // destino del foco al cerrar (ver nota abajo)
}

// src/components/BlockedActionDialog.tsx — C-05: AlertDialog con un solo botón "Entendido" (foco inicial)
export interface BlockedActionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description: string;
  returnFocusRef?: React.RefObject<HTMLElement | null>;   // destino del foco al cerrar (ver nota abajo)
}

// Foco al cerrar FormDialog y BlockedActionDialog (INV-F10 de 001; revisión 1 de Codex del PR #77):
// los dos se controlan desde afuera, sin DialogTrigger, así que Radix no devuelve el foco solo. Al
// cerrar por cualquier camino, el foco va a returnFocusRef si está dado y conectado; si no, al
// elemento que tenía el foco al abrir, si sigue conectado; si no, a ninguno (decide la pantalla,
// INV-F6). Abiertos desde un ítem del menú [⋮], que se desmonta al cerrarse el menú, la pantalla
// pasa en returnFocusRef el [⋮] de la fila (C-03 "Editar", C-05).
// lib/useOpenerFocus.ts tiene esa lógica para los dos.

// src/components/ArchivedSection.tsx — disclosure: <button aria-expanded aria-controls> + región; estado interno abierto/cerrado
export interface ArchivedSectionProps {
  label: string;                           // "Ver archivadas" / "Ver archivados"
  count: number;                           // se muestra "(n)"; con 0 no se renderiza nada
  children: React.ReactNode;               // la <ul> de archivados
}

// src/components/ReadOnlyNotice.tsx — FormAlert variant="info" announce={false}
export interface ReadOnlyNoticeProps {
  text: string;                            // "Solo un administrador puede cambiar las etapas."
}
```

`components/ui/dialog.tsx` y `components/ui/textarea.tsx` los genera el CLI de shadcn. `dialog.tsx` (como `alert-dialog.tsx` de 001) lleva overrides locales que hay que conservar si se regenera: `overflow-wrap: anywhere` en título y descripción, y una sola columna `minmax(0, 1fr)` en `DialogContent` (§18, "Textos sin espacios"; T-002-F602).

### 16.2 Etapas

```ts
// features/configuration/stages/components/StageListItem.tsx
export interface StageListItemProps {
  stage: Stage;
  isInitial: boolean;                      // posición 1 → "Etapa inicial"
  typeLabel: string;                       // de stageTypeLabels
  canManage: boolean;                      // sin acciones si es false
  isFirst: boolean;                        // sin "Subir"
  isLast: boolean;                         // sin "Bajar"
  pending: 'update' | 'move' | 'delete' | null;   // operación pendiente de ESTA fila
  movesBlocked: boolean;                   // BR-F14 o BR-F15: hay una escritura de etapas pendiente (de cualquier fila) o la lista no está confirmada
  deleteBlocked: boolean;                  // BR-F15: la lista no está confirmada ("Editar" nunca se bloquea por esto)
  onAction: (action: StageAction, trigger: HTMLButtonElement) => void;
  triggerRef?: React.Ref<HTMLButtonElement>;   // para devolver el foco por id (INV-F6)
}
export type StageAction = 'edit' | 'moveUp' | 'moveDown' | 'moveTo' | 'delete';

// features/configuration/stages/components/StageForm.tsx — campos de C-03 (dentro de FormDialog)
// before: id de la etapa delante de la cual va la nueva, o 'end'. La posición numérica se calcula al enviar,
// con la lista confirmada (BR-F14, DD-F14): un número fijado al abrir el diálogo apuntaría a otra etapa si
// un movimiento pendiente cambia la lista. Si esa etapa ya no está, va al final. (Revisión de T-002-F202.)
export interface StageFormValues { name: string; type: StageType; color: StageColor; before: string | 'end' }
export interface StageFormProps {
  mode: 'create' | 'edit';
  stages: Stage[];                         // para nombres repetidos, reglas y opciones de ubicación
  stageId?: string;                        // en edición
  typeDescriptions: Record<StageType, string>;   // armadas con la terminología
  form: UseFormReturn<StageFormValues>;
}

// features/configuration/stages/components/StageFormDialog.tsx (C-03 "Nueva etapa" / "Editar etapa") y
// StageMoveDialog.tsx (C-03 "Mover «{nombre}»"): las dos suman `listOutdated: StageListOutdated | null`.
/** BR-F15: null con la lista confirmada. Bloquea solo el envío de "Nueva etapa" y de "Mover"; "Guardar etapa" no.
 *  Además, StageFormDialog le pasa a stageFormSchema listConfirmed = (listOutdated === null): con la lista no
 *  confirmada, el cliente no chequea el nombre repetido ni las reglas del pipeline (BR-F3); decide el servidor
 *  (409 name_taken, 409 invalid_state; BR-F15, punto 3). En "Nueva etapa" no cambia nada, porque su envío ya
 *  espera la lista confirmada. */
// features/configuration/stages/schemas.ts: StageSchemaContext suma listConfirmed: boolean. Es un solo indicador
// para las dos reglas que miran la lista en caché (nombre repetido y pipeline): dependen del mismo hecho y de la
// misma regla, y dos indicadores admitirían combinaciones que ninguna regla pide. Con false, "Nombre" no da
// "Ya hay una etapa con ese nombre." y "Tipo" no da los errores de BR-F3 (afterTypeChange, afterCreate); el resto
// de las reglas (vacío, largo, enums) sigue igual.
export interface StageListOutdated {
  failed: boolean;      // true: la última lectura falló o está en pausa → FormAlert con "Reintentar" + línea "Primero tiene que actualizarse la lista de etapas."
                        // false: corre una lectura que todavía no falló → solo la línea "Esperá a que se actualice la lista de etapas."
  retrying: boolean;    // "Reintentando…" y deshabilitado (query.isFetching)
  onRetry: () => void;  // query.refetch() de StagesPage
}

// features/configuration/stages/components/StageColorOption.tsx — muestra (aria-hidden) + nombre en texto
export interface StageColorOptionProps { color: StageColor }

// features/configuration/stages/labels.ts
export const stageTypeLabels: Record<StageType, string>;    // Abierta, Cierre ganado, Cierre perdido
export const stageColorNames: Record<StageColor, string>;   // Gris, Azul, Verde azulado, Verde, Amarillo, Naranja, Rojo, Violeta
```

### 16.3 Categorías, catálogo, nombres y condiciones

```ts
// features/configuration/categories/components/CategoryListItem.tsx
export interface CategoryListItemProps {
  category: Category;
  canManage: boolean;
  pending: 'rename' | 'archive' | 'restore' | null;
  onAction: (action: 'rename' | 'archive' | 'restore', trigger: HTMLButtonElement) => void;
  triggerRef?: React.Ref<HTMLButtonElement>;   // para devolver el foco por id (INV-F6, INV-F13); el [⋮] nunca se deshabilita
}
export const categoryTypeLabels: Record<CategoryType, { one: string; section: string }>; // Ingreso/Ingresos, Egreso/Egresos

// features/configuration/categories/components/CategoryFormDialog.tsx (C-04). Entre sus props:
//   duplicateCheckList: readonly Category[] | null;
// La lista contra la que corre isDuplicateActiveName al enviar. CategoriesPage pasa null con la lista no
// confirmada (BR-F16): el repetido lo decide el servidor (409 name_taken, mismo texto en el campo).

// features/configuration/catalog/components/CatalogListItem.tsx
export interface CatalogListItemProps {
  item: CatalogItem;
  canManage: boolean;                      // nombre como enlace a /settings/catalog/{id}; sin descripción
  restorePending?: boolean;                // "Restaurando…" y aria-disabled, nunca disabled: el botón conserva el foco
                                           // (INV-F13, DD-F17); una activación mientras tanto no llama a onRestore
  onRestore?: (trigger: HTMLButtonElement) => void;   // solo en archivados
  restoreRef?: React.Ref<HTMLButtonElement>;          // para mover el foco por id tras restaurar (INV-F6, INV-F13), como triggerRef de CategoryListItem
}
export const catalogUnitLabels: Record<CatalogUnit, { option: string; per: string }>;  // { option: 'm²', per: 'm²' }…; other usa unit_label
/** "USD 4.500,00 por unidad" / "Por m² · Sin precio de referencia". */
export function describeCatalogPrice(item: Pick<CatalogItem, 'unit' | 'unit_label' | 'reference_price'>): string;

// features/configuration/catalog/components/CatalogItemForm.tsx
export interface CatalogItemFormValues {
  name: string;
  description: string;
  unit: CatalogUnit;
  unit_label: string;
  reference_price: { amount_cents: string; currency: Currency };   // amount_cents guarda el TEXTO del usuario (§13.3)
}
export interface CatalogItemFormProps {
  defaultValues: CatalogItemFormValues;
  submitLabel: string;
  pending: boolean;
  generalError: UserMessage | null;
  onSubmit: (values: CatalogItemFormValues) => void;
  onRetry?: () => void;
}

// features/configuration/labels/components/EntityLabelFieldset.tsx
export interface EntityLabelFieldsetProps {
  entity: TermEntity;                      // nombre de los campos: `${entity}.singular`, etc.
  legend: string;                          // "Proyecto"
  help: string;                            // "Trabajo que hacés para un cliente."
  preview: string;                         // "Así se va a ver: «Nueva obra», «Las obras cerradas»."
}
```

### 16.4 Hooks y funciones (firmas)

```ts
// features/configuration/stages/pipeline.ts — puras; misma tabla que T-002-B301 (INV-F4)
export type PipelineViolation = 'first_not_open' | 'no_won';
type StageLike = Pick<Stage, 'id' | 'type'>;
export function pipelineViolation(stages: ReadonlyArray<Pick<Stage, 'type'>>): PipelineViolation | null; // [] → 'no_won'
export function afterCreate<T extends StageLike>(stages: readonly T[], draft: T, position: number | 'end'): T[];
export function afterMove<T extends StageLike>(stages: readonly T[], stageId: string, position: number): T[];
export function afterDelete<T extends StageLike>(stages: readonly T[], stageId: string): T[];
export function afterTypeChange<T extends StageLike>(stages: readonly T[], stageId: string, type: StageType): T[];
export function suggestStageColor(stages: ReadonlyArray<Pick<Stage, 'color'>>): StageColor;
export function moveOptions(stages: ReadonlyArray<Pick<Stage, 'id' | 'name'>>, stageId: string): Array<{ position: number; label: string; current: boolean }>;
/** Solo las claves que cambiaron; {} si nada (INV-F9). */
export function stageChanges(initial: Pick<Stage, 'name' | 'type' | 'color'>, values: Pick<StageFormValues, 'name' | 'type' | 'color'>): StageUpdate | Record<string, never>;

// features/configuration/stages/api.ts
export const STAGE_CHANGES_SCOPE: { id: string };            // cola de las escrituras de etapas (INV-F3)
export const STAGE_MUTATION_KEY: readonly ['settings', 'stages', 'write'];   // la llevan las cuatro mutaciones (INV-F11)
/** true mientras alguna de las cuatro mutaciones de etapas está pendiente (en vuelo o esperando en la cola).
 *  useIsMutating({ mutationKey: STAGE_MUTATION_KEY }) > 0. Decide BR-F14 (DD-F14). */
export function useStageWritePending(): boolean;
/** BR-F15, DD-F15, INV-F12: true si la query ['settings','stages'] tiene datos y state.isInvalidated es true
 *  (invalidada sin una lectura posterior que termine bien, o con la última lectura fallida; §11.3).
 *  Aplica isListUnconfirmed (api/listConfirmation.ts, DD-F16) a esa clave: la usan las mutaciones al salir de la cola y el hook. */
export function isStageListUnconfirmed(client: QueryClient): boolean;
/** La misma condición, reactiva: se suscribe a la QueryCache (getQueryCache().subscribe + getQueryState). */
export function useStageListUnconfirmed(): boolean;
/** La genera el cliente: crear, mover o eliminar salió de la cola con la lista no confirmada y no se envió (§13.1). */
export class StageListUnconfirmedError extends Error {}
export function useStages(): UseQueryResult<Stage[], ApiError>;
// Las cuatro: scope STAGE_CHANGES_SCOPE, mutationKey STAGE_MUTATION_KEY.
// Crear, mover y eliminar: al salir de la cola, si isStageListUnconfirmed(client), fallan sin request (DD-F15).
export function useCreateStage(): UseMutationResult<Stage, ApiError | StageListUnconfirmedError, StageCreate>;
/** Con la lista no confirmada, onSuccess relee (invalidateQueries, esperado) en vez de setQueryData (INV-F12). */
export function useUpdateStage(): UseMutationResult<Stage, ApiError, { stageId: string; changes: StageUpdate }>;
/** La respuesta (lista completa) se escribe con setQueryData y confirma la lista. */
export function useMoveStage(): UseMutationResult<Stage[], ApiError | StageListUnconfirmedError, { stageId: string; position: number }>;
/** onSend: se llama al salir de la cola, con los ids en el orden confirmado, antes del request (INV-F6);
 *  no se llama si la lista no está confirmada (la mutación falla antes). */
export function useDeleteStage(): UseMutationResult<void, ApiError | StageListUnconfirmedError, { stageId: string; onSend?: (orderedIds: readonly string[]) => void }>;

// api/listConfirmation.ts — DD-F15, DD-F16, INV-F12, INV-F13 (S-F8). La usan etapas y categorías.
/** true si la query de `queryKey` (clave exacta) tiene datos y state.isInvalidated es true: invalidada sin una
 *  lectura posterior que termine bien, o con la última lectura fallida (§11.3). Única definición de la condición. */
export function isListUnconfirmed(client: QueryClient, queryKey: QueryKey): boolean;
/** La misma condición, reactiva: se suscribe a la QueryCache (getQueryCache().subscribe + getQueryState). */
export function useListUnconfirmed(queryKey: QueryKey): boolean;

// features/configuration/categories/rules.ts — sin cambios (T-002-F301). CategoriesPage lo consulta solo con la
// lista confirmada (BR-F16): le pasa a C-04 duplicateCheckList = null con la lista no confirmada.
export function isDuplicateActiveName(categories: readonly Category[], name: string, type: CategoryType, exceptId?: string): boolean;

// features/configuration/categories/api.ts
// Las cuatro mutaciones devuelven en onSuccess la promesa de invalidateQueries(categories): siguen pendientes
// hasta que la relectura termina, bien o mal (§11.3, INV-F13). Si falla, la lista queda no confirmada y la
// mutación igual termina bien (la escritura se hizo).
export function useCategories(): UseQueryResult<Category[], ApiError>;   // include_archived=true
export function useCreateCategory(): UseMutationResult<Category, ApiError, CategoryCreate>;
export function useRenameCategory(): UseMutationResult<Category, ApiError, { categoryId: string; name: string }>;
export function useArchiveCategory(): UseMutationResult<Category, ApiError, { categoryId: string }>;
export function useRestoreCategory(): UseMutationResult<Category, ApiError, { categoryId: string }>;

// features/configuration/catalog/api.ts
// Las cuatro mutaciones escriben la respuesta en catalogItem(id) y devuelven en onSuccess la promesa de
// invalidateQueries({ queryKey: catalogItems, exact: true }): siguen pendientes hasta que la relectura termina, bien o
// mal (§11.3, INV-F13, DD-F17). Sin observadores de la lista (S-16, S-17), la invalidación no lee y resuelve enseguida.
export function useCatalogItems(): UseQueryResult<CatalogItem[], ApiError>;   // include_archived=true
/** initialData: el ítem de la lista en caché, solo si isListUnconfirmed(client, catalogItems) es false (INV-F13).
 *  Sin lista o con la lista no confirmada, no siembra y lee GET /catalog-items/{id}. */
export function useCatalogItem(id: string): UseQueryResult<CatalogItem, ApiError>;
export function useCreateCatalogItem(): UseMutationResult<CatalogItem, ApiError, CatalogItemCreate>;
export function useUpdateCatalogItem(): UseMutationResult<CatalogItem, ApiError, { id: string; changes: CatalogItemUpdate }>;
export function useArchiveCatalogItem(): UseMutationResult<CatalogItem, ApiError, { id: string }>;
export function useRestoreCatalogItem(): UseMutationResult<CatalogItem, ApiError, { id: string }>;

// features/configuration/catalog/schemas.ts
export function catalogItemSchema(): z.ZodType<CatalogItemFormValues>;     // reglas de §14.5 con parseMoneyInput
export function toCatalogItemCreate(values: CatalogItemFormValues): CatalogItemCreate;
export function catalogItemChanges(initial: CatalogItem, values: CatalogItemFormValues): CatalogItemUpdate | Record<string, never>;
export function catalogItemFormValues(item: CatalogItem | null, baseCurrency: Currency): CatalogItemFormValues;

// features/configuration/labels/api.ts — useLabels y useTerminology viven en api/labels.ts (§9.2)
export function useReplaceLabels(): UseMutationResult<Labels, ApiError, Labels>;

// features/configuration/quoteDefaults/api.ts
export function useQuoteDefaults(): UseQueryResult<QuoteDefaults, ApiError>;
export function useReplaceQuoteDefaults(): UseMutationResult<QuoteDefaults, ApiError, QuoteDefaults>;

// lib/money.ts — ADR-023, ADR-029, INV-F5
export const MAX_AMOUNT_CENTS = 9007199254740991;   // Number.MAX_SAFE_INTEGER
/** "ARS 4.500,00": centavos → string decimal exacto por texto → el Intl.NumberFormat('es-AR', { style: 'currency', currency, currencyDisplay: 'code' })
 *  de esa moneda, que se crea la primera vez que se la formatea y después se reutiliza (DD-F18, paso 1; INV-F14). */
export function formatMoney(amountCents: number, currency: Currency): string;
/** Para precargar un campo: "4.500,00" (sin moneda). */
export function formatMoneyInput(amountCents: number): string;
export function parseMoneyInput(text: string):
  | { ok: true; amountCents: number }
  | { ok: false; reason: 'empty' | 'format' | 'too_large' };

// lib/textLength.ts — NFR-F5, INV-F10
export function countCodePoints(text: string): number;   // Array.from(text).length

// lib/removalFocus.ts — INV-F6 (pura)
/** Id de la fila que recibe el foco cuando desaparece `removedId`: la siguiente, si no la anterior, si no null.
 *  Con `remainingIds` (S-14, INV-F13), solo cuentan las que siguen ahí: la primera siguiente de `orderedIds` que
 *  está en `remainingIds`; si no hay, la primera anterior que está; si no, null. Sin él, cuentan todas (etapas). */
export function focusTargetAfterRemoval(orderedIds: readonly string[], removedId: string, remainingIds?: readonly string[]): string | null;

// features/configuration/usePendingFocus.ts — §14.3 pasos 2 a 5 (INV-F6, INV-F13, DD-F17). Sale de CategoriesPage sin
// cambiar su comportamiento (lo cubren los tests de T-002-F302); lo usan S-14 y S-15. Un solo destino pendiente por
// pantalla: el de la última acción, reemplazado al mandar, armado al responder bien y borrado si esa acción falla.
// Se resuelve después de pintar, con la lista confirmada y solo si la lista pintada es la de la caché (paso 3); no
// mueve el foco si la persona eligió otro control (paso 4). Firma propuesta: vale otra equivalente si cubre lo mismo.
export interface PendingFocusRequest<T> {
  id: string;                                   // la fila de la acción
  order: readonly string[];                     // paso 1: ids de su sección en la lista a la vista al mandar ([] al renombrar)
  sameRow: boolean;                             // renombrar (S-14): el destino es la misma fila, por id
  sectionIds: (list: T) => readonly string[];   // los ids de esa sección en una lista nueva (paso 5)
  fallback: () => HTMLElement | null;           // sin vecina: "+ Agregar" de su tipo (S-14), "+ Nuevo ítem" (S-15); si no, el <h1>
}
export function usePendingFocus<T>(options: {
  queryKey: QueryKey;                           // solo para comparar la lista pintada con la de la caché
  list: T | undefined;                          // query.data
  unconfirmed: boolean;                         // useListUnconfirmed(queryKey), leído una sola vez por la pantalla
  rowControl: (id: string) => HTMLElement | undefined;   // el [⋮] en S-14, "Restaurar" en S-15
}): <R>(request: PendingFocusRequest<T>, run: () => Promise<R>) => Promise<R>;   // withFocusAfter (paso 2)

// api/errorMessages.ts — cambia
export type ErrorContext = /* los de 001 */ | 'stage' | 'category' | 'categoryRestore' | 'catalogItem' | 'configuration';
export function fieldErrorMessage(field: string, code: FieldErrorCode, scope?: FieldScope): string;   // §13.3
```

---

## 17. Formularios y validación

### 17.1 Principio

La validación del cliente es UX inmediata y replica el contrato; **la del servidor es la autoridad**.
Ninguna regla vive solo en el cliente:

| Formulario | Reglas del cliente | Solo el servidor decide |
|---|---|---|
| Etapa (C-03) | Nombre 1–60, no repetido en la lista en caché, solo con la lista confirmada (BR-F15, punto 3); tipo y color del enum; reglas del pipeline sobre la lista resultante (BR-F3; al editar, solo con la lista confirmada, BR-F15, punto 3) | Nombre repetido con datos nuevos (`name_taken`), pipeline con datos nuevos (`invalid_state`), posición válida (`422 position`) |
| Categoría (C-04) | Nombre 1–60, no repetido entre las activas del mismo tipo en caché, solo con la lista confirmada (BR-F16) | `name_taken` (también al restaurar; con la lista no confirmada, también el repetido que el cliente no chequeó) |
| Ítem (S-16/S-17) | Nombre 1–120; descripción ≤ 1.000; unidad del enum; `unit_label` 1–20 con "Otra"; importe con `parseMoneyInput` | Rango del importe (`422`), consistencia unidad/etiqueta |
| Nombres (S-18) | Singular y plural 1–40; género del enum | Todo lo anterior |
| Condiciones (S-19) | Validez entera 1–365; texto ≤ 2.000 | Ídem |

Esquemas Zod por formulario declarados contra el tipo del contrato (`satisfies`), como §16 de 001.
Textos con `trim` antes de enviar; opcionales vacíos → `null`. Cuándo se valida: al enviar y, tras el
primer intento, al cambiar (ADR-021). Largos en *code points* (NFR-F5).

### 17.2 Importes (`parseMoneyInput`, DD-F8)

Entrada en formato es-AR, por manipulación de texto, sin `parseFloat` (ADR-023):

| Texto | Resultado |
|---|---|
| `""`, `"   "` | `{ ok: false, reason: 'empty' }` → el formulario lo trata como "sin precio" (`null`) |
| `"4500"`, `"4.500"`, `"4500,5"`, `"4.500,50"`, `"0"`, `"0,00"` | 450000, 450000, 450050, 450050, 0, 0 |
| `"4500.50"`, `"1.5"` (un solo punto seguido de 1 o 2 dígitos, sin coma) | 450050, 150 (teclados que solo ofrecen punto decimal) |
| `"1.50.000"`, `"4,500.50"`, `"4.50,00"`, `"1,234"`, `"-5"`, `"$ 100"`, `"1e3"` | `format` → "Escribí el importe con coma para los centavos, por ejemplo 4.500,50." |
| `"90.071.992.547.409,91"` (2^53 − 1 centavos) / un centavo más | 9007199254740991 / `too_large` → "El importe es demasiado grande." |

Reglas: se quitan espacios en los extremos; grupos de miles con punto (de 3 dígitos, el primero de 1
a 3); decimales con coma (1 o 2 dígitos); los dígitos se concatenan y se convierten con
`Number.parseInt` sobre la cadena de enteros, y el resultado se compara con `MAX_AMOUNT_CENTS` como
texto de largo fijo antes de convertir (sin pasar por un número mayor que 2^53 − 1).

---

## 18. Accesibilidad (WCAG 2.2 AA)

Rige §18 de 001. Lo propio de 002:

| Tema | Decisión | Criterio |
|---|---|---|
| Reordenar sin arrastre | "Subir", "Bajar" y "Mover a otra posición…" en el menú de cada etapa; operables con Enter, flechas y Esc. No hay gesto obligatorio (DD-F4, P-F1 aprobada) | 2.1.1, 2.5.7 |
| Resultado de mover | `LiveRegion` de la pantalla (vacía desde el montaje): "Moviendo «{nombre}»…" al empezar y "«{nombre}» quedó en la posición {n} de {total}." al terminar | 4.1.3 |
| Movimientos seguidos (BR-F14) | Mientras hay una escritura de etapas pendiente, los ítems "Subir", "Bajar" y "Mover a otra posición…" de todos los menús quedan deshabilitados (`disabled` de Radix: `aria-disabled` y sin activación), con su texto de siempre; el motivo lo da el anuncio "Moviendo «{nombre}»…" y el "Moviendo…" visible en la fila. Los disparadores `[⋮]` nunca se deshabilitan, así el foco no se pierde. La espera dura una respuesta del servidor (NFR-F7) | 3.3.2, 4.1.2 |
| Lista no confirmada (BR-F15) | El aviso N es un `FormAlert` `error` con `role="alert"` (se anuncia al aparecer) y el motivo queda escrito en pantalla junto con la salida ("Reintentar"). Los ítems "Subir", "Bajar", "Mover a otra posición…" y "Eliminar" quedan `disabled` de Radix, como en BR-F14. Dentro de C-03, el mismo aviso con su propio "Reintentar" (N y V quedan fuera del diálogo modal) y el envío descrito por su motivo. El foco nunca queda en `<body>` (INV-F6): sin dueño, va a "Reintentar"; si el aviso desaparece con el foco adentro, al destino pendiente o a "+ Agregar etapa" (en C-03, al botón de envío). Al recuperarse, V dice "Actualizamos las etapas."; un reintento que vuelve a fallar no se anuncia de nuevo (como `ErrorState` de 001) | 2.4.3, 3.3.1, 4.1.3 |
| Foco tras mover o quitar | INV-F6: al disparador de la misma etapa en su lugar nuevo (si el foco seguía ahí o se perdió con el reordenamiento; nunca se le quita a otro control que el usuario eligió mientras esperaba); tras eliminar, archivar o restaurar, al de la fila vecina o al botón de agregar (en S-14 y al restaurar desde S-15, elegido con la primera lista confirmada después de la respuesta; si la relectura falla, el foco espera en el `[⋮]` de la fila, o en su "Restaurar" en S-15, que sigue a la vista: INV-F6, INV-F13). Los botones que tienen el foco mientras su acción espera ("Restaurar" de S-15, "Archivar ítem" y "Restaurar" de S-17) quedan `aria-disabled` y no `disabled`, porque un botón `disabled` pierde el foco (DD-F17). Mover un nodo del DOM puede quitarle el foco: se vuelve a enfocar por id después de pintar la lista nueva | 2.4.3 |
| Posición | `<ol>` para etapas: el lector anuncia "1 de 5" | 1.3.1 |
| Color | Nunca es el único dato: el tipo va en texto; en los selectores, cada color con su nombre | 1.4.1 |
| Muestras de color | Contraste ≥ 3:1 contra el fondo de la tarjeta (§19.2) aunque sean decorativas | 1.4.11 (buena práctica) |
| Grupos de opciones | Tipo, color, unidad, moneda y género: `RadioGroup` con `<legend>`/etiqueta; el objetivo táctil es la tarjeta `<label>` completa (≥ 44 px), el círculo conserva su forma (P-F2: corregido en el componente compartido, T-002-F103) | 1.3.1, 2.5.8 |
| Acciones bloqueadas | No se deshabilitan sin motivo: el ítem del menú sigue activo y abre C-05 con el motivo y qué hacer. Ningún motivo largo dentro de un menú (evita el desborde del hallazgo 3 de T-F705 de 001). Las excepciones son la espera de BR-F14, que dura una respuesta y se anuncia en la región viva, y la lista no confirmada de BR-F15, cuyo motivo y su salida ("Reintentar") están escritos en el aviso N | 3.3.3, 1.4.10 |
| Menús | Ancho máximo = el disponible en el viewport; el texto salta de línea (P-F2: corregido en el componente compartido) | 1.4.10 |
| Enlaces con aspecto de botón | "+ Nuevo ítem", "Volver al catálogo": ≥ 44 px como los botones (hallazgo 1 de T-F705 de 001; P-F2: corregido en la regla compartida) | 2.5.8 |
| Enlaces sueltos | "← Ajustes", "← Catálogo" con el patrón `inline-flex min-h-11` de 001 (hallazgo 4); en 002 no hay enlaces dentro de frases | 2.5.8 |
| Separación | Listas de enlaces y tarjetas con objetivos vecinos separados ≥ 8 px (P-F3, aprobada) | 2.5.8 (supera) |
| Nombre accesible = texto visible | "+ Agregar" → "Agregar categoría de ingreso" (contiene el visible) | 2.5.3 |
| Diálogos de formulario | Foco inicial en el primer campo; Esc cierra (salvo mientras envía); el foco vuelve al disparador; errores de campo con `aria-describedby`; error general `role="alert"`. Un envío bloqueado por BR-F14 queda descrito por su motivo (`submitBlockedReason`) | 2.4.3, 3.3.1 |
| Diálogos más altos que la pantalla | Todo `DialogContent` compartido (C-03, C-04) tiene `max-h-[calc(100dvh-2rem)]` y `overflow-y-auto`: a 375×812 el título y las acciones del pie se alcanzan desplazando el contenido, y con Tab desde el primer campo se llega a "Cancelar" dentro del viewport (`e2e/dialog-viewport.spec.ts`, revisión 1 de Codex del PR #79). El desplazamiento táctil se verifica a mano (T-002-F603) | 1.4.10, 2.4.11 |
| Textos sin espacios | Nombres, títulos y descripciones de diálogos y las condiciones de S-19 saltan de línea en cualquier punto (`overflow-wrap: anywhere`) y la columna de `DialogContent` no crece con su contenido (`minmax(0, 1fr)`): nunca hay scroll horizontal a 320 px (T-002-F602) | 1.4.10 |
| Contador de caracteres | En la ayuda del campo (`aria-describedby`), no en una región viva: no interrumpe al tipear | 3.3.2, 4.1.3 |
| Disclosure de archivadas | `<button aria-expanded aria-controls>`; el contenido se agrega después del botón en el orden de lectura | 4.1.2 |
| Solo lectura | Las vistas del Operador son texto (listas de definiciones), no campos deshabilitados | 1.3.1 |
| Movimiento | Sin animaciones de reordenamiento; `prefers-reduced-motion` como en 001 | 2.3.3 |

**Lo que no se garantiza solo**: axe en E2E por pantalla (T-002-F602) y la verificación manual de
T-002-F603 (teclado de punta a punta en S-13 y S-14, VoiceOver o NVDA en mover, eliminar y archivar,
incluidos dos movimientos seguidos con los ítems deshabilitados y la lista no confirmada, 320 px y zoom 200 %). Nada de 002
queda por debajo de AA a sabiendas. De los hallazgos de T-F705 de
001, T-002-F103 corrige el 1, el 2 y el 3 (P-F2) y el 5 en Ajustes (P-F3); el 4 (enlaces sueltos de
17–18 px en pantallas de 001) queda para el rediseño, y las pantallas nuevas no lo repiten.

---

## 19. Sistema visual: qué se diseña ahora y qué deja el rediseño

### 19.1 Separación

| Ahora (comportamiento, no cambia con el rediseño) | El rediseño (aspecto, sin tocar la lógica) |
|---|---|
| Estructura de cada pantalla, orden de lectura, jerarquía de encabezados | Disposición visual, densidad, tarjetas vs. filas |
| Textos, estados y mensajes | Tipografía, pesos, tamaños de texto |
| Foco, teclado, regiones vivas, roles | Colores reales de cada token (incluidos los de etapa) |
| Mínimos: objetivos ≥ 44 px separados ≥ 8 px en listas, contraste AA (texto 4,5:1; muestras y bordes 3:1) | Íconos, sombras, radios, espaciados por encima de los mínimos |
| Qué componentes se usan (`RadioGroup`, `Dialog`, `DropdownMenu`, `FormAlert`…) | Cómo se ven esos componentes (se cambian en `components/ui/` y en los tokens) |

Ninguna pantalla nueva usa clases de la paleta de Tailwind (`blue-600`): solo tokens (INV-F23 de 001).
No se invierte en decisiones solo estéticas: los wireframes usan los tokens y componentes existentes.

### 19.2 Tokens nuevos: colores de etapa

El contrato guarda **tokens**, no colores (plan DD-7). La UI asigna a cada token una variable CSS
propia, así el rediseño los cambia sin migrar datos. Valores provisorios (los del rediseño los
reemplazan), elegidos para ≥ 3:1 sobre `--card` (#FFFFFF), a verificar con herramienta en T-002-F603:

| Token del contrato | Variable | Valor provisorio | Nombre en la UI | Contraste aprox. sobre blanco |
|---|---|---|---|---|
| `gray` | `--stage-gray` | `#4B5563` | Gris | 7,6:1 |
| `blue` | `--stage-blue` | `#2563EB` | Azul | 5,2:1 |
| `teal` | `--stage-teal` | `#0D9488` | Verde azulado | 3,7:1 |
| `green` | `--stage-green` | `#16A34A` | Verde | 3,3:1 |
| `yellow` | `--stage-yellow` | `#A16207` | Amarillo | 4,9:1 |
| `orange` | `--stage-orange` | `#EA580C` | Naranja | 3,6:1 |
| `red` | `--stage-red` | `#DC2626` | Rojo | 4,8:1 |
| `purple` | `--stage-purple` | `#9333EA` | Violeta | 5,4:1 |

Se exponen como colores de Tailwind (`bg-stage-blue`), como `--success`; el mapa
`Record<StageColor, …>` en `stages/labels.ts` hace que un token nuevo del contrato no compile sin su
color y su nombre. `colorTokens.test.ts` (001) los incluye.

---

## 20. Estructura de carpetas (lo que se agrega)

```text
web/
├── redocly.yaml                         # + entrada '002'
└── src/
    ├── api/
    │   ├── generated/002.ts             # derivado (no se edita)
    │   ├── labels.ts                    # labelsQuery, useLabels, useTerminology (compartida, §9)
    │   ├── errorMessages.ts             # + name_taken, contextos y FieldScope (§13)
    │   ├── listConfirmation.ts          # isListUnconfirmed, useListUnconfirmed (DD-F16)
    │   ├── queryKeys.ts                 # + settings.*
    │   ├── schema.ts                    # paths = Paths001 & Paths002
    │   └── types.ts                     # + alias de 002 y Money
    ├── app/
    │   ├── router.tsx                   # rutas de §6.1
    │   ├── guards/routeGuards.tsx       # precarga de nombres en GuardedSession
    │   ├── AppShell.tsx                 # <main> espera los nombres
    │   └── SettingsPage.tsx             # sección Configuración con SettingsLinkList
    ├── components/
    │   ├── SettingsLinkList.tsx, FormDialog.tsx, BlockedActionDialog.tsx,
    │   │   ArchivedSection.tsx, ReadOnlyNotice.tsx
    │   └── ui/dialog.tsx, ui/textarea.tsx   # CLI de shadcn (dialog.tsx con overrides, §16.1)
    ├── features/configuration/          # configuración por empresa (spec 002)
    │   ├── usePendingFocus.ts           # destino de foco pendiente de S-14 y S-15 (§14.3, DD-F17)
    │   ├── stages/                      # StagesPage, pipeline.ts, labels.ts, api.ts, components/
    │   ├── categories/                  # CategoriesPage, rules.ts, labels.ts, api.ts, components/
    │   ├── catalog/                     # CatalogPage, CatalogItemNewPage, CatalogItemEditPage, schemas.ts, labels.ts, api.ts, components/
    │   ├── labels/                      # LabelsPage, schemas.ts, api.ts, components/
    │   └── quoteDefaults/               # QuoteDefaultsPage, schemas.ts, api.ts
    ├── lib/
    │   ├── terminology.ts               # §9.2 (puro)
    │   ├── money.ts                     # ADR-023 (puro)
    │   ├── textLength.ts                # countCodePoints
    │   └── removalFocus.ts              # INV-F6
    └── test/
        ├── configuration.ts             # handlers MSW y fixtures de 002 (datos ficticios, tipos generados)
        └── terminologyLiterals.test.ts  # INV-F1
```

Las subcarpetas de `features/configuration/` usan los recursos del contrato (etapas, categorías,
catálogo, nombres, condiciones). Cuando 004, 005 o 006 necesiten una query o un componente de acá,
se mueve a `api/` o `components/` (P-F19 de 001). `test/msw/handlers.ts` suma el `GET
/settings/labels` por defecto (los nombres de la plantilla): sin él, cada test que monta el shell
fallaría con `onUnhandledRequest: 'error'`.

---

## 21. Performance

- **Code splitting**: un chunk por pantalla (S-13 a S-19). `Dialog` de Radix ya entra con el shell
  (dependencia de `AlertDialog`, §23 de 001); `RadioGroup` ya existe (registro). Ninguna dependencia
  nueva. NFR-F1 lo mide.
- **Arranque**: la lectura de nombres sale en paralelo con el chunk del shell (§9.3); NFR-F2 mide que
  el LCP de `/` siga en presupuesto. Si no entra, la salida es no esperar en `/` (el panel no usa
  nombres en 002) y esperar solo en las pantallas que los usan (RF-1). El colector de CI mide además `/` con sesión
  iniciada (T-002-F604): sin sesión, `/` redirige a `/login` y no ejercita la espera.
- **Listas**: sin virtualización ni paginación hasta los volúmenes de S-1 (NFR-F6). La lista del
  catálogo es la única que puede llegar a 1.000 filas. T-002-F604 midió que no cumple NFR-F6: 780 ms
  de render tras la respuesta con CPU 4x, casi todo en montar las filas. Por decisión del usuario
  (2026-12-04), se aplica DD-F18 por pasos, sin cambio visible y midiendo cada paso. Paso 1: traza de
  diagnóstico y un formateador de moneda reutilizado (INV-F14). Paso 2: el nombre de la fila como
  enlace nativo con un solo manejador para la lista; entra solo si la traza del paso 1 lo justifica
  con el criterio de DD-F18. El reporte de T-002-F604 dice qué pasos se aplicaron. Si después de esos
  pasos sigue arriba de 500 ms, el riesgo queda aceptado (RF-8) y lo retoma 005 junto con la
  búsqueda, que decide entre paginar y virtualizar. `content-visibility` está descartado (DD-F18,
  alternativa a).
- **Sin memoización por reflejo**: lo que mide NFR-F6 es el primer montaje, y `React.memo` o
  `useMemo` no lo cambian. El re-render de 1.000 filas al restaurar (RF-13) no se midió; si molesta,
  `React.memo` en `CatalogListItem` es la salida.
- **Sin trabajo extra en el render**: `terminologyFrom` se memoiza por referencia de `Labels` (la
  caché devuelve el mismo objeto entre renders). `formatMoney` reutiliza un `Intl.NumberFormat` por
  moneda (DD-F18).

---

## 22. Decisiones locales (`DD-F`)

| ID | Decisión | Por qué | Descartado | Trade-off |
|---|---|---|---|---|
| **DD-F1** | Las cinco pantallas de lectura van fuera de `RequirePermission` y muestran solo lectura sin `settings.manage` (BR-F1, INV-F8); S-16 y S-17 van dentro | FR-008: el Operador lee la configuración; "Sin permiso" sería falso | (a) Todo detrás de `RequirePermission` (el Operador no podría consultar el catálogo ni las etapas); (b) campos deshabilitados para el Operador (se ven como un formulario roto y el lector anuncia "atenuado" en cada campo) | Cada pantalla tiene dos vistas (edición y lectura) |
| **DD-F2** | Nombres personalizados: precarga en `GuardedSession` y `<main>` del shell espera la lectura; si falla, nombres por defecto (ADR-030, §9.3) | Evita el parpadeo "Proyectos → Obras"; la app nunca se bloquea por un dato cosmético | (a) No esperar y usar los nombres por defecto mientras carga (parpadeo); (b) bloquear con error (app inutilizable por un dato cosmético); (c) pedirlos dentro de `/me` (cambio de contrato de 001 para un dato de 002); (d) copiarlos a un Context (INV-F01 de 001) | Una lectura más al arrancar, en paralelo; si el LCP de `/` se pasa, RF-1 |
| **DD-F3** | Terminología con una función pura y un hook: artículos, contracciones y minúscula de mitad de frase resueltos en `lib/terminology.ts`; los textos siguen en los componentes (ADR-030) | Un solo lugar para concordancia; API chica para 003 a 010 | Librería de i18n con ICU `select`; frases armadas por el servidor; campo extra de minúscula (ver ADR-030) | La regla de minúsculas falla con un nombre propio de una palabra |
| **DD-F4** | Reordenar etapas con "Subir", "Bajar" y "Mover a otra posición…" del menú de cada fila; sin arrastre en 002 (P-F1, aprobada) | Accesible con teclado y lector sin trabajo extra; cubre listas de hasta ~30; el contrato mueve de a una (plan DD-18) | (a) Arrastrar con una librería (`@dnd-kit` u otra): dependencia nueva y su accesibilidad hay que verificarla; (b) arrastre nativo HTML5 (no funciona con el tacto en iOS sin código extra); (c) botones "Subir/Bajar" visibles en cada fila (en 375 px dejan poco lugar al nombre: tres objetivos de 44 px por fila) | Reordenar mucho es más lento que arrastrar; un toque más (abrir el menú). Si se quiere arrastre, lo evalúa el rediseño |
| **DD-F5** | Las reglas del pipeline se replican en `pipeline.ts` y se evalúan **antes** de enviar; una acción que las rompe abre C-05 o marca el campo (BR-F3) | El usuario entiende el motivo exacto y qué hacer; el contrato no dice qué regla rompió el `409` (§13.2) | (a) Enviar y explicar el `409` (texto genérico, el usuario no sabe qué hacer); (b) deshabilitar las acciones con el motivo en el menú (el motivo largo desborda el menú a 375 px, hallazgo 3 de T-F705 de 001); (c) pedir al backend un código por regla (más códigos para lo que la UI ya sabe) | Dos implementaciones de la regla: INV-F4 las ata a la misma tabla |
| **DD-F6** | Altas y edición de etapas y categorías en diálogos de la misma pantalla; ítems del catálogo en páginas (S-16, S-17); los diálogos no piden confirmación al descartar | Formularios de 1 a 4 campos: un diálogo mantiene la lista a la vista y no hace falta `GET` por id (el contrato no lo tiene para etapas ni categorías). El ítem tiene 6 campos, se puede recargar (`GET` por id) y merece el aviso de cambios sin guardar | (a) Páginas para todo (como Invitar en 001, DD-F6 de 001: sin `GET` por id habría que leer de la lista y la recarga dependería de ella); (b) edición en línea en la fila (más estados por fila, peor en el celular) | Perder lo escrito en un diálogo con Atrás (≤ 4 campos) |
| **DD-F7** | Una sola lectura por lista con `include_archived=true`; la pantalla separa activas y archivadas | Una clave de caché, una invalidación, sin un segundo request al abrir "Archivadas" | (a) Dos queries (activas y archivadas): dos invalidaciones por acción; (b) filtrar por tipo en el servidor (`?type=`): dos lecturas para una pantalla | Se trae lo archivado aunque no se mire (volumen chico, S-1) |
| **DD-F8** | `parseMoneyInput` en formato es-AR con una excepción: un solo punto seguido de 1 o 2 dígitos y sin coma es decimal (§17.2). `formatMoney` con el código ISO ("ARS 4.500,00", "USD 4.500,00") | Teclados numéricos que solo ofrecen punto; el código evita la ambigüedad de "$" entre pesos y dólares en Argentina (constitución: nunca confundir monedas) | (a) Solo coma (rechaza "4500.50" de un teclado sin coma); (b) aceptar punto o coma como decimal según la posición (ambigüedad "1.500"); (c) "$" y "US$" (el "$" se lee como pesos y como dólares) | "1.50" es 1,50 y no 150: documentado y probado |
| **DD-F9** | Archivar categorías e ítems sin confirmación; el toast dice dónde quedaron. Sin "Deshacer" en el toast | Es reversible (spec); confirmar algo reversible agrega un paso | (a) Confirmación (un toque más sin protección real); (b) "Deshacer" en el toast (los toasts desaparecen: con teclado o lector puede no alcanzarse a tiempo, WCAG 2.2.1) | Un archivado por error se restaura desde "Archivadas" |
| **DD-F10** | Escrituras de etapas en una cola (`STAGE_CHANGES_SCOPE`) y cancelación de lecturas antes de escribir (INV-F3), como DD-F33 de 001 | Mover y crear cambian posiciones de otras etapas: una respuesta vieja no debe pisar una lista nueva | (a) Sin cola (respuestas fuera de orden); (b) actualización optimista (el servidor puede rechazar por las reglas y habría que revertir) | Un segundo movimiento espera al primero ("Moviendo…" desde el toque). La cola ordena respuestas pero no conserva la intención de un movimiento calculado sobre una lista vieja: eso lo resuelve DD-F14 |
| **DD-F11** | `fieldErrorMessage` con un `scope` opcional (§13.3) y nombres de campo iguales a las rutas del contrato (`reference_price.amount_cents` guarda el texto del importe) | Las llamadas de 001 no cambian; los `422` se aplican directo | (a) Una función de mensajes por formulario (repite las reglas comunes); (b) un mapa de alias de campos (otra pieza para algo que React Hook Form ya resuelve con rutas) | Un campo de formulario que no tiene el tipo del contrato (texto en `amount_cents`), comentado en el esquema |
| **DD-F12** | `SettingsLinkList` compartido para S-08: todas las secciones de Ajustes con el mismo patrón de enlaces, ≥ 44 px y separados ≥ 8 px (P-F3, aprobada) | Un solo lugar para el tamaño y la separación de los objetivos | (a) Agregar la sección nueva con su propio patrón (dos patrones en la misma pantalla); (b) relajar NFR-F07 de 001 a lo que pide WCAG 2.5.8 (P-F3, opción descartada) | Toca la sección "Tu empresa" de 001 (solo su estructura de lista) |
| **DD-F13** | Las correcciones de los hallazgos 1, 2 y 3 de T-F705 de 001 se hacen en los componentes compartidos dentro de T-002-F103 (P-F2, aprobada): el radio no hereda el mínimo de 44 px (su objetivo es la tarjeta), los enlaces con aspecto de botón miden 44 px y el menú de acciones no pasa del ancho disponible | Las pantallas nuevas usan esos mismos componentes; corregirlos en un solo lugar no repite el defecto y arregla también las pantallas de 001 | (a) Variantes propias solo para 002 (dos versiones de cada componente hasta el rediseño); (b) dejarlo para el rediseño (las pantallas nuevas repetirían los defectos) | Cambia pantallas de 001 sin que sea su spec: T-002-F103 suma aserciones E2E sobre ellas (RF-7) |
| **DD-F14** | *(Revisión 1 de Codex del PR #49, 2026-10-26)* **Ninguna posición se calcula sobre una lista que todavía va a cambiar.** Mientras hay una escritura de etapas pendiente (`useStageWritePending()`, sobre `STAGE_MUTATION_KEY`), "Subir", "Bajar" y "Mover a otra posición…" de todas las filas y el envío de "Nueva etapa" quedan deshabilitados; vuelven cuando la respuesta (o la relectura que la mutación espera) ya está en la lista. "Editar" y "Eliminar" siguen disponibles: usan el id y esperan en la cola. Los disparadores de los menús no se deshabilitan (el foco no se pierde); la región viva dice "Moviendo «{nombre}»…" al empezar y el resultado al terminar (BR-F14, INV-F11) | Con A, B, C y D, "Subir" en D manda la posición 3; si antes de la respuesta se pulsa "Subir" en C, se calculaba la posición 2 con la lista vieja y, en serie, C saltaba dos lugares. La cola (DD-F10) evita que una respuesta vieja pise a una nueva, pero no puede saber qué quiso decir una posición absoluta calculada antes. Deshabilitar es lo más simple y robusto: no hay intenciones guardadas, ni un segundo chequeo de las reglas del pipeline al ejecutar, ni una explicación C-05 que aparezca tarde; la espera dura una respuesta del servidor (NFR-F7: el servidor responde en < 100 ms p95, plan §13) | (b) Encolar acciones relativas ("subir una") y recalcular la posición con la lista confirmada al ejecutarlas: reordenar rápido sería más fluido, pero cada acción encolada necesita volver a evaluar las reglas del pipeline al salir, mostrar C-05 o un error después de que el usuario ya siguió con otra cosa, y anunciar varios resultados seguidos; "Mover a…" con una posición elegida sobre la lista vieja tendría el mismo problema. (c) Actualización optimista de la lista (el servidor puede rechazar por las reglas y habría que revertir varias). (d) Deshabilitar los disparadores de los menús (el foco quedaría sobre un botón deshabilitado y algunos navegadores lo pierden) | Reordenar rápido pide esperar una respuesta entre movimiento y movimiento; dos ítems deshabilitados sin motivo escrito en el menú durante ese lapso (lo dice la región viva; S-F6). No cambia P-F1: el reordenamiento sigue por menú, sin arrastre. DD-F15 extiende la regla a la lista que una lectura fallida dejó sin confirmar |
| **DD-F15** | *(Revisión 2 de Codex del PR #79, 2026-12-01; opción "Lista no confirmada", elegida por el usuario)* **Ninguna acción que depende del orden usa una lista que una lectura no confirmó.** La lista no está confirmada si `['settings','stages']` tiene datos y `state.isInvalidated` (§11.3); la condición vive en un solo lugar (`isStageListUnconfirmed`, `useStageListUnconfirmed()`). Mientras tanto: aviso N con "Reintentar"; "Subir", "Bajar", "Mover a otra posición…", "Eliminar" y el envío de "Nueva etapa" y de "Mover" deshabilitados; crear, mover y eliminar que salen de la cola fallan sin request (`StageListUnconfirmedError`); editar sigue, pero su respuesta no se escribe sobre la lista sin confirmar: se relee (INV-F12). La respuesta de mover (lista completa) sí confirma (BR-F15, INV-F6, INV-F11) | `invalidateQueries` espera la lectura pero no rechaza si falla, y TanStack Query conserva los datos: con el `POST` confirmado y el `GET` fallido, la pantalla seguía con la lista vieja y "Eliminar" elegía el foco (y "Subir" la posición) sobre ella. Con la query inactiva, la invalidación ni siquiera lee. `isInvalidated` dice exactamente "no hubo una lectura buena desde la última invalidación o lectura fallida", es parte del estado público de la query (`getQueryState`) y cubre con una sola condición los tres caminos: lectura fallida, invalidación sin lectura y pausa sin red. Bloquear también "Eliminar" (no solo arreglar el foco) evita que BR-F3 evalúe `afterDelete` sobre la lista vieja | (a) Que el servidor devuelva el orden (lista completa en `POST /stages` y en `DELETE`): cambio de contrato para un caso de red, y no cubre el refetch fallido sin escritura. (b) Que la mutación falle si falla la relectura (`throwOnError`): la escritura **sí** se hizo; decir que falló invita a repetirla (un `name_taken` o una etapa de más) y la lista sigue vieja. (c) Mantener la mutación pendiente y reintentar la lectura hasta que funcione: sin red, la cola y la pantalla quedan trabadas sin una salida visible. (d) Aplicar la escritura a la caché en el cliente (insertar la nueva, quitar la eliminada): replica el ordenamiento del servidor y no ve los cambios de otro Administrador. (e) Arreglar solo el foco del `DELETE` (lo mínimo del hallazgo): "Subir", "Bajar", "Mover a…" y la posición de "Nueva etapa" seguirían calculándose sobre la lista vieja (rompe INV-F11). (f) Usar `isStale` o `isRefetchError` del observer: `isStale` es verdadero cada 30 s (`staleTime`) y bloquearía sin motivo; `isRefetchError` no ve la invalidación sin lectura ni la pausa sin red | Un estado más en S-13, con su aviso y su "Reintentar". Con una red inestable, reordenar y eliminar quedan bloqueados hasta una lectura buena (los destraban el reintento automático de la query, el refetch al reconectar o al enfocar y "Reintentar"; RF-10). "Eliminar" deshabilitado es la segunda excepción a "no deshabilitar sin motivo" (§18), con el motivo escrito en N. Tras editar con la lista sin confirmar, la fila muestra el cambio recién con la relectura. Depende de la semántica de `isInvalidated` de TanStack Query (S-F8, matriz §27) |
| **DD-F16** | *(Durante T-002-F302, 2026-12-01; "solución mínima", elegida por el usuario)* **S-14 no decide nada con una lista de categorías que una lectura no confirmó, y no agrega texto visible.** (1) La condición de DD-F15 se define una sola vez, por clave de query, en `api/listConfirmation.ts` (`isListUnconfirmed(client, queryKey)` y `useListUnconfirmed(queryKey)`); `isStageListUnconfirmed` y `useStageListUnconfirmed()` pasan a aplicarla a `['settings','stages']`, sin cambiar firma ni comportamiento. (2) Con la lista no confirmada, el chequeo de nombre repetido no bloquea: sale el request y decide el `409 name_taken` (BR-F16). (3) El destino del foco tras archivar o restaurar se elige con la primera lista confirmada desde la respuesta; si la relectura falla, el foco se queda en el `[⋮]` de la fila, que sigue a la vista (INV-F6, INV-F13). (4) Las cuatro mutaciones de categorías esperan su `invalidateQueries` | Las escrituras de categorías terminan en `invalidateQueries`, que no rechaza si la lectura falla (§11.3): la lista vieja sigue a la vista con `isInvalidated`. Sobre esa lista, «Combustible» archivada seguía contando como activa y bloqueaba sin request un alta que el servidor acepta (escenario A), y la vecina de una fila archivada podía ser otra ya archivada, cuya fila desaparecía con el foco adentro (escenario B, rompía INV-F6). En categorías nada depende de posiciones (el orden lo decide el servidor y no se envía): no hace falta bloquear acciones como en S-13; alcanza con no usar la lista vieja para las dos decisiones que la usan. **Compartir la condición**: codifica una semántica de TanStack Query (S-F8), que es la parte frágil; con una sola definición y una sola tabla de tests (`api/listConfirmation.test.ts`), hay un solo lugar que revisar al subir de versión. Ya la usan dos listas, y el catálogo (T-002-F402) archiva y restaura con el mismo patrón. Va en `api/` porque lee la `QueryCache` (`lib/` es puro). **Esperar la relectura**: la fila sigue con su operación pendiente hasta que la lista nueva está en pantalla, sin un momento en que la categoría archivada se vea activa y libre, y con la lectura buena el destino del foco se resuelve en cuanto se pinta, como en etapas | (a) El aviso N con "Reintentar" y acciones bloqueadas, como DD-F15: lo descartó el usuario (agrega texto visible en una pantalla donde nada depende de posiciones). (b) Duplicar la condición en `categories/api.ts`: dos definiciones de la misma semántica de TanStack Query que pueden divergir y dos lugares que revisar en la matriz §27. (c) No chequear nunca el repetido en el cliente: se pierde el error inmediato con la lista confirmada, que es el caso común. (d) Elegir el destino al mandar la acción, como el `onSend` de etapas: en categorías no hay una cola que asegure una lista confirmada al enviar, y la lista vieja puede tener vecinas ya archivadas (escenario B). (e) Aplicar la escritura a la caché, moviendo la fila a Archivadas en el cliente: `setQueryData` confirma la lista (§11.3) con un dato armado en el cliente y replica el orden del servidor. (f) Que la mutación falle si falla la relectura: la escritura se hizo (DD-F15, alternativa b) | Con la relectura fallida, S-14 muestra la lista vieja sin decirlo: la categoría archivada sigue entre las activas, aunque el toast diga que está en Archivadas, hasta una lectura buena (RF-11). Con la lista no confirmada, un nombre repetido de verdad cuesta un request, y el error llega del servidor (mismo texto, en el campo). Toca `stages/api.ts` desde la rama de categorías, sin cambiar su comportamiento: lo cubren los tests de T-002-F202. "Agregando…" y las operaciones pendientes de fila duran una lectura más |
| **DD-F17** | *(Antes de T-002-F402, 2026-12-02; decisión del usuario: extender INV-F13 al catálogo con el criterio de DD-F16, sin texto visible nuevo)* **S-15 y S-17 no deciden nada con una lista de ítems que una lectura no confirmó.** (1) La condición es la de DD-F16 sobre `['settings','catalog-items']` (`isListUnconfirmed`, `useListUnconfirmed`). (2) Las cuatro mutaciones del catálogo escriben la respuesta en `catalogItem(id)` y esperan `invalidateQueries(catalogItems)` con la clave exacta (§11.3). (3) El destino del foco tras "Restaurar" en S-15 se elige con la primera lista confirmada desde la respuesta, con el algoritmo de §14.3. Ese algoritmo pasa a un hook compartido (`usePendingFocus`, §16.4) en lugar de copiarse. Si la relectura falla, el foco espera en "Restaurar". (4) Los botones que tienen el foco mientras su acción espera ("Restaurar" de S-15; "Archivar ítem" y "Restaurar" de S-17) muestran su texto de progreso y quedan `aria-disabled`, no `disabled`. Para quien mira, BR-F12 no cambia: no se activan y se ven igual. (5) S-17 se siembra con el ítem de la lista solo con la lista confirmada; si no, lo lee. (6) La base del `PATCH` mínimo es el ítem con el que se inició o se reinició el formulario (INV-F9). No hay aviso ni acción bloqueada | Es el mismo hueco que DD-F16, en S-15. "Restaurar" quita la tarjeta de Archivados, y con la relectura fallida la lista vieja todavía la muestra. Dos restauraciones seguidas con la relectura caída mandaban el foco, elegido sobre esa lista, a una tarjeta que desaparecía con la lista nueva, y el foco quedaba en `<body>` (rompe INV-F6). El nombre repetido no aplica (P-9 permite nombres iguales), y archivar se hace desde S-17, donde nada desaparece. **`aria-disabled`**: en S-14, el `[⋮]` nunca se deshabilita y espera con el foco. En S-15 no hay menú: el botón de la acción es el que tiene el foco, y un `disabled` se lo quita, porque el navegador lo manda a `<body>`, como pasa con "Reintentar" en S-13. Eso pasa justo cuando la lista no confirmada lo necesita ahí. **Sembrado**: con la lista no confirmada, el ítem de la lista puede ser anterior a una escritura de esta misma pestaña, cuando la entrada del ítem ya salió de la caché (`gcTime`, 5 minutos por defecto). Por ejemplo: archivar en S-17, volver a S-15 con la lectura fallida y abrir el ítem más tarde. S-17 mostraría un precio viejo o un ítem archivado como activo, con "Archivar ítem". Leerlo cuesta un *skeleton* que ya existe para la entrada directa. **Base del `PATCH`**: medir contra lo que muestra el formulario solo manda lo que la persona tocó. Medir contra una lectura más nueva manda los campos no tocados con su valor viejo. **Clave exacta**: la entrada del ítem ya tiene la respuesta del servidor. Invalidar por prefijo la releería, y con S-17 montada "Guardando…" duraría una lectura más | (a) El aviso N con "Reintentar" y "Restaurar" deshabilitado, como DD-F15: lo descartó el usuario en DD-F16 (texto visible nuevo). (b) `disabled` en "Restaurar", y devolver el foco con `useFocusHandoff` cuando el botón vuelve a habilitarse o desaparece: el foco pasa por `<body>` durante toda la espera, y serían dos mecanismos coordinados para el mismo destino. (c) Mover el foco a "Ver archivados (n)" mientras espera: se lo quita a la persona sin que lo elija y lo pone en un control que no tiene que ver con la acción. (d) Elegir el destino al mandar la acción: es el defecto (escenario B de DD-F16). (e) Copiar el algoritmo de `CategoriesPage` en `CatalogPage`: dos copias que pueden divergir. (f) Sembrar siempre y releer el ítem en segundo plano (`initialDataUpdatedAt`): el formulario mostraría los valores viejos hasta la lectura, y después o se reinicia (pierde lo escrito) o se queda con los viejos. (g) Calcular el `PATCH` contra la última lectura del ítem: un campo no tocado viajaría con el valor viejo del formulario y pisaría el nuevo | Con la relectura fallida, S-15 muestra la lista vieja sin aviso (RF-12). "Restaurar" sigue siendo enfocable mientras espera: el Tab se detiene en un botón que no hace nada y que se anuncia como no disponible. Con la lista no confirmada, S-17 pasa por el *skeleton* aunque la lista tenga el ítem. Hace falta un estilo para `aria-disabled` en el botón, con el aspecto de `disabled`. La extracción del hook toca `CategoriesPage` desde la rama del catálogo, sin cambiar su comportamiento: lo cubren los tests de T-002-F302 |
| **DD-F18** | *(T-002-F604, 2026-12-04; decisiones del usuario: "optimizar el render" sin cambio visible, por pasos y con traza; si no alcanza, riesgo aceptado hasta 005)* **Ninguna fila de S-15 hace trabajo que no se ve, y cada paso se justifica con una medición.** **Paso 1 (siempre).** Primero, una traza de diagnóstico (S-F9). Después, `formatMoney` crea un `Intl.NumberFormat` por moneda la primera vez que formatea esa moneda, y lo reutiliza: mismas opciones, mismo texto (INV-F5 sin cambios, INV-F14). Al final, otra medición de NFR-F6 con `render-catalogo.mjs` y otra traza. **Paso 2 (condicional).** El nombre de la fila (Administrador, en activos y en archivados) pasa a ser un `<a href="/settings/catalog/{id}">` nativo, con las mismas clases y el mismo texto. Su clic lo atiende un solo manejador estable para toda la lista, `useListLinkNavigation(): (event: React.MouseEvent<HTMLAnchorElement>) => void`. Ante una activación simple (botón principal; sin Ctrl, Meta, Shift ni Alt; sin `download`; `target` vacío o `_self`; sin `defaultPrevented`), el manejador navega dentro de la SPA al `href`, como `Link`. Cualquier otra activación queda para el navegador. Una regla de ESLint impide volver a poner `Link` en la fila (INV-F15). **Cuándo se aplica el paso 2.** Se toman tres valores: R1, el p75 del render tras la respuesta con 4x medido después del paso 1; W, la duración de esa misma ventana en la traza del paso 1; y L, el tiempo total que esa traza atribuye en la ventana al `Link` de React Router (su render con los *hooks* que llama, sus efectos y su `ref`). El paso 2 entra solo si se cumplen las tres condiciones: **R1 > 500 ms**, **R1 × L / W ≥ 50 ms** y **R1 × (1 − L / W) ≤ 500 ms**. Si no se cumplen, no entran ni el patrón, ni la regla, ni INV-F15, y el reporte deja escritos los números. **En ningún paso cambia nada más**: ni la estructura de la tarjeta, ni los textos, el orden, los objetivos o el foco. Tampoco `usePendingFocus`, `restoreRef` ni Archivados: INV-F6 e INV-F13 no se tocan | T-002-F604 midió 780 ms de render tras la respuesta con CPU 4x (≈ 0,78 ms por fila) y ~170 ms sin throttling; la red tarda ~25 ms. La tarea larga más larga (~390 ms con 4x) es el render y el *commit* de React, que no se cortan. El JavaScript es entonces más o menos la mitad del tiempo; la otra mitad es estilo, *layout* y pintado. Dentro del JavaScript hay dos costos por fila que no se ven. (a) `formatMoney` construía un `Intl.NumberFormat` por llamada: 800 en el *fixture*, con precio en 4 de cada 5 ítems. Construirlo es mucho más caro que formatear, y el resultado es el mismo para cada moneda. Estimado en 0,06 a 0,15 ms por fila con 4x, lo que deja R1 entre ~650 y ~720 ms: es casi seguro que el paso 1 solo no llega. Va primero porque no tiene costo de diseño. (b) Cada `Link` de React Router 8.5.3 monta ~20 *hooks* y un `ref` combinado: dos resoluciones de la ruta con `JSON.stringify` de los *matches*, `useNavigate`, el *prefetch* con dos `useState` y dos efectos aunque esté en `none`, y un efecto de *layout*. En 1.000 filas son 1.000 efectos de *layout* y 2.000 pasivos, para un enlace que en el DOM es un `<a href>`. Estimado en 0,08 a 0,15 ms por fila, lo que dejaría el render entre ~500 y ~640 ms (S-F9). **Por qué ese criterio.** L / W es una fracción de la ventana: aplicada a R1, que se midió sin trazar, descuenta lo que la traza agrega al JavaScript. El mínimo de 50 ms es el doble de la dispersión entre corridas: con 4x, dentro de la app, las 10 corridas dieron entre 739 y 790 ms. Una ganancia menor no se distingue del ruido. La proyección ≤ 500 ms pide que el patrón nuevo cumpla el objetivo. Si solo lo acerca, el riesgo se acepta igual (RF-8), y un patrón nuevo que no cambia el veredicto no paga lo que cuesta mantenerlo | (a) `content-visibility: auto` con `contain-intrinsic-block-size` en las tarjetas. Es lo único que ataca la otra mitad: el estilo y el *layout* de las tarjetas fuera de pantalla. Pero cambia la interacción en parte del piso de NFR-F02 de 001. Safari anterior a 26.0 no encuentra con "Buscar en la página" el texto de las tarjetas salteadas (bug 283846 de WebKit, corregido en Safari 26.0), y hasta 005 esa búsqueda es la única forma de encontrar un ítem entre 1.000. El alto estimado de las tarjetas que nunca se pintaron cambia la barra de desplazamiento y, sin *scroll anchoring*, puede mover el contenido al subir. Y VoiceOver tuvo errores con `content-visibility` (bug 292380). Lo descartó el usuario el 2026-12-04. (b) `React.memo` o `useMemo` en la fila: no cambian el primer montaje, que es lo que mide NFR-F6. Sirven para el re-render (RF-13), que no se midió. (c) Montar las filas en tandas (`startTransition`, `requestIdleCallback`, de a 100). Durante unos cuadros la lista está incompleta, y "Buscar en la página" y el lector no encuentran lo que falta. Además, un destino de foco de §14.4 puede caer en una fila sin montar. Es un cambio visible y de accesibilidad. (d) Paginar o virtualizar: cambian la interacción. El usuario no quiere paginar ahora; lo decide 005 con la búsqueda (RF-8). (e) Quitar el contenedor `flex` de las tarjetas sin botón: ahorra una caja por fila, pero la ganancia es chica y no está medida, y cambia la estructura que comparten activas y archivadas. (f) Montar perezoso el menú de acciones: las filas de S-15 no tienen menú. Solo los archivados tienen "Restaurar", y van plegados con `hidden`, sin pintarse. (g) Un `Link` memoizado o un componente propio que envuelva a `Link`: monta los mismos *hooks*. (h) Aplicar los dos pasos juntos, sin traza: el usuario prefirió que el patrón nuevo entre solo si la medición muestra que hace falta. (i) Decidir el paso 2 con una rama experimental medida, en lugar de con la traza: es el respaldo si la traza no muestra los nombres originales (S-F9), no el criterio principal | Paso 1: nada visible; un estado de módulo acotado a un formateador por moneda. Paso 2, si entra: un patrón nuevo, acotado a S-15, que replica la regla de clic de `Link` (no es API pública de React Router) y asume que el router no tiene `basename` (§27). Cuesta dos mediciones y dos trazas en lugar de una. Ningún paso toca el estilo, el *layout* ni el pintado: NFR-F6 puede quedar incumplido, con el riesgo aceptado hasta 005 (RF-8) |

---

## 23. Supuestos (`S-F`)

| ID | Supuesto | Si es falso |
|---|---|---|
| S-F1 | openapi-typescript resuelve los `$ref` del contrato de 002 hacia el de 001 (validado en F0 de 001 con un contrato de prueba, S-F1 de 001) | Respaldo de §11.4 de 001: `redocly bundle` previo |
| S-F2 | `Intl.NumberFormat('es-AR', { style: 'currency', currency, currencyDisplay: 'code' })` acepta un string decimal y da "ARS 4.500,00" con un espacio (posiblemente no separable) entre código e importe en los navegadores del piso de NFR-F02 de 001 (**a validar** en T-002-F102 con el motor de Node del CI y en E2E con Chromium y WebKit) | Los tests comparan contra el mismo `Intl` como oráculo para el símbolo y fijan solo la parte numérica |
| S-F3 | La regla del pipeline del backend es exactamente la de T-002-B301 (plan DD-5) | Si el backend cambia la tabla, INV-F4 obliga a cambiar `pipeline.ts` en el mismo PR (matriz §27) |
| S-F4 | El servidor cuenta los largos en runas (*code points*), como dice el plan (§10, DD-43 de 001) | El cliente aceptaría un texto que el servidor rechaza: `422` por campo |
| S-F5 | La regla de minúsculas de §9.2 cubre los nombres que van a usar las empresas (sustantivos comunes y siglas) | Se pide el campo de minúscula al backend (ADR-030, alternativa) |
| S-F6 | Un ítem `disabled` del `DropdownMenu` de Radix se muestra con su texto, lleva `aria-disabled` y no se activa; si el recorrido con flechas lo incluye o lo saltea depende de la librería (**a validar** en T-002-F603 con un lector de pantalla) | En los dos casos el usuario escucha "Moviendo «{nombre}»…" y los ítems vuelven al terminar; si el lector no anuncia el estado, se agrega el motivo corto "(esperá)" al texto del ítem mientras dura la espera |
| S-F7 | `useIsMutating` cuenta también las mutaciones que esperan en la cola de un `scope` (están `pending` desde el `mutate`, como en DD-F33 de 001) (**a validar** en T-002-F202) | `useStageWritePending()` se calcula con el estado de las cuatro mutaciones de la pantalla en lugar de `useIsMutating` |
| S-F8 | En TanStack Query 5.104.3, `query.state.isInvalidated` pasa a `true` con `invalidate()` (aunque la query esté inactiva y no se lea) y con una lectura que falla (acción `error`, que conserva los datos), y vuelve a `false` solo con la acción `success`: una lectura que termina bien o un `setQueryData` (`manual`). `cancelQueries` con `revert` restaura el estado de antes de la lectura. **Verificado** el 2026-12-01 leyendo `@tanstack/query-core/src/query.ts` (reducer de `#dispatch`, `setData`, `fetch`) y `queryClient.ts` (`setQueryData`, `invalidateQueries`); lo confirman los tests de T-002-F202 | Si una versión nueva cambia esta semántica, `isListUnconfirmed` (y con ella `isStageListUnconfirmed` y las condiciones de S-14, S-15 y S-17) se calcula con eventos de la `QueryCache` (marca al invalidar o al fallar, desmarca con una lectura que termina bien) y se revisan DD-F15, DD-F16 y DD-F17 (matriz §27) |
| S-F9 | (a) Lo que DD-F18 quita de cada fila es una parte grande del JavaScript del render: el `Intl.NumberFormat` en el paso 1 y el `Link` en el paso 2. Estimado en 0,06 a 0,15 ms y 0,08 a 0,15 ms por fila con 4x, respectivamente, de ~0,39 ms de JavaScript y ~0,35 ms de estilo, *layout* y pintado por fila. **A validar** con las trazas de T-002-F604. (b) Con un *build* local que agrega los *sourcemaps* (`vite build --sourcemap`, no se commitea; el código minificado es el mismo), el panel Performance de DevTools muestra los nombres originales de React Router y de `lib/money.ts`, así que se puede atribuir L (**a validar**). (c) Lighthouse 13.5.0, conectado por puerto a un Chrome con sesión, no borra las *cookies* entre corridas: en la medición con sesión de T-002-F604, las 22 corridas terminaron en `/`. La CLI con `--port` se conecta al Chrome que ya escucha en ese puerto, en lugar de lanzar otro (**a validar**) | (a) Si los números quedan lejos, el criterio de DD-F18 lo decide sin cambios: el paso 2 entra solo si llega a 500 ms, y si no, rige RF-8. (b) Respaldo: una rama experimental sin commitear con el paso 2, medida con `render-catalogo.mjs` y los mismos parámetros. L sale directo como R1 − R2, con el mismo criterio: L ≥ 50 ms y R2 ≤ 500 ms. Si no se cumple, la rama se descarta. (c) El colector usa la API de Node de Lighthouse con la misma configuración, como el script del reporte, y guarda el JSON y el HTML del informe. Si las *cookies* se borraran, la comprobación de `finalDisplayedUrl` falla y el paso lo dice |

---

## 24. Decisiones del usuario (`P-F`)

**Aprobadas por el usuario el 2026-10-26** con las opciones recomendadas ("ok sigamos con la
recomendacion"). Ya están incorporadas al cuerpo del documento.

| ID | Pregunta | Decisión aprobada | Descartado | Dónde se aplica |
|---|---|---|---|---|
| **P-F1** | ¿Reordenar etapas arrastrando? | **A**: no en 002; "Subir", "Bajar" y "Mover a otra posición…" desde el menú de la etapa. Si se quiere arrastre, lo evalúa el rediseño | B: arrastre con una librería (dependencia nueva, más tests de accesibilidad); C: decidirlo recién en el rediseño | DD-F4, §14.2, §18. DD-F14 (posterior) no la cambia: solo ordena dos movimientos seguidos |
| **P-F2** | ¿Corregir ahora, en los componentes compartidos, los hallazgos 1, 2 y 3 de T-F705 de 001 (enlaces-botón de 36 px, radios deformados por la regla de 44 px, menú que desborda a 375 px)? | **A**: sí, en el componente compartido, dentro de T-002-F103 (también arregla las pantallas de 001) | B: variantes solo para las pantallas nuevas; C: dejarlo para el rediseño | DD-F13, §18, T-002-F103 |
| **P-F3** | ¿Qué rige para la separación de objetivos en las listas nuevas (NFR-F07 de 001 frente al hallazgo 5 de T-F705)? | **A**: se mantiene NFR-F07: listas de enlaces y tarjetas con objetivos vecinos separados ≥ 8 px, también en Ajustes (`SettingsLinkList`); los menús quedan como están | B: relajar NFR-F07 a lo que pide WCAG 2.5.8 (24 px, sin separación) | NFR-F3, DD-F12, §14.1, T-002-F103 |
| **P-F4** | ¿Los datos sembrados con esas palabras (la etapa "Presupuesto", la categoría "Cobros de clientes") cambian solos al renombrar? | **A**: no: son datos que la empresa edita; S-18 lo aclara | B: renombrarlos automáticamente (una regla nueva en el backend sobre datos del usuario) | BR-F11, §14.6, ADR-030 |

---

## 25. Hallazgos para el `backend-architect`

| ID | Hallazgo | Opción recomendada | Estado |
|---|---|---|---|
| **H-1** | T-002-B202 cambia el contrato de 001 y rompe el mapa exhaustivo de errores del frontend; con `make check-all` verde como checkpoint de la Fase 2, no se podía mergear sin el frontend. | T-002-B202 nombra a **T-002-F001** como tarea de la misma rama y el checkpoint de la Fase 2 exige el typecheck del frontend | **Resuelto (2026-10-26).** Verificado en la sección Backend de `tasks.md`: T-002-B201, T-002-B202 y T-002-F001 van en una sola rama (convenciones y "Orden y dependencias" de la Fase 2); T-002-B202 dice "En la misma rama va T-002-F001"; T-002-B201 suma la fila del typecheck del frontend (`make web-check`); el punto 1 del checkpoint de la Fase 2 exige `make check-all` (`make check` del backend y `make web-check`), "incluido el typecheck y los tests del frontend" con T-002-F001. `make check` solo corre el backend ("Comandos de validación" de la sección Backend); la fila de coordinación y la trazabilidad lo nombran |
| **H-2** | El contrato no documenta las rutas con punto de `FieldError.field` que el plan sí usa (`reference_price.amount_cents`, `reference_price.currency`, `project.singular`, `customer.gender`…). La descripción de `FieldError.field` en 001 dice "nombre del campo del request (snake_case)". La UI depende de esas rutas para poner el error en su campo (§13.3) | Documentarlas en el contrato de 002 (en la descripción de `PUT /settings/labels` y de los requests del catálogo) o ampliar la descripción de `FieldError.field` en 001 ("ruta con punto para campos anidados"). Sin cambio de esquema | **Resuelto (2026-10-27)**: el contrato de 002 documenta en `info.description` la convención (ruta desde la raíz del body, unida con `.`; sin índices porque ningún body tiene arreglos) y los valores exactos de `field` en `createCatalogItem`, `updateCatalogItem` y `replaceLabels`. Sin cambio de esquema ni del contrato de 001 |

No encontré endpoints, campos ni códigos faltantes para estas pantallas. Observaciones sin acción:
`POST /stages` devuelve solo la etapa creada y `DELETE` responde `204`, así que la UI relee la lista
tras crear o eliminar (un `GET` más, aceptable); no hay versión ni `ETag` en la configuración, así
que dos Administradores simultáneos se pisan (RF-3, aceptado por el volumen y la frecuencia).

**Hallazgos de documentación** (no son del backend): el wireframe de S-07 en `ui.md` de 001 dice
"(para los presupuestos)" y el código no (§9.4); ADR-023 sigue *Proposed* aunque 001 y 002 lo
aplican.

---

## 26. Riesgos

| ID | Riesgo | Prob. | Impacto | Mitigación |
|---|---|:---:|:---:|---|
| RF-1 | La espera de nombres empeora el LCP de `/` por encima de NFR-F03 de 001 | Baja | Medio | Precarga en paralelo con el chunk del shell; medición en T-002-F604; salida: no esperar en `/` (el panel no usa nombres en 002) |
| RF-2 | `pipeline.ts` diverge de `validatePipeline` del backend | Media | Medio | INV-F4: misma tabla que T-002-B301; matriz §27 |
| RF-3 | Dos Administradores editan a la vez: el último pisa (renombre de etapa, `PUT` de nombres completo) | Baja | Bajo | Aceptado (configuración rara vez concurrente). Si aparece, pedir `If-Match` al backend |
| RF-4 | La regla de minúsculas se equivoca con algún nombre ("Fiat" → "fiat") | Baja | Bajo | Ayuda en S-18 y vista previa; salida en ADR-030 (campo de minúscula) |
| RF-5 | Los tests de 001 que montan el shell fallan por el `GET /settings/labels` no interceptado | Alta (a propósito) | Bajo | Handler por defecto en `test/msw/handlers.ts` en T-002-F501, antes de la espera del shell |
| RF-6 | Un formato de `Intl` distinto entre Node (CI) y los navegadores rompe tests de `formatMoney` | Media | Bajo | S-F2: tests con `Intl` como oráculo para el símbolo y la parte numérica fijada |
| RF-7 | Corregir componentes compartidos (P-F2, DD-F13) cambia pantallas de 001 sin que nadie lo note | Media | Bajo | T-002-F103 suma aserciones de tamaño en E2E de 001 (radios, enlaces-botón, menú a 375 px, Ajustes) |
| RF-8 | La lista del catálogo con 1.000 ítems es lenta en un Android medio | **Ocurrió**: T-002-F604 midió 780 ms de render tras la respuesta con 4x | Medio | DD-F18 por pasos, sin cambio visible y con una medición después de cada paso (decisión del usuario, 2026-12-04). Si después de los pasos aplicados sigue arriba de 500 ms, el riesgo queda aceptado hasta 005, que decide paginar o virtualizar junto con la búsqueda. `content-visibility` está descartado (DD-F18, alternativa a) |
| RF-9 | Con una red lenta, la espera de BR-F14 entre dos movimientos se nota (cada uno espera su respuesta) | Media | Bajo | "Moviendo…" desde el toque y el anuncio en la región viva; "Mover a otra posición…" resuelve en un solo pedido lo que serían varios "Subir". Si molesta en la práctica, la alternativa (b) de DD-F14 queda documentada |
| RF-10 | Con una red inestable, S-13 queda seguido en "lista no confirmada" y reordenar o eliminar se bloquea (BR-F15) | Baja | Bajo | La query reintenta sola (2 veces, §10.2 de 001) y relee al reconectar y al enfocar la pestaña (una lista invalidada está *stale*); "Reintentar" en el aviso; "Editar" sigue disponible |
| RF-11 | Con la relectura fallida, S-14 muestra la lista vieja sin aviso (DD-F16): una categoría archivada sigue entre las activas, o una renombrada sigue con el nombre viejo, aunque el toast diga lo contrario | Baja | Bajo | La query relee al enfocar la pestaña y al reconectar (una lista invalidada está *stale*) y con la próxima escritura; nada se decide con esa lista (BR-F16, INV-F13) y el servidor es la autoridad. Si molesta en la práctica, la salida es el aviso N de S-13 (DD-F16, alternativa a) |
| RF-12 | Con la relectura fallida, S-15 muestra la lista vieja sin aviso (DD-F17). El ítem restaurado sigue en Archivados con su "Restaurar": tocarlo de nuevo manda un `POST` que responde `200` sin cambios y repite el toast. "Ver archivados (n)" no cambia. Si la lectura de S-15 falla al volver de S-16 o S-17, falta el ítem nuevo, el archivado sigue entre los activos aunque el toast dijo "Lo encontrás en Archivados.", o se ve el precio de antes. Si la entrada del ítem sigue fresca en caché (`staleTime`, 30 s), S-17 la muestra sin leerla, con la lista confirmada o no: es la última que vio esta pestaña, y un cambio de otro Administrador en esos segundos no se ve hasta la próxima lectura, como en el resto de la app (revisión 1 de Codex del PR #84; el usuario decidió mantenerlo) | Baja | Bajo | Como RF-11: la query relee al enfocar la pestaña, al reconectar y con la próxima escritura. Nada se decide con esa lista (INV-F13): el foco espera una lista confirmada y S-17 lee el ítem del servidor. Archivar y restaurar son idempotentes en el contrato. Si molesta en la práctica, la salida es el aviso N de S-13 (DD-F16, alternativa a) |
| RF-13 | Con 1.000 ítems, "Restaurar" vuelve a renderizar todas las filas de S-15 antes de pintar "Restaurando…", y lo mismo cada cambio de `rowPending` o de la lista no confirmada. Con CPU 4x, puede pasar de 200 ms de INP. No se midió | Media | Bajo | DD-F18 abarata cada fila, también al re-renderizar. T-002-F604 lo puede medir sin objetivo. Si molesta, `React.memo` en `CatalogListItem` para las activas: el *structural sharing* de TanStack Query conserva la referencia de `item` |

---

## 27. Matriz de mantenimiento (documentación viva)

La actualización va **en el mismo cambio** que el código.

| Cuando cambies… | También tenés que actualizar… |
|---|---|
| Un endpoint de 002 (ruta, payload, código) | `contracts/openapi.yaml` de 002 → `npm run gen:api` → §12 + la matriz de estados de la pantalla (§14) + los handlers de `test/configuration.ts` |
| `ErrorCode`, `Money` o un enum que la UI traduce (`StageType`, `StageColor`, `CatalogUnit`, `CategoryType`, `GrammaticalGender`) | El `Record` correspondiente (no compila sin él) + §13 o §16 + §19.2 si es un color |
| La regla del pipeline en el backend (plan DD-5, T-002-B301) | `pipeline.ts` y su tabla (INV-F4) + textos de C-05 (§14.2) |
| Un largo máximo del contrato | Esquemas Zod + `FieldScope` (§13.3) + INV-F10 |
| Un texto con Proyecto, Cliente o Presupuesto | Armarlo con `useTerminology()` (INV-F1); si es una frase nueva con concordancia, `byGender` |
| La forma de `Labels` o la regla de minúsculas | `lib/terminology.ts` y su test + un ADR nuevo que reemplace a ADR-030 (*Accepted*: no se edita) + §9 |
| Una pantalla o ruta de 002 | §4, §5, §6 + `SettingsLinkList` de S-08 |
| Dónde vive una pieza de estado o una clave de caché | §11 + INV-F3 |
| Una mutación nueva de etapas o una acción que calcula posiciones | `STAGE_CHANGES_SCOPE` y `STAGE_MUTATION_KEY` (INV-F3, INV-F11) + BR-F14 + BR-F15 (si depende del orden: se bloquea con la lista no confirmada y la mutación comprueba `isStageListUnconfirmed` al salir de la cola; si escribe en la caché, INV-F12) + la cola de T-002-F202 |
| La versión de TanStack Query | Revisar DD-F10, DD-F14, INV-F3 e INV-F11 con la nota de DD-F33 de 001 sobre `cancelQueries` y S-F7 sobre `useIsMutating`; DD-F15, DD-F16, DD-F17, INV-F12, INV-F13 y S-F8 sobre `state.isInvalidated` (la tabla de §11.3 y `api/listConfirmation.test.ts`) |
| Una mutación nueva de categorías o del catálogo, o una decisión de S-14, S-15 o S-17 que usa la lista (repetidos, foco, sembrado) | La mutación espera su `invalidateQueries` (§11.3; en el catálogo, con la clave exacta); la decisión se toma solo con la lista confirmada, con `isListUnconfirmed` y nunca con otra definición de la condición (INV-F13, BR-F16, DD-F17); un destino de foco que espera la lista usa `usePendingFocus` (§16.4) + las tablas "lista de categorías no confirmada" de T-002-F302 y "lista de ítems no confirmada" de T-002-F402 |
| Un token de color de etapa | §19.2 + `colorTokens.test.ts` |
| Una feature de 003 a 010 que consume configuración | Mover la query o el componente a `api/` o `components/` (§10.1) y actualizar §20 |
| Un hallazgo de T-F705 de 001 que se corrige | `tasks.md` de 001 (estado de T-F705) + §18 de este documento |
| `formatMoney` o la fila de S-15 (`CatalogListItem`) | INV-F14: un formateador por moneda (`money.test.ts`). Si la fila suma elementos o componentes, repetir la medición de NFR-F6 con `render-catalogo.mjs` (DD-F18) |
| `collect-performance-evidence.mjs`, `validate-performance-evidence.mjs` o sus módulos auxiliares (`chrome-port.mjs`, `exit-cleanup.mjs`, `tls-issuer.mjs`, cada uno con su `*.test.mjs`) | NFR-F2 ("Cómo se mide") + T-F704 de 001 + T-002-F604. Las corridas con sesión nunca guardan trazas ni registros de protocolo, y el validador falla cerrado: no limpia la evidencia |
