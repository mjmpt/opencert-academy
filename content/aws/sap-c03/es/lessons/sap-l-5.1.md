---
id: sap-l-5.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.1
lang: es
title: 'Diseño de infraestructura como código: plantillas, módulos y patrones reutilizables'
summary: Las plantillas son la fuente auditable de verdad. Los parámetros llevan la variación de entorno; los módulos llevan la reutilización.
  Los conjuntos de cambios previsualizan el impacto antes de ejecutar. La detección de deriva vuelve visibles los cambios manuales. Los secretos
  pertenecen a un almacén de secretos, no a plantillas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
- url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
  title: What is the AWS CDK (AWS)
  checked: 2026-12-10
  expect:
  - aws cdk
  - cloud development kit
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts (AWS)
  checked: 2026-12-10
  expect:
  - stacksets
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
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
La ingeniería construye cada entorno a mano en la consola. Producción se parcheó en sitio durante un incidente, staging difiere de producción en formas no documentadas, y una cuenta nueva tarda seis semanas de tickets en llegar a un estado conocido. Usted necesita un diseño de infraestructura como código con plantillas revisadas, entornos parametrizados y módulos reutilizables que vuelvan reproducibles los entornos.
:::

## Lo que necesita saber

### Plantillas como fuente de verdad

Infrastructure as code describe recursos de AWS en plantillas declarativas que un servicio como CloudFormation aprovisiona en orden de dependencias. Una plantilla declara recursos, parámetros, asignaciones, condiciones y salidas, y CloudFormation crea una pila cuyos recursos se siguen como una unidad. La deriva desde la plantilla es detectable y corregible, lo que resuelve el problema del parcheo en producción volviendo los cambios manuales defectos visibles en lugar de conocimiento tribal. Las plantillas pertenecen al control de versiones con revisión, validación automática y canalizaciones de despliegue, para que el cambio de infraestructura reciba la misma disciplina que el cambio de aplicación. La creación en consola sigue siendo útil para aprender, pero los entornos de producción solo en consola no pueden auditarse ni reconstruirse con fiabilidad.

La parametrización separa la variación de entorno de la lógica de recursos. Una plantilla con parámetros para rangos CIDR, tamaños de instancia, etiquetas de cumplimiento y nombre de entorno aprovisiona desarrollo, staging y producción de forma distinta sin bifurcar plantillas. Las condiciones despliegan recursos opcionales por entorno, las asignaciones guardan valores regionales como identificadores AMI que deben permanecer correctos por cuenta y Region. Las salidas exportan valores compartidos como identificadores VPC para pilas consumidoras. Los valores sensibles nunca son parámetros planos guardados en control de versiones; referencian Secrets Manager o cadenas seguras de SSM Parameter Store. El examen espera plantillas revisadas, parametrizadas y gestionadas en deriva, no una captura de clics en consola convertida a archivo una vez.

Las pruebas de plantillas separan la práctica duradera de IaC de lanzar archivos por encima del muro. El linting captura sintaxis y configuraciones erróneas comunes, el escaneo de políticas captura defectos de seguridad, y las previsualizaciones de plan o conjunto de cambios en una cuenta sandbox capturan sorpresas de dependencias y sustitución antes de producción. Las pruebas estilo unitarias para constructos CDK y las pruebas de contrato de módulo para Terraform o pilas anidadas protegen patrones reutilizables cuando los equipos los refactorizan, porque un cambio en un módulo de red que rompe salidas de subred rompe cada pila de aplicación consumidora en el despliegue. La validación de parámetros pertenece a la misma puerta, para que un CIDR o nombre de entorno inválido falle en la validación de canalización en lugar de a mitad de creación de pila con recursos parciales. La documentación generada desde plantillas, incluidas descripciones de parámetros y contratos de salida, mantiene alineadas a consumidoras sin conocimiento tribal. Los metadatos de propiedad en cada plantilla, como equipo, servicio y etiquetas de asignación de costes aplicadas por defecto, vuelven accionables deriva e informes de coste desde el primer día. Las organizaciones que invierten en estas puertas de canalización descubren que la velocidad de cambio de infraestructura sube en lugar de bajar, porque las personas revisoras confían en previsualizaciones y pruebas, y las operaciones de pilas de producción se vuelven despliegues rutinarios en lugar de riesgos negociados. El examen espera que las respuestas de IaC incluyan esta capa de pruebas y validación junto a la autoría de plantillas.

