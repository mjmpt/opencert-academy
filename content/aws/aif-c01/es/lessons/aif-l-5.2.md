---
id: aif-l-5.2
exam: aif-c01
lang: es
title: "Gobernanza y cumplimiento normativo de la IA: servicios de AWS, gobernanza de datos y procesos de gobernanza"
summary: "Los servicios de AWS que ayudan con la gobernanza y el cumplimiento (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS Trusted Advisor), las estrategias de gobernanza de datos para la IA, y cómo llevar a cabo revisiones de gobernanza con marcos como la Generative AI Security Scoping Matrix."
---

## Escenario

Una aseguradora europea tiene once proyectos de IA en marcha, desde un chatbot para el personal que usa una aplicación pública de IA generativa hasta un modelo de fraude a medida y un resumidor de siniestros ajustado con fine-tuning en Amazon Bedrock. La nueva directora de cumplimiento normativo no encuentra ninguna lista central de estos sistemas, ningún proceso de revisión común ni evidencias coherentes para los auditores. El consejo le pide un programa de gobernanza de la IA en un trimestre: qué proyectos tienen qué riesgos, qué debe demostrar cada uno, con qué frecuencia se revisan y qué servicios de AWS generarán las evidencias.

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

## Errores comunes

- **No tener inventario.** No puede gobernar sistemas de IA que desconoce, incluido el uso por parte del personal de herramientas públicas.
- **Un único proceso de revisión para todos.** Ajusta el esfuerzo al riesgo y al nivel de alcance.
- **Confundir Artifact con CloudTrail.** Artifact proporciona los informes de cumplimiento de AWS; CloudTrail registra su propia actividad de la API.
- **Confundir Config con Inspector.** Config controla el cumplimiento de la configuración de los recursos; Inspector encuentra vulnerabilidades de software.
- **Registros sin reglas de retención.** Conserve lo que exigen la política y la ley, protéjalo y elimínelo según el calendario.

## Enfoque del examen

- Asociar AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail y AWS Trusted Advisor con las necesidades de gobernanza.
- Describir las estrategias de gobernanza de datos: ciclo de vida, registro, residencia, monitorización, observación y retención.
- Describir los procesos de gobernanza: políticas, cadencia de revisión, estrategias de revisión, marcos, estándares de transparencia y formación.
- Usar la Generative AI Security Scoping Matrix para situar una solución y sus responsabilidades.

## Resumen

- Config demuestra el cumplimiento de la configuración, Inspector encuentra vulnerabilidades, Artifact entrega los informes de AWS, CloudTrail registra la actividad y Trusted Advisor comprueba las buenas prácticas.
- La gobernanza de datos abarca el ciclo de vida, el registro, la residencia, la monitorización y la retención.
- Un programa de gobernanza necesita un inventario, políticas, una cadencia de revisión basada en el riesgo y personal formado.
- La matriz de alcance va desde las aplicaciones de consumo hasta los modelos entrenados por usted; poseer más implica más responsabilidad.
- Las evidencias de los servicios de AWS hacen que las revisiones y las auditorías sean repetibles.
