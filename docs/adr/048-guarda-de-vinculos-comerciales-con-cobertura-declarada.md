# ADR-048: Guarda de vínculos comerciales del proyecto con cobertura declarada por módulo

**Status**: Accepted (aprobado por el usuario el 2026-12-28)
**Fecha**: 2026-12-28
**Origen**: revisión del PR #155 (005 fase 1, hallazgo «NoCommercialLinks»); spec 005 US-4.8, plan 005 §4.1/§4.5, DD-16; plan 004 DD-5 y delta F 7 («CommercialLinks compuesto»). Complementa ADR-034/035 y respeta ADR-043; no reemplaza ningún ADR aceptado.

## Contexto

004 declara el puerto `project.CommercialLinks` (`internal/project/links.go`): `CheckIdentityChangeInTx` informa si el cliente o la moneda de un proyecto ya no pueden cambiar y `ChangeProjectCurrencyInTx` le pide a 005 que recodifique o invalide sus presupuestos dentro de la misma transacción de `Update`. Mientras ningún módulo comercial existía, la composición le daba `NoCommercialLinks{}`, que responde «sin vínculos» y no hace nada. La única defensa es un chequeo en `project.NewService` (`project.go:111`): si el proveedor financiero está instalado y `Links` es exactamente `NoCommercialLinks`, el proceso no arranca.

El PR #155 instala `quote.Service` en `cmd/crm/serve.go`, pero `project.Deps.Links` sigue siendo `NoCommercialLinks{}`. Con eso, un borrador creado en un proyecto en ARS queda en ARS cuando un Administrador cambia el proyecto a USD (el PATCH de 004 lo permite y responde sin el aviso `draft_quotes_currency_changed`). En la fase 2 ese borrador recibe precios en ARS dentro de un proyecto USD, y la conexión prevista para la fase 3 (B303/B304) solo corrige cambios futuros: los borradores ya desfasados no se arreglan solos. El plan aprobado de 005 §4.1 ya decía «NoCommercialLinks deja de ser válido desde que 005 está instalado, aun con Finance.Available false»; el orden de las tareas lo contradecía.

El problema no es solo de 005. Hay tres módulos que pueden crear vínculos que fijan el cliente o la moneda de un proyecto: los presupuestos de 005 (envíos y borradores a recodificar), las imputaciones de costos de 006 (plan 006 DD-6: «app lo combina con CommercialLinks… no reemplaza por NoCommercialLinks porque Finance=false») y el libro de 007. 006 se está desarrollando en paralelo. El chequeo actual pregunta «¿es NoCommercialLinks?», y esa pregunta deja de servir en cuanto `Links` es cualquier otro proveedor: un `Links` que solo lee presupuestos pasaría el chequeo con el libro instalado, y uno que solo lee caja pasaría con presupuestos instalados, y en ambos casos faltaría una guarda sin que falle la compilación ni los tests existentes.

## Decisión

1. **Cada despliegue compone un proveedor de `CommercialLinks` que cubre todos los módulos instalados que pueden crear vínculos comerciales a un proyecto.** `NoCommercialLinks` solo es válido si ninguno de esos módulos está instalado.
2. **La cobertura se declara.** project (004, dueño del puerto) define un vocabulario cerrado de orígenes de vínculos y una interfaz opcional con la que cada proveedor dice cuáles lee:

   ```go
   // LinkSource is a module whose facts can fix the customer or the currency of a project.
   type LinkSource string

   const (
       LinkSourceQuotes LinkSource = "quotes" // 005
       LinkSourceLedger LinkSource = "ledger" // 007
       // LinkSourceCash lo agrega 006 al instalar su proveedor (T-006-B204).
   )

   // LinkCoverage is implemented by a CommercialLinks provider that really reads links: it names the modules it reads.
   // A provider that does not implement it, NoCommercialLinks included, covers nothing.
   type LinkCoverage interface {
       CoveredLinkSources() []LinkSource
   }

   // CoversLinksOf says whether the guard this service was built with reads the links of a module.
   func (s *Service) CoversLinksOf(src LinkSource) bool
   ```

