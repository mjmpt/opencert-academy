---
id: ghactions-l-008
exam: github-actions
objective_ids:
- gha-author-8
lang: es
title: Evaluar expresiones sin exponer secretos
summary: Separe el procesamiento de expresiones del flujo de trabajo de la ejecución en el ejecutor y mantenga las entradas no confiables fuera
  de los scripts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/expressions
  title: Expressions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You need to use specific syntax to tell GitHub to evaluate an expression rather than treat it as a string
  - You can evaluate expressions in workflows and actions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - use contexts with expressions to perform initial processing before the job is routed to a runner for execution
  - When using the whole github context, be mindful that it includes sensitive information such as
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - credentials being used within workflows have the least privileges required
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Escenario
Un proveedor de software acepta solicitudes de incorporación de cambios de colaboradores de la comunidad y ejecuta pruebas en cada propuesta. Un flujo de trabajo inserta directamente el título de la solicitud de incorporación de cambios en un comando de shell para etiquetar un informe de pruebas. Un título manipulado podría alterar el comando, y el equipo también quiere una condición de trabajo basada en metadatos modificados sin iniciar innecesariamente un ejecutor.
:::

## Lo que necesita saber

### Actions evalúa las expresiones

Una expresión combina literales, referencias de contexto, operadores y funciones. La sintaxis de expresión `${{ ... }}` indica a GitHub Actions que evalúe el contenido. El resultado puede completar claves de flujo de trabajo compatibles o pasarse a un entorno del ejecutor. Algunas posiciones, como una condición `if`, reconocen expresiones sin el contenedor, pero use la sintaxis documentada para la clave específica. Una cadena de texto normal que se parece a una expresión no se evalúa automáticamente en todas las ubicaciones.

La evaluación de expresiones y la ejecución del shell ocurren en etapas distintas. GitHub puede evaluar una condición `if` de trabajo antes de asignar ese trabajo a un ejecutor. Más adelante, el ejecutor ejecuta cada script `run` en su shell. Los contextos disponibles durante el procesamiento del flujo de trabajo permiten que una condición seleccione tareas antes de asignar una máquina. En cambio, las variables de shell solo están disponibles cuando un proceso ya está en ejecución. Por lo tanto, un valor adecuado para una condición de trabajo no necesariamente es una variable de entorno del shell, y una variable de shell no puede determinar un trabajo antes de su ejecución.

La disponibilidad de los contextos también varía según la clave del flujo de trabajo. Una condición de paso puede usar información sobre el trabajo, los pasos y otros contextos permitidos, mientras que otra clave puede admitir un conjunto más limitado. Consulte la tabla de disponibilidad de contextos en lugar de hacer suposiciones. Las propiedades de contexto que faltan pueden evaluarse como una cadena vacía, lo que puede modificar una condición sin que se note. Compruebe sus suposiciones con valores seguros y no secretos, y haga explícitas las condiciones.

### Las expresiones no desinfectan el shell

Una expresión puede insertar datos en un campo del flujo de trabajo, pero eso no hace que el texto insertado sea seguro para un intérprete de comandos. Los títulos de solicitudes de incorporación de cambios, los nombres de ramas, las etiquetas, los mensajes de confirmación y otros campos de eventos pueden estar bajo el control de un colaborador no confiable. Si una expresión inserta uno de estos valores directamente en un script `run:`, el ejecutor analiza el script resultante como código de shell. Es posible que las comillas del YAML original no protejan frente al contenido interpolado antes de que el shell reciba el script.

Un patrón más seguro transfiere los datos no confiables a una variable de entorno y hace referencia a ella con comillas de shell. Así, el shell trata la expansión como un valor en lugar de analizarla como sintaxis de código nueva. Valide el valor según el formato que necesite la tarea. Por ejemplo, si una herramienta posterior solo acepta una etiqueta corta, rechace los saltos de línea y los caracteres inesperados antes de usarla. Evite escribir el valor en un argumento de comando mediante una concatenación insegura.

