---
id: ghs-l-5.2
exam: github-advanced-security
lang: es
title: "Priorizar alertas con rulesets de gravedad, campañas de seguridad y descarte automático"
summary: "Aplica rulesets de code scanning basados en gravedad en pull requests, lanza campañas de seguridad acotadas dentro de los límites de GitHub y gestiona la clasificación masiva y los descartes automatizados."
---

:::brief Controlar una deuda de 2,400 alertas de seguridad
Tras habilitar CodeQL y Dependabot en 90 repositorios, un equipo de seguridad empresarial se enfrenta a 2,400 alertas abiertas, incluidos 380 hallazgos críticos o altos y cientos de advertencias de bajo impacto dentro de suites de pruebas. Bloquear cada pull request por la deuda acumulada existente detiene los lanzamientos de funcionalidades, pero dejar alertas sin propietario hace que las vulnerabilidades antiguas sigan abiertas indefinidamente. Combinar rulesets de gravedad en PR para código nuevo con campañas de seguridad acotadas y reglas de descarte automático separa la prevención futura de la reducción estructurada de deuda.
:::

## Aplicar rulesets de gravedad y remediación

Las nuevas vulnerabilidades deben detenerse antes de fusionarse, mientras que la deuda heredada se planifica sistemáticamente. Los **code scanning protection rulesets** de GitHub (configurados en **Settings > Rules > Rulesets** del repositorio o la organización, o dentro de la configuración de code scanning) permiten definir umbrales exactos de gravedad en ramas objetivo como `main` y `release/*`.

En lugar de hacer fallar compilaciones por cada nota informativa de estilo, un ruleset de code scanning separa umbrales entre dos clases de alertas:

- **Umbral de alertas de seguridad**: Elige `Critical`, `High or higher`, `Medium or higher`, `All` o `None`. La mayoría de los equipos en producción bloquean pull requests en **High or higher** (o **Critical** durante el despliegue inicial) para que la inyección SQL, inyección de comandos y saltos de ruta no puedan fusionarse sin revisión.
- **Alertas estándar (calidad de código / errores)**: Elige `Errors`, `Errors and warnings`, `All` o `None` para hallazgos SARIF que no son de seguridad o de `security-and-quality`. Establecer las alertas estándar en `None` o `Errors` evita que advertencias de estilo bloqueen correcciones urgentes.

Recuerda una regla operativa clave: **las comprobaciones de code scanning en pull requests bloquean sobre alertas introducidas o modificadas por el pull request**, no sobre alertas heredadas no relacionadas ubicadas en otra parte de la rama predeterminada. Para eliminar alertas heredadas en códigos base existentes, los Security Managers utilizan **campañas de seguridad (security campaigns)**.

## Ejecutar campañas de seguridad a escala

Las **campañas de seguridad** permiten a los Organization Owners y Security Managers agrupar alertas abiertas relacionadas entre múltiples repositorios en una iniciativa de remediación con límite de tiempo, asignar responsables claros y ayudar a los desarrolladores a corregir lotes rápidamente con **Copilot Autofix**.

GitHub aplica dos límites operativos estrictos en las campañas de seguridad:

| Parámetro de campaña | Límite aplicado | Implicación operativa |
|---|---|---|
| **Máximo de alertas por campaña** | **1,000 alertas** | Acota filtros por CWE, ID de regla, gravedad, equipo o `autofix:supported` cuando la deuda supera 1,000 |
| **Máximo de campañas activas** | **10 campañas activas** por organización | Cierra o elimina campañas completadas antes de lanzar nuevas oleadas |

Cada campaña de seguridad requiere:

1. **Alcance y selección**: Filtrar desde **Security Overview** (por ejemplo, `severity:critical,high` o `cwe:89` o plantillas integradas como *SQL Injection* o *High-confidence Autofixable alerts*) cubriendo hasta 1,000 alertas en los repositorios seleccionados.
2. **Gestores de campaña y fecha límite**: Asignar uno o más gestores de campaña como puntos de contacto y definir una fecha objetivo para que los líderes de ingeniería planifiquen capacidad del sprint.
3. **Ejecución por desarrolladores**: Los equipos de repositorio ven un banner específico de campaña dentro de su pestaña **Security** y pueden generar pull requests de Autofix para varias alertas a la vez (o asignar alertas a **Agentic Autofix** donde esté habilitado) en lugar de corregir un archivo por sprint.
4. **Seguimiento del progreso**: Security Overview muestra el porcentaje de avance (`Fixed`, `Dismissed`, `In progress`, `Open`) entre repositorios sin requerir exportaciones manuales en hojas de cálculo.

