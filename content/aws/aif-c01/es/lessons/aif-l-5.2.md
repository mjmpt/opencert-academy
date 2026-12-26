---
id: aif-l-5.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.2
lang: es
title: 'Gobernanza y cumplimiento normativo de la IA: servicios de AWS, gobernanza de datos y procesos de gobernanza'
summary: Los servicios de AWS que ayudan con la gobernanza y el cumplimiento (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS
  Trusted Advisor), las estrategias de gobernanza de datos para la IA, y cómo llevar a cabo revisiones de gobernanza con marcos como la Generative
  AI Security Scoping Matrix.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
  title: What is AWS Config?
  checked: 2026-11-24
  expect:
  - aws config
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: What is Amazon Inspector?
  checked: 2026-11-24
  expect:
  - inspector
  - vulnerability
- url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
  title: What is AWS Artifact?
  checked: 2026-11-24
  expect:
  - artifact
  - compliance
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
  title: What is AWS CloudTrail?
  checked: 2026-11-24
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
  title: AWS Trusted Advisor
  checked: 2026-11-24
  expect:
  - trusted advisor
- url: https://aws.amazon.com/ai/generative-ai/security/scoping-matrix/
  title: Generative AI Security Scoping Matrix (AWS)
  checked: 2026-11-24
  expect:
  - scoping matrix
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - generative ai security scoping matrix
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
Una aseguradora europea tiene once proyectos de IA en marcha, desde un chatbot para el personal que usa una aplicación pública de IA generativa hasta un modelo de fraude a medida y un resumidor de siniestros ajustado con fine-tuning en Amazon Bedrock. La nueva directora de cumplimiento normativo no encuentra ninguna lista central de estos sistemas, ningún proceso de revisión común ni evidencias coherentes para los auditores. El consejo le pide un programa de gobernanza de la IA en un trimestre: qué proyectos tienen qué riesgos, qué debe demostrar cada uno, con qué frecuencia se revisan y qué servicios de AWS generarán las evidencias.
:::

## Lo que necesita saber
### Servicios de AWS para gobernanza y cumplimiento normativo

| Servicio | Qué hace | Uso en la gobernanza de la IA |
|---|---|---|
| AWS Config | Registra las configuraciones y los cambios de los recursos, y los evalúa frente a reglas | Demostrar que los buckets con datos de entrenamiento siguen cifrados y privados; detectar desviaciones respecto a la configuración aprobada |
| Amazon Inspector | Gestión automatizada de vulnerabilidades para EC2, imágenes de contenedores y funciones Lambda | Encontrar paquetes vulnerables en los contenedores y funciones que ejecutan aplicaciones de IA |
| AWS Artifact | Portal de autoservicio para informes de cumplimiento y acuerdos de AWS | Descargar informes de auditoría de AWS (como los informes SOC e ISO) para sus auditores |
| AWS CloudTrail | Registra la actividad de la API en sus cuentas | Quién invocó qué modelo, cambió una barrera de protección o inició un trabajo de entrenamiento |
| AWS Trusted Advisor | Comprueba sus cuentas frente a las buenas prácticas de seguridad, costo, rendimiento y tolerancia a fallos | Señalar accesos abiertos, MFA ausente, recursos inactivos |

AWS Audit Manager también puede recopilar evidencias de forma continua y asignarlas a marcos de cumplimiento.

### Estrategias de gobernanza de datos

- **Ciclo de vida de los datos**: defina cómo se crean, usan, archivan y eliminan los datos, incluidos los datos de entrenamiento, los prompts, las salidas y los embeddings.
- **Registro**: registre los accesos y las interacciones con los modelos (CloudTrail, registro de invocaciones de modelos) en almacenamiento protegido.
- **Residencia**: mantenga los datos en las regiones que exija la ley o el contrato; compruebe adónde puede enrutarse la inferencia.
- **Monitorización**: vigile de forma continua las configuraciones, los accesos y el comportamiento de los modelos.
- **Observación**: revise los patrones de uso, las salidas y los incidentes para detectar riesgos nuevos.
- **Retención**: conserve los datos y los registros solo el tiempo necesario y el que exija la normativa, y después elimínelos.

### Procesos de gobernanza

