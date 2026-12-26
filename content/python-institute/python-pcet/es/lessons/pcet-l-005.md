---
id: pcet-l-005
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.1
lang: es
title: Selección de tipos de pruebas para una versión de mantenimiento
summary: Asocie las pruebas manuales, automatizadas, funcionales y no funcionales con el riesgo y las evidencias necesarias para una versión de
  mantenimiento.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - supports test automation
  - A test case is the individual unit of testing
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - then executes those sessions to verify that they work exactly as shown
  - To perform regression testing
- url: https://docs.python.org/3/library/typing.html
  title: typing, Support for type hints
  checked: '2026-12-13'
  expect:
  - The Python runtime does not enforce function and variable type annotations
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
Un pequeño proveedor de servicios de nómina está preparando una versión de mantenimiento que cambia la forma de redondear las horas extra. Un revisor descubre que el cálculo cuenta con pruebas unitarias automatizadas, pero que un empleado todavía debe confirmar que el recibo de nómina revisado sea comprensible y que una importación mensual grande se complete dentro del objetivo de servicio. El responsable de la versión pide al analista de pruebas que elija evidencias para cada inquietud sin tratar un tipo de prueba como sustituto de todos los demás.
:::

## Lo que necesita saber

### Preguntas funcionales y no funcionales

Una prueba funcional pregunta si el sistema produce el comportamiento que exige una regla o tarea del usuario. Para las horas extra, algunos ejemplos son comprobar si 1.25 horas a una tarifa determinada producen el importe esperado y si se rechaza la ausencia del identificador de un empleado. El comportamiento esperado debe poder vincularse con un requisito, un ticket o una regla de negocio aceptada. Una prueba que simplemente se ejecuta sin fallar no demuestra que el resultado sea correcto.

Una prueba no funcional examina un atributo de calidad, como el tiempo de respuesta, la capacidad, la usabilidad, la confiabilidad o la seguridad. Estos atributos también necesitan criterios de aceptación observables. «Rápido» no se puede medir; «la importación de 20,000 filas se completa dentro del plazo acordado en el entorno de la versión» sí se puede medir. Un resultado de rendimiento depende del entorno, los datos, la concurrencia y el método de medición, por lo que debe registrar esas condiciones. Una prueba puede ejercitar la funcionalidad correcta y, al mismo tiempo, medir una propiedad no funcional.

### Ejecución manual y automatizada

Las pruebas manuales consisten en que una persona realiza o evalúa actividades de prueba sin que un script de prueba controle cada paso. Son útiles cuando se requiere criterio, cuando la interfaz ha cambiado o cuando resulta difícil prever un flujo de trabajo nuevo. Un empleado de nómina puede notar que una etiqueta del recibo es confusa aunque todos los números que aparecen sean matemáticamente correctos. El trabajo manual puede ser exploratorio, guionado o una combinación de ambos. No es automáticamente más realista, y las comprobaciones manuales repetidas pueden ser lentas o inconsistentes.

Las pruebas automatizadas usan herramientas o código para ejecutar comprobaciones y comunicar resultados. La automatización es útil para casos repetibles, comprobaciones de regresión y ejecuciones frecuentes. `unittest` de Python permite ejecutar pruebas automáticamente, compartir las operaciones de preparación y limpieza, y gestionar colecciones de pruebas. `doctest` ejecuta ejemplos escritos en la documentación y comprueba los resultados que esta muestra. La automatización tiene un costo de mantenimiento: las pruebas frágiles pueden fallar tras cambios inofensivos, mientras que las aserciones débiles pueden pasar aunque haya un defecto. Elija la automatización cuando sea valioso ejecutar las pruebas repetidamente de forma confiable y se pueda especificar claramente el resultado esperado.

Estas categorías describen dimensiones distintas. Una prueba funcional puede ser manual o automatizada. Una prueba no funcional también puede incluir observación manual o medición automatizada. Una prueba unitaria suele ser automatizada, pero «unitaria» describe su alcance, no cómo se ejecuta. No obligue a que una prueba tenga una sola etiqueta cuando varias la describen correctamente.

