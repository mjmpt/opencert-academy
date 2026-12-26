---
id: kcsa-l-004
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-1.4
lang: en
title: Choose isolation boundaries for Kubernetes workloads
summary: Use namespaces, Pod controls, and network policy as separate layers of workload isolation.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Privileged
  - Baseline
  - Restricted
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission (Kubernetes)
  checked: '2026-12-13'
  expect:
  - enforce
  - warn
  - audit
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
A software company runs a customer API and an internal report worker in one Kubernetes cluster. A new team requests a namespace, but the security engineer finds that namespaces alone do not stop Pod traffic or prevent privileged containers from requesting host access. The change window must add practical isolation while preserving the API's database path.
:::

## What you need to know

### Isolation has layers

Isolation limits which components, identities, or workloads can affect one another. Kubernetes offers several controls, but no single control creates a complete security boundary for every threat. A namespace groups API objects and scopes many namespaced resources. RBAC can limit who may read or change those objects. Pod Security Admission can restrict workload specifications. NetworkPolicy can limit selected Pod traffic when the network implementation enforces it. Node and runtime controls address additional host and process risks.

Think of these layers as different questions. Who can change this workload is an authorization question. What host privileges can a Pod request is a Pod configuration question. Which Pods may connect is a network policy question. Can one tenant safely share a kernel or node with another is a stronger workload separation question. A namespace is useful for organization and policy scope, but it does not by itself provide a separate kernel, network, or control plane.

### Namespaces create an API grouping boundary

A namespace gives namespaced objects a scope and a place to attach policy. Teams can use separate namespaces for environments or workloads with different owners. RBAC bindings, resource quotas, admission labels, and network policies can then be applied deliberately. Namespaces do not isolate cluster-scoped resources such as Nodes, and a user with broad cluster permissions can still cross namespace boundaries.

Labels matter because policy selectors use them. A typo or an overly broad selector can leave a workload outside intended controls or include unrelated Pods. Establish who can edit namespace labels and inspect admission configuration changes through the normal review path. Do not treat a namespace name such as restricted as proof that controls are active.

### Pod Security Standards constrain host-facing behavior

The Kubernetes Pod Security Standards define three policy levels. Privileged is intentionally permissive. Baseline prevents known privilege escalations while allowing common workload patterns. Restricted applies stronger hardening expectations and is aimed at security-sensitive workloads. These are policy profiles, not isolation technologies that create a virtual machine boundary.

Profiles cover Pod fields with security consequences, including host namespaces, hostPath volumes, privileged containers, capabilities, seccomp, and user identity settings. Restricted workloads may need explicit configuration such as running as non-root and dropping Linux capabilities. Requirements are versioned, so clusters should select a policy version and test workloads when upgrading Kubernetes. A policy can reject manifests that previously worked.

Pod Security Admission is built into Kubernetes as an admission controller. Namespace labels select a profile and mode. Enforce rejects nonconforming Pod requests. Warn returns a warning to the requesting client while allowing the request. Audit adds an audit annotation for policy violations. These modes can use different levels, which supports gradual rollout. A team can audit and warn before enabling enforcement, then fix violations and switch to enforce.

### Network policy is a separate boundary

NetworkPolicy selects Pods and describes allowed ingress or egress behavior. Kubernetes does not guarantee every cluster network will implement it. A network plugin must support NetworkPolicy for the objects to have effect. Start with a clear application flow diagram, then allow required paths and test expected and prohibited connections.

A default-deny policy can reduce accidental reachability, but it can also interrupt DNS, metrics, health checks, or external dependencies if those flows are not added. Kubernetes NetworkPolicy rules are additive. A policy selecting a Pod can permit traffic matching its rules, and multiple policies can contribute allowed traffic. Review all applicable policies, not just the newest manifest. Network policy also does not replace authentication or encryption between services.

### Stronger separation has tradeoffs

If tenants are mutually untrusted, sharing a cluster may not meet the required boundary. Separate clusters can reduce shared control-plane and configuration risk, but they add operational cost and require consistent patching, identity, network, and monitoring. Dedicated nodes can help isolate placement but still share the cluster API and other control-plane components. Virtual machines or sandboxed runtimes can provide stronger workload boundaries depending on the threat model and platform support. Choose the boundary from risk and operational needs, not from a label alone.

