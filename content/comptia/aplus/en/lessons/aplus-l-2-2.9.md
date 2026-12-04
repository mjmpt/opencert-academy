---
id: aplus-l-2-2.9
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.9]
lang: en
title: "Securing SOHO networks"
summary: "How to configure a small office or home office router and Wi-Fi securely: firmware, admin credentials, encryption, guest networks, firewall and port settings, UPnP, DHCP and DNS choices, content filtering and physical placement."
origin: ai-draft
sources:
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security, WPA3 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.nist.gov/itl/smallbusinesscyber
    title: "Small Business Cybersecurity Corner (NIST)"
    checked: 2026-11-24
    expect: ["small business"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022 Traditional IP Network Address Translator (NAT)"
    checked: 2026-11-24
    expect: ["nat"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A family-run travel agency works from a converted house. The internet router came from the ISP four years ago: the admin password is printed on a sticker, the Wi-Fi password has never changed, WPS is on, remote management is enabled, and a port forward sends traffic to an old webcam. A security scan by their insurer flagged the router. The owner wants it fixed today without buying expensive equipment.

## What you need to know

### Router and firmware

- **Firmware**: update to the latest version; turn on automatic updates if offered. Replace routers that no longer receive updates.
- **Admin credentials**: change the default username (if possible) and password to a long, unique one stored in a password manager.
- **Remote management**: turn off administration from the internet (WAN side). Manage locally or through the vendor's secured app with MFA.
- **Physical placement**: put the router in a secure place, not in a public area where someone can press reset or plug in.

### Wireless settings

- **Encryption**: WPA3-Personal, or WPA2/WPA3 transition mode with AES. Never WEP or WPA/TKIP.
- **Passphrase**: long and unique; change it when staff leave.
- **SSID**: change the default name (which often reveals the router model); hiding the SSID adds little security.
- **WPS**: turn off.
- **Guest network**: separate SSID, client isolation, no access to the office LAN.
- **Radio power**: reduce if the signal reaches far beyond the building.

### Firewall and ports

- Keep the router's **firewall** on; it blocks unsolicited inbound traffic by default thanks to NAT.
- Remove unneeded **port forwarding** rules; each one exposes an inside device to the internet.
- Avoid **DMZ** host settings.
- **UPnP** lets devices open ports automatically; disable it unless a specific need is documented.
- Prefer a **VPN** for remote access to the office.

### Addressing, DNS and filtering

- **DHCP**: limit the scope to what is needed; use **reservations** for printers and NAS.
- **Static IP** for key devices outside the DHCP range.
- **DNS**: set the router to use a reputable filtering DNS service to block known malicious domains.
- **Content filtering** and parental controls where needed.
- **MAC filtering**: easy to bypass, weak by itself.

### Other settings

- Disable unneeded services: Telnet, SSH from WAN, FTP, SNMP with default communities.
- Turn on logging and, if available, alerts for new devices.
- Change the default IP range only if it conflicts; it is not a security control by itself.

### Quick reference

| Setting | Insecure | Secure |
|---|---|---|
| Admin password | Default on sticker | Long, unique, in password manager |
| Firmware | Old | Latest, auto-update |
| Remote management | On | Off |
| Wi-Fi security | WPA2-TKIP or open | WPA3 or WPA2/WPA3 with AES |
| WPS | On | Off |
| UPnP | On | Off unless needed |
| Port forwards | Many, undocumented | None, or documented and limited |
| Guest Wi-Fi | Same network | Separate, isolated |

### Network separation in a small office

Even small offices benefit from separating traffic. A typical design uses three networks: staff devices, guests, and IoT devices such as cameras, smart TVs and thermostats. Many SOHO routers offer at least a guest network; small-business routers add VLANs and firewall rules between them. Allow IoT devices to reach only the cloud services they need, and block them from the staff network. Put the printer on the staff network or allow only printing ports from other networks. Separation limits the damage if one device, such as an old camera, is compromised.

### Monitoring a SOHO network

Check the router's list of connected devices once a month and investigate anything unknown. Turn on logging and email alerts if the router supports them, and review firmware update notices. Keep a simple document with the router model, firmware version, Wi-Fi networks, reservations and the date of the last password change, so whoever supports the office next can see the current state quickly.

## How it works in practice

```text
1. Back up the router configuration (if the menu offers it)
2. Update firmware; reboot
3. Change admin password; disable remote (WAN) management
4. Wi-Fi: WPA2/WPA3 transition, AES; new passphrase; SSID "Agency-Office"
5. Disable WPS and UPnP
6. Delete port forward to the old webcam; replace webcam or put it on guest/IoT network
7. Guest network "Agency-Guest" with client isolation
8. DNS: set a filtering DNS service as upstream
9. DHCP: scope .100 to .150; reservations for printer and NAS
10. Reconnect all devices with the new passphrase; test internet and printing
11. Ask the insurer to rescan; record changes in a short handover document
```

Test from outside that nothing answers on the old forwarded port, for example from a phone on mobile data, or use the insurer's scan.

### When to replace the router

Replace consumer or ISP routers that no longer get firmware updates, that lack WPA3, or that cannot separate guest traffic. Small-business routers with VPN, VLAN support and centralized management cost more but suit offices with several staff and sensitive data. If the ISP device must stay, set it to **bridge mode** and put your own router behind it, avoiding double NAT.

Give the owner a copy of the handover document and keep the router admin password in the company password manager, not on a sticker. Schedule a review every six months: firmware, port forwards, connected devices and Wi-Fi passphrase. A ten-minute review twice a year keeps the router from drifting back to the state the insurer flagged.

Also note the ISP support number and account reference in the document, because the router's WAN settings sometimes need the ISP's help after a factory reset.

Store it next to the router documentation.

## Common pitfalls

- **Default admin passwords.** Attackers try them automatically.
- **Leaving remote management on.** It exposes the admin page.
- **Old port forwards.** Each is a hole; review them regularly.
- **WPS left enabled.**
- **Trusting MAC filtering or hidden SSIDs** as security.

## Exam focus

- Secure a SOHO router: firmware, admin credentials, remote management, physical placement.
- Configure Wi-Fi security: encryption, passphrase, SSID, WPS, guest network.
- Manage firewall, port forwarding, DMZ, UPnP and content filtering.
- Configure DHCP reservations, static IPs and DNS settings.

## Summary

- Update firmware and change default admin credentials first.
- Use WPA3 or WPA2/WPA3 with AES; disable WPS.
- Remove port forwards and UPnP; use a VPN for remote access.
- Isolate guests and IoT devices.
- Replace routers that no longer receive updates.
