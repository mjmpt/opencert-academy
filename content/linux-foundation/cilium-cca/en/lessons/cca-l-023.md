---
id: cca-l-023
exam: cilium-cca
exam_version: Not stated on the current public exam page or exam-language guide
objective_ids:
- cilium-cca-cluster-mesh-1
lang: en
title: Cluster Mesh connectivity and trust boundaries
summary: Assess Cluster Mesh benefits, prerequisites, and trust boundaries across Kubernetes clusters.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/network/clustermesh/intro/
  title: Multi-Cluster (Cluster Mesh), Cilium documentation
  checked: '2026-12-13'
  expect:
  - fault isolation, scalability, and geographical distribution
  - single trust domain
  - without requiring any additional proxy or gateway
- url: https://docs.cilium.io/en/stable/network/clustermesh/setup/
  title: Setting up Cluster Mesh, Cilium documentation
  checked: '2026-12-13'
  expect:
  - PodCIDR ranges in all clusters and all nodes must be non-conflicting
  - All clusters must be configured with the same datapath mode
  - cilium clustermesh status --context $CLUSTER1 --wait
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
A healthcare analytics provider runs a reporting cluster in one region and a recovery cluster in another. A change request asks the platform team to share selected services while keeping cluster administration independent. The team must decide what Cluster Mesh provides, what it does not, and which trust and network conditions must be satisfied before connection.
:::

## What you need to know

### The problem Cluster Mesh solves
Kubernetes clusters normally have separate control planes and network domains. A Service name and its backing endpoints are ordinarily interpreted within the cluster where the workload runs. Teams can operate multiple clusters for fault isolation, scaling, or geographic distribution, but then need an explicit way to exchange network and service information. Cilium Cluster Mesh extends Cilium networking across clusters so pods can communicate across cluster boundaries and services can be discovered and load-balanced across participating clusters.

That capability is a networking extension, not a merger of Kubernetes control planes. Each cluster retains its own Kubernetes API server, workloads, and administrative lifecycle. Cluster Mesh exchanges selected state through Cilium components. It does not make a deployment in one cluster automatically manage workloads in another, and it does not remove the need to decide which services should be shared. Keep cluster ownership, application rollout, and mesh connectivity as separate operational concerns.

### Benefits and boundaries
The documented benefits include pod-to-pod connectivity within a flat IP address space, cluster-aware network policy enforcement, cross-cluster service discovery and load balancing, and service affinity that can prefer local or remote backends. These capabilities help teams avoid exposing every internal service through a public load balancer. They also allow a consumer in one cluster to reach an intentionally shared service in another, subject to routing and policy.

Cluster Mesh is useful for active-active deployments, migration, disaster recovery designs, and dividing workloads by region or trust boundary. These are patterns, not automatic outcomes. A mesh does not replicate application data, coordinate database writes, provide application-level failover semantics, or guarantee that a remote backend is healthy for a particular request. Those functions remain with the application, storage system, health checks, and operational procedures.

The mesh creates a shared trust domain. Cilium performs sanity checks on information received from remote clusters, but those checks cannot fully prevent a compromised cluster control plane from propagating malicious information. Connect clusters only when their security posture is mutually acceptable. A regulated production cluster should not be joined to an unmanaged test cluster merely because IP connectivity exists. Treat membership as a security decision that needs ownership, identity, certificate, and incident-response review.

### Architecture and prerequisites
Each cluster has a `clustermesh-apiserver` component. It exposes local state to remote clusters and synchronizes remote state locally. Cilium agents use local Kubernetes API state and synchronized remote Cluster Mesh state to program the local datapath. The data path forwards pod traffic directly between nodes; it does not require an additional proxy or gateway for that forwarding. The API server is a control-plane exchange point, not a mandatory application traffic relay.

Before connecting clusters, verify that they use the same datapath mode, their Cilium versions are within one minor release of one another, and their PodCIDR and node addresses do not conflict. Nodes need IP connectivity to the other clusters' node InternalIP addresses. The network must permit the documented control-plane communication. Native-routing deployments have additional requirements: the native routing CIDR must cover PodCIDRs across all clusters, and pods in the different clusters need IP connectivity. Do not assume a working node tunnel automatically provides pod routing.

Cluster names and numeric IDs must be unique. Current setup guidance assigns cluster IDs in the range 1 through 255 and requires lower-case, human-readable names subject to stated length and character rules. Changing a name or ID on a cluster with running workloads requires restarting those workloads because the ID contributes to security identity. Decide these values during installation planning rather than treating them as casual labels.

### Choosing a mesh shape
A full mesh connects each participating cluster with all others. A partial mesh connects only selected groups. Partial membership can reduce the set of trust relationships and simplify a design where production and analytics clusters share only a subset of services. It also makes reachability less uniform, so document which cluster groups should see each other. A connected control plane alone does not mean every service is exported or permitted by policy.

