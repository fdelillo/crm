# ADR-044: Caja efectivo por empresa y categorías de arqueo por sentido

**Status**: Proposed
**Clarificaciones**: P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006;
el diseño sigue pendiente de revisión y aprobación.
**Fecha**: 2026-12-18
**Origen**: 002 Historia 5 trasladada, FR-004; 006 Historias 1/6; complementa ADR-028.

## Contexto

002 retiró crear cuentas en favor de 006 y exige Caja efectivo en moneda base para
empresas nuevas/existentes. Su Seeder actual no crea cuentas y Category tiene tipo
fijo income/expense. ADR-028 anticipó cash_count_adjustment, pero un arqueo puede
generar entrada o salida: una categoría expense no puede clasificar ambas sin romper
semántica de configuración y reportes.

## Decisión

Se propone crear CashBook y MoneyAccount tipo cash con system_key default_cash,
saldo cero y moneda base al alta/migración. App compone Seeder de configuración y de
caja en la misma db.Tx del registro, sin import cash desde tenant/settings y sin
reaplicar configuración. La moneda se obtiene por puerto tenant InTx: no viene en
Template ni en la firma actual de Seeder. Backfill propio de 006 crea lo faltante
en todas las empresas, conserva renombres/archivo/configuración y restaura FORCE RLS
antes de commit, según procedimiento ADR-028. Cambiar moneda base o archivar caja no
la recrea ni convierte dinero. Cuenta con historia no cambia moneda/tipo.

P-6 A registra mantener cash_count_adjustment de tipo expense para faltante y agregar
cash_count_surplus de tipo income para sobrante, ambos con nombre inicial «Ajuste de
arqueo». Clave/tipo fijos, renombrables y no archivables. La migración de fase de arqueo
amplía CHECK y siembra ambas para existentes; Seeder las incluye para nuevas. Colisión
de nombre del usuario no se apropia: usa nombre sistema alternativo con sufijo estable
y longitud válida. No se edita ADR-028 ni configuración aprobada como si ya existieran.

Preview devuelve diferencia y activity_revision, sin reservar. Confirmar exige misma
revisión y recalcula bajo lock; guarda contado/esperado/diferencia/autor/UTC. Cero
guarda constancia sin movimiento; no cero usa categoría de su sentido y no genera
costo ni CC. Solo Admin y cuenta regular activa; fecha hoy local, contado firmado.

## Fundamento

- Cumple obligación de Caja efectivo sin duplicar moneda ni flujo de configuración.
- Dos claves respetan el tipo inmutable y permiten renombre seguro sin buscar por texto.
- Arqueo explícito conserva evidencia y no es una edición escondida del saldo.

## Alternativas consideradas

- Crear caja al primer ingreso: empresas sin caja y carreras; contradice alta inicial.
- Recrearla si se archiva o cambia moneda base: duplica intención y puede producir dinero
  en otra moneda; se conserva la identidad inicial.
- Categoría única expense para todo ajuste: tipado incorrecto de entrada.
- Categoría sin tipo o nuevo tipo adjustment: cambia el modelo aprobado de 002 para
  resolver un caso que dos claves existentes expresan con menos impacto.
- Posponer arqueo: P-6 C válida, pero deja Historia 6 P3 fuera de esta entrega; el diseño
  lo incluye en P-6 A elegida como última funcionalidad y no lo oculta en robustez.

## Consecuencias

Se gana puesta en marcha uniforme y arqueo coherente con configuración; se aceptan dos
categorías con igual etiqueta inicial en tipos diferentes y migración/coordinación con
002/001. 009 debe mostrar ajustes separados de actividad operativa. Ninguna cuenta de
cheques se crea aquí: 010 las crea al usar su funcionalidad con sus propios requisitos.
