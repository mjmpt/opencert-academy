---
id: ace-l-3.1c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: es
title: "Operar GKE y Cloud Run en producción"
summary: "Actualice clústeres, escale y diagnostique cargas de trabajo, y gestione revisiones, tráfico y configuración de Cloud Run."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod autoscaling (Google Cloud)"
    checked: 2026-11-23
    expect: ["horizontal pod autoscaler"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Managing revisions (Google Cloud)"
    checked: 2026-11-23
    expect: ["revision"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/choose-cluster-mode
    title: "Compare GKE Autopilot and Standard (Google Cloud)"
    checked: 2026-11-23
    expect: ["autopilot", "standard"]
  - url: https://docs.cloud.google.com/artifact-registry/docs/analysis
    title: "Artifact Analysis for container images"
    checked: 2026-12-23
    expect: ["vulnerability scanning"]
  - url: https://docs.cloud.google.com/kubernetes-engine/docs/concepts/cluster-autoscaler
    title: "About GKE cluster autoscaling"
    checked: 2026-12-23
    expect: ["node pools"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un Pod de GKE se reinicia sin parar después de una publicación, un pool de nodos necesita máquinas más grandes antes de una venta, y la API de formularios en Cloud Run devuelve errores en el 5 por ciento de las peticiones tras un despliegue. Necesita un método para encontrar la causa rápidamente, una forma segura de cambiar la capacidad y una manera de volver a la última versión correcta.
:::

## Operación diaria de GKE y Cloud Run
### Leer el estado de una carga de trabajo de Kubernetes

Empiece desde fuera hacia dentro. `kubectl get pods` muestra el estado, los reinicios y la antigüedad. `kubectl describe pod` muestra eventos como fallos de planificación, descargas de imágenes y fallos de sondas. `kubectl logs` muestra la salida de la aplicación, y `--previous` muestra los registros del último contenedor que falló. Estados habituales de un Pod y lo que suelen significar:

| Estado | Causa probable |
|---|---|
| `Pending` | Ningún nodo tiene espacio (CPU, memoria), volumen sin vincular, no coincide el selector de nodo |
| `ImagePullBackOff` | Nombre o etiqueta de imagen incorrectos, o sin permiso en Artifact Registry |
| `CrashLoopBackOff` | La aplicación termina, configuración incorrecta, arranque fallido |
| `OOMKilled` | El límite de memoria es demasiado bajo |
| `Running` pero no listo | Falla la sonda de disponibilidad, así que el Service no envía tráfico |

Las **sondas** importan: una **sonda de disponibilidad** controla si un Pod recibe tráfico, una **sonda de vida** reinicia un contenedor bloqueado, y una **sonda de arranque** da tiempo a los arranques lentos antes de que se apliquen las demás.

### Cambiar la capacidad

En los clústeres Standard redimensiona los pools de nodos (`gcloud container clusters resize`), cambia los límites de autoescalado o añade un pool con un tipo de máquina distinto. Los pools existentes no pueden cambiar de tipo de máquina en el sitio, así que crea un pool nuevo, marca los nodos antiguos como no programables y los drena, y luego elimina el pool. En Autopilot cambia las solicitudes de los Pods, y Google proporciona los nodos. Los HPA ajustan las réplicas, y un **PodDisruptionBudget** mantiene un número mínimo de Pods disponibles durante interrupciones voluntarias, como las actualizaciones.

### Actualizaciones

GKE actualiza primero el plano de control y después los nodos. Los **canales de versión** (Rapid, Regular, Stable) y las **ventanas de mantenimiento** controlan el momento. En los pools de nodos Standard, las **actualizaciones con sobrecarga** añaden nodos temporales (de sobrecarga) y limitan cuántos nodos pueden quedar no disponibles. Autopilot gestiona las actualizaciones de nodos por usted.

### Operaciones de Cloud Run

Cada despliegue crea una **revisión**. El servicio envía el tráfico a la **última revisión** o a un porcentaje fijo repartido entre varias. Puede etiquetar una revisión para darle una URL privada de prueba antes de que reciba tráfico. Cambiar una variable de entorno o un límite de memoria también crea una revisión nueva. Los registros y las métricas son por revisión, y así compara un canario con la versión estable. Las métricas clave incluyen el número de peticiones, la latencia de las peticiones, el número de instancias de contenedor y la utilización de CPU y memoria.

## Desplegar, inspeccionar y recuperar cargas

Diagnostique el Pod que falla:

```bash
kubectl get pods -l app=catalog
kubectl describe pod catalog-6d9c7b8f5-abcde | tail -20
kubectl logs catalog-6d9c7b8f5-abcde --previous
kubectl rollout history deployment/catalog
kubectl rollout undo deployment/catalog --to-revision=3
```

Si la salida de `describe` muestra `OOMKilled` y un límite de 256Mi, suba la solicitud y el límite de memoria en el manifiesto y aplíquelo. Si muestra `FailedScheduling: Insufficient cpu`, un clúster Standard necesita más nodos o un pool más grande:

```bash
gcloud container clusters resize retail-std --node-pool=default-pool --num-nodes=3 --region=europe-west4
gcloud container node-pools create big-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=e2-standard-8 --num-nodes=1 --enable-autoscaling --min-nodes=1 --max-nodes=6
kubectl cordon -l cloud.google.com/gke-nodepool=default-pool
kubectl drain -l cloud.google.com/gke-nodepool=default-pool --ignore-daemonsets --delete-emptydir-data
gcloud container node-pools delete default-pool --cluster=retail-std --region=europe-west4
```

Mantenga un mínimo de dos Pods durante el drenado:

```yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: catalog-pdb
spec:
  minAvailable: 2
  selector:
    matchLabels: { app: catalog }
```

Gestione el pico de errores de Cloud Run. Compare las revisiones y devuelva el tráfico mientras investiga:

```bash
gcloud run revisions list --service=form-api --region=europe-west4
gcloud run services update-traffic form-api --region=europe-west4 --to-revisions=form-api-00041-xyz=100
gcloud run services describe form-api --region=europe-west4 --format="value(status.traffic)"
gcloud logging read 'resource.type="cloud_run_revision" AND resource.labels.service_name="form-api" AND severity>=ERROR' --limit=20 --freshness=1h
```

Ajuste el escalado y la concurrencia cuando la causa es la saturación y no el código:

```bash
gcloud run services update form-api --region=europe-west4 --max-instances=40 --concurrency=40 --memory=1Gi
```

Bajar la concurrencia da a cada petición más parte de la CPU, y subir la memoria evita los reinicios por falta de memoria. Revise los gráficos de **Recuento de instancias de contenedor** y **Utilización de CPU** en Cloud Monitoring después del cambio.

### Elegir la respuesta

| Síntoma | Primera acción |
|---|---|
| Una nueva versión lo rompe | Revertir (kubectl undo, o enviar el tráfico a la revisión anterior) |
| Pods en Pending, sin capacidad | Añadir nodos o un pool más grande, o reducir las solicitudes |
| Los errores de memoria matan los procesos | Subir el límite y buscar fugas |
| Latencia durante un pico | Subir las instancias mínimas o los límites del HPA |
| Impacto de una actualización de nodos | Añadir PodDisruptionBudgets y ventanas de mantenimiento |

### Observabilidad mientras opera

Use Google Cloud Observability para las dos plataformas. GKE envía los registros del sistema y de la aplicación a Cloud Logging y las métricas a Cloud Monitoring por defecto, y puede añadir **Google Cloud Managed Service for Prometheus** para recoger métricas de Prometheus sin ejecutar el servidor. Filtre los registros por `resource.type="k8s_container"` con el clúster, el namespace y el nombre del Pod. En Cloud Run, los registros se escriben en la salida estándar y aparecen bajo `cloud_run_revision`, y el panel integrado muestra el número de peticiones, los percentiles de latencia y el número de instancias por revisión.

Las alertas deben reflejar la experiencia del usuario: una tasa de error por encima de un umbral, una latencia en el percentil 95 por encima de un límite, o un aumento en los reinicios de Pods. Asocie una política de alerta a un canal de notificación para el equipo de guardia. Durante una publicación, vigile la nueva revisión o el ReplicaSet durante diez minutos antes de mover todo el tráfico, porque muchos fallos solo aparecen con carga real. Documente el comando de reversión junto al de despliegue en el runbook, para que la persona de guardia no tenga que buscarlo bajo presión.

```oca-lab
{
  "id": "ace-l-3-1c-gke-kubectl",
  "type": "terminal",
  "title": "Diagnosticar un despliegue estancado en GKE",
  "prompt": "Verifique el estado del rollout, liste Pods en checkout, lea los logs del contenedor anterior y revierta la revisión.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "promptText": "gke-admin$",
  "hostTitle": "Laboratorio kubectl en GKE",
  "envBadge": "Simulación kubectl / GKE",
  "welcome": "Un despliegue se detuvo en el namespace checkout. Inspeccione la evidencia antes de revertir.",
  "helpText": "Use Hint para los comandos exactos admitidos en esta consola.",
  "commands": {
    "kubectl -n checkout rollout status deployment/cart": "Waiting for deployment \"cart\" rollout to finish: 1 old replicas are pending termination...",
    "kubectl -n checkout get pods -l app=cart": "NAME                    READY   STATUS             RESTARTS   AGE\ncart-6c9d8f4b2-k8x2p    1/1     Running            0          3d\ncart-7b4f9c1d5-m9p4q    0/1     CrashLoopBackOff   4          3m",
    "kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous": "Error: missing required env var PAYMENT_API_URL",
    "kubectl -n checkout rollout undo deployment/cart": "deployment.apps/cart rolled back"
  },
  "tasks": [
    {
      "id": "status",
      "prompt": "Compruebe el estado del rollout de deployment/cart en checkout.",
      "hint": "kubectl -n checkout rollout status deployment/cart",
      "accept": [
        "^kubectl -n checkout rollout status deployment/cart$"
      ],
      "success": "El rollout espera porque la nueva réplica no está lista."
    },
    {
      "id": "pods",
      "prompt": "Liste los Pods con etiqueta app=cart en checkout.",
      "hint": "kubectl -n checkout get pods -l app=cart",
      "accept": [
        "^kubectl -n checkout get pods -l app=cart$"
      ],
      "success": "El nuevo Pod está en CrashLoopBackOff mientras el anterior sigue Running."
    },
    {
      "id": "logs",
      "prompt": "Lea los logs previos del Pod cart-7b4f9c1d5-m9p4q.",
      "hint": "kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous",
      "accept": [
        "^kubectl -n checkout logs cart-7b4f9c1d5-m9p4q --previous$"
      ],
      "success": "Se identificó la variable de entorno faltante PAYMENT_API_URL."
    },
    {
      "id": "undo",
      "prompt": "Revierta deployment/cart en el namespace checkout.",
      "hint": "kubectl -n checkout rollout undo deployment/cart",
      "accept": [
        "^kubectl -n checkout rollout undo deployment/cart$"
      ],
      "success": "Deployment revertido limpiamente mientras se corrige el ConfigMap."
    }
  ]
}
```

## Puntos críticos operativos

- **Depurar antes de revertir.** En producción, restaura el servicio primero e investiga después.
- **No tener una sonda de disponibilidad.** El tráfico llega a Pods que no están listos, y las primeras peticiones fallan.
- **Poner las solicitudes a cero o dejarlas vacías.** El planificador no puede colocar bien los Pods, y Autopilot factura los valores predeterminados.
- **Drenar el último nodo de un pool sin un reemplazo.** Los Pods se quedan en Pending.
- **Suponer que un cambio de variable de entorno en Cloud Run no es un despliegue.** Crea una revisión y puede alterar el comportamiento.
- **Ignorar los PodDisruptionBudgets durante las actualizaciones.** Todas las réplicas pueden ser expulsadas a la vez.

:::warning Revise la revisión de Cloud Run antes de enviarle todo el tráfico
Un despliegue de Cloud Run crea una revisión inmutable. Envíe una pequeña parte del tráfico, por ejemplo el 10 %, a la revisión nueva. Compruebe la tasa de errores y la latencia p95 por revisión antes de promoverla. Mantenga disponible la revisión anterior para volver a ella.
:::

:::predict Un Deployment de GKE tiene maxUnavailable en cero y despliega una imagen que falla al arrancar. ¿Por qué las réplicas anteriores todavía atienden solicitudes?
La comprobación de disponibilidad evita que los Pods que fallan reciban tráfico del Service. La actualización gradual mantiene disponibles las réplicas anteriores mientras la nueva no esté Ready. Use `kubectl` para examinar los eventos y los registros anteriores. Tras confirmar que el despliegue causó el fallo, use `kubectl rollout undo` para restaurar la última versión que funcionaba.
:::

Defina solicitudes de CPU y memoria que reflejen las necesidades de los Pods. Horizontal Pod Autoscaling ajusta la cantidad de réplicas. En GKE Standard, el autoescalado del clúster puede ajustar los pools de nodos según las solicitudes de los Pods. En Autopilot, GKE administra la provisión y el ajuste de capacidad de los nodos. Compruebe que Cloud Logging reciba stdout y stderr e identifique el Deployment o la revisión afectada.

Use tiempos medidos de inicio para configurar las sondas. En Cloud Run, contraste los límites de instancias con las conexiones de base de datos disponibles. Registre la tasa de errores y la latencia p95 durante el despliegue y documente los comandos de reversión, paneles y contactos de guardia en el runbook. Almacene las imágenes en Artifact Registry, active el análisis de vulnerabilidades de Artifact Analysis y revise los resultados antes de desplegar.

:::exam-lens Qué evalúa el examen
- Diagnostique los estados de los Pods y elija la acción correctiva.
- Redimensione o sustituya pools de nodos sin perder disponibilidad.
- Revierte un Deployment o desplaza el tráfico de Cloud Run a una revisión anterior.
- Sabe qué hacen las sondas y por qué importa la de disponibilidad.
- Use registros y métricas por revisión para comparar publicaciones.
:::
