---
id: ghs-l-4.2b
exam: github-advanced-security
lang: es
title: "Configurar compilaciones en matriz, frecuencia de análisis y lenguajes compilados"
summary: "Diseña estrategias de matriz CodeQL multilenguaje, equilibra frecuencias de análisis en push, pull request y programación periódica, y elige entre los modos de compilación none, autobuild y manual."
---

:::brief Retrasos en compilaciones de backend multilenguaje
Una empresa de logística mantiene un monorrepositorio que contiene un motor de enrutamiento en Go, un analizador de telemetría en C++ con indicadores personalizados de CMake, una API de facturación en Java y un portal web en TypeScript. Un workflow secuencial de CodeQL de un solo trabajo tardaba 48 minutos por pull request, agotaba el tiempo cada vez que la heurística de `autobuild` de C++ elegía el preajuste incorrecto y fallaba al analizar Go después de que un desarrollador cambiara todos los lenguajes a `build-mode: none`. Dividir el pipeline en una matriz por lenguaje con modos de compilación explícitos y disparadores ajustados corrige tanto la cobertura como la velocidad.
:::

## Diseñar estrategias de matriz por lenguaje

En GitHub Actions, una **matriz de estrategia (`strategy.matrix`)** distribuye la extracción y el análisis de CodeQL entre runners en paralelo, uno por lenguaje (o por componente de monorrepositorio). Dado que cada lenguaje construye su propia base de datos CodeQL de forma independiente, paralelizar mediante `matrix` reduce la duración real del pull request de la suma de todos los lenguajes a la duración del lenguaje más lento.

Dos ajustes gobiernan la fiabilidad de la matriz:

- **`fail-fast: false`**: Establece siempre `fail-fast: false` en una matriz de CodeQL. De forma predeterminada, GitHub Actions cancela todos los trabajos restantes de la matriz tan pronto como un trabajo falla. Si un encabezado de compilación roto en C++ hace que falle la rama `c-cpp` de la matriz, `fail-fast: false` asegura que los análisis de seguridad de Go, Java y TypeScript sigan completándose e informen resultados en el pull request.
- **`matrix.include` con `build-mode` por lenguaje**: En lugar de una lista plana `language: [c-cpp, go, java-kotlin, javascript-typescript]`, `matrix.include` te permite emparejar cada lenguaje con su `build-mode` exacto (`none`, `autobuild` o `manual`) y pasos de compilación condicionales.

También puedes separar **subproyectos de monorrepositorio** dentro de una matriz pasando un valor único de `category` a `github/codeql-action/analyze@v3` (por ejemplo, `category: "/language:${{ matrix.language }}/service:${{ matrix.service }}"`). Categorías distintas evitan que trabajos paralelos para el mismo lenguaje sobrescriban las alertas del otro en el mismo commit.

## Modos de compilación para lenguajes compilados: none, autobuild y manual

Los lenguajes interpretados (`javascript-typescript`, `python`, `ruby`) siempre extraen directamente desde archivos fuente sin compilación (`build-mode: none`). Los lenguajes compilados (`c-cpp`, `csharp`, `go`, `java-kotlin`, `rust`, `swift`) dependen de la observación del compilador o de extractores solo de código fuente según el `build-mode` elegido.

| Modo de compilación | Cómo se construye la base de datos | Lenguajes compilados admitidos | Compromisos y encaje operativo |
|---|---|---|---|
| **`none`** | Extracción solo desde código fuente sin invocar compilador | `c-cpp`, `csharp`, `java-kotlin`, `rust` (además de lenguajes interpretados; **no** `go`, `swift` ni `kotlin`) | Configuración más rápida; omite cadenas de herramientas personalizadas, pero pierde código generado, expansiones de macros de preprocesador y tipos externos sin resolver |
| **`autobuild`** | CodeQL detecta herramientas estándar (`mvn`, `gradle`, `dotnet`, `go build`, `cmake`) y compila automáticamente | Todos los lenguajes compilados | Sin script personalizado cuando el proyecto tiene estructura estándar; falla con scripts propios, registros con autenticación privada o preajustes CMake multiobjetivo |
| **`manual`** | Ejecutas los comandos exactos de compilación entre `init` y `analyze` | Todos los lenguajes compilados | Máxima precisión de análisis para compilaciones complejas y código generado; requiere actualizar el YAML cuando cambian los indicadores de compilación |

Conoce los límites exactos de lenguajes para `build-mode: none`. Aunque `none` funciona para Java, C#, C/C++ y Rust, **`go`, `swift` y `kotlin` no admiten `build-mode: none`** en workflows de CodeQL y requieren compilación `autobuild` o `manual`. En un repositorio `java-kotlin` que mezcla archivos fuente Java y Kotlin, seleccionar `build-mode: none` deja los archivos Kotlin sin analizar o incompletos, mientras que `autobuild` o `manual` compila ambos.

:::exam-lens Elegir modos de compilación para código compilado
Cuando una pregunta del examen describe un proyecto C/C++ o Java cuyo paso `autobuild` falla porque requiere variables de entorno de SDK propietarios, fuentes NuGet/Maven privadas o indicadores CMake personalizados, la solución correcta es cambiar `build-mode` a **`manual`** y agregar pasos de compilación explícitos entre `init` y `analyze`. Si un repositorio usa Java o C# estándar sin requerir inspección de código generado y busca cero mantenimiento de compilación, **`none`** es válido; para Go o Swift, **`autobuild`** o **`manual`** es obligatorio.
:::

Este es un workflow completo de matriz multilenguaje que resuelve los requisitos del monorrepositorio de logística:

```yaml
name: "CodeQL Matrix"

on:
  push:
    branches: ["main", "release/*"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "15 3 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ${{ matrix.os }}
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: c-cpp
            build-mode: manual
            os: ubuntu-latest
          - language: go
            build-mode: autobuild
            os: ubuntu-latest
          - language: java-kotlin
            build-mode: none
            os: ubuntu-latest
          - language: javascript-typescript
            build-mode: none
            os: ubuntu-latest

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Build C++ telemetry parser
        if: matrix.language == 'c-cpp'
        run: |
          sudo apt-get update && sudo apt-get install -y cmake ninja-build
          cmake -S telemetry -B build -G Ninja -DENABLE_TELEMETRY=ON
          cmake --build build

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

Observa cómo `if: matrix.language == 'c-cpp'` aísla el paso CMake personalizado en el runner de C++, mientras permite que `go` dependa del `autobuild` integrado de CodeQL (gestionado automáticamente dentro de `analyze@v3` cuando se pasa `build-mode: autobuild` a `init@v3`) y permite que `java-kotlin` y `javascript-typescript` extraigan sin compilación.

:::warning No combines autobuild con pasos manuales
Si especificas `build-mode: autobuild` (u omites `build-mode` en plantillas anteriores v2/v3 que invocan `github/codeql-action/autobuild@v3`) Y además agregas comandos de compilación manuales en el mismo trabajo, CodeQL duplica el trabajo o falla cuando `autobuild` entra en conflicto con artefactos de compilación personalizados. Empareja `build-mode: manual` estrictamente con pasos de compilación explícitos, y `build-mode: autobuild` sin pasos manuales.
:::

## Definir frecuencia de análisis y disparadores de eventos

La cadencia de análisis de CodeQL equilibra la **velocidad de retroalimentación para desarrolladores** frente al **consumo de minutos de runner** y la **cobertura de consultas recién publicadas**. Los workflows estándar combinan tres disparadores:

1. **`pull_request` (ramas: `["main"]`)**: Analiza el commit de fusión (`refs/pull/<n>/merge`) en cada pull request dirigido a ramas protegidas. Esto detecta vulnerabilidades recién introducidas antes de la fusión y habilita anotaciones en línea en el PR y sugerencias de Copilot Autofix.
2. **`push` (ramas: `["main", "release/*"]`)**: Analiza commits integrados directamente en ramas predeterminadas y de lanzamiento para que el estado base de alertas del repositorio se mantenga sincronizado y las alertas cerradas pasen a `fixed`.
3. **`schedule` (`cron`)**: Se ejecuta periódicamente (por lo general una vez por semana o cada noche en repositorios activos) contra la rama predeterminada. ¿Por qué analizar código sin cambios de forma programada? Porque GitHub publica continuamente **consultas de CodeQL nuevas y mejoradas** en los paquetes de acciones. Un análisis programado vuelve a evaluar el código existente con consultas actualizadas, descubriendo patrones de vulnerabilidad recién detectables incluso cuando no cambió código de aplicación esa semana.

| Disparador | Qué se analiza | Objetivo principal de seguridad | Guía de frecuencia |
|---|---|---|---|
| **`pull_request`** | Commit de fusión contra la rama destino | Bloquear nuevas vulnerabilidades antes de la fusión | Cada PR hacia ramas protegidas; opcionalmente limitar con `paths` / `paths-ignore` para docs |
| **`push`** | Ramas predeterminadas y de lanzamiento | Mantener un estado base preciso de alertas (`open` / `fixed`) | Cada push a `main` y ramas de lanzamiento |
| **`schedule`** | Rama predeterminada (`HEAD`) | Aplicar consultas CodeQL recién publicadas al código existente | Semanal (predeterminado) o nocturno para repositorios de alta criticidad |

Ten cuidado con `paths-ignore` al usar `schedule`. Los eventos `schedule` activados por cron ignoran los filtros `paths` y `paths-ignore` en el nivel de disparador del workflow de GitHub Actions (a diferencia de `push` y `pull_request`), lo que significa que las ejecuciones programadas siguen ejecutándose y revisando todo el código base con las consultas CodeQL actualizadas. Por su parte, agregar `paths-ignore: ["**/*.md", "docs/**"]` a `push` y `pull_request` evita gastar minutos de runner cuando los redactores técnicos actualizan documentación, **excepto** si la protección de rama o las reglas del repositorio exigen que la comprobación de estado de CodeQL pase en cada PR: omitir el workflow mediante `paths-ignore` deja una comprobación obligatoria en estado perpetuo `Expected` y bloquea la fusión de PRs de documentación.

:::predict Predice antes de comprobar: tu regla de protección de rama exige que la comprobación `Analyze (javascript-typescript)` pase en cada pull request hacia `main`. Agregas `paths-ignore: ['docs/**']` bajo `on.pull_request` en `codeql.yml`, y un desarrollador abre un PR editando solo `docs/architecture.md`. ¿Puede fusionarse el PR?
**No.** Cuando `paths-ignore` impide que el workflow se active en el PR, la comprobación de estado obligatoria nunca se ejecuta y permanece pendiente de forma permanente (`Expected: Waiting for status to be reported`), bloqueando la fusión. Para repositorios con comprobaciones de estado de CodeQL obligatorias, elimina `paths-ignore` de `on.pull_request` o usa un paso ligero de filtrado de rutas dentro del trabajo en lugar de omitir todo el disparador del workflow.
:::

Con `fail-fast: false`, pares de `build-mode` por lenguaje (`manual` para C++, `autobuild` para Go, `none` para Java y TypeScript) y disparadores equilibrados de `push`, `pull_request` y `schedule`, el equipo de logística reduce el tiempo de análisis de pull requests de 48 minutos a menos de 12 minutos analizando los cuatro lenguajes de forma fiable.
