---
id: pcet-l-012
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.2
lang: es
title: Pruebe el comportamiento con pruebas específicas de Python
summary: Ejecute pruebas controladas del comportamiento real de Python, elija aserciones que revelen fallos y use doctests cuando los ejemplos
  ejecutables formen parte del contrato.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - The setUp() and tearDown() methods allow you to define instructions
- url: https://docs.python.org/3/library/doctest.html
  title: doctest module documentation
  checked: '2026-12-13'
  expect:
  - The doctest module searches for pieces of text
  - doctest then examines docstrings in module M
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
Un equipo de soporte técnico cambió una función de Python que clasifica los tickets de servicio entrantes según su prioridad. El código se importa sin problemas, pero una actualización reciente podría tratar un campo de impacto ausente como «bajo» y permitir que un ticket urgente entre en la cola normal. El equipo necesita pruebas repetibles que ejecuten la función con valores controlados y hagan visibles los fallos en el informe de compilación.
:::

## Lo que necesita saber

### Las pruebas dinámicas observan la ejecución

Las pruebas dinámicas ejecutan software con entradas seleccionadas y comparan los resultados observados con el comportamiento esperado. Una prueba puede revelar un fallo en la ruta que ejercita. No puede demostrar que todas las entradas posibles sean correctas, por lo que la calidad del conjunto de pruebas depende de los riesgos y los límites que cubra. Para un clasificador de prioridades, incluya valores habituales, datos ausentes, valores no válidos y combinaciones que afecten la decisión de enrutamiento.

Una prueba útil tiene una organización clara de entradas, una acción y una aserción sobre un resultado observable. Mantenga el entorno controlado. Una prueba unitaria de clasificación no debe conectarse a un sistema de tickets de producción. Si una función depende de la hora, el acceso a la red o una base de datos, aísle esa dependencia o sustitúyala por un doble de prueba cuando el objetivo sea verificar la lógica de decisión de la función.

### Casos `unittest` y aserciones

El framework estándar `unittest` de Python organiza las pruebas en casos, suites, fixtures y ejecutores. Un caso de prueba suele heredar de `unittest.TestCase`; los métodos de prueba empiezan con `test`. El ejecutor detecta y ejecuta esos métodos e informa de sus resultados. Las aserciones como `assertEqual`, `assertTrue` y `assertRaises` generan informes de fallos más claros que depender de una instrucción `assert` sin más dentro de un método de prueba.

Use la aserción más específica que exprese el contrato. `assertEqual(actual, expected)` hace explícita una discrepancia. `assertRaises(ValueError)` comprueba que una entrada no válida produzca la excepción documentada. Una prueba debe fallar cuando el comportamiento es incorrecto y aprobar cuando coincide con el requisito. Evite aserciones que solo confirmen que la prueba se ejecutó, como comprobar que un resultado no sea `None` cuando se conoce el nombre de la cola requerida.

Los fixtures establecen condiciones compartidas por una o más pruebas. `setUp` puede crear un objeto nuevo antes de cada método de prueba, y `tearDown` puede liberar los recursos después. Use la limpieza para los recursos que cree la prueba. Un fixture no debe ocultar detalles importantes de las entradas; quien lea la prueba debe poder identificar las condiciones que esta ejercita.

### Límites de las pruebas y determinismo

Las pruebas de valores límite se centran en los extremos donde el comportamiento suele cambiar. Si una puntuación de 80 o más es urgente, pruebe 79, 80 y 81. Si un campo opcional puede estar ausente, pruebe el caso de ausencia por separado del de una cadena vacía. La partición en clases de equivalencia agrupa las entradas que se espera que se comporten de forma similar y luego selecciona representantes de cada grupo. Estas técnicas ayudan a elegir casos, pero una prueba sigue siendo un ejemplo y no una demostración matemática de todas las entradas.

Mantenga la repetibilidad de las pruebas. Una prueba que depende de la hora actual, un orden aleatorio, una API externa o una base de datos compartida puede fallar por motivos ajenos al código bajo prueba. Cuando corresponda, congele esas dependencias o inyéctelas. No corrija una prueba fallida debilitando el resultado esperado sin comprobar el requisito. Un fallo es evidencia de que el resultado real difiere del especificado; puede indicar un defecto en el programa, la prueba o la interpretación del requisito.

### Ejemplos ejecutables con `doctest`

