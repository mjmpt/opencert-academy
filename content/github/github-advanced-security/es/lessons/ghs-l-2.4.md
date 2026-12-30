---
id: ghs-l-2.4
exam: github-advanced-security
lang: es
title: "Políticas de omisión delegada, destinatarios de alertas y exclusiones de rutas"
summary: "Configure políticas de bypass basado en roles y delegado para push protection, dirija alertas hacia destinatarios de seguridad adicionales y suprima directorios de prueba ruidosos con .github/secret_scanning.yml."
---

:::brief Auditoría de cumplimiento y ticket de monorrepositorio ruidoso en CI
Dos equipos acuden al equipo de seguridad de plataforma la misma tarde. Cumplimiento exige que los desarrolladores habituales del repositorio `core-banking` dejen de omitir push protection sin aprobación de seguridad, mientras que un bot nocturno de migración de datos no debe detenerse. Al mismo tiempo, el equipo de QA en un monorrepositorio separado `e2e-suite` recibe una avalancha de alertas de secretos cada vez que las especificaciones de integración confirman tokens ficticios sintéticos dentro de `fixtures/mock-keys/`. Ambos equipos necesitan controles específicos sin deshabilitar Secret Protection.
:::

## Gobernanza de push protection con delegated bypass

Por defecto, push protection permite a cualquier colaborador con acceso de escritura omitir un bloqueo haciendo clic en la URL de desbloqueo y eligiendo un motivo. En organizaciones reguladas, la auto-omisión deja una brecha de cumplimiento porque una sola persona puede introducir un secreto y anular la barrera.

**Delegated bypass for push protection** (disponible en repositorios propiedad de una organización en GitHub Team o Enterprise con GitHub Secret Protection habilitado) sustituye las anulaciones de autoservicio por un flujo de aprobación:

- **Bypass list directa**: Designa quién conserva autoridad para aprobar solicitudes y omitir bloqueos directamente. Los **organization owners** y los **security managers** pertenecen siempre al grupo de omisión, junto con cualquier equipo, rol predeterminado o rol personalizado que agregue a la bypass list (así como usuarios con un rol personalizado que contenga `"Review and manage secret scanning bypass requests"`).
- **Ciclo de revisión para el resto**: Cualquier colaborador fuera de la bypass list que reciba un bloqueo `GH013` puede enviar una solicitud de omisión con una justificación (`false_positive`, `used_in_tests` o `will_fix_later` más notas). Los revisores designados inspeccionan la solicitud en los ajustes de seguridad del repositorio o en la cola de revisión de alertas y la aprueban o rechazan. Las solicitudes sin resolver **expiran tras 7 días**, exigiendo una nueva solicitud si el push aún necesita excepción.
- **Exenciones para automatización confiable**: Los actores no humanos de alta frecuencia como bots de espejo de repositorios, canalizaciones de migración o cuentas de automatización de lanzamientos pueden añadirse a la **exemption list** para que sus commits omitan push protection por completo en lugar de bloquear ejecuciones automatizadas.

| Modelo de control de omisión | Quién puede omitir de inmediato | Cómo proceden los colaboradores sin privilegios | Mejor caso de uso |
|---|---|---|---|
| **Push protection estándar (sin delegación)** | Cualquier usuario con acceso `Write` | Pulsa el enlace de omisión y elige el motivo al instante | Fase inicial de adopción al recopilar métricas base de falsos positivos |
| **Delegated bypass (bypass list + revisión)** | Org owners, security managers, roles/equipos listados | Envía solicitud de omisión; expira tras 7 días si no se aprueba | Repositorios de producción y regulados que requieren separación de funciones |
| **Exenciones de delegated bypass** | Bots o cuentas de servicio exentas omiten la evaluación | N/D (aplica solo a actores no humanos/automatización nombrados) | Herramientas automatizadas de migración o cuentas de servicio verificadas |

:::exam-lens Delegated bypass también cubre ediciones en la web
Recuerde que delegated bypass no aplica únicamente a `git push` desde una terminal. Aplica exactamente el mismo flujo de revisión a los archivos **creados, editados o subidos mediante la interfaz web de GitHub**. Tenga presente también la ventana de **expiración de 7 días** en las solicitudes pendientes y la distinción entre la **bypass list** (puede aprobar/omitir) y las **exenciones** (omite push protection por completo).
:::

## Enrutamiento de notificaciones hacia destinatarios adicionales de alertas

Por defecto, GitHub notifica a administradores de repositorio, organization owners y security managers cuando secret scanning genera una alerta. Sin embargo, en grandes organizaciones de ingeniería, un administrador del repositorio de plataforma quizá no sepa qué equipo de microservicio es dueño de una clave de socio rotada, o un buzón dedicado del SOC puede necesitar notificaciones instantáneas sin tener privilegios completos de Repository Admin.

Secret Protection permite configurar **destinatarios adicionales de alertas (additional alert recipients)** por repositorio (hasta cinco usuarios o equipos por repositorio en los ajustes del repositorio bajo **Advanced Security** -> **Secret Protection**):

- Añadir un equipo o usuario como destinatario de alertas le otorga notificación y visibilidad sobre alertas de secretos en ese repositorio sin elevarlo a Repository Admin completo.
- Combine destinatarios de alertas con un rol personalizado de repositorio que conceda `View secret scanning alerts` cuando el equipo destinatario deba inspeccionar ubicaciones de alertas en la interfaz sin modificar reglas de rama ni webhooks del repositorio.

