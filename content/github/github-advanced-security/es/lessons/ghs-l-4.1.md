---
id: ghs-l-4.1
exam: github-advanced-security
lang: es
title: "Elegir entre CodeQL nativo y análisis de código con SARIF de terceros"
summary: "Compara el análisis semántico de GitHub CodeQL frente a analizadores estáticos de terceros y diseña flujos de ingestión SARIF 2.1.0 interoperables dentro de los límites de GitHub Code Security."
---

:::brief Auditoría de consolidación de múltiples escáneres
Un equipo de ingeniería de plataforma en una fintech ejecuta tres herramientas de seguridad distintas en su monorrepositorio de microservicios: CodeQL para servicios Java y TypeScript, Trivy para errores de configuración en contenedores y Terraform, y Semgrep para reglas internas personalizadas de API. Los desarrolladores ignoran los hallazgos ocultos en registros de CI externos y los revisores de seguridad carecen de un lugar único para rastrear regresiones en pull requests. Consolidar las tres salidas en GitHub Code Security mediante SARIF ofrece a los revisores una lista unificada de alertas preservando las fortalezas de cada analizador.
:::

## Análisis nativo con CodeQL y escáneres de terceros

GitHub Code Security admite dos modelos complementarios para el análisis estático de código: análisis nativo impulsado por **CodeQL** e ingestión de resultados de **herramientas de análisis estático de terceros** mediante el formato Static Analysis Results Interchange Format (**SARIF**). Elegir entre ambos depende del tipo de artefacto, la cobertura de lenguajes, la profundidad del análisis y el presupuesto operativo.

CodeQL trata el código fuente como datos. En lugar de explorar texto sin formato con expresiones regulares, CodeQL extrae una **base de datos** relacional intermedia que contiene el árbol de sintaxis abstracta (AST), el grafo de flujo de control, la jerarquía de tipos y las relaciones de flujo de datos del programa. Luego, consultas escritas en el lenguaje declarativo **QL** recorren esa base de datos para rastrear entradas de usuario no confiables desde una **fuente (source)** (como un parámetro de solicitud HTTP) a través de límites de funciones hasta un **sumidero (sink)** peligroso (como una ejecución SQL o una invocación de shell). Este enfoque semántico detecta inyecciones entre múltiples archivos, deserialización entre funciones y saltos de ruta (path traversal) que los linters basados en patrones pasan por alto, manteniendo bajos los falsos positivos porque los sanitizadores en la ruta suprimen alertas inválidas.

Las herramientas de terceros cubren áreas fuera del alcance de lenguajes o dominios de CodeQL. Los escáneres de infraestructura como código (IaC), como Checkov o tfsec, evalúan manifiestos de Terraform, Bicep y Kubernetes. Los escáneres de imágenes de contenedores como Trivy revisan paquetes del sistema operativo y directivas de Dockerfile. Motores de reglas ligeros como Semgrep aplican convenciones de codificación específicas de la organización en segundos sin compilar binarios. Puedes ejecutar estas herramientas dentro de GitHub Actions o runners de CI externos y subir su salida SARIF directamente a la pestaña **Security** del repositorio junto con las alertas de CodeQL.

| Capacidad | CodeQL nativo | Escáner SARIF de terceros |
|---|---|---|
| **Modelo de análisis** | Base de datos relacional semántica y flujo de datos interprocedimental | Varía según el proveedor (patrones AST, regex, grafo IaC, capas de contenedor) |
| **Objetivos admitidos** | C/C++, C#, Go, Java, Kotlin, JavaScript, TypeScript, Python, Ruby, Swift, GitHub Actions | IaC (Terraform, Kubernetes), contenedores, lenguajes no admitidos (PHP, Scala, Elixir) |
| **Compatibilidad con Autofix** | Copilot Autofix y Agentic Autofix admitidos en alertas de CodeQL | No generado por GitHub Autofix (depende de metadatos de corrección de terceros si existen) |
| **Ruta de configuración** | Default setup (sin workflow) o Advanced setup (`github/codeql-action`) | Workflow de Actions o CI externa que llama a `upload-sarif` o a la REST API |
| **Integración en la UI de alertas** | Rutas completas de flujo de datos, anotaciones en PR, Security Overview | Anotaciones en PR, Security Overview, seguimiento del ciclo de vida de alertas |

