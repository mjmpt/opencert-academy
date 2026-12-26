---
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
lang: en
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
id: gcpnet-l-010
objective_ids:
- gcp-nw-2.1
title: Provide controlled Google service access from VPC workloads
summary: Apply service access settings and VPC Service Controls with clear separation between network reachability
  and identity authorization.
sources:
- url: https://cloud.google.com/vpc/docs/configure-private-google-access
  title: Configure Private Google Access
  checked: '2026-12-13'
  expect:
  - VM interface does not have an external IP address
  - enable the API
- url: https://cloud.google.com/vpc/docs/private-access-options
  title: Private access options for services
  checked: '2026-12-13'
  expect:
  - Private Service Connect
- url: https://cloud.google.com/vpc-service-controls/docs/overview
  title: Overview of VPC Service Controls
  checked: '2026-12-13'
  expect:
  - service perimeter
  - independent of Identity and Access Management
---

:::brief Scenario
A healthcare analytics team moves batch workers into private subnets with no external addresses. Jobs must read approved Cloud Storage data and call selected APIs, while the security team wants to reduce the chance of data moving into unapproved projects. A developer VM succeeds, but production fails. The network engineer must isolate network, API, IAM, and perimeter causes before approving a narrow change.
:::

## What you need to know

### Separate access layers

Successful API access is a chain of independent conditions. The VM needs a usable route and DNS resolution to the selected API endpoint. Firewall policy must allow the traffic. The workload identity needs permission for the operation. The service API may need to be enabled in the relevant project. A security perimeter can impose additional service and resource constraints. When a request fails, diagnose each layer separately instead of broadening firewall rules first. A successful TCP connection does not prove that the caller may read an object. An IAM grant does not create a network path. A configured route does not make an API available to a principal. Capture the precise failure code and the identity used by the process.

### Private Google Access behavior

Private Google Access is enabled on a subnet. It is useful for VM interfaces without external IP addresses that need to reach supported Google API and service external IP addresses. The feature does not make the VM generally reachable from the internet and does not provide generic egress to arbitrary public hosts. VMs with external addresses do not need Private Google Access for API connectivity, although API network requirements still apply. The selected Google API domain option, DNS configuration, and routes influence where traffic goes. Review these settings consistently across environments. A test from a laptop or public-address VM can hide a missing subnet setting on the production path. The interface source address and chosen endpoint family also affect whether the documented requirements are satisfied.

### Private endpoints and service controls

Private Service Connect offers private service connectivity patterns, including consumer endpoints for supported Google APIs and access to published services. It is a fit when service traffic should use a private IP endpoint and its associated DNS and endpoint model. Private Google Access instead enables eligible subnet workloads to reach supported Google API address ranges without external VM addresses. VPC Service Controls create service perimeters for supported services and resources. They help manage data exfiltration risk, not authenticate a user or replace IAM. Perimeter ingress and egress rules define exceptions for legitimate access across the boundary. A design review should record project membership, services covered, access levels, and an operational recovery path. The team should test both allowed and denied flows before enforcing a new perimeter.

### Subnet growth and rollout safety

When a subnet has insufficient unused addresses, expansion can add capacity while preserving existing allocations, provided the expanded range contains the existing range and is valid. The network engineer evaluates the larger prefix against all networks that exchange routes with this VPC. Route propagation can expose the range to systems that previously had no path to it. Review peering, hybrid routes, and service networking allocations where applicable. If the proposed block conflicts with a connected range, plan a new subnet and workload move instead. Do not claim a larger aggregate casually when it includes address space reserved elsewhere. Check whether monitoring, firewall rules, DNS, and application allowlists depend on the original prefix.

### Operational evidence

