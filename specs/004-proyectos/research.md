# Research: Proyectos (backend)

**Spec**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md) · **Fecha**: 2026-12-09
**Estado**: Decisiones aprobadas por el usuario el 2026-12-09: P-1…P-6 A, con precisión de enviados/moneda e historial de versiones.

Criterios: una entrega operativa útil, autoridad única del dinero, aislamiento real, fronteras de ADR-001 y simplicidad para Go intermedio. Se leyó código local, no se evaluaron nuevas versiones por internet ni se proponen dependencias nuevas. Los objetivos de performance se verifican en una medición base, no resultados actuales.

## R-1 Partición de la entrega → P-1, DD-1, ADR-035

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **004 operativo con capacidades financieras explícitas y activación posterior** | Tablero y archivos útiles antes de caja; contratos del proyecto completos sin duplicar el libro | Elegida; las fases monetarias necesitan volver tras aprobar las specs dependientes; un 409 documentado distingue falta de capacidad de cero |
| Esperar proyectos y finanzas juntos (P-1 B) | Primer uso con toda la información reunida | Posterga tablero y requiere coordinar una revisión/entrega mayor |
| Dinero primero, luego proyectos conectados (P-1 C) | Prioriza registrar cobros/cuentas | Posterga tablero/bitácora y cambia el orden de construcción |
| Guardar monto/cobrado locales y sincronizar luego | Parece autónomo | Descartada: dos autoridades, migración y fallas de doble escritura; contradice dominio/constitución |

La propuesta no degrada un fallo del libro a cero ni hace una operación financiera asincrónica. El usuario eligió tablero primero; la partición técnica es consecuencia. Orden A sin ciclo:006/007 → 004 fase 7 → 004 fase 8 →aprobación 005. Preparación/PDF de 005 puede ser anterior; aprobar espera libro y guardado de cuotas.

## R-2 Módulo y fronteras → DD-2

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **`internal/project` con tipos, servicio, HTTP y store propios** | Nombre de ADR-001; dueño claro de proyecto/plan/bitácora | Elegida; puertos transaccionales para datos ajenos |
| Agregarlo a party/settings | Menos wiring | Descartada: proyecto tiene vida e historial propios, distinto de contacto/configuración |
| Leer tablas ajenas en project/store | JOIN fácil | Descartada: rompe ADR-001; proveedores exponen referencias y lecturas por lote |
| Servicios distribuidos y eventos | Independencia de despliegue | Descartada: no hay necesidad y rompe el monolito decidido |

## R-3 Etapas en uso → P-2, DD-3, ADR-034

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Bloquear retiro/cambio de tipo cuando sea etapa actual; snapshots en historial** | No reclasifica proyectos sin acción; historial estable ante renombres | Elegida; agrega `settings.StageUsage` y dos errores 409 con código existente |
| Trasladar proyectos al retirar etapa | Siempre se limpia el pipeline | Otra operación masiva en 002, con locks e historial para cada proyecto |
| Permitir retiro y referenciar etapa eliminada | Cero cambio a 002 | Tablero no ofrece la etapa de proyectos actuales; pide políticas de restauración y agrupación adicionales |
| Copiar pipeline completo por proyecto | Independencia | Se deja de reutilizar configuración del tenant |

`settings/stages.go` actualmente no consulta uso. El cambio está aprobado; su implementación se realiza en 004 fase 2, no existe todavía.

## R-4 Concurrencia de referencias → DD-4

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Locks de proveedores `FOR NO KEY UPDATE`, orden global y revisión de proyecto** | Respeta barrido vigente y evita FK/locks fuertes; serializa chequeo y uso | Elegida; algo de contención por settings y cliente |
| `FOR SHARE` según anticipación de 003 §4.6 | Más lectores paralelos | No compatible con `rowlocks_test.go` actual. No se usa sin rediseño del protocolo global |
| Leer, validar y después insertar sin lock | Simple | Carrera con retiro de rol, archivo de cliente y cambio de pipeline |
| Solo FK | Integridad referencial | FK no prueba `removed_at/deleted_at/archived_at` |

Los proveedores no abren transacciones cuando reciben `db.Tx`. Un conflicto por revisión es rechazo recuperable por recarga, no reintento automático de un cuerpo mutante.

