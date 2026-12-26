---
id: awsscs-l-023
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: es
title: Solucionar problemas de filtrado de red y evidencias de tráfico
summary: Diagnostique flujos bloqueados e inesperados separando las rutas, los grupos de seguridad, la evaluación de las ACL de red y las evidencias
  de los registros de flujo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design and troubleshoot network security controls
  - Design and troubleshoot appropriate network controls
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
  title: Control traffic using security groups
  checked: '2026-12-13'
  expect:
  - Security groups are stateful
  - A security group controls the traffic
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
  title: Control subnet traffic with network ACLs
  checked: '2026-12-13'
  expect:
  - We evaluate the rules in order
  - starting with the lowest numbered rule
  - NACLs are stateless
- url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
  title: Logging IP traffic using VPC Flow Logs
  checked: '2026-12-13'
  expect:
  - capture information about the IP traffic going to and from network interfaces
  - Diagnosing overly restrictive security group rules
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
Una empresa de logística implementa un nuevo servicio de pago detrás de un balanceador de carga interno. Las comprobaciones de estado se completan correctamente, pero las solicitudes de la aplicación desde una subred de trabajadores agotan el tiempo de espera después de un cambio de seguridad. El ingeniero de guardia debe identificar qué capa de red bloquea el flujo sin ampliar el acceso para todas las cargas de trabajo.
:::

## Lo que necesita saber

### Una conexión depende de varias decisiones independientes

Un paquete llega a destino solo cuando existe una ruta de red y los controles aplicables lo permiten. El enrutamiento determina el siguiente salto. Los grupos de seguridad filtran el tráfico en un recurso o una interfaz asociados. Las ACL de red filtran el tráfico en los límites de las subredes. Un firewall de red o dispositivo pueden añadir otro punto de aplicación de políticas cuando el enrutamiento envía el tráfico a través de ellos. La resolución de DNS, la configuración del listener, los firewalls del host y el estado de la aplicación también pueden fallar de manera independiente. La resolución de problemas es más rápida cuando se comprueba cada capa como una hipótesis separada.

Anote la tupla de una conexión que falla: IP y puerto de origen, IP y puerto de destino, protocolo y periodo. Registre el cliente y el destino esperados. Confirme que el origen se resuelve en la dirección que espera. Verifique que el listener de destino esté en buen estado y escuchando en el puerto previsto. No empiece por añadir una regla para todo el tráfico. Eso puede ocultar la causa y crear una exposición duradera.

### Los grupos de seguridad son listas de permisos con estado

Un grupo de seguridad controla el tráfico permitido hacia los recursos asociados y desde estos. Sus reglas especifican el protocolo, el rango de puertos y el origen del tráfico entrante, así como el destino del tráfico saliente. Los grupos de seguridad tienen estado: el tráfico de respuesta de una conexión permitida se autoriza automáticamente. Una conexión saliente correcta no requiere una regla entrante separada para su respuesta. Una conexión nueva iniciada desde el otro lado es diferente y debe coincidir con su propia regla entrante.

Compruebe el grupo de seguridad conectado realmente a la interfaz de red de destino, no solo un grupo con un nombre conocido. Un recurso puede tener varios grupos de seguridad, y sus reglas de permiso se combinan. Un grupo restrictivo no revoca los permisos concedidos por otro grupo asociado. Para una relación entre niveles, las referencias a grupos pueden expresar mejor la intención que un rango CIDR que podría incluir sistemas no relacionados.

### Las ACL de red son ordenadas y sin estado

Cada subred se asocia a una ACL de red a la vez. Las reglas entrantes y salientes de las ACL tienen números y se evalúan en orden ascendente. La primera regla coincidente decide si se permite o se deniega el tráfico, por lo que una denegación específica posterior no puede anular una regla permisiva anterior de alcance amplio. Si ninguna regla numerada coincide, se aplica el comportamiento final predeterminado. Revise la asociación real y el orden de las reglas en las subredes de origen y destino.