- **Políticas**: reglas escritas sobre el uso aceptable de la IA, los modelos y proveedores aprobados, las clases de datos permitidas y los requisitos de supervisión humana.
- **Cadencia de revisión**: con qué frecuencia se revisa cada sistema según su riesgo, por ejemplo trimestralmente para el alto riesgo, anualmente para el bajo riesgo, y en cada cambio importante.
- **Estrategias de revisión**: revisión técnica (seguridad, resultados de evaluación), revisión de negocio (sigue cumpliendo los objetivos) y revisión jurídica y ética (equidad, propiedad intelectual, privacidad).
- **Marcos de gobernanza**: formas estructuradas de clasificar y evaluar los sistemas de IA. El examen nombra la **Generative AI Security Scoping Matrix** de AWS.
- **Estándares de transparencia**: model cards, avisos a los usuarios de que se usa IA, políticas publicadas.
- **Requisitos de formación del equipo**: el personal que construye o usa IA debe estar formado en las políticas, los riesgos y sus responsabilidades.

### La Generative AI Security Scoping Matrix

La matriz clasifica el uso de la IA generativa según cuánto de la solución es suyo, desde usar la aplicación de otro hasta construir su propio modelo. Cuanto más posee, más trabajo de seguridad y de gobernanza asume.

| Alcance | Descripción | Ejemplo |
|---|---|---|
| 1 Aplicación de consumo | Usar un servicio público de IA generativa | El personal usa un chatbot público |
| 2 Aplicación empresarial | Usar una aplicación empresarial de terceros con funciones de IA generativa | Herramienta SaaS con IA integrada |
| 3 Modelos preentrenados | Construir su aplicación sobre un FM existente mediante una API | Aplicación que llama a un FM de Amazon Bedrock |
| 4 Modelos ajustados | Personalizar un FM con sus datos | Resumidor de siniestros ajustado |
| 5 Modelos entrenados por usted | Entrenar su propio modelo desde cero | Modelo entrenado solo con sus datos |

Para los alcances 1 y 2, la gobernanza se centra en la política de uso, los datos que comparte y las condiciones del proveedor. Para los alcances 3 a 5, también asume la seguridad de la aplicación, la protección de datos, la personalización del modelo, la evaluación y una parte mayor de las operaciones.

## Cómo funciona en la práctica

La directora de cumplimiento normativo construye el programa de gobernanza de la IA.

```text
Programa de gobernanza de la IA (documento para el consejo GOV-2026-04)

1. Inventario (los 11 sistemas) con nivel de la matriz de alcance, responsable, clases de datos, nivel de riesgo
   ID   Sistema                    Alcance  Riesgo  Cadencia de revisión
   A01  Chatbot público del personal  1      Medio   6 meses + política de uso
   A04  CRM con borradores de correo con IA 2   Medio   6 meses + revisión del proveedor
   A06  Preguntas y respuestas de siniestros en Bedrock 3  Alto  Trimestral
   A07  Resumidor ajustado            4      Alto    Trimestral + en cada reentrenamiento
   A09  Modelo de fraude (SageMaker)  5      Alto    Trimestral + en cada reentrenamiento

2. Políticas: uso aceptable, lista de modelos aprobados, ningún dato de clientes en herramientas del alcance 1,
   revisión humana para decisiones que afecten a clientes

3. Evidencias (por cuenta de AWS)
   Reglas de AWS Config: cifrado de S3, ningún bucket público, CloudTrail activado
   Trail de organización de CloudTrail -> cuenta central de archivo de registros
   Registro de invocaciones de modelos de Bedrock para A06 y A07 (cifrado, retención de 1 año)
   Inspector sobre todos los contenedores de aplicaciones de IA y funciones Lambda
   Comprobaciones de seguridad de Trusted Advisor revisadas mensualmente
   Informes de AWS Artifact entregados a los auditores externos

4. Gobernanza de datos: solo regiones de la UE; retención: prompts 1 año, datos de entrenamiento según el contrato;
   procedimiento de eliminación probado dos veces al año

5. Formación: todo el personal de proyectos de IA completa cada año el curso de la política de IA
```

### Una revisión trimestral de A07

El paquete de revisión contiene: la model card y los últimos resultados de evaluación, el cumplimiento de Config del bucket de datos de entrenamiento, los registros de CloudTrail de quién cambió el modelo personalizado o la barrera de protección, los hallazgos de Inspector en los contenedores de la aplicación (ningún crítico abierto), una muestra de salidas revisada por expertos en siniestros, y los incidentes desde la última revisión. El comité aprueba, aprueba con acciones o suspende.

