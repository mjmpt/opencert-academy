---
id: cka-l-3.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: en
title: "NetworkPolicies: selecting pods and allowing traffic"
summary: "Define NetworkPolicies with pod and namespace selectors, ingress and egress rules, and port specifications."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Network policies do not conflict", "Targeting a Namespace by its name", "implicitly allowed"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
    title: "Declare Network Policy (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["access-nginx", "Define access label and test again"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Permit the billing API to use the database
The billing database is running in `billing-data`. Its owner wants TCP 5432 reachable only by the billing API Pods in `billing-api`. Maintenance Pods in the API namespace and identically labelled Pods in a development namespace should remain outside the permitted source set. Design the policy and verify that the effective rules match those peers.
:::

## Identify the selected Pods and the isolated direction

NetworkPolicy selects Pods in the namespace where the policy object exists. Its top-level `spec.podSelector` identifies the Pods whose traffic the policy controls. A selector with no labels selects every Pod in that namespace. If the desired control is ingress to the billing database, create the policy in the database namespace and select the database Pods. The source namespace selector belongs inside an ingress rule's peer definition.

Ingress and egress isolation are separate. A Pod is isolated in a direction if any applicable NetworkPolicy declares that direction. An applicable ingress policy with no ingress rules contributes no allows. A different applicable policy may still allow the traffic. The effective allow set is the union of rules in the applicable policies for that direction. A policy created most recently has no priority over an existing allow. Inspect existing policies before using a new one to define an exclusive set of clients.

For a new connection, evaluate the source's egress and the destination's ingress independently. If a direction is not isolated, NetworkPolicy places no restriction on that direction. For an isolated direction, at least one applicable rule must allow the connection. Reply packets for an allowed connection can return without a second allow rule solely for replies. A separate connection initiated by the database is a new decision in the opposite direction.

This protection depends on a network plugin that enforces Kubernetes NetworkPolicy. Object acceptance and rule installation occur at different points. The policy controls network-layer peers and transport ports. Application authentication still enforces the database user's permissions after traffic arrives. The [Network Policies reference](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/) describes both isolation directions, enforcement prerequisites, and which transport behaviors Kubernetes defines.

## Require the namespace and Pod labels together

The upstream [NetworkPolicy peer example](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/#behavior-of-to-and-from-selectors) puts a namespace selector and a Pod selector in one peer list item. The example below uses that structure and the documented namespace-name label. Place both selectors under the same peer entry. Confirm that the labels in the source Deployment's Pod template match the live label you intend to use.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-billing-api-to-db
  namespace: billing-data
spec:
  podSelector:
    matchLabels:
      app: billing-db
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: billing-api
          podSelector:
            matchLabels:
              app: billing-api
      ports:
        - protocol: TCP
          port: 5432
```

The `kubernetes.io/metadata.name` label is set on every Namespace by Kubernetes and is immutable. It provides a way to select by name using a label selector. Both predicates within the peer must match. A peer with only a Pod selector selects matching Pods in the policy's own namespace. A peer with only a namespace selector includes Pods in the namespaces matched by that selector. If you give the namespace and Pod selectors separate list items, the two peers become alternatives, expanding the intended rule.

The single ingress rule in this example combines its source and port constraints. The connection must come from the selected peer to TCP port 5432 on one of the selected database Pods. The port describes a destination listener. It does not match the client's ephemeral source port. This example assumes that the approved database route reaches the Pod on 5432 and the network implementation handles policy for its Service path as expected. Test the live Service path while preserving the database's normal TLS and authentication requirements.

| Source in the isolated lab | Destination | What this rule adds |
|---|---|---|
| Pod labelled `app=billing-api` in `billing-api` | Selected database Pod on TCP 5432 | An ingress allow |
| Pod with the same label in `development` | Selected database Pod on TCP 5432 | No ingress allow |
| Maintenance Pod in `billing-api` with another label | Selected database Pod on TCP 5432 | No ingress allow |
| Correct API Pod using a different TCP port | Selected database Pod on another port | No ingress allow |

These rows show the contribution of the example rule. A separate ingress policy could allow one of the rows without an allow here. The selected database Pods can also receive traffic from their own node under the upstream ingress model. Run application comparison checks from ordinary workload Pods so node-local traffic is not inadvertently used as the control.

Record which other applications use the destination before introducing the first policy that isolates it. Even a narrow allow rule can change availability if those clients previously depended on unrestricted ingress. Find scheduled backup jobs, health probes from other Pods, and permitted maintenance clients in the staging design. If additional clients are required, capture their exact source labels and destination ports in the agreed policy set. Each added rule expands the allowed set for the selected server. A single ingress rule with no peer or port constraints permits every peer and port in that direction for the selected Pods. A policy which selects the server and provides no ingress rules contributes no allows. Those two manifest shapes have different effects.

## Inspect the admitted policy and the relevant peers

Use a staging cluster with enforcement and fixtures representing each source. Before saving the manifest, verify the expected source and destination labels. The upstream [Declare Network Policy task](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/#define-access-label-and-test-again) tests from one client without a label and another with it. Keep the approved port and procedure identical when comparing them. These commands show the labels and currently relevant policies without making changes.

```bash
kubectl get namespaces billing-api billing-data development --show-labels
kubectl -n billing-data get pods -l app=billing-db --show-labels
kubectl -n billing-api get pods -l app=billing-api --show-labels
kubectl -n development get pods -l app=billing-api --show-labels
kubectl -n billing-data get networkpolicies -o yaml
kubectl -n billing-api get networkpolicies -o yaml
```

After a reviewed staging apply, read the saved policy and test the expected database operation from the approved client. Test a new connection for the denied cases. The effect of a change on connections established before it is implementation-specific. Existing sessions can obscure enforcement. Record both an expected successful request and an expected failed transport test, then verify the database remains healthy according to its own metrics and application behavior. If the approved client cannot reach the database, identify whether its namespace already isolates egress and whether a policy in that namespace allows the destination. Preserve DNS and other established requirements for the API workload. Modify only the constraint whose scope the evidence supports.

Compare the database Pod template with its admitted labels after the next rollout. If the server's top-level selector no longer matches the replacement Pods, this policy stops applying to them. Recheck the two expected denied cases during normal change validation. The retained evidence should show that the approved caller continued to work and that peers outside the agreed source set remained unable to open the tested connection.

:::exam-lens Read the policy from the selected Pod outward
Start with the object's namespace, top-level selector and direction. An ingress peer can combine namespace and Pod selectors in one item. Check the effective union on both sides when evaluating a connection.
:::
