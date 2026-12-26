---
id: sscp-l-3.1
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-3.1
lang: es
title: 'Gestión de riesgos: evaluación, tratamiento y aceptación'
summary: La gestión de riesgos identifica amenazas y vulnerabilidades y después las clasifica por probabilidad e impacto. Las opciones de tratamiento
  son mitigación, transferencia, evitación y aceptación, elegidas por riesgo. La clasificación cualitativa conviene a juicios, mientras las estimaciones
  cuantitativas apoyan decisiones de costo. El riesgo residual tras el tratamiento necesita una persona responsable nombrada y revisión periódica.
  Los registros de riesgos mantienen amenazas, controles, responsables y fechas de revisión en un registro vivo.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
  title: NIST SP 800-37 Rev. 2, Risk Management Framework (NIST)
  checked: 2026-12-10
  expect:
  - Risk Management Framework for Information Systems and Organizations
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-12-10
  expect:
  - Guide for Conducting Risk Assessments
- url: https://csrc.nist.gov/glossary/term/risk
  title: NIST glossary, risk (NIST)
  checked: 2026-12-10
  expect:
  - risk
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
Una asociación de vivienda revisa los riesgos antes de comprar un ciberseguro. Un riesgo es que un ransomware cifre los registros de personas inquilinas, otro es que una inundación en la planta baja destruya archivos en papel, y un tercero es un paquete contable popular pero sin soporte. El consejo pregunta qué riesgos debe corregir, cuáles asegurar y cuáles aceptar, y quiere motivos que pueda levantar en acta. Esta lección ofrece el vocabulario de riesgo y los patrones de decisión tras esas respuestas, desde la evaluación hasta el tratamiento y la aceptación formal con responsable.
:::

## Lo que necesita saber

### Pasos de la evaluación de riesgos

La gestión de riesgos empieza por entender la organización, sus activos y las amenazas contra ellos. La identificación enumera activos y datos, amenazas que podrían dañarlos, vulnerabilidades que esas amenazas podrían explotar y controles existentes. El análisis estima probabilidad e impacto para cada combinación creíble, produciendo una clasificación en lugar de una lista vaga de preocupaciones. La evaluación compara las clasificaciones con el apetito de riesgo, el nivel con el que la organización está dispuesta a convivir para cada clase de activo. Una base de datos de registros de personas inquilinas que sostiene deberes legales lleva un apetito bajo ante la pérdida de confidencialidad. Un proyector de sala de capacitación lleva un apetito alto porque el daño es menor y la sustitución es barata. Los métodos de evaluación incluyen marcos estructurados como el NIST Risk Management Framework, que avanza por los pasos categorizar, seleccionar, implementar, evaluar, autorizar y monitorizar. Los profesionales adaptan el rigor a lo que está en juego. La puntuación formal ayuda a decisiones del consejo y debates con aseguradoras, mientras un equipo pequeño puede clasificar con honestidad con etiquetas alto, medio y bajo. Los enunciados de examen ponen a prueba si primero se evalúa y después se trata. Comprar controles antes de clasificar riesgos suele gastar dinero en preocupaciones visibles mientras rutas creíbles de alto impacto permanecen abiertas.

### Análisis cualitativo y cuantitativo

El análisis cualitativo usa juicio ordenado como probabilidad rara, posible o probable combinada con impacto menor, grave o severo. Su fortaleza es la rapidez y la capacidad de comunicación. Los consejos entienden una celda roja en una matriz, y los equipos pueden clasificar decenas de riesgos en un taller. Su debilidad es la imprecisión: dos riesgos graves pueden diferir diez veces en costo esperado compartiendo una etiqueta. El análisis cuantitativo estima cifras. Un modelo didáctico habitual multiplica la expectativa de pérdida única, el costo de una ocurrencia, por la tasa anual de ocurrencia para obtener la expectativa de pérdida anualizada. Si un ransomware costaría 200000 en recuperación y tiempo muerto y se juzga un evento de 0,2 al año, la pérdida anual esperada es 40000, y un control que cuesta 15000 al año y reduce a la mitad la tasa se paga aritméticamente. Las cifras crean falsa confianza cuando las entradas son conjeturas, de modo que registre supuestos y rangos. Las preguntas de examen pueden pedir la multiplicación sencilla o elegir el método que encaja con los datos disponibles. Use estimaciones cuantitativas para decisiones de costo y beneficio en inversiones importantes, y clasificación cualitativa para registros amplios y triaje inicial.

### Opciones de tratamiento