### Gestione los secretos mediante rutas restringidas

El contexto `secrets` expone los secretos disponibles para un flujo de trabajo, sujetos a las reglas de eventos y repositorios de GitHub. No imprima un secreto ni el contexto `github` completo, que incluye información relacionada con tokens. Pase un secreto solo al paso o la acción que lo necesite, con los permisos mínimos para el token. No incluya valores secretos en salidas de trabajos, artefactos, claves de caché, diagnósticos de línea de comandos ni resúmenes generados.

Por lo general, los flujos de trabajo de solicitudes de incorporación de cambios desde bifurcaciones no reciben los secretos habituales del repositorio, con las excepciones y controles documentados. No diseñe un límite de seguridad basado en la promesa de un colaborador de no modificar una rama. Un evento privilegiado como `pull_request_target` requiere especial cuidado porque puede ejecutarse con el contexto y los permisos del repositorio base. Nunca extraiga y ejecute código no confiable de una solicitud de incorporación de cambios en un contexto privilegiado con credenciales de escritura disponibles. Separe la validación no confiable de las operaciones privilegiadas y, después, condicione la implementación a un evento y entorno protegidos.

| Punto de decisión | Enfoque más seguro | Motivo |
|---|---|---|
| Decidir si debe iniciarse un trabajo | Use un contexto permitido en la condición del trabajo | Actions lo evalúa antes de que se ejecute en el ejecutor |
| Usar un título no confiable en un script | Páselo mediante `env`, entrecomíllelo y después valídelo | Mantiene los datos fuera del código shell generado |
| Autenticar una implementación | Limite un secreto o token al paso necesario | Reduce la exposición a código no relacionado |
| Procesar una solicitud de incorporación de cambios de un colaborador | Ejecute la validación con privilegios mínimos y sin secretos | El colaborador controla las entradas y el código del flujo de trabajo |

## Cómo funciona en la práctica

El proveedor necesita una etiqueta para el informe derivada del título de una solicitud de incorporación de cambios. No debe interpolar el título en la sintaxis del shell. En su lugar, asigne el valor a una variable de entorno y entrecomille su uso. Un script breve puede validar los caracteres permitidos y emitir la etiqueta aceptada como dato. El ejemplo usa Python solo como utilidad de un paso y no ejecuta código de colaboradores con credenciales.

```yaml
name: Pull request checks
on: pull_request

jobs:
  test:
    if: github.event_name == 'pull_request'
    runs-on: ubuntu-latest
    steps:
      - name: Validate report label
        env:
          PR_TITLE: ${{ github.event.pull_request.title }}
        run: |
          python3 - <<'PY'
          import os
          import re
          title = os.environ.get("PR_TITLE", "")
          if not re.fullmatch(r"[A-Za-z0-9 .:_-]{1,80}", title):
              raise SystemExit("pull request title is not a valid report label")
          with open("report-label.txt", "w", encoding="utf-8") as report:
              report.write(title + "\n")
          PY
```

La expresión se evalúa mientras Actions prepara el entorno del paso. El ejecutor inicia Python con `PR_TITLE` como dato. Python lee el valor del entorno, valida su conjunto de caracteres y su longitud, y después escribe un archivo. Ninguna parte del título se convierte en código fuente de Python ni en sintaxis del shell. Un flujo de trabajo de producción también debe determinar si su sistema de informes admite títulos con varias líneas o caracteres Unicode. La validación debe ajustarse al contrato de entrada real de ese sistema.

Suponga que un trabajo de implementación posterior necesita una credencial en la nube. No añada ese secreto a este trabajo de pruebas solo porque ambas tareas estén en el mismo flujo de trabajo. Use un entorno protegido, revisores obligatorios cuando corresponda, permisos `permissions` restringidos y una dependencia explícita de las comprobaciones satisfactorias. Haga que el trabajo de implementación se ejecute solo para la rama aprobada o el evento de publicación. Si el flujo de trabajo procesa cambios no confiables, mantenga la ruta de pruebas libre de credenciales privilegiadas y no permita que un artefacto no confiable se convierta en una entrada ejecutable de implementación sin verificarlo.

