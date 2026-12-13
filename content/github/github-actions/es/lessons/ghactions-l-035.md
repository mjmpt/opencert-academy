---
exam: github-actions
lang: es
id: ghactions-l-035
title: Mantenga el texto de las solicitudes de incorporación de cambios fuera del código de shell generado
summary: Trate los campos de eventos controlados por atacantes como datos, valídelos para la operación prevista y limite lo
  que el flujo de trabajo puede cambiar.
---

## Escenario

Una empresa de software ejecuta una comprobación del título de las solicitudes de incorporación de cambios cada vez que un colaborador abre o edita una solicitud. Una revisión de seguridad descubre que el título se inserta directamente en un comando de Bash, por lo que una puntuación manipulada podría alterar el comando que ejecuta el ejecutor. El equipo necesita que la comprobación examine el título tratándolo como dato, y el flujo de trabajo no debe tener permisos de escritura que no estén relacionados.

## Lo que necesita saber

### Dónde se produce la inyección

Una expresión de flujo de trabajo como `${{ github.event.pull_request.title }}` se evalúa antes de que el ejecutor inicie el shell. Si su resultado se inserta en el texto de un script `run`, el shell analiza el texto resultante como sintaxis de programa. Por tanto, un título que contenga comillas, separadores de comandos, sustituciones o saltos de línea puede cambiar la estructura del script. El problema no es que los títulos de las solicitudes de incorporación de cambios sean ejecutables por naturaleza. El peligro consiste en colocar texto no confiable en una posición donde un analizador lo trata como código fuente.

La misma preocupación se aplica a los nombres de ramas, los títulos de incidencias, los mensajes de confirmación, las etiquetas y otros campos de eventos que un colaborador puede controlar. Un valor que parece inofensivo en ejecuciones normales puede manipularse deliberadamente. La ocultación de datos en los registros no evita la inyección de comandos, y citar una expresión dentro de un comando de shell es una defensa frágil, porque la expansión de expresiones ocurre antes del análisis del shell. Evite construir un comando a partir de texto de eventos no confiable.

### Pase los datos por separado

El patrón recomendado por GitHub para los scripts en línea consiste en colocar la expresión en una variable de entorno y hacer referencia a esa variable desde el script. De este modo, el programa del shell permanece fijo en el archivo del flujo de trabajo. El valor del evento se proporciona a través del entorno del proceso, en lugar de usarse para generar código fuente de shell. Cuando use la variable en Bash, escríbala entre comillas para que los espacios en blanco y los caracteres comodín permanezcan en un solo argumento cuando un comando espere uno.

Las variables de entorno evitan esta vía específica de generación de código fuente, pero no hacen que cualquier uso sea seguro. Una herramienta invocada puede interpretar sus argumentos como una expresión regular, una consulta, una ruta de archivo u otro lenguaje. Valide el valor para la operación exacta. Por ejemplo, si la política acepta títulos de hasta 100 caracteres y exige un prefijo de incidencia, aplique esas reglas antes de usar el título. No elimine la puntuación indiscriminadamente si esta es contenido válido. La validación debe codificar el formato aceptado, no una idea imprecisa de saneamiento de entradas.

Una acción que recibe el valor como entrada también puede mantenerlo separado de la generación de código de shell. GitHub documenta un patrón basado en acciones para procesar un valor de contexto como argumento. Tanto si usa una acción como un script en línea, revise cómo el programa receptor maneja el argumento y si lo escribe en los registros.

### Limite los permisos

El riesgo de inyección y los permisos del token interactúan. Si una comprobación solo lee archivos de origen, no debe recibir permiso para escribir contenido en el repositorio, publicar paquetes ni administrar incidencias. Establezca un mapa `permissions` restrictivo para el flujo de trabajo o el trabajo. Cuando se especifica algún permiso, los permisos omitidos del mapa se establecen en `none`; enumere los permisos específicos que necesita el trabajo. Una comprobación de títulos de solo lectura puede usar `contents: read` o una combinación más limitada que se ajuste a su tarea. Un trabajo separado que publique un estado o un comentario puede recibir únicamente el permiso de escritura correspondiente.

Considere también qué código ejecuta el evento. Las solicitudes de incorporación de cambios desde bifurcaciones y los flujos de trabajo con activadores privilegiados requieren una separación cuidadosa, porque las cargas útiles de los eventos y el código extraído pueden ser no confiables. Un patrón de script más seguro no hace, por sí solo, que sea seguro ejecutar un flujo de trabajo privilegiado sobre código controlado por un atacante. No exponga secretos de implementación a un validador de títulos.

## Cómo funciona en la práctica

Un revisor encuentra una expansión directa de expresión en un validador de títulos. El paso revisado proporciona el título mediante el entorno y limita el token del flujo de trabajo a la lectura de contenido. El script comprueba el prefijo obligatorio usando una variable entre comillas. Un equipo real podría usar un programa validador específico para aplicar reglas más detalladas de longitud y caracteres.

