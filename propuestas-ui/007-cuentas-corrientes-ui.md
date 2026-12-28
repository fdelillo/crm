# UI (frontend): Cuentas corrientes — PROPUESTA

**Spec**: [spec.md](../specs/007-cuentas-corrientes/spec.md) · **Fecha**: 2026-12-28 · **Autor**: frontend-architect (propuesta de Duet)
**Estado**: **Borrador para revisión.** No está aprobado ni pasado a `specs/007-cuentas-corrientes/ui.md`. Ninguna tarea se considera implementada por estar escrita aquí.
**Base del diseño**: `main` `68b8ede`, rama `propuesta/ui-005-006-007`.
**Contrato canónico**: [007](../specs/007-cuentas-corrientes/contracts/openapi.yaml), aprobado el 2026-12-19 con ADR-045 a ADR-047. Se consumen además 006 (opciones de cuenta sin saldo, anulación común y slot de comprobantes), 004 (proyecto, resumen financiero), 003 (terceros, roles, dato de referencia del empleado) y 002 (categorías).

La spec (P-1 B, P-2…P-9 A, I-1 A), el plan, el contrato y los ADR están aprobados. **Depende de lo que defina la propuesta de UI de 006** para caja: selector de cuenta sin saldo (006/C-30), editor de imputación (006/C-32), comprobante (006/C-33), diálogo de anulación (006/C-34), selectores (006/C-39, C-40), campos de importe (006/C-41), helper firmado y tasa implícita (006/DD-F6, DD-F7). Las preguntas al usuario están en §24 y los huecos en §25.

**Convención**: `DD-F`, `INV-F`, `BR-F`, `NFR-F`, `S-F`, `P-F` y `H-F` pertenecen a 007; citar `007/INV-F2`. Numeración de producto: 006 usó S-30 a S-37 y C-30 a C-41; 005, S-38 a S-40 y C-42 a C-53; **007 agrega S-41 a S-51 y C-54 a C-63**. Los textos usan los marcadores de 004 §3.1 para {Cliente}, {Proyecto} y {Presupuesto}; “proveedor”, “empleado” y “socio” son roles fijos de 003, sin marcador.

| Documento | Responsabilidad |
|---|---|
| Este `ui.md` | Rutas, pantallas, estados, componentes, errores, foco, decisiones, huecos y plan de pruebas |
| Propuesta de UI de [006](006-cuentas-dinero-ui.md) | Componentes de caja reutilizados y la pantalla de operación de caja (S-37), que enlaza aquí para operaciones de cuenta corriente |
| UI de [003](../specs/003-terceros/ui.md) y [004](../specs/004-proyectos/ui.md) | Ficha de tercero (S-22) y ficha de {proyecto} (S-26/C-26) donde se agregan saldos y el botón de cobro |

## 0. Contexto y validación del stack

**Brownfield**, mismo stack de la propuesta de 006 §0, **sin dependencias nuevas**. Una API del navegador nueva en el proyecto, con alternativa: compartir un PDF con `navigator.share` cuando el dispositivo lo admite (DD-F6, S-F2).

Lo que existe y se reutiliza, verificado en el repositorio:

| Evidencia | Uso en 007 |
|---|---|
| `features/parties/PartyPage.tsx` (S-22) | Roles visibles por permiso (`abilities.canSee`), dato de referencia del empleado y foco de roles. Se suma el bloque **Cuenta corriente** por rol (C-54) |
| `features/projects/ProjectPage.tsx`, sección Comercial (C-26, fase 7 dependiente) | Se suma **Registrar cobro** (004 §14.9 lo había dejado para el diseño de 007) |
| `api/parties.ts`, `api/projects.ts` | Lecturas compartidas de tercero y de {proyectos} de un {cliente} |
| `ReferencePay` (003, `api/types.ts`) | Ayuda “Usar dato de referencia” al cargar un cargo de empleado |
| `features/auth/session.ts` (`useCan`) | UX por permiso: `balances.view`, `customer_receipts.create`, `party_finances.manage`, `financial_operations.manage`, `movements.void` |
| Componentes de 006 (propuestos) | C-30, C-32, C-33, C-34, C-39, C-41; helper firmado; `impliedRateText`; `companyToday` |

**Validación prevista** al implementar: `npm run check`, `make check`, `npm run e2e`; entrada `007` en `web/redocly.yaml` y `generated/007.ts`.

## 1. Resumen ejecutivo

No hay destino nuevo en la barra: la cuenta corriente vive **en la ficha de cada tercero**, por rol, y el cobro se registra **desde la ficha {del cliente} o desde la {del proyecto}**. La ficha del tercero muestra, para cada rol que la persona puede ver, sus saldos por moneda con el lenguaje del negocio (“Te debe”, “Le debés”, “Saldado”) y las acciones de ese rol. Cada rol tiene su pantalla de cuenta corriente (S-41) con historial, saldo acumulado, filtros, estado de cuenta en PDF y saldo inicial.

El **Operador** solo ve lo de clientes: saldos, historial, cobros con su comprobante en PDF y el formulario de cobro, que elige la cuenta de destino **sin ver su saldo**. El **Administrador** además registra compras (también de contado), pagos a proveedores con aplicación automática o elegida, aplicación de saldo a favor, cargos y pagos a empleados (también pago directo), aportes y retiros de socios, y ve el detalle privado de cada operación, desde donde la anula entera y maneja su comprobante con los componentes de 006.

Toda acción con dinero acepta de 1 a 20 medios (cuentas) y, si la moneda de una cuenta difiere de la de la cuenta corriente, pide **cuánto cancela**, con el tipo de cambio implícito como ayuda no guardada. Saldos, pendientes y planes de aplicación salen siempre del servidor.

## 2. Constitution Check (frontend)

| Principio | Aplicación verificable |
|---|---|
| I. Simplicidad | Cobro, compra, pago y cargo en una pantalla cada uno; “Te debe/Le debés” en vez de debe/haber; atajos de contado y pago directo como una casilla, no otra pantalla |
| II. Configurable | {Cliente}/{Proyecto}/{Presupuesto} configurables; categorías por id y tipo; roles de 003 |
| III. Aislamiento | El Operador no pide ni recibe nada de proveedores, empleados, socios, caja o costos (INV-F1); el servidor autoriza cada recurso |
| IV. Dinero | Centavos enteros; ambos importes entre monedas; ninguna tasa enviada; nunca suma monedas ni roles; anular entero |
| V. SDD | Contrato aprobado intacto; huecos en §25 |
| VI. Tests primero | Red en el borde HTTP; E2E con caja y cuenta corriente reales para cobro, pago y anulación |
| VII. Mobile-first | SC-002 (cobro en menos de 20 s desde el celular) guía S-42; 320 px sin scroll horizontal |

## 3. Usuarios, contexto y lenguaje

| Perfil | Contexto | Consecuencia |
|---|---|---|
| Operador en la obra | Recibe una seña en efectivo o una transferencia | Desde la ficha {del proyecto}: Registrar cobro, importe, cuenta, guardar; comprobante en PDF para mandar |
| Administrador | Paga proveedores, liquida jornales, revisa saldos | Pago con plan de aplicación visible antes de confirmar; cargos con imputación; detalle de operación para corregir |
| {Cliente} (destinatario) | Recibe por WhatsApp el comprobante o el estado de cuenta | PDF autenticado descargado y compartido desde el dispositivo, sin enlace público |

| Concepto | Texto en pantalla | Regla |
|---|---|---|
| Saldo | “Te debe {importe}” · “Le debés {importe}” · “Saldado” | Se usa `label` del servidor; el importe se muestra en valor absoluto con su moneda; nunca solo color |
| A cuenta | A cuenta | Dinero sin asignar a {un proyecto} o compra |
| Saldo a favor | Saldo a favor de {el cliente} / Saldo a favor con el proveedor | Cuando el pago supera lo adeudado |
| Medio | Cuenta de destino (cobro) / Cuenta de origen (pago) | Solo cuentas de dinero; cheques con 010 |
| Importe que cancela | “Cancela {importe} {moneda del libro}” | `settlement_amount` cuando la moneda de la cuenta difiere |
| Tipo de cambio implícito | “Tipo de cambio implícito (no se guarda)” | Como 006/DD-F7 |
| Saldo inicial | Saldo inicial | Solo {clientes} y proveedores; es el **resto** no cargado como {proyectos} o compras |
| Compra de contado | “La pagué en el momento” | Casilla en el alta de compra |
| Pago directo | “Pagarlo ahora” | Casilla en el cargo a empleado |
| Adelanto | Adelanto | Pago a empleado mayor que lo adeudado |
| Aplicación | “Se aplica a” / “Queda a cuenta” | Plan del servidor; nunca editado después |
| Aplicar saldo a favor | Aplicar saldo a favor a compras | Acción sin caja |
| Clases de entrada del historial | Cobro, Compra, Pago, Cargo, Pago a empleado, Aporte, Retiro, Saldo inicial, Monto {del proyecto}, Cobrado antes del alta, Ajuste {del proyecto} | De `kind`, nunca de la descripción |
| Estado de cuenta | Estado de cuenta (PDF) | No fiscal; foto del momento |
| Comprobante de cobro | Comprobante de cobro (PDF) | No fiscal |

