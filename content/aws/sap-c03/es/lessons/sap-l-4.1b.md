---
id: sap-l-4.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.1
lang: es
title: 'Ejecución de migración: herramientas de replicación, migración de datos y planificación de corte'
summary: Los cortes de prueba son la migración; el corte de producción es la repetición. DMS mantiene destinos actuales mediante replicación de
  cambios tras la carga completa. La programación de DataSync protege enlaces limitados. La fuente de verdad se mueve exactamente una vez en el
  corte. La reversión permanece disponible hasta registrar la aceptación.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
  title: AWS Transform MGN getting started (AWS)
  checked: 2026-12-10
  expect:
  - migration
- url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
  title: What is AWS Database Migration Service (AWS)
  checked: 2026-12-10
  expect:
  - database migration service
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
- url: https://docs.aws.amazon.com/snowball/latest/developer-guide/what-is-AWS-Snowball.html
  title: What is Snowball Edge (AWS Snowball Edge Developer Guide)
  checked: 2026-12-10
  expect:
  - snowball edge
- url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
  title: AWS Snowball Edge availability change
  checked: 2026-12-23
  expect:
  - no longer available to new customers
  - Data Transfer Terminal
- url: https://aws.amazon.com/data-transfer-terminal/
  title: AWS Data Transfer Terminal (AWS)
  checked: 2026-12-10
  expect:
  - data transfer terminal
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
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
Un fabricante migra 40 servidores y una base de datos de 6 TB a AWS en tres olas. El enlace de red se satura durante la primera prueba de replicación, el plan de corte de la base de datos supone un fin de semana sin ensayos, y los recursos compartidos de archivos llegan sin comprobaciones de integridad. Usted necesita un diseño de ejecución para replicación de servidores, migración de bases de datos y movimiento de datos de archivos, con corte y reversión ensayados por ola.
:::

## Lo que necesita saber

### Replicación de servidores con servicios de migración de aplicaciones

La replicación de migración de aplicaciones de AWS replica continuamente servidores origen a AWS para que un corte lance instancias migradas con tiempo de inactividad mínimo tras las pruebas. Los agentes de replicación en servidores origen transmiten cambios a nivel de bloque, las instancias de prueba validan aplicaciones en la red de AWS, y el corte promueve una instancia probada mientras los sistemas origen se vuelven la ruta de reversión hasta aprobar la retirada. Los ensayos son el núcleo del método: cada ola ejecuta un corte de prueba con responsables de aplicación verificando función, rendimiento e integraciones antes de la ventana de producción. La limitación de ancho de banda protege enlaces de producción durante la replicación, y programar la replicación inicial en ventanas tranquilas evita la saturación vista en el escenario.

Las herramientas de migración de servidores encajan en patrones rehost donde la carga se mueve en gran medida sin cambios. La subred destino, el tipo de instancia, los roles de IAM y las etiquetas se estandarizan en plantillas de lanzamiento para que las olas se repitan mecánicamente. La automatización tras el lanzamiento aplica parcheo, agentes de supervisión y estándares de configuración que espera la landing zone. Las restricciones de licencias para sistemas operativos comerciales y bases de datos deben resolverse por carga antes de empezar la replicación, porque una replicación técnicamente exitosa de una carga sin licencia es un fallo de programa descubierto en auditoría.

