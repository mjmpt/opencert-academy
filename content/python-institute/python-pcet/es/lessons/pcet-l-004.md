---
id: pcet-l-004
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.4
lang: es
title: Priorice las pruebas según el riesgo del producto
summary: Compare la probabilidad y el impacto de los fallos para dirigir el esfuerzo de pruebas limitado hacia los comportamientos más importantes.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET Exam Syllabus (Python Institute)
  checked: '2026-12-13'
  expect:
  - high-risk areas
  - prioritizes early testing
- url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
  title: Certified Tester Foundation Level (ISTQB)
  checked: '2026-12-13'
  expect:
  - Risk Management
  - impact of risk on testing
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python)
  checked: '2026-12-13'
  expect:
  - specific response to a particular set of inputs
  - test case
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
Una pequeña clínica utiliza un servicio de programación de citas escrito en Python. Una actualización reciente modificó tanto el encabezado de un informe que se usa rara vez como el código que impide que dos pacientes reciban la misma sala a la misma hora. El equipo dispone de un día para realizar pruebas de regresión y debe decidir qué comportamiento examinar primero y qué evidencia es suficiente para publicar la versión de forma segura.
:::

## Lo que necesita saber

### El riesgo es un motivo para priorizar

Un riesgo del producto es la posibilidad de que un producto falle de una manera importante para sus usuarios o para la organización. Las pruebas no pueden examinar todas las entradas y entornos con un nivel de detalle ilimitado. Las pruebas basadas en riesgos utilizan la comprensión del daño potencial y de la probabilidad de que ocurra un problema para seleccionar y ordenar el trabajo de pruebas. Un defecto probable con consecuencias menores puede ser importante. Un fallo menos probable con consecuencias graves también puede merecer atención.

Una conversación práctica considera al menos dos dimensiones: probabilidad e impacto. La probabilidad pregunta qué tan plausible es un fallo en ese contexto. Los cambios recientes en el código, la lógica compleja, los requisitos poco claros y los antecedentes de defectos pueden aumentar la preocupación. El impacto pregunta qué sucede si falla el comportamiento. La seguridad de los pacientes, la privacidad, las citas perdidas, las pérdidas económicas y la interrupción del servicio son ejemplos de consecuencias que una organización puede sopesar. Estos juicios dependen del producto y de sus usuarios. Evite presentar una puntuación numérica sencilla como una verdad objetiva cuando sus datos de entrada son estimaciones.

### Convierta los riesgos en condiciones de prueba

Una declaración de riesgo debe describir un posible fallo y sus consecuencias. «La programación de citas es arriesgada» es demasiado general para orientar una prueba. «Se pueden asignar dos citas a la misma sala en intervalos de tiempo superpuestos, lo que provoca que se rechace a los pacientes» identifica el comportamiento y el impacto. Entonces, el equipo puede definir condiciones: misma hora de inicio, superposición parcial, citas consecutivas, salas distintas y una cancelación seguida de una nueva asignación.

Un riesgo también puede involucrar un requisito o un entorno. Si los cambios de horario estacional afectan las horas de las citas, incluya en el diseño de las pruebas la transición de zona horaria correspondiente. Si solo una clínica utiliza un tipo de sala determinado, revise si los datos de prueba lo incluyen. El objetivo es hacer que el razonamiento sea lo suficientemente visible para que otra persona pueda cuestionar las suposiciones e identificar brechas.

Priorizar no significa probar solo la función con la clasificación más alta. Significa secuenciar el trabajo para que los fallos graves y plausibles reciban atención pronto, y reservar suficiente tiempo para comprobaciones generales y requisitos conocidos de publicación. Un informe de menor impacto aún puede tener un criterio de aceptación contractual. Registre las pruebas aplazadas y el motivo, en lugar de dejar que un área sin probar desaparezca de la entrega.

### El riesgo cambia a medida que cambia el producto

