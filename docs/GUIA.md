# OneLeft · Guía para coleccionistas

[Entrar en OneLeft](https://oneleft.kaicorplabs.com/?lang=es) · [Revisar una tanda de Dots](https://oneleft.kaicorplabs.com/?lang=es&page=dots) · [Datos y retos](DATOS.md) · [API y MCP](API.md)

## Si ya usabas OneLeft

Tu biblioteca sigue vinculada a KaiCorp Account. Recarga las pestañas que tuvieras abiertas. Para conservar una copia privada, abre **Inventario → Archivos → Copia completa y restauración**. Guarda el archivo TAR en un lugar protegido. Incluye tus notas, imágenes y precios en claro.

En **Inventario → Altas anteriores** puedes revisar las copias físicas registradas antes de que OneLeft separase el día de alta del de compra. Una fecha antigua o un estado de conservación podrían ser correctos. Selecciona únicamente las filas que quieras corregir. Marca los campos que deseas cambiar, revisa los valores anteriores y nuevos y confirma. Deja el campo de compra en blanco si desconoces la fecha. Un precio de 0 € indica que sabes que la copia no te costó dinero.

## Añadir una estantería con Dots

1. Abre **Dots** y comprueba que la conexión admite propuestas. Puedes copiar las instrucciones para Dots desde la web. Las opciones de acceso están en **Conexiones y API**.
2. Manda las fotos en el chat. Si cuesta distinguir ediciones, incluye una segunda toma con el lomo o la plataforma. Evita fotografiar códigos de descarga y datos privados.
3. Pide una tanda con la posición de cada caja. Dots interpreta la imagen. OneLeft recibe los datos propuestos. Los precios, las fechas y el estado de conservación se dejan sin confirmar si faltan.
4. Revisa la selección, desmarca las excepciones y confirma el resumen. Resuelve aparte las dudas y las posibles segundas unidades. Con 30 propuestas pendientes, termina la revisión antes de continuar con otra foto.
5. Si pierdes la conexión, vuelve a abrir la bandeja y consulta el resultado antes de reenviar. Cada autorización dura 15 minutos. Para una foto con tanda o posición se conserva un borrador durante 24 horas. Retomarlo requiere revisar los datos de nuevo.

> Revisa estas dos fotos como una sola estantería. Identifica cada juego por foto y posición. Comprueba si ya tengo esa edición en OneLeft. Separa las dudas y las posibles segundas unidades. Prepara las propuestas sin inventar datos de compra. Cuando las apruebe, dime qué queda por revisar.

## Organizar, corregir y deshacer

- Usa **Biblioteca** para elegir un juego, consultar su progreso o encontrar un título por alias y año. Puedes fijar el reto de tu consola preferida.
- Usa **Inventario** para gestionar copias. Un juego de Steam y dos ediciones físicas pueden compartir una ficha. Cada unidad tiene su propio formato y datos. Una licencia de suscripción se identifica en la copia digital.
- En **Editar varias**, selecciona hasta 100 copias. Si al cambiar la plataforma aparecen coincidencias, revisa las unidades por separado. Para unir fichas, compara las copias, el progreso y la información que podría entrar en conflicto antes de guardar. Para separar una copia, ábrela y cámbiala de ficha.
- El historial conserva hasta 20 operaciones reversibles durante siete días. Abre la vista previa antes de deshacer. Las correcciones individuales que conservan la foto pueden revertirse. Las filas modificadas después se protegen y una unión o separación incompatible se bloquea. Las eliminaciones y publicaciones se gestionan por separado.
- Para añadir carátulas privadas usa una imagen propia en la ficha o selecciona varios archivos desde Inventario. Se aceptan JPEG, PNG y WebP. Prueba nombres como `Mario Kart World.jpg`, el nombre completo con consola, edición y región o el identificador de Steam. La carga por lote omite coincidencias ambiguas y portadas ya elegidas.

## Steam y retos

Elige los manifiestos `appmanifest_*.acf` o un JSON de juegos en propiedad. Revisa las coincidencias antes de aceptar. La consulta por SteamID64 solo aparece en instalaciones con la integración configurada. Una importación posterior mantiene las copias ausentes del archivo. Revisa a mano las coincidencias ambiguas.

Los retos usan una [selección revisada de exclusivos](DATOS.md#retos-de-exclusivos). En Switch 2, Mario Kart World suma un título aunque tengas dos ejemplares. La edición para Switch 2 de Leyendas Pokémon Z-A se guarda en esa consola y queda fuera de su reto de exclusivos. Entra en los pendientes para añadir un título a la lista de deseos. Los hitos anteriores se conservan al ampliar la selección.

## Compartir y recuperar

Tu biblioteca es privada. Elige qué publicar y para quién. Puedes limitar una instantánea a una cuenta invitada, compartirla con quien tenga el enlace o mostrarla en el directorio. Los cambios privados posteriores requieren una nueva publicación. Usa **Actualizar lo que ven** para comparar las dos versiones y conservar la URL y la audiencia. Revocar detiene futuras consultas a OneLeft. Los destinatarios pueden haber guardado su propia copia.

El CSV respeta los filtros del inventario. La copia TAR incluye la biblioteca completa, con listas, valoraciones, notas, progreso e imágenes guardadas. Quedan fuera sesiones, tokens, propuestas, historial para deshacer y permisos de publicación. Los archivos de imágenes son las versiones procesadas que guarda OneLeft.

- En una biblioteca recién creada puedes restaurar la colección completa.
- En una biblioteca con datos, la vista previa añade títulos que faltan y conserva la información actual. Puedes marcar otras ediciones identificadas del mismo juego y actualizar el resumen antes de importar. Las coincidencias ambiguas quedan fuera.
- Una vista previa caduca en una hora. Si se interrumpe la carga de imágenes, reintenta desde la ventana abierta. Si se cerró o cambió la biblioteca, vuelve a elegir el archivo y comprueba el nuevo resumen. La importación se confirma cuando se han recibido todas las imágenes necesarias.
