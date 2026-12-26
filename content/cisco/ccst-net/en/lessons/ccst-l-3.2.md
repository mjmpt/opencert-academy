---
id: ccst-l-3.2
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-3.2]
lang: en
title: "Wi-Fi, cellular, and wired technologies"
summary: "Differentiate Wi-Fi, cellular, and wired network technologies including 802.11 bands, copper, fiber, and sources of interference."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
  - url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
    title: "Capturing Live Network Data (Wireshark User Guide)"
    checked: 2026-12-09
    expect: ["Capturing live network data", "capture engine", "network interfaces"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A warehouse tablet moves fast on the loading dock Wi-Fi, crawls near the microwave oven in the break room, and works perfectly on cellular data outside the building. The office desktop beside the tablet never changes speed because it rides a cable. Same organisation, three technologies, three behaviours. Wired Ethernet isolates traffic in a cable. Wi-Fi shares radio spectrum with neighbours and appliances. Cellular rides a carrier network built for mobility across wide areas. The exam expects band knowledge, interference awareness, and a clear statement of where each technology earns its place.
:::

## What you need to know

### Wired copper and fibre strengths

Twisted pair Ethernet gives a private guided path between endpoints. Signal stays inside the cable, interference pickup is limited by twisting and shielding choices, and switched full duplex links avoid collisions between stations. Speed negotiation is visible in interface settings. Fibre extends wired advantages over distance and between buildings with immunity to electrical noise. Wired faults tend to be binary and local: link or no link, errors from damaged cable, or a patch panel mistake. That predictability is why servers, printers, and access points themselves prefer wired uplinks.

Wired limits are physical. Cables must reach devices, runs have distance ceilings, and dropped cables in public areas get damaged or disconnected. Moving a desk means moving a drop or adding a switch. Mobility is zero. Cost per drop rises when buildings are old or access is awkward. None of those limits matter for a fixed server. All of them matter for a handheld scanner, a visitor laptop, or a camera mounted where nobody will pull cable.

Latency on healthy wired Ethernet is low and steady. Queuing at switch ports under congestion is the usual variable. Jitter stays small compared with contended radio. For voice quality, file transfers, and virtualisation traffic, wired paths provide the stable baseline against which wireless results are judged. A help desk rule follows: prove the service on wired first when a device offers both options, then debug the radio path with a known good application state.

### Wi-Fi bands, channels, and interference

Wi-Fi operates under IEEE 802.11. The 2.4 GHz band offers longer range and better wall penetration with fewer channels that overlap in practice, leaving only a small set of non overlapping channels for a clean design, commonly 1, 6, and 11 in regulatory domains that permit them. The 5 GHz band offers more channels and wider channels for higher rates with shorter effective range. The 6 GHz band adds fresh spectrum for Wi-Fi 6E generation devices with wide channels and short range suited to dense rooms. Band steering can move capable clients to faster bands automatically.

Interference sources differ by band. The 2.4 GHz band shares space with microwave ovens, Bluetooth, cordless phones, and neighbouring networks. Crowded apartment channel plans explain slow evening Wi-Fi that recovers at noon. The 5 GHz band faces radar avoidance rules on some channels and shadowing by walls and metal. Signal strength alone misleads: a strong but congested channel delivers low throughput. Channel utilisation, retry rates, and client count belong in wireless evidence alongside signal bars.

Wireless capacity is shared and half duplex in effect. One access point serves associated clients in turn, and every client transmission can be heard by others. Rate adaptation drops modulation speed as signal quality falls, protecting the link at the cost of airtime. A distant client at a low rate consumes disproportionate airtime for everyone nearby. Placement matters more than transmit power contests between neighbouring access points. A site survey mindset beats guesswork for chronic wireless complaints.

### Cellular networks for wide area mobility

Cellular service uses licensed spectrum through carrier base stations and a core network designed for movement between cells. Generations named 4G LTE and 5G NR trade coverage, speed, and latency for device classes. A phone, tablet, vehicle router, or backup router link can reach the internet and VPNs anywhere coverage exists. Cellular is a WAN technology from the campus viewpoint. It pays per subscription and depends on carrier coverage, congestion, and data policies rather than building owners.

Cellular wins for field staff, vehicles, pop up sites, failover routers, and Internet of Things devices that must report from scattered locations. It loses on cost at scale, indoor coverage in shielded buildings, and latency consistency compared with wired fibre. Signal boosters and external antennas change building cases. Dual WAN routers can fail broadband traffic over to cellular automatically. Tickets must state whether traffic rode Wi-Fi, Ethernet, or cellular before anyone declares the application slow.

Security scope follows technology. Cellular paths traverse carrier infrastructure outside organisational control until traffic reaches a VPN gateway or cloud service. WPA protects Wi-Fi associations. Cellular encryption protects the radio link to the carrier. Organisational confidentiality still needs TLS or VPN across either wireless option. Wired ports need 802.1X or physical control for equivalent access discipline. Technology choice and security layer must never be conflated in exam answers.

## How it works in practice

Compare technologies from one Windows laptop by forcing a wired test, a Wi-Fi test, and a cellular hotspot test against the same server. Record interface and rate each time.

```
Windows interface check
netsh wlan show interfaces
ipconfig

Linux radio check
ip link show
iw dev wlan0 link

Test pattern
Wired: file copy timer to server
Wi-Fi near access point: repeat timer
Wi-Fi beside microwave oven: repeat timer
Cellular hotspot: repeat timer
```

Wi-Fi provider changes with location and appliance activity, while wired results stay flat. iw dev output on Linux shows signal and transmit rate for the associated access point. A cellular hotspot test proves application health independent of building networks. When only the break room Wi-Fi position fails, interference and channel congestion move to the top of the list. When every technology fails to one server, the server or its path owns the fault.

| Technology | Scope | Sharing behaviour | Best fit |
| --- | --- | --- | --- |
| Wired Ethernet copper | LAN | Private switched path | Fixed desktops and servers |
| Fibre | LAN, CAN, WAN | Private guided path | Backbones and long runs |
| Wi-Fi 802.11 | WLAN | Shared radio airtime | Mobile clients in a building |
| Cellular | WAN | Carrier shared network | Field and failover links |

:::predict Evidence: the warehouse tablet slows beside the break room microwave on Wi-Fi, works on cellular outside, and the nearby wired desktop remains steady. Which path should the technician investigate first?
Investigate the tablet's Wi-Fi band, channel, and local radio conditions first. The cellular result shows the task can work through another access path, and the wired desktop provides a steady local comparison. Record the tablet's location, band, channel, signal, and time, then repeat the same task on Ethernet if available. The pattern supports a wireless-path hypothesis but does not yet identify a specific access point setting.
:::

:::warning Common pitfalls
- Calling cellular service a WLAN because no cable is visible.
- Trusting signal bars without channel utilisation or retry evidence.
- Expecting 2.4 GHz range with 6 GHz speed in the same room.
- Blaming the application before a wired baseline test exists.
- Raising access point power into neighbours and worsening congestion.
:::

:::exam-lens Exam focus
- Wired links are private, guided, and steady.
- 2.4 GHz travels farther. 5 GHz and 6 GHz offer capacity and channels.
- Microwaves, Bluetooth, and neighbouring networks disturb 2.4 GHz.
- Cellular is carrier WAN mobility with subscription cost.
- Prove services on wired before debugging radio paths.
:::

## Summary

- Technology determines interference, sharing, mobility, and cost together.
- Band choice trades range against channel capacity.
- Voice and bulk traffic prefer wired or clean 5 GHz cells.
- Evidence includes rate, signal, channel, and location.
- A baseline wired test isolates application health quickly.
