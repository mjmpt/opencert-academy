---
id: pcd-l-3.2a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-3.2]
lang: en
title: "Deploy a container workload to GKE with explicit resources"
summary: "Choose a GKE cluster mode and define Deployments, Services, namespaces, and resource requests for a repeatable application release."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview"
    checked: 2026-12-19
    expect: ["GKE overview", "containerized applications at scale"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/deployment
    title: "GKE Deployments"
    checked: 2026-12-19
    expect: ["Deployment", "Pods"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional media company moves a containerized image processor from a single VM to Google Kubernetes Engine. The team needs rolling updates, stable service discovery, and separate configuration for testing and production. Developers have Kubernetes manifests, but they have not defined resource requests or decided how much node management they want to own.
:::

## What you need to know

### Choose the cluster operating model

Google Kubernetes Engine (GKE) manages Kubernetes clusters. Autopilot manages more of the cluster infrastructure and schedules workloads based on their resource requests. Standard gives the team more control over node pools and cluster configuration, with additional node management responsibilities. Select the mode based on required control, workload constraints, and operating capacity.

An application deployment usually includes a Kubernetes Deployment that manages replicas of Pods and performs rolling updates. A Service gives a stable network abstraction for a set of Pods selected by labels. A namespace provides a logical scope for names and some policy boundaries, but it does not automatically isolate network traffic or grant least-privilege access. Use network policies and RBAC where those controls are required.

Define the container image by immutable digest for releases where exact content matters. Set environment configuration through ConfigMaps or Secret resources integrated with an approved secret mechanism. Do not copy production credentials into a manifest. A manifest stored in source control should describe desired state, not contain secrets.

### Resource requests and limits shape scheduling

Kubernetes resource requests help the scheduler place Pods based on expected CPU and memory needs. Limits constrain resource consumption where configured. If requests are missing or unrealistic, scheduling and capacity decisions can be poor. Under-requesting can cause contention. Over-requesting can leave cluster capacity unused or make Pods unschedulable.

Measure the application under representative load. Include startup overhead, sidecars, and burst behavior. A CPU request is not the same as a target for Horizontal Pod Autoscaling. Memory use can rise sharply with input size or concurrency. A container that exceeds its memory limit may be terminated. Configure requests and limits from observed workload behavior and operational requirements.

### Deployment availability includes rollout settings

A rolling update gradually replaces Pods with a new template. Configure rollout behavior so the application retains enough healthy replicas while updating. A readiness probe controls whether a Pod is considered ready to receive traffic. Without it, a Pod may receive requests before it can serve them. A disruption budget can limit voluntary disruption, but it does not prevent every outage or replace multi-zone placement.

Store durable data outside ephemeral containers unless the workload explicitly needs persistent volumes. The image processor should read source objects from Cloud Storage and write results to a durable store. A Pod restart or rescheduling should not erase the only copy of a customer file.

| Kubernetes object | Role | Common mistake |
|---|---|---|
| Deployment | Maintains a declared set of Pods and rollout behavior | Updating a live Pod manually rather than desired state |
| Pod | Runs one or more tightly coupled containers | Treating a Pod as durable storage |
| Service | Stable network target for selected Pods | Using unstable Pod IPs in clients |
| Namespace | Logical organization for names and policies | Assuming it alone isolates network access |
| Resource request | Scheduling expectation | Setting it from guesswork rather than measurement |

## How it works in practice

The team creates a namespace for the image processor and applies a Deployment manifest from the release repository. The container uses an Artifact Registry digest. The Pod requests measured CPU and memory, exposes a health endpoint, and receives its runtime identity through the supported GKE identity mechanism. A Service routes internal requests to ready Pods.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: image-worker
  namespace: media
spec:
  replicas: 3
  selector:
    matchLabels: { app: image-worker }
  template:
    metadata:
      labels: { app: image-worker }
    spec:
      containers:
        - name: worker
          image: us-central1-docker.pkg.dev/PROJECT_ID/apps/image-worker@sha256:DIGEST
          resources:
            requests: { cpu: "500m", memory: "512Mi" }
            limits: { cpu: "1", memory: "1Gi" }
```

The values are examples, not defaults. The team validates Kubernetes syntax and tests requests and limits with the actual worker. It applies the manifest through the deployment pipeline, waits for rollout status, and checks Pod events and logs. A separate Service or queue consumer configuration defines how work reaches the Pods.

The team tests a rolling release while monitoring queue depth and error rate. If the new Pods fail readiness, traffic should not route to them. The pipeline pauses or rolls back according to the release policy. The team checks that the previous image digest remains available and that any data format change is backward compatible.

GKE networking and identity need their own design review. The Service provides a stable endpoint for selected Pods, but it does not automatically make the workload private or authenticate callers. Use the appropriate internal or external load balancing pattern and Kubernetes network policies where required. For calls to Google Cloud APIs, configure a workload identity association rather than mounting a service account key into every Pod.

Configuration should also be separated from the image. Use environment-specific ConfigMaps or controlled configuration delivery for nonsecret settings. Secret values should come from Secret Manager or an approved integration. A pod restart should not cause the application to lose durable work. For a worker, ensure queue acknowledgments and shutdown handling allow an in-progress task to complete or be retried safely.

Before production, review the Kubernetes identity and admission controls that govern the image. An image from a public registry may not have the same scanning or provenance evidence as an image built internally. Use Artifact Registry and the organization's approved build path where required. Restrict who can update the Deployment and who can alter the service account association, since either permission can change the code or authority running in the cluster.

### Resolve the competing evidence

A team chooses a GKE mode based on its current small node count, then finds a required agent needs specific node-level control. Reduced administration and required customization are competing criteria. List documented needs: node access, supported add-ons, isolation, maintenance ownership, and expected capacity. Compare them with current operating-mode capabilities and validate in a nonproduction cluster. Fewer visible nodes do not remove quota, regional availability, or workload request constraints. Record who owns upgrades, repair, and workload policy. Revisit the choice when requirements change, not simply when a dashboard shows more replicas.

Document cluster and workload boundaries together. Namespace organization helps teams manage objects, but access control, network policy, and workload identity each need explicit configuration. A successful scheduling test does not prove these separate controls are correct.

:::warning Common pitfalls
- **Choosing Standard or Autopilot without considering operations.** Match control needs to team capacity.
- **Using mutable image tags in release manifests.** Pin the image digest.
- **Leaving requests and limits unset.** Measure and declare workload resource needs.
- **Treating a namespace as a network boundary.** Use explicit network and IAM controls.
- **Storing durable state in a Pod filesystem.** Use durable managed storage or volumes as required.
- **Assuming the manifest update means the rollout succeeded.** Check readiness, events, and application behavior.
:::

:::predict A reduced-operations mode lacks node control required by an agent. What should drive selection?
Compare documented capabilities with requirements and validate in nonproduction, rather than using node count.
:::

:::exam-lens Exam focus
- Select GKE when Kubernetes workload control is required.
- Distinguish Autopilot and Standard operational responsibilities.
- Explain Deployment, Pod, Service, and namespace roles.
- Set resource requests and limits from measured behavior.
- Verify a rollout by readiness and application telemetry.
:::

## Summary

- GKE runs Kubernetes workloads with managed control plane capabilities.
- Deployments manage Pods, while Services provide stable network targets.
- Cluster mode determines how much node management the team owns.
- Resource requests and limits influence placement and runtime behavior.
- Use immutable images, external durable data, and monitored rollouts.
