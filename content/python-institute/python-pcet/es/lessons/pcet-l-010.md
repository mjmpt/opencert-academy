---
id: pcet-l-010
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.6
lang: es
title: Aísle el código con dobles de prueba deliberados
summary: Elija stubs, mocks y fakes para controlar las dependencias y conservar un comportamiento significativo.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.mock.html
  title: unittest.mock, mock object library (Python)
  checked: '2026-12-13'
  expect:
  - replace parts of your system under test with mock objects
  - make assertions about how they have been used
  - The patch() decorator / context manager makes it easy to mock classes
- url: https://docs.python.org/3/library/unittest.mock-examples.html
  title: unittest.mock, getting started (Python)
  checked: '2026-12-13'
  expect:
  - assert_called_once_with()
  - side_effect can also be set to a function or an iterable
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
Una pequeña clínica tiene un servicio de recordatorios que da formato a un mensaje de cita y lo envía a través de una pasarela externa de mensajería. La pasarela tiene límites de frecuencia y envía mensajes reales, por lo que los desarrolladores no pueden llamarla de forma segura durante cada prueba unitaria. El equipo necesita comprobaciones deterministas del formato, la selección de destinatarios y el comportamiento de reintento sin ocultar errores en el código de recordatorios.
:::

## Lo que necesita saber

### Un doble de prueba reemplaza una dependencia con un propósito

Un doble de prueba sustituye a un colaborador que usa el código bajo prueba. El término abarca varios patrones. Un stub proporciona respuestas predeterminadas. Un mock registra interacciones para que una prueba pueda verificar que se produjo una llamada prevista. Un fake tiene una implementación funcional pero simplificada, como un repositorio en memoria. Un spy envuelve u observa un colaborador real mientras registra llamadas seleccionadas. A veces los equipos usan estas etiquetas de forma imprecisa, así que céntrese en lo que hace el reemplazo y en lo que afirma la prueba.

Use un doble cuando una dependencia sea lenta, costosa, no determinista, no esté disponible o pueda provocar un efecto secundario no deseado. Un doble de la pasarela puede devolver una respuesta de aceptación conocida. Un almacén falso de citas puede contener unos pocos registros sintéticos. Los dobles deben hacer explícito el límite. No deben reproducir todo el servicio externo y no pueden demostrar que la pasarela o la base de datos reales se comporten exactamente como se espera. Cuando sea práctico, mantenga comprobaciones de integración independientes para esos contratos.

### Los stubs y los mocks responden a preguntas distintas

Un stub responde a «¿qué hace el código cuando su dependencia devuelve este valor?». Para un formateador de recordatorios, un reloj stub puede proporcionar una hora fija para que el texto de la fecha sea estable. Un mock responde a «¿interactuó el código con esta dependencia de la manera requerida?». Para la entrega, un mock puede mostrar que se llamó al servicio una vez con el destinatario y el mensaje aprobados. El uso excesivo de aserciones sobre interacciones acopla las pruebas a los detalles de implementación. Prefiera afirmar efectos con significado externo, como una notificación al contacto elegido, en lugar de cada llamada a un auxiliar interno.

Un fake puede ser más legible que un mock complejo cuando se necesitan varias operaciones. Un repositorio en memoria podría implementar `get` y `save` usando un diccionario. Debe conservar el comportamiento relevante para la unidad bajo prueba, como no devolver ningún registro para un identificador desconocido. Un fake simplista que siempre devuelve un registro puede generar una confianza falsa. El equipo debe indicar qué aspectos no modela el fake, especialmente las transacciones, la concurrencia y la persistencia.

### Herramientas de mock de Python y ubicación del parche

La biblioteca estándar `unittest.mock` proporciona `Mock`, `MagicMock` y `patch`. Un mock registra llamadas y permite que una prueba configure valores de retorno o efectos secundarios. `assert_called_once_with` comprueba tanto que se produjo una llamada como que sus argumentos coincidieron. `side_effect` puede generar una excepción, calcular un valor o proporcionar una secuencia de valores. Esto resulta útil para rutas de error controladas, como un primer error transitorio de la pasarela seguido de un éxito.

`patch` reemplaza temporalmente un atributo durante una prueba y lo restaura al finalizar el ámbito. Aplique el parche al nombre donde lo busca el módulo de producción. Si `reminders.py` importó `send_message` directamente, aplicar un parche a la función de la biblioteca original podría no reemplazar el nombre ya importado. Aplicar el parche al espacio de nombres equivocado deja activa la operación real. Prefiera la inyección de dependencias cuando el diseño ya acepta un objeto emisor, porque hace visible el límite y evita el reemplazo global.

