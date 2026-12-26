---
id: pcet-l-016
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.6
lang: es
title: Refactorice las pruebas en torno a un comportamiento estable
summary: Mejore la estructura de las pruebas y del código de producción en pasos pequeños, preservando el comportamiento observable.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/unittest.html
  title: unittest documentation
  checked: '2026-12-13'
  expect:
  - sharing of setup and shutdown code for tests
- url: https://peps.python.org/pep-0008/
  title: PEP 8, Style Guide for Python Code
  checked: '2026-12-13'
  expect:
  - Readability counts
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
Una empresa de logística tiene un módulo de pruebas de Python que crea una conexión a la base de datos en cada prueba y repite la misma configuración de envío. Cuesta entender el conjunto de pruebas y, en una limpieza reciente, se cambió una regla de redondeo sin que nadie lo notara. La persona responsable del mantenimiento quiere simplificar las pruebas y el código de producción, sin dejar de proteger el comportamiento.
:::

## Lo que necesita saber

### La refactorización cambia la estructura, no el comportamiento previsto

La refactorización es un cambio controlado en la organización del código que preserva el comportamiento observable externamente. Puede reducir la duplicación, asignar una tarea clara a una función, mejorar los nombres o facilitar la sustitución de dependencias en las pruebas. No es una autorización para cambiar una regla de negocio al mismo tiempo. Si el comportamiento anterior es incorrecto, primero registre la corrección como un requisito explícito y como un cambio en las pruebas. Mantener separados estos dos tipos de cambios facilita la revisión y el diagnóstico.

En Python, suele ser más fácil probar una función pequeña con entradas explícitas y un valor de retorno que una función grande que lee el estado global, abre archivos y envía solicitudes de red. Separe los cálculos de los efectos secundarios. Mantenga visible el límite que realiza las operaciones de E/S y pase los datos o el colaborador que necesita el cálculo. Esto no exige que cada función sea diminuta. Una refactorización es útil cuando aclara una responsabilidad significativa o reduce el costo de futuros cambios.

### Las pruebas son descripciones ejecutables del comportamiento

El marco `unittest` organiza las pruebas en casos, suites, fixtures y ejecutores. El nombre, la preparación, la acción y la aserción de un caso de prueba deben comunicar un comportamiento. Cuando muchas pruebas repiten la misma preparación, la configuración compartida puede reducir el ruido. Use `setUp()` para el estado que cada prueba necesita de forma independiente y `tearDown()` para la limpieza que debe ejecutarse después de cada prueba. El alcance debe corresponder al ciclo de vida del recurso. Compartir estado mutable entre pruebas puede hacer que los resultados dependan del orden de ejecución.

Siempre que sea posible, las pruebas deben verificar el comportamiento público en lugar de los detalles de implementación privados. Una prueba que comprueba el valor devuelto por una función puede resistir un cambio interno de nombre sin consecuencias. Una prueba que inspecciona una llamada a un asistente específico puede fallar cuando se reorganiza la implementación, aunque el usuario no perciba ningún cambio. Hay casos en que la interacción es el comportamiento, como asegurarse de que una notificación se envíe exactamente una vez. En ese caso, verifique el contrato observable, no el orden incidental de las llamadas.

Use nombres descriptivos y un formato coherente para facilitar la revisión de los cambios. PEP 8 presenta la legibilidad como un objetivo e indica que la coherencia dentro de un proyecto es importante. Cuando ya existan, las convenciones locales del proyecto tienen prioridad. Cambiar el nombre de una variable de `x` a `shipment_total` puede facilitar la auditoría de un cálculo. Reformatear un módulo no relacionado mientras se cambia una regla de redondeo genera ruido durante la revisión y debe evitarse.

### Cree una red de seguridad antes de reorganizar

