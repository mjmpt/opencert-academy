---
id: ghs-l-6.4
exam: github-advanced-security
lang: es
title: "Automatizar workflows de CodeQL y gobernanza de seguridad mediante APIs REST y GraphQL"
summary: "Escala CodeQL en cientos de repositorios usando default setup masivo y workflows reutilizables de Actions, y automatiza la postura de seguridad y pipelines SARIF con las APIs REST y GraphQL de GitHub."
---

:::brief Gestionar CodeQL e informes de cumplimiento en 600 repositorios
Una empresa de software en la nube tiene 600 repositorios repartidos en tres organizaciones de GitHub. Mantener 600 archivos `.github/workflows/codeql.yml` por separado manualmente genera caos de mantenimiento cada vez que se actualizan las versiones de acciones de CodeQL, y la dirección solicita una exportación nocturna automatizada de todas las alertas abiertas Critical/High de CodeQL y Dependabot hacia un almacén interno de riesgos. Combinar **workflows reutilizables** gobernados centralmente, APIs masivas de **default setup** y consultas paginadas de **REST y GraphQL** escala tanto el análisis como la gobernanza de forma limpia.
:::

## Escalar CodeQL: default setup masivo frente a workflows reutilizables

Las organizaciones que operan cientos de repositorios deben evitar copiar y pegar manualmente archivos `.github/workflows/codeql.yml` idénticos. En su lugar, combina dos patrones centralizados:

1. **Default setup a escala (para repositorios estándar)**: Usa una **Security Configuration** de organización (o la REST API de Code Scanning Default Setup) para habilitar y gestionar CodeQL en repositorios elegibles con cero archivos YAML. GitHub gestiona automáticamente las actualizaciones del motor CodeQL, la detección de lenguajes y la cadencia programada.
2. **Workflows reutilizables gestionados centralmente (`workflow_call`) + `codeql-config.yml` compartido (para repositorios avanzados)**: Para repositorios que necesitan indicadores de compilación propios, runners autoalojados o paquetes de consultas personalizados, ubica un workflow reutilizable versionado dentro de un repositorio central de gobernanza (como `acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2`) y una configuración central de CodeQL (`.github/codeql/org-config.yml`). Los repositorios individuales confirman un workflow invocador mínimo de 12 líneas que hereda cada actualización cuando avanza `@v2`.

```yaml
# Workflow invocador en un repositorio de aplicación (.github/workflows/codeql.yml)
name: "Org Standard CodeQL"
on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "20 4 * * 1"

jobs:
  codeql:
    permissions:
      actions: read
      contents: read
      security-events: write
    uses: acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2
    with:
      language: java-kotlin
      build-mode: manual
      build-command: "mvn -B package -DskipTests"
```

Observa el bloque `permissions` en el trabajo invocador: los workflows reutilizables no pueden elevar permisos por encima de lo que el invocador concede explícitamente, por lo que `security-events: write` debe declararse en el invocador (o como predeterminado del workflow) para que la carga SARIF tenga éxito.

Dentro del repositorio central de gobernanza (`acme-org/security-workflows/.github/workflows/reusable-codeql.yml`), el workflow reutilizable invocado define entradas `on.workflow_call` (`language`, `build-mode`, `build-command`) y fija SHAs de commit o etiquetas de versión exactas y validadas para `actions/checkout`, `github/codeql-action/init` y `github/codeql-action/analyze`. Fijar acciones de terceros o de CodeQL mediante SHA completo de commit dentro del workflow central protege a cada repositorio invocador frente a manipulaciones en la cadena de suministro ascendente y ofrece a los ingenieros de AppSec un único archivo que actualizar al mejorar runners o suites de consultas.

## Automatizar configuraciones de seguridad y CodeQL mediante REST API

GitHub expone endpoints dedicados de REST API en ámbitos de empresa, organización y repositorio para automatizar aprovisionamiento, vinculación de configuraciones, ingestión SARIF y seguimiento de alertas:

| Tarea de automatización | Endpoint de REST API | Alcance / permiso necesario |
|---|---|---|
| **Listar configuraciones de seguridad de org** | `GET /orgs/{org}/code-security/configurations` | `read:org` / Organization security manager |
| **Adjuntar configuración a repositorios** | `POST /orgs/{org}/code-security/configurations/{configuration_id}/attach` | `write:org` / Organization owner |
| **Configurar default setup de CodeQL** | `PATCH /repos/{owner}/{repo}/code-scanning/default-setup` | `security_events` write / repo admin |
| **Listar alertas de code scanning de empresa** | `GET /enterprises/{enterprise}/code-scanning/alerts` | `security_events` read / enterprise owner |
| **Listar alertas de code scanning de org** | `GET /orgs/{org}/code-scanning/alerts` | `security_events` read / security manager |
| **Comprobar estado de carga SARIF** | `GET /repos/{owner}/{repo}/code-scanning/sarifs/{sarif_id}` | `security_events` read |
| **Actualizar o descartar una alerta** | `PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}` | `security_events` write |

Al automatizar en cientos de repositorios, sigue siempre dos prácticas de ingeniería de API:

- **Usa paginación (`--paginate` o encabezados `Link`)**: La mayoría de los endpoints de listado devuelven por defecto 30 elementos por página (máximo `per_page=100`). Pasar `--paginate` en `gh api` recorre automáticamente todas las páginas.
- **Comprueba el estado de trabajos asíncronos**: Adjuntar una configuración de seguridad o habilitar CodeQL default setup devuelve `202 Accepted` porque GitHub aprovisiona los workflows de forma asíncrona. Consulta periódicamente `GET /repos/{owner}/{repo}/code-scanning/default-setup` (o comprueba `sarifs/{sarif_id}` buscando `processing_status: "complete"`) antes de dar por completada la verificación.

```bash
# 1. Habilitar CodeQL default setup con security-extended en un repo mediante REST API
gh api -X PATCH /repos/acme-org/billing-api/code-scanning/default-setup \
  -f state=configured \
  -f query_suite=security-extended \
  -f 'languages[]=java-kotlin'

# 2. Exportar todas las alertas abiertas Critical y High de code scanning de una organización
gh api --paginate "/orgs/acme-org/code-scanning/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.full_name, number: .number, rule: .rule.id, severity: .rule.security_severity_level, created: .created_at}'

# 3. Adjuntar la configuración personalizada ID 42 a repositorios seleccionados
gh api -X POST /orgs/acme-org/code-security/configurations/42/attach \
  -f scope=selected \
  -F 'selected_repository_ids[]=1048576' \
  -F 'selected_repository_ids[]=2097152'
```

:::exam-lens Elegir la superficie de API adecuada en GH-500
Ten claro cuándo usar **REST** frente a **GraphQL** frente a **Actions**:
- Usa **REST** (`/code-security/configurations`, `/code-scanning/default-setup`, `/code-scanning/alerts`, `/code-scanning/sarifs`, `/secret-scanning/alerts`, `/dependabot/alerts`) para modificar ajustes, adjuntar configuraciones de seguridad en lote, subir SARIF externo y exportar alertas de code/secret scanning.
- Usa **GraphQL** (`vulnerabilityAlerts` en `Repository`, además de metadatos `repository.codeScanning` o inventarios de repositorios de la org) cuando una sola consulta anidada necesite metadatos del repositorio (temas, visibilidad, lenguaje principal, propietarios) combinados con detalles de avisos `securityVulnerability` de Dependabot.
- Usa **workflows reutilizables de Actions** (`workflow_call`) al estandarizar pasos personalizados de compilación CodeQL en repositorios con advanced setup.
:::

## Consultar contexto anidado de vulnerabilidades con GraphQL

