---
id: gcpnet-l-021
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-3.3
lang: en
title: Cloud DNS zones, records, and migration
summary: Plan zone visibility, authoritative ownership, and a reversible DNS cutover.
origin: ai-draft
sources:
- url: https://cloud.google.com/dns/docs/overview
  title: Cloud DNS overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud DNS is a high-performance, resilient, global Domain Name System (DNS) service
- url: https://cloud.google.com/dns/docs/zones
  title: Create, modify, and delete zones (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Each managed zone that you create is associated with a Google Cloud project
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
A SaaS operator is moving a customer service to a new endpoint while keeping private and public users on distinct resolution paths. A deployment review found that the current name-resolution ownership and rollback steps are unclear. You must design a Cloud DNS change that is visible to the right clients and safe to validate.
:::

## What you need to know

### Public and private zones

A managed zone is a container for records under a DNS suffix. A public zone serves names through public DNS and requires delegation at the parent registrar or DNS provider before internet resolvers can reach its authoritative name servers. A private zone is visible only to authorized VPC networks. This is useful for internal service names, but it does not make an application endpoint private by itself. The endpoint and its firewall or load-balancer configuration determine network reachability.

Use separate names or carefully planned split-horizon behavior when an internal service needs a different answer from its public counterpart. A private zone can shadow public names for authorized clients. That makes private-zone record completeness and ownership important: a missing record in the private view may not fall back to the public answer. For Shared VPC, create the private zone in the host project and authorize the relevant network, or use the documented cross-project binding approach. Check the project and network identifiers before rollout.

### Forwarding and peering

A forwarding zone sends matching queries to specified target name servers. It fits a migration where an existing corporate DNS system remains authoritative for a namespace. A peering zone lets one VPC use another VPC's DNS resolution order. Peering does not provide general IP connectivity between the networks, and routes do not by themselves establish DNS visibility. Both sides need compatible network reachability and suitable authorization.

Server policies support inbound or outbound forwarding behavior at the VPC level. Inbound forwarding lets on-premises clients query Cloud DNS through a connected network and resolve eligible private, forwarding, or peering zones. Outbound forwarding lets a VPC send queries to an external resolver. Select the method based on who initiates the query and which resolver should answer it. Do not expose a resolver broadly when only a limited set of clients needs access.

### DNSSEC and change control

DNS Security Extensions add cryptographic validation to DNS data. Enabling DNSSEC for a public zone requires coordination with the parent delegation so validating resolvers can build a trust chain. An incorrect delegation or stale DS record can make names fail validation. Plan the sequence with the registrar or parent-zone operator, verify the published signing state, and test with a validating resolver. Do not switch DNSSEC on as an isolated checkbox change. Google documents a restriction for changing DNSSEC on existing zones with more than 3,000 record sets; assess that condition before selecting a migration path.

### Routing policies and health checks

Cloud DNS routing policies influence answers, not packet routes. Weighted policies distribute responses according to configured weights, while geolocation policies select targets based on the source geography observed by Google. Failover policies can return backup targets when endpoints fail supported health checks. These mechanisms are not instantaneous traffic steering: recursive resolvers and clients can cache answers until TTL expiry. Weighted and geolocation policies cannot be combined in one policy. Policies are also unavailable for some private-zone types, including forwarding and peering zones. Verify the zone type and the health-check support for the endpoint before designing failover.

### Migration discipline

A DNS migration should inventory every record type, TTL, delegation, mail dependency, verification record, and client namespace. Lower TTLs ahead of a planned cutover where operationally appropriate, then wait for the previous TTL to age out before relying on rapid change. Keep the old authoritative service available through the rollback period. Compare answers from authoritative servers and recursive clients. Monitor both successful lookups and application transactions because resolution can succeed while the destination is unhealthy.

For a record change, capture the existing record set and its TTL. Apply one bounded change, query the authoritative service, then query through the same recursive resolver used by clients. Repeat from authorized and unauthorized networks for a private namespace. If only one resolver path returns the expected answer, investigate forwarding order, authorization, and cache state before making another edit.

### GKE integration

GKE workloads can rely on cluster DNS for service discovery, while Cloud DNS manages VPC-level name data. Determine whether the name belongs to a Kubernetes Service, a private zone, or an external authority. Avoid publishing a record in the wrong layer to mask an in-cluster discovery problem. When cluster nodes or pods need private names, verify the VPC and cluster DNS configuration and test from a pod with the same namespace and policy as the application.

A cluster integration change should include a workload-level lookup, a connection test, and a check that names outside the intended suffix still resolve through the expected path. This catches broad forwarding rules and shadowed names before they affect unrelated namespaces.



## How it works in practice

```sh
dig @AUTHORITATIVE_SERVER service.example.net A
dig @CLIENT_RECURSOR service.example.net A
```



### Record-set review in a change window

A record set is the group of records with the same owner name and type. Review the full set before changing one address. Replacing a single A record while leaving an old AAAA record can create different behavior across client stacks. Check CNAME constraints, aliases, and application expectations in the same inventory. Keep record names fully qualified in the ticket to avoid confusion about zone suffixes.

For a public cutover, verify the zone's authoritative name servers and parent delegation. A correct record in an undelegated zone does not change public answers. Query at least two authoritative servers and a recursive resolver. Record response codes and answer sections. For private zones, query from an authorized network and from a network outside the binding. This proves scope rather than merely proving that a record exists.

A migration plan should state which system is authoritative during each stage. If both old and new systems are edited, define how changes are synchronized. Otherwise, a rollback may restore stale data. Assign one operator to approve the final cutover and another to compare the record inventory. Keep emergency edits in the same change record and reconcile them into the source of truth immediately after service is stable.

### Interpreting common failure evidence

An NXDOMAIN response means the queried name does not exist in the answering view; it does not by itself identify why. Confirm the suffix, zone visibility, record owner, delegation, and whether an internal view shadows a public one. A timeout points toward reachability, firewall policy, or resolver health, though it can also reflect a misconfigured target. A correct DNS answer followed by a connection timeout belongs to the IP path or service listener, not record creation.

TTL behavior can make observations differ across clients. Check the answer's TTL and the resolver used by the application. Do not repeatedly edit a record because one recursive cache has not refreshed. Wait for the relevant TTL or query the authoritative service to distinguish publication from cache state. If the change is urgent, use a planned rollback or supported cache flush procedure rather than relying on arbitrary repeated updates.

When routing policy is involved, separate the DNS health signal from application health. Verify that each endpoint's health check tests the intended service and that the endpoint supports the documented health-check model. A policy may shift answers while existing client connections continue to use an earlier address. Monitor new connections and established sessions separately.

## Comparison

| Zone or record decision | Use when | Verify |
|---|---|---|
| Public zone | Internet clients need authoritative answers | Parent delegation and authoritative responses |
| Private zone | Bound VPC networks need internal names | Lookup from an authorized and an unauthorized network |
| Forwarding zone | Another resolver remains authoritative | Target reachability and suffix scope |

:::warning Common pitfalls
- Publishing an internal address in a public zone. Keep internal records in a private view and test public answers.
- Assuming a private zone creates private connectivity. Verify routes and firewall policy separately.
- Changing authoritative records without checking delegation. Query the parent and authoritative servers.
- Ignoring a stale record in another type, such as AAAA. Review the complete name and application behavior.
:::

:::predict A migration ticket shows `api.example.net` returning the new address from one resolver, while a second resolver still returns the old address and its cached TTL has not expired. Should the team immediately roll back the authoritative record?
Not from this evidence alone. Compare authoritative answers, the second resolver cache, and the record TTL first. If the authoritative zone consistently serves the approved new value and only the recursive cache is stale within its TTL, wait for expiry and retest. If authoritative answers differ or the record set is wrong, pause the migration and correct the zone. Capture the query name, resolver, answer, and time so propagation delay is not mistaken for an incorrect zone.
:::

:::exam-lens Exam focus
- Distinguish public and private zone visibility.
- Choose forwarding or peering based on resolver ownership.
- Plan a DNS migration with delegation, TTL, and rollback checks.
:::

## Summary

- Zones define authoritative namespaces and have explicit visibility.
- Forwarding and peering solve different resolver relationships.
- Record inventory and client-side tests expose migration defects.
- DNS answers do not establish network reachability.
