---
id: ghs-l-4.2
exam: github-advanced-security
lang: es
title: "Habilitar Code Security con GitHub Actions y CI externa"
summary: "Selecciona entre default setup, workflows avanzados de GitHub Actions y cargas SARIF desde CI externa, y configura los permisos de token necesarios para Code Security."
---

:::brief Estandarizar el análisis de código en entornos de CI mixtos
Un grupo de ingeniería minorista administra 180 repositorios en GitHub Enterprise Cloud. Aproximadamente 140 microservicios compilan directamente en GitHub Actions, 25 servicios heredados en C# requieren pasos de compilación personalizados en GitHub Actions y 15 servicios de pago regulados siguen compilando dentro de un clúster de Jenkins aislado que no puede migrar a runners de Actions este trimestre. El equipo de seguridad necesita cobertura de CodeQL en los tres grupos sin forzar un único pipeline rígido de compilación.
:::

## Default setup frente a advanced setup y CI externa

GitHub Code Security ofrece tres rutas de despliegue para el análisis con CodeQL: **default setup**, **advanced setup** mediante un archivo de workflow confirmado en el repositorio y **CI externa** usando la CodeQL CLI independiente. Seleccionar el modelo adecuado depende de los requisitos de lenguaje del repositorio, la complejidad de compilación y si GitHub Actions puede alojar la compilación.

