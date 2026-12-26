---
id: sap-l-5.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.1
lang: es
title: 'Operación de infraestructura como código: deriva, actualizaciones, sustitución y despliegue multicuenta'
summary: La deriva es una señal de proceso, no solo un estado de recurso. El comportamiento de sustitución debe previsualizarse para recursos
  con estado. Los despliegues por porcentaje acotan el radio de explosión de infraestructura. Eliminar una pila es una decisión de gobernanza
  de datos. Las canalizaciones permanecen autoritativas cuando las rutas de consola están restringidas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts (AWS)
  checked: 2026-12-10
  expect:
  - stacksets
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
  title: What is the AWS CDK (AWS)
  checked: 2026-12-10
  expect:
  - aws cdk
  - cloud development kit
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
Un equipo de plataforma adopta plantillas, y luego descubre tres problemas vivos. Las alertas de deriva se disparan semanalmente porque correcciones de incidentes se hicieron en la consola, una actualización de pila intenta sustituir una base de datos de producción, y desplegar una corrección de red a 40 cuentas significa cuarenta despliegues manuales. Usted necesita operaciones IaC que gestionen deriva, protejan recursos con estado, y desplieguen entre cuentas como una sola operación controlada.
:::

## Lo que necesita saber

### Detección de deriva y disciplina de corrección

La detección de deriva de CloudFormation compara recursos vivos de la pila con la plantilla e informa estados con deriva, en sincronía o no comprobados por recurso. La deriva se corrige actualizando la plantilla para igualar un cambio vivo intencional, revirtiendo el cambio vivo mediante una actualización de pila, o importando recursos creados fuera de la plantilla para que la plantilla se vuelva su registro. Qué corrección es correcta depende de la intención: una apertura de cortafuegos de emergencia durante un incidente debe revisarse tras el incidente y codificarse con un ticket o revertirse con un registro de cambio. Aceptar la deriva en silencio recrea el entorno gestionado en consola con decoración de plantillas.

La deriva frecuente en un tipo de pila señala un defecto de proceso en lugar de error de personas operadoras. Las causas incluyen recursos que se modifican solos como capacidad deseada de Auto Scaling gestionada por políticas de escalado, controladores de terceros que escriben etiquetas, y equipos con permisos de consola que eluden la canalización. Las correcciones viven en políticas de IAM que restringen el acceso mutante en consola en cuentas de producción, en diseño de plantillas que modela el comportamiento automodificable, y en procedimientos de incidente que exigen un cambio de plantilla de seguimiento dentro de una ventana definida. Los entornos CDK y Terraform tienen conceptos análogos de deriva mediante operaciones de plan, y la disciplina operativa se transfiere entre herramientas.

El diseño de política de sustitución protege la ruta de datos que las operaciones de pila pueden destruir en caso contrario a la ligera. Las tablas DynamoDB, instancias RDS, buckets S3 y balanceadores reaccionan de forma distinta a la sustitución, y las consecuencias van desde cambios de endpoint que los clientes deben redescubrir hasta indisponibilidad total de datos. DeletionPolicy retain en un bucket preserva objetos mediante la eliminación de la pila para una disposición gobernada posterior, mientras las políticas de snapshot en volúmenes y bases de datos crean puntos de recuperación antes de la sustitución, y ambas elecciones deben ser deliberadas por recurso en lugar de texto repetido copiado. El orden de actualización importa también dentro de una pila, porque las referencias a security groups, políticas de IAM y configuración de aplicación deben cambiar en un orden que nunca deje una ventana donde la aplicación no pueda autenticarse ni conectar. El comportamiento de reversión completa el cuadro, ya que la reversión de CloudFormation restaura la configuración previa de recursos para muchos fallos, pero no puede deshacer datos escritos por una aplicación desplegada parcialmente. Los equipos ensayan la reversión de pilas en staging con la misma seriedad que el despliegue, cronometrando la operación y verificando el estado de datos tras un fallo forzado. Los despliegues multicuenta añaden control de radio de explosión mediante despliegue por porcentaje y criterios de parada, volviendo la canalización central el sistema de seguridad de cambios de la organización para infraestructura.

### Actualizaciones seguras y protección ante sustitución

Las actualizaciones de pila aplican cambios de plantilla a recursos vivos. Algunos cambios actualizan en sitio, otros sustituyen el recurso, y la sustitución de recursos con estado como bases de datos, balanceadores y volúmenes puede causar tiempo de inactividad o cambios de ruta de datos. Los conjuntos de cambios previsualizan la acción por recurso antes de ejecutar, lo que es práctica obligatoria para pilas de producción con estado. Las políticas de eliminación y de sustitución en actualización controlan el comportamiento ante sustitución y eliminación, como retener un bucket o hacer snapshot de un volumen antes de eliminarlo donde el diseño lo exige. La reversión ante fallo devuelve la pila a su estado previo para muchas clases de error, pero los datos escritos durante un despliegue parcial no se revierten, así que la planificación de reversión a nivel de aplicación sigue siendo necesaria.

La secuencia de actualizaciones protege migraciones de datos. Los cambios de esquema de bases de datos se despliegan mediante la canalización de aplicación con pasos compatibles hacia atrás, no como una sorpresa dentro de una actualización de pila de infraestructura. Las ventanas de mantenimiento y los procedimientos de snapshot antes de actualizar se registran por pila con estado. El examen espera que las personas candidatas elijan conjuntos de cambios, políticas de sustitución y conciencia de reversión para producción, y rechacen la aplicación directa de plantillas no revisadas a recursos con estado. Una operación IaC que puede sustituir una base de datos de producción porque cambiaron los parámetros de la plantilla es un fallo de diseño aunque la propia plantilla sea válida.

### Despliegue multicuenta y multirregión

