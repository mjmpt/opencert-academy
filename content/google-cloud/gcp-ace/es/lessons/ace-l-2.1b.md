---
id: ace-l-2.1b
exam: gcp-ace
lang: es
title: "Google Kubernetes Engine: Autopilot, Standard y cargas de trabajo"
summary: "Planifique y cree clústeres de GKE, elija Autopilot o Standard, y despliegue y exponga una carga de trabajo con kubectl."
---

## Escenario

El servicio de catálogo de un minorista está empaquetado como contenedor y necesita ejecutar varias réplicas, publicar nuevas versiones sin tiempo de inactividad y escalar durante las rebajas. El equipo tiene poca experiencia con Kubernetes y no quiere gestionar nodos. Tiene que elegir un modo de GKE, crear el clúster, desplegar el servicio y exponerlo a internet mediante un balanceador de carga.

## Lo que necesita saber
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

## Cómo funciona en la práctica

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
kubectl rollout undo deployment/catalog     # si la nueva versión falla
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

## Errores comunes

- **Omitir las solicitudes de recursos en Autopilot.** Autopilot aplica valores predeterminados y factura según las solicitudes. Solicitudes ausentes o bajas provocan limitaciones y sorpresas.
- **Elegir un clúster zonal para producción.** Un fallo de zona detiene el plano de control y los nodos. Use clústeres regionales en producción.
- **Ejecutar una sola réplica.** Una actualización progresiva no tiene entonces capacidad de reserva. Use al menos dos o tres réplicas.
- **Guardar claves de cuenta de servicio en un Secret.** Use Workload Identity Federation for GKE.
- **Olvidar que `--num-nodes` es por zona en los clústeres regionales.** Coste y cuota se multiplican.
- **Exponer servicios directamente con LoadBalancer cuando hay muchos.** Un único Ingress o Gateway puede servir a muchos hosts.

## Enfoque del examen

- Elija Autopilot o Standard según el requisito de control de nodos, esfuerzo y modelo de coste.
- Cree un clúster, obtenga las credenciales y despliegue un Deployment y un Service con kubectl.
- Elija regional frente a zonal para la disponibilidad.
- Distingue el HPA (Pods) del cluster autoscaler (nodos).
- Use los comandos de despliegue progresivo y de reversión ante una versión defectuosa.

## Resumen

- GKE ejecuta el plano de control de Kubernetes por usted; Autopilot también ejecuta los nodos.
- Autopilot factura según las solicitudes de Pods y viene reforzado por defecto; Standard da control sobre los nodos.
- Use clústeres regionales para la disponibilidad en producción.
- Deployments, Services y HPA cubren los despliegues, la exposición y el escalado.
- Identifique las cargas con Workload Identity Federation for GKE, no con claves guardadas.
- Revierte con `kubectl rollout undo` cuando falla una versión.
