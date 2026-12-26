---
id: ghc-l-4.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-4.1
lang: es
title: Estructura del prompt, determinación del contexto y mejores prácticas de redacción
summary: Estructure eficazmente los prompts de Copilot, comprenda cómo determinan el contexto automáticamente los editores y espacios de trabajo,
  y aplique las mejores prácticas de redacción de prompts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/prompt-engineering
  title: Prompt engineering for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - start general, then get specific
  - break complex tasks into simpler tasks
  - context
- url: https://docs.github.com/en/copilot/concepts/prompting-and-context/repository-indexing
  title: Repository indexing for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - index
  - copilot
  - context
- url: https://docs.github.com/en/copilot/get-started/best-practices
  title: Best practices for using GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - be specific about your requirements
  - provide examples
  - coding practices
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
Un desarrollador júnior pide a Copilot Chat que "corrija mi importador de datos" mientras solo tiene `README.md` abierto en el editor. Copilot responde con un script genérico en Python que usa `pandas`, aunque el proyecto es un microservicio en Go que usa `encoding/csv` y funciones auxiliares de reintento personalizadas definidas en dos archivos cerrados. Usted debe enseñar al equipo cómo determina Copilot el contexto automáticamente, cómo estructurar los prompts desde la intención general hasta las restricciones concretas y qué hábitos diarios de redacción producen código preciso a la primera.
:::

## Lo que necesita saber

### Cómo determina el contexto GitHub Copilot

Un prompt nunca se evalúa de forma aislada; Copilot combina sus palabras explícitas o su comentario con el **contexto** implícito recopilado de su entorno:

- **Sugerencias en línea en el IDE**: Copilot inspecciona el código **antes y después** del cursor (Fill-in-the-Middle), el **nombre y la extensión del archivo actual**, las **pestañas abiertas vecinas** (emparejando símbolos y tipos relevantes) y la **estructura del proyecto y las importaciones** (sujeto a exclusiones de contenido). Mantener abiertos en pestañas adyacentes los archivos de interfaces o modelos relacionados mejora drásticamente la calidad de la completación.
- **Copilot Chat en el IDE**: Además de los archivos abiertos y las selecciones de texto activas, Chat incorpora el historial de conversación, la **indexación** del espacio de trabajo y del repositorio (búsqueda semántica de código en su proyecto), variables de contexto explícitas `#` (`#file`, `#selection`) y las instrucciones personalizadas activas.
- **GitHub.com y Copilot CLI**: El contexto procede del repositorio activo, las diferencias de la solicitud de incorporación de cambios, el cuerpo de la incidencia, las fuentes de Copilot Space, las referencias de archivo `@path` y los archivos `copilot-instructions.md` o `AGENTS.md` detectados.

### Anatomía y estructura de un prompt eficaz

GitHub documenta un patrón claro para estructurar prompts en comentarios en línea, Chat, CLI y agentes:

1. **Comience por lo general y pase a lo específico**: Abra con un objetivo conciso de una sola frase que describa *qué* desea construir o resolver y, a continuación, enumere los requisitos específicos (entradas, tipos de retorno, comportamiento ante errores, bibliotecas, límites de rendimiento).
2. **Coloque los requisitos críticos al principio y al final**: Los LLM conceden mayor peso a las instrucciones ubicadas al inicio y al final de un prompt, por lo que conviene situar allí las restricciones no negociables en lugar de enterrarlas en medio de un párrafo largo.
3. **Divida las tareas complejas en pasos más pequeños**: En lugar de solicitar toda una funcionalidad multimódulo en un solo prompt gigante, descompóngala en funciones de responsabilidad única o subtareas secuenciales.
4. **Describa la intención mediante buenas prácticas de programación**: Los nombres de función significativos (`parseInvoiceCsvRow` en lugar de `process`), los tipos de parámetros claros y los docstrings de nivel superior actúan como contexto de alta señal para las completaciones en línea.

### Mejores prácticas de redacción de prompts

