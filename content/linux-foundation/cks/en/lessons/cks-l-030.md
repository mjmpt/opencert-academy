---
id: cks-l-030
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.3
lang: en
title: Isolate tenants with Kubernetes namespaces and sandboxed runtimes
summary: Combine control-plane authorization and workload isolation according to tenant risk.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/multi-tenancy/
  title: Multi-tenancy
  checked: '2026-12-13'
  expect:
  - The most important type of isolation for the control plane is authorization
  - Sandboxing provides a way to isolate workloads running in a shared cluster
- url: https://kubernetes.io/docs/concepts/containers/runtime-class/
  title: Runtime Class
  checked: '2026-12-13'
  expect:
  - you can specify a runtimeClassName in the Pod spec to use it
  - If no runtimeClassName is specified, the default RuntimeHandler will be used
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
A software company hosts internal build jobs for several product teams in one Kubernetes cluster. Most jobs run reviewed code, but one team accepts customer supplied plugins that execute during builds. A namespace boundary helps teams manage API objects, yet security review asks whether that boundary is sufficient for untrusted code and how to select stronger isolation without disrupting ordinary services.
:::


:::predict A tenant’s namespace Role is narrow and its network policy is enforced, but the tenant can create RuntimeClass objects and customer plugin jobs share the ordinary node runtime; which administrative correction addresses the demonstrated gap?
Remove tenant write access to the cluster-scoped RuntimeClass resource and have central administrators configure and validate the sandbox handler before assigning it to the plugin workload. Namespace RBAC and network policy do not constrain shared runtime configuration or strengthen execution isolation.
:::

## What you need to know

### Match the boundary to the tenancy risk

Kubernetes multi-tenancy can mean separate teams, separate instances of an application, or customers sharing infrastructure. Start by identifying what each tenant can do, what data it can access, and which cluster-wide resources it needs. There is no single built-in Tenant object that automatically supplies a complete boundary. Operators assemble controls from namespaces, authorization, quotas, network policy, storage choices, and sometimes virtualized control planes or dedicated clusters.

A namespace is a logical scope for many API objects. It allows teams to reuse object names and lets administrators apply namespace-scoped Roles, RoleBindings, and NetworkPolicies. It also offers a place to set quotas and policies. Namespace separation is useful, but it does not isolate cluster-scoped resources such as CustomResourceDefinitions, StorageClasses, and admission webhooks. A tenant that can modify shared cluster-scoped objects can affect other tenants.

Authorization is the key control-plane boundary. Give each team rights only in the namespaces it operates. Cluster-wide administration should remain with a small trusted group. Ensure tenants cannot modify or disable the policies meant to constrain them. Namespaces must be backed by data-plane controls: Kubernetes documentation notes that network policies require a supporting network plugin, and resource quotas help address noisy-neighbor consumption but do not protect every shared resource.

### Choose namespace, virtual control plane, or cluster separation

A namespace per workload allows policies to be tuned closely. A namespace per tenant can make common quotas and delegated administration easier, but can reduce workload-specific policy control. These choices can be combined with naming and lifecycle conventions. When tenants need control over cluster-wide API resources or strong separation of control-plane changes, a virtual control plane per tenant may fit. It carries more operational cost and does not remove data-plane risks on shared worker nodes.

A dedicated cluster provides a clearer administrative and failure boundary, but takes more infrastructure and maintenance. The decision should weigh tenant trust, regulatory obligations, blast radius, operational capacity, and compatibility. Do not claim that a namespace is equivalent to a virtual machine or a separate cluster. It scopes API objects; it does not create a separate kernel.

### Sandboxed containers and RuntimeClass

Ordinary containers use operating system level isolation and share the host kernel. For untrusted code or workloads that need a stronger boundary, sandboxing can place each Pod into a separate execution environment, such as a virtual machine or userspace kernel. It adds overhead and may affect compatibility. Apply it selectively where the threat model justifies the cost.

RuntimeClass lets a Pod request a configured container runtime handler. The cluster operator must configure the runtime on nodes and create a corresponding RuntimeClass object. The Pod uses `runtimeClassName` to select it. This field does not install or configure a sandbox by itself. If the class does not exist or the node runtime cannot handle it, the Pod fails. A default runtime is used when the Pod omits the field.

If only some nodes support a runtime, configure RuntimeClass scheduling constraints so Pods are placed on compatible nodes. Account for runtime overhead in scheduling where appropriate. Protect RuntimeClass create and update rights because changing a cluster-wide runtime mapping can affect workloads beyond one namespace. Test the runtime with representative images and probes before moving production workloads.

