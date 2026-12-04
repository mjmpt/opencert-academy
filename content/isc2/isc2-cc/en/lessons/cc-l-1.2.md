---
id: cc-l-1.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.2]
lang: en
title: "\"Risk management: assets, threats, vulnerabilities, likelihood, impact and treatment\""
summary: "The vocabulary of risk (asset, threat, vulnerability, likelihood, impact), how a simple qualitative risk assessment works, the four ways to treat a risk, and how risk appetite and tolerance guide the choice."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/risk
    title: "Risk (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["risk"]
  - url: https://csrc.nist.gov/glossary/term/risk_assessment
    title: "Risk assessment (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["risk assessment"]
  - url: https://csrc.nist.gov/glossary/term/risk_tolerance
    title: "Risk tolerance (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["risk tolerance"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-24
    expect: ["risk assessments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional bakery chain with 12 shops takes online orders through a web shop run on one rented server. The owner has a small IT budget and a long list of worries from a recent industry newsletter: ransomware, card fraud, a fire at the head office, a disgruntled employee, a failing laptop. The new IT coordinator cannot fix everything at once. They are asked to produce a ranked list for the next board meeting: which risks matter most, and what to do about each one.

## What you need to know

### The vocabulary of risk

- **Asset**: anything of value to the organization. Data (customer orders, recipes), systems (the web shop server), people, buildings, reputation.
- **Threat**: anything that could cause harm to an asset. Threat sources can be adversarial (criminals, insiders), accidental (a staff mistake), structural (hardware failure) or environmental (fire, flood).
- **Vulnerability**: a weakness that a threat could exploit. An unpatched web server, a weak password, no backups, a server room with no fire suppression.
- **Likelihood**: how probable it is that a threat will exploit a vulnerability in a given period.
- **Impact**: how much harm results if it happens, in money, downtime, legal penalties or reputation.
- **Risk**: the combination of likelihood and impact. NIST describes risk as a measure of how much an entity is threatened by a potential event, as a function of the impact and the likelihood.

A threat with no matching vulnerability, or a vulnerability no threat can reach, gives little risk. Risk exists where they meet an asset of value.

### Risk assessment

A **risk assessment** identifies, estimates and prioritizes risks. A simple process:

1. **Identify assets** and their value to the business.
2. **Identify threats and vulnerabilities** for each asset.
3. **Estimate likelihood and impact**, often on a scale such as low, medium, high.
4. **Determine risk** by combining them, for example in a 3 by 3 or 5 by 5 matrix.
5. **Prioritize** so the highest risks get attention first.

Assessments can be **qualitative** (ratings such as high, medium, low, quick and good for small teams) or **quantitative** (money values, such as annual loss expectancy, more precise but needing good data). Many organizations use a mix.

### Risk treatment

Once a risk is assessed, the organization chooses how to treat it. There are four classic options:

- **Mitigate (reduce)**: apply controls to lower likelihood or impact. Patching the server, adding MFA, installing fire suppression.
- **Transfer (share)**: move part of the financial impact to another party, usually through **insurance** or a contract. The risk does not disappear, and reputation damage usually cannot be transferred.
- **Avoid**: stop the activity that creates the risk. For example, stop storing card numbers and use a payment provider instead.
- **Accept**: knowingly take the risk without further action, because treatment costs more than the expected loss or the risk is within tolerance. Acceptance must be a documented decision by someone with authority, not neglect.

After treatment, some **residual risk** always remains. The goal is to bring it within acceptable limits, not to zero.

### Risk appetite and tolerance

- **Risk appetite**: the broad amount and type of risk an organization is willing to pursue or keep to reach its goals. A startup may have a high appetite; a hospital a low one.
- **Risk tolerance**: the acceptable level of variation for a specific objective or risk, such as "no more than four hours of web shop downtime per quarter".

Leadership sets appetite and tolerance. Security staff use them to decide which risks need treatment.

### Risk registers and ongoing review

A **risk register** records each risk with its description, owner, ratings, chosen treatment and status. Risks change as threats evolve and the business changes, so the register is reviewed regularly, not filled in once.

### AI risks

New AI tools add risks to the register: staff pasting confidential recipes into a public chatbot, an AI assistant that makes wrong decisions on orders, or a vendor using customer data to train its models. They are assessed the same way: asset, threat, vulnerability, likelihood, impact.

### Who owns a risk

Every risk in the register needs a **risk owner**: a manager with the authority and budget to decide on treatment. Security staff advise and measure, but the business owner of the asset decides. When the bakery's web shop risk is rated high, the head of online sales owns it, not the IT coordinator.

## How it works in practice

The IT coordinator builds a short risk register for the board:

```text
ID  Asset             Threat / vulnerability                      L   I   Risk   Treatment
R1  Web shop server   Ransomware via unpatched CMS, no offline backup  H   H   High   Mitigate: patch, offline backups, MFA
R2  Card data         Fraud; shop stores card numbers                  M   H   High   Avoid: move to hosted payment page
R3  Head office       Fire; no off-site copy of accounts                L   H   Medium Mitigate + transfer: cloud backup, insurance
R4  Recipes           Insider leak by departing staff                   L   M   Low    Mitigate: access on need-to-know, exit checklist
R5  Shop laptops      Hardware failure                                  M   L   Low    Accept: spare laptop in each region
R6  Order data        Staff paste data into public AI chatbot           M   M   Medium Mitigate: policy, approved AI tool
Owner for each risk named; review every quarter
```

### Explaining the choices

The board asks why card data is "avoid" rather than "mitigate". The coordinator explains that securing stored card numbers to industry standards would be expensive, while a hosted payment page means the bakery never sees the numbers. The risk does not need managing because the activity stops. For the laptops, a spare in each region costs less than any control, so the board signs an acceptance.

### Residual risk

Even after patching and backups, ransomware remains possible. The coordinator records the residual risk as medium and adds cyber insurance, then schedules a restore test to check the backups would really work.

## Common pitfalls

- **Confusing threat and vulnerability.** The threat is the attacker or event. The vulnerability is the weakness.
- **Thinking transfer removes the risk.** Insurance covers money, not reputation or downtime.
- **Accepting by default.** Acceptance must be a documented decision by an authorized person.
- **Aiming for zero risk.** Residual risk always remains.
- **Doing one assessment and never updating it.**

## Exam focus

- Define asset, threat, vulnerability, likelihood, impact and risk.
- Describe the steps of a risk assessment and qualitative versus quantitative methods.
- Choose between mitigate, transfer, avoid and accept for a scenario.
- Explain risk appetite, risk tolerance and residual risk.

## Summary

- Risk combines likelihood and impact of a threat exploiting a vulnerability in an asset.
- Assessments identify, rate and prioritize risks.
- Treatments are mitigate, transfer, avoid and accept.
- Appetite and tolerance, set by leadership, guide which risks need action.
- Residual risk remains and is tracked in a risk register.
