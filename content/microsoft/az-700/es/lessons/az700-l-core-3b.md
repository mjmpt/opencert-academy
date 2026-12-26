---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: es
title: Use Route Server y NAT Gateway para necesidades de red distintas
summary: Intercambie rutas dinámicamente con NVA compatibles y proporcione traducción de origen saliente administrada para subredes seleccionadas.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
Una empresa de medios ejecuta dos dispositivos virtuales de red en una red hub que intercambian rutas con cargas de trabajo de Azure. Se acerca una ventana de mantenimiento y el equipo de redes quiere dejar de mantener rutas estáticas en cada dispositivo. Una subred de aplicación independiente necesita direcciones de origen salientes predecibles para una lista de permitidos de un proveedor. Debe decidir dónde encaja Azure Route Server y si NAT Gateway resuelve el segundo requisito.
:::

## Lo que necesita saber

### Azure Route Server intercambia rutas

Azure Route Server es un servicio administrado que habilita el enrutamiento dinámico entre un dispositivo virtual de red y una red virtual de Azure. Usa el Protocolo de puerta de enlace de frontera (BGP) para intercambiar rutas con dispositivos virtuales de red compatibles. El dispositivo anuncia prefijos a Route Server, y Route Server puede anunciar las rutas de la red virtual de Azure al dispositivo. Esto reduce la necesidad de mantener manualmente listas de rutas en el dispositivo cuando cambian los prefijos de las redes conectadas.

Route Server es un servicio de intercambio de rutas del plano de control. No inspecciona paquetes, filtra tráfico, proporciona traducción para la salida a Internet ni reemplaza un firewall. El NVA sigue siendo responsable del reenvío y de las políticas de seguridad. Una ruta aprendida mediante BGP puede influir en el conjunto de rutas, pero el plano de datos sigue necesitando un siguiente salto válido, reenvío en el dispositivo y una selección de rutas compatible en la subred.

Un diseño habitual coloca Route Server y los NVA en una VNet hub. El dispositivo establece una relación de emparejamiento con Route Server mediante BGP. El diseño debe tener en cuenta la configuración de BGP compatible con el proveedor del dispositivo y los requisitos de implementación de Azure Route Server. La implementación requiere una subred dedicada llamada AzureRouteServerSubnet, con el tamaño de dirección y las restricciones de servicio requeridos. No coloque cargas de trabajo ajenas en esa subred. Confirme los requisitos de implementación actuales antes de asignar el rango del hub.

Route Server es útil cuando un NVA debe aprender dinámicamente las rutas de una VNet de Azure o cuando Azure debe aprender las rutas anunciadas por el NVA. No es automáticamente necesario en todos los diseños de hub y spokes. Una topología pequeña y fija puede ser más sencilla con UDR. Una topología dinámica con prefijos o dispositivos que cambian puede beneficiarse del intercambio de rutas, siempre que el NVA admita el comportamiento BGP requerido.

### NAT Gateway proporciona traducción de origen saliente

Azure NAT Gateway es un servicio administrado de conectividad saliente para una subred. Proporciona traducción de direcciones de red de origen para los flujos salientes y utiliza direcciones IP públicas asociadas o un prefijo de IP pública como dirección de origen externa. Esto resulta útil cuando un servicio externo requiere un conjunto estable de direcciones de origen para incluirlas en una lista de permitidos. La asociación con la subred determina qué tráfico de las cargas de trabajo usa NAT Gateway.

NAT Gateway no acepta conexiones entrantes no solicitadas. No es un equilibrador de carga, un firewall de entrada ni un sustituto de una puerta de enlace VPN. Tampoco selecciona rutas arbitrarias a través de un NVA. El enrutamiento y la traducción saliente son decisiones relacionadas, pero distintas: una ruta determina el siguiente salto, mientras que NAT Gateway proporciona traducción saliente para el tráfico compatible de su subred asociada.

Un NAT Gateway puede usar varias direcciones IP públicas o un prefijo para proporcionar capacidad de SNAT saliente. Esto hace explícito el conjunto de direcciones de origen externas, pero la entidad asociada debe incluir todas las direcciones asignadas en su lista de permitidos. Si la estabilidad de las direcciones es importante, evite depender de una dirección que el equipo pueda desvincular posteriormente. Documente la propiedad y actualice las listas de permitidos de los asociados antes de cambiar los recursos de IP pública asociados.