## 4. Inventario de pantallas

| ID | Superficie / ruta | Acceso y propósito | Fase F / backend |
|---|---|---|---|
| S-22 cambia (003) | `/parties/:partyId` | Bloque Cuenta corriente: saldos por rol visible y acciones | F1 / B1 |
| C-26 cambia (004) | `/projects/:projectId?section=commercial` | Botón **Registrar cobro** (con `customer_receipts.create`) | F4 / B4 + 004 F7 |
| S-41 | `/parties/:partyId/ledger/:role` | Cuenta corriente de un rol: saldos, socio con aportado/retirado, historial por moneda, estado de cuenta, saldo inicial, acciones | F1 (cliente) · F2 (proveedor) · F3 (empleado, socio) |
| S-42 | `/parties/:partyId/receipts/new` y `/projects/:projectId/receipts/new` | Registrar cobro (a cuenta o a {un proyecto}) | F1 (a cuenta) · F4 (con {proyecto}) |
| S-43 | `/parties/:partyId/receipts/:receiptId` | Cobro: detalle seguro, comprobante PDF, compartir | F1 · F5 (PDF) |
| S-44 | `/parties/:partyId/purchases/new` | Compra, con “La pagué en el momento” (compra de contado) | F2 / B2 |
| S-45 | `/parties/:partyId/supplier-payments/new` | Pago a proveedor con plan de aplicación | F2 / B2 |
| S-46 | `/parties/:partyId/credit-applications/new` | Aplicar saldo a favor a compras | F2 / B2 |
| S-47 | `/parties/:partyId/purchases/:purchaseId` | Compra: pendiente, costos, aplicaciones | F2 / B2 |
| S-48 | `/parties/:partyId/employee-charges/new` | Cargo a empleado, con “Pagarlo ahora” (pago directo) | F3 / B3 |
| S-49 | `/parties/:partyId/employee-payments/new` | Pago o adelanto a empleado | F3 / B3 |
| S-50 | `/parties/:partyId/partner-movements/new` | Aporte o retiro de socio | F3 / B3 |
| S-51 | `/parties/:partyId/operations/:operationId` | Detalle privado de operación (Admin): efectos, medios, imputaciones, aplicaciones, comprobante, anular | F1 · F5 (comprobante) |
| C-54 | En S-22 | Saldos por rol y moneda | F1 |
| C-55 | En S-41 | Historial con acumulado | F1 |
| C-56 | En S-42, S-44, S-45, S-48, S-49, S-50 | Medios: 1–20 cuentas con importe y cuánto cancela | F1 |
| C-57 | En S-41 | Diálogo Saldo inicial residual | F1 |
| C-58 | En S-45 y S-46 | Plan de aplicación: automático o elegido | F2 |
| C-59 | En S-41 | Diálogo Estado de cuenta (PDF) | F5 / B5 |
| C-60 | En S-41 | Totales de socio | F3 |
| C-61 | En S-43 y C-59 | Descargar y compartir PDF | F5 |
| C-62 | En S-42 | Confirmación de saldo a favor | F1 |
| C-63 | En S-48 | Ayuda del dato de referencia | F3 |

**Fuera de alcance**: lista global de deudores/acreedores (009); reimputar o devolver cobros; cheques (010); nómina, intereses, utilidades; enlace público de PDF; envío desde el servidor.

## 5. Mapa de navegación

```mermaid
flowchart TD
    AG[Agenda S-20]
    PTY[S-22 Ficha del tercero con C-54]
    LED[S-41 Cuenta corriente del rol]
    PRJ[S-26 Ficha del proyecto C-26 Comercial]
    REC[S-42 Registrar cobro]
    RCV[S-43 Cobro]
    PUR[S-44 Compra]
    PAY[S-45 Pago a proveedor]
    CRA[S-46 Aplicar saldo a favor]
    PUD[S-47 Compra detalle]
    EMC[S-48 Cargo a empleado]
    EMP[S-49 Pago a empleado]
    PRT[S-50 Aporte o retiro]
    OP[S-51 Operación]
    CASH[006 S-37 Operación de caja]
    AG --> PTY
    PTY -->|Ver cuenta corriente| LED
    PTY -->|Registrar cobro| REC
    PRJ -->|Registrar cobro| REC
    REC -->|201 replace| RCV
    LED -->|Fila de cobro| RCV
    LED -->|Fila Admin| OP
    LED --> PUR & PAY & CRA & EMC & EMP & PRT
    PUR & PAY & CRA & EMC & EMP & PRT -->|201 resultado en el lugar| OP
    LED -->|Compras del proveedor| PUD
    RCV -->|Admin| OP
    CASH -->|Efectos en cuenta corriente| OP
```

Sin destino nuevo: las rutas nuevas cuelgan de `/parties/` (destino Agenda activo) salvo el cobro iniciado en un {proyecto}, que usa `/projects/:projectId/receipts/new` (destino {Proyectos} activo); es la misma pantalla con el {proyecto} fijo (DD-F1). Las acciones de dinero muestran el resultado en el lugar, como 006/DD-F3, para resolver el comprobante. Desde 006 S-37, una operación con `complete_effects=false` enlaza a S-51.

## 6. Rutas, sesión y autorización

```text
RequireSession → AppShell
├── parties/:partyId                                  PartyPage (+C-54)         S-22 cambia
├── parties/:partyId/ledger/:role                     LedgerPage                S-41
├── parties/:partyId/receipts/new                     ReceiptNewPage            S-42
├── parties/:partyId/receipts/:receiptId              ReceiptPage               S-43
├── parties/:partyId/purchases/new                    PurchaseNewPage           S-44
├── parties/:partyId/purchases/:purchaseId            PurchasePage              S-47
├── parties/:partyId/supplier-payments/new            SupplierPaymentNewPage    S-45
├── parties/:partyId/credit-applications/new          CreditApplicationNewPage  S-46
├── parties/:partyId/employee-charges/new             EmployeeChargeNewPage     S-48
├── parties/:partyId/employee-payments/new            EmployeePaymentNewPage    S-49
├── parties/:partyId/partner-movements/new            PartnerMovementNewPage    S-50
├── parties/:partyId/operations/:operationId          LedgerOperationPage       S-51
└── projects/:projectId/receipts/new                  ReceiptNewPage            S-42 con proyecto
```

| Ubicación | Estado permitido | Normalización |
|---|---|---|
| `:role` | `customer|supplier|employee|partner` | Otro valor → “No encontramos esta página” |
| URL de S-41 | `currency=ARS|USD`, `from`, `to`, `status=all|active|voided`, `project_id` (solo `customer`), `tab=entries|purchases` (solo `supplier`) | Inválidos se descartan con replace |
| URL de S-42 | `project_id` opcional (con `/parties/`), `currency` opcional para a cuenta | Se verifica con 004 |
| URL de S-50 | `kind=contribution|withdrawal` | Default contribution |
| URL de S-44 | `paid=1` para abrir con “La pagué en el momento” marcada | — |
| Memoria | Formularios, `request_id` y cuerpo congelado, recibo, PDF en Blob | Solo la instancia |

**Permisos por pantalla** (UX; decide el servidor):

| Pantalla | Permiso | Operador |
|---|---|---|
| C-54 de cliente, S-41 `customer`, S-43 | `balances.view` | Sí |
| S-42 | `customer_receipts.create` | Sí |
| C-54 y S-41 de proveedor, empleado, socio; S-44 a S-51 | `party_finances.manage` (+ `financial_operations.manage` para registrar) | No: sin bloque ni pedidos; por URL, “Sin permiso” tras 403 |
| Saldo inicial | `party_finances.manage` + `financial_operations.manage` | No |
| Anular | `movements.void` | No |

