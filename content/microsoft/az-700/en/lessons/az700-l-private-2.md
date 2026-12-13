---
id: az700-l-private-2
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-private-2]
lang: en
title: "Control Azure service access with service endpoints and endpoint policies"
summary: "Use subnet service endpoints to identify trusted virtual network traffic, then constrain supported Azure Storage access with service endpoint policies."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
    title: "Azure virtual network service endpoints overview (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "secure and direct connectivity to Azure services over an optimized route"
      - "secure critical Azure service resources exclusively to your virtual networks"
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
    title: "Virtual network service endpoint policies for Azure Storage (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "Endpoint policies allow you to specify the Azure Storage accounts"
      - "restricts access to all the other storage accounts"
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
    title: "Create and associate service endpoint policies (Microsoft Learn)"
    checked: 2026-12-13
    expect:
      - "enable service endpoint for Azure Storage"
      - "Create a service endpoint policy to allow access only"
review:
  expert: {by: '', date: ''}
  second: {by: '', date: ''}
status: draft
---

## Scenario

A regional analytics team runs batch workers in a subnet and writes reports to Azure Storage. The workers also need to read a shared configuration account. A security review finds that the subnet can reach other Storage accounts in the same region, which creates an avoidable data exfiltration path. The network change must restrict the subnet to the approved accounts without changing the applications to private endpoint addresses.

## What you need to know

### Service endpoints identify a subnet to an Azure service

A service endpoint is enabled for a service on a virtual network subnet. It extends the subnet's identity to that supported Azure service over the Azure backbone. When a workload connects to the service's public endpoint, Azure can associate the traffic with the originating virtual network and subnet. The service resource can then use its network firewall to allow that subnet and deny other network sources.

This changes the network identity used for the service firewall. It does not place a private IP address for the Storage account in the virtual network. The application continues using the normal service hostname and public endpoint address. The traffic stays on Microsoft's network after it leaves the virtual network, but the service endpoint design should not be described as a private endpoint or as an address translation mechanism.

Service endpoints are configured per subnet and service. Enabling an endpoint for Microsoft.Storage does not automatically grant access to every storage account. It makes the subnet identity available for supported network access rules. The storage account firewall still needs a rule that permits the intended virtual network or subnet. A subnet may have multiple service endpoints for different Azure services.

Service endpoint policies add a second, narrower control for Azure Storage. A policy attached to the subnet can specify permitted Storage resource IDs. Without that filter, a service endpoint and a Storage firewall rule scoped to a virtual network can still permit access to Storage accounts beyond the approved list, depending on the account-side network rules. The policy constrains outbound traffic from the subnet to the configured Storage resources. Treat it as an egress boundary, and keep the Storage account firewall aligned with the same approved network design.

### Separate the controls by where they apply

The subnet hosts the endpoint configuration and the service endpoint policy. The destination Storage account has its own network access configuration. These controls answer different questions. The subnet policy says which supported Storage resources traffic from that subnet may reach. The destination firewall says which networks may reach that account. Both sides should permit the intended flow.

Endpoint policies are service specific. The documented policy feature covers Azure Storage. Do not assume that the same policy object filters Key Vault, SQL Database, or arbitrary Internet traffic. For destinations that need private addressing or private DNS behavior, assess Private Link and private endpoints separately. For general subnet traffic, use network security groups, routing, and other appropriate egress controls.

| Control | Applied at | Main decision | Addressing seen by application |
| --- | --- | --- | --- |
| Service endpoint | Subnet and destination service firewall | Is this subnet an allowed network source? | Service public endpoint and hostname |
| Service endpoint policy | Subnet | Which supported Storage resources may this subnet reach? | Service public endpoint and hostname |
| Private endpoint | Virtual network subnet and private link resource | Can clients reach the service through its private endpoint? | Private IP through the endpoint DNS design |
| Network security group | Subnet or network interface | Which IP, protocol, and port flows are allowed? | Does not provide a service-specific resource allowlist |

An endpoint policy is useful when a subnet needs service endpoint connectivity but should not have broad reach to Storage accounts. A private endpoint is a different choice when the design requires a private IP path to a particular service resource. Do not choose based on the word "private" in a requirement alone. Determine whether the requirement is about subnet identity, allowed destination resources, or private addressing.

### Policy definitions and resource scope

