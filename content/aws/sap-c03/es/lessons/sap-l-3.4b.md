---
id: sap-l-3.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.4
lang: es
title: 'Arquitectura de costes de almacenamiento y bases de datos: estratificación de sistemas de extremo a extremo'
summary: La estratificación une el tiempo de retención con la frecuencia de acceso. Cada ubicación de copia pertenece a la misma matriz. La capacidad
  inactiva de warehouse y desarrollo es desperdicio de programación. Las copias de seguridad necesitan ciclo de vida y caducidad como los primarios.
  La eliminación programada es un control de coste y riesgo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
  title: What is Amazon Redshift (AWS)
  checked: 2026-12-10
  expect:
  - redshift
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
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
Una plataforma de datos aterriza archivos sin procesar en S3, los mantiene calientes durante siete años, los copia cada noche a Redshift con clústeres siempre activos, respalda cada snapshot dos veces entre Regions, y sirve una API de informes desde la base de datos transaccional. El gasto total de almacenamiento y bases de datos crece mientras nadie puede indicar la necesidad de retención por conjunto de datos. Usted necesita un diseño de estratificación de extremo a extremo donde cada nivel justifique su coste con una necesidad indicada de retención y acceso.
:::

## Lo que necesita saber

### Estratificar datos por retención y acceso conjuntamente

La estratificación de almacenamiento une dos ejes: cuánto tiempo deben retenerse los datos y con qué frecuencia se accede a ellos. Los datos operativos calientes sirven ahora a usuarias y pertenecen a niveles de precio rápido con retención corta. Los datos analíticos templados sirven informes durante meses y pertenecen a clases de acceso poco frecuente o capacidad de warehouse optimizada en almacenamiento. Los datos de archivo fríos sirven la retención de auditoría y legal y pertenecen a clases Glacier con latencia de recuperación aceptada, o a bóvedas de copia con caducidad por ciclo de vida. Los datos caducados no pertenecen a ningún lugar y su eliminación se programa, porque retener datos más allá de la necesidad paga coste de almacenamiento y aumenta el alcance de filtración y descubrimiento a la vez.

La estratificación de extremo a extremo asigna a cada conjunto de datos una fila en una matriz de retención y acceso antes de elegir herramientas. Los registros con retención regulatoria reciben niveles de archivo más Object Lock donde se exige inmutabilidad. La telemetría y los logs reciben retención caliente corta, transición a acceso poco frecuente, y luego caducidad, porque el valor de los logs decae más rápido de lo que crece el volumen de logs. Los originales multimedia permanecen en clases más baratas mientras derivados y proxies calientes sirven la edición. La matriz es un artefacto financiero y de cumplimiento que la ingeniería implementa con reglas de ciclo de vida, planes de copia y programaciones de warehouse, y se revisa cuando cambian las reglas de retención del negocio en lugar de una vez en el lanzamiento de la plataforma.

Las matrices de retención fallan cuando describen conjuntos en lenguaje de negocio que la herramienta no puede ejecutar. Cada fila de la matriz debe traducirse en ajustes imponibles: reglas de ciclo de vida de S3 con prefijos nombrados, selecciones de plan de copia por etiqueta, programaciones de pausa de warehouse, y reglas de copia con Regions destino que la residencia permite. La verificación automática cierra el bucle, porque una matriz que afirma caducidad de logs a treinta días mientras las reglas de ciclo de vida cubren solo uno de tres buckets de logs produce documentación conforme sobre almacenamiento no conforme. Los informes de coste por conjunto de datos prueban entonces que la matriz ahorra lo que afirma, con clases de almacenamiento y copias de seguridad atribuidas mediante las mismas etiquetas que la matriz asigna. Los disparadores de revisión también necesitan definiciones operativas, como cambios de patrón de acceso medidos por análisis de clases de almacenamiento en lugar de encuestas anuales de opinión. La verificación de eliminación pertenece al mismo ciclo, muestreando conjuntos caducados entre copias primarias, réplica, de copia y analíticas para probar que la caducidad ocurrió en todas partes. Los entornos que ejecutan este bucle trimestral tratan la estratificación como un sistema de control vivo, mientras entornos que fijan reglas de ciclo de vida una vez en el lanzamiento acumulan excepciones caras con cada conjunto nuevo de datos que llega fuera del diseño original.

### Programación de capacidad de warehouse y bases de datos

Los costes de Amazon Redshift siguen horas de nodo bajo clústeres aprovisionados o uso administrado de almacenamiento y cómputo bajo sin servidor, así que un clúster siempre activo de desarrollo o de informes nocturnos paga horas inactivas cada noche. Pausar clústeres fuera de ventanas de uso, programar cargas en ventanas por lotes, y separar la capacidad de servicio de producción de la capacidad de desarrollo son ahorros directos de arquitectura. Las elecciones de almacenamiento entre instancias RA3 con niveles administrados de almacenamiento y formas densas de cómputo siguen volumen de datos y patrones de consulta medidos en las tablas del sistema. Los ajustes de escalado de concurrencia y gestión de cargas afectan cuánta capacidad necesita un patrón dado de consulta, lo que cambia la factura sin cambiar la retención.

Las bases de datos operativas siguen la misma honestidad de programación. Las instancias de desarrollo y pruebas que corren veinticuatro horas al día todo el mes se cobran como producción mientras sirven una fracción del valor. Los horarios de inicio parada fuera del horario laboral, formas menores para no producción, y refresco basado en snapshots desde producción en lugar de réplicas de lectura permanentes recortan duro el entorno no productivo. Las versiones sin servidor de Aurora y las tablas de acceso poco frecuente de DynamoDB extienden el patrón a cargas variables. El examen espera que las respuestas de coste nombren el medidor que la programación realmente reduce, como horas de nodo, en lugar de invocar el ciclo de vida como un conjuro genérico.