### Revisión guiada de gobernanza para un sistema de IA que cambia

Un inventario de gobernanza es un registro de controles en uso, no una lista de nombres de proyectos. Asigne a cada sistema de IA un identificador estable, un responsable que rinda cuentas, un propósito empresarial, un modelo y proveedor, clases de datos, población de usuarios, cuenta y región de implementación, y nivel de alcance actual. Registre si el sistema utiliza una herramienta pública para consumidores, una aplicación de terceros, una API de modelo existente, un modelo ajustado o un modelo entrenado por la organización. El inventario también debe mostrar qué sistemas afectan a clientes, cuáles usan datos personales o regulados y cuáles dependen de la revisión humana. Si cambia el alcance de un proyecto, vuelva a evaluarlo en vez de dar por heredada su aprobación anterior porque el nombre del endpoint no haya cambiado.

Asocie las fuentes de evidencia con las preguntas que responden. AWS Config puede registrar configuraciones y evaluar reglas como el cifrado del almacenamiento y el acceso público. Inspector informa sobre vulnerabilidades de software en recursos de cómputo e imágenes compatibles. CloudTrail registra la actividad de API de la cuenta, incluidos los cambios de modelo y de barreras de protección cuando se registran esas llamadas. Artifact proporciona informes de cumplimiento y acuerdos de AWS para que los revise la persona auditora; no es el registro de la actividad de API propia del cliente. Trusted Advisor destaca ciertos problemas de buenas prácticas, como los relacionados con el acceso y los recursos inactivos. Audit Manager puede ayudar a recopilar evidencia de forma continua y asociarla a un marco. Estos servicios no sustituyen a una persona responsable que decida si un hallazgo es pertinente y lo cierre con pruebas.

La gobernanza de datos abarca todo el ciclo de vida de los datos. Identifique qué registros de origen, instrucciones, resultados, embeddings y registros se crean, quién puede usarlos, dónde se almacenan y cuándo deben archivarse o eliminarse. Defina la retención antes de recopilar más datos de los que necesita la empresa. Revise si las ubicaciones de inferencia y almacenamiento cumplen los requisitos contractuales y legales. Limite el acceso a cada clase y conserve los registros en una ubicación protegida. Una regla de retención debe poder comprobarse: documente el proceso de eliminación, verifique que alcance las copias o los datos derivados cuando corresponda y conserve evidencia de que se ejecutó el procedimiento. No conserve las instrucciones indefinidamente solo porque puedan servir para evaluar un modelo en el futuro.

El esfuerzo de revisión debe corresponder al riesgo y a los cambios. Un sistema de gran impacto que afecte a clientes o use información sensible necesita un responsable que rinda cuentas, una revisión programada y otra después de cambios importantes, como nuevos datos, reentrenamiento del modelo, una nueva herramienta o un nuevo grupo de usuarios. La revisión técnica puede examinar configuraciones, accesos, evaluaciones, hallazgos de vulnerabilidades y registros de incidentes. La revisión empresarial comprueba si el sistema sigue cumpliendo su propósito aprobado. La revisión legal y ética considera la equidad, la privacidad, las licencias y los avisos o mecanismos de apelación disponibles para las personas afectadas. Los registros de capacitación muestran si el personal conoce los usos permitidos y cómo informar de una inquietud.

La Matriz de alcance de seguridad de la IA generativa ayuda a los equipos a determinar qué parte de una solución les corresponde. Un chatbot público puede tener un perfil de responsabilidades distinto del de una aplicación que usa una API de modelo preentrenado. El ajuste fino añade control sobre los datos de entrenamiento y la personalización del modelo; entrenar un modelo desde cero añade aún más responsabilidades. La etiqueta de alcance debe llevar a una lista de controles y evidencias, no convertirse por sí sola en una puntuación de riesgo. Registre qué parte controla cada entidad y dónde debe implementar salvaguardas el cliente. Para aplicaciones externas, revise las condiciones del proveedor y los datos que el personal puede compartir. Para un sistema personalizado, incluya en el plan de revisión la protección de datos, la seguridad de la aplicación, la evaluación, la supervisión y la responsabilidad operativa.

