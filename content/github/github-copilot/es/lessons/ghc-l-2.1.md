---
id: ghc-l-2.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.1
lang: es
title: Habilitación de GitHub Copilot en el IDE y activación de sugerencias
summary: Instale y habilite GitHub Copilot en los IDE compatibles y active autocompletados en línea, Next Edit Suggestions, modos de chat, CLI
  integrada y agent mode.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-in-ides
  title: GitHub Copilot in IDEs (GitHub Docs)
  checked: 2026-12-18
  expect:
  - code suggestions
  - agent mode
  - jetbrains
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/chat-in-ide
  title: Asking GitHub Copilot questions in your IDE (GitHub Docs)
  checked: 2026-12-18
  expect:
  - ask mode
  - agent mode
  - plan mode
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot/configure-in-ide
  title: Configuring GitHub Copilot in your environment (GitHub Docs)
  checked: 2026-12-18
  expect:
  - enable or disable github copilot
  - status icon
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
Un equipo de plataforma empresarial da soporte a desarrolladores distribuidos entre Visual Studio Code, IntelliJ IDEA, Visual Studio y Xcode. Después de asignar puestos de Copilot Business, llegan tickets al servicio de asistencia: un desarrollador quiere desactivar los autocompletados únicamente para archivos Markdown, otro no ve la opción `Agent` en el selector de modo de chat y un tercero quiere saber cuándo usar texto fantasma en línea frente a chat o CLI integrada. Necesita una guía clara de incorporación que cubra la habilitación en el IDE, la configuración y cada superficie de activación.
:::

## Lo que necesita saber

### IDE compatibles y habilitación de GitHub Copilot

GitHub Copilot se integra en los principales editores de escritorio mediante extensiones o complementos oficiales, incluidos Visual Studio Code, Visual Studio, los IDE de JetBrains (como IntelliJ IDEA, PyCharm, WebStorm, GoLand, Rider y Android Studio), Eclipse, Xcode y Neovim. La profundidad de las funciones varía entre editores según se documenta en la matriz de funciones de GitHub Copilot: VS Code y Visual Studio admiten el conjunto más amplio de capacidades, mientras que Neovim se centra en el autocompletado de código.

Habilitar Copilot en un IDE requiere cuatro requisitos previos:

1. Un derecho de uso activo de Copilot: Copilot Free (sujeto a límites mensuales de autocompletados y créditos), Copilot Student, un plan individual de pago (Pro, Pro+, Max) o un puesto asignado por una organización de Copilot Business o Copilot Enterprise.
2. Una versión de IDE compatible y actualizada. Las extensiones de IDE antiguas pueden fallar al comunicarse con los endpoints del backend de Copilot.
3. La extensión o el complemento oficial de GitHub Copilot instalado desde el marketplace del IDE.
4. Autenticación OAuth en GitHub.com (o su subdominio empresarial GHE.com para Enterprise Managed Users) dentro del editor, siempre que las políticas de la organización permitan ese IDE.

Una vez iniciada la sesión, el icono de estado de Copilot en la barra de estado inferior del editor muestra el estado en vivo. Al hacer clic en el icono de estado puede activar o desactivar los autocompletados de forma global o deshabilitarlos únicamente para el lenguaje del archivo actual (por ejemplo, desactivar el autocompletado en `markdown` o `plaintext` mientras mantiene habilitados Python y TypeScript). En los IDE de JetBrains, las preferencias avanzadas se encuentran en **Settings > Tools > GitHub Copilot**; en VS Code, la configuración vive bajo los espacios de nombres `github.copilot.*` y `chat.*`.

### Activación de Copilot en las superficies del IDE

Los desarrolladores interactúan con Copilot en el IDE a través de cinco mecanismos de activación distintos, cada uno adecuado para un alcance de trabajo diferente.

- **Sugerencias de código en línea (texto fantasma)**: A medida que escribe código o comentarios en lenguaje natural (`// find all images without alternate text`), Copilot muestra autocompletados atenuados en el cursor. Presione `Tab` para aceptar toda la sugerencia, acepte palabra por palabra o línea por línea mediante atajos del editor, descarte con `Esc` o alterne entre alternativas cuando estén disponibles.
- **Next Edit Suggestions (NES)**: En lugar de predecir solo texto en la posición del cursor, Copilot predice tanto *dónde* corresponde su siguiente edición dentro del archivo como *cuál* debe ser esa edición (inserciones, modificaciones o eliminaciones), lo que le permite saltar por ediciones posteriores como actualizar invocadores tras cambiar la firma de una función.
- **Copilot Chat (Ask mode e Inline Chat)**: Abra el panel dedicado de Chat para hacer preguntas sobre archivos abiertos y la arquitectura del espacio de trabajo, o abra Inline Chat directamente en un bloque seleccionado para refactorizar o explicar código en el lugar. En el selector de modo de chat, **Ask mode** responde preguntas y sugiere código sin modificar archivos automáticamente.
- **Plan mode y Agent mode**: Cambiar el selector de modo a **Plan mode** indica a Copilot que inspeccione el código base con herramientas de solo lectura y redacte un plan de implementación estructurado antes de tocar archivos. Cambiar a **Agent mode** permite que Copilot decida de forma autónoma qué archivos leer y editar, transmita cambios en varios archivos, ejecute comandos de terminal (pendientes de su aprobación salvo configuración distinta) e itere hasta que pasen las pruebas. Si falta **Agent** en el menú desplegable, un administrador de organización o empresa deshabilitó esa política o la versión del IDE necesita actualización.
- **Terminal integrada y Copilot CLI**: Dentro de la terminal integrada del IDE, los desarrolladores pueden lanzar `copilot` directamente para flujos de trabajo de agente nativos en terminal junto con el editor, las pruebas y el depurador.

