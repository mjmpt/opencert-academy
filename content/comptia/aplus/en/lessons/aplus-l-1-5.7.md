---
id: aplus-l-1-5.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.7]
lang: en
title: "Troubleshooting wired and wireless networks"
summary: "How to diagnose no connectivity, limited connectivity, slow speeds, intermittent drops, IP conflicts, port flapping, high latency and Wi-Fi coverage problems using a layered approach and standard tools."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/pathping
    title: "pathping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["pathping"]
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A call center has three network tickets. A row of six PCs lost network access after cleaners moved desks overnight. A supervisor's laptop says "No internet, secured" on Wi-Fi and has an address starting 169.254. And agents across the floor complain that calls break up every afternoon. Network problems feel the same to users ("internet is down"), so you need a structured approach to separate cabling, addressing, wireless and capacity problems.
:::

## What you need to know

### Work through the layers

Start at the physical layer and move up:

1. **Physical**: link lights, cables, switch ports, Wi-Fi signal.
2. **Addressing**: IP address, mask, gateway, DNS (`ipconfig /all`).
3. **Local reachability**: ping the default gateway.
4. **Remote reachability**: ping an external IP address.
5. **Name resolution**: resolve a name with `nslookup`.
6. **Application**: test the specific service (website, VPN, VoIP).

The step where it fails tells you where to look.

### Common symptoms

| Symptom | Likely causes |
|---|---|
| No link light, "Network cable unplugged" | Cable, wall jack, patch cable, switch port disabled |
| APIPA address (169.254.x.x) | DHCP server unreachable, scope full, VLAN wrong, DHCP relay missing |
| "Duplicate IP address" warning | Static address inside DHCP scope, two statics the same |
| Can ping IPs but not names | DNS server wrong or down |
| Slow transfers | Duplex mismatch, 100 Mbps negotiation, congestion, Wi-Fi signal |
| Intermittent drops | Damaged cable, port flapping, interference, roaming problems, power saving on the NIC |
| High latency and jitter | Congested links, busy Wi-Fi, ISP issues; affects calls and video |
| Limited Wi-Fi range or dead zones | AP placement, obstacles, low power, wrong band |
| Cannot join Wi-Fi | Wrong password, security mismatch, MAC filter, out of DHCP addresses |

### Wireless specifics

Check signal strength and quality, the band and channel in use, interference from neighbors and devices, the number of clients per AP, and whether the client roams to a nearer AP. Afternoon problems often mean **congestion**: more people, more video calls and busier channels. Look at AP utilization and client counts in the controller or cloud dashboard.

### Port flapping and cabling

**Port flapping** means a switch port repeatedly goes up and down. Switch logs show it. Causes include damaged cables, bad connectors, faulty NICs and power-saving settings. Replace the patch cable first, then test the cable run with a tester.

### Tools

- `ipconfig /all`, `ipconfig /release`, `ipconfig /renew`, `ipconfig /flushdns`
- `ping`, `tracert`, `pathping` (combines trace with per-hop loss statistics)
- `nslookup`
- Wi-Fi analyzer apps, `netsh wlan show interfaces`
- Switch interface counters (errors, CRC), cable tester

### Wireless authentication failures

When Wi-Fi uses **WPA2-Enterprise or WPA3-Enterprise**, users sign in with their directory credentials or a certificate through a RADIUS server. Problems then look different: the device sees a strong signal but fails to connect, or keeps asking for credentials. Common causes are an expired password, an expired or untrusted certificate on the RADIUS server, a client not configured to trust the server's certificate, or the RADIUS server being unreachable from the controller. Check the RADIUS server's logs for the user's attempts, which show the reason for rejection. For **WPA2/WPA3-Personal**, a recently changed passphrase that was not updated on the device is the usual cause: forget the network and join again.

### Documenting network fixes

Network fixes often change shared configuration, such as DHCP scopes, switch ports or AP settings, so record each change in the change log as well as in the ticket. Include the before and after values, the time, and who approved it.

## How it works in practice

**Six PCs offline after the desk move.**

```text
- Link lights off on all six; desks now on a different wall
- Wall jacks 2C-01 to 2C-06 not patched at the panel (never used before)
- Tone and trace jacks, patch to switch ports on the call center VLAN, test -> online
- Update the port map
```

**Laptop with 169.254 address.**

