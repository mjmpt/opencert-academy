---
id: cysa-l-2.4
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.4]
lang: en
title: "Control types, risk and the vulnerability management program"
summary: "Control categories and functions, patch and configuration management, risk treatment, exceptions and attack surface management."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-23
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/compensating_controls
    title: "Compensating controls (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["compensating"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls (Center for Internet Security)"
    checked: 2026-11-23
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-23
    expect: ["risk assessments"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-23
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new compliance manager asks why some controls on your register are labeled "preventive" and others "detective", why the firewall policy is "technical" and the acceptable use policy "managerial", and why management signed a "risk acceptance" for a legacy system. The labels matter because they drive audits, budgets and the order of work. This lesson gives you the vocabulary for control types and risk handling, which the next lesson turns into a vulnerability management program.

## What you need to know

### Control categories

Security controls are grouped by who or what carries them out.

| Category | Meaning | Examples |
| --- | --- | --- |
| Managerial (administrative) | Policies, risk and governance decisions | Security policy, risk assessment, vendor review |
| Operational | Day-to-day practices done by people | Security awareness training, incident handling, physical guards |
| Technical | Implemented in hardware, software and configuration | Firewall rules, MFA, encryption, EDR |
| Physical | Protect the physical environment | Locks, badges, cameras, fences |

NIST SP 800-53 organizes its catalog into control families such as access control, audit and accountability, configuration management, incident response and risk assessment. Many organizations map their own controls to families like these.

### Control functions

A control also has a purpose:

| Function | Purpose | Example |
| --- | --- | --- |
| Preventive | Stop an event before it happens | Patching, MFA, network segmentation |
| Detective | Notice an event as it happens or after | SIEM alerts, IDS, log review, file integrity monitoring |
| Corrective | Reduce harm and restore after an event | Restore from backup, reimage, apply a fix |
| Deterrent | Discourage attackers | Warning banners, visible cameras, legal notices |
| Compensating | Substitute when the usual control is not feasible | Isolation of an unpatchable system, extra monitoring |
| Directive | Tell people what to do | Policies, standards, procedures |
| Responsive | Act during an incident | Containment playbook |

A single mechanism can serve several functions. A firewall prevents unauthorized connections and detects them through logging.

### Risk concepts

- **Risk** is the potential for loss: the combination of the likelihood of a threat exploiting a vulnerability and the impact. NIST SP 800-30 explains risk assessment as identifying threats, vulnerabilities, likelihood and impact.
- **Inherent risk** exists before controls. **Residual risk** remains after controls. **Risk appetite** and **tolerance** express how much the organization will accept.
- **Risk response options:**
  - **Mitigate (reduce):** apply controls.
  - **Transfer (share):** insurance or contract shifts financial impact.
  - **Avoid:** stop the risky activity.
  - **Accept:** knowingly live with the residual risk, with approval.
- **Risk register.** A tracked list of risks with owner, rating, treatment and review date.
- **Quantitative terms.** Single loss expectancy (SLE) is asset value times exposure factor. Annualized loss expectancy (ALE) is SLE times annualized rate of occurrence. If a flaw could cost 200,000 in one event with a 10 percent yearly chance, ALE is 20,000. A control costing 5,000 a year is easy to justify.

### Vulnerability management as a risk process

Vulnerability management is the continuing cycle of identifying, evaluating, treating and reporting vulnerabilities. It uses risk language: each finding is a risk to rate and to treat with one of the options above.

### Other terms the objective touches

- **Attack surface management.** Continuous discovery of exposed assets.
- **Zero-day.** A vulnerability with no vendor fix yet. Controls shift to detection, compensating controls and rapid response.
- **Policies, standards, procedures.** Policy states intent, standards set requirements, procedures give steps.
- **Frameworks.** The CIS Critical Security Controls give a prioritized set of safeguards. Many organizations use them to decide what to implement first.

## How it works in practice

Classify and treat a real finding to see the vocabulary in use.

**Finding:** A legacy file server runs an end-of-life operating system. It holds engineering drawings, and replacing it is planned for next year.

**Step 1: rate the risk.** Likelihood: medium (reachable from engineering network, no patches). Impact: high (intellectual property). Rating: high. Annualized estimate: asset value 500,000, exposure factor 0.4, so SLE 200,000. Annual rate of occurrence 0.25 gives ALE 50,000.

**Step 2: choose a response.** Options:

| Option | Cost per year | Residual risk |
| --- | --- | --- |
| Accept | 0 | High, ALE 50,000 |
| Replace now | 120,000 one time | Low |
| Isolate plus monitor (compensating) | 8,000 | Medium, ALE reduced to about 10,000 |
| Transfer (cyber insurance) | 15,000 premium | Financial impact covered, data loss remains |

You recommend isolate plus monitor now, replace on schedule. The cost of 8,000 against an ALE reduction of 40,000 is justified.

**Step 3: record the controls by type.**

```text
Control                                  Category    Function
Network isolation to 3 hosts             Technical   Preventive (compensating)
File integrity monitoring on shares      Technical   Detective
Weekly access review by data owner       Operational Detective
Decommission plan with date              Managerial  Corrective
Backup copy offline, restore test        Technical   Corrective
```

**Step 4: document and approve.** The risk register entry has the owner (engineering director), treatment (mitigate, interim), residual rating (medium), the next review date (90 days) and the approver. If the owner chose to accept, the record would say so with a date and a signature.

**Step 5: measure.** Report the open exceptions, their age and how many have expired. An expired exception without a decision is a governance failure.

### Control versus risk response: a quick way to tell

Ask "is this a thing we implement, or a decision we make about a risk?" Implementing MFA is a control. Deciding to buy insurance is a risk transfer. Writing a policy is a directive control. Deciding to not roll out MFA on one system, with approval, is risk acceptance.

## Common pitfalls

- **Confusing control category with function.** Technical describes how it is built, preventive describes what it does. A control has both.
- **Calling every compensating control equivalent.** It must provide comparable protection, and that must be verified.
- **Accepting risk without an owner.** Security cannot accept business risk on behalf of the business.
- **Treating risk transfer as risk removal.** Insurance pays after the loss. The incident still happens.
- **Using precise numbers as if they were facts.** Quantitative estimates are rough. Document assumptions.
- **No review date.** Risks change. A register entry without review rots.

## Exam focus

- Classify a control by category and function.
- Recognize compensating and detective controls in a scenario.
- Select a risk response (mitigate, transfer, avoid, accept) and justify it.
- Calculate SLE and ALE from given values.
- Explain how vulnerability management uses risk language.

## Summary

- Controls have a category (managerial, operational, technical, physical) and a function (preventive, detective, corrective, deterrent, compensating, directive).
- Risk responses are mitigate, transfer, avoid and accept, recorded in a risk register with an owner.
- Residual risk is what remains after controls.
- SLE and ALE put rough money values on risks to compare options.
- Vulnerability findings are risks to be rated, treated and reviewed.
