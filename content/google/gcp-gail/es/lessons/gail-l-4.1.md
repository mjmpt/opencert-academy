---
id: gail-l-4.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-4.1
lang: es
title: Implementar una solución de IA generativa desde la necesidad de negocio hasta los KPI
summary: Cómo alinear los requisitos de negocio y las restricciones técnicas con apps prediseñadas, compilaciones o ajuste de modelos en Agent
  Platform, y después integrar y medir el impacto.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini/enterprise/docs/choose-product
  title: Gemini Notebook for business, Gemini Enterprise, or both?
  checked: 2026-12-06
  expect:
  - Gemini Notebook for business
  - Enterprise-wide data search
- url: https://docs.cloud.google.com/gemini/enterprise/docs/use-cases/example-use-cases
  title: Example use cases
  checked: 2026-12-06
  expect:
  - building AI agents and automating
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
  title: Introduction to tuning
  checked: 2026-12-06
  expect:
  - Parameter-efficient tuning
  - Supervised fine-tuning
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/agent-evaluation
  title: Agent evaluation
  checked: 2026-12-06
  expect:
  - Define eval cases
  - Run inferences
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/beginners-guide
  title: Generative AI beginner's guide
  checked: 2026-12-06
  expect:
  - prompt design
  - model tuning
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
Durante una revisión presupuestaria anual, una empresa global de transporte de mercancías quiere lanzar tres iniciativas de IA generativa en noventa días: un espacio de investigación donde los analistas de cumplimiento consultan manuales aduaneros seleccionados, un asistente para toda la empresa que encuentra respuestas en Google Workspace y en herramientas SaaS de terceros mientras automatiza pasos rutinarios de tickets, y un clasificador de alto volumen que extrae códigos estrictos de envío a partir de mensajes de los transportistas. El VP de Operaciones pregunta si la empresa debería crear modelos personalizados con ajuste fino para las tres. El líder de arquitectura debe recomendar el nivel de solución adecuado para cada necesidad, planificar la ruta de integración y definir KPI que demuestren el valor para el negocio.
:::

## Lo que necesita saber

### Requisitos de negocio, restricciones técnicas y tipos de solución

Una implementación exitosa empieza por mapear el problema de negocio, no por elegir primero un modelo. Las soluciones de IA generativa abarcan la generación de texto, la generación de imágenes, la generación de código y los flujos de trabajo personalizados para usuarios en funciones como Finanzas, RR. HH., Legal, Marketing, I+D, Ventas, Software y Soporte.

Antes de seleccionar una oferta de Google Cloud, los líderes sopesan dos grupos de factores:

- **Requisitos de negocio.** Grupo de usuarios objetivo (investigadores individuales frente a personal amplio de la empresa o sistemas automatizados de backend), tolerancia a respuestas fuera del guion, reglas de cumplimiento y qué tan rápido debe el equipo entregar valor.
- **Restricciones técnicas.** Dónde viven los datos de origen (archivos curados frente a aplicaciones SaaS dispersas), formatos de datos (incluidos Excel, CSV e imágenes dentro de PDF complejos), si existen cientos de ejemplos etiquetados, objetivos de latencia y costo continuo de inferencia.

### Elegir la ruta correcta: comprar una solución prediseñada, compilar en Agent Platform o ajustar

Google Cloud ofrece una progresión clara desde las aplicaciones prediseñadas hasta las compilaciones personalizadas en la plataforma y el ajuste de modelos:

