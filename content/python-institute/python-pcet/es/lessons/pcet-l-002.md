---
id: pcet-l-002
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-1.2
lang: es
title: Rastree un error humano hasta un defecto y un fallo observado
summary: Distinga el error de la persona, el defecto resultante en el código y el comportamiento que observa un usuario.
origin: ai-draft
sources:
- url: https://pythoninstitute.org/pcet-exam-syllabus
  title: PCET-30-01 Exam Syllabus
  checked: '2026-12-13'
  expect:
  - 'chain of issues: errors (human mistakes), defects (bugs), and failures (incorrect software behavior)'
  - defects can cause failures in software systems
- url: https://docs.python.org/3/tutorial/errors.html
  title: Errors and Exceptions
  checked: '2026-12-13'
  expect:
  - 'There are (at least) two distinguishable kinds of errors: syntax errors and exceptions'
- url: https://docs.python.org/3/reference/executionmodel.html
  title: Execution model
  checked: '2026-12-13'
  expect:
  - When a name is not found at all, a NameError exception is raised
  - an UnboundLocalError exception is raised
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
El proceso de recordatorios de citas de una clínica envía un mensaje con la fecha incorrecta para algunas reservas. Durante la revisión, un analista descubre que un desarrollador usó la fecha de creación de la reserva cuando se requería la fecha de la cita. La persona responsable de operaciones necesita una explicación clara del incidente que distinga la acción de la persona, el defecto del código y el resultado visible externamente.
:::

## Lo que necesita saber

### Tres términos describen distintos puntos de una cadena

Un error humano es un error cometido por una persona. Puede ocurrir al interpretar un requisito, diseñar una solución, escribir código, revisar un cambio o configurar un sistema. En el ejemplo de la clínica, es posible que el desarrollador haya entendido mal qué campo de fecha necesitaba el recordatorio. El error está asociado con una acción o decisión humana. Por sí solo, no describe qué se almacena en el software ni qué ve un paciente.

Un defecto, también llamado bug o fallo, es una imperfección en un producto de trabajo. Puede ser una condición incorrecta, una variable equivocada, una validación ausente, un valor de configuración erróneo o un requisito ambiguo. Si el código lee `created_at` en lugar de `appointment_at`, ese código fuente contiene un defecto con respecto al requisito. Los defectos pueden permanecer latentes. Es posible que el código afectado no se ejecute o que los datos pertinentes no lleguen a él, por lo que quizá los usuarios no observen un problema cada vez.

Un fallo es un evento en el que el comportamiento de un sistema difiere de lo esperado. Cuando un recordatorio muestra la fecha de creación de la reserva en lugar de la fecha programada de la cita, se trata de un fallo visible para el paciente o el personal de la clínica. Un defecto puede causar un fallo cuando la ejecución llega a él en condiciones que hacen visible su efecto. La relación es causal, pero los términos no son intercambiables.

La cadena suele representarse así: error humano → defecto → fallo. No se garantiza que todo error humano cree un defecto, que todo defecto cause un fallo ni que todo fallo se deba a un error humano reciente. Puede que un requisito esté incompleto, que falle una dependencia, que el entorno sea diferente o que se combinen varias condiciones contribuyentes. El análisis del incidente debe recopilar pruebas antes de atribuir una causa.

### Por qué las distinciones mejoran la investigación

Los equipos investigan los fallos para restablecer el servicio, comprender el impacto, corregir defectos y reducir su recurrencia. Si un informe solo dice «el desarrollador causó la interrupción», pasa de un evento visible a una atribución de culpa sin describir el mecanismo técnico. Un informe útil registra lo observado, los pasos para reproducirlo, los datos pertinentes, la versión del software, las marcas de tiempo, los registros y el comportamiento esperado. Luego, los investigadores rastrean la ruta de ejecución y la comparan con los requisitos y las decisiones de diseño.

