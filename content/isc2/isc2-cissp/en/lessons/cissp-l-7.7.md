---
id: cissp-l-7.7
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.7]
lang: en
title: "Operate and maintain detection and preventative measures"
summary: "Running firewalls, IDS and IPS, allow and deny lists, third-party security services, sandboxing, honeypots, anti-malware and machine learning based tools so that they keep working, stay tuned and are checked."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-11-25
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/honeypot
    title: "Honeypot (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["honeypot"]
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)"
    checked: 2026-11-25
    expect: ["malware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company had a good security stack on paper: next-generation firewalls, an IPS, an email sandbox and EDR on every laptop. A review after a phishing-led intrusion shows how it decayed in practice. The firewall had 3,800 rules, 900 of them "any any" from old projects. The IPS ran in detection-only mode because a rule once blocked a business application. The email sandbox was bypassed for a list of "trusted" partner domains, one of which was compromised. And EDR was disabled on 11 percent of laptops by users with local admin rights. The CISO's message to the operations team is short: "Buying controls is not the same as operating them."
:::

## What you need to know

### Firewalls

Firewalls enforce rules on traffic between zones. Operating them well means:

- **Default deny**: allow only what is needed; deny everything else.
- **Rule documentation**: each rule has an owner, a business reason, a ticket and, where possible, an expiry date.
- **Rule reviews**: remove unused, duplicate, shadowed and overly broad rules on a schedule. NIST SP 800-41 recommends policies based on risk and regular review.
- **Change control**: rule changes follow the change process.
- **Logging**: log denied and important allowed traffic to the SIEM.

Types range from packet filters and stateful firewalls to application proxies, next-generation firewalls and web application firewalls.

### IDS and IPS

Intrusion detection systems alert; intrusion prevention systems block inline. Operation includes signature updates, tuning to reduce false positives, placement where traffic is visible (including decrypted traffic where policy allows), and a plan to move rules from detect to prevent mode after testing, instead of leaving the whole system in detect mode forever.

### Allow lists and deny lists

| Approach | How it works | Strength | Weakness |
|---|---|---|---|
| Deny list (block list) | Block known bad items: malware hashes, malicious domains, IPs | Easy to start; low business friction | Misses new and unknown threats |
| Allow list | Permit only known good items: approved applications, destinations | Strong against unknown threats | Needs maintenance; can block legitimate work |

Application allow listing on servers and critical endpoints is one of the most effective controls against malware. Lists need owners and regular review.

### Third-party security services

Organizations often use managed security services: managed detection and response (MDR), managed firewalls, DDoS protection, email security and secure web gateways delivered from the cloud. Operating them still requires oversight: clear SLAs, access to logs and alerts, defined escalation and response authority, and periodic review of the provider's performance.

### Sandboxing

A **sandbox** runs suspicious files or links in an isolated environment and watches their behavior before allowing delivery. Sandboxes catch malware that signatures miss, but attackers try to evade them with delays and environment checks. Bypass lists, such as "trusted" sender domains, weaken them.

### Honeypots and honeynets

A **honeypot** is a decoy system designed to attract attackers, so that any interaction is suspicious by definition. A honeynet is a network of honeypots. **Honeytokens** are fake credentials or records placed where only an intruder would use them. They give high-confidence alerts with few false positives. They must be isolated so they cannot be used as a launch point, and they must not entrap: they detect, they do not encourage crimes that would not otherwise happen.

### Anti-malware

Anti-malware has evolved from signature-based antivirus to **endpoint protection platforms** and **EDR** that combine signatures, behavior analysis, exploit prevention and response actions. NIST SP 800-83 covers malware prevention and handling. Operation includes coverage monitoring (every device has a healthy agent), tamper protection so users cannot disable it, timely updates and investigation of alerts.

### Machine learning and AI based tools

Many detection tools use **machine learning** to classify files, spot anomalous behavior or score risk. They can detect new threats, but they need good training data, tuning, and human review of results. Attackers may try to evade or poison models. Treat their output as signals for analysts, with measured false positive and false negative rates.

### Keeping controls effective

All preventative and detective controls need the same operating routine: coverage checks, health monitoring, updates, tuning, change control, testing (for example with breach and attack simulation) and periodic review.

### Testing that controls still work

Controls fail silently. A firewall rule change can open a port, an EDR update can stop on some devices, and a sandbox can lose its license. Regular checks catch this: safe test files that anti-malware should detect, scheduled scans that confirm only approved ports are open, and simulated attack techniques that should raise alerts. A control that has not been tested recently should be treated as unproven.

## How it works in practice

### The logistics company's operating plan

```text
Firewall:   rule review project -> 900 any-any rules traced to owners; 640 removed,
            260 narrowed; quarterly review; every new rule needs owner + expiry
IPS:        blocking enabled for high-confidence signatures; business app exception
            narrowed to its two servers; remaining rules moved to block in 3 waves
Sandbox:    "trusted domain" bypass list removed; partners scanned like everyone else
EDR:        local admin removed from users; tamper protection on; daily coverage
            report, devices without healthy agent lose network access via NAC
Allow list: application allow listing on all servers and warehouse kiosks
Honeytokens: fake admin account and fake "passwords.xlsx" on file servers,
            any use -> severity 1 alert
MDR:        provider contract updated with 15-minute escalation for critical alerts
            and authority to isolate endpoints
```

### Measuring control health

| Measure | Target |
|---|---|
| Endpoints with healthy EDR agent | >= 99% |
| Firewall rules with owner and review date | 100% |
| IPS signatures in block mode (high confidence) | 100% |
| Sandbox bypass entries | 0 without documented exception |

:::predict A warehouse endpoint agent reports healthy, but its last central check-in was four days ago. What should the analyst conclude?
The endpoint's protection status is unverified. Check the management service and endpoint connectivity, confirm the local policy and signature status through approved health records, and raise an incident or maintenance ticket if the reporting gap persists. Do not count the device as monitored until fresh evidence confirms it.
:::

A control review should connect each tool to a defined security purpose and an owner. In the logistics company, a firewall rule may protect a warehouse service, while endpoint protection covers employee workstations. The team should record the system, expected behavior, alert destination and review date for each control. A dashboard showing that an agent is installed does not prove that it reports or blocks as intended. A safe validation uses approved test events, vendor health status and documented configuration checks. The analyst records the result and opens a change ticket when a control is stale or misconfigured. This evidence also helps distinguish a coverage gap from a monitoring gap. When a control fails, the response should restore the intended protection, assess the period of exposure and inform the owner. Repeating the check after remediation confirms the corrective change worked. The resulting record supports operational decisions without treating tool count as a measure of protection.

:::warning Common pitfalls
- **Rule sprawl.** Firewalls collect broad, unused rules; review and expire them.
- **Leaving IPS in detect-only mode forever.** Tune and move to prevention step by step.
- **Bypass lists for "trusted" partners.** Trusted parties get compromised too.
- **Letting users disable endpoint protection.** Use tamper protection and remove local admin rights.
- **Deploying honeypots that can attack others.** Isolate them carefully.
- **Trusting machine learning output blindly.** Measure and review it.
:::

:::exam-lens Exam focus
- Describe how to operate firewalls, IDS and IPS effectively.
- Compare allow lists and deny lists.
- Explain sandboxing, honeypots and honeytokens and their limits.
- Describe the oversight needed for third-party security services.
- Explain the role and limits of anti-malware and machine learning tools.
:::

## Summary

- Controls only work when they are operated: maintained, tuned, monitored and reviewed.
- Firewalls need default deny, owned rules and regular cleanup.
- IPS should block high-confidence threats, not only alert.
- Allow lists stop unknown threats; deny lists only stop known ones.
- Sandboxes, honeypots and honeytokens add detection depth.
- Endpoint protection needs full coverage and tamper protection; ML tools need human review.
