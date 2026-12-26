---
id: kcn-l-fund-1c
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: en
title: Workloads, services, and configuration objects
summary: Deployments manage interchangeable replicas and rollouts through ReplicaSets.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects
  - labels
  - selectors
- url: https://kubernetes.io/docs/concepts/overview/components/
  title: Kubernetes Components
  checked: '2026-12-12'
  expect:
  - kubelet
  - container runtime
  - Service
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A retail analytics team has a Deployment whose Pods are Ready, yet dashboards cannot reach the application after a label cleanup. A second ticket asks where to store a non-secret endpoint setting. The operator must distinguish workload controllers from network-facing objects and choose the right API resource for configuration.
:::

## What you need to know


### Workload controllers express lifecycle intent

A Pod is the smallest deployable unit Kubernetes schedules. It groups one or more containers that share network identity and can share volumes. Pods are usually managed by higher-level workload controllers because an individual Pod is replaceable. A Deployment is suited to stateless replicated applications and manages ReplicaSets during rollout. A StatefulSet is designed for applications that need stable identity or stable storage associations. A DaemonSet places a Pod on selected nodes, commonly for node-level agents. A Job runs work to completion, and a CronJob creates Jobs on a schedule.

Choose the controller by lifecycle requirement. A web API with interchangeable replicas is a typical Deployment. A log collector needed on each worker node fits a DaemonSet. A schema migration that should finish is a Job. A database with ordered identity and per-replica claims may need a StatefulSet, though the controller does not itself make an application distributed or safe. The exam tests recognition of intended behavior, not a claim that one controller is universally superior.

A Deployment’s Pod template is the source for newly created replicas. Changing the template creates a new revision and drives a rollout. Editing a running Pod is usually transient because the controller restores the template. A readiness probe affects whether a Pod is considered ready for service traffic; it should represent the application’s ability to handle requests, not simply that a process exists.

Replica count is a desired number. A controller tries to keep that count, but capacity, scheduling rules, image availability, and application health can prevent it. Scaling a Deployment changes the target replica count. It does not ensure every replica is useful; monitor readiness and the service endpoints that depend on ready Pods.

### Services provide stable discovery

Pod IPs are not a durable application address. A Service defines a stable virtual endpoint and selects backend Pods by labels. The Service controller and cluster networking implementation update endpoint data as matching Pods become eligible. A ClusterIP Service provides an internal cluster address. NodePort and LoadBalancer types expose service access through additional network mechanisms whose details depend on the cluster environment. The object type describes the requested exposure behavior, but external reachability still depends on infrastructure and policy.

Service selection and port mapping are separate. A selector chooses Pods. `port` is the Service port clients use, while `targetPort` identifies the destination port on selected Pods. A Service with a correct selector can still fail if traffic is sent to a port where the application does not listen. A headless Service uses `clusterIP: None` and provides DNS records for selected endpoints rather than a cluster virtual IP.

DNS discovery gives clients a name instead of requiring a Pod address. Service DNS names include the Service and namespace, which lets workloads communicate without hard-coding ephemeral Pod IPs. DNS does not make an empty endpoint list healthy. Verify both name resolution and endpoint membership when troubleshooting.

A Service selector generally uses equality-based label matching. Inspect the selector and labels directly. A Deployment may be fully Ready yet not selected because the Service’s label key or value drifted. This is the retail incident’s likely boundary: application health and service discovery are related but distinct checks.

### Configuration and sensitive data

A ConfigMap stores non-confidential configuration as key-value data or files. Pods can consume its values through environment variables, command arguments, or mounted volumes. This lets operators separate environment settings from an image. A Secret is intended for sensitive data such as credentials, but its existence does not automatically provide encryption at rest or safe access. Cluster configuration must control access and protect storage; applications and operators should avoid exposing secret values in logs or command output.

A Pod references configuration through its specification. If it references a missing ConfigMap or Secret, startup may be blocked depending on how the reference is declared. A volume mount can project keys as files. Environment values are read when a container starts, so changing the underlying object does not rewrite an already populated process environment. Mounted data updates are subject to Kubernetes projection behavior and application reload support. A rollout is often the predictable way to make configuration consumption explicit.

