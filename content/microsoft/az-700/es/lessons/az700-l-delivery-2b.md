---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: es
title: Configurar TLS y el comportamiento de reescritura de Application Gateway
summary: Elige dónde termina TLS, conserva el cifrado seguro del backend cuando sea necesario y aplica las reglas de reescritura en el punto correcto
  del procesamiento de solicitudes.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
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
Un portal de atención médica trasladó su punto de conexión TLS público a Application Gateway. Una revisión de cumplimiento detecta que el tráfico desde la puerta de enlace hasta el servicio de registros de pacientes todavía usa HTTP, y que una aplicación heredada también necesita que se agregue un encabezado de respuesta y que una ruta URL antigua se asigne a una nueva ruta. El ingeniero de redes debe corregir la seguridad del transporte y mantener las reescrituras lo bastante específicas para evitar cambios en solicitudes no relacionadas.
:::

## Lo que debes saber

### TLS se configura a ambos lados de la puerta de enlace

Un agente de escucha HTTPS acepta el tráfico cifrado de los clientes y usa un certificado para terminar TLS en Application Gateway. La terminación permite que la puerta de enlace inspeccione los atributos de las solicitudes HTTP para tomar decisiones de enrutamiento y políticas. La conexión al backend se configura por separado en la configuración del backend. Si el backend también usa HTTPS, el cifrado continúa desde la puerta de enlace hasta el servidor. Esto es TLS de extremo a extremo a través de dos sesiones TLS independientes, no un único protocolo de enlace ininterrumpido desde el cliente hasta el backend.

El certificado del agente de escucha debe coincidir con el nombre de host público y ser válido para que los clientes confíen en él. HTTPS en el backend requiere que Application Gateway pueda establecer y validar la conexión al backend según su configuración y los requisitos de la plataforma. El manejo del nombre de host es importante porque el backend puede seleccionar un sitio según SNI de TLS o el encabezado HTTP Host. Usa una configuración deliberada del nombre de host del backend cuando la dirección del grupo sea una IP o un nombre interno distinto del nombre del sitio público. No resuelvas una discrepancia de certificados deshabilitando la validación sin un diseño de seguridad aprobado.

La configuración de HTTP también define el puerto del backend, el tiempo de espera de la solicitud, la afinidad, el drenaje de conexiones y otros comportamientos de conexión. El puerto de frontend y el puerto de backend no tienen que coincidir. Por ejemplo, un agente de escucha público puede aceptar 443 y conectarse a un backend en 8443, siempre que el servicio y las reglas de seguridad de red lo permitan. Documenta cada tramo por separado para evitar suponer que TLS del agente de escucha cifra automáticamente el tráfico del backend.

### Los conjuntos de reglas de reescritura modifican datos HTTP

Las reglas de reescritura pueden agregar, quitar o actualizar encabezados de solicitud y respuesta, y reescribir los valores de la ruta URL o de la cadena de consulta. Un conjunto de reglas de reescritura se asocia a una regla de enrutamiento. Las condiciones inspeccionan los datos de solicitud o respuesta y determinan si se ejecuta una acción. Esto resulta útil para agregar un encabezado de correlación, quitar un encabezado que identifica al servidor o asignar una ruta heredada a una ruta del backend sin cambiar la URL que ve el cliente.

No se deben confundir las reescrituras con las redirecciones. Una reescritura cambia lo que Application Gateway envía dentro del flujo de la solicitud. Una redirección devuelve una respuesta que indica al cliente que haga una nueva solicitud a otra URL. Esto afecta a la barra de direcciones del navegador, las cachés, los enlaces relativos y el comportamiento de la aplicación. Las expresiones y condiciones de reescritura de URL se deben probar con rutas codificadas, cadenas de consulta y encabezados que puedan faltar. Evita patrones amplios que reescriban inesperadamente archivos estáticos o comprobaciones de estado.

El orden de las operaciones afecta al resultado. Una condición debe evaluar el valor original o actual previsto, y el backend de destino debe aceptar la ruta reescrita. Una reescritura del encabezado de respuesta no puede reparar un protocolo de enlace TLS del backend porque ocurre después de que ya existe una respuesta del backend. Del mismo modo, una reescritura de URL no cambia la resolución DNS ni crea un punto de conexión. Vincula cada transformación a una regla de enrutamiento específica y usa una matriz de pruebas para solicitudes coincidentes y no coincidentes.

### Compara las acciones de TLS y URL

| Requisito | Configuración | Efecto |
| --- | --- | --- |
| Cifrar la conexión del navegador a la puerta de enlace | Agente de escucha HTTPS con certificado | TLS termina en la puerta de enlace |
| Cifrar la conexión de la puerta de enlace al backend | Configuración HTTPS del backend | Una conexión TLS independiente protege el tramo del backend |
| El sitio del backend necesita un host específico | Comportamiento del nombre de host del backend | Alinea la identidad de la conexión y el manejo del host de la aplicación |
| Cambiar un encabezado antes del reenvío | Reescritura del encabezado de solicitud | El backend recibe el encabezado modificado |
| Cambiar un encabezado enviado al cliente | Reescritura del encabezado de respuesta | El cliente ve el encabezado de respuesta modificado |
| Cambiar la URL del backend sin navegación del navegador | Reescritura de URL | La puerta de enlace reenvía una ruta o consulta modificada |
| Enviar el navegador a otra URL | Acción de redirección | El cliente hace una nueva solicitud al destino |

## Cómo funciona en la práctica

