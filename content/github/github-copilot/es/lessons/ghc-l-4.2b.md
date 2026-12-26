---
id: ghc-l-4.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.2
lang: es
title: Flujo de procesamiento del prompt y gestión del historial de chat
summary: Gestione los hilos de conversación, el uso de la ventana de contexto, el historial de chat y las variables de contexto en GitHub Copilot
  para mejorar la relevancia y controlar el consumo de créditos de IA.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/optimize-chat-usage
  title: Optimize GitHub Copilot Chat context to reduce AI credit usage (GitHub Docs)
  checked: 2026-12-18
  expect:
  - continue a conversation
  - start a new conversation
  - ai credits usage
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/context-management
  title: Managing context for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /context
  - context window
  - conversation history
- url: https://docs.github.com/en/copilot/reference/chat-cheat-sheet
  title: GitHub Copilot Chat cheat sheet (GitHub Docs)
  checked: 2026-12-18
  expect:
  - /clear
  - /new
  - '@ mentions'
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
Un desarrollador abre una única ventana de Copilot Chat el lunes por la mañana para depurar un tiempo de espera de Redis, sigue usando exactamente el mismo hilo por la tarde para escribir políticas IAM de Terraform y luego pide a Copilot el martes por la mañana que refactorice un componente de tabla en React. Para el martes, las respuestas de Copilot incluyen misteriosamente terminología de reintentos de Redis en nombres de componentes React, se sienten lentas y consumen los créditos mensuales de IA el doble de rápido que las sesiones de sus compañeros. Usted debe explicar cómo utiliza el historial de chat el flujo de procesamiento del prompt y cómo gestionar los hilos con limpieza.
:::

## Lo que necesita saber

### Cómo usa el historial de chat el flujo de procesamiento del prompt

Cada vez que envía un mensaje en Copilot Chat (en un IDE, Copilot CLI, la aplicación Copilot o en GitHub.com), Copilot no lee solo su frase más reciente. Su constructor de prompts empaqueta:

1. **Instrucciones del sistema y definiciones de herramientas** (sobrecarga fija).
2. **Instrucciones personalizadas activas** (personales, de repositorio, específicas de ruta).
3. **Historial de conversación acumulado** (prompts previos del usuario, respuestas de Copilot y resultados de llamadas a herramientas de turnos anteriores del mismo hilo).
4. **Adjuntos explícitos y variables de contexto** (menciones `@`, `#file`, `#selection` o selección activa en el editor).
5. **Su nuevo prompt**.

Ese paquete combinado viaja a través del proxy de Azure y los filtros de seguridad hasta el modelo en **cada turno posterior**. A medida que un hilo crece, se vuelven a procesar más tokens en cada prompt, lo que afecta directamente a tres métricas operativas:

- **Relevancia y relación señal-ruido**: Código obsoleto, trazas de error anteriores o diseños descartados de turnos previos permanecen dentro de la ventana de contexto y sesgan las nuevas respuestas (lo que se conoce como contaminación de contexto).
- **Agotamiento de la ventana de contexto**: Una vez que el hilo se acerca al límite de tokens del modelo, los turnos anteriores se compactan o descartan, o Copilot pierde el foco sobre las restricciones iniciales.
- **Créditos de IA y latencia**: Los hilos de conversación más largos requieren procesar más tokens por prompt, lo que puede aumentar tanto la latencia de respuesta como el consumo de créditos de IA de GitHub.

### Cuándo continuar un hilo frente a empezar de cero

GitHub ofrece pautas operativas claras sobre el ciclo de vida de los hilos de chat:

- **Continúe la misma conversación** cuando su siguiente prompt dependa genuinamente de mensajes anteriores de ese hilo: refinar código que Copilot acaba de generar, iterar sobre una misma traza de error o actualizar un plan compartido de diseño o pruebas.
- **Inicie una conversación nueva (`/new` o `/clear`)** en cuanto cambie de tarea o problema: terminar una funcionalidad e iniciar otra, pasar de código de backend a documentación de lanzamiento o notar que el hilo arrastra intentos fallidos obsoletos.
- **Compruebe la capacidad de contexto de forma proactiva**: Ejecute `/context` en Copilot CLI o en la aplicación GitHub Copilot, o vigile el círculo de uso de contexto junto al cuadro de entrada de chat en VS Code. En sesiones largas, resuma las decisiones confirmadas en un artefacto o archivo de plan limpio y luego inicie un hilo nuevo referenciando únicamente ese artefacto.

### Inyección precisa de contexto (menciones `@`, variables `#` y subagentes)

En lugar de pegar archivos completos en el historial del chat o esperar que Copilot los recuerde de hace 15 turnos, adjunte contexto dirigido solo cuando sea necesario:

- **Comandos de barra para higiene de hilos**: Use `/new` para iniciar una conversación limpia, `/clear` para borrar el historial del chat, `/rename` para etiquetar un hilo útil que planee revisar y `/delete` para eliminar hilos obsoletos.
- **Menciones `@` y variables `#`**: Adjunte archivos exactos, incidencias, solicitudes de incorporación de cambios o participantes del espacio de trabajo (`@workspace`, `#file:path`, `#selection`) para que Copilot obtenga el estado actual del archivo bajo demanda en lugar de depender de copias obsoletas en el chat.
- **Delegue investigación ruidosa a subagentes (`#runSubagent`)**: Cuando una tarea requiera leer registros enormes o múltiples archivos, delegue esa consulta a un subagente aislado para que los volcados de archivos sin procesar nunca inflen su historial principal de chat.

| Situación | Acción recomendada | Comando o control | Por qué ayuda |
| --- | --- | --- | --- |
| Iterar sobre el mismo error o función | Continuar el hilo actual | Responder en el hilo | Mantiene el contexto del error sin volver a explicar antecedentes |
| Cambiar a otra funcionalidad o área del repo | Iniciar un hilo nuevo | `/new` o `/clear` | Elimina el sesgo obsoleto y reduce tokens procesados por turno |
| El hilo se siente lento o se acerca al límite | Inspeccionar uso de contexto; resumir y reiniciar | `/context` (CLI/app) o indicador circular del IDE | Evita el truncamiento silencioso de instrucciones |
| Necesitar código actual exacto sin copias viejas | Adjuntar archivo o selección en vivo | `#file:...`, `#selection` o mención `@` | Suministra el estado autorizado sin turnos extra |
| Análisis pesado de registros o auditoría multiarchivo | Delegar a contexto aislado | `#runSubagent` o `/fleet` | Mantiene salidas brutas de herramientas fuera del historial principal |

## Cómo funciona en la práctica

Siga un flujo limpio de higiene de hilos durante una jornada de sprint multitarea para que el historial de chat siga siendo preciso y los costes de tokens permanezcan bajos.

Suponga que acaba de diagnosticar un tiempo de espera de Redis en el Hilo A. Antes de iniciar el trabajo de IAM en Terraform:

1. Si desea conservar el diagnóstico de Redis para consulta posterior, cámbiele el nombre en lugar de reutilizarlo:

```text
/rename Redis timeout root cause
```

2. Abra una conversación nueva para que la lógica de reintentos de Redis nunca se filtre en la generación de políticas IAM:

```text
/new
```

3. Inyecte solo los archivos exactos necesarios para la tarea nueva usando variables `#file` (en VS Code) o rutas de archivo `@` (en Copilot CLI), junto con un prompt enfocado:

```text
Review #file:infra/iam/copilot-runner.tf and #file:docs/least-privilege-policy.md.
Propose the minimal IAM permissions needed for read-only S3 artifact downloads, and list any overly broad wildcards to remove.
```

4. Durante una sesión larga de depuración en Copilot CLI o la aplicación Copilot, supervise la presión de tokens antes de que la calidad se degrade:

```text
/context
```