Antes de mover código, identifique el comportamiento que debe mantenerse estable. Lea las pruebas, los requisitos, los informes de incidencias y los fallos recientes. Añada una prueba de caracterización cuando un comportamiento existente importante no tenga una verificación clara. Una prueba de caracterización registra lo que hace actualmente el programa. Si ese comportamiento es incorrecto, no lo acepte en silencio como un requisito permanente. Aclare con la persona responsable cuál es la regla prevista y, luego, distinga la corrección de un comportamiento del cambio estructural.

Elija un punto de separación alrededor de los efectos secundarios. Un cálculo del precio de un envío puede aceptar el peso y la zona y, después, devolver un cargo. Una función independiente puede cargar la tarifa de la zona y almacenar el resultado. Las pruebas pueden pasar valores pequeños en memoria al cálculo sin abrir una base de datos. Cuando interviene un servicio externo, una interfaz acotada o una función invocable inyectada permite sustituir la dependencia. Evite crear un marco de pruebas complejo para una función sencilla.

Refactorice en pasos pequeños. Cambie el nombre de una variable local, ejecute las pruebas específicas, extraiga un cálculo, vuelva a ejecutarlas y, después, ajuste el conjunto de pruebas más amplio. Si un paso cambia el comportamiento de forma inesperada, reviértalo o inspecciónelo antes de añadir más cambios. Los diffs pequeños ayudan a determinar si un fallo se debe a la refactorización o a un requisito nuevo. Si pasa `calculate_charge(2.5, 1.20)`, eso solo confirma el límite aritmético; no demuestra que `database.get_rate(zone)` devuelva la tarifa de la zona de envío solicitada. Mantenga una comprobación de integración separada para ese límite.

### Elija la cantidad adecuada de configuración compartida

La configuración repetida tiene un costo de mantenimiento, pero las abstracciones también tienen un costo. Un asistente es útil cuando da nombre a una operación significativa, como `make_shipment()` con valores predeterminados razonables. Es menos útil si oculta los valores que determinan la aserción o acepta muchas opciones para casos no relacionados. Mantenga los datos importantes y específicos de cada caso cerca de la prueba que los utiliza. La persona que lee no debería tener que seguir varias capas de asistentes para descubrir por qué una prueba espera un total concreto.

La limpieza de los fixtures protege las pruebas posteriores y los entornos locales. Si una prueba crea un archivo temporal o inicia un proceso, asegúrese de que se realice la limpieza incluso si falla una aserción. Cuando corresponda, prefiera mecanismos estándar de `unittest`, como registrar la limpieza o usar administradores de contexto. Evite depender de que una prueba revierta el estado creado por otra. Cada caso debe poder repetirse de forma aislada y también al ejecutar todo el conjunto.

## Cómo funciona en la práctica

Suponga que el código existente combina la consulta de tarifas y la aritmética:

```python
def charge_for_shipment(database, weight, zone):
    rate = database.get_rate(zone)
    if weight <= 0:
        raise ValueError("weight must be positive")
    return round(weight * rate, 2)
```

Mantenga la consulta externa en el límite y extraiga el cálculo puro:

```python
def calculate_charge(weight, rate):
    if weight <= 0:
        raise ValueError("weight must be positive")
    return round(weight * rate, 2)


def charge_for_shipment(database, weight, zone):
    rate = database.get_rate(zone)
    return calculate_charge(weight, rate)
```

La refactorización proporciona un punto de prueba directo para el cálculo. El contenedor sigue realizando la consulta y delega la aritmética. Primero, escriba pruebas que fijen el comportamiento actual para los casos válidos e inválidos. Luego, extraiga la función y ejecútelas. Si la política de la empresa establece que los valores de medio centavo se redondean de otra manera, defina esa regla por separado, ya que cambiar el comportamiento de redondeo no es una refactorización estructural.

```python
import unittest
from shipping import calculate_charge


class ChargeTests(unittest.TestCase):
    def test_calculates_charge(self):
        self.assertEqual(calculate_charge(2.5, 1.20), 3.0)

    def test_rejects_nonpositive_weight(self):
        with self.assertRaises(ValueError):
            calculate_charge(0, 1.20)
```

