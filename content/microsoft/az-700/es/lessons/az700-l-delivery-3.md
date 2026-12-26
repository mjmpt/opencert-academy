---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: es
title: Configurar rutas, orígenes, TLS, almacenamiento en caché y reglas de Front Door
summary: Crear una ruta de solicitudes de Front Door desde el endpoint y el dominio hasta los grupos de orígenes, y luego aplicar TLS, almacenamiento
  en caché, aceleración y reglas de URL.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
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
Una empresa regional de medios está trasladando su portal de clientes detrás de Azure Front Door. El ticket de cambio solicita un único nombre de host global, dos orígenes web en regiones separadas, HTTPS para los clientes y una redirección desde el nombre de host anterior. El responsable de la versión también quiere que los recursos estáticos se almacenen en caché cerca de los usuarios mientras las llamadas a la API siguen llegando a la aplicación. Debes crear la ruta de solicitudes desde el endpoint hasta el grupo de orígenes y luego configurar TLS y las reglas sin confundir el comportamiento del edge con el comportamiento de la aplicación.
:::

## Lo que debes saber

### El lugar de Front Door en la ruta de solicitudes

Azure Front Door es un servicio global de entrega de aplicaciones en la capa HTTP. Un cliente resuelve un endpoint de Front Door y se conecta a un punto de presencia del edge. Front Door evalúa la solicitud según sus dominios, rutas, reglas y configuración de origen, y luego la reenvía a un origen cuando no se atiende desde la caché. El usuario ve el nombre de host público. El backend ve una solicitud reenviada a través del servicio Front Door. Esto es distinto de un balanceador de carga regional de capa 4, que distribuye flujos TCP o UDP sin evaluar rutas URL ni nombres de host HTTP.

Trata la configuración como una cadena. Un endpoint da al despliegue un nombre accesible globalmente. Un dominio personalizado permite que el servicio responda a un nombre de host que controla tu organización. Una ruta vincula uno o varios dominios y patrones de ruta a un grupo de orígenes y define el protocolo, el reenvío y el comportamiento de caché. Un conjunto de reglas puede modificar solicitudes seleccionadas antes del enrutamiento o durante este. Un origen es una dirección de backend real. Un grupo de orígenes reúne orígenes y controla la selección basada en el estado de salud. Si falta un eslabón, un backend en buen estado puede ser inaccesible mediante el nombre de host esperado.

Front Door no es un servidor de aplicaciones. No repara una respuesta de la aplicación, no hace público por arte de magia un backend privado ni convierte un servicio con estado en uno sin estado. La aplicación sigue siendo responsable de la autenticación, la autorización, el diseño de sesiones y los códigos de respuesta correctos. Front Door puede mejorar el punto de entrada, la distribución global, la aceleración y las políticas del edge. Mantén separadas esas responsabilidades al diseñar la arquitectura y depurar una solicitud fallida.

### Seleccionar el nivel según las capacidades necesarias

La guía de estudio espera que elijas un nivel según los requisitos. Compara las características solicitadas en lugar de elegir por costumbre. Standard está pensado para necesidades habituales de entrega de contenido y aceleración de aplicaciones. Premium agrega capacidades de seguridad y conectividad privada, incluido el acceso al origen mediante Private Link cuando sea compatible. El nivel Premium es pertinente cuando el origen no debe aceptar ingreso público directo y la ruta de solicitudes debe usar una conexión privada administrada. Confirma la compatibilidad con el tipo de origen y la región antes de prometer que una combinación de origen privado específica está disponible.

La elección del nivel afecta más que el precio. Determina qué características se pueden configurar y qué límite de seguridad se puede aplicar. Un origen público puede restringirse para que acepte tráfico de Front Door mediante controles compatibles de protección del origen, pero eso no equivale a un endpoint privado. Private Link proporciona una ruta de red privada a un origen compatible. Si la política exige que el servicio no tenga exposición a la red pública, documenta ese requisito exacto y elige un diseño compatible con Premium. Si el origen ya es privado detrás de un balanceador de carga interno o de un servicio de plataforma compatible, verifica la integración específica del origen antes de crear la ruta.

