---
id: sap-l-4.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.3
lang: es
title: 'Requisitos de continuidad de negocio y resiliencia: radio de explosión, aislamiento de fallos y degradación elegante'
summary: La redundancia sin aislamiento aún comparte destino. El cambio es una clase de fallo que necesita control de radio de explosión. Los
  reintentos sin presupuestos amplifican interrupciones. Las prioridades de degradación son decisiones de producto tomadas por anticipado. El
  fallo controlado convierte afirmaciones de resiliencia en mediciones.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
  title: Choosing a routing policy (Amazon Route 53)
  checked: 2026-12-10
  expect:
  - routing policy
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
Una plataforma sobrevive a fallos de un solo servidor, pero un error de despliegue se propagó una vez a cada cuenta, una interrupción de una dependencia posterior cayó en cascada a fallos de pago, y una persona inquilina ruidosa consumió capacidad compartida para todas. La dirección pide requisitos de continuidad que limiten el radio de explosión por diseño, degraden con elegancia ante fallos de dependencias, y aíslen inquilinos. Usted necesita patrones de resiliencia más allá de la simple redundancia.
:::

## Lo que necesita saber

### Aislamiento de fallos y diseño de radio de explosión

El radio de explosión es el conjunto de componentes que un fallo puede afectar. El aislamiento de fallos lo reduce deliberadamente: separación por Availability Zone para fallos de infraestructura, separación por cuentas para fallos de configuración y credenciales, separación por Regions para fallos regionales, y arquitectura basada en celdas para fallos de inquilinos donde una celda sirve un subconjunto acotado de inquilinos y un despliegue defectuoso toca solo esa celda. Los bulkheads reservan capacidad por inquilino o por clase de tráfico para que vecinas ruidosas no puedan consumir todo el pool. Los límites de tasa y cuotas por cliente acotan el daño que una sola integración o inquilino puede infligir a dependencias compartidas como un pool de conexiones a bases de datos.

El radio de explosión de despliegues merece igual atención. Una canalización que libera a cada Region y cuenta a la vez convierte un cambio malo en un incidente de todo el entorno. La entrega progresiva con cuentas y Regions canary, la reversión automática al quemarse el presupuesto de errores, y los cambios de esquema compatibles hacia atrás durante el despliegue reducen el radio de explosión del cambio. El error de despliegue del escenario se propagó a todas partes porque la velocidad de promoción superó a la observabilidad. Los requisitos de resiliencia emparejan por tanto el aislamiento de infraestructura con el aislamiento de cambios, y ambos se expresan como reglas medibles de despliegue y contención de fallos.

El pensamiento de radio de explosión se extiende a fallos de datos y seguridad que el aislamiento de infraestructura por sí solo no acota. Una credencial comprometida en una cuenta no debe llegar a datos regulados en la cuenta segregada por ámbito, razón por la cual los límites de cuenta, conjuntos de permisos y límites SCP forman un radio de explosión de seguridad junto a los límites de zona. La replicación de datos propaga la corrupción lógica fielmente, así que un despliegue malo que escribe registros erróneos los replica a copias standby antes de la detección, y la recuperación depende entonces de restauración a un punto en el tiempo en lugar de conmutación. La retención de puntos limpios de restauración antes de cada clase arriesgada de cambio, con rutas de restauración probadas, acota ese radio de explosión de datos. El aislamiento de inquilinos tiene también una dimensión de datos, porque cachés e índices de búsqueda compartidos entre inquilinos pueden filtrar un fallo de corrección de un inquilino a la experiencia de otro incluso con cómputo segregado. Las reservas de capacidad bulkhead protegen el rendimiento, mientras claves de cifrado por inquilino y políticas de acceso protegen la confidencialidad, y ambos pertenecen a la matriz de aislamiento por clase de fallo. Los requisitos de continuidad de negocio se escriben por tanto como una matriz que cruza clases de fallo como zona, Region, cuenta, despliegue, dependencia, inquilino y corrupción de datos, con un mecanismo acotador y un ejercicio de verificación nombrados para cada celda que la dirección financia. Esa matriz, revisada tras cada incidente mayor y cambio de arquitectura, es el diseño de continuidad. Algo más corto es un eslogan sobre redundancia.