Ejecute el módulo específico con `python -m unittest tests.test_shipping`. Cuando pase, ejecute el conjunto de pruebas más amplio que cubre las funciones que lo llaman y la integración con la base de datos. Una prueba unitaria del cálculo extraído no demuestra que el contenedor obtenga la tarifa correcta para la zona. Mantenga o añada una prueba de integración independiente para esa responsabilidad. Los dos niveles de prueba protegen contratos distintos.

Para la configuración repetitiva de cada prueba, incluya en el fixture solo la preparación común e independiente:

```python
class ChargeTests(unittest.TestCase):
    def setUp(self):
        self.rate = 1.20

    def test_calculates_charge(self):
        self.assertEqual(calculate_charge(2.5, self.rate), 3.0)
```

Esto es razonable para un valor pequeño. En cambio, un objeto compartido grande o una sesión de base de datos pueden necesitar una limpieza y un aislamiento explícitos. Revise si el asistente hace que cada prueba sea más clara. Si un valor de entrada clave queda oculto en un valor predeterminado, vuelva a incluirlo en el cuerpo de la prueba.

| Cambio | Cuándo resulta útil | Qué comprobar durante la revisión |
|---|---|---|
| Extraer una función pura | El cálculo está mezclado con las operaciones de E/S | Las entradas, el resultado y el comportamiento ante errores se mantienen estables |
| Añadir un asistente de prueba | La configuración repetida tiene un significado claro | Los valores específicos de cada caso siguen visibles |
| Usar un fixture | Cada prueba necesita recursos comunes nuevos | La limpieza se ejecuta tras los fallos y el estado está aislado |
| Cambiar nombres o formato | Los nombres o la disposición ocultan la intención | El diff evita cambios de comportamiento no relacionados |

### Diagnóstico resuelto: el cálculo extraído pasa, pero el envoltorio selecciona la tarifa equivocada

Una refactorización mueve la aritmética del envío a `calculate_charge(weight, rate)`. Su prueba específica pasa para 2.5 unidades de peso con una tarifa de 1.20 y devuelve 3.0. En la aplicación, un envío a la zona `north` sigue recibiendo un cargo calculado con la tarifa de `south`. La evidencia separa las funciones: el cálculo puro produce el resultado esperado para la tarifa recibida, mientras que la consulta o la asignación de argumentos del envoltorio sigue siendo sospechosa. Mantenga específica la prueba de aritmética y añada una comprobación de integración con tarifas sintéticas distintas para `north` y `south`. Afirme qué zona solicita el envoltorio y qué cargo devuelve. Una refactorización estructural debe conservar el comportamiento aprobado; si también cambia la política de tarifas, especifique y pruebe ese requisito como un cambio de comportamiento separado.

:::predict `calculate_charge(2.5, 1.20)` devuelve 3.0, pero después de la refactorización un envío a `north` se factura con la tarifa de `south`. ¿Qué límite debe examinar la siguiente prueba?
Conserve la comprobación del cálculo puro e inspeccione el límite entre el envoltorio y la base de datos. Use tarifas sintéticas distintas para `north` y `south`, verifique la zona solicitada y afirme el cargo resultante. La prueba de aritmética que pasa no demuestra que el envoltorio consulte o pase la tarifa correcta.
:::

