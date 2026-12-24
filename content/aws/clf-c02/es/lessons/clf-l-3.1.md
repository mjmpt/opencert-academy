---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: es
title: "Formas de desplegar y operar en AWS: consola, CLI, SDK, CloudFormation y conectividad"
summary: "Cómo acceden las personas y los programas a AWS, por qué la infraestructura como código supera a los clics puntuales, los modelos de despliegue en la nube, híbrido y en instalaciones propias, y las opciones para conectar una sede con AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Prioridades del sprint: compilaciones repetibles y conectividad de almacenes
Una empresa de logística construyó su primer entorno de AWS a mano en la consola; seis meses después, nadie sabe por qué existe una tercera subred, y reconstruir el entorno de pruebas tardó dos semanas. Al mismo tiempo, los almacenes necesitan un enlace privado y estable con el sistema de inventario en AWS porque las caídas del internet público interrumpen las horas pico de preparación de pedidos. Resolver ambos tickets requiere **infraestructura como código (AWS CloudFormation)** y elegir con claridad entre **AWS Site-to-Site VPN** y **AWS Direct Connect**.
:::

## Formas de interactuar con las API de AWS

La consola, la CLI y los SDK envían solicitudes autenticadas a las API de AWS. La autorización depende del principal activo y de la acción de la API. Un flujo de trabajo en la consola puede llamar a varias API en nombre del operador. CloudFormation también puede usar un rol de servicio configurado cuando opera sobre los recursos de una pila.

| Herramienta de acceso | Interfaz | Caso de uso ideal |
|---|---|---|
| **AWS Management Console** | Interfaz gráfica en navegador (más **AWS Console Mobile App** para revisiones de guardia) | Aprendizaje, exploración, paneles de control, inspecciones visuales puntuales |
| **AWS CLI** y **AWS CloudShell** | Herramienta de línea de comandos (`aws ...`); **CloudShell** se ejecuta preautenticada en el navegador sin instalación local | Scripts de administración repetibles y tareas rápidas de terminal |
| **AWS SDKs** | Bibliotecas por lenguaje (Python, Java, JS, Go, .NET) | Llamar a servicios de AWS directamente desde el código de la aplicación |
| **AWS CloudFormation** y **AWS CDK** | **Plantillas** declarativas en YAML/JSON desplegadas como **pilas** (con **Change Sets** para previsualizar actualizaciones); **CDK** genera plantillas con lenguajes de programación habituales | **Infraestructura como código (IaC)** repetible y bajo control de versiones para pruebas y producción |

Prefiera la consola para **operaciones puntuales**, y use scripts de CLI, **AWS Systems Manager** o **CloudFormation** para **procesos repetibles**, de modo que los entornos sigan siendo idénticos y auditables.

## Leer la identidad y un inventario acotado en AWS CloudShell

AWS CloudShell es un shell administrado en el navegador que se inicia desde la AWS Management Console autenticada. Reenvía las credenciales de la sesión de la consola a la AWS CLI, por lo que el operador no copia claves de larga duración en la terminal. El entorno de CloudShell depende de la Región: al seleccionar una Región se inicia un entorno de shell en esa Región, y la variable de entorno `AWS_REGION` establece el valor predeterminado de la CLI. La opción `--region` a nivel de comando anula ese valor predeterminado para ese comando. El selector de la consola y una anulación explícita de la CLI son controles de contexto relacionados, pero no demuestran que el rol activo pueda acceder a la cuenta prevista.

La solicitud del operador es deliberadamente de solo lectura. Primero use STS para identificar la cuenta y el principal; el fixture esperado corresponde a la cuenta `111122223333` y al rol asumido `TrainingReadOnly`. Si alguno difiere, deténgase. No pruebe otro perfil, Región o rol para forzar una coincidencia. Solo después de superar la comprobación de identidad, use EC2 `describe-instances` con la Región explícita `eu-west-1` y el filtro de etiqueta `Environment=training`. JMESPath reduce las reservas devueltas al ID de instancia, el estado y la zona de disponibilidad. El único resultado del fixture local está detenido en `eu-west-1a`. Que esté detenido no significa que sea gratuito: el almacenamiento EBS conectado y otros recursos retenidos pueden seguir generando cargos, mientras que los cargos por cómputo de la instancia suelen detenerse en una instancia detenida común. La consulta demuestra únicamente los campos devueltos por esta respuesta.

