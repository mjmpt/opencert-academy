---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: es
title: "Diseñar bien en AWS: los seis pilares del Well-Architected Framework"
summary: "Excelencia operativa, seguridad, fiabilidad, eficiencia del rendimiento, optimización de costos y sostenibilidad, los principios de diseño que hay detrás y cómo una revisión Well-Architected convierte los hallazgos en soluciones."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Análisis posterior al incidente de Dental Booking
Una clínica revisa una interrupción de reservas y acuerda mejoras de fiabilidad, seguridad y costo. El equipo quiere documentar riesgos y decisiones sin cambiar recursos durante la revisión de entrenamiento.
:::

## Escenario

Una empresa de software vende a clínicas dentales una aplicación de reservas. El trimestre pasado tuvo dos caídas. La primera vino de un cambio manual en un balanceador de carga, hecho a las 2 a. m. por un ingeniero cansado. La segunda vino de su único servidor de base de datos, que falló sin respaldo, y restaurar la copia de seguridad tardó cinco horas. En el mismo trimestre, la factura mensual de AWS creció un 40 por ciento mientras el tráfico se mantuvo igual. El director de tecnología abre un ticket: "Revise la carga de trabajo de reservas frente al AWS Well-Architected Framework, enumere los hallazgos por pilar y proponga las tres soluciones con más valor".

## Lo que necesita saber
### Qué es el framework

El **AWS Well-Architected Framework** es un conjunto de principios de diseño, preguntas y buenas prácticas para construir y operar cargas de trabajo en la nube. AWS describe su objetivo como ayudarle a construir sistemas seguros, fiables, eficientes, rentables y sostenibles. El framework se organiza en **seis pilares**. Una revisión es una conversación sobre compromisos entre pilares, no una auditoría de aprobado o suspenso. Por ejemplo, una segunda zona de disponibilidad sube la fiabilidad y también sube el costo, y el equipo decide si ese intercambio vale la pena.

### Los seis pilares

| Pilar | Enfoque | Prácticas típicas |
|---|---|---|
| **Excelencia operativa** | Operar y monitorear los sistemas, y mejorar los procesos | Hacer cambios pequeños, frecuentes y reversibles. Automatizar los despliegues. Hacer revisiones posteriores a los incidentes |
| **Seguridad** | Proteger los datos, los sistemas y los activos | Mínimo privilegio, trazabilidad con registros, cifrado, seguridad en cada capa |
| **Fiabilidad** | Recuperarse de fallos y atender la demanda | Recuperación automática, escalado horizontal, copias de seguridad y conmutación por error probadas |
| **Eficiencia del rendimiento** | Usar los recursos de forma eficiente a medida que cambia la demanda | Elegir el tipo de recurso adecuado, usar servicios administrados y sin servidor, probar opciones nuevas |
| **Optimización de costos** | Evitar gastos innecesarios | Pagar solo por lo que usa, medir el gasto, dimensionar bien, apagar recursos inactivos |
| **Sostenibilidad** | Reducir el impacto ambiental | Aumentar la utilización, elegir hardware eficiente y servicios administrados, conservar solo los datos necesarios |

### Excelencia operativa

Este pilar trata de cómo opera la carga de trabajo día a día. Los cambios deben pasar por código y canalizaciones (pipelines), no por clics manuales. Cada cambio debe ser pequeño para que sea fácil de revertir. Los equipos documentan manuales de operación (runbooks), vigilan las métricas y hacen revisiones sin culpables después de los incidentes para que el mismo fallo no ocurra dos veces. El cambio del balanceador de carga a las 2 a. m. es un hallazgo clásico de excelencia operativa.

### Seguridad

El pilar de seguridad pregunta cómo protege las identidades, los datos y la infraestructura. Las ideas clave son una base sólida de identidad con mínimo privilegio, trazabilidad mediante registros, seguridad aplicada en cada capa (red, instancia, aplicación, datos), cifrado en tránsito y en reposo, y preparación para incidentes de seguridad. La seguridad también es el punto en el que el modelo de responsabilidad compartida se encuentra con el diseño: AWS protege la infraestructura, y usted protege lo que construye sobre ella.

### Fiabilidad

La fiabilidad significa que la carga de trabajo hace lo que debe, cuando debe, y se recupera cuando algo se rompe. Las prácticas incluyen ejecutarse en varias zonas de disponibilidad, reemplazar componentes fallidos de forma automática, escalar horizontalmente en lugar de usar un único servidor grande, y probar los procedimientos de recuperación antes de necesitarlos. El único servidor de base de datos es un hallazgo de fiabilidad.

