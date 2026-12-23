---
id: dva3-l-3.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.1
- dva3-3.3
lang: es
title: 'Preparar artefactos de despliegue: empaquetado, AWS SAM y plantillas de CloudFormation'
summary: Construya paquetes de Lambda en zip e imágenes de contenedor, describa la infraestructura con AWS SAM y CloudFormation, use parámetros, salidas y funciones intrínsecas, y gestione dependencias y configuración por entorno.
sources:
- url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/describe-stacks.html
  title: "AWS CLI describe-stacks command reference"
  checked: 2026-12-23
  expect: ["describe-stacks", "OutputValue"]
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-function-zip.html
  title: Deploying Lambda functions as .zip file archives
  checked: 2026-12-13
  expect:
  - deployment package
  - zip
- url: https://docs.aws.amazon.com/lambda/latest/dg/images-create.html
  title: Create a Lambda function using a container image
  checked: 2026-12-13
  expect:
  - container image
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/what-is-sam.html
  title: What is the AWS Serverless Application Model (AWS SAM)?
  checked: 2026-12-13
  expect:
  - serverless application model
  - transform
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/sam-cli-command-reference-sam-build.html
  title: sam build
  checked: 2026-12-13
  expect:
  - sam build
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/template-anatomy.html
  title: CloudFormation template sections
  checked: 2026-12-13
  expect:
  - parameters
  - outputs
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/intrinsic-function-reference.html
  title: Intrinsic function reference (CloudFormation)
  checked: 2026-12-13
  expect:
  - fn::getatt
  - ref
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
  title: What is Amazon Elastic Container Registry?
  checked: 2026-12-13
  expect:
  - repository
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Build and manage container images for deployment
  - Use API Gateway features and resources
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/dva-03-comparison.html
  title: Comparison of DVA-C02 and DVA-C03
  checked: 2026-12-13
  expect:
  - Amazon API Gateway stages and custom domains
  - Amazon API Gateway stages and custom domains
- url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-tag-mutability.html
  title: Image tag mutability (Amazon ECR)
  checked: 2026-12-13
  expect:
  - tag mutability
  - Image tag mutability

---

:::brief El despliegue falla porque la plantilla referencia código sin empaquetar
Un equipo despliega un servicio de pedidos formado por tres funciones Lambda, una API de API Gateway y una tabla de DynamoDB. Hoy, un desarrollador comprime el código en su portátil y lo sube desde la consola. La semana pasada falló un despliegue en producción porque el portátil tenía una versión más reciente de una biblioteca que la probada, y nadie podía decir qué código se estaba ejecutando. El ticket de cambio pide un artefacto repetible: el mismo paquete compilado una sola vez, almacenado con una versión y desplegado mediante una plantilla en desarrollo, pruebas y producción, cambiando solo los ajustes. Esta lección cubre cómo preparar ese artefacto y la plantilla que lo despliega.
:::

## Empaquetar artefactos con plantillas AWS SAM y CloudFormation

### Qué es un artefacto

Un **artefacto** es el resultado de una compilación que consume un despliegue: un archivo `.zip` de Lambda, una imagen de contenedor en Amazon ECR, un JAR para Elastic Beanstalk, un paquete de un sitio estático, junto con la plantilla que describe la infraestructura. Un buen artefacto es **inmutable** (nunca se recompile para el siguiente entorno), está **versionado** (un hash de commit o un número de compilación en su nombre o etiqueta) y es **autocontenido** (incluye sus dependencias, sin descargas en tiempo de ejecución).

### Paquetes de despliegue de Lambda

Lambda acepta dos tipos de paquete:

- **Archivo .zip**: su código más sus dependencias. Puede subirlo directamente o a través de Amazon S3 si los paquetes son grandes. Las dependencias compartidas pueden ir en **capas de Lambda** (Lambda layers), que son archivos zip versionados montados en `/opt` y reutilizados entre funciones. Compile las dependencias para el sistema operativo y la arquitectura del runtime de Lambda (`x86_64` o `arm64`): una biblioteca nativa compilada en un Mac no se ejecuta en Lambda.
- **Imagen de contenedor**: admite un tamaño mucho mayor que un paquete zip, se almacena en Amazon ECR y se construye a partir de una imagen base de AWS o de cualquier imagen que implemente la API de runtime de Lambda. Úsela cuando ya construye contenedores, necesita dependencias grandes o quiere las mismas herramientas de imágenes que el resto de la empresa. No puede usar capas con una función de imagen de contenedor: añada el contenido a la imagen.

