---
id: aif-l-3.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.3
lang: es
title: Entrenamiento y ajuste fino de modelos fundacionales, y preparación de los datos
summary: Preentrenamiento, ajuste fino, preentrenamiento continuo, destilación y ajuste fino por refuerzo, los métodos de ajuste fino (ajuste
  por instrucciones, adaptación de dominio, aprendizaje por transferencia), y cómo seleccionar, gobernar, dimensionar y etiquetar los datos, incluido
  RLHF.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - fine-tuning
  - reinforcement fine-tuning
  - distillation
  - labeled
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Model distillation (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/how-it-works-training.html
  title: Train a model with Amazon SageMaker AI
  checked: 2026-11-24
  expect:
  - training
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - instruction tuning
  - transfer learning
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
Un despacho de abogados usa un modelo fundacional de propósito general para redactar primeras versiones de cartas a clientes. A los socios les gusta la rapidez, pero no el resultado: las cartas no siguen la estructura del despacho, usan ortografía americana para clientes británicos y omiten las advertencias estándar del despacho. Añadir ejemplos largos al prompt ayuda, pero hace que cada llamada sea lenta y cara. El responsable de gestión del conocimiento propone personalizar un modelo y pide al equipo de TI un plan: "¿Qué tipo de entrenamiento necesitamos, qué datos debemos preparar y qué gobernanza se aplica, dado que los datos son correspondencia con clientes?"
:::

## Lo que necesita saber
### Elementos clave del entrenamiento de un FM

- **Preentrenamiento**: entrenar un modelo desde cero con un conjunto de datos muy grande, amplio y en su mayoría sin etiquetar (texto web, libros, código) para que aprenda el lenguaje en general. Necesita un cómputo masivo y lo hacen los proveedores de modelos, no la mayoría de los clientes.
- **Ajuste fino (fine-tuning)**: tomar un modelo preentrenado y entrenarlo más con un conjunto de datos más pequeño, específico de la tarea y normalmente **etiquetado**, formado por pares de prompt y respuesta. Los pesos del modelo cambian para que funcione mejor en esa tarea.
- **Preentrenamiento continuo** (también llamado preentrenamiento continuo o continuo): entrenar el modelo preentrenado con grandes cantidades de texto de dominio **sin etiquetar**, como sentencias judiciales o literatura médica, para que aprenda el vocabulario y el conocimiento de ese dominio.
- **Destilación**: transferir el conocimiento de un modelo **maestro** grande a un modelo **alumno** más pequeño. Amazon Bedrock genera respuestas del maestro para sus prompts y ajusta el alumno con ellas, obteniendo un modelo más rápido y barato para ese caso de uso.

Amazon Bedrock enumera actualmente el ajuste fino supervisado, el ajuste fino por refuerzo y la destilación como sus métodos de personalización. El ajuste fino por refuerzo aprende de las puntuaciones que devuelven funciones de recompensa que usted define, en lugar de respuestas etiquetadas fijas.

### Métodos de ajuste fino

| Método | Idea | Ejemplo |
|---|---|---|
| Ajuste por instrucciones | Entrenar con muchos ejemplos de instrucciones y respuestas ideales para que el modelo siga las instrucciones de forma definida | "Redacte una carta que confirme..." -> carta con el estilo del despacho |
| Adaptación de dominio | Adaptar el modelo al lenguaje y las convenciones de un campo | Términos jurídicos, ortografía británica, estilo de citas |
| Aprendizaje por transferencia | Reutilizar lo aprendido por un modelo en una tarea como punto de partida para otra | Partir de un modelo general y adaptarlo a la redacción de cartas |
| Preentrenamiento continuo | Alimentar texto de dominio sin etiquetar para profundizar el conocimiento del dominio | Miles de sentencias anteriores anonimizadas |

El ajuste fino en sí mismo es una forma de aprendizaje por transferencia: el conocimiento general se transfiere, y los datos nuevos dan forma al comportamiento.

### Preparar los datos para el ajuste fino

La guía del examen nombra los aspectos clave:

- **Curación de datos**: seleccionar ejemplos relevantes y de alta calidad. Elimine duplicados, errores, plantillas obsoletas y cualquier cosa que no quiera que el modelo copie. La calidad vale más que la cantidad.
- **Gobernanza**: confirme que tiene derecho a usar los datos, elimine o enmascare la información personal y confidencial, registre de dónde proceden los datos, controle quién puede acceder a ellos y respete las reglas de conservación.
- **Tamaño**: suficientes ejemplos para cubrir la variedad de la tarea. Unos cientos a unos pocos miles de pares buenos es un rango inicial habitual para el ajuste fino; el preentrenamiento continuo necesita mucho más texto. Revise los límites documentados del modelo.
- **Etiquetado**: para el ajuste fino supervisado, cada ejemplo necesita una respuesta correcta. Los expertos las escriben o las aprueban. Herramientas como SageMaker Ground Truth pueden gestionar el trabajo de etiquetado.
- **Representatividad**: los datos deben reflejar las solicitudes reales: todos los tipos de carta, tipos de cliente y casos límite. Si el 90 por ciento de los ejemplos es de un solo tipo de carta, el modelo será débil en el resto.
- **Particiones**: mantenga los ejemplos de validación y de prueba separados de los datos de entrenamiento.

### Aprendizaje por refuerzo a partir de retroalimentación humana (RLHF)

**RLHF** alinea un modelo con las preferencias humanas. Las personas comparan u ordenan varias respuestas del modelo al mismo prompt. Esas clasificaciones entrenan un modelo de recompensa, y después el FM se optimiza para producir respuestas que el modelo de recompensa puntúe alto. Los proveedores de modelos usan RLHF para que sean más útiles y más seguros. Para los clientes, la misma idea aparece como la recopilación de datos de preferencia humana, o como ajuste fino por refuerzo basado en recompensas.

### Costo y esfuerzo comparados

| Enfoque | Datos necesarios | Costo relativo |
|---|---|---|
| Prompting con ejemplos | Unos pocos ejemplos | El más bajo, pero añade tokens a cada llamada |
| Ajuste fino | Cientos a miles de pares etiquetados | Moderado: entrenamiento por token procesado, almacenamiento del modelo, alojamiento |
| Destilación | Prompts (el maestro escribe las respuestas) | Entrenamiento moderado y después inferencia más barata |
| Preentrenamiento continuo | Un corpus de dominio grande y sin etiquetar | Alto |
| Preentrenamiento | Un corpus amplio y masivo | El más alto |

Amazon Bedrock cobra el entrenamiento de modelos por tokens procesados (tokens de los datos de entrenamiento multiplicados por las épocas) más el almacenamiento mensual del modelo personalizado.

## Cómo funciona en la práctica

El equipo de TI redacta el plan de personalización.

```text
Modelo de redacción de cartas: plan de personalización (KM-77)

Objetivo    Cartas con la estructura del despacho, ortografía británica y advertencias estándar
Método      Ajuste fino supervisado (ajuste por instrucciones) sobre un modelo base de Bedrock
Por qué no  Preentrenamiento continuo: el problema es el estilo y el formato, no el conocimiento del dominio
            RAG: las advertencias y la estructura son comportamiento; RAG se reserva para los datos del caso más adelante

Datos
  Origen      12.000 cartas enviadas (2022-2026), exportación del DMS
  Curación    conservar solo cartas aprobadas por socios -> 3.100
              eliminar duplicados y plantillas sustituidas -> 2.400
  Gobernanza  nombres de clientes, direcciones y números de expediente enmascarados con script + revisión manual
              visto bueno jurídico para usar la correspondencia en el entrenamiento
              bucket de entrenamiento cifrado con KMS, acceso: 3 ingenieros nombrados
  Formato     JSONL, un registro por línea: {"prompt": "...", "completion": "..."}
  Etiquetas   prompt = instrucción escrita por los asociados; completion = carta aprobada
  Equilibrio  8 tipos de carta, de 250 a 350 ejemplos cada uno
  Partición   2.000 entrenamiento / 200 validación / 200 prueba (la prueba no se toca)

Evaluación  los socios califican 100 cartas de prueba: estructura, ortografía, advertencias, exactitud
Despliegue  modelo personalizado; capacidad de inferencia según las reglas de Bedrock para modelos personalizados
```

### Cómo es un registro de entrenamiento

```text
{"prompt": "Redacta una carta al cliente para confirmar la recepción del contrato de arrendamiento
 firmado y explicar el siguiente paso (inscripción). El cliente es una persona física del Reino Unido.",
 "completion": "Estimado/a [NOMBRE DEL CLIENTE]:\n\nGracias por devolver el contrato de arrendamiento firmado, que
 recibimos el [FECHA]. ... Esta carta no constituye asesoramiento sobre asuntos fuera del alcance
 de nuestro encargo.\n\nAtentamente,\n[ABOGADO RESPONSABLE]"}
```

### Lo que vieron los socios

Después del ajuste fino, 91 de 100 cartas de prueba siguieron la estructura del despacho e incluyeron las advertencias correctas, frente a 54 del modelo base con un prompt corto. Los prompts se volvieron mucho más cortos porque el estilo ya no necesitaba ejemplos largos en cada llamada, lo que redujo los tokens de entrada por carta.

:::predict ¿Debería el equipo del bufete ajustar su modelo para que recuerde los plazos vigentes de presentación de documentos?
Evidencia: los ejemplos propuestos enseñan la estructura de las cartas y dónde incluir las salvedades, mientras que el bufete también gestiona detalles cambiantes de los casos y plazos legales. Mantenga los datos cambiantes en una fuente de recuperación aprobada o en el contexto del caso revisado, y use el ajuste fino solo para reforzar comportamientos de respuesta estables, como la estructura y el tono. Antes del entrenamiento, verifique que cada ejemplo esté autorizado, vigente para el comportamiento que se enseña, correctamente etiquetado y que represente los tipos de cartas. Reserve ejemplos distintos para la evaluación. Después del entrenamiento, compare el modelo ajustado con el modelo base usando las mismas instrucciones y criterios de revisión. Una puntuación alta en ejemplos usados durante el entrenamiento no demuestra que el modelo gestione correctamente un asunto nuevo. El personal jurídico sigue siendo responsable de revisar las afirmaciones sustantivas antes de enviar una carta.
:::

:::warning Errores comunes
- **Ajustar el modelo para añadir hechos que cambian.** Las leyes y los detalles de los casos cambian; use RAG para los hechos y el ajuste fino para el comportamiento.
- **Entrenar con datos sin revisar.** El modelo copia errores y plantillas antiguas. Cura primero.
- **Saltarse la gobernanza.** Los datos de clientes o personales en los conjuntos de entrenamiento necesitan base legal, enmascaramiento y control de acceso.
- **Ejemplos desequilibrados.** Un modelo entrenado sobre todo con un tipo de carta rinde mal con los demás.
- **Confundir el preentrenamiento continuo con el ajuste fino.** El preentrenamiento continuo usa texto de dominio sin etiquetar; el ajuste fino usa pares etiquetados de prompt y respuesta.
:::

:::exam-lens Enfoque del examen
- Distinguir preentrenamiento, ajuste fino, preentrenamiento continuo y destilación.
- Describir el ajuste por instrucciones, la adaptación de dominio y el aprendizaje por transferencia.
- Explicar la preparación de datos: curación, gobernanza, tamaño, etiquetado y representatividad.
- Describir RLHF y por qué alinea los modelos con las preferencias humanas.
:::

## Resumen

- El preentrenamiento construye la capacidad general; el ajuste fino adapta el comportamiento con ejemplos etiquetados.
- El preentrenamiento continuo añade conocimiento de dominio a partir de texto sin etiquetar; la destilación hace que un modelo pequeño actúe como uno grande.
- Los buenos datos de ajuste fino están curados, gobernados, etiquetados, equilibrados y son representativos.
- RLHF usa clasificaciones humanas para entrenar una señal de recompensa que da forma al comportamiento del modelo.
- El entrenamiento se cobra por tokens procesados, y los modelos personalizados añaden costo de almacenamiento y alojamiento.