## R-5 Retiro y cambio de identidad → P-3, DD-5, ADR-034

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Archivo único; corrección temprana y cliente fijo desde primer envío; moneda con historial** | Historia siempre resoluble y corrección temprana | Recomendada; puertas de consulta a presupuestos y finanzas |
| Borrar sin referencias | Limpia errores | Un segundo concepto de retiro y un proveedor por spec futura; se descarta por simplicidad |
| Identidad siempre fija | Invariante más simple | Impide corregir una elección errónea antes de trabajar |
| Transferir deuda al cambiar cliente | Flexibilidad tardía | Otra operación financiera todavía no especificada |

El guard de `party.RoleUsage` no reemplaza `RoleBalances`: ambos se evalúan y se conserva su orden/semántica. P-3 aprobada fija cliente desde cualquier envío, incluso vencido/descartado/cancelado: error se corrige por cancelación/anulación con causa obligatoria en su dueño y proyecto nuevo, sin trasladar deuda. Moneda conserva guarda financiera de A; con enviados sin vínculos monetarios, el cambio InTx invalida aprobación/revoca enlaces y guarda anterior/nueva/autor/UTC/motivo. Se descarta editar la propuesta enviada porque alteraría lo que recibió el cliente; un presupuesto nuevo en 005 tendrá creación/envío/vencimiento propios. Volver a la moneda anterior no rehabilita el viejo. Motivo obligatorio en todo cambio efectivo es la regla mínima uniforme de trazabilidad.

## R-6 Numeración y reenvíos → DD-6

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Contador por tenant y UUID de solicitud para crear recursos** | Número humano independiente del id; reenvío no duplica alta, nota, ajuste o archivo | Elegida; se conserva huella tipada del pedido y resultado mínimo por recurso |
| Secuencia global SQL | Barata | No es correlativo por empresa |
| `MAX(number)+1` sin mutex | Nada extra | Carrera entre altas |
| Idempotency-Key HTTP genérica y caché de respuestas | General | Nueva infraestructura sin necesidad; una fila propia por recurso basta |

El UUID de solicitud es generado por el cliente y solo identifica un comando; nunca se usa como autorización. Misma solicitud con contenido distinto da conflicto; actor distinto también. Se retiene mientras viva el recurso, no una ventana que luego permitiría duplicarlo.

## R-7 Búsqueda y paginación → DD-7, ADR-032/033

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Fold de nombre/dirección, contenido por empresa, limit/offset** | Reutiliza función ya probada; número también buscable; 20 filas por defecto | Elegida; consultas por tenant a medir primero con la muestra representativa de NFR-001;003 sirve de referencia con 10.000 terceros |
| `pg_trgm` ya | Índice para contenido | Extensión sin evidencia de necesidad; reevaluar solo si falla la medición base y consultas/índices no alcanzan |
| Descargar tablero entero | Una llamada | Respuesta sin tope; evita paginar solo en empresas pequeñas |
| Snapshot/cursor para tablero | Páginas estables | Más complejidad de interacción; offset puede repetir/saltar con altas y se documenta |

`GET /projects?q=` exige extender la verificación de no registrar query strings; la SPA nunca pone nombres/direcciones en su URL (ADR-033). Cada columna se pagina con `stage_id` y conserva filtros; no hay un endpoint que devuelva todas las tarjetas.

## R-8 Dinero y fuente del monto → DD-8, ADR-029/035

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Money compartido y SignedMoney local para derivados; libro único** | Exactitud y clientes sin pérdida de enteros | Elegida; límites de agregados comprobados antes de responder |
| `float64`, decimal/numeric o moneda implícita | Cómodo para porcentajes | Prohibido por constitución y ADR-029 |
| Saldo persistido en projects | Consulta barata | Estado redundante no recalculable sin protocolo nuevo |
| Moneda base de empresa para todo | Un solo total | Destruye importe acordado en USD y mezcla monedas |

El proveedor financiero retorna monto base y ajustes/cobrado efectivos desde hechos vigentes en la misma transacción de lectura; 004 calcula presentación sin consultar `ledger/store`. El alta en curso pertenece a la operación de 007, coordinada desde 004; no hay caja ni outbox financiero.

