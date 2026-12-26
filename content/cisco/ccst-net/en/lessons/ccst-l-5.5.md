---
id: ccst-l-5.5
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-5.5]
lang: en
title: "Cisco show commands for device evidence"
summary: "Run and interpret basic Cisco show commands including show run, show cdp neighbors, show ip interface brief, show ip route, show version, and show mac address-table."
origin: ai-draft
sources:
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
    title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
    checked: 2026-12-26
    expect: ["show ip interface brief", "IP-Address"]
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "SSH Protocol Architecture (RFC 4251)"
    checked: 2026-12-09
    expect: ["Secure Shell", "transport layer"]
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineer on a call asks for five readings from a branch switch before authorising a site visit. Interface brief summary to find the dead port. Neighbour list to prove cabling partners. Route table to explain a missing subnet. Running configuration to audit the change. Version output to confirm the software train and uptime. Each command answers one precise question. Entry level staff who can run show commands under direction preserve expert time and gather evidence engineers trust. The read only nature of show commands makes them safe to request broadly and powerful in combination.
:::

## What you need to know

### Interface and neighbour evidence

show ip interface brief summarises each interface with IP address, operational state, and line protocol state. Up up means link and protocol are healthy. Down down usually means no physical link or an administratively shut port paired with absent signal. Up down commonly means link signal exists while line protocol failed, such as keepalive or encapsulation mismatch on serial style links, or a speed and duplex problem on some media. Administratively down wording separates intentional shutdowns from faults. The brief table is the first screenshot every remote diagnosis requests.

show cdp neighbors lists directly connected Cisco discovery protocol neighbours with device identifier, local interface, remote port, capability, and platform. Neighbour evidence proves physical adjacency and device identity without trusting cable labels. A switch that should connect to another switch but lists a desktop exposes patching errors instantly. CDP runs at layer 2 and needs no IP reachability. Labs and mixed vendor sites also use LLDP neighbours under the analogous show lldp neighbors command. Absence of neighbours on a port with link light suggests discovery disabled, a non speaking peer, or a silent endpoint class.

Interface counters extend the brief view. show interfaces adds packet totals, errors, drops, resets, and last input or output times. Rising input errors on one port implicate cabling or optics. Output drops implicate congestion. Collisions on legacy half duplex links implicate duplex mismatch. Counters before and after a test convert impressions into rates. Engineers climb this ladder only as far as the symptom requires, which is why brief evidence comes first.

### Routing and addressing evidence

show ip route prints the routing table with codes marking connected, static, and dynamically learned sources. Gateway of last resort names the default route. Each entry carries prefix, mask, next hop or exit interface, and distance plus metric values in the bracket pair. Reading order follows longest prefix match in forwarding logic, not print order. A missing branch subnet with a present default route suggests summarisation to a default that the far side cannot return, or a static route typed toward the wrong next hop. Connected routes prove interface addressing only, never end to end health.

show running-config prints the active configuration including interfaces, addressing, VLAN membership, access lists references, and management settings. Selective output forms exist for section detail, such as interface sections and feature blocks, to keep answers readable. Running configuration differs from startup configuration saved for reboot. Changes live in running memory until written. Audits compare running state against intended state from the change record. Secrets appear masked in modern output, and raw exports still follow handling policy.

show ip interface adds per interface address, mask, helpers, and secondary addressing detail beyond the brief form. show arp and IPv6 neighbour views list resolved layer 3 to layer 2 mappings on routed devices, the router side counterpart of switch MAC tables. Helper address configuration explains DHCP across subnets when relays work. Each command expands one facet proven necessary by the brief summary rather than replacing it.

### Identity, switching tables, and version evidence

show version reports hardware model, software version and image name, configuration register, uptime, last restart reason, and serial numbers. Version evidence governs which features and command syntax apply. Uptime separates chronic instability from a device rebooted five minutes ago. Last restart reason codes such as power fail or reload by user shape the next question. Licence and memory summaries on larger platforms complete the identity picture. Photographing the front label plus pasting show version output closes identity arguments permanently.

show mac address-table lists learned MAC addresses with VLAN and port assignments, plus static entries. Dynamic entries age out. Static entries persist by design. Secure addresses appear tied to ports when port security applies. Troubleshooting uses the table to prove where a silent device last spoke and which VLAN owns it. Missing entry for an active device points at traffic patterns, table overflow, or a port security shutdown. Engineer guidance governs any clearing action because clearing tables causes controlled flooding storms on busy switches.

