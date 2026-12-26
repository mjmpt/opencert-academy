---
id: ckad-l-4.4
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.4
lang: en
title: Defining container resource requirements
summary: Set resource requests and limits from workload evidence and diagnose their
  different effects.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  title: Resource Management for Pods and Containers
  checked: '2026-12-17'
  expect:
  - for each container, you can specify resource limits and requests
  - the kube-scheduler uses this information to decide
- url: https://kubernetes.io/docs/concepts/policy/resource-quotas/
  title: Resource Quotas
  checked: '2026-12-12'
  expect:
  - A ResourceQuota can also limit the quantity of objects that can be created in
    a namespace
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
A media company is moving a thumbnail worker into a shared Kubernetes cluster. The first rollout fits on a large test node but leaves Pods Pending in production, where nodes are smaller and other teams share capacity. The service owner has copied a memory limit from a different workload and omitted CPU requests. The operator must define honest resource requirements that support placement and keep runtime behavior within a known boundary.
:::

## What you need to know

### Resource requirements belong to containers

For each container, the Pod specification can declare CPU and memory requests and limits under `resources`. A request expresses the resource amount used for scheduling decisions. A limit sets a maximum for the container at runtime. The scheduler considers a Pod's requests against node allocatable resources and other placement constraints. It does not schedule by looking at the container's recent average usage.

A request is not a guarantee that the application will continuously consume that amount. It is a planning input. CPU is expressed in CPU units, where `1` is one vCPU or core and `100m` is one tenth of a CPU. Memory is expressed in bytes with supported quantity suffixes such as `Mi` and `Gi`. Use Kubernetes quantity syntax consistently. `500m` CPU means half a CPU, while `500Mi` is a memory quantity. These suffixes describe different dimensions.

A limit is an upper bound for a container. CPU usage above its limit is throttled. Memory is not throttled in the same way. If memory use exceeds the limit, the container may be terminated by the kernel, commonly appearing with an `OOMKilled` reason. An operator should set memory limits based on measured behavior and an appropriate safety margin, while remembering that node-level memory pressure can also affect Pods.

### Choose values from workload evidence

Start with the application's profile. A short-lived conversion task may need more CPU during a brief burst and then exit. A latency-sensitive API may need a steady CPU request to support placement and a CPU limit that avoids unfair use of a shared node. A cache may need memory sized for its working set, while a streaming worker may process bounded chunks and need less. A copied value is not a sizing method.

Review historical usage under representative load, including startup and peak periods. Requests set too low can lead to dense scheduling and contention. Requests set too high can leave capacity unusable and prevent Pods from fitting. Limits set too low can throttle CPU or terminate memory-heavy processes. Missing requests can produce placement behavior that differs from the team's capacity assumptions. If a namespace LimitRange supplies defaults, inspect the admitted Pod to see the effective values.

A basic container declaration looks like this:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: thumbnail-worker
spec:
  containers:
    - name: worker
      image: registry.example.invalid/media/thumbnailer:v3
      resources:
        requests:
          cpu: "250m"
          memory: "256Mi"
        limits:
          cpu: "750m"
          memory: "512Mi"
