---
id: pcet-l-022
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.6
lang: es
title: Usar pruebas exploratorias para investigar comportamientos inciertos
summary: Planifique la exploración con un límite de tiempo en torno a los riesgos, registre las observaciones y convierta los hallazgos confirmados
  en comprobaciones reproducibles.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - A test fixture represents the preparation needed to perform one or more tests
  - A test runner is a component which orchestrates the execution of tests
- url: https://docs.python.org/3/library/random.html
  title: random, Generate pseudo-random numbers
  checked: '2026-12-13'
  expect:
  - By reusing a seed value, the same sequence should be reproducible from run to run as long as multiple threads are not running
  - The pseudo-random generators of this module should not be used for security purposes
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
Una organización sin fines de lucro implementa un servicio de registro en Python antes de un evento multitudinario. Las comprobaciones con scripts cubren el registro habitual, pero el personal informa que algunas personas con nombres inusuales o conexiones interrumpidas no pueden finalizar el proceso. El responsable de la versión concede una hora a una persona encargada de las pruebas para investigar y necesita hallazgos que otra persona pueda reproducir antes de decidir si retrasa la implementación.
:::

## Lo que necesita saber

### La exploración es una investigación intencional

Las pruebas exploratorias combinan aprendizaje, diseño de pruebas y ejecución. La persona encargada de las pruebas observa el producto, formula una pregunta, elige una prueba, estudia el resultado y ajusta la siguiente prueba. No consiste en hacer clic al azar. El trabajo se guía por los riesgos del producto, los requisitos incompletos, los informes de usuarios, los cambios recientes y las áreas sobre las que hay poca evidencia.

Un charter útil delimita la sesión. Indica la funcionalidad, el objetivo, el límite de tiempo, el riesgo o la pregunta y las restricciones. Por ejemplo: «Explore el manejo de nombres en el registro para detectar Unicode y espacios en blanco durante 30 minutos. Use el entorno de pruebas, no cree registros de asistentes reales y capture las entradas exactas y los resultados visibles». El charter centra la atención y deja margen para seguir una pista inesperada.

Las pruebas basadas en la experiencia incluyen enfoques como la predicción de errores, las pruebas basadas en listas de verificación y las sesiones exploratorias. La predicción de errores utiliza el conocimiento de patrones de fallos comunes para proponer comprobaciones específicas. Una lista de verificación ayuda a considerar los problemas conocidos, pero puede quedar obsoleta y pasar por alto comportamientos que no figuren en ella. La exploración puede revelar sorpresas, pero es menos repetible a menos que la persona encargada de las pruebas registre cuidadosamente sus observaciones. Estos enfoques complementan las pruebas con scripts, no compiten con ellas.

### Cree un ciclo de retroalimentación útil

Durante una sesión, lleve un registro conciso de actividades: hora, acción, resultado, pregunta y seguimiento. Registre los datos reales de forma segura. No incluya contraseñas de producción, información personal ni secretos en una nota de prueba. Use cuentas ficticias y datos de prueba aprobados. Cuando un resultado parezca incorrecto, repítalo desde un estado inicial limpio y varíe una condición a la vez. Esto ayuda a distinguir un defecto real del producto de un problema transitorio del entorno o de un error accidental de configuración.

Un informe de defectos debe indicar qué ocurrió, qué debería haber ocurrido si se sabe, el entorno, las precondiciones, los pasos exactos y la evidencia. Si el comportamiento esperado no está claro, informe la observación y solicite al responsable del producto que aclare la regla. Evite etiquetar como defecto cualquier resultado sorprendente. Distinguir entre un defecto confirmado, un problema de usabilidad y un requisito sin resolver ayuda a los equipos a priorizar con precisión.

Las notas exploratorias adquieren más valor cuando se convierten en cobertura de regresión duradera. Una vez que se comprende un comportamiento, agregue una prueba automatizada específica o un elemento estable a la lista de verificación. Una prueba debe capturar la regla confirmada, no cada clic exploratorio. Guarde el charter y las notas en un lugar que el equipo pueda encontrar y vincule toda prueba de regresión con el problema o requisito que la motivó.

### Gestione la aleatoriedad y la reproducibilidad

Las pruebas de fuzzing y la generación de entradas aleatorias pueden descubrir casos límite, pero un fallo es difícil de diagnosticar si se pierde la entrada que lo provocó. El módulo de Python `random` admite secuencias pseudoaleatorias e inicialización con una semilla. Una semilla fija puede permitir repetir una secuencia generada concreta en un contexto de ejecución determinado, lo que ayuda a reproducir un fallo. Registre la semilla, la versión del software, la entrada generada y la configuración. También es preferible guardar el caso que produjo el fallo, porque el código de prueba, el comportamiento del generador o las versiones pueden cambiar.

El generador estándar `random` es determinista y no es adecuado para fines de seguridad. Esto puede ser útil para los datos de prueba cuando se desea repetibilidad. Para tokens de autenticación u otros valores sensibles para la seguridad, es la herramienta equivocada. Quienes realizan pruebas exploratorias deben usar valores sintéticos y evitar generar o exponer credenciales activas.

