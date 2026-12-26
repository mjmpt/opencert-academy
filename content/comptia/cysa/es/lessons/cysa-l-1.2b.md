---
id: cysa-l-1.2b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.2
lang: es
title: Indicadores de aplicaciones, identidad, correo y nube
summary: Lectura de registros web, de autenticación, encabezados de correo e inicios de sesión en la nube para detectar inyección, ataques a credenciales,
  phishing y toma de cuentas.
origin: ai-draft
sources:
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-11-23
  expect:
  - web application security risks
- url: https://attack.mitre.org/techniques/T1566/
  title: Phishing, technique T1566 (MITRE ATT&CK)
  checked: 2026-11-23
  expect:
  - phishing
- url: https://www.rfc-editor.org/rfc/rfc7489
  title: RFC 7489, DMARC (IETF)
  checked: 2026-11-23
  expect:
  - dmarc
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Llegan tres alertas en diez minutos. El firewall de aplicaciones web detecta una ráfaga de solicitudes con `' OR 1=1` en un parámetro de búsqueda. El proveedor de identidad informa de un inicio correcto de una usuaria de finanzas desde un país donde la empresa no opera, minutos después de su inicio en la oficina. Un tercer ticket reenvía un correo que parece una notificación de envío y solicita iniciar sesión. Las alertas proceden de tres herramientas, pero podría haber un solo adversario. Interprete cada artefacto y priorice.
:::

## Lo que necesita saber

### Indicadores de aplicaciones

Las aplicaciones dejan señales propias, distintas de las de hosts y redes.

- **Intentos de inyección.** La inyección SQL o de comandos y el cross-site scripting aparecen en parámetros con comillas, `UNION SELECT`, `;`, `../` o `<script>`. OWASP Top 10 orienta estas búsquedas.
- **Páginas de error detalladas.** Las trazas de pila o los errores de base de datos en las respuestas indican que un atacante está probando la aplicación y que esta revela información.
- **Tamaños de respuesta inusuales.** Una búsqueda normal devuelve unos pocos KB. Una respuesta de 8 MB en el mismo endpoint puede indicar extracción de datos.
- **Cuentas nuevas o cambios de privilegios** dentro de la aplicación que no siguen el flujo normal de administración.
- **Conexiones salientes desde el servidor.** Si un servidor web empieza de pronto a hacer solicitudes salientes a Internet, puede haber un webshell o una falsificación de solicitudes del lado del servidor.
- **Interrupción del servicio y lagunas en los registros.** Los bloqueos tras una entrada preparada pueden indicar corrupción de memoria. Una laguna en los registros puede deberse a manipulación o a una falla del agente.
- **Patrones de autenticación extraños.** El relleno de credenciales, con muchas cuentas y pocos intentos por origen, y el password spraying, con una contraseña y muchas cuentas, se distinguen de la fuerza bruta, que prueba muchas contraseñas en una cuenta.

### Indicadores de identidad y nube

La mayoría de las intrusiones actuales incluyen en algún momento una identidad robada.

- **Viaje imposible.** Dos inicios de sesión del mismo usuario desde lugares distantes en menos tiempo del que permitiría el viaje. Tenga en cuenta falsos positivos por puntos de salida de VPN y redes móviles.
- **Dispositivo o agente de usuario nuevos** para un usuario de larga trayectoria.
- **Fatiga de MFA.** Muchas solicitudes push rechazadas y luego una aprobada.
- **Reglas del buzón.** Una regla recién creada que reenvía correo al exterior o elimina avisos de seguridad.
- **Uso indebido de tokens o claves.** Una clave de acceso usada desde una IP desconocida o una aplicación OAuth con permisos amplios recién autorizados.
- **Cambios de privilegios en el plano de control.** Una asignación de rol nueva, un cambio de política que desactiva registros o una instantánea compartida con una cuenta externa.

### Indicadores de correo electrónico