- **Asistente de investigación prediseñado: Gemini Notebook for business.** Es la mejor opción cuando personas o equipos pequeños necesitan una única referencia confiable, construida estrictamente a partir de documentos cargados, sitios web y fuentes curadas. Las respuestas se limitan a las fuentes del cuaderno, y los usuarios obtienen artefactos con un clic (preguntas frecuentes, cronologías, guías de estudio) y podcasts de audio interactivos. Los datos de los clientes permanecen bajo control de acceso y no se usan para entrenar modelos externos.
- **Asistente empresarial prediseñado y plataforma de agentes: Gemini Enterprise.** Es la mejor opción cuando los empleados necesitan buscar en todos los datos empresariales (tanto en sistemas de Google como en aplicaciones SaaS de terceros), o cuando los responsables de procesos y de TI quieren crear, desplegar e invocar agentes de IA autónomos para flujos de trabajo de varios pasos entre APIs internas y externas. También analiza Excel, CSV e imágenes dentro de PDF, y se combina con Gemini Notebook for business (incluido en las ediciones Standard y Plus) para que las fuentes empresariales recién descubiertas enriquezcan los cuadernos curados.
- **Desarrollo personalizado en Gemini Enterprise Agent Platform.** Cuando se necesitan aplicaciones o APIs a medida, se empieza en Agent Platform con el diseño de prompts (gestionado en Agent Studio) y se conectan datos externos mediante grounding, RAG y llamadas a funciones (function calling). El prompting requiere una configuración mínima y encaja con prototipos rápidos o casos con pocos datos etiquetados.
- **Ajuste de modelos en Agent Platform.** Conviene pasar al ajuste (tuning) solo cuando el prompting no alcanza los objetivos de calidad, sintaxis o latencia, y se cuenta con datos de entrenamiento adecuados. El ajuste reduce la longitud del prompt, lo que baja la latencia y el costo de inferencia, y produce salidas más consistentes. El ajuste eficiente en parámetros (basado en adaptadores) actualiza un pequeño subconjunto de parámetros de forma rápida y económica, mientras que el ajuste fino completo actualiza todos los parámetros para tareas muy complejas, con un costo de cómputo mayor. Agent Platform ofrece tres métodos: **ajuste fino supervisado (SFT)**, que usa cientos a miles de ejemplos etiquetados para clasificación, extracción y formato estricto; **ajuste por preferencias**, que usa pares de ejemplos elegido frente a rechazado para el tono subjetivo y la utilidad; y **ajuste fino por aprendizaje por refuerzo (RLFT)**, que usa decenas a unos cientos de prompts con hasta 16 funciones de recompensa ponderadas (coincidencia de cadenas, autoevaluador basado en Gemini, ejecución de código Python o comprobaciones en Cloud Run) para mejorar el razonamiento de varios pasos y las tareas verificables de código o SQL. Los puntos de control y el ajuste continuo (`SFT -> RLFT`) permiten combinar el formato estricto con las mejoras de razonamiento.

### Pasos de integración en toda la organización

Seguir la guía para principiantes de Google Cloud y el flujo de trabajo de evaluación de agentes da a los equipos una ruta estructurada desde el prototipo hasta la producción:

1. **Diseñar prompts y conectar datos.** Redactar las instrucciones en Agent Studio y añadir grounding, RAG o llamadas a funciones para que los modelos accedan a datos empresariales actuales en lugar de adivinar.
2. **Aplicar verificaciones de seguridad y de citas.** Activar los filtros de seguridad y la verificación de citas antes de devolver contenido generado a los usuarios.
3. **Evaluar localmente y frente a entornos simulados.** Definir casos de evaluación, ejecutar inferencias para capturar trazas inmutables (entradas, respuestas, llamadas a herramientas) y probar la resiliencia mediante simulación de usuarios y de entorno (inyectando datos simulados, errores HTTP 503 simulados y picos de latencia).
4. **Optimizar y desplegar.** Puntuar las trazas con autoevaluadores prediseñados o personalizados, analizar los grupos de fallos, refinar los prompts mediante optimización de prompts, desplegar en un endpoint gestionado y monitorear el rendimiento como cualquier carga de trabajo de MLOps estándar.

### Medir el impacto con métricas de evaluación y KPI