Los límites de tiempo ofrecen un punto para detenerse, no garantizan la exhaustividad. Al terminar, resuma las áreas exploradas, los riesgos no cubiertos, los hallazgos y las próximas acciones recomendadas. Una sesión que no haya encontrado defectos sigue siendo útil si registra las condiciones investigadas y la evidencia disponible. No afirme que un sistema está libre de defectos basándose en una sola sesión exploratoria.

## Cómo funciona en la práctica

El equipo prueba un normalizador de nombres que elimina los espacios en blanco de los extremos y conserva los caracteres internos. El requisito no especifica por completo la normalización Unicode. Un charter indica a quien realiza las pruebas que explore los espacios en blanco y las entradas no ASCII en el entorno de pruebas. Primero, registre la compilación inicial y use valores sintéticos. Luego, varíe una sola característica a la vez: espacios iniciales, espacios finales, un carácter acentuado precompuesto y la secuencia de combinación correspondiente. Observe lo que muestra la interfaz y lo que almacena la base de datos de prueba, usando la cuenta de prueba aprobada.

Una pequeña prueba en Python puede hacer reproducible una regla observada una vez que el responsable del producto la confirme. En este caso, el ejemplo solo demuestra una secuencia generada determinista para la exploración de pruebas. Se imprimen los valores generados reales para que se pueda copiar un fallo en un caso de regresión.

```python
import random


def candidate_names(seed):
    generator = random.Random(seed)
    samples = ["Amina", "Renée", "山田", "O'Neil", "Zoë"]
    return [generator.choice(samples) for _ in range(5)]


seed = 20261213
values = candidate_names(seed)
print(f"seed={seed}")
for value in values:
    print(repr(value))
```

Esta prueba no es un oráculo de pruebas. Solo proporciona una secuencia de muestra reproducible para una sesión. Quien realiza las pruebas aún debe comparar el comportamiento observado con un requisito confirmado. Si aparece un problema, conserve el nombre exacto que provocó el fallo y la respuesta, y luego cree una prueba específica con esa entrada explícita. No dependa de volver a ejecutar solo una semilla como comprobación permanente de regresión.

Una prueba `unittest` correspondiente podría comprobar un contrato confirmado que solo elimina los espacios en blanco de los extremos. Este caso está separado intencionalmente de la normalización Unicode, que sigue siendo una pregunta para el producto hasta que un responsable la defina.

```python
import unittest


def normalize_name(value):
    return value.strip()


class NameNormalizationTests(unittest.TestCase):
    def test_outer_spaces_are_removed(self):
        self.assertEqual(normalize_name("  Renée "), "Renée")


if __name__ == "__main__":
    unittest.main()
```

El ejemplo supone que el responsable ha confirmado ese comportamiento de eliminación de espacios. No establece cómo debe normalizarse cada idioma. Quien realiza las pruebas debe evitar ampliar silenciosamente un requisito limitado hasta convertirlo en una regla universal. Si el texto almacenado difiere del texto visible, capture ambos aplicando los controles de privacidad que exige la organización.

### Compare los métodos basados en la experiencia

| Método | Punto de partida | Principal aportación | Evidencia que se debe conservar |
|---|---|---|---|
| Sesión exploratoria | Charter y observaciones | Adaptarse a nuevos hallazgos | Charter, registro de actividades, pasos para reproducir |
| Predicción de errores | Conocimiento de riesgos y fallos anteriores | Dirigirse rápidamente a los puntos probablemente débiles | Riesgo elegido y resultado observado |
| Pruebas basadas en listas de verificación | Indicaciones o controles conocidos | Cobertura repetida y uniforme | Versión de la lista de verificación y elementos completados |
| Pruebas aleatorias | Generador y restricciones | Variación amplia de entradas | Semilla, entrada real que produjo el fallo, contexto de ejecución |

### Diagnóstico resuelto: la semilla ayuda a reproducir un hallazgo, pero no sustituye el caso de regresión

Una exploración usa `random.Random(20261213)` para elegir cinco nombres sintéticos de una lista fija. La ejecución repite la misma secuencia candidata en el entorno Python actual, incluidos `山田`, `Zoë` y `O'Neil`. Una persona de pruebas observa que la pantalla de normalización de espacios muestra un valor distinto para `  Zoë ` y registra la entrada y el resultado exactos. La semilla puede ayudar a reconstruir cómo se eligió el candidato, pero la comprobación de regresión duradera debe usar esa entrada explícita que falló y una expectativa confirmada por una persona responsable. Registre la versión de Python y la compilación como contexto porque los detalles del generador pueden cambiar. Mantenga sin resolver la normalización Unicode si la persona responsable del producto solo especificó quitar espacios externos; no amplíe el requisito por una sola observación exploratoria.

