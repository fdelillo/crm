# UI (frontend): Presupuestos — PROPUESTA

**Spec**: [spec.md](../specs/005-presupuestos/spec.md) · **Fecha**: 2026-12-28 · **Autor**: frontend-architect (propuesta de Duet)
**Estado**: **Borrador para revisión.** No está aprobado ni pasado a `specs/005-presupuestos/ui.md`. Ninguna tarea se considera implementada por estar escrita aquí.
**Base del diseño**: `main` `68b8ede`, rama `propuesta/ui-005-006-007`.
**Contrato canónico**: [005](../specs/005-presupuestos/contracts/openapi.yaml), aprobado el 2026-12-28, con referencias a 001 (Money/Problem) y a 004 (entradas de cuotas). Se consumen también 002 (catálogo, defaults), 003 (cliente) y 004 (proyecto, etapas, cuotas).

La spec (P-1 B, P-2 A, P-3 B, P-4 A, P-5 A, PA-1 A, PA-2 A), el plan, el contrato y ADR-038 a ADR-041 están aprobados. La matriz de permisos de ADR-041 (salvo “el Operador no aprueba”) y el delta de 001 siguen pendientes de aplicarse; esta UI no depende de esos nombres de permiso porque usa `capabilities` del servidor (§9). Las preguntas al usuario están en §24 y los huecos en §25.

**Convención**: `DD-F`, `INV-F`, `BR-F`, `NFR-F`, `S-F`, `P-F` y `H-F` pertenecen a 005; citar `005/DD-F4`. Numeración de producto: 006 se diseñó antes y usa S-30 a S-37 y C-30 a C-41; **005 agrega S-38 a S-40 y C-42 a C-53**. Los textos usan los marcadores de 004 §3.1 para {Proyecto}, {Cliente} y {Presupuesto}, que es configurable (por ejemplo Cotización, femenino).

| Documento | Responsabilidad |
|---|---|
| Este `ui.md` | Rutas, pantallas, estados, componentes, cálculos de presentación, errores, foco, decisiones, huecos y plan de pruebas |
| UI de [004](../specs/004-proyectos/ui.md) | Ficha de {proyecto} (S-26) donde vive la sección nueva, cambio de etapa (C-21), cuotas (C-27/S-29), terminología y patrones de foco |
| Propuesta de UI de [006](006-cuentas-dinero-ui.md) | Helper de dinero firmado y extracción de reglas de archivo (no se usan aquí salvo lectura de PDF) |

## 0. Contexto y validación del stack

**Brownfield.** El stack es el mismo de la propuesta de 006 §0 (React 19.3.1, React Router 8.5.3, TanStack Query 5.104.3, openapi-fetch, RHF 7.90.0 + Zod 4.6.7, Radix/shadcn, Tailwind 4.3.3, Vitest/MSW/Playwright/axe). **Sin dependencias nuevas**: no se agrega visor de PDF, librería de decimales ni editor de tablas.

En `main` no hay nada de presupuestos en `web/`. Lo que existe y se reutiliza, verificado abriendo los archivos:

| Evidencia | Uso en 005 |
|---|---|
| `features/projects/ProjectPage.tsx` y su navegación de secciones (`section=`) | La sección nueva **{Presupuestos}** se agrega a la ficha S-26 como las demás: enlace con `aria-current`, consulta solo al elegirla |
| `features/projects/components/ProjectStageDialog.tsx` (C-21) | Después de aprobar se ofrece “Cambiar etapa” abriendo ese mismo diálogo (Historia 4.7) |
| `features/configuration/catalog` (lectura `GET /catalog-items`) | Selector de catálogo; se extrae la lectura a `api/catalog.ts` con su clave |
| `GET /settings/quote-defaults` (002) | Solo informativo: el servidor copia los defaults al crear |
| `lib/money.ts` (`parseMoneyInput`, `formatMoney`) | Precios y totales en centavos; los presupuestos no tienen importes negativos |
| `lib/textLength.ts`, `trimSpace.ts`, `useDebouncedValue.ts` | Largos en code points, recorte, búsqueda del catálogo |
| `components/FormDialog`, `ConfirmDialog`, `BlockedActionDialog`, `FormAlert`, `ErrorState`, `EmptyState`, `RefreshErrorAlert`, `LiveRegion` | Diálogos de ítem, enviar, retirar y anular; estados de red |
| `api/projectAttachments.ts` (`readProjectAttachment` con `cache: 'no-store'`) y `useAttachmentContent.ts` | Patrón de lectura autenticada de bytes y descarga de PDF (004/DD-F11, DD-F19) |
| `lib/unsavedChanges.ts` | Guard del editor de borrador |
| `lib/terminology.ts` | Marcadores de {presupuesto} con género |

**Validación prevista** al implementar: `npm run check` en `web/`, `make check`, `npm run e2e`; entrada `005` en `web/redocly.yaml` y `generated/005.ts`.

## 1. Resumen ejecutivo

Los presupuestos viven **dentro de la ficha del {proyecto}**: el contrato solo lista presupuestos por {proyecto}, no hay una lista global. La ficha suma la sección **{Presupuestos}** con sus alternativas y el alta. Cada {presupuesto} tiene su ficha (S-38) con estado, totales, documento y acciones; el borrador se arma en un **editor de una pantalla** (S-39) con ítems del catálogo o libres, medidas, descuento, IVA, validez, textos y condiciones de pago; y la aprobación, solo del Administrador y solo cuando el servidor la habilita, es una pantalla propia (S-40) porque incluye la referencia en otra moneda y el plan de cobros opcional.

Los totales del editor se muestran mientras se edita con la misma aritmética entera del servidor (DD-4 del plan), sin float; al guardar, mandan los del servidor. Enviar genera el PDF definitivo y el enlace, y la pantalla ofrece en el mismo lugar **WhatsApp, correo, copiar enlace y descargar**; no se promete entrega. Corregir un enviado es duplicar, editar y enviar. Cada acción se ofrece según las `capabilities` que calcula el servidor, no según el rol.

## 2. Constitution Check (frontend)

| Principio | Aplicación verificable |
|---|---|
| I. Simplicidad | Armar en una pantalla; agregar ítem en dos toques; enviar y compartir en el mismo lugar; sin aceptación online |
| II. Configurable | {Presupuesto}/{Proyecto}/{Cliente} configurables con género; unidades y catálogo de 002; nada de aluminio codificado |
| III. Aislamiento | El servidor autoriza; el enlace público es una capacidad que no se guarda en URL de SPA, storage ni logs |
| IV. Dinero | Centavos enteros; cantidades y medidas como texto decimal exacto (escala 100) y BigInt para calcular; la conversión del catálogo es transitoria y no se envía tipo de cambio |
| V. SDD | Contrato aprobado intacto; huecos en §25 |
| VI. Tests primero | Vectores de cálculo compartidos con el backend; red interceptada en el borde HTTP; E2E con PDF real |
| VII. Mobile-first | Editor en tarjetas a 320 px; SC-001 (5 ítems y WhatsApp en menos de 5 minutos) guía el flujo |

## 3. Usuarios, contexto y lenguaje

| Perfil | Contexto | Consecuencia |
|---|---|---|
| Operador o Administrador en la obra | Celular, mide y cotiza en el lugar | Ítem con medidas y subtotal al instante; enviar por WhatsApp sin salir |
| Administrador en el escritorio | Compara alternativas, aprueba, corrige | Lista de alternativas con estado y total; aprobar con plan de cobros |

| Concepto | Texto en pantalla | Regla |
|---|---|---|
| Estados | Borrador · {Enviado/Enviada:presupuesto} · {Vencido/Vencida:presupuesto} · {Aprobado/Aprobada:presupuesto} · {Descartado/Descartada:presupuesto} · {Cancelado/Cancelada:presupuesto} | Del campo `status`; nunca del color |
| Invalidación por moneda | “Ya no se puede aprobar: cambió la moneda {del proyecto}.” | `invalidated_at`/`invalidation_code`; propiedad aparte del estado |
| Enlace | “Enlace activo” · “Enlace revocado” | `link.status` |
| Número | PR-0001 | `number` tal como llega |
| Ítem | Descripción, Unidad, Cantidad, Ancho (m), Alto (m), Largo (m), Precio unitario, Subtotal | Unidades de 002: Unidad, m², Metro lineal, Hora, Otra ({etiqueta}) |
| IVA | Sin IVA · 0 % · 10,5 % · 21 % | “Sin IVA” muestra solo total; las demás, neto/IVA/total. Informativo |
| Descuento | Sin descuento · Porcentaje · Importe | Siempre antes del IVA |
| Validez | “Válido por {n} días” / “Vence el {fecha}” | `validity_days`; `document.valid_until` inclusive |
| Condiciones comerciales | Condiciones | Texto libre (`terms`) |
| Condiciones de pago | Condiciones de pago | Estructuradas; suman 100 % |
| Enviar | Enviar | Emite PDF y enlace; **no** manda un mensaje por sí solo |
| Retiros | Descartar (decisión comercial) · Cancelar (corrección con causa) · Revocar enlace | Distintos; cada uno con su texto |
| Aprobar / Anular aprobación | Aprobar · Anular aprobación | Solo Administrador; la anulación exige motivo |

