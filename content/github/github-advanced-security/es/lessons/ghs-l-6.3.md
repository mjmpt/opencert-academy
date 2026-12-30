---
id: ghs-l-6.3
exam: github-advanced-security
lang: es
title: "Aplicar gobernanza empresarial, límites de omisión y acceso de Security Manager"
summary: "Define políticas de seguridad empresariales y organizacionales, configura límites de omisión de rulesets y push protection, audita excepciones de seguridad y acota equipos de Security Manager."
---

:::brief Preparar la gobernanza empresarial de GitHub para cumplimiento financiero
Un grupo bancario opera seis organizaciones de GitHub bajo una misma cuenta de GitHub Enterprise Cloud. Los auditores internos exigen límites estrictos de aplicación: ningún Organization Owner puede deshabilitar GitHub Code Security ni Secret Protection en repositorios bancarios de nivel Tier-1, los pull requests hacia ramas protegidas deben imponer puertas High+ de CodeQL sin autoaprobaciones de omisión por desarrolladores de producto, y cada omisión de Push Protection o descarte de alerta debe generar una entrada inmutable en el registro de auditoría revisada por el equipo de AppSec. Definir políticas empresariales, listas de omisión en rulesets y acceso acotado de Security Manager establece un control verificable.
:::

## Jerarquía de políticas empresariales y organizacionales

La gobernanza en GitHub Security abarca **políticas empresariales**, **configuraciones de seguridad impuestas** y **rulesets de repositorio**. Cada capa acota una parte distinta del límite administrativo:

| Capa de gobernanza | Alcance | Qué controla | Quién puede anularla |
|---|---|---|---|
| **Políticas de seguridad empresariales** | Todas las organizaciones de una empresa | Si las organizaciones tienen estado `Allowed`, `Disallowed` o `No policy` para funciones de Code Security / Secret Protection y configuraciones empresariales | Únicamente Enterprise Owners |
| **Configuración de seguridad impuesta** | Repositorios adjuntos dentro de una org (o entre orgs si la gestiona la empresa) | Habilitación de funciones (`Enabled`/`Disabled`), default setup, omisión delegada, descarte delegado de alertas | Org Owners (para configs de org) o Enterprise Owners (para configs de empresa) |
| **Rulesets de repositorio / org** | Ramas objetivo (`main`, `release/*`) y etiquetas en repos seleccionados | Puertas de fusión de PR: umbrales de gravedad de code scanning, comprobaciones obligatorias de CodeQL/Dependency Review, historial lineal, commits firmados | Únicamente **actores de omisión** explícitamente listados (o ninguno) |

Observa cómo las **políticas empresariales** actúan como barrera externa. Establecer una política empresarial para Code Security o Secret Protection en **`Disallowed`** impide que los Organization Owners habiliten o consuman licencias en organizaciones de pruebas o de contratistas. Por el contrario, desplegar una **configuración de seguridad empresarial impuesta** evita que incluso los Organization Owners debiliten controles base en organizaciones reguladas Tier-1.

## Configurar límites de imposición, actores de omisión y excepciones

Una imposición estricta sin una ruta de excepción controlada detiene correcciones urgentes durante caídas en producción. GitHub evita desactivar reglas de forma improvisada integrando **límites de omisión (bypass boundaries)** explícitos y auditables tanto en rulesets como en configuraciones de seguridad:

1. **Listas de omisión de rulesets de repositorio**: Dentro de un **Ruleset** de organización o repositorio (`Settings > Rules > Rulesets`), los administradores especifican qué roles, equipos o GitHub Apps aparecen en la **Bypass list** (por ejemplo, `Organization admin`, un equipo dedicado `release-emergency` o una GitHub App de despliegue), y si la omisión aplica **Always** o **Pull requests only**. Cualquier equipo que **no** figure en la lista de omisión no puede hacer push directo a `main` ni fusionar un PR que falle la puerta de umbral de **Code scanning results**.
2. **Omisión delegada para Push Protection**: En lugar de permitir que cada desarrollador haga clic en "It's used in tests" durante un `git push`, las organizaciones habilitan la **omisión delegada (delegated bypass)** dentro de su configuración de seguridad y designan a **Security Managers** o a un equipo revisor específico para aprobar o denegar solicitudes de omisión.
3. **Descarte delegado de alertas**: Impide que desarrolladores con acceso `Write` descarten unilateralmente alertas abiertas de CodeQL o Dependabot para poner en verde una comprobación fallida de PR. Las solicitudes de descarte se enrutan a Security Managers o revisores designados.

:::exam-lens Separar la omisión de rulesets de las excepciones delegadas
En GH-500, distingue cuidadosamente los tres mecanismos de omisión:
- Los **actores de omisión de rulesets (ruleset bypass actors)** permiten fusiones de PR de emergencia o pushes a ramas saltándose comprobaciones de rama o code scanning del ruleset.
- La **omisión delegada (delegated bypass)** controla quién puede aprobar la anulación de un bloqueo de **Secret Protection Push Protection** en el momento de `git push`.
- El **descarte delegado de alertas (delegated alert dismissal)** controla quién puede aprobar el cierre de una alerta de **Code Security** o **Dependabot**.
Nunca incluyas equipos amplios de desarrolladores en una lista de omisión de ruleset solo para despejar falsos positivos ocasionales; usa **descarte delegado de alertas** para falsos positivos verificados de modo que el límite de omisión permanezca intacto.
:::

## Definir roles de administrador, Security Manager y desarrollador