Evaluar la calidad técnica y el impacto de negocio en conjunto evita que los proyectos piloto se estanquen tras el lanzamiento. En el lado técnico, el marco de evaluación de agentes de Agent Platform califica las trazas con **métricas basadas en referencia**, como Exact Match (cuando existe una verdad de referencia), y **métricas sin referencia**, como Helpfulness, Task Success y Safety. Los líderes combinan esas puntuaciones técnicas con KPI operativos vinculados al objetivo original: horas de analista ahorradas por revisión de cumplimiento, porcentaje de preguntas de empleados resueltas sin escalar, precisión de la extracción estructurada en los feeds de los transportistas y reducción del costo de inferencia al reemplazar prompts largos de pocos ejemplos (few-shot) por un modelo ajustado.

| Opción de solución | Fortaleza principal | Necesidades de datos y configuración | Mejor ajuste en el escenario de transporte |
|---|---|---|---|
| Gemini Notebook for business | Preguntas y respuestas limitadas a documentos, preguntas frecuentes, resúmenes en audio | Documentos y URL cargados y curados | Analistas de cumplimiento que revisan manuales aduaneros |
| Gemini Enterprise | Búsqueda en toda la empresa en Google y apps SaaS, más agentes | Conectores a Workspace y SaaS de terceros | Respuestas a empleados en toda la empresa y tickets de varios pasos |
| Agent Platform (prompting + RAG) | APIs de apps personalizadas con grounding y llamadas a funciones | Prompts más almacén de datos o endpoints de API | Portales a medida que necesitan datos de la empresa sin ajuste |
| Modelo ajustado en Agent Platform (SFT) | Formato consistente, menor latencia, prompts más cortos | Cientos a miles de ejemplos etiquetados | Extracción de códigos de envío de alto volumen |

## Cómo funciona en la práctica

El líder de arquitectura presenta en la revisión presupuestaria una hoja de resultados de implementación a noventa días, en la que asigna cada iniciativa de transporte a un nivel de Google Cloud, un plan de integración y un KPI objetivo.

```text
Hoja de decisión de cartera de IA para transporte de carga

Iniciativa 1: espacio de trabajo para manuales aduaneros
- Opción: Gemini Notebook for business (comprar preconfigurado)
- Motivo: las respuestas deben limitarse estrictamente a manuales aprobados; no se necesita ajuste
- Integración: cargar 40 manuales regionales; restringir el acceso al cuaderno al grupo de cumplimiento
- KPI: tiempo para redactar el resumen aduanero; 100% de trazabilidad de citas a fuentes del cuaderno

Iniciativa 2: búsqueda empresarial y automatización de tickets
- Opción: Gemini Enterprise (comprar + configurar agentes)
- Motivo: puntos de inicio de búsqueda desconocidos en Google y SaaS; flujos de tickets de varios pasos
- Integración: conectar repositorios SaaS; evaluar trazas de agentes con Task Success y Safety
- KPI: tasa de resolución mediante autoservicio de empleados; tiempo promedio de gestión de tickets

Iniciativa 3: clasificador de códigos de envío de transportistas
- Opción: ajuste fino supervisado de Agent Platform (personalizar)
- Motivo: alto volumen de solicitudes, salida JSON estricta, 1,200 mensajes históricos etiquetados disponibles
- Integración: primero crear prototipo de prompt -> ejecutar SFT -> calificar con Exact Match -> desplegar endpoint
- KPI: precisión Exact Match frente al prompt de línea base; costo y latencia de inferencia por cada 1,000 mensajes
```

:::predict Un piloto de transporte ahorra diez minutos por reserva, pero genera más facturas disputadas. ¿Qué medida debe determinar si se amplía?
Mida el costo por envío resuelto correctamente, incluida la resolución de disputas y el retrabajo. Compare rutas y volúmenes similares con el proceso anterior y acuerde una tasa máxima aceptable de disputas antes de ampliar.
:::