## 4. Inventario de pantallas

| ID | Superficie / ruta | Acceso y propósito | Fase F / backend |
|---|---|---|---|
| S-26 cambia | `/projects/:projectId?section=quotes` | Sección {Presupuestos} de la ficha de 004: alternativas, filtros por estado, alta | F1 / B1 |
| S-38 | `/projects/:projectId/quotes/:quoteId` | Ficha {del presupuesto}: estado, totales, ítems, documento, enlace, aprobación y acciones | F1 (lectura) · F3–F7 (acciones) |
| S-39 | `/projects/:projectId/quotes/:quoteId/edit` | Editor del borrador en una pantalla | F2 / B2 |
| S-40 | `/projects/:projectId/quotes/:quoteId/approve` | Aprobar: confirmación de vencido, referencia en otra moneda, plan de cobros opcional | F6 / B7 (bloqueada) |
| C-42 | En S-26 | Lista de {presupuestos} {del proyecto} | F1 |
| C-43 | En C-42 | Diálogo “{Nuevo/Nueva:presupuesto}” (solo título) | F1 |
| C-44 | En S-39 | Diálogo de ítem (catálogo o libre, medidas, precio) | F2 |
| C-45 | En C-44 | Selector de catálogo con ayuda de conversión | F2 |
| C-46 | En S-38/S-39/S-40 | Resumen de totales (subtotal, descuento, neto, IVA, total) | F1 |
| C-47 | En S-39 | Descuento e IVA | F2 |
| C-48 | En S-39 | Condiciones de pago estructuradas | F2 |
| C-49 | En S-38 | Enviar y compartir (WhatsApp, correo, copiar, descargar) | F5 / B5 |
| C-50 | En S-38 | Diálogos de retiro: descartar, cancelar, revocar enlace | F3 / B3 · F5 / B5 |
| C-51 | En S-38 | Anular aprobación | F7 / B8 (bloqueada) |
| C-52 | En S-40 (y en S-29 de 004) | Editor de filas de cuotas compartido | F6 |
| C-53 | En C-44 | Campo decimal (cantidad/medidas, hasta 2 decimales) | F2 |

**Fuera de alcance**: lista global de {presupuestos}, aceptación del {cliente} por el enlace, envío desde el servidor, edición de un emitido, visor de PDF embebido, reordenar por arrastre, aprobación por el Operador.

## 5. Mapa de navegación

```mermaid
flowchart TD
    CARD[S-26 Ficha del proyecto]
    SEC[C-42 Sección Presupuestos]
    NEW[C-43 Nuevo presupuesto]
    Q[S-38 Ficha del presupuesto]
    ED[S-39 Editor del borrador]
    AP[S-40 Aprobar]
    SH[C-49 Enviar y compartir]
    RET[C-50 Descartar · Cancelar · Revocar]
    VOID[C-51 Anular aprobación]
    STAGE[C-21 Cambiar etapa de 004]
    CARD -->|section quotes| SEC
    SEC -->|Nuevo| NEW
    NEW -->|201 y replace| ED
    SEC -->|Número y título| Q
    Q -->|Editar| ED
    ED -->|Guardar y salir| Q
    Q --> SH
    Q --> RET
    Q -->|Duplicar 201| ED
    Q -->|Aprobar| AP
    AP -->|200 y replace| Q
    Q -->|Cambiar etapa tras aprobar| STAGE
    Q --> VOID
    Q -->|Volver| SEC
```

Las rutas quedan bajo `/projects/:projectId/` para que el destino {Proyectos} siga activo y la vuelta sea natural. Si `quote.project_id` no coincide con `:projectId`, la pantalla reemplaza la URL por la correcta (no muestra datos con una ruta engañosa). Crear y duplicar llevan al editor con `replace` del diálogo; guardar en el editor **no** sale solo (DD-F3). Aprobar reemplaza la ruta de aprobación por la ficha. Volver desde S-38 vuelve a la sección con su filtro.

## 6. Rutas, sesión y autorización

```text
RequireSession → AppShell
├── projects/:projectId                          ProjectPage (section=quotes)   S-26 cambia
├── projects/:projectId/quotes/:quoteId          QuotePage                      S-38
├── projects/:projectId/quotes/:quoteId/edit     QuoteEditPage                  S-39
└── projects/:projectId/quotes/:quoteId/approve  QuoteApprovePage               S-40
```

| Ubicación | Estado permitido | Normalización |
|---|---|---|
| URL de la sección | `section=quotes`, `quote_status=draft|sent|approved|discarded|expired|cancelled` opcional | Valor inválido se descarta; un solo estado por filtro (el contrato filtra por uno) |
| URL de S-38/S-39/S-40 | UUID de {proyecto} y {presupuesto} | Sin números ni títulos en la ruta |
| Memoria | Borrador del editor, `request_id` y cuerpo congelado, recibo, enlace para compartir | Solo la instancia; el enlace público **no** va a `history.state` ni a caché persistente |

Permisos: las pantallas exigen `quotes.manage` + `projects.manage` (ambos roles hoy). Cada acción se ofrece solo si su `capabilities.*` es true. Sin `quotes.manage`, la sección no aparece; por URL, “Sin permiso” tras 403. 401 sale por el mecanismo central y descarta borrador, `File` y enlaces. **La autorización real la hace el servidor**; `capabilities` es UX.

## 7. Reglas de UI (BR-F)

| ID | Regla | Base |
|---|---|---|
| BR-F1 | Cada acción se muestra solo con su `capabilities.*` en true; nunca se deduce del rol | ADR-041, contrato |
| BR-F2 | Solo el borrador se edita; un emitido se corrige duplicando | P-2 A, BR-02 |
| BR-F3 | Los totales del editor se calculan con la regla del servidor y enteros; al guardar, los del servidor reemplazan a los locales | P-3 B, DD-4 plan |
| BR-F4 | Cantidad y medidas son texto decimal con hasta 2 decimales; nunca `number` de JavaScript | QuoteDecimal |
| BR-F5 | m² pide ancho y alto; metro lineal pide largo; las demás, ninguna medida; “Otra” pide etiqueta | DD-3 plan |
| BR-F6 | La conversión de un precio de catálogo en otra moneda es una ayuda: solo se guarda el precio final, sin tipo de cambio | Historia 1.5, Constitución IV |
| BR-F7 | Enviar y aprobar exigen al menos un ítem y total positivo; la UI lo avisa antes y el servidor decide | P-3 B |
| BR-F8 | Enviar avisa que fija {el cliente} {del proyecto} para siempre y que después no se edita | Integración 004, P-2 A |
| BR-F9 | Enviar no manda nada por sí solo: después se elige WhatsApp, correo, copiar o descargar | P-5 A |
| BR-F10 | Descartar y cancelar son acciones distintas, con textos distintos; motivo obligatorio para descartar un enviado/vencido y para cancelar siempre | P-2 A |
| BR-F11 | Revocar un enlace es irreversible y no recupera copias ya descargadas; se dice así | ADR-039 |
| BR-F12 | Aprobar un vencido exige marcar la confirmación; un invalidado por moneda no se aprueba nunca | P-2 A |
| BR-F13 | En un {proyecto} cargado en curso, aprobar no está disponible y se explica cómo registrar un adicional | PA-1 A |
| BR-F14 | La fecha de aprobación es hoy de la empresa; no se elige | PA-2 A |
| BR-F15 | Las cuotas se precargan desde las condiciones de pago con fechas concretas editables; no se guardan antes de aprobar | P-4 A |
| BR-F16 | Anular la aprobación exige motivo; si hay cobros o ajustes vigentes el servidor lo impide y la UI explica cómo resolverlo, sin afirmar cuál de los dos | P-4 A, H-F1 |
| BR-F17 | Ningún DTO ni pantalla muestra costos, margen, caja ni saldos | BR-05 |
| BR-F18 | 409 con texto neutro por comando; ningún reintento automático; un reintento usa el mismo `request_id` y cuerpo | Contrato |

