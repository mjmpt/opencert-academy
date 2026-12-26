---
id: sap-l-4.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.2
lang: es
title: 'Implementación de recuperación ante desastres: conmutación DNS, datos entre Regions y runbooks de recuperación'
summary: El TTL DNS decide con qué rapidez los clientes respetan la conmutación. Las comprobaciones de estado deben sondear preparación real,
  no apertura de puertos. Promover sin cercar arriesga datos de cerebro dividido. Los runbooks bajo control de cambios ganan a la recuperación
  improvisada. El regreso a la Region primaria forma parte del diseño.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
  title: Choosing a routing policy (Amazon Route 53)
  checked: 2026-12-10
  expect:
  - routing policy
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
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
Un diseño warm standby existe en papel en una segunda Region. Durante el ejercicio anual, el DNS siguió apuntando al primario fallido durante veinte minutos, la base de datos standby quedó atrás en cambios de esquema de producción, y las personas operadoras improvisaron pasos de promoción desde mensajes de chat. Usted necesita disciplina de implementación para conmutación de tráfico, promoción de datos y runbooks automatizados que vuelvan la recuperación un procedimiento ensayado.
:::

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

:::predict Durante un ejercicio regional, las comprobaciones de estado de Route 53 pasan porque el puerto de espera está abierto, pero se desconoce si la aplicación está lista y la demora de replicación es de 22 minutos frente a un RPO de 15 minutos. ¿Debería la persona operadora promover la instancia de espera?
No. Un puerto abierto no demuestra que la aplicación esté lista, y la demora medida supera el objetivo aceptado de pérdida de datos. Mantenga la instancia principal como autoridad mientras el equipo valida la disponibilidad de la aplicación e investiga la demora. Aplique el umbral de cancelación del manual operativo, aísle la instancia principal anterior antes de cualquier promoción y promueva solo cuando la persona responsable de los datos acepte un estado medido dentro del límite del RPO. Registre por separado los tiempos de detección, decisión, promoción y recuperación de los clientes. Un cambio de DNS por sí solo no hace segura una promoción de datos insegura.
:::

```oca-lab
{
  "id": "sap-c03-dns-recovery-gate",
  "type": "branch",
  "title": "Exija disponibilidad y seguridad de los datos para promover en otra región",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El puerto de la instancia de espera responde, pero no se ha comprobado el punto de disponibilidad y la demora de replicación es de 22 minutos frente a un RPO de 15 minutos. ¿Qué debería hacer la persona que dirige el incidente?",
      "choices": [
        {
          "label": "Mantener la instancia principal como autoridad, verificar que la aplicación esté lista y resolver la demora o aceptarla expresamente dentro del límite del RPO.",
          "verdict": "best",
          "outcome": "El equipo conserva una autoridad de datos conocida mientras comprueba la disponibilidad del servicio y el punto de recuperación medido.",
          "explain": "La promoción requiere tanto que la aplicación esté lista como un estado de datos aceptado. Compare la demora medida con el umbral del RPO y registre la decisión de la persona responsable antes de continuar.",
          "next": "second"
        },
        {
          "label": "Promover ahora porque la comprobación de estado de DNS detecta un puerto abierto.",
          "verdict": "avoid",
          "outcome": "El tráfico podría llegar a una aplicación que no está lista, mientras la promoción excede el intervalo aceptado de pérdida de datos.",
          "explain": "Una prueba de puerto no confirma que la aplicación esté lista, y una demora de 22 minutos queda fuera del RPO de 15 minutos. Detenga la promoción hasta cumplir las condiciones del manual operativo."
        }
      ]
    },
    "second": {
      "prompt": "La región principal vuelve a responder mientras el personal operador prepara la instancia de espera. ¿Qué debe ocurrir antes de que esta empiece a aceptar escrituras?",
      "choices": [
        {
          "label": "Aísle la instancia principal anterior mediante los pasos aprobados y después siga el manual operativo de promoción y verifique la nueva instancia de escritura.",
          "verdict": "best",
          "outcome": "Durante la transición, solo una región sigue autorizada para aceptar escrituras.",
          "explain": "Una instancia principal que vuelve, pero sigue aislada por una partición, puede generar escrituras divergentes. El manual operativo debe aislar la instancia de escritura anterior antes de promover la instancia de espera y después verificar la instancia de escritura elegida y la ruta de la aplicación."
        },
        {
          "label": "Permitir que ambas regiones acepten escrituras hasta que caduquen las cachés de DNS y luego comparar sus registros.",
          "verdict": "avoid",
          "outcome": "El proceso de recuperación puede crear datos divididos antes de que los clientes converjan en un único punto de conexión.",
          "explain": "El TTL de DNS no aísla una instancia de escritura de base de datos. Evite escrituras simultáneas mediante el paso de aislamiento aprobado antes de la promoción."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Ajustar un TTL largo en registros de conmutación y culpar al DNS cuando usuarias permanecen en el endpoint fallido.
- Promover un standby cuyo esquema queda atrás de producción por migraciones sin aplicar.
- Promover sin cercar un primario particionado, creando escrituras divergentes.
- Mantener pasos de promoción en mensajes de chat en lugar de runbooks versionados.
- Ejercitar solo la restauración de base de datos mientras DNS y escalado de aplicación permanecen sin probar.
:::

:::exam-lens Enfoque del examen
- Impulse la conmutación de tráfico con comprobaciones de estado y valores TTL cortos.
- Despliegue y migre ambas Regions desde una canalización para evitar deriva.
- Cerque el antiguo primario antes de promover el standby.
- Codifique promoción, pruebas de humo y notificaciones en runbooks automatizados.
- Ejercite la ruta completa y registre objetivos logrados por fase.
:::

## Resumen

- El TTL DNS decide con qué rapidez los clientes respetan la conmutación.
- Las comprobaciones de estado deben sondear preparación real, no apertura de puertos.
- Promover sin cercar arriesga datos de cerebro dividido.
- Los runbooks bajo control de cambios ganan a la recuperación improvisada.
- El regreso a la Region primaria forma parte del diseño.