Cuando una subred tiene varios mecanismos de salida, determine cuál rige el flujo. Azure documenta NAT Gateway como el método de salida preferido cuando está asociado a una subred. No deduzca la ruta efectiva solo a partir de un diagrama. Compruebe las tablas de rutas, las asociaciones de subred, los requisitos del firewall y la dirección de origen que observa el destino. Si la política requiere inspección centralizada, envíe el tráfico a través de la arquitectura de firewall prevista y verifique si NAT Gateway pertenece a la subred de la carga de trabajo o a otro punto de salida.

### Elija según el problema de reenvío

Route Server aborda el intercambio dinámico de rutas entre Azure y un NVA. NAT Gateway aborda la traducción de origen saliente y el SNAT escalable. Un firewall aborda la inspección y el filtrado de políticas. Una puerta de enlace VPN o ExpressRoute proporciona conectividad privada con redes externas. Estos servicios pueden coexistir, pero no se debe elegir ninguno solo porque el requisito mencione la palabra red.

| Requisito | Servicio o característica adecuada | Lo que no hace |
| --- | --- | --- |
| Intercambiar rutas dinámicamente con un NVA | Azure Route Server con BGP | No inspecciona paquetes ni traduce direcciones de origen |
| Proporcionar a una subred direcciones de origen públicas salientes predecibles | NAT Gateway con recursos de IP pública | No acepta nuevos flujos entrantes ni filtra el tráfico de aplicaciones |
| Inspeccionar y permitir o denegar tráfico | Firewall o NVA configurado | No anuncia automáticamente todas las rutas sin configuración de enrutamiento |
| Acceder de forma privada a una red de sitio | Puerta de enlace VPN o ExpressRoute | No proporciona un grupo general de SNAT saliente para el acceso a Internet |

## Cómo funciona en la práctica

La empresa de medios usa 10.50.0.0/16 para sus redes hub y de cargas de trabajo. El proveedor del NVA admite BGP y anuncia una ruta resumida de la sucursal. Los ingenieros implementan Route Server en la subred dedicada de Route Server del hub, configuran el par BGP del dispositivo y verifican que los prefijos esperados de Azure y de la sucursal aparezcan en ambos extremos. Después inspeccionan las rutas efectivas en una NIC de prueba de una carga de trabajo para confirmar qué siguiente salto se selecciona para un destino de la sucursal.

La aplicación saliente tiene un requisito distinto. El proveedor acepta tráfico solo desde una dirección de origen pública aprobada. El equipo crea una IP pública Standard o un prefijo de IP pública, crea un NAT Gateway, asocia el recurso de dirección y asocia NAT Gateway con la subred de la aplicación. Una prueba controlada desde la aplicación confirma la dirección de origen pública que ve el proveedor. Antes de trasladar las cargas de trabajo de producción, el equipo registra ese valor en el ticket de la lista de permitidos.

Un flujo de trabajo de CLI puede crear los recursos de NAT Gateway. Los nombres y la región deben coincidir con el plan de implementación:

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

El ingeniero valida las asociaciones de recursos en el portal y prueba una conexión saliente real. Crear NAT Gateway no demuestra que la subred correcta lo use, que una política de firewall permita la conexión ni que se haya actualizado la lista de permitidos de terceros. Cada aspecto requiere una comprobación de aceptación independiente.

Para Route Server, compruebe el estado del emparejamiento BGP y las rutas anunciadas en el NVA. Después inspeccione las rutas aprendidas por Azure y las rutas efectivas de una VM en la subred prevista. Si la ruta está presente, pero el tráfico falla, compruebe el reenvío del NVA y la política del firewall en lugar de cambiar BGP repetidamente. Si una UDR estática anula la ruta aprendida prevista, revise deliberadamente el diseño de rutas y vuelva a probar la dirección de retorno.

El registro del cambio debe distinguir la evidencia del plano de control de la evidencia del plano de datos. Una sesión BGP en estado establecido demuestra una adyacencia de enrutamiento, no la accesibilidad de la aplicación. Una asociación de NAT Gateway demuestra la configuración de la subred, no que la conexión de una aplicación tenga éxito. Durante la ventana de cambio, capture los resultados de rutas, los registros del dispositivo y la dirección de salida observada para que exista una referencia clara para la reversión.

:::predict Dos NVA del hub intercambian rutas BGP con Azure, y una subred de cargas de trabajo necesita una dirección de salida estable para la lista de acceso de un proveedor. ¿Qué servicios cubren estos requisitos distintos?

