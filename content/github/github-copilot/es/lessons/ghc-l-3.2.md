---
id: ghc-l-3.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.2
lang: es
title: Ciclo de vida de una sugerencia de código desde el activador hasta el editor
summary: Visualice el ciclo de vida completo de una sugerencia de GitHub Copilot desde el activador de pulsación y el ensamblado del contexto
  hasta el enrutamiento de modelos, el filtrado, la renderización y la telemetría.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
  title: GitHub Copilot user prompt process flow (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - suggestion delivery
  - feedback loop
  - outbound flow
- url: https://docs.github.com/en/copilot/concepts/models/overview
  title: Models in GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot fusion
  - auto model selection
  - low latency
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/get-ide-code-suggestions
  title: Getting code suggestions in your IDE with GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - grayed text
  - tab
  - inline suggestions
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
Una desarrolladora sénior observa que las completaciones en línea a veces hacen una pausa de medio segundo, desaparecen ocasionalmente mientras escribe y se comportan de forma distinta al hacer una pregunta compleja de arquitectura en Chat frente a completar un bucle repetitivo. Pregunta cómo una sola pulsación de tecla se convierte en texto fantasma en pantalla, cómo decide Copilot qué modelo atiende una solicitud y qué telemetría regresa cuando acepta o edita una sugerencia. Usted debe explicar el ciclo de vida completo de las sugerencias de código.
:::

## Lo que necesita saber

### Ciclo de vida completo de una sugerencia de código en línea

Visualizar el ciclo de vida de una sugerencia de código muestra cómo interactúan en milisegundos la capacidad de respuesta del cliente, los filtros de seguridad y el enrutamiento de modelos:

1. **Activador y rebote (debounce) en el cliente**: A medida que escribe código, hace una pausa en una línea nueva o redacta un comentario descriptivo, la extensión del IDE espera un breve intervalo de rebote para no enviar una solicitud de red en cada pulsación individual. Si el archivo activo coincide con una regla de **exclusión de contenido** o tiene las completaciones deshabilitadas para ese lenguaje, el ciclo de vida se detiene de inmediato en el cliente sin transmitir código.
2. **Extracción de contexto local**: La extensión recopila el prefijo y el sufijo del archivo activo alrededor del cursor (para FIM), el nombre y el lenguaje del archivo, los símbolos o fragmentos relevantes de pestañas abiertas vecinas (omitiendo archivos excluidos) y cualquier instrucción personalizada o estado de Next Edit Suggestions aplicable.
3. **Transporte cifrado por HTTPS**: La solicitud viaja mediante TLS/HTTPS hacia el punto de conexión proxy de GitHub Copilot (`copilot-proxy.githubusercontent.com` para completaciones o `api.githubcopilot.com` para puntos de conexión de chat y agentes).
4. **Verificación del proxy y filtrado de seguridad entrante**: El proxy verifica su derecho de licencia y las políticas de la organización (como los modelos permitidos y la política de código público), bloquea los intentos de manipulación de prompts y aplica comprobaciones entrantes de toxicidad y datos personales.
5. **Enrutamiento de modelos e inferencia**: Copilot selecciona el modelo de ejecución según la superficie, su plan, las políticas del administrador y la selección del usuario:
   - Las completaciones en línea priorizan modelos de completación de **baja latencia** para que el texto fantasma se sienta instantáneo.
   - Chat y los agentes admiten selección explícita de modelos (como modelos de razonamiento o especializados en programación), **selección automática de modelos (Auto model selection)** (que elige automáticamente un modelo permitido adecuado) o **Copilot Fusion** (un enrutador y orquestador de modelos en tiempo de ejecución que elige modelos y patrones de ejecución para una tarea).
   - Los **modelos de utilidad** también se ejecutan automáticamente en segundo plano para tareas auxiliares como resumir o enrutar, mientras que los **modelos base y LTS** ofrecen a los equipos de Business y Enterprise mayor estabilidad de modelos.
6. **Posprocesamiento saliente**: Antes de devolver los tokens, la capa de seguridad elimina texto dañino, busca fallos de seguridad comunes (como XSS o inyección SQL) y ejecuta el filtro de coincidencia con código público de aproximadamente 150 caracteres cuando el bloqueo está habilitado.
7. **Renderización en el cliente y acción del desarrollador**: El IDE muestra la completación resultante como **texto fantasma** atenuado (o un marcador de salto de Next Edit Suggestion). El desarrollador pulsa `Tab` para aceptar todo, acepta palabra por palabra o línea por línea, edita el fragmento aceptado o sigue escribiendo para descartarlo.
8. El cliente puede enviar telemetría de uso. La política estándar de GitHub excluye los datos de Business y Enterprise del entrenamiento. Consulte por separado las reglas de retención de cada interfaz.

### Cómo amplían el bucle los ciclos de vida de Chat y Agente

A diferencia de las completaciones en línea de un solo turno, **Copilot Chat** y el **modo Agente** ejecutan un ciclo de vida multiturno o iterativo. En Chat, el historial de conversación, las menciones `@`, las variables `#file` y los resultados del índice del espacio de trabajo entran en el constructor de prompts junto con el mensaje del usuario. En el modo Agente o en Copilot CLI, el ciclo de vida se convierte en un bucle: el modelo puede devolver una **llamada a herramienta** (leer archivo, buscar en la base de código, ejecutar pruebas, llamar a un servidor MCP) en lugar de una respuesta final; después de que el usuario o la lista de permitidos aprueben la ejecución, la salida de la herramienta vuelve a entrar en la ventana de contexto y desencadena otra pasada de inferencia hasta que finaliza la tarea.

| Fase del ciclo de vida | Sugerencia en línea | Chat (modo Ask) | Modo Agente / CLI |
| --- | --- | --- | --- |
| Activador | Pausa tras pulsación o comentario | Envío explícito de mensaje | Envío de objetivo de alto nivel |
| Objetivo de latencia | Modelo de baja latencia inferior al segundo | Transmisión interactiva de tokens | Ejecución iterativa en múltiples pasos |
| Fuentes de contexto | Prefijo/sufijo (FIM), pestañas abiertas, tipo de archivo | Historial del hilo, referencias `@`/`#`, instrucciones | Búsqueda en repo, salidas de herramientas, MCP, instrucciones |
| Bucle de iteración | Una sola pasada (se reactiva en la siguiente edición) | Seguimientos multiturno dirigidos por el usuario | Bucle autónomo de llamadas a herramientas y corrección de pruebas |
| Conservación de entradas y salidas | Business y Enterprise no conservan por defecto las entradas y salidas del IDE | Consulte la política de la interfaz elegida | El almacenamiento de la sesión es independiente del entrenamiento |

## Cómo funciona en la práctica

Trace un evento concreto del ciclo de vida cuando un desarrollador escribe una función auxiliar en Go en VS Code e inspeccione qué ocurre si una completación desaparece o no se muestra.

```go
package retry

import "time"

// RetryWithBackoff retries fn up to maxAttempts with exponential backoff starting at baseDelay.
func RetryWithBackoff(maxAttempts int, baseDelay time.Duration, fn func() error) error {
	// cursor pauses here
}
```

Siga los puntos de control del ciclo de vida si desea verificar el comportamiento o diagnosticar la latencia:

1. **Comprobación del cliente**: Confirme que el icono de la barra de estado inferior está activo (sin barra diagonal de exclusión de contenido y sin deshabilitación por lenguaje para `go`).
2. **Activador y contexto**: Al pausar dentro de `RetryWithBackoff`, VS Code envía la firma de la función, el comentario, `package retry` y `import "time"` por HTTPS a `copilot-proxy.githubusercontent.com`.
3. **Pasada de modelo y filtro**: El modelo de completación de baja latencia genera el bucle `for attempt := 0; attempt < maxAttempts; attempt++`; las comprobaciones salientes confirman que no hay XSS/SQLi ni coincidencia bloqueada de aproximadamente 150 caracteres con código público.
4. **Texto fantasma y aceptación parcial**: El texto fantasma se renderiza en línea. Si solo desea la cabecera del bucle, use la aceptación parcial (`Ctrl + Right` en Windows/Linux o `Command + Right` en macOS) para aceptar palabra por palabra, o `Tab` para el bloque completo.
5. **Cancelación y reactivación**: Escribir un carácter que diverja del texto fantasma cancela o reemplaza la sugerencia de inmediato e inicia un nuevo ciclo de rebote.

Los desarrolladores también pueden inspeccionar el canal de salida **GitHub Copilot** en VS Code (`View > Output > GitHub Copilot` o `GitHub Copilot Chat`) para observar los tiempos de solicitud, los registros de cancelación al escribir rápido y los detalles de selección de modelo sin exponer código fuera de la estación de trabajo.

:::predict Una sugerencia de Go se pausa en el cursor y luego aparece como texto fantasma; al escribir un carácter que no coincide, la sugerencia se cancela, mientras que un archivo excluido del repositorio no envía ninguna solicitud de completado. ¿Qué etapas del ciclo de vida explican estas observaciones?

**Respuesta:** El cliente aplica un debounce al disparador y detiene el proceso localmente para un archivo excluido. En los demás casos, recopila el contexto, envía una solicitud para el procesamiento del modelo y muestra como texto fantasma una respuesta permitida; al escribir algo distinto, cancela la sugerencia anterior y puede iniciar un nuevo ciclo.
:::

:::warning Errores comunes
- **Escribir de forma continua sin pausar y preguntarse por qué parpadea el texto fantasma**: Escribir rápido cancela las solicitudes en vuelo con rebote antes de completar la renderización; haga una breve pausa después de una cabecera de función o un comentario.
- **Esperar que las sugerencias en línea se comporten como el modo Agente**: Las completaciones en línea realizan una predicción FIM de una sola pasada a partir del contexto abierto y no pueden ejecutar comandos de shell ni buscar en repositorios cerrados.
- **Ignorar la relación entre elección de modelo y latencia**: Seleccionar un modelo de razonamiento pesado para programación interactiva aumenta el tiempo de respuesta y el consumo de créditos de IA frente a la selección automática de modelos o los modelos de programación de baja latencia.
- **Olvidar que los archivos excluidos detienen el ciclo de vida localmente**: Cuando un archivo coincide con una exclusión de contenido, no se envía ninguna solicitud de completación para ese archivo y su contenido se omite en las solicitudes de otras pestañas.
- **Confundir la telemetría de cancelación con errores**: Escribir rápido genera cancelaciones normales de solicitudes en los registros del IDE a medida que instantáneas de pulsaciones anteriores son reemplazadas por otras más recientes.
:::

:::exam-lens Enfoque del examen
- Trace todos los pasos del **ciclo de vida de las sugerencias de código**: activador y comprobación de exclusión en el cliente, extracción de contexto local (FIM, pestañas abiertas), transporte HTTPS, proxy de Azure y filtros de seguridad entrantes, selección e inferencia del modelo, posprocesamiento saliente, renderización en el editor y bucle de retroalimentación de aceptación o rechazo.
- Explique cómo funciona el **enrutamiento de modelos** (selección `Auto` de modelos, **Copilot Fusion**, modelos de completación de baja latencia, modelos de razonamiento, modelos de utilidad y modelos LTS de Business/Enterprise).
- Contraste los ciclos de vida de completación en línea de una sola pasada con los ciclos de Chat multiturno y los ciclos iterativos de Agente con llamadas a herramientas.
- Sepa por qué escribir rápido cancela solicitudes en vuelo previas durante el intervalo de rebote.
:::

## Resumen

- Toda sugerencia en línea sigue un ciclo de vida estructurado desde el activador en el editor y el ensamblado del contexto local hasta el filtrado en el proxy, la inferencia del modelo, el posprocesamiento, la renderización y la telemetría de retroalimentación.
- Copilot elige o enruta entre modelos de baja latencia, razonamiento, utilidad y LTS según la superficie, el plan y la política del administrador.
- El filtrado saliente valida la seguridad y las reglas de código público antes de que el texto fantasma aparezca en el editor.
- Los modos Chat y Agente amplían el ciclo de vida con historial de conversación, herramientas del espacio de trabajo y MCP, y bucles de ejecución iterativos.
