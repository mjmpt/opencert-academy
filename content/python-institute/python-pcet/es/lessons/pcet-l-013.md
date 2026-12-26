---
id: pcet-l-013
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.3
lang: es
title: Convenciones de Python legibles como control de calidad
summary: Aplique un estilo uniforme en todo el equipo para que quienes revisan puedan detectar lógica arriesgada y mantener el código sin confundir
  los cambios de formato con los cambios de comportamiento.
origin: ai-draft
sources:
- url: https://peps.python.org/pep-0008/
  title: PEP 8, Style Guide for Python Code
  checked: '2026-12-13'
  expect:
  - This document gives coding conventions for the Python code comprising the standard library
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - supports test automation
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
Un pequeño equipo de operaciones de pagos mantiene un script de Python que importa archivos diarios de liquidaciones y señala los totales que no coinciden. Un ingeniero de soporte añadió una solución rápida bajo presión, pero ahora a quienes revisan les cuesta ver qué rama gestiona los valores faltantes y qué variable contiene el importe ajustado. El equipo necesita convenciones uniformes que hagan más segura la revisión y, a la vez, conserven el comportamiento del script.
:::

## Lo que necesita saber

### Las normas ayudan a quienes leen y mantienen el código

Una norma de codificación es un conjunto compartido de convenciones para los nombres, la disposición, los comentarios y la estructura. Ayuda a otra persona a prever dónde encontrar una función, cómo leer una condición y qué representa un valor. PEP 8 de Python describe las convenciones empleadas en la biblioteca estándar y reconoce, al mismo tiempo, que un proyecto puede definir su propia guía. El equipo debe seguir de manera uniforme su guía documentada. Adoptar PEP 8 de forma selectiva es razonable si el proyecto registra esa decisión y la aplica de manera uniforme.

El estilo no es lo mismo que la corrección. El código puede cumplir todas las reglas de espaciado y aun así calcular una tarifa incorrectamente. A la inversa, un módulo antiguo puede funcionar correctamente aunque use convenciones distintas de las recomendaciones actuales. Una refactorización debe tener un alcance claro: mejorar la legibilidad y conservar el comportamiento, o cambiar el comportamiento según un requisito revisado por separado. Mezclar ambos objetivos dificulta diagnosticar las regresiones.

### Los nombres comunican la intención

Elija nombres que indiquen la función de un valor. `settlement_rows` es más informativo que `x`; `parse_amount` indica a quien lee que una función convierte la entrada, mientras que `amount` por sí solo podría significar texto, centavos o un número decimal. Use las convenciones del proyecto para variables, funciones, clases y constantes. En Python, PEP 8 recomienda palabras en minúsculas separadas por guiones bajos para los nombres de funciones y variables, y el estilo CapWords para los nombres de clases. Un buen nombre no tiene que narrar cada línea. Debe distinguir los conceptos importantes y evitar afirmaciones engañosas.

Prefiera un nombre que conserve las unidades y el significado. `amount_cents` es más seguro que `amount` cuando el valor es un número entero de centavos. `invalid_rows` indica qué contiene la colección. Evite nombres que oculten funciones integradas, como `list` o `sum`, porque esto puede sorprender a quien lea el código más adelante. Los nombres también deben coincidir con la función real del objeto: una función que devuelve una lista filtrada nueva no debe llamarse `delete_rows` si deja intacta la entrada.

### La disposición hace visible el flujo de control

Una sangría uniforme permite a quien revisa ver qué instrucciones pertenecen a una rama o a un bucle. Python usa la sangría para definir bloques, por lo que los errores de espacios en blanco pueden cambiar la sintaxis o el flujo de control, no solo la apariencia. PEP 8 recomienda cuatro espacios por nivel de sangría. Agrupe visualmente las expresiones relacionadas y divida las expresiones largas en límites naturales mediante paréntesis. Quien revisa debe poder identificar la condición, su bloque y la rama siguiente sin tener que interpretar espacios ambiguos.

