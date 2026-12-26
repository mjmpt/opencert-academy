---
id: awsscs-l-023
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.3
lang: en
title: Troubleshoot network filtering and traffic evidence
summary: Diagnose blocked and unexpected flows by separating routes, security groups,
  network ACL evaluation, and flow log evidence.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: SCS-C03 Infrastructure Security task 3.3
  checked: '2026-12-13'
  expect:
  - Design and troubleshoot network security controls
  - Design and troubleshoot appropriate network controls
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
  title: Control traffic using security groups
  checked: '2026-12-13'
  expect:
  - Security groups are stateful
  - A security group controls the traffic
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
  title: Control subnet traffic with network ACLs
  checked: '2026-12-13'
  expect:
  - We evaluate the rules in order
  - starting with the lowest numbered rule
  - NACLs are stateless
- url: https://docs.aws.amazon.com/vpc/latest/userguide/flow-logs.html
  title: Logging IP traffic using VPC Flow Logs
  checked: '2026-12-13'
  expect:
  - capture information about the IP traffic going to and from network interfaces
  - Diagnosing overly restrictive security group rules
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
A logistics company deploys a new payment service behind an internal load balancer. Health checks pass, but application requests from one worker subnet time out after a security change. The on-call engineer must identify which network layer blocks the flow without broadening access for every workload.
:::

## What you need to know

### A connection depends on several independent decisions

A packet succeeds only when the network has a path and applicable controls permit it. Routing determines the next hop. Security groups filter traffic at an associated resource or interface. Network ACLs filter traffic at subnet boundaries. A network firewall or appliance can add another policy point when routing sends traffic through it. DNS resolution, listener configuration, host firewalls, and application health can also fail independently. Troubleshooting is faster when each layer is tested as a separate hypothesis.

Write down the tuple for a failing connection: source IP and port, destination IP and port, protocol, and time window. Record the expected caller and target. Confirm the source resolves to the address you think it does. Verify the destination listener is healthy and listening on the intended port. Do not start by adding an all-traffic rule. That can mask the cause and create a lasting exposure.

### Security groups are stateful allow lists

A security group controls traffic allowed to reach and leave associated resources. Its rules specify protocol, port range, and source for inbound traffic, and destination for outbound traffic. Security groups are stateful: return traffic for an allowed connection is automatically permitted. A successful outbound connection does not require a separate inbound rule for its response. A new connection initiated from the other side is different and must match its own inbound rule.

Check the security group actually attached to the target network interface, not just a group with a familiar name. A resource can have multiple security groups, and their allow rules combine. A restrictive group does not subtract permission granted by another attached group. For a tier-to-tier relationship, group references can express intent better than a CIDR range that may include unrelated systems.

### Network ACLs are ordered and stateless

Each subnet is associated with one network ACL at a time. ACL inbound and outbound rules are numbered and evaluated from the lowest number upward. The first matching rule decides allow or deny, so a later narrow deny cannot override an earlier broad allow. If no numbered rule matches, the default final behavior applies. Review the actual association and rule order for the source and destination subnets.

Because ACLs are stateless, request and response packets are evaluated separately. An inbound allow for a service port does not automatically permit the return packet. A design must account for source and destination ports in both directions. This is a frequent cause of timeouts: the request reaches the target, but the response is rejected at a subnet boundary. Security group state tracking does not change ACL behavior.

### Flow logs provide evidence with limits

VPC Flow Logs capture information about IP traffic to and from network interfaces, subnets, or a VPC, depending on where configured. Data can be delivered to CloudWatch Logs, Amazon S3, or Amazon Data Firehose. Records can help diagnose overly restrictive group rules, monitor traffic reaching an instance, and determine direction. Logging is collected outside the traffic path and does not add network latency.

A record is not a packet capture and does not explain application intent. Delivery configuration and permissions must work before records appear. A missing record can mean the observation scope or time range is wrong, or that delivery has not completed. Use flow log fields and status to narrow a network hypothesis, then confirm the related rules and routes. The log does not prove that the application processed the request correctly.

