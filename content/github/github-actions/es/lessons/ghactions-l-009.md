---
id: ghactions-l-009
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-9
lang: es
title: Edición de flujos de trabajo con herramientas conscientes del esquema
summary: Use la autocompletación del editor y la validación de YAML para detectar errores en la estructura del flujo de trabajo antes de enviar
  cambios.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow
  expect:
  - workflow editor
  - GitHub Marketplace sidebar
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  expect:
  - workflow syntax
  - A workflow is a configurable automated process made up of one or more jobs
  checked: '2026-12-13'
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
Una empresa de software médico ha trasladado su flujo de publicación a `.github/workflows/release.yml`. Un desarrollador añade un paso de implementación, pero una clave mal escrita y un bloque `with` anidado incorrectamente hacen que la configuración prevista se ignore o se rechace. El ingeniero de plataforma necesita un proceso de revisión que detecte errores estructurales antes de ejecutar una publicación y que también compruebe el comportamiento en GitHub.
:::

## Lo que necesita saber

### Los archivos de flujo de trabajo tienen una estructura definida

GitHub Actions lee los archivos de flujo de trabajo YAML desde `.github/workflows`. La sintaxis del flujo de trabajo define las claves de nivel superior aceptadas, las definiciones de eventos, los trabajos, los ejecutores, los pasos, las condiciones, los permisos y las entradas de las acciones. El análisis de YAML solo demuestra que la sangría y la sintaxis de escalares forman un documento YAML. No demuestra que `on` sea un desencadenador admitido, que `runs-on` corresponda a un trabajo o que una acción acepte una entrada determinada.

Considere la validación como un conjunto de capas. Un analizador de YAML detecta YAML mal formado. Un editor consciente del esquema puede ofrecer autocompletados y señalar claves que no se ajustan al esquema del flujo de trabajo. El editor de flujos de trabajo de GitHub añade funciones prácticas adaptadas al producto, incluida la búsqueda de acciones en la barra lateral de Marketplace. GitHub valida después un flujo de trabajo al procesar el repositorio. Una comprobación correcta en el editor ofrece comentarios útiles, pero no demuestra que el trabajo se ejecutará correctamente con permisos, secretos, software del ejecutor o cargas útiles de eventos reales.

### Use las sugerencias del editor como guía, no como autoridad

En la interfaz web de GitHub, al abrir un archivo de flujo de trabajo para editarlo, se muestran funciones de edición de flujos de trabajo. La barra lateral de Marketplace permite al autor buscar acciones y consultar la sintaxis de instalación. El listado de acciones y sus metadatos describen las entradas y salidas. Un paso de acción sugerido es un punto de partida: compruebe el repositorio, el responsable de mantenimiento, la referencia de publicación, los permisos y las entradas requeridas antes de adoptarlo.

Un editor local puede ofrecer compatibilidad con el lenguaje YAML y autocompletado del esquema de flujos de trabajo cuando se configura para GitHub Actions. El esquema ayuda a identificar errores estructurales comunes y sugiere claves válidas. El autocompletado puede depender del contexto. Por ejemplo, `permissions` en el ámbito del flujo de trabajo tiene un alcance distinto al de los permisos de un solo trabajo. Una descripción emergente puede describir la estructura de una entrada, pero no puede determinar si la acción es confiable ni si la versión seleccionada es segura.

### Distinga la validez sintáctica de la corrección operativa

Un flujo de trabajo puede ser válido y aun así no ser adecuado para el ticket. `pull_request` puede ejecutarse ante un conjunto de cambios distinto al de `push`. Un paso puede usar una acción válida, pero solicitar un permiso de token innecesario. Una expresión puede hacer referencia a un contexto que no está disponible para ese evento. Un trabajo puede completarse en un ejecutor hospedado y fallar en uno autohospedado con otro software. Después de la validación estructural, revise el evento previsto, la identidad de ejecución, los permisos, el ejecutor, las referencias a acciones y el flujo de datos.

Use los registros de ejecución para averiguar lo que las sugerencias estáticas no pueden determinar. Confirme qué archivo de flujo de trabajo se ejecutó, qué evento lo desencadenó, qué trabajos se omitieron y qué paso falló. Si hay un error de sintaxis, vuelva a la anotación del archivo o al mensaje de validación y compare la anidación afectada con la referencia de sintaxis del flujo de trabajo. No repare un flujo de trabajo válido añadiendo claves de un documento YAML no relacionado o de un archivo de metadatos de acción.

### Comparación de fuentes de validación

