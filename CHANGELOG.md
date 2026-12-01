# Changelog

## [1.6.2] - 2026-12-01

Fechas en el formato que elijas y transcripción corregible a mano.

### Agregado

- **Formato de fecha** en Ajustes: dd/mm/aaaa (por omisión), mm/dd/aaaa o aaaa-mm-dd. Se aplica a los campos de la ficha y a todas las fechas que muestra la app. Los campos de fecha ahora son de texto con validación: una fecha imposible (31 de junio) no deja guardar y lo avisa. El botón del calendario sigue abriendo el selector de siempre.
- **Editar transcripción** en la ficha: elige la página transcrita y corrige el texto que leyó la IA, por ejemplo una fecha mal leída. Al guardar se reconstruye el texto buscable y se vuelven a comprobar las fechas y los duplicados, sin volver a llamar a la IA. Así el aviso «Fecha por confirmar» desaparece cuando la transcripción queda de acuerdo con el campo.

## [1.6.1] - 2026-12-01

Seleccionar todos los convenios de la lista, no solo los 40 de la página.

### Agregado

- **«Seleccionar los N del filtro»** en la barra de selección: marca todos los convenios que cumplen el filtro actual (o todos los de la lista, sin archivados, si no hay filtro), igual que «Descargar todo (N)». Con esa selección funcionan descargar, CSV, exportar paquete, analizar con IA, archivar y eliminar; las dos últimas siguen pidiendo confirmación con el número exacto.
- **La selección se conserva al cambiar de página.** Cambiar de filtro o de búsqueda la limpia, como antes.

## [1.6.0] - 2026-11-27

Importar más convenios de una vez y dejar el procesamiento con IA en pausa para otro momento.

### Agregado

- **Hasta 200 PDF por importación** (antes 60).
- **Pausar y continuar**: el aviso de procesamiento tiene «Pausar». La pausa actúa en la siguiente página: lo que ya se envió queda guardado, nada se marca como error y el convenio vuelve al frente de la cola. «Continuar» retoma donde se quedó, con las páginas ya transcritas.
- **La cola se guarda**: si cierras la aplicación a media carga, los pendientes siguen ahí. Al abrir, el aviso dice cuántos convenios esperan y ofrece «Continuar» y «Quitar». Nada se procesa solo, para que la IA no gaste sin que lo pidas.

### Cambiado

- **Los reintentos al abrir** ya no arrancan solos: los convenios que quedaron con error o con la transcripción incompleta se suman a la cola cuando pulsas «Continuar».

### Corregido

- La limpieza al abrir ya no borra de la cola un reanálisis pedido a mano, una transcripción a medias ni un convenio con error.
- Al analizar un duplicado solo se copian los datos si el original de verdad los tenía; si solo había transcripción, el duplicado entra a la cola para extraer sus datos.

## [1.5.0] - 2026-11-26

Fechas de los convenios escaneados: se leen con más detalle y, cuando no cuadran con el documento, la app lo dice.

### Agregado

- **Fechas por confirmar**: la app compara la fecha de firma y la de vigencia que capturó la IA con lo que dice el propio texto del convenio. Para la firma usa el cierre («…lo firman… a los quince días del mes de…») y para la vigencia la cláusula («…hasta el 31 de diciembre de 2027»). Lo hace en la PC, sin gastar consultas de IA, y también revisa los convenios que ya estaban registrados. Marca la fecha como «por confirmar» cuando:
  - no coincide con el documento;
  - la transcripción la marcó como difícil de leer;
  - la fecha en letra y la de número no coinciden («veinticinco (26)»);
  - el cierre tiene rastros de una fecha que no se pudo leer completa;
  - la vigencia termina antes de la firma.
- **En la ficha**: bajo las fechas aparece un aviso amarillo que explica qué dice el documento. Tiene tres botones:
  - «Usar 25/11/2025», cuando la fecha del documento se pudo leer;
  - «La fecha capturada es correcta», para quitar el aviso; si la fecha cambia después, se vuelve a comprobar;
  - «Ver en el documento».
