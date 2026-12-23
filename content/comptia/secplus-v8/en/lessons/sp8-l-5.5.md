---
id: sp8-l-5.5
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.5]
lang: en
title: "Audits and assessments: data gathering, engagement types, penetration testing and frameworks"
summary: "How audits are scoped and run, internal versus external assessments, penetration test types and reconnaissance, and reference models such as MITRE ATT&CK."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)"
    checked: 2026-11-24
    expect: ["testing"]
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-24
    expect: ["ATT&CK"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Preparing a payment software vendor for three annual reviews
A B2B payment software vendor serves major banks. Its largest customer mandates both an annual independent audit report and an external penetration test. Meanwhile, the board's audit committee requests an internal self-assessment ahead of outside auditors so gaps close before formal testing begins. The security manager must coordinate all three engagements cleanly without disrupting production traffic during peak year-end processing.
:::

## Attestation, internal assessments, and external audits

Audits and assessments generate verifiable confidence that controls actually operate as claimed (**NIST SP 800-115**). An **attestation** is a formal assertion that a statement or control posture is accurate; its credibility rises sharply when validated by an independent third party rather than self-certified internally.

- **Internal assessments**: include **compliance assessments**, **self-assessments** (fast, inexpensive internal checklists, yet less independent), and oversight by the board's **audit committee** (which keeps internal auditors independent from IT management).
- **External assessments**: include **regulatory examinations**, advisory **consultant reviews**, and **independent third-party audits** issuing formal customer-facing assurance reports.

Auditors collect traceable **data gathering** evidence through interviews, policy/document inspection, direct observation, statistical sampling of tickets and approvals, and technical testing.

## Penetration testing, knowledge levels, and reconnaissance

Penetration tests simulate real adversaries to uncover exploitable chained weaknesses across four focus styles: **physical** (doors, badges, tailgating), **offensive** (red team objective-driven testing), **defensive** (blue team detection and response validation), and **integrated** (purple team collaboration combining both sides to tighten alerts in real time).

| Test knowledge level | What testers receive beforehand | Primary advantage | Key limitation |
|---|---|---|---|
| **Known (white box)** | Full architecture docs, source code, credentials | Deepest coverage and high efficiency | Less realistic outsider perspective |
| **Partially known (gray box)** | Limited context (e.g., standard user login + API spec) | Balances realism with focused depth | Requires clear boundary scoping |
| **Unknown (black box)** | Target name only | Mirrors unassisted external attacker | Slower; may miss deeper flaws |

Pre-engagement **reconnaissance** divides sharply into two modes:

- **Passive reconnaissance**: collects open-source intelligence without sending packets to target infrastructure (DNS records, certificate transparency logs, job listings, public code repos).
- **Active reconnaissance**: directly probes target systems (port scanning, service banner grabbing, vulnerability scans). Detectable by defenders and requires written authorization.

Mapping discovered attack paths to **MITRE ATT&CK** tactics and techniques gives leadership standardized language showing exactly which adversary behaviors succeeded and which detections stayed silent.

Every engagement mandates signed **rules of engagement (RoE)** documenting in-scope/out-of-scope targets, testing windows, allowed methods, escalation contacts, data-handling rules, and hard stop conditions.

## Preserving independence and avoiding audit conflicts of interest

Credible assurance depends on **organizational independence**. An IT administrator cannot credibly audit the firewall rules they wrote last week. Internal audit teams should report functionally to the **board's audit committee** rather than the CIO or IT director, enabling them to escalate uncomfortable gaps (such as missing MFA on executive accounts) without fear of retaliation. Schedule internal **self-assessments** one to two quarters ahead of formal external audits so engineering teams have realistic runway to remediate issues before formal opinions are issued.

## Structuring actionable reports and driving remediation

An audit report or penetration test deliverable creates zero value if it sits unread inside a shared folder. High-impact reports organize findings into four crisp elements:

1. **Executive summary**: translates technical exposure into plain-language business impact for non-technical executives and the board.
2. **Scope and methodology**: specifies tested assets, exclusions, time windows, knowledge tier (known, partially known, unknown), and reference framework (**MITRE ATT&CK**).
3. **Reproducible risk-rated findings**: documents exact proof-of-concept steps, affected hosts/APIs, severity rating, and concrete root-cause remediation guidance.
4. **Management response and retest tracking**: assigns each finding a named owner, target fix date, formal acceptance criteria, and scheduled independent **retest** date.

Audit committees pay close attention to **repeat findings** appearing across consecutive years. Recurring gaps signal weak change management, missing ownership, or ineffective governance rather than isolated technical mistakes.

## Comparing data-gathering methods used by auditors

Assessors combine multiple complementary collection techniques because any single method leaves blind spots:

- **Interviews**: reveal how teams believe controls operate, uncovering informal workarounds and missing role clarity quickly.
- **Document and artifact review**: examines policies, standards, signed approvals, change tickets, and vendor contracts for completeness and currency.
- **Direct observation**: confirms physical badge enforcement, visitor sign-in procedures, clean-desk habits, and escorted server-room access live on site.
- **Sampling**: inspects a representative subset of records (for example, 25 terminated employees chosen randomly) to verify offboarding SLAs held consistently all year rather than just last week.
- **Technical testing**: executes active port scans, configuration checks, and controlled exploitation validating that technical controls block real attacks rather than existing only on paper.

## Selecting the right engagement style for the business goal

Align test design squarely with the question stakeholders need answered. Run **physical penetration tests** to stress-test doors, turnstiles, RFID badges, and reception scripts. Run **offensive (red team)** exercises to measure end-to-end detection and response against stealthy multi-stage intrusion goals. Run **defensive (blue team)** drills to validate SIEM rules, EDR containment speed, and playbook accuracy. Choose **integrated (purple team)** collaborations when the goal is rapid joint improvement: red team operators execute **MITRE ATT&CK** techniques live beside blue team engineers, tuning broken log pipelines and alerting rules immediately on the spot rather than waiting weeks for a static PDF report.

Remember **NIST SP 800-115** emphasis on **safe execution**: confirm emergency deconfliction contacts, test backup integrity beforehand, restrict testing strictly outside high-revenue change freezes, and handle discovered sensitive data or credentials strictly under encrypted retention rules destroyed upon engagement closure. After remediation completes, require independent **retesting and sign-off** before closing High or Critical audit items so customer portals and regulatory filings reflect verified reality.

Maintain a shared **audit evidence vault** indexed directly by control ID and collection date. Reusing validated Q3 internal artifacts and Q4 penetration test reports streamlines Q1 external audits dramatically while protecting engineering teams from answering identical evidence requests three times annually. Clear evidence naming and retention dates make annual audit cycles predictable and repeatable.

## The vendor's coordinated annual assurance calendar

```text
Q3  Internal self-assessment (85 customer controls)
    Owners upload evidence; internal audit samples 20 controls independently.
    Outcome: 6 gaps closed and tracked by the board audit committee.

Q4  External penetration test (partially known / gray box)
    Given: 1 customer-level account + API docs
    In scope: payment API, customer portal, VPN
    Out of scope: direct production DB access, third-party card network
    Window: weekdays 20:00 to 06:00 UTC (freeze 15 Dec to 5 Jan)
    Rules: active recon & exploitation allowed; no DoS; no social engineering
    Stop condition: any sign of live data modification -> halt & call lead
    Reporting: 11 findings mapped to MITRE ATT&CK techniques; 2 High fixed & retested

Q1  Independent third-party audit (reuses clean Q3/Q4 artifacts where accepted)
```

:::predict Why did the company pick a partially known (gray box) penetration test rather than an unknown (black box) test for its customer portal?
The core business question was "what can an attacker do with one compromised customer account?" Granting one standard login and API specification focuses testing hours directly on authorization bypasses and API flaws rather than burning days guessing URLs.
:::

:::warning Active testing without signed RoE creates legal liability
Never run port scans, exploitation scripts, or physical badge tests against production or third-party assets without explicit written authorization and clearly documented stop conditions. Repeat findings year after year signal a governance failure, not merely a technical bug.
:::

:::exam-lens What SY0-801 tests on sp8-5.5
Distinguish **attestation**, **internal self-assessments**, **audit committee oversight**, and **independent third-party audits**. Contrast **known/partially known/unknown** test types, **physical/offensive/defensive/integrated** modes, **passive vs. active recon**, and the role of **MITRE ATT&CK** and **rules of engagement**.
:::
