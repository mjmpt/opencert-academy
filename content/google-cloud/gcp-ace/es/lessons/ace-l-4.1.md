---
id: ace-l-4.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.1]
lang: es
title: "Fundamentos de IAM: principales, roles, políticas y mínimo privilegio"
summary: "Conceda acceso con políticas de permiso: principales, roles básicos, predefinidos y personalizados, herencia y los comandos para leer y cambiar políticas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy", "principal"]
  - url: https://cloud.google.com/iam/docs/roles-overview
    title: "Roles and permissions (Google Cloud)"
    checked: 2026-11-23
    expect: ["basic", "predefined", "custom"]
  - url: https://cloud.google.com/iam/docs/granting-changing-revoking-access
    title: "Grant, change and revoke access (Google Cloud)"
    checked: 2026-11-23
    expect: ["policy"]
  - url: https://cloud.google.com/iam/docs/recommender-overview
    title: "IAM Recommender overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["recommender"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Una nueva analista de datos necesita ejecutar consultas en un proyecto y leer archivos de un bucket. La primera petición de su responsable es "hazla Editor, sin más". Una auditoría del trimestre pasado encontró a seis personas con el rol de Propietario en producción y a un contratista que seguía con acceso ocho meses después de irse. Concede exactamente lo que necesita la analista y establece un patrón que evite los hallazgos de la auditoría.
:::

## Principales, roles IAM y herencia de políticas
### El modelo de IAM

Identity and Access Management responde a una pregunta: **quién** puede hacer **qué** sobre **qué recurso**. Una **política de permiso** se asocia a un recurso (organización, carpeta, proyecto o un recurso específico de un servicio, como un bucket) y contiene **vinculaciones**. Una vinculación empareja un **rol** con una lista de **principales**. Un **rol** es una colección de **permisos**, y un permiso como `storage.objects.get` es lo que comprueba la API.

Los principales incluyen:

| Principal | Notas |
|---|---|
| Cuenta de Google (usuario) | La identidad de Google de una persona |
| Grupo de Google | Preferido para el acceso humano |
| Cuenta de servicio | Una identidad para cargas de trabajo (lección 4.2) |
| Dominio de Cloud Identity o de Workspace | Todas las personas del dominio |
| Identidades de grupos de identidades de personal y de carga de trabajo | Identidades externas mediante federación |
| `allUsers`, `allAuthenticatedUsers` | Cualquiera, o cualquiera con una cuenta de Google. Rara vez es apropiado |

### Tipos de roles

| Tipo | Descripción | Recomendación |
|---|---|---|
| **Básicos** (Owner, Editor, Viewer) | Roles muy amplios que abarcan casi todos los servicios | Evitar en producción |
| **Predefinidos** | Roles detallados mantenidos por Google para un servicio, por ejemplo `roles/storage.objectViewer` | Opción predeterminada |
| **Personalizados** | Roles que usted define a partir de un conjunto de permisos elegido, a nivel de proyecto u organización | Cuando ningún rol predefinido encaja, asumiendo el mantenimiento |

Google actualiza los roles predefinidos a medida que evolucionan los servicios. Los personalizados no se actualizan, así que un permiso nuevo que necesite una función debe añadirlo usted. Los roles personalizados tienen una fase de lanzamiento y un límite en el número de permisos.

### Herencia

Las políticas se **heredan hacia abajo**: un rol concedido en una organización se aplica a cada carpeta, proyecto y recurso que haya debajo. El acceso efectivo es la unión de las políticas desde el recurso hasta la organización. La forma de dar menos acceso es conceder en un nivel inferior, no intentar restar en un nivel inferior. Use las **políticas de denegación de IAM** (lección 4.1b) para bloquear permisos de forma explícita.

### Herramientas de mínimo privilegio

