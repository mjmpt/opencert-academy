---
id: cnpe-l-008
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-1.3
lang: en
title: Apply workload defaults and resource bounds
summary: Combine LimitRange and ResourceQuota so tenant Pods have useful defaults and stay within reviewed bounds.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/policy/limit-range/
  title: Limit Ranges (Kubernetes)
  checked: '2026-12-13'
  expect:
  - limit ranges
  - defaultRequest
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas (Kubernetes)
  checked: '2026-12-13'
  expect:
  - resource quotas
  - requests.cpu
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
A digital services group offers self-service namespaces to application teams. One team deploys containers without resource requests, while another sets a memory limit far above its normal need. The platform wants safe per-container defaults and guardrails, while preserving a namespace-wide budget that reflects actual shared capacity.
:::

## What you need to know

### The two controls solve different problems

LimitRange applies constraints and defaults to individual objects or containers in a namespace. Depending on the resource type, it can establish minimum and maximum values, a maximum ratio, and default request or limit values. This helps keep one Pod specification within an approved shape and can supply values when the manifest omits them.

ResourceQuota accounts for aggregate consumption across a namespace. It can cap the sum of requests or limits, along with object counts and other supported resources. A LimitRange does not replace that aggregate accounting. A namespace with sensible per-container defaults could still create hundreds of Pods unless another control limits the total. Conversely, a ResourceQuota can set a total ceiling but does not choose a sensible value for each new container.

Use both when the platform needs an individual workload contract and a tenant budget. The sequence of admission evaluation and the resulting field values matter when reviewing rejected objects. In particular, a defaulted request may be counted against a quota. Test actual Pod submissions against the cluster version and enabled admission configuration rather than inferring behavior from YAML alone.

### Defaults are policy, not workload tuning

Defaults make an omitted field predictable. They do not prove that the chosen value matches an application's real demand. A memory request that is too small can lead to poor placement decisions; a high request can waste schedulable capacity. A CPU limit can restrict burst behavior. A memory limit can cause termination under memory pressure when a container exceeds its limit. Tune defaults from measurements, workload class, and service objectives.

Default requests and limits should form a coherent policy. When a LimitRange supplies a default limit but not a request, Kubernetes behavior can result in the limit also serving as the request for that resource. That can reserve much more than an application's normal demand. Administrators should explicitly decide what should be requested and what should be the maximum, then test a manifest that omits each field. Inspect the admitted object to see the defaults that actually took effect.

Minimum and maximum constraints provide validation at admission. A Pod whose container asks for less than a minimum or more than a maximum is rejected. A maximum-to-request ratio can prevent a container from having a very small scheduler request and a vastly larger runtime ceiling. These bounds are per object or container according to the LimitRange type. They do not enforce an application-wide replica count or node-level fairness.

### Workload classes and tenant interfaces

One set of defaults rarely fits every workload. A latency-sensitive API, a batch transformer, and a development sandbox have different demand profiles. Platform teams can expose a few reviewed workload classes through templates or a platform API. Each class can set an expected request range and provide a clear quota impact. Avoid a large set of unexplained knobs that transfers platform policy to every caller.

Labels may help inventory workload classes, but a label does not change resource accounting by itself. Any automation that selects a class must validate that the requested class is allowed for the tenant. Keep the enforcement boundary in admission configuration and quota policy, not in a catalog description alone. Record ownership so an application team can explain unusual resource behavior.

## How it works in practice

For the `search` namespace, the platform team defines a modest default and an upper bound for containers. The values are illustrative. A production rollout should derive them from workload data and the node pool's capacity.

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: container-policy
  namespace: search
spec:
  limits:
  - type: Container
    defaultRequest:
      cpu: 250m
      memory: 256Mi
    default:
      cpu: "1"
      memory: 1Gi
    min:
      cpu: 100m
      memory: 128Mi
    max:
      cpu: "2"
      memory: 2Gi
```

The namespace also receives an aggregate quota. It ensures that reasonable individual Pods do not collectively consume unlimited declared capacity.

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: search-budget
  namespace: search
spec:
  hard:
    requests.cpu: "16"
    requests.memory: 32Gi
    limits.cpu: "32"
    limits.memory: 64Gi
    pods: "100"
```

Apply the policies through the team's normal reviewed deployment process, then inspect them:

