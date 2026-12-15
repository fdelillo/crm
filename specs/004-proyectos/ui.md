# UI (frontend): Proyectos

**Spec**: [spec.md](spec.md) · **Fecha**: 2026-12-10 · **Autor**: frontend-architect
**Estado**: **Aprobado (2026-12-10); núcleo operativo implementado en `main` `c89a1db` (2026-12-15).** F1–F5 y la implementación automatizada de F6 están entregadas. F601 conserva acciones del recorrido del Operador sin acreditar, incluida la apertura de contenido de archivos; F602, DD-F22 de ficha/notas/archivos; F603 manual y la fila de dispositivo real de F604 siguen pendientes. El checkpoint F6 no está cerrado ni 004 completamente verificada. F7–F9 dependientes siguen sin implementar; SC-001 financiero y SC-002 abiertos. Detalle y evidencia por fila en [tasks.md §Frontend](tasks.md#frontend).
**Base del diseño**: rama `docs/004-projects-frontend-design` desde `main` `985a92c`, informada por el orquestador. **Corte de documentación viva**: `main` `c89a1db`, incluidos PR #135 (F5), #136 (F601/F602) y #137 (mediciones F604).
**Contrato canónico**: [004 v0.2.1](contracts/openapi.yaml), con referencias a 001 v0.7.0; también se consumen 002 y 003.

La spec, el plan y ADR-034 a ADR-036 ya están aprobados. Este documento conserva P-1 a P-6 y diseña su presentación; no aprueba los borradores 005–010. El usuario aprobó P-F1 a P-F4 de §24 con la opción A el 2026-12-10. Ninguna tarea se considera implementada por estar escrita aquí.

**Convención**: `DD-F`, `INV-F`, `BR-F`, `NFR-F`, `S-F`, `P-F` y `H-F` pertenecen a 004; citar `004/INV-F9` en comentarios futuros. Se conserva la numeración de producto: 003 terminó en S-23 y C-16; 004 agrega S-24 a S-29 y C-17 a C-29. Las historias/FR/SC remiten a spec.md, sin reescribirlos. El orden de desarrollo vive en [tasks.md §Frontend](tasks.md#frontend).

| Documento | Responsabilidad |
|---|---|
| Este `ui.md` | SDD, rutas, pantallas, contratos de componentes, estados, errores, foco, decisiones locales y preguntas |
| `tasks.md` §Frontend | Fases TDD, dependencias y evidencia necesaria para cerrar cada entrega |
| `plan.md`, `data-model.md` y `contracts/openapi.yaml` | Diseño backend aprobado; no se modifican |
| UI de [001](../001-empresas-usuarios/ui.md), [002](../002-configuracion/ui.md) y [003](../003-terceros/ui.md) | Sesión, navegación, datos, terminología, componentes y reglas vigentes |
| [Glosario](../../docs/glosario.md#términos-de-ui-de-004) | Nombres aprobados de las superficies nuevas |

Las alternativas de frontend están en §22, siguiendo 003. No se abre una sección en research.md ni otro ADR: no se elige una librería ni se cambia una decisión estructural. El research de backend aprobado queda intacto.

### Registro de aprobación

| Fecha | Qué se aprobó |
|---|---|
| 2026-12-10 | El diseño completo de frontend, con P-F1 a P-F4 en la opción A (§24): tablero por etapas en computadora (P-F1); una etapa por vez en celular (P-F2); dirección al tocar “Ver dirección” (P-F3); aviso de deuda dentro de “Cambiar etapa”, antes de guardar (P-F4). La sección Frontend de tasks.md y los términos nuevos del glosario quedan alineados. En ese momento las tareas estaban pendientes; el estado actual está en el encabezado y en tasks.md |
| 2026-12-10 | Textos de los warnings que la ficha muestra después de un cambio de etapa confirmado (C-21), que el diseño no definía: `pending_balance` → “Cerrar no cancela el saldo pendiente.”; `financial_unavailable` → “Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.” (reutiliza el aviso previo al cierre sin resumen disponible) |
| 2026-12-11 | Textos de F5 que el diseño no definía (PR #135): toasts “Archivaste {el proyecto}.” / “Restauraste {el proyecto}.”; explicación junto a “Restaurar” con cliente archivado “{Cliente} {archivado/archivada:cliente}: para restaurar {este proyecto}, primero {restauralo/restaurala:cliente} en Agenda.” y con rol retirado “Rol de {cliente} retirado: para restaurar {este proyecto}, primero agregá ese rol en Agenda.”; los 409 de 002 al eliminar o cambiar el tipo de una etapa en uso y de 003 al quitar el rol de {cliente} (§13.1), que cambian por StageUsage/RoleUsage |

**Cambio de la revisión antes de la aprobación**:

| Fecha | Origen | Cambio |
|---|---|---|
| 2026-12-10 | Revisión 1 de Codex del diseño frontend de 004, corrección autorizada por el usuario | H-F6 distingue las integraciones de 005 del alta en curso: S-28/F703 depende de la fase 7 backend y de 006/007 según ADR-035, sin depender de 005 |

**Aclaraciones de diseño posteriores a la aprobación** (no cambian decisiones de producto aprobadas):

| Fecha | Origen | Aclaración |
|---|---|---|
| 2026-12-10 | Revisión 1 de Codex del PR #130 (F3, notas), tercer hallazgo: textos literales que chocaban con la terminología configurable. Aclaración de diseño pedida por esa revisión | Nueva §3.1 con la regla de terminología en textos visibles y sus marcadores: Proyecto/Cliente/Presupuesto siempre con el nombre configurado; ningún sinónimo fijo (“trabajo”, “obra”, “comitente”…) en texto visible; “ficha”, “etapa”, “nota” y demás conceptos de interfaz quedan fijos. INV-F11 la referencia. Se reescriben con marcadores los textos de §§11.3, 13.1 (nueva fila “409 nota”), 14.1 a 14.8, 14.10 y 17; el aviso de sincronización conserva su texto porque “ficha” es un concepto fijo |
| 2026-12-10 | Huecos reportados por la implementación de F4, PR #131 (adjuntos privados). Aclaración de diseño, sin decisión de producto nueva | §14.6 fija los textos que faltaban: archivo vacío, aviso de tipo declarado (deja enviar), 409 al agregar con `{del proyecto}`, etiquetas de selector, envío, carga cancelada, apertura y pestaña bloqueada, tipos, tamaños con redondeo hacia arriba, retirado con fecha y confirmación al salir con un intento sin confirmar; §13.1 suma sus filas. El contenido se lee sin caché HTTP del navegador (`no-store`, INV-F14 lo explicita, DD-F19); la parte `file` del multipart viaja con un nombre neutro (DD-F20); la pestaña nueva se abre después de leer, con enlaces si el navegador la bloquea (DD-F21). Una lectura iniciada antes de un retiro hecho en otra sesión puede terminar y abrirse; un retiro confirmado en esta pantalla la descarta. No cambia contrato, permisos ni P-F1 a P-F4 |
| 2026-12-11 | Huecos reportados por la implementación de F5, PR #135 (archivo/restauración). Aclaración de diseño; los textos visibles nuevos quedan en el registro de aprobación | §13.1: fila “403 archivar/restaurar” (texto genérico vigente; la acción rechazada se reemplaza por el aviso) y el 404 de una escritura descarta la ficha en caché aunque falle la relectura. §13.2: restaurar comparte el contexto `projectArchive`. §14.7: “Restaurar” no se bloquea con cliente conocido inactivo; se explica distinguiendo archivado de rol retirado (el contrato separa `archived` y `role_active`) y decide el servidor; foco a “Archivar” tras restaurar, como 002/003; toasts de acción. §13.1 suma los 409 de 002 y 003 que cambian por StageUsage/RoleUsage (P-2/P-3). tasks.md: fila de archivar con `PUT archive`, Red de F501 y Checkpoint F5 con la regresión concreta y el E2E propio `projects-archive.spec.ts`, en un grupo de CI propio. No cambia contrato, permisos ni P-F1 a P-F4 |

## 0. Contexto y validación del stack

**Brownfield: SPA con sesión y panel operativo.** Al diseñar (2026-12-10), el código real de 001–003 existía y 004 tenía diseño backend aprobado, sin feature frontend; README describía solo 001 y pantallas provisorias. **Estado al 2026-12-15**: `web/src/features/projects/` implementa S-24 a S-27 con backend operativo real, notas, adjuntos privados y archivo/restauración; F6 aporta recorrido, privacidad, accesibilidad automatizada y mediciones. S-28/S-29 y C-26 a C-29 siguen dependientes. El cierre documental actualiza también el estado general de README y atlas; los pendientes de verificación siguen en tasks.md.

Stack verificado abriendo `web/package.json`: React/React DOM 19.3.1, TypeScript 5.9.3, Vite 8.3.4, React Router 8.5.3, TanStack Query 5.104.3, openapi-fetch 0.17.0, openapi-typescript 7.13.0, React Hook Form 7.90.0, Zod 4.6.7 y resolvers 5.9.1, Radix 1.8.1/shadcn 4.23.1, Tailwind 4.3.3, Sonner 2.0.8 y lucide-react 1.57.0. Tests: Vitest 5.0.5, Testing Library 16.3.3, MSW 3.0.3, Playwright 1.64.1 y axe 4.14.0. Node 24.22.0; npm. Diseño sobre ese stack, sin dependencias nuevas.

Se aplica [ui-ux-pro-max](../../.claude/skills/ui-ux-pro-max/SKILL.md): Quick Reference web de accesibilidad, alternativas al arrastre, objetivos táctiles, jerarquía, reflow, estados de formularios, foco y movimiento reducido. La instrucción de este agente prohíbe ejecutar comandos; por eso no se ejecuta su CLI. La convención visual existente prevalece sobre sus sugerencias genéricas de paleta, iconos o librerías. No se trasladan unidades pt/dp de apps nativas a la PWA.

**Reutilización verificada abriendo los archivos**, no inferida de documentación:

| Evidencia | Reutilización del diseño y estado operativo |
|---|---|
| `lib/useHistoryStateValue.ts` | Firma `(key, initial) → [value, setValue]`; conserva el resto de `location.state` y usa replace. Claves nuevas `projectSearch` y `customerPickerSearch`; ADR-033 |
| `lib/useDebouncedValue.ts` | `{ value, flush }`; 300 ms para las búsquedas; no llamar flush en el mismo evento que cambia el valor esperando el valor nuevo |
| `features/parties/PartiesPage.tsx` y `api.ts` | Lista con 20 por página, deduplicación por id, estado anterior señalado, cancelación por signal, búsqueda asentada y foco de Ver más; se adapta al recurso, sin copiar su lógica de teléfonos |
| `features/parties/PartyPage.tsx` | Ficha con PageHeader, secciones, FormAlert, toasts y respuesta de autorización del servidor. 004 suma la sección de proyectos por filtro autorizado |
| `components/ConfirmDialog.tsx` | Confirmación controlada, pending y `returnFocusRef`; no recibe campos de motivo ni errores. Moneda/etapa usan FormDialog cuando necesitan formulario |
| `components/FormAlert.tsx` y `ui/sonner.tsx` | Errores persistentes accionables y toasts informativos; sin error crudo ni foco en toast |
| `app/AppShell.tsx` y `router.tsx` | Barra inferior/sidebar, AppShell, RequireSession y lazy por ruta; los cuatro destinos ya están implementados, con nombre configurable para proyectos |
| `configuration/stages/StagesPage.tsx`, `api.ts`, `StageMoveDialog.tsx` y `StageListOutdated.tsx` | Lista canónica de etapas y condición de lista no confirmada. Mover una etapa de configuración **no** es cambiar la etapa de un proyecto: se reutilizan primitives/patrón, no ese comando |
| `api/listConfirmation.ts` | `isListUnconfirmed` = tiene datos e invalidada, distinto de stale; impide elegir desde lista no confirmada |
| `lib/initialFocus.ts` | La pantalla declara y RootLayout aplica el foco inicial; 003/DD-F21, sin efectos que compitan |
| `lib/money.ts`, `textLength.ts`, `trimSpace.ts`, `api/labels.ts`, `lib/terminology.ts` | Centavos exactos no negativos, largos Unicode, recorte compatible con Go y nombres/género configurables |
| `app/queryClient.ts`, `api/client.ts`, `auth/session.ts` y `guards/routeGuards.tsx` | Caché única, cookie de mismo origen, queries con hasta 2 reintentos recuperables, mutaciones sin retry y salida central de sesión |
| `web/eslint.config.js` | Features no importan otras features salvo `auth/session`; componentes compartidos reciben props y no importan API. Reusar lecturas de parties/stages exige moverlas a `api/`, no saltar la frontera |

**Validación**: los comandos de implementación siguen siendo `npm run check` en web, `make check` y E2E `npm run e2e`. La evidencia histórica de CI Chromium y las limitaciones de WebKit/dispositivo real se registran en tasks.md; este cierre documental no vuelve a ejecutar suites, compilaciones ni instalaciones. Las validaciones documentales ejecutadas se informan en el reporte de F605, sin atribuirles pruebas funcionales.

## 1. Resumen ejecutivo

Se agrega la sección con el nombre plural configurado de Proyecto, con tablero y lista del mismo recurso (S-24), alta normal (S-25), ficha (S-26) y edición (S-27). El tablero usa las etapas reales de 002 y páginas independientes por etapa; no descarga todos los trabajos ni inventa totales. La ficha reúne datos, cambios de etapa/moneda, notas inmutables y adjuntos privados, con archivo/restauración sin efectos financieros. En celular se propone una etapa por vez y scroll vertical; todas las acciones tienen botones y funcionan con teclado.

La entrega operativa funciona sin 005–010. Las secciones financieras muestran disponibilidad explícita y solo consultan recursos cuando capacidades y permisos lo permiten; S-28/S-29 y los módulos financieros de ficha quedan dependientes. Las mutaciones de un proyecto comparten una cola, conservan revisión y solicitud ante resultados inciertos y nunca reenvían automáticamente. Se preservan ADR-030/033, la caché única, los objetivos táctiles de §18 y la regla de foco de 003/INV-F9.

## 2. Constitution Check (frontend)

| Principio | Aplicación verificable |
|---|---|
| I. Simplicidad | Alta en una pantalla, selector de cliente en el lugar, una acción principal por pantalla. Sin arrastre, calendario, autoguardado ni otro store |
| II. Configurable | Proyecto/Cliente/Presupuesto por useTerminology/byGender. Etapas por id/tipo/posición de 002; jamás por su nombre |
| III. Aislamiento | Servidor autoriza cada recurso; clear de caché al salir, cancelación de pedidos y retiro de blobs locales. Nada personal en URL SPA ni storage |
| IV. Dinero | Operativa no fabrica montos; capacidad false ≠ cero. Centavos seguros/moneda; sin cálculos de saldo, FIFO o margen en cliente |
| V. SDD | Spec/backend aprobados intactos; este diseño aprobado por el usuario el 2026-12-10; dependencias y supuestos explícitos |
| VI. Tests primero | Fases TDD por comportamiento visible y frontera HTTP real en tests; E2E real para dinero y archivos |
| VII. Mobile-first | Base 360×640, mínimo 320 CSS px; 44×44 px y separación 8 px; sin offline ni cola persistente |

Preserva las invariantes de 001/002/003. Solo amplía las superficies que las ejercen; la adaptación responsive de navegación no reduce sus mínimos. La aprobación de este documento no certifica resultados de performance ni accesibilidad medidos.

## 3. Usuarios, contexto y lenguaje

| Perfil | Contexto | Consecuencia |
|---|---|---|
| Administrador y Operador | Obra/taller, celular, atención dividida y señal variable | Número, nombre, cliente y entrega legibles; nota/archivo desde ficha; formularios conservados ante error |
| Administrador | Seguimiento en escritorio | Visión por etapas, filtros combinables; gestión comercial dependiente sin mezclar caja |
| Operador | Consulta del acuerdo comercial | Puede ver todos los campos de ajustes P-6 A, nunca costos/sueldos/caja ni botones de crear/anular ajuste |

Los textos de este documento escriben los términos configurables con los marcadores de §3.1 (`{proyecto}`, `{Cliente}`, `{Nuevo/Nueva:proyecto}`…); los wireframes y algunas descripciones abrevian con los nombres por defecto para ser legibles, y la regla se aplica igual. **Todo** sustantivo configurable y su género se resuelve con ADR-030: Nuevo/Nueva, archivado/archivada, atrasado/atrasada, Cliente/Comitente, Proyecto/Obra, Presupuesto/Cotización. Los nombres escritos de etapas, trabajos y personas son datos: no se traducen ni se recortan en el servidor para hacerlos caber.

| Concepto | Texto UI | Semántica |
|---|---|---|
| Vistas | Tablero / Lista | Dos presentaciones del mismo filtro; no dos fuentes |
| Fecha operativa | Entrega estimada / Sin fecha de entrega | Fecha de calendario; no turno ni vencimiento de cuota |
| Atraso | Entrega atrasada | `delivery_overdue` del servidor, independiente de colores |
| Cierre | Cerrado · Ganado / Cerrado · Perdido | Tipo de etapa; no cobrado ni cancelado |
| Retiro de listas | Archivar / Restaurar | No elimina ni anula operaciones |
| Notas | Notas / Agregar nota | Texto compartido; se corrige agregando otra |
| Archivos | Archivos / Agregar archivo / Retirar archivo | Original privado; retiro no equivale a borrar toda evidencia |
| Historia | Historial de etapas / Historial de moneda | Dos listas separadas con orden propio, sin inventar cronología unificada |
| Finanzas ausentes | Todavía no disponible | Nunca `ARS 0,00`, guion interpretado como cero ni porcentaje cero |
| Saldo negativo conocido | Saldo a favor | Magnitud absoluta formateada con moneda; se conserva el valor firmado del contrato |

### 3.1 Terminología en los textos visibles

*Aclaración de diseño del 2026-12-10, pedida por la revisión del PR #130 (registro al inicio). Aplica ADR-030, BR-F21 e INV-F11 tal como fueron aprobados; no agrega términos configurables ni cambia el alcance de 002.*

**Regla: cada entidad configurable tiene un solo nombre visible, el que configuró la empresa en 002.** Rige en todo texto visible o accesible: títulos, labels, ayudas, avisos, errores, toasts, nombres accesibles y anuncios de LiveRegion. Las palabras de un texto caen en una de tres clases:

| Clase | Palabras | Tratamiento |
|---|---|---|
| Término configurable | Proyecto, Cliente y Presupuesto: las tres entidades de ADR-030 (`project`, `customer`, `quote`) | Siempre con marcador. Se resuelven con el singular/plural, la minúscula de mitad de frase y el género configurados |
| Sinónimo de un término configurable | “trabajo”, “obra”, “comitente”, “cotización” u otro sustantivo que nombre a esas entidades | **No se usa en texto visible**: se reemplaza por el marcador de su entidad. Con la terminología por defecto, “el trabajo” se muestra “el proyecto”; con Obra, “la obra”. En la prosa de este documento “trabajo” sigue siendo un sinónimo descriptivo |
| Concepto fijo de interfaz o de dominio no configurable | ficha, etapa, nota, archivo, Agenda, tablero, lista, sección, datos, moneda, motivo, cobro, cuota, ajuste, saldo, deuda, borrador, empresa, rol, Administrador, Operador | Literal, sin marcador. “Ficha” es la pantalla de un registro (glosario: Ficha, Ficha de proyecto), no un nombre de entidad. Los verbos (“trabajan”, “cotizar”) tampoco son términos |

Los nombres escritos por la empresa o las personas (etapas, nombres de proyecto, terceros) son datos y no se tocan.

**Marcadores.** Son un conjunto cerrado; cualquier otro `{…}` del documento (`{importe}`, `{número}`, `{n}`, `{to.name}`, `{etapa inicial}`, `{id}`) es un dato.

| Marcador | Se resuelve con (`lib/terminology.ts`) | Por defecto | Con Obra (f.), Comitente (m.) y Cotización (f.) |
|---|---|---|---|
| `{proyecto}` / `{proyectos}` | `lower.singular` / `lower.plural` | proyecto / proyectos | obra / obras |
| `{Proyecto}` / `{Proyectos}` | `singular` / `plural` tal como se configuraron; para inicio de frase, títulos, labels y navegación | Proyecto / Proyectos | Obra / Obras |
| `{el proyecto}`, `{los proyectos}`, `{un proyecto}`, `{del proyecto}`, `{al proyecto}` | `article.the` / `theP` / `a` / `ofThe` / `toThe` + minúscula | del proyecto | de la obra |
| `{este proyecto}` | `byGender` este/esta + minúscula | este proyecto | esta obra |
| `{masculino/femenino:entidad}` | `byGender` con el género de la entidad nombrada | `{Nuevo/Nueva:proyecto}` → Nuevo | Nueva |

Los mismos marcadores existen para `cliente` y `presupuesto` (`{Cliente}`, `{clientes}`, `{del cliente}`, `{este cliente}`, `{los presupuestos}`, `{enviado/enviada:presupuesto}`…). Al inicio de frase el marcador se escribe con mayúscula (`{El proyecto}`) y se capitaliza solo la primera letra del resultado. La concordancia **siempre nombra su entidad**, aunque esté al lado, y solo se usa cuando la palabra concuerda con un término configurable: si concuerda con un sustantivo fijo, se escribe literal (“Rol de {cliente} retirado” concuerda con “rol”).

**Dónde se resuelve.** Los textos con marcador se arman en `projectLabels(t)` (§16.3), junto a los que ya tiene `ProjectLabels`; los componentes de presentación reciben el texto resuelto. `messageForError` conserva su firma `(error, context)` sin terminología: el contexto de 004 cuyo texto lleva un marcador toma ese texto de `ProjectLabels`, como ya ocurre con “No encontramos {este proyecto}.”. No se agrega un Context, otra librería de i18n ni frases armadas por el servidor (002/DD-F3).

**Verificación.** Cada texto con marcador se prueba también con una terminología no predeterminada que ejercite ambos géneros (por ejemplo Obra, Comitente y Cotización), además de la predeterminada (INV-F11).

## 4. Inventario de pantallas

| ID | Superficie / ruta | Acceso y propósito | Entrega |
|---|---|---|---|
| Shell | Navegación principal | Inicio · Agenda · {Proyectos} · Ajustes; destino por `projects.manage`, sesión como siempre | F1 |
| S-24 | `/projects` | Tablero/lista, búsqueda nombre/número/dirección, cliente, etapa, estado, archivo y atraso; ambos roles | F1/F2 |
| S-25 | `/projects/new` | Alta normal, cliente/moneda/nombre y datos opcionales, sin elegir etapa inicial | F1 |
| S-26 | `/projects/:projectId` | Datos, etapa, notas, archivos, historias, archivo y módulos financieros dependientes | F1 a F9 |
| S-27 | `/projects/:projectId/edit` | Edición descriptiva, corrección temprana de identidad y motivo de moneda | F2 |
| S-28 | `/projects/ongoing/new` | Alta en curso solo Administrador, con importes y fecha efectiva sin caja | F7 dependiente |
| S-29 | `/projects/:projectId/payment-schedule/edit` | Acordar/reemplazar 1–60 cuotas, en una pantalla | F8 dependiente |
| S-22 cambia | `/parties/:partyId` | Sección {Proyectos} del cliente con lista 20 y vínculo a S-24 filtrado; sin saldo/costo en Party | F2 |
| C-21 | En S-26 | Diálogo Cambiar etapa; abierta/cierre/reapertura | F2 |
| C-22 | En S-26 | Historiales con paginación independiente | F2 |
| C-23/C-24 | En S-26 | Notas y archivos, con sus propios estados de red | F3/F4 |
| C-25 | En S-26 | Confirmación de archivar/restaurar y aviso archivado | F5 |
| C-26 a C-29 | En S-26/S-28/S-29 | Resumen/ajustes, cuotas/versiones, apertura y costos/margen | F7 a F9 dependientes |

No se agrega ruta de eliminar proyecto ni de editar nota, visor PDF embebido, calendario, tareas por empleado, envío público o edición de archivos. No se diseñan endpoints/rutas de alta de cobro, comprobantes o aprobación de presupuesto que pertenecen a otras specs.

## 5. Mapa de navegación

```mermaid
flowchart TD
    NAV[Inicio · Agenda · Proyectos · Ajustes]
    LIST[S-24 Tablero o Lista]
    NEW[S-25 Alta normal]
    CARD[S-26 Ficha]
    EDIT[S-27 Editar datos]
    PARTY[S-22 Ficha del cliente]
    STAGE[C-21 Cambiar etapa]
    CONTENT[C-22 Historias · C-23 Notas · C-24 Archivos]
    FIN[C-26 Comercial · C-27 Cuotas · C-29 Costos]
    ONGOING[S-28 Alta en curso dependiente]
    SCHEDULE[S-29 Plan dependiente]
    NAV --> LIST
    LIST -->|Nuevo| NEW
    LIST -->|Nombre del trabajo| CARD
    NEW -->|201 y replace| CARD
    CARD --> EDIT
    EDIT -->|Guardar y replace| CARD
    CARD --> STAGE
    CARD --> CONTENT
    CARD --> FIN
    CARD -->|Cliente| PARTY
    PARTY -->|Ver todos con customer_id| LIST
    PARTY -->|Nuevo con customer_id| NEW
    LIST -.-> ONGOING
    ONGOING -.->|201 y replace| CARD
    FIN -.-> SCHEDULE
    SCHEDULE -.->|Guardar y replace| CARD
```

Atrás recupera filtros, búsqueda asentada y páginas de caché de S-24. Guardar alta/edición reemplaza el formulario en el historial. Cancelar vuelve al origen interno conocido en state; si no existe, a lista/ficha según pantalla. Las rutas directas funcionan sin state. Los diálogos no son rutas; atrás navega según la convención 002, con guard si hay cambios sin guardar; no se añade una entrada por abrirlos. Los enlaces a cliente no presumen que el rol siga visible: un 404 de 003 no rompe la ficha del proyecto.

## 6. Rutas, sesión y autorización

```text
RequireSession → AppShell
├── projects                                  ProjectsPage            S-24
├── projects/new                              ProjectNewPage          S-25
├── projects/ongoing/new                       OngoingProjectNewPage   S-28 dependiente
├── projects/:projectId                       ProjectPage             S-26
├── projects/:projectId/edit                  ProjectEditPage         S-27
└── projects/:projectId/payment-schedule/edit ProjectSchedulePage     S-29 dependiente
```

### 6.1 Parámetros y vuelta atrás

| Ubicación | Estado permitido | Persistencia / normalización |
|---|---|---|
| URL de S-24 | `view=board|list`, `customer_id`, `stage_id` UUID, `status=all|open|closed`, `archived=exclude|include|only`, `overdue=1` | Cambios reemplazan misma entrada y preservan state; se omiten defaults. Valores inválidos se descartan y se corrige la URL; no se mandan al API |
| State de S-24 | `projectSearch` asentado; referencias de retorno/scroll sin textos en URL | useHistoryStateValue; 300 ms, flush de la persistencia al blur antes de navegar, como 003 |
| State del selector | `customerPickerSearch` asentado, solo si se abre en una ruta de formulario | Sin nombre/teléfono/email en URL. Puede conservarse atrás/recarga según navegador (ADR-033); no promete memoria efímera |
| URL de S-25 | `customer_id` UUID opcional | Selección inicial se verifica con 003; no acepta un nombre como autoridad |
| Ficha | `section=data|stages|currency|notes|files|commercial|schedule|costs` opcional | Secciones son enlaces internos seleccionados, no tabs ARIA. Solo la elegida se consulta; encabezados/sección siempre accesibles |
| Parámetros de ruta | UUID proyecto/tercero | No nombres ni direcciones en slugs. Malformado/ajeno/inexistente termina en mismo No encontramos |
| Local del formulario | Campos, archivo File, motivo, request_id/cuerpo enviado | Solo memoria de esa instancia, sin restauración de borradores al recargar |

No hay `q` en URL SPA ni en fragmento. En URL **de API** `q` existe y requiere D-1 de backend; no confundir ambas. La búsqueda no se comparte al copiar un enlace. Duplicar pestaña puede copiar history.state según navegador: se verifica manualmente y se informa, sin prometer que se borra.

`limit=20` y offset son transporte de query; no se exponen como página compartible en la URL. Cambiar filtro reinicia páginas; volver a una combinación puede recuperar su caché válida, nunca mezcla páginas de dos combinaciones.

### 6.2 Guards, permisos y sesión

Como 003/DD-F22, S-24 a S-27 quedan bajo RequireSession, fuera del guard existente fijado a settings.manage. Ambos roles de la matriz tienen projects.manage; no se agrega guard que rechace por sesión vieja. Se pide el recurso y solo tras 403, con /me releído por manejo global, se muestra Sin permiso si el permiso base ya no está. Ocultar el enlace de navegación con useCan es UX, no impide entrar directamente.

S-28 y S-29 se implementan en sus fases dependientes. S-28 aplica `usePermissionCheck('financial_operations.manage', pathname)`, ya existente, para revalidar antes de rechazar acceso; S-29 consulta proyecto y requiere capacidad payment_schedule, no inventa otro permiso. Costos/acciones financieras se ocultan según permisos actuales y el servidor vuelve a autorizarlos. La **autorización real la hace el servidor**.

Token de sesión: cookie `__Host-crm_session` HttpOnly/Secure de 001; ningún componente lee o copia el token. No hay refresh token JavaScript ni endpoint nuevo; /me relee la sesión y el backend maneja su vigencia. 401 a mitad de cualquier acción ejecuta la salida central: cancelar queries, limpiar caché/estado de sesión, desmontar formularios y File, cerrar diálogos y volver al login con next interno saneado. No se reenvía la acción al ingresar de nuevo. La confirmación de cambios sin guardar no bloquea esa salida forzada. 403 refresca /me, conserva datos autorizados y muestra error de acción sin inventar un logout.

## 7. Reglas de UI (BR-F)

| ID | Regla | Base |
|---|---|---|
| BR-F1 | Listar no muestra dinero/costos en tarjetas; usa Project sin agregar campos | P-1, FR-007, contrato listProjects |
| BR-F2 | Una etapa actual por proyecto; abierto/cerrado/atrasado se toman del servidor y tipo, no del nombre ni reloj del navegador | BR-03, US-1.5 |
| BR-F3 | Alta normal no elige etapa ni crea deuda; número lo asigna el servidor | US-1.1, FR-008 |
| BR-F4 | Tablero usa GET por stage_id con páginas propias; lista usa una query sin agrupación local de una página incompleta | FR-007, DD-7 backend |
| BR-F5 | Contadores dicen cargados y Hay más; no hay total ni suma completa de etapas | H-F3 |
| BR-F6 | Lista anterior conservada durante búsqueda se marca actualizando, sin acciones de cambio sobre datos de otro filtro | 003/INV-F11 |
| BR-F7 | Selector ofrece solo customer activo no archivado de 003; no crea tercero desde otro módulo ni deduce permiso de rol oculto | BR-04, ADR-034 |
| BR-F8 | Proyecto archivado es consulta; no editar/etapa/notas/subir/ajustes/plan. Retirar adjunto permitido por can_remove; anulación de apertura es excepción dependiente | US-7, P-5 |
| BR-F9 | Cierre no anula deuda. Aviso financiero dentro de “Cambiar etapa”, antes de guardar, según P-F4 A aprobada y warnings al confirmar; ausencia no se representa como cero | US-2.7, P-2 |
| BR-F10 | Reabrir/restaurar exige cliente activo. Con referencia ya inactiva se explica y enlaza su ficha sin restaurarlo automáticamente | P-3 |
| BR-F11 | Cliente/moneda se ofrecen con ayuda de corrección temprana; no hay flag que autorice ocultarlos según vínculos. Servidor decide al guardar | H-F2 |
| BR-F12 | Cambio efectivo de moneda pide motivo 1–2.000 y confirmación informada; volver al valor inicial elimina el motivo del payload. No conversión ni reemisión de 005 desde 004 | FR-016, P-3 |
| BR-F13 | Una escritura pendiente por proyecto bloquea otras en UI y todas comparten cola; no actualizaciones optimistas de etapa, dinero o archivo | FR-013 |
| BR-F14 | 409 recibe texto neutro por operación y acción de recargar/revisar; no se afirma causa ni se reintenta comando automáticamente | H-F1 |
| BR-F15 | Nota es append-only; se muestra texto literal, autor histórico y fecha; no Editar/Borrar ni Markdown/HTML | P-5 |
| BR-F16 | Archivo original JPEG/PNG/PDF, no se usa procesador de logo ni se elimina EXIF. Un archivo por envío, sin nueva cuota comercial o timeout | ADR-036 |
| BR-F17 | Retiro exitoso elimina acceso de UI antes de limpieza física; no se muestran enlaces para retirados ni se infiere éxito de Delete S3 | P-5 |
| BR-F18 | capabilities false distingue permiso de ausencia solo si la matriz lo permite; no pedir recursos protegidos para averiguarlo | ADR-035 |
| BR-F19 | Operador lee ajuste completo P-6 A; no recibe costos ni interfaz de crear/anular ajustes/alta en curso | FR-015 |
| BR-F20 | Cuotas/versiones/proyección y saldo los calcula backend. Las anteriores son solo lectura sin estados pagada/vencida recalculados con cobros actuales | P-4 |
| BR-F21 | El nombre configurable rige navegación, accesibilidad, errores, títulos y toasts; ids/rutas/código siguen en inglés | ADR-030 |
| BR-F22 | Reintentar un comando creado conserva el mismo request_id y cuerpo/File; editar un resultado incierto exige resolver primero qué ocurrió | FR-013 |

## 8. Requisitos no funcionales (NFR-F)

Son **requisitos**, distintos de sus resultados de verificación. F601, F602 y la medición automatizada de F604 tienen evidencia histórica; F603, DD-F22 fuera de la lista y las interacciones en dispositivo real siguen pendientes (tasks.md). Los pisos de navegador y WCAG heredan 001; ni axe ni Chromium emulado acreditan todo el soporte declarado.

| ID | Objetivo cuantificado | Verificación |
|---|---|---|
| NFR-F1 | WCAG 2.2 AA; cero violaciones axe serious/critical en cada pantalla/diálogo operativo; todas las acciones usables con teclado | T-004-F602/F603; axe no certifica AA por sí solo |
| NFR-F2 | Sin scroll horizontal desde 320 CSS px; base 360×640; zoom 200 % y reflow equivalente a 400 % en escritorio | F602/F603; strings máximos, 60 cuotas y navegación con nombre largo |
| NFR-F3 | LCP p75 ≤ 2,5 s en /projects y ficha; CLS ≤ 0,1; INP objetivo ≤ 200 ms | F604 con 20 muestras por ruta y contexto registrado; INP por interacciones reales, no inferido de Lighthouse |
| NFR-F4 | Feedback visible en ≤ 100 ms, salvo apertura de diálogos modales (DD-F24); render de primera página de 20 tarjetas/filas p75 ≤ 150 ms bajo CPU 4× | F604, 5 calentamientos + 20 muestras; objetivo nuevo, no hereda la excepción aceptada de 003 |
| NFR-F5 | Entrada pública ≤ 200 KB gzip y panel ≤ 250 KB acumulados de 001; incremento JS de acceso operativo 004 ≤ 80 KB gzip; ningún chunk exclusivo de pantalla > 40 KB | Build de F604, sumar chunks compartidos nuevos una sola vez. Sin dependencias nuevas |
| NFR-F6 | 300 ms de debounce de q; 1 pedido por combinación asentada y página; limit 20; ningún pedido por tarjeta para resolver cliente/etapa | F102/F201; tablero permite 1 por etapa solicitada, no 1 para toda la empresa |
| NFR-F7 | Objetivos ≥ 44×44 CSS px, separación ≥ 8 px; inputs/cuerpo ≥ 16 px | §18, F602/F603; incluye enlaces, radios, Ver más, selector, iconos y barra de 4 destinos |
| NFR-F8 | Cero valores canario de nombre/dirección/nota/motivo/archivo en URL SPA, consola, storage, métricas o reportes de prueba compartidos | F601/F602; D-1/D-2 del despliegue se verifican aparte en backend |
| NFR-F9 | Cero dato de negocio en localStorage/sessionStorage/IndexedDB/Cache Storage; File/Object URL solo memoria y revocado al dejar de usarse | Tests de salida de sesión y archivos; history.state según ADR-033 es excepción explícita |
| NFR-F10 | Mínimos heredados: Chrome/Edge 112, Safari/iOS 16.4, Firefox 128; Samsung Internet con Chromium ≥ 112 supuesto heredado | Chromium y WebKit E2E; Safari real/Android y soporte no ensayado se reportan sin equivalencia automática |
| NFR-F11 | Archivo máximo exacto 15.728.640 bytes; imágenes ≤ 12.000 px por lado y 40.000.000 píxeles; nota/motivo ≤ 2.000 code points | Cliente ayuda por bytes/tipo declarado; backend decide firma/dimensiones. Límite y excedido en E2E |
| NFR-F12 | SC-001 operativo: identificar etapa/entrega en ≤ 10 s desde celular; financiero ≤ 10 s solo tras F7/007; SC-002 solo F9 con costos reales | Prueba de tarea con primer cliente, registrar resultado separado, nunca marcar éxito por un stub |

Si una meta falla se diagnostica, se corrige lo afectado y se repite esa medición; una excepción requiere decisión del usuario registrada. No se agrega una cuota de archivos, límite fijo de concurrencia ni SLA de subida. Muestra: 100 proyectos y 1.000 notas/cambios repartidos, lista 20, como NFR-001 backend; no copiar 10.000 proyectos de la medición de terceros.

## 9. Permisos y disponibilidad

| Superficie | Permiso / dato que decide | Administrador | Operador |
|---|---|---|---|
| Núcleo: lista, alta, ficha, editar, etapa, archivo, nota y archivo nuevo | projects.manage; estado no archivado para mutar | Sí | Sí |
| Historial de etapas/moneda y contenido operativo | projects.manage, pertenencia del recurso | Sí, también archivado | Igual |
| Retirar archivo | projects.manage y `attachment.can_remove` | Propio/ajeno según servidor | Solo propio según servidor |
| Ver retirados y limpieza pendiente | projects.manage + settings.manage | Sí | No se muestra control ni se envía include_removed |
| Resumen y cobros | balances.view + capabilities.financial_summary | Cuando disponible | Cuando disponible |
| Leer ajustes | balances.view + capabilities.adjustment_history | Completo | Completo P-6 A |
| Crear ajuste | financial_operations.manage + capabilities.adjustments | Cuando disponible y no archivado | No |
| Anular ajuste/apertura | movements.void, capacidad financiera y estado validado al enviar | Cuando disponible | No |
| Acordar/reemplazar/quitar plan | projects.manage + capabilities.payment_schedule; no archivado | Sí | Sí; no es registrar cobro |
| Leer vigente/versiones | balances.view + capabilities.payment_schedule | Sí, también archivado | Igual |
| Alta en curso | financial_operations.manage, entrega F7, validación de servidor | Sí | No |
| Costos/margen | project_costs.view + capabilities.costs | Cuando disponible | No se pide ni renderiza |

Nunca usar `session.user.role === 'admin'` para reemplazar permisos: la tabla es UX derivada de /me; autoría de retiro se toma de can_remove. Capabilities.adjustments concede crear, **no anular**. No se deduce disponibilidad de cuotas o costos a partir del resumen ni por tener 007.

Cuando se tiene el permiso de lectura y la capacidad es false, la sección informa: **“Todavía no disponible. Podés seguir usando los datos, las etapas, las notas y los archivos.”** No pide su endpoint ni ofrece una acción de guardado pendiente. Para Operador no se muestra la sección Costos con un candado ni un contador. Cuando una capacidad antes disponible da 409, se relee Project y se informa indisponibilidad solo si la nueva capability es false; con true se conserva el conflicto genérico. 503 conserva el último dato marcado “No pudimos actualizar esta información”; nunca lo sustituye por ausencia o cero.

La alta en curso no tiene flag global disponible: F7 habilita su acceso por despliegue y permiso, y su POST puede rechazar con 409 sin escritura. No se prueba availability creando un proyecto ni consultando un id ficticio (H-F4).

## 10. Arquitectura e invariantes

### 10.1 Capas y módulos

```mermaid
graph TB
    ROUTER[Router data lazy sin loaders]
    SHELL[AppShell y RequireSession existentes]
    PAGE[features projects páginas contenedoras]
    PARTY[features parties ficha]
    VIEW[projects components presentación]
    SHARED[components shared y primitives Radix]
    READ[api parties y stages lecturas compartidas]
    DATA[projects api queries y comandos]
    CACHE[TanStack Query y queryKeys]
    HTTP[api client unwrap errores]
    API[Go API REST autenticada 001 a 004]
    LATER[Proveedores aprobados 005 a 007]
    S3[Almacenamiento privado vía API]
    ROUTER --> SHELL --> PAGE
    SHELL --> PARTY
    PAGE --> VIEW --> SHARED
    PAGE --> READ --> CACHE
    PAGE --> DATA --> CACHE
    PARTY --> CACHE
    CACHE --> HTTP --> API
    API --> S3
    API -. capacidades dependientes .-> LATER
```

Las lecturas compartidas de terceros/etapas se extraen a `api/parties.ts` y `api/stages.ts`, preservando claves, tipos, señales y comportamiento. Las features existentes las importan/reexportan para evitar duplicación. No se mueve toda la agenda ni el editor de configuración. Para que S-22 muestre proyectos se comparte `api/projects.ts` para lecturas y un componente de lista reducido por props; no se importa `features/projects` desde `features/parties`. Mutaciones específicas permanecen en `features/projects/api.ts`, usando el cliente existente, como parties. No se agrega wrapper global del router o una capa Repository/UseCase en React.

### 10.2 Invariantes del diseño (INV-F)

| ID | Propiedad y prueba responsable |
|---|---|
| INV-F1 | No dato personal en URL SPA, fragmento, storage o consola. Búsquedas por useHistoryStateValue; F102/F601 |
| INV-F2 | Server state solo en caché; ningún Project/Stage/Party copiado a Context/store. Un formulario conserva una base de edición local explícita; F101/F202 |
| INV-F3 | Query y páginas siempre corresponden a combinación asentada completa; tablero particionado por stage_id, no agrupación parcial de lista global; F201 |
| INV-F4 | Todas las mutaciones del mismo proyecto comparten scope `project:{id}` y mutationKey de escritura; no salen juntas aunque dos disparos evadan UI. No se cambia una revisión capturada para hacer pasar un comando obsoleto; F202/F203 |
| INV-F5 | Respuesta confirmada cancela lecturas anteriores antes de escribir caché; una respuesta con revisión menor no reemplaza otra mayor. Invalidar todas las vistas afectadas; F202/F301/F401 |
| INV-F6 | Guardar no confirma resultado hasta 2xx; error de red/503/abort después de enviar no prueba rollback. request_id y cuerpo/File del intento se conservan; F103/F301/F401 |
| INV-F7 | Sin capacidad no hay dinero conocido ni comando diferido; 503 no se convierte en cero. Operador nunca hace request de costos/margen; F101/F701/F901 |
| INV-F8 | Archivar/cerrar no llama endpoints de anulación/caja/deuda. No borrar notas/historia/versiones; F203/F501/F801 |
| INV-F9 | Toda acción que quita su disparador entrega foco a un destino conectado y estable; nunca body por accidente. Ver más sin nuevas filas termina en el encabezado de esa lista, sin robar foco si la persona ya se movió; F201/F203/F401/F501 |
| INV-F10 | Inicio/retorno a pantalla usa RootLayout/useInitialFocus, no efectos competidores. Modal devuelve al disparador o fallback explícito; F103/F202/F603 |
| INV-F11 | Nombre/género configurables en todas las superficies y mensajes, con la regla de §3.1: ningún sinónimo fijo de Proyecto/Cliente/Presupuesto en texto visible y conceptos fijos de interfaz (ficha, etapa, nota…) literales; datos de etapas no reescritos. Los textos con marcador se prueban también con terminología no predeterminada de ambos géneros; F101/F602 |
| INV-F12 | Selector de etapa no envía destinos desde lista no confirmada; la UI no calcula permisos de identidad con historia paginada; F202/F203 |
| INV-F13 | Cálculos financieros y cobertura/proyección de cuotas son del servidor, sin float ni suma multimoneda; F701/F801/F901 |
| INV-F14 | Descargar autoriza por API de mismo origen; no URL pública/S3, ni caché SW, caché HTTP del navegador (lectura `no-store`, DD-F19) o visor PDF. Retirado no tiene enlace aunque su limpieza esté pendiente; F401/F402 |
| INV-F15 | 401 limpia queries, mutaciones presentadas, formularios/File y URLs locales; no aplica una respuesta tardía a otra sesión; F601 |
| INV-F16 | Inputs conservan cambios ante refetch o 409; actualizar datos para comparar no sustituye un borrador sin acción explícita; F202/F801 |

No se altera 003/INV-F9: 004 la extiende a columnas, historias y archivos. Los anuncios de estado completos usan una LiveRegion montada vacía; toasts no reciben foco. No se sostienen estas propiedades solo por compilación: cada una tiene comportamiento observable en tasks.

## 11. Modelo de estado

### 11.1 Clasificación exhaustiva de lo nuevo

| Pieza | Categoría | Ubicación / vida |
|---|---|---|
| Proyectos, ProjectResult/warnings, páginas de tablero/lista/ficha de cliente | Server state | QueryCache; no copia de listas en state |
| Stage[], Party/PartySummary del selector, nombres, permisos y empresa/zona | Server state | Claves compartidas de 001–003; invalidación existente |
| StageChange, CurrencyChange, Note, Attachment y páginas retiradas | Server state | Queries por proyecto/subrecurso/filtro |
| FinanceSummary, Receipt, Adjustment, ScheduleView/Version, CostView | Server state | Claves separadas por capacidad; nunca contexto financiero global |
| Respuesta MarginResult de POST de consulta | Server state | Caché de consulta efímera propia; no persistencia, sin incluir referencias monetarias en URL/log; se retira al salir de sección/proyecto |
| id, filtros no personales, view y section | URL state | Path/query, tabla §6.1 |
| Términos asentados de lista/selector | Estado de navegación | history.state por hook; excepción ADR-033 a preferencia general de URL, no store |
| Término aún tipeado y temporizador debounce | Client local | Pantalla/selector, separado del término asentado que identifica query |
| Campos de alta/edición, base original/revisión, dirty, errores y motivo | Client local | RHF en contenedor; base no se resetea con refetch si dirty |
| File seleccionado, objeto de intento y resultado incierto | Client local | Componente de carga; no MutationCache persistida ni cola offline |
| request_id, payload/File congelado y decisión de reintentar | Client local | Instancia del comando; al éxito se descarta y próximo comando obtiene otro id |
| Diálogo/menú abierto, etapa destino, confirmación cierre, refs y mensaje de resultado | Client local | Contenedor con una unión de estado para un solo modal; nada va a URL |
| Etapa móvil de presentación mobileStageId, páginas expandidas de tablero, referencia de scroll/retorno, cantidad visible antes de Ver más | Client local / navegación | UI local, retorno mínimo en state si necesario; no copia datos |
| Filtro de retirados, modo importe/porcentaje de cuota, referencia transitoria de margen | Client local | Su pantalla; retirados puede pasar a query key, no se comparte por defecto |
| Theme y toasts | Client global existente | Providers existentes; sin nuevo Context de proyecto |

### 11.2 Queries y paginación

Defaults existentes: staleTime 30 s, queries hasta 2 reintentos solo recuperables (red/503), refetchOnWindowFocus; mutaciones retry 0 y networkMode always. Las lecturas usan signal. No ampliar retry para 409/404/422, y ningún POST de comando se convierte en query por ser idempotente.

Lista e historias usan useInfiniteQuery con 20 por página y offset de páginas recibidas × 20, **no cantidad deduplicada**. Mantener orden del servidor y primera aparición por id; offset bajo inserciones puede saltar/repetir filas, por lo que se ofrece “Actualizar resultados” que reinicia la consulta. No se promete una instantánea ni count exacto. Ver más conserva páginas previas al fallar. Con nuevos filtros, placeholder se marca actualizando y no habilita cambiar etapas desde resultados de otra combinación.

Tablero: cada etapa es una lista semántica con su query propia y encabezado por nombre actual, orden por position. En escritorio las tres primeras etapas visibles cargan su primera página; las demás empiezan con “Cargar etapa” y se consultan al activarlo. Esto **no limita** cantidad de etapas ni trabajos. Después se puede cargar cualquier columna; no se agregan slots de backend. Celular carga la etapa elegida (P-F2 A aprobada); al elegir otra conserva su caché pero no le atribuye resultados de la anterior. Si el usuario filtra por stage_id, solo existe esa columna. Status/overdue se aplican por API incluso si vacían una columna. Sin filtro, se incluyen etapas de cierre, sin convertir Ganado/Perdido en una segunda clasificación.

### 11.3 Claves de caché e invalidación

| Familia propuesta | Clave conceptual |
|---|---|
| Toda 004 | `['projects']` |
| Listas compartidas | `['projects','list', filters]`; filters contiene q/customer_id/stage_id/status/archived/overdue; view no cambia datos |
| Ficha | `['projects','detail',id]` con ProjectResult completo |
| Escritura | `['projects','write',id]`; scope `project:{id}` |
| Historias | `['projects',id,'stage-history']` / `'currency-history'` |
| Notas | `['projects',id,'notes']` |
| Adjuntos | `['projects',id,'attachments',{includeRemoved}]` |
| Finanzas | `['projects',id,'finance']`, `'receipts'`, `'adjustments'` |
| Plan | `['projects',id,'payment-schedule']` / `'payment-schedule-history'` |
| Costos | `['projects',id,'costs']` |
| Margen transitorio | `['projects',id,'margin-query', localQueryId]`; resultado reemplazable, referencia solo memoria |

Se centralizan en queryKeys.ts. Reusar las claves existentes parties/stages, no una caché paralela de clientes o etapas. S-22 usa la misma lista con customer_id; su fila recibe el mismo Project autorizado.

| Comando confirmado | Actualización / invalidación obligatoria |
|---|---|
| Crear normal/en curso | Sembrar detail con ProjectResult (ongoing adapta project y warnings vacío sin inventar warnings); invalidar todas las listas, incluida S-22; ir a ficha replace |
| PATCH descriptivo/identidad | Cancelar detail, aplicar respuesta por revisión; invalidar listas, currency-history, recursos financieros/plan que puedan depender de identidad. Warnings visibles; integración 005 futura invalidará sus propias queries |
| Cambiar etapa | Detail + listas + stage-history; no crear historia optimista ni simular cobro |
| Nota/archivo nuevos | Respuesta NoteResult/AttachmentResult incorpora project_revision, **no Project**. Invalidar/releer detail y listas; primera página de subrecurso se refresca sin duplicar el resultado confirmado |
| Retirar archivo (204) | Quitar enlace/fila activa del id confirmado; invalidar activas/retiradas y detail/listas. No adivinar revisión ni cleanup_pending de una respuesta vacía |
| Archivar/restaurar | ProjectResult, listas de todos los filtros, detail y subrecursos cuya disponibilidad depende de archivado; no borrar historia/caché comercial autorizada |
| Ajuste/anulación | Actualizar finance desde AdjustmentResult; invalidar detail/revisión, listas si updated_at afecta, ajustes, cuotas y proyección/margen. No recalcularlos en cliente |
| Reemplazar/quitar plan | ScheduleView o 204; invalidar detail y versiones; 204 elimina vigente de caché; nunca borrar versiones |
| Anular apertura | ProjectResult; invalidar finance/cobros/ajustes/plan/costos/margen y listas; conservar ficha archivada |
| Cambio en 002/003 | Invalidación compartida de etapa/cliente; al refocus se releen detail/listas de 004. No reescribir snapshots históricos con el nombre nuevo |

Las escrituras con respuesta parcial mantienen la pantalla pendiente de sincronización hasta leer la revisión nueva. Si la lectura falla: aviso “El cambio se guardó, pero no pudimos actualizar la ficha.” con la acción “Reintentar actualización”. El texto no lleva marcador: “ficha” es un concepto fijo de interfaz (§3.1). Se bloquean comandos que requieren revisión, se conserva contenido consultable y no se reenvía el comando ya confirmado. Retirar adjunto es la excepción sin expected_revision; aun así comparte cola y no debe dejar falsa revisión actual. Todo aviso desaparecido entrega foco según INV-F9.

### 11.4 Concurrencia y resultados inciertos

Un scope serializa envío, no vuelve válida una revisión vieja. Los controles impiden planear dos operaciones del agregado mientras una está pendiente; si dos llamadas aun así se encolan con la misma revisión, la segunda conserva su expected_revision y puede recibir 409. No se reescribe a la revisión más nueva sin una nueva decisión del usuario.

Alta/nota/archivo/ajuste/apertura/anulación usan request_id donde el contrato lo pide. Al iniciar, congelar solicitud válida; un reenvío explícito tras conexión perdida usa exactamente ese id, actor y contenido. No generar otro al tocar “Reintentar el mismo envío”. El usuario puede consultar el recurso/lista para verificar; sin endpoint por solicitud no se afirma que una lista vacía prueba rollback. Cambiar contenido del intento incierto no se ofrece hasta resolverlo o advertir que todavía podría haberse guardado. Tras recarga se pierde el intento en memoria; revisar ficha/lista antes de una nueva alta/nota/archivo. No hay promesa de recuperar su request_id después de recargar.

PATCH/PUT de etapa/archivo/restauración y plan no poseen request_id propio: ante error incierto se relee detail y subrecurso para conocer el resultado; no se reenvía automáticamente ni se inventa una clave. El no-op del servidor conserva historia. Un 409 conserva borrador y permite “Actualizar datos para revisar”; comparar contra nueva base no fusiona ni reenvía. “Descartar mis cambios y usar lo guardado” requiere confirmación si dirty; “Volver a editar” mantiene texto y exige un nuevo envío con revisión confirmada.

## 12. Contrato de consumo del API

### 12.1 Endpoints y datos de pantalla

Canónico: [contracts/openapi.yaml](contracts/openapi.yaml). Todos los paths siguientes son relativos a /api/v1; no son rutas inventadas por el frontend. Los tipos se derivan, no se duplican con interfaces manuales. Las 28 operaciones están descritas aunque las dependientes no se activan en el núcleo.

| Método y path | Entrada / respuesta exitosa | Consumidor / fase backend |
|---|---|---|
| GET /projects | Filtros §6, limit/offset → ProjectList | S-24, S-22, F1; backend 1 |
| POST /projects | ProjectCreate → 201 ProjectResult | S-25; backend 1 |
| GET /projects/{projectId} | → ProjectResult | S-26/S-27; backend 1 |
| PATCH /projects/{projectId} | ProjectUpdate → ProjectResult | S-27; backend 2 |
| PUT /projects/{projectId}/stage | StageMove → ProjectResult | C-21; backend 2 |
| GET /projects/{projectId}/stage-history | limit/offset → StageChangeList | C-22; backend 2 |
| GET /projects/{projectId}/currency-history | limit/offset → CurrencyChangeList | C-22; backend 2 |
| PUT /projects/{projectId}/archive | RevisionRequest → ProjectResult | C-25; backend 5 |
| DELETE /projects/{projectId}/archive | RevisionRequest → ProjectResult | C-25; backend 5; **cuerpo JSON requerido** |
| GET /projects/{projectId}/notes | limit/offset → NoteList | C-23; backend 3 |
| POST /projects/{projectId}/notes | NoteCreate → 201 NoteResult | C-23; backend 3 |
| GET /projects/{projectId}/attachments | limit/offset/include_removed → AttachmentList | C-24; backend 4 |
| POST /projects/{projectId}/attachments | multipart file + request_id → 201 AttachmentResult | C-24; backend 4 |
| DELETE /projects/{projectId}/attachments/{attachmentId} | Sin cuerpo → 204 | C-24; backend 4 |
| GET /projects/{projectId}/attachments/{attachmentId}/content | If-None-Match opcional → bytes/304 | C-24; backend 4 |
| POST /projects/ongoing | OngoingProjectCreate → 201 OngoingProjectResult | S-28; backend 7/007 |
| GET /projects/{projectId}/finance | → FinanceSummary | C-26; backend 7/007 |
| GET /projects/{projectId}/receipts | limit/offset → ReceiptList | C-26; backend 7/007; compensaciones 010 al existir |
| GET /projects/{projectId}/adjustments | limit/offset → AdjustmentList | C-26; backend 7/007 |
| POST /projects/{projectId}/adjustments | AdjustmentCreate → 201 AdjustmentResult | C-26; backend 7/007 |
| POST /projects/{projectId}/adjustments/{adjustmentId}/void | VoidRequest → AdjustmentResult | C-26; backend 7/007 |
| POST /projects/{projectId}/opening/void | VoidRequest → ProjectResult | C-28; backend 7/007 |
| GET /projects/{projectId}/payment-schedule | → ScheduleView, 404 sin vigente | C-27/S-29; backend 8/007 |
| PUT /projects/{projectId}/payment-schedule | ScheduleReplace → ScheduleView | S-29; backend 8/007 |
| DELETE /projects/{projectId}/payment-schedule | RevisionRequest → 204 | C-27; backend 8/007; cuerpo JSON |
| GET /projects/{projectId}/payment-schedule/history | limit/offset → ScheduleVersionList | C-27; backend 8/007 |
| GET /projects/{projectId}/costs | limit/offset → CostView | C-29; backend 9/006/007 |
| POST /projects/{projectId}/margin-query | MarginQuery → MarginResult | C-29; backend 9/006/007; consulta sensible con CSRF |

| Recurso existente | Datos exactos usados | Extracción/reuso |
|---|---|---|
| GET /stages (002) | Stage[] en items, id/name/type/color/position | api/stages.ts desde hook de configuración; no nombre codificado |
| GET /parties (003) | PartyList con q, role=customer, include_archived=false, limit/offset | api/parties.ts desde lista existente; search q ≤ 100 |
| GET /parties/{partyId} (003) | Cliente preseleccionado, roles visibles y archived | Validar rol activo de respuesta; un 404 no revela roles ocultos |
| GET /settings/labels y /me (001/002) | Terminología, permisos, zona/base_currency | Caché existente, sin segundo request por tarjeta |

Project incluye number **string** ya formateado (no se formatea el UUID), customer histórico, stage actual, currency, address, estimated_delivery_date, description, origin, revision, archived, closed, delivery_overdue, capabilities, created_at/updated_at. No incluye importe, cantidad de notas, número total de archivos ni permisos de corrección temprana. Las tarjetas no los agregan. Listados hijos tienen items/has_more; no un total.

### 12.2 Tipos, generación y ejemplos

Al implementar F1 se agrega entrada 004 a redocly, generated/004.ts y la intersección de paths; tests de tipos comprueban rutas disjuntas de 001–004 y que Money/Currency/Problem compartidos resuelvan al contrato de 001. Se conserva check-generated. Los alias humanos como Project/ProjectResult/ProjectCapabilities se declaran en api/types.ts sobre components generados; no se escribe otro DTO. El body multipart no fija manualmente Content-Type: el navegador debe incluir el boundary.

Ejemplo de **tipos**, sin datos personales reales:

```json
{
  "request_id": "UUID string",
  "name": "string (1..120 code points)",
  "customer_id": "UUID string",
  "currency": "ARS | USD",
  "address": "string (0..300) | null",
  "estimated_delivery_date": "YYYY-MM-DD string | null",
  "description": "string (0..2000) | null"
}
```

```json
{
  "expected_revision": "integer (1..9007199254740991)",
  "currency": "ARS | USD",
  "currency_change_reason": "string (1..2000 code points)"
}
```

Son esquemas ilustrativos, no requests válidos para copiar. El plan de 005 confirma aprobación y cuotas en **una sola transacción propia**; esta UI nunca llama aprobar y luego PUT payment-schedule como reparación. Esa pantalla de aprobación pertenece a 005 y su diseño separado. Cambiar moneda muestra warnings devueltos por PATCH; no llama endpoints supuestos para reemitir o cancelar presupuestos.

### 12.3 Frontera de datos sensibles

Project/StageChange/CurrencyChange/Note/Attachment son visibles a ambos roles de la empresa. Adjustment comparte concepto/motivo tal como se escribe (P-6 A), con ayuda explícita de audiencia. Receipts conserva received/applied y estado, sin cuenta/saldo de caja. CostView/MarginResult se consultan por separado y solo con project_costs.view; Operador no recibe esos recursos en caché, JSON ni precargas. No hay campo sensible detectado en los DTO operativos que dependa de ocultarlo por CSS. Los archivos originales pueden conservar ubicación de cámara; el formulario lo explica y no promete saneamiento/antivirus. Un usuario puede introducir información indebida en texto libre: no se promete clasificación automática.

## 13. Estrategia de errores

### 13.1 Taxonomía y mensajes

Usar ApiError, messageForError, fieldErrorMessage/applyServerFieldErrors y el manejo global existente. Se agregan contextos de 004 sin ampliar ErrorCode ni parsear detail (texto de servidor no es discriminador). ErrorBoundary raíz captura render/chunk; un error de una lista hija se queda en su sección y no desmonta la ficha.

| Situación | Texto propuesto / acción | Conservación y foco |
|---|---|---|
| Primera lectura falla por red/500/503 | “No pudimos cargar esta información.” · Reintentar | ErrorState de la superficie; foco al h1 solo si se reemplaza pantalla según RootLayout |
| Refetch falla con datos anteriores | “No pudimos actualizar esta información.” · Reintentar | Mantener contenido marcado desactualizado; no habilitar mutaciones que necesitan revisión confirmada. Si Reintentar confirma la recarga y el aviso desaparece con el foco dentro o el foco pasó directamente de Reintentar a body, transferirlo al encabezado de sección persistente si devuelve datos (en la lista de proyectos, h2 “Resultados”) o al encabezado de la lista vacía si devuelve vacío. En la lista de proyectos, pasar a otro control dentro de la sección Resultados conserva solo la entrega al vacío si ese control desaparece dejando el foco en body o en un elemento desconectado; si vuelven filas, se descarta. Salir de la sección cancela la entrega, aunque después el foco quede en body. Los encabezados de lista vacía con filtros y sin filtros tienen tabIndex -1 para este handoff y el de “Actualizar resultados” (INV-F9, DD-F22) |
| Más resultados falla | “No pudimos cargar más resultados.” · Reintentar | Páginas previas; foco al botón de reintento si seguía en Ver más |
| Sin conexión | Banner existente “Sin conexión”; al enviar se informa “No pudimos confirmar el envío. Revisá tu conexión.” | Conservar local; no queue/retry al reconectar; estado incierto si el envío salió |
| 401 | Manejo global y login “Tu sesión venció” según 001 | Salida central, no conservar borrador entre usuarios ni diálogo bloqueante |
| 403 base | “Sin permiso” después de /me releído | Sin inventar que el recurso no existe; si es solo una acción, aviso contextual con foco al reemplazo |
| 404 proyecto/ruta/ajeno | “No encontramos {este proyecto}.” · “Volver a {proyectos}” | Mismo mensaje con género; no mostrar nombre de caché tras confirmación de pérdida de acceso. El 404 de cualquier escritura del proyecto (editar, etapa, archivar/restaurar, nota, archivo nuevo) es esa confirmación: la ficha en caché se descarta en el acto y se relee; si la relectura falla rige “No pudimos cargar esta información.”, nunca la ficha anterior |
| 404 adjunto | “Este archivo ya no está disponible.” · Actualizar archivos | Quitar enlace anterior, lista/ficha conservadas; no decir que era de otra empresa |
| 404 vigente del plan | “Sin plan de cobros vigente.” | Solo si Project sigue accesible y capability vigente; revisar historia separada; no página inexistente global |
| 400/415 en JSON | “No pudimos enviar los datos. Actualizá la aplicación y probá de nuevo.” | No mostrar body ni detalle de código; conservar formulario; tratar como defecto/incompatibilidad |
| 422 | Error por campo en español y resumen enlazado si hay varios | Abrir Más datos si oculta error; foco al resumen/primer inválido |
| 409 edición | “No pudimos guardar el cambio. El estado puede haber cambiado o esta corrección puede no estar permitida.” · Actualizar datos para revisar | Conservar borrador; nunca “Ya fue modificado por otra persona” como certeza |
| 409 etapa | “No pudimos cambiar la etapa. Revisá la etapa y el estado actual antes de volver a intentar.” | Mantener elección; releer proyecto/etapas; no repetir comando |
| 409 nota | “No pudimos agregar la nota.” “Revisá el estado {del proyecto} antes de volver a intentar.” | Borrador intacto y sin reenvío; releer el estado según BR-F14; si quedó archivado, compositor de solo consulta con el texto visible (§14.5, INV-F16) |
| 409 archivar/restaurar | “No pudimos completar esta acción. Revisá el estado {del proyecto} y de su {cliente}.” · Actualizar datos | No afirmar causa precisa; con customer inactivo conocido explicar ese dato por separado |
| 403 archivar/restaurar | “No tenés permiso para hacer esto.” “Si lo necesitás, pedíselo a un administrador.” (texto genérico vigente; sin contexto propio) | Aviso con foco, sin “Actualizar datos”. La acción rechazada (Archivar o Restaurar) no se vuelve a ofrecer mientras la ficha siga abierta, como 003; /me y ficha se releen y, si ya no está projects.manage, rige “Sin permiso” |
| 409 etapa en uso (S-13 de 002: eliminar o cambiar el tipo) | “No pudimos hacer ese cambio en las etapas.” “La primera etapa tiene que ser abierta, tiene que quedar al menos una de cierre ganado y una etapa en uso no se puede eliminar ni cambiar de tipo. Puede que otra persona las haya cambiado: actualizamos la lista.” | Reemplaza la descripción del contexto `stage` de 002 desde StageUsage (P-2, US-1.7); el mismo manejo de 002 (diálogo cerrado o error general de C-03, lista releída). La UI no consulta proyectos para anticiparlo |
| 409 quitar rol de {cliente} (S-22 de 003) | “No pudimos quitar el rol de {cliente}.” “Puede que sea su único rol o que tenga {proyectos} sin archivar.” | Solo al quitar el rol customer, desde RoleUsage (P-3): el 409 ya no prueba que fuera el único rol. Mismo manejo de 003 (toast, ficha releída, foco al disparador). Quitar otro rol conserva “No se puede quitar el único rol.” / “Para darlo de baja, archivalo.”. El texto se arma en la ficha con la terminología, no en messageForError |
| 409 capacidad y Project releído con false | “Todavía no disponible.” | Conservar operativa; quitar formulario de acción, foco al aviso; no persistir trabajo pendiente |
| 413 subida | “El archivo supera 15 MiB. Elegí uno más chico.” | Selección intacta para inspeccionar/cambiar; foco a error asociado |
| 415 subida | “Elegí una imagen JPEG o PNG, o un PDF.” | No confiar en extensión; selector disponible |
| 422 imagen/archivo | “No pudimos aceptar este archivo. Revisá que sea válido y cumpla los límites indicados.” | Límites visibles; servidor valida contenido/dimensiones |
| Archivo vacío (0 bytes), al elegir | “El archivo está vacío. Elegí otro.” | Sin pedido: bloquea “Agregar archivo”; error asociado al selector, que conserva el foco |
| Tipo declarado fuera de JPEG/PNG/PDF, al elegir | “Este archivo no parece ser JPEG, PNG ni PDF; puede que no lo aceptemos.” | Aviso, no error: deja enviar, porque el tipo declarado no es autoridad y el servidor decide por contenido; si responde 415, rige esa fila |
| 409 archivo nuevo | “No pudimos agregar el archivo.” “Revisá el estado {del proyecto} antes de volver a intentar.” | Selección intacta y sin reenvío; el próximo intento es otro comando con otro request_id; releer el estado según BR-F14; si quedó archivado, la sección pasa a solo consulta (§14.6) |
| Red/503 de comando enviado | “No pudimos confirmar si se guardó.” · Reintentar el mismo envío / Revisar ficha | No afirmar fracaso. Mismo request y payload si disponible; sin request, releer antes |
| Retiro 204 y limpieza pendiente | “Retiraste el archivo.” | Enlace removido; pendiente solo vista administrativa, no error de acceso |

Los textos entre comillas son el texto previsto: las palabras configurables aparecen como marcadores de §3.1 y todo lo demás es fijo, incluidos “ficha”, “etapa” y “nota”. Al implementar no se reemplaza un marcador por una palabra fija ni una palabra fija por un sinónimo. Un requestId **técnico** puede mostrarse como Código para soporte; no se muestra command request_id como secreto ni como prueba de autorización. Toast para éxito breve; advertencias importantes del cambio permanecen en FormAlert de ficha y se anuncian una vez.

### 13.2 Contextos y campos

Contextos nuevos: `project`, `projectCreate`, `projectUpdate`, `projectStage`, `projectArchive` (también para restaurar: sus textos de 403 y 409 son los mismos; `projectRestore` se agrega solo si alguno llega a diferir), `projectNote`, `projectAttachment`, `projectFinance`, `projectAdjustment`, `projectSchedule`, `projectOpening`, `projectCosts`. Scope de formulario `project` incluye name/customer_id/currency/currency_change_reason/address/estimated_delivery_date/description; `projectNote` body; `projectOpening` agreed_amount/collected_before/effective_date/reference_amount y anidados; `projectAdjustment` kind/description/amount/effective_date/reason; `projectSchedule` items.N.due_date/amount.amount_cents/amount.currency/basis_points/description y expected_revision.

required → “Completá este dato.”; too_long → máximo del campo en español; invalid_format → formato esperado; invalid_value → “Revisá este dato.” con ayuda del campo. Un error de índice se vincula a la fila del pedido **congelado**, aunque la UI haya cambiado; se bloquea reorganización durante envío. Si no existe campo visible (request_id/revisión/error no mapeado), FormAlert general en lugar de descartarlo. Nunca renderizar el valor rechazado de detail ni errores crudos de S3/SQL.

## 14. Pantallas y matriz de estados

Cada bloque de red distingue primera carga de refetch; los errores hijos no desmontan el trabajo. Las acciones aún no entregadas no aparecen antes de su fase; el contrato completo no implica botones prematuros. Las tablas son casos obligatorios para tasks, no implementación.

### 14.1 S-24 Tablero/lista (US-1.4/1.5/1.8, FR-007/014)

Orden: PageHeader con título configurable y Nuevo; búsqueda; selector Tablero/Lista; filtros; estado de actualización; resultados. Búsqueda rotulada **“Buscar por nombre, número o dirección”**, ayuda **“Para buscar por {cliente}, usá el filtro de {cliente}.”** No se promete buscar nombres de terceros con q de proyectos. Máximo 120 code points; Enter/blur asienta la consulta, sin submit de alta. Buscar no mueve foco a resultados. Resultado anunciado al asentarse, no por tecla.

Filtros: {Cliente} (C-17), Etapa (Todas + etapas activas), Estado ({Todos/Todas:proyecto} · {Abiertos/Abiertas:proyecto} · {Cerrados/Cerradas:proyecto}), Archivo ({Sin archivados/Sin archivadas:proyecto} · {Incluir archivados/Incluir archivadas:proyecto} · {Solo archivados/Solo archivadas:proyecto}) y casilla Solo entregas atrasadas. Valores por defecto: all/exclude/overdue false; no se cambia a solo abiertos silenciosamente. “Limpiar filtros” limpia filtros y búsqueda y reinicia páginas. Filtros se despliegan con botón aria-expanded en celular; cantidad de filtros activos es dato local, no número de proyectos. Una etapa con tipo cierre y overdue puede dar vacío válido; no se elimina el filtro sin explicación.

Decisiones P-F1/P-F2 A aprobadas: escritorio tablero, celular una etapa por vez; Lista disponible siempre. Cambio de viewport adapta presentación sin modificar URL/filtros ni perder búsqueda. Si view=list fue elegido explícitamente no se cambia por ancho. La elección “Etapa del tablero” en celular es presentación local (mobileStageId), distinta del filtro compartible stage_id. Con stage_id explícito muestra esa única etapa; sin él elige inicialmente la primera activa y permite recorrer las demás sin modificar URL ni filtros. Al ensanchar vuelve al tablero de todas las etapas del mismo filtro. Se anuncia la etapa mostrada y se ofrece Lista para ver todos los resultados de los filtros; no se deduce “abierta” a partir de etiquetas.

```text
Celular 320–639 px                       Escritorio (estructura, no aspecto final)
[ {Proyectos}            + Nuevo ]      [ {Proyectos}                        + Nuevo ]
[ Buscar por nombre/número/dirección ]  [ Buscar...                     Tablero | Lista ]
[ Tablero | Lista ] [Filtros (n)]        [ Cliente | Etapa | Estado | Archivo | Atraso ]
[ Etapa: nombre seleccionado       v ]  [ Etapa A ]        [ Etapa B ]       [ Etapa C ]
[ 20 cargados · Hay más ]               [ 20 cargados ]    [ Sin proyectos ]  [ Cargar etapa ]
[ P-0001 · Nombre del trabajo        ]  [ Tarjeta... ]     [ + Nuevo ]
[ Cliente · Entrega estimada         ]  [ Ver más ]
[ Etapa · tipo · Entrega atrasada    ]
[ Ver dirección                     ]
[ Ver más resultados                ]
[ Inicio | Agenda | Proyectos | Ajustes ]
```

La tarjeta (C-19) tiene un Link claro en número/nombre, cliente en texto, entrega/Sin fecha, etiqueta de etapa/tipo, atrasado/archivado si corresponden, moneda sin importe. P-F3 A aprobada: dirección bajo “Ver dirección” si existe, expandible por tarjeta, sin navegar; no truncar el nombre del cliente para inventar una segunda línea secreta. No hacer toda la tarjeta un botón que contenga otros botones. El enlace de nombre permite abrir en otra pestaña con comportamiento nativo.

Tablero por etapas: encabezados h2, listas ul/li; ningún role=application/grid de kanban ni requisito de arrastrar. C-21 se abre desde ficha; en F2 una acción secundaria “Cambiar etapa de {número}” puede estar en menú de tarjeta, con retorno de foco explícito. No se habilita durante placeholder o query invalidada. El número de cargados se refiere a filas deduplicadas visibles, **nunca** total de la empresa. Columnas sin consulta dicen “Cargar etapa”, no “0”. Un fallo en una columna no convierte el tablero completo en error ni vacía otras.

| Estado | Lista | Tablero |
|---|---|---|
| Idle | Filtros de URL normalizados; caché autorizada puede mostrarse | Etapas sin pedir trabajos todavía; encabezados y Cargar etapa |
| Primera carga | 5 skeletons con nombre accesible “Cargando {proyectos}”, sin número total | Skeleton de etapas; luego skeleton en cada columna solicitada; no simular etapas por rubro |
| Refetch / búsqueda pendiente | Conservar filas, aria-busy y “Actualizando resultados…”; sin acciones de cambio sobre placeholder | Solo columna afectada marcada; filtros nuevos no conservan tarjetas como si fueran del nuevo filtro |
| Empty sin filtros | “Todavía no hay {proyectos}.” · “{Nuevo/Nueva:proyecto} {proyecto}” | “No hay {proyectos} en esta etapa.”; Nuevo crea en la etapa inicial, ayuda visible si la columna no es inicial |
| Empty filtrado | “No encontramos resultados con estos filtros.” · Limpiar filtros; “Buscar también en {archivados/archivadas:proyecto}” si exclude | Igual por columna/filtro; no etiqueta de total cero no verificado |
| Error inicial | ErrorState con Reintentar; filtros intactos | Error de etapas bloquea tablero/selector; Lista sigue disponible porque sus Project traen stage. Error de columna tiene Reintentar propio |
| Error Ver más | Filas conservadas y error debajo | Igual por columna |
| Success | Orden number DESC/id DESC, deduplicado, {n} cargados; botón si has_more | Mismo orden dentro de cada etapa; orden de columnas de configuración |

**Foco de paginación**: mientras envía, Ver más conserva foco con aria-disabled y handler sin doble petición. Si quedan más resultados se queda allí; si ya no quedan y entraron filas, primer enlace nuevo; si no entró ninguna fila y no quedan más, h2 Resultados (o h2 de columna); si no entró ninguna y todavía hay más, conserva botón y anuncia “No se agregaron resultados nuevos.”. Si la persona ya movió el foco, no se lo roba. Error: Reintentar de esa lista. El DOM no mezcla h2 de una etapa con otra; la LiveRegion anuncia nombre de etapa y cantidad agregada.

### 14.2 S-25 Alta normal y C-17 selector de cliente (US-1.1/1.6, FR-001/008/013)

```text
[ ← Proyectos ]
Nuevo proyecto
[ Nombre del proyecto *                   ]
[ Cliente * · Buscar y elegir              ]
[ Moneda *          ARS | USD              ]
[ Entrega estimada (opcional)              ]
[ Más datos                               ]
  Dirección (opcional)
  Descripción (opcional)
[ Guardar ] [ Cancelar ]
Comienza en «{etapa inicial}». El número se asigna al guardar.
```

Nombre/Cliente/Moneda visibles, entrega visible opcional, dirección/descripción en Más datos. Default moneda base de /me (ARS/USD), sin equivalente, monto ni etapa editable. Nombre vacío salvo prefill explícito en state desde búsqueda; no prellenar automáticamente una dirección como nombre. Cliente preseleccionado desde S-22 se relee por UUID; un archivado/rol inactivo no se conserva como selección válida. Si falla validación remota, conservar nombre/moneda y pedir elegir; no guardar con referencia incierta. La etapa inicial es informativa: primera etapa de la lista confirmada; el servidor la decide al confirmar. Si faltan etapas por error de lectura, “La etapa inicial se asigna al guardar” y alta sigue posible; no una etapa ficticia.

El único propósito de S-25 es cargar. Declara foco inicial al nombre con useInitialFocus; si llegó nombre prellenado, al selector de cliente. RootLayout decide foco de llegada; form tiene nombre accesible “{Nuevo/Nueva:proyecto} {proyecto}”. Edición S-27 usa h1. No prometer que Safari abre el teclado al enfocar programáticamente.

**C-17** es selección en el lugar: input de búsqueda con label, 300 ms, resultados como lista de botones/radios nativos con nombre y contacto principal permitido por 003 para desambiguar; no combobox ARIA improvisado. Al elegir se muestra un resumen con nombre y “Cambiar {cliente}”. La búsqueda del selector usa q ≤ 100 y role=customer/include_archived=false. El filtro rol excluye roles retirados; validar de nuevo al POST. Ver más por 20, con foco como §14.1. No necesita descargar todos los clientes ni acceder a empleados/proveedores ocultos.

Si no existe el cliente, enlace explícito “Cargar {cliente} en Agenda (otra pestaña)” a /parties/new?role=customer. Conserva el formulario actual en su pestaña; al volver, “Actualizar {clientes}” relee resultados. No se inventa un callback de creación, ni se duplica el formulario de 003. No se envían datos personales en el enlace. Si el navegador no conserva la pestaña, el guard de salida protege cambios; no se promete restauración tras recarga.

| Estado | S-25 / guardado | C-17 |
|---|---|---|
| Idle | Formulario editable; sin number provisional ni pedido POST | Sin selección, primera página al abrir selector; placeholder no sustituye label |
| Loading inicial | Solo preselección/labels si faltan, resto conservado | Skeleton “Cargando {clientes}”; no lista vacía silenciosa |
| Loading envío / refetch | Guardando…; campos congelados, no doble click; no guardar offline | Búsqueda anterior marcada; elegir deshabilitado para término no confirmado |
| Empty | No aplica a formulario; no cliente elegido es campo requerido | “No encontramos {clientes}.” · Cargar en Agenda / cambiar búsqueda |
| Error | 422 campo/resumen, 404/409 referencia genérica, error incierto con mismo request | Error local Reintentar; no desmontar el formulario |
| Success | 201 siembra ficha y replace; toast “Creaste {el proyecto}.”, warnings en ficha | Selección confirmada cierra resultados y devuelve foco al resumen/Cambiar cliente |

El submit congela ProjectCreate y request_id nuevo. Reintento explícito idéntico conserva ambos; 201 reenvío abre el mismo número. No ofrecer “Guardar de nuevo” con id distinto frente a timeout. Recarga pierde borrador: guard beforeunload según patrón existente, no IndexedDB.

### 14.3 S-26 Ficha operativa (US-1/6/7; FR-002/006/011/016)

```text
[ ← Proyectos ]                         [ Editar ]
P-0001 · Nombre del trabajo
Cliente: nombre [Ver en Agenda]
[ Etapa: nombre · Abierta / Cerrado ganado / Cerrado perdido ]
[ Cambiar etapa ]            [ Entrega estimada · Entrega atrasada ]
[ Archivado · Restaurar ]    (solo si corresponde)
Datos | Etapas | Moneda | Notas | Archivos | Comercial | Cuotas | Costos*
[ h2 de sección seleccionada + su contenido ]
[ Archivar ]
* Costos solo con permiso; Comercial/Cuotas explican su disponibilidad.
```

El h1 incluye number y name y fija document.title con la empresa. El dato customer.name proviene de Project y preserva consulta histórica aunque el tercero ya no se vea en Agenda. Se muestran “{Cliente} {archivado/archivada:cliente}” / “Rol de {cliente} retirado” según sus flags, sin inferir otros roles. Datos: dirección, entrega, descripción, moneda, origen (“{Cargado/Cargada:proyecto} en curso” solo origin ongoing), creado/actualizado en zona de empresa. Nulos: “Sin dirección”, “Sin fecha de entrega”, “Sin descripción”; no cero ni fecha inventada.

La navegación de secciones es una lista de enlaces con aria-current, que envuelve a 320 px; no una hilera obligatoria horizontal. Activar section cambia query param y foco al h2 de sección como acción explícita; cargar/refrescar contenido no roba foco. Solo la sección seleccionada monta su query de listado; Project permanece para cabecera. Si se llega a section=costs sin permiso se informa Sin permiso en esa región y no se hace request. Si se llega a comercial/cuotas con capacidad false se muestra aviso estable; no se transforma en recurso vacío.

| Estado | Cabecera/ficha | Sección remota |
|---|---|---|
| Idle | Entra con caché confirmada de alta o última consulta | Idle hasta elegir sección; no múltiples llamadas ocultas |
| Primera carga | Skeleton de cabecera con “Cargando {proyecto}” | Skeleton de la sección, conserva navegación |
| Refetch | Contenido anterior marcado actualizando; edición/etapa esperan revisión confirmada cuando invalidada | Solo lista hija aria-busy; error no derriba cabecera |
| Empty | No existe ficha vacía válida; 404 es error neutral | Mensaje propio por sección, tabla abajo |
| Error | ErrorState, 404/403 neutros; “Volver a {proyectos}” | Reintentar local, mantiene datos y navegación |
| Success | Datos autorizados; flags/etapa de servidor | Lista/versión correspondiente con paginación y acciones permitidas |

**C-21 Cambiar etapa**: FormDialog con todas las etapas activas, nombre/tipo textual, actual marcada, un destino seleccionado; cancelar/Esc antes de enviar. Etapa actual seleccionada no envía pedido, cierra sin éxito ficticio. Destino abierto permite corrección libre; si proyecto cerrado, explica “Vuelve a quedar {abierto/abierta:proyecto}” y cliente debe estar activo. Si cliente inactivo conocido no se ofrece guardar reapertura; enlace resolver en Agenda, nunca restauración automática.

Al elegir cierre, P-F4 A aprobada: aviso integrado dentro de “Cambiar etapa”, antes de guardar con el único botón confirmar. Con resumen vigente conocido: saldo positivo “Cerrar no cancela el saldo pendiente de {importe}”; saldo cero conocido “Cerrar no modifica los cobros ni la deuda”; saldo negativo “Hay saldo a favor de {importe}; el cierre no lo modifica”. Sin resumen disponible/actualizado: “Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.” El cierre sigue permitido; no hacer una consulta de costos. Pasar a perdido explica conservar deuda, sin enlazar una ruta de corrección de 007 aún no diseñada. Tras 200, warnings pending_balance/financial_unavailable se muestran en ficha, incluso si no hubo aviso previo, con estos textos aprobados el 2026-12-10: pending_balance → “Cerrar no cancela el saldo pendiente.”; financial_unavailable → “Todavía no podemos verificar el saldo. Cerrar no cancela lo que quede pendiente.”

Lista de etapas no confirmada por isListUnconfirmed: mantener selector visible pero submit bloqueado con explicación/Reintentar; no usar su posición vieja como destino. Al desaparecer el aviso con foco en Reintentar, pasarlo al selector/Guardar. Un 409 no prueba si falló revisión, etapa, cliente o capacidad: mantener diálogo y elección, actualizar ambas lecturas para revisar; reenvío requiere nueva acción explícita. Pending no cierra con Esc; 401 sale centralmente igual.

**Foco al mover desde tarjeta**: cuando el movimiento confirmado saca la tarjeta de su columna o filtro, el contenedor fija returnFocusRef al h2 estable de la columna de origen **antes de cerrar** C-21; si esa columna ya no existe, al h2 Resultados del tablero/lista, que permanece montado fuera de las filas. No se espera que useOpenerFocus invente un fallback: el hook real solo enfoca un destino conectado. Si la fila sigue visible y el trigger está conectado, vuelve a él. Si el usuario ya llevó el foco fuera durante una actualización no modal, no se lo roba. Cancelar/no-op conserva el disparador original.

**C-22 historias**: Etapas y Moneda separadas, más reciente primero; páginas de 20. Primer StageChange con from=null se muestra “{Creado/Creada:proyecto} en {to.name}”; otros “De {from.name} a {to.name}”, autor/fecha/tipo **snapshots**, no nombre actual de configuración. Moneda muestra anterior → nueva, motivo completo texto plano, autor y fecha; sin evento inicial ni equivalencia calculada. Ambos roles leen también archivados. Cero cambios de moneda: “La moneda no cambió desde el alta.”; historia de etapas vacía: “No hay cambios de etapa para mostrar” sin inventar evento; se registra como caso anómalo si falta inicial prometida, sin falsificarla.

| Estado C-21/C-22 | Presentación |
|---|---|
| Idle | Diálogo cerrado / historia no elegida |
| Loading | C-21 lista/submit con estado de lectura/envío; C-22 skeleton de lista |
| Empty | Sin etapas: explicar no disponible y Reintentar, sin destino ad hoc; historia sin filas: textos anteriores |
| Error | C-21 FormAlert dentro, foco; C-22 error solo de esa historia, páginas previas si Ver más |
| Success | 200 aplica ProjectResult y anuncia cambio; historias renderizan nombres/autor/fechas preservados |

### 14.4 S-27 Editar datos e historial de moneda (US-1.2/1.9/1.10, FR-016)

Mismo C-18 de alta, todos los campos opcionales desplegados; h1 “Editar datos”. Carga ProjectResult y guarda una base/revisión. Refetch con dirty no resetea campos; si cambió revisión, aviso “Hay datos nuevos para revisar” con acción de comparar/descartar explícita. No enviar PATCH vacío: si nada cambió, Guardar vuelve a ficha sin request ni toast de edición.

Cliente/moneda incluyen ayuda permanente: **“Se pueden corregir antes de comprometer {el proyecto}. Desde {el primer/la primera:presupuesto} {presupuesto} {enviado/enviada:presupuesto}, {el cliente} queda {fijo/fija:cliente}. Los importes y planes guardados pueden impedir ambas correcciones.”** No se usan origin normal, history vacía ni capability false como prueba de corregibilidad. Cambiar otros datos sigue posible con cliente archivado si proyecto no archivado.

Moneda distinta de base muestra textarea obligatorio “Motivo del cambio de moneda” y aviso: **“No convierte precios ni movimientos. Los borradores deben revisarse; {los presupuestos} {enviados/enviadas:presupuesto} anteriores dejan de poder aprobarse y sus enlaces se revocan. Volver a la moneda anterior no {los/las:presupuesto} rehabilita. Si necesitás cotizar de nuevo, emití {otro/otra:presupuesto} {presupuesto} con fechas nuevas.”** Guardar cambio de moneda abre ConfirmDialog de confirmación con este resumen; el motivo se carga en el formulario, nunca dentro de ConfirmDialog ni en URL. Cancelar devuelve foco a Moneda, conserva motivo. Confirmar congela ProjectUpdate/revisión y envía un solo PATCH; falla deja todo el formulario, sin cambiar cabecera optimistamente.

Warnings: draft_quotes_currency_changed → “Se actualizó la moneda de los borradores. Revisá sus precios.”; sent_quotes_invalidated → “{Los presupuestos} {enviados/enviadas:presupuesto} anteriores ya no se pueden aprobar y sus enlaces se revocaron. Emití {uno nuevo/una nueva:presupuesto} con sus propias fechas.” Ambos persistentes en ficha tras replace, con lectura de historial disponible. No mostrar warnings por anticipación como hecho consumado.

| Estado | Qué ve / acción |
|---|---|
| Idle / primera carga | Skeleton de edición; no formulario poblado con datos parciales de tarjeta |
| Loading / envío | Guardando… y campos congelados, conservar retorno de foco |
| Empty | No existe formulario vacío de edición; 404 maneja recurso no encontrado |
| Error 422/409/503 | Campos/resumen/aviso incierto según §13, sin pérdida de borrador ni auto-merge |
| Success | Respuesta ProjectResult, ficha replace y toast “Guardaste los cambios.”; warnings persistentes |
| Archivado detectado | Aviso de solo consulta con Ir a ficha; no editar y devolver foco al aviso si el servidor lo informó durante envío |

Error de cliente después de primer envío: explicar regla conocida como posibilidad, no como causa exacta de cualquier 409. Cuando el servidor sigue negando y ya se conoce el contexto por trabajo del usuario, instrucción: cancelar/anular lo correspondiente con motivo en su módulo, archivar y crear otro. No prometer que archivar solo documenta esa causa ni transferir presupuestos/deuda.

### 14.5 C-23 Notas (US-6.1, FR-006)

Texto plano hasta 2.000 code points; textarea rotulada Nota, ayuda **“La ven quienes trabajan en {este proyecto}. Una vez guardada se corrige agregando otra nota.”** Botón “Agregar nota”; más reciente primero con autor/fecha incluso desactivado, espacios/saltos preservados. No enlace Editar/Borrar. En cerrado se permite; archivado muestra solo lectura y Restaurar en el aviso común, sin duplicar acción si cliente impide.

| Estado | Lista / compositor |
|---|---|
| Idle | Lista seleccionada y campo vacío; no envío por blur |
| Primera carga | Skeleton lista; compositor puede prepararse si Project confirmado no archivado |
| Refetch/envío | Lista anterior marcada; Agregando…; texto congelado del intento |
| Empty | “Todavía no hay notas.” · “Agregá la primera nota.” si permitido; en archivado no invita a escribir |
| Error lectura | Reintentar lista; borrador intacto |
| Error escritura | 422 junto al body; 409 con el texto “409 nota” de §13.1; red/503 incierto mantiene mismo texto/request_id |
| Success | 201 nota confirmada, refresca primera página y Project; limpiar texto solo ese intento; foco vuelve a Nota y anuncio “Agregaste la nota.” |

Si la persona modificó texto después de un fallo conocido, el siguiente intento válido es nuevo comando. Si el resultado es incierto el texto enviado se conserva congelado y se ofrece el mismo envío; consultar la lista no prueba por similitud que sea ese request. Un autor/nombre/texto malicioso se renderiza escapado, sin HTML ni auto-link que modifique contenido.

### 14.6 C-24 Archivos (US-6.2 a 6.6, FR-006, SC-004)

Selector nativo de un archivo con tipos JPEG/PNG/PDF y alternativa de cámara que permita el dispositivo; **no forzar capture** ni impedir elegir de galería. Ayuda visible: **“JPEG, PNG o PDF, hasta 15 MiB (15.728.640 bytes). Imágenes de hasta 12.000 px por lado y 40 millones de píxeles. Se guarda el original y puede conservar datos de cámara o ubicación. Lo ven ambos roles de la empresa. Los comprobantes financieros se cargan en su sección protegida.”** PDF: descarga, no visor embebido; no promesa de antivirus.

Al elegir, la UI rechaza sin pedido los bytes cero (“El archivo está vacío. Elegí otro.”) y el exceso (texto de 413). El tipo declarado fuera de JPEG/PNG/PDF solo **avisa** (“Este archivo no parece ser JPEG, PNG ni PDF; puede que no lo aceptemos.”) y deja enviar, porque el tipo que declara el selector no es autoridad y puede faltar. El servidor verifica firma/dimensiones (§13.1). No usar canvas/createImageBitmap ni decodificar la imagen de 40 M píxeles para validación preventiva. No comprimir, recortar, reorientar ni usar la función de saneamiento de logo: el original se preserva por decisión P-5. No precargar contenido de cada archivo ni generar miniaturas. Filas con download_name generado, tipo, bytes legibles, dimensiones si llegan, autor/fecha; nombre original solo en selección local, nunca guardado ni prometido en ficha. La parte `file` del multipart viaja con un nombre neutro fijo (`file`), no con el original: el servidor lo ignora y así el nombre no sale del dispositivo (DD-F20). Formatos: tipo “Imagen JPEG”, “Imagen PNG” o “PDF”. El tamaño va en unidades binarias con separadores es-AR: “1 byte” o “{n} bytes” por debajo de 1 KiB, después “{n} KiB” y desde 1 MiB “{n} MiB”, con hasta un decimal **redondeado hacia arriba**, para que un archivo que supera el límite nunca se lea “15 MiB”. Las dimensiones van como “{ancho} × {alto} px”. La selección local muestra “{nombre original} · {tamaño}”.

**Abrir/descargar** es acción explícita que pasa por una lectura autenticada de contenido en la capa api. Se normalizan 401/403/404/503 antes de mostrar resultado, para conservar la salida central de sesión y mensajes. Al éxito, imagen puede abrirse como Blob URL en una pestaña nueva iniciada por el gesto del usuario; PDF usa descarga del Blob/nombre generado. No guardar bytes en QueryCache ni storage. Cerrar pestaña o reemplazar/descartar recurso revoca Object URL con liberación que no rompa una descarga en curso; sesión finalizada los revoca. La pestaña nueva se abre después de leer, no antes: no se abre una pestaña vacía en el gesto. Si el navegador la bloquea (puede pasar cuando la lectura tarda y el gesto ya no habilita ventanas nuevas), es el comportamiento aceptado, no un error (DD-F21). La fila muestra “El navegador no abrió una pestaña nueva.” y los enlaces explícitos “Abrir imagen”, descrito por ese texto y con el foco, y “Descargar”. Usan ese recurso local mientras la pantalla siga autorizada y la fila siga activa. El costo de leer un original completo (hasta 15 MiB) se acepta para conservar control de errores; no es precarga ni preview de toda la lista. La implementación debe probar descarga real y ciclo de revocación, sin afirmar soporte solo por jsdom. La lectura pide el contenido **sin caché HTTP del navegador**, con el modo de caché `no-store` del fetch. “Cero bytes guardados en caché” (T-004-F402) incluye la caché HTTP, además de QueryCache, storage y SW: `private, no-cache` deja que el navegador guarde el original y lo conserve después de salir de la sesión. Desde la SPA se renuncia al 304, así que cada apertura descarga el original completo. El 304 del contrato (ADR-011/ADR-036) sigue disponible y el E2E lo prueba por API (DD-F19). Etiquetas: imagen “Abrir” y PDF “Descargar”, con nombre accesible “Abrir {download_name}” / “Descargar {download_name}”; mientras lee, “Abriendo…” / “Descargando…”, sin porcentaje. **Lectura y retiro**: una lectura que empezó antes de un retiro hecho en otra sesión puede terminar y se abre, como admite el contrato. En cambio, cuando esta pantalla confirma el retiro de ese archivo (204, o 404 al retirar), cancela su lectura en curso y descarta el resultado. Cuando una relectura de la lista muestra el archivo retirado o ausente, se revoca su recurso local y desaparecen sus enlaces (BR-F17, INV-F14).

Subida multipart file/request_id, indicador indeterminado **“Subiendo archivo…”**, sin porcentaje inventado por fetch. El pedido se cancela con “Cancelar carga”. El resultado incierto lleva un título según la causa y la misma descripción. Al cancelar: **“Dejamos de esperar la carga.”**; por red, 5xx o respuesta perdida: **“No pudimos confirmar si se guardó.”** En ambos casos sigue **“Puede haberse guardado: actualizá los archivos o reintentá el mismo envío.”**, con tres acciones. “Reintentar el mismo envío” recibe el foco. “Actualizar archivos” relee la lista. “Elegir otro archivo” descarta el intento incierto y devuelve el foco al selector; esa advertencia describe su nombre accesible y es el aviso que exige §11.4. No decir “No se guardó” por AbortError. File/request_id siguen en memoria para reenvío idéntico; cambiar archivo después de resultado incierto requiere resolver ese intento. No cola offline ni nuevos timeouts/slots. Elegir de a uno es forma del request, no cuota de archivos del proyecto. El selector se rotula “Elegir archivo” y el envío, “Agregar archivo”. Mientras sube o hay un intento incierto, el selector queda deshabilitado: cambiar de archivo exige resolver el intento. Salir de la sección o de la ficha pide confirmación con el diálogo de salida existente y textos propios: **“El archivo todavía no está confirmado. ¿Salir igual?”** / **“Puede guardarse o haberse guardado. Si salís, no vas a poder reintentar el mismo envío: al volver, revisá los archivos antes de agregarlo de nuevo.”** · Salir / Quedarme. Al recargar o cerrar rige el aviso nativo del navegador. Un archivo elegido y no enviado no activa la confirmación. La salida central por 401 no se bloquea. Éxito: toast **“Agregaste el archivo.”** y foco al selector.

Retirar: ConfirmDialog “¿Retirar este archivo?” / “Deja de estar disponible en {el proyecto}. Se conserva la referencia de su retiro.”; confirmar solo si can_remove; 204 quita enlace/fila activa y entrega foco a siguiente archivo, anterior o h2 Archivos, en ese orden. Con 403 acción específica desaparece a aviso sin revelar autorías ajenas, foco al aviso; 404 actualiza lista y mismo fallback. Retirar de archivado sigue permitido.

Administrador: control “Mostrar retirados” envía include_removed=true y solo muestra metadatos, removed_at y cleanup_pending. Retirado nunca tiene Abrir/Descargar. Pendiente muestra **“Retirado; limpieza pendiente · {fecha}”**, botón “Reintentar limpieza” ejecuta DELETE del mismo id; 204 se informa “La solicitud de limpieza terminó; actualizá para comprobar su estado” hasta releer cleanup_pending. El servidor puede retornar 204 aun si falla borrado físico: no prometer “Eliminado de S3”. Sin pendiente solo “Retirado · {fecha}”. {fecha} es removed_at en la zona de la empresa, con el mismo formato que autor/fecha. “Retirado” concuerda con “archivo”, concepto fijo de §3.1, y va literal; no restaurar archivo.

| Estado | Lista | Selección/envío/contenido |
|---|---|---|
| Idle | Sección sin seleccionar no consulta | Sin File, no Subir habilitado |
| Loading inicial | Skeleton 3 filas | Selección local posible si Project confirmado; contenido solo al accionar |
| Refetch | Lista conservada, aria-busy | Subiendo/Abriendo… sin porcentaje; controls de esa acción sin doble envío |
| Empty | “Todavía no hay archivos.”; archivado sin invitar a subir | Selección no es upload confirmado |
| Error | Reintentar propio, otras secciones siguen | Tipo/bytes/422 asociados; 409 con el texto “409 archivo nuevo” de §13.1; S3 503 recuperable; incierto mantiene File/request, abort no prueba rollback |
| Success | Metadata autorizada; paginación 20, no thumbs | 201 limpia input solo confirmado, actualiza lista/revisión, toast “Agregaste el archivo.” y foco al selector; download no cambia proyecto |

### 14.7 C-25 Archivo/restauración (US-7, FR-011)

Archivar en ficha, separado de Editar/Cambiar etapa: ConfirmDialog con **“¿Archivar {este proyecto}?”** y **“Deja de aparecer en las listas habituales. Conserva su etapa, notas, archivos y operaciones. No cancela {presupuestos} ni deuda.”** Sin campo de motivo obligatorio inventado. Puede estar abierto o cerrado y tener saldo; no bloquea por dinero ni invoca anulación.

200 ProjectResult mantiene ficha, muestra aviso “{Archivado/Archivada:proyecto}: solo consulta. Para agregar o editar, {restauralo/restaurala:proyecto}.” y Restaurar; Editar/Cambiar etapa/Agregar desaparecen. Foco al aviso con tabIndex -1, no al botón retirado ni body. Botón Volver conserva archived=exclude del origen: puede salir de la lista y sigue teniendo ficha. Restore no cambia etapa ni número. Con cliente conocido inactivo según el Project confirmado, “Restaurar” **sigue disponible** y, junto a él, una explicación con “Ver en Agenda” que lo describe (aria-describedby): con `customer.archived`, “{Cliente} {archivado/archivada:cliente}: para restaurar {este proyecto}, primero {restauralo/restaurala:cliente} en Agenda.”; con `role_active` false y sin archivado, “Rol de {cliente} retirado: para restaurar {este proyecto}, primero agregá ese rol en Agenda.”. Con ambos rige la de archivado. No se bloquea como la reapertura de C-21: esos datos pueden estar viejos (al volver de Agenda dentro de los 30 s de frescura la ficha no se relee) y un rechazo no cuesta nada: decide el servidor, su 409 usa el texto neutro de §13.1 y relee la ficha. No cambiarle cliente a un archivado para esquivar la regla. Tras un 200 de restaurar, foco a “Archivar”, como 002/003. Toasts tras un 200 que cambia el estado: “Archivaste {el proyecto}.” / “Restauraste {el proyecto}.”; ninguno en no-op (no hay pedido) ni en rechazo.

| Estado | Acción/aviso |
|---|---|
| Idle | Archivar o aviso archivado; estado viene de Project |
| Loading | Archivando…/Restaurando…; no doble pedido; confirmación con cancel deshabilitado solo mientras envía |
| Empty | No aplica; sin Project no hay acción |
| Error | 409 neutral conserva estado previo y ofrece releer; 401 global; 403 con la fila “403 archivar/restaurar” de §13.1 (aviso con foco; esa acción deja de ofrecerse mientras la ficha siga abierta); 404 según §13.1, sin ficha en caché; red/5xx “No pudimos confirmar si se guardó.” y comprobar el estado, sin reenvío |
| Success | ProjectResult confirmado; toast “Archivaste {el proyecto}.” / “Restauraste {el proyecto}.” y aviso/acciones actualizados; foco al aviso tras archivar y a “Archivar” tras restaurar; no historia ni auditoría optimista |

Repetir estado ya alcanzado es no-op servidor incluso con revisión vieja en archivo/restauración; la UI no manda request si ya conoce que no cambió. Excepción dependiente: opening anulado deja proyecto no restaurable por regla backend; Project no expone flag terminal, por eso un 409 no se traduce a motivo preciso inventado (H-F2).

### 14.8 S-22 de 003: proyectos de un cliente (US-1.8, FR-014)

Sección nueva con h2 configurable y misma query listProjects customer_id, archived=exclude, status=all, limit 20. Solo si rol customer está visible/activo o se consulta una relación histórica accesible; no se usa que “es un proveedor” para deducir existencia de proyectos. En un tercero archivado puede consultarse relación histórica; “{Nuevo/Nueva:proyecto} {proyecto}” se omite mientras archived o rol no activo. Si la ficha visible ya no tiene customer pero la sección se abrió con un enlace histórico, no se fuerza otro permiso ni se muestra la sección a todos los proveedores: Ver todos queda accesible desde S-24 por filtro UUID autorizado.

Idle/carga/success/empty/error/refetch y Ver más como S-24, con encabezado de esta sección como fallback. Mensaje vacío “No hay {proyectos} para {este cliente}.”; botón “Ver {todos/todas:proyecto}” va a /projects?customer_id={id}; “{Nuevo/Nueva:proyecto}” a /projects/new?customer_id={id}. No incrustar Project[]/saldos/costos en el tipo Party ni crear otro endpoint de terceros. No importar una feature desde otra: lectura compartida api/projects.ts y componente de presentación por props (§10).

### 14.9 C-26 Resumen comercial y ajustes (US-2, P-6 A; F7 dependiente)

En núcleo: aviso Todavía no disponible según capability; ningún importe placeholder. Cuando financial_summary=true, GET finance muestra Monto/Cobrado/Saldo en moneda de proyecto y as_of; fuente none real permite cero conocido, ongoing indica alta en curso, approved_quote solo cuando 005 activa su aprobación. Saldo negativo: Saldo a favor con magnitud; cobrado firmado/compensaciones no se recorta a cero; collected_basis_points null muestra “Porcentaje no aplicable”, mayor que 10.000 muestra valor real y no limita al 100 %. No dibujar barra engañosa con ancho ilimitado: se prefiere texto exacto.

Cobros: fecha, received y applied con monedas explícitas, active/voided/compensating como Vigente/Anulado/Compensación. Ningún link a caja ni botón Registrar cobro hasta diseño propio de 007. Ajustes: description, importe, effective_date, author, voided_at/void_reason y created_at; misma lectura comercial para Operador. Botones Adicional/Bonificación solo con permiso/capabilities; diálogo con concepto, importe positivo, fecha, moneda fija del proyecto y ayuda **“Este concepto y el motivo de anulación se comparten con el Operador.”** Anular requiere motivo y movements.void; no editar/eliminar el original. No se deduce permiso de anular desde adjustments=true.

| Estado | Resumen / listas / formulario |
|---|---|
| Idle/no capacidad | Aviso explícito; no requests de hijos |
| Loading inicial/refetch | Skeleton sin ceros / último snapshot marcado; errores por sección |
| Empty conocido | Finance none con cero real; lista “Todavía no hay cobros/ajustes”; sin fuente base no crear ajuste |
| Error | 409 releer capacidades, 503 Reintentar lectura, 422 campos; comando incierto mismo request sin nuevo efecto |
| Success | Valores backend con as_of; adjustment_history puede true y adjustments false; operadores solo lectura |

### 14.10 S-28 Alta en curso y C-28 anulación (US-4; F7/007 dependiente)

Alta en una pantalla: mismos datos operativos, fecha efectiva no futura, monto acordado positivo, cobrado antes del sistema entre 0 y monto, moneda fija para ambos ARS/USD, equivalente de referencia opcional positivo en otra moneda. Ayuda **“Registra el acuerdo y lo cobrado antes de usar el sistema. No mueve la caja. No lo cargues también como saldo inicial general {del cliente}.”** Sin selección de cuenta ni factura/presupuesto ficticio. Un solo POST ongoing atómico; creación normal no se usa como primer paso reparable.

No se ofrece durante F1–F6; permiso insuficiente se revalida con patrón de §6.2. Disponibilidad global no conocida se maneja al enviar, con explicación de dependencia y sin borrador persistido. Anular alta inicial en ficha ongoing, solo con movements.void, formulario de motivo y confirmación “Anular alta inicial y archivar”; se advierte que no queda restaurable ni crea caja. El servidor decide si hay posteriores; 409 informa revisar operaciones, sin anulaciones en cascada automáticas.

Matriz: idle formulario limpio; loading campos congelados y Guardando; empty no aplica a formulario; error 422 por campo, 409 no disponible/estado sin adivinar causa, incierto mismo request; success OngoingProjectResult siembra project/finance y replace; anulación devuelve ProjectResult archivado, sin inventar estado terminal que el DTO no expone. Su verificación requiere ongoing real con 007; MSW no acredita dinero.

### 14.11 C-27 Cuotas/versiones y S-29 editor (US-3; F8/007 dependiente)

Sin capacidad: Todavía no disponible. Con capacidad: leer vigente y versiones por separado. Vigente 404 puede coexistir con historia 200 no vacía: **“Sin plan vigente. Se conservan los acuerdos anteriores.”** Filas de vigente muestran fecha, concepto opcional, importe original, cubierto, pendiente y estado backend Pagada/Parcial/Pendiente/Vencida. overdue conserva cubierto; fecha hoy no vence. Tabla amplia se transforma a tarjetas <dl> en celular, sin scroll horizontal obligatorio.

Editor en una pantalla con 1–60 filas, fecha y modo “Importe” o “Porcentaje”, input decimal, concepto opcional. Porcentaje 0,01–100,00 con hasta dos decimales se transforma a basis_points por texto/enteros; no parseFloat, no recalcular en cada render el acuerdo guardado. Ayuda “El porcentaje se convierte a centavos al guardar, con el monto actual. Los adicionales no cambian estas cuotas.” UI puede mostrar suma provisional solo de importes exactos de una moneda con suma segura; base/diferencia definitiva, cobertura y proyección provienen de respuesta. No hace falta un endpoint preview inexistente.

Agregar fila enfoca Fecha nueva; quitar enfoca Fecha siguiente/anterior o Agregar cuota; no arrastre ni reorder requerido por backend. Se conserva orden de filas para empates de fecha. Límite 60 explica por qué no hay Agregar; no limita versiones. Al reemplazar: “Guardás un nuevo acuerdo. El anterior queda en el historial. No cambia lo cobrado ni la deuda.” Diferencia signed backend se redacta por magnitud: “Falta distribuir {importe}” si positiva; “Las cuotas superan el monto en {importe}” si negativa; sin exigir igualdad ni ocultar proyección limitada. El usuario decide corregir en nuevo guardado; servidor puede warning sin bloquear.

Historia: versión, base, cuotas originales, created_by/at, estado Vigente/Reemplazado/Retirado, ended_by/at. Ninguna cobertura histórica aplicada con cobros actuales, ningún botón Reactivar/Editar esa versión. Quitar vigente usa RevisionRequest, confirma conservar historia/no cambiar deuda; 204 relee y foco a h2 Plan de cobros. Archivado solo consulta, versiones incluidas.

Matriz: idle/no capability aviso; loading inicial skeleton sin cuotas ficticias, refetch conserva marcado; empty 404 vigente y/o 200 historia vacía según cada recurso; error lectura Reintentar local, 409 conserva borrador/revisión, 422 enlaza fila congelada, no auto-replace; success ScheduleView/VersionList y revisión confirmadas. Guardar usa PUT en una operación, no guarda fila por fila. Aprobación con cuotas en 005 no usa esta ruta como segundo pedido: frontera atómica de backend, diseño propio pendiente.

### 14.12 C-29 Costos/margen (US-5; F9/006/007 dependiente)

Operador no recibe requests, campos, contadores, filas ocultas ni enlaces de esta sección. Administrador sin capacidad ve aviso, nunca costo cero. CostView muestra imputaciones por hecho (compra/cargo/gasto), categoría/nombre, fecha, descripción e importe; totales del servidor abarcan todas las páginas, no suma local de 20. Pagos no generan otra fila de costo en esta UI.

Cada moneda se muestra por separado. Margin null con monedas mixtas se lee **“Para comparar costos en distintas monedas, indicá una referencia para esta consulta.”** Dos campos positivos ARS/USD, solo memoria; POST margin-query, nunca tipo de cambio persistido ni query string. MarginResult muestra Monto/Costos/Margen y as_of en moneda del proyecto; porcentaje null con monto cero. No se recalcula la conversión a partir de filas ni se cambia el costo original. Sin fuentes completas error 503, no total parcial.

Matriz: idle/capacidad false aviso; loading/refetch skeleton o snapshot marcado; empty 200 sin costos conocido solo con capability true y proveedor completo; error local 403/409/503/422 con acción pertinente; success importes exactos y margen recibidos. Referencia se descarta al salir de la sección/proyecto y se invalida resultado si cambian sus campos; no mostrar resultado de una referencia anterior como vigente. No se diseñan destinos source_id de 006/007 sin sus rutas aprobadas.

## 15. Secuencias y estados de interacción

### 15.1 Buscar, crear y volver a la lista

```mermaid
sequenceDiagram
    actor U as Usuario
    participant P as S-24 y S-25
    participant Q as QueryCache
    participant A as API Go
    U->>P: Escribe búsqueda
    Note over P: Buscando y filas anteriores marcadas
    P->>P: Asienta 300 ms y history.state
    P->>A: GET projects con q y filtros
    alt lectura falla
        A-->>P: Problem o fallo de red
        Note over P: Error accionable sin perder filtros
    else lectura válida
        A-->>Q: ProjectList
        Q-->>P: Resultados de combinación vigente
        Note over P: LiveRegion anuncia resultados
    end
    U->>P: Nuevo y completa datos
    P->>A: GET parties con customer y búsqueda
    A-->>P: Clientes autorizados
    U->>P: Guardar
    Note over P: Guardando sin doble envío
    P->>A: POST projects con request_id
    alt validación o referencia rechazada
        A-->>P: 422 o 409
        Note over P: Campos o aviso conservan formulario
    else confirmado
        A-->>Q: 201 ProjectResult
        P->>P: Replace a ficha y foco de llegada
        P->>Q: Invalidar listas y sembrar detail
        U->>P: Atrás
        Q-->>P: Lista con búsqueda asentada y páginas
    end
```

### 15.2 Editar identidad y cambiar etapa

```mermaid
sequenceDiagram
    actor U as Usuario
    participant P as Formulario o diálogo
    participant Q as QueryCache
    participant A as API project
    participant D as Proveedores 002 003 y 005 si instalado
    U->>P: Cambia moneda y escribe motivo
    P->>P: Explica consecuencias y confirma
    Note over P: Guardando con borrador congelado
    P->>A: PATCH con expected_revision y motivo
    A->>D: Validar referencias y cambio atómico
    alt conflicto o dependencia falla
        D-->>A: Rechazo o indisponibilidad
        A-->>P: 409 o 503
        Note over P: No se afirma causa exacta y se conserva borrador
        U->>P: Actualizar datos para revisar
        P->>A: GET project y currency-history
        A-->>Q: Estado confirmado
        Note over P: No fusionar ni reenviar automáticamente
    else válido
        D-->>A: Cambio coordinado confirmado
        A-->>Q: ProjectResult y warnings
        Q-->>P: Ficha con moneda e historia nuevas
    end
    U->>P: Elige etapa cerrada
    Note over P: Aviso de deuda o saldo no verificado antes de guardar
    P->>A: PUT stage con revisión
    A-->>P: ProjectResult o conflicto
    P->>Q: Actualizar detail e invalidar lista e historia si confirmó
```

### 15.3 Nota, archivo privado y retiro

```mermaid
sequenceDiagram
    actor U as Usuario
    participant P as S-26
    participant A as API Go
    participant S as S3 privado
    U->>P: Agregar nota
    Note over P: Agregando y texto conservado
    P->>A: POST notes con request_id
    A-->>P: NoteResult o error de campo
    U->>P: Elegir archivo y subir
    Note over P: Subiendo archivo sin porcentaje ficticio
    P->>A: Multipart file y request_id
    A->>S: Put original privado
    alt almacenamiento o confirmación fallan
        A-->>P: 503 o respuesta perdida
        Note over P: No pudimos confirmar si se guardó
        U->>P: Reintentar el mismo envío
        P->>A: Mismo File y request_id
        A-->>P: Resultado original o error recuperable
    else confirmado
        A-->>P: 201 AttachmentResult
        Note over P: Lista y revisión se actualizan
    end
    U->>P: Descargar
    P->>A: GET content con sesión y sin caché HTTP
    A->>S: Get tras autorización
    A-->>P: Bytes o Problem autorizado
    U->>P: Retirar y confirmar
    P->>A: DELETE attachment
    A->>A: Confirmar retiro lógico
    A->>S: Delete posterior
    A-->>P: 204 incluso con limpieza pendiente
    Note over P: Quita enlace y foco al vecino o encabezado
```

### 15.4 Archivar/restaurar y capacidades

```mermaid
sequenceDiagram
    actor U as Usuario
    participant P as Ficha
    participant A as API project
    participant F as Libro 007 dependiente
    U->>P: Archivar y confirmar
    Note over P: Archivando y controles bloqueados
    P->>A: PUT archive con revisión
    alt estado cambió
        A-->>P: 409 invalid_state
        Note over P: Conservar ficha y ofrecer actualizar sin reenvío
    else confirmado
        A-->>P: ProjectResult archivado
        Note over P: Aviso recibe foco y contenido en consulta
    end
    U->>P: Restaurar
    P->>A: DELETE archive con revisión
    A-->>P: ProjectResult o rechazo de precondición
    U->>P: Sección Comercial
    alt capability false
        Note over P: Todavía no disponible sin request financiero
    else capability true
        P->>A: GET finance
        A->>F: Snapshot real autorizado
        alt proveedor instalado falla
            F-->>A: Error recuperable
            A-->>P: 503
            Note over P: Último snapshot marcado y Reintentar lectura
        else datos válidos
            F-->>A: Importes vigentes
            A-->>P: FinanceSummary
        end
    end
```

### 15.5 Flujos financieros dependientes

```mermaid
sequenceDiagram
    actor A as Administrador
    participant P as S-28 y Comercial
    participant API as API project
    participant L as Libro 007
    A->>P: Guardar alta en curso
    Note over P: Guardando y advertencia sin caja
    P->>API: POST ongoing con request_id
    API->>L: Operación inicial en misma transacción
    alt validación o escritura falla
        API-->>P: 422 409 o 503 sin éxito parcial
        Note over P: Borrador o intento incierto conservado
    else confirmado
        API-->>P: OngoingProjectResult
        Note over P: Replace a ficha y resumen conocido
    end
    A->>P: Agregar ajuste o anular con motivo
    P->>API: Comando con revisión y request_id
    API->>L: Hecho y efectos atómicos
    API-->>P: AdjustmentResult o Problem
    Note over P: Invalidar cuotas y margen sin recalcularlos
```

```mermaid
sequenceDiagram
    actor U as Usuario autorizado
    participant P as S-29 y sección Costos
    participant API as API project
    participant L as Libro y fuentes 006 007
    U->>P: Guarda 1 a 60 cuotas
    Note over P: Guardando acuerdo completo
    P->>API: PUT schedule con revisión
    API->>L: Snapshot para materializar y cubrir
    alt cuota o revisión inválida
        API-->>P: 422 o 409
        Note over P: Filas intactas y error enlazado sin sustituir vigente
    else válido
        API-->>P: ScheduleView nueva versión
        P->>API: GET history
        API-->>P: Versiones originales sin cobertura histórica
    end
    U->>P: Consulta margen como Administrador
    Note over P: Calculando para esta consulta
    P->>API: POST margin-query con dos importes de referencia
    API->>L: Costos completos autorizados
    alt fuente falla
        API-->>P: 503 sin total parcial
    else válido
        API-->>P: MarginResult
        Note over P: Referencia local descartada al salir
    end
```

Aprobación 005 queda fuera de la SPA de 004: su futuro único comando incluye plan opcional y backend coordina presupuesto/deuda/cuotas; no se dibuja un endpoint desconocido de 005.

### 15.6 Máquina de estados visible del envío

```mermaid
stateDiagram-v2
    [*] --> Editable
    Editable --> Invalido: enviar con campos inválidos
    Invalido --> Editable: corregir
    Editable --> Confirmando: acción requiere aviso
    Confirmando --> Editable: cancelar
    Confirmando --> Enviando: confirmar
    Editable --> Enviando: enviar válido
    Enviando --> Confirmado: respuesta exitosa
    Enviando --> Invalido: 422
    Enviando --> Conflicto: 409
    Enviando --> Incierto: red o confirmación desconocida
    Conflicto --> Revisando: actualizar datos
    Revisando --> Editable: decisión explícita sobre borrador
    Incierto --> Enviando: mismo request y contenido si existe
    Incierto --> Revisando: comprobar estado autorizado
    Confirmado --> Sincronizando: respuesta parcial requiere lectura
    Sincronizando --> LecturaFallida: no se pudo actualizar
    LecturaFallida --> Sincronizando: reintentar lectura
    Sincronizando --> Editable: revisión confirmada
    Confirmado --> [*]: navegación o cierre
    Editable --> [*]: descartar con guard
```

401 desde cualquier estado sale por el mecanismo central, sin quedar atrapado en Confirmando/Enviando. Este diagrama describe diseño, no agrega una librería de state machines.

## 16. Contratos de componentes y hooks (diseño y estado de implementación)

Los contenedores traen datos y resuelven permisos, terminología, errores e invalidación. Los componentes de presentación solo props/eventos; no importan api/features/app desde components compartidos. Las firmas siguientes conservan el **contrato conceptual del diseño aprobado**, no son una transcripción de las interfaces finales. El inventario distingue los nombres reales al corte `c89a1db`; las props exactas se leen en esos archivos. Los tipos API nombrados son alias **generados**; las formas de lista/aviso en componentes compartidos son estructurales para respetar lint.

### 16.1 Inventario de responsabilidades

| ID | Componente previsto | Frontera y control |
|---|---|---|
| C-17 | CustomerPicker | Presentación compartida; contenedor posee query, búsqueda/selección/error; local solo apertura visual |
| C-18 | ProjectForm | Presentación de S-25/S-27, RHF controlado por página; local no duplica Project |
| C-19 | ProjectCard / ProjectListItem | Presentación por props; dirección expandida local, links/foco controlados; lista reducida compartida para S-22 |
| C-20 | ProjectBoard / ProjectStageColumn | Presentación; columna recibe matriz de estado, contenedor orquesta queries independientes |
| C-21 | ProjectStageDialog | FormDialog existente; elección/aviso/error controlados por contenedor; sin comando de mover configuración |
| C-22 | ProjectHistory | Dos variantes discriminadas de presentación (etapa/moneda), paginación controlada |
| C-23 | ProjectNotes | Presentación; compositor/body/error controlados; contenedor de ficha posee query/mutación |
| C-24 | ProjectAttachments | Presentación de metadata/acciones y File; contenedor hace upload/download/retiro y revoca recursos |
| C-25 | ProjectArchiveActions | Usos de ConfirmDialog/FormAlert; no nuevo primitive de modal |
| C-26 | ProjectCommercial | Presentación de resumen/cobros/ajustes; diálogos por permiso; datos vienen de queries distintas |
| C-27 | ProjectPaymentSchedule / ScheduleVersions | Presentación de vigente/versión; editor de filas en S-29 con RHF |
| C-28 | ProjectOpeningForm / OpeningVoidDialog | Presentación de formulario dependiente, ayuda compartida con Operador solo lectura donde corresponda |
| C-29 | ProjectCosts | Presentación autorizada y referencia local; contenedor evita montaje a Operador |

**Correspondencia implementada (2026-12-15)**. Rutas relativas a `web/src/`; C-26 a C-29 conservan diseño, sin archivos ni componentes entregados.

| ID | Archivo / símbolos reales | Diferencia frente al inventario de diseño |
|---|---|---|
| C-17 | `components/CustomerPicker.tsx`, `CustomerPicker`; `features/projects/useCustomerPicker.ts` | Presentación compartida y contenedor de selección separados |
| C-18 | `features/projects/components/ProjectForm.tsx`, `ProjectForm` | Usado por `ProjectNewPage` y `ProjectEditPage`; valores/schema en `schemas.ts` |
| C-19 | `features/projects/components/ProjectCard.tsx`, `ProjectCard`; `components/ProjectSummaryList.tsx`, `ProjectSummaryList` | No se extrajo `ProjectListItem`; lista y tablero usan `ProjectCard`; S-22 usa la lista reducida compartida |
| C-20 | `features/projects/ProjectBoard.tsx`, `ProjectBoard` y `BoardColumn` local; `features/projects/components/ProjectStageColumn.tsx`, `ProjectStageColumn` | El tablero es contenedor con queries por columna, no presentación pura como el nombre conceptual sugería |
| C-21 | `features/projects/ProjectStageChanger.tsx`, `ProjectStageChanger`; `features/projects/components/ProjectStageDialog.tsx`, `ProjectStageDialog` | Contenedor y vista de FormDialog separados |
| C-22 | `features/projects/ProjectHistory.tsx`, `ProjectStageHistory` / `ProjectCurrencyHistory`; `features/projects/components/ProjectHistoryList.tsx` | No existe un componente exportado `ProjectHistory`; las dos historias comparten la vista `ProjectHistoryList` |
| C-23 | `features/projects/ProjectNotes.tsx` y `features/projects/components/ProjectNotes.tsx`, ambos `ProjectNotes`; `features/projects/components/ProjectNoteItem.tsx` | Contenedor y vista homónimos; `ProjectNoteItem` memoizado en F604 conserva marcado y foco |
| C-24 | `features/projects/ProjectAttachments.tsx` y `features/projects/components/ProjectAttachments.tsx`, ambos `ProjectAttachments` | Contenedor y vista homónimos; upload/contenido en `useAttachmentUpload.ts` / `useAttachmentContent.ts` |
| C-25 | `features/projects/components/ProjectArchiveActions.tsx`: `ProjectArchiveTrigger`, `ProjectArchiveDialog`, `ProjectArchivedNotice`, `ProjectArchiveFailure` | Es nombre de archivo, **no** símbolo `ProjectArchiveActions`; orquestan `ProjectPage` y `useProjectArchive.ts` |
| C-26…C-29 | Sin implementación; tampoco existen S-28/S-29 | Las secciones sin capacidad de `ProjectPage` muestran el aviso inline; no se extrajo `CapabilityUnavailableNotice` ni se entregaron formularios financieros |

### 16.2 Props de las superficies operativas

```ts
// Contratos UI; ReadState se adapta al estado de TanStack Query sin duplicar su caché.
type ReadState<T> =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'empty' }
  | { status: 'error'; message: UserMessage; onRetry: () => void }
  | { status: 'success'; value: T; refreshing: boolean; refreshError?: UserMessage };
interface PageActions {
  hasMore: boolean; pending: boolean; error: UserMessage | null;
  onMore: () => void; onRetry: () => void;
  buttonRef: React.Ref<HTMLButtonElement>; headingRef: React.Ref<HTMLHeadingElement>;
}
interface CustomerPickerProps {
  label: string; search: string; onSearchChange: (value: string) => void;
  onSearchBlur: () => void;
  selected: { id: string; name: string } | null;
  state: ReadState<readonly { id: string; name: string; contactHint?: string }[]>;
  pages: PageActions; disabled: boolean; error: string | null;
  onSelect: (id: string, trigger: HTMLElement) => void;
  onClear: () => void; onRefresh: () => void;
  addCustomerHref: string; // ruta fija sin datos personales
}
interface ProjectFormValues {
  name: string; customer_id: string; currency: Currency;
  address: string; estimated_delivery_date: string; description: string;
  currency_change_reason: string;
}
interface ProjectFormProps {
  mode: 'create' | 'edit'; form: UseFormReturn<ProjectFormValues>;
  customerPicker: React.ReactNode; formLabel: string;
  moreOpen: boolean; onMoreOpenChange: (value: boolean) => void;
  initialStageLabel: string | null; identityHelp: string;
  currencyChanged: boolean; pending: boolean; submitBlockedReason?: string;
  generalError: UserMessage | null;
  onSubmit: (values: ProjectFormValues) => void; onCancel: () => void;
  initialFocus?: 'name' | 'customer'; // solo alta declara useInitialFocus
}
interface ProjectCardProps {
  project: Project; labels: ProjectLabels; busy: boolean;
  linkRef?: React.Ref<HTMLAnchorElement>;
  onChangeStage?: (id: string, trigger: HTMLButtonElement) => void;
}
interface ProjectStageColumnProps {
  stage: Stage; state: ReadState<readonly Project[]>; pages: PageActions;
  loaded: boolean; onLoad: () => void; labels: ProjectLabels;
  onChangeStage?: (id: string, trigger: HTMLButtonElement) => void;
}
interface ProjectStageDialogProps {
  open: boolean; current: Project; stages: readonly Stage[];
  selectedStageId: string; onSelect: (id: string) => void;
  listUnconfirmed: boolean; loading: boolean; pending: boolean;
  closingNotice: UserMessage | null; generalError: UserMessage | null;
  onReload: () => void; onSubmit: () => void; onClose: () => void;
  // Contenedor resuelve trigger conectado o encabezado estable antes de cerrar; §14.3.
  returnFocusRef: React.RefObject<HTMLElement | null>;
}
interface ProjectHistoryProps {
  kind: 'stage' | 'currency';
  state: ReadState<readonly StageChange[] | readonly CurrencyChange[]>;
  pages: PageActions; timeZone: string;
}
interface ProjectNotesProps {
  state: ReadState<readonly Note[]>; pages: PageActions;
  body: string; onBodyChange: (value: string) => void;
  readOnly: boolean; pending: boolean; uncertain: boolean;
  fieldError: string | null; generalError: UserMessage | null;
  onSubmit: () => void; onRetrySame: () => void;
  composerRef: React.Ref<HTMLTextAreaElement>; timeZone: string;
}
interface ProjectAttachmentsProps {
  state: ReadState<readonly Attachment[]>; pages: PageActions;
  file: File | null; onFileChange: (file: File | null) => void;
  readOnly: boolean; canSeeRemoved: boolean; includeRemoved: boolean;
  onIncludeRemovedChange: (value: boolean) => void;
  uploadStatus: 'idle' | 'sending' | 'uncertain' | 'error';
  generalError: UserMessage | null;
  pendingAttachmentId: string | null;
  onUpload: () => void; onCancelUpload: () => void; onRetrySame: () => void;
  onOpen: (attachment: Attachment, trigger: HTMLButtonElement) => void;
  onRemove: (attachment: Attachment, trigger: HTMLButtonElement) => void;
  onRetryCleanup: (attachmentId: string) => void;
  fileInputRef: React.Ref<HTMLInputElement>; timeZone: string;
}
```

ReadState.empty se decide solo tras lectura exitosa; no desde data undefined. PageActions se interpreta con el algoritmo INV-F9; no impone un hook global de paginación si dos listas no comparten comportamiento suficiente. ProjectHistory debería discriminar estrictamente kind/items al escribir sus tipos finales para impedir mezclar los dos DTO; aquí se muestra el contrato público conceptual.

### 16.3 Firmas de datos y reglas puras

```ts
interface ProjectFilters {
  q: string; customer_id: string | null; stage_id: string | null;
  status: 'all' | 'open' | 'closed';
  archived: 'exclude' | 'include' | 'only'; overdue: boolean;
}
// Lecturas compartidas en api/; retornan el resultado estándar de TanStack Query.
export function useProjects(filters: ProjectFilters): UseInfiniteQueryResult;
export function useProject(projectId: string): UseQueryResult<ProjectResult, ApiError>;
export function useParties(filters: PartyListFilters): UseInfiniteQueryResult;
export function useParty(partyId: string): UseQueryResult<Party, ApiError>;
export function useStages(): UseQueryResult<Stage[], ApiError>;
// Mutaciones locales; todas las que llevan id usan la misma cola por proyecto.
export function useCreateProject(): UseMutationResult<ProjectResult, ApiError, ProjectCreate>;
export function useUpdateProject(id: string): UseMutationResult<ProjectResult, ApiError, ProjectUpdate>;
export function useMoveProjectStage(id: string): UseMutationResult<ProjectResult, ApiError, StageMove>;
export function useProjectWritePending(id: string): boolean;
export function useCreateProjectNote(id: string): UseMutationResult<NoteResult, ApiError, NoteCreate>;
export function useUploadProjectAttachment(id: string): UseMutationResult<AttachmentResult, ApiError, { request_id: string; file: File; signal?: AbortSignal }>;
export function useRemoveProjectAttachment(id: string): UseMutationResult<void, ApiError, { attachmentId: string }>;
export function useArchiveProject(id: string): UseMutationResult<ProjectResult, ApiError, RevisionRequest>;
export function useRestoreProject(id: string): UseMutationResult<ProjectResult, ApiError, RevisionRequest>;
// Binarios solo api/; devuelve bytes autorizados para consumo local efímero.
export function readProjectAttachment(projectId: string, attachmentId: string, signal: AbortSignal): Promise<{ blob: Blob; downloadName: string; contentType: string }>;
// Reglas de presentación/validación, sin HTTP.
export function projectFormSchema(mode: 'create' | 'edit'): z.ZodType<ProjectFormValues>;
export function projectChanges(base: Project, values: ProjectFormValues): Omit<ProjectUpdate, 'expected_revision'>;
export function projectLabels(t: Terminology): ProjectLabels;
export function flattenProjects(pages: readonly ProjectList[] | undefined): Project[];
export function parseProjectFilters(params: URLSearchParams): Omit<ProjectFilters, 'q'>;
export function formatSignedProjectMoney(value: SignedMoney, kind: 'balance' | 'collected' | 'difference' | 'margin'): string;
```

Los genéricos exactos de UseInfiniteQueryResult/páginas se derivan al implementar; la firma no reemplaza tipos generados ni permite any. useParties/useParty/useStages ya existen con esas responsabilidades: se extraen, no se crean versiones distintas. No exportar un hook “isAdmin” ni almacenar server state en el valor de un hook local.

### 16.4 Props dependientes

C-26 recibe `ReadState<FinanceSummary>`, listas de Receipt/Adjustment con PageActions, permisos create/void separados, eventos abrir/guardar/anular y refs; C-27 recibe `ReadState<ScheduleView>` y `ReadState<ScheduleVersion[]>` separados, eventos editar/quitar, sin algoritmo de cobertura. S-29 recibe `UseFormReturn<ScheduleDraftValues>` con filas de fecha/concepto y unión `amountText | percentText`; conversiones por texto, DTO de envío ScheduleReplace. C-28 recibe formulario tipado OngoingProjectCreate con textos de entrada de dinero y un evento único submit; anulación recibe motivo y VoidRequest congelado. C-29 recibe `ReadState<CostView>`, PageActions y `ReadState<MarginResult>`, dos campos de referencia/control/evento consultar; no recibe permiso false para ocultar datos ya descargados. Todos son presentación; las páginas realizan queries autorizadas y construyen estos valores.

## 17. Formularios y validación

La validación del cliente es UX; **la validación del servidor es la autoridad**. RHF/Zod y reglas vigentes: validar al enviar, revalidar cambios tras primer intento; sin errores por tecla antes de intentar. Recorte `trimSpace` y largos en code points con textLength. Nada de HTML/Markdown en notas/descripciones/motivos. Fechas sin hora se tratan como calendario; nunca new Date(YYYY-MM-DD) que las cambie de día.

| Formulario/campo | Regla inmediata y presentación | Autoridad adicional del servidor |
|---|---|---|
| name | 1–120; whitespace inválido; label “Nombre {del proyecto}” | Normalización/rango final |
| customer_id | UUID seleccionado, requerido; no texto libre como id | Activo/rol/pertenencia, carreras |
| currency | ARS/USD, default base | Vínculos/moneda histórica y coordinación 005 |
| address/description | Opcionales 300/2.000; vacío → null al limpiar | Texto válido/estado/revisión |
| estimated_delivery_date | YYYY-MM-DD o null; permite pasado; no hora | Fecha calendario y atraso en zona de empresa |
| currency_change_reason | Solo cambio efectivo; 1–2.000; no mandar si igual a base | Regla P-3 e historial atómico |
| StageMove/RevisionRequest | Destino id y revisión entera segura recibida; no fabricar revisión | No-op, estado/cliente/etapa/revisión |
| Note.body | 1–2.000; contador accesible no anunciado por cada tecla | Append-only y estado archivado |
| File | 1..15.728.640 bytes; hints de tipo; un File | Firma, dimensiones, 40 M píxeles, contenido, autoría |
| Ongoing | agreed > 0, collected 0..agreed en misma moneda; effective_date no futura; reference opcional positiva en otra moneda | Atomicidad/permiso/fuente única; no sumar saldo inicial |
| Adjustment/Void | Importe positivo/moneda fija, fecha; description/reason 1–2.000 | Monto resultante ≥ 0, vínculo/fuente/anulación segura |
| Schedule | 1–60 filas, fecha, amount >0 **o** basis_points 1..10.000; concepto 120; sumas seguras | Materialización, redondeo, cero, diferencia/cobertura y concurrencia |
| MarginQuery | Dos importes >0 ARS/USD con parseMoneyInput | Conversión segura por agregado, fuentes completas |

PATCH incluye solo cambios respecto de base; ausente conserva y null limpia opcionales. ConfirmDialog no se usa como formulario de motivo; FormDialog sí. Al enviar se congela orden de filas para mapear errores items.N; al editar tras conflicto se elige nueva base explícitamente. La función actual formatMoney rechaza negativos: F7 agrega un helper de **presentación firmado** que conserva entero seguro, separa signo/leyenda y reutiliza formateo de magnitud, sin relajar la función no negativa ni usar float. No cambiar money.ts por reflejo en F1 cuando aún no se muestran importes.

## 18. Accesibilidad (WCAG 2.2 AA)

Rigen §§18 de 001/002/003 y específicamente 003/INV-F9 y DD-F21. Nada se posterga a “pulido”; F6 verifica lo entregado.

| Tema | Comportamiento obligatorio | Criterio |
|---|---|---|
| Táctil | ≥ 44×44 CSS px, separación ≥ 8 px; el objetivo de radio/casilla es label completo, no ícono de 16 px | 2.5.8 más mínimo de proyecto |
| Navegación de 4 destinos | Mobile 4 columnas, icono sobre texto cuando haga falta; labels envuelven completos, mínimo 44 px de ancho; reservar **altura real** de barra para contenido/foco. El nombre configurado largo no sale del viewport | 1.4.10, 2.4.11 |
| Búsqueda/filtros | form role=search, label visible, fieldset/legend o select nativo/Radix según primitive vigente; resultados LiveRegion al asentarse; no autofoco al tipear | 1.3.1, 3.2.2, 4.1.3 |
| Tablero | section+h2+ul/li; acciones por botón y teclado; no arrastre ni swipe obligatorio; orden de lectura columna por columna | 1.3.2, 2.1.1, 2.5.7 |
| Tarjetas | Link en número/nombre; botones hermanos con nombre que incluye visible y número; no controles interactivos anidados | 2.4.4, 2.5.3 |
| Dirección/sectores | aria-expanded/controls para disclosure; section links envuelven, aria-current; foco al h2 solo tras activación explícita | 4.1.2, 2.4.3 |
| Ver más | Foco y anuncios de §14.1 e INV-F9; no body al desaparecer botón incluso página sin filas nuevas | 2.4.3, 4.1.3 |
| Alta/edición | Label/ayuda/errores asociados; form nombrado; resumen de múltiples errores con enlaces; Más datos se abre ante error oculto | 3.3.1, 3.3.2 |
| Foco de llegada | Solo alta S-25 y S-28 declaran nombre/cliente por useInitialFocus; listas/ficha/edición S-27/S-29 usan h1. RootLayout aplica, sin efecto de pantalla que pelee | 2.4.3 |
| Modales | Primitives existentes, título/ayuda, trap, Esc antes de enviar, Cancelar explícito, returnFocusRef. No modal sobre modal; confirmación de moneda se abre tras cerrar subselector si hubiera | 2.1.2, 2.4.3 |
| Lista no confirmada | Submit bloqueado con explicación; si Reintentar desaparece con foco dentro, foco al siguiente control lógico | 2.4.3, 4.1.2 |
| Archivo/retirada | Retiro entrega foco al siguiente/anterior/h2; selección sin drag, progreso indeterminado accesible; advertencia de cancelación incierta visible y asociada a “Elegir otro archivo”; pestaña bloqueada: foco al enlace “Abrir imagen”, descrito por su aviso | 2.1.1, 4.1.3 |
| Texto original | Texto escapado, saltos preservados, overflow-wrap anywhere para tokens largos; nombre completo disponible sin tooltip exclusivo de hover | 1.4.10 |
| Dinero/fechas | Moneda ISO siempre; fecha en formato comprensible; dato signed en texto con leyenda, no solo color rojo/verde | 1.4.1 |
| Estado | Insignias con nombre/tipo, no color solo; spinner aria-hidden con texto; toast no roba foco; alert/error una vez, no duplicar anuncio con LiveRegion | 1.4.1, 4.1.3 |
| Contraste/foco | Texto 4,5:1; grandes/no-texto 3:1; ring visible, no oculto por header/nav; colores de etapas decoran y no deben usarse como texto normal sin medir | 1.4.3, 1.4.11, 2.4.7 |
| Movimiento | prefers-reduced-motion, sin animación para ordenar tarjetas ni shimmer imprescindible; no bloquear input esperando animationend | 2.3.3 como mejora, estabilidad |
| Zoom/teclado móvil | Inputs ≥16 px; zoom permitido; formulario no escondido por teclado/barra; no menú dependiente de hover | 1.4.4, 1.4.10 |

**Revisión manual pendiente**: teclado completo y VoiceOver iOS, Android con TalkBack si disponible, NVDA cuando exista entorno; 320 px, zoom, textos máximos, cámara/selector, descarga PDF y reintento de archivo. WebKit automatizado no acredita Safari real; axe no acredita lector de pantalla ni objetivos táctiles. Ningún incumplimiento AA se acepta por defecto; si se descubre, vuelve al diseño antes de liberar.

## 19. Sistema visual y responsive

Sin nueva identidad visual: tokens reales abiertos de globals.css, con reglas de estructura de 003. Wireframes describen zonas y prioridades, no estilos finales. Tema actual **claro**; next-themes/Toaster no prueban que exista paleta oscura del producto. No se agrega dark mode en 004 ni se certifica contraste oscuro por inferencia.

| Token / nombre existente | Valor observado | Uso |
|---|---|---|
| background / foreground | #f8fafc / #0f172a | Fondo y texto principal |
| card / card-foreground | #ffffff / #0f172a | Tarjetas, columnas, formularios |
| primary / primary-foreground | #2563eb / #ffffff | Acción principal y ring existente |
| muted-foreground | #475569 | Texto secundario, sin bajar contraste ad hoc |
| input / ring | #64748b / #2563eb | Borde de control y foco |
| warning / warning-muted | #92400e / #fffbeb | Archivado/advertencias con texto |
| success / success-muted | #047857 / #ecfdf5 | Confirmaciones semánticas |
| destructive / hover | #dc2626 / #b91c1c | Retiro/anulación, con texto |
| stage-gray/blue/teal/green/yellow/orange/red/purple | Los ocho existentes de 002 | Insignia decorativa de etapa; no inferir tipo del color |
| font-sans | ui-sans-serif/system-ui y fallbacks de globals.css | Sin fuentes externas ni descarga nueva |
| radius | 0,5 rem | Esquinas existentes; sin nueva escala de sombras |
| Cuerpo / line-height | 16 px / 24 px | Lectura y formularios |
| size.touch | ≥44 px por reglas base | Botones/campos; ancho también verificado |
| space | 4/8/16/24/32 px, según convención utilitaria vigente | Separar objetivos ≥8 px, agrupar campos/secciones |

No afirmar medición de contraste por listar hex: F602 verifica pares usados en cada estado, incluidos errores y badges. Sin colores literales nuevos ni clases de paleta Tailwind en componentes; usar tokens existentes.

| Ancho | Layout previsto |
|---|---|
| 320–639 px | Una columna, CTA alta ancho completo, filtros disclosure, una etapa elegida en tablero; botones reflow y barra 4 destinos con labels |
| 640–767 px (sm) | Formulario sigue una columna; controles cortos pueden compartir fila si mantienen ancho/foco y no cortan texto |
| 768–1023 px (md) | Tablero 2 columnas solicitadas, listas con más datos visibles; misma semántica/orden de lectura |
| ≥1024 px (lg) | Sidebar existente; tablero hasta 3 columnas según ancho útil; sección S-24 puede usar ancho ampliado máximo 72 rem para evitar columnas de 150 px |

AppShell conserva su ancho normal para otras rutas; la ampliación es una variante de layout **solo de S-24** (DD-F12), no un ancho global para toda la aplicación. A 320 px no se usa scroll horizontal para el tablero ni las cuotas; no se ocultan columnas sin alternativa de selector. Sin heights fijos para tarjetas con texto largo, sin tooltip de hover como único acceso a nombre/dirección. Barra inferior reserva su altura real aun con nombres de 002 de varias líneas; contenido y foco quedan completamente visibles.

## 20. Estructura prevista de carpetas

El árbol conserva la previsión del diseño. **Estado al 2026-12-15**: S-24 a S-27, las lecturas de `api/` y los componentes operativos existen; `OngoingProjectNewPage.tsx`, `ProjectSchedulePage.tsx` y `projects-finance.spec.ts` no existen todavía. §16.1 registra los nombres finales y evita interpretar cada nombre previsto como archivo extraído.

```text
web/src/
  api/
    generated/004.ts            derivado; nunca editado a mano
    schema.ts, types.ts         intersección de paths y alias
    queryKeys.ts               familias projects
    parties.ts                 lecturas extraídas de 003, mismas claves
    stages.ts                  lectura extraída de 002, misma clave
    projects.ts                lectura lista/ficha compartida con parties
    projectAttachments.ts      bytes autenticados/normalización de errores
    errorMessages.ts           contextos y scopes nuevos
  components/
    CustomerPicker.tsx         C-17 por props, sin dependencia API
    ProjectSummaryList.tsx     presentación reducida para S-22/S-24, tipos estructurales
  features/projects/
    ProjectsPage.tsx            S-24
    ProjectNewPage.tsx          S-25
    ProjectPage.tsx             S-26
    ProjectEditPage.tsx         S-27
    OngoingProjectNewPage.tsx   S-28, no antes de F7
    ProjectSchedulePage.tsx     S-29, no antes de F8
    api.ts                     comandos y lecturas privadas; sin fetch directo
    schemas.ts, labels.ts       validación y presentación puras
    components/                C-18 a C-29 no compartidos
    *.test.ts(x)               comportamiento por funcionalidad, no por fase
  test/projects.ts             fixtures/handlers MSW según sesión/capacidad
web/e2e/
  projects-operation.spec.ts    recorrido operativo real
  projects-accessibility.spec.ts
  projects-finance.spec.ts      dependiente; no acredita finanzas con mocks
```

`app/router.tsx` y `AppShell.tsx` ya incluyen rutas, navegación y ancho de S-24; `features/parties/PartyPage.tsx` ya incorpora proyectos del cliente mediante `api/projects.ts` y `ProjectSummaryList`. `lib/useListPaging.ts` concentra la paginación compartida. Los E2E reales se separaron en `projects-operation.spec.ts`, `projects-archive.spec.ts`, `projects-journey.spec.ts`, `projects-privacy.spec.ts` y `projects-accessibility.spec.ts`. Los ids siguen solo en comentarios de trazabilidad; la estructura final no requiere extraer componentes previstos que no aportaron una frontera real.

## 21. Performance y operación del frontend

Un chunk por pantalla, feature operativa no incluye editor financiero/costos antes de necesitarlo. No cargar archivos ni miniaturas al montar ficha o tablero. Precargar chunk de alta desde S-24, como 003, después de presentar la pantalla; no precargar datos sensibles ni todos los proyectos. ApiError y boundary existentes manejan carga de chunk y versión desplegada; no agregar mecanismo de actualización PWA paralelo.

Riesgo real: tablero con varias listas, textos largos y refetch de caché. Medir por separado primera página/lista y columnas iniciales con fixture de 100 trabajos; memoizar aplanado/propiedades estables solo si profiler lo justifica. No adoptar virtualización como requisito automático del consejo genérico “50+”: paginación limita la carga inicial y la escala aún no la exige. Si Ver más genera un DOM costoso según evidencia, volver al arquitecto con medición y alternativa; no añadir librería por anticipación.

F604 registra build gzip, Lighthouse móvil sobre binario HTTPS, CPU/red/viewport/entorno y muestras LCP/CLS/render por ruta; no mezclar latencia API con render. Meta INP se inspecciona con interacciones en navegador real (teclear/filtrar, abrir diálogo, agregar nota), sin atribuirle un número a Lighthouse. Referencia backend p95 300/500 ms pertenece a su sesión de NFR-001, no se mide de nuevo en frontend como si fuera un nuevo gate estadístico.

**Medición guardada, no ejecutada por este cierre**: [informe F604](evidencia/t-004-f604/README.md), corrida final `2026-12-15T15-41-33.005Z-7f2905ae` sobre `1d1a40e` (incorporada por #137). Matriz completa en Chromium emulado, CPU 4×, cinco calentamientos y veinte muestras; load gate `load1 ≤3` sin bypass, comprobado una vez después de preparar cada dataset, antes de sus bloques. No es un gate continuo: `render.json` e `interactions.json` registran máximos de `load1` durante las muestras de 4,53 y 4,77, respectivamente. Cumple los presupuestos de carga de pantalla, render, gzip y requests bajo esas condiciones; solo `dialog/feedback` excede 100 ms y queda aceptado por DD-F24. Márgenes estrechos: lista de 1.000 proyectos 146,3/150 ms; Event Timing del diálogo 184/200 ms; entrada pública 199.100/200.000 B gzip. El entorno guardado usa Node v26.8.1 frente a 24.22.0 fijado por el proyecto: se conserva esa condición de reproducción. Event Timing controlado no demuestra INP de campo ni dispositivo físico; esa fila de F604 sigue pendiente con F603. Las corridas fallidas anteriores conservan sus veredictos.

Sin offline: SW no intercepta API/adjuntos según 001. La reconexión permite refrescar lecturas, nunca autoenviar notas/archivos/finanzas pendientes. Registro cliente solo de fallos técnicos saneados conforme no-console existente; no sumar analytics con nombre/query/motivo/contenido. D-1/D-2/D-3 de backend y operación-despliegue son dependencias reales de liberación de archivos/búsqueda; un test local de URL/consola no certifica proxy/CDN/hosting.

## 22. Decisiones locales (DD-F)

| ID | Decisión y fundamento | Alternativa descartada / costo aceptado |
|---|---|---|
| DD-F1 | Ampliar SPA y librerías existentes; feature projects colocada, sin ADR nuevo | Otra SPA/store/librería de tablero no aporta requisito; se acepta código de presentación propio |
| DD-F2 | Núcleo autónomo y secciones financieras por capability/permisos | Importes cero o esperar todo el libro contradicen P-1/ADR-035 |
| DD-F3 | q en history.state con hook real y 300 ms; filtros seguros en URL | q en URL SPA contradice ADR-033; búsqueda no compartible y posible persistencia local aceptada previamente |
| DD-F4 | Tablero por queries stage_id y listas paginadas; P-F1 A aprobada el 2026-12-10 | Agrupar solo una página global pierde trabajos de etapas; se aceptan varias lecturas explícitas |
| DD-F5 | Mobile etapa única y listado vertical; P-F2 A aprobada el 2026-12-10 | Scroll horizontal kanban/drag dificulta taller/320 px; elegir etapa agrega un toque |
| DD-F6 | Selector in situ con primitives/lista accesible; extraer lecturas 002/003 a api | Importar otra feature viola lint; copiar queries diverge caché; combobox nuevo cuesta a11y |
| DD-F7 | Cola de mutaciones por proyecto y expected_revision capturada | Sin cola respuestas se pisan; actualizar revisión en vuelo oculta conflicto; se acepta bloqueo temporal de controles |
| DD-F8 | Sin optimismo en hechos/historias/dinero; respuesta parcial requiere lectura confirmada | Inventar revisión o historia hace falsa confirmación; se acepta una lectura adicional en notas/archivos |
| DD-F9 | Datos de identidad ofrecidos con ayuda, servidor valida; 409 neutro | Deducir guard desde origen/historia parcial no prueba links enviados/anulados; costo es un rechazo posible al guardar |
| DD-F10 | Moneda motivo + confirmación; warnings e historia del backend | Cambio silencioso perdería comprensión de invalidación de 005; un paso explícito extra solo para moneda |
| DD-F11 | Archivo original sin preview masivo; API bytes controlada y PDF descarga | URL pública/miniaturas/canvas/visor PDF cambian P-5; lectura Blob explícita consume hasta 15 MiB en memoria |
| DD-F12 | Variante de ancho solo S-24 y navegación con altura real | Ampliar todas las pantallas cambia diseño 001–003; se acepta cambio mínimo de shell por cuarto destino |
| DD-F13 | Dirección desplegable en tarjeta al tocar “Ver dirección”; P-F3 A aprobada el 2026-12-10 | Texto siempre largo reduce escaneo; omitir dirección obliga abrir ficha; disclosure agrega toque |
| DD-F14 | Aviso de deuda dentro de “Cambiar etapa”, antes de guardar; P-F4 A aprobada el 2026-12-10 | Segundo modal agrega paso; solo después puede sorprender. No bloquea por deuda ni fuerza consulta disponible |
| DD-F15 | Historia separada de etapas/moneda/notas y versiones originales | Mezclar páginas en cronología total local inventa orden/completitud; cuesta cambiar de sección |
| DD-F16 | S-22 lee mismo recurso desde api/projects, no campos nuevos en Party | Segundo endpoint/lista duplicaría contrato/invalidación; se acepta una lectura de sección |
| DD-F17 | No alta embebida de cliente en 004; Agenda en otra pestaña | Duplicar formulario de 003 rompe permisos/duplicados; costo es volver y actualizar selector |
| DD-F18 | Cuotas/margen y apertura en fases dependientes distintas, sin falsa entrega financiera | Un frontend “completo” con fixtures no satisface SC-001/002; se acepta entrega progresiva con estado visible |
| DD-F19 | El contenido de adjuntos se lee sin caché HTTP del navegador (`no-store`), aunque el contrato permita revalidar | Modo por defecto con 304, que `private, no-cache` permite (ADR-011/036): deja el original en la caché del navegador después de salir, contra 001 (“al salir… no se guardan datos en el navegador”, NFR-F09) y la fila “Object URL…” de T-004-F402. Costo: cada apertura descarga el original completo (hasta 15 MiB); el 304 se sigue probando por API en el E2E |
| DD-F20 | La parte `file` del multipart lleva un nombre neutro fijo | Enviar el nombre original: el servidor lo ignora (AttachmentUpload) y solo suma un dato personal que viaja a proxies y trazas de prueba (NFR-F8). Sin costo funcional: la selección local sigue mostrando el original |
| DD-F21 | La pestaña nueva se abre después de leer, con enlaces explícitos si el navegador la bloquea | Abrir una pestaña vacía en el gesto y navegarla al terminar deja una pestaña en blanco durante la lectura, lleva los errores 401/404/503 a otra pestaña que hay que cerrar y, en iOS, saca a la persona de la ficha. Costo: con lecturas lentas puede hacer falta un toque más |
| DD-F22 | Al recuperar una recarga fallida con datos anteriores, si el aviso desaparece con el foco dentro o el foco pasó directamente de Reintentar a body, entregarlo al encabezado de sección persistente cuando devuelve datos (en la lista de proyectos, h2 “Resultados”) o al encabezado de lista vacía cuando devuelve vacío (INV-F9). En la lista de proyectos, pasar a otro control dentro de la sección Resultados conserva solo la entrega al vacío si ese control desaparece dejando el foco en body o en un elemento desconectado; si vuelven filas, se descarta. Salir de la sección cancela la entrega, aunque después el foco quede en body. Los encabezados de lista vacía con filtros y sin filtros tienen tabIndex -1 para este handoff y el de “Actualizar resultados”. Fuente: Decisión del usuario, 2026-12-14 (revisión 2 de #136) | Botón “Actualizar resultados”: no anuncia que la lista volvió; primera fila: pierde contexto en listas largas. Se acepta mover el foco al encabezado correspondiente solo bajo las condiciones anteriores |
| DD-F23 | Al enfocar por teclado un `<textarea>`, desplazarlo hasta que quede entero por encima de la barra inferior mediante `scrollIntoView({block:'nearest'})`, respetando `scroll-padding-bottom`: Chromium solo asegura visible el cursor. El componente compartido aplica el comportamiento también a 001–003. Fuente: Decisión del usuario, 2026-12-14 (revisión 5 de #136) | Aflojar la prueba para exigir solo la línea del cursor: cumple 2.4.11 AA, pero deja el campo parcialmente tapado. Se acepta el desplazamiento adicional para mostrar el campo completo |
| DD-F24 | Eximir exclusivamente la apertura de diálogos modales del feedback visible ≤ 100 ms de NFR-F4. El INP ≤ 200 ms sigue exigible también allí (NFR-F3) y el feedback ≤ 100 ms en todas las demás interacciones; no cambia el umbral. Evidencia F604 de “Cambiar etapa” con 100 proyectos: feedback p75 171–179 ms frente a ≤ 100 ms; Event Timing 168–176 ms, dentro de ≤ 200 ms. En las tres corridas guardadas con 1.000 proyectos: feedback p75 182, 255 y 224 ms; Event Timing p75 176, 256 y 224 ms, respectivamente. Las dos últimas, con la máquina en uso, superan 200 ms en Event Timing y no quedan cubiertas por esta excepción. Diagnóstico del frontend-developer con profiler: sin re-render de página/lista/tablero (~8 ms); el costo está en el montaje del Dialog modal de Radix, con recálculos de layout forzados por Presence, scroll-lock, hideOthers y FocusScope (~45 ms), y en los radios Radix dentro del formulario (~40 ms). Corrida final (100 / 1.000 proyectos): feedback 187,8 / 178,8 ms; Event Timing 184 / 176 ms, dentro de ≤ 200. Fuente: Decisión del usuario, 2026-12-15 | Sondas p75 con 100 proyectos: actual 184 ms; radios como botones planos 143 ms; radios fuera del formulario 164 ms; FormDialog vacío 124 ms; vacío y `modal={false}` 94 ms. Las dos variantes de radios y el diálogo vacío siguen superando 100 ms; vaciarlo pierde el formulario y desactivar la modalidad cambia la interacción aprobada. Se acepta el feedback de apertura por encima de 100 ms conservando modalidad y requisitos de accesibilidad |

Estas son decisiones locales a 004; no cambian ADR Accepted ni marcan Accepted a ADR existentes con detalles Proposed. Si implementación necesita una dependencia/estructura no descrita, se frena y vuelve al arquitecto. La tabla contiene las alternativas frontend en lugar de editar research backend aprobado, igual que modelo 003.

**Estado de las precisiones DD-F22/DD-F23**: DD-F22 y sus precisiones de foco (revisiones 2 y 3 de #136, decisión del usuario del 2026-12-14) están implementadas en `ProjectsPage`, incluidos los encabezados enfocables de vacío con/sin filtros. Su aplicación al aviso de recarga de **ficha, notas y archivos** queda pendiente para un PR aparte por decisión del usuario; no se atribuye al botón distinto “Reintentar actualización”, que ya tiene su propio handoff. DD-F23 está en `components/ui/textarea.tsx`: cada instancia mantiene su `useRef` de modalidad y sus listeners mientras está montada; no hay registro global. Una instancia montada después del último `keydown` parte de `false` hasta recibir otro evento. Se deja identificada esa limitación, sin cambiar la decisión ni afirmar cobertura de esa transición.

## 23. Supuestos (S-F)

| ID | Supuesto / estado | Impacto si cambia |
|---|---|---|
| S-F1 | P-1…P-6 A y backend aprobado son autoridad; no se reabren | Cambiar reglas requiere aprobación de producto y backend, no resolver en UI |
| S-F2 | Resuelto: el usuario aprobó P-F1 a P-F4, opción A, el 2026-12-10; registro en §24 | Cambiar estas decisiones requiere nueva aprobación y alinear pantallas y tests esperados |
| S-F3 | Hay al menos un cliente activo de 003 para el primer slice; si falta, flujo Agenda independiente | No requiere endpoint nuevo; nuevo cliente puede cargarse en otra pestaña |
| S-F4 | Browser puede perder File/intento al recargar y copiar history.state al duplicar pestaña | Advertencia/guard y verificación manual; no prometer recuperación segura de request_id |
| S-F5 | 100 trabajos/1.000 notas-cambios y 20 por página sirven como muestra inicial, no cuota | Ampliar solo con uso/evidencia; no virtualización anticipada |
| S-F6 | Integración financiera real llega conforme plan backend; no existe todavía por haber contrato | F7–F9 quedan pendientes sin habilitación ni SC financiero ficticio |
| S-F7 | La navegación admite cuarto destino conservando labels configurables/44 px | F101/F602 deben ajustar reflow/altura real; no aceptar overflow del shell actual |
| S-F8 | Originales JPEG/PNG/PDF y textos compartidos conservan riesgos aceptados P-5/P-6 | No prometer antivirus/saneamiento; otra clasificación sería cambio de producto |

## 24. Decisiones del usuario (P-F)

**Aprobadas por el usuario el 2026-12-10**, todas con la opción A (la recomendada). Ya están incorporadas al cuerpo del documento. No cambian las decisiones backend P-1 a P-6.

| ID | Pregunta | Decisión aprobada | Descartado / costo aceptado | Dónde se aplica |
|---|---|---|---|---|
| **P-F1** | ¿Cómo preferís ver los trabajos al entrar desde una computadora? | **A**: Tablero por etapas, con trabajos y “Ver más” por etapa; Lista sigue disponible. Prioriza el seguimiento operativo sin arrastrar tarjetas | B: Lista primero; C: solo Lista en la primera entrega. El tablero ocupa más espacio | DD-F4, S-24, F201 |
| **P-F2** | En el celular, ¿cómo querés recorrer las etapas? | **A**: Una etapa por vez, elegida arriba, con recorrido vertical; Lista sigue disponible. Permite lectura con una mano desde 320 px | B: Lista de todos los trabajos primero; C: grupos de etapas desplegables. Cambiar de etapa agrega un toque | DD-F5, S-24, F201 |
| **P-F3** | ¿Cuánta dirección querés ver en cada tarjeta del tablero? | **A**: Dirección al tocar “Ver dirección”, desplegada en el lugar. Número, nombre, cliente y entrega quedan siempre visibles; no se agregan importes | B: dirección siempre visible; C: dirección solo en la ficha. Consultarla agrega un toque | DD-F13, S-24/C-19, F201 |
| **P-F4** | ¿Cómo querés avisar que cerrar un trabajo no cancela lo que se debe? | **A**: Aviso dentro de “Cambiar etapa”, antes de guardar, con saldo conocido o indicación de que no se puede verificar; se confirma con el mismo botón. El cierre sigue permitido y no modifica deuda ni cobros | B: confirmación adicional; C: aviso después del cambio. Se acepta el aviso integrado sin otro paso | DD-F14, cambio de etapa, F203 |

## 25. Hallazgos y preguntas para backend

No se modifica el contrato para resolver estos puntos. Se distinguen preguntas de capacidad técnica de las P-F de producto; el diseño no asume respuestas nuevas.

| ID | Evidencia y pregunta concreta al backend | Impacto / supuesto operativo | ¿Qué bloquea? |
|---|---|---|---|
| H-F1 | 409 invalid_state comparte capacidad, revisión, estado, vínculos y request incompatible. ¿Se mantiene el código común sin razón estructurada? | Se respeta el contrato actual: mensajes neutros por operación, recarga explícita y ningún reintento ciego. No parsear detail | No bloquea núcleo. Un mensaje exacto por causa requeriría cambio aprobado de contrato |
| H-F2 | Project no expone can_change_customer/currency ni opening_voided. ¿Se conserva validación únicamente al comando? | No deducir guard de historial/origin/capabilities; ayuda y posible 409. Restauración de apertura anulada no se etiqueta terminal sin dato autorizado | No bloquea con fallback actual; bloquea prometer deshabilitación preventiva exacta |
| H-F3 | ProjectList no tiene count ni totales por etapa. ¿Se conserva paginación items/has_more? | “n cargados” y Hay más, columnas no solicitadas Cargar etapa. No sumatoria total | No bloquea; total exacto no se ofrece |
| H-F4 | Capabilities vive en cada Project, sin disponibilidad global ongoing. ¿La habilitación de acceso a S-28 se hará por entrega y permiso, validando ausencia con POST 409? | F7 depende de despliegue real; no probe de alta/id ficticio ni bandera inventada | No bloquea núcleo. Antes de activar S-28 debe confirmarse despliegue; con 409 no hay escritura |
| H-F5 | No hay lectura por command request_id para alta/nota/subida. ¿Se mantiene recuperación por reenvío idéntico en memoria? | Conservar id/payload/File; tras recarga revisar ficha/lista sin afirmar rollback o éxito por igualdad de texto | No bloquea; recuperación garantizada tras recarga queda fuera del contrato |
| H-F6 | Fronteras de 005 están declaradas, sus rutas y UI todavía no están aprobadas | No enlazar Cancelar/Anular/Reemitir a destinos inventados; texto y advertencias explican qué hacer en módulo dueño | 005 bloquea la integración real del cambio de moneda con presupuestos enviados y de la aprobación con cuotas. El alta en curso de S-28/F703 depende de la fase 7 backend y de 006/007 según ADR-035; no depende de 005 |
| H-F7 | Estado actual: `router.tsx` registra pantallas funcionales 001–003 y S-24 a S-27 de 004: `PublicOnly` para `/login`, `/signup` y `/forgot-password`, `RequireSession` para la aplicación y `RequirePermission` para rutas de `settings.manage`. `ci.yml` ya incluye el job `e2e` con mkcert y el binario HTTPS: Chromium en push/PR y WebKit seleccionable por `workflow_dispatch` | El cierre F605 alinea README, documentos generales y las páginas del atlas que alcanza el suplemento 004. Las páginas 02, 07, 10, 14, 18, 19 y 20 del atlas todavía conservan textos anteriores al frontend, su CI, sus E2E o los contratos actuales: quedan anotadas en [PENDIENTES](../../docs/diagramas/PENDIENTES.md). El estado detallado y los límites quedan en tasks.md | No bloquea el núcleo; la existencia del job no acredita una corrida WebKit ni equivale a entregar finanzas o verificar un entorno desplegado |

No se detectó un campo sensible de costos/caja en Project/Note/Attachment/Adjustment que obligue a ocultarlo para cumplir permisos. Eso no certifica implementaciones futuras: F701/F901 prueban JSON y ausencia de requests y backend mantiene su barrido. Los canarios de despliegue de /projects, JSON, multipart y margen son obligaciones aprobadas del plan, no huecos a resolver con un cambio frontend.

**Backend operativo y entorno comprobado**: [operación del despliegue](../../docs/operacion-despliegue.md#proyectos-spec-004-contenido-fuera-de-los-registros-d-1-y-d-2-y-adjuntos-privados-d-3), apartados “Verificación automática del servidor (proyectos)”, “Señales del módulo y runbook”, “Retirar y reintentar…” y “Registro de verificaciones”, documenta canarios de las 28 rutas, log/auditoría/métricas y retiro/reintento en **pruebas locales con PostgreSQL y MinIO reales en contenedores**, router y servicios reales. [ADR-036](../../docs/adr/036-adjuntos-privados-y-compensacion-s3.md) define privacidad y compensación; [ADR-037](../../docs/adr/037-barrido-horario-limpieza-adjuntos-retirados.md), barrido horario implementado en #134 (`05aab4a`) y tests de caída, fallo, apagado y réplicas. No acredita proxy/CDN/APM, registros del proveedor, límites del proxy ni alertas desplegadas: siguen pendientes de un entorno real. Los `409`/`403` financieros del barrido de canarios prueban privacidad del rechazo, sin aceptar F7–F9.

## 26. Riesgos y límites

| Riesgo | Mitigación / estado |
|---|---|
| Perder trazabilidad entre aprobación visual e implementación | P-F1 a P-F4 A siguen registradas en §24; F1–F5 implementadas, F6 con evidencia y pendientes por fila en tasks.md |
| Contadores parciales interpretados como total | Texto cargados/Hay más y columnas no consultadas explícitas |
| Listas desactualizadas por offset/concurrencia | Deduplicar, refrescar, mantener páginas por filtro; no prometer snapshot |
| Espera de sincronización tras nota/archivo pierde revisión | Aviso de guardado confirmado con lectura fallida; bloquear comandos de revisión hasta releer |
| Interrupción móvil pierde borrador/File | Guard de salida y memoria, sin prometer recuperación/offline; reenvío idéntico antes de recargar |
| 409 genérico induce diagnóstico incorrecto | H-F1 y mensajes neutros, revisión por usuario, no request modificado para forzar éxito |
| Original pesado o PDF inseguro | No previews automáticas; límites backend; PDF descarga y ayuda de originales, no antivirus |
| Ajuste/motivo contiene dato sensible | Audiencia compartida explícita P-6 A; sin clasificación automática prometida |
| Cuarto destino rompe 320 px con término largo | Tarea de navegación con barra y espacio real, controles 44 px y pruebas del glosario renombrado |
| Poca holgura de rendimiento | Corrida F604 final: lista 146,3/150 ms, diálogo Event Timing 184/200 ms, entrada 199.100/200.000 B. DD-F24 acepta solo feedback modal, sin relajar otros gates; dispositivo físico pendiente |
| Finanzas de 004 sin proveedores reales | API y UI operativas implementadas; F7–F9, SC-001 financiero y SC-002 siguen pendientes; no cerrar SC con MSW ni ceros de capacidad ausente |
| Evidencia operativa incompleta por rol | F601 demuestra recorrido completo del Administrador y solo parte como Operador; faltan sus acciones listadas en tasks.md, incluida la apertura de contenido de archivos, sin deducirlas de permisos ni de un botón visible |
| Foco tras recuperar una recarga fuera de la lista | DD-F22 pendiente en ficha/notas/archivos para PR aparte; F602 sigue abierta, aun con Chromium CI verde |
| Modalidad de teclado de textarea por instancia | DD-F23 cubre eventos recibidos por la instancia montada; no hay memoria global previa al montaje. Limitación explícita, sin resolverla en este cierre documental |
| Pestaña bloqueada tras una lectura lenta | Enlaces “Abrir imagen”/“Descargar” con aviso y foco (DD-F21); resultado manual en Safari/iOS real (T-004-F402) |
| Releer originales sin caché HTTP consume datos móviles | Lectura solo por acción explícita, sin precarga (DD-F11, DD-F19); revisar con uso real antes de cambiar la decisión |

## 27. Matriz de mantenimiento

| Cuando cambie… | Actualizar en el mismo cambio… |
|---|---|
| Ruta/section/query de SPA | Inventario, navegación, rutas, ADR-033 aplicado, guard/foco, pruebas URL y E2E |
| Campo/endpoint/error/permisos 004 | Contrato backend por su arquitecto, generación 004, tabla §12, contextos/campos §13, estados y tareas afectadas |
| Capacidad o fase de activación | §9, superficies S-28/S-29/C-26…29, dependencia de tasks, mocks de entrega y verificación real; no marcar aprobada otra spec |
| Orden/nombre/tipo de etapa | Query compartida/lista no confirmada, tarjeta/diálogo, historias snapshot sin reescritura y regresión 002 |
| Cliente/rol/archivo de tercero | Selector y S-22, referencias históricas, guardas ADR-034 y regresión 003 |
| Revisión/solicitud/resultado incierto | Modelo de estado/colas/invariantes, diagramas y tests de respuesta tardía/reenvío/salida de sesión |
| Archivo/límite/descarga/retiro | Spec/contrato/backend por aprobación, C-24, helpers API, UX/a11y, D-3 y E2E bytes/permiso/ETag |
| Texto/token/navegación | Glosario, ADR-030, regla y marcadores de §3.1, tabla visual y matriz foco/táctil, escenarios 320 px/zoom/renombrado |
| Dinero/plan/versiones/margen | Contrato/autoridad backend, estados y firma frontend, helper firmado, fases dependientes y evidencia del libro real |
| P-F resuelta por el usuario | Registro de aprobación de ui.md/tasks, supuestos, preguntas/reportes y tests esperados; no convertir recomendación en aprobación automática |
| Resultado de a11y/performance/manual | NFR/estado/checkpoints, evidencia reproducible o limitación explícita, reporte; no cambiar umbral para hacer pasar una corrida |
| Patrón compartido extraído | Imports de consumidores previos, claves y tests regresivos 002/003, inventario de evidencia y contrato de props |

La actualización documental acompaña a la implementación, en el mismo cambio; no se escribe “verificado” por existir un caso planificado. Cualquier hallazgo de diseño vuelve al arquitecto antes de resolverlo en código. El checkpoint y revisión de cada fase pertenecen al flujo del proyecto; el merge lo hace el usuario.
