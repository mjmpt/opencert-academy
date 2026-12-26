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
id: gcpnet-l-009
objective_ids:
- gcp-nw-2.1
title: Build VPC foundations and connect projects deliberately
summary: Create VPC and subnet resources, then choose peering or Shared VPC according to ownership and route exchange
  needs.
sources:
- url: https://cloud.google.com/vpc/docs/overview
  title: Virtual Private Cloud overview
  checked: '2026-12-13'
  expect:
  - VPC network is a global resource
  - custom static routes
- url: https://cloud.google.com/vpc/docs/shared-vpc
  title: Shared VPC
  checked: '2026-12-13'
  expect:
  - host project
  - service project
- url: https://cloud.google.com/vpc/docs/configure-private-google-access
  title: Configure Private Google Access
  checked: '2026-12-13'
  expect:
  - enable Private Google Access
  - enable the API
- url: https://cloud.google.com/vpc/docs/vpc-peering
  title: VPC Network Peering
  checked: '2026-12-13'
  expect:
  - does not provide transitive routing
---

:::brief Scenario
A regional logistics company has separate application and analytics projects. Teams need private address space, controlled cross-project access, and an auditable network boundary. A console-created default network has inconsistent firewall rules, and a second peering link would not provide the desired transit path. The network team must replace it with an explicit design.
:::

## What you need to know

### VPC and subnet scope

A VPC network is a global resource. Its subnets are regional resources, each with an IPv4 range and optionally IPv6 configuration. Workloads in different regions can use subnets in one VPC while using regional addresses. This distinction matters for architecture: the network is not a regional container, although many attached services and subnet allocations are regional. A custom mode network gives the operator control over subnet creation. An auto mode network automatically creates regional subnets from predefined ranges. In an enterprise with existing RFC 1918 allocations, that convenience can cause conflicts. For production address management, teams generally select custom mode and allocate ranges before deploying workloads. A VPC also has distributed firewall rules and routes. Those controls are network-level resources, not settings on a physical router that the operator must maintain.

### Peering for two network domains

VPC Network Peering joins two VPC networks for private connectivity and exchanges eligible routes according to each side’s configuration. Each network remains separately administered. Peering can connect networks in different projects and even different organizations, subject to the peers’ configuration. Address ranges must be compatible and non-overlapping for the intended route exchange. Peering is not a transit service: if A peers with B and A peers with C, B does not reach C through A. Peering also does not exchange firewall rules. Each network’s administrators retain control over local security policy. Choose it when two independently owned VPCs need direct private communication, not when teams expect a central network to relay arbitrary traffic among many spokes.

### Shared VPC and delegated administration

Shared VPC is for projects in one organization. One project becomes the host project and contains the VPC network and subnets. Other projects attach as service projects. Eligible resources in those projects can use host-project subnets. This separates workload ownership and billing from network administration. A network team can own subnet ranges, routes, and firewall configuration while application teams administer their instances. A Shared VPC administrator attaches service projects and grants required permissions, including permission to use selected subnets. A service project admin can create instances using approved subnets without acquiring authority to redesign shared routes. A project cannot simultaneously act as a host and service project. Cross-folder participation requires appropriate administrative rights at both folders. These boundaries should be designed before projects are attached, because migration and IAM changes affect more than network reachability.

### Google API access and service perimeters

Private Google Access is a subnet setting that lets eligible VM interfaces without external IP addresses reach external IP addresses used by Google APIs and services, when the network requirements are met. It is not a general internet gateway, and it does not itself enable an API. The service API might need enabling in the consumer project. DNS, routes, firewall rules, and identity authorization still matter. Private Service Connect provides a different private access pattern through endpoints or published services; evaluate it when a private endpoint model is required. VPC Service Controls add a service perimeter around supported Google-managed services to reduce data exfiltration risk. They complement IAM and network controls. A perimeter does not replace identity authorization, and it needs ingress or egress rules for approved cross-boundary access. When troubleshooting a denied request, distinguish transport failure from an authorization denial and a perimeter violation.

### Expanding address capacity

Subnet range expansion changes the primary IPv4 range to a larger range that contains the existing range. It does not renumber current instances. The new range must not conflict with ranges in connected networks. Before expansion, inventory peering, VPN, Interconnect, Network Connectivity Center, and on-premises routes. A range that is unused locally can still overlap a remote network and break connectivity after route exchange. Expansion adds future allocation capacity. It is not a migration mechanism for moving existing addresses into a different range. If the team needs a different range, plan a second subnet and staged workload migration. Confirm the change’s impact on firewall rules, IP-based allowlists, DNS records, and any appliance that matches source ranges.

## How it works in practice

The logistics team documents an allocation plan before creating resources. The network project owns `prod-core`; application and analytics projects stay separate. A partner VPC is independently administered and needs direct private reachability, so the teams evaluate peering. They reject a triangular peering design as a transit shortcut.

```sh
gcloud compute networks create prod-core --subnet-mode=custom
gcloud compute networks subnets create app-us-central1 \
  --network=prod-core --region=us-central1 --range=10.40.0.0/20
gcloud compute networks subnets create data-us-central1 \
  --network=prod-core --region=us-central1 --range=10.40.16.0/20
```

