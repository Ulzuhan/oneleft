# Datos de la biblioteca y reglas de colección

[Volver a la guía](GUIA.md) · [Ver la selección de juegos](../internal/library/editions.csv) · [Consultar el manifiesto del índice](../internal/catalog/release.json)

## Qué se guarda

Una cuenta tiene una biblioteca privada. Cada juego reúne el seguimiento, las horas, la valoración y las notas. Cada copia registra su propia plataforma, formato, edición, tienda, fecha, precio en euros, estado y fotos cuando corresponda. Dos copias de Hades, una de Steam y otra física de Switch, suman dos unidades en el inventario y un solo juego en la biblioteca.

La fecha de alta se registra automáticamente para las nuevas copias. La compra, el precio y la conservación pueden quedar sin confirmar. Los importes cero se distinguen de los desconocidos. Para las copias previas sin fecha de alta, el propietario puede revisar los datos antiguos en Inventario. La actualización conserva los datos guardados.

Al iniciar sesión por primera vez se crea una biblioteca sin juegos en propiedad. Los objetivos se calculan a partir de tus copias. Los perfiles compartidos se publican solo cuando eliges la selección y su audiencia.

## Búsqueda sin conexión

El buscador usa **139.904 fichas** con **107.740 identificadores de Steam sin ambigüedad en este índice**. La extracción del 20 de diciembre de 2026 procede de [datos estructurados de Wikidata publicados por FocalNull](https://github.com/focalnull/focalnull-data/tree/48823a992034edc1907def8e9f58339213935cba/sources/wikidata-details). Se usa únicamente el subdirectorio `wikidata-details`. Véanse la [licencia de la extracción](https://github.com/focalnull/focalnull-data/blob/48823a992034edc1907def8e9f58339213935cba/sources/wikidata-details/LICENSE-DATA.md) y las [condiciones de Wikidata](https://www.wikidata.org/wiki/Wikidata:Licensing). Los datos estructurados se ofrecen bajo [CC0](https://creativecommons.org/publicdomain/zero/1.0/).

El índice admite nombres y alias en inglés, español, francés y alemán, cuando existen. La búsqueda normaliza mayúsculas, acentos y signos de puntuación. El título de referencia puede conservar el nombre internacional. Se muestra el primer año conocido, hasta dos estudios, el género principal estimado y las plataformas reconocidas. Un año desconocido puede quedar vacío. La ficha puede contener omisiones, confundir versiones o corresponder a una edición distinta.

El [registro de plataformas](../internal/platform/systems.json) contiene 95 sistemas, con 552 títulos indexados para Nintendo Switch 2. La web, el servidor, el MCP y el generador del índice usan los mismos identificadores. Windows, macOS, Linux y DOS conservan el código `pc`. Las revisiones de hardware compatibles pueden ser alias, como Switch Lite. Switch 2 tiene el identificador `sw2`. Xbox original usa `xbog` y Xbox Series X|S conserva `xbox`.

Cada juego conserva sus copias y datos personales. Al abrir una ficha identificada por Wikidata, la aplicación también ofrece las plataformas que ha incorporado el índice. No reasigna ninguna copia. Si ya habías anotado «Switch 2» en la edición de una copia de Switch, revisa el soporte físico antes de corregir su plataforma. Las fichas manuales siguen disponibles para juegos ausentes o mal identificados.

La portada predeterminada combina título y plataforma. Las 335 fichas de referencia cuentan con textos en cuatro idiomas. Para otros juegos se puede editar la descripción, completar la duración estimada y añadir una portada propia. Las imágenes personales quedan en la biblioteca privada. Las publicaciones públicas pueden incluir portadas que el servidor obtiene de IGDB. Una visita solo las solicita a OneLeft. Las portadas antiguas sin procedencia siguen ocultas hasta comprobarlas. La comprobación manual de una página concreta solo consulta a IGDB títulos ya publicados y compara las imágenes en el servidor. El catálogo funciona sin consultar proveedores externos. El buscador de carátulas opcional requiere configuración del servidor y una petición explícita desde la ficha o por medio de una conexión con permiso para buscar en IGDB. [Cómo elegir una carátula](GUIA.md#carátulas-con-igdb).

## Retos de exclusivos

La selección **2026.12-6**, revisada el 21 de diciembre de 2026, cubre **334 títulos en diez consolas**. El denominador de un reto indica cuántos juegos incluye esta selección revisada. Cada fila de [editions.csv](../internal/library/editions.csv) incluye el identificador de Wikidata, las plataformas de lanzamiento y la disponibilidad física. El [registro de fuentes](../internal/library/evidence.json) añade la referencia, el soporte y la fecha de revisión por ficha.

| Consola y referencia para la revisión | Cualquier copia | Solo físicos |
|---|---:|---:|
| Nintendo Switch 2 · [Mario Kart World](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Mario-Kart-World-2790000.html), [Donkey Kong Bananza](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Donkey-Kong-Bananza-2785804.html) y [Kirby Air Riders](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Kirby-Air-Riders-2785805.html) | 27 | 19 |
| Nintendo Switch · [NSwitchEx](https://nswitchex.com/es/#all-time-exclusives) | 269 | 148 |
| [PS5](https://en.wikipedia.org/wiki/Category:PlayStation_5-only_games) | 2 | 2 |
| [PS4](https://en.wikipedia.org/wiki/Category:PlayStation_4-only_games) | 6 | 6 |
| [Nintendo 3DS](https://en.wikipedia.org/wiki/Category:Nintendo_3DS-only_games) | 6 | 6 |
| [GameCube](https://en.wikipedia.org/wiki/Category:GameCube-only_games) | 6 | 6 |
| [Game Boy Advance](https://en.wikipedia.org/wiki/Category:Game_Boy_Advance-only_games) | 6 | 6 |
| PS3 · [Gran Turismo 6](https://www.gran-turismo.com/us/products/gt6/) | 4 | 4 |
| Wii · [Wii Sports Resort](https://www.nintendo.com/en-gb/Games/Wii/Wii-Sports-Resort-283982.html) | 4 | 4 |
| Nintendo DS · [New Super Mario Bros.](https://www.nintendo.com/en-gb/Games/Nintendo-DS/New-Super-Mario-Bros-271969.html) | 4 | 4 |

La [revisión 2026.12-6](VERIFICACION-SWITCH.md) suma 164 juegos de Switch y 2 de Switch 2 (10172 a 10337). Conserva los hitos anteriores de 105 y 97 títulos de Switch y de 25 y 19 de Switch 2. Las cajas con código de descarga y el kart de Mario Kart Live cuentan en el reto general. Para el reto físico hace falta un soporte de juego válido.

En 2026.12-5 se añadieron 42 juegos de Switch y 15 de Switch 2 (10115 a 10171). [Fuentes por edición y cobertura por consola](EXCLUSIVOS.md). Los juegos que ya tenían ese identificador de Wikidata conservan su ficha, número local y datos personales. Una ficha manual sin identificador puede necesitar revisión. Si hay dos registros, comprueba la edición y usa la unión de fichas en Inventario. Los objetivos de la revisión anterior eran 63 y 60 en Switch y 10 y 8 en Switch 2. Se conserva el primer hito completado.

### Cómo se verifica una edición de Switch

Usamos el [catálogo de Nintendo](https://www.nintendo.com/au/pokemon/) y las fichas del distribuidor para comprobar título, plataforma, fecha y soporte. El [índice de candidatos](https://en.wikipedia.org/wiki/Category:Nintendo_Switch-only_games) y Wikidata ayudan a detectar ausencias. Contrastamos otras plataformas y las [versiones Nintendo Switch 2 Edition](https://www.nintendo.com/es-es/Hardware/Nintendo-Switch-2/Versiones-Nintendo-Switch-2-Edition-2785636.html) antes de incorporarlas al reto. Una ficha de la tienda por sí sola solo acredita que el juego existe para esa consola.

| Pokémon en el reto de Switch | Qué cuenta |
|---|---|
| Let's Go, Pikachu! y Let's Go, Eevee! | Cada versión jugable tiene ficha propia. |
| Espada y Escudo, Diamante Brillante y Perla Reluciente, Escarlata y Púrpura | Seis juegos. Los pases de expansión y el empaquetado doble no añaden títulos. Las [mejoras gratuitas de compatibilidad](https://www.nintendo.com/es-es/Hardware/Nintendo-Switch-2/Nintendo-Switch-2-Actualizaciones-gratuitas-de-juegos-2786093.html) de Escarlata y Púrpura conservan la versión de Switch. |
| Leyendas Pokémon Arceus, New Pokémon Snap, Detective Pikachu El regreso, Mundo misterioso Equipo de rescate DX y [Pokkén Tournament DX](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch/Pokken-Tournament-DX-1231536.html) | Cinco entregas. DX cuenta como lanzamiento diferenciado de su original. |

Son 13 fichas de Pokémon, todas con opción física. [Pokémon Champions](https://champions.pokemon.com/es-es/), [UNITE](https://www.pokemon.com/es/videojuegos-pokemon/pokemon-unite) y [Friends](https://press.pokemon.com/es-MX/products/Pokemon-Friends) tienen versiones en otros sistemas. También están disponibles en móvil [Quest](https://www.pokemon.com/es/videojuegos-pokemon/pokemon-quest/), [Café ReMix](https://press.pokemon.com/en/products/Pokemon-Cafe-ReMix) y la aplicación [HOME](https://home.pokemon.com/es-es/). [Rojo Fuego](https://www.nintendo.com/es-es/Juegos/Programas-descargables-Nintendo-Switch/Pokemon-Edicion-Rojo-Fuego-3031259.html) y Verde Hoja proceden de Game Boy Advance. Pokopia pertenece al reto de Switch 2.

El registro también identifica excepciones. [Xenoblade Chronicles 2](https://www.nintendo.com/es-es/Juegos/Nintendo-Switch-2-Edition/Xenoblade-Chronicles-2-Nintendo-Switch-2-Edition-3116254.html), [Xenoblade Chronicles 3](https://www.nintendo.com/es-es/Juegos/Nintendo-Switch-2-Edition/Xenoblade-Chronicles-3-Nintendo-Switch-2-Edition-3116255.html) y [Pikmin 4](https://www.nintendo.com/es-es/Juegos/Nintendo-Switch-2-Edition/Pikmin-4-Nintendo-Switch-2-Edition-Academia-Dandori-3188744.html) figuran en una sola consola en la extracción consultada, aunque Nintendo ya vende sus ediciones de Switch 2. Revisar [Hyrule Warriors, La era del cataclismo](https://www.nintendo.com/es-es/Juegos/Juegos-de-Nintendo-Switch-2/Hyrule-Warriors-La-era-del-cataclismo-Edicion-definitiva-3188822.html) cuando se publique la edición definitiva, prevista para el 25 de febrero de 2027.

### Reglas comunes

- [Leyendas Pokémon Z-A](https://www.nintendo.com/es-es/Juegos/Nintendo-Switch-2-Edition/Leyendas-Pokemon-Z-A-Nintendo-Switch-2-Edition-2827849.html) permite distinguir la edición de Switch 2 del juego de base. Cada caja se registra una vez. [Dynasty Warriors Origins](https://www.koeitecmoeurope.com/dw_origins/uk/) también tiene versiones en otros sistemas. Ninguno de los dos suma al reto de exclusivos.
- El reto de ocho plataformas sigue requiriendo ocho sistemas distintos. Los sistemas sin selección revisada quedan fuera de los logros de exclusivos.
- Solo cuenta una ficha revisada con una plataforma nativa. La emulación y la retrocompatibilidad quedan fuera. Una nueva versión con identidad propia se revisa por separado. Un port nativo del mismo juego hace que deje de ser exclusivo al actualizar la selección. La revisión de lanzamientos es manual.
- Un título con dos ediciones o dos regiones cuenta una vez. La posesión en una sola consola y las plataformas del índice abierto son insuficientes para acreditar una exclusiva. [Hades](https://www.wikidata.org/wiki/Q59756366) sirve de control multiplataforma.
- La selección física requiere una edición física y una copia válida de esa edición. Se incluyen las tarjetas llave, como [Pokémon Pokopia](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-2-games/Pokemon-Pokopia-2915161.html). Un código de descarga en caja cuenta solo para el reto general. Una suscripción identificada como tal queda fuera de ambos. Kirby Fighters 2, Kirby’s Dream Buffet, Super Kirby Clash, Drag x Drive y Nintendo Switch 2 Welcome Tour solo figuran en los retos generales. PC y Xbox se pueden agrupar y filtrar aunque todavía carezcan de una selección revisada.
- El progreso y los distintivos disponibles se calculan con las copias actuales. Los hitos guardan la primera fecha de consecución y la selección. OneLeft indica las colecciones completadas anteriormente que puede reconstruir aunque desconozca la fecha. Ampliar un reto o retirar una copia cambia el progreso actual. Los perfiles compartidos siguen mostrando la última instantánea publicada hasta la siguiente actualización o revocación del propietario.

## Mantenimiento

Reproducir el índice con la revisión fijada del repositorio de datos. El proceso comprueba la revisión, la presencia de los 1.000 fragmentos y la unicidad de las fichas. El resumen de integridad se calcula sobre el TSV descomprimido. La aplicación incluye el índice en el binario de Go.

```sh
python3 -B tools/prepare-index.py ../focalnull-data
python3 -B tools/audit-exclusives.py sw Pokémon Pikachu Pokkén
python3 -B tools/audit-exclusives.py sw
go test ./internal/catalog ./internal/library ./internal/steam
```

El informe local muestra los candidatos pendientes, las discrepancias de plataforma, las exclusiones documentadas y las fuentes de los casos revisados. Se puede repetir al actualizar el índice o antes de publicar una nueva selección. No consulta datos de usuarios ni actualiza los logros automáticamente. El filtro por saga depende de los alias del índice y puede omitir títulos ausentes de la extracción.

Para ampliar los retos, verificar las ediciones, sus regiones y sus plataformas nativas. Mantener los identificadores internos publicados, registrar la fuente y actualizar la versión de la selección en `internal/library/library.go`. Revisar los textos, las imágenes y las pruebas de los dos formatos. Repetir las comprobaciones de interfaz con una biblioteca existente. Actualizar solo el índice de búsqueda no cambia los objetivos.
