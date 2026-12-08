---
id: mist-l-5.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-5.1]
lang: en
title: "Marvis Virtual Network Assistant: Actions, queries, and Marvis Minis"
summary: "Proactive Marvis Actions at organization and site levels, natural-language and MQL queries, and synthetic testing with Marvis Minis."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/what-is-marvis-actions/
    title: "What Is Marvis Actions (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Missing VLAN", "AI Validated", "Reoccurring Issue"]
  - url: https://www.mist.com/documentation/wired-assurance-marvis-actions/
    title: "Wired Assurance Marvis Actions (Mist Documentation)"
    checked: 2026-12-08
    expect: ["bad cable", "Missing VLAN"]
  - url: https://www.mist.com/documentation/useful-marvis-queries/
    title: "Other Useful Marvis Queries (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Mist Query Language", "RANK Clients BY"]
  - url: https://www.mist.com/documentation/conversational-interface-faqs/
    title: "Conversational Assistant FAQs (Mist Documentation)"
    checked: 2026-12-08
    expect: ["SUB-VNA", "Troubleshoot a wireless client"]
  - url: https://www.mist.com/documentation/march-18th-2024-updates/
    title: "March 18th 2024 Updates (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Marvis Minis", "0.14.29313"]
  - url: https://www.mist.com/documentation/may-29th-2025-updates/
    title: "May 29th 2025 Updates (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Reachability Failures", "Marvis Minis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your NOC team manages 120 sites with only four engineers on shift. Overnight, a switch port change strips a corporate VLAN from an AP trunk in Chicago, a patch cable begins throwing Ethernet errors in Dallas, and a RADIUS server stops responding on one subnet before employees arrive for work. At 06:30 AM, instead of waiting for user tickets to pile up or clicking through 120 site dashboards, you open Marvis: checking organization-level and site-level Marvis Actions, running conversational and Mist Query Language (MQL) queries to pinpoint failing devices, and reviewing Marvis Minis synthetic test results that caught the VLAN outage when zero clients were in the building.

## What you need to know

### Marvis Virtual Network Assistant overview

**Marvis** is Juniper Mist's AI-driven **Virtual Network Assistant (VNA)**, licensed via the `SUB-VNA` subscription. Marvis turns streaming wireless, wired, WAN, and NAC telemetry into prioritized root-cause answers using Natural Language Processing (NLP), Natural Language Understanding (NLU), Language Generation (NLG), and anomaly detection.

When paired with the optional **Marvis Client** agent (available on Android and Windows endpoints), Marvis also gains "inside-out" visibility: client-perceived AP RSSI (revealing uplink/downlink asymmetry), roaming choices, Wi-Fi/cellular switches, and outlier radio driver or OS versions in a tree view.

### Marvis Actions: organization level and site level

**Marvis Actions** (`Marvis > Marvis Actions`) is the proactive "morning cup of coffee" view that surfaces high-impact issues automatically across the entire organization or filtered per site:

- **Organization-level view**: The default landing page aggregates issues across all sites in categories such as **AP**, **Switch**, **Connectivity**, **Authentication**, **WAN Edge**, and **Datacenter/Application**. Hovering over or clicking an org-wide action (for example, `Missing VLAN`) displays all affected sites, switches, and APs in one consolidated table and links straight to the affected site's Switches or APs tab.
- **Site-level view**: Selecting the **Sites** tab (or drilling into a specific site) renders a map and site-scoped action list showing issues isolated to that physical location.

Key Marvis Actions include:

- **Missing VLAN**: Detects when an AP is broadcasting an SSID mapped to a VLAN missing on the upstream switch trunk port. Remarkably, ML and LLDP allow Mist APs to detect Missing VLANs even when plugged into third-party (non-Juniper) switches.
- **Bad Cable**, **MTU Mismatch**, **Negotiation Incomplete**, **Access Port Flap**, **Switch Offline**, and **AP Loop Detected**: Pinpoint physical-layer and Layer 2 switching faults on specific ports.
- **EAP/802.1X Failure** and **DHCP / Gateway failures**: Identify non-responsive RADIUS servers, missing NAS clients, or exhausted DHCP pools across a site or SSID.
- **Reachability Failures**: Surfaces application and VLAN reachability failures detected by Marvis Minis.

