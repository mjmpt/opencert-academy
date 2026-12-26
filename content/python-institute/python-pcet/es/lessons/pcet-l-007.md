---
id: pcet-l-007
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-2.3
lang: es
title: Diseñe un conjunto de pruebas de Python con la pirámide de pruebas
summary: Equilibre las pruebas unitarias específicas, las pruebas de integración y las pruebas orientadas al usuario para encontrar defectos rápidamente
  sin que la retroalimentación sea lenta ni frágil.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test case is the individual unit of testing
  - A test suite is a collection of test cases
- url: https://docs.python.org/3/library/unittest.mock.html
  title: unittest.mock, mock object library
  checked: '2026-12-13'
  expect:
  - replace parts of your system under test with mock objects
  - assert_called_once_with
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
Un pequeño proveedor de nóminas tiene un servicio de Python que calcula las horas extra semanales y exporta las horas aprobadas a una API de contabilidad. Tras un cambio, la canalización de compilación tarda 24 minutos y un defecto en el total exportado llegó a un cliente piloto. El responsable de ingeniería solicita un plan de pruebas que detecte rápidamente los errores de cálculo y que también compruebe que la transferencia a contabilidad funciona.
:::

## Lo que necesita saber

### La pirámide es un modelo de planificación

La pirámide de pruebas es una forma de razonar sobre la combinación de pruebas, no una función integrada en Python. Su base contiene muchas comprobaciones acotadas de unidades pequeñas. La parte intermedia contiene menos comprobaciones entre componentes que colaboran. La parte superior contiene una pequeña cantidad de pruebas que recorren una ruta completa del usuario o del sistema externo. La forma exacta varía según el producto. El principio útil consiste en disponer de abundantes comentarios rápidos y precisos, y reservar las comprobaciones más lentas y propensas a fallos para las preguntas que requieren una integración más amplia.

Una prueba unitaria proporciona entradas controladas a una función o clase y comprueba un resultado observable. Una prueba de `weekly_pay` puede verificar el cálculo de las horas extra sin una base de datos ni una red. Una prueba de componente o de integración comprueba que dos o más componentes reales colaboren, como un repositorio que lee una base de datos temporal y devuelve un registro de nómina. Una prueba de extremo a extremo ejercita una ruta desplegada o casi de producción a través de la interfaz que usa un usuario o un sistema externo. Estas etiquetas describen el alcance. Una prueba no es unitaria solo porque use `unittest`, y no es de extremo a extremo solo porque su nombre contenga «integración».

### Por qué ayuda una combinación equilibrada

Las pruebas acotadas suelen facilitar la localización de los fallos. Si falla una regla de entrada y salida, la función modificada es un lugar probable donde investigar. También se ejecutan sin aprovisionar servicios externos, por lo que pueden ejecutarse después de cada pequeño cambio. Su limitación es el aislamiento: que una prueba de cálculo pase no dice nada sobre si la serialización JSON o la autenticación en el límite de la API son correctas.

Las pruebas de integración cubren los contratos entre componentes reales. Pueden revelar nombres de campos incompatibles, el comportamiento de las transacciones, restricciones de la base de datos y problemas de codificación. Requieren más preparación y pueden fallar porque una dependencia no está disponible. Mantenga sus elementos de prueba controlados y su alcance explícito. Una base de datos temporal o un servidor de pruebas local pueden ser adecuados si la prueba controla su ciclo de vida y limpia los recursos de forma fiable.

Las pruebas de extremo a extremo validan una ruta de alto valor desde la perspectiva de un usuario o sistema dependiente. Pueden detectar problemas de conexión entre componentes, configuración de despliegue y navegación que las pruebas aisladas no pueden ver. Por lo general, son más lentas y sus fallos pueden tener varias causas posibles. Una pequeña cantidad de rutas representativas es más fácil de mantener que una gran colección de flujos de navegador casi idénticos.

### Elección de límites y dobles