:::exam-lens Elegir el analizador correcto en GH-500
Los escenarios del examen suelen emparejar una tecnología objetivo con un requisito de análisis. Si un equipo necesita seguimiento de contaminación (taint tracking) interprocedimental en un servicio compilado de Java o C#, elige **CodeQL**. Si un equipo necesita analizar planes de Terraform, Dockerfiles o un lenguaje no admitido como PHP manteniendo todas las alertas dentro de la pestaña Security de GitHub, elige una **herramienta de terceros que exporte SARIF 2.1.0**.
:::

## Cómo funciona la interoperabilidad con SARIF 2.1.0

SARIF (Static Analysis Results Interchange Format) es un esquema JSON estándar de OASIS diseñado para intercambiar hallazgos de análisis estático entre herramientas y plataformas. GitHub Code Security ingiere archivos **SARIF versión 2.1.0**. Cuando un workflow sube un documento SARIF, GitHub analiza cada ejecución, registra las reglas, asigna las ubicaciones de archivos a commits del repositorio y diffs de pull requests, y muestra alertas con comentarios en línea en los pull requests.

Un archivo SARIF válido para el análisis de código de GitHub se centra en el arreglo `runs`. Cada objeto de ejecución contiene dos secciones críticas:

1. **`tool.driver`**: Identifica el nombre del escáner, la versión semántica y el arreglo `rules`. Cada regla define un `id`, `shortDescription`, `fullDescription`, `help` y `properties` como `security-severity` (una puntuación numérica de `0.0` a `10.0` usada para calcular etiquetas de gravedad Critical, High, Medium o Low) y `tags` (incluidos identificadores CWE como `external/cwe/cwe-089`).
2. **`results`**: Enumera hallazgos individuales que referencian un `ruleId`, un `level` opcional (`error`, `warning`, `note`), `message`, `locations` (`uri` del archivo relativo a la raíz del repositorio y números de línea/columna en `region`), `codeFlows` opcionales para pasos de flujo de datos y `partialFingerprints` para el seguimiento de identidad de alertas.

```json
{
  "$schema": "https://json.schemastore.org/sarif-2.1.0.json",
  "version": "2.1.0",
  "runs": [
    {
      "tool": {
        "driver": {
          "name": "InternalPolicyScanner",
          "semanticVersion": "2.4.0",
          "rules": [
            {
              "id": "IAC-014",
              "shortDescription": { "text": "Public S3 bucket ACL configured" },
              "help": { "text": "Set bucket ACL to private and block public access." },
              "properties": {
                "tags": ["security", "external/cwe/cwe-284"],
                "security-severity": "8.2"
              }
            }
          ]
        }
      },
      "results": [
        {
          "ruleId": "IAC-014",
          "level": "error",
          "message": { "text": "Bucket analytics-raw grants public read access." },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": { "uri": "infra/storage.tf", "uriBaseId": "%SRCROOT%" },
                "region": { "startLine": 18, "startColumn": 3 }
              }
            }
          ],
          "partialFingerprints": {
            "primaryLocationLineHash": "9e4a1c7f20b3d112:1"
          }
        }
      ]
    }
  ]
}
```

Dos campos gobiernan la estabilidad de las alertas entre commits: **`partialFingerprints`** y **`automationDetails.id`** (o la entrada `category` en `github/codeql-action/upload-sarif`). Sin una huella digital estable, GitHub intenta calcular hashes basados en líneas, lo que puede causar alertas duplicadas o huérfanas cuando líneas no relacionadas cambian de posición en un archivo. Proporcionar un mapa determinista de `partialFingerprints` garantiza que si un desarrollador mueve una función vulnerable 20 líneas hacia abajo, GitHub actualice la alerta abierta existente en lugar de cerrarla y abrir una nueva.

Del mismo modo, establecer un valor distinto de **`category`** (mapeado en `run.automationDetails.id`) evita que la carga de una herramienta sobrescriba alertas producidas por otro escáner u otro componente en el mismo commit. Cuando dos cargas comparten el mismo SHA de commit, ref y categoría, GitHub trata la carga posterior como un reemplazo para esa categoría y marca las alertas ausentes como `fixed`. Si tu monorrepositorio ejecuta tanto Trivy como Checkov en `main`, asigna categorías separadas como `trivy-container` y `checkov-terraform` para que ninguna carga borre los hallazgos de la otra.

:::warning Las colisiones de categorías borran alertas
Si un repositorio ejecuta múltiples cargas SARIF en la misma rama sin valores distintos de `category` (o `automationDetails.id`), cada nueva carga sobrescribe el análisis anterior de la categoría predeterminada. Las alertas de la primera herramienta aparecen repentinamente como `fixed` aunque los fallos subyacentes sigan presentes en el repositorio.
:::

## Límites aplicados de carga SARIF y comportamiento de truncamiento

