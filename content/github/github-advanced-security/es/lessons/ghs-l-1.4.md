---
id: ghs-l-1.4
exam: github-advanced-security
lang: es
title: "Gestión de acceso a alertas, roles, omisión delegada y visión general de la cadena de suministro"
summary: "Asigne roles de mínimo privilegio y permisos granulares para ver y descartar alertas, comprenda la arquitectura de delegated bypass para push protection y conecte los pilares de seguridad de la cadena de suministro en GitHub."
---

:::brief Hallazgo de auditoría sobre acceso excesivo en seguridad
Durante una auditoría externa de SOC 2, los evaluadores señalaron dos brechas de gobernanza de acceso en su organización de GitHub Enterprise. Primero, ocho analistas de seguridad de aplicaciones habían sido agregados como **Organization Owners** únicamente para inspeccionar Security Overview y gestionar alertas de Dependabot y secretos entre repositorios, otorgándoles permisos no deseados para eliminar repositorios y modificar ajustes de SSO. Segundo, cualquier desarrollador con acceso de escritura podía omitir push protection de forma unilateral sin revisión.
:::

## Acceso basado en roles y permisos granulares de alertas

GitHub separa el **control administrativo** sobre repositorios y facturación de la **visibilidad y triaje de seguridad**. Conceder derechos de Organization Owner o Repository Admin solo para consultar paneles de seguridad incumple el principio de mínimo privilegio. En su lugar, GitHub ofrece roles organizacionales dedicados y roles personalizados granulares de repositorio:

- **Rol Security manager (nivel organizacional)**: Asignable a equipos o miembros individuales de la organización (en GitHub Team y GitHub Enterprise Cloud). Los security managers obtienen acceso de lectura a todos los repositorios de la organización para gestión de seguridad, visibilidad completa en **Security Overview** y permiso para configurar funciones de seguridad, ver y gestionar alertas de code scanning, Dependabot y secret scanning y revisar solicitudes de delegated bypass, **sin** recibir derechos de organization owner sobre facturación, expulsión de miembros o eliminación de repositorios.
- **Repository Administrators y colaboradores Write/Maintain**: Por defecto, los administradores de repositorio ven los tres tipos de alertas (secret scanning, Dependabot y code scanning). Los colaboradores con rol `Write` o `Maintain` pueden ver alertas de **code scanning** y de **Dependabot**, mientras que las alertas de **secret scanning** quedan restringidas por defecto a administradores de repositorio, organization owners y security managers para que colaboradores sin privilegios no puedan recolectar credenciales expuestas desde la interfaz.
- **Roles personalizados de repositorio con permisos granulares**: En GitHub Enterprise Cloud, las organizaciones pueden crear roles personalizados que heredan de `Read`, `Triage`, `Write` o `Maintain` y añadir de forma selectiva permisos granulares de seguridad como:
  - `View Dependabot alerts` / `Dismiss Dependabot alerts`
  - `View code scanning alerts` / `Dismiss code scanning alerts`
  - `View secret scanning alerts` / `Dismiss secret scanning alerts`
  - `Review and manage secret scanning bypass requests`

| Rol o nivel de permisos | Alertas de secret scanning | Alertas de Dependabot y code scanning | Configurar ajustes de seguridad de la org | Eliminar repos de la org o cambiar SSO |
|---|---|---|---|---|
| **Organization Owner** | Ver y descartar (todos los repos de la org) | Ver y descartar (todos los repos de la org) | Sí | Sí |
| **Security Manager (rol de org)** | Ver y descartar (todos los repos de la org) | Ver y descartar (todos los repos de la org) | Sí | No |
| **Repository Admin** | Ver y descartar (repo asignado) | Ver y descartar (repo asignado) | Solo a nivel de repo | No |
| **Write / Maintain** | No visibles por defecto | Ver (y descartar salvo restricción) | No | No |
| **Rol personalizado (solo `View secret scanning alerts`)** | Solo ver (no puede descartar) | Depende de permisos base y añadidos | No | No |