Como las ACL no tienen estado, los paquetes de solicitud y respuesta se evalúan por separado. Una regla entrante que permite un puerto de servicio no permite automáticamente el paquete de respuesta. El diseño debe tener en cuenta los puertos de origen y destino en ambas direcciones. Esta es una causa frecuente de tiempos de espera: la solicitud llega al destino, pero la respuesta se rechaza en el límite de una subred. El seguimiento del estado de los grupos de seguridad no cambia el comportamiento de las ACL.

### Los registros de flujo aportan evidencias con ciertas limitaciones

Los registros de flujo de VPC capturan información sobre el tráfico IP hacia y desde interfaces de red, subredes o una VPC, según dónde se configuren. Los datos se pueden enviar a CloudWatch Logs, Amazon S3 o Amazon Data Firehose. Los registros pueden ayudar a diagnosticar reglas de grupos demasiado restrictivas, supervisar el tráfico que llega a una instancia y determinar la dirección. La recopilación de registros se realiza fuera de la ruta del tráfico y no añade latencia de red.

Un registro no es una captura de paquetes ni explica la intención de la aplicación. La configuración de entrega y los permisos deben funcionar para que aparezcan los registros. La ausencia de un registro puede significar que el alcance de observación o el periodo son incorrectos, o que la entrega aún no se ha completado. Use los campos y el estado del registro de flujo para precisar una hipótesis de red y, después, confirme las reglas y rutas relacionadas. El registro no demuestra que la aplicación haya procesado correctamente la solicitud.

| Evidencia o control | Qué puede indicarle | Qué no puede demostrar por sí solo |
|---|---|---|
| Tabla de rutas | Qué destino se selecciona para una dirección de destino | Que el destino acepte el tráfico |
| Reglas de grupos de seguridad | Si coincide una regla de permiso a nivel de recurso | Si una ruta o ACL permite el paquete |
| Reglas de ACL de red | Si las reglas ordenadas de subred permiten cada dirección | Si se aplica el seguimiento de estado de las respuestas |
| Registros de flujo de VPC | Metadatos del tráfico observado y evidencias de aceptación o rechazo | El éxito a nivel de aplicación o el contenido completo de los paquetes |
| Comprobación de estado de la aplicación | Si el servicio informa un estado correcto a su verificador | Que todas las rutas de los clientes estén autorizadas |

## Cómo funciona en la práctica

El ingeniero primero registra un flujo con errores desde la dirección de trabajador 10.20.4.17 hasta la dirección del balanceador de carga interno 10.20.12.40 mediante TCP 9443. Las direcciones y el puerto exactos corresponden a la red ficticia de la empresa. Una prueba de conexión desde la línea de comandos confirma el tiempo de espera, y los responsables del servicio confirman que el listener de destino está en buen estado. Esto permite distinguir la disponibilidad del servicio de un problema general de la ruta de red, pero no identifica un filtro.

El ingeniero comprueba la tabla de rutas de la subred de trabajadores para verificar que haya una ruta a la subred del balanceador de carga y confirma que se aplique la ruta local de VPC esperada. La subred de destino tiene la asociación prevista. No hay ninguna ruta a través de un dispositivo de inspección. Si hubiera una ruta personalizada, el ingeniero también verificaría la ruta de retorno del dispositivo. El enrutamiento asimétrico puede provocar fallos incluso cuando parece que una dirección se reenvía correctamente.

A continuación, el ingeniero inspecciona los grupos asociados a la interfaz de red de destino. El grupo del balanceador de carga permite TCP 9443 desde el grupo de trabajadores de aplicaciones. Esa regla coincide con la relación prevista. Después, el ingeniero comprueba las ACL asociadas a ambas subredes. La ACL de destino permite la solicitud, pero la lista saliente de la ACL de origen contiene una denegación anterior que coincide con el rango de puertos de destino de la respuesta. Como las ACL no tienen estado y sus reglas están ordenadas, esta es una causa plausible. La revisión también comprueba si la ACL saliente de la subred de destino permite el paquete inicial y si la ACL entrante de la subred de trabajadores permite la respuesta.

