---
id: pcdb-l-010
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.3
lang: en
title: Design private database network access
summary: Plan private database connectivity by checking VPC topology, service networking, address space, and client
  placement.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/private-ip
  title: Configure private IP (Google Cloud)
  checked: '2026-12-13'
  expect:
  - private services access
- url: https://docs.cloud.google.com/vpc/docs/private-service-connect
  title: Private Service Connect (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Private Service Connect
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
A healthcare analytics team is moving a PostgreSQL application into a shared services project. The database must use private addressing, while application teams deploy in separate VPCs and a reporting appliance remains on premises. The network review finds overlapping address ranges and asks for a connection design that can be operated without exposing the database broadly.
:::

## What you need to know

### Private address is an architecture choice

A private database address is useful when clients can reach it through a supported Google Cloud network arrangement. It does not create that arrangement automatically. Before provisioning, list the client VPCs, regions, IP ranges, and any on-premises networks. Check for overlaps with the ranges needed for managed service connectivity. Address planning is difficult to change after dependent applications and routes are established, so resolve collisions before a production rollout.

For Cloud SQL private IP, Google documents private services access as a network prerequisite. Private services access uses VPC network peering to connect a consumer VPC with a service producer network. The allocation of a range for that service connection and the VPC relationship must be planned with the networking team. Clients that need to connect must have reachability to the instance's private address through the supported topology. A proxy does not remove this requirement.

### Private services access and Private Service Connect

These connectivity patterns address different network needs. Private services access provides a peering based connection between a VPC and a Google managed service producer network. Private Service Connect provides service endpoints that let consumers connect to services through internal IP addresses and a service attachment model. Product support and configuration options vary, so confirm the specific database service and feature requirements in its current documentation before selecting a pattern.

Private Service Connect is useful when service producers and consumers need a more explicit endpoint relationship. It can support service access across organizational boundaries without requiring consumers to peer directly with the producer VPC. That does not mean every service can be reached through every PSC configuration, or that identity controls disappear. Validate service support, endpoint policy, DNS behavior, and producer acceptance. Treat the endpoint as one network component within the full database access design.

### Routing, DNS, and firewall review

A working connection depends on more than an IP being assigned. Verify routes between the application subnet and database endpoint, firewall policy, DNS resolution if applications use a name, and any hybrid connectivity path. An on-premises system may require Cloud VPN or Cloud Interconnect plus route exchange and return paths. A one-way route is not sufficient for a TCP session. Confirm that the specific client source is permitted and that no broad route or firewall exception unintentionally expands access.

VPC peering has scope and transitivity characteristics that matter in shared network design. A network should not assume that connectivity from VPC A to VPC B automatically lets VPC A reach a third network attached to B. Check the service's documented model and the organization’s route design. Where multiple consumer teams require access, consider a centralized network pattern with explicit endpoint ownership rather than informal chains of peering.

### Compare network patterns

| Pattern | Connectivity model | Planning concern |
|---|---|---|
| Private services access | VPC peering to a Google service producer network | Allocate non-overlapping service range and establish the connection |
| Private Service Connect | Consumer endpoint reaches a published service attachment | Confirm product support, endpoint lifecycle, and DNS behavior |
| Public IP with restricted sources | Internet routable endpoint with source restrictions | Minimize allowed ranges and configure secure connection handling |
| Hybrid path | On-premises routes connect to Google Cloud network | Check route exchange, return path, firewall policy, and failure recovery |

## How it works in practice

For the analytics team's first application, the network engineer inventories each VPC's CIDRs and confirms that the proposed managed-service range does not overlap. The team then enables the required private services access connection for the consumer VPC, provisions Cloud SQL with private IP, and records the database address in the service configuration. Application subnets receive the required routes and firewall treatment. The database team separately grants application identities access and creates narrowly privileged database users.

The change request should capture specific checks:

1. Identify every client source, including batch jobs and administrative tools.
2. Compare client, VPC, on-premises, and service allocation ranges for overlap.
3. Confirm the selected Cloud SQL connectivity feature supports the target topology.
4. Establish the private connection and check effective routes from a client subnet.
5. Resolve the configured database hostname from the actual application environment.
6. Test from each required source and confirm that an unapproved source cannot connect.
7. Record the network owner, database owner, and rollback procedure.

If the reporting appliance is on premises, do not assume that merely having a VPN is enough. Validate the advertisement of the necessary routes in both directions and ensure the appliance’s source range is allowed by the network policy. A test from a developer VM in the same VPC does not prove that the hybrid path works. Likewise, a successful ping is not a database health check because ICMP reachability does not prove that the database port, authentication, or SQL service is available.

If address overlap prevents direct routing, stop before creating an ad hoc translation rule. Determine whether the consumer VPC can be renumbered, whether a supported endpoint pattern better fits the service, or whether the application can move to a non-overlapping network. Document the operational owner for any translation layer and test failover behavior. An undocumented workaround can turn a later migration into a high-risk outage.

The rollout should include a small connectivity matrix. For each client, write down its source network, destination endpoint, name resolution method, route owner, and database identity. This makes gaps visible before a change window. It also prevents teams from treating a successful test from one subnet as proof that every application path is ready. Repeat the matrix after a failover or network migration because route propagation and DNS behavior may differ across environments.

:::warning Common pitfalls
- **Allocating a service range without checking every attached network.** Compare cloud and on-premises CIDRs first.
- **Assuming VPC peering is transitive.** Verify the exact route path for each client network.
- **Calling a private address inherently safe.** Continue to enforce route, firewall, IAM, and database controls.
- **Testing only from a nearby VM.** Test every real application and hybrid source path.
- **Using DNS success as proof of connectivity.** Check TCP establishment and an authenticated database query.
:::

:::exam-lens Exam focus
- Identify the network prerequisites for private IP connectivity.
- Distinguish private services access from Private Service Connect at the architecture level.
- Recognize address overlap and non-transitive paths as design constraints.
- Include hybrid routes and firewall controls in an application connectivity plan.
:::

:::predict The shared services team found overlapping client and service CIDRs, and an on-premises appliance also needs database access. What should block provisioning until resolved?
Resolve the address overlap and confirm a supported private connectivity design first. Verify bidirectional hybrid routes, firewall policy, DNS, and client reachability from the appliance before production provisioning.
:::

## Summary

- Private addressing requires a working and supported network path.
- Plan service ranges before creating production dependencies.
- Private services access and Private Service Connect use different connection models.
- Validate DNS, routes, firewall policy, return paths, identity, and database grants.
- Test from actual client locations, including on-premises systems.
