---
id: az700-l-delivery-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: es
title: Crear listeners, grupos de back-end, sondas y reglas de enrutamiento de Application Gateway
summary: Conecta listeners orientados al cliente con la configuración HTTP y los grupos de back-end en buen estado mediante reglas básicas o basadas
  en rutas, con un diseño deliberado de sondeos y escalado.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
  title: How an application gateway works (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - application gateway accepts incoming traffic on one or more listeners
  - request routing rule that's associated with the listener
  - route requests to different backend pools based on the URL path
  - health of the server is determined by a health probe
- url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
  title: Health monitoring overview for Azure Application Gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - monitors the health of all the servers
  - automatically stops sending traffic to any server
  - default probe uses the port number
  - Custom Probes to configure them your way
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
Un portal regional de seguros va a trasladar su sitio para clientes y su API de reclamaciones detrás de una única instancia de Application Gateway. El nombre de host público debe servir el sitio, `/claims/*` debe llegar a un grupo de API independiente y las instancias en mal estado deben dejar de recibir solicitudes nuevas. Una revisión de capacidad también pregunta si conviene dimensionar manualmente un número fijo de instancias o permitir que la puerta de enlace escale automáticamente a medida que cambia el volumen de reclamaciones.
:::

## Lo que necesitas saber

### Application Gateway es un punto de entrada que entiende HTTP

Application Gateway opera en la capa de aplicación para el tráfico HTTP y HTTPS. Acepta una conexión del cliente en una IP de frontend y un listener, evalúa la regla de enrutamiento de la solicitud y la reenvía a un grupo de back-end mediante la configuración del back-end. Puede seleccionar un grupo solo según el listener o, en el caso del enrutamiento basado en rutas, según la ruta URL de la solicitud. A diferencia de Azure Load Balancer, la puerta de enlace entiende la información del host y la ruta HTTP. Es regional, por lo que una arquitectura global de varias regiones necesita una capa adicional de enrutamiento global.

La ruta de la solicitud se puede describir así: cliente, IP de frontend, listener, regla de enrutamiento, grupo de back-end, configuración del back-end y servidor de back-end. Las sondas de estado determinan qué servidores son aptos. Cualquier discrepancia puede generar un error genérico de la puerta de enlace. Por ejemplo, un listener puede aceptar el nombre de host esperado mientras que la configuración del back-end envía un encabezado de host distinto, lo que hace que la aplicación rechace la solicitud. Diagnostica cada paso en lugar de cambiar el grupo de back-end a ciegas.

### Listeners y reglas

Un listener vincula la IP de frontend, el puerto, el protocolo y, en el caso de listeners basados en host, un nombre de host. Un listener básico acepta tráfico sin buscar un nombre de host específico. Un listener de varios sitios admite sitios basados en host que comparten direcciones y puertos de frontend. Los listeners HTTPS también vinculan un certificado para terminar TLS. Asegúrate de que DNS resuelva el nombre de host previsto a la IP de frontend de la puerta de enlace y de que los nombres del certificado cubran el host que presentan los clientes.

Una regla de enrutamiento básica envía todas las solicitudes asociadas a su listener a un grupo de back-end. Una regla basada en rutas asigna patrones de ruta URL a distintos grupos, por ejemplo, `/claims/*` a una API y `/` a un nivel web. La coincidencia de rutas usa la ruta URL, no los parámetros de consulta. La prioridad de las reglas y la coincidencia de listeners deben planificarse para evitar que un listener o una ruta generales capturen tráfico destinado a una ruta más específica. Los redireccionamientos y las reescrituras son acciones independientes con su propia configuración.

### Grupos de back-end, configuración y sondas

Los grupos de back-end identifican destinos como máquinas virtuales, conjuntos de escalado o puntos de conexión de servicios compatibles. La configuración del back-end describe cómo se conecta Application Gateway a esos destinos e incluye el protocolo, el puerto, el comportamiento de afinidad basada en cookies, el vaciado de conexiones, el tiempo de espera de la solicitud y el comportamiento del nombre de host. Un back-end puede estar en buen estado en la capa de transporte y, aun así, la aplicación puede devolver un error. Por eso, usa una sonda personalizada cuando la comprobación predeterminada no represente el estado de preparación.

La sonda predeterminada usa el puerto y el comportamiento preestablecido asociados a la configuración del back-end. Una sonda personalizada permite especificar el protocolo, la ruta, el host, el intervalo, el tiempo de espera, el umbral de estado no saludable y el intervalo de estados aceptados. La ruta debe devolver una respuesta que indique que el servidor está listo para la carga de trabajo enrutada. Si la aplicación aloja varios sitios, configura el host de la sonda para que responda el sitio previsto. Application Gateway deja de enviar tráfico a un servidor que considera en mal estado y reanuda el envío cuando las sondas vuelven a detectar que está en buen estado.

### Opciones de capacidad

La capacidad manual usa un número de instancias elegido. Proporciona una capacidad fija planificada, pero el equipo debe estimar la demanda máxima y escalar antes de que aumente el tráfico. El escalado automático ajusta la capacidad de las instancias dentro de los valores mínimo y máximo configurados. Reduce la necesidad de predecir cada pico de tráfico, pero la subred debe tener suficientes direcciones disponibles y el escalado requiere tiempo. La compatibilidad con zonas, la disponibilidad de la región, el SKU de la puerta de enlace y la configuración de capacidad deben comprobarse en conjunto. El escalado automático no elimina la necesidad de planificar la capacidad ni de escalar los back-ends.

| Opción de diseño | Cuándo resulta útil | Consideración operativa |
| --- | --- | --- |
| Listener y regla básicos | Un sitio y un comportamiento de back-end | Todas las solicitudes usan el grupo y la configuración asociados |
| Listener de varios sitios | Varios nombres de host comparten un frontend | La coincidencia de hosts y los nombres del certificado deben coincidir |
| Enrutamiento basado en rutas | Un nombre de host sirve varios niveles de aplicación | Los patrones no deben superponerse de forma imprevista |
| Sonda predeterminada | El back-end usa la respuesta predeterminada esperada | Puede no representar el estado de preparación de la aplicación |
| Sonda personalizada | Se necesita controlar el host, la ruta o el comportamiento de la respuesta | Las reglas de red deben permitir el tráfico de las sondas |
| Capacidad manual | La demanda es estable y se fija deliberadamente | Los operadores gestionan los cambios de escala y la capacidad adicional |
| Escalado automático | La demanda varía y se requiere elasticidad acotada | El espacio de la subred y los límites de escala siguen restringiendo el crecimiento |

## Cómo funciona en la práctica

El portal usa `portal.fabrikam.example` para el sitio de clientes y `api.fabrikam.example` para las reclamaciones. Ambos resuelven a un frontend público, pero el equipo elige listeners basados en host porque los certificados y el comportamiento de las solicitudes son distintos. El listener del portal enruta `/claims/*` a `pool-claims`; las demás rutas del portal van a `pool-web`. El nombre de host de la API usa un listener independiente y una regla básica hacia `pool-claims`.

El servicio de reclamaciones escucha en HTTPS 443 y requiere el nombre de host original. La configuración del back-end usa HTTPS y establece el comportamiento correcto del host. El equipo instala la cadena de certificados que espera el back-end y comprueba que la puerta de enlace pueda resolver los destinos del grupo. Una sonda personalizada solicita `/ready` con el nombre de host de reclamaciones. Solo acepta el intervalo de respuestas saludables documentado para el servicio, y las reglas de la subred del back-end permiten el tráfico desde la subred de Application Gateway.

El modelo de configuración tiene este aspecto:

```text
frontend:      IP pública, TCP 443
listener:      HTTPS, host api.fabrikam.example, certificado api-cert
rule:          basic, listener api-listener
backend pool:  pool-claims, instancias del servicio de reclamaciones
backend:       HTTPS 443, host api.fabrikam.example
probe:         HTTPS /ready, host api.fabrikam.example
```

Este es un diagrama de revisión, no una transcripción de CLI lista para implementar. Antes de cambiar la puerta de enlace activa, el ingeniero confirma el nombre de host del listener, el puerto de frontend, el vínculo del certificado, el protocolo del back-end, el host de la sonda y los miembros del grupo en el portal o en la plantilla de implementación. Realiza pruebas desde un cliente externo e inspecciona el estado del back-end en la vista de supervisión de la puerta de enlace. Un error de negociación TLS apunta a la configuración del certificado o del protocolo del listener. Si el listener está en buen estado, pero todos los back-ends están en mal estado, revisa la ruta, el host, el puerto, el certificado, la resolución de nombres o el acceso de red de la sonda.

El nivel web tiene una demanda predecible entre semana, mientras que el tráfico de reclamaciones alcanza picos pronunciados después de fenómenos meteorológicos importantes. El equipo elige el escalado automático dentro de unos valores mínimo y máximo revisados, en vez de asignar un número fijo según el promedio. Reserva capacidad de subred para la huella máxima de la puerta de enlace y comprueba que el back-end pueda escalar a un ritmo compatible. Una prueba de carga valida la ruta completa y registra la latencia, el número de back-ends en buen estado y el comportamiento del escalado.

Para la implementación, el equipo agrega un listener y una regla nuevos en paralelo con la ruta existente. Cuando el nuevo nombre de host supera las comprobaciones del certificado y del estado, se cambia DNS durante la ventana aprobada. Para revertir el cambio, se devuelve DNS al punto de conexión existente y se elimina la regla nueva solo después de revisar las conexiones y los registros. Durante el cambio se evita modificar la configuración del back-end compartida por las reglas antiguas y nuevas, porque podría alterar ambas rutas.

:::predict Un nuevo servicio de escucha `api.fabrikam.example` tiene un certificado válido y acepta HTTPS externo, pero el backend de reclamos aparece como no disponible mientras su máquina virtual está encendida. ¿Qué parámetros debería comparar el ingeniero antes de ampliar la puerta de enlace?
Compare el protocolo, el puerto, el nombre de host, la ruta y la respuesta esperada en la configuración del backend y el sondeo personalizado; después, confirme la resolución de nombres y el acceso de red desde la subred de Application Gateway. El backend escucha por HTTPS en 443 y requiere el nombre de host de la API, así que un sondeo con un host predeterminado o una ruta raíz que no corresponde puede fallar aunque el proceso esté en ejecución. Compruebe el certificado del backend y la respuesta del servicio en `/ready`, además de las reglas de subred que permiten el tráfico del sondeo. Ampliar la capacidad de la puerta de enlace agrega recursos, pero no corrige un host, certificado o prueba de disponibilidad que no coincida. Después de corregir la discrepancia concreta, verifique el estado del backend y una solicitud real a través del servicio de escucha antes de ajustar los límites de capacidad.
:::

:::warning Errores comunes
- Usar Load Balancer cuando el requisito depende del host HTTP o de la ruta URL.
- Crear un listener sin comprobar que DNS y el nombre de host del certificado coincidan.
- Suponer que un miembro del grupo de back-end está en buen estado porque su máquina virtual está en ejecución.
- Sondear la página raíz cuando el back-end requiere un encabezado de host o una ruta de preparación.
- Permitir que un patrón de ruta general oculte una ruta de aplicación más específica.
- Habilitar el escalado automático sin suficiente espacio de direcciones en la subred o capacidad en el back-end.
:::

:::exam-lens Enfoque del examen
- Sigue la relación entre el frontend, el listener, la regla de enrutamiento, la configuración del back-end, el grupo y la sonda.
- Elige entre listeners básicos y de varios sitios, y entre enrutamiento básico y basado en rutas.
- Diagnostica los back-ends en mal estado comprobando el protocolo, el host, el puerto y la ruta de la sonda, además del acceso de red.
- Compara el número manual de instancias con el escalado automático teniendo en cuenta las restricciones de capacidad y de la subred.
- Distingue las responsabilidades regionales de Application Gateway de la selección global del tráfico.
:::

## Resumen

- Application Gateway enruta solicitudes HTTP y HTTPS mediante listeners y reglas de enrutamiento.
- Un listener coincide con el tráfico de frontend, mientras que una regla selecciona el comportamiento del back-end.
- Las reglas basadas en rutas seleccionan grupos según la ruta URL, no según la cadena de consulta.
- La configuración del back-end y las sondas deben reflejar cómo responde realmente la aplicación.
- Tanto las opciones manuales como las de escalado automático requieren planificación de capacidad adicional y de la subred.
- Soluciona los problemas de la cadena de solicitud componente por componente.