Un atajo inseguro habitual consiste en quitar el filtro tras una respuesta vacía. En el fixture, cambiar la etiqueta solicitada a `production` devuelve intencionadamente `[]`; la respuesta correcta es informar que no existe ningún registro de entrenamiento coincidente, no ampliar la lectura. Una Región incorrecta tampoco devuelve ninguna muestra coincidente. La insignia del entorno indica que se trata de una simulación local. No crea una conexión con AWS ni demuestra que los permisos de un usuario real sean suficientes. En una cuenta de entrenamiento real, use un rol aprobado de solo lectura y el límite de cuenta exigido.

El almacenamiento doméstico de CloudShell es específico de cada Región y tiene capacidad limitada; el mismo directorio personal no sigue al usuario hacia otra Región. Las ubicaciones temporales se reciclan cuando termina una sesión. Guarde los archivos que deban persistir en el directorio personal admitido, evite tratar los archivos temporales como evidencia duradera y nunca almacene credenciales en la salida de la lección. La disponibilidad de CloudShell tampoco sustituye el control de acceso de la cuenta. AWS autoriza cada solicitud de API mediante el principal actual y sus políticas. Una llamada de identidad correcta no demuestra que la acción posterior de EC2 esté autorizada. Si la llamada de inventario se deniega, conserve el error y pida al propietario del sandbox que revise el rol; no escale permisos como parte de un ejercicio de fundamentos.

