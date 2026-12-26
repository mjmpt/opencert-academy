---
id: nca-l-2.2b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.2]
lang: en
title: "Trace VM connectivity through the virtual network path"
summary: "Isolate a VM network issue by checking the guest, virtual assignment, host uplink, and upstream path in order."
scenario: "A newly deployed application VM reaches its gateway but cannot connect to an internal API. The operator must identify whether the issue is in the guest, virtual network, host uplink, or upstream route."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["Overlay Networking", "VPCs, subnets, and other virtual components"]
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["VMs can be moved between hosts in a cluster", "managed entirely through Nutanix Prism"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A newly deployed application VM can reach its default gateway but cannot connect to an internal API. Other services on the cluster appear normal. The ticket asks the network team to change a virtual switch, but no one has checked the guest interface, VM network assignment, or upstream path. You need to isolate the failed segment before proposing a configuration change.
:::

## What you need to know

### Connectivity is an end-to-end path

A VM's connection depends on several components: the guest interface, the VM's assigned virtual network, host networking, physical uplinks, upstream switching and routing, and the destination service. A failure at any point can look like “the VM network is down.” Test from the nearest boundary outward and record the result at each step.

Prism provides workflows to define and manage networks. Overlay networking can include VPCs, subnets, and other virtual components, depending on the deployment and license. These virtual objects do not remove the need for physical connectivity or an upstream route to the destination. Confirm the network architecture for the target cluster before changing settings.

### Verify the guest before changing the platform

Confirm that the guest interface is enabled and has the expected address, prefix, gateway, and resolver settings for the intended network. Use the operating system's own tools and the organization's approved troubleshooting procedure. If the interface has no address or has an unexpected address, inspect guest configuration and DHCP or static assignment before altering the cluster network.

Test a known local destination first, such as the configured gateway, then the intended API by name and address where policy permits. If name resolution fails but direct address access works, investigate DNS rather than changing virtual switching. If the gateway responds but the API does not, the problem may be routing, access policy, destination service health, or a more distant network segment.

### Verify VM assignment and policy

In Prism, confirm the VM is connected to the expected virtual network. Check the network identity, not only a similar display name. Review the intended subnet, VLAN or virtual network mapping, and any relevant security policy. A VM can be attached to a valid network that is still the wrong network for the service.

Check whether the issue affects one VM or a group. Compare a working VM on the same virtual network and host, if possible. If only one VM fails, focus on its assignment and guest settings. If several VMs on the same network fail, look for a shared virtual network, policy, host uplink, or upstream service issue. This comparison helps avoid a broad change when the fault is local to one guest.

### Trace the host and upstream path

If the guest configuration and VM assignment look correct, review the host network path and related alerts. A VM may use a host uplink that is down or connected to an unexpected switch port. The network team may need to confirm physical cabling, port configuration, and the expected upstream route. Do not change host bonds or virtual switches without knowing which workloads share them.

Consider placement when comparing evidence. AHV can move VMs between hosts in a cluster. If the VM recently migrated, compare its old and new host paths. A problem that follows the VM points toward its guest or virtual network assignment. A problem limited to one host may point toward host networking or physical connectivity. These patterns guide investigation but do not prove root cause without direct checks.

| Observation | Likely area to inspect next | Evidence to compare |
|---|---|---|
| Guest interface has wrong address | Guest config, DHCP, or static settings | Expected subnet, lease or configured address, gateway |
| Gateway works but API name fails | DNS or service name resolution | Resolver settings, name lookup, direct address test |
| One VM fails, peers work | VM assignment, guest firewall, application config | VM network identity and guest test results |
| Several VMs on one host fail | Host uplink or physical path | Host placement, link state, switch port and related alerts |
| Several VMs on a virtual network fail | Shared virtual network, policy, or upstream route | Network object, policy, affected hosts, route owner evidence |

## How it works in practice

For the API connection issue, collect a short path trace before editing a shared network.

1. Confirm the VM, application, destination API, expected network, and time the failure began.
2. Ask the guest owner to verify the interface, address, prefix, gateway, and resolver.
3. Test the gateway and API name resolution from the guest. Record each result and timestamp.
4. In Prism, verify the VM's network assignment and inspect relevant alerts or tasks.
5. Compare a working peer on the same network. Note whether it shares the host, subnet, and service path.
6. If evidence points to a host uplink or external switch, coordinate with the network owner to verify the physical port and route.
7. Change only the component supported by the evidence, then repeat the same tests and record the outcome.

If the guest has an unexpected subnet address, confirm that the selected virtual network is correct before adjusting the guest. If the network is correct, check the guest's address assignment method and relevant DHCP service. Avoid switching the VM to a production network as a quick test unless that action is approved and isolated. An unplanned network move can expose a test workload or create duplicate addresses.

If gateway access succeeds but the API fails, confirm that the destination service is healthy and listening as expected. Check whether a firewall or access policy permits the flow. Ask the service owner to test from a known working source. If that source also fails, the issue may be at the API or shared upstream path rather than the VM. Give the network team the source and destination, time window, route context, and successful or failed boundary tests.

After a configuration correction, repeat the same sequence. Do not rely on a single successful ping if the application uses a different port or protocol. Have the application owner perform the real API transaction and verify the expected response. Record whether the issue is resolved for the affected VM only or for all expected clients.

:::predict A VM reaches its gateway, has the approved address, and resolves the API name to the documented address, but the API connection fails; what evidence should guide the next change?
Check the approved route and service policy between the VM network and API, then confirm destination service health with its owner. Do not change the virtual network based only on gateway success.
:::

:::warning Common pitfalls
- **Changing a shared virtual switch before checking the guest.** Confirm the local address and network assignment first.
- **Treating gateway access as proof that the API path works.** Test name resolution and the actual service endpoint.
- **Changing host bonds to fix one VM without a peer comparison.** Check which workloads share the uplink.
- **Assuming a recent migration is the cause.** Compare old and new host paths and verify the failing segment.
- **Closing after one network test succeeds.** Ask the service owner to validate the real application transaction.
:::

:::exam-lens Exam focus
- Trace a virtual network issue from guest to virtual assignment and external path.
- Compare one affected VM with working peers to isolate shared and local causes.
- Recognize the boundary between Prism-managed network objects and physical networking.
- Select a targeted check before changing shared networking.
:::

## Summary

- VM connectivity depends on guest, virtual, host, physical, and upstream components.
- Test from the guest boundary outward and preserve results with timestamps.
- Compare affected and working peers before changing shared network objects.
- A VM migration can change its host path and should be included in the timeline.
- Confirm the actual application transaction after a network correction.
