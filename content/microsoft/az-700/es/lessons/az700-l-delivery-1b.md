---
id: az700-l-delivery-1b
exam: az-700
lang: es
title: Use Traffic Manager y Gateway Load Balancer para rutas de entrega distintas
summary: Elige la selección de endpoints mediante DNS para aplicaciones globales y
  el encadenamiento transparente de dispositivos para la inspección en línea; después,
  planifica el comportamiento de estado y conmutación por error.
---

## Escenario

Una empresa de medios opera dos plataformas web regionales y quiere realizar una migración controlada desde su centro de datos a Azure. Por separado, su equipo de seguridad debe inspeccionar el tráfico dirigido a una aplicación pública mediante un dispositivo de firewall de un proveedor, sin cambiar las rutas de la aplicación. Estas solicitudes parecen de equilibrio de carga, pero requieren dos mecanismos distintos: selección de respuestas DNS y encadenamiento transparente de dispositivos de red.

## Lo que necesitas saber

### Traffic Manager devuelve respuestas DNS

Azure Traffic Manager es un servicio de distribución de tráfico basado en DNS. Un cliente resuelve el nombre de un perfil y la respuesta DNS identifica un endpoint. Traffic Manager no se encuentra en la ruta de los paquetes ni actúa como proxy de la sesión HTTP o TCP posterior. Una vez que el cliente obtiene la dirección del endpoint, se conecta directamente a ese servicio. Esta distinción es importante para los endpoints privados, TLS, el almacenamiento en caché y las expectativas de conmutación por error. Una decisión DNS puede influir en una conexión nueva, pero no puede trasladar una sesión TCP establecida a otra región.

Un perfil usa un método de enrutamiento a la vez. El método de prioridad devuelve el endpoint saludable con mayor prioridad, por lo que es adecuado para la conmutación por error activa-pasiva. La selección ponderada devuelve endpoints según los pesos configurados y admite implementaciones graduales o el desplazamiento del tráfico. El método de rendimiento elige un endpoint según la ubicación de la consulta DNS y las regiones de Azure configuradas. El método geográfico asigna las ubicaciones de las consultas a endpoints para cumplir requisitos de localización o residencia de datos. El método multivalor devuelve varios endpoints IP saludables, mientras que el método de subred asigna rangos de IP de origen a endpoints seleccionados. Los perfiles anidados pueden combinar métodos cuando un solo método no es suficiente.

El almacenamiento en caché de DNS influye en la distribución observada. Los solucionadores recursivos y los dispositivos cliente almacenan las respuestas en caché según el comportamiento del TTL de DNS. Un perfil ponderado no significa que cada solicitud HTTP se seleccione de forma independiente. Por lo tanto, una población pequeña detrás de un único solucionador recursivo puede observar una distribución distinta de los pesos configurados. Planifica las mediciones según las respuestas DNS y el comportamiento real de los clientes, y evita prometer un porcentaje preciso de solicitudes cuando las cachés y las conexiones de larga duración afectan los resultados.

La supervisión de endpoints comprueba un protocolo y un puerto configurados y, para HTTP o HTTPS, una ruta. Un endpoint degradado se excluye de las respuestas y se devuelve una alternativa disponible según el método del perfil. La supervisión HTTPS comprueba que haya un certificado, pero no valida su cadena de confianza ni el nombre de host. Que una prueba de estado se complete correctamente no demuestra que todo el flujo de trabajo del usuario funcione. Elige un endpoint ligero que represente la disponibilidad del servicio y asegúrate de que las reglas del firewall permitan el origen de la supervisión.

### Gateway Load Balancer encadena dispositivos

Gateway Load Balancer integra dispositivos de red virtual (NVA) de terceros compatibles en una ruta de tráfico. Entre las funciones habituales están la inspección de firewall, la prevención de intrusiones, el análisis de paquetes y la duplicación del tráfico. El recurso consumidor hace referencia a un frontend de Gateway Load Balancer. Ese encadenamiento envía el tráfico a través de la capa de dispositivos sin exigir que los equipos de aplicaciones agreguen una ruta definida por el usuario para el propio Gateway Load Balancer.

El servicio conserva la simetría de los flujos al mantener cada flujo asociado a una instancia específica del dispositivo. Esto es importante porque muchos firewalls con estado esperan que ambas direcciones de una conversación pasen por la misma instancia. Gateway Load Balancer usa encapsulación VXLAN entre el servicio y el grupo de dispositivos. La NVA debe estar diseñada para las interfaces de túnel y el comportamiento de tráfico admitido. El encadenamiento no es simplemente otra regla de equilibrio de carga de frontend, y por sí mismo no inspecciona el contenido de la aplicación. La NVA seleccionada proporciona la función de inspección.

Gateway Load Balancer es diferente de un Load Balancer regional o entre regiones. Su función es insertar servicios de NVA. También es diferente de Application Gateway, que es un proxy inverso compatible con HTTP que puede enrutar por host o ruta. No elijas Gateway Load Balancer para distribuir una carga de trabajo web entre regiones ni Traffic Manager para obligar a que cada paquete pase por un dispositivo transparente en línea.

### Comparación de los servicios