## 8. Requisitos no funcionales (NFR-F)

| ID | Objetivo | Verificación |
|---|---|---|
| NFR-F1 | WCAG 2.2 AA; cero axe serious/critical | Por pantalla y diálogo |
| NFR-F2 | Sin scroll horizontal desde 320 px, con 50 ítems de descripción máxima y textos de 2.000 | E2E a 320 px |
| NFR-F3 | Recalcular totales al editar un ítem en ≤ 50 ms con 50 ítems bajo CPU 4× | Medición con perfil, como 004 F604 |
| NFR-F4 | LCP p75 ≤ 2,5 s en S-38; INP ≤ 200 ms en el editor | Igual que 004 |
| NFR-F5 | Chunk del editor ≤ 40 KB gzip; la sección de la ficha no carga el editor | Build |
| NFR-F6 | Cero enlaces públicos, firmas, títulos, descripciones o importes en URL de SPA, storage, consola o métricas | Tests de privacidad con canarios |
| NFR-F7 | SC-001: 5 ítems y WhatsApp en menos de 5 minutos desde el celular | Prueba de tarea registrada aparte |
| NFR-F8 | Cuerpo del PUT ≤ 65.536 bytes: la UI avisa antes de enviar si lo excede | Unitaria con textos Unicode de 4 bytes |

## 9. Permisos y disponibilidad

El servidor calcula `capabilities` por permiso, estado, archivo del {proyecto} y proveedores instalados. La UI usa solo eso para mostrar acciones:

| Acción | Capacidad | Hoy (según ADR-041 propuesto) |
|---|---|---|
| Editar borrador | `edit` | Ambos roles; no en archivado |
| Duplicar | `duplicate` | Ambos; no en archivado |
| Descartar | `discard` | Ambos; no aprobado ni cancelado |
| Cancelar con causa | `cancel` | Administrador; también en archivado |
| Vista previa | `preview` | Ambos; borrador |
| Enviar | `send` | Ambos; borrador con ítems y total > 0 |
| Descargar PDF emitido | `download_pdf` | Ambos |
| Compartir | `share` | Ambos; enlace activo |
| Revocar enlace | `revoke_link` | Administrador |
| Aprobar | `approve` | Administrador; **false hasta 007 y 004 F7/F8 reales** |
| Anular aprobación | `void_approval` | Administrador con `movements.void`; **false hasta 004 F8** |

Explicaciones cuando una acción esperable no está (sin pedir nada para averiguarlo):

- {Proyecto} archivado: aviso común “{El proyecto} está {archivado/archivada:proyecto}: {los presupuestos} se consultan. Se puede cancelar o revocar un enlace.”
- `origin` del {proyecto} igual a `ongoing` y {presupuesto} enviado/vencido: “{Este proyecto} se cargó en curso: no se puede aprobar {un presupuesto}. Si {el cliente} aceptó un trabajo extra, registralo como adicional en la sección Comercial.” (PA-1 A).
- Invalidado por moneda: el texto de §3.
- Aprobar ausente por proveedores: no hay dato que lo distinga de “no sos Administrador” (H-F3); para quien tiene el permiso de aprobar en `/me` (cuando exista), se muestra “Aprobar todavía no está disponible.”.

## 10. Arquitectura e invariantes

### 10.1 Capas

```mermaid
graph TB
    PP[features projects ProjectPage con sección]
    QP[features quotes páginas S-38 S-39 S-40]
    QV[features quotes components presentación]
    CALC[features quotes calc funciones puras de totales]
    SHR[components compartidos y ScheduleRowsEditor]
    READS[api catalog projects stages lecturas]
    DATA[features quotes api queries y comandos]
    QL[api quotes lectura de lista compartida]
    CACHE[TanStack Query]
    API[Go API 002 004 005]
    PP --> QL --> CACHE
    PP --> SHR
    QP --> QV --> SHR
    QP --> CALC
    QP --> READS --> CACHE
    QP --> DATA --> CACHE --> API
```

La ficha de 004 no importa `features/quotes`: lee la lista con `api/quotes.ts` y la presenta con un componente compartido por props (mismo patrón que S-22 de 003 con `ProjectSummaryList`). Las funciones de cálculo son puras y viven en `features/quotes/calc.ts`. El editor de cuotas C-52 va a `components/` porque lo comparten S-40 y S-29 de 004.

### 10.2 Invariantes (INV-F)

| ID | Propiedad | Prueba |
|---|---|---|
| INV-F1 | Ninguna cantidad, medida, precio o total pasa por `number` con decimales: texto decimal → enteros escalados → BigInt → centavos | Unitarias de `calc.ts` con vectores del backend (B201/B202) |
| INV-F2 | Los totales visibles después de guardar son los del servidor; si los locales difieren, se muestran los del servidor y se registra el caso como defecto en pruebas | Test de integración con respuesta que difiere |
| INV-F3 | Ningún tipo de cambio ni conversión se envía ni se guarda | Inspección del body del PUT y del approve |
| INV-F4 | Cada comando congela `request_id` y cuerpo; reintento explícito idéntico; nada automático | Unitarias de comandos |
| INV-F5 | El enlace público no aparece en URL de SPA, `history.state`, storage, consola ni QueryCache persistente; se retira al salir de S-38 | Test de privacidad |
| INV-F6 | Una acción solo aparece con su capacidad en true; ninguna se muestra por rol | Tests con matrices de capabilities |
| INV-F7 | Las mutaciones de un {presupuesto} y las del {proyecto} comparten el scope `project:{id}` de 004 | Test de cola con dos envíos |
| INV-F8 | Tras aprobar o anular la aprobación se invalidan la ficha, finanzas, cuotas e historia de etapas {del proyecto} (claves de 004) | Integración |
| INV-F9 | El editor conserva lo escrito ante refetch, 409 o 503 | Tests de formulario |
| INV-F10 | Foco: llegada por RootLayout; acciones que quitan su disparador lo entregan a un destino estable (004/INV-F9) | Tests de foco |
| INV-F11 | Terminología configurable en todos los textos, con ambos géneros | Tests con Cotización/Obra/Comitente |

## 11. Modelo de estado

| Pieza | Categoría | Dónde vive |
|---|---|---|
| QuoteList de un {proyecto}, Quote, Project (004), Stage[] (002), catálogo (002) | Server state | QueryCache |
| QuoteShare (enlace y canales) | Server state sensible | Query con `gcTime: 0`, montada solo en C-49; nunca persistida |
| PDF (vista previa, emitido) | Bytes | Blob en memoria por acción explícita; Object URL revocado (004/DD-F19, DD-F21) |
| `section`, `quote_status` | URL state | §6 |
| Borrador del editor (título, ítems, descuento, IVA, validez, textos, condiciones de pago), base y revisión, dirty | Client local | RHF en S-39; `useFieldArray` para ítems y condiciones |
| Ítem en edición dentro de C-44, ayuda de conversión | Client local | Diálogo; la conversión no sale del diálogo |
| Borrador de aprobación (confirmación, referencia, cuotas) | Client local | RHF en S-40 |
| `request_id`, cuerpo congelado, resultado incierto | Client local | Instancia del comando |

### 11.1 Claves e invalidación

| Familia | Clave |
|---|---|
| Lista | `['projects', projectId, 'quotes', {status}]` (bajo la familia de 004 para invalidar en bloque) |
| Ficha | `['quotes', quoteId]` |
| Compartir | `['quotes', quoteId, 'share']`, `gcTime: 0` |
| Catálogo | `['settings', 'catalog-items']` existente |

| Comando confirmado | Efecto en caché |
|---|---|
| Crear / duplicar | Sembrar `['quotes', id]` con `result.quote`; invalidar listas {del proyecto} |
| Reemplazar borrador | Sembrar con `result.quote` (incluye totales del servidor); invalidar listas |
| Enviar | Sembrar; invalidar listas; refetch de compartir |
| Descartar / cancelar / revocar | Sembrar; invalidar listas y compartir |
| Aprobar / anular aprobación | Sembrar; invalidar listas, `projects.detail`, `finance`, `payment-schedule`, `stage-history` de 004 |
| Cambio de moneda en 004 | Ya invalida `['projects']`; se suma `['quotes']` porque borradores y enviados cambian |

## 12. Contrato de consumo del API