Record source VM and subnet, source identity, target hostname, resolved IP, and exact error. Check whether the workload is in the expected project and whether its interface has an external address. Inspect subnet Private Google Access configuration, endpoint DNS, effective routes, firewall logs, API enablement, IAM policy, and applicable perimeter rules. Compare production to the known-good environment one property at a time. This produces a reproducible diagnostic trail and prevents emergency troubleshooting from becoming overly broad permanent access. Capture a successful request from the same identity and network path after remediation, not just a successful name lookup.

## How it works in practice

The production team creates a minimal test VM in the intended subnet using the same service account and no external address. The test job requests an object from the approved bucket and records DNS resolution and the API response. The engineer checks the subnet’s Private Google Access setting first. If it is disabled, that VM interface cannot use this feature to reach Google API addresses. Enabling the setting is only one part of the fix: the Storage API must be enabled for the operation, the identity must have the needed object permission, and the network must satisfy endpoint requirements.

The team then checks whether the hostname resolves to the intended API address family and whether the VPC has a valid route and egress firewall allowance. A firewall deny is corrected narrowly for the required destination and protocol. A permission-denied response after transport succeeds points toward IAM or a service perimeter, not subnet routing. A perimeter violation is reviewed with the data owner. The team adds a narrowly scoped ingress or egress rule only when the request represents approved business access. It does not remove the perimeter as a troubleshooting shortcut.

Before extending the worker subnet, the network team obtains route inventories from hybrid and peered environments. It confirms the proposed larger prefix includes the current range and avoids exchanged or reserved ranges. If a conflict exists, the team creates a separate subnet from an approved block and migrates workers in stages. The change ticket records before and after ranges, dependent routes, test identities, and rollback conditions.

For a managed service that should use a private consumer endpoint, the team evaluates Private Service Connect separately. It documents the endpoint address, DNS behavior, supported service, and project boundary. It does not assume Private Google Access and Private Service Connect are interchangeable. Final validation runs from the production subnet under the production identity and confirms the intended API operation. The engineer also runs a negative test to confirm an unapproved destination remains blocked by the control that is intended to enforce that boundary.

## Comparison

| Control | Primary role | Does not replace |
|---|---|---|
| Private Google Access | Subnet path for eligible VMs without external IPs to supported Google API addresses | IAM, API enablement, firewall and DNS review |
| Private Service Connect | Private endpoint or published-service connectivity pattern | Service authorization or application identity |
| IAM | Identifies allowed principals and actions | Network reachability or perimeter policy |
| VPC Service Controls | Limits access to supported services and resources across perimeters | IAM or VPC firewall rules |
| Subnet expansion | Adds address allocation capacity in a containing range | Address conflict review or workload renumbering |

:::warning Common pitfalls
- Treating a TCP connection as proof that an API operation is authorized.
- Assuming Private Google Access enables every API or arbitrary internet egress.
- Using broad firewall changes to address an IAM denial or perimeter violation.
- Removing a service perimeter during diagnosis instead of identifying the violated rule and approved exception.
- Expanding a range without checking route exchange with hybrid and peered networks.
:::

:::predict A VM without an external IP reaches a Google API endpoint, but the object read returns an authorization error. Should the team broaden the firewall rule?
No. Network reachability is already demonstrated. Capture the caller identity and denied action, then check IAM, API enablement, and any VPC Service Controls decision for that resource. Private Google Access supplies a network path for eligible traffic; it does not grant permission to read data.
:::

:::exam-lens Exam focus
- Trace access through DNS, routes, firewall, API enablement, IAM, and perimeter controls.
- Recognize that Private Google Access is per subnet and serves eligible VMs without external addresses.
- Differentiate Private Service Connect from Private Google Access and VPC Service Controls.
- Plan subnet growth against connected address spaces and application migration requirements.
:::

## Summary

- Service access depends on multiple independent network and identity layers.
- Private Google Access provides a specific path for eligible VM interfaces to Google API addresses.
- Private Service Connect and VPC Service Controls solve different connectivity and boundary problems.
- Use narrow diagnostics and approved perimeter exceptions.
- Address changes must account for routes beyond the local VPC.
