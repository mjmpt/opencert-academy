---
id: pcet-l-018
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.2
lang: es
title: Usar aserciones para comprobar las condiciones esperadas
summary: Separe las invariantes de desarrollo de las comprobaciones de entrada que siempre deben estar activas, y verifique el comportamiento
  con unittest.
origin: ai-draft
sources:
- url: https://docs.python.org/3/reference/simple_stmts.html#the-assert-statement
  title: The assert statement (Python language reference)
  checked: '2026-12-13'
  expect:
  - debugging assertions
  - no code for an assert statement
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework (Python documentation)
  checked: '2026-12-13'
  expect:
  - assertEqual
  - more specific methods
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
Un distribuidor regional de alimentos modifica una función que valida las cantidades de un archivo de pedidos. Ahora la función devuelve un total plausible incluso cuando una fila contiene una cantidad negativa, y el informe nocturno la acepta. El equipo necesita comprobaciones ejecutables del contrato de la función, además de distinguir claramente entre las aserciones usadas durante el desarrollo y las comprobaciones que deben permanecer activas en producción.
:::

## Lo que necesita saber

### Una aserción expresa una condición esperada

La instrucción `assert` de Python comprueba una expresión mientras se ejecuta el programa. Si la expresión es verdadera, la ejecución continúa. Si es falsa, Python genera `AssertionError`, que puede incluir una expresión de mensaje. Esto sirve para documentar y comprobar supuestos durante el desarrollo, como una invariante interna que debería cumplirse después de un cálculo.

Una aserción no es un mecanismo general de validación de entradas. Python puede omitir las instrucciones assert cuando se solicita la optimización con `-O`. Por lo tanto, un programa no debe depender de `assert` para rechazar entradas que no sean de confianza, aplicar autorizaciones, validar un pago o proteger la integridad de los datos. Esas comprobaciones requieren lógica condicional ordinaria que se ejecute en todos los modos y genere un error o resultado intencional. Las aserciones describen las expectativas del programador, no un límite de seguridad.

La condición debe ser específica y fácil de entender. `assert total >= 0` expresa qué debe cumplirse. Un mensaje como `assert total >= 0, 'negative order total'` puede aportar contexto. Evite expresiones costosas o llamadas a funciones dentro de una aserción, porque la ejecución optimizada puede omitir toda la instrucción y su expresión. Si la llamada realiza una tarea necesaria, asigne primero su resultado y luego valídelo con lógica normal.

### Las aserciones en las pruebas son herramientas diferentes

Un marco de pruebas proporciona métodos de aserción que informan fallos estructurados. En `unittest`, métodos como `assertEqual`, `assertIsNone`, `assertIn` y `assertRaises` expresan comprobaciones habituales y generan diagnósticos útiles. Estos son métodos de un caso de prueba, no la instrucción `assert` del lenguaje Python. Siguen formando parte de la ejecución de las pruebas con el ejecutor habitual y deben usarse para verificar resultados.

Prefiera una aserción de prueba específica cuando exista. `self.assertEqual(actual, expected)` comunica ambos valores y ofrece un informe de fallo más claro que `self.assertTrue(actual == expected)`. `assertRaises` comprueba que una operación genere la excepción prevista. Una prueba satisfactoria solo confirma la entrada y el comportamiento que ejercitó; no demuestra que todas las entradas posibles sean correctas.

### Precondiciones, invariantes y poscondiciones

Una precondición describe lo que debe proporcionar quien llama. Una invariante es una propiedad que debería seguir siendo verdadera dentro de un componente. Una poscondición describe lo que promete una función después de completarse. Las aserciones pueden hacer visibles las invariantes internas durante el desarrollo. Los requisitos de entrada pública deben aplicarse mediante código ordinario, ya que quienes llaman pueden proporcionar valores inválidos o maliciosos.

Por ejemplo, un analizador de cantidades puede rechazar un número negativo con `ValueError`. Sus pruebas deben verificar tanto los casos aceptados como los rechazados. Después de procesar filas válidas, una aserción interna puede comprobar que el subtotal no sea negativo, si el dominio garantiza esa propiedad. No afirme una propiedad que una entrada legítima pueda incumplir. Una aserción incorrecta puede detener trabajo válido y ocultar la falta de una regla de negocio.

