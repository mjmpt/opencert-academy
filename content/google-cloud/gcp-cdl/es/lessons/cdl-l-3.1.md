---
id: cdl-l-3.1
exam: gcp-cdl
lang: es
title: "Fundamentos de IA y ML: definiciones, IA agéntica, valor de negocio, calidad de datos e IA responsable"
summary: "En qué se diferencian la IA, el ML, la IA generativa, la analítica de datos y la inteligencia de negocios, dónde la IA agéntica cambia el trabajo, qué problemas resuelve el ML, por qué la calidad de los datos decide el éxito y por qué importan la IA explicable y la IA responsable."
---

## Escenario

Un banco mediano aprueba préstamos a pequeñas empresas con un manual de 400 reglas escritas a mano. Las reglas no detectan nuevos patrones de fraude, rechazan a buenos clientes que no encajan en categorías antiguas y nadie entiende del todo cómo interactúan. El jefe de préstamos quiere "usar IA", la responsable de cumplimiento teme decisiones injustas y el equipo de datos dice que la mitad de las solicitudes tienen campos vacíos. Un comité directivo se reúne con un solo punto en la agenda: "¿Qué puede hacer realmente la IA por los préstamos, y qué debe cumplirse antes de confiar en ella?"

Este objetivo cubre el vocabulario, los casos de negocio, la calidad de los datos y la IA responsable. Se trata de criterio, no de matemáticas.

## Lo que necesita saber
### Cinco términos que el examen distingue

- **Inteligencia artificial (IA)**: el campo amplio de crear sistemas que hacen tareas que normalmente requieren inteligencia humana, como entender el lenguaje, reconocer imágenes o tomar decisiones.
- **Machine learning (ML)**: una parte de la IA en la que los sistemas aprenden patrones de los datos en lugar de seguir reglas escritas por una persona. Muéstrele al sistema miles de préstamos pasados con sus resultados, y aprende qué patrones predicen el pago.
- **IA generativa (gen AI)**: IA que crea contenido nuevo, como texto, imágenes, código o audio, a partir de patrones aprendidos de grandes cantidades de datos. Los grandes modelos de lenguaje como Gemini son generativos.
- **Analítica de datos**: examinar datos para encontrar patrones y responder preguntas, como "¿qué regiones tienen más pagos atrasados?". Describe y explica; no necesariamente aprende ni predice.
- **Inteligencia de negocios (BI)**: las herramientas y prácticas que convierten los datos en reportes y dashboards para quienes deciden, como un dashboard semanal de préstamos en Looker.

Una prueba rápida: si un sistema escribe un resumen, es IA generativa. Si predice un número o una clase a partir de patrones aprendidos, es ML. Si una persona arma un gráfico para responder una pregunta, es analítica y BI.

### Cómo la IA agéntica cambia el trabajo

Los sistemas de **IA agéntica** persiguen objetivos con cierta autonomía: planifican pasos, usan herramientas y datos y toman acciones, con supervisión humana. La guía del examen menciona áreas donde los agentes cambian el trabajo:

- **Productividad de los empleados**: los agentes redactan documentos, resumen reuniones y completan formularios.
- **Atención al cliente**: los agentes responden preguntas, revisan el estado de una cuenta y pasan los casos complejos a personas.
- **Experiencias de venta**: los agentes investigan prospectos y personalizan ofertas.
- **Innovación de productos**: los agentes ayudan a los equipos a crear prototipos y probar ideas más rápido.
- **Operaciones**: los agentes vigilan sistemas, abren tickets y aplican correcciones rutinarias.
- **Investigación**: los agentes buscan, leen y comparan grandes volúmenes de información.

En el banco, un agente de recepción de préstamos podría reunir los documentos del solicitante, revisar que estén completos y preparar un expediente para el analista de crédito.

### Beneficios de la oferta de IA de Google Cloud

La guía enumera las fortalezas que Google afirma tener: la mejor infraestructura para IA (AI Hypercomputer con GPUs y TPUs), una nube de datos lista para IA (BigQuery y servicios relacionados), modelos propios (1P) sofisticados como Gemini, una plataforma de desarrollo de IA todo en uno (Gemini Enterprise Agent Platform) y agentes y aplicaciones de IA ya creados.

### Problemas que el ML puede resolver

El ML aporta valor donde las reglas son difíciles de escribir o los datos son demasiados para las personas:

- **Reemplazar o simplificar sistemas basados en reglas**: las 400 reglas de préstamos se convierten en un modelo que aprende de los resultados y se reentrena cuando cambian los patrones.
- **Obtener insights de grandes conjuntos de datos**, estructurados (transacciones) y no estructurados (correos, documentos escaneados, imágenes).
- **Escalar decisiones de negocio**: un modelo puede evaluar miles de solicitudes por hora con una lógica constante.

Los buenos candidatos para ML tienen un objetivo claro, suficientes datos históricos relevantes y una decisión que se repite a menudo.

### La calidad de los datos decide el éxito

