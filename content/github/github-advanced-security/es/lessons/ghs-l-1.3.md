---
id: ghs-l-1.3
exam: github-advanced-security
lang: es
title: "Detección, triaje y respuesta ante alertas de seguridad en GitHub"
summary: "Recorra las pestañas Security de los repositorios y las vistas de Security Overview de la organización, comprenda cómo se activan y resuelven las alertas de secretos, Dependabot y code scanning, y automatice el triaje con GitHub CLI."
---

:::brief Triaje de operaciones de seguridad del martes por la mañana
Su ingeniero de guardia de AppSec abre Slack y encuentra tres notificaciones distintas de la actividad nocturna: un aviso recién divulgado disparó 42 alertas de Dependabot en servicios internos de Node, un análisis de CodeQL en una PR marcó un fallo de path traversal en una ruta de API y un webhook de socio reportó un token activo en un repositorio de soporte archivado. Tratar las tres alertas con el mismo flujo de descarte o revisar solo una pestaña de repositorio pasa por alto ubicaciones relacionadas y retrasa la contención.
:::

## Cómo detecta y agrupa GitHub las alertas de seguridad

GitHub centraliza los hallazgos de los tres motores de protección bajo la pestaña **Security** de cada repositorio (mostrada también como **Security and quality** en organizaciones con vistas de calidad de código habilitadas) y los agrega en organizaciones y empresas dentro de **Security Overview**. Aunque las alertas aparecen en un espacio de trabajo unificado, cada tipo de alerta difiere en cómo detecta problemas, qué ramas supervisa y cuándo se cierra automáticamente:

- **Alertas de Secret Protection (secret scanning)**: Analizan **todo el historial de Git en todas las ramas**, además de títulos, descripciones y comentarios de issues, títulos, descripciones y comentarios de pull requests, GitHub Discussions, wikis y gists secretos. Como un secreto en un commit antiguo sigue siendo legible aunque un commit posterior borre la línea, eliminar el secreto de HEAD **no** cierra automáticamente una alerta de secret scanning. Una persona o una llamada a la API debe resolver la alerta explícitamente (después de revocar la credencial).
- **Alertas de Dependabot (cadena de suministro)**: Supervisan el dependency graph de la **rama predeterminada**. Las alertas se disparan cuando un nuevo aviso entra en la **GitHub Advisory Database** coincidiendo con un paquete rastreado o cuando los commits actualizan manifiestos o lockfiles en la rama predeterminada. Fusionar una corrección que actualiza el paquete vulnerable a una versión parcheada cierra automáticamente la alerta de Dependabot.
- **Alertas de Code Security (code scanning / CodeQL / SARIF)**: Evalúan el código analizado por CodeQL o por herramientas de terceros que suben archivos SARIF. Cuando un nuevo commit en la rama analizada corrige el flujo de datos señalado o elimina el código vulnerable y se ejecuta el siguiente análisis, GitHub marca la alerta como `fixed` automáticamente.

| Atributo de la alerta | Alerta de Secret Protection | Alerta de Dependabot | Alerta de Code Security (CodeQL/SARIF) |
|---|---|---|---|
| **Cobertura de ramas** | Todas las ramas e historial completo de Git, además de issues, PR, wikis y discusiones | Dependency graph de la rama predeterminada | Ramas analizadas y pull requests |
| **Cierre automático al corregir código** | No (la credencial sigue en el historial de Git; debe revocarse y cerrarse explícitamente) | Sí (cuando la rama predeterminada se actualiza a una versión sin la vulnerabilidad) | Sí (cuando el reanálisis en la rama confirma que el fallo desapareció) |
| **Gestión de duplicados** | Agrupa apariciones idénticas del secreto en commits y archivos como locations de la alerta | Agrupa por manifiesto y paquete vulnerable | Genera huellas digitales para hallazgos idénticos entre commits y PR |
| **Motivos válidos de descarte** | `revoked`, `false_positive`, `wont_fix`, `used_in_tests` | `fix_started`, `inaccurate`, `no_bandwidth`, `not_used`, `tolerable_risk` | `false positive`, `won't fix`, `used in tests` |

