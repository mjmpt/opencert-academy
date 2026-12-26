---
id: ghc-l-5.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-5.2
lang: es
title: Mejoras de seguridad y optimizaciones de rendimiento
summary: Use GitHub Copilot para detectar y remediar vulnerabilidades comunes, optimizar cuellos de botella algorítmicos y combinar sugerencias
  de IA con CodeQL y pruebas de rendimiento.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/analyze-security/find-vulnerabilities
  title: Finding existing vulnerabilities in code (GitHub Docs)
  checked: 2026-12-18
  expect:
  - cross-site scripting
  - sql injection
  - code scanning
- url: https://docs.github.com/en/copilot/tutorials/copilot-cookbook/refactor-code/refactor-for-optimization
  title: Refactoring for performance optimization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - performance bottlenecks
  - hashmaps
  - non-deterministic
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
Durante una auditoría previa al lanzamiento de un portal interno de analítica, los revisores detectan dos problemas: un controlador de búsqueda construye una cadena SQL concatenando parámetros de consulta y renderiza nombres de usuario mediante `innerHTML`, y un punto de conexión de informes por lotes tarda 14 segundos con 10,000 registros debido a bucles anidados y búsquedas repetidas en base de datos. Usted debe usar GitHub Copilot para detectar y corregir vulnerabilidades comunes de seguridad y optimizar cuellos de botella de rendimiento respaldando cada cambio con análisis deterministas de seguridad y benchmarks.
:::

## Lo que necesita saber

### Identificación y remediación de problemas de seguridad con Copilot

La mayoría de los fallos recién introducidos en aplicaciones pertenecen a categorías bien conocidas: **cross-site scripting (XSS)**, **inyección SQL**, **cross-site request forgery (CSRF)**, secretos codificados en el fuente, deserialización insegura y comprobaciones de autorización ausentes. GitHub Copilot Chat y Copilot code review ayudan a los desarrolladores a detectar estos patrones rápidamente y reescribirlos con API seguras:

- **Inyección SQL**: Sustituya la concatenación de cadenas o interpolación de plantillas en consultas por **consultas parametrizadas** (`$1`, `?` o parámetros vinculados del ORM).
- **Cross-site scripting (XSS)**: Sustituya sumideros inseguros del DOM (`innerHTML`, `dangerouslySetInnerHTML`) por asignación segura de texto (`textContent`) o plantillas escapadas del framework, y valide/sanee las entradas no confiables.
- **Endurecimiento de secretos y configuración**: Mueva las claves o tokens codificados en el fuente a variables de entorno o gestores de secretos, exija verificación TLS y aplique comprobaciones de privilegio mínimo antes de acceder a recursos de usuario.

Límite importante para GH-300: GitHub señala explícitamente que, aunque Copilot Chat ayuda a encontrar y corregir vulnerabilidades comunes, **no debe depender únicamente de Copilot Chat para un análisis exhaustivo de seguridad**. Combine siempre las correcciones de Copilot con herramientas deterministas como **GitHub code scanning (CodeQL)**, **Dependabot** y **secret scanning**.

### Sugerencia de optimizaciones de rendimiento

El código existente puede superar todas las pruebas funcionales y aun así fallar bajo carga de producción debido a:

- **Complejidad algorítmica ineficiente**: Bucles anidados que provocan recorridos cuadráticos `O(n^2)` donde un **hashmap o diccionario** (búsqueda `O(1)`) o una criba matemática reducen drásticamente el tiempo de ejecución.
- **Cómputo redundante y consultas N+1**: Recalcular valores invariantes dentro de bucles o lanzar una consulta SQL por cada iteración en lugar de agrupar en lotes o usar `JOIN`.
- **Asignación excesiva de memoria**: Construir arreglos enormes o concatenar cadenas gigantes en memoria cuando bastan iteradores en flujo o escritores con búfer.

Al pedir optimizaciones de rendimiento a Copilot, exija **medición antes y después** (tiempos de ejecución, salida de perfilador o planes de consulta `EXPLAIN ANALYZE`) y verifique que el comportamiento en casos límite permanezca idéntico.

| Área de enfoque | Fallo típico | Patrón de remediación con Copilot | Compañero determinista obligatorio |
| --- | --- | --- | --- |
| XSS en JS frontend | `el.innerHTML = "Hi " + name` | Cambiar a `el.textContent` o construcción segura del DOM | Análisis JS/TS con CodeQL y prueba unitaria XSS |
| Inyección SQL | `"SELECT ... WHERE id = " + id` | Marcadores de consulta parametrizada + validación de entrada | Rastreo de flujo con CodeQL y prueba negativa SQLi |
| Búsqueda lineal en bucle | Comprobaciones anidadas `O(n^2)` en arreglo | Indexar en `Set` o hashmap (`dict`) para búsqueda `O(1)` | Comparación de benchmark + pruebas de equivalencia |
| Consultas N+1 a BD | Consultar registros hijos dentro de un bucle `for` | Una sola consulta por lotes `WHERE id IN (...)` o `JOIN` | `EXPLAIN ANALYZE` de base de datos + prueba de integración |
| Punto crítico de primos o cálculo | División por tanteo ingenua por elemento | Precalcular con criba de Eratóstenes o memoización | Banco de tiempos + verificación de paridad frente a línea base |