### Eficiencia del rendimiento

Este pilar pregunta si usa los recursos adecuados para el trabajo y si sigue revisándolos a medida que cambian las necesidades y los servicios. Los servicios sin servidor y los administrados a menudo eliminan la necesidad de ajustar servidores. Usar Regiones y ubicaciones de borde cerca de los usuarios reduce la latencia. Probar un tipo de instancia nuevo en un entorno de pruebas es barato en la nube, así que los equipos deberían hacerlo.

### Optimización de costos

Optimizar costos significa pagar solo por lo que aporta valor. Las prácticas incluyen medir el costo por carga de trabajo, dimensionar bien, usar el modelo de precios adecuado, detener los recursos inactivos y asignar los costos a sus responsables. Una factura que crece un 40 por ciento con tráfico plano apunta directamente a este pilar.

### Sostenibilidad

La sostenibilidad es el pilar más nuevo. Se centra en el impacto ambiental de la carga de trabajo: maximizar la utilización para que menos servidores hagan el mismo trabajo, usar servicios administrados que comparten infraestructura, elegir hardware eficiente y borrar los datos que ya no necesita. Muchas prácticas de sostenibilidad también ahorran dinero.

### Principios de diseño que aparecen en el examen

- **Diseñar para el fallo**: suponga que cualquier componente puede fallar y planifique la recuperación automática.
- **Desacoplar componentes**: una cola entre la capa web y el procesador de pedidos evita que un procesador lento tire el sitio.
- **Implementar elasticidad**: escalar hacia arriba y hacia abajo según la demanda, en lugar de dimensionar para el pico.
- **Pensar en paralelo**: muchas instancias pequeñas suelen superar a una sola grande.
- **Automatizar**: usar infraestructura como código y canalizaciones para que los entornos sean repetibles.

### La AWS Well-Architected Tool

La **AWS Well-Architected Tool** de la consola es gratuita. Define una carga de trabajo, responde las preguntas de cada pilar, y la herramienta enumera los problemas de riesgo alto y medio con enlaces a guías de mejora. Las **lentes (lenses)** agregan preguntas para tipos concretos de carga de trabajo, como sin servidor o SaaS.

## Cómo funciona en la práctica


