---
id: kcsa-l-030
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.5
lang: en
title: Analyzing an attacker on the network
summary: Map network trust boundaries around a workload and use supported NetworkPolicy
  controls to limit and investigate suspicious flows.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - networking solution which supports NetworkPolicy
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Security Checklist
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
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
A software company’s finance API begins opening connections to unfamiliar destinations after a dependency update. The API receives legitimate traffic from a gateway and queries a database, but it should not contact arbitrary Pods or the public internet. The platform operator needs to describe the attacker’s possible network position, contain unnecessary paths, and avoid mistaking a policy object for an enforced control.
:::

## What you need to know

### Begin with trust boundaries and data flow

A Kubernetes network threat is a path an attacker can use to reach workloads, move between them, reach a control interface, or send data outside the cluster. Map clients, ingress controllers, Services, Pods, DNS, dependencies, node addresses, and control-plane access. Record direction, protocol, port, identity assumptions, and owner. A Service name is discovery, not a firewall rule.

A compromised Pod can be a target and a source. An attacker may scan peers, exploit an application port, query a management endpoint, or exfiltrate data through allowed egress. Namespace membership does not guarantee network isolation. Review namespace and Pod labels because they determine policy selection.

### What NetworkPolicy controls

A Kubernetes NetworkPolicy selects Pods and specifies allowed ingress and egress connections. The resource is application-centric: it concerns a connection with a Pod on one or both ends. A policy with an empty `podSelector` selects every Pod in its namespace. Rules can select peer Pods, namespaces, and IP blocks, and can constrain ports and protocols. Policies are additive for allowed traffic: if multiple policies select a Pod, their allowed rules contribute to the result for that direction.

Ingress and egress isolation are separate. A Pod selected by an ingress policy may have incoming traffic restricted while its outbound traffic remains unaffected. An egress policy can isolate outgoing traffic without changing ingress. A namespace-wide ingress default deny therefore does not block a compromised workload from making outbound connections. Plan both directions from the observed application flows.

NetworkPolicy enforcement depends on a network plugin that implements the API. Creating a valid object without a supporting controller has no effect. Validate the cluster’s CNI behavior in a test namespace and observe actual allowed and denied connections. Do not assume that all Kubernetes installations enforce policies identically. Some network environments also have special behavior for node traffic, host networking, or protocols outside TCP, UDP, and SCTP. Consult the networking implementation’s documentation for those details.

### Policy selection and rule logic

A policy’s `podSelector` identifies destination Pods for ingress and source Pods for egress. Rules match a peer and port. Within one rule, peer and port conditions narrow the match; separate rules allow alternatives. Avoid a rule that unintentionally allows every named source to every listed port.

A namespace selector matches labels on namespaces. A Pod selector matches labels on Pods. When both are present in one peer entry, they are evaluated together to select Pods in namespaces carrying those labels. Separate peer entries act as alternatives. Selectors are preferable to hard-coded Pod IPs because Pod addresses change, but they rely on controlled label assignment. Protect labels that define trust zones through RBAC and admission review.

`policyTypes` identifies ingress, egress, or both. If omitted, Kubernetes sets ingress and adds egress when egress rules exist. A default-deny egress policy with an empty Pod selector isolates all namespace Pods unless another policy allows a flow. It does not add DNS, database, or telemetry allowances.

### Network controls are not all the same

| Control | Primary scope | Useful question during investigation |
|---|---|---|
| NetworkPolicy | Selected Pod ingress and egress flows | Which Pod peers and ports are allowed? |
| Service | Stable access to a selected set of Pods | Which endpoints does the Service currently target? |
| Ingress or Gateway configuration | North-south entry routing | Which external routes reach the application? |
| Node or cloud firewall | Node, subnet, or external network edges | Can traffic reach node ports or cluster ranges? |
| Service mesh policy | Workload identity and service-to-service behavior, when deployed | Is the expected identity authorized for this request? |
| DNS policy and resolver controls | Name resolution paths | Which names can the workload resolve and where do they point? |

These controls complement one another. NetworkPolicy is not a perimeter firewall and does not inspect payloads. Encryption does not decide which compromised process may connect. A service mesh adds identity-aware controls only when proxies, certificates, and policy are deployed correctly.

### Investigate before narrowing

Establish whether the flow is new, whether a deployment changed, which Pod initiated it, and whether the destination is expected. Correlate network telemetry with audit events, workload logs, image digest, and change records. Preserve timestamps and record any missing Pod identity data as a visibility gap.

Containment should preserve required flows while closing unnecessary paths. Broad denial can break DNS, health checks, databases, or incident collection. Broad egress can enable command traffic or data theft. Approve a narrow policy, test it, name an owner, and define rollback conditions.

## How it works in practice