### Amazon ECR

Amazon ECR es un registro de contenedores administrado. Los repositorios guardan imágenes por etiqueta y por digest. Opciones útiles: **inmutabilidad de etiquetas** (una etiqueta como `1.4.2` no se puede sobrescribir), **análisis de imágenes** para detectar vulnerabilidades conocidas, **políticas de ciclo de vida** para eliminar imágenes antiguas sin etiqueta y políticas de repositorio para extracciones entre cuentas. Despliegue por digest o por una etiqueta inmutable, nunca por `latest`, para saber exactamente qué se ejecuta.

### Conceptos básicos de AWS CloudFormation

Una **plantilla** de CloudFormation (JSON o YAML) declara recursos, y una **pila** (stack) es una instancia desplegada de ella. Secciones de la plantilla que usa como desarrollador:

- `Parameters`: entradas como `Stage` o `MemorySize`, con tipos, valores permitidos y valores por defecto.
- `Mappings`: tablas de búsqueda, por ejemplo IDs de AMI por Región.
- `Conditions`: crear un recurso solo en producción, por ejemplo.
- `Resources`: la única sección obligatoria.
- `Outputs`: valores que mostrar o exportar, como la URL de la API. `Export` permite que otras pilas importen esa salida con `Fn::ImportValue`.

Las **funciones intrínsecas** conectan los recursos: `Ref` devuelve el valor de un parámetro o el identificador principal de un recurso, `Fn::GetAtt` devuelve un atributo (como el ARN del flujo de una tabla), `Fn::Sub` construye cadenas con variables, `Fn::Join`, `Fn::If` para condiciones y `Fn::FindInMap` para mapeos.

### AWS SAM

El **AWS Serverless Application Model** es una extensión de CloudFormation para aplicaciones sin servidor. Una plantilla con `Transform: AWS::Serverless-2016-10-31` puede usar tipos de recurso abreviados como `AWS::Serverless::Function`, `AWS::Serverless::Api` y `AWS::Serverless::SimpleTable`, que SAM expande a recursos completos de CloudFormation (la función, el rol, los permisos y las asignaciones de origen de eventos). La **CLI de SAM** compila, prueba localmente y despliega:

- `sam build` resuelve las dependencias de cada función (desde `requirements.txt`, `package.json` y similares) con el runtime correcto, opcionalmente dentro de un contenedor que coincide con Lambda (`--use-container`).
- `sam package` (o `sam deploy`, que empaqueta automáticamente) sube los artefactos a S3 o a ECR y reescribe la plantilla para que apunte a ellos.
- `sam deploy` crea un conjunto de cambios (change set) y despliega la pila. `samconfig.toml` guarda los ajustes de cada entorno.

### Configuración por entorno

El mismo artefacto pasa por los distintos entornos, así que todo lo que cambie debe venir de fuera del paquete: parámetros de la plantilla, variables de entorno que define la plantilla, valores de Parameter Store o AppConfig, alias de Lambda (`dev`, `prod`) y etapas de API Gateway. Una compilación que incluye las URL de `prod` en el código no es reutilizable.

### Comparación de opciones de empaquetado

| Opción | Mejor para | Cuidado con |
|---|---|---|
| Lambda .zip | La mayoría de funciones, arranques en frío rápidos con paquetes pequeños | Límites de tamaño del paquete, compilar para la arquitectura correcta |
| Capa de Lambda | Bibliotecas compartidas entre funciones | Fijar versiones; no sirve para funciones de imagen de contenedor |
| Imagen de contenedor en ECR | Dependencias grandes, herramientas Docker existentes | El tamaño de la imagen afecta a la descarga; usa una imagen base de AWS o la API de runtime |
| Paquete de origen de Elastic Beanstalk | Aplicaciones web en plataformas EC2 administradas | La versión de la plataforma debe coincidir |
| Tarea de ECS con imagen de ECR | Contenedores de larga ejecución | Una revisión de la definición de tarea por cada versión |

### Imágenes de contenedor, configuración y etapas de API