:::exam-lens Elegir entre Security Manager y Roles Personalizados
En GH-500, ajuste el alcance del equipo al mecanismo adecuado. Si un equipo de AppSec necesita visibilidad de alertas en toda la organización, acceso a Security Overview y capacidad para desplegar configuraciones de seguridad en **todos los repositorios** sin tocar facturación ni SSO, asigne el rol organizacional **security manager**. Si un desarrollador sénior de **un equipo concreto** necesita clasificar alertas de secret scanning o aprobar solicitudes de omisión en los repositorios de su equipo sin obtener control completo de Repository Admin (como borrar ramas o cambiar webhooks), cree un **rol personalizado de repositorio** con los permisos granulares correspondientes.
:::

## Arquitectura de delegated bypass para push protection

Cuando push protection bloquea un commit, la configuración predeterminada permite que cualquier persona con acceso push (escritura) haga clic en un enlace de omisión, elija un motivo (`false_positive`, `used_in_tests` o `will_fix_later`) y fuerce la entrada del commit. En entornos regulados, la auto-omisión debilita la seguridad preventiva porque el mismo desarrollador que codificó un token puede anular el bloqueo.

**Delegated bypass for push protection** traslada la autoridad de omisión a un flujo controlado de revisión:

1. **Bypass list (privilegios de omisión directa)**: Los organization owners, los security managers y cualquier equipo, rol predeterminado o rol personalizado añadido a la bypass list (además de los usuarios con el permiso granular `"review and manage secret scanning bypass requests"`) pueden seguir omitiendo push protection de inmediato cuando hace falta.
2. **Ciclo de solicitud y revisión de omisión**: El resto de colaboradores cuyo push resulte bloqueado puede enviar una **solicitud de omisión (bypass request)** explicando por qué el secreto es seguro o temporal. Los revisores designados reciben una notificación e inspeccionan el contexto del secreto bloqueado antes de aprobar o rechazar. Las solicitudes pendientes **expiran tras 7 días** si no se atienden.
3. **Exenciones para automatización**: Los actores no humanos como bots de migración de repositorios, cuentas de automatización de lanzamientos o cuentas de servicio de replicación que envían grandes volúmenes de commits pueden incluirse en una **exemption list**. Los actores exentos omiten por completo la evaluación de push protection en lugar de encolar solicitudes de revisión manual, evitando que las canalizaciones automatizadas se detengan.

:::warning Delegated bypass y ediciones en la interfaz web
Delegated bypass no solo aplica a operaciones locales `git push` sobre HTTPS o SSH, sino también a archivos creados, editados o subidos directamente desde la **interfaz web de GitHub**. No obstante, otorgar una exención omite por completo push protection para ese actor, así que reserve las exenciones estrictamente para cuentas de servicio muy controladas y audite su actividad con regularidad.
:::

## Pilares de seguridad de la cadena de suministro en GitHub

Más allá de la gobernanza de acceso y los controles de secretos, el Dominio 1 enlaza las capacidades de cadena de suministro de GitHub en una arquitectura integral que se profundiza en el Dominio 3:

- **Dependency graph**: Analiza manifiestos de paquetes, lockfiles y envíos de compilación de CI (mediante la Dependency Submission API) para construir un inventario de dependencias directas y transitivas y exportar **Software Bills of Materials (SBOMs) en formato SPDX**.
- **Dependabot alerts**: Cruza continuamente el dependency graph contra la **GitHub Advisory Database**, priorizando la remediación mediante severidad CVSS, puntuaciones de predicción de explotación **EPSS** y alcanzabilidad de llamadas vulnerables.
- **Dependabot security updates y version updates**: Abren pull requests automáticamente para parchear dependencias vulnerables (`security updates`) o mantener los paquetes al día de forma programada (`version updates` mediante `.github/dependabot.yml`).
- **Dependency Review**: Evalúa cambios de dependencias dentro de **pull requests** antes del merge, mostrando nuevas vulnerabilidades, conflictos de licencias, antigüedad de versiones y métricas de adopción comunitaria, con bloqueo automatizado aplicado mediante `actions/dependency-review-action`.