### Orígenes y grupos de orígenes

Un origen es el destino con el que se comunica Front Door. Según el tipo de origen compatible, puede ser un nombre de host o una dirección de un servicio de aplicación, un endpoint de almacenamiento u otro backend. El nombre de host del origen, el nombre del certificado, el encabezado HTTP host y el nombre del listener del backend tienen funciones relacionadas pero distintas. Para HTTPS, el certificado que presenta el origen debe ser válido para el nombre que Front Door utiliza para validar la conexión con el backend. El encabezado host que se envía a la aplicación también debe coincidir con la forma en que la aplicación enruta las solicitudes. Una discrepancia puede provocar un fallo de TLS, mostrar un sitio predeterminado o generar un error de la aplicación, incluso cuando DNS y la conectividad de red funcionan.

Un grupo de orígenes es un conjunto lógico de backends. Puede tener sondas de estado y configuraciones de balanceo de carga. Las comprobaciones de estado ayudan a Front Door a evitar el envío de nuevas solicitudes a un origen que no está en buen estado. No demuestran que todas las transacciones de los clientes funcionen. Una sonda que solicita `/health` puede pasar mientras falla una ruta de pago que depende de una base de datos. Elige una ruta ligera que refleje una preparación significativa sin hacer que un fallo transitorio de una dependencia excluya a todos los orígenes. Configura deliberadamente el protocolo, la ruta, el intervalo y la respuesta esperada de la sonda, y luego observa los registros del backend durante una prueba controlada.

Las prioridades y los pesos resuelven problemas de distribución distintos. La prioridad expresa el orden de conmutación por error. El peso influye en la distribución del tráfico entre los orígenes aptos con la misma prioridad. Si se espera que dos orígenes compartan la carga normal, asígnales la prioridad prevista y los pesos relativos correspondientes. Si uno es un respaldo, usa una preferencia menor mediante la configuración de prioridad compatible. El estado de salud sigue siendo parte de los criterios de elegibilidad. No dependas del peso para enviar tráfico a un origen principal que no está en buen estado.

### Las rutas hacen coincidir las solicitudes

Una ruta asocia un dominio con patrones de ruta y un grupo de orígenes. Una solicitud debe coincidir con el dominio configurado y el comportamiento de ruta para que se reenvíe según lo previsto. Una ruta para `/images/*` puede dirigir las solicitudes de imágenes a un grupo de orígenes de almacenamiento, mientras que `/api/*` puede apuntar al grupo de aplicaciones. Conviene revisar el orden de las rutas y los patrones superpuestos, porque una coincidencia amplia puede capturar solicitudes destinadas a un comportamiento más específico. Prueba URL representativas, incluida la ruta raíz, una ruta anidada, cadenas de consulta y una ruta desconocida.

Una ruta también controla el manejo del protocolo. Decide si las solicitudes HTTP se redirigen a HTTPS o se aceptan, y decide qué protocolo se usa para reenviar al origen. La terminación de HTTPS en el edge cifra la conexión entre el cliente y Front Door. TLS de extremo a extremo también cifra la conexión entre Front Door y el origen. Para credenciales de clientes o datos confidenciales, habilita HTTPS en ambos tramos. La terminación de TLS en el edge no significa que la conexión con el backend se cifre automáticamente.

Los dominios personalizados requieren demostrar el control y configurar DNS. El registro DNS público dirige el nombre personalizado al endpoint de Front Door mediante la disposición de registros compatible. El dominio debe asociarse al endpoint y a la ruta pertinentes. El aprovisionamiento y la validación del certificado tienen su propio estado. Un cambio de DNS puede tardar en propagarse por las cachés, así que comprueba el registro autoritativo y el estado del dominio en Front Door en lugar de cambiar repetidamente configuraciones de rutas que no están relacionadas.

### Reglas, almacenamiento en caché y aceleración

