---
id: acnt-l-2.1
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-2.1]
lang: en
title: "The OSI model layer by layer"
summary: "OSI has seven layers from physical bits to application services. Layers 1 to 3 deliver across media, links and networks. Layer 4 adds ports; layers 5 to 7 handle sessions, format and services. Hubs, switches and routers sit at layers 1, 2 and 3. Test from the bottom up and stop at the first failure."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A user reports that the browser shows a certificate error, yet email works and a ping to the server succeeds. A junior tech wants to start replacing cables. The senior tech stops the swap and walks the OSI layers aloud: physical link is up, frames arrive, routing works, the session establishes, so the fault lives at the presentation or application layer, exactly where certificate validation sits. The layer walk turns a vague symptom into a short fault list.
:::

## What you need to know

### The seven layers and their units

The OSI model stacks seven layers, each with one job and one unit of data. Layer 1 physical moves bits on the medium. Layer 2 data link frames those bits for one local link and adds MAC addresses and the frame check sequence. Layer 3 network routes packets using IP addresses. Layer 4 transport segments data into TCP or UDP flows with port numbers. Layer 5 session manages conversations between applications. Layer 6 presentation formats, encrypts and compresses data. Layer 7 application provides the service the user sees, such as HTTP, DNS or file transfer. A mnemonic by first letter helps recall order: Please Do Not Throw Sausage Pizza Away, running bottom up from physical to application. Exam questions rarely ask you to recite the rhyme. They give a symptom, device or protocol and ask which layer owns it. The unit names are the giveaway in many stems: bits, frames, packets, segments and data. If the stem says frames and MAC addresses, it is layer 2 before any other clue is needed.

### Layers 1 to 3: delivery across links and networks

The bottom three layers get data from one host to another across media and networks. Layer 1 defines electrical, optical and radio signals, connectors, voltages and bit timing, plus hubs and repeaters that repeat bits without understanding them. Layer 2 defines framing on a single link. Ethernet switches live here, forwarding frames by destination MAC and learning source MAC locations. VLANs also operate at layer 2, carving one switch into separate broadcast domains. Layer 3 defines logical addressing and routing. Routers and multilayer switches forward packets by IP address, pick paths with routing tables, and fragment when a link demands it. The troubleshooting payoff is order: test layer 1 first, because no cable means no bits, then layer 2 link and VLAN settings, then layer 3 addressing and routes. Most everyday faults live in layers 1 to 3, which is why the bottom up habit fixes so many tickets before application teams get involved.

### Layers 4 to 7: transport and application work

Layer 4 transport adds port numbers so one host can run many conversations, and TCP adds reliability with sequencing and retransmission while UDP trades reliability for low delay. Layer 5 session sets up, manages and tears down dialogs, the layer a login session belongs to. Layer 6 presentation translates formats, encodes characters and applies encryption such as TLS, which is why certificate faults sit here or at layer 7. Layer 7 application is where protocols such as HTTP, DNS, DHCP, FTP and SSH serve the user directly. Firewalls and proxies often work at layer 7, inspecting payloads instead of headers alone. Exam stems mention session tokens, encryption format and character encoding as layer hints. The practical habit mirrors layer 1 work: when lower layers pass their tests, move up one layer at a time. A working ping proves layers 1 to 3 for that path. A failed port connection points at layer 4. A certificate warning with a working connection points at layers 6 and 7.

### Devices and protocols by layer

Map each device to the highest layer it understands. A hub repeats bits and understands nothing, so it is layer 1. A switch forwards frames by MAC and is layer 2, unless it also routes, which makes it multilayer and active at layer 3 as well. A router forwards packets by IP and is layer 3. A stateful firewall tracks transport sessions and works mainly at layer 4, while an application firewall or proxy inspects layer 7 content. Protocols follow the same map: Ethernet and WiFi at layers 1 and 2, IP and ICMP at layer 3, TCP and UDP at layer 4, TLS largely at layers 5 and 6 in practice, and HTTP, DNS, DHCP, FTP, SSH and LLDP at layer 7. When a stem asks why a switch cannot stop a broadcast between VLANs, the layer answer is that the switch is a layer 2 device and VLAN boundaries need layer 3. When a stem asks which device can block one application while allowing another on the same port, the layer 7 answer wins.

## How it works in practice

The senior tech writes the layer checks in ticket order. Each line is a test that either passes and clears layers below it, or fails and stops the search there.

```text
Layer walk for browser certificate ticket
 L1 physical : link light on, cable tested -> pass
 L2 data link: switch port in right VLAN, MAC learned -> pass
 L3 network  : ping to server succeeds, route present -> pass
 L4 transport: TCP connection to port 443 opens -> pass
 L6/L7      : certificate name mismatch warning -> fault here
Stop rule: first failing layer owns the fault.
Next step: check server certificate name and expiry,
not the cabling plant.
```

The walk cleared physical, link, network and transport layers with four cheap tests. Only the certificate complaint remained, which lives at the presentation and application layers. The ticket then went to the server team with evidence instead of a request to recable the floor. This is the exam pattern in real dress: each symptom maps to a layer, and the lowest layer that fails is where the fault sits.

### Comparison

| Layer | Job | Unit | Example |
| --- | --- | --- | --- |
| 1 Physical | Move bits on the medium | Bits | Cables, radio signal, hubs |
| 2 Data link | Frame data on one link | Frames | Ethernet, WiFi, switches, VLANs |
| 3 Network | Route packets between networks | Packets | IP, ICMP, routers |
| 4 Transport | End to end conversations | Segments or datagrams | TCP and UDP with ports |
| 5 Session | Manage dialogs | Data | Login sessions |
| 6 Presentation | Format and encrypt | Data | TLS encoding |
| 7 Application | Serve the user | Data | HTTP, DNS, DHCP, SSH |

Unit names and device types are the fastest layer clues in a stem. Match the clue first, then confirm with the job description.

:::warning Common pitfalls
- Starting at the application when the link light is dark, which skips layer 1 evidence.
- Calling switches layer 3 devices because they forward quickly.
- Blaming routing for a certificate name mismatch that lives at layers 6 and 7.
- Reciting layer names without linking each one to its unit and devices.
- Forgetting that a multilayer switch works at layer 2 and layer 3 at once.
:::

:::exam-lens Exam focus
- Name each layer job, unit and typical device or protocol.
- Map a symptom to the lowest failing layer.
- Distinguish layer 2 forwarding by MAC from layer 3 forwarding by IP.
- Place TLS, ports and sessions at their model layers.
:::

:::predict A laptop has link, reaches its default gateway, and completes TCP to a web server, but the browser rejects the certificate name. Which OSI area should be investigated first, and why?
Investigate presentation and application behavior first. Link, network reachability, and transport setup have succeeded, while certificate identity validation occurs above transport.
:::

## Summary

- OSI has seven layers from physical bits to application services.
- Layers 1 to 3 deliver across media, links and networks.
- Layer 4 adds ports; layers 5 to 7 handle sessions, format and services.
- Hubs, switches and routers sit at layers 1, 2 and 3.
- Test from the bottom up and stop at the first failure.
