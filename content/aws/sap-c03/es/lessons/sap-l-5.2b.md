---
id: sap-l-5.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.2
lang: es
title: 'Canalizaciones DevSecOps: escaneo, firma, puertas de política y tratamiento de secretos'
summary: La etapa accionable más temprana es dueña de cada comprobación. Un secreto subido en un commit se rota, no solo se retira del último
  commit. Los registros privados y la firma protegen las entradas de construcción. Las barandillas en tiempo de ejecución respaldan las puertas
  de canalización, no las sustituyen. Las excepciones necesitan responsables y fechas de caducidad.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/welcome.html
  title: AWS CodeBuild (AWS)
  checked: 2026-12-10
  expect:
  - codebuild
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
  title: What is AWS CodePipeline (AWS)
  checked: 2026-12-10
  expect:
  - codepipeline
- url: https://docs.aws.amazon.com/codeartifact/latest/ug/welcome.html
  title: AWS CodeArtifact (AWS)
  checked: 2026-12-10
  expect:
  - codeartifact
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
  title: What is AWS Secrets Manager (AWS)
  checked: 2026-12-10
  expect:
  - secrets manager
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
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
Una canalización despliega en minutos pero no escanea nada. Una biblioteca vulnerable llegó a producción, una persona desarrolladora subió una clave API en un commit que la canalización envió fielmente, y una plantilla de infraestructura abrió el almacenamiento a internet hasta que una regla de Config lo notó semanas después. Usted necesita controles DevSecOps colocados en la canalización donde detienen defectos, con barandillas en tiempo de ejecución como respaldo en lugar de primera línea.
:::

## Lo que necesita saber

### Escaneo de seguridad en tiempo de construcción

DevSecOps inserta comprobaciones automáticas de seguridad en etapas de construcción y despliegue para que los hallazgos bloqueen la promoción antes de la exposición. El análisis de composición de software halla dependencias vulnerables en salidas de construcción, el análisis estático halla fallos de código en origen y plantillas, el escaneo de secretos busca credenciales filtradas en commits y artefactos, y el escaneo de imágenes de contenedor halla vulnerabilidades de sistema operativo y bibliotecas en imágenes antes del despliegue. Amazon Inspector puede escanear imágenes de contenedor en ECR, las políticas de CodeArtifact controlan el origen de dependencias, y los escáneres de terceros se integran como acciones de construcción. Los hallazgos se clasifican por gravedad y corrección posible, con umbrales de bloqueo que equilibran seguridad frente a flujo de canalización y procesos de excepción con caducidad para riesgos aceptados.

La ubicación del escaneo sigue el origen del defecto. Las vulnerabilidades de dependencias pertenecen a comprobaciones en etapa de construcción contra el artefacto que se enviará. Los fallos de plantillas de infraestructura pertenecen a la validación de canalización antes de que StackSets o CloudFormation los apliquen, respaldados por SCP y reglas de Config en tiempo de ejecución. Los hallazgos en tiempo de ejecución de Inspector, GuardDuty y Security Hub retroalimentan como señales de calidad de canalización para la siguiente liberación. Un escaneo que corre solo en un informe mensual es arqueología detectiva, mientras un escaneo que somete la promoción a puertas es un control. El examen espera que las personas candidatas coloquen cada comprobación en la etapa más temprana que puede actuar sobre ella.

La gestión de excepciones decide si las puertas DevSecOps permanecen como controles o se vuelven obstáculos que los equipos eluden. Cada promoción bloqueada con una gravedad por debajo del umbral de envío necesita el mismo tratamiento: una persona responsable, un ticket de remediación, una fecha de caducidad y una justificación de negocio registrada, revisados semanalmente para que las excepciones no se fosilicen en aceptación permanente de riesgo. El ajuste de escáneres sigue disciplina similar, porque una regla que se dispara constantemente sobre patrones aceptados entrena a la ingeniería a dispensar hallazgos en masa. La supresión de línea base para el entorno existente, aplicada una vez con aprobación del equipo de seguridad, permite que las puertas se centren en defectos nuevos que llegan por la canalización, que es donde se concentra el valor de prevención. Las métricas sobre promociones bloqueadas, envejecimiento de excepciones y tiempo de remediación de vulnerabilidades críticas muestran a la dirección si la canalización mejora la postura o solo genera teatro. Los controles de cadena de suministro también necesitan ensayo, como un simulacro de compromiso de dependencia que revoca una versión de paquete, rota credenciales expuestas y reconstruye artefactos desde el registro privado. La madurez DevSecOps se mide por tanto en higiene de excepciones y evidencia de simulacros, no en logos de escáneres en un diagrama de canalización.