Si `/context` muestra que la ventana se está llenando con registros extensos del compilador, pida a Copilot que resuma los hallazgos confirmados en una lista breve de verificación, ejecute `/new` y pegue o referencie esa lista concisa como estado inicial limpio.

### Diagnóstico guiado: recuperar el contexto tras cambiar de tarea

Un hilo aporta contexto de trabajo útil, pero su historial puede inducir a error cuando el desarrollador cambia de proyecto. Aquí, el último mensaje trata de un componente React, mientras que los anteriores tratan de un tiempo de espera de Redis y permisos de Terraform. Si una respuesta nueva menciona una política de reintentos o roles de IAM que no aparecen en la solicitud actual, tómalo como indicio de que el contexto anterior puede estar influyendo. No copies la sugerencia solo porque suene convincente.

Identifica la tarea actual y las pruebas necesarias. Si es una tarea distinta, usa /new o /clear y adjunta solo los archivos necesarios para la nueva pregunta. Si sigue siendo el mismo cambio de React, vuelve a indicar el objetivo actual y adjunta el componente o la selección pertinente con #file. /context puede ayudar a revisar qué contexto se está proporcionando. Un hilo nuevo no elimina la necesidad de revisar la respuesta; reduce el historial irrelevante y facilita inspeccionar la solicitud activa.

Una buena solicitud indica qué comportamiento del componente debe mantenerse, qué cambio se pide y cuáles son los casos límite esperados. No debe pedirle a Copilot que deduzca los requisitos del producto de una conversación anterior sobre Redis. Si tras iniciar un hilo limpio la respuesta sigue mencionando infraestructura ajena, detente y acota más el contexto adjunto. Esto permite comprobar si la solicitud está bien delimitada; no garantiza el aislamiento.

:::predict Evidencia: se solicita modificar un componente React, pero el borrador de Copilot recomienda cambiar los reintentos de Redis y menciona un rol de Terraform de mensajes anteriores. ¿Debe el desarrollador seguir editando a partir de esta respuesta y cuál es el mejor paso siguiente?
No. Las referencias ajenas a Redis y Terraform indican que el contexto activo no coincide con la tarea del componente. Para una tarea distinta, inicia un hilo nuevo; si corresponde al mismo trabajo, vuelve a especificar el objetivo del componente y adjunta solo el contexto pertinente. Después, revisa la nueva sugerencia según el comportamiento solicitado.
:::