| Método y path | Entrada → respuesta | Consumidor / fase backend |
|---|---|---|
| GET /projects/{projectId}/quotes | `status`, limit/offset → QuoteList | C-42 / B1 |
| POST /projects/{projectId}/quotes | QuoteCreate (`request_id`, `title`) → 201 QuoteResult | C-43 / B1 |
| GET /quotes/{quoteId} | → Quote | S-38, S-39, S-40 / B1 |
| PUT /quotes/{quoteId} | QuoteReplace (contenido completo, `expected_revision`) → QuoteResult | S-39 / B2 |
| POST /quotes/{quoteId}/duplicate | `request_id`, revisiones, título opcional → 201 QuoteResult | S-38 / B3 |
| POST /quotes/{quoteId}/discard · /cancel | `reason` (opcional al descartar borrador) → QuoteResult | C-50 / B3 |
| POST /quotes/{quoteId}/preview | `expected_revision` → PDF | S-39 / B4 |
| POST /quotes/{quoteId}/send | `request_id`, revisiones → QuoteResult | C-49 / B5 |
| GET /quotes/{quoteId}/pdf | → PDF emitido | S-38 / B5 |
| GET /quotes/{quoteId}/share | → QuoteShare | C-49 / B5 |
| POST /quotes/{quoteId}/revoke-link | `reason` → QuoteResult | C-50 / B5 |
| POST /quotes/{quoteId}/approve | `confirm_expired`, `reference_amount`, `schedule` → QuoteResult | S-40 / B7 |
| POST /quotes/{quoteId}/void-approval | `approval_id`, `reason` → QuoteResult | C-51 / B8 |
| GET /public/quotes/... | — | **No lo consume la SPA**: es el enlace que recibe {el cliente} |

| Recurso de otras specs | Uso |
|---|---|
| GET /projects/{projectId} (004) | Cabecera, `revision` (para `expected_project_revision`), `currency`, `origin`, `estimated_delivery_date`, `archived`, `customer` |
| GET /stages (002) y C-21 (004) | “Cambiar etapa” después de aprobar |
| GET /catalog-items (002) | C-45; sin búsqueda en el contrato: se filtra en el cliente sobre la lista activa |
| Esquemas `ScheduleAmountInput`/`SchedulePercentInput` (004) | Filas de C-52 |

Ejemplo de tipos del PUT (el valor es el tipo):

```json
{
  "request_id": "UUID string",
  "expected_revision": "integer",
  "title": "string (1..120)",
  "validity_days": "integer (1..365)",
  "terms": "string (0..2000) | null",
  "observations": "string (0..2000) | null",
  "discount": "null | { kind: 'percent', basis_points: 0..10000 } | { kind: 'amount', amount: Money }",
  "vat": "{ kind: 'none' } | { kind: 'rate', basis_points: 0 | 1050 | 2100 }",
  "items": "[{ id?, catalog_item_id?, description, unit, unit_label?, quantity: 'decimal string', width_m?, height_m?, length_m?, unit_price: Money }] (0..50)",
  "payment_terms": "[{ description?, basis_points, due_kind: 'fixed_date' | 'approval_offset' | 'delivery_offset', due_date | offset_days }] (0..60, suma 10000)"
}
```

**Frontera sensible**: ambos roles ven precios propios; ningún costo, margen ni caja. El enlace de `share` es una **capacidad de lectura** (quien lo tiene descarga el PDF): se muestra al usuario y se copia por su acción, pero no se guarda ni se registra (INV-F5).

## 13. Estrategia de errores

Contextos nuevos: `quote`, `quoteCreate`, `quoteReplace`, `quoteDuplicate`, `quoteDiscard`, `quoteCancel`, `quotePreview`, `quoteSend`, `quoteShare`, `quoteRevoke`, `quoteApprove`, `quoteVoidApproval`. Sin parsear `detail` (H-F1).

| Situación | Texto propuesto / acción | Conservación y foco |
|---|---|---|
| Lectura falla | “No pudimos cargar esta información.” · Reintentar | ErrorState local; la ficha {del proyecto} no se desmonta |
| 404 {presupuesto} | “No encontramos {este presupuesto}.” · Volver a {los presupuestos} | Descartar caché |
| 422 del PUT | Por campo: `items.N.campo` a la tarjeta del ítem N **del pedido congelado** (se bloquea reordenar mientras se envía); resumen enlazado | Abrir el ítem con error; foco al resumen |
| 413 del PUT | “El {presupuesto} tiene demasiado texto para guardarlo de una vez. Acortá descripciones o condiciones.” | Borrador intacto |
| 409 guardar borrador | “No pudimos guardar. Puede que {el presupuesto} ya no sea un borrador, que lo haya cambiado otra persona o que {el proyecto} esté {archivado/archivada:proyecto}.” · Actualizar datos para revisar | Borrador intacto; comparar/descartar explícito (004 §11.4) |
| 409 enviar | “No pudimos enviar {el presupuesto}. Revisá que {el proyecto} y {el cliente} sigan activos y que no haya cambiado nada desde que lo abriste.” · Actualizar | Sin reenvío |
| 409 duplicar | “No pudimos duplicar {el presupuesto}. Revisá que {el proyecto} siga activo.” | Sin reenvío |
| 409 descartar/cancelar/revocar | “No pudimos completar esta acción. Revisá el estado {del presupuesto}.” · Actualizar | Motivo intacto |
| 409 compartir | “El enlace de {este presupuesto} ya no está activo.” | Ofrecer Descargar si `download_pdf` |
| 409 aprobar | “No pudimos aprobar {el presupuesto}. Puede que haya cambiado {el proyecto}, que ya haya otro aprobado o que la aprobación todavía no esté disponible.” · Actualizar | Plan y referencia intactos |
| 409 anular aprobación | “No pudimos anular la aprobación. Si hay cobros imputados o ajustes vigentes en {el proyecto}, primero anulalos (y volvé a cargar los cobros a cuenta o en otro {proyecto} si corresponde).” | Motivo intacto; enlace a la sección Comercial |
| 422 aprobar | Errores por campo del plan (`schedule.items.N.*`) a su fila de C-52 | Igual |
| Vista previa 409/422 | “Para la vista previa, {el presupuesto} necesita al menos un ítem y un total mayor que cero, y los cambios guardados.” | Sin descarga |
| Red/503 tras enviar un comando | “No pudimos confirmar si se guardó.” · Reintentar el mismo envío / Revisar {el presupuesto} | Mismo `request_id` y cuerpo |
| PDF ausente (503 en descarga) | “No pudimos descargar el PDF. Probá de nuevo en un rato.” | Sin regenerar |

## 14. Pantallas y matriz de estados

### 14.1 Sección {Presupuestos} de S-26 (C-42, C-43)

```text
{Presupuestos}                          [ + {Nuevo/Nueva:presupuesto} ]
Estado: [ Todos | Borradores | {Enviados/Enviadas:presupuesto} | ... ]
[ PR-0003 · Ventanas planta alta         {Enviado}   ]
[ Total ARS 1.234.567,89 · Vence el 15/01/2027        ]
[ PR-0002 · Alternativa con DVH          Borrador    ]
[ Total ARS 1.500.000,00 · Sin enviar                 ]
[ PR-0001 · Primera versión  {Cancelado} · Motivo...  ]
[ Ver más                                              ]
```

Cada fila: enlace en número y título a S-38, estado como insignia con texto, total con moneda (`totals.total`), y según estado: “Vence el {valid_until}” o “Venció el {fecha}”, “{Aprobado/Aprobada:presupuesto} el {fecha}”, “Ya no se puede aprobar: cambió la moneda”. Sin descripciones de ítems en la fila. Filtro por estado como lista de enlaces con `aria-current` (el contrato acepta un solo estado). Orden del servidor (número descendente). Ver más de a 20.

C-43: FormDialog con **Título** (1–120). Ayuda: “Se crea vacío, en {la moneda} {del proyecto} ({moneda}), con la validez y las condiciones de Ajustes.”. 201 → replace a S-39. Sin `capabilities` de lista para crear: el botón aparece con `quotes.manage` y {proyecto} activo; el servidor decide (H-F4).

| Estado | Qué se ve |
|---|---|
| Primera carga | 3 skeletons “Cargando {presupuestos}” |
| Vacío sin filtro | “Todavía no hay {presupuestos} para {este proyecto}.” · {Nuevo/Nueva:presupuesto} |
| Vacío filtrado | “No hay {presupuestos} con este estado.” · Ver todos |
| Archivado | Lista de solo consulta, sin “Nuevo” |
| Error / Ver más | Como 004 §14.1 |

### 14.2 S-38 Ficha {del presupuesto}

