---
id: cks-l-002
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.1
lang: en
title: Designing and validating least-privilege traffic
summary: Translate application dependencies into explicit ingress and egress rules, then validate the
  paths that remain available.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicies are an application-centric construct
  - 'There are two sorts of isolation for a pod: isolation for egress, and isolation for ingress'
- url: https://kubernetes.io/docs/reference/kubernetes-api/networking/network-policy-v1/
  title: NetworkPolicy API Reference (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicySpec provides the specification of a NetworkPolicy
  - NetworkPolicyIngressRule describes a particular set of traffic that is allowed to the pods matched by a NetworkPolicySpec's podSelector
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
A retail company separates its checkout service, order API, and database into Kubernetes workloads. During a security review, the database accepts connections from every namespace, while checkout depends on the cluster DNS service and an external tax endpoint. The administrator must document the required paths, apply directional rules without breaking name resolution, and test the complete request flow from source to destination.
:::

## What you need to know

### Model each connection from both ends

Start with a dependency list rather than writing YAML from an application diagram alone. For each flow, record the source workload, destination workload or address, protocol, destination port, and reason. Then decide which side should enforce the boundary. An ingress policy on the database limits which clients may connect. An egress policy on the order API limits where that service can initiate connections. Sensitive services often need both controls, but a policy only covers its selected direction.

Kubernetes evaluates Pod networking policy at the Pod endpoints. For a Pod-to-Pod connection to succeed, an egress-isolated source must have an applicable egress allow rule, and an ingress-isolated destination must have an applicable ingress allow rule. The return traffic for an allowed connection is implicitly permitted. Do not write an inverse rule just to permit response packets. Conversely, an egress allowance at the source does not force the destination to accept the connection when destination ingress is restricted.

The rules across matching policies are additive in each direction. This is not a priority-ordered firewall list. A narrow rule does not cancel a broader permission elsewhere. For troubleshooting, identify the selected source and destination Pods, then inventory every policy applying to source egress and destination ingress. Consider labels at the time of the test; controllers may replace Pods, and a new Pod can have different labels if a template was changed.

### Use peer types intentionally

A rule peer can identify Pods, namespaces, or IP blocks. Pod selectors are useful for service-to-service paths that remain within the cluster. Namespace selectors are useful for a stable namespace trust boundary, provided the labels are governed. Combining a namespace selector and Pod selector in a single peer entry limits the match to Pods carrying the Pod labels in namespaces carrying the namespace labels. Listing them as separate peers makes them alternatives and can grant access to all Pods in the selected namespaces plus matching Pods in the local namespace.

IP blocks suit known external or network ranges, but they are not a substitute for identity when addresses change or are shared. Kubernetes NetworkPolicy does not provide domain-name rules. An external endpoint whose address changes needs a managed approach that keeps the allowed address ranges current, or a separately documented egress gateway or service-mesh control. Avoid inventing an IP range from a hostname lookup and treating it as permanent.

Ports in a NetworkPolicy rule are destination ports. State the protocol and port explicitly when the dependency is known. A rule without ports allows all ports for its selected peers. Include each required flow as a separate rule or a carefully reviewed list, and keep the reason next to the configuration in comments or a linked change record. This helps the next reviewer distinguish a necessary resolver path from a temporary broad exception.

| Requirement | Policy decision | Validation question |
|---|---|---|
| Only API Pods may reach database Pods | Restrict database ingress by Pod identity and port | Does an approved API Pod connect while a test Pod is denied? |
| API Pods may call an external service | Restrict API egress to a maintained network range and port | Is the destination range current and does the plugin enforce it? |
| Workload needs DNS | Permit the actual resolver path and required protocol/port | Do name queries work after egress isolation? |
| Another policy already allows traffic | Review all matching rules | Which policy adds the unexpected permission? |

### Preserve operational dependencies

An egress default-deny design can interrupt more than application requests. Workloads may need DNS, metrics, identity endpoints, package repositories, or health-check destinations. Kubernetes documentation describes allowed traffic through rules, while the actual resolver address and implementation depend on the cluster. Inspect the Pod's resolver configuration and cluster network setup instead of assuming every cluster uses the same DNS service address. Include both UDP and TCP behavior where required by the resolver and workload, then test name lookup from a Pod with the final policy applied.

NetworkPolicy does not offer a universal cluster-wide default policy in its standard API. A namespace-level empty Pod selector can target every Pod in one namespace, but it does not cover future namespaces automatically. A team needing organization-wide defaults must use a supported platform feature, policy controller, or admission workflow and document that separate control. Do not mistake a policy in the `default` namespace for a cluster-wide guardrail.

## How it works in practice

The retail team chooses to isolate database ingress and checkout egress separately. Labels are verified on the live workloads before policy rollout: `app=orders-api` on order service Pods and `app=orders-db` on database Pods. The database policy below allows TCP 5432 from the API Pods in the `retail` namespace. The namespace selector uses the Kubernetes namespace name label, and the Pod selector narrows the source to the API tier.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: orders-db-ingress
  namespace: retail
spec:
  podSelector:
    matchLabels:
      app: orders-db
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: retail
      podSelector:
        matchLabels:
          app: orders-api
    ports:
    - protocol: TCP
      port: 5432
```

The API team separately documents egress needs before applying an egress policy. It includes the database path, resolver path, and external tax service path only after checking the cluster's DNS configuration and the plugin's IP block handling. A schematic egress rule for an approved database Pod can use the same namespace and Pod selector pattern. An IP-based external path must use the current tax service network range supplied by the organization, not a made-up CIDR. Keep the example incomplete until that authoritative range is known; publishing a guessed address would create a false security boundary.

Roll out in a controlled environment. Capture baseline tests first: API to database succeeds, unrelated test Pod to database succeeds before restriction, API name lookup succeeds, and the tax call succeeds. Apply the ingress rule, then repeat the database tests. The intended result is that API connectivity remains and the unrelated client is blocked. Apply egress isolation only after adding reviewed dependencies. Test DNS, database access, tax service access, and an unrelated outbound destination from a replacement API Pod. A test from a privileged node or a `hostNetwork` Pod may not represent ordinary Pod traffic; use a normal workload Pod and document any special cases.

Use Kubernetes inspection commands to check object intent, not as the only evidence of enforcement. `kubectl get networkpolicy -n retail -o yaml` shows the stored rules. `kubectl get pods -n retail --show-labels` and `kubectl get namespaces --show-labels` show selector inputs. A connectivity test confirms observed behavior through the plugin. If the test result is inconsistent immediately after a policy or Pod change, account for plugin propagation and repeat after the control plane and data plane have converged. Do not close the change solely because a manifest was accepted.

:::warning Common pitfalls
- **Checking only the destination rule.** Verify source egress and destination ingress whenever each side is isolated.
- **Writing separate selectors unintentionally.** Keep namespace and Pod selectors in one peer item when both conditions must match.
- **Assuming a hostname can be placed in `ipBlock`.** Maintain authoritative address ranges or use a separate controlled egress mechanism.
- **Forgetting name resolution during default-deny egress.** Inspect the Pod resolver configuration and test DNS after applying the complete policy.
- **Expecting a later policy to revoke an allow.** Remove or narrow the policy that contributes the broad permission because rules are additive.
- **Using a successful apply as a connectivity test.** Validate both expected allowed and denied paths through the actual network plugin.
:::

:::exam-lens Exam focus
- Trace a Pod-to-Pod connection through source egress and destination ingress isolation.
- Interpret combined Pod and namespace selectors as one peer condition.
- Choose between selector-based peers and maintained IP ranges for the dependency.
- Identify dependencies that an egress restriction can break, including DNS.
- Explain why NetworkPolicy objects and runtime enforcement must be validated separately.
:::

## Case evidence and resolution

The application owner supplied a flow sheet after the first deny report: API Pods accept TCP 8443 from the gateway namespace, resolve service names through cluster DNS, and send audit events to a collector. The sheet does not establish that every Pod in those namespaces should have access. Translate each dependency into a narrow peer and port rule, and identify whether the workload initiates the connection or receives it. Test each required flow individually, including a negative test from an unrelated namespace. When a connection fails, compare source egress and destination ingress isolation before editing either policy. Also check that a Service's selected endpoint Pods carry the labels expected by the policy. Change one rule at a time and retain the before and after results in the change record. This method distinguishes a missing allow from a selector mismatch and avoids solving a single failure with a broad namespace exception.

:::predict The gateway reaches the API on TCP 8443, but API name resolution fails after egress isolation. Which dependency should you verify before opening broad egress?
Check whether the API Pod's egress policy allows the cluster DNS Pods and required DNS transport, and verify the actual DNS Pod labels and namespace used by this cluster. Test name resolution from the workload, then retain only the necessary DNS allowance.
:::

```oca-lab
{
  "id": "cks-l-002-network-flow-branch",
  "type": "branch",
  "title": "Resolve a least-privilege flow failure",
  "prompt": "Use the case evidence to choose a controlled administrative response.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The gateway cannot reach API Pods on TCP 8443. The destination is ingress isolated, and the gateway has no egress policy.",
      "choices": [
        {
          "label": "Add an ingress rule allowing every namespace to every API port.",
          "verdict": "avoid",
          "outcome": "Unrelated clients gain access.",
          "explain": "The ticket concerns one gateway and TCP 8443. A blanket rule obscures which selector or port was wrong."
        },
        {
          "label": "Compare API ingress peer selectors with the gateway namespace and labels, then inspect all policies selecting the API Pods.",
          "next": "verify",
          "verdict": "best",
          "outcome": "You isolate the destination rule.",
          "explain": "The gateway has no egress restriction here. Check whether the API ingress rule admits its namespace and Pod labels together."
        }
      ]
    },
    "verify": {
      "prompt": "The selector matches, but the flow still fails. How do you verify the remaining cause?",
      "choices": [
        {
          "label": "Run paired allowed and denied connectivity tests and confirm that the network plugin enforces policy.",
          "verdict": "best",
          "outcome": "You verify the intended traffic boundary.",
          "explain": "Test the gateway and a disallowed source against the same port. Unexpected success from both calls for an enforcement check."
        },
        {
          "label": "Treat kubectl apply success as proof and close the incident.",
          "verdict": "avoid",
          "outcome": "The data path remains untested.",
          "explain": "An accepted object confirms API validation. It cannot show whether the network plugin applied the rule."
        }
      ]
    }
  },
  "trademark": "Kubernetes is a registered trademark of The Linux Foundation in the United States and other countries. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

## Summary

- Build a dependency matrix before defining ingress and egress permissions.
- A connection can require permission at both isolated endpoints.
- Peer selectors, namespace labels, IP blocks, protocols, and ports each define part of the boundary.
- Standard NetworkPolicy rules add permissions, so broad grants must be corrected at their source.
- Confirm resolver needs, plugin support, and both allowed and denied flows in a controlled test.
