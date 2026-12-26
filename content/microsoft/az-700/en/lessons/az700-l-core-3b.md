---
id: az700-l-core-3b
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-3]
lang: en
title: "Use Route Server and NAT Gateway for distinct network needs"
summary: "Exchange routes dynamically with supported NVAs and provide managed outbound source translation for selected subnets."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/route-server/overview
    title: "Azure Route Server overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["Azure Route Server is a fully managed Azure service"]
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
    title: "Azure NAT Gateway overview (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["A NAT gateway doesn't permit unsolicited inbound connections from the internet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A media company runs two hub network virtual appliances that exchange routes with Azure workloads. A maintenance window is approaching, and the network team wants to stop maintaining static routes on each appliance. A separate application subnet needs predictable outbound source addresses for a vendor allowlist. You must decide where Azure Route Server fits and whether NAT Gateway solves the second requirement.
:::

## What you need to know

### Azure Route Server exchanges routes

Azure Route Server is a managed service that enables dynamic routing between a virtual network appliance and an Azure virtual network. It uses Border Gateway Protocol (BGP) to exchange routes with supported network virtual appliances. The appliance advertises prefixes to Route Server, and Route Server can advertise Azure virtual network routes to the appliance. This reduces the need to manually maintain route lists on the appliance when connected network prefixes change.

Route Server is a control-plane route exchange service. It does not inspect packets, filter traffic, provide internet egress translation, or replace a firewall. The NVA remains responsible for forwarding and any security policy. A BGP-learned route can influence the route set, but the data plane still requires a valid next hop, appliance forwarding, and compatible subnet route selection.

A common design places Route Server and NVAs in a hub VNet. The appliance peers with Route Server using BGP. The design must account for the appliance vendor's supported BGP configuration and Azure's Route Server deployment requirements. A deployment has a dedicated subnet named AzureRouteServerSubnet with the required address sizing and service constraints. Do not place unrelated workloads in that subnet. Confirm current deployment requirements before allocating the hub range.

Route Server is useful when an NVA must learn Azure VNet routes dynamically or Azure must learn routes advertised by the NVA. It is not automatically needed for every hub-and-spoke design. A small fixed topology may be simpler with UDRs. A dynamic topology with changing prefixes or appliances can benefit from route exchange, provided the NVA supports the required BGP behavior.

### NAT Gateway provides outbound source translation

Azure NAT Gateway is a managed outbound connectivity service for a subnet. It provides source network address translation for outbound flows and uses associated public IP addresses or a public IP prefix as the external source address. This is useful when an external service requires a stable set of source addresses for allowlisting. The subnet association determines which workload traffic uses the NAT Gateway.

NAT Gateway does not accept unsolicited inbound connections. It is not a load balancer, inbound firewall, or substitute for a VPN gateway. It also does not select arbitrary routes through an NVA. Routing and outbound translation are related but separate decisions: a route determines the next hop, while NAT Gateway provides outbound translation for supported traffic from its associated subnet.

A NAT Gateway can use multiple public IP addresses or a prefix to provide outbound SNAT capacity. This makes the external source address set explicit, but the consuming partner must allow every assigned address. If address stability matters, avoid relying on an address that the team may later detach. Document ownership and update partner allowlists before changing the attached public IP resources.

When a subnet has multiple egress mechanisms, determine which one governs the flow. Azure documents NAT Gateway as the preferred outbound method when associated to a subnet. Do not infer the effective path from a diagram alone. Check route tables, subnet associations, firewall requirements, and the destination's observed source address. If policy requires centralized inspection, send traffic through the intended firewall architecture and verify whether NAT Gateway belongs at the workload subnet or another egress point.

### Choose based on the forwarding problem

Route Server addresses dynamic route exchange between Azure and an NVA. NAT Gateway addresses outbound source translation and scalable SNAT. A firewall addresses policy inspection and filtering. A VPN or ExpressRoute gateway provides private connectivity to external networks. These services can coexist, but none should be selected merely because the word network appears in the requirement.

| Requirement | Suitable service or feature | What it does not do |
| --- | --- | --- |
| Exchange routes dynamically with an NVA | Azure Route Server with BGP | Does not inspect packets or translate source addresses |
| Give a subnet predictable outbound public source addresses | NAT Gateway with public IP resources | Does not accept new inbound flows or filter application traffic |
| Inspect and permit or deny traffic | Firewall or configured NVA | Does not automatically advertise every route without routing configuration |
| Reach a site network privately | VPN or ExpressRoute gateway | Does not provide a general outbound SNAT pool for internet access |

## How it works in practice

The media company uses 10.50.0.0/16 for its hub and workload networks. The NVA vendor supports BGP and advertises a branch summary route. Engineers deploy Route Server in the hub's dedicated Route Server subnet, configure the appliance's BGP peer, and verify that the expected Azure and branch prefixes appear on both sides. They then inspect effective routes on a test workload NIC to confirm which next hop is selected for a branch destination.

