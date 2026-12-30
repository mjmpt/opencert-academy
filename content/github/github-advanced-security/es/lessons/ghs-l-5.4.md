---
id: ghs-l-5.4
exam: github-advanced-security
lang: es
title: "Coordinar roles de seguridad, excepciones delegadas y gobernanza entre suites"
summary: "Asigna permisos de mínimo privilegio para Security Manager y repositorios, aplica descarte delegado de alertas y omisiones delegadas de push protection, y unifica la gobernanza entre suites."
---

:::brief Separar la velocidad de ingeniería de la aprobación de auditoría
Durante una auditoría SOC 2 en una organización de software médico, los auditores descubren dos brechas de gobernanza: los desarrolladores con acceso de escritura en el repositorio pueden descartar alertas de CodeQL directamente sin aprobación entre pares, y a los ingenieros de seguridad se les concedieron anteriormente derechos completos de Organization Owner solo para poder ver Security Overview en 120 repositorios. Conceder Organization Owner a analistas de AppSec viola el principio de mínimo privilegio, mientras que el descarte sin restricciones por desarrolladores rompe la separación de funciones. El rol de Security Manager de GitHub y los flujos de excepciones delegadas cierran ambas brechas.
:::

## Roles de seguridad y límites de mínimo privilegio

Una gobernanza eficaz separa la **autoría de código**, la **supervisión de seguridad** y la **administración de la organización** entre distintos roles de GitHub para que ningún equipo concentre poder destructivo innecesario:

| Rol | Acceso al código en la org | Visibilidad y clasificación de alertas de seguridad | Configuraciones de seguridad y facturación de la org | Asignación típica |
|---|---|---|---|---|
| **Organization Owner** | Administración total sobre todos los repos de la org (si está habilitado) | Acceso total en todos los repos de la org y Security Overview | Ajustes totales de la org, facturación, asignación de roles | Líderes de ingeniería de plataforma (grupo reducido) |
| **Security Manager** | **Acceso de lectura** en todos los repos de la org (no puede hacer push de código ni borrar repos por defecto) | **Acceso de escritura** en todas las alertas de seguridad, Security Overview, campañas y aprobaciones de descarte/omisión | Configurar ajustes de seguridad, reglas de alertas y patrones personalizados (donde se permita) | Equipos AppSec / SecOps (asignados mediante equipos de GitHub) |
| **Repository Admin** | Administración total solo en el repo asignado | Ver y gestionar alertas en el repo asignado (salvo restricción por configuración aplicada o descarte delegado) | Gestionar ajustes a nivel de repo no bloqueados por imposición de la org | Líder técnico o mantenedor del repo |
| **Developer (Write / Maintain)** | Hacer push a ramas y abrir PRs en el repo asignado | Ver alertas (si se concede acceso a alertas de seguridad); no puede editar configs de la org | Ninguno | Ingenieros de producto |

Asignar el rol **Security Manager** a un equipo dedicado de AppSec (en **Organization Settings > Security > Security managers**, o **Access > Organization roles**) otorga a los analistas acceso de lectura al código del repositorio y acceso de escritura a todas las alertas de code scanning, secret scanning y Dependabot en cada repositorio de la organización, sin darles capacidad para eliminar repositorios, alterar facturación ni modificar la membresía general de la organización.

## Excepciones delegadas: descarte de alertas y omisión de push protection

Cuando las políticas de gobernanza prohíben que los desarrolladores silencien puertas de seguridad unilateralmente, GitHub proporciona dos mecanismos paralelos de **excepción delegada**:

1. **Descarte delegado de alertas (Code Security)**: Se configura dentro de las configuraciones de seguridad o en los ajustes del repositorio. Cuando está habilitado, los desarrolladores con acceso `Write` o `Maintain` **no pueden descartar alertas de code scanning ni de Dependabot directamente**. En su lugar, al hacer clic en **Dismiss** envían una **solicitud de descarte (dismissal request)** especificando el motivo (`false positive`, `won't fix` o `used in tests`) y un comentario de justificación. Los revisores designados, específicamente **Organization Owners** y **Security Managers** (o equipos/roles designados personalizados), reciben la solicitud, revisan la evidencia y **aprueban** o **rechazan** el descarte. Hasta que se apruebe, la alerta permanece abierta y la comprobación de protección del PR sigue bloqueada.
2. **Omisión delegada (Secret Protection Push Protection)**: Se configura en las configuraciones de seguridad bajo Secret Protection. Cuando está habilitada, un desarrollador cuyo `git push` activa Push Protection no puede autoautorizar la omisión con un simple clic. Envía una **solicitud de omisión (bypass request)** explicando por qué el secreto es un falso positivo, una credencial de prueba o un riesgo temporal. Un **Security Manager** o revisor designado inspecciona la solicitud en la cola **Security > Requests** del repositorio y aprueba o rechaza la omisión temporal del push, creando una entrada permanente en el registro de auditoría.

:::exam-lens Descarte delegado frente a omisión delegada
Ambas funciones aplican **integridad de doble control** sin frenar el trabajo legítimo. El **descarte delegado de alertas** gobierna el cierre de alertas de **Code Security** (y Dependabot) después de la detección; la **omisión delegada (delegated bypass)** gobierna la anulación de **Secret Protection Push Protection** en el momento de `git push`. En ambos flujos, los **Security Managers** actúan como revisores centrales predeterminados junto con los Organization Owners.
:::

Comprueba cómo interactúan los permisos de roles y las políticas delegadas en el evaluador de políticas a continuación.

```oca-lab
{
  "id": "ghs-l-5-4-delegated-policy",
  "type": "policy",
  "title": "Evaluar el descarte delegado y la gobernanza de Security Manager",
  "prompt": "Activa o desactiva las reglas para aplicar mínimo privilegio: los desarrolladores pueden leer alertas y enviar solicitudes de descarte, los Security Managers aprueban solicitudes de descarte y gestionan campañas de seguridad sin eliminar repositorios, y el descarte directo por desarrolladores queda bloqueado explícitamente.",
  "trademark": "Simulación en el navegador basada en la documentación de GitHub. GitHub y GitHub Advanced Security son marcas comerciales de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "rules": [
    {
      "id": "dev-submit-dismiss-req",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "dev-direct-dismiss",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "delegated-dismiss-lock",
      "effect": "DENY",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": false
    },
    {
      "id": "sec-mgr-approve-dismiss",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "enabled": false
    },
    {
      "id": "sec-mgr-delete-repo",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Un desarrollador envía una solicitud de descarte de code scanning",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "expect": "ALLOW",
      "explain": "Los desarrolladores deben seguir pudiendo enviar solicitudes de descarte justificadas para su revisión."
    },
    {
      "label": "Un desarrollador intenta descartar una alerta directamente sin revisión",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "expect": "DENY",
      "explain": "Habilita delegated-dismiss-lock para aplicar un DENY explícito sobre el descarte directo por desarrolladores."
    },
    {
      "label": "Un Security Manager aprueba una solicitud de descarte pendiente",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "expect": "ALLOW",
      "explain": "Habilita sec-mgr-approve-dismiss para que los Security Managers puedan revisar y aprobar excepciones."
    },
    {
      "label": "Un Security Manager intenta eliminar un repositorio",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "expect": "DENY",
      "explain": "Deshabilita sec-mgr-delete-repo para que los Security Managers mantengan supervisión de mínimo privilegio sin poderes administrativos destructivos."
    }
  ]
}
```

## Propiedad de alertas entre equipos y rulesets entre suites

La gobernanza falla cuando las alertas quedan sin propietario en un panel global. Las organizaciones de GitHub de alto rendimiento conectan tres mecanismos para asignar responsabilidades con claridad:

1. **Propiedad por equipos y filtrado en Security Overview**: Asigna cada repositorio a equipos de ingeniería propietarios (concesiones de equipo `admin`, `maintain` o `write`) y define `CODEOWNERS` en rutas críticas como `.github/workflows/`, `.github/codeql/` y `auth/`. Los Security Managers filtran **Security Overview** por equipo para medir la exposición a alertas y el tiempo medio de remediación por unidad de negocio.
2. **Campañas de seguridad para colaboración entre equipos**: Los gestores de campaña crean campañas acotadas dirigidas a los repositorios de un equipo específico, adjuntando guías y sugerencias de Autofix mientras los líderes de ingeniería siguen las fechas límite dentro de la pestaña Security del repositorio.
3. **Rulesets entre suites y aplicación obligatoria**: Combina **Repository Rulesets** (exigiendo comprobaciones de estado de CodeQL, umbrales de gravedad de code scanning y commits firmados o revisiones de PR antes de fusionar en `main`) con **Enforced Security Configurations** (bloqueando Secret Protection, Push Protection, omisión delegada, Dependency Review y default setup de CodeQL en todos los repositorios de la organización). Dado que una configuración aplicada impide que los administradores de repositorio individuales desactiven Push Protection o Code Security, y los rulesets del repositorio impiden saltarse comprobaciones de estado obligatorias, ambas capas se refuerzan mutuamente en Code Security, Secret Protection y Supply Chain Security.

:::warning Los administradores de repositorio pueden deshabilitar funciones no impuestas
Si aplicas una configuración de seguridad personalizada en tu organización **sin** seleccionar **Enforce configuration**, un Repository Admin puede ir a **Settings > Code security** del repositorio y desactivar Push Protection o CodeQL default setup. Usa **Enforce** en niveles de repositorio de producción y regulados para que los ajustes permanezcan bloqueados.
:::

## Auditar excepciones y límites de roles a lo largo del tiempo

Incluso los flujos de delegación bien diseñados se desvían cuando los equipos se reorganizan o cuando las excepciones temporales sobreviven a los tickets de incidente que las originaron. Establece una revisión mensual ligera de gobernanza utilizando tres señales concretas:

- **Registro de auditoría de omisiones delegadas**: Exporta los eventos de omisión de push protection y las aprobaciones de descarte desde el registro de auditoría de la organización. Confirma que cada excepción aprobada enlace a un ticket de cambio válido, identifique al Security Manager que la aprobó y active la rotación del secreto cuando una credencial real quedó brevemente expuesta.
- **Revisión de membresía de roles**: Verifica que el rol **Security Manager** esté asignado a equipos dedicados de AppSec o ingeniería de seguridad en lugar de a grupos amplios de desarrolladores, y confirma que la membresía de Organization Owner permanezca estrictamente limitada a administradores de acceso de emergencia (break-glass).
- **Comprobación de deriva de configuración**: Consulta la API de configuraciones de seguridad de la organización para confirmar que los repositorios recién creados heredan automáticamente la configuración prevista de **Default for new repositories**, ya sea pública, privada o interna, sin dejar servicios de producción sin gestionar fuera de los límites de aplicación obligatoria.

Combinar una separación clara de roles con auditorías recurrentes de excepciones ofrece a los auditores evidencia verificable de que los controles preventivos siguen siendo eficaces a medida que evolucionan los repositorios, los equipos y los modelos de amenazas.

:::predict Predice antes de comprobar: un Organization Owner asigna el rol Security Manager al equipo `appsec-analysts` y habilita **Delegated alert dismissal** en la configuración de seguridad impuesta de la organización. Un desarrollador con acceso `Write` intenta descartar una alerta Medium de inyección SQL en `main` como `Won't fix`. ¿Qué sucede?
GitHub bloquea el descarte inmediato y convierte la acción en una **solicitud de descarte**. La alerta permanece `open`, y un miembro de `appsec-analysts` (como **Security Manager**) o un Organization Owner debe revisar y aprobar la solicitud antes de que la alerta pase a `dismissed`.
:::

Volviendo a la auditoría de software médico, la organización reemplaza las concesiones de Organization Owner a analistas de AppSec por el rol **Security Manager**, impone el **descarte delegado de alertas** y la **omisión delegada de push protection**, y bloquea Code Security y Secret Protection mediante una configuración de seguridad personalizada impuesta junto con rulesets de la rama `main`.
