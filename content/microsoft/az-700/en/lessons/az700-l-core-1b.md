---
id: az700-l-core-1b
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-1]
lang: en
title: "Plan delegated subnets and public IP resources"
summary: "Match subnet boundaries to Azure service requirements, distinguish shared and dedicated service subnets, and plan public IP prefixes and custom address prefixes."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
    title: "Subnet delegation overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["enables you to designate a specific subnet"]
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
    title: "Public IP address prefixes (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["is a reserved range of public IP addresses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare provider is standardizing subnet plans for a new Azure region. Its platform team wants to place a delegated application service, Private Endpoints, Azure Firewall, and an Application Gateway into one large subnet to simplify address management. The security architect rejects the proposal because service ownership and policy requirements differ, and asks for a revised plan that also supports stable outbound allowlists.
:::

## What you need to know

### The study guide scope for IP addressing

The July 27, 2026 AZ-700 study guide includes network segmentation and address spaces, VNet creation, subnetting for gateways, Private Endpoints, service endpoints, firewalls, Application Gateway, VNet-integrated platform services and Azure Bastion. It also names subnet delegation, shared or dedicated subnets, public IP prefixes, custom IP address prefixes, public IP creation, and association of public IPs to resources. These are related decisions, but each has a different constraint. A subnet is not interchangeable simply because its CIDR range is large enough.

Create an address plan that records each subnet's purpose, owner, prefix, network security group, route table, delegation, and whether it is shared or dedicated. A short design record prevents a later team from consuming addresses that a managed service needs. It also makes review easier when the service footprint changes.

### Delegated subnets

Subnet delegation gives a named Azure service permission to create service-specific resources in a subnet. It is an explicit association between a subnet and a service delegation namespace. Delegation can enable a platform service to apply the network configuration it needs, and it can restrict what other resources may be placed there. The exact supported service operations and restrictions depend on the service. Check the service's current networking documentation before selecting a prefix or adding other resources.

Delegation is not the same as a service endpoint. A service endpoint extends a subnet's identity to a supported Azure service over the Azure backbone and allows network rules to restrict that service to selected VNets. Delegation reserves a subnet relationship for a service that is deployed into the VNet. Private Endpoint creates a private NIC in your VNet for a specific service instance. These mechanisms solve different network placement and access problems.

Some integrated services require a dedicated delegated subnet. Others support a shared subnet or impose particular conditions on sharing. Never infer shareability from the generic ability to place multiple resources in a subnet. Read the service-specific requirements and check whether network policies, route tables, NSGs, or delegation settings are compatible with the intended co-tenants.

### Dedicated subnet boundaries

A dedicated subnet separates resources whose service rules or change ownership differ. Azure Firewall uses a specially named subnet, AzureFirewallSubnet, and an Application Gateway deployment requires a subnet for its instances. Azure Bastion uses AzureBastionSubnet. These service-specific subnet names and minimum sizes must be taken from current service documentation. They are not merely labels for any available range.

A gateway subnet is also distinct from a workload subnet. A virtual network gateway is deployed into the subnet named GatewaySubnet. Do not place unrelated workloads there. Keep capacity for gateway scale and SKU changes, and follow current requirements for network security groups and route tables. Private Endpoints have their own network interface addresses, so their subnet sizing should account for endpoint count and growth. Private Endpoint network policies can be configured at subnet scope, which affects how NSGs and route tables apply.

Shared subnets reduce the number of prefixes and can be appropriate when the Azure services explicitly support sharing and the security model is uniform. Dedicated subnets simplify delegation, route control, troubleshooting, and separation of change authority. They also consume address space and can create an excessive number of tiny ranges. Choose based on documented service constraints and actual policy boundaries rather than a blanket rule.

### Public IP prefixes

A Public IP Prefix is a reserved contiguous range of public addresses in an Azure region. The prefix lets you allocate static Standard public IP resources from a known block. The resources created from the prefix can be assigned to supported Azure resources in the same region and subscription. When an individual public IP from the prefix is deleted, it returns to the reserved range for later reuse. The prefix remains reserved until the prefix resource is deleted.

Prefix sizes are specified as CIDR lengths. Microsoft documentation lists IPv4 sizes /28 (16 addresses), /29 (8), /30 (4), and /31 (2), with corresponding IPv6 sizes. Choose the smallest range that accommodates the known endpoint count plus near-term planned growth. The full prefix size counts against regional public IP quota, even before individual addresses are created. The prefix size cannot be changed after creation, so a change in count may require another prefix and a transition plan.

A prefix helps when several public endpoints must come from a known range, such as a set of virtual machine addresses that a partner must allowlist. It does not allocate public IPs automatically to every resource. Create individual public IP resources from the prefix and associate them with compatible resources. Check SKU, region, availability-zone behavior, resource type, and quota before implementation.

### Custom IP address prefixes