| Design choice | Use when | Operational consideration |
| --- | --- | --- |
| Full mesh | Most participating clusters need shared connectivity | Every member joins the common trust domain |
| Partial mesh | Only specific cluster groups should communicate | Maintain an explicit membership and reachability map |
| Public service exposure | External clients need an internet or enterprise edge | Mesh membership does not replace ingress or edge controls |
| Cluster Mesh | Workloads in trusted clusters need private cross-cluster networking | Plan CIDRs, node reachability, certificates, and policy |

## How it works in practice

A platform team has two clusters named `west` and `east`, with distinct IDs and non-overlapping pod ranges. The team first inventories node addresses, routing mode, Cilium versions, and firewall rules. It confirms the internal network can route between node InternalIP addresses, and that native pod routes are available if either cluster uses native routing. It records both clusters as one trust domain and selects a shared certificate authority for the Cluster Mesh API connections.

For an existing deployment, the operator validates health before making changes and uses the CLI to establish the connection. The following is a shape of the workflow; context names must match the kubeconfig contexts and prerequisites must already be met:

```sh
cilium status --context west
cilium status --context east
cilium clustermesh enable --context west
cilium clustermesh enable --context east
cilium clustermesh connect --context west --destination-context east
cilium clustermesh status --context west --wait
cilium clustermesh status --context east --wait
cilium connectivity test --context west --multi-cluster east
```

Connection is initiated in one direction, and the documented command establishes it bidirectionally. Status checks verify that the Cluster Mesh components and cluster connections are ready. The multi-cluster connectivity test then exercises pod reachability. A successful test demonstrates network connectivity for that test environment; it does not prove that a particular production Service is exported, that application readiness is correct, or that network policy permits the intended consumer.

If a connection fails, it checks local Cilium health, Cluster Mesh status, node reachability, address overlap, and the required network paths before changing policy. This order helps distinguish control-plane communication failures from datapath routing failures. Avoid opening broad firewall rules as the first response; identify which documented path is missing and verify its scope with the network owner.

For a new cluster, choose its name and ID at install time. Confirm the peer version and datapath settings first. Prepare the certificate trust and stable API-server reachability according to the chosen deployment method. Then enable Cluster Mesh on each side, connect the contexts, wait for status, and run the multi-cluster connectivity test. Treat changes to cluster identity as a workload-impacting migration because existing workload identities need recreation.

### Worked diagnostic: distinguish mesh control state from an application path

Both clusters report healthy local Cilium status, but a consumer in `west` cannot reach a selected endpoint in `east`. A healthy local status does not establish a working mesh path. Compare Cluster Mesh status in both contexts, verify that the intended clusters are connected, and check that PodCIDRs and node addresses do not conflict. Confirm node reachability and, for native-routing deployments, that the required pod routes exist. Then verify that the service was intentionally shared and that policy permits the consumer. Do not respond by broadening firewall access or changing cluster identity until the failing boundary is known. Mesh membership is a shared trust decision, so keep the two cluster owners involved and document which cluster and service are intended to communicate.

:::predict Each cluster reports healthy Cilium agents, but the multi-cluster connectivity test fails. The cluster inventory shows that one peer node address is unreachable from the other cluster. Is the service policy the first item to change?
No. The evidence points first to a node-reachability prerequisite for the mesh. Confirm the documented network path with the network owner and inspect Cluster Mesh status in both contexts. Check address overlap and routing before evaluating policy. Change policy only after the control-plane and datapath prerequisites are established.
:::

:::warning Common pitfalls
- **Treating a mesh as one Kubernetes cluster.** API servers and workload ownership remain separate. Use explicit deployment and access workflows for each cluster.
- **Assuming the control plane carries application packets.** Pod traffic is forwarded between nodes through the datapath. Verify node and, where required, pod routing.
- **Ignoring address overlap.** Unique, non-conflicting PodCIDRs are a prerequisite. Resolve IPAM planning before connecting the clusters.
- **Joining clusters with different trust postures.** Membership creates a shared trust domain. Review control-plane security and incident response first.
- **Changing cluster IDs casually.** IDs affect security identities. Plan a controlled workload restart if an identity change is unavoidable.
:::

:::exam-lens Exam focus
- Explain how Cluster Mesh extends Cilium networking across independent Kubernetes clusters.
- Distinguish shared networking from shared Kubernetes control-plane ownership.
- Identify the trust-domain consequence of joining clusters.
- Recognize datapath, version, CIDR, and node reachability prerequisites.
- Select full or partial membership based on intended connectivity and trust boundaries.
:::

## Summary

- Cluster Mesh adds cross-cluster pod networking, policy awareness, and a foundation for shared services.
- Clusters remain separately administered and do not become one Kubernetes control plane.
- The API server synchronizes state; pod traffic is forwarded between nodes by the datapath.
- CIDRs, datapath mode, Cilium versions, node reachability, and trust must be checked before joining.
- Membership is a security decision because connected clusters share a trust domain.
- Validate health, connection status, and multi-cluster connectivity in both cluster contexts.