```

The image hostname is illustrative. For a real deployment, use the organization's approved registry and a maintained image reference. The resource block requests a quarter CPU and 256 MiB for scheduling, and caps runtime use at three quarters of a CPU and 512 MiB. A memory value includes a unit so the manifest is unambiguous. Kubernetes does not require the request to equal the limit.

### Requests aggregate at Pod scheduling time

A Pod with multiple application containers has resource requirements that the scheduler must account for together. Init containers have different execution semantics: scheduling must account for the highest relevant init-container requirement as well as the sum of regular containers, subject to Kubernetes' resource accounting rules. You do not simply add every init container request as though all init containers run concurrently.

For a simple Pod with two regular containers requesting `200m` CPU and `300m` CPU, the scheduling CPU request is the sum of those concurrent container requests. A sidecar is not free just because it is not the primary application. Include its request when reasoning about fit. If a node has 900m of allocatable CPU remaining but a Pod requests 1 CPU, that Pod cannot fit there even if observed application CPU is currently low.

Requests and limits also interact with namespace policy. A ResourceQuota can limit total `requests.cpu`, `requests.memory`, `limits.cpu`, or `limits.memory`. A Pod can fit on a node yet fail namespace admission if the quota is exhausted. Conversely, quota headroom does not ensure that a node can satisfy the request. When a task supplies both a quota error and a node scheduling error, diagnose each at its own scope.

## Worked example

A team has measured a thumbnail worker during a production-like batch. Typical CPU use is around 180m, and short bursts reach 520m. Memory use is usually 190 MiB and peaks at 390 MiB during large images. The current manifest requests 50m CPU and 128Mi memory, then sets limits of 100m CPU and 256Mi memory.

The request values understate observed demand. The CPU limit is lower than the measured burst, so the container can be throttled during conversion. The memory limit is below the measured peak, so the process can exceed it and be terminated. The team should review repeated runs, input sizes, and acceptable latency, then select values with enough headroom. It might test a 250m CPU request, a 750m CPU limit, a 256Mi memory request, and a 512Mi memory limit, as in the example manifest. Those are starting values for a controlled rollout, not universal answers.

The operator then checks the Deployment's admitted Pod template and observes the rollout. If the Pod remains Pending, inspect its events and node allocatable resources. If it starts but CPU throttling is high, compare usage and throttling with its limit. If it exits with `OOMKilled`, inspect memory use and the termination state. Adjust one cause at a time, then repeat representative load tests. This process turns requirements into an operational hypothesis that can be checked.

## Comparison: request and limit

| Property | Request | Limit |
| --- | --- | --- |
| Primary purpose | Scheduling and resource planning | Runtime ceiling |
| CPU effect | Contributes to scheduler placement | Excess use is throttled |
| Memory effect | Contributes to scheduler placement | Excess use can lead to termination |
| Common failure clue | Pod Pending with insufficient resources | Throttling or `OOMKilled` |

Setting request equal to limit is valid when the workload and policy call for it, but it is not mandatory. A lower request than limit allows burst use while scheduling based on a smaller baseline. This can improve utilization, but only if the node has real headroom for bursts. A limit does not reserve capacity. A request does not cap consumption.

:::warning Common pitfalls
- Writing `250` when you intend 250 millicores. In CPU quantity syntax, `250` means 250 CPUs; use `250m` for a quarter CPU.
- Omitting memory units. Use clear quantities such as `256Mi` or `1Gi` rather than ambiguous bare numbers.
- Setting a request from an idle snapshot. Observe representative peak and startup behavior before selecting values.
- Assuming a request is a hard ceiling. Runtime use can exceed a request when a limit permits it and resources are available.
- Assuming CPU and memory limits fail in the same way. CPU is throttled; memory overuse can result in termination.
- Forgetting sidecars when calculating Pod fit. Concurrent regular containers contribute to the Pod's scheduling requirement.
- Copying a limit that is below normal peak demand. This can create predictable throttling or memory termination.
- Treating a successful API create as proof that the Pod can schedule. Admission and node placement are separate stages.
:::

:::exam-lens Exam focus
The objective asks you to define resource requirements for a workload. Identify what the scheduler uses, how CPU quantities are written, and what happens when runtime use reaches a limit. Translate a stated measurement or scheduling symptom into a request or limit decision. Keep namespace quota separate from an individual container's resource block. If the task gives exact workload behavior, use it; do not infer a universal request from the image name or application category.

Declare CPU and memory requests and limits in each container's `resources` block. Requests guide placement; limits constrain runtime use. CPU limits throttle excess usage, while memory above a limit can terminate a container. Size requirements from representative workload evidence, include sidecars in Pod calculations, and troubleshoot admission, scheduling, and runtime symptoms separately.
:::

:::predict A Pod is admitted but remains Pending with an event reporting insufficient memory on eligible nodes; the namespace quota has headroom. Which resource values and scope should be checked?
Compare the Pod’s effective memory requests and eligible nodes’ allocatable memory, including concurrent containers, before changing namespace quota.
:::

## Summary

- Declare CPU and memory requests and limits in each container resource block.
- The scheduler evaluates the Pod using the sum of its containers’ requests.
- CPU limits throttle usage, while memory-limit breaches can cause container termination.
- Use representative workload evidence and include sidecars when sizing a Pod.
- Separate admission, scheduling, and runtime symptoms during troubleshooting.
