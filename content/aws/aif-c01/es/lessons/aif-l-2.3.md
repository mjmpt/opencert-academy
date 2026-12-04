---
id: aif-l-2.3
exam: aif-c01
lang: es
title: "Servicios e infraestructura de AWS para construir aplicaciones de IA generativa, y sus compromisos de costo"
summary: "Qué servicio de AWS encaja con cada necesidad de IA generativa (Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick, Kiro), por qué ayudan los servicios administrados, y cómo cambian el costo la inferencia bajo demanda, por lotes, el rendimiento aprovisionado, las regiones y los modelos personalizados."
---

## Escenario

Una aseguradora de tamaño mediano tiene aprobadas cuatro ideas de IA generativa y un equipo de plataforma pequeño. Siniestros quiere un resumidor de documentos. El equipo de ciencia de datos quiere experimentar con un modelo de pesos abiertos que pueda inspeccionar. TI quiere un agente interno que abra tickets de mesa de servicio. Los analistas de negocio quieren hacer preguntas sobre sus datos en lenguaje natural. El responsable de la plataforma debe recomendar qué servicios de AWS usar, y el socio de finanzas quiere un modelo de costos antes de que nada entre en producción: "¿Qué pagamos, cuándo, y qué pasa con la factura si el uso se duplica?"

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

## Errores comunes

- **Comprar Rendimiento aprovisionado para un piloto.** Los compromisos son adecuados para un volumen estable y comprobado; empiece bajo demanda.
- **Usar llamadas en tiempo real para grandes backlogs.** La inferencia por lotes es más barata cuando los resultados pueden esperar.
- **Dejar encendidos los endpoints de SageMaker AI.** Los endpoints autoalojados se cobran por hora incluso sin tráfico.
- **Suponer que todos los modelos están en todas las regiones.** Revisa la disponibilidad de modelos y la residencia de datos antes de diseñar.
- **Olvidar la parte de seguridad que corresponde al cliente.** AWS protege la nube; usted protege sus datos, accesos y aplicación.

## Enfoque del examen

- Asociar una necesidad con Bedrock, SageMaker AI, JumpStart, AgentCore, Strands Agents, Amazon Quick o Kiro.
- Explicar las ventajas de los servicios administrados de IA generativa: menor barrera, rapidez, eficiencia y costo.
- Describir los beneficios de seguridad, cumplimiento y responsabilidad compartida de la infraestructura de AWS.
- Comparar los costos de bajo demanda, por lotes, de Rendimiento aprovisionado y de modelos personalizados, y el efecto de la latencia, la disponibilidad y la región.

## Resumen

- Bedrock es la vía administrada hacia muchos FM; SageMaker AI y JumpStart dan control total sobre modelos abiertos.
- AgentCore opera los agentes; Strands Agents los construye; Amazon Quick atiende a usuarios de negocio; Kiro atiende a desarrolladores.
- Lo bajo demanda cobra por token, el lote es más barato para trabajo sin conexión, y el Rendimiento aprovisionado compra capacidad fija por hora.
- Los modelos personalizados añaden costo de entrenamiento y almacenamiento; los endpoints autoalojados cobran mientras están inactivos.
- Las decisiones de región, disponibilidad y latencia cambian la factura.