3. **Se verifica al arrancar, en el constructor de cada módulo instalado (fail closed).** `quote.NewService` exige `Projects.CoversLinksOf(LinkSourceQuotes)`; `project.NewService` reemplaza su chequeo por tipo por «si `Finance.Available()`, exige cobertura de `LinkSourceLedger`» (estrictamente más fuerte: `NoCommercialLinks` sigue fallando); el constructor de cash de 006 exigirá `LinkSourceCash` cuando exista. Un despliegue mal compuesto no arranca, con el mismo patrón de `panic` de wiring que ya usa `project.NewService`.
4. **Varios proveedores se combinan en app con un adaptador compuesto** (el «CommercialLinks compuesto» del delta de 004 F 7): misma `db.Tx`, sin locks superiores al Project; `CheckIdentityChangeInTx` hace OR campo a campo; `ChangeProjectCurrencyInTx` se delega a todos (hoy solo el de presupuestos actúa; los demás devuelven resultado vacío) y combina los resultados con OR; el primer error se propaga sin degradarlo a «sin vínculos»; la cobertura es la unión de las de sus partes. Mientras haya un solo proveedor no hace falta adaptador.
5. **Cada módulo instala su proveedor en la misma fase en que puede crear su primer vínculo.** Para 005 eso es la fase 1: existen borradores, así que el cambio de moneda los recodifica en la transacción de 004 (plan 005 DD-16, tareas T-005-B107/B108). Lo que el módulo todavía no sabe tratar (en 005, presupuestos enviados o aprobados antes de las fases 5/7) se rechaza como error, nunca se responde como «sin vínculos».

## Fundamento

- Convierte en verificable la regla que el plan aprobado de 005 §4.1 ya enunciaba, y la extiende a 006/007 sin depender de quién mergea primero.
- La pregunta correcta no es «¿hay un proveedor?» sino «¿el proveedor lee los vínculos de los módulos instalados?». Con módulos desarrollados en paralelo, la primera deja huecos silenciosos.
- El constructor ya es el lugar donde project falla cerrado; reutilizar el patrón evita un mecanismo nuevo y alcanza a todas las composiciones (servidor, fixtures e2e y entornos de prueba), no solo a `serve.go`, que no tiene un test de wiring.
- La cobertura se declara una vez por proveedor y la unión del compuesto la hereda: agregar un módulo nuevo es una constante, un método y un chequeo en su constructor.
- Instalar el proveedor con el módulo evita que existan datos desfasados que después ninguna corrección futura repara.

## Alternativas consideradas

- **Registrar que 005 no se despliega a datos reales antes de la fase 3** (camino «a» de la revisión). Descartada: es un control de proceso que ningún test verifica, contradice el plan aprobado §4.1, deja la fase 2 cargando precios sobre borradores potencialmente desfasados y no evita el desfase en entornos de desarrollo o staging con datos persistentes. El costo de la corrección es bajo: en la fase 1 un borrador no tiene dinero propio.
- **Que quote verifique solo «Links no es NoCommercialLinks»**. Descartada: un `Links` que solo lee caja (006) pasaría el chequeo y la recodificación de borradores faltaría sin aviso; además, en cuanto `Links` deja de ser `NoCommercialLinks`, el chequeo actual de project deja de detectar un libro instalado sin su guarda.
- **Prohibir el cambio de moneda mientras haya borradores (409)**. Descartada: contradice la decisión de producto aprobada de 004 (P-3) y de 005 US-4.8 (los borradores se recodifican sin conversión).
- **Un test de composición en lugar del chequeo en el constructor**. Descartada: protege una sola composición; las fixtures y los entornos de prueba que construyen los servicios por su cuenta quedarían sin guarda.
- **Un registro global de módulos instalados en app, consultado por cada servicio**. Descartada: más maquinaria (estado compartido, orden de inicialización) para obtener lo mismo que un método de consulta sobre el servicio que ya se inyecta.
- **Que la reconciliación de la fase 3 corrija los borradores desfasados con un barrido**. Descartada: repara datos inconsistentes en lugar de impedirlos, y un barrido no sabe qué precios se cargaron sobre la moneda equivocada.

## Consecuencias

- Se gana una guarda que falla al arrancar cuando un módulo que crea vínculos no está cubierto, y la garantía de que ningún borrador queda en una moneda distinta de la de su proyecto (INV-24 de 005).
- 004 recibe un cambio aditivo en su código (`LinkSource`, `LinkCoverage`, `Service.CoversLinksOf` y el chequeo generalizado de `NewService`). Es un delta técnico de 004 que se aprueba junto con este ADR; no cambia firmas existentes ni el contrato HTTP de 004.
- El delta de 004 F 7 («CommercialLinks compuesto instalado aun sin quotes») se precisa: el compuesto declara la unión de coberturas, y con el libro instalado debe incluir `LinkSourceLedger`. El delta de 004 F 8 (`RetireQuoteApprovalInTx`) no cambia.
- 006 (T-006-B204) deberá agregar `LinkSourceCash`, declarar su cobertura y exigirla en su constructor. Quien mergee segundo entre 005 fase 1 y 006 fase 2 compone el adaptador. Este ADR no edita los documentos de 006.
- Los dobles de prueba que se componen con `Finance` disponible (`installedLinks`, `fakeLinks`, `noopLinks`, `recordingLedger`) tienen que declarar su cobertura; los de quote (`noProjects`) tienen que implementar `CoversLinksOf`.
- Trade-off aceptado: la cobertura es una declaración del proveedor, no una prueba de que lee lo que dice. La verifican las pruebas de integración de cada módulo (B107/B503/B703 en 005), no el compilador.