Las importaciones van cerca del principio de un módulo y deben organizarse en un orden previsible. Evite las importaciones comodín en el código de aplicaciones, porque ocultan el origen de los nombres. Use líneas en blanco para separar las definiciones de nivel superior y los bloques relacionados. Los comentarios deben explicar una decisión, una restricción o un motivo que no sea evidente. Un comentario que simplemente traduce al inglés la línea siguiente queda obsoleto cuando cambia el código.

### Funciones y documentación

Una función debe tener una responsabilidad coherente y un nombre que comunique su efecto. Divida un bloque cuando incluya decisiones separadas o pueda entenderse y probarse de forma independiente. No convierta cada dos líneas en una función auxiliar: un exceso de indirección también dificulta seguir un programa pequeño. Use parámetros y valores de retorno para hacer visibles las dependencias. Es más difícil razonar sobre una función que lee silenciosamente el estado global que sobre una que recibe la entrada que necesita.

Las cadenas de documentación explican una función, clase o módulo público a quienes lo utilizan y mantienen. Son útiles para detallar el contrato, por ejemplo, los formatos aceptados, el significado del valor de retorno y las excepciones que se generan. No deben repetir detalles de implementación que cambian cada vez que cambia el cuerpo de la función. Para una pequeña función auxiliar privada con un nombre y un cuerpo evidentes, una cadena de documentación puede aportar poco. Siga la convención elegida por el proyecto y mantenga la documentación en consonancia con el comportamiento.

### La uniformidad tiene límites

Una guía de estilo es una norma predeterminada, no un motivo para romper la compatibilidad o empeorar una expresión clara. El código existente puede tener una convención local estable. Si se modifica una función, es razonable seguir la convención del módulo que la contiene, salvo que el equipo haya acordado migrar el módulo. Mezclar cambios de formato a gran escala con una corrección funcional genera más ruido durante la revisión. Separe los cambios que solo afectan al formato en confirmaciones independientes o limite las diferencias para que quien revisa pueda ver las líneas que afectan al comportamiento.

| Decisión | Convención útil | Pregunta para la revisión |
|---|---|---|
| Nombre de variable | Incluya el significado del dominio o las unidades | ¿Podría otro ingeniero distinguir este valor de los valores cercanos? |
| Estructura de la función | Una operación coherente con entradas explícitas | ¿Se pueden prever el resultado y los efectos secundarios? |
| Disposición | Sangría y agrupación uniformes | ¿Está claro a simple vista a qué rama pertenece cada instrucción? |
| Comentario | Explique por qué existe una restricción | ¿Seguirá siendo cierto después de la próxima edición? |
| Estilo existente | Siga la guía documentada del proyecto | ¿Es necesario cambiar las convenciones para esta tarea? |

## Cómo funciona en la práctica

Quien revisa empieza con una prueba que registra el comportamiento actual de las liquidaciones y luego pide al autor que explicite las unidades del importe y aísle el paso de análisis sintáctico. El ejemplo utiliza únicamente funciones de la biblioteca estándar de Python 3. Trata las entradas con formato incorrecto como errores que deben notificarse, en lugar de convertirlas silenciosamente en cero.

```python
from decimal import Decimal, InvalidOperation


def parse_amount_cents(raw_amount: str) -> int:
    """Convert a decimal amount string to an integer number of cents."""
    try:
        amount = Decimal(raw_amount)
    except InvalidOperation as error:
        raise ValueError(f"Invalid settlement amount: {raw_amount!r}") from error

    cents = amount * 100
    if cents != cents.to_integral_value():
        raise ValueError(f"Amount has fractions of a cent: {raw_amount!r}")
    return int(cents)


def summarize_settlement(rows: list[dict[str, str]]) -> int:
    """Return the total amount in cents for valid settlement rows."""
    total_cents = 0
    for row in rows:
        total_cents += parse_amount_cents(row["amount"])
    return total_cents
```

