---
id: sap-l-1.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: es
title: 'Diseño seguro de red: segmentación, balanceo de carga y DNS'
summary: Los security groups referencian grupos; las NACL filtran subredes en orden. ALB enruta HTTP con inteligencia; NLB reenvía TCP y UDP a
  escala. Las rutas de pruebas de carga y comprobaciones de estado deben reflejar la condición real de preparación de la aplicación. El enrutamiento
  de conmutación solo ayuda cuando los valores TTL permiten mover clientes rápido. La administración pertenece tras acceso de sesión administrado,
  no tras puertos abiertos.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/what-is-load-balancer.html
  title: Application Load Balancer (Elastic Load Balancing)
  checked: 2026-12-10
  expect:
  - elastic load balancing
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
  title: Choosing a routing policy (Amazon Route 53)
  checked: 2026-12-10
  expect:
  - routing policy
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC (AWS)
  checked: 2026-12-10
  expect:
  - virtual private cloud
  - amazon vpc
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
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
Un equipo de plataforma descubre que cada servidor puede llegar a cada otro servidor, la base de datos acepta conexiones desde toda la VPC, y un nivel web público está expuesto mediante una sola instancia con dirección pública. Los picos de tráfico tumban el sitio porque no hay balanceador de carga, y personas usuarias en dos continentes reciben respuestas lentas desde un solo origen. Usted necesita segmentación, balanceo de carga y dirección de tráfico basada en DNS que coincidan con el diseño por niveles.
:::

## Lo que necesita saber

### Segmentación con security groups y network ACL

Los security groups son cortafuegos virtuales con estado adjuntos a instancias e interfaces de red elásticas. El tráfico de retorno se permite automáticamente, las reglas referencian otros security groups por identidad, y los grupos pueden superponerse en instancias y balanceadores. Esa referenciación por identidad es lo que quiere un diseño por niveles: el security group de la base de datos permite su puerto solo desde el security group de aplicación, y el grupo de aplicación permite su puerto solo desde el grupo del balanceador. Las network ACL son filtros sin estado a nivel de subred con reglas numeradas evaluadas en orden, aplicadas en ambas direcciones, así que el tráfico de retorno necesita reglas explícitas de puertos efímeros. Las NACL son la herramienta gruesa de límite de subred, útil como barandilla para un nivel completo, mientras los security groups llevan la política precisa entre niveles.

Un diseño profesional de segmentación usa ambas capas sin duplicar confusión. Las NACL deniegan rangos amplios indeseados en los bordes de subred y bloquean barato fuentes conocidas malas. Los security groups expresan intención de aplicación. El ingreso desde internet aterriza solo en security groups del balanceador mediante HTTPS. El acceso administrativo va mediante ventanas administradas como Systems Manager Session Manager o mediante un bastion en una subred dedicada con orígenes estrechos, nunca mediante una regla SSH abierta permanente. Web Application Firewall ante el balanceador añade grupos de reglas administradas para ataques web comunes en la capa 7, algo que ni security groups ni NACL pueden expresar. El examen distingue estas capas por estado, alcance y referenciación de reglas.

### Elección de balanceador por capa y protocolo

Un Application Load Balancer opera en la capa 7 para HTTP y HTTPS, enrutando por ruta, host header, query string y headers, con grupos de destinos por versión de aplicación. Es el valor por defecto para niveles web porque habilita enrutamiento por ruta, cambios ponderados entre versiones durante despliegues, funciones de autenticación y asociación de WAF. Un Network Load Balancer opera en la capa 4 para TCP y UDP, preserva opcionalmente la IP origen del cliente, gestiona tasas de conexión muy altas y se ubica ante protocolos que no son HTTP y tráfico de juegos o streaming. Un Gateway Load Balancer inserta appliances virtuales de terceros en el flujo en la capa 3, lo que encaja en diseños centralizados de inspección más que en servir aplicaciones ordinarias.

