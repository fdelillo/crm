# ADR-044: Caja efectivo por empresa y categorías de arqueo por sentido

**Status**: Accepted (aprobado por el usuario con la spec y el plan de 006, 2026-12-19)
**Clarificaciones**: P-1…P-6 A registradas en la sesión 2026-12-18 de spec 006.
**Fecha**: 2026-12-18 (precisiones de la revisión 2 incorporadas el 2026-12-19)
**Origen**: 002 Historia 5 trasladada, FR-004; 006 Historias 1/6; complementa ADR-028.

## Contexto

002 retiró crear cuentas en favor de 006 y exige Caja efectivo en moneda base para
empresas nuevas/existentes. Su Seeder actual no crea cuentas y Category tiene tipo
fijo income/expense. ADR-028 anticipó cash_count_adjustment, pero un arqueo puede
generar entrada o salida: una categoría expense no puede clasificar ambas sin romper
semántica de configuración y reportes.

## Decisión

Se propone crear CashBook y MoneyAccount tipo cash con system_key default_cash,
saldo cero, opening_date null y moneda base al alta/migración. M-5 A (2026-12-18)
permite fechas anteriores al alta o migración hasta una apertura explícita vigente;
anular esa apertura deja de nuevo la caja sembrada sin piso. Las cuentas manuales a
cero conservan su fecha como piso alternativo. Un CHECK de fila garantiza que
opening_date es null en default_cash y solo en ella.

App compone Seeder de configuración y caja en la misma db.Tx, sin import cash desde
tenant/settings ni reaplicar configuración. Se amplía industrytemplate.Seeder para
recibir SeedInput con TenantID, Template y BaseCurrency, datos que Register ya validó.
No lleva zona horaria ni reloj: la caja sembrada no calcula ninguna fecha. Se construye
el compuesto antes de tenant.Service, sin puertos hacia ese servicio ni inicialización
tardía. Backfill propio de 006 crea lo faltante en todas las empresas, conserva
renombres/archivo/configuración y restaura FORCE RLS antes de commit, según
procedimiento ADR-028. Cambiar moneda base o archivar caja no la recrea ni convierte
dinero. Cuenta con historia no cambia moneda/tipo.

P-6 A registra mantener cash_count_adjustment de tipo expense para faltante y agregar
cash_count_surplus de tipo income para sobrante, ambos con nombre inicial «Ajuste de
arqueo». Clave/tipo fijos, renombrables y no archivables. La migración de fase de arqueo
amplía CHECK y siembra ambas para existentes; Seeder las incluye para nuevas. Colisión
de nombre del usuario no se apropia: usa nombre sistema alternativo con sufijo estable
y longitud válida. No se edita ADR-028 ni configuración aprobada como si ya existieran.

Preview recibe solo contado y devuelve effective_on de hoy local, saldo a hoy
(excluye movimientos de mañana), diferencia y activity_revision, sin reservar.
Confirmar devuelve fecha como control y exige mismo día/revisión; recalcula bajo lock;
guarda contado/esperado/diferencia/autor/UTC. Cero guarda constancia sin movimiento; no
cero usa categoría de su sentido y no genera costo ni CC. Solo Admin y cuenta regular
activa; fecha hoy local, contado firmado.

## Fundamento

- Cumple obligación de Caja efectivo sin duplicar moneda ni flujo de configuración.
- Dos claves respetan el tipo inmutable y permiten renombre seguro sin buscar por texto.
- Arqueo explícito conserva evidencia y no es una edición escondida del saldo.

## Alternativas consideradas

- Fijar fecha mínima en alta/migración de la caja sembrada: impide cargar gastos
  históricos; M-5 A elige ausencia de piso hasta una apertura explícita vigente.
- Leer moneda del tenant.Service para construir su propio seeder: ciclo de construcción;
  Register ya dispone de la moneda y la entrega en SeedInput.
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
cheques se crea aquí: 010 las crea al usar su funcionalidad con sus propios requisitos,
y decide su opening_date según el CHECK o lo amplía en su migración.
