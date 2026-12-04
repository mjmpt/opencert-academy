---
id: ace-l-1.1b
exam: gcp-ace
lang: es
title: "Habilitar API, cuotas, la CLI de gcloud y el primer acceso"
summary: "Prepare un proyecto nuevo para trabajar: habilite API, revise cuotas, use configuraciones de gcloud y conceda los primeros roles a grupos."
---

## Escenario

El proyecto `ecom-web-dev-4822` ya existe. Un desarrollador intenta crear un clúster de GKE y recibe un error que indica que la API de Kubernetes Engine no se ha usado en el proyecto. Más tarde, el mismo desarrollador encuentra un error de cuota al crear una segunda VM grande en `europe-west4`. Por último, tres contratistas necesitan acceso de lectura durante dos semanas. Tiene que explicar cada problema, resolverlo y establecer un patrón de trabajo para el equipo.

## Lo que necesita saber
### Las API se habilitan por proyecto

Casi todos los productos de Google Cloud se exponen como una API, como `compute.googleapis.com` o `container.googleapis.com`. Un proyecto debe tener la API **habilitada** antes de que pueda usarla. Habilitar una API no tiene coste por sí mismo, pero es necesaria antes de que se puedan crear y facturar recursos. Los permisos de IAM por sí solos no bastan: una persona con el rol de Propietario sigue recibiendo un error `SERVICE_DISABLED` hasta que la API esté activada.

```bash
gcloud services list --available --filter="name:compute"
gcloud services enable compute.googleapis.com container.googleapis.com
gcloud services list --enabled
```

Habilitar necesita el permiso `serviceusage.services.enable`, que incluye el rol Service Usage Admin. En entornos muy restringidos, un equipo de plataforma habilita las API por usted mediante Terraform, con `google_project_service`. Deshabilitar una API de la que dependen otros servicios falla a menos que pases `--force`, y puede eliminar recursos, así que lee la advertencia.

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

Conceda roles predefinidos a **grupos** en la **carpeta** o el **proyecto** donde se hace el trabajo. Un grupo de contratistas podría tener `roles/viewer` en el proyecto de desarrollo. El acceso por tiempo limitado usa una **condición** de IAM con una hora de caducidad (lección 4.1b), de modo que el acceso termina sin que nadie tenga que acordarse de quitarlo.

## Cómo funciona en la práctica

Esta es la rutina de configuración de un proyecto nuevo, que ejecuta una vez el ingeniero de plataforma.

```bash
# 1. Apuntar al proyecto
gcloud config set project ecom-web-dev-4822

# 2. Habilitar las API que necesita el equipo
gcloud services enable \
  compute.googleapis.com \
  container.googleapis.com \
  run.googleapis.com \
  logging.googleapis.com \
  monitoring.googleapis.com

# 3. Dar al grupo de desarrolladores acceso de edición solo a Compute, y a los contratistas acceso de lectura
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:developers@retail.example" --role="roles/compute.admin"
gcloud projects add-iam-policy-binding ecom-web-dev-4822 \
  --member="group:contractors@retail.example" --role="roles/viewer" \
  --condition='expression=request.time < timestamp("2026-12-15T00:00:00Z"),title=contractor-2-weeks'

# 4. Revisar lo que está configurado
gcloud projects get-iam-policy ecom-web-dev-4822 --format="table(bindings.role,bindings.members)"
```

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

## Errores comunes

- **Tratar "permiso denegado" y "API no habilitada" como si fueran lo mismo.** Se parecen cuando se tiene prisa. Lea primero el código de error.
- **Usar la configuración equivocada.** Ejecutar `gcloud` contra un proyecto de producción porque nunca se cambió la configuración predeterminada es una caída clásica. Ponga a las configuraciones el nombre del proyecto y compruebe con `gcloud config list`.
- **Aumentar una cuota sin revisar el presupuesto.** Una cuota mayor permite gastar más. Acompaña las solicitudes con una alerta de presupuesto (lección 1.2).
- **Habilitar todas las API.** Cada API habilitada amplía la superficie de ataque y el alcance de la auditoría. Habilite solo lo que usa y use `disable_on_destroy` con cuidado en Terraform.
- **Compartir una credencial de usuario descargada en un servidor de compilación.** Use una cuenta de servicio asociada a la carga de trabajo (lección 4.2).
- **Conceder Propietario para desbloquear una situación.** Propietario y Editor son roles básicos y muy amplios. Use un rol predefinido limitado al trabajo.

## Enfoque del examen

- Identifique un error causado por una API deshabilitada y no por IAM.
- Sabe habilitar API desde la CLI y dónde ver la lista de habilitadas.
- Decida entre solicitar un aumento de cuota y cambiar de región.
- Use las configuraciones de gcloud para gestionar varios proyectos con seguridad.
- Elija concesiones por grupo y con tiempo limitado para accesos de corta duración.

## Resumen

- Las API se habilitan por proyecto y son necesarias antes de crear recursos.
- Las cuotas son por proyecto y, a menudo, por región, y se pueden aumentar bajo solicitud, a diferencia de los límites del sistema.
- Las configuraciones de gcloud guardan la cuenta, el proyecto y la ubicación predeterminada, así que usa una por entorno.
- Cloud Shell es una terminal con autenticación previa para tareas de administración rápidas.
- Conceda roles a grupos y da a los accesos temporales una condición con caducidad.
- Trate la configuración como código con Terraform para que cada proyecto se construya de la misma forma.