DVA-C03 incluye de forma explícita la gestión de imágenes de contenedor para el despliegue. Cree la imagen desde un Dockerfile revisado, incluya solo las dependencias de ejecución y excluya las herramientas de compilación de la imagen final cuando convenga usar una compilación de varias etapas. Envíe la imagen a un repositorio de Amazon ECR. Use una etiqueta de versión que identifique la compilación, registre el digest de la imagen como referencia inmutable y configure la mutabilidad de etiquetas y las reglas de ciclo de vida del repositorio según el proceso de publicación. Una etiqueta mutable como `latest` puede servir para un canal de desarrollo móvil. Un despliegue de producción debe identificar la imagen exacta que superó las pruebas.

Mantenga los valores de cada entorno fuera del artefacto. AWS AppConfig puede distribuir la configuración de la aplicación. Systems Manager Parameter Store o Secrets Manager pueden guardar valores cuyo acceso deba estar protegido. Las etapas de API Gateway proporcionan URL de invocación específicas para cada etapa de una REST API. Las variables de etapa pueden seleccionar el alias de Lambda o el ajuste de integración correspondiente. Un dominio personalizado puede asignar una ruta pública a una etapa de API. Estos ajustes permiten que una definición de API atienda dev y prod con puntos de acceso y configuración separados. Antes de publicar, confirme que cada etapa apunte al alias, la asignación de dominio y los recursos de cuenta esperados.

```oca-lab
{
  "id": "dva3-l-3-1-cfn-output-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "artifact.yaml",
  "title": "Mostrar el nombre del bucket en las salidas de la pila de CloudFormation",
  "prompt": "Actualice artifact.yaml para que ArtifactsBucket use Type: AWS::S3::Bucket y Outputs exponga BucketName con !Ref ArtifactsBucket.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "starter": "AWSTemplateFormatVersion: '2010-09-09'\nDescription: Build artifact bucket\nResources:\n  ArtifactsBucket:\n    Type: TODO\nOutputs:\n  BucketName:\n    Value: TODO\n",
  "hint": "Configure Type: AWS::S3::Bucket y Value: !Ref ArtifactsBucket",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplace cada marcador TODO por el tipo de recurso o referencia intrínseca válida de CloudFormation."
    }
  ],
  "tests": [
    {
      "name": "Declara el recurso AWS::S3::Bucket",
      "mustMatch": "^ {4}Type: +(?:AWS::S3::Bucket|\"AWS::S3::Bucket\"|\\x27AWS::S3::Bucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "Recurso de bucket S3 declarado correctamente.",
      "failMsg": "Configure Type: AWS::S3::Bucket en ArtifactsBucket."
    },
    {
      "name": "Devuelve BucketName con !Ref ArtifactsBucket",
      "mustMatch": "^ {4}Value: +!Ref +(?:ArtifactsBucket|\"ArtifactsBucket\"|\\x27ArtifactsBucket\\x27)(?: +#.*)? *\\r?$",
      "okMsg": "La salida resuelve dinámicamente el nombre del bucket creado.",
      "failMsg": "Configure Value: !Ref ArtifactsBucket en Outputs.BucketName."
    }
  ]
}
```

Cuando termine el despliegue de la pila, abra la pestaña **Outputs** en la consola de CloudFormation o ejecute este comando de solo lectura de AWS CLI. Sustituya `artifact-store-dev` y la región por los datos de su pila.

```bash
aws cloudformation describe-stacks \
  --stack-name artifact-store-dev --region us-east-1 \
  --query 'Stacks[0].Outputs[?OutputKey==`BucketName`].OutputValue | [0]' \
  --output text
```

Un resultado de ejemplo es `artifact-store-dev-artifactsbucket-ht4tvjc7w9`. Si la consulta no devuelve el nombre de un bucket para una pila existente, revise la lista completa de `Outputs` y compruebe que la plantilla desplegada use la clave exacta `BucketName`.

## Gestionar parámetros, outputs y rutas repetibles de artefactos

El equipo añade una plantilla de SAM al repositorio:

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Transform: AWS::Serverless-2016-10-31
Parameters:
  Stage:
    Type: String
    AllowedValues: [dev, test, prod]
Globals:
  Function:
    Runtime: python3.13
    Architectures: [arm64]
    Timeout: 10
    Environment:
      Variables:
        TABLE_NAME: !Ref OrdersTable
        STAGE: !Ref Stage
