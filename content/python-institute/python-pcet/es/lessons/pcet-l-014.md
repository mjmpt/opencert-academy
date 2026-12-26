---
id: pcet-l-014
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.4
lang: es
title: Clasifique los hallazgos del análisis estático con evidencia
summary: Investigue cada hallazgo del verificador en relación con el código y las pruebas; luego corrija los riesgos confirmados o documente una
  excepción limitada y justificada.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/ast.html
  title: ast, Abstract syntax trees
  checked: '2026-12-13'
  expect:
  - The ast module helps Python applications to process trees of the Python abstract syntax grammar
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
Un equipo municipal de datos ejecuta un verificador estático en un trabajo de importación de Python 3 antes de cada lanzamiento mensual. El informe contiene un nombre probablemente indefinido, una advertencia sobre una importación sin usar y varios avisos de estilo. La persona responsable del lanzamiento debe corregir el defecto real, evaluar los hallazgos de menor riesgo y demostrar que los cambios no alteraron el procesamiento de archivos.
:::

## Lo que necesita saber

### El análisis estático examina el código sin ejecutar la ruta objetivo

El análisis estático inspecciona el código fuente o artefactos relacionados para identificar patrones sospechosos. Puede detectar problemas de sintaxis, algunos nombres indefinidos, importaciones sin usar, formato incoherente y otros problemas definidos por reglas antes de que una ejecución concreta los encuentre. Una herramienta puede analizar el código fuente en un árbol de sintaxis abstracta, inspeccionar tokens o aplicar comprobaciones semánticas adicionales. Los hallazgos exactos dependen de la herramienta, la versión, la configuración y el contexto disponible del proyecto.

Un hallazgo estático es evidencia que debe investigarse, no un diagnóstico automático. El verificador puede informar de un defecto real, un riesgo de mantenimiento, una infracción de las políticas del proyecto o un falso positivo. La gravedad de un hallazgo expresa la clasificación de la herramienta. No mide el impacto empresarial para el equipo. Un nombre posiblemente indefinido en una ruta de importación de producción puede ser urgente; una advertencia sobre la longitud de línea en un artefacto de prueba generado puede tener baja prioridad o estar excluida explícitamente por las políticas.

El análisis estático también tiene limitaciones. No ejecuta todas las ramas con entradas representativas y no puede demostrar que un resultado coincida con la intención de la persona usuaria. Las pruebas dinámicas ejercitan el comportamiento en tiempo de ejecución. La revisión y el análisis de requisitos determinan si ese comportamiento es correcto. Combinar estos métodos aporta más evidencia que tratar un solo informe como una evaluación completa de calidad.

### Lea un informe como una afirmación asociada a una ubicación

Empiece por identificar el archivo exacto, la línea, el identificador de la regla, el mensaje y la versión de la herramienta. Lea la función circundante y rastree el nombre o la expresión señalados. Pregúntese qué condición detecta la regla. Después, considere el contexto de la aplicación: ¿se ejecuta este código, se genera, es específico de una plataforma o está condicionado por una interfaz externa? Reproduzca el caso relevante más pequeño cuando el mensaje sea ambiguo.

Un registro útil de clasificación recoge el hallazgo, el impacto, la decisión y el seguimiento. Corrija los defectos confirmados en su origen. Si el verificador no puede interpretar un patrón intencional, documente una supresión limitada con el motivo y un enlace al problema. Evite desactivar una regla globalmente para silenciar un falso positivo local. Una supresión amplia oculta futuros hallazgos en archivos no relacionados y reduce la utilidad del verificador.

### Priorice según el riesgo y el alcance

Priorice los hallazgos según su probabilidad, impacto, exposición y costo de corrección. Un posible fallo en cada archivo es más urgente que una importación sin usar en un script administrativo que rara vez se ejecuta. Una ruta sensible a la seguridad merece una revisión cuidadosa aunque el verificador le asigne una gravedad moderada. Use las políticas del proyecto para las categorías que bloquean lanzamientos y aplique el criterio de ingeniería a los resultados restantes.

Los hallazgos repetidos pueden revelar una causa común. Si muchas funciones duplican una conversión frágil, una función auxiliar compartida puede reducir el riesgo. Sin embargo, las correcciones masivas también pueden introducir regresiones amplias. Agrupe los hallazgos relacionados, estime el alcance del impacto y realice los cambios en unidades fáciles de revisar. Evite alterar comportamientos no relacionados solo porque el informe del verificador apareció durante la misma ejecución.

### Verifique la corrección con la evidencia adecuada

Después de cambiar el código, vuelva a ejecutar la misma configuración del verificador y confirme que el hallazgo se resolvió por el motivo previsto. Una advertencia puede desaparecer porque se corrigió el código, porque se desactivó su regla o porque se excluyó el archivo. Examine los cambios de configuración con el mismo cuidado que los cambios del código fuente. Ejecute pruebas unitarias para el comportamiento modificado y añada una prueba específica cuando el defecto no estuviera cubierto anteriormente.

