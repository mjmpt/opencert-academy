---
id: aplus-l-2-2.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.2]
lang: en
title: "Wireless security protocols and authentication methods"
summary: "How WPA2 and WPA3 compare, the difference between personal (pre-shared key) and enterprise (802.1X with RADIUS) modes, and how RADIUS, TACACS+, Kerberos and MFA fit into network authentication."
origin: ai-draft
sources:
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security, WPA3 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865 Remote Authentication Dial In User Service (RADIUS)"
    checked: 2026-11-24
    expect: ["radius"]
  - url: https://www.rfc-editor.org/rfc/rfc4120
    title: "RFC 4120 The Kerberos Network Authentication Service (V5)"
    checked: 2026-11-24
    expect: ["kerberos"]
  - url: https://csrc.nist.gov/pubs/sp/800/153/final
    title: "NIST SP 800-153 Guidelines for Securing Wireless Local Area Networks"
    checked: 2026-11-24
    expect: ["wireless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A law office's Wi-Fi uses one password, set five years ago and known by every former employee, intern and visitor. A partner's laptop also connected automatically to a coffee-shop network named like the office's. The managing partner wants Wi-Fi that only current staff can join, with access removed the moment someone leaves. You need to compare wireless security options and the authentication systems behind them.
:::

## What you need to know

### Wi-Fi encryption protocols

| Protocol | Encryption | Status |
|---|---|---|
| WEP | RC4 | Broken; never use |
| WPA | TKIP | Deprecated; do not use |
| WPA2 | AES (CCMP) | Widely used; secure with a strong passphrase or 802.1X |
| WPA3 | AES (GCMP/CCMP) with SAE | Current standard; stronger protection |

**WPA3** improvements:

- **SAE (Simultaneous Authentication of Equals)** replaces the WPA2 pre-shared key handshake in personal mode. It resists offline password-guessing attacks against captured handshakes and provides forward secrecy.
- **Protected Management Frames** are required, which stops some deauthentication attacks.
- **WPA3-Enterprise** offers an optional 192-bit security mode for sensitive environments.
- **Wi-Fi Enhanced Open** (OWE) encrypts open networks such as guest hotspots without a password.

**WPA2/WPA3 transition mode** lets older devices connect with WPA2 while newer ones use WPA3.

### Personal versus enterprise mode

- **Personal (PSK or SAE)**: everyone uses the same passphrase. Simple, but you cannot revoke one person's access without changing it for everyone.
- **Enterprise (802.1X)**: each user or device authenticates individually with credentials or certificates. The access point passes authentication to a **RADIUS** server, which checks the user in the directory. Removing a user from the directory removes Wi-Fi access.

**802.1X** has three roles: the **supplicant** (client device), the **authenticator** (access point or switch) and the **authentication server** (RADIUS). It also controls wired switch ports.

### Authentication systems

- **RADIUS**: an AAA protocol used for Wi-Fi, VPN and network device logins. Uses UDP; encrypts only the password in the request.
- **TACACS+**: an AAA protocol used mainly for administrator logins to network devices. Uses TCP, encrypts the whole payload and separates authentication, authorization and accounting, allowing per-command authorization.
- **Kerberos**: the ticket-based authentication used by Active Directory. Users get a ticket-granting ticket at sign-in and then service tickets for resources, so passwords are not sent across the network. Requires synchronized clocks.
- **MFA** can be added to VPN and Wi-Fi sign-in through the RADIUS server or identity provider.

### Comparison

| System | Transport | Typical use | Encryption |
|---|---|---|---|
| RADIUS | UDP | Wi-Fi 802.1X, VPN | Password only |
| TACACS+ | TCP | Network device admin access | Full payload |
| Kerberos | UDP/TCP 88 | Domain sign-in and services | Tickets |

### Other wireless hardening

- Turn off **WPS**.
- Use a strong, unique passphrase for any PSK network, and change it when staff leave.
- Separate guest Wi-Fi with client isolation.
- Configure clients to validate the RADIUS server's certificate, so they do not send credentials to fake access points.
- Turn off auto-join for open or untrusted networks on company devices.

### Captive portals and guest access

Hotels, cafes and many offices use a **captive portal** for guests: the device connects to the Wi-Fi, and the first web request is redirected to a page where the guest accepts terms, enters a code or signs in. Captive portals control who uses the network and for how long, but they do not encrypt traffic by themselves; combine them with WPA3 or Enhanced Open. Business guest networks often issue daily codes at reception or sponsor accounts approved by a staff member.

### MAC filtering and hidden SSIDs

**MAC address filtering** allows only listed device addresses to join, and **hiding the SSID** stops it from appearing in network lists. Neither is real security: MAC addresses can be observed and copied, and hidden SSIDs are still visible to analysis tools in probe traffic. They add management work without stopping a determined attacker. Use strong encryption and individual authentication instead.

### Wireless attacks to know

An **evil twin** is a fake access point that copies a real network's name to capture credentials or traffic; certificate validation and VPNs protect users. A **deauthentication attack** forces clients to disconnect, sometimes to push them toward an evil twin; Protected Management Frames in WPA3 block it. **Rogue access points** are unauthorized APs plugged into the network, often by staff wanting better coverage; wireless controllers can detect them.

## How it works in practice

The law office's new design:

```text
SSID "Firm-Staff":  WPA3-Enterprise (WPA2/WPA3 transition until old devices retire)
                    802.1X with RADIUS (NPS or cloud RADIUS) checking the directory
                    group "WiFi-Staff"; certificate-based for company laptops
SSID "Firm-Guest":  WPA3-Personal or Enhanced Open, client isolation, internet only,
                    passphrase rotated monthly, shown at reception
Router/APs:         WPS off, firmware updated, management on a separate VLAN
Laptops (MDM):      Wi-Fi profile with server certificate validation; auto-join off
                    for unknown open networks
```

When a staff member leaves, disabling the account removes Wi-Fi access immediately. RADIUS logs show who connected, when and from which device.

On Windows, see the security type of the current connection:

```text
C:\> netsh wlan show interfaces
    Authentication         : WPA3-Enterprise
    Cipher                 : GCMP-256
```

Test the new design before switching everyone over: join a staff laptop, a phone and a guest device, check the RADIUS logs, disable a test account and confirm its Wi-Fi access stops. Then move staff in groups and retire the old shared-password network on a fixed date, announced in advance.

Keep the RADIUS server's certificate renewal date in the team calendar. An expired certificate stops every enterprise Wi-Fi client from connecting at once, usually on a Monday morning, and the fix is much faster when the renewal steps are already written down.

### Worked example: move staff to individual wireless authentication

The shared staff password has been known by people who no longer work at the office. Before changing the network, inventory the staff devices and confirm which ones support the chosen WPA3-Enterprise or transition configuration. Keep a separate guest design with client isolation and internet access only. Do not treat a hidden SSID or MAC filter as a replacement for encryption and individual authentication. The purpose of the new design is to issue staff access through the directory-backed 802.1X and RADIUS path and make access removable for one person.

Pilot the change with a managed laptop and a test account. Confirm that the client validates the RADIUS server certificate before it sends credentials. Check the RADIUS record for the test user, time and device, then disable the test account and verify that a new connection is refused. Also test the guest device: it should reach the internet but not the office network. Record the authentication type and cipher shown by `netsh wlan show interfaces`, and compare that result with the approved design. A successful connection by itself does not show that the device used the intended authentication method.

Plan a transition for older clients instead of leaving mixed settings indefinitely. Announce the change date, move staff in groups, and keep the old shared-password network only for the approved transition window. At the end of that window, retire it and confirm that the staff SSID uses the intended enterprise configuration. If one older device cannot connect, identify its owner and support requirement, then choose an approved replacement or temporary exception with a review date. Do not weaken the staff network for every user to accommodate one undocumented device.

Track certificate renewal as an operational dependency. Record the responsible owner and renewal date for the RADIUS server certificate, and keep the approved renewal steps with the network record. If several clients fail together, compare the timing and RADIUS logs before changing individual laptop settings. This distinguishes a shared authentication service problem from a single client profile issue and avoids broad changes that could disrupt working connections.

Keep the test results with the change record, including which client profile and authentication mode were checked. If the expected RADIUS event is missing, pause the wider rollout and assign the investigation before changing more clients. A bounded pilot makes the result easier to compare and limits the scope of a mistaken configuration.

:::predict A staff laptop connects to the office SSID, but its connection details show WPA2-Personal rather than the approved WPA3-Enterprise configuration. What should be checked before calling the rollout successful?
Check the laptop's assigned Wi-Fi profile and the RADIUS authentication record, then confirm the approved certificate validation and enterprise authentication path. Association to the SSID alone does not prove the intended security mode was used.
:::

:::warning Common pitfalls
- **WEP or WPA/TKIP still enabled** for an old device. Replace the device.
- **Shared passphrase for staff.** Use 802.1X so access follows the account.
- **Clients not validating the RADIUS certificate.** They can be tricked by rogue access points.
- **Clock drift** breaking Kerberos sign-in.
- **WPS left on.** Its PIN method can be brute forced.
:::

:::exam-lens Exam focus
- Compare WEP, WPA, WPA2 and WPA3, including TKIP, AES and SAE.
- Choose personal versus enterprise mode for a scenario.
- Explain RADIUS, TACACS+, Kerberos and 802.1X roles.
- Apply MFA and other hardening to wireless and network access.
:::

## Summary

- Use WPA3, or WPA2/WPA3 transition, with AES; never WEP or TKIP.
- Enterprise mode (802.1X + RADIUS) ties Wi-Fi to individual accounts.
- TACACS+ is for device admin access; RADIUS for network access; Kerberos for domain sign-in.
- Validate server certificates and disable WPS.
- Separate and isolate guest networks.
