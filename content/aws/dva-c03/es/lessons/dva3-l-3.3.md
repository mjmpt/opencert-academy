---
id: dva3-l-3.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: es
title: CI/CD con AWS CodePipeline, CodeBuild y CodeDeploy
summary: 'Use un pipeline de publicación aprobado: revise etapas y acciones de CodePipeline, siga los disparadores de origen, genere y pruebe artefactos, use aprobaciones y despliegue con CloudFormation o CodeDeploy entre entornos.'
sources:
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
  title: What is AWS CodePipeline?
  checked: 2026-12-13
  expect:
  - pipeline
  - stage
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/approvals.html
  title: Add a manual approval action to a stage (CodePipeline)
  checked: 2026-12-13
  expect:
  - manual approval
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
  title: Update CloudFormation stacks using change sets
  checked: 2026-12-13
  expect:
  - change set
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Deploy containerized applications by using AWS container orchestration services
  - Use AWS AI tools to support CI/CD workflows
- url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definitions.html
  title: Amazon ECS task definitions
  checked: 2026-12-13
  expect:
  - task definition
  - The Docker image
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief Un despliegue manual desde consola genera deriva entre test y prod
Al comienzo de una ventana de cambios, el desarrollador recibe un ticket de publicación para un servicio de pedidos. La organización ya ejecuta un pipeline aprobado en CodePipeline. El desarrollador debe confirmar que el artefacto superó las pruebas, seguir la acción de aprobación existente, desplegar la versión aprobada y verificar el cambio. Otro servicio se ejecuta ahora en contenedores, así que la misma revisión también comprueba su definición de tarea y su estado antes de ampliar el tráfico.
:::

## Coordinar Source, Build, Test y Deploy en CodePipeline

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

### Despliegue de contenedores y asistencia de IA para publicaciones

Para cargas de trabajo en contenedores, elija el destino de despliegue que corresponda a la aplicación existente. Las definiciones de tareas de Amazon ECS describen la imagen de contenedor, los ajustes de ejecución y los recursos de la tarea. Amazon EKS usa manifiestos de Kubernetes como Deployments y Services. AWS Fargate ofrece un tipo de lanzamiento para ejecutar tareas compatibles de ECS o pods de EKS sin administrar los servidores subyacentes. Una actualización gradual reemplaza tareas o pods en lotes controlados. Compruebe las verificaciones de estado, la capacidad y el comportamiento de reversión antes de ampliar el tráfico. Las etiquetas y los digest de imagen deben identificar el artefacto exacto que pasa de pruebas a producción.

DVA-C03 también incluye herramientas de IA de AWS que pueden ayudar en el trabajo de CI/CD. Pueden explicar una compilación fallida, redactar un script de validación o sugerir una comprobación posterior al despliegue. Use esas sugerencias dentro del pipeline existente y aprobado. Ejecute las comprobaciones contra la versión desplegada, guarde el resultado en el registro de publicación y mantenga las acciones de aprobación y los roles de servicio configurados bajo control durante la promoción. La guía del examen pide a los desarrolladores que usen servicios de CI/CD para desplegar código. Excluye del puesto objetivo diseñar o crear el propio pipeline.

AWS Quick para escritorio puede delegar tareas de programación en Kiro. Un desarrollador puede usar ese flujo para redactar un script de validación de publicación y ejecutar después el script revisado en el pipeline existente.

```oca-walkthrough
{
  "id": "dva3-l-3-3-cicd-pipeline",
  "mode": "flow",
  "platform": "AWS CI/CD Services",
  "title": "Entrega CI/CD automatizada con CodePipeline, CodeBuild y CodeDeploy",
  "caption": "Cada etapa produce artefactos inmutables y condiciona la promoción a pruebas automatizadas.",
  "trademark": "Diagrama ilustrativo basado en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "src",
      "label": "Source",
      "sub": "El commit activa el flujo"
    },
    {
      "id": "build",
      "label": "CodeBuild",
      "sub": "Pruebas buildspec.yml"
    },
    {
      "id": "deploy",
      "label": "CodeDeploy",
      "sub": "Despliegue appspec.yml"
    },
    {
      "id": "verify",
      "label": "Verify & Monitor",
      "sub": "Alarmas y reversión"
    }
  ],
  "steps": [
    {
      "label": "1. El cambio dispara el pipeline",
      "note": "CodePipeline detecta el commit y empaqueta el artefacto fuente.",
      "activeNodes": [
        "src"
      ]
    },
    {
      "label": "2. Compilar y probar",
      "note": "CodeBuild compila el código, ejecuta pruebas y genera el artefacto versionado.",
      "activeNodes": [
        "build"
      ]
    },
    {
      "label": "3. Desplegar con hooks",
      "note": "CodeDeploy aplica comprobaciones previas al tráfico y cambio gradual.",
      "activeNodes": [
        "deploy"
      ]
    },
    {
      "label": "4. Monitorizar y revertir",
      "note": "Las alarmas de CloudWatch activan reversión automática si suben los errores.",
      "activeNodes": [
        "verify"
      ]
    }
  ]
}
```

