---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: en
title: Publish a service with Azure Private Link service
summary: Build provider-side Private Link service behind Standard Load Balancer, manage
  approvals, and plan the consumer endpoint connection.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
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
A finance platform exposes a reporting API that is consumed by applications in several Azure subscriptions. The service team currently publishes a public endpoint and shares access keys with each consumer. Security wants each consumer to connect through its own virtual network and wants the provider to approve every connection. You are responsible for designing the provider side with Azure Private Link service and explaining the consumer's private endpoint workflow.
:::

## What you need to know

### Consumer and provider roles

Azure Private Link provides private connectivity between a consumer virtual network and a supported service. A private endpoint is a network interface in the consumer's virtual network with a private IP address. It represents the service to clients in that network. The consumer initiates the connection. The provider does not receive a general route into the consumer network, and the connection is one direction from consumer toward service.

For Azure platform services, the consumer selects a supported resource and target subresource when creating the endpoint. For a service owned by your organization or a partner, the provider can publish a Private Link service behind a Standard Load Balancer. Consumers create private endpoints using the service resource ID or alias. This model allows separate consumer networks to reach the provider without peering every consumer VNet or exposing the application as a public service.

A Private Link service is not the same resource as a private endpoint. The provider creates the service and controls connection acceptance. The consumer creates the endpoint and controls its local subnet placement and DNS integration. Keep those responsibilities separate in diagrams and runbooks. The provider must share the alias or resource URI out of band and define who can approve requests. The consumer must confirm the target is genuine before requesting access.

### Build the provider service

The standard provider architecture places the application behind an Azure Standard Load Balancer. The Private Link service references a frontend IP configuration on that load balancer and uses a NAT IP configuration from a provider subnet. Consumer traffic appears to the service from the NAT address pool. The application must therefore treat those source addresses as the Private Link service path, not assume the original client address is visible at the backend.

Plan the NAT subnet capacity and address ownership before creating the service. Microsoft recommends making at least eight NAT IP addresses available in the subnet for a standard deployment. The NAT addresses are not the consumer endpoint addresses. They are used on the provider side for translated traffic. Avoid overlapping or casually reusing them in unrelated designs. If the service is deployed across multiple frontend configurations or has a high connection volume, assess the documented scaling and subnet requirements for the actual topology.

After the service is created, Azure generates a globally unique alias. Share that alias or resource URI with approved consumers. Configure visibility and auto-approval permissions carefully. A service can allow specific subscriptions to see or request it, while approval controls whether a requested connection becomes usable. Manual approval is valuable when each tenant requires review. Auto-approval can reduce operational work for a trusted set of subscriptions, but it should be limited to the intended identities.

The provider can inspect incoming private endpoint connections and approve or reject them. An endpoint in a pending or rejected state cannot carry application traffic. Approval is not equivalent to application authorization. Once connected, the application still needs its own identity checks, tokens, certificates, or other controls. Private network location is not proof that a caller should access financial data.

### Consumer endpoint planning

Before deployment, select the VNet and subnet where the endpoint network interface will live. The endpoint must be in the same region and subscription as its VNet. Check subnet policies and address capacity. Each endpoint consumes a private address from that subnet for its lifecycle. The target service may expose multiple subresources, such as a particular storage service endpoint. Selecting the wrong subresource can produce a valid network interface that does not reach the intended application component.

The consumer provides a resource ID or alias, a target subresource, a connection method, and an optional request message. If the consumer lacks rights to approve the provider-side connection, use the manual approval workflow and include an environment, workload, and contact reference in the message. Check the resulting connection state. Only an approved connection can be used to send traffic.

A private endpoint can be reached from its VNet, appropriately peered VNets, and on-premises environments connected by VPN or ExpressRoute. Network routing and DNS must both work. A private address alone does not ensure the client resolves the service hostname to that address. DNS configuration is covered in the companion lesson, but it belongs in the endpoint design from the start.

### Compare service endpoint and Private Link service patterns

| Design | Provider setup | Consumer setup | Network result |
| --- | --- | --- | --- |
| Azure PaaS private access | Supported Azure resource | Private endpoint to resource and subresource | Private IP interface in consumer VNet |
| Organization's shared service | Standard Load Balancer and Private Link service | Private endpoint using alias or resource ID | Private consumer path to provider service |
| Service endpoint | Service endpoint enabled on subnet and service firewall updated | No endpoint NIC or provider approval | VNet identity reaches service public endpoint over Azure network |
| VNet peering | VNet address spaces and peering policies | Peer relationship in both networks | Network-level reachability between the peered VNets |

Use a Private Link service when a provider needs to expose its own service privately to many consumer VNets with independent connections. Use service endpoints when the requirement is supported Azure service access controlled by subnet identity and does not require a private IP endpoint. Use peering for network-to-network connectivity when broad routed access is intended. These patterns solve different trust and routing problems.

## How it works in practice

The finance provider has `vnet-provider` and an application behind Standard Load Balancer `slb-reporting`. The application listens on the load balancer backend port. The provider creates a Private Link service using the intended load balancer frontend and a dedicated NAT subnet. The team allocates sufficient NAT addresses, confirms they do not overlap provider routes, and configures the service to require manual approval for new tenants.

