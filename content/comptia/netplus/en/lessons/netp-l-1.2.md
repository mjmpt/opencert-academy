---
id: netp-l-1.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: en
title: "Networking devices and appliances"
summary: "Routers, switches, firewalls, access points, load balancers, proxies and other appliances, what each does and where it sits."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/router
    title: "Router (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["router"]
  - url: https://csrc.nist.gov/glossary/term/switch
    title: "Switch (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["switch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Branch expansion replaces flat hubs with managed switching and firewalls
A company moves into a new floor with 60 desks, a meeting room, a guest Wi-Fi requirement and a small web application hosted on two servers. The network technician receives a quote listing a router, a core switch, four access switches, two firewalls, wireless access points, a controller and a load balancer. The office manager asks why so many boxes are needed. The technician has to explain what each device does, at which layer it works and what happens if it is left out.
:::

## Compare routers, switches, firewalls, APs, and load balancers

### Switches

A switch connects devices inside one network. A Layer 2 switch learns the source MAC address of each incoming frame, stores it in the **MAC address table** (also called the CAM table) against the port, and forwards later frames only to the port where the destination MAC lives. Unknown destinations and broadcasts are flooded out all ports in the VLAN. Each port is its own collision domain, so modern full-duplex switched Ethernet has no collisions.

- **Managed switches** support VLANs, spanning tree, port security, SNMP and remote CLI. **Unmanaged** switches are plug-and-play with no configuration.
- **Layer 3 (multilayer) switches** also route between VLANs in hardware, using switch virtual interfaces (SVIs).
- **PoE switches** supply power to phones, cameras and access points over the same twisted pair.
- **Access, distribution and core** describe roles: access switches face users, distribution aggregates them, core moves traffic fast between distribution blocks.

### Routers

A router connects different IP networks and forwards packets using its routing table (see the routing lessons). It is the default gateway for the hosts behind it. Edge routers connect a site to an ISP and usually perform Network Address Translation (NAT). Routers separate broadcast domains: a broadcast does not cross a router.

### Firewalls

A firewall allows or denies traffic by policy. A **stateless** packet filter judges each packet alone using source, destination and port. A **stateful** firewall tracks connections and automatically allows return traffic. A **next-generation firewall (NGFW)** adds application awareness, user identity, intrusion prevention and TLS inspection. NIST describes a firewall as a gateway that limits access between networks according to local security policy. Firewalls come as hardware appliances, virtual machines, host-based software and cloud services.

### Wireless access points and controllers

An **access point (AP)** bridges Wi-Fi clients to the wired network at Layer 2. A **wireless LAN controller (WLC)** centrally configures many lightweight APs, handles roaming and radio resource management. **Autonomous** APs are configured one by one. Cloud-managed APs are configured from a vendor's cloud dashboard. APs are usually powered by PoE.

### Load balancers

A load balancer spreads client requests across several servers, checks their health and removes failed ones from rotation. It presents one virtual IP address (VIP) to clients. Layer 4 balancers decide by IP and port, Layer 7 balancers can look at HTTP headers, URLs and cookies, and terminate TLS. Algorithms include round robin, least connections and weighted distribution. Session persistence (sticky sessions) keeps one user on one server.

### Proxies and reverse proxies

A **forward proxy** sits between users and the Internet, can cache and filter, and hides internal addresses. A **reverse proxy** sits in front of servers, accepting client connections on their behalf and offering caching, TLS termination and protection. Proxies work at Layer 7.

### Intrusion detection and prevention

An **IDS** inspects copies of traffic and alerts. An **IPS** sits in line and can drop malicious traffic. Detection is by signature or by anomaly. A network-based sensor is fed by a SPAN port or tap.

### Other appliances

| Appliance | Purpose |
|---|---|
| Modem | Converts between the provider medium (cable, DSL, fiber ONT) and Ethernet |
| Repeater / extender | Regenerates or relays a signal |
| Hub | Obsolete Layer 1 device that repeats to all ports |
| VPN concentrator / gateway | Terminates remote-access and site-to-site VPN tunnels |
| Network storage (NAS, SAN) | File-level (NAS) or block-level (SAN) storage on the network |
| Media converter | Joins copper and fiber |
| VoIP phone, camera, printer | Endpoints that need addresses, VLANs and PoE |

