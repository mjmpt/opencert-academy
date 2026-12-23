---
id: cka-l-5.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: en
title: "Network debugging capstone: DNS, policies, and paths combined"
summary: "Combine DNS, NetworkPolicy, endpoint, and routing evidence to solve multi-cause networking incidents."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default", "Check if the DNS pod is running"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["implicitly allowed", "both the egress policy"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service have any EndpointSlices?", "Does the Service work by IP?"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A maintenance window leaves two consumers with different failures
After a rollout, the scheduled report client cannot resolve any internal name. The invoice client resolves its API name yet still receives a connection failure. The release changed the report namespace's egress policy and rolled new invoice Pods. Determine what each symptom establishes and what checks can distinguish two faults.
:::

## Keep a separate baseline for each client

Measure the same destination, port, and protocol before and after each configuration repair. Start by recording the client Pod identity, namespace, labels, node, DNS policy, and target Service. Run the tests from the affected workload when its container has the needed tools and you have approval. A debug Pod can have different labels, DNS settings, namespace, or node placement. Use it as a comparison and record those differences. If a debug Pod can reach something the workload cannot, identify which part of their traffic paths differs.

Check a known internal name from the affected report client. The [Kubernetes DNS debugging guide](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-the-local-dns-configuration-first) tests `kubernetes.default` and reads the resolver configuration in the diagnostic Pod. These read-only commands adapt the guide to the existing report client. The name resolved by the known test still depends on the client's cluster DNS search configuration.

```bash
kubectl -n reports exec report-client -- cat /etc/resolv.conf
kubectl -n reports exec report-client -- nslookup kubernetes.default
kubectl -n kube-system get service kube-dns
kubectl -n kube-system get pods -l k8s-app=kube-dns -o wide
```

The DNS guide uses the `kube-dns` Service name and `k8s-app=kube-dns` label for its CoreDNS checks. Read the actual address in the Pod's resolver settings. Installations can use a node-local cache or a customized DNS path. Query the participating Service and Pods for that installation. For a known healthy comparator, ask whether the same internal name resolves through the expected server. Record whether the response indicates a timeout, a negative DNS response, or a valid but unexpected address. Each pattern suggests a different next check.

If a lookup returns a DNS response for the test cluster name but the application's name fails, compare the queried name, search suffix, and expected record. A test from a different namespace can resolve the same short name under that namespace's search suffix. In the ticket, retain one successful lookup and one failed lookup with the server and names included. If no query from that Pod receives a reply, compare resolver reachability with the healthy client before editing global DNS settings. A failure only during upstream resolution has another shape. Internal names can resolve while a forwarded external lookup fails, so verify the relevant name class before assigning the incident to internal DNS.

## Compare egress and ingress with the admitted labels

NetworkPolicy depends on a supporting network plugin. Inspect policies selecting the source for egress and the destination for ingress. Isolation applies independently in each direction. Within an isolated direction, all applicable policy allow rules contribute to the allowed set. If both client egress and backend ingress are isolated, both sides must allow initiation of the intended connection. Replies to an allowed connection are implicitly allowed. A new connection in the opposite direction has its own policy decision.

```bash
kubectl get namespaces reports invoices kube-system --show-labels
kubectl -n reports get pods --show-labels -o wide
kubectl -n invoices get pods --show-labels -o wide
kubectl -n reports get networkpolicies -o yaml
kubectl -n invoices get networkpolicies -o yaml
```

For DNS, inspect the destination for the path that the source actually uses. A rule for TCP port 53 alone misses ordinary UDP queries in many clients. Account for UDP and TCP according to the cluster DNS deployment and its approved policy. Check the destination policies as applicable. Policy enforcement around translated Service addresses can depend on the plugin and traffic path, so check the real configuration and verify the permitted request. Update only the scope authorized for the workload. Then confirm name resolution from that original workload and verify a deliberately restricted path still behaves as required by the agreed policy.

When reading selectors, check indentation in the admitted policy. A single peer with a namespace selector and a Pod selector requires both. Separate peer list entries represent alternatives, which changes the allowed set. Compare the namespace labels selecting the destination namespace with the Pods' actual labels. If the source Pod's labels fail to match an egress policy's top-level selector, that policy does not apply to it. A report that a flow timed out is a reason to run these checks and inspect the network implementation's authorized telemetry. It does not by itself identify a policy rule.

