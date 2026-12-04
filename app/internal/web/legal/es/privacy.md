# Aviso de privacidad

Versión {{VERSION}}. Este aviso se aplica desde {{VERSION}}.

> **En resumen.** Este resumen ayuda a leer el aviso. No lo sustituye.
>
> - Recogemos **solo lo necesario** para que su cuenta funcione: su correo electrónico, una forma protegida de su contraseña, sus ajustes y su progreso de estudio. Un nombre visible es opcional.
> - **No** pedimos género, fecha de nacimiento, dirección, teléfono, documentos de identidad ni datos de pago.
> - **Sin anuncios, sin rastreo, sin cookies de analítica, sin scripts de terceros.** No vendemos sus datos, no los compartimos para publicidad y no los usamos para entrenar modelos de IA.
> - Puede **descargar** todos sus datos y **eliminar** su cuenta usted mismo, en cualquier momento, desde la página de su cuenta.
> - Cuando acepta los Términos de uso y este aviso, guardamos un **registro de consentimiento a prueba de manipulación**. Después de que elimine su cuenta se conserva **sin su correo** durante un máximo de 5 años, solo para demostrar lo acordado si hay una reclamación legal (sección 3).
> - **Las donaciones son opcionales.** Se pagan en Ko-fi, no en este sitio, y nunca vemos los datos de su tarjeta ni de su cuenta bancaria (sección 3).
> - Este aviso está redactado para cumplir el RGPD de la Unión Europea y del Reino Unido, la LGPD de Brasil y leyes similares de otros países.

## 1. Quién es responsable de sus datos

El operador de OpenCert Academy es el **responsable del tratamiento** de sus datos personales. El nombre legal y la dirección postal del operador figuran en la sección 15.

Para cualquier consulta o solicitud sobre protección de datos, escriba a **privacy@opencertacademy.com**. Esta dirección es también nuestro canal de comunicación con los interesados y con la autoridad brasileña (ANPD) a efectos del artículo 41 de la LGPD.

## 2. Qué cubre este aviso

Este aviso cubre el sitio web de OpenCert Academy, su cuenta, los cursos y simulacros, y los correos que le enviamos. No cubre los sitios de fabricantes a los que enlazamos (por ejemplo páginas de Microsoft, AWS o Cisco). Esos sitios tienen sus propias políticas de privacidad.

Si usted decide donar, el pago se realiza en nuestra página de Ko-fi. Ko-fi y el proveedor de pago que usted elija allí (por ejemplo Stripe o PayPal) gestionan ese pago según sus propias políticas de privacidad.

## 3. Los datos personales que tratamos

| Categoría | Qué exactamente | De dónde proceden |
|---|---|---|
| Datos de la cuenta | Correo electrónico (obligatorio). Contraseña, guardada solo como hash Argon2id: nunca guardamos ni vemos la contraseña en sí. Idioma preferido. Ajuste de apariencia (sistema, claro u oscuro). | Usted, al registrarte o cambiar ajustes |
| Perfil opcional | Nombre visible, si decide añadirlo. Puede dejarlo vacío o quitarlo en cualquier momento. | Usted |
| Registro de consentimiento | Cada aceptación de los Términos de uso y de este aviso: documento, versión, huella SHA-256 del texto exacto mostrado, idioma, fecha y hora (UTC), forma de aceptación (por ejemplo el formulario de registro), texto de identificación del navegador (primeros 200 caracteres) y hashes con clave de su dirección IP y de su correo. Consulte "El registro de consentimiento" más abajo. Su confirmación de que tiene 16 años o más (no guardamos su fecha de nacimiento). | Usted, al registrarse y al aceptar una nueva versión |
| Datos de seguridad | Secreto del inicio de sesión en dos pasos (guardado cifrado), códigos de recuperación (guardados como hash), número de inicios de sesión fallidos y horas de bloqueo, enlaces de un solo uso para confirmar el correo y restablecer la contraseña (guardados como hash). | Generados por la plataforma |
| Datos de sesión | Un identificador de sesión (guardado como hash), cuándo empezó la sesión y cuándo se usó por última vez, y el texto de identificación del navegador (user-agent), para que pueda ver y cerrar sus sesiones en la página de la cuenta. | Su navegador |
| Datos de estudio | Lecciones que marca como completadas. Simulacros que hace: las preguntas mostradas, sus respuestas, su nota y la nota por dominio, horas de inicio y fin. | Su uso de la plataforma |
| Informes de problemas | El texto que escribe al informar de un problema en una lección o pregunta, con el elemento y el idioma. | Usted |
| Correos de servicio | Los correos que le enviamos: confirmación del correo, restablecimiento de contraseña, avisos de seguridad, aviso de inactividad. | Generados por la plataforma |
| Datos técnicos | Su dirección IP. La usamos solo en memoria, como un hash corto, para limitar abusos (por ejemplo, demasiados intentos de inicio de sesión). No se guarda de forma legible en la base de datos ni en nuestros registros; el registro de consentimiento guarda solo un hash con clave de ella (ver más abajo). Los registros del servidor guardan solo el método, la ruta de la página, el código de respuesta y la duración de cada solicitud. | Su dispositivo |
| Mensajes de contacto | Lo que usted envía desde la página Contacto: nombre, dirección de correo electrónico, tema, asunto, mensaje, idioma de la página y fecha. Si ha iniciado sesión al enviarlo, el mensaje también queda vinculado a su cuenta. | Usted |
| Registros de donaciones | Si usted dona a través de Ko-fi: el importe, la fecha y el nombre, el mensaje y la dirección de correo electrónico que Ko-fi transmite a quien recibe la donación. Nunca recibimos los datos de su tarjeta ni de su cuenta bancaria. | Ko-fi, cuando usted dona |