El ejercicio refleja el objetivo de selección de interfaces del examen: la consola sirve para la exploración visual, CloudShell para una CLI interactiva sin instalación local, una CLI local para administración por scripts, los SDK para código de aplicación y CloudFormation para la gestión declarativa y repetible de recursos. No pide al estudiante que modifique infraestructura.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "Inspeccionar una cuenta de entrenamiento de solo lectura en AWS CloudShell",
  "prompt": "Confirme primero la cuenta de entrenamiento y el rol. Solo entonces inspeccione las instancias con etiqueta training en eu-west-1. Deténgase si la identidad es inesperada.",
  "trademark": "Fixture local ilustrativo de AWS CLI basado en la documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "Comprobación de solo lectura en AWS CloudShell",
  "envBadge": "Fixture local de AWS CLI",
  "welcome": "Sandbox de entrenamiento: cuenta esperada 111122223333 y rol TrainingReadOnly. El fixture se ejecuta localmente y no envía solicitudes a AWS.",
  "helpText": "La tarea 1 es la identidad. La tarea 2 es el inventario y devuelve su salida de fixture solo cuando el comando acotado exacto es correcto. El comando con etiqueta production es una comprobación negativa opcional, no una tarea obligatoria.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Tarea 1: ejecute la consulta exacta de identidad. Confirme que la cuenta es 111122223333 y que el ARN contiene assumed-role/TrainingReadOnly/. Deténgase si alguna comprobación falla.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "La identidad coincide con la cuenta de entrenamiento y el rol de solo lectura. La tarea de inventario ya está disponible.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "Ejecute y verifique la comprobación de identidad de STS antes de solicitar cualquier inventario de EC2."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Mantenga la consulta exacta de Account y Arn y la salida JSON para poder comprobar ambos campos de identidad."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Tarea 2: tras confirmar la identidad, enumere solo las instancias con etiqueta training en eu-west-1 y devuelva los tres campos solicitados.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "La lectura acotada exacta devolvió una instancia de entrenamiento detenida en eu-west-1a. Las operaciones describe leen el estado; no inician ni modifican una instancia.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "Este ticket está limitado a eu-west-1. La respuesta vacía de eu-west-2 es una comprobación negativa intencionada, no la finalización de la tarea."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "Esta comprobación negativa opcional con etiqueta production devuelve una lista vacía. No es obligatoria para la tarea de inventario de entrenamiento."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "Mantenga la Región exacta, el filtro Environment=training, la consulta de tres campos y la salida JSON de la pista de la tarea."
        }
      ]
    }
  ]
}
```

## Laboratorio interactivo: complete una plantilla declarativa YAML de CloudFormation

Este ejercicio adapta el [ejemplo oficial de subred IPv4 de CloudFormation](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). La muestra del proveedor presenta una subred que hace referencia a una VPC definida en otra parte de la plantilla. Aquí el equipo de red controla ambos recursos en un solo archivo y usa otro rango de direcciones y otra zona de disponibilidad.

Complete `network.yaml` enlazando `AppSubnetA` al ID lógico `Vpc` y eligiendo `10.20.1.0/24` dentro del rango `10.20.0.0/16` de la VPC. Mantenga las propiedades de la subred indentadas debajo de `AppSubnetA`. Seleccionar `eu-west-1a` ubica esta subred en una zona de disponibilidad de `eu-west-1`. Esta página comprueba los valores del ejemplo de forma local. El ejercicio no requiere una cuenta de AWS y no envía solicitudes de despliegue.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Completar y validar una VPC y una subred en CloudFormation",
  "prompt": "Complete network.yaml para que Resources contenga un recurso Vpc y un recurso AppSubnetA. La subred debe usar Type AWS::EC2::Subnet, un bloque Properties, VpcId: !Ref Vpc, CidrBlock 10.20.1.0/24 y AvailabilityZone eu-west-1a. No use comentarios como sustitutos de las propiedades YAML.",
  "trademark": "Ejercicio simulado de infraestructura como código con AWS CloudFormation. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Dentro de Resources > AppSubnetA, use Type: AWS::EC2::Subnet e indente Properties con VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24 y AvailabilityZone: eu-west-1a.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplace todos los marcadores de posición en el mapeo YAML real."
    }
  ],
  "tests": [
    {
      "name": "Declara AppSubnetA como una subred EC2 bajo Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA es un mapeo de recurso real con el tipo de recurso requerido.",
      "failMsg": "Coloque AppSubnetA bajo Resources y establezca su Type en AWS::EC2::Subnet."
    },
    {
      "name": "Declara Vpc como una VPC EC2 con el CIDR requerido",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "El recurso Vpc declarado tiene el tipo y el rango principal esperados.",
      "failMsg": "Bajo Resources, declare Vpc como AWS::EC2::VPC con CidrBlock 10.20.0.0/16 antes de hacer referencia a ella."
    },
    {
      "name": "Coloca las propiedades requeridas dentro de Properties de AppSubnetA",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "Los tres valores están anidados bajo el mapeo Properties de la subred.",
      "failMsg": "Mantenga los tres valores indentados bajo AppSubnetA > Properties, con la estructura solicitada."
    },
    {
      "name": "Hace referencia a la VPC declarada en lugar de copiar un ID físico",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref conecta la subred con el ID lógico de la VPC y declara una dependencia.",
      "failMsg": "Use VpcId: !Ref Vpc dentro del mapeo Properties real."
    },
    {
      "name": "Usa el CIDR de subred solicitado dentro del rango de la VPC",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 está dentro del rango VPC 10.20.0.0/16 declarado.",
      "failMsg": "Establezca la propiedad real CidrBlock en 10.20.1.0/24."
    },
    {
      "name": "Fija la subred de ejemplo en eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "El ejemplo de entrenamiento está ubicado explícitamente en eu-west-1a.",
      "failMsg": "Establezca la propiedad real AvailabilityZone en eu-west-1a."
    }
  ]
}
```

### Validación local y referencia comprobada