:::predict Prediga antes de comprobar: una organización crea un rol personalizado de repositorio basado en `Triage` y añade `View secret scanning alerts`, dejando sin marcar `Dismiss secret scanning alerts`. ¿Puede un usuario con ese rol ver alertas de secretos y cerrar un falso positivo?
Puede **ver** alertas de secret scanning en los repositorios donde tenga ese rol personalizado, **no** descartarlas. Como ver y descartar son permisos granulares independientes, los equipos de seguridad pueden permitir la inspección de auditoría en modo solo lectura sin conceder autoridad para cerrar alertas.
:::

## Laboratorio de políticas: evaluación de acceso de mínimo privilegio y omisión

Pruebe cómo evalúa GitHub los roles integrados, los permisos granulares y las exenciones de delegated bypass para corregir los hallazgos de la auditoría SOC 2 sin bloquear a desarrolladores ni analistas de AppSec.

```oca-lab
{
  "id": "ghs-l-1-4-alert-rbac",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "Auditar acceso de seguridad de mínimo privilegio y delegated bypass",
  "prompt": "Active o desactive las reglas siguientes para que los analistas de AppSec puedan ver y gestionar alertas mediante Security Manager (sin derechos de Org Owner), los desarrolladores no puedan auto-omitir push protection y el bot de migración quede exento.",
  "trademark": "Evaluación ilustrativa de RBAC basada en la documentación de GitHub. GitHub es una marca comercial de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "rules": [
    {
      "id": "appsec-org-owner",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "enabled": true
    },
    {
      "id": "appsec-security-manager",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "enabled": false
    },
    {
      "id": "dev-self-bypass-deny",
      "effect": "DENY",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "enabled": false
    },
    {
      "id": "dev-request-bypass",
      "effect": "ALLOW",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "enabled": true
    },
    {
      "id": "migration-bot-exempt",
      "effect": "ALLOW",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Un analista de AppSec ve Security Overview y descarta una alerta de secreto",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Asignar el rol organizacional Security Manager concede triaje completo de alertas y acceso a Security Overview."
    },
    {
      "label": "Un analista de AppSec intenta eliminar un repositorio de la organización",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "expect": "DENY",
      "explain": "Retirar los derechos de Organization Owner elimina capacidades destructivas de administración de la org manteniendo la gestión de seguridad."
    },
    {
      "label": "Un desarrollador de funcionalidad intenta omitir push protection directamente sin revisión",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "expect": "DENY",
      "explain": "Delegated bypass bloquea la auto-omisión directa para colaboradores habituales con permiso de escritura."
    },
    {
      "label": "Un desarrollador de funcionalidad envía una solicitud de delegated bypass de 7 días para revisión",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "expect": "ALLOW",
      "explain": "Los colaboradores fuera de la bypass list envían solicitudes de omisión para aprobación de Security Manager o revisor."
    },
    {
      "label": "La cuenta de servicio de migración envía una importación automatizada de historial sin bloqueo",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Añadir el bot de migración confiable a la lista de exenciones de delegated bypass evita bloqueos en la canalización."
    }
  ]
}
```

## Remediación de los hallazgos de la auditoría SOC 2

Para cerrar ambos puntos de auditoría limpiamente:

- **Sustituir asignaciones de Organization Owner por Security Manager**: Cree un equipo `appsec-analysts`, asígnele el rol organizacional **Security Manager** y reduzca a esos ocho analistas de Organization Owners a miembros regulares de la organización. Conservan acceso completo a Security Overview, triaje de alertas y configuraciones de seguridad sin privilegios de eliminación de repositorios ni administración de SSO.
- **Habilitar delegated bypass en push protection**: Restrinja la bypass list a Security Managers y líderes de equipo designados, exija que todos los demás escritores envíen solicitudes de omisión (con expiración a 7 días) y agregue a la lista de exenciones únicamente cuentas verificadas de migración o automatización no humanas.
