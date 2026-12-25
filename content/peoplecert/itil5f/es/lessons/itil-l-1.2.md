---
id: itil-l-1.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.2]
lang: es
title: "Términos de experiencia, estrategia y transformación"
summary: "Explique la experiencia, la estrategia y la transformación, y cómo cada término modifica una decisión de gestión."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Caso de gobernanza del comité de programa
El comité de dirección de un programa de entorno de trabajo digital revisa un portal de empleados recién lanzado. La disponibilidad del sistema es del 99,9 %, pero la asistencia a la formación cayó y dos departamentos financieros mantuvieron discretamente sus antiguas hojas de cálculo porque los envíos de cierre de mes les parecían más lentos y menos claros. En la mesa, un directivo llama «transformación» a cualquier actualización de software, otro trata la hoja de presupuesto anual como una «estrategia» y Soporte señala la frustración de los usuarios. Antes de aprobar la financiación de la fase dos, el comité necesita definiciones operativas precisas que realmente gobiernen las decisiones de inversión y retirada.
:::

## Definir experiencia, estrategia y transformación mediante pruebas observables

En ITIL Foundation (Version 5), el vocabulario importa únicamente cuando cambia la forma en que los responsables evalúan evidencias y comprometen recursos. Cada uno de estos tres términos conlleva una prueba concreta de gobernanza:

| Término de gobernanza | Definición operativa | Prueba concreta | Imitación insuficiente que debe rechazarse |
|---|---|---|---|
| **Experiencia** | Cómo percibe y juzga un consumidor una oferta mientras realiza tareas reales | Tareas completadas sin soluciones alternativas paralelas, claridad de la guía y confianza al recuperarse de fallos | Únicamente disponibilidad técnica o milisegundos de carga de página |
| **Estrategia** | Conjunto deliberado de decisiones que orientan recursos finitos hacia resultados definidos durante un periodo establecido | Resultado prioritario designado, reasignación de fondos y **exclusiones explícitas** (qué no se hará) | Una hoja de presupuesto anual o lista de deseos que aprueba todas las peticiones |
| **Transformación** | Cambio sostenido en cómo se crea y entrega valor abarcando conjuntamente estructura, competencias, tecnología, socios y métricas | Meses de comportamiento diario distinto, retirada de soluciones alternativas antiguas y mejora estable de resultados | Cambiar una herramienta el día de lanzamiento manteniendo intactos hábitos, incentivos y métricas |

## La experiencia se juzga en el punto de uso

La disponibilidad técnica y la respuesta rápida del servidor importan, pero no equivalen a una buena experiencia. Un portal que carga en 200 milisegundos con etiquetas confusas y errores silenciosos produce una experiencia deficiente bajo la presión del cierre de mes. Por el contrario, un flujo que tarda un instante más puede ganarse la confianza del usuario si los estados son claros, los mensajes de validación explican exactamente cómo corregir un dato y Soporte responde durante la semana de cierre.

La experiencia abarca tres momentos prácticos en el flujo del consumidor:
- **Claridad antes de actuar**: ¿Puede un administrativo financiero distinguir a simple vista qué campos son obligatorios, qué hora de corte aplica y adónde pasa la cifra enviada?
- **Confianza durante la ejecución**: ¿Confirma el portal la recepción sin ambigüedades mediante marca temporal e identificador de referencia, en lugar de quedarse girando o perder líneas sin guardar?
- **Apoyo durante la recuperación**: Cuando ocurre un error inesperado el día 28 del mes, ¿puede el usuario acceder a ayuda experta antes de que venza el plazo de reporte?

Interprete las **soluciones alternativas** como evidencia objetiva de experiencia. Cuando el personal mantiene hojas de cálculo paralelas junto a un sistema oficial, está demostrando que la vía oficial le cuesta tiempo, claridad o confianza. Descartar esas hojas como terquedad del usuario o imponer cumplimiento mediante memorandos obliga a ignorar carencias reales de diseño y soporte.

## La estrategia exige disyuntivas y exclusiones explícitas

Un presupuesto habilita una estrategia, pero por sí solo no es una estrategia. De forma similar, una presentación con doce prioridades aspiracionales y cero disyuntivas no orienta las decisiones diarias cuando Ingeniería y Soporte alcanzan su límite de capacidad. Una estrategia real establece:
1. **El resultado elegido** durante un horizonte temporal definido, formulado en términos de negocio medibles y no en nombres de herramientas.
2. **Las prioridades financiadas** que reciben primero personal escaso, capacidad de proveedores y atención directiva.
3. **Las exclusiones deliberadas**: aquello que la organización decide aplazar, dejar de financiar o retirar cuando los objetivos compiten entre sí.

Compruebe cualquier documento estratégico preguntando qué se detiene. Si no se ha excluido ni repriorizado nada, el texto es un catálogo de actividades y no una elección estratégica. En la revisión del portal, aplazar durante dos trimestres los portales de inicio personalizados por departamento libera capacidad de Ingeniería para corregir la validación guiada y dotar el turno de guardia del cierre mensual. Sin esa exclusión, Ingeniería reparte horas entre cinco portales a medida mientras el flujo central de cierre sigue fallando.

## La transformación cambia el patrón operativo, no solo el software

Sustituir un portal antiguo por una herramienta SaaS moderna manteniendo idénticas cadenas de aprobación, silos departamentales y métricas de pura actividad es una **actualización técnica**, no una **transformación**. La verdadera transformación modifica conjuntamente roles, competencias, flujos de trabajo, reglas de socios, incentivos y métricas de desempeño para que los viejos hábitos no reconstruyan el mismo cuello de botella dentro del nuevo software.