### Degradación elegante y comportamiento ante fallos de dependencias

Los sistemas dependen de dependencias que fallarán lenta, parcialmente o engañosamente. La degradación elegante define por anticipado qué funciones descartan carga primero, qué cachés sirven datos obsoletos, y qué colas absorben trabajo mientras una dependencia se recupera. Los tiempos de espera en cada llamada a dependencia evitan que pools de hilos se agoten ante un servicio colgado. Los reintentos usan retroceso con jitter y presupuestos para que una dependencia fallida no sea martilleada hasta el colapso total por clientes bienintencionados. Los cortacircuitos se abren tras fallos repetidos, fallan rápido durante un periodo de enfriamiento, y se entreabren para sondear la recuperación, protegiendo a quien llama y a quien es llamado.

Las cachés y colas son herramientas de degradación con aceptación explícita de obsolescencia. Servir datos obsoletos de catálogo durante un evento de base de datos preserva ingresos mientras alarmas de frescura notifican a personas operadoras. Encolar pedidos durante una interrupción de un proveedor de pagos preserva la admisión mientras se comunican los retrasos de procesamiento. El deslastre de carga protege el tráfico de mayor prioridad rechazando solicitudes de menor prioridad con señales claras en lugar de colapsar todas las solicitudes por igual. Cada ruta de degradación necesita una decisión de producto registrada por anticipado, porque inventar prioridades durante un incidente produce impacto arbitrario en clientes.

### Verificación de resiliencia mediante fallo controlado

Las afirmaciones de resiliencia se verifican rompiendo cosas deliberadamente en formas acotadas. Los game days inyectan evacuación de zona, latencia de dependencia, limitación y fallos de despliegue en staging y luego en producción con controles de radio de explosión y criterios de aborto. Los experimentos de caos frente a hipótesis de estado estable miden si la tasa de éxito de pago, la latencia y los presupuestos de errores se mantienen bajo el fallo inyectado. Las revisiones de arquitectura mapean cada dependencia con su comportamiento ante fallos, tiempo de espera, presupuesto de reintentos y ruta de degradación. Los resultados del caos alimentan partidas de backlog con la misma prioridad que el trabajo de funciones, porque una ruta de degradación no probada es una adivinanza.

La continuidad también cubre personas y proceso. Los runbooks para fallo de dependencia, brechas de aislamiento de inquilinos y despliegues malos se ensayan, el acceso de guardia abarca cuentas mediante conjuntos de permisos de Identity Center, y existen plantillas de comunicación de estado antes de necesitarse. Los requisitos de continuidad de negocio se expresan finalmente como objetivos medibles de nivel de servicio para disponibilidad, latencia y durabilidad, con presupuestos de errores gobernando la velocidad de liberación. El diseño profesional de resiliencia supera por tanto las listas de redundancia: acota el radio de explosión en infraestructura y cambio, guioniza la degradación por dependencia, y verifica el comportamiento mediante fallo controlado.

## Cómo funciona en la práctica