El riesgo depende del contexto y puede cambiar cuando aparece nueva evidencia. Un informe de defectos puede revelar que una ruta que se consideraba poco frecuente es común. Un rediseño puede reducir un modo de fallo e introducir otro. Los nuevos usuarios, integraciones, fuentes de datos u obligaciones legales pueden cambiar el impacto de un defecto. Por lo tanto, se debe revisar la estrategia de pruebas en lugar de copiarla sin cambios de una versión anterior.

Las pruebas también tienen límites. Superar las comprobaciones seleccionadas no permite concluir que no existen defectos. El equipo puede reducir la incertidumbre al elegir casos informativos y revisar la evidencia, pero siguen siendo posibles interacciones desconocidas. La supervisión, los comentarios del servicio de asistencia, la revisión de incidentes y las pruebas exploratorias pueden revelar problemas que el conjunto de pruebas original no anticipó. Cuando se encuentra un defecto, el equipo debe preguntarse si la misma condición subyacente existe en otros lugares y si conviene añadir una comprobación de regresión.

### Equilibre la evidencia y el esfuerzo

El esfuerzo de las pruebas incluye más que el tiempo de ejecución. Preparar cuentas, crear datos realistas, coordinarse con un usuario clínico y diagnosticar un fallo consumen recursos. Una prueba sencilla puede aportar evidencia sólida a bajo costo; una prueba amplia de extremo a extremo puede ser más lenta, pero validar interacciones importantes entre componentes. El equipo debe elegir una combinación adecuada al riesgo y al contexto de publicación.

En el código Python, un caso `unittest` permite repetir una entrada específica y una respuesta esperada. Las pruebas unitarias son útiles para reglas como la superposición de intervalos. Por sí solas, no demuestran que la transacción de la base de datos, la solicitud de la API y la interfaz de usuario apliquen esa regla de forma coherente. Las comprobaciones de nivel superior pueden abordar esas interacciones. El riesgo determina qué comportamientos necesitan cada nivel de evidencia; no prescribe un único tipo de prueba para todos los sistemas.

| Característica del riesgo | Ejemplo en la programación de citas | Respuesta de pruebas |
|---|---|---|
| Impacto alto, plausible | Asignaciones de sala en conflicto | Priorice los casos de límites y superposición, y luego el comportamiento de integración |
| Impacto alto, menos común | Un cambio horario altera el orden de las citas | Añada escenarios específicos de zona horaria y revise el tratamiento de fechas |
| Impacto menor, frecuente | El encabezado del informe aparece truncado | Compruebe un resultado representativo y mantenga visible el resultado |
| Desconocido o cambiante | Nuevo formato de datos de una clínica | Explore datos realistas y actualice las suposiciones sobre el riesgo |

## Cómo funciona en la práctica

El equipo de la clínica registra su preocupación antes de seleccionar los casos. La regla de superposición establece que dos citas en la misma sala no pueden ocupar intervalos superpuestos. Se permiten las citas consecutivas. Un auxiliar compacto expresa la condición de intervalo, suponiendo que los valores de inicio y fin sean válidos:

```python
def overlaps(start_a, end_a, start_b, end_b):
    return start_a < end_b and start_b < end_a
```

Una prueba específica de Python 3 cubre un caso de superposición y un límite entre citas consecutivas:

```python
import unittest

from scheduling import overlaps

class OverlapTests(unittest.TestCase):
    def test_partial_overlap_is_rejected(self):
        self.assertTrue(overlaps(9, 10, 9.5, 10.5))

    def test_adjacent_appointments_do_not_overlap(self):
        self.assertFalse(overlaps(9, 10, 10, 11))

if __name__ == "__main__":
    unittest.main()
```

Estas pruebas evalúan el auxiliar para los intervalos numéricos seleccionados. El servicio de programación aún debe validar las entradas y aplicar el resultado de forma coherente al reservar una sala. El equipo identifica casos adicionales a partir de la declaración de riesgo: horas de inicio iguales, un intervalo contenido dentro de otro, salas distintas y una cancelación antes de la reasignación. La primera comprobación antes de la publicación debe centrarse en el grave riesgo de colisión, porque puede impedir que se atienda a pacientes y la lógica modificada es fundamental para la asignación de salas.

