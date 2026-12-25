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

:::brief Security Audit Finding: 300 Employees Sharing One WPA2 Passphrase
A compliance audit flags two critical findings: the corporate SSID uses WPA2-Personal with a single passphrase shared by 300 staff (never rotated after departures), and the guest SSID prints a 4-year-old static key on the lobby wall. Meanwhile, the warehouse still runs older handheld scanners that support only WPA2-AES. You must redesign all three SSIDs using WPA3-Enterprise (802.1X), Enhanced Open (OWE), and isolated legacy VLANs.
:::

## Authentication vs encryption across wireless generations

Every wireless security profile governs two separate functions: **authentication** (proving who may join the BSS) and **encryption** (protecting over-the-air frames between client and AP):

| Protocol | Cipher / Encryption | Current status & exam rule |
|---|---|---|
| **Open** | None (cleartext radio frames) | Anyone can sniff traffic; use only with captive portal (prefer **OWE** instead) |
| **WEP** | RC4 with short 24-bit IV | **Completely broken** in minutes; never deploy |
| **WPA** | TKIP (RC4 wrapper) | **Deprecated**; weak security and disables high 802.11n/ac/ax rates |
| **WPA2** | **AES-CCMP** | Widely deployed baseline; safe with strong PSK or 802.1X Enterprise |
| **WPA3** | **AES-CCMP / GCMP** + **mandatory PMF** | Current standard; **mandatory on 6 GHz** |

### Key WPA3 upgrades tested on CCNA

- **SAE (Simultaneous Authentication of Equals)**: replaces WPA2-Personal's vulnerable 4-way PSK handshake with a dragonfly key exchange that blocks **offline dictionary attacks** and adds **forward secrecy** (a later passphrase leak cannot decrypt past packet captures).
- **Mandatory PMF (Protected Management Frames, IEEE 802.11w)**: cryptographically protects management frames, stopping forged deauthentication and disassociation floods.
- **Enhanced Open (OWE, Opportunistic Wireless Encryption)**: encrypts individual client sessions automatically on open guest networks without requiring a shared password.
- **WPA3-Enterprise 192-bit mode**: raises cryptographic strength for regulated high-security environments.
- **Transition mode**: allows WPA2 and WPA3 clients on one SSID during migration (bounded by the security level of WPA2 clients).

### Comparing EAP methods under 802.1X Enterprise

When migrating 300 employees off a shared passphrase onto **WPA2/WPA3-Enterprise**, administrators select an **Extensible Authentication Protocol (EAP)** method between the Supplicant and the RADIUS server:
- **EAP-TLS**: uses **mutual X.509 digital certificates** (both the RADIUS server and every client device hold trusted certificates). Because there are no passwords to phish or expire mid-shift, EAP-TLS is the gold standard in NIST SP 800-153 and enterprise CCNA designs.
- **PEAP (Protected EAP)** and **EAP-TTLS**: use a **server-side certificate** to build an encrypted TLS tunnel first, then send standard username/password credentials (`MSCHAPv2`) safely inside that tunnel. Easier to roll out without client PKI, though clients must validate the RADIUS server certificate rather than trusting any rogue AP.
- **MAC Authentication Bypass (MAB) / PSK isolation**: headless printers or legacy warehouse scanners that cannot run 802.1X belong on a separate restricted SSID (`IOT-LAB`) using WPA2-AES with strict firewall ACLs and zero access to corporate subnets.

## Personal (PSK/SAE) vs Enterprise (802.1X / RADIUS) architecture

In **Personal mode**, every client shares one key: revoking one departing employee requires rekeying every device. In **Enterprise mode (IEEE 802.1X)**, each user or device authenticates individually via an **EAP** method (**EAP-TLS** with mutual client+server certificates is strongest; **PEAP** protects username/password inside a server-certificate TLS tunnel):

