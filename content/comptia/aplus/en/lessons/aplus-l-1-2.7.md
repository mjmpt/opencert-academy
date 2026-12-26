---
id: aplus-l-1-2.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.7]
lang: en
title: "Internet connection types and network types"
summary: "How fiber, cable, DSL, satellite, cellular and fixed wireless connections compare, and what LAN, WAN, PAN, MAN, WLAN and SAN mean, so you can recommend the right connection for a site."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.bluetooth.com/learn-about-bluetooth/tech-overview/
    title: "Bluetooth technology overview (Bluetooth SIG)"
    checked: 2026-11-24
    expect: ["bluetooth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A veterinary group has three sites: a city clinic, a suburban clinic and a farm-animal practice in a rural valley. Video calls with specialists freeze at the rural site, and the suburban clinic lost internet for a day when roadworks cut its only line. The owners ask you to compare connection options for each site and to explain why the rural site's "fast 100 Mbps satellite" still feels slow on calls.
:::

## What you need to know

### Internet connection types

**Fiber** (fiber to the premises) carries light over glass to an **ONT** at the site. It offers the highest speeds, often symmetrical (same upload and download), low latency and resistance to electrical interference. Availability is the main limit.

**Cable** uses the TV provider's coaxial network with a **cable modem** (DOCSIS). Download speeds are high; upload is usually lower; bandwidth is shared among neighbors, so evening speeds can drop.

**DSL** runs over telephone copper lines. Speed falls with distance from the provider's equipment. Many providers are retiring DSL in favor of fiber.

**Satellite**:
- **Geostationary (GEO)** satellites orbit about 36,000 km up. Signals travel a long way, giving latency of roughly 600 ms round trip, which hurts video calls and VPNs even at high bandwidth.
- **Low Earth orbit (LEO)** constellations orbit much lower, giving much lower latency, closer to wired connections. They need a clear view of the sky.
Rain and snow can degrade satellite signals.

**Cellular** (4G LTE, 5G) uses a mobile router or hotspot with a SIM. Useful for sites without wired options, temporary sites and **backup** links. Data caps and variable signal are the limits.

**Wireless ISP (WISP)** or fixed wireless uses directional antennas from a nearby tower. It needs line of sight and can be affected by weather and obstacles.

### Comparing connection types

| Type | Typical latency | Upload vs download | Main limits | Good fit |
|---|---|---|---|---|
| Fiber | Very low | Often symmetrical | Availability | Primary link where available |
| Cable | Low | Asymmetrical | Shared bandwidth | Primary link in towns |
| DSL | Low to medium | Asymmetrical | Distance, aging lines | Fallback where nothing better |
| GEO satellite | Very high | Asymmetrical | Latency, weather | Basic access in remote areas |
| LEO satellite | Low to medium | Asymmetrical | Sky view, cost | Rural primary link |
| Cellular 4G/5G | Low to medium | Varies | Signal, data caps | Backup and temporary sites |
| Fixed wireless | Low to medium | Varies | Line of sight | Rural and suburban areas |

### Bandwidth, throughput and latency

**Bandwidth** is the maximum capacity of a link. **Throughput** is what you actually get. **Latency** is the time a packet takes to travel, measured in milliseconds. **Jitter** is variation in latency. Real-time voice and video need low latency and low jitter more than they need high bandwidth. That is why a 100 Mbps GEO satellite link still makes calls freeze.

### Network types by scope

- **PAN (personal area network)**: devices around one person, such as Bluetooth headsets and watches.
- **LAN (local area network)**: one building or floor, usually Ethernet and Wi-Fi.
- **WLAN (wireless LAN)**: a LAN over Wi-Fi.
- **MAN (metropolitan area network)**: a city-wide network, for example connecting campuses.
- **WAN (wide area network)**: connects distant sites; the internet is the largest WAN.
- **SAN (storage area network)**: a dedicated network that gives servers block-level access to shared storage.

### Redundancy

Business sites often combine two different connection types from different providers, for example fiber plus 5G, on a router that supports **failover**. Different physical paths matter: two lines in the same trench fail together.

### Metered connections and cost

Cellular and some satellite plans have data caps or charge for extra data. Windows lets you mark a connection as **metered** under **Settings > Network & internet**, which limits background downloads such as updates. Mark failover and hotspot connections as metered so a long outage does not consume the whole allowance on updates and cloud sync. Business plans also differ in **service level agreements**: a business fiber line may promise repair within hours, while a consumer line may take days. For sites that cannot work offline, such as a clinic with cloud records, the SLA and a second link matter more than the headline speed. Ask providers for the expected repair time and whether a static public IP address is included, because VPN and some remote access setups need one.

### Checking what you are paying for

When users complain about speed, test with a wired connection to the router first, so Wi-Fi does not hide the real link speed. Repeat at several times of day and record the results. If the wired results are well below the contracted speed, open a ticket with the ISP and include the test data.

## How it works in practice

Recommendations for the vet group:

```text
City clinic:     Fiber 500/500 primary + 5G router as failover
Suburban clinic: Cable 300/30 primary + 5G failover (roadworks outage)
Rural practice:  Replace GEO satellite with LEO satellite (latency for video calls)
                 + 4G failover if signal allows
All sites:       Router with dual WAN, health checks, alerts on failover
```

Measure before and after. A ping test shows the latency difference:

```text
C:\> ping -n 10 8.8.8.8
GEO satellite:  Average = 640ms
LEO satellite:  Average = 45ms
```

Run a speed test at different times of day, and check upload speed, because video calls and cloud backups depend on it. Record results in the ticket.

The figures in the ping example are observations for the scenario, not a promise that every provider or satellite link will produce those numbers. Use repeated tests from the same wired device and record the time, destination and connection in use. A single result can be affected by the route or a temporary condition. Compare the pattern and the users' actual task: a call that freezes at the remote site may be suffering from high delay or variable delay even when a speed test reports ample download capacity. Ask whether upload or jitter also changes during the call before recommending a plan based only on the advertised rate.

Connection selection starts with constraints. At the city clinic, check whether fiber reaches the building and whether its service terms fit a clinic that relies on cloud records. At the suburban clinic, the roadworks event shows why a backup should use a different physical path. If both services follow the same trench or pole route, a single cut can defeat both. At the rural practice, compare the available satellite options and cellular signal at the actual dish and router locations. A theoretical coverage map does not replace checking the site. Ask the provider about data limits, expected repair times and any address requirements needed by the clinic's remote services.

Network scope describes what is connected, not the internet provider technology. The clinic's Ethernet and Wi-Fi devices form local networks. The wireless portion is a WLAN. A Bluetooth headset around one clinician is a PAN. A connection between the city and suburban clinics is part of a WAN. A SAN is a dedicated storage network, which is different from the user LAN and from a network attached storage appliance. Keeping these meanings separate helps when a ticket says “the network is down”: clarify whether the user means a local wireless connection, an internet circuit, a site-to-site connection or access to shared storage.

### Diagnostic exercise: rural call quality

The rural clinic reports that calls freeze although its plan advertises 100 Mbps. The technician records these observations from a wired laptop during a call:

| Evidence | GEO satellite path | Alternate LEO test |
|---|---:|---:|
| Download test | 96 Mbps | 88 Mbps |
| Ten-ping average to the same destination | 640 ms | 45 ms |
| User report during the test | Long pauses and delayed replies | Conversation is more responsive |

The throughput values are similar, while the observed round-trip delay and user experience differ substantially. That supports investigating latency as a contributor rather than treating download bandwidth as the sole measure. Confirm the route and repeat the comparison at another time. Check sky visibility and service terms for the LEO option, then make the recommendation with the clinic's cost, data and backup needs in view. If the alternate path is selected, test a real call and cloud-record access before closing the ticket. Keep the results attached to the site record so later complaints can be compared under similar conditions.

:::predict What evidence best explains why the advertised 100 Mbps GEO service still produces delayed conversation, and what should the technician validate before recommending a change?
The GEO test shows much higher round-trip delay despite similar download throughput, which fits the reported pauses. Repeat comparable measurements, then validate the alternate service at the site, including sky view, data and service constraints, and an actual call.
:::

:::warning Common pitfalls
- **Choosing by download speed alone.** Upload, latency and jitter decide call quality.
- **Two links on the same path.** One cut takes both down.
- **Ignoring data caps on cellular backup.** A failover that runs for days can exhaust the plan.
- **Placing a satellite dish with a blocked sky view.** Trees and buildings cause drop-outs.
- **Confusing a SAN with NAS.** A SAN is a storage network; a NAS is a file-sharing device on the LAN.
:::

:::exam-lens Exam focus
- Compare fiber, cable, DSL, satellite (GEO and LEO), cellular and fixed wireless.
- Explain bandwidth, throughput, latency and jitter and why they matter for applications.
- Identify PAN, LAN, WLAN, MAN, WAN and SAN.
- Recommend primary and backup connections for a site.
:::

## Summary

- Fiber is fastest and often symmetrical; cable and DSL are asymmetrical.
- GEO satellite has high latency; LEO satellite reduces it.
- Cellular and fixed wireless suit backup and rural sites.
- Network types range from PAN to WAN, plus SAN for storage.
- Use diverse connections from different providers for redundancy.