Un conjunto de reglas gestiona transformaciones de solicitudes o respuestas según condiciones. Entre sus usos habituales están las redirecciones, las reescrituras de URL, los cambios de encabezados y las modificaciones selectivas del comportamiento de enrutamiento. Una redirección indica al cliente que haga una nueva solicitud a otra URL. Una reescritura cambia la URL que se usa para el enrutamiento al origen y mantiene estable la URL visible para el cliente. Elige entre ambas según si el navegador debe mostrar y solicitar la nueva dirección. Una redirección puede afectar a los marcadores y las cachés de los clientes. Una reescritura es útil cuando la ruta del backend difiere de la ruta pública.

El almacenamiento en caché es adecuado cuando una respuesta se puede reutilizar de forma segura en solicitudes posteriores. Las imágenes estáticas, los scripts versionados y las descargas públicas suelen ser buenos candidatos. Por lo general, las respuestas personalizadas de cuentas y los datos transaccionales que cambian rápidamente no deben almacenarse en caché sin una clave de caché y una política de respuesta diseñadas cuidadosamente. El comportamiento de caché interactúa con los encabezados de respuesta del origen y la configuración de rutas. Un acierto de caché puede ocultar un problema de despliegue o configuración del origen durante una prueba. Usa un objeto de prueba único o una purga controlada al validar una respuesta modificada, y nunca des por hecho que una respuesta correcta del edge demuestra que se obtuvo una respuesta nueva del origen.

La aceleración del tráfico reduce la distancia o el costo de red entre el usuario y la aplicación mediante la red global del edge. La aceleración no reduce el tiempo de procesamiento propio de la aplicación ni corrige una consulta lenta a la base de datos. Mide la ruta completa, incluidos DNS del cliente, respuesta del edge, tiempo del origen y dependencias de la aplicación. No describas la aceleración como una garantía de menor latencia para todos los usuarios o todas las solicitudes.

### Comparar las decisiones

| Requisito | Opción de configuración | Motivo |
| --- | --- | --- |
| Un punto de entrada público para la aplicación en varias regiones | Endpoint de Front Door con una ruta | Entrada HTTP global y selección del origen |
| La ruta URL envía solicitudes a distintos backends | Rutas separadas o comportamiento de reglas | Front Door puede evaluar propiedades de las solicitudes HTTP |
| La dirección del navegador debe cambiar a una URL de reemplazo | Regla de redirección | El cliente recibe una respuesta de redirección |
| Cambia la ruta del backend mientras la URL pública se mantiene | Regla de reescritura | El cliente sigue usando la URL original |
| El origen no debe exponer ingreso público | Origen de Private Link compatible con Premium | Usa una conexión privada para los tipos de origen compatibles |
| Se puede reutilizar un script público inmutable | Caché de ruta configurada para ese contenido | Las solicitudes repetidas pueden atenderse en el edge |
| Respuesta de API específica del cliente | Deshabilitar o controlar estrictamente la caché | Evita servir a un usuario la respuesta de otro |

## Cómo funciona en la práctica

Supongamos que `portal.contoso.example` ofrece la interfaz para clientes. La aplicación tiene dos orígenes, `portal-east.azurewebsites.net` y `portal-west.azurewebsites.net`. Un origen de almacenamiento sirve recursos versionados bajo `/assets/`. La ruta pública envía `/assets/*` a un grupo de orígenes de almacenamiento y las demás rutas al grupo de orígenes de la aplicación. Ambos orígenes de la aplicación usan HTTPS. El origen este es el principal y el oeste está destinado a la conmutación por error.

Primero, crea el perfil de Front Door en el nivel que satisfaga los requisitos de seguridad de origen y entrega. Crea un endpoint y luego define los dos grupos de orígenes. Agrega cada origen de la aplicación con el nombre de host de origen y el encabezado host del backend correctos. Configura HTTPS para el protocolo de origen y valida el nombre del certificado. Configura las prioridades de los orígenes este y oeste para representar el comportamiento principal y de conmutación por error. Agrega una ruta de sonda de estado como `/ready` solo después de que el equipo de la aplicación confirme que refleja la preparación para el tráfico de clientes.

