---
id: pcet-l-001
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.1
lang: es
title: Las pruebas aportan evidencia sobre el comportamiento, no prueban la perfección
summary: Use requisitos, comprobaciones y riesgos para averiguar qué hace el software, reconociendo los límites de las pruebas finitas.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET-30-01 Exam Syllabus
  checked: '2026-12-13'
  expect:
  - Define software testing as the process of verifying that software meets its intended requirements
  - impossibility of proving the absence of all defects
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - test case is the individual unit of testing
  - test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - executes those sessions to verify that they work exactly as shown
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
Un distribuidor regional de alimentos modifica el servicio Python que calcula las tarifas de entrega. Una versión superó sus ejemplos habituales, pero se cobró incorrectamente un pedido cuya distancia apenas superaba el rango probado. El responsable del servicio pide al analista de pruebas que explique qué establecen las comprobaciones existentes, qué pasaron por alto y qué evidencia debería añadirse antes de la próxima versión.
:::

## Lo que necesita saber

### Las pruebas comparan el comportamiento observado con un criterio

Las pruebas de software son un conjunto de actividades que se utilizan para evaluar un producto de trabajo y determinar si cumple los requisitos establecidos. El producto de trabajo puede ser un programa en ejecución, un componente, un archivo de configuración o documentación. Una prueba establece condiciones o entradas, observa un resultado y lo compara con un criterio. Para el servicio de entregas, un requisito podría indicar que un pedido local cuya distancia sea inferior a un umbral determinado recibe una tarifa fija. Una prueba puede calcular el resultado para un pedido elegido y compararlo con la tarifa esperada.

El criterio importa. Si un analista escribe un valor esperado basándose en la implementación en lugar de la política de tarifas aprobada, la prueba puede conservar el mismo error que el código. Una prueba puede ejecutarse perfectamente y aun así aportar evidencia débil si el resultado esperado es incorrecto, falta el requisito pertinente o la entrada no representa un límite significativo. Por ello, el diseño de pruebas comienza por comprender el comportamiento previsto e identificar cómo se puede observar el resultado.

Un defecto es una falla en un producto de trabajo. Un fallo es un evento observado en el que un sistema no funciona según lo esperado. Las pruebas pueden revelar defectos al provocar un fallo, pero no todos los defectos causan un fallo visible en cada ejecución. Un defecto puede requerir una entrada, secuencia, entorno o condición de tiempo específicos. Una ejecución aprobada significa que las comprobaciones seleccionadas se aprobaron en las condiciones probadas. No significa que se hayan examinado todos los estados posibles.

### Las pruebas respaldan las decisiones y reducen la incertidumbre

Las pruebas informan decisiones como determinar si un cambio está listo para su lanzamiento, si una corrección resuelve un problema notificado o si se necesita investigar más. Pueden revelar discrepancias y proporcionar información sobre la calidad. Repetir las comprobaciones después de un cambio puede descubrir regresiones, es decir, casos en los que deja de funcionar un comportamiento que antes funcionaba.

Las pruebas también cumplen una función preventiva. Un equipo que aclara los requisitos, revisa ejemplos y prueba un cambio pequeño antes de integrarlo puede descubrir ambigüedades o suposiciones erróneas antes de que lleguen a los clientes. Esto no convierte las pruebas en una garantía contra fallos. Permite recibir comentarios antes, cuando el diagnóstico y la corrección pueden causar menos trastornos. El valor proviene de realizar comprobaciones pertinentes y actuar en consecuencia, no de la cantidad bruta de pruebas.

`unittest` de Python proporciona casos de prueba para respuestas específicas a determinadas entradas. Los accesorios pueden preparar condiciones compartidas y realizar tareas de limpieza. Las suites agrupan comprobaciones y los ejecutores las ejecutan e informan de los resultados. Estas funciones organizan evidencia reproducible. Un resumen en verde solo informa de las pruebas ejecutadas, no de comportamientos que no se hayan descrito.

### Las pruebas finitas tienen límites claros

Los programas suelen aceptar muchas entradas posibles e interactuar con distintos datos, usuarios, dispositivos y servicios externos. Incluso una función pequeña puede tener muchas más combinaciones de entrada posibles de las que un equipo puede probar individualmente. Probar todas las entradas posibles suele ser poco práctico, y las pruebas no pueden demostrar la ausencia de todos los defectos. Esta limitación no es motivo para omitir las pruebas. Es motivo para seleccionar casos según los requisitos, los riesgos, los límites y el uso probable.

