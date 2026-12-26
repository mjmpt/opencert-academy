---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: es
title: Desplegar y administrar Azure Firewall y los hubs seguros
summary: Selecciona tipos de reglas de Azure Firewall, topologías de implementación y ámbitos de políticas; luego valida el enrutamiento y la
  administración mediante Firewall Manager.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
Una aseguradora regional está migrando una aplicación de reclamaciones a Azure. El área de seguridad exige inspección del tráfico saliente, publicación controlada del tráfico entrante y un modelo de políticas que se pueda revisar de forma centralizada. El equipo de redes tiene una VNet de hub y varios spokes de cargas de trabajo, pero las reglas están repartidas entre distintos dispositivos y es difícil auditar las solicitudes de cambio. Esta lección selecciona un diseño compatible con Azure Firewall y aplica la política en el ámbito adecuado.
:::

## Lo que debes saber

### Función del firewall y rutas del tráfico

Azure Firewall es un servicio de seguridad de red administrado y con estado. Filtra el tráfico según las reglas de red, de aplicación y de inteligencia sobre amenazas configuradas. La inspección con estado significa que se realiza un seguimiento de los paquetes de respuesta de una conexión permitida como parte de ese flujo. No es un firewall de host, y colocarlo en un hub no hace que automáticamente todos los paquetes de los spokes pasen por él. Las rutas deben dirigir al firewall el tráfico previsto, y el firewall debe tener reglas que permitan el flujo.

Separa los requisitos por clases de tráfico antes de elegir las reglas. Las reglas de red comparan condiciones de dirección, protocolo y puerto. Las reglas de aplicación admiten HTTP, HTTPS y otros protocolos de aplicación compatibles para el tráfico saliente, mediante destinos como nombres de dominio completos. Las reglas NAT traducen los destinos entrantes. Estos tipos de reglas responden a preguntas distintas. Una regla de red es adecuada para una dirección privada y un puerto fijos; una regla de aplicación es más clara cuando el requisito especifica un endpoint de servicio aprobado. No uses una regla de red amplia para permitir tráfico solo porque sea rápida de escribir.

Las políticas de Azure Firewall ofrecen un lugar reutilizable para administrar colecciones de reglas y configuraciones. Una política se puede asociar a un firewall y puede heredar de una política principal, lo que permite definir una línea base central y una política regional más específica. Los grupos de colecciones de reglas proporcionan organización administrativa y prioridades. Dentro de una colección, el orden de las reglas y la acción determinan si el tráfico se permite o se deniega. Revisa la política efectiva y su herencia cuando un cambio local parezca no tener efecto. Azure Firewall Manager coordina las políticas y las implementaciones en varios firewalls y hubs virtuales seguros. El firewall realiza la inspección; Manager es el plano de administración para organizar las implementaciones y las políticas.

### Seleccionar la topología de implementación

En un diseño de hub y spoke, normalmente se coloca un firewall en el hub y se dirige el tráfico saliente de los spokes a través de él mediante rutas definidas por el usuario. El hub necesita la subred documentada AzureFirewallSubnet, y su rango de direcciones debe cumplir los requisitos de implementación de la configuración de firewall seleccionada. Mantén las subredes de cargas de trabajo separadas de la subred del firewall. Para ciertas configuraciones de administración puede ser necesaria una subred de administración dedicada. Antes de aprobar un plan de direcciones, valida los requisitos actuales de tamaño y SKU en la página de implementación.

La selección de SKU depende de las capacidades necesarias y del perfil de tráfico. Compara las características disponibles, el comportamiento de escalado, los requisitos de disponibilidad y el modelo operativo con los requisitos del proyecto. No des por sentado que todas las características del firewall están disponibles en todas las SKU, ni que una elección de características se puede cambiar sin consecuencias para la implementación. Consulta la comparación actual de SKU de Microsoft antes de elegir una para producción. Firewall Manager también puede implementar Azure Firewall en un hub de Azure Virtual WAN como hub virtual seguro. Esa arquitectura se administra mediante los flujos de trabajo de Virtual WAN y Manager, no tratando el hub virtual como una subred de VNet convencional.

### Ámbito de las políticas y control operativo