Conceder permisos de mínimo privilegio en los niveles de empresa, organización y repositorio asegura que los equipos de seguridad tengan alcance operativo completo sin poderes de infraestructura no deseados:

- **Enterprise Owner**: Gestiona licencias empresariales, políticas de seguridad empresariales, configuraciones de seguridad de alcance empresarial y transmisión del registro de auditoría empresarial. No posee automáticamente acceso de escritura de código en todos los repositorios de organizaciones salvo que se añada también como org owner o colaborador.
- **Organization Owner**: Gestiona la membresía de la organización, crea configuraciones de seguridad y rulesets a nivel de org, asigna el rol Security Manager y conserva autoridad administrativa sobre los repositorios de la organización.
- **Security Manager**: Rol organizacional (asignado a un máximo de 10 equipos por organización, o acotado mediante roles organizacionales personalizados donde sea compatible) que otorga **acceso de lectura a todos los repositorios**, **acceso de escritura a todas las alertas de seguridad** en la organización, acceso completo a **Security Overview** y **Security campaigns**, y autoridad de revisión para solicitudes de **descarte delegado de alertas** y **omisión delegada de push protection**.
- **Repository Admin / Maintainer**: Configura workflows locales del repositorio (`.github/workflows/codeql.yml`), revisa PRs y ajusta configuraciones del repositorio que no estén bloqueadas por una configuración impuesta.
- **Developer (`Write` / `Maintain`)**: Escribe código, consulta alertas en repositorios asignados, aplica parches de Copilot Autofix y envía solicitudes de descarte o de omisión de push cuando los controles delegados están activos.

Los administradores de empresa y organización también pueden componer **roles personalizados de repositorio** o **roles personalizados de organización** cuando los equipos necesitan porciones más estrechas de visibilidad de seguridad (por ejemplo, conceder acceso de solo lectura a alertas de code scanning para un auditor externo de cumplimiento sin otorgar permisos de escritura para descartar alertas). Alinear estas asignaciones de roles con la membresía de equipos garantiza que el acceso se revoque automáticamente cuando los ingenieros rotan fuera de un grupo de producto.

## Auditar excepciones y aplicar visibilidad de cumplimiento

Cada cambio administrativo, descarte de alerta, omisión de ruleset y anulación de push protection emite eventos estructurados al **GitHub Audit Log** (consultable en la UI, mediante REST API o transmitido de forma continua a un SIEM externo como Splunk, Microsoft Sentinel o Datadog).

Entre los eventos clave de auditoría que los equipos de gobernanza de seguridad supervisan semanalmente se incluyen:

- **`org.enable_code_scanning` / `security_configuration.*`**: Detecta quién creó, modificó, desacopló o relajó una configuración de seguridad impuesta.
- **`repository_ruleset.*`**: Alerta cuando se edita un ruleset o cuando un actor de omisión fusiona un PR saltándose una puerta de gravedad fallida de CodeQL.
- **`code_scanning_alert.dismissed` y `secret_scanning_alert.resolved`**: Registra el actor, marca temporal, número de alerta, `dismissed_reason` y `dismissed_comment`.
- **`git.push_protection_bypass` / `secret_scanning_push_protection_bypass_request.*`**: Rastrea quién solicitó y quién aprobó anular Push Protection.

```bash
# Consultar el registro de auditoría de la organización para omisiones de Push Protection y cambios de rulesets
gh api "/orgs/acme-bank/audit-log?phrase=action:secret_scanning_push_protection_bypass_request+action:repository_ruleset" \
  --jq '.[] | {timestamp: .created_at, actor: .actor, action: .action, repo: .repo}'
```

:::warning Los actores de omisión sin monitoreo erosionan la integridad de los rulesets
Si una organización agrega un equipo entero de departamento de ingeniería a la **Bypass list** de un ruleset o deja desactivado el **descarte delegado de alertas**, los desarrolladores pueden saltarse rutinariamente puertas fallidas de CodeQL bajo presión del sprint. Mantén las listas de omisión de rulesets restringidas a equipos de emergencia o bots automatizados de lanzamiento, y revisa los eventos de auditoría de omisiones con una cadencia fija.
:::

:::predict Predice antes de comprobar: una organización habilita una configuración de seguridad personalizada **impuesta** que exige **Delegated alert dismissal** y asigna el rol **Security Manager** al equipo `appsec-core`. Un Repository Admin (que **no** es Organization Owner y **no** pertenece a `appsec-core`) abre un PR donde CodeQL marca una vulnerabilidad High e intenta descartar la alerta directamente para fusionar. ¿Anula el rol Repository Admin el descarte delegado de alertas?
**No** cuando el descarte delegado de alertas está impuesto sin añadir a los Repository Admins a la lista de revisores designados. Bajo una configuración impuesta con descarte delegado de alertas activo, los **Organization Owners** y **Security Managers** (además de cualquier rol o equipo revisor configurado explícitamente) aprueban las solicitudes de descarte, impidiendo el descarte unilateral incluso por mantenedores locales.
:::

Volviendo al despliegue de cumplimiento bancario, el Enterprise Owner aplica una política empresarial que bloquea Code Security y Secret Protection en organizaciones Tier-1, asigna a `appsec-team` como **Security Managers** con derechos de aprobación de descarte delegado y omisión delegada de push, restringe las omisiones de ruleset a un actor de emergencia estrictamente auditado y transmite todos los eventos de auditoría de omisiones y descartes al SIEM del banco.