Un doble de prueba sustituye una dependencia para que una prueba pueda centrarse en el comportamiento que se examina. `unittest.mock` de Python proporciona `Mock` y `patch`. Use un doble cuando una dependencia real resulte costosa, impredecible o insegura en una prueba acotada. Para la nómina, la prueba unitaria puede sustituir al cliente de contabilidad y comprobar que el exportador lo llamó con la factura aprobada. Una prueba de integración aparte debe usar un servidor HTTP real controlado o un recurso de contrato para verificar la codificación de la solicitud y el tratamiento de la respuesta.

No simule la función que la prueba debe verificar. Si la prueba sustituye el cálculo de la nómina por un objeto simulado, solo comprueba la configuración de ese objeto. El uso excesivo de simulaciones puede reproducir las suposiciones de la implementación en lugar de probar el comportamiento del sistema. Un límite de prueba útil mantiene real el código central y sustituye únicamente la dependencia cuyo comportamiento queda fuera de la pregunta que se responde.

La pirámide también orienta dónde ubicar las pruebas para los defectos. Si una regla de negocio puede comprobarse de forma económica en el límite de la función, añada allí una prueba específica. Si un defecto aparece solo porque dos componentes no coinciden en un campo, cubra ese contrato en el límite de integración entre ambos. Si el fallo depende de toda la ruta de inicio de sesión y exportación, añada un caso de extremo a extremo cuidadosamente elegido. Corregir cada fallo únicamente con una prueba de nivel superior hace que la retroalimentación sea lenta y el diagnóstico, amplio.

## Cómo funciona en la práctica

Empiece por anotar los riesgos de la nómina y asignar cada uno a la capa significativa más acotada. La regla de horas extra corresponde a una prueba unitaria. La correspondencia entre la base de datos y la exportación corresponde a una prueba de integración. La ruta completa desde la aprobación hasta la exportación corresponde a una comprobación de extremo a extremo. Así, la cobertura es intencional en lugar de medir el éxito por la cantidad total de pruebas.

```python
from unittest import TestCase
from unittest.mock import Mock


def weekly_pay(hours: float, rate: float) -> float:
    regular = min(hours, 40)
    overtime = max(hours - 40, 0)
    return regular * rate + overtime * rate * 1.5


def export_invoice(client, invoice: dict) -> None:
    client.post_invoice(invoice)


class TestPayrollUnit(TestCase):
    def test_overtime_uses_one_and_a_half_rate(self):
        self.assertEqual(weekly_pay(44, 20), 920)

    def test_export_passes_approved_invoice_to_client(self):
        client = Mock()
        invoice = {"employee": "E-17", "total": 920}
        export_invoice(client, invoice)
        client.post_invoice.assert_called_once_with(invoice)
```

La primera prueba ejercita directamente el cálculo. No incluye almacenamiento de nóminas, aprobaciones ni un proveedor externo. La segunda mantiene real el exportador, pero sustituye a su cliente, lo que permite comprobar la interacción sin enviar una solicitud de red. En un módulo real, importe las funciones de producción y use `patch` en la ubicación donde el código busca el cliente. Evite una prueba que simplemente afirme que un objeto simulado devolvió un valor que la propia prueba configuró.

A continuación, añada una comprobación de integración que use el serializador de producción y un receptor controlado. La prueba debe enviar una factura representativa e inspeccionar el cuerpo recibido, el tratamiento del estado y la asignación de errores. No incluya credenciales ni puntos de conexión de producción en esta prueba. Luego, conserve un escenario de extremo a extremo que cree una ejecución de nómina aprobada y confirme el resultado de la exportación que ve un operador. Use datos sintéticos de empleados. La prueba de extremo a extremo no debe duplicar todos los límites aritméticos que ya se cubren en las capas inferiores.

Un ciclo práctico de retroalimentación ejecuta las pruebas acotadas localmente y con cada cambio, y luego ejecuta el grupo de integración del servicio en el entorno de integración continua. El flujo de trabajo completo puede añadir un pequeño grupo de pruebas de extremo a extremo cuando los componentes estén disponibles. Si todo el conjunto tarda 24 minutos, mida cada capa por separado. Una prueba lenta en la base puede estar realizando trabajo externo que corresponde a una capa superior. Traslade ese trabajo solo después de conservar una comprobación contractual adecuada.

