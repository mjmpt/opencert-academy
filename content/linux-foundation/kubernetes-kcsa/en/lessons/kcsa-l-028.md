---
id: kcsa-l-028
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.3
lang: en
title: Denial of service across the control plane and workloads
summary: Recognize resource exhaustion paths in Kubernetes and select layered controls
  that preserve essential service while reducing abusive demand.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/flow-control/
  title: API Priority and Fairness
  checked: '2026-12-13'
  expect:
  - limited amount of queuing
  - requests are dispatched from queues
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas
  checked: '2026-12-13'
  expect:
  - ResourceQuota
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments
  checked: '2026-12-13'
  expect:
  - desired state
  - maxUnavailable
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
A public education platform experiences a sudden rise in failed API requests and delayed instructor logins. At the same time, a faulty import job creates Pods until its namespace reaches capacity, and an autoscaled web tier consumes the remaining node resources. The operations lead must identify which layer is overloaded and protect critical cluster operations without assuming one control stops every denial-of-service path.
:::

## What you need to know

### Denial of service has several resource targets

A denial-of-service (DoS) condition occurs when excessive or costly demand prevents legitimate users or systems from receiving an expected service. In Kubernetes, the target may be the API server, a controller, a node’s CPU or memory, a storage backend, or an application dependency. A request flood and a runaway workload can look similar to users, but they consume different resources and require controls at different layers.

For the control plane, many clients may make API calls or hold watches. A slow request can occupy concurrency for longer than usual, even if request volume is unchanged. API Priority and Fairness (APF) classifies API requests with FlowSchemas and assigns them to PriorityLevels. These levels provide separate concurrency limits. Queues absorb limited bursts, and fair queuing helps prevent one flow from starving others at the same priority. APF improves isolation, but it does not make the API server unlimited or protect application endpoints from network floods.

For workload resources, Kubernetes scheduling and admission operate on declared resource requests and limits. A namespace ResourceQuota can limit aggregate resource requests, limits, object counts, and other supported resources. When a quota applies to CPU or memory, new Pods must specify the relevant request or limit values or admission may reject them. A quota is scoped to a namespace and controls resource allocation through API admission. It is not a real-time firewall and does not guarantee that the node has capacity for every allowed request.

### Capacity controls and availability controls differ

Resource requests inform scheduling and resource accounting. Limits constrain certain container resource consumption behaviors. ResourceQuota limits aggregate usage or object counts in a namespace. A LimitRange can set defaults or constrain per-object values. These controls can reduce the blast radius of a noisy tenant, but they must align with workload behavior. A quota that is too low can block routine rollout or recovery; a quota that is too high may not contain the failure mode.

Deployment rollout settings also affect capacity during change. A rolling update may temporarily create additional Pods depending on `maxSurge`, while `maxUnavailable` controls how many replicas can be unavailable during the update. A deployment that cannot create replacement Pods because a quota is exhausted may stall. Operators should account for rollout headroom and not confuse scaling policy with an admission control.

Network and application controls sit farther out. An ingress or external load balancer can apply request filtering or rate control when supported. Application code should bound expensive operations and protect dependencies with timeouts and concurrency controls. NetworkPolicy controls Pod network communication, but it is not a generic rate limiter. No single Kubernetes object is a complete DoS defense.

| Control | Primary scope | What it helps with | Important limit |
|---|---|---|---|
| API Priority and Fairness | kube-apiserver requests | Separates request classes and limits starvation | Applies to API request handling, not application traffic |
| ResourceQuota | Namespace admission and aggregate allocation | Bounds selected aggregate resources or object counts | Does not create physical capacity or cap external traffic |
| Requests and limits | Pod and container resources | Supports scheduling and resource ceilings | Incorrect values can impair workload behavior |
| Deployment rollout settings | Replica replacement during rollout | Controls temporary availability and surge behavior | Does not limit arbitrary API clients or traffic floods |
| Ingress or application rate controls | External or application request path | Reduces abusive or expensive request rates | Must be configured in the actual traffic path |

### Observe symptoms before changing limits

API latency, throttling responses, rejected requests, queue metrics, node pressure, Pod restarts, and application latency point to different failure domains. Determine whether demand is malicious, accidental, or simply above planned capacity. Correlate timestamps across API server metrics, audit logs, workload events, and the external request path. A single high CPU graph cannot identify which tenant or API flow caused the pressure.

APF can also reject requests during sustained load or when existing requests become slow and occupy concurrency. Increasing concurrency is not automatically safer because it can move pressure to downstream storage or handlers. Likewise, increasing a Pod quota may allow a faulty job to consume more resources. Make one scoped adjustment, observe the result, and preserve a rollback path.

## How it works in practice

The education platform first checks whether the login failures coincide with API server overload or only with the web application. API server telemetry shows a burst from an import service account alongside slower requests. The team reviews FlowSchemas and PriorityLevelConfigurations to confirm which class receives the import client’s requests and whether built-in controller and leader-election traffic remain isolated. If the import is unnecessary, the team pauses that client through its job owner and corrects its retry behavior. APF settings are changed only after the classification and impact are understood.

The runaway job is in namespace `imports`. The team inspects its current quota and usage, then places a bounded quota appropriate to expected job volume. Example manifest:

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: import-capacity
  namespace: imports
