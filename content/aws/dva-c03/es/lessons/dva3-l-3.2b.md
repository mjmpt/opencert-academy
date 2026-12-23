---
id: dva3-l-3.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
lang: es
title: 'Automatizar las pruebas del despliegue: etapas de prueba, informes de CodeBuild y comprobaciones previas al tráfico'
summary: 'Ejecute pruebas automatizadas dentro del pipeline de entrega: informes de pruebas de CodeBuild, pruebas de integración contra una etapa desplegada, hooks del ciclo de vida de CodeDeploy que validan una nueva versión de Lambda antes del tráfico y comprobaciones de canary de API Gateway.'
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: 2026-12-13
  expect:
  - test report
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/reference-appspec-file-structure-hooks.html
  title: AppSpec hooks section (CodeDeploy)
  checked: 2026-12-13
  expect:
  - beforeallowtraffic
  - afterallowtraffic
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/canary-release.html
  title: Set up an API Gateway canary release deployment
  checked: 2026-12-13
  expect:
  - canary
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to generate tests and automate repetitive testing workflows
  - Create application test events
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief Una compilación rota pasa al despliegue por falta de validación previa
El servicio de pedidos ya tiene un pipeline, pero su única prueba es "la compilación funcionó". El viernes pasado, una versión superó el pipeline y rompió el proceso de pago porque un nuevo nombre de campo no coincidía con el atributo de la tabla de DynamoDB. El error se habría detectado con una sola llamada a la API desplegada. La revisión posterior al incidente pide tres cosas: que los resultados de las pruebas unitarias se vean en el pipeline, una prueba de integración que llame a la etapa de desarrollo desplegada antes de promocionar la versión y una comprobación que se ejecute contra la nueva versión de Lambda en producción antes de que llegue a ella cualquier tráfico de clientes. Esta lección cubre cómo automatizar esas comprobaciones con servicios de AWS.
:::

## Automatizar etapas de pruebas, informes de CodeBuild y hooks previos al tráfico

### Dónde se ejecutan las pruebas en un pipeline

| Etapa | Qué se ejecuta | Herramienta de AWS | La versión falla cuando |
|---|---|---|---|
| Compilación | Pruebas unitarias, linting, análisis estático | Fase `build` de CodeBuild | Falla alguna prueba |
| Despliegue en desarrollo o pruebas | Pruebas de integración y de contrato contra recursos reales | Acción de prueba de CodeBuild tras la acción de despliegue | La API devuelve datos o un estado incorrectos |
| Producción, previo al tráfico | Prueba de humo de la nueva versión antes de que reciba tráfico | Hook `BeforeAllowTraffic` de CodeDeploy | El hook informa `Failed` |
| Producción, durante el desplazamiento | Vigilar alarmas mientras el tráfico se mueve | CodeDeploy con alarmas de CloudWatch | Una alarma entra en `ALARM` |
| Producción, posterior al tráfico | Comprobaciones finales tras el desplazamiento | Hook `AfterAllowTraffic` de CodeDeploy | El hook informa `Failed` |

Las pruebas al inicio del pipeline son baratas y rápidas. Las pruebas al final del pipeline son más lentas, pero detectan problemas que solo muestran los recursos reales: permisos de IAM, nombres de atributos de tablas, cuotas de servicio, acceso de red.

### CodeBuild y buildspec

AWS CodeBuild ejecuta los comandos de compilación y prueba en un contenedor administrado. El archivo `buildspec.yml` define las **fases** (`install`, `pre_build`, `build`, `post_build`), las variables de entorno (incluidos los valores de Parameter Store y Secrets Manager), los **artefactos** que pasan a la siguiente etapa y los **informes**. Un comando que termina con un estado distinto de cero hace fallar la fase, y una compilación fallida hace fallar la acción del pipeline.

### Informes de pruebas de CodeBuild

La sección `reports` del buildspec recoge archivos de resultados de pruebas en formatos como JUnit XML, Cucumber JSON, TestNG XML y NUnit, además de informes de cobertura de código (por ejemplo JaCoCo, Cobertura, Clover o SimpleCov). CodeBuild muestra en la consola el número de pruebas aprobadas y fallidas, y las tendencias de cada grupo de informes, para que quien revisa vea qué prueba falló sin leer los registros en bruto.

### Pruebas de integración después del despliegue

