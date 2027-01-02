# Tasks: Presupuestos

**Fecha**: 2026-12-17, alineado el 2026-12-27 con 006/007 aprobados, precisado el 2026-12-28 tras revisión · **Estado**: propuesta con respuestas P-1 B, P-2 A, P-3 B, P-4 A y P-5 A decididas; spec/plan/ADR aprobados el 2026-12-28. B107/B108, DD-16 y ADR-048 se agregaron el 2026-12-28 tras la revisión del PR #155 y fueron aprobados por el usuario el mismo día.

## Backend

### Puerta de entrada y estado

B101–B106 están ejecutadas por el PR #155 (rama `feat/005-quote-drafts`); la fase 1 se cierra con B107/B108, agregadas el 2026-12-28 por la revisión de ese PR (plan DD-16 y ADR-048, aprobados). Las fases 2 (B201–B206, PR #162), 3 (B301–B306, PR #165 y #166) y 4 (B401–B404, PR #169) también están ejecutadas y en main. La fase 5 (B501–B506) está ejecutada en el PR #178. La fase 6 (PR #180) tiene ejecutadas B602, B604, B605 y B606; B601 y B603 siguen abiertas por lo que no se puede verificar sin un entorno desplegado y sin el almacén real (ver su estado). Ninguna otra tarea está cerrada. P-1 B exigía diseñar y aprobar primero 006/007 (aprobados el 2026-12-19) y volver después a revisar/aprobar todo 005 (también el núcleo autónomo). La revisión del 2026-12-27 alinea los puertos consumidores con los proveedores aprobados (plan §3): ApprovalLedger y ApprovalGuard de 007, Operation owner quote/kind quote_approval y tombstone de 006, reconciliación esperando el Project (INV-18) y deltas de 004 F 7/F 8. La precisión del 2026-12-28 suma el PUT de borrador al protocolo de recibos (B203/B204) y el orden de preparación de la anulación (plan DD-15, aprobación técnica AP-T1, B803). Antes del código se aprueban spec, plan, modelo, contrato, tasks y ADR, incluido el delta técnico de permisos de 001 y los deltas de 004. La prohibición de aprobación por Operador está confirmada; el resto de la matriz sigue propuesto. La integración de 004 del 2026-12-09 conserva su aprobación.

Las fases 1–6 entregan borradores, ítems, cálculos, PDF, envío, enlaces, vencimiento, duplicación, descarte, cancelación y los adaptadores reales de 004. No crean deuda. La fase 7 de aprobación está **BLOQUEADA** por la implementación real de 006/007 y de 004 fases 7/8, (PA-1/PA-2 decididas el 2026-12-28). La fase 8 de anulación, con P-4 A decidida, también espera el delta InTx de retiro del plan de 004, aprobado e implementado, y la aprobación técnica AP-T1 (plan DD-15).

Una fase por invocación del desarrollador, rama/PR por cambio desde main, merge del usuario y modo de .claude/dev-mode. Los huecos encontrados vuelven al arquitecto; no se resuelven inventando reglas en el código.

### Convenciones

- IDs exclusivos T-005-Bnnn. [T] significa prueba escrita antes del código. Nombres funcionales en inglés; la trazabilidad va en un comentario, nunca en el nombre de archivo/símbolo.
- Red: escribir los casos de la tabla y demostrar que fallan por comportamiento ausente. Green: implementar lo mínimo que los satisface. Refactor: revisar nombres, duplicación y acoplamiento sin cambiar las reglas.
- Mayoría de pruebas unitarias sobre dominio. Se sustituyen Clock y puertos solo al probar al consumidor. No sustituir PostgreSQL para SQL/RLS/locks, S3 para probar el adaptador, permisos para verificar autorización, ni 004/006/007 para cerrar aprobación/anulación integral.
- Cada fase exige make check y code-reviewer, además de sus verificaciones propias. Actualizar documentación en el mismo cambio. No marcar aprobado el diseño ni cerrar SC mediante proveedores vacíos o un contrato válido.

### Comandos de validación reales

| Comando | Alcance |
|---|---|
| make check | Lint, unitarias e integración con -race y PostgreSQL 18 real/Docker. Checkpoint de cada fase. |
| make lint | gofmt, vet, golangci-lint, sqlc diff y sincronía de agentes; no valida un YAML nuevo fuera del loader. |
| go test -race ./internal/quote/... | Unitarias focalizadas una vez creado el módulo. |
| go test -race -tags=integration ./internal/quote/... ./internal/project/... ./internal/app/... ./db/... | Integración focalizada; no sustituye el checkpoint global. |
| REDOCLY_TELEMETRY=off web/node_modules/.bin/redocly lint specs/005-presupuestos/contracts/openapi.yaml --config web/redocly.yaml --extends recommended --format=stylish | Lint específico usando CLI existente, sin instalar ni generar frontend. |

Si falta CLI en este worktree, se puede reutilizar una compatible ya instalada, como se registra en el reporte. No npm ci/install ni cambios a node_modules para validar diseño. Si el sandbox restringe caches, fijar GOCACHE/GOLANGCI_LINT_CACHE en temporal permitido y reportar el resultado real. make web-check corresponde al flujo frontend. SC-001 completo espera UI y prueba de usuario móvil.

### Casos comunes de contrato, rango y aislamiento

Estas filas pertenecen al [T] de la primera fase que exponga cada campo/ruta.

| Caso | Resultado esperado |
|---|---|
| Sin sesión; permiso insuficiente, con id válido o inventado | 401; 403 antes de buscar. Ninguna consulta autorizada al recurso restringido. |
| UUID de ruta malformado/ajeno, o hijo cruzado de proyecto/tenant | 404 uniforme y ninguna escritura ajena. |
| Query inválida; JSON roto/tipo incorrecto/campo extra; cuerpo excesivo; media incorrecta | 400; 400; 413 por más de 65.536 bytes; 415. Respuestas Problem. |
| Cuerpos 65.535/65.536/65.537 bytes y caracteres UTF-8/escapes JSON | Hasta el límite válido si estructura/contenido cumplen; +1 da 413 sin mutación. Aislarlo del máximo de 50 ítems: contar bytes reales y runas por separado. |
| Nulo en requerido, texto vacío, límite exacto/límite+1, NUL | 400 por tipo; 422 por formato/rango, sin reflejar valores. |
| Money 0/MAX_SAFE/MAX_SAFE+1/fracción/moneda inválida | Precio cero permitido, total cero no emitible; máximo si cálculo válido; exceso 422, fracción 400, moneda 422. |
| Decimal 0/0,01/1.000.000/1.000.000,01, exponente/signo/coma/3 decimales | 0,01 y 1.000.000 válidos (escala 100: 1 y 100000000); cero/exceso/formato 422. 0.001 y 1.001 se rechazan, sin redondeo de entrada. JSON number en lugar de string: 400. |
| Revisión vieja o dos comandos con la misma revisión | 409 sin sobrescribir; un ganador cuando compiten. |
| Request idéntico, otro cuerpo/actor/plan | Mismo recibo confirmado; incompatibilidad 409. Replay antes de precondiciones nuevas. |
| Comando mutante sin request_id (incluido el PUT de borrador) | 422 validation_failed con `request_id/required`, sin efecto. Es la convención del proyecto para un campo requerido ausente (notas de 004 y `internal/quote/http.go`): `request_id` null, de otro tipo o repetido es 400 malformed_request; con formato inválido, 422 `invalid_format`. Solo preview y los GET no lo llevan porque no persisten nada. |
| COMMIT incierto de cualquier comando | La reconciliación toma el Project existente en tx nueva ≤5 s antes de buscar el request; presencia → recibo, ausencia → no registrado y reenviable, espera agotada → 503 conservando el request. Nunca lectura de quote_commands sin esperar (INV-18). |
| Método ausente, origen cruzado inseguro, cache | 405 con Allow; 403 CSRF; no-store. |
| Proveedor ausente o proveedor instalado que falla | 409 sin efectos o 503 recuperable; nunca falso cero/lista vacía. |

### Fase 1 — Borrador y ficha por HTTP (primer slice vertical)

