---
id: cdl-l-5.1b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: es
title: "Identidad y operaciones de seguridad: autenticación, autorización, auditoría, IAM y términos de SecOps"
summary: "Cómo se diferencian la autenticación, la autorización y la auditoría, cómo funcionan la autenticación multifactor y la verificación en dos pasos, cómo IAM aplica el privilegio mínimo y los términos de operaciones de seguridad postura, inteligencia de amenazas y respuesta a amenazas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["IAM", "role", "principal"]
  - url: https://cloud.google.com/iam/docs/using-iam-securely
    title: "Use IAM securely (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Audit Logs", "Admin Activity"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
  - url: https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access
    title: "Troubleshoot IAM permissions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Policy Troubleshooter", "Access state", "Deny rules"]
  - url: https://cloud.google.com/sql/docs/mysql/audit-logging
    title: "Cloud SQL for MySQL audit logging (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["cloudsql.backupRuns.delete", "Admin activity"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Context-aware access"]
  - url: https://cloud.google.com/sql/docs/postgres/pg-audit
    title: "Audit for PostgreSQL using pgAudit (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["pgaudit.log", "Data Access audit logs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tres hallazgos de auditoría: doce Owners, excontratistas y respaldo borrado sin rastro
Un auditor externo revisa el entorno de Google Cloud de una empresa de software y emite tres hallazgos prioritarios: doce ingenieros conservan el rol amplio **Owner** en producción "por comodidad", dos contratistas retirados aún poseen credenciales activas y nadie logra identificar quién borró un respaldo crítico de base de datos el mes pasado. El CISO abre un ticket abarcando los tres pilares: **autenticación**, **autorización** y **auditoría**.
:::

## Autenticación, autorización y auditoría comparadas

| Pilar de seguridad | Pregunta central | Mecanismo en Google Cloud |
|---|---|---|
| **Autenticación** | Quién es usted? | Inicio de sesión Google con **MFA / verificación en 2 pasos (2SV)** o llaves FIDO2 |
| **Autorización** | Qué puede hacer? | Políticas **Cloud IAM** que vinculan principales, roles y recursos |
| **Auditoría** | Qué hizo realmente? | **Cloud Audit Logs** (Admin Activity, Data Access, System Event, Policy Denied) |

| Tipo de rol IAM | Ejemplos | Recomendación productiva |
|---|---|---|
| **Roles básicos** | `Owner`, `Editor`, `Viewer` | Demasiado amplios; evitar en producción (solo break-glass) |
| **Roles predefinidos** | `Cloud SQL Client`, `Storage Object Viewer` | Mantenidos por Google; opción preferida de privilegio mínimo |
| **Roles personalizados** | Lista precisa elegida por usted | Solo cuando los predefinidos aún otorguen demasiado |

Asigne roles siempre a **grupos** (nunca a personas individuales) y dedique cuentas de servicio específicas con credenciales efímeras para aplicaciones.

### Lea una decisión de acceso de IAM en Policy Troubleshooter

Para el ticket del hospital, abra Policy Troubleshooter. Elija Manual, indique el principal, el nombre completo del recurso y el permiso, y seleccione Check access. Las dos capturas oficiales muestran ejemplos distintos de Google. Úselas para ver qué decisión y qué regla conviene registrar.

```oca-walkthrough
{
  "id": "cdl-l-5-1b-iam-troubleshooter",
  "mode": "screen",
  "platform": "Google Cloud console: Policy Troubleshooter",
  "title": "Lea una decisión de acceso de IAM en Policy Troubleshooter",
  "trademark": "Google publicó estas capturas. Se reproducen sin modificaciones de acuerdo con sus directrices para materiales didácticos. El resaltado se muestra en una capa aparte. Google Cloud is a trademark of Google LLC.",
  "steps": [
    {
      "label": "Abra Tell me more",
      "img": "/static/course/gcp-cdl/iam-access-state.webp",
      "alt": "Abra Tell me more",
      "hotspots": [
        {
          "x": 78.68217054,
          "y": 58.68544601,
          "w": 12.1124031,
          "h": 15.02347418
        }
      ],
      "note": "En este ejemplo, el límite de acceso de la identidad impide el acceso. El resultado verde de Deny indica que ninguna política de denegación bloqueó la solicitud. El resultado final sigue siendo Cannot access."
    },
    {
      "label": "Abra See deny rule de la primera fila",
      "img": "/static/course/gcp-cdl/iam-deny-rules.webp",
      "alt": "Abra See deny rule de la primera fila",
      "hotspots": [
        {
          "x": 81.96125908,
          "y": 48.97435897,
          "w": 12.34866828,
          "h": 6.92307692
        }
      ],
      "note": "Este ejemplo distinto muestra una denegación explícita en la primera fila. Abra la regla para verificar el principal y el permiso. Una fila Unknown indica que le falta evidencia para evaluar esa regla."
    }
  ]
}
```

