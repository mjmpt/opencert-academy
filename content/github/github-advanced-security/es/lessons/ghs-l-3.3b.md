---
id: ghs-l-3.3b
exam: github-advanced-security
lang: es
title: "Dependabot version updates avanzado: agrupación, cooldowns y triaje automático"
summary: "Redacte archivos .github/dependabot.yml listos para producción con actualizaciones agrupadas, periodos de espera (cooldowns) de lanzamiento, reglas de exclusión y registros privados, y filtre el ruido de alertas de Dependabot con reglas de auto-dismiss y auto-triage."
---

:::brief Ruido de PR del martes y defensa frente a compromisos de cadena de suministro
Su equipo de plataforma activó las Dependabot version updates básicas en un monorrepositorio que contiene una aplicación web npm y 12 flujos de trabajo de GitHub Actions. En una sola semana, Dependabot abrió 26 pull requests separadas para lanzamientos menores de parche, saturando los runners de CI y a los revisores. Peor aún, arquitectura de seguridad exige un periodo de margen para que Dependabot nunca proponga automáticamente un paquete npm recién publicado pocas horas después de su lanzamiento (reduciendo la exposición a secuestros breves de registros antes de que los responsables retiren versiones maliciosas), manteniendo manejable el ruido de alertas de Dependabot exclusivas de desarrollo.
:::

## Estructura central de `.github/dependabot.yml`

Las **Dependabot version updates** mantienen paquetes y acciones de GitHub al día de manera proactiva, incluso cuando no existe ninguna vulnerabilidad conocida. A diferencia de las Dependabot security updates (que se activan desde un interruptor), las actualizaciones de versión se habilitan únicamente confirmando `.github/dependabot.yml` en la **rama predeterminada** del repositorio.

Todo archivo `dependabot.yml` requiere `version: 2` y una lista `updates:` donde cada entrada declara tres claves obligatorias:

1. **`package-ecosystem`**: Identificador del gestor de paquetes o ecosistema (`npm`, `pip`, `maven`, `gomod`, `cargo`, `docker`, `terraform`, `github-actions` y otros).
2. **`directory`** (o lista **`directories`** para monorrepositorios): Ubicación del manifiesto o archivos de flujo de trabajo respecto a la raíz del repositorio (por ejemplo `"/"`, `"/apps/web"` o `["/services/auth", "/services/billing"]`).
3. **`schedule.interval`**: Cadencia (`daily`, `weekly`, `monthly`, `quarterly`, `semiannually`, `yearly` o `cron`), con claves opcionales `day`, `time` y `timezone`.

Recuerde añadir un bloque dedicado `package-ecosystem: "github-actions"` apuntando a `directory: "/"` para que las acciones de flujo de trabajo de terceros (como `actions/checkout` o `actions/dependency-review-action`) permanezcan parcheadas junto con las bibliotecas de aplicación.

## Control del volumen de PR y riesgo de cadena de suministro con `groups`, `cooldown` e `ignore`

Las actualizaciones de versión sin configurar generan una PR por cada paquete desactualizado. Los equipos maduros combinan `groups`, `cooldown`, `ignore` y `open-pull-requests-limit` dentro de `.github/dependabot.yml` para convertir 26 PR ruidosas en un único paquete semanal ordenado:

| Opción de `dependabot.yml` | Propósito | ¿Afecta también a security updates? | Comportamiento de ejemplo |
|---|---|---|---|
| **`groups`** | Combina múltiples actualizaciones de paquetes en una sola PR agrupada por patrón, tipo de dependencia o tipo de actualización | Sí (cuando se define `applies-to: security-updates`, o con grouped security updates) | Agrupar todas las actualizaciones `minor` y `patch` de npm en una PR semanal |
| **`cooldown`** | Retrasa la apertura de PR de actualización de versión para versiones de paquete recién publicadas | No (los parches de seguridad deben llegar sin demora) | Esperar 7 días (`default-days: 7`) antes de abrir PR para versiones recién publicadas |
| **`ignore`** | Omite paquetes específicos o rangos de versión (`semver-major`, `semver-minor`, `semver-patch`) | Sí (para rangos de versión coincidentes) | Ignorar `version-update:semver-major` para `react` hasta el sprint planificado |
| **`open-pull-requests-limit`** | Limita el máximo simultáneo de PR abiertas de actualización de versión por entrada de ecosistema (por defecto 5) | No (las security updates usan una cuota de PR separada) | Establecer `open-pull-requests-limit: 10` o `0` para pausar temporalmente las PR de versión |
| **`allow`** | Restringe actualizaciones estrictamente a `dependency-name` o `dependency-type` listados (`direct`, `indirect`, `production`, `development`) | Sí | Actualizar solo dependencias `production` en un servicio sensible a estabilidad |
| **`registries`** | Autentica contra registros privados npm, Maven, PyPI o Docker usando secretos de Dependabot | Sí | Descargar paquetes internos `@octo/*` desde GitHub Packages o Artifactory |

