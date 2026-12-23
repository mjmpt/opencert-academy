---
id: ace-l-2.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.4]
lang: es
title: "Infraestructura como código con Terraform e Infrastructure Manager"
summary: "Describa la infraestructura en Terraform, ejecute plan y apply con seguridad usando estado remoto, y entiende cómo encajan Infrastructure Manager y Config Connector."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/terraform/get-started-with-terraform
    title: "Get started with Terraform on Google Cloud (Google Cloud)"
    checked: 2026-11-23
    expect: ["terraform"]
  - url: https://cloud.google.com/infrastructure-manager/docs/overview
    title: "Infrastructure Manager overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["infrastructure manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Tres entornos se construyeron a mano y se desviaron entre sí: en staging hay una regla de cortafuegos que no tiene producción, lo que ocultó un error hasta la publicación. Le piden definir la red, una VM y un bucket como código, revisar los cambios en pull requests y aplicar la misma definición a los tres entornos con tamaños distintos.
:::

## Flujos Terraform e Infrastructure Manager
### Por qué infraestructura como código

La **infraestructura como código (IaC)** mantiene el estado deseado de los recursos en archivos bajo control de versiones. Revisiones, historial, repetibilidad y la capacidad de reconstruir un entorno se derivan de ello. Google Cloud admite varios enfoques.

| Herramienta | Notas |
|---|---|
| Terraform | Muy usada, declarativa, proveedor `hashicorp/google`; funciona en varias nubes |
| Infrastructure Manager | Servicio gestionado por Google que ejecuta configuraciones de Terraform por usted, y mantiene el estado y las revisiones |
| Config Connector | Gestiona recursos de Google Cloud como objetos de Kubernetes |
| Deployment Manager | Servicio antiguo de Google, ya no es la vía recomendada |
| Scripts de gcloud | Imperativos, rápidos, pero sin estado ni detección de desviaciones |

### El flujo de trabajo de Terraform

Terraform lee archivos `.tf` que declaran **recursos**, los compara con un archivo de **estado** que registra lo que existe y calcula un plan.

1. `terraform init` descarga los proveedores y configura el backend.
2. `terraform plan` muestra lo que cambiaría. Léalo como un diff: más para crear, tilde para actualizar en el sitio, menos-más para reemplazar.
3. `terraform apply` aplica los cambios, normalmente tras una aprobación.
4. `terraform destroy` elimina todo lo que gestiona la configuración.

El **estado** debe guardarse de forma remota y con bloqueo, no en un portátil. Un bucket de Cloud Storage es el backend habitual, con el versionado de objetos activado. El estado puede contener valores sensibles, así que restringe el acceso al bucket. Las **variables** parametrizan los entornos, las **salidas** exponen valores como una dirección IP, y los **módulos** empaquetan patrones reutilizables.

Terraform se autentica con ADC. En las canalizaciones, usa Workload Identity Federation o suplantación para no tener archivos de clave.

### Infrastructure Manager

**Infrastructure Manager** toma una configuración de Terraform desde un bucket de Cloud Storage o un repositorio Git, la ejecuta con una cuenta de servicio que usted especifica y registra el **despliegue** con sus revisiones y su estado. Ofrece una forma nativa de Google Cloud para aplicar Terraform sin ejecutar su propio ejecutor, y admite previsualizaciones.

## Planificar, aplicar y revisar desviaciones

Una configuración pequeña para un entorno:

```hcl
terraform {
  required_providers {
    google = { source = "hashicorp/google", version = "~> 6.0" }
  }
  backend "gcs" {
    bucket = "retail-tfstate-prod"
    prefix = "network"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

variable "project_id" {
  type = string
}

variable "region" {
  type    = string
  default = "europe-west4"
}

variable "machine_type" {
  type    = string
  default = "e2-small"
}

resource "google_compute_network" "vpc" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "app" {
  name                     = "app"
  ip_cidr_range            = "10.20.0.0/20"
  network                  = google_compute_network.vpc.id
  private_ip_google_access = true
}

resource "google_compute_instance" "web" {
  name         = "web-1"
  machine_type = var.machine_type
  zone         = "${var.region}-a"
  boot_disk { initialize_params { image = "debian-cloud/debian-12" } }
  network_interface { subnetwork = google_compute_subnetwork.app.id }
}

resource "google_storage_bucket" "assets" {
  name                        = "${var.project_id}-assets"
  location                    = "EU"
  uniform_bucket_level_access = true
}

output "web_internal_ip" { value = google_compute_instance.web.network_interface[0].network_ip }
```

Ejecútela para cada entorno con un archivo de variables:

```bash
terraform init
terraform plan  -var-file=envs/prod.tfvars -out=prod.plan
terraform apply prod.plan
```

Cree primero el bucket de estado, fuera de esta configuración, con versionado:

```bash
gcloud storage buckets create gs://retail-tfstate-prod --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-tfstate-prod --versioning
```

Para empezar a gestionar un recurso que ya existe, impórtelo y luego confirme que `terraform plan` no muestra cambios:

```bash
terraform import google_compute_instance.web projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1
```

Ejecute el mismo código mediante Infrastructure Manager desde un repositorio Git:

```bash
gcloud infra-manager deployments apply projects/ecom-web-prod-4821/locations/europe-west4/deployments/network \
  --service-account=projects/ecom-web-prod-4821/serviceAccounts/tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --git-source-repo=https://github.com/retail/infra.git --git-source-directory=network --git-source-ref=main \
  --input-values=project_id=ecom-web-prod-4821
```

La desviación se detecta cuando `plan` muestra un cambio que nadie hizo en el código. Decida si revertir el cambio manual aplicando la configuración, o aceptarlo editando el código.

### Hábitos de revisión

Ejecute `terraform fmt` y `terraform validate` en la integración continua, publique el plan en cada pull request, exija aprobación antes de aplicar y use un estado separado por entorno. Trate cualquier reemplazo `-/+` de un recurso con estado, como una base de datos, como una señal de alto que requiere revisión humana.

### Estructurar el código para varios entornos

Dominan dos patrones. En el primero, un directorio de configuración se aplica con distintos archivos de variables y backends separados (`envs/dev.tfvars`, `envs/prod.tfvars`). Es sencillo y mantiene el código en un solo lugar. En el segundo, un **módulo** compartido contiene el patrón, y cada entorno tiene una pequeña configuración raíz que llama al módulo con sus propias entradas y su propio estado. Esto añade un poco de estructura y da a cada entorno un plan independiente y un radio de impacto propio, lo que es mejor cuando producción debe cambiar con un calendario distinto al de desarrollo.

Versione los módulos y los proveedores. Fije el proveedor a un rango de versión mayor, guarde el archivo `.terraform.lock.hcl` en el repositorio y promocione un cambio de módulo por desarrollo, staging y producción, en ese orden. Cuando un plan en producción difiere del revisado en staging, averigüe por qué antes de aprobarlo.

### Comprobaciones de política y seguridad

Añada comprobaciones automáticas a la canalización. `terraform validate` detecta problemas de sintaxis, un linter puede exigir nombres y etiquetas, y las herramientas de política como código pueden rechazar un plan que abre un cortafuegos a `0.0.0.0/0` o crea un bucket sin acceso uniforme. La política de organización (lección 1.1) ofrece la barrera del lado de la nube aunque una comprobación falle. Para el riesgo destructivo, defina `lifecycle { prevent_destroy = true }` en las bases de datos y los buckets de estado, y use los ajustes de protección contra eliminación que ofrecen los propios recursos, como `deletion_protection` en Cloud SQL y en las instancias de VM.

### Usar los módulos proporcionados por Google

Google publica los módulos de **Cloud Foundation Toolkit**, por ejemplo para proyectos, VPC y GKE. Codifican ajustes recomendados y ahorran escribir todo desde cero. Lea las entradas y los valores predeterminados de un módulo antes de usarlo, porque un valor predeterminado puede no coincidir con su política. Cuando solo necesita un recurso, un bloque de recurso normal es más claro que un módulo.

## Puntos críticos operativos

- **Guardar el estado en un portátil.** Use un backend remoto, con bloqueo y acceso restringido.
- **Editar recursos en la consola después de que Terraform los creara.** Eso crea desviación.
- **Un único estado enorme para todo.** Un error afecta a todos los entornos. Divida por entorno y por capa.
- **Guardar secretos en variables o archivos.** Referencie Secret Manager y mantenga el estado bien protegido.
- **Aplicar sin leer el plan.** El reemplazo de una base de datos o de un disco puede destruir datos.
- **Usar credenciales de propietario amplias en la canalización.** Dé al desplegador solo los roles que necesita.

:::warning Proteja el estado de Terraform como si fueran credenciales de producción
Los archivos de estado de Terraform pueden contener metadatos sensibles, ID de recursos e incluso secretos generados. Guarde el estado de forma remota en un bucket de Cloud Storage **cifrado y con versiones**, con acceso IAM restringido y bloqueo del estado habilitado. No lo guarde en una carpeta local del portátil ni en un repositorio Git público.
:::

:::predict Dos ingenieros ejecutan `terraform apply` al mismo tiempo contra un archivo de estado local, crean subredes duplicadas y dejan el estado desviado. ¿Qué función de Google Cloud ayuda a evitarlo en un flujo de equipo?
Use un **backend remoto de GCS** (o la ejecución administrada de **Infrastructure Manager**) con bloqueo habilitado. Así las aplicaciones concurrentes se serializan y todos planifican sobre una única fuente de verdad.
:::

:::exam-lens Qué evalúa el examen
- Explique el flujo init, plan, apply y el papel del estado.
- Elija Terraform o Infrastructure Manager para un aprovisionamiento repetible en lugar de scripts improvisados.
- Lea un plan buscando reemplazos y desviaciones.
- Mantenga el estado remoto y las credenciales sin claves.
- Reconoce Config Connector como la opción de estilo Kubernetes.
:::
