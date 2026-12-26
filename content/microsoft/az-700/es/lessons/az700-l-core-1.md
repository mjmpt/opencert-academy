---
id: az700-l-core-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: es
title: Planificar espacios de direcciones de red de Azure y diseños de subredes
summary: Elige rangos de direcciones sin superposición, dimensiona las subredes teniendo en cuenta las reservas de Azure y las necesidades de
  los servicios, y planifica los recursos de IP pública en función de la conectividad y la resiliencia.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-faq
  title: Virtual Network FAQ (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A virtual network is a representation of your own network in the
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-addresses
  title: Public IP addresses (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Public IP addresses allow Internet resources to communicate inbound to Azure resources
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
Una empresa regional de distribución está migrando su aplicación de almacén a Azure. Su rango propuesto, 10.40.0.0/16, se superpone con una red de un socio que se conectará mediante VPN, y el borrador del plan de subredes no deja espacio para implementar puntos de conexión privados. Te piden revisar el plan de direcciones antes de implementar la zona de aterrizaje.
:::

## Lo que necesitas saber

### Empieza por la asignación de direcciones y la conectividad

Una red virtual de Azure (VNet) es un límite de direcciones privadas para recursos como las máquinas virtuales. Su espacio de direcciones consta de uno o más prefijos CIDR. Las subredes dividen ese espacio en prefijos más pequeños y proporcionan el límite de ubicación para las cargas de trabajo y ciertos servicios de redes de Azure. Una VNet no hace que las redes superpuestas puedan enrutar tráfico entre sí. Si una VNet debe comunicarse con otra VNet, una red del sitio o un socio, los prefijos deben planificarse de modo que la selección de rutas no sea ambigua.

Haz un inventario de todas las redes que podrían conectarse ahora o más adelante: VNets de concentrador y radios, rangos locales, redes de sucursales, rangos de socios, entornos emparejados y grupos de direcciones usados por contenedores o dispositivos. Registra tanto las asignaciones actuales como los rangos futuros reservados. Una superposición puede hacer que falle el emparejamiento o el enrutamiento por VPN aunque ambos lados estén configurados correctamente. A veces, la traducción de direcciones de red puede resolver una superposición inevitable, pero añade complejidad operativa. No debería ser el sustituto predeterminado de un plan de asignación bien definido.

Usa un rango privado que sea lo bastante grande para el crecimiento previsto, pero no asignes un prefijo enorme sin entender el impacto en las tablas de rutas y la gobernanza. Azure permite agregar rangos de direcciones a una VNet existente, sujeto a las restricciones de los servicios, pero cambiar el tamaño de una subred no es una operación sencilla si contiene recursos. Diseña la asignación inicial teniendo en cuenta la ubicación futura de los servicios.

### Calcula las direcciones utilizables, no solo el tamaño del prefijo

Un prefijo CIDR describe el bloque total de direcciones. En IPv4, un /24 contiene 256 direcciones y un /27 contiene 32. Azure reserva cinco direcciones en cada subred. Las primeras cuatro y la última no están disponibles para asignarlas a recursos. Por tanto, un /27 tiene 27 direcciones asignables, no 32. Esto importa en las subredes pequeñas que se usan para dispositivos, hosts de salto o servicios de integración.

Planifica teniendo en cuenta la cantidad de interfaces de red o instancias de servicio, no solo las máquinas virtuales visibles el primer día. Una máquina virtual puede tener varias NIC y configuraciones de IP privada. Los servicios de la plataforma pueden consumir direcciones a medida que escalan o se actualizan. Algunas subredes delegadas y servicios de red administrados tienen requisitos mínimos de prefijo. Confirma los requisitos actuales específicos de cada servicio antes de definir los límites de una subred.

Un diseño habitual separa las subredes por función y directiva: cargas de trabajo de aplicaciones, servicios de datos, administración, firewall o dispositivo virtual de red y puntos de conexión privados. Así se crean ubicaciones claras para aplicar grupos de seguridad de red y tablas de rutas. Evita crear una subred para cada máquina virtual. Una segmentación demasiado estricta dificulta la administración de direcciones y la revisión de directivas sin mejorar automáticamente la seguridad.

### Mantén las subredes dentro de la VNet y sin superposiciones

Cada prefijo de subred debe caber dentro de un rango de direcciones asignado a su VNet. Las subredes de una misma VNet no pueden superponerse. Cuando se emparejan dos VNets, sus espacios de direcciones no deben superponerse. Una VNet puede tener varios prefijos de direcciones para permitir el crecimiento o la migración, pero esos prefijos también deben ser únicos respecto de las redes conectadas.

Un diseño de concentrador y radios suele reservar un rango mayor para el concentrador y asignar rangos distintos a los radios. Por ejemplo, un concentrador podría usar 10.60.0.0/20, mientras que los radios de cargas de trabajo usan rangos /20 distintos, como 10.60.16.0/20 y 10.60.32.0/20. Dentro de cada VNet, divide el espacio en subredes cuyos límites dejen espacio para el crecimiento de los servicios. No copies este ejemplo como estándar universal. Los rangos reales deben comprobarse con la fuente de verdad de IPAM de la organización.

### Elige los recursos de IP pública de forma deliberada

Un recurso de IP pública proporciona una dirección enrutable desde Internet que se puede asociar a recursos de Azure compatibles. Es independiente de la dirección privada asignada dentro de una VNet. Usa una dirección pública solo cuando el diseño requiera un punto de conexión accesible desde Internet o un patrón específico de tráfico saliente. La exposición pública debe combinarse con el servicio, los controles de filtrado y la supervisión adecuados.

Las direcciones IP públicas tienen una SKU, una versión de IP, un método de asignación y una preferencia de enrutamiento. Standard SKU es la opción predeterminada actual para la mayoría de los diseños nuevos. Las IP públicas Basic SKU se retiraron el 30 de septiembre de 2025, por lo que un plan de implementación nuevo no debería depender de Basic. La asignación estática mantiene estable la dirección durante la vida útil del recurso. La asignación dinámica puede cambiar cuando se detiene un recurso o se elimina y se vuelve a crear, según el recurso y la configuración. Si el firewall de un socio incluye una dirección en su lista de permitidas, es importante que la asignación sea estable.

Las opciones de implementación con redundancia de zona o específicas de zona afectan la resiliencia en las regiones compatibles. Una IP pública con redundancia de zona puede prestarse desde varias zonas de disponibilidad; una dirección zonal está asociada a una zona concreta. Comprueba la disponibilidad regional y la compatibilidad con zonas del servicio asociado antes de elegir. Una dirección pública resiliente por sí sola no hace que la aplicación sea resiliente. El frontend, el backend, los sondeos de estado y el diseño de conmutación por error también deben tolerar la falla de una zona o instancia.

### Compara las decisiones de asignación

| Opción de diseño | Úsala cuando | Comprueba antes de aprobar |
| --- | --- | --- |
| Prefijo de VNet más grande | Varias subredes y cargas de trabajo futuras necesitan espacio | Superposición con redes conectadas y escala de rutas |
| Subred más pequeña | Un servicio de alcance limitado tiene una necesidad de direcciones conocida y estable | Las cinco direcciones IPv4 reservadas por Azure y los requisitos mínimos del servicio |
| IP pública estática | Los registros DNS, las listas de permitidas de socios o una entrada estable dependen de la dirección | Compatibilidad de la SKU, compatibilidad regional y de zona |
| IP pública dinámica | El consumidor no necesita una dirección fija | Si detener, volver a implementar o reasignar cambia la dirección |
| Prefijo de VNet adicional | La asignación existente necesita una ampliación planificada | Superposición con redes emparejadas y VPN, restricciones de ubicación de subredes |

## Cómo funciona en la práctica

El equipo de redes tiene disponible 10.80.0.0/16 para una nueva región de producción. El centro de datos usa 10.0.0.0/8, por lo que ese candidato se superpone y debe descartarse. IPAM confirma que 172.22.0.0/16 no está en uso en las conexiones actuales ni planificadas. El equipo asigna 172.22.0.0/20 al concentrador y 172.22.16.0/20 al primer radio de aplicaciones. El radio necesita una subred de aplicaciones, una subred de puntos de conexión privados y espacio para una futura subred de integración.

Un /24 proporciona 256 direcciones IPv4 en total y 251 asignables por Azure. Es generoso para el primer nivel de aplicación, pero puede ser innecesariamente amplio si la subred está destinada solo a un grupo pequeño y fijo de dispositivos. Un /27 proporciona 32 direcciones en total y 27 asignables. El equipo comprueba la escala prevista y los requisitos del servicio antes de elegir un prefijo; no considera que la cantidad de máquinas virtuales de la implementación inicial sea la estimación completa de capacidad.

El siguiente comando de Azure CLI crea la VNet y dos subredes iniciales. Usa prefijos explícitos para que los revisores puedan comparar el plan implementado con el registro de IPAM. El ejemplo es ilustrativo y supone que el grupo de recursos ya existe y que la región admite los servicios planificados.

```bash
az network vnet create \
  --resource-group rg-network-prod \
  --name vnet-prod-east \
  --location eastus \
  --address-prefixes 172.22.16.0/20 \
  --subnet-name snet-app \
  --subnet-prefixes 172.22.16.0/24

az network vnet subnet create \
  --resource-group rg-network-prod \
  --vnet-name vnet-prod-east \
  --name snet-private-endpoints \
  --address-prefixes 172.22.17.0/24
```

Antes de la implementación, la persona revisora verifica los rangos con IPAM y confirma que ninguna subred existente usa alguno de los dos prefijos. La subred de puntos de conexión privados se mantiene separada deliberadamente porque sus requisitos de directiva de red pueden diferir de los de la subred de aplicaciones. El equipo registra un bloque 172.22.18.0/24 reservado para la futura integración, en lugar de crear una subred vacía sin responsable ni propósito.

Si una aplicación accesible desde Internet necesita un frontend estable, el equipo crea una IP pública estática Standard y la asocia al servicio de entrada elegido. Una dirección estable simplifica el DNS y las listas de permitidas de socios, pero el recurso de IP pública debe ser compatible con ese servicio y esa región. La revisión de la implementación también comprueba si hay disponible un frontend con redundancia de zona y si el backend cuenta con una conmutación por error independiente basada en el estado de salud.

:::predict El rango de VNet propuesto `10.40.0.0/16` se solapa con un rango de un socio que debe conectarse por VPN, mientras que IPAM confirma que `172.22.0.0/16` no está en uso. ¿Qué decisión de direccionamiento debería exigir el revisor antes de la implementación?

Rechace el rango solapado y use el plan aprobado no solapado `172.22.0.0/16`. Asigne prefijos distintos al hub y a las redes spoke, reserve una subred aparte para Private Endpoints y documente un bloque reservado para futuras integraciones. Antes de aprobar, vuelva a comprobar en IPAM todos los rangos actuales y previstos de socios, sucursales, contenedores y VNet.
:::

```oca-lab
{
  "id": "az700-core1-address-plan-v1",
  "type": "branch",
  "title": "Resolver el conflicto del plan de direccionamiento",
  "start": "overlap",
  "nodes": {
    "overlap": {
      "prompt": "El borrador `10.40.0.0/16` se solapa con un rango de un socio necesario para la conectividad VPN. ¿Qué debería hacer el revisor?",
      "choices": [
        {
          "label": "Mantener `10.40.0.0/16` porque el socio usa otro grupo de recursos.",
          "verdict": "avoid",
          "outcome": "La colisión de direcciones persiste y puede volver ambigua la selección de rutas.",
          "explain": "Los límites entre grupos de recursos no cambian el enrutamiento de direcciones ni eliminan el solapamiento."
        },
        {
          "label": "Rechazar el solapamiento y aprobar un rango no solapado solo después de que IPAM lo confirme para todas las conexiones previstas.",
          "verdict": "best",
          "outcome": "El plan de VNet puede conectarse sin rutas ambiguas hacia el socio.",
          "explain": "La opción solapada entra en conflicto con un par VPN identificado; IPAM y el inventario completo de conexiones determinan si hay una alternativa disponible.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "IPAM confirma que `172.22.0.0/16` no está en uso. ¿Qué debería incluir el plan final?",
      "choices": [
        {
          "label": "Asignar todo el rango a una sola subred de aplicación y revisar los límites de los servicios después de la implementación.",
          "verdict": "avoid",
          "outcome": "Las necesidades de servicios dedicados y el crecimiento futuro quedarían sin límites revisados.",
          "explain": "El tamaño y la finalidad de las subredes deben planificarse antes de la implementación, incluidos los requisitos de directivas para Private Endpoint y la escala prevista."
        },
        {
          "label": "Asignar prefijos revisados al hub y a las redes spoke, reservar una subred aparte para Private Endpoint y documentar espacio para futuras integraciones.",
          "verdict": "best",
          "outcome": "El plan aprobado deja espacio explícito para los servicios de red actuales y previstos.",
          "explain": "El ejemplo de la lección usa rangos `/20` distintos para el hub y las redes spoke, y reserva un `/24` para integración en lugar de crear una subred sin responsable."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- Contar todas las direcciones de una subred como asignables. Resta del total de cada subred las cinco direcciones IPv4 que reserva Azure.
- Planificar solo el lado de Azure de una VPN. Haz un inventario de los rangos de socios, sucursales, contenedores y VNets futuras antes de elegir los prefijos.
- Permitir que se superpongan prefijos de subred porque están en distintos grupos de recursos. Los límites de los grupos de recursos no cambian el enrutamiento IP.
- Usar una IP pública cuando un punto de conexión privado o una entrada administrada se ajusta mejor al requisito. La accesibilidad pública amplía la superficie de ataque y puede complicar los controles.
- Elegir una dirección dinámica para un punto de conexión incluido en la lista de permitidas de un socio. Usa una asignación estable cuando el consumidor dependa de que la dirección permanezca fija.
- Suponer que una IP pública con redundancia de zona, por sí sola, proporciona disponibilidad a la aplicación. Comprueba también el diseño de conmutación por error del frontend y el backend.
:::

:::exam-lens Enfoque del examen
- Calcula la capacidad IPv4 asignable después de las cinco direcciones que reserva Azure.
- Identifica la superposición de direcciones entre VNets y redes conectadas como un impedimento de diseño.
- Elige prefijos de direcciones que dejen espacio para las subredes y el crecimiento planificado de los servicios.
- Distingue los espacios de direcciones de las VNets de los prefijos más pequeños asignados a las subredes.
- Elige el comportamiento estático o dinámico y zonal o con redundancia de zona de las IP públicas según la dependencia y la necesidad de resiliencia indicadas.
:::

## Resumen

- Haz un inventario de todas las redes conectadas y planificadas antes de asignar prefijos a las VNets.
- Mantén sin superposiciones los espacios de direcciones de las VNets y sus subredes.
- Azure reserva cinco direcciones IPv4 en cada subred.
- Dimensiona las subredes según la escala esperada de los servicios y los requisitos mínimos documentados.
- Usa recursos de IP pública solo cuando exista un requisito definido de entrada o salida.
- Adapta la SKU, el método de asignación y la elección de zona de la IP pública al servicio y a quienes lo utilizan.