## How it works in practice

For the build service, create a namespace for the team, bind its operators to namespaced resources, add quota and network controls, and reserve a sandbox runtime for customer plugin jobs. The following RuntimeClass assumes the container runtime handler named `sandboxed` has already been configured on eligible nodes:

```yaml
apiVersion: node.k8s.io/v1
kind: RuntimeClass
metadata:
  name: sandboxed
handler: sandboxed
```

A Pod can select that class in its spec:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: plugin-runner
  namespace: build-customer-a
spec:
  runtimeClassName: sandboxed
  serviceAccountName: plugin-runner
  automountServiceAccountToken: false
  containers:
    - name: runner
      image: registry.example.invalid/build/runner:2.4.1
      resources:
        requests:
          cpu: 250m
          memory: 256Mi
        limits:
          cpu: '1'
          memory: 1Gi
```

The image reference is illustrative. Use an approved registry and pinned image digest under the organization's supply-chain policy. Disabling automatic service account token mounting is appropriate only if the job does not need Kubernetes API access; test the build workflow before enforcing it. Do not attach host paths or privileged settings as a workaround for a sandbox incompatibility. If the workload genuinely needs privileged host access, reassess whether it belongs in this shared tenant pool.

Before admission, confirm the runtime configuration exists on every node eligible for the Pod. Then check that the RuntimeClass handler maps to the intended runtime, inspect scheduling events, and verify the Pod actually starts under the expected node runtime using approved node observability. A manifest that names a class is a request to the cluster, not proof that the runtime is installed or that the workload has the intended security boundary.

Review access from a tenant identity and from the service account. For example, check whether a team can list pods only in its own namespace, and whether it can create privileged Pods or change RuntimeClass objects. Inspect effective RoleBindings and cluster bindings, then test with representative identities. Make sure a namespace administrator cannot grant itself access to protected namespaces through a cluster-scoped binding.

Finally, validate network and storage assumptions. If build workers need only source control and an artifact service, define egress accordingly using a network plugin that enforces NetworkPolicy. Keep tenant data in appropriately scoped claims and avoid node-local storage patterns that could expose one tenant's data to another. Quotas can constrain CPU, memory, or object counts when configured, but they do not prove that tenants cannot observe each other's traffic or kernel state.

## Comparison

| Isolation option | Boundary provided | Operational consideration |
| --- | --- | --- |
| Namespace with RBAC and policy | Namespaced API objects and delegated access | Requires coordinated authorization, network, quota, and storage controls |
| Virtual control plane | Tenant-specific API control plane and cluster-scoped API resources | More components to operate; shared worker data-plane risks remain |
| Sandboxed runtime | Stronger execution boundary for selected Pods | Requires runtime setup, scheduling support, and compatibility testing |
| Dedicated cluster | Separate cluster administration and failure scope | Higher infrastructure and maintenance cost |

:::warning Common pitfalls
- Treating a namespace as a complete security boundary. Add authorization and data-plane controls.
- Giving tenant administrators access to cluster-scoped objects. Keep shared policy and runtime configuration under central control.
- Assuming RuntimeClass creates the runtime. Configure compatible CRI handlers on nodes first.
- Setting `runtimeClassName` without checking node support. Use scheduling constraints and inspect Pod events.
- Applying sandboxing to every workload without measuring overhead and compatibility. Target the untrusted execution path.
- Assuming virtual control planes isolate shared worker nodes. Add data-plane controls or use dedicated nodes or clusters for that risk.
:::

:::exam-lens Exam focus
- Distinguish API control-plane isolation from workload data-plane isolation.
- Select namespace isolation for scoped API access, then add supporting controls for network and resource sharing.
- Recognize when cluster-scoped objects or tenant control requirements call for virtual control planes or separate clusters.
- Explain why untrusted code may warrant sandboxed execution beyond ordinary container isolation.
- Know that RuntimeClass selects a configured handler and requires node support.
:::

## Summary

- Kubernetes multi-tenancy is a design assembled from multiple controls.
- Namespaces scope many API objects but do not isolate cluster-scoped resources or host kernels.
- Authorization is foundational because tenants who can change policies can bypass them.
- Sandboxed runtimes strengthen execution isolation for selected risky Pods.
- RuntimeClass references configured node runtime handlers and can fail when support is absent.
