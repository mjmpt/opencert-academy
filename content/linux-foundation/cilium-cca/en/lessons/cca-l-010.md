---
id: cca-l-010
exam: cilium-cca
objective_ids:
- cilium-cca-network-policy-3
lang: en
title: Comparing Kubernetes and Cilium network policies
summary: Choose the policy resource that matches the required scope and capabilities, then validate the resulting
  behavior.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/policy/kubernetes/
  title: Using Kubernetes Constructs In Policy (Cilium)
  checked: '2026-12-13'
  expect:
  - CiliumClusterwideNetworkPolicy
  - Policies Only Apply Within The Namespace
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicies are an application-centric construct
  - NetworkPolicy API
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A healthcare software team is separating a reporting workload from patient services. The cluster platform group wants an ordinary Kubernetes NetworkPolicy for basic namespace isolation, while the security group asks for HTTP path restrictions and a policy spanning several namespaces. The review must distinguish portable Kubernetes behavior from Cilium-specific policy features and select each resource for the correct job.
:::

## What you need to know

### Kubernetes NetworkPolicy is an API contract

Kubernetes NetworkPolicy is a namespaced API resource for controlling connections to and from selected pods. Its familiar structure uses podSelector, ingress rules, and egress rules. The policy selects pods in its own namespace. Peers can be described through pod or namespace selectors, or IP blocks. Ports constrain the traffic described by the rule. The resource is a good choice when the requirement fits the standard API and portability between compliant network implementations matters.

Creating a NetworkPolicy object does not itself implement packet filtering. The cluster network plugin must support network policy. A policy's presence in the API is not proof that the data plane enforces it. Before relying on it, confirm the cluster networking implementation and test the intended path.

Kubernetes policy behavior is additive for allowed traffic. When a pod is selected for ingress or egress isolation, traffic allowed by any applicable policy is permitted for that direction. An ingress policy does not automatically restrict egress, and the reverse is also true. A reviewer should read each direction independently, identify which pods become isolated, then consider all policies selecting them. Do not review one YAML object as if it replaces every other policy in the namespace.

### What Cilium adds

Cilium supports Kubernetes NetworkPolicy and defines Cilium-specific resources, including CiliumNetworkPolicy (CNP) and CiliumClusterwideNetworkPolicy (CCNP). CNP extends the policy language with Cilium selectors and constructs for richer identity, protocol, and destination matching. CCNP offers cluster-scoped selection. These extensions are useful when the requirement needs Cilium capabilities or clusterwide policy scope, but they make the configuration specific to Cilium.

A CNP remains namespaced. Its endpointSelector applies to endpoints in the policy's namespace, while peer selectors can match endpoints from other namespaces. This is often sufficient for a service team's local rule. A CCNP is not namespaced and can have clusterwide effect. Use it when the intended target set spans namespaces and can be safely expressed with stable labels. Explicitly review selected endpoints because a broad selector can affect workloads owned by several teams.

Cilium policy rules can express Layer 7 filtering for supported protocols, including HTTP method and path matching. The policy may require proxy-based handling and the relevant Cilium configuration.  Do not translate a Cilium HTTP rule into a standard policy and assume the application-level restriction survives. Standard Kubernetes NetworkPolicy describes endpoint peers, protocol, and port rather than HTTP request semantics.

### Portability versus capability

Choose the simplest resource that expresses the requirement. A standard NetworkPolicy fits when pod selection, namespace relationships, IP blocks, and transport ports are enough. It is understood as a Kubernetes API concept and can be managed across implementations that support it. Choose a CNP when you need Cilium-specific features, such as a Cilium identity or supported Layer 7 rule. Choose CCNP when cluster scope is deliberate and essential.

Policy scope and protocol depth are separate choices. A CNP can provide an advanced protocol rule inside one namespace. A CCNP can have clusterwide scope without needing Layer 7 filtering. Do not reach for a clusterwide resource solely because the client lives in another namespace. A local CNP or standard NetworkPolicy can select local endpoints and refer to remote peers. The resource type should reflect the intended set of protected endpoints, not just the location of the allowed peer.

Kubernetes NetworkPolicy does not define a universal priority order where one policy overrides another. Cilium has its own policy constructs and enforcement semantics. When combining resource types or using Cilium deny rules, check Cilium's documentation for effective behavior rather than assuming every policy engine has identical precedence. For routine allow policy review, identify all applicable rules, selected endpoints, direction, and enforcement status.

### A practical selection method

Start by writing the traffic statement in plain terms: which destination pods, which source identity, which direction, which protocol and port, and what application request if needed. Then determine scope. If protected pods are all in one namespace, begin with a namespaced resource. If the policy must govern selected pods across namespaces, consider a clusterwide resource and tightly constrain the selector. Next ask whether standard L3/L4 fields satisfy the requirement. If yes, a Kubernetes NetworkPolicy avoids Cilium-only syntax. If the request includes HTTP paths, DNS-aware egress, or another supported Cilium extension, use the Cilium resource and document the dependency.

## How it works in practice

The reporting service needs to accept HTTPS traffic only from a gateway in another namespace. It does not need HTTP path inspection. A standard Kubernetes NetworkPolicy can express the pod and namespace relationship and TCP port. The policy is stored in the destination namespace. Its `podSelector` targets the local service. The peer uses a namespace selector and pod selector. The manifest illustrates ingress. Apply an equivalent egress rule separately only if outbound isolation is part of the approved requirement.

~~~yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: reports-from-gateway
  namespace: reports
