---
id: itil-l-4.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.1]
lang: es
title: "El sistema de valor de ITIL"
summary: "Explicar los componentes del sistema de valor de ITIL y su propósito."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Alineación del modelo operativo en un minorista nacional
Un minorista nacional operó durante años los sistemas TPV de sus tiendas, los servicios web de comercio electrónico y la TI de la cadena de suministro de almacenes bajo tres manuales de dirección separados. Cada silo optimizaba sus propios indicadores, los proveedores compartidos recibían avisos de cambio contradictorios y tres iniciativas de mejora competían por los mismos especialistas en bases de datos. El director de operaciones necesita una única visión coherente del sistema que muestre cómo la **oportunidad y la demanda** se convierten en **valor**, sin permitir que los silos locales tiren en direcciones opuestas.
:::

## Cómo el sistema de valor de ITIL transforma la oportunidad y la demanda en valor

El **sistema de valor de ITIL** (a menudo abreviado **SVS** o sistema de valor) describe cómo todos los componentes y actividades de una organización trabajan juntos como un sistema coordinado para transformar la **oportunidad** (nuevas aperturas de mercado, potencial de automatización o mejoras de eficiencia) y la **demanda** (necesidades de los consumidores, incidentes de soporte, solicitudes de cambio u obligaciones normativas) en **valor** efectivo.

Su propósito central es la **coherencia organizativa**: sustituir la optimización local en silos por una dirección compartida, límites claros, ejecución coordinada y aprendizaje en todo el sistema. En el caso del minorista nacional, los equipos de TPV en tienda, comercio electrónico y cadena de suministro de almacén funcionaban antes como tres islas desconectadas. Incluso cuando cada isla alcanzaba sus propios objetivos trimestrales, los avisos contradictorios a proveedores causaban interrupciones en los almacenes los viernes y los ingenieros de bases de datos recibían tres prioridades incompatibles a la vez. Conectar a todos los equipos dentro de un único sistema de valor resuelve esos fallos sin necesidad de fusionar a todos los especialistas bajo una única línea jerárquica plana.

### Seguir la oportunidad y la demanda a lo largo de un ciclo de gobernanza minorista

Considere cómo un único desencadenante concreto, como un pico de recogida en tienda durante las fiestas o una actualización normativa de tarjetas de pago, recorre el sistema de valor cuando funciona según lo previsto:
1. **Llegan la oportunidad y la demanda**: Comercio electrónico prevé el pico de tráfico de recogida mientras operaciones de tienda advierte sobre la lentitud de la conciliación en TPV. Ambos desencadenantes entran en una única cola visible de admisión, en lugar de quedar en tres hojas de cálculo departamentales separadas.
2. **Los principios rectores y la gobernanza evalúan la prioridad**: La dirección contrasta cada petición frente al valor para el consumidor y la capacidad compartida de bases de datos, fija límites explícitos de seguridad y riesgo de cambio, y rechaza ajustes de funcionalidades de bajo valor que saturarían a los especialistas compartidos.
3. **La cadena de valor y las prácticas de gestión ejecutan la entrega**: Las actividades de la cadena de valor coordinan la implicación con las partes interesadas, la planificación, la construcción y pruebas, la transición y el soporte en tienda, invocando la habilitación del cambio, la gestión de proveedores y la gestión de incidentes de forma coherente en tiendas, web y almacenes.
4. **La mejora continua verifica los resultados efectivos**: Las colas reales de cobro en tienda, los tiempos de preparación en almacén y las tendencias de incidentes regresan al sistema de valor para que el siguiente ciclo corrija los cuellos de botella raíz en lugar de repetir parches locales.