| Necesidad | Servicio | Punto de decisión |
| --- | --- | --- |
| Seleccionar un endpoint regional para un cliente DNS | Traffic Manager | Método de enrutamiento y estado del endpoint |
| Distribuir flujos TCP o UDP entre backends regionales | Load Balancer | Frontend, regla, grupo y prueba |
| Insertar en línea una NVA de terceros compatible | Gateway Load Balancer | Encadenamiento del consumidor y compatibilidad del dispositivo con el túnel |
| Enrutar HTTPS por nombre de host o ruta URL | Application Gateway | Listener y regla de enrutamiento de solicitudes |
| Trasladar a usuarios nuevos durante una interrupción regional | Traffic Manager o LB entre regiones | Selección DNS frente a frontend global de capa 4 |

## Cómo funciona en la práctica

La empresa tiene `east.contoso.example` y `west.contoso.example` como endpoints web públicos. Durante la migración, quiere que el 10 por ciento de las respuestas DNS dirija a los usuarios al endpoint de Azure y el resto al centro de datos existente. El operador crea un perfil ponderado con ambos endpoints habilitados y verificados, asigna pesos que representan la preferencia de respuesta prevista y configura las comprobaciones de estado en una ruta de disponibilidad estable. Después, el equipo compara las respuestas DNS reales de varios solucionadores recursivos antes de aumentar la proporción de Azure.

Para el mantenimiento planificado, el equipo puede usar un perfil de prioridad. El endpoint de producción recibe la prioridad más alta y el de respaldo, la prioridad siguiente. Se habilita la supervisión de endpoints para que las consultas DNS nuevas no reciban un endpoint principal degradado. El plan de cambios tiene en cuenta las respuestas almacenadas en caché: es posible que los usuarios sigan conectándose a un endpoint devuelto previamente hasta que su solucionador actualice el registro. Reducir un TTL puede ayudar en transiciones futuras, pero el cambio debe hacerse con suficiente antelación para que caduquen los valores ya almacenados en caché.

El equipo de la plataforma de seguridad implementa un conjunto de escalado de NVA y un Gateway Load Balancer. El frontend de la aplicación pública se configura para encadenarse al frontend de Gateway Load Balancer. El equipo de dispositivos valida que las instancias gestionen el tráfico encapsulado requerido, conserven la información de origen prevista y dirijan ambas direcciones a través de la misma instancia del dispositivo. Una prueba controlada envía un flujo conocido, confirma la inspección en la telemetría del dispositivo y verifica que la respuesta de la aplicación vuelva por la ruta simétrica.

La transferencia operativa identifica quién es responsable de cada señal de estado. El propietario de la aplicación mantiene el endpoint de disponibilidad. El equipo de red controla la configuración del perfil DNS y la supervisión de endpoints. El equipo de seguridad gestiona la capacidad de los dispositivos, las actualizaciones de firmas y las decisiones de política de continuar o bloquear el tráfico ante un fallo en el producto del proveedor. Estos límites evitan que una comprobación de estado DNS se confunda con una prueba de que el firewall en línea funciona correctamente.

## Errores habituales

- Tratar Traffic Manager como un proxy inverso. Devuelve respuestas DNS; los clientes se conectan directamente a los endpoints.
- Esperar que el enrutamiento ponderado controle cada solicitud. El almacenamiento en caché de DNS y las sesiones persistentes afectan las proporciones observadas.
- Usar la supervisión HTTPS para validar certificados. Microsoft indica que la prueba comprueba la presencia del certificado, no su validez.
- Suponer que la conmutación por error de DNS traslada las conexiones activas. Afecta la selección del endpoint en consultas DNS y conexiones posteriores.
- Elegir Gateway Load Balancer para la distribución regional genérica en lugar de la inserción transparente de una NVA.
- Enrutar una dirección alrededor de un dispositivo con estado. Valida el manejo simétrico de los flujos y el estado del dispositivo antes de encadenarlo en producción.

## Enfoque del examen

- Distingue la selección de endpoints basada en DNS del proxy de paquetes y de la distribución de capa 4.
- Relaciona el enrutamiento de prioridad, ponderado, de rendimiento, geográfico, multivalor y de subred con los requisitos.
- Ten en cuenta la supervisión de endpoints y el almacenamiento en caché de DNS al describir la conmutación por error.
- Identifica Gateway Load Balancer como un servicio de inserción transparente para NVA de terceros.
- Reconoce las consideraciones de simetría de los dispositivos y del túnel VXLAN en un diseño con Gateway Load Balancer.

## Resumen

- Traffic Manager elige qué endpoint aparece en las respuestas DNS.
- Un perfil tiene un método de enrutamiento, y los perfiles anidados permiten combinar comportamientos.
- La supervisión del estado y el almacenamiento en caché de DNS determinan los tiempos de conmutación por error y la distribución observada.
- Gateway Load Balancer encadena dispositivos compatibles en la ruta del tráfico.
- La inspección con estado requiere flujos simétricos y una configuración del túnel que tenga en cuenta el dispositivo.
- Elige el servicio según el punto donde se toma la decisión: DNS, capa 4, HTTP o la ruta de un dispositivo en línea.