Antes de subir una plantilla, un linter local puede detectar errores de esquema que el editor de texto no ve. La guía oficial de `cfn-lint` describe comprobaciones frente a los esquemas de proveedores de recursos de CloudFormation y reglas adicionales, y deja claro que la validación local no es un despliegue. En el sandbox usado para verificar esta lección, `cfn-lint` 1.64.0 acepta la referencia válida siguiente con un único aviso W3010: el caso de entrenamiento nombra `eu-west-1a` explícitamente para enseñar la propiedad de AZ, mientras que una plantilla de producción puede preferir un diseño independiente de la AZ. Ese aviso es esperado en este ejemplo fijo y no un fallo de sintaxis.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Un documento YAML válido en sintaxis puede seguir siendo una plantilla de CloudFormation inválida. `VpcId` pertenece a `AppSubnetA.Properties`; la referencia a la VPC debe nombrar el ID lógico exacto; y el CIDR de la subred debe caber dentro del CIDR de la VPC sin solaparse con otra subred. Un comentario que empieza por `#` no es una propiedad, y una línea aparentemente correcta con el nivel de indentación equivocado no forma parte del recurso de subred. El laboratorio comprueba esas relaciones estructurales en lugar de buscar únicamente palabras. La referencia no incluye una tabla de rutas, una puerta de enlace de internet ni una ruta pública, así que describe solo la asignación de direcciones de la subred, no la accesibilidad desde internet.

Tras la validación local, use un conjunto de cambios (change set) para inspeccionar el impacto propuesto antes de ejecutarlo. Una ejecución correcta de `cfn-lint` no comprueba permisos de cuenta, cuotas, disponibilidad real del servicio ni la seguridad de reemplazar un recurso existente. Revise la cuenta y la Región de destino, el nombre de la pila y las adiciones, reemplazos y eliminaciones propuestas. Si un reemplazo afecta a una subred en uso, deténgase y planifique una migración. Si el recurso falla durante el despliegue, lea los eventos de la pila y conserve la plantilla como fuente de verdad; modificar el recurso a mano sin conciliar la IaC hace que las revisiones posteriores y los despliegues repetidos sean poco fiables.

## Valide la plantilla y luego revise un conjunto de cambios antes de aplicarlo

En una cuenta de pruebas de AWS autorizada, adapte el [ejemplo de deploy de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) para previsualizar la pila de inventario. La opción `--no-execute-changeset` crea un conjunto de cambios y se detiene antes de aplicar los recursos. El conjunto de cambios informado se puede revisar en la pestaña Change sets de la pila. Compruebe primero la cuenta, la Región y el nombre de la pila. Un conjunto de cambios sobre una pila existente puede incluir reemplazos o eliminaciones además de adiciones.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

La pila agrupa los recursos relacionados. `Vpc` y `AppSubnetA` son ID lógicos dentro de la plantilla. `!Ref Vpc` se resuelve al ID real de la VPC en la cuenta de destino. Puede reutilizar la plantilla en otra cuenta sin copiar un ID físico de VPC del primer despliegue. CloudFormation usa la referencia para determinar que la VPC debe existir antes de crear la subred. Esa dependencia evita que el operador tenga que coordinar el orden de creación a mano.

Compruebe el conjunto de cambios para verificar la VPC y la subred previstas. Si la vista previa identifica el reemplazo de una subred existente, inspeccione qué usa esa subred y programe una ventana de migración antes de aplicarlo. Incluso cuando un conjunto de cambios parece correcto, el despliegue puede fallar por cuotas o permisos. Siga los eventos de la pila para identificar qué recurso falló y la respuesta del servicio. Registre los cambios manuales de emergencia y concilie la plantilla después para que el próximo despliegue coincida con el estado previsto.

## Modelos de despliegue y opciones de conectividad híbrida

Mantenga los **modelos de despliegue** (**nube**, **híbrido**, **en instalaciones propias / nube privada**) separados de los **modelos de servicio** (IaaS, PaaS, SaaS):
- **Nube**: todos los componentes de la aplicación se ejecutan de forma nativa en AWS.
- **Híbrido**: conecta sistemas existentes en instalaciones propias (como almacenes) con cargas de trabajo en AWS.
- **En instalaciones propias (nube privada)**: recursos desplegados dentro de su propio centro de datos mediante virtualización y herramientas de gestión de recursos.

