# Plan técnico (backend): Proyectos

**Spec**: [spec.md](spec.md) · **Fecha**: 2026-12-09 · **Autor**: backend-architect
**Estado**: Aprobado (2026-12-09), con P-1…P-6 A y precisiones de cliente/moneda y versiones del plan. Aclaraciones del 2026-12-10 (revisión del PR #132) y barrido horario de limpieza de adjuntos (ADR-037, decisión del usuario del 2026-12-10) en §19. El avance de la implementación está en [tasks.md](tasks.md). Checkpoint documental del 2026-12-09: Redocly sin errores (1 aviso `info-license`, igual que 003), `make lint` y `git diff --check` en verde.

## 1. Constitution Check

| Principio | Estado | Evidencia / condición |
|---|:---:|---|
| I. Simplicidad | ✅ | Un módulo project, proveedores existentes y S3 existente. Núcleo usable sin libro; sin colas nuevas, CQRS, caché ni microservicios. La limpieza horaria de adjuntos retirados (ADR-037) es una tarea más del Dispatcher que ya corre en crm serve, no un proceso ni una cola nuevos. Alta normal es un pedido, archivo un concepto único. |
| II. Configuración genérica | ✅ | Reusa stages y labels por tenant de 002; no etapas/nombres codificados por rubro. |
| III. Aislamiento | ✅ | tenant_id y filtros en todas las tablas/queries, FK compuestas, RLS FORCE; barridos DB/HTTP y objetos privados con prefijo autorizado. |
| IV. Dinero | ✅ | Money de ADR-029, int64/ARS/USD, rangos seguros y operaciones transaccionales con proveedor de 007. No float, no cambio persistido, no saldos duplicados, no movimiento editable. |
| V. SDD | ✅ | Spec y plan aprobados por el usuario el 2026-12-09; P-1…P-6 resueltas. Implementación por fases/tasks y aprobación propia de dependencias. Este cambio solo documenta. |
| VI. Tests primero | ✅ | tasks.md define Red/Green/Refactor antes de cada implementación, con PostgreSQL/S3 reales donde corresponde y contrato canónico. |
| VII. Mobile-first | ✅ | Filtros, paginación 20 y carga acotada; sin offline. El frontend diseña sus pantallas aparte y usa labels de 002. |
| Stack y convenciones | ✅ | Go/REST/PostgreSQL/OpenAPI/monolito modular/S3; español en docs, inglés en identificadores, UTC en instantes y date para negocio. |

Las decisiones aprobadas se reflejan conjuntamente en spec, plan, modelo, research, contrato, tareas, glosario y ADR-034…036 Accepted. No se altera la constitución ni los ADR previamente aceptados.

## 2. Contexto técnico

**Brownfield** sobre main 5a7e671 observado por el orquestador, rama de documentación docs/004-projects-design. 001, 002 y 003 tienen código real; no se asume implementación de 005–010 por existir sus borradores. PR #91 / spec 003 es la referencia de estructura, trazabilidad, errores, permisos y contrato separado.

**Stack detectado** (archivos abiertos): go.mod fija módulo github.com/fdelillo/crm, Go 1.27 y toolchain go1.27.4, chi 5.3.2, pgx 5.11.0, goose 3.28.0 y minio-go 7.3.0; PostgreSQL 18 en README y tests de contenedores. SQL tipado por sqlc; testing nativo. testify solo dependencia indirecta, no framework adoptado. React/TypeScript y SPA embebida existen; este plan no los modifica. Diseño sobre ese stack, sin dependencias nuevas.

| Área | Evidencia abierta | Efecto en 004 |
|---|---|---|
| Composición | internal/app/api.go y routes_parties.go | Registrar project en BuildAPIRouter; usar Authenticate, RequirePermission, CSRF/NoStore globales |
| Transacciones | internal/platform/db/db.go | db.Tx explícito y runner; callback no se reintenta tras iniciarse; COMMIT incierto requiere reconciliar |
| Configuración | internal/settings/stages.go, pipeline.go, service.go y store/stages.sql | Pipeline por tenant, primera abierta/ganada obligatoria, lock tenant_settings; agregar StageUsage y lecturas InTx |
| Cliente | internal/party/roles.go, service.go y store/roles.sql/parties.sql | Mantener RoleBalances; agregar RoleUsage y métodos de referencia InTx sin leer store ajeno |
| Locks | internal/testsupport/queryrules/rowlocks_test.go | Solo FOR NO KEY UPDATE en settings/parties/roles; no FOR SHARE ni FOR UPDATE |
| Archivos | internal/tenant/logo.go, platform/objectstore/s3.go | Reutilizar Put/Get/Delete; compensación segura y límite propio, no importar tenant por logo |
| Permisos | internal/authz/authz.go | 16 permisos; Operador tiene projects.manage y balances.view, no project_costs.view ni financial_operations.manage/movements.void |
| Contrato | internal/testsupport/contract/contract.go y app/route_contract_test.go | Lista explícita 001–003; añadir 004 en fase 1 y registro verificable de 28 rutas |
| Persistencia | db/migrations/00010_company_configuration.sql y 00011_parties.sql | FK compuestas ya disponibles; no alterar migraciones aplicadas |

**Arquetipo**: API de recursos + máquina de estados operativa + integración S3. Finanzas es colaboración síncrona en la misma base, no servicio externo. La ausencia deliberada de adaptadores es una capacidad no instalada, distinta de falla de infraestructura.

Artefactos: spec (qué), research (alternativas), data-model (tablas/grants), este plan (cómo), contracts/openapi.yaml (canónico) y tasks (orden TDD). ADR-034/035/036 Accepted. Sin ui.md.

## 3. Resumen ejecutivo

project es dueño del trabajo, número, etapa, historia, notas, adjuntos y acuerdo de cuotas. Reusa clientes y pipeline mediante interfaces pequeñas y transacciones explícitas. La entrega operativa funciona sola; el contrato completo declara capacidades financieras y rechaza sin escribir las que todavía no tienen adaptador, según P-1. El monto/cobrado/deuda siguen el libro de 007 y la aprobación de 005; costos proceden del devengo en 006/007. S3 sigue privado y la referencia confirmada nunca se compensa con un borrado a ciegas.

## 4. Arquitectura

### 4.1 Componentes y dependencias

```mermaid
graph TB
    SPA[React PWA]
    subgraph CRM[Binario crm]
        ROUTER[Router chi y middleware 001]
        APP[internal/app composition root]
        PROJECT[project Service HTTP y store]
        PARTY[party Service]
        SETTINGS[settings Service]
        PORT[Puertos ProjectFinance y ProjectCosts]
        LEDGER[ledger futuro 007]
        QUOTE[quote futuro 005]
        CASH[cash futuro 006]
        DB[platform db TxRunner]
        AUD[platform audit]
        OBJ[platform objectstore existente]
    end
    PG[(PostgreSQL con RLS FORCE)]
    S3[(S3 privado MinIO en desarrollo)]
    SPA --> ROUTER --> PROJECT
    APP -. inyecta .-> PROJECT
    PROJECT --> PARTY
    PROJECT --> SETTINGS
    PROJECT --> PORT
    LEDGER -. implementa .-> PORT
    CASH -. costos .-> PORT
    QUOTE -. usa referencia transaccional .-> PROJECT
    PROJECT --> DB --> PG
    PROJECT --> AUD
    PROJECT --> OBJ --> S3
```

Dependencias de import: project → party, settings, authz, platform; party/settings **no** importan project. ProjectFinance/ProjectCosts las declara project y el adaptador futuro las satisface sin que project importe ledger/cash/quote. quote/ledger pueden importar project para los métodos transaccionales que consumen; no se crea el ciclo contrario. app conecta implementaciones/puertos, no toma decisiones financieras. Nadie importa store ajeno. platform no importa dominio.

StageUsage la declara settings; RoleUsage la declara party. project.Service implementa ambas consultando solo sus tablas, sin transacción nueva ni locks de proyecto. La composición inicial usa una implementación financiera explícitamente unavailable, **no** NoLedgers ni números cero. Los guardas de vínculo con quotes/finanzas devuelven ausencia de vínculos solo si el módulo nunca estuvo instalado; una falla o despliegue incompleto debe fallar cerrado.

### 4.2 Alta normal — primer slice vertical

```mermaid
sequenceDiagram
    actor U as Usuario
    participant H as project HTTP
    participant P as project Service
    participant S as settings
    participant C as party
    participant DB as PostgreSQL
    U->>H: POST projects con request_id
    H->>H: autenticar permiso CSRF y JSON
    H->>P: Create principal input
    P->>DB: BEGIN y SET LOCAL ROLE tenant
    P->>S: LockPipelineInTx
    S->>DB: lock tenant_settings NO KEY UPDATE
    P->>C: RequireActiveCustomerInTx
    C->>DB: parties y customer role NO KEY UPDATE
    alt cliente ajeno retirado o archivado
        C-->>P: not found o invalid state
        P->>DB: ROLLBACK
        H-->>U: 404 o 409 sin crear
    else referencia valida
        P->>DB: buscar request y bloquear contador
        alt mismo request actor y huella
            DB-->>P: resultado original
            H-->>U: 201 sin nuevo numero
        else solicitud nueva
            P->>DB: numero proyecto evento inicial y auditoria
            P->>DB: COMMIT
            H-->>U: 201 ProjectResult
        end
    end
```

Si el reenvío se realiza tras archivar el cliente, se permite recuperar el resultado de la solicitud ya confirmada después de comprobar pertenencia/actor/huella y sin exigir que el cliente siga activo; las precondiciones de alta solo aplican a una solicitud nueva. Buscar request antes de validar referencias evita convertir un reenvío correcto en una nueva alta. Revalidar la unicidad bajo lock/índice mantiene la garantía concurrente. La misma regla aplica a nota/archivo ya confirmados, incluso si el proyecto se archivó posteriormente: devolver el recurso anterior no es una mutación nueva.

### 4.3 Cambio de etapa y configuración concurrente

```mermaid
sequenceDiagram
    actor U as Usuario
    participant P as project
    participant S as settings
    participant D as PostgreSQL
    U->>P: PUT stage con expected_revision
    P->>D: BEGIN tenant
    P->>S: LockPipelineInTx y referencia destino
    S->>D: NO KEY UPDATE tenant_settings
    P->>D: lock referencias cliente necesarias y proyecto
    alt revision vieja o destino retirado
        P->>D: ROLLBACK
        P-->>U: 409 invalid_state
    else destino igual
        P-->>U: 200 sin escritura
    else cambio valido
        P->>D: cambiar etapa revision historial snapshot y audit
        P->>D: COMMIT
        P-->>U: 200 con advertencia de saldo si corresponde
    end
    Note over S,D: Eliminar etapa espera el mismo mutex y consulta StageUsage
```

Se preserva el mutex por empresa de 002: mientras crear/mover/restaurar usa un pipeline, retirarlo/cambiar tipo no pasa en paralelo. Los nombres actuales vienen de settings; historial usa snapshots. Cierre ganado/perdido permite posteriores movimientos del libro y no anula nada. La advertencia pending_balance no exige una segunda confirmación de servidor; la UI la presenta y permite cerrar. Sin proveedor se responde advertencia financial_unavailable, sin bloquear trabajo.

### 4.4 Subida, retiro y error de S3

```mermaid
sequenceDiagram
    actor U as Autor
    participant H as project HTTP
    participant P as project Service
    participant O as ObjectStorage
    participant D as PostgreSQL
    U->>H: multipart request_id y file
    H->>P: permiso y preflight sin retener conexion
    H->>H: limite firma dimensiones y digest
    P->>O: Put con clave nueva privada
    alt Put falla
        O-->>P: ErrUnavailable
        P-->>U: 503 sin referencia
    else bytes guardados
        P->>D: BEGIN lock proyecto revalidar estado y request
        P->>D: INSERT referencia revision audit
        P->>D: COMMIT
        alt confirmacion conocida
            P-->>U: 201 AttachmentResult
        else resultado incierto
            P->>D: nueva tx lock proyecto y releer request
            alt referencia confirmada
                P-->>U: 201 mismo adjunto
            else rollback probado
                P->>O: Delete compensacion acotada
                P-->>U: error recuperable
            else resultado desconocido
                P-->>U: error recuperable y conservar blob
            end
        end
    end
    U->>P: DELETE attachment
    P->>D: autorizar autor o administrador retirar referencia y audit COMMIT
    P->>O: Delete despues de confirmar
    Note over P,O: Falla de Delete deja pendiente privado sin restaurar acceso
    Note over P,O: El barrido horario de 4.8 reintenta el pendiente sin intervencion
    P-->>U: 204
```

No se retiene una conexión ni lock DB durante Put/Get/Delete. Una carrera entre dos subidas del mismo request puede crear dos blobs temporales; solo una referencia confirma por índice y lock, y el objeto sobrante se compensa si se prueba que no está referenciado. Nunca sobrescribir una key: cada intento usa UUIDv7 nuevo, y la referencia de solicitud identifica el resultado definitivo.

### 4.5 Alta en curso y cuotas — fase dependiente

```mermaid
sequenceDiagram
    actor A as Administrador
    participant P as project
    participant F as ProjectFinance 007
    participant D as PostgreSQL
    A->>P: POST ongoing con monto y cobrado previo
    P->>P: permisos y disponibilidad
    alt proveedor no instalado
        P-->>A: 409 sin abrir operacion financiera
    else proveedor instalado
        P->>D: BEGIN tenant referencias y contador
        P->>D: INSERT project origin ongoing
        P->>F: OpenOngoingInTx con mismo db.Tx
        F->>D: operacion y entrada cliente positiva
        F->>D: entrada negativa si cobrado previo mayor que cero
        alt fallo segunda entrada o auditoria
            P->>D: ROLLBACK completo
            P-->>A: error sin proyecto ni deuda parcial
        else todo valido
            P->>D: COMMIT proyecto y libro
            P-->>A: 201 resumen y operacion
        end
    end
    A->>P: PUT payment schedule
    P->>D: BEGIN lock project y revision
    P->>F: snapshot dentro de db.Tx
    P->>D: reemplazar cuotas y audit sin movimientos
    P->>D: COMMIT
    P-->>A: cobertura y diferencia derivadas
```

No hay llamada a cuenta de dinero ni conversión automática. Un cobro posterior se registra por 007 y su importe aplicado neto alimenta la cobertura de cuotas; 010 aporta rechazos como nuevos hechos, no una edición del cobro original.

### 4.6 Relación con 003 y specs siguientes

| Spec | Qué consume/aporta | Frontera y tarea que queda a su diseño |
|---|---|---|
| 002 | Stages actuales/históricas y labels | Métodos de lectura InTx, StageUsage para borrar/cambiar tipo bajo mutex; no leer projects desde settings/store. Cambio aprobado en P-2; implementación T-004-B203/B204. |
| 003 | Cliente/rol y ficha con proyectos | FK a party_roles; métodos de referencia por lote/InTx; RoleUsage consulta proyectos no archivados. GET /projects?customer_id= alimenta ficha. Mantener archivo permitido y RoleBalances. |
| 005 | Proyecto/moneda para cotizar; aprobación, cuotas y corrección de propuestas | Define aprobación usando guard/ref, libro y ApplyQuoteApprovalInTx en **una tx** (§4.7), después de 007 y fase 8. Expone historial de envíos y cambio de moneda InTx de DD-5: recodifica borradores, invalida aprobación de enviados/vencidos y revoca enlaces conservando documentos. Reemisión/cancelación con motivo y fechas propias de creación/envío/vencimiento son requisitos anotados en su borrador, sin diseñar 005 aquí. |
| 006 | Gasto directo/cuentas y costos | Provee imputaciones de gasto con moneda original y anulación atómica. No escribir costo desde un pago ni agregar saldo de caja a la ficha de Operador. |
| 007 | Libro, cobros, ajustes, alta inicial y saldos | Implementa ProjectFinance; locks role → project → operaciones en orden compatible; autoridad de efectos. Diseña sus tablas, errores propios e idempotencia de operaciones. Alta en curso no se suma de nuevo al saldo inicial general. |
| 008 | Creación desde extracto | Usa comandos de 006/007; nunca modifica projects para simular cobros o costos. |
| 009 | Vencidos/proyecciones y detalle | Consume proveedor de project con cuotas ya cubiertas y fallback de entrega/mes; no copia FIFO. Incluye archivados con deuda conforme su futura spec, sin cerrar deuda por archivo. |
| 010 | Cheques y compensaciones | Cobro con cheque reduce saldo al recibirlo; rechazo vuelve a aumentarlo y reduce cobrado neto del proyecto. Proveedor de 007 integra esto sin cambiar cuotas ni volver a sumar caja al depositarlo. |

P-1 aprueba dos momentos de activación dentro de la misma spec y no fusiona ni reordena silenciosamente el roadmap. Esta tabla define responsabilidades y contratos, **no aprueba los borradores 005–010**. Si una fase dependiente descubre un hueco, vuelve al arquitecto; el desarrollador no decide otra autoridad en código.

### 4.7 Aprobación de 005 con cuotas de 004 en una transacción

Frontera aprobada de 004, no implementación ni aprobación de 005. La aprobación de 005 consume `ApplyQuoteApprovalInTx` de project (firma en §7), incluso cuando no se envía plan. **No llama al PUT HTTP de cuotas ni abre una segunda transacción.** 005 es dueño de la aprobación, sus versiones, su solicitud repetible y la precarga desde condiciones comerciales estructuradas; 004 es dueño de validar, materializar y guardar las cuotas. El texto libre de condiciones de 002 no se interpreta automáticamente.

1. 005 verifica `quotes.manage` y `projects.manage`, la disponibilidad de 007 y de esta frontera de 004, y abre una única `db.Tx` de la empresa. Toma referencias/roles antes de `LockCommercialProjectInTx` y después sus presupuestos/operación, respetando DD-4. Revisa pertenencia, cliente/moneda, estado no archivado, fuente base única y revisión esperada.
2. Bajo esos locks, 005 reconoce el reenvío de su solicitud antes de volver a escribir. Si es nueva, aprueba el presupuesto, descarta alternativas y pide a 007 la operación cliente por el total. Todos los métodos reciben la misma `db.Tx`; 007 no modifica la revisión de project por su cuenta.
3. 005 llama siempre a `ApplyQuoteApprovalInTx` con proyecto, revisión esperada, id de la operación recién creada y plan opcional. 004 comprueba que el snapshot de 007 en esa transacción tenga esa fuente `approved_quote` y moneda/monto válidos. Calcula los porcentajes sobre **ese monto ya aprobado**, no sobre un total enviado sin comprobar. Si hay plan, guarda sus cuotas completas, base y advertencia de diferencia usando DD-9. Plan omitido conserva el que exista; no lo borra ni crea uno vacío. La llamada incrementa la revisión de project una sola vez por la aprobación y registra las acciones de proyecto que correspondan; la auditoría de aprobación es de 005 y la financiera de 007, sin duplicarlas.
4. 005 confirma una sola vez. Error en presupuesto, deuda, cuotas, rango, revisión o cualquier auditoría retorna al mismo runner y revierte **todo**, conservando el plan anterior. No se confirma aprobación sin plan cuando el usuario sí lo envió. Si no está disponible esta frontera, se rechaza la aprobación entera antes de escribir; no se ofrece un segundo guardado reparador.
5. Un reenvío idéntico devuelve el resultado de aprobación ya confirmado, sin nueva deuda ni nuevo reemplazo de cuotas, aun si luego se editó el plan. La identidad de solicitud, actor y contenido la conserva 005; incluye el plan opcional. Mismo id con distinto plan/cuerpo da conflicto. Dos aprobaciones concurrentes no pueden dejar dos fuentes base ni sumar dos deudas: usan el mismo lock y la revisión. Ante COMMIT incierto, 005 reconcilia por su solicitud/operación, sin repetir automáticamente el comando ni asumir rollback.

```mermaid
sequenceDiagram
    actor U as Usuario autorizado
    participant Q as quote 005
    participant P as project 004
    participant F as libro 007
    participant D as PostgreSQL
    U->>Q: Aprobar con revision y plan opcional
    Q->>D: BEGIN tenant y locks de referencias
    Q->>P: LockCommercialProjectInTx mismo tx
    Q->>D: Aprobar y descartar alternativas
    Q->>F: Registrar deuda mismo tx
    Q->>P: ApplyQuoteApprovalInTx mismo tx
    P->>F: Snapshot de fuente recien aprobada
    P->>D: Cuotas revision y auditoria
    alt falla cualquier escritura o validacion
        Q->>D: ROLLBACK de todos los modulos
        Q-->>U: Error sin aprobacion deuda ni cuotas parciales
    else operacion valida
        Q->>D: COMMIT unico
        Q-->>U: Aprobacion y plan guardados juntos
    end
```

**Orden sin ciclo de entrega**: 006/007 → fase 7 de 004 (fuente `ongoing` y libro real) → fase 8 de 004 (plan y frontera InTx) → fase de aprobación de 005. Las fases 7/8 se prueban sin requerir una aprobación de 005 implementada: usan el alta en curso real y verifican el proveedor de la frontera en sus pruebas. Al diseñar `tasks.md` de 005 se debe agregar como dependencia bloqueante fase 8 de 004 y el test real de rollback/reenvío/concurrencia de los tres módulos. Ese test final pertenece a la aprobación de 005 y no se declara cumplido con sustitutos. Hasta entonces `approved_quote` es una variante de contrato futura: no hay aprobación habilitada ni monto aprobado ficticio. La preparación/PDF de 005 puede entregarse antes; su aprobación financiera espera esta frontera. Solo se anota en el borrador de 005 el requisito de integración autorizado; no se diseña ni implementa 005.

### 4.8 Barrido horario de limpieza de adjuntos retirados (ADR-037)

Tarea periódica `attachment_cleanup_sweep` del Dispatcher de crm serve: corre al arrancar y después cada hora. Pide los ids de empresa a `CompanyDirectory` (lo satisface `*tenant.Service` con `ListTenantIDs` como crm_worker) y procesa cada empresa con su propio rol en transacciones cortas. Por cada fila retirada sin limpieza y de más de 15 min, hace Delete por clave conocida (5 s, sin cancelación) y, solo si el almacén lo confirma, la marca condicionada. Ninguna conexión queda abierta durante el almacén. Límites y fallas en ADR-037 §6–§7. Valores en §14 S-6.

```mermaid
sequenceDiagram
    participant W as Dispatcher de crm serve
    participant S as project AttachmentCleanupSweep
    participant T as tenant CompanyIDs
    participant D as PostgreSQL
    participant O as ObjectStorage
    W->>S: Run al arrancar y cada 1 h
    S->>T: CompanyIDs
    T->>D: InSystemTx crm_worker y ListTenantIDs
    alt inventario falla
        D-->>T: error
        T-->>S: error
        S-->>W: ErrAttachmentCleanupSweepIncomplete y gauges en -1
    else ids de empresa
        loop cada empresa desde el cursor
            S->>D: InTenantTx con el rol de la empresa, backlog y candidatas de mas de 15 min
            loop cada candidata, hasta 50 y dentro de 60 s
                S->>O: Delete por clave conocida, 5 s sin cancelacion
                alt Delete confirmado
                    S->>D: InTenantTx corta con Mark condicionado
                    D-->>S: 1 fila cleaned o 0 filas porque otro ya limpio
                else Delete falla
                    O-->>S: error
                    S->>S: attachment_cleanup_failed phase sweep y la fila sigue pendiente
                end
            end
            S->>D: InTenantTx que relee el backlog si limpio algo
        end
        Note over S,D: Privilegio o error de una empresa queda aislado, base no disponible corta la corrida, en ambos casos gauges en -1
        S-->>W: nil y gauges con la muestra de todas las empresas
    end
```

## 5. Invariantes

### 5.1 Código existente que debe preservarse

| ID | Garantía actual y evidencia | Cómo se preserva |
|---|---|---|
| EXIST-1 | db.TxRunner en platform/db/db.go liga tenant una vez, SET LOCAL y callback sin retry posterior | Todos los casos usan runner; InTx no abre otra tx ni cambia a otro tenant |
| EXIST-2 | RLS/FK compuestas y grants por columna en migraciones 00010/00011 | Mismo checklist en tablas nuevas, sin BYPASSRLS ni grants globales |
| EXIST-3 | settings.writeStages serializa por tenant_settings y valida primera open/una won | Project bloquea ese mismo mutex al validar pipeline; StageUsage dentro del lock existente |
| EXIST-4 | party.RemoveRole toma parties → role y consulta RoleBalances dentro de tx | RoleUsage se consulta después del lock sin locks de project; no elimina RoleBalances ni cambia saldo bloqueante |
| EXIST-5 | queryrules/rowlocks_test.go solo admite NO KEY UPDATE en configuración y terceros | Proveedores respetan ese modo; no implementar el FOR SHARE anticipado por texto de 003 |
| EXIST-6 | authz.Permissions es matriz única; operator sin project_costs/finanzas sensibles | Reutilizar permisos y DTO separados; ningún if role por endpoint fuera de la matriz |
| EXIST-7 | logo.go Put antes de referencia, reconciliación de COMMIT y Delete posterior | Adaptar protocolo a múltiples adjuntos; no copiar compensación que presuponga rollback |
| EXIST-8 | httpx.Logging registra patrón, no URL/body; audit data sin texto libre | Nuevas rutas no agregan datos; desplegar canarios q/cuerpo/archivo |
| EXIST-9 | contract.Documents lista 001–003; route test compara todas las operaciones | Agregar 004 y ruta real para cada operación; capacidades apagadas son handlers 409 contratados |

### 5.2 Invariantes nuevas y pruebas responsables

| ID | Propiedad verificable | Prueba |
|---|---|---|
| INV-1 | Todo proyecto/referencia/archivo pertenece al tenant y toda query lo filtra, además de RLS | T-004-B101/B106/B601 |
| INV-2 | Número único por tenant y request de creación no se confirma dos veces; número confirmado no se reutiliza | B101/B102 |
| INV-3 | Cliente/etapa solo se asignan activos bajo locks compatibles; cerrar/archivar no genera deuda/caja | B201/B202/B501 |
| INV-4 | No se retira ni cambia tipo de etapa actual de cualquier proyecto; retirar rol exige ningún proyecto no archivado y, desde 007, ningún saldo | B201/B202 |
| INV-5 | Historial y notas append-only, snapshots de etapas no cambian por renombrar | B101/B301 |
| INV-6 | Una mutación real incrementa revisión y updated_at bajo lock y audita una vez; no-op no escribe | B102/B201/B301/B401 |
| INV-7 | Edición con revisión vieja no pisa otro comando; locks de referencias preceden project; no lock de tenants/users por project | B201/B202/B601 |
| INV-8 | Proveedor ausente no devuelve saldo/costo cero ni confirma dinero; proveedor fallando no se degrada a vacío | B105/B701 |
| INV-9 | Money/SignedMoney en rango, sin float ni suma de monedas, sin cambio persistido | B701/B801 |
| INV-10 | Libro/monto/ajustes/alta en curso se confirman o revierten juntos; nunca caja en alta inicial/ajustes. Aprobar en 005 incluye cuotas opcionales en la misma tx (§4.7) | B701/B702/B803; integración real final de aprobación en 005 |
| INV-11 | Plan no crea dinero; centavos acordados fijos; cobertura usa cobrado neto vigente y proyección ≤ saldo positivo | B801/B802 |
| INV-12 | Operador nunca recibe costos/margen/caja/proveedor/empleado por endpoints operativos ni errores | B106/B601/B901 |
| INV-13 | Referencia activa de adjunto solo se confirma tras Put; error incierto nunca permite borrado ciego | B401/B402 |
| INV-14 | Retiro de archivo confirma inaccesibilidad antes de Delete físico; autor/Administrador y tenant antes de ETag | B401/B403 |
| INV-15 | Logs/audit no contienen nota/dirección/nombre/filename/key/digest/importes ni referencia de conversión | B601/B602 |
| INV-16 | Sin borrado de proyectos/historial/versiones de plan; cuotas anteriores e importes conservados; movimientos no referencian cuotas | B101/B501/B801 |
| INV-17 | Cliente fijo desde primer envío; cambio de moneda permitido por P-3 deja historial e invalida enviados/revoca enlaces en misma tx, sin conversión monetaria | B201/B202 y B501/B502; integración real pendiente de 005 |
| INV-18 | El barrido de limpieza (ADR-037) solo borra el objeto de filas ya retiradas de la empresa en curso, bajo el rol de esa empresa; escribe object_deleted_at solo tras un Delete confirmado y una vez; no retiene conexión durante el almacén; sus gauges publican la muestra de todas las empresas o -1 | B609/B610 |

Se alteran deliberadamente dos reglas de casos de uso existentes: 002 ahora consulta uso antes de borrar/cambiar tipo, y 003 bloquea retiro customer por proyectos no archivados (P-2/P-3). Se mantienen mecanismo, RLS, locks y dinero aceptados. No se edita un ADR Accepted para hacer coincidir el texto.

## 6. Decisiones locales (DD-n)

### DD-1 — Activación por capacidad, no libro paralelo

P-1 A/ADR-035. Las 28 rutas se registran desde el slice inicial con handlers reales: operativas según fase y financieras con guard unavailable. En desarrollo por fases, pendingOperations puede enumerar temporalmente las operativas aún no construidas; al cerrar núcleo debe quedar vacío. Fases 7–9 se activan después de dependencias aprobadas, no se marcan completas con 409. La UI recibe booleans efectivos y no necesita inferir disponibilidad de números.

La disponibilidad se calcula por función entregada, proveedor y permiso: financial_summary espera fase 7 y balances.view; adjustment_history espera fase 7 y balances.view bajo P-6 A; adjustments significa **crear** ajustes y requiere financial_operations.manage; payment_schedule sigue false hasta fase 8 aunque el libro ya esté instalado; costs sigue false hasta fase 9 y exige project_costs.view. Anular no se concede por esos booleans: requiere movements.void. QuoteApprovalAvailable será true al entregar la frontera en fase 8 con libro disponible, sin requerir que 005 exista todavía. Solo 005 habilita su aprobación cuando integra esa frontera; ninguna ruta de 004 la simula. x-delivery-phase del contrato refleja ese alcance acumulado; el registro temporal de rutas pendientes en desarrollo no es una promesa de disponibilidad antes de su fase.

### DD-2 — Módulo y puertos pequeños

project contiene HTTP/servicio/store, no una capa hexagonal por paquete. Interfaces del lado consumidor reciben context primero y db.Tx explícito. Los DTO no son structs sqlc públicos. Un puerto por frontera con invariantes distintas: referencias, guard de vínculos, finanzas y costos. Métodos opcionales nil están prohibidos: composición valida todos los proveedores, incluido unavailable explícito.

### DD-3 — Etapas y estado

P-2/ADR-034. Tipo de etapa determina open/closed; no existe enum paralelo del proyecto que derive fuera de sincronía. StageUsage incluye archivados; historia sola no bloquea retiro. Estado actual lee nombre/type del proveedor y snapshots se guardan al crear/mover. Cambiar nombre/color/orden nunca crea StageChange. delivery_overdue = fecha definida anterior al día local, etapa abierta y no archivado; no persiste.

```mermaid
stateDiagram-v2
    [*] --> Abierto: primera etapa open
    Abierto --> Abierto: otra etapa open
    Abierto --> Ganado: etapa won
    Abierto --> Perdido: etapa lost
    Ganado --> Abierto: reabrir con cliente activo
    Perdido --> Abierto: reabrir con cliente activo
    Ganado --> Perdido: corregir cierre
    Perdido --> Ganado: corregir cierre
    state Archivo {
        [*] --> Visible
        Visible --> Archivado: archivar
        Archivado --> Visible: restaurar si no alta inicial anulada
    }
```

Archivo es ortogonal, no transición a otra etapa ni cancelación de saldo. Alta inicial anulada es condición financiera terminal para restauración de ese proyecto, no un nuevo stage ni cambio origin a normal.

### DD-4 — Locks y concurrencia optimista

Modo único NO KEY UPDATE para filas proveedor/project/counter. Orden global cuando una operación necesita varios: tenant_settings → parties por UUID → party_roles por (party_id,role) → counter (solo alta) → project por UUID → subrecursos/operaciones de ese proyecto → auditoría. Nunca subir nivel de lock tomando settings después de project. Las guardas StageUsage/RoleUsage consultan EXISTS sin locks de projects, así que no invierten orden. 007 debe respetar role → project antes de modificar un proyecto; un movimiento sin proyecto no necesita lock project.

Para cambiar cliente en un proyecto existente: lectura preliminar no bloqueante de cliente/revisión, locks de referencias vieja/nueva ordenados, lock proyecto, comprobar que identidad y revisión coinciden con lectura y expected_revision. Si no, 409 sin escritura; no adquirir otra referencia fuera de orden ni reintentar internamente con cuerpo viejo. Las mutaciones sin cambio de referencias (nota, archivo, plan) solo bloquean proyecto y no llaman después un proveedor que intente tomar settings/role; las finanzas que necesitan role lo bloquean antes de project. El snapshot de finanzas bajo project lock no toma nuevos locks superiores.

Para consistencia monetaria no basta decir “misma transacción”: el runner actual usa aislamiento por defecto y varias lecturas podrían ver commits diferentes. Toda consulta de resumen, cuotas, costos o margen toma LockProject NO KEY UPDATE y mantiene ese lock durante todas las lecturas de proveedores; estos snapshots no toman luego locks superiores. Todo escritor de 005–007/010 que cambie hechos, imputaciones o anulaciones de ese proyecto debe tomar el mismo lock antes de escribir. Operaciones con varios proyectos los bloquean por UUID ascendente, después de roles necesarios y antes de los hechos. Así el snapshot es consistente sin alterar la política global de aislamiento. Un adaptador que no respete este protocolo no cumple la frontera y no se activa.

No se introduce bloqueo FOR UPDATE en destino de FK. Timeout/context cancel revierte; se reporta recuperable. Con la muestra inicial la contención breve es preferible a un nuevo advisory lock/hash con riesgo de colisión y reglas diferentes.

### DD-5 — Identidad y retiro

P-3 A y precisión aprobada. FK customer conserva historia; archivo no se bloquea por saldo/costo. Restaurar exige cliente activo y fuente inicial no anulada; editar descriptivos de proyecto abierto cuyo cliente se archivó sigue permitido.

El guard distingue cliente de moneda: CheckIdentityChangeInTx retorna HasEverSentQuote y HasCommittedLinks. HasEverSentQuote es histórico, no solo estado actual: vencido, descartado, invalidado o cancelado no libera cliente. HasCommittedLinks cubre cualquier fuente aprobada/apertura, ajuste, cobro o costo original, aun anulado, y cualquier versión del plan, aun retirada; se preserva la guarda de P-3 A y no se convierte historia monetaria. Antes de enviados y sin esos vínculos se puede corregir cliente y moneda. Desde primer envío se rechaza cambiar cliente con 409; error de cliente requiere cancelar/anular presupuesto u operación con motivo obligatorio en el módulo dueño, conservar la causa, archivar proyecto y crear otro. Archivo solo no cancela ni documenta una anulación.

Cambiar moneda con enviados/vencidos se permite sin vínculos comprometidos, bajo revisión y LockProject. Require currency_change_reason 1..2000 por cambio efectivo: elección mínima para que toda corrección quede explicada. InTx único: comprobar guard, llamar ChangeProjectCurrencyInTx de 005, actualizar project e insertar ProjectCurrencyChange (anterior/nueva/actor/UTC/motivo), revisión y auditoría. 005 recodifica borradores sin convertir precios, deja los enviados/vencidos anteriores definitivamente no aprobables y revoca enlaces, conservando PDF/cliente/moneda originales. Si vuelve la moneda anterior no se rehabilita el presupuesto viejo. Fallo de guard, invalidación, enlace, historia o auditoría revierte todo. Advertencias draft_quotes_currency_changed y sent_quotes_invalidated según resultado. Una aprobación concurrente toma el mismo lock y comprueba vigencia, identidad y moneda antes de deuda; no basta comprobar moneda igual porque pudo haber ida y vuelta.

GET currency-history es interno autenticado projects.manage, incluye archivados y ambos roles de empresa, paginado; reason no llega a logs/audit. 005 crea y envía un presupuesto nuevo con fechas propias de creación/envío/vencimiento, nunca reutiliza el enviado como propuesta actual. Cancelación/anulación, fechas y enlace son requisitos que su diseño deberá resolver; aquí no se agregan estados/tablas/endpoints de 005.

Composición sin 005/finanzas declara ausencia de vínculos solo si nunca estuvieron instalados. Adaptador instalado que falla o despliegue incompleto falla cerrado; ningún cambio parcial se confirma.

### DD-6 — Número y solicitudes repetidas

Contador por tenant y UNIQUE de número y request_id. El request lo genera cliente; identificadores de recursos son UUIDv7 de servidor. Huella SHA-256 de representación tipada normalizada, con actor/tenant/proyecto/contenido; no usar JSON de mapa con orden no determinista ni incluir una marca de tiempo de servidor. Archivo usa digest de bytes/MIME/tamaño. No se registra huella ni se cachea toda la respuesta. La misma solicitud y actor devuelve el recurso ya confirmado aun con revisión actual posterior; otro contenido da 409. Notas y archivos tienen índice propio; ajustes/alta inicial deben delegar la misma identidad al libro de 007. Cambiar la normalización exige versionar la huella o conservar normalización previa para reenvíos de recursos ya creados.

### DD-7 — Lista y búsqueda

La fase 1 entrega ya la lista completa: limit, offset, q, customer_id, stage_id, status, archived y overdue, combinables, con todos sus errores. No hay filtro declarado que empiece a funcionar recién en fase 2. Esta última agrega edición, cambio de etapa y guardas, y prueba que esas mutaciones actualicen la lista; no duplica su alta inicial.

ADR-032/033. Reusar Fold y EscapeLike de platform/textsearch para nombre/dirección; buscar número exacto permitiendo prefijo P-/ceros. No se buscan teléfonos/documentos en proyectos; selector de cliente usa 003. Orden number DESC,id DESC, limit 1..100 default 20, offset; limit+1 y has_more, sin count global. Por etapa es el mismo endpoint con stage_id. Dirección en q puede ser personal: D-1 de despliegue se amplía a /api/v1/projects; no afirmar que el proxy lo cumple sin canario. Filtros UUID inválidos dan 400; válido ajeno devuelve lista vacía, nunca datos ni diferencia de error.

### DD-8 — Dinero, fuentes y errores de rango

Money compartido de 001 (0..MAX_SAFE, ARS/USD), SignedMoney local para saldo/cobrado neto/margen. Adicional/bonificación siempre importe positivo y dirección por kind. Proveedor financiero controla que monto no quede negativo, y que anular adicional tampoco lo deje así. No permitir float ni numeric para importes. Agregados/calculadoras usan intermediarios enteros comprobados (por ejemplo math/big estándar cuando multiplicar centavos por basis points o una referencia supera int64); antes de responder se valida rango seguro de API. Porcentaje = razón expresada en basis points con redondeo mitad hacia arriba; null si denominador cero; no se recorta al 100% si cliente pagó más.

Monto base único = fuente vigente approved_quote u ongoing, más ajustes vigentes; crear proyecto normal no crea movimiento. Proveedor devuelve amount/collected/balance de una lectura consistente y el servicio verifica relación balance=amount-collected sin sumar monedas. Referencia opcional es un Money positivo en la otra moneda y solo informativo, no fórmula de imputación. Fuente/descripción/importes de ajuste y apertura se almacenan como hecho de operación en 007, no en projects ni una segunda tabla de saldo.

### DD-9 — Cuotas y proyección concretas

P-4. PUT crea una versión completa bajo revisión/lock; cada item tiene amount o basis_points, nunca ambos. Cada porcentaje está entre 1 y 10.000 puntos base (0,01–100,00 %), materializado sobre monto actual, mitad hacia arriba; resultado cero se rechaza. 1–60 cuotas por versión, misma moneda y suma segura; total puede superar monto con advertencia. Se conserva base original, autor y fecha; ajuste posterior no recalcula items.

Máximo un plan vigente. Reemplazo cierra el anterior como replaced con quién/cuándo e inserta cabecera/cuotas de la versión siguiente; quitar cierra como removed, sin borrar. Versión siguiente continúa tras retiro; PUT idéntico al vigente es no-op con revisión válida. Cabeceras/items anteriores solo lectura, campos de cierre escritos una vez, sin DELETE ni reactivación. GET payment-schedule/history pagina versiones completas (incluida vigente), con fechas/importes originales y autor/cierre; nunca calcula cobertura histórica con el cobrado actual. GET payment-schedule calcula solo la vigente y responde 404 si fue retirada. Una falla deja vigente/historia/revisión/auditoría intactas. Misma solicitud de aprobación 005 no crea otra versión ni vuelve a reemplazar un plan editado posteriormente.

Cobertura deriva de max(cobrado neto,0) distribuido por due_date/position/id; lo que excede el plan queda sin cuota, pero sigue en cobrado/saldo real. Nunca se crea movimiento ni se asigna dos veces por registrar/rechazar cheque. status paid si resto 0, overdue si resto>0 y fecha<hoy local, partial si algo cubierto no vencido, pending si nada cubierto no vencido. Cobertura/resto se expresan en Money no negativo.

Proyección: saldo real positivo es el presupuesto máximo a proyectar. Para cada cuota ordenada, tomar su resto hasta consumir ese presupuesto; si queda saldo real sin cuota, ubicarlo en estimated_delivery_date o mes actual si falta. Si cuotas exceden monto, las últimas se acotan para no inventar deuda. Si cobrado negativo por compensaciones excediera lo acordado, el saldo adicional cae en el fallback y no produce cuotas negativas. Sin plan proyectar todo el saldo por entrega/mes actual. Cuotas vencidas conservan su fecha para reporte de vencidos; el consumidor de flujo decide bucket temporal conforme spec 009, sin cambiar el total. Quitar/reemplazar plan no altera cobros ni libro; no se persisten aplicaciones por cuota.

### DD-10 — Límites y acceso de adjuntos

P-5/ADR-011/036. Archivo 15.728.640 bytes; body 15.794.176 (archivo+65.536). Una parte file y otra request_id, ni campos duplicados ni partes extra. MaxBytesReader del body y lectura file con tope+1, sin cargar múltiplos del archivo en memoria ni decodificar píxeles. Validar firma JPEG/PNG/PDF, DecodeConfig de imágenes, lados/píxeles seguros. PDF solo firma/límite, **no análisis completo** ni garantía de inocuidad. Imágenes hasta 40M píxeles; dimensiones no significan que se rastericen en backend.

Nombres originales ignorados. Obj key servidor y tipo fijo; PNG/JPEG inline, PDF attachment, nosniff, ETag UUID y private,no-cache. Auth/tenant/activo antes de 304. Autor o permiso settings.manage para retiro administrativo además de projects.manage; se usa la matriz existente para reconocer facultad administrativa, no project_costs.view (que es de finanzas) ni chequeos de rol distribuidos. Ambos roles leen adjuntos operativos y notas: no se usan para guardar costos/comprobantes sensibles. No se fija cuota de cantidad de archivos ni de cargas simultáneas. Se conserva el tope de bytes/tipo/dimensiones para rechazar entradas desmedidas; listado paginado para no descargar todos los metadatos.

### DD-11 — Resiliencia y confirmación incierta

Preflight de proyecto y permiso en tx breve, después validación/Put sin conexión DB; tx final revalida estado/request y referencia+audit. La transferencia usa cancelación del pedido y los límites de tiempo ya configurados en servidor/despliegue; no se impone un nuevo plazo fijo de 60 s. Las llamadas de reconciliación/limpieza mantienen el plazo acotado de 5 s independiente de cancelación del request, como patrón de logo. No se asume que el SDK nunca reintente: timeout del contexto acota sus intentos; el caso de uso no reejecuta automáticamente un comando financiero. Get puede reintentarse una vez solo tras NoSuchKey y relectura de referencia (para distinguir retiro); S3 no disponible 503, referencia activa con blob ausente 503+alerta de integridad. Nunca responder 204 de subida si no hay objeto.

Si COMMIT falla después del callback: relectura bloqueante por proyecto y request dentro de nueva tx espera fin de la transacción previa. Referencia a key propia prueba confirmación; sin fila prueba rollback; fila de otro intento válido permite devolver resultado y compensar key propia no referenciada. No poder comprobar conserva blob y emite evento outcome unknown, con respuesta recuperable. Retiro también reconcilia estado antes de elegir Delete: solo borrar tras probar removed_at confirmado. No se vuelve a publicar referencia porque Delete falló.

### DD-12 — Permisos y respuestas separadas

| Capacidad | Permiso base y adicional | Operador |
|---|---|---|
| Lista/ficha, edición, etapa, archivo, notas/archivos, plan | projects.manage | Sí, sujeto a autoría/archivo/estado |
| Resumen/cobros/plan calculado | projects.manage + balances.view | Sí, solo datos de cliente/proyecto |
| Listar detalle comercial de ajustes | projects.manage + balances.view (P-6 A) | Sí, solo lectura |
| Alta en curso, crear ajustes | projects.manage + financial_operations.manage | No |
| Anulación de ajuste/alta | projects.manage + movements.void | No |
| Costos y margen | projects.manage + project_costs.view | No |
| Retiro adjunto ajeno | projects.manage + settings.manage | No (solo propio) |

No se agrega permiso/enum ni se modifica matriz de 001. Detalle de cobro no incluye saldo de caja ni finanzas del tercero proveedor. El DTO Project no incluye costos ni saldos; la UI pide subrecursos autorizados. Autoridad para aprobar un quote sigue quotes.manage de 005, no se reemplaza con financial_operations.manage: aprobación no es un ajuste manual. La lectura de ajustes está aprobada en P-6 A: balances.view permite el mismo Adjustment comercial completo a ambos roles, incluido void_reason comercial. Crear/anular sigue con financial_operations.manage/movements.void, solo Administrador. Son campos de explicación al cliente: no se añaden datos de costos/sueldos/proveedores ni consultas a sus recursos. Son texto libre: el sistema no puede garantizar que quien escribe no mezcle información sensible; al elegir A, el Administrador sabe que lo escrito se comparte con Operador. Las alternativas B/C se descartaron por requerir ayuda del Administrador para explicar el acuerdo; cualquier cambio futuro requiere nueva decisión y contrato/pruebas coherentes.

### DD-13 — Contrato y validación

OpenAPI 3.1 canónico de 004, refs relativas a 001 v0.7.0 para Money/Currency/Problem/respuestas/cookie. Ningún ErrorCode nuevo; invalid_state delimita conflictos. 28 operaciones sin rutas de caja/quote/receipts-create. Tests cargan documento en contract.Documents y validan todos los refs y duplicación de rutas; request se valida en 2xx como ADR-014, fallas contra respuestas Problem. Registrar 409 real para dependencia deshabilitada asegura que el contrato completo es verificable antes de las fases financieras. Generación de cliente/frontend pertenece a su fase, no a este diseño.

## 7. Modelo de datos e interfaces

Ver [data-model.md](data-model.md): cinco tablas operativas (counter, projects, stage_changes, notes, attachments), historial de moneda en fase 2 y dos tablas versionadas de plan en fase 8. No tablas de ajustes/apertura propias: los hechos pertenecen al proveedor de operaciones de 007. Modelo conceptual ER allí es canónico del DDL de diseño; OpenAPI manda para el payload público.

Firmas de frontera, **sin implementación**; los nombres de métodos son contratos de diseño y todavía no existen:

```go
// Interfaces declaradas por project; implementaciones por proveedores/app.
type StageReferences interface {
    LockPipelineInTx(context.Context, db.Tx, uuid.UUID) error
    StagesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]settings.StageReference, error)
    InitialStageInTx(context.Context, db.Tx, uuid.UUID) (settings.StageReference, error)
}
type CustomerReferences interface {
    RequireActiveCustomerInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) error
    CustomerSummariesInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]party.CustomerReference, error)
}
type CommercialLinks interface {
    CheckIdentityChangeInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (IdentityChangeState, error)
    ChangeProjectCurrencyInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, CurrencyChangeInput) (CurrencyChangeResult, error)
}
// Guard histórico de envíos y guarda de vínculos monetarios diferenciadas.
type IdentityChangeState struct {
    HasEverSentQuote bool
    HasCommittedLinks bool
}
type CurrencyChangeInput struct {
    FromCurrency string
    ToCurrency string
    Reason string
}
type CurrencyChangeResult struct {
    DraftsChanged bool
    SentQuotesInvalidated bool
}
type ProjectFinance interface {
    Available() bool
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID) (FinanceSnapshot, error)
    OpenOngoingInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, OpeningInput) (uuid.UUID, error)
    AddAdjustmentInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, AdjustmentInput) (Adjustment, error)
    VoidAdjustmentInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, uuid.UUID, VoidInput) (Adjustment, error)
    VoidOpeningInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, VoidInput) error
    ReceiptsInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, PageFilter) (ReceiptPage, error)
    AdjustmentsInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, PageFilter) (AdjustmentPage, error)
}
type ProjectCosts interface {
    Available() bool
    SnapshotInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, PageFilter) (CostSnapshot, error)
}
// Interfaz que declara el consumidor quote (005); la satisface project.Service.
// No implica un import project -> quote ni una transacción nueva.
type ApprovalProjects interface {
    QuoteApprovalAvailable() bool
    ApplyQuoteApprovalInTx(context.Context, db.Tx, authz.Principal, uuid.UUID, project.QuoteApprovalInput) (project.QuoteApprovalResult, error)
}
// Tipos propiedad de project; ScheduleItemInput sigue los items de ScheduleReplace del OpenAPI.
type QuoteApprovalInput struct {
    ExpectedRevision int64
    ApprovalOperationID uuid.UUID
    Schedule *ScheduleDraft // nil conserva el plan; presente exige 1..60 items.
}
type ScheduleDraft struct {
    Items []ScheduleItemInput
}
type QuoteApprovalResult struct {
    ProjectRevision int64
    Schedule *ScheduleView
    Warnings []WarningCode
}
// Declaradas respectivamente en settings y party; implementadas por project.
type StageUsage interface {
    HasCurrentProjects(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
type RoleUsage interface {
    HasUnarchivedProjects(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error)
}
// Barrido de limpieza de adjuntos retirados (ADR-037). CompanyDirectory la declara project (consumidor)
// y la satisface *tenant.Service; project no importa tenant.
type CompanyDirectory interface {
    // Todas las empresas, ordenadas por id. InSystemTx(crm_worker) + ListTenantIDs: solo tenants.id.
    CompanyIDs(ctx context.Context) ([]uuid.UUID, error)
}
// AttachmentCleanupSweep satisface outbox.PeriodicTask. Se construye desde el Service para usar su Runner,
// su ObjectStorage medido, su Clock y su Logger; publica su instancia como fuente de las gauges.
// companies nil hace panic.
func (s *Service) AttachmentCleanupSweep(companies CompanyDirectory) *AttachmentCleanupSweep
func (*AttachmentCleanupSweep) Name() string         // "attachment_cleanup_sweep"
func (*AttachmentCleanupSweep) Every() time.Duration // time.Hour
// Run devuelve nil, context.Canceled o ErrAttachmentCleanupSweepIncomplete (texto fijo: el Dispatcher
// registra el error tal cual, así que nunca lleva texto de la base ni ids).
func (w *AttachmentCleanupSweep) Run(ctx context.Context) error
var ErrAttachmentCleanupSweepIncomplete = errors.New("project: attachment cleanup sweep incomplete")
```

settings.StageReference/party.CustomerReference son tipos nuevos propuestos de proveedor, sin stores públicos; este archivo no afirma que existen. RoleUsage se llama solo para customer; proveedor project devuelve EXISTS de su propia tabla. Finanzas también necesita un método de referencia de proyecto que **declara el consumidor ledger/quote** y satisface project: LockCommercialProjectInTx(ctx,tx,principal,id) → ProjectCommercialReference{id,customer,currency,revision,archived,origin}; solo NO KEY UPDATE. El llamador ya tomó locks superiores en orden; el método no abre tx ni toma role después. CostSnapshot debe incluir totalidad por moneda y página de items de una misma foto, nunca calcular total solo con la página. Lecturas por lote evitan N+1. Todos los tipos monetarios siguen las tablas de data-model §4 y los esquemas de OpenAPI.

## 8. Contratos HTTP e integración outbound

### 8.1 Endpoints inbound

Base /api/v1; detalle exacto de payload/required/rangos/códigos en [OpenAPI](contracts/openapi.yaml). Esta tabla es índice, no contrato paralelo.

| Método/ruta | Propósito | Éxito | Dependencia |
|---|---|---|---|
| GET /projects | Lista/filtros, también ficha 003 | 200 | 001–003 |
| POST /projects | Alta normal | 201 | 001–003 |
| GET/PATCH /projects/{id} | Ficha/edición | 200 | 001–003 y guardas instaladas |
| PUT /projects/{id}/stage | Mover/reabrir | 200 | 002 |
| GET /projects/{id}/stage-history | Historial | 200 | — |
| PUT/DELETE /projects/{id}/archive | Archivar/restaurar | 200 | — |
| GET/POST /projects/{id}/notes | Bitácora/alta | 200/201 | — |
| GET/POST /projects/{id}/attachments | Lista/subir | 200/201 | S3 para subir |
| DELETE /projects/{id}/attachments/{aid} | Retirar | 204 | Delete posterior no revierte acceso |
| GET /projects/{id}/attachments/{aid}/content | Bytes | 200/304 | S3 salvo 304 |
| POST /projects/ongoing | Alta inicial sin caja | 201 |007 |
| GET /projects/{id}/finance | Monto/cobrado/saldo |200 |007 en fase 7 para none/ongoing; approved_quote solo tras aprobación de 005 (§4.7) |
| GET /projects/{id}/receipts | Detalle comercial |200 |007;010 para sus compensaciones |
| GET/POST /projects/{id}/adjustments | Lista/crear |200/201 |007 |
| POST /projects/{id}/adjustments/{aid}/void | Anular |200 |007 |
| GET/PUT/DELETE /projects/{id}/payment-schedule | Consultar/reemplazar/quitar |200/200/204 |007 y fase 8 de 004; 005 usa frontera InTx, no este HTTP |
| POST /projects/{id}/opening/void | Anular alta inicial |200 |007 |
| GET /projects/{id}/costs | Costos por moneda |200 |006/007 completas |
| POST /projects/{id}/margin-query | Consolidado transitorio |200 |006/007 completas |

GET /projects/{id}/currency-history (fase 2) pagina ProjectCurrencyChange con projects.manage; GET /projects/{id}/payment-schedule/history (fase 8) pagina versiones originales con projects.manage + balances.view. Ambos 200/400/401/403/404/500/503 (el 503, como en toda operación, desde el contrato v0.2.1); historia de plan suma 409 por capacidad ausente.

JSON≤65.536 bytes, tipado incorrecto/campo desconocido 400, media tipo 415, exceso 413, semántica 422 con paths items.0.amount.amount_cents, query 400, ruta UUID 404. Textos en ejemplos usan tipos, no datos personales:

```json
{
  "request_id": "string (UUID)",
  "name": "string (1..120)",
  "customer_id": "string (UUID)",
  "currency": "string (ARS|USD)",
  "address": "string (0..300) | null",
  "estimated_delivery_date": "string (YYYY-MM-DD) | null",
  "description": "string (0..2000) | null"
}
```

### 8.2 S3 outbound (única red nueva en flujos de 004)

Se usa configuración S3_ENDPOINT/S3_BUCKET/S3_ACCESS_KEY/S3_SECRET_KEY/S3_USE_SSL ya existente, no headers/secretos configurados por usuario. ObjectStorage.Put/Get/Delete delega firma/autenticación a minio-go; no inventar endpoints públicos ni otra librería. Key privada prefijada por tenant/project/id generados, Content-Type validado y size conocido en Put; Get devuelve reader/size/type; caller cierra reader. Delete idempotente. El puerto clasifica NoSuchKey como ErrNotFound; falta de bucket/credenciales/resto como ErrUnavailable. Transferencia cancelable por context y tiempos máximos existentes de servidor/despliegue; reconciliación/limpieza 5 s. Reintento de escritura del caso de uso deshabilitado; compensación solo ante evidencia de no referencia.

## 9. Modelo de errores

No se amplía ErrorCode de 001. El código estable es el contrato; detail solo texto seguro predefinido. Ninguna respuesta incluye ids ajenos, nombre/importe/cuerpo enviado. Las causas internas se envuelven con %w para errors.Is/As y se traducen en HTTP; no se manda error.Error() del proveedor al cliente.

| Situación | HTTP/código | Clasificación / efecto |
|---|---|---|
| Sin sesión / sin permiso |401 unauthenticated /403 forbidden | Rechazo de acceso, sin consulta de recurso para permiso base |
| Ruta UUID mala, ajeno, no existe |404 not_found | Sin evidencia de existencia |
| Cliente visible archivado/rol retirado o etapa retirada en operación |409 invalid_state | Rechazo de precondición; recargar/corregir referencia |
| Referencia UUID válida de otro tenant |404 not_found | No escribir; mismo tratamiento inexistente |
| PATCH vacío/tipo incorrecto/query inválida |400 malformed_request | Corregir pedido |
| Rango moneda fecha texto/importe/porcentaje inválido |422 validation_failed | FieldError con required/too_long/invalid_value/invalid_format según componentes 001; jamás valor recibido |
| Revisión vieja / huella request distinta |409 invalid_state | Recuperable por recarga o nueva solicitud corregida; no retry ciego |
| Archivado, cambio identidad comprometida, guarda etapa/rol |409 invalid_state | Rechazo de estado sin transición |
| Capacidad no instalada |409 invalid_state | Rechazo definitivo para ese comando/despliegue, no estado terminal del proyecto; no guardar trabajo pendiente |
| Plan no existe al consultar |404 not_found | Quitar ausente 204; reemplazar requiere monto fuente |
| Tamaño/tipo |413 payload_too_large /415 unsupported_media_type | Rechazo antes de publicar; imagen inválida 422 |
| Bonificación excesiva / alta inicial inválida / monto agregado fuera de rango por comando |422 validation_failed | Operación completa rechazada |
| Imposible anular apertura con posteriores / monto negativo por anular ajuste |409 invalid_state | Primero corregir operaciones dependientes |
| Base no disponible o cancelación interna (también al resolver la sesión en el middleware común), S3 o proveedor instalado temporalmente inaccesible |503 service_unavailable | Recuperable, conservar estado; limpieza fallida tras retiro no cambia 204. Por eso las 28 operaciones declaran 503 (respuesta ServiceUnavailable, contrato v0.2.1) |
| COMMIT incierto sin poder comprobar |503 service_unavailable | Resultado desconocido, no borrar; reenviar mismo request_id o recargar revisión |
| Referencia activa y blob ausente / agregado fuera de rango existente |503 service_unavailable con alerta /500 internal | Invariante rota; no tratar como dato vacío |
| SQL privilegios/constraint inesperado/fallo de código |500 internal | Rollback/alerta, no detalle SQL al usuario |

No hay un estado terminal failed para proyectos/archivos subidos: rechazo nunca avanza entidad. La excepción terminal de negocio es apertura anulada (proyecto archivado y operación anulada, no restaurable). Una anulación de operación es definitiva y no se desanula. Dependencia temporal no se confunde con esa transición.

Errores de frontera propuestos: ErrNotFound, ErrRevisionConflict, ErrInvalidState, ErrCapabilityUnavailable, ErrAttachmentTooLarge, ErrAttachmentUnsupportedType, ErrAttachmentInvalidImage, ErrRequestConflict y FieldErrors. Adaptadores traducen errores de su módulo a esos significados sin importar store; unexpected conserva causa envuelta. El mapeo de error 409 en settings/party se hace en sus handlers usando invalid_state compartido, sin agregar código no usado.

## 10. Seguridad

Sesión/cookie __Host y CSRF globales de 001; sin CORS público ni enlaces compartidos. Autorización base antes de id y regla fina autoría/archivo dentro del servicio; nunca depender de UI. RLS tenant, FK compuestas y ruta de contenido autorizada protegen BOLA. Mass assignment se evita con DTO allowlist, DisallowUnknownFields y PATCH ausente/null explícitos. Inyección SQL se evita con sqlc parametrizado; EscapeLike escapa comodines para búsqueda literal. Nombres/notas/descripciones texto plano, salida escapada, no HTML de usuario. Para PDF, Content-Disposition attachment/nosniff y download_name generado evitan interpretar texto como otro tipo; validar firma no asegura que PDF carezca de contenido activo, riesgo explicitado y aceptado en P-5 A.

Files tienen metadata personal/EXIF posible, y contenido compartido con ambos roles: la sección operativa no recibe comprobantes de costos/empleados. Si producto pide acceso financiero por archivo, cambia modelo/permisos y P-5 antes de implementar. Secretos existentes del proveedor solo en entorno/hosting, no logs ni YAML de contrato; S3 privado/TLS según despliegue 001, no nueva promesa de cifrado del proveedor sin configurar hosting. Datos en backup sujetos a política operativa existente, no borrados por endpoint.

Controles de disponibilidad: JSON/body limit, tipo/tamaño/dimensiones de archivo, fechas/longitudes/rangos, cancelación y no decode de píxeles. Cuotas por cantidad/cargas simultáneas y tiempos nuevos quedan diferidos hasta evidencia de uso/hosting. No se añade una lista OWASP genérica: aplican control de objetos, autorización de campos, carga de archivos y agotamiento de recursos, con tests descritos.

## 11. Estructura de paquetes

```text
internal/project/
  service.go          dependencias, errores, transacciones
  project.go          Project y datos de referencia
  rules.go            validaciones/porcentajes/guardas puras
  search.go           filtros y normalización
  stages.go           cambio e historial
  archive.go          archivo/restauración
  notes.go            bitácora append-only
  attachments.go      protocolo S3 y referencia
  attachment_cleanup_sweep.go  barrido horario de retirados, CompanyDirectory y sus métricas (ADR-037)
  schedule.go         acuerdo/cobertura/proyección (fase dependiente)
  finance.go          coordinación y DTO de proveedor (fase dependiente)
  costs.go            lectura autorizada y margen (fase dependiente)
  http.go             handlers/DTOs/traducción a Problem
  store/              SQL propio y sqlc generado
internal/app/
  routes_projects.go  registro y wiring
```

Cambios controlados en settings/party para puertos InTx y guardas; no nuevos paquetes domain/repository/usecase por cada archivo. Tests junto al módulo por comportamiento: project_test, stages_integration_test, attachments_integration_test… sin nombres de fase o caso. Comentarios contienen T-004-Bnnn, no nombres de función ni archivos. Adaptadores de finanzas se ubican junto al dueño o en composición con firmas pequeñas; app no contiene algoritmos FIFO ni escritura de ledger.

## 12. Observabilidad y operación

### 12.1 Eventos y métricas

Reusar request logging con request_id técnico, route patrón, method/status, duración, tenant/user autorizados. No confundir request_id técnico de observabilidad con command request_id de idempotencia; este último no se etiqueta en métricas. No capturar URL/query/body, Content-Disposition recibido, firma/digest ni errores crudos S3. Nuevos eventos seguros: project_commit_uncertain{outcome=committed|rolled_back|unknown}, attachment_cleanup_failed{phase}, attachment_object_missing, project_finance_invariant_failed{kind}, capability_unavailable{capability}; ids tenant/project/attachment solo en logs operativos restringidos, nunca contenidos/key/importe.

Contadores: project_operations_total{operation,outcome}, attachment_transfer_total{direction,outcome}, project_capability_rejections_total{capability}, project_integrity_failures_total{kind}. Histograma/medición duración por operación y bytes agregados sin labels de tenant/UUID. Clases de outcome de project_operations_total y de project_trace (aclaración del 2026-12-10, revisión 2 del PR #132, §19): ok (2xx y 304), rejected (4xx salvo 409), conflict (409), unavailable (503), error (500 y pánico) y client_canceled. client_canceled sale de la misma marca con la que la línea de pedido común escribe 499 (httpx.WriteDBError ante db.ErrCanceled con el contexto del pedido cancelado, también cuando una descarga ya había enviado su 200), leída con httpx.ClientCanceled; tiene la misma precedencia que en la línea de pedido (antes que el pánico y el status: si el pánico llega después de la marca, aunque Recover aborte la respuesta, la línea conserva status=499 y event=client_canceled; solo un pánico sin marca previa es 500) y nunca se cuenta como ok ni como unavailable. Invariante: cada pedido del módulo suma exactamente una clave y su clase coincide con el status de su línea de pedido (499 ↔ client_canceled, 503 ↔ unavailable), unidas por request_id. El pedido cancelado sigue sumando a su tramo de duración, porque excluirlo ocultaría la lentitud que hace que el cliente se vaya (runbook de 001). Reusar exposición expvar/ops existente; no instalar OTel ni Prometheus adicional. Traza lógica por request **del módulo** en logs (evento project_trace; aclaración del 2026-12-10, §19): pasos db (uno por transacción; las llamadas a proveedores InTx cuentan dentro de su transacción), store_upload/store_download/store_delete y provider_<capacidad>:unavailable cuando la capacidad no está instalada, con resultado y duración seguros, sin SQL/textos. La autenticación ocurre antes, en el middleware común de 001, y no es un paso de la traza: su costo es la diferencia entre duration_ms de la línea de pedido común y la de project_trace, unidas por request_id; un 401/503 al resolver la sesión queda en la línea de pedido y en http_requests_total, no en project_trace ni en project_operations_total. No se instrumenta la autenticación por módulo. **Limpieza pendiente** (ADR-037, decisión del usuario del 2026-12-10; reemplaza la aclaración "sin gauge" del mismo día, §19): el barrido horario de §4.8 muestrea attachment_cleanup_pending (filas retiradas sin object_deleted_at en todas las empresas, contadas después de la limpieza de cada una, incluidas las que están dentro de la gracia) y attachment_cleanup_oldest_pending_seconds (ahora − removed_at más viejo, calculada al leer la métrica; 0 sin pendientes). Las dos valen -1 si la última corrida no midió todas las empresas. No necesitan un grant a crm_worker porque se leen con el rol de cada empresa. Contador attachment_cleanup_sweep_total{cleaned|delete_failed|record_failed|company_failed}; cleaned sube solo cuando la marca afectó una fila. Eventos del barrido: attachment_cleanup_sweep (resumen por corrida, sin ids), attachment_cleanup_failed{phase=sweep|sweep_record} y outcome=company_failed con tenant_id y reason cerrada; sin request_id ni project_trace. attachment_transfer_total{delete,…} cuenta también los Delete del barrido. El plazo de 7 días de NFR-004 se mide desde removed_at (la gauge de antigüedad), que nunca es posterior al primer attachment_cleanup_failed de ese archivo. Healthz sigue vida del proceso; readyz sigue dependencias/esquema de 001. No volver inválida toda operativa porque S3 de adjuntos está caído; medición de fallo sirve para alertar la capacidad.

### 12.2 Runbook

| Señal | Primera revisión / acción |
|---|---|
| 409 de finanzas y capabilities false | Composición/dependencias aprobadas e instaladas; no crear movimientos manuales para rellenar Project |
| 503 instalado | Disponibilidad DB/S3 y deadlines; comprobar operación por request/revisión antes de reenviar |
| commit_uncertain unknown | Releer estado autorizado por mismo request; conservar blob; nunca borrar por presunción de rollback |
| attachment_cleanup_failed o delete/failed en attachment_transfer_total; más de 10 fallos en 1h | Revisar credenciales/bucket. El barrido (ADR-037) reintenta solo en la corrida siguiente: no hace falta reenviar DELETE por cada evento. Mismo attachment_id repetido con phase=sweep mientras otros se limpian: falla propia de esa clave (retención u object lock del proveedor), revisar con el proveedor |
| attachment_cleanup_oldest_pending_seconds > 86400 (24 h) | El barrido no logra limpiar: estado del almacén, eventos phase=sweep, stopped en attachment_cleanup_sweep. Con el almacén sano, respaldo manual del párrafo siguiente en la empresa de los eventos |
| attachment_cleanup_oldest_pending_seconds > 518400 (6 días) | Escalar: está por vencer el plazo de 7 días de NFR-004 |
| gauges de limpieza en -1 por más de 2 h | El barrido no completa: company_failed (reason), tenant_roles_missing, disponibilidad de PostgreSQL y periodic task failed con task=attachment_cleanup_sweep |
| object_missing con referencia activa | Verificar política externa de borrado/versionado y restauración desde respaldo/inventario; no borrar fila para tapar el incidente |
| lock wait/409 suben | Verificar orden de locks, transacciones largas y ninguna conexión retenida durante S3; revisar planes con volumen del tenant |
| cuota/proyección no cuadra | Revisar snapshot monto/cobrado neto vigente y compensaciones; comparar orden/fecha local, no editar saldo cacheado |
| Operador recibe dato sensible | Incidente crítico; bloquear liberación, pruebas de JSON/permisos y revisar DTO/guard del endpoint |

La limpieza de objetos retirados tiene dos caminos (ADR-037). (1) El retiro HTTP borra el objeto después del COMMIT y registra object_deleted_at solo al confirmarse. (2) El barrido horario por empresa de §4.8 toma, con el rol de cada empresa, los retirados sin limpieza de más de 15 min, borra por clave conocida y marca; también muestrea las gauges de §12.1. No agrega privilegio, grant, policy ni migración: la lista de empresas sale de ListTenantIDs como crm_worker (solo tenants.id). Cubre la caída entre COMMIT y Delete (caída abrupta, o apagado que corta el pedido al vencer ShutdownTimeout), que no deja evento ni contador, y reintenta solos los Delete fallidos. Con el proceso corriendo, el almacén disponible y los pendientes dentro de los límites por corrida, un pendiente se limpia dentro de los 75 min posteriores al retiro, o en la primera corrida después de un arranque si el proceso estuvo caído más tiempo; más de 50 pendientes en una empresa se vacían a razón de al menos 50 por hora. Si el almacén sigue fallando, el plazo de 7 días de NFR-004 queda vigilado por la gauge de antigüedad: 24 h investigar, 6 días escalar. Mientras no haya alertas desplegadas, la revisión diaria es leer esas gauges. Respaldo manual: el Administrador consulta GET /projects/{id}/attachments?include_removed=true (settings.manage adicional), revisa cleanup_pending y reenvía DELETE del id retirado; 204 mantiene idempotencia y la fila registra object_deleted_at solo al confirmarse. Los huérfanos de Put sin fila requieren inventario del proveedor fuera de este puerto y no se promete detectarlos automáticamente. Hasta el 2026-12-10 este párrafo decía "sin worker ni privilegio global nuevo" y "no se pone una limpieza de todos los tenants en un scheduler sin diseñar su inventario/autorización": ADR-037 es ese diseño y revierte las dos frases (§19). Una gauge global como crm_worker (opción B) sigue descartada: pediría grant y policy nuevos sobre project_attachments.

### 12.3 Requisitos de despliegue propios

- **D-1**: ningún componente guarda query string de GET /api/v1/projects (puede contener nombres/direcciones). Extender procedimiento y tabla de entorno de docs/operacion-despliegue.md durante fase de implementación; canario por ruta, no copiar evidencia de 003.
- **D-2**: ningún componente registra bodies JSON/multipart de proyectos, notas, archivos ni margin-query. Canarios distintos para body JSON y bytes/nombre multipart; revisar app, proxy, CDN/APM/proveedor realmente existentes. Si no existe un componente se registra no aplicable, no verificado por suposición.
- **D-3**: bucket privado y límites/timeouts de proxy admiten exactamente cuerpo permitido sin permitir abuso; archivos solo por API autenticada, PDF attachment/nosniff. Probar sesión, tenant ajeno y retiro incluso con ETag.

Este cambio de diseño no altera operación-despliegue.md: su actualización verificable es tarea de fase, no afirmar cumplimiento sin entorno. La ausencia de entorno productivo se declara como límite del check, igual 003.

## 13. Performance y pruebas de carga

Una única sesión base secuencial con PostgreSQL real y datos sintéticos: una empresa con 100 proyectos abiertos/cerrados/archivados y 1.000 notas/cambios repartidos; página de 20. Por operación (lista/búsqueda, ficha y cambio de etapa) ejecutar 20 solicitudes de calentamiento excluidas y 200 medidas: 600 muestras medidas en total, sin tasa/concurrencia sostenida. Lista/búsqueda usa un término y combinación habitual documentados, no combina percentiles de consultas diferentes. Cambios de etapa alternan dos etapas válidas con revisión actual para medir mutaciones reales. Al activar finanzas ejecutar solo el bloque financiero (20+200) si la operativa no cambió.

Registrar latencias individuales, cantidad, p50, p95 y máximo por operación; p95 por rango más cercano es valor 190 de 200 ordenados. Objetivos p95 operativo ≤300 ms y financiero ≤500 ms, excluyendo archivos, sobre API con entorno (CPU/memoria/DB/toolchain) registrado. Es una estimación base reproducible, no garantía estadística ni capacidad sostenida. El tamaño sigue el criterio de 003 T-003-B801 y evidencia run2 (200 muestras por operación, calentamiento en tareas), sin copiar su volumen de 10.000 terceros ni exigir varias corridas. Fallo: diagnosticar consulta/contención, corregir y repetir solo el bloque afectado; ampliar solo ante uso previsto mayor o evidencia.

003 usa 10.000 terceros como referencia de búsqueda; no se traslada ese volumen a trabajos sin un uso que lo fundamente. No se exige una batería de tres corridas, 1.000 requests por operación, 20 req/s ni 100.000 notas. La muestra es un supuesto para probar el primer uso, no una cuota del producto ni una garantía para cualquier volumen.

NFR-002 se verifica con una carga válida en el límite y una excedida, cancelación y ausencia de conexión DB durante S3. Se observa consumo de memoria para detectar copias completas innecesarias, sin gate de memoria/slots nuevo. Tipo, bytes y dimensiones siguen siendo controles de seguridad de entrada. **Diferido**: cuotas por proyecto/empresa, número fijo de transferencias simultáneas, nuevo plazo fijo de transferencia y pruebas de carga sostenida. Se reabren ante saturación observada o una restricción concreta del alojamiento; no hay tarea de implementación anticipada.

Usar índices de data-model, lecturas por lote y limit+1. Búsqueda por contenido escanea tenant: si falla la medición base, medir EXPLAIN ANALYZE, luego ajustar consulta/índice, y solo si no alcanza proponer pg_trgm con ADR/impacto en bootstrap y tests. No afirmar que B-tree optimiza LIKE con comodín inicial. Sin caché de saldos ni contadores globales por tablero. Margin agrega por moneda antes de convertir y controla rango, no carga cada comprobante si el proveedor puede agregar en SQL seguro.

## 14. Supuestos y preguntas abiertas

| ID | Supuesto provisional | Qué cambia si no se confirma |
|---|---|---|
| S-1 | P-1…P-6 A resueltas; ya no son supuestos | Cambios futuros requieren decisión del usuario y documentos coherentes |
| S-2 | Muestra base inicial de 100 proyectos/1.000 notas y 200 mediciones por operación | Ampliar por uso previsto, latencia o saturación; no cuota comercial |
| S-3 | Motivo obligatorio para todo cambio efectivo de moneda | Regla simple de trazabilidad; texto interno compartido, sin logs/audit |
| S-4 | Moneda ajustable preservando P-3 A sin historia de hechos financieros ni versiones de cuotas; sin conversión de historia financiera | Una conversión posterior necesitaría diseño financiero y aprobación propios |
| S-5 | Adaptadores futuros respetarán tx/locks y su aprobación propia | Bloquea fases dependientes hasta entrega real, sin mocks en producción |
| S-6 | Valores operativos del barrido de limpieza (ADR-037): período 1 h, gracia 15 min, 50 filas por empresa y corrida, 60 s de presupuesto de borrado, corte tras 3 Delete fallidos seguidos. Umbrales de operación: antigüedad > 86400 s investigar, > 518400 s escalar, -1 por más de 2 h | Son ajustes operativos sin ADR nuevo: cambian la constante, esta fila, el runbook y los tests que fijan el valor. Una gracia menor acerca el barrido al retiro en curso (sin riesgo de corrección, con más Delete duplicados). Un período mayor o un límite menor alargan la cobertura de 75 min. Ningún valor puede llevar la cobertura cerca de 7 días. **Aceptados por el usuario el 2026-12-11** tal como están, como parte de la opción A. Hasta tener alertas desplegadas, la revisión diaria lee las gauges en /debug/vars; las alertas reales se configuran antes de habilitar adjuntos con datos reales |

**Preguntas bloqueantes de producto:** ninguna. Spec/plan y ADR-034…036 aprobados el 2026-12-09; Checkpoint documental del 2026-12-09: Redocly sin errores (1 aviso `info-license`, igual que 003), `make lint` y `git diff --check` en verde. 005 continúa Borrador con requisito de integración, no se aprueba aquí.

## 15. Riesgos y mitigación

| Riesgo | Mitigación / límite |
|---|---|
| Expectativa de 004 completamente financiera antes de 007 | P-1 explícita, contrato completo con disponibilidad, no declarar SC financiero cumplido antes |
| Guard de proveedores altera casos ya aprobados | P-2/P-3 aprobadas, ADR-034 Accepted, fase con regresión 002/003 y revisión independiente |
| Deadlocks por nuevas llamadas InTx | Orden global, no locks superiores desde snapshot, tests concurrentes y barrido de locks |
| PDF/EXIF compartido contiene contenido/ubicación sensibles | P-5, originales declarados, PDF descarga, comprobantes fuera de sección compartida; alternativa B si se requiere análisis |
| Huérfanos de S3 y COMMIT incierto | Relectura bajo lock y Delete solo probado. Los retirados con fila los limpia el barrido horario (ADR-037), con gauges de pendientes y antigüedad; sin List no se promete detectar huérfanos de Put |
| Barrido de limpieza: pausa del outbox, costo por empresa, claves que fallan siempre | Presupuesto de 60 s y corte tras 3 fallas seguidas; una sola InTenantTx por empresa sin pendientes; rotación tras un corte; revisar junto con los disparadores de ADR-005 sobre tenant_roles_total |
| Libro/costo parcial por despliegue o adaptador vacío | Available explícito, composición fail closed con datos instalados, error 503 sin cero |
| Redondeo/desbordes/IVA/múltiples monedas | Enteros comprobados, casos de borde y totales inclusivos sin sumar monedas |
| Reenvío tras cambios de normalización | Huella versionada/estable y retención por recurso, tests replays y no-op |

## 16. Matriz de mantenimiento

| Cuando cambie… | Actualizar en el mismo cambio… |
|---|---|
| P-n o alcance/activación | spec, research, plan, ADR Proposed/estado y fases; no aprobar por marcar tareas |
| Ruta/DTO/error/permiso | OpenAPI canónico, DTO/tests de contrato, tabla de endpoints y consumidor frontend al implementarlo |
| Tipo de etapa/transición/archivo | spec, state diagram, StageUsage/RoleUsage, historial, escenarios y regresión 002/003 |
| Tabla/constraint/grant/índice | data-model/ER, migración nueva, sqlc y db/invariants/queryrules |
| Dinero/porcentaje/cuota/proyección | spec, DD-8/9, contrato, TDD y adaptadores/consumidor 009 |
| Puerto o autoridad financiera | ADR nuevo si estructural, interfaces, contratos dependientes y coordinación de tx |
| Tipo/límite/servicio de archivo | spec P-5, contrato multipart/headers, ADR nuevo si cambia acceso, D-3 y pruebas S3 |
| Logs o infraestructura de despliegue | D-1/D-2/D-3, docs/operacion-despliegue y evidencia de cada entorno |
| Operación de limpieza (barrido de ADR-037, valores S-6, gauges, contador o eventos) | Runbook de docs/operacion-despliegue.md, §4.8/§12.1/§12.2/§14, tests que fijan los valores y, si cambia el registro de la tarea, 001 plan §11.1. Reactivar retirados, leer contenido o dar un permiso nuevo al barrido requiere ADR nuevo. No prometer List si no existe en puerto |

## 17. Glosario e impacto documental

Se agregan StageChange, ProjectNumber, ProjectRevision, ProjectCapabilities, OpeningOperation y definiciones de cobertura/proyección al glosario como términos aprobados de 004, con historial de moneda y versiones de cuotas. No se cambia modelo-dominio ni visión en este diseño; describen el destino y sus efectos siguen iguales. El índice ADR registra 034–036 Accepted por aprobación del usuario y 037 Accepted (decisión del usuario del 2026-12-10, opción A de la revisión 2 del PR #132); no se editan ADR previamente aceptados.

## 18. Hallazgos y validación del diseño

- README tiene estado antiguo (solo 001), mientras migraciones/rutas/tests muestran 002/003. Se reporta, no se corrige fuera de alcance.
- 003 §4.6 anticipa FOR SHARE para cliente; regla ejecutable rowlocks_test exige NO KEY UPDATE. Este diseño respeta código real y la referencia de 003 se corrige en este cambio aprobado.
- No existe StageUsage ni RoleUsage hoy, ni contratos InTx de referencia que aquí se proponen. No confundir firma de diseño con API implementada.
- Falta de List en ObjectStorage impide prometer barrido completo de huérfanos sin otro diseño de operación.
- make lint y Redocly se ejecutan por el orquestador con resultados exactos en el reporte externo; este documento no atribuye al diseño tests financieros/S3 aún inexistentes. Ningún test ejecutable, fuente, configuración o dependencia cambió.
- (2026-12-10) Los contratos de 001–003 tampoco declaran 503 por operación: dependen de la regla global de 001 ("cualquier operación puede responder 503") y de la descripción de ServerError. libopenapi-validator no rechaza un código no declarado (los tests de 001 que reciben 503 en /tenant/logo pasan sin que 001 lo declare), así que la validación por respuesta no detecta esta omisión. Se reporta; no se corrige fuera de 004.
- (2026-12-10, revisión 2 del PR #132) La "revisión por empresa" de §12.2 y del runbook se hace en realidad proyecto por proyecto: GET /projects/{id}/attachments?include_removed=true es la única lista de retirados y no existe una vista por empresa. El índice project_attachments_cleanup_idx (tenant_id, removed_at, id) ya permite consultar por empresa, pero ninguna consulta lo usa todavía. Con un evento attachment_cleanup_failed (lleva project_id) la revisión funciona. Sin evento (una caída entre COMMIT y Delete), el pendiente no se puede ubicar en la práctica.
- (2026-12-11, ADR-037) Resuelto: el barrido horario consulta project_attachments_cleanup_idx por empresa y encuentra los pendientes sin evento; el respaldo manual sigue siendo por proyecto. Hallazgo de documentación: 001 plan §11.1 decía que cada PeriodicTask abre "su propia InSystemTx(RoleWorker)", y el barrido abre InTenantTx por empresa. Ese texto se corrige en el mismo cambio.

## 19. Registro de cambios posteriores a la aprobación

| Fecha | Origen | Cambio | Naturaleza |
|---|---|---|---|
| 2026-12-10 | Revisión 1 de Codex del PR #132, hallazgo P2 | §8.1 y §9: el 503 service_unavailable también cubre base no disponible y cancelación interna, incluida la sesión en el middleware común. Las 28 operaciones lo declaran con components/responses/ServiceUnavailable. Contrato 0.2.0 → 0.2.1 (patch, como 0.4.1 de 001). Cobertura: T-004-B607 | Aclaración: el comportamiento ya existía (httpx.WriteDBError) |
| 2026-12-10 | Revisión 1 de Codex del PR #132, punto B602 | §12.1: project_trace es la traza del módulo (db, store_*, provider_*:unavailable). La autenticación queda en la línea de pedido común, unida por request_id. No se instrumenta | Acota el diseño a lo implementado; sin código nuevo |
| 2026-12-10 | Cierre de la fase 6 (PR #132) | §12.1 y §12.2: se retira la gauge attachment_cleanup_pending. Señales: delete/failed, attachment_cleanup_failed y revisión por tenant; límite aceptado de caída entre COMMIT y Delete | Resuelve una contradicción interna a favor de data-model §5 (sin consulta de sistema nueva). Corregido en la revisión 2: NFR-004 queda cubierto solo para los Delete fallidos con evento, no para la caída entre COMMIT y Delete (fila siguiente) |
| 2026-12-10 | Revisión 2 de Codex del PR #132, hallazgo P2 1 | §12.2, §18 y runbook: la caída entre COMMIT y Delete no deja evento ni contador, y el pendiente solo aparece en la lista de su proyecto, así que en ese caso no se garantiza el plazo de 7 días de NFR-004. Se corrige "NFR-004 sigue cubierto" de la fila anterior. Opciones planteadas al usuario: barrido periódico por empresa con la autorización existente (recomendada), gauge global con grant a crm_worker o acotar NFR-004 | Corrección de una afirmación; brecha abierta hasta que decida el usuario. Sin código |
| 2026-12-10 | Revisión 2 de Codex del PR #132, hallazgo P2 2 | §12.1: clase client_canceled en project_operations_total y project_trace, tomada de la misma marca que pone la línea de pedido en 499 (lectura nueva httpx.ClientCanceled, sin cambiar el comportamiento de 001); nunca ok ni unavailable. Cobertura: T-004-B608 | Aclaración de observabilidad: corrige una clasificación engañosa. Sin cambios de contrato ni de producto |
| 2026-12-10/11 | Decisión del usuario sobre el hallazgo P2 1 de la revisión 2 de Codex del PR #132 (opción A) | ADR-037 Accepted: barrido horario por empresa como tarea periódica del Dispatcher, inventario con ListTenantIDs como crm_worker y limpieza con el rol de cada empresa. Vuelven las gauges attachment_cleanup_pending y attachment_cleanup_oldest_pending_seconds y se suma attachment_cleanup_sweep_total. Cambian §1, §4.4, §4.8 (nueva), §5.2 (INV-18), §7, §11, §12.1, §12.2 (se revierte "sin worker"), §14 (S-6), §15, §16, §17 y §18; data-model §2.5, §5 y §6; 001 plan §11.1; runbook. **Cierra la brecha con NFR-004** registrada en la fila de la revisión 2 (hallazgo P2 1). Cobertura: T-004-B609 y T-004-B610 | Decisión estructural del usuario. Sin cambios de spec, contrato, permisos ni migraciones |
