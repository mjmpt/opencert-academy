---
id: ghs-l-3.3
exam: github-advanced-security
lang: es
title: "Dependency Review, comprobaciones previas al merge y validación de cumplimiento de licencias"
summary: "Inspeccione diffs de manifiestos y lockfiles en pull requests mediante Dependency Review y aplique puertas de severidad, paquetes, alcance y licencias SPDX usando actions/dependency-review-action."
---

:::brief Escalado legal y de AppSec tras el merge de una pull request
Un ingeniero de frontend añadió un único paquete npm de renderizado PDF en una pull request y el diff del lockfile abarcó 1,400 líneas. Ningún revisor recorrió `package-lock.json` línea por línea, por lo que la pull request se fusionó en `main`. Dos días después, Dependabot generó dos alertas de severidad alta en subpaquetes transitivos y Legal descubrió que una dependencia anidada llevaba una licencia **AGPL-3.0**, incompatible con la política propietaria de distribución SaaS de la empresa.
:::

## Desplazar la visibilidad de la cadena de suministro hacia las pull requests

Las alertas de Dependabot protegen `main` **después** de que aterriza un cambio de manifiesto, lo que obliga a los equipos a aplicar parches urgentes posteriores al merge o retrabajo legal. **Dependency review** (gratuita en repositorios públicos en GitHub.com e incluida con **GitHub Code Security** para repositorios privados e internos de organizaciones) traslada la inspección de la cadena de suministro directamente al flujo de revisión de la pull request.

Cada vez que una pull request modifica un manifiesto o lockfile compatible, GitHub calcula un **dependency diff** estructurado entre la rama base y la rama de origen y muestra un panel de **Dependency review** dentro de la pestaña **Files changed** de la pull request. Los revisores ven:

- **Paquetes añadidos, eliminados y actualizados** tanto en dependencias **directas** como **indirectas (transitivas)** dentro de los lockfiles.
- **Vulnerabilidades conocidas** asociadas desde la GitHub Advisory Database con insignias de severidad.
- **Metadatos de licencias** (identificadores SPDX como `MIT`, `Apache-2.0`, `BSD-3-Clause`, `GPL-3.0` o `UNKNOWN`).
- **Señales de madurez del paquete**: Fecha o antigüedad de publicación (útil para detectar paquetes recién creados o sospechosos de typosquatting) y número de proyectos dependientes que usan esa versión.

Los diffs visuales ayudan a los revisores humanos, pero bajo presión de fechas los revisores pasan advertencias por alto. Combinar Dependency Review con cumplimiento automatizado en CI convierte los metadatos de avisos en una puerta de fusión obligatoria.

| Capacidad | Dependency review (diff enriquecido en UI de PR) | `actions/dependency-review-action` | Alertas de Dependabot posteriores al merge |
|---|---|---|---|
| **Momento de ejecución** | Vista interactiva en la pestaña `Files changed` de la PR | Comprobación automatizada de GitHub Actions en `pull_request` | Monitoreo continuo en la rama predeterminada |
| **Bloquea el merge automáticamente** | No (interfaz informativa para revisores) | Sí (cuando se combina con comprobación requerida en protección de rama o ruleset) | No (alerta después del merge) |
| **Verifica severidad de vulnerabilidades** | Muestra todos los avisos conocidos | Umbral configurable (`fail-on-severity`) | Informa todos los avisos coincidentes |
| **Aplica reglas de licencias SPDX** | Muestra las licencias detectadas | Aplica `deny-licenses` o `allow-licenses` | No verifica licencias |
| **Evalúa deltas transitivos en lockfiles** | Sí | Sí (más instantáneas de Dependency Submission API para compilaciones) | Sí |

:::exam-lens Prerrequisitos para Dependency Review y reglas de políticas de licencias
En GH-500, verifique dos prerrequisitos de arquitectura antes de recomendar Dependency Review:
1. El **Dependency graph** debe estar habilitado en el repositorio (y **GitHub Code Security** licenciado para repositorios privados e internos).
2. En `actions/dependency-review-action`, **`allow-licenses` y `deny-licenses` son mutuamente excluyentes**: no puede especificar ambas entradas en el mismo paso. Elija una lista de permitidas (`allow-licenses`) para productos estrictamente regulados que solo admiten `MIT`, `Apache-2.0` o `BSD-3-Clause`, o una lista de denegadas (`deny-licenses`) cuando solo estén prohibidas licencias copyleft concretas como `GPL-3.0` y `AGPL-3.0`.
:::

## Automatización de cumplimiento con `actions/dependency-review-action`

Para convertir dependency review en una comprobación de estado obligatoria, añada un flujo de trabajo de GitHub Actions activado con `pull_request` y exija esa comprobación dentro de un **ruleset** de repositorio o regla de protección de rama. Observe el bloque `permissions` y las entradas de configuración clave:

```yaml
name: Dependency Review Gate
on:
  pull_request:
    branches: [ main, "release/*" ]

permissions:
  contents: read
  pull-requests: write

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Enforce vulnerability, license, and package policies
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          fail-on-scopes: runtime
          deny-licenses: GPL-3.0, AGPL-3.0, LGPL-3.0
          deny-packages: pkg:npm/event-stream, pkg:npm/ua-parser-js@0.7.29
          warn-only: false
          comment-summary-in-pr: on-failure
```

Comprender cómo se comporta cada entrada evita suposiciones erróneas durante el despliegue:

- **`fail-on-severity`**: Hace fallar la comprobación si cualquier dependencia añadida o actualizada introduce una vulnerabilidad igual o superior al umbral elegido (`low`, `moderate`, `high` o `critical`).
- **`fail-on-scopes`**: Controla si las comprobaciones fallan solo en dependencias `runtime` o también en dependencias `development` (por defecto evalúa `runtime`). Tenga en cuenta que si un lockfile carece de metadatos de alcance, los paquetes suelen tratarse de forma conservadora como `runtime`.
- **`deny-licenses` frente a `allow-licenses`**: Verifica cadenas de licencia SPDX detectadas. Use **`allow-licenses`** cuando Legal exija aprobación explícita de licencias desconocidas o personalizadas (los paquetes `UNKNOWN` fallan una comprobación `allow-licenses` salvo que se exceptúen mediante `allow-dependencies-licenses`).
- **`deny-packages` y `deny-groups`**: Bloquean paquetes comprometidos conocidos o espacios de nombres específicos de npm/Maven mediante Package URL (`purl`) incluso antes de que se asigne un CVE.
- **`comment-summary-in-pr`**: Publica una tabla Markdown concisa directamente en la PR (`always`, `on-failure` o `never`), requiriendo el permiso `pull-requests: write` en el token del flujo de trabajo. Para PR desde forks en repositorios públicos donde `pull-requests: write` está restringido en forks no confiables, establezca `comment-summary-in-pr: never` o proteja explícitamente los pasos de comentario.
- **`warn-only: true`**: Útil durante la primera semana de adopción para recopilar incumplimientos de política y publicar comentarios en PR sin bloquear fusiones mientras los equipos limpian metadatos de licencia `UNKNOWN` ruidosos o documentan excepciones existentes en `allow-dependencies-licenses`.
- **`external-dependency-submission-wait-timeout`**: Al combinar `actions/dependency-review-action` con un trabajo o flujo separado de compilación que envía instantáneas de Maven o Gradle mediante la Dependency Submission API, configure la acción para esperar la instantánea de dependencias del commit head antes de comparar contra la rama base.

## Gestión de compilaciones mediante Dependency Review API y Submission API

En proyectos de Java (Maven/Gradle), C/C++ o Rust que no confirman lockfiles resueltos (o cuando banderas condicionales de compilación alteran dependencias), los diffs estáticos de manifiestos en una pull request no pueden ver paquetes transitivos. GitHub permite combinar dos API en CI:

1. En el flujo de trabajo de la PR, compile el proyecto y envíe la instantánea de dependencias resuelta del commit head a la **Dependency Submission API** (usando una acción de ecosistema como `gradle/actions/dependency-submission` o `advanced-security/maven-dependency-submission-action`).
2. Compare esa instantánea enviada contra el dependency graph de la rama base usando la **Dependency Review REST API** (`GET /repos/{owner}/{repo}/dependency-graph/compare/{basehead}`) o `actions/dependency-review-action` configurada para esperar y leer instantáneas enviadas.

:::warning Limitaciones de token en PR de forks con `actions/dependency-review-action`
Cuando un colaborador abre una pull request desde un **fork** externo en un repositorio público, GitHub entrega un `GITHUB_TOKEN` de solo lectura a los flujos `pull_request` por seguridad. Establecer `comment-summary-in-pr: on-failure` o `always` fallará al intentar publicar el comentario en la PR con un error de permiso 403 salvo que se proteja o deshabilite para PR de forks, aunque la comprobación de comparación de dependencias en sí tenga éxito con `contents: read`.
:::

## Prueba de la API REST de Dependency Review con la CLI

Los ingenieros de plataforma pueden probar comparaciones de dependencias entre ramas directamente desde la terminal con `gh api` antes de imponer una puerta en el flujo de trabajo:

```bash
# Compare dependencies between main and a feature branch using the Dependency Review API
gh api "repos/octo-web/storefront/dependency-graph/compare/main...feature/pdf-export" \
  --jq '.[] | {
    change: .change_type,
    pkg: .package_url,
    license: .license,
    vulns: ([.vulnerabilities[]?.severity] | join(","))
  }'
```

Inspeccionar `.change_type` (`added`, `removed`), `.license` y `.vulnerabilities` confirma exactamente qué ve `actions/dependency-review-action` en el delta de la pull request.

:::predict Prediga antes de comprobar: un desarrollador abre una PR actualizando `express` de `4.17.1` (que tenía una vulnerabilidad moderada conocida) a `4.19.2` (parcheada), mientras `package-lock.json` sigue conteniendo una vulnerabilidad `high` sin tocar en un paquete no relacionado `lodash` ya presente en `main`. Su flujo ejecuta `actions/dependency-review-action@v4` con `fail-on-severity: high`. ¿Fallará la PR?
No. El motor de comparación de Dependency Review evalúa únicamente las dependencias **modificadas** introducidas en el diff de la PR (`4.19.2` de `express`). Como `lodash` ya estaba presente exactamente en esa versión en `main` y no se añadió ni actualizó en esta PR, la comprobación de Dependency Review pasa.
:::

## Prevención de futuras sorpresas de licencias y transitivas

Volviendo al escalado legal y de AppSec posterior al merge:

- **Habilitar Dependency Review y añadir `actions/dependency-review-action@v4`** a cada flujo de trabajo de repositorio en `pull_request`, configurando `fail-on-severity: high` y `deny-licenses: GPL-3.0, AGPL-3.0` (o una política explícita `allow-licenses` aprobada por Legal).
- **Exigir la comprobación de estado del trabajo `dependency-review`** en un ruleset de repositorio de la organización dirigido a `main` y `release/*` para que ningún diff extenso de lockfile pueda fusionarse sin verificación automatizada de vulnerabilidades transitivas y licencias.