Use Azure Route Server para intercambiar rutas dinámicamente con las NVA compatibles con BGP y después verifique las rutas aprendidas y efectivas. Use una NAT Gateway con el recurso de IP pública aprobado para la dirección de origen de salida de la subred de cargas de trabajo. Route Server no es un dispositivo de reenvío de paquetes, y NAT Gateway no proporciona conectividad entrante ni sustituye las directivas del firewall.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "Adecuar el intercambio de rutas y la identidad de salida a la necesidad",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "La NVA del hub admite BGP y el equipo quiere dejar de mantener rutas estáticas en cada dispositivo. ¿Qué debería evaluar?",
      "choices": [
        {
          "label": "Implemente Azure Route Server en su subred dedicada, configure el par BGP y verifique los prefijos anunciados y aprendidos.",
          "verdict": "best",
          "outcome": "El intercambio de rutas se puede revisar con la evidencia tanto del dispositivo como de Azure.",
          "explain": "Route Server intercambia rutas; la NVA sigue reenviando paquetes y aplicando su propia directiva.",
          "next": "egress"
        },
        {
          "label": "Use NAT Gateway para distribuir las rutas BGP de la NVA a las cargas de trabajo de Azure.",
          "verdict": "avoid",
          "outcome": "El requisito de intercambio de rutas sigue sin resolverse.",
          "explain": "NAT Gateway proporciona traducción de origen para el tráfico saliente y no es un servicio de intercambio de rutas BGP."
        }
      ]
    },
    "egress": {
      "prompt": "Otra subred necesita una dirección de origen pública predecible para la lista de acceso de un proveedor. ¿Qué configuración debería validar el responsable?",
      "choices": [
        {
          "label": "Asocie una NAT Gateway y su IP pública o prefijo Standard aprobado a la subred de la aplicación y confirme la dirección de salida observada.",
          "verdict": "best",
          "outcome": "El proveedor puede incluir en su lista de acceso la dirección de origen que realmente usa la subred.",
          "explain": "La asociación del recurso y una comprobación controlada de salida verifican la identidad de salida configurada."
        },
        {
          "label": "Confiar en Route Server para que la dirección de origen de salida de la subred sea estable.",
          "verdict": "avoid",
          "outcome": "El intercambio de rutas por sí solo no satisface el requisito de dirección de salida.",
          "explain": "Route Server intercambia rutas; no proporciona traducción de origen NAT."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- Tratar Route Server como un dispositivo de reenvío de paquetes. El NVA sigue reenviando el tráfico y aplicando sus propias políticas.
- Implementar Route Server sin comprobar los requisitos de su subred dedicada. Reserve el espacio de direcciones adecuado antes de que el hub se sature.
- Elegir Route Server para un conjunto pequeño y estático de rutas que las UDR pueden administrar con claridad. Adapte el servicio a los cambios de rutas y a la responsabilidad operativa.
- Esperar que NAT Gateway proporcione conectividad entrante. Se usa para flujos salientes y traducción de origen.
- Suponer que NAT Gateway reemplaza un firewall o fuerza el tráfico a pasar por una inspección. Confirme por separado la ruta seleccionada y el recorrido de las políticas.
- Actualizar la lista de permitidos de un asociado con una sola dirección cuando NAT Gateway puede usar un conjunto de direcciones. Coordine todas las direcciones públicas asociadas.
:::

:::exam-lens Enfoque del examen
- Identifique el intercambio de rutas BGP entre un NVA y Azure como el caso de uso de Route Server.
- Distinga el intercambio dinámico de rutas de la inspección y el reenvío de paquetes.
- Seleccione NAT Gateway cuando una subred necesite conectividad saliente administrada y direcciones de origen públicas conocidas.
- Descarte NAT Gateway para el acceso entrante no solicitado o el filtrado del firewall.
- Verifique por separado el aprendizaje de rutas, las rutas efectivas, la asociación de subred y la ruta de retorno.
:::

## Resumen

- Route Server intercambia rutas con NVA compatibles mediante BGP.
- El NVA sigue reenviando paquetes y aplicando sus propias políticas.
- NAT Gateway proporciona traducción de origen saliente administrada para una subred asociada.
- NAT Gateway no proporciona acceso entrante ni reemplaza los controles de inspección.
- Valide por separado la configuración del plano de control y el comportamiento del tráfico real.