CloudFormation StackSets despliega una plantilla a varias cuentas y Regions desde una cuenta de administración, con permisos administrados por servicio mediante roles de IAM en cuentas destino. Las opciones de despliegue controlan tolerancia a fallos, concurrencia y ordenación como desplegar a un porcentaje de la flota antes de continuar. Ese despliegue por porcentaje es el equivalente IaC de un despliegue canary para líneas base de infraestructura, y acota el radio de explosión de una plantilla defectuosa de red o IAM. Las canalizaciones CDK y los patrones de espacio de trabajo de Terraform resuelven el mismo problema de abanico en sus ecosistemas, con estado remoto y disciplina de bloqueo sustituyendo las mecánicas de StackSets.

La creación de cuentas se conecta aquí: una cuenta nueva recibe StackSets de línea base para registro, Config, red e IAM antes de que aterricen las cargas, que es la automatización de landing zone del dominio 2 expresada como operaciones IaC. Los roles entre cuentas para administración de StackSets son principales limitados en el modelo de seguridad, y los propios cambios de plantillas fluyen mediante la canalización central con revisión. La operación profesional de IaC cubre por tanto corrección de deriva, actualizaciones protegidas y despliegue en abanico como un solo sistema cuyos modos de fallo se ensayan, porque una sustitución no probada o un defecto de abanico es en sí una clase de interrupción.

## Cómo funciona en la práctica

Active detección programada de deriva, exija conjuntos de cambios para pilas con estado, y despliegue cambios de línea base por porcentaje de StackSet. El bloque de comandos comprueba el estado de deriva y crea un conjunto de cambios para revisión.

```bash
aws cloudformation detect-stack-drift --stack-name prod-network --region us-east-1
aws cloudformation create-change-set --stack-name prod-data --change-set-name review-2026-12 --template-body file://data.yaml --region us-east-1
```

Paso 1: programe detección de deriva para pilas de producción semanalmente, enrute hallazgos de deriva a responsables de pila con una fecha límite de corrección, y restrinja mutaciones en consola de producción mediante política de IAM para que la canalización sea la ruta normal.

Paso 2: exija revisión de conjunto de cambios para cada actualización de pila con estado, fije políticas de eliminación y sustitución deliberadamente por recurso, y haga snapshot de bases de datos antes de actualizaciones que puedan sustituir instancias.

Paso 3: convierta pilas de cuentas de línea base a StackSets administrados desde la cuenta central, y despliegue cambios de plantillas a un porcentaje pequeño de cuentas antes del despliegue completo de la flota.

Paso 4: tras cada corrección en consola de un incidente, archive la corrección de plantilla o la tarea de reversión en el seguimiento del incidente, y cierre la deriva solo cuando estado vivo y plantilla coincidan mediante registro de decisión.

### Comparación

| Operación | Protege contra | Mecanismo |
| --- | --- | --- |
| Detección programada de deriva | Cambios en consola olvidados | Informe de deriva por recurso a responsables |
| Revisión de conjunto de cambios | Sustitución sorpresa de recursos con estado | Previsualización de acciones de actualización antes de ejecutar |
| Despliegue por porcentaje de StackSets | Una línea base defectuosa llega a cada cuenta | Despliegue por etapas de flota con tolerancia a fallos |
| Políticas de eliminación y sustitución | Pérdida accidental de datos al actualizar o retirar | Retener, snapshot o bloquear según intención por recurso |
| Acceso de producción solo por canalización | Eludir la revisión bajo presión de tiempo | Restricción IAM con registro break glass |

:::predict Una comprobación de desviación de la pila detecta que se cambió manualmente el tamaño de una base de datos de producción desde la consola, y la actualización propuesta de la plantilla indica que reemplazará la base de datos. ¿Qué debería hacer la persona operadora antes de aplicar la actualización?
Pausar la actualización y conciliar el estado desplegado con la plantilla prevista. Inspeccione el conjunto de cambios y el comportamiento de reemplazo de la base de datos con estado, confirme las pruebas de copia de seguridad y recuperación, y obtenga la aprobación de la persona responsable para cualquier ventana de reemplazo necesaria. Corrija la desviación mediante la ruta de plantilla gobernada, con protecciones y un despliegue gradual adecuados al recurso. No considere inocua la corrección de desviaciones si puede reemplazar infraestructura que contiene datos. Registre el estado objetivo aprobado y verifíquelo después del despliegue.
:::

:::warning Errores comunes
- Aceptar la deriva semanal como ruido de fondo en lugar de corregir la intención.
- Aplicar actualizaciones de plantillas directo a bases de datos de producción sin previsualización de conjunto de cambios.
- Desplegar una plantilla de red a cuarenta cuentas con concurrencia total sin ámbito canary.
- Eliminar pilas cuya retención de datos y pilas dependientes nunca se comprobaron.
- Permitir la mutación rutinaria en consola en cuentas de producción que poseen pilas.
:::

:::exam-lens Enfoque del examen
- Detecte deriva en una programación y corríjala por decisión, no por hábito.
- Previsualice cambios de pilas con estado con conjuntos de cambios y políticas de sustitución.
- Despliegue líneas base en abanico con StackSets en porcentajes por etapas.
- Restrinja la mutación de producción a canalizaciones con excepciones break glass registradas.
- Cierre bucles de incidentes codificando o revirtiendo cambios de emergencia en consola.
:::

## Resumen

- La deriva es una señal de proceso, no solo un estado de recurso.
- El comportamiento de sustitución debe previsualizarse para recursos con estado.
- Los despliegues por porcentaje acotan el radio de explosión de infraestructura.
- Eliminar una pila es una decisión de gobernanza de datos.
- Las canalizaciones permanecen autoritativas cuando las rutas de consola están restringidas.