Una acción de CodeBuild independiente, en la etapa de desarrollo o de pruebas del pipeline, ejecuta las pruebas de integración contra el endpoint desplegado. La acción de despliegue exporta la URL de la API (por ejemplo, una salida de CloudFormation, que se pasa como variable de salida o se lee con `aws cloudformation describe-stacks`). Las pruebas crean datos de prueba, llaman a la API, comprueban las respuestas y limpian después. Usan un rol de prueba específico con acceso solo al entorno de pruebas.

### Hooks del ciclo de vida de CodeDeploy para Lambda

Cuando CodeDeploy (directamente o a través de `DeploymentPreference` de SAM) desplaza el tráfico de un alias de Lambda, el archivo AppSpec puede indicar dos funciones de hook:

- **`BeforeAllowTraffic`**: se ejecuta después de publicar la nueva versión y antes de que se mueva cualquier tráfico hacia ella. Una función de prueba invoca directamente la nueva versión con un evento de prueba y comprueba el resultado.
- **`AfterAllowTraffic`**: se ejecuta cuando todo el tráfico ya se ha movido, para la validación final.

Cada función de hook debe informar de su resultado llamando a la API de CodeDeploy `PutLifecycleEventHookExecutionStatus` con `Succeeded` o `Failed`. Un resultado `Failed`, o la falta de respuesta antes del tiempo de espera, detiene el despliegue y revierte el alias. En los despliegues blue/green de ECS hay más hooks, entre ellos `AfterAllowTestTraffic`, que se ejecuta después de que un **listener de prueba** envíe tráfico de prueba al nuevo conjunto de tareas.

### Alarmas como pruebas automatizadas

Un despliegue puede incluir alarmas de CloudWatch (tasa de errores, latencia, una métrica de negocio como los pagos fallidos). Si alguna alarma entra en el estado `ALARM` durante un desplazamiento canary o lineal, CodeDeploy se detiene y revierte. Así, la monitorización de producción se convierte en una puerta de liberación.

### Despliegues canary de API Gateway

Una etapa de una REST API puede tener un **canary**: un porcentaje del tráfico de la etapa va a un nuevo despliegue, mientras el resto sigue en el actual. El canary tiene sus propios registros y métricas, y puede sobrescribir variables de etapa, así que puede llamar a un alias de Lambda distinto. Tras comprobar las métricas del canary, lo **promociona** (pasa a ser el despliegue de la etapa) o lo elimina.

### Generación de pruebas con asistencia de IA

La tarea de pruebas de DVA-C03 añade herramientas de IA de AWS para generar pruebas y automatizar tareas repetitivas. Un desarrollador puede pedir a un asistente de programación aprobado que redacte pruebas unitarias a partir de un handler, criterios de aceptación o un informe de defectos. Revise los casos propuestos frente al contrato real. Compruebe el comportamiento esperado y los errores, incluidos datos no válidos, reintentos, eventos duplicados y valores límite. Ejecute las pruebas en la misma compilación que produce el artefacto, publique los resultados y compare la cobertura con las ramas previstas. Las pruebas generadas pueden repetir las suposiciones de la implementación, por lo que un resultado correcto no demuestra por sí solo que las aserciones sean útiles.

Use la automatización para reducir repeticiones manuales: ejecute pruebas unitarias y de regresión después de cada cambio, despliegue en un entorno de pruebas, realice comprobaciones de integración con eventos representativos y conserve los informes con el identificador de compilación. Una persona debe aprobar el alcance de las pruebas y la decisión de publicación. El código o el texto de aprobación generado por un asistente no debe eludir los permisos ni los controles de revisión existentes en el pipeline.

Kiro puede convertir prompts o especificaciones revisadas en código y pruebas funcionales. El desarrollador puede pedirle un borrador de pruebas unitarias basado en el handler o los criterios de aceptación, y después revisar y ejecutar las pruebas.

## Detener el pipeline temprano ante fallos unitarios, de integración o humo

**Pruebas unitarias con informe** en la etapa de compilación:

```yaml
version: 0.2
phases:
  install:
    runtime-versions:
      python: 3.13
    commands:
      - pip install -r requirements-dev.txt
  build:
    commands:
      - pytest tests/unit --junitxml=reports/unit.xml --cov=src --cov-report=xml:reports/coverage.xml
      - sam build
reports:
  unit-tests:
    files: [unit.xml]
    base-directory: reports
    file-format: JUNITXML
  coverage:
    files: [coverage.xml]
    base-directory: reports
    file-format: COBERTURAXML
artifacts:
  files: ['**/*']
  base-directory: .aws-sam/build
```

**Pruebas de integración** en un segundo proyecto de CodeBuild, después del despliegue en desarrollo:

```yaml
version: 0.2
phases:
  build:
    commands:
      - export API_URL=$(aws cloudformation describe-stacks --stack-name orders-dev --query "Stacks[0].Outputs[?OutputKey=='ApiUrl'].OutputValue" --output text)
      - pytest tests/integration --junitxml=reports/integration.xml
reports:
  integration-tests:
    files: [integration.xml]
    base-directory: reports
```

Una prueba envía un pedido con el nuevo campo, lo vuelve a leer y comprueba el nombre del atributo almacenado. El error del viernes falla aquí, en desarrollo.

**Hook previo al tráfico en producción**, declarado en la plantilla de SAM:

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent5Minutes
      Alarms:
        - !Ref CheckoutErrorsAlarm
      Hooks:
        PreTraffic: !Ref PreTrafficCheckFunction
```

La función del hook invoca la nueva versión e informa del resultado:

```python
import boto3, json, os
cd = boto3.client("codedeploy")
lam = boto3.client("lambda")

def handler(event, context):
    status = "Succeeded"
    try:
        r = lam.invoke(FunctionName=os.environ["NEW_VERSION_ARN"],
                       Payload=json.dumps({"body": json.dumps({"items": [{"sku": "TEST", "qty": 1}], "dryRun": True})}))
        body = json.loads(r["Payload"].read())
        if r.get("FunctionError") or body.get("statusCode") != 200:
            status = "Failed"
    except Exception:
        status = "Failed"
    cd.put_lifecycle_event_hook_execution_status(
        deploymentId=event["DeploymentId"],
        lifecycleEventHookExecutionId=event["LifecycleEventHookExecutionId"],
        status=status)
```

SAM envía a la función del hook el ARN de la nueva versión mediante la plantilla (un patrón habitual es una variable de entorno que referencia `CreateOrderFunction.Version`). El rol del hook necesita `lambda:InvokeFunction` sobre la función y `codedeploy:PutLifecycleEventHookExecutionStatus`.

:::predict ¿Qué hook de CodeDeploy valida una nueva versión Lambda antes de desviar tráfico real?
El hook BeforeAllowTraffic ejecuta comprobaciones previas y detiene el despliegue si fallan.
:::

:::warning Evitar ignorar códigos de salida distintos de cero en buildspec
- **Funciones de hook que nunca informan de un estado.** El despliegue espera hasta que el hook agota el tiempo y entonces falla. Llame siempre a `PutLifecycleEventHookExecutionStatus`, también en las rutas de error.
- **Pruebas de integración contra datos de producción.** Use una etapa de pruebas con sus propios recursos, o solicitudes de simulación (dry-run) con marcas de prueba.
- **Informes de pruebas configurados, pero archivos en la carpeta equivocada.** Los patrones `base-directory` y `files` deben coincidir con las rutas que escribe su ejecutor de pruebas.
- **Despliegues sin alarmas.** Un canary sin alarmas solo retrasa una mala versión. Añada alarmas de errores y de latencia.
- **Pruebas que dependen de los datos de otras.** Las ejecuciones en paralelo fallan de forma aleatoria. Cree y elimine los registros propios de cada prueba.
- **Saltarse pruebas para ahorrar tiempo.** Acelera con lotes paralelos de CodeBuild en su lugar.
:::

:::exam-lens Relacionar informes de CodeBuild y hooks de ciclo de vida en CodeDeploy
- Sitúa las pruebas unitarias, de integración y de humo en la etapa adecuada del pipeline.
- Configure las fases del buildspec de CodeBuild y la sección `reports` para resultados de pruebas y cobertura.
- Use los hooks `BeforeAllowTraffic` y `AfterAllowTraffic` de CodeDeploy para Lambda, y recuerde que el hook debe informar de su estado.
- Asocie alarmas de CloudWatch para que un despliegue revierta automáticamente.
- Use los despliegues canary de API Gateway para probar un nuevo despliegue con una parte del tráfico de la etapa.

Puntos clave:

- Automatice las pruebas en cada etapa: unitarias en la compilación, de integración tras el despliegue y de humo antes del tráfico de producción.
- CodeBuild ejecuta las pruebas definidas en el buildspec y publica informes JUnit y de cobertura.
- Los hooks de CodeDeploy para Lambda validan una nueva versión antes y después del tráfico, e informan `Succeeded` o `Failed`.
- Las alarmas durante el desplazamiento del tráfico son una prueba automatizada de producción con reversión.
- Los canaries de API Gateway envían parte del tráfico de una etapa a un nuevo despliegue antes de promocionarlo.
:::