- **En la lista**: la insignia «Fecha por confirmar» y el botón **Fechas por confirmar (N)** para ver solo esos convenios.

### Cambiado

- **Más detalle al transcribir**: las páginas escaneadas se envían a la IA con cerca del triple de píxeles que antes (unos 1545×2000 en una hoja carta, antes unos 888×1149) y con mejor calidad de imagen. Las fechas pequeñas, tenues o bajo un sello se leen mejor, a cambio de un costo de IA algo mayor por página. La segunda revisión de las páginas dudosas también usa más detalle. Aplica a las transcripciones nuevas; para releer un convenio ya transcrito hay que volver a transcribirlo.
- **Renovaciones**: si la fecha de firma de un convenio está por confirmar, la app ya no lo vincula sola como renovación de otro, porque con una fecha mal leída podría mandar la copia correcta al historial.

## [1.4.1] - 2026-11-26

La fecha, señalada con precisión en «Ver en el documento».

### Agregado

- **Fecha resaltada**: dentro del recuadro, la fecha va marcada en amarillo, como con un resaltador. El recuadro queda más tenue y sirve de contexto. La vista se centra en la marca.
- **Fecha de firma**: se marcan las fechas del cierre, incluidas las escritas con letra y con el número entre paréntesis («a los veinticinco (25) días del mes de noviembre del año dos mil veinticinco (2025)») y las que llevan diagonales («25/11/2025»).
- **Fecha de vigencia y Cláusula de vigencia**: se marcan las fechas y los plazos de la cláusula («tres (3) años», «36 meses», «por tiempo indefinido»). Los avisos de terminación («con 30 días naturales de anticipación») no se marcan.
- **Páginas escaneadas**: en el fragmento transcrito, la fecha va resaltada.
- Como siempre, se marca lo que dice el documento, no lo que capturó la IA. Si una fecha no se puede ubicar con precisión, queda solo el recuadro.

## [1.4.0] - 2026-11-25

Revisión puntual de la vigencia: comparar lo que capturó la IA con el documento sin salir de la ficha.

### Agregado

- **«Ver en el documento»**: un ícono junto a Fecha de firma, Fecha de vigencia y Cláusula de vigencia. Al hacer clic, la columna del PDF muestra la página donde está la fuente del dato con un recuadro encima, y los campos siguen a la vista para corregirlos.
- **Fecha de firma**: se busca el cierre del convenio («…lo firman… a los quince días del mes de…»), empezando por la última página, con la etiqueta «posible cierre». No se busca la fecha capturada: así se ve si la IA tomó otra fecha, como la de un nombramiento. Si hay varios candidatos se recorren con «anterior / siguiente».
- **Fecha de vigencia y Cláusula de vigencia**: se busca la cláusula tal como está escrita en la ficha. Como la IA guarda la cláusula recortada, lo normal es que se marque una parte («parte de la cláusula»).
- **Páginas escaneadas**: se indica la página según la transcripción, sin recuadro y con el aviso «compare con la imagen», porque esa transcripción la escribió la propia IA.
- **Sin recuadro cuando hay duda**: si el texto salta entre columnas (como en los bloques de firmas) o no aparece, la página se muestra sin recuadro y con un aviso. Funciona con todos los convenios ya analizados, sin volver a analizarlos.
- **Pruebas de la interfaz**: la búsqueda tiene pruebas automáticas que corren antes de cada compilación.

## [1.3.1] - 2026-11-25

Parche de correcciones encontradas en una revisión completa de la aplicación, con un repaso visual de la lista y la ficha.

### Cambiado

