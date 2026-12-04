---
id: sp8-l-5.2
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-5.2]
lang: en
title: "\"Risk management: identification, assessment, analysis, register, treatment, BIA and SLE/ALE\""
summary: "How organizations find, measure, record and treat risk, including the quantitative formulas and the business decisions around risk appetite."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-24
    expect: ["risk assessment"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-11-24
    expect: ["Cybersecurity Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A chain of 25 pharmacies keeps its prescription system in one server room at the head office. In the past five years the building's basement flooded twice. Each time, the server room was fine, but the board now asks a direct question: "Should we pay 180,000 USD to move the system to a cloud provider, or is the risk acceptable?" The risk manager must turn a vague worry into numbers, put it in the risk register next to other risks, and recommend a treatment the board can approve or reject.

## What you need to know

### The risk management process

1. **Identify** risks: what could go wrong, to which asset, from which threat and vulnerability.
2. **Assess and analyze**: how likely is it, and how bad would it be?
3. **Record** in a risk register.
4. **Treat**: decide what to do about each risk.
5. **Monitor and report**: risks change, so review them.

NIST SP 800-30 is a widely used guide for the assessment step. The NIST Cybersecurity Framework places risk management strategy within its Govern function, so risk decisions are tied to business objectives.

### Types of assessment

- **Ad hoc**: done when a need arises, such as a new vendor or a news event.
- **Recurring**: on a schedule, for example yearly.
- **One-time**: for a single project or decision.
- **Continuous**: ongoing, often supported by automated monitoring.

### Qualitative and quantitative analysis

**Qualitative** analysis uses ratings such as low, medium and high for likelihood and impact, often in a heat map. It is fast and works when numbers are not available.

**Quantitative** analysis uses money and frequency:

- **Asset value (AV)**: what the asset is worth, including the cost of downtime.
- **Exposure factor (EF)**: the share of the asset's value lost in one event, as a percentage.
- **Single loss expectancy (SLE)** = AV x EF. The loss from one event.
- **Annualized rate of occurrence (ARO)**: how often the event is expected per year. Once in ten years is 0.1.
- **Annualized loss expectancy (ALE)** = SLE x ARO. The expected loss per year.

**Likelihood** or **probability** and **impact** are the two axes in both methods.

### The risk register

A **risk register** lists each risk with an ID, description, owner, likelihood, impact, score, treatment, status and review date. **Key risk indicators (KRIs)** are metrics that warn when a risk is growing, such as the number of unpatched critical servers. **Risk owners** are business leaders accountable for the risk, not IT staff by default. **Risk thresholds** say at what score a risk must be escalated.

### Appetite and tolerance

- **Risk appetite**: how much risk the organization is willing to pursue to meet its goals. It can be **expansionary** (willing to take more risk for growth), **conservative** (avoid risk) or **neutral**.
- **Risk tolerance**: the acceptable variation around that appetite for a specific risk or objective.

### Treatment strategies

| Strategy | Meaning | Example |
|---|---|---|
| Mitigate | Reduce likelihood or impact with controls | Move servers to a higher floor, add flood sensors |
| Transfer | Shift the financial impact to another party | Cyber or property insurance, outsourcing with contract terms |
| Accept | Live with the risk, knowingly | Owner signs that the risk is within appetite |
| Avoid | Stop the activity that creates the risk | Stop storing card data at all |

**Exceptions** and **exemptions** are formal acceptance of a gap against a policy, time-limited and approved by the right authority. **Residual risk** is what remains after treatment. **Inherent risk** is the risk before any controls.

### Business impact analysis

A **business impact analysis (BIA)** identifies critical business functions and what happens over time if they stop. It produces recovery targets: **RTO**, **RPO**, and supports reliability figures such as **MTTR** and **MTBF**. The BIA feeds risk analysis with the cost of downtime.

## How it works in practice

The risk manager gathers figures for the flood scenario.

```text
Asset: prescription system (servers, storage, network in basement room)
AV  = hardware 120,000 + 3 days of outage cost (BIA: 60,000/day) = 300,000 USD
EF  = 70% (water damage to most equipment, plus downtime)
SLE = AV x EF = 300,000 x 0.70 = 210,000 USD
ARO = basement flooded twice in 5 years; water reached the server room 0 times;
      engineering estimate for the room: once in 10 years -> 0.1
ALE = SLE x ARO = 210,000 x 0.1 = 21,000 USD per year

Option A: move to cloud, one-time 180,000 + 30,000/yr more than today
Option B: relocate server room to 2nd floor, 45,000 one-time; ARO -> 0.01
          new ALE = 210,000 x 0.01 = 2,100 USD/yr
```

### Reading the numbers

Over five years, the expected flood loss without action is about 105,000 USD (21,000 x 5). Option A costs far more than that on flood risk alone, though it may have other benefits. Option B costs 45,000 and cuts the expected loss to about 10,500 over five years. On flood risk, Option B is the better treatment. The board can still choose Option A for other reasons, such as scaling or staff time, but now the decision is informed.

### The register entry

```text
ID: R-017   Owner: COO   Category: Environmental
Risk: Flood damage to prescription system in basement server room
Inherent: Likelihood Medium, Impact High -> score 12/25
Treatment: Mitigate (relocate to 2nd floor, flood sensors) by Q2
Residual: Likelihood Low, Impact High -> score 5/25 (within appetite)
KRI: water sensor alerts per quarter; days since last DR test
Review: every 6 months
```

## Common pitfalls

- **Mixing up SLE and ALE.** SLE is one event. ALE is per year, so multiply by ARO.
- **Writing ARO as a count over several years.** Convert it to events per year.
- **Making IT the owner of every risk.** Business owners accept and fund treatment.
- **Accepting risk without a signature or review date.** Acceptance must be explicit and revisited.
- **Treating insurance as mitigation.** Insurance transfers financial impact. The event still happens.
- **Ignoring residual risk.** Controls reduce risk, they rarely remove it.

## Exam focus

- Calculate SLE, ALE and ARO from a scenario.
- Compare qualitative and quantitative analysis.
- Describe a risk register, KRIs, risk owners and thresholds.
- Choose a treatment: mitigate, transfer, accept or avoid, and recognize exceptions.
- Explain risk appetite and tolerance, and how a BIA feeds RTO and RPO.

## Summary

- Risk management identifies, assesses, records, treats and monitors risks.
- SLE = AV x EF. ALE = SLE x ARO.
- The register gives each risk an owner, a score, a treatment and a review date.
- Appetite is how much risk the organization pursues. Tolerance is the acceptable variation.
- Mitigate, transfer, accept or avoid, then track residual risk.
- The BIA supplies downtime costs and recovery targets.
