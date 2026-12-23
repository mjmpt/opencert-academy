---
id: dva3-l-3.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
- dva3-3.1
lang: es
title: 'Pruebas en entornos de desarrollo: SAM local, versiones y alias de Lambda, etapas de API Gateway'
summary: 'Pruebe el código antes de producción: ejecute funciones Lambda y APIs en local con la CLI de SAM, use eventos de prueba y mocks, y separe los entornos con versiones y alias de Lambda y con etapas y variables de etapa de API Gateway.'
sources:
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-using-invoke.html
  title: Introduction to testing with sam local invoke
  checked: 2026-12-13
  expect:
  - sam local invoke
  - event
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/using-sam-cli-local-start-api.html
  title: Introduction to testing with sam local start-api
  checked: 2026-12-13
  expect:
  - sam local start-api
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-versions.html
  title: Manage Lambda function versions
  checked: 2026-12-13
  expect:
  - $latest
  - version
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-aliases.html
  title: Create an alias for a Lambda function
  checked: 2026-12-13
  expect:
  - alias
  - weight
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/stage-variables.html
  title: Use stage variables for a REST API in API Gateway
  checked: 2026-12-13
  expect:
  - stage variable
---

:::brief Un error llega a staging porque las pruebas omitieron el enrutamiento por alias
Un desarrollador cambia la lógica de descuentos de una función de pedidos. Hoy la única forma de probarla es desplegar en la cuenta compartida de desarrollo y hacer clic por la aplicación, lo que tarda diez minutos por intento. Además, dos veces este mes un cambio sin probar llegó a la función que usa el tráfico de producción, porque todos despliegan en `$LATEST`. El responsable del equipo abre un ticket: los desarrolladores deben probar en local con eventos realistas, cada entorno debe llamar a su propia versión del código y la API debe enviar el tráfico de desarrollo, pruebas y producción a la función correspondiente sin código separado. Esta lección muestra las herramientas para ello.
:::

## Probar localmente con SAM CLI, versiones/alias de Lambda y etapas API

### Niveles de prueba para código sin servidor

- **Pruebas unitarias** ejecutan la lógica del manejador con llamadas de AWS simuladas (por ejemplo `botocore.stub.Stubber` o `moto` en Python, `aws-sdk-client-mock` en JavaScript). Son rápidas y se ejecutan en cada commit.
- **Pruebas de integración locales** ejecutan la función en un contenedor similar a Lambda con la CLI de SAM, usando eventos de ejemplo y, opcionalmente, recursos reales de desarrollo.
- **Pruebas de integración en la nube** llaman a la API o a la función desplegada en una etapa de desarrollo o de pruebas, porque algunos comportamientos (permisos de IAM, asignaciones de origen de eventos, acceso a VPC, cuotas de servicio) solo aparecen en AWS.

El examen espera que sepa qué herramienta encaja con cada nivel y que la emulación local no prueba las políticas de IAM.

### Pruebas en local con la CLI de SAM

- `sam local invoke` ejecuta una vez una función en un contenedor Docker que imita el runtime de Lambda, con un archivo de evento (`-e event.json`) y sustitución de variables de entorno (`--env-vars env.json`).
- `sam local generate-event` crea eventos de ejemplo para muchos orígenes, por ejemplo `sam local generate-event s3 put` o `sam local generate-event apigateway aws-proxy`, que después puede editar.
- `sam local start-api` ejecuta un servidor HTTP local que enruta las solicitudes a sus funciones como lo haría API Gateway, así que puede probar con `curl` o con un navegador. Con runtimes interpretados, los cambios de código se aplican sin reiniciar el servidor.
- `sam local start-lambda` expone un endpoint local al que el SDK o la CLI de AWS pueden llamar como si fuera el servicio de Lambda, lo que encaja con pruebas automatizadas.
- `sam sync --watch` envía los cambios de código a una pila de desarrollo en la nube en segundos, una forma rápida de probar con recursos reales (solo para pilas de desarrollo, nunca de producción).

