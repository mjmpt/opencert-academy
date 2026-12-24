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
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/task/ap-factory-reset.html
    title: "Reset an AP to the Factory-Default Configuration (HPE Mist)"
    checked: 2026-12-23
    expect: ["Set IP Address to DHCP", "green-off-yellow-off", "valid IP address from the DHCP server"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/ref/firewall-ports-to-open.html
    title: "Firewall Ports and IP Addresses for Firewall Configuration (HPE Mist)"
    checked: 2026-12-23
    expect: ["manage.eu.mist.com (TCP 443)", "api.eu.mist.com (TCP 443)", "api-ws.eu.mist.com (TCP 443)"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/task/inventory-assign-devices-to-sites.html
    title: "Assign APs to Sites (HPE Mist)"
    checked: 2026-12-23
    expect: ["Unassigned on the Inventory page", "Organization > Inventory", "Assign to Site"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/auto-provision-site.html
    title: "Automatically Assign Devices to Sites (HPE Mist)"
    checked: 2026-12-23
    expect: ["claimed or adopted into your organization", "not yet assigned to a site", "Organization > Admin > Settings"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/concept/configuration-objects.html
    title: "Configuration Objects and Hierarchy (HPE Mist)"
    checked: 2026-12-23
    expect: ["organization", "site", "device"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/task/mist-wlan-template-create-labels.html
    title: "Using Labels in a WxLAN Policy (HPE Mist)"
    checked: 2026-12-23
    expect: ["Organization > Wireless | Labels", "site-level policy", "only organization-level labels"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-wireless/topics/topic-map/wxlan-policy.html
    title: "WxLAN Access Policies (HPE Mist)"
    checked: 2026-12-23
    expect: ["until it finds a rule where all user labels are satisfied", "network segmentation", "least privilege"]
  - url: https://www.juniper.net/documentation/us/en/software/mist/mist-management/topics/task/add-site.html
    title: "Configure a Site (HPE Mist)"
    checked: 2026-12-23
    expect: ["Configure a Site", "name, time zone, and location"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Clinic launch: AP reset, onboarding, and segmentation

Your team is opening a new regional clinic. Four Mist APs arrived from a test lab with old static IP settings, and two new Juniper EX switches are still in their shipping boxes. Before the Monday clinical go-live, you must reset the lab APs to factory defaults, verify the branch firewall allows Mist Cloud connectivity, create the organization and site structure with site variables, claim and assign all devices, apply a standardized switch and WLAN configuration template, and enforce micro-segmentation between clinical tablets and guest devices using labels and WxLAN policies.

## Mist prerequisites, hierarchy, and policy scope

### Factory defaults and network prerequisites

When reusing a Mist AP from a lab or prior deployment, open `Organization > Access Points`, select the AP, set `IP Address` to **DHCP**, and save before resetting. A reset removes the existing configuration, and the AP must receive a valid DHCP address to reconnect to Mist Cloud. To perform the hardware factory reset:

1. Power off the AP.
2. Use a thin pointed object to press and hold the **Reset button** while powering the AP on.
3. Keep holding while the LED blinks red, pauses, and returns to red blinking. Release the button when the LED begins the `green-off-yellow-off` pattern.
4. After the AP finishes booting, green and yellow blinking means it is attempting to connect to Mist Cloud. Verify it receives an address and appears in the intended organization before claiming or assigning it again.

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

When reviewing a template change, inspect the rendered configuration and the target device rather than assuming a site override replaced every inherited value. Record the intended owner and scope for each setting so a later device-level change does not silently diverge from the organization baseline.

### Labels and WxLAN policies

**Labels** classify users and resources for WLAN policies. Create organization-level labels from `Organization > Wireless | Labels` before building a template policy. The WxLAN policy editor exposes organization-level labels for template rules; do not make a rollout depend on a site-level label appearing in an organization template. Keep any local site labels scoped to their site and verify their availability in the current site policy editor before using them.

The available label types depend on whether a label represents a user or a resource. The current policy guide lists user types such as AAA Attribute, Access Point, Wi-Fi Client, and WLAN, and resource types such as Application, Hostname, IP Address, and Port. Choose a type based on the identity or destination the policy must match, then validate the value against a known client or resource.

**WxLAN Access Policies** match users on the left with resources on the right, then allow or deny access for segmentation and least privilege. Rules are evaluated from the top down, and the first matching rule is applied. A WLAN template policy takes precedence over a site policy when its rule matches. Put narrow, intentional exceptions ahead of broad rules, and finish with an explicit default decision that matches the use case.

## Day 0 to Day 1 clinic acceptance

Follow this Day 0 to Day 1 sequence to bring the regional clinic online cleanly.

Step 1: Verify the clinic firewall permits outbound `TCP 443` to the regional Mist endpoints in the current firewall reference. For this EMEA 01 case, check `manage.eu.mist.com`, `api.eu.mist.com`, `api-ws.eu.mist.com`, and `portal.eu.mist.com`. Confirm DNS resolution and a valid DHCP lease from the AP management VLAN. Use FQDN-based rules because vendor endpoint IP addresses can change.

Step 2: For each reused AP, confirm the management VLAN has DHCP, save its address setting as `DHCP`, and perform the documented Reset button sequence. Wait for the post-reset green/yellow cloud-connection blink, then verify the device is visible before claiming it. Claim the new APs and EX switches using the approved **Activation Code** under `Organization > Subscriptions`, individual device claim codes in Inventory, or the Mist AI app QR workflow supported for the device.

:::predict Predict the Inventory state: an AP is in the organization but has not been assigned to a site. What status should the AP show, and what portal action moves it into the clinic site?
The AP appears as `Unassigned` under `Organization > Inventory`. Select the AP, choose `More > Assign to Site`, select the existing `Clinic-North` site, and confirm the assignment. Then verify that the AP appears under that site and continues to show its actual connection state. A site assignment is not proof of cloud connectivity, so check both scope and status before applying a template.
:::

Step 3: Create site `Clinic-North` under `Organization > Site Configuration`, define site variables (`SITE_CORP_VLAN = 110`, `SITE_IOT_VLAN = 130`, `SITE_RADIUS_IP = 172.20.10.50`), and assign the claimed devices to `Clinic-North`.

Step 4: Build an organization-level **Config Template** referencing the site variables, attach it to the `Clinic` site group, and override only the local RADIUS server IP at `Clinic-North` if needed.

Step 5: In the WLAN template policy editor, create organization-level labels for the approved clinical identity and EHR destination. Add an allow rule for `Clinical-Staff` to `EHR-Subnets`, then a deny rule for `Guest-Users` to the approved internal address resources. Keep guest-to-internet access separate from internal-resource access. Confirm the rule order in the visual policy and verify each case with a test client. Mist evaluates the first matching rule, so a broad allow above the guest deny would defeat the intended restriction.

### Organization-level versus site-level scope

| Feature | Organization level | Site level | Precedence / interaction |
|---|---|---|---|
| Config Templates | Defined once, bound to sites/groups | Site settings inherit template values | Site overrides Org; device overrides Site |
| Labels | `Organization > Wireless | Labels` provides labels for WLAN template policy rules | Site context is separate | Confirm label availability in the current policy editor before relying on scope |
| WxLAN Policies | Configured inside Org Config Template | Configured on the individual Site | Org policy evaluated first; Site policy checked only if no Org rule matches |
| Site Variables | Referenced inside Org templates (`{{VAR}}`) | Values populated per Site | Lets one template scale across many branch subnets and VLANs |

## Onboarding and policy mistakes

- **Factory-resetting an AP that still has a static IP in a new DHCP-only VLAN, or forgetting to wait for the green/yellow LED blink.** Always verify DHCP expectations and hold the reset button through power-on until the boot LED pattern starts.
- **Connecting an AP directly to an ISP modem without a LAN router or DHCP server.** The AP may reach the cloud, yet wireless clients cannot obtain local DHCP addresses or reach local resources.
- **Assuming site-level WxLAN policies override organization-level policies.** For WxLAN policies, Mist evaluates organization-level Config Template policies first; site-level rules apply only if no organization rule matches.
- **Assuming a label appears in every policy scope.** The WxLAN template editor exposes organization-level labels. Create and verify the label at the supported scope before publishing the policy.
- **Forgetting outbound `TCP 443` access to regional WebSocket or device hosts.** Allowing only the admin portal can leave cloud management or device connectivity incomplete. Compare the firewall rules with the current region-specific vendor table and test DNS from the AP management VLAN.

## JN0-253 objective checks

- Know the AP hardware factory reset sequence and network prerequisites (DHCP, DNS, PoE, outbound TCP 443 endpoints).
- Distinguish the three claiming methods (**activation code**, **claim code**, **QR code**) and greenfield claiming vs brownfield adoption.
- Understand the **Organization -> Site -> Device** configuration hierarchy, and verify how the target object inherits or overrides each setting.
- Contrast Organization vs Site **Labels** and **WxLAN Access Policies** (Org WxLAN policies evaluate before Site WxLAN policies).
- Know how **Site Variables** keep organization templates reusable across sites with different subnets or VLAN IDs.

## Clinic rollout decision summary

- Factory-resetting an AP requires holding the Reset button during power-on until the green and yellow LEDs blink.
- Devices require DHCP/IP, DNS, PoE, and outbound TCP 443 to the regional Mist Cloud endpoints (`manage.*`, `api.*`, `api-ws.*`, `portal.*`).
- Devices enter `Organization > Inventory` via Activation Code, Claim Code, or Mist AI app QR scan, or via brownfield adoption for existing Junos switches and gateways.
- Templates flow from Organization to Site to Device with explicit overrides and Site Variables (`{{VAR}}`).
- Labels classify users and resources for WxLAN micro-segmentation, where organization-level template policies are evaluated before site-level policies.
