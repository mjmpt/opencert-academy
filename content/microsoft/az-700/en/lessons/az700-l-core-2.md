---
id: az700-l-core-2
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-2]
lang: en
title: "Configure VNet name resolution and DNS zones"
summary: "Choose Azure-provided or custom DNS for a VNet, configure name resolution behavior, and use public and private DNS zones for the right namespace."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
    title: "Azure Virtual Network name resolution (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["Azure virtual networks support multiple name resolution methods"]
  - url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
    title: "Azure Private DNS overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["Azure Private DNS manages and resolves domain names in the virtual network"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail organization moves a web tier and a database into a new spoke VNet. The web servers can resolve public websites but cannot resolve the database's private name, while branch users still depend on an on-premises DNS server for internal names. You need a name-resolution design that works inside Azure and across the hybrid boundary.
:::

## What you need to know

### DNS is a separate dependency from IP reachability

A successful route does not guarantee that an application can find its destination. Name resolution translates a name such as `orders-db.internal.example` into an address. A client can have network connectivity and still fail because it asks the wrong resolver, has no zone link, or receives a record for the wrong endpoint.

By default, Azure virtual machines use Azure-provided DNS for name resolution. Azure-provided DNS can resolve hostnames within a VNet and public names. The Azure platform resolver uses the special address 168.63.129.16. That address is a platform virtual IP, not a normal VM address to place in a subnet. Azure-provided name resolution is convenient for basic VNet scenarios, but it does not automatically make arbitrary on-premises private zones visible to Azure workloads.

A VNet can use Azure-provided DNS or custom DNS server IP addresses. The DNS server configuration applies to VMs in the VNet. When the VNet DNS setting changes, existing VMs may need DHCP lease renewal or restart before they use the new resolver configuration. New VMs receive the setting during network configuration. Plan the setting change as a client-impacting update, not merely a portal property edit.

### Choose Azure-provided or custom DNS

Use Azure-provided DNS when workloads need simple VNet host resolution and public name resolution, and there is no requirement to query a central corporate DNS platform. Use custom DNS when the organization needs specific conditional forwarding, integrated directory namespaces, filtering, or a centralized resolver policy. A custom resolver may be a DNS server VM, an on-premises server reachable through connectivity, or Azure DNS Private Resolver.

When a VNet uses custom DNS servers, those servers must be reachable and configured to resolve every required namespace. A server that only knows corporate zones can break public lookups unless it forwards unknown zones to an appropriate recursive resolver. Similarly, a resolver that knows public names but not private Azure zones leaves applications unable to find private service addresses. Document the query path for each namespace.

### Public DNS zones

Azure DNS public zones host authoritative records that are published to the public DNS system. Creating a public zone in Azure does not by itself delegate a domain to Azure. The domain registrar or parent DNS zone must point its name server records to the name servers assigned to the Azure DNS zone. Until that delegation exists, external resolvers may continue querying the previous authoritative provider.

A public record should point clients to the intended public endpoint. For a service with a stable public frontend, an A or AAAA record can reference an address. An alias record set can reference supported Azure resources and can avoid a hard-coded address in supported cases. DNS records do not create the target resource or grant network access. The endpoint must exist, accept the traffic, and use a certificate that matches the requested hostname where TLS is used.

### Private DNS zones and VNet links

Azure Private DNS zones provide name resolution within linked virtual networks without exposing those records to the public DNS hierarchy. A private zone is useful for service discovery among private workloads and for mapping a private service name to a private endpoint address. A private zone must be linked to a VNet before VMs in that VNet can resolve records from it through Azure-provided DNS.

A private DNS zone can be linked to multiple VNets, including VNets in different subscriptions when permissions and configuration allow. The VNet link establishes the resolution scope. It does not peer VNets, create routes, or authorize application connections. A VM can resolve a private name but still fail to reach the address if there is no network path or firewall permission.

Auto-registration is a property of a private zone link that allows supported VM records to be registered automatically. It is not a general registration mechanism for every Azure resource. A private zone used for Private Endpoint DNS has its own integration pattern; do not enable auto-registration just because a zone is private. Follow the service's documented zone names and link patterns to avoid conflicting records.

### Understand the resolution path

For an Azure VM using Azure-provided DNS, a query for a private zone name is answered when the relevant zone is linked to the VNet and the record exists. If the VNet uses custom DNS, clients send the query to that server instead. The custom server then needs a forwarding or hosting path to resolve the Azure private namespace. Linking the private zone does not automatically redirect queries from an arbitrary custom DNS server.

A DNS architecture often needs more than one namespace: public records for customers, private records for internal service endpoints, and corporate records managed on premises. Decide which resolver is authoritative for each zone and which resolver forwards to another. Avoid creating the same private zone independently in several places with inconsistent records. Conflicting authoritative copies lead to different answers based on the client path.

### Compare zone types and resolver choices