```text
[ ← {Proyecto} P-0012 ]
PR-0003 · Ventanas planta alta
{Enviado} el 01/01/2027 · Vence el 15/01/2027 · Enlace activo
[ Aviso: invalidado por moneda / archivado / aprobado ]
Totales                     (C-46)
  Subtotal 1.300.000,00 · Descuento −65.000,00 · Neto 1.235.000,00
  IVA 21 % 259.350,00 · Total ARS 1.494.350,00
Ítems (5)
  1. Ventana corrediza · 2 × 1,50 m × 1,20 m = 3,60 m² · 120.000,00/m² · 432.000,00
  ...
Condiciones · Observaciones · Condiciones de pago
[ Compartir ]  [ Descargar PDF ]  [ Duplicar ]
[ Aprobar ]                                   (capacidad)
[ Descartar ] [ Cancelar ] [ Revocar enlace ]   (capacidad)
```

El h1 es número + título; `document.title` “{número} · {proyecto} · {empresa}”. Debajo, el estado con fechas y el estado del enlace. Avisos persistentes según corresponda (invalidado, archivado, aprobado con fecha y referencia, último retiro con su motivo de `last_retirement`). Borrador: “Editar” como acción primaria, “Vista previa” y “Enviar”. Ítems: lista ordenada, cada uno con la cuenta legible de cómo se llega al subtotal (“2 × 1,50 m × 1,20 m = 3,60 m²”), formateada desde los decimales del servidor sin recalcular el subtotal. Condiciones de pago: “50 % · seña · al aprobar”, “50 % · contra entrega · 0 días desde la entrega”, “30 % · fecha fija 10/02/2027”.

Después de aprobar: aviso “{Aprobado/Aprobada:presupuesto} el {fecha}. Se registró la deuda de {el cliente} y {el plan de cobros} si lo cargaste.” y acción secundaria **“Cambiar etapa {del proyecto}”** que abre C-21 de 004 con la etapa siguiente por posición preseleccionada (Historia 4.7). La sección Comercial de 004 muestra el resultado financiero; esta ficha no muestra saldos.

| Estado | Qué se ve |
|---|---|
| Primera carga | Skeleton “Cargando {presupuesto}” |
| Refetch | Contenido marcado; acciones que necesitan revisión esperan |
| Error | ErrorState; 404 neutro |
| Success | Según estado y capacidades |

### 14.3 S-39 Editor del borrador (Historia 1 y 2, P-3 B, P-4 A)

```text
[ ← PR-0003 ]                                   Sin guardar
Editar {presupuesto} PR-0003
[ Título *                                      ]
Ítems (3 de 50)
┌ 1. Ventana corrediza                          ┐
│ 2 × 1,50 m × 1,20 m = 3,60 m²                 │
│ 120.000,00 por m² · Subtotal 432.000,00       │
│ [ Editar ] [ Subir ] [ Bajar ] [ Quitar ]     │
└───────────────────────────────────────────────┘
[ + Agregar ítem ]
Descuento  ( ) Sin descuento ( ) Porcentaje ( ) Importe   [ 5 % ]
IVA        ( ) Sin IVA ( ) 0 % ( ) 10,5 % ( ) 21 %
Totales (C-46)               Total ARS 1.494.350,00
Validez [ 15 ] días
Condiciones (texto)   Observaciones
Condiciones de pago (C-48)   [ + Agregar condición ]
[ Guardar ] [ Vista previa ] [ Enviar… ]  [ Salir ]
```

- **Ítems como tarjetas**, en orden, con “Subir”/“Bajar” (sin arrastre). “Agregar ítem” abre C-44; “Editar” también. “Quitar” saca la tarjeta del borrador local sin confirmación (se recupera con “Salir” sin guardar) y entrega el foco a la tarjeta siguiente, la anterior o “Agregar ítem”.
- **Totales en vivo** con `calc.ts` (§16.3), sin indicador de “estimado”: es la misma regla. Junto a “Guardar”, “Sin guardar” cuando hay cambios. Al guardar, los totales y subtotales vuelven del servidor.
- **Guardar** envía el PUT completo con `expected_revision` y un `request_id` nuevo; el editor queda abierto (DD-F3) y anuncia “Guardaste los cambios.”. Sin autoguardado.
- **Vista previa** exige estar guardado: con cambios, el botón dice “Guardar y ver vista previa” (guarda y después pide el PDF). Descarga el PDF como 004 (DD-F5).
- **Enviar…** desde el editor guarda primero si hace falta y abre la confirmación de C-49.
- Avisos previos, sin pedido: sin ítems o total cero → “Para enviar, agregá al menos un ítem con total mayor que cero.”; cuerpo estimado > 65.536 bytes → texto de 413 (NFR-F8).
- Salir con cambios: guard “Tenés cambios sin guardar. ¿Salir igual?”.
- Validez 1–365 días. Condiciones y Observaciones 0–2.000, texto plano.

| Estado | Qué se ve |
|---|---|
| Carga | Skeleton; no se muestra un formulario con datos parciales |
| No es borrador / sin `edit` | Aviso “Solo se editan los borradores. Para cambiar {este presupuesto}, duplicalo.” con Duplicar si hay capacidad |
| Envío | “Guardando…”, controles congelados, sin reordenar |
| Error | §13 sin perder el borrador |
| Success | Totales del servidor, “Guardado”, revisión nueva |

### 14.4 C-44 Ítem y C-45 Catálogo

FormDialog “Agregar ítem” / “Editar ítem”, con dos caminos arriba: **Desde el catálogo** (C-45) o **Ítem libre**. Campos: Descripción (1–500), Unidad (radios: Unidad, m², Metro lineal, Hora, Otra + “Nombre de la unidad” 1–20), Cantidad (C-53), y según unidad Ancho y Alto en metros o Largo en metros, Precio unitario en la moneda {del presupuesto}. Debajo, en vivo: “3,60 m² × 120.000,00 = 432.000,00” o “Subtotal 432.000,00”. Cambiar de unidad conserva cantidad y precio y limpia medidas que ya no aplican.

**C-45**: lista de ítems activos del catálogo con búsqueda local por nombre (300 ms); cada opción muestra nombre, unidad y precio de referencia o “A cotizar”. Al elegir, copia descripción, unidad, etiqueta y precio si está en la misma moneda. Si el precio está **en otra moneda**: “El precio de referencia es USD 100,00. Para usarlo en ARS, indicá el tipo de cambio o escribí el precio final.” con un campo transitorio “Tipo de cambio (no se guarda)” que calcula el precio con BigInt y mitad hacia arriba; el resultado se copia a “Precio unitario”, editable. Solo se envía el precio final (BR-F6). Sin precio: “Escribí el precio final.”.

### 14.5 C-46 Totales, C-47 Descuento e IVA

C-46 es una lista de definiciones: Subtotal; Descuento (si hay) con su porcentaje; Neto (si hay IVA); IVA con alícuota (si no es “Sin IVA”); **Total** destacado con moneda. “Sin IVA” muestra solo Total, como el PDF. Descuento por porcentaje con hasta dos decimales (0,01 % = 1 punto base, 0–100 %); por importe en la moneda {del presupuesto}; si supera el subtotal: “El descuento no puede superar el subtotal.” antes de guardar.

### 14.6 C-48 Condiciones de pago (P-4 A)

Lista opcional de hasta 60 filas: Descripción (0–120), Porcentaje, Vencimiento con tres opciones: **Fecha fija** (fecha), **Días desde la aprobación** (0–3.650), **Días desde la entrega** (0–3.650). Resumen “Suman 100 %” o “Suman 80 %: tienen que sumar 100 %” en vivo. Sin filas, no hay condiciones (lista vacía). Ayuda: “Sirven para precargar {el plan de cobros} al aprobar. No crean cuotas antes.” Fila con “Quitar” y foco como en ítems.

### 14.7 C-49 Enviar y compartir (Historia 3, P-5 A)

**Confirmación** (ConfirmDialog): “¿Enviar {el presupuesto} PR-0003?” / “Se genera el PDF definitivo y un enlace para compartir. Desde el primer envío, {el cliente} {del proyecto} queda {fijo/fija:cliente}. Después no se puede editar: para cambiarlo, se duplica.” · **Enviar** / Cancelar. Pendiente: “Generando el PDF…”. Congela `request_id` y revisiones.

**Después del 200** (en S-38, sección “Compartir” que recibe el foco):

