---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: en
title: Deploy and manage Azure Firewall and secure hubs
summary: Select Azure Firewall rule types, deployment shapes and policy scopes, then
  validate routing and management through Firewall Manager.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
A regional insurer is moving a claims application into Azure. Security requires outbound inspection, controlled inbound publishing, and one policy model that can be reviewed centrally. The network team has a hub VNet and several workload spokes, but rules currently live in separate appliances and change tickets are difficult to audit. This lesson selects a supported Azure Firewall design and applies policy through the right scope.
:::

## What you need to know

### Firewall role and traffic paths

Azure Firewall is a managed, stateful network security service. It filters traffic according to configured network, application, and threat intelligence rules. Stateful inspection means the return packets for an allowed connection are tracked as part of that flow. It is not a host firewall, and placing it in a hub does not automatically force every spoke packet through it. Routes must direct the intended traffic to the firewall, and the firewall must have rules that allow the flow.

Separate the requirement into traffic classes before choosing rules. Network rules match address, protocol, and port conditions. Application rules support outbound HTTP, HTTPS, and other supported application protocols by using destinations such as fully qualified domain names. NAT rules translate inbound destinations. These rule types answer different questions. A network rule is appropriate for a fixed private address and port; an application rule is clearer when the requirement names an approved service endpoint. Do not use a broad network allow merely because it is quick to write.

Azure Firewall policies provide a reusable place to manage rule collections and settings. A policy can be associated with a firewall and can inherit from a parent policy, allowing a central baseline and narrower regional policy. Rule collection groups establish an administrative organization and priorities. Within a collection, rule ordering and action determine whether traffic is allowed or denied. Review the effective policy and its inheritance when a local edit seems ineffective. Azure Firewall Manager coordinates policies and deployments across firewalls and secure virtual hubs. The firewall performs inspection; Manager is the management plane for organizing deployments and policies.

### Select the deployment shape

A hub and spoke design usually places a firewall in the hub and directs spoke egress through it with user-defined routes. The hub needs the documented AzureFirewallSubnet, and its address range must meet the deployment requirements for the selected firewall configuration. Keep workload subnets separate from the firewall subnet. A dedicated management subnet may be needed for certain management configurations. Validate current sizing and SKU requirements on the deployment page before approving an address plan.

The SKU selection follows required capabilities and traffic profile. Compare the available features, scale behavior, availability needs, and operational model against the project requirement. Do not assume every firewall feature exists in every SKU or that a feature choice can be changed without deployment consequences. Check Microsoft’s current SKU comparison before production selection. Firewall Manager can also deploy Azure Firewall into an Azure Virtual WAN hub as a secured virtual hub. That architecture is managed through the virtual WAN and Manager workflows, not by treating the virtual hub like a regular VNet subnet.

### Policy scope and operational control

Use a parent policy for controls that must apply consistently, such as approved outbound destinations or threat intelligence settings. Attach a child policy when a region needs additional workload-specific rules. Document the owner of each rule collection group, its priority, and the ticket or service that justifies it. A central policy reduces drift, but it does not replace route review, diagnostics, or change control.

Firewall logs and metrics are important operational evidence. Send diagnostic data to a supported destination such as Log Analytics when investigation and alerting require it. Confirm the diagnostic categories and destination are enabled. A successful deployment alone does not prove that the routing path traverses the firewall or that a denied flow is visible to the operations team.

### Compare common choices

| Requirement | Appropriate control | Reason |
| --- | --- | --- |
| Permit a spoke workload to reach one private service port | Network rule | The destination is an address and transport port |
| Permit egress to named web services | Application rule | The policy can express destination application names |
| Publish a service through translated inbound addressing | NAT rule | The destination address or port is translated |
| Apply a baseline to several managed firewalls | Firewall Policy with Manager | Central policy management supports consistent administration |
| Inspect traffic in a Virtual WAN hub | Secure virtual hub deployment | The firewall is integrated with the Virtual WAN hub architecture |

## How it works in practice

A change ticket asks the claims spoke to reach a vendor API over HTTPS, and requires a central baseline to remain in force. The network team first confirms the spoke route sends default internet traffic to the hub firewall. It then creates or selects a policy, adds a narrowly scoped application rule, associates the policy, and tests the actual path.