A Custom IP Prefix, commonly called bring your own IP (BYOIP), lets an organization bring a public IPv4 or IPv6 range that it owns into Azure. This is different from an Azure-owned Public IP Prefix. BYOIP has validation and provisioning steps. Microsoft must verify control of the address range before it can be advertised from Azure. Provisioning is not instantaneous, so it belongs in a migration plan with a cutover window and a rollback approach.

A custom prefix can preserve address reputation, existing customer allowlists, or a provider-independent range when workloads move into Azure. Its use does not mean every Azure service accepts an address from that range. Confirm the deployment model and supported resource types. Plan the origin and advertisement state, and avoid moving an address until the external routing and DNS plan is ready.

### Compare subnet and public address choices

| Choice | Main purpose | Design check |
| --- | --- | --- |
| Delegated subnet | Host a supported Azure platform service under its delegation | Service namespace, prefix minimum, sharing and policy limits |
| Dedicated service subnet | Isolate a gateway, firewall, Bastion, or application gateway | Required subnet name, size, route and NSG constraints |
| Shared subnet | Place compatible services under one policy boundary | Explicit support for sharing and clear ownership |
| Azure Public IP Prefix | Reserve a contiguous Azure-owned public range | Quota charged for the entire range and immutable prefix size |
| Custom IP Prefix | Advertise an organization's own public range from Azure | Ownership validation, provisioning state, and service compatibility |

## How it works in practice

The platform team receives an approved /20 for the regional VNet. It reserves separate prefixes for the gateway, firewall, Application Gateway, Azure Bastion, and Private Endpoints. The service owner confirms current sizes and names in Microsoft's service documentation. A managed application service receives a delegated subnet only after its provider namespace and sharing rules are confirmed. The subnet record states which team may change its NSG and route table.

The outbound team has three virtual machines that need stable public addresses for a partner allowlist. It expects two more later. It chooses a /29 Public IP Prefix, which provides eight addresses, after verifying the regional quota and that addresses from a prefix are supported by the selected resource type. The team then creates static public IP resources from the prefix and attaches them to the intended NICs. The prefix's entire eight-address range consumes quota, even if only three individual public IPs exist today.

An Azure CLI prefix creation example is:

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

The command creates the prefix, not the individual VM public IP resources. The operator checks the command's returned provisioning state, then creates the required static public IP resources from the prefix using the documented `public-ip create` parameters supported by the installed Azure CLI version. The operator associates each address with the intended VM NIC only after security review. A prefix is not an egress NAT design by itself, and an instance-level public address may not be the best fit for a service that requires managed outbound SNAT.

For BYOIP, the team does not substitute its existing address range directly into a VNet's private address space. It confirms the public prefix ownership and follows the Custom IP Prefix onboarding process. The team waits for validation and provisioning to complete before advertising the range from Azure. Only then does it deploy compatible public IP resources and schedule external DNS and firewall changes. That avoids a period where an address is withdrawn from one provider but not yet reachable from the other.

:::predict The regional VNet has an approved `/20`; three VMs need stable partner-allowlisted egress, and two more are planned. What should the owner verify before selecting the public IP prefix?

Confirm that a `/29` Public IP Prefix provides eight addresses, verify regional quota and support for prefix-derived addresses on the selected resource type, then reserve the separate delegated and service subnets for their documented purposes. Record which team owns subnet policy changes and associate only the approved outbound resources.
:::

:::warning Common pitfalls
- Treating delegation, service endpoints, and Private Endpoints as synonyms. Map each requirement to the relevant network mechanism.
- Placing unrelated resources in a subnet reserved for a named Azure service. Confirm the service's dedicated-subnet rule before deployment.
- Assuming all services permit subnet sharing. Verify the exact service requirements and the intended policy boundary.
- Sizing a Public IP Prefix for only today's addresses. Prefix size is fixed, and the full size counts toward quota.
- Assuming a Public IP Prefix creates individual public IP resources. Create and associate the individual addresses separately.
- Treating BYOIP as an immediate address move. Complete ownership validation and Azure provisioning before changing external advertisements.
:::

:::exam-lens Exam focus
- Match a service's subnet, delegation, and dedicated or shared requirements to the scenario.
- Distinguish a subnet delegation from a service endpoint and a Private Endpoint.
- Recognize when a contiguous, known public range is useful and account for quota at prefix size.
- Select Azure-owned Public IP Prefix versus Custom IP Prefix based on who owns the public range.
- Identify the need to associate individual public IP resources with supported resources after prefix creation.
:::

## Summary

- The July 2026 objective covers service-specific subnet planning and public IP resource lifecycle.
- Delegation is a service-specific subnet relationship with provider-defined constraints.
- Dedicated subnets can simplify policy and satisfy service requirements; sharing is conditional.
- Azure Public IP Prefix reserves a fixed range and charges its full size against quota.
- Custom IP Prefix brings an owned public range into Azure after validation and provisioning.
- Prefix creation, individual public IP creation, and resource association are separate actions.