:::warning No confunda destinatarios de alertas con aprobadores de omisión
Añadir un equipo a **additional alert recipients** garantiza que reciba notificaciones cuando se abre una alerta, pero **no** le otorga automáticamente permiso para aprobar **solicitudes de delegated bypass**. Aprobar omisiones requiere pertenecer a la **bypass list** (o ser Organization Owner, Security Manager o tener un rol personalizado con `"Review and manage secret scanning bypass requests"`).
:::

## Exclusión de carpetas y archivos con `.github/secret_scanning.yml`

Cuando un repositorio contiene legítimamente claves sintéticas, cargas ficticias o fixtures de terceros empleados únicamente en pruebas automatizadas, clasificar alertas repetidas desperdicia horas de seguridad. En lugar de apagar Secret Protection en todo el repositorio, añada un archivo `.github/secret_scanning.yml` en la **rama predeterminada**:

```yaml
# .github/secret_scanning.yml
paths-ignore:
  - "fixtures/mock-keys/**"
  - "docs/examples/*.md"
  - "tests/testdata/synthetic_*.json"
```

Comprender cómo se comporta `.github/secret_scanning.yml` evita errores de configuración:

1. **Ubicación en la rama predeterminada**: GitHub lee `.github/secret_scanning.yml` desde la **rama predeterminada** del repositorio (como `main`), no desde ramas de funcionalidad sin fusionar.
2. **Estado de cierre automático**: Cualquier secreto que coincida dentro de una ruta ignorada se **cierra automáticamente como `ignored by configuration`** en lugar de quedar como alerta abierta.
3. **Supresión de webhooks**: Las alertas cerradas por `paths-ignore` **no** disparan eventos webhook `secret_scanning_alert` ni `secret_scanning_alert_location`, evitando ruido posterior en SIEM o Slack.
4. **Alineación con push protection**: Los directorios excluidos mediante `secret_scanning.yml` también quedan excluidos de las comprobaciones de push protection una vez configurados en la rama predeterminada, permitiendo que los ingenieros de QA confirmen fixtures ficticios aprobados sin tropezar con bloqueos `GH013`.
5. **Sin comodines excesivos**: Nunca coloque patrones amplios como `**/*.json` o `src/**` dentro de `paths-ignore`. Exclusiones demasiado amplias ocultan silenciosamente secretos reales de producción confirmados junto a archivos de configuración.

:::predict Prediga antes de comprobar: un desarrollador crea una PR en la rama `feature/qa-tests` que añade `.github/secret_scanning.yml` ignorando `tests/mocks/**` Y añade una clave ficticia de AWS dentro de `tests/mocks/sample.env` en la misma PR. ¿Ignorará push protection la clave ficticia durante ese `git push`?
No. GitHub lee `.github/secret_scanning.yml` desde la **rama predeterminada** del repositorio (`main`). Hasta que `.github/secret_scanning.yml` se fusione primero en la rama predeterminada, push protection en `feature/qa-tests` sigue evaluando `tests/mocks/sample.env` y bloquea el push. Fusione `.github/secret_scanning.yml` en la rama predeterminada antes de enviar fixtures ficticios.
:::

## Verificación de exclusiones y estado de omisión con GitHub CLI

Los administradores auditan la presencia de `.github/secret_scanning.yml` entre repositorios e inspeccionan si las alertas cerradas se resolvieron por configuración o por descarte humano:

```bash
# Verify .github/secret_scanning.yml exists on the default branch of e2e-suite
gh api repos/octo-qa/e2e-suite/contents/.github/secret_scanning.yml \
  --jq '{name: .name, path: .path, sha: .sha}'

# Inspect resolved secret scanning alerts and group by resolution reason
gh api --paginate "repos/octo-qa/e2e-suite/secret-scanning/alerts?state=resolved" \
  --jq 'group_by(.resolution) | map({resolution: .[0].resolution, count: length})'

# Review audit log entries for push protection bypass events in an organization
gh api "orgs/octo-banking/audit-log?phrase=action:secret_scanning_push_protection" \
  --jq '.[] | {actor: .actor, action: .action, repo: .repo, reason: .bypass_reason, created_at: .created_at}'
```

Revisar en el registro de auditoría de la organización los eventos `secret_scanning_push_protection` confirma quién aprobó omisiones, qué cuentas de servicio exentas saltaron comprobaciones y si algún equipo abusa de `will_fix_later`.

## Resolución de ambas solicitudes de la tarde

Ambos equipos obtienen gobernanza precisa y auditable sin debilitar la higiene de secretos:

- **Regla de cumplimiento de `core-banking`**: Habilite **Delegated bypass** en push protection, restrinja la bypass list a Security Managers y al equipo líder de AppSec, exija que todos los desarrolladores de funcionalidad envíen solicitudes de omisión (caducidad de 7 días) y añada únicamente la cuenta verificada `nightly-migration-bot` a la lista de **exenciones**. Añada el equipo de guardia de Core Banking como **destinatario adicional de alertas** para que las alertas lleguen de inmediato a sus responsables.
- **Fixtures ruidosos de `e2e-suite`**: Fusione primero `.github/secret_scanning.yml` en `main` con una entrada `paths-ignore` estrictamente delimitada para `"fixtures/mock-keys/**"`. Los futuros fixtures ficticios en ese directorio se cerrarán silenciosamente como `ignored by configuration` sin disparar webhooks ni bloquear los pushes de QA, manteniendo protegido el resto del repositorio.