401: salida central de 001 (formularios, `File` y Blob descartados).

## 7. Reglas de UI (BR-F)

| ID | Regla | Base |
|---|---|---|
| BR-F1 | Los saldos se muestran con el `label` del servidor y el importe en valor absoluto con moneda; nunca se suman monedas ni roles | P-1, FR-009 |
| BR-F2 | Un tercero con varios roles muestra un bloque por rol; nunca se compensan entre sí | US-4.5 |
| BR-F3 | El Operador solo ve el rol {cliente}; ningún pedido de otro rol, caja, costos o comprobantes | FR-008, SC-004 |
| BR-F4 | Cada medio es una cuenta de dinero activa (C-30 sin saldo); si su moneda difiere de la del libro, se pide cuánto cancela; la suma de lo cancelado es exactamente el total | P-2 A, FR-004 |
| BR-F5 | El tipo de cambio implícito de cada medio es ayuda visual con “≈”, no se envía | Constitución IV |
| BR-F6 | Un cobro a {un proyecto} usa la moneda {del proyecto}; a cuenta, la moneda elegida | ReceiptCreate |
| BR-F7 | Si el cobro supera lo que se debe (según saldos ya leídos), se pide confirmar el saldo a favor; el servidor vuelve a comprobarlo | P-2 A, US-1.11 |
| BR-F8 | A cuenta no cubre {proyectos} ni cuotas; se dice al elegirlo | P-2 A |
| BR-F9 | El plan de aplicación de un pago se muestra antes de confirmar (consulta del servidor) y puede cambiar al guardar | P-4 A, FR-014 |
| BR-F10 | Aplicación automática: primero el saldo inicial acreedor, después compras más antiguas; el texto lo explica | I-1 A, FR-006 |
| BR-F11 | La categoría del pago se sugiere y se resuelve al confirmar; elegir otra es opcional | P-4 A, FR-007 |
| BR-F12 | Saldo inicial solo para {clientes} y proveedores, distinto de cero, hasta hoy, con confirmación de que es el resto no cargado | P-1 B, BR-09 |
| BR-F13 | Empleados y socios empiezan en cero: no se ofrece saldo inicial | P-1 B |
| BR-F14 | Toda corrección es anular la operación entera desde S-51; no hay editar ni reimputar | P-6 A, FR-011 |
| BR-F15 | Anular explica sus efectos por tipo (pagos que quedan a favor, compras que vuelven a pendientes, sin reaplicar) | Historia 6, US-2.7, US-2.12 |
| BR-F16 | Entradas de fuentes {del proyecto} o {del presupuesto} no se anulan desde aquí: enlazan a su ficha | DD-12 de 006 |
| BR-F17 | PDF de estado de cuenta y comprobante de cobro: solo por acción explícita; se comparten desde el dispositivo | P-7 A |
| BR-F18 | El dato de referencia del empleado solo precarga; nunca genera un cargo | US-3.5 |
| BR-F19 | 409 con texto neutro; reintentos con el mismo `request_id` y cuerpo | Contrato |
| BR-F20 | Fechas: cargas hasta mañana; saldo inicial hasta hoy; aplicación de saldo usa hoy del servidor | P-9 A |

## 8. Requisitos no funcionales (NFR-F)

| ID | Objetivo | Verificación |
|---|---|---|
| NFR-F1 | WCAG 2.2 AA; cero axe serious/critical | Por pantalla y diálogo |
| NFR-F2 | Sin scroll horizontal desde 320 px con 20 medios y 100 aplicaciones | E2E |
| NFR-F3 | SC-002: cobro desde el celular en menos de 20 s | Prueba de tarea registrada aparte |
| NFR-F4 | LCP p75 ≤ 2,5 s en S-22 y S-41; INP ≤ 200 ms | Igual que 004 |
| NFR-F5 | Sesión de Operador: cero pedidos a rutas de proveedor, empleado, socio, caja con saldo, operaciones privadas o comprobantes | Test de red con canarios |
| NFR-F6 | Ningún importe, descripción, motivo o nombre en URL de SPA, storage, consola o métricas | Tests de privacidad |
| NFR-F7 | Chunk de cada formulario ≤ 40 KB gzip; S-22 no carga formularios de dinero | Build |
| NFR-F8 | Resolución de nombres de {proyectos} en el historial {del cliente}: ≤ 1 pedido por página de 20 {proyectos} {del cliente}, nunca uno por fila | Test de red (DD-F4) |

## 9. Disponibilidad por fase

Las rutas de fases no entregadas responden `409 invalid_state`; la UI no ofrece la acción antes de su fase frontend. Cobro con {proyecto} requiere 007 fase 4 y 004 fase 7 reales: antes, S-42 solo ofrece “A cuenta” y C-26 no muestra el botón. Cheques no se ofrecen (solo cuentas). El selector de cuenta es 006/C-30, disponible desde 006 fase 1.

## 10. Arquitectura e invariantes

### 10.1 Capas

```mermaid
graph TB
    PP[features parties PartyPage con C-54]
    PJ[features projects ProjectPage con Registrar cobro]
    LG[features ledger páginas S-41 a S-51]
    LV[features ledger components]
    CASHC[components de 006 C-30 C-32 C-33 C-34 C-39 C-41]
    RD[api ledgerSummary lectura compartida]
    DATA[features ledger api queries y comandos]
    CACHE[TanStack Query]
    API[Go API 003 004 006 007]
    PP --> RD --> CACHE
    PJ --> CACHE
    LG --> LV --> CASHC
    LG --> DATA --> CACHE --> API
```

S-22 y C-26 no importan `features/ledger`: leen el resumen con `api/ledgerSummary.ts` y presentan C-54 por props (como S-22 con `ProjectSummaryList`). Los formularios de dinero viven en `features/ledger/` y usan los componentes compartidos de 006.

### 10.2 Invariantes (INV-F)

| ID | Propiedad | Prueba |
|---|---|---|
| INV-F1 | Con sesión de Operador no se monta ningún componente ni query de rol distinto de {cliente}, caja con saldo, operaciones privadas, compras o comprobantes; la decisión usa `useCan` y el servidor la confirma | Test de red con sesión de Operador (NFR-F5) |
| INV-F2 | Ningún saldo, pendiente, aplicación o crédito disponible se calcula en el cliente; la única aritmética es la suma de importes cancelados para validar y la tasa implícita | Unitarias |
| INV-F3 | Nunca se suman importes de distinta moneda ni de distintos roles | Unitaria con fixture multimoneda y multirrol |
| INV-F4 | Cada comando congela `request_id` y cuerpo; reintento explícito idéntico | Unitarias de comandos |
| INV-F5 | Tras un comando confirmado se invalidan resumen y libros del tercero en ese rol, caja (`['cash']`, `money-account-options`) y, si hay {proyecto}, sus finanzas, cobros y cuotas de 004 | Integración |
| INV-F6 | Anular siempre por la ruta común de 006 con el `operation_id` de la operación, desde S-51 | Test de S-51 |
| INV-F7 | El comprobante de una operación de cuenta corriente usa el slot de 006 y nunca se envía con el dinero | Integración |
| INV-F8 | El plan de aplicación mostrado viene de la consulta del servidor; el comando envía la misma instrucción (`application`) que se consultó | Test de S-45/S-46 |
| INV-F9 | Foco: llegada por RootLayout; acciones que quitan su disparador lo entregan a un destino estable | Tests de foco |
| INV-F10 | Terminología configurable en todos los textos | Tests con Cotización/Obra/Comitente |

## 11. Modelo de estado

| Pieza | Categoría | Dónde vive |
|---|---|---|
| LedgerSummary por rol, EntryPage, CustomerReceipt, Purchase(s), PrivateOperation, ApplicationPage | Server state | QueryCache |
| PaymentSuggestion, CreditApplicationSuggestion | Server state de consulta | Query con clave por instrucción y montos, `gcTime` corto; nunca se envía como autoridad |
| FinanceSummary {del proyecto} (004) | Server state | Clave de 004; usado para el aviso de saldo a favor |
| PDF (estado de cuenta, comprobante) | Bytes | Blob por acción explícita; Object URL revocado |
| Filtros de S-41, rol, moneda, pestaña | URL state | §6 |
| Formularios, medios, imputaciones, selección explícita, confirmaciones | Client local | RHF en cada página |
| `request_id`, cuerpo congelado, recibo, estado del comprobante | Client local | Instancia del comando |