spec:
  podSelector:
    matchLabels:
      app: report-api
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              team: edge
          podSelector:
            matchLabels:
              app: gateway
      ports:
        - protocol: TCP
          port: 8443
~~~

A peer entry containing both namespaceSelector and podSelector selects pods matching both conditions in namespaces matching the namespace labels. The reviewer confirms that the namespace itself has team=edge, the gateway pods have app=gateway, and the report pods carry app=report-api. Since the ticket names transport-level HTTPS and no request path, standard policy fields are sufficient. Confirm the actual listening port with the service owner.

Now suppose the security requirement changes: only GET /summary may reach the report endpoint, and the protected endpoints span namespaces labeled data-zone=regulated. A Cilium policy is justified because the requirement adds HTTP semantics and clusterwide selection. A representative Cilium rule might use CCNP and a Layer 7 HTTP section. Confirm that the installed Cilium version and proxy configuration support the requested protocol rule before rollout.

~~~yaml
apiVersion: cilium.io/v2
kind: CiliumClusterwideNetworkPolicy
metadata:
  name: regulated-report-read
spec:
  endpointSelector:
    matchLabels:
      io.cilium.k8s.namespace.labels.data-zone: regulated
      app: report-api
  ingress:
    - fromEndpoints:
        - matchLabels:
            app: gateway
            k8s:io.kubernetes.pod.namespace: edge
      toPorts:
        - ports:
            - port: "8443"
              protocol: TCP
          rules:
            http:
              - method: GET
                path: "/summary$"
~~~

Cilium namespace labels allow endpoint selection to express a regulated group, and the HTTP rule narrows permitted requests. The team should review whether the gateway identity is intentionally one namespace or a namespace label group. It should verify that other applicable policies do not permit broader access than intended.

| Requirement | Kubernetes NetworkPolicy | Cilium policy resource |
|---|---|---|
| Basic pod, namespace, IP, protocol, and port filtering | Appropriate when supported by the network implementation | Supported, with Cilium policy syntax available |
| Restrict HTTP method or path | Not expressed by the standard API | CNP or CCNP can express supported Layer 7 rules |
| Protect pods in one namespace | Namespaced NetworkPolicy | Namespaced CNP |
| Select protected pods across namespaces | No clusterwide standard NetworkPolicy resource | CCNP can express clusterwide selection |
| Portability across network implementations | Better fit for implementation-neutral policy | Cilium-specific resources require Cilium |

### Worked diagnostic: a path rule that a port rule cannot enforce

A report service currently accepts TCP on port 8443 from the gateway namespace. A new review requires `GET /summary` while requests to `/export` must be rejected. First confirm the policy selects the intended report pods and that the observed requests reach the service. If a standard Kubernetes NetworkPolicy is the only rule, its port match cannot distinguish the two HTTP paths. A passing connection test proves only that the selected transport flow is allowed.

The next decision is whether the active Cilium policy path supports the required HTTP rule. Confirm the installed Cilium configuration and version, then test one allowed and one denied request in a controlled environment. Inspect all policies selecting the destination because an additional allow can undermine the intended boundary. Record the endpoint labels, direction, HTTP method and path, test verdict, and policy resource. If the requirement is only TCP reachability, do not add Layer 7 parsing just because it is available.

:::predict A test from the gateway reaches the report API on TCP 8443. Both `GET /summary` and `GET /export` receive responses, but the ticket requires only `/summary`. The only active rule is a standard Kubernetes NetworkPolicy allowing the gateway pods on port 8443. What should the reviewer conclude?
The rule permits the transport connection but cannot distinguish HTTP paths. Confirm that a supported Cilium Layer 7 policy is configured, then test the permitted and denied paths against the effective policies. Do not treat the successful TCP test as proof that the path restriction is enforced, and do not broaden or replace rules without checking all policies selecting the report pods.
:::

:::warning Common pitfalls
- **Assuming the Kubernetes API enforces itself.** Confirm the active network implementation supports and enforces NetworkPolicy, then test traffic.
- **Using a Cilium resource for a basic portable rule without need.** Start with the standard API when its peer, direction, protocol, and port model is sufficient.
- **Expecting standard NetworkPolicy to filter HTTP paths.** Application request constraints require a supported Layer 7 capability.
- **Using CCNP just to refer to another namespace.** Peer selectors can identify remote namespace endpoints while protected endpoints remain local.
- **Treating a clusterwide selector as harmless.** Check namespace and pod labels against the live workload set and arrange central ownership.
- **Ignoring additive policy behavior.** Evaluate all policies that select an endpoint and inspect ingress and egress separately.
:::

:::exam-lens Exam focus
- Compare portability and feature scope of Kubernetes NetworkPolicy and Cilium policy resources.
- Select a namespaced CNP or clusterwide CCNP based on protected endpoint scope.
- Recognize that standard Kubernetes NetworkPolicy does not provide HTTP method or path matching.
- Explain why API presence alone does not demonstrate data-plane enforcement.
- Review overlapping policy selections, direction, and labels before concluding what traffic is allowed.
:::

## Summary

- Kubernetes NetworkPolicy covers common pod, namespace, IP, protocol, and port rules when the network plugin enforces it.
- CNP adds Cilium-specific capabilities while retaining namespace scope for its selected endpoints.
- CCNP is cluster-scoped and should use deliberate, reviewable selectors.
- Use Layer 7 Cilium policy when the requirement names supported application request properties.
- Confirm effective behavior with labels, policy status, and traffic tests.
