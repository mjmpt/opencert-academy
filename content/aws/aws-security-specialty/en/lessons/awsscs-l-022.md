---
id: awsscs-l-022
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: en
title: Segment VPC traffic by trust boundary
summary: Choose subnet, security group, network ACL, and firewall boundaries that
  match application flows, then verify the resulting paths.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design and troubleshoot network security controls
  - Design network segmentation based on security requirements
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC?
  checked: '2026-12-13'
  expect:
  - A subnet is a range of IP addresses in your VPC
  - Use route tables to determine where network traffic
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
  title: Security groups
  checked: '2026-12-13'
  expect:
  - A security group controls the traffic that is allowed to reach and leave the resources
  - Security groups are stateful
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
  title: Network ACLs
  checked: '2026-12-13'
  expect:
  - allows or denies specific inbound or outbound traffic at the subnet level
  - NACLs are stateless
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
A regional health analytics company is moving a reporting service into AWS. Its public API, application workers, and database currently share one subnet, and an audit found temporary administrative rules that were never removed. The change ticket asks for boundaries that restrict lateral movement while preserving the documented API-to-worker-to-database flow.
:::

## What you need to know

### Segment around trust and required flows

Amazon VPC provides a logically isolated network whose address ranges, subnets, gateways, and routes you define. A subnet is an address range in one Availability Zone. Subnet boundaries help organize placement and routing, but a subnet alone does not grant or deny access. Route tables determine where packets are directed. Security groups and network ACLs decide whether traffic is permitted at different scopes. Use these controls together rather than treating a private subnet as an access policy.

Start with a flow inventory. For each tier, record its callers, destinations, protocol, port, direction, and business reason. In this example, clients reach the API over HTTPS. The API calls workers on a documented application port. Workers reach the database on its listener port. Operators use an approved administrative path. The database should not accept client traffic just because the API is public. Naming the actual flows exposes unnecessary connections before rules are written.

Place tiers into subnets according to exposure and routing needs. Public-facing load balancers may need routes to an internet gateway. Application and data subnets generally do not need direct inbound internet routes. A private subnet can still have outbound paths through a NAT device, endpoint, or other network connection, so inspect its route table. “Private” describes routing and addressing characteristics, not an assurance that every path is safe.

### Apply controls at the right scope

Security groups are associated with supported resources or network interfaces. They contain allow rules and are stateful. When an allowed connection is established, response traffic is permitted automatically. This suits workload relationships such as allowing the API tier to connect to a worker port or the worker tier to connect to a database port. Use references to the caller’s security group when the intended relationship is between tiers, instead of embedding changing instance addresses.

Network ACLs apply at subnet boundaries. Their inbound and outbound rule lists can allow or deny traffic. Rules are evaluated in ascending rule-number order, and the first match decides the result. They are stateless, so both directions of a flow need suitable rules. ACLs can provide a subnet-level guardrail, such as explicitly denying a prohibited CIDR, but they require care with return traffic and ephemeral ports. A restrictive ACL that forgets response traffic can break otherwise correct application flows.

AWS Network Firewall provides managed network protections for VPC traffic paths when centralized inspection or network-level policy is required. Its placement and routing must be designed so traffic traverses the firewall. Merely deploying an inspection endpoint does not force packets through it. Security groups, subnet ACLs, routes, and firewall policy solve related but distinct problems. Choose the simplest combination that enforces the documented boundary and can be operated reliably.

### Separate north-south and east-west controls

North-south traffic crosses a network boundary, such as between the internet and a VPC or between a data center and AWS. East-west traffic moves between internal workloads, subnets, or VPCs. A public entry point and private application tiers need different policies. Likewise, a shared VPC does not mean every workload should communicate freely with every other workload.

Create explicit trust zones. The edge tier accepts required client traffic. The application tier accepts calls from approved edge or service identities. The data tier accepts connections only from designated application identities. Management access follows its own approved route, rather than a broad SSH or RDP rule from the internet. This structure limits blast radius when one component is compromised and makes review easier because each rule communicates an intended relationship.

### Treat routing and filtering as a path

To troubleshoot, trace both forward and return paths. First confirm address ranges do not overlap across connected networks. Then inspect route tables, gateways, peering or transit attachments, and appliance routes. Next evaluate network ACL rules in both directions. Finally, inspect security group rules on source and destination interfaces. A packet needs a valid route and must pass each applicable control. A correct rule in one layer cannot compensate for a missing route or a deny in another layer.

| Control | Scope and behavior | Good fit | Review question |
|---|---|---|---|
| Route table | Directs traffic from a subnet or gateway | Choosing the network path | Does this destination have a route through the intended boundary? |
| Security group | Resource or interface level, stateful allow rules | Workload relationships | Which source workload may initiate this connection? |
| Network ACL | Subnet level, stateless ordered allow or deny rules | Additional subnet guardrail | Are forward and return rules present, and does an earlier rule match? |
| Network Firewall | Routed inspection and network policy | Central inspection of selected paths | Do routes send intended flows through the firewall? |

