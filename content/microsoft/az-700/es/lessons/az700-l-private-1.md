---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: es
title: Publicar un servicio con Azure Private Link service
summary: Crea un servicio Private Link del lado del proveedor detrás de un Standard Load Balancer, administra las aprobaciones y planifica la
  conexión del punto de conexión del consumidor.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Una plataforma financiera expone una API de informes que utilizan aplicaciones de varias suscripciones de Azure. El equipo del servicio publica actualmente un punto de conexión público y comparte claves de acceso con cada consumidor. Seguridad quiere que cada consumidor se conecte a través de su propia red virtual y que el proveedor apruebe cada conexión. Tu responsabilidad es diseñar el lado del proveedor con Azure Private Link service y explicar el flujo de trabajo del punto de conexión privado del consumidor.
:::

## Lo que necesitas saber

### Roles del consumidor y del proveedor

Azure Private Link proporciona conectividad privada entre una red virtual del consumidor y un servicio compatible. Un punto de conexión privado es una interfaz de red en la red virtual del consumidor con una dirección IP privada. Representa el servicio para los clientes de esa red. El consumidor inicia la conexión. El proveedor no recibe una ruta general hacia la red del consumidor, y la conexión es unidireccional, del consumidor hacia el servicio.

Para los servicios de la plataforma Azure, el consumidor selecciona un recurso compatible y un subrecurso de destino al crear el punto de conexión. Para un servicio propiedad de tu organización o de un socio, el proveedor puede publicar un Private Link service detrás de un Standard Load Balancer. Los consumidores crean puntos de conexión privados mediante el ID del recurso del servicio o su alias. Este modelo permite que redes de consumidores independientes accedan al proveedor sin emparejar cada VNet de consumidor ni exponer la aplicación como un servicio público.

Un Private Link service no es el mismo recurso que un punto de conexión privado. El proveedor crea el servicio y controla la aceptación de conexiones. El consumidor crea el punto de conexión y controla su ubicación en la subred local y la integración con DNS. Mantén separadas estas responsabilidades en los diagramas y procedimientos operativos. El proveedor debe compartir el alias o el URI del recurso por un canal externo y definir quién puede aprobar las solicitudes. El consumidor debe confirmar que el destino es legítimo antes de solicitar acceso.

### Crear el servicio del proveedor

La arquitectura estándar del proveedor coloca la aplicación detrás de un Azure Standard Load Balancer. El Private Link service hace referencia a una configuración de IP de frontend de ese balanceador y usa una configuración de IP NAT de una subred del proveedor. Para el servicio, el tráfico del consumidor parece provenir del grupo de direcciones NAT. Por lo tanto, la aplicación debe tratar esas direcciones de origen como la ruta de Private Link service y no suponer que la dirección original del cliente es visible en el backend.

Planifica la capacidad de la subred NAT y la asignación de direcciones antes de crear el servicio. Microsoft recomienda disponer de al menos ocho direcciones IP NAT en la subred para una implementación estándar. Las direcciones NAT no son las direcciones de los puntos de conexión del consumidor. Se usan en el lado del proveedor para el tráfico traducido. Evita solaparlas o reutilizarlas sin cuidado en diseños no relacionados. Si el servicio se implementa en varias configuraciones de frontend o tiene un volumen alto de conexiones, evalúa los requisitos documentados de escalado y subred para la topología real.

Después de crear el servicio, Azure genera un alias único a nivel global. Comparte ese alias o el URI del recurso con los consumidores autorizados. Configura cuidadosamente la visibilidad y los permisos de aprobación automática. Un servicio puede permitir que suscripciones específicas lo vean o lo soliciten, mientras que la aprobación determina si una conexión solicitada pasa a estar disponible. La aprobación manual es valiosa cuando cada inquilino requiere una revisión. La aprobación automática puede reducir el trabajo operativo para un conjunto de suscripciones de confianza, pero debe limitarse a las identidades previstas.

El proveedor puede inspeccionar las conexiones de puntos de conexión privados entrantes y aprobarlas o rechazarlas. Un punto de conexión en estado pendiente o rechazado no puede transportar tráfico de la aplicación. La aprobación no equivale a la autorización de la aplicación. Una vez conectado, la aplicación sigue necesitando sus propias comprobaciones de identidad, tokens, certificados u otros controles. La ubicación en una red privada no demuestra que un solicitante deba acceder a datos financieros.

### Planificar el punto de conexión del consumidor

Antes de la implementación, selecciona la VNet y la subred donde residirá la interfaz de red del punto de conexión. El punto de conexión debe estar en la misma región y suscripción que su VNet. Comprueba las directivas de la subred y la capacidad de direcciones. Cada punto de conexión consume una dirección privada de esa subred durante todo su ciclo de vida. El servicio de destino puede exponer varios subrecursos, como el punto de conexión de un servicio de almacenamiento concreto. Si seleccionas el subrecurso equivocado, puedes crear una interfaz de red válida que no llegue al componente de aplicación previsto.