### Comparación de las capas de prueba

| Capa | Alcance habitual | Principal ventaja | Principal costo o limitación |
|---|---|---|---|
| Unitaria | Una función o clase | Retroalimentación rápida y específica | No demuestra que los componentes estén conectados |
| Integración | Varios componentes reales | Detecta defectos en los límites y los contratos | Requiere dependencias controladas |
| Extremo a extremo | Una ruta completa del usuario o del sistema | Comprueba el comportamiento entregado | Preparación lenta y diagnóstico más amplio |

### Revise los resultados según la pregunta

Cuando falle una prueba, pregunte qué contrato debía comprobar. Un fallo en la prueba unitaria de la regla de horas extra apunta al cálculo o a la regla esperada. Un fallo de integración podría indicar un cambio de esquema entre la base de datos y el exportador. Un fallo de extremo a extremo podría deberse a la autenticación, el estado de aprobación, la configuración de despliegue o la transferencia externa. Los nombres de las pruebas deben indicar el comportamiento, y los elementos de prueba deben mostrar las entradas pertinentes. Esta evidencia ayuda al siguiente ingeniero de guardia a actuar sin tener que leer primero todos los auxiliares de prueba.

### Diagnóstico resuelto: una exportación simulada deja sin probar el contrato real

La suite unitaria de nómina verifica que `weekly_pay(44, 20) == 920` y confirma que `export_invoice` llama una vez a un cliente simulado con la factura aprobada. Estas comprobaciones aportan evidencia rápida sobre la aritmética y la interacción de quien llama con su sustituto. No demuestran que el serializador de producción emita los nombres de campo o el cuerpo que espera la API de contabilidad. Añada una prueba de integración controlada con un receptor local que inspeccione el cuerpo de la solicitud y devuelva una respuesta documentada. Mantenga una ruta representativa de extremo a extremo desde la aprobación hasta la exportación, porque también ejercita la configuración y el cableado del flujo. La pirámide es un modelo de planificación: coloque cada riesgo en el límite más estrecho que pueda observarlo y mantenga pocas comprobaciones amplias y representativas.

:::predict La prueba unitaria confirma un pago de 920 por 44 horas a tarifa 20, y un mock confirma una llamada del exportador con una factura. ¿Qué afirmación importante sigue sin probarse antes de confiar en el envío a contabilidad?
Aún no se verificó la serialización real ni el contrato de la API. Use un receptor de integración controlado para inspeccionar los campos codificados y el manejo de respuesta; después conserve una comprobación representativa de extremo a extremo desde la aprobación hasta la exportación. Las comprobaciones unitarias y con mock no demuestran ninguno de esos límites reales.
:::

