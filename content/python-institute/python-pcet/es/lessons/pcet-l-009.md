---
id: pcet-l-009
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.5
lang: es
title: Prepare documentación de pruebas que respalde una decisión de lanzamiento
summary: Convierta una base de pruebas en casos rastreables, registros de ejecución y un informe claro de defectos.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python)
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - A test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/unittest.html#organizing-test-code
  title: Organizing test code (Python unittest)
  checked: '2026-12-13'
  expect:
  - setUp()
  - tearDown()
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
Una empresa regional de servicios públicos está reemplazando una importación de lecturas de medidores que utiliza su equipo de facturación. El ticket de lanzamiento indica que la importación debe rechazar fechas mal formadas y conservar las lecturas válidas, pero el informe de pruebas solo dice «todas las comprobaciones se aprobaron». El responsable del lanzamiento necesita pruebas que muestren qué se probó, con qué datos y qué ocurrió cuando falló una comprobación.
:::

## Lo que necesita saber

### La documentación comienza con una base de pruebas

Una base de pruebas es información que se utiliza para derivar pruebas. Puede incluir un requisito, un contrato de interfaz, una evaluación de riesgos, una nota de diseño o el historial de defectos. Una condición de prueba es un comportamiento o propiedad que debe examinarse. Un caso de prueba permite ejecutar esa condición al especificar la configuración, las entradas, las acciones y los resultados esperados. Un procedimiento de prueba ordena los casos o describe cómo los ejecuta un evaluador. Estos términos describen distintos niveles de detalle, aunque un equipo pequeño los registre en un solo archivo.

Para la importación de lecturas de medidores, «rechazar fechas mal formadas» es demasiado amplio para reproducir un resultado. Divídalo en condiciones, como un día imposible, una fecha ausente y un día bisiesto aceptado. Asigne a cada condición un identificador de caso y vincúlela con el requisito o riesgo que la motivó. Un caso útil especifica la fila de entrada, cualquier configuración de cuenta necesaria, la operación que se debe ejecutar, la respuesta esperada y el efecto persistente previsto. El evaluador no debería tener que inferir si el rechazo significa un mensaje de error, una fila omitida o un lote fallido.

### Trazabilidad y registros útiles

La trazabilidad conecta los elementos de la base de pruebas con las condiciones, los casos y los resultados. Facilita el análisis de impacto: cuando cambia el analizador de fechas, el equipo puede encontrar las comprobaciones relacionadas. También deja en evidencia los requisitos sin pruebas y los casos sin un propósito claro. La trazabilidad no demuestra la calidad por sí sola. Un vínculo puede apuntar a un caso deficiente, así que los revisores aún deben juzgar si la prueba examina un comportamiento significativo.

Un registro de ejecución captura la versión del caso, la compilación o revisión del código fuente, el entorno, la referencia a los datos de prueba, el resultado real, el estado, la marca de tiempo y el evaluador o la ejecución automatizada. Registre los fallos con suficiente detalle para reproducirlos. Incluya los valores de entrada pertinentes, la salida observada y un fragmento de registro depurado. No copie registros de clientes reales ni secretos en un informe. Un informe de defectos debe identificar la discrepancia entre el comportamiento esperado y el real, las condiciones en las que ocurrió, el impacto y las pruebas. Evite presentar una suposición sobre la causa raíz como un hecho confirmado.

Mantenga estables los identificadores cuando se revise un caso y conserve el historial de revisiones para que un informe pueda interpretarse más adelante. Si el comportamiento esperado cambia porque se aclaró un requisito, registre esa decisión y actualice el caso antes de la siguiente ejecución. De lo contrario, un resultado puede parecer una regresión cuando en realidad cambió el propio oráculo. Si una hoja de cálculo o un sistema de gestión de pruebas almacena estos registros, acuerde los campos obligatorios y el significado de los estados para que los equipos no usen «bloqueado», «no ejecutado» y «fallido» indistintamente.

### Casos de prueba, accesorios y ejecutores en Python

El marco `unittest` de Python separa el caso de prueba del ejecutor que lo ejecuta y genera informes. Un caso de prueba suele heredar de `unittest.TestCase`; los métodos que comienzan con `test` se detectan como comprobaciones. Un accesorio prepara las condiciones compartidas y puede limpiarlas. `setUp()` se ejecuta antes de cada método de prueba y `tearDown()` se ejecuta después. Esto puede evitar que una aserción fallida deje atrás un estado temporal, siempre que la limpieza se coloque en el método correcto del ciclo de vida.

Las aserciones expresan el resultado esperado en un formato que el ejecutor puede informar. `assertEqual` compara valores, mientras que `assertRaises` comprueba que ocurra una excepción específica. Un `assert` simple en el código de prueba puede detener la ejecución, pero las aserciones del marco suelen proporcionar informes de prueba más claros. Mantenga un comportamiento principal por prueba para que un fallo señale una expectativa concreta. Nombres como `test_rejects_impossible_day` comunican mejor la condición del caso que `test_4`.

### Comparación de registros comunes

