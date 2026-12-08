---
id: mist-l-3.3
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-3.3]
lang: en
title: "Mist Access Assurance for cloud-native network access control"
summary: "Cloud-native NAC architecture, global geoaffinity and RadSec tunnels, IdP/MDM integrations, and 802.1X, MAB, and Multi-PSK authentication."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/introduction-to-mist-access-assurance-part-1/
    title: "Introduction to Mist Access Assurance Part 1 (Mist Documentation)"
    checked: 2026-12-08
    expect: ["authentication service", "RadSec", "Intune"]
  - url: https://www.mist.com/documentation/access-assurance-getting-started-guide/
    title: "Access Assurance Getting Started Guide (Mist Documentation)"
    checked: 2026-12-08
    expect: ["802.1X", "MAB", "Multi-PSK", "Mist Auth"]
  - url: https://www.mist.com/documentation/mist-access-architecture-2/
    title: "Mist Access Architecture 2 (Mist Documentation)"
    checked: 2026-12-08
    expect: ["geoaffinity", "redundancy mechanism"]
  - url: https://www.mist.com/documentation/wired-authentication-using-mist-access-assurance/
    title: "Wired Authentication Using Mist Access Assurance (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Mac address authentication bypass", "REST API"]
  - url: https://www.mist.com/documentation/what-should-nac-look-like/
    title: "What Should NAC Look Like (Mist Documentation)"
    checked: 2026-12-08
    expect: ["microservices", "single pane of glass"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your company wants to retire two aging on-premises NAC appliances that require painful manual patch weekends and separate policy consoles for wired switches and wireless APs. Every time an employee fails authentication at a remote branch, helpdesk cannot tell whether the problem is a client certificate, an MDM compliance failure, an unreachable RADIUS server, or an AP misconfiguration. You are designing a migration to **Mist Access Assurance** to support corporate laptops (certificate-based 802.1X with Microsoft Intune checks), conference-room cameras on wired ports (no 802.1X supplicant), and contractor tablets on Wi-Fi without client certificate provisioning.

## What you need to know

### Why cloud-native NAC and Mist Access Assurance architecture

Traditional on-premises NAC deployments require dedicated physical or virtual appliances, complex cluster synchronization, manual upgrades with downtime, and separate administrative tools disconnected from LAN/WLAN telemetry. **Mist Access Assurance** is a cloud-native Network Access Control (NAC) service built on microservices, managed by Juniper Mist with zero-downtime feature upgrades, API-first automation, and a **single pane of glass** inside the Mist dashboard.

Architecturally, Mist separates the **authentication service cloud** into globally distributed pods (Points of Presence) across regions such as US West Coast, US East Coast, Europe, and Asia-Pacific. This distributed layout provides two benefits:

1. **Geoaffinity for low latency**: Based on a site's physical location, authentication traffic (wrapped inside secure TLS-encrypted **RadSec** tunnels from Mist APs and Juniper EX switches) automatically routes to the nearest Access Assurance cloud pod.
2. **Automatic redundancy**: If an Access Assurance pod or component experiences a disruption, authentication traffic fails over automatically to the next nearest global Access Assurance cloud pod, while management visibility remains in your single Mist dashboard.

Every authentication event, session state, failure reason, and endpoint record streams back to the Mist Cloud so SLEs and Marvis correlate NAC behavior directly with client connectivity experience.

### Identity provider and MDM integrations

Rather than duplicating user directories inside the NAC engine, Mist Access Assurance connects directly to cloud **Identity Providers (IdPs)** and **Mobile Device Management (MDM) / UEM** platforms to evaluate identity, group membership, and device posture:

- **Cloud IdPs**: Microsoft Entra ID (Azure AD), Okta, Google Workspace, Ping Identity, plus standards-based directory integrations.
- **MDM / UEM**: Microsoft Intune, Jamf Pro, and similar endpoint management tools to verify device compliance before assigning corporate network access.

Mist's per-organization Mist CA issues the default `auth.mist.com` Access Assurance server certificate (or you can upload a custom server certificate), enabling mutual TLS trust during EAP transactions.

### Authentication methods and onboarding use cases

Mist Access Assurance handles both 802.1X and non-802.1X endpoints across wireless and wired access layers:

- **802.1X (Certificate and Credential-based)**: Supports EAP-TLS (recommended for future-proof, passwordless device/user certificate authentication), EAP-TTLS, and TEAP. Clients present identity or certificates, Access Assurance checks IdP/MDM context, and assigns the matching VLAN, role, or policy.
- **MAC Authentication Bypass (MAB)**: Designed for **wired** endpoints that lack an 802.1X supplicant (such as IP security cameras, environmental sensors, or smart lighting hubs). Admins group approved MAC addresses or MAC OUIs into **Client List labels** (manually or synced from an asset database via the Mist **REST API**) and map matched MAB devices into an isolated IoT VLAN.
- **Multi-PSK (MPSK)**: Designed for **wireless** non-802.1X IoT devices or BYOD setups where provisioning 802.1X supplicants and certificates onto unmanaged devices is impractical.

### Enabling Mist Access Assurance and prerequisites

Prerequisites documented in the Access Assurance Getting Started Guide include Mist APs running firmware `0.6.x` or later and Mist-managed EX switches running supported Junos releases (`20.4R3-S7+`, `21.4R3-S4+`, `22.3R3+`, `22.4R2+`, or `23.1R1+`). Third-party switches and APs can also integrate with Access Assurance through standard RADIUS or RadSec proxies.

Enabling Access Assurance takes two steps in Mist templates:

- **Wireless**: Under `Organization > Wireless > WLAN Templates`, select **Enterprise (802.1X)** (WPA2 or WPA3) and choose **Mist Auth** under Authentication Servers.
- **Wired**: Under `Organization > Wired > Switch Templates`, select **Mist Auth** as the authentication server profile for switch ports.

## How it works in practice

Implement the three-tier policy for corporate laptops, wired IoT cameras, and contractor Wi-Fi in Mist Access Assurance:

Step 1: Verify APs and EX switches meet minimum firmware/Junos prerequisites and connect **Microsoft Entra ID** and **Microsoft Intune** connectors under `Organization > Access > Access Assurance` (or Auth Settings).

Step 2: Create a Client List label (`Approved-IoT-Cameras`) containing the MAC addresses or vendor OUI prefixes of the wired conference-room cameras. You can populate this label automatically from your CMDB using the Mist REST API:

```bash
# Create or update an Org NAC Tag / Client List for wired MAB cameras via Mist REST API
curl -sS -X POST \
  -H "Authorization: Token ${MIST_ORG_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Approved-IoT-Cameras",
    "type": "match",
    "match": "client_mac",
    "values": ["001788a1b2c3", "001788d4e5f6"]
  }' \
  "https://api.mist.com/api/v1/orgs/${MIST_ORG_ID}/nactags"
```

Step 3: Define ordered **Auth Policies** in Mist Access Assurance:
- Rule 1 (`Wired-Cert-Corp`): Match `Wired` + `802.1X Certificate` + `Intune Compliant == True` -> Assign `Corp-VLAN` (VLAN 100).
- Rule 2 (`Wireless-Cert-Corp`): Match `Wireless` + `EAP-TLS` + `Intune Compliant == True` -> Assign `Corp-VLAN` (VLAN 100).
- Rule 3 (`Wired-IoT-MAB`): Match `Wired` + `MAB` + `Client Label: Approved-IoT-Cameras` -> Assign `IoT-VLAN` (VLAN 3000).

Step 4: Enable **Mist Auth** in the WLAN Template (`Security: Enterprise 802.1X`) and Switch Template, and configure a separate **Multi-PSK** SSID for contractor tablets that cannot enroll in 802.1X.

### Access Assurance onboarding options compared

| Method | Media | Supplicant required? | Identity / verification mechanism | Best use case |
|---|---|---|---|---|
| 802.1X (EAP-TLS) | Wireless & Wired | Yes | X.509 client & server certificates (mutual TLS) | Managed corporate laptops and phones (recommended) |
| 802.1X (EAP-TTLS / TEAP) | Wireless & Wired | Yes | Server cert + user credentials / IdP check | Environments transitioning from passwords to certs |
| MAB | Wired | No | Switch-sent MAC address matched against Client List / OUI labels | Wired IoT (cameras, badge readers, lighting hubs) |
| Multi-PSK (MPSK) | Wireless | No | Unique per-device/group passphrases on one SSID | Wireless IoT and unmanaged BYOD endpoints |

## Common pitfalls

- **Deploying MAB without restricting it to approved MAC/OUI labels and an isolated VLAN.** Unfiltered MAB grants access to any spoofed MAC address; always pair MAB with approved Client List labels and restricted IoT VLANs/policies.
- **Trying to deploy 802.1X certificates onto headless wireless IoT sensors or unmanaged contractor devices.** Use **Multi-PSK** for wireless non-802.1X endpoints and **MAB** for wired non-802.1X endpoints.
- **Configuring separate UDP RADIUS servers in the WLAN template instead of selecting `Mist Auth`.** Selecting `Mist Auth` automatically establishes the RadSec tunnel to the nearest geoaffinity Access Assurance cloud pod.
- **Assuming Access Assurance requires deploying local NAC virtual appliances at every regional office.** Access Assurance runs as a multi-region cloud microservices platform with automatic failover across global PoPs.
- **Ignoring Junos minimum release requirements on EX switches.** Older EX switch releases below the Access Assurance baseline lack the required cloud-NAC and RadSec support.

## Exam focus

- Explain why **Mist Access Assurance** removes traditional on-premises NAC appliances (microservices, automatic upgrades, API-driven, single pane of glass with Mist AI).
- Understand **geoaffinity**, global Access Assurance PoPs, automatic **redundancy/failover**, and **RadSec** tunnels from APs/switches.
- Know the supported **IdP** (Azure AD/Entra ID, Okta, Google Workspace, Ping) and **MDM** (Intune, Jamf) integrations.
- Match each authentication mechanism (**802.1X EAP-TLS/TTLS**, **MAB**, **Multi-PSK**) to wired vs wireless and managed vs non-802.1X endpoints.
- Know how to enable Access Assurance (`Mist Auth` in WLAN Templates and Switch Templates).

## Summary

- Mist Access Assurance is a cloud-native, microservices-based NAC platform integrated directly into the Mist dashboard and AI engine.
- Global authentication pods use geoaffinity and TLS-encrypted RadSec tunnels for low-latency authentication and automatic regional failover.
- Integrations with cloud IdPs (Okta, Entra ID, Google) and MDMs (Intune, Jamf) allow identity-based and posture-based policy enforcement.
- Access Assurance supports certificate/credential 802.1X for managed devices, MAB with REST-managed MAC/OUI labels for wired IoT, and Multi-PSK for wireless IoT/BYOD.