A continuación, quien realiza las pruebas pregunta cómo se utiliza el auxiliar. Una prueba de integración puede enviar dos citas a través del servicio y confirmar que se rechaza la segunda reserva en conflicto, mientras que se acepta una reserva consecutiva. Los datos de prueba deben utilizar una base de datos aislada o un accesorio de prueba controlado, no registros de pacientes reales. La prueba también debe verificar el resultado que ven los usuarios, como un mensaje de conflicto claro. Que una prueba de nivel inferior pase no demuestra que la API o la capa de persistencia gestionen correctamente la misma decisión.

El encabezado del informe recibe una comprobación proporcional. El cambio es pequeño y el impacto es limitado, por lo que puede bastar una comprobación de un resultado representativo, salvo que un requisito de accesibilidad o contractual aumente su importancia. El equipo registra esa decisión. Si el encabezado se utiliza en un aviso obligatorio para pacientes, cambia la evaluación del impacto y podría justificarse una revisión más formal.

Antes de la publicación, el equipo revisa qué pruebas se ejecutaron, cuáles fallaron, cuáles quedaron bloqueadas y qué sigue sin probarse. Si el entorno de integración de la superposición no estaba disponible, la decisión de publicación debe indicar esa brecha de evidencia y quién la aceptó. No marque el riesgo como resuelto porque se haya escrito una prueba que nunca se ejecutó. Si más adelante aparece en producción un defecto de colisión, examine rutas similares, actualice la evaluación del riesgo y añada pruebas que representen el comportamiento observado sin utilizar datos confidenciales del incidente.

Priorizar los riesgos no sustituye los criterios de aceptación exigidos para el producto ni los procesos de seguridad. Es una forma de asignar deliberadamente el esfuerzo limitado de pruebas. Una lista breve de riesgos documentados, condiciones seleccionadas, resultados y brechas pendientes es más útil que afirmar sin explicación que «las pruebas de regresión pasaron». Vuelva a evaluar la lista cuando cambien los requisitos, el código, el contexto de implementación o la evidencia de incidentes.

### Diagnóstico resuelto: priorice el límite de horas extra expuesto

La revisión de riesgos de nómina encuentra dos problemas. Un cálculo del pago semanal puede manejar mal las horas que superan 40, lo que afectaría a cada persona cuya semana cruce el límite. Un encabezado del informe puede contener un error tipográfico en una exportación interna poco frecuente. El primer riesgo tiene un impacto financiero y de confianza más amplio; el segundo es visible, pero menos grave. Empiece con una prueba límite de 40 horas y otra apenas por encima, y use un cálculo independiente para los resultados esperados. Por ejemplo, 44 horas a una tarifa de 20 deben producir 920 si las primeras 40 se pagan a tarifa base y las 4 siguientes a 1.5 veces esa tarifa. Confirme la política antes de tratar ese valor como oráculo. La clasificación de riesgos debe guiar la recopilación de evidencia, no justificar que se omita el problema de menor impacto.

:::predict Una revisión de nómina detecta posibles errores de horas extra por encima de 40 en varios registros de empleados y un encabezado mal escrito en una exportación interna poco frecuente. ¿Qué prueba debe priorizarse y qué resultado independiente puede comprobarla?
Priorice el límite de horas extra porque puede afectar a muchos pagos. Confirme la regla aprobada y pruebe 40 y 44 horas con una tarifa de 20; según la regla indicada de pago de horas extra a 1.5, el resultado independiente para 44 horas es 920. Registre el defecto del encabezado como una incidencia de menor prioridad en lugar de descartarlo sin anotarlo.
:::

