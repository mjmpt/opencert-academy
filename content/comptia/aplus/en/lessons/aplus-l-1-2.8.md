---
id: aplus-l-1-2.8
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.8]
lang: en
title: "Networking tools: cable testers, toners, crimpers, Wi-Fi analyzers and command-line checks"
summary: "Which hand tools and software tools a technician uses to build and test network cabling and to diagnose connectivity, and how to use them in a logical order."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An office is being rearranged. Facilities moved desks, and now six wall jacks are dead, two work only at 100 Mbps, and nobody knows which patch panel port leads to which jack. One user's PC connects but cannot load anything. Your toolkit has a crimper, a punchdown tool, a cable tester, a tone generator and probe, a loopback plug, a Wi-Fi analyzer app and a laptop. This lesson covers which tool to use for each problem.
:::

## What you need to know

### Cable-building tools

- **Crimper**: attaches RJ45 (8P8C) connectors to the ends of twisted-pair patch cables. Paired with a **cable stripper** to remove the outer jacket without nicking the wires.
- **Punchdown tool**: seats wires into the IDC contacts of patch panels and keystone jacks, and trims the excess. Use the right blade (110 or Krone).
- **Wiring standards**: T568A and T568B define the color order. Use the same standard at both ends for a straight-through cable. Most installations use T568B.

### Testing tools

- **Cable tester**: checks continuity and wire map, showing opens, shorts, split pairs and crossed pairs. Advanced **certifiers** also measure length, attenuation and crosstalk to confirm a link meets a category rating (Cat 5e, 6, 6A).
- **Toner and probe** (tone generator): you clip the generator to one end of a cable and trace the tone with the probe at the other end, for example to find which patch panel port goes to a jack.
- **Loopback plug**: connects a port's transmit pins back to its receive pins so you can test a NIC or switch port without another device.
- **Network tap**: copies traffic from a link for analysis without disrupting it.
- **Wi-Fi analyzer**: an app or device that shows nearby networks, channels, signal strength and noise.
- **Multimeter**: measures voltage and continuity; useful for power and for basic cable checks.

### Software and command-line tools

| Tool | Platform | What it tells you |
|---|---|---|
| `ipconfig /all` | Windows | IP address, gateway, DNS, DHCP status |
| `ip addr`, `ip route` | Linux | Interfaces, addresses, routes |
| `ping` | All | Reachability and round-trip time |
| `tracert` / `traceroute` | Windows / Linux, macOS | The path (hops) to a destination |
| `pathping` | Windows | Path plus per-hop packet loss |
| `nslookup` | All | DNS resolution |
| `netstat` | Windows, Linux | Connections and listening ports |
| `Test-NetConnection` | Windows PowerShell | Ping, TCP port and route tests |

### A logical order

Work up from the physical layer:

1. Link lights on the NIC and switch port.
2. Cable test the run (wire map, length).
3. Check the IP configuration.
4. Ping the gateway, then an external IP, then a name.
5. Trace the route if remote sites fail.

### Speed problems at 100 Mbps

A link that negotiates 100 Mbps instead of 1 Gbps often has a damaged pair, because 100BASE-TX uses two pairs while 1000BASE-T needs all four. A cable tester shows which pair is open.

### Cable categories and limits

Twisted-pair copper cables are rated by **category**. Cat 5e supports 1 Gbps. Cat 6 supports 1 Gbps and 10 Gbps over short distances (about 55 m). Cat 6A supports 10 Gbps to 100 m. The standard maximum length for a copper Ethernet channel is 100 m, which includes the patch cables at both ends. **Plenum-rated** cable has a jacket that produces less toxic smoke and is required in air-handling spaces above ceilings by many building codes. **Shielded** cable (STP) helps near strong electrical interference such as motors or fluorescent lighting ballasts, but it must be grounded correctly. A tester that only checks the wire map cannot tell you whether a link supports 10 Gbps; for that you need a certifier that measures the link against the category's performance limits. When a link fails certification, the report shows which test failed and at what distance, which tells you where to look.

### Tools for fiber

Fiber links use different tools. A **visual fault locator** shines a red laser into the fiber to show breaks and bad connectors. An **optical power meter** measures the received light level. Always keep dust caps on fiber connectors and clean them with the right cleaning tool before connecting, because dirt on a connector end face is one of the most common causes of fiber link failures.

## How it works in practice

**Finding which port is which.** Plug the tone generator into wall jack 3B-12, go to the patch panel and run the probe along the ports until it beeps loudly. Label both ends, and update the port map.

**Dead jacks.** Test each run with the cable tester. Results:

```text
Jack 3B-14: wire map OK, length 38 m        -> patch cable at switch missing
Jack 3B-15: open on pin 7, 8                -> re-punch at panel
Jack 3B-16: split pair 3/6                  -> re-terminate jack in T568B order
```

Re-punch with the punchdown tool, retest, and confirm 1 Gbps at the PC:

```text
PS> Get-NetAdapter | Select Name, LinkSpeed
Ethernet  1 Gbps
```

**PC connects but loads nothing.** Use the command-line tools in order:

```text
C:\> ipconfig /all          -> 10.0.5.88, gateway 10.0.5.1, DNS 10.0.5.10
C:\> ping 10.0.5.1          -> replies
C:\> ping 1.1.1.1           -> replies
C:\> nslookup example.com   -> "DNS request timed out"
```