### El registro de consentimiento

Debemos poder demostrar que aceptó los Términos de uso y este aviso, qué versión y cuándo. Para ello mantenemos un registro de consentimiento:

- **Qué guarda.** Una entrada por documento cada vez que lo acepta (al registrarse, o de nuevo cuando cambiamos los documentos), y una entrada por documento cuando elimina su cuenta ("retirado al eliminar"). Cada entrada tiene los campos de la tabla anterior.
- **Ni IP ni correo legibles.** Su dirección IP y su correo se guardan solo como **hashes con clave** (HMAC-SHA256 con una clave secreta que solo está en nuestro servidor). Un hash con clave no se puede convertir de nuevo en la dirección. Solo permite comprobar si una dirección dada coincide, por ejemplo si usted, o un tribunal, pregunta por una cuenta concreta.
- **A prueba de manipulación.** Solo se pueden añadir entradas. La base de datos rechaza cambios y borrados, y cada entrada contiene un hash de la anterior (una cadena de hashes). Cualquier edición, borrado o cambio de orden posterior rompe la cadena, y la comprobamos con regularidad.
- **Después de eliminar su cuenta.** Las entradas se mantienen, pero se borra el vínculo con su cuenta. Quedan solo las versiones de los documentos, las fechas, la forma de aceptación, el texto del navegador y los hashes con clave. Las conservamos **5 años después de eliminar la cuenta** (el plazo habitual de prescripción de reclamaciones) y después las borramos.
- **Por qué.** Para cumplir nuestra obligación legal de poder demostrar el consentimiento y la aceptación (RGPD arts. 5.2 y 7.1; LGPD art. 8, § 2) y para formular, ejercer o defender reclamaciones (RGPD art. 6.1.c y 6.1.f, art. 17.3.b y 17.3.e; LGPD art. 7, II y VI, y art. 16, I).
- **Su acceso.** La página de su cuenta muestra los documentos que aceptó, y la descarga de sus datos incluye el registro completo.

### Comprobación de la contraseña frente a filtraciones conocidas

Cuando elige una contraseña, comprobamos si aparece en filtraciones de datos conocidas con el servicio "Pwned Passwords" de Have I Been Pwned. Enviamos solo los **5 primeros caracteres de un hash SHA-1** de la contraseña. La contraseña en sí y su correo nunca se envían, y el servicio no puede deducir su contraseña a partir de ese prefijo.

## 4. Datos que no recogemos

- **No** pedimos género, fecha de nacimiento, domicilio, teléfono, foto, documento de identidad ni datos de pago.
- **No** tratamos categorías especiales de datos (como salud, religión, origen étnico, opiniones políticas, orientación sexual o datos biométricos). No incluyas este tipo de información en su nombre visible ni en los informes de problemas.
- **No** usamos rastreadores de publicidad, de analítica ni de redes sociales, píxeles, huella digital del navegador (fingerprinting) ni scripts de terceros.
- **No** vendemos ni alquilamos datos personales, ni los compartimos para publicidad comportamental.
- **No** usamos sus datos personales para entrenar modelos de inteligencia artificial.

