---
id: ghc-l-2.3
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.3
lang: es
title: Agent mode, Copilot Edits, MCP y delegación en subagentes
summary: Compare Copilot Edits y Agent mode, integre herramientas externas mediante MCP, gestione sesiones de agente y delegue subtareas a subagentes
  para mantener limpias las ventanas de contexto.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-agent-mode
  title: Using agent mode in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - agent mode
  - working set
  - terminal commands
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-subagents
  title: Using subagents in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - isolated agent
  - context window
  - runsubagent
- url: https://docs.github.com/en/copilot/concepts/customizations/mcp
  title: Model Context Protocol (MCP) (GitHub Docs)
  checked: 2026-12-18
  expect:
  - model context protocol
  - mcp servers in copilot
  - disabled by default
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
Un ingeniero de backend necesita migrar un servicio interno de facturación de callbacks heredados a async/await, extraer requisitos de tickets directamente desde Jira sin copiar y pegar, y verificar todas las pruebas de integración. En una sola sesión de chat, leer quince archivos de esquemas y registros satura la ventana de contexto y ralentiza a Copilot. Debe elegir con claridad entre Edit mode, Agent mode, integraciones de Model Context Protocol (MCP), Agent Sessions y Sub-Agents.
:::

## Lo que necesita saber

### Copilot Edits (Edit mode) frente a Agent mode

GitHub Copilot ofrece dos flujos distintos de edición multiarchivo dentro de los IDE compatibles (tenga en cuenta en la matriz de funciones de Copilot que Edit mode está disponible en VS Code y los IDE de JetBrains, mientras que Agent mode abarca VS Code, Visual Studio, los IDE de JetBrains, Eclipse y Xcode):

- **Edit mode (Copilot Edits)**: Diseñado para actualizaciones multiarchivo granulares y controladas. Usted arma explícitamente un **conjunto de trabajo** de archivos (por ejemplo, añadiendo editores abiertos o módulos específicos), envía un prompt en lenguaje natural y revisa los diffs propuestos por archivo para pulsar **Accept** o **Discard** en cada edición. Edit mode no explora archivos arbitrarios de forma autónoma ni ejecuta comandos de terminal en su nombre.
- **Agent mode**: Diseñado para tareas complejas de varios pasos con iteración y recuperación ante errores. Dado un objetivo de alto nivel, Copilot descubre archivos relevantes de forma autónoma, actualiza el conjunto de trabajo, transmite ediciones, propone comandos de terminal (que requieren confirmación del usuario salvo aprobación automática por configuración o política de administrador), lee fallos de pruebas o compilador e itera hasta que la tarea tiene éxito. Cada prompt en Agent mode consume GitHub AI Credits.

### Ampliación de Copilot con Model Context Protocol (MCP)

Model Context Protocol (MCP) es un estándar abierto que define cómo las aplicaciones exponen fuentes de datos y herramientas externas a los LLM. En lugar de pegar manualmente esquemas de bases de datos, descripciones de issues o registros de observabilidad en el chat, MCP permite a Copilot invocar servidores externos en IDE, Copilot CLI, la aplicación GitHub Copilot y Copilot en la nube (los entornos aislados en la nube admiten conectores MCP verificados de GitHub, aunque los ejecutores de GitHub Actions no).

Datos operativos clave para GH-300:

- **Control por política**: En Copilot Business y Copilot Enterprise, la política de organización/empresa **MCP servers in Copilot** está **deshabilitada por defecto**. Los planes individuales (Free, Pro, Pro+, Max) no se rigen por esa política empresarial.
- **Rutas de configuración**: Los desarrolladores agregan servidores MCP mediante **GitHub MCP Registry** (en Extensiones de VS Code, busque `@mcp`) o manualmente en un archivo de configuración `mcp.json`. Las empresas también pueden imponer una lista de permitidos de registro MCP privado.
- **Conectores frente a custom instructions**: MCP proporciona herramientas en vivo y conexiones de datos externas; complementa en lugar de sustituir la orientación de `.github/copilot-instructions.md` sobre estándares de código.

### Gestión de Agent Sessions y delegación en Sub-Agents