## R-9 Cuotas → P-4, DD-9

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Materializar centavos al guardar; cobertura derivada FIFO por fecha/posición** | No cambia el acuerdo al ajustar monto; anulaciones/rechazos se reflejan solos | Recomendada; cada respuesta deriva cobertura y fecha local |
| Porcentajes dinámicos | Siempre suma porcentaje del monto | Cambia cuotas sin consentimiento; cambia vencidos históricos |
| Tabla de aplicaciones a cada cobro | Auditoría de imputación específica | La spec solo pide orden automático, no selección ni conciliación por cuota; duplicaría datos de 007 |
| Exigir suma exacta | Simplifica reporte | La spec permite diferencia tras ajustes; bloquea acuerdos parciales |

Se usan porcentajes de 0,01–100,00 % por cuota (basis points 1–10.000) e intermediarios enteros sin desbordes. Sumar cuotas y agregados está limitado al rango seguro; ninguna suma mezcla monedas. Para reportes se emite una proyección acotada al saldo real, no una suma ciega del plan.

La precisión aprobada de P-4 conserva todas las versiones: cerrar anterior como replaced/removed e insertar nueva, sin DELETE, permite reconstruir fechas/importes y quién/cuándo cambió el acuerdo. Solo la vigente calcula cobertura/proyección; historia expone cuotas originales, sin reconstrucción artificial del cobrado pasado. Se descarta conservar solo la vigente con item_count en auditoría: pierde el acuerdo anterior y ya no cumple el pedido. Se descarta event sourcing: dos tablas con cierre único bastan.

La aprobación con plan no usa dos guardados:005 consume ApplyQuoteApprovalInTx de 004 dentro de su db.Tx (plan§4.7). Se descarta aprobar primero y llamar después al PUT por permitir estado parcial; la validación/materialización pertenece a 004 y la identidad de solicitud a 005. Fase 8 de 004 prepara la frontera; la prueba real de los tres módulos queda exigida a la fase de aprobación 005.

## R-10 Adjuntos y dependencia S3 → P-5, DD-10, ADR-036

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Reusar ObjectStorage y subida/descarga autenticadas vía backend** | Respeta ADR-011; un solo control tenant/autor | Recomendada; hasta 15MiB pasan por Go con lectura acotada y cancelación; sin nuevas cuotas de cantidad, slots o plazo fijo |
| URLs prefirmadas | Descarga/subida sin transferir por Go | Cambia acceso decidido, entrega secretos temporales y requiere cuarentena/CORS; no necesario |
| `bytea` en PostgreSQL | Transacción única con bytes | Base y backups grandes; contradice elección S3 |
| Otro bucket/adaptador por módulo | Aislamiento de infraestructura | Más configuración sin requisito; prefijos y referencias autorizadas alcanzan |

Validar firma, tamaño y encabezado de imagen no vuelve seguro un PDF. Se entrega como descarga con MIME fijo/nosniff y nombre generado. No se afirma que haya antivirus ni eliminación de EXIF; el riesgo y alternativa B están en P-5. El adaptador actual solo tiene Put/Get/Delete, sin List: una limpieza masiva no se puede fingir con esa interfaz.

## R-11 Confirmación incierta y compensación → DD-11, ADR-036

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **Put antes de confirmar referencia; comprobar resultado tras COMMIT incierto y limpiar solo si se sabe que no se confirmó** | Nunca borra bytes que podrían estar referenciados | Elegida; relectura bloqueante por recurso/solicitud, huérfanos aceptados si no hay certeza |
| Borrar ante cualquier error de transacción | Menos huérfanos | El COMMIT pudo haber confirmado; deja una referencia rota |
| Commit de referencia y después Put | Una transacción breve | Referencias confirmadas apuntan a objetos inexistentes si S3 falla |
| Transacción distribuida con S3 | Atomicidad ideal | No existe en el puerto ni es necesaria a esta escala |

`tenant/logo.go` ya resuelve el resultado incierto con relectura bloqueante. Para adjuntos se usa identidad estable por solicitud, no se copia sin adaptar el reemplazo de un único logo.

## R-12 Permisos y datos sensibles → P-6, DD-12