Si algún día queremos recoger más datos, por ejemplo para certificados de pago, actualizaremos este aviso antes y le explicaremos qué cambia y por qué.

## 5. Para qué usamos sus datos y con qué base jurídica

| Finalidad | Datos usados | Base jurídica en el RGPD | Base jurídica en la LGPD |
|---|---|---|---|
| Crear y gestionar su cuenta, mostrar los cursos, guardar su progreso y sus simulacros | Datos de cuenta, perfil, estudio y sesión | Ejecución de un contrato, art. 6.1.b | Ejecución de contrato, art. 7, V |
| Enviar correos de servicio (confirmación, restablecimiento de contraseña, avisos de seguridad) | Correo electrónico, correos de servicio | Ejecución de un contrato, art. 6.1.b | Ejecución de contrato, art. 7, V |
| Mantener seguras las cuentas y el servicio: protección del inicio de sesión, dos pasos, comprobación de filtraciones, límites contra abusos, registros | Datos de seguridad, de sesión y técnicos | Interés legítimo (un servicio seguro para todos), art. 6.1.f | Interés legítimo, art. 7, IX, y ejecución de contrato |
| Conservar la prueba de qué términos y aviso aceptó, también tras la eliminación | Registro de consentimiento | Obligación legal de demostrar el consentimiento, art. 6.1.c con los arts. 5.2 y 7.1; interés legítimo en formular y defender reclamaciones, art. 6.1.f | Obligación legal, art. 7, II, con el art. 8, § 2; ejercicio regular de derechos en procesos judiciales, administrativos o arbitrales, art. 7, VI; conservación según el art. 16, I |
| Aplicar las reglas de conservación (cuentas no confirmadas o sin uso, aviso de inactividad) | Correo electrónico, fechas de la cuenta y de uso | Obligación legal de limitación del plazo de conservación, art. 6.1.c con art. 5.1.e | Término del tratamiento, arts. 15 y 16 |
| Gestionar informes de problemas y mejorar el contenido | Informes de problemas | Interés legítimo (contenido exacto), art. 6.1.f | Interés legítimo, art. 7, IX |
| Responder a sus solicitudes y cumplir obligaciones legales | Los datos necesarios para la solicitud | Obligación legal, art. 6.1.c | Cumplimiento de obligación legal o regulatoria, art. 7, II |
| Responder a los mensajes enviados desde la página Contacto | Mensajes de contacto | Interés legítimo (responder a quien nos escribe), art. 6.1.f | Interés legítimo, art. 7, IX |
| Llevar registros contables de las donaciones y agradecer a quien dona | Registros de donaciones | Obligación legal de llevar registros contables y fiscales, art. 6.1.c; interés legítimo para agradecerle, art. 6.1.f | Cumplimiento de obligación legal o regulatoria, art. 7, II; interés legítimo, art. 7, IX |

Cuando nos basamos en el interés legítimo, hemos comprobado que no prevalecen sobre él sus derechos. Puede oponerte en cualquier momento (sección 10).

## 6. Cookies y almacenamiento en el navegador

Solo usamos cookies propias, necesarias para que el sitio funcione o para recordar una elección suya. Ninguna le rastrea y ninguna se comparte con nadie. Por eso no mostramos un banner de cookies.

| Cookie | Finalidad | Duración |
|---|---|---|
| `oca_session` (`__Host-oca_session` en producción) | Mantiene su sesión iniciada | 30 días, o hasta que cierres sesión |
| `oca_csrf` (`__Host-oca_csrf` en producción) | Protege los formularios frente a la falsificación de solicitudes entre sitios | Hasta que cierres el navegador |
| `lang` | Recuerda el idioma elegido | 1 año |
| `oca_theme` | Recuerda la apariencia elegida (sistema, claro u oscuro) | 1 año |

Si ha iniciado sesión, el idioma y la apariencia también se guardan en su cuenta, así que le acompañan en otros dispositivos.

El sitio también guarda dos pequeños elementos en el almacenamiento local de su navegador. Permanecen en su dispositivo, nunca se nos envían, y usted puede eliminarlos en cualquier momento con "Borrar los datos de este dispositivo" en la página de su cuenta, o en la configuración de su navegador.

