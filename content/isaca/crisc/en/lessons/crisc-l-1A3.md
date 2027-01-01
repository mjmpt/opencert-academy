---
id: crisc-l-1A3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1A3]
title: "Risk culture and the ethics that make reporting work"
summary: "Connects risk culture and professional ethics to everyday risk decisions, including how bad news travels, how findings are disclosed, and how confidentiality limits sharing."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["organizational culture and ethics"]
  - url: https://www.isaca.org/code-of-professional-ethics
    title: "Code of Professional Ethics (ISACA)"
    checked: 2027-01-01
    expect:
      - "perform their duties with objectivity, due diligence and professional care"
      - "disclosure of all significant facts known to them"
      - "maintain the privacy and confidentiality of information obtained in the course of their activities unless disclosure is required by legal authority"
      - "such information shall not be used for personal benefit or released to inappropriate parties"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk culture an organization's shared values and beliefs that govern attitudes toward risk-taking"
  - url: https://www.isaca.org/resources/cobit
    title: "COBIT (ISACA)"
    checked: 2027-01-01
    expect:
      - "align governance objectives with business priorities"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Corvus Payroll's late finding

A payroll analyst at Corvus Payroll discovers that two production changes were deployed without the required approval during a holiday freeze. Nothing failed, and the changes are working. The analyst mentions it to her manager, who says the approval was probably verbal and that raising it now would embarrass the platform lead during a promotion cycle. The analyst is also the person who signs the quarterly control attestation. She has three days before the attestation is due. The chief risk officer hears about the conversation from an anonymous note and asks what the organization's culture is telling it.

:::

## Culture is what people do with bad news

Every organization says it wants open reporting. The test is what happens to the person who reports. The ISACA glossary defines risk culture as an organization's shared values and beliefs that govern attitudes toward risk-taking. Those values show up in small decisions: whether a near-miss is treated as useful information or as a confession, whether an exception request is answered with a process or a lecture, and whether the person who raises a concern is invited back to the next review.

Culture is not a poster. It is the predictable response a colleague can expect when they bring a problem forward. If that response is punishment or delay, people stop bringing problems, and the risk register fills with issues that are already too late to treat.

## The ethics code in operational terms

The ISACA Code of Professional Ethics is short. Its obligations translate directly into daily risk work.

| Obligation | What it looks like in a risk or control role |
|---|---|
| Perform duties with objectivity, due diligence, and professional care | Test the control you were assigned, not the one that is easiest to sample; document your basis |
| Disclose all significant facts known to you | State the failed approval even when the change succeeded and nobody was harmed |
| Inform appropriate parties of the results of work performed | Send the finding to the owner and the governance body, not only to a friendly manager |
| Maintain privacy and confidentiality unless disclosure is required by legal authority | Keep findings in approved repositories; share only with people who need them |
| Do not use information for personal benefit or release it to inappropriate parties | Do not trade findings for favors or share them with vendors competing for work |

The second row is where most culture failures start. A significant fact is significant because it could change someone's decision, not because it already caused damage.

## A worked example: the analyst who found the missing approvals

Return to Corvus. The analyst has three plausible paths. Read each one for its consequence.

1. Sign the attestation and note the changes in a personal file. The immediate conflict disappears. If the changes are later linked to an incident, the attestation becomes false and the analyst's note looks like concealment.
2. Raise the issue in the attestation and name the two changes, their dates, and the missing approvals. The platform lead is annoyed. The control owner investigates, the approval gap is confirmed, and the organization learns that a holiday freeze bypass is possible.
3. Ask the manager to handle it informally and delay the attestation. The issue moves off the analyst's desk but stays inside a conversation with no record. If the manager leaves, the issue leaves with them.

Path two is the one the code points to. It is also the one that produces a fix: a pre-approval check that blocks deployments during a freeze. The discomfort of path two is real and short. The cost of path one appears later and is larger.

## Incentives that quietly reward silence

Culture is shaped more by what gets rewarded than by what gets written down. Watch for these patterns.

- The team that reports no findings is praised as mature. The team that reports many is asked why it cannot control its area.
- Attestations are tracked for completion but not for accuracy. A fast signature looks better than a careful question.
- Exception requests take longer than a quiet workaround. People learn to route around the process.
- Leaders thank people for good news in public and discuss bad news in private.

None of these patterns is written in a policy. All of them teach staff what the organization really values. A risk leader can measure them by asking two questions in every review: how many concerns were raised since the last meeting, and what happened to the person who raised the last one.

## Confidentiality, disclosure, and legal authority

Ethics also limits what you may share. The code protects information obtained in the course of your activities and permits disclosure when legal authority requires it. That creates a practical boundary for risk practitioners.

You share findings with the risk owner, the control owner, the governance body, and others who need the information to act. You do not share them with a vendor who wants to sell a fix, a colleague who asks out of curiosity, or a chat group. When a regulator, court, or law enforcement request arrives, route it to legal counsel and provide what the law requires through the approved channel. Do not decide on your own that a request is informal.

The same rule covers your own benefit. A finding about a weak vendor review process is not a negotiating tip for a friend's consultancy. Using it that way breaches the code even if no document leaves the building.

## Building a culture you can observe

You cannot change culture with a memo, but you can make the behaviors visible.

- Publish near-misses alongside incidents, with the fix that followed.
- Ask risk owners to record the decision they made, not only the score they assigned.
- Include a question in every audit committee report about concerns raised and how they were handled.
- Thank the person who escalated a problem in the minutes, without naming them if they prefer.
- Give control owners a fast, documented exception route so that a policy gap does not become a silent workaround.

COBIT connects this to governance: governance objectives align with business priorities, and the governance system has to fit the organization's unique goals, risks, and needs. A culture that punishes bad news cannot deliver that alignment, because the people closest to the risk stop telling leadership what is happening.

:::predict A team lead tells a risk analyst that a failed control test will look bad in the quarterly scorecard, and asks for the finding to be softened to an observation. The control did fail. What should the analyst do?

Keep the finding accurate and take the scorecard conversation to the governance process. The analyst can explain the context, the planned fix, and the effect on the metric, and can ask whether the metric is measuring the right thing. What the analyst cannot do is change the finding to protect a score. The code requires disclosure of significant facts and objectivity in the work. A softened finding also removes the signal the scorecard exists to send.

:::

:::exam-lens Separating professional duty from pressure and loyalty

Culture and ethics shape how a risk program behaves, and this objective turns on separating professional obligations from personal loyalty, organizational pressure, and confidentiality. A scenario may describe a manager asking for a finding to be changed, a colleague sharing confidential data, or a leader punishing bad news. The path to take follows the code: report significant facts to the appropriate parties, keep the work objective, protect information, and use the governance route for disagreements. Common confusions include treating a verbal approval as evidence, treating loyalty to a manager as a reason to delay disclosure, and assuming that confidentiality prevents reporting to a regulator when the law requires it. Confidentiality governs who receives information, not whether a legal obligation is met.

:::

## Back to Corvus

The analyst files the attestation with the two changes named and the missing approvals stated. The control owner confirms the gap within a day. The platform lead is not disciplined; the freeze process gains a blocking check, and the promotion proceeds. At the next audit committee, the chief risk officer reports the near-miss and the fix together.

The anonymous note is never traced, and nobody asks for it to be. The useful outcome is not the identity of the person who raised the concern. It is that the next person with a similar concern saw what happened and can predict the response. That prediction is culture, and it is the part of the risk program that no tool can install.
