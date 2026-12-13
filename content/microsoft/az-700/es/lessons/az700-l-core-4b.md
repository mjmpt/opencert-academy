---
id: az700-l-core-4b
exam: az-700
lang: es
title: Aplicar la protección contra DDoS y evaluar los hallazgos de seguridad de red
summary: Verifica el alcance de la protección contra DDoS y distingue la telemetría
  de ataques de las recomendaciones de postura de Defender for Cloud y las rutas de
  ataque modeladas.
---

## Escenario

Un servicio público de venta de entradas recibe un gran volumen de tráfico entrante durante un evento programado. El equipo de redes necesita confirmar si la protección contra DDoS está configurada, dónde revisar la telemetría de ataques y cómo priorizar hallazgos independientes de Defender for Cloud sobre recursos de red expuestos. El responsable de seguridad quiere pruebas que distingan la mitigación de ataques de las recomendaciones de postura.

## Lo que necesitas saber

### La protección contra DDoS es un control de disponibilidad

Azure DDoS Protection ayuda a proteger los recursos de acceso público en redes virtuales frente a ataques distribuidos de denegación de servicio. DDoS Network Protection se asocia a una red virtual y protege los recursos de IP pública aptos de esa red. El plan de protección y la asociación con la red deben formar parte del diseño. La existencia de un punto de conexión público por sí sola no demuestra que la protección prevista esté activa.

La protección contra DDoS se centra en la disponibilidad durante los ataques a la capa de red. No es un firewall de aplicaciones, un control de identidad ni un sustituto de un diseño seguro de aplicaciones. Un firewall de aplicaciones web aborda las amenazas de la capa de aplicación HTTP mediante sus propias directivas y reglas. Los grupos de seguridad de red filtran el tráfico según las reglas configuradas. Estos servicios abordan distintas capas de amenazas y pueden utilizarse conjuntamente.

Cuando la protección está habilitada, Azure supervisa los patrones de tráfico y aplica mitigaciones cuando detecta un ataque. Los operadores deben saber qué red virtual y recursos de IP pública están dentro del alcance, cómo consultar la telemetría de ataques y los informes de mitigación, y quién recibe las alertas. Un ejercicio de simulación debe validar los contactos para incidentes y los pasos de respuesta del equipo de aplicaciones. No equipares un plan configurado con un proceso de incidentes probado.

### Interpreta los hallazgos de Defender for Cloud como evidencia de postura

Microsoft Defender for Cloud ofrece recomendaciones y contexto sobre la postura de seguridad de los recursos en la nube. Secure Score resume la postura según las recomendaciones y los controles de seguridad. Una recomendación relacionada con la red señala una brecha de configuración o una oportunidad de mejora. No significa que se esté produciendo un ataque DDoS activo. Prioriza una recomendación según la exposición, la importancia para el negocio, la posibilidad de explotación y el impacto de la corrección; luego asigna un responsable y una fecha límite.

El análisis de rutas de ataque identifica rutas que podrían permitir que un atacante llegue a un recurso de alto valor al combinar condiciones de seguridad pertinentes. La ruta ayuda a los equipos a entender cómo un problema de configuración contribuye al riesgo. Revisa los nodos y las aristas, valida que los recursos y las relaciones estén actualizados e identifica la corrección específica que interrumpe la ruta. Una ruta de ataque es el resultado de un análisis de riesgos, no una prueba de que un atacante la haya recorrido.

Cloud Security Explorer permite a los equipos de seguridad consultar e investigar la postura de seguridad en la nube y las relaciones entre recursos. Úsalo para identificar recursos que coincidan con una pregunta de riesgo, como los activos expuestos públicamente que están conectados a datos confidenciales. Complementa las recomendaciones y las rutas de ataque al facilitar la detección y la investigación de recursos. Valida el alcance, la selección de suscripciones y los permisos antes de interpretar un resultado vacío como prueba de que no hay recursos expuestos.

### Mantén separados los indicadores operativos

La telemetría de DDoS responde si la protección detectó o mitigó un ataque y cómo se comportó el recurso protegido. Las recomendaciones de Defender responden si la configuración de un recurso cumple un control de seguridad o una práctica recomendada. Las rutas de ataque muestran una ruta modelada a través de condiciones que pueden aumentar el riesgo. Cloud Security Explorer permite realizar consultas sobre las relaciones de postura. Estas son vistas de seguridad relacionadas, pero sus pruebas y acciones de respuesta son diferentes.

Un flujo operativo sólido vincula cada hallazgo con el responsable del control. El equipo de operaciones de red es responsable del alcance de la protección, la telemetría y la respuesta ante problemas de disponibilidad. El equipo de seguridad en la nube es responsable de clasificar la postura y priorizar los riesgos. El propietario de la aplicación valida el impacto en los usuarios y la recuperación. Cada equipo debe utilizar marcas de tiempo, identificadores de recursos y referencias de incidentes para correlacionar las pruebas, sin tratar un cambio en la puntuación como una alerta de interrupción.