Acote el radio de explosión de despliegues, añada tiempos de espera y corte de circuito, y ensaye el fallo de dependencias. El bloque de comandos fija una forma de alarma para quema de presupuesto de errores que somete promociones a puertas.

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-error-budget-burn --namespace AWS/ApplicationELB --metric-name HTTPCode_Target_5XX_Count --statistic Sum --period 300 --threshold 50 --comparison-operator GreaterThanThreshold --evaluation-periods 1 --alarm-actions arn:aws:sns:us-east-1:111122223333:platform-alerts
```

Paso 1: mapee el radio de explosión por clase de fallo: zona, Region, cuenta, despliegue, inquilino y dependencia. Asigne mecanismos de aislamiento y responsables por clase en el registro de arquitectura.

Paso 2: convierta la canalización a entrega progresiva entre cuentas y Regions canary con reversión automática ante señales de presupuesto de errores, y haga los cambios de esquema compatibles hacia atrás durante la ventana de despliegue.

Paso 3: fije tiempos de espera, presupuestos de reintento con jitter, y cortacircuitos en cada llamante a dependencias, e implemente la matriz acordada de degradación: servicio de caché obsoleta, admisión en cola durante interrupción de pagos, y deslastre de carga por prioridad.

Paso 4: ejecute un game day que mate una dependencia posterior y una sobrecarga de inquilino juntas, verifique la hipótesis de estado estable, y convierta huecos en partidas de backlog antes del siguiente despliegue de producción.

### Comparación

| Palanca de resiliencia | Acota qué fallo | Decisión de producto necesaria |
| --- | --- | --- |
| Aislamiento por cuenta y celda | Fallos de configuración, credenciales e inquilinos | Agrupación de inquilinos y tamaño de celda |
| Entrega progresiva | Radio de explosión de despliegues malos | Ámbito canary y disparadores de reversión |
| Tiempos de espera y cortacircuitos | Cascada de dependencia colgada o fallida | Periodo de enfriamiento y comportamiento de sondeo |
| Admisión en cola durante interrupción | Fallo de procesamiento posterior | Retraso aceptable comunicado a clientes |
| Servicio de caché obsoleta | Degradación del nivel de datos | Máxima obsolescencia que el negocio acepta |

:::predict Un error de implementación llegó a todas las cuentas a la vez, y los reintentos de un cliente consumieron el grupo compartido de conexiones a la base de datos durante una interrupción de un servicio dependiente. ¿Qué límites de resiliencia debería cambiar primero el equipo de plataforma?
Limite el radio de impacto tanto en los cambios como en las solicitudes. Despliegue mediante una cuenta piloto o una celda, observe los errores visibles para las personas usuarias y las señales de saturación, y detenga o revierta antes de ampliar la promoción si el cambio degrada el servicio. Añada límites de solicitudes por cliente y presupuestos de conexiones para que un cliente no consuma la capacidad compartida. Defina qué funciones de compra se degradan de forma controlada cuando la dependencia posterior no está disponible. La redundancia por sí sola no habría contenido ni la implementación en todo el entorno ni la carga del cliente ruidoso.
:::

:::warning Errores comunes
- Liberar un cambio a cada cuenta y Region simultáneamente sin puerta de presupuesto de errores.
- Reintentar una dependencia fallida agresivamente hasta que ambos sistemas colapsen juntos.
- Compartir un pool de capacidad entre inquilinos sin límites por inquilino.
- Inventar prioridades de degradación durante un incidente en lugar de decidirlas por anticipado.
- Afirmar resiliencia desde diagramas de redundancia sin ejercicios de fallo controlado.
:::

:::exam-lens Enfoque del examen
- Reduzca el radio de explosión por ámbito de zona, cuenta, celda, inquilino y despliegue.
- Entregue cambios progresivamente con reversión automática ante señales de error.
- Acote cada llamada a dependencia con tiempos de espera, presupuestos de reintento y cortacircuitos.
- Predefina degradación elegante por dependencia y clase de tráfico.
- Verifique la resiliencia con game days frente a hipótesis de estado estable.
:::

## Resumen

- La redundancia sin aislamiento aún comparte destino.
- El cambio es una clase de fallo que necesita control de radio de explosión.
- Los reintentos sin presupuestos amplifican interrupciones.
- Las prioridades de degradación son decisiones de producto tomadas por anticipado.
- El fallo controlado convierte afirmaciones de resiliencia en mediciones.