Usa una política principal para los controles que deban aplicarse de forma coherente, como los destinos salientes aprobados o la configuración de inteligencia sobre amenazas. Asocia una política secundaria cuando una región necesite reglas adicionales específicas para sus cargas de trabajo. Documenta quién es responsable de cada grupo de colecciones de reglas, su prioridad y el ticket o servicio que lo justifica. Una política central reduce las desviaciones, pero no sustituye la revisión de rutas, los diagnósticos ni el control de cambios.

Los registros y las métricas del firewall son pruebas operativas importantes. Envía los datos de diagnóstico a un destino compatible, como Log Analytics, cuando la investigación y las alertas lo requieran. Confirma que las categorías de diagnóstico y el destino estén habilitados. Una implementación correcta por sí sola no demuestra que la ruta del tráfico pase por el firewall ni que el equipo de operaciones pueda ver los flujos denegados.

### Comparar opciones comunes

| Requisito | Control adecuado | Motivo |
| --- | --- | --- |
| Permitir que una carga de trabajo de un spoke acceda a un puerto de servicio privado | Regla de red | El destino es una dirección y un puerto de transporte |
| Permitir el tráfico saliente hacia servicios web especificados | Regla de aplicación | La política puede especificar los nombres de las aplicaciones de destino |
| Publicar un servicio mediante la traducción de direcciones entrantes | Regla NAT | Se traduce la dirección o el puerto de destino |
| Aplicar una línea base a varios firewalls administrados | Firewall Policy con Manager | La administración centralizada de políticas permite una administración coherente |
| Inspeccionar tráfico en un hub de Virtual WAN | Implementación de hub virtual seguro | El firewall está integrado con la arquitectura de hub de Virtual WAN |

## Cómo funciona en la práctica

Un ticket de cambio solicita que el spoke de reclamaciones acceda a la API de un proveedor mediante HTTPS y exige que se mantenga una línea base central. Primero, el equipo de redes confirma que la ruta del spoke envía el tráfico predeterminado de Internet al firewall del hub. Luego, crea o selecciona una política, agrega una regla de aplicación con un ámbito limitado, asocia la política y prueba la ruta real.

El siguiente ejemplo de Azure CLI ilustra cómo crear una política y un grupo de colecciones de reglas. Los nombres de recursos y los parámetros de los comandos deben comprobarse con la versión instalada del módulo de Azure CLI que se use en el entorno de cambios. El ejemplo utiliza una regla de aplicación para un destino HTTPS especificado, en lugar de permitir tráfico TCP saliente arbitrario.

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

En el portal o en una plantilla de implementación cuya versión coincida, agrega al grupo una colección de reglas de aplicación con una acción de permitir, una dirección de origen correspondiente a la subred de reclamaciones, el protocolo HTTPS en el puerto 443 y el FQDN de la API del proveedor. Asocia la política resultante al firewall. El ejemplo no inventa deliberadamente el nombre de host del proveedor. El responsable del ticket debe proporcionar el endpoint exacto, y el equipo de aplicaciones debe confirmar si se usan redireccionamientos u otros endpoints secundarios.

Sigue estos pasos de validación en orden:

1. Inspecciona la tabla de rutas efectiva en una interfaz de una carga de trabajo de reclamaciones. Comprueba que la ruta predeterminada o el prefijo requerido más específico apunte a la IP privada del firewall.
2. Confirma que la política del firewall esté asociada al firewall previsto y que la regla esté en el grupo de colecciones esperado.
3. Comprueba que la subred de origen coincida con la dirección real de la carga de trabajo y que el nombre de host de destino coincida con la solicitud de la aplicación.
4. Revisa los diagnósticos del firewall para el período de prueba. Un registro de denegación puede revelar una discrepancia en la política; la ausencia de registros puede indicar que la ruta evita el firewall o que los diagnósticos no están configurados.
5. Prueba por separado la resolución de la aplicación y TLS. Que el firewall permita un flujo no demuestra que DNS, los certificados o el servicio remoto funcionen correctamente.

El flujo de trabajo de un hub seguro de Virtual WAN es distinto. Crea o selecciona el hub virtual, habilita la capacidad de hub seguro mediante Firewall Manager, elige la configuración de implementación del firewall, asocia una política y, a continuación, configura la intención de enrutamiento o el enrutamiento del hub para que las clases de tráfico deseadas pasen por la inspección. Confirma qué tráfico se enruta a través del hub seguro y cuál permanece en la red local. Así se evita asumir incorrectamente que asociar una política cambia todas las rutas.