Las métricas de ensayo de corte revelan riesgos que los diagramas de arquitectura ocultan. El retardo de replicación en el ensayo de corte predice la exposición a pérdida de datos en producción, el rendimiento de la instancia de prueba predice si las formas destino bastan, y la duración de la prueba de humo predice si la ventana de mantenimiento es realista. Los equipos que registran estos números por ola pueden ajustar limitación, formas de instancia y duraciones de ventana desde evidencia, mientras equipos que registran solo éxito o fallo repiten las mismas sorpresas a escala de producción. El control de cambios de esquema merece el mismo rigor, porque los equipos de aplicación bajo presión de plazo piden cambios de esquema a mitad de migración que rompen tareas de replicación en formas detectadas solo en la validación. Una congelación de cambios comunicada como puerta de ola, con excepciones de emergencia enrutadas mediante responsables de base de datos, protege la inversión en replicación. La verificación de licencias pertenece también al ensayo, confirmando posiciones de licencias destino antes del corte en lugar de descubrir restricciones comerciales cuando llega el tráfico de producción. El ensayo de reversión completa el conjunto, cronometrando la ruta de retorno con la misma honestidad que la ruta hacia adelante. Las olas que pasan estas puertas llevan riesgo medido a producción, que es la diferencia entre una fábrica de migración y una secuencia de fines de semana esperanzados.

### Migración de bases de datos con replicación continua

AWS Database Migration Service migra bases de datos entre motores y desde instalaciones locales a AWS usando replicación continua desde un endpoint origen mediante una instancia de replicación hasta un destino. La carga completa más captura de cambios en datos mantiene el destino actual mientras el origen sigue sirviendo producción. La conversión de esquemas para movimientos heterogéneos, las reglas de validación para conteos de filas y sumas de comprobación, y el tratamiento de objetos grandes y tipos no admitidos se diseñan y prueban antes del corte. DMS Serverless elimina en muchos casos el dimensionamiento de la instancia de replicación de la persona operadora, mientras la selección de destino entre destinos compatibles con RDS, Aurora y DynamoDB sigue la decisión de patrón de la evaluación.

La secuencia de corte protege los datos. Las escrituras de aplicación se aquietan o drenan según el plan, el retardo de replicación se lleva a cero y se verifica, las cadenas de conexión y el DNS cambian al destino, corren pruebas de humo, y el origen permanece disponible para reversión hasta que pasa la aceptación de negocio. Un corte ensayado mide retardo máximo, tiempo de inactividad de aplicación y tiempo de reversión, que se vuelven los números puerta de la ola. La deriva de esquemas durante la ventana de migración se controla con una congelación de cambios en el esquema origen, porque un cambio de columna a mitad de migración puede romper tareas de replicación en formas que afloran en el corte.

### Movimiento de datos de archivos y objetos a escala

AWS DataSync mueve datos de archivos y objetos entre almacenamiento local y servicios de AWS con programación, límites de ancho de banda, cifrado en tránsito y verificación de integridad. Encaja en sincronizaciones continuas y movimiento masivo programado por enlaces existentes. Para movimientos únicos muy grandes donde el tiempo o el coste de transferencia por red es impráctico, los dispositivos históricos de transferencia física de la familia AWS Snow movieron datos fuera de línea, y la orientación actual de AWS dirige a clientes nuevos a DataSync para transferencias en línea y a Data Transfer Terminal para transferencia física segura, así que la disponibilidad y la opción física correcta deben confirmarse en tiempo de diseño en lugar de suponerse desde material antiguo de estudio. El inventario de S3 y las operaciones por lotes validan conteos de llegada y sumas de comprobación para migraciones de objetos.

El diseño de movimiento de datos indica la fuente de verdad por fase. Antes del corte el origen es autoritativo y el destino es una copia verificada por conteos y muestras. Durante el corte las escrituras pasan una vez al destino con el origen congelado. Tras la aceptación el destino es autoritativo y la retirada del origen sigue a la aprobación de retención. El presupuesto de ancho de banda forma parte del plan: las cargas iniciales, las tasas continuas de cambio y los deltas de corte se miden por separado, porque un enlace que gestiona deltas diarios puede fallar aún la ventana de carga inicial. La verificación de integridad cierra el bucle, ya que una transferencia que solo informó éxito sin validar filas, objetos o sumas de comprobación no ha probado la migración.

## Cómo funciona en la práctica