Para las transformaciones de datos, compare entradas y salidas representativas. Para el manejo de errores, pruebe tanto los casos exitosos como los fallidos. Para un problema específico de una rama, cree entradas que lleguen a esa rama. Un informe estático limpio significa que las reglas habilitadas no encontraron problemas notificables con la configuración actual. No certifica todo el comportamiento, las dependencias, las propiedades de seguridad ni los requisitos.

| Tipo de hallazgo | Primera investigación | Verificación útil |
|---|---|---|
| Nombre indefinido o mal escrito | Rastree el ámbito y las ramas condicionales | Ejecute pruebas específicas e importe el módulo |
| Importación sin usar | Compruebe si el registro dinámico depende de ella | Elimínela y ejecute las pruebas que cubren el registro |
| Manejo de excepciones arriesgado | Inspeccione las excepciones y la ruta de recuperación | Pruebe los fallos esperados e inesperados |
| Advertencia de estilo o complejidad | Compare con las normas locales y evalúe la legibilidad | Revise la diferencia y ejecute las comprobaciones configuradas |
| Falso positivo | Confirme que el verificador no puede modelar el patrón válido | Añada una supresión limitada y documentada |

## Cómo funciona en la práctica

El verificador informa de que `row_count` puede estar indefinido cuando el archivo de entrada está vacío. La persona autora inspecciona la rama y confirma que el valor solo se asigna dentro del bucle. La corrección adecuada inicializa el contador antes de la iteración. El equipo puede escribir entonces una prueba unitaria para un archivo vacío y otro no vacío.

```python
from pathlib import Path


def count_records(path: Path) -> int:
    """Count non-empty records in a UTF-8 text file."""
    row_count = 0
    with path.open(encoding="utf-8") as source_file:
        for line in source_file:
            if line.strip():
                row_count += 1
    return row_count
```

El código usa un administrador de contexto para que el archivo se cierre cuando termina el procesamiento o se produce una excepción. Inicializar el contador hace explícita la ruta del archivo vacío. La función devuelve cero cuando el archivo está vacío, una decisión de política que debe coincidir con el contrato de importación. Si, en cambio, un archivo vacío debe rechazarse, ese requisito debe expresarse mediante una regla de validación deliberada y una prueba.

Una prueba específica de Python 3 puede comprobar tanto los casos normales como los límite con `unittest`:

```python
import tempfile
import unittest
from pathlib import Path


class CountRecordsTests(unittest.TestCase):
    def test_counts_non_empty_lines(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "records.txt"
            path.write_text("A\n\nB\n", encoding="utf-8")
            self.assertEqual(count_records(path), 2)

    def test_empty_file_has_zero_records(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "records.txt"
            path.write_text("", encoding="utf-8")
            self.assertEqual(count_records(path), 0)
```

El equipo comprueba que las pruebas fallen con la implementación defectuosa y pasen después de la corrección. Vuelve a ejecutar el verificador con la configuración habitual del repositorio, no con un comando improvisado que omita las reglas del proyecto. Examina cualquier salida nueva además del mensaje resuelto. Si la corrección introduce una supresión amplia o cambia las exclusiones, el informe por sí solo ocultaría ese hecho.

Para el aviso de estilo restante, la persona autora consulta las normas del repositorio y ajusta la disposición local de las líneas si mejora la legibilidad. Si el código se genera o una interfaz externa impone la estructura, el equipo registra una excepción limitada. La advertencia sobre una importación solo se resuelve después de verificar que ningún mecanismo de registro admitido depende del efecto secundario de la importación. Un hallazgo que parece trivial aun así puede ser importante cuando el orden de importación inicializa complementos.

El registro de revisión debe identificar qué cambió y por qué, el comando del verificador o el trabajo de CI, las pruebas ejecutadas y cualquier excepción aceptada. No afirme que un verificador estático demostró que el trabajo es correcto. Describa la evidencia más acotada: se corrigió una ruta sospechosa, pasaron los casos pertinentes con archivos vacíos y con datos, y las comprobaciones estáticas configuradas terminaron sin ese hallazgo.

:::predict La advertencia del verificador sobre `row_count` desaparece después de que el equipo excluye `billing/parser.py` del análisis, mientras la prueba de archivo vacío sigue fallando. ¿Se corrigió el defecto?

**Respuesta:** No. La configuración ocultó el hallazgo y persiste el fallo en tiempo de ejecución. Vuelva a incluir el archivo, inicialice el contador antes de la iteración y vuelva a ejecutar el mismo analizador y las pruebas con archivos vacíos y con datos.
:::