## Cómo funciona en la práctica

Resuelva ambos problemas del escenario: primero el endurecimiento de seguridad y después la refactorización medible de rendimiento.

### Paso 1: Remediar XSS e inyección SQL

Dado un renderizador DOM inseguro en JavaScript y un controlador SQL en Node:

```javascript
// Unsafe before
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.innerHTML = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query(`SELECT id, total_cents FROM invoices WHERE user_id = '${userId}'`);
}
```

Pregunte a Copilot Chat (adjuntando el archivo con `#file`):

```text
Analyze #file:src/portal.js for security vulnerabilities (XSS, SQL injection, missing validation).
Explain each vulnerability briefly and provide a hardened version using safe DOM APIs and parameterized SQL queries without changing valid output.
```

Copilot sugiere sustituir `innerHTML` por `textContent` (neutralizando la inyección de HTML/scripts) y convertir la interpolación de plantilla en enlaces de consulta parametrizada:

```javascript
// Hardened after
function displayUser(name) {
  const el = document.getElementById("user-banner");
  el.textContent = `Welcome, ${name}`;
}

async function getUserInvoices(db, userId) {
  return db.query("SELECT id, total_cents FROM invoices WHERE user_id = $1", [userId]);
}
```

Confirme la corrección ejecutando su análisis de CodeQL (o el flujo de trabajo de code scanning en GitHub Actions) y añadiendo una prueba de regresión que pase `<img src=x onerror=alert(1)>` como `name` y `' OR '1'='1` como `userId`.

### Paso 2: Optimizar un punto crítico de cómputo o búsqueda

Suponga que un script de informes compara 50,000 registros de transacciones contra 20,000 ID de cuentas marcadas mediante pertenencia en lista anidada (`if tx.account_id in flagged_list`), provocando tiempo cuadrático. Envíe un prompt a Copilot con contexto de perfilado y restricciones estrictas de equivalencia:

```text
Optimize #file:reports/match_flagged.py for time complexity while preserving exact output order and return schema.
Include a short timing harness using `time.perf_counter()` so I can verify speedup on 50,000 records.
```

Copilot convierte `flagged_list` en un `set` de Python (búsqueda en hashmap) o diccionario, reduciendo la comparación de `O(n * m)` a `O(n + m)`. Ejecute el banco de tiempos antes y después y compare la salida serializada sobre entradas de prueba idénticas para demostrar que el código más rápido produce resultados idénticos.

### Diagnóstico guiado: separar la corrección de seguridad del rendimiento

El ejemplo del portal tiene dos objetivos de revisión. Para displayUser, confirma que el texto no confiable se asigna mediante textContent y que el resultado renderizado sigue siendo texto normal. Para getUserInvoices, verifica que la consulta contenga un marcador de posición y que userId se proporcione como valor enlazado. La prueba debe ejercitar el límite modificado y afirmar el comportamiento; pedirle a Copilot que lo haga seguro no muestra qué debilidad se corrigió. Usa entradas sintéticas en las pruebas.

La evidencia de rendimiento es distinta. El ejemplo de pertenencia con bucles anidados invita a usar un conjunto, pero el resultado debe conservar el orden de salida requerido y los duplicados. Construye un fixture determinista con identificadores de cuenta repetidos y un orden conocido, ejecuta las implementaciones anterior y propuesta con la misma entrada y compara las salidas completas. Registra el tiempo solo después de confirmar resultados equivalentes. Una salida más rápida que elimine un duplicado no es una optimización aceptable. Si el problema medido son consultas repetidas a la base de datos, registra el patrón de consultas y compara su cantidad o el plan proporcionado, en vez de cambiar un bucle ajeno.

La sugerencia de Copilot es una propuesta, no el control de seguridad ni de rendimiento. Ejecuta las comprobaciones deterministas mencionadas en la lección, incluido CodeQL para el análisis del código y las pruebas de regresión pertinentes. Revisa los cambios de validación o manejo de errores porque pueden alterar las entradas legítimas. Mantén el diff lo bastante acotado para relacionar cada prueba con una corrección y registra el contexto de medición para que otra persona pueda repetir la comparación.

:::predict Evidencia: una reescritura que usa un conjunto es más rápida, pero su salida omite la segunda aparición de un identificador de cuenta presente en el resultado original. ¿Puede el equipo aceptarla basándose solo en la velocidad?
No. El duplicado es un comportamiento observable y la lección exige equivalencia de salida. Conserva la cantidad de duplicados y el orden, compara las salidas completas con la misma entrada y solo entonces usa el tiempo como evidencia. Ejecuta por separado el análisis de seguridad de los cambios de XSS y SQL.
:::

