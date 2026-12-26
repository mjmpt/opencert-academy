---
id: jncis-l-1.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-1.1]
lang: en
title: "Bridging domains, MAC table behaviour, and troubleshooting frame delivery"
summary: "Work with bridge domains and VLAN forwarding, static MAC entries, aging, MAC limits, and the commands that expose each behaviour."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/bridging-and-vlans.html
    title: "Bridging and VLANs (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Ethernet switching table"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/layer-2-understanding.html
    title: "Layer 2 Networking (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Layer 2"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After the branch ticket closes, a second ticket reports hosts that lose connectivity after long idle periods and recover as soon as they send traffic. The engineer must explain MAC aging, check whether static entries or limits are configured for the VLAN, and prove whether the recovery pattern matches table expiry. A related request asks for a permanent entry for a network device that rarely transmits, so the lesson ends with the Junos statements for static MAC addresses and the verification that follows.
:::

## What you need to know

### Core ideas for this ticket

**Bridge domain and VLAN**: On Junos devices the VLAN (and its bridge domain on platforms that use that term) is the forwarding domain: learning, flooding, and filtering happen inside it. Interfaces join the domain through their logical unit, and a frame never crosses domains at Layer 2 no matter what the MAC table contains. The forwarding domain is the unit of every Layer 2 decision.

**Static MAC entries**: A static entry pins a MAC address to an interface in a VLAN so delivery works even when the device rarely sends. Static entries suit silent network devices and test rigs, and they must match the real port, because a wrong static pin sends frames to the wrong host permanently. Static means configured; it does not age out like a learned entry.

**Aging and expiry**: Learned entries carry a learned time and expire after the aging timeout unless refreshed by new traffic from that source. That expiry explains idle hosts that become unreachable until they transmit again, after which the next frames are flooded briefly and then learned again. Idle plus recovered on transmit points at aging, not at a dead port.

### How the pieces fit together

**MAC limits**: Junos can limit the number of MAC addresses learned per interface, per VLAN, or per system, protecting the table from exhaustion. Hits to a limit can block new sources while existing entries keep working, which looks like a port that accepts some hosts and refuses others. A limit failure is selective by source, not total by port.

**Learning domains on routers**: On MX and SRX platforms the same ideas appear as bridge domains under a virtual switch routing instance, with Layer 3 interfaces attached to the domain. The operational commands differ in surface syntax, but learning, flooding, and filtering obey the same domain scope. Bridge domain is the router name for the same forwarding scope.

**Troubleshooting order**: Check link and error counters, confirm VLAN membership, read the table for the source and destination, then consider aging, limits, and static entries. That order closes the cheap causes first and reserves configuration changes for evidence that the table itself is wrong. Never tune aging before proving the entry is absent.

### Reading output and choosing safely

Use the idle host pattern as a timer test, not as a guess. A host that stops sending keeps its learned entry until the aging timer expires. The default MAC aging time is 300 seconds on EX switches, after which the next frame to that host is flooded until the host replies and relearns. That brief flood is normal and self healing, which is why the symptom is intermittent loss followed by recovery on transmit. A limit failure looks different: the port accepts the first hosts and refuses later ones, and the refusal persists until an entry is freed or the limit is raised. A static pin looks different again: the entry never ages and never moves, so a device replaced on a new port stays unreachable until the pin is corrected. Write the three patterns beside the table output in the ticket. If the entry is absent and the host is silent, aging is the expected cause. If the entry is absent while the host is active, look at link state, ingress VLAN, and limit hits. If the entry is present on the wrong port, look for a static pin or a recent move. Those three branches close most Layer 2 tickets without a single change.

Apply the distinctions in this order. The forwarding domain is the unit of every Layer 2 decision. Static means configured; it does not age out like a learned entry. Idle plus recovered on transmit points at aging, not at a dead port. A limit failure is selective by source, not total by port. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Set a 300 second MAC aging time for the VLAN, limit the classroom port to eight learned addresses with drop-and-log on violation, then read the table and both hierarchies back.

```text
set vlans employee-vlan mac-table-aging-time 300
set switch-options interface ge-0/0/3.0 interface-mac-limit 8
set switch-options interface ge-0/0/3.0 interface-mac-limit packet-action drop-and-log
show ethernet-switching table vlan employee-vlan
show configuration vlans employee-vlan | display set
show configuration switch-options interface ge-0/0/3.0 | display set
```

