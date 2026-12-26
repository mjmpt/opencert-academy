---
id: awsscs-l-005
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: es
title: Seleccionar y correlacionar registros de red y cargas de trabajo
summary: Asocie las fuentes de registros de red y aplicaciones con una investigación, y luego centralice y consulte los registros sin confundir
  la falta de datos con actividad benigna.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Determine and configure appropriate log sources based on network design, threats, and attacks
  - Use AWS services to normalize, parse, and correlate logs
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs? (AWS)
  checked: '2026-12-13'
  expect:
  - centralize the logs from all of your systems, applications, and AWS services
  - CloudWatch Logs also supports querying your logs with a powerful query language
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - modified, deleted, or unchanged
  - does not validate the integrity of the files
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
Una plataforma de pagos detecta repetidos errores de inicio de sesión seguidos de conexiones correctas desde una red desconocida. CloudTrail muestra un cambio de rol, pero el equipo de respuesta a incidentes no puede determinar a qué punto de enlace del servicio se llegó ni si la aplicación aceptó las solicitudes. El responsable del registro debe combinar registros de red, DNS, balanceador de carga y aplicación, y documentar qué puede y qué no puede demostrar cada fuente.
:::

## Lo que necesita saber

### Elija registros de la ruta de red

Empiece por la pregunta que la investigación debe responder. Los registros de flujo de VPC registran información sobre el tráfico IP hacia y desde las interfaces de red de una VPC. Pueden ayudar a identificar direcciones de origen y destino, puertos, protocolo, cantidad de paquetes y bytes, y si el tráfico se aceptó o rechazó. Un registro de flujo no es una captura de paquetes. No muestra la ruta HTTP, el cuerpo de la solicitud, la identidad del usuario ni la decisión exacta de la regla del firewall en todos los contextos. Úselo para acotar las comunicaciones de red y correlacionarlas con registros de nivel de servicio.

Los registros de flujo de Transit Gateway ayudan a investigar el tráfico que atraviesa una puerta de enlace de tránsito. El registro de consultas de Route 53 Resolver proporciona información sobre las consultas DNS de las VPC configuradas. Son fuentes distintas porque el diseño de enrutamiento determina dónde tienen lugar el tráfico y la resolución de nombres. Si una carga de trabajo usa salida centralizada, inspeccione el origen del flujo en las interfaces de red y la puerta de enlace correspondientes. Si un cliente usa un solucionador personalizado, es posible que los registros de consultas de Resolver no representen las consultas realizadas a través de esa ruta. Antes de seleccionar los registros, trace la arquitectura de red real.

Los servicios de aplicaciones y de borde aportan detalles diferentes. Un registro de acceso del balanceador de carga puede mostrar metadatos de nivel de solicitud, como el destino, la ruta, el estado y la duración, según su configuración. Los registros de CloudFront ayudan a revisar las solicitudes de los espectadores en el borde. El registro de acceso o de ejecución de API Gateway puede ayudar a solucionar problemas de API, según la configuración y los permisos. Los registros de la aplicación deben incluir un identificador de solicitud o de seguimiento que pueda asociarse con los registros de servicio. Evite registrar contraseñas, tokens de acceso o datos personales innecesarios en la salida de la aplicación.

### Centralice, conserve y analice

CloudWatch Logs puede recopilar registros de servicios y aplicaciones de AWS en grupos y flujos de registros. Admite búsquedas y consultas de CloudWatch Logs Insights, filtros de métricas, controles de retención y funciones de protección de datos. Para operaciones con varias cuentas, la centralización de CloudWatch Logs puede replicar registros seleccionados entre cuentas y regiones. La clase de un grupo de registros afecta las funciones disponibles, así que elíjala según si el grupo necesita compatibilidad completa con las funciones o principalmente acceso infrecuente de menor costo. La retención es una configuración deliberada: de lo contrario, los registros se conservan indefinidamente, así que ajústela a los requisitos de investigación y cumplimiento.

S3 es adecuado para archivos duraderos y puede alimentar Athena u otras herramientas de lago de datos. CloudWatch Logs es útil para búsquedas operativas interactivas y alertas. OpenSearch puede indexar y correlacionar registros durante la consulta o la ingesta, mientras que un lago de datos puede conservar grandes conjuntos de datos sin procesar. Elija según la latencia de consulta, las necesidades del esquema, la retención, la separación de acceso y el volumen previsto. Copiar todos los datos a todas partes aumenta los costos y crea más vías de acceso que proteger.