:::exam-lens Por qué borrar un secreto de HEAD deja abierta la alerta
Una pregunta clásica de GH-500 indaga por qué la alerta de secret scanning de un desarrollador sigue `open` después de enviar un parche que borra la clave API del archivo de configuración. A diferencia de CodeQL o Dependabot, secret scanning inspecciona **cada commit histórico en cada rama**. Eliminar la clave en un commit nuevo deja intacto el commit anterior, por lo que el secreto sigue expuesto. El equipo debe **revocar y rotar** primero la credencial en el proveedor y después cerrar la alerta como `revoked`.
:::

## Uso de Security Overview para el triaje organizacional

Revisar pestañas Security repositorio por repositorio no escala más allá de unos cuantos repositorios. **Security Overview** agrega el estado de alertas, la cobertura de habilitación y las tendencias de remediación en cada repositorio que tenga permiso para ver dentro de una organización o empresa (con métricas basadas en ramas predeterminadas para vistas de código y dependencias, y alertas de historial completo para secretos).

Las perspectivas clave de Security Overview incluyen:

1. **Vistas Overview y Risk**: Resumen las alertas abiertas de CodeQL, Dependabot y Secret Protection, destacando los repositorios con mayor concentración de vulnerabilidades críticas o altas y secretos activos. Tenga en cuenta que puede filtrar por visibilidad del repositorio, propiedad del equipo, propiedades personalizadas o severidad de la alerta.
2. **Vista Coverage**: Identifica puntos ciegos donde aún no están habilitadas las funciones, mostrando qué repositorios carecen de push protection, secret scanning, Dependabot alerts, Dependabot security updates o CodeQL.
3. **Vistas Detection, Remediation y Prevention**: Muestran tendencias en el tiempo, incluidos cuántos secretos bloqueó push protection antes de llegar a los repositorios, cuántas alertas se corrigieron frente a descartadas y el tiempo medio de remediación.
4. **Vista Assessments**: Aloja la **Secret risk assessment** gratuita para organizaciones que evalúan su exposición de secretos antes de contratar GitHub Secret Protection.

:::warning Alcance de permisos en Security Overview
Security Overview respeta los permisos a nivel de repositorio. Un desarrollador solo ve métricas y alertas de los repositorios a los que tiene acceso, mientras que los **organization owners** y los usuarios con el rol **security manager** ven la cobertura y los resúmenes de alertas en todos los repositorios de la organización. Cuando un ingeniero informe que Security Overview muestra cero alertas para un servicio crítico, verifique su rol de equipo y sus permisos de acceso a alertas antes de suponer que el escáner falló.
:::

## Flujo de respuesta ante alertas e higiene en el descarte

Un triaje consistente evita la fatiga de alertas mientras crea un registro auditable para revisiones de cumplimiento. Siga un ciclo de respuesta de cuatro pasos al clasificar alertas nuevas:

1. **Verificar exposición y alcanzabilidad**: En alertas de secretos, compruebe el **estado de validez** (`active`, `inactive` o `unknown`) e inspeccione todas las **locations** asociadas a la alerta (SHAs de commit, rutas de archivo o comentarios de issues). En alertas de Dependabot, revise la severidad CVSS, la probabilidad de explotación **EPSS** y si la función vulnerable es alcanzable en su código. En alertas de CodeQL, trace la ruta de flujo de datos de origen a sumidero en la vista de la alerta.
2. **Asignar propiedad y contener el riesgo**: Asigne la alerta a un responsable del repositorio o agrupe alertas relacionadas en una **Security campaign** con fecha límite. En secretos activos, rote la credencial de inmediato en el proveedor de identidad o nube antes de intentar cualquier limpieza en el repositorio.
3. **Corregir en el origen**: Fusione una PR de Dependabot security update, aplique un parche de CodeQL o Copilot Autofix, o elimine secretos codificados y reescriba el historial de Git con `git filter-repo` si la política de la organización exige purgar el objeto tras la revocación.
4. **Documentar los cierres con precisión**: Nunca cierre vulnerabilidades reales como `false_positive` solo para limpiar una métrica del panel. GitHub registra quién descartó cada alerta, el motivo seleccionado, cualquier comentario opcional y la marca de tiempo en el **registro de auditoría de la organización**. Si una organización habilita **alert dismissal requests** (para CodeQL o Dependabot/Secret Protection), los desarrolladores pueden proponer un descarte que espera la aprobación de un revisor de seguridad antes de cerrarse.