### Copias de seguridad como decisiones tasadas de estratificación

Las copias de seguridad son almacenamiento con un propósito de recuperación, así que la estratificación de copias sigue objetivos de recuperación por conjunto de datos. Los planes de AWS Backup expresan retención, transición de ciclo de vida a almacenamiento de bóveda más frío, y reglas de copia entre cuentas o entre Regions. Copiar cada copia a una segunda Region duplica el coste de almacenamiento de copias y apoya la recuperación ante pérdida de Region, lo que es correcto para conjuntos cuyo objetivo de recuperación lo exige y desperdicio para datos de desarrollo que pueden recrearse. Las copias de snapshots de volúmenes EBS, las copias automáticas de RDS, las ventanas de recuperación a un punto en el tiempo de DynamoDB y la replicación de S3 llevan cada uno cargos independientes que la matriz de estratificación debe reconocer.

Las pruebas de restauración retroalimentan la estratificación. Un conjunto restaurado trimestralmente desde una bóveda de clase Glacier tiene una ruta fría probada, mientras un conjunto cuya restauración perdería su objetivo necesita copias más templadas o replicación. Las programaciones de eliminación deben alinear copias: caducar el primario mientras una copia olvidada entre Regions permanece retiene datos regulados más allá de la política y sigue pagando por ella. El diseño profesional de costes de almacenamiento mantiene por tanto una matriz que cubre clases de almacenamiento primario, programaciones de capacidad de warehouse, retención y copias de copias, alcance de replicación y caducidad, revisada conjuntamente por responsables financieros, de cumplimiento y de plataforma.

## Cómo funciona en la práctica

Construya la matriz de estratificación por conjunto de datos e impóngala con reglas de ciclo de vida, planes de copia y programaciones de warehouse. El bloque de comandos enumera clústeres de Redshift para poder programar o pausar la capacidad inactiva.

```bash
aws redshift describe-clusters --region us-east-1
aws backup list-backup-plans --region us-east-1
```

Paso 1: inventaríe conjuntos de datos con responsable, retención requerida, frecuencia de acceso medida, objetivo de recuperación y ubicaciones actuales por nivel incluidas cada copia de seguridad y réplica.

Paso 2: fije transiciones y caducidades de ciclo de vida de S3 por fila de conjunto de datos, mueva másteres fríos a la clase probada de archivo, y programe la caducidad de logs que termine automáticamente la retención caliente.

Paso 3: programe la capacidad de Redshift de desarrollo e informes en ventanas de uso, pause clústeres fuera de ellas, y dimensione correctamente la capacidad de producción desde el historial de consultas en las tablas del sistema del warehouse.

Paso 4: alinee el ciclo de vida y las reglas de copia de bóvedas de AWS Backup con la misma matriz, elimine copias caducadas entre Regions, apague e inicie bases de datos no productivas según programaciones, y ensaye una restauración fría para probar la ruta de archivo.

### Comparación

| Clase de conjunto de datos | Patrón de nivel | Disparador de revisión |
| --- | --- | --- |
| Registros operativos calientes | Clase de acceso frecuente con retención operativa corta | El patrón de acceso se enfría mediblemente |
| Datos templados de informes | Acceso poco frecuente o capacidad programada de warehouse | Cambian la cadencia de informes o la regla de retención |
| Archivo frío de auditoría | Clase Glacier con Object Lock donde se requiere | Expira la retención legal |
| Copias por conjunto de datos | Ciclo de vida de bóveda ajustado al objetivo de recuperación | Una prueba de restauración prueba que funciona una ruta más fría |
| Datos caducados | Eliminación programada en cada ubicación de copia | Sin revisión necesaria, la eliminación es la política |

:::predict Una revisión de copias de seguridad detecta varias instantáneas antiguas sin propietario de carga de trabajo vinculado, mientras que el plan de recuperación aún exige un punto de restauración reciente para un sistema de producción. ¿Qué medida de costos es segura?
Asocie cada instantánea con su carga de trabajo y requisito de recuperación, conserve los puntos de restauración exigidos por la política aprobada y pida a los propietarios que confirmen las copias sin vínculo antes de caducarlas. Aplique controles de ciclo de vida solo después de que una prueba de restauración confirme que la cadena conservada cumple los objetivos de recuperación.
:::

:::warning Errores comunes
- Estratificar el bucket primario mientras copias olvidadas entre Regions siguen facturando.
- Ejecutar clústeres nocturnos de informes las veinticuatro horas incluidas noches inactivas.
- Retener bases de datos no productivas a tamaño y programación de producción por inercia.
- Mantener datos más allá de la retención porque la eliminación nunca se programó en ningún lugar.
- Elegir niveles de archivo sin probar la ruta de restauración y su tiempo de recuperación.
:::

:::exam-lens Enfoque del examen
- Construya una matriz de retención y acceso que cubra primarios, warehouses, copias y réplicas.
- Imponga niveles con reglas de ciclo de vida, políticas de bóvedas de copia y programaciones de capacidad.
- Valore el precio de la capacidad de warehouse y bases de datos por ventanas reales de uso.
- Cadque datos en cada ubicación cuando termine la retención.
- Pruebe restauraciones frías para que los ahorros de archivo sean reales.
:::

## Resumen

- La estratificación une el tiempo de retención con la frecuencia de acceso.
- Cada ubicación de copia pertenece a la misma matriz.
- La capacidad inactiva de warehouse y desarrollo es desperdicio de programación.
- Las copias de seguridad necesitan ciclo de vida y caducidad como los primarios.
- La eliminación programada es un control de coste y riesgo.
