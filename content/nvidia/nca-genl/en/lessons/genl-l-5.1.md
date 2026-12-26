---
id: genl-l-5.1
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-5.1]
lang: en
title: "Ethical principles of trustworthy AI"
summary: "Trustworthiness describes the system in use, not the model alone. Fairness, transparency, privacy, safety, and accountability each need produced evidence. Principles trade off, and professional work records the balance and its owner. Accountability requires a named owner with a working review and override path. Associates contribute documentation, disaggregated measurement, and early escalation."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["ai risk management framework"]
  - url: https://www.nvidia.com/en-us/ai-trust-center/
    title: "AI Trust Center (NVIDIA)"
    checked: 2026-12-10
    expect: ["responsible ai", "ai trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A hospital pilot summarises discharge notes for clinicians, and the review board asks questions the project plan never answered. Who is accountable when a summary drops a medication change? Which patient groups get worse summaries? What may be shown to whom, and who can override the system? The senior engineer asks you to set out the principles that should have framed the design from the start.
:::

## What you need to know

### Trustworthiness belongs to the system in use

A model alone is neither trustworthy nor untrustworthy. Trustworthiness describes the whole system in its setting: the data it learned from, the interface people see, the permissions around it, the monitoring behind it, and the humans who can intervene. The NIST AI Risk Management Framework organises this work into govern, map, measure, and manage functions, which in plain terms means setting accountability, understanding context and risk, testing behaviour, and acting on what tests reveal. That structure explains why a model with strong benchmark scores can still be the wrong choice for a hospital ward. Benchmarks measure a task. Deployment adds people, incentives, time pressure, and consequences. Associate level understanding starts by refusing to separate the model from its setting, because every principle in this lesson applies to the combination.

### The core principles in plain language

Fairness asks whether benefits and errors are distributed acceptably across the people affected, and it must be measured per group rather than assumed from averages. Transparency asks whether affected people and operators can understand, at an appropriate level, what the system did and why, including its known limits. Privacy and security protect personal data and keep the system resistant to misuse, manipulation, and unauthorised access. Safety and reliability ask whether the system behaves predictably under stress, degrades gracefully, and fails in ways people can detect. Human oversight and accountability close the loop: a named person or role owns decisions, can review consequential outputs, and can stop the system. None of these principles is satisfied by a slogan in a slide deck. Each one needs evidence produced during design, testing, and operation, and retained so outsiders can inspect it.

### Principles trade off against each other

Real systems balance principles that pull in different directions, and pretending otherwise produces brittle designs. Transparency can conflict with privacy when explanations quote personal records that should stay hidden. Fairness metrics conflict with each other, because equal error rates and equal outcome rates usually cannot be maximised together on unequal base rates. Safety controls conflict with usability when every output needs approval, staff start rubber stamping, and oversight becomes theatre. Accuracy work conflicts with data minimisation when teams keep ever more records to chase small score gains. The professional response is to name the trade off, quantify what can be quantified, and record who accepted the balance and why. Exam questions on this objective reward answers that recognise trade offs instead of reciting principles as if selecting all of them at maximum strength were possible.

### What an associate contributes

Associates do not set organisational ethics policy, but they shape whether principles survive contact with implementation. Contribute by naming affected people explicitly in design notes, including groups who may not be in the room. Document known limits beside every capability claim, in language a reviewer can test. Add disaggregated checks to evaluations so unfair error patterns surface before users find them. Keep decision logs: data sources chosen, thresholds set, overrides allowed, and incidents handled. Escalate uses where harm is plausible and oversight is thin, especially where outputs affect health, livelihood, rights, or access to services. Frame escalations with evidence, such as measured error differences or missing consent records, so senior staff can decide quickly. Trustworthy AI at associate level is mostly disciplined documentation and early warning. Systems inherit the habits of the people who built them.

### Governance artifacts a reviewer can actually inspect

Principles become real when they leave artifacts behind. A reviewer should be able to find the affected groups named in design documents, the fairness measurements with their sample sizes, the transparency note listing known limits, the privacy records tying datasets to purposes, and the accountability log showing who approved deployment and overrides. Keep artifacts close to the system record rather than scattered across chat threads and personal drives. Date and version them, since a fairness measurement from last year describes a system that may no longer exist. When evidence is missing, record the gap as an open risk with an owner, not as an awkward silence. During reviews, ask for the artifact before accepting the claim. That single habit changes project behaviour faster than any training session, because teams prepare what reviewers request. Trustworthy AI programmes are won in filing cabinets and repositories as much as in model labs.

## How it works in practice

Frame the hospital pilot with the principles. First, map the setting: clinicians as users, patients as affected people who never see the interface, and medication lists as the highest risk content. Second, assign each principle an owner and an evidence artefact: fairness gets group error rates on discharge summaries from multiple wards, transparency gets a limitations note stating that summaries can omit changes, privacy gets access and retention records, safety gets failure tests with malformed and contradictory notes, and accountability gets a named clinical sponsor plus a visible override path. Third, name the sharpest trade off, such as clinician speed against meaningful review, and record the agreed balance. Fourth, set the escalation rule: any group error gap beyond the agreed band pauses expansion until the senior team reviews it. The pilot can still proceed, but it proceeds as a governed system rather than as a fluent demo.

```python
# Risk register sketch: principle, owner, evidence state (illustrative)
risks = [
    {'principle': 'fairness', 'owner': 'evaluation lead', 'evidence': 'group error rates pending'},
    {'principle': 'transparency', 'owner': 'product lead', 'evidence': 'limitations note drafted'},
    {'principle': 'privacy', 'owner': 'security lead', 'evidence': 'access review complete'},
    {'principle': 'accountability', 'owner': 'clinical sponsor', 'evidence': 'override path agreed'},
]
for risk in risks:
    print(risk['principle'], 'owned by', risk['owner'], 'status:', risk['evidence'])
```

### Comparison

| Principle | Question to ask | Evidence that satisfies it |
| --- | --- | --- |
| Fairness | How do errors distribute across affected groups? | Disaggregated metrics on representative evaluation sets |
| Transparency | Can users and operators see limits and reasons? | Limitations documentation and output provenance |
| Privacy and security | Whose data is used, and who can reach it? | Consent and access records, permission tests |
| Safety and reliability | What happens under stress, drift, and failure? | Load and failure tests, monitored service levels |
| Human accountability | Who owns decisions and can stop the system? | Named owner, review path, override and incident logs |

:::warning Common pitfalls
- Judging trustworthiness by benchmark scores: Benchmarks measure a task in isolation. Deployment adds people, permissions, pressure, and consequences.
- Claiming all principles at maximum strength: Principles trade off. Named balances with owners beat slogans that promise everything.
- Fairness by averages: Group harms hide inside healthy averages. Measure errors for the affected groups explicitly.
- Oversight that nobody can exercise: Review paths without time, authority, or information become theatre. Test that overrides really work.
- Evidence kept in chat threads: Undocumented decisions cannot be inspected later. Keep registers, logs, and limitations notes as artefacts.
:::

:::exam-lens Exam focus
- Define fairness, transparency, privacy and security, safety and reliability, and human accountability in plain terms.
- Explain why trustworthiness is a property of the deployed system in context, following govern, map, measure, and manage thinking.
- Recognise trade offs between principles and the need for recorded balances with named owners.
- State associate contributions: affected groups named, limits documented, disaggregated checks, decision logs, evidenced escalation.
:::

### Turn principles into a reviewable decision

A support assistant is proposed for a limited launch. It answers quickly in internal tests, but it sometimes gives a confident answer when its source is missing. The product owner emphasizes availability and speed. The privacy lead asks whether prompts and answers are retained. The service manager asks who is responsible when a user follows incorrect advice. Each concern reflects a different trustworthy AI principle. Availability and usefulness matter, but they do not erase safety, privacy, transparency, or accountability. Record the intended use, affected users, data flows, known limitations, and named decision owners before treating a successful demo as a launch decision.

A competing explanation for a poor answer may be a weak model or an incomplete retrieval index. Evidence should separate them. Compare the answer with the retrieved passages, check whether the source was current and accessible to that user, and inspect whether the interface indicated uncertainty. If retrieval returned no relevant passage, adding more compute may not solve the failure. If the source was relevant but the response misrepresented it, evaluation and generation controls need attention. This distinction prevents a technology change from being mistaken for a governance decision.

Transparency means giving users enough information to understand the system's role and limits. It does not mean exposing hidden system details or overwhelming users with technical descriptions. A practical notice can identify that an answer is machine generated, indicate the source basis where appropriate, and explain how to reach a human. Accountability requires a person or team who can investigate reports, approve changes, and suspend a harmful use. A policy document without an operational owner cannot resolve a user complaint.

Fairness needs measurements tied to the use. If different user groups receive different refusal rates or answer quality, aggregate satisfaction can conceal the problem. Define the groups and measures with appropriate governance, report sample sizes, and avoid drawing strong conclusions from tiny samples. Privacy needs a data inventory, purpose, access rules, retention period, and deletion path. Safety needs failure testing and a route to contain incidents. These are related but distinct evidence areas; a strong result in one does not prove the others.

Principles can conflict in a specific decision. More detailed logs may improve accountability while increasing privacy exposure. A strict refusal policy may reduce unsafe answers while blocking legitimate users. Faster releases may improve service but reduce time for evaluation. Document the options considered, evidence, residual risk, and person who accepted that risk. Associates should surface the conflict early and provide factual evidence. They should not quietly decide a legal or organizational tradeoff outside their authority.

:::predict A launch review finds that the assistant answers from current approved documents, but a user complaint has no named owner or human escalation route. The team suggests adding a longer transparency notice. What is the immediate governance gap, and what should be assigned before launch?
The immediate gap is accountability. Assign a named operational owner with authority to investigate complaints, route them to the relevant team, and pause or correct the service when needed. A transparency notice can help users understand the system, but it does not create responsibility or a working remedy. Record the escalation path and verify that users can reach it before launch approval.
:::

```oca-lab
{
  "id": "nca-genl-5-1-accountability-review-branch",
  "type": "branch",
  "title": "Close an accountability gap",
  "start": "complaint",
  "nodes": {
    "complaint": {
      "prompt": "A launch review finds accurate answers and current sources, but no named owner or human route for complaints. What should be resolved first?",
      "choices": [
        {
          "label": "Expand the transparency notice and leave complaint handling to whichever team sees it first.",
          "verdict": "avoid",
          "outcome": "Users receive information without a reliable remedy",
          "explain": "A longer notice does not establish ownership, authority, or a consistent escalation path. Assign these responsibilities before relying on the notice."
        },
        {
          "label": "Assign an operational owner with authority to investigate, correct, and pause the service, then document a user escalation route.",
          "verdict": "best",
          "outcome": "A working accountability path is defined",
          "explain": "Accuracy and source freshness do not provide responsibility when harm or error is reported. A named owner and usable route make investigation and remedy possible.",
          "next": "verify"
        }
      ]
    },
    "verify": {
      "prompt": "The owner is named. Which check best shows that the accountability path works for users?",
      "choices": [
        {
          "label": "Count the number of governance documents and assume a larger set means complaints will be handled.",
          "verdict": "avoid",
          "outcome": "Document volume is mistaken for operational evidence",
          "explain": "Documents can describe a process without proving that users can reach it or that an owner can act. Test a representative report through the actual route."
        },
        {
          "label": "Confirm that a test complaint reaches the named queue, receives an accountable response, and can trigger correction or suspension.",
          "verdict": "best",
          "outcome": "The route is tested end to end",
          "explain": "The check verifies delivery, ownership, response, and authority to act. A policy statement alone does not demonstrate that a report can be handled."
        }
      ]
    }
  },
  "trademark": "Illustrative trustworthy AI governance exercise. NVIDIA is a trademark of NVIDIA Corporation. OpenCert Academy is not affiliated with or endorsed by NVIDIA."
}
```

## Summary

- Trustworthiness describes the system in use, not the model alone.
- Fairness, transparency, privacy, safety, and accountability each need produced evidence.
- Principles trade off, and professional work records the balance and its owner.
- Accountability requires a named owner with a working review and override path.
- Associates contribute documentation, disaggregated measurement, and early escalation.