| Registro | Pregunta principal que responde | Contenido útil |
|---|---|---|
| Caso de prueba | ¿Qué se debe comprobar y cómo? | Condiciones previas, entrada, acción, resultado esperado |
| Registro de ejecución | ¿Qué ocurrió en esta ejecución? | Compilación, entorno, resultado real, estado |
| Informe de defectos | ¿Qué falló y cómo puede reproducirse? | Impacto, pasos, pruebas, resultado esperado frente al real |
| Resumen de pruebas | ¿Qué necesita decidir el responsable del lanzamiento? | Alcance, resultados, riesgos pendientes, recomendación |

Un resumen debe distinguir las comprobaciones completadas de las planificadas o bloqueadas. «Aprobado» solo tiene sentido cuando se indica el alcance. Si un punto de conexión de facturación de terceros no estaba disponible, informe de la limitación y de las pruebas compensatorias. No cuente silenciosamente una prueba de integración omitida como aprobada.

## Cómo funciona en la práctica

Suponga que la función de importación acepta una secuencia de filas y devuelve las lecturas aceptadas. Una prueba específica puede documentar una condición límite:

```python
import unittest
from datetime import date


def parse_day(value):
    year, month, day = (int(part) for part in value.split("-"))
    return date(year, month, day)


class TestMeterDate(unittest.TestCase):
    def test_rejects_impossible_day(self):
        with self.assertRaises(ValueError):
            parse_day("2026-02-30")


if __name__ == "__main__":
    unittest.main()
```

El caso se puede reproducir porque especifica la entrada y la excepción esperada. Un caso complementario debería cubrir una fecha válida y comprobar el valor devuelto. El vínculo al ticket corresponde al registro del caso o al sistema de gestión de pruebas, no a un mensaje de aserción que puede quedar desactualizado. Si el análisis requiere una base de datos temporal, cree el accesorio en `setUp()` y ciérrelo en `tearDown()` o use un administrador de contexto para que la limpieza se realice incluso después de un fallo.

Ejecute el módulo de pruebas desde la raíz del proyecto y conserve su salida junto con el identificador de revisión:

```text
python -m unittest -v test_meter_dates.py
```

El ejecutor en modo detallado nombra cada método detectado e informa de los fallos. El comando por sí solo no constituye un registro completo. Capture la versión de Python, la configuración pertinente y la versión de los datos de prueba en los metadatos de la canalización. Si la ejecución depende de un servicio, indique si era real, local o simulado. Una ejecución local sin fallos no demuestra que la base de datos de producción tenga el mismo esquema.

Para cada requisito, mantenga una fila breve de trazabilidad como `REQ-DATE-04 -> TC-DATE-07 -> run 1842`. La descripción del caso contiene la entrada y el resultado esperado; el registro de ejecución contiene lo que hizo realmente la compilación 1842. Si una ejecución falla, abra un defecto con la entrada exacta y la salida depurada. Cuando esté lista la corrección, vuelva a ejecutar el caso fallido y los casos límite relacionados. Conserve el resultado fallido anterior en vez de sobrescribirlo, porque el historial explica por qué se hizo la corrección.

:::predict El caso de medidor `TC-DATE-07` espera que se acepte `2024-02-29`, pero la ejecución 1842 solo registra «aprobado» y omite la revisión de compilación y el valor real. ¿Este registro permite la trazabilidad y qué falta añadir?

**Respuesta:** Todavía no. Vincule el caso al requisito, registre la compilación y el entorno, y capture el valor aceptado real para que otra persona pueda interpretar y reproducir la ejecución 1842.
:::

:::warning Errores comunes
- **Escribir casos vagos.** Especifique una entrada concreta, una acción y un resultado esperado observable.
- **Registrar solo el recuento de aprobaciones.** Conserve el alcance, la compilación, el entorno y las pruebas del fallo.
- **Tratar un vínculo a un requisito como prueba.** Revise la calidad del caso y su ejecución real.
- **Marcar como aprobadas las pruebas bloqueadas.** Informe claramente de la cobertura omitida y del riesgo para el lanzamiento.
- **Incluir datos sensibles en las pruebas.** Use entradas sintéticas y registros depurados.
:::

:::exam-lens Enfoque del examen
- Distinga las condiciones, los casos, los procedimientos, los resultados y los resúmenes de prueba.
- Explique por qué la trazabilidad ayuda a evaluar la cobertura y el impacto de los cambios.
- Identifique las pruebas necesarias para reproducir un fallo de prueba.
- Reconozca cómo los casos, los accesorios, las aserciones y los ejecutores de `unittest` contribuyen a los registros de ejecución.
:::

## Resumen

- Derive casos de una base de pruebas y haga que cada resultado esperado sea observable.
- Rastree los requisitos o riesgos hasta los casos y los registros de ejecución.
- Registre la revisión, el entorno, el resultado real y las pruebas de fallo.
- Mantenga los informes de defectos basados en hechos, reproducibles y libres de datos sensibles.
- Informe el alcance y el trabajo bloqueado para que la decisión de lanzamiento refleje las pruebas reales.