## Cómo funciona en la práctica

Antes del lanzamiento de la venta de entradas, la empresa hace un inventario de los recursos de IP pública que sirven de frente a la aplicación. El ingeniero de redes verifica que la VNet pertinente esté asociada a la configuración prevista de DDoS Network Protection y que los recursos de IP pública estén dentro del alcance. El equipo confirma el acceso a las vistas de supervisión y prueba la ruta de alertas con una notificación de un entorno que no sea de producción. El procedimiento para el evento identifica a las personas que revisarán la telemetría de ataques y se comunicarán con el equipo de aplicaciones.

Durante un evento de tráfico, el operador consulta los datos de supervisión de DDoS y los indicadores de estado del servicio de los recursos protegidos. Si se informa de una mitigación, el registro del incidente incluye la IP pública afectada, las horas de inicio y finalización, el impacto observado y los detalles de la mitigación. Los registros de la aplicación y la telemetría propia del WAF ayudan a determinar si también se ven afectadas solicitudes legítimas. La protección DDoS de red no explica todas las respuestas 5xx ni todas las ralentizaciones de la aplicación.

En una revisión de postura independiente, Defender for Cloud muestra una recomendación de red para un punto de conexión de administración cuya exposición es más amplia de lo necesario. El revisor comprueba su alcance, responsable y ruta de corrección. Una ruta de ataque conecta ese punto de conexión con una carga de trabajo confidencial mediante una relación de identidad o de red. El equipo elimina la exposición innecesaria, valida que la ruta ya no aparezca y registra el estado de la recomendación. La corrección debe probarse para comprobar su impacto operativo antes de implementarla en producción.

Para realizar una búsqueda más amplia, un analista de seguridad consulta Cloud Security Explorer en busca de recursos que coincidan con una condición de exposición definida. El analista registra los criterios de consulta y el alcance de las suscripciones, y luego valida resultados representativos frente a la configuración de los recursos. Esto evita hacer afirmaciones excesivas basadas en una consulta que omitió una suscripción o utilizó una condición demasiado restrictiva.

| Fuente de evidencia | Qué puede establecer | Responsable de la respuesta |
| --- | --- | --- |
| Supervisión e informes de mitigación de DDoS | Actividad de protección y recurso público afectado durante un evento | Operaciones de red |
| Secure Score de Defender for Cloud | Recomendaciones de postura y estado de los controles de seguridad | Seguridad en la nube y propietario del recurso |
| Análisis de rutas de ataque | Una ruta modelada que aumenta el riesgo para un recurso | Arquitectura de seguridad y responsables a lo largo de la ruta |
| Cloud Security Explorer | Recursos y relaciones que coinciden con una consulta de investigación | Analista de seguridad en la nube |
| Registros del WAF | Inspección de solicitudes de la capa de aplicación y resultados de las reglas | Seguridad de aplicaciones |

## Errores comunes

- Tratar la protección contra DDoS como un firewall de aplicaciones web. Abordan distintas capas de tráfico e indicadores.
- Suponer que todas las IP públicas de la suscripción están protegidas. Verifica la asociación con la VNet y el alcance de los recursos.
- Interpretar una recomendación de Defender como prueba de un ataque activo. Informa sobre la postura, no sobre el tráfico de ataques en curso.
- Tratar una ruta de ataque como prueba de vulneración. Modela relaciones de riesgo y requiere validación y corrección.
- Interpretar una puntuación Secure Score más alta como prueba de que un servicio está en buen estado. La postura y la disponibilidad en tiempo de ejecución son medidas diferentes.
- Confiar en un resultado vacío de Cloud Security Explorer sin comprobar el alcance de la consulta y los permisos.

## Enfoque del examen

- Selecciona DDoS Network Protection para proteger la disponibilidad en la capa de red de los recursos públicos dentro del alcance.
- Distingue la mitigación de DDoS de la inspección del WAF y el filtrado de NSG.
- Interpreta Secure Score y las recomendaciones como evidencia de postura.
- Usa el análisis de rutas de ataque para entender las condiciones de riesgo vinculadas, no para afirmar que hubo una vulneración.
- Usa Cloud Security Explorer para consultar las relaciones entre recursos y verificar el alcance de la búsqueda.

## Resumen

- La protección contra DDoS aborda los ataques a la disponibilidad en la capa de red de los recursos dentro del alcance.
- El WAF, los NSG y la protección contra DDoS cubren controles y tipos de evidencia diferentes.
- Las recomendaciones de Defender for Cloud y Secure Score describen la postura de seguridad.
- Las rutas de ataque modelan relaciones de riesgo y orientan correcciones específicas.
- Cloud Security Explorer permite investigar los recursos y sus relaciones dentro de un alcance definido.
