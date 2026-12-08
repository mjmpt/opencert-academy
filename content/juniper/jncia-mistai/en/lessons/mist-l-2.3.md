---
id: mist-l-2.3
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-2.3]
lang: en
title: "Advanced configuration: subscriptions, certificates, RadSec, and auto-provisioning"
summary: "Managing Mist subscriptions and renewal alerts, RadSec and Mist Access Assurance certificates, and zero-touch auto-provisioning rules."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/subscriptions-and-activations/
    title: "Subscriptions and Activations (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Active", "Expired", "Exceeded", "90 days"]
  - url: https://www.mist.com/documentation/radsec/
    title: "RadSec (Mist Documentation)"
    checked: 2026-12-08
    expect: ["TCP and TLS", "per Organization CA certificate"]
  - url: https://www.mist.com/documentation/mist-access-assurance-server-certificate/
    title: "Mist Access Assurance Server Certificate (Mist Documentation)"
    checked: 2026-12-08
    expect: ["auth.mist.com", "Mist Org CA"]
  - url: https://www.mist.com/documentation/auto-provisioning/
    title: "Auto-Provisioning (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Site Assignment", "Device Profile Assignment", "AP Name Generation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your enterprise just signed a three-year expansion to roll out 400 new Mist APs across 60 branch offices. Security requires all RADIUS authentication traffic traversing the WAN to be encrypted end to end, and your MDM team refuses to leave "Trust on First Use" or "bypass server certificate validation" enabled on employee laptops. Meanwhile, the deployment team does not want engineers manually clicking through `Assign to Site` and renaming 400 APs one by one. You need to audit the organization's subscription headroom, configure Mist certificates and RadSec, and build Auto-Provisioning rules so installers simply plug APs into PoE switch ports.

## What you need to know

### Subscriptions and licensing management

Every Mist Cloud service (Wi-Fi Assurance, Wired Assurance, WAN Assurance, Marvis VNA, Access Assurance, Engagement, Asset Visibility) is governed by organization-level subscriptions viewed under `Organization > Subscriptions`. On this page, you activate new license orders or claim bundled devices with **Apply Activation Code** (codes over 64 characters trigger an `Invalid Key` validation error).

The **Summary View** tracks entitlements across four statuses:

- **Active**: Valid, non-expired subscriptions covering current usage.
- **Expired**: Purchased subscriptions whose term has ended.
- **Exceeded**: Active subscriptions where claimed device usage exceeds the purchased entitlement (`usage > entitlement`).
- **Inactive**: Expired subscriptions that also have zero active usage.

The **Details View** breaks down usage per site and lets you enable or disable subscriptions per site, while the **Orders View** lists Order IDs, Subscription IDs, unit counts, start/end dates, and CSV export. If any subscription is **Expired**, **Exceeded**, or **Active and expiring within 90 days**, Mist displays an application-wide **Subscription Renewal** banner, visible **only to Super User admins**, along with an **Add/Renew** calculator showing the exact renewal counts needed.

### Mist certificates and EAP mutual authentication

In any 802.1X EAP transaction (such as EAP-TLS or EAP-TTLS), authentication is **mutual**: the server validates the client, and the client must validate the server certificate sent during `Server Hello`. Bypassing server certificate validation exposes users to Man-in-the-Middle (MITM) attacks where an attacker can capture credentials, while "Trust on First Use" (TOFU) breaks whenever server certificates rotate.

By default, every Mist organization has its own **private Mist Certificate Authority (Mist Org CA)** that automatically issues:

1. **Access Assurance server certificate**: Issued for `auth.mist.com` by default so client Wi-Fi/LAN profiles trusting the Mist Org CA (or a custom uploaded server certificate chain) can verify the cloud authentication endpoint properly.
2. **RadSec organization CA and per-AP client certificates**: Generated automatically when RadSec is enabled.

### RadSec (RADIUS over TCP and TLS)

Traditional RADIUS runs over UDP (ports 1812/1813) with a shared secret and weak packet protection, making it risky across public or untrusted WAN links. **RadSec** transports RADIUS packets inside an encrypted **TCP and TLS** tunnel.

Mist APs support RadSec directly in WLAN configuration (`Security > Enterprise 802.1X` or MAC Auth, then selecting **RadSec** under Authentication Servers, or via the WLAN API `radsec` object, which causes Mist to ignore legacy `auth_servers`, `acct_servers`, and `coa_server` fields).

Certificate handling depends on your RADIUS backend:

- **With Mist Access Assurance**: Certificate exchange and trust between Mist APs/switches and Access Assurance are handled **automatically**.
- **With an external RadSec server**: Export the **per-organization Mist CA certificate** from `Organization > Settings` and import it into your external RadSec server so it trusts your APs' client certificates; also import your external RadSec server's CA/server certificate into Mist under `Organization > Settings` so APs validate the server.

### Auto-Provisioning rules

**Auto-Provisioning** (`Organization > Settings`) eliminates manual per-AP site assignment, profile binding, and naming. It operates only on APs that are claimed to the organization and not yet assigned to a site, and provides three capabilities:

1. **Site Assignment**: Matches a claimed, unassigned AP to a pre-created site using one of four attributes:
   - **AP Name**: Extracts site text from an AP name pre-populated via Installer APIs (case-sensitive match to the site name).
   - **LLDP System Name**: Parses the site identifier from the upstream switch's LLDP System Name, allowing one rule to handle many sites.
   - **Subnet**: Maps IPv4 CIDRs (`x.x.x.x/x`) to specific sites (simple for small deployments with unique branch subnets; `0.0.0.0/0` matches all APs into one default site/profile).
   - **DNS**: Matches the AP's DNS suffix (configured via API).
