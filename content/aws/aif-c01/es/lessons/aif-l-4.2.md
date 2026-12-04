---
id: aif-l-4.2
exam: aif-c01
lang: es
title: "Modelos transparentes y explicables: herramientas, compromisos y diseño centrado en las personas"
summary: "La diferencia entre modelos transparentes y opacos, las herramientas que los documentan y explican (SageMaker Model Cards, evaluaciones de Bedrock, Clarify, modelos abiertos y licencias), el compromiso entre interpretabilidad y rendimiento, y el diseño centrado en las personas para la IA explicable."
---

## Escenario

Una entidad de crédito al consumo deniega en línea una solicitud de préstamo. La cliente reclama ante el regulador que "un ordenador dijo que no y nadie me supo explicar por qué". El regulador pide a la entidad que demuestre cómo llega el modelo de crédito a sus decisiones, con qué datos se entrenó, cómo se probó y qué se dice a los clientes. El equipo de riesgo de modelos de la entidad descubre que la documentación del modelo es una presentación de diapositivas de hace dos años, y que la carta al cliente solo dice "su solicitud no cumplió nuestros criterios". La responsable de riesgo de modelos debe corregir tanto las pruebas como la experiencia del cliente.

## Lo que necesita saber
### Transparente y explicable frente a opaco

- Un modelo **transparente** es aquel cuyo funcionamiento puede inspeccionarse y entenderse: puede ver cómo las entradas conducen a las salidas. Un árbol de decisión corto o un modelo lineal con pocas características es transparente: cada peso o regla puede leerse.
- Un modelo **explicable** es aquel para el que puede dar una razón útil de una salida concreta, aunque el modelo en sí sea complejo. Las herramientas de explicación estiman qué entradas pesaron más en una decisión.
- Un modelo **opaco** (caja negra), como una red neuronal profunda o un modelo fundacional grande, tiene millones o miles de millones de parámetros. Nadie puede leer su razonamiento directamente.

La transparencia también abarca el **proceso**: qué datos se usaron, quién construyó el modelo, cómo se probó, cuáles son sus límites y quién lo aprobó.

### Por qué importa

- **Regulación**: las decisiones de crédito, seguros, contratación y sanidad suelen exigir una razón que la persona pueda entender.
- **Confianza**: los clientes y el personal aceptan decisiones que pueden entender.
- **Depuración**: las explicaciones revelan cuándo un modelo se apoya en una característica equivocada o injusta.
- **Responsabilidad**: los modelos documentados tienen responsables y aprobaciones.

### Herramientas de transparencia y explicabilidad

| Herramienta | Qué aporta |
|---|---|
| Amazon SageMaker Model Cards | Un único lugar para documentar un modelo: uso previsto, calificación de riesgo, detalles del entrenamiento, resultados de evaluación, responsables, aprobaciones |
| Amazon SageMaker Clarify | Atribuciones de características basadas en SHAP (valores de Shapley) para modelos completos y predicciones individuales, además de gráficos de dependencia parcial (ya no está abierto a nuevos clientes) |
| Evaluaciones de Amazon Bedrock | Resultados de evaluación documentados y repetibles para FM y bases de conocimiento |
| Modelos de código abierto | Pesos y arquitectura publicados que puede inspeccionar y probar |
| Datos abiertos y documentación | Información publicada sobre las fuentes de datos de entrenamiento |
| Licencias | Condiciones claras sobre cómo puede usarse un modelo y sus salidas |

**SHAP** se basa en el valor de Shapley de la teoría de juegos cooperativos. Asigna a cada característica un valor de importancia para una predicción concreta, por ejemplo "la relación deuda-ingresos bajó esta puntuación más que nada".

### Los compromisos

- **Interpretabilidad frente a rendimiento**: los modelos más simples y transparentes son más fáciles de explicar, pero pueden ser menos exactos con datos complejos. Los modelos complejos pueden puntuar más alto, pero son más difíciles de explicar. Mida ambos: si un modelo transparente está dentro de un margen aceptable del complejo, el transparente puede ser la mejor opción para una decisión regulada.
- **Seguridad frente a transparencia**: publicar todos los detalles de las barreras de protección o de los datos de entrenamiento de un modelo puede ayudar a los atacantes a saltárselas o a exponer datos privados. Parte de la transparencia se ofrece a los auditores y no al público.
- **Las explicaciones son aproximaciones**: las atribuciones de características describen el comportamiento del modelo; no son una prueba de causalidad.

### Diseño centrado en las personas para la IA explicable