Ahora, quien revisa puede ver las unidades en el nombre de la función y en la variable local. `parse_amount_cents` tiene una sola responsabilidad de conversión. Rechaza la sintaxis decimal no válida y los valores que no pueden representarse en centavos enteros. `summarize_settlement` gestiona la agregación y delega la conversión. El código todavía necesita pruebas para las claves faltantes, los importes negativos y las reglas de negocio sobre el redondeo. Una función legible no demuestra que la política sea correcta.

El equipo ejecuta sus pruebas antes y después del cambio. Compara los resultados de filas de liquidación representativas, incluido un valor con formato incorrecto, y revisa las diferencias para detectar cambios de comportamiento inesperados. En una base de código más grande, el equipo puede ejecutar un formateador y un analizador estático en la integración continua. Esas herramientas deben usar una configuración incluida en el repositorio para que los valores predeterminados locales de cada desarrollador no determinen la norma del proyecto. Los resultados de las herramientas sirven como evidencia para la revisión, pero no sustituyen la comprensión de la lógica modificada.

El equipo debe registrar las excepciones. Por ejemplo, un formato de archivo externo puede exigir un nombre de campo específico que difiera de las convenciones de nombres de Python. Conserve el contrato externo en el límite y luego conviértalo en nombres internos claros. Evite cambiar el nombre de una función pública sin cuidado si otros módulos la importan. Busque quiénes la utilizan y establezca un plan de compatibilidad cuando la interfaz sea compartida.

:::predict Una refactorización de liquidaciones cambia el nombre `amount` por `amount_cents` y también modifica el redondeo. Las pruebas ahora muestran una diferencia de un céntimo para una fila. ¿Qué acción de revisión separa mejor la evidencia de estilo de la de comportamiento?

**Respuesta:** Trate el cambio de redondeo como un cambio funcional, compárelo con la regla de liquidación aprobada y pruébelo por separado. El nombre más claro no autoriza un cálculo nuevo.
:::

:::warning Errores comunes
- **Cambiar nombres mientras se modifican los cálculos.** Separe el cambio de legibilidad de una regla nueva para las tarifas, de modo que los fallos de las pruebas apunten a una sola causa.
- **Tratar un formateador como un comprobador de corrección.** El formato puede uniformar la disposición, pero no demuestra que los totales sean correctos.
- **Usar nombres imprecisos para las unidades.** Incluya términos como `cents` o `seconds` cuando la distinción afecte a los cálculos.
- **Añadir comentarios que repiten el código.** Documente las restricciones y los motivos de negocio que no puedan deducirse de la expresión.
- **Aplicar una regla de estilo que rompa la compatibilidad.** Conserve las interfaces estables y registre una migración antes de cambiar quiénes las utilizan.
- **Reformatear todo un repositorio en una corrección pequeña.** Mantenga la revisión enfocada o haga el cambio de formato por separado.
:::

:::exam-lens Enfoque del examen
- Explique cómo las convenciones uniformes facilitan la revisión y el mantenimiento del código.
- Distinga una mejora de estilo de un cambio funcional.
- Elija nombres claros y límites de funciones adecuados para un ejemplo de Python.
- Reconozca cuándo las directrices específicas del proyecto o la compatibilidad justifican una excepción.
:::

## Resumen

- Las convenciones de codificación hacen que la intención y el flujo de control sean más fáciles de revisar.
- PEP 8 es una referencia útil, mientras que la guía documentada de un proyecto rige su propio código.
- Los nombres explícitos para las funciones y las unidades reducen errores de interpretación evitables.
- Una refactorización para mejorar la legibilidad debe conservar el comportamiento y contar con pruebas.
- Los resultados de un formateador no demuestran la corrección funcional.

## Fuentes

- [PEP 8, guía de estilo para código Python](https://peps.python.org/pep-0008/), consultado el 2026-12-13. Frase visible: “Este documento ofrece convenciones de codificación para el código Python que conforma la biblioteca estándar”.
- [Documentación de Python sobre `unittest`](https://docs.python.org/3/library/unittest.html), consultada el 2026-12-13. Frase visible: “permite automatizar las pruebas”.