2. **Device Profile Assignment**: Runs **after** site assignment, binding the AP to a Device Profile using the same four attributes (AP Name, LLDP System Name, Subnet, DNS).
3. **AP Name Generation**: Runs **after** site assignment and extracts an AP hostname from the upstream switch's **LLDP port description** using built-in regex/parser rules (for example, turning `Westside_site_floor1Lobby` into `floor1Lobby`). It does not overwrite an AP name that already exists unless the AP was unclaimed and reclaimed to wipe its prior config. Every auto-provisioning action writes an entry to **Audit Logs**.

## How it works in practice

Configure subscriptions, RadSec, and Auto-Provisioning for the 60-branch rollout:

Step 1: Under `Organization > Subscriptions`, click **Apply Activation Code** to redeem the 400 new AP subscriptions and check that no existing subscription shows `Exceeded` or expires within 90 days.

Step 2: Export the **Mist Org CA** certificate from `Organization > Settings` for MDM distribution (for Access Assurance `auth.mist.com` server validation) and, if using an external RadSec proxy, upload the RadSec server certificate into `RadSec Certificates`.

Step 3: Enable RadSec on the corporate WLAN via UI or Mist REST API (note that enabling `radsec` overrides legacy UDP `auth_servers`):

```json
{
  "ssid": "Corp-Secure",
  "auth": {
    "type": "eap"
  },
  "radsec": {
    "enabled": true,
    "server_name": "radsec.corp.example.com",
    "servers": [
      { "host": "198.51.100.25", "port": 2083 }
    ]
  }
}
```

Step 4: Standardize upstream switch configs with `LLDP System Name` (e.g., `Branch-Boston`) and `LLDP port description` (e.g., `Boston_Lobby_AP01`), then enable Auto-Provisioning in `Organization > Settings`:

```json
{
  "auto_provision": {
    "enabled": true,
    "auto_assign_site": true,
    "auto_assign_site_rules": [
      { "src": "lldp_system_name", "expression": "Branch-(.*)" },
      { "src": "subnet", "subnet": "10.60.0.0/16", "site_id": "fallback-staging-site-id" }
    ],
    "auto_name_ap": {
      "enabled": true,
      "src": "lldp_port_desc",
      "expression": ".*_(.*_AP[0-9]+)"
    }
  }
}
```

When installers plug an AP into switch port `ge-0/0/10`, the AP claims, joins `Branch-Boston`, binds its Device Profile, and names itself `Lobby_AP01`, logging all three steps in Audit Logs.

### Auto-provisioning Site Assignment methods

| Method | Source attribute | Configuration channel | Best fit |
|---|---|---|---|
| AP Name | Pre-set AP name (via Installer API) | UI & API | Many sites when installers pre-name APs |
| LLDP System Name | Switch LLDP System Name TLV | UI & API | Large multi-site rollouts using one rule |
| Subnet | AP IPv4 subnet (`x.x.x.x/x`) | UI & API | Small deployments with unique branch subnets (`0.0.0.0/0` catch-all) |
| DNS | AP DNS domain suffix | API only (`Org#org-setting`) | Environments with site-specific DHCP DNS suffixes |

## Common pitfalls

- **Waiting for a `Network Admin` to notice an expiring subscription banner.** Mist displays the 90-day / Expired / Exceeded subscription banner **only to Super User admins**.
- **Leaving UDP `auth_servers` and `radsec` active expecting failover between them.** Once `radsec` is enabled on a WLAN, Mist ignores `auth_servers`, `acct_servers`, and `coa_server`.
- **Disabling EAP server certificate validation on client supplicants.** Bypassing server validation exposes credential-based EAP logins to MITM spoofing; deploy the Mist Org CA (for `auth.mist.com`) or your custom CA via MDM.
- **Expecting AP Name Generation to rename an already-named AP or assign a site.** AP Name Generation runs **only after** site assignment and never overwrites an existing AP name unless the AP is unclaimed and reclaimed.
- **Using an unconfigured site name in an LLDP System Name rule.** Extracted site names are case-sensitive and must match an existing pre-created Mist site.

## Exam focus

- Identify the four subscription statuses (`Active`, `Expired`, `Exceeded`, `Inactive`), the 90-day renewal window, and the `Super User`-only banner visibility.
- Explain how **RadSec** secures RADIUS over TCP and TLS, how Mist automatically generates the per-org CA and per-AP certificates, and what external RadSec requires versus Mist Access Assurance.
- Understand **Mist Org CA** and `auth.mist.com` server certificate validation in EAP mutual authentication.
- Distinguish the three **Auto-Provisioning** functions (`Site Assignment`, `Device Profile Assignment`, `AP Name Generation`) and their matching attributes (`AP Name`, `LLDP System Name`, `Subnet`, `DNS`, and `LLDP port description`).

## Summary

- `Organization > Subscriptions` tracks `Active`, `Expired`, `Exceeded`, and `Inactive` licenses, alerting Super Users 90 days before expiration or when usage exceeds entitlement.
- Every Mist organization has a private Mist Org CA that issues `auth.mist.com` server certificates for Access Assurance and per-AP client certificates for RadSec.
- RadSec encrypts RADIUS over TCP and TLS; Mist Access Assurance handles RadSec trust automatically, while external RadSec servers exchange CA certificates with `Organization > Settings`.
- Auto-Provisioning assigns unclaimed-to-site APs using AP Name, LLDP System Name, Subnet, or DNS (API), applies Device Profiles, and generates AP names from LLDP port descriptions.
