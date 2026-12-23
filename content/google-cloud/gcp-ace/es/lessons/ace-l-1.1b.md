---
id: ace-l-1.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: es
title: "Habilitar API, cuotas, la CLI de gcloud y el primer acceso"
summary: "Prepare un proyecto nuevo para trabajar: habilite API, revise cuotas, use configuraciones de gcloud y conceda los primeros roles a grupos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/service-usage/docs/enable-disable
    title: "Enabling and disabling services (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud services enable"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["quota"]
  - url: https://cloud.google.com/sdk/gcloud/reference/config/configurations/create
    title: "gcloud config configurations create (Google Cloud)"
    checked: 2026-11-23
    expect: ["configurations"]
  - url: https://cloud.google.com/shell/docs
    title: "Cloud Shell documentation (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud shell"]
  - url: https://docs.cloud.google.com/iam/docs/conditions-overview
    title: "Overview of IAM Conditions"
    checked: 2026-12-23
    expect: ["legacy basic roles"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/projects/add-iam-policy-binding
    title: "gcloud projects add-iam-policy-binding reference"
    checked: 2026-12-23
    expect: ["--condition"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/compute/regions/describe
    title: "gcloud compute regions describe reference"
    checked: 2026-12-23
    expect: ["regions describe"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El proyecto `ecom-web-dev-4822` ya existe. Un desarrollador intenta crear un clúster de GKE y recibe un error que indica que la API de Kubernetes Engine no se ha usado en el proyecto. Más tarde, el mismo desarrollador encuentra un error de cuota al crear una segunda VM grande en `europe-west4`. Por último, tres contratistas necesitan acceso de lectura durante dos semanas. Tiene que explicar cada problema, resolverlo y establecer un patrón de trabajo para el equipo.
:::

## APIs, cuotas y configuración inicial de CLI
### Las API se habilitan por proyecto

Casi todos los productos de Google Cloud se exponen como una API, como `compute.googleapis.com` o `container.googleapis.com`. Un proyecto debe tener la API **habilitada** antes de que pueda usarla. Habilitar una API no tiene coste por sí mismo, pero es necesaria antes de que se puedan crear y facturar recursos. Los permisos de IAM por sí solos no bastan: una persona con el rol de Propietario sigue recibiendo un error `SERVICE_DISABLED` hasta que la API esté activada.

```bash
gcloud services list --available --filter="name:compute"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services list --enabled
```

Habilitar necesita el permiso `serviceusage.services.enable`, que incluye el rol Service Usage Admin. En entornos muy restringidos, un equipo de plataforma habilita las API por usted mediante Terraform, con `google_project_service`. Deshabilitar una API de la que dependen otros servicios falla a menos que pase `--force`, y puede eliminar recursos, así que lea la advertencia.

### Cuotas y límites

Las cuotas limitan cuánto de un recurso puede usar un proyecto, para protegerte de un uso descontrolado y a Google de sorpresas de capacidad. Hay cuotas de frecuencia (peticiones por minuto) y cuotas de asignación (por ejemplo, CPU en una región). Una cuota es por proyecto y, a menudo, por región. Los aumentos de cuota se solicitan desde la página **Cuotas y límites del sistema** de la consola o desde la API de Cloud Quotas, y un **ajustador** de cuotas puede subir algunos límites automáticamente a medida que crece el uso. Una cuota es distinta de un **límite del sistema**, que es un límite técnico rígido y no se puede aumentar.

Cuando una operación falla con `QUOTA_EXCEEDED` o con "Quota 'CPUS' exceeded", lo correcto es comprobar qué cuota y en qué región, y después solicitar un aumento o colocar la carga de trabajo en otra región. Eliminar recursos sin uso también libera cuota.

### La CLI de gcloud y Cloud Shell

`gcloud` es la herramienta de línea de comandos para la mayoría de los servicios. Guarde los ajustes en **configuraciones**: conjuntos con nombre de propiedades como la cuenta, el proyecto, la región y la zona predeterminadas. Si trabaja con varios proyectos, cree una configuración por proyecto para no ejecutar un comando contra el equivocado.

```bash
gcloud config configurations create dev-4822
gcloud config set account dev.lead@retail.example
gcloud config set project ecom-web-dev-4822
gcloud config set compute/region europe-west4
gcloud config set compute/zone europe-west4-a
gcloud config configurations list
gcloud config configurations activate dev-4822
```

**Cloud Shell** es una terminal en el navegador con gcloud, Terraform y otras herramientas ya instaladas y autenticada con su cuenta. Incluye un directorio personal persistente, así que los scripts que guarda allí sobreviven entre sesiones. Es útil para trabajos rápidos desde cualquier equipo. Para la automatización, use una cuenta de servicio y la CLI instalada en su sistema de CI.

### Primer acceso

Conceda roles predefinidos a **grupos** en la **carpeta** o el **proyecto** donde se hace el trabajo. Un grupo de contratistas podría tener `roles/compute.viewer` en el proyecto de desarrollo. El acceso por tiempo limitado usa una **condición** de IAM con una hora de caducidad (lección 4.1b), de modo que el acceso termina sin que nadie tenga que acordarse de quitarlo.

## Preparar un proyecto con gcloud

Esta es la rutina de configuración de un proyecto nuevo, que ejecuta una vez el ingeniero de plataforma.

```bash
# 1. Target the project
gcloud config set project ecom-web-dev-4822

# 2. Enable the APIs the team needs
gcloud services enable \
  compute.googleapis.com \
  container.googleapis.com \
  run.googleapis.com \
  logging.googleapis.com \
  monitoring.googleapis.com

# 3. Give the developer group edit access to compute only, and the contractors read access
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:developers@retail.example" --role="roles/compute.admin"
contractor_until="$(date -u -d '+14 days' +'%Y-%m-%dT%H:%M:%SZ')"
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:contractors@retail.example" --role="roles/compute.viewer" \
  --condition="expression=request.time < timestamp(\"${contractor_until}\"),title=contractor-2-weeks"

# 4. Inspect the member, role, and expiry.
gcloud projects get-iam-policy ecom-web-dev-4822 --flatten='bindings[]' \
  --format='table(bindings.role,bindings.members,bindings.condition.expression)'
```

En este ejemplo de Cloud Shell, los contratistas necesitan consultar recursos de Compute Engine en el proyecto de desarrollo. Use el rol predefinido `roles/compute.viewer`. IAM Conditions no admite el rol básico heredado Viewer. Calcule una vez la caducidad aprobada en UTC y reutilice ese valor si debe reintentar el cambio. Inspeccione la condición junto al rol y el miembro. Una concesión incondicional existente se aplica por separado.

El problema de cuota se trata por separado. Liste la cuota regional con `gcloud compute regions describe europe-west4`, lea el campo `quotas`, localice `CPUS` en su límite y después solicite un aumento en la consola o traslade la VM a `europe-west1`. Trasladarla es más rápido cuando la solicitud es urgente y la latencia lo permite.

La misma configuración de API en Terraform la mantiene reproducible:

```hcl
resource "google_project_service" "apis" {
  for_each = toset(["compute.googleapis.com", "container.googleapis.com", "run.googleapis.com"])
  project  = "ecom-web-dev-4822"
  service  = each.key
  disable_on_destroy = false
}
```

### Comparación rápida

| Mensaje del problema | Causa | Solución |
|---|---|---|
| La API no se ha usado en el proyecto | API no habilitada | `gcloud services enable` |
| Permiso denegado sobre el recurso | Falta un rol de IAM | Conceder un rol a un grupo |
| Restricción incumplida | Política de organización | Cambiar la política o el diseño |
| Cuota excedida | Límite del proyecto o de la región | Solicitar aumento o cambiar de región |

### Una rutina corta de diagnóstico

Cuando falla un despliegue en un proyecto nuevo, recorra siempre el mismo orden. Primero, lea el error exacto y anote si nombra una API, un permiso, una restricción o una cuota. Segundo, revise `gcloud config list` para confirmar que está con la cuenta y el proyecto previstos, porque la causa más habitual de un recurso que "no aparece" es un comando ejecutado en el proyecto equivocado. Tercero, ejecute `gcloud services list --enabled` y compárelo con los productos que necesita. Cuarto, compruebe su identidad con `gcloud auth list` y con el Policy Troubleshooter de la consola, que le explica por qué un principal tiene o no tiene un permiso sobre un recurso. Solo después de estos pasos debe pedir un rol o un aumento de cuota. Esta rutina ahorra tiempo porque cada paso descarta una clase entera de causas, y produce la evidencia que necesita un administrador antes de aprobar un cambio.

```oca-lab
{
  "id": "ace-l-1-1b-gcloud-setup",
  "type": "terminal",
  "title": "Habilitar APIs e inspeccionar cuotas del proyecto con gcloud",
  "prompt": "Confirme el proyecto activo de gcloud, habilite Compute Engine en la simulación y compruebe por qué ecom-web-dev-4822 no puede iniciar otra VM en europe-west4.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "promptText": "cloud-eng$",
  "hostTitle": "Laboratorio gcloud de proyecto",
  "envBadge": "Simulación gcloud CLI",
  "welcome": "Entorno Cloud Shell simulado para ecom-web-dev-4822. Consulte Hint para los comandos admitidos.",
  "helpText": "Hint muestra los comandos admitidos de gcloud config, services y compute regions. La consola utiliza respuestas simuladas.",
  "commands": {
    "gcloud config get-value project": "ecom-web-dev-4822",
    "gcloud services enable compute.googleapis.com": "Operation \"operations/acf.p2-4822\" finished successfully.",
    "gcloud services list --enabled": "NAME                              TITLE\ncompute.googleapis.com            Compute Engine API\nlogging.googleapis.com            Cloud Logging API\nmonitoring.googleapis.com         Cloud Monitoring API",
    "gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --flatten=\"quotas[]\" --format=\"table(quotas.metric,quotas.usage,quotas.limit)\"": "METRIC            USAGE  LIMIT\nCPUS              32.0   32.0\nDISKS_TOTAL_GB    96.0   2048.0\nIN_USE_ADDRESSES  0.0    8.0",
    "gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --format=\"value(quotas.metric)\"": "CPUS;DISKS_TOTAL_GB;IN_USE_ADDRESSES"
  },
  "tasks": [
    {
      "id": "proj",
      "prompt": "Confirme el Project ID activo en gcloud.",
      "hint": "gcloud config get-value project",
      "accept": [
        "^gcloud config get-value project$"
      ],
      "success": "Proyecto activo confirmado: ecom-web-dev-4822."
    },
    {
      "id": "enable",
      "prompt": "Habilite Compute Engine API en el proyecto activo.",
      "hint": "gcloud services enable compute.googleapis.com",
      "accept": [
        "^gcloud services enable compute\\.googleapis\\.com$"
      ],
      "success": "Compute Engine API habilitada correctamente."
    },
    {
      "id": "list",
      "prompt": "Liste todas las APIs habilitadas en el proyecto.",
      "hint": "gcloud services list --enabled",
      "accept": [
        "^gcloud services list --enabled$"
      ],
      "success": "Se verificaron las APIs de compute, logging y monitoring."
    },
    {
      "id": "quota",
      "prompt": "Examine el uso y los límites de las cuotas en europe-west4. Localice la métrica que explica por qué no se inició la VM.",
      "hint": "gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --flatten=\"quotas[]\" --format=\"table(quotas.metric,quotas.usage,quotas.limit)\"",
      "accept": [
        "^gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --flatten=\"quotas\\[\\]\" --format=\"table\\(quotas\\.metric,quotas\\.usage,quotas\\.limit\\)\"$"
      ],
      "success": "CPUS registra un uso de 32 con un límite de 32. Compare los requisitos de la VM con la cuota agotada antes de solicitar el aumento.",
      "diagnostics": [
        {
          "match": "^gcloud compute regions describe europe-west4 --project=ecom-web-dev-4822 --format=\"value\\(quotas\\.metric\\)\"$",
          "why": "El comando solo enumera los nombres. Compare el uso con el límite de cada cuota regional."
        }
      ]
    }
  ]
}
```

## Puntos críticos operativos

- **Tratar "permiso denegado" y "API no habilitada" como si fueran lo mismo.** Se parecen cuando se tiene prisa. Lea primero el código de error.
- **Usar la configuración equivocada.** Ejecutar `gcloud` contra un proyecto de producción porque nunca se cambió la configuración predeterminada es una caída clásica. Ponga a las configuraciones el nombre del proyecto y compruebe con `gcloud config list`.
- **Aumentar una cuota sin revisar el presupuesto.** Una cuota mayor permite gastar más. Acompaña las solicitudes con una alerta de presupuesto (lección 1.2).
- **Habilitar todas las API.** Cada API habilitada amplía la superficie de ataque y el alcance de la auditoría. Habilite solo lo que usa y use `disable_on_destroy` con cuidado en Terraform.
- **Compartir una credencial de usuario descargada en un servidor de compilación.** Use una cuenta de servicio asociada a la carga de trabajo (lección 4.2).
- **Conceder Propietario para desbloquear una situación.** Propietario y Editor son roles básicos y muy amplios. Use un rol predefinido limitado al trabajo.

:::warning No confunda habilitar una API con conceder permisos de IAM
Al habilitar `compute.googleapis.com`, la API queda disponible en el proyecto, pero los usuarios y las cuentas de servicio siguen necesitando roles de IAM adecuados para llamar a sus métodos. A la inversa, incluso `roles/compute.instanceAdmin.v1` produce un error claro de servicio deshabilitado hasta que se habilite la API.
:::

:::predict Un compañero recibe `QUOTA_EXCEEDED` al iniciar 16 VM en `europe-west1`. Aumentar su rol de IAM a Project Owner no resuelve nada. ¿Por qué?
Las cuotas limitan el consumo de recursos independientemente de los permisos de IAM. Compruebe **IAM y administración > Cuotas y límites del sistema** (o `gcloud compute regions describe europe-west1`) para encontrar la métrica regional o global que alcanzó su límite. Después, solicite un aumento de cuota o distribuya las cargas entre otra región o zona.
:::

:::exam-lens Qué evalúa el examen
- Identifique un error causado por una API deshabilitada y no por IAM.
- Sabe habilitar API desde la CLI y dónde ver la lista de habilitadas.
- Decida entre solicitar un aumento de cuota y cambiar de región.
- Use las configuraciones de gcloud para gestionar varios proyectos con seguridad.
- Elija concesiones por grupo y con tiempo limitado para accesos de corta duración.
:::