```oca-walkthrough
{
  "id": "ccna-l-1-5c-8021x-flow",
  "mode": "flow",
  "title": "IEEE 802.1X / RADIUS Enterprise Wireless Authentication Flow",
  "caption": "How Supplicant, Authenticator (AP/WLC), and Authentication Server (RADIUS) negotiate EAP-TLS credentials, assign a dynamic VLAN, and derive unique per-session encryption keys.",
  "trademark": "Original OpenCert Academy instructional diagram based on IEEE 802.11 / 802.1X wireless security standards. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "supp", "label": "Supplicant", "sub": "Client Laptop / Phone" },
    { "id": "auth", "label": "Authenticator", "sub": "AP + WLC (Port Blocked)" },
    { "id": "rad", "label": "Authentication Server", "sub": "RADIUS (UDP 1812/1813)" },
    { "id": "vlan", "label": "Authorized VLAN", "sub": "Unique Session Key Active" }
  ],
  "edges": [
    { "from": "supp", "to": "auth" },
    { "from": "auth", "to": "rad" },
    { "from": "rad", "to": "auth" },
    { "from": "auth", "to": "vlan" }
  ],
  "steps": [
    {
      "active": ["supp", "auth"],
      "label": "Step 1: Client associates; only EAP frames permitted",
      "note": "The client (Supplicant) associates to the CORP SSID. The AP/WLC (Authenticator) keeps the controlled port closed to normal IP traffic, allowing only EAPOL authentication frames."
    },
    {
      "active": ["auth", "rad"],
      "label": "Step 2: Authenticator relays EAP inside RADIUS (UDP 1812)",
      "note": "The WLC encapsulates the client's EAP identity and certificate/credential exchange into RADIUS packets sent to the Authentication Server over UDP 1812 (accounting uses UDP 1813)."
    },
    {
      "active": ["rad", "auth"],
      "label": "Step 3: RADIUS validates credentials and returns Access-Accept",
      "note": "For EAP-TLS, both server and client verify certificates. On success, RADIUS sends Access-Accept plus optional attributes (such as dynamic VLAN 20) and session key material."
    },
    {
      "active": ["supp", "vlan"],
      "label": "Step 4: Per-session AES keys installed and data port opens",
      "note": "Client and AP derive unique per-session encryption keys and unblock normal IP traffic into VLAN 20. Offboarding a user later simply disables their directory account or revokes their certificate."
    }
  ]
}
```

## Segmented SSID design and switch port configuration

| SSID | Audience | Recommended security & segmentation |
|---|---|---|
| **`CORP`** | Staff & managed laptops | **WPA3-Enterprise** (or WPA2-Enterprise AES) + 802.1X **EAP-TLS**, VLAN 20 |
| **`IOT-LAB`** | Legacy WPA2-only scanners | Separate SSID, **WPA2-Personal (AES-CCMP)** strong random key, isolated VLAN 40 + strict firewall ACL |
| **`GUEST`** | Visitors | **Enhanced Open (OWE)** + captive portal, client isolation, Internet-only VLAN 99 |

For FlexConnect or autonomous APs switching multiple SSIDs locally onto separate VLANs, configure the switch port as an **802.1Q trunk** with the AP's management VLAN as the **native VLAN**:

```text
SW1(config)# interface GigabitEthernet1/0/22
SW1(config-if)# description AP-FLEX-LOBBY
SW1(config-if)# switchport mode trunk
SW1(config-if)# switchport trunk native vlan 50
SW1(config-if)# switchport trunk allowed vlan 20,40,50,99
```

### Separating authentication faults from DHCP/VLAN faults

- Client **never finishes associating/joining** -> authentication or cipher failure (wrong key, untrusted RADIUS certificate, WPA3-only mismatch on legacy client, EAP timeout). Check **RADIUS server logs first**.
- Client **joins the SSID cleanly yet shows `169.254.x.x` (no IP)** -> wireless security **passed**; troubleshoot SSID-to-VLAN mapping, AP trunk allowed VLANs, or DHCP relay.

### Change-window verification and legacy-client migration plan

