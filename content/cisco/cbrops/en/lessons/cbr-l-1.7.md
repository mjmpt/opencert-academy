---
id: cbr-l-1.7
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.7]
lang: en
title: "CVSS terms: attack vector, complexity, privileges, scope and impact"
summary: "How the Common Vulnerability Scoring System describes a vulnerability (attack vector, attack complexity, privileges required, user interaction, scope, and confidentiality, integrity and availability impact), how CVSS v3.1 and v4.0 differ, and how to read a vector string."
origin: ai-draft
sources:
  - url: https://www.first.org/cvss/v4.0/specification-document
    title: "CVSS v4.0 specification (FIRST)"
    checked: 2026-11-25
    expect: ["attack vector", "privileges required", "user interaction"]
  - url: https://www.first.org/cvss/
    title: "Common Vulnerability Scoring System (FIRST)"
    checked: 2026-11-25
    expect: ["common vulnerability scoring system"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A security advisory lands in the SOC's inbox for a flaw in the company's web conferencing server. It carries a CVSS base score of 9.8 and a vector string of `CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H`. The same morning, the vulnerability scanner reports a 7.8 flaw on every Windows laptop with the vector `CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H`. The vulnerability manager asks the analyst to explain both vectors in plain words to the change advisory board, so the board can see why one needs an emergency change and the other can follow the normal patch cycle.
:::

## What you need to know

### What CVSS is

The **Common Vulnerability Scoring System (CVSS)** is an open framework, maintained by FIRST, for describing the characteristics and severity of software vulnerabilities. It produces a numeric score from 0.0 to 10.0 and a vector string that records each metric value. CVSS v3.1 is still widely used; CVSS v4.0 is the current version. The **base** metrics describe the vulnerability itself; other metric groups adjust for threat activity and the environment.

### Exploitability metrics

| Metric | Question it answers | Values (worst first) |
|---|---|---|
| Attack Vector (AV) | From where can the attacker exploit it? | Network (N), Adjacent (A), Local (L), Physical (P) |
| Attack Complexity (AC) | Are there conditions beyond the attacker's control? | Low (L), High (H) |
| Privileges Required (PR) | What access must the attacker already have? | None (N), Low (L), High (H) |
| User Interaction (UI) | Must a user do something, like open a file? | v3.1: None (N), Required (R); v4.0: None (N), Passive (P), Active (A) |

- **Network** means exploitable remotely, across routed networks, such as over the internet. **Adjacent** means from the same local segment (same VLAN or Wi-Fi, Bluetooth range). **Local** means the attacker needs local access or a user to run something. **Physical** means hands on the device.
- **Low complexity** means the attack works reliably whenever it is attempted. High complexity means it needs special conditions, such as winning a race or knowing a secret value.
- **Privileges required: none** means an unauthenticated attacker can do it.
- **User interaction: none** means no victim action is needed, which is what makes a flaw "wormable" if it is also network-reachable.

CVSS v4.0 also adds **Attack Requirements (AT)**, which describes deployment conditions the attack depends on.

### Scope

In CVSS v3.1, **Scope (S)** says whether exploiting the vulnerable component can affect resources beyond its security authority. **Unchanged (U)**: the impact stays within the vulnerable component. **Changed (C)**: the impact crosses a boundary, such as escaping from a virtual machine to the host, or a browser flaw that affects the operating system. CVSS v4.0 replaces scope by scoring impact separately on the **vulnerable system** and on **subsequent systems**.

### Impact metrics

The impact metrics use the CIA triad: **Confidentiality (C)**, **Integrity (I)** and **Availability (A)** impact, each **High**, **Low** or **None**. High confidentiality impact means the attacker can read all data in the affected component, or very sensitive data.

### Other metric groups

- **Threat metrics** (v4.0; called temporal in v3.1) reflect current exploit maturity: is there working exploit code, is it being used in the wild?
- **Environmental metrics** let an organization adjust the score for its own systems, for example raising confidentiality requirements for a database of patient data, or reflecting compensating controls.
- **Supplemental metrics** (v4.0) add information such as whether the flaw is automatable, without changing the score.

The base score alone is not risk. Exposure, asset value and threat activity still matter.

### Severity ratings

| Score | Rating |
|---|---|
| 0.0 | None |
| 0.1 to 3.9 | Low |
| 4.0 to 6.9 | Medium |
| 7.0 to 8.9 | High |
| 9.0 to 10.0 | Critical |

### Where CVSS scores come from

For most published vulnerabilities, the vendor or the CVE numbering authority provides a base score, and national vulnerability databases publish one as well. The scores sometimes differ, because each party may judge a metric differently. Record which source you used. When an advisory gives only a score and no vector, ask for the vector: two flaws with the same score can have very different exploitability, and the vector tells you which one an attacker on the internet can reach.

## How it works in practice

The analyst decodes both vectors for the change advisory board.

```text
Flaw A: web conferencing server   CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H  -> 9.8 Critical
  AV:N  exploitable over the network (server is internet-facing)
  AC:L  works reliably, no special conditions
  PR:N  no account needed
  UI:N  no user has to click anything
  S:U   impact limited to the server itself
  C:H I:H A:H  full read, change and shutdown of the server
  Plain words: anyone on the internet can take over the server without logging in.

Flaw B: Windows laptops           CVSS:3.1/AV:L/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H  -> 7.8 High
  AV:L  attacker must already run code on the laptop
  PR:L  needs a normal user account
  C:H I:H A:H  full control once exploited (privilege escalation)
  Plain words: an attacker who already has a foothold as a user can become administrator.

Recommendation
  Flaw A: emergency change tonight; until patched, restrict access to known IP ranges
  Flaw B: normal monthly patch cycle, priority group; EDR rule for known exploit behavior
```

### Using environmental context

The conferencing server holds recordings of board meetings. The team records a high confidentiality requirement in the environmental metrics, which keeps the score at the top of the range. For flaw B, EDR blocks the known exploit technique, so the environmental score drops slightly, but the board still wants it patched, because local privilege escalation is a common second step after phishing.

```oca-lab
{
  "id": "cbrops-cvss-compare",
  "type": "branch",
  "title": "Reconcile the gateway vulnerability assessments",
  "start": "vectors",
  "nodes": {
    "vectors": {
      "prompt": "Two scanners report one gateway flaw. One vector says network reachable with no privileges; the other says local access with privileges. What should happen before prioritizing the public gateway?",
      "choices": [
        {
          "label": "Average the two scores and use the result as the gateway's final priority.",
          "verdict": "avoid",
          "outcome": "The conflicting assessment assumptions are hidden rather than resolved.",
          "explain": "Averaging incompatible vectors does not establish which scanner described the exposed gateway."
        },
        {
          "label": "Compare CVSS versions and vector metrics, scan method, deployed gateway path, and the vendor advisory.",
          "verdict": "best",
          "next": "context",
          "outcome": "The team identifies which access assumptions match the deployed service.",
          "explain": "The vectors encode different reachability and privilege assumptions, so their scores are not directly interchangeable."
        }
      ]
    },
    "context": {
      "prompt": "The vendor version matches the advisory and the gateway is publicly reachable, but no exploit evidence has been found. What should the risk record say?",
      "choices": [
        {
          "label": "Mark the gateway compromised because one scanner reported network access.",
          "verdict": "avoid",
          "outcome": "A scanner's vector is treated as incident evidence it did not provide.",
          "explain": "Confirm exploitation from relevant gateway or identity records and preserve the vulnerability assessment separately."
        },
        {
          "label": "Record confirmed exposure and service impact, choose a treatment owner and date, and keep exploitation status unconfirmed unless logs show use.",
          "verdict": "best",
          "outcome": "The gateway can be prioritized without turning vulnerability evidence into a compromise claim.",
          "explain": "CVSS and business context inform treatment; neither proves that an attacker used the flaw."
        }
      ]
    }
  }
}
```

### Worked prioritization: reconcile the assessment inputs

The two scanner results describe different attack assumptions, so do not average their scores or choose the more alarming number without review. Record the CVSS version, complete vector, scanner source, scan time, and target asset for each finding. Compare whether each scan was authenticated, which interface it tested, and whether the gateway is reachable from the stated network. Then verify the vendor advisory and the gateway's deployed version. A scanner reporting local access with privileges may be describing a different configuration or assessment path than one reporting network access without privileges.

Once the facts are reconciled, add environmental context. The gateway's public reachability, the business service it supports, existing access controls, and the cost of an outage can alter priority without changing the base technical observation. State the reason for treatment in the ticket: for example, exposure is confirmed and the service is critical, or the scanner assumption is not present on the deployed path. If an emergency patch is selected, record the owner, rollback plan, and verification of the deployed version. If a temporary access restriction is used, confirm it in the gateway policy and connection logs, and give it an expiry review.

Keep the original scanner findings even if one is later marked not applicable. A reviewer should be able to see what the tool observed and why the final assessment changed. A score summarizes defined metrics; it does not establish exploitation, business impact, or the absence of compensating controls. Reassess when the exposure or service role changes.

:::warning Common pitfalls
- **Reading AV:L as "low risk".** Local flaws are often used after phishing for privilege escalation.
- **Treating the base score as the organization's risk.** Add threat activity, exposure and environment.
- **Mixing up attack complexity and privileges required.** Complexity is about conditions; privileges is about access already held.
- **Ignoring scope changed.** A scope change means impact crosses a security boundary, such as VM escape.
- **Assuming v3.1 and v4.0 vectors are interchangeable.** v4.0 adds metrics such as attack requirements and splits impact.
:::

:::exam-lens Exam focus
- Define attack vector, attack complexity, privileges required, user interaction and scope.
- Interpret a CVSS vector string and explain what it means in plain words.
- Relate CVSS impact metrics to confidentiality, integrity and availability.
- Recognize that base scores describe severity, not organizational risk.
:::

:::predict Two scanners list one flaw, but one says network reachable without privileges and the other says local access with privileges. What should be compared before prioritizing the gateway?
Compare vector version, metric values, scan method, and affected deployment against the vendor advisory. Keep environmental asset value and exposure context distinct from the base score.
:::

## Summary

- CVSS scores vulnerability severity from 0.0 to 10.0 with a readable vector string.
- AV, AC, PR and UI describe how easily the flaw can be exploited.
- Scope (v3.1) shows whether impact crosses a security boundary.
- C, I and A impact describe the damage on the CIA triad.
- Threat and environmental metrics adapt the score to real-world context.