Fíjese en la opción **`cooldown`** (`default-days`, `semver-major-days`, `semver-minor-days`, `semver-patch-days`, `include`, `exclude`): cuando un atacante compromete la cuenta de un mantenedor de npm o PyPI y publica una versión de parche envenenada, los lanzamientos maliciosos suelen detectarse y retirarse en un plazo de 24 a 72 horas. Configurar un `cooldown` de 5 o 7 días en actualizaciones de versión rutinarias impide que Dependabot introduzca apresuradamente un lanzamiento nuevo sin revisar en su cola de PR, mientras que las **security updates** omiten los retrasos de cooldown para que las correcciones de CVE verificadas sigan llegando de inmediato.

:::exam-lens Conocer `applies-to` dentro de `groups` y `multi-ecosystem-groups`
En GH-500, preste atención a los detalles de configuración de `groups`:
- Por defecto, una regla `groups` dentro de una entrada `updates` aplica a **`version-updates`** salvo que especifique explícitamente `applies-to: security-updates` (o habilite grouped security updates).
- El bloque de nivel superior **`multi-ecosystem-groups`** permite agrupar actualizaciones entre múltiples ecosistemas (como combinar subidas coordinadas de imagen base Docker y paquete Python) en una única PR coordinada cuando una aplicación abarca varios manifiestos.
- Establecer **`open-pull-requests-limit: 0`** deshabilita las **version updates** de Dependabot para ese ecosistema manteniendo activos ajustes de `.github/dependabot.yml` como `labels`, `assignees` o `registries` para guiar las **security updates**.
:::

## Filtrado del ruido de alertas de Dependabot con reglas de triaje automático

Agrupar reduce el ruido de pull requests, mientras que las **reglas de auto-dismiss y auto-triage de Dependabot** reducen el ruido de **alertas** en la pestaña Security sin apagar el análisis de vulnerabilidades:

- **Reglas predefinidas curadas por GitHub**: Las organizaciones pueden activar la regla integrada de GitHub para descartar automáticamente alertas de bajo impacto (por ejemplo, vulnerabilidades específicas en dependencias exclusivas de desarrollo o alertas improbables de afectar al uso estándar) para que los equipos se concentren en el riesgo de producción.
- **Reglas personalizadas de auto-triage** (disponibles con **GitHub Code Security** a nivel organizacional): Los security managers definen reglas personalizadas que coinciden con campos de metadatos como **ID CVE/GHSA**, **CWE**, **severidad**, **puntuación EPSS**, **nombre de paquete**, **ecosistema** o **alcance de dependencia** (`development` frente a `runtime`). Las alertas coincidentes pueden descartarse automáticamente (`tolerable_risk`, `not_used`, etc.) o marcarse para atención prioritaria, permaneciendo inspeccionables y reversibles en la pestaña Security si cambia el contexto.

:::warning `ignore` en `dependabot.yml` frente a reglas de auto-triage
Añadir una entrada `ignore` en `.github/dependabot.yml` **no** descarta ni oculta una alerta de Dependabot en la pestaña Security; únicamente impide que Dependabot abra una PR automatizada. Por el contrario, una **regla de auto-triage** de la organización descarta automáticamente las **alertas** coincidentes (lo cual también evita PR de actualización de seguridad para esas alertas descartadas). Elija `ignore` cuando desee rastrear manualmente la alerta de vulnerabilidad sin PR automatizadas, y use reglas de auto-triage cuando su organización acepte formalmente o filtre una clase de alertas.
:::

## Laboratorio de código: configurar actualizaciones agrupadas y cooldowns en `.github/dependabot.yml`

Complete la configuración `.github/dependabot.yml` siguiente para supervisar semanalmente tanto `npm` (en `/apps/web`) como `github-actions` (en `/`), añadir un `cooldown` de lanzamiento de 7 días, agrupar actualizaciones minor y patch de npm y limitar a 5 las pull requests abiertas de npm.

