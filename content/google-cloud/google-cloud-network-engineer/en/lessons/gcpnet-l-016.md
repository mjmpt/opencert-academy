---
id: gcpnet-l-016
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-2.4
lang: en
title: Secure GKE control plane access
summary: Choose private cluster endpoints and authorized network controls that preserve administrator access.
origin: ai-draft
sources:
- url: https://cloud.google.com/kubernetes-engine/docs/how-to/private-clusters
  title: Customize your network isolation in GKE
  checked: '2026-12-13'
  expect:
  - You can customize external access, limited access, or unrestricted access
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/alias-ips
  title: VPC-native clusters
  checked: '2026-12-13'
  expect:
  - VPC-native is the default network mode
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
A retail organization has a private GKE cluster used by its payment service. A security review finds that administrators can reach a public control plane endpoint from unmanaged networks. The team must restrict access while keeping its managed build runners and emergency operations staff able to administer the cluster during a regional incident.
:::

## What you need to know
### Separate control plane and workload exposure
GKE network isolation covers access to the control plane and exposure of nodes or workloads. These are separate decisions. A private node configuration removes external IP addresses from nodes, but it does not by itself define every control plane endpoint access path. Likewise, restricting control plane access does not make an application Service private. Document the permitted administrator paths and workload ingress paths separately.

GKE offers DNS-based and IP-based control plane endpoints. DNS-based endpoint access can use IAM-based dynamic access policies and can allow access from other VPCs or external locations without a bastion, subject to configuration. IP-based endpoint access is controlled using endpoint settings and authorized networks. Authorized networks specify source IP ranges that may access the IP-based endpoint. If authorized networks are not configured for an external IP endpoint, external access may be unrestricted. Restrict access to known administration ranges and avoid broad allowlists that provide little security benefit.

### Private nodes and outbound access
Private nodes do not have external IP addresses. They have limited access to Google Cloud APIs and services. Private Google Access enables access to supported Google APIs using internal addresses. Private clusters commonly use Cloud NAT when nodes or workloads require outbound internet access. NAT provides egress translation; it does not create an inbound administration path to the control plane. Keep these functions distinct when designing access.

When a subnet's primary range is expanded, the new range may need to be added to the cluster's authorized networks. If it is omitted, new nodes from that address space may not register correctly with the control plane. This can surface during upgrades or replacement events, even when existing nodes continue to work. Put cluster network range changes through the same review process as endpoint allowlist updates.

### Least privilege and operational recovery
Use narrow administrator sources such as managed runner CIDRs, VPN egress ranges, or a controlled operations network. Confirm the source address seen by the control plane, not merely the workstation's local address. If administrators use Cloud VPN, the observed source may be a translated or routed range. Test access from the actual path before disabling a previously used endpoint.

Maintain a recovery path with named owners, tested credentials, and a documented change reversal. A too-restrictive allowlist can lock out legitimate operators. Review IAM roles and Kubernetes authorization separately from network reachability. A network connection to the API server does not grant permission to list or modify cluster resources.

## How it works in practice
The retail team inventories every administrative source: the corporate VPN egress range, two managed build runner ranges, and the emergency operations project. It checks which endpoint each client uses and confirms the source address visible on the network path. The team removes an obsolete vendor range and adds the verified runner prefixes to the approved set.

In the console, open Kubernetes Engine, Clusters, select the cluster, and review its networking and control plane access settings. For IP-based access, verify whether external and internal endpoints are enabled and inspect authorized networks. For DNS-based access, review the access policy and IAM principal requirements. Apply the smallest change that preserves required operations. If using `gcloud`, inspect the current `gcloud container clusters update` help for the exact authorized-networks and endpoint flags supported by the installed version.

Before applying a restriction, run a test from a managed runner and a test from an unapproved network. The managed runner should reach the API and authenticate with its intended identity. The unapproved source should fail at the network access layer. Then test a read-only Kubernetes operation to confirm that IAM and Kubernetes authorization are also correct. Do not infer access from a successful TCP handshake alone.

For private nodes that need outbound package or API access, verify Private Google Access and the approved Cloud NAT configuration. Test the specific required destinations. Avoid adding broad internet egress if the workload needs only Google APIs or a small set of external endpoints. During a subnet expansion, update the authorized network configuration where applicable, then replace or add one node pool in a controlled manner and verify node registration before wider rollout.

Record the prior endpoint settings, new source ranges, test identities, observed source IPs, and rollback procedure. Keep an emergency operator path that is protected by IAM and audited. Review it periodically so temporary broad access does not become permanent.

| Control | Governs | Does not provide |
|---|---|---|
| Authorized networks | Source IPs allowed to IP-based control plane endpoint | Kubernetes permissions |
| DNS-based endpoint policy | DNS endpoint reachability and IAM-based access controls | Workload ingress control |
| Private node addresses | Whether nodes receive external IP addresses | General outbound internet access |
| Private Google Access | Private access to supported Google APIs and services | Arbitrary internet egress |
| Cloud NAT | Outbound translated connectivity | Inbound control plane authorization |

### Access review cadence
Access paths tend to accumulate as teams add runners, VPN locations, and emergency tools. Assign an owner to each authorized range and remove entries with no current owner or workload. A short periodic review should compare the configured list with managed source inventories. Preserve an emergency path, but require a named identity and audit logging so it does not become an invisible permanent exception.

Test access after endpoint policy changes from both the ordinary operator route and the emergency route. Confirm the identity can perform only the needed Kubernetes operations. If a team uses a new VPN egress address, update the approved range through a reviewed change rather than temporarily allowing a broad corporate network. This keeps reachability predictable and narrows the effect of a compromised endpoint.




During incident exercises, rehearse endpoint recovery from a separate managed operations location and record the tested procedure. This catches stale ranges before an outage.
:::warning Common pitfalls
- Assuming private nodes automatically make the control plane private. Review endpoint settings independently.
- Allowlisting a broad source range for convenience. Use verified administration egress ranges.
- Confusing network access with cluster authorization. Test identity and Kubernetes permissions separately.
- Forgetting to update access ranges after subnet expansion. New nodes can fail to register.
- Using Cloud NAT as an inbound management solution. NAT addresses outbound translation needs.
:::

:::predict Administrators reach the private control plane from the corporate range, but an external build runner cannot; workload services are healthy. What should be checked?
Check endpoint mode and authorized network coverage for the runner’s actual egress address, then confirm its administrative path. Healthy workloads do not establish control plane reachability.
:::

:::exam-lens Exam focus
- Distinguish control plane endpoint access from node and workload exposure.
- Compare IP-based authorized networks with DNS-based endpoint access controls.
- Identify when private nodes need Private Google Access or Cloud NAT.
- Preserve administrative access while reducing exposure and validating authorization.
:::

## Summary
- GKE control plane access and workload exposure are separate design choices.
- IP-based endpoints can be restricted with authorized networks.
- Private nodes lack external IPs and may need explicit outbound paths.
- Network reachability does not replace IAM or Kubernetes authorization.
- Test from approved and unapproved sources before closing an access change.