- **Lista más compacta**: cada convenio ocupa casi la mitad de alto que antes, así que caben más en pantalla. Se ven 3 etiquetas y un «+N» con el resto (al pasar el cursor se ven todas), los avisos van en el mismo renglón que las etiquetas y el nombre del archivo pasó a la ficha.
- **Etiquetas más legibles**: fondo claro con el texto en el color de la etiqueta, en lugar de colores sólidos que competían entre sí.
- **Vigencia en una sola columna**: el estado, la fecha y cuánto falta, en vez de dos columnas que repetían lo mismo. Las acciones de cada fila son dos botones: descargar el PDF y analizar con IA. Para abrir la ficha basta con hacer clic en el convenio.
- **Cabecera de la tabla**: el total de convenios (con el filtro aplicado), «Descargar» y el orden quedan juntos arriba de la tabla, y la barra de búsqueda cabe en un solo renglón.
- **Ficha**: el nombre de la dependencia ocupa todo el ancho y las acciones van debajo; «Eliminar» queda separado de las demás.
- **Identidad UAGro**: azul institucional sólido en la barra lateral, oro como acento en la sección activa y títulos con letra serif. Las tarjetas de contadores perdieron los círculos decorativos y muestran el número más grande.

### Corregido

- **Una sola ventana a la vez**: abrir la aplicación cuando ya estaba abierta creaba una segunda instancia sobre la misma base, y esta marcaba como «Análisis interrumpido» los análisis y transcripciones que la primera tenía en curso. Ahora se trae al frente la ventana que ya estaba abierta. Tras actualizar, la versión nueva espera a que la anterior termine de cerrarse (hasta 30 s) en lugar de una pausa fija de 1.5 s.
- **Convenios que se quedaban sin analizar**: si al importar un PDF se marcaban páginas como escaneadas, pero el visor sí encontraba texto en todas, la cola automática no transcribía nada y tampoco extraía los datos. Ahora sigue con la extracción. Un PDF sin texto ahora muestra el error en la ficha en lugar de quedarse sin aviso.
- **Ajustes dañados**: si `settings.json` no se podía leer, se reemplazaba por los valores iniciales y se perdía la clave de IA. Ahora la copia dañada se aparta con otro nombre (`settings.json.danado-…`) y la aplicación avisa al abrir.
- **La aplicación no abría y no decía por qué** (por ejemplo, con una base de una versión más nueva). Ahora muestra un mensaje con el error, y los errores quedan registrados en `convenios.log` en la carpeta de datos.
- **Cambiar la facultad** de una facultad reconocida a un texto que no nombra ninguna (por ejemplo, «Rectoría») conservaba la etiqueta anterior. Ahora la quita y marca el convenio como «Convenio Abierto». Lo mismo cuando un nuevo análisis con IA cambia la facultad.
- **Archivos reemplazados sin preguntar**: si al guardar se escribía un nombre sin extensión (por ejemplo, «respaldo»), se agregaba «.zip» y se sobrescribía «respaldo.zip» aunque ya existiera. Ahora se avisa y no se reemplaza. Aplica al respaldo, a los paquetes, al CSV y a la transcripción.
- **Dudas de lectura perdidas**: revisar las dudas con la IA apagada daba error y además las descartaba. Ahora se conservan.
- **Cambios de etiquetas simultáneos**: crear, editar o borrar etiquetas, descartar sugerencias, importar paquetes y las reparaciones del arranque ahora esperan su turno como el resto de cambios de etiquetas, para que ninguno se pierda.
- El contador «No son convenios» contaba también versiones anteriores y no coincidía con la lista.
- **Buscar actualizaciones**: si GitHub no tenía ningún release (por ejemplo, mientras se publica uno), la aplicación mostraba «Al día». Ahora indica «No se pudo revisar» y vuelve a intentarlo más tarde. Las publicaciones ya no se cancelan entre sí, así que el release no puede quedar borrado a medias.

## [1.3.0] - 2026-11-17

### Agregado