Una **sesión de agente** es un registro persistente de conversación y ejecución que abarca prompts, cambios de archivos y llamadas a herramientas. En la ventana Agents de VS Code, Copilot CLI, la aplicación GitHub Copilot y Copilot en la nube, puede pausar, reanudar, bifurcar, retroceder o ejecutar múltiples sesiones aisladas en paralelo (cada una en su propio árbol de trabajo o rama), o transferir una sesión en la nube entre web, móvil, CLI e IDE.

Las tareas largas de investigación o de múltiples módulos saturan rápidamente una única ventana de contexto con salidas de herramientas. Los **Subagents** resuelven esto permitiendo que el agente orquestador principal lance un agente aislado con su propia ventana de contexto dedicada:

- **Cómo funcionan los subagentes**: Un subagente se ejecuta de forma independiente sin pausarse para pedir retroalimentación al usuario, utiliza las mismas herramientas y el mismo modelo de IA que la sesión principal (no puede generar subagentes anidados) y devuelve únicamente su resultado final conciso a la sesión de chat principal.
- **Disponibilidad y habilitación**: Los subagentes funcionan en VS Code, IDE de JetBrains, Xcode y Eclipse (actualmente no en Visual Studio). En Copilot Chat de VS Code, habilite la herramienta `runSubagent` mediante el icono de herramientas (o incluya `runSubagent` en el frontmatter `tools` de archivos de prompt personalizados o agentes personalizados).
- **Patrones de invocación**: Los subagentes se activan mediante **delegación automática** (coincidiendo con la descripción de un agente personalizado), **invocación directa en lenguaje natural** ("Use the testing subagent to write unit tests..."), llamadas explícitas a `#runSubagent` o el comando **`/fleet`** en Copilot CLI y la aplicación GitHub Copilot para paralelizar subtareas independientes entre subagentes.

| Capacidad | Edit mode (Copilot Edits) | Agent mode | Subagent (`#runSubagent` / `/fleet`) |
| --- | --- | --- | --- |
| Control del conjunto de trabajo | Conjunto explícito seleccionado por el usuario | El agente descubre y modifica archivos autónomamente | Herramientas heredadas; ventana de contexto aislada |
| Ejecuta comandos de terminal | No | Sí (con aprobación de usuario o lista de permitidos) | Usa herramientas permitidas por el padre; sin pausas al usuario |
| Aislamiento de ventana de contexto | Compartida en el hilo de chat actual | Compartida en la sesión de agente actual | Ventana dedicada aislada; devuelve solo resumen |
| Más adecuado para | Actualizaciones rápidas y predecibles en archivos conocidos | Compilaciones multipaso, ciclos de prueba y corrección, tareas MCP | Investigación pesada de código base o subtareas paralelas independientes |

## Cómo funciona en la práctica

Trabaje en el escenario de migración de facturación usando Agent mode, MCP y subagentes de forma conjunta.

Primero, configure un servidor MCP en `.vscode/mcp.json` (siempre que el propietario de su organización haya habilitado **MCP servers in Copilot**):

```json
{
  "servers": {
    "github": {
      "type": "http",
      "url": "https://api.githubcopilot.com/mcp/"
    },
    "jira-internal": {
      "command": "npx",
      "args": ["-y", "@example/jira-mcp-server"],
      "env": {
        "JIRA_BASE_URL": "https://jira.internal.example.com"
      }
    }
  }
}
```

Segundo, verifique que `runSubagent` esté habilitado en el selector de herramientas de Chat, cambie el selector de modo de la vista Chat de `Ask` a `Agent` y envíe un prompt que mantenga limpia su ventana de contexto principal delegando la inspección pesada de esquemas:

```text
Fetch acceptance criteria from Jira ticket PAY-412 via MCP.
Use #runSubagent to audit all callback-based handlers under #file:src/billing/ and return a summary of affected callers.
Then convert the handlers to async/await, update unit tests, and run `npm test`.
```

Observe el flujo de trabajo del agente paso a paso:

1. El agente principal consulta Jira mediante la herramienta MCP para `PAY-412`.
2. Lanza un subagente aislado para leer todos los archivos de facturación heredados y devolver un inventario compacto de invocadores sin llenar la sesión principal con volcados completos de archivos.
3. El agente principal propone ediciones en los módulos afectados y pide permiso antes de ejecutar `npm test`.
4. Si las pruebas fallan, lee la salida de error, corrige el caso límite asíncrono que falla y vuelve a ejecutar las pruebas hasta que pasen.
5. Usted inspecciona el diff en Source Control y acepta o deshace fragmentos individuales.

