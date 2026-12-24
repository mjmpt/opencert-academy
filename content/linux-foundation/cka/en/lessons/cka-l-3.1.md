---
id: cka-l-3.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.1]
lang: en
title: "Connectivity between pods and the cluster network model"
summary: "Trace container, Pod, and Service traffic paths and verify which addresses clients can rely on."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/
    title: "Services, Load Balancing, and Networking (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["without the use of proxies or address translation"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods, networking (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["share an IP address and port space"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/service/
    title: "Service (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["ephemeral resources", "logical set of endpoints"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service work by IP?", "Are the Pods working?"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief A worker still dials a retired Pod address
A reporting API moved to a different node during a release. A worker continues attempting to connect to the address saved from yesterday's Pod. The API's new sidecar can reach the application over loopback. Locate the client and listener on the relevant network path, compare a direct backend request with a Service request, and verify recovery when replicas change.
:::

## Separate the Pod network namespace from the Kubernetes namespace

A container joins the network namespace of its Pod. Other containers in the same Pod use that network namespace too. This includes the Pod's addresses, network interfaces, and port space. A sidecar can send requests to the application's listener at `127.0.0.1` when both run in the same Pod. If two containers both try to bind the same address, protocol and port in that Pod, their processes normally compete for the same socket. Separate ordinary Pods can each bind their own port 8080.

A Kubernetes namespace organizes API objects and scopes operations such as a Service selector. It does not create a common loopback interface across the Pods in that namespace. If a team moves a sidecar to a separately deployed Pod while preserving the Kubernetes namespace, the worker and sidecar can no longer use loopback to reach each other's container. They need a reachable network address and a listener configured for that address.

Check where the process actually binds before interpreting the move. An application configured only for Pod-local loopback may require an explicit listener and an approved network path when its client runs in a different Pod.

Before using loopback as evidence, read the admitted Pod. It may have a separate listener bound specifically to loopback. Test traffic sent for the Pod IP independently. Pods with `hostNetwork: true` use the node's network namespace and can share network ports with other processes there. Use that mode only when the component needs it and the environment permits it. The [Pod networking reference](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/pods/#pod-networking) documents communication within ordinary Pods.

## Distinguish the backend address from the stable Service path

Under the [Kubernetes network model](https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/#the-kubernetes-network-model), an ordinary Pod has an address for each supported address family and the Pod network can route between Pods on different nodes without mapping every container to a node port. A network implementation provides the connectivity. It can use routed links or a tunnel between nodes while keeping the Pods' network identities. NetworkPolicy and infrastructure controls can restrict the communication available to a particular client. The IP need not be reachable outside the cluster.

A replacement Pod may be assigned a different address. A restart of one container within the existing Pod can happen without substituting a new Pod. Treat the Pod UID, node placement, current Pod IP and container restart count as separate evidence. If an operator sees the same Pod name twice, they should still check the UID before assuming it is the same Pod. Some controllers reuse a predictable name after replacement.

A common ClusterIP Service supplies a stable in-cluster address and a DNS name while its selected backends change. Its `targetPort` maps to the backend listener, while the Service port is what callers use. The Service's selector matches labels of Pods in its own namespace. A worker from another namespace can still request the Service using its qualified name if the network allows it. Changing which Pods serve the application normally changes the related EndpointSlices, rather than a worker's configured name.

| Connection in the reporting ticket | Target address | Evidence it supplies |
|---|---|---|
| Sidecar to the application in the same Pod | Loopback on the application's listener port | The application answers inside the shared namespace |
| Worker to a current backend | Pod IP on its resolved backend port | A specific remote process and the tested Pod path respond |
| Worker to the ClusterIP Service | Service IP or Service DNS name and Service port | Discovery and forwarding work for that client path |
| Client outside the cluster | The deployment's authorized entry point | The cluster edge and exposed route serve that request |

:::predict Two reporting Pods use port 8080. Why can both be healthy on one node while two containers in a single Pod may conflict on that port?
Separate Pods have their own network namespaces and Pod IPs, so both can bind port `8080`. Containers in the same Pod share its IP address and port space. If both try to bind the same address and port, the second listener can fail to start.
:::

## Adapt the upstream hostnames connectivity check

The [Debug Services walkthrough](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#are-the-pods-working) tests individual backends directly before attributing failures to Service forwarding. In the reporting ticket, use the same comparison from a permitted worker whose image contains curl. The sample Pod and addresses are illustrative. Obtain the actual Pod and Service addresses first. Read the Service port and corresponding slice port from the API.

```bash
kubectl -n reports get pods -l app=reports-api -o wide
kubectl -n reports get service reports-api
kubectl -n reports get endpointslices -l kubernetes.io/service-name=reports-api -o yaml
kubectl -n workers exec report-worker -- curl --max-time 4 -fsS http://10.244.2.17:8080/health
kubectl -n workers exec report-worker -- curl --max-time 4 -fsS http://reports-api.reports.svc.cluster.local:80/health
```

This example uses IPv4 for the direct address and assumes the cluster DNS domain is `cluster.local`. An IPv6 literal within the URL needs square brackets. The Service's own port is 80 in the ticket. The selected Pod's listener is 8080. Changing both the destination and request route at the same time makes an unexpected result harder to attribute. Use the same health path and protocol for the two tests and confirm that the endpoint permits the client identity and any service-level HTTP host configuration.

If the backend path responds but Service traffic fails, check slice selection, Service ports, and the Service forwarding path. If the Service IP works while the qualified Service name fails, check name resolution from that worker. Failure at a Pod IP leaves possible causes in the listener, network policy, and Pod routing. A successful request to one backend does not verify all CNI paths or even other backends of this Service. When the incident seems node-specific, gather the same evidence from clients on both the affected and a comparable node and record their labels and addresses.

## Verify stable discovery through a normal release

Update the worker configuration to use the intended Service name and port. Confirm that the corrected worker sends a known request, and compare the resulting response and application records with the earlier failed example. At the next approved test rollout, observe the old and new Pod names, UIDs and endpoints while the Service address stays stable. Verify after the endpoint membership changes. An old address can be reassigned to another Pod, so keeping a verified backend IP as permanent configuration risks reaching an unrelated listener later. Use current backend addresses in diagnostic notes with the time and object identity attached.

If the client needs replica identities rather than one Service address, consider the documented headless Service behavior for its application design. That is a different discovery contract and can return backend addresses. A normal ClusterIP Service fits this ticket because each ready reporting API replica can handle the same request.

:::exam-lens Choose the target that matches the path under test
Loopback verifies an in-Pod connection. A current Pod address checks one backend. The Service name and port are the client-facing target for this application.
:::