- **Proporcione ejemplos explícitos de entrada/salida o pruebas unitarias**: Mostrar entradas esperadas, casos límite y formatos de retorno elimina la ambigüedad más rápido que la prosa abstracta.
- **Referencie archivos y símbolos exactos**: Use `#file:path/to/file` en el Chat del IDE o `@path` en Copilot CLI en lugar de dejar que el modelo adivine nombres de archivos o esquemas.
- **Indique en positivo las bibliotecas y los patrones deseados**: Especifique "Use la biblioteca estándar de Go `encoding/csv` y devuelva errores envueltos con `fmt.Errorf`" en lugar de dejar abiertas las decisiones tecnológicas.
- **Itere de forma incremental**: Genere una función auxiliar pequeña, verifíquela con pruebas y refínela mediante seguimientos focalizados en vez de regenerar 300 líneas de una vez.

| Señal de contexto o práctica | Aplica a | Qué indica a Copilot | Acción del desarrollador |
| --- | --- | --- | --- |
| Prefijo + sufijo alrededor del cursor (FIM) | Sugerencias en línea | Sintaxis inmediata, tipos y flujo de retorno esperado | Escriba firmas limpias, tipos y comentarios antes del cursor |
| Pestañas abiertas vecinas | Sugerencias en línea y Chat | Structs de dominio, interfaces y patrones auxiliares | Abra pestañas relevantes de `types`/`models`; cierre archivos no relacionados |
| Indexación del espacio de trabajo / repositorio | Chat en IDE, Agentes, GitHub.com | Arquitectura entre archivos y utilidades existentes | Mantenga el espacio de trabajo indexado; mencione símbolos o `#file` |
| Objetivo general a restricciones específicas | Prompts de Chat, CLI, Agente | Alcance primero, límites exactos al inicio y al final | Comience con el objetivo, liste restricciones y nombre bibliotecas permitidas |
| Descomposición de tareas | En línea y Chat | Objetivo claro de responsabilidad única por paso | Divida flujos multipaso en funciones secuenciales |

## Cómo funciona en la práctica

Reescriba la petición vaga del desarrollador júnior ("corrija mi importador de datos") aplicando una buena configuración de contexto y prompts estructurados tanto en programación en línea como en Chat.

Primero, para las **completaciones en línea**, abra `internal/importer/types.go` en una pestaña adyacente para que Copilot vea el struct `InvoiceRow` exacto y luego escriba una firma descriptiva y un comentario dentro de `internal/importer/csv.go`:

```go
package importer

import (
	"encoding/csv"
	"fmt"
	"io"
)

// ParseInvoices reads CSV rows from r using the header row (id,amount_cents,currency).
// It skips empty lines, rejects negative amounts, and returns all valid InvoiceRow records.
func ParseInvoices(r io.Reader) ([]InvoiceRow, error) {
```

Como `ParseInvoices` indica el paquete exacto (`encoding/csv`), el parámetro (`io.Reader`), el struct (`InvoiceRow` de la pestaña abierta) y las reglas de fallo (omitir líneas vacías, rechazar importes negativos), el texto fantasma en línea se alinea de inmediato con su base de código Go.

Segundo, para **Copilot Chat**, adjunte explícitamente los archivos pertinentes y estructure el prompt desde el objetivo general hasta los requisitos específicos:

```text
Update #file:internal/importer/csv.go to support streaming large CSV files without loading the full file into memory.

Requirements:
- Use Go standard library `encoding/csv` and match error wrapping style in #file:internal/importer/errors.go.
- Process rows one at a time via a callback `func(InvoiceRow) error` and stop immediately on callback error.
- Reject negative `amount_cents` or non-3-letter `currency` codes with a descriptive row-numbered error.
- Do not add external third-party dependencies.
```

Observe cómo el prompt abre con el objetivo de alto nivel, fija los archivos exactos con `#file`, especifica las restricciones con claridad y reitera al final los límites críticos sobre dependencias.

### Hacer que la solicitud de contexto pueda revisarse

