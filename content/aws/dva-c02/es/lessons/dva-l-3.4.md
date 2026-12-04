---
id: dva-l-3.4
exam: dva-c02
lang: es
title: "CI/CD con AWS CodePipeline, CodeBuild y CodeDeploy"
summary: "Construya un pipeline de publicación: etapas y acciones de CodePipeline, disparadores desde el origen, proyectos de CodeBuild, aprobaciones manuales, acciones de despliegue de CloudFormation y CodeDeploy, artefactos y despliegue entre cuentas."
---

## Escenario

Un equipo de seis personas fusiona unas diez solicitudes de cambio al día en el repositorio del servicio de pedidos. Las publicaciones se hacen una vez por semana, los jueves por la tarde, porque una sola persona ejecuta un script desde su portátil y nadie más conoce los pasos. El director de tecnología quiere que cada fusión en `main` llegue automáticamente a un entorno de pruebas y que las publicaciones en producción requieran un solo clic del responsable de producto, con un registro de quién aprobó qué. Esta lección explica cómo encajan AWS CodePipeline, CodeBuild y CodeDeploy para conseguirlo.

## Lo que necesita saber
### Conceptos de CodePipeline

AWS CodePipeline modela una publicación como un **pipeline** formado por **etapas** (Origen, Compilación, Pruebas, Despliegue-Dev, Aprobación, Despliegue-Prod). Cada etapa tiene una o más **acciones** que se ejecutan en secuencia o en paralelo. Las categorías de acción son **origen**, **compilación**, **pruebas**, **despliegue**, **aprobación** e **invocación** (por ejemplo, una función Lambda o una máquina de estados de Step Functions). Las acciones se pasan **artefactos** entre sí a través de un bucket de S3 para artefactos, cifrado con una clave de KMS. Una **ejecución del pipeline** es una sola pasada, disparada por un cambio en el origen, por una programación, por un inicio manual o por una regla de EventBridge. Cada etapa solo puede tener una ejecución a la vez, así que los cambios nuevos esperan o sustituyen a los anteriores según el modo de ejecución (sustituida, en cola o en paralelo).

### Acciones de origen y disparadores

Los proveedores de origen incluyen repositorios Git en GitHub, GitLab y Bitbucket a través de **AWS CodeConnections** (antes AWS CodeStar Connections), objetos de Amazon S3 e imágenes de Amazon ECR. Los disparadores del pipeline pueden filtrar por ramas, etiquetas y rutas de archivos, así que un cambio en `docs/` no inicia una publicación.

### Proyectos de CodeBuild

Un proyecto de CodeBuild define el entorno de compilación (una imagen administrada o una imagen personalizada de ECR, el tamaño de cómputo, el acceso a VPC cuando la compilación necesita llegar a recursos privados), el rol de servicio, las variables de entorno y la ubicación del `buildspec.yml`. Las compilaciones se facturan por minuto. Use la **caché local** o la caché en S3 para acelerar la descarga de dependencias.

### Acciones de despliegue

- **CloudFormation**: cree o actualice una pila, o cree un **conjunto de cambios** (change set) y ejecútelo en una acción posterior. Los conjuntos de cambios muestran qué se añadirá, modificará o reemplazará antes de que ocurra, lo que encaja con un despliegue de producción revisado. Los parámetros de la plantilla pueden venir de un archivo de configuración por entorno.
- **CodeDeploy**: despliega en instancias EC2 y locales, alias de Lambda y servicios de ECS con configuraciones de despliegue (todo a la vez, canary, lineal, blue/green).
- La acción de despliegue estándar de **ECS**, **Elastic Beanstalk**, **S3** (sitios estáticos) y otras.

En las aplicaciones sin servidor, el patrón habitual es: CodeBuild ejecuta `sam build` y `sam package`, y después las acciones de despliegue de CloudFormation crean y ejecutan un conjunto de cambios; el `DeploymentPreference` de SAM hace que CloudFormation delegue el desplazamiento del tráfico de Lambda en CodeDeploy.

### Tipos de despliegue de CodeDeploy

| Plataforma | Tipos | Notas |
|---|---|---|
| EC2 / local | En el mismo sitio (in-place) o blue/green | Agente de CodeDeploy en las instancias, `appspec.yml` con hooks como `BeforeInstall`, `AfterInstall`, `ApplicationStart`, `ValidateService` |
| AWS Lambda | Desplazamiento de tráfico en un alias: canary, lineal, todo a la vez | Hooks `BeforeAllowTraffic`, `AfterAllowTraffic` |
| Amazon ECS | Blue/green con dos grupos de destino detrás de un balanceador de carga | Listener de prueba opcional, hooks como `AfterAllowTestTraffic` |

### Aprobaciones manuales

Una **acción de aprobación** detiene el pipeline hasta que una persona autorizada lo aprueba o lo rechaza desde la consola o la CLI. Puede enviar una notificación de SNS con una URL de revisión (por ejemplo, el conjunto de cambios o un informe de pruebas) y comentarios. El permiso de IAM `codepipeline:PutApprovalResult` controla quién puede aprobar. Las aprobaciones caducan a los siete días si nadie actúa. Cada aprobación o rechazo queda registrado con el usuario y el comentario, lo que responde a la pregunta de auditoría.

