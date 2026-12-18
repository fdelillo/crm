# ADR-041: Separación estática de permisos comerciales de presupuestos

**Status**: Proposed
**Fecha**: 2026-12-17
**Origen**: pedido actual de 005; complementa mecanismo de ADR-013, no cambia roles ni edita ADR Accepted.

## Contexto

FR-007 de 001, la descripción Permission de su OpenAPI y QuotesManage del código permiten crear/PDF/enviar/aprobar a ambos roles. El pedido actual exige que Operador arme/envíe/vea precios y que Administrador apruebe/anule/cancele/revoque. No alcanza ocultar una acción en UI ni atribuir esta regla al código actual.

## Decisión propuesta

Se conserva matriz estática y se propone separar quotes.approve, quotes.cancel y quotes.links.revoke, solo Admin. quotes.manage sigue ambos para crear/editar/duplicar/descartar/PDF/enviar/leer precios comerciales; projects.manage sigue base. Anular aprobación exige además movements.void. Autorización antes de recurso en handler y servicio; nada de if role disperso ni permisos configurables.

Después de aprobar este delta se actualizan juntos la fila FR-007 de 001, enum/descripción Permission, authz y pruebas de matriz/rutas. Estos archivos de 001 no se editan en esta propuesta. La matriz de 005 y sus capabilities describen el destino, no estado vigente. El Operador sigue sin costos/margen/caja/finanzas sensibles según visión y ADR-035.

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

Tres permisos y cambios coordinados en contrato/spec/código de 001 al implementar; no cambiar solo una capa. No se reemplaza ADR-013 porque su mecanismo estático y gobierno de cambios se mantienen; se amplía la matriz como ocurrió con suppliers.manage_contact. Pendiente aprobación del delta, y nunca se interpreta como aprobación de 005 o 006/007.