| Superficie de activación en el IDE | Cómo se activa | Más adecuada para | Quién aplica los cambios |
| --- | --- | --- | --- |
| Sugerencias en línea | Escribir código o comentarios en lenguaje natural; pulsar `Tab` | Líneas individuales, código repetitivo, patrones frecuentes, TDD rápido | El desarrollador acepta o ignora de inmediato |
| Next Edit Suggestions | Aceptar la ubicación y el diff de edición predichos | Propagar ediciones de firma o tipos en un archivo | El desarrollador avanza y acepta ediciones |
| Inline Chat | Seleccionar código e invocar el atajo de chat en línea | Refactorización dirigida, docstring o corrección en un bloque | El desarrollador revisa el diff en línea |
| Vista Chat (Ask / Plan) | Abrir barra lateral de Chat; seleccionar `Ask` o `Plan` | Preguntas y respuestas sobre el código, compromisos de arquitectura, planes previos | El desarrollador copia fragmentos o aprueba el plan |
| Agent mode | Seleccionar `Agent` en el desplegable de chat | Tareas multipaso que requieren ediciones y ejecución en terminal | Copilot edita; el desarrollador revisa y aprueba comandos |
| Copilot CLI integrada | Ejecutar `copilot` en la terminal del IDE | Generación de scripts, diagnóstico de shell, tareas de Git y PR | Copilot CLI solicita confianza en directorio y herramientas |

## Cómo funciona en la práctica

Siga este flujo paso a paso de configuración y verificación de activación al incorporar a un desarrollador en Visual Studio Code o en un IDE de JetBrains.

Primero, instale la extensión e inicie sesión:

```sh
# Install the GitHub Copilot Chat extension in VS Code from the command line
code --install-extension GitHub.copilot-chat
```

En los IDE de JetBrains, abra **Settings > Plugins**, busque **GitHub Copilot**, instale el complemento, reinicie el IDE y complete el flujo OAuth en el navegador desde el icono de estado de Copilot en la esquina inferior derecha.

Segundo, personalice la habilitación por lenguaje en `settings.json` de VS Code para que los archivos de texto permanezcan sin distracciones mientras los archivos de código mantienen activas las sugerencias en línea:

```json
{
  "github.copilot.enable": {
    "*": true,
    "markdown": false,
    "plaintext": false,
    "yaml": true
  },
  "github.copilot.nextEditSuggestions.enabled": true
}
```

Tercero, verifique todas las rutas de activación en un módulo pequeño:

1. **Autocompletado en línea**: Abra un archivo fuente, escriba un comentario descriptivo encima de una función vacía (`// Parse ISO-8601 timestamps and return UTC epoch seconds`), haga una breve pausa y presione `Tab` cuando aparezca el texto fantasma.
2. **Inline Chat y Ask mode**: Resalte una función, abra Inline Chat para pedir manejo explícito de errores o abra la vista de Chat en modo **Ask** y referencie `#file` para preguntar cómo la llaman los invocadores.
3. **Agent mode**: Cambie el desplegable de modo de chat a **Agent**, pida a Copilot que agregue validación de entradas y ejecute la suite de pruebas del proyecto, confirme cada comando de terminal propuesto antes de que se ejecute e inspeccione los diffs de archivos transmitidos antes de conservarlos.
4. **CLI en terminal integrada**: Abra la terminal del IDE y ejecute `copilot` para confirmar que el acceso de terminal funciona con la misma suscripción.

Si `Agent` no aparece en el menú desplegable de modo, inspeccione tanto la versión de la extensión del IDE como la página **Copilot Policies** de su organización en GitHub.com antes de diagnosticar ajustes locales.

:::predict Evidencia: un desarrollador quiere desactivar las sugerencias solo en Markdown, mientras que otro no ve el modo Agent después de iniciar sesión. ¿Qué comprobaciones distinguen ambos problemas?
Respuesta: desactive las completaciones para el lenguaje Markdown en vez de hacerlo globalmente; para Agent, verifique la versión del IDE y de la extensión, y pida al administrador que compruebe la política de la organización.
:::

