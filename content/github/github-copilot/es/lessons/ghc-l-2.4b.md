---
id: ghc-l-2.4b
exam: github-copilot
lang: es
title: Auditoría de la actividad de Copilot y gestión de suscripciones con la REST API
summary: Seguimiento de cambios de políticas y licencias mediante los registros de auditoría de la empresa y la organización, y automatización de la gestión de licencias de Copilot con GitHub REST API.
---

## Escenario

Tras una auditoría de cumplimiento, el equipo de seguridad quiere informes semanales que muestren cada vez que se asignó o revocó una licencia de Copilot, cada cambio de configuración de políticas y cualquier actividad agentic en GitHub.com. Mientras tanto, el equipo de operaciones de TI quiere un script automatizado de incorporación que compruebe el total de licencias y asigne o quite licencias de Copilot Business para los equipos de ingeniería mediante API, en lugar de hacerlo desde la interfaz de GitHub. Necesitas combinar consultas del registro de auditoría con GitHub Copilot REST API.

## Lo que debes saber

### Uso de los eventos del registro de auditoría de Copilot

Los administradores de empresas y organizaciones inspeccionan los eventos de gobernanza de Copilot en **Settings > Audit log** en GitHub.com. El registro de auditoría registra dos categorías principales de actividad de Copilot:

- **Cambios de planes, políticas y licencias (`action:copilot`)**: Registra eventos como asignaciones de licencias (`copilot.cfb_seat_assignment_created`), retiradas de licencias y cambios en las políticas o la configuración de Copilot. Ten en cuenta que, en las asignaciones de licencias basadas en equipos, el actor del evento `copilot.cfb_seat_added` puede corresponder al sistema o a un flujo automatizado, en lugar de a la persona que cambió la pertenencia al equipo.
- **Actividad de agentes en GitHub.com (`actor:Copilot`)**: Registra acciones en repositorios realizadas por agentes de Copilot en el sitio web de GitHub, como crear ramas o pull requests.

Límites operativos importantes del registro de auditoría:

1. **Retención**: GitHub conserva el historial del registro de auditoría durante **180 días**. Las organizaciones con períodos de cumplimiento más largos deberían transmitir continuamente los registros de auditoría a una plataforma SIEM externa.
2. **Los prompts del cliente local no se incluyen**: El registro de auditoría de GitHub **no** captura los datos de las sesiones del cliente local, como los prompts escritos en un IDE o en Copilot CLI local. Los equipos que necesiten telemetría de CLI local deben configurar hooks personalizados o integraciones de OpenTelemetry o supervisión por separado.

### Gestión de suscripciones de Copilot con REST API

GitHub proporciona endpoints REST API específicos en `/orgs/{org}/copilot/billing` para que los propietarios de organizaciones y los pipelines de automatización puedan consultar las suscripciones y gestionar las asignaciones de licencias mediante programación:

- **`GET /orgs/{org}/copilot/billing`**: Devuelve el resumen de la suscripción de Copilot de la organización, incluido el desglose de licencias (total, añadidas en este ciclo, pendientes de cancelación) y las políticas de funciones activas.
- **`GET /orgs/{org}/copilot/billing/seats`**: Enumera todas las asignaciones actuales de licencias de Copilot, incluidos el usuario asignado, el equipo que asignó la licencia, `last_activity_at` y `last_activity_editor`, para que los administradores puedan recuperar las licencias inactivas.
- **`POST /orgs/{org}/copilot/billing/selected_teams`** y **`DELETE /orgs/{org}/copilot/billing/selected_teams`**: Concede o revoca licencias de Copilot para los slugs de equipo especificados (array JSON `selected_teams`).
- **`POST /orgs/{org}/copilot/billing/selected_users`** y **`DELETE /orgs/{org}/copilot/billing/selected_users`**: Concede o revoca licencias de Copilot para nombres de usuario individuales (array JSON `selected_usernames`).

La facturación de las licencias comienza inmediatamente cuando un propietario de la organización concede acceso a un miembro, sin importar cuándo abra ese usuario Copilot por primera vez. Las incorporaciones a mitad del ciclo se prorratean por el resto del ciclo de facturación.

### Autenticación y permisos de API necesarios

Solo los propietarios de organizaciones (o los tokens autorizados que actúen en su nombre) pueden gestionar suscripciones de Copilot Business o Copilot Enterprise mediante REST API:

- **PAT clásico o token OAuth**: Requiere `manage_billing:copilot` o `read:org` para los endpoints de lectura (`manage_billing:copilot` para los endpoints de escritura).
- **PAT de granularidad fina o token de GitHub App**: Requiere el permiso de organización **GitHub Copilot Business** (`read` para los endpoints `GET`, `write` para los endpoints `POST`/`DELETE`) o el permiso de organización **Administration**, cuando corresponda.