El agente de escucha del portal acepta HTTPS para `records.fabrikam.example` en el puerto 443. El certificado está asociado al agente de escucha. El servicio del backend escucha en HTTPS 8443 y presenta un certificado para `records.internal.fabrikam.example`. El operador configura HTTPS en el backend en el puerto 8443 y establece el comportamiento del host del backend en el nombre de host interno que espera ese servicio. El grupo de seguridad de red permite que la subred de la puerta de enlace llegue al puerto 8443, y la sonda usa los mismos requisitos de protocolo y host.

No se considerará que la puerta de enlace está en buen estado solo porque la VM responda a ping. El ingeniero valida la cadena de certificados y el nombre del backend, comprueba el valor de host configurado y confirma que la sonda de estado llega al punto de conexión de preparación previsto. Si el servicio usa una entidad de certificación privada, el equipo sigue la configuración de confianza admitida para la generación y SKU de su puerta de enlace. No vuelve silenciosamente a HTTP sin cifrar para que la sonda aparezca como correcta.

La aplicación heredada recibe `/member/records/v1?id=42` de clientes antiguos, pero el backend ahora sirve `/records?id=42`. Una condición de reescritura de URL coincide con el prefijo de la ruta antigua y cambia solo el componente de la ruta. La cadena de consulta se conserva. La regla de enrutamiento sigue asociada al mismo grupo y configuración del backend. El ingeniero prueba la ruta antigua, una ruta moderna, una cadena de consulta con varios parámetros y una solicitud sin el parámetro opcional.

Se agrega otro encabezado de respuesta para admitir un sistema de supervisión posterior. La regla comprueba el estado de respuesta u otra condición pertinente antes de establecer el encabezado. El equipo verifica que la acción no sobrescriba involuntariamente un encabezado de seguridad existente. Los nombres de encabezado no distinguen entre mayúsculas y minúsculas según la semántica de HTTP, pero la regla configurada debe usar una grafía coherente para facilitar la revisión. El editor del conjunto de reglas de reescritura del portal muestra las condiciones y acciones; las plantillas de implementación pueden codificar las mismas relaciones entre recursos para facilitar implementaciones repetibles.

La matriz de validación incluye un protocolo de enlace TLS externo, la inspección del nombre de host y la fecha de vencimiento del certificado, el estado de la sonda del backend, una reescritura coincidente, una solicitud no coincidente y el registro de acceso de la aplicación con la ruta final del backend. Durante el despliegue, un nombre de host canario usa el nuevo conjunto de reglas. Si una reescritura envía tráfico válido a una ruta inexistente, quita la asociación de reescritura o restaura el conjunto anterior, conservando el agente de escucha y el grupo del backend. Esto limita la reversión al comportamiento modificado.

:::predict El servicio de escucha `records.fabrikam.example` completa TLS del cliente, pero las solicitudes al servicio de registros fallan después de cambiar a HTTPS en el puerto 8443 la conexión de la puerta de enlace al backend. El certificado del backend corresponde a `records.internal.fabrikam.example`. ¿Qué comprobaciones permiten distinguir un problema de identidad TLS de uno de reescritura?
Primero examine la evidencia de TLS del backend: verifique que la configuración del backend use HTTPS en 8443, que el comportamiento configurado para el host del backend coincida con lo que esperan el certificado y el servicio, y que el sondeo use el host y la ruta de disponibilidad requeridos. Confirme que la subred de la puerta de enlace pueda acceder a ese puerto. Después, inspeccione el registro de la aplicación para ver la ruta del backend y compare una solicitud heredada con otra que no cumpla la condición. Una reescritura solo afecta a las solicitudes que cumplen su condición, y una acción sobre el encabezado de respuesta no puede reparar un protocolo de enlace que falló antes de que hubiera una respuesta del backend. Conserve la cadena de consulta si la regla solo cambia la ruta. Esta secuencia permite determinar si el fallo ocurre al establecer la conexión con el backend o después de que una solicitud llega a la aplicación.
:::

:::warning Errores comunes
- Suponer que un agente de escucha HTTPS cifra automáticamente el tramo de la puerta de enlace al backend.
- Configurar HTTPS del backend sin ajustar las expectativas de nombre de host, certificado, puerto y sonda.
- Usar una reescritura de URL cuando el requisito es que el cliente navegue a una dirección nueva.
- Cambiar un encabezado de respuesta para solucionar un fallo que ocurre antes de que exista una respuesta del backend.
- Reescribir un patrón de ruta amplio que también capture comprobaciones de estado o recursos estáticos.
- Olvidar conservar o transformar intencionalmente los parámetros de consulta durante una reescritura de URL.
:::

:::exam-lens Enfoque del examen
- Trata TLS del agente de escucha y TLS del backend como decisiones de configuración independientes.
- Ajusta el comportamiento del nombre de host y el puerto del backend al certificado y la aplicación del backend.
- Distingue una reescritura de URL interna de una redirección visible para el cliente.
- Identifica los casos de uso y las condiciones para reescribir encabezados de solicitud y respuesta.
- Valida las reescrituras con tráfico coincidente y no coincidente.
:::

## Resumen

- Un agente de escucha HTTPS termina la sesión TLS del cliente en Application Gateway.
- La configuración HTTPS del backend crea una conexión cifrada independiente entre la puerta de enlace y el servidor.
- El nombre de host, el certificado, el puerto y la sonda deben estar alineados para que los backends TLS estén en buen estado.
- Los conjuntos de reglas de reescritura pueden modificar encabezados y componentes de URL dentro de una regla de enrutamiento.
- Las redirecciones piden al cliente que haga una nueva solicitud; las reescrituras no.
- Las condiciones específicas y una matriz de pruebas enfocada reducen las transformaciones involuntarias.
