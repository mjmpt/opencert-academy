---
id: awsscs-l-022
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: es
title: Segmente el tráfico de la VPC según los límites de confianza
summary: Elija límites de subred, grupo de seguridad, ACL de red y firewall que coincidan con los flujos de la aplicación y, luego, verifique
  las rutas resultantes.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design and troubleshoot network security controls
  - Design network segmentation based on security requirements
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - A subnet is a range of IP addresses in your VPC
  - Use route tables to determine where network traffic
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
  title: Security groups
  checked: '2026-12-13'
  expect:
  - A security group controls the traffic that is allowed to reach and leave the resources
  - Security groups are stateful
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
  title: Network ACLs
  checked: '2026-12-13'
  expect:
  - allows or denies specific inbound or outbound traffic at the subnet level
  - NACLs are stateless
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
Una empresa regional de análisis de datos de salud está trasladando un servicio de generación de informes a AWS. Su API pública, los procesos de trabajo de la aplicación y la base de datos comparten actualmente una subred, y una auditoría detectó reglas administrativas temporales que nunca se eliminaron. La solicitud de cambio pide establecer límites que restrinjan el movimiento lateral y, a la vez, mantengan el flujo documentado de API a proceso de trabajo y de proceso de trabajo a base de datos.
:::

## Lo que necesita saber

### Segmente según la confianza y los flujos necesarios

Amazon VPC proporciona una red aislada de forma lógica, cuyas direcciones, subredes, puertas de enlace y rutas usted define. Una subred es un rango de direcciones en una zona de disponibilidad. Los límites de las subredes ayudan a organizar la ubicación y el enrutamiento, pero una subred por sí sola no concede ni deniega el acceso. Las tablas de enrutamiento determinan hacia dónde se dirigen los paquetes. Los grupos de seguridad y las ACL de red deciden si se permite el tráfico en distintos ámbitos. Use estos controles en conjunto, en lugar de tratar una subred privada como una política de acceso.

Comience con un inventario de flujos. Para cada nivel, registre sus clientes, destinos, protocolo, puerto, dirección y motivo de negocio. En este ejemplo, los clientes acceden a la API mediante HTTPS. La API llama a los procesos de trabajo en un puerto de aplicación documentado. Los procesos de trabajo acceden a la base de datos en su puerto de escucha. Los operadores usan una ruta administrativa aprobada. La base de datos no debe aceptar tráfico de clientes solo porque la API sea pública. Nombrar los flujos reales permite detectar conexiones innecesarias antes de escribir las reglas.

Ubique los niveles en subredes según sus necesidades de exposición y enrutamiento. Los balanceadores de carga de acceso público pueden necesitar rutas a una puerta de enlace de Internet. Por lo general, las subredes de aplicación y de datos no necesitan rutas entrantes directas desde Internet. Una subred privada aún puede tener rutas salientes a través de un dispositivo NAT, un punto de conexión u otra conexión de red, por lo que debe inspeccionar su tabla de enrutamiento. «Privada» describe características de enrutamiento y direccionamiento, no garantiza que todas las rutas sean seguras.

### Aplique controles en el ámbito adecuado

Los grupos de seguridad se asocian a recursos o interfaces de red compatibles. Contienen reglas de permiso y son con estado. Cuando se establece una conexión permitida, el tráfico de respuesta se permite automáticamente. Esto resulta adecuado para relaciones entre cargas de trabajo, como permitir que el nivel de API se conecte a un puerto de proceso de trabajo o que el nivel de procesos de trabajo se conecte a un puerto de base de datos. Use referencias al grupo de seguridad del cliente cuando la relación prevista sea entre niveles, en lugar de incorporar direcciones de instancias que pueden cambiar.

Las ACL de red se aplican en los límites de las subredes. Sus listas de reglas entrantes y salientes pueden permitir o denegar tráfico. Las reglas se evalúan en orden ascendente según el número de regla, y la primera coincidencia determina el resultado. No tienen estado, por lo que ambas direcciones de un flujo necesitan reglas adecuadas. Las ACL pueden proporcionar una protección adicional a nivel de subred, como denegar explícitamente un CIDR prohibido, pero hay que configurarlas con cuidado para el tráfico de respuesta y los puertos efímeros. Una ACL restrictiva que omita el tráfico de respuesta puede interrumpir flujos de aplicación que, por lo demás, son correctos.

AWS Network Firewall proporciona protecciones de red administradas para las rutas de tráfico de la VPC cuando se requiere inspección centralizada o una política a nivel de red. Su ubicación y enrutamiento deben diseñarse para que el tráfico atraviese el firewall. Implementar un punto de conexión de inspección no obliga por sí solo a los paquetes a pasar por él. Los grupos de seguridad, las ACL de subred, las rutas y la política del firewall resuelven problemas relacionados, pero distintos. Elija la combinación más sencilla que aplique el límite documentado y que pueda operarse de forma confiable.