### 11.1 Claves e invalidación

| Familia | Clave |
|---|---|
| Resumen | `['ledger', partyId, role, {asOf}]` |
| Historial | `['ledger', partyId, role, 'entries', filters]` |
| Cobro | `['customer-receipts', receiptId]` |
| Compras | `['purchases', {supplierId, currency, pendingOnly}]`, `['purchases', id]`, `['purchases', id, 'applications']` |
| Operación | `['ledger-operations', id]`, `['ledger-operations', id, 'applications']` |
| Sugerencias | `['ledger-suggestion', kind, query]` |

| Comando confirmado | Invalidación |
|---|---|
| Cobro | `['ledger', customerId, 'customer']`, `['cash']`, opciones; si hay {proyecto}: `finance`, `receipts`, `payment-schedule` de 004 |
| Compra / compra de contado | Libro del proveedor, compras del proveedor, caja (si de contado); costos de {proyectos} imputados (004 fase 9) |
| Pago / aplicación de saldo | Libro del proveedor, compras, sugerencias; caja (pago) |
| Cargo / pago / pago directo | Libro del empleado; caja; costos imputados |
| Aporte / retiro | Libro del socio; caja |
| Saldo inicial | Libro del rol |
| Anular | Todo lo anterior según el tipo, más la operación |

## 12. Contrato de consumo del API

| Método y path | Entrada → respuesta | Consumidor / fase backend |
|---|---|---|
| GET /parties/{partyId}/ledgers/{role} | `as_of` → LedgerSummary (customer, privado o socio) | C-54, S-41 / B1 |
| GET /parties/{partyId}/ledgers/{role}/entries | `currency`, `from`, `to`, `status`, `project_id` (solo customer), limit/offset → EntryPage | C-55 / B1 |
| POST /parties/{partyId}/ledgers/{role}/openings | OpeningCreate (`confirm_residual`) → CommandReceipt | C-57 / B1 |
| POST /parties/{partyId}/ledgers/{role}/statement-query | StatementQuery → PDF | C-59 / B5 |
| POST /customer-receipts | ReceiptCreate → CustomerCommandReceipt | S-42 / B1 (a cuenta) · B4 ({proyecto}) |
| GET /customer-receipts/{receiptId} | → CustomerReceipt | S-43 / B1 |
| GET /customer-receipts/{receiptId}/document | → PDF | S-43 / B5 |
| POST /purchases · GET /purchases · GET /purchases/{id} · GET /purchases/{id}/payments | Compra; lista con `supplier_id`, `currency`, `pending_only` | S-44, S-47, C-58 / B2 |
| POST /cash-purchases | CashPurchaseCreate → CommandReceipt | S-44 / B2 |
| POST /supplier-payments · /supplier-payments/suggestion-query | Pago con `application` y `category_id` opcional; sugerencia | S-45, C-58 / B2 |
| POST /supplier-credit-applications · /suggestion-query | Aplicación de saldo; sugerencia con `available_credit` y `pending_total` | S-46, C-58 / B2 |
| POST /employee-charges · /employee-payments · /employee-direct-payments | Cargo, pago, pago directo | S-48, S-49 / B3 |
| POST /partner-contributions · /partner-withdrawals | Aporte, retiro | S-50 / B3 |
| GET /ledger-operations/{operationId} · /applications | → PrivateOperation · ApplicationPage | S-51 / B1 · B2 |

| De otras specs | Uso |
|---|---|
| 006 GET /money-account-options | C-56 (ambos roles, sin saldo) |
| 006 POST /operations/{operationId}/void | S-51 con C-34 (owner ledger: `movements.void` + `party_finances.manage`) |
| 006 /operations/{operationId}/attachments… | S-51 con C-33 |
| 004 GET /projects?customer_id, GET /projects/{id}, GET /projects/{id}/finance | Selector {del proyecto} del cobro, nombres del historial {del cliente}, aviso de saldo a favor |
| 003 GET /parties/{partyId} | Nombre, roles visibles, archivado, `ReferencePay` |
| 002 GET /categories | Categoría de compra, cargo y pago (egreso, activa, no de sistema; el pago admite además `supplier_payments`) |

Ejemplo de tipos del cobro:

```json
{
  "request_id": "UUID string",
  "customer_id": "UUID string",
  "project_id": "UUID string | null",
  "effective_on": "YYYY-MM-DD string",
  "amount": { "amount_cents": "integer (1..MAX_SAFE)", "currency": "moneda del libro" },
  "description": "string (1..2000)",
  "settlements": "[{ medium: 'money_account', account_id, cash_amount: Money, settlement_amount?: Money }] (1..20)",
  "confirm_credit": "boolean (solo si se confirmó el saldo a favor)"
}
```

**Frontera sensible**: el Operador recibe `CustomerLedgerSummary`, entradas de cliente, `CustomerReceipt` (medios como `MoneyAccountOption`, sin saldo) y `CustomerCommandReceipt` (solo `customer_credit`). Ningún DTO de proveedor, empleado o socio llega a su sesión (INV-F1). No se detectó un campo sensible que la UI deba ocultar por CSS.

## 13. Estrategia de errores

Contextos nuevos: `ledger`, `ledgerOpening`, `ledgerStatement`, `customerReceipt`, `purchase`, `cashPurchase`, `supplierPayment`, `creditApplication`, `employeeCharge`, `employeePayment`, `employeeDirect`, `partnerMovement`, `ledgerOperation`. Sin parsear `detail`.

| Situación | Texto propuesto / acción | Conservación y foco |
|---|---|---|
| Lectura falla | “No pudimos cargar esta información.” · Reintentar | Local al bloque; la ficha del tercero no se desmonta |
| 403 de rol (por URL) | “Sin permiso” tras releer `/me` | Sin revelar si existe |
| 422 por campo | `settlements.N.*` a su medio, `allocations.N.*` a su fila, `application.items.N.*` a su compra; resumen enlazado | Foco al resumen |
| 422 saldo inicial de empleado/socio | No se ofrece; si llega: “Los empleados y socios empiezan en cero.” | — |
| 409 cobro | “No pudimos registrar el cobro. Puede que supere lo que se debe y haga falta confirmar el saldo a favor, o que {el proyecto} todavía no tenga monto acordado o haya cambiado.” · Actualizar | Formulario intacto; si no estaba marcada, se muestra la confirmación de saldo a favor |
| 409 compra / cargo | “No pudimos registrar {la compra/el cargo}. Revisá que el proveedor, la categoría y {los proyectos} sigan activos.” | Intacto |
| 409 pago | “No pudimos registrar el pago. Puede que las compras elegidas ya no tengan ese pendiente. Volvé a ver cómo se aplica.” · Ver de nuevo | Selección intacta; la sugerencia se relee |
| 409 aplicación de saldo | “No pudimos aplicar el saldo a favor. Cambió el saldo o lo pendiente: volvé a calcular.” | Intacto |
| 409 saldo inicial | “No pudimos registrar el saldo inicial. Si ya hay uno vigente en esta moneda, anulalo primero desde su operación.” | Diálogo abierto |
| 409 anular | Texto de 006 §13.1 y, para operaciones con cheques o conciliación (cuando existan): “Puede que haya hechos posteriores que dependan de esta operación.” | Motivo intacto |
| 422 estado de cuenta | “El estado de cuenta tiene demasiados movimientos para un PDF. Acotá las fechas.” | Diálogo abierto con fechas |
| Red/503 tras comando | “No pudimos confirmar si se guardó.” · Reintentar el mismo envío / Revisar la cuenta corriente | Mismo `request_id` y cuerpo |

## 14. Pantallas y matriz de estados

### 14.1 C-54 Bloque Cuenta corriente en S-22

```text
Cuenta corriente
{Cliente}       Te debe ARS 1.200.000,00 · Saldado en USD
                [ Ver cuenta corriente ] [ Registrar cobro ]
Proveedor       Le debés USD 3.000,00 · Saldado en ARS          (Admin)
                [ Ver cuenta corriente ] [ Compra ] [ Pago ]
Empleado        Te debe ARS 50.000,00 (adelanto)               (Admin)
                [ Ver cuenta corriente ] [ Cargo ] [ Pago ]
Socio           Le debés ARS 2.000.000,00                       (Admin)
                [ Ver cuenta corriente ] [ Aporte ] [ Retiro ]
```