### Modularidad y composición de pilas

Las plantillas grandes se vuelven inmantenibles como archivos únicos, así que el diseño compone pilas por capa: red, servicios compartidos, datos, niveles de aplicación y observabilidad. Las pilas anidadas y CloudFormation StackSets despliegan la misma plantilla entre cuentas y Regions desde una cuenta central, que es como una organización estandariza landing zones y líneas base de carga. AWS Cloud Development Kit permite a los equipos definir infraestructura en lenguajes de programación familiares y sintetiza a plantillas de CloudFormation, añadiendo constructos, pruebas y bibliotecas reutilizables al precio de un paso de síntesis que el equipo debe entender y controlar. Terraform es la alternativa multic nube con su propio modelo de estado y proveedor, y el punto profesional de diseño es herramienta consistente, módulos revisados y disciplina de estado en lugar de lealtad a una herramienta.

El diseño de módulos responde preguntas de reutilización con disciplina. Un módulo VPC es dueño de la división CIDR, niveles de subred, tablas de rutas y ubicación de gateways para que los módulos de aplicación consuman subredes por salida en lugar de redefinir redes. Un módulo de base de datos es dueño del cifrado, copias, Multi AZ y elecciones de grupo de parámetros por clase de entorno. El impacto de cambios se contiene porque una actualización de módulo fluye mediante sus pilas dueñas con conjuntos de cambios y pruebas. Las dependencias circulares entre pilas son un mal olor de diseño resuelto superponiendo salidas en la dirección correcta, normalmente salidas de red consumidas hacia abajo por pilas de aplicación. La deriva de staging del escenario se evita cuando ambos entornos son instancias parametrizadas de las mismas versiones de módulo.

### Barandillas en código

El código por sí solo no vuelve segura la infraestructura, así que el diseño IaC empareja plantillas con política. Las plantillas de CloudFormation se validan en canalizaciones, las comprobaciones estilo cfn-lint y escáneres de seguridad como Checkov o equivalentes tfsec para otras herramientas capturan buckets públicos y volúmenes sin cifrar antes del despliegue, y las SCP más reglas de Config aportan el respaldo en tiempo de ejecución cuando un error de plantilla llega a una cuenta. Los conjuntos de cambios previsualizan actualizaciones de pila antes de ejecutarlas, que es el equivalente IaC de un ensayo seco de despliegue. Las políticas de pila pueden proteger recursos críticos de eliminación o actualización accidental durante operaciones de pila.

La propiedad y el ciclo de vida completan el patrón. Cada pila tiene una persona responsable, una canalización, una cadencia de revisión de deriva y un procedimiento de eliminación que respeta la retención de datos y pilas dependientes. La retirada también es un cambio de plantilla, con snapshots y exportaciones tratados deliberadamente. Los estándares de nombres y etiquetas viven en las plantillas y políticas de etiquetas para que la asignación de costes de la lección del dominio 3 sobreviva a las reconstrucciones. La respuesta profesional de IaC es por tanto una base de código revisada, modular y comprobada por políticas con canalizaciones y corrección de deriva, donde los entornos se regeneran en lugar de recordarse.

## Cómo funciona en la práctica

Divida el entorno en pilas por capas con parámetros por entorno y despliegue mediante StackSets para cuentas. El bloque de comandos crea una pila desde la plantilla de red con parámetros de entorno.

