---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: en
title: Integrate private endpoints with DNS and hybrid networks
summary: Plan private DNS, resolver forwarding, routes, and on-premises access to
  private endpoints while preserving service hostnames.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
A manufacturer has a private endpoint for an Azure Storage account in its production VNet. An on-premises build system reaches Azure over ExpressRoute private peering, but the storage hostname still resolves to a public address from the build network. The security team blocks public access, so builds fail despite working VNet connectivity. You must correct DNS resolution and verify the full on-premises path without changing application connection strings.
:::

## What you need to know

### Private endpoint connectivity has two planes

The endpoint creates a private IP interface in a subnet and connects it to a supported Azure service or Private Link service. The network path carries packets to that address. DNS tells the client which address to use for the service hostname. Both must be correct. A client can have a valid route to the private IP and still fail because it resolves the public service address. Conversely, DNS can return the private address while a missing route or blocked network path prevents connection.

For many Azure services, applications continue using the same public service FQDN. Public DNS returns a CNAME chain, and a private DNS zone overrides resolution inside linked virtual networks so the chain resolves to the private endpoint address. This preserves application connection strings and TLS hostname validation. Do not replace a service hostname with an IP in application configuration. The service certificate is issued for the hostname, not the private address.

The private DNS zone must use the service-specific zone name documented by Microsoft. A zone group on the private endpoint can keep the endpoint and DNS record association aligned. Linking the zone to a VNet enables clients using that VNet's Azure DNS resolution to receive the private record. The endpoint NIC contains the FQDN and private address details needed to check the record. A hosts-file entry is useful for a narrow test, but it is not a production DNS design.

### Plan DNS for hybrid clients

On-premises clients do not automatically query an Azure private DNS zone. The DNS query must reach a resolver path that can answer from the linked Azure zone. One approach uses Azure DNS Private Resolver with an inbound endpoint in a VNet reachable over VPN or ExpressRoute. On-premises DNS conditionally forwards the service's private DNS suffix to the resolver's inbound IP. Another supported design uses DNS servers in Azure that can resolve the private zone. The architecture must include both the query path and the data path.

Keep forwarding specific. A conditional forwarder for the service's private-link zone should target the Azure resolver that can see the linked zone. Do not forward every public DNS query into an isolated resolver unless the DNS architecture explicitly supports recursion and public resolution. Avoid replacing a public zone that is still needed for other endpoints without a plan for forwarding those records. A broad override can make unrelated clients unable to resolve the service correctly.

DNS resolution and authorization are independent. A public lookup may reveal a CNAME into a private-link namespace, but it does not reveal the private endpoint address or grant service access. The service can reject a connection because public network access is disabled, a firewall excludes the caller, a private endpoint is unapproved, or the application identity lacks permission. Diagnose the layer that failed rather than treating DNS as an access control.

### On-premises network path

For hybrid access, the client network needs a route to the private endpoint IP through the connected Azure VNet. VPN or ExpressRoute provides the transport, while route advertisement, user-defined routes, and firewall policy determine reachability. Peered VNets may provide transit only when the design supports it; peering does not automatically provide arbitrary transit through another VNet. Confirm the effective route from the client network and confirm security policy permits the destination and service port.

A private endpoint uses an IP from its VNet subnet. Plan for the address range to be reachable and nonoverlapping with on-premises networks. If multiple endpoints exist, keep their addresses in the advertised VNet prefix and ensure routing does not send the destination to a different site. A connection test from an Azure VM in the same VNet is not sufficient proof that an on-premises client has the same route or DNS answer.

Private endpoint policies and network security controls must be understood for the target subnet and service. The endpoint provides private connectivity, but the service's network access settings and endpoint connection approval still matter. A disabled public endpoint can be consistent with successful private access once the private endpoint, DNS, route, and application authorization are correct.

### Troubleshoot in layers

Start with the exact service FQDN used by the application. Query it from the affected on-premises host and record the full CNAME chain and final address. Compare that answer with the private endpoint NIC address. If it returns a public address, inspect conditional forwarding, resolver reachability, private zone link state, and the zone group record. Do not begin by adding a static host entry that conceals the underlying resolver problem.

If the name resolves privately, test route and transport. Confirm the on-premises routing table includes the private endpoint subnet through the Azure connection. Check firewalls and NSGs where applicable. Then test the target service port and review endpoint connection state. Finally test authentication and service authorization using the normal hostname. This sequence separates DNS, routing, endpoint approval, service network policy, and identity failures.