```text
{Enviado/Enviada:presupuesto} el 01/01/2027 · Vence el 15/01/2027
[ Enviar por WhatsApp ]   (si whatsapp_url)
[ Enviar por correo ]     (si email_url)
[ Copiar enlace ]  [ Descargar PDF ]
Abrir WhatsApp o el correo no confirma que {el cliente} lo recibió.
```

“Enviar por WhatsApp” y “Enviar por correo” son **enlaces** (`<a>`) a las URL que arma el servidor, abiertos por el toque de la persona (nunca automáticos); WhatsApp en pestaña nueva con `rel="noopener noreferrer"`. Sin teléfono: “{El cliente} no tiene un teléfono principal para WhatsApp. Podés copiar el enlace.”; igual para correo. **Copiar enlace** usa el portapapeles y confirma “Enlace copiado.”; si falla, muestra el enlace en un campo de solo lectura seleccionado para copiar a mano. **Descargar PDF** descarga la copia emitida por la API autenticada (`no-store`). El mismo bloque aparece en S-38 cada vez que `share` es true. Con enlace revocado: “El enlace de {este presupuesto} está revocado. Para compartir otra propuesta, duplicalo.” y solo Descargar.

### 14.8 C-50 Descartar, cancelar, revocar

| Acción | Diálogo | Motivo | Ayuda |
|---|---|---|---|
| Descartar | “¿Descartar {este presupuesto}?” | Opcional en borrador; obligatorio si ya se envió | “Queda como alternativa no elegida. Si tiene enlace, se revoca. No se puede volver atrás: para usarlo otra vez, duplicalo.” |
| Cancelar | “¿Cancelar {este presupuesto}?” | Obligatorio (“Causa”) | “Es para corregir un error, por ejemplo {un cliente} equivocado. Se revoca el enlace. No libera {al cliente} {del proyecto}.” |
| Revocar enlace | “¿Revocar el enlace?” | Obligatorio | “Nadie más puede abrir el PDF con ese enlace. No se puede reactivar y no recupera copias ya descargadas.” |

FormDialog con motivo 1–2.000 cuando corresponde, botón destructivo con el verbo, pendiente con gerundio. Éxito: toast “Descartaste {el presupuesto}.” / “Cancelaste {el presupuesto}.” / “Revocaste el enlace.”; foco al aviso de estado de S-38.

### 14.9 S-40 Aprobar (Historia 4, P-4 A, PA-1 A, PA-2 A)

Solo con `capabilities.approve`. Pantalla, no diálogo: el plan puede tener hasta 60 filas.

```text
[ ← PR-0003 ]
Aprobar {presupuesto} PR-0003
Total ARS 1.494.350,00 · Fecha de aprobación: hoy (02/01/2027)
Al aprobar: queda {aprobado/aprobada:presupuesto}, se descartan las demás alternativas
activas y se registra la deuda de {el cliente} por el total.
[ ] Confirmo aprobar aunque venció el 15/12/2026        (solo si vencido)
Equivalente de referencia (opcional, no genera movimientos)
[ USD   1.000,00 ]
Plan de cobros (opcional)   ( ) No cargar ahora ( ) Cargar
  C-52 con filas precargadas desde las condiciones de pago
[ Aprobar ] [ Cancelar ]
```

- **Referencia**: en la otra moneda (ARS↔USD), positiva, opcional; ayuda “Es informativa: no se usa para calcular cobros.”.
- **Plan**: “No cargar ahora” conserva el plan anterior si lo hay (contrato: omitir conserva). “Cargar” muestra C-52 precargado desde `payment_terms`: fecha fija → esa fecha; desde la aprobación → hoy + días; desde la entrega → `estimated_delivery_date` + días, o la fila queda **sin fecha** con “Indicá la fecha: {el proyecto} no tiene entrega estimada.”. Porcentajes como porcentajes. Todas las fechas editables. Fechas calculadas como texto de calendario, sin `Date` local que corra el día.
- **Aprobar** congela todo con `request_id`; 200 → replace a S-38 con toast “Aprobaste {el presupuesto}.” y el aviso de §14.2. Warning `schedule_difference` → aviso persistente “Las cuotas no suman exactamente el total por redondeo de centavos.”.
- Si la capacidad cambia a false al releer (por ejemplo otra persona aprobó otra alternativa): aviso y vuelta a S-38.

### 14.10 C-51 Anular aprobación (P-4 A)

FormDialog “¿Anular la aprobación?” / “Se anula entera la deuda registrada por {este presupuesto} y se retira {el plan de cobros} vigente (sus versiones se conservan). {El presupuesto} vuelve a {enviado/enviada:presupuesto} o {vencido/vencida:presupuesto}. No se puede si hay cobros imputados o ajustes vigentes en {el proyecto}.” Motivo obligatorio. Envía `approval_id` de `quote.approval.id`. 409 con el texto de §13 y enlace a la sección Comercial. Éxito: toast “Anulaste la aprobación.” y foco al aviso de estado.

### 14.11 C-52 Editor de filas de cuotas (compartido con 004 S-29)

Filas de 1 a 60: Descripción opcional, Fecha (requerida), y **Importe** o **Porcentaje** según el modo del plan (un modo por plan, como en 004 S-29). Resumen “Suman ARS X de Y” o “Suman 100 %”. Agregar/Quitar con foco como C-48. Es presentación pura; S-40 y S-29 de 004 lo controlan con RHF. Este documento define su contrato (§16.2); 004 lo adopta en su F8.

## 15. Secuencias

```mermaid
sequenceDiagram
    actor U as Usuario
    participant E as S-39 Editor
    participant Q as S-38 Ficha
    participant API as API presupuestos
    U->>E: Arma ítems y ve el total
    U->>E: Guardar
    E->>API: PUT quote con request_id y revisión
    alt 422 o 409 o 413
        API-->>E: Problem
        Note over E: Borrador intacto y errores en sus ítems
    else 200
        API-->>E: QuoteResult con totales del servidor
        Note over E: Guardado y totales del servidor
    end
    U->>E: Enviar
    Note over E: Confirmación avisa cliente fijo
    E->>API: POST send con request_id y revisiones
    alt red o 503
        API--xE: sin confirmación
        Note over E: No pudimos confirmar y Reintentar el mismo envío
    else 200
        API-->>E: QuoteResult enviado
        E->>Q: replace a la ficha con foco en Compartir
        Q->>API: GET share
        API-->>Q: Enlaces de WhatsApp correo y PDF
        U->>Q: Toca Enviar por WhatsApp
        Note over Q: Se abre wa.me sin confirmar entrega
    end
```

```mermaid
sequenceDiagram
    actor A as Administrador
    participant P as S-40 Aprobar
    participant API as API presupuestos
    A->>P: Revisa total y precarga de cuotas
    A->>P: Aprobar
    P->>API: POST approve con plan y referencia
    alt 409
        API-->>P: invalid_state
        Note over P: Texto neutro y Actualizar sin perder el plan
    else 422
        API-->>P: Errores del plan
        Note over P: Error en su fila de cuota
    else 200
        API-->>P: QuoteResult aprobado
        Note over P: Replace a la ficha y oferta de Cambiar etapa
    end
```

## 16. Contratos de componentes y funciones

### 16.1 Inventario

| ID | Componente | Frontera |
|---|---|---|
| C-42 | `QuoteSummaryList` (components/) | Presentación por props para la ficha de 004 |
| C-43 | `QuoteCreateDialog` | FormDialog; contenedor en la ficha |
| C-44 / C-45 | `QuoteItemDialog` / `CatalogItemPicker` | Presentación; la página posee el `useFieldArray` |
| C-46 | `QuoteTotals` | Presentación pura |
| C-47 | `QuoteDiscountVatFields` | Controlado por RHF |
| C-48 | `PaymentTermsEditor` | Controlado por RHF |
| C-49 | `QuoteShareActions` | Presentación; la página lee `share` |
| C-50 / C-51 | `QuoteRetireDialog` / `QuoteVoidApprovalDialog` | FormDialog con motivo |
| C-52 | `ScheduleRowsEditor` (components/) | Compartido con 004 S-29 |
| C-53 | `DecimalField` | Presentación sobre `parseQuoteDecimal` |

### 16.2 Props principales