- **Sección «Archivados»** en el menú lateral. Desde la lista de convenios (seleccionándolos y pulsando «Archivar») o desde la ficha de cada uno se pueden archivar convenios a mano. Los archivados salen de la lista principal, de su buscador, de sus contadores (vigentes, por vencer, vencidos) y de los reintentos automáticos de IA, pero no se borra nada. La sección tiene su propio buscador, orden (por fecha de archivado, relevancia, dependencia o vigencia), selección múltiple y descarga en CSV o PDF, y cada convenio se puede devolver a la lista con un clic. El archivado se conserva al exportar e importar paquetes y aparece como columna «Archivado» en el CSV.
- **Descargar los convenios filtrados**: la barra de la lista tiene el botón «Descargar filtrados (N)» (o «Descargar todo» sin filtros), con dos opciones: la hoja CSV o los archivos PDF en una carpeta. Incluye todos los convenios que cumplen el filtro actual, no solo los de la página visible: por ejemplo, con el filtro «Vencidos» se descargan solo los vencidos. Funciona igual con «Vigentes», «Por vencer», «Sin fecha», las etiquetas, la búsqueda y la combinación de varios filtros. Reemplaza al enlace «Exportar resultados (CSV)» del pie de la lista, que solo descargaba el CSV.
- **Botón «Analizar con IA» en cada convenio de la lista**, y también en la barra de selección para analizar varios a la vez. Hace todo el análisis: transcribe las páginas escaneadas que falten, extrae los datos y revisa con la imagen las lecturas dudosas, con los mismos reintentos automáticos que la importación. Mientras trabaja, la fila muestra «En cola» o «Analizando…». Si el convenio ya tenía un análisis, se pide confirmación porque los datos capturados se reemplazan con lo que lea la IA.

### Cambiado

- Volver a analizar un convenio con IA ya no borra las etiquetas puestas a mano: los temas se suman a los que tenía, y el ámbito, la facultad y la ubicación solo cambian si la IA trae unos nuevos.

### Corregido

- La lista podía quedarse con los resultados de un filtro anterior si el filtro cambiaba mientras se cargaba la página.

## [1.2.4] - 2026-11-17

Parche de correcciones.

### Corregido

- **Una sola etiqueta por municipio**: la IA a veces escribía el nombre corto del municipio y se creaban dos etiquetas de la misma ciudad, como «Acapulco» y «Acapulco de Juárez». Ahora las ciudades se guardan siempre con su nombre oficial y, al abrir la aplicación, los convenios que tenían la etiqueta corta pasan a la oficial y la corta se elimina. Se unifican Acapulco → Acapulco de Juárez, Chilpancingo → Chilpancingo de los Bravo, Iguala → Iguala de la Independencia, Taxco → Taxco de Alarcón, Zihuatanejo → Zihuatanejo de Azueta, Tlapa → Tlapa de Comonfort, Tixtla → Tixtla de Guerrero y Ayutla → Ayutla de los Libres (este último solo si consta que es de Guerrero, porque también hay un Ayutla en Jalisco). También aplica a variantes como «Acapulco, Gro.» y a las ciudades que se crean a mano o llegan en un paquete importado.
- **Reintento automático de «IA con error» y «Transcripción incompleta»**:
  - Una página escaneada que falla por un error pasajero (servicio saturado, tiempo agotado, red, respuesta cortada) se reintenta hasta 2 veces, a los 5 y 15 segundos.
  - Si un archivo completo falla en la cola automática, se reintenta hasta 2 veces más, a los 30 y 90 segundos.
  - Al abrir la aplicación se vuelven a procesar los convenios que quedaron con error. Cada convenio se reintenta como máximo en 3 aperturas seguidas, para no gastar sin fin en uno que siempre falla; la cuenta se reinicia cuando el análisis sale bien.
  - Los errores que no se arreglan reintentando (clave de IA inválida, PDF sin texto, IA desactivada) no se repiten.