| Comprobación | Mecanismo adecuado | Motivo |
| --- | --- | --- |
| Rechazar entradas externas inválidas | `if` más una excepción o resultado deliberado | Sigue activa con la optimización |
| Verificar una invariante interna de desarrollo | `assert condition` | Documenta de forma concisa los supuestos del programador |
| Comparar la salida real con una expectativa de prueba | `self.assertEqual(actual, expected)` | Informa los valores cuando no coinciden |
| Confirmar que una operación genera una excepción | `self.assertRaises(ExpectedError)` | Prueba el comportamiento de las excepciones de forma explícita |

## Cómo funciona en la práctica

El analizador del distribuidor rechaza los datos inválidos de forma explícita. Luego, las pruebas cubren cantidades normales, cero y entradas negativas. Una aserción de desarrollo comprueba una invariante después de sumar las filas validadas. La condición que rechaza el valor externo es código ordinario, por lo que sigue siendo efectiva cuando Python se ejecuta con optimización.

```python
def line_total(quantity, unit_price):
    if quantity < 0:
        raise ValueError("quantity must not be negative")
    total = quantity * unit_price
    assert total >= 0, "validated line total must be nonnegative"
    return total
```

Un módulo de prueba puede hacer ejecutable el contrato:

```python
import unittest

from orders import line_total


class LineTotalTests(unittest.TestCase):
    def test_valid_quantity(self):
        self.assertEqual(line_total(3, 4.50), 13.50)

    def test_zero_quantity(self):
        self.assertEqual(line_total(0, 4.50), 0.0)

    def test_negative_quantity_is_rejected(self):
        with self.assertRaises(ValueError):
            line_total(-1, 4.50)


if __name__ == "__main__":
    unittest.main()
```

Ejecute el módulo con `python -m unittest -v test_orders.py`. Las pruebas con nombre muestran el comportamiento cubierto. La prueba de entradas negativas verifica la ruta de validación explícita. No se limita a comprobar que haya fallado alguna aserción, porque el comportamiento público previsto es `ValueError`. Si más adelante el equipo ejecuta la aplicación con optimización, ese contrato se mantiene.

Ahora considere una alternativa arriesgada: `assert quantity >= 0` al inicio de `line_total`. Con la ejecución normal, una entrada inválida genera `AssertionError`. Con `python -O`, se omite esa instrucción, por lo que la función continúa y devuelve un total negativo. Por eso, la condición que valida la entrada usa `if` y `raise`. La aserción posterior comprueba una condición que debería cumplirse tras validar la entrada y aplicar las reglas de multiplicación. Si una regla de negocio permite precios negativos, debe revisarse la propia invariante en lugar de conservarla sin pensar.

Haga que cada aserción explique un contrato significativo. Una prueba que comprueba solo `assertTrue(result)` puede pasar con muchos valores incorrectos, porque cualquier cadena no vacía, número distinto de cero o colección no vacía es verdadera. Compare el valor esperado exacto o use un método más específico. Al comprobar cálculos de punto flotante, defina una tolerancia adecuada en lugar de asumir que todo resultado aritmético puede representarse exactamente. Las entradas de prueba deben cubrir los límites importantes para el requisito, como cero, la cantidad válida más pequeña y los valores negativos inválidos.

### Diagnóstico resuelto: la optimización elimina una aserción usada para validar entradas

Un endpoint de cantidad rechaza `-1` durante el desarrollo porque su primera línea es `assert quantity >= 0`. Con `python -O`, la misma función acepta el valor y devuelve un total de línea negativo porque Python omite las instrucciones assert durante la ejecución optimizada. La entrada de quien llama es externa, así que rechazarla forma parte del contrato público y requiere lógica condicional ordinaria. Sustituya esa protección por `if quantity < 0: raise ValueError(...)` y reserve una aserción independiente para un invariante interno documentado que se derive de datos validados. Ejecute la prueba de entrada no válida tanto normalmente como con optimización para confirmar que el contrato de la API se mantiene. Una aserción de `unittest`, como `assertRaises`, pertenece al código de prueba y la optimización de las instrucciones assert de la aplicación no la elimina.

:::predict Una función comienza con `assert quantity >= 0`; `line_total(-1, 4)` genera una excepción en una ejecución normal, pero devuelve un valor negativo con `python -O`. ¿Qué corrección conserva el contrato de entrada?
Use una comprobación explícita `if quantity < 0` que genere el `ValueError` documentado y pruebe la entrada no válida en ejecución normal y optimizada. Reserve `assert` para un invariante interno. Python puede omitir las instrucciones assert de la aplicación con `-O`.
:::