**Dependencias**: conjunto aprobado y delta de permisos de 001 autorizado. No requiere finanzas/PDF. B107/B108 se apoyan en DD-16 y ADR-048, aprobados el 2026-12-28 (delta aditivo al código de 004).
**Objetivo**: crear, listar y leer un borrador con número propio, capabilities y contrato; y que un cambio de moneda del proyecto lo recodifique en la misma transacción de 004.
**Prueba independiente**: crear PR-0001 en un tenant y comprobar que otro no lo ve; cambiar el proyecto de ARS a USD y comprobar que PR-0001 queda en USD.
**Estado**: B101–B108 ejecutadas y en main (PR #155, migración `00017_quotes.sql`).

- [x] **T-005-B101 [T]** — Red de alta/lectura/persistencia. Trazabilidad: US-1.1/1.7/1.9, FR-001/010/013/017, BR-01/04/06, ADR-029/035/041, INV-1/2/9/10/18, INV-20 de 007. Ejecutada en el PR #155.

| Caso | Resultado esperado |
|---|---|
| Proyecto activo ARS/USD y defaults con/sin términos | 201 draft vacío, moneda actual, copia de validez/términos, totales cero y UUID/número propios. |
| Replay idéntico; mismo request con otro título/actor/proyecto | Mismo id/número/201; distinto 409 sin otra alta. |
| Altas concurrentes en un tenant y en dos tenants; contador agotado | Números únicos por empresa; ambas empiezan en 1; agotamiento 409 sin alta. |
| Falla contador/quote/command/audit o COMMIT incierto | Rollback íntegro; reconciliación por request; desconocido 503. |
| Barrera después de todas las escrituras del alta y antes de COMMIT; reconciliación concurrente del mismo request. Variantes: COMMIT; ROLLBACK; barrera retenida más de 5 s; proyecto archivado entre el COMMIT y la reconciliación. Control: lock del Quote nuevo durante la barrera | La reconciliación espera el Project, no responde antes. Tras COMMIT devuelve el presupuesto original (también con el proyecto archivado); tras ROLLBACK prueba la ausencia, no queda número ni fila, y el reenvío del mismo request crea uno solo; con la espera agotada da 503 y conserva el request. El control devuelve «sin filas» sin esperar, lo que documenta por qué el Quote nuevo no sirve. |
| Empresa sin fila de contador al llegar el comando | El comando no la crea dentro de su tx: EnsureQuoteCounter previo e idempotente la deja creada; ninguna escritura del alta ocurre antes del Project lock. |
| Lista con status, limit, offset, límite+1 y filtros inválidos | Todos los parámetros funcionan desde esta fase; orden y has_more correctos, inválidos 400. |
| Proyecto ajeno/archivado/en curso | Ajeno 404; archivado 409 para alta; en curso permite propuesta comercial, y su aprobación queda no disponible mientras tenga fuente base (PA-1, B701). |
| SQL directo de tenant A/B y crm_app; FK ajena | RLS/FK/grants bloquean cruces; crm_app sin acceso de negocio. |

**Green**: handler/service/store/DB y auditoría reales. **Refactor**: no duplicar contador ni transacciones.
- [x] **T-005-B102** — Implementar tablas operativas, contador con backfill y EnsureQuoteCounter en tx previa, RLS/grants, accessor de project dentro de su módulo y reconciliación que espera el Project; puertos con la misma db.Tx, sin stores ajenos (mismas referencias). Ejecutada en el PR #155; las diferencias de PK con el modelo quedaron registradas en data-model §3.1, §3.2 y §3.7.
- [x] **T-005-B103 [T]** — Red de matriz/rutas/contrato. Admin y Operador conservan quotes.manage; solo Admin obtiene quotes.approve, quotes.cancel y quotes.links.revoke. Comparar FR-007, enum Permission, authz y /me tras aprobación del delta. Operador en acciones restringidas recibe 403 aun con id inventado. Documents carga 005, resuelve Money de 001 y Schedule inputs de 004 y registra las 15 operaciones sin colisiones con 006/007. Validar errores globales 404/405 y requests solo en respuestas 2xx, conforme ADR-014 (BR-05, FR-017, ADR-013/014/041, INV-9). Ejecutada en el PR #155.
- [x] **T-005-B104** — Implementar el delta coordinado aprobado de 001 y registrar contrato/rutas; no editar ADR Accepted ni generar UI/cliente en este rol (mismas referencias). Ejecutada en el PR #155.
- [x] **T-005-B105 [T]** — Red de capacidades: approve/void registrados, pero 409 sin escritura mientras falten 006/007 reales o 004 fases 7/8; capabilities false, cero movimientos/cuotas. Proveedor instalado que falla produce 503. Permiso y pertenencia se comprueban antes del guard (FR-008/017, ADR-035, INV-10). Ejecutada en el PR #155.
- [x] **T-005-B106** — Implementar guards explícitos y handlers contratados pendientes, sin mocks productivos ni montos ficticios (mismas referencias). Ejecutada en el PR #155.
- [x] **T-005-B107 [T]** — Red del proveedor de vínculos de presupuestos en el cambio de moneda y de cliente de 004, y de la cobertura de la guarda. Trazabilidad: US-4.8, FR-010/015, 004 P-3/DD-5, DD-2/16, ADR-043/048, INV-7/18/23/24, EXIST-4/10.

| ID | Caso | Resultado esperado |
|---|---|---|
| CL-01 | **Aceptación.** Proyecto en ARS con el borrador PR-0001 creado por POST; un Admin hace PATCH del proyecto a USD con motivo y la revisión vigente | 200 con el warning `draft_quotes_currency_changed`. GET del presupuesto: currency USD, revision 2, totales cero en USD. En la misma transacción quedan la moneda USD del proyecto, una fila de historial de moneda, la auditoría de 004 `project.currency_changed` y una auditoría `quote.currency_recoded` por borrador (project_id, from_currency, to_currency, revision; sin motivo ni importes), todas con el mismo `created_at`, que es el instante de la transacción. INV-24 se cumple. |
| CL-02 | Varios borradores del proyecto, un borrador de otro proyecto de la misma empresa y otro de otra empresa | Se recodifican todos los del proyecto, bloqueados en orden de UUID; los ajenos quedan intactos (moneda, revisión, updated_at) y sin auditoría. |
| CL-03 | Proyecto sin presupuestos | Sin warning de borradores ni auditoría de quote; la respuesta de 004 no cambia respecto de hoy. |
| CL-04 | Ida y vuelta ARS→USD→ARS | El borrador acompaña cada cambio: revisión +1 y una auditoría por cambio, warning en los dos PATCH. |
| CL-05 | Cambio de cliente con solo borradores, con y sin cambio de moneda en el mismo PATCH | Permitido: HasEverSentQuote y HasCommittedLinks son false. El borrador no guarda cliente; solo se recodifica si cambia la moneda. |
| CL-06 | Replay del POST de alta (mismo request_id) después del cambio | Mismo recibo (result_quote_revision 1, sin 409) y quote actual en USD con revisión 2. |
| CL-07 | Alta concurrente con el cambio de moneda del mismo proyecto, con una barrera antes del COMMIT de cada lado, en los dos órdenes | Resultado serial por el Project lock: o el alta posterior nace en USD, o el borrador confirmado antes en ARS se recodifica. Al terminar se cumple INV-24. Sin deadlock. |
| CL-08 | Falla inyectada en la auditoría `quote.currency_recoded`, en el UPDATE del borrador o en la consulta de estados del proveedor | El PATCH responde error (500 sin detalle) y revierte todo: moneda, historial, revisión y auditorías del proyecto; los borradores conservan moneda y revisión. Nunca se responde «sin borradores». |
| CL-09 | Falla inyectada en una escritura de 004 posterior al proveedor (UpdateProjectFields, historial o auditoría `project.currency_changed`) | Los borradores vuelven a ARS con su revisión original: el proveedor escribe en la transacción de quien lo llama. |
| CL-10 | Locks del proveedor, observados con pg_locks en una llamada directa dentro de una tx que ya tomó el Project | Solo agrega locks sobre app.quotes y la inserción en audit_log; ninguno sobre tenant_settings, quote_counters, parties, party_roles ni otra tabla superior al Project (ADR-043). No abre otra transacción: sus escrituras no son visibles para otra sesión antes del COMMIT del llamador y desaparecen con su ROLLBACK. |
| CL-11 | Presupuesto del proyecto con stored_status sent o approved, insertado por SQL de prueba (ninguna ruta los crea antes de las fases 5 y 7) | Los dos métodos devuelven error: el PATCH de moneda y el de cliente fallan con rollback total. Nunca false ni no-op. B503 reemplaza este caso para sent y B703 para approved. |
| CL-12 | Entrada inválida al proveedor: misma moneda de origen y destino, o moneda fuera de ARS/USD (unitaria) | Error sin escrituras. 004 nunca la envía, pero el proveedor no la interpreta. |
| CL-13 | Composición (unitarias de constructor) | `quote.NewService` con un Projects que no cubre quotes (project compuesto con NoCommercialLinks o con un proveedor que solo declara ledger o cash) entra en panic; con el proveedor de quote arranca. `project.NewService` con Finance disponible y un proveedor que no cubre ledger (NoCommercialLinks o solo quotes) entra en panic, como hoy con NoCommercialLinks. |
| CL-14 | Proyecto archivado | 004 rechaza el PATCH (409) antes de llamar al proveedor; borradores intactos. |

**Green**: PATCH real de 004 con el proveedor real de quote, sin dobles de project ni de quote; un helper de prueba compara la moneda de cada borrador con la de su proyecto al final de cada caso (INV-24). Se sustituyen solo el Clock y el Recorder de auditoría que falla en CL-08/CL-09. **Refactor**: un único lugar para la regla de qué estados se recodifican; nombres por funcionalidad, nada de fase ni de tarea en identificadores.
- [x] **T-005-B108** — Implementar el proveedor de vínculos de presupuestos, la cobertura declarada de ADR-048 y la composición (mismas referencias). Seguimiento concreto sobre el código del PR #155:
  1. `internal/project/links.go`: agregar `LinkSource` (`LinkSourceQuotes`, `LinkSourceLedger`) y la interfaz `LinkCoverage`; reescribir el comentario de `NoCommercialLinks` («ningún módulo que cree vínculos está instalado»). `NoCommercialLinks` no implementa `LinkCoverage`.
  2. `internal/project/project.go`: `NewService` calcula la cobertura de `d.Links` y reemplaza el chequeo por tipo de la línea 111 por «Finance disponible ⇒ cubre ledger»; nuevo método `(*Service) CoversLinksOf(LinkSource) bool`; actualizar el comentario de `Deps.Links` (líneas 90–92).
  3. `internal/quote/commercial_links.go` (nuevo): tipo `ProjectLinks` con constructor `NewProjectLinks(audit.Recorder, clock.Clock)`, que implementa `project.CommercialLinks` y `CoveredLinkSources() = [quotes]`, con las reglas de plan DD-16. Consultas nuevas en el SQL de `internal/quote/store` (sqlc): bloquear los borradores del proyecto en orden de UUID, actualizarlos (currency, revision, updated_by, updated_at; los grants por columna de la migración ya los permiten) y comprobar la existencia de estados no soportados. No hace falta migración.
  4. `internal/quote/quote.go`: agregar `CoversLinksOf(project.LinkSource) bool` a la interfaz `Projects`; `NewService` entra en panic si no cubre `LinkSourceQuotes`.
  5. Composición: en `cmd/crm/serve.go`, `internal/testsupport/fixture/e2e/scenario.go` e `internal/quote/env_integration_test.go`, construir `quote.NewProjectLinks` antes de `project.NewService` y pasarlo como `Links`; actualizar el comentario de `serve.go` (líneas 95–96). Las composiciones que no instalan quote siguen con `NoCommercialLinks`.
  6. Dobles de prueba: `noProjects` (`internal/quote/service_test.go`) implementa `CoversLinksOf`; los dobles que se componen con Finance disponible declaran cobertura de ledger: `installedLinks` (`internal/app/projects_integration_test.go`), `fakeLinks` (`internal/project/env_integration_test.go`, usado con Finance en `stage_move_integration_test.go`), `noopLinks` (`internal/project/service_test.go`) y `recordingLedger` (`internal/app/project_work_scenario_integration_test.go`) si actúa como `Links`.
  7. Si al implementar ya existe en main otro proveedor de vínculos (el de cash de 006, T-006-B204), componer en `internal/app` el adaptador de ADR-048 con sus casos (OR de estados, primer error propagado, cobertura unión, cambio de moneda delegado); si no, lo agrega quien instale el segundo proveedor.
  8. Trazabilidad en comentarios: `// T-005-B108 (005/DD-16, ADR-048, INV-7, INV-23, INV-24)`.

**Checkpoint**: make check + Redocly de 005 + code-reviewer. Alta/numeración/RLS/reconciliación reales y recodificación de borradores en el cambio de moneda de 004 con la guarda de cobertura; ninguna aprobación financiera ni SC cerrada.

### Fase 2 — Ítems, contenido y cálculos exactos

**Objetivo**: editar un draft completo con catálogo, medidas, descuento, IVA y condiciones de pago.
**Prueba independiente**: tres líneas de unidad, m² y metro lineal con total calculado por servidor.
**Estado**: B201–B206 ejecutadas y en main (PR #162, migración `00019_quote_items_and_payment_terms.sql`).

- [x] **T-005-B201 [T]** — Red de reglas puras. Trazabilidad: US-1.2–1.8/2, FR-002/003/004/010, P-3, DD-3/4, ADR-029, INV-3/4. Ejecutada en el PR #162.

| Caso | Resultado esperado |
|---|---|
| unit/hour/other con cantidad fraccional; other sin etiqueta | Cantidad por precio; other exige etiqueta 1..20. Etiqueta en otra unidad se rechaza por inválida. |
| m² con ancho/alto/cantidad; lineal con longitud/cantidad | Fórmulas exactas. Medida faltante, extra o mezclada: 422; nunca asumir 1. |
| Dos líneas de 0,50 por 1 centavo; m² 0,01 × 0,01 × 0,01 | Cada primera línea da 1 centavo y subtotal 2. Base m² exacta 0,000001, sin redondear superficie antes de multiplicar precio. |
| Precio cero, cantidad mínima/máxima, intermedio mayor a int64 | Exactitud comprobada, ningún float/overflow. Salida fuera de rango: 422 atómico. |
| Descuento percent 0/10000/10001; amount 0/subtotal/subtotal+1 | Cero/100%/igual aceptados; exceso rechazado; total cero no emitible. |
| Ambas modalidades o moneda de descuento distinta | 422, sin neto negativo ni suma de monedas. |
| IVA none/rate 0/1050/2100 con descuento previo | none distinto de 0; impuesto sobre neto y suma exacta. |
| Acumulado o neto+IVA mayor a MAX_SAFE, 49/50/51 ítems | 422 por rango/exceso; 49 y 50 válidos si caben en el cuerpo. |

**Green**: enteros exactos con salidas Money seguras. **Refactor**: una calculadora compartida por casos de uso/PDF.
- [x] **T-005-B202** — Implementar cantidades escaladas, cálculo y constraints propios, sin float ni librería decimal para dinero (mismas referencias). Ejecutada en el PR #162.
- [x] **T-005-B203 [T]** — Red de PUT/catálogo/concurrencia/recibo. Trazabilidad: US-1/1.10, FR-012/013, BR-02/04, DD-2/16, INV-3/4/14/18/24, INV-20 de 007. Ejecutada en el PR #162.

| Caso | Resultado esperado |
|---|---|
| Selección activa, ajena/inexistente o nueva selección archivada | Copia editable; 404 ajena/inexistente; 409 archivada. |
| Referencia sin precio o en otra moneda | Precio final explícito en moneda del quote; no persistir conversión/tasa. |
| Cambia catálogo/default luego; conservar ítem cuyo origen se archivó | Copia existente intacta y todavía válida; no exige reactivar catálogo. |
| Id de ítem ajeno/duplicado, reordenar, borrar y conservar | Pertenencia verificada, duplicación rechazada, posiciones 1..n y sin compartir filas. |
| Dos PUT con misma revisión (requests distintos), revisión vieja con request nuevo, contenido idéntico actual con request nuevo | Un ganador; 409 vieja; no-op actual sin audit/revisión nueva, pero con recibo replace registrado con la revisión vigente. |
| Replay idéntico tras respuesta perdida, también después de otra edición, de emitir o de archivar el proyecto | Mismo recibo replace (quote_revision = la que dejó el comando) sin reaplicar contenido ni exigir draft, revisión actual o proyecto activo; quote del resultado es la lectura actual. |
| Mismo request_id con otro cuerpo o actor | 409 sin efecto ni revelar el contenido original. |
| PUT de estado emitido/terminal o proyecto archivado | 409 sin cambiar contenido/snapshot. |
| Falla una línea, total, término, recibo o auditoría | Rollback conserva contenido, revisión anteriores y ningún recibo. |
| Barrera después de todas las escrituras del PUT y antes de COMMIT; reconciliación concurrente del mismo request. Variantes: COMMIT; ROLLBACK; barrera retenida más de 5 s | La reconciliación espera el Project, no responde antes. Tras COMMIT devuelve el recibo con revisión n+1, no 409 por revisión vencida; tras ROLLBACK prueba la ausencia y el reenvío del mismo request con expected_revision n aplica el contenido una sola vez; con la espera agotada da 503 y conserva el request. |
| Orden del PUT | Lookup temprano, catálogo antes de project, Project → quote, lookup final bajo el Project; ninguna escritura antes del Project (INV-18). |
| Cambio de moneda del proyecto con un borrador con ítems y descuento por importe (DD-16) | Precio unitario y subtotal de cada ítem y descuento por importe recodificados sin convertir centavos; totales iguales en centavos en la moneda nueva; revisión +1 y una auditoría `quote.currency_recoded`. Una falla en cualquier fila revierte también el cambio de 004. INV-24 incluye las monedas de los ítems. |
| PUT con la revisión anterior a un cambio de moneda | 409: el cambio de moneda avanzó la revisión del borrador. |

**Green**: agregado consistente bajo lock y recibo atómico con el contenido. **Refactor**: distinguir nueva selección de conservar copia; no locks superiores tardíos; una sola ruta de recibo/reconciliación compartida con los demás comandos.
- [x] **T-005-B204** — Implementar PUT con request_id y recibo replace en quote_commands, reconciliación esperando el Project, errores por campo/índice y referencias de settings dentro de la tx correspondiente; extender el proveedor de vínculos de B108 a quote_items y al descuento por importe en la misma transacción (mismas referencias). Ejecutada en el PR #162.
- [x] **T-005-B205 [T]** — Red de condiciones. Texto libre con "50%" no produce cuotas. Lista vacía o 1..60 condiciones; cada porcentaje 1..10000 y suma 10000. Fechas fijas válidas; offsets 0/3650 válidos, 3651 inválido. Delivery offset sin entrega requiere fecha al aprobar, sin inventar hoy. PUT completo exige campo; null da 400 y vacío significa sin condiciones (US-4.3, FR-016, P-4, INV-4/11). Ejecutada en el PR #162.
- [x] **T-005-B206** — Implementar condiciones estructuradas y texto separados, sin crear plan de project antes de aprobar (mismas referencias). Ejecutada en el PR #162.

**Checkpoint**: make check + Redocly + code-reviewer. Tabla de cálculos exacta, catálogo sin cambios retroactivos y PUT reconciliable.

### Fase 3 — Duplicación, retiro y vínculos de 004 con estados de retiro

**Objetivo**: duplicar/retirar y extender a los estados de retiro el proveedor de vínculos instalado en B108.
**Prueba independiente**: nueva alternativa con número/fecha propios, cancelación con causa y cambio de moneda que recodifica borradores y respeta descartados/cancelados.
**Estado**: B301–B306 ejecutadas y en main (PR #165 y #166, migración `00021_quote_events.sql`). El vencimiento de un enviado se conecta en la fase 5.

- [x] **T-005-B301 [T]** — Red de estados/fechas/replays. Trazabilidad: US-1.9/4.1/4.8/4.9, FR-001/009/012/015, P-2, ADR-038, INV-2/14/17/18. Ejecutada en el PR #165; el vencimiento quedó probado como regla pura y se conecta en la fase 5, cuando exista `quote_documents`.

| Caso | Resultado esperado |
|---|---|
| Duplicar draft/sent/expired/discarded/cancelled/invalidado | Draft editable con nuevos UUID/número/created_at e IDs de ítems; copiar todos los ítems, descuento, IVA, validez en días, condiciones y textos, sin emisión/aprobación/referencia/enlace/invalidation. Origen intacto. |
| Moneda actual diferente del original | Nuevo draft en moneda vigente, precios y descuento por importe con cents iguales sin conversión; warning draft_quotes_currency_changed para revisar, incluso en replay posterior. Sin paso adicional obligatorio. |
| Corregir enviado duplicando, luego editar y enviar copia | Original/ítems/PDF/enlace/fechas/revisión intactos; copia editable independiente. Nuevo envío/vencimiento propios, sin retiro automático del original ni reaplicar catálogo/defaults. |
| Proyecto archivado, recurso ajeno, revisión vieja | 409/404/409 sin alta. |
| Discard draft sin causa; sent/expired con/sin causa; approved | Draft permite; emitido exige causa; approved rechaza. |
| Cancel con causa vacía/límite/exceso, Operador o approved | 422/aceptado/422; 403; 409 hasta anular aprobación. |
| Cancel en proyecto archivado, discard archivado, restaurar después | Cancel correctivo permitido; nuevo descarte 409; restaurar no revive retiros. |
| Vencimiento en último día y día siguiente, UTC y cambio posterior de zona | Expired calculado en zona del documento, sin UPDATE/audit/revisión en GET. |
| Replay confirmado; nuevo comando incompatible; falla de auditoría | Recibo sin repetir; 409; rollback íntegro. |
| COMMIT incierto de duplicar, descartar o cancelar, con la misma barrera de B101 | Reconciliación esperando el Project del origen; el Quote duplicado nunca es la fila esperada. |

**Green**: conservar historia y causa sin movimientos implícitos. **Refactor**: estado derivado fuera del almacenamiento.
- [x] **T-005-B302** — Implementar duplicación/contador/comandos y eventos de descarte/cancelación, sin DELETE ni fechas reutilizadas (mismas referencias). Ejecutada en el PR #165.
- [x] **T-005-B303 [T]** — Red de vínculos con los estados de retiro (el proveedor real existe desde B108). Trazabilidad: US-4.8/4.9, 004 P-3/DD-5, DD-6/16, ADR-048, INV-6/7/24. Casos: borradores descartados o cancelados conservan moneda y revisión, no se auditan y no hacen fallar el cambio (no son aprobables y duplicarlos ya recodifica, DD-6); cambio de cliente con descartados/cancelados que nunca se enviaron, permitido; duplicado confirmado antes del cambio, recodificado como cualquier borrador; duplicado posterior, nace en la moneda nueva; sent/approved siguen siendo error (CL-11) hasta B503/B703; error del proveedor instalado se propaga y revierte project/quote. Si al implementar ya existe otro proveedor de vínculos en main y B108 no compuso el adaptador: casos del adaptador de ADR-048 (OR de estados, primer error propagado sin degradar, cobertura unión, cambio de moneda delegado y resultados combinados, misma tx, sin locks superiores). Los hechos financieros reales se completan en B703. Ejecutada en el PR #165.
- [x] **T-005-B304** — Extender el proveedor de B108 a descartados/cancelados según B303 y, si corresponde, componer el adaptador de ADR-048 en app. Mantener capacidades ausentes explícitas, nunca fallback vacío por error (mismas referencias). Ejecutada en el PR #165.

**Checkpoint**: make check + Redocly + code-reviewer. B503 completa el comportamiento con enviados reales; esta fase no certifica aún T-004-B202/B502 ni aprobación.

### Fase 4 — Renderer PDF y vista previa

**Dependencias**: ADR-040, versión y archivo tipográfico aprobados; verificar licencias/pin antes de añadirlos. Si 007 (ADR-047) incorporó ya gopdf, reutilizar ese pin y su revisión de dependencias.
**Objetivo**: preview legible desde snapshot tipado, sin emisión.
**Prueba independiente**: cinco ítems, logo, acentos, medidas y totales coherentes.
**Estado**: B401–B404 ejecutadas y en main (PR #169, sin migración).

- [x] **T-005-B401 [T]** — Red del renderer real. Trazabilidad: US-2/3.1/3.8, FR-005/018, P-3, ADR-040, INV-4/5. Ejecutada en el PR #169.

| Caso | Resultado esperado |
|---|---|
| Empresa con/sin logo y datos opcionales; customer con otros roles sensibles | Solo identidad/contacto permitido; sin costos, margen, saldos, reference pay u otros roles. |
| ñ/acentos/ARS/USD/m², textos largos y 50 ítems dentro de cuerpo | Sin caracteres perdidos, recorte, solapamiento ni líneas ausentes; páginas/totales correctos. |
| none, IVA 0/10,5/21 y descuento | none sin descuento, solo total; none con descuento porcentual o por importe, subtotal, descuento y total, sin neto ni IVA; rates con desglose exacto de la calculadora. |
| Preview y validez 1/365 en zona de empresa | Marca de borrador y fechas candidatas; ninguna emisión registrada. |
| Logo reemplazado durante Get, S3 caído o render fallido | Error recuperable apropiado; no esconder logo existente como ausente. |
| Salida 15 MiB−1/15 MiB/15 MiB+1 y 99/100/101 páginas | Hasta cada tope aceptado; exceso 422 sin estado, sin truncar. Límites independientes de 50 ítems; cubrir textos/60 condiciones/logo/saltos. No HTML ni recursos remotos. |

**Green**: extracción textual más render e inspección visual de fixtures; bytes volátiles no son la única prueba. **Refactor**: dominio separado del layout y materialización de branding fuera de tx.
- [x] **T-005-B402** — Implementar adaptador gopdf y fuente estática licenciada, avisos/procedencia/pin y revisión de dependencias transitivas. Aplicar ADR-026 al incorporar dependencia; no instalar durante diseño. Nuevo proveedor tenant de branding sin publicar keys (mismas referencias). Ejecutada en el PR #169.
- [x] **T-005-B403 [T]** — Red HTTP: ambos roles, id ajeno/revisión vieja/archivado/draft vacío/estado enviado; PDF y headers contratados. Ningún Put/document/link/sent ni auditoría de envío, tampoco tras error de render (US-3.1, FR-005, INV-1/8/15). Ejecutada en el PR #169.
- [x] **T-005-B404** — Implementar preview y snapshot efímero sin conexión retenida durante render o lectura de logo (mismas referencias). Ejecutada en el PR #169.

**Checkpoint**: make check + Redocly + code-reviewer, licencias/pin e inspección visual documentados. SC-002 completo todavía pendiente de publicación.

### Fase 5 — Emisión, acceso público, canales e integración con 004

**Objetivo**: emitir documento inmutable, fijar cliente, compartir y revocar, con guardas reales de 004.
**Prueba independiente**: emitir, descargar sin sesión, revocar y cambiar moneda sin rehabilitar la propuesta.

- [x] **T-005-B501 [T]** — Red de publicación/replay/público. Trazabilidad: US-3.2–3.8, FR-005/006/014/018, P-2/5, ADR-036/038/039, INV-5/8/15/18. Ejecutada en el PR #178.

| Caso | Resultado esperado |
|---|---|
| Draft válido, cliente/moneda/revisiones actuales | Put fuera de tx; documento, enlace, estado, recibo y auditoría en una confirmación. |
| Sin ítems/total cero, revisión vieja, cliente/proyecto archivado o identidad cambiada | 422/409 según causa; ningún envío parcial; compensar solo candidato propio no referenciado. |
| Respuesta perdida; retry con revisión antigua y estado posterior/archivo | Lookup temprano devuelve recibo confirmado antes de precondiciones nuevas. No reactiva enlace. |
| Ese replay con branding cambiado, renderer roto o S3 caído | Éxito sin leer logo/render/Put; get share devuelve URL solo si sigue activa. |
| Request nuevo de quote ya emitido o mismo id con otro cuerpo/actor | 409 sin nueva emisión ni Put innecesario para un rechazo conocido. |
| Dos candidatos del mismo request compiten; primer envío confirma y luego cliente/proyecto se archiva | Segundo lookup bajo lock antes de validar actividad, draft o revisiones; devolver recibo del ganador aun con archivo posterior. El proveedor bloquea/lee referencias sin rechazar su actividad antes del replay; compensar solo key propia no referenciada. |
| Falla logo/render/Put/document/link/quote/command/event o cada audit | Ninguna parte confirmada ni cliente fijado por un envío fallido. |
| COMMIT incierto confirmado, rollback probado o no determinable | Reconciliación tras tomar el Project; recibo, compensación probada o 503 conservando blob privado; nunca borrar a ciegas. |
| Firma/versión/tenant/link inválido, revocado o estado retirado | 404 uniforme; firma inválida antes de DB; sin sesión ni lookup global. |
| Firma válida con cookie ajena, expired por fecha o proyecto archivado | Solo el PDF vinculado; cookie no autoriza; fecha/archivo no revocan por sí solos. |
| Admin revoca con causa, replay y stream concurrente | Autorización nueva tras COMMIT falla; stream previo puede terminar; causa original conservada. |
| Objeto activo ausente, headers, If-None-Match/ranges/método no declarado | Ausencia 503 e integridad; no-store/attachment/nosniff/noindex/no-referrer, sin 304 ni bytes sin autorización; 405 en método ausente. |

**Green**: publicación segura real sin fingir transacción distribuida. **Refactor**: solicitud primero, precondiciones nuevas después; reconciliación por intento.
- [x] **T-005-B502** — Implementar emisión, firma/versiones/keys, acceso público/privado, revocación y rate limits existentes. Conservar documento histórico y no agregarlo al barrido de adjuntos de 004 (mismas referencias). Ejecutada en el PR #178.
- [x] **T-005-B503 [T]** — Red real de 004+005. Trazabilidad: obligación de 004, US-4.8/4.9, FR-010/015, ADR-034/035/048, INV-6/7/14/17/24. Ejecutada en el PR #178.

| Caso | Resultado esperado |
|---|---|
| Primer envío y luego vencimiento/descarte/cancelación/revocación | HasEverSentQuote permanece true; cambio de cliente 409 para siempre. |
| Error de cliente en enviado | Admin cancela con causa, archiva y crea otro proyecto; sin reasignación o transferencia histórica. |
| Draft, sent y expired en ARS; cambio permitido a USD | Draft recodificado sin convertir cents (comportamiento de B107/B203); enviados conservan moneda/PDF, invalidación irreversible y links revocados; warnings de 004. Reemplaza CL-11 para sent. |
| ARS→USD→ARS | No se borra invalidación ni reactiva enlace; moneda igual no basta para aprobar. |
| Duplicar/reemitir tras cambio o vuelta | Nuevos UUID/número y created_at/sent_at/valid_until propios. |
| Hechos financieros originales anulados y plan retirado | Guarda comprometida permanente; completar con libro real en B703, no certificar mediante stub. |
| Fallo en cada draft, invalidación, link, audit de quote, currency/history/revisión y cada audit de project | Rollback completo de los dos módulos, incluidas moneda/historia/revisiones/enlaces anteriores. |
| Envío contra cambio de cliente/moneda o archivo | Mismo lock y resultado serial válido; ningún documento confirmado para identidad/moneda obsoleta. |

**Green**: integración pendiente de T-004-B202/B502 sobre datos reales. **Refactor**: sin segunda tx, locks superiores tardíos ni guard vacío.
- [x] **T-005-B504** — Extender el proveedor de B108: HasEverSentQuote por EXISTS de quote_documents (también de presupuestos descartados o cancelados después de enviarse), invalidación irreversible de sent/expired y revocación de sus enlaces; quitar el rechazo de sent de CL-11 (approved sigue siendo error hasta B703). Evidenciar rollback. No marcar aprobada la fase financiera de 004 ni su integración real de aprobación (mismas referencias). Ejecutada en el PR #178.
- [x] **T-005-B505 [T]** — Red de canales: teléfono principal de 003 derivable/no derivable/ausente, email ausente/presente, reservados y CRLF, contacto cambiado y enlace revocado. wa.me/mailto codificados correctamente; null si falta canal, mailto solo enlace y cero SMTP. Operador no cancela/revoca; precios comerciales permitidos sin datos sensibles. Abrir/cerrar la app no prueba entrega ni cambia emisión (FR-006/017/018, P-5, INV-9/16). Ejecutada en el PR #178.
- [x] **T-005-B506** — Implementar share y proveedor de contacto de 003, sin suponer teléfono/email en CustomerReference de 004 y sin logs de destinatarios/tokens (mismas referencias). Ejecutada en el PR #178.

**Checkpoint**: make check + Redocly + code-reviewer, PostgreSQL y MinIO/S3 reales, compensación/RLS/locks. Núcleo comercial operativo, finanzas todavía cerradas.

### Fase 6 — Cierre autónomo, privacidad y performance

**Objetivo**: verificar el núcleo usable y operable, incluyendo requisitos reales de despliegue.
**Prueba independiente**: cinco ítems→preview→send→público→revoke; comparar PDF tras cambiar logo.

- [ ] **T-005-B601 [T]** — Red de seguridad real. Trazabilidad: FR-014/017/018, SC-001/002, INV-1/9/15/16.

| Caso | Resultado esperado |
|---|---|
| Todas las rutas privadas A/B, FK cruzadas y capacidades públicas alteradas | Sin cruce de datos ni autorización por número/cookie ajena. |
| Canarios distintos en firma/path inválido/body/texto/motivo/contacto/key/digest/reference/importes | Ausencia en app/proxy/CDN/APM/traces/audit.Data, incluidos 404/405/429/500/503. App sola no certifica proxy. |
| Límite IP y enlace válido, cuotas/TTL/cardinalidad | 429 con Retry-After, sin DB si excede IP; no buckets por firmas inválidas. |
| Service worker/CDN/cache/robots/referrer | No guardar PDF ni URL secreta; headers efectivos y sin recursos externos. |
| Empresa/logo/contacto cambian y se cancela quote | Mismos bytes emitidos y lectura privada autorizada; sin finanzas sensibles. |
| Key dedicada ausente, versiones distintas o rotación | Arranque cerrado o despliegue incompatible detectado; runbook y claves compartidas entre instancias. |
| Descarga pública de un PDF de hasta 15 MiB por una conexión lenta (pendiente de la fase 5, revisión del PR #178) | Llega entero. Las dos descargas de un PDF emitido (pública y con sesión) tienen plazo propio: 30 s sin que el cliente tome nada y 10 minutos en total. El resto de las rutas sigue con `writeTimeout` (30 s, `internal/app/server.go`). Probado con un lector lento por HTTP/1.1 y HTTP/2. |

**Green**: evidencias reales o pendientes explícitos antes de producción. **Refactor**: eventos seguros y métricas sin alta cardinalidad.
- [x] **T-005-B602** — Implementar instrumentación/runbook y controles de despliegue; actualizar operacion-despliegue.md dentro del cambio aprobado (mismas referencias).
- [ ] **T-005-B603 [T]** — Red de medición reproducible: 5 y 50 ítems con textos distribuidos que caben en 64 KiB, logo 2 MiB, concurrencia 5 y 10.000 quotes para lista. SC-002: p95 de generación/publicación completa <3s, incluyendo logo/render/Put/tx, con desglose adicional. Lista/ficha objetivo <500ms. Registrar entorno, versiones, iteraciones, tamaños y fallos. Incumplimiento vuelve al diseño antes de recortar alcance (SC-001/002, plan§13).
- [x] **T-005-B604** — Optimizar solo cuellos medidos y conservar evidencia. SC-001 permanece pendiente hasta UI y usuario móvil; no convertir objetivo en benchmark afirmado (mismas referencias).
- [x] **T-005-B605 [T]** — Red de caída S3/DB/context cancel/espera de lock y concurrencia: sin conexiones retenidas en render/red, efectos parciales ni retry automático de callback; resultado incierto reconciliable (ADR-036, INV-8/14/18).
- [x] **T-005-B606** — Corregir hallazgos operativos y mantenimiento sin activar proveedores ficticios (mismas referencias).

**Estado de la fase 6** (PR #180): sin migración ni dependencias nuevas.

- **B601, parte del servidor ejecutada**: A/B y enlaces cruzados en las matrices de aislamiento existentes, canarios en las 15 operaciones, cuotas, encabezados, mismos bytes tras los cambios, claves y descarga lenta. **Pendiente, por eso la tarea no se tilda**: canarios, encabezados, cachés y plazos en proxy, CDN, APM y registros del proveedor; claves iguales entre instancias reales, y *service worker* en un navegador. No hay entorno desplegado; el procedimiento y el registro están en `docs/operacion-despliegue.md`.
- **B603, medida sin el almacén real**: la imagen de MinIO no se pudo descargar donde se corrió, así que el Put y la lectura del logo fueron contra un sustituto S3 local por HTTP. Los números están dentro de los objetivos ([evidencia](evidencia/t-005-b603/README.md)). **Pendiente, por eso la tarea no se tilda y SC-002 sigue abierto**: repetir la corrida con MinIO (comando en la evidencia).
- **B604**: la medición no mostró ningún cuello que optimizar y no se cambió nada por performance. **SC-001 sigue pendiente** hasta la UI y un usuario en celular.
- **B605**: con PostgreSQL real; el protocolo con MinIO real lo cubre `TestSendQuote_RealStorage` (fase 5).

**Checkpoint**: make check + Redocly + code-reviewer. Evidencia autónoma y pendientes manuales visibles. SC-002 solo se cierra si cumple medición completa; nunca se cierra finanzas por entregar el núcleo.

### Fase 7 — Aprobación con libro y cuotas reales (BLOQUEADA)

**Dependencias**: conjunto 005 aprobado; implementación real de 006 (Operation, tombstone, protocolo de anulación) y 007 (ApprovalLedger, ApprovalGuard, fuente approved_quote); 004 fase 7 (FinanceSnapshot con Source, CommercialLinks compuesto) y fase 8 (ApplyQuoteApprovalInTx) con make check/code-reviewer; PA-1/PA-2 respondidas o defaults aceptados. Confirmar compatibilidad de puertos consumidores con el código real antes de escribir el de 005. Una interfaz o bandera true no satisface esta puerta.
**Objetivo**: quote, alternativas, Operation única, fuente, entrada cliente, plan y auditorías en una db.Tx.
**Prueba independiente**: aprobación con cuotas precargadas y rollback completo ante fallo de cuota.

- [ ] **T-005-B701 [T]** — Red de reglas y permiso. Trazabilidad: US-4.2–4.4/4.7/4.10, FR-007/008/011/016/017, P-4, ADR-035/038/041/042/045, INV-9/10/11/12/21.

| Caso | Resultado esperado |
|---|---|
| Admin sent vigente sin fuente; Operador | Permite Admin; 403 Operador antes de recurso aun con quotes.manage. |
| Draft/cancelled/discarded/invalidado; expired sin/con confirmación | Estados no aprobables 409; excepción solo por fecha, nunca por invalidación. |
| Moneda/cliente incompatibles o ida y vuelta | 409 sin deuda; comparar vigencia además de moneda actual. |
| Otro approved, fuente ongoing vigente (PA-1 default) o approved_quote vigente | 409 y fuente única, sin dos deudas base; capabilities.approve false con motivo de fuente. |
| Referencia omitida/null/positiva en otra moneda/0/misma moneda/exceso | Opcional informativa; inválidos 422, sin tasa persistida. |
| Plan omitido/presente/null/vacío y fechas sin resolver | Omitido conserva; presente forma exacta de 004; null/vacío/fecha inválida rechazan. |
| ApprovalFact enviado a ApprovalLedger | Total = total del QuoteDocument (no del cliente), moneda del documento, OriginCommandID = request_id, EffectiveOn = día local (PA-2 default); nunca un monto calculado por 004 o enviado por el cliente. |
| Oferta de mover etapa | Sin movimiento implícito; comando posterior de 004 usa revisión nueva. |

**Green**: total de documento y ApplyQuoteApprovalInTx siempre, sin PUT HTTP. **Refactor**: una autoridad financiera.
- [ ] **T-005-B702** — Implementar coordinación con proveedores reales y solicitud completa; auditorías propias y alternativas preservadas en la misma tx; migración de fase 7 (CHECK owner-kind quote/quote_approval, quote_approvals con FK a operations, FK de project_financial_sources a quotes/quote_documents) (mismas referencias).
- [ ] **T-005-B703 [T]** — Red de **integración real obligatoria 004+005+006+007**, sin mocks de los módulos probados. Esta tabla cubre cada obligación posterior al checkpoint de 004 fase 8:

| ID | Caso real | Resultado esperado |
|---|---|---|
| I-01 | Sin plan | Una aprobación, alternativas activas descartadas y enlaces revocados; una Operation owner quote/kind quote_approval, una fuente approved_quote y una entrada cliente +total, ApplyQuoteApprovalInTx llamado, revisión de project +1, ninguna caja ni CashBook y plan anterior conservado. |
| I-02 | Con importes y porcentajes precargados | 004 materializa contra monto recién aprobado en 007 (SnapshotInTx con esa OperationID); centavos exactos y advertencia de diferencia si corresponde, sin deuda adicional. |
| I-03 | Plan anterior e historia, con/sin reemplazo | Presente cierra versión previa sin perder cabecera/items/base/autor/UTC; omitido conserva vigente. |
| I-04 | Falla cada escritura de 005: aprobación, estado, cada alternativa/enlace, comando/evento | Rollback de los cuatro módulos; estado, operación, deuda, plan, revisiones y auditorías anteriores intactos. |
| I-05 | Falla operación, fuente, entrada cliente o auditoría de 007 | Ninguna aprobación ni retiro de alternativas confirmado. |
| I-06 | Falla snapshot de 004, cierre de plan, cabecera, cada cuota o revisión de project | Rollback total y plan anterior intacto, sin éxito parcial. |
| I-07 | Falla cualquiera de las auditorías de 005/004/007 | El único runner revierte todas las escrituras, incluidas las otras auditorías. |
| I-08 | Replay inmediato y tras editar el plan después | Mismo recibo; ninguna deuda nueva ni reemplazo del plan editado. Reconocer antes de revisiones actuales o proveedores. |
| I-09 | Mismo request con otro plan/referencia/cuerpo/actor | 409 sin tocar efecto original ni filtrar datos ajenos. |
| I-10 | Dos aprobaciones simultáneas del mismo u otro quote, misma revisión o vieja | Un ganador, fuente/deuda única y alternativas coherentes; perdedor 409. |
| I-11 | COMMIT incierto confirmado/rollback probado/no determinable, con barrera antes del COMMIT | Reconciliar por solicitud de 005 tras tomar el Project; no repetir callback, deuda ni plan; desconocido 503. |
| I-12 | Cambio de cliente concurrente con aprobación | Cliente fijo tras emisión, cambio 409; ninguna deuda en otro cliente. |
| I-13 | Envío, vencimiento, descarte/cancelación y cliente erróneo | Guarda histórica true, causa obligatoria conservada y otro proyecto para corregir. |
| I-14 | Cambio de moneda concurrente con aprobación | Si cambio gana, invalida y no aprueba; si aprobación gana, vínculo comprometido bloquea moneda. Mismo LockProject. |
| I-15 | Sent/expired, cambio de moneda y vuelta | Invalidación/revocación irreversibles, PDF/moneda históricos; confirm_expired no rehabilita. |
| I-16 | Reemisión después de invalidación | Identidad/documento/enlace y fechas created/sent/valid_until propios, nunca reutilizados. |
| I-17 | Falla cada draft/invalidación/revocación/moneda/historia/auditoría con proveedor real compuesto | Rollback multimódulo completo; completa B503 con libro y plan reales, sin adaptador vacío. |
| I-18 | Hechos originales anulados y versiones retiradas de plan | HasCommittedLinks true; saldo cero no habilita cliente/moneda. |
| I-19 | Archivo concurrente o proveedor instalado fallando | Resultado serial válido o 409; fallo 503 sin falso cero ni partes confirmadas. |
| I-20 | Correlación de 007 con el mismo request en otra tx forzada | UNIQUE origin_module+origin_command_id rechaza el segundo efecto; ningún `operation_commands` para la aprobación; quote_commands es el único recibo. |
| I-21 | `POST /operations/{id}/void` y `/operations/{id}/attachments` sobre la operación de la aprobación | 409 invalid_state sin tombstone, comando ni auditoría (006 V9/F10); la aprobación sigue vigente. |
| I-22 | FK y CHECK de la migración de fase 7 | operations acepta (quote, quote_approval) y rechaza otro kind con owner quote; quote_approvals no apunta a una operación de otro dueño; la fuente no apunta a un documento inexistente o de otro proyecto. |
| I-23 | Total del documento distinto de la base de la fuente (inyección en el borde) | 500 de integridad con alerta, rollback total, ningún ajuste automático. |

**Green**: PostgreSQL y servicios 004/005/006/007 reales. Se puede sustituir Clock e inyectar fallos en bordes de escritura/audit; no sustituir libro, operación, plan u orquestador. **Refactor**: un protocolo de locks y replay, sin reparar operaciones partidas por HTTP.
- [ ] **T-005-B704** — Conectar composición real, guards e historia y registrar evidencia I-01…I-23 (mismas referencias).

**Checkpoint bloqueante**: make check + Redocly + code-reviewer independiente; I-01…I-23 reales verdes. Solo entonces activar approve. Los dobles de T-004-B803 no cierran esta integración ni permiten cuotas guardadas después en otra tx.

### Fase 8 — Anulación íntegra de aprobación (BLOQUEADA)

**Dependencias**: fase 7, P-4 A decidida, delta RetireQuoteApprovalInTx de 004 F 8 aprobado/implementado, aprobación técnica AP-T1 (plan DD-15: Prepare de caja vacío dentro de VoidQuoteApprovalInTx y guarda defensiva de 007) y VoidQuoteApprovalInTx/ApprovalGuard reales de 007 sobre el protocolo de anulación de 006. Cualquier hueco vuelve al arquitecto.
**Objetivo**: anular con causa, preservando coherencia e historia.
**Prueba independiente**: anular sin cobros ni ajustes, comprobar tombstone de la operación, plan retirado con versiones y estado sent/expired; con cobro, comprobar bloqueo.

- [ ] **T-005-B801 [T]** — Red de guardas. Trazabilidad: US-4.5/4.6/4.8/4.9/4.11/4.12, FR-015/016/017/019, BR-07, P-4, ADR-035/038/041/042/045, INV-13/14/19/20.

| Caso | Resultado esperado |
|---|---|
| Sin cobros ni ajustes vigentes, motivo válido | Tombstone único de la operación original con motivo/autor/UTC, sin caja; fuente y entrada dejan de contar; quote sent o expired derivado. |
| Cobro parcial/total/excedente ARS/USD/cheque | 409 hasta anular cada cobro vigente (y recargarlo a cuenta u otro proyecto si corresponde). Error sin saldos/cuentas sensibles. |
| Cobro vigente compensado por rechazo de cheque, o neto cero | Sigue bloqueado: rechazo no es Void del cobro. |
| Cobros anulados (recargados o no a cuenta); cobro a cuenta fuera del proyecto | Permite si demás guardas cumplen; a cuenta no bloquea este proyecto. |
| Ajuste vigente/anulado y costos vigentes | Vigente bloquea por P-4 A decidida; anulado no; costos no bloquean ni se anulan. |
| ApprovalGuard con SourceOperationID distinto de la aprobación vigente | 500 de integridad con alerta, sin tombstone ni retiro. |
| Motivo vacío/excesivo, Operador, approval_id viejo o ya anulado | 422/403 antes de recurso/409, sin mutación (no no-op en esta ruta). |
| Proyecto archivado y plan vigente con versiones anteriores | Corrección permitida; cerrar plan como removed, preservar acuerdo/historia, sin restaurar proyecto ni cambiar etapa. |
| Sin plan vigente | Ningún cierre de plan; project.revision +1 una sola vez. |
| Alternativas descartadas, enlace propio activo/revocado, referencia anterior | No reactivar alternativas o enlaces; referencia permanece solo en historia anulada. |

**Green**: hechos vigentes y plan según P-4, misma tx. **Refactor**: nunca usar collected==0 como prueba de ausencia de cobros.
- [ ] **T-005-B802** — Implementar void de quote/007 y retiro de plan de 004 aprobados, cierres/causa/revisiones/auditorías sin tocar costos/caja; preparación de referencias propias antes de los locks según DD-15 (mismas referencias).
- [ ] **T-005-B803 [T]** — Red real de 004/005/006/007, y 010 si sus cobros están instalados. Trazabilidad: BR-04/07, DD-15, ADR-042/043, INV-11/13/14/18/19/20/22.

| Caso | Resultado esperado |
|---|---|
| Falla cierre de aprobación, quote, evento, comando, audit de 005; guarda/Prepare/Validate/tombstone/Apply/audit de 007/006; plan/revisión/audit de 004 | Rollback completo, tombstone incluido; aprobación, deuda y plan originales vigentes, sin partes anuladas. |
| Void contra cobro concurrente, anular y recargar, otro void o reaprobación, misma revisión | Solo orden serial válido bajo el Project; ningún cobro vigente queda con void indebido y un solo cierre/recibo. |
| Void concurrente con un cobro de otro proyecto de la empresa | Ambos terminan; el void espera CashBook un instante sin deadlock (orden projects → quotes → CashBook). |
| Orden acordado de preparación y locks (DD-15), observado con pg_locks y puntos de pausa en los bordes: otra tx retiene CashBook; otra tx retiene el Project | Antes del primer lock, 005 ya leyó sin locks sus referencias propias (quote, proyecto, cliente, aprobación y operación); luego toma rol → Project → quotes; `PrepareVoidInTx` corre dentro de VoidQuoteApprovalInTx sin tomar locks y devuelve listas vacías; CashBook se toma solo en `ValidateVoidInTx`. Con CashBook retenido, el void espera ahí ya teniendo Project y quotes; con el Project retenido, espera antes de tener CashBook. Ningún lock de proyecto, rol o cuenta posterior a CashBook. |
| `PrepareVoidInTx` devuelve referencias no vacías para la operación de la aprobación (fallo inyectado en el borde de cash) | ErrIntegrity antes de `ValidateVoidInTx`: sin CashBook ni otro lock nuevo, rollback total, 500 con alerta, aprobación vigente. |
| Referencias propias preparadas que cambian antes del lock (otro void o reaprobación concurrente) | Revalidación bajo el Project: 409 sin escritura; nunca se toma un Project o rol distinto del preparado. |
| Replay después de cambios de plan/quote o nueva aprobación | Recibo original, sin anular aprobación nueva ni retirar plan nuevo. |
| Mismo request con motivo/approval_id/cuerpo/actor distinto | 409 sin repetir efectos ni revelar ajenos. |
| COMMIT incierto confirmado/rollback probado/desconocido, con barrera antes del COMMIT | Reconciliación por request tras tomar el Project; sin segundo void; desconocido 503. |
| Cierre de QuoteApproval y tombstone | Ambos o ninguno en cada caso de la tabla (INV-20). |
| Reaprobar documento válido después de void y cambiar identidad luego | Nueva operación/aprobación, nunca desanular; historia financiera/cuotas mantiene guarda de 004. |

**Green**: módulos reales; inyección de fallos solo en bordes. **Refactor**: misma jerarquía de locks/replay que aprobación/cobro.
- [ ] **T-005-B804** — Integrar void real, evidencia y mantenimiento; habilitar capacidad solo tras checkpoint, sin aprobar specs ajenas ni editar ADR Accepted (mismas referencias).

**Checkpoint**: make check + Redocly + code-reviewer, guardas/concurrencia/rollback/orden de locks reales, delta de 004 y AP-T1 aprobados. No cerrar con dependencias pendientes.

### Contrato 0.2.0 — nombre del autor en el retiro y en la aprobación

**Origen**: revisión de la interfaz de 005, cambio aditivo de respuesta aprobado por el usuario el 2026-12-28. QuoteRetirement suma `actor` y QuoteApprovalMetadata suma `approver`, ambos con Author {id, name} de 004 (nombre actual del usuario de la empresa, también si está desactivado). `actor_user_id` y `approved_by` se conservan y deben coincidir con actor.id y approver.id. No cambia ninguna tabla: los ids ya se guardan en quote_events.actor_user_id y quote_approvals.approved_by (data-model §3.8 y §4).

**Ubicación y fase**: esta sección está aparte para no tocar los bloques de fase que modifica en paralelo la rama de DD-16/B107/B108. Cada tarea se ejecuta dentro de la fase indicada, antes de su checkpoint y con la misma exigencia, igual que si estuviera escrita en ella. Al mergear ambas ramas se puede mover cada tarea a su fase sin cambiar el contenido.

**Fase 1 (PR #155)**: no cambia comportamiento. En esa fase last_retirement y approval son siempre null y no hay nombre que resolver. Solo sube la versión del contrato que carga contract.Documents a 0.2.0. Si el PR se mergea antes que este cambio, nada se rompe: ninguna respuesta de fase 1 ejercita esos esquemas con valor.

- [x] **T-005-B305 [T]** (fase 3, antes de su checkpoint) — Red del autor del retiro. Trazabilidad: US-1.9/4.1, FR-001/009/012/017, contrato 0.2.0 QuoteRetirement.actor, INV-9. Ejecutada en los PR #165 (AU-01) y #166 (AU-02 a AU-05), y #178 (AU-10 y AU-11, con la fase 5); AU-12 sigue en su fase.

| Caso | Entrada / condición | Resultado esperado |
|---|---|---|
| AU-01 | Descartar y cancelar; leer GET quote, lista y QuoteResult del comando | last_retirement.actor = {id del usuario que retiró, nombre actual}; actor.id = actor_user_id |
| AU-02 | El autor cambia de nombre o se desactiva después del retiro | Nombre actual, también desactivado; nunca vacío ni null |
| AU-03 | Lista de 100 presupuestos con retiros de autores repetidos | Un lote de autores por respuesta con ids distintos, ninguna consulta por presupuesto; sin email, rol ni credenciales |
| AU-04 | El proveedor de autores falla; un id con FK válida falta en el lote | 503 de la respuesta entera; ausencia 500 de integridad; nunca nombre vacío ni fila parcial |
| AU-05 | Replay de descarte o cancelación tras renombrar al autor | Recibo idéntico; quote del resultado es la lectura actual con el nombre nuevo |
| AU-10 (fase 5, con B501) | Revocar el enlace de un enviado | last_retirement de tipo link_revoked con actor = quien revocó; actor.id = actor_user_id |
| AU-11 (fase 5, con B503) | Un Admin cambia la moneda del proyecto en 004 y 005 invalida el presupuesto | last_retirement de tipo currency_invalidated con actor = quien cambió la moneda en 004, no el autor del presupuesto |
| AU-12 (fase 8, con B801) | Anular una aprobación | last_retirement de tipo approval_voided con actor = quien anuló |

  **Green**: actor resuelto en la misma tx de lectura, por lote, sin JOIN de quote/store con users. **Refactor**: un solo resolvedor de autores para quote, lista y QuoteResult.
- [x] **T-005-B306** (fase 3) — Implementar la resolución por lote con el puerto de autores de identity (AuthorsInTx, el que ya consume 006) compuesto en app; DTO actor y contrato 0.2.0 registrado. Los otros tipos de retiro reutilizan este resolvedor sin tarea propia; cada uno se prueba con su caso: AU-10 (link_revoked) dentro de B501 y AU-11 (currency_invalidated) dentro de B503, en la fase 5, y AU-12 (approval_voided) dentro de B801, en la fase 8. Ejecutada en el PR #165.
- [ ] **T-005-B705 [T]** (fase 7, antes de su checkpoint bloqueante) — Red del autor de la aprobación. Trazabilidad: US-4.2, FR-007/017, contrato 0.2.0 QuoteApprovalMetadata.approver.

| Caso | Entrada / condición | Resultado esperado |
|---|---|---|
| AU-06 | Aprobar; leer GET quote, lista y QuoteResult | approval.approver = {id del Admin que aprobó, nombre actual}; approver.id = approved_by |
| AU-07 | El aprobador se desactiva después | Nombre actual del desactivado, nunca vacío |
| AU-08 | Página con aprobaciones y retiros de los mismos usuarios | Un solo lote de autores para approver y actor juntos |
| AU-09 | Replay de la aprobación | Mismo recibo; approver de la lectura actual |

  **Green**: mismo resolvedor de B306. **Refactor**: sin segundo camino de lectura de usuarios.
- [ ] **T-005-B706** (fase 7) — Implementar approver en el DTO con el resolvedor de B306 (mismas referencias).

Trazabilidad de esta sección: contrato 0.2.0 (revisión de interfaz 2026-12-28), US-1.9/4.1/4.2, FR-017 → B305/B306 (fase 3), B501/B503 (fase 5), B705/B706 (fase 7), B801 (fase 8). La tabla general de abajo no se edita en este cambio para no chocar con la rama de DD-16; se puede sumar la fila al mergear.

### Trazabilidad

| Referencia | Tareas |
|---|---|
| US-1, FR-001/002/003/010/013, BR-01/04 | B101–B106, B201–B204, B301–B304 |
| US-2, FR-004, P-3, ADR-029 | B201/B202/B401/B402 |
| US-3, FR-005/006/014/018, ADR-036/039/040 | B401–B404, B501–B506, B601–B606 |
| US-4, FR-007/008/009/011/015/016/019, BR-07, ADR-035/038/042/045 | B107/B108, B205/B206, B301/B302, B503/B504, B701–B704, B801–B804 |
| Vínculos comerciales de 004: recodificación de borradores y cobertura de la guarda (US-4.8, DD-16, ADR-048, INV-7/23/24) | B107/B108, B203/B204, B303/B304, B503/B504, I-17 |
| Admin/Operador, FR-017, ADR-013/041 | B103/B104, B501/B505, B601, B701/B801 |
| Reconciliación INV-18 (INV-20 de 007) | Casos comunes, B101/B102, B203/B204, B301, B501, B605, I-11, B803 |
| Orden de preparación de la anulación, DD-15/ADR-043, AP-T1 | B802/B803 |
| Obligación completa de 004 fase 8 | B703, I-01…I-23 y checkpoint real |
| SC-001 | B505/B506/B603/B604 y futura UI/usuario móvil |
| SC-002 | B401/B402/B603/B604; publicación completa medida, objetivo todavía no verificado |

La sección Frontend corresponde a frontend-architect en su propia invocación. Este documento contiene solo Backend.
