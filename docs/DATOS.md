# Datos de la biblioteca y reglas de colección

[Volver a la guía](../README.md) · [Ver la selección de juegos](../internal/library/editions.csv) · [Consultar el manifiesto del índice](../internal/catalog/release.json)

## Qué se guarda

Una cuenta tiene una biblioteca privada. Cada juego reúne el seguimiento, las horas, la valoración y las notas. Cada copia registra su propia plataforma, formato, edición, tienda, fecha, precio en euros, estado y fotos cuando corresponda. Dos copias de Hades, una de Steam y otra física de Switch, suman dos unidades en el inventario y un solo juego en la biblioteca.

Al iniciar sesión por primera vez se crea una biblioteca sin juegos en propiedad. Los objetivos se calculan a partir de tus copias. Los perfiles compartidos se publican solo cuando eliges la selección y su audiencia.

## Búsqueda sin conexión

El buscador usa **139.904 fichas** con **107.740 identificadores de Steam sin ambigüedad en este índice**. La extracción del 20 de diciembre de 2026 procede de [datos estructurados de Wikidata publicados por FocalNull](https://github.com/focalnull/focalnull-data/tree/48823a992034edc1907def8e9f58339213935cba/sources/wikidata-details). Se usa únicamente el subdirectorio `wikidata-details`. Véanse la [licencia de la extracción](https://github.com/focalnull/focalnull-data/blob/48823a992034edc1907def8e9f58339213935cba/sources/wikidata-details/LICENSE-DATA.md) y las [condiciones de Wikidata](https://www.wikidata.org/wiki/Wikidata:Licensing). Los datos estructurados se ofrecen bajo [CC0](https://creativecommons.org/publicdomain/zero/1.0/).

El índice admite nombres y alias en inglés, español, francés y alemán, cuando existen. La búsqueda normaliza mayúsculas, acentos y signos de puntuación. El título de referencia puede conservar el nombre internacional. Se muestra el primer año conocido, hasta dos estudios, el género principal estimado y las plataformas reconocidas. Un año desconocido puede quedar vacío. La ficha puede contener omisiones, confundir versiones o corresponder a una edición distinta.

El [registro de plataformas](../internal/platform/systems.json) contiene 95 sistemas, con 552 títulos indexados para Nintendo Switch 2. La web, el servidor, el MCP y el generador del índice usan los mismos identificadores. Windows, macOS, Linux y DOS conservan el código `pc`. Las revisiones de hardware compatibles pueden ser alias, como Switch Lite. Switch 2 tiene el identificador `sw2`. Xbox original usa `xbog` y Xbox Series X|S conserva `xbox`.

Cada juego conserva sus copias y datos personales. Al abrir una ficha identificada por Wikidata, la aplicación también ofrece las plataformas que ha incorporado el índice. No reasigna ninguna copia. Si ya habías anotado «Switch 2» en la edición de una copia de Switch, revisa el soporte físico antes de corregir su plataforma. Las fichas manuales siguen disponibles para juegos ausentes o mal identificados.

Las ilustraciones de esta versión son genéricas o propias de OneLeft. Las 39 fichas de referencia incluyen textos breves en cuatro idiomas. Para otros juegos se puede editar la descripción, completar la duración estimada y añadir una portada propia. Las imágenes de usuario se quedan en la biblioteca privada. El catálogo funciona sin descargar carátulas o consultar un proveedor externo durante la búsqueda.

## Retos de exclusivos

La selección **2026.12-2** cubre 41 títulos de siete consolas. Es una primera selección revisada. El denominador de un reto nunca representa la totalidad de los exclusivos que han existido para ese sistema. Cada fila de [editions.csv](../internal/library/editions.csv) incluye el identificador de Wikidata, las plataformas de lanzamiento y la disponibilidad física que usa el reto.

| Consola y referencia para la revisión | Cualquier copia | Solo físicos |
|---|---:|---:|
| Nintendo Switch 2 · [Mario Kart World](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Mario-Kart-World-2790000.html), [Donkey Kong Bananza](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Donkey-Kong-Bananza-2785804.html) y [Kirby Air Riders](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Kirby-Air-Riders-2785805.html) | 3 | 3 |
| [Nintendo Switch](https://en.wikipedia.org/wiki/Category:Nintendo_Switch-only_games) | 12 | 11 |
| [PS5](https://en.wikipedia.org/wiki/Category:PlayStation_5-only_games) | 2 | 2 |
| [PS4](https://en.wikipedia.org/wiki/Category:PlayStation_4-only_games) | 6 | 6 |
| [Nintendo 3DS](https://en.wikipedia.org/wiki/Category:Nintendo_3DS-only_games) | 6 | 6 |
| [GameCube](https://en.wikipedia.org/wiki/Category:GameCube-only_games) | 6 | 6 |
| [Game Boy Advance](https://en.wikipedia.org/wiki/Category:Game_Boy_Advance-only_games) | 6 | 6 |

- [Leyendas Pokémon Z-A](https://www.nintendo.com/es-es/Juegos/Nintendo-Switch-2-Edition/Leyendas-Pokemon-Z-A-Nintendo-Switch-2-Edition-2827849.html) permite distinguir la edición de Switch 2 del juego de base. Cada caja se registra una vez. [Dynasty Warriors Origins](https://www.koeitecmoeurope.com/dw_origins/uk/) también tiene versiones en otros sistemas. Ninguno de los dos suma al reto de exclusivos.
- El reto de ocho plataformas sigue requiriendo ocho sistemas distintos. Los sistemas sin selección revisada quedan fuera de los logros de exclusivos.
- Solo cuenta una ficha revisada con una plataforma nativa. La emulación y la retrocompatibilidad quedan fuera. Una nueva versión con identidad propia se revisa por separado. Un port nativo del mismo juego hace que deje de ser exclusivo al actualizar la selección. La revisión de lanzamientos es manual.
- Un título con dos ediciones o dos regiones cuenta una vez. La posesión en una sola consola y las plataformas del índice abierto son insuficientes para acreditar una exclusiva. [Hades](https://www.wikidata.org/wiki/Q59756366) sirve de control multiplataforma.
- El reto físico requiere que exista una edición física y que la persona posea una. Kirby Fighters 2 solo figura en el reto general de Switch. PC y Xbox se pueden agrupar y filtrar aunque todavía carezcan de una selección revisada. Nunca se gana un logro por completar cero de cero.
- Los logros se calculan con las copias actuales. Si se retira la última copia válida, el reto vuelve a quedar pendiente y el distintivo deja de estar seleccionado en el borrador. Los perfiles compartidos son instantáneas. Para modificar una selección ya compartida hay que retirarla y crear otra.

## Mantenimiento

Reproducir el índice con la revisión fijada del repositorio de datos. El proceso comprueba la revisión, la presencia de los 1.000 fragmentos y la unicidad de las fichas. El resumen de integridad se calcula sobre el TSV descomprimido. La aplicación incluye el índice en el binario de Go.

```sh
python3 -B tools/prepare-index.py ../focalnull-data
go test ./internal/catalog ./internal/library ./internal/steam
```

Para ampliar los retos, verificar las ediciones, sus regiones y sus plataformas nativas. Mantener los identificadores internos publicados, registrar la fuente y actualizar la versión de la selección en `internal/library/library.go`. Revisar los textos, las imágenes y las pruebas de los dos formatos. Repetir las comprobaciones de interfaz con una biblioteca existente. Actualizar solo el índice de búsqueda no cambia los objetivos.