ConfigMaps and Secrets are namespaced. The Pod and referenced object need to be in the same namespace. This can cause a manifest that works in a development namespace to fail in production if the configuration object was not created there. Check the exact namespace and key names in the Pod event and object spec.

Keep configuration responsibilities clear. A ConfigMap is appropriate for a feature flag or service endpoint that is not secret. A Secret is a better API representation for a password, token, or key, paired with access controls and storage protections. Neither object is a general-purpose application database or a substitute for a managed secret lifecycle.

### Resource requests and limits shape execution

Containers can declare CPU and memory requests and limits. Requests inform scheduling and represent the resources the workload asks Kubernetes to reserve for placement decisions. Limits constrain resource use according to the resource’s enforcement behavior. If node capacity cannot satisfy requests, a Pod may remain Pending even when average historical use looks low. The scheduler uses declared requests as part of placement, so review them when diagnosing unscheduled replicas.

CPU is compressible: a container exceeding its CPU limit can be throttled. Memory is not compressible in the same way; exceeding a memory limit can result in termination due to an out-of-memory condition. Resource settings should reflect observed demand and operational objectives. Setting every limit to an arbitrary tiny value can produce throttling or restarts, while leaving requests out can make placement and capacity planning less predictable.

A namespace can define resource quotas and default policies that constrain aggregate use. Quota errors appear when a requested object would exceed the namespace’s configured allowance. This is different from node capacity: quota is an API-level namespace constraint, while schedulability depends on eligible node resources and other placement conditions. Read the error or event before changing the workload request.

For a small analytics service, set requests based on measured baseline and load behavior, then test under representative traffic. The exact values are application-specific, so do not infer them from an exam objective. The KCNA concept is how requests, limits, and scheduling relate, and how to identify which constraint is preventing progress.

## How it works in practice

The team first compares Service selection with Pod labels, then checks the target port and endpoint list. This sample uses a Deployment and an internal Service. The ConfigMap holds a non-secret feature setting; credentials would belong in a Secret with appropriate access controls.

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: dashboard-settings
  namespace: retail-analytics
data:
  REPORT_MODE: "summary"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: dashboard-api
  namespace: retail-analytics
spec:
  replicas: 2
  selector:
    matchLabels:
      app: dashboard-api
  template:
    metadata:
      labels:
        app: dashboard-api
    spec:
      containers:
        - name: api
          image: registry.example.org/retail/dashboard-api:1.8.0
          ports:
            - containerPort: 8080
          env:
            - name: REPORT_MODE
              valueFrom:
                configMapKeyRef:
                  name: dashboard-settings
                  key: REPORT_MODE
---
apiVersion: v1
kind: Service
metadata:
  name: dashboard-api
  namespace: retail-analytics
spec:
  selector:
    app: dashboard-api
  ports:
    - port: 80
      targetPort: 8080