El equipo evita sustituir la denegación por una regla permisiva de alcance amplio. Limita la regla a los rangos de origen y destino documentados y al protocolo y comportamiento de puertos necesarios, después de validar cómo usa los puertos la aplicación y el seguimiento de conexiones. El responsable de red revisa el cambio. Una prueba desde el trabajador aprobado se completa correctamente, mientras que una prueba desde otra subred de uso general sigue bloqueada. Esa prueba negativa es importante porque una solución que restablece el servicio abriendo toda la VPC no conserva la segmentación.

Se pueden consultar los registros de flujo por interfaz, dirección, protocolo, puerto y hora. Mantenga sincronizados los relojes y las zonas horarias del registro de la aplicación, el registro del balanceador de carga y el registro de red. Un registro de rechazo puede indicar una decisión de filtrado, pero no necesariamente identifica la línea de política exacta responsable. Use la interfaz y la dirección para localizar el grupo o la ACL de subred pertinentes y, a continuación, inspeccione la configuración activa. El tráfico aceptado significa que la capa de red observada lo permitió. No confirma que la negociación TLS, la autenticación o la solicitud de la aplicación se hayan completado correctamente.

:::predict Verificación de evidencia: Un intento de conexión no aparece en el registro de la aplicación y se conoce la dirección de origen informada. ¿Qué evidencia debe comparar la persona que responde al incidente antes de cambiar una regla?
Compruebe la ruta y la ACL de red de la subred en ambas direcciones; luego inspeccione las reglas con estado del grupo de seguridad y los Flow Logs pertinentes para ese intervalo. La ausencia de un evento en la aplicación no permite identificar qué capa de red bloqueó la conexión. Cambie solo la capa cuya evidencia muestre la discrepancia.
:::

:::warning Errores frecuentes
- Abrir todos los protocolos desde una VPC completa para diagnosticar un único tiempo de espera. Identifique la tupla exacta de cinco elementos y añada solo el flujo justificado.
- Revisar un grupo de seguridad que no está asociado. Verifique los grupos de la interfaz de red real o del balanceador de carga.
- Suponer que una regla entrante de ACL permite la respuesta. Las ACL evalúan cada dirección de forma independiente.
- Colocar una denegación específica de ACL después de una regla permisiva de alcance amplio. La primera regla coincidente prevalece.
- Tratar la ausencia de datos en los registros de flujo como prueba de que no se envió ningún paquete. Compruebe el alcance, el periodo, la entrega y los campos de consulta.
- Detenerse al confirmar la aceptación en la red. Confirme que el listener y el proceso de la aplicación gestionen la solicitud.
:::

:::exam-lens Enfoque del examen
- Distinga el comportamiento con estado de los grupos de seguridad de la evaluación sin estado de las ACL.
- Aplique el orden de las reglas de ACL para decidir qué entrada coincide.
- Resuelva problemas mediante evidencias de rutas, interfaces, asociaciones de subred y registros de flujo.
- Reconozca por qué puede fallar el tráfico de respuesta aunque se permita la solicitud inicial.
- Use los registros para precisar un fallo sin confundirlos con una captura de paquetes o una validación de la aplicación.
:::

## Resumen

- Rastree un flujo mediante el origen, el destino, el protocolo, los puertos y la hora.
- Las rutas seleccionan una trayectoria; los controles de seguridad permiten o rechazan el tráfico de manera independiente.
- Los grupos de seguridad tienen estado, mientras que las ACL de red no tienen estado.
- Las reglas de ACL se evalúan desde el número más bajo, y la primera coincidencia es la que controla el resultado.
- Los registros de flujo ayudan al diagnóstico, pero no describen el procesamiento de la aplicación.
