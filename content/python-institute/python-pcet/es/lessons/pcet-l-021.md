---
id: pcet-l-021
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.5
lang: es
title: Diseño de pruebas de caja negra a partir del comportamiento observable
summary: Derive clases de equivalencia y pruebas de límites a partir de un contrato público de entradas y, luego, compruebe las salidas sin depender
  de los detalles de implementación.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - assertEqual()
- url: https://docs.python.org/3/library/doctest.html
  title: doctest, Test interactive Python examples
  checked: '2026-12-13'
  expect:
  - then executes those sessions to verify that they work exactly as shown
  - regression testing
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
Un pequeño proveedor de nóminas recibe un ticket después de que un cliente informa que se le aplicó la tarifa de horas extra a un turno de exactamente ocho horas. Otra parte del equipo mantiene la función, y quien realiza las pruebas dispone de las reglas publicadas, pero no de su diseño interno. La tarea consiste en exponer el defecto de comportamiento con pruebas que sigan siendo útiles si se reescribe la implementación.
:::

## Lo que necesita saber

### Empiece por el contrato

Las pruebas de caja negra seleccionan entradas y evalúan resultados visibles externamente. El diseño comienza con un contrato: el dominio de entradas aceptadas, el significado de las salidas, el comportamiento ante errores y los efectos secundarios pertinentes. El contrato puede proceder de una página de requisitos, un esquema de API, una historia de usuario o una regla de negocio aprobada. No infiera un requisito a partir de lo que hace el código actual. Eso convertiría un defecto en parte del oráculo de pruebas.

Para el ejemplo de nómina, suponga que la regla aprobada es la siguiente: una cantidad no negativa de horas se remunera con la tarifa base hasta ocho horas, y las horas que superen las ocho se pagan como horas extra a 1.5 veces la tarifa base. Las entradas son una cantidad de horas y una tarifa horaria base. El resultado observable es el salario bruto redondeado a centavos. Los valores negativos no válidos se rechazan con `ValueError`. Estas declaraciones definen qué se debe probar. No especifican si el código usa un bucle, una condición o una biblioteca decimal.

El resultado esperado se denomina oráculo. Un oráculo puede ser un valor calculado de forma independiente, una invariante documentada, una implementación de referencia o un error esperado aprobado explícitamente. Si los valores esperados se copian del programa sometido a prueba, es posible que la prueba simplemente confirme el mismo defecto dos veces. Mantenga los cálculos transparentes y lo bastante sencillos para que una persona revisora pueda verificarlos.

### Divida el espacio de entradas en particiones

La partición de equivalencia agrupa entradas que deberían seguir la misma regla. Un valor representativo de cada clase puede revelar un error que afecte a toda la clase, pero una sola muestra no demuestra que todos sus valores se comporten correctamente. Para las horas, las clases útiles incluyen las horas negativas, los valores entre cero y ocho, exactamente ocho y los valores superiores a ocho. También puede ser necesario definir clases para las tarifas si el contrato las restringe, como las tarifas cero o negativas. No invente restricciones que no figuren en el contrato.

El análisis de valores límite se centra en las transiciones entre clases. Los puntos importantes están justo por debajo del límite, en el límite y justo por encima. Para el umbral de ocho horas, pruebe 7.99, 8 y 8.01 horas si el sistema admite centésimas de hora. Si la entrada se limita a minutos enteros, elija el minuto válido más cercano a cada lado. Las pruebas de límites detectan comparaciones con errores de uno, como cuando `>` se reemplaza por `>=`.

Las combinaciones también importan. Una tarifa cero con horas extra puede ser válida y, aun así, debe dar como resultado cero de pago. Una entrada muy grande puede revelar un desbordamiento o un límite no documentado, pero pruebe solo valores dentro del rango admitido, a menos que se exija explícitamente robustez más allá del contrato. Las pruebas por pares pueden reducir la cantidad de combinaciones cuando existen muchos campos independientes, pero no sustituyen las pruebas de interacciones críticas.

### Elija las técnicas de forma deliberada

Las tablas de decisión son útiles cuando se combinan varias condiciones. Por ejemplo, un descuento puede depender de la membresía y del importe de la compra. Enumere las condiciones y la acción esperada para cada combinación significativa. Las pruebas de transición de estado son más apropiadas para un flujo de trabajo cuya siguiente acción válida depende de su estado actual. Los árboles de clasificación o las combinaciones por pares pueden ayudar cuando se multiplican las dimensiones de entrada. Todas las técnicas siguen basándose en el requisito y en un oráculo de pruebas.

Un caso de prueba debe ser lo bastante específico para diagnosticar un fallo: indique la entrada, el resultado esperado y el requisito que cubre. `test_overtime_starts_above_eight_hours` informa a quien mantiene el sistema qué regla falló. Un caso llamado `test_pay_3` no lo hace. Cuando sea práctico, mantenga las pruebas independientes para que un error en la configuración de una no oculte los resultados de otras pruebas no relacionadas. `unittest` de Python describe un caso de prueba como la comprobación de una respuesta específica a determinadas entradas y proporciona métodos de aserción para expresar los resultados esperados.

Las pruebas de caja negra no significan que quienes prueban deban evitar leer el código fuente en todas las situaciones. Significan que el comportamiento esperado se selecciona a partir de requisitos externos, no de la estructura del código. Inspeccionar el código fuente puede ayudar a identificar escenarios que faltan o a explicar un fallo, mientras las pruebas siguen siendo válidas después de una refactorización.

## Cómo funciona en la práctica