- Una transcripción incompleta se retoma desde donde se quedó: solo se envían las páginas que faltan, en vez de volver a pagar las que ya estaban transcritas. «Volver a transcribir» una completa sigue empezando de cero.
- Si la extracción fallaba después de una transcripción completa, la transcripción quedaba marcada como incompleta. Ahora solo se reintenta la extracción.
- La cola automática ya no vuelve a transcribir un documento que ya tenía la transcripción completa.
- Un análisis interrumpido al cerrar la aplicación se quedaba «en análisis» para siempre; ahora queda como error y se reintenta al abrirla.

## [1.2.3] - 2026-10-24

### Corregido

- **Orden de la búsqueda**: buscar el nombre de un convenio lo muestra primero. Antes, al buscar «GRUPO PAR DE 3», salían antes otros convenios porque «par» y «3» también son el inicio de «para», «partes» o «39070», que aparecen en casi todos, y el orden quedaba casi al azar. Ahora van primero los convenios cuyo nombre contiene lo buscado tal cual, luego los que tienen la frase exacta en cualquier campo, incluido el texto transcrito («presente convenio podrá» ya no queda detrás de «podrán»), luego los que tienen todas las palabras completas y, al final, el resto, con más peso para el nombre que para el texto.

## [1.2.2] - 2026-10-24

### Cambiado

- **Ubicación de la contraparte más confiable**:
  - La IA anota los nombres comerciales que aparecen en logotipos y encabezados (por ejemplo «PREGO» y «Salads & Wings» de «GRUPO PAR DE 3 S DE RL DE CV»). Si la razón social no aparece en internet, se busca por esas marcas con el lugar de firma.
  - Un resultado web solo cuenta si es claramente la misma entidad: coincide la razón social o una marca y, si el nombre es común («Jardín de Eventos Lua»), también otro dato del documento (domicilio, representante o una ubicación compatible con el lugar de firma). Los directorios genéricos y los negocios homónimos de otro estado ya no se aceptan.
  - Si la ubicación sale de internet y no del documento, la ficha lo avisa: «Ubicación de la contraparte tomada de internet (no consta en el documento): …; revísela».
  - El estado y la ciudad solo salen de lo que dice el documento (domicilio de la contraparte o un nombre que incluye el lugar, como «Ayuntamiento de Taxco») o de internet. El lugar de firma y los domicilios de la UAGro ya no bastan, porque la contraparte puede ser de otra ciudad.
  - Si un convenio nacional queda sin ubicación, la ficha explica por qué: no consta y no se confirmó en internet, o no se pudo consultar internet (por ejemplo, si el buscador pidió verificación anti-robots) y conviene volver a extraer los datos más tarde.

## [1.2.1] - 2026-10-24

### Agregado

- **Revisión de dudas con la imagen**: cuando la IA encuentra un dato leído de dos formas en un escaneado (por ejemplo, un firmante con un nombre en el proemio y otro en la firma, o dos fechas de firma), la app vuelve a renderizar esas páginas con más resolución (hasta 3), le pregunta al modelo de visión solo por esos fragmentos, corrige la transcripción si la imagen lo confirma y vuelve a extraer los datos. La ficha deja nota de lo que se verificó. Solo ocurre en documentos con dudas (unos 30 a 50 s más).
- La transcripción marca el texto tachado (`[Tachado: …]`) y las anotaciones a mano (`[Manuscrito: …]`), y lee con más cuidado los nombres impresos bajo firmas y sellos.
- La búsqueda web de ubicación usa el lugar de firma como pista cuando el documento no trae el domicilio de la contraparte.

### Cambiado

- Instrucciones de extracción más precisas para escaneados:
  - Los firmantes se comparan entre el bloque de firmas y el proemio o las declaraciones. Si la misma parte aparece con dos nombres en el mismo cargo, se trata como error de lectura y se usa la forma del proemio, aunque cambien muchas letras.
  - La fecha de firma nunca puede ser posterior al registro del documento; si lo es, la ficha lo advierte.
  - Lo tachado no cuenta.
  - Si el cierre y la anotación de firmas («las firmas que anteceden corresponden…») no coinciden, se usa la de la anotación y se deja nota.