The outbound application has a different requirement. The vendor accepts traffic only from an approved public source address. The team creates a Standard public IP or public IP prefix, creates a NAT Gateway, associates the address resource, and associates the NAT Gateway with the application subnet. A controlled test from the application confirms the public source address seen by the vendor. The team records the value in its allowlist ticket before moving production workloads.

A CLI workflow can create the NAT Gateway resources. Names and region must match the deployment plan:

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

The engineer validates the resource associations in the portal and tests a real outbound connection. Creating the NAT Gateway does not prove that the correct subnet uses it, that a firewall policy allows the connection, or that a third-party allowlist has been updated. Each is a separate acceptance check.

For Route Server, verify BGP peering state and advertised routes on the NVA. Then inspect Azure's learned routes and the effective routes for a VM in the intended subnet. If the route is present but traffic fails, check NVA forwarding and firewall policy rather than repeatedly changing BGP. If a static UDR overrides the intended learned route, revise the route design deliberately and retest the return direction.

The change record should distinguish control-plane evidence from data-plane evidence. A BGP session in an established state proves a routing adjacency, not application reachability. A NAT Gateway association proves subnet configuration, not that an application connection succeeds. Capture route outputs, appliance logs, and the observed egress address during the change window so a rollback has a clear baseline.

:::predict Two hub NVAs exchange BGP routes with Azure, and a workload subnet needs a stable outbound address for a vendor allowlist. Which services address these separate requirements?

Use Azure Route Server to exchange routes dynamically with the BGP-capable NVAs, then verify learned and effective routes. Use a NAT Gateway with the approved public IP resource for the workload subnet’s outbound source address. Route Server is not a packet-forwarding appliance, and NAT Gateway does not provide inbound connectivity or replace firewall policy.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "Match route exchange and outbound identity to the need",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "The hub NVA supports BGP, and the team wants to stop maintaining static routes on each appliance. What should it evaluate?",
      "choices": [
        {
          "label": "Deploy Azure Route Server in its dedicated subnet, configure the BGP peer, and verify advertised and learned prefixes.",
          "verdict": "best",
          "outcome": "Route exchange can be reviewed from both the appliance and Azure route evidence.",
          "explain": "Route Server exchanges routes; the NVA still forwards packets and applies its own policy.",
          "next": "egress"
        },
        {
          "label": "Use NAT Gateway to distribute the NVA’s BGP routes to Azure workloads.",
          "verdict": "avoid",
          "outcome": "The route-exchange requirement remains unresolved.",
          "explain": "NAT Gateway provides outbound source translation and is not a BGP route-exchange service."
        }
      ]
    },
    "egress": {
      "prompt": "A separate subnet needs a predictable public source address for a vendor allowlist. What configuration should the owner validate?",
      "choices": [
        {
          "label": "Associate a NAT Gateway and its approved Standard public IP or prefix with the application subnet, then confirm the observed egress address.",
          "verdict": "best",
          "outcome": "The vendor can allowlist the source address actually used by the subnet.",
          "explain": "The resource association and a controlled outbound check verify the configured egress identity."
        },
        {
          "label": "Rely on Route Server to make the subnet’s outbound source address stable.",
          "verdict": "avoid",
          "outcome": "The egress address requirement is not met by route exchange alone.",
          "explain": "Route Server exchanges routes; it does not supply NAT source translation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating Route Server as a packet-forwarding appliance. The NVA still forwards traffic and applies its own policy.
- Deploying Route Server without its dedicated subnet requirements checked. Reserve the right address space before the hub is crowded.
- Choosing Route Server for a static, small route set that UDRs can manage clearly. Match the service to route churn and operational ownership.
- Expecting NAT Gateway to provide inbound connectivity. It is for outbound flows and source translation.
- Assuming NAT Gateway replaces a firewall or forces traffic through inspection. Confirm the selected route and policy path separately.
- Updating a partner allowlist with one address when the NAT Gateway can use a set of addresses. Coordinate all attached public addresses.
:::

:::exam-lens Exam focus
- Identify BGP route exchange between an NVA and Azure as the Route Server use case.
- Distinguish dynamic route exchange from packet inspection and forwarding.
- Select NAT Gateway when a subnet needs managed outbound connectivity and known public source addresses.
- Reject NAT Gateway for unsolicited inbound access or firewall filtering.
- Verify route learning, effective routes, subnet association, and the return path as separate checks.
:::

## Summary

- Route Server exchanges routes with supported NVAs using BGP.
- The NVA still forwards packets and enforces its own policy.
- NAT Gateway provides managed outbound source translation for an associated subnet.
- NAT Gateway does not provide inbound access or replace inspection controls.
- Validate control-plane configuration and real traffic behavior independently.