```oca-lab
{
  "id": "pcet-l-018-validate-input-with-explicit-guard",
  "type": "branch",
  "title": "Validar la entrada con una protección explícita",
  "prompt": "Mantenga activas las comprobaciones de entradas públicas y use aserciones para expectativas internas.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una función de cantidad empieza con `assert quantity >= 0`. Rechaza `-1` normalmente, pero con `python -O` devuelve un total negativo. ¿Qué cambio aplica el contrato de entrada pública en ambos modos?",
      "choices": [
        {
          "label": "Mantener assert y añadir un comentario que indique que quienes llaman deben evitar valores negativos.",
          "verdict": "avoid",
          "outcome": "Un comentario no aplica el contrato cuando la ejecución optimizada omite la aserción.",
          "explain": "Rechace valores externos no válidos con lógica condicional ejecutable."
        },
        {
          "label": "Sustituir la protección por `if quantity < 0: raise ValueError(...)` y probar esa excepción documentada.",
          "verdict": "best",
          "outcome": "El código condicional ordinario sigue activo con optimización y rechaza deliberadamente la cantidad no válida.",
          "explain": "`python -O` puede eliminar las instrucciones assert de la aplicación.",
          "next": "second"
        },
        {
          "label": "Capturar todas las excepciones alrededor del cálculo y devolver cero.",
          "verdict": "avoid",
          "outcome": "Esto oculta la entrada no válida y defectos ajenos tras un total aparentemente razonable.",
          "explain": "Genere el error específico documentado para este valor no válido."
        }
      ]
    },
    "second": {
      "prompt": "Después de la protección explícita, una cantidad validada y un precio unitario no negativo implican un total no negativo. ¿Cuál es el uso adecuado de `assert total >= 0`?",
      "choices": [
        {
          "label": "Tratarla como el único mecanismo para rechazar una cantidad de entrada no confiable.",
          "verdict": "avoid",
          "outcome": "La aserción se ejecuta después del cálculo y puede omitirse con optimización.",
          "explain": "No puede sustituir la protección de entrada pública."
        },
        {
          "label": "Usarla como invariante interno documentado, mientras `unittest.assertRaises` comprueba el comportamiento público con entrada no válida.",
          "verdict": "best",
          "outcome": "La expectativa interna y la aserción del contrato en la prueba tienen fines distintos.",
          "explain": "Los métodos de prueba siguen siendo código de prueba normal; el caso trata de assert en la aplicación."
        },
        {
          "label": "Mover el cálculo del total dentro de la expresión assert para que solo se ejecute en la comprobación.",
          "verdict": "avoid",
          "outcome": "La optimización podría eliminar trabajo necesario para producir el valor devuelto.",
          "explain": "Calcule los valores necesarios antes de comprobar un invariante interno."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Usar `assert` para validar entradas externas.** Use condicionales explícitos y excepciones deliberadas para los datos que deben comprobarse en todos los modos de ejecución.
- **Colocar tareas necesarias dentro de la expresión.** La optimización puede eliminar la expresión. Calcule los valores necesarios antes de la aserción.
- **Confundir las aserciones del lenguaje con los métodos de prueba.** Use los métodos de aserción de `unittest` para verificar los resultados de las pruebas e informar los fallos.
- **Comprobar solo si el valor es verdadero.** Compare valores exactos o use un método que corresponda a la propiedad que se comprueba.
- **Afirmar una regla de negocio sin verificar.** Confirme primero el requisito y luego codifique la invariante que realmente garantiza.
- **Tratar una sola prueba satisfactoria como prueba de corrección.** Añada casos límite y de entradas inválidas según el contrato de la función.
:::

:::exam-lens Enfoque del examen
- Explique cuándo una instrucción `assert` de Python genera `AssertionError`.
- Reconozca que la optimización puede eliminar las instrucciones assert del lenguaje.
- Elija la validación explícita de entradas para las condiciones que siempre deben aplicarse.
- Use una aserción específica de `unittest.TestCase` para describir el comportamiento esperado.
:::

## Resumen

- La instrucción `assert` comprueba una expectativa del programador y puede generar `AssertionError`.
- La opción `-O` de Python puede eliminar las instrucciones assert y sus expresiones.
- Nunca dependa de `assert` para la seguridad, la validación de entradas o los efectos secundarios necesarios.
- Los marcos de pruebas proporcionan métodos de aserción diseñados para informar expectativas incumplidas.
- Codifique el comportamiento público de forma explícita y cúbralo con pruebas específicas.