El módulo `doctest` encuentra ejemplos interactivos de Python en cadenas de documentación o archivos de texto y los ejecuta, comprobando que la salida mostrada coincida. Esto resulta útil cuando un ejemplo breve forma parte de la documentación de cara al usuario de una función. Puede detectar divergencias entre un ejemplo y el comportamiento actual. Es menos adecuado para pruebas cuyo resultado esperado sea inestable, extenso o dependa del entorno.

`doctest` y `unittest` responden a necesidades de mantenimiento distintas. Los doctests mantienen ejecutables los ejemplos concisos. Las pruebas unitarias pueden expresar una configuración más completa, varias aserciones y casos límite detallados. Un proyecto puede usar ambos, pero evite duplicar una suite extensa en la documentación. Compare las salidas con cuidado, porque los espacios en blanco incidentales o los cambios en la representación pueden generar ruido.

| Enfoque | Ideal para | Ejemplo de aserción | Limitación principal |
|---|---|---|---|
| `unittest` | Contratos de comportamiento y casos límite | El resultado coincide con la cola requerida | Solo se cubren las ejecuciones seleccionadas |
| `doctest` | Ejemplos breves que deben seguir siendo precisos | La salida del ejemplo coincide exactamente | El formato de salida puede volver frágiles las pruebas |
| Ejecución exploratoria manual | Comportamiento inesperado y descubrimiento | El operador observa una ruta sorprendente | Es difícil repetirla de forma coherente |

## Cómo funciona en la práctica

La política de tickets establece que una puntuación de prioridad de 80 o más se envía a la cola urgente. Se deben rechazar las puntuaciones ausentes. Escriba la función con un contrato explícito y luego pruebe el umbral y las entradas no válidas con la biblioteca estándar de Python 3:

```python
# routing.py
def queue_for(score):
    if score is None:
        raise ValueError("score is required")
    if not isinstance(score, int):
        raise TypeError("score must be an integer")
    return "urgent" if score >= 80 else "normal"
```

```python
# test_routing.py
import unittest
from routing import queue_for


class QueueTests(unittest.TestCase):
    def test_below_threshold_uses_normal_queue(self):
        self.assertEqual(queue_for(79), "normal")

    def test_threshold_uses_urgent_queue(self):
        self.assertEqual(queue_for(80), "urgent")

    def test_missing_score_is_rejected(self):
        with self.assertRaises(ValueError):
            queue_for(None)


if __name__ == "__main__":
    unittest.main()
```

Ejecute el archivo de prueba desde el directorio que contiene ambos módulos:

```sh
python3 -m unittest -v test_routing.py
```

Los casos límite distinguen los dos resultados esperados, mientras que la aserción de excepción comprueba la validación de entradas. Añada un caso para 81 si el análisis del ticket o del riesgo hace importante el comportamiento por encima del umbral. Añada pruebas para valores booleanos o numéricos que no sean enteros si la interfaz puede recibirlos. Python trata `bool` como una subclase de `int`, por lo que la política de tipos debe ser explícita si no se debe aceptar un valor booleano como puntuación. Una prueba debe seguir el contrato acordado, en lugar de inventarlo después de observar detalles de implementación.

Revise los fallos empezando por la aserción. Confirme primero la entrada de prueba, el resultado esperado y el requisito. Luego inspeccione la ruta de la función y cualquier fixture que pueda modificar la entrada. Si la prueba importa un módulo distinto del esperado, verifique el directorio de trabajo y la estructura del paquete. Conserve un caso mínimo que falle, porque ayuda a otro responsable de mantenimiento a reproducir el problema. Después de una corrección, vuelva a ejecutar la prueba específica y la suite pertinente más amplia.

Un equipo puede incluir un ejemplo conciso en una cadena de documentación y verificarlo con `doctest`, pero use ejemplos que permanezcan estables. Por ejemplo, una función pequeña y pura de formato puede documentar una entrada y su salida. Una suite de pruebas también debe cubrir por separado las entradas ausentes y las de límite. El sistema de informes debe conservar qué comando de prueba se ejecutó, la versión del intérprete y si la suite finalizó, falló o se omitió. «No se informaron fallos» solo tiene sentido si las pruebas previstas se ejecutaron realmente.

:::predict La política del ticket envía puntuaciones de 80 o más a `urgent` y rechaza las puntuaciones ausentes. Las pruebas cubren 79 y 80, pero el defecto reciente hizo que una puntuación ausente entrara en `normal`. ¿Qué resultado de prueba sigue faltando?

**Respuesta:** Añada un caso de puntuación ausente que afirme `ValueError` según el contrato. Las pruebas del umbral cubren el límite numérico, pero no aportan evidencia sobre una entrada ausente.
:::

