---
id: saa-l-2.2b
exam: saa-c03
lang: es
title: "Estrategias de recuperación ante desastres: RPO, RTO y los cuatro patrones de DR"
summary: "Seleccione una estrategia de recuperación ante desastres a partir de los objetivos de tiempo y de punto de recuperación, y diseñe copia de seguridad y restauración, piloto de luz, warm standby y activo-activo."
---

## Escenario

Un grupo hospitalario ejecuta su sistema de citas de pacientes en la Región de Fráncfort. Tras un ejercicio de mesa, la junta directiva hace tres preguntas: cuántos datos podemos permitirnos perder, cuánto tiempo puede estar caído el sistema de citas y cuánto cuesta cada nivel de protección. El director de TI fija un objetivo: no perder más de cinco minutos de datos y volver a funcionar en menos de una hora. El plan actual es una copia de seguridad nocturna copiada a la misma Región.

## Lo que necesita saber
### RPO y RTO

El **objetivo de punto de recuperación (RPO)** es la pérdida máxima de datos aceptable, medida en tiempo. Determina con qué frecuencia deben copiarse o replicarse los datos. Un RPO de cinco minutos significa que la copia más reciente puede tener como máximo cinco minutos de antigüedad. El **objetivo de tiempo de recuperación (RTO)** es el tiempo máximo aceptable entre la caída y el restablecimiento del servicio. Determina cuánta parte de la recuperación debe automatizarse y cuánta capacidad debe estar ya en ejecución. El RPO y el RTO son decisiones de negocio. Cuanto menores son los valores, más cuestan. Una carga de trabajo puede tener objetivos distintos para cada componente.

Los desastres incluyen sucesos naturales, grandes fallos de energía o de red, errores humanos (un despliegue erróneo o datos borrados), actividad maliciosa como el ransomware y las degradaciones de servicio regionales. Los diseños multi-AZ protegen frente a fallos de una AZ. La recuperación ante desastres en otra Región protege frente a sucesos regionales. Las copias de seguridad inmutables protegen frente al borrado y al ransomware.

### Las cuatro estrategias de DR

El documento técnico de AWS sobre recuperación ante desastres describe cuatro patrones, ordenados por coste creciente y tiempo de recuperación decreciente.

| Estrategia | Qué se ejecuta en la Región de DR | RPO y RTO habituales | Coste |
|---|---|---|---|
| Copia de seguridad y restauración | Nada salvo las copias de seguridad (y la infraestructura como código) | RPO de horas, RTO de 24 horas o más | El más bajo |
| Piloto de luz (pilot light) | Datos replicados y servicios básicos como las bases de datos en ejecución. Los servidores de aplicación apagados o sin desplegar | RPO de minutos, RTO de decenas de minutos a horas | Bajo |
| Warm standby | Una copia reducida pero totalmente funcional en ejecución todo el tiempo | RPO de segundos a minutos, RTO de minutos | Medio |
| Multisitio activo-activo | Capacidad completa en ambas Regiones, las dos sirviendo tráfico | RPO casi cero, RTO casi cero | El más alto |

En el momento de la conmutación, el piloto de luz necesita arrancar (o escalar) los servidores de aplicación. El warm standby solo necesita escalar. El activo-activo solo necesita desplazar el tráfico lejos de la Región fallida.

### Bloques de construcción para DR

- **Replicación de datos**: S3 Cross-Region Replication, réplicas de lectura de RDS entre Regiones, Aurora Global Database (retraso de replicación habitual inferior a un segundo y conmutación regional gestionada), tablas globales de DynamoDB (replicación multiactiva), copias de instantáneas de EBS, replicación de EFS, replicación de FSx.
- **Copias de seguridad**: AWS Backup con copia entre Regiones y entre cuentas y un vault bloqueado.
- **Replicación de servidores**: **AWS Elastic Disaster Recovery (DRS)** replica de forma continua servidores (físicos, virtuales o EC2) en un área de preparación de bajo coste, y lanza instancias de recuperación cuando se necesitan, con un RPO de segundos y un RTO de minutos. Admite de local a AWS y de Región a Región.
- **Infraestructura como código**: CloudFormation o Terraform para recrear el entorno con rapidez. StackSets despliega en muchas cuentas y Regiones.
- **Gestión del tráfico**: conmutación por error de Route 53, enrutamiento ponderado o por latencia con comprobaciones de estado. Global Accelerator puede desplazar el tráfico entre Regiones sin esperar a los TTL de DNS. Route 53 Application Recovery Controller coordina la conmutación.
- **Configuración y secretos**: replicar AMI, parámetros, secretos (réplicas multirregión de Secrets Manager) y claves de KMS (claves multirregión).

