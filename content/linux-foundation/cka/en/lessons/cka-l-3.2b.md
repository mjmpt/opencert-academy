---
id: cka-l-3.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: en
title: "Verifying NetworkPolicy enforcement with controlled client requests"
summary: "Verify policy enforcement with live probes, debug blocked flows, and account for policy interaction effects."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
    title: "Declare Network Policy (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Define access label and test again", "wget --spider"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["implicitly allowed", "Existing connections", "Pod lifecycle"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default", "Check if the DNS pod is running"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A policy change passes admission and needs a traffic test
A staging reports API should accept requests from a labelled worker and refuse the same requests from an unlabelled diagnostic Pod. The API still has ready backends. During a separate rollout, the worker was also selected by an egress policy. Plan an allowed and denied comparison that can reveal a client DNS problem separately from a destination ingress filter.
:::

## Define the expected observations before the change

A policy test needs a client expected to succeed and a client expected to fail. Use known, approved test Pods, a destination you control, and a harmless application endpoint. Write down the exact namespace, Pod labels, address, destination port, protocol and application path. Keep the requested Service and path identical across the two probes. A probe which requests a different port or different Service from the negative client changes more than the network policy input.

Capture a healthy baseline first if the fixture is new. Confirm it has a ready backend and a functional application endpoint. When checking plugin enforcement for the first time, make the expected difference depend on a documented selector or approved label. If neither source can reach the endpoint before the policy change, restore the baseline or choose an appropriate test fixture. A timeout after applying an isolation rule has limited meaning if the same request already timed out.

The [upstream policy exercise](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/#test-the-service-by-accessing-it-from-another-pod) requests `nginx` with BusyBox wget. After applying a policy, it changes the client's label and retries the same target. In this example both probe Pods already exist in a dedicated staging namespace and their BusyBox images include `wget` and `nslookup`. Use the actual Service names, confirmed cluster domain and labels for your fixture. These commands do not change resource definitions.

```bash
kubectl -n reports-test get pods --show-labels -o wide
kubectl -n reports-test get networkpolicies -o yaml
kubectl -n reports-test get endpointslices -l kubernetes.io/service-name=nginx
kubectl -n reports-test exec probe-allowed -- wget --spider --timeout=2 http://nginx/
kubectl -n reports-test exec probe-denied -- wget --spider --timeout=2 http://nginx/
```

The brief timeout suits the staging target. Increase it if expected service latency requires. Record each command's exit status and message. A normal HTTP response indicates that a transport connection reached an HTTP application or proxy. A 403 status is already a response and may come from an application authorization check. It does not show that NetworkPolicy blocked the transport connection. The precise symptom for a rejected connection can vary by implementation, so correlate the probe result with the observed policies and your network plugin's permitted diagnostics.

Record the client's identity and labels before and after the probes if the workload is moving during a rollout. The Kubernetes API name alone does not establish that the same Pod processed both tests, and an implementation can treat node-local or host-network traffic differently. In a shared staging cluster, use test Pods in the same namespace and comparable placement when the label is the variable under test. If the intended rule uses namespace peers, use the actual partner namespace and a negative namespace with comparable labels and configuration except for the expected peer selection.

A probe reaching the application requires discovery, transport, and an application handler. Endpoint readiness can change during the test, so keep the selected backend set alongside the command transcript. A timeout on one request and success on the next may result from changes to backend availability or from differences between replicas. Before attributing the difference to labels, repeat the two requests during a steady period and preserve the backend evidence. Check the actual target TCP connection. ICMP behavior is implementation-dependent under Kubernetes NetworkPolicy and a ping is a different test.

Use the approved application path when a Service fronts multiple listeners. Success to a health listener on a separate port does not verify that the application port is reachable.

## Isolate DNS reachability from access to the application port

If the approved probe no longer resolves a name, check a known internal name from that Pod first. The [DNS debugging task](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-the-local-dns-configuration-first) uses the caller's resolver configuration and `nslookup kubernetes.default` as separate evidence. A failed hostname test contains both a resolution dependency and a connection dependency. Checking the Service IP for an approved fixture without requiring hostname-based routing can separate them.

```bash
kubectl -n reports-test exec probe-allowed -- cat /etc/resolv.conf
kubectl -n reports-test exec probe-allowed -- nslookup kubernetes.default
kubectl -n reports-test get service nginx
```

If the client can reach the actual Service address and port while name resolution times out, examine DNS reachability for the affected Pod. Compare its effective egress rules with traffic to its configured resolver and the plugin's behavior around the resolver's actual destination. If the Service test only works using the intended hostname or TLS server name, keep that application requirement in the test. A raw IP request may reach the listener yet fail the application routing check for a different reason. If approved DNS connectivity must be restored, scope the rule to the installed DNS path and the necessary transport protocols. Repeat the two application probes after the DNS intervention.

| Observation | Follow-up evidence |
|---|---|
| Expected caller succeeds and restricted caller fails using known healthy DNS | Verify the peers and ports of all applicable policies and repeat with new connections |
| Both callers resolve the intended address but both fail | Check the endpoints, port and application, then the combined source egress and destination ingress |
| Expected caller cannot resolve any known name | Inspect its assigned resolver and the selected egress policies |
| Restricted caller still succeeds | Check overlapping allows and enforcement prerequisites |

## Account for policy changes and the lifetime of connections

Each selected direction reflects a union of allow rules. A new restrictive-looking policy cannot override a different policy that already permits the connection. Read all applicable rules, including a namespace-wide allow. Evaluate the live labels at both endpoints. A test Pod with the expected name can be missing the intended access label, and a new Deployment revision can change the label or namespace even when the Service name stays the same.

Policy controllers and plugins apply changes asynchronously. Wait for the approved evidence that the implementation has processed the change and repeat the probes from stable Pods. The Kubernetes specification leaves the behavior of existing connections during changes implementation-specific. Open a new connection for each trial, especially when an application keeps a pool of long-lived connections. Document the affected client identity, policy revision, test time and application outcome so a second operator can repeat the test.

Run the same test when either end changes version or label. If the policy object remains present but the live selector no longer matches, the Pod's effective constraints can change without a new policy revision. Check the selected backend labels, whether every expected replica is covered, and whether an unintended client still matches any alternative peer entry. If the expected denial fails, restore the reviewed configuration for the scoped lab and retest it before declaring the revised policy effective.

```oca-lab
{
  "id":"cka-l-3-2b-policy-verification",
  "type":"branch",
  "title":"Verify both sides of the policy change",
  "prompt":"The allowed test client can reach the staging Service IP. The same client times out when querying a known internal name.",
  "trademark":"Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start":"resolve",
  "nodes":{
    "resolve":{
      "prompt":"What observation should guide the next scoped check?",
      "choices":[
        {"label":"Check the affected Pod's configured resolver and its egress rules","verdict":"best","next":"verify","outcome":"The simulated worker's egress policy omits required DNS traffic","explain":"The Service IP result and DNS result separate the two dependencies."},
        {"label":"Label every client as allowed on the destination ingress policy","verdict":"avoid","outcome":"The limited DNS path is still unverified","explain":"Broadening application ingress does not test the Pod's resolver."}
      ]
    },
    "verify":{
      "prompt":"A scoped DNS correction restores the known internal lookup. How do you validate the original access requirement?",
      "choices":[
        {"label":"Repeat the same application request from both clients using fresh connections","verdict":"best","outcome":"The permitted request succeeds and the restricted request still fails","explain":"Hold the destination and request constant so the policy distinction is visible."},
        {"label":"Close the test after the first successful DNS lookup","verdict":"avoid","outcome":"Application access and expected denial remain unmeasured","explain":"A DNS response does not test transport access to the application."}
      ]
    }
  }
}
```

:::exam-lens Test the actual constraint from both sides
Use the same stable request for the allowed and restricted test clients. Verify DNS, endpoint readiness and policy selection independently before interpreting a timeout.
:::