Un prompt puede ser específico y aun así dejar al modelo sin los archivos que definen el contrato del proyecto. En el caso del importador, `README.md` puede describir el servicio, pero no proporciona la firma exacta de un helper en un archivo cerrado ni los campos de `InvoiceRow`. Abra esos archivos en el IDE o adjúntelos explícitamente en Chat, y después indique qué comportamiento existente debe reutilizarse. No pida a Copilot que deduzca una interfaz privada a partir del nombre de un paquete o una descripción amplia de la funcionalidad.

Antes de aceptar un cambio generado, compare sus imports y tipos con los archivos de referencia. Compruebe que el comportamiento de error solicitado coincide con las convenciones del repositorio y que no se haya añadido una dependencia externa cuando el prompt la prohibía. Una solicitud bien estructurada reduce la ambigüedad, pero el resultado todavía requiere revisión y pruebas. Si la tarea abarca varias preocupaciones, solicite una etapa cada vez: identificar el contrato de datos, implementar el procesamiento de filas, añadir casos de error y, por último, escribir o ejecutar pruebas. Así es más fácil localizar qué requisito dejó de cumplirse en un cambio posterior.

:::predict Copilot propone un importador con `pandas` después de ver solo `README.md`; el repositorio usa Go `encoding/csv` y un helper de reintento en un archivo cerrado. ¿Qué cambio de contexto y estructura de prompt resolvería ambas discrepancias?

**Respuesta:** Abra o adjunte explícitamente los archivos pertinentes de la interfaz Go y del helper de reintento; luego indique el objetivo seguido de restricciones concretas sobre entradas, errores, dependencias y valores de retorno. Coloque los requisitos innegociables al principio y al final del prompt, y divida el importador en etapas revisables.
:::

:::warning Errores comunes
- **Cerrar las pestañas de interfaces o esquemas relevantes antes de enviar el prompt**: Confiar en completaciones en línea mientras `types.go` o `schema.prisma` están cerrados obliga a Copilot a adivinar nombres de campos de memoria.
- **Escribir prompts vagos de una línea como "mejore esto"**: Sin métricas objetivo (latencia, legibilidad, manejo de errores) ni restricciones de lenguaje, Copilot elige valores predeterminados arbitrarios.
- **Pedir todo un subsistema en un solo prompt**: Los prompts monolíticos producen código frágil y mal integrado; descomponer en pasos secuenciales genera unidades más limpias y comprobables.
- **Enterrar restricciones críticas de seguridad o de API en medio de un bloque extenso de texto**: Coloque las reglas de cumplimiento obligatorio al inicio y al final del prompt.
- **Usar nombres de función genéricos como `handleData(x)`**: Una nomenclatura pobre priva al modelo de señales de intención; los nombres claros y las anotaciones de tipo guían las completaciones automáticamente.
:::

:::exam-lens Enfoque del examen
- Identifique cómo determina Copilot el contexto en todas las superficies (código antes y después del cursor mediante FIM, nombre y extensión del archivo, pestañas abiertas vecinas, estructura del proyecto, indexación del espacio de trabajo y del repositorio, referencias `#file`/`@` e instrucciones personalizadas).
- Conozca la estructura recomendada para los prompts: **comenzar por lo general y luego pasar a lo específico**, situar los requisitos clave al **inicio y al final**, dividir tareas complejas en subtareas más simples y proporcionar ejemplos.
- Reconozca por qué abrir archivos vecinos relevantes y usar identificadores descriptivos mejora las completaciones en línea sin cambiar la configuración de Chat.
:::

## Resumen

- Copilot recopila contexto automáticamente del código circundante (FIM), nombres de archivo activos, pestañas abiertas del editor, índices del espacio de trabajo y referencias explícitas de archivos.
- Los prompts bien estructurados comienzan con un objetivo general, continúan con restricciones concretas y colocan las reglas críticas al principio y al final.
- Descomponer tareas complejas en pasos pequeños y nombrar funciones y tipos con claridad produce código de mayor precisión.
- Cerrar pestañas no relacionadas y mantener abiertos archivos clave de esquemas o interfaces evita ruido de contexto durante la programación en línea.
