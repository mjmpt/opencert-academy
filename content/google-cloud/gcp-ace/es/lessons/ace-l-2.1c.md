---
id: ace-l-2.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: es
title: "Cloud Run y funciones de Cloud Run para cargas sin servidor"
summary: "Despliegue contenedores y funciones en Cloud Run, configure el escalado, la entrada y la autenticación, y decida entre alojamiento sin servidor, VM o GKE."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/deploying
    title: "Deploying to Cloud Run (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud run deploy"]
  - url: https://cloud.google.com/run/docs/configuring/min-instances
    title: "Set minimum instances for services (Google Cloud)"
    checked: 2026-11-23
    expect: ["minimum"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud run functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un equipo de marketing necesita una API pequeña que reciba los envíos de formularios, los guarde y envíe un correo de confirmación. El tráfico es casi nulo por la noche y se dispara después de cada campaña. No quieren dedicar tiempo a parchear servidores. Hay un requisito aparte: cuando un archivo llega a un bucket, un fragmento corto de código debe redimensionarlo. Tiene que decidir dónde aloja cada pieza y desplegarlas.
:::

## Servicios Cloud Run y arquitectura de funciones
### Cloud Run

**Cloud Run** ejecuta contenedores sin estado y los escala de cero a muchas instancias según las peticiones entrantes, y de vuelta a cero cuando están inactivos. Usted aporta una imagen de contenedor (o código fuente que Google compila en una imagen) y Cloud Run proporciona el endpoint HTTPS, los certificados, el autoescalado y la gestión de revisiones. Paga por los recursos usados mientras atiende peticiones o, si elige facturación basada en instancias, mientras las instancias están en ejecución.

Propiedades importantes:

- Los **servicios** responden a peticiones HTTP y reciben una URL estable. Los **trabajos** se ejecutan hasta terminar sin atender peticiones, lo que encaja con tareas por lotes. Los **pools de workers** existen para el procesamiento en segundo plano tipo pull.
- Una **revisión** es una instantánea inmutable del código y la configuración. Cada despliegue crea una nueva revisión. El tráfico se puede repartir entre revisiones para despliegues canario o revertirse al instante.
- La **concurrencia** define cuántas peticiones atiende una instancia a la vez. El valor predeterminado es 80 peticiones por instancia, y puede bajarlo para código intensivo en CPU.
- Las **instancias mínimas** mantienen un número de instancias calientes para evitar arranques en frío, con coste. Las **instancias máximas** limitan el escalado para proteger los sistemas posteriores y el gasto.
- La **entrada** controla quién puede llegar al servicio (todos, interno, o interno más balanceador de carga). La **autenticación** es obligatoria por defecto, y concede `roles/run.invoker` a quien llama. Una API pública permite el acceso sin autenticación, lo que significa conceder ese rol a `allUsers`.

### Funciones de Cloud Run

Las **funciones de Cloud Run** (antes Cloud Functions de 2.ª generación) permiten desplegar una sola función en un lenguaje compatible y ejecutarla en respuesta a una petición HTTP o a un evento, como la finalización de un objeto en Cloud Storage o un mensaje de Pub/Sub. Por debajo usa Cloud Run y Eventarc, así que se aplican las mismas ideas de revisión, escalado e IAM. Elija funciones para código de unión pequeño y de un solo propósito, y servicios de Cloud Run para aplicaciones completas y contenedores personalizados.

### Elegir una plataforma

| Necesidad | Elección |
|---|---|
| Código de unión por eventos, pocas líneas | Funciones de Cloud Run |
| Contenedor sin estado con HTTP | Servicio de Cloud Run |
| Tarea por lotes que termina | Trabajo de Cloud Run |
| Control total de Kubernetes, muchos servicios, sidecars | GKE |
| Estado de larga duración, SO personalizado, software con licencia | Compute Engine |

Las plataformas sin servidor tienen límites: tiempos de espera de las peticiones, ningún disco local persistente, y un contenedor que debe escuchar en el puerto indicado en `PORT`. Lo que incumpla estas condiciones necesita una VM o GKE.

## Desplegar contenedores sin servidor

Despliegue la API de formularios desde el código fuente. Cloud Run construye el contenedor por usted:

```bash
gcloud run deploy form-api \
  --source=. \
  --region=europe-west4 \
  --no-allow-unauthenticated \
  --min-instances=0 --max-instances=20 \
  --concurrency=80 \
  --set-env-vars=BUCKET=ecom-forms-dev \
  --service-account=form-api-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

Como el servicio rechaza las llamadas sin autenticar, da a la cuenta de servicio del sitio web permiso para invocarlo:

```bash
gcloud run services add-iam-policy-binding form-api --region=europe-west4 \
  --member="serviceAccount:web-frontend-sa@ecom-web-dev-4822.iam.gserviceaccount.com" \
  --role="roles/run.invoker"
```

Para publicar una nueva versión de forma gradual, despliegue sin tráfico y luego reparta:

```bash
gcloud run deploy form-api --source=. --region=europe-west4 --no-traffic --tag=canary
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=LATEST=10
```

Si el canario falla, envía todo el tráfico de vuelta a la revisión anterior:

```bash
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00007-abc=100
```

Despliegue la función de redimensionado, activada cuando un archivo se finaliza en un bucket:

```bash
gcloud functions deploy resize-image \
  --gen2 --runtime=python312 --region=europe-west4 \
  --source=. --entry-point=resize \
  --trigger-event-filters="type=google.cloud.storage.object.v1.finalized" \
  --trigger-event-filters="bucket=ecom-uploads-dev" \
  --service-account=resize-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

La cuenta de servicio necesita permiso para leer del bucket y escribir los resultados. Para una tarea por lotes que se ejecuta una vez por la noche, use un trabajo de Cloud Run y actívelo con Cloud Scheduler:

```bash
gcloud run jobs create nightly-report --image=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/report:1.0 --region=europe-west4
gcloud scheduler jobs create http nightly-report-trigger --schedule="0 2 * * *" --location=europe-west4 \
  --uri="https://run.googleapis.com/v2/projects/ecom-web-dev-4822/locations/europe-west4/jobs/nightly-report:run" \
  --http-method=POST --oauth-service-account-email=scheduler-sa@ecom-web-dev-4822.iam.gserviceaccount.com
```

En Terraform, un servicio es un recurso `google_cloud_run_v2_service` con un bloque `template` que contiene la imagen, el escalado y la cuenta de servicio.

### Arranques en frío

Un servicio que escala a cero tiene un retardo en la primera petición tras un periodo de inactividad, cuando hay que arrancar una instancia. Defina `--min-instances=1` para servicios de cara al usuario sensibles a la latencia, acepte el coste extra y mantenga pequeño el trabajo de arranque del contenedor.

### Secretos, red y disparadores

No ponga contraseñas en variables de entorno dentro del control de versiones. Cloud Run puede montar valores de **Secret Manager** como variables de entorno o como archivos, y la cuenta de servicio necesita `roles/secretmanager.secretAccessor` solo sobre esos secretos:

```bash
gcloud run services update form-api --region=europe-west4 \
  --set-secrets=SMTP_PASSWORD=smtp-password:latest
```

Por defecto, un servicio de Cloud Run llega a internet, pero no a su VPC. Para llamar a una base de datos privada o a un servicio interno, asocie **Direct VPC egress** o un **conector de Serverless VPC Access** y elija qué tráfico pasa por la VPC (solo rangos privados, o todo). La entrada es un ajuste aparte: `internal` permite solo a quien llama dentro de la VPC del proyecto y a algunos servicios de Google, y `internal-and-cloud-load-balancing` es el ajuste que se usa detrás de un balanceador de carga externo.

Para diseños dirigidos por eventos hay tres disparadores habituales. **Eventarc** enruta eventos de servicios de Google (la finalización de un objeto de Cloud Storage, una entrada del registro de auditoría) a una función o servicio. Las **suscripciones push de Pub/Sub** entregan mensajes a un endpoint HTTPS, que Cloud Run puede recibir con un token OIDC que demuestra quién envía. **Cloud Scheduler** llama a una URL o inicia un trabajo según una programación cron. Sea cual sea el que use, la identidad que llama necesita el rol de invocador sobre el destino, que es la causa más habitual de un 403 en una configuración nueva.

Por último, recuerde que lo sin servidor no elimina la necesidad de diseñar para los fallos. Los eventos pueden entregarse más de una vez, así que los manejadores deben ser **idempotentes**: procesar dos veces el mismo archivo debe dar el mismo resultado, no dos cargos ni dos correos. Devuelva un estado de error para los fallos que quiera reintentar, y un estado de éxito para los mensajes que quiera descartar.

## Puntos críticos operativos

- **Permitir el acceso sin autenticación por defecto.** Empiece en privado y añada `allUsers` solo a servicios públicos de forma intencionada.
- **Escribir en el disco local y esperar que persista.** Las instancias son efímeras. Guarde los datos en Cloud Storage o en una base de datos.
- **No definir un máximo de instancias.** Una ráfaga de tráfico puede saturar una base de datos con un límite de conexiones. Limite las instancias.
- **Usar funciones para aplicaciones grandes.** Páselas a un servicio de Cloud Run cuando crezcan.
- **Usar la cuenta de servicio predeterminada.** Dé a cada servicio su propia cuenta con roles estrechos.
- **Olvidar que un contenedor debe escuchar en `PORT`.** Cloud Run inyecta el número de puerto, normalmente 8080.

:::warning Las instancias de Cloud Run no conservan estado y son efímeras
Cualquier archivo escrito en el sistema de archivos local del contenedor de Cloud Run desaparece cuando la instancia escala a cero o se reinicia. Guarde los archivos cargados en **Cloud Storage**, el estado estructurado en **Cloud SQL** o **Firestore**, y los tokens de sesión en servicios de caché administrados.
:::

:::predict Un receptor interno de webhooks pasa de cero solicitudes por la noche a 400 solicitudes simultáneas durante el horario laboral. ¿Cómo puede reducir la latencia de arranque en frío de Cloud Run sin mantener VM inactivas las 24 horas?
Configure `min-instances` en `1` durante los periodos de máxima actividad, o manténgalo en `0` para los manejadores asíncronos no urgentes. Ajuste también la **concurrencia** para que un contenedor caliente gestione de forma eficiente varias solicitudes HTTP simultáneas.
:::

:::exam-lens Qué evalúa el examen
- Elija entre Cloud Run, funciones de Cloud Run, GKE y Compute Engine a partir de las características de la carga.
- Despliegue un servicio desde una imagen o desde código fuente, configure el escalado y decida si es público o privado.
- Despliega y revierte con revisiones y reparto de tráfico.
- Elija trabajos de Cloud Run para tareas que terminan, y disparadores de Scheduler o Eventarc para los arranques.
- Conceda `roles/run.invoker` a la persona o cuenta que llama correcta.
:::