Un renglón por rol **visible y autorizado**: {cliente} con `balances.view`; proveedor, empleado y socio con `party_finances.manage`. Cada uno con sus dos monedas (el contrato siempre trae ambas); “Saldado” en una moneda se muestra corto. Un pedido por rol, en paralelo; un error en uno no oculta los otros. Tercero archivado o rol retirado: saldos consultables y acciones nuevas ocultas, con “{Archivado/Archivada:cliente}: se consulta la historia y se pueden anular operaciones.” Empleado con saldo positivo agrega “(adelanto)”.

| Estado | Qué se ve |
|---|---|
| Primera carga | Skeleton por rol “Cargando saldos” |
| Error de un rol | Mensaje y Reintentar en ese renglón |
| Success | Saldos con `label` del servidor |

### 14.2 S-41 Cuenta corriente de un rol (Historia 5, P-1 B)

```text
[ ← {Nombre del tercero} ]
Cuenta corriente · Proveedor
[ ARS | USD ]                                (moneda, enlaces con aria-current)
Le debés USD 3.000,00
Movimientos | Compras                        (Compras solo en proveedor)
[ Filtros: Desde · Hasta · Estado · {Proyecto} (solo {cliente}) ]
El saldo de cada fila es el de toda la cuenta hasta ese movimiento, aunque los filtros oculten otros.
[ 10/12/2026 · Compra · Perfiles de aluminio          ]
[ Le debés +2.000,00     Saldo: Le debés 3.000,00     ]
[ Ver operación                                        ]
[ Ver más ]
[ Estado de cuenta (PDF) ] [ Saldo inicial ]
```

- Cabecera: nombre del tercero, rol y saldo de la moneda elegida (`label` + importe absoluto). Socio: además C-60 con “Aportado / Retirado / Neto aportado” por moneda.
- Historial C-55 por moneda: fecha, clase (§3), descripción completa, efecto en palabras (“Aumenta lo que te debe” / “Reduce lo que te debe” según el signo y el rol), importe con moneda, saldo acumulado con su `label`, {proyecto} si hay, autor, anulada con motivo. **Acción por fila**: Operador en fila de cobro → S-43 (`source_id`); Administrador → S-51 (`operation_id`), salvo entradas `project_base`, `project_previous_collection` y `project_adjustment`, que enlazan a la ficha {del proyecto} (sección Comercial) o {del presupuesto} (BR-F16).
- Filtros como 006 C-31; `project_id` solo en {cliente}.
- **Compras** (proveedor): lista de `GET /purchases?supplier_id&currency` con “Solo pendientes”: fecha, descripción, número de comprobante, total, **pendiente**, vencimiento, anulada; enlace a S-47.
- Acciones del rol según permisos y fase; **Saldo inicial** (C-57) solo {cliente} y proveedor; **Estado de cuenta** (C-59).

| Estado | Qué se ve |
|---|---|
| Primera carga | Skeleton de saldo y 5 filas |
| Vacío | “Todavía no hay movimientos en {moneda}.” · acciones del rol |
| Error / Ver más | Como 006 C-31 |
| Tercero archivado / rol retirado | Aviso de solo consulta; sin acciones nuevas |

### 14.3 S-42 Registrar cobro (Historia 1, P-2 A, SC-002)

```text
[ ← {Proyecto} P-0012 ]                    (o ← {Cliente})
Registrar cobro
{Cliente}: Nombre · {Proyecto}: P-0012 · Nombre      (fijos si vino de ahí)
Destino del cobro  ( ) {Proyecto} [ elegir ]  ( ) A cuenta
Importe *          [ 1.000,00 ] USD (moneda {del proyecto})
Te debe USD 3.000,00 en {este proyecto}              (si se conoce)
Cuenta de destino *  [ Caja ARS · ARS        v ]  [ 1.200.000,00 ARS ]
                     Cancela * [ 1.000,00 USD ]
                     Tipo de cambio implícito (no se guarda): 1 USD ≈ 1.200,00 ARS
[ + Agregar otra cuenta ]
Falta cancelar: USD 0,00
Descripción *  [ Seña                         ]
Fecha *        [ hoy                          ]
[ ] Confirmo que {el cliente} queda con saldo a favor    (solo si corresponde)
Comprobante (opcional, solo Administrador)
[ Guardar cobro ]
```

- **Orden para SC-002**: importe con foco inicial, cuenta de destino, descripción, fecha hoy. Si viene de {un proyecto}, {cliente} y {proyecto} fijos; si viene {del cliente}, elegir {proyecto} con C-39 restringido a sus {proyectos} no archivados, o “A cuenta”.
- **{Proyecto} elegido**: se lee su resumen (004 `finance`). Con `source = none`: “{Este proyecto} todavía no tiene monto acordado. Registrá el cobro a cuenta o elegí otro.” y no se puede guardar a ese {proyecto}. Con fuente: muestra “Te debe {balance}” y fija la moneda.
- **A cuenta**: moneda ARS/USD (default la base); ayuda “No se aplica a ningún {proyecto} ni cuota.” (BR-F8). Muestra el saldo {del cliente} en esa moneda.
- **Medios** C-56 (§14.10). El cobro exige que lo cancelado sume exactamente el importe.
- **Saldo a favor** (C-62): si el importe supera el saldo conocido ({proyecto} o libro), aparece la casilla requerida, con “El excedente queda como saldo a favor de {el cliente}.” Si el saldo no se pudo leer, la casilla no aparece y un 409 la hace aparecer (§13).
- **Comprobante**: solo Administrador (el slot es privado); el Operador no ve el campo.
- Envío y resultado en el lugar como 006 §14.5: h2 “Cobro registrado”, aviso `customer_credit` (“{El cliente} quedó con saldo a favor.”), `negative_balance` (solo Administrador), estado del comprobante, acciones **Ver cobro** (S-43), **Registrar otro cobro**, **Volver**.

### 14.4 S-43 Cobro y C-61 PDF

Detalle seguro para ambos roles: fecha, {cliente}, {proyecto} o “A cuenta”, importe, descripción, medios (cuenta y moneda, importe en caja y cuánto canceló), autor, anulado con motivo. Acciones: **Descargar comprobante** y **Compartir** (C-61, fase 5) y, para Administrador, **Ver operación** (S-51). Un cobro anulado sigue descargable y el PDF lo identifica (contrato).

C-61: “Descargar” lee el PDF autenticado (`no-store`) y lo descarga con el nombre del servidor. “Compartir” aparece solo si el navegador puede compartir archivos (`navigator.canShare({ files })`); abre la hoja del sistema para elegir WhatsApp. Si no puede: “Descargalo y compartilo desde WhatsApp.” (DD-F6). Ningún enlace público.

### 14.5 C-57 Saldo inicial residual (P-1 B, US-5.5)

FormDialog solo en {cliente} y proveedor, Administrador: Moneda, Saldo (006/C-41 firmado, con las opciones en lenguaje del rol: “Te debe” / “Le debés” en vez de casilla de negativo; DD-F3), Fecha (hasta hoy), Descripción (requerida), y la casilla obligatoria **“Confirmo que es solo el resto que no está cargado como {proyectos} en curso, compras u otros movimientos.”** Ayuda: “Solo puede haber uno vigente por moneda. Para cambiarlo, anulalo desde su operación y cargá otro. El sistema no detecta duplicados con lo que cargues después.” Distinto de cero.

### 14.6 S-44 Compra y compra de contado (Historia 2, P-3 A)

Campos: Fecha, Importe total y moneda (ARS/USD), Categoría (egreso activa, no de sistema), Descripción, Número de comprobante (opcional), Vencimiento (opcional; ayuda “No cambia el orden en que se aplican los pagos.”), Imputar a {proyectos} (006/C-32), Comprobante (opcional). Casilla **“La pagué en el momento”**: muestra medios C-56 y cambia el título a “Compra de contado” y el botón a “Guardar compra pagada”; ayuda “Se registran la compra y el pago juntos; la salida de caja lleva la categoría de la compra.” Resultado en el lugar con **Ver compra** y **Ver operación**.

### 14.7 S-45 Pago a proveedor y C-58 plan de aplicación (P-4 A, I-1 A)