**IAM Recommender** sugiere quitar los roles que un principal no ha usado en los últimos 90 días, y muestra roles de sustitución que cubren el uso observado. **Policy Troubleshooter** explica por qué un principal puede o no realizar una acción. **Policy Analyzer** responde a "quién puede acceder a este recurso" y "a qué puede acceder este usuario". Los registros de auditoría de Actividad de administración registran cada cambio de política.

### Dónde se pueden conceder roles

Las políticas de permiso de IAM se pueden asociar a la organización, a las carpetas, a los proyectos y a muchos niveles de recursos individuales, como un bucket de Cloud Storage o un tema de Pub/Sub. Las políticas se heredan hacia abajo: un rol concedido en una carpeta se aplica a cada proyecto que contenga. Conceda en el nivel más bajo que cumpla la necesidad, y prefiera grupos frente a usuarios individuales, para que las altas y las bajas se gestionen en un solo lugar.

## Conceder privilegios mínimos en la jerarquía

Dé a la analista solo permisos de consulta de BigQuery en un proyecto y acceso de lectura a un bucket. Use un grupo, para que la siguiente analista se una al grupo sin cambiar la política:

```bash
gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.jobUser"

gcloud projects add-iam-policy-binding ecom-data-dev-4823 \
  --member="group:data-analysts@retail.example" --role="roles/bigquery.dataViewer"

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="group:data-analysts@retail.example" --role="roles/storage.objectViewer"
```

`roles/bigquery.jobUser` permite al grupo ejecutar trabajos de consulta, y `roles/bigquery.dataViewer` le permite leer los datos de las tablas. Ninguno le permite cambiar los conjuntos de datos. Compruebe lo que se ha configurado:

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" \
  --filter="bindings.members:group:data-analysts@retail.example" \
  --format="table(bindings.role)"
```

Averigüe por qué se deniega el acceso a un usuario. Policy Troubleshooter está en la consola, y la CLI ofrece la misma comprobación:

```bash
gcloud policy-troubleshoot iam //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 \
  --principal-email=ana@retail.example --permission=bigquery.jobs.create
```

Revise el contenido de los roles antes de elegir:

```bash
gcloud iam roles describe roles/bigquery.dataViewer --format="value(includedPermissions)"
gcloud iam list-testable-permissions //cloudresourcemanager.googleapis.com/projects/ecom-data-dev-4823 --filter="name:bigquery.jobs"
```

Cree un rol personalizado solo cuando haga falta. Defina los permisos en YAML y créelo en el proyecto:

```bash
cat > analyst-role.yaml <<'EOF'
title: "Report Runner"
description: "Run queries and view results, no writes"
stage: GA
includedPermissions:
- bigquery.jobs.create
- bigquery.tables.getData
- bigquery.tables.get
- bigquery.datasets.get
EOF
gcloud iam roles create reportRunner --project=ecom-data-dev-4823 --file=analyst-role.yaml
```

Revoque el acceso cuando alguien se va quitándolo del grupo, y revise los roles con Recommender:

```bash
gcloud recommender recommendations list --project=ecom-data-dev-4823 --location=global \
  --recommender=google.iam.policy.Recommender --format="table(name,primaryImpact.category,stateInfo.state)"
