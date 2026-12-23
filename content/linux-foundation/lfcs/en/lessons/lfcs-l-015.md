---
id: lfcs-l-015
exam: lfcs
objective_ids:
- lfcs-networking-7
lang: en
title: Build resilient Linux links with bridges and bonds
summary: Distinguish Layer 2 bridging from link aggregation, then validate a change without losing host connectivity.
origin: ai-draft
sources:
- url: https://docs.kernel.org/networking/bridge.html
  title: Ethernet Bridging (Linux Kernel)
  checked: '2026-12-13'
  expect:
  - connects two or more network segments
  - filter and forward frames
- url: https://docs.kernel.org/networking/bonding.html
  title: Linux Ethernet Bonding Driver HOWTO (Linux Kernel)
  checked: '2026-12-13'
  expect:
  - aggregating multiple network interfaces
  - either hot standby or load balancing services
- url: https://www.kernel.org/doc/html/v6.12/networking/bonding.html
  title: "Linux 6.12 Ethernet bonding guide"
  checked: '2026-12-23'
  expect:
  - "miimon only checks for the device"
  - "/proc/net/bonding"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Keep a host connected when an uplink fails
A regional warehouse runs two Linux virtualization hosts, each with two Ethernet ports connected to managed switches. A maintenance ticket asks for guest machines to share a Layer 2 segment and for a cable failure not to isolate the host. The administrator must decide which links belong in a bridge, which belong in a bond, and how to prove the change before closing the window.
:::

## Bridging, bonding and failure detection

### A bridge forwards Ethernet frames

A Linux bridge is a virtual Layer 2 switch. It connects ports and forwards Ethernet frames based on destination MAC addresses. A bridge does not become a router just because several interfaces are attached. A host needs a separate Layer 3 interface, such as the bridge device itself, if the host should have an IP address on that segment. Guest virtual NICs can attach to the same bridge so that guests participate in that Layer 2 network.

The bridge learns source MAC addresses and associates them with ports. When it knows a destination, it can forward toward the learned port. Unknown destinations and broadcast traffic are handled according to bridge forwarding rules. This differs from a Linux IP route, which selects a next hop based on an IP prefix. Keep the distinction clear when debugging: a missing route is not repaired by adding a bridge port, and a bridge cannot route between separate IP subnets by itself.

Bridging physical interfaces can extend an existing LAN into a host or connect virtual machines to that LAN. A bridge can also connect virtual-only segments. If a host's management address currently sits on a physical NIC, moving it to a new bridge changes the interface that owns the address and can interrupt remote administration. Plan a console path or rollback before changing a remotely managed server.

### Bonding combines links for resilience or distribution

Bonding presents multiple physical network interfaces as one logical interface. The bonding mode determines whether a standby link takes over, whether traffic can be distributed, and what the switch must support. Active-backup is commonly selected for link redundancy without requiring a switch-side link aggregation group. A distribution mode such as 802.3ad depends on compatible switch configuration and link behavior. Two connected cables alone do not prove that the configured mode is supported by the upstream switch.

Bond monitoring matters. The driver can observe link state, while monitoring approaches that probe network reachability can detect some failures beyond carrier loss. A link can report carrier while the path beyond the local switch is broken. Conversely, overly aggressive monitoring can cause needless failover during transient conditions. Read the distribution's network manager configuration and the kernel bonding status together rather than assuming that a persistent profile and a running kernel device agree.

A bridge and a bond solve different problems and can be layered. A common host arrangement places a bond underneath a bridge: physical ports are enslaved to the bond, and the bond is attached to the bridge. Virtual guests then attach to the bridge. Host Layer 3 configuration normally belongs on the bridge when the host needs an address on that bridged network. The exact persistent configuration syntax depends on the distribution and network manager.

### Redundancy is a topology property

A bond can protect against a cable or NIC failure, but it does not automatically protect against a failed switch, shared power, bad VLAN configuration, or a failed upstream router. Active-backup links that terminate on two switches require those switches to provide a topology that supports the intended failover. A multi-switch topology may also need loop prevention. A bridge can participate in a loop if redundant Layer 2 paths are connected without a spanning tree design.

Before implementing a change, record switch port, VLAN, link speed, and aggregation settings for every member. Confirm whether both links reach the same switch or a supported multi-chassis pair. Ask the network team to verify the switch configuration in the same maintenance plan. A Linux-side configuration can be syntactically valid and still fail when the switch expects a different aggregation protocol or VLAN tagging arrangement.