```bash
aws cloudformation create-stack --stack-name prod-network --template-body file://network.yaml --parameters ParameterKey=Environment,ParameterValue=prod ParameterKey=VpcCidr,ParameterValue=10.40.0.0/16 --capabilities CAPABILITY_NAMED_IAM --region us-east-1
```

Paso 1: someta los recursos existentes de producción a control por plantillas importándolos o reconstruyéndolos en una ventana de mantenimiento, y registre cada cambio manual hallado durante la importación como un defecto para evitar su recurrencia.

Paso 2: factorice plantillas en pilas de red, datos, aplicación y observabilidad con salidas explícitas y parámetros por entorno. Retire secretos de los parámetros y referencie en su lugar el almacén de secretos.

Paso 3: despliegue pilas mediante canalizaciones con validación, escaneo de seguridad y revisión de conjuntos de cambios. Use StackSets para desplegar pilas de línea base a cuentas nuevas desde la cuenta central.

Paso 4: active la detección de deriva en una programación, alarme ante deriva, y corrija la deriva mediante cambio de plantilla o importación planeada, nunca aceptando ediciones en consola como la nueva verdad.

### Comparación

| Elemento IaC | Propósito de diseño | Fallo que evita |
| --- | --- | --- |
| Plantillas parametrizadas | Un diseño, muchos entornos | Plantillas bifurcadas que derivan entre sí |
| Pilas por capas con salidas | Cambio contenido y dependencias claras | Pilas circulares y ediciones accidentales entre capas |
| StackSets entre cuentas | Landing zone y líneas base estándar | Cuentas construidas a mano con ajustes inconsistentes |
| Conjuntos de cambios y escaneo | Previsualización y comprobación de política antes de aplicar | Actualizaciones destructivas sorpresa a producción |
| Detección programada de deriva | Las ediciones en consola se vuelven defectos visibles | Producción parcheada en sitio y olvidada |

:::predict Un cambio revisado de plantilla propone una configuración de almacenamiento público e incluye una contraseña de base de datos como valor predeterminado de un parámetro. ¿Qué debería exigir la persona revisora antes de aprobar el cambio de infraestructura?
Rechace la exposición pública salvo que un requisito aprobado la justifique y elimine la contraseña de la plantilla. Guarde el secreto en un almacén de secretos administrado y conceda a la función de implementación o de carga de trabajo solo el acceso que necesita. Revise el conjunto de cambios para conocer el impacto real en los recursos, valide la plantilla y las comprobaciones de políticas, y luego promueva el mismo artefacto revisado por los entornos. Los parámetros deben expresar variaciones ambientales que no sean secretas. La plantilla y su historial de cambios siguen siendo la fuente de verdad auditable.
:::

:::warning Errores comunes
- Construir producción en la consola y documentarla después de memoria.
- Bifurcar una plantilla por entorno hasta que staging y producción codifiquen sistemas distintos.
- Guardar contraseñas de bases de datos como parámetros planos de plantilla en control de versiones.
- Aplicar actualizaciones de pila sin conjuntos de cambios en recursos de producción con estado.
- Aceptar la deriva como normal en lugar de corregirla mediante la plantilla.
:::

:::exam-lens Enfoque del examen
- Defina infraestructura en plantillas revisadas y parametrizadas bajo control de versiones.
- Componga pilas por capa con salidas que fluyen a pilas consumidoras.
- Despliegue líneas base entre cuentas y Regions con StackSets.
- Valide, escanee y previsualice cambios con conjuntos de cambios antes de aplicar.
- Detecte y corrija deriva en una programación.
:::

## Resumen

- Las plantillas son la fuente auditable de verdad.
- Los parámetros llevan la variación de entorno; los módulos llevan la reutilización.
- Los conjuntos de cambios previsualizan el impacto antes de ejecutar.
- La detección de deriva vuelve visibles los cambios manuales.
- Los secretos pertenecen a un almacén de secretos, no a plantillas.