```oca-lab
{
  "id": "ghs-l-3-3b-dependabot-yml",
  "type": "code",
  "lang": "yaml",
  "file": ".github/dependabot.yml",
  "title": "Configurar Dependabot version updates agrupadas con un cooldown",
  "prompt": "Actualice .github/dependabot.yml para que version sea 2, npm supervise /apps/web semanalmente con un cooldown de 7 días, las actualizaciones minor/patch se agrupen bajo npm-minor-patch, open-pull-requests-limit sea 5 y github-actions se supervise semanalmente en /.",
  "trademark": "Configuración ilustrativa basada en la documentación de GitHub Dependabot. GitHub es una marca comercial de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "starter": "version: TODO\nupdates:\n  - package-ecosystem: \"npm\"\n    directory: \"/apps/web\"\n    schedule:\n      interval: \"TODO\"\n    open-pull-requests-limit: TODO\n    cooldown:\n      default-days: TODO\n    groups:\n      npm-minor-patch:\n        update-types:\n          - \"minor\"\n          - \"patch\"\n  - package-ecosystem: \"TODO\"\n    directory: \"/\"\n    schedule:\n      interval: \"weekly\"\n",
  "hint": "Establezca version: 2, interval: \"weekly\", open-pull-requests-limit: 5, cooldown default-days: 7 y el segundo package-ecosystem: \"github-actions\".",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplace cada marcador TODO por el valor requerido de configuración de Dependabot v2."
    }
  ],
  "tests": [
    {
      "name": "Establece la versión de configuración de Dependabot en 2",
      "mustMatch": "^version: +2 *\\r?$",
      "okMsg": "version: 2 en el nivel superior coincide con el esquema actual de Dependabot.",
      "failMsg": "Establezca version: 2 al inicio de .github/dependabot.yml."
    },
    {
      "name": "Programa actualizaciones semanales de npm y limita PR abiertas a 5",
      "mustMatch": "interval: +[\"']?weekly[\"']?[\\s\\S]*open-pull-requests-limit: +5",
      "okMsg": "La programación semanal y el límite de PR mantienen predecible el volumen de pull requests.",
      "failMsg": "Establezca schedule.interval en \"weekly\" y open-pull-requests-limit en 5."
    },
    {
      "name": "Añade un cooldown de lanzamiento de 7 días en actualizaciones npm",
      "mustMatch": "cooldown:\\s*\\r?\\n\\s+default-days: +7",
      "okMsg": "El cooldown de 7 días retrasa las PR de versión para lanzamientos recién publicados.",
      "failMsg": "Establezca cooldown default-days: 7."
    },
    {
      "name": "Incluye el ecosistema de paquetes github-actions",
      "mustMatch": "package-ecosystem: +[\"']?github-actions[\"']?",
      "okMsg": "El ecosistema github-actions mantiene actualizadas las versiones de acciones en los flujos.",
      "failMsg": "Establezca el segundo package-ecosystem en \"github-actions\"."
    }
  ]
}
```

## Comprobación del estado de trabajos de actualización de Dependabot por CLI

Después de fusionar `.github/dependabot.yml` en `main`, verifique que GitHub analizó el archivo sin errores de sintaxis e inspeccione las PR abiertas de Dependabot usando la CLI `gh`:

```bash
# List open pull requests authored by Dependabot in the repository
gh pr list --repo octo-web/monorepo --author "app/dependabot" \
  --json number,title,headRefName,createdAt

# Verify .github/dependabot.yml is present on the default branch
gh api repos/octo-web/monorepo/contents/.github/dependabot.yml \
  --jq '{name: .name, path: .path, html_url: .html_url}'
```

Inspeccione también **Insights** -> **Dependency graph** -> **Dependabot** en la interfaz del repositorio para ver la marca de tiempo de la última comprobación de actualización y cualquier advertencia de análisis YAML o error de autenticación con registros privados.

:::predict Prediga antes de comprobar: añade `cooldown: { default-days: 7 }` a `.github/dependabot.yml` para `npm`, y dos días después un investigador de seguridad publica `lodash@4.17.21` para parchear un CVE crítico recién divulgado, disparando una alerta de Dependabot. ¿Retrasará `cooldown` durante siete días la PR de actualización de seguridad de Dependabot para `lodash`?
No. **`cooldown` aplica a Dependabot version updates**, no a Dependabot security updates. Como `lodash` tiene una alerta abierta de seguridad de Dependabot y existe una versión parcheada, Dependabot security updates genera la PR de parche con prontitud sin esperar los 7 días del cooldown de actualizaciones de versión.
:::

## Control del volumen de PR y del ruido de alertas

Volviendo a la solicitud de ingeniería de plataforma del martes:

- **Agrupar subidas rutinarias**: Defina `groups` para actualizaciones `minor` y `patch` en `npm` y `github-actions` con programación `weekly`, combinado con `open-pull-requests-limit: 5`, compactando 26 PR individuales en lotes semanales predecibles.
- **Amortiguar lanzamientos recientes riesgosos**: Añada `cooldown: { default-days: 7 }` para que las actualizaciones de versión esperen una semana antes de proponer lanzamientos recién publicados, manteniendo sin bloqueo las actualizaciones de seguridad.
- **Filtrar alertas no accionables de forma centralizada**: Habilite reglas personalizadas de **auto-triage** de GitHub Code Security a nivel organizacional para descartar automáticamente alertas documentadas de bajo riesgo con alcance `development` conservando visibilidad de auditoría.
