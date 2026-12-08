---
id: mist-l-4.1
exam: jncia-mistai
exam_version: "not stated on the page (news list shows a JNCIA-MistAI exam update on 2025-03-06)"
objective_ids: [mist-4.1]
lang: en
title: "Mist AI insights, SLEs, packet captures, alerts, and audit logs"
summary: "Wireless and wired Service-Level Expectations, dynamic packet captures, Site Insights, alert severity and templates, and organization audit logs."
origin: ai-draft
sources:
  - url: https://www.mist.com/documentation/service-level-expectations-sle/
    title: "Service Level Expectations (SLE) (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Time to Connect", "Successful Connects", "AP Health"]
  - url: https://www.mist.com/documentation/wired-service-level-expectations-sle/
    title: "Wired Service Level Expectations (SLE) (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Switch Health", "TxDrops"]
  - url: https://www.mist.com/documentation/dynamic-packet-captures/
    title: "Dynamic Packet Captures (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Dynamic Packet Captures", "paperclip"]
  - url: https://www.mist.com/documentation/insights/
    title: "Site Insights (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Monitor", "Entire Site"]
  - url: https://www.mist.com/documentation/alerts/
    title: "Alert Framework (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Infrastructure", "Marvis Events", "My Account"]
  - url: https://www.mist.com/documentation/webhooks/
    title: "Setting up Webhooks in Mist (Mist Documentation)"
    checked: 2026-12-08
    expect: ["Audit Logs", "audits"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 08:45 AM, employees on the third floor report that laptops take nearly half a minute to get online after waking from sleep, and several VoIP calls dropped while walking between conference rooms. Ten minutes later, an engineer mentions someone edited a WLAN configuration the night before. Instead of driving to the office with a laptop sniffer, you use Mist's monitoring stack: inspecting Service-Level Expectations (SLEs) and classifiers, downloading an automatically captured packet trace, reviewing Site and Client Insights, tuning email alerts, and checking Audit Logs to trace who changed what.

## What you need to know

### Service-Level Expectations (SLEs)

Mist's **Predictive Analytics and Correlation Engine (PACE)** applies data science and machine learning to measure actual end-user experience rather than simple device uptime. PACE presents these measurements on the dashboard as **Service-Level Expectations (SLEs)**.

For **Wireless**, Mist PACE monitors **seven SLE metrics**:

1. **Time to Connect**: Measures successful connections exceeding the configured threshold (`t_connected` minus `t_first_assoc`). Classifiers fire when latency exceeds **2 sigma** (two standard deviations) from the site moving average across **Association Latency**, **Authentication Latency**, **DHCP Latency**, and **IP Services Latency** (time between DHCP and first DNS packet). Failed connections are excluded here and counted under Successful Connects.
2. **Throughput**: Tracks user minutes where estimated client throughput drops below goal, classified into **Capacity** (with sub-classifiers: Device Capability, WiFi Interference, Non WiFi Interference, High Bandwidth Utilization, Excessive Client Load), **Coverage**, and **Network Issues** (wired/WAN capacity, latency, jitter).
3. **Coverage**: Tracks active user minutes where RSSI falls below the site threshold (default `-72 dBm`). Classifiers identify **Weak Signal**, **Asymmetry Uplink** (AP hears a weak client signal because AP transmit power exceeds client capability), and **Asymmetry Downlink** (client hears a weak AP signal).
4. **Capacity**: Tracks per-user available channel capacity across **WiFi interference**, **Non-WiFi interference**, **Client Count**, and **Client Usage**.
5. **Roaming**: Measures roaming quality using a **1 to 5 severity score** (1 = excellent, 2 = default target, 5 = worst). Classifiers include **Latency** (Slow OKC Roams > `400 ms`, Slow 11r Roams > `400 ms`, Slow Standard Roams > `2 seconds`), **Stability** (`Failed to fast Roam`), and **Signal Quality** (`Suboptimal Roam` when RSSI drops by > 6 dB below the coverage threshold, and `Sticky Client` when a better AP by > 6 dB was available).
6. **Successful Connects**: Tracks the percentage of successful Authorization, Association, DHCP, ARP, and DNS attempts on initial connect, roam, and ongoing traffic.
7. **AP Health**: Tracks AP Reboots, AP Unreachable events (cloud disconnect), and Site Down events (all APs unreachable; disconnected APs age out after **7 days**).

For **Wired**, Mist tracks **three SLE metrics** (`Throughput`, `Switch Health`, `Successful Connects`), where Throughput includes **Congestion** (measured using ratios including `TxDrops` to `TxPackets`, `Txbps` to link speed, and `RxSpeed` to link speed), uplink congestion, MTU mismatches, and duplex/speed negotiation.

### Dynamic and manual packet captures

When a wireless failure occurs, Mist automatically saves a **Dynamic Packet Capture (dpcap)** without requiring manual triggers. Failing events that trigger automatic captures include:

- **DHCP**: `DHCP Timeout` (no Offer after Discover), `DHCP Denied` (server sent `DHCP NAK`), `DHCP Terminated` (client did not finish Request).
- **Authorization Failure**: MIC failure, RADIUS timeout, `Access-Reject`, or incomplete auth.
- **Roaming / Association**: `11r FBT Failure`, `OKC Auth Failure`, `Association Failure`.

In the **Client Events** section of Insights, events with a saved capture display a **paperclip icon**; clicking the event reveals the **Download Packet Capture** button. Admins (including Helpdesk) can also start/stop **manual packet captures** on demand.

### Insights

Under `Monitor > Insights`, Mist presents correlated timelines, client events, channel/power history, and performance graphs at three selectable scopes: **Entire Site**, **Access Point**, or **Client**, across selectable time windows. Insights connect SLE drops directly to system changes, RRM events, and client-level events.

### Alerts and notifications

`Monitor > Alerts` provides real-time visibility across three alert categories: **Infrastructure** (AP/switch offline, health check failed; note that user-initiated reboots do not raise an offline alarm), **Marvis** (linked to Marvis Actions such as Bad Cable, ARP/DHCP/Auth failures, Non-compliant firmware), and **Security** (rogue/honeypot APs, threats).

Alerts are color-coded by severity:

- **Red**: Critical
- **Orange**: Warning
- **Blue**: Informational (no immediate action needed)

Admins configure **Alert Templates** (`Monitor > Alerts > Alerts Configuration`) scoped to the entire org or specific sites and choose recipients (all org admins, all site admins, or custom email list). Crucially, even if an admin is listed in an Alert Template, they **must also individually enable Email notifications under `My Account`** to receive alert emails; otherwise, alerts only appear in the dashboard.

### Audit Logs

`Organization > Audit Logs` records administrative and automated configuration actions across the organization, including who performed the change (`admin_name`), source IP (`src_ip`), timestamp, affected site or WLAN, and exact message (for example, `Delete WLAN`, `Update Site`, `Update Privilege`, or Auto-Provisioning site/profile assignments). Audit logs can also be streamed in real time via the `audits` webhook topic.

## How it works in practice

Resolve the 08:45 AM ticket by walking the Mist monitoring workflow from SLEs down to packet traces and Audit Logs:

Step 1: Open `Monitor > Service Levels` for the site and click **Time to Connect** (which dropped to 68%). Expand the **DHCP Latency** classifier to see whether delays affect all VLANs or one subnet, and check **Roaming > Signal Quality** for `Sticky Client` or `Slow Standard Roams` (> 2 s) in the conference-room hallway.

Step 2: Navigate to `Monitor > Insights`, switch scope to an affected client (`Client`), find a red `DHCP Timeout` or `11r FBT Failure` line marked with a **paperclip icon**, and click **Download Packet Capture** to inspect the 802.11 frames in Wireshark.

Step 3: Check `Organization > Audit Logs` (or pull recent audit events via REST API) to verify whether an overnight edit caused the `11r` roaming failures:

```bash
# Retrieve recent organization audit logs via Mist REST API
curl -sS -H "Authorization: Token ${MIST_ORG_TOKEN}" \
  "https://api.mist.com/api/v1/orgs/${MIST_ORG_ID}/logs?limit=10" | jq '.results[] | {timestamp, admin_name, src_ip, message}'
```

Step 4: Under `Monitor > Alerts > Alerts Configuration`, create an Alert Template targeting `DHCP Failures`, `Authentication Failures`, and `Offline` events, and remind on-call engineers to check the Email Notifications box in `My Account`.

### The 7 Wireless SLEs at a glance

| Wireless SLE | What it measures | Key classifiers / thresholds |
|---|---|---|
| Time to Connect | Successful connect latency (`t_connected` minus `t_first_assoc`) | Association, Authentication, DHCP, IP Services (> 2 sigma) |
| Throughput | User minutes below estimated throughput target | Capacity (5 sub-classifiers), Coverage, Network Issues |
| Coverage | Active user minutes below RSSI threshold (default `-72 dBm`) | Asymmetry Uplink, Asymmetry Downlink, Weak Signal |
| Capacity | Per-user available channel airtime/capacity | WiFi Interference, Non-WiFi Interference, Client Count, Client Usage |
| Roaming | Roam success/quality (severity scale 1 to 5, default 2) | Latency (`400 ms` 11r/OKC, `2 s` standard), Stability, Signal Quality (`6 dB`) |
| Successful Connects | % of successful Auth, Assoc, DHCP, ARP, DNS attempts | Authorization, Association, DHCP, ARP, DNS failures |
| AP Health | AP availability & cloud reachability (ages out after 7 days) | AP Reboots, AP Unreachable, Site Down |

## Common pitfalls

- **Looking for failed connections inside the `Time to Connect` SLE.** Connections that never complete are excluded from `Time to Connect` and tracked under `Successful Connects`.
- **Raising AP transmit power to fix an `Asymmetry Uplink` Coverage failure.** High AP power makes clients hear the AP (`Downlink`) while the AP still cannot hear the low-power client (`Asymmetry Uplink`); lower or balance AP power and improve AP density instead.
- **Adding engineers to an Alert Template and wondering why no emails arrive.** Each recipient must also individually enable Email notifications inside their own `My Account` settings.
- **Expecting a user-initiated AP reboot to trigger an Infrastructure Offline alert.** Manual user-driven reboots are intentionally suppressed from Offline alarms.
- **Ignoring the paperclip icon in Client Events.** Dynamic Packet Captures are already captured automatically on DHCP, Authorization, Association, 11r, and OKC failures without waiting for a manual sniffer session.

## Exam focus

- Know all **7 Wireless SLEs** (`Time to Connect`, `Throughput`, `Coverage`, `Capacity`, `Roaming`, `Successful Connects`, `AP Health`) and the **3 Wired SLEs** (`Throughput`, `Switch Health`, `Successful Connects`), plus key classifiers (2 sigma, Asymmetry Uplink/Downlink, 400 ms vs 2 s roam, 7-day AP age-out).
- Identify which failing client events trigger automatic **Dynamic Packet Captures** and how they appear (`paperclip` icon in Client Events under Insights).
- Know the three **Insights** scopes (`Entire Site`, `Access Point`, `Client`).
- Distinguish the three **Alert** groups (`Infrastructure`, `Marvis`, `Security`), color severities (Red/Orange/Blue), and the `My Account` per-user email opt-in requirement.
- Understand what **Audit Logs** record (`Organization > Audit Logs`) and how they track admin and auto-provisioning changes.

## Summary

- Mist PACE evaluates 7 Wireless SLEs and 3 Wired SLEs using machine learning baselines and granular failure classifiers.
- Dynamic Packet Captures save packet traces automatically on DHCP, Authorization, Association, 11r FBT, and OKC failures, marked by a paperclip icon in Insights.
- `Monitor > Insights` provides correlated timelines at Entire Site, Access Point, and Client scopes.
- `Monitor > Alerts` groups Red (critical), Orange (warning), and Blue (informational) alerts across Infrastructure, Marvis, and Security, with email delivery requiring both Alert Templates and `My Account` opt-in.
- `Organization > Audit Logs` provides an immutable record of configuration and privilege changes, also streamable via webhooks.