Considere qué debe cambiar de forma simultánea para que el despliegue del portal califique como transformación genuina:
- **Estructura y roles**: Pasar de colas de ayuda departamentales separadas a una persona propietaria transversal del servicio de portal responsable de completar el cierre mensual.
- **Competencias y comportamientos**: Formar a los administrativos financieros en el flujo guiado y entrenar a los analistas de soporte para resolver bloqueos del cierre en vez de limitarse a restablecer contraseñas.
- **Procesos y flujos de trabajo**: Reemplazar aprobaciones de varios pasos por correo electrónico por comprobaciones automáticas de validación y un único estado de envío auditable.
- **Métricas e incentivos**: Retirar el recuento bruto de tickets cerrados como indicador principal y gobernar el servicio mediante envíos de cierre correctos a la primera y eliminación de hojas de cálculo paralelas.

Solo cuando esos cambios interconectados se sostienen durante varios ciclos operativos, demostrados aquí mediante tres cierres mensuales consecutivos sin hojas de cálculo en la sombra, puede el comité verificar que hubo una transformación real.

```text
Registro de decisiones del comité (revisión del entorno de trabajo, Q2):
- Evidencia de experiencia: 2 departamentos aún usan hojas de cálculo paralelas al cierre de mes pese a una disponibilidad del 99.9%
- Resultado estratégico: un único recorrido fiable en el portal para el cierre mensual en un plazo de 2 trimestres
- Prioridad financiada: validación guiada de tareas y rotación de soporte activa al cierre de mes
- Exclusión explícita: los portales iniciales personalizados por departamento se aplazan hasta que el recorrido principal sea fiable
- Evidencia de transformación: hojas de cálculo paralelas retiradas y ningún abandono al cierre de mes durante 3 ciclos consecutivos
```

### Comprobar la financiación de la fase dos frente a las tres pruebas de gobernanza

Antes de liberar fondos para la fase dos, el propietario del servicio ejecuta tres comprobaciones prácticas vinculadas directamente al registro del segundo trimestre:

1. **Comprobación de experiencia**: Observe cinco envíos reales de cierre de mes con personal de los dos departamentos rezagados. Confirme si los avisos de validación evitan errores de entrada sin que los usuarios recurran a hojas privadas de cálculo.
2. **Comprobación de estrategia**: Verifique que las peticiones de portales departamentales a medida permanecen visiblemente aparcadas bajo la regla de exclusión explícita para que las horas de Ingeniería sigan concentradas en la validación guiada y el soporte de cierre.
3. **Comprobación de transformación**: Mida la retirada de hojas paralelas, la finalización de la formación y las tasas de envío correcto a la primera durante tres ciclos mensuales consecutivos antes de afirmar que el patrón operativo cambió.

Si la disponibilidad alcanza el 99,9 % mientras sobreviven hojas de cálculo paralelas, el comité trata esa brecha como transformación inacabada y retiene la expansión de la fase dos en lugar de celebrar cifras de lanzamiento.

### Diferenciar opciones similares del examen en itil-1.2

Las preguntas que evalúan estos tres términos suelen emparejar una métrica superficial atractiva con un fallo profundo de gobernanza:
- Elija respuestas que midan la **experiencia** por finalización real de tareas, claridad, confianza y ausencia de soluciones alternativas en lugar de tiempo de actividad o latencia del servidor.
- Elija respuestas que definan la **estrategia** mediante disyuntivas deliberadas, foco de recursos y **exclusiones explícitas**, no mediante la aprobación de todas las solicitudes dentro de un presupuesto.
- Elija respuestas que traten la **transformación** como un cambio sostenido durante varios ciclos en personas, estructura, flujos, tecnología, socios y métricas, en lugar de un corte de software de un día.

:::predict Anticipe antes de comprobar: una organización sustituye su antigua herramienta de tickets ITSM por una plataforma en la nube moderna en seis semanas, manteniendo exactamente los mismos cuellos de botella de aprobación, traspasos departamentales e indicadores de volumen de tickets. El patrocinador anuncia «transformación digital completada» el día del lanzamiento. ¿Cumple esto la definición ITIL de transformación?
**No.** Cambiar una herramienta sin modificar estructura operativa, competencias, flujos de trabajo, incentivos y métricas es un cambio o actualización tecnológica. La transformación solo se demuestra cuando cambia el patrón subyacente de creación de valor y se sostiene en el tiempo.
:::

:::warning Trampas habituales en comité con estos tres términos
- **Equiparar disponibilidad técnica con experiencia**: la disponibilidad mide la salida del sistema, mientras que la experiencia refleja confianza real en la tarea, claridad y capacidad de recuperación.
- **Confundir un listado presupuestario con estrategia**: financiar sin prioridad ni exclusión deja a los equipos compitiendo por el mismo personal escaso.
- **Declarar la transformación el día del lanzamiento**: la puesta en producción demuestra entrega de un cambio; el cambio sostenido de comportamiento y el retiro de soluciones alternativas demuestran transformación.
- **Ignorar hojas de cálculo paralelas**: las soluciones alternativas informales son una señal directa de que la experiencia oficial falla bajo presión.
:::

:::exam-lens Puntos de control del objetivo itil-1.2 de ITIL Foundation (Version 5)
- Contraste toda afirmación de **experiencia** frente a finalización real de tareas, criterio del usuario y presencia o ausencia de soluciones alternativas.
- Reconozca la **estrategia** por prioridad explícita, orientación de recursos y **exclusión deliberada** de demandas competidoras.
- Distinga una sustitución puntual de herramienta de la **transformación**, que modifica estructura, competencias, tecnología, socios y métricas de forma sostenible.
:::
