---
id: ghs-l-3.2
exam: github-advanced-security
lang: es
title: "Alertas de cadena de suministro, priorización por EPSS, Dependabot security updates y campañas"
summary: "Clasifique alertas de Dependabot mediante CVSS, predicción de explotación EPSS y análisis de alcanzabilidad, automatice parches mínimos con Dependabot security updates y coordine la remediación a escala con Security campaigns."
---

:::brief Avalancha de CVE del lunes por la mañana en 60 microservicios
Durante el fin de semana entraron dos nuevas vulnerabilidades en la GitHub Advisory Database. El Aviso A tiene una puntuación CVSS de 9.8 en un analizador XML dentro de `devDependencies` usado únicamente por un generador de documentación, con una puntuación EPSS de 0.1%. El Aviso B tiene una puntuación CVSS de 7.5 en un enrutador HTTP ejecutándose en producción en 28 servicios, con una puntuación EPSS de 84% y explotación activa confirmada en entornos reales. Usar únicamente la severidad CVSS como cola de triaje envía a los ingenieros a perseguir primero la herramienta de desarrollo sin explotación real mientras deja expuestas las API de producción.
:::

## Cómo se activan las alertas de Dependabot y qué contexto muestran

Las **Dependabot alerts** supervisan el dependency graph de la rama predeterminada de su repositorio y notifican a los responsables cuando una versión de paquete coincide con una vulnerabilidad conocida en la **GitHub Advisory Database**. Las alertas aparecen en la pestaña **Security** del repositorio y se consolidan en las vistas de **Security Overview** de la organización.

Cada alerta de Dependabot captura el contexto que los ingenieros necesitan antes de redactar una corrección:

- **Ruta del manifiesto o instantánea afectada**: Muestra el archivo `package-lock.json`, `go.sum` u objetivo de compilación enviado que introduce la dependencia.
- **Metadatos del aviso**: Lista los identificadores **GHSA** y **CVE**, la severidad **CVSS** (`Critical`, `High`, `Moderate`, `Low`), la puntuación **EPSS**, el rango afectado y la **primera versión parcheada**.
- **Alcance de la dependencia (`scope`)**: Indica si el paquete está en alcance `runtime` (producción) o `development` (solo compilación o pruebas) cuando el lockfile del ecosistema conserva metadatos de alcance.
- **Llamadas vulnerables / alcanzabilidad**: Para lenguajes y avisos compatibles, GitHub analiza si su código realmente importa e invoca la función vulnerable en lugar de limitarse a instalar el paquete padre.

## Priorización con CVSS, EPSS y alcanzabilidad

Depender únicamente de CVSS provoca una fuerte fatiga de alertas porque CVSS mide el impacto teórico en el peor caso asumiendo que el fallo es alcanzable y explotable. Combinar **CVSS**, **EPSS (Exploit Prediction Scoring System)**, **alcance de dependencia** y **alcanzabilidad** enfoca las horas de ingeniería en el riesgo real:

| Señal de priorización | Qué mide | Fortalezas | Limitaciones si se usa aislada |
|---|---|---|---|
| **Severidad CVSS** | Impacto técnico intrínseco (confidencialidad, integridad, disponibilidad) | Línea base estandarizada para SLA de cumplimiento | Ignora si existen exploits activos o si el código es alcanzable |
| **Probabilidad y percentil EPSS** | Probabilidad basada en datos de que un CVE sea explotado activamente en 30 días | Resalta CVE activamente explotados incluso con CVSS High (7.x) | Cubre CVE; los zero-days recién publicados pueden escalar rápido |
| **Alcance (`runtime` frente a `dev`)** | Si el paquete llega a producción o corre solo en pruebas y herramientas | Desprioriza rápido herramientas exclusivas de compilación | Algunos paquetes dev ejecutados en CI aún implican riesgo en la canalización |
| **Alcanzabilidad (llamadas vulnerables)** | Comprobación estática que verifica si el código del repo invoca el símbolo vulnerable | Reduce falsa urgencia en funciones transitivas no usadas | Compatible solo con lenguajes y avisos seleccionados |

En el escenario del lunes por la mañana, el Aviso B (`runtime`, CVSS 7.5, EPSS 84%) supera de inmediato en prioridad al Aviso A (`devDependencies`, CVSS 9.8, EPSS 0.1%). Puede ordenar y filtrar alertas de Dependabot directamente en la interfaz de GitHub o Security Overview mediante umbrales de EPSS (como `epss_percentage:>0.5` u ordenando por EPSS) y alcance (`scope:runtime`).

:::exam-lens Distinguir Dependabot security updates frente a version updates
En GH-500, mantenga claramente separadas las **Dependabot security updates** de las **Dependabot version updates**:
- Las **Dependabot security updates** no requieren **ningún archivo `dependabot.yml`** (aunque opciones de `dependabot.yml` como `assignees`, `labels` y `groups` pueden personalizar sus PR). Se ejecutan automáticamente **solo cuando existe una alerta abierta de Dependabot** e intentan subir únicamente el paquete vulnerable a la **versión mínima parcheada** para reducir cambios incompatibles.
- Las **Dependabot version updates** exigen confirmar `.github/dependabot.yml` en el repositorio y abren PR programadas para mantener las dependencias en las últimas versiones incluso cuando existen **cero vulnerabilidades**.
:::

## Automatización de correcciones con Dependabot security updates

Cuando **Dependabot security updates** está habilitado, GitHub responde a cada nueva alerta de Dependabot intentando abrir una pull request que actualiza el manifiesto y el lockfile afectados a la versión más baja no vulnerable. Mecánicas clave para operaciones y preguntas del examen:

- **Puntuaciones de compatibilidad (Compatibility scores)**: Cuando Dependabot crea una PR de actualización de seguridad, muestra una **puntuación de compatibilidad** calculada a partir de tasas de éxito en pruebas de CI entre repositorios públicos de GitHub que realizaron exactamente la misma subida de versión. Una puntuación del 99% da confianza a los revisores para fusionar con rapidez.
- **Actualizaciones de seguridad agrupadas (Grouped security updates)**: En lugar de inundar un repositorio con 15 PR de seguridad separadas para un aviso de un marco multipaquete, las **grouped security updates** combinan parches relacionados en menos pull requests (configuradas mediante Security Configurations de la organización o `.github/dependabot.yml`).
- **Actualizaciones de dependencias transitivas**: Si una biblioteca vulnerable es transitiva, Dependabot verifica si actualizar un paquete padre directo incorpora la versión segura, o actualiza directamente la resolución del lockfile cuando la restricción de versión del padre permite la versión parcheada.
- **Desactivación automática en repositorios inactivos**: Para ahorrar cómputo y evitar acumulación de PR obsoletas, GitHub desactiva automáticamente las actualizaciones de Dependabot en repositorios sin commits, interacciones en PR ni actualizaciones de seguridad fusionadas durante un periodo prolongado de inactividad (como 90 días sin actividad).

:::warning Por qué `dependabot.yml` por sí solo no desactiva las alertas de seguridad
Añadir reglas `ignore` en `.github/dependabot.yml` detiene a Dependabot de abrir **pull requests de actualización** para dependencias ignoradas o saltos mayores, pero las **Dependabot alerts** siguen abriéndose en la pestaña Security salvo que se descarten o se gestionen mediante una **auto-triage rule**. Recuerde siempre que `dependabot.yml` controla la automatización de pull requests, no la generación de alertas (salvo el cierre automático de una alerta cuando se fusiona la PR generada).
:::

## Coordinación de remediación a gran escala con Security campaigns

Cuando un aviso urgente afecta a 28 repositorios de producción pertenecientes a ocho equipos distintos, las notificaciones individuales de alertas se pierden entre filtros de correo. Las **Security campaigns** (disponibles en organizaciones de GitHub Team y Enterprise con GitHub Code Security o Secret Protection) permiten a los security managers agrupar alertas concretas en una campaña de remediación rastreada:

1. Filtre las alertas abiertas en la organización (por ejemplo, alertas de Dependabot `runtime` o alertas con EPSS alto en repositorios de producción) y selecciónelas para crear una campaña con **título**, **guía de remediación**, **gestor de campaña** y **fecha límite** claros.
2. GitHub notifica a los responsables de cada repositorio y muestra la barra de progreso de la campaña dentro de la pestaña Security de cada repositorio y en **Security Overview**.
3. A medida que los equipos fusionan las PR de Dependabot security update, las alertas se cierran como `fixed` automáticamente y el porcentaje de avance de la campaña se actualiza en tiempo real sin hojas de cálculo manuales.

:::predict Prediga antes de comprobar: una organización configura `open-pull-requests-limit: 5` dentro de `.github/dependabot.yml` para actualizaciones de versión de `npm`, y el repositorio tiene actualmente 5 PR abiertas de actualización de versión. Un CVE crítico golpea `express` y genera una alerta de Dependabot. ¿Quedarán bloqueadas las Dependabot security updates por ese `open-pull-requests-limit`?
Las **Dependabot security updates** tienen su propio límite independiente de pull requests (hasta 10 PR abiertas simultáneas de actualización de seguridad por defecto) separado del `open-pull-requests-limit` configurado para **version updates** en `dependabot.yml` (salvo que anule cuidadosamente el comportamiento de las actualizaciones de seguridad). Sin embargo, si una PR de actualización de seguridad no logra resolverse limpiamente por restricciones incompatibles del padre, deberá actualizar manualmente el paquete padre directo.
:::

## Consulta de EPSS y activación de security updates mediante la CLI

Los equipos de seguridad inspeccionan alertas abiertas con EPSS alto en toda la organización y verifican la habilitación de Dependabot security updates con `gh api`:

```bash
# List open runtime Dependabot alerts in an org sorted by EPSS score descending
gh api --paginate "orgs/octo-cloud/dependabot/alerts?state=open&scope=runtime" \
  --jq '[.[] | {
    repo: .repository.name,
    pkg: .security_vulnerability.package.name,
    severity: .security_vulnerability.severity,
    epss_pct: (.security_advisory.epss.percentage // 0),
    patched: .security_vulnerability.first_patched_version.identifier
  }] | sort_by(-.epss_pct) | .[:10]'

# Enable Dependabot security updates on a specific repository
gh api --method PUT repos/octo-cloud/api-gateway/automated-security-fixes
```

Observe cómo `PUT /repos/{owner}/{repo}/automated-security-fixes` activa Dependabot security updates programáticamente en repositorios que ya tienen activas las Dependabot alerts.

## Resolución de la avalancha de CVE del lunes

Aplicar triaje guiado por EPSS y actualizaciones automatizadas resuelve limpiamente la oleada de alertas en los 60 microservicios:

- **Acción inmediata (Aviso B, CVSS 7.5, EPSS 84%, `runtime`)**: Consulte `/orgs/{org}/dependabot/alerts?state=open&scope=runtime`, verifique que **Dependabot security updates** esté habilitado en los 28 repositorios de API afectados y lance una **Security campaign** con fecha límite de 48 horas para que los responsables prioricen y fusionen las PR de versión mínima con altas puntuaciones de compatibilidad.
- **Acción diferida (Aviso A, CVSS 9.8, EPSS 0.1%, `dev`)**: Revise si el analizador XML se invoca sobre entradas no confiables en CI; si no es así, programe su parche durante el mantenimiento normal de dependencias del sprint en lugar de alertar de guardia a los equipos de producción.