Registre el principal, el recurso, el permiso y la hora en el ticket. Para la investigación de la copia de seguridad, confirme por separado en Cloud Audit Logs lo que sucedió. En Logs Explorer, aplique el filtro del método de eliminación de Cloud SQL indicado abajo. La consulta es de solo lectura.

```text
log_id("cloudaudit.googleapis.com/activity")
protoPayload.methodName="cloudsql.backupRuns.delete"
```

Google publicó estas capturas. Se reproducen sin modificaciones de acuerdo con sus directrices para materiales didácticos. El resaltado se muestra en una capa aparte. ([Google Policy Troubleshooter documentation](https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access), [Google screenshot guidance](https://about.google/brand-resource-center/guidance/)).

## Cloud Audit Logs, zero trust y términos clave de SecOps

**Cloud Audit Logs** generan visibilidad inmutable dentro de Cloud Logging:

- **Admin Activity logs**: cambios de configuración y ediciones IAM (siempre activos, sin configuración adicional).
- **Data Access logs**: lecturas y escrituras de operaciones compatibles. BigQuery los registra de forma predeterminada. En la mayoría de los demás servicios debe habilitarlos.
- **System Event logs**: mantenimiento automatizado de Google (como migración en vivo de VMs), útil para distinguir eventos del proveedor frente a cambios propios.
- **Policy Denied logs**: peticiones bloqueadas por reglas **IAM deny** u **Organization Policies**, revelando scripts mal configurados o intentos de movimiento lateral.

## Higiene IAM por grupos y disciplina en cuentas de servicio

Administrar permisos usuario por usuario colapsa en cuanto el equipo supera una docena de personas. Vincule **roles de Cloud IAM** a **grupos** sincronizados con su proveedor de identidad corporativo:

- **Incorporación ágil**: agregar un nuevo empleado a `group:eng-prod-viewers` asigna exactamente la línea base aprobada en todos los proyectos relevantes.
- **Transferencias seguras**: cambiar de equipo reemplaza membresías con limpieza, evitando acumulación silenciosa de permisos (**privilege creep**).
- **Bajas confiables**: deshabilitar la cuenta corporativa revoca consola, tokens CLI y permisos heredados tras propagarse los cambios de identidad y de grupo.
- **Revisiones rápidas**: los gerentes certifican membresías de grupo cada trimestre en vez de auditar cientos de líneas por proyecto.

Para aplicaciones no humanas, asigne a cada servicio Cloud Run o Dataflow su propia **cuenta de servicio dedicada** de privilegio mínimo en lugar de la cuenta predeterminada amplia, prefiriendo federación de identidades de carga de trabajo sobre archivos JSON estáticos descargados en portátiles o servidores CI.

## Zero trust con BeyondCorp e Identity-Aware Proxy

En una aplicación HTTP del hospital protegida por IAP, la plataforma identifica al usuario que solicita acceso y evalúa la política IAM de esa aplicación. Los requisitos del dispositivo y la ubicación dependen de los niveles context-aware configurados. Configure la aplicación y su red para que se acceda por la ruta prevista.

Los tres términos **SecOps** esenciales son **postura de seguridad** (fuerza global de configuraciones y riesgos medida en **Security Command Center**), **inteligencia de amenazas** (TTPs e IOCs accionables) y **respuesta a amenazas** (investigación, contención, erradicación, recuperación y lecciones aprendidas). Monitoree mensualmente tres KPIs de identidad: conteo de roles básicos (`Owner`/`Editor`) activos en producción (meta: cero fuera de break-glass), porcentaje de cuentas humanas con **2SV o llaves FIDO2** (meta: 100%) y días necesarios para revocar contratistas (meta: cero). Ensaye dos veces al año búsquedas rápidas en **Cloud Audit Logs** para responder quién cambió IAM y cuándo en menos de cinco minutos.

## Controles prácticos de autenticación, MFA y cuentas de emergencia

Las contraseñas solas no resisten el phishing moderno. Exija **verificación en 2 pasos (2SV)** en toda la organización y priorice **llaves físicas de seguridad FIDO2** para administradores privilegiados, ya que vinculan criptográficamente la respuesta al dominio legítimo e impiden el robo de códigos. Para proteger la continuidad operativa ante un fallo accidental de políticas, conserve una o dos cuentas **break-glass** aisladas en una caja fuerte física, exentas de bloqueos rutinarios pero vigiladas con alertas inmediatas de máxima prioridad en cada intento de acceso.

Cuando revise roles personalizados y predefinidos, documente exactamente qué necesidad laboral justifica cada permiso y asigne fechas de expiración automática para accesos temporales de consultores o soporte externo. Así el principio de privilegio mínimo se mantiene vigente durante toda la vida del entorno.

Recuerde además la separación clara entre **autenticación** (verificar identidad con 2SV o llaves FIDO2), **autorización** (evaluar vínculos **IAM** de grupos y roles predefinidos) y **auditoría** (revisar **Cloud Audit Logs** para demostrar cumplimiento y detectar anomalías a tiempo). Coordinar los tres pilares en conjunto reduce significativamente el riesgo de accesos indebidos y acelera las respuestas ante incidentes de seguridad.

## Cierre de los tres hallazgos de auditoría

```text
Hallazgo 1 (12 propietarios en producción):
  Eliminar las vinculaciones individuales de roles/owner
  Vincular group:eng-prod-viewers -> roles/cloudsql.viewer
  Vincular group:eng-oncall       -> roles operativos predefinidos y acotados de Cloud SQL/Run
  Mantener 1 cuenta Owner de emergencia protegida con llaves de seguridad FIDO2 + alerta

Hallazgo 2 (Excontratistas activos):
  Inhabilitar de inmediato las cuentas de quienes se fueron; vincular la baja de RR. HH. con la eliminación del grupo
  Aplicar verificación en 2 pasos en toda la organización

Hallazgo 3 (Falta el rastro de eliminación de copias de seguridad):
  Consultar los registros de Admin Activity -> se encuentran principal, IP y marca de tiempo en < 2 minutos
  Habilitar registros de auditoría de Data Access en bases de datos de producción + revisión trimestral de acceso
```

El [rol Cloud SQL Viewer](https://docs.cloud.google.com/iam/docs/roles-permissions/cloudsql) permite al grupo consultar la configuración de las instancias. No incluye `cloudsql.instances.connect` ni `cloudsql.instances.login`. Apruebe por separado la conexión, el inicio de sesión y los privilegios de SQL.

:::predict Un ingeniero pregunta: "La autenticación con 2SV funcionó, por qué Cloud SQL rechazó mi borrado?".
La **autenticación** solo confirmó *quién* inició sesión; la **autorización (Cloud IAM)** rechazó la acción porque el principal carecía del permiso bajo **privilegio mínimo**.
:::

:::warning Evite roles básicos y vínculos individuales en producción
Otorgar `Owner` o `Editor` a personas individuales genera privilegios huérfanos y fallos de auditoría. Vincule **roles predefinidos o personalizados** únicamente a **grupos**, exija **2SV** y active **Data Access logs**.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-5.1b
Distinga **autenticación**, **autorización** y **auditoría**. Identifique **principales, roles y recursos IAM**, **zero trust (BeyondCorp / IAP)**, los cuatro tipos de **Cloud Audit Logs** y los términos **postura**, **inteligencia de amenazas** y **respuesta a amenazas**.
:::
