---
id: ghc-l-5.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.1
lang: es
title: Generación de código, refactorización, documentación y reducción de cambios de contexto
summary: Use GitHub Copilot para generar código repetitivo, refactorizar funciones ilegibles, redactar documentación y mantener el ritmo en bases
  de código desconocidas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/improve-code-readability
  title: Improving code readability and maintainability (GitHub Docs)
  checked: 2026-12-18
  expect:
  - descriptive variable names
  - nested logic
  - code readability
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/refactor-design-patterns
  title: Refactoring code to use design patterns (GitHub Docs)
  checked: 2026-12-18
  expect:
  - design patterns
  - maintainable
  - factory
- url: https://learn.microsoft.com/en-us/training/modules/developer-use-cases-for-ai-with-github-copilot/
  title: Developer use cases for AI with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - productivity
  - software development lifecycle
  - github copilot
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
Una ingeniera full-stack recién contratada hereda un servicio sin documentar de 4,000 líneas en Python y TypeScript con cadenas `if/else` profundamente anidadas, parámetros crípticos de una sola letra (`a`, `b`, `c`) y cero docstrings de API. Cada vez que necesita entender una expresión regular desconocida, seguir la traza de un módulo o redactar una sección del README, alterna entre diez pestañas del navegador y pierde impulso. Usted debe demostrar cómo GitHub Copilot acelera la generación de código, la refactorización, la documentación y el aprendizaje de la base de código mientras mantiene a los desarrolladores concentrados dentro de su espacio de trabajo.
:::

## Lo que necesita saber

### Generación de código y reducción de cambios de contexto

GitHub Copilot reduce los cambios de contexto al mantener dentro del editor, la CLI del terminal o la vista de solicitud de incorporación de cambios las consultas de sintaxis, la construcción de expresiones regulares, la creación de código repetitivo y las preguntas sobre el repositorio:

- **Código repetitivo, modelos de datos y expresiones regulares**: Use completaciones en línea con comentarios descriptivos o definiciones de tipo para generar DTO, serializadores, analizadores de argumentos CLI y expresiones regulares validadas sin salir del archivo para buscar en foros.
- **Acelerar el aprendizaje en bases de código desconocidas**: En lugar de leer decenas de archivos de forma lineal o interrumpir a compañeros, seleccione un módulo complejo y pida a Copilot Chat (en modo **Ask** o usando `@workspace` / `#file`) que resuma el flujo de ejecución, trace dependencias o explique características idiomáticas del lenguaje (como canales de Go, tiempos de vida en Rust o decoradores de Python) usando los tipos reales del repositorio.
- **Mantenerse en el flujo del SDLC**: A lo largo del ciclo de vida de desarrollo de software, los desarrolladores generan estructuras iniciales en el IDE, inspeccionan el historial del repositorio o incidencias en Copilot CLI o Copilot Spaces y resumen diferencias de PR en GitHub.com sin cambiar repetidamente de herramientas.

### Refactorización para legibilidad y mantenibilidad

GitHub documenta flujos de refactorización específicos y de alto valor donde Copilot mejora la mantenibilidad sin alterar el comportamiento observable:

- **Renombrar identificadores poco claros**: Sustituya nombres crípticos de parámetros (`a, b, c`) por nombres autoexplicativos (`name, age, revealAge`) mediante chat en línea o prompts de Chat.
- **Aplanar condicionales anidados y cadenas `if/else` secuenciales**: Convierta bloques `if` multinivel anidados en retornos anticipados (cláusulas de guarda) y sustituya largas ramas de despacho `if/elif` secuenciales por búsquedas en diccionarios o mapas, o por polimorfismo.
- **Dividir funciones sobredimensionadas**: Separe funciones monolíticas en funciones auxiliares enfocadas y de responsabilidad única que resulten más fáciles de probar de forma unitaria.
- **Aplicar patrones de diseño**: Refactorice la creación repetitiva de objetos o los manejadores de eventos fuertemente acoplados hacia patrones estándar como **Factory**, **Strategy** u **Observer** cuando la complejidad justifique la abstracción.

### Generación de documentación

Copilot acelera la documentación técnica en tres niveles de granularidad:

1. **Docstrings en línea y comentarios de API**: Use `/doc` o chat en línea para generar JSDoc, docstrings de Python estilo Google o comentarios doc de Go que documenten con precisión parámetros, valores de retorno y excepciones lanzadas a partir de la implementación.
2. **Plantillas y archivos README**: Pida a Copilot Chat que genere plantillas `README.md` que cubran configuración, ajustes, ejemplos de uso y pasos de contribución basados en los scripts reales de su repositorio.
3. **Diagramas de arquitectura y resúmenes de PR**: Genere diagramas de flujo o secuencia en Mermaid a partir de módulos existentes y utilice resúmenes de solicitudes de incorporación de cambios de Copilot para que los revisores comprendan la intención al instante.

| Tarea de productividad | Mejor superficie de Copilot | Estrategia de prompt recomendada | Paso de verificación humana |
| --- | --- | --- | --- |
| Generación de código repetitivo y regex | Sugerencias en línea o Chat en línea | Escriba firma tipada, comentario descriptivo y 2 casos de prueba | Ejecute pruebas unitarias frente a entradas válidas y malformadas |
| Refactorización de lógica anidada | Chat en línea o modo Edit | Especifique "Preserve exact return values; use early returns / map lookup" | Ejecute la suite de pruebas existente antes y después del cambio |
| Refactorización con patrón de diseño | Modo Chat / Agente | Nombre el patrón objetivo (Factory, Strategy) y adjunte invocadores con `#file` | Verifique que la abstracción reduce el acoplamiento y no sobrecomplica |
| Docstrings y README | `/doc` o Chat (modo `Ask`) | Referencie `#file:package.json` o `#file:src/` para que los comandos sean reales | Confirme que cada indicador, comando y error documentado coincide con el código |
| Incorporación a base de código desconocida | Chat (modo `Ask`) o Copilot Spaces | Pida puntos de entrada, flujo de datos y efectos secundarios del módulo elegido | Verifique de forma puntual rutas y líneas citadas en el editor |

## Cómo funciona en la práctica

Siga una secuencia real de refactorización y documentación del servicio heredado. Suponga que `src/pricing/discount.py` contiene una función críptica y profundamente anidada:

```python
def calc(a, b, c, d):
    if a is not None:
        if b > 0:
            if c == "vip":
                return b * 0.8
            elif c == "partner":
                return b * 0.85
            elif c == "staff":
                if d:
                    return b * 0.7
                else:
                    return b * 0.9
            else:
                return b
        else:
            return 0
    else:
        return 0
```

Antes de refactorizar, use el modo Ask para generar pruebas de caracterización si no existen, de modo que el comportamiento quede fijado. Luego seleccione la función, abra Chat en línea (o Chat en modo Edit) y proporcione un prompt acotado:

```text
Refactor this function in #file:src/pricing/discount.py without changing any return values or edge-case behavior:
1. Rename parameters to descriptive names (`account_id`, `subtotal`, `tier`, `is_verified`).
2. Use early returns to eliminate deep nesting.
3. Replace the tier `if/elif` chain with a dictionary mapping for fixed rates.
4. Add a concise Python docstring documenting parameters and return behavior.
```

Copilot propone lógica limpia y plana:

```python
TIER_RATES = {
    "vip": 0.8,
    "partner": 0.85,
}


def calculate_discounted_total(
    account_id: str | None,
    subtotal: float,
    tier: str,
    is_verified: bool,
) -> float:
    """Return the discounted subtotal for a customer tier while preserving zero floors."""
    if account_id is None or subtotal <= 0:
        return 0
    if tier in TIER_RATES:
        return subtotal * TIER_RATES[tier]
    if tier == "staff":
        return subtotal * (0.7 if is_verified else 0.9)
    return subtotal
```

A continuación, ejecute `grep -rn "calc(" src/ tests/` (o pida al modo Agente o Edit que actualice los invocadores en el conjunto de trabajo) y vuelva a ejecutar `pytest` para verificar que cada invocador y prueba pasan.

### Diagnóstico guiado: comprobar el comportamiento antes de aceptar una refactorización

Una refactorización tiene éxito solo si mejora la estructura sin cambiar el contrato. En el ejemplo, calc(a,b,c,d) tiene ramas cuyo comportamiento depende de None, valores positivos, la categoría vip y la ruta alternativa. Una función generada llamada calculate_discounted_total puede parecer más clara y, aun así, tratar cero como un valor ausente, aplicar un descuento a un cliente que no es vip o cambiar el valor devuelto en la ruta alternativa. Revisa las condiciones de las ramas antiguas y anota los resultados esperados antes de comparar las versiones.

