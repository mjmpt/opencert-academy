---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: es
title: 'ExpressRoute: emparejamientos, puertas de enlace y operaciones de enrutamiento'
summary: Configure los emparejamientos del circuito y la conexión de la puerta de enlace, y luego analice las rutas, el cifrado y la detección
  de fallos.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
Una empresa manufacturera tiene un circuito de ExpressRoute activo, pero su nueva red virtual de Azure no puede comunicarse con la red de la planta. El circuito aparece como aprovisionado, mientras que el proveedor informa que el emparejamiento privado está activo. El ingeniero debe revisar la ruta por capas, confirmar la conexión de la puerta de enlace de la red virtual y corregir el anuncio de rutas sin cambiar el enrutamiento no relacionado de los servicios públicos de Microsoft.
:::

## Lo que necesitas saber

### Los emparejamientos son dominios de enrutamiento independientes

Un circuito de ExpressRoute puede habilitar el emparejamiento privado de Azure, el emparejamiento de Microsoft o ambos. El emparejamiento privado transporta rutas para las redes virtuales privadas de Azure conectadas mediante una puerta de enlace de ExpressRoute. El emparejamiento de Microsoft está destinado a los servicios públicos de Microsoft compatibles. Cada emparejamiento tiene sesiones BGP redundantes. Que el recurso del circuito funcione no demuestra por sí solo que el emparejamiento correcto esté configurado ni que se estén intercambiando rutas.

Trata los emparejamientos como superficies de diseño independientes. Para el emparejamiento privado, planifica las subredes del cliente y del lado de Azure que se requieren para la configuración del emparejamiento, los valores de ASN, la información de VLAN del proveedor y las direcciones BGP. Para el emparejamiento de Microsoft, verifica los servicios compatibles, los requisitos de prefijos públicos y los filtros de rutas en la documentación vigente de Microsoft. Evita anunciar un conjunto amplio de rutas internas al emparejamiento de servicios públicos de Microsoft.

### Una puerta de enlace conecta una red virtual al emparejamiento privado

La red virtual necesita una puerta de enlace de red virtual de ExpressRoute y un objeto de conexión que vincule esa puerta de enlace con el circuito. El circuito y la red virtual pueden estar en suscripciones distintas si se cuenta con los permisos y la configuración necesarios. El proveedor de conectividad debe habilitar el circuito y el emparejamiento privado debe estar configurado para que la conexión sea útil.

La selección de la puerta de enlace es una decisión de capacidad y características. Consulta las recomendaciones vigentes sobre SKU de puertas de enlace para conocer el rendimiento, el escalado y los requisitos de FastPath. Un circuito de mayor capacidad no permite automáticamente que una puerta de enlace pequeña transporte el mismo caudal. El límite de extremo a extremo depende del circuito, la puerta de enlace, el proveedor, el perímetro del cliente y los patrones de carga de trabajo. Usa mediciones y las recomendaciones publicadas sobre SKU, en lugar de equiparar el ancho de banda del circuito con el rendimiento de las aplicaciones.

### Los anuncios de rutas determinan la accesibilidad

BGP intercambia prefijos de forma dinámica. El perímetro del cliente anuncia las rutas locales a Microsoft, y Azure anuncia los prefijos aptos de las redes virtuales hacia el cliente. Puede faltar una ruta porque la red no se anunció, la red virtual no está conectada, los espacios de direcciones se superponen o un filtro de rutas intermedio la rechazó. También puede existir una ruta, pero prevalecer otra más específica o preferida.

Planifica los prefijos anunciados antes de crear la conexión. Mantén el conjunto de rutas lo bastante acotado para las necesidades del negocio. Cuando estén disponibles, revisa las rutas efectivas y las rutas aprendidas en ambos lados. Si falta una ruta, compara el prefijo esperado con la tabla BGP real y el estado de conexión de Azure. No empieces por cambiar el SKU de la puerta de enlace si la ruta nunca se anunció.

### El cifrado y BFD son controles adicionales

ExpressRoute proporciona conectividad privada, pero el transporte privado no significa por sí solo que el tráfico esté cifrado de extremo a extremo. Si la directiva exige cifrado, diseña una superposición como IPsec sobre la conexión privada y confirma las configuraciones compatibles en ambos extremos. La superposición consume recursos y puede modificar la MTU efectiva, así que prueba los paquetes grandes y el comportamiento de las aplicaciones. No describas el circuito como cifrado solo porque evita la Internet pública.