La persona que cometió un error no es automáticamente la única causa ni el mejor punto para prevenirlo. Es posible que quien revisó el cambio no conociera el requisito. La interfaz puede usar nombres confusos. Las pruebas pueden haber usado fechas en las que las fechas de creación y de cita coincidían. Es posible que el proceso de lanzamiento haya omitido la suite pertinente. Por tanto, según las pruebas, una acción correctiva puede mejorar los requisitos, el código, las pruebas, la revisión o los controles de implementación.

Separar los términos también mejora el diseño de las pruebas. Por lo general, una prueba no comprueba directamente un error pasado de una persona. Comprueba un producto de trabajo o un comportamiento que podría contener un defecto. Una prueba de regresión reproduce las condiciones de un fallo anterior y verifica el comportamiento corregido. Una revisión puede detectar un defecto antes de la ejecución y evitar que el fallo llegue a los usuarios. A veces, esto se describe como romper o interrumpir la cadena en una etapa temprana.

### Errores de Python y comportamiento durante la ejecución

Python informa errores de sintaxis cuando no puede analizar el código fuente conforme a la gramática del lenguaje. La falta de dos puntos puede detener un módulo antes de que se ejecute el comportamiento previsto. En cambio, un programa sintácticamente válido puede generar una excepción durante la ejecución. Algunos ejemplos son `NameError` para un nombre que no se encuentra y `TypeError` para una operación usada con un tipo no compatible. El informe de excepción y el rastreo de pila ofrecen pistas sobre dónde falló la ejecución y qué operación se intentó.

Una excepción no es automáticamente un defecto de software. Es posible que una función genere intencionalmente `ValueError` para una entrada no válida y que quien la llama gestione correctamente ese resultado. Por el contrario, una aplicación que captura todas las excepciones y continúa puede ocultar un defecto grave o producir resultados dañados. Determine el contrato esperado: ¿debe rechazarse esta entrada, transformarse, reintentarse o procesarse correctamente? Luego, compare el comportamiento real con ese contrato.

El modelo de ejecución de Python también explica un caso menos evidente. Si se asigna un nombre en cualquier lugar dentro de una función, Python lo trata como local en toda la función, salvo que se declare de otro modo. Leer ese nombre antes de su asignación local puede generar `UnboundLocalError`, incluso cuando una variable global tiene el mismo nombre. La excepción en tiempo de ejecución es el mecanismo del fallo observado; la asignación en el lugar equivocado o una suposición incorrecta sobre el ámbito es el defecto del código; la falta de comprensión del programador puede ser el error humano.

| Término | Dónde existe | Ejemplo de la clínica | Cómo pueden ayudar las pruebas o la revisión |
|---|---|---|---|
| Error humano | Acción o decisión de una persona | Interpreta mal qué fecha debe usar el recordatorio | Los requisitos claros y las pautas de revisión reducen los malentendidos |
| Defecto | Un producto de trabajo, como código o configuración | La función del recordatorio selecciona `created_at` | Una revisión estática o una prueba específica puede revelar el campo equivocado |
| Fallo | Comportamiento observado en una ejecución concreta | El paciente recibe la fecha incorrecta de la cita | La reproducción y la supervisión permiten determinar el impacto y las condiciones |

## Cómo funciona en la práctica

El analista comienza con un informe concreto: la cita `A-184` se creó el 2 de marzo para una cita el 9 de marzo, pero el recordatorio mostró el 2 de marzo. El analista registra la versión del servicio, el registro de entrada, el mensaje de salida y el resultado esperado. La primera pregunta no es quién escribió la línea. Es si el evento puede reproducirse con los mismos datos y la misma versión del software.

Una reproducción pequeña en Python hace visible el defecto:

```python
def reminder_date(booking):
    return booking["created_at"]

booking = {
    "created_at": "2026-03-02",
    "appointment_at": "2026-03-09",
}

print(reminder_date(booking))
```

El código se ejecuta sin errores de sintaxis ni de ejecución, pero devuelve el campo equivocado para el requisito del recordatorio. Esa discrepancia constituye un fallo de comportamiento cuando se envía el mensaje. La selección en el código fuente es un defecto. Es posible que un error humano lo haya ocasionado, pero se necesitan pruebas adicionales para explicar por qué superó la revisión.

