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
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/manage-subscriptions.html
    title: "Manage Subscriptions (HPE Mist)"
    checked: 2026-12-23
    expect: ["activate subscriptions", "assign them to sites", "monitor their status"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/concept/subscription-status.html
    title: "Subscription Status (HPE Mist)"
    checked: 2026-12-23
    expect: ["Active", "Expired", "Exceeded", "Inactive"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/topic-map/radius-configuration.html
    title: "Enable WPA2/WPA3 Enterprise (802.1X) Security on a WLAN (HPE Mist)"
    checked: 2026-12-23
    expect: ["RadSec", "TCP and TLS", "Authentication Servers"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-access/topics/topic-map/access-assurance-certificate-generate.html
    title: "Use Digital Certificates (HPE Mist Access Assurance)"
    checked: 2026-12-23
    expect: ["auth.mist.com", "Mist Org CA", "default server certificate"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/manage-certificates.html
    title: "Manage Certificates (HPE Mist)"
    checked: 2026-12-23
    expect: ["Mist Certificate", "RadSec Certificates", "AP RadSec Certificate"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/concept/org-settings-auto-provision.html
    title: "Auto-Provisioning (HPE Mist)"
    checked: 2026-12-23
    expect: ["Site Assignment", "Device Profile Assignment", "AP Name Generation", "Audit Logs"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/auto-provision-site.html
    title: "Automatically Assign Devices to Sites (HPE Mist)"
    checked: 2026-12-23
    expect: ["not yet assigned to a site", "LLDP System Name", "DNS suffix"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/auto-provision-profile.html
    title: "Automatically Assign Device Profiles to Access Points (HPE Mist)"
    checked: 2026-12-23
    expect: ["AP model", "DNS suffix", "Preview box"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/auto-generate-ap-name.html
    title: "Automatically Assign Device Names (HPE Mist)"
    checked: 2026-12-23
    expect: ["LLDP Port Description", "does not rename an AP that already has a name", "Preview box"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Branch expansion: subscriptions, RadSec, and AP automation

Your enterprise just signed a three-year expansion to roll out 400 new Mist APs across 60 branch offices. Security requires all RADIUS authentication traffic traversing the WAN to be encrypted end to end, and your MDM team refuses to leave "Trust on First Use" or "bypass server certificate validation" enabled on employee laptops. Meanwhile, the deployment team does not want engineers manually clicking through `Assign to Site` and renaming 400 APs one by one. You need to audit the organization's subscription headroom, configure Mist certificates and RadSec, and build Auto-Provisioning rules so installers simply plug APs into PoE switch ports.

## Subscription, certificate, and provisioning behavior

### Subscriptions and licensing management

Every Mist Cloud service (Wi-Fi Assurance, Wired Assurance, WAN Assurance, Marvis VNA, Access Assurance, Engagement, Asset Visibility) is governed by organization-level subscriptions viewed under `Organization > Subscriptions`. On this page, you activate new license orders or claim bundled devices with **Apply Activation Code** (codes over 64 characters trigger an `Invalid Key` validation error).

The Subscriptions page shows four statuses. **Active** means the subscription is valid. **Expired** means its term ended. **Exceeded** means the number of APs with the subscription feature enabled is above the license limit. **Inactive** can mean a purchased subscription has not been activated, or an expired subscription has no usage. Check the subscription name, entitlement, enabled-device usage, and renewal date together; a status by itself does not identify which sites need attention.

The dashboard supports activation, site assignment, renewal, and order review. HPE documentation describes renewal recommendations for expired items and active subscriptions due to expire within 90 days. Treat the dashboard recommendation as a planning prompt, then compare the required quantity with the deployment plan and procurement record. Subscription state is not a device-health signal: an AP can remain connected while a subscription is expired, although support and portal access consequences can apply under the vendor’s terms.

### Mist certificates and EAP mutual authentication

In certificate-based 802.1X authentication such as EAP-TLS, both sides need a valid trust path: Mist Access Assurance validates the client certificate, and the client validates the server certificate and expected name. Disabling server validation removes an important protection against an impersonated authentication service. Do not equate this with every EAP method; check the selected method and client profile.

For Access Assurance, each organization has a private **Mist Org CA**. Unless a custom server certificate is configured, the service presents a default server certificate for `auth.mist.com` signed by that organization CA. Client profiles must trust the correct CA and, when configured, validate the expected server name. RadSec has a separate certificate workflow: Mist can generate an organization CA and AP certificates, while the external RADIUS server must trust the Mist certificate. Keep the two certificate paths distinct in the change plan.

### RadSec (RADIUS over TCP and TLS)

Traditional RADIUS runs over UDP (ports 1812/1813) with a shared secret and weak packet protection, making it risky across public or untrusted WAN links. **RadSec** transports RADIUS packets inside an encrypted **TCP and TLS** tunnel.

For an enterprise WLAN, open its `Authentication Servers` settings and select the supported RadSec option. RadSec transports RADIUS over TCP and TLS. Validate the RADIUS server name, certificate chain, and client trust on both sides before enabling it for the production SSID. Do not copy a guessed API payload into an organization; use the current API reference for the exact object schema when automating a change.

Certificate handling depends on your RADIUS backend:

- **With Mist Access Assurance**: Mist generates organization and AP certificates for the service workflow; still verify client-side trust and the configured authentication policy.
- **With an external RadSec server**: Under `Organization > Admin > Settings`, copy the Mist certificate to the RadSec server so it can validate AP certificates. Add the RadSec server certificate to the Mist organization so APs can validate the server. If using a custom AP RadSec certificate, follow the separate certificate workflow and protect its private key.

### Auto-Provisioning rules

**Auto-Provisioning** is configured from `Organization > Admin > Settings` using `Configure Auto-Provisioning`. It operates on connected claimed or adopted devices. Site Assignment applies to devices that are not yet assigned to a site; profile assignment and AP naming are separate tasks. The workflow offers three capabilities:

1. **Site Assignment**: Matches a connected, claimed or adopted AP that is not yet assigned to a pre-created site. Current rules can use device name, AP model, DNS suffix, LLDP System Name, or the AP subnet. For name-derived matches, the extracted value must exactly match the configured site name. Model-to-site tables are useful when separate AP models map to separate deployment areas.
2. **Device Profile Assignment**: Applies to a connected AP already assigned to a site that does not yet have a device profile. Rules can use device name, AP model, DNS suffix, LLDP System Name, or subnet. Any extracted name must match an existing device profile; use `Preview` before saving.
3. **AP Name Generation**: For a connected AP assigned to a site, a rule can derive a name from its MAC address or LLDP port description. Use the `Preview` box with a representative source string before saving. Mist does not rename an AP that already has a name. Auto-provisioning actions are recorded in Audit Logs.

## Pilot change and acceptance evidence

Configure subscriptions, RadSec, and Auto-Provisioning for the 60-branch rollout. Treat each device assignment as a controlled change, and test with a single pilot AP before expanding rules to every branch:

Step 1: Under `Organization > Subscriptions`, click **Apply Activation Code** to redeem the 400 new AP subscriptions and check that no existing subscription shows `Exceeded` or expires within 90 days.

Step 2: For the external RadSec case, open `Organization > Admin > Settings` and review the certificate instructions. Copy the Mist Certificate to the RadSec server for AP certificate validation, then add the external server certificate under RadSec Certificates so Mist APs can validate that server. Do not distribute a private key in an MDM profile.

Step 3: On a pilot WLAN, select the RadSec authentication option in `Authentication Servers`. Record the configured server name and address, confirm both certificate directions, and test with a managed client that validates the server certificate. The acceptance record should show a successful EAP authentication and a failed negative test when the client is deliberately given an untrusted server chain. Do not disable certificate validation to make the test pass.

Step 4: In `Organization > Admin > Settings > Configure Auto-Provisioning`, first enable `Site Assignment` and select the AP tab. Build a rule from the upstream switch `LLDP System Name` that extracts an exact pre-created site name. Enter `Branch-Boston` in the preview and verify that the displayed result is an existing site, not a near match. Then configure `Device Profile Assignment` and `AP Name Generation` as separate rules. For naming, preview a known LLDP port description such as `Boston_Lobby_AP01`; verify the resulting AP name before saving.

For the pilot acceptance, connect one claimed, unassigned AP to the approved port. Confirm it becomes connected, is assigned to `Branch-Boston`, receives the expected device profile, and has the derived name only if it was previously unnamed. Review Audit Logs for each action. If the preview extracts `Boston` but the configured site is `Branch-Boston`, the rule will not match; adjust the parser or source string rather than creating duplicate site names.

### Auto-provisioning Site Assignment methods

| Method | Source attribute | Configuration channel | Best fit |
|---|---|---|---|
| AP Name | Pre-set AP name, optionally via Installer API | UI & API | When a device name encodes a known site |
| LLDP System Name | Switch LLDP System Name TLV | UI & API | Multi-site rollouts with consistent switch naming |
| AP model | AP hardware model | UI & API | Model-to-site mapping where the deployment plan supports it |
| Subnet | AP IPv4 subnet (`x.x.x.x/x`) | UI & API | Sites with distinct management subnets; avoid an unreviewed catch-all |
| DNS | AP DNS suffix | UI and API | Sites with distinct DHCP-provided DNS suffixes |

## Subscription and provisioning failure patterns

- **Treating a subscription status as proof that the AP is offline or unsupported.** Check the entitlement, enabled-device usage, renewal date, and current vendor terms; subscription state and connectivity state are different evidence.
- **Assuming an older RADIUS configuration is automatically equivalent to the RadSec design.** Validate the selected authentication server and certificate trust as a separate path using the current WLAN settings and vendor API schema.
- **Disabling EAP server certificate validation on client supplicants.** Bypassing server validation exposes credential-based EAP logins to MITM spoofing; deploy the Mist Org CA (for `auth.mist.com`) or your custom CA via MDM.
- **Expecting AP Name Generation to rename an already-named AP or assign a site.** AP Name Generation does not rename an AP that already has a name. Verify the preview and current device state before applying a name rule.
- **Using an unconfigured site name in an LLDP System Name rule.** Extracted site names are case-sensitive and must match an existing pre-created Mist site.

## JN0-253 objective checks

- Identify the subscription statuses (`Active`, `Expired`, `Exceeded`, `Inactive`) and use entitlement, feature-enabled AP count, and renewal date to explain the status.
- Explain how **RadSec** carries RADIUS over TCP and TLS, and distinguish the certificate steps for Mist Access Assurance and an external RadSec server.
- Understand **Mist Org CA** and `auth.mist.com` server certificate validation in EAP mutual authentication.
- Distinguish the three **Auto-Provisioning** functions (`Site Assignment`, `Device Profile Assignment`, `AP Name Generation`) and their matching attributes (`AP Name`, `LLDP System Name`, `Subnet`, `DNS`, and `LLDP port description`).

## Branch rollout decision summary

- `Organization > Subscriptions` tracks `Active`, `Expired`, `Exceeded`, and `Inactive` states and provides renewal information for subscriptions approaching expiration.
- Access Assurance can present a default `auth.mist.com` server certificate signed by the organization Mist Org CA. RadSec uses a separate organization/AP certificate workflow.
- RadSec carries RADIUS over TCP and TLS. For external servers, follow the current certificate instructions under `Organization > Admin > Settings` and validate trust in both directions.
- Auto-Provisioning uses device attributes for site assignment, profile assignment, and AP name generation. Site assignment requires a connected claimed device not already assigned to a site; validate each rule with Preview and Audit Logs.