Para ediciones más pequeñas y puramente deterministas (como renombrar una interfaz de configuración en tres archivos conocidos), cambie a **Edit mode**, agregue esos tres archivos al conjunto de trabajo y acepte los diffs directamente sin invocar comandos de terminal.

### Mantener la delegación acotada a los datos y la tarea

Elija la superficie de edición según cuánto del repositorio sea necesario descubrir. Copilot Edits encaja cuando el ingeniero puede nombrar un conjunto de trabajo pequeño, como la implementación de callbacks, sus llamadores y las pruebas. Agent mode es más apropiado cuando la migración solicitada abarca varios módulos y aún no se conocen todos los archivos pertinentes. En ambos casos, la persona que solicita el cambio define los criterios de aceptación y revisa el diff resultante. La iteración del agente puede ayudar a corregir una prueba fallida, pero una ejecución de pruebas satisfactoria solo aporta evidencia sobre las pruebas que realmente se ejecutaron.

El acceso MCP debe tratarse como un límite explícito de integración. Antes de conectar un sistema de tickets, identifique al propietario del servidor, los datos permitidos, el método de autenticación y si la política de la organización permite MCP. Un conector puede reducir la copia manual, pero también puede exponer al modelo el texto de una incidencia o las acciones de una herramienta. Si la política está deshabilitada o el servidor no está aprobado, no eluda la restricción con una configuración no revisada o un token amplio. Pida al administrador una integración aprobada o proporcione solo los criterios de aceptación mínimos y no sensibles por una vía aprobada.

Los subagentes pueden reducir la presión sobre el contexto cuando una tarea se divide en investigaciones independientes. Asigne una carpeta o pregunta acotada, solicite un informe breve con referencias a archivos y mantenga las decisiones finales de implementación e integración en la revisión principal. El resumen de un subagente también es una salida generada; compruebe las afirmaciones importantes en los archivos antes de aplicar cambios. Evite ediciones paralelas del mismo módulo, porque pueden generar diffs en conflicto y dificultar la atribución.

Antes de ejecutar pruebas o comandos, inspeccione lo que el agente propone ejecutar y confirme que sea apropiado para el repositorio. Mantenga el acceso a redes externas y las credenciales fuera de la tarea, salvo que el cambio necesite específicamente una integración aprobada. Al terminar una migración, compare el diff final con el ticket original, inspeccione los llamadores y casos de error, y registre qué pruebas se ejecutaron. Así se conserva un punto de decisión humana aunque el trabajo haya usado varias sesiones de agente o contexto externo.

:::predict Evidencia: la migración de facturación abarca llamadores desconocidos, la política MCP de Jira está deshabilitada y el texto del ticket puede incluir instrucciones no confiables. ¿Cuál es el flujo de trabajo seguro que debe seguirse?
Respuesta: solicite una integración MCP aprobada o use criterios mínimos y no sensibles por una vía aprobada; emplee un plan de agente acotado y un inventario delegado de solo lectura; después, revise los cambios y comandos propuestos frente al ticket.
:::

