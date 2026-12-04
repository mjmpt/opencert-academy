---
id: ace-l-2.4
exam: gcp-ace
lang: es
title: "Trabajar con gcloud, Cloud Shell, API y automatización"
summary: "Use gcloud con eficacia: configuraciones, formato de salida, filtros, scripts, autenticación para la automatización y las herramientas de Cloud Shell y Cloud Code."
---

## Escenario

El equipo de operaciones hace clic en la consola para averiguar qué VM no tienen etiquetas, y la semana pasada alguien detuvo la VM equivocada porque dos pestañas del navegador apuntaban a proyectos distintos. Le piden dar al equipo una forma repetible y automatizable de inspeccionar y cambiar recursos, con valores predeterminados seguros y una forma de ejecutar trabajos desde una canalización sin que una persona inicie sesión.

## Lo que necesita saber
### Herramientas para el acceso programático

| Herramienta | Uso |
|---|---|
| Consola de Google Cloud | Exploración visual y tareas puntuales |
| `gcloud` | La mayoría de los servicios; scripts y trabajo interactivo |
| `gcloud storage` | Operaciones de Cloud Storage (sustituye a `gsutil` en la mayoría de tareas) |
| `bq` | BigQuery |
| `kubectl` | Objetos de Kubernetes en GKE |
| Cloud Shell | Una terminal en el navegador con las herramientas instaladas |
| Cloud Shell Editor y Cloud Code | Edición y depuración en el navegador o en un IDE |
| Bibliotecas cliente y API REST | Código de aplicación |
| Terraform | Infraestructura declarativa (lección 2.4b) |

### Autenticación

En una estación de trabajo, `gcloud auth login` inicia sesión con un usuario, y `gcloud auth application-default login` crea **Application Default Credentials (ADC)**, que usan las bibliotecas. En Cloud Shell ya está autenticado. En un recurso de Google Cloud, como una VM o un servicio de Cloud Run, el código usa la **cuenta de servicio asociada** a través del servidor de metadatos, sin archivos. Fuera de Google Cloud, prefiere **Workload Identity Federation** desde un proveedor de identidad externo, como GitHub Actions o un sistema local, en lugar de archivos de clave descargados (lección 4.2b). La **suplantación de cuenta de servicio** permite que una persona o un sistema actúe como una cuenta de servicio sin tener su clave:

```bash
gcloud compute instances list --impersonate-service-account=ops-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

Quien llama necesita `roles/iam.serviceAccountTokenCreator` sobre esa cuenta de servicio.

### Configuraciones, salida y filtros

gcloud tiene una gramática coherente: `gcloud <servicio> <recurso> <verbo>`, por ejemplo `gcloud compute instances list`. Las propiedades vienen de la configuración activa o de marcas como `--project`. La salida se controla con `--format` (table, json, yaml, value, csv) y se recorta con `--filter`, que se ejecuta en el cliente después de recuperar los datos, y con `--limit` y `--sort-by`.

## Cómo funciona en la práctica

Haga imposible confundir el proyecto correcto. Cree una configuración por entorno y muéstrela en el prompt:

```bash
gcloud config configurations create prod
gcloud config set project ecom-web-prod-4821
gcloud config set compute/region europe-west4
gcloud config configurations create dev
gcloud config set project ecom-web-dev-4822
gcloud config configurations list
CLOUDSDK_ACTIVE_CONFIG_NAME=prod gcloud compute instances list
```

La variable de entorno `CLOUDSDK_ACTIVE_CONFIG_NAME` selecciona una configuración para un solo comando, lo que resulta útil en los scripts.

Busque las VM sin una etiqueta `team` e imprima sus nombres y zonas:

```bash
gcloud compute instances list \
  --filter="-labels.team:*" \
  --format="table(name,zone.basename(),status,machineType.basename())"
