---
id: dva3-l-3.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: es
title: 'Estrategias de despliegue: canary, lineal, blue/green, rolling e inmutable'
summary: 'Elija y configure una estrategia de despliegue para Lambda, ECS, EC2 y Elastic Beanstalk: configuraciones predefinidas de CodeDeploy, DeploymentPreference de SAM, políticas de despliegue de Elastic Beanstalk y comportamiento de reversión.'
sources:
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: 2026-12-13
  expect:
  - canary
  - linear
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.rolling-version-deploy.html
  title: Deploying applications to Elastic Beanstalk environments
  checked: 2026-12-13
  expect:
  - rolling
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html
  title: Deploy an existing application version (Elastic Beanstalk)
  checked: 2026-12-13
  expect:
  - immutable
  - rolling
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
---

:::brief Una versión defectuosa afecta al 100 por ciento de usuarios sin margen de reversión
Tres equipos comparten un mismo calendario de publicaciones. El equipo de pedidos sin servidor quiere que el nuevo código de Lambda llegue primero a una pequeña parte de los usuarios. El equipo de catálogo ejecuta un servicio en contenedores en Amazon ECS detrás de un Application Load Balancer y necesita volver atrás en segundos si una publicación falla. La aplicación heredada de informes se ejecuta en Elastic Beanstalk con cuatro instancias, y el último despliegue de golpe causó una interrupción de cinco minutos. El responsable de plataforma pide que cada equipo elija una estrategia de despliegue con una reversión clara. Esta lección compara las estrategias y explica cómo configurar cada una en AWS.
:::

## Comparar despliegues canary, linear, blue/green, rolling e immutable

### Las estrategias en términos sencillos

- **Todo a la vez (all at once)**: reemplace todo en un solo paso. Es lo más rápido, pero todos los usuarios ven el fallo y hay tiempo de inactividad en las plataformas basadas en instancias.
- **Continuo (rolling)**: reemplace las instancias por lotes. La capacidad disminuye durante el despliegue, salvo que añada instancias adicionales.
- **Continuo con lote adicional (rolling with additional batch)**: lanza primero un lote extra, de modo que la capacidad completa siga disponible.
- **Inmutable (immutable)**: lanza un conjunto completo de instancias nuevas con la nueva versión, las comprueba y después las intercambia por las antiguas, que se terminan. Es lento, pero un fallo solo afecta a las instancias nuevas.
- **Blue/green**: ejecute la nueva versión (verde) junto a la antigua (azul) y cambie el tráfico, normalmente a nivel del balanceador de carga o de DNS. Revertir significa volver a cambiar.
- **Canary**: envíe un pequeño porcentaje del tráfico a la nueva versión durante un tiempo fijo y, después, el resto.
- **Lineal (linear)**: desplaza el tráfico en pasos iguales a intervalos fijos.

### CodeDeploy para AWS Lambda

Los despliegues de Lambda desplazan el tráfico entre dos versiones detrás de un alias. Las configuraciones predefinidas incluyen:

- `CodeDeployDefault.LambdaCanary10Percent5Minutes` (también variantes de 10, 15 y 30 minutos): el 10 por ciento durante el intervalo y, después, el 100 por ciento.
- `CodeDeployDefault.LambdaLinear10PercentEvery1Minute` (también cada 2, 3 y 10 minutos): un 10 por ciento más en cada intervalo.
- `CodeDeployDefault.LambdaAllAtOnce`.

En AWS SAM, `DeploymentPreference` define el tipo con nombres cortos como `Canary10Percent5Minutes`, `Linear10PercentEvery1Minute` o `AllAtOnce`, además de `Alarms` y `Hooks`. SAM crea por usted la aplicación de CodeDeploy, el grupo de despliegue y el rol. Si salta una alarma o falla un hook, CodeDeploy devuelve el alias a la versión anterior.

### CodeDeploy para Amazon ECS