### Evidencias y limitaciones

Las pruebas pueden mostrar que ciertos ejemplos seleccionados se comportaron según lo esperado en las condiciones registradas. No pueden demostrar que no exista ningún defecto. Un conjunto de pruebas aprobado puede omitir valores límite, estados inusuales o interacciones con otros sistemas. Por lo tanto, el diseño de las pruebas debe usar el riesgo, los requisitos, los defectos anteriores y el impacto operativo para seleccionar los casos. Un cálculo de nómina de alto impacto merece evidencias independientes más sólidas que un informe interno de carácter estético.

Las comprobaciones estáticas y las pruebas en tiempo de ejecución también responden a preguntas distintas. Las anotaciones de tipos de Python pueden ayudar a herramientas como los verificadores de tipos y los IDE, pero el entorno de ejecución de Python no las hace cumplir. Que una verificación de tipos pase no demuestra que un cálculo sea correcto, y una prueba en tiempo de ejecución no garantiza que las anotaciones sean precisas. Combine las evidencias de forma deliberada en lugar de describir una sola comprobación como garantía completa.

## Cómo funciona en la práctica

Primero, el analista separa los riesgos de la versión. La regla de horas extra es un requisito funcional. La duración de la importación es un aspecto de rendimiento. La redacción y la disposición del recibo de nómina son aspectos de usabilidad. A continuación, el analista elige pruebas cuyos resultados se puedan revisar y reproducir. Una prueba concisa de Python puede cubrir los límites del cálculo:

```python
import unittest
from decimal import Decimal


def overtime_pay(hours, hourly_rate):
    if hours < 0 or hourly_rate < 0:
        raise ValueError("values must be non-negative")
    return (Decimal(str(hours)) * Decimal(str(hourly_rate))).quantize(
        Decimal("0.01")
    )


class OvertimeTests(unittest.TestCase):
    def test_fractional_hours(self):
        self.assertEqual(overtime_pay(1.25, 20), Decimal("25.00"))

    def test_negative_hours_are_rejected(self):
        with self.assertRaises(ValueError):
            overtime_pay(-1, 20)
```

Esta es una comprobación funcional automatizada de una unidad pequeña. Comprueba un resultado representativo y una entrada no válida. La prueba no demuestra que todo el servicio de nómina sea correcto. El analista debe agregar casos derivados de la regla de redondeo, como valores justo por debajo y por encima de un límite de redondeo, y confirmar la política decimal esperada con el responsable del producto. Las pruebas deben codificar una decisión ya establecida por un requisito autorizado, no inventar la regla de negocio.

Para el comportamiento de cara al usuario, un empleado sigue un escenario manual controlado con una cuenta de prueba preparada y datos sintéticos de nómina. Comprueba si la línea de horas extra es visible, si la etiqueta es comprensible y si se pueden conciliar los totales. El analista registra la compilación, el navegador, el identificador de los datos de prueba, los pasos, el resultado observado y cualquier desviación. Estas son evidencias funcionales y de usabilidad. Otro analista debería poder repetir los pasos importantes sin acceder a datos reales de empleados.

Para evaluar la capacidad, el equipo ejecuta una prueba automatizada en un entorno representativo que no sea de producción. Utiliza un conjunto fijo de datos sintéticos, registra el tamaño de la máquina y la carga concurrente, e informa el tiempo transcurrido y los errores. Si la ejecución no cumple el objetivo de servicio acordado, el resultado es un defecto o una decisión que corresponde al responsable de la versión, no un motivo para cambiar el objetivo en silencio después de ver la medición. Repetir las ejecuciones puede ayudar a distinguir un cuello de botella estable del ruido ambiental.