### La correlación requiere campos confiables

Los registros de distintos servicios usan nombres de campos, marcas de tiempo, identificadores de cuenta y formatos diferentes. Normalice solo los campos que tengan un significado coherente. Mantenga disponibles los registros originales para poder verificar las transformaciones. Una clave de correlación, como un ID de solicitud, solo es útil si cada salto la propaga y el valor no se puede confundir fácilmente entre solicitudes. Las marcas de tiempo requieren cuidado: los servicios pueden registrar la hora del evento, de la ingesta o de la entrega. Conserve ambas cuando sea posible y tenga en cuenta las diferencias de zona horaria y de reloj.

La falta de registros puede indicar que una fuente no estaba habilitada, que un filtro excluyó el evento, que los permisos impidieron la entrega o que el evento tomó otra ruta de red. También puede indicar un retraso de ingesta. Antes de concluir que la actividad no ocurrió, valide la configuración de la fuente, el estado de entrega de registros, el alcance del selector, la retención y el intervalo de consulta. La validación de integridad de CloudTrail puede ayudar a identificar cambios en los archivos de CloudTrail entregados, pero no demuestra que los registros de flujo de VPC o los de la aplicación tuvieran una cobertura completa.

| Fuente | Mejor evidencia para | Limitación importante |
|---|---|---|
| Registros de flujo de VPC | Metadatos del tráfico de interfaces de red y resultados de aceptación o rechazo | No muestran el contenido de los paquetes ni la identidad de la aplicación |
| Registros de consultas de Route 53 Resolver | Consultas DNS gestionadas por las rutas de Resolver configuradas | No muestran consultas realizadas mediante solucionadores personalizados no relacionados |
| Registros de acceso del balanceador de carga o del servicio de borde | Metadatos de solicitudes en el límite del servicio configurado | Solo incluyen los campos habilitados y conservados por ese servicio |
| Registros de la aplicación | Acción empresarial y resultado específico de la aplicación | Dependen de la calidad del código y de una selección segura de campos |

## Cómo funciona en la práctica

Para el incidente de pagos, el equipo primero traza la ruta: cliente, CloudFront, Application Load Balancer, servicio privado y base de datos. Registra qué cuenta y región son propietarias de cada componente. El equipo confirma el registro de acceso de CloudFront y del balanceador de carga, los ID de solicitud de la aplicación, los registros de flujo de VPC en las interfaces pertinentes y el registro de consultas de Resolver para las VPC que usan DNS proporcionado por Amazon. Antes de confiar en los datos, el equipo comprueba que los permisos de entrega y la retención de almacenamiento estén activos.

Un analista comienza con el intervalo de tiempo sospechoso y la dirección de origen. Una consulta de CloudWatch Logs Insights puede acotar eventos estructurados de la aplicación por ID de solicitud:

```text
fields @timestamp, requestId, principal, action, result, sourceIp
| filter sourceIp = "203.0.113.42"
| sort @timestamp asc
| limit 100
```

Los nombres de campos anteriores son un ejemplo de esquema de aplicación, no campos integrados para todas las fuentes de registros. Si los registros no están estructurados, el equipo debe analizar el mensaje o generar JSON estructurado. A continuación, el analista busca el mismo ID de solicitud en los registros de acceso y lo compara con los registros de flujo correspondientes a la conexión. Un registro de flujo puede establecer que una comunicación de red se aceptó o rechazó, pero se necesita el registro de acceso para asociar una solicitud HTTP con una ruta y un estado.

El equipo consulta los registros de Resolver para encontrar el nombre de destino durante el mismo intervalo. Una respuesta DNS ayuda a explicar cómo se resolvió un nombre de host, pero no demuestra que el cliente se haya conectado a esa dirección. El analista comprueba la conexión de red posterior y el registro de acceso del servicio. Cuando los registros usan diferentes criterios de marca de tiempo, el equipo amplía la ventana de correlación y documenta la incertidumbre en lugar de forzar una coincidencia exacta de marcas de tiempo.