- **Desajustes en los encabezados.** El campo visible `From:` no coincide con `Return-Path` o `Reply-To`.
- **Resultados de autenticación.** SPF, DKIM y DMARC aparecen en `Authentication-Results`. DMARC (RFC 7489) permite al propietario indicar cómo tratar mensajes sin alineación. Un fallo en un correo que afirma ser del director ejecutivo es una señal importante.
- **Dominios parecidos.** `paypa1.com`, `micros0ft-support.net` o un homógrafo Unicode.
- **Enlaces ofuscados.** Acortadores de URL, redireccionadores, parámetros codificados y texto visible que no coincide con el destino real.
- **Tipos de adjuntos.** Archivos de Office con macros, archivos ISO o LNK y archivos comprimidos protegidos con contraseña. ATT&CK los agrupa bajo Phishing (T1566).
- **Urgencia y presión.** La ingeniería social también es un indicador aunque ningún registro la recoja. Una llamada urgente para restablecer MFA es una señal inicial.

## Cómo funciona en la práctica

**Alerta 1, la solicitud web.** Esta es la línea del registro de WAF:

```text
203.0.113.77 [23/Nov/2026:09:41:12 +0000] "GET /search?q=widgets'%20OR%201=1-- HTTP/1.1" 200 8423917 "-" "sqlmap/1.8"
```

Hay tres detalles importantes. La carga `' OR 1=1--` es una inyección SQL clásica. User-Agent identifica sqlmap, una herramienta automatizada. El estado es 200 y la respuesta tiene 8.423.917 bytes. Un estado 200 con un cuerpo enorme puede indicar que la inyección funcionó. Compruebe los registros de la aplicación en ese momento, revise el registro de consultas de la base de datos y confirme si el endpoint usa consultas parametrizadas.

**Alerta 2, el inicio de sesión.** Estos son los datos del proveedor de identidad:

```text
2026-11-23T09:12:40Z user=ana.silva result=success ip=198.51.100.23 country=PT device=corp-laptop mfa=push
2026-11-23T09:44:05Z user=ana.silva result=success ip=203.0.113.88 country=RO device=unknown mfa=push
```

Hay dos países con 32 minutos de diferencia y aparece un dispositivo nuevo. El segundo inicio requirió aprobar una solicitud push. Revise si hubo solicitudes MFA rechazadas repetidamente antes de esa aprobación, busque reglas del buzón creadas después de las 09:44 y compruebe qué recursos consultó la sesión.

```text
index=idp user=ana.silva earliest=-24h
| stats count(eval(result="failure")) as fails count(eval(mfa_result="denied")) as denied by ip
```

**Alerta 3, el correo.** Lea los encabezados, no el cuerpo.

```text
Authentication-Results: mx.corp.example; spf=fail smtp.mailfrom=billing@parcel-track.example;
 dkim=none; dmarc=fail header.from=corp.example
From: "Accounts Payable" <ap@corp.example>
Return-Path: <billing@parcel-track.example>
```

`From` muestra el dominio de su empresa, mientras que `Return-Path` muestra otro. SPF y DMARC fallan, y falta DKIM. Si la política era `p=none`, el gateway lo entregó de todos modos. Busque otros destinatarios, compruebe quién hizo clic y bloquee el dominio remitente y la URL.

**Relacione las alertas.** Si el enlace de phishing lleva a una página de inicio de sesión falsa y el inicio de sesión de Ana desde Rumanía ocurrió dentro de la misma hora, las alertas 2 y 3 probablemente forman parte de una intrusión. La inyección web podría ser un escaneo oportunista no relacionado. Priorice la contención de la sesión de Ana y el restablecimiento de sus credenciales. Luego atienda la inyección.

### Tabla de triaje

| Indicador | Confianza por sí solo | Mejor prueba de confirmación |
| --- | --- | --- |
| Sintaxis SQL en una URL | Baja, los escáneres prueban todo | Respuesta 200 con cuerpo grande, errores de base de datos y consultas inusuales |
| Viaje imposible | Media | Dispositivo nuevo, solicitudes MFA rechazadas y regla del buzón |
| Fallo de SPF y DMARC en el dominio interno | Alta para suplantación | Pruebas de clic y entrada de credenciales |
| Regla nueva de reenvío del buzón | Alta | Inicio de sesión previo desde una IP nueva |
| Ráfaga de inicios fallidos y luego uno correcto | Alta | Mismo origen para todos los intentos |

