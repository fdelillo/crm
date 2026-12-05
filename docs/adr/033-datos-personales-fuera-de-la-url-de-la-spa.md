# ADR-033: Datos personales fuera de la URL de la SPA (el término de búsqueda vive en el estado del historial)

**Status**: Accepted (aprobado por el usuario con `ui.md` de 003, 2026-12-05)
**Fecha**: 2026-12-04
**Origen**: spec 003, búsqueda incremental de la agenda (`specs/003-terceros/ui.md` §6.1, §11, DD-F3,
INV-F1, P-F10); rige para toda pantalla con sesión de las specs 004 a 010 que busque o pase datos
personales entre pantallas

## Contexto

La spec 003 trae la primera búsqueda por texto de la interfaz: la agenda busca mientras se escribe
por nombre, teléfono, email o documento (P-6). El término de búsqueda es, casi siempre, un dato
personal parcial ("perez", "8901"). La agenda también le pasa al alta lo que se buscó sin
resultados, para precargar el nombre o el teléfono.

Del lado del servidor ya está decidido (ADR-032, plan de 003 DD-21): el término viaja en la URL de
`GET /api/v1/parties`, con el requisito de despliegue **D-1** (ningún componente registra el *query
string* de esa ruta); los identificadores completos de la consulta de duplicados van en el cuerpo de
un `POST`, con el requisito **D-2**.

Falta decidir la URL **de la SPA**. La forma habitual de que una búsqueda sobreviva a volver atrás, a
recargar y a compartir un enlace es ponerla en la URL (`/parties?q=perez`). Fuerzas en tensión:

- La URL de la SPA se pide al servidor cada vez que se recarga la página o se abre un enlace: pasa por
  el proxy, la CDN y los registros de acceso de cada componente, que D-1 **no** cubre (D-1 habla de
  `/api/v1/parties`, no de `/parties`).
- La URL queda en el historial del navegador (sincronizado entre dispositivos en algunos navegadores),
  en los enlaces que se copian y pegan por WhatsApp o email, y en las capturas de pantalla de la barra
  de direcciones.
- El usuario espera que, al volver de una ficha, la agenda siga con su búsqueda.
- 001 ya resolvió casos parecidos sin la URL: el email prellenado entre pantallas va por
  `location.state` (DD-F9 de 001) y el token de los enlaces de email se mueve del fragmento a
  `history.state` (DD-F2 de 001). Eran decisiones locales; 003 es la primera spec con datos
  personales de terceros en la UI, y 004 a 010 van a buscar proyectos, movimientos y cheques por
  nombres de clientes y proveedores.
- NFR-F09 de 001 prohíbe datos de negocio en `localStorage` y `sessionStorage`.

## Decisión

1. **Ningún dato personal en la URL de la SPA**: ni en la ruta ni en el *query string* ni en el
   fragmento. Son datos personales los nombres, teléfonos, emails, documentos, direcciones y notas de
   terceros, y todo texto que el usuario escribe para buscarlos.
2. **El término de búsqueda asentado vive en el estado del historial** (`location.state` de React
   Router, que guarda `history.state`), bajo una clave por pantalla (`partySearch` en la agenda).
   Se escribe con una navegación `replace` a la misma ubicación, que conserva la ruta y el *query
   string*. Lo encapsula un hook de `lib/` (`useHistoryStateValue`), que reutilizan las búsquedas de
   004 a 010.
3. **Los datos que una pantalla le pasa a otra** (precargar un nombre o un teléfono) van por
   `location.state` de esa navegación, como DD-F9 de 001.
4. **En la URL sí van** los identificadores (UUID) y los filtros que no son datos personales (rol,
   "incluir archivados", estado, fechas, moneda): se pueden compartir y sobreviven a recargar.
5. **Vigilancia**: un test del hook comprueba que escribir el valor no cambia `pathname` ni `search`;
   los tests de pantalla comprueban la URL del router de memoria después de buscar; un E2E recorre la
   búsqueda, el alta y la ficha y comprueba `page.url()` después de cada paso. Toda spec que agregue
   un parámetro a una URL de la SPA lo revisa contra el punto 1 (matriz de mantenimiento de su
   `ui.md`).

## Fundamento

- Lo que no está en la URL no llega al servidor al recargar, ni a un proxy, ni a un enlace copiado:
  no hace falta extender D-1 a todas las rutas de la SPA ni verificarlo en cada componente.
- `history.state` es del estándar HTML: es por pestaña, sobrevive a atrás/adelante y a recargar, y no
  se envía en ningún pedido. Es el mismo mecanismo que 001 ya usa para el token de los enlaces.
- La experiencia que importa en la obra (buscar, abrir la ficha, volver y seguir con la misma
  búsqueda) se conserva; lo que se pierde es compartir una búsqueda por enlace, que la spec no pide.
- Un hook compartido evita que cada lista de 004 a 010 decida de nuevo y que alguna termine usando
  `useSearchParams` para el texto.

## Alternativas consideradas

- **Término en el *query string* de la SPA (`/parties?q=…`)**: es lo habitual y permite compartir la
  búsqueda, pero el término llega al servidor y a cada componente de la cadena en cada recarga, y
  queda en el historial sincronizado y en los enlaces copiados. Exigiría ampliar D-1 a todas las rutas
  de la SPA, con su canario en cada entorno, por un beneficio (compartir una búsqueda) que nadie pidió.
- **Término en el fragmento (`/parties#q=…`)**: el fragmento no viaja al servidor, pero queda en la
  barra de direcciones, en el historial y en los enlaces copiados.
- **Solo en memoria** (estado del componente, o un store de módulo): sin rastro fuera de la pestaña,
  pero un store de módulo es estado global por una sola pantalla y el estado del componente se pierde
  al ir a la ficha y volver; recargar también lo pierde.
- **`sessionStorage`**: sobrevive a recargar, pero NFR-F09 de 001 prohíbe datos de negocio ahí
  (permite solo marcas booleanas de UI).

## Consecuencias

- Ganás: ningún dato personal en URLs que salen del navegador; D-1 y D-2 siguen alcanzando; una regla
  y un hook para las búsquedas de las specs siguientes.
- Aceptás: la búsqueda no se comparte por enlace, y un enlace abierto en otra pestaña arranca sin el
  término (el filtro de rol sí viaja en la URL). Qué pasa al **duplicar** una pestaña depende del
  navegador y no está verificado: se comprueba en las pruebas manuales de 003 (S-F9 de `ui.md`), y el
  diseño funciona igual en los dos casos.
- **Persistencia local (el usuario lo aprobó sabiéndolo, 2026-12-05)**: el término no sale del navegador, pero
  `history.state` no es memoria efímera. Algunos navegadores lo guardan en disco para restaurar la
  sesión (MDN, `History.pushState`), como ya pasa con el token de los enlaces de 001. Lo mismo vale
  para el título del documento de la ficha, que sigue siendo el nombre del tercero (convención de 001:
  `document.title` = `<h1>`) y queda en el historial local. Es persistencia en el dispositivo, no una
  filtración al servidor ni a un enlace; evitarla también sería otra decisión.
- No cambia ADR-032: el término sigue viajando en la URL **de la API** con el requisito D-1; este ADR
  fija la URL **de la SPA**.

## Fuentes

- MDN, [`History: pushState()`](https://developer.mozilla.org/en-US/docs/Web/API/History/pushState):
  el objeto de estado se asocia a la entrada del historial, y algunos navegadores lo serializan a
  disco para restaurarlo después de reiniciar.
