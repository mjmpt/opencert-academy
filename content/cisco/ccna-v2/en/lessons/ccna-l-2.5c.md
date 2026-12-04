---
id: ccna-l-2.5c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: en
title: "Spanning tree protection: PortFast, BPDU guard, root guard and loop guard"
summary: "What each protection feature stops, where to enable it, and how to recognize and recover from the inconsistent and err-disabled states."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Three outages in one quarter share one root cause: an unmanaged desk switch with a loop, a lab switch that announced a better priority and took over as root, and a fiber link that carried traffic in only one direction. Each outage needs a different spanning tree protection feature. You must set them up on the right ports and know how to recover when they trigger.

## What you need to know

### PortFast

**PortFast** puts an access port straight into forwarding, with no handshake and no timers, because a host is behind it. It also stops topology change notices when the port goes up or down. Use it only on ports that connect hosts, servers, printers and phones.

```
spanning-tree portfast                 on one interface
spanning-tree portfast default         global, for all access ports
spanning-tree portfast trunk           on a trunk toward a host (hypervisor, appliance)
```

On its own PortFast has a risk. If someone connects a switch, the port may form a loop with no delay protection.

### BPDU guard

**BPDU guard** protects PortFast ports. A host does not send BPDUs. If a BPDU arrives, a switch is connected, so the port goes to **err-disabled** at once.

```
spanning-tree bpduguard enable         on one interface
spanning-tree portfast bpduguard default   global, for PortFast ports
```

The port stays disabled until you reset it, or until `errdisable recovery` brings it back after a timer.

### Root guard

**Root guard** stops a port from becoming a root port. It belongs on ports facing switches that must never become the path to the root, for example distribution downlinks to access switches or the link to a partner. If a superior BPDU arrives (one that would make that switch the root), the port enters **root-inconsistent** state, which blocks it, and recovers automatically when the superior BPDUs stop.

```
spanning-tree guard root               on an interface
```

### Loop guard

**Loop guard** protects against loops caused by a failure to receive BPDUs, such as a unidirectional link. It is applied to non-designated ports (root and alternate ports). If BPDUs stop arriving, the port would normally become designated and forward, creating a loop. With loop guard it goes to **loop-inconsistent** instead and stays blocked. It recovers by itself when BPDUs return.

```
spanning-tree guard loop               on an interface
spanning-tree loopguard default        global, for point-to-point links
```

### Where each feature goes

| Port type | Features |
|---|---|
| Host or access port | PortFast and BPDU guard |
| Distribution downlink to access switches | Root guard on the distribution side |
| Uplink from access (root or alternate ports) | Loop guard (or UDLD) |
| Link to another organization or unmanaged switch | Root guard, BPDU guard if it should never send BPDUs |
| Core to distribution links | Usually none of root guard, since the core is the root |

Do not combine root guard and loop guard on the same port. Root guard is for designated ports and loop guard is for ports that are not designated. UDLD, a separate Cisco protocol, also detects unidirectional links on fiber, and `udld aggressive` is a common companion.

### BPDU filter

**BPDU filter** stops a port from sending and receiving BPDUs. It hides loops and defeats BPDU guard, so it is rarely right. Know that it exists and that it is dangerous when applied to an interface.

### Recovering an err-disabled port

When BPDU guard or another protection feature shuts a port, the port shows as err-disabled. `show interfaces status err-disabled` lists those ports and the reason. To bring one back by hand, remove the cause first, for example unplug the rogue switch, then enter `shutdown` and `no shutdown` on the interface. To recover automatically, enable recovery for that cause, such as `errdisable recovery cause bpduguard`, and set the timer with `errdisable recovery interval 300`. Automatic recovery is convenient, but if the cause is still there the port will flap between up and err-disabled, so check the log after enabling it.

## How it works in practice

A standard access template:

```
SW-F3(config)# spanning-tree mode rapid-pvst
SW-F3(config)# spanning-tree portfast default
SW-F3(config)# spanning-tree portfast bpduguard default
SW-F3(config)# errdisable recovery cause bpduguard
SW-F3(config)# errdisable recovery interval 300
SW-F3(config)# interface range GigabitEthernet1/0/49, GigabitEthernet1/0/50
SW-F3(config-if-range)# spanning-tree guard loop
```

The distribution switch, toward each access switch:

```
DS1(config)# interface TenGigabitEthernet1/1/1
DS1(config-if)# spanning-tree guard root
```

Verify the state:

```
DS1# show spanning-tree inconsistentports
Name                 Interface              Inconsistency
-------------------- ---------------------- ------------------
VLAN0010             TenGigabitEthernet1/1/1  Root Inconsistent
Number of inconsistent ports (segments) in the system : 1
```

The log message for the lab switch case:

```
%SPANTREE-2-ROOTGUARD_BLOCK: Root guard blocking port TenGigabitEthernet1/1/1 on VLAN0010.
```

The lab switch now sends superior BPDUs. Fix its priority on the lab switch. When it stops claiming root, the port recovers and you see `%SPANTREE-2-ROOTGUARD_UNBLOCK`.

For the desk loop:

```
%SPANTREE-2-BLOCK_BPDUGUARD: Received BPDU on port Gi1/0/14 with BPDU Guard enabled. Disabling port.
%PM-4-ERR_DISABLE: bpduguard error detected on Gi1/0/14, putting Gi1/0/14 in err-disable state
```

Remove the device, then `shutdown` and `no shutdown`, or let the recovery timer reset it. For the unidirectional fiber:

```
%SPANTREE-2-LOOPGUARD_BLOCK: Loop guard blocking port GigabitEthernet1/0/50 on VLAN0010.
```

Replace the faulty fiber or optic. The port returns to normal when BPDUs arrive again.

Show which features are on:

```
SW-F3# show spanning-tree summary
Portfast Default             is enabled
PortFast BPDU Guard Default  is enabled
Loopguard Default            is disabled
...
SW-F3# show spanning-tree interface GigabitEthernet1/0/49 detail
```

## Common pitfalls

- **PortFast on a link to another switch.** It can cause a temporary loop. Use BPDU guard or avoid it.
- **BPDU guard missing on edge ports.** The first rogue switch causes an outage.
- **Root guard on the path to the real root.** It blocks the legitimate uplink.
- **Loop guard on a designated port.** It has no effect on the role it is meant for.
- **Using BPDU filter as a quick fix.** It removes the protection you need.
- **Resetting err-disabled ports without checking.** You may re-enable a loop.

## Exam focus

- Match each feature to what it stops: PortFast (delay), BPDU guard (rogue switch), root guard (unwanted root), loop guard (lost BPDUs).
- Choose the right port type for each feature.
- Recognize the states: err-disabled, root-inconsistent, loop-inconsistent.
- Configure the features globally and per interface and verify them.

## Summary

- PortFast forwards at once on host ports.
- BPDU guard err-disables a PortFast port that receives a BPDU.
- Root guard keeps a port from leading to the root and enters root-inconsistent if a superior BPDU arrives.
- Loop guard blocks a port that stops receiving BPDUs, avoiding loops from unidirectional links.
- `show spanning-tree inconsistentports` and the log tell you which guard acted.
