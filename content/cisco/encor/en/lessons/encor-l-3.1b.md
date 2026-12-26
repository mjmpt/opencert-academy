---
id: encor-l-3.1b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-3.1]
lang: en
title: "MST and spanning tree protections: root guard, BPDU guard and loop guard"
summary: "MST maps VLAN groups to instances inside a matched region configuration. Root guard blocks ports facing switches that must never become root. BPDU guard errdisables host edge ports that receive BPDUs. Loop guard reacts when expected BPDUs stop arriving. Guard state output records the unexpected event that caused the block."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1Q/10323
    title: "IEEE 802.1Q-2022, Bridges and Bridged Networks (IEEE)"
    checked: 2026-12-10
    expect: ["802.1Q-2022"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-10
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A campus adds a departmental switch in a wiring closet and the new device unexpectedly becomes the spanning tree root for the finance VLAN. Finance traffic trombones through the closet for an afternoon until loop guard events appear on the distribution links. The team must explain multiple spanning tree instances, place root guard on ports facing other switches and use BPDU guard on host edge ports. The lesson connects instance mapping with the three guard features that exam stems present as isolated commands.
:::

## What you need to know

### MST maps many VLANs to fewer instances

Multiple Spanning Tree, MST, regions group VLANs into instances so one spanning tree topology can serve a set of VLANs that share the same path plan. Switches in one MST region must agree on region name, revision and VLAN to instance mapping, otherwise they form separate regions and exchange information as one common and internal spanning tree at the boundary. Each instance elects its own root, so VLANs mapped to instance 1 can root at one core switch while VLANs mapped to instance 2 root at the other core. That load sharing is the design reason students cite for MST in a campus with several VLAN families. Configuration verification therefore checks instance mapping before root placement. Lowering priority on a switch that belongs to a different region does not make it root for instances owned by the campus region. Exam output questions show a switch complaining that it is not in the same MST region, which is a mapping statement rather than a hardware fault. The Cisco rapid per VLAN mode remains common in small networks. MST answers belong to stems that mention regions, instances or mapping many VLANs to fewer trees

### Root guard protects root placement

Root guard changes a port state when a superior BPDU arrives from a direction where the root should never appear. On a distribution port facing an access switch, a superior BPDU tells the distribution switch that the access device believes it is closer to the root. Root guard moves the port to a root inconsistent state and stops forwarding user traffic on that VLAN instance until superior BPDUs stop arriving. The guard protects the intended root location without a permanent shutdown. When the offending device is removed or corrected, the port can return to its designed state after BPDUs normalize. The exam placement rule is precise: root guard belongs on ports facing downward toward access layers or other switches that must never become root. It does not belong on true root ports toward the intended root, because those ports legitimately receive superior BPDUs. A stem describing an unexpected root through a closet switch calls for root guard on the distribution facing port. A stem describing a host port receiving BPDUs calls for BPDU guard instead. The command names are similar enough to swap under time pressure, so the direction of the unwanted BPDU is the discriminator

### BPDU guard and portfast protect edge ports

BPDU guard protects edge ports that use portfast treatment for hosts. The expectation is that an endpoint port never sends spanning tree BPDUs. If a BPDU arrives on such a port, the switch assumes a rogue switch or a misconnected network device and places the port in errdisable state. The port stops forwarding immediately and requires an errdisable recovery action or manual intervention. That hard reaction suits user access ports because a legitimate workstation should not be running a bridge. Root guard, by contrast, soft blocks a switch facing port and can recover when superior BPDUs stop. Loop guard addresses a different failure: a port that stops receiving BPDUs for reasons other than a topology change may incorrectly conclude that it is now designated and start forwarding, creating a loop. Loop guard moves such a port to a loop inconsistent state until BPDUs resume. Exam stems distinguish causes by message: superior BPDU from below means root guard, BPDU on a host edge port means BPDU guard, missing BPDUs with a forwarding surprise means loop guard

### Guard placement as a design table

Guards are placed by answering who may send what on a port. Ports toward the intended root may receive superior BPDUs, so root guard stays off. Ports facing access switches that must never win root election receive root guard. Host edge ports with portfast receive BPDU guard under a global spanning tree portfast bpduguard default setting or per port configuration. Uplinks between distribution switches where a broken neighbor could stop BPDUs benefit from loop guard consideration, balanced against slower recovery expectations. The related feature filter offerings in some exam materials, BPDU filter and BPDU restrict, act differently: filtering can silently remove BPDUs and create loops, while restricting portfast ports from sending BPDUs can delay topology reactions. Those options are distractors in guard questions because silent filtering is rarely the intended protection. A sound design states the expected BPDU direction for every switch facing port in the documentation. During troubleshooting, inconsistent state output names the guard that acted, which points directly at the unexpected BPDU event rather than at a generic spanning tree fault. That output driven diagnosis is the habit this lesson builds

## How it works in practice

The finance closet switch is isolated, the distribution ports receive root guard and the host edges keep BPDU guard. The IOS XE fragments below show MST instance placement and the guard states an operator checks before restoring the closet switch.

```text
CORE1# show spanning-tree mst configuration
Name      FinanceRegion
Revision  10
Instance  Vlans mapped
  1       10,20
  2       30,40
CORE1# show spanning-tree vlan 30
VLAN0030 is executing the mstp protocol
Instance 2
Bridge Identifier has priority 4096, id 2.001c
Root Port: Gi1/0/49, Cost 19, Fwd Time 15
DIST1# show spanning-tree interface GigabitEthernet1/0/24 detail
Port Gi1/0/24 is root-inconsistent (Root Guard), forwarding blocked
DIST1# show interfaces status | include err-disabled
```

The output separates region design from guard action. The MST configuration confirms that VLAN 30 belongs to instance 2 and that the finance region name and revision match across the campus switches. The root port line shows the intended distribution path for that instance. The interface detail on the closet facing port reports root inconsistent state, which is root guard acting on the superior BPDU from the departmental switch. User traffic blocks on that port by design until the closet switch stops claiming slimmer priority, while the rest of the finance VLAN keeps its intended root.

After the closet switch priority is corrected and its region mapping verified, the port leaves the inconsistent state without a manual shutdown cycle. Host edge ports remain protected separately: a test cable move that injects BPDUs on a portfast edge port puts that port in errdisable for the help desk to investigate. Recording both behaviors in the run book prevents the common mistake of clearing every guard during an outage. Each guard state is evidence about an unexpected device or cable, and clearing evidence without recording the cause leaves the rogue connection ready to recur.

### Comparison

| Guard feature | Trigger event | Port result |
| --- | --- | --- |
| Root guard | Superior BPDU from a non root direction | Root inconsistent, forwarding blocked per VLAN |
| BPDU guard | BPDU arrives on a portfast edge port | Errdisable until recovery action occurs |
| Loop guard | Expected BPDUs stop arriving on a port | Loop inconsistent until BPDUs resume |
| MST mapping check | Region name, revision or VLAN map mismatch | Switch treated as separate region at boundary |

:::warning Common pitfalls
- Placing root guard on a true root port and blocking the intended path to the root bridge.
- Using BPDU guard on switch to switch links where BPDUs are expected and necessary.
- Lowering root priority on a switch outside the MST region and expecting instance control.
- Clearing errdisable state without identifying the device that sent BPDUs on a host port.
- Answering a missing BPDU stem with root guard when loop guard describes the event.
:::

:::exam-lens Exam focus
- Map VLANs to MST instances and verify region name and revision agreement.
- Place root guard when a superior BPDU arrives from a non root direction.
- Place BPDU guard on portfast host edges and name errdisable as the result.
- Distinguish loop guard by missing BPDUs rather than superior BPDUs.
:::

:::predict A distribution link shows intermittent loss after an optics replacement. The interface remains up, but input errors increase only during busy periods. What should the change owner verify before changing routing or queue policy?
Inspect both ends for matched supported optics, clean seating, optical levels where available, and aligned speed and duplex settings, then compare counter deltas over the same interval. Link-local physical errors make an optics or media issue more likely than a routing policy fault.
:::

## Summary

- MST maps VLAN groups to instances inside a matched region configuration.
- Root guard blocks ports facing switches that must never become root.
- BPDU guard errdisables host edge ports that receive BPDUs.
- Loop guard reacts when expected BPDUs stop arriving.
- Guard state output records the unexpected event that caused the block.
