---
id: cysa-l-3.1b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-3.1]
lang: en
title: "Applying frameworks: threat-informed defense, purple teaming and detection coverage"
summary: "How analysts use ATT&CK and other frameworks day to day: building a threat profile, mapping detections, running purple team exercises, testing with open methodologies and reporting coverage."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-24
    expect: ["tactics"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10"
    checked: 2026-11-24
    expect: ["web application security risks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After the phishing incident, the insurer's CISO funds a small "threat-informed defense" program. The SOC lead must decide which attack techniques matter most to the company, check whether current tools would detect them, and run a first purple team exercise with the internal red team within six weeks. The board wants a one-page summary of progress each quarter.
:::

## What you need to know

### Threat-informed defense

Threat-informed defense means choosing security work based on how real adversaries operate against organizations like yours. Steps:

1. **Build a threat profile**: which adversary groups and criminal ecosystems target your sector, region and technology? Sources include ISAC reports, vendor threat reports, government advisories and your own incidents.
2. **Extract techniques**: list the ATT&CK techniques those adversaries use, such as T1566 Phishing, T1059.001 PowerShell, T1003 OS Credential Dumping, T1486 Data Encrypted for Impact.
3. **Assess coverage**: for each technique, record prevention controls, detection rules, data sources available, and response playbooks.
4. **Prioritize gaps**: fix the techniques that are both likely and poorly covered.
5. **Validate**: test with emulation, not assumptions.

### Data sources and detections

ATT&CK lists **data sources** and **data components** for each technique, such as process creation, command execution, network traffic content and authentication logs. Before writing a rule, confirm the data exists in your SIEM with enough detail. Many coverage gaps are data gaps: PowerShell script block logging off, no DNS logs, cloud audit logs not collected.

### Purple teaming

**Red teams** emulate adversaries; **blue teams** defend. In **purple team** exercises they work together: the red team runs a technique, the blue team checks whether it was prevented, logged, detected and responded to, and they tune controls on the spot. Benefits: faster improvement, shared understanding, and evidence for coverage claims.

**Adversary emulation plans** describe a realistic sequence of techniques for a specific group. Small, focused exercises (five to ten techniques) are easier to run and learn from than a full campaign.

### Testing methodologies

| Methodology | Focus |
|---|---|
| OSSTMM | Structured operational security testing with defined metrics |
| OWASP Web Security Testing Guide and Top 10 | Web application testing and common risks |
| Penetration testing standards (scoping, rules of engagement) | Authorized testing with clear limits |
| ATT&CK-based emulation | Behavior-focused testing of detection and response |

All testing needs **written authorization**, scope, timing and rules of engagement, especially in production.

### Reporting coverage

Use simple categories per technique: **not covered**, **logged only**, **detected**, **prevented**. Avoid heat maps that look complete but are based on untested assumptions. Track change over time and link each improvement to a ticket or change record.

### Choosing what to emulate

Not every technique is equally useful to test. Favor techniques that appear in several recent reports about your sector, that lead to high impact (credential theft, lateral movement, data encryption), and that your tools claim to detect but have never been tested against. Include at least one technique you expect to miss: proving a gap is as valuable as proving a detection, because it gives a clear case for investment. Document each test with the exact command or tool used, the time it ran, the host, and what the blue team saw, so results can be repeated after changes.

### Working with leadership

Leadership does not need technique IDs. Translate results into business terms: "We now detect the method used in most ransomware cases in our sector within five minutes; last quarter we did not detect it at all." Pair each gap with its business risk and the cost or effort to close it.

## How it works in practice

```text
Week 1: Threat profile
  - Sector reports: ransomware affiliates, business email compromise, credential theft
  - Top 15 techniques selected, e.g. T1566, T1059.001, T1003.001, T1021.001 (RDP),
    T1047 (WMI), T1486, T1567 (exfil to cloud storage)
Week 2-3: Coverage review
  - T1003.001 LSASS dumping: EDR alert exists (detected)
  - T1047 WMI remote execution: logged in EDR but no rule (logged only)
  - T1567 exfiltration to cloud storage: no proxy content inspection (not covered)
Week 4-5: Purple team exercise (authorized, test hosts, business hours)
  - Red runs 8 techniques; blue watches SIEM and EDR live
  - Results: 5 detected, 2 logged only, 1 missed; 3 new rules written and tested same day
Week 6: Report
  - One page: techniques tested, before/after status, next quarter's priorities
```

A detection idea for T1047 written after the exercise:

```text
Rule: Remote WMI process creation
Logic: process_creation where parent = "WmiPrvSE.exe"
       and child in ("powershell.exe","cmd.exe") and logon_type = network
Tuning: exclude known management servers; review weekly false positives
```

### Keeping it going

Repeat exercises quarterly, rotating techniques, and re-test old ones after major changes such as a new EDR version or SIEM migration. Feed real incidents back into the threat profile. Over time, the program becomes a measurable record of detection improvement rather than a one-off project.

### Connecting to incident response

Frameworks also help during live incidents. When an alert fires for one technique, the ATT&CK matrix suggests what the adversary may do next (for example, after credential dumping, lateral movement over RDP or SMB), so responders can hunt for those behaviors immediately instead of waiting for the next alert. Playbooks can reference technique IDs so responders find the right steps quickly.

Store exercise results in a shared tracker next to the coverage map. Each row lists the technique, the date tested, the result (prevented, detected, logged only, missed), the rule or control involved and the follow-up ticket. Over a year, this tracker becomes strong evidence for auditors and insurers that detection is tested, not assumed.

Share a summary of the tracker with the red team so the next exercise builds on what was learned.

:::predict The SOC coverage map marks a technique as “detected,” but the underlying log source stopped forwarding events during last month's test. Can the CISO report that coverage as validated?
No. Mark the status as unverified or currently not covered, restore the data source, and rerun an authorized test with a recorded expected event. Capture whether the control prevented, logged, detected, and supported response. A vendor capability or an old successful test does not establish current coverage when the required telemetry is absent.
:::
```oca-lab
{
  "id": "cysa-31b-coverage-branch-v1",
  "type": "branch",
  "title": "Validate a detection coverage claim",
  "start": "telemetry",
  "nodes": {
    "telemetry": {
      "prompt": "A technique is marked detected, but the required endpoint events did not reach the SIEM during the latest review. What should the coverage owner do?",
      "choices": [
        {
          "label": "Keep detected because the SIEM rule is enabled",
          "verdict": "avoid",
          "outcome": "The map overstates operational coverage.",
          "explain": "An enabled rule without input events cannot demonstrate detection."
        },
        {
          "label": "Mark the claim unverified and restore event collection",
          "verdict": "best",
          "outcome": "The map reflects the actual evidence gap.",
          "explain": "A detection cannot be validated when its necessary telemetry is missing.",
          "next": "exercise"
        }
      ]
    },
    "exercise": {
      "prompt": "Event forwarding is restored in a test environment. What evidence should the purple team record during its authorized check?",
      "choices": [
        {
          "label": "Expected event, observed alert, response timing, and follow-up owner",
          "verdict": "best",
          "outcome": "The result can be repeated and tied to a specific improvement.",
          "explain": "Evidence and ownership support a defensible coverage status and next action."
        },
        {
          "label": "Only that the test tool completed without an error",
          "verdict": "avoid",
          "outcome": "There is no proof that telemetry, detection, or response worked.",
          "explain": "Tool completion does not show what the blue team received or did."
        }
      ]
    }
  }
}
```

### Worked example: make a coverage claim testable

The insurer's SOC plans a small purple team exercise around a behavior identified in its threat profile. Before the exercise, the detection engineer confirms which data component the proposed analytic needs, whether the endpoint and SIEM are configured to collect it, and which team can view the resulting event. The exercise owner writes down the authorized hosts, time window, success criteria, and stop conditions. This turns “we have a rule” into a question that can be answered from observable results.

During the check, the red team performs only the approved emulation step on the designated test host. The blue team records the endpoint event, SIEM ingestion time, alert time, and analyst action. If the endpoint blocks the behavior, the outcome is prevention. If it allows the behavior but generates a usable alert, the result may count as detection. If an event exists without an alert, it is logged only. If required data never arrives, the test exposes a collection gap. The team should preserve these distinctions in the coverage map.

The detection engineer then checks whether the alert contains enough context to support a response. A notification that names a host but omits the user, process relationship, or timestamp may be difficult to act on. The SOC records the missing fields and assigns an owner to improve collection or rule logic. The team reruns the same authorized check after the change, using comparable conditions. It also notes false positives and any impact on routine administration so tuning does not silently suppress useful signals.

The exercise tracker links the technique, test date, scope, data source, expected behavior, observed result, analyst action, and follow-up ticket. The quarterly report summarizes verified coverage and unresolved gaps in plain business terms. It avoids claiming that a whole technique is covered because one narrow test succeeded. Coverage applies only to the tested behavior, data path, and environment. If the SIEM migrates or endpoint logging changes, the owner schedules a new validation. That discipline keeps the map current and gives leadership an honest view of defensive capability.

:::warning Common pitfalls
- **Coverage maps based on vendor claims** rather than tests.
- **Writing rules without the data source** being collected.
- **Testing in production without authorization** or rules of engagement.
- **Huge exercises with no follow-up.** Small, frequent and tracked works better.
- **Ignoring false positives**, which erode trust in new detections.
:::

:::exam-lens Exam focus
- Explain threat-informed defense and how ATT&CK supports it.
- Describe purple team exercises and adversary emulation.
- Recognize testing methodologies such as OSSTMM and OWASP guides and the need for authorization.
- Report detection coverage honestly and use it to prioritize work.
:::

## Summary

- Start from the adversaries most likely to target you.
- Map their techniques to prevention, logging and detection.
- Validate with purple team exercises, not assumptions.
- Data sources must exist before detections can work.
- Report coverage simply and track it over time.
