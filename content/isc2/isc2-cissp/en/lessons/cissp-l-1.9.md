---
id: cissp-l-1.9
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.9]
lang: en
title: "Risk management: identification, assessment, response, controls and monitoring"
summary: "Qualitative and quantitative risk analysis, ALE, risk responses, control types and maturity, and the risk frameworks the exam expects."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-23
    expect: ["risk assessment"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework (NIST)"
    checked: 2026-11-23
    expect: ["risk management framework"]
  - url: https://csrc.nist.gov/glossary/term/residual_risk
    title: "Residual risk, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["residual risk"]
  - url: https://csrc.nist.gov/glossary/term/risk_register
    title: "Risk register, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["risk register"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional energy supplier is about to move its customer billing platform to a cloud provider. The project sponsor wants a go-live date, the CFO wants to know the financial exposure, the compliance team worries about personal data and the operations lead worries about outages. The board risk committee asks the security manager for a one-page view: what could go wrong, how bad and how likely, what the options are, what each costs and what risk will remain. The manager must run a structured risk process rather than hand over a list of fears.
:::

## What you need to know

### Core vocabulary

| Term | Meaning |
|---|---|
| Asset | Anything of value: data, systems, people, reputation |
| Threat | A potential cause of harm, such as a criminal group, a flood or an error |
| Vulnerability | A weakness that a threat can exploit |
| Likelihood | How probable it is that a threat will exploit a vulnerability |
| Impact | The size of the harm if it happens |
| Risk | Likelihood combined with impact for a given asset and threat |
| Control (countermeasure, safeguard) | A measure that reduces risk |
| Inherent risk | Risk before controls |
| Residual risk | Risk that remains after controls |
| Risk appetite | The amount and type of risk leadership is willing to pursue |
| Risk tolerance | The acceptable variation around the appetite for a specific objective |
| Exposure | Being subject to a loss from a threat |

Risk never reaches zero. The goal is to reduce it to a level leadership has accepted.

### The risk management process

NIST SP 800-37 and SP 800-30 describe a lifecycle that matches ISO 31000 in shape.

1. **Frame**: define scope, context, appetite, assumptions and methods.
2. **Identify**: list assets, threats and vulnerabilities.
3. **Assess (analyze and evaluate)**: estimate likelihood and impact, rank risks.
4. **Respond (treat)**: choose a response for each risk.
5. **Monitor and review**: track changes, control performance and new risks.

The process repeats. New threats, systems and business plans change the picture.

### Assessment methods

- **Qualitative**: rate likelihood and impact as low, medium and high, or on a 1 to 5 scale, and plot on a matrix. Quick and easy to communicate. Subjective.
- **Quantitative**: assign money values and probabilities, then calculate expected loss. More precise when data exists. Needs good inputs.
- **Semi-quantitative**: numeric scores with defined ranges.

Common quantitative terms:

| Term | Formula or meaning |
|---|---|
| Asset value (AV) | Value of the asset |
| Exposure factor (EF) | Percent of the asset lost in one event |
| Single loss expectancy (SLE) | AV x EF |
| Annualized rate of occurrence (ARO) | Expected number of events per year |
| Annualized loss expectancy (ALE) | SLE x ARO |
| Cost-benefit rule | A control is justified if ALE before minus ALE after minus annual control cost is positive |

### Risk responses

| Response | Idea | Example |
|---|---|---|
| Mitigate (reduce) | Apply controls to lower likelihood or impact | Add MFA, patch, segment |
| Transfer (share) | Move the financial impact to another party | Cyber insurance, contract clauses, outsourcing with liability |
| Avoid | Stop the activity that creates the risk | Cancel a project, do not store card data |
| Accept | Knowingly live with the risk within appetite | Documented acceptance by the risk owner |
| Reject or ignore | Pretend the risk does not exist | Not an acceptable response |

Transfer moves financial impact but not accountability or legal duty. Insurance does not remove the duty to protect personal data.

### Control types and functions

Types by nature: administrative (policy, training), technical (encryption, firewalls) and physical (locks, fences). Functions by purpose: preventive, detective, corrective, recovery, deterrent and compensating. A compensating control substitutes for a control that cannot be applied, such as added monitoring for a legacy system.

### Selecting controls

Consider effectiveness, cost, impact on operations and users, ease of maintenance, compatibility with existing controls and regulatory needs. Review that the control closes the identified gap rather than just ticking a checklist. Test controls after implementation, and track the resulting residual risk.

### Governance of risk

A **risk register** records each risk, owner, rating, response, due dates and status. **Risk owners** are business managers who accept or fund treatments. Senior management approves residual risk above agreed thresholds. **Key risk indicators** give early warning when a risk is rising. Risk reporting goes to a committee on a schedule.

### Frameworks

NIST SP 800-37 (Risk Management Framework), SP 800-30 (assessment guide), ISO/IEC 27005, ISO 31000, FAIR for quantitative analysis and OCTAVE for organization-led assessments all help structure the work. Using any of them consistently matters more than the choice.

## How it works in practice

### Assessing the billing migration

1. Frame: scope is the billing platform and its data. Appetite statement: no loss of more than four hours of billing and no unauthorized disclosure of customer personal data.
2. Identify: assets are the customer database (800,000 records) and billing service. Threats include provider outage, misconfiguration and credential theft. Vulnerabilities include weak identity setup and no tested exit plan.
3. Assess one scenario quantitatively.

```
Scenario:         Misconfigured storage exposes customer data
Asset value:      Customer database, estimated total breach cost 6,000,000
Exposure factor:  0.25 (partial exposure, based on scope of storage)
SLE = 6,000,000 x 0.25 = 1,500,000
ARO = 0.2 (one event every five years without added controls)
ALE = 1,500,000 x 0.2 = 300,000 per year

Control: automated configuration scanning, policy-as-code, access review
Annual cost: 60,000
New ARO = 0.04
New ALE = 1,500,000 x 0.04 = 60,000
Annual benefit = 300,000 - 60,000 = 240,000
Net value = 240,000 - 60,000 = 180,000 (control is justified)
```

The numbers are examples. In real work the inputs come from data, loss history and expert judgement, and you state the uncertainty.

4. Respond: mitigate the misconfiguration risk, transfer part of outage loss through contract credits and insurance, avoid storing payment card data by using a tokenization service, and accept a small residual risk of short degraded performance.
5. Monitor: the risk register tracks owners and deadlines, and a key risk indicator counts publicly reachable storage objects each week.

### A one-page summary for the board

| Risk | Rating before | Response | Rating after | Owner | Decision |
|---|---|---|---|---|---|
| Customer data exposure | High | Mitigate and transfer | Medium | CIO | Approved |
| Provider outage over 4 h | High | Mitigate (multi-zone), transfer (SLA credits) | Medium | COO | Approved |
| Exit difficulty | Medium | Mitigate (export tested yearly) | Low | CFO | Approved |
| Latency for rural users | Low | Accept | Low | COO | Accepted |

### Documenting a migration decision

The risk register entry names the billing service, outage scenario, affected customers and operational consequence. The assessment separates inherent exposure from residual exposure after rollback testing, recovery staffing and monitoring. Evidence includes test results, service dependencies and the person responsible for each treatment. If residual risk exceeds the approved tolerance, the release decision waits for further treatment or a formal decision by the authorized risk owner. A project schedule is not evidence that the risk is acceptable.

:::predict The billing migration has a high outage impact, but a tested rollback and a staffed recovery plan reduce the likelihood of prolonged disruption. What belongs in the risk decision?
Record the outage scenario, its inherent risk, the controls and evidence, then reassess residual risk. Compare that residual risk with approved tolerance and assign an accountable owner. The project sponsor can propose treatment, but acceptance belongs to the designated risk authority.
:::

:::warning Common pitfalls
- **Confusing threat and risk.** A threat is a source of harm. Risk includes likelihood and impact on a specific asset.
- **Doing math without an asset value.** Ratings must link to business impact.
- **Spending more on the control than the loss it prevents.** Compare ALE reduction to cost.
- **Treating acceptance as inaction.** Acceptance needs a named risk owner and a record.
- **Thinking insurance removes risk.** It moves financial impact only.
- **Assessing once.** Risk changes with technology, suppliers and the threat landscape.
:::

:::exam-lens Exam focus
- Compute SLE, ALE and cost-benefit from a short scenario.
- Choose among mitigate, transfer, avoid and accept, and know who may accept risk.
- Distinguish inherent, residual, appetite and tolerance.
- Identify control types and functions, including compensating controls.
- Follow the cycle of frame, identify, assess, respond and monitor, and know that senior management owns residual risk decisions.
:::

## Summary

- Risk is likelihood and impact on an asset, reduced but never eliminated.
- Use qualitative, quantitative or mixed methods that fit the available data.
- ALE and cost-benefit give a rational basis for control spending.
- Responses are mitigate, transfer, avoid or accept, each with a clear owner.
- Registers, indicators and regular reviews keep the assessment alive.
- Business owners accept residual risk. Security advises.