show vlan brief summarises VLANs, status, and member ports in access form. Trunk verification uses show interfaces trunk under engineer direction. Spanning tree state appears through show spanning-tree summaries when loops or blocked ports confuse symptoms. The entry level discipline is constant: run the read only command named by the engineer, paste full relevant output, change nothing, and state the time and device hostname beside evidence. Show fluency converts remote engineers into partners instead of frustrated dictators.

## How it works in practice

Collect the five standard readings from a lab switch over a console or secure shell session. Output heads are shown as text shapes for ticket practice.

```
Lab evidence session
show version
show ip interface brief
show cdp neighbors
show ip route
show mac address-table
show running-config interface gigabitethernet1/0/24
```

Version output confirms model, software train, and uptime before interpretation. Interface brief locates down ports. Neighbours prove physical partners. Route table explains subnet reachability at this device. MAC table placement proves VLAN and port for a known host. The interface running section proves addressing, switchport mode, and shutdown state for the suspect port. Five commands, five independent facts. Combined, they usually corner the fault before any configuration change is contemplated.

| Command | Question it answers | Key fields | Immediate use |
| --- | --- | --- | --- |
| show version | What device and software is this | Model, image, uptime, restart reason | Identity and feature checks |
| show ip interface brief | Which interfaces are up | Address, status, protocol | Dead port localisation |
| show cdp neighbors | Who is physically connected | Device, local port, remote port | Patching proof |
| show ip route | Where traffic goes next | Prefix, next hop, codes | Missing subnet diagnosis |
| show mac address-table | Where hosts were learned | MAC, VLAN, port, type | Stale or wrong VLAN placement |
| show running-config | What is configured now | Interface and feature sections | Change audit |

### Compare interface status with routing evidence

A `show ip interface brief` result can show whether an interface is administratively enabled and whether its line protocol is up. It cannot establish that the interface has the correct address, that a neighbour is reachable, or that a route exists beyond it. Follow the ticket's path: identify the host-facing port, confirm the expected VLAN or addressing context from approved records, and inspect the routing table for the destination prefix. The absence of that prefix is useful evidence, but it does not identify which routing protocol, gateway, or policy should supply it.

Use `show ip route` to record the best route the device currently knows and its next hop or exit interface. If the route is absent, compare with a known-good peer or the approved design and ask the routing owner to check the source advertisement and policy. If the route exists but traffic still fails, record the next hop and test the next boundary rather than adding a duplicate route. Check the return path too. Forward routing evidence alone does not establish that replies can return to the branch host.

Keep collection read-only unless a change is approved. A proposed route can redirect unrelated traffic or create asymmetry if its prefix and next hop are guessed. Save the command output with the device name, time, source host, and destination prefix. These fields let another technician reproduce the observation and compare it with a change record. Use version or neighbour commands only when they answer a specific question, such as confirming device identity or an adjacent connection, not as a substitute for the missing route evidence.

:::predict A change ticket says a branch host cannot reach a server subnet. The host-facing interface is up, but `show ip route` has no entry for the server prefix. What should the technician collect before suggesting a route change?
Record the exact interface and route outputs with the device identity and time, then verify the intended gateway and route source with the network owner. An up interface proves link state, not reachability to a remote subnet. Do not invent a static route from the destination alone; confirm the approved topology and return path first.
:::

:::warning Common pitfalls
- Interpreting a down port without checking administrative state in the brief output.
- Trusting cable labels over neighbour evidence.
- Reading route print order instead of longest prefix logic.
- Confusing running configuration with saved startup configuration.
- Clearing tables or changing settings without engineer direction.
:::

:::exam-lens Exam focus
- show ip interface brief is the first port health summary.
- CDP neighbours prove physical adjacency at layer 2.
- show ip route uses codes plus longest prefix match logic.
- show version fixes model, software, and uptime context.
- MAC tables tie hosts to VLAN and port.
:::

## Summary

- Read only show commands are safe evidence gathering.
- Brief summaries gate deeper interface detail.
- Neighbour evidence audits physical cabling claims.
- Running sections audit one interface at a time.
- Paste output with hostname and timestamp in tickets.
