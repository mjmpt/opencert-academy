---
id: az700-l-private-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-2
lang: es
title: Controla el acceso a los servicios de Azure con puntos de conexión de servicio y directivas de puntos de conexión
summary: Usa puntos de conexión de servicio de subred para identificar el tráfico de red virtual de confianza y limita después el acceso admitido
  a Azure Storage con directivas de puntos de conexión de servicio.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
  title: Azure virtual network service endpoints overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - secure and direct connectivity to Azure services over an optimized route
  - secure critical Azure service resources exclusively to your virtual networks
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
  title: Virtual network service endpoint policies for Azure Storage (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Endpoint policies allow you to specify the Azure Storage accounts
  - restricts access to all the other storage accounts
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
  title: Create and associate service endpoint policies (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - enable service endpoint for Azure Storage
  - Create a service endpoint policy to allow access only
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
Un equipo regional de análisis ejecuta trabajadores por lotes en una subred y escribe informes en Azure Storage. Los trabajadores también necesitan leer una cuenta de configuración compartida. En una revisión de seguridad se descubre que la subred puede llegar a otras cuentas de Storage de la misma región, lo que crea una vía evitable de exfiltración de datos. El cambio de red debe restringir la subred a las cuentas aprobadas sin modificar las aplicaciones para que usen direcciones de punto de conexión privado.
:::

## Lo que necesitas saber

### Los puntos de conexión de servicio identifican una subred ante un servicio de Azure

Un punto de conexión de servicio se habilita para un servicio en una subred de una red virtual. Extiende la identidad de la subred a ese servicio de Azure admitido a través de la red troncal de Azure. Cuando una carga de trabajo se conecta al punto de conexión público del servicio, Azure puede asociar el tráfico con la red virtual y la subred de origen. El recurso del servicio puede entonces usar su firewall de red para permitir esa subred y denegar otras fuentes de red.

Esto cambia la identidad de red que usa el firewall del servicio. No coloca una dirección IP privada de la cuenta de Storage en la red virtual. La aplicación sigue usando el nombre de host normal del servicio y la dirección del punto de conexión público. El tráfico permanece en la red de Microsoft después de salir de la red virtual, pero el diseño de punto de conexión de servicio no debe describirse como un punto de conexión privado ni como un mecanismo de traducción de direcciones.

Los puntos de conexión de servicio se configuran por subred y por servicio. Habilitar un punto de conexión para Microsoft.Storage no concede acceso automáticamente a todas las cuentas de Storage. Hace que la identidad de la subred esté disponible para las reglas de acceso de red admitidas. El firewall de la cuenta de Storage aún necesita una regla que permita la red virtual o subred prevista. Una subred puede tener varios puntos de conexión de servicio para distintos servicios de Azure.

Las directivas de puntos de conexión de servicio añaden un control más específico para Azure Storage. Una directiva asociada a la subred puede especificar los ID de recurso de Storage permitidos. Sin ese filtro, un punto de conexión de servicio y una regla del firewall de Storage cuyo ámbito sea una red virtual aún pueden permitir el acceso a cuentas de Storage que no estén en la lista aprobada, según las reglas de red de la cuenta. La directiva limita el tráfico saliente de la subred a los recursos de Storage configurados. Considérala un límite de salida y mantén el firewall de la cuenta de Storage alineado con el mismo diseño de red aprobado.

### Separa los controles según dónde se aplican

La subred aloja la configuración del punto de conexión y la directiva de puntos de conexión de servicio. La cuenta de Storage de destino tiene su propia configuración de acceso a la red. Estos controles responden a preguntas distintas. La directiva de subred indica a qué recursos de Storage admitidos puede llegar el tráfico de esa subred. El firewall de destino indica qué redes pueden llegar a esa cuenta. Ambos lados deben permitir el flujo previsto.

Las directivas de puntos de conexión son específicas de cada servicio. La función de directivas documentada cubre Azure Storage. No supongas que el mismo objeto de directiva filtra Key Vault, SQL Database o tráfico arbitrario de Internet. Para destinos que requieran direcciones privadas o un comportamiento de DNS privado, evalúa Private Link y los puntos de conexión privados por separado. Para el tráfico general de la subred, usa grupos de seguridad de red, enrutamiento y otros controles de salida adecuados.

| Control | Se aplica en | Decisión principal | Direccionamiento que ve la aplicación |
| --- | --- | --- | --- |
| Punto de conexión de servicio | Subred y firewall del servicio de destino | ¿Es esta subred una fuente de red permitida? | Punto de conexión público y nombre de host del servicio |
| Directiva de punto de conexión de servicio | Subred | ¿A qué recursos de Storage admitidos puede llegar esta subred? | Punto de conexión público y nombre de host del servicio |
| Punto de conexión privado | Subred de red virtual y recurso de vínculo privado | ¿Pueden los clientes llegar al servicio mediante su punto de conexión privado? | IP privada a través del diseño de DNS del punto de conexión |
| Grupo de seguridad de red | Subred o interfaz de red | ¿Qué flujos de IP, protocolo y puerto están permitidos? | No proporciona una lista de recursos permitidos específica del servicio |

Una directiva de punto de conexión resulta útil cuando una subred necesita conectividad mediante un punto de conexión de servicio, pero no debe tener acceso amplio a cuentas de Storage. Un punto de conexión privado es una opción distinta cuando el diseño requiere una ruta con IP privada a un recurso de servicio específico. No elijas basándote únicamente en la palabra "privado" de un requisito. Determina si el requisito se refiere a la identidad de la subred, a los recursos de destino permitidos o al direccionamiento privado.

### Definiciones de directiva y ámbito de recursos

Una directiva de punto de conexión de servicio contiene definiciones que identifican un servicio y los recursos del servicio permitidos por la directiva. Para Storage, las entradas de recursos usan ID de recurso de Azure. Esto es más preciso que una etiqueta de servicio de NSG, como una etiqueta regional de Storage. Una etiqueta de servicio puede agrupar un conjunto amplio de direcciones de servicio; no identifica una sola cuenta. Una definición de directiva puede especificar las cuentas aprobadas.

La directiva no sustituye la identidad ni la autorización de datos. Una ruta de red permitida no concede acceso a blobs a una identidad administrada ni a un usuario. A la inversa, los permisos RBAC correctos no hacen que funcione una ruta de red bloqueada. La conectividad de red y la autorización del plano de datos siguen siendo comprobaciones separadas. Planifica ambas al solucionar problemas de una aplicación que recibe un error de autorización o conectividad.

## Cómo funciona en la práctica

Supongamos que la subred `analytics` de `vnet-data-east` tiene dos cuentas de Storage aprobadas: `streporting` y `stconfig`. El cambio se limita a esta subred. Primero, registra la configuración actual del punto de conexión y de la directiva de la subred, confirma que ambas cuentas de Storage pertenecen al entorno previsto e identifica los destinos actuales de las aplicaciones. Los cambios en el acceso de red pueden interrumpir las cargas de trabajo, así que programa una ventana de cambio y conserva la configuración anterior para la reversión.

Habilita el punto de conexión de servicio Microsoft.Storage en la subred. En el portal de Azure, abre la red virtual, elige Subnets, abre `analytics` y selecciona Microsoft.Storage en los puntos de conexión de servicio. Guarda la subred. Después, crea una directiva de puntos de conexión de servicio con una definición para los ID de recurso de Storage aprobados. Asocia esa directiva a `analytics`. La secuencia exacta en el portal puede variar a medida que evoluciona la interfaz, así que verifica la configuración resultante de la subred en lugar de confiar solo en una notificación de guardado correcto.

Una secuencia ilustrativa de Azure CLI es:

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

La directiva y sus definiciones deben existir antes de asociarlas. Una definición usa un ID de recurso, no el nombre para mostrar de una cuenta. Un ejemplo de ID de recurso es:

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

El identificador anterior es ilustrativo. Sustitúyelo por los valores reales de suscripción, grupo de recursos y cuenta de la implementación. Valida que el servicio de la definición de directiva sea Microsoft.Storage y que cada ID de recurso corresponda a una cuenta aprobada. No copies un identificador de ejemplo en producción.

A continuación, configura las reglas de acceso de red de cada cuenta de Storage para aceptar la red virtual o subred según lo requiera el diseño. La directiva del punto de conexión por sí sola no es la regla del firewall de destino. Confirma que la identidad administrada de la carga de trabajo, u otra identidad aprobada, tenga los permisos de datos necesarios. Prueba las lecturas desde `stconfig` y las escrituras en `streporting`. Luego prueba una solicitud controlada a una cuenta no aprobada y confirma que la directiva de red la bloquea.

La verificación debe observar tanto la ruta permitida esperada como la ruta denegada. Comprueba el punto de conexión de la subred y la asociación de la directiva, la configuración de red de Storage y los registros de la aplicación. Si falla una solicitud a una cuenta válida, investiga por separado la resolución DNS, la selección de rutas, las reglas del firewall de Storage, la asociación de la directiva y la autorización de identidad. Evita las reglas de permiso temporales y amplias durante el diagnóstico. Si el proceso de cambio aprobado requiere una, elimínala antes de cerrar el cambio.

### Secuencia de decisión de ejemplo

1. El requisito indica que una subred debe acceder a una cuenta de Storage mediante la ruta del punto de conexión de servicio. Habilita Microsoft.Storage en esa subred.
2. El requisito especifica una lista de cuentas aprobadas. Añade esos ID de recurso a la definición de la directiva del punto de conexión.
3. La cuenta de Storage debe aceptar la subred. Configura la regla de red de la cuenta en consecuencia.
4. La carga de trabajo sigue necesitando derechos en el plano de datos. Asigna y verifica su rol de datos de Storage u otra autorización aprobada.
5. Prueba una cuenta permitida y otra que no esté en la lista desde la misma subred.

Esta secuencia mantiene explícitos los controles. Una conexión correcta a una cuenta aprobada no demuestra que el destino no aprobado esté bloqueado. Una solicitud bloqueada por sí sola no demuestra que la cuenta prevista esté correctamente autorizada.

:::predict Una subred de almacenamiento usa un punto de conexión de servicio y su NSG permite la carga de trabajo, pero una prueba puede acceder a más cuentas de almacenamiento que las dos aprobadas para esta aplicación. ¿Qué control adicional debería verificar el responsable?
Comprueben la directiva de punto de conexión de servicio de Azure Storage aplicada a la subred y confirmen que solo incluya los recursos aprobados. Un punto de conexión de servicio identifica la subred ante el servicio; por sí solo no limita esa subred a dos cuentas. Prueben el acceso a una cuenta aprobada y a otra no aprobada, y registren ambos resultados. Mantengan separada la evidencia de DNS, rutas, NSG y directiva del servicio para no confundir una ruta correcta con la autorización del recurso.
:::

```oca-lab
{
  "id": "az700-storage-endpoint-policy-scope",
  "type": "branch",
  "title": "Limitar el acceso mediante el punto de conexión de servicio al almacenamiento aprobado",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La subred de la aplicación tiene habilitado el punto de conexión de servicio de Azure Storage, pero una prueba puede acceder a más cuentas de almacenamiento que las dos aprobadas para esta carga de trabajo. ¿Qué debería cambiar el responsable?",
      "choices": [
        {
          "label": "Agregar reglas de permiso más amplias al NSG para las cuentas aprobadas y suponer que limitan el destino del servicio de almacenamiento.",
          "verdict": "avoid",
          "outcome": "El cambio del NSG no expresa la lista de recursos permitidos requerida para Azure Storage.",
          "explain": "Los NSG filtran flujos de red. Usen la directiva admitida del punto de conexión de servicio para definir el alcance de los recursos y mantengan el NSG como control de flujo independiente."
        },
        {
          "label": "Apliquen a la subred una directiva de punto de conexión de servicio que permita solo los recursos de almacenamiento aprobados. Después, prueben los destinos permitidos y denegados.",
          "verdict": "best",
          "outcome": "El servicio puede identificar la subred y la directiva reduce el alcance de los recursos de almacenamiento permitidos.",
          "explain": "Un punto de conexión de servicio por sí solo no limita la subred a cuentas seleccionadas. La directiva del punto de conexión aporta ese límite adicional de recursos. Verifiquen tanto el acceso permitido como el denegado.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Tras asociar la directiva, el lote aprobado sigue fallando, mientras que se deniega el acceso a la cuenta ajena. ¿Qué debería verificarse antes de cambiar la lista de permitidos?",
      "choices": [
        {
          "label": "Agregar temporalmente todas las cuentas de almacenamiento para que termine el lote y revisar la directiva después.",
          "verdict": "avoid",
          "outcome": "El cambio temporal elimina el límite que se está investigando y puede quedar aplicado.",
          "explain": "No amplíen el acceso para ocultar una discrepancia de configuración. Mantengan intacto el conjunto aprobado mientras comprueban la subred de origen y la asociación de la directiva."
        },
        {
          "label": "Confirmen que la carga de trabajo use la subred donde están configurados el punto de conexión y la directiva. Verifiquen también los identificadores de recursos aprobados.",
          "verdict": "best",
          "outcome": "El responsable puede encontrar una discrepancia de ubicación o identificador sin ampliar el acceso a otras cuentas.",
          "explain": "La directiva se aplica en la subred y al alcance de recursos configurados. Comprueben la ruta de origen real y los identificadores aprobados antes de editar la lista de permitidos."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar un punto de conexión de servicio como un punto de conexión privado.** La aplicación sigue conectándose al nombre de host del servicio y al punto de conexión público. Elige Private Link cuando se requiera direccionamiento de punto de conexión privado.
- **Suponer que el punto de conexión, por sí solo, bloquea el acceso a la cuenta.** Configura el firewall del servicio de destino. El punto de conexión proporciona la identidad de la subred para ese control.
- **Usar una etiqueta de servicio regional como lista de cuentas permitidas.** Una etiqueta regional puede representar muchas direcciones de servicio. Usa las definiciones de recursos de la directiva de puntos de conexión admitida para crear una lista de recursos de Storage permitidos.
- **Asociar una directiva a la subred equivocada.** La directiva filtra el tráfico de la subred asociada. Verifica la red virtual y la subred exactas después de la implementación.
- **Suponer que el permiso de red concede acceso a los datos.** Los controles de red y la autorización de Storage son independientes. Comprueba ambas capas.
- **Aplicar por analogía la función de directiva de Storage a otro servicio.** Verifica que el servicio admita directivas de puntos de conexión antes de diseñar una solución que dependa de esa función.
:::

:::exam-lens Enfoque del examen
- Reconoce que un punto de conexión de servicio asocia la identidad de una subred con el tráfico de servicios de Azure admitidos.
- Distingue el punto de conexión de servicio de un punto de conexión privado según el modelo de direccionamiento y conexión.
- Elige una directiva de puntos de conexión de servicio cuando se deba limitar el acceso saliente a Azure Storage a recursos específicos.
- Identifica la asociación de la subred y el firewall de destino como puntos de configuración distintos.
- Mantén el filtrado de red separado de la autorización de datos basada en identidad.
:::

## Resumen

- Un punto de conexión de servicio extiende la identidad de una subred a un servicio de Azure admitido a través de la red troncal de Azure.
- Con un punto de conexión de servicio se siguen usando el nombre de host del servicio y su punto de conexión público.
- Una directiva de puntos de conexión de servicio puede limitar el tráfico saliente de la subred a recursos de Azure Storage especificados.
- Configura tanto el lado de la subred como las reglas de red de la cuenta de Storage.
- Valida tanto un destino permitido como uno que no esté en la lista.
- El acceso de red no sustituye la autorización de datos de Storage.