Las ejecuciones locales usan las credenciales de su perfil cuando el código llama a AWS, así que la función puede tocar recursos reales. Apunte las pruebas locales a recursos de desarrollo.

### Versiones de Lambda

Cuando **publica una versión**, Lambda toma una instantánea del código y de la configuración de la función y le asigna un número (1, 2, 3). Una versión publicada es inmutable. `$LATEST` es la copia editable y no publicada. Una versión tiene su propio ARN (`arn:aws:lambda:region:account:function:orders:7`), así que un cliente que llama a la versión 7 siempre obtiene el mismo código.

### Alias de Lambda

Un **alias** es un puntero con nombre a una versión, por ejemplo `dev`, `test` y `prod`, con su propio ARN (`arn:aws:lambda:region:account:function:orders:prod`). Los orígenes de eventos, las integraciones de API Gateway y otros servicios deben llamar a un alias, nunca a `$LATEST`. Promocionar una versión significa actualizar el alias a una nueva versión; revertir significa volver a apuntar a la anterior. Un alias también puede tener una **configuración de enrutamiento ponderado**: enviar, por ejemplo, el 90 por ciento de las invocaciones a la versión 7 y el 10 por ciento a la versión 8. Esa es la base de los despliegues canary (que se tratan en las lecciones de CI/CD). Los permisos de un alias son independientes: una política de recursos que permite a API Gateway llamar a `orders:prod` no le permite llamar a `orders:dev`.

### Etapas de API Gateway y variables de etapa

Un **despliegue** de una REST API es una instantánea de la configuración de la API, y una **etapa** (`dev`, `test`, `prod`) es una referencia con nombre a un despliegue, con su propia URL, ajustes, registros, limitación de tasa y caché. Las **variables de etapa** son pares nombre-valor asociados a una etapa, como las variables de entorno de la API. Una integración de Lambda puede usar una variable de etapa en el ARN de la función, por ejemplo `arn:aws:lambda:eu-west-1:111122223333:function:orders:${stageVariables.lambdaAlias}`, de modo que la etapa `dev` llame al alias `dev` y la etapa `prod` llame al alias `prod` con una única definición de API. API Gateway necesita permiso sobre cada alias que llame.

### Cómo se corresponden las piezas

| Aspecto del entorno | Lambda | API Gateway |
|---|---|---|
| Instantánea inmutable | Versión publicada | Despliegue |
| Puntero con nombre por entorno | Alias (`dev`, `prod`) | Etapa (`dev`, `prod`) |
| Ajustes por entorno | Variables de entorno por versión | Variables de etapa, ajustes de etapa |
| Desplazamiento gradual del tráfico | Alias ponderado | Despliegue canary en una etapa |
| Reversión | Apuntar el alias a la versión anterior | Apuntar la etapa al despliegue anterior |

### Datos de prueba y mocks

API Gateway puede devolver **integraciones simuladas** (mock integrations): una respuesta sin ningún backend, útil para que los equipos de frontend trabajen antes de que exista el backend. Para los datos, use tablas o buckets separados por entorno (con nombre según el parámetro `Stage` de la plantilla), cargados con registros sintéticos, nunca con copias de datos personales de producción.

## Promover versiones inmutables en lugar de apuntar alias a $LATEST

El desarrollador prueba el cambio de descuentos en local:

```bash
sam build
sam local generate-event apigateway aws-proxy --method POST --path /orders \
  --body '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}' > events/create.json
sam local invoke CreateOrderFunction -e events/create.json --env-vars env.dev.json
```

`env.dev.json` apunta la función a la tabla de desarrollo:

```json
{ "CreateOrderFunction": { "TABLE_NAME": "orders-dev", "STAGE": "dev" } }
```

Después, toda la API se ejecuta en local para una prueba manual rápida:

```bash
sam local start-api --env-vars env.dev.json
curl -X POST http://127.0.0.1:3000/orders -d '{"items":[{"sku":"A1","qty":3}],"coupon":"WINTER10"}'
```

Las pruebas unitarias simulan DynamoDB, así que se ejecutan en milisegundos en el pipeline. Tras la fusión, el pipeline despliega y publica una versión, y después mueve los alias:

```bash
aws lambda publish-version --function-name orders --description "discount fix"
# returns "Version": "8"
aws lambda update-alias --function-name orders --name dev --function-version 8
# after tests pass in dev and test:
aws lambda update-alias --function-name orders --name prod --function-version 8
```

En el lado de la API, la etapa `dev` tiene la variable de etapa `lambdaAlias=dev` y la etapa `prod` tiene `lambdaAlias=prod`. La URI de la integración usa `${stageVariables.lambdaAlias}`, y el equipo concede a API Gateway permiso para invocar cada alias:

```bash
aws lambda add-permission --function-name "orders:prod" \
  --statement-id apigw-prod --action lambda:InvokeFunction \
  --principal apigateway.amazonaws.com \
  --source-arn "arn:aws:execute-api:eu-west-1:111122223333:a1b2c3d4e5/prod/POST/orders"
```

Si la versión 8 se comporta mal en producción, `update-alias --function-version 7` revierte en segundos sin necesidad de una nueva compilación.

:::predict ¿Por qué una etapa productiva de API Gateway debe apuntar a un alias respaldado por una versión publicada y no a `$LATEST`?
Las versiones publicadas son inmutables, por lo que un alias aporta enrutamiento predecible y reversión instantánea.
:::

:::warning Evitar editar $LATEST directamente mientras valida una versión
- **Apuntar las integraciones a `$LATEST`.** Cualquier despliegue cambia el comportamiento de producción. Use alias.
- **Esperar que las pruebas locales detecten problemas de IAM.** Las ejecuciones locales usan sus propias credenciales. Pruebe los permisos en una etapa de desarrollo desplegada.
- **Olvidar el permiso de cada alias.** API Gateway devuelve un error 500 ("invalid permissions") cuando la variable de etapa apunta a un alias que no puede invocar.
- **Editar una versión publicada.** Las versiones son inmutables. Cambie `$LATEST` y publique una nueva versión.
- **Usar datos de producción en desarrollo.** Usa datos sintéticos y recursos separados por etapa.
- **Volver a desplegar la API sin desplegar la etapa.** Los cambios en una REST API solo surten efecto cuando crea un despliegue para la etapa.
:::

:::exam-lens Distinguir versiones inmutables de alias mutables en Lambda
- Elija el comando de la CLI de SAM para probar localmente una función (`sam local invoke`) o una API (`sam local start-api`), y sepa generar eventos.
- Explique la diferencia entre versiones y alias de Lambda, y use alias para los entornos y la reversión.
- Use etapas y variables de etapa de API Gateway para enrutar cada etapa a un alias de Lambda.
- Sabe cuándo usar mocks (pruebas unitarias, integraciones simuladas de API) y cuándo hace falta un entorno de pruebas desplegado.
- Reconoce los alias ponderados como la forma de probar una nueva versión con una parte del tráfico.

Puntos clave:

- Pruebe por capas: pruebas unitarias con mocks, ejecuciones locales con la CLI de SAM y, después, etapas de desarrollo y de pruebas desplegadas.
- `sam local invoke`, `generate-event`, `start-api` y `start-lambda` cubren las pruebas locales.
- Una versión de Lambda es una instantánea inmutable; un alias es un puntero móvil, con permisos acotados, a una o dos versiones.
- Las etapas de API Gateway apuntan a despliegues, y las variables de etapa permiten que una misma API llame a un alias distinto según la etapa.
- La promoción y la reversión son actualizaciones de alias y de etapas, no recompilaciones.
:::