```sh
kubectl apply -f search-limitrange.yaml
kubectl apply -f search-quota.yaml
kubectl describe limitrange container-policy -n search
kubectl describe resourcequota search-budget -n search
```

Submit a test Pod with no requests or limits to a non-production namespace using the same policy. Read the stored Pod spec after admission and check the resulting values. Submit a second manifest with memory above the maximum and confirm that admission rejects it. Then create enough representative test Pods to approach the aggregate quota and observe which creation is rejected. Delete test objects and confirm usage falls. This validates defaulting and aggregate enforcement separately.

When a rollout fails, inspect the event and the namespace's quota usage. An error naming a LimitRange constraint calls for a manifest or class adjustment. A quota rejection calls for capacity and ownership review. A Pod that passed admission but cannot schedule calls for a node capacity, taint, affinity, or request analysis. Do not fix all three symptoms by raising every limit. Preserve the rejected manifest and its event message in the change record. That evidence lets the platform owner reproduce the policy decision and distinguish a configuration error from a transient capacity shortage.

### Comparison table

| Policy | Scope of evaluation | Useful for | Does not provide |
|---|---|---|---|
| LimitRange default | Individual container or supported object | Making omitted resource values predictable | A namespace total budget |
| LimitRange maximum/minimum | Individual container or supported object | Rejecting unreasonable requests or limits | Scheduling capacity on a node |
| ResourceQuota | Aggregate namespace usage | Bounding total requests, limits, or object counts | Per-container tuning guidance |
| Pod template or platform class | Workload conventions | Giving teams a supported starting configuration | Enforcement unless admission and quota policies back it |

### Diagnostic follow-up: interpret an admission result correctly

A test Pod omits requests and limits. After admission, its stored specification shows the LimitRange defaults. A second Pod asks for memory above the configured maximum and is rejected. These are separate LimitRange results: defaulting supplies values that were omitted, while the maximum rejects a value outside the allowed individual-container range. Neither result describes the namespace's aggregate budget. Check ResourceQuota separately to understand total requests, limits, and object counts.

If a Pod passes admission but is Pending, read scheduler events and compare its effective requests with allocatable capacity on eligible nodes. A LimitRange default can change the request used for placement, but it does not make capacity available on a node. If the Pod is admitted and Ready but the application performs poorly, inspect application signals and workload metrics instead of raising the quota. Preserve the submitted manifest, admitted Pod spec, rejection event, and quota usage in the ticket so the platform owner can identify which control acted.

A useful review record includes the namespace, submitted manifest, admitted Pod values, relevant LimitRange and ResourceQuota names, and the event that explains rejection or scheduling failure. Capture the effective object after admission rather than assuming the manifest was stored unchanged. When the team changes a default or maximum, repeat both the omitted-value and over-maximum tests. Then remove the test objects and confirm quota usage falls as expected. Keep this evidence with the policy revision so a future operator can distinguish a changed admission default from a workload-specific update.

:::predict The API rejects a container whose memory limit is above the LimitRange maximum, while another Pod with omitted values is admitted with defaults. Which control handled each result, and what must be checked separately for namespace totals?
The LimitRange maximum rejected the oversized individual value, and LimitRange defaults filled omitted values. Check ResourceQuota separately for aggregate namespace requests, limits, and object counts.
:::

:::warning Common pitfalls
- **Using only a quota.** Workloads can still have unsuitable per-container values; add validated defaults and bounds where needed.
- **Assuming defaults are harmless.** A default request affects scheduling and quota use, so test admitted manifests.
- **Confusing admission rejection with scheduling failure.** Read events and policy usage before changing the workload.
- **Giving every workload the same profile.** Use a small set of evidence-based classes for genuinely different demand patterns.
- **Treating labels as enforcement.** A label records metadata unless an admission policy or controller acts on it.
:::

:::exam-lens Exam focus
- Compare per-container LimitRange controls with namespace ResourceQuota accounting.
- Predict how omitted requests or limits can affect the admitted Pod and budget.
- Select the relevant evidence for an admission error versus a scheduling failure.
- Explain why defaults and ceilings need workload measurements and review.
:::

## Summary

- LimitRange shapes individual workload values; ResourceQuota caps namespace totals.
- Defaults affect placement and accounting, so inspect the admitted object.
- A rejected object and an unschedulable Pod indicate different failure stages.
- Workload classes can simplify self-service when backed by enforceable policy.
- Validate both controls with representative test objects before production use.