### Secretos, firma e integridad de la cadena de suministro

El tratamiento de secretos en canalizaciones es un punto frecuente de fallo. Las credenciales para despliegues viven en Secrets Manager o Parameter Store tras roles limitados de canalización, se inyectan en tiempo de ejecución, y nunca entran en origen, logs de construcción ni capas de artefactos. El escaneo de secretos en commits captura la clave API subida en un commit del escenario en el punto más temprano, y la rotación crea la remediación cuando un secreto realmente se filtra. La firma y verificación de artefactos entre etapas prueban que los bits desplegados son los bits construidos, con políticas de repositorio de CodeArtifact y funciones de firma de imágenes fortaleciendo la procedencia para cargas de contenedores.

La integridad de la cadena de suministro se extiende a las dependencias. Los registros privados reflejan paquetes aprobados de origen para que las construcciones no extraigan artefactos arbitrarios de internet en tiempo de despliegue, el fijado de dependencias y los archivos de bloqueo vuelven reproducibles las construcciones, y los registros de procedencia conectan versiones desplegadas con commits y aprobaciones. Los propios roles de canalización se protegen con identidad respaldada por MFA, permisos limitados por etapa y auditoría de CloudTrail, porque la canalización es ahora la ruta más directa a producción. Las credenciales de corta duración desde federación OIDC para sistemas externos de construcción aplican la lección de identidad a la propia canalización.

### Política como código y respaldos en tiempo de ejecución

La política como código expresa reglas de infraestructura y despliegue que las canalizaciones imponen antes de aplicar cambios. Los escáneres de plantillas deniegan ajustes públicos de S3, volúmenes sin cifrar y políticas de IAM demasiado amplias en pull requests. Las SCP aportan el respaldo organizativo que ningún principal de cuenta puede superar, las reglas de Config detectan deriva tras el despliegue, y Security Hub puntúa el resultado. Las puertas de aprobación permanecen para cambios de alto riesgo como apertura de red o migración de datos de producción, con la persona aprobadora viendo resultados de escaneo y previsualizaciones de conjuntos de cambios en lugar de un botón desnudo de despliegue.

La integración con operaciones completa DevSecOps. Los hallazgos de escáneres de producción crean partidas de backlog de canalización en la cola del equipo dueño, el envejecimiento de vulnerabilidades se mide como el envejecimiento de defectos, y los hallazgos repetidos en un módulo de plantilla disparan un rediseño del módulo en lugar de excepciones repetidas. Las métricas cubren cobertura de escaneo, promociones bloqueadas, conteos de excepciones y tiempo medio de remediación de vulnerabilidades críticas. La respuesta profesional es un sistema de controles por capas: las puertas de canalización detienen defectos conocidos, las barandillas en tiempo de ejecución capturan la elusión de políticas, y los hallazgos operativos alimentan la siguiente construcción, en lugar de cualquier compra única de escáner.

## Cómo funciona en la práctica

Añada escaneo y comprobaciones de secretos a la etapa de construcción, someta la promoción a puertas según umbrales de gravedad, y mantenga las SCP como respaldo en tiempo de ejecución. El bloque de comandos ejecuta una forma de proyecto CodeBuild que incluye comandos de prueba y escaneo en su especificación de construcción.

```bash
aws codebuild start-build --project-name orders-build --region us-east-1
aws codeartifact list-packages --domain example-domain --repository orders-deps --region us-east-1
```

