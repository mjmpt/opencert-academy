---
id: az700-l-core-2b
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-2]
lang: en
title: "Design Azure DNS Private Resolver for hybrid name resolution"
summary: "Use inbound and outbound endpoints, forwarding rulesets, and VNet links to resolve Azure and on-premises namespaces across a hybrid network."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
    title: "Azure DNS Private Resolver overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["Azure DNS Private Resolver is a fully managed, highly available service"]
  - url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
    title: "Create an Azure DNS Private Resolver (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["walks you through the steps to create an Azure DNS Private Resolver"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturer connects its Azure hub to two datacenters over ExpressRoute. The Azure application team uses private DNS zones, while the datacenters host manufacturing and directory zones. Administrators have been maintaining DNS forwarder virtual machines in each region, and a server patch caused intermittent resolution failures. The network team wants managed DNS forwarding with clear paths in both directions.
:::

## What you need to know

### The two directions of hybrid DNS

Hybrid name resolution has two distinct query directions. Azure clients may need to resolve names hosted on premises. On-premises clients may need to resolve names hosted in Azure Private DNS zones. One endpoint does not automatically solve both directions. Azure DNS Private Resolver provides managed endpoints and rulesets so DNS queries can cross the Azure and on-premises boundary without deploying DNS forwarder virtual machines.

An inbound endpoint gives DNS clients outside its virtual network a reachable address to which they can send queries for Azure DNS resolution. On-premises resolvers can forward queries for selected Azure private namespaces to this endpoint. The endpoint lives in a subnet delegated for the resolver service and has an IP address from that subnet. Clients still need network connectivity and firewall rules that permit DNS traffic to the endpoint.

An outbound endpoint provides a source for queries that Azure sends to external DNS servers according to forwarding rules. A DNS forwarding ruleset contains domain-specific rules and target DNS server IP addresses. The ruleset is associated with VNets so their workloads can use the forwarding behavior. This is the path for Azure clients that must resolve corporate zones hosted by on-premises DNS.

### Resolver VNet and endpoint placement

The resolver is associated with a VNet, and its endpoints are deployed into delegated subnets. Plan dedicated subnets for inbound and outbound endpoints according to the current deployment requirements. Do not reuse a subnet that hosts unrelated workloads. Confirm the required delegation, address availability, and subnet constraints in the current Azure DNS Private Resolver documentation before deployment.

The resolver VNet must have a network path to target DNS servers and to the client networks that use its endpoints. This may use VNet peering, VPN, ExpressRoute, or a supported hub design. A ruleset can specify DNS targets, but it does not create routes or firewall permissions. Validate address reachability and UDP and TCP DNS handling along the actual path.

The resolver's inbound endpoint address should be treated as a managed DNS target for clients. Avoid hard-coding it into a large number of individual VM configurations when a central on-premises resolver can forward the relevant zones. Central forwarding keeps client configuration simpler and makes the query path easier to audit.

### Rules and ruleset links

A forwarding rule maps a domain suffix to one or more DNS server IP addresses. For example, a rule for `corp.example` can send queries for names under that suffix to the organization's on-premises DNS servers. The rule is part of a forwarding ruleset associated with an outbound endpoint. The ruleset is then linked to one or more VNets where the forwarding behavior should apply.

Rules are suffix-based. The most specific matching rule should represent the intended namespace path. Avoid overlapping rules that send the same names to different destinations unless the precedence behavior is explicitly understood and tested. Keep a record of the domain, target resolvers, owning team, and linked VNets. If target servers are changed during a datacenter migration, the record makes the impact of a ruleset change visible.

The ruleset link has a scope. A VNet that is not associated with the ruleset does not use it just because it is peered with a linked VNet. Link the ruleset to each VNet whose Azure DNS clients need the configured forwarding behavior, subject to service constraints. Validate from a VM in each linked VNet.

### Connect inbound resolution to private zones

For on-premises clients to resolve Azure private records, their DNS servers forward the relevant suffix to the resolver's inbound endpoint IP. The resolver can then resolve names using Azure DNS, including records in Private DNS zones visible to its VNet according to the zone-link design. The Private DNS zone still needs correct records and appropriate VNet links. The inbound endpoint does not create a private zone or populate missing records.

For Azure clients to resolve on-premises records, associate the forwarding ruleset with the VNet and configure a rule for the corporate suffix that targets reachable on-premises DNS servers. These query paths are complementary. A common pattern uses an inbound endpoint in the hub for on-premises to Azure queries and an outbound endpoint plus ruleset for Azure to on-premises queries.

### Resilience and operations

DNS is often a dependency for application startup, service discovery, and identity. Deploy the resolver with the required endpoint capacity and resilient connectivity. Where there are multiple datacenters, target DNS servers that are reachable through the planned network topology. Avoid creating a single dependency on a resolver address that is reachable only through one failed circuit or one firewall path.