El consumidor proporciona un ID de recurso o alias, un subrecurso de destino, un método de conexión y un mensaje opcional para la solicitud. Si el consumidor no tiene permisos para aprobar la conexión en el lado del proveedor, usa el flujo de aprobación manual e incluye en el mensaje una referencia al entorno, la carga de trabajo y el contacto. Comprueba el estado de conexión resultante. Solo se puede enviar tráfico por una conexión aprobada.

Se puede acceder a un punto de conexión privado desde su VNet, desde VNets emparejadas de forma adecuada y desde entornos locales conectados mediante VPN o ExpressRoute. Tanto el enrutamiento de red como DNS deben funcionar. Una dirección privada por sí sola no garantiza que el cliente resuelva el nombre de host del servicio a esa dirección. La configuración de DNS se explica en la lección complementaria, pero debe formar parte del diseño del punto de conexión desde el principio.

### Comparar los patrones de service endpoint y Private Link service

| Diseño | Configuración del proveedor | Configuración del consumidor | Resultado de red |
| --- | --- | --- | --- |
| Acceso privado a Azure PaaS | Recurso de Azure compatible | Punto de conexión privado al recurso y al subrecurso | Interfaz con IP privada en la VNet del consumidor |
| Servicio compartido de la organización | Standard Load Balancer y Private Link service | Punto de conexión privado mediante alias o ID de recurso | Ruta privada del consumidor al servicio del proveedor |
| Service endpoint | Service endpoint habilitado en la subred y firewall del servicio actualizado | Sin NIC de punto de conexión ni aprobación del proveedor | La identidad de la VNet llega al punto de conexión público del servicio a través de la red de Azure |
| Emparejamiento de VNet | Espacios de direcciones de las VNet y directivas de emparejamiento | Relación de emparejamiento en ambas redes | Alcance de red entre las VNet emparejadas |

Usa Private Link service cuando un proveedor necesite exponer de forma privada su propio servicio a muchas VNet de consumidores con conexiones independientes. Usa service endpoints cuando el requisito sea acceder a un servicio de Azure compatible, controlado mediante la identidad de la subred, y no requiera un punto de conexión con IP privada. Usa el emparejamiento cuando se necesite conectividad entre redes y se pretenda permitir un acceso enrutado amplio. Estos patrones resuelven problemas distintos de confianza y enrutamiento.

## Cómo funciona en la práctica

El proveedor financiero tiene `vnet-provider` y una aplicación detrás de Standard Load Balancer `slb-reporting`. La aplicación escucha en el puerto de backend del balanceador. El proveedor crea un Private Link service usando el frontend previsto del balanceador y una subred NAT dedicada. El equipo asigna suficientes direcciones NAT, confirma que no se solapan con las rutas del proveedor y configura el servicio para exigir aprobación manual de los nuevos inquilinos.

El propietario del servicio copia el alias generado en el ticket de incorporación del consumidor. El ingeniero del consumidor verifica el alias por el canal aprobado por el proveedor, crea un punto de conexión privado en `vnet-finance-app`, selecciona el subrecurso de destino documentado y proporciona un mensaje de solicitud como `finance-prod reporting API change 1842`. El proveedor comprueba la suscripción, el solicitante y el entorno previsto antes de aprobar. Ambos equipos esperan a que el estado de conexión pase a aprobado y termine el aprovisionamiento del punto de conexión.

El proveedor valida el estado del backend y la autorización de la aplicación. El consumidor valida la resolución de nombres y abre la API usando su nombre de host de servicio habitual. No sustituye el nombre de host por una IP codificada de forma fija, porque eso evitaría la conmutación por error basada en DNS y el comportamiento del nombre del certificado. La prueba del consumidor debe originarse en la VNet o en una red conectada que pueda enrutar al punto de conexión privado.

Un registro de aceptación adecuado contiene el ID del recurso del punto de conexión, el recurso de destino, el subrecurso, la IP privada, el resultado de DNS, el estado de aprobación, el rango NAT del proveedor y una solicitud autenticada correcta a la aplicación. También contiene una prueba negativa que demuestra que un punto de conexión sin aprobar no puede conectarse. El proveedor supervisa las solicitudes de conexión y rechaza las obsoletas o no reconocidas. Cuando se retira a un consumidor, ambos equipos coordinan la eliminación del punto de conexión y la limpieza de la conexión.

Un esquema de red sencillo es:

```text
Aplicación consumidora -> IP del punto de conexión privado del consumidor -> infraestructura de Private Link
             -> IP NAT del proveedor -> Standard Load Balancer -> instancias del servicio
```

Las flechas indican la dirección de la conexión. No significan que el proveedor pueda iniciar una sesión en la VNet del consumidor. Si un revisor de seguridad solicita la dirección de origen original del consumidor en el backend, explica el comportamiento NAT del lado del proveedor y usa la identidad de la aplicación u otra señal de identidad del cliente compatible para atribuir la solicitud.

