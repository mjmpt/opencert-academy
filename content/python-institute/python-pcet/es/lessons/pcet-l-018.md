---
exam: python-pcet
lang: es
id: pcet-l-018
title: Usar aserciones para comprobar las condiciones esperadas
summary: Separe las invariantes de desarrollo de las comprobaciones de entrada que siempre deben estar activas, y verifique
  el comportamiento con unittest.
---

## Escenario

Un distribuidor regional de alimentos modifica una función que valida las cantidades de un archivo de pedidos. Ahora la función devuelve un total plausible incluso cuando una fila contiene una cantidad negativa, y el informe nocturno la acepta. El equipo necesita comprobaciones ejecutables del contrato de la función, además de distinguir claramente entre las aserciones usadas durante el desarrollo y las comprobaciones que deben permanecer activas en producción.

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

## Errores habituales

- **Usar `assert` para validar entradas externas.** Use condicionales explícitos y excepciones deliberadas para los datos que deben comprobarse en todos los modos de ejecución.
- **Colocar tareas necesarias dentro de la expresión.** La optimización puede eliminar la expresión. Calcule los valores necesarios antes de la aserción.
- **Confundir las aserciones del lenguaje con los métodos de prueba.** Use los métodos de aserción de `unittest` para verificar los resultados de las pruebas e informar los fallos.
- **Comprobar solo si el valor es verdadero.** Compare valores exactos o use un método que corresponda a la propiedad que se comprueba.
- **Afirmar una regla de negocio sin verificar.** Confirme primero el requisito y luego codifique la invariante que realmente garantiza.
- **Tratar una sola prueba satisfactoria como prueba de corrección.** Añada casos límite y de entradas inválidas según el contrato de la función.

## Enfoque del examen

- Explique cuándo una instrucción `assert` de Python genera `AssertionError`.
- Reconozca que la optimización puede eliminar las instrucciones assert del lenguaje.
- Elija la validación explícita de entradas para las condiciones que siempre deben aplicarse.
- Use una aserción específica de `unittest.TestCase` para describir el comportamiento esperado.

## Resumen

- La instrucción `assert` comprueba una expectativa del programador y puede generar `AssertionError`.
- La opción `-O` de Python puede eliminar las instrucciones assert y sus expresiones.
- Nunca dependa de `assert` para la seguridad, la validación de entradas o los efectos secundarios necesarios.
- Los marcos de pruebas proporcionan métodos de aserción diseñados para informar expectativas incumplidas.
- Codifique el comportamiento público de forma explícita y cúbralo con pruebas específicas.
