---
id: aplus-l-1-2.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.2]
lang: en
title: "Networking hardware: switches, routers, access points, firewalls and more"
summary: "What each common network device does, at which layer it works, and how to choose between switches, routers, access points, firewalls, PoE, patch panels and modems in a small or medium office."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair Task Force"
    checked: 2026-11-24
    expect: ["power"]
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A dental practice is moving into a new building with 20 PCs, 6 IP phones, 4 ceiling Wi-Fi access points, 3 security cameras and an x-ray workstation. The owner received a quote listing "a managed PoE switch, a firewall, a patch panel and a cable modem" and asks you what each item does and whether they need all of it. You need to explain each device in plain words and confirm the design makes sense.
:::

## What you need to know

### Switches

A **switch** connects devices on the same local network. It learns the **MAC address** of each device by reading incoming frames and sends each frame only to the port where the destination lives. That makes it more efficient and private than the old **hub**, which repeated every signal to every port. Switches work at layer 2 (data link) of the OSI model.

- **Unmanaged switches** are plug-and-play with no configuration. Fine for a home or a desk.
- **Managed switches** add a web or command-line interface, **VLANs** (IEEE 802.1Q) to separate traffic, port security, monitoring (SNMP), link aggregation and quality of service for voice. Offices with phones and cameras should use managed switches.
- **Layer 3 switches** can also route between VLANs.

### Power over Ethernet

**PoE** sends power and data over the same Ethernet cable, so access points, phones and cameras need no power adapter. Standards include IEEE 802.3af (PoE), 802.3at (PoE+) and 802.3bt (higher power, using all four pairs). The switch has a total **PoE budget** in watts; adding devices beyond the budget leaves some unpowered. If the switch lacks PoE, a **PoE injector** can power a single device.

### Routers

A **router** connects different networks and forwards packets based on IP addresses (layer 3). In a small office, the router connects the internal network to the ISP and usually performs **NAT** so many private addresses share one public address. Home "routers" combine a router, switch, access point, firewall and DHCP server in one box.

### Access points

A **wireless access point (AP)** connects Wi-Fi clients to the wired network. Business APs are mounted on ceilings, powered by PoE and often managed centrally by a **wireless LAN controller** or a cloud dashboard that handles channels, power and roaming.

### Firewalls

A **firewall** filters traffic based on rules: source, destination, port, protocol and, in **next-generation firewalls (NGFW)**, the application and user. It sits between the internet and the internal network, and can also separate internal zones, for example keeping cameras away from the x-ray workstation. Many small-office firewalls also act as the router and VPN gateway.

### Other hardware

- **Patch panel**: a passive panel where building cables terminate. Short patch cables connect panel ports to switch ports, keeping the rack tidy and making moves easy.
- **Modem / ONT**: a **cable modem** converts the ISP's coax signal; a **DSL modem** uses phone lines; an **optical network terminal (ONT)** terminates fiber. All hand off Ethernet to the router.
- **Network interface card (NIC)**: the adapter in each device, wired or wireless.
- **Software-defined networking (SDN)**: separates the control logic from the devices so a central controller configures the network.

### Comparison

| Device | OSI layer | What it uses to decide | Main job |
|---|---|---|---|
| Hub (legacy) | 1 | Nothing | Repeats signals to all ports |
| Switch | 2 | MAC addresses | Connects devices on a LAN |
| Router | 3 | IP addresses | Connects networks |
| Access point | 2 | MAC addresses | Bridges Wi-Fi to Ethernet |
| Firewall | 3 to 7 | Rules on addresses, ports, apps | Filters traffic |
| Modem / ONT | 1 to 2 | Provider signal | Connects to the ISP |

### Cabling the rack and choosing ports

The devices above meet in a rack, and small choices there decide how easy the network is to run. Label both ends of every cable and every patch panel port with the same identifier, and keep a port map that shows which wall jack connects to which switch port and VLAN. Use short patch cables in colors that mean something, such as blue for data, yellow for voice and red for uplinks. Uplinks between the switch and the firewall should run at the highest speed both support, often 10 Gbps over SFP+ modules on business gear. Leave spare ports and PoE capacity for growth. Place the modem or ONT, firewall and switch on a UPS so a short power cut does not drop phones and cameras. Finally, back up the configuration of every managed device after each change. When a switch fails, a saved configuration turns a day of rework into a fifteen-minute swap.

## How it works in practice

For the dental practice:

```text
Internet (cable) -> cable modem -> firewall/router -> 48-port managed PoE switch -> patch panel -> wall jacks
                                                       |-- VLAN 10 staff PCs
                                                       |-- VLAN 20 voice (phones, PoE)
                                                       |-- VLAN 30 cameras (PoE)
                                                       |-- VLAN 40 guest Wi-Fi (APs, PoE)
```

Check the PoE budget: 4 APs at about 15 W, 6 phones at about 5 W and 3 cameras at about 10 W need roughly 120 W. Choose a switch with a budget above that, with margin for growth. The firewall routes between VLANs and blocks guest Wi-Fi from staff systems.

To confirm a link and speed on a Windows PC:

```text
PS> Get-NetAdapter | Select-Object Name, Status, LinkSpeed
Name      Status  LinkSpeed
Ethernet  Up      1 Gbps
```

### Check the quote against the floor plan

The supplier offers a 48-port switch with a shared PoE budget of 125 W. Each device in this plan has a dedicated cable. Count 20 PCs, 6 phones, 4 access points, 3 cameras and the x-ray workstation. That uses 34 ports. Reserve one more for the link to the firewall. The patch panel labels where the cables terminate. It does not supply another set of switch ports.

:::predict The owner wants a fifth access point rated at 15 W. Can you approve it because 13 ports are still free?
The new load would be about 135 W. The quoted switch would be 10 W short even before allowing for peak demand. A spare socket solves only the physical connection. Have the supplier quote a suitable power budget and confirm the limit on each powered port.
:::

Before accepting the installation, map a camera jack and a phone jack to their respective switch ports. Confirm that both devices receive power and land in the intended VLAN. Record the observed power draw alongside the design allowance so a future technician can evaluate another request.

:::warning Common pitfalls
- **Buying an unmanaged switch for phones and cameras.** No VLANs or QoS means voice quality and security suffer.
- **Ignoring the PoE budget.** Devices fail to power up or reboot randomly when the budget is exceeded.
- **Confusing a modem with a router.** A modem connects to the ISP; it does not provide the local network features.
- **Leaving a consumer router's default admin password.** Change it and update firmware on day one.
- **Patching devices straight into the switch.** Without a patch panel, moves and troubleshooting become messy.
:::

:::exam-lens Exam focus
- Identify what each device does: switch, router, AP, firewall, patch panel, PoE switch or injector, modem, ONT, NIC.
- Choose managed or unmanaged switches for a scenario.
- Explain PoE standards and the PoE budget.
- Know where a firewall fits and what an NGFW adds.
:::

## Summary

- Switches connect devices with MAC addresses; routers connect networks with IP addresses.
- Managed switches add VLANs, QoS and monitoring.
- PoE powers APs, phones and cameras; watch the budget.
- Firewalls filter traffic; NGFWs understand applications and users.
- Patch panels and modems or ONTs complete the small-office design.
