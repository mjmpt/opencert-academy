---
id: aif-l-1.2
exam: aif-c01
lang: es
title: "Casos prácticos de IA, cuándo no usar IA y cómo elegir la técnica de ML"
summary: "Dónde la IA aporta valor, cuándo una regla o un informe supera a un modelo, y cómo relacionar una pregunta de negocio con regresión, clasificación o agrupamiento."
---

## Escenario

Una empresa de logística tiene una lista de "ideas de IA" con doce elementos tras un taller de estrategia. El director de sistemas pide al equipo de arquitectura que las clasifique antes de la próxima reunión de dirección. Algunas ideas encajan bien: predecir cuántos paquetes recibirá cada depósito la semana que viene, marcar paquetes dañados a partir de imágenes de cámaras de la cinta transportadora, agrupar clientes según su comportamiento de envío. Otras son dudosas: "usar IA para calcular el IVA de las facturas", "usar IA para decidir qué conductor puede legalmente conducir esta noche" y "usar IA para el informe mensual de ingresos". El equipo necesita una forma clara de decir sí, no o "usa algo más sencillo", y, para cada sí, saber qué técnica de ML aplica.

## Lo que necesita saber
### Dónde aportan valor la IA y el ML

La guía del examen nombra tres tipos generales de valor:

- **Asistir decisiones humanas.** El modelo ordena, puntúa o sugiere, y una persona decide. Un gestor de siniestros ve una puntuación de riesgo de fraude; un médico ve una zona resaltada en una radiografía.
- **Escalabilidad.** Un modelo puede revisar cada transacción, cada imagen o cada ticket de soporte, a cualquier hora, algo que ningún equipo puede hacer a mano.
- **Automatización.** Las tareas repetitivas de juicio, como enrutar correos a la cola correcta o extraer campos de formularios, pueden ejecutarse sin una persona en los casos rutinarios.

La IA encaja mejor cuando el problema tiene un **patrón oculto en los datos**, las reglas son demasiadas o demasiado difusas para escribirlas a mano, existen **datos de buena calidad** en cantidad suficiente, y es aceptable una respuesta probabilística que acierta la mayoría de las veces.

### Cuándo la IA no es la herramienta adecuada

- **Se requiere un resultado exacto y específico.** El IVA se define por ley como una fórmula. Un motor de reglas o un cálculo sencillo da la respuesta exacta siempre. Un modelo da una predicción que normalmente es aproximada, y eso no basta.
- **Las reglas son conocidas y estables.** La normativa sobre horas de conducción son reglas escritas. Codifíquelas; no entrene un modelo para adivinarlas.
- **El costo supera el beneficio.** Un modelo necesita recopilar datos, etiquetarlos, entrenarlo, alojarlo, monitorizarlo y reentrenarlo. Si la ganancia del negocio es pequeña, un **análisis de costo-beneficio** dirá que no.
- **No hay datos suficientes o los datos son malos.** Un modelo entrenado con veinte ejemplos o con un historial sesgado no ayudará.
- **Se exige explicabilidad total y el modelo no puede proporcionarla.** Algunas decisiones reguladas necesitan una razón clara que una persona pueda comprobar.
- **Un informe responde la pregunta.** Los ingresos mensuales son una suma sobre datos conocidos. Un panel de control o una consulta SQL lo resuelven, sin ninguna predicción de por medio.

### Las tres técnicas básicas

| Técnica | Salida | Tipo de aprendizaje | Pregunta de ejemplo |
|---|---|---|---|
| Regresión | Un número en una escala continua | Supervisado | ¿Cuántos paquetes recibirá el depósito 7 el próximo lunes? |
| Clasificación | Una categoría (binaria o multiclase) | Supervisado | ¿Este paquete está dañado o íntegro? ¿A cuál de cinco colas debe ir este correo? |
| Agrupamiento | Grupos de elementos similares, sin etiquetas dadas | No supervisado | ¿Qué grupos naturales existen entre nuestros clientes empresariales? |

- La **regresión** predice una cantidad: un precio, una cifra de demanda, un tiempo de entrega. El **pronóstico** es regresión sobre datos de series temporales.
- La **clasificación** predice una etiqueta. La clasificación **binaria** tiene dos clases (fraude o no fraude). La **multiclase** tiene más de dos (¿a qué categoría de producto pertenece?).
- El **agrupamiento** agrupa registros por similitud sin que se le indiquen los grupos de antemano. Después, marketing les pone nombre y los usa.

### Aplicaciones reales que conviene reconocer

- **Visión por computadora**: detección de defectos en una línea de producción, lectura de matrículas, conteo de personas en una tienda.
- **NLP**: sentimiento de reseñas, extracción de nombres y fechas de contratos, clasificación de tickets de soporte.
- **Reconocimiento de voz**: convertir grabaciones de llamadas en texto para búsqueda y cumplimiento normativo.
- **Sistemas de recomendación**: "los clientes que compraron esto también compraron", el siguiente video que ver. Amazon Personalize es el servicio administrado de AWS.
- **Detección de fraude**: puntuar pagos, reclamaciones de seguros o altas de cuentas.
- **Pronósticos**: demanda, dotación de personal, carga de energía.
- **Bases de conocimiento**: responder preguntas a partir de documentos de la empresa con un modelo de IA generativa fundamentado en esos documentos.
- **IA agéntica**: un asistente que completa una tarea de varios pasos, como reprogramar una entrega, llamando a sistemas en nombre del usuario.