Operational checks should distinguish failure types. If the client cannot reach the endpoint IP, inspect routing and firewall policy. If it reaches the endpoint but receives an unresolved response, inspect the zone link, record, rule suffix, and DNS target. If only one spoke fails, compare its ruleset association and route path with a working spoke. Use `nslookup` or `dig` from representative clients and inspect the server address shown in the output.

Azure DNS Private Resolver is a managed service, but its dependencies remain the network team's responsibility: endpoint subnets, VNet links, route propagation, peerings, connectivity to DNS targets, and target server health. Monitoring should include both query outcomes and the status of the underlying network path.

### Compare forwarding approaches

| Pattern | Query direction | Configuration point | Typical use |
| --- | --- | --- | --- |
| Inbound endpoint | On-premises to Azure DNS | On-premises conditional forwarder targets inbound IP | Resolve Azure private zones from branch or datacenter clients |
| Outbound endpoint and ruleset | Azure to on-premises DNS | Ruleset domain rule targets corporate DNS servers; VNet links ruleset | Resolve directory or datacenter names from Azure workloads |
| DNS forwarder VM | Depends on VM configuration | Operating system and DNS software | Existing custom resolver design or features not met by managed service |

## How it works in practice

The manufacturer deploys a DNS Private Resolver into the hub VNet. It reserves a delegated inbound subnet and a separate delegated outbound subnet after confirming current minimum requirements. The hub already has ExpressRoute routes to two datacenter DNS servers. Network security policy allows DNS from the outbound endpoint to those target servers and from the datacenters to the inbound endpoint.

The team creates an outbound endpoint, then a forwarding ruleset associated with it. It adds a rule for `corp.example` targeting both datacenter DNS server addresses. The ruleset is linked to the application spoke VNet. The VNet link is essential: peering alone would not apply the DNS forwarding rules to the spoke's Azure DNS clients.

A representative Azure CLI workflow uses resource-specific commands. The exact parameter set can vary as the CLI evolves, so operators first consult `az dns-resolver --help` for the installed version and use the documented create commands. A simplified ruleset creation shape is:

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

The team then creates a forwarding rule for the corporate suffix, attaches the ruleset to the spoke VNet, and checks the provisioning states of each resource. Because this service has several linked resources, a successful resolver deployment alone is not proof that the full query path works.

For the reverse path, the on-premises DNS administrator configures a conditional forwarder for the Azure private zone suffix to the inbound endpoint IP. The Azure Private DNS zone is linked to the resolver VNet in accordance with the resolver design. The administrator tests a private record from an on-premises client. The Azure application engineer separately tests a corporate record from a VM in the linked spoke. Both tests verify the returned address and which server answered.

During a controlled change window, the team compares results from a known-good query and a deliberately nonexistent name. The expected negative response helps distinguish a forwarding failure from a missing record. It records latency, target server, and VNet. When the secondary datacenter DNS server is unavailable for a planned test, the team confirms that the resolver can use the other reachable target and that application name lookups continue.

:::predict Regional DNS forwarder VMs have caused intermittent resolution failures, while Azure workloads and two datacenters need private names in both directions. What managed design should the network team validate?

Validate Azure DNS Private Resolver in the hub with separate delegated inbound and outbound subnets, an outbound endpoint and a forwarding ruleset for `corp.example` targeting both datacenter DNS servers. Link the ruleset to the application spoke, and confirm the routes and DNS security rules permit the intended flows. Peering by itself does not apply the forwarding ruleset to the spoke.
:::

:::warning Common pitfalls
- Using an inbound endpoint for Azure-to-on-premises forwarding. Azure clients need an outbound endpoint and a forwarding ruleset.
- Creating an outbound rule without linking its ruleset to the client VNet. A peer relationship is not a ruleset association.
- Forwarding a corporate suffix to an Azure inbound endpoint when the authoritative records exist only on premises. Choose target servers that host the zone.
- Assuming the inbound endpoint creates or exposes every Private DNS record. Zone links and records must still be correct.
- Forgetting routes or firewall rules to DNS target servers. Resolver configuration does not provide network connectivity.
- Testing only from the hub. Validate resolution from every VNet and client population that uses the ruleset.
:::

:::exam-lens Exam focus
- Choose inbound or outbound endpoints based on the direction of the query.
- Trace the relationship among endpoint, forwarding ruleset, rule, VNet association, and DNS target.
- Distinguish ruleset association from VNet peering and private zone linking.
- Diagnose resolution versus reachability failures using the client, endpoint, route, ruleset, and target server.
- Design both Azure-to-on-premises and on-premises-to-Azure query paths when requirements call for bidirectional resolution.
:::

## Summary

- Hybrid DNS requires planning each query direction separately.
- Inbound endpoints receive external client queries for Azure DNS resolution.
- Outbound endpoints and forwarding rules send selected Azure queries to external DNS servers.
- A forwarding ruleset must be associated with every VNet that needs its behavior.
- Private DNS zone links and records remain required for Azure private names.
- Resolver endpoints depend on reachable networks, target DNS servers, and permitted DNS traffic.
