# UI (frontend): Cuentas de dinero y movimientos de caja

**Spec**: [spec.md](spec.md) · **Fecha**: 2026-12-28 · **Autor**: frontend-architect
**Estado**: **Aprobado (2026-12-30).** Revisado por la sesión de orquestación y por Codex; la propuesta se trabajó en la rama `propuesta/ui-005-006-007` (último commit `162bc5a`). P-F3 y P-F4 (§24) siguen pendientes con la opción A por defecto. Ninguna tarea se considera implementada por estar escrita aquí.
**Revisiones** (sesión de la Mac, 2026-12-28): ronda 1 (24 cambios) y ronda 2 (B1–B3, A2–A7) aplicadas. Revisión de Codex (29/12, 5 puntos) aplicada. H-F2 y H-F4 quedan **resueltos con 0.2.0** (referencias de tercero y {proyecto}, `current_opening`).
**Base del diseño**: `main` `68b8ede`; pasado a `specs/` sobre `main` `0858f82` (contratos aditivos 0.2.0, #157).
**Contrato canónico**: [006 v0.2.0](contracts/openapi.yaml), aprobado el 2026-12-19, con referencias a 001; se consumen también 002 (categorías), 003 (terceros) y 004 (proyectos).

La spec, el plan, el data-model, el contrato y ADR-042 a ADR-044 de 006 están aprobados. Este documento diseña su presentación y no cambia P-1…P-6 A ni las correcciones M-3, M-5 e I-3. Las decisiones que necesitan al usuario están en §24 (P-F) y los huecos del contrato en §25 (H-F).

**Convención**: `DD-F`, `INV-F`, `BR-F`, `NFR-F`, `S-F`, `P-F` y `H-F` pertenecen a 006; citar `006/INV-F3` en comentarios futuros. Se conserva la numeración de producto de pantallas y componentes: 004 terminó en S-29 y C-29; 006 agrega **S-30 a S-37** y **C-30 a C-41**. Como 006 se diseña antes que 005, 005 continúa después de los números de 006 para no reusar identificadores. Las historias, FR y SC remiten a spec.md sin reescribirlos.

| Documento | Responsabilidad |
|---|---|
| Este `ui.md` | Rutas, pantallas, estados, contratos de componentes, errores, foco, decisiones locales, huecos y plan de pruebas de frontend |
| `tasks.md` §Frontend (cuando se apruebe) | Fases TDD y evidencia de cierre; §23 de este documento es su borrador |
| `plan.md`, `data-model.md`, `contracts/openapi.yaml` de 006 | Diseño backend aprobado; no se modifican |
| UI de [001](../001-empresas-usuarios/ui.md) a [004](../004-proyectos/ui.md) | Sesión, navegación, datos, terminología (§3.1 de 004), componentes y reglas vigentes |
| [Glosario](../../docs/glosario.md#términos-de-caja-006) | Nombres aprobados; §3 propone los textos de interfaz que faltan |

## 0. Contexto y validación del stack

**Brownfield: SPA con sesión, panel financiero de lectura intensa y formularios de una pantalla.** Al diseñar, `main` tiene 001–003 y el núcleo operativo de 004 implementados; 006 tiene diseño backend aprobado y su implementación backend está en curso por fases (el contrato declara `x-delivery-phase` y las rutas de fases no entregadas responden `409 invalid_state`). No existe nada de caja en `web/`.

Stack verificado abriendo `web/package.json`: React/React DOM 19.3.1, TypeScript 5.9.3, Vite 8.3.8, React Router 8.5.3, TanStack Query 5.104.3, openapi-fetch 0.17.0, openapi-typescript 7.13.0, React Hook Form 7.90.0, Zod 4.6.7 con resolvers 5.9.1, radix-ui 1.8.1/shadcn 4.23.1, Tailwind 4.3.3, Sonner 2.0.8, lucide-react 1.57.0. Tests: Vitest 5.0.5, Testing Library 16.3.3, MSW 3.0.3, Playwright 1.64.1, axe 4.14.0. Node 24.22.0, npm. **Diseño sobre ese stack, sin dependencias nuevas.** Decime si va por otro lado.

No se ejecutó la CLI de `ui-ux-pro-max` (este rol no ejecuta comandos); se aplican sus reglas de Quick Reference que ya rigen 004: objetivos táctiles, jerarquía, estados de formulario, foco y movimiento reducido. La convención visual existente prevalece.

**Reutilización verificada abriendo los archivos:**

| Evidencia | Uso en 006 |
|---|---|
| `app/router.tsx`, `app/AppShell.tsx` | Rutas lazy bajo `RequireSession` → `AppShell`; barra inferior/sidebar con destinos por `useCan`. 001/DD-F15 previó escalar la barra hasta 5 destinos: Caja sería el quinto (§5, P-F1) |
| `features/auth/session.ts` (`useCan`, `usePermissionCheck`) | UX por permiso; el servidor decide. Sin `role === 'admin'` |
| `components/FormDialog.tsx`, `ConfirmDialog.tsx`, `BlockedActionDialog.tsx` | Anular, apertura, arqueo, archivar/restaurar y avisos de acción bloqueada; sin primitive de modal nuevo |
| `components/ErrorState`, `EmptyState`, `PageHeader`, `FormAlert`, `RefreshErrorAlert`, `ReadOnlyNotice`, `ArchivedSection`, `LiveRegion`, `listState.ts` | Estados de carga, vacío, error, recarga fallida y anuncios con las mismas formas `ReadState`/`PageActions` |
| `components/CustomerPicker.tsx` | Selector en el lugar, genérico por props (búsqueda, Ver más, selección); sirve sin cambiar su contrato para el tercero opcional (C-40) y para el {proyecto} (C-39) |
| `lib/useListPaging.ts`, `lib/useDebouncedValue.ts`, `lib/useHistoryStateValue.ts` | Paginación de 20 con Ver más y foco; búsquedas de selectores en `history.state` (ADR-033) |
| `lib/money.ts` | Centavos enteros sin float; `formatMoney` produce «ARS 12.000,00» y, como `parseMoneyInput`, **no acepta negativos**. 006 agrega `formatSignedMoney` (DD-F6); 004 definió `formatSignedProjectMoney` (004/ui.md §16, sin implementar) para su F7, que se apoyará en este |
| `lib/format.ts` (`formatDateTime`, `formatCalendarDate`) | Fechas de calendario sin `new Date(YYYY-MM-DD)`; instantes en la zona de la empresa |
| `lib/initialFocus.ts`, `useOpenerFocus.ts`, `removalFocus.ts`, `unsavedChanges.ts` | Foco de llegada por RootLayout, retorno a disparador, foco tras retiro y guard de salida |
| `features/projects/attachmentFile.ts`, `useAttachmentUpload.ts`, `useAttachmentContent.ts`, `api/projectAttachments.ts` | Reglas de archivo (15 MiB, tipos, tamaños legibles), subida con `request_id` congelado, lectura `no-store` y pestaña bloqueada. ESLint prohíbe importar otra feature: se extrae solo lo que no cambia de máquina (DD-F10): `attachmentFile.ts` a `lib/`, el helper de blob y `Content-Disposition` a `api/`, y `useAttachmentContent` se generaliza; la subida de caja es un hook propio |
| `features/configuration/categories/api.ts` (`useCategories`) | Se reutiliza tal cual, con la misma clave y la misma consulta (`include_archived=true`, sin `type`), extraído a `api/categories.ts`. La caja filtra en el cliente (BR-F15) |
| `api/projects.ts`, `api/parties.ts` | Lecturas compartidas de 004 y 003 para los selectores de proyecto y tercero |
| `api/queryKeys.ts`, `app/queryClient.ts`, `api/client.ts`, `api/errorMessages.ts` | Caché única, reintentos recuperables solo en lecturas, mutaciones sin retry, contextos de error por operación |

**Validación prevista** (al implementar, no en este diseño): `npm run check` en `web/`, `make check` y `npm run e2e`. Al implementar F1 se agrega la entrada `006` a `web/redocly.yaml` y `generated/006.ts`, como 004 F1.

## 1. Resumen ejecutivo

Se agrega la sección **Caja** para el Administrador: un panel con el saldo de cada cuenta y el total por moneda (S-30), el alta y edición de cuentas (S-31/S-33), la ficha de cuenta con su historial y saldo acumulado (S-32), tres formularios de una pantalla para **gasto**, **ingreso** y **transferencia o cambio de moneda** (S-34 a S-36) y el detalle de una operación, desde donde se anula entera y se maneja su comprobante (S-37). El arqueo y la apertura corregida son diálogos de la ficha.

Nada de esto llega al Operador: todo exige `money_accounts.manage`. Para 007 se deja definido el selector de cuenta **sin saldo** (C-30) que el Operador usará al cobrar.

La UI no calcula saldos ni costos: muestra los del servidor, nunca suma monedas, no guarda tipo de cambio y solo muestra el implícito como ayuda mientras se carga. Toda corrección es anular la operación completa con motivo, desde su detalle. El comprobante se adjunta después de confirmar el dinero, en la misma pantalla, con un pedido separado y repetible: si falla, el gasto sigue registrado y el comprobante queda pendiente a la vista.

## 2. Constitution Check (frontend)

| Principio | Aplicación verificable |
|---|---|
| I. Simplicidad | Gasto, ingreso y transferencia en **una pantalla** cada uno; imputación y comprobante opcionales en la misma. Lenguaje “entra/sale”, “saldo negativo”, “anular”; sin “debe/haber” ni “asiento” |
| II. Configurable | Categorías de 002 por id y tipo, nunca por nombre; Proyecto/Cliente con los marcadores de 004 §3.1. Sin reglas por rubro |
| III. Aislamiento | El servidor autoriza cada recurso; caché limpia al salir; ningún dato de caja en URL personal, storage ni consola |
| IV. Dinero | Centavos enteros con moneda; helper firmado sin float (DD-F6); nunca suma ARS+USD; ambos importes de un cambio de moneda; tasa implícita solo visual, no enviada ni guardada (DD-F7); sin edición de movimientos |
| V. SDD | Spec y backend aprobados intactos; huecos en §25 sin inventar campos |
| VI. Tests primero | Plan TDD por comportamiento visible y red interceptada en el borde HTTP (§23); E2E reales para dinero, anulación y comprobante |
| VII. Mobile-first | Base 360×640, mínimo 320 CSS px, objetivos 44×44 px; SC-001 (gasto en menos de 20 s desde el celular) guía el orden de campos de S-34 |

Preserva las invariantes de 001–004. La aprobación de este documento no certifica resultados de performance ni accesibilidad medidos.

## 3. Usuarios, contexto y lenguaje

| Perfil | Contexto | Consecuencia |
|---|---|---|
| Administrador en la obra o el taller | Celular, una mano, señal variable, atención dividida | Gasto con los campos mínimos arriba; foto del comprobante desde la cámara en el mismo formulario; resultado del comprobante visible sin salir |
| Administrador en el escritorio | Revisa saldos, concilia a ojo, corrige | Panel con totales por moneda, historial con filtros y acumulado, detalle de operación antes de anular |
| Operador | No ve caja | Ningún destino, pedido ni dato de caja. Solo usará C-30 dentro del cobro de 007 |

**Textos de interfaz propuestos** (los términos de dominio vienen del glosario; los configurables usan los marcadores de 004 §3.1):

| Concepto | Texto en pantalla | Semántica / regla |
|---|---|---|
| Sección | Caja | Destino de navegación (P-F1). “Caja efectivo” es el nombre de una cuenta, no de la sección |
| Cuenta de dinero | Cuenta | Tipos: Efectivo, Banco, Billetera virtual, Otra. Reservados de 010: “Cartera de cheques”, “Cheques propios a debitar” (solo lectura si aparecen) |
| Saldo | Saldo / Saldo negativo | Firmado del servidor. Negativo se muestra con signo **y** la palabra “negativo”, nunca solo en rojo |
| Total por moneda | Total en ARS / Total en USD | Uno por moneda; nunca un total combinado |
| Saldo a una fecha | Saldo al {fecha} | `as_of`; texto de ayuda: “Con los movimientos hasta ese día. Las anulaciones se ven como están hoy.” |
| Apertura | Saldo inicial / Apertura | No es ingreso ni gasto |
| Movimiento | Entra / Sale | `direction` in/out |
| Clasificación | Apertura, Ingreso, Gasto, Transferencia, Arqueo; con 007: Cobro, Pago a proveedor, Compra de contado, Pago a empleado, Pago directo a empleado, Aporte de socio, Retiro de socio | Del campo `classification`, nunca del nombre de categoría |
| Operación | Operación | Agrupa los efectos de una acción; se anula entera |
| Anular | Anular / Anulada | Con motivo; tachado **y** la palabra “Anulada”; no se desanula |
| Imputación | Imputar a {proyectos} | Parte del costo de un gasto; nunca de un ingreso o transferencia |
| Cambio de moneda | Transferencia entre monedas | Importe que sale e importe que entra |
| Tipo de cambio implícito | Tipo de cambio implícito (no se guarda) | Ayuda visual mientras se carga, con “≈” |
| Comprobante | Comprobante | Privado, solo Administrador. Distinto de “Archivos” de {proyectos} |
| Arqueo | Arqueo / Contado / Saldo esperado / Diferencia / Sobrante / Faltante | Diferencia = contado − esperado, a hoy, sin movimientos de mañana |

## 4. Inventario de pantallas

| ID | Superficie / ruta | Acceso y propósito | Fase F / backend |
|---|---|---|---|
| Shell | Navegación principal | Quinto destino **Caja** con `money_accounts.manage` (P-F1) | F1 / B1 |
| S-30 | `/cash` | Panel: cuentas con saldo, total por moneda, filtros de archivo/moneda/fecha; accesos a Gasto, Ingreso, Transferencia y Nueva cuenta | F1 / B1 |
| S-31 | `/cash/accounts/new` | Alta de cuenta con saldo inicial firmado y fecha | F1 / B1 |
| S-32 | `/cash/accounts/:accountId` | Ficha: saldo, datos, historial con acumulado y filtros, arqueos; acciones de cuenta | F1 (historial) · F3 (acciones) · F5 (arqueo) |
| S-33 | `/cash/accounts/:accountId/edit` | Editar nombre; tipo y moneda solo si el servidor lo permite | F3 / B3 |
| S-34 | `/cash/expenses/new` | Gasto: fecha, cuenta, importe, categoría, descripción, tercero, imputación y comprobante | F2 / B2 (comprobante F4 / B5) |
| S-35 | `/cash/incomes/new` | Ingreso directo con categoría y tercero opcional | F2 / B2 |
| S-36 | `/cash/transfers/new` | Transferencia entre cuentas propias, misma moneda o entre monedas | F3 / B3 |
| S-37 | `/cash/operations/:operationId` | Detalle de una operación: efectos de caja, anulación completa y comprobante | F1 (anular apertura) · F2/F3 (directos y transferencias) · F4 (comprobante) |
| C-30 | En formularios de 006 y en el cobro de 007 | Selector de cuenta sin saldo (`/money-account-options`): `<select>` nativo | F1 |
| C-31 | En S-32 | Historial de movimientos con acumulado | F1 |
| C-32 | En S-34 | Editor de imputación por importe o porcentaje | F2 |
| C-33 | En S-34/S-35/S-36/S-37 | Comprobante: slot único, retirados y resultado pendiente | F4 / B5 |
| C-34 | En S-37 | Diálogo Anular operación | F1 |
| C-35 | En S-32 | Diálogo Registrar apertura; solo se ofrece con `current_opening = null` (H-F4 resuelto) | F3 / B3 |
| C-36 / C-37 | En S-32 | Diálogo de arqueo en dos pasos / Historial de arqueos | F5 / B6 |
| C-38 | En S-32 | Archivar / restaurar cuenta | F3 / B3 |
| C-39 | En C-32 y filtros de C-31 | Selector de {proyecto}: reúso de `CustomerPicker` (nombre «P-0012 · Nombre», pista con la moneda) | F2 |
| C-40 | En S-34/S-35 y filtros de C-31 | Selector de tercero (reúso de `CustomerPicker`) | F2 |
| C-41 | En S-31, S-34 a S-36, C-35, C-36 | Campo de importe; variante firmada para saldo inicial y contado | F1 |

**Fuera de alcance**: editar o borrar movimientos o imputaciones; reemplazo oculto de una operación; cobros, pagos, compras y cuentas corrientes (007); cheques y sus tipos de cuenta (010); importación y conciliación (008); reportes y flujo de caja (009); un panel en Inicio. No se agrega ruta para anular desde una fila del historial (DD-F4).

## 5. Mapa de navegación

```mermaid
flowchart TD
    NAV[Inicio · Agenda · Proyectos · Caja · Ajustes]
    PANEL[S-30 Panel de cuentas]
    NEWACC[S-31 Nueva cuenta]
    ACC[S-32 Ficha de cuenta]
    EDIT[S-33 Editar cuenta]
    EXP[S-34 Gasto]
    INC[S-35 Ingreso]
    TRF[S-36 Transferencia]
    OP[S-37 Detalle de operación]
    DLG[C-35 Apertura · C-36 Arqueo · C-38 Archivar]
    NAV --> PANEL
    PANEL -->|Nueva cuenta| NEWACC
    NEWACC -->|201 y replace| ACC
    PANEL -->|Nombre de la cuenta| ACC
    PANEL -->|Gasto · Ingreso · Transferencia| EXP & INC & TRF
    ACC -->|Gasto o Ingreso con account_id| EXP & INC
    ACC --> EDIT
    EDIT -->|Guardar y replace| ACC
    ACC --> DLG
    ACC -->|Ver operación| OP
    EXP & INC & TRF -->|Ver operación tras 201| OP
    OP -->|Cuenta| ACC
```

Atrás recupera filtros y páginas en caché de S-30 y del historial de S-32. Guardar alta o edición de cuenta reemplaza el formulario en el historial. Los formularios de dinero **no** navegan solos tras 201: muestran el resultado en el lugar (§14.5) para resolver el comprobante; “Ver operación” y “Volver a Caja” usan `replace` para que Atrás no vuelva a un formulario ya enviado. Cancelar vuelve al origen interno conocido en `state` o, sin él, al panel. Los diálogos no son rutas. Las rutas directas funcionan sin `state`.

**Quinto destino.** La barra de 001 (DD-F15) escala hasta 5 destinos. Orden: **Inicio · Agenda · {Proyectos} · Caja · Ajustes**. El Operador sigue viendo 4 porque no tiene `money_accounts.manage`; el Administrador ve 5. Con 5 destinos, a 320 px «Proyectos» se cortaría a mitad de palabra: el criterio verificable es que **a 320 px ninguna etiqueta predeterminada se corta dentro de una palabra** (NFR-F2), y la mitigación es una letra menor en las etiquetas de la barra por debajo de 360 px. Al implementar se actualizan `app/shell.test.tsx` y el comentario «four labelled destinations» de `app/AppShell.tsx`. 007 no suma un sexto destino (H-F9 respondida).

## 6. Rutas, sesión y autorización

```text
RequireSession → AppShell
├── cash                              CashPanelPage        S-30
├── cash/accounts/new                 AccountNewPage       S-31
├── cash/accounts/:accountId          AccountPage          S-32
├── cash/accounts/:accountId/edit     AccountEditPage      S-33
├── cash/expenses/new                 ExpenseNewPage       S-34
├── cash/incomes/new                  IncomeNewPage        S-35
├── cash/transfers/new                TransferNewPage      S-36
└── cash/operations/:operationId      OperationPage        S-37
```

Todas bajo un prefijo `/cash` para que el destino Caja quede activo en cualquier pantalla de la sección (DD-F1). Los paths de la SPA no copian los de la API (`/money-accounts`, `/cash-expenses`, `/operations`), igual que 004 no expone `limit`/`offset`.

### 6.1 Parámetros

| Ubicación | Estado permitido | Normalización |
|---|---|---|
| URL de S-30 | `archived=exclude|include|only`, `currency=ARS|USD`, `as_of=YYYY-MM-DD` | Se omiten defaults (`exclude`, sin moneda, sin fecha). Valores inválidos se descartan y se corrige la URL con replace; no se mandan a la API |
| URL de S-32 | `section=movements|counts|data`, `from`, `to`, `category_id`, `party_id`, `project_id`, `status=all|active|voided` | UUID y fechas validados; `from > to` se corrige a vacío con aviso; cambio de filtro reinicia páginas |
| URL de S-34/S-35 | `account_id` UUID opcional (desde la ficha). `project_id` queda **reservado para 004 fase 9** (gasto desde la ficha {del proyecto}); hoy no tiene punto de entrada y no se implementa | Se verifica contra C-30; nunca un nombre como autoridad |
| URL de S-36 | `from_account_id`, `to_account_id` opcionales | Igual que arriba |
| `history.state` | Búsquedas asentadas de C-39 y C-40 (`cashProjectSearch`, `cashPartySearch`), origen de retorno | `useHistoryStateValue`, 300 ms, como 004 (ADR-033) |
| Memoria del formulario | Campos, `File`, `request_id` y cuerpo congelado, recibo del comando | Solo la instancia; sin restaurar tras recargar |

Los ids de tercero y proyecto en la URL son UUID, como `customer_id` en 004; ningún nombre, descripción, importe o motivo va en la URL. `limit` y `offset` son transporte de query.

### 6.2 Guards, permisos y sesión

Como 004 §6.2: las pantallas quedan bajo `RequireSession` y fuera del guard de `settings.manage`. Ocultar el destino con `useCan('money_accounts.manage')` es UX. Si un Operador entra por URL, se pide el recurso; el servidor responde 403, `/me` se relee por el manejo global y la pantalla muestra **“Sin permiso”** (`ForbiddenState`) sin revelar si el id existe. Las acciones que mueven dinero se ofrecen solo con `financial_operations.manage`, anular con `movements.void`; el servidor vuelve a autorizar cada comando. **La autorización real la hace el servidor.**

401 en cualquier punto: salida central de 001 (cancelar queries, limpiar caché, desmontar formularios y `File`, revocar Object URLs, login con `next` saneado). No se reenvía ningún comando al volver.

## 7. Reglas de UI (BR-F)

| ID | Regla | Base |
|---|---|---|
| BR-F1 | Saldos, acumulados y totales se muestran tal como llegan; la UI no suma, resta ni recalcula saldos | FR-005, BR-05 |
| BR-F2 | Nunca se suman monedas ni se muestra un total combinado | Constitución IV, AccountPanel |
| BR-F3 | Saldo negativo: signo, la palabra “negativo” y advertencia informativa; no se pide una segunda confirmación | P-2 A, BR-05 |
| BR-F4 | Los importes de movimientos son positivos; el sentido lo da la acción (gasto sale, ingreso entra) | BR-01 |
| BR-F5 | Saldo inicial y contado son los únicos importes con signo; se cargan con “Saldo negativo (descubierto)” | P-2 A, P-6 A |
| BR-F6 | Transferencia en la misma moneda envía el mismo importe en ambos lados; entre monedas pide los dos importes y nunca autocompleta uno desde el otro | FR-003, BR-02 |
| BR-F7 | El tipo de cambio implícito se calcula con enteros, se muestra con “≈”, no se envía, no se guarda y no aparece en el resultado | Constitución IV, DD-F7 |
| BR-F8 | Fecha de negocio: por defecto hoy en la zona de la empresa; máximo mañana de la empresa (`companyToday`); la fecha mínima la decide el servidor (422 si es anterior al piso) | P-4 A, M-5 |
| BR-F9 | Movimientos e imputaciones no se editan; la única corrección es anular la operación entera con motivo y registrar otra | BR-04, BR-08 |
| BR-F10 | Anular se ofrece solo en el detalle de la operación, mostrando todos sus efectos antes de confirmar | Historia 5, DD-F4 |
| BR-F11 | El acumulado de una fila es el de toda la cuenta hasta esa fila, aunque los filtros oculten otras; se rotula así | P-4 A, US-4.3 |
| BR-F12 | Una anulada se muestra tachada, con “Anulada”, motivo, autor y fecha; aporta cero | Historia 5 |
| BR-F13 | Una cuenta archivada se consulta, no recibe hechos nuevos; sí se pueden anular sus operaciones | BR-06 |
| BR-F14 | Imputación: un modo por gasto (importe o porcentaje), hasta 100 {proyectos} distintos, suma ≤ gasto; vista previa entera, autoridad del servidor | P-3 A |
| BR-F15 | Categorías: una sola lectura de 002 (`include_archived=true`, sin `type`) filtrada en el cliente. Formularios: del sentido, `archived=false` y `system=false`. Filtro del historial: todas, archivadas y de sistema incluidas (para filtrar «Ajuste de arqueo») | DD-6 de plan |
| BR-F16 | Comprobante después del dinero, pedido aparte y repetible; si falla, el dinero no se toca y se ve “Comprobante pendiente” | P-5 A, FR-013 |
| BR-F17 | 409 recibe texto neutro por operación y acción de releer; no se afirma la causa ni se reintenta solo | Contrato (un solo `invalid_state`), H-F1 |
| BR-F18 | Un reintento de un comando conserva el mismo `request_id` y cuerpo; un 503 no prueba que no se guardó | FR-009, DD-3 de plan |
| BR-F19 | Advertencias del recibo (`negative_balance`, `account_restored`) se muestran después de confirmar, no como predicción | CommandReceipt |
| BR-F20 | Arqueo: el servidor fija el día; la UI muestra esa fecha y que excluye movimientos de mañana; una vista previa vieja se vuelve a calcular | P-6 A, I-3 |
| BR-F21 | El Operador no recibe ninguna respuesta de caja con saldo, ni siquiera en precargas | FR-008, FR-014 |

## 8. Requisitos no funcionales (NFR-F)

| ID | Objetivo | Verificación |
|---|---|---|
| NFR-F1 | WCAG 2.2 AA; cero violaciones axe serious/critical en cada pantalla y diálogo; todo usable con teclado | Fase de verificación; axe no certifica AA por sí solo |
| NFR-F2 | Sin scroll horizontal desde 320 CSS px, con 5 destinos y el plural configurado más largo; zoom 200 %. **A 320 px ninguna etiqueta predeterminada de la barra se corta dentro de una palabra** | E2E a 320 px; strings máximos (nombre de cuenta 120, descripción 2.000, importe MAX_SAFE); test de la barra |
| NFR-F3 | LCP p75 ≤ 2,5 s en `/cash` y ficha; CLS ≤ 0,1; INP ≤ 200 ms | Misma metodología que 004 F604 (5 calentamientos, 20 muestras, CPU 4×) |
| NFR-F4 | Feedback visible ≤ 100 ms salvo apertura de diálogos modales (004/DD-F24); render de 20 filas de historial p75 ≤ 150 ms bajo CPU 4× | Igual que 004 |
| NFR-F5 | Incremento JS de la sección Caja ≤ 80 KB gzip; ningún chunk exclusivo de pantalla > 40 KB; entrada pública sin cambio | Build; Caja no entra en el chunk de entrada ni del shell |
| NFR-F6 | Un pedido por combinación de filtros y página; 20 filas; ningún pedido por fila para resolver nombres | Tests de red; con las referencias de 0.2.0 (H-F2 resuelto) |
| NFR-F7 | Objetivos ≥ 44×44 CSS px, separación ≥ 8 px; inputs ≥ 16 px | Incluye radios de modo, casilla de negativo y botones de fila de imputación |
| NFR-F8 | Cero importes, saldos, descripciones, motivos, contados o nombres de cuenta en URL, consola, storage o métricas | Tests de privacidad con valores canario |
| NFR-F9 | SC-001: gasto en menos de 20 s desde el celular | Prueba de tarea con el primer cliente, registrada aparte; no se acredita con latencia de API |
| NFR-F10 | Navegadores mínimos heredados de 001 | Chromium y WebKit E2E; dispositivo real aparte |

## 9. Permisos y disponibilidad

| Superficie | Permiso que decide (UX) | Administrador | Operador |
|---|---|---|---|
| Destino Caja, S-30, S-32, historial, S-37 | `money_accounts.manage` | Sí | No: sin destino; por URL, “Sin permiso” tras 403 |
| Nueva cuenta con saldo inicial cero / editar / archivar / restaurar | `money_accounts.manage` | Sí | No |
| Nueva cuenta con saldo inicial distinto de cero | + `financial_operations.manage` | Sí | No |
| Gasto, ingreso, transferencia | `money_accounts.manage` + `financial_operations.manage` + `customer_receipts.create` (el selector C-30 lo exige); la UI verifica los tres con `useCan` | Sí | No |
| Apertura, arqueo | `money_accounts.manage` + `financial_operations.manage` | Sí | No |
| Anular operación | Solo dueños `cash` y `ledger` (`owner`): `movements.void` más `money_accounts.manage` (cash) o `party_finances.manage` (ledger). Dueños `project` y `quote`: sin botón | Sí | No |
| Comprobante de operación | Dueño `cash`: `money_accounts.manage`; dueño `ledger` (007): además `party_finances.manage`. Dueños `project` y `quote`: sin comprobante | Sí | No |
| C-30 selector sin saldo | `customer_receipts.create` | Sí (formularios de 006) | Sí, solo dentro del cobro de 007 |

Con la matriz actual el Administrador tiene todo y el Operador nada de caja; las columnas existen para que la UI no deduzca un permiso de otro. **Fases no entregadas:** el contrato registra las 21 rutas y responde `409 invalid_state` en las de fases posteriores. La UI **no** ofrece una acción antes de la fase frontend que la entrega y no usa un 409 para averiguar disponibilidad (como 004 H-F4).

## 10. Arquitectura e invariantes

### 10.1 Capas y módulos

```mermaid
graph TB
    ROUTER[Router lazy por ruta]
    SHELL[AppShell y RequireSession]
    PAGES[features cash páginas contenedoras]
    VIEW[features cash components presentación]
    SHARED[components compartidos y primitives Radix]
    READS[api categories parties projects lecturas compartidas]
    DATA[features cash api queries y comandos]
    FILES[lib attachmentFile y useOperationAttachmentUpload, api operationAttachments y operations]
    CACHE[TanStack Query y queryKeys]
    HTTP[api client unwrap errores]
    API[Go API REST 001 a 006]
    ROUTER --> SHELL --> PAGES
    PAGES --> VIEW --> SHARED
    PAGES --> READS --> CACHE
    PAGES --> DATA --> CACHE
    PAGES --> FILES --> HTTP
    CACHE --> HTTP --> API
```

`features/cash/` contiene páginas, comandos y componentes no compartidos. `useCategories()` se extrae de `features/configuration/categories/api.ts` a `api/categories.ts` tal cual: misma clave y misma consulta (`include_archived=true`, sin `type`); cada pantalla filtra en el cliente (como 004 hizo con etapas). El selector de cuenta sin saldo (C-30) y su lectura van a `components/` y `api/moneyAccountOptions.ts` porque 007 los usa. Archivos, con alcance acotado (DD-F10): `attachmentFile.ts` a `lib/`, `api/operationAttachments.ts` con el helper de blob y `Content-Disposition` extraído en `api/`, `useAttachmentContent` generalizado y `lib/useOperationAttachmentUpload.ts`. **Ubicación compartida con 007** (que usa los mismos componentes en sus operaciones): C-32, C-33 y C-34 van a `components/` como presentación; `impliedRateText` y `previewPercentAllocations` van a `lib/`; el comando de anular va a `api/operations.ts`; `settlementRemainder` lo ubica 007. No se agrega store, capa Repository ni wrapper del router.

### 10.2 Invariantes del diseño (INV-F)

| ID | Propiedad | Prueba responsable |
|---|---|---|
| INV-F1 | Ningún saldo, total, acumulado ni costo se calcula en el cliente; la única aritmética es la vista previa de imputación y la tasa implícita, ambas enteras, rotuladas y no enviadas | Unitarias de helpers y de pantalla |
| INV-F2 | Ningún componente suma importes de monedas distintas | Unitaria con fixture multimoneda |
| INV-F3 | Server state solo en caché; ninguna cuenta, movimiento u operación se copia a Context/store | Revisión + tests de invalidación |
| INV-F4 | Cada comando congela `request_id` y cuerpo al enviar; un reintento explícito usa exactamente los mismos; uno nuevo nace solo con una acción nueva sobre contenido distinto | Unitarias de comandos con respuesta incierta |
| INV-F5 | Tras cualquier comando confirmado se invalidan panel, cuentas afectadas (por `account_revisions`), sus historiales y la operación; nunca se escribe un saldo derivado en caché | Integración con red interceptada |
| INV-F6 | El comprobante nunca se envía en el mismo pedido que el dinero, y su fallo no reenvía ni deshace el comando de dinero | Integración S-34 con subida fallida |
| INV-F7 | Anular se envía con el `operationId` de la operación, nunca de un movimiento, y solo desde S-37 | Test de S-37 y ausencia de botón en C-31 |
| INV-F8 | Todo importe con signo se presenta con texto, no solo color | a11y + unitaria del helper |
| INV-F9 | Toda acción que quita su disparador entrega el foco a un destino conectado y estable (004/INV-F9) | Tests de foco por diálogo y retiro |
| INV-F10 | El foco de llegada lo pone RootLayout (`useInitialFocus` donde corresponde); ninguna pantalla enfoca en un efecto propio | Tests de navegación |
| INV-F11 | Ninguna respuesta de caja con saldo se pide sin `money_accounts.manage` en la sesión, ni se precarga en el shell | Test de red con sesión de Operador |
| INV-F12 | Ningún dato de caja en URL personal, storage, consola o métricas; `File` y Object URL solo en memoria y revocados | Tests de privacidad y salida de sesión |
| INV-F13 | Los nombres configurables de 002 se usan en todo texto que nombre {proyectos} o {clientes} (004 §3.1) | Tests con terminología no predeterminada |
| INV-F14 | Los inputs conservan lo escrito ante refetch, 409 o 503; nada se resetea sin una acción explícita | Tests de formulario |

## 11. Modelo de estado

### 11.1 Clasificación

| Pieza | Categoría | Dónde vive |
|---|---|---|
| AccountPanel (páginas, totales, `as_of`), MoneyAccount, MovementPage, Operation, CashAttachmentPage, CashCountPage | Server state | QueryCache, claves de §11.3 |
| MoneyAccountOptions, Category[], PartyList, ProjectList de selectores | Server state | Claves propias o compartidas existentes |
| CashCountPreview | Server state efímero | Resultado de la mutación de vista previa, guardado en el estado local del diálogo; no va a caché |
| Filtros de S-30 y S-32, sección de S-32 | URL state | §6.1 |
| Búsquedas asentadas de C-39 y C-40 | Estado de navegación | `history.state` (ADR-033) |
| Campos de formularios, modo de imputación, filas, errores | Client local | RHF en la página |
| `request_id`, cuerpo congelado, recibo del comando confirmado, estado del comprobante | Client local | Instancia del comando en la página; se descarta al salir |
| `File` elegido y Object URL abierto | Client local | Componente de comprobante; revocado al dejar de usarse |
| Diálogo abierto, paso del arqueo, refs de foco | Client local | Contenedor; un solo modal a la vez |
| Toasts, tema | Client global existente | Providers existentes |

### 11.2 Queries y paginación

Defaults vigentes: staleTime 30 s, hasta 2 reintentos solo recuperables en lecturas, mutaciones sin retry. El panel y el historial usan `useInfiniteQuery` con 20 por página y offset = páginas recibidas × 20, deduplicando por id y con “Actualizar resultados” (004 §11.2). Cada página del panel trae los `totals` del conjunto completo filtrado, no de la página: se muestran los de la **página recibida más recientemente**, sin rótulo de fecha. La cabecera de la ficha (S-32) tiene una sola fuente, `GET /money-accounts/{id}`; no se combina con `MovementPage.current_balance`.

### 11.3 Claves de caché e invalidación

| Familia | Clave conceptual |
|---|---|
| Toda caja | `['cash']` |
| Panel | `['cash','accounts', {archived, currency, asOf}]` |
| Cuenta | `['cash','account', id]` (saldo actual; la ficha no tiene `as_of`) |
| Historial | `['cash','account', id, 'movements', filters]` |
| Arqueos | `['cash','account', id, 'counts']` |
| Operación | `['cash','operation', id]` |
| Comprobantes | `['cash','operation', id, 'attachments']` |
| Selector sin saldo | `['money-account-options', {currency}]` (fuera de `['cash']`, porque lo usa 007) |
| Categorías | `queryKeys.settings.categories` existente |
| Proyectos / terceros | Claves existentes de `api/projects.ts` y `api/parties.ts` |

| Comando confirmado | Invalidación |
|---|---|
| Crear cuenta | `['cash']` y opciones; sembrar nada (el recibo no trae la cuenta); replace a S-32 con `account_id` |
| Editar / archivar / restaurar | `['cash','account', id]`, panel y opciones |
| Gasto / ingreso / transferencia / apertura / arqueo | Panel, cada cuenta de `account_revisions`, sus historiales y arqueos, opciones; si hubo imputación, las claves de costos de 004 cuando existan (fase 9) |
| Anular | Lo mismo, más `['cash','operation', id]`; si el recibo trae `account_restored`, panel con archivadas |
| Comprobante subido / retirado | `['cash','operation', id, 'attachments']` |

Ningún saldo se escribe a mano en caché: el recibo no trae saldos (contrato), así que siempre se relee.

### 11.4 Resultados inciertos

Igual que 004 §11.4. Todos los comandos de 006 llevan `request_id`. Ante red caída, 503 o abort después de enviar: “No pudimos confirmar si se guardó.” con **Reintentar el mismo envío** (mismo id y cuerpo) y **Revisar la cuenta** (relee historial). Para 503 el contrato dice explícitamente que no se infiere rollback. Cambiar el contenido después de un resultado incierto exige primero resolverlo o aceptar el aviso “Puede haberse guardado: revisá la cuenta antes de cargarlo de nuevo.”. Tras recargar se pierde el intento en memoria; no se promete recuperarlo (H-F5 de 004).

**Foco**: INV-F10 cubre el foco al llegar a una pantalla (lo pone RootLayout); INV-F9, el foco después de una acción (diálogos, retiros, resultado en el lugar). Un resultado incierto no mueve el foco: queda en el aviso del diálogo o del formulario.

**En diálogos** (C-34 anular, C-35 apertura, C-36 arqueo, C-38 archivar o restaurar): ante red o 503 el diálogo **queda abierto** con “No pudimos confirmar si se guardó.” y **Reintentar el mismo envío** (mismo `request_id` y cuerpo). “Cerrar” descarta el intento, y es seguro porque ningún reintento posterior duplica efectos: anular de nuevo es no-op y conserva el primer motivo; una segunda apertura da 409 si la primera se guardó; un arqueo nuevo da 409 porque cambió la actividad; archivar o restaurar un estado ya alcanzado es no-op. Al cerrar se relee lo afectado.

## 12. Contrato de consumo del API

### 12.1 Endpoints de 006

Canónico: `specs/006-cuentas-dinero/contracts/openapi.yaml`; paths relativos a `/api/v1`. Tipos derivados de `generated/006.ts`; alias humanos en `api/types.ts`.

| Método y path | Entrada → respuesta | Consumidor / fase backend |
|---|---|---|
| GET /money-accounts | `archived`, `currency`, `as_of`, limit/offset → AccountPanel | S-30 / B1 |
| POST /money-accounts | AccountCreate → 201 CommandReceipt | S-31 / B1 |
| GET /money-accounts/{accountId} | sin `as_of` (la ficha muestra siempre el saldo actual) → MoneyAccount | S-32, S-33 / B1 |
| PATCH /money-accounts/{accountId} | AccountUpdate → CommandReceipt | S-33 / B3 |
| POST /money-accounts/{accountId}/opening | OpeningCreate → 201 CommandReceipt | C-35 / B3 |
| POST /money-accounts/{accountId}/archive · /restore | RevisionCommand → CommandReceipt | C-38 / B3 |
| GET /money-accounts/{accountId}/movements | filtros, limit/offset → MovementPage | C-31 / B1 |
| GET /money-account-options | `currency`, `limit=100`, offset → MoneyAccountOptions (`has_more`) | C-30 / B1 (también 007) |
| POST /cash-expenses | CashExpenseCreate → 201 CommandReceipt | S-34 / B2 |
| POST /cash-incomes | CashIncomeCreate → 201 CommandReceipt | S-35 / B2 |
| POST /cash-transfers | TransferCreate → 201 CommandReceipt | S-36 / B3 |
| GET /operations/{operationId} | → Operation | S-37 / B1 |
| POST /operations/{operationId}/void | VoidInput → CommandReceipt | C-34 / B1 (apertura) · B2 · B3 · B6 |
| GET · POST /operations/{operationId}/attachments | limit/offset → CashAttachmentPage (vigente e historia en una sola lista paginada; sin `include_removed`) · multipart AttachmentUpload → 201 CommandReceipt | C-33 / B5 |
| DELETE /operations/{operationId}/attachments/{attachmentId} | RequestCommand (JSON) → 204 | C-33 / B5 |
| GET /operations/{operationId}/attachments/{attachmentId}/content | bytes (`cache: 'no-store'`, 004/DD-F19) | C-33 / B5 |
| POST /money-accounts/{accountId}/cash-count-preview | CashCountInput → CashCountPreview | C-36 / B6 |
| GET · POST /money-accounts/{accountId}/cash-counts | → CashCountPage · CashCountCreate → 201 CommandReceipt | C-37 · C-36 / B6 |

### 12.2 Recursos de otras specs

| Recurso | Datos usados | Uso |
|---|---|---|
| GET /categories (002) | `useCategories()` existente: `include_archived=true`, sin `type`, misma clave. Filtro en el cliente: formularios con el `type` del sentido, `archived=false` y `system=false`; el filtro de C-31 usa todas, archivadas y de sistema incluidas | Selector de categoría de S-34/S-35 y filtro de C-31 |
| GET /parties (003) | `q`, sin filtro de rol; `include_archived=false` en los formularios y `include_archived=true` en el filtro de C-31 | C-40 tercero opcional de cualquier rol (DD-6 de plan) |
| GET /parties/{partyId} | Nombre para el filtro de C-31 llegado por URL | Una lectura, no por fila |
| GET /projects y /projects/{projectId} (004) | `q`, number/name/currency; `archived=exclude` en la imputación y `archived=include` en el filtro de C-31 | C-39 imputación y filtro de C-31 |
| GET /me | Permisos, `base_currency`, zona horaria | Defaults de moneda y de “hoy” |

### 12.3 Ejemplos de tipos (el valor es el tipo)

```json
{
  "request_id": "UUID string",
  "effective_on": "YYYY-MM-DD string",
  "account_id": "UUID string",
  "amount": { "amount_cents": "integer (1..9007199254740991)", "currency": "ARS | USD" },
  "category_id": "UUID string",
  "description": "string (1..2000)",
  "party_id": "UUID string | null",
  "allocations": "[] | [{ project_id, amount: Money }] | [{ project_id, basis_points: integer (1..10000) }]"
}
```

```json
{
  "request_id": "UUID string",
  "counted_balance": { "amount_cents": "integer (−MAX_SAFE..MAX_SAFE)", "currency": "ARS | USD" },
  "effective_on": "YYYY-MM-DD string (el que devolvió la vista previa)",
  "expected_activity_revision": "integer"
}
```

### 12.4 Frontera de datos sensibles

Todo recurso de 006 salvo `/money-account-options` es solo del Administrador. El selector del Operador trae solo id, nombre, tipo y moneda; C-30 no agrega nada y no se combina con ninguna lectura con saldo. El recibo de comando no trae saldos. Los comprobantes son bytes privados leídos por la API de mismo origen, sin URL pública ni caché HTTP del navegador. **No se detectó en el contrato un campo sensible que la UI deba ocultar por CSS.** Los nombres de presentación que faltaban (tercero y {proyecto}) llegan con las referencias de 0.2.0 (§25 H-F2, resuelto).

## 13. Estrategia de errores

### 13.1 Taxonomía y mensajes

Se usan `ApiError`, `messageForError`, `applyServerFieldErrors` y el manejo global. Contextos nuevos: `cashAccount`, `cashAccountCreate`, `cashAccountUpdate`, `cashArchive`, `cashOpening`, `cashExpense`, `cashIncome`, `cashTransfer`, `cashVoid`, `cashAttachment`, `cashCount`. No se amplía ErrorCode ni se parsea `detail`.

| Situación | Texto propuesto / acción | Conservación y foco |
|---|---|---|
| Primera lectura falla (red/500/503) | “No pudimos cargar esta información.” · Reintentar | ErrorState de la superficie |
| Refetch falla con datos | “No pudimos actualizar esta información.” · Reintentar; saldos marcados “Puede no estar al día” | Conservar datos; bloquear comandos que dependen de revisión (editar, archivar, apertura, arqueo) |
| 403 de pantalla | “Sin permiso” tras releer `/me` | Sin revelar existencia |
| 403 de acción | “No tenés permiso para hacer esto.” “Si lo necesitás, pedíselo a un administrador.” | Aviso con foco; la acción deja de ofrecerse |
| 404 cuenta/operación | “No encontramos esta cuenta.” / “No encontramos esta operación.” · Volver a Caja | Descartar la ficha en caché |
| 400/415 JSON | “No pudimos enviar los datos. Actualizá la aplicación y probá de nuevo.” | Defecto; formulario intacto |
| 422 | Error por campo y resumen enlazado si hay varios; `allocations.N` a su fila del pedido congelado | Foco al resumen o primer inválido |
| 422 en `as_of` del panel | “No podemos calcular el saldo a esa fecha con estos filtros. Probá sin filtro de moneda o con otra fecha.” | Filtros intactos |
| 409 nueva cuenta / editar | `name_taken` (0.2.0, H-F7): “Ya hay una cuenta activa con ese nombre.” en el campo Nombre. `invalid_state`: “No pudimos guardar la cuenta. Puede que la cuenta haya cambiado.” · Actualizar datos | Borrador intacto |
| 409 gasto | “No pudimos registrar el gasto. Revisá que la cuenta, la categoría y {los proyectos} sigan activos.” · Actualizar opciones | Formulario intacto; sin reenvío. Una fecha anterior al piso es 422 (§13.2) |
| 409 ingreso | “No pudimos registrar el ingreso. Revisá que la cuenta y la categoría sigan activas.” · Actualizar opciones | Igual |
| 409 transferencia | “No pudimos registrar la transferencia. Revisá que las dos cuentas sigan activas.” | Igual |
| 409 apertura | “No pudimos registrar el saldo inicial. Si ya hay uno vigente, anulalo primero desde su operación.” | Diálogo abierto, valores intactos |
| 409 archivar | “No pudimos archivar la cuenta. Para archivarla, el saldo tiene que ser cero.” · Actualizar | Releer la cuenta |
| 409 restaurar | `name_taken` (0.2.0): “Ya hay otra cuenta activa con este nombre. Cambiá el nombre de esta cuenta o el de la cuenta activa que lo usa.” · enlace **Editar esta cuenta** (S-33 admite archivadas). `invalid_state`: “No pudimos restaurar la cuenta. Actualizá para ver su estado.” | Releer la cuenta |
| 409 anular | “No pudimos anular la operación. Puede que una cuenta archivada que se restauraría tenga el nombre ocupado, o que el estado haya cambiado.” Debajo, cada cuenta archivada de `cash_effects` con su enlace **Editar** para cambiarle el nombre · Actualizar operación | Motivo intacto |
| Operación de dueño `project` o `quote` | No se ofrece Anular (S-37 lee `owner`). Texto fijo: “Esta operación se anula desde {el proyecto}.” / “Esta operación se anula desde {el presupuesto}.” | Sin botón |
| 409 arqueo confirmar | “Cambió algo desde el cálculo (un movimiento nuevo o el día). Calculá de nuevo la diferencia.” | Vuelve al paso 1 con el contado cargado; foco a “Calcular diferencia” |
| 409 comprobante | “No pudimos agregar el comprobante. Puede que ya haya uno vigente: actualizá para verlo.” | `File` intacto |
| 413 / 415 / 422 comprobante | Textos de 004 §13.1 (15 MiB, JPEG/PNG/PDF, archivo no aceptado) | Selección intacta |
| Red/503 después de enviar | “No pudimos confirmar si se guardó.” · Reintentar el mismo envío / Revisar la cuenta | Mismo `request_id` y cuerpo |
| Sin conexión | Igual que 004: banner existente “Sin conexión”; al enviar, “No pudimos confirmar el envío. Revisá tu conexión.” | Conservar lo local; sin cola ni reenvío al reconectar; estado incierto si el envío salió |

### 13.2 Campos

Scope `cashAccount`: name, type, currency, opening_balance.amount_cents, opening_date. `cashExpense`/`cashIncome`: effective_on, account_id, amount.amount_cents, category_id, description, party_id, allocations.N.project_id, allocations.N.amount.amount_cents, allocations.N.basis_points. `cashTransfer`: effective_on, source_account_id, destination_account_id, source_amount.amount_cents, destination_amount.amount_cents, description. `cashOpening`: balance.amount_cents, effective_on, description. `cashVoid`: reason. `cashCount`: counted_balance.amount_cents. required → “Completá este dato.”; invalid_value → “Revisá este dato.” con ayuda del campo (para `effective_on`: “Revisá la fecha: no puede ser posterior a mañana ni anterior al saldo inicial de la cuenta.”); un error sin campo visible va a FormAlert. Nunca se muestra el valor rechazado.

## 14. Pantallas y matriz de estados

Cada bloque de red distingue primera carga de refetch; un error de una lista hija no desmonta la ficha. Las acciones de fases no entregadas no aparecen.

### 14.1 S-30 Panel de cuentas (Historia 4.2, US-4.3)

```text
Celular 320–639 px                         Escritorio
[ Caja                                ]    [ Caja                 + Gasto  Ingreso  Transferencia ]
[ + Gasto ] [ Ingreso ] [ Transferencia ]  [ Total en ARS  ARS 1.234.567,89 · Total en USD  −USD 1.200,00 (negativo) ]
[ Total en ARS  ARS 1.234.567,89         ]    [ Mostrar: Activas | Incluir archivadas | Solo archivadas ]
[ Total en USD  −USD 1.200,00 · negativo ]    [ Moneda: Todas | ARS | USD ]  [ Saldo al: fecha (opcional) ]
[ Filtros (n)                         ]    [ Cuenta              Tipo       Moneda  Saldo            ]
[ Caja efectivo · Efectivo · ARS      ]    [ Caja efectivo       Efectivo   ARS     ARS 12.300,00    ]
[ Saldo ARS 12.300,00                 ]    [ Banco Nación        Banco      USD     −USD 1.200,00 negativo ]
[ Banco Nación · Banco · USD          ]    [ Ver más cuentas                                       ]
[ Saldo −USD 1.200,00 · negativo      ]    [ + Nueva cuenta                                        ]
[ Ver más cuentas                     ]
[ + Nueva cuenta                      ]
[ Inicio | Agenda | Proyectos | Caja | Ajustes ]
```

Orden: PageHeader “Caja”; las tres acciones de dinero (con `financial_operations.manage`), **Gasto** como primaria porque es la más frecuente (SC-001); totales por moneda; filtros; lista; “Nueva cuenta”. Los totales son una lista de definiciones, uno por moneda que traiga `totals`, en el orden del servidor; sin total combinado (BR-F2). Con `as_of` el encabezado dice “Saldo al {fecha}” y la ayuda de §3; sin él, “Saldo actual” con la ayuda “Incluye movimientos con fecha de mañana, si los hay.”. La UI no sabe si una cuenta tiene movimientos de mañana, así que esa ayuda se muestra siempre, en una línea discreta.

Cada cuenta es una fila con enlace en el nombre a S-32, tipo, moneda, saldo firmado y, si corresponde, insignias “Archivada” y “Saldo negativo”. En celular es una tarjeta vertical; en escritorio, una tabla semántica (`table` con encabezados) porque se compara saldo entre filas. Sin importes en el título ni en el enlace; el saldo está en su propia celda con nombre accesible “Saldo de {cuenta}”.

| Estado | Qué se ve |
|---|---|
| Idle | Filtros normalizados de la URL; caché autorizada |
| Primera carga | 3 skeletons “Cargando cuentas”; totales en skeleton, nunca “0” |
| Refetch | Contenido conservado, `aria-busy`, “Actualizando…”; sin acciones sobre placeholder de otro filtro |
| Vacío sin filtros | No ocurre en la práctica (Caja efectivo sembrada). Si ocurre: “Todavía no hay cuentas.” · Nueva cuenta |
| Vacío filtrado | “No hay cuentas con estos filtros.” · Limpiar filtros; si `archived=exclude`, “Ver también archivadas” |
| Error inicial | ErrorState con Reintentar; filtros intactos |
| Error Ver más | Filas conservadas, error debajo con Reintentar |
| 422 `as_of` | Texto de §13.1 junto al filtro de fecha; foco al filtro |
| Success | Orden del servidor; Ver más si `has_more`; foco de paginación como 004 §14.1 |

### 14.2 S-31 Nueva cuenta y S-33 Editar cuenta (Historia 1, US-1.6 a US-1.8)

```text
[ ← Caja ]
Nueva cuenta
[ Nombre *                                  ]
[ Tipo *   ( ) Efectivo ( ) Banco ( ) Billetera virtual ( ) Otra ]
[ Moneda * ( ) ARS ( ) USD                  ]
[ Saldo inicial *          0,00             ]
[ ] Saldo negativo (descubierto)
[ Fecha del saldo inicial *   dd/mm/aaaa    ]
Desde esta fecha se pueden cargar movimientos. Un saldo inicial no es un ingreso.
[ Guardar ] [ Cancelar ]
```

Defaults: moneda base de `/me`, saldo inicial vacío (requerido; “0,00” se acepta), fecha hoy de la empresa, máximo mañana. Tipo con radios nativos (4 opciones caben a 320 px en dos filas). Sin elegir tipos de cheques. El submit congela AccountCreate con `request_id` nuevo; 201 → replace a S-32 con el `account_id` del recibo y toast “Creaste la cuenta {nombre}.”; si el recibo trae `negative_balance`, aviso persistente en la ficha “La cuenta empieza con saldo negativo.”.

S-33 edita **nombre** siempre; **tipo** y **moneda** se ofrecen con la ayuda permanente “El tipo y la moneda solo se pueden cambiar si la cuenta nunca tuvo movimientos ni saldo inicial, aunque estén anulados.” La UI no tiene dato para saberlo (H-F3): decide el servidor con 409. No se edita saldo ni fecha de apertura; la ayuda remite a “Registrar saldo inicial” (C-35). PATCH lleva solo lo cambiado; nada cambiado → vuelve a la ficha sin pedido. Caja efectivo sembrada se edita igual (renombrar conserva historia).

| Estado | S-31 / S-33 |
|---|---|
| Idle | Formulario editable; S-33 con skeleton hasta leer la cuenta |
| Envío | “Guardando…”, campos congelados, sin doble envío |
| Error | 422 por campo; 409 de §13.1; incierto con mismo `request_id` |
| Success | Replace a S-32, toast, advertencias del recibo |
| Archivada (S-33) | Se puede renombrar (H-F8 respondida); aviso “Cuenta archivada” arriba. Es la salida del 409 de restaurar y de anular |

### 14.3 S-32 Ficha de cuenta (Historia 4.1, Historia 5, Historia 6)

```text
[ ← Caja ]                                     [ Editar ]
Banco Nación
Banco · USD · Archivada (si corresponde)
[ Saldo actual  −USD 1.200,00 · negativo ]
  Incluye movimientos con fecha de mañana.
[ + Gasto ] [ Ingreso ] [ Transferir ]      (no en archivada)
Movimientos | Arqueos | Datos
[ h2 de la sección elegida ]
... C-31 / C-37 / datos ...
[ Registrar saldo inicial ] [ Hacer arqueo ] [ Archivar | Restaurar ]
```

El h1 es el nombre de la cuenta; `document.title` “{cuenta} · Caja · {empresa}”. Secciones como en 004 §14.3: enlaces con `aria-current`, `section` en la URL, foco al h2 solo al activar una sección; solo la elegida consulta. **Datos**: tipo, moneda y, para cuentas manuales, “Fecha de alta: {opening_date}”; para Caja efectivo sembrada, “Cuenta creada por el sistema.”. Con `current_opening` (0.2.0): “Saldo inicial vigente: {saldo} al {fecha} · Ver operación” (enlace a S-37 para anularlo); sin apertura vigente, no se afirma una fecha mínima. Creada/actualizada en la zona de la empresa.

Acciones (cada una con su permiso de §9): Gasto e Ingreso navegan a S-34/S-35 con `account_id`; Transferir a S-36 con `from_account_id`. **Registrar saldo inicial** (C-35), **Hacer arqueo** (C-36; solo cuentas de tipo regular y activas) y **Archivar/Restaurar** (C-38). En una cuenta archivada: aviso “Cuenta archivada: no recibe movimientos nuevos. Sus operaciones se pueden anular.” y solo Restaurar.

| Estado | Cabecera | Sección |
|---|---|---|
| Primera carga | Skeleton “Cargando la cuenta” | Skeleton de la sección |
| Refetch | Saldo marcado “Actualizando…” | Solo la lista `aria-busy` |
| Error | ErrorState; 404/403 neutros | Error local con Reintentar |
| Success | Saldo y datos del servidor | §14.4 / §14.10 |

### 14.4 C-31 Historial de movimientos (Historia 4.1, P-4 A, US-4.3)

Filtros (en `<form role="search">` desplegable en celular): Desde, Hasta, Categoría (todas, archivadas y de sistema incluidas, para poder filtrar «Ajuste de arqueo»), Tercero (C-40 con `include_archived=true`), {Proyecto} (C-39 con `archived=include`), Estado (Todos · Vigentes · Anulados). “Limpiar filtros”. Encima de la lista, siempre: **“El saldo acumulado de cada fila es el de toda la cuenta hasta ese movimiento, aunque los filtros oculten otros.”** (BR-F11).

```text
[ 14/12/2026 · Gasto · Combustible               ]
[ Sale ARS 12.000,00        Saldo ARS 88.000,00  ]
[ Descripción completa en texto plano            ]
[ Imputado a 2 {proyectos} · Con tercero         ]
[ Ver operación                                  ]
—
[ ~~13/12/2026 · Ingreso · Venta de rezago~~      ]
[ Anulada: motivo · autor · fecha               ]
[ Saldo ARS 100.000,00 (no cambia)               ]
```

Cada fila: fecha de negocio, clasificación (§3), categoría si hay, **Entra/Sale** con el importe positivo y la moneda, saldo acumulado firmado, descripción completa (texto plano, saltos preservados), autor y, si está anulada, tachado + “Anulada” + motivo/autor/fecha. Una transferencia dice “Transferencia” y su descripción; la cuenta del otro lado no viene en la fila: se ve en S-37, que ya trae las dos patas con nombre en `cash_effects[].account`. La contraparte en la fila es opcional y no forma parte de 0.2.0. Tercero e imputaciones: la fila muestra las referencias de 0.2.0, `party` (nullable) y `allocations[].project` (`number`, `name`, “archivado” si `archived`), sin ningún pedido por fila ni por id (DD-F5). **No hay acción de anular en la fila** (BR-F10): “Ver operación” lleva a S-37.

Orden: el del servidor (fecha, instante de registro, id, descendente). Ver más de a 20; foco como 004 §14.1. La cabecera no usa `current_balance` de la página (§11.2).

| Estado | Qué se ve |
|---|---|
| Primera carga | 5 skeletons “Cargando movimientos” |
| Refetch | Filas conservadas, `aria-busy`; no se mezclan filas de otro filtro |
| Vacío sin filtros | “Todavía no hay movimientos en esta cuenta.” · Gasto / Ingreso si hay permiso |
| Vacío filtrado | “No hay movimientos con estos filtros.” · Limpiar filtros |
| Error / Error Ver más | Como 004 |
| Success | Filas, acumulado y Ver más |

### 14.5 S-34 Gasto, S-35 Ingreso (Historia 2, P-3 A, P-5 A, SC-001)

```text
[ ← Caja ]
Registrar gasto
[ Importe *            ARS (moneda de la cuenta) ]
[ Cuenta *   Caja efectivo · ARS              v ]
[ Categoría *   Combustible                   v ]
[ Descripción *                                ]
[ Fecha *   hoy                                ]
[ Comprobante (opcional)  [ Sacar foto o elegir archivo ] ]
[ Más datos                                    ]
   Tercero (opcional)          C-40
   Imputar a {proyectos}        C-32
[ Guardar gasto ] [ Cancelar ]
```

**Orden pensado para SC-001**: importe primero (foco inicial declarado con `useInitialFocus`), cuenta, categoría, descripción, fecha con hoy por defecto y comprobante en la pantalla principal; tercero e imputación en “Más datos” (se abre solo si hay un error dentro). La moneda del importe es la de la cuenta elegida, mostrada junto al campo, no un selector. Cuenta con C-30 (sin saldo, DD-F2). Categoría con `<select>` nativo de categorías de egreso, `archived=false` y `system=false`, filtradas de `useCategories()` (BR-F15); vacío: “No hay categorías de egreso. Creá una en Ajustes > Categorías.” con enlace. Descripción requerida 1–2.000 code points (contrato), con contador accesible no anunciado por tecla. Fecha: input `date` nativo, `max` = mañana de la empresa (`companyToday`), sin `min` (lo decide el servidor, M-5; anterior al piso es 422).

S-35 Ingreso es igual sin imputación y con categorías de ingreso; título “Registrar ingreso”, botón “Guardar ingreso”.

**Envío en dos pasos visibles** (INV-F6):

1. **Dinero**: congela el cuerpo y su `request_id`; POST; 201 → la pantalla pasa a **resultado en el lugar** (el formulario se reemplaza por un panel con h2 “Gasto registrado”, que recibe el foco) con el resumen (importe, cuenta, categoría, fecha) y las advertencias del recibo: `negative_balance` → “La cuenta quedó con saldo negativo.”; `account_restored` no aplica a altas.
2. **Comprobante** (si se eligió un archivo): sube con su propio `request_id` al `operation_id` del recibo. Estados en el mismo panel: “Subiendo comprobante…” · “Comprobante agregado.” · **“Comprobante pendiente: el gasto ya está registrado.”** con “Reintentar el mismo envío” (mismo `File` e id), “Elegir otro archivo” y “Seguir sin comprobante”. Nunca se vuelve a enviar el gasto.

Acciones del panel de resultado: **Registrar otro gasto** (formulario limpio, conserva cuenta y fecha), **Ver operación** (replace a S-37) y **Volver a Caja** (replace). Si hay un comprobante subiendo o pendiente, salir pide confirmación con el diálogo de salida existente: “El comprobante todavía no está guardado. ¿Salir igual?” / “El gasto ya está registrado. Podés agregar el comprobante después desde la operación.” · Salir / Quedarme. Si no se eligió archivo, el panel ofrece “Agregar comprobante” (C-33) ahí mismo.

Sin toast tras 201: el h2 enfocado ya lo anuncia. **Antes de enviar**, un formulario con cambios usa `useUnsavedChangesGuard` con `LeaveWithoutSavingDialog` (existentes). Opcional: al 201, `replace` de la misma URL con `state: { registeredOperationId }`, para que una recarga muestre “Ya registraste este gasto · Ver operación” en vez de un formulario vacío.

| Estado | Formulario | Resultado |
|---|---|---|
| Idle | Editable; sin pedido | — |
| Lecturas de selectores | Skeleton en el selector; el resto del formulario usable | — |
| Envío | “Guardando…”; campos congelados; sin doble envío; offline: §13.1 | — |
| 422 | Por campo y resumen; filas de imputación del pedido congelado | — |
| 409 | Texto de §13.1, “Actualizar opciones” relee cuentas/categorías/{proyectos} | — |
| Incierto | Aviso con Reintentar el mismo envío / Revisar la cuenta | — |
| Success | Reemplazado por el panel | Advertencias, estado del comprobante, tres acciones |

### 14.6 C-32 Imputación a {proyectos} (P-3 A, US-2.5, US-2.6)

```text
Imputar a {proyectos}                     ( ) Por importe  ( ) Por porcentaje
[ P-0012 · Nombre {del proyecto} · USD ]  [ ARS 6.000,00 ]   [ Quitar ]
[ P-0015 · Otro {proyecto} · ARS       ]  [ ARS 4.000,00 ]   [ Quitar ]
[ + Agregar {proyecto} ]
Imputado ARS 10.000,00 de ARS 12.000,00 · Sin imputar ARS 2.000,00
El costo queda en ARS en {los proyectos} en USD, sin convertir.
```

- Un modo para todas las filas (radios). Cambiar de modo con filas cargadas pide confirmación “Se borran los importes cargados.” y conserva los {proyectos}.
- “Agregar {proyecto}” abre C-39; un {proyecto} ya elegido no se ofrece de nuevo. Máximo 100 filas; al llegar, el botón se reemplaza por “Llegaste al máximo de 100 {proyectos}.”.
- **Importe**: centavos positivos en la moneda del gasto (fija, mostrada). **Porcentaje**: entrada con hasta dos decimales (0,01 % = 1 punto base), 0,01–100.
- **Vista previa entera** (no autoridad): por importe, suma e “Imputado / Sin imputar”; por porcentaje, el importe estimado de cada fila con redondeo de mitad hacia arriba por fila (BigInt, sin float) rotulado “≈ … (lo confirma el servidor)”. Si la suma estimada supera el gasto o una fila da cero, se avisa antes de enviar con el mismo criterio del servidor (US-2.5): “Con estos porcentajes, el redondeo supera el gasto. Ajustá un porcentaje.”. No se reparte ningún residuo.
- Validación del cliente al enviar: sin duplicados, cada fila > 0, suma ≤ gasto (importe) o ≤ 100 % (porcentaje). El servidor decide.
- Un {proyecto} de otra moneda muestra la ayuda de la última línea del wireframe. Archivados no se ofrecen; cerrados sí.

### 14.7 S-36 Transferencia (Historia 3, US-3.4)

```text
[ ← Caja ]
Transferir
[ Desde *  Banco Nación · ARS            v ]
[ Hacia *  Caja USD · USD                v ]
[ Importe que sale *    1.200.000,00 ARS   ]
[ Importe que entra *       1.000,00 USD   ]
Tipo de cambio implícito (no se guarda): 1 USD ≈ 1.200,00 ARS
[ Fecha *   hoy                            ]
[ Descripción (opcional)                   ]
[ Guardar transferencia ] [ Cancelar ]
```

Misma moneda: un solo campo “Importe” y se envía igual en ambos lados (BR-F6). Distinta moneda: dos campos; **ninguno se calcula del otro**. La tasa implícita aparece solo con ambos importes válidos, como “1 unidad de la moneda del importe menor ≈ X de la otra” (con ARS/USD: “1 USD ≈ X ARS”), con dos decimales calculados con BigInt (DD-F7); tiene `aria-live="off"` y se lee al recorrer. “Desde” y “Hacia” no admiten la misma cuenta (el selector “Hacia” la excluye). Resultado en el lugar como §14.5 (comprobante opcional), con título “Transferencia registrada” y advertencia `negative_balance` si corresponde.

### 14.8 S-37 Detalle de operación (Historia 5, US-5.4 a US-5.7, P-5 A)

```text
[ ← Volver ]
Gasto del 14/12/2026
Registrado por {autor} el {fecha y hora}
[ Anulada: motivo · autor · fecha ]           (si corresponde)
Efectos en caja
[ Sale ARS 12.000,00 de Caja efectivo  · Combustible ]
[ Descripción ]
[ Imputado a: P-0012 · Nombre ARS 6.000,00 · P-0015 · Otro ARS 4.000,00 ]   (de allocations[].project)
Comprobante (C-33)                             (solo owner cash o ledger)
[ Anular operación ]                           (solo owner cash o ledger, con permiso, no anulada)
```

El h1 combina el `kind` y la fecha. “Efectos en caja” lista **todos** los `cash_effects` (una transferencia muestra las dos patas con sus cuentas, con nombre en `cash_effects[].account`, enlazadas a S-32). Si `complete_effects` es false, el texto y el enlace dependen de `owner` (no de `complete_effects`, que también es false para dueños `project` y `quote`): con `ledger`, “Esta operación también tiene efectos en cuentas corrientes.” y, solo si la sesión tiene `party_finances.manage`, el enlace a S-51 de 007, construido con el `party_id` que da `GET /ledger-operations/{operation_id}` (`Operation` de 006 no lo trae); sin ese permiso, el texto sin enlace. Con `project` o `quote`, el texto de abajo, sin enlace a S-51 (que daría 404).

**Según `owner`**: con `cash` o `ledger`, se ofrecen **Anular** (C-34) y el comprobante (C-33), cada uno con su permiso (§9; con `ledger`, el comprobante exige además `party_finances.manage`). Un Administrador sin `party_finances.manage` que abre una operación de dueño `ledger` no ve el comprobante (ni su sección) y no ve Anular. Con `project` o `quote`, ni botón ni comprobante, y el texto “Esta operación se anula desde {el proyecto}.” / “Esta operación se anula desde {el presupuesto}.”.

**`cash_effects` vacío es normal** (apertura o arqueo en cero, operaciones de dueño externo): en lugar de la lista, “Esta operación no movió dinero.”, con el título armado con `kind` y fecha. Volver usa el origen de `state`; sin él, la cuenta del primer efecto, y sin efectos, `/cash`.

### 14.9 C-34 Anular operación (Historia 5, BR-04)

FormDialog “¿Anular esta operación?”. Descripción armada desde `kind` y `cash_effects`: gasto con imputación → “Deja de contar en el saldo de {cuenta} y se quita su costo de {n} {proyectos}.”; transferencia → “Se anulan las dos partes: la salida de {cuenta A} y la entrada en {cuenta B}.”; apertura → “El saldo inicial deja de contar.”; arqueo → “El ajuste del arqueo deja de contar.” Siempre: “No se puede deshacer. Para corregir, registrá una nueva.” Campo **Motivo** obligatorio (1–2.000), botón “Anular” (destructivo), pendiente “Anulando…”. El `request_id` se congela al enviar; resultado incierto como §11.4 (el diálogo queda abierto).

Resultado: toast “Anulaste la operación.”; la ficha muestra el bloque “Anulada”; el botón Anular desaparece y el foco va a ese bloque (tabIndex −1). Recibo con `account_restored` → aviso persistente “Se restauró {cuenta} porque volvió a tener saldo.” (los nombres salen de `cash_effects` ya leídos). Ya anulada por otra persona: el servidor responde no-op con el primer motivo; la UI relee y muestra ese motivo, no el escrito. Errores en §13.1.

### 14.10 C-35 Registrar saldo inicial (P-2 A, US-1.7)

**Con `current_opening` de 0.2.0 (H-F4 resuelto).** “Registrar saldo inicial” se ofrece **solo con `current_opening = null`** en una cuenta activa. Con una apertura vigente (también en cero), C-35 no se muestra y la sección Datos muestra “Saldo inicial vigente: {saldo} al {fecha} · Ver operación”, que lleva a S-37 para anularla; anulada, vuelve a ofrecerse C-35. Así una apertura en cero tiene salida.

FormDialog con Saldo inicial (C-41 firmado), Fecha (máximo mañana) y Descripción opcional; ayuda “Solo puede haber un saldo inicial vigente. Para cambiarlo, anulá el anterior desde su operación y registrá uno nuevo. Fija la fecha desde la que se cargan movimientos.” Envía `expected_revision` de la cuenta leída; si la cuenta se está releyendo o la lectura falló, el envío queda bloqueado con explicación. Si otra persona registró una apertura entretanto, el 409 de §13.1 relee la cuenta y C-35 desaparece. Resultado incierto como §11.4.

### 14.11 C-36 Arqueo y C-37 Historial de arqueos (Historia 6, P-6 A, I-3, US-6.2)

Diálogo en dos pasos dentro del mismo FormDialog. `FormDialog` tiene un solo botón de envío: el paso 2 cambia `title` (“Revisá la diferencia”) y `submitLabel` (“Confirmar arqueo”), “Cambiar contado” va dentro de `children`, y al entrar al paso 2 el foco va a su encabezado (`tabIndex=-1`).

1. **Contado**: C-41 firmado “¿Cuánto hay?”; botón “Calcular diferencia” (POST preview, sin escritura).
2. **Diferencia**: “Saldo esperado al {effective_on}: X”, “Contado: Y”, “Diferencia: Z (sobrante | faltante | sin diferencia)”, ayuda “No incluye movimientos con fecha de mañana.”; con diferencia distinta de cero: “Se registra un ajuste de arqueo por la diferencia. No es un ingreso ni un gasto del negocio.”; con cero: “Se guarda la constancia, sin movimiento.” **Confirmar arqueo** es el envío del FormDialog; **Cambiar contado** (en el cuerpo) vuelve al paso 1 con el valor.

Confirmar envía contado, `effective_on` y `activity_revision` de la vista previa con un `request_id` nuevo. 409 → paso 1 con el texto de §13.1 (nunca se reconfirma sola). Red o 503 al confirmar: §11.4, el diálogo queda abierto con Reintentar el mismo envío. Éxito: toast “Guardaste el arqueo.”, cierre, foco a “Hacer arqueo”, invalidación de §11.3.

C-37 lista los arqueos: fecha, contado, esperado, diferencia (con signo y palabra), autor, “Anulado” si corresponde, y “Ver operación”. Vacío: “Todavía no hay arqueos en esta cuenta.”.

### 14.12 C-38 Archivar / restaurar cuenta (P-2 A, US-1.8)

Con saldo conocido distinto de cero, “Archivar” abre `BlockedActionDialog` (existente): “Para archivar, el saldo tiene que ser cero. Si es dinero que ya no está, registrá un gasto o un arqueo.” Con saldo cero: ConfirmDialog “¿Archivar {cuenta}?” / “Deja de aparecer al registrar movimientos. Se conserva todo su historial.” Envío con `expected_revision`. Restaurar: ConfirmDialog sin texto adicional; 409 de nombre ocupado según §13.1, con el enlace Editar esta cuenta. Resultado incierto como §11.4. Toasts “Archivaste la cuenta.” / “Restauraste la cuenta.”; foco al aviso de archivada o a “Archivar”, como 004.

### 14.13 C-33 Comprobante (P-5 A, FR-013)

Slot único por operación. Sin comprobante vigente: “Sin comprobante.” y selector “Sacar foto o elegir archivo” (sin forzar `capture`) + “Agregar comprobante”, con la ayuda **“JPEG, PNG o PDF, hasta 15 MiB. Solo lo ven los administradores.”**. Con comprobante: tipo, tamaño, dimensiones, autor/fecha, **Abrir** (imagen) o **Descargar** (PDF) y **Retirar**. Para reemplazarlo se retira y se agrega otro (el contrato no tiene reemplazo atómico). `GET /operations/{id}/attachments` devuelve metadatos e historia en **una sola lista paginada** (no hay `include_removed`): el vigente es el de `removed_at = null`. “Ver retirados” despliega las filas retiradas ya leídas (y Ver más si hay `has_more`), sin abrir/descargar, con “Retirado · {fecha}” o “Retirado; limpieza pendiente · {fecha}”. Lectura, pestaña bloqueada, revocación, subida incierta, cancelar carga y textos: como 004 §14.6, con `lib/attachmentFile.ts`, `api/operationAttachments.ts`, `useAttachmentContent` generalizado y `useOperationAttachmentUpload` (DD-F10). Solo en operaciones de dueño `cash` o `ledger`. En una operación anulada se puede seguir agregando evidencia; se muestra “La operación está anulada; el comprobante se conserva como evidencia.”.

## 15. Secuencias

### 15.1 Gasto con imputación y comprobante

```mermaid
sequenceDiagram
    actor A as Administrador
    participant P as S-34 Gasto
    participant API as API caja
    A->>P: Completa importe cuenta categoría y elige foto
    A->>P: Guardar gasto
    Note over P: Guardando y campos congelados
    P->>API: POST cash-expenses con request_id
    alt 422 o 409
        API-->>P: Problem
        Note over P: Formulario intacto y error enlazado
    else red o 503
        API--xP: sin confirmación
        Note over P: No pudimos confirmar y Reintentar el mismo envío
    else 201
        API-->>P: Recibo con operation_id y warnings
        Note over P: Panel Gasto registrado con foco en su h2
        P->>API: POST attachments con otro request_id
        alt subida falla
            API-->>P: error o sin respuesta
            Note over P: Comprobante pendiente y el gasto sigue registrado
        else 201
            API-->>P: Recibo del comprobante
            Note over P: Comprobante agregado
        end
        P->>API: Invalidar panel cuenta historial
    end
```

### 15.2 Anular desde el detalle

```mermaid
sequenceDiagram
    actor A as Administrador
    participant O as S-37 Operación
    participant API as API caja
    A->>O: Abre la operación desde una fila
    O->>API: GET operations id
    API-->>O: Operación con todos sus efectos
    A->>O: Anular y escribe motivo
    Note over O: Anulando y motivo congelado
    O->>API: POST void con request_id
    alt 409
        API-->>O: invalid_state
        Note over O: Texto neutro y Actualizar operación
    else 200
        API-->>O: Recibo con warnings
        Note over O: Bloque Anulada con foco y aviso de cuenta restaurada si corresponde
        O->>API: Releer operación y cuentas afectadas
    end
```

### 15.3 Arqueo

```mermaid
sequenceDiagram
    actor A as Administrador
    participant D as C-36 Arqueo
    participant API as API caja
    A->>D: Ingresa contado
    D->>API: POST cash-count-preview
    API-->>D: esperado diferencia fecha y revisión
    A->>D: Confirmar arqueo
    D->>API: POST cash-counts con fecha y revisión
    alt cambió la actividad o el día
        API-->>D: 409
        Note over D: Vuelve al paso 1 con el contado
    else confirmado
        API-->>D: Recibo
        Note over D: Cierra y foco en Hacer arqueo
    end
```

### 15.4 Máquina de estados visible del envío

Se reutiliza 004 §15.6 sin cambios (Editable → Enviando → Confirmado/Inválido/Conflicto/Incierto), con un estado adicional en los formularios de dinero:

```mermaid
stateDiagram-v2
    [*] --> Editable
    Editable --> Enviando: guardar
    Enviando --> Editable: 422 o 409
    Enviando --> Incierto: red o 503
    Incierto --> Enviando: mismo request y cuerpo
    Enviando --> Registrado: 201
    Registrado --> SubiendoComprobante: hay archivo
    SubiendoComprobante --> ComprobanteListo: 201
    SubiendoComprobante --> ComprobantePendiente: error o incierto
    ComprobantePendiente --> SubiendoComprobante: reintentar mismo envío
    Registrado --> [*]: otro gasto o salir
    ComprobanteListo --> [*]
    ComprobantePendiente --> [*]: seguir sin comprobante
```

## 16. Contratos de componentes y hooks

Contenedores traen datos y resuelven permisos, terminología y errores; los de presentación solo reciben props. Firmas conceptuales: entregan la forma, no el cuerpo.

### 16.1 Inventario

| ID | Componente | Frontera |
|---|---|---|
| C-30 | `MoneyAccountSelect` (components/) | `<select>` nativo, presentación compartida con 007; el contenedor posee la query de opciones (`limit=100`) |
| C-31 | `CashMovementList` | Presentación; filas, Ver más y filtros controlados |
| C-32 | `AllocationEditor` (components/) | Presentación compartida con 007, controlada por RHF (`useFieldArray`) de la página |
| C-33 | `OperationAttachmentSlot` (components/) | Presentación compartida con 007; la página lee la lista única y sube, abre y retira con `useOperationAttachmentUpload` y `useAttachmentContent` |
| C-34 | `OperationVoidDialog` (components/) | FormDialog con motivo, compartido con 007; contenedor S-37 (y S-51 de 007); comando en `api/operations.ts` |
| C-35 | `OpeningDialog` | FormDialog; contenedor S-32 |
| C-36 / C-37 | `CashCountDialog` / `CashCountList` | FormDialog en dos pasos; lista por props |
| C-38 | `AccountArchiveActions` | ConfirmDialog/BlockedActionDialog |
| C-39 | `CustomerPicker` existente | Reúso para {proyectos}: `name` = «P-0012 · Nombre», `contactHint` = moneda; el contenedor busca en `GET /projects`. Sin componente nuevo |
| C-40 | `CustomerPicker` existente | Reúso con textos de tercero; el contenedor busca sin filtro de rol |
| C-41 | `MoneyField` / `SignedMoneyField` | Presentación sobre `parseMoneyInput`; la variante firmada agrega la casilla |

### 16.2 Props principales

```ts
/** C-30. <select> nativo. Sin saldo por diseño: no recibe ni muestra balance (FR-014). */
export interface MoneyAccountSelectProps {
  label: string
  value: string | null
  options: ReadState<readonly { id: string; name: string; typeLabel: string; currency: Currency }[]> // typeLabel desde RegularAccountType
  pages: PageActions // "Ver más cuentas" solo si has_more (limit=100)
  excludeIds?: readonly string[] // S-36: la de origen no se ofrece como destino; 007: las ya elegidas en otros medios
  disabled: boolean
  error: string | null
  onChange: (id: string) => void
}

/** C-31. Las filas llegan ya formateadas; la lista no calcula saldos. */
export interface CashMovementRow {
  id: string
  operationHref: string
  dateText: string
  classificationText: string
  categoryText: string | null
  direction: 'in' | 'out'
  amountText: string // magnitud con moneda
  runningBalanceText: string // firmado con palabra si es negativo
  descriptionText: string | null
  referencesText: string | null // "Ana Gómez · P-0012 Ventanas, P-0015 Puertas (archivado)" desde party y allocations[].project
  voided: { reasonText: string; byText: string } | null
}

/** C-32. Controlado; la vista previa la calcula un helper puro, no el componente. */
export interface AllocationEditorProps {
  mode: 'amount' | 'percentage'
  rows: readonly { key: string; projectLabel: string; projectCurrency: Currency; value: string; error: string | null; previewText: string | null }[]
  expenseCurrency: Currency
  summaryText: string
  warningText: string | null
  canAdd: boolean
  onModeChange: (mode: 'amount' | 'percentage') => void
  onAdd: (trigger: HTMLElement) => void
  onRemove: (key: string, trigger: HTMLElement) => void
  onValueChange: (key: string, value: string) => void
}

/** C-33. Un slot vigente; reemplazar = retirar + agregar. */
export interface OperationAttachmentSlotProps {
  list: ReadState<{ current: AttachmentRowView | null; removed: readonly AttachmentRowView[] }> // una sola lista: vigente = removed_at null
  removedExpanded: boolean // "Ver retirados" despliega filas ya leídas
  pages: PageActions
  upload: UploadView // selección, subiendo, incierto, pendiente
  voidedOperation: boolean
  onPick: (file: File | null) => void
  onUpload: () => void
  onRetrySame: () => void
  onOpen: (id: string) => void
  onRemove: (id: string, trigger: HTMLElement) => void
  onToggleRemoved: () => void
}

/** C-34. El contenedor arma la descripción con kind y cash_effects (o los efectos de 007). */
export interface OperationVoidDialogProps {
  open: boolean
  title: string // "¿Anular esta operación?"
  effectsText: readonly string[] // una línea por efecto, ya con nombres
  reason: string
  reasonError: string | null // solo el 422 del motivo
  pending: boolean
  outcome: 'idle' | 'uncertain' | 'conflict' | 'error'
  // uncertain: queda abierto con "No pudimos confirmar si se guardó" y la acción Reintentar el mismo envío (§11.4)
  // error: 403, 404, 500 u otro fallo que no es del motivo ni de nombre ocupado
  errorText: string | null // mensaje general (messageForError): "No tenés permiso para hacer esto." / "No pudimos anular la operación."
  conflict: { text: string; archivedAccounts: readonly { name: string; editHref: string }[] } | null
  onReasonChange: (value: string) => void
  onSubmit: () => void // primer envío
  onRetrySame: () => void // solo en uncertain: mismo request_id y cuerpo
  onOpenChange: (open: boolean) => void
  returnFocusRef: React.RefObject<HTMLElement | null>
}

// api/operations.ts. onVoided es la opción que usa 007 para releer sus libros.
export function useVoidOperation(options?: { onVoided?: (receipt: CommandReceipt) => void }): VoidCommand

/** C-36. El contenedor posee la vista previa y el comando. */
export interface CashCountDialogProps {
  open: boolean
  step: 'count' | 'review'
  preview: { expectedText: string; countedText: string; differenceText: string; kind: 'surplus' | 'shortage' | 'none'; dateText: string } | null
  pending: 'preview' | 'confirm' | null
  error: string | null
  onOpenChange: (open: boolean) => void
  onPreview: (counted: SignedCents) => void
  onConfirm: () => void
  onChangeCount: () => void
  returnFocusRef: React.RefObject<HTMLElement | null>
}
```

### 16.3 Funciones puras

```ts
/** DD-F6. Firmado, exacto, sin float; signo y palabra para lectores de pantalla. */
export function formatSignedMoney(amountCents: number, currency: Currency): { text: string; negative: boolean; accessibleText: string }
/** C-41. "Saldo negativo" + magnitud → centavos firmados; reusa parseMoneyInput. */
export function composeSignedCents(magnitude: ParsedMoney, negative: boolean): SignedCents | ParseProblem
/** C-32. Estimación por fila con mitad hacia arriba (BigInt). No es autoridad. */
export function previewPercentAllocations(expenseCents: number, basisPoints: readonly number[]): { rows: number[]; total: number; exceeds: boolean; zeroRows: number[] }
/** S-36. Tasa implícita para mostrar; nunca se envía (DD-F7). */
export function impliedRateText(a: Money, b: Money): string | null
/** BR-F8. Hoy y mañana en la zona de la empresa, como YYYY-MM-DD. */
export function companyToday(timeZone: string, now?: Date): { today: string; tomorrow: string }
```

### 16.4 Hooks de datos (features/cash/api.ts)

`useCashPanel(filters)`, `useMoneyAccount(id)`, `useCashMovements(id, filters)`, `useCashCounts(id)`, `useMoneyAccountOptions(currency?)` (api/ compartido) y comandos `useCreateAccount`, `useUpdateAccount`, `useArchiveAccount`, `useRestoreAccount`, `useCreateOpening`, `useCreateExpense`, `useCreateIncome`, `useCreateTransfer`, `useCashCountPreview`, `useCreateCashCount`. Compartidos con 007, fuera de `features/cash`: `useOperation(operationId)` (lectura, una sola declaración) y `useVoidOperation({ onVoided? })` en `api/operations.ts`, `useOperationAttachments(operationId)` en `api/operationAttachments.ts` y `useOperationAttachmentUpload` en `lib/` (intento congelado, incierto y reintento, como 004; su máquina va después del 201 y sin revisión). Cada comando recibe el cuerpo **con** su `request_id` ya congelado por el contenedor (INV-F4) y aplica la invalidación de §11.3 al confirmar.

## 17. Formularios y validación

La validación del cliente es UX; **la del servidor es la autoridad**. RHF + Zod; validar al enviar y revalidar cambios tras el primer intento. Fechas como texto de calendario.

| Campo | Regla del cliente | Autoridad adicional del servidor |
|---|---|---|
| Nombre de cuenta | 1–120 code points, `trimSpace` | Único entre activas (normalizado) |
| Tipo / moneda | Radios; tipos regulares; ARS/USD | Sin historia para cambiarlos |
| Saldo inicial / contado | Magnitud con `parseMoneyInput` + casilla negativo; `|valor| ≤ MAX_SAFE` | Rango de prefijos y totales (M-3) |
| Importe de gasto/ingreso/transferencia | > 0, ≤ MAX_SAFE | Rango de saldos y totales |
| Fecha de negocio | YYYY-MM-DD, ≤ mañana de la empresa (`companyToday`) | Piso de apertura vigente o de alta (422) |
| Categoría | Id de la lista confirmada (no `isListUnconfirmed`) | Activa, del sentido, no reservada |
| Descripción (gasto/ingreso) | 1–2.000 code points, requerida | Texto válido |
| Descripción (transferencia/apertura) | 0–2.000; vacío → null | Igual |
| Tercero | Id elegido en C-40, opcional | Activo |
| Imputaciones | §14.6 | Redondeo, suma, archivo, duplicados |
| Motivo de anulación | 1–2.000, requerido | — |
| Comprobante | 1..15.728.640 bytes; aviso de tipo declarado | Firma, dimensiones, 40 M píxeles |

## 18. Accesibilidad (WCAG 2.2 AA)

Rigen §18 de 001 a 004 (incluidas 003/INV-F9 y 004/DD-F23). Puntos propios de 006:

| Tema | Comportamiento | Criterio |
|---|---|---|
| Barra de 5 destinos | Mismo patrón que 4; labels completos, ≥ 44 px de ancho por destino a 320 px; ninguna etiqueta predeterminada cortada dentro de una palabra (letra menor por debajo de 360 px); altura real reservada | 1.4.10, 2.4.11, 2.5.8 |
| Importes firmados | Texto con signo y la palabra “negativo”; color solo de refuerzo; nombre accesible del saldo con la cuenta | 1.4.1, 1.3.1 |
| Entra / Sale | Palabra visible, no solo icono o color | 1.4.1 |
| Anuladas | Tachado + “Anulada” en texto; el tachado no es la única señal | 1.4.1 |
| Tabla del panel (escritorio) | `table` con `th scope`; en celular lista; misma información | 1.3.1 |
| Totales | `dl` con “Total en ARS”; sin total combinado | 1.3.1 |
| Imputación | `fieldset`/`legend` para el modo; cada fila con nombre que incluye el {proyecto}; Quitar devuelve foco a la fila siguiente, anterior o “Agregar”; resumen en `aria-live="polite"` solo al salir del campo | 2.4.3, 4.1.3 |
| Tasa implícita | Texto visible con “≈”, no anunciado en cada tecla | 4.1.3 |
| Resultado en el lugar | El h2 “Gasto registrado” recibe foco; el estado del comprobante se anuncia una vez por cambio | 2.4.3, 4.1.3 |
| Diálogo de arqueo | El paso 2 cambia título y botón de envío y mueve el foco a su encabezado (`tabIndex=-1`); “Cambiar contado” vuelve al campo | 2.4.3 |
| Archivo | Selector nativo, sin arrastre obligatorio; progreso indeterminado con texto | 2.1.1, 2.5.7 |

Revisión manual pendiente como 004: VoiceOver iOS, TalkBack, 320 px, zoom, cámara y descarga de PDF.

## 19. Sistema visual y responsive

Sin identidad nueva: tokens existentes de `globals.css` (004 §19). Saldo negativo usa `warning`/`warning-muted` con texto, no `destructive` (no es un error del usuario). Anulada usa `muted-foreground` con tachado. Cifras con `tabular-nums` (001 §19). Sin colores literales.

| Ancho | Layout |
|---|---|
| 320–639 px | Una columna; acciones de dinero en fila que envuelve; panel como tarjetas; filtros desplegables; imputación una fila por tarjeta |
| 640–1023 px | Formularios de una columna; importe y moneda pueden compartir fila |
| ≥ 1024 px | Sidebar existente; panel como tabla en el ancho normal (sin variante ancha: 4 columnas caben en 48 rem) |

## 20. Estructura prevista de carpetas

```text
web/src/
  api/
    generated/006.ts             derivado; nunca editado a mano
    types.ts                     alias MoneyAccount, CashMovement, Operation, CommandReceipt…
    queryKeys.ts                 familias cash y money-account-options
    categories.ts                lectura extraída de configuration/categories, misma clave
    moneyAccountOptions.ts       C-30, compartido con 007
    operationAttachments.ts      lista, subida, retiro y contenido de comprobantes de operación (006 y 007)
    operations.ts                lectura de operación y comando de anular (006 y 007)
    attachmentBlob.ts            helper de blob y Content-Disposition extraído de projectAttachments (DD-F10)
    errorMessages.ts             contextos cash*
  lib/
    money.ts                     + formatSignedMoney, composeSignedCents (DD-F6)
    companyDate.ts               companyToday
    attachmentFile.ts            reglas de archivo movidas de features/projects, con tipo propio (DD-F10)
    useAttachmentContent.ts      generalizado con read y onGone inyectados (DD-F10)
    useOperationAttachmentUpload.ts  subida de comprobante después del 201 (006 y 007)
    allocations.ts               previewPercentAllocations (pura)
    impliedRate.ts               impliedRateText (pura)
  components/
    MoneyAccountSelect.tsx       C-30
    MoneyField.tsx               C-41
    AllocationEditor.tsx         C-32
    OperationAttachmentSlot.tsx  C-33
    OperationVoidDialog.tsx      C-34
  features/cash/
    CashPanelPage.tsx            S-30
    AccountNewPage.tsx           S-31
    AccountPage.tsx              S-32
    AccountEditPage.tsx          S-33
    ExpenseNewPage.tsx           S-34
    IncomeNewPage.tsx            S-35
    TransferNewPage.tsx          S-36
    OperationPage.tsx            S-37
    api.ts                       queries y comandos de §16.4
    labels.ts                    clasificaciones, tipos, textos con marcadores
    components/                  C-31, C-35 a C-38
web/e2e/
  cash-operation.spec.ts         alta, gasto, transferencia, anulación reales
  cash-attachments.spec.ts       comprobante real y pendiente
  cash-privacy.spec.ts           Operador sin caja; canarios
  cash-accessibility.spec.ts
```

## 21. Performance

Un chunk por pantalla; Caja no entra en el chunk del shell ni de la entrada. Los formularios de dinero precargan su chunk desde S-30 después de pintar (como 003). No se cargan comprobantes ni miniaturas al abrir una operación: solo metadatos. El historial no se virtualiza: 20 por página. Riesgo real: la ficha con historial de 100 filas cargadas y filas con descripciones largas; se mide con la metodología de 004 F604 antes de optimizar.

## 22. Decisiones locales (DD-F)

| ID | Decisión y fundamento | Alternativa descartada / costo |
|---|---|---|
| DD-F1 | Rutas de la SPA bajo `/cash`, para que el destino Caja quede activo en todas las pantallas de la sección | Copiar los paths de la API (`/money-accounts`, `/cash-expenses`): el destino no se marca en gastos ni operaciones. Costo: los paths no coinciden con la API |
| DD-F2 | En formularios de 006 la cuenta se elige con C-30 (`/money-account-options`, sin saldo; `<select>` nativo con `limit=100`), el mismo componente que usará 007. Por eso gasto, ingreso y transferencia exigen también `customer_receipts.create` | Panel con saldo como selector: trae tipos especiales y saldo a un formulario que no lo necesita, y serían dos selectores. Costo: no se ve el saldo al elegir; la advertencia de negativo llega después de guardar (P-2 A ya lo acepta) |
| DD-F3 | Gasto, ingreso y transferencia muestran el resultado en el lugar en vez de navegar, para resolver el comprobante sin salir | Navegar a S-37 y subir ahí: pierde el `File` y el `request_id` en memoria si la persona vuelve atrás. Costo: un estado más en la pantalla |
| DD-F4 | Anular solo desde S-37, viendo todos los efectos de la operación | Botón en cada fila del historial: anularía una “pata” a la vista y oculta la otra cuenta de una transferencia. Costo: un toque más |
| DD-F5 | El historial y S-37 muestran tercero y {proyectos} con las referencias de 0.2.0 (`party` nullable, `allocations[].project` con `archived`), sin pedidos por id | Un pedido por fila o por id para resolver nombres (contra NFR-F6 y 004 NFR-F6); mostrar UUID. Costo: ninguno con 0.2.0 |
| DD-F6 | Un único helper firmado (`formatSignedMoney`) en `lib/money.ts`, con el formato de `formatMoney` («ARS 12.000,00»); `formatSignedProjectMoney` de 004 (004/ui.md §16, sin implementar) se apoyará en él en 004 F7; `formatMoney` sigue no negativo | Relajar `formatMoney` para aceptar negativos: cambia un contrato que 002–004 asumen. Costo: dos funciones |
| DD-F7 | Tasa implícita calculada con BigInt a dos decimales, solo como texto con “≈” | Float de JavaScript: contradice ADR-023 aun siendo visual; no mostrarla: contradice Historia 3.2. Costo: helper propio |
| DD-F8 | Saldo inicial y contado con magnitud + casilla “Saldo negativo (descubierto)” | Admitir “−” en el input: un signo pequeño se pierde en el celular y `parseMoneyInput` no lo acepta. Costo: un control más |
| DD-F9 | Ficha con secciones Movimientos / Arqueos / Datos, como la ficha de 004 | Todo en una página larga: carga arqueos sin pedirlos. Costo: un toque para ver arqueos |
| DD-F10 | Alcance acotado: (a) mover solo `attachmentFile.ts` a `lib/`, con tipo propio `'image/jpeg' \| 'image/png' \| 'application/pdf'` (004 usa `content_type` y 006 `media_type`); (b) `api/operationAttachments.ts`, con el helper de blob y `Content-Disposition` extraído en `api/`; (c) `lib/useOperationAttachmentUpload.ts`, compartido con 007 (que sube comprobantes de compra por el mismo componente), con el mismo patrón (intento congelado, incierto, reintento) pero otra máquina: va después del 201 y sin revisión; (d) `useAttachmentContent` generalizado con `read` y `onGone` inyectados. (a) y (d) tocan 004: tarea propia con regresión de C-24 | Extraer también la subida de 004: su máquina es otra. Duplicar todo en `features/cash`: divergen. Importar de otra feature: viola ESLint. Costo: una tarea de regresión de 004 |
| DD-F11 | Archivar con saldo conocido distinto de cero muestra `BlockedActionDialog` en vez de enviar | Enviar siempre y esperar 409: el dato es fresco y la explicación es concreta. Si el saldo cambió, el 409 lo cubre |
| DD-F12 | El panel es tabla en escritorio y tarjetas en celular, con la misma información y orden | Solo tarjetas: cuesta comparar saldos en escritorio. Costo: dos presentaciones del mismo componente |

## 23. Plan de pruebas de frontend (borrador de tasks.md §Frontend)

Cada fase entrega su pantalla navegable por teclado y con carga, vacío y error. Tests por comportamiento visible, consultando por rol y texto; red interceptada con MSW en el borde HTTP (no se sustituye el hook de datos). E2E reales contra el binario con PostgreSQL y MinIO para dinero y archivos. **Checkpoint de cada fase**: `npm run check` en `web/`, `make check`, el E2E de la fase y `code-reviewer`.

| Fase | Depende de | Objetivo | Casos Red principales |
|---|---|---|---|
| F1 | B1 | Destino Caja, S-30, S-31, S-32 (Datos + Movimientos), S-37 de apertura y C-34; C-30; helper firmado | Admin ve 5 destinos y Operador 4; Operador por URL → Sin permiso y **ningún** pedido con saldo; totales por moneda sin combinado; saldo negativo con palabra; alta con saldo inicial negativo y cero; acumulado con filtro que oculta filas (texto de BR-F11); anular apertura con motivo, no-op con motivo ajeno; incierto con mismo `request_id`; S-37 con `cash_effects` vacío (“Esta operación no movió dinero.”, Volver a `/cash`); owner `project` o `quote` sin Anular ni C-33; los formularios piden `/money-account-options` y nunca `/money-accounts`, y C-30 no recibe saldo; barra a 320 px sin etiquetas cortadas dentro de una palabra; S-37 con `owner = ledger` enlaza a S-51 solo con `party_finances.manage` (party_id leído de `GET /ledger-operations/{id}`), y con `project` o `quote` no hay enlace a S-51 |
| F2 | B2 | S-34, S-35, C-32, C-39, C-40; anular directos | Gasto en < 20 s de tareas en E2E de celular (medición aparte); categorías de sistema no ofrecidas; imputación 51+51 sobre 101 avisa y el servidor rechaza; por importes 51+50 pasa; `allocations.N` en su fila; {proyecto} USD con gasto ARS muestra la ayuda; terminología Obra/Comitente; el filtro de categoría de C-31 incluye archivadas y de sistema, y los formularios no; gasto con permisos incompletos (falta `customer_receipts.create`) no se ofrece; una página del historial con `party` y `allocations[].project` archivados muestra “archivado” sin ningún GET por fila ni por id |
| F3 | B3 | S-36, S-33, C-35, C-38 | Misma moneda envía igual; distintas no autocompletan; tasa “≈” con BigInt y no enviada (inspección del body); misma cuenta no ofrecida en Hacia; archivar con saldo → BlockedActionDialog; restaurar con nombre ocupado; tipo/moneda con 409; anular transferencia anula dos patas y avisa `account_restored`; renombrar una archivada y restaurar; 409 de anular con cuenta por restaurar y nombre ocupado, con enlaces a Editar; incierto en C-34, C-35, C-36 y C-38 con el diálogo abierto y el mismo `request_id`; con `current_opening` en cero vigente C-35 no se ofrece y el enlace lleva a la operación, y tras anularla C-35 vuelve; C-34 con 403 y 500 muestra el mensaje general (estado error) y `reasonError` solo con el 422 del motivo |
| F4 | B5 | C-33 en resultado y en S-37 | Gasto confirmado + subida fallida → “Comprobante pendiente”, sin segundo POST de gasto; reintento con mismo id; abrir/descargar `no-store`; retirar y ver retirados (los retirados salen de la misma lista, sin segundo pedido); operación anulada admite comprobante; salir con pendiente pide confirmación |
| F5 | B6 | C-36, C-37 | Diferencia cero sin movimiento; sobrante/faltante con texto; 409 por actividad o día vuelve al paso 1 con contado; movimiento de mañana excluido (fixture); solo cuentas regulares activas |
| R-004 | Antes de F4 | Regresión de 004 por DD-F10 (a) y (d). **Tarea compartida con 005**, que también toca archivos y helpers de 004 | `attachmentFile.test.ts`, `ProjectAttachments.test.tsx` y `attachmentCommands.test.tsx` sin cambiar aserciones; E2E de archivos de proyecto; checkpoint `npm run check` y `npm run e2e` |
| F6 | F1–F5 | Verificación | axe por pantalla y diálogo, 320 px con 5 destinos y plural largo, zoom, canarios de privacidad, mediciones como 004 F604, VoiceOver/TalkBack manual |

## 24. Decisiones del usuario (P-F) — pendientes

Revisión de la sesión de la Mac (28/12): de acuerdo con P-F1 (el Operador sigue con 4 destinos y 007 no necesita un sexto), con P-F2 (con los ajustes de §14.5) y con anular solo desde el detalle (DD-F4); extraer archivos a `lib/` solo en parte (DD-F10 acotada). La decisión final de cada P-F sigue siendo del usuario; **P-F3 y P-F4 quedan pendientes** y mientras tanto rigen sus defaults (A).

| ID | Pregunta | Opción propuesta (default) | Alternativas / costo |
|---|---|---|---|
| **P-F1** | ¿Cómo se llama y dónde va la sección? | **A**: Quinto destino **“Caja”** en la barra, solo para quien tiene `money_accounts.manage` | B: “Dinero”; C: sin destino propio, entrada desde Inicio. A entra en los 5 destinos previstos por 001/DD-F15; deja sin lugar un sexto destino para 007 (H-F9) |
| **P-F2** | Al terminar un gasto, ¿qué pasa? | **A**: Resultado en el lugar con “Registrar otro gasto”, “Ver operación” y “Volver a Caja” (DD-F3) | B: ir siempre a la operación; C: volver al panel con un toast. B y C hacen más difícil resolver un comprobante fallido |
| **P-F3** | ¿Dónde se carga el comprobante del gasto? | **A**: En el mismo formulario, antes de guardar, y se sube solo después del 201; si no se eligió, se puede agregar desde el resultado | B: solo después, desde el resultado o la operación. A ahorra un paso para SC-001 |
| **P-F4** | ¿Se muestra el saldo al elegir la cuenta de un gasto? | **A**: No (C-30 sin saldo, DD-F2); la advertencia de negativo llega con el recibo | B: mostrarlo con una lectura extra de la cuenta elegida. Más datos a la vista, un pedido más por selección |

## 25. Huecos y preguntas (para backend)

No se inventa nada para cubrirlos. Ninguno vuelve imposible la UI, por eso no se frenó el diseño; los marcados “bloquea” impiden una parte concreta.

| ID | Evidencia y pregunta | Supuesto operativo del diseño | ¿Qué bloquea? |
|---|---|---|---|
| H-F1 | Un solo `409 invalid_state` cubre revisión, archivo, apertura existente, nombre ocupado, dependencia ausente y fase no entregada. ¿Se mantiene sin razón estructurada? | Textos neutros por operación (§13.1) y relectura explícita, como 004 H-F1 | No bloquea; impide mensajes exactos por causa |
| H-F2 | **Aprobado por Federico para 0.2.0 (29/12): nombres de tercero y {proyecto} con `archived`; lo escribe backend-architect en otro PR.** `CashMovement` y `Allocation` traen `party_id` y `project_id` **sin nombre**; la fila del historial tampoco trae la cuenta del otro lado de una transferencia (S-37 sí: `cash_effects[].account` trae las dos patas con nombre). No hay lectura por lote de {proyectos} ni terceros por ids. 0.2.0 trae `party: {id, name, archived} | null` en movimiento y `allocations[].project: {id, number, name, archived}` en imputación, como referencias históricas (igual que `account` y `category`). La contraparte de una transferencia en la fila queda fuera (opcional): se ve en S-37 | DD-F5: la fila y S-37 usan esas referencias, sin lecturas por id | **Resuelto** |
| H-F3 | `MoneyAccount` no indica si tipo y moneda siguen editables (historia, aun anulada). `activity_revision` no sirve para deducirlo: cambia también por actividad que no es historia | Se ofrecen con ayuda; decide el servidor (409) | No bloquea |
| H-F4 | **Aprobado por Federico para 0.2.0 (29/12): `current_opening`; lo escribe backend-architect en otro PR.** No hay dato de “apertura explícita vigente” ni de la fecha mínima efectiva. Una apertura en cero crea una operación sin movimiento que no aparece en ninguna lista; como solo puede haber una vigente, C-35 daría 409 para siempre. **Opción aprobada (0.2.0)**: `MoneyAccount.current_opening: {operation_id, effective_on, balance} \| null`; la ficha muestra la apertura vigente con enlace a su operación (para anularla) y su fecha como fecha mínima. Alternativas: prohibir la apertura en cero (rompe M-5); enlazar la operación solo en el resultado del alta (se pierde al salir) | C-35 solo con `current_opening = null`; con apertura vigente, enlace a su operación (§14.10) | **Resuelto** |
| H-F5 | No hay indicador de comprobante en `CashMovement` ni en `Operation`; saber si una operación lo tiene exige leer sus adjuntos | El historial no muestra “con/sin comprobante”; S-37 lo lee | No bloquea; impide buscar “gastos sin comprobante” |
| H-F6 | **Respondida**: cada página trae los totales del conjunto completo filtrado | Se muestran los de la página recibida más recientemente, sin rótulo (§11.2) | — |
| H-F7 | **Aprobado por Federico para 0.2.0 (29/12)**: declarar `409 name_taken` en alta, renombre y restauración de cuenta. No amplía el enum: `name_taken` ya existe en `ErrorCode` de 001 desde 0.6.0. La anulación sigue con `invalid_state` (la causa del nombre ocupado se explica con los enlaces a Editar) | §13.1 ya separa los dos textos | No bloquea; sin el cambio, el nombre ocupado cae en el texto de `invalid_state` |
| H-F8 | **Respondida**: una cuenta archivada se puede renombrar | S-33 admite archivadas y es el enlace de salida del 409 de restaurar y de anular | — |
| H-F9 | **Respondida**: 007 no agrega un sexto destino (su UI vive en las fichas de tercero y {proyecto}) | — | — |

**Contradicciones entre specs**: no se encontró ninguna que vuelva imposible la UI de 006. H-F2 y H-F4 quedan resueltos con 0.2.0.

## 26. Riesgos

| Riesgo | Mitigación |
|---|---|
| Confundir saldo actual (con mañana) y saldo a hoy del arqueo | Ayudas fijas en panel, ficha y arqueo; el arqueo muestra su fecha |
| Leer el acumulado como suma de lo filtrado | Texto permanente de BR-F11 sobre la lista |
| Anular una transferencia pensando que solo afecta una cuenta | Anular solo en S-37 con las dos patas a la vista |
| Comprobante fallido percibido como gasto perdido | Panel de resultado con “el gasto ya está registrado” y reintento |
| Quinto destino rompe 320 px | Prueba de barra con plural largo y altura real |
| Historial pobre por H-F2 | Resuelto con las referencias de 0.2.0; F2 se implementa sobre 0.2.0 |
| Apertura en cero sin salida | C-35 solo sin `current_opening`; con apertura vigente, enlace a su operación |

## 27. Matriz de mantenimiento

| Cuando cambie… | Actualizar en el mismo cambio… |
|---|---|
| Ruta o parámetro de SPA | §4, §5, §6, guards, foco y E2E |
| Campo/endpoint/error/permiso de 006 | Contrato por backend-architect, `generated/006.ts`, §12, §13, matriz de estados y tests |
| Referencias `party` / `allocations[].project` de 0.2.0 | C-31, S-37, DD-F5, NFR-F6 y tests de historial |
| Catálogo de clasificaciones (007, 010) | §3, `labels.ts`, C-31 y S-37 |
| Selector C-30 | Contrato compartido con 007 y sus consumidores |
| Helper firmado | Consumidores de 006 y 004 F7 |
| `lib/attachmentFile.ts` o `useAttachmentContent` | Regresión de 004 C-24 (tarea R-004) y C-33 |
| Texto de interfaz | §3, glosario y pruebas con terminología no predeterminada |
| P-F resuelta | §24, cuerpo afectado y tests esperados |