| Endpoint / consulta | Propósito | Permiso / filtro necesario | Resultado o efecto clave |
| --- | --- | --- | --- |
| `action:copilot` | Auditar eventos de políticas y licencias | Registro de auditoría de Enterprise u Org | Muestra eventos `copilot.*` de los últimos `180` días |
| `actor:Copilot` | Auditar acciones de agentes en GitHub.com | Registro de auditoría de Enterprise u Org | Enumera ramas, PRs y acciones de Copilot |
| `GET /orgs/{org}/copilot/billing` | Consultar el número de licencias y las políticas de la organización | `manage_billing:copilot` / `read:org` | Desglose de licencias y resumen de políticas |
| `GET /orgs/{org}/copilot/billing/seats` | Auditar las licencias activas frente a las inactivas | `manage_billing:copilot` / `read:org` | Usuario asignado, `last_activity_at`, `last_activity_editor` |
| `POST .../selected_teams` | Asignar licencias a equipos | `manage_billing:copilot` (write) | Concede acceso e inicia la facturación prorrateada de las licencias |
| `DELETE .../selected_users` | Revocar licencias individuales | `manage_billing:copilot` (write) | Programa la cancelación de la licencia para el final del ciclo |

## Cómo funciona en la práctica

Primero, inspecciona los eventos recientes de licencias y agentes en la interfaz del registro de auditoría de GitHub Enterprise o mediante la API del registro de auditoría, usando los calificadores de búsqueda de GitHub:

```text
# View all Copilot policy and seat assignment changes
action:copilot

# Narrow to newly created seat assignments
action:copilot.cfb_seat_assignment_created

# Review GitHub.com agentic activity
actor:Copilot
```

Segundo, consulta el estado de la suscripción de la organización y enumera las licencias asignadas con `curl` para identificar las inactivas:

```sh
# 1. Fetch Copilot subscription summary and policy settings
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing

# 2. List all assigned seats to inspect last_activity_at
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  "https://api.github.com/orgs/acme-eng/copilot/billing/seats?per_page=100"
```

Tercero, incorpora automáticamente un nuevo equipo de ingeniería o da de baja a un contratista que se marcha:

```sh
# Assign Copilot seats to the backend-platform team
curl -L -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_teams \
  -d '{"selected_teams":["backend-platform"]}'

# Revoke a single user's Copilot seat
curl -L -X DELETE \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_users \
  -d '{"selected_usernames":["contractor-alex"]}'
```

Al automatizar la recuperación de licencias, consulta `last_activity_at` de `/billing/seats` antes de revocar licencias para que los desarrolladores con permisos temporales se gestionen de acuerdo con la política de RR. HH. Además, conserva los eventos de auditoría en tu SIEM durante más de 180 días.

## Errores habituales

- **Buscar en el registro de auditoría los prompts locales de IDE de un desarrollador**: Las completions locales y los prompts de chat del IDE no se almacenan en el registro de auditoría de la empresa. Allí solo aparecen eventos de planes, políticas, licencias y agentes de GitHub.com.
- **Usar un token que solo tenga el ámbito `repo` para los endpoints de facturación de Copilot**: Los endpoints de gestión de usuarios de Copilot requieren `manage_billing:copilot` (o `read:org` para llamadas de solo lectura) en los tokens clásicos, o permisos de **GitHub Copilot Business** en los tokens de granularidad fina.
- **Suponer que la facturación de una licencia empieza con el primer inicio de sesión en el IDE**: La facturación comienza cuando se asigna la licencia, aunque el usuario nunca abra Copilot.
- **Depender del registro de auditoría de GitHub de 180 días para cumplir requisitos de varios años**: Si no se configura la transmisión al SIEM, los eventos de más de 180 días caducan y desaparecen del registro de auditoría de GitHub.
- **Enviar un payload `selected_users` en lugar de `selected_usernames`**: El endpoint `selected_users` espera la clave JSON `selected_usernames`, mientras que `selected_teams` espera `selected_teams`.

## En qué se centra el examen

- Conoce los calificadores del registro de auditoría (`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), el período de retención de **180 días**, la recomendación de transmitir los registros al SIEM y el hecho de que los prompts locales no se registran.
- Recuerda los endpoints principales de Copilot REST API en `/orgs/{org}/copilot/billing` (`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`) y sus métodos HTTP.
- Identifica los permisos necesarios para los tokens (`manage_billing:copilot`, `read:org` o los permisos de organización de granularidad fina **GitHub Copilot Business**).
- Comprende que la facturación de una licencia de Copilot comienza al asignarla y se prorratea a mitad del ciclo.

## Resumen

- Los registros de auditoría de la empresa y la organización hacen un seguimiento de los cambios en las políticas de Copilot, los eventos de licencias (`action:copilot`) y las acciones de agentes de GitHub.com (`actor:Copilot`) durante 180 días.
- Los prompts del cliente local no se incluyen en el registro de auditoría de GitHub. Transmite los registros de auditoría a un SIEM para conservarlos a largo plazo y generar alertas.
- La REST API de gestión de usuarios de Copilot (`/orgs/{org}/copilot/billing*`) permite a los propietarios de organizaciones consultar las licencias, hacer un seguimiento de `last_activity_at` y añadir o quitar equipos y usuarios.
- Los tokens de granularidad fina requieren el permiso de organización `GitHub Copilot Business`, mientras que los tokens clásicos usan `manage_billing:copilot` o `read:org`.
