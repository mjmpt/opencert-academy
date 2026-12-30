---
id: ghs-l-3.4
exam: github-advanced-security
lang: es
title: "Políticas de cadena de suministro, permisos de Dependabot, webhooks e integraciones SIEM"
summary: "Gobierne la seguridad de la cadena de suministro entre organizaciones con configuraciones de seguridad personalizadas, aísle secretos de Dependabot y el acceso a registros privados, e integre webhooks y API de Dependabot con sistemas externos SIEM y de tickets."
---

:::brief Proyecto de gobernanza de seguridad multiorganización e integración SIEM
Un grupo de servicios financieros opera 240 repositorios repartidos en tres organizaciones de GitHub Enterprise Cloud. Los paquetes privados npm y Maven residen dentro de un registro interno de Artifactory inaccesible desde runners públicos de internet, mientras el SOC central exige reenviar eventos de alertas de Dependabot en tiempo real hacia Jira y Splunk. Mientras tanto, varios equipos siguen deshabilitando Dependabot alerts en repositorios heredados o guardando tokens de registro dentro de secretos normales de Actions donde Dependabot no puede leerlos.
:::

## Estandarización de políticas de cadena de suministro con Security configurations

Gestionar ajustes de dependencias individualmente en 240 repositorios provoca desviaciones. Los organization owners y **security managers** gobiernan las funciones de cadena de suministro de forma centralizada bajo **Settings** -> **Advanced Security** -> **Configurations** de la organización:

- **Configuración recomendada por GitHub**: Aplica los valores predeterminados base de GitHub en los repositorios seleccionados (habilitando Dependency graph, Dependabot alerts, Dependabot security updates y funciones principales de Advanced Security adecuadas a la visibilidad y licencias del repositorio).
- **Configuraciones de seguridad personalizadas (Custom security configurations)**: Permiten a los administradores fijar estados exactos (`Enabled`, `Disabled`, `Not set`) y **bloqueos de cumplimiento (enforcement locks)** en controles de cadena de suministro:
  - **Dependency graph** y **Automatic dependency submission** (para ecosistemas compatibles)
  - **Dependabot alerts**
  - **Dependabot security updates** y **Grouped security updates**
  - Ajustes de **Secret Protection** y **Code Security** en el mismo objeto unificado de política
- **Política predeterminada para nuevos repositorios**: Asigne una configuración personalizada como predeterminada para repositorios privados/internos o públicos recién creados, y marque reglas no negociables como **Enforced** para que los administradores de repositorio no puedan anularlas localmente.

| Mecanismo de gobernanza | Alcance | Capacidad clave | Fuerza de cumplimiento |
|---|---|---|---|
| **Custom security configuration** | Repositorios de la organización (actuales y recién creados) | Habilitación uniforme de Dependency graph, Dependabot alerts, security updates y grouped security updates | Admite bloquear ajustes (`Enforced`) frente a cambios locales de administradores del repo |
| **Enterprise security policies** | Múltiples organizaciones bajo GitHub Enterprise | Controla disponibilidad de funciones, políticas de runners autoalojados/Actions y valores por defecto en orgs | Restringe o exige capacidades base entre organizaciones |
| **Reglas de auto-triage de Dependabot** | Flujo de alertas de toda la organización | Auto-descarta o marca alertas según criterios de CVE, CWE, severidad, EPSS o alcance | Automatiza reglas coherentes de triaje sin editar por repositorio |
| **Repository rulesets** | Ramas en repos seleccionados o en la org | Exige comprobación de estado `Dependency Review` antes del merge de PR | Bloquea el merge hasta que pase `actions/dependency-review-action` |

## Gestión de permisos, secretos y registros privados de Dependabot

Un fallo operativo frecuente ocurre cuando los equipos guardan credenciales de Artifactory o npm privado bajo **Actions secrets** y esperan que Dependabot se autentique con ellos. **Dependabot mantiene su propio almacén aislado de secretos** para que las actualizaciones automatizadas de dependencias no compartan secretos arbitrarios de despliegue en CI:

1. **Secretos de Dependabot (`Settings` -> `Secrets and variables` -> `Dependabot`)**: Añada credenciales a nivel de **repositorio** u **organización** (limitadas a repositorios privados seleccionados o a todos). Referéncielas dentro de `.github/dependabot.yml` bajo la sección `registries` usando `${{secrets.ARTIFACTORY_TOKEN}}`.
2. **Restricciones de token en PR no confiables (`GITHUB_TOKEN`)**: Cuando Dependabot abre una pull request, los flujos activados por `pull_request` reciben un **`GITHUB_TOKEN` de solo lectura** y **no** tienen acceso a los secretos normales de repositorio de GitHub Actions (evitando que un script de instalación comprometido en una dependencia externa exfiltre claves de despliegue durante el CI de la PR). Los flujos que requieran explícitamente secretos en PR de Dependabot deben guardar tokens de prueba sin privilegios en **Dependabot secrets** (accesibles a flujos activados por Dependabot solo bajo configuraciones seguras específicas) o mover pasos privilegiados a `pull_request_target` con salvaguardas estrictas de checkout.
3. **Acceso a red privada mediante runners autoalojados**: Si su servidor interno de Artifactory o Nexus reside dentro de una VPC privada sin punto final público, configure **Dependabot on Actions** usando **runners autoalojados** (o GitHub Actions larger runners conectados mediante red privada de Azure o AWS) bajo los ajustes de Dependabot del repositorio u organización para que los trabajos de actualización de Dependabot se ejecuten dentro de su perímetro de red privada.

A continuación se muestra un fragmento de ejemplo de `.github/dependabot.yml` autenticándose ante un registro npm interno de Artifactory usando un **Dependabot secret** de organización:

```yaml
version: 2
registries:
  internal-npm:
    type: npm-registry
    url: https://artifactory.internal.example/artifactory/api/npm/npm-virtual/
    token: ${{secrets.ARTIFACTORY_NPM_TOKEN}}

updates:
  - package-ecosystem: "npm"
    directory: "/"
    registries:
      - internal-npm
    schedule:
      interval: "weekly"
```

:::warning Confundir secretos de Actions con secretos de Dependabot
Si un repositorio ya tiene `ARTIFACTORY_NPM_TOKEN` guardado bajo secretos de **Actions**, `.github/dependabot.yml` fallará al autenticarse con un error `401 Unauthorized` o de secreto ausente hasta que añada `ARTIFACTORY_NPM_TOKEN` específicamente bajo secretos de **Dependabot** (o comparta un secreto de Dependabot a nivel de organización con ese repositorio).
:::

## Integración de eventos de cadena de suministro vía webhooks, REST y GraphQL

Para alimentar Splunk, Jira o ServiceNow automáticamente sin consultar cada repositorio cada cinco minutos, combine **webhooks de GitHub** para eventos en tiempo real con **API REST o GraphQL** para conciliación:

- **Webhooks**: Suscriba un webhook de organización o de GitHub App a los eventos **`dependabot_alert`** (se dispara en `created`, `dismissed`, `fixed`, `reopened`, `auto_dismissed`, `auto_reopened`), **`repository_vulnerability_alert`** y **`security_advisory`**. Verifique el encabezado HMAC `X-Hub-Signature-256` en su servicio de ingestión antes de crear tickets de Jira o eventos en Splunk.
- **Conciliación por API REST**: Programe un trabajo periódico de conciliación consultando `GET /orgs/{org}/dependabot/alerts` (o `GET /enterprises/{enterprise}/dependabot/alerts` a escala empresarial) usando un token de instalación de **GitHub App** al que se conceda el permiso **`Dependabot alerts: read`** en lugar de un token de acceso personal amplio.
- **API GraphQL**: Consulte `repository.vulnerabilityAlerts` cuando necesite rutas anidadas de manifiestos de dependencias, detalles de avisos de seguridad y metadatos de repositorio en un único viaje de red.