Los despliegues blue/green de ECS crean un **conjunto de tareas de reemplazo** y lo registran en un segundo grupo de destino detrás del balanceador de carga. El tráfico pasa del grupo de destino original al de reemplazo con configuraciones canary, lineales o de todo a la vez (por ejemplo `CodeDeployDefault.ECSCanary10Percent5Minutes`, `ECSLinear10PercentEvery1Minutes`, `ECSAllAtOnce`). Un **listener de prueba** opcional (por ejemplo, el puerto 8443) permite que los hooks prueben las tareas nuevas antes de que llegue el tráfico de producción. Tras el éxito, el conjunto de tareas original se termina al cabo de un tiempo de espera que usted define, lo que mantiene una ventana de reversión rápida.

### CodeDeploy para EC2 y entornos locales

Los despliegues in-place detienen la aplicación, instalan la nueva revisión y la reinician en cada instancia, con una regla de mínimo de hosts en buen estado: `CodeDeployDefault.AllAtOnce`, `HalfAtATime` u `OneAtATime` (la opción por defecto si no elige una). El blue/green en EC2 aprovisiona una flota de reemplazo (por ejemplo, copiando un grupo de Auto Scaling), instala la revisión y redirige el balanceador de carga.

### Políticas de despliegue de Elastic Beanstalk

| Política | Tiempo de inactividad | Capacidad durante el despliegue | Reversión | Coste |
|---|---|---|---|---|
| Todo a la vez | Sí | Ninguna durante un rato | Volver a desplegar la versión antigua | Sin coste extra |
| Continuo | No | Reducida en un lote | Volver a desplegar la versión antigua | Sin coste extra |
| Continuo con lote adicional | No | Completa | Volver a desplegar la versión antigua | Un lote extra |
| Inmutable | No | Completa más un conjunto nuevo | Terminar las instancias nuevas | Doble durante un tiempo corto |
| División de tráfico | No | Completa más un conjunto nuevo | Devolver el tráfico | Doble durante un tiempo corto |

Para un blue/green completo en Elastic Beanstalk, crea un segundo entorno e **intercambia las URL de los entornos** (un intercambio de CNAME en DNS).

### Cómo elegir una estrategia

| Situación | Buena elección |
|---|---|
| Función sin servidor, quiere una alerta temprana con tráfico real | Canary de Lambda con alarmas |
| Contenedores detrás de un balanceador de carga, reversión inmediata | Blue/green de ECS |
| Elastic Beanstalk, sin interrupción, no se puede reducir la capacidad | Continuo con lote adicional o inmutable |
| La publicación no debe tocar las instancias existentes | Inmutable |
| Entorno de desarrollo, lo importante es la velocidad | Todo a la vez |

### Señales de estado y ventanas de reversión

La política de despliegue controla cómo se mueve el software. Las señales de estado determinan si debe seguir avanzando. Antes de una versión, confirme que el grupo de destino del balanceador usa la ruta de comprobación correcta y que la aplicación informa que está lista solo cuando puede atender solicitudes. Un contenedor que inicia pero no puede conectarse a su base de datos no debe recibir tráfico de producción. En el despliegue azul/verde de ECS, revise ambos grupos de destino y el listener de prueba. En Elastic Beanstalk, compruebe el estado del entorno después de cada lote. Un estado de despliegue correcto no demuestra por sí solo que los clientes puedan completar una transacción.

Configure el período de observación con tiempo suficiente para ver tráfico representativo, pero mantenga disponible la versión anterior durante ese intervalo. Las alarmas deben medir fallos visibles para el usuario y latencia, no solo si un proceso está activo. Pruebe la reversión en un entorno que no sea de producción, incluida la compatibilidad de la base de datos y los efectos externos. La reversión restaura el código o el enrutamiento del tráfico; no deshace automáticamente los datos que ya escribió la versión nueva. Registre el identificador de despliegue, el estado de la alarma y la versión de destino para explicar por qué el tráfico avanzó o volvió atrás.

## Acompañar el cambio de tráfico con alarmas de reversión en CloudWatch

**Equipo de pedidos (Lambda)**, en la plantilla de SAM:

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent10Minutes
      Alarms:
        - !Ref OrdersErrorsAlarm
        - !Ref OrdersLatencyAlarm
