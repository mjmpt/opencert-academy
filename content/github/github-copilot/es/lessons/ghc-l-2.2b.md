---
id: ghc-l-2.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.2
lang: es
title: Sesiones interactivas, generación de scripts y gestión de archivos en Copilot CLI
summary: Ejecute sesiones interactivas confiables en GitHub Copilot CLI, revierta ediciones, genere scripts programáticamente y aplique aprobaciones
  de herramientas con mínimo privilegio.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/overview
  title: Using GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - trust the files
  - permission prompts
  - copilot
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/automate-copilot-cli/run-cli-programmatically
  title: Running GitHub Copilot CLI programmatically (GitHub Docs)
  checked: 2026-12-18
  expect:
  - --allow-tool
  - --no-ask-user
  - --assisted-approval
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/roll-back-changes
  title: Rolling back changes in GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /undo
  - /rewind
  - esc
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
Un ingeniero de lanzamientos utiliza GitHub Copilot CLI para clasificar compilaciones fallidas de CI, generar scripts de shell para rotación de registros y editar manifiestos de despliegue en un repositorio. Ayer, Copilot modificó tres archivos YAML en la dirección equivocada durante una refactorización compleja, y el ingeniero también quiere automatizar resúmenes nocturnos de notas de lanzamiento en un script de shell sin conceder a Copilot acceso sin restricciones al shell en el ejecutor de compilación. Debe dominar la confianza en sesiones interactivas, los controles de reversión, la generación programática de scripts y las opciones seguras de permisos.
:::

## Lo que necesita saber

### Sesiones interactivas y confianza en el directorio

Cuando ejecuta `copilot` dentro de un directorio de proyecto, Copilot CLI primero pregunta si confía en los archivos de esa carpeta, porque Copilot puede leer, modificar y ejecutar archivos en esa ubicación y por debajo de ella:

1. **Yes**: Confía en el directorio únicamente para la sesión actual.
2. **Yes, and remember this folder for future sessions**: Guarda la confianza de forma persistente para ejecuciones futuras (solo apropiado para repositorios que usted controla por completo).
3. **No (`Esc`)**: Sale de inmediato.

Dentro de una sesión activa, interactúa mediante prompts en lenguaje natural, referencias de archivo `@path` y comandos con barra diagonal:

- **`/plan` o `Shift + Tab` (Plan mode)**: Indica a Copilot que analice el repositorio, haga preguntas aclaratorias y presente un plan de implementación antes de modificar archivos.
- **`/autopilot` o `Shift + Tab` (Autopilot mode)**: Ejecuta ediciones multipaso y comprobaciones de forma autónoma hasta que finalizan el resultado solicitado y las pruebas.
- **`/context` y `/chronicle`**: Inspecciona el uso de la ventana de contexto de tokens o consulta el historial de sesiones locales pasadas almacenado en `~/.copilot/session-state/`.
- **`/permissions show` y `/permissions manual`**: Muestra o fuerza avisos manuales de aprobación de herramientas.

Cuando una herramienta propone modificar un archivo o ejecutar comandos (`touch`, `chmod`, `node`, `sed`, `git`), Copilot le solicita permitirlo una vez, permitirlo durante la sesión actual o recordar la aprobación para ese repositorio o directorio.

### Cancelación de operaciones y reversión de cambios en archivos

Copilot CLI separa detener el trabajo en curso de deshacer ediciones de archivos ya completadas:

- **Cancelar trabajo en curso**: Pulse `Esc` una vez para ver un recordatorio y dos veces para interrumpir limpiamente una operación activa (o una vez para cerrar un cuadro de diálogo / denegar un aviso de permiso). Pulse `Ctrl + C` para cancelación inmediata.
- **Revertir cambios completados**: Cuando Copilot esté inactivo, pulse `Esc` dos veces o escriba `/undo` (alias `/rewind`). Puede elegir retroceder solo el historial de conversación o **tanto la conversación como los archivos que Copilot modificó**. Rewind funciona en cualquier directorio, incluso fuera de repositorios Git, y restaura únicamente los archivos modificados por Copilot.

### Modo programático, generación de scripts y gestión de archivos

Para scripts, tareas cron y flujos de trabajo de CI, pase un único prompt con `-p` (`--prompt`) o canalice la entrada estándar (`echo "..." | copilot`). Tenga en cuenta que la entrada canalizada se ignora si también se proporciona `-p`.

Las opciones clave para una automatización segura y determinista incluyen:

- **`-s`**: Modo silencioso que suprime estadísticas de sesión y decoración de banner, devolviendo solo el texto de respuesta para canalizaciones limpias en shell.
- **`--no-ask-user`**: Deshabilita los avisos interactivos de preguntas aclaratorias cuando no hay ningún humano presente en la terminal.
- **`--model`**: Fija un modelo de IA específico para obtener salidas consistentes entre ejecuciones de CI.
- **`--allow-tool=TOOL` y `--allow-url=URL`**: Concede acceso con mínimo privilegio a herramientas específicas (por ejemplo `'shell(git log)'`) o dominios en lugar de acceso generalizado.
- **`--assisted-approval`**: Utiliza una revisión de seguridad basada en modelo para aprobar solicitudes elegibles de bajo riesgo cuando no puede enumerar cada herramienta de antemano, mientras sigue denegando solicitudes que requieren aprobación humana en ejecuciones desatendidas.
- **`--allow-all` (`--yolo`)**: Combina `--allow-all-tools`, `--allow-all-paths` y `--allow-all-urls`. Reserve esto estrictamente para entornos aislados o contenedores efímeros.
- **`--add-dir=DIRECTORY`**: Permite acceso de lectura y escritura a un directorio adicional fuera del directorio de trabajo actual.

| Tarea o necesidad de seguridad | Control interactivo de CLI | Opción / patrón programático de CLI |
| --- | --- | --- |
| Evitar ediciones de archivo sin revisar | Cambiar primero a Plan mode (`/plan`) | Omitir `--allow-all`; revisar salida con `-s` |
| Deshacer cambios de archivo no deseados | Pulsar `Esc` dos veces o ejecutar `/undo` / `/rewind` | Ejecutar dentro de una rama Git limpia y `git diff` |
| Restringir comandos de shell | Elegir aprobación manual (`Yes` una vez) o `/permissions manual` | `--allow-tool='shell(git log)'` o `--assisted-approval` |
| Capturar salida limpia de script | Copiar respuesta o redirigir artefacto de sesión | `copilot -p "..." -s --no-ask-user` |
| Reanudar una ejecución interrumpida | Reanudar desde el almacén local de sesiones | `copilot --resume=SESSION-ID` impreso al salir |

## Cómo funciona en la práctica

Suponga que necesita generar de forma interactiva un script validado de rotación de registros y luego automatizar de manera segura los resúmenes semanales de notas de lanzamiento en CI.

Primero, inicie una sesión interactiva en su repositorio y planifique antes de editar:

```text
$ copilot
> /plan Create scripts/rotate-logs.sh to compress logs older than 7 days in /var/log/app, verify syntax with shellcheck, and add a dry-run flag.
```

Revise los pasos propuestos, apruebe la creación del archivo cuando se le solicite e inspeccione el archivo generado `scripts/rotate-logs.sh`. Si Copilot modifica accidentalmente un archivo de configuración no relacionado al ajustar rutas, revierta de inmediato sin perder todo su espacio de trabajo:

```text
> /undo
```

Seleccione la opción para retroceder tanto la conversación como los archivos modificados por Copilot, y luego refine su prompt para apuntar únicamente a `scripts/rotate-logs.sh`.

Segundo, ejecute un comando programático en un script de shell o canalización de CI para generar un resumen de cambios sin conceder permisos de escritura ni de shell arbitrarios:

```sh
# Generate a clean Markdown summary using read-only git log access
NOTES=$(copilot -p 'Summarize commits since v2.4.0 grouped by feat and fix in Markdown' \
  -s \
  --no-ask-user \
  --allow-tool='shell(git log)')

printf "%s\n" "$NOTES" > RELEASE_NOTES_DRAFT.md
```

Observe las comillas simples alrededor del prompt para evitar expansión de variables o acentos graves en bash, la opción `-s` para una captura limpia de stdout, `--no-ask-user` para que CI nunca se quede colgado esperando entrada y `--allow-tool='shell(git log)'` para imponer el mínimo privilegio.

### Usar la confianza, la cancelación y la reversión como controles distintos

La confianza del directorio determina si la CLI puede trabajar con los archivos de una ubicación y sus subdirectorios. Elija confianza solo para la sesión cuando el repositorio no sea un espacio de trabajo personal duradero o cuando la tarea sea una revisión puntual. Recordar la confianza es más cómodo para un repositorio que controla el operador, pero no debe usarse para eludir los permisos normales del sistema de archivos. Antes de iniciar una tarea de agente, verifique el directorio actual y el estado del repositorio para dejar claro el alcance.