### Pipelines entre cuentas y entre Regiones

Muchas empresas mantienen las herramientas, el desarrollo y la producción en cuentas de AWS separadas. Un pipeline en la cuenta de herramientas despliega en otras cuentas asumiendo un **rol entre cuentas** en cada cuenta de destino. La clave de KMS del bucket de artefactos debe ser una **clave administrada por el cliente** cuya política de clave permita a esos roles descifrar, porque la clave de S3 administrada por AWS no puede compartirse entre cuentas. Las acciones también pueden ejecutarse en otras Regiones, con un almacén de artefactos por Región.

## Cómo funciona en la práctica

El pipeline del equipo:

```
Origen (GitHub main mediante CodeConnections)
  -> Compilación (CodeBuild: pruebas unitarias, sam build, sam package)
  -> Despliegue-Dev (CloudFormation: crear y ejecutar conjunto de cambios, pila orders-dev)
  -> Pruebas (CodeBuild: pruebas de integración contra orders-dev)
  -> Aprobación (aprobación manual, SNS al responsable de producto, enlace al conjunto de cambios)
  -> Despliegue-Prod (CloudFormation: crear conjunto de cambios y ejecutarlo; CodeDeploy desplaza el tráfico de Lambda)
```

Parte del buildspec de compilación que entrega los artefactos a las acciones de despliegue:

```yaml
version: 0.2
phases:
  build:
    commands:
      - sam build
      - sam package --s3-bucket "$ARTIFACT_BUCKET" --output-template-file packaged.yaml
artifacts:
  files:
    - packaged.yaml
    - config/dev.json
    - config/prod.json
```

`config/prod.json` contiene los parámetros de la pila para producción, en el formato de configuración de plantilla de la acción de CloudFormation:

```json
{ "Parameters": { "Stage": "prod" }, "Tags": { "app": "orders" } }
```

Las dos acciones de CloudFormation de la etapa de producción usan los modos `CHANGE_SET_REPLACE` y después `CHANGE_SET_EXECUTE`. Entre ambas, la acción de aprobación permite al responsable de producto leer el conjunto de cambios. Al ejecutarse, el `DeploymentPreference` de la plantilla inicia un canary de CodeDeploy sobre el alias `live`.

Para consultar una ejecución desde la CLI:

```bash
aws codepipeline get-pipeline-state --name orders-pipeline \
  --query "stageStates[].{stage:stageName,status:latestExecution.status}"
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result summary="Publicación 2026-11-24 aprobada",status=Approved \
  --token <token-de-get-pipeline-state>
```

## Errores comunes

- **Recompilar en cada etapa.** Compila una vez y pasa el artefacto. Una recompilación en producción puede no coincidir con lo que se probó.
- **Despliegues entre cuentas que fallan con acceso denegado a los artefactos.** La clave de los artefactos debe ser administrada por el cliente y su política de clave debe permitir los roles de la cuenta de destino; la política del bucket también.
- **Sin registro de aprobación.** Usa una acción de aprobación manual con pocos aprobadores en lugar de un mensaje de chat.
- **Ejecutar CloudFormation directamente en producción sin conjunto de cambios.** Un recurso reemplazado (por ejemplo, una tabla de DynamoDB renombrada) puede borrar datos. Revise los conjuntos de cambios en producción.
- **CodeBuild no puede llegar a una base de datos privada.** Configura el proyecto para ejecutarse en la VPC con subredes y grupos de seguridad.
- **Claves de acceso de larga duración para el pipeline.** Usa roles de servicio y conexiones, nunca claves de usuarios de IAM en variables de compilación.

## Enfoque del examen

- Diseñe un pipeline con etapas de origen, compilación, pruebas, aprobación y despliegue usando CodePipeline, CodeBuild y CodeDeploy.
- Elija los conjuntos de cambios de CloudFormation para los cambios de producción revisados.
- Conoce los tipos de despliegue de CodeDeploy por plataforma y sus hooks de AppSpec.
- Use acciones de aprobación manual con notificaciones de SNS y control con IAM.
- Sabe qué necesita un despliegue entre cuentas: roles asumidos y una clave de KMS administrada por el cliente para los artefactos.

## Resumen

- CodePipeline orquesta etapas y acciones, y pasa los artefactos por un bucket de S3 cifrado.
- CodeBuild ejecuta compilaciones y pruebas desde un buildspec; CodeDeploy despliega en EC2, Lambda y ECS.
- Las acciones de CloudFormation crean y ejecutan conjuntos de cambios; SAM delega el desplazamiento del tráfico de Lambda en CodeDeploy.
- Las aprobaciones manuales ofrecen una puerta de producción registrada y controlada por permisos.
- Los pipelines entre cuentas asumen roles en las cuentas de destino y usan una clave administrada por el cliente para los artefactos.