| Opción de conectividad híbrida | Ruta y cifrado | Velocidad de despliegue | Escenario ideal |
|---|---|---|---|
| **AWS Site-to-Site VPN** | Túnel **IPsec** cifrado sobre internet público (configuración habitual) | Depende de la preparación de la puerta de enlace del cliente | Conexión rápida de sedes, menor costo o **ruta de respaldo** para Direct Connect |
| **AWS Direct Connect** | Conectividad dedicada hacia una ubicación de AWS Direct Connect, con opciones de cifrado independientes | Depende del aprovisionamiento del circuito | Ancho de banda y latencia constantes y predecibles para tráfico intenso de almacén o centro de datos |
| **AWS Client VPN** | VPN administrada para portátiles individuales | Rápida | Empleados remotos que se conectan de forma segura a recursos privados de la VPC |

El equipo de logística puede probar primero una **Site-to-Site VPN** si la puerta de enlace existente del almacén la admite. Una VPN sigue necesitando una ruta de red subyacente. Si el único enlace ISP del almacén cae, la VPN que usa ese enlace también cae. Para mejorar la resiliencia, el equipo de red debe revisar la última milla y el equipamiento además del lado de AWS de la conexión. Para el personal individual que trabaja en remoto, el requisito es distinto. **AWS Client VPN** puede conectar a los usuarios en lugar de unir toda la red del almacén.

Antes de pedir **Direct Connect**, identifique la ubicación de entrega, el circuito elegible, la cuenta y las redes que deben ser accesibles. Evalúe la VPN existente como ruta de respaldo. Cuando ambas rutas estén en servicio, pruebe la conmutación por error en una ventana de cambios programada y confirme que los clientes de inventario siguen alcanzando su aplicación. Verifique tanto la ruta de retorno como la de ida desde el almacén. Una conectividad que supera una prueba de enrutador puede seguir dejando inutilizable la aplicación si el tráfico de vuelta sigue otra ruta o un cortafuegos bloquea el puerto de la aplicación.

:::predict Prevé antes de comprobar: un almacén necesita conectividad privada con AWS **en un plazo de 48 horas**, y también necesita ancho de banda garantizado fuera de internet dentro de seis meses. ¿Qué ruta de conectividad debe entrar en funcionamiento esta semana y cuál debe pedirse para dentro de seis meses?
Despliegue **AWS Site-to-Site VPN** esta semana (IPsec cifrado sobre internet se configura con rapidez) y pida **AWS Direct Connect** para dentro de seis meses (requiere aprovisionar un circuito físico privado dedicado), manteniendo la VPN como ruta de respaldo.
:::

:::warning Trampas comunes de despliegue y conectividad
- **Pensar que AWS Direct Connect cifra el tráfico por defecto**: Direct Connect es un circuito privado dedicado fuera de internet público, no cifrado automáticamente; agregue VPN o MACsec sobre él cuando necesite cifrado.
- **Mezclar modelos de despliegue con modelos de servicio**: nube, híbrido y en instalaciones propias son **modelos de despliegue**; IaaS, PaaS y SaaS son **modelos de servicio**.
- **Pasar por alto la retención de recursos al eliminar una pila**. Revise cualquier `DeletionPolicy` y las restricciones propias de cada servicio antes de tratar la eliminación como un plan de limpieza.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.1)
- Relacione los métodos de acceso: **Console** (visual puntual), **CLI/CloudShell** (scripts de terminal), **SDKs** (código de aplicación) y **CloudFormation/CDK** (plantillas, pilas y conjuntos de cambios de IaC repetible).
- Separe los tres **modelos de despliegue**: **nube**, **híbrido** y **en instalaciones propias (nube privada)**.
- Contraste **AWS Site-to-Site VPN** (IPsec rápido sobre internet), **AWS Direct Connect** (circuito privado dedicado, latencia constante, mayor plazo) y **AWS Client VPN** (portátiles remotos individuales).
:::
