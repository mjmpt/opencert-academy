---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: es
title: Enrutamiento del hub virtual y dispositivos virtuales de red
summary: Controla las tablas de rutas de Virtual WAN, la propagación y las rutas de NVA de terceros para un tránsito predecible en la nube.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
Una empresa de software conecta las redes virtuales (VNets) de desarrollo, producción y servicios compartidos a un hub de Virtual WAN. Un NVA de firewall de terceros inspecciona el tráfico entre niveles de aplicaciones seleccionados y un centro de datos conectado mediante ExpressRoute. Después de una actualización de rutas, una red virtual en estrella llega al centro de datos, pero el tráfico de respuesta no puede regresar. El ingeniero de red debe inspeccionar la asociación de rutas, la propagación y el comportamiento del siguiente salto sin enviar todos los prefijos a través del NVA.
:::

## Lo que necesitas saber

### El enrutador del hub proporciona tránsito

Un hub virtual contiene un enrutador administrado por Microsoft que gestiona el enrutamiento entre las puertas de enlace y las redes virtuales conectadas. Puede proporcionar tránsito entre VNets y puertas de enlace conectadas. La tabla de rutas del hub representa los destinos y los siguientes saltos que usan los recursos conectados al hub. No sustituye la revisión de las rutas en la NIC de la red virtual en estrella, el NVA, el enrutador local y la subred de la aplicación.

El enrutamiento del hub virtual usa tablas de rutas y etiquetas de ruta para determinar qué rutas se asocian a una conexión y qué rutas propaga. La asociación controla la tabla de rutas que usa el tráfico que entra por una conexión. La propagación controla qué tablas de rutas aprenden los prefijos de la conexión. Son operaciones distintas. Una conexión puede usar una tabla de rutas mientras sus rutas se propagan a otras.

### La asociación y la propagación de rutas crean una directiva

Empieza por los requisitos del tráfico. Decide qué VNets, sucursales y puertas de enlace deben comunicarse directamente, cuáles deben pasar por inspección y cuáles deben estar aisladas. Después, define tablas de rutas y etiquetas para representar esos grupos. Evita un diseño en el que todas las conexiones compartan una tabla predeterminada solo porque es la configuración inicial más sencilla.

Una ruta contiene un prefijo de destino e información del siguiente salto. Cuando coinciden varias rutas, la ruta seleccionada depende de la especificidad del prefijo y del comportamiento del enrutamiento. Una ruta propagada que no aparece en la tabla prevista no puede transportar tráfico. Una ruta que apunta a un NVA puede fallar si el NVA carece de una ruta de retorno, una directiva de seguridad bloquea el flujo o el dispositivo no está configurado para el modelo de integración elegido.

Planifica rutas simétricas cuando haya inspección con estado. Si el flujo de ida atraviesa el NVA, pero la respuesta lo evita, el firewall puede descartar la sesión. Para cada flujo necesario, sigue el origen, el destino, el siguiente salto de ida y el siguiente salto de retorno. Confirma que la ruta en ambos extremos sea coherente con la directiva de inspección.

### Integra un NVA para rutas seleccionadas en la nube

Virtual WAN admite la integración de NVA de terceros en un hub virtual para patrones de conectividad y seguridad. El modelo de implementación y los productos admitidos determinan cómo se aprovisiona, escala y administra el dispositivo. Sigue las instrucciones de integración actuales del proveedor y la matriz de compatibilidad de Microsoft para el producto elegido. No des por sentado que una máquina virtual genérica colocada en un hub tiene la misma integración de enrutamiento administrado que una oferta de NVA compatible.

La ruta del NVA se puede usar para inspeccionar tráfico entre sucursales y VNets, entre VNets o para otros flujos aprobados, según la arquitectura y la configuración. Define las clases de tráfico antes de cambiar la propagación. Enruta solo los destinos pertinentes a través del dispositivo. Mantén accesibles el tráfico de administración y el de estado, y proporciona rutas de retorno explícitas. Si el NVA realiza NAT de origen, documenta cómo afecta a los registros, las listas de permitidos y la resolución de problemas.

### Diagnostica desde el estado de las rutas hacia el exterior

Cuando una red virtual en estrella no puede llegar a un destino, primero confirma que la conexión de la VNet esté aprovisionada y asociada a la tabla de rutas prevista. Comprueba si el prefijo de destino aparece en esa tabla y si el siguiente salto seleccionado coincide con el diseño. Después, inspecciona la ruta y la directiva del NVA, la puerta de enlace posterior o el enrutador local, y la ruta de retorno. Las rutas efectivas de una NIC de máquina virtual ayudan a determinar si las rutas de subred, las rutas del sistema o las UDR modifican la ruta prevista.

Network Watcher y las herramientas de solución de problemas de conexión pueden ayudar a aislar problemas de rutas de Azure, pero no demuestran que la directiva del dispositivo de terceros permita el flujo. Correlaciona las pruebas de rutas con los registros de sesiones del dispositivo y las capturas de paquetes cuando estén aprobadas. Registra las marcas de tiempo y los detalles de la tupla de cinco elementos para que los equipos de Azure y del proveedor puedan cotejar las pruebas.