| Opción | Beneficio | Costo / motivo |
|---|---|---|
| **projects.manage para operativa; balances.view para resumen; financial_operations.manage para altas/crear ajustes; balances.view para leer su detalle comercial (P-6 A); movements.void para anular; project_costs.view para costos** | Usa la matriz real de 16 permisos, sin otro enum ni chequeos por rol dispersos | Elegida; autoría de adjunto es regla fina adicional |
| Un endpoint de ficha con todo y ocultar en UI | Un pedido | Fuga de costos al Operador en JSON; descartada |
| Permiso nuevo por cada subrecurso | Máxima granularidad | Roles no configurables en MVP, sin necesidad |
| Adjuntos operativos con visibilidad financiera seleccionable | Un repositorio documental | Más conceptos y posibilidad de clasificación errónea; comprobantes se guardan en el módulo financiero |

P-6 A aprueba compartir el detalle comercial de adicionales/bonificaciones porque 001 ya permite al Operador aprobar, cobrar y ver saldos. Alternativas:solo total (menos detalle, necesita ayuda para explicar diferencias) o importes sin concepto/autor/motivo (reconstruye cuenta sin explicación). Bajo A,GET usa balances.view y conserva el DTO comercial; POST/anulación siguen con permisos administrativos. Son textos libres compartidos, sin clasificación automática: no se agrega acceso a recursos de costos/sueldos/caja. Cuotas de cantidad/slots/tiempo de archivos y carga sostenida quedan diferidas ante evidencia de uso/hosting; no son gates del MVP.

## R-13 Dependencias y validación → DD-13

Se conservan chi, pgx/sqlc, goose, UUIDv 7, libopenapi, minio-go, `testing` nativo y `textsearch`. `testify` figura indirectamente en go.mod, pero no se adopta como framework. `web/package.json` fija Redocly 2.64.0; su CLI ya instalada puede validar este YAML sin instalar ni regenerar frontend. `make lint` no valida por sí solo un contrato nuevo que todavía no esté en `contract.Documents`: por eso se necesita lint específico hoy y prueba de contrato durante implementación.

## Evidencia local y discrepancias

- `go.mod`: Go 1.27, toolchain 1.27.4; chi 5.3.2, pgx 5.11.0, minio-go 7.3.0, goose 3.28.0; no se cambian.
- `internal/settings/stages.go`, `service.go`, `store/stages.sql`: mutex de settings por tenant y borrado lógico; no hay StageUsage.
- `internal/party/roles.go`, `service.go`, `store/roles.sql`: RoleBalances/NoLedgers y locks existentes; no hay guard de proyectos.
- `internal/testsupport/queryrules/rowlocks_test.go`: solo NO KEY UPDATE en destinos de FK; la anticipación FOR SHARE de 003 §4.6 no refleja esa regla ejecutable. 004 respeta la regla ejecutable.
- `internal/tenant/logo.go` y `platform/objectstore/s3.go`: subida privada, reconciliación de COMMIT y puerto Put/Get/Delete; no listado ni miniaturas.
- `README.md` dice solo backend 001 implementado, pero existen migraciones 00010/00011, rutas y pruebas de 002/003. Hallazgo fuera de alcance: no se altera README aquí.

## Medición base de rendimiento

Se conserva una sola sesión barata secuencial, con 20 calentamientos excluidos y 200 medidas por operación; p95 por rango más cercano, posición 190/200, sin mezclar operaciones. Replica el criterio de muestra de 003 T-003-B801 y evidencia run2, sin copiar su volumen ni imponer tasa sostenida o tres corridas. Se descartan 50 solicitudes totales repartidas:12–17 por operación hacen p95 casi igual al máximo y muy sensible a un único valor. Operativo 600 medidas y financiero 200 al activarlo bastan como estimación base local; no constituyen garantía estadística ni prueba de capacidad. Se repite solo bloque afectado si falla o cambia.

## Mantenimiento

Una variante de P-n obliga a reevaluar la fila R-n asociada, DD, ADR, esquema, contrato y casos TDD del mismo cambio. Una dependencia nueva requiere verificar su documentación primaria y registrar ADR antes de adoptarla. Las decisiones de este research están aprobadas; aprobación de diseño no es evidencia de implementación ni de las specs dependientes.