### Separe los controles de tráfico norte-sur y este-oeste

El tráfico norte-sur cruza un límite de red, por ejemplo, entre Internet y una VPC o entre un centro de datos y AWS. El tráfico este-oeste se mueve entre cargas de trabajo internas, subredes o VPC. Un punto de entrada público y los niveles de aplicación privados necesitan políticas diferentes. Del mismo modo, que una VPC sea compartida no significa que todas las cargas de trabajo deban comunicarse libremente entre sí.

Cree zonas de confianza explícitas. El nivel perimetral acepta el tráfico de clientes necesario. El nivel de aplicación acepta llamadas de identidades de servicios o perimetrales aprobadas. El nivel de datos acepta conexiones solo de identidades de aplicación designadas. El acceso de administración sigue su propia ruta aprobada, en lugar de una regla amplia de SSH o RDP desde Internet. Esta estructura limita el radio de impacto cuando se compromete un componente y facilita las revisiones, porque cada regla comunica una relación prevista.

### Considere el enrutamiento y el filtrado como una ruta

Para solucionar problemas, trace las rutas de ida y de retorno. Primero, confirme que los rangos de direcciones no se superpongan entre redes conectadas. Luego, inspeccione las tablas de enrutamiento, las puertas de enlace, las conexiones de emparejamiento o de tránsito y las rutas de los dispositivos de red. Después, evalúe las reglas de las ACL de red en ambas direcciones. Por último, inspeccione las reglas de los grupos de seguridad en las interfaces de origen y destino. Un paquete necesita una ruta válida y debe pasar cada control aplicable. Una regla correcta en una capa no compensa la falta de una ruta ni una denegación en otra capa.

| Control | Ámbito y comportamiento | Uso adecuado | Pregunta de revisión |
|---|---|---|---|
| Tabla de enrutamiento | Dirige el tráfico desde una subred o puerta de enlace | Elegir la ruta de red | ¿Este destino tiene una ruta a través del límite previsto? |
| Grupo de seguridad | Nivel de recurso o interfaz, reglas de permiso con estado | Relaciones entre cargas de trabajo | ¿Qué carga de trabajo de origen puede iniciar esta conexión? |
| ACL de red | Nivel de subred, reglas ordenadas de permiso o denegación sin estado | Protección adicional de subred | ¿Están presentes las reglas de ida y retorno, y coincide una regla anterior? |
| Network Firewall | Inspección enrutada y política de red | Inspección centralizada de rutas seleccionadas | ¿Las rutas envían los flujos previstos a través del firewall? |

## Cómo funciona en la práctica

Suponga que el servicio tiene un Application Load Balancer accesible desde Internet en subredes perimetrales, instancias de API en subredes de aplicación y una base de datos en subredes de datos. El propietario documenta HTTPS desde los clientes hasta el balanceador de carga, TCP 8443 desde el balanceador de carga hasta la API y TCP 5432 desde la API hasta la base de datos. Esos valores de puerto corresponden a este ejemplo, no son valores predeterminados de AWS. El equipo de seguridad rechaza una propuesta de regla para la base de datos que permite todo el CIDR de la VPC, porque también autorizaría sistemas no relacionados.

El operador crea grupos de seguridad distintos para los roles perimetral, de API y de base de datos. La regla de la base de datos especifica el grupo de seguridad de la API como origen. La regla de la API permite conexiones al puerto de escucha desde el grupo de seguridad perimetral. El grupo perimetral permite el puerto de escucha público que necesita el servicio. Las reglas de salida se revisan según las dependencias reales, en lugar de asumir silenciosamente que no tienen restricciones. Se comprueban las tablas de enrutamiento de las subredes de aplicación y de datos para confirmar que no tengan rutas directas a Internet imprevistas.

Para usar una ACL de red como límite adicional, el equipo registra las direcciones de solicitud y respuesta. Asigna números de regla que dejen espacio para insertar reglas posteriormente. Una regla de permiso amplia con un número anterior a una denegación específica haría que la denegación posterior no tuviera efecto en el tráfico coincidente. La revisión comprueba la lista ordenada, los rangos de origen y destino, el protocolo y la ruta de respuesta. Si estas reglas se vuelven demasiado complejas, el equipo debe usar grupos a nivel de carga de trabajo para definir la relación y reconsiderar si la ACL aporta una protección significativa.

La implementación se realiza por etapas. Primero, el equipo registra las rutas y reglas actuales. Implementa los nuevos grupos por nivel y valida las comprobaciones de estado y los flujos de aplicación previstos en un entorno de prueba. Luego, comprueba los casos negativos, incluido un intento directo desde una subred de clientes general hasta la base de datos. Durante el cambio en producción, los operadores supervisan el estado de la aplicación y la evidencia del flujo.