| Elemento | Finalidad | Duración |
|---|---|---|
| `oca:sim:<id>` | Guarda sus respuestas de un examen de práctica sin terminar, para que recargar la página o cerrar la pestaña no borre nada | Hasta que usted envíe el examen, y como máximo 2 días |
| `oca:support` | Recuerda cuándo cerró usted el recordatorio de donación y cuánto tiempo lleva leyendo, para que el recordatorio aparezca pocas veces | Hasta que usted lo borre |

## 7. Quién recibe sus datos

No vendemos ni cedemos sus datos a nadie para sus propios fines. Usamos pocos proveedores de servicios (**encargados del tratamiento**), que tratan los datos solo según nuestras instrucciones y con un contrato de encargo de tratamiento:

| Tipo de proveedor | Qué tratan | Para qué |
|---|---|---|
| Proveedor de alojamiento (servidor virtual) | Todos los datos que guarda la plataforma | Para que la plataforma funcione |
| Red de distribución de contenido y seguridad (Cloudflare) | Dirección IP y datos de la solicitud, en tránsito | Para servir las páginas con rapidez y bloquear ataques |
| Servicio de envío de correo (por ejemplo Amazon SES) | Correo electrónico y contenido del mensaje | Para enviar los correos de servicio |
| Have I Been Pwned | Solo el prefijo de 5 caracteres del hash (no es un dato personal) | Comprobación de filtraciones de contraseñas |
| Proveedor del buzón de correo de nuestro equipo | Mensajes de contacto reenviados a nuestro equipo | Para leer y responder a su mensaje |

Los nombres y la ubicación de los proveedores de alojamiento y de correo se indicarán aquí antes del lanzamiento público.

También podemos revelar datos si la ley lo exige, por ejemplo para cumplir una orden judicial válida, y solo en la medida exigida. Si la plataforma se transfiriera a otro operador, le avisaríamos antes de transferir sus datos y podría eliminar su cuenta antes.

Ko-fi no es uno de nuestros proveedores de servicios. Cuando usted dona, Ko-fi y su proveedor de pago actúan como responsables independientes según sus propias políticas de privacidad. Solo recibimos los datos de la donación indicados en la sección 3.

## 8. Transferencias internacionales

Algunos proveedores pueden tratar datos fuera de su país, por ejemplo en Estados Unidos. Cuando los datos salen del Espacio Económico Europeo, del Reino Unido o de Brasil, los protegemos con uno de los instrumentos que reconoce la ley: una decisión de adecuación (como el Marco de Privacidad de Datos UE-EE. UU., para proveedores certificados), las Cláusulas Contractuales Tipo de la Comisión Europea, el Anexo de Transferencia Internacional de Datos del Reino Unido o las cláusulas contractuales estándar aprobadas por la ANPD. Puede pedirnos una copia de las garantías aplicables.

## 9. Cuánto tiempo conservamos sus datos

| Datos | Cuánto tiempo |
|---|---|
| Cuenta, perfil, datos de estudio | Hasta que elimines su cuenta. La eliminación los borra de la base de datos activa en ese momento. |
| Cuentas cuyo correo nunca se confirma | Se eliminan automáticamente 30 días después del registro |
| Cuentas sin uso durante 24 meses | Le enviamos un aviso por correo. La cuenta se elimina 30 días después del aviso, salvo que inicie sesión antes. |
| Registro de consentimiento | Mientras exista la cuenta y durante 5 años después de eliminarla, sin el vínculo con la cuenta (ver "El registro de consentimiento" en la sección 3) |
| Copias de seguridad | Se sobrescriben en un máximo de 35 días |
| Sesiones | Hasta que cierres sesión, la cierres en la página de la cuenta o pasen 30 días. Las sesiones caducadas se borran automáticamente. |
| Enlaces de un solo uso | 24 horas (confirmación del correo) o 1 hora (restablecimiento de contraseña), inservibles tras el primer uso y borrados automáticamente al caducar |
| Contadores de intentos fallidos | Se ponen a cero tras un inicio de sesión correcto |
| Informes de problemas | Se conservan para mantener el contenido. Cuando elimina su cuenta, se borra el vínculo entre el informe y usted y solo queda el texto. |
| Registros del servidor (sin dirección IP) | Como máximo 30 días |
| Datos de límite contra abusos (IP en hash) | Solo en memoria, durante una hora como máximo |
| Mensajes de contacto | 12 meses después del envío; luego se eliminan automáticamente |
| Registros de donaciones | El tiempo que exija la normativa contable y fiscal (a menudo hasta 10 años) |