Paso 1: añada acciones de escaneo de dependencias, secretos e imágenes a la etapa de construcción con umbrales de gravedad que bloqueen la promoción. Configure repositorios privados de CodeArtifact para dependencias aprobadas y fije versiones en archivos de bloqueo.

Paso 2: retire secretos de canalización del origen y archivos de entorno a Secrets Manager tras roles limitados por etapa, rote cada credencial que alguna vez entró en control de versiones, y active el escaneo de secretos en commits.

Paso 3: añada comprobaciones de políticas de plantillas a pull requests y validación de canalización para que plantillas de almacenamiento público e IAM amplio fallen antes del despliegue, con barandillas de Config y SCP retenidas como respaldo en tiempo de ejecución.

Paso 4: enrute hallazgos de producción de Inspector y Security Hub al backlog del equipo dueño con métricas de envejecimiento, y revise semanalmente conteos de excepciones para que los riesgos aceptados permanezcan explícitos y caducables.

### Comparación

| Punto de control | Captura | Respaldo |
| --- | --- | --- |
| Escaneo de secretos en commits | Claves filtradas en el historial origen | Runbook de rotación y alcance de credenciales en tiempo de ejecución |
| Escaneo de dependencias e imágenes en construcción | Bibliotecas vulnerables en el artefacto enviado | Hallazgos en tiempo de ejecución de Inspector al backlog |
| Comprobaciones de políticas de plantillas | Almacenamiento público e IAM amplio en plantillas | Las SCP evitan excederse, Config detecta deriva |
| Firma de artefactos y registros privados | Entradas de construcción manipuladas o no aprobadas | Limitación de roles de despliegue y auditoría CloudTrail |
| Puertas de aprobación en cambios arriesgados | Impacto en producción no revisado | Previsualización de conjunto de cambios y alarmas de despliegue |

:::predict Un escáner encuentra una credencial de nube en un archivo de compilación confirmado en el repositorio, y la confirmación más reciente elimina la cadena. ¿Qué debe hacer la persona responsable de la canalización antes de dar por resuelto el hallazgo?
Suponga que la credencial pudo quedar expuesta. Revoque o rote la credencial en el servicio emisor, revise las pruebas de uso y traslade la recuperación futura de secretos a un almacén aprobado bajo una función limitada a la etapa. Eliminar la cadena más reciente no borra la confirmación anterior ni invalida la credencial. Registre a la persona responsable del incidente y el vencimiento de cualquier excepción; después añada pronto una barrera de análisis de secretos para impedir que otra credencial entre en el historial. Mantenga en la canalización la firma de artefactos y los controles del registro para conservar la procedencia de la compilación.
:::

:::warning Errores comunes
- Escanear mensualmente tras el despliegue y llamar control al informe.
- Guardar credenciales de despliegue en variables de entorno de construcción visibles en logs.
- Bloquear cada hallazgo de baja gravedad hasta que los equipos eluden la canalización para enviar.
- Aceptar hallazgos de escáneres de plantillas públicas como excepciones sin caducidad.
- Proteger la canalización con un solo rol amplio de administradora para cada etapa.
:::

:::exam-lens Enfoque del examen
- Someta la promoción a puertas según escaneo en tiempo de construcción de código, dependencias, secretos e imágenes.
- Mantenga secretos de canalización en un almacén de secretos bajo roles limitados por etapa.
- Verifique la procedencia de artefactos con firma y registros privados.
- Imponga política de infraestructura como código en revisión, con respaldos de SCP y Config.
- Retroalimente hallazgos en tiempo de ejecución al backlog de canalización con métricas de envejecimiento.
:::

## Resumen

- La etapa accionable más temprana es dueña de cada comprobación.
- Un secreto subido en un commit se rota, no solo se retira del último commit.
- Los registros privados y la firma protegen las entradas de construcción.
- Las barandillas en tiempo de ejecución respaldan las puertas de canalización, no las sustituyen.
- Las excepciones necesitan responsables y fechas de caducidad.