## Position each appliance in the right enterprise tier

The new floor can be built like this:

```
Internet --- ISP modem --- [Firewall pair] --- [Core L3 switch] --- [Access switch x4] --- desks, APs
                                |                      |
                          DMZ: [Load balancer] ---- web server 1, web server 2
```

1. The **firewall** is the only connection to the ISP and enforces policy. Staff VLAN 10 may browse out, guest VLAN 30 can only reach the Internet, and the DMZ only accepts TCP 443 from outside.
2. The **core Layer 3 switch** holds the gateway address for each VLAN (SVI), so inter-VLAN traffic never needs the firewall unless policy requires it.
3. **Access switches** with PoE power desk phones and the four APs.
4. The **WLC or cloud dashboard** pushes the same SSIDs to all APs.
5. The **load balancer** gives the web app one VIP, `203.0.113.10`, and checks `/health` on both servers.

A few lines of Cisco-style configuration show a Layer 3 switch routing between two VLANs. The syntax differs by vendor but the idea is portable.

```
interface vlan 10
 ip address 10.10.10.1 255.255.255.0
interface vlan 30
 ip address 10.10.30.1 255.255.255.0
ip routing
```

To check how the switch has learned hosts you would use `show mac address-table`:

```
Vlan    Mac Address       Type        Ports
10      00aa.bb11.2233    DYNAMIC     Gi1/0/5
10      00aa.bb11.4455    DYNAMIC     Gi1/0/7
30      00aa.bb99.0001    DYNAMIC     Gi1/0/22
```

### Choosing the device

| Need | Use | Layer |
|---|---|---|
| Connect many hosts in one network | Switch | 2 |
| Connect different networks or the ISP | Router | 3 |
| Allow or block by policy | Firewall | 3 to 7 |
| Wi-Fi coverage | Access point (with controller) | 2 |
| Spread load and health check | Load balancer | 4 or 7 |
| Hide users, cache or filter web | Proxy | 7 |
| Detect or block attacks | IDS or IPS | 3 to 7 |

Before purchasing new rack hardware, document whether the site needs dedicated out-of-band management, inline PoE budgets for APs and phones, and redundant power supplies to avoid single points of failure.

:::predict Which device inspects Layer 7 application payloads and maintains stateful session tables across zones?
A next-generation firewall (NGFW) tracks active sessions and inspects application-layer traffic, unlike a Layer 2 switch that forwards by MAC address.
:::

:::warning Avoid deploying Layer 2 switches where routing boundaries are needed
- **Using a hub or an unmanaged switch where VLANs are needed.** Unmanaged switches cannot tag or separate traffic.
- **Treating the firewall as the only security.** Segment inside the network too.
- **Putting an IDS where it cannot see traffic.** An IDS needs a mirror port or tap on the path it must watch.
- **Single points of failure.** One firewall, one core switch or one load balancer takes the whole site down. Deploy pairs.
- **Confusing forward and reverse proxies.** Forward serves clients going out, reverse protects servers coming in.
- **Forgetting PoE budget.** A switch has a total power limit. Count watts for phones, cameras and APs.
:::

:::exam-lens Match appliances and deployment roles to business requirements
- Select the correct appliance for a requirement and name its OSI layer.
- Distinguish stateless, stateful and next-generation firewalls.
- Know the difference between IDS (alert) and IPS (block), and a forward versus reverse proxy.
- Explain what a controller adds to access points and what a Layer 3 switch adds to a Layer 2 switch.
- Explain how a load balancer improves availability.

Key takeaways:

- Switches connect hosts within a network by MAC address, routers connect networks by IP address.
- Firewalls enforce policy, and stateful and next-generation types track connections and applications.
- Access points extend the LAN over radio and controllers manage many of them.
- Load balancers share requests and remove failed servers using health checks.
- Proxies work at Layer 7, and IDS detects while IPS blocks inline.
:::