On the right side of the Marvis Actions page, **Latest Updates** tracks issues handled over the past **7 days** under three validation states:

1. **AI Validated**: Marvis independently confirms the underlying condition (such as a missing VLAN) is no longer occurring, whether or not the admin clicked Resolve.
2. **Resolved**: Marvis confirms an automated or manual action triggered from Marvis Actions (such as an AP firmware upgrade or RMA request) completed successfully.
3. **Reoccurring Issue**: An issue thought to be resolved resurfaced or was not actually fixed.

### Marvis Queries: Conversational Assistant and MQL

Marvis offers two interactive query modes accessible from anywhere in the Mist portal:

1. **Conversational Assistant (Natural Language)**: Admins type plain questions without memorizing strict syntax. Supported use cases include troubleshooting a **wireless client**, **access point (AP)**, **Juniper switch**, **site**, running an **org-wide device search**, and pulling **Mist documentation**. Examples: `how is denali`, `troubleshoot 5c:5b:35:0e:45:92`, `unhappy users at live demo`, `tshoot ld-cup`.
2. **Mist Query Language (MQL)**: A structured query syntax for `LIST`, `COUNT`, and `RANK` operations across clients, events, APs, switches, and Mist Edges. Examples: `List events by dhcp` (exposes unauthorized DHCP servers), `List events by dns`, `List events by gateway`, `Rank clients by events`, and filtered rankings such as `RANK Clients BY ClientEventCount WITH EventType Authorization-Failure`.

### Marvis Minis (digital experience twin)

**Marvis Minis** is Mist's built-in **network digital twin** that runs proactive synthetic user-connection tests directly on Mist Access Points without extra hardware sensors or a separate license (activated automatically with a **Marvis for Wireless** subscription).

Key behaviors of Marvis Minis:

- **Firmware requirement**: APs at a site must run firmware `0.14.29313` or newer. Automatic tests begin roughly one hour after site APs finish upgrading.
- **Automated and on-demand scheduling**: Marvis Minis runs **every hour automatically** on a learned subset of APs so it adds minimal load, and automatically expands ("scatters") scope to additional APs and switches when a failure is detected to isolate whether the issue is AP-specific, switch-specific, or site-wide. Admins can also trigger **on-demand tests** manually from `Marvis > Marvis Minis` (`Sites` tab and `Runs` tab).
- **Integration with Marvis Actions and SLEs**: Test failures feed directly into **Marvis Actions** (`Connectivity` and `Datacenter/Application > Reachability Failures`), the **Successful Connects SLE timeline**, and **MQL** queries.
- **Controls**: Enabled by default once firmware qualifies; admins can disable Marvis Minis or exclude specific VLANs per site (`Organization > Site Configuration`) or across the entire organization (`Organization > Settings`).

## How it works in practice

Work through the 06:30 AM incident triage using Actions, Queries, and Minis:

Step 1: Open `Marvis > Marvis Actions` at the **organization level**. Three items appear immediately: `Missing VLAN` in Chicago (VLAN 200 on switch port `ge-0/0/14`), `Bad Cable` in Dallas (`AP-Lobby-02`), and `Connectivity / Reachability Failures` from **Marvis Minis** in Seattle before any employee logged in.

Step 2: Click the `Sites` tab to inspect the Chicago site view, verify the switch port flagged by Marvis, and add VLAN 200 back to the trunk in the Switch Template. Do not manually mark it done; wait for Marvis to verify traffic and move it into **Latest Updates -> AI Validated**.

Step 3: Open the **Marvis Conversational Assistant** to investigate a user ticket from the previous afternoon and run structured MQL checks for rogue DHCP servers or repeated 802.1X failures:

```text
# Natural-language conversational queries
troubleshoot site Chicago this week
unhappy users at Dallas

# Structured Mist Query Language (MQL) queries
List events by dhcp
List events of type dhcp init failure last week
RANK Clients BY ClientEventCount WITH EventType Authorization-Failure
```

Step 4: After fixing the Seattle VLAN gateway, navigate to `Marvis > Marvis Minis`, pick the Seattle site on the `Sites` tab, run an **on-demand test**, and verify the new entry on the `Runs` tab passes before the morning shift arrives.

### Marvis capabilities compared

| Feature | How it operates | Scope & requirements | Primary output |
|---|---|---|---|
| Marvis Actions | Continuous ML correlation of telemetry | Org-level & Site-level (`SUB-VNA`) | Actionable faults (Missing VLAN, Bad Cable, Loop, Auth) + 7-day AI validation |
| Conversational Queries | NLP/NLU/NLG free-form troubleshooting | Org-wide or specific client/AP/switch/site | Guided root cause, health summary, doc links |
| Mist Query Language (MQL) | Structured `LIST`, `COUNT`, `RANK` queries | Clients, events, APs, switches, Mist Edges | Ranked failure tables, DHCP/DNS/gateway inventories |
| Marvis Minis | Hourly & on-demand synthetic client tests on APs | AP firmware `0.14.29313+`, Marvis for Wireless | Pre-user failure detection in Connectivity, Reachability Failures, SLE timeline |

## Common pitfalls

- **Assuming Missing VLAN detection in Marvis Actions requires Juniper EX switches.** Mist APs connected to third-party switches still detect missing VLANs using ML and LLDP telemetry.
- **Thinking Marvis Minis requires buying dedicated hardware overlay sensors or an extra add-on license.** Marvis Minis runs directly on Mist APs (`0.14.29313+`) and is included with an active Marvis for Wireless subscription.
- **Closing a Marvis Action manually without fixing the root switch or RADIUS fault.** Marvis tracks `AI Validated` and `Reoccurring Issue` states for 7 days and flags the problem again if telemetry shows the fault continues.
- **Leaving guest or isolated lab VLANs unexcluded if Marvis Minis should not test them.** Exclude specific VLANs under `Organization > Site Configuration` or `Organization > Settings` when required.
- **Assuming Marvis Conversational Assistant requires exact command keywords.** Natural-language queries accept conversational phrasing, whereas strict `LIST`/`RANK` filtering uses MQL.

## Exam focus

- Distinguish **organization-level** Marvis Actions (aggregated across all sites by category) from **site-level** Actions, and know the three 7-day resolution states (`AI Validated`, `Resolved`, `Reoccurring Issue`).
- Know key **Marvis Actions** examples (`Missing VLAN` even on third-party switches, `Bad Cable`, `EAP/802.1X Failure`, `MTU Mismatch`, `Negotiation Incomplete`, `AP Loop Detected`, `Access Port Flap`, `Switch Offline`, `Reachability Failures`).
- Contrast **Conversational Assistant** (NLP/NLU/NLG free-form questions) with **Mist Query Language (MQL)** (`LIST`, `COUNT`, `RANK`).
- Understand **Marvis Minis** (digital experience twin on AP firmware `0.14.29313+`, hourly automated + on-demand tests, auto-expanding scope, feeds Connectivity/Reachability Failures and Successful Connects SLE, VLAN exclusions).

## Summary

- Marvis VNA (`SUB-VNA`) uses NLP/NLU/NLG and ML correlation to accelerate troubleshooting across Wi-Fi, wired, WAN, and Access Assurance.
- Marvis Actions proactively surface org-wide and site-level faults (including Missing VLANs even on third-party switches) and verify fixes with `AI Validated`, `Resolved`, and `Reoccurring Issue` states over 7 days.
- Marvis supports both plain-English conversational troubleshooting and structured MQL (`LIST`, `COUNT`, `RANK`) queries.
- Marvis Minis acts as a synthetic digital experience twin on APs running firmware `0.14.29313+`, catching VLAN, DHCP, and reachability faults hourly or on demand before users arrive.