Rolling out WPA3 and 802.1X across 300 laptops without locking out the morning shift follows a disciplined sequence:
1. **Pre-stage supplicant profiles and CA trust**: push the corporate RADIUS root CA and EAP-TLS client certificate via MDM (Intune, Jamf, or GPO) before cutting over the `CORP` SSID.
2. **Test on a pilot SSID first**: validate Windows, macOS, and iOS clients in a dedicated pilot group, inspecting RADIUS `Access-Accept` logs, dynamic VLAN 20 assignment, and client isolation on `GUEST`.
3. **Separate legacy IoT/scanners rather than downgrading `CORP`**: verify older warehouse scanners authenticate on `IOT-LAB` (`WPA2-AES`, VLAN 40) while corporate laptops stay strictly on **WPA3-Enterprise** or **WPA2/WPA3-Enterprise** with **PMF** enabled.
4. **Verify wired switch ports for FlexConnect vs Local APs**: confirm `show interfaces trunk` allows `20,40,50,99` with native VLAN `50` on every FlexConnect AP port so dynamic VLAN returns from RADIUS never hit a pruned trunk.

### Exam-option differentiation: wireless security traps

Keep these four distinctions clear on exam scenarios:
- **Personal (SAE / PSK) vs Enterprise (802.1X)**: whenever a prompt requires per-user accountability, automatic offboarding when an employee leaves, or dynamic VLAN assignment per user role, choose **802.1X Enterprise**, never WPA2/WPA3-Personal.
- **Guest Wi-Fi without shared passwords**: choose **Enhanced Open (OWE)** over legacy Open cleartext so each visitor's radio traffic gets per-session encryption automatically.
- **Why WEP and TKIP fail audits**: WEP (RC4 + 24-bit IV) and WPA-TKIP are cryptographically broken/deprecated and also force 802.11n/ac/ax radios to fall back to slow `54 Mbps` legacy data rates.
- **UDP ports for RADIUS**: authentication/authorization uses **UDP 1812** (legacy 1645) and accounting uses **UDP 1813** (legacy 1646), distinct from CAPWAP **UDP 5246/5247**.

A new employee connects to `CORP` (WPA3-Enterprise), sees "Connected, No Internet," and receives `169.254.18.92`. RADIUS logs show `Access-Accept` returning `VLAN 20`.

:::predict Diagnose before checking: is this a RADIUS failure or a switch trunk failure?
Wireless authentication **succeeded** completely. The fault is downstream at Layer 2/3: check whether VLAN 20 is allowed on the FlexConnect AP switch trunk (or WLC interface) and whether VLAN 20 has a working DHCP relay/scope.
:::

:::warning Common wireless security pitfalls on CCNA 200-301 v2.0
- **Keeping WEP or WPA-TKIP enabled on a corporate SSID for one legacy device**: compromises the SSID and throttles modern Wi-Fi speeds; isolate legacy hardware on its own WPA2-AES SSID and firewalled VLAN.
- **Confusing the three 802.1X roles**: Client = **Supplicant**, AP/WLC = **Authenticator**, RADIUS = **Authentication Server**.
- **Relying on "Hide SSID" as a security control**: client probe requests and management frames expose hidden SSIDs trivially to any Wi-Fi scanner.
- **Forgetting to validate the RADIUS server certificate in PEAP/EAP-TLS**: allows rogue evil-twin APs to harvest user credentials.
- **Putting guest Wi-Fi in the employee VLAN**: always isolate guests on a dedicated VLAN with client-to-client isolation and firewall rules blocking RFC 1918 internal networks.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.5 wireless security checklist
- Compare Open, WEP (RC4, broken), WPA (TKIP, deprecated), WPA2 (AES-CCMP), and WPA3 (SAE, mandatory PMF 802.11w, forward secrecy, OWE, 192-bit Enterprise).
- Identify the 802.1X roles (Supplicant, Authenticator, Authentication Server / RADIUS UDP 1812/1813) and compare EAP-TLS (mutual certificates) vs PEAP.
- Design segmented SSIDs (`CORP`, `IOT-LAB`, `GUEST`) and distinguish join/EAP failures from post-association VLAN/DHCP failures.
:::