La detección de reenvío bidireccional (BFD) ayuda a detectar fallos de la ruta de reenvío entre pares compatibles más rápido que esperar los temporizadores hold habituales de BGP. Debe ser compatible y estar configurada en toda la ruta pertinente. BFD no repara un circuito averiado, y un protocolo de detección no garantiza la recuperación de las aplicaciones. Aún es necesario probar la convergencia de rutas, la capacidad alternativa y el comportamiento de reintento de las cargas de trabajo.

### Diagnostica la conexión en orden

Realiza una comprobación por capas: aprovisionamiento del circuito por parte del proveedor, estado del circuito de Azure, estado del emparejamiento previsto, estado de la sesión BGP, intercambio de rutas, aprovisionamiento de la puerta de enlace, estado de conexión de la red virtual, rutas efectivas y, por último, controles de seguridad y comportamiento de escucha de la aplicación. Esta secuencia permite distinguir un problema del plano de control de un problema del plano de datos o de la aplicación.

| Síntoma | Primera evidencia que se debe revisar | Capa probable |
| --- | --- | --- |
| El circuito no está aprovisionado | Estado de aprovisionamiento del proveedor y asignación de la clave de servicio | Entrega del proveedor |
| El emparejamiento está inactivo | VLAN, ASN, direcciones BGP y estado de la sesión | Configuración del emparejamiento |
| BGP está activo, pero no se puede acceder a la subred | Prefijos anunciados y rutas efectivas | Enrutamiento |
| El circuito y las rutas parecen correctos, pero la red virtual está desconectada | Estado de aprovisionamiento de la puerta de enlace y la conexión | Conexión de la puerta de enlace de Azure |
| El tráfico pequeño funciona, pero las transferencias grandes se interrumpen | MTU, fragmentación y comportamiento de la superposición | Reenvío de paquetes |
| La conmutación por error tarda más de lo previsto | Compatibilidad con BFD, convergencia de rutas y ruta alternativa | Operaciones de resiliencia |

## Cómo funciona en la práctica

Durante la interrupción de la planta, el ingeniero registra el prefijo de la red virtual afectada y un destino local que sí funciona. Revisa el recurso del circuito y confirma que el proveedor completó el aprovisionamiento. Después inspecciona el emparejamiento privado y verifica que ambas sesiones BGP estén establecidas. La tabla de prefijos anunciados del enrutador del cliente debe incluir los rangos de la planta, y el lado de Azure debe aprender las rutas previstas.

A continuación, el ingeniero comprueba que la red virtual tenga una puerta de enlace de ExpressRoute y que su conexión haga referencia al circuito correcto. Verifica que el espacio de direcciones de la red virtual no se superponga con los prefijos de la planta. En una máquina virtual de prueba, las rutas efectivas muestran si el prefijo local esperado apunta a la puerta de enlace de red virtual. Las reglas de seguridad de red y la configuración del firewall del host se revisan solo después de confirmar la ruta.

La solicitud de cambio debe especificar la ruta prevista antes y después de la corrección:

```text
Destino: 10.80.0.0/16
Siguiente salto previsto en Azure: puerta de enlace de red virtual
Anuncio previsto: del perímetro del cliente al emparejamiento privado
Validación: ruta aprendida por BGP, ruta efectiva de la VM y prueba TCP de la aplicación
Reversión: restaura el filtro de prefijos aprobado anteriormente y vuelve a comprobar la tabla BGP
```

Los prefijos anteriores son ejemplos. Deben coincidir con el plan de direcciones asignado a la organización. Si se requiere cifrado, el equipo de redes documenta por separado los extremos del túnel, los algoritmos, la rotación de claves y las pruebas de MTU usando el diseño compatible de Microsoft. El operador prueba BFD y la conmutación por error del circuito durante una ventana planificada, y mide la pérdida de rutas y la recuperación de las aplicaciones, en lugar de suponer que un indicador BGP en verde demuestra que todo funciona.

### Inspecciona un emparejamiento privado con Azure CLI

Después de seleccionar la suscripción correcta, consulta el estado del emparejamiento sin cambiar la configuración:

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