- Las notas de la IA son de una sola frase con lo que hay que revisar en el documento. Ya no mencionan datos secundarios faltantes (domicilio, siglas, testigos) ni errores de lectura ya corregidos.

## [1.2.0] - 2026-10-24

### Agregado

- **Nombres de archivo útiles**: aunque el PDF llegue como «Escaner123515.pdf», se descarga como `AAAA-MM-DD Tipo - Contraparte - Facultad.pdf` (por ejemplo `2024-03-15 Convenio Específico - IMSS - Facultad de Medicina Acapulco.pdf`). La IA identifica el tipo de documento y las siglas de la contraparte; ambos se pueden corregir en la ficha y el nombre se actualiza solo. El nombre original se conserva.
- **Aviso de duplicados al importar**: antes de subir, la app marca los PDF que ya están registrados o que se eligieron dos veces y no los importa, salvo que se indique «Importar de todos modos».
- **Marca de posible duplicado** en la lista y en la ficha mientras exista el otro documento; desaparece sola al borrar el duplicado o al marcar el par como distinto. Detecta el mismo archivo, el mismo contenido (otro escaneo, tolerando errores de lectura) y los mismos datos (contraparte, fecha, tipo y facultad).
- **Herramienta «Duplicados»** en el menú: muestra cada par lado a lado con sus datos para abrir, descargar o eliminar uno, marcarlos como distintos o unirlos como versiones.
- **Historial de versiones**: cuando un convenio renueva a otro, el anterior pasa a su historial y la lista muestra solo la versión más reciente (con la marca «N versiones»). La IA detecta si el documento declara que renueva un convenio anterior y lo une sola; las demás coincidencias (misma contraparte, tipo y facultad con otra fecha) se proponen como «posible renovación». La ficha permite agregar o quitar versiones a mano, y si se borra la vigente, la anterior vuelve a mostrarse.
- Descarga de varios PDF a la vez a una carpeta, cada uno con su nombre útil, sin sobrescribir archivos existentes.
- **Actualizaciones desde GitHub**: la app revisa al iniciar (y cada 6 horas) si hay un release nuevo compilado desde `main`, muestra un aviso con las novedades y permite actualizar con un clic. Antes de reemplazar el ejecutable guarda una copia de la base en `respaldos\antes-de-actualizar-….db`, verifica el SHA-256 de la descarga y reinicia la aplicación. Se puede desactivar en Ajustes.
- Flujo de GitHub Actions (`.github/workflows/release.yml`) que prueba, compila y publica el release `v<VERSION>` en cada push a `main`.
- **Exportar e importar convenios**: paquete `.zip` con datos, etiquetas, transcripción y PDF (todos, o solo los seleccionados). La importación también acepta un respaldo ZIP o un `convenios.db` de otra instalación; no borra nada y omite los PDF que ya existen.
- Exportación a CSV (compatible con Excel) de la selección, de los resultados filtrados o de toda la base.
- Etiqueta de facultad **«Convenio Abierto»** para los convenios que no indican con qué facultad o unidad académica de la UAGro se firmaron. Se asigna sola y se retira cuando se captura una facultad.
- La IA detecta nombres con posibles errores de lectura en la transcripción (por ejemplo «García» y «Garay» para la misma persona) y los unifica con la forma correcta; la ficha deja nota del cambio.
- Nivel de análisis de la IA en Ajustes: **Rápido** (predeterminado), **Detallado** y **Máximo**.
- **Marca «¿No es convenio?»**: la IA indica si el archivo es otro tipo de documento (acta, oficio, constancia…). En la lista lleva un borde violeta y hay un filtro «No son convenios»; en la ficha se puede confirmar que sí es convenio o eliminarlo, y también marcarlo a mano.
- **Comparar PDFs en Duplicados**: el botón «Comparar PDFs» abre los dos documentos del par lado a lado en la misma pantalla.
- **Ciudad ligada a su estado**: cada ciudad guarda su estado. No se puede guardar una ciudad con el estado de otra (por ejemplo, Acapulco de Juárez con Veracruz) ni un estado de México con «Internacional». Al elegir una ciudad se marcan su estado y «Nacional»; las ciudades de otro estado aparecen atenuadas. El catálogo de etiquetas muestra y permite editar el estado de cada ciudad.
- **Etiquetas obligatorias**: todo convenio analizado lleva ámbito («Nacional» si tiene un estado de México) y la etiqueta de su facultad o «Convenio Abierto». Al abrir la app se corrigen una sola vez los convenios ya analizados.
- La búsqueda web de ubicación también se usa cuando la ciudad sería nueva o el domicilio se leyó con dudas, con el nombre de la contraparte y el domicilio del documento (por ejemplo, «Huachinango, Pue.» → Huauchinango, Puebla).
- Arrastrar y soltar PDF, paquetes o respaldos sobre la ventana para importarlos.
- Fragmento del texto donde aparece la búsqueda, con la coincidencia resaltada.
- Las tarjetas de resumen filtran la lista (vigentes, por vencer, vencidos) y hay filtro «Por vencer».
- Buscadores dentro del filtro de etiquetas y del catálogo de etiquetas.
- Aviso de cambios sin guardar en la ficha, atajo Ctrl+S y confirmación al salir.