| Evidence or control | What it can tell you | What it cannot establish alone |
|---|---|---|
| Route table | Which target is selected for a destination | That the destination accepts traffic |
| Security group rules | Whether a resource-level allow rule matches | Whether a route or ACL permits the packet |
| Network ACL rules | Whether ordered subnet rules permit each direction | Whether stateful response tracking applies |
| VPC Flow Logs | Observed traffic metadata and accept or reject evidence | Application-level success or full packet contents |
| Application health check | Whether the service reports healthy to its checker | That every client path is authorized |

## How it works in practice

The engineer first records a failing flow from worker address 10.20.4.17 to internal load balancer address 10.20.12.40 on TCP 9443. The exact addresses and port are from the fictional company network. A command-line connection test confirms the timeout, and service owners confirm that the target listener is healthy. This separates service availability from a general network path issue, but it does not identify a filter.

The engineer checks the worker subnet route table for a route to the load balancer subnet and confirms the expected local VPC route applies. The destination subnet has the expected association. No inspection appliance route is involved. If a custom route were present, the engineer would verify the appliance's return path too. Asymmetric routing can produce failures even when one direction appears correctly forwarded.

Next, the engineer inspects the target network interface's attached groups. The load balancer group permits TCP 9443 from the application-worker group. That rule matches the intended relationship. The engineer then checks the ACLs associated with both subnets. The destination ACL allows the request, but the source ACL's outbound list has an earlier deny matching the return destination port range. Since ACL rules are stateless and ordered, this is a credible cause. The review also checks whether the target subnet's outbound ACL permits the initial packet and the worker subnet's inbound ACL permits the response.

The team avoids replacing the deny with a broad allow. It narrows the rule to the documented source and destination ranges and required protocol and port behavior, after validating how the application and connection tracking use ports. The change is reviewed by the network owner. A test from the approved worker succeeds, while a test from a separate general-purpose subnet remains blocked. That negative test matters because a fix that restores service by opening the whole VPC has not preserved segmentation.

Flow records can be queried by interface, address, protocol, port, and time. Keep clocks and time zones aligned across the application log, load balancer log, and network record. A rejected record can indicate a filtering decision, but it does not necessarily identify which exact policy line was responsible. Use the interface and direction to locate the relevant group or subnet ACL, then inspect the live configuration. Accepted traffic means the observed network layer allowed it. It does not confirm that TLS negotiation, authentication, or the application request succeeded.

:::predict Evidence check: A connection attempt is absent from the application log, and the reported source address is known. What evidence should the responder compare before changing a rule?
Check the route and subnet network ACL in both directions, then inspect the stateful security group rules and relevant Flow Logs for the time window. A missing application event does not identify which network layer blocked the connection. Change only the layer whose evidence shows the mismatch.
:::

:::warning Common pitfalls
- Opening all protocols from an entire VPC to diagnose one timeout. Identify the exact five-tuple and add only the justified flow.
- Looking at an unattached security group. Verify the groups on the actual network interface or load balancer.
- Assuming an inbound ACL rule permits the response. ACLs evaluate each direction independently.
- Placing a narrow ACL deny after a broad allow. The first matching rule wins.
- Treating absent flow log data as proof that no packet was sent. Check scope, time, delivery, and query fields.
- Stopping at network acceptance. Confirm the listener and application process the request.
:::

:::exam-lens Exam focus
- Distinguish stateful security group behavior from stateless ACL evaluation.
- Apply ACL rule order when deciding which entry matches.
- Troubleshoot using route, interface, subnet association, and flow evidence.
- Recognize why return traffic can fail even when the initial request is allowed.
- Use logging to narrow a fault without mistaking it for packet capture or application validation.
:::

## Summary

- Trace a flow using source, destination, protocol, ports, and time.
- Routes select a path; security controls independently permit or reject traffic.
- Security groups are stateful, while network ACLs are stateless.
- ACL rules are evaluated from the lowest number, with the first match controlling.
- Flow Logs aid diagnosis but do not describe application processing.