### Elegir una estrategia

Parta del RPO y el RTO y después revise el coste. Si el RTO es de horas y el RPO de un día, la copia de seguridad y restauración puede bastar. Si el RPO es de minutos y el RTO inferior a una hora, encaja el piloto de luz o el warm standby con replicación de base de datos. Si el negocio no tolera ni unos minutos, use activo-activo, aceptando la complejidad de la consistencia de datos (por ejemplo, tablas globales de DynamoDB o Aurora Global Database con reenvío de escrituras). Considere también las **cuotas de servicio** en la Región de DR: debe tener cuota y capacidad, por eso algunos equipos usan reservas de capacidad bajo demanda en la Región de DR.

### Pruebas

Un plan que no se prueba es una esperanza. Ejecute ejercicios de conmutación con regularidad, pruebe las restauraciones desde copias de seguridad, mida el RTO y el RPO reales, y guarde los procedimientos en un lugar que siga disponible cuando la Región principal esté caída. Automatice la vuelta a la Región principal (*failback*).

## Cómo funciona en la práctica

Para el grupo hospitalario (RPO de 5 minutos, RTO de 1 hora) elija **piloto de luz o warm standby**. Un diseño razonable:

1. En la Región principal (Fráncfort) mantenga la arquitectura de tres AZ.
2. En una segunda Región (Irlanda) crea un clúster secundario de Aurora Global Database, una réplica del bucket de S3 con CRR, una copia de las AMI y la pila definida con CloudFormation.
3. Mantenga un warm standby mínimo: una instancia de aplicación pequeña y el ALB en Irlanda, con el grupo de Auto Scaling en un mínimo de 1 y una plantilla de lanzamiento preparada.
4. Cree un registro de conmutación por error en Route 53 con una comprobación de estado sobre el ALB principal, y un procedimiento para promocionar la base de datos.
5. En caso de fallo: promociona el clúster secundario de Aurora, escala el ASG al tamaño de producción (sube el mínimo) y deja que Route 53 envíe el tráfico a Irlanda.

```bash
# promote the Aurora secondary Region during a disaster
aws rds failover-global-cluster --global-cluster-identifier scheduling-global \
  --target-db-cluster-identifier arn:aws:rds:eu-west-1:111122223333:cluster:scheduling-ie \
  --allow-data-loss

# scale up the standby application tier
aws autoscaling update-auto-scaling-group --auto-scaling-group-name sched-ie \
  --min-size 6 --desired-capacity 6
```

Copie también las copias de seguridad a un vault bloqueado en una cuenta separada, porque la replicación copia los errores y el ransomware con la misma fidelidad con la que copia los datos buenos. Ejecute un simulacro cada trimestre y registre el RTO medido.

## Errores comunes

- **Tratar la replicación como copia de seguridad.** Un registro borrado o cifrado también se replica. Conserve copias puntuales.
- **Olvidar las cuotas en la Región de DR.** No puede lanzar 200 instancias si la cuota es de 20.
- **Depender de pasos manuales en la consola durante un desastre.** Automatice y pruebe los procedimientos.
- **Elegir activo-activo sin una estrategia de datos.** Las escrituras en conflicto necesitan reglas claras.
- **Fijar el RPO y el RTO a ojo.** Obténgalos del negocio, con sus compensaciones de coste.
- **Olvidar las dependencias.** El DNS, la identidad, los secretos y los certificados también deben existir en la Región de DR.

## Enfoque del examen

- Calcule qué estrategia de DR encaja con un RPO, un RTO y un presupuesto dados.
- Reconoce los servicios de cada patrón: AWS Backup, Elastic Disaster Recovery, Aurora Global Database, tablas globales de DynamoDB, CRR de S3, Route 53.
- Distingue copia de seguridad, replicación y alta disponibilidad.
- Planifique cuotas, capacidad y pruebas en la Región de recuperación.
- Sabe que el piloto de luz mantiene los datos y los servicios básicos en ejecución, y que el warm standby mantiene una copia completa reducida.

## Resumen

- El RPO mide la pérdida de datos tolerable. El RTO mide el tiempo de caída tolerable.
- Los cuatro patrones son copia de seguridad y restauración, piloto de luz, warm standby y activo-activo.
- Un RPO y un RTO menores necesitan replicación más continua y capacidad en ejecución, y cuestan más.
- Elastic Disaster Recovery replica servidores de forma continua para una recuperación rápida.
- Las copias de seguridad en una cuenta y una Región separadas protegen frente al borrado y al ransomware.
- Pruebe la conmutación y la vuelta atrás con regularidad.