```text
C:\> ipconfig /all
   Autoconfiguration IPv4 Address . : 169.254.87.12
C:\> netsh wlan show interfaces
   SSID : CallCenter-Staff    Signal : 88%
```

The signal is strong, so the radio link is fine but DHCP failed. Other laptops on the same SSID work. The DHCP server log shows the staff scope full. Shorten the lease time for that Wi-Fi scope and extend the range, then:

```text
C:\> ipconfig /release
C:\> ipconfig /renew
   IPv4 Address . . . . . . . . . . : 10.20.8.141
```

**Afternoon call quality.**

```text
C:\> pathping voip-gateway.provider.example
  Hop 1 (AP/gateway): 0% loss
  Hop 4 (ISP edge):   12% loss
```

Loss starts beyond the office, at the ISP edge, during peak hours. At the same time, the dashboard shows one AP with 70 clients. Two actions: open a case with the ISP with the pathping output, and configure **QoS** on the router to prioritize voice traffic and add an AP to split the load.

### Wired versus wireless comparison

| Check | Wired | Wireless |
|---|---|---|
| Physical layer | Link light, cable test, switch port status | Signal (dBm), noise, channel, band |
| Speed | Negotiated link speed (1 Gbps expected) | Receive/transmit rate, airtime use |
| Common intermittent cause | Damaged cable, port flapping | Interference, roaming, power saving |
| Capacity issue | Uplink saturation | Too many clients per AP |

Before closing, ask an affected user to test the original task, such as a call or a file copy, and record the result, so you know the fix worked from the user's side and not only on your test.

### Compare affected and working clients

Compare with a nearby client that still works. Check whether it uses the same SSID or wired VLAN, has an expected address, and reaches the same service. A strong Wi-Fi signal with an address beginning `169.254` shows that the radio link can be present while address assignment has failed. Compare another client and inspect DHCP evidence before changing the laptop to a static address.

Use network tools to locate a failure boundary. `ipconfig /all` shows local addressing and configured servers. A gateway ping checks local reachability if the gateway responds. `nslookup` tests name resolution, while `pathping` can show where packet loss appears along a route. A device may filter diagnostic traffic, so a missing ping response alone does not prove a service is down. Test the application and record source, destination and time.

:::predict The affected laptop has strong Wi-Fi signal and `169.254.87.12`. Two other laptops on the same SSID have normal addresses and can browse. What evidence should you inspect before changing wireless settings?
Inspect the affected client's DHCP exchange and the scope or lease evidence for that SSID. The signal and working peers make a broad radio outage less likely, while the self-assigned address indicates the client did not obtain a normal lease. Check whether the client request reached DHCP and whether the scope had available addresses before altering AP settings.
:::

Intermittent voice problems need time-correlated evidence. Record when calls degrade, which users or access points are affected, and compare AP utilization with the reports. If loss starts after the office gateway, preserve the route test and timestamps for the ISP. If one AP is unusually busy, review coverage and client distribution. QoS may prioritize traffic on a managed path, but it does not create bandwidth or repair an upstream link.

Close a network ticket with user confirmation. A link light, renewed address or successful gateway ping is intermediate evidence. Ask the affected person to retry the task that failed, such as joining the staff network or completing a voice call. Include before and after address, location, time and shared configuration changes.

:::warning Common pitfalls
- **Starting with settings when the cable is unplugged.** Check link lights first.
- **Setting static IPs to "fix" APIPA.** Fix DHCP instead, or you create conflicts later.
- **Blaming Wi-Fi for ISP problems.** Use pathping or tracert to see where loss starts.
- **Ignoring time-of-day patterns.** Afternoon-only problems point to congestion.
- **Not updating documentation** after re-patching ports.
:::

:::exam-lens Exam focus
- Diagnose no connectivity, limited connectivity, intermittent connectivity, slow speeds and high latency.
- Recognize APIPA, IP conflicts, port flapping, jitter and Wi-Fi coverage problems.
- Use ipconfig, ping, tracert, pathping, nslookup and Wi-Fi tools in a logical order.
- Recommend fixes such as reservations, QoS, AP placement and cable replacement.
:::

## Summary

- Work up from physical link to addressing, reachability, DNS and application.
- 169.254 means DHCP failed; fix DHCP rather than setting statics.
- Port flapping and intermittent drops usually mean cabling or NIC issues.
- Use pathping to locate packet loss along the route.
- Congestion and interference cause time-of-day Wi-Fi problems.