```oca-lab
{
  "id": "pcet-l-007-select-test-pyramid-boundary",
  "type": "branch",
  "title": "Elegir la siguiente prueba en el límite adecuado",
  "prompt": "Use la evidencia reunida y diríjase al contrato que aún falta comprobar.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una prueba unitaria confirma `weekly_pay(44, 20) == 920`. Otra prueba usa un mock y confirma que `export_invoice` llama una vez a `post_invoice`. A la versión aún le falta evidencia de que el cuerpo serializado coincida con la API de contabilidad. ¿Cuál es la siguiente comprobación útil?",
      "choices": [
        {
          "label": "Añadir una comprobación de integración controlada con un receptor local que inspeccione el cuerpo de solicitud y el manejo de respuesta.",
          "verdict": "best",
          "outcome": "Se ejercitan el serializador real y el comportamiento del cliente sin llamar al servicio de producción.",
          "explain": "Un mock verifica una interacción con el sustituto, no el contrato de la API.",
          "next": "second"
        },
        {
          "label": "Repetir la misma prueba unitaria de aritmética con otra entrada idéntica.",
          "verdict": "avoid",
          "outcome": "Esto aporta poca evidencia sobre la serialización y el contrato externo que siguen sin probarse.",
          "explain": "Seleccione el límite que contiene la incertidumbre restante."
        },
        {
          "label": "Sustituir el cálculo de nómina por un mock y llamarlo prueba de extremo a extremo.",
          "verdict": "avoid",
          "outcome": "Se elimina el comportamiento central y la prueba no atraviesa el flujo de usuario.",
          "explain": "Clasifique una prueba según los componentes y límites reales que ejercita."
        }
      ]
    },
    "second": {
      "prompt": "El receptor local confirma los campos JSON esperados y la asignación de respuesta. El negocio necesita confianza en el flujo desde la aprobación hasta la exportación. ¿Qué comprobación complementa las pruebas específicas?",
      "choices": [
        {
          "label": "Añadir un escenario representativo de extremo a extremo con datos sintéticos de empleados y criterios de flujo aprobados.",
          "verdict": "best",
          "outcome": "La ruta completa comprueba el flujo y la configuración que no cubren los límites unitarios y de integración.",
          "explain": "Mantenga representativa la comprobación amplia porque es más lenta y difícil de diagnosticar."
        },
        {
          "label": "Trasladar todos los casos límite de aritmética a pruebas de navegador de extremo a extremo.",
          "verdict": "avoid",
          "outcome": "Las pruebas amplias duplicadas ralentizan los comentarios y dificultan aislar defectos de cálculo local.",
          "explain": "Mantenga la aritmética detallada en el límite unitario."
        },
        {
          "label": "Usar registros de empleados de producción para que la ruta parezca realista.",
          "verdict": "avoid",
          "outcome": "Los datos personales reales no son necesarios para aceptar el comportamiento de prueba y aumentan la exposición.",
          "explain": "Use registros sintéticos que cubran el flujo requerido."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Colocar todas las comprobaciones en la parte superior.** Un conjunto amplio de pruebas de extremo a extremo es lento y los fallos pueden tener muchas causas. Cubra las reglas sencillas en el límite unitario.
- **Tomar una afirmación sobre un objeto simulado como prueba de integración.** Un objeto simulado confirma cómo se usó ese objeto. Mantenga una comprobación aparte del límite del contrato real.
- **Clasificar el alcance por el nombre del marco de trabajo.** `unittest` puede ejecutar pruebas unitarias o de integración. Describa los componentes que se ejercitan realmente.
- **Probar detalles de implementación sin una razón relacionada con el comportamiento.** Las afirmaciones sobre el orden de llamadas privadas fallan durante refactorizaciones inocuas. Compruebe resultados estables o contratos externos.
- **Duplicar los mismos casos en todas las capas.** Pruebe cada riesgo a fondo en su capa más acotada y mantenga representativas las comprobaciones más amplias.
- **Hacer que los elementos de prueba compartan un estado mutable.** El estado compartido puede hacer que el orden afecte los resultados. Aísle la preparación y la limpieza de cada prueba.
:::

:::exam-lens Enfoque del examen
- Seleccione una prueba unitaria acotada para una regla determinista de una función.
- Elija una prueba de integración cuando la corrección dependa del límite entre componentes reales.
- Reserve las pruebas de extremo a extremo para rutas representativas del usuario o del sistema externo.
- Explique qué aísla un doble de prueba y qué no puede demostrar su resultado.
- Relacione el alcance de las pruebas con la velocidad de retroalimentación, la localización de fallos y el costo de mantenimiento.
:::

## Resumen

- La pirámide de pruebas orienta la estrategia de pruebas; no es un comando de Python ni una opción de configuración de un marco de trabajo.
- Las pruebas unitarias son acotadas y rápidas, las de integración ejercitan límites reales y las de extremo a extremo comprueban rutas completas.
- `unittest.mock` puede aislar una dependencia y mantener real el comportamiento que se prueba.
- Que pase una prueba basada en objetos simulados no demuestra que funcione el contrato de integración real.
- Ubique cada riesgo en la capa más acotada que pueda observarlo de forma significativa.