```text
Pagar a {proveedor}
Importe * [ 500.000,00 ] ARS        Le debés ARS 800.000,00
Medios (C-56)
Cómo se aplica
( ) Automático: primero el saldo inicial y después las compras más antiguas
( ) Elegir compras
( ) Todo a cuenta
[ Plan: se aplica ARS 500.000,00 a 2 deudas · queda a cuenta ARS 0,00 ]
  Saldo inicial ............ 300.000,00
  Compra 01/11 · Perfiles .. 200.000,00
Categoría: ( ) Sugerida: Perfiles y accesorios  ( ) Otra [ v ]
Descripción * · Fecha *
[ Guardar pago ]
```

- **Plan**: se consulta `suggestion-query` con la instrucción elegida, al asentarse importe/fecha/moneda/selección (debounce 300 ms y al salir del campo). Muestra `applied`, `on_account`, `application_count`, la lista paginada (Ver más) y la categoría sugerida. Rotulado: “Es una vista previa: se vuelve a calcular al guardar.” La UI envía la **misma** instrucción consultada (INV-F8).
- **Automático**: ayuda “Solo alcanza deudas con fecha igual o anterior al pago.”.
- **Elegir compras**: lista de compras pendientes en la moneda (`pending_only=true`) con importe a aplicar por fila (≤ pendiente, default vacío), más la fila del saldo inicial acreedor cuando se conoce su id y pendiente (H-F3). Suma ≤ importe; el resto queda a cuenta, visible. Admite compras posteriores al pago.
- **Todo a cuenta**: instrucción explícita vacía; ayuda “Queda como saldo a favor con el proveedor; lo podés aplicar después.”.
- **Categoría**: por defecto la sugerida, resuelta al confirmar (se omite `category_id`); “Otra” lista egresos activos no de sistema más “Pagos a proveedores”.
- 409 → texto de §13 y relectura del plan.

### 14.8 S-46 Aplicar saldo a favor (FR-016, I-1 A)

Moneda; la consulta inicial muestra **“Saldo a favor disponible: X · Pendiente: Y”** (`available_credit`, `pending_total`). Modo **Automático** (importe opcional; por defecto el menor entre ambos, que devuelve el servidor) o **Elegir compras** (filas como S-45; suma = importe). Plan visible como C-58. Sin fecha (la pone el servidor: hoy). Ayuda: “No mueve caja ni cambia el saldo: solo indica qué deudas quedan pagadas con lo que ya pagaste. Se puede anular entera.” Botón “Aplicar”. Si la sugerencia automática da cero: “No hay nada para aplicar.” sin botón.

### 14.9 S-47 Compra

Fecha, total, **pendiente**, categoría, descripción, comprobante, vencimiento, imputaciones (nombres según H-F2), anulada con motivo, y “Pagos y aplicaciones” (`/purchases/{id}/payments`): operación, origen (pago o saldo inicial), importe, “Vigente” / “Sin efecto”. Acciones: **Pagar esta compra** (S-45 con la compra preseleccionada en modo “Elegir compras”) y **Ver operación** (S-51).

### 14.10 C-56 Medios (P-2 A, FR-004)

Lista de 1 a 20 filas. Cada fila: **Cuenta** (006/C-30, sin saldo; las ya elegidas no se repiten), **Importe en la cuenta** (moneda de la cuenta) y, si la moneda difiere de la del libro, **Cancela** (moneda del libro) con la tasa implícita debajo. Con la misma moneda, “Cancela” no se muestra y se deduce igual. Debajo: **“Falta cancelar X”** / **“Sobra X”** / **“Completo”**, calculado con enteros en la moneda del libro (INV-F2). “Agregar otra cuenta” y “Quitar” con foco como 006/C-32. Con una sola fila y misma moneda, el importe de la cuenta se completa con el total y se mantiene sincronizado hasta que la persona lo edita (para SC-002).

### 14.11 S-48 Cargo a empleado y S-49 Pago a empleado (Historia 3, P-5 A)

**S-48**: Fecha, Importe, Categoría (egreso activa, no de sistema), Descripción (“Jornales semana 12”), Imputar a {proyectos} (006/C-32). Si el empleado tiene dato de referencia (003): C-63 “Dato de referencia: ARS 45.000,00 por día · [ Usar este importe ]” — solo copia al campo (BR-F18). Casilla **“Pagarlo ahora”** → medios C-56, título “Pago directo”, ayuda “Se registran el cargo y el pago juntos; no es un adelanto.”.

**S-49**: Fecha, Importe, Descripción, medios; contexto “Le debés X” del libro; ayuda “Si pagás más de lo que le debés, el excedente queda como adelanto (Te debe).”.

### 14.12 S-50 Aporte o retiro de socio (Historia 4)

Radios **Aporte** / **Retiro**; Importe en la moneda del libro, Descripción, Fecha, medios C-56 (cuenta de destino o de origen según el tipo). Contexto: C-60 del socio. Ayuda del retiro: “Puede dejar el saldo del socio en Te debe.”.

### 14.13 S-51 Operación de cuenta corriente (Administrador)

Encabezado con la clase y la fecha; tercero y rol; descripción; **Efectos en la cuenta corriente** (entradas con su efecto en palabras); **Medios** (cuenta, importe en caja, cuánto canceló); **Imputaciones** (si hay); **Documentos** (`resources`: compra, pago, cargo…) con enlaces a S-47/S-43; **Aplicaciones** (“{n} aplicaciones” → lista paginada); **Comprobante** (006/C-33, slot de la operación) y **Anular operación** (006/C-34) con textos por tipo:

| Tipo | Texto de efectos al anular |
|---|---|
| Cobro | “Se anulan la entrada en caja y la baja de lo que debe {el cliente}.” |
| Compra | “Deja de contar la deuda y su costo en {proyectos}. Los pagos aplicados quedan a favor, sin pasar a otra compra.” |
| Compra de contado / pago directo | “Se anulan la compra o el cargo, el pago, la salida de caja y los costos.” |
| Pago a proveedor | “Se anula la salida de caja y las compras que pagaba vuelven a quedar pendientes.” |
| Aplicación de saldo a favor | “Las compras vuelven a quedar pendientes y el saldo a favor vuelve a estar disponible. No se reaplica solo.” |
| Cargo / pago a empleado / aporte / retiro | “Se anulan sus efectos en la cuenta corriente y en caja.” |
| Saldo inicial | “El saldo inicial deja de contar.” |

## 15. Secuencias

```mermaid
sequenceDiagram
    actor O as Operador
    participant P as S-26 Ficha del proyecto
    participant R as S-42 Cobro
    participant API as API
    O->>P: Registrar cobro
    P->>R: Navega con el proyecto fijo
    R->>API: GET finance del proyecto
    API-->>R: Monto y lo que debe en USD
    O->>R: Importe cuenta de destino y cuánto cancela
    Note over R: Falta cancelar cero y tasa implícita visible
    R->>API: POST customer-receipts con request_id
    alt 409
        API-->>R: invalid_state
        Note over R: Texto neutro y casilla de saldo a favor si aplica
    else red o 503
        API--xR: sin confirmación
        Note over R: Reintentar el mismo envío
    else 201
        API-->>R: Recibo de cobro con aviso de saldo a favor si hubo
        Note over R: Cobro registrado con Ver cobro para el PDF
    end
```

```mermaid
sequenceDiagram
    actor A as Administrador
    participant S as S-45 Pago
    participant API as API
    A->>S: Importe y modo automático
    S->>API: POST suggestion-query
    API-->>S: Plan con aplicado a cuenta y categoría sugerida
    A->>S: Guardar pago
    S->>API: POST supplier-payments con la misma instrucción
    alt 409 por pendiente consumido
        API-->>S: invalid_state
        S->>API: Releer el plan
        Note over S: Plan nuevo visible y nada se envía solo
    else 201
        API-->>S: Recibo
        Note over S: Pago registrado y comprobante opcional
    end
```

## 16. Contratos de componentes