Los mocks pueden ser permisivos. Acceder a un atributo desconocido puede crear otro mock y permitir que un método mal escrito pase inadvertido. Use `spec` o `autospec` cuando sea apropiado para limitar el reemplazo a la interfaz y la firma de llamada de un objeto real. Esto detecta algunos usos incorrectos en las pruebas, pero no demuestra que se hayan modelado correctamente las semánticas del servicio externo.

### Tabla comparativa

| Doble | Comportamiento | Adecuado para | Riesgo principal |
|---|---|---|---|
| Stub | Devuelve una respuesta configurada | Controlar la hora o el resultado de una búsqueda | No verifica por sí solo el uso |
| Mock | Registra llamadas y admite aserciones | Comprobar una interacción requerida en el límite | Las pruebas pueden quedar acopladas a la implementación |
| Fake | Implementa un modelo funcional simplificado | Probar varias operaciones del repositorio | Las reglas simplificadas pueden diferir de las de producción |
| Dependencia real | Usa el servicio o adaptador real | Obtener evidencia de contrato e integración | Puede ser lenta, costosa, insegura o no determinista |

## Cómo funciona en la práctica

Un servicio de recordatorios puede recibir su emisor como dependencia. La prueba lo sustituye por un mock con la misma interfaz invocable y comprueba el comportamiento público:

```python
import unittest
from unittest.mock import Mock


def send_reminder(sender, address, appointment):
    message = f"Your visit is at {appointment}."
    return sender(address, message)


class TestReminder(unittest.TestCase):
    def test_sends_formatted_message_to_selected_contact(self):
        sender = Mock(return_value="queued")

        result = send_reminder(sender, "patient@example.test", "10:30")

        self.assertEqual(result, "queued")
        sender.assert_called_once_with(
            "patient@example.test", "Your visit is at 10:30."
        )
```

Esta prueba verifica el resultado del recordatorio y la interacción en el límite. No afirma que la pasarela haya aceptado un mensaje, porque se ha reemplazado la pasarela. Una prueba de integración independiente puede usar un punto de conexión de prueba controlado y un destinatario sintético. Mantenga esa prueba aislada de las comprobaciones unitarias habituales para que una notificación real no pueda llegar accidentalmente a un paciente.

Para la lógica de reintento, use `side_effect` para describir una secuencia limitada de resultados. Una llamada puede generar una excepción temporal y la siguiente devolver un resultado en cola. Después, compruebe el límite de reintentos y el comportamiento final. Pruebe también un error permanente por separado para que un error no provoque un bucle de reintentos sin fin. La secuencia del mock es una preparación de la prueba, no una demostración de que la pasarela use esos tipos exactos de excepción; confirme esos tipos en el contrato oficial de la pasarela antes de basarse en ellos.

Al aplicar un parche a una función importada, un administrador de contexto limita el reemplazo a un ámbito:

```python
# reminders.py imports: from gateway import send_message
from unittest.mock import patch
import reminders

with patch("reminders.send_message", autospec=True) as send:
    send.return_value = "queued"
    result = reminders.deliver("patient@example.test", "10:30")
    send.assert_called_once()
```

La cadena de destino nombra el símbolo que se usa dentro de `reminders`. El administrador de contexto lo restaura incluso si falla una aserción. En conjuntos de pruebas mantenibles, incluya esta preparación en un método de prueba y compruebe el valor resultante y los argumentos pertinentes. No aplique un parche a un módulo o una clase amplios cuando baste con un límite específico.

Elija el doble más sencillo que proporcione control y evidencia a la prueba. Si solo importa un valor de hora, puede ser más claro inyectar un valor fijo que usar un mock. Si importan varias llamadas al repositorio, un fake puede expresar mejor el flujo de trabajo. Si el comportamiento bajo prueba es el número de llamadas y sus argumentos, un mock es adecuado. Mantenga al menos una prueba en el límite de integración para detectar suposiciones que los dobles de pruebas unitarias no pueden revelar.

:::predict La prueba unitaria de la clínica registra una llamada a `sender`, pero se aplicó el parche a `gateway.send_message` mientras `reminders.py` importó la función directamente. El registro de la pasarela real muestra un envío. ¿Qué evidencia indica que falló el límite de prueba?

**Respuesta:** No se sustituyó el nombre que consulta el módulo de producción. Aplique el parche a `reminders.send_message` o inyecte el emisor; después confirme que el doble recibe la llamada y que la prueba controlada no genera un envío real.
:::