```ts
export interface QuoteSummaryRow {
  id: string
  href: string
  title: string // "PR-0003 · Ventanas planta alta"
  statusText: string // ya resuelto con terminología y género
  totalText: string
  dateText: string | null // "Vence el 15/01/2027"
  noteText: string | null // invalidado, motivo de retiro
}

export interface QuoteItemDialogProps {
  open: boolean
  mode: 'add' | 'edit'
  currency: Currency
  value: QuoteItemDraft | null
  catalog: ReadState<readonly CatalogOption[]>
  subtotalText: string | null // calculado por la página con calc.ts
  errors: Partial<Record<keyof QuoteItemDraft, string>>
  onChange: (next: QuoteItemDraft) => void
  onSubmit: () => void
  onOpenChange: (open: boolean) => void
  returnFocusRef: React.RefObject<HTMLElement | null>
}

export interface QuoteShareActionsProps {
  status: 'ready' | 'loading' | 'error' | 'revoked'
  whatsappHref: string | null
  emailHref: string | null
  onCopy: () => Promise<'copied' | 'manual'>
  manualLink: string | null // solo si el portapapeles falló
  onDownload: () => void
  downloading: boolean
}

export interface ScheduleRowsEditorProps {
  mode: 'amount' | 'percentage'
  currency: Currency
  rows: readonly { key: string; description: string; dueDate: string; value: string; missingDateHint: string | null; error: string | null }[]
  summaryText: string
  maxRows: 60
  onModeChange: (mode: 'amount' | 'percentage') => void
  onAdd: (trigger: HTMLElement) => void
  onRemove: (key: string, trigger: HTMLElement) => void
  onRowChange: (key: string, patch: Partial<{ description: string; dueDate: string; value: string }>) => void
}
```

### 16.3 Funciones puras (`features/quotes/calc.ts`)

```ts
/** "1,5" o "1.50" → "1.50" (canónico) o un problema; sin float. Escala 100, 0,01..1.000.000. */
export function parseQuoteDecimal(text: string): { ok: true; value: QuoteDecimalString; scaled: bigint } | { ok: false; reason: 'empty' | 'format' | 'zero' | 'too_large' | 'too_many_decimals' }
/** DD-4 del plan: base escalada × precio, redondeo mitad hacia arriba una vez por ítem. */
export function itemSubtotalCents(item: QuoteItemDraft): bigint | null
/** Subtotal = suma de ítems redondeados; descuento; neto; IVA una vez sobre el neto; total. */
export function quoteTotals(items: readonly QuoteItemDraft[], discount: DiscountDraft, vat: VatDraft): { subtotal: bigint; discount: bigint; net: bigint; vat: bigint; total: bigint; overflow: boolean }
/** C-45: precio de referencia × tipo transitorio → centavos de la moneda del presupuesto. */
export function convertReferencePrice(referenceCents: number, rateText: string): number | null
/** S-40: fechas concretas desde las condiciones; null si falta la entrega. */
export function preloadSchedule(terms: readonly QuotePaymentTerm[], today: string, delivery: string | null): readonly { description: string | null; dueDate: string | null; basisPoints: number }[]
/** NFR-F8: tamaño en bytes UTF-8 del cuerpo que se enviaría. */
export function replaceBodyBytes(body: QuoteReplace): number
```

`quoteTotals` reproduce exactamente DD-4: denominador 100 (unidad/hora/otra), 10.000 (lineal) y 1.000.000 (m²); descuento por porcentaje `round(subtotal × bp / 10000)`; IVA `round(neto × bp / 10000)`; redondeo mitad hacia arriba con BigInt. Los vectores de prueba son los mismos casos de B201/B202 del backend (DD-F2).

## 17. Formularios y validación

La validación del cliente es UX; el servidor es la autoridad y recalcula todo.

| Campo | Cliente | Servidor además |
|---|---|---|
| Título | 1–120 code points | — |
| Descripción de ítem | 1–500 | — |
| Unidad / etiqueta | Enum; “Otra” exige 1–20 | Coherencia con medidas |
| Cantidad, ancho, alto, largo | `parseQuoteDecimal`: > 0, ≤ 1.000.000, ≤ 2 decimales; acepta coma o punto, envía punto | Rango y overflow (422) |
| Precio unitario | `parseMoneyInput` ≥ 0 | Moneda {del presupuesto} |
| Ítems | 0–50 en borrador; ≥ 1 y total > 0 para enviar | Igual |
| Descuento | % 0–100 con 2 decimales o importe ≤ subtotal | Igual |
| IVA | Uno de cuatro | Igual |
| Validez | Entero 1–365 | — |
| Condiciones / observaciones | 0–2.000 | — |
| Condiciones de pago | 0–60; % > 0; suma 100 %; días 0–3.650 | Igual |
| Cuerpo completo | ≤ 65.536 bytes UTF-8 | 413 |
| Motivos | 1–2.000 | — |
| Referencia de aprobación | Positiva, la otra moneda | — |
| Cuotas | 1–60, fecha requerida, importe > 0 o % 0,01–100 | Materialización y redondeo de 004 |

## 18. Accesibilidad (WCAG 2.2 AA)

Rigen §18 de 001 a 004. Propios de 005:

| Tema | Comportamiento | Criterio |
|---|---|---|
| Tarjetas de ítem | Lista ordenada; nombre accesible de cada botón con el número y la descripción (“Subir ítem 2, Ventana corrediza”); Subir/Bajar mueven el foco con la tarjeta y anuncian la nueva posición una vez | 2.4.6, 4.1.3 |
| Totales en vivo | Región con `aria-live="polite"` que anuncia solo el Total, al salir de un campo, no por tecla | 4.1.3 |
| Unidad y medidas | `fieldset`/`legend`; al cambiar de unidad, los campos que aparecen quedan después en el orden de lectura | 1.3.2 |
| Decimales | `inputmode="decimal"`; error textual “Usá hasta dos decimales.” | 3.3.1 |
| Estados | Insignia con texto; nunca solo color | 1.4.1 |
| Compartir | Enlaces con nombre explícito; aviso de “no confirma entrega” en texto visible | 2.4.4 |
| Enlace copiado | Confirmación en LiveRegion; el campo manual tiene label | 4.1.3 |
| Aprobar | La casilla de vencido es requisito del botón, con error asociado si falta | 3.3.2 |

## 19. Sistema visual y responsive

Tokens existentes. Estado con `badge` y texto; aprobado con `success`, vencido/invalidado con `warning`, cancelado/descartado con `muted`. Totales con `tabular-nums`. A 320–639 px, tarjetas de ítem y botones que envuelven; desde 1024 px, el editor puede mostrar los totales en una columna lateral fija dentro del ancho normal (sin variante ancha del shell).

## 20. Estructura prevista de carpetas

```text
web/src/
  api/
    generated/005.ts           derivado
    quotes.ts                  lista por proyecto, compartida con la ficha de 004
    catalog.ts                 lectura de catálogo extraída de configuration
    quoteDocuments.ts          descarga de PDF (vista previa y emitido) con no-store
  components/
    QuoteSummaryList.tsx       C-42
    ScheduleRowsEditor.tsx     C-52, compartido con 004 S-29
  features/quotes/
    QuotePage.tsx              S-38
    QuoteEditPage.tsx          S-39
    QuoteApprovePage.tsx       S-40
    api.ts                     queries y comandos
    calc.ts                    totales, decimales, conversión, precarga (puras)
    labels.ts                  estados y textos con marcadores
    components/                C-43 a C-51, C-53
  features/projects/ProjectPage.tsx   suma section=quotes
web/e2e/
  quotes-draft.spec.ts         armar, guardar, vista previa
  quotes-send.spec.ts          enviar, compartir, descargar, revocar
  quotes-approval.spec.ts      dependiente de 007 y 004 F7/F8 reales
```

## 21. Performance

El editor recalcula totales en cada cambio de un campo de ítem: con 50 ítems son 50 multiplicaciones BigInt, despreciable; se mide igual (NFR-F3) y se memoiza por ítem solo si el perfil lo pide. La sección de la ficha no carga el chunk del editor; se precarga al mostrar “Editar”. Los PDF se piden solo por acción explícita.

## 22. Decisiones locales (DD-F)