Una suite de pruebas también está limitada por su oráculo, es decir, el método que utiliza para decidir qué resultado es correcto. Si un resultado esperado se copia de una hoja de cálculo defectuosa, las comprobaciones automatizadas pueden confirmar sistemáticamente la tarifa equivocada. Si una comprobación solo afirma que la función no se bloquea, puede pasar por alto un importe plausible, pero incorrecto. Los analistas deberían preguntarse tanto si el programa se ejecutó como si el comportamiento observado cumplió un criterio fiable.

Las pruebas pueden ser demasiado limitadas, estar desactualizadas o no estar bien aisladas. Una prueba que solo se aprueba porque otra inicializó un estado global puede fallar cuando se ejecuta por separado. Una prueba que utiliza un servicio de pagos o despacho activo puede ser lenta e impredecible. Una prueba de un único caso satisfactorio puede no explorar datos no válidos, valores límite ni respuestas ante fallos. La evidencia de pruebas adecuada registra el alcance y las condiciones pertinentes para que quienes la lean no generalicen en exceso a partir de un resultado aprobado.

### Use los riesgos para seleccionar comprobaciones útiles

Cuando el tiempo sea limitado, dé prioridad a los comportamientos cuyo fallo tendría el mayor impacto o que probablemente fallen. En un servicio de tarifas de entrega, cobrar de más a todos los clientes tiene un impacto directo en las finanzas y la confianza. Un defecto de formato poco frecuente en un mensaje interno de depuración puede tener un impacto inmediato menor. Considere el impacto, la probabilidad, la exposición y el costo de detectar un problema después del lanzamiento. Estos factores ayudan a seleccionar pruebas de gran valor; no demuestran matemáticamente que las áreas no probadas sean seguras.

Las pruebas pueden ser estáticas o dinámicas. Las pruebas estáticas examinan un producto de trabajo sin ejecutar el programa, por ejemplo, al revisar un requisito o leer código. Las pruebas dinámicas ejecutan el software y observan su comportamiento. Ambas aportan distintos tipos de evidencia. Una revisión puede detectar una fórmula poco clara antes de la ejecución, mientras que una prueba puede demostrar el resultado real para una entrada seleccionada. Ningún método por sí solo cubre todos los riesgos.

| Actividad | Qué examina | Ejemplo de evidencia | Principal limitación |
|---|---|---|---|
| Revisión de requisitos | Comportamiento previsto antes de la implementación | Se identifica un umbral de distancia ambiguo | No muestra si el código en ejecución se comporta correctamente |
| Revisión de código | Código fuente y decisiones de implementación | Se detecta una expresión de redondeo incorrecta | Puede no revelar interacciones durante la ejecución |
| Prueba dinámica | Comportamiento ejecutado en condiciones seleccionadas | La tarifa de un pedido límite coincide con la política | Solo cubre las condiciones y entradas elegidas |
| Supervisión en producción | Comportamiento real del servicio después del lanzamiento | Se detecta una distribución inesperada de tarifas | Por lo general, observa el impacto después de que comienza la exposición |

## Cómo funciona en la práctica

El analista obtiene primero la política de tarifas aprobada y registra los límites pertinentes. Supongamos que una ruta local de hasta 10 km, inclusive, cuesta 5 unidades, y que una ruta local más larga cuesta 8 unidades. La función recibe una distancia numérica y devuelve una tarifa. Los ejemplos siguientes usan `unittest` y se pueden guardar como `test_fees.py` junto a `fees.py`.

```python
import unittest
from fees import delivery_fee

class DeliveryFeeTests(unittest.TestCase):
    def test_short_route(self):
        self.assertEqual(delivery_fee(4.0), 5)

    def test_threshold_is_included(self):
        self.assertEqual(delivery_fee(10.0), 5)

    def test_just_over_threshold(self):
        self.assertEqual(delivery_fee(10.1), 8)

if __name__ == "__main__":
    unittest.main()
```

Ejecute el archivo con `python3 test_fees.py`. El ejecutor detecta los métodos que comienzan con `test`, ejecuta cada caso e informa de los fallos respecto a las aserciones. Los casos del límite exacto y de justo por encima del límite son importantes porque una condición como `distance < 10` difiere de `distance <= 10`. Un único valor habitual, como 4 km, no permitiría distinguir esas implementaciones.