### Revisión guiada de evidencia del firewall

Una ruta al firewall es solo una parte de la comprobación. Revisen la ruta efectiva desde la NIC de la carga de trabajo para el destino exacto y confirmen que el siguiente salto apunte al firewall previsto. Después, verifiquen que el firewall esté asociado a la directiva esperada y que el grupo de recopilación de reglas y las prioridades estén activos. Una regla puede ser correcta en un borrador de directiva, pero no tener efecto si esa directiva no está asociada al firewall que recibe el tráfico. Confirmen la dirección de origen y el FQDN de destino de la solicitud de la aplicación, incluidos los redireccionamientos o nombres de host secundarios documentados.

Usen una ventana de prueba breve y controlada, y comparen la hora de la solicitud de la carga de trabajo con los diagnósticos del firewall. Si aparece una denegación, registren la regla y el flujo exacto antes de solicitar un cambio acotado. Si no aparece ningún evento, comprueben que los diagnósticos incluyan las categorías pertinentes y que la ruta haya atravesado el firewall. Tras cualquier cambio aprobado, vuelvan a probar el mismo nombre de host y revisen tanto el evento de red como la respuesta de la aplicación. Un evento de permiso del firewall no demuestra que DNS, TLS o el servicio del proveedor hayan funcionado.
:::predict La subred de claims tiene una ruta al firewall del concentrador, pero su solicitud HTTPS a una API de proveedor agota el tiempo de espera y no aparece ningún evento de denegación en el registro del firewall. ¿Qué debería comprobar el responsable del cambio antes de ampliar la regla?
Confirmen la ruta efectiva del origen, la asociación de la directiva del firewall, la configuración de diagnóstico y el nombre de host y protocolo exactos del destino de la regla de aplicación. La ausencia de un registro de denegación puede indicar que el tráfico evitó el firewall o que los diagnósticos no cubren el intervalo de prueba. Comparen una solicitud con hora registrada con los registros del firewall y de la aplicación antes de cambiar la directiva. No sustituyan un requisito de destino con nombre por un permiso TCP saliente amplio.
:::

:::warning Errores comunes
- **Tratar la implementación de un firewall como si insertara automáticamente el tráfico en la ruta.** Comprueba las rutas efectivas y la configuración de enrutamiento del hub para cada flujo previsto.
- **Usar una regla de red para todos los destinos web.** Si la política se refiere a servicios web especificados y el protocolo es compatible, prefiere una regla de aplicación.
- **Colocar recursos de cargas de trabajo en la subred del firewall.** Mantén dedicada la subred requerida para el firewall y valida el tamaño de las direcciones según las directrices de implementación actuales.
- **Editar una política secundaria sin comprobar la herencia.** Inspecciona la cadena de políticas principales y secundarias y la prioridad efectiva antes de cambiar una regla.
- **Confundir Manager con el plano de datos.** Firewall Manager organiza y administra las implementaciones; Azure Firewall evalúa el tráfico.
- **Suponer que una conexión correcta demuestra que hay inspección.** Verifica las rutas y los registros. Una carga de trabajo podría llegar a un destino mediante una ruta que evite el firewall.
:::

:::exam-lens Enfoque del examen
- Asocia un requisito de tráfico con una regla de red, de aplicación o NAT.
- Selecciona una SKU de firewall compatible según las capacidades documentadas y las necesidades de implementación.
- Distingue las responsabilidades de Firewall Policy y Firewall Manager.
- Describe una ruta de hub y spoke que envíe el tráfico a través de Azure Firewall.
- Reconoce que los hubs seguros de Virtual WAN requieren la configuración adecuada de implementación y enrutamiento.
:::

## Resumen

- Azure Firewall es un servicio de seguridad de red administrado y con estado.
- Las rutas determinan si el tráfico llega al firewall para que lo inspeccione.
- Las reglas de red, de aplicación y NAT cubren distintas necesidades de comparación y traducción.
- Firewall Policy almacena reglas y configuraciones; Firewall Manager coordina la administración.
- Un hub seguro de Virtual WAN necesita la política de firewall y la configuración de enrutamiento correctas.
- Valida por separado las rutas efectivas, el ámbito de las políticas, los diagnósticos y el comportamiento de la aplicación.