```oca-lab
{
  "id": "pcet-l-012-ticket-boundary-tests",
  "type": "branch",
  "title": "Seleccione la evidencia que falta para la prioridad del ticket",
  "prompt": "Siga el contrato de enrutamiento escrito y elija una secuencia de prueba reproducible.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La regla del ticket indica que las puntuaciones de 80 o más son urgentes y que una puntuación ausente debe rechazarse. Las pruebas pasan con 79 y 80, pero un ticket reciente sin puntuación entró en `normal`. ¿Qué comprobación cubre directamente el fallo?",
      "choices": [
        {
          "label": "Añada otra puntuación de 79 y afirme `normal`.",
          "verdict": "avoid",
          "outcome": "Esto repite la evidencia del lado inferior del umbral, que ya está cubierto.",
          "explain": "Elija una entrada que alcance la condición del defecto informado."
        },
        {
          "label": "Llame dos veces a `queue_for(80)` y compare los resultados.",
          "verdict": "avoid",
          "outcome": "La repetibilidad es útil, pero las llamadas duplicadas al umbral no prueban datos ausentes.",
          "explain": "El informe de fallo señala la ruta de puntuación ausente."
        },
        {
          "label": "Llame a `queue_for(None)` y afirme que genera `ValueError`.",
          "verdict": "best",
          "outcome": "El contrato para valores ausentes se ejercita directamente y queda visible la derivación incorrecta a la cola normal.",
          "explain": "Pruebe la entrada ausente por separado del umbral numérico.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "La prueba del valor ausente falla porque la función devuelve `normal`. Después de corregir el código, ¿qué debe hacer el equipo antes de cerrar el ticket?",
      "choices": [
        {
          "label": "Vuelva a ejecutar la prueba de puntuación ausente y los casos límite pertinentes de 79 y 80; después conserve la revisión y el resultado.",
          "verdict": "best",
          "outcome": "El defecto corregido y el límite de enrutamiento adyacente se comprueban en la compilación candidata.",
          "explain": "Vuelva a probar el fallo concreto y compruebe como regresión el comportamiento contractual adyacente."
        },
        {
          "label": "Cambie la prueba para aceptar `normal` porque esa es la implementación actual.",
          "verdict": "avoid",
          "outcome": "Esto oculta la discrepancia sin resolver la regla aprobada.",
          "explain": "Cambie el comportamiento esperado solo después de que la persona responsable del requisito apruebe una modificación de la política."
        },
        {
          "label": "Registre solo que la suite completa está en verde, sin el identificador de compilación.",
          "verdict": "avoid",
          "outcome": "El resultado no puede vincularse de manera fiable a la candidata ni reproducirse más adelante.",
          "explain": "Un registro útil de ejecución incluye la revisión, el alcance, el comando y el resultado."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Probar solo la entrada habitual.** Incluya clases límite y no válidas que correspondan a los riesgos del requisito.
- **Usar aserciones débiles.** Afirme el resultado exacto o la excepción esperada cuando el contrato sea preciso.
- **Permitir que las pruebas llamen a servicios reales por accidente.** Aísle las dependencias externas en las comprobaciones unitarias.
- **Compartir el estado mutable de los fixtures.** Proporcione a cada prueba una configuración limpia o una limpieza explícita.
- **Cambiar el resultado esperado para silenciar un fallo.** Vuelva a comprobar el requisito antes de modificar la prueba.
- **Tratar una ejecución correcta como prueba de todo el comportamiento.** Solo establece resultados para los casos ejecutados.
:::

:::exam-lens Enfoque del examen
- Explique cómo las pruebas dinámicas comparan el comportamiento real con el esperado.
- Elija entradas límite y no válidas a partir de un contrato establecido.
- Reconozca `unittest` casos de prueba, aserciones, fixtures e informes del ejecutor.
- Elija doctests para ejemplos interactivos estables y comprenda la comparación de salidas.
:::

## Resumen

- Las pruebas dinámicas ejecutan código y observan comportamientos seleccionados.
- Las aserciones deben expresar el contrato con suficiente precisión para revelar discrepancias.
- Los fixtures y las dependencias aisladas mejoran la repetibilidad.
- Los casos límite examinan los extremos de decisión, mientras que los casos no válidos prueban el comportamiento de rechazo.
- Una suite aprobada aporta evidencia sobre los casos ejecutados, no sobre todas las entradas posibles.
