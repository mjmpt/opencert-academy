---
id: sap-l-4.2b
exam: sap-c03
lang: es
title: "Implementación de recuperación ante desastres: conmutación DNS, datos entre Regions y runbooks de recuperación"
summary: "['El TTL DNS decide con qué rapidez los clientes respetan la conmutación.', 'Las comprobaciones de estado deben sondear preparación real, no apertura de puertos.', 'Promover sin cercar arriesga datos de cerebro dividido.', 'Los runbooks bajo control de cambios ganan a la recuperación improvisada.', 'El regreso a la Region primaria forma parte del diseño.']"
---

## Escenario

Un diseño warm standby existe en papel en una segunda Region. Durante el ejercicio anual, el DNS siguió apuntando al primario fallido durante veinte minutos, la base de datos standby quedó atrás en cambios de esquema de producción, y las personas operadoras improvisaron pasos de promoción desde mensajes de chat. Usted necesita disciplina de implementación para conmutación de tráfico, promoción de datos y runbooks automatizados que vuelvan la recuperación un procedimiento ensayado.

## Lo que necesita saber

### Conmutación de tráfico con comprobaciones de estado y diseño de TTL

El enrutamiento de conmutación de Route 53 devuelve un registro primario mientras su comprobación de estado pasa y un registro secundario cuando falla. Las comprobaciones de estado pueden sondear un endpoint por HTTPS, TCP o HTTP con umbrales e intervalos de solicitud que deciden la velocidad de detección. Las comprobaciones calculadas combinan comprobaciones hijas para expresar condiciones especializadas como que fallen dos Regions. El aplanamiento CNAME en el ápice y los registros alias a balanceadores y distribuciones mantienen nombres estables entre cambios de endpoint. Los valores TTL en registros de conmutación controlan cuánto tiempo los clientes guardan en caché la respuesta primaria, así que un TTL de cinco minutos puede dejar a usuarias varadas tras una decisión DNS correcta, mientras un TTL muy corto aumenta el volumen de consultas a Route 53.

Global Accelerator ofrece una forma distinta de conmutación con una dirección anycast fija y grupos de endpoints cuyos pesos y salud determinan la dirección sin dependencia del TTL DNS. Elegir entre conmutación de Route 53 y Global Accelerator es una decisión de latencia, comportamiento de clientes y tipo de endpoint que el examen evalúa. En cualquier caso, la conmutación debe ejercitarse con clientes reales, porque las cachés de resolver y el agrupamiento de conexiones de aplicación pueden mantener tráfico en un endpoint fallido tras cambiar las respuestas DNS. El drenaje de conexiones y el comportamiento de reintento del cliente pertenecen a los criterios del ejercicio.

El ajuste de TTL y comprobaciones de estado interactúa con el comportamiento de clientes en formas que los ejercicios deben medir en lugar de suponer. Las aplicaciones móviles y bibliotecas guardan en caché DNS agresivamente más allá de los TTL del resolver en algunas pilas, los pools de conexiones mantienen endpoints muertos abiertos, y las conexiones HTTP de larga duración sobreviven por completo a cambios DNS. Los ejercicios de conmutación con clientes reales y patrones de conexión estilo producción exponen estos comportamientos, tras los cuales los diseños añaden tiempos de espera de drenaje de conexiones, configuración de reintento del cliente y sesiones más cortas donde la carga lo permite. Los umbrales de comprobación de estado equilibran velocidad de detección frente a conmutación falsa, porque una regla agresiva de tres fallos durante un evento transitorio de pérdida de paquetes puede mover tráfico de producción a una Region standby innecesariamente y crear el problema de cercado de cerebro dividido bajo carga. Las comprobaciones calculadas ayudan en casos compuestos, como exigir tanto salud de aplicación como preparación de base de datos antes de declarar fallido el primario. Los runbooks de promoción también necesitan criterios de aborto, porque promover con retardo más allá del presupuesto de RPO intercambia tiempo de inactividad por pérdida de datos que el negocio puede rechazar si el primario vuelve minutos después. Registrar por separado tiempo de detección, tiempo de decisión, duración de promoción y recuperación observada por clientes muestra qué fase domina cada ejercicio, y el trabajo de mejora se dirige a la fase dominante en lugar de la pantalla más visible.

### Promoción de datos sin improvisación

La promoción de datos entre Regions sigue el mecanismo de replicación por almacén. Una réplica de lectura se promueve a primario independiente, los clústeres secundarios de bases de datos globales de Aurora se gestionan mediante controles de conmutación, la replicación de S3 se vuelve autoritativa para lecturas en la Region de recuperación, y las escrituras de tablas globales de DynamoDB continúan en la Region superviviente. La deriva de esquemas y configuración entre Regions es el fallo silencioso en el escenario, prevenido desplegando ambas Regions desde las mismas plantillas de infraestructura y canalización de migración para que las versiones de esquema avancen juntas. Los runbooks de promoción indican el orden exacto, las consultas de verificación, los umbrales de retardo que abortan la promoción, y el punto sin retorno tras el cual la reversión significa resincronizar el antiguo primario.

