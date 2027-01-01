---
id: crisc-l-2B1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-2B1]
title: "Risk assessment concepts and the standards behind them"
summary: "Defines risk assessment, separates it from related activities, and shows how assessment methods, criteria, and reporting fit together across an organization."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect:
      - "risk assessment concepts and standards"
      - "conduct a risk assessment by analyzing information system risk scenarios and events to generate a risk score/rating"
  - url: https://csrc.nist.gov/glossary/term/risk_assessment
    title: "NIST Glossary: risk assessment"
    checked: 2027-01-01
    expect:
      - "a systematic examination of risk using disciplined processes, methods, and tools"
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments"
    checked: 2027-01-01
    expect:
      - "guidance for conducting risk assessments"
      - "risk assessments, carried out at all three tiers in the risk management hierarchy"
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "disciplined, structured, and flexible process for managing security and privacy risk"
      - "categorization; control selection, implementation, and assessment; system and common control authorizations; and continuous monitoring"
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "NIST SP 800-39, Managing Information Security Risk"
    checked: 2027-01-01
    expect:
      - "integrated, organization-wide program for managing information security risk"
  - url: https://www.isaca.org/resources/it-risk
    title: "ISACA IT Risk"
    checked: 2027-01-01
    expect:
      - "the risk it framework fills the gap between generic risk management concepts and detailed it risk management"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Solstice Bank's three risk scores

Solstice Bank's board risk committee receives three documents about the new online lending platform. Internal audit rates the platform risk as medium, a vendor questionnaire returns a high score, and the security team's technical review rates it low because most controls are configured. The committee asks which number is correct. The CRO finds that the three teams used different likelihood definitions, impact scales, and assumptions about scope.

:::

## What risk assessment is, and what it is not

NIST's glossary calls risk assessment a systematic look at risk that relies on disciplined processes, methods, and tools. The definition is deliberately broad about method and narrow about purpose. An assessment exists to give decision makers a structured view of risk so they can prioritize and choose a response.

It is not an audit, a scan, or a compliance checklist. An audit gives an independent opinion on control design and operation, a scanner reports technical findings, and a compliance review asks whether a requirement is met. Each can feed an assessment, and none replaces the judgment about likelihood, impact, and business consequence.

The distinction matters when the committee asks which number is correct. The numbers usually answer different questions, and an assessment has to state its scope, method, scales, and evidence before the number means anything.

## The three tiers of assessment

NIST SP 800-30 puts risk assessments at every one of the three levels in the risk management hierarchy. The tiers are not a reporting line. They are levels of analysis, and each level answers a different question.

| Tier | Core question | Typical owner | Output |
|---|---|---|---|
| Organization | How does the portfolio of risk compare with strategy and appetite? | Board, chief risk officer, risk function | Risk profile, aggregate view, appetite decisions |
| Mission or business process | Which processes depend on which systems, and what happens if they fail? | Business process owner | Process risk assessment, impact and dependency view |
| Information system | How could this system be compromised, and what controls reduce the risk? | System owner, security team | System risk assessment, control recommendations, authorization input |

A system assessment that never reaches the business process tier describes technical weaknesses without a business consequence. A process assessment that never reaches the system tier describes a dependency without a control decision. NIST SP 800-30 frames the output as information senior leaders can use to choose what to do about the risks they have identified.

## Qualitative, quantitative, and semi-quantitative methods

Three families of method dominate practice. Each has a place.

| Method | Inputs | Output | Strength | Limit |
|---|---|---|---|---|
| Qualitative | Defined scales such as low, medium, high | Rating and rationale | Fast, usable when data is thin, easy to explain | Hard to compare across teams unless scales are defined |
| Quantitative | Frequency estimates, loss ranges, probability models | Expected loss or probability distribution | Supports cost-benefit and tolerance comparison | Depends on assumptions and data quality |
| Semi-quantitative | Numbered scales that combine likelihood and impact | Score from a matrix or formula | Balances speed and comparability | Can look precise while resting on subjective labels |

The method should fit the decision. A choice between two control investments benefits from a quantitative view of expected loss. A first pass over 40 vendor risks may only support a qualitative rating. A semi-quantitative matrix is often used for the middle ground, provided the scale definitions are written down and applied consistently.

Mixing methods is acceptable. Comparing their outputs without conversion is not. A qualitative "high" from one team and a quantitative expected loss from another describe different things. The report should say which method produced each number and what the number supports.