:::predict Un punto de conexión privado de consumidor tiene una IP privada y el cliente resuelve el nombre del servicio a esa dirección, pero el estado de conexión del proveedor sigue siendo Pending. ¿Debería el equipo de aplicaciones empezar por solucionar problemas del agente de escucha del servicio?
Primero, verifiquen conjuntamente los dos responsables la aprobación del proveedor y el aprovisionamiento del punto de conexión. Una aprobación pendiente significa que la conexión aún no se puede usar, aunque el consumidor tenga una interfaz de red y una respuesta DNS. Confirmen el recurso solicitado, la suscripción y el entorno previsto mediante el canal aprobado. Tras la aprobación, prueben la solicitud autenticada de la aplicación y conserven el estado de conexión como evidencia de aceptación.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "Verificar la aprobación del proveedor y la autorización del consumidor",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El punto de conexión del consumidor tiene una IP privada y DNS la resuelve, pero la conexión del proveedor está Pending. ¿Qué deben verificar primero los responsables de la incorporación?",
      "choices": [
        {
          "label": "Confirmen con el proveedor el recurso de destino y la suscripción, obtengan la aprobación y esperen a que la conexión quede aprovisionada.",
          "verdict": "best",
          "outcome": "La conexión pasa por el límite de aprobación previsto por el proveedor antes de que comiencen las pruebas de la aplicación.",
          "explain": "El proveedor controla la publicación del servicio y la aceptación de conexiones. Una interfaz de red del consumidor y una respuesta DNS no demuestran que la conexión al servicio se pueda usar.",
          "next": "second"
        },
        {
          "label": "Sustituir el punto de conexión por una ruta pública para que la aplicación pueda acceder al servicio de inmediato.",
          "verdict": "avoid",
          "outcome": "El consumidor elude la conexión privada prevista al servicio mientras la solicitud al proveedor sigue sin resolverse.",
          "explain": "Una solicitud pendiente no equivale a una conexión aprobada. Confirmen el recurso de destino y quién hizo la solicitud mediante el canal aprobado. Después, esperen la aprobación del proveedor y el aprovisionamiento."
        }
      ]
    },
    "second": {
      "prompt": "La conexión está Approved y la solicitud de la API llega al servicio, que devuelve un error de autorización. ¿Qué deberían comprobar a continuación ambos equipos?",
      "choices": [
        {
          "label": "Aprobar todas las solicitudes pendientes de consumidores porque la conectividad mediante IP privada demuestra que los clientes son de confianza.",
          "verdict": "avoid",
          "outcome": "Es posible que consumidores no verificados obtengan una ruta mientras el error de autorización de la aplicación siga sin resolverse.",
          "explain": "La ubicación en la red privada no establece la identidad ni los permisos de quien llama. Aprueben solo la conexión prevista y apliquen por separado la autorización de la aplicación."
        },
        {
          "label": "Revisen la identidad de la aplicación y la decisión de autorización para la solicitud. Mantengan sin cambios la ruta del punto de conexión privado.",
          "verdict": "best",
          "outcome": "Los equipos distinguen la conectividad de red de la decisión de acceso a la aplicación del servicio.",
          "explain": "Private Link proporciona conectividad privada, no autorización de la aplicación. Verifiquen la identidad de quien llama y los permisos del servicio sin ampliar el acceso de red."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Llamar punto de conexión privado al recurso del proveedor. El proveedor publica un Private Link service; el consumidor crea el punto de conexión privado.
- Usar un Basic Load Balancer para la arquitectura estándar de Private Link service. La ruta documentada del servicio requiere Standard Load Balancer.
- Tratar las IP NAT como direcciones de los puntos de conexión del consumidor. Son direcciones de origen traducidas en el lado del proveedor.
- Olvidar que la aprobación pendiente bloquea el tráfico. Comprueba el estado de conexión en ambos lados.
- Suponer que el proveedor puede iniciar conexiones hacia los consumidores. El consumidor inicia la conexión unidireccional.
- Usar la conectividad privada como único control de autorización. Aplica también la identidad de la aplicación y el mínimo privilegio.
:::

:::exam-lens Enfoque del examen
- Distinguir entre el Private Link service del lado del proveedor y el punto de conexión privado del lado del consumidor.
- Identificar el Standard Load Balancer y la subred NAT del proveedor en la arquitectura estándar del servicio.
- Usar el alias o el ID del recurso y el subrecurso de destino correcto para la conexión del consumidor.
- Interpretar los estados de conexión pendiente, aprobada, rechazada y desconectada.
- Elegir entre Private Link service, service endpoint o emparejamiento de VNet según el alcance requerido y el límite de confianza.
:::

## Resumen

- Private Link service permite que un proveedor ofrezca su propio servicio de forma privada a las VNet de los consumidores.
- Una implementación estándar usa Standard Load Balancer y una configuración de IP NAT del lado del proveedor.
- Los consumidores crean puntos de conexión privados e inician conexiones mediante un ID de recurso o un alias.
- El proveedor controla la aprobación de solicitudes, mientras que la aplicación sigue controlando la autorización de usuarios.
- Planifica la capacidad de direcciones, el subrecurso de destino, el enrutamiento y DNS antes de implementar en producción.
