---
id: az700-l-connectivity-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: es
title: Solución de problemas de rutas y directivas de VPN de sitio a sitio
summary: Aísle problemas de negociación de túneles de sitio a sitio, directivas IPsec, enrutamiento, rutas de retorno y diseño de Azure Extended
  Network.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create and configure an IPsec/Internet Key Exchange (IKE) policy
  - Diagnose and resolve virtual network gateway connectivity issues
  - Implement Azure Extended Network Design, implement, and manage
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: VPN Gateway configuration settings (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - The gateway VMs contain routing tables and run specific gateway services
  - Route-based VPN gateways are built on a different platform
  - The gateway type determines how the virtual network gateway is used
- url: https://learn.microsoft.com/en-us/windows-server/manage/windows-admin-center/azure/azure-extended-network
  title: Extend your on-premises subnets into Azure using extended network for Azure (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - stretch an on-premises subnet into Azure
  - keep their original on-premises private IP addresses
  - a bidirectional VXLAN tunnel between two Windows Server 2019 VMs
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
Un fabricante tiene un túnel VPN de Azure estable, pero los usuarios informan que una subred no puede acceder a una nueva aplicación en el centro de datos. Una captura de paquetes muestra tráfico que entra en el túnel sin recibir respuesta. El equipo de redes también planea reemplazar un firewall y debe mantener el servicio durante el cambio. Usted es responsable de aislar la falla por capas, confirmar la directiva IPsec y hacer que el plan de conmutación por error se pueda medir.
:::

## Lo que necesita saber

### Verifique el túnel como una secuencia de estados

Una conexión VPN tiene varias condiciones independientes. La puerta de enlace debe estar aprovisionada, el punto de conexión del par debe ser accesible, la negociación IKE debe completarse, las asociaciones de seguridad IPsec deben instalarse y el tráfico debe coincidir con los selectores o las rutas negociados. El estado del plano de control por sí solo no demuestra que la ruta de la carga de trabajo esté en buen estado. Registre el estado y la hora de cada prueba para distinguir una falla transitoria de negociación de un defecto persistente de enrutamiento.

Comience con el estado de conexión de Azure y los eventos de diagnóstico. Compruebe el estado correspondiente de IKE y de las asociaciones de seguridad IPsec en el dispositivo del cliente. Si el lado de Azure informa que está desconectado, compare las direcciones de los pares, las claves compartidas, la versión de IKE, las propuestas y las fechas de rotación de la clave precompartida. Si informa que está conectado, compruebe las rutas y los contadores de paquetes antes de cambiar la criptografía. Verifique que la dirección pública del dispositivo del cliente no haya cambiado y que los firewalls intermedios permitan el tráfico IPsec requerido.

Para las comprobaciones del plano de datos, pruebe un destino conocido desde un origen conocido y registre la dirección de origen, la dirección de destino, el protocolo y la hora. Inspeccione las rutas efectivas de la VM para confirmar que el prefijo del centro de datos selecciona la puerta de enlace de la red virtual. Inspeccione la tabla de rutas del dispositivo remoto para confirmar que el prefijo de Azure selecciona la VPN. Luego inspeccione los NSG, Azure Firewall, las reglas del firewall del cliente y el firewall del host de destino. El tráfico de retorno debe seguir una ruta válida. El enrutamiento asimétrico puede interrumpir la inspección con estado aunque la ruta de ida sea correcta.

### Haga coincidir los parámetros de IPsec e IKE

Internet Key Exchange (IKE) negocia la asociación segura que usa IPsec. Ambos pares necesitan configuraciones compatibles para la versión de IKE, los algoritmos de cifrado e integridad, el grupo Diffie-Hellman y los valores de duración. Los valores exactos admitidos dependen de la SKU y la configuración de la puerta de enlace. Use la tabla actual de directivas admitidas de Azure y las instrucciones del proveedor del dispositivo del cliente. No copie una directiva criptográfica de un túnel no relacionado y suponga que es compatible.

Una directiva IPsec/IKE personalizada es útil cuando un socio exige un conjunto definido de algoritmos o temporizadores. Debe aplicarse de manera coherente a la conexión de Azure y al dispositivo del cliente. Una discrepancia puede impedir por completo la negociación. Si no hace falta una directiva personalizada, la directiva predeterminada reduce la desviación de configuración. Cuando cambie una directiva, coordine ambos extremos y capture una configuración de reversión antes de aplicarla.

Los selectores de tráfico basados en directivas son otra fuente de confusión. Los selectores definen los rangos de direcciones locales y remotas protegidos por el túnel. Una puerta de enlace basada en rutas generalmente deriva el manejo del tráfico de las rutas, mientras que un diseño basado en directivas usa pares de selectores explícitos. Si solo falla un subconjunto de prefijos, compare los selectores y las rutas anunciadas o configuradas con el plan de direcciones real. Si falla todo el tráfico durante la negociación, investigue primero IKE y la accesibilidad del par.

### Solucione problemas de rutas y prefijos

Un prefijo obsoleto de la puerta de enlace de red local puede dirigir incorrectamente el tráfico de Azure. Compárelo con la tabla de enrutamiento del cliente y la lista de prefijos del sitio aprobada formalmente. Compruebe si se superpone con los rangos de la VNet de Azure, las redes emparejadas y otros sitios VPN. En la VM de Azure, inspeccione las rutas efectivas en lugar de consultar únicamente el recurso de tabla de rutas de la subred. Una ruta más específica o una ruta aprendida mediante BGP puede tener prioridad sobre una ruta amplia esperada.

Si se usa BGP, inspeccione el estado del par, los prefijos anunciados y las rutas seleccionadas en ambos extremos. Que BGP esté establecido no garantiza que se anuncien las redes correctas. Compruebe si un dispositivo del cliente filtra los prefijos de Azure o si se retira una ruta durante la conmutación por error. Si no se usa BGP, actualice la puerta de enlace de red local y las rutas del cliente mediante el control de cambios. Valide ambas direcciones después de cada cambio.

### Planifique Azure Extended Network como una extensión definida

Azure Extended Network es una subcompetencia del objetivo en la guía de estudio, pero es una solución distinta con requisitos previos y patrones de implementación admitidos. No la trate como una característica genérica de cada conexión VPN ni la use para justificar espacio de direcciones superpuesto no planificado. Consulte la documentación actual de Azure Extended Network para revisar los escenarios, componentes y límites operativos admitidos antes de proponerla. Indique el requisito concreto que aborda, como extender un diseño de red existente, y luego valide si es compatible con la topología y el plan de cambios de la organización.

Documente los límites de responsabilidad. La puerta de enlace VPN de Azure y el punto de conexión VPN del cliente siguen requiriendo supervisión independiente. El diseño de Microsoft Learn describe cómo extender una subred local a Azure para que máquinas virtuales seleccionadas puedan conservar sus direcciones privadas originales durante la migración. Usa un par de dispositivos virtuales Windows Server, uno en las instalaciones y otro en Azure, conectados mediante un túnel VXLAN bidireccional. Cada subred extendida necesita su propio par de dispositivos. Microsoft documenta un límite de hasta 250 direcciones IP y un rendimiento agregado de aproximadamente 700 Mbps, aunque el rendimiento real varía según la CPU de los dispositivos. La misma página de Learn indica que la extensión de Windows Admin Center no está disponible actualmente en la fuente de extensiones de la versión 2410. Compruebe la disponibilidad actual de la extensión antes de planificar una implementación y considere la solución como un puente de migración con restricciones, no como un diseño de red general. Verifique cómo funcionan las rutas, la resolución de nombres y la recuperación ante fallas en la arquitectura seleccionada. Cree una prueba para el mantenimiento planificado y para la pérdida del punto de conexión remoto. Una etiqueta de diseño no reemplaza un diagrama de rutas probado.

## Cómo funciona en la práctica

Una subred de almacén `10.51.12.0/24` no puede acceder al servicio del centro de datos `10.20.44.18`. El estado de la VPN es conectado. Primero, el ingeniero captura la ruta efectiva de la VM hacia `10.20.44.18`; apunta a la puerta de enlace de la red virtual. El administrador remoto confirma que `10.51.0.0/16` no está en la tabla de rutas del centro de datos. La reparación consiste en anunciar o agregar el prefijo de Azure en el dispositivo del cliente y luego verificar la ruta de retorno. No hace falta cambiar la directiva IKE.

En un segundo problema intermitente, ambos pares muestran fallas repetidas de negociación IKE después de un cambio de firewall. El registro del cambio muestra que se actualizó el punto de conexión público remoto, pero la puerta de enlace de red local aún contiene la dirección anterior. Actualice ese punto de conexión mediante un cambio aprobado, confirme la accesibilidad y compare los valores de la directiva IKE en cada lado. Capture el estado de conexión y las pruebas del plano de datos después de que la negociación se complete correctamente.

Se puede llevar un registro práctico de pruebas como texto estructurado durante una ventana de mantenimiento:

```text
Prueba: almacén a inventario
Origen: 10.51.12.25
Destino: 10.20.44.18:443
Ruta efectiva de Azure: puerta de enlace de red virtual
Ruta del cliente a 10.51.0.0/16: interfaz VPN
Estado de IKE/IPsec: establecido
Resultado de la aplicación: se establece correctamente la conexión TCP
Ruta de retorno: simétrica a través de VPN
```

Este registro convierte “la VPN está activa” en una afirmación que se puede probar. Si el servicio falla más adelante, compare la ruta efectiva, el estado del par y los contadores de paquetes con esta referencia. Evite incluir secretos o cargas completas de paquetes en el ticket. Limite la captura de paquetes a los metadatos necesarios y protéjala de acuerdo con las reglas de manejo de datos de la organización.

Para reemplazar un firewall, configure el nuevo dispositivo en paralelo cuando el diseño lo permita, valide su punto de conexión público y la directiva IPsec coincidente, y coordine los cambios del túnel con la configuración de Azure. Si el nuevo dispositivo cambia su IP pública o las propuestas admitidas, actualice la puerta de enlace de red local de Azure o la directiva de conexión durante la ventana. Mantenga disponible la configuración anterior hasta que se superen las pruebas de aplicaciones entrantes y salientes. Confirme que las alertas de supervisión se activen cuando se deshabilite deliberadamente la ruta principal en una prueba controlada.

### Compare el síntoma con la capa probable

| Síntoma | Primera evidencia que debe recopilar | Área probable |
| --- | --- | --- |
| Conexión desconectada | Accesibilidad del par y registros de IKE | Punto de conexión, clave o negociación IKE |
| Conectada, ninguna subred funciona | Rutas efectivas y ambas tablas de rutas | Prefijo o ruta de retorno |
| Falla un prefijo | Selectores, anuncios de BGP, rutas específicas | Filtrado de prefijos o configuración obsoleta |
| Falla el puerto de una aplicación | NSG, reglas de firewall y del host | Directiva de seguridad o escucha del servicio |
| El tráfico falla durante la conmutación por error | Estados de ambos túneles y convergencia de rutas | Configuración de redundancia o borde remoto |

:::predict El túnel está activo y el tráfico entra en él, pero una nueva subred del centro de datos no recibe respuesta. También está previsto reemplazar un firewall. ¿Qué debe inspeccionar y demostrar el ingeniero?
Compruebe los prefijos anunciados y aprendidos, las rutas efectivas y la ruta de retorno de la nueva subred; luego confirme que coincidan la configuración IKE/IPsec y la directiva del firewall. Registre la conectividad de referencia y pruebe ambas rutas del túnel durante el reemplazo para medir la conmutación por error en vez de darla por supuesta.
:::
```oca-lab
{
  "id": "az700-connectivity-1b-route-failover",
  "type": "branch",
  "title": "Rastrear la subred del centro de datos sin respuesta y ensayar el mantenimiento del firewall",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "La VPN está establecida y los paquetes entran en ella, pero la nueva subred del centro de datos no responde. ¿Qué debe comprobar primero el ingeniero?",
      "choices": [
        {
          "label": "Compare el prefijo nuevo con las rutas aprendidas de Azure y el anuncio de retorno del centro de datos; después, inspeccione las rutas efectivas.",
          "verdict": "best",
          "outcome": "La investigación comprueba si ambas direcciones tienen una ruta válida para esta subred concreta.",
          "explain": "Que un túnel esté activo demuestra conectividad del plano de control, pero no que se anuncie cada prefijo nuevo ni que exista una ruta de retorno. Compruebe la evidencia de rutas en ambos extremos.",
          "next": "maintenance"
        },
        {
          "label": "Vuelva a crear de inmediato la puerta de enlace VPN porque el túnel ya está establecido.",
          "verdict": "avoid",
          "outcome": "Un cambio amplio en la puerta de enlace puede interrumpir un túnel operativo sin identificar la ruta que falta para la subred.",
          "explain": "El síntoma afecta a un prefijo concreto mientras el túnel está activo. Rastree los anuncios y las rutas efectivas antes de reemplazar una puerta de enlace."
        }
      ]
    },
    "maintenance": {
      "prompt": "La ruta funciona tras corregirla y se reemplazará un firewall perimetral. ¿Qué debe exigir el registro del cambio?",
      "choices": [
        {
          "label": "Dé por hecho que el túnel alternativo funciona porque aparece en la configuración y cierre el cambio.",
          "verdict": "avoid",
          "outcome": "El plan no aporta evidencia observada de que el tráfico se desplace correctamente cuando el perímetro principal no está disponible.",
          "explain": "Que una ruta figure en la configuración no demuestra la convergencia de rutas ni la conectividad de la aplicación. Mida la ruta durante el mantenimiento previsto."
        },
        {
          "label": "Registre la conectividad de referencia y pruebe el túnel alternativo, las rutas de retorno y la ruta de la aplicación durante la ventana de mantenimiento aprobada.",
          "verdict": "best",
          "outcome": "El equipo verifica el comportamiento real de la conmutación por error y puede restablecer el servicio si la ruta alternativa está incompleta.",
          "explain": "Una segunda ruta configurada no demuestra que la conmutación por error funcione. Pruebe las rutas en ambas direcciones y la aplicación a través del perímetro que siga operativo, bajo condiciones de cambio controladas."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar el estado conectado como prueba de accesibilidad de la aplicación.** Verifique un origen, destino, puerto y ruta de retorno reales.
- **Cambiar la configuración de cifrado antes de comprobar las rutas.** Primero determine si IKE está establecido y si se selecciona la ruta correcta.
- **Actualizar solo el lado de Azure.** Los puntos de conexión de los pares, los parámetros de directiva y las rutas deben coincidir en los planes de cambio de ambos administradores.
- **Ignorar las rutas de retorno.** Los firewalls con estado pueden descartar tráfico asimétrico aunque la solicitud llegue a la red remota.
- **Suponer que Azure Extended Network es una solución universal para la superposición de direcciones.** Confirme el escenario admitido exacto y los límites del diseño en la documentación actual de Learn.
- **No probar las rutas en espera.** Un diagrama redundante no demuestra que funcionen la conmutación por error, la convergencia de rutas y la recuperación de la aplicación.
:::

:::exam-lens Enfoque del examen
- Avance desde la negociación del túnel hasta la selección de rutas, el filtrado de seguridad y la respuesta de la aplicación.
- Reconozca cuándo es plausible una discrepancia de directiva IPsec/IKE y cuándo la evidencia de rutas apunta a otra causa.
- Distinga prefijos obsoletos, problemas de selectores y fallas de rutas de retorno.
- Trate Azure Extended Network como una subcompetencia de alcance específico que requiere consultar su propia documentación actual.
- Seleccione diagnósticos que distingan el estado de conexión del plano de control del estado real del plano de datos.
:::

## Resumen

- La solución de problemas de S2S separa la accesibilidad del par, la negociación de IKE/IPsec, el enrutamiento, el filtrado y el estado de la aplicación.
- Un túnel conectado aún puede fallar debido a anuncios de rutas o a la ausencia de rutas de retorno.
- Los valores de una directiva IPsec/IKE personalizada deben estar admitidos y coincidir con la configuración del par.
- Compare las rutas efectivas y las tablas de rutas remotas antes de cambiar la configuración criptográfica.
- Verifique los requisitos previos y la topología de Azure Extended Network en la documentación oficial actual.
- Una prueba de conmutación por error planificada debe demostrar una ruta de aplicación, no solo el estado de un segundo túnel.