The network works, but DNS fails. The PC has a manually set DNS server that no longer exists. Set DNS back to automatic (DHCP) and test again.

**Slow Wi-Fi in one corner.** A Wi-Fi analyzer shows the AP's signal at -78 dBm there and a neighbor network on the same channel. Move the AP or add one, and change the channel.

Use the tool that answers the next question. The toner and probe identify a run; they do not prove that the run is wired correctly. A basic cable tester can reveal a wire-map fault; it does not certify performance at a category rating. A loopback plug can help isolate a port or NIC from the rest of the path, but it cannot show that a remote switch or service is healthy. A Wi-Fi analyzer describes the radio environment where it is used. It cannot diagnose a bad copper termination at a desk. Record the tool and the exact result so another technician can reproduce the check.

### Diagnostic exercise: dead jack or name service?

The user in the office-rearrangement ticket reports that a PC connects but cannot load the inventory site. You gather this evidence:

| Check | Result |
|---|---|
| NIC and switch link lights | On |
| Cable tester on the wall run | Wire map OK, 38 m |
| `ipconfig /all` | 10.0.5.88, gateway 10.0.5.1, DNS 10.0.5.10 |
| `ping 10.0.5.1` | Replies |
| `ping 1.1.1.1` | Replies |
| `nslookup inventory.example` | DNS request timed out |
| Same name from a nearby PC | Resolves successfully |

The physical run passed the basic wire-map check, and the PC can reach its gateway and an external IP address. That does not certify the cable category or test the inventory application, but the evidence points away from a completely dead jack. The name lookup is the failing step, and a nearby PC succeeds. Compare the DNS server and local configuration on the two PCs. If this user's DNS value is stale, restore the approved configuration and repeat the lookup. Do not repunch a passing run or replace the switch as the first response to a name-resolution timeout.

After the name resolves, test the inventory site itself. If the address resolves but the application still fails, record the returned address and the exact application error, then check whether the service is reachable. A successful `ping` is not proof that the application's port is available, and a failed `ping` alone does not prove it is down because ICMP may be blocked. Use a tool that tests the required service and protocol when that is the next question. Preserve the sequence: physical path, local configuration, gateway, external reachability, name resolution, then the service.

For the two slow 100 Mbps desks, compare the physical results with a known good desk. A basic wire map can identify an open pair or split pair. Reterminate only the fault found, preserve the selected T568 standard at each end, and retest. Then verify the negotiated link speed at the endpoint. If the tester says wire map is good but the link remains slow, the test may be too limited to identify the performance problem; use a suitable certification test or inspect the other components in the link before replacing parts at random.

:::predict The PC has a passing wall-run wire map, replies from its gateway and an external IP, but its name lookup times out while a nearby PC resolves the same name. Which next comparison is most useful, and what should not be inferred from the wire test?
Compare the DNS configuration on the affected PC with the nearby working PC. A passing basic wire map does not certify the cable's category performance or explain a DNS timeout.
:::

```oca-lab
{
  "id": "aplus-l-1-2-8-layered-fault-isolation",
  "type": "branch",
  "title": "Follow the evidence from the wall jack",
  "prompt": "Use the captured results to select the next troubleshooting step.",
  "trademark": "Original troubleshooting exercise. Windows is a trademark of Microsoft Corporation. OpenCert Academy is independent of Microsoft.",
  "start": "physical",
  "nodes": {
    "physical": {
      "prompt": "Link lights are on and the cable tester reports a good wire map. The PC has a gateway and can ping an external IP, but a name lookup times out. What is the next comparison?",
      "choices": [
        {"label": "Compare this PC's DNS configuration with a nearby working PC.", "verdict": "best", "outcome": "The failing step is name resolution.", "explain": "The path and IP reachability checks passed. Compare resolver settings before changing cabling or the website record."},
        {"label": "Replace the wall cable and switch immediately.", "verdict": "avoid", "outcome": "The evidence does not isolate a physical failure.", "explain": "The tester reported a good wire map, and the PC reached its gateway and an external IP. Those results do not certify cable performance, but they do not justify replacing the path before checking DNS."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Untwisting too much wire at the connector.** It causes crosstalk and failed certification. Keep twists as close to the termination as possible.
- **Mixing T568A and T568B at the two ends** of a cable intended to be straight-through.
- **Using ping alone to judge a service.** Many firewalls block ICMP; a failed ping does not always mean the host is down.
- **Skipping the physical layer.** Check lights and cables before changing settings.
- **Not labeling.** Every traced cable should leave with a label at both ends.
:::

:::exam-lens Exam focus
- Choose the right tool: crimper, stripper, punchdown, cable tester, toner and probe, loopback plug, tap, Wi-Fi analyzer.
- Use command-line tools to isolate a problem layer by layer.
- Recognize wire map faults and speed negotiation symptoms.
- Apply T568A and T568B standards when terminating cables.
:::

## Summary

- Crimpers and punchdown tools build cables; testers and certifiers verify them.
- Toner and probe trace unlabeled runs.
- Loopback plugs test ports without another device.
- Work from link lights to IP settings to ping, DNS and trace.
- Label everything you trace or fix.