```

Read back the relationship rather than assuming the three documents agree:

```bash
kubectl get pods -n retail-analytics --show-labels
kubectl get service dashboard-api -n retail-analytics -o yaml
kubectl get endpointslice -n retail-analytics -l kubernetes.io/service-name=dashboard-api
kubectl get configmap dashboard-settings -n retail-analytics -o yaml
kubectl describe deployment dashboard-api -n retail-analytics
```

If the EndpointSlice contains no addresses, check Pod readiness and selector labels. If it has addresses, verify the Service port and application listener. Avoid printing Secret data during an incident; inspect names, key presence, and access policy without exposing the value in ticket notes.

## Comparison

| Resource | Primary use | Typical lifetime or relationship |
|---|---|---|
| Deployment | Replicated stateless workload and rollout | Manages ReplicaSets and Pods |
| StatefulSet | Workload needing stable identity or storage association | Maintains ordinal identity and claim relationships |
| DaemonSet | Node-level workload on selected nodes | Places Pods according to node selection |
| Job | Run-to-completion work | Tracks completion of Pods |
| Service | Stable network endpoint and Pod selection | Tracks eligible matching endpoints |
| ConfigMap | Non-confidential settings | Referenced by Pods in the same namespace |
| Secret | Sensitive configuration representation | Access and storage protection remain necessary |

:::warning Common pitfalls
- **Using a Pod IP as a permanent endpoint.** Use Service discovery for changing replicas.
- **Assuming Ready Pods are automatically selected by every Service.** Compare labels and selectors.
- **Putting passwords in ConfigMaps.** Use Secrets and configure access and storage protections.
- **Expecting environment variables to refresh in a running process after a ConfigMap update.** Plan a restart or supported reload.
- **Choosing StatefulSet just because a workload stores data.** Confirm the need for stable identity and storage association.
- **Confusing a quota rejection with lack of node capacity.** Read the precise error and event.
:::

:::predict The dashboard Deployment has two Ready Pods, but the Service EndpointSlice contains no addresses after a label cleanup. The team also needs a non-secret report mode setting. Which objects should be inspected or used for these two issues?
Compare the Service selector with labels on the Deployment’s Pods and inspect the EndpointSlice to resolve the missing backend selection. Store the non-secret report mode in a ConfigMap and reference the correct key from the Pod template. Ready status describes the Pods’ health conditions; it does not prove that the Service selects them. A Secret is intended for sensitive values and would add no benefit for a public feature setting.
:::

```oca-lab
{
  "id": "kcna-fund1c-retail-selector-config-branch",
  "type": "branch",
  "title": "Restore dashboard discovery and configuration",
  "prompt": "Resolve the missing Service backends, then place the report setting in the appropriate object.",
  "start": "selector",
  "nodes": {
    "selector": {
      "prompt": "Two dashboard Pods are Ready, but the EndpointSlice has no addresses after a label cleanup. What is the next check?",
      "choices": [
        {
          "label": "Compare the Service selector with the live Pod labels and inspect EndpointSlice conditions before changing application code.",
          "next": "setting",
          "verdict": "best",
          "outcome": "The empty backend set is traced to the selection relationship",
          "explain": "Ready Pods do not become Service endpoints unless they match the selector and meet endpoint eligibility. The EndpointSlice confirms the Service currently has no addresses."
        },
        {
          "label": "Replace the Deployment with a StatefulSet because its Pods are not listed as Service endpoints.",
          "verdict": "avoid",
          "outcome": "A workload lifecycle change does not address selector evidence",
          "explain": "Stateful identity does not repair a mismatch between Service selector and Pod labels. Inspect the relationship already implicated by the empty EndpointSlice."
        }
      ]
    },
    "setting": {
      "prompt": "The application also needs a non-secret REPORT_MODE value. Where should the operator define it?",
      "choices": [
        {
          "label": "Put REPORT_MODE in a ConfigMap in the Pod's namespace and reference its key from the Pod template.",
          "verdict": "best",
          "outcome": "Non-confidential configuration is separated from the image",
          "explain": "ConfigMaps hold non-secret settings and can be consumed by Pods. Keep the object in the same namespace as the referring workload."
        },
        {
          "label": "Store the public mode value in a Secret and copy its contents into the ticket for convenience.",
          "verdict": "avoid",
          "outcome": "The wrong data classification increases handling risk",
          "explain": "A public feature setting is non-confidential and fits a ConfigMap. Secret values should not be exposed in ticket notes."
        }
      ]
    }
  }
}
```

:::exam-lens Exam focus
- Select common workload resources based on lifecycle behavior.
- Explain how Service selectors and ports connect clients to Pods.
- Distinguish ConfigMaps from Secrets and identify namespace requirements.
- Relate resource requests and limits to placement and runtime behavior.
:::

## Summary

- Deployments manage interchangeable replicas and rollouts through ReplicaSets.
- Services provide stable discovery and select endpoints using Pod labels.
- ConfigMaps hold non-confidential configuration; Secrets require access and storage protections.
- Requests influence placement, while limits constrain container resource use.