```oca-lab
{
  "id": "ghc-4-2b-context-triage",
  "type": "branch",
  "title": "Elige el contexto pertinente después de cambiar de tarea",
  "prompt": "Informe sintético: un chat abierto incluye un análisis de un tiempo de espera de Redis y una conversación sobre roles de Terraform. El ticket ahora solicita un cambio en un componente React y el primer borrador menciona permisos de IAM. Elige una acción segura para el contexto y luego decide qué aportar para la tarea del componente.",
  "trademark": "Ejercicio ilustrativo del flujo de trabajo de GitHub Copilot con evidencia sintética del equipo.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El historial contiene detalles de Redis y Terraform, pero el ticket actual trata de React. ¿Qué debe hacerse primero?",
      "choices": [
        {
          "label": "Iniciar un hilo nuevo para la tarea independiente de React.",
          "verdict": "best",
          "outcome": "La tarea cambió, así que un hilo nuevo quita el historial ajeno de la solicitud activa.",
          "explain": "Usa una conversación nueva para una tarea independiente.",
          "next": "second"
        },
        {
          "label": "Continuar el mismo chat y aceptar la sugerencia de IAM porque es detallada.",
          "verdict": "avoid",
          "outcome": "El texto ajeno sobre IAM indica que el contexto obsoleto de la tarea podría estar influyendo en la respuesta.",
          "explain": "El nivel de detalle no hace que una sugerencia sea pertinente."
        },
        {
          "label": "Pegar todo el historial de Redis y Terraform en la solicitud sobre el componente.",
          "verdict": "avoid",
          "outcome": "Esto agrega contexto irrelevante y dificulta evaluar la solicitud actual.",
          "explain": "Limita el contexto a la evidencia necesaria para la tarea."
        }
      ]
    },
    "second": {
      "prompt": "El hilo nuevo está abierto. ¿Qué debe proporcionar el desarrollador?",
      "choices": [
        {
          "label": "Adjuntar el componente con #file e indicar el comportamiento y las restricciones deseados.",
          "verdict": "best",
          "outcome": "La solicitud se limita al archivo actual e indica qué debe conservar el cambio.",
          "explain": "Aporta contexto pertinente y requisitos explícitos."
        },
        {
          "label": "Pedirle a Copilot que deduzca los requisitos del hilo anterior.",
          "verdict": "avoid",
          "outcome": "Un hilo nuevo no contiene ese historial y los requisitos inferidos siguen sin especificarse.",
          "explain": "Indica directamente la solicitud actual."
        },
        {
          "label": "Adjuntar todos los archivos para que Copilot decida cuáles importan.",
          "verdict": "avoid",
          "outcome": "Un contexto demasiado amplio puede añadir archivos irrelevantes y dificultar la revisión.",
          "explain": "Adjunta el conjunto más pequeño de archivos que resulte útil."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar un único hilo de chat interminable durante toda una semana**: Mezclar tareas no relacionadas contamina la atención entre dominios, provoca sugerencias de código irrelevantes e infla el uso de créditos de IA por turno.
- **Pegar repetidamente archivos de registro de 500 líneas en el historial de chat**: Los registros grandes pegados consumen miles de tokens en cada prompt de seguimiento; adjunte solo las líneas relevantes del fallo o delegue en un subagente.
- **Olvidar que los fragmentos de código obsoletos siguen en el historial tras editar el archivo**: Si refactoriza manualmente un archivo en el editor, los turnos anteriores del chat siguen conteniendo la versión antigua salvo que referencie el `#file` actualizado o empiece de cero.
- **Iniciar `/new` justo en mitad de una depuración iterativa**: Abandonar un hilo cuando en realidad quiere que Copilot corrija un error del paso anterior le obliga a volver a explicar todo el contexto previo desde cero.
- **Ignorar los indicadores de `/context` hasta que Copilot "olvida" restricciones**: Esperar a que desaparezcan las reglas provoca regresiones sutiles; reinicie de forma proactiva al cambiar de fase.
:::

:::exam-lens Enfoque del examen
- Comprenda cómo entra el **historial de chat** en el flujo de procesamiento del prompt en cada turno posterior junto con las instrucciones del sistema, las instrucciones personalizadas y los resultados de herramientas.
- Explique por qué los hilos largos y multitema aumentan el procesamiento de tokens y el **consumo de créditos de IA** mientras introducen contaminación de contexto.
- Decida con precisión entre **continuar una conversación** (refinamiento o depuración iterativa de un mismo problema) e **iniciar una conversación nueva** (`/new` o `/clear` al cambiar de tarea).
- Identifique herramientas para comprobar y aislar el contexto (`/context`, indicador de ventana de contexto del IDE, menciones `#file`/`@`, `#runSubagent`).
:::

## Resumen

- Cada prompt de seguimiento en Copilot Chat vuelve a procesar el historial de conversación relevante, las instrucciones y el contexto adjunto a través de la canalización del prompt.
- Continuar un hilo ayuda en la depuración iterativa y el refinamiento, mientras que cambiar de tarea requiere `/new` o `/clear` para mantener limpio el contexto y reducir el uso de créditos de IA.
- Inspeccione la capacidad de tokens con `/context` o el indicador de contexto del IDE, y adjunte archivos en vivo con menciones `#file` o `@` en lugar de pegar bloques de código obsoletos.
- Delegar búsquedas ruidosas de archivos a subagentes preserva el historial principal del chat para las decisiones de alto nivel.
