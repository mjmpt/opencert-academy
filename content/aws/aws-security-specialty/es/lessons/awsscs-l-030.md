---
id: awsscs-l-030
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.1
lang: es
title: Rutas privadas y cifrado entre recursos de AWS
summary: Separe la privacidad de red del cifrado TLS y valide el cifrado en las rutas entre servicios.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: Data Protection'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
  - AWS PrivateLink
- url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
  title: Logging IP traffic using VPC Flow Logs
  checked: '2026-12-13'
  expect:
  - capture information about the IP traffic
  - does not affect network throughput or latency
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
  title: Protecting data in transit with encryption (Amazon S3)
  checked: '2026-12-13'
  expect:
  - TLS protects against eavesdropping, data tampering, and man-in-the-middle attacks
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
Una empresa de servicios financieros traslada archivos de transacciones desde una VPC de aplicación a un servicio administrado y ejecuta análisis en una VPC de datos independiente. La revisión de red muestra que se accede al punto de conexión del servicio de forma privada, pero el equipo de aplicaciones supone que el enrutamiento privado por sí solo cifra la carga útil. El arquitecto de seguridad debe definir qué proporciona la conectividad privada, dónde sigue siendo necesario TLS y cómo verificar el tráfico sin interrumpirlo.
:::

## Lo que necesita saber

### La privacidad de la ruta de red y la protección criptográfica resuelven problemas distintos

Una ruta privada limita cómo llega el tráfico a un servicio. AWS PrivateLink y los puntos de conexión de VPC son ejemplos de las competencias de tareas de SCS-C03 para el acceso seguro y privado. Estas opciones pueden mantener el acceso a los servicios en las rutas de red de AWS, en lugar de exigir el enrutamiento por la Internet pública. Admiten controles de conectividad de red y exposición, pero una ruta privada no demuestra por sí sola que los datos de la aplicación estén cifrados. Evalúe por separado el protocolo del servicio y su configuración de cifrado.

TLS protege los datos de una conexión al cifrarlos y autenticar al par según la configuración de confianza del cliente. Sigue siendo pertinente incluso cuando los paquetes permanecen en una red privada. La decisión de arquitectura debe identificar cada salto: de la carga de trabajo al punto de conexión, del balanceador de carga al destino y de un nodo de servicio a otro. Para cada salto, identifique el protocolo, la identidad del punto de conexión, las versiones de TLS admitidas y la fuente de evidencia. Un diagrama que indique que una subred es privada no responde estas preguntas.

### Patrones de conectividad privada

Un punto de conexión de VPC proporciona una ruta de acceso privada a los servicios de AWS o a los servicios de punto de conexión compatibles. Los puntos de conexión de puerta de enlace y los de interfaz difieren en su representación y enrutamiento, por lo que debe elegir el tipo compatible con el servicio de destino y el diseño de enrutamiento de la organización. AWS PrivateLink expone un servicio mediante interfaces de red de punto de conexión en la VPC del consumidor. Esto puede reducir la necesidad de una conectividad entrante amplia entre las redes del proveedor y del consumidor. El propietario del servicio y el consumidor aún deben coordinar DNS, grupos de seguridad, políticas de punto de conexión cuando corresponda y autorización.

El acceso privado no equivale a autorización de acceso. Un punto de conexión accesible puede rechazar una solicitud por motivos de IAM, política de recursos, política de punto de conexión o controles del propio servicio. A la inversa, una política demasiado permisiva puede conceder acceso a través de una ruta privada a más entidades principales de las previstas. Revise conjuntamente el alcance de las rutas y las políticas de identidad. Si un servicio admite puntos de conexión públicos y privados, confirme que los clientes resuelvan y utilicen el punto de conexión esperado, y considere controles que impidan el acceso público involuntario.

### Cifrado entre recursos

