---
id: gcpnet-l-022
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-3.3
lang: en
title: Cloud DNS routing, forwarding, and DNSSEC
summary: Choose DNS answer policies and validate delegation, health signals, and cache effects.
origin: ai-draft
sources:
- url: https://cloud.google.com/dns/docs/routing-policies-overview
  title: DNS routing policies and health checks (Google Cloud)
  checked: '2026-12-13'
  expect:
  - You can configure DNS routing policies for resource record sets in private or public zones
- url: https://cloud.google.com/dns/docs/dnssec-config
  title: Manage DNSSEC configuration (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Enabling DNSSEC helps to protect your domains from DNS spoofing and cache poisoning attacks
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
A retail service is adding regional endpoints and wants DNS to steer new connections during a controlled rollout. The change owner must compare weighted and failover policies, confirm health-check eligibility, and account for recursive caches before promising a cutover time.
:::

## What you need to know

### Choosing an Interconnect model

Dedicated Interconnect uses a direct physical connection between a customer network and Google's network. It requires the customer's equipment to meet Google at a colocation facility and the customer to provide and operate routing equipment. It suits organizations with that physical presence and the capacity requirements to justify the circuit. Partner Interconnect uses a supported service provider between the customer network and Google. It is useful when the customer cannot reach a colocation facility directly or does not need an entire Dedicated connection. The provider has separate service responsibilities, so its handoff and escalation process belong in the design.

Cross-Cloud Interconnect is a direct physical connection between Google's network and another cloud provider's network. It targets cloud-to-cloud connectivity, rather than a customer-owned data center handoff. Partner Cross-Cloud Interconnect uses a supported provider for that cloud-to-cloud path. Confirm the selected product matches both endpoints and the provider model; product names are similar but operational responsibilities differ.

### Connections and VLAN attachments

The physical or provider connection and the VLAN attachment are separate resources. The connection establishes the underlying Interconnect capacity or provider relationship. A VLAN attachment associates a VPC with that connectivity and supplies the information needed for a Layer 3 routing session. Cloud Router uses BGP to exchange routes over the attachment. Creating the physical connection alone does not advertise application prefixes. Likewise, a BGP session without the required attachment and route policy does not prove that the intended workload can reach the remote network.

Partner provisioning commonly involves creating an attachment and sharing its pairing key with the provider. Treat the key as a provisioning credential: share it only through the approved provider process and rotate or remove access when a request is abandoned. Confirm provider completion, attachment state, BGP state, and learned routes in sequence. For Dedicated, coordinate the physical order, cross-connect, connection state, VLAN attachment, and router configuration with the colocation and network teams.

### Capacity, MTU, and routing

Choose capacity based on measured peak traffic, growth, and failure behavior. A redundant design must carry the required load after a component failure, not merely divide normal load evenly. Check the documented capacities and location constraints for the chosen product before ordering. Align the VPC MTU and connected attachments as Google recommends, and verify any on-premises path has compatible MTU. A mismatch can create symptoms where small packets work but larger transfers stall.

Use Cloud Router to exchange only the prefixes required by the design. Review advertised and learned routes on both sides, avoid unintended broad advertisements, and check for overlap. Route availability depends on BGP and policy in addition to circuit status. A route test should include the return path because asymmetric routing can break stateful firewalls even when one direction is present.

### Availability and SLA reasoning

Availability targets depend on the complete topology. A single connection has a different failure profile from redundant connections placed across appropriate Google edge availability domains. The required SLA is tied to specific topologies and configuration conditions. Read the current SLA table for the exact product and topology before promising a percentage. Do not assume that two attachments on one physical connection provide the same resilience as independent connections. Also account for the customer router, provider network, power, fiber path, and remote site.

A topology review should identify shared fate. Two circuits can still share a customer router, conduit, provider, or facility. A diversity claim is meaningful only when the failure domains are understood. Test failover in a controlled window and confirm both route convergence and application recovery. Keep VPN as a possible encrypted or backup path when it fits the requirements, but confirm its capacity and routing behavior rather than treating it as an automatic substitute.



## How it works in practice

```sh
dig @AUTHORITATIVE_SERVER api.example.net A
dig @CLIENT_RECURSOR api.example.net A
```



### Interconnect evidence during troubleshooting

Use a layered diagnostic order. Start with the connection or provider provisioning state. Check the VLAN attachment state next, then the Cloud Router BGP session, learned and advertised routes, VPC effective routes, firewall decisions, and application response. This order prevents a team from changing application settings to compensate for a missing route. Save timestamps because provider handoffs and control-plane states can change during an incident.

If BGP is established but a destination is unreachable, compare the exact prefix on both sides. Check whether a more specific route or a route filter changes the selected path. Confirm the return route and inspect firewall policy in both directions. If small requests succeed but larger transfers fail, investigate MTU and path behavior. Keep the test source and destination stable so results from separate teams can be compared.

If an attachment is not ready, compare the provider's pairing details with the attachment region, service type, and key status. Avoid creating replacement attachments repeatedly because that creates more identifiers and can leave stale provider requests. Establish who cancels or cleans up an abandoned provisioning request. Escalate with the exact resource ID, region, timestamps, and observed state.

### Capacity and change planning

Capacity planning must include the degraded state. Estimate peak traffic over the busiest period, growth during the planning horizon, and traffic that moves when one link fails. Verify that the remaining path supports essential services. Avoid claiming resiliency based solely on aggregate normal-state bandwidth. Test realistic workloads and observe utilization and latency.

The change ticket should list the expected BGP peer state, prefixes, and application transaction. It should define a hold point before production cutover. If the peer advertises unexpected routes, stop and correct route policy. If application checks fail despite expected routes, restore the previous path and investigate the service separately. This keeps route propagation from expanding while an unknown fault is active.


### DNS migration acceptance criteria

Write acceptance criteria before implementation. For a public service, include authoritative answers, recursive answers, delegation, DNSSEC validation when enabled, and an application request. For a private service, include a positive lookup from an authorized VPC and a negative visibility test from an unauthorized network. For forwarding, include a query to the target namespace and a query outside that namespace. This catches an overly broad forwarding configuration.

Keep evidence that identifies the resolver, source network, query name, query time, and returned data. Avoid screenshots without context. If answers differ, compare zone selection and cache state before making edits. Escalate to the resolver owner with reproducible details. A clean record of these checks helps a later operator distinguish a transient cache from a persistent configuration issue.

## Comparison

| Policy | Good fit | Operational limit |
|---|---|---|
| Weighted | Gradual distribution across targets | Resolver caching affects observed proportions |
| Geolocation | Answer selection by client geography | Resolver location can differ from end-user location |
| Failover | Backup answer after supported health failure | TTL and existing connections delay user impact |

```oca-lab
{
  "id": "gcpnet-022-interconnect-route-triage",
  "type": "branch",
  "title": "Trace a missing Interconnect prefix",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "The VLAN attachment is operational and BGP is established, but the peer lacks one approved prefix. Select the first evidence-based check.",
      "choices": [
        {
          "label": "Replace the physical circuit immediately because a missing prefix proves link failure.",
          "verdict": "avoid",
          "outcome": "Trace a missing Interconnect prefix: start decision 2 misses the evidence requirement",
          "explain": "The operational attachment and established session do not support replacing the circuit yet."
        },
        {
          "label": "Inspect Cloud Router advertisements and route filters, then compare the peer import policy and learned routes.",
          "verdict": "best",
          "outcome": "Trace a missing Interconnect prefix: start decision 1 meets the evidence requirement",
          "explain": "The session is established, so route advertisement and acceptance are the next evidence points.",
          "next": "validate"
        }
      ]
    },
    "validate": {
      "prompt": "The prefix is configured for advertisement but absent from the peer learned routes; the peer import policy rejects that prefix length. Choose the next action.",
      "choices": [
        {
          "label": "Have the peer owner correct the approved import policy, then verify the prefix and return path before application testing.",
          "verdict": "best",
          "outcome": "Trace a missing Interconnect prefix: validate decision 2 meets the evidence requirement",
          "explain": "The evidence identifies peer import policy as the cause; validate route installation and symmetry after correction."
        },
        {
          "label": "Coordinate the approved peer policy correction, then verify the exact prefix in the learned route table and test return routing.",
          "verdict": "avoid",
          "outcome": "Trace a missing Interconnect prefix: validate decision 1 misses the evidence requirement",
          "explain": "This wrongly treats the peer policy as correct and would leave the known rejection unresolved."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating weighted answers as exact per-request load balancing. Include recursive cache behavior in the design.
- Combining unsupported policy types. Check the zone type and policy support before implementation.
- Enabling DNSSEC without coordinating parent delegation. Validate the trust chain from a recursive resolver.
- Confusing DNS failover with application failover. Test new connections and service health.
:::

:::predict A change record for a Cloud Interconnect path reports an operational VLAN attachment and established BGP, but the application prefix is absent from the peer route table. Is the physical connection the leading cause?
No. The operational attachment and established BGP session make a physical outage less likely. Check the Cloud Router advertised route configuration, prefix filters, and the peer import policy, then compare the configured and learned routes on both sides. A healthy session can carry no intended prefix when advertisement or policy is wrong. Escalate to the provider only if service state or link evidence points to the underlying connection.
:::

:::exam-lens Exam focus
- Select weighted, geolocation, or failover behavior from the traffic requirement.
- Recognize TTL caching as a limit on steering precision.
- Identify DNSSEC delegation checks and unsupported private-zone cases.
:::

## Summary

- Routing policies influence DNS answers, not packet paths.
- Health checks and caching shape failover behavior.
- DNSSEC requires a valid public delegation chain.
- Verify policy eligibility before choosing a design.