```oca-walkthrough
{
  "id": "itil-l-4-1-value-system",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value System",
  "title": "De la oportunidad y la demanda al valor mediante los cinco componentes del sistema de valor",
  "caption": "La oportunidad y la demanda entran en el sistema de valor, donde los principios rectores, la gobernanza, la cadena de valor, las prácticas y la mejora continua se coordinan para crear valor.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "in", "role": "Entradas", "label": "Oportunidad y demanda" },
    { "id": "gov", "role": "Orientación", "label": "Principios y gobernanza" },
    { "id": "vc", "role": "Ejecución", "label": "Cadena de valor y prácticas" },
    { "id": "ci", "role": "Aprendizaje", "label": "Mejora continua" },
    { "id": "val", "role": "Salida", "label": "Valor" }
  ],
  "edges": [
    { "from": "in", "to": "gov", "label": "filtrar y priorizar" },
    { "from": "gov", "to": "vc", "label": "dirección y límites" },
    { "from": "vc", "to": "ci", "label": "evidencia en vivo" },
    { "from": "ci", "to": "val", "label": "resultados sostenidos" }
  ],
  "steps": [
    {
      "label": "1. La oportunidad y la demanda activan el sistema",
      "note": "El trabajo entra únicamente cuando surgen demandas reales del consumidor, deberes normativos, brechas de desempeño u oportunidades estratégicas. Filtrar las entradas evita que el ruido de bajo valor sature a especialistas escasos.",
      "activeNodes": ["in"],
      "states": { "in": "Desencadenantes validados" },
      "badge": "El trabajo sin desencadenante desperdicia capacidad escasa"
    },
    {
      "label": "2. Los principios rectores y la gobernanza orientan las decisiones",
      "note": "Los principios rectores dan forma a decisiones coherentes entre equipos, mientras que la gobernanza establece límites de autoridad, fronteras de cumplimiento y rendición de cuentas en tiendas, comercio electrónico y cadena de suministro.",
      "activeNodes": ["in", "gov"],
      "activeEdge": "in->gov",
      "states": { "gov": "Límites y prioridades fijados" },
      "badge": "Pone fin a los avisos contradictorios a proveedores"
    },
    {
      "label": "3. La cadena de valor y las prácticas de gestión ejecutan el trabajo",
      "note": "Las actividades de la cadena de valor coordinan el flujo integral (implicar, planificar, diseñar, construir, entregar y dar soporte), apoyándose en prácticas de gestión probadas (incidentes, cambio, proveedores, problemas) para ejecutar con coherencia.",
      "activeNodes": ["gov", "vc"],
      "activeEdge": "gov->vc",
      "states": { "vc": "Entrega coordinada" },
      "badge": "Las prácticas aportan capacidades probadas dentro del flujo"
    },
    {
      "label": "4. La mejora continua convierte la retroalimentación en valor duradero",
      "note": "La evidencia de desempeño procedente de tiendas, comercio electrónico y almacenes se canaliza hacia la mejora continua en todos los componentes, de modo que el valor materializado mejora de forma constante.",
      "activeNodes": ["vc", "ci", "val"],
      "activeEdge": "ci->val",
      "states": { "ci": "Aprendizaje entre silos", "val": "Valor coherente" },
      "badge": "El sistema de valor es un sistema operativo, no un organigrama"
    }
  ]
}
```

## Qué responde cada uno de los cinco componentes del sistema de valor

Difuminar la orientación, la gobernanza, la ejecución y el aprendizaje genera reuniones en las que nadie sabe quién decide qué. Clasifique cada acción de gestión según su componente exacto:

| Componente del sistema de valor | Pregunta de gestión que responde | Ejemplo concreto en el minorista |
|---|---|---|
| **Principios rectores** | ¿Qué hace que una decisión sea acertada en cualquier situación? | Enfocarse en el valor, colaborar y promover la visibilidad entre los equipos de tienda y web |
| **Gobernanza** | ¿Quién dirige, fija límites, supervisa el cumplimiento y rinde cuentas? | Límites unificados de autoridad sobre cambios y política de comunicación con proveedores |
| **Cadena de valor** | ¿Qué actividades conectadas transforman la demanda en productos y servicios en vivo? | Implicar a operaciones de tienda, planificar lanzamientos, obtener o construir funcionalidades, entregar y dar soporte |
| **Prácticas de gestión** | ¿Qué conjuntos probados de recursos organizativos ejecutan trabajo recurrente con coherencia? | Gestión de incidentes, habilitación del cambio, gestión de problemas, gestión de proveedores |
| **Mejora continua** | ¿Qué indica la evidencia de desempeño que debe perfeccionarse a continuación en cada componente? | Canalizar patrones de defectos de cobro entre canales hacia responsables de mejora designados |

## Disciplina de entrada: oportunidad y demanda son desencadenantes, no trabajo automático

No toda petición insistente merece esfuerzo de ingeniería inmediato. La **oportunidad y la demanda** son entradas que acceden al sistema de valor, donde la **gobernanza** y los **principios rectores** priorizan, secuencian y financian lo que entra en la cadena de valor. Sin disciplina de entrada, las peticiones locales urgentes dejan sin capacidad compartida de bases de datos y red a las mejoras estratégicas de toda la empresa.

### Realizar una auditoría transversal del sistema de valor en el minorista

Antes de aprobar el calendario de lanzamientos del próximo trimestre, el director de operaciones contrasta el sistema de valor unificado frente a cuatro comprobaciones operativas en los equipos de TPV, comercio electrónico y almacenes:

```text
Registro de alineación del Value System del minorista:
- Entrada compartida: backlog priorizado único entre los equipos de ingeniería de POS, web y bases de datos del almacén
- Límites de gobernanza: ventana unificada de cambios de proveedores y niveles de riesgo que sustituyen avisos contradictorios
- Flujo de la cadena de valor: mapa de Engage -> Plan -> Obtain/Build -> Transition -> Deliver & Support
- Alineación de prácticas: guías de Change Enablement + Incident + Problem + Supplier adaptadas una sola vez
- Ciclo de mejora: revisión semanal de defectos de caja e inventario entre canales, con responsables asignados
```