## Cómo funciona en la práctica

El equipo de arquitectura construye una tabla de clasificación para la reunión de dirección.

```text
Clasificación del backlog de IA (reunión de dirección, semana 47)

ID  Idea                                Veredicto    Técnica / alternativa
01  Paquetes por depósito la semana     SÍ           Regresión (pronóstico de series temporales)
02  Paquete dañado en imagen de cámara  SÍ           Clasificación (visión por computadora)
03  Agrupar clientes por comportamiento SÍ           Agrupamiento (no supervisado)
04  Calcular IVA de facturas            NO           Motor de reglas: fórmula legal exacta
05  Conductor legalmente apto esta noche NO          Motor de reglas sobre normativa de horas
06  Informe mensual de ingresos         NO           Consulta SQL + panel de control
07  Enrutar correos de soporte a colas  SÍ           Clasificación multiclase (NLP)
08  Predecir tiempo de entrega por paquete SÍ        Regresión
09  Sugerir servicios extra en la caja  SÍ           Sistema de recomendación
10  Asistente de chat para seguimiento  SÍ           IA generativa fundamentada en la API de seguimiento
11  Detectar uso inusual de tarjetas de combustible SÍ Detección de anomalías / clasificación
12  Sustituir a los despachadores      NO POR AHORA Empezar con apoyo a la decisión y medir
```

### Cómo decidió el equipo

Para cada idea se hicieron cuatro preguntas, en orden. ¿La respuesta está definida por una regla o fórmula exacta? Si es así, no hace falta ML. ¿Existen datos históricos suficientes con las etiquetas necesarias? Si no, empezar por recopilar datos. ¿Es aceptable una respuesta probabilística, con una persona o un plan de respaldo para los errores? Si no, replantear. ¿La ganancia esperada cubre el costo total de construir y operar el modelo? Solo entonces eligieron la técnica según la forma de la salida: un número significa regresión, una categoría significa clasificación, y grupos desconocidos significan agrupamiento.

### Una comprobación rápida de costo-beneficio para la idea 02

```text
Paquetes dañados que se pasan por alto hoy:  unos 1.200 al mes
Costo medio de reclamación por paquete:      40 (unidades monetarias)
Pérdida mensual:                             48.000
Costo estimado del modelo (cámaras amortizadas, alojamiento, monitorización): 9.000 al mes
Tasa de detección esperada en el piloto:     70 por ciento -> ahorra unos 33.600
Beneficio neto mensual:                      unos 24.600 -> seguir con el piloto
```

Estas cifras son estimaciones, pero escribirlas convierte "la IA suena bien" en una decisión que el comité puede comprobar después del piloto.

## Errores comunes

- **Usar ML donde existe una fórmula.** Los impuestos, los intereses y los umbrales legales necesitan respuestas exactas. Use reglas.
- **Confundir regresión con clasificación.** Si la salida es un número en una escala, es regresión, aunque después lo redondees.
- **Tratar el agrupamiento como clasificación.** El agrupamiento no tiene etiquetas de antemano. Si ya conoce las categorías y tiene ejemplos etiquetados, es clasificación.
- **Saltarse el análisis de costo-beneficio.** Un modelo que ahorra menos de lo que cuesta ejecutarlo es un proyecto fallido, por muy preciso que sea.
- **Prometer automatización total desde el primer día.** Empiece asistiendo decisiones humanas, mida la tasa de error y después automatice los casos rutinarios.

## Enfoque del examen

- Reconocer cuándo la IA y el ML aportan valor: apoyo a la decisión, escala y automatización.
- Reconocer cuándo no: se necesitan resultados exactos, reglas conocidas, datos pobres, costo por encima del beneficio.
- Elegir regresión, clasificación o agrupamiento según la forma de la respuesta y si existen etiquetas.
- Asociar aplicaciones con nombre (visión, NLP, voz, recomendaciones, fraude, pronósticos, bases de conocimiento, agentes) con problemas de ejemplo.

## Resumen

- La IA ayuda a las personas a decidir, escala la revisión a todos los datos y automatiza el juicio rutinario.
- Si la respuesta debe ser exacta o las reglas son conocidas, usa reglas o un informe, no un modelo.
- La regresión predice números, la clasificación predice categorías, el agrupamiento encuentra grupos sin etiquetar.
- El pronóstico es regresión sobre el tiempo; las recomendaciones, la puntuación de fraude y la visión son patrones aplicados habituales.
- Pondere siempre el costo total de un modelo frente al beneficio del negocio antes de construirlo.