El objetivo del examen incluye el cifrado en tránsito entre recursos, con ejemplos como las configuraciones de cifrado entre nodos para Amazon EMR, Amazon EKS, SageMaker AI y el cifrado Nitro. El control específico depende del servicio y del tipo de tráfico. Un receptor HTTPS orientado al cliente no protege automáticamente el tráfico desde el balanceador de carga hasta los destinos ni el tráfico entre nodos de aplicaciones. Del mismo modo, un punto de conexión privado a un servicio administrado no indica por sí solo las garantías de cifrado del protocolo del cliente ni las internas del servicio.

Trace el flujo de datos antes de seleccionar los controles. Determine si el tráfico cruza los límites de una cuenta, una VPC, un punto de conexión de servicio, un nodo de clúster o un socio externo. Identifique las capacidades de cifrado documentadas del servicio y los requisitos de configuración. Si un servicio ofrece una opción de cifrado explícita, verifique el ajuste en su configuración y evalúe si cambiarlo requiere un reinicio o la migración de la carga de trabajo. Si el protocolo proporciona cifrado de transporte, asegúrese de que los clientes validen los certificados y no recurran silenciosamente al texto sin cifrar.

### Observe sin confundir los registros con el cifrado

Los registros de flujo de VPC capturan información sobre el tráfico IP que entra y sale de las interfaces de red, y pueden ayudar a diagnosticar la conectividad de red. Se recopilan fuera de la ruta del tráfico de red, por lo que AWS indica que no afectan el rendimiento ni la latencia. Los registros de flujo son útiles para identificar el origen, el destino, el protocolo y el tráfico permitido o rechazado según el formato de registro configurado. No revelan el contenido de la carga útil de la aplicación, y su presencia no demuestra que se haya negociado TLS.

Utilice la evidencia adecuada para cada pregunta. Los registros de flujo pueden confirmar que una conexión atravesó las interfaces esperadas. Los registros del servicio o los metadatos de conexión TLS pueden establecer la negociación del protocolo cuando estén disponibles. La revisión de configuración muestra los ajustes previstos, mientras que la evidencia de ejecución muestra el comportamiento observado. Mantenga juntos el intervalo de tiempo, los identificadores de recursos y los campos de registro pertinentes para que quien responda a un incidente pueda correlacionar la ruta sin recopilar cargas útiles confidenciales.

| Pregunta de diseño | Control o evidencia pertinente | Lo que no demuestra |
|---|---|---|
| ¿Debe poder accederse al servicio sin una ruta pública? | PrivateLink o un punto de conexión de VPC adecuado | El cifrado de la carga útil en la capa de aplicación |
| ¿Atravesó el tráfico las interfaces de red esperadas? | Registros de flujo de VPC | La versión de TLS o la confidencialidad de la carga útil |
| ¿Negoció TLS un cliente? | Registros del servicio compatibles con TLS o metadatos de conexión | Que todos los demás saltos usen TLS |
| ¿Está protegido el tráfico entre nodos? | Ajuste de cifrado entre nodos específico del servicio | La autorización para la operación del servicio |

## Cómo funciona en la práctica

Para el flujo de trabajo de análisis, primero enumere los componentes y la dirección de los datos. La aplicación escribe en un punto de conexión administrado; el clúster de análisis lee los datos; los administradores acceden al plano de control por separado. Para cada flecha, registre el nombre del punto de conexión, la resolución DNS, la ruta, el límite del grupo de seguridad, la autorización del servicio y el mecanismo de cifrado. Esta tabla revela brechas como un punto de conexión privado con un cliente configurado para usar un protocolo sin cifrar.

A continuación, valide el enrutamiento privado en una cuenta que no sea de producción. Confirme que la carga de trabajo resuelva el nombre del servicio a las direcciones esperadas del punto de conexión y que solo los grupos de seguridad de origen necesarios puedan conectarse. Compruebe la política del punto de conexión y la política de recursos del servicio para verificar las entidades principales y acciones correctas. Pruebe tanto una solicitud autorizada como otra deliberadamente no autorizada. La segunda prueba debe fallar por un motivo de autorización, lo que demuestra que la conectividad de red no es el único control.

