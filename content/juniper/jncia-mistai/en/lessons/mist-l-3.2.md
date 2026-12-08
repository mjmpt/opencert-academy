---
id: mist-l-3.2
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-3.2]
lang: en
title: "Mist Wired Assurance, WAN Assurance, and Routing Assurance"
summary: "Cloud-managed switching with Wired Assurance, SD-WAN monitoring and management with WAN Assurance, and core observability with Routing Assurance."
origin: ai-draft
sources:
  - url: https://www.mist.com/resources/wired-assurance/
    title: "Wired Assurance Overview (Mist)"
    checked: 2026-12-08
    expect: ["Mist Wired Assurance", "Junos streaming telemetry"]
  - url: https://www.mist.com/documentation/an-introduction-to-wired-assurance/
    title: "An Introduction to Wired Assurance (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Day 0", "Day 1", "Day 2", "brownfield"]
  - url: https://www.mist.com/documentation/wan-assurance-cloud-based-platforms-to-monitor-and-manage-the-juniper-sd-wan-portfolio/
    title: "WAN Assurance Cloud-Based Platforms (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Juniper SRX", "Juniper SSR", "Monitor Only"]
  - url: https://www.mist.com/documentation/wired-dashboards/
    title: "Wired Dashboards (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Wired Network Insights", "Sustainability Analytics"]
  - url: https://www.mist.com/documentation/wan-dashboards/
    title: "WAN Dashboards (Mist Documentation)"
    checked: 2026-12-08
    expect: ["WAN Insights", "Jitter"]
  - url: https://www.mist.com/documentation/november-7th-2024-updates/
    title: "November 7th 2024 Updates (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Juniper Mist Routing Assurance", "Core Routers"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Your enterprise already runs Mist Wi-Fi across 30 branch offices, but wired switch changes still require SSHing into individual Juniper EX switches, and WAN outages at branch sites force engineers to guess whether the ISP circuit, the SRX firewall, or an application path degraded. Meanwhile, the core network team asks whether Juniper Mist can also surface AIOps insights from their enterprise core routers inside the same Mist portal. You need to explain how Mist Wired Assurance, WAN Assurance, and Routing Assurance divide responsibilities across access switching, SD-WAN gateways, and routing infrastructure.

## What you need to know

### Mist Wired Assurance

**Mist Wired Assurance** brings cloud automation and AI-driven service levels to the wired access, distribution, and core switching layers for connected endpoints (APs, workstations, IoT devices, printers, servers). Juniper EX Series switches (such as EX2300, EX3400, EX4100, EX4300, EX4400, EX4650) and QFX Series switches (such as QFX5120, QFX5130) provide rich **Junos streaming telemetry** directly to the Mist Cloud.

Wired Assurance organizes switch operations into three lifecycle stages:

- **Day 0 (Onboarding)**: Supports **greenfield** Zero-Touch Provisioning via activation code or QR code scan, and **brownfield** adoption of existing Junos switches without wiping their current configuration. Even if a Mist AP plugs into an unadopted or third-party switch, Mist displays it as a **gray switch** in the dashboard using LLDP data to report port connections, PoE draw, switch code version, and missing VLANs; an adopted Juniper switch appears in **green** with full management and front-panel port visibility.
- **Day 1 (Deployment & Templates)**: Uses Switch Templates, port profiles, and **colorless ports** (Dynamic Port Profiles that assign VLANs and policies dynamically based on LLDP, MAC, or 802.1X identity rather than hardcoding static port configurations).
- **Day 2 (Operations & Insights)**: Delivers Wired SLEs (Throughput, Switch Health, Successful Connects), Marvis Actions (Missing VLAN, Bad Cable, MTU Mismatch, Negotiation Incomplete, Access Port Flap, Switch Offline), remote utility tools (`ping`, `traceroute`, `cable test`, `bounce port`), and five built-in **Wired Dashboards** (`Wired Network Insights`, `Switch Insights`, `Wired Site Comparison`, `Sustainability Analytics` for PoE/energy consumption, and `POE Switch Details`).

### Mist WAN Assurance

**Mist WAN Assurance** extends Mist AI monitoring and intent-based management to Juniper's SD-WAN and WAN edge portfolio:

- **Juniper SRX Series** firewalls (vSRX, SRX300, SRX320, SRX340, SRX345, SRX380, SRX550M, SRX1500, SRX4100, SRX4200, SRX4600).
- **Juniper Session Smart Router (SSR)** platforms (SSR120, SSR120-AE, SSR130, SSR130-AE, SSR1200, plus certified white boxes; requires 5.4.4+ for Monitor Only or 6.0.0.42+ for full management in Mist Cloud).

WAN Assurance supports two primary deployment models:

1. **Monitor Only**: A lightweight onboarding script connects existing SRX deployments or Conductor-managed SSR deployments to the Mist Cloud for AI telemetry, SLE visibility, and analytics while preserving legacy management workflows (new SSRs with Conductor can also ZTP into both Conductor and Mist simultaneously).
2. **Monitor & Manage**: Uses intent-based **WAN Edge Templates**, Hub Profiles, application policies, and BGP/OSPF/BFD configurations managed directly from the Mist portal.

Two built-in **WAN Dashboards** (`WAN Insights (SRX)` and `WAN Insights (SSR)`) track org-wide WAN SLEs, average and peak link utilization, **latency**, **jitter**, **packet loss**, application distribution by users, and site/zone traffic metrics.

### Juniper Mist Routing Assurance

**Juniper Mist Routing Assurance** is an AIOps-based routing observability platform built to detect anomalies and provide actionable insights across enterprise core and edge routing infrastructure. Rather than replacing switch or WAN edge templates, Routing Assurance integrates directly into a Mist organization:

- **Integration path**: An administrator connects a Mist organization to a Routing Assurance organization under `Organization > Settings > Routing Assurance Integration` by supplying the **Routing Assurance Organization ID** and **API token**.
- **One-to-one mapping**: One Mist organization can map to **one** Routing Assurance organization.
- **Portal navigation**: Once integrated, a **Core Routers** menu entry appears under the **WAN Edges** menu (visible only to organization-level admins) and opens the Routing Assurance portal in a new browser tab.

## How it works in practice

Onboard a branch switch, a WAN gateway, and a Routing Assurance link for unified visibility:

Step 1: On a greenfield EX4100 switch, scan its QR code with the Mist AI app (or apply the order activation code), assign it to site `Branch-Austin`, and enable `Switch configuration management` so it inherits the global Switch Template.

Step 2: For a brownfield SRX345 that must initially keep its existing CLI policy, adopt it in **Monitor Only** mode by applying the Mist outbound SSH/telemetry snippet generated under `WAN Edges > Adopt WAN Edges`:

```junos
# Example Junos outbound-ssh stanza pattern used during brownfield adoption
set system services outbound-ssh client mist-cloud device-id <ORG_SITE_DEVICE_UUID>
set system services outbound-ssh client mist-cloud services netconf
set system services outbound-ssh client mist-cloud oc-term.mistsys.net port 2200
```

Step 3: After confirming WAN link telemetry (`WAN Insights (SRX)`) shows normal latency, jitter, and packet loss, inspect the branch switch front-panel view (`Switches > Switch Details`) and test a suspect desk jack remotely using the built-in **cable test** and **bounce port** utilities.

Step 4: Link the enterprise routing team's observability instance under `Organization > Settings > Routing Assurance Integration` with the Routing Assurance Org ID and API token, then verify `WAN Edges > Core Routers` opens for org-level admins.

### Wired Assurance vs WAN Assurance vs Routing Assurance

| Dimension | Mist Wired Assurance | Mist WAN Assurance | Mist Routing Assurance |
|---|---|---|---|
| Target hardware | Juniper EX & QFX switches (plus LLDP view of third-party "gray" switches) | Juniper SRX firewalls & SSR (128T) SD-WAN routers | Enterprise core and routing infrastructure |
| Onboarding / integration | QR/Activation ZTP (greenfield) or Junos adoption (brownfield) | Monitor Only script/ZTP or full Monitor & Manage via WAN Edge templates | Org-level API integration (`Organization > Settings > Routing Assurance Integration`) |
| Key management model | Switch Templates, Dynamic Port Profiles (colorless ports) | WAN Edge Templates, Hub Profiles, Application Policies | AIOps routing observability & anomaly insights (`WAN Edges > Core Routers`) |
| Telemetry & dashboards | Junos streaming telemetry, 5 Wired Dashboards (incl. Sustainability/PoE) | WAN SLEs, 2 WAN Dashboards (`WAN Insights (SRX/SSR)`: latency, jitter, loss) | Proactive routing anomaly detection in linked Routing Assurance portal |

## Common pitfalls

- **Assuming a "gray switch" in the Mist Switches tab is adopted and configurable.** A gray switch indicates a Mist AP is plugged into a third-party switch or an unadopted EX switch; Mist learns neighbors, PoE, and missing VLANs via LLDP, whereas green adopted switches support full management and utility tools.
- **Applying full Monitor & Manage configuration onto a brownfield SRX without checking existing config ownership.** Use `Monitor Only` when an existing SRX or Conductor-managed SSR must retain its current management plane while gaining Mist AI analytics.
- **Using an SSR release older than 6.0.0.42 for full Mist Cloud management.** SSR versions from `5.4.4` support Monitor Only alongside Conductor, while full Mist Cloud management requires `6.0.0.42` or later.
- **Trying to map multiple Routing Assurance organizations into one Mist organization.** Each Mist organization maps to at most one Routing Assurance organization, and the `Core Routers` menu entry is visible only to organization-level admins.
- **Forgetting to set a site-level switch/WAN root password before activating cloud management.** Mist assigns a random root password for security if one is not configured in Site Configuration.

## Exam focus

- Identify the **Day 0, Day 1, and Day 2** lifecycle features of **Mist Wired Assurance** (greenfield vs brownfield adoption, colorless ports, Junos streaming telemetry, utility tools, Sustainability Analytics).
- Know the difference between **green** (adopted EX/QFX) and **gray** (third-party/unadopted via LLDP) switches in the Mist UI.
- Contrast **Mist WAN Assurance** platforms (`Juniper SRX` and `Juniper SSR`) and deployment modes (`Monitor Only` vs `Monitor & Manage`), plus WAN dashboard metrics (latency, jitter, packet loss).
- Understand **Juniper Mist Routing Assurance** integration (1:1 org mapping via `Organization > Settings`, accessed via `WAN Edges > Core Routers` by org-level admins).

## Summary

- Mist Wired Assurance automates Day 0 onboarding, Day 1 Switch Templates and colorless Dynamic Port Profiles, and Day 2 Junos streaming telemetry and troubleshooting tools on EX/QFX switches.
- Unadopted or third-party switches connected to Mist APs still appear in gray via LLDP for neighbor, PoE, and missing-VLAN visibility.
- Mist WAN Assurance supports Juniper SRX and SSR platforms in either Monitor Only or full Monitor & Manage mode, tracking link latency, jitter, packet loss, and application metrics.
- Juniper Mist Routing Assurance integrates 1:1 with a Mist organization to deliver AIOps routing observability from `WAN Edges > Core Routers`.