### Cambiado

- Búsqueda más útil: incluye firmantes, cargos, facultad, vigencia y nombres de etiquetas; ordena por relevancia al escribir; acepta frases entre comillas y, si ninguna ficha tiene todas las palabras, muestra coincidencias aproximadas.
- Instrucciones de la IA más cortas y precisas (menos tokens): texto compactado, catálogo reducido, esfuerzo bajo para visión y búsqueda de ubicación.
- La transcripción marca con `[?]` las letras dudosas y lee los nombres letra por letra.
- Si se importa un PDF repetido, se copian los datos y la transcripción del original en vez de volver a pagar el análisis.
- Ficha reorganizada en secciones (Contraparte, UAGro, Vigencia, Notas). El visor de PDF ocupa la altura de los datos y ya no se encima con otras secciones al desplazarse.
- La lista muestra firmantes y el tiempo restante de vigencia en palabras: «Vence en 1 año y 7 meses», «Venció hace 2 años y 8 meses», «Vence mañana».
- **Procesamiento más rápido**: la cola automática procesa 3 archivos a la vez y hasta 10 páginas escaneadas en paralelo entre todos (antes, un archivo y 4 páginas). El costo por documento no cambia.
- El nivel predeterminado pasa a «Rápido» (`reasoning_effort` bajo): en las pruebas la extracción tardó unas 2.7 veces menos y gastó menos tokens con los mismos datos principales. «Detallado» y «Máximo» equivalen a `high` y `max` en DeepSeek.
- Reintentos automáticos (3 s y 10 s) cuando el servicio de IA responde 429, un error 5xx o falla la red.
- Catálogo de facultades y sedes ampliado con los nombres oficiales: «Unidad Académica de Turismo» se etiqueta como «Facultad de Turismo Acapulco» y «EMVZ No. 3» como «Escuela Superior de Medicina Veterinaria y Zootecnia 03» (Tecpan de Galeana). Las etiquetas mal formadas de versiones anteriores se corrigen al abrir la app.
- La búsqueda web espacia las consultas y se pausa 15 minutos si DuckDuckGo pide verificación anti-robots.
- Avisos con botón para cerrarlos; los errores permanecen más tiempo.
- Ajustes muestra versión, compilación y ubicación del ejecutable.

### Técnico