:::predict Prediga antes de comprobar: una alerta de una clave de acceso de AWS muestra 14 locations en 3 ramas. Si rota la clave en AWS IAM y cierra esa única alerta como `revoked`, ¿necesita cerrar 13 alertas más por separado?
No. GitHub agrupa las apariciones idénticas de un secreto entre commits, ramas y archivos como **locations** dentro de una sola alerta de secret scanning. Rotar la credencial una vez y cerrar esa alerta resuelve juntas las 14 ubicaciones rastreadas, aunque conviene inspeccionar dichas ubicaciones si planea purgar el historial de Git en todas las ramas.
:::

## Consulta y triaje de alertas con GitHub CLI

Los equipos de seguridad extraen de forma habitual inventarios de alertas entre repositorios hacia tickets o informes diarios de triaje usando `gh api`. Observe los endpoints REST y parámetros de consulta propios de cada motor de alertas:

```bash
# 1. List open secret scanning alerts with active validity in a repository
gh api "repos/octo-fintech/support-archive/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, secret_type: .secret_type, validity: .validity, created_at: .created_at}'

# 2. List all locations (commits, files, lines) for secret scanning alert #12
gh api repos/octo-fintech/support-archive/secret-scanning/alerts/12/locations \
  --jq '.[] | {type: .type, path: .details.path, commit: .details.commit_sha}'

# 3. List critical or high open Dependabot alerts across an organization
gh api "orgs/octo-fintech/dependabot/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.name, package: .security_vulnerability.package.name, severity: .security_vulnerability.severity, epss: .security_advisory.epss.percentage}'

# 4. List open CodeQL / code scanning alerts on the default branch
gh api "repos/octo-fintech/payments-api/code-scanning/alerts?state=open&ref=refs/heads/main" \
  --jq '.[] | {number: .number, rule: .rule.id, severity: .rule.security_severity_level, path: .most_recent_instance.location.path}'
```

Observe cómo cada comando cubre una necesidad de triaje distinta: filtrar alertas de secretos por `validity=active` saca a la luz credenciales activas al instante, consultar `/locations` revela cada rama y commit que conserva ese secreto y consultar `orgs/{org}/dependabot/alerts` con `severity=critical,high` permite a un ingeniero de seguridad revisar los 42 servicios de Node afectados en segundos.

## Cierre de la cola de triaje del martes

Aplicar esta mecánica de alertas resuelve limpiamente las tres notificaciones nocturnas:

- **Token activo de socio en el repositorio de soporte archivado**: Aunque el repositorio esté archivado, un secreto `active` sigue siendo válido hasta que se rote. Revoque el token en el portal del socio de inmediato, inspeccione `/locations` para confirmar que ningún otro sistema depende de él y marque la alerta como `revoked` (desarchivando temporalmente solo si los permisos de escritura de la API lo exigen, y volviendo a archivar después).
- **Alerta de CodeQL por path traversal en la PR**: Como CodeQL detectó el fallo antes del merge, mantenga la PR bloqueada hasta que el desarrollador valide y canonicalice la ruta de archivo; una vez corregido y reanalizado, la alerta se cierra automáticamente.
- **42 alertas de Dependabot en servicios de Node**: Consulte `/orgs/{org}/dependabot/alerts` ordenado por severidad y EPSS, habilite Dependabot security updates en los repositorios afectados o agrupe las alertas con mayor EPSS en una **Security campaign** para que los responsables de cada servicio las remedien dentro del SLA objetivo.
