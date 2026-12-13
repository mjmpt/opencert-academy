---
exam: python-pcet
lang: es
id: pcet-l-004
title: Priorice las pruebas según el riesgo del producto
summary: Compare la probabilidad y el impacto de los fallos para dirigir el esfuerzo de pruebas limitado hacia los comportamientos
  más importantes.
---

## Escenario

Una pequeña clínica utiliza un servicio de programación de citas escrito en Python. Una actualización reciente modificó tanto el encabezado de un informe que se usa rara vez como el código que impide que dos pacientes reciban la misma sala a la misma hora. El equipo dispone de un día para realizar pruebas de regresión y debe decidir qué comportamiento examinar primero y qué evidencia es suficiente para publicar la versión de forma segura.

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

## Errores comunes

- **Clasificar solo por el tamaño del código.** Considere las consecuencias para los usuarios y el negocio junto con la complejidad y el historial de cambios.
- **Tratar una puntuación como una medición precisa.** Explique las suposiciones y utilice la puntuación para apoyar la conversación, no para ocultar el juicio.
- **Probar únicamente el riesgo principal.** Mantenga las comprobaciones de aceptación obligatorias y una amplitud razonable de cobertura de regresión.
- **Dar un riesgo por cerrado después de escribir una prueba.** Confirme su ejecución e interprete el resultado en contexto.
- **Reutilizar automáticamente las prioridades de la versión anterior.** Revise los riesgos cuando cambien las funciones, los usuarios, los datos o las condiciones operativas.

## Enfoque del examen

- Distinga la probabilidad de que ocurra un fallo del impacto si ocurre.
- Convierta una preocupación general en una condición de fallo específica y sus consecuencias.
- Priorice el esfuerzo de pruebas y registre las comprobaciones aplazadas y la incertidumbre restante.
- Explique por qué un conjunto de pruebas seleccionadas que pasa no puede demostrar la ausencia de todos los defectos.

## Resumen

- Las pruebas basadas en riesgos dirigen el esfuerzo inicial hacia fallos plausibles con consecuencias importantes.
- Las declaraciones de riesgo claras ayudan a los evaluadores a derivar condiciones de prueba útiles.
- El nivel y la profundidad de las pruebas deben corresponder al comportamiento y a la evidencia necesaria.
- Las prioridades cambian cuando cambian el código, el contexto, los requisitos y la evidencia de incidentes.
- Registre qué se probó y qué sigue siendo incierto para fundamentar las decisiones de publicación.
