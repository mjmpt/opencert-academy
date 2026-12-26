---
id: aplus-l-1-2.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.5]
lang: en
title: "Setting up a SOHO network: router, Wi-Fi, addressing and secure defaults"
summary: "A step-by-step build of a small office or home office network: ISP hand-off, router and firewall settings, Wi-Fi with WPA3, DHCP scope and reservations, port forwarding, and the checks to run before you leave."
origin: ai-draft
sources:
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security, WPA3 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918 Address Allocation for Private Internets"
    checked: 2026-11-24
    expect: ["private"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022 Traditional IP Network Address Translator (NAT)"
    checked: 2026-11-24
    expect: ["nat"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A two-person architecture studio opens in a converted shop. They have a fiber connection, two desktops, two laptops, a large-format printer, a NAS for project files and a smart TV for client presentations. They also want a guest Wi-Fi for visitors and remote access to the NAS from home. You have one afternoon to set it all up, and the owner asks for "something secure that just works". This lesson walks through that install.
:::

## What you need to know

### The pieces of a SOHO network

A small office or home office (SOHO) network usually has:

- An **ISP hand-off**: an ONT for fiber, a cable modem or a DSL modem.
- A **SOHO router**: combines router, NAT, firewall, DHCP server, DNS forwarder, a small switch and a Wi-Fi access point.
- Optionally, a separate **switch** for more wired ports and **access points or mesh nodes** for larger spaces.
- **Endpoints**: PCs, laptops, printers, NAS, phones, IoT devices.

### Addressing and NAT

Inside the office, devices use **private IPv4 addresses** from RFC 1918 ranges: 10.0.0.0/8, 172.16.0.0/12 and 192.168.0.0/16. The router's WAN side gets a public address from the ISP. **Network address translation (NAT)**, specifically port address translation, lets all inside devices share that one public address by tracking connections by port. IPv6 may also be on; most SOHO routers give clients global IPv6 addresses and filter inbound traffic with the firewall.

The router's **DHCP server** hands out addresses from a **scope**, for example 192.168.10.100 to 192.168.10.199, with gateway 192.168.10.1 and DNS servers. Devices that others must find, such as the printer and NAS, get **DHCP reservations** (same address every time, tied to the MAC address) or a **static address** outside the scope.

### Wireless setup

- **SSID**: the network name. Use a neutral name that does not reveal the business or router model.
- **Security**: **WPA3-Personal** (SAE) where all devices support it, or **WPA2/WPA3 transition mode**. Never WEP or open networks. Use a long passphrase.
- **Guest network**: a separate SSID with **client isolation**, internet access only, no access to the office LAN.
- **Bands**: enable 2.4 and 5 GHz (and 6 GHz if available); let band steering move capable clients to 5 GHz.
- **WPS**: turn it off. The PIN method has known weaknesses.

### Router security baseline

| Setting | Secure choice | Why |
|---|---|---|
| Admin password | Long, unique, stored in a password manager | Default passwords are public |
| Firmware | Update now, enable automatic updates if available | Fixes known vulnerabilities |
| Remote admin from WAN | Off | Exposes the admin page to the internet |
| UPnP | Off unless an app truly needs it | Lets devices open ports without review |
| WPS | Off | PIN attacks |
| Wi-Fi security | WPA3 or WPA2/WPA3 mixed, AES | Strong encryption |
| Guest network | Separate SSID, isolated | Keeps visitors off the LAN |

### Inbound access: port forwarding, DMZ and VPN

**Port forwarding** sends traffic arriving on a public port to an inside device, for example TCP 443 to the NAS. It works but exposes that device to the whole internet. A **DMZ host** setting forwards all ports to one device, which is risky and rarely appropriate. The safer option for remote access is a **VPN** (built into many routers and NAS devices) or the vendor's secure relay service, with multifactor authentication.

### Content filtering and parental controls

Many SOHO routers offer DNS-based content filtering, time schedules and per-device blocking. In a small business these are useful to block known malicious domains. A filtering DNS service can also be set as the router's upstream DNS.

### Mesh and wired backhaul

In a long or multi-floor space, one router rarely covers everything. **Mesh Wi-Fi** systems use several nodes that share one SSID and pass traffic between them. Where possible, connect the nodes with Ethernet (wired backhaul), because wireless backhaul uses airtime and halves throughput at each hop.

## How it works in practice

The afternoon install:

```text
1. Connect ONT -> router WAN port; confirm internet on a laptop
2. Log in to router (http://192.168.1.1 or the vendor app), change admin password
3. Update firmware; reboot
4. LAN: set router IP 192.168.10.1/24, DHCP scope .100 to .199
5. Reservations: NAS 192.168.10.10, printer 192.168.10.11
6. Wi-Fi: SSID "Studio-Office", WPA3/WPA2 mixed, strong passphrase
7. Guest: SSID "Studio-Guest", isolation on, schedule 08:00 to 20:00
8. Turn off WPS, UPnP and remote admin
9. Enable router VPN (or NAS vendor VPN); no port forwarding to the NAS
10. Put the smart TV on the guest or a separate IoT network
11. Back up router configuration to the NAS and a USB stick
```

Then test from each device:

```text
C:\> ipconfig
   IPv4 Address. . . . . . . . . . . : 192.168.10.104
   Default Gateway . . . . . . . . . : 192.168.10.1
C:\> ping 192.168.10.10
Reply from 192.168.10.10: bytes=32 time<1ms TTL=64
C:\> nslookup example.com
```

Treat the test as a chain, not as a single successful ping. First compare the address, mask and gateway with the plan. A laptop that receives an address outside the office scope may be on the wrong SSID or may have a stale manual setting. Next test the printer or NAS by its reserved address from a workstation on the office network. Then resolve a public name. A successful local test with a failed name lookup points toward DNS; a failed local test calls for checking the endpoint, its network membership and the router before changing public DNS settings.

The guest test needs a boundary check. A phone on the guest SSID should receive an address for that guest network and should be able to reach the internet. It should not be able to open the NAS address or the router's office management page. Record both results. If the guest device can reach the NAS, check the guest isolation setting and whether the guest SSID is actually mapped to the intended separate network. Do not solve this by changing the NAS password: the problem is that guests can reach an office resource at all.

Remote access needs a separate outside-in test. A workstation at the studio can reach the NAS locally, but that proves nothing about access from home. Test the selected VPN from a mobile hotspot or another external connection, then verify the approved user can reach only the intended resources. If the VPN is unavailable, stop and confirm the router or NAS VPN design with the owner. Do not improvise a public port-forward rule for the file service. A forward may make a service reachable, but reachability alone does not establish that the service is appropriately protected.

Keep a small acceptance record with the device, network, address, test and result. For example, “office laptop, office SSID, 192.168.10.104, gateway ping and public name lookup succeeded” is more useful than “Wi-Fi works.” Keep credentials out of the record. Include which settings were changed, the configuration backup location and the owner who accepted the guest and remote-access behavior. This record makes later troubleshooting faster because the next technician can distinguish a new fault from an intended boundary.

### Diagnostic exercise: guest access and NAS reachability

The studio owner says the guest Wi-Fi has internet, but a visitor can also open the NAS share. Gather the following evidence before changing settings:

| Check | Observation |
|---|---|
| Guest phone address | 192.168.20.44/24 |
| Guest phone gateway | 192.168.20.1 |
| Office NAS reservation | 192.168.10.10 |
| From guest phone, NAS address responds | Yes |
| Public website from guest phone | Opens normally |

The phone has an address and gateway from a guest subnet, and public access works. It should not reach the NAS on the office subnet under the intended isolated guest design. Inspect the router's guest isolation and network separation settings, then repeat both tests: internet access should remain available, while NAS access should fail. If the owner intended guests to use the NAS, document that requirement and choose a controlled sharing method rather than silently removing isolation.

:::predict Given the address and test results above, which setting should you inspect first, and what two outcomes must the retest demonstrate?
Inspect guest isolation or the guest-to-office network boundary. The retest should preserve public internet access and block access to the office NAS.
:::

```oca-lab
{
  "id": "aplus-l-1-2-5-soho-remote-access",
  "type": "branch",
  "title": "Choose a safe remote access path",
  "prompt": "The owner needs to reach project files from home. Choose the next action from the evidence.",
  "trademark": "Original troubleshooting exercise. OpenCert Academy is independent of router and NAS vendors.",
  "start": "need",
  "nodes": {
    "need": {
      "prompt": "The NAS is reachable from office laptops. Remote access has not been tested. What should the technician propose?",
      "choices": [
        {"label": "Use a VPN and test from an external connection.", "verdict": "best", "outcome": "A protected remote path can be evaluated against the actual need.", "explain": "A local NAS test does not prove remote reachability. Verify the VPN from outside and confirm the approved account can reach the intended resource."},
        {"label": "Forward the NAS file service to its private address.", "verdict": "avoid", "outcome": "A service is exposed without resolving the security requirement.", "explain": "Port forwarding makes an inside service reachable from the public side. The lesson's safer choice for remote access is a VPN or an approved secure relay with multifactor authentication."}
      ]
    }
  }
}
```

Connect a phone to the guest SSID and confirm it cannot reach 192.168.10.10. Test the VPN from a mobile hotspot to simulate working from home.

### Handover

Leave a one-page document: ISP account and support number, router model and admin URL, where the admin password is stored, SSIDs, IP plan, reservations and how to restart equipment in the right order (ONT first, then router, then switch). Do not write passwords on the document itself.

:::warning Common pitfalls
- **Leaving default admin credentials.** Attackers try them first.
- **Forwarding ports to a NAS.** NAS devices are frequent ransomware targets; use a VPN.
- **Overlapping static addresses with the DHCP scope.** Causes IP conflicts. Keep statics outside the scope or use reservations.
- **Putting IoT devices on the main network.** Use a guest or IoT SSID.
- **Not backing up the router configuration.** A factory reset then means rebuilding everything from memory.
- **Double NAT.** If the ISP device also routes, set it to bridge mode or you may break VPNs and gaming.
:::

:::exam-lens Exam focus
- Configure a SOHO router: WAN, LAN addressing, DHCP scope, reservations, static addresses.
- Secure wireless with WPA3 or WPA2 and disable WPS, UPnP and remote admin.
- Choose between port forwarding, DMZ, and VPN for inbound access.
- Set up a guest network and content filtering.
- Recognize symptoms of double NAT and IP conflicts.
:::

## Summary

- SOHO routers combine routing, NAT, firewall, DHCP and Wi-Fi.
- Use RFC 1918 private ranges inside and NAT to the public address.
- Secure the router first: password, firmware, WPS, UPnP, remote admin.
- Prefer VPN over port forwarding for remote access.
- Isolate guests and IoT devices, and document the design for the owner.
