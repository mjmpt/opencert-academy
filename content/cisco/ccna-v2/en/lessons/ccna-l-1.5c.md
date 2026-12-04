---
id: ccna-l-1.5c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.5]
lang: en
title: "Wireless security protocols: open, WEP, WPA, WPA2, WPA3, 802.1X and PMF"
summary: "How Wi-Fi authentication and encryption work, why older protocols are unsafe, and how to choose personal or enterprise security for an SSID."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi Alliance, Security"
    checked: 2026-11-23
    expect: ["WPA3"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN"
    checked: 2026-11-23
    expect: ["Wireless LAN"]
  - url: https://csrc.nist.gov/pubs/sp/800/153/final
    title: "NIST SP 800-153, Guidelines for Securing Wireless Local Area Networks"
    checked: 2026-11-23
    expect: ["wireless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During an audit, the security team finds the guest SSID uses a shared passphrase that has been the same for four years and is printed on the lobby wall, while the corporate SSID uses WPA2-Personal with a passphrase known by 300 employees. They ask you to propose security settings for both SSIDs and for a lab that still has old scanners that only support WPA2.

## What you need to know

### Two jobs: authentication and encryption

A wireless security protocol does two things. **Authentication** decides who may join. **Encryption** protects the data between the client and the AP. Different generations changed both.

| Protocol | Encryption | Status |
|---|---|---|
| **Open** | None | Anyone can join and anyone can read traffic. Use only with a captive portal and awareness |
| **WEP** | RC4 with a short key | Broken. Do not use |
| **WPA** | TKIP (RC4-based) | Deprecated. Kept for old clients only |
| **WPA2** | AES-CCMP | Still common, acceptable with a strong passphrase or 802.1X |
| **WPA3** | AES-CCMP or GCMP, mandatory protected management frames | Current. Required for 6 GHz |

### Personal and Enterprise modes

- **Personal (PSK)**: one shared passphrase. It is simple and fits a home or a small office. Its weaknesses are that everyone shares the key, you cannot remove one user without changing the key for all, and in WPA2 an attacker who captures the handshake can try passphrases offline.
- **Enterprise (802.1X)**: each user or device authenticates with its own credentials or certificate against a RADIUS server through an EAP method (for example EAP-TLS or PEAP). The AP is the **authenticator**, the RADIUS server is the **authentication server**, the client is the **supplicant**. Keys are unique per session. Removing a user is a change on the server, not on the SSID.

### WPA3 improvements

- **SAE (Simultaneous Authentication of Equals)** replaces the PSK handshake in WPA3-Personal. It resists offline dictionary attacks, so a captured handshake does not let an attacker test passphrases freely.
- **Protected Management Frames (PMF, 802.11w)** are required, which stops simple deauthentication attacks.
- **Forward secrecy**: a later passphrase leak does not decrypt old captures.
- **Enhanced Open (OWE)** gives encryption on open networks, without authentication, for guest and public access.
- **WPA3-Enterprise** can use a 192-bit security mode for sensitive environments.

**Transition mode** lets a network accept both WPA2 and WPA3 clients for a time, with the weaker mode being the limit.

### Guest and policy

Guest SSIDs should be isolated: separate VLAN, no access to internal subnets, client isolation between guests, rate limits and a captive portal if you need acceptance of terms. Use OWE or a rotating passphrase where policy allows.

## How it works in practice

Proposed design:

| SSID | Use | Security |
|---|---|---|
| CORP | Employees and managed laptops | WPA3-Enterprise (or WPA2-Enterprise with AES) with 802.1X and EAP-TLS, VLAN 20 |
| IOT-LAB | Old scanners | WPA2-Personal with AES, a long random passphrase, own VLAN 40, firewall limits to the required servers only |
| GUEST | Visitors | Enhanced Open or WPA3-Personal with a portal, VLAN 99, internet only |

On the switch side the AP trunk or access port must carry the VLANs for the SSIDs. For a lightweight AP in local mode the AP tunnels everything to the controller and a single VLAN is enough for the port. In FlexConnect or autonomous modes the port is a trunk:

```
SW1(config)# interface GigabitEthernet1/0/22
SW1(config-if)# description AP-FLEX-LOBBY
SW1(config-if)# switchport mode trunk
SW1(config-if)# switchport trunk native vlan 50
SW1(config-if)# switchport trunk allowed vlan 20,40,50,99
```

The RADIUS server is reached from the controller. For 802.1X problems read the RADIUS server log first: it shows the user, the EAP method, the certificate and the reason for rejection.

### How the 802.1X exchange runs

1. The client associates to the SSID. The AP allows only EAP traffic from it at this point and blocks everything else.
2. The AP asks the client for its identity and relays EAP messages to the RADIUS server inside RADIUS packets (UDP 1812 for authentication, UDP 1813 for accounting).
3. The server and the client run the EAP method. With EAP-TLS both sides present certificates. With PEAP the server presents a certificate and the user sends a name and password inside the protected tunnel.
4. The server returns Access-Accept, and can include attributes such as the VLAN to place the user in. The client and the AP then derive session keys and open the port for normal traffic.
5. A failed step returns Access-Reject and the client never gets network access.

This is the same 802.1X model used on wired switch ports. The only difference is that on Wi-Fi the "port" is the association between the client and the AP.

### Choosing between methods

| Requirement | Choice |
|---|---|
| A few trusted devices, simple setup | WPA3-Personal, or WPA2-Personal with a long random passphrase |
| Per-user accountability and fast offboarding | WPA2 or WPA3-Enterprise with 802.1X |
| Managed laptops with a certificate authority | EAP-TLS, the strongest common method |
| Public guest access without a shared secret | Enhanced Open (OWE) with a captive portal |
| Legacy devices that cannot do WPA3 | Own SSID, WPA2-Personal with AES, separate VLAN |

### Client side evidence

A client that joins but gets no IP address has passed authentication, and the fault is the VLAN or DHCP. A client that never joins has an authentication or encryption mismatch. In a client log look for the phrase that names the failure: wrong passphrase, certificate not trusted, no common cipher or EAP timeout.

## Common pitfalls

- **Leaving WEP or TKIP on for one old device.** One weak SSID is a way into the network. Isolate legacy devices on their own SSID and VLAN.
- **Using WPA2-Personal for employees.** A shared passphrase leaves with every departing employee.
- **Turning on WPA3-only and wondering why scanners drop.** Old clients need transition mode or their own SSID.
- **Ignoring certificate trust in 802.1X.** Clients that do not trust the RADIUS server certificate fail or, worse, accept a rogue one.
- **Hiding the SSID as a security measure.** It does not hide anything from a radio scanner.
- **Putting guests in the user VLAN.** Segment by VLAN and firewall.

## Exam focus

- Match each protocol (open, WEP, WPA, WPA2, WPA3) to its encryption and its status.
- Choose Personal or Enterprise for a requirement and name the supplicant, authenticator and authentication server.
- Name the WPA3 features: SAE, PMF, OWE, forward secrecy.
- Diagnose a join failure as an authentication or encryption mismatch rather than a DHCP or VLAN fault.

## Summary

- Wireless security covers authentication and encryption. WEP and TKIP are obsolete.
- WPA2 with AES is acceptable. WPA3 adds SAE, mandatory PMF and OWE for open networks.
- Personal mode shares one key. Enterprise mode uses 802.1X and RADIUS with per-user keys.
- Isolate guests and legacy clients on separate SSIDs and VLANs.
- A client that associates but has no IP address has a VLAN or DHCP problem, not a security mismatch.