The operator maps the finance API’s approved flows: ingress from Pods labeled `app: edge-gateway` on TCP 8443, egress to database Pods labeled `app: ledger-db` on TCP 5432, and DNS resolution through the cluster’s configured DNS service. Actual DNS labels and ports depend on the cluster. Verify them rather than assuming a universal selector. The operator also checks whether the installed network plugin enforces the intended policy semantics.

A focused NetworkPolicy can express the gateway ingress and database egress relationships. This example omits DNS until the local DNS Pods and policy behavior are confirmed:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: finance-api-flows
  namespace: finance
spec:
  podSelector:
    matchLabels:
      app: finance-api
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          zone: edge
      podSelector:
        matchLabels:
          app: edge-gateway
    ports:
    - protocol: TCP
      port: 8443
  egress:
  - to:
    - namespaceSelector:
        matchLabels:
          zone: finance
      podSelector:
        matchLabels:
          app: ledger-db
    ports:
    - protocol: TCP
      port: 5432
```

Confirm that the peer namespace and Pod labels are present and guarded. The peer entry combines both selectors, selecting gateway Pods in namespaces labeled `zone: edge`. A missing label may select no intended peer. Separate list entries would allow either peer group.

Apply in a controlled environment and inspect the object:

```sh
kubectl apply --dry-run=server -f finance-api-flows.yaml
kubectl apply -f finance-api-flows.yaml
kubectl describe networkpolicy -n finance finance-api-flows
kubectl get pods -n finance -l app=finance-api --show-labels
```

A server-side dry run checks API acceptance, not data-plane enforcement. Validate by testing an approved gateway request and database connection, then test a prohibited peer path with a controlled diagnostic workload. Check network plugin observability or flow logs. Keep the tests within authorized infrastructure and avoid scanning external addresses. If DNS was omitted, a newly isolated egress Pod may fail name resolution. Add only the DNS allowance required by the deployed resolver, with its verified labels, namespace, and port.

Use telemetry to identify the source Pod and destination before changing policy. NetworkPolicy does not create a universal event for each dropped packet. The CNI, host firewall, cloud flow logs, or service mesh may hold evidence. Correlate records with Pod lifecycle events because replacement Pods can have new IPs but the same labels and template.

## Case review

Start with a flow tuple and source identity, then compare it to the API Pod labels, namespace labels, policy direction, peer selectors, protocol, and port. Check every applicable policy because allowed rules are additive. Verify the CNI and use controlled positive and negative connectivity checks in the environment. Keep DNS and required database flows accounted for so containment does not create a second outage. NetworkPolicy does not necessarily provide a record for each dropped packet, so identify which CNI, firewall, cloud flow log, or mesh telemetry can confirm the result. State clearly what the available evidence cannot show.

:::predict Evidence: finance API egress logs show a new connection to an unknown destination. The finance API has ingress restrictions, and a NetworkPolicy object exists, but the operator has not checked its selected Pods or egress rules. What must be established before calling the connection blocked by policy?
Establish that an egress policy selects the finance API Pod, that no applicable policy allows the destination and port, and that the installed CNI enforces the policy. Then test the actual data path and preserve the flow evidence. Ingress restrictions do not block outbound connections, and the existence of an object alone proves no enforcement.
:::

:::warning Common pitfalls
- **Assuming namespace membership blocks lateral traffic.** A namespace alone does not impose a network boundary. Define and test policy explicitly.
- **Creating a policy without checking CNI support.** The API object may exist while enforcement is absent. Verify the actual network plugin.
- **Using ingress deny as egress containment.** Egress is a separate direction. Select and restrict both where the threat requires it.
- **Confusing selector combinations.** Namespace and Pod selectors in one peer entry narrow together; separate peers can broaden access.
- **Forgetting DNS and operational dependencies.** A default-deny egress policy can break name resolution and monitoring. Add narrowly scoped required flows.
- **Treating successful dry run as proof of enforcement.** API validation does not test the packet path. Run positive and negative connectivity checks.
:::

:::exam-lens Exam focus
- Trace attacker paths from external entry through Services and Pods, across namespace boundaries, and toward external destinations.
- Distinguish ingress controls from egress controls and state which Pods a policy selects.
- Recognize that NetworkPolicy enforcement requires a supporting network plugin.
- Interpret the difference between combined selectors in one peer and alternative peer entries.
- Select layered controls while preserving required DNS, application, and response flows.
:::

## Summary

- Model a network incident as paths between clients, Pods, nodes, and external services.
- NetworkPolicy selects Pods and controls allowed ingress or egress flows when the CNI enforces it.
- Ingress and egress isolation are independent and should match the threat and application flow map.
- Selectors are policy inputs, so label governance affects security outcomes.
- Validate both permitted and prohibited traffic in the real data plane.
- Correlate flow evidence with Pod identity and deployment history during containment.