### Ejemplo trabajado: vincular evidencia de identidad y correo

A las 09:44, el proveedor de identidad registra un inicio de sesión correcto desde un dispositivo desconocido. El usuario informa que aprobó una notificación push poco antes. Un correo entregado esa mañana afirma proceder de Cuentas por pagar, pero el remitente del sobre es distinto del visible y fallan sus resultados de autenticación. Trátelos como pistas relacionadas, no como una cadena demostrada. Conserve el mensaje con los encabezados completos y registre los campos originales del evento de identidad. Pida al equipo de identidad que revise la sesión, el registro del dispositivo, el historial de avisos MFA y los recursos a los que se accedió después del inicio de sesión. Busque en los registros de auditoría del buzón reglas de reenvío, cambios de delegación o consentimientos de aplicaciones creados durante el mismo período. Si la evidencia confirma acceso no autorizado, siga el procedimiento de contención de cuentas y documente cada acción. Si el usuario viajaba o usaba un servicio seguro de acceso administrado, la ubicación por sí sola puede inducir a error; aun así, hay que revisar los detalles del dispositivo y la sesión. El registro del caso debe distinguir las observaciones confirmadas de la supuesta conexión entre el mensaje y el inicio de sesión.

:::predict Evidencia: el registro de identidad muestra un dispositivo nuevo y un inicio de sesión correcto desde una ubicación geográficamente distante después de que el usuario aprobara un aviso push, mientras que los encabezados del mensaje no superan SPF ni DMARC para un remitente interno declarado. ¿Qué evento requiere atención inmediata?
Revise la sesión y el historial de MFA; luego contenga la sesión de la cuenta según el plan de respuesta y preserve el correo original. El inicio de sesión y la evidencia del correo podrían estar relacionados, pero verifique los cambios de acceso y del buzón antes de afirmarlo.
:::

:::warning Errores habituales
- **Alertar solo por fallos.** El evento peligroso puede ser un inicio correcto después de muchos fallidos o desde una ubicación nueva.
- **Confiar en la dirección visible de From.** Revise siempre los resultados de autenticación y el remitente del sobre.
- **Tratar cada detección de escáner como un ataque contra su organización.** Las aplicaciones expuestas a Internet reciben constantemente cadenas de inyección. Revise la respuesta, no solo la solicitud.
- **Olvidar los pasos posteriores a la vulneración.** Las reglas del buzón, los consentimientos de aplicaciones nuevos y las claves API son formas de persistir después de restablecer una contraseña.
- **Confiar demasiado en la geolocalización.** Las VPN y las redes móviles provocan falsos positivos de viaje imposible. Corrobore con datos de dispositivo y sesión.
- **No preservar el mensaje.** Exporte el correo original con sus encabezados antes de que el gateway lo elimine.
:::

:::exam-lens Enfoque del examen
- Identifique indicadores de ataque a aplicaciones en líneas de registro y decida si el ataque tuvo éxito.
- Distinga la fuerza bruta, el password spraying y el relleno de credenciales a partir de sus patrones.
- Lea los resultados de autenticación y los campos de encabezado para reconocer suplantación y phishing.
- Reconozca señales de compromiso de identidad y acciones de persistencia posteriores.
- Priorice las alertas por su impacto probable y por su relación entre sí.
:::

## Resumen

- Los indicadores de aplicaciones aparecen en cargas de solicitudes, tamaños de respuesta, errores y conexiones salientes inesperadas.
- Los indicadores de identidad incluyen viajes imposibles, dispositivos nuevos, fatiga de MFA y reglas nuevas del buzón.
- El análisis de correo depende de los encabezados y los resultados de autenticación, no del remitente visible.
- La confianza aumenta cuando concuerdan fuentes distintas.
- Relacionar alertas en una misma historia determina el orden de respuesta.