```oca-lab
{
  "id": "ghc-l-2.1-ide-onboarding",
  "type": "branch",
  "title": "Resolver dos informes de incorporación al IDE",
  "prompt": "Use los informes sintéticos de los desarrolladores para elegir el ajuste específico y la escalación correcta.",
  "start": "language",
  "nodes": {
    "language": {
      "prompt": "Un desarrollador quiere sugerencias insertadas en TypeScript, pero no en Markdown. ¿Qué alcance de configuración coincide con la solicitud?",
      "choices": [
        {
          "label": "Desactivar Copilot globalmente desde el icono de estado.",
          "verdict": "avoid",
          "outcome": "Las sugerencias también se detienen en TypeScript.",
          "explain": "La desactivación global es más amplia de lo que pidió el usuario."
        },
        {
          "label": "Desactivar las completaciones de Copilot para el lenguaje Markdown y mantener habilitados los ajustes de los demás lenguajes.",
          "verdict": "best",
          "outcome": "Markdown queda en silencio y las sugerencias de TypeScript siguen disponibles.",
          "explain": "El control por lenguaje coincide con el alcance solicitado.",
          "next": "agent"
        },
        {
          "label": "Desinstalar la extensión y volver a instalarla para todos los lenguajes.",
          "verdict": "avoid",
          "outcome": "No se configura la preferencia específica.",
          "explain": "Use el control de activación por lenguaje."
        }
      ]
    },
    "agent": {
      "prompt": "Un segundo desarrollador ya inició sesión, pero Agent no aparece en el selector de modos del chat. ¿Qué debe comprobar la mesa de ayuda antes de cambiar ajustes no relacionados?",
      "choices": [
        {
          "label": "Suponer que falló la autenticación y pedir el token de acceso del desarrollador.",
          "verdict": "avoid",
          "outcome": "Se solicitan credenciales sensibles sin evidencia que lo justifique.",
          "explain": "El desarrollador ya inició sesión; compruebe la compatibilidad del cliente y la política."
        },
        {
          "label": "Comprobar que el IDE y la extensión de Copilot estén actualizados y pedir al administrador que verifique la política de la organización.",
          "verdict": "best",
          "outcome": "Se comprueban directamente las causas del cliente y de la política.",
          "explain": "Un modo oculto puede deberse a la versión del cliente o a una política del administrador."
        },
        {
          "label": "Habilitar todas las herramientas de terminal para que aparezca la opción Agent.",
          "verdict": "avoid",
          "outcome": "Un cambio amplio de permisos no aclara por qué falta el modo.",
          "explain": "Los permisos de herramientas y la disponibilidad de modos son controles distintos."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Ejecutar un IDE o una extensión de Copilot desactualizados**: Las versiones antiguas de la extensión pierden compatibilidad con los endpoints de Copilot y carecen de superficies recientes como Agent mode o Next Edit Suggestions.
- **Deshabilitar Copilot globalmente en lugar de por lenguaje**: Hacer clic en **Disable Completions** globalmente desactiva las sugerencias en todas partes cuando solo quería silenciar notas en Markdown o texto plano.
- **Usar Agent mode para ediciones triviales de una línea**: Agent mode orquesta llamadas a herramientas en varios pasos y consume créditos de IA más rápido que los autocompletados en línea; use texto fantasma en línea o Ask mode para ediciones pequeñas y localizadas.
- **Confundir la ausencia de Agent mode con un fallo local**: Las políticas de organización y empresa pueden ocultar Agent mode o las herramientas MCP incluso cuando la extensión está instalada y con sesión iniciada.
- **Ignorar las diferencias de autenticación empresarial en GHE.com**: Los desarrolladores que usan Enterprise Managed Users en `*.ghe.com` deben configurar el endpoint del host empresarial antes de iniciar sesión en lugar de autenticarse en el `github.com` personal.
:::

:::exam-lens Enfoque del examen
- Conozca los IDE compatibles (VS Code, Visual Studio, IDE de JetBrains, Eclipse, Xcode, Neovim) y reconozca que la disponibilidad de funciones varía según el editor.
- Distinga cómo alternar Copilot globalmente frente a un lenguaje específico usando el icono de estado o la configuración del IDE.
- Relacione cada superficie de activación del IDE (sugerencias en línea, Next Edit Suggestions, Ask mode, Plan mode, Agent mode, CLI integrada) con el alcance de tarea adecuado.
- Identifique por qué `Agent` mode podría estar ausente del desplegable de chat del IDE (restricción de política del administrador o cliente desactualizado).
:::

## Resumen

- GitHub Copilot funciona en VS Code, Visual Studio, IDE de JetBrains, Eclipse, Xcode y Neovim, autenticado con una cuenta personal o empresarial.
- Los controles de la barra de estado y la configuración del editor permiten alternar los autocompletados globalmente o por lenguaje.
- Los desarrolladores eligen entre sugerencias en línea, Next Edit Suggestions, Ask mode, Plan mode, Agent mode y CLI en terminal integrada según la complejidad de la tarea.
- La disponibilidad de funciones depende tanto de la matriz del IDE como de las políticas de organización o empresa.