Una corrección debe plasmar la distinción esperada en una prueba repetible:

```python
import unittest
from reminders import reminder_date

class ReminderTests(unittest.TestCase):
    def test_uses_appointment_date(self):
        booking = {
            "created_at": "2026-03-02",
            "appointment_at": "2026-03-09",
        }
        self.assertEqual(reminder_date(booking), "2026-03-09")
```

La prueba usa valores diferentes para los dos campos. Si ambas fechas fueran iguales, el defecto de selección del campo equivocado podría permanecer oculto y la prueba dar resultado satisfactorio. El analista también comprueba si hay campos ausentes o mal formados cuando el contrato del programa define cómo deben gestionarse. Una prueba independiente podría esperar una excepción clara si falta la fecha de la cita, en lugar de sustituirla silenciosamente por otra fecha.

A continuación, el equipo investiga por qué el defecto llegó a la versión publicada. Es posible que el requisito llamara al campo «fecha» sin distinguir entre la fecha de creación y la fecha de la cita. Puede que las pruebas existentes reutilizaran la misma marca de tiempo para ambos campos. La lista de comprobación de revisión del código quizá no pregunte si los datos de ejemplo distinguen conceptos similares. Estas son observaciones sobre el proceso, no pruebas de que una persona haya actuado con descuido. Señalan cambios que pueden reducir la probabilidad de recurrencia.

Luego, el equipo comprueba si el defecto afectó a otros recordatorios. Busca en los registros y en los mensajes enviados la versión del software afectada y el intervalo de ejecución pertinente. Calcula la cantidad de recordatorios generados, determina si es necesario contactar de nuevo a alguien y conserva las pruebas del incidente. Después de corregir el código, ejecuta la prueba de regresión específica y la suite pertinente más amplia. Confirma que la implementación use la versión corregida y supervisa los resultados posteriores. Un incidente cerrado debe relacionar el fallo original, la ubicación del defecto, el cambio correctivo, las pruebas de regresión y la revisión del impacto.

### Diagnóstico resuelto: un recordatorio revela tres hechos distintos

La reserva `A-184` se creó el `2026-03-02` para una cita del `2026-03-09`, pero el mensaje mostró la fecha de creación. La fecha incorrecta del mensaje enviado es el fallo observado. La implementación que lee `created_at` en lugar de `appointment_at` es el defecto del código con respecto al requisito. Es posible que una persona desarrolladora haya elegido el campo equivocado al implementar el recordatorio, pero esa posible equivocación humana requiere evidencia, como la redacción del requisito, las notas de revisión o el historial del cambio. Los valores hacen reproducible el defecto porque los dos campos difieren. Corrija la selección del campo, añada una prueba de regresión con estas fechas distintas e inspeccione los registros cercanos para conocer el impacto. No reduzca la investigación a una acusación ni considere que una ejecución sin excepciones fue correcta.

:::predict El recordatorio de la reserva `A-184` mostró `2026-03-02`, mientras que el registro tiene `appointment_at` en `2026-03-09`; el código lee `created_at`. ¿Qué parte es el fallo, cuál es el defecto y qué debe afirmar la prueba de regresión?
La fecha del 2 de marzo mostrada es el fallo, y seleccionar `created_at` en lugar de `appointment_at` es el defecto. La prueba de regresión debe usar valores distintos para ambos campos y afirmar que la fecha del recordatorio sea `2026-03-09`. Se necesita evidencia sobre por qué se eligió el campo antes de atribuir una equivocación humana.
:::

