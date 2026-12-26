---
id: cdl-l-3.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.1]
lang: es
title: "Fundamentos de IA y ML: definiciones, IA agéntica, valor de negocio, calidad de datos e IA responsable"
summary: "En qué se diferencian la IA, el ML, la IA generativa, la analítica de datos y la inteligencia de negocios, dónde la IA agéntica cambia el trabajo, qué problemas resuelve el ML, por qué la calidad de los datos decide el éxito y por qué importan la IA explicable y la IA responsable."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-artificial-intelligence
    title: "What is artificial intelligence (AI)? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning", "generative"]
  - url: https://cloud.google.com/learn/what-is-machine-learning
    title: "What is machine learning? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://cloud.google.com/responsible-ai
    title: "Responsible AI (Google Cloud)"
    checked: 2026-11-24
    expect: ["responsible"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión del comité: reemplazar 400 reglas rígidas de crédito
Un banco comercial mediano aprueba préstamos a pequeñas empresas mediante un motor heredado de 400 reglas `if/then` escritas a mano. Las reglas pasan por alto patrones nuevos de fraude, rechazan negocios jóvenes solventes y dificultan que los suscriptores expliquen interacciones contradictorias. La dirección pide "incorporar IA", aunque cumplimiento teme decisiones injustas y el equipo de datos advierte que la mitad de las solicitudes históricas tienen campos de ingresos vacíos. Antes de financiar un proyecto, el comité exige reglas claras sobre qué resuelve la IA y cómo garantizar confianza.
:::

## Cinco términos fundamentales que el examen distingue

Un lenguaje preciso evita comprar la herramienta equivocada o presentar paneles BI como si fueran IA:

- **Inteligencia artificial (AI)**: disciplina general de construir software capaz de ejecutar tareas que suelen requerir inteligencia humana (comprender lenguaje, interpretar imágenes, razonar opciones).
- **Aprendizaje automático (ML)**: subconjunto de IA donde los algoritmos aprenden patrones predictivos directamente de datos históricos en lugar de reglas fijas escritas a mano.
- **IA generativa (gen AI)**: IA capaz de crear contenido nuevo (texto, resúmenes, imágenes, audio o código fuente) a partir de patrones aprendidos en grandes corpus (como la familia Gemini de Google).
- **Analítica de datos**: examinar conjuntos históricos y vivos para descubrir patrones y responder preguntas ("qué regiones muestran aumento de mora?").
- **Inteligencia de negocios (BI)**: plataformas y prácticas que convierten datos curados en reportes, KPIs y paneles interactivos para quienes toman decisiones (como Looker).

Use una prueba rápida operativa: **redacta un resumen = IA generativa**; **predice una probabilidad o categoría a partir de datos aprendidos = ML**; **visualiza tendencias en un tablero = analítica / BI**.

## Cómo la IA agéntica transforma el trabajo empresarial

La **IA agéntica** va más allá de responder un mensaje aislado al perseguir metas de varios pasos con autonomía acotada: planifica pasos, invoca herramientas y APIs empresariales aprobadas, evalúa respuestas y escala excepciones al personal humano. Su impacto empresarial abarca seis funciones clave:

- **Productividad laboral**: redactar propuestas, resumir reuniones y organizar formularios.
- **Soporte al cliente**: consultar pedidos, resolver incidentes rutinarios y escalar disputas complejas con fluidez a agentes humanos.
- **Experiencias de venta**: investigar prospectos y personalizar recomendaciones comerciales.
- **Innovación de producto**: acelerar prototipos, simulaciones y ciclos de pruebas de software.
- **Operaciones**: triar alertas de monitoreo, abrir tickets estructurados y ejecutar playbooks preaprobados.
- **Investigación**: sintetizar grandes bibliotecas internas de documentos y normativas con precisión.

Google Cloud respalda estas capacidades con cinco pilares integrados: **AI Hypercomputer** (GPUs y TPUs), una **nube de datos lista para IA** (BigQuery), modelos propios de frontera (**Gemini**), la plataforma unificada **Gemini Enterprise Agent Platform** y aplicaciones o agentes preconstruidos.

## Problemas que resuelve el ML y las seis dimensiones de calidad de datos

El aprendizaje automático brilla al **reemplazar libros rígidos de reglas**, **extraer conocimiento de grandes volúmenes estructurados y no estructurados** y **escalar decisiones repetibles** con consistencia sobre miles de solicitudes por hora. Sin embargo, todo modelo repite las fallas ocultas en sus datos de entrenamiento. Evalúe la preparación mediante seis **dimensiones de calidad de datos**:

| Dimensión de calidad | Pregunta clave de verificación | Ejemplo en crédito comercial |
|---|---|---|
| **Completitud (completeness)** | Están llenos todos los campos obligatorios? | La mitad de solicitudes omiten ingresos anuales |
| **Unicidad (uniqueness)** | Cada entidad figura una sola vez? | Un mismo solicitante aparece tres veces |
| **Oportunidad (timeliness)** | Los datos son suficientemente actuales? | Puntajes crediticios de hace doce meses |
| **Validez (validity)** | Cumplen formatos y reglas esperadas? | Fechas mezcladas o montos negativos |
| **Exactitud (accuracy)** | Reflejan la realidad? | Códigos de industria mal digitados |
| **Consistencia (consistency)** | Coinciden entre sistemas? | CRM y contabilidad muestran direcciones distintas |

## IA explicable, IA responsable y gestión del cambio

La **IA explicable** aclara *qué factores* impulsaron una predicción concreta (por ejemplo, relación deuda-ingreso e historial de atrasos) para que suscriptores, auditores y clientes comprendan el razonamiento. La **IA responsable** protege equidad, seguridad, privacidad, transparencia y rendición de cuentas durante diseño, pruebas y monitoreo continuo. Omitirlas genera multas regulatorias, demandas por sesgo, daño reputacional y pérdida de confianza del cliente.

Corregir las seis dimensiones de calidad genera retorno **incluso antes de entrenar modelos**, porque los paneles BI y reportes regulatorios mejoran de inmediato. Establezca un **comité de revisión de IA responsable** (producto, legal, seguridad y datos) que exija cuatro puertas antes del lanzamiento: uso previsto documentado, calidad y procedencia de datos verificadas, pruebas de equidad y explicabilidad, y monitoreo continuo de deriva del modelo y reclamos. Capacite además a los usuarios finales para que comprendan cada puntaje y dispongan de un botón claro para anular recomendaciones cuando su criterio experto discrepe. Recoger retroalimentación sobre cada anulación alimenta la mejora continua antes de que se deteriore la confianza en mercados regulados. Documentar con claridad los límites de uso previsto, las fuentes de datos validadas y las rutas de apelación humana brinda a ejecutivos y reguladores confianza para ampliar la adopción responsable de IA en nuevas líneas de negocio. Cuando los equipos comprenden qué problemas resuelve el ML frente a la analítica tradicional, evitan proyectos sin retorno y priorizan calidad de datos desde el primer día.

:::predict Un analista construye un panel Looker con tasas mensuales de impago por región y lo llama "nuestro nuevo modelo IA de crédito". Qué lo distingue del ML real?
Un panel resume hechos históricos mediante fórmulas deterministas (**analítica / BI**). El **machine learning** entrena un algoritmo sobre resultados previos para generalizar y predecir automáticamente probabilidades futuras de pago en solicitudes nuevas.
:::

## Lista de verificación de preparación IA del banco

```text
Iniciativa: asistencia para decisiones de préstamos a pequeñas empresas
Alcance:    puntuación de riesgo de ML (pago/incumplimiento) + resumen de IA generativa del expediente del solicitante
Base de datos: 5 años de solicitudes emparejadas con resultados de pago verificados

Corrección de calidad de datos antes del entrenamiento:
  Integridad -> completar los ingresos verificados de declaraciones fiscales o excluir el campo
  Unicidad   -> deduplicar entidades solicitantes por identificador fiscal
  Oportunidad -> obtener una actualización del buró de crédito en el momento de la solicitud
  Validez    -> estandarizar fechas ISO; rechazar importes solicitados negativos
  Coherencia -> designar CRM como sistema maestro de registro de direcciones

Protecciones de IA responsable:
  Pruebas de equidad por región y antigüedad de la empresa
  Mostrar los principales factores determinantes junto a cada puntuación para el analista
  Un responsable humano aprueba o rechaza cada solicitud (ruta de apelación documentada)
  Supervisión mensual de la deriva de precisión y las tasas de quejas
```

:::warning Nunca entrene con datos sucios ni automatice rechazos sensibles sin supervisión
Entrenar con registros incompletos, duplicados u obsoletos cristaliza errores históricos en producción. Mantenga siempre **supervisión humana** en aprobaciones críticas, rechazos de crédito, contratación y salud.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-3.1
Diferencie **IA**, **ML**, **IA generativa**, **analítica de datos** y **BI**. Reconozca cómo la **IA agéntica** abarca productividad, soporte, ventas, innovación, operaciones e investigación. Memorice las seis **dimensiones de calidad de datos** (**completeness, uniqueness, timeliness, validity, accuracy, consistency**) y explique los riesgos de negocio detrás de la **IA explicable y responsable**.
:::