| Symptom | Likely layer | First check |
| --- | --- | --- |
| Host resolves to public IP | DNS forwarding or zone link | Query from the affected client and inspect conditional forwarder |
| Host resolves to private IP, timeout | Route or network filtering | Effective route, VPN or ExpressRoute path, and firewall policy |
| TCP connects but service returns denial | Endpoint approval, service policy, or identity | Connection state, service firewall, and application permissions |
| TLS name mismatch | Application used IP or wrong hostname | Restore service FQDN and verify certificate name |
| Azure VM works but on-premises fails | Hybrid DNS or routing | Compare resolver answer and route from on-premises |

## How it works in practice

The build system connects to `stbuild01.blob.core.windows.net`. The private endpoint is in subnet `snet-private` in `vnet-prod`. The endpoint has a private address in `10.50.8.0/24`. The service-specific private DNS zone is linked to `vnet-prod`, and the endpoint's DNS zone group creates the expected record. The Azure VM in that VNet resolves the storage hostname to the private endpoint address.

The DNS team deploys an Azure DNS Private Resolver inbound endpoint in a reachable resolver subnet. The team records its private IP and confirms it is reachable from on-premises over ExpressRoute private peering. On-premises DNS adds a conditional forwarder for the relevant private-link suffix to that inbound endpoint. The team does not forward all Internet names to it. After replication, the build host queries its configured DNS server and confirms the result is the endpoint's private IP.

The network team checks that the private endpoint subnet prefix is advertised or otherwise routed to the datacenter and does not overlap another on-premises range. The firewall permits the build subnet to reach the storage service on its documented protocol and port. The private endpoint connection is approved, and the storage account network policy is configured for the intended private access. The build tool continues using the original storage hostname, preserving TLS validation.

The validation captures each stage:

```text
nslookup stbuild01.blob.core.windows.net
# Confirm the final answer is the private endpoint address.

tracert 10.50.8.12
# Confirm the path enters the expected Azure private route.

curl -I https://stbuild01.blob.core.windows.net/
# Confirm the service responds through the hostname and policy.
```

The commands are diagnostic examples. The storage API may return an authorization response for an unauthenticated request even when DNS and transport work. That response is different from a timeout or name resolution error. Record resolver, returned address, TCP result, endpoint approval, and application identity result in the change ticket. If DNS is correct but the route fails, involve the network path owner. If transport works but the service denies access, check service firewall, endpoint connection state, and identity permissions.

:::predict A hybrid client can route to the private endpoint subnet, but `nslookup` for the storage service still returns a public address from the on-premises resolver. What should the network team verify next?
Trace the DNS path from the on-premises client through its configured resolver and forwarding rules to the Azure private DNS data. Confirm the private zone records and resolver links are visible to that client, then compare the answer with a query from the connected VNet. A route to the private endpoint does not force the service hostname to resolve privately. Do not hard-code the endpoint IP instead of using the supported name-resolution design.
:::

:::warning Common pitfalls
- Assuming a VNet private DNS zone is visible to on-premises DNS automatically. Configure a reachable resolver and conditional forwarding.
- Hard-coding the private IP in an application. Keep the service hostname for TLS and service routing.
- Treating a public CNAME as proof that traffic uses the public service path. Follow the complete resolution chain and inspect the final answer.
- Treating successful DNS as authorization. Check endpoint approval, service network policy, and identity separately.
- Testing only from an Azure VM. Repeat DNS and route tests from the actual on-premises client network.
- Replacing an active public DNS zone with a private zone without accounting for other records and clients.
:::

:::exam-lens Exam focus
- Plan private DNS zone links and zone groups for endpoint name resolution.
- Connect on-premises DNS to Azure private zones through a supported resolver and conditional forwarding.
- Trace the route from the hybrid client to the private endpoint address over VPN or ExpressRoute.
- Distinguish DNS failure, route failure, endpoint approval, service firewall, and identity denial.
- Preserve the service FQDN so TLS and application connection behavior remain valid.
:::

## Summary

- A private endpoint needs both a private network route and a correct DNS answer.
- Private DNS zones provide the private address while clients retain the normal service FQDN.
- On-premises clients need DNS forwarding to an Azure resolver that can see the linked zone.
- VPN or ExpressRoute, routes, and firewall policy carry the traffic to the endpoint subnet.
- Name resolution does not approve the endpoint or authorize data access.
