---
id: aif-l-2.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.3
lang: es
title: Servicios e infraestructura de AWS para construir aplicaciones de IA generativa, y sus compromisos de costo
summary: Qué servicio de AWS encaja con cada necesidad de IA generativa (Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick,
  Kiro), por qué ayudan los servicios administrados, y cómo cambian el costo la inferencia bajo demanda, por lotes, el rendimiento aprovisionado,
  las regiones y los modelos personalizados.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Provisioned Throughput (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - provisioned throughput
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Batch inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - batch inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Cross-Region inference (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - cross-region inference
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
  - provisioned throughput
- url: https://aws.amazon.com/compliance/shared-responsibility-model/
  title: Shared Responsibility Model (AWS)
  checked: 2026-11-24
  expect:
  - shared responsibility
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
Una aseguradora de tamaño mediano tiene aprobadas cuatro ideas de IA generativa y un equipo de plataforma pequeño. Siniestros quiere un resumidor de documentos. El equipo de ciencia de datos quiere experimentar con un modelo de pesos abiertos que pueda inspeccionar. TI quiere un agente interno que abra tickets de mesa de servicio. Los analistas de negocio quieren hacer preguntas sobre sus datos en lenguaje natural. El responsable de la plataforma debe recomendar qué servicios de AWS usar, y el socio de finanzas quiere un modelo de costos antes de que nada entre en producción: "¿Qué pagamos, cuándo, y qué pasa con la factura si el uso se duplica?"
:::

## Lo que necesita saber
### Las principales opciones de AWS para IA generativa

| Servicio | Qué es | Mejor para |
|---|---|---|
| Amazon Bedrock | Servicio totalmente administrado para usar modelos fundacionales de AWS y de otros proveedores mediante una sola API, con Knowledge Bases, Guardrails, evaluaciones y personalización de modelos | La mayoría de las aplicaciones de IA generativa: llamar a un FM sin gestionar infraestructura |
| Amazon SageMaker AI | Plataforma para construir, entrenar, ajustar y alojar modelos en instancias que usted elige | Control total de los modelos, el entrenamiento y el alojamiento |
| SageMaker JumpStart | Centro dentro de SageMaker AI con modelos preentrenados y abiertos que puede desplegar y ajustar en su cuenta | Experimentar con modelos abiertos en sus propios endpoints |
| Amazon Bedrock AgentCore | Servicios de plataforma para desplegar y operar agentes a escala (Runtime, Memory, Gateway, Identity, Policy, Observability) | Agentes en producción con cualquier marco o modelo |
| Strands Agents | SDK de código abierto de AWS para construir agentes en código | Escribir la lógica del agente que se ejecuta en AgentCore u otro lugar |
| Amazon Quick | Espacio de trabajo de IA para usuarios de negocio: investigación, flujos automatizados, paneles y asistentes | Usuarios de negocio que trabajan con datos de la empresa y con IA sin programar |
| Kiro | Herramienta de desarrollo con IA de AWS para escribir y modificar código con agentes | Desarrolladores que construyen las aplicaciones |

### Ventajas de los servicios de IA generativa de AWS

- **Accesibilidad y menor barrera de entrada**: llamar a un modelo mediante una API; no hace falta construir un clúster de GPU.
- **Eficiencia y rapidez para salir al mercado**: las funciones administradas (recuperación, guardrails, evaluación) reemplazan meses de trabajo a medida.
- **Rentabilidad**: paga por uso bajo demanda; no hay hardware inactivo para los prototipos.
- **Capacidad para cumplir objetivos de negocio**: la elección entre muchos modelos permite ajustar la calidad y el precio a cada caso de uso.

### Beneficios de la infraestructura de AWS

- **Seguridad**: control de acceso con IAM, cifrado con AWS KMS, conectividad privada con AWS PrivateLink, registro con AWS CloudTrail.
- **Cumplimiento normativo**: los servicios de AWS están cubiertos por muchos programas de cumplimiento; los informes están disponibles en AWS Artifact.
- **Responsabilidad compartida**: AWS protege la infraestructura; usted protege sus datos, accesos, prompts y aplicación.
- **Seguridad de contenido**: herramientas como Amazon Bedrock Guardrails ayudan a filtrar contenido dañino.
- **Tratamiento de datos**: Amazon Bedrock documenta que los proveedores de modelos no tienen acceso a los prompts y las respuestas de los clientes en las cuentas de despliegue de modelos de Bedrock.

### Compromisos de costo

| Opción | Cómo paga | Compromiso |
|---|---|---|
| Bajo demanda | Por token de entrada y de salida | Sin compromiso, paga solo por el uso; sujeto a cuotas y a capacidad compartida |
| Inferencia por lotes | Por token a un precio inferior al bajo demanda | Los resultados llegan más tarde; bueno para trabajos grandes sin conexión |
| Rendimiento aprovisionado | Por hora y por unidad de modelo, con compromiso opcional de 1 o 6 meses | Capacidad garantizada para un volumen alto y constante; paga aunque no se use; necesario para algunos modelos personalizados |
| Niveles de servicio | La prioridad cuesta más que el estándar; el flexible cuesta menos | Cambia precio por prioridad de latencia |
| Inferencia entre regiones | Enruta las solicitudes entre regiones de una misma zona geográfica | Mejor disponibilidad y rendimiento; revise las reglas de residencia de datos |
| Modelos personalizados | Costo de entrenamiento por token procesado, más almacenamiento mensual del modelo, más inferencia | Mejor rendimiento en la tarea; costo y mantenimiento adicionales |
| Autoalojamiento en SageMaker AI | Por hora de instancia | Control total; paga la capacidad se use o no |

Otros factores que enumera el examen: **capacidad de respuesta** (los modelos más rápidos y la capacidad prioritaria cuestan más), **disponibilidad y redundancia** (los diseños multirregión cuestan más), **rendimiento** (los modelos más grandes cuestan más por token) y **cobertura regional** (no todos los modelos están en todas las regiones).

## Cómo funciona en la práctica

El responsable de la plataforma redacta la recomendación y un modelo de costos.

```text
Recomendación para la plataforma de IA generativa (PLAT-58)

1. Resumidor de documentos de siniestros
   Servicio: Amazon Bedrock, bajo demanda, modelo de texto de tamaño medio
   Backlog nocturno de siniestros antiguos: inferencia por lotes de Bedrock (precio más bajo)
2. Experimentos con pesos abiertos
   Servicio: SageMaker JumpStart, desplegado en un endpoint de SageMaker AI en la cuenta de ciencia de datos
   Control de costo: apagar automáticamente los endpoints de desarrollo a las 19:00
3. Agente de mesa de servicio
   Servicio: código de Strands Agents en AgentCore Runtime, API de tickets mediante AgentCore Gateway
4. Preguntas de analistas sobre datos
   Servicio: Amazon Quick para usuarios de negocio

Modelo de costos del elemento 1 (mensual)
  Siniestros nuevos: 40.000 x (3.000 tokens de entrada + 400 de salida)
  Entrada: 120 M de tokens    Salida: 16 M de tokens   -> lista de precios bajo demanda x volumen
  Backlog: 200.000 siniestros una sola vez -> inferencia por lotes al precio de lote con descuento
  Si el uso se duplica: el costo bajo demanda se duplica de forma lineal
  Punto de revisión: si el volumen constante supera el punto de equilibrio con Rendimiento aprovisionado,
                     comparar el precio del compromiso de 1 mes por unidad de modelo con el gasto bajo demanda
```

### Leer el punto de equilibrio

El costo bajo demanda crece en línea recta con los tokens. El rendimiento aprovisionado es un cargo fijo por hora y por unidad de modelo. Con un volumen bajo o irregular, lo bajo demanda sale más barato porque no paga nada cuando no hay uso. Con un volumen alto y constante, el cargo fijo puede ser menor que la factura por tokens, y además garantiza la capacidad. El responsable de la plataforma fija una revisión mensual: cuando el gasto bajo demanda del resumidor supere el costo de las unidades de modelo necesarias, el equipo hace una prueba y decide.

### Elección de región

La aseguradora debe mantener los datos de siniestros en la UE. El equipo elige una región de la UE donde esté disponible el modelo elegido y, si usa inferencia entre regiones, un perfil geográfico de la UE para que las solicitudes permanezcan dentro de regiones de la UE.

### Ejemplo resuelto: asignar cada carga de trabajo y comparar su costo

La aseguradora debería iniciar el resumidor de reclamaciones con Amazon Bedrock bajo demanda si el volumen es incierto. Así evita pagar por capacidad aprovisionada mientras el equipo aún mide el tamaño de las solicitudes y la calidad de salida. Si las reclamaciones antiguas pueden esperar a una tarea programada, la inferencia por lotes es una opción para ese atraso. Compara ambas opciones con la misma cantidad de documentos, los totales de tokens y los criterios de aceptación. Un precio menor para el lote solo resulta útil si el plazo de entrega satisface las necesidades de operaciones de reclamaciones.

El grupo de ciencia de datos tiene otro requisito: quiere inspeccionar y experimentar con un modelo abierto. SageMaker JumpStart ofrece una vía para implementar un modelo seleccionado en un endpoint de SageMaker AI. El equipo debería incluir las horas del endpoint en la estimación, ya que puede generar cargos mientras está inactivo. La detención automática de endpoints de desarrollo reduce el tiempo de ejecución sin uso, mientras que la disponibilidad de producción requiere un diseño y una revisión de costos aparte.

Para el agente de la mesa de servicio, Strands Agents puede definir la lógica del agente y AgentCore puede ejecutarlo y operarlo. Gateway puede exponer la API de tickets como herramienta. El equipo de plataforma sigue siendo responsable de los permisos, las comprobaciones de identidad y la política de acciones para crear tickets. Para los analistas que necesitan un espacio de trabajo orientado al negocio, Amazon Quick encaja mejor que crear un agente personalizado solo para ofrecer acceso en lenguaje natural.

La revisión mensual debería registrar los tokens reales de entrada y salida, el volumen por lotes, las horas del endpoint y el tiempo de respuesta. Si el uso interactivo se vuelve estable, compara el gasto medido bajo demanda con el compromiso necesario de Provisioned Throughput. Comprueba la disponibilidad del modelo y el requisito de datos en la UE de la aseguradora antes de elegir una Region o un perfil de inferencia entre regiones. La recomendación se basa en los horarios de la carga de trabajo, las necesidades de control y el uso medido, en lugar de elegir un servicio para todos los equipos.

:::predict El equipo de reclamaciones puede esperar hasta la noche para procesar un atraso, pero las reclamaciones nuevas necesitan una respuesta interactiva y el volumen mensual aún es incierto. ¿Qué opciones de inferencia se ajustan a estas dos cargas de trabajo?
Usar el modo bajo demanda para las reclamaciones nuevas y evaluar la inferencia por lotes para el atraso, ya que allí se aceptan resultados diferidos. Mide ambas opciones con volúmenes reales de tokens y el plazo límite del atraso. No te comprometas con Provisioned Throughput hasta que la demanda interactiva sea lo bastante estable como para justificar el pago por hora de la capacidad.
:::
```oca-lab
{
  "id": "aif23-service-cost-branch-001",
  "type": "branch",
  "title": "Ajustar el tiempo de la carga de trabajo al costo del servicio",
  "start": "claims-timing",
  "nodes": {
    "claims-timing": {
      "prompt": "La aseguradora tiene reclamaciones nuevas interactivas y un atraso grande que puede procesarse durante la noche. El volumen mensual aún no es predecible. ¿Cómo debería iniciar la comparación de costos el responsable de plataforma?",
      "choices": [
        {
          "label": "Procesar las solicitudes interactivas bajo demanda y comparar la inferencia por lotes para el atraso nocturno.",
          "verdict": "best",
          "outcome": "Cada carga de trabajo se ajusta a su plazo de respuesta mientras se mide el uso.",
          "explain": "El modo bajo demanda evita comprometerse con capacidad y el procesamiento por lotes se adapta al trabajo que puede esperar.",
          "next": "endpoint-hours"
        },
        {
          "label": "Comprar Provisioned Throughput para ambas cargas de trabajo antes de medir la demanda.",
          "verdict": "avoid",
          "outcome": "La aseguradora podría pagar por capacidad que la carga incierta no utiliza.",
          "explain": "Es difícil justificar un compromiso fijo por hora antes de que el volumen sea estable."
        }
      ]
    },
    "endpoint-hours": {
      "prompt": "Los científicos de datos implementan un modelo abierto en un endpoint de SageMaker AI para hacer experimentos durante el día. El endpoint permanece activo por la noche sin solicitudes. ¿Qué debe incluir la recomendación de costos?",
      "choices": [
        {
          "label": "Incluir las horas del endpoint y establecer un horario de detención aprobado para el uso de desarrollo.",
          "verdict": "best",
          "outcome": "La estimación refleja el tiempo de capacidad y elimina tiempo de inactividad evitable.",
          "explain": "Las horas del endpoint forman parte del costo aunque no se ejecute ningún experimento."
        },
        {
          "label": "Contar solo los tokens generados mientras un científico usa el modelo.",
          "verdict": "avoid",
          "outcome": "La estimación omite los cargos por el tiempo de inactividad del endpoint.",
          "explain": "La capacidad de un endpoint autogestionado puede facturarse por hora de instancia incluso sin tráfico."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Comprar Rendimiento aprovisionado para un piloto.** Los compromisos son adecuados para un volumen estable y comprobado; empiece bajo demanda.
- **Usar llamadas en tiempo real para grandes backlogs.** La inferencia por lotes es más barata cuando los resultados pueden esperar.
- **Dejar encendidos los endpoints de SageMaker AI.** Los endpoints autoalojados se cobran por hora incluso sin tráfico.
- **Suponer que todos los modelos están en todas las regiones.** Revisa la disponibilidad de modelos y la residencia de datos antes de diseñar.
- **Olvidar la parte de seguridad que corresponde al cliente.** AWS protege la nube; usted protege sus datos, accesos y aplicación.
:::

:::exam-lens Enfoque del examen
- Asociar una necesidad con Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick o Kiro.
- Explicar las ventajas de los servicios administrados de IA generativa: menor barrera, rapidez, eficiencia y costo.
- Describir los beneficios de seguridad, cumplimiento y responsabilidad compartida de la infraestructura de AWS.
- Comparar los costos de bajo demanda, por lotes, de Rendimiento aprovisionado y de modelos personalizados, y el efecto de la latencia, la disponibilidad y la región.
:::

## Resumen

- Bedrock es la vía administrada hacia muchos FM; SageMaker AI y JumpStart dan control total sobre modelos abiertos.
- AgentCore opera los agentes; Strands Agents los construye; Amazon Quick atiende a usuarios de negocio; Kiro atiende a desarrolladores.
- Lo bajo demanda cobra por token, el lote es más barato para trabajo sin conexión, y el Rendimiento aprovisionado compra capacidad fija por hora.
- Los modelos personalizados añaden costo de entrenamiento y almacenamiento; los endpoints autoalojados cobran mientras están inactivos.
- Las decisiones de región, disponibilidad y latencia cambian la factura.
