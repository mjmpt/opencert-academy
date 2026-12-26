---
id: cgrc-l-1.1b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-1.1]
lang: en
title: "Risk management principles: identify, analyze, respond and monitor"
summary: "Risk combines likelihood, vulnerability and mission impact. Responses change risk in different ways and carry different costs. Residual risk always needs a named acceptor. Monitoring and triggers keep assessments current. Qualitative and quantitative methods both need stated assumptions."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-12-10
    expect: ["risk assessment"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "SP 800-39, Managing Information Security Risk (NIST)"
    checked: 2026-12-10
    expect: ["managing information security risk"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A logistics company runs route planning software that operations cannot lose during peak season. The risk register lists a server outage as high risk, yet there is no estimate of likelihood, no impact tied to missed deliveries and no chosen response. The operations director wants a new firewall. The finance director wants a cheaper insurance quote. The security manager wants monitoring added to the existing platform. The register needs evidence based analysis first, then a response that fits the business consequence.
:::

## What you need to know

### Risk is a function of threat, vulnerability, impact and likelihood

NIST risk assessments describe risk in terms of adverse impact and likelihood that a threat source exercises a vulnerability within a given period. That simple structure prevents two common errors. A severe vulnerability with no credible threat path may need monitoring rather than urgent spending. A moderate weakness on a system that attackers actively probe may need immediate action. CGRC candidates should always ask for both sides of the equation and for the consequence that matters to the mission, not only technical severity scores.

Risk analysis can be qualitative, quantitative or a mix of both. Qualitative scales such as low, medium and high are fast and communicable, but they hide disagreement about what the words mean. Quantitative estimates support cost decisions, yet they can create false precision when data is thin. The exam rewards matching the method to the decision: use defined criteria, state assumptions and show how uncertainty affects the recommendation. A number without a source is decoration, not analysis.

### Four responses and what each one costs

Risk responses are commonly summarized as accept, mitigate, transfer and avoid. Mitigation reduces likelihood or impact through controls. Acceptance keeps the risk inside appetite with a documented decision. Transfer shares financial consequence through insurance or contract terms, while accountability for mission impact usually stays. Avoidance removes the activity or exposure that creates the risk. Each response has a cost beyond money: acceptance consumes risk capacity, transfer requires contract management and avoidance may remove a business capability altogether.

Choosing a response is a governance act, not a shopping list. A team may recommend mitigation, but the risk owner accepts the residual risk that remains. That is why risk response plans name owners, dates and residual levels for approval. In exam scenarios, watch for answers that implement a control but never state the remaining risk or who accepts it. Implementation without a response decision leaves the organization exposed to silent acceptance, which auditors treat as a finding.

### Monitoring keeps the analysis honest

Risk registers go stale quickly. Threats change, systems change and business impact changes with seasons and contracts. Continuous monitoring, periodic reassessment and control assessment results feed updates into the register. NIST SP 800-37 links authorization decisions to ongoing monitoring, and SP 800-39 places risk management across organizational levels. For CGRC work, monitoring converts a one time assessment into a managed lifecycle with triggers for review.

A useful trigger list includes new threat intelligence, control failures, major changes, incidents, expiring exceptions and changes in data classification. Each trigger should map to an action: reassess, retest, update the plan or escalate. If your register has no review date and no trigger, it is a snapshot from the day it was written. Auditors and exam questions both treat stale risk information as weak governance, even when the original analysis was sound.

### From a risk score to a risk decision

A risk register entry that says only high risk and server outage gives a decision maker nothing to approve. The rewrite in this lesson adds the missing elements: which threat exploits which weakness, how likely that path is in peak season, and what missed deliveries and penalties follow. Two risks with the same score can need opposite responses. One may justify a control purchase, the other may justify accepting the exposure with monitoring because the mitigation costs more than the harm it prevents.

Uncertainty belongs in the statement, not in a footnote nobody reads. If likelihood comes from vendor claims rather than incident history, say so and name the review date when better data arrives. Finance and operations often disagree about scores because each side fills gaps with its own assumptions. Making assumptions explicit turns a scoring argument into a decision about evidence. The exam rewards that move: state the basis, then choose the response that basis supports.

Monitoring closes the loop that analysis opens. Route planning risk changes with seasonal volume, new carrier contracts and driver availability. A response approved in a quiet month can become wrong in peak season without any control failing. Review triggers tied to volume, change and test results keep the original decision honest. When a trigger fires, the owner revisits the response instead of defending the old score.

Objective 1.1 decision pattern: name the accountable role first, then the risk appetite or tolerance in measurable terms. Exam options that route other outcomes upward but never name an owner, or that let a delivery team approve the harm it creates, fail at the first sorting step. In scenario answers, state who recommends, who decides and who implements as separate lines, with conditions and a review trigger on every acceptance. That one habit answers a large share of governance stems.

## How it works in practice

Turn the vague high risk into a decision ready risk statement for route planning.

1. Write the risk statement with asset, threat, vulnerability, impact and likelihood.
2. Score impact using missed deliveries and contractual penalties, not server downtime alone.
3. Compare mitigation, acceptance with monitoring and transfer options on cost and residual risk.
4. Ask the operations risk owner to approve the response and residual level.
5. Set review triggers for peak season, major changes and failed control tests.

```text
RISK STATEMENT (worked example)
Asset: Route planning service and dispatch database
Threat: Ransomware affiliate enters through exposed remote access
Vulnerability: No phishing resistant MFA on administrative path
Impact: 3 days of manual dispatch, penalty clauses triggered
Likelihood: Medium, based on sector reporting and probe logs
Response: Mitigate with MFA and segmentation, accept residual medium
Owner: Operations director with system owner
Review trigger: Failed MFA test, new remote access path, peak season start
```

Work the logistics register in that order. First rewrite the outage line as a full statement with asset, threat, weakness, likelihood and mission impact in deliveries and penalties. Then price the three paths on the table: mitigate with the monitoring the security manager proposed, transfer part of the financial consequence, or accept with a named owner and a peak season review. The firewall question becomes answerable only after those numbers exist, which is exactly the sequence the exam is testing.

### Comparison

| Response | Effect on risk | Typical exam trap |
| --- | --- | --- |
| Accept | Risk stays inside appetite | Acceptance without owner or expiry |
| Mitigate | Likelihood or impact falls | Control bought with no residual stated |
| Transfer | Financial consequence shared | Assuming accountability moved to vendor |
| Avoid | Exposure removed | Ignoring loss of business capability |

Notice how the table separates effect on risk from ownership of risk. Transfer changes who pays, acceptance keeps risk inside appetite, and mitigation reduces likelihood or impact. A stem that praises insurance after a breach is testing whether you confuse payment with prevention. Keep the owner line intact in every option you recommend, and state residual risk in deliveries or money so the approver sees the business consequence.

:::warning Common pitfalls
- Scoring technical severity without mission impact. A down system matters because deliveries, care or payments stop.
- Presenting a control purchase as the risk response. State residual risk and who accepts it.
- Using transfer to dodge ownership. Insurance pays money; it does not run your operation.
- Letting the register age without review triggers. Stale analysis misleads later decisions.
- Hiding uncertainty behind a single score. Show assumptions and data sources.
:::

:::exam-lens Exam focus
- Build risk statements from threat, vulnerability, likelihood and impact before recommending a response.
- Match accept, mitigate, transfer and avoid to residual risk and ownership.
- Escalate acceptance decisions that exceed delegated authority.
- Tie monitoring results and change events back into the risk register.
:::

## Summary

- Risk combines likelihood, vulnerability and mission impact.
- Responses change risk in different ways and carry different costs.
- Residual risk always needs a named acceptor.
- Monitoring and triggers keep assessments current.
- Qualitative and quantitative methods both need stated assumptions.

:::predict The route service has an outage risk with a documented likelihood range, missed-delivery impact, and an expiring mitigation estimate. Which next step produces a defensible risk response?
Compare response options against the documented likelihood, mission impact, cost and residual risk, then assign an authorized owner to select and monitor the response.
:::

```oca-lab
{
  "id": "cgrc-risk-route-response",
  "title": "Route outage risk response",
  "type": "branch",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A route outage could halt dispatch during peak season. Operations documented the expected disruption and likelihood. How should the risk owner evaluate responses?",
      "choices": [
        {
          "label": "Compare mitigation, transfer and acceptance against cost, mission impact and residual risk.",
          "verdict": "best",
          "next": "govern",
          "outcome": "The owner can compare the cost and remaining exposure of each option.",
          "explain": "This preserves the analysis and makes the response accountable."
        },
        {
          "label": "Choose a control before clarifying impact, likelihood or owner.",
          "verdict": "avoid",
          "outcome": "The selected control has no demonstrated effect on the outage risk.",
          "explain": "This spends resources without showing how the measure changes risk."
        }
      ]
    },
    "govern": {
      "prompt": "Dispatch chooses a backup route. What would let the owner revisit that choice if peak volume doubles?",
      "choices": [
        {
          "label": "Archive the register after approving a one-time response.",
          "verdict": "avoid",
          "outcome": "The register will miss a change in dispatch exposure.",
          "explain": "An unmonitored decision cannot show whether residual risk changed."
        },
        {
          "label": "Assign an owner, monitoring indicator, review date and change trigger.",
          "verdict": "best",
          "outcome": "A volume change can trigger a review before the next peak.",
          "explain": "The response remains current when operating conditions shift."
        }
      ]
    }
  }
}
```