A continuación, agrega el dominio personalizado. Completa la validación del dominio que solicita el servicio, crea el registro DNS con el valor del endpoint y espera hasta que se acepte el dominio. Vincula el dominio a la ruta correspondiente. No uses un cambio de DNS de producción como primera prueba. Prueba con el endpoint generado o con un nombre de host de ensayo, inspecciona el estado del dominio y la ruta en Front Door y luego usa un cliente para solicitar tanto la raíz como una ruta anidada de API.

Crea el comportamiento de las rutas como una asignación que se pueda revisar. La ruta de la aplicación incluye el dominio personalizado, el grupo de orígenes de la aplicación y los patrones de ruta previstos. La ruta de recursos incluye `/assets/*`, el grupo de orígenes de almacenamiento y un comportamiento de caché adecuado para archivos versionados inmutables. Activa la redirección a HTTPS si todas las solicitudes HTTP deben pasar siempre a la URL segura. Crea un conjunto de reglas separado para redirigir el nombre de host anterior y confirma que la URL de destino sea absoluta y use HTTPS.

Una secuencia útil de validación consiste en probar los encabezados de respuesta, el estado y los registros del backend en lugar de confiar en que una página se haya renderizado una vez:

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

La primera respuesta debe llegar a la ruta de la aplicación. La respuesta de la API no debe almacenarse en caché de forma inesperada. El recurso versionado puede mostrar encabezados relacionados con la caché después de solicitudes repetidas, según el comportamiento de caché configurado y la respuesta. En los registros de la aplicación, comprueba el host y la ruta reenviados. En la supervisión de Front Door, compara el estado de salud de los orígenes y los resultados de las solicitudes. Si el origen devuelve un error de certificado, comprueba el nombre de host del origen, el sujeto del certificado TLS y el encabezado host del backend. Si el tráfico llega al origen equivocado, revisa la coincidencia de rutas y la prioridad del grupo de orígenes antes de cambiar DNS.

Prueba por separado la redirección del nombre de host heredado. El navegador puede recordar una redirección permanente, así que empieza con un dominio de prueba temporal o usa un cliente que no conserve el estado de redirección. Confirma el valor de `Location` y luego verifica la ruta de destino. Si se usa una reescritura, confirma que la dirección del navegador no cambie y que el origen reciba la ruta reescrita que espera la aplicación.

