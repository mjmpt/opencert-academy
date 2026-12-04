---
id: ace-l-2.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: en
title: "Google Kubernetes Engine: Autopilot, Standard and workloads"
summary: "Plan and create GKE clusters, choose Autopilot or Standard, and deploy and expose a workload with kubectl."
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

## Scenario

A retailer's catalog service is packaged as a container and needs to run several replicas, roll out new versions without downtime and scale during sales. The team has little Kubernetes experience and does not want to manage nodes. You must pick a GKE mode, create the cluster, deploy the service and expose it to the internet through a load balancer.

## What you need to know

### What GKE gives you

**Google Kubernetes Engine (GKE)** runs Kubernetes for you. Google operates the **control plane** (API server, scheduler, etcd). Your containers run in **Pods** on **nodes**, which are Compute Engine VMs. You describe the desired state in YAML (Deployments, Services, ConfigMaps) and Kubernetes keeps it true: replacing failed Pods, rolling out versions and scaling replicas.

A **cluster** is regional or zonal. A **regional** cluster runs the control plane in several zones and spreads nodes across them, giving higher availability. A **zonal** cluster uses a single zone and costs less, but a zone outage takes it down.

### Autopilot and Standard

GKE has two operating modes:

| | Autopilot | Standard |
|---|---|---|
| Who manages nodes | Google (nodes are managed for you) | You configure and manage node pools |
| Billing | Per Pod resource requests | Per node VM |
| Node settings | Not configurable | Machine type, disk, image, taints |
| Security defaults | Hardened by default | You apply the hardening |
| Best for | Most new workloads, small teams | Special node needs, tuned cost at scale |

Autopilot is the recommended default for most workloads. Choose Standard when you need control over node configuration, for example specific hardware or privileged workloads that Autopilot restricts. A key consequence of Autopilot is that you must set **resource requests** for Pods, because billing and scheduling use them.

### Core Kubernetes objects

- **Pod**: one or more containers sharing network and storage.
- **Deployment**: declares how many replicas of a Pod to run and handles rolling updates and rollbacks.
- **Service**: a stable address in front of Pods. `ClusterIP` is internal, `LoadBalancer` provisions a Google Cloud load balancer, and **Ingress** or **Gateway** provide HTTP routing.
- **ConfigMap and Secret**: configuration and sensitive values.
- **HorizontalPodAutoscaler (HPA)**: changes the number of replicas by CPU, memory or custom metrics.

### Scaling

Three levels exist. The HPA scales Pods. In Standard mode the **cluster autoscaler** adds or removes nodes in a node pool when Pods cannot be scheduled. In Autopilot, nodes appear automatically as Pods are scheduled. A **Vertical Pod Autoscaler** adjusts requests for a Pod's resources.

## How it works in practice

Create an Autopilot cluster in a region:

```bash
gcloud container clusters create-auto retail-apps \
  --region=europe-west4 \
  --project=ecom-web-dev-4822

gcloud container clusters get-credentials retail-apps --region=europe-west4
kubectl get nodes
```

Deploy the service. Autopilot requires resource requests, so the manifest sets them:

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

Apply it and add autoscaling:

```bash
kubectl apply -f catalog.yaml
kubectl autoscale deployment catalog --cpu-percent=60 --min=3 --max=15
kubectl get service catalog --watch
```

When the Service shows an external IP, the load balancer is ready. To roll out a new version without downtime, update the image and watch the rollout:

```bash
kubectl set image deployment/catalog catalog=europe-west4-docker.pkg.dev/ecom-web-dev-4822/apps/catalog:1.5.0
kubectl rollout status deployment/catalog
kubectl rollout undo deployment/catalog     # if the new version misbehaves
```

For a Standard cluster, the creation command defines node settings, and you can add specialised pools:

```bash
gcloud container clusters create retail-std --region=europe-west4 \
  --num-nodes=1 --machine-type=e2-standard-4 --enable-autoscaling --min-nodes=1 --max-nodes=5
gcloud container node-pools create gpu-pool --cluster=retail-std --region=europe-west4 \
  --machine-type=g2-standard-8 --accelerator=type=nvidia-l4,count=1 --num-nodes=0 \
  --enable-autoscaling --min-nodes=0 --max-nodes=2
```

With a regional cluster, `--num-nodes` is per zone, so the total node count is multiplied by the number of zones. That is a frequent surprise on the bill.

### Access and networking notes

Pods reach Google APIs with **Workload Identity Federation for GKE**, which maps a Kubernetes service account to an IAM identity, so no key file is stored in a Secret (lesson 4.2b). A **private cluster** gives nodes only internal IPs, and you can restrict the control plane endpoint to authorized networks.

### Release channels and upgrades

GKE upgrades the control plane and nodes for you. A **release channel** (Rapid, Regular or Stable) sets how quickly new Kubernetes versions arrive, and Regular is the default for new clusters. You can also define **maintenance windows** and exclusions so that upgrades avoid your peak sales period. In Standard mode, node pools use surge upgrades: a few extra nodes are created, Pods are drained from old nodes, and the old nodes are removed. Because draining evicts Pods, a **PodDisruptionBudget** that keeps a minimum number of replicas available protects the service while the upgrade runs. Choose the Stable channel for a production cluster that must change slowly, and Regular for most others.

### Choosing GKE over Cloud Run

Teams often ask why they should run GKE when Cloud Run is simpler. The honest answer is control. GKE suits workloads that need many cooperating services with sidecars, custom networking policy, StatefulSets with persistent volumes, GPUs scheduled across pools, or an existing Kubernetes toolchain (Helm charts, operators). If the service is a stateless container that answers HTTP requests, Cloud Run usually costs less effort. On the exam, a requirement that names Kubernetes objects, node pools or kubectl points to GKE, and a requirement for no infrastructure management and scale to zero points to Cloud Run.

## Common pitfalls

- **Omitting resource requests on Autopilot.** Autopilot sets defaults and bills on requests. Missing or low requests cause throttling and surprises.
- **Choosing a zonal cluster for production.** A zone failure stops the control plane and nodes. Use regional clusters for production.
- **Running one replica.** A rolling update then has no spare capacity. Use at least two or three replicas.
- **Storing service account keys in a Secret.** Use Workload Identity Federation for GKE.
- **Forgetting that `--num-nodes` is per zone in regional clusters.** Cost and quota multiply.
- **Exposing services directly with LoadBalancer when many exist.** One Ingress or Gateway can serve many hosts.

## Exam focus

- Choose Autopilot or Standard from the requirement for node control, effort and cost model.
- Create a cluster, fetch credentials and deploy a Deployment and Service with kubectl.
- Pick regional over zonal for availability.
- Distinguish HPA (Pods) from the cluster autoscaler (nodes).
- Use roll-out and rollback commands for a bad release.

## Summary

- GKE runs the Kubernetes control plane for you; Autopilot also runs the nodes.
- Autopilot bills on Pod requests and hardens by default; Standard gives node control.
- Use regional clusters for production availability.
- Deployments, Services and HPAs cover roll-outs, exposure and scaling.
- Identify workloads with Workload Identity Federation for GKE, not stored keys.
- Roll back with `kubectl rollout undo` when a release fails.