| Elección de prueba | Pregunta principal | Evidencia adecuada | Limitación importante |
|---|---|---|---|
| Funcional manual | ¿Puede una persona completar el flujo de trabajo requerido? | Pasos observados y resultados esperados | La repetibilidad depende de un procedimiento claro y del criterio del evaluador |
| Funcional automatizada | ¿Una entrada definida produce el resultado requerido? | Informe de pruebas y aserciones | Solo comprueba los casos y las aserciones que se hayan escrito |
| No funcional manual | ¿La experiencia es usable o comprensible? | Notas de usuarios representativos | Los hallazgos subjetivos necesitan contexto e indicaciones consistentes |
| No funcional automatizada | ¿El rendimiento o la capacidad cumplen un umbral? | Tiempos, perfil de carga y registro del entorno | Es posible que los resultados no se apliquen a otro entorno |

### Diagnóstico resuelto: una comprobación manual y un resultado de carga responden preguntas distintas

Una persona de recepción completa un flujo de recordatorio y confirma que el texto del mensaje se entiende. Por separado, una ejecución automatizada envía 200 solicitudes sintéticas y mide un percentil 95 de 1.8 segundos frente a un objetivo acordado de 1.0 segundo. La comprobación manual aporta evidencia útil sobre la interpretación humana en un flujo; no establece la capacidad ni el tiempo de respuesta bajo carga. La medición automatizada aborda un criterio de rendimiento no funcional, pero no demuestra que el texto del recordatorio sea claro ni que todas las ramas funcionales sean correctas. Conserve el número de solicitudes, el entorno, el percentil medido y el objetivo junto con el resultado. Si la ejecución no cumple el objetivo, repítala con un perfil controlado e investigue antes de comparar entornos o afirmar que existe un defecto de rendimiento en todo el producto.

:::predict Una persona de recepción aprueba el texto del recordatorio, pero una ejecución automatizada con 200 solicitudes sintéticas mide 1.8 segundos en el percentil 95 frente a un objetivo de 1.0 segundo. ¿Qué establece cada resultado?
La revisión manual aporta evidencia de usabilidad o redacción para el flujo probado. La ejecución automatizada de carga demuestra que no se cumplió el criterio de rendimiento medido en el entorno registrado. Mantenga los hallazgos separados y repita la medición de rendimiento con un perfil controlado; ninguno responde la pregunta del otro.
:::

:::warning Errores comunes
- **Llamar prueba funcional a toda comprobación automatizada.** La automatización describe la ejecución; examine el propósito para decidir si comprueba el comportamiento o un atributo de calidad.
- **Tratar un recorrido manual como prueba de rendimiento.** La comprobación de un registro por parte de una persona no representa una carga concurrente grande.
- **Usar una ejecución de pruebas con resultado favorable como prueba de que no existen defectos.** Registre el alcance y los riesgos no cubiertos, y luego seleccione casos adicionales según el impacto.
- **Automatizar una expectativa inestable.** Acuerde primero el comportamiento esperado, especialmente para el redondeo, las fechas y los resultados que dependen de la configuración regional.
- **Confundir las anotaciones de tipos con la validación en tiempo de ejecución.** Use comprobaciones de entrada explícitas cuando la aplicación deba rechazar valores no válidos.
:::

:::exam-lens Enfoque del examen
- Distinga el propósito de las pruebas funcionales del de las pruebas no funcionales.
- Elija la evaluación manual cuando sea importante el criterio humano sobre un flujo de trabajo o su presentación.
- Elija la automatización para comprobaciones repetibles con resultados esperados claros.
- Reconozca que el modo de ejecución y el propósito de la prueba son clasificaciones distintas.
- Indique qué demuestra el resultado de una prueba y qué aspectos deja sin probar su alcance.
:::

## Resumen

- Las pruebas funcionales comprueban el comportamiento requerido; las no funcionales comprueban un atributo de calidad.
- Manual y automatizada describen formas de ejecutar o evaluar pruebas, no el comportamiento que se prueba.
- Use criterios medibles para el rendimiento y otros atributos no funcionales.
- `unittest` y `doctest` de Python permiten realizar comprobaciones automatizadas y repetibles para distintos tipos de evidencias.
- Una prueba aprobada solo se aplica a los casos, datos, entornos y aserciones que se hayan ejercitado.