## A worked comparison: one scenario, three methods

Solstice Bank's online lending platform has one scenario: an attacker uses a compromised partner integration key to approve fraudulent loans before the daily reconciliation. The three teams could assess it in three ways.

The qualitative team rates likelihood and impact as high because the key is shared and fraud losses trigger regulatory reporting.

The quantitative team estimates a 20 percent chance per year of a successful attempt, an average loss of 4 million per event, and an annualized loss of 800,000. The estimate rests on assumptions about attempt frequency and loss size. The team writes those assumptions down.

The semi-quantitative team uses a five point likelihood scale and a five point impact scale, multiplies the scores, and gets 20 out of 25. The result is placed in the top band of the matrix.

All three methods lead to the same priority: treat the risk before launch. They lead to different conversations. The qualitative view is easy for the business owner to challenge. The quantitative view supports a comparison with the cost of a second approver and a dedicated integration key. The semi-quantitative view gives a consistent ranking across the portfolio.

## What standards and frameworks contribute

NIST SP 800-30 gives guidance on how to conduct risk assessments. NIST SP 800-37 sets out the Risk Management Framework, a repeatable yet adaptable process with a clear structure for handling security and privacy risk. Its steps run from categorizing systems through choosing, applying, and assessing controls, authorizing systems and shared controls, to ongoing monitoring. NIST SP 800-39 treats the work as one program that spans the whole organization and governs information security risk.

These documents do not produce a score. They give a vocabulary, a sequence, and expectations about roles; the method still has to be calibrated locally. A framework tells you to categorize a system and select controls, not whether the likelihood of a fraud scenario is 10 or 30 percent.

Frameworks differ in emphasis. The NIST Risk Management Framework is tied to authorization and continuous monitoring. ISACA's Risk IT framework bridges the space between broad risk management ideas and the specifics of IT risk management. What matters is that the mapping between frameworks is documented so a control selected in one can be traced to an objective in another.

## Concepts that trip up experienced teams

Likelihood, probability, and frequency are often used as if they were the same. Probability is a number between zero and one for a defined period. Frequency is a count over time, such as events per year. A likelihood scale is a label that stands for one of those. Write down which one the scale uses.

Impact is the effect on the business process or objective. Consequence can include second order effects such as regulatory action or reputational loss. Keep the impact definition tied to the organization's own thresholds.

Risk criteria are the rules used to judge significance: appetite, tolerance, and the scales themselves. Risk evaluation compares the estimated risk with those criteria. Without them, the assessment produces a number with no meaning.

Confidence and uncertainty belong in the report. An estimate from four years of internal data and one from a vendor's opinion should not look equally solid. State the evidence, data age, and range.

## Common mistakes in assessment programs

The first mistake is using one method for every decision. The second is letting the method drive scope: a team scans what it can and calls it an assessment. The third is reporting a score without the rationale, making it impossible to challenge or update. The fourth is treating the assessment as a one-time project rather than a process that repeats when the system, threat, or process changes.

A short method statement addresses all four: scope, tiers covered, scales, evidence sources, aggregation rule, and review trigger. A reader who disagrees can point to the assumption that caused the disagreement.

:::warning A score without criteria

A rating of "medium" is not a decision until the organization has defined what medium means and what it requires. Does medium mean monitor, treat within 90 days, or accept with owner approval? Without criteria, the committee will debate the label instead of the response. Publish the scales and the action bands before the next assessment cycle.

:::

:::exam-lens Fitting assessment methods to the decision at hand

Risk assessment is not audit, scanning, or compliance, and this objective also separates assessment from analysis and evaluation. A scenario may show two teams producing different ratings, a system assessment that ignores the business process, or a framework used as if it were a scoring method. The choice is to pick a method that fits the decision, define scales and criteria, cover the right tier, and report the evidence and uncertainty. Common confusions include treating a framework as a score, comparing qualitative and quantitative outputs directly, and assuming that one tier is enough for every question.

:::

## Back to Solstice's committee

The CRO does not pick one of the three numbers. She asks each team for its scope, scales, and evidence, then has the risk function map the results into one assessment with a stated method. The technical review becomes system tier input, the vendor questionnaire becomes third-party evidence, and internal audit keeps its opinion separate.

The committee receives one rating with a rationale, a range, and the decision it supports: approve the launch with a second approver for loan approvals and a dedicated integration key. The three numbers remain as evidence, no longer competing answers.
