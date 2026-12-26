---
id: cbr-l-1.4
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.4]
lang: en
title: "Risk, threat, vulnerability and exploit"
summary: "The difference between a threat, a vulnerability, an exploit and risk, how risk is scored and weighted, and the ways to reduce, transfer, accept or avoid risk after an assessment."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/risk
    title: "Risk (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["risk"]
  - url: https://csrc.nist.gov/glossary/term/threat
    title: "Threat (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["threat"]
  - url: https://csrc.nist.gov/glossary/term/vulnerability
    title: "Vulnerability (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["vulnerability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing company's weekly vulnerability scan reports 1,200 findings. The IT manager asks the SOC to tell him which ones to fix first, because his team can patch about 60 systems per week. A few days later, a news alert says a criminal group is actively using a flaw in the company's VPN appliance, and a public proof-of-concept exploit is on a code-sharing site. The board wants to know: "Are we at risk, and how much?" The analyst must explain the difference between a vulnerability, a threat, an exploit and risk, and then rank the work.
:::

## What you need to know

### The four terms

- A **vulnerability** is a weakness in a system, procedure, control or implementation that could be exploited. Examples: an unpatched VPN appliance, a default password, a missing access check in a web app, an untrained employee.
- A **threat** is any circumstance or event that could harm the organization by exploiting a vulnerability. It includes threat actors (a ransomware group), and also accidents and natural events (a flood, a mistaken deletion).
- An **exploit** is the code, tool or technique that takes advantage of a specific vulnerability. A proof-of-concept script for the VPN flaw is an exploit.
- **Risk** is the measure of how much an organization is threatened by a potential event: a combination of the **likelihood** that a threat exploits a vulnerability and the **impact** if it does.

A simple way to remember it: a vulnerability is the open door, a threat is someone who might walk through it, an exploit is the way they open it, and risk is how likely that is and how much it would cost.

### No threat, no risk; no vulnerability, no risk

Risk needs both a threat and a vulnerability. A vulnerable server with no network path for any attacker carries little risk. A determined attacker facing a fully patched, well-configured system finds little to exploit. Real systems are in between, so risk is always a matter of degree.

### Risk scoring and weighting

Organizations score risk so they can compare and prioritize.

- **Qualitative scoring** uses levels such as low, medium, high and critical for likelihood and impact, often in a matrix.
- **Quantitative scoring** uses numbers, such as expected annual loss.
- **Weighting** adjusts scores by business context: a vulnerability on an internet-facing system or on a critical asset weighs more than the same flaw on an isolated test machine. Known active exploitation raises likelihood.

| Likelihood / Impact | Low | Medium | High |
|---|---|---|---|
| High | Medium | High | Critical |
| Medium | Low | Medium | High |
| Low | Low | Low | Medium |

Vulnerability severity scores such as CVSS describe the technical severity of a flaw. They are an input to risk, not the risk itself: a CVSS 9.8 flaw on a lab machine with no data may be lower risk than a CVSS 7.5 flaw on the internet-facing payment server.

### Risk assessment

A **risk assessment** identifies assets, threats and vulnerabilities, estimates likelihood and impact, and records the resulting risks in a register. It is repeated regularly and after major changes.

### Risk responses

| Response | Meaning | Example |
|---|---|---|
| Reduce (mitigate) | Apply controls to lower likelihood or impact | Patch the VPN, add MFA, segment the network |
| Transfer (share) | Move financial impact to another party | Cyber insurance, outsourcing with contractual liability |
| Accept | Formally accept the risk when cost of control exceeds benefit | Low-risk legacy test system, documented sign-off |
| Avoid | Stop the activity that creates the risk | Decommission an unneeded internet-facing service |

Risk is rarely reduced to zero. What remains after controls is **residual risk**, which management must accept.

## How it works in practice

The analyst builds a short prioritization from the scan and the news alert.