La cancelación y la reversión resuelven problemas diferentes. Cancele una operación que sigue en curso cuando su plan o comando propuesto sea incorrecto. Cuando la CLI esté inactiva, `/undo` o `/rewind` pueden revertir los cambios de archivo completados por Copilot. Inspeccione el diff resultante de inmediato. Esta función no es una copia de seguridad general de control de versiones ni restaura los cambios hechos por una persona u otro proceso. Una rama limpia y el historial normal de Git siguen siendo salvaguardas útiles cuando se necesita una recuperación más amplia.

La salida programática debe tener un contrato explícito. Si un trabajo programado espera Markdown, especifique los encabezados y la agrupación, y envíe la respuesta generada a un archivo borrador para revisión. No permita que un resumen generado publique directamente una versión ni realice un cambio operativo. `-s` reduce el adorno de la terminal y `--no-ask-user` evita una pregunta interactiva sin operador; ninguna de las dos opciones valida la respuesta. Los permisos acotados de `--allow-tool` deben nombrar solo los comandos necesarios para la tarea, y un paso de escritura realizado por el script externo sigue siendo una acción separada que requiere revisión.

Revise las aprobaciones de herramientas después de la sesión. Una aprobación recordada puede seguir activa después del comando inmediato y aplicarse a prompts posteriores en ese directorio. Use `/permissions show` para inspeccionar las reglas efectivas y vuelva a la aprobación manual si cambia la tarea. Nunca use `--allow-all` sin restricciones solo para que un trabajo de CI deje de esperar. Si un trabajo no puede funcionar con una lista permitida estrecha y una ruta de salida auditable, manténgalo supervisado o rediseñe la tarea antes de automatizarla.

:::predict Evidencia: una sesión interactiva cambió tres archivos YAML no relacionados, mientras que el trabajo nocturno solo necesita un resumen Markdown de `git log`. ¿Qué opciones de recuperación y permisos corresponden a estas tareas?
Respuesta: use `/undo` o `/rewind` para los cambios completados por Copilot e inspeccione el diff; en el trabajo, use una lista permitida estrecha `shell(git log)` y genere un borrador sin aprobación general.
:::

:::warning Errores comunes
- **Pasar entrada estándar canalizada y `-p` al mismo tiempo**: Cuando se suministran ambos, Copilot CLI ignora la entrada canalizada y lee únicamente `-p`.
- **Usar `--allow-all` (`--yolo`) en una estación de trabajo compartida**: La aprobación generalizada desactiva las comprobaciones de herramientas, rutas y URL y solo debe usarse dentro de entornos aislados.
- **Omitir `-s` y `--no-ask-user` en scripts de CI**: Sin `-s`, los banners de sesión y los metadatos contaminan stdout; sin `--no-ask-user`, las ejecuciones desatendidas pueden detenerse o fallar con preguntas aclaratorias.
- **Pensar que `/undo` requiere Git**: `/undo` (o `/rewind`) registra las ediciones de archivos propias de Copilot y las restaura incluso en carpetas sin Git, aunque solo revierte archivos cambiados por Copilot.
- **Olvidar revisar `/permissions show` tras aprobar herramientas para un repositorio**: Las aprobaciones persistentes de directorio permanecen activas en futuras sesiones en esa carpeta hasta que se restablezcan.
:::

:::exam-lens Enfoque del examen
- Conozca las opciones de confianza de directorio al iniciar `copilot` y cómo los avisos de permiso de herramientas acotan las aprobaciones (una vez, sesión o directorio/repositorio).
- Distinga cancelar una tarea activa (`Esc` dos veces o `Ctrl + C`) de revertir cambios de archivos completados (`/undo`, `/rewind` o `Esc` dos veces en reposo).
- Reconozca las opciones programáticas: `-p`/`--prompt`, `-s`, `--no-ask-user`, `--allow-tool`, `--allow-url`, `--assisted-approval`, `--add-dir` y por qué `--allow-all` pertenece únicamente a entornos aislados.
- Comprenda cómo Copilot CLI aplica el mínimo privilegio en la generación de scripts y la gestión de archivos.
:::

## Resumen

- Las sesiones interactivas de Copilot CLI comienzan con confianza explícita en el directorio y ofrecen los modos Plan, Ask/Execute y Autopilot.
- `/undo` (`/rewind`) restaura archivos modificados por Copilot y funciona incluso fuera de repositorios Git.
- Las ejecuciones programáticas usan `-p` o entrada estándar canalizada, `-s` para salida limpia, `--no-ask-user` para ejecución desatendida y permisos acotados `--allow-tool` / `--allow-url`.
- Reserve `--allow-all` para entornos aislados y utilice `--assisted-approval` o listas explícitas de permitidos en automatización de producción.