| Herramienta o fuente | Comentarios útiles | Lo que no puede determinar por sí sola |
|---|---|---|
| Analizador de YAML | Gramática y sangría de YAML | Claves específicas de GitHub o comportamiento en tiempo de ejecución |
| Editor consciente del esquema | Claves y autocompletados con la estructura de un flujo de trabajo | Confiabilidad de la acción, disponibilidad de secretos o éxito en tiempo de ejecución |
| Editor de flujos de trabajo de GitHub | Edición del repositorio y búsqueda en Marketplace | Que las acciones sugeridas cumplan la política de seguridad local |
| Ejecución de GitHub | Evento, ejecutor, permisos y resultados reales de los pasos | Que el flujo de trabajo esté bien diseñado para eventos futuros |

## Cómo funciona en la práctica

Un ingeniero de publicación empieza con un flujo de trabajo pequeño y valida la anidación antes de confirmar los cambios. `permissions` se limita deliberadamente al trabajo que publica un paquete. El editor puede sugerir claves después de que el autor escriba `jobs`, `steps` o `uses`; la página oficial de sintaxis sigue siendo la fuente del comportamiento exacto.

```yaml
name: Package
on:
  workflow_dispatch:
jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - name: Check out source
        uses: actions/checkout@v6
      - name: Build package
        run: ./scripts/build.sh
```

El autor comprueba que cada paso esté dentro del trabajo, que el ejecutor esté asignado al trabajo y que el desencadenador sea intencional. En el editor de GitHub, puede explorar una acción y consultar su sintaxis de instalación. Si selecciona una acción, verifica las entradas `with` aceptadas en sus metadatos o documentación, en lugar de suponer que una opción de autocompletado equivale a una revisión de seguridad.

En la revisión de la solicitud de incorporación de cambios, se pregunta si `workflow_dispatch` es la condición correcta para la publicación, si se necesita la aprobación de una persona o un entorno protegido y si `contents: read` es suficiente para los pasos mostrados. Después de la fusión, el operador inicia una ejecución controlada y comprueba el resumen y los registros de ejecución. Una anotación de validación en rojo señala un problema en el archivo; un paso fallido señala un problema de ejecución. Esta distinción evita que el equipo pruebe cambios aleatorios de sangría cuando el problema real es un permiso faltante o un secreto no disponible.

Si aparece una advertencia del editor, primero identifique su origen. Un diagnóstico de YAML se refiere a la estructura de YAML. Un diagnóstico del esquema se refiere a la estructura de una clave o un valor. Un mensaje de validación de GitHub puede reflejar las reglas actuales de GitHub para los flujos de trabajo. Un linter puede aplicar convenciones locales que van más allá de los requisitos mínimos de GitHub. Registre en el repositorio qué comprobaciones son obligatorias para que los colaboradores no consideren la extensión opcional de un editor como el único control.

### Secuencia práctica de revisión

Para cada cambio, compare los comentarios del editor con la ubicación en el archivo y el comportamiento previsto. Si aparece un diagnóstico bajo un trabajo, compruebe las claves del trabajo y su sangría antes de cambiar expresiones. Si el editor ofrece un valor, confirme que sea válido para esa clave exacta. Una etiqueta de ejecutor, un nombre de evento, una referencia a una acción y una entrada de acción son tipos distintos de valores, aunque todos aparezcan como escalares YAML.

Mantenga la solicitud de incorporación de cambios lo bastante pequeña para facilitar su revisión. Un cambio en un flujo de trabajo debe identificar su evento, sus trabajos, sus permisos y cualquier acción nueva que incorpore. Así, los revisores pueden comparar la estructura del esquema con el efecto en la seguridad. Por ejemplo, añadir una acción de implementación puede requerir un entorno y un permiso de token, mientras que cambiar un comando de prueba quizá no requiera ninguno. El editor no puede determinar si ese permiso es adecuado para el proceso de implementación del repositorio.

Cuando GitHub muestre una anotación, anote la ruta del archivo y la línea antes de editar. Compruebe si hay desviaciones de sangría provocadas al mover un paso o un trabajo completo. Después, inspeccione las claves adyacentes: YAML puede analizar un bloque mal ubicado e interpretarlo como una asignación distinta de la prevista. Vuelva a abrir el diff después de corregirlo. La revisión final debe evaluar la estructura resultante, no limitarse a confirmar que desapareció el mensaje de error.

Para mantener la coherencia del equipo, documente las comprobaciones obligatorias en la guía de contribución. Un repositorio puede ejecutar un linter o un validador de flujos de trabajo en integración continua, mientras los autores usan el autocompletado del editor durante la redacción. Estas comprobaciones se complementan. El resultado de la integración continua ofrece a los revisores evidencia reproducible de la revisión enviada, y el editor acorta el ciclo de comentarios mientras el autor escribe. Ninguna de las dos elimina la necesidad de inspeccionar los resultados reales de la ejecución después de un cambio que afecte al comportamiento en tiempo de ejecución.

