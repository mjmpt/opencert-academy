---
id: ace-l-4.2
exam: gcp-ace
lang: es
title: "Cuentas de servicio: tipos, roles y cómo asociarlas a cargas de trabajo"
summary: "Cree y use cuentas de servicio correctamente: cuentas gestionadas por el usuario y predeterminadas, asociación a VM, Cloud Run y GKE, y concesión de roles de mínimo privilegio."
---

## Escenario

Un trabajo nocturno en una VM exporta datos a Cloud Storage, y funciona porque la VM usa la cuenta de servicio predeterminada de Compute Engine, que tiene el rol de Editor en el proyecto. Un análisis marcó la cuenta como con privilegios excesivos, y el portátil de un desarrollador contiene una clave JSON descargada de ella. Sustituyes la configuración por una cuenta de servicio dedicada, con roles mínimos y sin claves.

## Lo que necesita saber
### Qué es una cuenta de servicio

Una **cuenta de servicio** es una identidad para una aplicación o una carga de trabajo, no para una persona. Tiene un correo como `export-job@PROJECT_ID.iam.gserviceaccount.com`. Dos cosas importan: la cuenta de servicio es un **principal** (le concede roles sobre recursos) y es un **recurso** (concede a personas roles sobre ella, como permiso para ejecutar cargas como ella o para suplantarla).

Tipos:

| Tipo | Descripción |
|---|---|
| Gestionada por el usuario | La crea usted. Es la práctica recomendada para cargas de trabajo |
| Predeterminada | Se crea automáticamente para algunos servicios (Compute Engine, App Engine). Con frecuencia tiene Editor por defecto, según los ajustes de política de la organización |
| Gestionada por Google (agentes de servicio) | La usan los servicios de Google para actuar en su nombre, con nombres como `service-PROJECT_NUMBER@...`. Las gestiona Google |

### Asociar una cuenta de servicio

Las cargas de trabajo en Google Cloud obtienen credenciales mediante **asociación**: una VM, un servicio de Cloud Run, una función de Cloud Run, un pool de nodos de GKE o un Pod (con Workload Identity Federation for GKE) se ejecuta como una cuenta de servicio, y las bibliotecas cliente obtienen tokens de corta duración del **servidor de metadatos** sin ningún archivo de clave. Para asociar una cuenta de servicio a un recurso, la persona que lo crea necesita el rol **Service Account User** (`roles/iam.serviceAccountUser`) sobre esa cuenta de servicio. Este permiso de "actuar como" impide que las personas usen cuentas de servicio poderosas que no deberían usar.

### Claves

Una **clave de cuenta de servicio** es una credencial descargable que funciona en cualquier lugar y que, por defecto, no caduca. Las claves acaban en repositorios y portátiles, y son una de las causas principales de las brechas de seguridad en la nube. Prefiera la asociación, la **suplantación** o **Workload Identity Federation** (lección 4.2b). La política de organización `iam.disableServiceAccountKeyCreation` bloquea la creación de claves, y `iam.serviceAccountKeyExpiryHours` puede limitar su duración. Si una clave es inevitable, rótela, guárdela en Secret Manager y monitorice su uso.

### Conceder roles

Los roles se conceden a una cuenta de servicio como a cualquier principal, sobre el recurso más restringido. Para el trabajo de exportación: `roles/storage.objectCreator` sobre un solo bucket. Conceder roles **sobre** la cuenta de servicio a otras personas controla quién puede usarla:

| Rol sobre la cuenta de servicio | Permite |
|---|---|
| `roles/iam.serviceAccountUser` | Asociar la cuenta a recursos y ejecutar como ella |
| `roles/iam.serviceAccountTokenCreator` | Crear tokens, suplantarla |
| `roles/iam.serviceAccountAdmin` | Gestionar la propia cuenta de servicio |
| `roles/iam.serviceAccountKeyAdmin` | Gestionar claves |

Desactive en lugar de eliminar cuando tenga dudas: una cuenta desactivada deja de funcionar y se puede volver a activar, mientras que una cuenta eliminada solo se puede recuperar durante un periodo corto.

### Nombres y responsabilidad

Dé a cada cuenta de servicio un nombre y una descripción claros que digan qué carga la usa y quién es su responsable, por ejemplo "entorno de ejecución de orders-api, responsable: equipo de pagos". Use una cuenta de servicio por carga de trabajo en lugar de compartir una entre muchos servicios, para que los permisos sigan siendo estrechos y los registros de auditoría muestren qué carga actuó. Desactive las cuentas de servicio que ya no se usan antes de eliminarlas, lo que le permite comprobar primero si algo se rompe.

## Cómo funciona en la práctica

Cree una cuenta dedicada para el trabajo de exportación y concédale un único rol restringido:

```bash
gcloud iam service-accounts create export-job \
  --display-name="Nightly export job" --project=ecom-data-dev-4823

gcloud storage buckets add-iam-policy-binding gs://retail-exports-dev \
  --member="serviceAccount:export-job@ecom-data-dev-4823.iam.gserviceaccount.com" \
  --role="roles/storage.objectCreator"
```

Permita que la ingeniera que crea las VM asocie esta cuenta, y nada más:

```bash
gcloud iam service-accounts add-iam-policy-binding \
  export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --member="group:data-engineers@retail.example" --role="roles/iam.serviceAccountUser"
```

Asóciela a la VM. Sustituya la cuenta predeterminada y el ámbito amplio:

```bash
gcloud compute instances set-service-account export-vm --zone=europe-west4-a \
  --service-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com \
  --scopes=cloud-platform
```

La VM debe estar detenida antes de cambiar su cuenta de servicio. Localice y quite las concesiones excesivas de la cuenta predeterminada, y después liste las claves de una cuenta de servicio y elimine las que no se necesiten:

```bash
gcloud projects get-iam-policy ecom-data-dev-4823 \
  --flatten="bindings[].members" --filter="bindings.members:*compute@developer.gserviceaccount.com" \
  --format="table(bindings.role)"
gcloud iam service-accounts keys list --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
gcloud iam service-accounts keys delete KEY_ID --iam-account=export-job@ecom-data-dev-4823.iam.gserviceaccount.com
```

Bloquee la creación de claves en toda la organización, con una excepción para un proyecto concreto solo si es realmente necesario:

```bash
gcloud resource-manager org-policies enable-enforce iam.disableServiceAccountKeyCreation --organization=ORG_ID
```

La forma con Terraform:

```hcl
resource "google_service_account" "export" {
  account_id   = "export-job"
  display_name = "Nightly export job"
}

resource "google_storage_bucket_iam_member" "export_writer" {
  bucket = "retail-exports-dev"
  role   = "roles/storage.objectCreator"
  member = "serviceAccount:${google_service_account.export.email}"
}
```

Use el recomendador de IAM para cuentas de servicio y encontrar las que no se usan. La métrica `iam.googleapis.com/serviceAccount/authn_events_count` y Activity Analyzer muestran cuándo se autenticó por última vez una cuenta, lo que ayuda a decidir si desactivar las obsoletas.

### Elegir cómo obtiene credenciales una carga de trabajo

| Ubicación de la carga | Método preferido |
|---|---|
| VM, Cloud Run, funciones, nodo de GKE | Cuenta de servicio gestionada por el usuario asociada |
| Pod de GKE | Workload Identity Federation for GKE |
| Sistema de CI fuera de Google Cloud | Workload Identity Federation |
| Pruebas de desarrollo | Suplantación, o credenciales de usuario |
| Cualquier otro caso sin alternativa | Clave en Secret Manager, vida corta, monitorizada |

Guarde esta información de responsabilidad en la descripción de la cuenta de servicio y en el inventario del equipo, y revísela cada vez que cambie un equipo o una carga de trabajo.

Los responsables deben confirmarlo una vez al año.

## Errores comunes

- **Mantener la cuenta predeterminada de Compute Engine con Editor.** Sustitúyala por una dedicada.
- **Usar una sola cuenta de servicio para muchas cargas.** Un compromiso alcanza entonces a todo. Use una por carga.
- **Dar `serviceAccountUser` a nivel de proyecto.** Cualquiera ejecuta como cualquier cuenta del proyecto. Concédalo sobre cuentas concretas.
- **Subir un archivo de clave a un repositorio.** Rótela de inmediato, elimínela del historial y pase a autenticación sin claves.
- **Eliminar una cuenta de servicio que todavía se usa.** Las cargas fallan. Desactive primero y vigile.
- **Tratar los agentes de servicio como si fueran suyos para editarlos.** Google los gestiona, y quitar sus roles rompe servicios.

## Enfoque del examen

- Cree una cuenta de servicio y conceda roles de alcance estrecho.
- Asocie cuentas de servicio a VM, Cloud Run y GKE, y conozca los roles necesarios para asociarlas.
- Explique por qué las claves son arriesgadas y qué las sustituye.
- Distingue las cuentas predeterminadas, las gestionadas por el usuario y las de agentes de servicio.
- Use la política de organización para bloquear la creación de claves.

## Resumen

- Una cuenta de servicio es a la vez un principal y un recurso.
- Asocie cuentas gestionadas por el usuario a las cargas de trabajo, una por carga, con mínimo privilegio.
- `roles/iam.serviceAccountUser` controla quién puede asociar una cuenta y ejecutar como ella.
- Evite las claves; si son inevitables, rótelas, guárdelas con seguridad y monitorícelas.
- La política de organización puede impedir la creación de claves y fijar su caducidad.
- Desactive antes de eliminar para comprobar si hay dependencias ocultas.