```oca-lab
{
  "id": "pcet-l-010-clinic-double-boundary",
  "type": "branch",
  "title": "Elija un límite de prueba seguro para los recordatorios de la clínica",
  "prompt": "Use la evidencia del caso para elegir una comprobación que demuestre el comportamiento requerido sin contactar a un paciente.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una prueba unitaria del recordatorio comprueba el texto formateado. Un mock de la pasarela registra una llamada, pero la prueba aplicó el parche al módulo original de la pasarela y el registro de la clínica muestra un envío real. ¿Qué debe hacer primero el equipo?",
      "choices": [
        {
          "label": "Ejecute la misma prueba unitaria con la dirección de un paciente real para confirmar el registro.",
          "verdict": "avoid",
          "outcome": "La prueba crea otro efecto externo y puede exponer información del paciente.",
          "explain": "Use un destinatario sintético y mantenga las pruebas unitarias alejadas de la pasarela real."
        },
        {
          "label": "Aplique el parche a `reminders.send_message`, el nombre que consulta el módulo, y afirme el destinatario y el texto sintéticos.",
          "verdict": "best",
          "outcome": "La prueba unitaria ahora observa el límite previsto sin enviar un mensaje real.",
          "explain": "El nombre importado se resuelve en `reminders`; sustituya ese nombre o inyecte el emisor.",
          "next": "second"
        },
        {
          "label": "Elimine la aserción de llamada y conserve solo el resultado del formateador.",
          "verdict": "avoid",
          "outcome": "La comprobación del formato sigue siendo útil, pero ya no comprueba la selección de destinatario.",
          "explain": "Conserve una aserción para la interacción significativa en el límite externo."
        }
      ]
    },
    "second": {
      "prompt": "La prueba con el parche ahora registra una llamada a la dirección sintética. ¿Qué evidencia adicional debe solicitar el registro del lanzamiento?",
      "choices": [
        {
          "label": "Una aserción de mock más amplia para cada llamada interna a funciones auxiliares.",
          "verdict": "avoid",
          "outcome": "Más detalles de llamadas internas acoplan la prueba a la implementación y no aportan información sobre el contrato de la pasarela.",
          "explain": "Afiance efectos significativos y reserve el comportamiento real del límite para la evidencia de integración."
        },
        {
          "label": "Una captura del registro de envíos real de la clínica.",
          "verdict": "avoid",
          "outcome": "La evidencia incluye un efecto real dirigido a un paciente y no hace que la prueba sea segura ni repetible.",
          "explain": "Use el endpoint controlado aprobado y un destinatario sintético."
        },
        {
          "label": "Una comprobación de integración controlada con el endpoint de prueba de la pasarela, datos sintéticos y el contrato de respuesta documentado.",
          "verdict": "best",
          "outcome": "El contrato del adaptador se comprueba por separado y las pruebas unitarias habituales permanecen aisladas.",
          "explain": "Un mock no puede demostrar cómo gestiona el adaptador real la respuesta del endpoint controlado."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Simular cada colaborador.** Mantenga real la lógica local útil y reemplace solo los límites costosos o arriesgados.
- **Aplicar el parche a la definición en lugar del punto de búsqueda.** Aplique el parche al nombre al que hace referencia el módulo bajo prueba.
- **Afirmar la secuencia de implementación.** Compruebe efectos significativos en los límites en lugar de cada llamada interna.
- **Usar mocks permisivos para interfaces complejas.** Añada una especificación o autospec para detectar miembros mal escritos y firmas no válidas.
- **Tratar un fake como evidencia de producción.** Pruebe los contratos de integración importantes contra un límite real controlado.
:::

:::exam-lens Enfoque del examen
- Distinga stubs, mocks, fakes y dependencias reales según su propósito.
- Elija un doble para controlar el no determinismo, el costo o los efectos secundarios.
- Explique los valores de retorno, las aserciones de llamadas, los efectos secundarios y la aplicación de parches con ámbito en `unittest.mock`.
- Reconozca que las pruebas unitarias aisladas no reemplazan la evidencia de integración.
:::

## Resumen

- Un doble de prueba reemplaza a un colaborador para controlar un límite de prueba.
- Los stubs proporcionan respuestas, los mocks registran interacciones y los fakes implementan un comportamiento simplificado.
- Python `Mock` y `patch` permiten controlar llamadas y realizar reemplazos con ámbito.
- Aplique el parche al símbolo donde lo busca el código bajo prueba.
- Mantenga las comprobaciones de integración porque los dobles no pueden validar la dependencia real.
