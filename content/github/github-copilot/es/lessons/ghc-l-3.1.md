---
id: ghc-l-3.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: es
title: Gestión de datos, flujo e intercambio en los planes de Copilot
summary: Sigue cómo GitHub Copilot transmite, almacena y conserva las instrucciones, el contexto del código y el historial de sesiones en los
  planes Individual, Business y Enterprise.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/4-github-copilot-data
  title: GitHub Copilot data (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - depends on your copilot plan and settings
  - retention periods can change
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/session-data
  title: About GitHub Copilot session data (GitHub Docs)
  checked: 2026-12-18
  expect:
  - session-state
  - ephemeral environment
  - cloud sessions
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot free
  - copilot business
  - copilot enterprise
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
Durante una revisión de protección de datos en un proveedor de atención sanitaria europeo, el responsable de protección de datos plantea tres preguntas antes de aprobar GitHub Copilot Business: ¿GitHub conserva fragmentos de código fuente propietario enviados desde VS Code para entrenar futuros modelos fundacionales?, ¿por qué los hilos de chat en GitHub.com siguen visibles durante varios días mientras que las sugerencias del IDE no?, y ¿dónde almacena Copilot CLI los registros de sesiones locales en los portátiles de los desarrolladores? Necesitas un mapa claro del flujo de datos y su conservación en los distintos planes y superficies.
:::

## Lo que debes saber

### Cómo se mueven y se comparten los datos entre las superficies de Copilot

Cada interacción con Copilot comienza con una transmisión cifrada mediante **HTTPS** desde el cliente (extensión del IDE, Copilot CLI, aplicación Copilot, GitHub.com o GitHub Mobile) a los servicios de Copilot gestionados por GitHub y a los endpoints de LLM alojados. Lo que sucede después con las instrucciones, los fragmentos de código y las sugerencias depende de dos factores: **el plan de Copilot** que tengas y **la superficie** que utilices.

- **Sugerencias en línea del IDE (Business y Enterprise)**. GitHub no conserva de forma predeterminada las entradas ni las salidas del IDE. Describe excepciones limitadas para investigar infracciones confirmadas o proteger el servicio.
- **IDE Chat, Copilot app y Copilot CLI (Business y Enterprise)**. El tratamiento de entradas y salidas del servicio es independiente del historial local y de los datos de uso. Compruebe cada forma de almacenamiento por separado.
- **GitHub.com y Mobile**. La conservación y el historial dependen de la interfaz, el plan, la configuración y el tipo de dato. Consulte el [GitHub Copilot Trust Center](https://copilot.github.trust.page/faq) antes de aprobar el uso.
- **Planes personales**. Compruebe el plan y la configuración de datos. GitHub puede usar interacciones de Free, Pro, Pro+ y Max para entrenar modelos de IA salvo que la persona usuaria se excluya. Su política estándar excluye los datos de Copilot Business y Enterprise de ese entrenamiento.

### Almacenamiento de sesiones local y en la nube

Los flujos de trabajo modernos de Copilot registran **datos de sesión** (instrucciones, respuestas, llamadas a herramientas y diferencias de archivos) para que los desarrolladores puedan reanudar, bifurcar, rebobinar o inspeccionar el trabajo entre tareas:

- **Sesiones locales de CLI y de la aplicación Copilot**: Copilot CLI y la aplicación GitHub Copilot escriben registros completos de sesiones locales en `~/.copilot/session-state/`, junto con un almacén SQLite local de sesiones que permite consultar el historial de sesiones y usar `/chronicle`. Las extensiones de chat del IDE guardan el historial de conversaciones localmente mediante el almacenamiento del espacio de trabajo específico del editor. De forma predeterminada, las sesiones locales de CLI y de la aplicación pueden sincronizarse con la cuenta de GitHub para dar continuidad personal; la sincronización no comparte las sesiones con otros usuarios.
- **Sesiones en la nube en GitHub Actions**: Las sesiones en la nube iniciadas mediante la asignación de una incidencia o las menciones de `@Copilot` en PR se ejecutan en un **entorno efímero** alojado por GitHub. Al terminar la tarea, se destruye el entorno de ejecución, mientras que el registro de la sesión permanece visible en GitHub.com para los usuarios que tengan acceso al repositorio.
- **Sesiones en la nube en entornos aislados**: Las sesiones interactivas en entornos aislados en la nube se ejecutan en un entorno aislado alojado por GitHub, que conserva una instantánea del estado cuando se detiene para que puedas reanudar el trabajo con los archivos intactos. De forma predeterminada, las sesiones en entornos aislados en la nube no se comparten.

### Telemetría y señales de participación del usuario

Independientemente de la conservación de instrucciones y código, Copilot recopila datos operativos de telemetría limitados (si se aceptó, editó o descartó una sugerencia, métricas de latencia y diagnósticos de errores) para medir la fiabilidad y la adopción. Los propietarios de la organización controlan si los usuarios ven las solicitudes **Opt in to user feedback collection** en Copilot Business y Enterprise.

| Plan / superficie | Conservación de instrucciones y sugerencias (predeterminada) | ¿Se utiliza para entrenar modelos fundacionales? | Modelo de persistencia de sesiones |
| --- | --- | --- | --- |
| Business / Enterprise: sugerencias en línea del IDE | Sin conservación predeterminada de entradas ni salidas, con excepciones limitadas | No según la política estándar | Compruebe los datos locales del editor por separado |
| Business / Enterprise: IDE Chat y CLI local | Sin conservación predeterminada de entradas ni salidas, con excepciones limitadas | No según la política estándar | El almacenamiento local y las funciones de sesión son independientes |
| Business / Enterprise: GitHub.com y Mobile | Depende de la función y la política vigente | No según la política estándar | Compruebe el historial en la interfaz elegida |
| Agente en la nube en GitHub Actions | El registro de la sesión se conserva en la vista de PR/sesión del repositorio | No | El ejecutor efímero se destruye al finalizar la ejecución; se comparte con quienes tienen acceso de lectura al repositorio |
| Individual (Free / Pro / Pro+ / Max) | Sujeta a la configuración de privacidad personal | Configurable mediante la opción personal de exclusión | IDE/CLI local y configuración de la cuenta personal |

## Cómo funciona en la práctica

Antes del despliegue, verifica y configura las medidas de protección para el intercambio de datos y el almacenamiento de sesiones, tanto en la configuración de la organización como en las estaciones de trabajo de los desarrolladores.

Primero, verifica los controles de datos de la organización en GitHub.com:

1. Abre **Enterprise > AI controls** u **Organization Settings > Copilot > Policies**.
2. Confirma que todos los desarrolladores utilicen licencias asignadas mediante **Copilot Business** o **Copilot Enterprise** (y bloquea los endpoints personales de Copilot en el proxy/firewall corporativo si la política prohíbe el uso de cuentas personales en portátiles administrados).
3. Mantén desactivada la opción **Opt in to user feedback collection** si las normas de cumplimiento prohíben enviar muestras explícitas de conversaciones con valoraciones positivas o negativas, y mantén desactivada la opción **Editor preview features** en los equipos regulados.

En segundo lugar, inspecciona el almacenamiento de sesiones locales y la configuración de CLI en una estación de trabajo de desarrollo Linux o macOS:

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

En tercer lugar, comprueba la separación de endpoints en las redes corporativas. Como Copilot separa los endpoints según la SKU, los administradores de red pueden consultar la referencia de permitidos de Copilot y asegurarse de que los firewalls corporativos enruten el tráfico solo para licencias regidas por las políticas de la empresa, en lugar de cuentas personales.

:::predict La política indicada no conserva de forma predeterminada una sugerencia IDE de Business, pero `~/.copilot/session-state/` contiene registros locales de CLI y los lectores del repositorio pueden ver un registro de sesión en la nube basado en Actions. ¿Cuál de estas observaciones contradice la declaración de que los datos no se usan para entrenar modelos?

**Respuesta:** Ninguna. El entrenamiento de modelos, la conservación de prompts en el servicio, el almacenamiento local de sesiones y los registros de sesiones en la nube visibles desde el repositorio son categorías de datos distintas. Según la política estándar, los datos de Business y Enterprise no se usan para entrenar modelos fundacionales, pero eso no significa que no exista ningún registro de sesión.
:::

```oca-lab
{
  "id": "ghc-l-3.1-session-retention-review",
  "type": "branch",
  "title": "Separar el entrenamiento de datos del almacenamiento de sesiones",
  "prompt": "Clasifique cada registro proporcionado según su categoría de datos antes de responder a la revisión de privacidad.",
  "trademark": "Ejercicio ilustrativo de administración y flujo de trabajo de GitHub Copilot con evidencia sintética.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una persona usuaria de Business tiene una sugerencia IDE que no se conserva de forma predeterminada en el servicio, un archivo de sesión local de CLI en `~/.copilot/session-state/` y un registro de sesión en la nube basado en GitHub Actions visible para quienes leen el repositorio. ¿Qué afirmación debería hacer la persona revisora?",
      "choices": [
        {
          "label": "Los registros de sesión locales y de Actions demuestran que los datos de Business se usan para entrenar modelos fundacionales.",
          "verdict": "avoid",
          "outcome": "La persistencia de sesiones y el entrenamiento de modelos son cuestiones de datos distintas, por lo que estos registros no demuestran que los datos se usen para entrenamiento.",
          "explain": "Mantenga separados el entrenamiento, la conservación por el servicio y los registros de sesión."
        },
        {
          "label": "No existe ningún registro de sesión porque las sugerencias IDE no se conservan de forma predeterminada.",
          "verdict": "avoid",
          "outcome": "Esa afirmación aplica incorrectamente una regla de conservación de sugerencias IDE al almacenamiento local y en la nube de sesiones.",
          "explain": "Compruebe el entorno y el tipo de registro de cada elemento."
        },
        {
          "label": "Los registros pueden existir conforme a las reglas de almacenamiento indicadas y, al mismo tiempo, los datos de Business y Enterprise pueden quedar fuera del entrenamiento según la política estándar.",
          "verdict": "best",
          "outcome": "Esta conclusión conserva la distinción indicada sin afirmar que no exista ningún dato de sesión.",
          "explain": "La declaración de política se refiere al entrenamiento; la persistencia local y en la nube de sesiones tiene reglas independientes.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "El DPO pregunta si los prompts locales de CLI aparecerán en el registro de auditoría empresarial. ¿Qué debería indicar la guía del despliegue?",
      "choices": [
        {
          "label": "Busque el texto del prompt en el registro de auditoría y trate la ausencia de resultados como prueba de que no existe ningún archivo local.",
          "verdict": "avoid",
          "outcome": "El registro de auditoría no captura los prompts locales, por lo que una búsqueda no puede determinar si hay archivos de sesión en la estación de trabajo.",
          "explain": "Use la ubicación de almacenamiento y los controles correspondientes a ese entorno."
        },
        {
          "label": "Abra el archivo de sesión y pegue su contenido en el ticket de auditoría.",
          "verdict": "avoid",
          "outcome": "El contenido de la sesión puede incluir prompts y código; copiarlo en un ticket crea una exposición innecesaria.",
          "explain": "Documente la ubicación y los controles aplicables sin reproducir contenido sensible de la sesión."
        },
        {
          "label": "No espere encontrar prompts locales de CLI en ese registro de auditoría; revise por separado el almacenamiento local de sesiones y aplique los controles indicados para las estaciones de trabajo.",
          "verdict": "best",
          "outcome": "Esto coincide con la separación entre los archivos de sesión locales y los eventos de auditoría empresarial.",
          "explain": "Los registros de auditoría, el estado local de las sesiones y el historial de sesiones en la nube son registros distintos."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Aplicar una regla del IDE a todas las interfaces**. Identifique el plan, la función y la categoría de datos antes de asignar un plazo. Consulte la política vigente del historial web y móvil.
- **Suponer que los archivos locales de `~/.copilot/session-state/` aparecen en el registro de auditoría de la empresa**: Los archivos de sesión locales de CLI e IDE permanecen en la estación de trabajo del desarrollador (o en el almacenamiento personal sincronizado) y no aparecen en el registro de auditoría de la empresa.
- **Permitir que los desarrolladores trabajen con cuentas personales de Copilot Free/Pro en repositorios de la empresa**: Las cuentas personales no heredan las garantías corporativas de ausencia de entrenamiento, las exclusiones de contenido ni los bloqueos de políticas, a menos que se sustituyan por licencias Business o Enterprise.
- **Confundir las sesiones en entornos aislados en la nube con las sesiones de GitHub Actions**: De forma predeterminada, las sesiones en la nube basadas en Actions se comparten con los colaboradores del repositorio, mientras que las sesiones en entornos aislados en la nube no se comparten.
- **Suponer que al activar las funciones en vista previa se mantienen los mismos SLA que en GA**: Las funciones en vista previa pueden tener condiciones o comportamientos distintos; evalúalas antes de habilitarlas en toda la organización.
:::

:::exam-lens Enfoque del examen
- Distinga el tratamiento predeterminado de las entradas y salidas del IDE, otras interfaces, el estado local de sesión y los datos de uso en Business y Enterprise.
- Recuerda que las instrucciones y los fragmentos de código de Business y Enterprise **no** se utilizan para entrenar los modelos fundacionales de GitHub, y que los suscriptores de Individual controlan el intercambio mediante la opción personal de exclusión.
- Distingue dónde se almacenan los datos de sesión (`~/.copilot/session-state/` localmente, ejecutores efímeros de Actions o entornos aislados en la nube que se pueden reanudar).
- Comprende por qué la gobernanza corporativa combina licencias Business/Enterprise con controles de red y firewall para bloquear los planes personales de Copilot no administrados.
:::

## Resumen

- Todo el tráfico de Copilot viaja mediante HTTPS, mientras que las reglas de conservación y entrenamiento dependen del nivel del plan y de la superficie.
- Los datos de Business y Enterprise quedan fuera del entrenamiento según la política estándar de GitHub. Compruebe la conservación por función, interfaz y categoría de datos.
- Las sesiones locales de CLI y de la aplicación guardan registros en `~/.copilot/session-state/`, mientras que las sesiones en la nube se ejecutan en entornos efímeros de Actions o en entornos aislados que se pueden reanudar.
- Pasar a los desarrolladores de licencias Individual a licencias Business/Enterprise garantiza la aplicación uniforme de las políticas de privacidad corporativas.
