---
id: gcpnet-l-001
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.1
lang: en
title: Plan a global VPC with regional subnet boundaries
summary: Separate global network scope from regional subnet and workload placement.
origin: ai-draft
sources:
- url: https://cloud.google.com/vpc/docs/overview
  title: VPC overview
  checked: '2026-12-13'
  expect:
  - VPC networks
  - subnets
- url: https://cloud.google.com/vpc/docs/using-vpc
  title: Using VPC networks
  checked: '2026-12-13'
  expect:
  - global
  - regional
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
A retail company is moving its order service into Google Cloud in two regions. The security team wants one centrally governed network, while the application team needs regional failure isolation and room to add a second environment. The design review must distinguish network scope from resource placement before anyone allocates ranges.
:::

## What you need to know

### VPC scope and subnet scope
A VPC network is a global resource in a Google Cloud project. Its subnets are regional resources, and a single VPC can contain subnets in multiple regions. This lets workloads in different regions use one network identity and exchange traffic through Google Cloud's internal network, subject to routes and firewall policy. Global scope does not mean every resource is globally available. Compute instances, subnet ranges, and many managed services remain tied to regions or zones.

This distinction is central to architecture planning. Teams often ask for a “regional VPC” when they mean a VPC with subnets in one region. Treating those terms as interchangeable leads to mistaken assumptions about routing, ownership, or failure domains. Record the VPC as the global administrative and connectivity boundary, then record each subnet with its region, purpose, and consumers.

A subnet is not a security boundary by itself. Firewall rules and policies determine which traffic is permitted. A subnet can be dedicated to a tier or workload to make address allocation and policy easier to understand, but segmentation still requires explicit controls. Likewise, a single VPC does not automatically grant application teams permission to create or administer every resource in it. IAM roles and project organization govern those actions.

### Choosing one VPC or several
A shared VPC design can centralize network administration in a host project while service projects contain workloads. This pattern supports delegated ownership: a network team manages the host project and subnet resources, while application administrators deploy approved resources in attached service projects. It is useful when teams need a common network policy and central address plan. It does require explicit IAM setup, a clear host-project lifecycle, and coordination around subnet capacity.

Separate VPCs can be appropriate where administrative, regulatory, or operational boundaries differ. They also provide independent route and firewall policy spaces. However, separate networks add interconnection work if applications must communicate, and connectivity does not automatically make overlapping address ranges safe. Peering, VPN, and other connections have specific routing behavior. Choose boundaries based on ownership and traffic needs rather than assuming that a VPC per team is inherently safer.

A practical design starts with trust and operations questions. Who owns firewall policy? Who approves address reservations? Which workloads must communicate privately? Can the application team create service resources without changing network infrastructure? Which failure or compliance boundary requires independent control? The answers determine whether Shared VPC or distinct networks fit better.

### Regional placement and resilience
Place subnets in regions where their consumers and services run. A subnet belongs to one region, though the VPC can contain other subnets elsewhere. For a service that must tolerate a regional event, plan workloads and dependencies in another region and consider whether data, DNS, load balancing, and external connectivity also support that goal. Merely adding a second subnet does not make an application resilient if all instances remain in one region or a critical dependency remains unavailable.

Do not infer that global VPC scope eliminates latency or regional service constraints. Cross-region communication has different latency and operational characteristics from same-region traffic. Managed products can have their own supported locations and network attachment models. Confirm those constraints for each service before deciding that a resource can attach to a chosen subnet.

Address allocation should reflect this topology. Reserve a range for each regional subnet and avoid assigning the same block to on-premises networks, partner networks, or other connected VPCs when those routes may need to coexist. A collision can prevent useful reachability even if the VPC itself accepts the subnet. Keep a central inventory containing CIDR, region, environment, owner, and planned expansion space.

### Governance and change boundaries
Central networking reduces duplicate policy, but it can create a queue for routine changes. Define which actions belong to the network team and which are delegated. For example, the central team can create subnet ranges and firewall policy, while service owners deploy instances into preapproved subnets. The exact permission design should follow least privilege and current IAM documentation.

A change record should identify the project, VPC, region, subnet, range, route implications, and owners. Review the blast radius of global changes separately from regional ones. A firewall policy change can affect several regions even when the triggering request concerns one application. A subnet change affects workloads attached to that regional range. Keep a rollback or remediation plan for route and firewall changes, since reverting a subnet allocation may require resource migration rather than a simple edit.

## How it works in practice

A company has production order services in `us-central1` and wants a standby deployment in `us-east1`. Its data center uses `10.40.0.0/16`, and another cloud team has reserved `10.60.0.0/16`. The design owner first records both existing blocks in the enterprise IP inventory. They choose an unused parent allocation, then divide it into region and environment ranges with room for growth. The specific ranges below are illustrative and must be checked against the organization's complete inventory before use.

```text
VPC: retail-prod (global)
  us-central1: 10.80.0.0/20, order production subnet
  us-east1:    10.80.16.0/20, order standby subnet
  us-central1: 10.80.32.0/20, shared services subnet
```

The network team creates the VPC and regional subnets in the host project, attaches approved service projects, and grants application operators only the permissions needed to deploy into assigned subnets. It checks routes and firewall controls independently. The application owner then verifies that the load balancer, health checks, database path, and name resolution have suitable regional behavior. The design review records that the VPC is global but each listed subnet and its workloads have regional placement.

Before implementation, reviewers test four questions. Are any blocks overlapping with existing connected networks? Is the correct region selected for the workload and service dependencies? Does a second region contain the dependencies needed for recovery? Can an application administrator alter shared network controls? An unresolved answer is a design issue, not a reason to begin provisioning and hope that a later connection will work.

## Comparison

| Design choice | Useful when | Main review concern |
|---|---|---|
| One VPC with regional subnets | Teams share network administration and address policy | Global policy changes can affect multiple regions |
| Shared VPC across projects | Network and service ownership need separation | IAM, host-project ownership, and subnet delegation |
| Multiple independent VPCs | Boundaries require separate routing or administration | Connectivity and nonoverlapping ranges must be planned |
| One regional subnet only | A workload is intentionally limited to one region | This alone does not provide regional resilience |

:::warning Common pitfalls
- **Calling a VPC regional.** Document the VPC as global and its subnets by region.
- **Treating a subnet as a firewall boundary.** Apply and review explicit firewall controls.
- **Assuming Shared VPC grants broad access.** Set IAM roles deliberately for host and service projects.
- **Allocating from a local spreadsheet only.** Check all connected networks and reserved blocks.
- **Equating two regions with a recovery design.** Verify data, dependencies, DNS, and traffic management too.
:::

:::predict The order platform is planned in two regions, but the proposal labels the VPC itself as regional and puts both subnet ranges in one region. What must the review correct before approval?
Correct the scope statements and allocate a subnet in each intended region. The VPC is global, while subnets are regional. A second region in a diagram does not create regional capacity if its subnet and dependencies are absent. Then check address overlap, regional service support, and recovery dependencies.
:::

:::exam-lens Exam focus
- Identify the global VPC and regional subnet scopes.
- Choose Shared VPC when central network ownership and delegated workload projects fit the requirements.
- Distinguish network segmentation from firewall enforcement.
- Evaluate regional placement against workload and dependency requirements.
:::

## Summary

- A VPC is global, while each subnet belongs to a region.
- Global network scope does not remove regional service or workload constraints.
- Shared VPC separates network administration from workload projects when IAM is configured.
- Subnets help organize addresses and workloads, but firewall controls provide traffic enforcement.
- Validate every range against all networks that may need connectivity.