Para pipelines de informes de riesgo que combinan atributos del repositorio (visibilidad, estado archivado, lenguaje principal) con la gravedad de avisos de Dependabot y versiones parcheadas en menos viajes HTTP, la **GraphQL API de GitHub** (`https://api.github.com/graphql`) elimina decenas de consultas REST por repositorio. Compara los tres métodos principales de automatización a continuación al diseñar herramientas empresariales:

| Método de automatización | Fortalezas principales | Carga de trabajo típica en GHAS |
|---|---|---|
| **Workflows reutilizables de Actions (`workflow_call`)** | Centraliza compilaciones propias, SHAs fijados de acciones y `codeql-config.yml` compartido | Estandarizar CodeQL avanzado en repositorios de lenguajes compilados |
| **GitHub REST API** | Modifica configuraciones de org, default setup, estados de alertas y cargas SARIF | Incorporación masiva, scripts de clasificación de alertas, ingestión SARIF desde CI externa |
| **GitHub GraphQL API** | Consultas anidadas que unen metadatos del repo, visibilidad y alertas de Dependabot | Exportaciones nocturnas al almacén de riesgos y paneles ejecutivos de cumplimiento |

```bash
# Obtener alertas abiertas de vulnerabilidades de Dependabot con metadatos del repositorio mediante GraphQL
gh api graphql -f query='
  query($org: String!, $cursor: String) {
    organization(login: $org) {
      repositories(first: 50, after: $cursor, isArchived: false) {
        pageInfo { hasNextPage endCursor }
        nodes {
          name
          visibility
          vulnerabilityAlerts(first: 25, states: OPEN) {
            totalCount
            nodes {
              securityVulnerability {
                severity
                package { ecosystem name }
                advisory { ghsaId summary }
                firstPatchedVersion { identifier }
              }
            }
          }
        }
      }
    }
  }
' -f org="acme-org"
```

Filtrar `isArchived: false` directamente dentro de la consulta GraphQL evita desperdiciar puntos de límite de tasa y almacenamiento del panel en repositorios dados de baja. Para organizaciones grandes, inspecciona siempre `pageInfo { hasNextPage endCursor }`, respeta los encabezados `X-RateLimit-Remaining` y `Retry-After` para cumplir los límites de tasa primarios y secundarios de GitHub, y autentica los trabajos automatizados con un **token de instalación de GitHub App** (acotado estrictamente a `Organization administration` o `Code scanning alerts` / `Vulnerability alerts`) en lugar del personal access token de un usuario individual.

:::warning Evita personal access tokens vinculados a empleados individuales para automatización de org
Ejecutar exportaciones nocturnas de cumplimiento o scripts de vinculación de configuraciones con el Personal Access Token (PAT) clásico de un ingeniero falla en el momento en que ese ingeniero cambia de equipo o deja la compañía, y a menudo concede acceso `repo` excesivamente amplio. Autentica la automatización de seguridad de empresa y organización con una **GitHub App** de mínimo privilegio instalada en la organización.
:::

:::predict Predice antes de comprobar: tu script de automatización llama a `GET /orgs/acme-org/code-scanning/alerts?state=open` sin `--paginate` ni `per_page`, y tu organización tiene realmente 185 alertas abiertas. ¿Cuántas alertas devuelve esa única llamada a la API, y cómo recuperas las 185 de forma fiable?
Una única solicitud sin paginación devuelve solo la primera página predeterminada (**30 alertas**, o hasta 100 si se especifica `per_page=100`). Para recopilar las 185 alertas de forma fiable, pasa **`--paginate`** en `gh api` (o sigue el encabezado HTTP `Link: rel="next"` con `per_page=100`).
:::

Volviendo a la empresa de software en la nube con 600 repositorios, el equipo de plataforma habilita **default setup** mediante una configuración de seguridad de organización en 520 repositorios estándar, migra los 80 servicios restantes en lenguajes compilados a un único **workflow reutilizable de CodeQL** mantenido centralmente y programa un pipeline de automatización con GitHub App usando consultas paginadas REST y GraphQL para alimentar paneles nocturnos de riesgo sin exportaciones manuales en hojas de cálculo.