| Concepto de configuración | Efecto | Pregunta de diagnóstico |
| --- | --- | --- |
| Asociación de tabla de rutas | Selecciona la tabla que usa una conexión | ¿Qué rutas usa este origen? |
| Propagación de rutas | Anuncia las rutas de una conexión en las tablas | ¿Qué tablas aprendieron el prefijo de destino? |
| Etiqueta de ruta | Agrupa el comportamiento de propagación de las conexiones | ¿Está la conexión prevista en este grupo de propagación? |
| Siguiente salto de NVA | Envía el tráfico seleccionado a través de un dispositivo | ¿Tiene el dispositivo rutas de ida y de retorno? |
| Directiva de seguridad | Permite o deniega los flujos en el dispositivo | ¿Muestran los registros la regla y la sesión previstas? |

## Cómo funciona en la práctica

El ingeniero elige una máquina virtual de origen específica en la VNet de desarrollo y una dirección de servicio en el centro de datos. Inspecciona la tabla de rutas asociada a la conexión de la VNet y verifica que el prefijo del centro de datos esté presente. La ruta seleccionada debe apuntar al NVA para esta clase de tráfico. Después, inspecciona la propia tabla de rutas del NVA y confirma que haya una ruta hacia la ruta conectada mediante ExpressRoute.

Para la dirección de retorno, el ingeniero verifica que el enrutador del centro de datos tenga una ruta al prefijo de desarrollo a través de la ruta prevista del hub. Comprueba que la respuesta atraviese la misma ruta de inspección con estado. Si no es así, corrige la propagación o la directiva de rutas según la topología aprobada. Valida con una conexión TCP controlada y correlaciona el flujo con el registro de sesiones del NVA.

El registro de resolución de problemas debe capturar rutas específicas:

```text
Flujo: 10.30.4.12:ephemeral -> 10.90.8.25:443
Asociación del spoke: rt-app-inspection
Ruta de destino: 10.90.0.0/16 a través de la NVA del concentrador
Ruta de salida de la NVA: 10.90.0.0/16 a través de ExpressRoute
Ruta de retorno: 10.30.0.0/16 por la misma ruta de inspección del concentrador
Evidencia: ruta efectiva de la VM, tabla de rutas del concentrador y registro de sesiones de NVA
```

Los valores son ejemplos. Usa direcciones aprobadas y evita incluir en un ticket el contenido sensible de los paquetes. Después de un cambio, prueba ambas direcciones y un segundo flujo de aplicación. Verifica que los prefijos no relacionados sigan usando las rutas previstas. Guarda las tablas de rutas anteriores y posteriores para que una reversión pueda restaurar la asociación o la configuración de propagación previa.

### Enumera las tablas de rutas con Azure CLI

Usa el comando de tablas de rutas del hub para inspeccionar las tablas de directivas disponibles. Esta consulta es de solo lectura.

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

Después, inspecciona la tabla pertinente y compara sus prefijos y siguientes saltos con el flujo de tráfico previsto. La consulta de CLI no valida la directiva de seguridad propia del NVA ni el enrutamiento de retorno.

:::predict El flujo `10.30.4.12:ephemeral -> 10.90.8.25:443` selecciona `rt-app-inspection` y un siguiente salto de destino a través de la NVA del hub, pero la red spoke no recibe respuesta. ¿Qué evidencia de la ruta debería comparar ahora el operador?

Compruebe la ruta de salida de la NVA hacia `10.90.0.0/16`, la evidencia de sesión del dispositivo y la ruta de retorno para `10.30.0.0/16` a través de la misma ruta de inspección con estado. Compare la tabla de rutas del hub y la ruta efectiva de la VM con el flujo previsto antes de cambiar la propagación o la asociación. La ruta de ida por sí sola no muestra si el paquete de retorno siguió una ruta compatible.
:::

:::warning Errores comunes
- Confundir la asociación con la propagación. Una selecciona la tabla de una conexión; la otra controla dónde se aprenden sus rutas.
- Enviar todos los prefijos a través de un NVA sin revisar la capacidad ni las rutas de retorno. Limita la inspección al tráfico necesario.
- Suponer que la visibilidad de las rutas de Azure demuestra que un paquete pasó por el dispositivo. Comprueba la directiva del NVA y las pruebas de sesión.
- Ignorar el enrutamiento asimétrico a través de un firewall con estado. Sigue ambas direcciones.
- Implementar un modelo de dispositivo genérico no compatible y esperar integración administrada con el hub. Confirma el producto y el método de implementación compatibles.
- Depurar solo desde la máquina virtual de origen. Inspecciona también el hub, el NVA y la ruta de retorno del lado del destino.
:::

:::exam-lens Enfoque del examen
- Explicar el enrutamiento del hub virtual mediante tablas, asociaciones, propagación y etiquetas.
- Identificar la tabla de rutas y el siguiente salto que deben gestionar un flujo.
- Integrar un NVA de terceros compatible para la conectividad en la nube.
- Diagnosticar rutas ausentes y rutas de retorno asimétricas.
- Mantener la inspección selectiva y verificar el efecto en las rutas no relacionadas.
:::

## Resumen

- El enrutador del hub proporciona tránsito entre puertas de enlace y VNets conectadas.
- La asociación y la propagación controlan distintas partes del comportamiento de las rutas.
- La integración del NVA depende del modelo de implementación compatible.
- La inspección con estado requiere analizar las rutas de ida y de retorno.
- Usa en conjunto las tablas de rutas, las rutas efectivas y los registros del dispositivo.
- Valida los cambios de alcance limitado en ambas direcciones y conserva las pruebas necesarias para revertirlos.