```text
3 correcciones principales de la revisión Well-Architected de la aplicación de reservas:
1. Fiabilidad: habilitar una base de datos en espera Multi-AZ y simulacros trimestrales de restauración (compensación: se acepta un mayor coste de la base de datos)
2. Excelencia operativa: sustituir los cambios manuales en la consola por canalizaciones de Infrastructure-as-Code revisadas
3. Optimización de costes: detener automáticamente los entornos de desarrollo y pruebas fuera del horario laboral
Próximo sprint (Seguridad): retirar el inicio de sesión de administrador compartido -> cuentas individuales de IAM Identity Center + MFA
```

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "Inspeccionar la revisión Well-Architected de la clínica",
  "prompt": "Confirma la carga Dental Booking Platform y su responsable en us-east-1. Después, consulta únicamente sus respuestas del pilar Reliability para la lente Well-Architected.",
  "trademark": "Fixture local ilustrativa de AWS CLI basada en la documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "Revisión de solo lectura en AWS CloudShell",
  "envBadge": "Fixture local simulada",
  "welcome": "Instantánea de revisión clínica. Carga esperada: Dental Booking Platform; responsable: Clinic Cloud Team; Región: us-east-1. No se envía ninguna solicitud a AWS.",
  "helpText": "La tarea 1 confirma el nombre de la carga, su responsable y la Región de despliegue. La tarea 2 lee las respuestas de Reliability de la revisión actual. Ninguna tarea crea un hito Well-Architected ni guarda cambios en AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Tarea 1: identifica la carga de la clínica. Comprueba que WorkloadId coincida con el ID de la fixture, WorkloadName sea Dental Booking Platform, ReviewOwner sea Clinic Cloud Team y AwsRegions incluya us-east-1.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "El nombre, responsable, ID y Región de la carga coinciden con el ticket de la clínica. Esto confirma qué revisión consultaste, pero no demuestra que la arquitectura cumpla una práctica del pilar.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Primero verifica el nombre de la carga y el responsable de la revisión. Después inspecciona las respuestas del pilar para este ID de carga y esta Región exactos."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "Conserva el ID exacto de la carga, la Región us-east-1 y los campos de consulta para verificar el nombre, el responsable y el alcance."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Tarea 2: después de comprobar la identidad, enumera las respuestas de la lente Well-Architected de esta carga para el pilar Reliability e inspecciona los valores de riesgo devueltos.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "La consulta se limita a Reliability y devuelve dos resúmenes de respuesta simulados. HIGH y MEDIUM son valores de riesgo de revisión, no probabilidades de interrupción, resultados de pruebas ni prueba de que un control funcione. Lee la respuesta subyacente y sus evidencias antes de priorizar una corrección.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "El ID de la carga corresponde a us-east-1. Un ResourceNotFoundException en us-west-2 no informa sobre las respuestas Reliability registradas en la Región correcta."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security es otro pilar. Esta tarea pide evidencias de Reliability, así que usa --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Conserva el ID de carga verificado, la Región, el alias oficial de lente wellarchitected, el pilar reliability y los cinco campos de resumen solicitados."
        }
      ]
    }
  ]
}
```


El equipo hace una revisión en la Well-Architected Tool y escribe el resultado.

### Por qué estas tres

El director de tecnología pidió valor. El respaldo Multi-AZ elimina la causa de la caída de cinco horas. Los cambios basados en plantillas eliminan la causa de la caída de las 2 a. m., y hacen que cada cambio pueda revisarse. Detener desarrollo y pruebas fuera del horario de oficina reduce gran parte del crecimiento del costo en un solo paso. El usuario administrador compartido también es de riesgo alto, así que el responsable de seguridad lo programa para el próximo sprint con identidades individuales y MFA.

### Compromisos que el equipo anota

La base de datos en espera casi duplica el costo de la base de datos, lo que va en contra de la optimización de costos. El equipo lo acepta porque el tiempo fuera de servicio le cuesta más a las clínicas. Lo anota en la revisión para que el compromiso sea una decisión y no un accidente. Después de las soluciones, vuelven a hacer la revisión y la guardan como hito en la herramienta para mostrar el progreso.

:::predict Prevé antes de comprobar: un equipo añade una base de datos standby Multi-AZ y acepta una estimación más alta para recuperarse mejor ante el fallo de una zona. ¿Qué dos pilares se compensan y qué herramienta gratuita registra decisiones e hitos?
La decisión equilibra **Fiabilidad** y **Optimización de costos**. **AWS Well-Architected Tool** permite documentar revisiones y seguir hitos.
:::

:::warning Trampas comunes de Well-Architected
El framework orienta preguntas de diseño, no certifica una arquitectura. La herramienta documenta una revisión, pero no cambia recursos ni sustituye pruebas de recuperación.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-1.2
Reconoce los seis pilares y explica compensaciones con evidencia, no con una respuesta universal.
:::

## Errores comunes

- **Poner el cifrado y el mínimo privilegio dentro de fiabilidad.** Pertenecen a seguridad. La fiabilidad trata de recuperarse de fallos y atender la demanda.
- **Olvidar la sostenibilidad.** Es el sexto pilar y el más fácil de dejar fuera de una lista.
- **Tratar la revisión como una auditoría.** Es una conversación estructurada que lleva a un plan de mejora, y la herramienta en sí es gratuita.
- **Confundir eficiencia del rendimiento con optimización de costos.** Elegir el tipo de instancia adecuado para la velocidad es rendimiento. Pagar menos por el mismo resultado es costo.
- **Arreglar todo a la vez.** El framework espera que priorice los problemas de riesgo alto y que acepte algunos compromisos.

## Enfoque del examen

- Nombrar los seis pilares y relacionar una práctica o un hallazgo con el pilar correcto.
- Reconocer principios de diseño como diseñar para el fallo, desacoplar, elasticidad y pensar en paralelo.
- Saber que la Well-Architected Tool es un servicio de consola gratuito para hacer revisiones.
- Entender que los pilares pueden entrar en conflicto y que la revisión registra los compromisos.
- Identificar prácticas de sostenibilidad, como aumentar la utilización y usar servicios administrados.

## Resumen

- El Well-Architected Framework tiene seis pilares: excelencia operativa, seguridad, fiabilidad, eficiencia del rendimiento, optimización de costos y sostenibilidad.
- Cada pilar tiene principios de diseño y preguntas; una revisión encuentra riesgos altos y medios.
- Los cambios manuales y arriesgados son problemas de excelencia operativa; los puntos únicos de fallo son problemas de fiabilidad.
- Los recursos inactivos o sobredimensionados son problemas de costo, y a menudo también de sostenibilidad.
- La Well-Architected Tool gratuita registra las revisiones, los riesgos, los planes de mejora y los hitos.