| Control | Main question answered | Important limitation |
|---|---|---|
| Namespace and RBAC | Who can manage namespaced objects? | Cluster-scoped permissions may cross it |
| Pod Security Admission | Which Pod specifications are accepted or flagged? | Does not filter network traffic |
| NetworkPolicy | Which selected Pods may communicate? | Requires plugin support and flow testing |
| Separate cluster | Which control plane and configuration are shared? | More infrastructure and operations to secure |

## How it works in practice

The team begins with a non-production namespace and labels it for Baseline enforcement, while using warn and audit during remediation on the existing production namespace. It checks manifests for privileged settings, host paths, host namespace use, and user identity. The application owner corrects violations and runs deployment tests. The platform operator applies reviewed namespace labels:

```sh
kubectl label --overwrite namespace customer-api \
  pod-security.kubernetes.io/enforce=baseline \
  pod-security.kubernetes.io/enforce-version=latest \
  pod-security.kubernetes.io/warn=restricted \
  pod-security.kubernetes.io/warn-version=latest
kubectl get namespace customer-api --show-labels
```

Using latest follows the cluster's current policy version. A production rollout may instead pin a supported version so an upgrade does not silently change behavior. The owner checks the version label and reviews release notes before changing it. The team tests representative workload updates because admission applies when objects are submitted, and policy changes can expose previously accepted specifications.

Next, the team maps necessary traffic: API Pods accept ingress from the approved gateway, API Pods connect to database Pods on the required port, and monitoring collects metrics. A default-deny policy is tested only after those flows are explicitly covered. A connectivity check from an unauthorized namespace should fail, while the database path should continue to work. The team records which CNI implementation enforces policy and confirms this in a test cluster.

For every layer, the change record names the owner and validation. RBAC review confirms only the platform group can alter policy labels. Admission warnings are tracked until workload owners resolve them. Network policy tests run after deployment. If the API and report worker belong to mutually untrusted tenants, the security lead evaluates stronger separation, potentially dedicated clusters, instead of assuming namespace labels solve the problem.

### Rollout sequence

1. Inventory workloads and required communication paths.
2. Select a Pod Security level and policy version for each workload group.
3. Observe violations with warn and audit where a staged rollout is needed.
4. Remediate manifests and verify application behavior.
5. Enforce the selected profile and monitor rejections.
6. Apply and test network policy with the deployed network plugin.
7. Reassess whether cluster sharing matches tenant trust requirements.

:::predict Isolation case: A namespace contains trusted build jobs and an internet-facing application. One workload requests host networking and a hostPath mount, while the rest need neither. Which boundary change best limits blast radius?

Separate the workloads into namespaces with distinct trust and policy expectations, then apply Pod Security Admission enforcement appropriate to each. The exceptional workload must be reviewed against its actual requirement and alternatives. Do not weaken the shared namespace policy to accommodate one Pod. Evidence should include the admission result for a compliant application Pod and rejection of the prohibited configuration, plus review of who can change namespace labels or policy. Namespace separation alone is not a complete boundary if workload identities or node access remain broad.
:::

:::warning Common pitfalls
- **Treating a namespace as a complete boundary.** Combine it with authorization, admission, network, and node controls.
- **Using Privileged as the default.** Choose the least permissive profile compatible with the workload.
- **Confusing warn or audit with enforcement.** Only enforce rejects a nonconforming request.
- **Assuming NetworkPolicy always works.** Verify support in the deployed network plugin.
- **Applying default deny without mapping flows.** Preserve DNS, health checks, dependencies, and monitoring intentionally.
- **Using latest without upgrade review.** Pin and test policy versions when predictable behavior is required.
:::

:::exam-lens Exam focus
- Compare namespace grouping with stronger isolation boundaries.
- Match Pod Security Admission modes to observe, report, or reject behavior.
- Recognize the distinct purpose and limits of NetworkPolicy.
- Select an isolation approach based on workload trust and shared infrastructure risk.
:::

## Summary

- Kubernetes isolation is layered, and each mechanism answers a different security question.
- Namespaces scope API objects but do not create a separate kernel or control plane.
- Pod Security Admission applies versioned profiles through enforce, warn, and audit modes.
- NetworkPolicy needs plugin support and explicit testing of allowed and denied flows.
- Untrusted tenants may require stronger separation than shared namespaces provide.