:::predict Una exploración con semilla revela una diferencia de visualización para la entrada exacta `  Zoë `, mientras que el acta solo confirma la eliminación de espacios externos. ¿Qué debe conservar la persona que prueba y qué debe quedar sin decidir?
Conserve la entrada exacta que falló, el resultado observado, la semilla, la versión de Python y la compilación; después pida a la persona responsable que defina cualquier expectativa de normalización Unicode. Convierta solo la regla confirmada de recortar espacios en una prueba de regresión. La semilla es contexto de reproducibilidad, no sustituye el almacenamiento del caso explícito.
:::

```oca-lab
{
  "id": "pcet-l-022-preserve-exploratory-finding",
  "type": "branch",
  "title": "Conservar el hallazgo exploratorio",
  "prompt": "Use la semilla para reproducir la sesión y luego guarde el caso exacto como evidencia duradera.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Con `random.Random(20261213)` de Python y la lista fija de nombres de la lección, la exploración incluye `Zoë`. Una persona de pruebas observa una diferencia para la entrada exacta `  Zoë `, pero el acta solo confirma eliminar espacios externos. ¿Qué se debe registrar a continuación?",
      "choices": [
        {
          "label": "Declarar que todas las cadenas Unicode deben normalizarse porque una visualización difirió.",
          "verdict": "avoid",
          "outcome": "Esto inventa un requisito amplio del producto a partir de una observación.",
          "explain": "Pida a la persona responsable que defina la normalización Unicode si es necesaria."
        },
        {
          "label": "Guardar solo la semilla aleatoria y descartar la entrada y el resultado reales.",
          "verdict": "avoid",
          "outcome": "La semilla por sí sola puede no conservar el caso entre cambios de código o de ejecución.",
          "explain": "Guarde el fallo concreto además del contexto de reproducción."
        },
        {
          "label": "Registrar la entrada exacta, el resultado observado, la semilla, la versión de Python, la compilación y la pregunta Unicode aún sin resolver.",
          "verdict": "best",
          "outcome": "El hallazgo puede investigarse sin tratar la semilla como especificación.",
          "explain": "Mantenga separadas la observación exploratoria y el contrato confirmado.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "La persona responsable confirma que esta función solo debe eliminar espacios iniciales y finales y conservar los caracteres internos. ¿Qué comprobación de regresión duradera corresponde?",
      "choices": [
        {
          "label": "Seguir repitiendo toda la sesión exploratoria y tratar una ejecución sin hallazgos como prueba.",
          "verdict": "avoid",
          "outcome": "Una exploración sin hallazgos no es una aserción precisa y repetible de la regla confirmada.",
          "explain": "Convierta el comportamiento aceptado en una comprobación específica con entrada explícita."
        },
        {
          "label": "Añadir una prueba de regresión para la entrada exacta con espacios y afirmar el resultado recortado confirmado por la persona responsable.",
          "verdict": "best",
          "outcome": "La prueba conserva el hallazgo específico y comprueba el contrato acordado.",
          "explain": "No afirme un comportamiento de normalización no aprobado."
        },
        {
          "label": "Usar `random` para crear un token de seguridad a partir de la misma lista de nombres.",
          "verdict": "avoid",
          "outcome": "Un generador de datos de prueba no es adecuado para valores sensibles de seguridad.",
          "explain": "Use la aleatoriedad solo para el propósito de prueba documentado, no para credenciales."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Explorar sin una pregunta.** Redacte un charter que indique una funcionalidad, un riesgo y un límite de tiempo.
- **Cambiar muchas variables a la vez.** Varíe una condición y restablezca el estado cuando sea práctico.
- **Considerar un defecto una regla incierta.** Registre la observación y solicite una definición autorizada del comportamiento esperado.
- **Conservar solo una semilla aleatoria.** Guarde también la entrada real que produjo el fallo y los detalles del entorno.
- **Usar datos reales de usuarios en los ejemplos.** Use cuentas sintéticas y oculte la evidencia antes de compartirla.
- **Tratar una sesión sin hallazgos como prueba de calidad.** Indique los límites de cobertura y los riesgos sin resolver.
:::

:::exam-lens Enfoque del examen
- Distinguir los enfoques exploratorios, basados en listas de verificación y de predicción de errores.
- Seleccionar un charter adecuado para una investigación con límite de tiempo.
- Identificar la evidencia necesaria para reproducir y clasificar una observación.
- Explicar cómo los hallazgos exploratorios pueden convertirse en pruebas de regresión.
:::

## Resumen

- Las pruebas basadas en la experiencia utilizan habilidades y observaciones para guiar pruebas deliberadas.
- Un charter delimita la sesión y permite que quien realiza las pruebas siga pistas útiles.
- Las buenas notas capturan entradas, entorno, acciones, resultados e incertidumbres.
- Cuando corresponda, los hallazgos confirmados deben conducir a comprobaciones específicas y repetibles.
- Las pruebas aleatorias requieren conservar las entradas y nunca deben usar `random` con fines de seguridad.