Si los registros se archivan en S3, el ingeniero de datos de seguridad define una estrategia de partición con cuenta, región, servicio y fecha cuando esos campos estén disponibles. Athena puede consultar el archivo sin mover los objetos sin procesar a un índice de búsqueda independiente. El esquema debe contemplar variaciones en los formatos de los registros de servicio. Para los campos que se consultan con frecuencia, los formatos estructurados y las particiones pueden reducir el volumen analizado, mientras que una canalización de SIEM u OpenSearch puede justificarse cuando la correlación rápida entre fuentes es una necesidad operativa firme.

El responsable del incidente registra, junto con los hallazgos, una declaración de cobertura: qué cuentas y regiones se incluyeron, qué fuentes estaban activas, durante cuánto tiempo se conservaron los registros, si se notificaron errores de entrega y qué eventos quedaron fuera del alcance seleccionado de datos o de red. Si el equipo encuentra una brecha, inicia un cambio controlado en el registro, realiza una prueba con un evento benigno y verifica la entrega. Esto es más seguro que tratar la ausencia de resultados en una consulta como evidencia de que la actividad nunca ocurrió.

Para una investigación recurrente, el equipo puede usar filtros de métricas de CloudWatch Logs para patrones bien definidos y alarmas para las tasas que requieren atención rápida. Un filtro solo es tan bueno como el formato y la selección del evento. Los valores con alta cardinalidad, como los ID de solicitud, generalmente corresponden a dimensiones de consulta, no necesariamente a dimensiones de métricas. Una ruta independiente de retención de registros sin procesar conserva el contexto cuando una métrica resumida activa una alerta. Las alertas y el almacenamiento de evidencias deben diseñarse conjuntamente, pero corresponden a distintas etapas de respuesta.

:::predict CloudTrail registra un cambio de rol después de una actividad de inicio de sesión inusual, pero quienes responden no pueden confirmar el extremo ni que la aplicación aceptara la solicitud. ¿Qué evidencia deben correlacionar?
Correlacione la identidad y la actividad de API de CloudTrail con VPC Flow Logs para los flujos de red, los registros de consultas de Route 53 Resolver para la actividad DNS, los registros de acceso del balanceador de carga para las solicitudes atendidas y los registros de la aplicación para la aceptación. Deje claros los límites de cada fuente; ningún registro por sí solo demuestra la cadena completa.
:::

:::warning Errores comunes
- **Esperar que los registros de flujo revelen el contenido HTTP.** Use los registros de acceso del servicio y de la aplicación para obtener evidencia de nivel de solicitud.
- **Habilitar solo CloudTrail.** Añada fuentes de red y de cargas de trabajo según la arquitectura real y la pregunta sobre amenazas.
- **Unir registros solo con marcas de tiempo aproximadas.** Prefiera identificadores propagados y conserve el contexto de las marcas de tiempo.
- **Suponer que los registros de Resolver cubren todas las rutas DNS.** Confirme qué solucionador gestiona las consultas de cada carga de trabajo.
- **Copiar todos los registros a todos los servicios de análisis.** Seleccione los destinos de búsqueda y archivo que correspondan a las necesidades operativas.
- **Interpretar la ausencia de resultados como prueba de que no hubo actividad.** Verifique la configuración, el estado de entrega, los filtros, la retención y la cobertura temporal.
:::

:::exam-lens Enfoque del examen
- Seleccione registros de VPC, puerta de enlace de tránsito, DNS, borde y aplicación según la ruta del tráfico.
- Explique qué pueden mostrar los metadatos de flujo y qué no pueden demostrar.
- Elija entre el análisis interactivo de CloudWatch Logs y el análisis de archivos en S3.
- Identifique el análisis sintáctico, la normalización, las marcas de tiempo y los identificadores de correlación como aspectos que afectan a varias fuentes.
- Valide la configuración del registro y la entrega antes de interpretar una búsqueda sin resultados.
:::

## Resumen

- Cada fuente de registros responde a una parte distinta de una investigación.
- La topología de red y las rutas del solucionador determinan qué registros de red son pertinentes.
- CloudWatch Logs admite búsquedas operativas centralizadas; S3 admite patrones de análisis duradero.
- La correlación depende de identificadores confiables, del significado de los campos y de la interpretación de las marcas de tiempo.
- El estado de entrega y de retención debe formar parte de la revisión de evidencias.
- Una consulta sin resultados no demuestra que no hubo actividad hasta que se establezca la cobertura de las fuentes.