:::exam-lens Elección de token de mínimo privilegio para integraciones
Cuando GH-500 pregunte cómo conectar una plataforma externa de tickets o SIEM a alertas de Dependabot en más de 200 repositorios, prefiera una **GitHub App** (con permisos granulares de solo lectura como `Dependabot alerts: read` y `Secret scanning alerts: read` más suscripciones webhook) frente a un **Personal Access Token (PAT)** de usuario. Una GitHub App no depende del ciclo de vida de la cuenta de un empleado, ofrece límites de tasa más altos y aplica permisos estrechos por repositorio u organización.
:::

## Auditoría de políticas e integraciones de alertas con GitHub CLI

Los administradores verifican la asignación de configuraciones de seguridad, inspeccionan secretos de Dependabot y prueban consultas de alertas organizacionales antes de entregar endpoints al equipo de automatización del SOC:

```bash
# List custom security configurations defined in an organization
gh api orgs/octo-finance/code-security/configurations \
  --jq '.[] | {id: .id, name: .name, enforcement: .enforcement, dependabot_alerts: .dependabot_alerts, dependabot_security_updates: .dependabot_security_updates}'

# List Dependabot secret names configured at the organization level (values are never returned)
gh api orgs/octo-finance/dependabot/secrets \
  --jq '.secrets[] | {name: .name, visibility: .visibility, updated_at: .updated_at}'

# Query newly opened Dependabot alerts across an enterprise for SIEM reconciliation
gh api "enterprises/octo-group/dependabot/alerts?state=open&per_page=50" \
  --jq '.[] | {org: .repository.owner.login, repo: .repository.name, number: .number, severity: .security_vulnerability.severity, created_at: .created_at}'
```

Observe que `orgs/{org}/dependabot/secrets` devuelve metadatos (`name`, `visibility`, `updated_at`) sin exponer valores secretos, permitiendo a los auditores verificar la higiene de rotación de credenciales de manera segura.

:::predict Prediga antes de comprobar: una organización crea una **Custom security configuration** con `Dependabot alerts: Enabled` y la marca como **Enforced**, luego la aplica a los 240 repositorios. Más tarde un administrador de repositorio abre Settings del repositorio e intenta deshabilitar Dependabot alerts en un microservicio heredado. ¿Qué ocurre?
El interruptor aparece **bloqueado** en los ajustes del repositorio (y bloqueado también mediante la API REST). Como la configuración de seguridad de la organización impone `Dependabot alerts: Enabled`, un administrador de repositorio no puede deshabilitarlo localmente; solo un organization owner o security manager que modifique o desasigne la configuración de la organización puede cambiar ese estado.
:::

## Entrega del diseño de gobernanza del grupo financiero

Unir las cuatro piezas satisface tanto a Operaciones de Seguridad como a Ingeniería:

- **Evitar desviaciones con Security Configurations impuestas**: Cree una **Custom security configuration** organizacional con Dependency graph, Dependabot alerts, Dependabot security updates y grouped security updates habilitados y marcados como **Enforced**, y establézcala como predeterminada para nuevos repositorios en las tres organizaciones.
- **Mantener los tokens de Artifactory aislados y alcanzables**: Guarde `ARTIFACTORY_NPM_TOKEN` y credenciales de Maven bajo **Dependabot secrets** de la organización, referéncielos en `registries` de `dependabot.yml` y ejecute Dependabot en **runners autoalojados de Actions** dentro de la red corporativa.
- **Transmitir alertas a Jira y Splunk de forma segura**: Instale una **GitHub App** dedicada suscrita a webhooks `dependabot_alert` (verificados mediante `X-Hub-Signature-256`) respaldada por conciliación programada contra `/enterprises/{enterprise}/dependabot/alerts` usando permisos de lectura de mínimo privilegio.