:::predict Una ruta del portal multimedia entrega `/assets/*` desde un grupo de orígenes de almacenamiento y `/api/*` desde dos orígenes regionales de aplicación. Tras una implementación, los usuarios informan que los recursos siguen desactualizados, mientras que las respuestas de la API están al día. ¿Qué debería inspeccionar primero el equipo?
Inspeccione el comportamiento de caché de la ruta de recursos y los encabezados de respuesta del recurso versionado exacto; luego determine si la prueba está recibiendo un acierto de caché en el borde. Front Door puede servir una respuesta almacenada en caché sin solicitar datos nuevos al origen, por lo que una respuesta correcta no demuestra que el origen de almacenamiento tenga el objeto nuevo. Compare un recurso versionado único o use el procedimiento controlado de purga de caché del equipo, y confirme que la ruta envía `/assets/*` al grupo de orígenes de almacenamiento previsto. Compruebe por separado el comportamiento de la API, porque esas respuestas no deben heredar las suposiciones de caché de los recursos estáticos. Si el propio origen devuelve contenido desactualizado en una comprobación directa y controlada, investigue la implementación. Si solo la respuesta del borde está desactualizada, revise la posibilidad de almacenamiento en caché y la configuración de la ruta antes de cambiar las prioridades de origen o DNS.
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "Rastrear una respuesta desactualizada de un recurso",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "Después de implementar una nueva versión del portal, `/assets/app.js` parece antiguo en el punto de conexión de Front Door. El origen de almacenamiento tiene una compilación nueva. ¿Qué debería inspeccionar primero el ingeniero?",
      "choices": [
        {
          "label": "Cambiar la prioridad del origen antes de comprobar la ruta del recurso.",
          "verdict": "avoid",
          "outcome": "Se cambia la preferencia de conmutación por error sin evidencia de un problema de estado del origen.",
          "explain": "El síntoma se refiere al contenido de un recurso almacenado en caché, no a la disponibilidad del origen."
        },
        {
          "label": "Compruebe el comportamiento de caché de la ruta, los encabezados de respuesta y si la prueba es un acierto de caché en el borde.",
          "verdict": "best",
          "outcome": "El equipo podrá distinguir la entrega desde la caché de un problema de implementación en el origen.",
          "explain": "Un acierto de caché puede devolver contenido sin solicitar datos nuevos al origen.",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "La misma versión entrega respuestas actuales de la API. ¿Cómo debería validar el equipo la ruta de la API mientras investiga la caché de recursos?",
      "choices": [
        {
          "label": "Pruebe una ruta de la API e inspeccione por separado su ruta de entrega, los encabezados de respuesta y los registros del backend.",
          "verdict": "best",
          "outcome": "Se comprueba el enrutamiento de la API sin suponer que se comporta como la caché de recursos estáticos.",
          "explain": "Las distintas rutas y semánticas de respuesta pueden tener configuraciones de caché diferentes."
        },
        {
          "label": "Suponga que la respuesta de la API demuestra que la solicitud del recurso llegó al almacenamiento y obtuvo contenido nuevo.",
          "verdict": "avoid",
          "outcome": "Se aplica a otra ruta la evidencia de una ruta.",
          "explain": "Las rutas de recursos y de la API usan rutas de entrega y comportamientos de caché diferentes."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- Tratar Front Door como un balanceador de carga de capa 4. Úsalo para el enrutamiento a nivel HTTP y usa un servicio de capa 4 cuando el requisito sea distribuir tráfico TCP o UDP sin procesar.
- Elegir un nivel antes de documentar los requisitos de seguridad del origen. Comprueba si se requiere Private Link y si el tipo de origen elegido es compatible.
- Configurar un nombre de host de origen y dejar incoherente el encabezado host de la aplicación. Verifica por separado la validación del nombre TLS y el enrutamiento del host virtual de la aplicación.
- Usar una sonda de estado superficial que detecta que existe un proceso mientras la aplicación no puede atender solicitudes. Elige y prueba un endpoint de preparación con el responsable de la aplicación.
- Almacenar en caché respuestas personalizadas o transaccionales. Define si se puede almacenar cada respuesta según su semántica y verifica los encabezados y el comportamiento de la clave de caché.
- Confundir la redirección con la reescritura. Una redirección cambia el destino de la solicitud del cliente; una reescritura cambia lo que Front Door envía al origen.
:::

:::exam-lens Enfoque del examen
- Asocia los requisitos de entrega HTTP global con Front Door y distínguelo del balanceo regional de capa 4.
- Selecciona un nivel según las características de seguridad y entrega necesarias, incluida la conectividad privada compatible con el origen.
- Sigue por separado los objetos de configuración endpoint, dominio personalizado, ruta, grupo de orígenes y origen.
- Elige el comportamiento de estado, prioridad y peso de los orígenes para satisfacer las necesidades de distribución normal y conmutación por error.
- Distingue TLS en el edge de TLS de extremo a extremo y elige entre redirección y reescritura según el comportamiento visible para el cliente.
- Decide qué respuestas se pueden almacenar en caché y reconoce que la aceleración no corrige el procesamiento lento de la aplicación.
:::

## Resumen

- Front Door proporciona entrega global de aplicaciones HTTP mediante endpoints, dominios, rutas, grupos de orígenes y orígenes.
- Las rutas hacen coincidir solicitudes y seleccionan grupos de orígenes; los grupos de orígenes definen el estado de salud y el comportamiento de selección de los backends.
- La prioridad representa la preferencia de conmutación por error, mientras que el peso controla la distribución relativa entre orígenes aptos.
- HTTPS entre el cliente y el edge no cifra por sí mismo la conexión entre el edge y el origen.
- Las redirecciones cambian el destino del cliente, mientras que las reescrituras cambian la ruta de la solicitud al origen.
- Almacena en caché solo el contenido cuya reutilización sea segura para los usuarios de la aplicación y la semántica de la respuesta.