| ID | Componente | Frontera |
|---|---|---|
| C-54 | `LedgerBalancesBlock` (components/) | Presentación por props para S-22; un renglón por rol |
| C-55 | `LedgerEntryList` | Presentación; filas formateadas con `label` del servidor |
| C-56 | `SettlementsEditor` (components/) | Controlado por RHF; usa C-30 de 006 |
| C-57 | `PartyOpeningDialog` | FormDialog |
| C-58 | `ApplicationPlan` | Presentación de la sugerencia + selección explícita controlada |
| C-59 | `StatementDialog` | FormDialog que devuelve un PDF |
| C-60 | `PartnerTotals` | Presentación |
| C-61 | `PdfShareActions` (components/) | Descargar y compartir un Blob |
| C-62 | `CreditConfirmation` | Casilla con texto; controlada |
| C-63 | `ReferencePayHint` | Presentación |

```ts
export interface LedgerBalancesRow {
  role: 'customer' | 'supplier' | 'employee' | 'partner'
  roleLabel: string
  balances: ReadState<readonly { currency: Currency; text: string; label: 'Te debe' | 'Le debés' | 'Saldado' }[]>
  ledgerHref: string
  actions: readonly { label: string; to: string }[] // solo las permitidas y entregadas
  note: string | null // "(adelanto)", archivado
}

export interface SettlementsEditorProps {
  ledgerCurrency: Currency
  totalCents: number | null
  rows: readonly {
    key: string
    account: { id: string; name: string; currency: Currency } | null
    cashAmount: string
    settlementAmount: string // visible solo si la moneda difiere
    impliedRateText: string | null
    errors: { account?: string; cashAmount?: string; settlementAmount?: string }
  }[]
  remainderText: string // "Falta cancelar USD 0,00"
  accountOptions: MoneyAccountSelectProps['options'] // 006/C-30
  maxRows: 20
  onAdd: (trigger: HTMLElement) => void
  onRemove: (key: string, trigger: HTMLElement) => void
  onRowChange: (key: string, patch: Partial<{ accountId: string; cashAmount: string; settlementAmount: string }>) => void
}

export interface ApplicationPlanProps {
  mode: 'automatic' | 'explicit' | 'on_account'
  allowOnAccount: boolean // pago sí; aplicación de saldo no
  suggestion: ReadState<{ appliedText: string; onAccountText: string | null; countText: string; rows: readonly { label: string; amountText: string }[]; categoryText: string | null }>
  candidates: ReadState<readonly { target: 'purchase' | 'opening'; id: string; label: string; pendingText: string; value: string; error: string | null }[]> | null
  pages: PageActions
  onModeChange: (mode: ApplicationPlanProps['mode']) => void
  onCandidateChange: (id: string, value: string) => void
}

export interface PdfShareActionsProps {
  fileName: string
  read: () => Promise<Blob> // la página lee con no-store
  canShareFiles: boolean // navigator.canShare({ files }) evaluado una vez
  pending: 'download' | 'share' | null
  error: string | null
}
```

Funciones puras (`features/ledger/settlements.ts`): `settlementRemainder(totalCents, rows, ledgerCurrency)` con enteros; `settlementBody(rows, ledgerCurrency)` arma `settlement_amount` solo cuando la moneda difiere. Reusa `impliedRateText` y `formatSignedMoney` de 006.

## 17. Formularios y validación

| Campo | Cliente | Servidor además |
|---|---|---|
| Importe total | > 0, ≤ MAX_SAFE | Rango y saldos |
| Medios | 1–20, cuentas distintas; importe > 0; “Cancela” > 0 si la moneda difiere; suma de cancelados = total | Cuentas activas, fechas de apertura de cada cuenta |
| Descripción | 1–2.000, requerida en todas las acciones | — |
| Fecha | ≤ mañana (cargas); ≤ hoy (saldo inicial) | Piso de apertura de cada cuenta |
| {Proyecto} del cobro | {Del cliente}, no archivado, con fuente | Fuente vigente y moneda |
| Confirmación de saldo a favor | Requerida si el importe supera el saldo conocido | Excedente bajo lock |
| Categoría | Id de la lista confirmada | Activa, del tipo, no reservada |
| Imputaciones | Como 006/C-32 | Como 006 |
| Aplicación explícita | 0–100 destinos distintos; cada uno ≤ su pendiente; suma ≤ pago (o = importe en aplicación de saldo) | Pendientes bajo lock |
| Saldo inicial | Distinto de cero; casilla residual; solo {cliente}/proveedor | Uno vigente por moneda |
| Estado de cuenta | Moneda; desde ≤ hasta | 10.000 filas / 100 páginas / 15 MiB |

## 18. Accesibilidad (WCAG 2.2 AA)

Rigen §18 de 001 a 004 y lo propuesto en 006. Propios de 007:

| Tema | Comportamiento | Criterio |
|---|---|---|
| Saldos | Texto completo “Te debe ARS 1.200.000,00”; nombre accesible incluye el rol y la moneda | 1.3.1, 1.4.1 |
| Medios | Cada fila es un `fieldset` con leyenda “Cuenta {n}”; “Falta cancelar” en `aria-live="polite"` al salir del campo | 1.3.1, 4.1.3 |
| Plan de aplicación | Radios con `fieldset`; la vista previa se anuncia una vez al cambiar, no por tecla; la tabla de candidatos tiene encabezados | 4.1.3, 1.3.1 |
| Confirmación de saldo a favor | Casilla requerida con error asociado; aparece después del importe en el orden de lectura y se anuncia al aparecer | 3.3.2, 4.1.3 |
| Compartir | Botón con nombre “Compartir comprobante”; si no se puede, la alternativa está en texto visible | 2.4.6 |
| Efecto de cada fila | Palabras (“Aumenta lo que le debés”), no solo signo | 1.4.1 |

## 19. Sistema visual y responsive

Tokens existentes; “Te debe” y “Le debés” con el mismo peso visual (no rojo/verde: no es bueno ni malo per se); “Saldado” en `muted-foreground`. A 320 px, medios y candidatos como tarjetas apiladas; desde 1024 px, la tabla de candidatos de C-58 en filas. Cifras `tabular-nums`.

## 20. Estructura prevista de carpetas

```text
web/src/
  api/
    generated/007.ts           derivado
    ledgerSummary.ts           resumen por rol, compartido con S-22
    customerReceipts.ts        lectura y PDF de cobro (ambos roles)
  components/
    LedgerBalancesBlock.tsx    C-54
    SettlementsEditor.tsx      C-56
    PdfShareActions.tsx        C-61
  features/ledger/
    LedgerPage.tsx             S-41
    ReceiptNewPage.tsx         S-42
    ReceiptPage.tsx            S-43
    PurchaseNewPage.tsx        S-44
    SupplierPaymentNewPage.tsx S-45
    CreditApplicationNewPage.tsx S-46
    PurchasePage.tsx           S-47
    EmployeeChargeNewPage.tsx  S-48
    EmployeePaymentNewPage.tsx S-49
    PartnerMovementNewPage.tsx S-50
    LedgerOperationPage.tsx    S-51
    api.ts · settlements.ts · labels.ts · components/
  features/parties/PartyPage.tsx    suma C-54
  features/projects/ProjectPage.tsx suma Registrar cobro
web/e2e/
  ledger-receipt.spec.ts       cobro real del Operador, caja y cuenta corriente
  ledger-supplier.spec.ts      compra, pago automático, anulación, aplicación de saldo
  ledger-privacy.spec.ts       Operador sin datos de otros roles
```

## 21. Performance

S-22 hace hasta 4 lecturas de resumen en paralelo; no carga historiales. La sugerencia de pago se consulta con debounce y cancelación por `signal`; nunca en cada tecla. Los nombres de {proyectos} del historial {del cliente} se resuelven con la lista paginada de sus {proyectos} (DD-F4), no por fila. PDFs solo por acción explícita.

## 22. Decisiones locales (DD-F)