- Esquema v6: columnas `dependencia_corta`, `tipo_documento`, `busqueda`, `huella` (SimHash del texto) y `reemplazado_por` (historial), tablas `convenio_duplicados` y `duplicados_descartados`, e índice FTS5 propio (`search.sql`) que se reconstruye solo si hace falta. Las bases anteriores se migran al abrirlas.
- Columnas `convenios.no_es_convenio` (0 normal, 1 marcado, 2 confirmado por el usuario; la IA no cambia un 2) y `etiquetas.estado` (estado de cada ciudad), y tabla `meta` para reparaciones que se ejecutan una sola vez.

## [1.1.6] - 2026-10-23

### Cambiado

- Al importar uno o varios PDF, la app permanece en la pantalla principal de convenios; ya no abre automáticamente la ficha ni la pantalla de transcripción.
- Las etiquetas sugeridas por la IA se aplican automáticamente, sin aprobación del usuario.
- La pantalla principal muestra un aviso de procesamiento y el estado por convenio (en cola, transcribiendo, analizando).
- La lista se actualiza automáticamente mientras hay transcripciones o análisis en curso.
- La ficha sigue disponible al pulsar un convenio o el botón Abrir.

### Corregido

- Se aplican automáticamente sugerencias pendientes de versiones anteriores.

## [1.1.5] - 2026-10-23

### Corregido

- La etiqueta de facultad ya no usa la ciudad de la dependencia. Ahora usa la ciudad/sede de la facultad de la UAGro.
- La extracción devuelve `facultad_ciudad` por separado y la ficha permite corregirla.
- Se agregó un catálogo de facultades y sedes de la UAGro para validar y normalizar nombres.
- Se reparan automáticamente etiquetas antiguas como “Facultad de Turismo Tijuana” a “Facultad de Turismo Acapulco”.
- Migración de base al esquema 5 con `facultad_ciudad`.

## [1.1.4] - 2026-10-23

### Cambiado

- Solo se permite **una etiqueta de ciudad** por convenio. La IA sugiere como máximo una y debe ser la ciudad de la dependencia, no la de la UAGro.
- Las etiquetas de facultad ahora son un **tipo propio** (`facultad`), separado de Tema / Rubro.
- El nombre de la etiqueta de facultad sigue el formato `Facultad de <nombre> <ciudad>`, conservando el número (01, 02, etc.) cuando forma parte del nombre.
- La etiqueta de facultad se actualiza al aceptar sugerencias, cambiar la ciudad de la facultad o editar la facultad.

### Corregido

- Migración de base a esquema 4 para admitir el tipo `facultad`.
- Limpieza de ciudades duplicadas en convenios existentes.

## [1.1.3] - 2026-10-23

### Agregado

- Campos de firmante y cargo de la dependencia y de la UAGro.
- Campo de facultad/unidad académica y etiqueta automática de facultad.
- Búsqueda web opcional (DuckDuckGo) para confirmar ubicación cuando faltan estado o ciudad.
- Etiquetas de ciudad en la clasificación de convenios.

### Corregido

- La extracción automática ahora se ejecuta también al terminar una transcripción manual.
- Los campos de firmantes y facultad se guardan con la extracción IA.
- Límite de ciudades ampliado de 3 a 5 en las sugerencias de IA.

## [1.1.2] - 2026-10-23

### Cambiado

- Extracción de datos con `reasoning_effort=high` y hasta 32,000 tokens para mejorar la calidad.
- Estado "Analizando" visible en el listado mientras corre la extracción automática.
- Aviso explícito de "transcripción completa, extrayendo datos" en el procesamiento automático.
- Límite de espera del cliente ampliado a 300 segundos para páginas complejas.

## [1.1.1] - 2026-10-23

### Agregado

- Extracción y transcripción automáticas al confirmar la importación si la IA está activa.
- Procesamiento paralelo de hasta 4 páginas escaneadas.
- Indicador de actividad de IA en la barra superior.

### Corregido

- Reintentos de tokens para evitar transcripciones cortadas por longitud.
- Recuperación de transcripciones interrumpidas.
- Imagen de página reducida a 1600 px y JPEG de menor peso para acelerar el envío.