El riesgo de cerebro dividido debe abordarse explícitamente. Si la Region primaria está particionada en lugar de destruida, las escrituras en ambas Regions pueden divergir. Cercar el antiguo primario mediante retirada DNS, aislamiento por security group y revocación de credenciales antes de promover el standby evita escrituras dobles. Para diseños active active el modelo de consistencia acepta ventanas de divergencia por diseño. La implementación profesional de DR nombra los pasos de cercado, las puertas de promoción y el procedimiento de resincronización para regresar a la Region primaria, porque una recuperación que crea dos primarios ha intercambiado una interrupción por corrupción de datos.

### Runbooks, automatización y cadencia de ejercicios

Los runbooks de automatización de Systems Manager codifican pasos de promoción con puertas de aprobación, reintentos y notificaciones. Las canalizaciones de infraestructura despliegan entornos de recuperación idénticos a producción, y los ejercicios programados rotan entre combinaciones de fallo: pérdida de zona, pérdida de Region, restauración por corrupción de datos, y conmutación solo DNS. Cada ejercicio registra tiempo de detección, tiempo de decisión, duración de promoción, retardo de datos en la promoción y tiempo de recuperación de cara a usuarias frente a objetivos. Los hallazgos se vuelven tickets con responsables, y la versión del runbook usada en el ejercicio se registra para que el procedimiento mismo esté bajo control de cambios.

La preparación operativa también cubre a las personas. El personal de guardia necesita credenciales temporales preautorizadas para la cuenta de recuperación, plantillas de comunicación ensayadas para clientes y reguladores, y acceso a paneles en la Region de recuperación. Los controles de radio de explosión de game day impiden que un ejercicio se vuelva un incidente. El examen espera respuestas de DR que combinen la elección de estrategia de la lección anterior con estas mecánicas de implementación: DNS con comprobaciones de estado, replicación medida, promoción cercada, runbooks automatizados y objetivos ejercitados.

## Cómo funciona en la práctica

Automatice la promoción como un runbook, cerque el antiguo primario, y ejercite DNS más conmutación de datos juntos. El bloque de comandos crea la forma de parámetros de comprobación de estado de Route 53 usada para el endpoint primario.

```bash
aws route53 create-health-check --caller-reference payments-primary-2026 --health-check-config Type=HTTPS,FullName=payments.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,RequestInterval=30,MeasureLatency=true
```

Paso 1: publique registros de conmutación con un TTL de treinta a sesenta segundos, comprobaciones de estado que sondeen el endpoint real de preparación, y alarmas sobre cambios de estado de comprobación al canal de incidentes.

Paso 2: despliegue ambas Regions desde una canalización con migraciones de esquema aplicadas a almacenes de datos standby en la misma programación, y alarme continuamente sobre retardo de replicación frente al presupuesto de RPO.

Paso 3: codifique la promoción en un runbook de automatización de Systems Manager: cerque el primario, verifique el retardo, promueva almacenes de datos, escale el nivel standby, cambie el peso DNS, ejecute pruebas de humo, y notifique a interesadas en cada puerta.

Paso 4: ejercite trimestralmente con escenarios rotativos, cronometre cada fase, y archive huecos como cambios de canalización o runbook. Ensaye el regreso a la Region primaria tras el ejercicio, incluida la resincronización de escrituras tomadas en la Region standby.

### Comparación

| Elemento de recuperación | Fallo que evita | Evidencia de ejercicios |
| --- | --- | --- |
| Registros de conmutación con TTL corto | Usuarias guardadas en caché en un endpoint primario fallido | Duración de conmutación medida por clientes |
| Comprobaciones calculadas de estado | Conmutación falsa en una sola ruta de sondeo | Línea de tiempo de estados de comprobación |
| Cercado antes de la promoción | Escrituras de cerebro dividido en dos Regions | Registro de aislamiento del antiguo primario |
| Misma canalización en ambas Regions | Deriva de esquemas en el standby | Informe de paridad de versiones de despliegue |
| Runbook automatizado de promoción | Pasos improvisados bajo presión | Log cronometrado de ejecución del runbook |

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Ajustar un TTL largo en registros de conmutación y culpar al DNS cuando usuarias permanecen en el endpoint fallido.
- Promover un standby cuyo esquema queda atrás de producción por migraciones sin aplicar.
- Promover sin cercar un primario particionado, creando escrituras divergentes.
- Mantener pasos de promoción en mensajes de chat en lugar de runbooks versionados.
- Ejercitar solo la restauración de base de datos mientras DNS y escalado de aplicación permanecen sin probar.

## Enfoque del examen

- Impulse la conmutación de tráfico con comprobaciones de estado y valores TTL cortos.
- Despliegue y migre ambas Regions desde una canalización para evitar deriva.
- Cerque el antiguo primario antes de promover el standby.
- Codifique promoción, pruebas de humo y notificaciones en runbooks automatizados.
- Ejercite la ruta completa y registre objetivos logrados por fase.

## Resumen

- El TTL DNS decide con qué rapidez los clientes respetan la conmutación.
- Las comprobaciones de estado deben sondear preparación real, no apertura de puertos.
- Promover sin cercar arriesga datos de cerebro dividido.
- Los runbooks bajo control de cambios ganan a la recuperación improvisada.
- El regreso a la Region primaria forma parte del diseño.