Los balanceadores convierten el diseño sin estado en disponibilidad. Las comprobaciones de estado retiran destinos fallidos, los grupos de destinos entre zonas reparten el riesgo, y los ajustes de desregistro dejan drenar conexiones en despliegues. Las sesiones persistentes existen para aplicaciones que no pueden externalizar estado, pero debilitan la libertad de sustitución y deben ser una excepción documentada. El balanceo entre zonas, la terminación TLS en el balanceador con certificados de ACM, y las reglas de listener interactúan todos, así que el diseño indica explícitamente punto de terminación, tratamiento de certificados y ruta de comprobación de estado. La exposición pública de una sola instancia falla el escenario en cada uno de estos puntos: sin retirada por salud, sin reparto por zonas, sin punto central de certificados y sin adjunción de WAF.

### Dirección DNS con políticas de Route 53 y comprobaciones de estado

Amazon Route 53 responde consultas DNS con políticas de enrutamiento que dirigen personas usuarias a los endpoints correctos. El enrutamiento simple devuelve un endpoint. El enrutamiento ponderado reparte el tráfico por proporción, lo que admite migración gradual y lanzamientos canary. El enrutamiento por latencia envía cada persona usuaria a la Region con menor latencia medida. El enrutamiento de conmutación devuelve un endpoint primario y uno secundario cuando fallan las comprobaciones de estado. Las políticas de geolocalización y geoproximidad dirigen según ubicación de la persona usuaria, y las respuestas multivalue combinan varios endpoints para selección del lado cliente. Los registros alias apuntan nombres a recursos de AWS como balanceadores de carga y distribuciones de CloudFront sin gestionar direcciones IP.

Las comprobaciones de estado son el disparador que vuelve real la conmutación. Las comprobaciones de estado de Route 53 sondean endpoints, y las comprobaciones calculadas combinan comprobaciones hijas para condiciones compuestas, como exigir una Region primaria y una señal de preparación. Las elecciones de TTL controlan con qué rapidez los clientes respetan un cambio DNS, así que un diseño de conmutación con TTL largo puede dejar a personas usuarias en un endpoint fallido mucho después de cambiar las respuestas DNS. Global Accelerator es el servicio complementario para tráfico que necesita un punto de entrada anycast fijo dirigido al backbone de AWS hasta un endpoint elegido, con su propia dirección de endpoints guiada por salud. La conmutación basada en DNS y Global Accelerator resuelven problemas relacionados con mecanismos distintos de dirección, y el examen espera esa distinción.

## Cómo funciona en la práctica

Sustituya la instancia expuesta por un Application Load Balancer entre subredes públicas, security groups segmentados, y una comprobación de estado de Route 53 para el registro primario. El bloque de comandos crea la comprobación de estado que impulsa el enrutamiento de conmutación.

```bash
aws route53 create-health-check --caller-reference primary-web-2026-12 \
  --health-check-config Type=HTTPS,FullName=www.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,MeasureLatency=true,RequestInterval=30
```

Paso 1: coloque el balanceador en las subredes públicas con un security group que permita HTTPS desde internet y solo tráfico de redirección HTTP. Apunte su listener al grupo de destinos de aplicación en subredes privadas y configure la ruta de comprobación de estado que la aplicación realmente sirve.

Paso 2: ajuste security groups por nivel mediante referencias. El grupo de aplicación permite su puerto solo desde el grupo del balanceador. El grupo de base de datos permite su puerto de base de datos solo desde el grupo de aplicación. Retire cada regla administrativa abierta y mueva la administración a Session Manager.

Paso 3: añada NACL como barandillas de subred que denieguen tráfico al nivel de datos desde subredes que no son de aplicación, incluidos los rangos efímeros de retorno, y mantenga las reglas precisas en security groups donde pertenecen.

Paso 4: publique el nombre público como alias al balanceador, adjunte una comprobación de estado de Route 53 al endpoint de aplicación, y configure registros de conmutación hacia el despliegue en la Region secundaria. Pruebe fallando la comprobación de estado en una ventana y confirmando que DNS y personas usuarias se mueven con el TTL elegido.

### Comparación