Usa el estado y los detalles de prefijos obtenidos junto con la evidencia BGP de ambos perímetros de red. La consulta no puede demostrar que el tráfico de la aplicación tenga una ruta de retorno válida.

### Caso práctico: mantener la ruta con problemas dentro de la ruta de emparejamiento privado

El informe del proveedor confirma el circuito y el emparejamiento privado, pero la red virtual todavía necesita su propia conexión de puerta de enlace y un intercambio correcto de rutas. Empiece por el estado de conexión de la red virtual, la implementación de la puerta de enlace y la ruta efectiva para el prefijo de la planta. Compare el prefijo anunciado desde el centro de datos con lo que aprende Azure y luego compruebe el anuncio de retorno para el intervalo de la red virtual. Puede que falte una ruta, que haya otra más específica de lo previsto o que se filtre en un límite. Antes de cambiar la configuración, registre los prefijos exactos de origen y destino, y el próximo salto. No incluya el emparejamiento público de Microsoft en este diagnóstico porque la ruta afectada es privada; modificarlo no repararía una puerta de enlace de red virtual ni una ruta privada que falten y podría afectar a servicios ajenos. Tras una corrección acotada, verifique ambas direcciones desde puntos de conexión representativos y confirme que el enrutamiento de servicios públicos no relacionados siga igual. El ticket debe registrar las rutas aprendidas y el resultado de la prueba para que futuras incorporaciones de redes virtuales puedan repetir las mismas comprobaciones.

:::predict ExpressRoute está aprovisionado y el emparejamiento privado está activo, pero una nueva red virtual no puede comunicarse con la planta. Las rutas públicas de servicios de Microsoft no relacionados deben quedar intactas. ¿Qué debe rastrear el ingeniero?
Verifique la conexión de la puerta de enlace de ExpressRoute de la red virtual, la subred de la puerta de enlace y los anuncios de rutas del emparejamiento privado; luego inspeccione las rutas efectivas en ambas direcciones. Corrija solo la ruta del prefijo privado que falte y vuelva a probar el destino de la planta; no modifique el emparejamiento de Microsoft ante este síntoma de conectividad privada.
:::

:::warning Errores habituales
- Tratar el emparejamiento privado y el emparejamiento de Microsoft como si fueran intercambiables. Confirma qué clase de tráfico requiere la solicitud.
- Suponer que un circuito activo significa que una red virtual está conectada. Verifica la puerta de enlace y el objeto de conexión.
- Anunciar prefijos incorrectos o superpuestos. Compara las tablas BGP y las rutas efectivas con IPAM.
- Elegir una puerta de enlace basándose únicamente en el ancho de banda del circuito. Evalúa por separado la capacidad de la puerta de enlace y los requisitos previos de FastPath.
- Afirmar que ExpressRoute cifra las cargas útiles de forma predeterminada. Añade y valida un diseño de cifrado cuando la directiva lo exija.
- Tratar BFD como una solución de resiliencia por sí sola. Detecta fallos; siguen siendo necesarios el enrutamiento alternativo y la recuperación de las aplicaciones.
:::

:::exam-lens Enfoque del examen
- Elegir el emparejamiento privado, el emparejamiento de Microsoft o ambos según los requisitos de la carga de trabajo.
- Conectar una red virtual mediante una puerta de enlace y una conexión de ExpressRoute.
- Recomendar anuncios de rutas y diagnosticar rutas faltantes.
- Identificar cuándo se requiere cifrado o BFD y qué aporta cada uno.
- Distinguir entre fallos del proveedor, del circuito, del emparejamiento, de la puerta de enlace, del enrutamiento y de la seguridad.
:::

## Resumen

- Los emparejamientos son dominios de enrutamiento BGP distintos, cada uno con su propia configuración.
- El acceso privado a una red virtual requiere emparejamiento privado y una conexión de puerta de enlace.
- Las rutas deben anunciarse, aprenderse y seleccionarse a lo largo de toda la ruta.
- Si se exige cifrado, hace falta un diseño compatible explícito.
- BFD puede mejorar la detección de fallos, pero no proporciona una ruta alternativa.
- Diagnostica en orden, desde el estado del proveedor hasta el comportamiento de la aplicación.