Si la API no puede conectarse después del cambio, el operador traza una tupla de cinco elementos: dirección de origen, puerto de origen, dirección de destino, puerto de destino y protocolo. La tabla de enrutamiento confirma el siguiente salto. La ACL se comprueba en ambas direcciones y respetando el orden de las reglas. Se verifican las referencias de los grupos de seguridad y las asociaciones reales con las interfaces de red. VPC Flow Logs puede ayudar a determinar si el tráfico se aceptó o rechazó en los puntos de observación compatibles, pero no sustituye la comprobación de la intención de las rutas ni del estado de la aplicación.

:::predict Verificación de evidencia: La capa de aplicación necesita acceso a la base de datos por un puerto, pero su subred también aloja cargas de trabajo ajenas. ¿Qué límite debe restringir primero el equipo?
Ubique la base de datos y las cargas de trabajo de aplicación en límites que reflejen su nivel de confianza y los flujos necesarios. Permita que el grupo de seguridad de la aplicación llegue a la base de datos por el puerto requerido y luego revise las rutas de la subred y las reglas de la ACL de red para detectar rutas no deseadas. Mantenga la regla acotada y valide el tráfico esperado y el denegado.
:::

```oca-lab
{
  "id": "awsscs-022-subnet-boundary",
  "type": "branch",
  "title": "Revisar el límite de una subred",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una subred de servicios tiene una ruta a una subred de base de datos, y la aplicación necesita TCP 5432. ¿Qué cambio limita mejor la ruta de la carga de trabajo?",
      "choices": [
        {
          "label": "Permitir que el grupo de seguridad de la aplicación llegue al grupo de seguridad de la base de datos por TCP 5432.",
          "verdict": "best",
          "outcome": "El flujo necesario de la aplicación sigue disponible con una regla acotada para la carga de trabajo.",
          "explain": "La regla especifica el origen, el destino y el puerto previstos.",
          "next": "second"
        },
        {
          "label": "Permitir que todos los servicios de la subred usen todos los puertos de la base de datos.",
          "verdict": "avoid",
          "outcome": "Las cargas de trabajo ajenas obtienen conectividad innecesaria.",
          "explain": "Solo se necesita la conexión de la aplicación por TCP 5432. Permitir todos los puertos y orígenes supera ese requisito."
        }
      ]
    },
    "second": {
      "prompt": "Flow Logs muestra la conexión esperada, pero una segunda subred ajena también puede llegar a la base de datos. ¿Qué debe hacer la revisión?",
      "choices": [
        {
          "label": "Cerrar la revisión porque en los registros aparece la conexión esperada.",
          "verdict": "avoid",
          "outcome": "La subred ajena conserva el acceso a la base de datos.",
          "explain": "El flujo esperado confirma una ruta que funciona. No descarta otras rutas permitidas por la configuración de red."
        },
        {
          "label": "Inspeccionar las rutas de la subred y el alcance de las ACL de red, quitar la ruta innecesaria y volver a comprobar los flujos requeridos.",
          "verdict": "best",
          "outcome": "La aplicación mantiene el acceso a la base de datos mientras se elimina la ruta adicional.",
          "explain": "Flow Logs revela el tráfico observado, mientras que la revisión de rutas y ACL puede identificar las rutas que aún son posibles."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Tratar una subred como un firewall. Una subred define la ubicación y el rango de direcciones. Inspeccione por separado las tablas de enrutamiento y los controles de filtrado.
- Usar un origen de toda la VPC para cada nivel. Limite las reglas a la carga de trabajo que necesita la conexión, preferiblemente mediante relaciones entre grupos de seguridad cuando sea posible.
- Olvidar el tráfico de retorno de las ACL. Las ACL no tienen estado. Modele las direcciones de solicitud y respuesta, incluidos los rangos de puertos pertinentes.
- Agregar un firewall sin cambiar las rutas. Confirme que la ruta prevista atraviese la inspección en ambas direcciones cuando sea necesario.
- Suponer que la conectividad demuestra el principio de privilegio mínimo. Pruebe los flujos necesarios y prohibidos, y luego revise las reglas que los permitieron.
:::

:::exam-lens Enfoque del examen
- Relacione los grupos de seguridad, las ACL de red y los firewalls de red con su ámbito y comportamiento.
- Separe las decisiones de enrutamiento de las decisiones de filtrado de paquetes.
- Segmente las cargas de trabajo públicas, de aplicación y de datos según los límites de confianza documentados.
- Trace ambas direcciones cuando intervenga un control sin estado.
- Determine si una regla propuesta permite únicamente la relación prevista entre cargas de trabajo.
:::

## Resumen

- Las subredes organizan el espacio de direcciones y la ubicación; las tablas de enrutamiento determinan las rutas.
- Los grupos de seguridad son controles de permiso con estado a nivel de recurso.
- Las ACL de red son controles de subred sin estado que se evalúan por número de regla ascendente.
- Los firewalls solo inspeccionan el tráfico que el enrutamiento envía a través de ellos.
- Diseñe a partir de los flujos necesarios y valide también las rutas prohibidas.