Cada comprobación ataca un fallo específico de silo del año anterior. La admisión compartida evita que tres responsables reserven por triplicado a los mismos ingenieros de bases de datos. Las ventanas unificadas de cambio para proveedores impiden que los socios externos reciban instrucciones contradictorias los viernes por la tarde. Canalizar los defectos de cobro multicanal hacia una única cola de mejora garantiza que una promoción web nunca interrumpa en silencio la liquidación de los TPV en tienda.

### Conectar la cadena de valor y las prácticas de gestión sin confundir roles

Observe cómo el minorista separa las actividades de la **cadena de valor** de las **prácticas de gestión** dentro de una misma revisión mensual. Cuando un terminal de pago en tienda falla durante el pico del sábado, la actividad de la cadena de valor **entregar y dar soporte** invoca la **gestión de incidentes** (restaurar el cobro en 15 minutos), la **mesa de servicio** (comunicar el estado con claridad a los encargados de tienda) y la **gestión de proveedores** (activar al proveedor del terminal conforme al SLA). Si tres tiendas sufren el mismo error de firmware del terminal, la **gestión de problemas** impulsa una solución permanente a través de **obtener o construir** y la **habilitación del cambio**, mientras que la **mejora continua** verifica si los fallos de cobro en fin de semana realmente descendieron en todas las tiendas. Ningún componente sustituye al otro; las prácticas aportan los recursos y rutinas especializadas de los que dependen los flujos de la cadena de valor. Del mismo modo, la **gobernanza** nunca aplica parches de firmware por sí misma, sino que establece el límite de riesgo que exige pruebas de laboratorio en dos modelos de terminal antes de autorizar cualquier despliegue nacional.

### Diferenciar opciones similares del examen en itil-4.1

Las preguntas de examen sobre el sistema de valor de ITIL evalúan si usted identifica con precisión los límites entre componentes y descarta concepciones erróneas de organigrama:
- Separe con claridad las **entradas** (**oportunidad y demanda**) y la **salida** (**valor**) de los **cinco componentes internos** (**principios rectores**, **gobernanza**, **cadena de valor**, **prácticas de gestión**, **mejora continua**).
- Relacione las pistas del escenario con el componente exacto: fronteras normativas y límites de riesgo apuntan a **gobernanza**; criterios reutilizables para decisiones diarias apuntan a **principios rectores**; actividades de entrega de extremo a extremo apuntan a la **cadena de valor**; recursos de capacidad recurrente apuntan a **prácticas de gestión**; y perfeccionamiento guiado por evidencia entre ciclos apunta a **mejora continua**.
- Descarte opciones que afirmen que el sistema de valor exige dividir los equipos en cinco departamentos jerárquicos separados; los componentes interactúan simultáneamente en todos los equipos para eliminar los silos.

:::predict Anticipe antes de comprobar: un director propone resolver los avisos contradictorios a proveedores reorganizando la empresa en cinco departamentos rígidos llamados "Depto. de Gobernanza", "Depto. de Cadena de Valor", "Depto. de Prácticas", "Depto. de Principios" y "Depto. de Mejora". ¿Por qué esta idea interpreta mal el sistema de valor de ITIL?
**El sistema de valor describe capacidades y flujos que interactúan entre sí, no un organigrama jerárquico.** Dividir los componentes en cinco departamentos separados crearía nuevos silos; por el contrario, los principios rectores, las prácticas, la gobernanza y la mejora continua operan de forma conjunta en todos los equipos.
:::

:::warning Antipatrones del sistema de valor
- **Tratar el sistema de valor como un organigrama**: los componentes representan funciones coordinadas del sistema, no líneas de mando.
- **Permitir que la demanda sin filtrar sature la cadena de valor**: todo desencadenante aceptado consume capacidad especializada finita; priorice primero mediante la gobernanza y los principios.
- **Confundir las prácticas de gestión con las actividades de la cadena de valor**: las prácticas son conjuntos de recursos y capacidades invocados en múltiples actividades de la cadena de valor.
- **Mantener la evidencia de mejora atrapada dentro de departamentos locales**: los cuellos de botella transversales solo desaparecen cuando la evidencia alimenta la mejora continua de todo el sistema.
:::

:::exam-lens Puntos de decisión del objetivo itil-4.1 de ITIL Foundation (Version 5)
- Nombre con exactitud las entradas (**oportunidad y demanda**), la salida (**valor**) y los **cinco componentes** (**principios rectores**, **gobernanza**, **cadena de valor**, **prácticas de gestión**, **mejora continua**).
- Clasifique con precisión las acciones del escenario: umbrales de aprobación equivalen a **gobernanza**; guías de capacidad recurrente a **prácticas**; flujo integral de entrega a **cadena de valor**; criterios de decisión a **principios rectores**; y perfeccionamiento recurrente basado en evidencia a **mejora continua**.
- Reconozca el propósito central del sistema: **eliminar los silos organizativos** y alinear todos los componentes hacia una creación de valor coherente.
:::
