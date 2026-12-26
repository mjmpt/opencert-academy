---
id: pcet-l-003
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.3
lang: es
title: Pruebas a lo largo del ciclo de vida del desarrollo de software
summary: Incorpore comprobaciones útiles desde las primeras etapas y repítalas a medida que el software pasa de los requisitos al mantenimiento.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET Exam Syllabus (Python Institute)
  checked: '2026-12-13'
  expect:
  - Shift-Left Testing
  - continuous testing
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python)
  checked: '2026-12-13'
  expect:
  - test fixture
  - test runner
- url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
  title: Certified Tester Foundation Level (ISTQB)
  checked: '2026-12-13'
  expect:
  - Testing Throughout the Software Development Lifecycle
  - Waterfall, Agile, DevOps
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
Un distribuidor regional de alimentos está sustituyendo un proceso basado en hojas de cálculo por un servicio Python que calcula las tarifas de entrega. La primera versión funciona con los pedidos habituales, pero un cambio de última hora en los recargos de fin de semana provoca una discrepancia en la facturación de producción. El equipo necesita un ciclo de vida en el que los requisitos, los cambios de código y las versiones reciban comprobaciones adecuadas, en lugar de reservar todas las pruebas para la semana de lanzamiento.
:::

## Lo que necesita saber

### Las pruebas forman parte de todo el desarrollo

El ciclo de vida del desarrollo de software (SDLC) describe el trabajo desde una necesidad inicial hasta el diseño, la construcción, la evaluación, el lanzamiento y el mantenimiento. Las actividades de prueba pueden realizarse a lo largo de todas esas etapas. No es necesario que quien realiza las pruebas espere a que la interfaz esté terminada. Revisar una regla de tarifas mientras se redacta puede revelar un requisito ambiguo antes de que un desarrollador codifique una interpretación incorrecta. Después, una comprobación automatizada sencilla puede proteger la implementación mientras se construye el resto del servicio.

Las pruebas proporcionan comentarios. Pueden mostrar que un requisito se ha entendido mal, que un cambio de código interrumpe un comportamiento anterior o que una versión se comporta de manera distinta en su entorno previsto. Una prueba superada es evidencia sobre los casos ejecutados. No demuestra que todos los tipos posibles de entrega, cliente, zona horaria o modo de fallo sean correctos. El equipo utiliza los resultados de las pruebas junto con las revisiones, la supervisión y el criterio operativo.

### Los enfoques del ciclo de vida cambian los tiempos y los comentarios

En un enfoque secuencial o en cascada (Waterfall), el trabajo suele organizarse por etapas, y puede haber una fase formal de pruebas más amplia después de la implementación. Esto puede hacer visibles las aprobaciones y los traspasos. También puede encarecer la corrección de un malentendido si los usuarios y quienes realizan las pruebas ven el software en funcionamiento tarde. El temario de PCET contrasta las pruebas en etapas tardías de Waterfall con las pruebas continuas en Agile y las pruebas automatizadas en DevOps. Son distinciones útiles, no afirmaciones de que todos los proyectos que usan esas etiquetas sigan un proceso único y exacto.

Los equipos Agile entregan incrementos más breves y revisan los requisitos a medida que aprenden. Las pruebas pueden acompañar cada incremento: aclarar ejemplos de aceptación, implementar código, ejecutar comprobaciones específicas y pedir a las partes interesadas que revisen el comportamiento funcional. DevOps amplía la colaboración entre desarrollo y operaciones. Las comprobaciones automatizadas pueden ejecutarse ante un cambio propuesto y durante la implementación, mientras que los comentarios operativos orientan cambios posteriores. La automatización hace práctica la repetición frecuente, pero las personas aún deben decidir qué casos son importantes e interpretar los fallos.

### Desplace las pruebas a etapas tempranas sin eludir responsabilidades

Las pruebas shift-left consisten en introducir actividades de prueba adecuadas en etapas más tempranas del ciclo de vida. No significa probar solo al principio. Una revisión de requisitos puede detectar una regla omitida antes de la implementación. Una prueba unitaria puede detectar un defecto en un límite del cálculo antes de la integración. Es posible que siga haciendo falta una comprobación de implementación, porque una función correcta puede configurarse de forma incorrecta en producción. La supervisión sigue siendo útil porque las pruebas no pueden reproducir todos los entornos reales.

Los comentarios tempranos suelen reducir el retrabajo porque hay menos decisiones posteriores que dependan de una suposición incorrecta. Por ejemplo, un ejemplo acordado para un recargo por festivo puede orientar tanto la implementación como las pruebas de aceptación posteriores. Si el ejemplo es incorrecto, el equipo puede corregir el requisito antes de que varios módulos e informes dependan de él. El coste exacto de un defecto tardío varía según el proyecto, así que no afirme que existe un multiplicador universal. El punto práctico es que las dependencias y la coordinación del lanzamiento hacen más difícil aislar los descubrimientos tardíos.

