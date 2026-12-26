---
id: pcet-l-011
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.1
lang: es
title: Revisar el código fuente de Python antes de ejecutarlo
summary: Use una revisión estructurada y la inspección de sintaxis para encontrar defectos antes de que se ejecute un programa, y reconozca lo
  que las comprobaciones estáticas no pueden demostrar.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/ast.html
  title: ast module documentation
  checked: '2026-12-13'
  expect:
  - The ast module helps Python applications to process trees
  - An abstract syntax tree can be compiled into a Python code object
- url: https://docs.python.org/3/library/compileall.html
  title: compileall module documentation
  checked: '2026-12-13'
  expect:
  - This module provides some utility functions
  - Positional arguments are files to compile or directories
- url: https://peps.python.org/pep-0008/
  title: PEP 8 style guide
  checked: '2026-12-13'
  expect:
  - A Foolish Consistency is the Hobgoblin of Little Minds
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
Un pequeño equipo de facturación está preparando un cambio en Python que analiza una exportación nocturna. La solicitud de incorporación de cambios modifica varias condiciones y añade una función auxiliar, pero el entorno de pruebas habitual no está disponible temporalmente. El revisor quiere detectar errores de sintaxis, construcciones riesgosas y flujos de control poco claros antes de la ejecución, y dejar constancia de los riesgos que aún requieren pruebas en tiempo de ejecución.
:::

## Lo que necesita saber

### La revisión estática responde preguntas específicas

Las pruebas estáticas examinan un producto de trabajo sin ejecutar el programa. Un compañero puede leer un diff, compararlo con una tarea, inspeccionar nombres y ramas, y preguntar si cada ruta gestiona las entradas indicadas. Un analizador de sintaxis o un linter pueden automatizar partes de esa inspección. Estos métodos son útiles en las primeras etapas porque no necesitan una base de datos, credenciales ni datos similares a los de producción. Tampoco demuestran que un programa devuelva resultados correctos para valores reales.

Para un analizador de facturación, defina el objetivo de la revisión antes de examinar el estilo. La tarea podría requerir rechazar la falta de un identificador de cuenta, conservar los ceros iniciales en los números de factura e informar los importes mal formados. El revisor puede vincular cada requisito con una rama e identificar un caso ausente. Esta revisión es más útil que recorrer cada línea en busca de preferencias personales. Formule hallazgos que permitan actuar: indique la línea o el comportamiento, describa el riesgo y sugiera una comprobación que pueda confirmar la corrección.

### Árboles de sintaxis e inspección del código fuente

El módulo `ast` de Python analiza el código fuente y lo convierte en un árbol de sintaxis abstracta. El árbol representa la estructura del lenguaje, como definiciones de funciones, llamadas, comparaciones y ramas. Un revisor puede usarlo para inspeccionar el código de forma estructurada sin ejecutar el código fuente. Por ejemplo, una comprobación de políticas sencilla podría señalar llamadas a `eval` o garantizar que un módulo contenga una función con un nombre obligatorio. El AST describe la sintaxis, no el resultado de ejecutar el código. No indica si un valor devuelto por una base de datos es confiable ni si una condición coincide con la regla de negocio.

`ast.parse` puede fallar cuando el código fuente no es sintácticamente válido. Un análisis correcto solo significa que el texto se ajusta a la gramática que entiende ese intérprete de Python. No puede confirmar que las importaciones estén disponibles, que los nombres estén definidos en todas las rutas de ejecución ni que una solicitud tenga el significado previsto. La gramática también puede cambiar entre versiones de Python, así que ejecute las comprobaciones con las mismas versiones compatibles del intérprete que usa la aplicación.

### Comprobaciones de compilación y estilo

`python -m compileall` compila de forma recursiva los archivos de código fuente de Python en los directorios especificados de manera predeterminada. Puede identificar errores de sintaxis en un paquete sin importar ni ejecutar la lógica de la aplicación. Es una comprobación rápida útil después de una edición amplia. Un resultado correcto no significa que las pruebas se hayan superado. La compilación no ejecuta el flujo de control habitual, no llama a servicios externos ni valida los datos de salida.

Las pautas de estilo tienen otro propósito. PEP 8 recomienda convenciones que facilitan la lectura del código en equipo. Una sangría uniforme y nombres claros ayudan al revisor a detectar una rama inesperada. Cumplir con el estilo no garantiza la corrección: una función bien formateada aún puede calcular mal el impuesto, y una excepción local justificada puede ser más clara que el cumplimiento mecánico. Acuerde las opciones de formato y lint del proyecto para que los revisores se centren en diferencias importantes en lugar de repetir comentarios subjetivos.

### Las revisiones necesitan pruebas y límites claros

Un registro de revisión útil separa los hechos observados de las suposiciones. Anote los casos de entrada considerados, las herramientas estáticas ejecutadas, sus versiones y las advertencias pendientes. Si el código llama a una API de pagos, la inspección estática puede confirmar que existe una rama de excepción, pero solo una prueba controlada en tiempo de ejecución puede determinar cómo se comporta el cliente cuando se agota el tiempo de espera. Del mismo modo, una revisión puede detectar una credencial de prueba codificada directamente, pero no puede demostrar que nunca se haya expuesto un secreto activo.

Las herramientas estáticas pueden generar falsos positivos y pasar por alto defectos. Una advertencia es una señal para inspeccionar el contexto, no un veredicto automático. Si suprime un hallazgo, incluya un motivo que los futuros responsables del mantenimiento puedan volver a evaluar. La lectura independiente del revisor también importa porque las comprobaciones automatizadas solo codifican los patrones para los que se configuraron.