```oca-lab
{
  "id": "pcet-l-004-prioritize-payroll-boundary-risk",
  "type": "branch",
  "title": "Priorizar el riesgo del límite de nómina",
  "prompt": "Ordene las comprobaciones según la exposición y use un valor esperado independiente.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un cambio de nómina puede calcular mal las horas extra por encima de 40 para muchas personas empleadas. Una exportación interna poco frecuente tiene un encabezado mal escrito. ¿Qué prueba debe atenderse primero?",
      "choices": [
        {
          "label": "Priorizar el encabezado porque es fácil de reproducir y capturar en una imagen.",
          "verdict": "avoid",
          "outcome": "Que sea reproducible no supera el impacto financiero más amplio de un pago incorrecto.",
          "explain": "Considere el impacto y la exposición, además de la facilidad de prueba."
        },
        {
          "label": "Priorizar el umbral de horas extra y probar exactamente 40 horas y un valor apenas superior.",
          "verdict": "best",
          "outcome": "El límite puede revelar un error de cálculo que afecte varios registros de nómina.",
          "explain": "Un caso normal por debajo del umbral no ejercita el cálculo de horas extra.",
          "next": "second"
        },
        {
          "label": "Omitir ambos casos hasta que una persona cliente informe de un pago incorrecto.",
          "verdict": "avoid",
          "outcome": "Esto espera a que un problema de alto impacto llegue a las personas usuarias antes de recopilar evidencia.",
          "explain": "Las pruebas basadas en riesgos ayudan a seleccionar comprobaciones preventivas antes del lanzamiento."
        }
      ]
    },
    "second": {
      "prompt": "La regla aprobada paga las primeras 40 horas a 20 y las siguientes a 1.5 veces esa tarifa. ¿Qué resultado independiente debe esperar la prueba para 44 horas?",
      "choices": [
        {
          "label": "880, porque las 44 horas usan la tarifa base.",
          "verdict": "avoid",
          "outcome": "Esto ignora el multiplicador de horas extra indicado para las últimas 4 horas.",
          "explain": "Calcule por separado las horas regulares y las horas extra."
        },
        {
          "label": "920, calculado como 40 × 20 más 4 × 30.",
          "verdict": "best",
          "outcome": "El resultado esperado aplica las tarifas aprobadas a los rangos correctos de horas.",
          "explain": "Use la política como oráculo, no el resultado actual de la función."
        },
        {
          "label": "El valor actual de la función, aunque no se haya comprobado por separado.",
          "verdict": "avoid",
          "outcome": "Copiar el resultado de la implementación puede conservar el defecto en el valor esperado.",
          "explain": "Calcule la expectativa a partir de la regla aprobada."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Clasificar solo por el tamaño del código.** Considere las consecuencias para los usuarios y el negocio junto con la complejidad y el historial de cambios.
- **Tratar una puntuación como una medición precisa.** Explique las suposiciones y utilice la puntuación para apoyar la conversación, no para ocultar el juicio.
- **Probar únicamente el riesgo principal.** Mantenga las comprobaciones de aceptación obligatorias y una amplitud razonable de cobertura de regresión.
- **Dar un riesgo por cerrado después de escribir una prueba.** Confirme su ejecución e interprete el resultado en contexto.
- **Reutilizar automáticamente las prioridades de la versión anterior.** Revise los riesgos cuando cambien las funciones, los usuarios, los datos o las condiciones operativas.
:::

:::exam-lens Enfoque del examen
- Distinga la probabilidad de que ocurra un fallo del impacto si ocurre.
- Convierta una preocupación general en una condición de fallo específica y sus consecuencias.
- Priorice el esfuerzo de pruebas y registre las comprobaciones aplazadas y la incertidumbre restante.
- Explique por qué un conjunto de pruebas seleccionadas que pasa no puede demostrar la ausencia de todos los defectos.
:::

## Resumen

- Las pruebas basadas en riesgos dirigen el esfuerzo inicial hacia fallos plausibles con consecuencias importantes.
- Las declaraciones de riesgo claras ayudan a los evaluadores a derivar condiciones de prueba útiles.
- El nivel y la profundidad de las pruebas deben corresponder al comportamiento y a la evidencia necesaria.
- Las prioridades cambian cuando cambian el código, el contexto, los requisitos y la evidencia de incidentes.
- Registre qué se probó y qué sigue siendo incierto para fundamentar las decisiones de publicación.