### Separate persistent configuration from live state

Commands such as `ip link` can inspect or change live interfaces. A distribution network manager usually stores persistent configuration separately. A temporary `ip link set` change may disappear after reboot, while a saved profile may not yet be active. Identify the owning network manager before editing files. Do not have two independent tools manage the same interface.

| Requirement | Bridge | Bond |
|---|---|---|
| Connect virtual NICs to an Ethernet segment | Yes, bridge ports forward Layer 2 frames | No, it does not connect guest ports by itself |
| Combine physical NICs into one logical link | No | Yes |
| Provide link failover | Not its purpose | Depends on bonding mode and monitoring |
| Require switch aggregation configuration | Not for ordinary local bridging, though topology still matters | Required for modes such as 802.3ad |
| Carry host IP configuration | Possible on the bridge interface | Possible on the bond if it is not attached under a bridge |

## Build and verify a bridged bond

A virtualization host uses `enp2s0` and `enp3s0` for a redundant uplink. The network team confirms active-backup behavior on two switch ports. The bridge `br0` will connect the host and guest interfaces to the warehouse VLAN. First inspect names and ownership. On a system using NetworkManager, examine its active connections and device status with `nmcli`; do not assume an interface name based on another host.

For a disposable or console-accessible lab, the live topology can be represented with iproute2 commands. Distribution-specific persistence should then be created through the active network manager.

```sh
ip -br link
ip -br address
ip route
ip link add bond0 type bond mode active-backup miimon 100
ip link set enp2s0 master bond0
ip link set enp3s0 master bond0
ip link set bond0 up
ip link add br0 type bridge
ip link set bond0 master br0
ip link set br0 up
bridge link show
cat /proc/net/bonding/bond0
```

This outline deliberately omits an address migration because the correct address, prefix, gateway, and VLAN depend on the site. If the host's address moves from `enp2s0` to `br0`, remove it from the old interface and configure it on the bridge using the system's network manager. Preserve the existing default route and DNS settings. A remote operator should stage a timed rollback or use out-of-band console access before applying that change.

Verify the bridge membership with `bridge link show`. Verify the bond mode, active slave, and link state in `/proc/net/bonding/bond0`. Confirm that the bridge has the expected address and that routes still point through the intended gateway. Test reachability to a local gateway and an approved service. A successful ping to the host itself does not prove forwarding to guests or external destinations.

During the approved window, disconnect one member link or administratively disable its switch port with the network team's coordination. Check that the bond selects the expected surviving member and that a guest retains service. Restore the link, verify recovery, and record timestamps. Do not perform a failure test on a production uplink without a maintenance approval and an independent management path.

The Linux 6.12 bonding guide documents the carrier monitor configured by `miimon`. The exercise sets a 100 millisecond interval. A cable removal can drop carrier, while an upstream switching failure can leave carrier up. Observe active member selection and use an authorized end-to-end check during the cutover. The bonding driver reports member information in `/proc/net/bonding/bond0` once the bond exists.

```console
$ cat /proc/net/bonding/bond0
```

## Layer 2 loops and failover limits

- **Putting the host address on a bridge member.** Move Layer 3 settings to the bridge when the host participates on that bridged segment.
- **Treating a bond as a bridge.** A bond combines links; guest attachment and Layer 2 forwarding still need a bridge.
- **Selecting 802.3ad without switch agreement.** Match the switch aggregation mode and member ports before activating Linux configuration.
- **Assuming redundancy covers every failure.** Check switch, power, VLAN, upstream routing, and shared cable paths.
- **Changing remote management links without rollback.** Arrange console access or a tested rollback before moving addresses.
- **Trusting a saved profile without checking live state.** Inspect the active device, routes, bridge membership, and bond status after activation.

:::exam-lens Select a bridge or bond
- Identify a Linux bridge as a Layer 2 frame-forwarding device.
- Choose a bond when multiple physical links must appear as one logical interface.
- Distinguish failover modes from aggregation modes and account for switch requirements.
- Diagnose the live relationship among physical ports, bond, bridge, host address, and guest interfaces.
:::

## Capture the failover evidence

- A bridge connects Layer 2 ports and forwards Ethernet frames.
- A bond combines physical links according to a configured mode.
- A bridge over a bond is a common design for virtual guests with resilient uplinks.
- The host's address and route must be placed on the correct logical interface.
- Validate live status and test a planned failover through an approved path.