Luego verifique el cifrado en cada salto compatible. Para una API HTTPS, exija TLS en el cliente y valide la identidad del servicio. Para un servicio con un ajuste explícito de cifrado entre nodos, inspeccione la configuración del servicio y compárela con la documentación del proveedor para ese servicio. No deduzca este ajuste de la existencia de una subred privada. Si habilitar el cifrado modifica el ciclo de vida de un clúster o una carga de trabajo, programe una ventana de mantenimiento controlada y pruebe primero el rendimiento y la compatibilidad de los clientes.

Habilite los registros de flujo de VPC en el ámbito de recursos pertinente y envíelos a un destino de registro aprobado. Revise los registros durante una solicitud controlada para comprobar la ruta esperada de origen y destino, y si el tráfico se aceptó. Correlacione esos datos con la evidencia TLS del lado del servicio para responder a la pregunta criptográfica. Evite capturar paquetes con cargas útiles confidenciales de producción cuando basten los metadatos y los registros del servicio. Registre explícitamente las brechas: un registro de flujo puede demostrar que hubo una conexión, pero no certifica el conjunto de cifrado negociado ni la confidencialidad del protocolo de aplicación.

Para transferir la respuesta a un incidente, conserve el ID del punto de conexión, los ID de las interfaces de red, el intervalo de tiempo, la identidad de origen, los ID de solicitud del servicio y la revisión de configuración pertinente. Esto permite que otro ingeniero distinga un problema de enrutamiento de una denegación de autorización o un error de negociación TLS. Si la evidencia muestra una ruta pública inesperada, corrija la ruta y valide desde el cliente. Si la ruta es la esperada pero la conexión está en texto sin cifrar, cambie el protocolo o aplique el cifrado en el límite del servicio. Aplique el control mínimo que cierre la brecha demostrada y, a continuación, repita las pruebas positivas y negativas.

:::predict Verificación de evidencia: Flow Logs muestra que una aplicación llegó a un servicio administrado por el endpoint privado previsto, pero el equipo no tiene evidencia sobre el cifrado de esa conexión. ¿Qué debe comprobar a continuación?
Considere el registro del flujo solo como evidencia de la ruta de red. Compruebe el protocolo del cliente y la documentación del servicio o los metadatos de conexión que detectan TLS para determinar si la conexión de la aplicación usa TLS. Registre cada tramo por separado, ya que un endpoint privado no demuestra el cifrado de la carga útil ni protege otras conexiones.
:::

:::warning Errores comunes
- **Llamar cifrado a un punto de conexión privado.** Considérelo un control de ruta y verifique por separado el cifrado del protocolo.
- **Suponer que un receptor TLS frontal protege todos los saltos internos.** Trace y evalúe cada conexión por separado.
- **Usar los registros de flujo como prueba de TLS.** Describen tráfico IP, no los detalles del cifrado negociado.
- **Ignorar la autorización del punto de conexión.** Combine la conectividad de red con la revisión de las políticas de identidad y recursos.
- **Activar el cifrado del servicio sin planificar su ciclo de vida.** Compruebe los requisitos específicos del servicio y pruebe el cambio de forma gradual.
:::

:::exam-lens Enfoque del examen
- Distinga la conectividad privada de la protección criptográfica en tránsito.
- Seleccione un patrón de punto de conexión según la compatibilidad del servicio y las necesidades de exposición de la red.
- Identifique los ajustes de cifrado entre recursos específicos del servicio.
- Relacione los registros de flujo y los registros compatibles con TLS con las preguntas que cada uno puede responder.
:::

## Resumen

- PrivateLink y los puntos de conexión de VPC pueden proporcionar acceso privado controlado a los servicios.
- El enrutamiento privado no demuestra por sí solo que los datos de la aplicación estén cifrados.
- Revise cada salto, incluidas las conexiones del balanceador de carga, los destinos y las conexiones entre nodos.
- Los registros de flujo ayudan a validar las rutas de red sin transportar tráfico dentro de banda.
- Utilice la configuración del servicio y los metadatos TLS para verificar el comportamiento del cifrado.
