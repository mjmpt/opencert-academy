---
id: sap-l-4.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.2
lang: es
title: 'Diseño de arquitecturas de recuperación ante desastres: RTO, RPO y las cuatro estrategias de DR'
summary: RTO acota el tiempo de inactividad; RPO acota la pérdida de datos. Las estrategias más baratas intercambian recuperación más larga por
  menor coste corriente. Pilot light, warm standby y active active forman un espectro de coste. La medición del retardo fija el RPO honesto. Una
  DR no probada es una DR supuesta, que no es DR en absoluto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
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
Una plataforma de pagos opera en una Region. La dirección fija objetivos de recuperación tras un hallazgo regulador: los servicios críticos de pago deben recuperarse en cuatro horas con como máximo quince minutos de pérdida de datos, mientras los sistemas de informes toleran un día. El plan actual de copias restaura una base de datos en nueve horas y nunca se ha probado. Usted necesita estrategias de DR asignadas por carga a objetivos de tiempo y punto de recuperación, con el coste subiendo solo donde los objetivos lo exigen.
:::

## Lo que necesita saber

### Los objetivos de recuperación guían la selección de estrategia

El objetivo de tiempo de recuperación, RTO, es el tiempo máximo aceptable para restaurar el servicio tras un desastre. El objetivo de punto de recuperación, RPO, es la máxima pérdida de datos aceptable medida hacia atrás desde el momento del desastre. El coste de estrategia sube cuando ambos números se reducen. Backup and restore mantiene copias de datos con infraestructura corriente mínima, logrando RTO y RPO largos fijados por la frecuencia de copias y la duración de restauración. Pilot light mantiene un entorno central mínimo listo en la Region de recuperación, como una base de datos reducida y red, para que los sistemas de negocio escalen rápido. Warm standby ejecuta una copia reducida pero funcional del entorno, recortando el tiempo de recuperación con coste estable. Multi site active active sirve producción en varias Regions concurrentemente, logrando el menor RTO y RPO con el mayor coste y complejidad de consistencia de datos.

Las cuatro estrategias son un espectro aplicado por carga, no una sola elección para todo el entorno. Los niveles de autorización de pagos con un RTO de cuatro horas y un RPO de quince minutos pueden encajar en warm standby con replicación frecuente. Los informes con un día de tolerancia encajan en backup and restore. El examen espera que las personas candidatas lean los valores de RTO y RPO en el enunciado y seleccionen la estrategia más barata que los cumpla, resistiendo la respuesta por defecto de active active en todas partes. Infrastructure as code vuelve los entornos pilot light y warm standby desplegables y probables, lo que reduce el tiempo de recuperación sin coste permanente duplicado de producción.

La selección de estrategia se afila cuando los objetivos de recuperación los cuestionan las personas responsables en lugar de aceptarse como solicitudes iniciales. Un RTO de cuatro horas que nadie ha tasado puede exigir en silencio gasto en warm standby para sistemas cuyo impacto de negocio tolera un día, mientras un RPO de quince minutos aceptado a la ligera puede imponer replicación continua para datos cuya ventana de pérdida el negocio intercambiaría contento por economía de copias. El taller de arquitectura presenta por tanto cada objetivo con su curva de coste de estrategia, y las personas responsables firman la combinación que financian. La gravedad de datos complica la ruta más barata, porque un warm standby en una Region distante aún necesita niveles de aplicación, secretos, certificados y endpoints de integración desplegados allí, y esas dependencias a menudo empujan diseños pilot light hacia warm standby en la práctica. La cadencia de pruebas debe coincidir con la tasa de cambio, ya que un standby ejercitado anualmente en un entorno que despliega semanalmente es un artefacto histórico. Los deberes de comunicación con reguladores y clientes también entran en los objetivos de recuperación, porque un servicio técnicamente recuperado cuya comunicación de estado se retrasa crea un segundo incidente. El diseño profesional de DR registra objetivos, estrategias financiadas, retardo medido y resultados de ejercicios por carga, para que la dirección revise la recuperación como una capacidad comprada con evidencia en lugar de un diagrama con intenciones.

### Elecciones de replicación de datos tras cada estrategia

El movimiento de datos tras una estrategia de DR debe coincidir con el RPO. Las copias automáticas de RDS y Aurora con recuperación a un punto en el tiempo apoyan estrategias basadas en restauración con RPO determinado por la retención de copias y logs de transacciones. Las réplicas de lectura entre Regions y las bases de datos globales de Aurora replican continuamente con retardo medible, apoyando pilot light y warm standby con RPO en minutos o segundos según el retardo. La replicación entre Regions de S3 y las copias de bóvedas de copia apoyan la recuperación de objetos y archivos. Las tablas globales de DynamoDB replican cambios de elementos entre Regions para patrones multisitio con aceptación de consistencia por elemento. El retardo medido bajo carga, no los adjetivos del proveedor, fija el número honesto de RPO.

La preparación del nivel de aplicación completa la estrategia. Una base de datos warm standby sin arquitectura de aplicación desplegable tras una conmutación Route 53 es un diseño a medias. Las plantillas de infraestructura como código, AMI, imágenes de contenedor y configuración deben existir en la Region de recuperación bajo el mismo control de cambios que producción, probadas conmutando realmente en ejercicios de DR. La conmutación DNS con comprobaciones de estado y valores TTL cortos dirige a usuarias, mientras los pasos de promoción del nivel de datos son runbooks automatizados con puertas cronometradas. Al hallazgo regulador del escenario se responde solo cuando un ejercicio cronometrado prueba la recuperación dentro de cuatro horas con quince minutos de pérdida de datos.