```yaml
name: Validate pull request title
on:
  pull_request:
    types: [opened, edited, synchronize]
permissions:
  contents: read
jobs:
  title:
    runs-on: ubuntu-latest
    steps:
      - name: Check title prefix
        env:
          PR_TITLE: ${{ github.event.pull_request.title }}
        run: |
          if [[ "$PR_TITLE" =~ ^OPS-[0-9]+: ]]; then
            printf '%s\n' 'Title prefix accepted'
          else
            printf '%s\n' 'Title must start with an OPS ticket'
            exit 1
          fi
```

La expresión del flujo de trabajo está en un mapa `env`, no dentro del programa Bash generado. El texto del script permanece igual independientemente del contenido del título. Bash lee el valor del entorno al evaluar `"$PR_TITLE"`; el título no se vuelve a analizar como sintaxis de shell. La expresión regular es fija y la define el repositorio, y la validación comprueba la política que el equipo realmente requiere. Si la comprobación pasa después el título a otro comando, el autor debe seguir usando la interfaz segura de argumentos de esa herramienta y no concatenar el valor en otro script o consulta.

Para un título con una comilla y un punto y coma, la comprobación compara el valor completo con la expresión fija. No ejecuta el texto que aparece después del punto y coma. Si un título no cumple la regla del prefijo, el proceso termina con un código distinto de cero y el trabajo informa de un error de validación. El mensaje omite deliberadamente el título completo para evitar mostrar innecesariamente contenido malicioso o sensible en los registros.

A continuación, el equipo comprueba el contexto del evento y del trabajo. Los flujos de trabajo `pull_request` deben tratarse como procesos que manejan contenido controlado por colaboradores. La comprobación del título no necesita un secreto del repositorio. Si otro trabajo necesita publicar una versión, manténgalo detrás de un evento confiable y un límite explícito de permisos, en lugar de añadir credenciales de publicación a esta comprobación. Revise el código de la acción y los registros después de una ejecución de prueba con valores válidos e inválidos, porque las herramientas posteriores pueden imprimir argumentos o interpretarlos de formas inesperadas.

### Elección de un patrón de manejo

| Patrón | Uso adecuado | Pregunta principal de revisión |
|---|---|---|
| Pase mediante `env` y, después, cite la variable | Un script en línea breve y fijo necesita un valor del evento | ¿Cada uso trata el valor como dato y valida el formato esperado? |
| Pase como entrada de una acción | Una acción mantenida está diseñada para procesar el valor | ¿La acción maneja la entrada de forma segura y evita permisos innecesarios? |
| Expresión directa en el código fuente de `run` | Casi nunca es apropiado para datos de eventos no confiables | ¿Puede un valor manipulado cambiar la sintaxis de shell antes de la ejecución? |

## Errores comunes

- **Citar la expresión en el bloque `run`.** La interpolación de expresiones ocurre antes del análisis del shell. Mueva el valor a `env` y cite la referencia a la variable.
- **Suponer que el entorno hace inofensivos todos los usos.** Una utilidad posterior puede interpretar un valor como patrón o consulta. Valídelo según la interfaz de esa utilidad.
- **Usar una regla de limpieza general como validación.** Eliminar puntuación puede cambiar el significado y aun así dejar formas inseguras. Defina el formato aceptado y rechace los valores que no lo cumplan.
- **Dar acceso de escritura a un validador porque otro trabajo lo necesita.** Separe los trabajos y asigne a cada uno únicamente los permisos que necesita.
- **Imprimir el valor no confiable completo cuando falla.** Prefiera un mensaje breve sobre la política. Revise los registros para detectar divulgaciones inesperadas de las herramientas.
- **Tratar una comprobación segura de títulos como prueba de que un activador privilegiado es seguro.** Revise por separado el comportamiento de extracción, el contexto del activador, los secretos y el alcance del token.

## Enfoque del examen

- Reconozca como no confiables los valores del contexto de eventos cuando los colaboradores puedan controlarlos.
- Explique por qué interpolar un valor de este tipo en `run` puede cambiar el programa de shell antes de su ejecución.
- Elija una variable de entorno o una entrada de acción para pasar los datos por separado del código fuente del script.
- Aplique la validación al formato previsto de la entrada y cite las expansiones de variables de shell.
- Limite los permisos del token y evite exponer secretos a trabajos que procesan contribuciones no confiables.

## Resumen

- La sustitución de expresiones en el código fuente de shell ocurre antes de que el shell analice el script.
- Pase el texto del evento mediante una variable de entorno o una entrada de acción para mantener fijo el programa.
- Cite las variables de shell y valide los valores según los requisitos reales de la operación.
- Limite los permisos del token y mantenga el trabajo privilegiado separado del procesamiento de solicitudes de incorporación de cambios no confiables.
- Revise la herramienta receptora y los registros resultantes, además del YAML del flujo de trabajo.