Un modelo aprende lo que muestran los datos, incluidos los errores. La guía enumera seis dimensiones de la calidad de los datos:

| Dimensión | Pregunta que hace | Ejemplo de problema en préstamos |
|---|---|---|
| Completitud | ¿Están todos los datos necesarios? | La mitad de las solicitudes no tiene ingresos anuales |
| Unicidad | ¿Cada registro aparece una sola vez? | El mismo solicitante aparece tres veces |
| Oportunidad | ¿Los datos son lo bastante recientes? | Los puntajes de crédito tienen un año |
| Validez | ¿Los datos siguen el formato y las reglas esperadas? | Fechas en tres formatos, montos de préstamo negativos |
| Exactitud | ¿Los datos reflejan la realidad? | Códigos de industria mal escritos a mano |
| Consistencia | ¿Los datos coinciden entre sistemas? | El CRM y el sistema de préstamos muestran direcciones distintas |

Una calidad pobre produce predicciones pobres, resultados injustos y pérdida de confianza. Corregir los datos suele llevar más tiempo que construir el modelo, y vale la pena.

### IA explicable y responsable

- **IA explicable** significa que las personas pueden entender por qué un modelo llegó a un resultado, por ejemplo qué factores subieron o bajaron el puntaje de un préstamo. Los reguladores, los clientes y el personal suelen necesitar esa explicación.
- **IA responsable** significa diseñar y usar una IA justa, segura, con rendición de cuentas, privada y transparente. Google publica principios de IA y prácticas de IA responsable con este fin.

Las implicaciones para el negocio son concretas. Un modelo injusto o que no se puede explicar puede traer multas regulatorias, demandas, daño a la reputación y pérdida de la confianza de los clientes. Un enfoque responsable incluye probar sesgos, mantener a personas en el proceso para decisiones de alto impacto, documentar datos y modelos y monitorear los resultados después del lanzamiento.

## Cómo funciona en la práctica

El comité directivo redacta una lista de verificación de preparación antes de construir cualquier modelo.

```text
AI readiness: small business lending
Goal        Predict repayment risk to assist (not replace) underwriters
Type        ML classification (repay / default); gen AI for file summaries
Data        5 years of applications + outcomes
Quality fixes before training
  completeness  backfill revenue from tax docs, or exclude field
  uniqueness    merge duplicate applicants by tax ID
  timeliness    refresh credit data at application time
  validity      enforce one date format, reject negative amounts
  consistency   CRM is master for addresses
Responsible AI
  bias test by region, business age, owner demographics (where lawful)
  explanation of top factors shown to underwriter for every score
  human decision for all declines; appeal path for applicants
  monthly monitoring for drift
Success     fewer defaults, faster decisions, no rise in complaints
```

### Qué cambia para el banco

Los analistas de crédito reciben un puntaje de riesgo con los motivos principales, además de un resumen generado de cada expediente. Ellos siguen tomando la decisión. Las aprobaciones de los casos claros ocurren más rápido; los casos dudosos reciben más atención humana. Cumplimiento puede mostrar a los reguladores cómo se toman las decisiones.

### Por qué la lista va primero

El comité resiste la presión de "probar un modelo y ya". Si los datos tienen huecos, el modelo los aprenderá. Si nadie puede explicar un rechazo, el banco no puede defenderlo. Hacer este trabajo primero es lo que separa un proyecto de IA útil de un experimento caro.

## Errores comunes

- **Usar IA y ML como sinónimos.** El ML es una parte de la IA; la IA generativa es un tipo de IA.
- **Llamar IA a un dashboard.** Los reportes y gráficos son analítica y BI, salvo que un modelo aprenda o genere.
- **Entrenar con datos sucios.** Los registros incompletos, duplicados o desactualizados producen resultados erróneos e injustos.
- **Omitir la explicación en decisiones de alto impacto.** Préstamos, contratación y salud necesitan decisiones que las personas puedan explicar.
- **Dejar que los agentes actúen sin supervisión.** Mantenga a personas en el proceso donde los errores salen caros.

## Enfoque del examen

- Distingue IA, ML, IA generativa, analítica de datos e inteligencia de negocios.
- Reconoce cómo la IA agéntica cambia la productividad, la atención, las ventas, la innovación, las operaciones y la investigación.
- Identifique buenos casos de uso de ML: reemplazar reglas, obtener insights de grandes datos, escalar decisiones.
- Nombre las seis dimensiones de la calidad de los datos y por qué importan.
- Explique el riesgo de negocio de una IA que no es explicable ni responsable.

## Resumen

- La IA es el campo amplio; el ML aprende de los datos; la IA generativa crea contenido.
- La analítica y la BI describen y reportan; no tienen que aprender.
- La IA agéntica planifica y actúa hacia objetivos con supervisión humana.
- El ML reemplaza reglas complejas, encuentra insights en grandes datos y escala decisiones.
- Calidad de datos: completitud, unicidad, oportunidad, validez, exactitud, consistencia.
- La IA responsable y explicable protege a los clientes, la confianza y el cumplimiento.
