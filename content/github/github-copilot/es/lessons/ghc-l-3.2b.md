---
id: ghc-l-3.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.2
lang: es
title: Limitaciones de los LLM y de GitHub Copilot
summary: Comprenda las limitaciones arquitectónicas y prácticas de los modelos de lenguaje grandes y de GitHub Copilot, incluidos los límites
  de contexto, los cortes de entrenamiento, las pilas poco comunes y el no determinismo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/context-management
  title: Managing context for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - context window
  - measured in tokens
  - accumulates
- url: https://docs.github.com/en/copilot/responsible-use/chat
  title: 'Application card: GitHub Copilot Chat (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - not designed to answer non-coding questions
  - primary supported language
  - english
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/5-github-copilot-large-language-models
  title: GitHub Copilot Large Language Models (LLMs) (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - large language models
  - fine-tuning
  - training data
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
Un equipo de plataforma despliega GitHub Copilot en dos grupos: un equipo de frontend web que usa TypeScript y React, y un equipo de firmware embebido que usa un dialecto propietario interno de C junto con un SDK de RTOS lanzado el mes pasado. El equipo de frontend obtiene sugerencias sólidas, mientras que el de firmware informa funciones de API inventadas, respuestas inconsistentes entre ejecuciones y que Copilot olvida requisitos mencionados 20 mensajes atrás en un hilo largo de depuración. Usted debe explicar las limitaciones técnicas concretas de los LLM y de Copilot, y cómo las mitigan los equipos.
:::

## Lo que necesita saber

### Restricciones de la ventana de contexto de tokens

Un LLM no posee memoria de trabajo infinita. Cada interacción debe caber dentro de una **ventana de contexto** fija medida en **tokens** (palabras cortas o fragmentos de subpalabras). Ese presupuesto único contiene cuatro componentes que compiten entre sí:

1. **Instrucciones del sistema y esquemas de herramientas**: Siempre están presentes y consumen una línea base fija de tokens antes de que usted escriba nada.
2. **Prompts del usuario e instrucciones personalizadas**: Su solicitud actual más las instrucciones del repositorio o personales.
3. **Respuestas del modelo**: Cada explicación y bloque de código que Copilot generó anteriormente en el hilo.
4. **Llamadas a herramientas y salidas**: Lecturas de archivos, registros de terminal, resultados de búsqueda y respuestas MCP, que pueden consumir miles de tokens en un solo paso.

Cuando una sesión larga de chat o agente se acerca al techo de la ventana de contexto del modelo, los mensajes más antiguos quedan fuera o se compactan, lo que hace que Copilot "olvide" restricciones del inicio de la conversación. Los usuarios pueden inspeccionar la capacidad con `/context` en Copilot CLI o la aplicación Copilot, o mediante el círculo indicador de contexto en VS Code Chat.

### Cortes de conocimiento, sesgo de entrenamiento y lenguajes poco frecuentes

Dado que los LLM fundacionales se entrenan con instantáneas de texto y código públicos hasta una fecha de corte de entrenamiento:

- **SDK nuevos y API que cambian rápido**: Los frameworks o actualizaciones de versión mayor publicados tras el corte de entrenamiento de un modelo faltan en su memoria paramétrica, salvo que se proporcionen mediante documentación actual, herramientas MCP, Copilot Spaces o archivos de referencia abiertos.
- **Sesgo por lenguaje y framework**: Los lenguajes con amplia representación en repositorios de código abierto (Python, JavaScript, TypeScript, Go, C#, C++, Ruby, Java) logran mayor precisión que los DSL propietarios, lenguajes de mainframe o bibliotecas internas recientes.
- **Patrones previos obsoletos o inseguros**: Los modelos pueden recurrir por defecto a patrones heredados (por ejemplo, sintaxis antigua v1 de una biblioteca o demostraciones sin parametrizar) que aparecían con frecuencia en el código público histórico.

### Puntos ciegos entre repositorios y razonamiento estático

- **Visibilidad limitada fuera del contexto activo**: Las sugerencias en línea solo ven el archivo activo y las pestañas abiertas vecinas; no escanean automáticamente repositorios separados ni wikis internos privados a menos que usted los conecte de forma explícita mediante indexación del espacio de trabajo, Copilot Spaces, referencias `@` o servidores MCP.
- **Predicción probabilística frente a verificación en tiempo de ejecución**: Un LLM predice tokens siguientes plausibles; no puede demostrar matemáticamente la seguridad de concurrencia, medir la latencia real de consultas de base de datos ni conocer el estado real de producción salvo que un agente ejecute pruebas o consultas reales mediante herramientas aprobadas.
- **No determinismo**: Incluso con contexto idéntico, el muestreo probabilístico puede generar nombres de variables, manejo de errores o comportamientos en casos límite distintos entre ejecuciones.
- **Límites de alcance de Copilot Chat**: Copilot Chat está diseñado para desarrollo de software, programación, depuración y flujos de repositorios en lugar de conocimiento general ajeno a la programación, y su idioma principal compatible es el **inglés**.

| Categoría de limitación | Causa raíz en LLM / Copilot | Síntoma observable | Mitigación práctica |
| --- | --- | --- | --- |
| Ventana de contexto fija | Sistema, historial y registros de herramientas comparten un presupuesto finito de tokens | Copilot descarta restricciones iniciales en hilos largos | Ejecute `/new` al cambiar de tema; revise `/context`; use subagentes |
| Corte de datos de entrenamiento | Los pesos del modelo reflejan corpus públicos previos al corte | Copilot inventa o usa métodos antiguos de SDK | Pegue documentación actual, use `#file`, MCP o Copilot Spaces |
| Pila rara o propietaria | Representación escasa en datos públicos de entrenamiento | Errores de sintaxis o llamadas auxiliares alucinadas | Proporcione ejemplos few-shot y `.github/copilot-instructions.md` |
| Puntos ciegos entre repositorios | Las completaciones en línea solo inspeccionan el contexto local del editor | Duplica funciones auxiliares en lugar de usar la biblioteca compartida de la org | Indexe el espacio de trabajo, vincule Spaces o añada un servidor de documentación MCP |
| No determinismo | Muestreo probabilístico de tokens | Calidad de código distinta en ejecuciones repetidas | Aplique pruebas deterministas, linters y archivos de prompt |

## Cómo funciona en la práctica

Supere las limitaciones del equipo de firmware asignando a cada causa raíz un control explícito de contexto o flujo de trabajo en lugar de culpar al modelo.

Primero, elimine las alucinaciones por corte de entrenamiento y API propietarias suministrando firmas locales autorizadas dentro de `.github/instructions/firmware.instructions.md`:

```markdown
---
applyTo: "firmware/**/*.c"
---
- Target RTOS SDK v4.2 only.
- Use `rtos_mutex_acquire(handle, timeout_ms)` instead of deprecated `osMutexWait`.
- Never dynamically allocate heap memory (`malloc`/`free`) inside interrupt handlers.
- Follow the error-return convention in `include/rtos_status.h`.
```

Segundo, mantenga las sesiones largas de depuración dentro de límites saludables de tokens:

```text
# In Copilot CLI or Copilot app, inspect how full the context window is
/context

# When switching from SPI driver debugging to bootloader layout, start fresh
/new
```

En VS Code, observe el pequeño círculo de la ventana de contexto junto al cuadro de entrada de Chat. Siempre que una traza de pila o un registro de compilación grande ocupe la mayor parte de la ventana, delegue el análisis del registro a un subagente (`#runSubagent`) o abra un hilo nuevo adjuntando únicamente la función que falla y `#file:include/rtos_status.h`.

Tercero, recuerde que Copilot Chat no es un oráculo de propósito general fuera del desarrollo de software y funciona con mayor fiabilidad con prompts técnicos claros en inglés (preservando con precisión los identificadores de productos y de código).

### Convertir una limitación del modelo en un flujo de trabajo revisable

Los equipos de frontend y firmware disponen de evidencias diferentes. Aunque TypeScript y React aparecen mucho, aún pueden recibir sugerencias incorrectas; un dialecto C propietario y un SDK RTOS reciente proporcionan al modelo menos material conocido para sus predicciones. En ambos casos, quienes revisan deben comparar la sugerencia con las interfaces y pruebas del repositorio en lugar de tratar la fluidez como evidencia. Para la tarea de firmware, la fuente de verdad es la referencia versionada del SDK y las reglas documentadas del proyecto sobre asignación y valores de retorno.

Mantenga el prompt lo bastante pequeño como para conservar esas reglas. Adjunte la función que falla, el encabezado pertinente y el error conciso del compilador o la prueba. Si el indicador de contexto está casi lleno, resuma el estado relevante e inicie un hilo centrado en el problema en vez de arrastrar registros no relacionados. Después de implementar, ejecute las pruebas deterministas y comprobaciones estáticas del proyecto. Este flujo aborda la pérdida de contexto y las brechas de entrenamiento sin afirmar que un modelo pueda certificar por sí solo la seguridad de concurrencia, la seguridad de memoria o el comportamiento de un dispositivo en producción.

:::predict En un chat prolongado sobre firmware, el indicador de contexto está casi lleno después de varios registros de compilación y Copilot ha olvidado una restricción RTOS inicial. El SDK se publicó el mes pasado y no aparece en los archivos abiertos. ¿Qué dos limitaciones son visibles y qué debe proporcionar el equipo?

**Respuesta:** La ventana de contexto finita puede dejar fuera restricciones iniciales, y las brechas por fecha de corte del entrenamiento o por API poco común pueden producir llamadas inventadas al SDK. Inicie un hilo centrado en el problema con evidencia mínima y proporcione las firmas autorizadas y actuales del SDK en un archivo de instrucciones aplicable o en una referencia abierta; después, verifique el comportamiento con pruebas.
:::

```oca-lab
{
  "id": "ghc-l-3.2b-firmware-context-recovery",
  "type": "branch",
  "title": "Recuperar el contexto que falta para el firmware",
  "prompt": "Use la evidencia de la ventana de contexto y del SDK para elegir el siguiente paso acotado.",
  "trademark": "Ejercicio ilustrativo de administración y flujo de trabajo de GitHub Copilot con evidencia sintética.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El indicador de contexto está casi lleno después de varios registros de compilación extensos. Copilot ha dejado fuera el requisito inicial de no asignar memoria dinámica en los controladores de interrupción. ¿Qué acción recupera mejor la restricción antes de la siguiente solicitud?",
      "choices": [
        {
          "label": "Seguir añadiendo registros a la misma conversación para repetir el requisito antiguo en el historial.",
          "verdict": "avoid",
          "outcome": "Más historial compite por el mismo presupuesto de contexto finito y no recupera de forma fiable la restricción que se perdió.",
          "explain": "Reduzca el contexto acumulado y vuelva a indicar el requisito importante en la solicitud activa."
        },
        {
          "label": "Pedir a Copilot que deduzca la restricción a partir del nombre del SDK propietario.",
          "verdict": "avoid",
          "outcome": "Las limitaciones de lenguajes poco comunes y bibliotecas privadas descritas en esta lección implican que el modelo quizá no conozca esa regla solo por el nombre.",
          "explain": "Proporcione explícitamente la restricción y la interfaz autorizadas."
        },
        {
          "label": "Inicie un hilo centrado en la función que falla y el encabezado de estado pertinente, y repita la restricción de no asignar memoria.",
          "verdict": "best",
          "outcome": "La nueva solicitud contiene poco contexto pertinente y deja explícita la regla crítica.",
          "explain": "Un contexto nuevo y mínimo ayuda cuando el historial extenso ha desplazado una restricción inicial.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "La firma actual del nuevo SDK no está presente en la instantánea de entrenamiento del modelo ni en el contexto abierto. ¿Qué debe añadir el equipo antes de pedir la implementación?",
      "choices": [
        {
          "label": "Escribir una solicitud más larga que afirme que la API es obvia.",
          "verdict": "avoid",
          "outcome": "Decir que una API no disponible o propietaria es obvia no proporciona su firma ni su contrato.",
          "explain": "Adjunte la referencia real o ejemplos en vez de basarse en una afirmación."
        },
        {
          "label": "Pedir una respuesta segura y confiada sin mencionar la versión del SDK.",
          "verdict": "avoid",
          "outcome": "La confianza no resuelve la incertidumbre de versión ni demuestra que exista una llamada supuesta.",
          "explain": "Indique el SDK de destino y proporcione su interfaz compatible actual."
        },
        {
          "label": "La firma actual y autorizada de la API y las instrucciones locales aplicables; después, pruebas para el comportamiento esperado.",
          "verdict": "best",
          "outcome": "El prompt aporta evidencia actual y la implementación todavía debe superar comprobaciones deterministas.",
          "explain": "Proporcione referencias actuales para cubrir las brechas de fecha de corte y verifique el comportamiento de ejecución de forma independiente."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Permanecer en un único hilo de chat de 50 turnos entre múltiples funcionalidades**: Los registros de compilación acumulados y los fragmentos antiguos expulsan las reglas iniciales fuera de la ventana de contexto e inflan el uso de créditos de IA.
- **Asumir que Copilot conoce automáticamente bibliotecas privadas de la empresa en otros repositorios**: Salvo que los conecte mediante Spaces, MCP o pestañas abiertas, Copilot tiene visibilidad cero sobre repositorios separados.
- **Esperar respuestas idénticas a partir de prompts idénticos**: El no determinismo implica que los archivos de prompt y las instrucciones personalizadas guían el estilo, mientras que las pruebas automatizadas deben verificar el comportamiento siempre.
- **Usar Copilot Chat para asesoramiento comercial o legal ajeno a la programación**: Copilot Chat está explícitamente limitado fuera de los temas ajenos al código y no puede sustituir a especialistas legales, de cumplimiento o de dominio.
- **Ignorar la selección de modelo al abordar razonamiento profundo frente a completación rápida**: Elegir un modelo de completación pequeño y rápido para razonamiento complejo de arquitectura multiarchivo aumenta los errores, mientras que los modelos de razonamiento pesado añaden latencia a ediciones simples.
:::

:::exam-lens Enfoque del examen
- Identifique los componentes que compiten dentro de una **ventana de contexto de tokens** (instrucciones del sistema, esquemas de herramientas, prompts del usuario, respuestas del modelo, salidas de herramientas) y por qué las sesiones largas degradan la precisión.
- Explique los **cortes de datos de entrenamiento**, el **sesgo por lenguaje y framework**, los **puntos ciegos entre repositorios** y el **no determinismo**.
- Reconozca el alcance previsto de Copilot Chat (tareas de programación, inglés como idioma principal compatible) y por qué los LLM no pueden verificar el comportamiento en tiempo de ejecución sin ejecutar pruebas o herramientas.
- Elija la solución adecuada para cada limitación (`/new` o `/context` para el agotamiento de la ventana, ejemplos few-shot o instrucciones personalizadas para SDK poco frecuentes, Spaces o MCP para contexto externo).
:::

## Resumen

- Todo modelo de Copilot opera dentro de una ventana de contexto de tokens fija compartida entre instrucciones, historial de conversación y resultados de herramientas.
- Los LLM tienen cortes de entrenamiento, logran mejores resultados en lenguajes ampliamente representados y se comportan de forma no determinista.
- Sin contexto explícito (archivos abiertos, Spaces, indexación, MCP o instrucciones personalizadas), Copilot no puede ver repositorios externos ni SDK recién lanzados.
- Los desarrolladores compensan los límites de los LLM mediante una gestión concisa del contexto, ejemplos, subagentes acotados y pruebas automatizadas deterministas.
