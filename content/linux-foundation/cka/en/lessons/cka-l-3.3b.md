---
id: cka-l-3.3b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.3]
lang: en
title: "Endpoints, headless Services, and Service DNS discovery"
summary: "Diagnose Service discovery using EndpointSlices, readiness conditions, and regular or headless Service DNS records."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes)"
    checked: 2026-12-23
    expect: ["Service abstraction enables this decoupling"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/endpoint-slices/
    title: "EndpointSlices (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kubernetes.io/service-name", "publishNotReadyAddresses"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/dns-pod-service/
    title: "DNS for Services and Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Headless Services", "SRV Records"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/statefulset/
    title: "StatefulSets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["responsible for the network identity of the Pods", "serviceName"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A client can resolve its Service but the migration still fails
A ledger team needs two ways to reach its servers. Readers should use a stable Service name. A peer-aware maintenance job needs to discover individual StatefulSet Pods. After a rollout, the reader still resolves its usual name but gets intermittent errors, and the maintenance job expected to see a peer that is still starting. Investigate DNS answers separately from backend readiness and application state.
:::

## Read EndpointSlices before changing DNS

A Service with a selector has EndpointSlices maintained by Kubernetes. Each slice describes backend addresses and the port information they share. A backend can appear in the objects even when it should receive no new traffic. Read its conditions and confirm the address against the selected Pod. A dual-stack Service can have slices for both IPv4 and IPv6. Named target ports can resolve to different numbers on different workload revisions, so there may be multiple slices even in a cluster using a single address family.

| Endpoint entry | What it describes | Next check |
|---|---|---|
| `addresses` | Backend address or addresses | Pod identity, namespace and expected address family |
| `ports` | Port names, numbers and protocols shared by entries in the slice | Container process and Service `targetPort` |
| `conditions.serving` | Current serving readiness | Pod readiness and the particular check that failed |
| `conditions.terminating` | Endpoint is being removed | Pod deletion and connection-draining state |
| `conditions.ready` | Normally both serving and outside termination | Any Service setting that changes readiness publication |

For Pod-backed endpoints, `serving` reflects the Pod's Ready condition. `terminating` means the Pod has a deletion timestamp. A proxy usually avoids terminating endpoints but can use endpoints that are both serving and terminating if all available endpoints are terminating. The `ready` condition typically combines serving and termination. A Service using `publishNotReadyAddresses: true` is an important exception and can show `ready: true` for endpoints before the Pod is ready. This is sometimes useful in peer discovery when a group of Pods needs to find peers before it becomes ready. Evaluate this with the application's discovery protocol. Avoid changing the general reader Service merely to satisfy the maintenance job.

A reachable ClusterIP or a successful DNS answer does not establish that the Service has ready backends. Conversely, when the ledger process elects its own leader, Kubernetes reporting Ready does not identify which Pod is the leader. Ask the application for group membership or leadership status. Changing the Service selector should be based on the workload's labels and intended role, not on a guess about which name points to the leader.

## Compare a virtual IP with headless peer discovery

The following headless Service adapts the Service in the [Kubernetes StatefulSet example](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/statefulset/#components). The name and label reflect this ticket. It expects a StatefulSet named `ledger` in the same namespace with `spec.serviceName: ledger-peers`, matching Pod template labels, and a container listening on named port `peer` at 8080. The namespace and StatefulSet are prerequisites. A headless Service does not allocate a virtual ClusterIP, so clients can discover its endpoints directly.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: ledger-peers
  namespace: finance
spec:
  clusterIP: None
  selector:
    app.kubernetes.io/name: ledger
  ports:
    - name: peer
      port: 8080
      targetPort: peer
```

With a typical cluster domain of `cluster.local`, a normal Service called `ledger-read` has the fully qualified name `ledger-read.finance.svc.cluster.local`, which resolves to its Service IP address or addresses. The headless name `ledger-peers.finance.svc.cluster.local` instead resolves to eligible endpoint IP addresses. A Pod managed by the example StatefulSet can have an individual DNS name such as `ledger-0.ledger-peers.finance.svc.cluster.local`. The StatefulSet preserves the ordinal and network identity when that Pod is replaced, although an updated DNS answer can point to a different IP address. Pod DNS publication depends on the Service and endpoint conditions, and resolvers can retain cached answers or cache a failed lookup for a short period.

The peer job can use named SRV records if it needs the target names together with the port. The format is `_port-name._protocol.service.namespace.svc.cluster-domain`. Here `_peer._tcp.ledger-peers.finance.svc.cluster.local` can return records for the peer endpoints. For a regular Service, the SRV answer identifies the Service name and its named port. The application still decides which peer to connect to, whether to retry, and how to identify a leader.

## Determine which part of discovery failed

```oca-lab
{
  "id": "cka-l-3-3b-peer-discovery",
  "type": "branch",
  "title": "Diagnose a missing ledger peer",
  "prompt": "The general ledger Service resolves, but a specific peer is missing from discovery. Choose a check at each layer.",
  "trademark": "Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "The regular reader Service resolves to a ClusterIP. What should you check to see why the peer address is missing?",
      "choices": [
        {"label":"Query the headless name and inspect its EndpointSlices","next":"ready","verdict":"best","outcome":"The slice lists the peer with ready false","explain":"The reader's DNS answer is an address for a different Service. It gives no evidence about this Pod's readiness or peer address publication."},
        {"label":"Restart CoreDNS because one peer is missing","verdict":"avoid","outcome":"The cause is still unknown","explain":"One missing peer could follow workload readiness. Inspect the selected endpoints before changing DNS infrastructure."}
      ]
    },
    "ready": {
      "prompt":"The intended endpoint exists but the Pod has yet to become Ready. What should the administrator do first?",
      "choices": [
        {"label":"Read the Pod readiness conditions and the application's readiness events","verdict":"best","outcome":"You can distinguish a slow start from a failed readiness check","explain":"Confirm whether publishing unready peer addresses is explicitly needed for the peer protocol before changing that behavior."},
        {"label":"Direct normal reader traffic to the unready peer","verdict":"avoid","outcome":"The client may receive errors","explain":"Publishing an address does not make the server ready to handle reader requests."}
      ]
    }
  }
}
```

## Probe from the same resolver context as the client

The [Kubernetes DNS debugging task](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/) uses a `dnsutils` Pod running `nslookup`. These read-only variants assume a probe Pod with that tool already runs in the `finance` namespace. Replace the cluster domain with the suffix found in the probe's `/etc/resolv.conf`.

```bash
kubectl -n finance get endpointslices -l kubernetes.io/service-name=ledger-peers -o yaml
kubectl -n finance exec dnsutils -- nslookup kubernetes.default
kubectl -n finance exec dnsutils -- nslookup ledger-peers.finance.svc.cluster.local
kubectl -n finance exec dnsutils -- nslookup -type=SRV _peer._tcp.ledger-peers.finance.svc.cluster.local
```

Use the baseline lookup to check the resolver from that Pod. If the baseline succeeds while the peer lookup fails, inspect the exact namespace, Service name, cluster domain and publication conditions. If answers include the desired Pod but the job cannot connect, check the selected endpoint port, application health and the network policy for that client. Use an application-level check from the same client context to establish connectivity. Keep the queried name, DNS answer, matching endpoint address and local application result in the ticket. Different answers seen from a workstation outside the cluster might reflect a different resolver rather than a cluster failure.

For the rollout, capture observations before and after the new Pod becomes ready. Record the Pod's name, IP, and readiness reason, then compare the results with the headless answer from the same probe. A newly ready Pod can appear in the EndpointSlices before a resolver or client refreshes a cached answer. Allow the client to retry, or repeat the lookup from a fresh probe that uses the same resolver configuration. Repeatedly querying a name using a different namespace can obscure the timing because the search suffix changes. Use fully qualified names when comparing reports from two clients.

Also inspect more than the first EndpointSlice when a Service has several. If a reader sees failures while the rollout has a mix of old and new endpoints, compare the effective ports and readiness conditions across those slices. A Service using a named target port can legitimately point to different port numbers during a rollout, provided each Pod's application uses the named container port correctly. If one revision lists the correct port name but its process listens elsewhere, clients can see intermittent errors. Check whether the endpoint was usable at the time of the request, then verify the response separately on an authorized client. A separate application check is necessary for peer leadership, since DNS records and readiness conditions describe network targets and availability, not protocol state.

:::exam-lens Check each name and what it resolves to
A regular Service normally resolves to its ClusterIP. A headless Service exposes endpoint records. Compare those records with the selector, EndpointSlice conditions and observed client traffic.
:::