```

En cada publicación, el 10 por ciento de las invocaciones del alias `live` va a la nueva versión durante 10 minutos. Si no salta ninguna alarma, el resto del tráfico sigue. Puede ver los pesos en el alias:

```bash
aws lambda get-alias --function-name orders --name live \
  --query "RoutingConfig.AdditionalVersionWeights"
# {"9": 0.1}
```

**Equipo de catálogo (ECS)**, AppSpec para un despliegue blue/green:

```yaml
version: 0.0
Resources:
  - TargetService:
      Type: AWS::ECS::Service
      Properties:
        TaskDefinition: "arn:aws:ecs:eu-west-1:111122223333:task-definition/catalog:42"
        LoadBalancerInfo:
          ContainerName: "catalog"
          ContainerPort: 8080
Hooks:
  - AfterAllowTestTraffic: "CatalogSmokeTest"
```

El grupo de despliegue usa `CodeDeployDefault.ECSLinear10PercentEvery1Minutes` y conserva el conjunto de tareas original durante 30 minutos tras el éxito, así que revertir es un cambio de tráfico.

**Equipo de informes (Elastic Beanstalk)**, define la política en `.ebextensions` o en la consola:

```yaml
option_settings:
  aws:elasticbeanstalk:command:
    DeploymentPolicy: RollingWithAdditionalBatch
    BatchSizeType: Fixed
    BatchSize: 1
```

Las cuatro instancias siguen en servicio. Primero se lanza una instancia extra y, después, se reemplazan lotes de una instancia.

:::predict En un despliegue canary del 10 por ciento durante 5 minutos, ¿qué ocurre si una alarma CloudWatch vinculada entra en ALARM?
CodeDeploy detiene el despliegue y devuelve automáticamente el tráfico a la versión sana anterior.
:::

:::warning Evitar cambios all-at-once en endpoints críticos para clientes
- **Canary sin alarmas.** El tráfico se desplaza después de la espera aunque suban los errores. Asocie siempre alarmas.
- **Confundir canary con lineal.** El canary tiene dos pasos (una parte pequeña y, después, todo); el lineal tiene muchos pasos iguales.
- **Despliegues continuos en una flota que ya está al límite de capacidad.** Los usuarios ven respuestas lentas. Use un lote adicional o inmutable.
- **Terminar el entorno azul demasiado pronto.** Pierde la reversión rápida. Consérvelo durante un periodo de espera.
- **Cambios de base de datos que solo entiende la nueva versión.** Blue/green y canary ejecutan ambas versiones a la vez. Haga primero los cambios de esquema compatibles hacia atrás.
- **Suponer que todo a la vez no tiene riesgo en desarrollo para pruebas parecidas a producción.** Oculta problemas que sí mostraría un despliegue gradual; pruebe la estrategia real en un entorno de preproducción.
:::

:::exam-lens Elegir la estrategia que equilibra riesgo, velocidad y coste
- Relacione un requisito (sin interrupción, reversión rápida, capacidad completa, menor coste, radio de impacto reducido) con una estrategia.
- Conoce las configuraciones predefinidas de CodeDeploy para Lambda, ECS y EC2, y la opción por defecto `OneAtATime` para EC2.
- Configure `DeploymentPreference` de SAM con tipo, alarmas y hooks.
- Compare las políticas de Elastic Beanstalk, incluidas inmutable, división de tráfico e intercambio de URL para blue/green.
- Planifique cambios de datos compatibles cuando dos versiones se ejecutan juntas.

Puntos clave:

- Las estrategias equilibran velocidad y riesgo: todo a la vez, continuo, continuo con lote, inmutable, blue/green, canary y lineal.
- El desplazamiento de tráfico de Lambda funciona con alias y con configuraciones de CodeDeploy canary, lineales o de todo a la vez.
- El blue/green de ECS usa dos grupos de destino, un listener de prueba opcional y una espera antes de terminar las tareas antiguas.
- Elastic Beanstalk ofrece cinco políticas de despliegue, además del intercambio de URL de entorno para blue/green.
- Las alarmas y los hooks convierten cualquier estrategia gradual en una reversión automática.
:::