:::exam-lens Campañas de seguridad frente a rulesets de PR
En GH-500, distingue entre **prevenir alertas nuevas** y **reducir deuda de alertas existente**. Los **code scanning protection rulesets** aplican umbrales de gravedad en pull requests entrantes. Las **security campaigns** agrupan hasta **1,000** alertas abiertas existentes (con hasta **10** campañas activas) entre repositorios con fechas límite, contactos responsables y flujos de Autofix para remediar la deuda histórica.
:::

## Clasificación masiva, descarte automático y excepciones documentadas

Los flujos de alertas con alto volumen acumulan ruido predecible procedente de directorios de pruebas, dependencias solo de desarrollo o patrones arquitectónicos aceptados. Gestionarlos de forma coherente evita la fatiga de alertas preservando una pista de auditoría.

Para **Supply Chain Security (Dependabot)**, GitHub ofrece **reglas de auto-clasificación de alertas de Dependabot (Dependabot alert auto-triage rules)** (incluidas reglas preestablecidas de GitHub y reglas personalizadas de organización). Las reglas de auto-triage descartan automáticamente alertas de bajo riesgo que cumplen criterios explícitos, como vulnerabilidades que afectan **únicamente a dependencias de desarrollo** (`scope: development`) o avisos bajos/medios que cumplen condiciones estrictas, y pueden restringir los PRs automáticos de Dependabot security updates a objetivos de alta prioridad.

Para **Code Security (CodeQL y SARIF)**, la clasificación masiva opera desde la pestaña **Security** o mediante la **Code Scanning REST API** (`PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}`). Aplica siempre dos estándares de documentación al descartar alertas en lote:

1. **Usa el `dismissed_reason` exacto**: Elige `used in tests`, `won't fix` o `false positive` con precisión en lugar de usar `false positive` por defecto para todo descarte.
2. **Exige un `dismissed_comment` significativo**: Registra el ID de ticket, el control compensatorio o la nota de verificación (por ejemplo, `"Verified mock fixture only under tests/fixtures; excluded from prod bundle per SEC-412"`). Los scripts automatizados y los Security Managers deben auditar periódicamente los descartes masivos en Security Overview y en el registro de auditoría de la organización.

:::warning Nunca descartes automáticamente a ciegas alertas críticas o altas de producción
Escribir un script cron que descarte automáticamente todas las alertas con más de 90 días o todas las alertas de un nivel de gravedad destruye la visibilidad del riesgo y viola los controles de auditoría de cumplimiento. Automatiza el descarte únicamente para categorías verificadas no explotables y claramente acotadas (como reglas de dependencias solo de desarrollo o datos de prueba verificados fuera de producción) con comentarios explícitos.
:::

Practica clasificar alertas y documentar un descarte válido en lote usando `gh api` en la terminal guiada a continuación.