```oca-lab
{
  "id": "pcet-l-016-preserve-shipment-behavior-refactor",
  "type": "branch",
  "title": "Conservar el comportamiento de envíos durante la refactorización",
  "prompt": "Separe el cálculo puro de la consulta de datos y mantenga comprobable cada contrato.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "`charge_for_shipment(database, 2.5, 'north')` consulta la tarifa y calcula el cargo. El equipo extrae `calculate_charge(weight, rate)`. ¿En qué debe centrarse la prueba aritmética?",
      "choices": [
        {
          "label": "Mantener puro el cálculo y afirmar `calculate_charge(2.5, 1.20) == 3.0` con una tarifa en memoria.",
          "verdict": "best",
          "outcome": "Esto comprueba la aritmética extraída sin requerir estado de la base de datos.",
          "explain": "La consulta de tarifa sigue siendo otra responsabilidad en el límite del envoltorio.",
          "next": "second"
        },
        {
          "label": "Usar una base de datos de producción real para que la prueba unitaria tenga tarifas realistas.",
          "verdict": "avoid",
          "outcome": "La prueba pasa a depender de un estado externo y el cargo puede cambiar por motivos ajenos a la aritmética.",
          "explain": "Use un valor controlado para la regla unitaria y pruebe la consulta por separado."
        },
        {
          "label": "Simular `calculate_charge` y afirmar que devuelve el resultado configurado.",
          "verdict": "avoid",
          "outcome": "La prueba sustituye el comportamiento que debería verificar.",
          "explain": "Mantenga real el cálculo central en su comprobación unitaria."
        }
      ]
    },
    "second": {
      "prompt": "La prueba aritmética pasa, pero un envío a north sigue recibiendo la tarifa de south. ¿Qué evidencia debe capturar la prueba de integración separada?",
      "choices": [
        {
          "label": "Afirmar únicamente que el envoltorio devolvió un número.",
          "verdict": "avoid",
          "outcome": "Un resultado numérico aún puede usar la tarifa de la zona equivocada.",
          "explain": "Compruebe la entrada de consulta y un cargo esperado que permita distinguir zonas."
        },
        {
          "label": "Use tarifas sintéticas distintas para north y south, verifique que el envoltorio solicite north y afirme el cargo resultante.",
          "verdict": "best",
          "outcome": "La prueba distingue la asignación correcta de zona de un defecto en la selección de tarifa.",
          "explain": "Haga distintos los valores del fixture para que una consulta equivocada no pase sin detectarse."
        },
        {
          "label": "Eliminar la prueba del envoltorio porque ya pasó el cálculo puro.",
          "verdict": "avoid",
          "outcome": "La prueba de cálculo no ejercita la consulta de la base de datos ni la asignación de argumentos.",
          "explain": "Conserve evidencia para cada responsabilidad en su límite."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Combinar la limpieza con un cambio de regla.** Separe las ediciones estructurales del comportamiento corregido y haga explícito el requisito.
- **Ajustar demasiado las pruebas a llamadas privadas.** Prefiera las salidas y las interacciones documentadas, salvo que una interacción forme parte del contrato.
- **Compartir estado mutable en un fixture.** Proporcione a cada prueba una configuración independiente y una limpieza fiable.
- **Ocultar valores clave en asistentes.** Mantenga visibles, cerca de la prueba, las entradas que explican una aserción.
- **Extraer abstracciones sin una responsabilidad clara.** Refactorice solo cuando el nuevo límite facilite la comprensión o la verificación del comportamiento.
:::

:::exam-lens Enfoque del examen
- Reconozca la refactorización como una mejora estructural cuyo propósito es preservar el comportamiento.
- Use pruebas para capturar el comportamiento actual o requerido antes de cambiar la organización.
- Elija el alcance de la configuración y la limpieza de modo que las pruebas no se afecten entre sí.
- Distinga un cálculo puro del código que realiza operaciones de E/S externas.
:::

## Resumen

- La refactorización mejora la estructura y preserva el comportamiento acordado.
- Las pruebas de caracterización pueden revelar comportamientos que las pruebas existentes no describen.
- Los pasos pequeños facilitan la localización de cambios inesperados.
- Mantenga los efectos secundarios en límites claros para que el núcleo de la lógica sea fácil de probar.
- Use fixtures y asistentes solo cuando aclaren la configuración sin ocultar la intención.