```

En Terraform, prefiera `google_project_iam_member` (añade un miembro) frente a `google_project_iam_binding` (sustituye a todos los miembros del rol), y nunca `google_project_iam_policy` salvo que gestione toda la política, porque puede dejarle fuera.

### Evitar los hallazgos de la auditoría

| Hallazgo | Solución |
|---|---|
| Seis Propietarios en producción | Usar roles predefinidos mediante grupos; mantener una o dos cuentas de Propietario de emergencia bajo monitorización |
| Un excontratista sigue con acceso | Quitarlo del grupo mediante el ciclo de vida de identidades; usar condiciones con caducidad para el acceso temporal |
| Concesiones individuales por todas partes | Conceder a grupos y gestionar la pertenencia en el proveedor de identidad |
| Roles que nunca se revisan | Programar revisiones con Recommender y Policy Analyzer |

Registre cada concesión con una referencia a un ticket, para que las revisiones posteriores vean por qué un grupo tiene un rol y quién lo aprobó.

```oca-lab
{
  "id": "ace-l-4-1-iam-least-priv",
  "type": "policy",
  "title": "Auditoría de menor privilegio en Cloud IAM",
  "prompt": "Habilite solo los enlaces mínimos para que el grupo CI lea objetos en staging y consulte logs, bloqueando eliminación y setIamPolicy.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "rules": [
    {
      "id": "iam-obj-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-log-viewer",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "enabled": false
    },
    {
      "id": "iam-legacy-admin",
      "effect": "ALLOW",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "enabled": true
    },
    {
      "id": "iam-deny-owner",
      "effect": "DENY",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Leer artefacto en bucket staging",
      "subject": "group:ci-readers",
      "action": "storage.objects.get",
      "resource": "bucket/staging-artifacts",
      "expect": "ALLOW",
      "explain": "Storage Object Viewer permite leer objetos en staging-artifacts."
    },
    {
      "label": "Ver entradas en Cloud Logging",
      "subject": "group:ci-readers",
      "action": "logging.logEntries.list",
      "resource": "project/ecom-dev",
      "expect": "ALLOW",
      "explain": "Habilite Logs Viewer (logging.logEntries.list) para diagnóstico."
    },
    {
      "label": "Eliminar artefacto en staging",
      "subject": "group:ci-readers",
      "action": "storage.objects.delete",
      "resource": "bucket/staging-artifacts",
      "expect": "DENY",
      "explain": "Elimine el permiso heredado amplio de borrado."
    },
    {
      "label": "Modificar política IAM del proyecto",
      "subject": "group:ci-readers",
      "action": "resourcemanager.projects.setIamPolicy",
      "resource": "project/ecom-dev",
      "expect": "DENY",
      "explain": "Nunca conceda setIamPolicy a grupos de solo lectura."
    }
  ]
}
```

## Puntos críticos operativos

- **Conceder Editor para desbloquear a alguien.** Abarca casi todos los servicios. Busque el rol predefinido concreto.
- **Conceder a nivel de organización cuando la necesidad es un único proyecto.** La herencia extiende la concesión a todo.
- **Suponer que una concesión en un nivel inferior puede reducir el acceso.** Las políticas de permiso solo suman.
- **Usar `allAuthenticatedUsers`.** Significa cualquiera con una cuenta de Google, no su empresa.
- **Sustituir una vinculación de rol completa.** `set-iam-policy` y las vinculaciones de Terraform pueden eliminar miembros que usted olvidó.
- **Roles personalizados con permisos obsoletos.** Revíselos cuando cambien los servicios.

:::warning Los roles básicos Owner, Editor y Viewer son demasiado amplios para producción
Prefiera **roles predefinidos**, como `roles/storage.objectViewer` o `roles/logging.logWriter`, limitados al recurso o proyecto exacto que se necesita. Reserve los **roles personalizados** para excepciones acotadas cuando ningún rol predefinido encaje. Conceda roles de IAM a **Google Groups**, no a direcciones de correo de usuarios individuales.
:::

:::predict Un desarrollador tiene `roles/viewer` en la carpeta y recibe `roles/storage.objectAdmin` en un bucket de desarrollo de un proyecto dentro de esa carpeta. ¿Qué permisos efectivos tiene en el bucket?
Las políticas de permiso de IAM son **aditivas y se heredan hacia abajo**. El desarrollador obtiene la unión de `roles/viewer` (heredado de la carpeta) y `roles/storage.objectAdmin` (concedido en el bucket).
:::

:::exam-lens Qué evalúa el examen
- Elija el rol predefinido más restringido que cumpla un requisito.
- Decida el nivel correcto de la jerarquía para una concesión.
- Explique la herencia y la unión de las políticas.
- Use Policy Troubleshooter y Recommender para entender y reducir accesos.
- Elija roles personalizados solo cuando ningún rol predefinido encaje.
:::
