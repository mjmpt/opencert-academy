---
id: ace-l-2.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: es
title: "Google Kubernetes Engine: Autopilot, Standard y cargas de trabajo"
summary: "Planifique y cree clústeres de GKE, elija Autopilot o Standard, y despliegue y exponga una carga de trabajo con kubectl."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/choose-cluster-mode
    title: "Compare GKE Autopilot and Standard (Google Cloud)"
    checked: 2026-11-23
    expect: ["autopilot", "standard"]
  - url: https://cloud.google.com/kubernetes-engine/docs/how-to/creating-an-autopilot-cluster
    title: "Create an Autopilot cluster (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud container clusters create-auto"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/horizontalpodautoscaler
    title: "Horizontal Pod autoscaling (Google Cloud)"
    checked: 2026-11-23
    expect: ["horizontal pod autoscaler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El servicio de catálogo de un minorista está empaquetado como contenedor y necesita ejecutar varias réplicas, publicar nuevas versiones sin tiempo de inactividad y escalar durante las rebajas. El equipo tiene poca experiencia con Kubernetes y no quiere gestionar nodos. Tiene que elegir un modo de GKE, crear el clúster, desplegar el servicio y exponerlo a internet mediante un balanceador de carga.
:::

## GKE Autopilot, Standard y cargas principales
### Lo que le ofrece GKE

**Google Kubernetes Engine (GKE)** ejecuta Kubernetes por usted. Google opera el **plano de control** (servidor de API, planificador, etcd). Sus contenedores se ejecutan en **Pods** dentro de **nodos**, que son VM de Compute Engine. Describe el estado deseado en YAML (Deployments, Services, ConfigMaps) y Kubernetes lo mantiene: sustituye los Pods que fallan, despliega las versiones y escala las réplicas.

Un **clúster** puede ser regional o zonal. Un clúster **regional** ejecuta el plano de control en varias zonas y reparte los nodos entre ellas, lo que da mayor disponibilidad. Un clúster **zonal** usa una sola zona y cuesta menos, pero una caída de esa zona lo detiene.

### Autopilot y Standard

GKE tiene dos modos de funcionamiento:

| | Autopilot | Standard |
|---|---|---|
| Quién gestiona los nodos | Google (los nodos los gestiona por usted) | Usted configura y gestiona los grupos de nodos |
| Facturación | Por las solicitudes de recursos de cada Pod | Por VM de nodo |
| Ajustes de nodo | No configurables | Tipo de máquina, disco, imagen, taints |
| Valores de seguridad predeterminados | Reforzados por defecto | Usted aplica el refuerzo |
| Mejor para | La mayoría de las cargas nuevas, equipos pequeños | Necesidades especiales de nodo, coste ajustado a gran escala |

Autopilot es el valor predeterminado recomendado para la mayoría de las cargas. Elija Standard cuando necesite control sobre la configuración de los nodos, por ejemplo hardware específico o cargas privilegiadas que Autopilot restringe. Una consecuencia clave de Autopilot es que debe definir **solicitudes de recursos** para los Pods, porque la facturación y la planificación las usan.

### Objetos básicos de Kubernetes

- **Pod**: uno o más contenedores que comparten red y almacenamiento.
- **Deployment**: declara cuántas réplicas de un Pod ejecutar y gestiona las actualizaciones progresivas y las reversiones.
- **Service**: una dirección estable delante de los Pods. `ClusterIP` es interno, `LoadBalancer` aprovisiona un balanceador de carga de Google Cloud, y **Ingress** o **Gateway** ofrecen enrutamiento HTTP.
- **ConfigMap y Secret**: configuración y valores sensibles.
- **HorizontalPodAutoscaler (HPA)**: cambia el número de réplicas según CPU, memoria o métricas personalizadas.

### Escalado

Existen tres niveles. El HPA escala los Pods. En modo Standard, el **cluster autoscaler** añade o quita nodos de un grupo cuando los Pods no pueden planificarse. En Autopilot, los nodos aparecen automáticamente cuando se planifican los Pods. Un **Vertical Pod Autoscaler** ajusta las solicitudes de recursos de un Pod.

## Desplegar y exponer una carga en GKE

Cree un clúster Autopilot en una región:

```bash
gcloud container clusters create-auto retail-apps \
  --region=europe-west4 \
  --project=ecom-web-dev-4822

gcloud container clusters get-credentials retail-apps --region=europe-west4
kubectl get nodes
```

Despliegue el servicio. Autopilot exige solicitudes de recursos, así que el manifiesto las define:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: catalog
spec:
  replicas: 3
  selector:
    matchLabels: { app: catalog }
  template:
    metadata:
      labels: { app: catalog }
    spec:
      containers:
      - name: catalog
        image: europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.4.0
        ports:
        - containerPort: 8080
        resources:
          requests: { cpu: "250m", memory: "512Mi" }
---
apiVersion: v1
kind: Service
metadata:
  name: catalog
spec:
  type: LoadBalancer
  selector: { app: catalog }
  ports:
  - port: 80
    targetPort: 8080
```

Aplique el manifiesto y añada el autoescalado:

```bash
kubectl apply -f catalog.yaml
kubectl autoscale deployment catalog --cpu-percent=60 --min=3 --max=15
kubectl get service catalog --watch
```

Cuando el Service muestra una IP externa, el balanceador de carga está listo. Para publicar una nueva versión sin tiempo de inactividad, actualice la imagen y siga el despliegue:

```bash
kubectl set image deployment/catalog catalog=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.5.0
kubectl rollout status deployment/catalog
kubectl rollout undo deployment/catalog     # if the new version misbehaves
```

Para un clúster Standard, el comando de creación define los ajustes de nodo, y puede añadir grupos especializados:

```bash
gcloud container clusters create retail-std --region=europe-west4 \
  --num-nodes=1 --machine-type=e2-standard-4 --enable-autoscaling --min-nodes=1 --max-nodes=5
gcloud container node-pools create gpu-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=g2-standard-8 --accelerator=type=nvidia-l4,count=1 --num-nodes=0 \
  --enable-autoscaling --min-nodes=0 --max-nodes=2
```

En un clúster regional, `--num-nodes` es por zona, así que el número total de nodos se multiplica por el número de zonas. Es una sorpresa frecuente en la factura.

### Notas de acceso y red

Los Pods llegan a las API de Google con **Workload Identity Federation for GKE**, que asigna una cuenta de servicio de Kubernetes a una identidad de IAM, de modo que no se guarda ningún archivo de clave en un Secret (lección 4.2b). Un **clúster privado** da a los nodos solo IP internas, y puede restringir el endpoint del plano de control a redes autorizadas.

### Canales de versión y actualizaciones

GKE actualiza el plano de control y los nodos por usted. Un **canal de versión** (Rapid, Regular o Stable) define la rapidez con la que llegan las nuevas versiones de Kubernetes, y Regular es el predeterminado para los clústeres nuevos. También puede definir **ventanas de mantenimiento** y exclusiones para que las actualizaciones eviten su periodo de máxima venta. En modo Standard, los grupos de nodos usan actualizaciones con sobrecarga: se crean algunos nodos adicionales, los Pods se drenan de los nodos antiguos y los nodos antiguos se eliminan. Como el drenaje expulsa Pods, un **PodDisruptionBudget** que mantenga un número mínimo de réplicas disponibles protege el servicio mientras dura la actualización. Elija el canal Stable para un clúster de producción que debe cambiar despacio, y Regular para la mayoría de los demás.

### Elegir GKE frente a Cloud Run

Los equipos suelen preguntar por qué ejecutar GKE si Cloud Run es más sencillo. La respuesta honesta es el control. GKE encaja con cargas que necesitan muchos servicios que colaboran entre sí con sidecars, una política de red personalizada, StatefulSets con volúmenes persistentes, GPU planificadas entre grupos, o una cadena de herramientas de Kubernetes ya existente (gráficos de Helm, operadores). Si el servicio es un contenedor sin estado que responde peticiones HTTP, Cloud Run suele exigir menos esfuerzo. En el examen, un requisito que nombra objetos de Kubernetes, grupos de nodos o kubectl apunta a GKE, y un requisito de no gestionar infraestructura y de escalar a cero apunta a Cloud Run.

```oca-walkthrough
{
  "id": "ace-l-2-1b-gke-deployment",
  "mode": "flow",
  "platform": "Google Kubernetes Engine (GKE)",
  "title": "Flujo de despliegue en GKE: Deployment, ReplicaSet, Pod y Service",
  "caption": "Cómo un Deployment declarativo gestiona ReplicaSets y Pods detrás de un Service en GKE Autopilot o Standard.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "nodes": [
    {
      "id": "dep",
      "label": "Deployment",
      "sub": "Réplicas e imagen"
    },
    {
      "id": "rs",
      "label": "ReplicaSet",
      "sub": "Plantilla versionada"
    },
    {
      "id": "pod",
      "label": "Pods",
      "sub": "Programados en nodos GKE"
    },
    {
      "id": "svc",
      "label": "Service / LB",
      "sub": "Enrutamiento estable"
    }
  ],
  "steps": [
    {
      "label": "1. Aplicar Deployment",
      "note": "Actualizar la imagen del contenedor crea una nueva revisión en el Deployment.",
      "activeNodes": [
        "dep"
      ]
    },
    {
      "label": "2. Crear ReplicaSet",
      "note": "El controlador crea un nuevo ReplicaSet y lo escala manteniendo sanos los Pods anteriores.",
      "activeNodes": [
        "rs"
      ]
    },
    {
      "label": "3. Programar Pods",
      "note": "GKE programa los Pods (Autopilot aprovisiona cómputo automáticamente) y espera los readiness probes.",
      "activeNodes": [
        "pod"
      ]
    },
    {
      "label": "4. Enrutar por Service",
      "note": "Solo los Pods Ready ingresan al EndpointSlice del Service para un cambio sin tiempo de inactividad.",
      "activeNodes": [
        "svc"
      ]
    }
  ]
}
```

## Puntos críticos operativos

- **Omitir las solicitudes de recursos en Autopilot.** Autopilot aplica valores predeterminados y factura según las solicitudes. Solicitudes ausentes o bajas provocan limitaciones y sorpresas.
- **Elegir un clúster zonal para producción.** Un fallo de zona detiene el plano de control y los nodos. Use clústeres regionales en producción.
- **Ejecutar una sola réplica.** Una actualización progresiva no tiene entonces capacidad de reserva. Use al menos dos o tres réplicas.
- **Guardar claves de cuenta de servicio en un Secret.** Use Workload Identity Federation for GKE.
- **Olvidar que `--num-nodes` es por zona en los clústeres regionales.** Coste y cuota se multiplican.
- **Exponer servicios directamente con LoadBalancer cuando hay muchos.** Un único Ingress o Gateway puede servir a muchos hosts.

:::warning Autopilot aplica automáticamente prácticas recomendadas de seguridad y recursos
En **GKE Autopilot**, Google administra los nodos de trabajo, el escalado, los parches y la seguridad del sistema operativo de los nodos. Se paga por la CPU, memoria y almacenamiento efímero solicitados por los Pods. Se restringen los contenedores privilegiados y ciertas personalizaciones del host. Elija **GKE Standard** solo si las cargas requieren explícitamente grupos de nodos personalizados, módulos de kernel especializados o ajuste directo de los nodos.
:::

:::predict Una carga de GKE en modo **Autopilot** permanece en `Pending` tras el despliegue, aunque el YAML haya superado las comprobaciones de sintaxis. ¿Qué explicación conviene comprobar primero?
Ejecute `kubectl describe pod` para inspeccionar los eventos de programación. En Autopilot, las cargas que solicitan proporciones de recursos incompatibles, opciones de host no admitidas o que superan las cuotas de CPU/GPU del proyecto pueden permanecer en `Pending` hasta ajustar las solicitudes o liberar capacidad.
:::

:::exam-lens Qué evalúa el examen
- Elija Autopilot o Standard según el requisito de control de nodos, esfuerzo y modelo de coste.
- Cree un clúster, obtenga las credenciales y despliegue un Deployment y un Service con kubectl.
- Elija regional frente a zonal para la disponibilidad.
- Distingue el HPA (Pods) del cluster autoscaler (nodos).
- Use los comandos de despliegue progresivo y de reversión ante una versión defectuosa.
:::