```text
Vulnerability prioritization: week 48 (scan 1,200 findings)

Rank  Asset               Exposure    Vulnerability            CVSS  Exploit status        Asset value  Risk
1     VPN appliance x2    Internet    Auth bypass in VPN OS    9.8   Active exploitation   Critical     Critical
2     ERP web server      Internet    Outdated web framework   8.1   Public PoC            High         High
3     File server         Internal    SMB signing disabled     5.3   Common technique      High         Medium
4     Engineering laptops Internal    Browser 2 versions old   8.8   None known            Medium       Medium
...
900+  Lab test VMs        Isolated    Various                  4-9   None                  Low          Low

Actions
  Rank 1: emergency change tonight, patch both appliances; until then restrict VPN to known IP ranges
  Rank 2: patch in next change window (Thursday)
  Rank 3: enable SMB signing via policy, monitor for issues
  Lab VMs: accept risk, documented by IT manager, revisit next quarter
```

### Explaining it to the board

The analyst writes: "We have a vulnerability in our VPN. A known criminal group (the threat) is using a public exploit for it right now. Because the VPN is reachable from the internet and gives access to the internal network, the likelihood and impact are both high, so the risk is critical. We will reduce it tonight by patching, and we are checking logs for signs that it was already used."

### Checking whether the exploit was already used

Because exploitation is active, patching is not enough. The SOC searches VPN logs for the indicators published with the alert, and looks for unusual sessions in the weeks before the patch. Reducing risk going forward does not answer whether the past was safe.

### Worked risk decision: score exposure without claiming exploitation

The public gateway has a documented vulnerability, but the affected function requires an account and supports a critical service. Those facts inform likelihood and impact separately. Public reachability can increase exposure, while the account requirement changes the access assumptions. Critical service dependency increases potential business impact. None of these facts proves that an attacker used the flaw. Keep the vulnerability record distinct from an incident record unless logs or other evidence show exploitation.

Before assigning a treatment date, verify the product and version against the vendor advisory, identify which gateway instances expose the affected function, and confirm whether authentication is actually enforced on the relevant path. Review the current vulnerability assessment for its assumptions and record any environmental context that changes the risk. The score is a prioritization aid, not a substitute for the evidence. A public service with a high-impact role may justify an emergency change even when exploitation is unconfirmed, while a test system could receive a different treatment based on its exposure and business role.

If a patch cannot be applied immediately, document a temporary reduction such as limiting the VPN to known ranges or restricting access to the affected function, then verify the control in configuration and access logs. Set an owner, expiry or review date, and the patch window. Search relevant authentication and gateway logs for signs of use during the exposure period, but do not call the system compromised from the vulnerability alone. If evidence of exploitation appears, open a separate incident and preserve the original logs before remediation.

:::warning Common pitfalls
- **Treating CVSS as risk.** CVSS rates technical severity; risk adds exposure, asset value and threat activity.
- **Mixing up threat and vulnerability.** The attacker or event is the threat; the weakness is the vulnerability.
- **Calling a vulnerability an exploit.** The exploit is the method or code that uses the weakness.
- **Accepting risk informally.** Acceptance needs a named owner and a record.
- **Patching an actively exploited flaw without checking for past compromise.** Look for signs of earlier exploitation too.
:::

:::exam-lens Exam focus
- Distinguish risk, threat, vulnerability and exploit in a scenario.
- Explain risk as likelihood combined with impact, and how scoring and weighting work.
- Describe risk assessment and the responses: reduce, transfer, accept, avoid.
- Recognize that active exploitation and exposure raise priority.
:::

:::predict A public gateway has a documented flaw, requires an account for the affected function, and supports a critical service. Does the flaw prove compromise, and what informs treatment?
No. The flaw is a weakness, not evidence of exploitation. Assess exposure, prerequisites, asset impact, mitigations, and signs of use, then document a proportionate risk treatment.
:::

## Summary

- A vulnerability is a weakness; a threat could exploit it; an exploit is the method; risk combines likelihood and impact.
- Risk needs both a threat and a vulnerability.
- Score and weight risk with exposure, asset value and threat activity, not severity alone.
- Responses are reduce, transfer, accept or avoid; some residual risk always remains.
- Prioritize actively exploited, internet-facing flaws on critical assets first.