A service endpoint policy contains definitions that identify a service and the service resources permitted by the policy. For Storage, the resource entries use Azure resource IDs. This is more precise than an NSG service tag such as a regional Storage tag. A service tag can group a broad set of service addresses; it does not identify a single account. A policy definition can name the approved account resources.

The policy does not replace identity and data authorization. A permitted network path does not grant a managed identity or user access to blobs. Conversely, correct RBAC permissions do not make a blocked network path work. Network reachability and data-plane authorization remain separate checks. Plan for both when troubleshooting an application that receives an authorization or connectivity error.

## How it works in practice

Assume the `analytics` subnet in `vnet-data-east` has two approved Storage accounts: `streporting` and `stconfig`. The change is limited to this subnet. First, record the subnet's current endpoint and policy settings, confirm that both Storage accounts are in the intended environment, and identify any existing application destinations. Changes to network access can interrupt workloads, so schedule a change window and retain the prior configuration for rollback.

Enable the Microsoft.Storage service endpoint on the subnet. In the Azure portal, open the virtual network, choose Subnets, open `analytics`, and select Microsoft.Storage under service endpoints. Save the subnet. Then create a service endpoint policy with a definition for the approved Storage resource IDs. Associate that policy with `analytics`. The exact portal sequence can vary as the interface evolves, so verify the resulting subnet configuration rather than relying only on a successful save notification.

An illustrative Azure CLI sequence is:

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

The policy and its definitions must exist before association. A definition uses a resource ID, not an account display name. One example resource ID is:

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

The identifier above is illustrative. Substitute the actual subscription, resource group, and account values from the deployment. Validate that the policy definition's service is Microsoft.Storage and that each resource ID refers to an approved account. Do not copy a sample identifier into production.

Next, configure each Storage account's network access rules to accept the virtual network or subnet as required by the design. The endpoint policy alone is not the destination firewall rule. Confirm that the workload's managed identity or other approved identity has the necessary data permissions. Test reads from `stconfig` and writes to `streporting`, then test a controlled request to an unapproved account and confirm that the network policy blocks it.

The verification should observe both the expected allow path and the denied path. Check the subnet endpoint and policy association, Storage network configuration, and application logs. If a valid account request fails, investigate DNS resolution, route selection, Storage firewall rules, policy association, and identity authorization as separate layers. Avoid broad temporary allow rules during diagnosis. If one is required by an approved change process, remove it before closing the change.

### Example decision sequence

1. The requirement says a subnet must access a Storage account through the service endpoint path. Enable Microsoft.Storage on that subnet.
2. The requirement names an approved account list. Add those resource IDs to the endpoint policy definition.
3. The Storage account must accept the subnet. Configure the account network rule accordingly.
4. The workload still needs data-plane rights. Assign and verify its Storage data role or other approved authorization.
5. Test an allowed account and an unlisted account from the same subnet.

This sequence keeps the controls explicit. A working connection to one approved account does not prove that the unapproved destination is blocked. A blocked request alone does not prove that the expected account is correctly authorized.

## Common pitfalls

- **Treating a service endpoint as a private endpoint.** The application still connects to the service hostname and public endpoint. Choose Private Link when private endpoint addressing is a requirement.
- **Assuming the endpoint alone locks down the account.** Configure the destination service firewall. The endpoint supplies subnet identity for that control.
- **Using a regional service tag as an account allowlist.** A region tag can represent many service addresses. Use the supported endpoint policy resource definitions for a Storage resource allowlist.
- **Attaching a policy to the wrong subnet.** The policy filters traffic from its associated subnet. Verify the exact virtual network and subnet after deployment.
- **Assuming network permission grants data access.** Network controls and Storage authorization are separate. Check both layers.
- **Applying the Storage policy feature to another service by analogy.** Verify that the service is supported by endpoint policies before designing around the feature.

## Exam focus

- Recognize that a service endpoint associates a subnet identity with supported Azure service traffic.
- Distinguish the endpoint from a private endpoint by the addressing and connection model.
- Select a service endpoint policy when outbound access to Azure Storage must be limited to named resources.
- Identify the subnet association and the destination firewall as distinct configuration points.
- Keep network filtering separate from identity-based data authorization.

## Summary

- A service endpoint extends subnet identity to a supported Azure service over the Azure backbone.
- The service hostname and public endpoint remain in use with a service endpoint.
- A service endpoint policy can restrict subnet egress to specified Azure Storage resources.
- Configure both the subnet side and the Storage account network rules.
- Validate both an allowed destination and an unlisted destination.
- Network access does not replace Storage data authorization.