Cada riesgo evaluado recibe una decisión de tratamiento. La mitigación reduce probabilidad o impacto con controles como parcheo, segmentación, copias de seguridad y capacitación. La transferencia desplaza parte de la consecuencia financiera, lo más habitual mediante seguros, mientras la responsabilidad de proteger a personas y datos permanece en la organización. Un contrato puede compartir tareas, pero las autoridades reguladoras y los tribunales siguen dirigiéndose al responsable del tratamiento de datos. La evitación elimina la actividad que crea el riesgo, como cerrar una función pública de subida o retirar el paquete contable sin soporte en lugar de blindarlo para siempre. La aceptación convive a sabiendas con el riesgo, idealmente porque la probabilidad y el impacto se sitúan dentro del apetito o porque tratarlo cuesta más que el daño. Muchos riesgos reciben tratamiento combinado: mitigue la probabilidad de ransomware con parcheo y copias de seguridad, transfiera parte del choque financiero residual mediante seguro y acepte formalmente el resto. Los enunciados de examen señalan los tratamientos con verbos: parchear y segmentar significan mitigar, asegurar significa transferir, retirar el servicio significa evitar, y tolerar dentro del apetito significa aceptar. Elegir transferencia para un riesgo que la organización aún debe prevenir, como la divulgación ilícita de registros de personas inquilinas, expone la confusión que el examen pone a prueba.

### Registros, apetito y revisión

Un registro de riesgos convierte la evaluación en gestión. Cada fila nombra activo, amenaza, vulnerabilidad, probabilidad, impacto, clasificación, controles existentes, decisión de tratamiento, persona responsable y fecha de revisión. La responsabilidad importa porque los riesgos sin responsable se aceptan en silencio por defecto. Las declaraciones de apetito de riesgo guían las decisiones fronterizas: la seguridad y los deberes legales suelen exigir apetito bajo, mientras los sistemas de comodidad toleran más. Tras el tratamiento, el riesgo residual se reevalúa y lo acepta una persona responsable autorizada o se escala para más trabajo. La monitorización cierra el ciclo. Las amenazas cambian cuando los atacantes adoptan métodos nuevos, las vulnerabilidades aparecen con actualizaciones de software y los controles decaen por deriva. Los disparadores de revisión incluyen incidentes, auditorías, cambios importantes y la fecha programada en el registro. La renovación del seguro también fuerza cifras honestas, ya que las aseguradoras ponen precio a los controles y al historial que describe el registro. En los enunciados de examen, prefiera las respuestas que nombran a la persona responsable, registran la decisión y fijan la fecha de revisión frente a las que declaran un riesgo resuelto para siempre con una sola compra.

## Cómo funciona en la práctica

La asociación registra tres riesgos del consejo con los cálculos mostrados. El extracto siguiente es la sección del registro que el consejo levantó en acta.

```text
Extracto del registro de riesgos, revisión del consejo de la asociación de viviendas
R1 El ransomware cifra los registros de inquilinos
  Probabilidad posible, impacto grave (obligaciones legales e interrupción del servicio de vivienda)
  Estimación del costo de un evento: 180000; estimación de la tasa anual: 0.25; pérdida anual esperada: 45000
  Tratamiento: mitigar mediante parches, pruebas mensuales de copias segmentadas y capacitación del personal
  Transferir parte del riesgo financiero residual mediante un seguro cibernético
  Responsable residual: director de operaciones; revisión en 6 meses

R2 Una inundación destruye el archivo en papel de la planta baja
  Probabilidad rara, impacto moderado (existen copias digitales de la mayoría de los registros)
  Tratamiento: mitigar trasladando el archivo al piso superior y aceptar el riesgo restante
  Responsable: gerente de instalaciones; revisión anual

R3 Paquete contable sin soporte con fallos conocidos
  Probabilidad probable si queda expuesto, impacto grave
  Tratamiento: evitar retirando el paquete y migrando las cuentas este trimestre
  Responsable: líder de finanzas; la fecha de migración activa la revisión
```

El registro muestra pensamiento combinado. El ransomware se mitiga y se transfiere en parte, porque el seguro paga dinero mientras las copias de seguridad restauran el servicio. El riesgo de inundación se mitiga barato mediante reubicación y después se acepta a un nivel que la digitalización ya redujo. El paquete sin soporte se evita por completo, porque blindar software abandonado para siempre cuesta más que migrar. Las cifras apoyan la decisión sobre ransomware sin fingir precisión: la estimación de pérdida esperada justifica controles financiados, mientras las etiquetas cualitativas llevan la clasificación de riesgo al consejo. Para el examen, calcule la pérdida esperada sencilla cuando se den cifras, nombre correctamente el verbo de tratamiento y adjunte siempre una persona responsable y una fecha de revisión al riesgo residual aceptado.