```oca-lab
{
  "id": "ghc-5-2b-secure-measured-review",
  "type": "branch",
  "title": "Revisar la corrección y la evidencia de optimización",
  "prompt": "Revisión sintética: un renderizador DOM asigna un nombre de usuario mediante textContent y una consulta usa un marcador enlazado. Una optimización basada en conjuntos es más rápida, pero elimina un identificador de cuenta duplicado y cambia el orden del resultado. Elige la comprobación de seguridad y luego decide si la optimización es aceptable.",
  "trademark": "Ejercicio ilustrativo del flujo de trabajo de GitHub Copilot con evidencia sintética del equipo.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Qué paso verifica mejor los dos cambios de seguridad?",
      "choices": [
        {
          "label": "Inspeccionar la asignación segura al DOM y el parámetro enlazado, y luego ejecutar las pruebas pertinentes y el análisis del código.",
          "verdict": "best",
          "outcome": "Esto comprueba ambos patrones de corrección y combina la revisión con evidencia determinista.",
          "explain": "Verifica cada corrección en el límite afectado.",
          "next": "second"
        },
        {
          "label": "Aceptar la explicación de Copilot como prueba de que ambos problemas están corregidos.",
          "verdict": "avoid",
          "outcome": "Una explicación no prueba los límites modificados del DOM y de la consulta.",
          "explain": "Revisa el código y ejecuta comprobaciones deterministas."
        },
        {
          "label": "Medir el tiempo de ambas funciones y usar la velocidad como prueba de seguridad.",
          "verdict": "avoid",
          "outcome": "El tiempo no verifica el tratamiento de XSS ni la parametrización.",
          "explain": "Mantén separadas las pruebas de seguridad y rendimiento."
        }
      ]
    },
    "second": {
      "prompt": "La reescritura es más rápida, pero elimina duplicados y cambia el orden. ¿Qué debe concluir quien revisa?",
      "choices": [
        {
          "label": "Aceptarla porque mejoró el resultado de la medición.",
          "verdict": "avoid",
          "outcome": "El resultado más rápido no conserva la salida observable requerida.",
          "explain": "La velocidad no puede prevalecer sobre la equivalencia de salida."
        },
        {
          "label": "Conservar la salida modificada y eliminar la prueba de paridad.",
          "verdict": "avoid",
          "outcome": "Quitar la prueba oculta una regresión en lugar de corregirla.",
          "explain": "Mantén una aserción para el comportamiento requerido."
        },
        {
          "label": "Revisarla hasta recuperar la paridad completa de salida y luego volver a medir.",
          "verdict": "best",
          "outcome": "La lección exige conservar el orden y la cardinalidad al medir la velocidad.",
          "explain": "Compara las salidas completas con la misma entrada."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar la revisión de seguridad de Copilot Chat como sustituto de CodeQL**: Chat puede pasar por alto flujos de datos contaminados entre múltiples archivos a través de controladores, middleware y ORM; ejecute siempre SAST dedicado y secret scanning.
- **Aceptar código "optimizado" sin hacer benchmark**: Las microoptimizaciones propuestas por un LLM pueden asignar a veces *más* memoria o perjudicar la legibilidad sin mejorar el cuello de botella real; mida antes y después.
- **Romper comportamientos sutiles durante refactorizaciones de rendimiento**: Cambiar una lista a un `set` descarta duplicados en silencio o altera el orden de iteración si no pidió a Copilot que preservara el orden y la cardinalidad.
- **Olvidar que las correcciones generadas por IA pueden ser no deterministas**: Ejecutar el mismo prompt de seguridad dos veces puede devolver bibliotecas de validación distintas; estandarice los saneadores preferidos en `.github/copilot-instructions.md`.
- **Optimizar antes de perfilar**: Reescribir código frío de arranque ignorando una consulta SQL sin índice desperdicia esfuerzo; pegue primero la salida del perfilador o de `EXPLAIN` en su prompt.
:::

:::exam-lens Enfoque del examen
- Identifique cómo ayuda Copilot a detectar y corregir vulnerabilidades de seguridad comunes (**XSS**, **inyección SQL**, **CSRF**, secretos codificados en el fuente) usando consultas parametrizadas, API seguras del DOM y validación de entradas.
- Conozca el límite de las comprobaciones de seguridad de Copilot Chat: asiste en la remediación, pero se requiere **GitHub code scanning (CodeQL)** para un análisis de seguridad exhaustivo.
- Aplique Copilot a la **optimización del rendimiento** (sustituir bucles anidados por hashmaps/sets, eliminar cómputos redundantes, mejorar la eficiencia algorítmica) respaldada por benchmarks y pruebas de equivalencia.
:::

## Resumen

- GitHub Copilot identifica fallos comunes como XSS e inyección SQL y propone correcciones concretas como `textContent` y consultas parametrizadas.
- El aseguramiento integral de la seguridad sigue requiriendo análisis determinista de código (CodeQL), Dependabot y secret scanning junto con Copilot.
- Para puntos críticos de rendimiento, Copilot recomienda mejores estructuras de datos (hashmaps, sets) y mejoras algorítmicas cuando recibe contexto de perfilador o de tiempos.
- Realice siempre benchmarks antes y después de optimizar y verifique la paridad de salida con pruebas automatizadas.