Ensaye cada ola: replique, pruebe el corte en una programación con responsables presentes, mida retardo y reversión, luego corte producción. El bloque de comandos describe tareas de replicación DMS para poder someter retardo y estado a puertas antes del corte.

```bash
aws dms describe-replication-tasks --filters Name=replication-task-status,Values=running --region us-east-1
aws datasync list-task-executions --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

Paso 1: mida el tamaño de carga inicial, la tasa diaria de cambio y el ancho de banda disponible por ola. Programe la replicación inicial en ventanas tranquilas, limite para proteger el tráfico de producción, y confirme que el enlace puede sostener deltas continuos con margen.

Paso 2: configure la replicación de servidores y tareas DMS con validación activada. Ejecute cortes de prueba en subredes destino aisladas, verifique aplicaciones con responsables, y registre retardo de replicación, duración de prueba y defectos por ola.

Paso 3: congele cambios en el esquema origen dentro de la ventana de corte, drene escrituras según el runbook, lleve el retardo de replicación a cero, cambie DNS y configuración de conexión, y ejecute pruebas de humo contra comprobaciones acordadas.

Paso 4: mantenga la reversión hasta que pase la aceptación de negocio y la ventana de reversión expire mediante registro de decisión. Retire orígenes solo después de satisfacer obligaciones de retención y licencias, y archive la evidencia de la ola frente a la puerta de preparación.

### Comparación

| Necesidad de movimiento | Patrón de herramienta | Puerta antes del corte |
| --- | --- | --- |
| Levantar y desplazar servidores | Replicación continua de servidores a instancias de prueba | Corte de prueba verificado por responsable de aplicación |
| Mover motores de bases de datos | Carga completa DMS más replicación continua | Cero retardo y reglas de validación superadas |
| Recursos de archivos y objetos masivos | Sincronización programada DataSync con verificación | Conteos de objetos y sumas de comprobación coinciden |
| Transferencia fuera de línea muy grande | Opción actual confirmada de transferencia física | Disponibilidad del dispositivo comprobada en tiempo de diseño |
| Reversión de ola | Origen retenido hasta que pase la aceptación | Reversión ensayada con pasos cronometrados |

:::predict Un ensayo de base de datos registra una latencia de replicación distinta de cero, mientras que el responsable de la aplicación no ha completado las pruebas de humo en el destino y el origen sigue disponible. ¿Debe el equipo cambiar el tráfico de producción?
No. Mantenga el origen como autoridad, resuelva o tenga en cuenta la latencia de replicación y complete las pruebas de humo del responsable en un ensayo. Cambie el tráfico solo cuando se cumplan las puertas acordadas de latencia, validación y reversión; conserve el origen hasta obtener la aceptación.
:::

:::warning Errores comunes
- Cortar producción en un plan de fin de semana nunca ensayado con responsables presentes.
- Saturar el enlace de producción con replicación inicial sin limitación en horario laboral.
- Cambiar el esquema de la base de datos origen a mitad de migración y romper tareas de replicación.
- Declarar éxito de transferencia desde el estado del trabajo sin validación por conteos ni sumas de comprobación.
- Suponer la disponibilidad de dispositivos físicos de transferencia desde material antiguo para un diseño nuevo.
:::

:::exam-lens Enfoque del examen
- Replique continuamente y ensaye cortes de prueba por ola.
- Use carga completa DMS más captura de cambios con validación para bases de datos.
- Presupueste ancho de banda para cargas iniciales por separado de deltas continuos.
- Verifique integridad por conteos, sumas de comprobación y pruebas de humo de responsables.
- Someta el corte a puertas de retardo, ensayo y evidencia de reversión.
:::

## Resumen

- Los cortes de prueba son la migración; el corte de producción es la repetición.
- DMS mantiene destinos actuales mediante replicación de cambios tras la carga completa.
- La programación de DataSync protege enlaces limitados.
- La fuente de verdad se mueve exactamente una vez en el corte.
- La reversión permanece disponible hasta registrar la aceptación.