### Pruebe en más de un punto

Cada punto del ciclo de vida responde a preguntas distintas. Durante el trabajo sobre los requisitos, pregunte si los ejemplos y las condiciones de aceptación son claros. Durante el diseño, examine los flujos de datos y el manejo de fallos. Durante la implementación, ejecute pruebas específicas en las funciones modificadas. Antes del lanzamiento, pruebe el servicio integrado con flujos de trabajo representativos de los usuarios y la configuración correspondiente. Después del lanzamiento, investigue los incidentes observados y convierta los descubrimientos importantes en pruebas de regresión cuando sea práctico.

Una prueba de regresión comprueba que un comportamiento que funcionaba antes siga siendo correcto después de un cambio. Es especialmente valiosa para la tarifa de fin de semana, porque un cambio posterior en los impuestos o la moneda podría alterar el cálculo por accidente. Un conjunto de pruebas debe ser lo bastante repetible para que los desarrolladores puedan ejecutarlo localmente y el equipo pueda ejecutarlo mediante automatización. Python `unittest` admite casos de prueba, recursos compartidos, conjuntos y ejecutores. Esos componentes básicos ayudan a organizar las comprobaciones; no determinan si los casos seleccionados abarcan el riesgo empresarial.

| Punto del ciclo de vida | Actividad de ejemplo | Comentarios que se buscan |
|---|---|---|
| Debate sobre los requisitos | Revisar ejemplos y excepciones de las tarifas | ¿Está claro el comportamiento esperado? |
| Implementación | Ejecutar casos `unittest` específicos | ¿Se comporta el cálculo modificado según lo especificado? |
| Integración y lanzamiento | Procesar un pedido a través del servicio | ¿Funcionan conjuntamente los componentes y la configuración? |
| Mantenimiento | Añadir un caso de regresión para un incidente | ¿La corrección evita que se repita el problema observado? |

## Cómo funciona en la práctica

El equipo comienza convirtiendo el ticket en ejemplos que puedan debatir la persona responsable del producto, quien realiza las pruebas y quien desarrolla. Suponga que la regla aprobada establece que la entrega de fin de semana añade 8 dólares, mientras que la entrega entre semana no añade ningún recargo. Una función sencilla aísla esa regla:

```python
def delivery_fee(base_fee, is_weekend):
    if is_weekend:
        return base_fee + 8
    return base_fee
```

Una prueba en Python 3 comprueba ambas rutas. El nombre de la prueba describe el comportamiento esperado para que un fallo resulte útil en un informe de pruebas.

```python
import unittest

from fees import delivery_fee

class DeliveryFeeTests(unittest.TestCase):
    def test_weekend_adds_surcharge(self):
        self.assertEqual(delivery_fee(12, True), 20)

    def test_weekday_has_no_surcharge(self):
        self.assertEqual(delivery_fee(12, False), 12)

if __name__ == "__main__":
    unittest.main()
```

Ejecute el archivo específico con `python -m unittest`. El ejecutor informa si cada prueba se superó o falló. El equipo puede ejecutar el mismo comando después de una edición local y de forma automática ante un cambio propuesto. Si una revisión posterior modifica la función para añadir el recargo a todos los pedidos, la prueba de los días laborables detecta esa regresión. La prueba proporciona evidencia para las dos entradas especificadas. No establece que la regla abarque festivos, reembolsos o un límite de tarifa, a menos que esos casos también se debatan y se prueben.

A continuación, el equipo programa comprobaciones en distintos puntos del ciclo de vida. Una revisión de requisitos resuelve si la regla de fin de semana se aplica a los pedidos para recoger. Durante la implementación, las pruebas unitarias específicas proporcionan comentarios rápidos. Una comprobación de integración procesa un pedido a través del endpoint y confirma que la tarifa calculada llega a la factura. Antes del lanzamiento, quien realiza las pruebas comprueba un pedido representativo con la configuración de implementación. Después del lanzamiento, el personal de soporte supervisa los informes de facturación y comunica las discrepancias. Si un incidente de producción revela que una conversión de zona horaria clasificó un sábado local como viernes, el equipo registra el caso, corrige el comportamiento y añade una prueba de regresión en el nivel adecuado.