### Revisión de la etapa de análisis

Al revisar un flujo de trabajo, clasifique cada valor según dónde se consume. Actions evalúa un valor de una condición a nivel de trabajo antes de asignar un ejecutor. Un valor en `env` se resuelve para el trabajo o paso y pasa a formar parte del entorno del ejecutor. Un valor dentro de `run` finalmente llega al shell configurado. Una acción interpreta un valor pasado como entrada según sus metadatos y su implementación. Por lo tanto, la misma expresión de contexto puede tener distintas consecuencias de seguridad según su destino.

Rastree cada valor no confiable desde su origen hasta su uso. Compruebe los campos de la carga útil del evento, las entradas de envío del flujo de trabajo y las salidas de trabajos anteriores. Determine si el valor solo se compara, se muestra, se usa como ruta o se interpreta como código. Si controla una ruta, restrínjalo a un directorio conocido y rechace las formas de recorrido de rutas. Si aparece en un comando, use una variable de entorno y comillas de shell, y después valídelo. Si selecciona un destino de implementación, compárelo con una lista de permitidos fija en lugar de aceptar texto arbitrario del usuario.

:::predict Evidencia: el título de una pull request se copia en un script `run:` mediante `${{ github.event.pull_request.title }}`, mientras que un `if` a nivel de job comprueba `${{ github.event.pull_request.draft }}`. ¿Qué valor se evalúa antes de asignar un runner y qué debe cambiar antes de que el título llegue a un comando shell?
Respuesta: Actions evalúa el `if` de nivel job antes de asignar el job a un runner. Pasa el título mediante una variable de environment, entrecomilla su expansión en shell y valida el formato de etiqueta antes de usarlo.
:::

:::warning Errores comunes
- **Suponer que cada campo `${{ }}` se ejecuta en el ejecutor.** Identifique la clave del flujo de trabajo y la etapa de evaluación antes de confiar en un valor.
- **Insertar directamente un título o una rama en `run:`.** Páselo como dato mediante una variable de entorno y entrecomíllelo en el shell.
- **Tratar las comillas como si bastaran para validar la entrada.** Aplique una comprobación de formato y longitud que se ajuste al consumidor.
- **Imprimir un objeto de contexto para depurar un campo.** Registre un campo específico y seguro, y excluya tokens y secretos.
- **Proporcionar credenciales de implementación a las comprobaciones de solicitudes de incorporación de cambios.** Mantenga la validación no confiable con privilegios mínimos y separe la implementación privilegiada.
- **Creer que el enmascaramiento de secretos hace inofensiva su divulgación.** El enmascaramiento protege los registros; no autoriza a transmitir ni conservar el secreto.
:::

:::exam-lens Enfoque del examen
- Distinga la evaluación de expresiones por GitHub de la ejecución de comandos en un ejecutor.
- Identifique los contextos disponibles antes de que se envíe un trabajo y consulte la disponibilidad para cada clave.
- Reconozca que la interpolación directa de datos de eventos no confiables en código fuente de shell presenta un riesgo de inyección.
- Elija variables de entorno, comillas y validación de entradas para manejar datos de forma segura.
- Limite los secretos y los permisos de los tokens al paso mínimo necesario del flujo de trabajo.
:::

## Resumen

- `${{ ... }}` marca la evaluación de expresiones en posiciones compatibles del flujo de trabajo.
- Las condiciones de trabajo pueden evaluarse antes de asignar un ejecutor, mientras que los comandos de shell se ejecutan en el ejecutor.
- La disponibilidad de contextos depende de la clave, así que verifique la tabla documentada.
- Mantenga los valores controlados por un atacante fuera de los scripts generados; páselos, entrecomíllelos y valídelos como datos.
- Limite los secretos y los permisos, especialmente cuando los flujos de trabajo procesen solicitudes de incorporación de cambios no confiables.