Before running commands, the engineer verifies the active project or sets `--project` explicitly. The ranges are adjacent and do not overlap. If the application project must create VM instances in the host network, the organization administrator enables Shared VPC on the network project, attaches the service project, and grants subnet-use permissions. The application team does not receive authority to redesign shared routes. The ticket records which team owns network policy and who can create workloads.

For a no-external-IP VM that must call Cloud Storage APIs, the engineer enables Private Google Access on its subnet. They also verify API enablement, DNS, routes, firewall policy, and the workload identity’s permissions. For sensitive services, the security team separately evaluates whether VPC Service Controls should define an allowed service perimeter. A perimeter change is reviewed for its effect on legitimate service-to-service workflows before enforcement. The test uses the production subnet and identity, since a developer VM with a public IP would exercise different conditions.

A planned growth request asks for a larger application range. The engineer checks every connected route domain for overlap and confirms the desired prefix contains the current range. If the proposed prefix overlaps an on-premises CIDR, the team does not expand it. It revises the address plan or migrates workloads into a non-overlapping subnet. After approval, the team checks subnet details and route visibility from participating networks. It confirms existing instances retain their addresses and new instances allocate from the expanded capacity. A follow-up checks firewall and monitoring rules that refer to the former range.

## Comparison

| Need | Pattern | Administrative consequence |
|---|---|---|
| Direct private reachability between separately owned VPCs | VPC Network Peering | Each side configures peering; no transitive routing |
| Central subnet and route ownership across workload projects | Shared VPC | Host project owns network; service projects consume approved subnets |
| VM without external IP calls supported Google API endpoints | Private Google Access | Enable on subnet and satisfy service, DNS, route, and firewall conditions |
| Restrict data movement to supported managed services | VPC Service Controls | Configure perimeter and exceptions alongside IAM |
| Add allocation capacity while retaining current addresses | Subnet expansion | New range must fit and avoid conflicts in connected networks |

```oca-lab
{
  "id": "shared-vpc-delegation",
  "type": "branch",
  "title": "Delegate workload subnet use",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "A service-project operator can create instances but cannot edit a host-project firewall rule. They need to deploy into an approved subnet.",
      "choices": [
        {
          "label": "Verify the deploying identity and grant only the required subnet use while keeping firewall control central.",
          "verdict": "best",
          "outcome": "The deployment can use the subnet within its approved scope.",
          "explain": "The task is subnet consumption, not shared policy administration. Keep the host and service project responsibilities distinct.",
          "next": "confirm"
        },
        {
          "label": "Grant the operator network administration across the host project.",
          "verdict": "avoid",
          "outcome": "The operator can now change unrelated network settings.",
          "explain": "Project-wide network administration exceeds the stated deployment need and weakens central ownership."
        }
      ]
    },
    "confirm": {
      "prompt": "Subnet deployment succeeds with the narrow role, while the operator still cannot edit the central firewall. What should the acceptance record confirm?",
      "choices": [
        {
          "label": "Give the service-project operator host-project firewall administration for future convenience.",
          "verdict": "avoid",
          "outcome": "Firewall control extends beyond the designated team.",
          "explain": "The operator needs subnet use, while the ticket explicitly keeps central firewall policy under host-project ownership."
        },
        {
          "label": "Confirm instance deployment uses the approved subnet while host-project firewall ownership remains with the network team.",
          "verdict": "best",
          "outcome": "The test confirms both deployment and central ownership.",
          "explain": "Successful subnet use and retained central firewall control satisfy the stated delegation boundary."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google."
}
```

:::warning Common pitfalls
- Using auto mode without checking whether generated subnet ranges conflict with the enterprise plan.
- Assuming peering provides transit between networks that share a peer.
- Giving service project administrators broad network authority when they only need selected subnet use.
- Enabling Private Google Access and assuming API enablement, DNS, firewall, and identity checks are unnecessary.
- Expanding a subnet after checking only local ranges while ignoring on-premises or exchanged routes.
:::

:::predict The service project can create instances, but its operator cannot change a shared firewall rule. The team proposes granting project-wide network administration. Is that required for subnet use?
No. Separate workload deployment permissions from host-project network administration. Confirm the Shared VPC attachment and grant the narrow subnet-use permissions required for the role. Broad network administration would change the ownership boundary without resolving a narrowly scoped delegation gap.
:::

:::exam-lens Exam focus
- Distinguish global VPC scope from regional subnet scope.
- Choose peering for direct network connectivity and Shared VPC for centrally managed subnets used by projects in one organization.
- Identify Private Google Access conditions and separate them from API enablement and VPC Service Controls.
- Validate connected address spaces before subnet expansion.
:::

## Summary

- A custom mode VPC makes subnet allocation explicit.
- Peering connects separately administered networks and is non-transitive.
- Shared VPC centralizes network ownership while service projects operate eligible resources.
- Private Google Access, API enablement, IAM, and VPC Service Controls address different parts of service access.
- Range expansion requires containment and overlap review.