La programación debe reflejar el valor y el coste de los comentarios. Una prueba de cálculo puro es rápida y puede ejecutarse con frecuencia. Un flujo de trabajo que implique una base de datos o un sistema de pagos externo puede tardar más y requerir datos de prueba controlados. Eso no lo hace menos útil; significa que el equipo debe elegir un lugar y una frecuencia adecuados. Mantenga visibles las comprobaciones lentas o dependientes del entorno para que los desarrolladores sepan qué se ejecutó y qué no. Una suite rápida que termina correctamente no debe describirse como una verificación completa del lanzamiento si se omitieron las comprobaciones de integración.

En un proyecto secuencial, un plan formal de pruebas y una fase final de pruebas pueden ser controles contractuales importantes. El trabajo shift-left sigue siendo útil: quienes revisan pueden examinar los requisitos y los datos de prueba antes de declarar terminada la implementación. En un proyecto iterativo, puede repetirse un ciclo breve de comentarios en cada incremento. En un flujo de trabajo DevOps, las comprobaciones automatizadas pueden conectarse con la revisión de cambios y la implementación. Se aplica el mismo principio en todos los enfoques: asocie cada comprobación con una pregunta, registre su resultado e incorpore los descubrimientos al siguiente elemento de trabajo.

### Diagnóstico resuelto: un recargo tardío necesita comentarios en varios puntos

Un cambio en la tarifa de entrega añade un recargo de fin de semana después de revisar los ejemplos normales de días laborables. El requisito indica que el recargo solo se aplica a rutas de fin de semana que cumplan las condiciones, pero el código combina la comprobación del calendario con el cálculo de distancia. El equipo debe revisar la regla y los ejemplos límite antes de implementar, añadir pruebas específicas para entradas de días laborables y fines de semana durante el cambio y ejecutar comprobaciones de integración donde un registro de ruta aporte los campos de fecha y distancia. Un flujo de versión puede confirmar la configuración y el resultado de facturación, mientras que la monitorización puede detectar un patrón inesperado tras el lanzamiento. Estas comprobaciones ocurren en distintos puntos del ciclo de vida y responden preguntas diferentes. Adelantar una revisión no elimina la necesidad de verificar la versión integrada, y un fallo tardío debe convertirse en un caso de regresión para el siguiente cambio.

:::predict El cambio del recargo de fin de semana pasa los ejemplos unitarios ordinarios de días laborables, pero el registro de integración puede aportar una marca de tiempo con zona horaria y una distancia de ruta. ¿Qué evidencia se debe añadir antes del lanzamiento?
Revise la regla de elegibilidad y los ejemplos límite, pruebe los casos de días laborables y fines de semana con marcas de tiempo controladas y verifique que la asignación de integración aporte la fecha y distancia previstas. Después ejecute el flujo de versión correspondiente y mantenga la monitorización de resultados de facturación inesperados. Un resultado unitario temprano no demuestra por sí solo que la asignación de campos o la configuración de despliegue sean correctas.
:::

:::warning Errores habituales
- **Esperar a que la compilación incluya todas las funciones.** Revise los requisitos y los ejemplos mientras aún puedan modificarse, y continúe probando después.
- **Tratar una suite unitaria superada como prueba de que la versión está lista.** Compruebe la integración, la configuración y los flujos de trabajo de usuario que los casos unitarios no ejecutan.
- **Automatizar requisitos poco claros.** Acuerde primero los ejemplos esperados para que la automatización no preserve una interpretación equivocada.
- **Equiparar Agile con la ausencia de planificación.** Las iteraciones siguen necesitando objetivos explícitos, condiciones de prueba y revisión de los resultados.
- **Suponer que la automatización sustituye la colaboración.** Desarrolladores, personal de pruebas y operaciones, y responsables del producto aportan contextos distintos.
:::

:::exam-lens Enfoque del examen
- Compare las pruebas en etapas tardías con las pruebas continuas en distintos enfoques del ciclo de vida.
- Explique cómo los comentarios tempranos pueden reducir el retrabajo sin afirmar que las pruebas demuestran la ausencia de defectos.
- Seleccione comprobaciones adecuadas para los requisitos, la implementación, la integración, el lanzamiento y el mantenimiento.
- Describa cómo la automatización facilita los comentarios repetidos mientras sigue siendo necesaria la revisión humana.
:::

## Resumen

- Las pruebas pueden comenzar durante los requisitos y el diseño, y continuar durante el mantenimiento.
- Waterfall, Agile y DevOps suelen organizar los comentarios de las pruebas en distintos puntos y con distinta frecuencia.
- Shift-left incorpora comentarios más tempranos; no elimina las comprobaciones posteriores de integración ni las operativas.
- Python `unittest` proporciona casos de prueba y ejecutores repetibles para las comprobaciones automatizadas.
- El resultado de una prueba se aplica a los casos ejecutados, por lo que los equipos deben elegir casos que se ajusten a sus riesgos.