GitHub aplica límites estrictos de tamaño y volumen en la ingestión de SARIF para mantener ágiles las comprobaciones de pull requests y evitar el agotamiento del almacenamiento. Comprender qué límites provocan un rechazo inmediato frente a un truncamiento silencioso es fundamental al integrar escáneres de terceros con mucho ruido.

| Propiedad SARIF | Límite estricto o flexible | Comportamiento cuando se supera |
|---|---|---|
| **Tamaño del archivo comprimido con gzip** | Máximo 10 MB | Carga rechazada con error Payload Too Large |
| **Ejecuciones (`runs`) por archivo SARIF** | Máximo 20 ejecuciones | Carga rechazada |
| **Reglas (`rules`) por ejecución** | Máximo 25,000 reglas | Carga rechazada |
| **Resultados (`results`) por ejecución** | 25,000 permitidos; se almacenan los 5,000 principales | Truncado a los 5,000 resultados principales priorizados por gravedad |
| **Ubicaciones (`locations`) por resultado** | 1,000 permitidas; se almacenan las 100 principales | Truncado a las 100 ubicaciones principales |
| **Ubicaciones de flujo de hilo por resultado** | 10,000 permitidas; se almacenan las 1,000 principales | Truncado a las 1,000 ubicaciones principales |

Ten en cuenta la distinción entre **10 MB comprimidos con gzip** y **5,000 resultados almacenados**. Un archivo JSON SARIF sin comprimir de 45 MB a menudo se comprime por debajo de 5 MB con `gzip` y supera el límite de transporte, mientras que una carga sin comprimir mediante scripts personalizados falla de inmediato. Por el contrario, si un análisis inicial de un código base heredado genera 8,400 hallazgos en una sola ejecución, GitHub acepta la carga (hasta 25,000 resultados) y almacena solo los **5,000 principales** ordenados por gravedad, emitiendo una advertencia en la ejecución del workflow y en el estado del análisis.

:::predict Predice antes de comprobar: tu workflow de Checkov sube un archivo SARIF comprimido con gzip de 4.2 MB que contiene 7,200 resultados en una ejecución, y ningún resultado tiene propiedad `security-severity`. ¿La carga falla, tiene éxito por completo o tiene éxito con truncamiento?
La carga **tiene éxito con truncamiento**. Dado que 4.2 MB comprimidos con gzip están por debajo del límite estricto de 10 MB y 7,200 resultados están por debajo del límite estricto de 25,000 por ejecución, GitHub acepta la carga útil, conserva los **5,000** resultados principales y descarta los 2,200 restantes. Agregar propiedades `security-severity` a las reglas asegura que los hallazgos críticos sobrevivan al truncamiento, o dividir los análisis por directorio y categoría mantiene cada ejecución por debajo de 5,000 resultados.
:::

## Subir SARIF de terceros desde GitHub Actions

En GitHub Actions, las herramientas de terceros escriben un archivo `.sarif` durante un paso de compilación y lo entregan a `github/codeql-action/upload-sarif@v3`. El trabajo requiere el permiso `security-events: write` (además de `contents: read` para hacer checkout del código, y `actions: read` en repositorios privados al referenciar artefactos del workflow).

```yaml
name: Third-party IaC scan
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  terraform-scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
    steps:
      - name: Checkout code
        uses: actions/checkout@v4

      - name: Run Trivy config scan
        uses: aquasecurity/trivy-action@0.28.0
        with:
          scan-type: config
          scan-ref: infra/
          format: sarif
          output: trivy-iac.sarif
        continue-on-error: true

      - name: Upload SARIF results
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy-iac.sarif
          category: trivy-iac
```

Establecer `continue-on-error: true` en el paso del escáner evita que un código de salida distinto de cero aborte el trabajo antes de que `upload-sarif` publique los hallazgos en la pestaña Security. La aplicación de bloqueos se controla luego de forma centralizada mediante **reglas de protección de análisis de código (code scanning protection rulesets)** de GitHub en lugar de códigos de salida ad hoc en archivos YAML individuales.

Volviendo a la auditoría del monorrepositorio de la fintech, el equipo de plataforma mantiene **CodeQL** para el análisis semántico de flujo de datos en Java y TypeScript, exporta **Trivy** (`category: trivy-iac`) y **Semgrep** (`category: semgrep-guardrails`) como SARIF 2.1.0 con `partialFingerprints` deterministas, y aplica un mapeo de `security-severity` en reglas personalizadas para que todas las alertas se muestren de forma coherente en la pestaña Security del repositorio y en Security Overview.
