---
id: mist-l-7.2
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-7.2]
lang: en
title: "Mist support options, updates, and documentation"
summary: "Opening and tracking Mist support tickets and RMAs, controlling Mist Support Access, reviewing update advisories, and navigating documentation."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/open-support-ticket-2/
    title: "How to Open a Support Ticket (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Support Tickets", "Urgent priority", "AP MAC address"]
  - url: https://www.mist.com/documentation/historical-support-tickets/
    title: "Historical Support Tickets (Mist Documentation)"
    checked: 2026-12-08
    expect: ["120 days", "archived"]
  - url: https://www.mist.com/documentation/how-to-request-an-rma/
    title: "How to Request an RMA (Mist Documentation)"
    checked: 2026-12-08
    expect: ["RMA", "MAC address"]
  - url: https://www.mist.com/documentation/how-to-create-a-feature-request-on-the-mist-dashboard/
    title: "How to Create a Feature Request on the Mist Dashboard (Mist Documentation)"
    checked: 2026-12-08
    expect: ["bulb symbol", "Product Management"]
  - url: https://www.mist.com/documentation/block-juniper-mist-support-access-for-your-organization/
    title: "Block Juniper Mist Support Access (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Support Access"]
  - url: https://www.mist.com/documentation/november-7th-2024-updates/
    title: "November 7th 2024 Updates (Mist Documentation)"
    checked: 2026-12-08
    expect: ["SIRT", "PBN", "Product Updates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a campus switch and wireless rollout, one Mist AP fails to boot past a blinking LED pattern, a security officer asks how to verify Juniper SIRT security advisories for deployed EX switches and restrict Mist Support engineers from viewing the organization between cases, and a team lead wants to track weekly Mist Cloud changes plus submit a dashboard feature enhancement. You need to walk the operations team through every Mist support, update, and documentation workflow: opening and managing support tickets or RMAs, viewing archived tickets, toggling Support Access, checking Product Updates and SIRT/PBN advisories, and using the Mist documentation and ideas portals.

## What you need to know

### Support tickets and RMA workflow

Mist provides direct case management inside the dashboard under the **Question Mark (`?`)** menu in the upper-right corner (`? > Support Tickets`), or via email at `support@mist.com` (using your verified Mist account credentials). Recall from RBAC rules that **Super User** and **Network Admin (All Sites Access)** can open and update support tickets from the GUI, whereas site-restricted Network Admins, Helpdesk, and Observers cannot.

When clicking **Create a Ticket**, you choose the matching ticket type (**Subscriptions**, **Configuration Help**, **Problem**, or **Questions**). Key support details include:

- **24/7 Urgent priority**: Mist does not use a separate phone-intake hotline to open tickets; instead, for emergencies, you submit an **Urgent priority** ticket anytime (24/7) and can include a phone number or meeting invite so an engineer reaches out immediately.
- **Additional email recipients**: Tickets support a comma-separated **CC (optional)** field (during creation or after the ticket is open) across Subscriptions, Configuration Help, Problem, and Questions cases.
- **Hardware failure and RMA details**: To speed up troubleshooting or a Return Merchandise Authorization (**RMA**), open a support ticket specifying the defective device's **MAC address** and diagnostic facts: exact AP LED blink pattern (ideally a short 1-minute video), whether the switch port learns the AP MAC address, PoE power status, DHCP IP and Layer 3 gateway ping results, troubleshooting steps already tried, and device logs (note that logs cannot be pulled from a disconnected or dead unit).
- **Historical ticket retention**: `? > Support Tickets` displays open and closed tickets in the UI for up to **120 days** (with timeframe filters up to a year for active/recent views); tickets older than 120 days are **archived** and can be retrieved by opening a support ticket.

### Support Access and Feature Requests

- **Blocking Support Access**: For strict security compliance, a Super User can disable Juniper Mist support engineers' visibility into the organization under `Organization > Settings > Support Access` by unchecking the support access box (and re-enabling it temporarily when troubleshooting requires live support inspection).
- **Feature Requests**: Clicking the **bulb symbol** next to `?` in the upper-right corner opens the Mist Product Features portal (`ideas.mist.com`), where admins search existing ideas, **upvote** requests, or post new feature ideas reviewed and prioritized by Product Management.

### Update information and security advisories

Because Mist Cloud deploys updates continuously via microservices, staying current on platform, firmware, and security notices relies on four built-in channels:

1. **Product Updates (Release Notes)**: Accessible via the `?` help menu, documenting weekly Mist Cloud features, UI changes, Marvis enhancements, and API updates (now hosted on Juniper's documentation portal).
2. **Firmware Updates**: Accessible under `?` (to inspect the latest Production and previous releases) and `Organization > Site Settings` (showing firmware tags: `Production`, `rc2`, `rc1`, `Not Tagged`), with two-week advance notice before a release is marked Production.
3. **Security Alerts**: Dedicated security advisories and an RSS feed covering platform and protocol vulnerabilities.
4. **SIRT and PBN Reports**: By linking your Juniper Networks account (`Organization > Admin > Settings > Account Integration`), `Organization > Admin > Inventory > Installed Base` displays **Security Incident Response Team (SIRT)** advisories and **Proactive Bug Notifications (PBNs)** for Juniper devices, filtered by the running Junos OS version on connected devices, or by hardware model for disconnected inventory.

### Mist documentation

The **Question Mark (`?`)** menu links directly to official **Mist Documentation**, which has been unified into **Juniper's documentation portal** alongside Juniper's broader product documentation (while Firmware Updates and Security Alerts remain in their dedicated locations). Inside the portal, admins can search across Wi-Fi, Wired, WAN, Access Assurance, Marvis, Location Services, and API references, and Marvis Conversational Assistant can also surface relevant Mist documentation links directly in response to admin queries.

## How it works in practice

Execute the operations team's four support and governance tasks step by step:

Step 1: Before opening an RMA ticket for the dead AP, gather the pre-ticket hardware checklist on the connected EX switch so support does not have to ask back-and-forth:

```junos
# Check PoE power delivery, LLDP, and MAC learning on the switch port feeding the AP
show poe interface ge-0/0/12
show lldp neighbors interface ge-0/0/12
show ethernet-switching table interface ge-0/0/12
```

Step 2: Click `? > Support Tickets > Create a Ticket`, choose **Problem**, paste the AP MAC address, LED pattern description, switch PoE/MAC output, and add the campus lead's email in **CC (optional)** (using **Urgent** priority only if an active site outage requires immediate 24/7 contact).

Step 3: After the case closes, enforce least-privilege vendor access under `Organization > Settings > Support Access` by unchecking the support access checkbox until the next support engagement.

Step 4: Review security and release readiness every Monday:
- Open `Organization > Admin > Inventory > Installed Base` to check **SIRT** and **PBN** notices filtered to your switches' exact Junos OS releases.
- Open `? > Product Updates` to review recent cloud enhancements (such as new Marvis Actions or webhook fields) and `?` Firmware notes before the weekly auto-upgrade window.

### Mist support and update channels

| Channel / location | Purpose | Retention / cadence | Who can access / trigger |
|---|---|---|---|
| `? > Support Tickets` (`support@mist.com`) | Open cases, 24/7 Urgent priority, RMAs, CC recipients | Visible 120 days in UI; archived after | Super User & Network Admin (All Sites) |
| `Organization > Settings > Support Access` | Enable or block Juniper Mist support access to the org | On-demand toggle | Super User |
| Bulb icon (`ideas.mist.com`) | Submit or upvote product feature requests | Reviewed by Product Management | Mist portal admins |
| `? > Product Updates` & Firmware notes | Weekly cloud release notes & AP firmware tags | Weekly cloud updates / 2-week Prod notice | All Mist admins |
| `Inventory > Installed Base` (with Juniper account) | Device-specific SIRT security advisories & PBN reports | Continuous (filtered by Junos version if connected) | Admins with linked Juniper account |

## Common pitfalls

- **Looking for a phone hotline number to open a standard Mist support ticket.** Mist opens tickets via `? > Support Tickets` or `support@mist.com`; urgent 24/7 incidents use an **Urgent priority** ticket with a contact number or meeting invite attached.
- **Expecting closed support tickets from six months ago to appear directly in the UI list.** Tickets stay visible in `? > Support Tickets` for **120 days** and are archived afterward (retrievable by opening a ticket).
- **Asking a site-restricted `Network Admin` or `Helpdesk` user to open a support ticket in the GUI.** Only `Super User` and `Network Admin (All Sites Access)` can open/update tickets from the Mist GUI.
- **Submitting an RMA ticket without the defective device's MAC address, PoE status, or LED pattern.** Including the MAC address, LED pattern/video, switch MAC/PoE verification, and gateway ping speeds up RMA validation.
- **Leaving Mist Support Access permanently enabled in regulated environments without policy review.** Uncheck `Support Access` under `Organization > Settings` when external troubleshooting is not active.

## Exam focus

- Know how to open and manage **Support Tickets** (`? > Support Tickets` or `support@mist.com`), handle 24/7 **Urgent priority** requests, add `CC (optional)` recipients, and submit **RMA** details (MAC address, LED pattern, PoE/IP/logs).
- Remember the **120-day** UI retention window for historical tickets (archived thereafter) and which roles can access GUI tickets (`Super User`, `Network Admin All Sites`).
- Know where to block **Support Access** (`Organization > Settings`), submit feature requests (**bulb icon** -> `ideas.mist.com`), view **SIRT/PBN** advisories (`Inventory > Installed Base`), and find **Product Updates**, **Firmware Updates**, **Security Alerts**, and **Documentation** (`?` menu).

## Summary

- Mist Support Tickets (`? > Support Tickets` or `support@mist.com`) support Subscriptions, Configuration Help, Problem, and Questions cases, 24/7 Urgent priority escalation, CC email recipients, and RMA requests.
- Historical tickets remain visible in the dashboard for 120 days before archiving.
- Super Users can block Juniper Mist Support Access under `Organization > Settings > Support Access`, and admins can submit or upvote ideas via the bulb icon.
- Update and security channels include `?` Documentation and Product Updates on Juniper's documentation portal, Firmware release listings, Security Alerts, and Installed Base SIRT/PBN advisories.