```oca-lab
{
  "id": "pcet-l-014-triage-empty-file-warning",
  "type": "branch",
  "title": "Clasifique el hallazgo del analizador para el archivo vacío",
  "prompt": "Use el informe y la evidencia de ejecución para distinguir una corrección del código fuente de una advertencia suprimida.",
  "trademark": "Ejercicio ilustrativo de pruebas de Python basado en la documentación de Python.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El analizador informa que `row_count` podría no estar definido si el archivo no contiene registros. Un desarrollador excluye todo el módulo del analizador y la prueba unitaria del archivo vacío sigue fallando. ¿Cuál es la siguiente acción correcta?",
      "choices": [
        {
          "label": "Vuelva a incluir el módulo en el alcance del analizador, inicialice el contador antes del bucle y vuelva a ejecutar el analizador y las comprobaciones del archivo vacío.",
          "verdict": "best",
          "outcome": "Se corrige la ruta del código fuente y la evidencia estática y de ejecución cubre la condición informada.",
          "explain": "Que el informe desaparezca por una exclusión no resuelve un fallo en tiempo de ejecución.",
          "next": "second"
        },
        {
          "label": "Mantenga la exclusión porque el analizador ahora está limpio.",
          "verdict": "avoid",
          "outcome": "El fallo de la prueba persiste y se ocultan hallazgos futuros del analizador.",
          "explain": "Compruebe si el hallazgo desapareció por una corrección del código o por retirar el archivo del alcance."
        },
        {
          "label": "Suprima la advertencia en todas las líneas del paquete.",
          "verdict": "avoid",
          "outcome": "Una supresión amplia oculta defectos no relacionados y no cambia el comportamiento del archivo vacío.",
          "explain": "Use una supresión limitada y justificada solo ante una limitación confirmada de la herramienta."
        }
      ]
    },
    "second": {
      "prompt": "La función corregida devuelve cero para un archivo vacío y cuenta dos líneas no vacías en un fixture. ¿Qué debe decir la nota de lanzamiento?",
      "choices": [
        {
          "label": "Indique que el trabajo de importación no tiene defectos porque el analizador está limpio.",
          "verdict": "avoid",
          "outcome": "La afirmación excede las reglas habilitadas y los casos de archivo probados.",
          "explain": "Describa la evidencia con precisión y conserve las limitaciones conocidas."
        },
        {
          "label": "Informe solo de que disminuyó el número de advertencias tras cambiar las exclusiones.",
          "verdict": "avoid",
          "outcome": "El recuento no demuestra una corrección del código fuente y oculta el cambio de configuración.",
          "explain": "Registre por separado los cambios del código fuente y de la configuración."
        },
        {
          "label": "Indique que se corrigió la ruta informada, que el mismo analizador configurado ya no la señala y que ambos casos de archivo pasaron en la revisión candidata.",
          "verdict": "best",
          "outcome": "La nota especifica el alcance y la evidencia sin afirmar que el análisis estático demuestre todo el comportamiento.",
          "explain": "Vincule la afirmación con el hallazgo exacto, la comprobación configurada, las pruebas y la revisión."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar todos los hallazgos como defectos.** Lea la regla y el código circundante antes de editar.
- **Ignorar la gravedad y el contexto.** Priorice el trabajo según el impacto probable y el alcance de ejecución.
- **Suprimir una regla globalmente por un solo caso.** Limite las excepciones y explique por qué son válidas.
- **Considerar un informe limpio como prueba de corrección.** Añada pruebas en tiempo de ejecución para el comportamiento y los casos límite.
- **Cambiar la configuración del verificador sin revisión.** Examine las reglas y exclusiones como parte del cambio.
- **Corregir muchas advertencias no relacionadas en un solo parche.** Mantenga el conjunto de cambios lo bastante pequeño para evaluar las regresiones.
:::

:::exam-lens Enfoque del examen
- Explique qué puede identificar el análisis estático antes de ejecutar el código.
- Interprete un hallazgo según su regla, ubicación, contexto e impacto probable.
- Decida cuándo corregir, investigar o suprimir de forma limitada un hallazgo.
- Combine las comprobaciones estáticas con pruebas y revisiones para validar un cambio.
:::

## Resumen

- El análisis estático informa de problemas definidos por reglas sin ejercitar todas las rutas de ejecución.
- Los hallazgos requieren clasificación contextual porque pueden ser defectos, riesgos o falsos positivos.
- Corrija los problemas confirmados en su origen y limite las supresiones justificadas.
- Vuelva a ejecutar el analizador configurado y pruebe el comportamiento afectado por el cambio.
- Un informe limpio describe las comprobaciones habilitadas, no demuestra la corrección general.

## Fuentes

- [Documentación de Python `ast`](https://docs.python.org/3/library/ast.html), consultada el 2026-12-13. Frase visible: “El módulo `ast` ayuda a las aplicaciones de Python a procesar árboles de la gramática de sintaxis abstracta”.
- [Documentación de Python `unittest`](https://docs.python.org/3/library/unittest.html), consultada el 2026-12-13. Frase visible: “Un caso de prueba es la unidad individual de prueba”.
- [Documentación de Python `warnings`](https://docs.python.org/3/library/warnings.html), consultada el 2026-12-13. Frase visible: “El filtro de advertencias controla si las advertencias se ignoran, se muestran o se convierten en errores”.