:::predict Evidencia: el parser YAML acepta un workflow, pero el editor marca `with` con la misma indentación que `uses`; el historial no muestra ningún intento nuevo. ¿Qué comprobación debe guiar la primera corrección y qué evidencia se necesita para diagnosticar el comportamiento del runner?
Respuesta: Usa el schema del workflow o la validación de GitHub para corregir el anidamiento de la entrada de la action. No hay comportamiento del runner que inspeccionar hasta que empiece una ejecución; después utiliza sus logs de event, job y step.
:::

```oca-lab
{
  "id": "ghactions-l-009-editor-validation",
  "type": "branch",
  "title": "Separar la estructura del workflow del comportamiento de ejecución",
  "prompt": "Un cambio sintético de release tiene un parseo YAML correcto, pero un diagnóstico del editor relacionado con la forma del workflow. Sigue la evidencia antes de modificarlo.",
  "trademark": "Ejercicio ilustrativo de GitHub Actions con evidencia sintética de un equipo.",
  "start": "diagnostic",
  "nodes": {
    "diagnostic": {
      "prompt": "El diagnóstico señala que `with` está junto a `uses` en vez de anidado bajo el step. No hay una ejecución registrada para esta revisión. ¿Qué debe inspeccionar primero quien revisa?",
      "choices": [
        {
          "label": "Inspecciona el schema del workflow y el anidamiento alrededor del step de la action; después compara la estructura corregida con la referencia de sintaxis.",
          "verdict": "best",
          "outcome": "La revisión resuelve el error estructural específico del producto antes de esperar un log del runner.",
          "explain": "Un parseo YAML no valida las claves del workflow de GitHub ni su ubicación.",
          "next": "run-evidence"
        },
        {
          "label": "Cambia la etiqueta del runner porque el workflow no tiene un registro de ejecución.",
          "verdict": "avoid",
          "outcome": "El cambio se dirige a la ejecución sin evidencia de que se haya asignado un job.",
          "explain": "La ausencia de una ejecución y el fallo de un step del runner son estados distintos; primero resuelve el diagnóstico de validación del workflow."
        }
      ]
    },
    "run-evidence": {
      "prompt": "Después de corregir el anidamiento, GitHub registra una ejecución y el step de build falla con un mensaje de herramienta ausente. ¿Qué evidencia responde ahora a la cuestión operativa?",
      "choices": [
        {
          "label": "Usa el event de ejecución, el runner seleccionado y el log del step fallido para contrastar el requisito de la herramienta con ese environment.",
          "verdict": "best",
          "outcome": "La investigación pasa de la estructura estática al environment que ejecutó realmente el step.",
          "explain": "Un log de ejecución puede mostrar qué step empezó y qué informó el runner."
        },
        {
          "label": "Sigue editando la indentación YAML hasta que aparezca la herramienta en el runner.",
          "verdict": "avoid",
          "outcome": "Un cambio estructural no demuestra ni instala el software que falta en el runner.",
          "explain": "Una vez iniciada la ejecución, usa la evidencia para distinguir problemas de schema de requisitos de runtime."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Considerar que un análisis de YAML correcto equivale a validar el flujo de trabajo.** Compruebe las claves específicas de GitHub con un esquema de flujos de trabajo o la validación de GitHub.
- **Suponer que el autocompletado demuestra que existe una entrada de acción.** Confirme los metadatos de la acción y la revisión fijada.
- **Copiar la sintaxis de Marketplace sin revisarla.** Inspeccione el repositorio de origen y la política local antes de añadir el paso.
- **Confundir una advertencia del esquema con un error de ejecución.** Use el registro de ejecución para determinar si comenzó la ejecución.
- **Asignar permisos amplios a todo el flujo de trabajo para un solo paso.** Cuando sea posible, establezca el permiso limitado en el ámbito del trabajo.
:::

:::exam-lens Enfoque del examen
- Distinga el análisis de YAML de la validación consciente de los flujos de trabajo.
- Identifique cómo ayudan el editor de flujos de trabajo de GitHub y la barra lateral de Marketplace a crear un flujo de trabajo.
- Use los metadatos y las referencias de sintaxis para confirmar las claves sugeridas y las entradas de acciones.
- Reconozca que la validación estática no prueba el comportamiento del ejecutor ni la disponibilidad de secretos.
:::

## Resumen

- Los archivos de flujo de trabajo de GitHub Actions usan un esquema YAML específico del producto.
- El autocompletado del editor ayuda con la estructura, pero no evalúa la confiabilidad ni los resultados en tiempo de ejecución.
- Use los metadatos de las acciones y las referencias de sintaxis del flujo de trabajo para verificar los detalles.
- Después de la validación, confirme el comportamiento real en el resumen y los registros de ejecución.