The mac-table-aging-time statement controls how long a learned entry survives without refresh, and the default is 300 seconds, so a shorter lab value reproduces the idle host symptom on demand. The interface-mac-limit statements under switch-options cap learning on ge-0/0/3.0 at eight addresses, which protects the table but must be sized for the real host count behind the port, including a phone bridge. Reading the table after the change shows which entries remain and on which interfaces, while displaying the VLAN and switch-options configurations as set commands proves the statements landed in the intended hierarchies. A static entry, when needed, pins a MAC address to an interface in the VLAN so a silent device stays reachable, and verification repeats the table read to confirm the pin. In the ticket, separate three outcomes: the entry expired by timer, the entry was refused by a limit, or the entry was pinned statically. Each outcome has a different fix, and exam scenarios test exactly that separation.

### Comparison

| Symptom | Likely table cause | Command |
|---|---|---|
| Idle host unreachable until it transmits | Entry aged out | show ethernet-switching table |
| Silent device never learned | No source traffic seen | show ethernet-switching table |
| New host blocked, old hosts fine | MAC limit reached | show vlans detail |
| Traffic to wrong port | Wrong static entry | show ethernet-switching table |

```oca-lab
{
  "id": "jncis-ent-11b-mac-aging",
  "type": "branch",
  "title": "Trace the idle printer MAC",
  "prompt": "Choose the next evidence-based administrative action at each stage.",
  "start": "mac-aging",
  "nodes": {
    "mac-aging": {
      "prompt": "The printer entry expires after 300 idle seconds, then returns on its next source frame. No MAC limit violations appear. Which cause fits?",
      "choices": [
        {
          "label": "Treat the interval and relearning as aging evidence, then inspect entry type and timestamp.",
          "next": "mac-aging-confirm",
          "verdict": "best",
          "outcome": "Aging evidence confirmed",
          "explain": "The interval and source-triggered relearning match learned-entry expiry. A limit would show violations; a static entry would remain."
        },
        {
          "label": "Raise the MAC limit because the printer was absent.",
          "verdict": "avoid",
          "outcome": "Unsupported limit change",
          "explain": "The port reports no violations. The evidence points to timer expiry, not a capacity limit."
        }
      ]
    },
    "mac-aging-confirm": {
      "prompt": "The printer must remain reachable while silent and is confirmed fixed to this port. What is the next controlled action?",
      "choices": [
        {
          "label": "Configure a static entry for its verified MAC, VLAN, and interface, then confirm it in the operational table.",
          "verdict": "best",
          "outcome": "Static entry verified",
          "explain": "The fixed location and silent-reachability requirement justify a pin. Verify VLAN and interface to avoid stale misdelivery."
        },
        {
          "label": "Shorten aging so the printer relearns more often.",
          "verdict": "avoid",
          "outcome": "Timer opposes requirement",
          "explain": "Shortening the timer increases expiry and cannot preserve reachability while silent."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Tuning aging before checking the table.** An absent entry has many causes; expiry is only one of them.
- **Setting a MAC limit below the real host count.** New hosts then fail while old entries mask the fault.
- **Pinning a static entry to free learning.** A wrong pin misdelivers traffic until someone removes it.
- **Forgetting the domain scope.** Table behaviour in one VLAN says nothing about another VLAN.
- **Assuming the table on one switch is global.** Learning is per device and per forwarding domain.
:::

:::predict A silent printer becomes reachable after it sends a frame, then vanishes from the table after five idle minutes. The port has no limit violations and no static entry. Should you pin a static MAC address now?
No. The interval and immediate relearning fit learned MAC aging. A static pin could conceal the behavior and strand the printer after a move. Verify table timestamps and VLAN first. Consider a static entry only if silent reachability is required and the printer is confirmed fixed to this interface.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: The forwarding domain is the unit of every Layer 2 decision.
- Use the evidence field that proves the step you changed: Idle plus recovered on transmit points at aging, not at a dead port.
- Reject options that fix the wrong layer when the output points here: A limit failure is selective by source, not total by port.
- Sequence observation, one change, commit, and fresh verification: Never tune aging before proving the entry is absent.
:::

## Summary

- Bridge domain and VLAN: The forwarding domain is the unit of every Layer 2 decision.
- Static MAC entries: Static means configured; it does not age out like a learned entry.
- Aging and expiry: Idle plus recovered on transmit points at aging, not at a dead port.
- MAC limits: A limit failure is selective by source, not total by port.
- Learning domains on routers: Bridge domain is the router name for the same forwarding scope.
- Troubleshooting order: Never tune aging before proving the entry is absent.