| ID | Decisión y fundamento | Alternativa descartada / costo |
|---|---|---|
| DD-F1 | Sin destino nuevo: cuenta corriente en la ficha del tercero; cobro desde la ficha {del cliente} o {del proyecto}, con dos rutas para la misma pantalla | Destino “Cuentas” (sexto con Caja, 006/H-F9) o una lista global (no hay endpoint; es 009). Costo: entrar al tercero para operar |
| DD-F2 | Bloque de saldos en S-22 y pantalla propia por rol (S-41) | Historial completo dentro de S-22: ficha larga y lecturas que nadie pidió. Costo: un toque |
| DD-F3 | En saldos iniciales y aportes se usan las palabras del rol (“Te debe” / “Le debés”) para el signo, no una casilla “negativo” | Casilla de 006: en cuenta corriente “negativo” no dice quién debe a quién. Costo: dos patrones de signo (caja y cuenta corriente), cada uno con el lenguaje de su dominio |
| DD-F4 | Nombres de {proyectos} en el historial {del cliente}: se lee la lista de sus {proyectos} (incluidos archivados) y se mapean por id | Un pedido por fila; mostrar solo “{Proyecto}”. Costo: la lista entera de {proyectos} {del cliente} (normalmente pocos); para imputaciones de compras y cargos queda H-F2 |
| DD-F5 | El plan de aplicación se consulta antes de guardar y se envía la misma instrucción | Calcular el FIFO en el cliente: duplica reglas (I-1 A) que deben ser del servidor. Costo: una consulta por cambio asentado |
| DD-F6 | Compartir PDF con `navigator.share` de archivos solo donde el navegador lo admite; si no, descarga con instrucción | Solo descargar: un paso más en el celular. Enlace público: P-7 A lo excluye. Costo: comportamiento distinto según dispositivo (S-F2) |
| DD-F7 | Compra de contado y pago directo como casilla dentro del alta, no pantallas separadas | Pantallas separadas: duplican campos. Costo: el formulario cambia al marcar |
| DD-F8 | Un medio con misma moneda completa su importe con el total hasta que la persona lo edita | Siempre vacío: más tipeo en el caso más común (SC-002). Costo: una regla de sincronización explícita |

## 23. Plan de pruebas de frontend (borrador de tasks.md §Frontend)

| Fase | Depende de | Objetivo | Casos Red principales |
|---|---|---|---|
| F1 | B1 + 006 F1 | C-54, S-41 {cliente}, S-42 a cuenta, S-43 sin PDF, C-56, C-57, C-62, S-51 lectura y anular | Operador: solo {cliente}, cero pedidos de otros roles (NFR-F5); cobro a cuenta mixto ARS+USD con suma exacta y tasa no enviada; excedente pide confirmación; incierto con mismo `request_id`; saldo inicial solo {cliente}/proveedor con casilla residual |
| F2 | B2 | S-44 a S-47, C-58 | Compra con imputación por porcentaje; contado; pago automático aplica saldo inicial primero (US-2.11); selección explícita con compra posterior; todo a cuenta; categoría sugerida; 409 relee el plan; aplicación de saldo (US-2.9, US-2.10); anular compra deja pagos a favor (US-2.7) |
| F3 | B3 | S-48 a S-50, C-60, C-63 | Dato de referencia solo precarga; pago mayor queda adelanto; pago directo; aporte/retiro en otra moneda con ambos importes; totales de socio |
| F4 | B4 + 004 F7 | S-42 con {proyecto}, botón en C-26 | {Proyecto} sin fuente bloquea; moneda fija; aviso de saldo a favor con `finance`; invalidación de cobros y cuotas de 004 |
| F5 | B5 + 006 F4 | C-59, C-61, comprobantes en S-51 y resultados | PDF `no-store`; 422 por filas; compartir con y sin `canShare`; comprobante de operación ledger por el slot de 006 |
| F6 | F1–F5 | Verificación | axe, 320 px con 20 medios, SC-002 en celular real, canarios de privacidad del Operador |

## 24. Decisiones del usuario (P-F) — pendientes

| ID | Pregunta | Opción propuesta (default) | Alternativas / costo |
|---|---|---|---|
| **P-F1** | ¿Dónde se ven las cuentas corrientes? | **A**: En la ficha de cada tercero, por rol, sin destino nuevo (DD-F1) | B: destino “Cuentas” con lista de terceros con saldo (necesita endpoint; es 009). A mantiene 4 destinos para el Operador y 5 para el Administrador |
| **P-F2** | ¿Desde dónde registra un cobro el Operador? | **A**: Desde la ficha {del proyecto} y la {del cliente} | B: también un acceso rápido en Inicio. A no toca Inicio |
| **P-F3** | ¿Cómo se comparte el comprobante y el estado de cuenta? | **A**: Botón Compartir con la hoja del sistema donde el navegador lo permite; si no, descargar (DD-F6) | B: solo descargar. A ahorra pasos en el celular |

## 25. Huecos y preguntas (para backend)

| ID | Evidencia y pregunta | Supuesto operativo | ¿Qué bloquea? |
|---|---|---|---|
| H-F1 | `409 invalid_state` único: un cobro sin `confirm_credit` que excede, un {proyecto} sin fuente y una revisión vieja dan lo mismo | Texto neutro que nombra las causas y muestra la casilla de saldo a favor si no estaba (§13) | No bloquea; impide decir la causa exacta |
| H-F2 | `LedgerEntry.project_id`, `Allocation.project_id` y `Purchase.supplier_id` sin nombres (igual que 006/H-F2) | DD-F4 resuelve el historial {del cliente}; imputaciones de compras y cargos muestran “Imputado a {n} {proyectos}” con detalle en S-51 resolviendo hasta 10 | No bloquea; empobrece el detalle de costos |
| H-F3 | Para elegir a mano el **saldo inicial acreedor** como destino de un pago hace falta su id y su pendiente; el id es el `source_id` de la fila `party_opening` del historial, pero su **pendiente** no tiene lectura (solo aparece dentro de un plan automático) | La selección explícita lista compras; el saldo inicial se ofrece solo si la sugerencia automática lo devolvió, con ese importe como máximo conocido | Bloquea elegir el saldo inicial con su pendiente completo en modo explícito |
| H-F4 | No hay un dato de “saldo inicial vigente” por rol y moneda | C-57 se ofrece siempre en {cliente}/proveedor; el servidor responde 409 | No bloquea |
| H-F5 | ¿El `id` de los cobros de 004 (`Receipt` en la sección Comercial) es el mismo que `receiptId` de 007? | Si lo es, C-26 enlaza a S-43; si no, solo a S-41 filtrado por {proyecto} | Bloquea el enlace directo desde la ficha {del proyecto} |
| H-F6 | El Operador no puede saber si una cuenta del selector puede recibir hechos en la fecha elegida (piso de apertura de cada cuenta) | 422 por medio con texto “La fecha es anterior al saldo inicial de esa cuenta.” | No bloquea |
| H-F7 | `LedgerSummary` siempre trae las dos monedas: con más monedas en el catálogo, el bloque crecería | Se muestran todas las que lleguen | No bloquea |

**Contradicciones entre specs**: no se encontró ninguna que vuelva imposible la UI. Puntos para revisar: (1) 004 §14.9 dice “Ningún link a caja ni botón Registrar cobro hasta diseño propio de 007”: esta propuesta agrega el botón (es el diseño propio que preveía); (2) la Historia 1.8 de 007 menciona cheques como medio, que no se ofrecen hasta 010 (P-8 A); (3) con Caja como quinto destino (006/P-F1), 007 no agrega un sexto (DD-F1), lo que resuelve 006/H-F9.

## 26. Riesgos

| Riesgo | Mitigación |
|---|---|
| El Operador ve datos de otros roles por un componente compartido | INV-F1 con test de red y canarios; C-54 recibe solo renglones permitidos |
| Plan de aplicación distinto al guardar | Rotulado como vista previa, misma instrucción, 409 relee |
| Confundir “Te debe” y “Le debés” en proveedores y socios | `label` del servidor, efecto en palabras por fila, ayudas por rol |
| Excedente no advertido por saldo no leído | 409 hace aparecer la confirmación; nunca se envía `confirm_credit` sin la casilla marcada |
| Compartir varía por dispositivo | Alternativa de descarga siempre visible; prueba manual en iOS y Android |

## 27. Matriz de mantenimiento

| Cuando cambie… | Actualizar en el mismo cambio… |
|---|---|
| Contrato de 007 | `generated/007.ts`, §12, §13, pantallas afectadas |
| Componentes de caja de 006 (C-30, C-32, C-33, C-34, C-41) | Sus usos aquí (C-56, S-44, S-48, S-51) |
| Reglas de aplicación (P-4, I-1) | C-58, textos de ayuda, tests de S-45/S-46 |
| Clases de entrada (`LedgerEntryKind`, cheques de 010) | §3, `labels.ts`, C-55, S-51 |
| Permisos de la matriz de 001 | §6, INV-F1 y test de privacidad |
| Ficha del tercero (003) o del {proyecto} (004) | C-54 y el botón de cobro, con su regresión |
| P-F resuelta | §24 y cuerpo afectado |
