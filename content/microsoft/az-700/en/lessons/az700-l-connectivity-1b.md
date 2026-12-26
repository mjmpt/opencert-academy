---
id: az700-l-connectivity-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: en
title: Troubleshoot site-to-site VPN routes and policies
summary: Isolate site-to-site tunnel negotiation, IPsec policy, routing, return-path
  and Azure Extended Network design issues.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create and configure an IPsec/Internet Key Exchange (IKE) policy
  - Diagnose and resolve virtual network gateway connectivity issues
  - Implement Azure Extended Network Design, implement, and manage
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: VPN Gateway configuration settings (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - The gateway VMs contain routing tables and run specific gateway services
  - Route-based VPN gateways are built on a different platform
  - The gateway type determines how the virtual network gateway is used
- url: https://learn.microsoft.com/en-us/windows-server/manage/windows-admin-center/azure/azure-extended-network
  title: Extend your on-premises subnets into Azure using extended network for Azure
    (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - stretch an on-premises subnet into Azure
  - keep their original on-premises private IP addresses
  - a bidirectional VXLAN tunnel between two Windows Server 2019 VMs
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
A manufacturer has a stable Azure VPN tunnel, but users report that one subnet cannot reach a new application in the datacenter. A packet capture shows traffic entering the tunnel with no response. The network team also plans a firewall replacement and must preserve service during the change. You are responsible for isolating the failure by layer, confirming the IPsec policy, and making the failover plan measurable.
:::

## What you need to know

### Verify the tunnel as a sequence of states

A VPN connection has several independent conditions. The gateway must be provisioned, the peer endpoint must be reachable, IKE negotiation must complete, IPsec security associations must be installed, and traffic must match the negotiated selectors or routes. A control-plane status alone does not prove that the workload path is healthy. Record the status and the time of each test so that a transient negotiation failure is distinguishable from a persistent route defect.

Start with the Azure connection status and diagnostic events. Check the customer device for corresponding IKE and IPsec security association state. If the Azure side reports disconnected, compare peer addresses, shared keys, IKE version, proposals, and pre-shared key rotation dates. If it reports connected, check routes and packet counters before changing cryptography. Verify that the customer device's public address has not changed and that intervening firewalls permit the required IPsec traffic.

For data-plane checks, test a known destination from a known source and record source address, destination address, protocol, and time. Inspect the VM's effective routes to confirm the datacenter prefix selects the virtual network gateway. Inspect the remote device route table to confirm the Azure prefix selects the VPN. Then inspect NSGs, Azure Firewall, customer firewall rules, and the destination host firewall. Return traffic must follow a valid route; asymmetric routing can break stateful inspection even when the forward path is correct.

### Match IPsec and IKE parameters

Internet Key Exchange (IKE) negotiates the secure association used by IPsec. Both peers need compatible settings for the IKE version, encryption and integrity algorithms, Diffie-Hellman group, and lifetime values. The exact supported values depend on gateway SKU and configuration. Use Azure's current supported policy table and the customer device's vendor instructions. Do not copy a cryptographic policy from an unrelated tunnel and assume it is supported.

A custom IPsec/IKE policy is useful when a partner requires a defined set of algorithms or timers. It must be applied consistently to the Azure connection and customer device. A mismatch can prevent negotiation entirely. If a custom policy is not needed, the default policy reduces configuration drift. When a policy changes, coordinate both ends and capture a rollback configuration before applying it.

Policy-based traffic selectors are another source of confusion. The selectors define local and remote address ranges protected by the tunnel. A route-based gateway generally derives traffic handling from routes, while a policy-based design uses explicit selector pairs. If only a subset of prefixes fails, compare selectors and advertised or configured routes with the actual address plan. If all traffic fails at negotiation, investigate IKE and peer reachability first.

### Troubleshoot routes and prefixes

A stale local network gateway prefix can direct Azure traffic incorrectly. Compare it with the customer routing table and the formally approved site prefix list. Check for overlap with Azure VNet ranges, peered networks, and other VPN sites. On the Azure VM, inspect effective routes rather than only the subnet route table resource. A more specific route or a route learned through BGP may take precedence over a broad expected route.

If BGP is used, inspect peer state, advertised prefixes, and the selected routes on both ends. BGP being established does not ensure the right networks are advertised. Check whether a customer device filters Azure prefixes or whether a route is withdrawn during failover. If BGP is not used, update the local network gateway and customer routes through change control. Validate both directions after every change.

### Plan Azure Extended Network as a defined extension

Azure Extended Network is an objective subskill in the study guide, but it is a distinct solution with prerequisites and supported deployment patterns. Do not treat it as a generic feature of every VPN connection or use it to excuse unplanned overlapping address space. Consult the current Azure Extended Network documentation for supported scenarios, components, and operational limits before proposing it. State the actual requirement it addresses, such as extending an existing network design, then validate whether it is supported for the organization’s topology and change plan.

Document ownership boundaries. The Azure VPN gateway and customer VPN endpoint still require independent monitoring. The Microsoft Learn design describes extending an on-premises subnet into Azure so selected virtual machines can retain their original private addresses during migration. It uses a pair of Windows Server virtual appliances, one on-premises and one in Azure, connected through a bidirectional VXLAN tunnel. Each extended subnet needs its own appliance pair. Microsoft documents a limit of up to 250 IP addresses and about 700 Mbps aggregate throughput, with actual throughput varying by appliance CPU. The same Learn page states that the Windows Admin Center extension is not currently available from the extension feed in version 2410. Check the current extension availability before planning a deployment, and treat the solution as a constrained migration bridge rather than a general network design. Verify how routes, name resolution, and failure recovery behave in the selected architecture. Build a test for planned maintenance and for loss of the remote endpoint. A design label does not replace a tested path diagram.

## How it works in practice

A warehouse subnet `10.51.12.0/24` cannot reach datacenter service `10.20.44.18`. The VPN status is connected. The engineer first captures the VM effective route for `10.20.44.18`; it points to the virtual network gateway. The remote administrator confirms that `10.51.0.0/16` is absent from the datacenter route table. The repair is to advertise or add the Azure prefix on the customer device, then verify the return path. No IKE policy change is necessary.

For an intermittent second issue, both peers show repeated IKE negotiation failures after a firewall change. The change record shows the remote public endpoint was updated, but the local network gateway still contains the old address. Update that endpoint through an approved change, confirm reachability, and compare the IKE policy values on each side. Capture connection status and data-plane tests after negotiation succeeds.

A practical test record can be kept as structured text during a maintenance window:

```text
Test: warehouse-to-inventory
Source: 10.51.12.25
Destination: 10.20.44.18:443
Azure effective route: Virtual network gateway
Customer route to 10.51.0.0/16: VPN interface
IKE/IPsec state: established
Application result: TCP handshake succeeds
Return path: symmetric through VPN
```

This record turns “VPN is up” into a testable statement. If the service fails later, compare the effective route, peer state, and packet counters with this baseline. Avoid including secrets or full packet payloads in the ticket. A packet capture should be limited to the required metadata and protected according to the organization's data handling rules.

For a firewall replacement, configure the new device in parallel where the design allows, validate its public endpoint and matching IPsec policy, and coordinate tunnel changes with the Azure configuration. If the new device changes its public IP or supported proposals, update the Azure local network gateway or connection policy during the window. Keep the prior configuration available until inbound and outbound application tests pass. Confirm monitoring alerts fire when the primary path is deliberately disabled in a controlled test.

### Compare symptom and likely layer

| Symptom | First evidence to collect | Likely area |
| --- | --- | --- |
| Connection disconnected | Peer reachability and IKE logs | Endpoint, key, or IKE negotiation |
| Connected, no subnet works | Effective routes and both route tables | Prefix or return path |
| One prefix fails | Selectors, BGP advertisements, specific routes | Prefix filtering or stale configuration |
| One application port fails | NSG, firewall, and host rules | Security policy or service listener |
| Traffic fails during failover | Both tunnel states and route convergence | Redundancy configuration or remote edge |

:::predict The tunnel is up and traffic enters it, but a new datacenter subnet receives no response; a firewall replacement is also scheduled. What should the engineer inspect and prove?
Check the advertised and learned prefixes, effective routes, and return path for the new subnet, then confirm matching IKE/IPsec settings and firewall policy. Record baseline reachability and test both tunnel paths during the replacement so failover is measured rather than assumed.
:::
```oca-lab
{
  "id": "az700-connectivity-1b-route-failover",
  "type": "branch",
  "title": "Trace the missing datacenter subnet and rehearse firewall maintenance",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "The VPN is established and packets enter it, but the new datacenter subnet does not respond. What should the engineer verify first?",
      "choices": [
        {
          "label": "Compare the new prefix in Azure learned routes and the datacenter return advertisement, then inspect effective routes.",
          "verdict": "best",
          "outcome": "The investigation tests whether both directions have a valid route for this specific subnet.",
          "explain": "A tunnel being up proves control-plane connectivity, not that every new prefix is advertised or has a return path. Check route evidence at both ends.",
          "next": "maintenance"
        },
        {
          "label": "Rebuild the VPN gateway immediately because the tunnel is already established.",
          "verdict": "avoid",
          "outcome": "A broad gateway change risks interrupting a working tunnel without identifying the missing subnet path.",
          "explain": "The symptom is specific to one prefix while the tunnel is active. Trace advertisements and effective routes before replacing a gateway."
        }
      ]
    },
    "maintenance": {
      "prompt": "The route works after correction, and one edge firewall will be replaced. What should the change record require?",
      "choices": [
        {
          "label": "Assume the alternate tunnel is healthy because it appears in the configuration, then close the change.",
          "verdict": "avoid",
          "outcome": "The plan has no observed evidence that traffic moves successfully while the primary edge is unavailable.",
          "explain": "Presence in configuration does not demonstrate route convergence or application reachability. Measure the path during the planned maintenance."
        },
        {
          "label": "Record baseline reachability and test the alternate tunnel, return routes, and application path during the approved maintenance window.",
          "verdict": "best",
          "outcome": "The team verifies real failover behavior and can restore the service if the alternate path is incomplete.",
          "explain": "A configured second path is not proof of working failover. Test both direction routes and the application through the surviving edge under controlled change conditions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating connected status as proof of application reachability.** Verify a real source, destination, port, and reverse path.
- **Changing encryption settings before checking routes.** First determine whether IKE is established and whether the correct route is selected.
- **Updating only the Azure side.** Peer endpoints, policy parameters, and routes must agree across both administrators' change plans.
- **Ignoring return routes.** Stateful firewalls can drop asymmetric traffic even if the request reaches the remote network.
- **Assuming Azure Extended Network is a universal overlap workaround.** Confirm the exact supported scenario and design boundaries in current Learn documentation.
- **Failing to test standby paths.** A redundant diagram is not evidence that failover, route convergence, and application recovery work.
:::

:::exam-lens Exam focus
- Work from tunnel negotiation to route selection, security filtering, and application response.
- Recognize when an IPsec/IKE policy mismatch is plausible and when route evidence points elsewhere.
- Distinguish stale prefixes, selector problems, and return-path failures.
- Treat Azure Extended Network as a specifically scoped subskill that requires its own current documentation check.
- Select diagnostics that discriminate between control-plane connection state and actual data-plane health.
:::

## Summary

- S2S troubleshooting separates peer reachability, IKE/IPsec negotiation, routing, filtering, and application health.
- A connected tunnel can still fail because of route advertisements or missing return routes.
- Custom IPsec/IKE policy values must be supported and match the peer configuration.
- Compare effective routes and remote route tables before changing cryptographic settings.
- Verify Azure Extended Network prerequisites and topology in current official documentation.
- A planned failover test should prove an application path, not just a second tunnel state.
