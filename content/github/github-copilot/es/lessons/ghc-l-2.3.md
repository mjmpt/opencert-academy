---
id: ghc-l-2.3
exam: github-copilot
lang: es
title: "Agent mode, Copilot Edits, MCP y delegación en subagentes"
summary: "Compare Copilot Edits y Agent mode, integre herramientas externas mediante MCP, gestione sesiones de agente y delegue subtareas a subagentes para mantener limpias las ventanas de contexto."
---

## Escenario

Un ingeniero de backend necesita migrar un servicio interno de facturación de callbacks heredados a async/await, extraer requisitos de tickets directamente desde Jira sin copiar y pegar, y verificar todas las pruebas de integración. En una sola sesión de chat, leer quince archivos de esquemas y registros satura la ventana de contexto y ralentiza a Copilot. Debe elegir con claridad entre Edit mode, Agent mode, integraciones de Model Context Protocol (MCP), Agent Sessions y Sub-Agents.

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

## Errores comunes

- **Intentar usar MCP en una organización Business/Enterprise sin habilitar la política**: La política `MCP servers in Copilot` viene deshabilitada por defecto para organizaciones Business y Enterprise; las entradas locales de `mcp.json` fallan hasta que un administrador la habilita.
- **Llenar la sesión principal del agente con registros extensos y búsquedas en múltiples archivos**: No delegar la investigación a `#runSubagent` o `/fleet` agota la ventana de contexto principal y degrada la precisión del razonamiento.
- **Esperar que los subagentes generen subagentes anidados o hagan preguntas interactivas**: Los subagentes se ejecutan autónomamente sin pausar para confirmación del usuario y no pueden crear subagentes hijos.
- **Usar Agent mode cuando Edit mode encaja mejor**: Agent mode consume más créditos de IA y puede modificar archivos adicionales o ejecutar comandos cuando solo deseaba ediciones controladas en un conjunto de trabajo de dos archivos.
- **Asumir que Edit mode funciona en Visual Studio**: Según la matriz de funciones de GitHub Copilot, Edit mode es compatible en VS Code y los IDE de JetBrains, no en Visual Studio, donde los usuarios utilizan Agent mode o Chat.

## Enfoque del examen

- Contraste **Copilot Edits (Edit mode)** (conjunto de trabajo definido por el usuario, sin ejecución autónoma en terminal) con **Agent mode** (descubrimiento autónomo de archivos, ejecución en terminal, autocorrección iterativa).
- Conozca qué hace **MCP**, que la política de empresa/org **MCP servers in Copilot** está deshabilitada por defecto y cómo `mcp.json` o el GitHub MCP Registry integran herramientas externas.
- Explique cómo **Agent Sessions** persisten, se pausan, se reanudan o se ejecutan en paralelo entre superficies locales y en la nube.
- Comprenda por qué los **Sub-Agents** (`#runSubagent`, `/fleet`) usan ventanas de contexto aisladas y devuelven únicamente resultados finales para optimizar el contexto de la sesión principal.

## Resumen

- Edit mode aplica diffs controlados sobre un conjunto de trabajo seleccionado por el usuario, mientras que Agent mode planifica, edita, ejecuta comandos e itera sobre errores de forma autónoma.
- Model Context Protocol (MCP) conecta Copilot con herramientas externas y fuentes de datos en IDE, CLI, aplicación de escritorio y entornos aislados en la nube, regulado por una política de org/empresa desactivada por defecto.
- Las sesiones de agente registran trabajo persistente de varios pasos que puede dirigirse, reanudarse o paralelizarse.
- Los subagentes aíslan investigaciones pesadas o subtareas paralelas en ventanas de contexto separadas y no pueden generar más subagentes.