### Coste, complejidad y disciplina de pruebas

El coste de DR lo domina la capacidad duplicada corriendo y replicando datos continuamente. Pilot light minimiza el coste corriente aceptando tiempo de escalado durante la recuperación. Warm standby paga capacidad reducida corriendo continuamente. Multi site active active paga cerca del doble del coste de producción más transferencia entre Regions e ingeniería de consistencia. Backup and restore paga almacenamiento por copias y tiempo de recuperación durante la restauración. El diseño indica el coste mensual de DR por carga junto a su RTO y RPO, para que la dirección financie objetivos con conocimiento en lugar de descubrirlos en la factura.

Las pruebas son un componente de estrategia, no un extra opcional. Los game days y ejercicios programados de DR conmutan entornos pilot light, restauran copias en cuentas aisladas, miden el RTO y RPO logrados, y registran huecos como tickets de ingeniería. Un warm standby no probado decae cuando cambia producción, porque AMI, esquemas y DNS derivan lejos de la copia de recuperación. La automatización de runbooks mediante Systems Manager y los despliegues activados por canalización mantienen actuales los entornos de recuperación. El examen premia repetidamente respuestas que incluyen recuperación probada, objetivos medidos y selección de estrategia por carga frente a diseños monolíticos.

## Cómo funciona en la práctica

Asigne estrategias por carga desde los objetivos, replique datos para igualar cada RPO, y pruebe la recuperación por ejercicio. El bloque de comandos inicia una forma de punto de recuperación bajo demanda de AWS Backup para el nivel basado en restauración.

```bash
aws backup list-recovery-points-by-backup-vault --backup-vault-name payments-vault --region us-west-2
aws backup describe-recovery-point --recovery-point-arn arn:aws:backup:us-west-2:111122223333:recovery-point/0123456789abcdef0 --region us-west-2
```

Paso 1: registre RTO y RPO por carga con responsables de negocio. Los informes aceptan backup and restore. Los servicios de pago exigen warm standby. Los niveles de contenido estático con servicio Multi Region ya cumplen objetivos mediante CDN y objetos replicados.

Paso 2: replique datos de pago continuamente a la Region de recuperación con alarmas de retardo medido ligadas al RPO de quince minutos. Despliegue la capacidad de aplicación piloto y standby desde las mismas plantillas de infraestructura que producción.

Paso 3: publique la conmutación DNS con comprobaciones de estado de Route 53 y un TTL corto para el endpoint de pagos, y automatice los pasos de promoción del standby como runbooks con puertas cronometradas y criterios de reversión.

Paso 4: ejecute un ejercicio cronometrado de conmutación en una ventana de mantenimiento, mida el RTO y RPO logrados frente a objetivos, corrija huecos, y repita trimestralmente para que la deriva no pueda invalidar en silencio el diseño.

### Comparación

| Estrategia | Forma típica de RTO y RPO | Coste corriente |
| --- | --- | --- |
| Backup and restore | Horas a un día, RPO por frecuencia de copias | Solo copias de almacenamiento |
| Pilot light | Decenas de minutos a horas para escalar | Entorno central mínimo |
| Warm standby | Minutos a decenas de minutos | Entorno funcional reducido |
| Multi site active active | Tiempo de inactividad casi cero, segundos de riesgo de pérdida de datos | Producción casi duplicada en todas partes |

:::predict Un servicio de pagos requiere un RTO de 4 horas y un RPO de 15 minutos; el ejercicio de recuperación más reciente tardó 9 horas, mientras que el nivel de informes tolera un día de recuperación. ¿Qué estrategia debería financiar la persona responsable para cada carga de trabajo?
Use una estrategia de recuperación que cumpla el objetivo de cada carga de trabajo. El nivel de pagos necesita una recuperación más rápida que la que ofrece el plan probado de copia de seguridad y restauración, así que evalúe una instancia de espera en caliente con replicación continua y una demora medida inferior a 15 minutos. Mantenga la copia de seguridad y restauración para informes si la duración de restauración y la frecuencia de las copias cumplen los objetivos de un día. Registre el coste mensual y demuestre la ruta de pagos en un ejercicio cronometrado. No elija activo-activo por defecto porque cuesta más y añade trabajo de coherencia sin pruebas de que estos objetivos lo requieran.
:::

:::warning Errores comunes
- Seleccionar active active para cada carga sin atender sus objetivos indicados.
- Citar el RPO desde el marketing de replicación en lugar del retardo medido bajo carga de producción.
- Mantener una base de datos standby sin nivel de aplicación desplegable ni conmutación DNS tras ella.
- Tratar la existencia de copias como prueba de recuperación sin un ejercicio cronometrado de restauración.
- Permitir que entornos standby deriven de AMI, esquemas y configuración de producción.
:::

:::exam-lens Enfoque del examen
- Derive la estrategia por carga desde sus valores de RTO y RPO.
- Iguale el retardo de replicación de datos al RPO y mídelo continuamente.
- Despliegue entornos de recuperación desde las mismas plantillas que producción.
- Conmute usuarias con comprobaciones de estado y valores TTL cortos.
- Pruebe objetivos con ejercicios cronometrados y cierre los huecos hallados.
:::

## Resumen

- RTO acota el tiempo de inactividad; RPO acota la pérdida de datos.
- Las estrategias más baratas intercambian recuperación más larga por menor coste corriente.
- Pilot light, warm standby y active active forman un espectro de coste.
- La medición del retardo fija el RPO honesto.
- Una DR no probada es una DR supuesta, que no es DR en absoluto.