```oca-lab
{
  "id": "pcet-l-002-separate-error-defect-failure",
  "type": "branch",
  "title": "Separar el fallo del recordatorio de su defecto",
  "prompt": "Use fechas sintéticas distintas para rastrear la observación, el código y la evidencia correctiva.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El registro sintético `A-184` tiene `created_at` con `2026-03-02` y `appointment_at` con `2026-03-09`. El recordatorio muestra el 2 de marzo porque `reminder_date` devuelve `booking['created_at']`. ¿Cuál descripción es correcta?",
      "choices": [
        {
          "label": "La acción de quien desarrolla es el fallo y la fecha mostrada es la equivocación humana.",
          "verdict": "avoid",
          "outcome": "Esto invierte un defecto del producto de trabajo y el comportamiento observado, y atribuye culpa sin evidencia.",
          "explain": "Clasifique por separado el resultado y el código antes de investigar las causas."
        },
        {
          "label": "No hay defecto porque la función Python devolvió una cadena sin generar una excepción.",
          "verdict": "avoid",
          "outcome": "Una ejecución correcta no demuestra que el valor coincida con la fecha de cita requerida.",
          "explain": "Compare el resultado real con el criterio aprobado."
        },
        {
          "label": "La fecha mostrada del 2 de marzo es el fallo y seleccionar `created_at` es el defecto respecto al requisito.",
          "verdict": "best",
          "outcome": "La observación y la selección defectuosa de código se describen en los puntos correctos de la cadena.",
          "explain": "Una posible equivocación humana requiere evidencia separada del requisito y del historial del cambio.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Una corrección cambia la función para devolver `booking['appointment_at']`. ¿Qué evidencia de regresión es más sólida para este defecto concreto?",
      "choices": [
        {
          "label": "Use fechas de creación y de cita distintas y afirme que el resultado es `2026-03-09`.",
          "verdict": "best",
          "outcome": "La prueba fallaría con la selección de campo anterior y pasaría con el comportamiento corregido.",
          "explain": "Los valores distintos hacen observable el defecto de campo equivocado."
        },
        {
          "label": "Use la misma fecha en ambos campos y afirme que el recordatorio contiene una fecha.",
          "verdict": "avoid",
          "outcome": "La implementación anterior podría pasar porque ambos campos candidatos tienen el mismo valor.",
          "explain": "Elija datos de prueba que distingan los campos."
        },
        {
          "label": "Compruebe únicamente que no se haya generado una excepción.",
          "verdict": "avoid",
          "outcome": "Se puede devolver una fecha incorrecta sin un error de ejecución.",
          "explain": "Afiance el valor esperado derivado del requisito."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Llamar bug a todo fallo.** Un fallo es un comportamiento observado; investigue por separado el defecto o la condición externa responsable.
- **Tratar un defecto como prueba de negligencia individual.** Registre el defecto del producto de trabajo y examine los requisitos, la revisión, los datos y los controles.
- **Suponer que todo defecto siempre provoca un fallo.** Identifique las condiciones de ejecución y de los datos que activan su efecto.
- **Suponer que toda excepción es inesperada.** Compárela con el contrato documentado de entrada y errores de la función.
- **Usar valores de prueba idénticos para campos similares.** Elija datos que hagan visible la selección del campo equivocado.
:::

:::exam-lens Enfoque del examen
- Distinga los errores humanos, las imperfecciones en los productos de trabajo y el comportamiento incorrecto observado.
- Explique cómo un defecto puede causar un fallo solo bajo determinadas condiciones.
- Use pruebas o revisiones para detectar un defecto antes de que afecte a los usuarios.
- Interprete los errores de sintaxis y las excepciones en tiempo de ejecución de Python como pruebas y luego rastree su relación con el comportamiento esperado.
:::

## Resumen

- Un error humano es un error de una persona, un defecto es una imperfección de un producto de trabajo y un fallo es un comportamiento incorrecto observado.
- Los defectos pueden permanecer latentes hasta que una ejecución y una entrada hagan visible su efecto.
- Las excepciones pueden ser parte del comportamiento esperado según el contrato o ser pruebas de un defecto no intencional.
- La reproducción, los datos de prueba distintos y los registros de incidentes rastreables contribuyen a un diagnóstico preciso.
- La prevención puede mejorar los requisitos, el código, las pruebas, las revisiones y los controles de lanzamiento.
