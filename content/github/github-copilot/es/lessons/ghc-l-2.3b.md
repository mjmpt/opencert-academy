---
id: ghc-l-2.3b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.3
lang: es
title: Revisión de código de Copilot, Spaces, Spark, instrucciones personalizadas y archivos de prompt
summary: Estandariza la calidad del repositorio con Copilot code review, Spaces, resúmenes de PR, instrucciones personalizadas, archivos de prompt
  y comandos de barra en el chat, y comprende el ciclo de vida de Spark.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-code-review
  title: Using GitHub Copilot code review (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot code review
  - fix with copilot
  - comment
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/spaces
  title: About GitHub Copilot Spaces (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot spaces
  - evergreen expert
  - copilot free
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/custom-instructions
  title: Custom instructions for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - personal instructions
  - repository custom instructions
  - organization custom instructions
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-files
  title: Prompt files for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - .prompt.md
  - .github/prompts/
  - standalone markdown templates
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
Un equipo de ingeniería quiere revisiones de pull request coherentes, acelerar la incorporación de nuevos empleados que leen microservicios heredados y estandarizar los prompts de generación de pruebas en VS Code y GitHub.com. Actualmente, los desarrolladores pegan las mismas reglas de estilo en Copilot Chat todas las mañanas, escriben descripciones vagas de PR y preguntan en qué se diferencia Copilot Spaces del chat normal o cómo encaja GitHub Spark en la creación de prototipos. Necesitas estandarizar el flujo de trabajo de Copilot del equipo con code review, Spaces, resúmenes de PR, instrucciones personalizadas, archivos de prompt y comandos de Chat.
:::

## Lo que necesitas saber

### Copilot code review y resúmenes de Pull Request

En GitHub.com y dentro de los IDE compatibles, **Copilot code review** analiza las diferencias y los metadatos de los pull requests en menos de 30 segundos en promedio, y deja comentarios en línea etiquetados con niveles de gravedad **High**, **Medium** o **Low**, además de sugerencias de corrección en las que se puede hacer clic. Hay dos detalles del examen que destacan:

- **Estado de la revisión**: De forma predeterminada, Copilot publica una revisión de tipo `Comment` en lugar de `Approve` o `Request changes`, por lo que no satisface los requisitos de aprobación humana, salvo que se configure explícitamente de otra manera. Al hacer clic en **Fix with Copilot** en un comentario de revisión, se redacta un comentario de pull request que delega la corrección al agente en la nube de Copilot, cuando está habilitado.
- **Estándares de revisión personalizados**: Copilot code review respeta las instrucciones personalizadas del repositorio, a menos que se deshabiliten mediante las preferencias personales, lo que permite a los equipos aplicar automáticamente listas de verificación de accesibilidad, seguridad o registro en cada PR.

Para quienes crean pull requests, **Copilot pull request summaries** genera una descripción general directamente en la descripción o en un comentario del PR mediante el icono de Copilot (`Summary`). Como Copilot ignora el texto existente en el campo de descripción al generar un resumen, empieza con una descripción en blanco y edita el resultado antes de publicarlo.

### Copilot Spaces y GitHub Spark

- **Copilot Spaces**: Spaces son contenedores de conocimiento seleccionados y compartibles, disponibles para cualquier licencia de Copilot, incluida Copilot Free. Un Space reúne repositorios, archivos de código, pull requests, incidencias, notas o transcripciones de texto libre, imágenes y archivos cargados en un contexto fundamentado para Copilot Chat. Las fuentes basadas en GitHub dentro de un Space se sincronizan automáticamente cuando cambia el repositorio, de modo que el Space se convierte en un asistente permanente sobre un tema para la incorporación de personal, los manuales de respuesta a incidentes o la arquitectura entre repositorios. Los Spaces propiedad de una organización admiten el uso compartido basado en roles (`admin`, `editor`, `viewer` o `no access`), mientras que los Spaces personales pueden mantenerse privados, compartirse con usuarios específicos o hacerse públicos con acceso de solo lectura.
- **GitHub Spark**: GitHub Spark se presentó como un creador de microaplicaciones en lenguaje natural para crear y previsualizar prototipos web full stack («sparks») con almacenamiento e inferencia administrados, antes de exportarlos a un repositorio de GitHub. En agosto de 2026, GitHub anunció la retirada de la experiencia independiente de Spark en `github.com`: deshabilitaría la creación de nuevos Sparks el 4 de agosto de 2026 y finalizaría las exportaciones desde el panel el 31 de agosto de 2026. La creación de prototipos de aplicaciones en lenguaje natural pasó así directamente a los flujos de trabajo de GitHub Copilot en VS Code, Copilot CLI y la aplicación GitHub Copilot. Para GH-300, comprende el concepto de Spark, la creación rápida de prototipos de aplicaciones en lenguaje natural respaldada por la exportación a un repositorio, junto con los flujos de trabajo actuales de agentes de Copilot.

### Instrucciones personalizadas y archivos de prompt

Los equipos personalizan el comportamiento de Copilot mediante dos mecanismos complementarios basados en Markdown:

- **Instrucciones personalizadas (contexto siempre activo)**: Se inyectan automáticamente en las interacciones con Copilot dentro de su ámbito. GitHub admite **Personal instructions** (preferencias del usuario en GitHub.com o en la CLI local), **Repository custom instructions** (`.github/copilot-instructions.md` para todo el repositorio, `.github/instructions/*.instructions.md` con patrones `applyTo` para rutas, y `AGENTS.md` para agentes) y **Organization custom instructions** (estándares de seguridad y cumplimiento para toda la organización). Cuando existen instrucciones para todo el repositorio y otras específicas para la ruta coincidente, se aplican ambas.
- **Archivos de prompt (`.github/prompts/*.prompt.md`)**: Plantillas independientes y reutilizables de Markdown que se invocan manualmente bajo demanda en el chat; son compatibles con VS Code, Visual Studio, los IDE de JetBrains y Xcode. Los archivos de prompt pueden aceptar variables de entrada, declarar `tools` permitidas, como `runSubagent`, y estandarizar flujos de trabajo repetibles, como revisiones de seguridad de API o la creación de estructuras para formularios de React.

### Límites, opciones, comentarios y comandos de Copilot Chat

Copilot Chat está diseñado para tareas de programación, depuración, pruebas y flujos de trabajo de repositorios, no para temas generales ajenos a la programación; el inglés es el idioma principal admitido. Los usuarios adjuntan contexto específico con menciones **`@`** (archivos, incidencias, PR, repositorios y extensiones) o variables `#` (`#file`, `#selection`), y agilizan tareas comunes con **comandos de barra `/`**, como `/new`, `/clear`, `/delete` y `/rename` en GitHub.com, o comandos del IDE, como `/tests`, `/fix`, `/explain` y `/doc`, donde estén disponibles. Cuando la política de la organización habilita **Opt in to user feedback collection**, los usuarios pueden enviar valoraciones de aprobación o desaprobación sobre las respuestas. Los menús desplegables de selección de modelo y las cuotas de uso determinan el consumo de créditos por solicitud.

| Función | Activador o ubicación | Ámbito o persistencia | Uso más adecuado |
| --- | --- | --- | --- |
| `.github/copilot-instructions.md` | Automático | Todo el repositorio | Pila tecnológica, comandos de compilación y prueba, convenciones de código |
| `.github/instructions/*.instructions.md` | Automático según el patrón de ruta | Archivos coincidentes del repositorio | Reglas específicas de un lenguaje o directorio |
| `.github/prompts/*.prompt.md` | Selección manual en Chat | Una sola tarea invocada | Listas de verificación reutilizables, generación de pruebas, revisiones de API |
| Copilot Spaces | Abrir o consultar un Space en GitHub o en el IDE | Contenedor de conocimiento sincronizado entre repositorios | Incorporación de personal, preguntas sobre arquitectura, manuales compartidos del equipo |
| Copilot code review | Solicitar al revisor `Copilot` en un PR | Diferencias y metadatos del pull request | Comentarios de revisión automatizados con etiquetas de gravedad y correcciones |

## Cómo funciona en la práctica

Estandariza las instrucciones del repositorio, los estándares de revisión específicos de rutas y un archivo de prompt reutilizable en `.github/`.

Primero, crea `.github/copilot-instructions.md` para las reglas permanentes de compilación y estilo:

```markdown
# Project Standards
- Language: TypeScript 5 with strict mode enabled.
- Build and verify changes with `npm run lint && npm test`.
- Never log raw authorization headers, JWTs, or user email addresses.
```

Segundo, añade `.github/instructions/sql-review.instructions.md` para que Copilot code review e IDE Chat apliquen reglas de base de datos siempre que se modifiquen archivos SQL o capas del repositorio:

```markdown
---
applyTo: "src/db/**/*.ts"
---
- Enforce parameterized queries on every database call.
- Require explicit query timeouts and transaction rollback handling on multi-step writes.
```

Tercero, crea `.github/prompts/api-security-review.prompt.md` para comprobaciones de seguridad bajo demanda:

```markdown
---
mode: ask
---
Review the selected endpoint or #file for:
1. Authentication and authorization enforcement before data access.
2. Input schema validation and safe error responses without stack traces.
3. Rate-limiting or pagination guards on list endpoints.
```

Por último, crea un **Copilot Space** propiedad de la organización con el nombre `Payments Architecture`, añade los repositorios principales del servicio y tus notas en Markdown del manual de respuesta a incidentes, y concede acceso `viewer` a la organización de ingeniería para que los nuevos empleados puedan hacer preguntas fundamentadas con archivos activos y sincronizados, en lugar de interrumpir a los ingenieros sénior.

### Dar una función clara a cada superficie de colaboración

Las instrucciones personalizadas del repositorio son adecuadas para reglas estables que deben aplicarse repetidamente, como el runtime compatible, el comando de compilación, las restricciones de registro y la forma de añadir dependencias. Los archivos de instrucciones específicos de rutas pueden adaptar esas reglas a un subconjunto de archivos. Un archivo de prompt es mejor para una lista de comprobación puntual, como revisar un endpoint de API o generar un plan de pruebas. Debe declarar claramente las entradas de la tarea y evitar ejemplos sensibles. Ninguno de estos mecanismos debe tratarse como aplicación obligatoria: la protección de ramas, CI, los permisos y la revisión humana siguen siendo los controles que determinan qué se puede fusionar.

Un Copilot Space puede reunir repositorios y notas seleccionados como contexto compartido sobre un tema. Para un Space de incorporación, elija repositorios fuente y manuales operativos que el público previsto tenga permiso para ver; después, confirme que las fuentes adjuntas estén actualizadas y que el uso compartido se limite a los lectores previstos. El Space facilita fundamentar preguntas repetidas en material del equipo, pero no sustituye la comprobación de una afirmación en el archivo fuente ni la aprobación de un cambio de producción.

Los comentarios de revisión y los resúmenes de solicitudes de incorporación de cambios también son entradas para un flujo humano. Antes de publicar un resumen generado, compárelo con el diff real. Evalúe si los comentarios de revisión son correctos y pertinentes, y si identifican un defecto real o solo repiten una preferencia de estilo. Los autores deben mantener exacta la descripción final y los revisores conservar la responsabilidad de aprobación que exige el repositorio.

Spark se menciona en esta lección como tema del ciclo de vida de un producto. Al enseñar el estado de su ciclo de vida, use las fechas y el anuncio oficial ya citados en la fuente del curso, en lugar de presentar sin verificar un estado histórico como si fuera actual. Para la práctica habitual, céntrese en las distinciones duraderas de esta lección: un Space aporta contexto seleccionado, las instrucciones ofrecen orientación recurrente, los archivos de prompt proporcionan plantillas reutilizables para tareas y la revisión de código o los resúmenes ayudan en el flujo de una solicitud de incorporación de cambios. Mantenga separados esos roles para que una función de conveniencia no se convierta silenciosamente en el límite de seguridad del equipo.

:::predict Evidencia: el equipo repite las mismas reglas SQL en el chat, necesita una lista de comprobación puntual para endpoints y pregunta si un resumen de IA de una solicitud de incorporación de cambios satisface una aprobación obligatoria. ¿Qué herramientas corresponden a estas necesidades?
Respuesta: coloque las reglas recurrentes en instrucciones personalizadas del repositorio o específicas de rutas, use un archivo de prompt para la lista de comprobación de endpoints y mantenga la aprobación humana, porque un resumen generado o un comentario de revisión no la sustituye.
:::

:::warning Errores comunes
- **Incluir prompts específicos de tareas en `.github/copilot-instructions.md`**: Añadir todas las plantillas puntuales a las instrucciones siempre activas sobrecarga cada prompt de chat y diluye las pautas; traslada las tareas bajo demanda a `.github/prompts/*.prompt.md`.
- **Escribir parte de la descripción del PR antes de hacer clic en Copilot Summary**: Copilot ignora el texto existente en el campo de descripción del PR al generar el resumen; empieza con el campo vacío o genera el resumen primero y luego añade notas.
- **Mezclar repositorios privados de varias organizaciones en un mismo Space**: Mezclar datos de distintas organizaciones o de límites entre espacios privados y de organización en un Space puede interrumpir la compatibilidad del chat en Copilot en la nube.
- **Suponer que Copilot code review bloquea las fusiones de forma predeterminada**: Como Copilot publica revisiones de tipo `Comment` de forma predeterminada, las reglas de protección de ramas del repositorio siguen exigiendo las aprobaciones humanas configuradas.
- **Usar Copilot Chat para trivialidades ajenas a la programación o datos sin verificar**: Chat está limitado a tareas de programación y sujeto al comportamiento no determinista y a los límites del modelo.
:::

:::exam-lens Enfoque del examen
- Distingue entre **instrucciones personalizadas** (siempre activas y automáticas: personales, para todo el repositorio mediante `.github/copilot-instructions.md`, específicas de rutas mediante `.github/instructions/*.instructions.md`, `AGENTS.md` y de la organización) y **archivos de prompt** (`.github/prompts/*.prompt.md`, invocados manualmente).
- Comprende cómo funciona **Copilot code review** (etiquetas de gravedad, estado de revisión predeterminado `Comment`, `Fix with Copilot` y compatibilidad con instrucciones personalizadas) y que **PR summaries** ignora el texto existente de la descripción.
- Comprende **Copilot Spaces** (contenedores de contexto sincronizados con varias fuentes, disponibles en todos los planes, incluido Free, con roles para compartir en espacios de organización y personales) y **GitHub Spark** (el concepto de creación de prototipos de aplicaciones en lenguaje natural y su transición a los flujos de trabajo de Copilot).
- Identifica los mecanismos de contexto de Copilot Chat (menciones `@`, comandos de barra `/`, opciones de modelo y recopilación de comentarios).
:::

## Resumen

- Copilot code review ofrece comentarios con etiquetas de gravedad y sugerencias de `Fix with Copilot`, respetando las instrucciones personalizadas del repositorio.
- Copilot Spaces combina repositorios, PR, incidencias, documentos y notas en un contexto compartible para el equipo que se sincroniza automáticamente.
- Las instrucciones personalizadas se aplican automáticamente en los ámbitos personal, de repositorio, de ruta y de organización, mientras que los archivos `.prompt.md` ofrecen plantillas de prompt reutilizables bajo demanda.
- Copilot Chat admite menciones de contexto `@`, comandos de barra `/`, selección de modelos y comentarios opcionales, y mantiene límites según el plan y un enfoque en la programación.