### Comparación

| Tratamiento | Qué cambia | Pista típica de examen |
| --- | --- | --- |
| Mitigación | Los controles reducen probabilidad o impacto | Parchee, segmente, haga copias y capacite frente a la amenaza |
| Transferencia | Parte de la consecuencia financiera pasa a la aseguradora | Ciberseguro comprado para pérdidas residuales |
| Evitación | La actividad arriesgada se retira o nunca se inicia | Retire el paquete sin soporte, cierre la función |
| Aceptación | La organización convive a sabiendas dentro del apetito | Riesgo de bajo impacto tolerado con firma responsable |
| Riesgo residual | Riesgo que queda tras el tratamiento | Fila reevaluada con responsable y fecha de revisión |

El seguro transfiere consecuencias monetarias, no la responsabilidad de proteger a las personas. La aceptación necesita autoridad y apetito, mientras la evitación retira la propia actividad.

:::predict Un gerente firma una excepción para una aplicación no compatible. El registro ahora marca el riesgo como resuelto, aunque el reemplazo tardará seis meses. ¿Qué debe mostrar el registro?
Registre la aceptación autorizada del riesgo residual, la fecha de revisión, el responsable y las salvaguardas provisionales. La condición sigue existiendo. Mantenga visible el hito de migración para reconsiderar la exposición si se retrasa el reemplazo.
:::

```oca-lab
{
  "id": "sscp-3.1-review",
  "type": "branch",
  "title": "Revise una solicitud de excepción",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La evaluación de riesgos supone que hay una copia de seguridad diaria. El responsable del servicio no encuentra ninguna copia correcta de los últimos nueve días. ¿Qué debe cambiar primero?",
      "choices": [
        {
          "label": "Actualice la estimación de exposición usando la evidencia real de recuperación.",
          "verdict": "best",
          "outcome": "La decisión refleja la brecha de recuperación actual.",
          "explain": "Una salvaguarda supuesta no puede justificar la misma calificación residual si no se ha verificado su funcionamiento.",
          "next": "second"
        },
        {
          "label": "Conserve la calificación anterior hasta la próxima evaluación anual.",
          "verdict": "avoid",
          "outcome": "La decisión depende de un supuesto desactualizado.",
          "explain": "Las copias de seguridad fallidas afectan materialmente al impacto esperado."
        }
      ]
    },
    "second": {
      "prompt": "Ahora se completa una restauración correctamente. ¿Quién debe decidir si la exposición restante es aceptable?",
      "choices": [
        {
          "label": "Envíe la evaluación revisada al responsable de riesgos designado.",
          "verdict": "best",
          "outcome": "La decisión llega a la autoridad responsable.",
          "explain": "La verificación técnica respalda la decisión sin transferir la autoridad de aceptación."
        },
        {
          "label": "Considere que el resultado de la prueba del operador de restauración constituye aceptación formal.",
          "verdict": "avoid",
          "outcome": "No se registra ninguna aceptación autorizada.",
          "explain": "Una restauración correcta solo confirma la capacidad de recuperación."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Comprar controles antes de evaluar probabilidad, impacto y controles existentes.
- Tratar la compra de un seguro como eliminación del riesgo en lugar de transferencia financiera.
- Aceptar riesgos en silencio sin responsable, prueba de apetito ni fecha de revisión.
- Presentar estimaciones cuantitativas conjeturadas como hechos precisos sin supuestos.
- Olvidar que el tratamiento deja riesgo residual que necesita reevaluación y responsabilidad.
:::

:::exam-lens Enfoque del examen
- Evalúe activos, amenazas, vulnerabilidades, probabilidad e impacto antes de tratar riesgos.
- Elija clasificación cualitativa o pérdida esperada cuantitativa para la decisión en cuestión.
- Distinga mitigación, transferencia, evitación y aceptación por sus verbos.
- Registre el riesgo residual con una persona responsable, base de apetito y disparador de revisión.
- Monitorice los registros a medida que cambian amenazas, vulnerabilidades y controles.
:::

## Resumen

- La gestión de riesgos identifica amenazas y vulnerabilidades y después las clasifica por probabilidad e impacto.
- Las opciones de tratamiento son mitigación, transferencia, evitación y aceptación, elegidas por riesgo.
- La clasificación cualitativa conviene a juicios, mientras las estimaciones cuantitativas apoyan decisiones de costo.
- El riesgo residual tras el tratamiento necesita una persona responsable nombrada y revisión periódica.
- Los registros de riesgos mantienen amenazas, controles, responsables y fechas de revisión en un registro vivo.