Una tabla de comportamiento vuelve concreta la revisión. Incluye una entrada None, cero, un importe positivo para un cliente VIP, un importe positivo para alguien que no sea VIP y cualquier caso negativo que acepte la función actual. Anota el resultado anterior para cada caso y luego ejecuta ambas implementaciones con las mismas entradas. Si se deben rechazar importes negativos, ese es un cambio de comportamiento distinto y debe proponerse y probarse de forma explícita, no ocultarse dentro de una limpieza. Busca los sitios que llaman a la función antes de renombrarla o cambiar el orden de los parámetros.

La misma disciplina se aplica a los comentarios y la documentación generados. Un docstring debe describir lo que hace el código ahora, incluidas las excepciones y el comportamiento en los límites, no lo que se pretende que haga un diseño propuesto. Después de refactorizar, inspecciona el diff, ejecuta la suite existente y agrega pruebas específicas para las ramas que no tenían cobertura. Una suite en verde solo es evidencia útil en la medida en que sus aserciones codifiquen requisitos independientes de la implementación generada.

:::predict Evidencia: calc devuelve 0 para un subtotal cero, mientras que calculate_discounted_total trata cero como valor ausente y devuelve None; las pruebas existentes no incluyen cero. ¿Es una refactorización segura y qué evidencia debe agregarse?
No conserva el comportamiento. Agrega un caso con subtotal cero basado en el contrato actual, compara los resultados anterior y nuevo y corrige la implementación o solicita aprobación para un cambio intencional del contrato. La suite en verde no cubre esta rama.
:::

:::warning Errores comunes
- **Refactorizar sin pruebas existentes**: Dejar que Copilot reescriba condicionales anidados antes de verificar el comportamiento con pruebas puede invertir silenciosamente un caso límite (como `subtotal == 0` frente a valores negativos).
- **Aplicar patrones de diseño pesados a código sencillo**: Pedir a Copilot que introduzca Factory u Observer para dos clases simples crea código repetitivo innecesario en lugar de claridad.
- **Aceptar documentación generada sin verificar los comandos**: Copilot puede inventar indicadores CLI o nombres de variables de entorno plausibles en un README si `package.json` o `Makefile` no estaban en contexto.
- **Usar explicaciones de Copilot a ciegas durante la gestión de incidentes**: Al aprender una base de código desconocida bajo presión, trate el resumen de Copilot como un mapa y verifique las condiciones exactas de cada rama directamente en los archivos fuente.
- **Renombrar funciones públicas sin actualizar los invocadores en todo el repositorio**: El chat en línea sobre una sola función no renombrará automáticamente los puntos de llamada en archivos cerrados salvo que use la refactorización de renombrado del IDE o el modo Edit/Agente sobre los invocadores.
:::

:::exam-lens Enfoque del examen
- Reconozca los flujos centrales de productividad en GH-300: **generación de código** (código repetitivo, comentarios a código, regex), **refactorización** (nombres descriptivos, cláusulas de guarda, aplanado de cadenas `if/else`, patrones de diseño) y **documentación** (docstrings, plantillas README, diagramas).
- Explique cómo Copilot **acelera el aprendizaje** (resumiendo código desconocido, explicando sintaxis/API en contexto) y **reduce los cambios de contexto** dentro del IDE y la CLI.
- Sepa por qué preservar el comportamiento durante la refactorización requiere pruebas existentes y restricciones explícitas ("conservar todos los valores de retorno").
:::

## Resumen

- GitHub Copilot mantiene a los desarrolladores concentrados al generar código repetitivo, explicar módulos desconocidos, refactorizar código confuso y redactar documentación directamente en el editor.
- Las refactorizaciones de alto impacto incluyen nombres de variables descriptivos, cláusulas de guarda con retorno anticipado, despacho mediante diccionarios en lugar de largas cadenas `if/elif` y patrones de diseño específicos.
- Basar los prompts de documentación en archivos reales del proyecto garantiza que los README, docstrings y diagramas reflejen comandos y firmas reales.
- Fije siempre el comportamiento con pruebas antes de refactorizar y verifique los símbolos renombrados en todos los invocadores.