## Conectar buildspec.yml y appspec.yml entre etapas de forma limpia

El pipeline del equipo:

```
Origen (GitHub main mediante CodeConnections)
  -> Compilar (CodeBuild: pruebas unitarias, sam build, sam package)
  -> Desplegar-dev (CloudFormation: crear + ejecutar change set, stack orders-dev)
  -> Probar (CodeBuild: pruebas de integración contra orders-dev)
  -> Aprobar (aprobación manual, SNS al propietario del producto, enlace al change set)
  -> Desplegar-prod (CloudFormation: crear change set, ejecutar; CodeDeploy cambia el tráfico de Lambda)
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
APPROVAL_TOKEN=$(aws codepipeline get-pipeline-state --name orders-pipeline \
  --query 'stageStates[?stageName==`Approve`].actionStates[?actionName==`ProductOwner`].latestExecution.token | [0][0]' \
  --output text)
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result 'status=Approved,summary=Release reviewed' \
  --token "$APPROVAL_TOKEN"
```

:::predict ¿Qué archivo define las fases, comandos y artefactos de salida en AWS CodeBuild?
El archivo `buildspec.yml` define las fases, comandos, informes y artefactos para CodeBuild.
:::

:::warning Evitar correcciones manuales en consola que diverjan del control de versiones
- **Recompilar en cada etapa.** Compila una vez y pasa el artefacto. Una recompilación en producción puede no coincidir con lo que se probó.
- **Despliegues entre cuentas que fallan con acceso denegado a los artefactos.** La clave de los artefactos debe ser administrada por el cliente y su política de clave debe permitir los roles de la cuenta de destino; la política del bucket también.
- **Sin registro de aprobación.** Usa una acción de aprobación manual con pocos aprobadores en lugar de un mensaje de chat.
- **Ejecutar CloudFormation directamente en producción sin conjunto de cambios.** Un recurso reemplazado (por ejemplo, una tabla de DynamoDB renombrada) puede borrar datos. Revise los conjuntos de cambios en producción.
- **CodeBuild no puede llegar a una base de datos privada.** Configura el proyecto para ejecutarse en la VPC con subredes y grupos de seguridad.
- **Claves de acceso de larga duración para el pipeline.** Usa roles de servicio y conexiones, nunca claves de usuarios de IAM en variables de compilación.
:::

:::exam-lens Asignar responsabilidades entre CodePipeline, CodeBuild y CodeDeploy
- Use un pipeline existente para revisar las acciones de origen, compilación, pruebas, aprobación y despliegue en CodePipeline, CodeBuild y CodeDeploy.
- Elija los conjuntos de cambios de CloudFormation para los cambios de producción revisados.
- Conoce los tipos de despliegue de CodeDeploy por plataforma y sus hooks de AppSpec.
- Use acciones de aprobación manual con notificaciones de SNS y control con IAM.
- Sabe qué necesita un despliegue entre cuentas: roles asumidos y una clave de KMS administrada por el cliente para los artefactos.

Puntos clave:

- CodePipeline orquesta etapas y acciones, y pasa los artefactos por un bucket de S3 cifrado.
- CodeBuild ejecuta compilaciones y pruebas desde un buildspec; CodeDeploy despliega en EC2, Lambda y ECS.
- Las acciones de CloudFormation crean y ejecutan conjuntos de cambios; SAM delega el desplazamiento del tráfico de Lambda en CodeDeploy.
- Las aprobaciones manuales ofrecen una puerta de producción registrada y controlada por permisos.
- Los pipelines entre cuentas asumen roles en las cuentas de destino y usan una clave administrada por el cliente para los artefactos.
:::