In the report ticket, the authorized DNS traffic is part of the workload's operating contract. Review the existing effective allow rules before editing one manifest. An additional policy selecting the source might already allow that resolver. In that case the omission in one rule cannot explain the timeout on its own. If you have evidence of a separate client on the same node that uses the expected resolver, compare the exact namespace labels and selector matches for both clients. This controls for node placement while you investigate the policy difference.

## Read the Service endpoints for the second symptom

The invoice client's DNS success narrows its failure. Confirm the returned IP matches the intended invoice Service. Then check the Service selector, matched Pods, and EndpointSlices. The [Debug Services walkthrough](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#does-the-service-have-any-endpointslices) uses the Service label to find the slices. Adapt the label and namespace as follows.

```bash
kubectl -n invoices get service invoice-api -o yaml
kubectl -n invoices get pods --show-labels -o wide
kubectl -n invoices get endpointslices -l kubernetes.io/service-name=invoice-api -o yaml
```

| Observed client | DNS result | Service evidence | Next verification |
|---|---|---|---|
| Report client | Known internal name times out | Independent of the invoice slices | Confirm resolver destination and the policy that applies to that client |
| Invoice client | Name resolves to the intended address | No eligible members after rollout | Compare admitted Service selector with live Pod labels and port names |
| Comparable client on another node | Same resolver and applicable policy | Same current slice data | Compare the node's Service path if only one client still fails |

Slice data can identify a selector fault even while a DNS incident persists elsewhere. Confirm which release owns each label before changing the selector. If disabling a broad policy or reverting an unrelated workload makes a symptom disappear, the intervention may affect multiple paths and gives weaker evidence. A narrow, reviewed correction and repeated checks for both original clients better identify what recovered.

If invoice Pods are correctly selected but their slice entries are unready, investigate readiness evidence at the affected replicas. Check the probe's failure reason and its underlying dependency before treating the selector as the cause. Check whether rollout state includes older replicas and whether the corresponding slices contain ready backends during the update. Recording addresses and their conditions at the time of each probe gives the next operator a way to distinguish a brief readiness transition from a persistent selector drift.

## Decide what the two observations prove

```oca-lab
{
  "id":"cka-l-5-5b-network-evidence",
  "type":"branch",
  "title":"Separate DNS reachability from a missing backend",
  "prompt":"A report Pod times out on the documented DNS probe. An invoice Pod resolves its target name, but the invoice Service has zero eligible endpoints.",
  "trademark":"Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start":"dns",
  "nodes":{
    "dns":{
      "prompt":"A comparable report Pod reaches the resolver. The affected report Pod is newly selected by an egress policy. What should you compare?",
      "choices":[
        {"label":"Check the affected Pod's DNS destination and applicable egress rules","verdict":"best","next":"invoice","outcome":"The simulated policy omits the report client's configured resolver","explain":"Check the actual Pod and destination before preparing a rule for the required DNS traffic."},
        {"label":"Rename the invoice Service to fix both clients","verdict":"avoid","outcome":"The report client's known DNS query still times out","explain":"Changing a different Service name does not measure the report client's DNS reachability."}
      ]
    },
    "invoice":{
      "prompt":"The invoice Service selects app=invoice-api, while the new Pods only carry app=billing-api. What verifies the intended recovery?",
      "choices":[
        {"label":"Correct the selector or labels in the source and verify the slice and original request","verdict":"best","outcome":"The correct Pods appear and the original invoice request succeeds","explain":"The EndpointSlices confirm selection. The original request confirms the client traffic path."},
        {"label":"Close both incidents after the report client's first successful lookup","verdict":"avoid","outcome":"The invoice client still has no eligible backends","explain":"The DNS change says nothing about the invoice Service's member selection."}
      ]
    }
  }
}
```

Reserve node-level inspection for differences that follow node placement after confirming comparable client policy, backend membership, and traffic policy. A node comparison can distinguish a local symptom, but the responsible component depends on how that cluster implements DNS, Pod networking, and Services. Record the two repaired configurations independently. Repeat the known DNS check and the original application request from the report client. Repeat the invoice DNS query, slice check, and original application request. Keeping those results tied to the same clients makes the recovery review reproducible.

:::exam-lens Track the two client paths independently
DNS success and endpoint eligibility answer different questions. Verify policies using live selectors and confirm each outcome from the workload that experienced the failure.
:::