```

Añada la etiqueta que falta a cada coincidencia (primero una comprobación en seco con echo):

```bash
for vm in $(gcloud compute instances list --filter="-labels.team:*" --format="value(name,zone.basename())" | tr '\t' ','); do
  name=${vm%,*}; zone=${vm#*,}
  gcloud compute instances add-labels "$name" --zone="$zone" --labels=team=unassigned
done
```

Apague todo el entorno de desarrollo por la noche usando filtros y un programador. Por ejemplo, los horarios de instancias se pueden asociar como políticas de recursos:

```bash
gcloud compute resource-policies create instance-schedule nightly-stop \
  --region=europe-west4 --vm-stop-schedule="0 19 * * 1-5" --timezone=Europe/Amsterdam
gcloud compute instances add-resource-policies web-dev-1 --zone=europe-west4-a --resource-policies=nightly-stop
```

Explore la API que hay detrás de un comando con `--log-http`, que imprime las peticiones y las respuestas y muestra el método REST que llama gcloud. Use `gcloud help` y `gcloud <comando> --help` para la referencia, y `gcloud cheat-sheet` para un resumen.

Ejecute un paso de la canalización sin intervención humana usando suplantación o federación, nunca un archivo de clave en el repositorio:

```bash
gcloud auth login --cred-file=./wif-config.json   # configuración de Workload Identity Federation
gcloud storage cp build/app.tar.gz gs://retail-releases-prod/
```

### Cloud Shell y Cloud Code

Cloud Shell tiene un pequeño directorio personal persistente (5 GB) y un Cloud Shell Editor basado en Code OSS, además de una **vista previa web** para las aplicaciones que escuchan en un puerto. Las sesiones terminan por inactividad, pero los archivos del directorio personal permanecen. **Cloud Code** añade compatibilidad con Google Cloud a los IDE de VS Code y JetBrains, con herramientas para Kubernetes y Cloud Run y emulación local. Existen **emuladores** para Pub/Sub, Firestore, Bigtable y Spanner, para probar sin recursos en la nube.

### Crear un script de operaciones repetible

Un buen script de operaciones tiene los mismos rasgos sea cual sea la herramienta. Nombre su destino de forma explícita (`--project`, `--zone`), muestre lo que va a hacer antes de hacerlo, admita una ejecución en seco y se detenga al primer error. En shell, empiece con `set -euo pipefail`, lea el proyecto desde una variable y muestre los comandos en una primera pasada. Haga los cambios idempotentes: `gcloud compute instances add-labels` puede ejecutarse dos veces con el mismo resultado, mientras que un comando de creación falla si el recurso ya existe, así que compruebe antes con `describe` o `list --filter`.

Para la salida, `--format=json` más `jq` es flexible, y `--format="value(name)"` da un valor por línea para los bucles. Recuerde que las expresiones de `--filter` usan campos con puntos y operadores como `:` (contiene o tiene), `=`, `~` (expresión regular) y `-` para la negación, como en `-labels.team:*` para "sin etiqueta team". Cuando un listado es grande, pida solo los campos que necesita con proyecciones de `--format`, porque la API sigue devolviendo objetos completos, pero la salida del cliente se mantiene pequeña.

Las cuotas y los límites de frecuencia también se aplican a las llamadas a la API. Un script que recorre cientos de proyectos y llama a la misma API puede alcanzar la cuota de peticiones por minuto. Añada una pequeña pausa o agrupa las llamadas, y lea el mensaje de error, que nombra la métrica de la cuota.

### Elegir el destino de la automatización

Decida pronto dónde debe vivir una operación. Una corrección puntual pertenece a un script que revisa y luego descarta. Una tarea recurrente, como el apagado nocturno de las VM, pertenece a una programación gestionada como la política de horario de instancias de arriba, Cloud Scheduler o un trabajo de Cloud Run, no al crontab del portátil de alguien. Un cambio en infraestructura de larga duración pertenece a Terraform para que el siguiente `apply` no lo deshaga. Mezclarlos, por ejemplo editar con un script una VM que gestiona Terraform, es la forma en que empieza la desviación (drift).

## Errores comunes

- **Ejecutar scripts en la configuración que esté activa en ese momento.** Define `--project` explícitamente en los scripts o usa configuraciones con nombre.
- **Usar `--filter` y esperar un filtrado en el servidor.** Se ejecuta después de que llegan los datos, así que los listados muy grandes siguen siendo lentos.
- **Guardar credenciales de usuario en máquinas de compilación compartidas.** Use cuentas de servicio asociadas o federación.
- **Crear archivos de clave de cuenta de servicio por comodidad.** La suplantación y la federación evitan secretos de larga duración.
- **Tratar Cloud Shell como un servidor.** Es cómputo temporal por usuario, con persistencia limitada.
- **Pegar comandos sin leer las marcas.** Un `--zone` que falta pide confirmación o elige valores predeterminados que no quería.

## Enfoque del examen

- Elija la herramienta adecuada para una tarea interactiva, de script o de aplicación.
- Seleccione un método de autenticación para cada entorno: usuario, cuenta de servicio asociada, federación o suplantación.
- Cree y cambie configuraciones de gcloud con seguridad.
- Use `--format` y `--filter` para responder preguntas operativas.
- Sabe qué ofrecen Cloud Shell y Cloud Code.

## Resumen

- Use gcloud, `gcloud storage`, `bq` y `kubectl` para el trabajo con scripts, y la consola para explorar.
- Autentíquese con cuentas de servicio asociadas en Google Cloud y con federación fuera de él.
- Las configuraciones mantienen juntos la cuenta, el proyecto y la región, y evitan errores de proyecto.
- `--format`, `--filter` y `--log-http` hacen que gcloud sea programable y transparente.
- Cloud Shell y Cloud Code llevan las herramientas al navegador y al IDE.
- Evite los archivos de clave; suplante o federe.