## How it works in practice

Assume the service has an internet-facing Application Load Balancer in edge subnets, API instances in application subnets, and a database in data subnets. The owner documents HTTPS from clients to the load balancer, TCP 8443 from the load balancer to the API, and TCP 5432 from the API to the database. Those port values belong to this example, not AWS defaults. The security team rejects a proposed database rule allowing the whole VPC CIDR because it would also authorize unrelated systems.

The operator creates separate security groups for edge, API, and database roles. The database rule names the API security group as its source. The API rule permits the listener from the edge security group. The edge permits the public listener required by the service. Egress rules are reviewed against actual dependencies rather than silently assumed to be unrestricted. Application and data subnet route tables are checked to confirm they have no unintended direct internet path.

For a network ACL used as an extra boundary, the team records request and response directions. It assigns rule numbers with room to insert later rules. A broad allow numbered earlier than a specific deny would render the later deny ineffective for matching traffic. The review tests the ordered list, source and destination ranges, protocol, and response path. If these rules become too complex, the team should use workload-level groups for the relationship and reconsider whether the ACL adds meaningful protection.

The rollout is staged. First, the team captures current routes and rules. It deploys the new tier groups and validates expected health checks and application flows in a test environment. It then checks negative cases, including a direct attempt from a general client subnet to the database. During production change, operators monitor application health and flow evidence.

If the API cannot connect after the change, the operator traces one five-tuple: source address, source port, destination address, destination port, and protocol. The route table confirms the next hop. The ACL is checked in both directions and in rule order. Security group references and actual network-interface associations are verified. VPC Flow Logs can help determine whether traffic was accepted or rejected at supported observation points, but they do not replace checking route intent or application health.

:::predict Evidence check: The application tier needs database access on one port, but its subnet also hosts unrelated workloads. Which boundary should the team tighten first?
Place the database and application workloads in boundaries that reflect their trust and required flows. Permit the application security group to reach the database on the required port, then review subnet routes and network ACL rules for unintended paths. Keep the rule narrow and validate expected and denied traffic.
:::

```oca-lab
{
  "id": "awsscs-022-subnet-boundary",
  "type": "branch",
  "title": "Review a subnet boundary",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A service subnet has a route to a database subnet, and the application needs TCP 5432. Which change best limits the workload path?",
      "choices": [
        {
          "label": "Allow the application security group to reach the database security group on TCP 5432.",
          "verdict": "best",
          "outcome": "The required application flow remains available with a narrow workload rule.",
          "explain": "The rule states the intended source, destination, and port.",
          "next": "second"
        },
        {
          "label": "Allow every service in the subnet to use every database port.",
          "verdict": "avoid",
          "outcome": "Unrelated workloads gain unnecessary reachability.",
          "explain": "Only the application connection on TCP 5432 is required. Allowing all ports and sources exceeds that requirement."
        }
      ]
    },
    "second": {
      "prompt": "Flow Logs show the expected connection, but a second unrelated subnet can also reach the database. What should the review do?",
      "choices": [
        {
          "label": "Close the review because the expected connection appears in the logs.",
          "verdict": "avoid",
          "outcome": "The unrelated subnet retains database access.",
          "explain": "The expected flow confirms one working path. It does not rule out other paths permitted by the network configuration."
        },
        {
          "label": "Inspect subnet routes and network ACL scope, then remove the unnecessary path and recheck required flows.",
          "verdict": "best",
          "outcome": "The database remains reachable by the application while the extra path is removed.",
          "explain": "Flow Logs reveal observed traffic, while route and ACL review can identify paths that remain possible."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a subnet as a firewall. A subnet defines placement and address range. Inspect route tables and filtering controls separately.
- Using a VPC-wide source for every tier. Scope rules to the workload that needs the connection, preferably through security group relationships where supported.
- Forgetting ACL return traffic. ACLs are stateless. Model request and response directions, including relevant port ranges.
- Adding a firewall without changing routes. Confirm the intended path traverses inspection in both directions where required.
- Assuming connectivity proves least privilege. Test required and prohibited flows, then review the rules that permitted them.
:::

:::exam-lens Exam focus
- Match security groups, network ACLs, and network firewalls to their scope and behavior.
- Separate routing decisions from packet filtering decisions.
- Segment public, application, and data workloads around documented trust boundaries.
- Trace both directions when a stateless control is involved.
- Identify whether a proposed rule permits only the intended workload relationship.
:::

## Summary

- Subnets organize address space and placement; route tables determine paths.
- Security groups are stateful resource-level allow controls.
- Network ACLs are stateless subnet controls evaluated by ascending rule number.
- Firewalls only inspect traffic that routing sends through them.
- Design from required flows and validate prohibited paths as well.