| Control | Capa y estado | Mejor en |
| --- | --- | --- |
| Security group | Nivel de instancia, con estado | Reglas entre niveles que referencian otros grupos |
| Network ACL | Nivel de subred, sin estado, ordenada | Barandillas gruesas y bloqueos de fuentes conocidas malas |
| Application Load Balancer | Capa 7, consciente de HTTP | Enrutamiento por ruta, cambios de versión, adjunción de WAF |
| Network Load Balancer | Capa 4, TCP y UDP | Tasas extremas de conexión y necesidades de IP origen |
| Política de conmutación de Route 53 | Respuestas DNS impulsadas por comprobaciones de estado | Dirigir personas usuarias lejos de un endpoint fallido |

### Revisión guiada: haz que cada capa aplique el límite que le corresponde

Las evidencias de la plataforma muestran acceso lateral sin restricciones, una regla de base de datos demasiado amplia y una sola instancia pública que atiende a usuarios de distintos continentes. Trátalos como hallazgos separados de la revisión. Usa grupos de seguridad para expresar relaciones con estado entre cargas de trabajo: el grupo de aplicaciones recibe tráfico del grupo del balanceador y el grupo de la base de datos acepta su puerto de base de datos desde el grupo de aplicaciones. Usa ACL de red solo como barreras generales sin estado a nivel de subred, teniendo en cuenta las implicaciones para el tráfico de respuesta. Coloca el servicio web detrás de un Application Load Balancer cuando se necesiten enrutamiento por rutas HTTP, estado de los destinos e integración con WAF. Distribuye los destinos entre zonas y comprueba su estado y el comportamiento del escalado durante una prueba de carga controlada. Para la distribución geográfica, elige una política de enrutamiento de Route 53 acorde con la necesidad real: conmutación por error mediante comprobaciones de estado si un punto de conexión deja de estar disponible, o una dirección basada en latencia si preocupa la latencia de usuarios entre regiones. Las respuestas DNS de estado no reparan un origen defectuoso, así que valida la comprobación de estado y el despliegue alternativo. Cierra el ticket con la inspección de reglas, evidencias de destinos en buen estado y mediciones de respuesta regional, en vez de afirmar que un balanceador por sí solo resolvió la disponibilidad global.

:::predict La base de datos acepta conexiones desde todos los equipos de la VPC, el único servidor web público falla con un pico de tráfico y los usuarios lejanos informan respuestas lentas. ¿Qué debería cambiar y verificar la revisión?
Limita el tráfico entrante a la base de datos al grupo de seguridad de aplicaciones, coloca destinos de aplicaciones en buen estado detrás de un Application Load Balancer multizona y usa una política adecuada de Route 53 con puntos de comprobación de estado verificados o evidencias de latencia regional. Verifica el estado de los destinos, la denegación de rutas no previstas a la base de datos y la respuesta a usuarios en ambas regiones.
:::

:::warning Errores comunes
- Usar security groups para bloqueos amplios de subred que pertenecen a network ACL, o la capa contraria por hábito.
- Dejar la base de datos alcanzable desde toda la VPC porque los security groups se copiaron de un tutorial.
- Elegir sesiones persistentes para evitar externalizar estado, y perder después la sustitución libre de instancias.
- Ajustar valores TTL largos en registros de conmutación, así las personas usuarias permanecen en endpoints fallidos tras activarse las comprobaciones de estado.
- Exponer una instancia aislada en público en lugar de colocar un balanceador con comprobaciones de estado delante.
:::

:::exam-lens Enfoque del examen
- Segmente con security groups con estado para reglas entre niveles y NACL sin estado como barandillas de subred.
- Elija ALB para necesidades HTTP de capa 7, NLB para escala de capa 4, GWLB para inserción de appliances.
- Dé a los balanceadores comprobaciones de estado significativas y grupos de destinos entre zonas.
- Use políticas de enrutamiento de Route 53 con comprobaciones de estado y valores TTL cortos de conmutación.
- Adjunte WAF al balanceador para protección de ataques web en capa 7.
:::

## Resumen

- Los security groups referencian grupos; las NACL filtran subredes en orden.
- ALB enruta HTTP con inteligencia; NLB reenvía TCP y UDP a escala.
- Las rutas de pruebas de carga y comprobaciones de estado deben reflejar la condición real de preparación de la aplicación.
- El enrutamiento de conmutación solo ayuda cuando los valores TTL permiten mover clientes rápido.
- La administración pertenece tras acceso de sesión administrado, no tras puertos abiertos.