El equipo de nómina expone una función sencilla. El ejemplo siguiente implementa el contrato supuesto. Sus pruebas usan clases de equivalencia representativas y valores alrededor del umbral. Ejecute el archivo con Python 3; `unittest` descubre métodos cuyos nombres comienzan con `test`.

```python
import unittest


def gross_pay(hours, rate):
    if hours < 0 or rate < 0:
        raise ValueError("hours and rate must be non-negative")
    regular = min(hours, 8)
    overtime = max(hours - 8, 0)
    return round(regular * rate + overtime * rate * 1.5, 2)


class GrossPayTests(unittest.TestCase):
    def test_below_threshold(self):
        self.assertEqual(gross_pay(7, 20), 140.00)

    def test_at_threshold(self):
        self.assertEqual(gross_pay(8, 20), 160.00)

    def test_above_threshold(self):
        self.assertEqual(gross_pay(10, 20), 220.00)

    def test_negative_hours_are_rejected(self):
        with self.assertRaises(ValueError):
            gross_pay(-1, 20)


if __name__ == "__main__":
    unittest.main()
```

El resultado por encima del umbral se puede comprobar de forma independiente: ocho horas regulares producen 160 y dos horas extra producen 60. La prueba de exactamente ocho horas es especialmente importante. Un defecto que aplique horas extra al llegar a ocho podría superar una prueba que use solo seis y diez horas si el cálculo de estas últimas estuviera implementado con un error independiente que enmascarara la transición. Las pruebas deben aislar las reglas tanto como sea posible.

Para un informe de defecto real, conserve la entrada, el resultado esperado, el resultado real, el entorno y los pasos para reproducirlo. Un informe conciso podría indicar que `hours=8, rate=20` debería producir `160.00` según la política PAY-17, pero devolvió `170.00` en Python 3. Incluya la salida de la prueba, no una conjetura sobre qué línea causó el problema. Así, la persona desarrolladora podrá investigar la implementación mientras el requisito permanece claro.

### Compare las opciones de diseño de pruebas

| Técnica | Resulta útil cuando | Ejemplo en este caso | Limitación principal |
|---|---|---|---|
| Partición de equivalencia | Las entradas siguen reglas distintas según la clase | Horas negativas, regulares y extra | Los valores representativos no cubren todos los valores |
| Análisis de valores límite | El comportamiento cambia en un umbral | 7.99, 8 y 8.01 horas | Depende de la precisión válida de las entradas |
| Tabla de decisión | Varias condiciones determinan conjuntamente un resultado | Categoría de tarifa y tipo de turno | Puede crecer rápidamente cuando hay muchas condiciones |
| Pruebas de transición de estado | Las acciones válidas dependen del estado actual | Ejecución de nómina: presentada, aprobada, pagada | No se centra en los límites de entradas numéricas |

### Diagnóstico resuelto: un contrato de umbral necesita representantes a ambos lados

Una regla de nómina paga las horas regulares hasta 8 y aplica un multiplicador de horas extra por encima de 8. Las pruebas actuales usan 7 y 10 horas, pero omiten exactamente 8. Esos casos cubren dos particiones generales, pero no establecen a qué lado pertenece el límite. Añada una prueba con 8 y derive el resultado esperado de la regla aprobada; con una tarifa de 20, ocho horas regulares producen 160. Después conserve el caso de 10 horas, donde ocho horas regulares producen 160 y dos horas extra producen 60, para un total de 220. Si se admiten horas fraccionarias, la precisión permitida determina si 8.01 es un representante válido del límite. No deduzca la granularidad de entrada solo a partir de la implementación.

:::predict La regla aprobada aplica horas extra solo por encima de 8 horas, pero las pruebas actuales cubren 7 y 10 y omiten exactamente 8. Con una tarifa de 20, ¿qué evidencia límite falta?
Añada el caso de exactamente 8 horas y espere 160 por las ocho horas regulares. Conserve el caso de 10 horas con un total esperado de 220 para verificar la regla por encima del límite. Confirme la precisión admitida para horas fraccionarias antes de usar 8.01 como otro representante.
:::

:::warning Errores frecuentes
- **Probar solo entradas típicas.** Incluya valores representativos de cada clase y las transiciones en las que cambia la regla.
- **Tratar la implementación como especificación.** Confirme el comportamiento esperado en un contrato aprobado o con la persona responsable.
- **Usar resultados esperados imprecisos.** Especifique valores exactos, unidades y tipos de error para que el fallo de la prueba sea claro.
- **Elegir un límite imposible.** Respete la precisión de entrada y las reglas de validación de la interfaz.
- **Combinar demasiadas condiciones en una prueba.** Separe los casos para que un fallo apunte a un solo comportamiento.
- **Suponer que una muestra aprobada demuestra una clase entera.** Aporta evidencia, no una prueba; añada casos basados en riesgos para las excepciones probables.
:::

:::exam-lens Enfoque del examen
- Identifique las particiones de entradas que deberían producir el mismo tipo de resultado.
- Seleccione valores inmediatamente alrededor del límite de una regla de negocio.
- Distinga un resultado esperado de un detalle de implementación.
- Elija tablas de decisión para condiciones que interactúan y pruebas de estado para flujos de trabajo.
:::

## Resumen

- Las pruebas de caja negra derivan las expectativas de requisitos observables.
- Las particiones de equivalencia reducen el espacio de entradas y conservan grupos de reglas significativos.
- Las pruebas de límites examinan valores justo por debajo, en el límite y justo por encima de una transición.
- Un oráculo claro y un nombre de prueba que facilite el diagnóstico hacen que los fallos sean útiles para quienes mantienen el sistema.
- `unittest` de Python expresa valores y excepciones esperados en pruebas ejecutables.