Antes de confiar en la suite, confirme que la política realmente dice «hasta 10 km, inclusive». Si esa redacción no está resuelta, registre la pregunta y pida al responsable del producto que tome una decisión. No elija silenciosamente una interpretación en el resultado esperado. La prueba debe codificar un criterio aceptado y el requisito debe poder vincularse a la comprobación.

Una secuencia de desarrollo útil consiste en identificar el requisito, elegir entradas representativas y de límite, definir los resultados esperados de forma independiente, ejecutar las comprobaciones, investigar los fallos y repetir las pruebas pertinentes después de una corrección. Si se informa de un cobro excesivo, conserve la entrada que produjo el fallo y la tarifa esperada como caso de regresión. Después, añada valores cercanos a ambos lados del límite. Así se obtiene evidencia duradera de que el defecto específico ya no aparece en esas condiciones.

Indique qué no se cubrió. Las tres comprobaciones no prueban distancias negativas, entradas no numéricas, conversión de divisas, disponibilidad de la base de datos ni pedidos simultáneos. Estos aspectos pueden ser importantes, pero su prioridad depende del contrato del sistema y de los riesgos. Un resumen como «se aprobaron tres reglas de tarifas para rutas locales numéricas» es más preciso que «el servicio no tiene defectos».

### Diagnóstico resuelto: el caso límite contradice la regla de tarifa aprobada

La política aprobada indica que una ruta local de hasta 10 km, inclusive, cuesta 5 unidades. Una comprobación de la versión con 4 km pasa, pero un pedido reproducido con exactamente 10 km devuelve 8. El defecto probable es una comparación estricta como `distance < 10` cuando el criterio exige `distance <= 10`. El fallo de prueba es la discrepancia observada entre el comportamiento real y el esperado. Antes de editar el código, confirme que la redacción de la política está aprobada y que la entrada usa las mismas unidades y categoría de ruta. Después conserve el caso de exactamente 10 km como comprobación de regresión y añada un caso cercano al otro lado del límite. Ambos resultados aportan más evidencia que una ruta ordinaria, aunque aún no cubren distancias no válidas, conversión monetaria ni otras reglas de entrega.

:::predict La regla aprobada asigna 5 unidades a las rutas locales de hasta 10 km inclusive. Una entrada reproducida de exactamente 10 km devuelve 8, mientras que una comprobación con 4 km pasa. ¿Qué debe verificar y probar después el analista?
Confirme el límite inclusivo aprobado y que la entrada sea una distancia numérica local expresada en kilómetros. Conserve 10 km como caso de regresión y luego pruebe un valor apenas superior al límite, como 10.1 km, frente al resultado independiente aprobado de 8 unidades. El caso ordinario de 4 km no distingue `<` de `<=`.
:::

:::warning Errores comunes
- **Tratar una suite aprobada como una prueba concluyente.** Indique qué comportamientos y condiciones se comprobaron e identifique las brechas importantes.
- **Escribir los valores esperados a partir de la implementación.** Derive las expectativas de un requisito aprobado o de un cálculo independiente.
- **Probar solo entradas habituales.** Incluya límites y entradas no válidas o inusuales representativas cuando el contrato las defina.
- **Contar los casos como medida de calidad.** Revise su pertinencia, independencia y resultados esperados en lugar de perseguir una gran cantidad bruta.
- **Ignorar la evidencia estática.** Revise los requisitos y el código, además de ejecutar comprobaciones, cuando cada método pueda detectar problemas distintos.
:::

:::exam-lens Enfoque del examen
- Explique cómo las pruebas comparan el comportamiento real u observado con un criterio.
- Reconozca las contribuciones de las pruebas a la retroalimentación, la detección de defectos y la prevención.
- Explique por qué las pruebas aprobadas no pueden establecer la ausencia de todos los defectos.
- Elija casos pertinentes para los límites y los riesgos en lugar de basarse únicamente en entradas habituales.
:::

## Resumen

- Las pruebas evalúan el comportamiento u otros productos de trabajo con respecto a criterios establecidos.
- La utilidad de la evidencia depende de requisitos, entradas, observaciones y resultados esperados sólidos.
- Las pruebas respaldan las decisiones de lanzamiento e investigación, pero no demuestran la ausencia de defectos.
- La selección finita de pruebas debería reflejar los límites, el uso probable y el impacto potencial.
- La revisión estática y la ejecución dinámica aportan distintos tipos de evidencia.