El comité de gobernanza debe poder seguir un hallazgo desde su detección hasta su cierre. Adjunte el identificador del sistema, el requisito, la evidencia observada, el responsable, la fecha límite, la decisión, la corrección y el resultado de la verificación. Si un hallazgo sigue abierto, indique por qué se acepta temporalmente y cuándo vence la excepción. El estado consolidado puede ayudar a la dirección a establecer prioridades, pero el recuento de un panel no demuestra que se haya corregido el problema. Tome muestras de los registros subyacentes y verifique que la evidencia esté vigente, corresponda a la cuenta y al sistema correctos y esté protegida contra ediciones no autorizadas. Así, el programa de gobernanza sigue siendo útil entre auditorías formales en vez de convertirse en un trámite documental trimestral.

La evidencia de revisión debe ser útil en las operaciones y proporcional al riesgo. Defina qué señal inicia una investigación, quién puede aprobar una excepción temporal y cómo confirma el equipo que un cambio funcionó. Un hallazgo crítico de Inspector puede exigir más urgencia que un paquete de baja gravedad en una imagen que no es de producción, pero ambos necesitan responsable y resolución. El cumplimiento de Config puede mostrar que un bucket sigue siendo privado, mientras que una revisión de acceso aparte determina si los principales autorizados son adecuados. CloudTrail aporta contexto de actividad, pero el personal debe saber cómo relacionarlo con el inventario del sistema y el ticket de cambio. Prepare un paquete de revisión con evidencia actual, compruebe manualmente los controles importantes y registre las suposiciones sin resolver. Si cambia una clase de datos, un proveedor o un grupo de usuarios, reabra la decisión de gobernanza en vez de esperar a la siguiente revisión del calendario.

:::predict Se aprobó un resumidor de reclamaciones como aplicación que usa una API de modelo preentrenado. Ahora el equipo lo ajusta con registros de reclamaciones de clientes y lo vuelve a entrenar cada mes, pero el inventario aún indica el alcance anterior y una revisión anual. ¿Qué debe cambiar la persona responsable de cumplimiento antes de aprobar la siguiente versión?
Actualice el inventario y la evaluación del alcance para reflejar el modelo ajustado, los datos de clientes y el proceso de reentrenamiento. Vuelva a evaluar los accesos, el ciclo de vida de los datos, la residencia, la retención, las evaluaciones y las personas responsables del entrenamiento y la implementación. Establezca una periodicidad de revisión basada en el riesgo que incluya cada reentrenamiento o cambio importante, y recopile evidencia actual de los controles de AWS pertinentes. No considere que la aprobación anterior de la aplicación cubre los nuevos datos y la personalización.
:::

:::warning Errores comunes
- **No tener inventario.** No puede gobernar sistemas de IA que desconoce, incluido el uso por parte del personal de herramientas públicas.
- **Un único proceso de revisión para todos.** Ajusta el esfuerzo al riesgo y al nivel de alcance.
- **Confundir Artifact con CloudTrail.** Artifact proporciona los informes de cumplimiento de AWS; CloudTrail registra su propia actividad de la API.
- **Confundir Config con Inspector.** Config controla el cumplimiento de la configuración de los recursos; Inspector encuentra vulnerabilidades de software.
- **Registros sin reglas de retención.** Conserve lo que exigen la política y la ley, protéjalo y elimínelo según el calendario.
:::

:::exam-lens Enfoque del examen
- Asociar AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail y AWS Trusted Advisor con las necesidades de gobernanza.
- Describir las estrategias de gobernanza de datos: ciclo de vida, registro, residencia, monitorización, observación y retención.
- Describir los procesos de gobernanza: políticas, cadencia de revisión, estrategias de revisión, marcos, estándares de transparencia y formación.
- Usar la Generative AI Security Scoping Matrix para situar una solución y sus responsabilidades.
:::

## Resumen

- Config demuestra el cumplimiento de la configuración, Inspector encuentra vulnerabilidades, Artifact entrega los informes de AWS, CloudTrail registra la actividad y Trusted Advisor comprueba las buenas prácticas.
- La gobernanza de datos abarca el ciclo de vida, el registro, la residencia, la monitorización y la retención.
- Un programa de gobernanza necesita un inventario, políticas, una cadencia de revisión basada en el riesgo y personal formado.
- La matriz de alcance va desde las aplicaciones de consumo hasta los modelos entrenados por usted; poseer más implica más responsabilidad.
- Las evidencias de los servicios de AWS hacen que las revisiones y las auditorías sean repetibles.
