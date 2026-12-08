---
id: mist-l-2.2
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-2.2]
lang: en
title: "Initial configuration: prerequisites, claiming, sites, templates, labels, and policies"
summary: "Factory resets, firewall prerequisites, organizations and sites, device claiming and onboarding, configuration templates, labels, and WxLAN policies."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/ports-enable-firewall/
    title: "Ports to Enable on Your Firewall (Mist Documentation)"
    checked: 2026-12-08
    expect: ["TCP 443", "api-ws.mist.com"]
  - url: https://www.mist.com/documentation/factory-reset-ap/
    title: "Factory Reset AP (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Reset button", "DHCP"]
  - url: https://www.mist.com/documentation/claiming-aps/
    title: "Claiming APs (Mist Documentation)"
    checked: 2026-12-08
    expect: ["activation code", "claim code", "QR code"]
  - url: https://www.mist.com/documentation/config-templates-and-hierarchy/
    title: "Config Templates and Hierarchy (Mist Documentation)"
    checked: 2026-12-08
    expect: ["global template", "override"]
  - url: https://www.mist.com/documentation/wxlan-access-policy/
    title: "WxLAN Access Policy (Mist Documentation)"
    checked: 2026-12-08
    expect: ["WxLAN policies", "user label", "Micro-Segmentation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your team is opening a new regional clinic. Four Mist APs arrived from a test lab with old static IP settings, and two new Juniper EX switches are still in their shipping boxes. Before the Monday clinical go-live, you must reset the lab APs to factory defaults, verify the branch firewall allows Mist Cloud connectivity, create the organization and site structure with site variables, claim and assign all devices, apply a standardized switch and WLAN configuration template, and enforce micro-segmentation between clinical tablets and guest devices using labels and WxLAN policies.

## What you need to know

### Factory defaults and network prerequisites

When reusing a Mist AP from a lab or prior deployment, start by checking its IP settings in the dashboard: if it had a static IP, switch its AP Details IP setting back to **DHCP** before resetting so it can obtain an address on the new LAN. To perform a **hardware factory reset**:

1. Power off the AP.
2. Press and hold the **Reset button** while powering the AP back on.
3. Keep holding until the boot sequence begins (when the green and yellow LEDs start blinking).

For a Mist AP, switch, or WAN edge to join and stay connected to the Mist Cloud, the local network must provide:

- **DHCP, DNS, and NTP**: Valid IP lease (unless static), working DNS resolution for Mist cloud hosts, and accurate NTP for TLS handshake validation.
- **PoE power**: Appropriate 802.3af/at/bt PoE budget on the switch port so AP radios do not run in reduced-power mode.
- **Outbound firewall ports**: Mist uses **TCP 443** (HTTPS/TLS) outbound from devices to regional cloud endpoints. On Global 01, for example, APs and portals communicate with `manage.mist.com`, `api.mist.com`, `api-ws.mist.com` (WebSocket API), and `portal.mist.com`, while other regions (`Global 02` through `APAC 01`) use their corresponding regional hostnames. If you receive Mist webhooks, allow inbound HTTPS from the published static Webhook source IP addresses for your cloud instance.

### Organizations, sites, and site variables

Mist organizes resources in a clear hierarchy: **Organization -> Site Groups (optional) -> Sites -> Devices**. After verifying a new Mist account, you create an **Organization** (`My Account > Utilities > Create Organization` or on the welcome screen). Inside the organization, you create **Sites** (`Organization > Site Configuration`) representing physical offices, campuses, or stores.

To avoid building separate templates for every branch, Mist supports **Site Variables**. Under `Organization > Site Configuration`, you define variables such as `{{WAN0_PFX}}` or `{{SPOKE_LAN1_VLAN}}` per site. Templates reference those variables (for example `{{WAN0_PFX}}.0/24`), and Mist substitutes each site's values when rendering configuration.

### Device claiming and onboarding

Mist offers three ways to claim Access Points into `Organization > Inventory`:

1. **Activation Code**: Sent by Juniper Sales Operations for an order. Entering it under `Organization > Subscriptions > Apply Activation Code` (or `Add Activation Code`) claims all ordered APs and activates their subscriptions in one step.
2. **Claim Code**: Entering the individual alphanumeric claim code printed on the back of an AP under `Organization > Inventory > Claim APs`.
3. **QR Code**: Scanning the QR code on the back of the device with the **Mist AI mobile app** (iOS or Android).

After devices appear in `Organization > Inventory`, you assign them to a site (`Assign to Site`) and enable configuration management where required. For wired switches and WAN edges, **greenfield** (cloud-ready) devices onboard via QR or activation code with Zero-Touch Provisioning (ZTP), whereas **brownfield** (existing Junos) EX switches and SRX gateways can be **adopted** by pasting Mist-generated Junos outbound SSH/telemetry configuration onto the device.

### Templates and configuration hierarchy

**Configuration Templates** (for WLANs, switches, and WAN edges) let you define shared networks, VLANs, port profiles, RADIUS servers, and policies once at the organization level and apply them to multiple sites or site groups. Mist uses an **inheritance and override** model:

1. **Organization (global) template**: Applied to sites or site groups, pushing baseline settings such as a global RADIUS server (`192.168.1.10`) or standard VLANs.
2. **Site-level configuration**: Inherits template settings and can **override** specific values for that site (for example, pointing that branch to a local RADIUS server `172.20.1.10`).
3. **Device-level configuration**: Overrides both the global template and the site configuration for a single switch or AP.

Note one important exception: custom **CLI snippets** on switches are combined rather than purely overwritten, forming a cumulative configuration alongside inherited template settings.

### Labels and WxLAN policies

**Labels** are reusable tags that classify users, client devices, or network resources for policies and WLAN targeting. You can create labels at two scopes:

- **Organization labels** (`Organization > Labels`): Referenced inside organization-level WLAN Config Templates and policies across multiple sites.
- **Site labels** (`Site > Labels`): Scoped strictly to that individual site and also populated when you dynamically tag a client or AP from its detail page.

Items you can label include AAA attributes, Wi-Fi clients (by MAC or name), BLE assets, app clients, WLANs, Access Points, IP addresses, hostnames, and application ports.

**WxLAN Access Policies** use **User Labels** (source, left side) and **Resource Labels** or built-in resource types (destination, right side) to allow or deny traffic directly at the Mist AP for **micro-segmentation**, role-based access, and **least privilege**. When a wireless client connects to a template-managed WLAN, Mist evaluates **organization-level policies in the Config Template first**; only if no organization policy rule matches does Mist evaluate **site-level WxLAN policies**.

## How it works in practice

Follow this Day 0 to Day 1 sequence to bring the regional clinic online cleanly.

Step 1: Verify the clinic firewall permits outbound `TCP 443` to your regional Mist Cloud endpoints (for Global 01: `manage.mist.com`, `api.mist.com`, `api-ws.mist.com`, and `portal.mist.com`) and confirm DHCP offers leases on the AP management VLAN.

Step 2: Reset the four reused lab APs by holding the **Reset button** while powering them on until the green and yellow LEDs blink, then claim all APs and new EX switches using the order **Activation Code** (`Organization > Subscriptions`) or **QR Code** in the Mist AI app.

Step 3: Create site `Clinic-North` under `Organization > Site Configuration`, define site variables (`SITE_CORP_VLAN = 110`, `SITE_IOT_VLAN = 130`, `SITE_RADIUS_IP = 172.20.10.50`), and assign the claimed devices to `Clinic-North`.

Step 4: Build an organization-level **Config Template** referencing the site variables, attach it to the `Clinic` site group, and override only the local RADIUS server IP at `Clinic-North` if needed.

Step 5: Define Org Labels and a WxLAN Policy (matching the Mist API structure below) so clinical tablets (`User Label: Clinical-Staff`) can reach EHR servers (`Resource Label: EHR-Subnets`) while guest devices are blocked from internal RFC 1918 subnets:

```json
{
  "name": "Clinic-Template-WxLAN-Rules",
  "rules": [
    {
      "name": "Allow-Clinical-to-EHR",
      "src_tags": ["label-clinical-staff"],
      "dst_allow_wxtags": ["label-ehr-subnets"],
      "enabled": true,
      "action": "allow"
    },
    {
      "name": "Isolate-Guest-from-Internal",
      "src_tags": ["label-guest-users"],
      "dst_deny_wxtags": ["label-internal-rfc1918"],
      "enabled": true,
      "action": "deny"
    }
  ]
}
```

### Organization-level versus site-level scope

| Feature | Organization level | Site level | Precedence / interaction |
|---|---|---|---|
| Config Templates | Defined once, bound to sites/groups | Site settings inherit template values | Site overrides Org; device overrides Site |
| Labels | Created under `Organization > Labels` | Created under `Site > Labels` | Org labels work in Org templates; Site labels work only on that site |
| WxLAN Policies | Configured inside Org Config Template | Configured on the individual Site | Org policy evaluated first; Site policy checked only if no Org rule matches |
| Site Variables | Referenced inside Org templates (`{{VAR}}`) | Values populated per Site | Lets one template scale across many branch subnets and VLANs |

## Common pitfalls

- **Factory-resetting an AP that still has a static IP in a new DHCP-only VLAN, or forgetting to wait for the green/yellow LED blink.** Always verify DHCP expectations and hold the reset button through power-on until the boot LED pattern starts.
- **Connecting an AP directly to an ISP modem without a LAN router or DHCP server.** The AP may reach the cloud, yet wireless clients cannot obtain local DHCP addresses or reach local resources.
- **Assuming site-level WxLAN policies override organization-level policies.** For WxLAN policies, Mist evaluates organization-level Config Template policies first; site-level rules apply only if no organization rule matches.
- **Trying to reference a Site Label inside an Organization Config Template.** Site labels exist only within their site and cannot be attached to organization-wide WLAN templates.
- **Forgetting outbound `TCP 443` access to `api-ws.*` or regional cloud hosts.** Allowing only `manage.mist.com` breaks device WebSocket connections or regional cloud instances like `manage.eu.mist.com`.

## Exam focus

- Know the AP hardware factory reset sequence and network prerequisites (DHCP, DNS, PoE, outbound TCP 443 endpoints).
- Distinguish the three claiming methods (**activation code**, **claim code**, **QR code**) and greenfield claiming vs brownfield adoption.
- Understand the **Organization -> Site -> Device** configuration inheritance and override hierarchy (including CLI combination behavior).
- Contrast Organization vs Site **Labels** and **WxLAN Access Policies** (Org WxLAN policies evaluate before Site WxLAN policies).
- Know how **Site Variables** keep organization templates reusable across sites with different subnets or VLAN IDs.

## Summary

- Factory-resetting an AP requires holding the Reset button during power-on until the green and yellow LEDs blink.
- Devices require DHCP/IP, DNS, PoE, and outbound TCP 443 to the regional Mist Cloud endpoints (`manage.*`, `api.*`, `api-ws.*`, `portal.*`).
- Devices enter `Organization > Inventory` via Activation Code, Claim Code, or Mist AI app QR scan, or via brownfield adoption for existing Junos switches and gateways.
- Templates flow from Organization to Site to Device with explicit overrides and Site Variables (`{{VAR}}`).
- Labels classify users and resources for WxLAN micro-segmentation, where organization-level template policies are evaluated before site-level policies.
