---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: es
title: "Planificar y gestionar el cronograma: analizar y controlar"
summary: "Ejecute el plan de gestión del cronograma, analice desviaciones y recupere la ruta crítica."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario del proyecto
Al cierre de la semana de estado 30, el equipo de ampliación de la terminal revisa dos retrasos de ruta. La fabricación de grúas proyecta finalizar en la semana 30. El envío dura seis semanas. El refuerzo y disponibilidad del muelle es un predecesor paralelo, también previsto para finalizar en la semana 36, pero su último pronóstico es la semana 38, dos semanas tarde. El montaje solo puede iniciar tras concluir envío y disponibilidad de muelle, dura seis semanas y le siguen dos semanas de puesta en marcha. Dragado y atraque forman una ruta separada de 42 semanas con entrega tres días laborables tarde. La puerta aprobada de puesta en marcha es la semana 48. Use cinco días laborables por semana, vínculos fin a inicio, sin adelantos ni retrasos ni nivelación de recursos en este modelo simplificado. El gerente debe distinguir la holgura de red del margen a la puerta.
:::

## Análisis de desviaciones y control del cronograma

### El análisis de ruta crítica muestra dónde muerde realmente el retraso

**El análisis de ruta crítica muestra dónde muerde realmente el retraso**: analizar desviaciones inicia con la lógica de red y no con la actividad retrasada más ruidosa. La precedencia es explícita: fabricación de grúas termina semana 30 y envío llega a semana 36. El refuerzo y disponibilidad del muelle es predecesor paralelo con fin base semana 36 y pronóstico actual semana 38. El montaje espera ambos predecesores, así que inicia semana 38, termina semana 44 y puesta en marcha termina semana 46. La línea base aprobada era 30 + 6 + 6 + 2 = 44 semanas. Ahora la rama tardía de muelle listo controla el pronóstico en semana 46. El envío tiene dos semanas, o 10 días laborables, de holgura relativa de red frente al muelle. El pronóstico actual aún cumple la puerta de la semana 48 con dos semanas, o 10 días laborables, de margen a la puerta. El retraso existente consumió la mitad del margen original de 20 días laborables sin mover la puerta externa. Otros 10 días laborables consumirían el margen restante y llegarían a la puerta; cualquier retraso mayor la incumpliría sin recuperación o cambio aprobado. Los tres días del dragado están en otra ruta y no cambian este pronóstico mientras su holgura siga positiva.

Evalúe el análisis comprobando si el impacto de retraso se calcula a través de la red, ruta por ruta.

### La holgura es propiedad compartida que se gasta con deliberación

**La holgura es propiedad compartida que se gasta con deliberación**: la holgura debe informarse contra una referencia nombrada. En la ruta de grúa y muelle, el pronóstico semana 46 queda a 10 días laborables de la puerta semana 48. La rama de envío termina semana 36, dos semanas antes del muelle en semana 38, por lo que tiene 10 días laborables de holgura relativa de red. Son medidas distintas: una es margen antes de la puerta y otra margen antes de iniciar la sucesora. En la ruta de atraque, la base semana 42 más tres días laborables da pronóstico semana 42.6, con 27 días laborables hasta la puerta semana 48 y 17 días laborables relativos al fin controlador semana 46. El retraso consume tres días de cada medida de atraque. Actualizar ambas comparaciones semanalmente muestra cuándo una ruta se vuelve determinante y si la puerta sigue alcanzable.

Evalúe la gestión de holguras comprobando si el consumo se rastrea por ruta con umbrales de vigilancia acordados.

### Las opciones de recuperación se valoran contra la puerta

**Las opciones de recuperación se valoran contra la puerta**: recuperar una puerta amenazada exige elegir entre resecuenciación, recursos adicionales, fases de alcance y movimiento aceptado de fecha, valorando costo, riesgo y calidad. Como el pronóstico actual es semana 46, el gerente no debe afirmar que la puerta ya se movió. Las opciones deben mostrar si protegen parte o la totalidad de los 10 días laborables restantes: segundo turno para disponibilidad de muelle, preparación anticipada de ingeniería e inspección que no rompa la lógica o puesta en marcha por fases si los criterios lo permiten. Cada opción necesita verificación de recursos, costo extra, implicaciones de calidad y seguridad y pronóstico claro. La ejecución rápida no puede iniciar montaje antes de concluir ambos predecesores; comprimir sin valorar riesgo de curado de hormigón repite el error original.