spec:
  hard:
    pods: "20"
    requests.cpu: "8"
    requests.memory: 16Gi
```

Apply and inspect through the normal change process:

```sh
kubectl apply -f import-quota.yaml
kubectl describe quota import-capacity -n imports
kubectl get pods -n imports -o wide
```

The quota limits admitted Pod count and aggregate requested CPU and memory in that namespace. The value is an example, not a universal safe limit. Administrators must size it against capacity and operational needs, and ensure the workloads specify requests. The team also fixes the job’s retry condition so quota rejection does not trigger a rapid resubmission loop.

Next, the web tier is checked separately. Its Deployment rollout policy and autoscaling behavior are compared with node capacity and namespace quota. The team reserves headroom for routine rollout, avoids a surge value that cannot be admitted, and verifies that the ingress path has appropriate request controls. If a node is already under pressure, raising the Deployment replica count could worsen the incident. Scaling is only useful when capacity and dependencies can support it.

For a sustained incident, communicate which functions are degraded and preserve evidence. Review audit records for unusual API calls, events for scheduling and admission failures, and application logs for expensive endpoints. If abusive traffic reaches the external edge, use controls there while protecting API server capacity separately. After stabilization, run a controlled load exercise in a nonproduction environment and verify that critical controllers and user-facing requests still receive service under the expected failure conditions.

## Case review

Use timestamps to align API server latency and request classification with quota events, Deployment rollout state, Pod resource requests, and node conditions. These are competing but potentially simultaneous failure domains. If import retries drive API load, pause or correct the job with its owner; if creates are rejected at quota, check whether the quota is intentionally bounding the workload; if nodes are pressured, inspect actual Pod use and scheduling headroom. Preserve rollout availability while changing one scoped factor at a time. Confirm recovery with the corresponding metric or event, not only a user report that logins feel faster.

:::predict Evidence: API latency rises during an import burst, the import namespace reaches its Pod quota, and node memory pressure begins after a web Deployment rollout. Which single control should the operator change first to address all three symptoms?
There is no single control that addresses all three. Separate the API request pressure, namespace admission limit, and node memory pressure. Check APF classification and client behavior, quota usage and rejected creates, then Pod requests, limits, and node conditions. Changing the quota alone will not solve API or node pressure and may admit more work.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-028-case-branch",
  "type": "branch",
  "title": "Import and rollout pressure",
  "prompt": "API latency coincides with import requests. The imports namespace is at Pod quota. Node memory pressure begins during a web rollout.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Choose the first response.",
      "choices": [
        {
          "label": "Pause or correct the import job with its owner while separately checking APF signals, quota events, and node resource evidence.",
          "verdict": "best",
          "outcome": "Evidence-based containment",
          "explain": "This limits the known noisy source and preserves diagnosis of three distinct layers.",
          "next": "resolution"
        },
        {
          "label": "Increase the imports quota and APF concurrency together so retries can finish.",
          "verdict": "avoid",
          "outcome": "Risk remains",
          "explain": "That may admit more work and increase downstream pressure without identifying the cause."
        }
      ]
    },
    "resolution": {
      "prompt": "The web rollout has pending replicas and the node reports memory pressure.",
      "choices": [
        {
          "label": "Delete pending replicas and disable the quota permanently.",
          "verdict": "avoid",
          "outcome": "Risk remains",
          "explain": "This can reduce availability and remove a useful namespace boundary without fixing resource sizing."
        },
        {
          "label": "Review Pod requests and actual use, quota headroom, and rollout settings before adjusting capacity; verify availability after one scoped change.",
          "verdict": "best",
          "outcome": "Evidence-based containment",
          "explain": "The remaining evidence concerns workload and node capacity, which quota or APF changes alone cannot resolve."
        }
      ]
    }
  },
  "trademark": "Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating APF as a web traffic shield.** It governs API server request handling; protect application ingress on its actual traffic path.
- **Assuming quota guarantees node capacity.** Quota bounds admitted aggregate values, while actual capacity and competing namespaces still matter.
- **Omitting workload requests.** A quota enforcing CPU or memory can cause admission rejection when new Pods omit required values.
- **Setting quotas without rollout headroom.** A Deployment may be unable to create surge replicas during an update.
- **Increasing concurrency during every incident.** More concurrent API work can transfer pressure to handlers or storage.
- **Changing several controls at once.** Use metrics and scoped changes so the effect and rollback remain clear.
:::

:::exam-lens Exam focus
- Distinguish control plane API exhaustion from workload resource exhaustion and application request floods.
- Explain how APF classifies, isolates, queues, and dispatches Kubernetes API requests.
- Select namespace quotas and resource declarations to limit a noisy workload’s allocation.
- Recognize why rollout capacity and external traffic controls require separate planning.
:::

## Summary

- DoS can target control plane request handling, workload resources, storage, or application dependencies.
- APF helps isolate API request classes and reduce starvation, within finite server capacity.
- ResourceQuota limits selected namespace allocations and can reject Pods that omit required resource declarations.
- Deployment rollout and ingress controls address different availability risks.
- Diagnose the constrained layer, apply a scoped control, and verify recovery with telemetry.
