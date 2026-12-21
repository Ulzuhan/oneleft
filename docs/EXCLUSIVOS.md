# Cómo se revisan los exclusivos

[Reglas de colección](DATOS.md) · [Ediciones del reto](../internal/library/editions.csv) · [Fuentes y excepciones](../internal/library/evidence.json) · [Cliente MCP](MCP.md)

**Revisión 2026.12-5 del 21 de diciembre de 2026.** OneLeft cuenta **168 ediciones revisadas en diez sistemas**. El objetivo de Switch es de 105 juegos, 97 con edición física. El de Switch 2 es de 25 juegos, 19 en físico. Los retos miden el avance sobre la selección publicada. Ninguna de las fuentes consultadas acredita por sí sola que esté completa.

Una edición solo entra en el reto cuando hemos contrastado el lanzamiento, la plataforma nativa y el soporte. En la ficha del juego se puede consultar el motivo, la fuente y la fecha. Al ampliar el reto se conserva el hito anterior. Un hito sin fecha conocida se identifica como anterior a la revisión.

## Qué se comprueba

1. Identificar la **edición** por plataforma, título, año, región y, cuando existe, identificador de Wikidata. Distinguir una nueva versión jugable de un cambio de caja o un paquete. Las reservas y los anuncios quedan fuera.
2. Contrastar [plataformas en Wikidata](https://www.wikidata.org/wiki/Property:P400) con [IGDB](https://api-docs.igdb.com/). La presencia de una sola máquina en una ficha es una pista. Hay que buscar otros lanzamientos, versiones regionales, conversiones y posibles errores en el identificador.
3. Consultar a la editora, al fabricante o al distribuidor. Revisar también el país de venta y si la caja incluye cartucho, disco, tarjeta llave o solo un código. Una edición física en Japón puede contar aunque no exista una edición española. El reto físico acepta tarjetas llave, excluye cajas con código de descarga y requiere una copia de la plataforma correcta. Las suscripciones se excluyen de ambos retos.
4. Conservar una referencia fechada y comprobar los cambios contra el catálogo previo. Cuando aparece otra versión nativa de la misma edición se retira del reto de una sola plataforma. Una actualización gratuita de compatibilidad, la emulación o la retrocompatibilidad por sí solas conservan la plataforma de origen.

### Casos que cambian el recuento

- [NSwitchEx](https://nswitchex.com/es/#all-time-exclusives) es una referencia independiente para comprobar el catálogo físico, las variantes regionales y los lanzamientos previstos. Sus filtros también separan ports y ediciones para las dos generaciones. OneLeft enlaza la guía. La selección y los textos de cada ficha se han elaborado por separado.
- Nintendo distingue [mejoras gratuitas](https://www.nintendo.com/us/gaming-systems/switch-2/transfer-guide/games-with-free-updates/) de las [ediciones para Switch 2](https://www.nintendo.com/en-gb/Hardware/Nintendo-Switch-2/Nintendo-Switch-2-Edition-games-2785636.html). Escarlata y Púrpura se conservan en Switch. [Leyendas Pokémon Z-A](https://www.nintendo.com/es-es/Juegos/Nintendo-Switch-2-Edition/Leyendas-Pokemon-Z-A-Nintendo-Switch-2-Edition-2827849.html) dispone de las dos ediciones. [Desglose de las 13 fichas de Pokémon para Switch](DATOS.md#cómo-se-verifica-una-edición-de-switch).
- [Breath of the Wild también se publicó en Wii U](https://www.nintendo.com/en-gb/Games/Wii-U-games/The-Legend-of-Zelda-Breath-of-the-Wild-893260.html). [Bravely Default Flying Fairy HD Remaster llegó a PC y Xbox](https://press.na.square-enix.com/BRAVELY-DEFAULT-FLYING-FAIRY-HD-REMASTER-AVAILABLE-NOW-ON-PC-AND-XBOX). Ambos se excluyen.
- [Mario Golf: Super Rush](https://www.nintendo.com/store/products/mario-golf-super-rush-113273/) se atribuye a plataformas adicionales en la extracción local. Se ha contrastado con [IGDB](https://www.igdb.com/games/mario-golf-super-rush) y Nintendo. Corregimos su búsqueda por plataforma y respetamos las copias del usuario. El cruce de datos brutos mantiene la discrepancia.
- Las fichas con soporte pendiente de confirmar, como [Mouse Work](https://www.nintendo.com/us/store/products/mouse-work-switch-2/) y [Tokyo Scramble](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-2-games/TOKYO-SCRAMBLE-3016780.html), se pueden investigar en el apartado de posibles exclusivos. Quedan fuera de los logros.

## Cobertura por plataforma

Para la comparación se usa la extracción [CC0 de Wikidata](../internal/catalog/release.json) del 20 de diciembre. La consulta pública de IGDB del día 21 alcanzó 93 de los 95 sistemas. Los códigos [de plataforma](../internal/platform/igdb.json) sin correspondencia fiable se marcan con una raya. El código `pc` reúne varios sistemas. El índice local agrupa versiones de hardware y solo contempla sus plataformas reconocidas.

- **Índice** e **IGDB** indican fichas con una sola máquina según cada fuente y los filtros de la comparación. Son poblaciones distintas y pueden contener errores.
- **Coinciden** exige título o alias normalizado y año idénticos, sin emparejamientos ambiguos. Se obtuvieron 59.131 coincidencias. **Pendientes** descuenta las fichas y excepciones ya examinadas. Quedan 58.981 indicios, muchos en PC. Los nombres alternativos, años de salida regionales o catálogos incompletos pueden dejar fuera lanzamientos válidos.
- **Reto** y **Físicos** proceden de la revisión editorial independiente. La columna de pendientes nunca incrementa el objetivo. Puede haber juegos ya comprobados que no aparezcan en la intersección automática.

| Plataforma | Índice | IGDB | Coinciden | Pendientes | Reto | Físicos |
|---|---:|---:|---:|---:|---:|---:|
| Nintendo Switch 2 | 33 | 52 | 31 | 2 | 25 | 19 |
| Nintendo Switch | 483 | 5023 | 310 | 217 | 105 | 97 |
| Wii U | 174 | 324 | 141 | 141 | 0 | 0 |
| Wii | 677 | 901 | 450 | 446 | 4 | 4 |
| GameCube | 139 | 133 | 99 | 94 | 6 | 6 |
| Nintendo 64 | 214 | 185 | 130 | 130 | 0 | 0 |
| Super Nintendo | 767 | 909 | 301 | 301 | 0 | 0 |
| Nintendo Entertainment System | 636 | 1123 | 272 | 272 | 0 | 0 |
| Famicom Disk System | 99 | 115 | 58 | 58 | 0 | 0 |
| New Nintendo 3DS | 3 | 6 | 1 | 1 | 0 | 0 |
| Nintendo 3DS | 399 | 1070 | 300 | 294 | 6 | 6 |
| Nintendo DSi | 69 | 515 | 53 | 53 | 0 | 0 |
| Nintendo DS | 809 | 1997 | 518 | 518 | 4 | 4 |
| Game Boy Advance | 430 | 1000 | 284 | 283 | 6 | 6 |
| Game Boy Color | 263 | 724 | 141 | 141 | 0 | 0 |
| Game Boy | 272 | 614 | 123 | 123 | 0 | 0 |
| Virtual Boy | 22 | 42 | 18 | 18 | 0 | 0 |
| Game & Watch | 28 | 26 | 9 | 9 | 0 | 0 |
| Pokémon Mini | 10 | 34 | 8 | 8 | 0 | 0 |
| PlayStation 5 | 26 | 240 | 16 | 14 | 2 | 2 |
| PlayStation 4 | 136 | 694 | 61 | 55 | 6 | 6 |
| PlayStation 3 | 242 | 414 | 158 | 154 | 4 | 4 |
| PlayStation 2 | 907 | 1675 | 522 | 522 | 0 | 0 |
| PlayStation | 843 | 1622 | 403 | 403 | 0 | 0 |
| PlayStation Vita | 134 | 401 | 84 | 84 | 0 | 0 |
| PlayStation Portable | 394 | 878 | 249 | 249 | 0 | 0 |
| PlayStation VR2 | 0 | 37 | 0 | 0 | 0 | 0 |
| PlayStation VR | 0 | 64 | 0 | 0 | 0 | 0 |
| Xbox Series X&#124;S | 2 | 15 | 0 | 0 | 0 | 0 |
| Xbox One | 19 | 168 | 13 | 13 | 0 | 0 |
| Xbox 360 | 283 | 587 | 202 | 202 | 0 | 0 |
| Xbox (2001) | 118 | 148 | 94 | 94 | 0 | 0 |
| PC | 102660 | 95487 | 52039 | 52039 | 0 | 0 |
| Dreamcast | 116 | 248 | 72 | 72 | 0 | 0 |
| Sega Saturn | 155 | 360 | 81 | 81 | 0 | 0 |
| Sega 32X | 3 | 14 | 1 | 1 | 0 | 0 |
| Mega-CD | 56 | 93 | 32 | 32 | 0 | 0 |
| Mega Drive | 324 | 552 | 163 | 163 | 0 | 0 |
| Master System | 80 | 181 | 43 | 43 | 0 | 0 |
| SG-1000 | 3 | 44 | 2 | 2 | 0 | 0 |
| Game Gear | 56 | 117 | 33 | 33 | 0 | 0 |
| Sega Pico | 6 | 52 | 3 | 3 | 0 | 0 |
| Atari Jaguar CD | 3 | 12 | 2 | 2 | 0 | 0 |
| Atari Jaguar | 32 | 33 | 22 | 22 | 0 | 0 |
| Atari Lynx | 27 | 47 | 17 | 17 | 0 | 0 |
| Atari 7800 | 5 | 32 | 4 | 4 | 0 | 0 |
| Atari 5200 | 5 | 12 | 0 | 0 | 0 | 0 |
| Atari 2600 | 218 | 471 | 134 | 134 | 0 | 0 |
| Atari ST | 56 | 70 | 12 | 12 | 0 | 0 |
| Atari 8-bit | 105 | 209 | 33 | 33 | 0 | 0 |
| Neo Geo | 5 | 3 | 0 | 0 | 0 | 0 |
| Neo Geo CD | 4 | 8 | 1 | 1 | 0 | 0 |
| Neo Geo MVS | 6 | 6 | 1 | 1 | 0 | 0 |
| Neo Geo Pocket Color | 26 | 81 | 18 | 18 | 0 | 0 |
| Neo Geo Pocket | 5 | 14 | 3 | 3 | 0 | 0 |
| PC Engine | 115 | 188 | 28 | 28 | 0 | 0 |
| PC Engine CD | 12 | 179 | 5 | 5 | 0 | 0 |
| PC Engine SuperGrafx | 1 | 3 | 1 | 1 | 0 | 0 |
| PC-FX | 17 | 32 | 6 | 6 | 0 | 0 |
| PC-9800 | 49 | 307 | 15 | 15 | 0 | 0 |
| PC-8800 | 23 | 81 | 2 | 2 | 0 | 0 |
| WonderSwan | 33 | 89 | 13 | 13 | 0 | 0 |
| WonderSwan Color | 26 | 80 | 9 | 9 | 0 | 0 |
| Playdia | 1 | 32 | 1 | 1 | 0 | 0 |
| Commodore 64 | 673 | 810 | 161 | 161 | 0 | 0 |
| Amiga | 331 | 421 | 98 | 98 | 0 | 0 |
| Amiga CD32 | 1 | 16 | 0 | 0 | 0 | 0 |
| Commodore CDTV | 0 | 1 | 0 | 0 | 0 | 0 |
| VIC-20 | 22 | 57 | 4 | 4 | 0 | 0 |
| Commodore 128 | 0 | — | — | — | 0 | 0 |
| 3DO Interactive Multiplayer | 55 | 168 | 37 | 37 | 0 | 0 |
| Philips CD-i | 48 | 118 | 32 | 32 | 0 | 0 |
| Magnavox Odyssey | 7 | 28 | 6 | 6 | 0 | 0 |
| Magnavox Odyssey² | 22 | 92 | 12 | 12 | 0 | 0 |
| Intellivision | 53 | 109 | 38 | 38 | 0 | 0 |
| ColecoVision | 10 | 65 | 4 | 4 | 0 | 0 |
| Vectrex | 8 | 89 | 5 | 5 | 0 | 0 |
| Super Cassette Vision | 2 | 23 | 2 | 2 | 0 | 0 |
| Playdate | 59 | 731 | 21 | 21 | 0 | 0 |
| Evercade | 0 | 4 | 0 | 0 | 0 | 0 |
| N-Gage | 22 | 32 | 17 | 17 | 0 | 0 |
| OUYA | 1 | 45 | 1 | 1 | 0 | 0 |
| Meta Quest | 7 | 160 | 3 | 3 | 0 | 0 |
| Arcade | 910 | 2416 | 492 | 492 | 0 | 0 |
| ZX Spectrum | 274 | 539 | 60 | 60 | 0 | 0 |
| Amstrad CPC | 212 | 195 | 22 | 22 | 0 | 0 |
| MSX | 120 | 277 | 24 | 24 | 0 | 0 |
| MSX2 | 10 | 63 | 4 | 4 | 0 | 0 |
| BBC Micro | 37 | 171 | 9 | 9 | 0 | 0 |
| Sharp X68000 | 4 | 73 | 3 | 3 | 0 | 0 |
| FM Towns | 5 | 29 | 2 | 2 | 0 | 0 |
| Apple II | 185 | 301 | 78 | 78 | 0 | 0 |
| iOS / iPadOS | 526 | 4077 | 124 | 124 | 0 | 0 |
| Apple TV | 0 | — | — | — | 0 | 0 |
| Android | 222 | 2889 | 27 | 27 | 0 | 0 |

## Fuentes para las 57 incorporaciones

Los enlaces apuntan a la versión consultada. Un cambio de disponibilidad o región puede afectar a su venta actual. Los títulos de IGDB sirven para contrastar la identidad de la edición. En el [registro completo](../internal/library/evidence.json) se conserva la fuente de cada decisión, incluidas las excepciones.

| Edición | Plataforma | Fuente del lanzamiento | Contraste |
|---|---|---|---|
| Fire Emblem: Fortune's Weave | Switch 2 | [Cartucho](https://www.nintendo.com/us/store/products/fire-emblem-fortunes-weave-125688/) | [IGDB](https://www.igdb.com/games/fire-emblem-fortunes-weave) |
| Orbitals | Switch 2 | [Cartucho](https://www.nintendo.com/us/store/products/orbitals-128083/) | [IGDB](https://www.igdb.com/games/orbitals--1) |
| Star Fox | Switch 2 | [Cartucho](https://www.nintendo.com/us/store/products/star-fox-125676/) | [IGDB](https://www.igdb.com/games/star-fox--5) |
| Nintendo Switch Sports Resort | Switch 2 | [Cartucho](https://www.nintendo.com/us/store/products/nintendo-switch-sports-resort-125691/) | [IGDB](https://www.igdb.com/games/nintendo-switch-sports-resort) |
| The Legend of Zelda: Ocarina of Time | Switch 2 | [Cartucho](https://www.nintendo.com/en-ca/store/products/the-legend-of-zelda-ocarina-of-time-125698/) | [IGDB](https://www.igdb.com/games/the-legend-of-zelda-ocarina-of-time--1) |
| Fast Fusion | Switch 2 | [Descarga](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-2-games/Fast-Fusion-2807412.html) | [IGDB](https://www.igdb.com/games/fast-fusion) |
| Shine Post: Be Your Idol! | Switch 2 | [Tarjeta llave](https://www.konami.com/games/shinepost/) | [IGDB](https://www.igdb.com/games/shine-post-be-your-idol) |
| Survival Kids | Switch 2 | [Tarjeta llave](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-2-games/Survival-Kids-2807680.html) | [IGDB](https://www.igdb.com/games/survival-kids--1) |
| eFootball Kick-Off! | Switch 2 | [Tarjeta llave](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-2-games/eFootball-Kick-Off--3060035.html) | [IGDB](https://www.igdb.com/games/efootball-kick-off) |
| Rhythm Paradise Groove | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Rhythm-Paradise-Groove-2786371.html) | [IGDB](https://www.igdb.com/games/rhythm-heaven-groove) |
| Ultra Street Fighter II: The Final Challengers | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/ULTRA-STREET-FIGHTER-II-The-Final-Challengers-1174793.html) | [IGDB](https://www.igdb.com/games/ultra-street-fighter-ii-the-final-challengers) |
| Taiko no Tatsujin: Drum 'n' Fun! | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Taiko-no-Tatsujin-Drum-n-Fun--1455739.html) | [IGDB](https://www.igdb.com/games/taiko-no-tatsujin-drum-n-fun) |
| Disney Tsum Tsum Festival | Switch | [Cartucho](https://www.bandainamcoent.com/games/disney-tsum-tsum-festival) | [IGDB](https://www.igdb.com/games/disney-tsum-tsum-festival) |
| Dr Kawashima's Brain Training for Nintendo Switch | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Dr-Kawashima-s-Brain-Training-for-Nintendo-Switch-1656777.html) | [IGDB](https://www.igdb.com/games/dr-kawashimas-brain-training-for-nintendo-switch) |
| Good Job! | Switch | [Descarga](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Good-Job--1748054.html) | [IGDB](https://www.igdb.com/games/good-job) |
| Jump Rope Challenge | Switch | [Descarga](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Jump-Rope-Challenge-1797663.html) | [IGDB](https://www.igdb.com/games/jump-rope-challenge) |
| Buddy Mission: Bond | Switch | [Cartucho](https://www.nintendo.com/jp/switch/aq2fa/products/soft.html) | [IGDB](https://www.igdb.com/games/buddy-mission-bond) |
| The Legend of Zelda: Skyward Sword HD | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/The-Legend-of-Zelda-Skyward-Sword-HD-1923575.html) | [IGDB](https://www.igdb.com/games/the-legend-of-zelda-skyward-sword-hd) |
| Ultra Kaiju Monster Rancher | Switch | [Cartucho](https://www.nintendo.com/us/store/products/ultra-kaiju-monster-rancher-switch/) | [IGDB](https://www.igdb.com/games/ultra-kaiju-monster-rancher) |
| Nintendo Labo Toy-Con 02 Robot Kit | Switch | [Cartucho](https://www.nintendo.com/en-gb/games/oms/labo/robot.html) | [IGDB](https://www.igdb.com/games/nintendo-labo-toy-con-02-robot-kit) |
| Nintendo Labo Toy-Con 01 Variety Kit | Switch | [Cartucho](https://www.nintendo.com/en-gb/games/oms/labo/variety.html) | [IGDB](https://www.igdb.com/games/nintendo-labo-toy-con-01-variety-kit) |
| Super Monkey Ball: Banana Rumble | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Super-Monkey-Ball-Banana-Rumble-2528573.html) | [IGDB](https://www.igdb.com/games/super-monkey-ball-banana-rumble) |
| Snipperclips: Cut It Out, Together! | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Snipperclips-Cut-it-out-together--1173331.html) | [IGDB](https://www.igdb.com/games/snipperclips-cut-it-out-together) |
| Fitness Boxing | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Fitness-Boxing-1451183.html) | [IGDB](https://www.igdb.com/games/fitness-boxing) |
| BoxBoy! + BoxGirl! | Switch | [Descarga](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/BOXBOY-BOXGIRL--1514293.html) | [IGDB](https://www.igdb.com/games/box-boy-plus-box-girl) |
| Cadence of Hyrule: Crypt of the NecroDancer Featuring The Legend of Zelda | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Cadence-of-Hyrule-Crypt-of-the-NecroDancer-Featuring-The-Legend-of-Zelda-1533129.html) | [IGDB](https://www.igdb.com/games/cadence-of-hyrule-crypt-of-the-necrodancer-featuring-the-legend-of-zelda) |
| The Stretchers | Switch | [Descarga](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/The-Stretchers-1655738.html) | [IGDB](https://www.igdb.com/games/the-stretchers) |
| Pikmin 3 Deluxe | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Pikmin-3-Deluxe-1821101.html) | [IGDB](https://www.igdb.com/games/pikmin-3-deluxe) |
| Super Mario 3D World + Bowser's Fury | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Super-Mario-3D-World-Bowser-s-Fury-1832228.html) | [IGDB](https://www.igdb.com/games/super-mario-3d-world-plus-bowsers-fury) |
| Game Builder Garage | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Game-Builder-Garage-1964648.html) | [IGDB](https://www.igdb.com/games/game-builder-garage) |
| Miitopia | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Miitopia-1923516.html) | [IGDB](https://www.igdb.com/games/miitopia--1) |
| Fitness Boxing: Fist of the North Star | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/Fitness-Boxing-Fist-of-the-North-Star-2265908.html) | [IGDB](https://www.igdb.com/games/fitness-boxing-fist-of-the-north-star) |
| The World Ends with You: Final Remix | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/The-World-Ends-With-You-Final-Remix-1325998.html) | [IGDB](https://www.igdb.com/games/the-world-ends-with-you-final-remix) |
| Luigi's Mansion 2 HD | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Luigi-s-Mansion-2-HD-2442032.html) | [IGDB](https://www.igdb.com/games/luigis-mansion-2-hd) |
| Another Code: Recollection | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Another-Code-Recollection-2439372.html) | [IGDB](https://www.igdb.com/games/another-code-recollection) |
| Fitness Boxing feat. Hatsune Miku | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Fitness-Boxing-feat-HATSUNE-MIKU-2618708.html) | [IGDB](https://www.igdb.com/games/fitness-boxing-feat-hatsune-miku) |
| Donkey Kong Country Returns HD | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Donkey-Kong-Country-Returns-HD-2590475.html) | [IGDB](https://www.igdb.com/games/donkey-kong-country-returns-hd) |
| Disney Music Parade: Encore | Switch | [Cartucho](https://www.nintendo.com/sg/games/switch/detail/70010000086818) | [IGDB](https://www.igdb.com/games/disney-music-parade-encore) |
| New Super Mario Bros. U Deluxe | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/New-Super-Mario-Bros-U-Deluxe-1438640.html) | [IGDB](https://www.igdb.com/games/new-super-mario-bros-u-deluxe) |
| Hyrule Warriors: Definitive Edition | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Hyrule-Warriors-Definitive-Edition-1325999.html) | [IGDB](https://www.igdb.com/games/hyrule-warriors-definitive-edition) |
| Beyond the Dark: Nightwatch | Switch 2 | [Descarga](https://www.nintendo.com/us/store/products/beyond-the-dark-nightwatch-switch-2/) | [IGDB](https://www.igdb.com/games/beyond-the-dark-nightwatch) |
| Chillin' by the Fire | Switch 2 | [Descarga](https://oinkgames.com/en/games/digital/chillin-by-the-fire/) | [IGDB](https://www.igdb.com/games/chillin-by-the-fire) |
| Chit Chat Party! | Switch 2 | [Descarga](https://chitchatparty.gungho.jp/en/) | [IGDB](https://www.igdb.com/games/chit-chat-party) |
| Derby Stallion 2 | Switch 2 | [Tarjeta llave](https://www.gameaddict.co.jp/derbystallion2/faq.php) | [IGDB](https://www.igdb.com/games/derby-stallion-2) |
| Puyo Puyo Tetris 2S | Switch 2 | [Tarjeta llave](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-2-games/Puyo-Puyo-Tetris-2S-2807727.html) | [IGDB](https://www.igdb.com/games/puyo-puyo-tetris-2s) |
| Wild Hearts S | Switch 2 | [Tarjeta llave](https://www.koeitecmoeurope.com/news/wild-hearts-s-is-now-available-on-nintendo-switch-2/) | [IGDB](https://www.igdb.com/games/wild-hearts-s) |
| Fashion Dreamer | Switch | [Cartucho](https://www.nintendo.com/us/store/products/fashion-dreamer-118795/) | [IGDB](https://www.igdb.com/games/fashion-dreamer) |
| Tokyo Mirage Sessions ♯FE Encore | Switch | [Cartucho](https://www.nintendo.com/us/store/products/tokyo-mirage-sessions-fe-encore-110745/) | [IGDB](https://www.igdb.com/games/tokyo-mirage-sessions-number-fe-encore) |
| Tetris 99 | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-download-software/TETRIS-99-1505396.html) | [IGDB](https://www.igdb.com/games/tetris-99) |
| Mario Golf: Super Rush | Switch | [Cartucho](https://www.nintendo.com/store/products/mario-golf-super-rush-113273/) | [IGDB](https://www.igdb.com/games/mario-golf-super-rush) |
| Fast RMX | Switch | [Cartucho](https://superraregames.com/products/srg-78-fast-rmx-switch) | [IGDB](https://www.igdb.com/games/fast-rmx) |
| Shadowverse: Champion's Battle | Switch | [Cartucho](https://www.xseedgames.com/games/shadowverse-champions-battle/) | [IGDB](https://www.igdb.com/games/shadowverse-champions-battle) |
| Shin Megami Tensei V | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Shin-Megami-Tensei-V-1987419.html) | [IGDB](https://www.igdb.com/games/shin-megami-tensei-v) |
| Gal Metal | Switch | [Cartucho](https://www.xseedgames.com/2018/07/18/xseed-games-reveals-contents-of-the-much-anticipated-physical-editions-for-gungrave-vr-and-gal-metal/) | [IGDB](https://www.igdb.com/games/gal-metal) |
| Café Enchanté | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/Cafe-Enchante-1860356.html) | [IGDB](https://www.igdb.com/games/cafe-enchante) |
| 9 R.I.P. | Switch | [Cartucho](https://www.nintendo.com/en-gb/Games/Nintendo-Switch-games/9-R-I-P-2651251.html) | [IGDB](https://www.igdb.com/games/9-rip) |
| Sports Story | Switch | [Descarga](https://www.nintendo.com/us/store/products/sports-story-switch/) | [IGDB](https://www.igdb.com/games/sports-story) |

## Repetir el cruce

En un entorno de desarrollo con Python 3 y las [credenciales de servidor](../README.md) en el entorno, elige una ruta nueva y privada fuera del repositorio.

```sh
python3 -B tools/compare-catalog.py /ruta/privada/comparacion.json
python3 -B tools/pack-review.py /ruta/privada/comparacion.json
go test ./internal/catalog ./internal/library ./internal/server
node tests/data.mjs
```

La primera orden consulta las plataformas de IGDB por páginas. Usa lanzamientos anteriores a las 00:00 UTC del día del corte, de tipos 0, 8, 9 y 10, sin versión padre ni ports declarados, con estado 0, 5, 8 o ausente. Permite añadir códigos como `sw sw2` para una consulta parcial. La segunda requiere el conjunto completo, comprueba las referencias y genera `review.json.gz` con recuentos y referencias CC0. El informe no incluye credenciales, bibliotecas ni carátulas. Para incorporar juegos al reto hay que revisar fuentes, actualizar ediciones, excepciones, traducciones, objetivos previos y pruebas. Las consultas de los usuarios al catálogo ya empaquetado funcionan sin contactar con IGDB.

Por MCP, usa `console_challenge` para los retos y `exclusive_catalog` para la investigación. El primero admite `offset` y `limit` sobre pendientes de compra. El segundo pagina las candidatas de revisión y devuelve `confirmed=false`. Ambos declaran `completeCatalogue=false`.