| Método | Qué examina | Pruebas útiles | Qué no puede determinar por sí solo |
|---|---|---|---|
| Revisión entre compañeros | Diff, requisitos y rutas probables | Justificación y casos pasados por alto | Comportamiento real en tiempo de ejecución |
| Inspección del AST | Estructura analizada del lenguaje | Presencia de patrones de sintaxis seleccionados | Significado de negocio o corrección de los resultados |
| `compileall` | Compilación del código fuente | Validez de sintaxis en todos los archivos | Importaciones correctas o resultados correctos |
| Comprobador de estilo | Convenciones configuradas | Legibilidad y patrones sospechosos seleccionados | Cumplimiento de la tarea |

## Cómo funciona en la práctica

Suponga que `billing.py` debe rechazar un código de cliente ausente y conservar como texto un identificador de factura. Primero, inspeccione el cambio en relación con esos requisitos. Luego, compile el paquete y analice un archivo seleccionado para inspeccionar una propiedad estructural. Los siguientes comandos se ejecutan con Python 3 y no escriben datos de la aplicación:

```sh
python3 -m compileall -q billing
python3 - <<'PY'
import ast
from pathlib import Path

source = Path("billing/parser.py").read_text(encoding="utf-8")
tree = ast.parse(source, filename="billing/parser.py")
functions = {
    node.name
    for node in ast.walk(tree)
    if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef))
}
if "parse_invoice" not in functions:
    raise SystemExit("required parser function is missing")
print("source parses and required function exists")
PY
```

Esta comprobación es deliberadamente limitada. Verifica el análisis sintáctico y la presencia de una definición de función. No demuestra que `parse_invoice` valide los códigos de cliente. El revisor debe leer la función y preguntarse qué sucede con `None`, una cadena vacía, espacios en blanco y un valor que comienza con cero. Luego, cuando el entorno de pruebas esté disponible, añada o ejecute pruebas dinámicas para los resultados esperados.

Para revisar código, empiece por el cambio de comportamiento más pequeño. Siga una entrada habitual, un valor límite y una entrada no válida a través de las nuevas ramas. Compruebe si un `except Exception` general oculta un error útil o si una conversión transforma un identificador en un entero. Busque quién llama a la función en el módulo circundante antes de cambiar su contrato. Revise el diff, no solo el archivo final, porque eliminar una validación puede ser tan importante como añadir código.

Una nota de revisión útil podría decir: «El código convierte `invoice_id` a `int`, lo que elimina los ceros iniciales. Mantenga el identificador como texto y añada un caso para `00042`». Esa observación identifica un riesgo concreto y una comprobación observable. Evite comentarios vagos como «esto parece incorrecto». Si un linter señala una advertencia no relacionada, determine si revela una regla del proyecto o simplemente una preferencia configurada. Corrija el problema o documente una supresión limitada con su motivo.

Cuando se corrige un hallazgo, vuelva a ejecutar la misma comprobación estática y revise el nuevo diff. Una línea modificada puede introducir otro problema de sintaxis o mantenimiento. Conserve la salida del comando o el resultado de CI junto con el registro de revisión, pero no describa una comprobación estática satisfactoria como una validación completa. El cambio final aún requiere pruebas dinámicas de comportamiento, incluido el límite del servicio cuando sea seguro usar un sistema de pruebas controlado.

:::predict Una comprobación del código fuente analiza `billing/parser.py` y encuentra `parse_invoice`, pero la revisión muestra que el código convierte el ID de factura `00042` a entero. ¿Una comprobación AST correcta demuestra que se cumple el requisito del identificador?

**Respuesta:** No. La comprobación AST demuestra sintaxis y presencia de la función. La revisión debe señalar la pérdida de ceros iniciales y solicitar un caso de ejecución que conserve `00042` como texto.
:::

:::warning Errores habituales
- **Tratar un análisis sintáctico correcto como prueba de corrección.** El análisis sintáctico comprueba la gramática. Pruebe el comportamiento con entradas representativas.
- **Revisar el estilo antes que los requisitos.** Empiece por la tarea y los resultados observables; después, comente la legibilidad.
- **Suponer que las comprobaciones de compilación importan todas las dependencias.** La compilación no ejecuta las rutas habituales de inicialización de módulos.
- **Ignorar la versión del intérprete.** Use las versiones compatibles de Python porque la sintaxis y los detalles del AST pueden variar.
- **Aceptar cada advertencia de una herramienta como un defecto.** Inspeccione el contexto y registre de forma limitada las excepciones justificadas.
- **Hacer comentarios de revisión vagos.** Indique el riesgo y la entrada o comprobación que lo demuestra.
:::

:::exam-lens Enfoque del examen
- Distinga la revisión y el análisis estáticos de las pruebas basadas en la ejecución.
- Explique qué pueden revelar el análisis de sintaxis y la compilación de código de bytes.
- Identifique los límites de los hallazgos automatizados y del cumplimiento del estilo.
- Use requisitos y clases concretas de entradas para orientar una revisión del código fuente.
:::

## Resumen

- Las técnicas estáticas inspeccionan el código fuente o los artefactos sin ejecutar el comportamiento objetivo.
- El análisis del AST expone la estructura del código, pero no la corrección de negocio.
- `compileall` comprueba si los archivos de código fuente pueden compilarse con el intérprete seleccionado.
- La revisión entre compañeros debe vincular los requisitos con las ramas y documentar los riesgos sin resolver.
- Las pruebas dinámicas siguen siendo necesarias para observar comportamientos que las comprobaciones estáticas no pueden detectar.