| ID | Decisión y fundamento | Alternativa descartada / costo |
|---|---|---|
| DD-F1 | Presupuestos dentro de la ficha {del proyecto} (sección y rutas anidadas); el contrato no tiene lista global | Destino propio “{Presupuestos}”: no hay endpoint para listarlos todos y sumaría un sexto destino. Costo: para ver un {presupuesto} hay que entrar al {proyecto} |
| DD-F2 | Totales en vivo con la misma regla entera del servidor, sin rotularlos como estimados; vectores de prueba compartidos con el backend | Esperar al servidor para ver totales: inutilizable en la obra. Rotular “estimado”: genera duda sobre una cuenta que debe coincidir. Costo: mantener dos implementaciones de DD-4 sincronizadas por tests |
| DD-F3 | Guardar no sale del editor; se sale con “Salir” o al enviar | Salir al guardar: obliga a volver a entrar para seguir. Costo: hay que tocar “Salir” |
| DD-F4 | Ítems en tarjetas con diálogo de edición, no tabla editable en línea | Tabla en línea: ilegible a 320 px y difícil con teclado. Costo: un toque para editar |
| DD-F5 | PDF (vista previa y emitido) se descarga, como los PDF de 004 | Visor embebido o pestaña con Blob: otro patrón para lo mismo. Costo: depende del visor del sistema |
| DD-F6 | Compartir con enlaces a las URL que arma el servidor, abiertas por el toque | Abrir WhatsApp automáticamente tras enviar: el navegador lo bloquea y sorprende. Costo: un toque más |
| DD-F7 | Aprobar en pantalla propia (S-40) | Diálogo: 60 filas de cuotas no entran bien en un modal en el celular. Costo: una navegación |
| DD-F8 | Acciones por `capabilities`, explicaciones solo con datos ya leídos (`origin`, `archived`, `invalidated_at`) | Pedir algo para averiguar por qué no se puede: no existe ese dato (H-F3). Costo: un caso queda sin explicación precisa |
| DD-F9 | Mutaciones de {presupuesto} en el scope `project:{id}` de 004 | Scope propio: un cambio de moneda o etapa podría cruzarse con un envío y dar 409 evitables. Costo: se serializan con las del {proyecto} |
| DD-F10 | El editor de cuotas C-52 se define aquí y se comparte con 004 S-29 | Dos editores: divergen en reglas de fechas y porcentajes. Costo: 004 F8 adopta este contrato |

## 23. Plan de pruebas de frontend (borrador de tasks.md §Frontend)

| Fase | Depende de | Objetivo | Casos Red principales |
|---|---|---|---|
| F1 | B1 | Sección en S-26, C-42, C-43, S-38 lectura, C-46 | Lista por estado; vacío y archivado; crear con título → editor; terminología Cotización (f.) |
| F2 | B2 | S-39, C-44, C-45, C-47, C-48, C-53, `calc.ts` | Vectores de DD-4 (m², lineal, unidad; descuento %, importe; IVA none/0/1050/2100); 2 decimales; coma y punto; conversión de catálogo no enviada; 50 ítems; 413 previo; 409 conserva borrador; `items.N` en su tarjeta |
| F3 | B3 | Duplicar, descartar, cancelar | Duplicar en otra moneda muestra el aviso de revisar precios; descartar borrador sin motivo y enviado con motivo; cancelar con causa |
| F4 | B4 | Vista previa | Con cambios pide guardar; descarga `no-store`; 409/422 explicados |
| F5 | B5 | Enviar, compartir, descargar, revocar | Confirmación con cliente fijo; incierto con mismo `request_id`; WhatsApp/correo como enlaces; sin teléfono; copiar con y sin portapapeles; revocado; enlace ausente de URL/storage/consola |
| F6 | B7 + 007 + 004 F7/F8 reales | S-40, C-52 | Vencido exige casilla; invalidado no ofrece aprobar; `origin` ongoing explica PA-1; precarga con entrega ausente pide fecha; `schedule_difference`; Cambiar etapa después |
| F7 | B8 + delta 004 F8 | C-51 | 409 explica cobros/ajustes sin afirmar cuál; vuelve a enviado o vencido |
| F8 | F1–F7 | Verificación | axe, 320 px con 50 ítems, SC-001 en celular real, privacidad |

## 24. Decisiones del usuario (P-F) — pendientes

| ID | Pregunta | Opción propuesta (default) | Alternativas / costo |
|---|---|---|---|
| **P-F1** | ¿Dónde se ven los {presupuestos}? | **A**: Sección dentro de la ficha {del proyecto} (DD-F1) | B: un destino propio con lista global (requiere endpoint nuevo en 005). A no agrega destinos |
| **P-F2** | ¿Cómo se editan los ítems en el celular? | **A**: Tarjetas con diálogo por ítem (DD-F4) | B: tabla en línea con desplazamiento horizontal. A cumple 320 px sin scroll horizontal |
| **P-F3** | Después de enviar, ¿qué se abre? | **A**: La ficha con el bloque Compartir enfocado; WhatsApp/correo se abren al tocarlos (DD-F6) | B: abrir WhatsApp solo, sin otro toque. El navegador suele bloquearlo |

## 25. Huecos y preguntas (para backend)

| ID | Evidencia y pregunta | Supuesto operativo | ¿Qué bloquea? |
|---|---|---|---|
| H-F1 | Un solo `409 invalid_state` (QuoteConflict) para revisión, archivo, transición, fuente existente, cobros o ajustes vigentes y capacidad ausente. El plan §10 dice que “los mensajes de 409 por guarda dicen qué hay que corregir”, pero esa información estaría en `detail`, que la UI no usa como discriminador | Textos neutros que nombran las causas posibles (§13) | No bloquea; impide decir exactamente “hay cobros” o “hay ajustes” |
| H-F2 | La lista de {presupuestos} devuelve el agregado completo con hasta 50 ítems cada uno; con 20 por página puede ser pesado en celular | Se acepta; se mide en F8 | No bloquea |
| H-F3 | `capabilities.approve=false` no distingue “sin permiso”, “proveedores no instalados”, “{proyecto} en curso” ni “estado no aprobable”. Los permisos `quotes.approve`, `quotes.cancel` y `quotes.links.revoke` todavía no están en el enum de 001 | Se explica lo que se puede con datos ya leídos (DD-F8); el resto queda sin explicación | No bloquea; para mostrar “todavía no disponible” al Administrador hace falta el permiso en `/me` |
| H-F4 | No hay capacidad para **crear** un {presupuesto} (no existe recurso antes) | “{Nuevo/Nueva:presupuesto}” con `quotes.manage` y {proyecto} activo; decide el servidor | No bloquea |
| H-F5 | `QuoteDocumentMetadata` trae `customer_id` pero no el nombre {del cliente} al emitir | La ficha muestra {el cliente} actual {del proyecto}, no el del documento | No bloquea; si el nombre cambió, la ficha no muestra el emitido |
| H-F6 | `GET /catalog-items` no tiene búsqueda ni paginación | Filtro local sobre la lista activa | No bloquea mientras el catálogo sea chico |
| H-F7 | `last_retirement.actor_user_id` es un id, sin nombre | Se muestra “por un usuario de la empresa” hasta tener el nombre | No bloquea |
| H-F8 | El editor de cuotas de 004 (S-29, F8) no está implementado; S-40 depende de un componente compartido que define este documento | C-52 definido aquí; 004 F8 lo adopta | Coordinación con 004 F8 |

**Contradicciones entre specs**: no se encontró ninguna que vuelva imposible la UI. Dos tensiones para revisar: (1) H-F1 frente al plan §10, que promete mensajes de guarda precisos que la UI no puede leer sin parsear `detail`; (2) la Historia 3.5 dice “el cliente de correo con el PDF adjunto o su enlace” y P-5 A fija solo el enlace: se diseña con P-5 A.

## 26. Riesgos

| Riesgo | Mitigación |
|---|---|
| Totales locales distintos de los del servidor | Vectores compartidos (DD-F2); al guardar mandan los del servidor; diferencia = defecto de prueba |
| El enlace público se filtra por la UI | No en URL/storage/consola, `gcTime: 0`, canarios |
| Confundir descartar con cancelar | Textos y ayudas distintas en C-50 |
| Pensar que “Enviar” mandó el WhatsApp | Texto fijo en el bloque Compartir |
| Aprobación anunciada antes de tener proveedores | Solo con `capabilities.approve`; F6 depende de 007 y 004 F7/F8 reales |

## 27. Matriz de mantenimiento

| Cuando cambie… | Actualizar en el mismo cambio… |
|---|---|
| Regla de cálculo (P-3, DD-4) | `calc.ts`, vectores compartidos, C-44/C-46, PDF del backend |
| Estado o retiro | §3, §7, `labels.ts`, C-42, S-38, C-50 |
| Capacidades | §9, S-38 y tests de matriz |
| Contrato de 005 | `generated/005.ts`, §12, §13, estados |
| Editor de cuotas | C-52 y sus dos consumidores (S-40, 004 S-29) |
| Permisos de ADR-041 en 001 | §9 y explicaciones de H-F3 |
| Terminología | §3, marcadores y pruebas con ambos géneros |
| P-F resuelta | §24 y cuerpo afectado |