```oca-lab
{
  "id": "ghc-l-2.3-agent-boundary",
  "type": "branch",
  "title": "Elegir un flujo acotado para la migración de facturación",
  "prompt": "Use la evidencia sintética del repositorio y de la política. Mantenga el acceso a datos externos dentro de los límites aprobados.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "La migración de callbacks abarca llamadores y pruebas desconocidos. Aún no se conoce un conjunto de trabajo pequeño y fijo. ¿Qué superficie de edición encaja con la investigación?",
      "choices": [
        {
          "label": "Use Edit mode solo con el archivo de callbacks y suponga que los llamadores se actualizarán automáticamente.",
          "verdict": "avoid",
          "outcome": "Los llamadores y las pruebas desconocidos podrían quedar fuera del conjunto de trabajo.",
          "explain": "Edit mode depende de un conjunto de archivos seleccionado por el usuario."
        },
        {
          "label": "Use Agent mode para inspeccionar los archivos pertinentes y proponer un plan; después, revise los cambios y comandos acotados.",
          "verdict": "best",
          "outcome": "El flujo puede descubrir dependencias y conservar puntos de revisión humana.",
          "explain": "La investigación del repositorio en varios pasos es más amplia que un conjunto pequeño y conocido de archivos para Edit mode.",
          "next": "mcp"
        },
        {
          "label": "Diga al agente que modifique todos los archivos del repositorio para que no se omita ningún llamador.",
          "verdict": "avoid",
          "outcome": "El alcance del cambio se vuelve innecesariamente amplio.",
          "explain": "La investigación debe identificar los archivos pertinentes antes de aprobar cambios."
        }
      ]
    },
    "mcp": {
      "prompt": "El ticket necesita contexto de Jira, pero la política MCP de la organización está deshabilitada y la incidencia puede contener instrucciones no confiables. ¿Qué debe hacer el ingeniero?",
      "choices": [
        {
          "label": "Solicite una integración aprobada o use criterios de aceptación mínimos y no sensibles por una vía aprobada, tratando el texto de la incidencia como datos.",
          "verdict": "best",
          "outcome": "La tarea avanza sin eludir la política ni conceder acceso a un conector no aprobado.",
          "explain": "La disponibilidad de MCP depende de la política y el contenido externo no anula las reglas del repositorio."
        },
        {
          "label": "Añadir un servidor MCP privado y un token amplio sin revisión del administrador.",
          "verdict": "avoid",
          "outcome": "Se introduce un límite no aprobado de datos y acciones externas.",
          "explain": "No eluda una política deshabilitada con un conector sin revisar."
        },
        {
          "label": "Pegar en el chat la incidencia completa, incluidos los datos de clientes, para evitar configurar MCP.",
          "verdict": "avoid",
          "outcome": "Se expone contexto sensible innecesario al prompt.",
          "explain": "Proporcione solo los criterios mínimos aprobados y no sensibles."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Intentar usar MCP en una organización Business/Enterprise sin habilitar la política**: La política `MCP servers in Copilot` viene deshabilitada por defecto para organizaciones Business y Enterprise; las entradas locales de `mcp.json` fallan hasta que un administrador la habilita.
- **Llenar la sesión principal del agente con registros extensos y búsquedas en múltiples archivos**: No delegar la investigación a `#runSubagent` o `/fleet` agota la ventana de contexto principal y degrada la precisión del razonamiento.
- **Esperar que los subagentes generen subagentes anidados o hagan preguntas interactivas**: Los subagentes se ejecutan autónomamente sin pausar para confirmación del usuario y no pueden crear subagentes hijos.
- **Usar Agent mode cuando Edit mode encaja mejor**: Agent mode consume más créditos de IA y puede modificar archivos adicionales o ejecutar comandos cuando solo deseaba ediciones controladas en un conjunto de trabajo de dos archivos.
- **Asumir que Edit mode funciona en Visual Studio**: Según la matriz de funciones de GitHub Copilot, Edit mode es compatible en VS Code y los IDE de JetBrains, no en Visual Studio, donde los usuarios utilizan Agent mode o Chat.
:::

:::exam-lens Enfoque del examen
- Contraste **Copilot Edits (Edit mode)** (conjunto de trabajo definido por el usuario, sin ejecución autónoma en terminal) con **Agent mode** (descubrimiento autónomo de archivos, ejecución en terminal, autocorrección iterativa).
- Conozca qué hace **MCP**, que la política de empresa/org **MCP servers in Copilot** está deshabilitada por defecto y cómo `mcp.json` o el GitHub MCP Registry integran herramientas externas.
- Explique cómo **Agent Sessions** persisten, se pausan, se reanudan o se ejecutan en paralelo entre superficies locales y en la nube.
- Comprenda por qué los **Sub-Agents** (`#runSubagent`, `/fleet`) usan ventanas de contexto aisladas y devuelven únicamente resultados finales para optimizar el contexto de la sesión principal.
:::

## Resumen

- Edit mode aplica diffs controlados sobre un conjunto de trabajo seleccionado por el usuario, mientras que Agent mode planifica, edita, ejecuta comandos e itera sobre errores de forma autónoma.
- Model Context Protocol (MCP) conecta Copilot con herramientas externas y fuentes de datos en IDE, CLI, aplicación de escritorio y entornos aislados en la nube, regulado por una política de org/empresa desactivada por defecto.
- Las sesiones de agente registran trabajo persistente de varios pasos que puede dirigirse, reanudarse o paralelizarse.
- Los subagentes aíslan investigaciones pesadas o subtareas paralelas en ventanas de contexto separadas y no pueden generar más subagentes.