```oca-lab
{
  "id": "gail-4.1-review",
  "type": "branch",
  "title": "Decidir si se amplía",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El piloto cubre transporte nacional. La mayoría de las reservas previstas son internacionales. ¿Qué evidencia falta?",
      "choices": [
        {
          "label": "Realizar una prueba limitada con documentación internacional.",
          "verdict": "best",
          "outcome": "El equipo puede medir el trabajo adicional de revisión.",
          "explain": "Las reservas nacionales omiten algunos documentos requeridos.",
          "next": "second"
        },
        {
          "label": "Multiplicar los ahorros nacionales por el volumen total.",
          "verdict": "avoid",
          "outcome": "La estimación ignora las diferencias de papeleo.",
          "explain": "El cálculo supone el mismo esfuerzo en todas las rutas."
        }
      ]
    },
    "second": {
      "prompt": "Los ahorros alcanzan el objetivo, pero las disputas superan el límite acordado. ¿Qué debe recomendar el responsable?",
      "choices": [
        {
          "label": "Ampliar porque bajó el tiempo promedio por reserva.",
          "verdict": "avoid",
          "outcome": "El límite de disputas sigue incumplido.",
          "explain": "Una reserva más rápida aún puede requerir una corrección costosa."
        },
        {
          "label": "Detener la expansión y revisar los casos disputados.",
          "verdict": "best",
          "outcome": "El equipo puede identificar qué campos de factura causan retrabajo.",
          "explain": "La decisión incluye criterios de costo y calidad."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Los equipos ajustan el modelo antes de probar los prompts y RAG.** El ajuste no incorpora datos nuevos de la empresa tan limpiamente como el grounding y exige conjuntos de datos etiquetados que llevan tiempo curar.
- **Los equipos confunden Gemini Notebook for business con Gemini Enterprise.** Los cuadernos aíslan las respuestas en las fuentes seleccionadas, mientras que Gemini Enterprise busca en repositorios amplios de Workspace y SaaS de terceros.
- **Algunos equipos usan datos de entrenamiento distintos del tráfico de producción.** Los modelos ajustados rinden peor si los ejemplos etiquetados no coinciden con el formato del prompt y el contexto que se observan en producción.
- **Algunos equipos omiten la simulación de fallos antes del despliegue.** Los agentes que pasan demostraciones de flujo ideal pueden fallar en silencio cuando una API externa devuelve un error HTTP 503 o un pico de latencia.
- **Algunos equipos miden solo la precisión del modelo sin KPI de negocio.** Una puntuación alta de evaluación importa poco a la dirección si no se vincula con tiempo ahorrado, menor costo operativo o resolución más rápida para los clientes.
:::

:::exam-lens Enfoque del examen
- Relacionar los casos de uso entre comprar (Gemini Notebook for business, Gemini Enterprise), compilar (Agent Platform con prompting, grounding, RAG y llamadas a funciones) y personalizar (SFT, ajuste por preferencias, RLFT).
- Entender por qué los equipos empiezan con prompting y pasan al ajuste eficiente en parámetros solo cuando las tareas requieren sintaxis de dominio profunda, mayor consistencia o prompts más cortos para reducir costo y latencia.
- Reconocer las cuatro etapas de la evaluación de agentes (Definir casos de evaluación, Ejecutar inferencias, Calcular métricas sobre trazas, Optimizar) y la diferencia entre métricas basadas en referencia y métricas sin referencia.
- Conectar las métricas técnicas de evaluación (Exact Match, Task Success, Safety, Helpfulness) con KPI de negocio medibles.
:::

## Resumen

- Elegir soluciones de IA generativa evaluando los requisitos de negocio y las restricciones técnicas antes de comprometerse con el entrenamiento de modelos personalizados.
- Comprar Gemini Notebook for business para investigación curada y limitada a fuentes, y Gemini Enterprise para la búsqueda amplia en SaaS y los agentes autónomos de flujos de trabajo empresariales.
- Compilar sobre Agent Platform con prompts, grounding, RAG y llamadas a funciones primero, y adoptar SFT, ajuste por preferencias o RLFT cuando los datos etiquetados o de preferencias justifiquen la personalización.
- Integrar con seguridad mediante diseño de prompts, grounding, filtrado de seguridad, evaluación de trazas en simulación y despliegue en endpoints gestionados.
- Medir tanto las métricas técnicas de evaluación como los KPI de negocio para verificar el retorno de la inversión después del lanzamiento.