Resources:
  OrdersTable:
    Type: AWS::Serverless::SimpleTable
  CreateOrderFunction:
    Type: AWS::Serverless::Function
    Properties:
      CodeUri: src/create_order/
      Handler: app.handler
      AutoPublishAlias: live
      Policies:
        - DynamoDBCrudPolicy:
            TableName: !Ref OrdersTable
      Events:
        Create:
          Type: Api
          Properties:
            Path: /orders
            Method: post
Outputs:
  ApiUrl:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/orders"
```

Los pasos de compilación y despliegue, ejecutados por el pipeline y no desde un portátil:

```bash
sam build --use-container          # dependencies built in a Lambda-like container
sam deploy --stack-name orders-dev \
  --parameter-overrides Stage=dev \
  --resolve-s3 --capabilities CAPABILITY_IAM --no-confirm-changeset
```

`sam build` escribe las funciones compiladas en `.aws-sam/build`. `sam deploy` sube el zip de cada función a un bucket de S3 con un hash del contenido en la clave, reescribe `CodeUri` con esa ubicación de S3 y despliega la pila. La misma salida compilada se despliega en pruebas y en producción con `Stage=test` y `Stage=prod`. `AutoPublishAlias: live` publica una nueva versión de Lambda en cada cambio y apunta el alias `live` a ella, algo que las lecciones posteriores usan para el desplazamiento de tráfico.

Para la función de informes, que necesita una biblioteca de datos grande, el equipo usa una imagen de contenedor:

```bash
aws ecr create-repository --repository-name orders-report \
  --image-tag-mutability IMMUTABLE --image-scanning-configuration scanOnPush=true
docker build -t orders-report:1.4.2 .
docker tag orders-report:1.4.2 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/orders-report:1.4.2
```

En la plantilla de SAM, esa función usa `PackageType: Image` con un `ImageUri` que apunta a la etiqueta inmutable.

:::predict ¿Para qué sirve `sam package` (o subir artefactos a S3) antes de desplegar un stack de CloudFormation?
Sube el código local a S3 y reescribe la plantilla con esas URI para que CloudFormation despliegue de forma repetible.
:::

:::warning Evitar codificar IDs de cuenta o rutas locales en plantillas
- **Recompilar el artefacto para cada entorno.** Prueba una compilación y despliega otra. Compile una vez y promueva el mismo artefacto.
- **Dependencias nativas compiladas en la plataforma equivocada.** Usa `sam build --use-container` o compila en la misma arquitectura que la función (`arm64` o `x86_64`).
- **Valores de entorno fijos en el código.** Usa parámetros, variables de entorno definidas en la plantilla o Parameter Store.
- **Desplegar imágenes `latest`.** Pierde la trazabilidad de lo que se ejecuta y las reversiones se convierten en suposiciones. Use etiquetas inmutables o digests.
- **Olvidar `CAPABILITY_IAM` o `CAPABILITY_NAMED_IAM`.** Una plantilla que crea roles de IAM no se despliega sin esa confirmación.
- **Capas en funciones de imagen de contenedor.** No son compatibles. Ponga los archivos en la imagen.
:::

:::exam-lens Secuenciar correctamente sam build, package y deploy
- Elija entre un paquete zip, una capa y una imagen de contenedor para una función de Lambda.
- Lea y escriba plantillas de SAM y de CloudFormation: parámetros, salidas, `Ref`, `Fn::GetAtt`, `Fn::Sub` y exportaciones.
- Sabe qué hacen `sam build`, `sam package` y `sam deploy` y dónde se almacenan los artefactos.
- Mantenga la configuración específica de cada entorno fuera del artefacto.
- Use los ajustes de ECR (etiquetas inmutables, análisis, ciclo de vida) para gestionar artefactos de contenedor.

Puntos clave:

- Un artefacto se compila una vez, se versiona, es inmutable y se promueve entre entornos.
- Lambda acepta paquetes zip (con capas opcionales) o imágenes de contenedor desde ECR.
- Las plantillas de CloudFormation declaran recursos; los parámetros, las condiciones y las salidas las hacen reutilizables.
- SAM simplifica las plantillas sin servidor, y la CLI de SAM las compila, empaqueta y despliega.
- Los ajustes del entorno vienen de parámetros, variables, Parameter Store, alias y etapas, no del código.
- Las etiquetas inmutables y el análisis de ECR hacen que los artefactos de contenedor sean trazables y más seguros.
:::