**Default setup** es la opción más rápida sin archivos de workflow. Desde **Settings > Code security** del repositorio (o de forma masiva a nivel de organización), GitHub detecta automáticamente los lenguajes compatibles en el repositorio, selecciona una suite de consultas (`default` o `security-extended`), habilita modelos de amenazas si se desea y ejecuta el análisis de CodeQL en GitHub Actions sin agregar un archivo `.github/workflows/*.yml`. Para lenguajes compilados, default setup utiliza `build-mode: none` donde es compatible (C/C++, C#, Java, Rust) de modo que no requiere scripts de compilación personalizados. GitHub actualiza automáticamente el motor subyacente de CodeQL y se adapta cuando aparecen nuevos lenguajes en el código base.

**Advanced setup** genera y confirma `.github/workflows/codeql.yml` en el repositorio. Usa advanced setup siempre que necesites comandos de compilación personalizados, configuraciones de matriz con modos de compilación mixtos, paquetes de consultas `.ql` personalizados, filtros `paths-ignore`, etiquetas específicas de runner (como `runs-on: [self-hosted, linux]`) o cargas SARIF de terceros. No puedes ejecutar default setup y un workflow avanzado de CodeQL Actions simultáneamente en el mismo repositorio; habilitar advanced setup deshabilita default setup para CodeQL.

La **CI externa** utiliza la **CodeQL CLI** independiente (descargada como paquete de lanzamiento o preinstalada en agentes de Jenkins, Azure Pipelines, CircleCI o GitLab CI) para construir la base de datos localmente, ejecutar el análisis y subir el archivo SARIF resultante a GitHub por HTTPS. Esta ruta preserva las cadenas de herramientas locales existentes, runners de hardware especializado y espejos de artefactos aislados, manteniendo centralizadas las alertas en GitHub.

| Opción de despliegue | Archivo de workflow en el repo | Personalización de compilación | Ubicación del runner | Caso de uso típico |
|---|---|---|---|---|
| **Default setup** | Ninguno (administrado por GitHub) | Solo suite de consultas (`default` / `security-extended`) y selección de lenguajes | Runners alojados por GitHub o configurados por la org | Despliegues rápidos en repositorios estándar |
| **Advanced setup** | Sí (`.github/workflows/codeql.yml`) | Control YAML completo, pasos de compilación propios, paquetes personalizados, SARIF de terceros | GitHub Actions (`ubuntu-latest`, self-hosted) | Compilaciones complejas, consultas propias, categorías de monorrepositorio |
| **CI externa** | Administrado en Jenkins / Azure DevOps / etc. | Control total del pipeline de CI nativo mediante la CLI `codeql` | Agentes de CI externos | Granjas de compilación reguladas o heredadas fuera de GitHub Actions |

:::exam-lens Señales de decisión entre default y advanced setup
En GH-500, busca tres señales que descartan **default setup**: indicadores de compilación personalizados o autenticación contra registros privados de artefactos durante la compilación, consultas CodeQL personalizadas o archivos `.github/codeql/codeql-config.yml`, y programaciones de análisis o exclusiones de rutas no predeterminadas. Cualquiera de estos casos requiere **advanced setup** (o CI externa con CodeQL CLI).
:::

## Anatomía de un workflow avanzado de CodeQL en Actions

Un workflow avanzado de CodeQL ejecuta tres etapas principales dentro de un trabajo: checkout del repositorio e inicialización de la herramienta, extracción o compilación del código fuente, y análisis de la base de datos más carga de SARIF.

```yaml
name: "CodeQL"

on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "30 2 * * 1"

jobs:
  analyze:
    name: Analyze (${{ matrix.language }})
    runs-on: ubuntu-latest
    permissions:
      actions: read
      contents: read
      security-events: write

    strategy:
      fail-fast: false
      matrix:
        include:
          - language: javascript-typescript
            build-mode: none

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Initialize CodeQL
        uses: github/codeql-action/init@v3
        with:
          languages: ${{ matrix.language }}
          build-mode: ${{ matrix.build-mode }}

      - name: Perform CodeQL Analysis
        uses: github/codeql-action/analyze@v3
        with:
          category: "/language:${{ matrix.language }}"
```

Presta especial atención al bloque **`permissions`** a nivel de workflow o de trabajo. Cuando un repositorio restringe el `GITHUB_TOKEN` predeterminado a permisos de solo lectura (una línea base estándar de endurecimiento de seguridad), los trabajos de CodeQL fallan al subir resultados a menos que concedas explícitamente:

- **`security-events: write`**: Necesario para subir resultados de análisis SARIF al almacén de alertas de Code Security del repositorio.
- **`contents: read`**: Necesario para que `actions/checkout` lea archivos fuente en repositorios privados o internos.
- **`actions: read`**: Necesario en repositorios privados para que `github/codeql-action/init` verifique el estado del workflow y recupere detalles de configuración.

:::warning Permisos de token con mínimo privilegio en pull requests de forks
Los pull requests procedentes de **forks** públicos se ejecutan con un `GITHUB_TOKEN` de solo lectura y no pueden escribir en `security-events` del repositorio ascendente. GitHub gestiona el análisis de PR basados en forks de forma segura sin conceder tokens de escritura a ramas de PR no confiables; evita usar `pull_request_target` con checkouts no confiables para eludir este límite, ya que hacerlo expone secretos del repositorio y tokens de escritura a código arbitrario del fork.
:::

Ahora practica reparar un archivo de workflow de CodeQL incompleto en el entorno de trabajo del navegador.

```oca-lab
{
  "id": "ghs-l-4-2-workflow-yaml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/workflows/codeql.yml",
  "title": "Corregir permisos y acciones de CodeQL en codeql.yml",
  "prompt": "Actualiza el workflow para que el trabajo analyze conceda security-events: write, inicialice CodeQL con github/codeql-action/init@v3 para python y complete el análisis con github/codeql-action/analyze@v3.",
  "trademark": "Simulación en el navegador basada en la documentación de GitHub. GitHub, CodeQL y GitHub Advanced Security son marcas comerciales de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "starter": "name: CodeQL\non:\n  push:\n    branches: [main]\njobs:\n  analyze:\n    runs-on: ubuntu-latest\n    permissions:\n      contents: read\n      security-events: TODO\n    steps:\n      - uses: actions/checkout@v4\n      - name: Initialize CodeQL\n        uses: TODO_INIT\n        with:\n          languages: python\n      - name: Perform CodeQL Analysis\n        uses: TODO_ANALYZE\n",
  "hint": "Reemplaza TODO por write, TODO_INIT por github/codeql-action/init@v3 y TODO_ANALYZE por github/codeql-action/analyze@v3.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplaza todos los marcadores TODO con referencias válidas de permisos y acciones."
    }
  ],
  "tests": [
    {
      "name": "Concede el permiso security-events: write",
      "mustMatch": "^\\s+security-events:\\s*write\\s*$",
      "okMsg": "El token del trabajo puede subir resultados SARIF a GitHub Code Security.",
      "failMsg": "Establece security-events: write debajo de permissions."
    },
    {
      "name": "Inicializa CodeQL con init@v3",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/init@v3\\s*$",
      "okMsg": "Paso de inicialización de CodeQL configurado.",
      "failMsg": "Establece uses: github/codeql-action/init@v3 en el paso Initialize CodeQL."
    },
    {
      "name": "Analiza la base de datos con analyze@v3",
      "mustMatch": "^\\s+uses:\\s*github/codeql-action/analyze@v3\\s*$",
      "okMsg": "Paso de análisis de CodeQL y carga de SARIF configurado.",
      "failMsg": "Establece uses: github/codeql-action/analyze@v3 en el paso Perform CodeQL Analysis."
    }
  ]
}
```

## Integrar sistemas de CI externos con CodeQL CLI

Cuando las compilaciones se ejecutan dentro de Jenkins, Azure Pipelines o un servidor de compilación local, reemplazas el envoltorio de GitHub Actions por la **CodeQL CLI** (`codeql`). La CLI refleja exactamente las tres fases del workflow de Actions:

1. **Crear la base de datos (`codeql database create`)**: Para lenguajes interpretados (`python`, `javascript-typescript`, `ruby`), no se necesita comando de compilación. Para lenguajes compilados, pasa `--command` envolviendo tu script nativo de compilación para que CodeQL rastree las invocaciones del compilador.
2. **Analizar la base de datos (`codeql database analyze`)**: Ejecuta la suite de consultas objetivo (como `codeql/java-queries:codeql-suites/java-security-extended.qls`) y genera salida con `--format=sarif-latest`.
3. **Subir SARIF (`codeql github upload-results`)**: Autentícate con un token de instalación de GitHub App o un personal access token con alcance `security_events` (o permiso de escritura `code-scanning` en un token granular) y pasa los metadatos exactos `--commit`, `--ref` y `--repository`.

```bash
# 1. Crear una base de datos CodeQL mientras se ejecuta la compilación externa de Maven
codeql database create codeql-db-java \
  --language=java-kotlin \
  --source-root=. \
  --command="mvn clean package -DskipTests"

# 2. Analizar la base de datos y escribir un archivo SARIF 2.1.0
codeql database analyze codeql-db-java \
  codeql/java-queries:codeql-suites/java-security-extended.qls \
  --format=sarif-latest \
  --output=java-results.sarif

# 3. Subir resultados a GitHub Code Security
codeql github upload-results \
  --repository=retail-org/payments-core \
  --ref="refs/heads/main" \
  --commit="$(git rev-parse HEAD)" \
  --sarif=java-results.sarif \
  --github-auth-stdin < /run/secrets/ghas-token
```

Pasar `--github-auth-stdin` mantiene las credenciales fuera de las líneas de comandos de procesos y de los registros de consola de Jenkins. Ten en cuenta también que el valor `--ref` debe coincidir con el formato exacto de referencia Git esperado por GitHub (`refs/heads/<rama>` para pushes a ramas, o `refs/pull/<numero_pr>/merge` para validación de pull requests) para que las alertas se asignen limpiamente sobre los diffs del pull request.

:::predict Predice antes de comprobar: tu pipeline de Jenkins compila una rama de pull request localmente y ejecuta `codeql github upload-results` con `--ref=refs/heads/feature/checkout` en lugar de `refs/pull/412/merge`, mientras el PR apunta a `main`. ¿Dónde aparecen las alertas?
Las alertas se registran contra la rama `feature/checkout` en lugar de mostrarse como **comprobaciones de pull request** en el PR #412. Para poblar las anotaciones del pull request y activar comprobaciones de estado en el PR desde un sistema de CI externo, sube los resultados contra `refs/pull/<numero>/merge` (o la referencia de cabecera del PR configurada para el análisis del pull request) que coincida con el SHA de commit evaluado por GitHub.
:::

Volviendo al grupo de ingeniería minorista, el equipo habilita **default setup** en los 140 microservicios estándar en cuestión de minutos, confirma archivos `.github/workflows/codeql.yml` de **advanced setup** con `security-events: write` para los 25 servicios C# personalizados y configura Jenkins en los 15 servicios de pago regulados para ejecutar **CodeQL CLI** y publicar SARIF mediante `codeql github upload-results`.