```oca-lab
{
  "id": "ghs-l-5-2-gh-api-triage",
  "type": "terminal",
  "guidedCLI": true,
  "hostTitle": "secops@audit-ws: ~ (gh CLI)",
  "envBadge": "GitHub CLI",
  "promptText": "secops@audit-ws:~$",
  "inputLabel": "Entrada de comando GitHub CLI",
  "placeholder": "Ingresa el comando gh api para este paso...",
  "welcome": "GitHub CLI v2.65 autenticada en la org 'acme-fintech'.\nRepositorio objetivo: acme-fintech/checkout-api\nCompleta las tres tareas de clasificación de alertas en orden.",
  "title": "Clasificar y descartar una alerta de datos de prueba con gh api",
  "prompt": "Usa gh api para listar alertas críticas abiertas de code scanning, inspeccionar las instancias de la alerta #42 y descartar la alerta #42 como 'used in tests' con un motivo documentado.",
  "trademark": "Simulación en el navegador basada en la documentación de GitHub. GitHub y GitHub Advanced Security son marcas comerciales de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "tasks": [
    {
      "id": "list-critical",
      "prompt": "Lista las alertas críticas abiertas de code scanning en acme-fintech/checkout-api",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts?state=open&severity=critical",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts\\?state=open&severity=critical$"
      ],
      "output": "[{\"number\":42,\"rule\":{\"id\":\"js/sql-injection\",\"security_severity_level\":\"critical\"},\"most_recent_instance\":{\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19}}}]",
      "diagnostics": [
        {
          "match": "state=open",
          "why": "Incluye ambos parámetros de consulta state=open y severity=critical en /repos/acme-fintech/checkout-api/code-scanning/alerts."
        }
      ]
    },
    {
      "id": "get-instances",
      "prompt": "Lista todas las instancias por rama de la alerta de code scanning #42",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances$"
      ],
      "output": "[{\"ref\":\"refs/heads/main\",\"state\":\"open\",\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19,\"end_line\":19}}]",
      "diagnostics": [
        {
          "match": "alerts/42",
          "why": "Consulta el subrecurso /instances en la alerta 42 para verificar cada referencia y ruta afectada."
        }
      ]
    },
    {
      "id": "dismiss-alert",
      "prompt": "Descarta la alerta #42 mediante PATCH con state=dismissed, dismissed_reason='used in tests' y un dismissed_comment",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api -X PATCH /repos/acme-fintech/checkout-api/code-scanning/alerts/42 -f state=dismissed -f dismissed_reason='used in tests' -f dismissed_comment='Mock fixture only, excluded from build'",
      "accept": [
        "^gh\\s+api\\s+(-X|--method)\\s+PATCH\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42\\b.*state=dismissed.*dismissed_reason=[\"']?used in tests[\"']?.*dismissed_comment="
      ],
      "output": "{\"number\":42,\"state\":\"dismissed\",\"dismissed_reason\":\"used in tests\",\"dismissed_comment\":\"Mock fixture only, excluded from build\"}",
      "diagnostics": [
        {
          "match": "PATCH",
          "why": "Incluye -f state=dismissed, -f dismissed_reason='used in tests' y -f dismissed_comment='...'."
        }
      ]
    }
  ]
}
```

## Diseñar flujos de clasificación sostenibles y niveles de SLA

Las grandes deudas acumuladas de alertas rara vez se reducen solo con sprints puntuales de limpieza. Los equipos de operaciones de seguridad combinan **protection rulesets** (para detener nuevas regresiones en pull requests) con **SLA de remediación por niveles** vinculados a la explotabilidad y la exposición. Una cadencia operativa práctica agrupa las alertas en tres colas:

1. **Contención inmediata (24 a 72 horas)**: Secretos válidos de producción expuestos detectados por Secret Protection, alertas Critical de Dependabot en servicios expuestos a internet con puntuaciones EPSS altas y hallazgos Critical de CodeQL en endpoints accesibles externamente.
2. **Cola de campañas programadas (7 a 30 días)**: Patrones de code scanning de gravedad alta repetidos en múltiples servicios, agrupados en **security campaigns** específicas por debajo del límite de 1,000 alertas por campaña para que cada equipo propietario reciba una fecha límite clara, guía de remediación y sugerencias de pull requests de Copilot Autofix.
3. **Higiene guiada por políticas (trimestral)**: Alertas de mantenibilidad de bajo riesgo, dependencias verificadas solo de desarrollo cubiertas por reglas de auto-triage de Dependabot y datos de prueba documentados cerrados con valores estructurados de `dismissed_reason` (`used in tests`, `false positive` o `won't fix`) más un comentario de auditoría que referencie el ticket de control.

Revisa cada mes las tasas de descarte en Security Overview. Un repunte brusco en cierres como `won't fix` o `false positive` dentro de un equipo suele indicar una suite de consultas ruidosa que requiere ajuste o falta de orientación para los desarrolladores, no una reducción real del riesgo.

:::predict Predice antes de comprobar: tu equipo de seguridad selecciona 1,450 alertas abiertas de XSS de gravedad High en 60 repositorios dentro de Security Overview y hace clic en **Create security campaign**. ¿Creará GitHub una única campaña con las 1,450 alertas?
**No.** Una sola campaña de seguridad admite como máximo **1,000 alertas**. Debes acotar el filtro (por ejemplo, dividir por equipo de la organización, grupo de repositorios o `autofix:supported`) en dos campañas separadas, manteniéndote dentro del límite organizacional de **10 campañas activas**.
:::

Volviendo a la deuda empresarial de 2,400 alertas, el equipo de seguridad habilita un ruleset de protección de code scanning que bloquea nuevas alertas de seguridad **High or higher** en `main`, configura reglas de auto-triage de Dependabot para alertas verificadas solo de desarrollo, documenta exclusiones de datos de prueba mediante `used in tests` y lanza **campañas de seguridad** acotadas (por debajo de 1,000 alertas cada una) emparejadas con Copilot Autofix para reducir los 380 hallazgos críticos y altos.
