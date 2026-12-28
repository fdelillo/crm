# ADR-041: Separación estática de permisos comerciales de presupuestos

**Status**: Proposed
**Fecha**: 2026-12-17
**Origen**: pedido actual de 005; complementa mecanismo de ADR-013, no cambia roles ni edita ADR Accepted.

**Decisión de producto confirmada por el usuario el 2026-12-17: el Operador NO puede aprobar presupuestos; aprobación reservada a Administrador.** No es supuesto. El resto de la matriz y su separación técnica siguen propuestos. Este ADR sigue Proposed junto con 038–040 hasta revisar/aprobar 005; 006/007 ya quedaron aprobados el 2026-12-19 (P-1 B) y la revisión del 2026-12-27 comprobó que esta matriz coincide con la que pide 007 para la ruta propia de anulación.

## Contexto

FR-007 de 001 y la descripción Permission de su OpenAPI incluyen aprobar en quotes.manage, que el código otorga a ambos roles; todavía no hay implementación de presupuestos. La exclusión del Operador de aprobar está confirmada. La matriz restante propone que Operador arme/envíe/vea precios y que Administrador anule/cancele/revoque. No alcanza ocultar una acción en UI ni atribuir la regla nueva al código actual.

## Decisión propuesta

Se conserva matriz estática y se propone separar quotes.approve, quotes.cancel y quotes.links.revoke, solo Admin. quotes.manage sigue ambos para crear/editar/duplicar/descartar/PDF/enviar/leer precios comerciales; projects.manage sigue base. Anular aprobación exige además movements.void. Autorización antes de recurso en handler y servicio; nada de if role disperso ni permisos configurables.

La anulación de aprobación solo existe por la ruta propia de 005: 007 DD-7 exige en ella projects.manage + movements.void y que quote agregue quotes.approve, y la ruta común `POST /operations/{id}/void` de 006 la rechaza con 409 aunque el usuario tenga movements.void. No se agrega ningún permiso por esa integración.

Al implementar el diseño aprobado se actualizan juntos la fila FR-007 de 001, enum/descripción Permission, authz y pruebas de matriz/rutas; ese delta queda pendiente, no se vuelve a preguntar si el Operador aprueba. Estos archivos de 001 no se editan aquí. La matriz de 005 y sus capabilities describen el destino, no estado vigente. El Operador sigue sin costos/margen/caja/finanzas sensibles según visión y ADR-035.

## Fundamento

- Respeta el pedido explícito y hace verificable la diferencia con 001.
- Permisos por acciones con política diferente conservan trazabilidad de una fila por permiso.
- Evita conceder potestades financieras a quotes.manage o reutilizar settings.manage para revocar un PDF.

## Alternativas consideradas

- Mantener aprobar en quotes.manage: contradice pedido actual.
- Usar financial_operations.manage para aprobar y movements.void para toda acción Admin: funciona con roles actuales, confunde áreas comerciales y finanzas para futuras revisiones.
- if role==admin por endpoint o solo frontend: dispersa política y no conserva matriz auditable.
- Motor dinámico/roles configurables: fuera del MVP.

## Consecuencias

Tres permisos propuestos y cambios coordinados en contrato/spec/código de 001 al implementar; no cambiar solo una capa. No se reemplaza ADR-013 porque su mecanismo estático y gobierno de cambios se mantienen; se amplía la matriz como ocurrió con suppliers.manage_contact. Pendiente aprobación del diseño/delta técnico y resto de matriz; la prohibición de aprobar por Operador ya está decidida y nunca se interpreta como aprobación global de 005.