Evalúe la recuperación comprobando si las opciones declaran efecto en la puerta, costo y riesgo de calidad antes de pedir una elección.

### Ejecutar el plan mantiene visible la desviación cada semana

**Ejecutar el plan mantiene visible la desviación cada semana**: ejecutar el cronograma bajo el plan exige actualizaciones semanales desde inicios y fines reales, recálculo de red y reporte de desviaciones contra umbrales base. El retraso previsto de dos semanas en muelle listo supera el umbral de escalada de cinco días laborables. En la semana 30 el equipo registra semana 38, revisa supuestos de envío y recursos y escala los 10 días laborables restantes de margen a la puerta. Cada decisión de recuperación actualiza la línea base solo por control de cambios, conservando el registro original de desviación para lecciones aprendidas.

Evalúe la ejecución comprobando si el recálculo semanal impulsa decisiones de recuperación en un ciclo tras superar el umbral.

## Uso seguro de compresión y ejecución rápida

Analice la desviación de cronograma de la terminal en la semana treinta y prepare opciones valoradas de recuperación para la puerta de puesta en marcha.

1. Recalcule la red desde datos reales y calcule longitudes de ruta para identificar la ruta crítica.
2. Asigne el retraso de muelle y dragado a sus respectivas rutas e informe sus efectos por separado.
3. Rastree el consumo de holgura por ruta y ponga en vigilancia las rutas casi críticas.
4. Valore opciones de recuperación: trabajo nocturno, preparación paralela, puesta en marcha por fases y movimiento de fecha.
5. Presente opciones a operaciones portuarias con consecuencias de costo, riesgo, calidad y holgura.
6. Registre la recuperación elegida, actualice pronósticos semanalmente y conserve intacto el registro de desviación base.

```text
verificación de ruta crítica (extracto trabajado)
fecha de estado: fin de semana 30; puerta aprobada de puesta en marcha: semana 48
calendario: 5 días laborables/semana; vínculos fin a inicio; sin adelantos/retrasos; sin nivelación
fabricación de grúas: fin semana 30; envío: 6 semanas, fin semana 36
refuerzo/disponibilidad de muelle: fin base semana 36; pronóstico actual semana 38, 2 semanas tarde
montaje espera envío y muelle listo; 6 semanas de semana 38 a semana 44
puesta en marcha: 2 semanas; fin controlador actual semana 46
ruta controladora base: 30 + max(6 envío, 6 muelle listo) + 6 montaje + 2 puesta en marcha = 44 semanas
margen base a la puerta: 48 - 44 = 4 semanas = 20 días laborables
margen actual a la puerta: 48 - 46 = 2 semanas = 10 días laborables; el retraso consumió 10 de 20 días
10 días laborables adicionales alcanzan semana 48; más retraso incumple la puerta sin recuperación/cambio
holgura relativa rama envío: semana 38 - semana 36 = 2 semanas = 10 días laborables
ruta de atraque: base semana 42 + 3 días laborables = pronóstico semana 42.6
holgura de atraque a la puerta: 48 - 42.6 = 5.4 semanas = 27 días laborables
holgura relativa de atraque: 46 - 42.6 = 3.4 semanas = 17 días laborables
```

El cálculo demuestra que el retraso del muelle consume la mitad del margen original dejando intacto el hito externo de la semana 48. Envío y muelle son predecesores paralelos, así que las dos semanas entre sus fines proyectados son holgura relativa del envío. La ruta de atraque tiene 27 días laborables hasta la puerta y 17 respecto al fin actual semana 46. Cualquier recuperación exige revisión de recursos y calidad antes de comprometerse.

| Ruta | Duración | Efecto en puerta |
|---|---|---|
| Envío y muelle listo en paralelo | Envío semana 36, muelle semana 38 | Rama envío tiene 10 días laborables de holgura relativa |
| Montaje y puesta en marcha | Inicio semana 38, fin semana 46 | Quedan 10 días laborables a la puerta semana 48 |
| Obras de atraque | Base semana 42, pronóstico semana 42.6 | 17 días laborables relativos, 27 a la puerta |
| Incrementos de software | Alineados a integración | Protegidos por opción de fases |

