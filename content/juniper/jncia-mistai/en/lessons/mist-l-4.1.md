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
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-aiops/shared-content/topics/topic-map/wireless-sle.html
    title: "Wireless SLEs (HPE Mist)"
    checked: 2026-12-23
    expect: ["Time to Connect", "Internet Services", "Root Cause Analysis"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-wireless/shared-content/topics/topic-map/packet-captures.html
    title: "Dynamic and Manual Packet Captures (HPE Mist)"
    checked: 2026-12-23
    expect: ["paperclip icons", "Download Packet Capture", "Monitor > Service Levels"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-management/topics/topic-map/monitor-audit-logs.html
    title: "Monitor Administrator Activities (Audit Logs) (HPE Mist)"
    checked: 2026-12-23
    expect: ["Organization > Admin > Audit Logs", "Search by Message", "View details"]
  - url: https://networkingdocs.hpe.com/documentation/us/en/software/mist/mist-aiops/topics/concept/aiops-in-action.html
    title: "AIOps in Action (HPE Mist)"
    checked: 2026-12-23
    expect: ["Client Events", "Audit Logs", "dynamic packet capture"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 08:45 AM, employees on the third floor report that laptops take nearly half a minute to get online after waking from sleep, and several VoIP calls dropped while walking between conference rooms. Ten minutes later, an engineer mentions someone edited a WLAN configuration the night before. Instead of driving to the office with a laptop sniffer, you use Mist's monitoring stack: inspecting Service-Level Expectations (SLEs) and classifiers, downloading an automatically captured packet trace, reviewing Site and Client Insights, tuning email alerts, and checking Audit Logs to trace who changed what.

## What you need to know

### Service-Level Expectations (SLEs)

Mist presents telemetry as SLEs so an administrator can see user experience, then drill into the classifiers contributing to a poor result. A success-rate value is the share of experiences that met the configured goal for that metric. It is not a measurement of connection time by itself. Select the organization, site, device context, and time period that match the ticket before comparing results. Subscription entitlements affect which views appear.

The wireless SLE view includes these metrics:

| Wireless SLE | What it describes | Example classifiers or evidence |
|---|---|---|
| Time to Connect | Elapsed time from a client's association packet until it can move data | Authorization, Association, Internet Services, DHCP |
| Successful Connects | Success or failure of initial connections, roams, and ongoing connectivity | Association, Authorization, DHCP, ARP, DNS |
| Coverage | Active client signal strength as measured by the AP | Weak Signal, Asymmetry Downlink, Asymmetry Uplink |
| Roaming | Successful roaming between APs and a quality score | Latency, Stability, Signal Quality |
| Throughput | Estimated throughput per client, compared with the configured goal | Network Issues, Coverage, Device Capability, Capacity |
| Capacity | Available portion of total RF channel capacity | Non-Wi-Fi Interference, Client Usage, Wi-Fi Interference, Client Count |
| AP Health | Time APs are operational without rebooting or losing cloud connectivity | Low Power, AP Disconnected, Ethernet, Network |

HPE Mist Wired Assurance also presents Wired SLEs for **Throughput**, **Switch Health**, and **Successful Connects**. Use the domain and selected context to interpret the result. A weak SLE identifies user impact; a classifier and its details help narrow the cause.

### Dynamic packet captures

A qualifying wireless connection failure can trigger a short-term dynamic capture. Documented event types include DHCP Timeout, DHCP Denied, DHCP Terminated, Authorization Failure, 11r FBT Failure, OKC Auth Failure, and Association Failure. Captures are saved to the cloud. The documented workflow is `Monitor > Service Levels`, click **Insights**, open the relevant **Events** tab, then select an event marked with a paperclip. Open the event details and choose **Download Packet Capture**. The capture is supporting evidence for the event. It does not by itself establish the cause of every client symptom.

Manual captures are a separate tool. Do not start one as an automatic response to an SLE decline. First use the existing event evidence and follow the site's access and change process if more capture is needed.

### Insights, alerts, and audit records

The selected context and time period shape the SLE view. From an SLE classifier, open Root Cause Analysis for details about scope and impact. Insights can then show the affected client or event timeline. Follow the event links rather than assuming an organization summary describes every site equally.

Use the Alerts view to check whether the relevant notification is already configured for the affected scope. Confirm recipients and personal notification settings using the current portal labels. Do not create or alter an alert while collecting evidence for an incident.

For administrative changes, open `Organization > Admin > Audit Logs`. The page supports time, admin, and site filters, plus a `Search by Message` box. Some entries provide a `View details` link. In the simulated ticket observation below, a row for the relevant administrator and site has a message mentioning an update to site settings. That observation can line up a change with an incident, but it does not prove causation.

## How it works in practice

Resolve the 08:45 AM ticket by walking the Mist monitoring workflow from SLEs down to packet traces and Audit Logs:

Step 1: Open `Monitor > Service Levels`, select the affected site and incident time, then inspect **Time to Connect**. The simulated ticket evidence shows `68% success rate` and a visible `DHCP` classifier contribution. This value means 68 percent of the measured experiences met the configured SLE goal. It does not mean DHCP took 68 percent longer. Use the timeline and classifier details to check whether the impact is localized to the staff WLAN or spans other clients.

Step 2: Click **Insights** from the SLE view. In the relevant Events tab, inspect the affected client's event sequence. The simulated event list contains `DHCP Timeout` and shows a paperclip on that event. Click the event, review its details, and use **Download Packet Capture** if the button is present. Record the observed failure stage and time. Do not infer a root cause from the icon alone.

Step 3: Open `Organization > Admin > Audit Logs`. Set the time period, filter by the relevant admin and site, and use `Search by Message` for the affected setting. The simulated view includes a matching administrator and a message about a site settings update. Open `View details` if it is available. Compare the change time with the SLE and client event timeline before treating it as a cause.

:::predict Decide what to check next
The Time to Connect view shows DHCP among its classifiers, and Audit Logs show a site settings update in the same period. Should you roll back the WLAN immediately, or inspect the failing client event first?
Inspect the client event first. The DHCP classifier points to a DHCP-related delay. Inspect the event details and available packet capture to confirm the failing stage. Treat the audit message as a time-correlated lead, not proof of cause.
:::

```oca-lab
{
  "id": "mist-l-4-1-narrow-sle-triage",
  "type": "branch",
  "title": "Narrow the SLE failure before taking action",
  "prompt": "A helpdesk ticket says several users in one office cannot connect. Use Mist monitoring evidence to narrow the investigation before proposing remediation.",
  "trademark": "HPE Juniper Networking and Mist are trademarks of their respective owners. OpenCert Academy is independent.",
  "start": "sle",
  "nodes": {
    "sle": {
      "prompt": "Which first step matches the ticket and preserves useful evidence?",
      "choices": [
        {
          "label": "Reset the full AP fleet so every device starts from a known state",
          "verdict": "avoid",
          "outcome": "The action is broader than the evidence",
          "explain": "The report is scoped to one office. A fleet reset disrupts unrelated users and removes the chance to compare the failing site with healthy sites. Start with the site's measured experience."
        },
        {
          "label": "Open Monitor > Service Levels, select the reported site and time range, and identify the SLE with the user impact",
          "next": "classifier",
          "verdict": "best",
          "outcome": "The investigation is scoped",
          "explain": "The SLE view summarizes user experience by selected scope and time. Selecting the reported site avoids treating an organization-wide average as the local cause."
        }
      ]
    },
    "classifier": {
      "prompt": "The site's Successful Connects SLE is below its baseline. What is the next preferred step?",
      "choices": [
        {
          "label": "Open the failing classifier, then use its affected client or event details in Monitor > Insights to compare the failure stage and time",
          "verdict": "best",
          "outcome": "Evidence is narrow enough for a change proposal",
          "explain": "A classifier identifies the kind of failure. Drilling into affected clients and events can distinguish association, authorization, DHCP, or another stage. Record the observed scope and time before asking for a targeted change."
        }
      ]
    }
  }
}
```

Step 4: Review the existing Alerts view and the tenant notification settings for the affected site. Record whether the incident type and intended recipient are covered. Keep alert configuration changes in a separate approved request.

### Read the result at the right level

A site-level SLE may aggregate impact from several clients and APs. A classifier can identify a failure category, and its Root Cause Analysis details can narrow the affected scope. Compare the client, WLAN, AP, and timeline information available for that event before proposing a configuration change. Use only threshold values displayed for the tenant and metric being reviewed.

### Scope and entitlement checks

Start with the exact organization, site, device, and time range named in the ticket. `Monitor > Service Levels` has wireless, wired, and WAN views when the tenant has the required subscriptions. If a view or classifier is absent, verify entitlement, role, device support, and selected scope before treating the absence as a health result. HPE Juniper Networking documentation describes SLE scores as telemetry-based indicators and provides drill-downs to events or Insights. A score narrows the search; it does not by itself establish the cause. Packet capture availability and details depend on the event and product context. Handle any capture according to the organization's access and retention rules.

## Common pitfalls

- **Treating a Time to Connect success rate as a latency duration.** The success rate describes experiences meeting the configured threshold. Open a classifier to see the contributing issue category.
- **Changing radio power from an SLE summary alone.** Inspect the affected client, AP, and RF context before proposing a radio adjustment.
- **Assuming an alert message proves the cause.** Compare its scope and timestamp with the event and SLE evidence.
- **Resetting or rebooting a fleet after a localized SLE failure.** First identify the affected site, classifier, and clients.
- **Assuming every event has a capture.** Download is available only for events marked with the paperclip.

## Exam focus

- Recognize the wireless SLE names and the three wired SLEs. Match a classifier to the kind of connection or service issue it describes.
- Identify the documented wireless events that can trigger dynamic packet capture and use the paperclip workflow to retrieve a capture.
- Know the three **Insights** scopes (`Entire Site`, `Access Point`, `Client`).
- Use alert configuration as notification context and Audit Logs as evidence of administrator actions.
- Find administrator actions in `Organization > Admin > Audit Logs` with time, admin, site, and message filters.

## Summary

- Use SLE scope and classifier details to locate the affected site, client, and failure category before proposing a change.
- Use a paperclip-marked event to retrieve an available dynamic packet capture. Compare the event timeline with filtered Audit Logs to assess, but not assume, change impact.