| Option | Visibility and role | Common fit |
| --- | --- | --- |
| Azure-provided DNS | Azure platform resolver for VNet and public name queries | Basic Azure workloads without custom policy |
| Custom DNS server | Resolver chosen by the organization and configured on the VNet | Corporate zones, conditional forwarding, or centralized controls |
| Azure DNS public zone | Authoritative public records after delegation is configured | Internet-facing domain records |
| Azure Private DNS zone | Private records visible through linked VNets | Internal names and private endpoint records |
| DNS Private Resolver | Managed inbound and outbound DNS forwarding endpoints | Hybrid resolution without operating DNS VMs |

## How it works in practice

The retail team chooses a private zone named `internal.example` for workload records and links it to the application VNet. Azure-provided DNS remains configured for the VNet. The team creates an A record for `orders-db.internal.example` pointing at the database's private address, then validates it from a VM in the linked VNet. It separately confirms a route and network security rule permit the application to connect to that address.

A VNet link can be created with Azure CLI. The example assumes both resources already exist and that the operator has permission to link the VNet to the zone.

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

The `registration-enabled` choice is deliberate. The zone is used for application records and private endpoint records, not automatic VM hostname registration. The DNS administrator then creates or manages the required record sets using the documented zone workflow. A test from an Azure VM uses `nslookup orders-db.internal.example` and checks both the returned record and the resolver that answered.

For branch users, the organization cannot assume that linking a private zone to the Azure VNet changes on-premises DNS behavior. The design must provide a forwarding path, which the next lesson covers with Azure DNS Private Resolver. During rollout, test from each client class: an Azure VM using Azure-provided DNS, a VM using the current custom DNS setting, and an on-premises workstation. A successful lookup from one client does not prove that the other query paths are configured.

For a public customer domain, the team hosts the public zone in Azure DNS only after coordinating the authoritative name server delegation. It verifies the public record from an external resolver and checks that the target endpoint and TLS certificate are ready. Private and public records can use related names, but the team treats their authoritative zones and client visibility as separate design decisions.

:::predict The web tier resolves public names, but a VM in the new spoke cannot resolve `orders-db.internal.example`; the database has private address `10.22.4.10`. What should the DNS owner verify first?

Confirm that the private DNS zone `internal.example` contains the intended A record and is linked to the application VNet. Resolve the name from a VM in that linked VNet, then check routing and network security separately if the returned private address is not reachable. Public name resolution does not establish that the private zone record or VNet link exists.
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "Separate private name resolution from reachability",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "Public names resolve from the spoke, but `orders-db.internal.example` does not. Which DNS check is the best first step?",
      "choices": [
        {
          "label": "Verify the A record in `internal.example`, confirm the zone is linked to the application VNet, and test resolution there.",
          "verdict": "best",
          "outcome": "The result shows whether the VM can receive the intended private database address.",
          "explain": "A private zone record is visible to a VNet through the appropriate link; public DNS success does not prove that private configuration exists.",
          "next": "path"
        },
        {
          "label": "Replace the VNet DNS design with a public record for the private database.",
          "verdict": "avoid",
          "outcome": "The change would expose the wrong name-resolution design and would not establish private-zone visibility.",
          "explain": "The scenario requires private name resolution for a private database address."
        }
      ]
    },
    "path": {
      "prompt": "The linked VM now resolves the name to `10.22.4.10`, but the application connection still fails. What evidence should the team check next?",
      "choices": [
        {
          "label": "Add another copy of the same A record before checking the network path.",
          "verdict": "avoid",
          "outcome": "The duplicate record does not address the failed connection to the resolved address.",
          "explain": "Once the expected address resolves, the remaining question is network reachability, not duplicate DNS data."
        },
        {
          "label": "Review the effective route and applicable network security rule for the application-to-database flow.",
          "verdict": "best",
          "outcome": "The team can distinguish a DNS success from a separate connectivity failure.",
          "explain": "A correct private answer does not prove a permitted route or TCP connection."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming DNS configuration creates routes. Resolution returns an address; routing and firewall rules still control whether the client can reach it.
- Changing a VNet's DNS server setting and expecting every running VM to change immediately. Plan for DHCP refresh or VM restart as applicable.
- Linking a private DNS zone and expecting a custom DNS server to query it automatically. Configure a forwarding path for clients that use custom resolvers.
- Creating a public zone without updating parent or registrar delegation. The zone is not authoritative to the internet until delegated.
- Enabling private zone auto-registration for a use case that needs explicit service records. Use the registration behavior required by the zone's purpose.
- Assuming Azure-provided DNS resolves every corporate private namespace. Provide a custom or managed forwarding design for those zones.
:::

:::exam-lens Exam focus
- Choose Azure-provided DNS or custom DNS based on name sources and policy requirements.
- Distinguish public authoritative zones from private zones linked to VNets.
- Identify what a VNet link does and what it does not do.
- Select auto-registration only for supported VM registration scenarios.
- Trace the resolver path when Azure and on-premises clients need the same private names.
:::

## Summary

- Name resolution is an independent dependency from network routing.
- Azure-provided DNS is the default VNet resolver; custom DNS requires a complete query path.
- Public DNS zones need domain delegation to become authoritative externally.
- Private DNS zones resolve through linked VNets and remain separate from public DNS.
- Zone links do not create connectivity, and they do not reconfigure arbitrary custom DNS servers.
- Test resolution from each client path after any DNS change.