## Errores frecuentes que conviene evitar

- **Atender primero el retraso más ruidoso.** La atención sigue quejas en lugar de lógica de red.
- **Gastar holgura en silencio.** El consumo sin rastrear vuelve críticas rutas sanas sin aviso.
- **Recuperar sin valorar.** Comprimir sin estimar costos cambia riesgo de cronograma por fallo de calidad.
- **Actualizar solo cada mes.** Detectar tarde incumplimientos de umbral cierra la ventana económica de recuperación.
- **Rehacer línea base para borrar desvíos.** Eliminar fechas originales destruye rendición de cuentas y aprendizaje.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Flujo de monitoreo de ruta crítica y compresión de cronograma",
  "caption": "Protección de hitos mediante seguimiento de holguras, desviaciones y opciones controladas de compresión.",
  "trademark": "Simulación de escenario ilustrativa basada en el Esquema de Contenido del Examen PMP (actualización de julio de 2026). PMP y PMI son marcas registradas de Project Management Institute, Inc. OpenCert Academy no está afiliada ni respaldada por PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Ruta crítica",
      "sub": "Holgura de ruta y puerta"
    },
    {
      "id": "var",
      "label": "Desviación de cronograma",
      "sub": "Real frente a línea base"
    },
    {
      "id": "comp",
      "label": "Opciones de compresión",
      "sub": "Compresión o ejecución rápida"
    },
    {
      "id": "upd",
      "label": "Nueva línea base / vigilar",
      "sub": "Controles de riesgo y costo"
    }
  ],
  "steps": [
    {
      "label": "1. Monitorear ruta crítica",
      "note": "Compare la ruta proyectada más larga con la puerta semana 48; el fin actual semana 46 deja 10 días laborables de margen.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Medir desviación",
      "note": "En la semana 30, registre el pronóstico semana 38 de muelle listo frente a la base semana 36 y actualice fechas de ruta.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Evaluar compresión",
      "note": "Evalúe compresión o ejecución rápida solo tras revisar lógica predecesora, recursos, costo y riesgo de retrabajo.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Actualizar y comunicar",
      "note": "El pronóstico es semana 46 frente a la puerta semana 48 sin cambios; escale si el margen proyectado se acerca a cero.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict Un patrocinador exige recuperar dos semanas en un lanzamiento con fecha fija. Usted considera **ejecución rápida** en dos fases secuenciales (ejecutar revisión de seguridad en paralelo con codificación). ¿Qué compensación debe señalar primero?
La **ejecución rápida** evita costos inmediatos adicionales de personal frente a la **compresión**, pero eleva el riesgo de **retrabajo, defectos y hallazgos de cumplimiento omitidos**. Documente el aumento de riesgo y obtenga aprobación del patrocinador antes de proceder.
:::

:::warning Comprima únicamente actividades de la ruta crítica
Añadir horas extras o recursos a una tarea con holgura amplia gasta dinero extra sin acortar ni un solo día la fecha final del proyecto.
:::

### Comunicación honesta de opciones de recuperación

Cuando un retraso en ruta crítica amenaza un hito comprometido, presente a los patrocinadores alternativas concretas comparando costo extra (**compresión**), mayor riesgo de retrabajo (**ejecución rápida**), entrega por fases (**reducción de alcance**) o fecha base revisada. Las compensaciones transparentes construyen confianza duradera y evitan cronogramas insostenibles.

:::exam-lens Lo que evalúa el ECO de julio de 2026
- Analizar desviaciones mediante lógica de red y longitudes calculadas de ruta.
- Rastrear holguras por ruta como propiedad compartida con umbrales de vigilancia.
- Valorar opciones de recuperación contra la puerta indicando costo y riesgo de calidad.
- Actualizar semanalmente con datos reales manteniendo visible la desviación base bajo control de cambios.
:::

## Nota sobre las fuentes

El artículo [Scheduling 101 del PMI](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) describe la ruta más larga en una red de actividades y la necesidad de vigilar rutas con poca holgura. Las duraciones trabajadas y la puerta son supuestos de este caso. Valide calendarios reales, vínculos, restricciones y recursos en el cronograma aprobado antes de comprometer una fecha de recuperación.