## 10. Sus derechos

Según dónde vivas, tiene algunos o todos estos derechos:

- **Acceso**: obtener una copia de sus datos.
- **Rectificación**: corregir datos inexactos.
- **Supresión**: que se borren sus datos.
- **Limitación**: pedirnos que limitemos el uso de sus datos.
- **Portabilidad**: recibir sus datos en un formato legible por máquina.
- **Oposición**: oponerte al tratamiento basado en el interés legítimo.
- **Retirar el consentimiento**: cuando nos basemos en él, en cualquier momento, sin que afecte al tratamiento anterior. Puede terminar su aceptación de los Términos de uso y de este aviso en cualquier momento eliminando su cuenta; el registro de consentimiento guarda entonces una entrada "retirado al eliminar", como se describe en la sección 3. Como el registro sirve a una obligación legal y a la defensa de reclamaciones, no se borra a petición durante su plazo de conservación, pero siempre puede obtener una copia.
- **Información**: saber qué proveedores reciben sus datos y qué ocurre si no los facilita.
- **Reclamación**: presentar una reclamación ante una autoridad de protección de datos.

Según la **LGPD** (art. 18) también puede pedir la confirmación de que tratamos sus datos y la anonimización, el bloqueo o la eliminación de datos innecesarios. Según la ley de **California** puede pedir saber, borrar y corregir sus datos; no vendemos ni compartimos datos personales y nunca le trataremos de forma distinta por ejercer sus derechos.

**Hágalo usted mismo.** En la página de su cuenta puede descargar todos sus datos en un archivo JSON, cambiar su nombre y sus ajustes, cerrar sesiones y eliminar su cuenta.

**O escríbenos** a privacy@opencertacademy.com. Respondemos en el plazo de un mes (RGPD) y en 15 días para una solicitud LGPD de confirmación y acceso completos. Podemos pedirte que confirme la solicitud desde el correo de la cuenta, para que nadie más obtenga sus datos.

**Autoridades.** En España, la Agencia Española de Protección de Datos (aepd.es); en el resto de la UE, la autoridad de su país (lista en edpb.europa.eu). En el Reino Unido, el ICO (ico.org.uk). En Brasil, la ANPD (gov.br/anpd). En otros países, la autoridad de protección de datos que corresponda. Puede acudir a una autoridad en cualquier momento, pero nos gustaría tener la oportunidad de resolver el problema antes.

## 11. Seguridad

Protegemos sus datos con medidas adecuadas al riesgo, entre ellas: HTTPS en todo el sitio con HSTS; contraseñas con hash Argon2id y comprobadas frente a filtraciones conocidas; inicio de sesión en dos pasos opcional; secretos de dos pasos guardados cifrados; tokens de sesión y de un solo uso guardados solo como hash; protección frente a ataques entre sitios; una política de seguridad de contenido estricta, sin scripts de terceros; límites de intentos y bloqueo de cuenta; registros mínimos sin direcciones IP; y un registro de consentimiento que solo admite añadidos, encadenado por hashes, que guarda la IP y el correo solo como hashes con clave.

Ningún sistema es perfectamente seguro. Si una violación de la seguridad de los datos pone en riesgo sus derechos, lo notificaremos a la autoridad competente (en 72 horas según el RGPD, y en el plazo que fije la ANPD) y le avisaremos sin dilación indebida, con consejos sobre qué hacer.

## 12. Menores

OpenCert Academy no está pensada para niños. Debe tener 16 años o más para crear una cuenta. Si sabemos que una cuenta pertenece a alguien menor, la eliminaremos.

## 13. Decisiones automatizadas

No tomamos decisiones sobre usted basadas únicamente en un tratamiento automatizado que produzcan efectos jurídicos o le afecten de forma similarmente significativa. Las notas de los simulacros se calculan automáticamente, pero son solo una orientación para su estudio.

## 14. Cambios en este aviso

Actualizaremos este aviso cuando cambie nuestro tratamiento de datos o cuando lo exija la ley. Si un cambio es importante, le avisaremos por correo o en el sitio antes de que se aplique. La versión y la fecha al principio indican siempre qué aviso está vigente.

## 15. Contacto

- Privacidad y protección de datos: privacy@opencertacademy.com
- Consultas generales: legal@opencertacademy.com

El nombre legal y la dirección postal del operador se publicarán en esta página antes del lanzamiento público.