The following Azure CLI illustrates creating a policy and a rule collection group. Resource names and command parameters should be checked against the installed Azure CLI module version used in the change environment. The example uses an application rule for a named HTTPS destination rather than opening arbitrary outbound TCP traffic.

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

In the portal or a version-matched deployment template, add an application rule collection to the group with an allow action, a source address of the claims subnet, protocol HTTPS on port 443, and the vendor API FQDN. Associate the resulting policy with the firewall. The example intentionally does not invent the vendor hostname. The ticket owner must provide the exact endpoint, and the application team must confirm whether redirects or secondary endpoints are used.

Work through validation in sequence:

1. Inspect the effective route table on a claims workload interface. Verify that the default route or the more specific required prefix points to the firewall private IP.
2. Confirm the firewall policy is associated with the intended firewall and the rule is in the expected collection group.
3. Check that the source subnet matches the actual workload address and that the destination hostname matches the application request.
4. Review firewall diagnostics for the test window. A logged deny can identify a policy mismatch; an absence of a log may indicate the route bypasses the firewall or diagnostics are not configured.
5. Test application resolution and TLS separately. An allowed firewall flow does not establish that DNS, certificates, or the remote service are healthy.

For a secure Virtual WAN hub, the workflow differs. Create or select the virtual hub, enable the secured hub capability through Firewall Manager, choose the firewall deployment settings, associate a policy, then configure the routing intent or hub routing so the desired traffic classes traverse inspection. Confirm which traffic is routed through the secured hub and which remains local. This prevents a false assumption that attaching a policy alone changes every route.

### Worked firewall evidence review

A route to the firewall is only one part of the proof. Check the effective route from the workload NIC for the exact destination and confirm the next hop points to the intended firewall. Then verify that the firewall is associated with the expected policy and that the rule collection group and priorities are active. A rule can be correct in a draft policy but have no effect if that policy is not associated with the firewall receiving traffic. Confirm the source address and destination FQDN from the application request, including any documented redirect or secondary hostname.

Use a short, controlled test window and compare the workload request time with firewall diagnostics. If a deny appears, record the rule and exact flow before requesting a narrow change. If no event appears, check whether diagnostics cover the relevant categories and whether the route actually traversed the firewall. After any approved change, retest the same hostname and inspect both the network event and application response. An allowed firewall event does not prove that DNS, TLS, or the vendor service succeeded.
:::predict The claims subnet has a route to the hub firewall, but its HTTPS request to a vendor API times out and no deny event appears in the firewall log. What should the change owner check before widening the rule?
Confirm the effective route for the source, firewall policy association, diagnostic settings, and the exact application-rule destination hostname and protocol. An absent deny record may mean traffic bypassed the firewall or diagnostics do not cover the test interval. Compare a timed request with firewall and application logs before changing policy. Do not replace a named-destination requirement with broad outbound TCP access.
:::

:::warning Common pitfalls
- **Treating a firewall deployment as automatic traffic insertion.** Check effective routes and the hub routing configuration for each intended flow.
- **Using a network rule for every web destination.** Prefer an application rule when the policy is about named web services and the protocol is supported.
- **Putting workload resources in the firewall subnet.** Keep the required firewall subnet dedicated and validate address sizing against current deployment guidance.
- **Editing a child policy without checking inheritance.** Inspect the parent and child policy chain and the effective priority before changing a rule.
- **Confusing Manager with the data plane.** Firewall Manager organizes and manages deployments; Azure Firewall evaluates traffic.
- **Assuming successful connectivity proves inspection.** Verify routes and logs. A workload may reach a destination through a bypass path.
:::

:::exam-lens Exam focus
- Map a traffic requirement to a network, application, or NAT rule.
- Select a supported firewall SKU from documented capabilities and deployment needs.
- Distinguish firewall policy from Firewall Manager responsibilities.
- Describe a hub and spoke route path that sends traffic through Azure Firewall.
- Recognize that secure Virtual WAN hubs require the appropriate deployment and routing configuration.
:::

## Summary

- Azure Firewall is a stateful managed network security service.
- Routes determine whether traffic reaches the firewall for inspection.
- Network, application, and NAT rules address different matching and translation needs.
- Firewall Policy stores rules and settings; Firewall Manager coordinates management.
- A secure Virtual WAN hub needs the correct firewall policy and routing configuration.
- Validate effective routes, policy scope, diagnostics, and application behavior separately.
