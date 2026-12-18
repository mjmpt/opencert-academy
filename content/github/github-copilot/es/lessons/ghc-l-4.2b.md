---
id: ghc-l-4.2b
exam: github-copilot
lang: es
title: "Flujo de procesamiento del prompt y gestión del historial de chat"
summary: Gestione los hilos de conversación, el uso de la ventana de contexto, el historial de chat y las variables de contexto en GitHub Copilot para mejorar la relevancia y controlar el consumo de créditos de IA.
---

## Escenario

Un desarrollador abre una única ventana de Copilot Chat el lunes por la mañana para depurar un tiempo de espera de Redis, sigue usando exactamente el mismo hilo por la tarde para escribir políticas IAM de Terraform y luego pide a Copilot el martes por la mañana que refactorice un componente de tabla en React. Para el martes, las respuestas de Copilot incluyen misteriosamente terminología de reintentos de Redis en nombres de componentes React, se sienten lentas y consumen los créditos mensuales de IA el doble de rápido que las sesiones de sus compañeros. Usted debe explicar cómo utiliza el historial de chat el flujo de procesamiento del prompt y cómo gestionar los hilos con limpieza.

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

## Errores comunes

- **Usar un único hilo de chat interminable durante toda una semana**: Mezclar tareas no relacionadas contamina la atención entre dominios, provoca sugerencias de código irrelevantes e infla el uso de créditos de IA por turno.
- **Pegar repetidamente archivos de registro de 500 líneas en el historial de chat**: Los registros grandes pegados consumen miles de tokens en cada prompt de seguimiento; adjunte solo las líneas relevantes del fallo o delegue en un subagente.
- **Olvidar que los fragmentos de código obsoletos siguen en el historial tras editar el archivo**: Si refactoriza manualmente un archivo en el editor, los turnos anteriores del chat siguen conteniendo la versión antigua salvo que referencie el `#file` actualizado o empiece de cero.
- **Iniciar `/new` justo en mitad de una depuración iterativa**: Abandonar un hilo cuando en realidad quiere que Copilot corrija un error del paso anterior le obliga a volver a explicar todo el contexto previo desde cero.
- **Ignorar los indicadores de `/context` hasta que Copilot "olvida" restricciones**: Esperar a que desaparezcan las reglas provoca regresiones sutiles; reinicie de forma proactiva al cambiar de fase.

## Enfoque del examen

- Comprenda cómo entra el **historial de chat** en el flujo de procesamiento del prompt en cada turno posterior junto con las instrucciones del sistema, las instrucciones personalizadas y los resultados de herramientas.
- Explique por qué los hilos largos y multitema aumentan el procesamiento de tokens y el **consumo de créditos de IA** mientras introducen contaminación de contexto.
- Decida con precisión entre **continuar una conversación** (refinamiento o depuración iterativa de un mismo problema) e **iniciar una conversación nueva** (`/new` o `/clear` al cambiar de tarea).
- Identifique herramientas para comprobar y aislar el contexto (`/context`, indicador de ventana de contexto del IDE, menciones `#file`/`@`, `#runSubagent`).

## Resumen

- Cada prompt de seguimiento en Copilot Chat vuelve a procesar el historial de conversación relevante, las instrucciones y el contexto adjunto a través de la canalización del prompt.
- Continuar un hilo ayuda en la depuración iterativa y el refinamiento, mientras que cambiar de tarea requiere `/new` o `/clear` para mantener limpio el contexto y reducir el uso de créditos de IA.
- Inspeccione la capacidad de tokens con `/context` o el indicador de contexto del IDE, y adjunte archivos en vivo con menciones `#file` o `@` en lugar de pegar bloques de código obsoletos.
- Delegar búsquedas ruidosas de archivos a subagentes preserva el historial principal del chat para las decisiones de alto nivel.