- **Transparencia en la decisión de IA**: informe a las personas de cuándo interviene la IA y de qué decidió, en lenguaje sencillo, con las razones principales.
- **Explicaciones accionables**: diga qué cambiaría el resultado ("un saldo menor en la tarjeta de crédito mejoraría su resultado"), no una lista de elementos internos del modelo.
- **Mecanismos de retroalimentación del usuario**: permite que los usuarios cuestionen, corrijan o recurran una decisión, y envía esa retroalimentación a una persona y de vuelta a la mejora del modelo.
- **Nivel de detalle adecuado para cada audiencia**: los clientes necesitan razones sencillas; los auditores necesitan documentación completa y resultados de pruebas.
- **Supervisión humana**: una persona puede revisar y anular las decisiones de alto impacto.

## Cómo funciona en la práctica

El equipo de riesgo de modelos rehace las pruebas y la carta al cliente.

```text
Modelo de crédito: paquete de transparencia (solicitud del regulador REG-88)

SageMaker Model Card: credit-score-v7
  Uso previsto       Préstamos personales sin garantía de hasta 25.000; no para hipotecas
  Calificación riesgo Alto
  Datos de entrenamiento  Solicitudes de 2019-2025, 1,2 M de filas; fuentes y exclusiones enumeradas
  Características     24 (sin atributos protegidos; revisión de proxies adjunta)
  Algoritmo          Árboles con gradient boosting
  Evaluación         AUC 0,81 en el conjunto reservado de 2025; resultados por subgrupo de edad y género
  Explicabilidad     Atribuciones SHAP calculadas por decisión y conservadas 7 años
  Responsable / aprobador  Modelización de riesgo de crédito / Comité de riesgo de modelos, 2026-03-14
  Limitaciones       Los expedientes de crédito finos puntúan con menos fiabilidad; estos casos pasan a revisión manual

Comparativa archivada
  Regresión logística (transparente): AUC 0,78
  Boosted trees + SHAP (elegido):     AUC 0,81
  Justificación: la ganancia se consideró material; la explicabilidad se cumple con SHAP por decisión
```

### La nueva carta al cliente

```text
No hemos podido aprobar su solicitud de préstamo del 12 de noviembre.
Los principales motivos fueron:
  1. Los saldos de sus tarjetas de crédito son altos en comparación con sus ingresos.
  2. Ha tenido dos pagos atrasados en los últimos 12 meses.
Lo que podría ayudar: reducir los saldos de las tarjetas o acumular un historial más largo de pagos puntuales.
Puede pedir que un miembro de nuestro equipo revise esta decisión: responda a esta carta
o llámenos. Una persona, no el ordenador, revisará su caso.
```

Los motivos proceden de las principales atribuciones SHAP de esa solicitud, traducidas a lenguaje sencillo. La vía de recurso es un mecanismo de retroalimentación del usuario: cada recurso se registra, lo revisa una persona, y los resultados alimentan la revisión trimestral del modelo.

### Lo que recibe el regulador

El model card, los resultados de evaluación y por subgrupo, una muestra de decisiones con sus atribuciones, la plantilla de la carta y las estadísticas de recursos. Cada pieza responde a una de las preguntas del regulador.

## Errores comunes

- **Suponer que explicable significa transparente.** Un modelo complejo puede explicarse decisión a decisión sin ser transparente en conjunto.
- **Elegir el modelo más preciso sin valorar la explicabilidad.** En decisiones reguladas, una pequeña ganancia de precisión puede no justificar un modelo opaco.
- **Explicaciones llenas de jerga.** Los clientes necesitan razones sencillas y accionables.
- **No tener un canal de retroalimentación.** Los usuarios deben poder cuestionar y recurrir las decisiones.
- **Documentación que nunca se actualiza.** Mantenga los model cards al día con cada versión.

## Enfoque del examen

- Distinguir modelos transparentes, explicables y opacos.
- Identificar herramientas: SageMaker Model Cards, evaluaciones de Bedrock, Clarify, modelos de código abierto, documentación de datos y licencias.
- Explicar los compromisos entre interpretabilidad y rendimiento, y entre seguridad y transparencia.
- Describir los principios de diseño centrado en las personas: transparencia de la decisión y mecanismos de retroalimentación del usuario.

## Resumen

- Los modelos transparentes pueden leerse directamente; los modelos explicables pueden dar razones de cada salida.
- Los Model Cards documentan en un solo lugar el propósito, los datos, la evaluación, los responsables y los límites.
- Las atribuciones de características SHAP explican qué entradas impulsaron una predicción.
- Pondere la interpretabilidad frente al rendimiento, y la transparencia frente a la seguridad.
- Diga a las personas cuándo decide la IA, déles razones sencillas y ofrézcales una vía para recurrir.
