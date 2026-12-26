# Aviso de privacidad: edición para navegador

Versión 2026-12-26. Este aviso cubre la edición para navegador de OpenCert Academy, la versión del sitio que funciona en su navegador y guarda su progreso en su propio dispositivo.

> **En resumen.**
>
> - **No hay cuenta** ni inicio de sesión. Si elige un apodo, se guardará solo en este navegador.
> - Su **progreso se queda en su navegador**, en su dispositivo. Nunca se nos envía y no podemos verlo.
> - **Sin anuncios, sin analítica, sin rastreo, sin cookies, sin scripts de terceros.**
> - El sitio está alojado en **GitHub Pages**. Como cualquier servicio de alojamiento web, GitHub recibe su dirección IP cuando su navegador carga una página (sección 4).
> - Usted puede **guardar, mover y borrar** su progreso en cualquier momento, en la página Mi progreso.

## 1. Quién gestiona el sitio

OpenCert Academy es un proyecto de código abierto. El sitio es un conjunto de archivos simples publicados desde el repositorio del proyecto en GitHub. No hay un servidor propio, ni base de datos, ni sistema de cuentas detrás.

## 2. Lo que se queda en su dispositivo

El sitio guarda algunos elementos en el almacenamiento de su navegador. Se quedan en su dispositivo y nunca se envían a nosotros ni a nadie más.

| Elemento | Qué contiene | Cuánto tiempo |
|---|---|---|
| `oca:progress` | Las lecciones que marcó como hechas, sus exámenes de práctica (preguntas mostradas, sus respuestas, puntuación, fechas), el último curso que estudió y la fecha de su última copia de seguridad en archivo. Planes de estudio, rutas de aprendizaje, historial de repaso, ejercicios prácticos y proyectos completados, favoritos y notas de estudio | Hasta que usted lo borre |
| `oca:labs` | Identificadores de los ejercicios prácticos completados y fechas de finalización | Hasta que usted los borre |
| `oca:sim:<id>` | Su posición en un examen de práctica sin terminar, para que una recarga no pierda nada | Hasta que termine el examen, y como máximo 2 días |
| `oca:nickname`, `oca:rail` | Apodo opcional y disposición del menú lateral | Hasta que usted los borre |
| `oca:theme`, `oca:lang` | La apariencia y el idioma que eligió | Hasta que usted los borre |
| `oca:persist` | Si el navegador aceptó conservar el almacenamiento del sitio | Hasta que usted lo borre |
| `oca:risk` | Que el aviso sobre el almacenamiento ya se mostró en esta pestaña | Hasta que cierre la pestaña |
| `oca-pages`, `oca-assets` | Copias de páginas, archivos de preguntas, fuentes e imágenes, para que el sitio y los cursos que guardó para uso sin conexión se abran sin internet | Hasta que usted las borre o el sitio las sustituya por copias más nuevas |

El sitio pide a su navegador que conserve este almacenamiento de forma permanente ("almacenamiento persistente"). Su navegador decide y aun así puede borrarlo, por ejemplo en una ventana privada o cuando usted borra los datos de navegación.

## 3. El archivo de copia de seguridad

En la página Mi progreso puede guardar su progreso en un archivo (`opencert-progress-<fecha>.json`) y cargarlo de nuevo en otro navegador o en otro dispositivo. Su navegador crea el archivo y lo guarda donde usted elija. Nunca se sube a ningún sitio. Cualquier persona que tenga el archivo puede leer su progreso, así que guárdelo como cualquier otro archivo personal.

El archivo incluye sus favoritos y notas de estudio. Su apodo y las respuestas de un examen sin terminar se quedan en el navegador de origen.

## 4. Alojamiento: GitHub Pages

El sitio se sirve a través de GitHub Pages, un servicio de GitHub, Inc. Cuando su navegador pide una página, GitHub recibe la solicitud, incluida su dirección IP y el texto de agente de usuario de su navegador. GitHub indica que registra la dirección IP de los visitantes de los sitios de GitHub Pages por motivos de seguridad. GitHub trata estos datos según su propia declaración de privacidad (docs.github.com, "GitHub General Privacy Statement"). Nosotros no recibimos esos registros y no usamos ningún servicio de analítica, ni de GitHub ni de nadie.

El service worker que permite usar el sitio sin conexión solo lee archivos de este sitio. El sitio no carga nada de otros dominios: las fuentes, las imágenes y los scripts vienen todos de la misma dirección.

## 5. Enlaces e informes de problemas

Las lecciones enlazan con la documentación de los fabricantes (por ejemplo, páginas de Microsoft, AWS o Cisco). Esos sitios tienen sus propias políticas de privacidad.

Los enlaces "Informar de un problema" abren una nueva incidencia (issue) en el repositorio del proyecto en GitHub, con la pregunta o la lección ya indicada. No se envía nada hasta que usted mismo envía la incidencia, con la sesión iniciada en su propia cuenta de GitHub. Las incidencias son públicas: no incluya datos personales. Allí se aplica la declaración de privacidad de GitHub.

## 6. Datos que no recogemos

No recogemos ni guardamos ningún dato personal sobre usted. Eso significa que no hay cuenta, ni dirección de correo electrónico, ni dirección IP, ni estadísticas de uso, ni cookies, ni huella digital del navegador. No vendemos datos, no mostramos anuncios ni usamos sus datos para entrenar modelos de inteligencia artificial.

## 7. Sus opciones y derechos

Como no tenemos ningún dato personal suyo, no hay nada que podamos enviarle, corregir o borrar. Todo lo que guarda el sitio está en su dispositivo, bajo su control:

- **Verlo y moverlo**: guarde un archivo de copia de seguridad en la página Mi progreso.
- **Borrarlo**: use "Borrar progreso" en la página Mi progreso, o borre los datos del sitio en la configuración de su navegador.
- **Conservarlo**: guarde un archivo de copia de seguridad con regularidad. Si borra los datos del navegador, su progreso se pierde para siempre, salvo que tenga una copia.

Para cualquier dato que GitHub tenga sobre su visita, contacte con GitHub como se indica en su declaración de privacidad. También puede dirigirse en cualquier momento a su autoridad de protección de datos.

## 8. Menores

Los cursos preparan para certificaciones profesionales de TI. El sitio no recoge datos de nadie, de ninguna edad.

## 9. Cambios en este aviso

Si la edición para navegador empieza a tratar datos de otra forma, actualizaremos antes este aviso. La versión que aparece arriba indica qué aviso está en vigor.

## 10. Preguntas

Haga sus preguntas sobre este aviso en el repositorio del proyecto en GitHub (el enlace "Informar de un problema" al pie de cada página). Las incidencias son públicas, así que no incluya datos personales.