The service owner copies the generated alias into the consumer onboarding ticket. The consumer engineer verifies the alias through the provider's approved channel, creates a private endpoint in `vnet-finance-app`, selects the documented target subresource, and supplies a request message such as `finance-prod reporting API change 1842`. The provider checks the subscription, requester, and intended environment before approving. Both teams wait for the connection status to become approved and the endpoint to finish provisioning.

The provider validates backend health and application authorization. The consumer validates name resolution and opens the API using its normal service hostname. They do not replace the hostname with a hard-coded IP because that would bypass DNS-based failover and certificate name behavior. The consumer's test must originate from the VNet or a connected network that can route to the private endpoint.

A good acceptance record contains endpoint resource ID, target resource, subresource, private IP, DNS result, approval state, provider NAT range, and a successful authenticated application request. It also contains a negative test showing that an unapproved endpoint cannot connect. The provider monitors connection requests and rejects stale or unrecognized requests. When a consumer is decommissioned, both teams coordinate endpoint removal and connection cleanup.

A simple network sketch is:

```text
Consumer app -> consumer private endpoint IP -> Private Link fabric
             -> provider NAT IP -> Standard Load Balancer -> service instances
```

The arrows show connection direction. They do not mean the provider can initiate a session into the consumer's VNet. If a security reviewer asks for the original consumer source address at the backend, explain the provider-side NAT behavior and use application identity or a separately supported client identity signal for attribution.

:::predict A consumer private endpoint has a private IP and the client resolves the service name to it, but the provider connection state is still Pending. Should the application team troubleshoot the service listener first?
First verify provider-side approval and endpoint provisioning with both owners. Pending approval means the connection is not yet usable, even if the consumer has a network interface and DNS answer. Confirm the request's resource, subscription, and intended environment through the approved channel. After approval, test the authenticated application request and retain the connection state as acceptance evidence.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "Verify provider approval and consumer authorization",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The consumer endpoint has a private IP and DNS resolves to it, but the provider connection is Pending. What should the onboarding owners verify first?",
      "choices": [
        {
          "label": "Confirm the target resource and subscription with the provider, obtain approval, and wait for the connection to become provisioned.",
          "verdict": "best",
          "outcome": "The connection moves through the provider’s intended approval boundary before application testing begins.",
          "explain": "The provider controls service publication and connection acceptance. A consumer network interface and DNS answer do not prove the service connection is usable.",
          "next": "second"
        },
        {
          "label": "Replace the endpoint with a public route so the application can reach the service immediately.",
          "verdict": "avoid",
          "outcome": "The consumer bypasses the intended private service connection while the provider request remains unresolved.",
          "explain": "A pending request is not an approved connection. Confirm the target resource and requester through the approved channel, then wait for provider approval and provisioning."
        }
      ]
    },
    "second": {
      "prompt": "The connection is Approved and the API request reaches the service, which returns an authorization error. What should both teams check next?",
      "choices": [
        {
          "label": "Approve every pending consumer request because private IP connectivity proves the clients are trusted.",
          "verdict": "avoid",
          "outcome": "Unverified consumers may gain a path while the application authorization error remains unresolved.",
          "explain": "Private network location does not establish caller identity or entitlement. Approve only the intended connection and enforce application authorization separately."
        },
        {
          "label": "Review the application’s identity and authorization decision for the request; keep the private endpoint path unchanged.",
          "verdict": "best",
          "outcome": "The teams separate network connectivity from the service’s application access decision.",
          "explain": "Private Link supplies private connectivity, not application authorization. Verify the caller identity and service permissions without broadening network access."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Calling the provider resource a private endpoint. The provider publishes a Private Link service; the consumer creates the private endpoint.
- Using a Basic Load Balancer for the standard Private Link service architecture. The documented service path requires Standard Load Balancer.
- Treating NAT IPs as consumer endpoint addresses. They are provider-side translated source addresses.
- Forgetting that pending approval blocks traffic. Verify connection status on both sides.
- Assuming the provider can initiate connections into consumers. The consumer initiates the one-way connection.
- Using private connectivity as the only authorization control. Enforce application identity and least privilege too.
:::

:::exam-lens Exam focus
- Distinguish provider-side Private Link service from consumer-side private endpoint.
- Identify the Standard Load Balancer and provider NAT subnet in the standard service architecture.
- Use alias or resource ID and the correct target subresource for the consumer connection.
- Interpret pending, approved, rejected, and disconnected connection states.
- Select Private Link service, service endpoint, or VNet peering according to the required scope and trust boundary.
:::

## Summary

- Private Link service lets a provider offer its own service privately to consumer VNets.
- A standard deployment uses Standard Load Balancer and provider-side NAT IP configuration.
- Consumers create private endpoints and initiate connections using a resource ID or alias.
- The provider controls request approval, while the application still controls user authorization.
- Plan address capacity, target subresource, routing, and DNS before production deployment.
