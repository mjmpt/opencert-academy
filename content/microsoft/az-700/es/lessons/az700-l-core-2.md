---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: es
title: Configurar la resolución de nombres de VNet y las zonas DNS
summary: Elegir DNS proporcionado por Azure o DNS personalizado para una VNet, configurar el comportamiento de resolución de nombres y usar zonas
  DNS públicas y privadas para el espacio de nombres adecuado.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
  title: Azure Virtual Network name resolution (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure virtual networks support multiple name resolution methods
- url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
  title: Azure Private DNS overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Private DNS manages and resolves domain names in the virtual network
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
Una organización minorista traslada una capa web y una base de datos a una nueva VNet spoke. Los servidores web pueden resolver sitios web públicos, pero no pueden resolver el nombre privado de la base de datos, mientras que los usuarios de las sucursales siguen dependiendo de un servidor DNS local para los nombres internos. Necesita un diseño de resolución de nombres que funcione dentro de Azure y a través del límite híbrido.
:::

## Lo que necesita saber

### DNS es una dependencia distinta de la conectividad IP

Una ruta correcta no garantiza que una aplicación pueda encontrar su destino. La resolución de nombres traduce un nombre como `orders-db.internal.example` a una dirección. Un cliente puede tener conectividad de red y aun así fallar porque consulta al resolvedor incorrecto, no tiene un vínculo con la zona o recibe un registro del punto de conexión equivocado.

De manera predeterminada, las máquinas virtuales de Azure usan el DNS proporcionado por Azure para la resolución de nombres. Este DNS puede resolver nombres de host dentro de una VNet y nombres públicos. El resolvedor de la plataforma Azure usa la dirección especial 168.63.129.16. Esa dirección es una IP virtual de la plataforma, no una dirección normal de máquina virtual que deba asignarse a una subred. La resolución de nombres proporcionada por Azure es práctica para escenarios básicos de VNet, pero no hace que las zonas privadas locales arbitrarias sean visibles automáticamente para las cargas de trabajo de Azure.

Una VNet puede usar DNS proporcionado por Azure o direcciones IP de servidores DNS personalizados. La configuración de DNS se aplica a las máquinas virtuales de la VNet. Cuando cambia la configuración de DNS de la VNet, las máquinas virtuales existentes pueden necesitar renovar la concesión DHCP o reiniciarse antes de usar la nueva configuración del resolvedor. Las máquinas virtuales nuevas reciben esa configuración durante la configuración de red. Planifique el cambio como una actualización que afecta a los clientes, no como una simple edición de una propiedad en el portal.

### Elegir DNS proporcionado por Azure o DNS personalizado

Use DNS proporcionado por Azure cuando las cargas de trabajo necesiten una resolución sencilla de nombres de host de la VNet y de nombres públicos, y no haya ningún requisito de consultar una plataforma DNS corporativa central. Use DNS personalizado cuando la organización necesite reenvío condicional específico, espacios de nombres de directorio integrados, filtrado o una política centralizada del resolvedor. Un resolvedor personalizado puede ser una máquina virtual con un servidor DNS, un servidor local accesible mediante conectividad o Azure DNS Private Resolver.

Cuando una VNet usa servidores DNS personalizados, esos servidores deben ser accesibles y estar configurados para resolver todos los espacios de nombres necesarios. Un servidor que solo conoce las zonas corporativas puede interrumpir las consultas públicas si no reenvía las zonas desconocidas a un resolvedor recursivo adecuado. Del mismo modo, un resolvedor que conoce los nombres públicos pero no las zonas privadas de Azure impide que las aplicaciones encuentren las direcciones de servicios privados. Documente la ruta de consulta de cada espacio de nombres.

### Zonas DNS públicas

Las zonas públicas de Azure DNS alojan registros autoritativos que se publican en el sistema DNS público. Crear una zona pública en Azure no delega por sí solo un dominio a Azure. El registrador del dominio o la zona DNS principal debe dirigir sus registros de servidor de nombres a los servidores de nombres asignados a la zona de Azure DNS. Hasta que exista esa delegación, los resolvedores externos pueden seguir consultando al proveedor autoritativo anterior.

Un registro público debe dirigir a los clientes al punto de conexión público previsto. Para un servicio con una interfaz pública estable, un registro A o AAAA puede hacer referencia a una dirección. Un conjunto de registros de alias puede hacer referencia a recursos de Azure compatibles y, en los casos admitidos, evitar una dirección codificada de forma fija. Los registros DNS no crean el recurso de destino ni conceden acceso de red. El punto de conexión debe existir, aceptar el tráfico y usar un certificado que coincida con el nombre de host solicitado cuando se utilice TLS.

### Zonas DNS privadas y vínculos de VNet

Las zonas DNS privadas de Azure proporcionan resolución de nombres dentro de las redes virtuales vinculadas sin exponer esos registros a la jerarquía DNS pública. Una zona privada es útil para descubrir servicios entre cargas de trabajo privadas y para asociar un nombre de servicio privado con la dirección de un punto de conexión privado. Antes de que las máquinas virtuales de una VNet puedan resolver sus registros mediante el DNS proporcionado por Azure, la zona privada debe estar vinculada a esa VNet.

Una zona DNS privada puede vincularse a varias VNets, incluidas VNets de distintas suscripciones cuando los permisos y la configuración lo permiten. El vínculo de VNet establece el ámbito de resolución. No empareja las VNets, no crea rutas ni autoriza conexiones de aplicaciones. Una máquina virtual puede resolver un nombre privado y aun así no poder acceder a esa dirección si no existe una ruta de red o un permiso de firewall.

El registro automático es una propiedad de un vínculo de zona privada que permite registrar automáticamente los registros de máquinas virtuales compatibles. No es un mecanismo general de registro para todos los recursos de Azure. Una zona privada usada para DNS de Private Endpoint tiene su propio patrón de integración. No habilite el registro automático solo porque la zona sea privada. Siga los nombres de zona y los patrones de vínculo documentados para el servicio, a fin de evitar registros en conflicto.

### Comprender la ruta de resolución

En una máquina virtual de Azure que usa el DNS proporcionado por Azure, una consulta para un nombre de zona privada obtiene respuesta cuando la zona correspondiente está vinculada a la VNet y existe el registro. Si la VNet usa DNS personalizado, los clientes envían la consulta a ese servidor. Entonces, el servidor personalizado necesita una ruta de reenvío o alojamiento para resolver el espacio de nombres privado de Azure. Vincular la zona privada no redirige automáticamente las consultas desde un servidor DNS personalizado cualquiera.

Una arquitectura DNS suele necesitar más de un espacio de nombres: registros públicos para clientes, registros privados para puntos de conexión de servicios internos y registros corporativos administrados localmente. Decida qué resolvedor es autoritativo para cada zona y qué resolvedor reenvía consultas a otro. Evite crear la misma zona privada por separado en varios lugares con registros incoherentes. Las copias autoritativas en conflicto producen respuestas diferentes según la ruta del cliente.

### Comparar tipos de zona y opciones de resolvedor

| Opción | Visibilidad y función | Uso habitual |
| --- | --- | --- |
| DNS proporcionado por Azure | Resolvedor de la plataforma Azure para consultas de nombres de VNet y nombres públicos | Cargas de trabajo básicas de Azure sin políticas personalizadas |
| Servidor DNS personalizado | Resolvedor elegido por la organización y configurado en la VNet | Zonas corporativas, reenvío condicional o controles centralizados |
| Zona pública de Azure DNS | Registros públicos autoritativos después de configurar la delegación | Registros de dominios accesibles desde Internet |
| Zona DNS privada de Azure | Registros privados visibles mediante VNets vinculadas | Nombres internos y registros de puntos de conexión privados |
| DNS Private Resolver | Puntos de conexión administrados para el reenvío DNS entrante y saliente | Resolución híbrida sin administrar máquinas virtuales DNS |

## Cómo funciona en la práctica

El equipo minorista elige una zona privada llamada `internal.example` para los registros de las cargas de trabajo y la vincula a la VNet de la aplicación. Mantiene configurado el DNS proporcionado por Azure para la VNet. El equipo crea un registro A para `orders-db.internal.example` que apunta a la dirección privada de la base de datos y lo valida desde una máquina virtual de la VNet vinculada. También confirma por separado que una ruta y una regla de seguridad de red permiten que la aplicación se conecte a esa dirección.

Se puede crear un vínculo de VNet con Azure CLI. El ejemplo supone que ambos recursos ya existen y que el operador tiene permiso para vincular la VNet a la zona.

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

La opción `registration-enabled` se elige de forma deliberada. La zona se usa para registros de aplicaciones y registros de puntos de conexión privados, no para el registro automático de nombres de host de máquinas virtuales. Luego, el administrador de DNS crea o administra los conjuntos de registros necesarios mediante el flujo de trabajo documentado para la zona. Una prueba desde una máquina virtual de Azure usa `nslookup orders-db.internal.example` y comprueba tanto el registro devuelto como el resolvedor que respondió.

Para los usuarios de las sucursales, la organización no puede suponer que vincular una zona privada a la VNet de Azure cambiará el comportamiento del DNS local. El diseño debe proporcionar una ruta de reenvío, que se explica en la siguiente lección con Azure DNS Private Resolver. Durante la implementación, haga pruebas desde cada tipo de cliente: una máquina virtual de Azure que use el DNS proporcionado por Azure, una máquina virtual que use la configuración actual de DNS personalizado y una estación de trabajo local. Una consulta correcta desde un cliente no demuestra que las otras rutas de consulta estén configuradas.

Para un dominio público de clientes, el equipo aloja la zona pública en Azure DNS solo después de coordinar la delegación autoritativa de servidores de nombres. Verifica el registro público desde un resolvedor externo y comprueba que el punto de conexión de destino y el certificado TLS estén listos. Los registros privados y públicos pueden usar nombres relacionados, pero el equipo trata sus zonas autoritativas y la visibilidad para los clientes como decisiones de diseño separadas.

:::predict La capa web resuelve nombres públicos, pero una VM en la nueva red spoke no puede resolver `orders-db.internal.example`; la base de datos tiene la dirección privada `10.22.4.10`. ¿Qué debería verificar primero el responsable de DNS?

Confirme que la zona DNS privada `internal.example` contiene el registro A previsto y está vinculada a la VNet de la aplicación. Resuelva el nombre desde una VM de esa VNet vinculada; después, compruebe por separado el enrutamiento y la seguridad de red si no se puede acceder a la dirección privada devuelta. Resolver nombres públicos no demuestra que exista el registro de la zona privada ni el vínculo con la VNet.
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "Distinguir la resolución de nombres privados de la conectividad",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "Los nombres públicos se resuelven desde la red spoke, pero `orders-db.internal.example` no. ¿Cuál es la mejor primera comprobación de DNS?",
      "choices": [
        {
          "label": "Verifique el registro A en `internal.example`, confirme que la zona esté vinculada a la VNet de la aplicación y pruebe la resolución desde allí.",
          "verdict": "best",
          "outcome": "El resultado muestra si la VM puede recibir la dirección privada prevista de la base de datos.",
          "explain": "Un registro de zona privada es visible para una VNet mediante el vínculo adecuado; que DNS público funcione no demuestra que exista la configuración privada.",
          "next": "path"
        },
        {
          "label": "Sustituir el diseño DNS de la VNet por un registro público para la base de datos privada.",
          "verdict": "avoid",
          "outcome": "El cambio expondría un diseño de resolución de nombres incorrecto y no haría visible la zona privada.",
          "explain": "El escenario requiere resolución privada de nombres para una dirección privada de base de datos."
        }
      ]
    },
    "path": {
      "prompt": "La VM vinculada ya resuelve el nombre como `10.22.4.10`, pero la conexión de la aplicación sigue fallando. ¿Qué evidencia debería revisar el equipo a continuación?",
      "choices": [
        {
          "label": "Añadir otra copia del mismo registro A antes de comprobar la ruta de red.",
          "verdict": "avoid",
          "outcome": "El registro duplicado no resuelve el fallo de conexión con la dirección obtenida.",
          "explain": "Una vez resuelta la dirección prevista, la cuestión pendiente es la conectividad de red, no los datos DNS duplicados."
        },
        {
          "label": "Revise la ruta efectiva y la regla de seguridad de red aplicable al flujo entre la aplicación y la base de datos.",
          "verdict": "best",
          "outcome": "El equipo puede distinguir entre una resolución DNS correcta y un fallo de conectividad independiente.",
          "explain": "Una respuesta privada correcta no demuestra que haya una ruta permitida ni una conexión TCP."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- Suponer que la configuración de DNS crea rutas. La resolución devuelve una dirección; las rutas y las reglas de firewall siguen controlando si el cliente puede acceder a ella.
- Cambiar la configuración de los servidores DNS de una VNet y esperar que todas las máquinas virtuales en ejecución cambien de inmediato. Planifique la renovación de DHCP o el reinicio de la máquina virtual, según corresponda.
- Vincular una zona DNS privada y esperar que un servidor DNS personalizado la consulte automáticamente. Configure una ruta de reenvío para los clientes que usan resolvedores personalizados.
- Crear una zona pública sin actualizar la delegación del dominio principal o del registrador. La zona no es autoritativa en Internet hasta que se delega.
- Habilitar el registro automático de una zona privada para un caso de uso que requiere registros de servicio explícitos. Use el comportamiento de registro adecuado para el propósito de la zona.
- Suponer que el DNS proporcionado por Azure resuelve todos los espacios de nombres privados corporativos. Proporcione un diseño de reenvío personalizado o administrado para esas zonas.
:::

:::exam-lens Enfoque del examen
- Elegir DNS proporcionado por Azure o DNS personalizado según las fuentes de nombres y los requisitos de las políticas.
- Distinguir las zonas públicas autoritativas de las zonas privadas vinculadas a VNets.
- Identificar qué hace un vínculo de VNet y qué no hace.
- Seleccionar el registro automático solo para los escenarios compatibles de registro de máquinas virtuales.
- Seguir la ruta del resolvedor cuando los clientes de Azure y los locales necesitan los mismos nombres privados.
:::

## Resumen

- La resolución de nombres es una dependencia independiente del enrutamiento de red.
- El DNS proporcionado por Azure es el resolvedor predeterminado de la VNet; el DNS personalizado requiere una ruta de consulta completa.
- Las zonas DNS públicas necesitan la delegación del dominio para convertirse en autoritativas externamente.
- Las zonas DNS privadas resuelven nombres a través de VNets vinculadas y se mantienen separadas del DNS público.
- Los vínculos de zona no crean conectividad ni reconfiguran servidores DNS personalizados arbitrarios.
- Pruebe la resolución desde cada ruta de cliente después de cualquier cambio de DNS.
