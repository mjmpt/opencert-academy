---
id: gcpnet-l-040
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-6.4
lang: en
title: Insert network inspection without losing the traffic path
summary: Choose between multi NIC routing appliances, policy based routes, Network Security Integration, Packet
  Mirroring, and Cloud IDS for defensive inspection.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/vpc/docs/multiple-interfaces-concepts
  title: Multiple network interfaces (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Software running within the guest OS of a multi-NIC instance can perform packet inspection
  - Within the guest OS of each multi-NIC instance, you must configure route policies and local route tables
- url: https://docs.cloud.google.com/vpc/docs/policy-based-routes
  title: Policy-based routes (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Matching traffic is redirected to an internal passthrough Network Load Balancer
  - Policy-based routes are evaluated before subnet routes, static routes, and dynamic routes
- url: https://docs.cloud.google.com/network-security-integration/docs/nsi-overview?hl=en
  title: Network Security Integration overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - without changing routes in the VPC network
  - network appliance VM decides whether to allow or block the packets
- url: https://docs.cloud.google.com/intrusion-detection-system/docs/configuring-ids
  title: Configure Cloud IDS (Google Cloud)
  checked: '2026-12-13'
  expect:
  - configure packet mirroring
  - monitor Virtual Private Cloud (VPC) communication for malicious activity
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
A regional payment processor must inspect traffic between application subnets and a partner network. The security team needs inline blocking for a narrow set of flows, plus passive threat detection across selected workloads. Existing routes support production traffic, so the change must be tested without redirecting unrelated services.
:::

## What you need to know

### Pick the inspection behavior first

Inspection designs differ by what happens to the original packet. An inline appliance receives the packet on its path and decides whether it can continue. A passive sensor receives a copy, while the original packet follows its normal path. That distinction determines whether the design can enforce a block or only produce findings.

Google Cloud offers several ways to build these patterns. A self-managed appliance VM can use multiple network interfaces in separate VPC networks. You manage its guest operating system, inspection software, routing, scaling, and health. Network Security Integration (NSI) connects appliance deployments to consumer VPCs through firewall policy rules and GENEVE encapsulation. It supports in-band inspection and out-of-band mirroring. Cloud IDS is a managed intrusion detection service. It inspects mirrored traffic and reports threats; it is not a self-managed appliance and the IDS endpoint does not become a general purpose inline firewall.

### Multi NIC appliances and next hops

A multi NIC VM can connect to multiple VPC networks, often separating untrusted, trusted, and management traffic. Software in the guest can inspect or translate packets. The guest needs route policies and local route tables for each direction, and cloud routes must deliver selected traffic to the appliance.

For availability, use multiple appliance VMs rather than one inspection point. Google documents using two or more multi NIC instances as backends for an internal passthrough Network Load Balancer in each VPC network when connecting VPCs. Health checks should represent inspection readiness, since a running VM might have a stopped inspection process or incorrect forwarding table.

### Policy based routing

A policy based route (PBR) selects traffic using source address, destination address, and protocol in addition to destination routing. It redirects matching traffic to an internal passthrough Network Load Balancer. That load balancer distributes packets to appliance backends, which must have IP forwarding enabled. PBR rules are evaluated before subnet, static, and dynamic routes, but after special routing paths. A broad or high priority match can therefore affect more traffic than a conventional destination route.

PBR is not a direct route to an arbitrary VM address. Its next hop must be an internal passthrough Network Load Balancer. Give rules unique priorities because equal priorities can be resolved by an internal algorithm rather than longest-prefix matching. PBR cannot match on port, and routes are not exchanged through VPC Network Peering or Network Connectivity Center. A ticket asking to steer only HTTPS needs a different control for the port decision.

### NSI, Packet Mirroring, and Cloud IDS

NSI separates the service producer, which runs appliances, from consumer networks that supply traffic and policies. In-band NSI sends packets through appliances that decide whether to allow or block them. Out-of-band NSI sends a copy for analysis without changing the original flow. Firewall policies match traffic, and GENEVE carries packets to appliances. This supports centralized inspection without rebuilding consumer VPC routes.

VPC Packet Mirroring creates a copy for collector instances behind an internal passthrough Network Load Balancer. Check the source interface: a policy in one network does not automatically capture every interface of a multi NIC VM. Other interfaces need their own applicable policy. Mirroring includes headers and payload, so filters and collector access are security controls.

Cloud IDS provides managed threat detection over mirrored VPC traffic. Create an endpoint in the workload region, prepare private services access, then attach a Packet Mirroring policy. Use Cloud IDS for managed detection and alerting. Use a self-managed appliance or in-band NSI for custom inline decisions or blocking. An IDS alert is not an enforced drop.

| Pattern | Original packet path | Who operates inspection logic | Use it when |
|---|---|---|---|
| Multi NIC VM with routes | Forwarded through VM | Your team or appliance vendor | You need a self-managed router or firewall topology |
| PBR plus internal passthrough load balancer | Matching traffic is steered to appliance backends | Your team or appliance vendor | You need selective steering by addresses and protocol |
| NSI in-band | Appliance is in the packet path | Producer manages appliance; consumer manages policy association | Appliance decisions must allow or block traffic |
| NSI or VPC mirroring, including Cloud IDS | Original flow continues; a copy is analyzed | Producer, collector operator, or Google Cloud for IDS | You need detection, forensics, or traffic analysis without inline enforcement |

## How it works in practice

The payment processor scopes production traffic. The ticket identifies source subnet `10.40.8.0/24`, partner destination `10.90.0.0/16`, and TCP. It asks for inline inspection on those flows and passive detection for the source subnet. The team records both requirements before choosing resources.

For a self-managed design, the team deploys two appliance VMs across separate zones, connected to the appropriate VPC networks. Guest route policies send application packets through inspection toward the partner, with return traffic taking the matching path. Network routes direct only intended traffic to the load-balanced next hop. The team tests both directions, management access, health checks, and loss of one backend. It does not allow arbitrary forwarding between interfaces by default.

For PBR, the team creates a policy with source, destination, protocol, scope, and unique priority. Its next hop is the forwarding rule for an internal passthrough Network Load Balancer with the appliance VMs as backends. The team confirms IP forwarding on those backends. Because PBR cannot select destination port, it cannot isolate TCP port 443 from other TCP traffic. The security team uses a supported firewall policy or appliance rule for that finer decision.

For passive monitoring, the team creates a Cloud IDS endpoint in the workload region, prepares private services access, and attaches a mirroring policy to the subnet. It checks every interface carrying in-scope traffic, confirms threat logs appear, and measures mirrored volume before expanding scope. Cloud IDS is out of band, so detection does not block the flow.

A staged rollout starts with a test subnet. The operator checks packet counters, appliance health, routing, and application response paths. The change window then adds one production source range. A rollback removes the association or route policy and confirms normal routing resumes. Retain logs, policy identifiers, source ranges, and approval for audit.

:::warning Common pitfalls
- **Treating a multi NIC VM as a transparent bridge by default.** Configure guest routing and validate symmetric return paths.
- **Pointing a PBR next hop at a VM IP.** Use the required internal passthrough Network Load Balancer forwarding rule.
- **Giving matching PBR rules equal priorities.** Assign unique priorities and test overlapping criteria before rollout.
- **Expecting PBR to match a port.** It matches supported address and protocol fields, not destination port.
- **Assuming Packet Mirroring captures every interface.** Verify policies for each VPC network interface used by the VM.
- **Expecting Cloud IDS to block a packet.** Treat it as managed detection over mirrored traffic, and use an inline control for enforcement.
:::

:::predict The payment processor needs inline blocking for a narrow source and destination flow plus passive threat findings for a wider workload range. Cloud IDS reports a finding, but the original connection still succeeds. Is IDS malfunctioning, and which control should own the block?
The evidence matches Cloud IDS out-of-band detection: it analyzes mirrored traffic and reports findings without becoming the inline drop point. Keep Cloud IDS for passive coverage and place the narrow enforcement requirement on a supported inline appliance path, such as the approved in-band inspection design. Validate the selected source interfaces, route symmetry and appliance health with a test flow. Do not turn a detection alert into an assumption that packets were blocked.
:::

:::exam-lens Exam focus
- Decide whether the requirement calls for inline allow or block decisions, or passive analysis of a copy.
- Identify the internal passthrough Network Load Balancer as the PBR next hop.
- Recognize that multi NIC appliances need guest route policies and correct return paths.
- Distinguish managed Cloud IDS detection from custom self-managed inspection appliances.
- Check the scope and filters of mirroring policies, including separate VM interfaces.
:::

## Summary

- Choose the packet path from the security outcome: enforcement needs inline inspection, while passive detection uses mirrored traffic.
- Multi NIC appliances require guest routing, cloud routing, and resilient backends.
- PBR steers matching address and protocol traffic to an internal passthrough Network Load Balancer.
- NSI integrates producer appliances with consumer VPCs using in-band inspection or out-of-band copies.
- Cloud IDS detects threats from mirrored traffic and does not itself enforce inline drops.
