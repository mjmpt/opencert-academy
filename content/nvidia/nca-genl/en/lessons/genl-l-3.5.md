---
id: genl-l-3.5
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.5]
lang: en
title: "Human data collection and RLHF participation"
summary: "RLHF converts human judgement into model behaviour, so collection ethics shape model quality. Consent, purpose limitation, minimisation, and retention govern all human data. Rater welfare and fair pay are operational requirements, not decoration. Double rating, agreement metrics, and adjudication make labels measurable. Supervised participation means auditing vendors against written duties before purchase."
origin: ai-draft
sources:
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["ai risk management framework"]
  - url: https://owasp.org/www-project-top-10-for-large-language-model-applications/
    title: "OWASP Top 10 for Large Language Model Applications (OWASP)"
    checked: 2026-12-10
    expect: ["large language model applications"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A preference data project needs thousands of ranked responses. A vendor offers cheap raters overseas with no stated consent terms, and the responses include distressing content from moderation queues. The senior engineer pauses the purchase and asks you to describe how human data collection should work before money moves.
:::

:::predict A vendor cannot show that participant consent covers model training. What is the correct data handling decision?
Hold the affected batch out of training and escalate for documented purpose and consent evidence before any use.
:::

## What you need to know

### Humans behind RLHF data

Reinforcement learning from human feedback uses human judgements to align model behaviour. Raters rank candidate responses, label harm or quality against a rubric, or demonstrate preferred answers. The resulting preference data trains reward models and policies, so rater judgement becomes model behaviour at scale. That leverage makes collection ethics consequential: biased instructions produce biased models, exhausted raters produce noisy labels, and exploited raters produce legal and reputational exposure. Awareness level familiarity means knowing the full loop: who rates, under what terms, with what training, tooling, and welfare support, and how disagreements are resolved. A project that cannot describe its human pipeline cannot defend its alignment claims, however strong the benchmark scores look.

### Consent, privacy, and purpose

Consent is the foundation. Raters and the people whose data is rated need clear terms: what is collected, why, how long it is kept, and how to withdraw. Personal data in prompts requires minimisation and redaction before rating, because rater pools are not a place for unrestricted personal information. Purpose limitation bars quiet reuse: data consented for safety rating is not automatically licensed for product analytics. Retention schedules delete raw data when the purpose ends. Jurisdictions differ on worker classification, consent validity, and cross border transfer, so legal review precedes collection design. Consent obtained through dark patterns or economic coercion is consent in name only. The documentation duty is practical: if the team cannot show signed terms, retention rules, and a deletion path, collection does not start.

### Rater welfare and fair terms

Rating work exposes people to harmful content and repetitive judgement calls. Welfare provisions include content warnings, opt out paths for distressing categories, break schedules, exposure limits, and access to support. Fair compensation means rates that respect local law and the skill involved, transparent pay calculation, and no unpaid training or qualification time where law forbids it. Task design matters: clear rubrics, examples, and escalation paths reduce both distress and label noise. Qualification tests must be paid and bias checked, because unpaid funnels filter for desperation rather than judgement. Supervisors in the vendor chain own these duties contractually, and the buying team audits them. Ethics that lives only in a slide deck fails the first rater interview.

### Label quality through human centred design

Good labels need supported humans. Training with worked examples calibrates rubric interpretation. Redundancy, where several raters judge the same item, measures agreement and routes disagreements to adjudication. Attention and consistency checks catch rushed work without punishing honest disagreement on genuinely subjective items. Feedback loops tell raters how their labels were used and where they diverged from consensus, which improves calibration over time. Demographic and expertise diversity in the rater pool reduces blind spots that homogeneous pools bake into the reward model. Quality metrics reported to the senior engineer include inter rater agreement, adjudication rates, and rater attrition with reasons. Human centred collection is also measurement centred: welfare and quality are designed together because exhausted, unsupported raters produce data that poisons the alignment it was bought to create.

### Protecting the people who provide human judgement

Human data collection works only when participants are treated as collaborators rather than as raw material. Explain the task, the use of their ratings, and the handling of their personal data before collection begins, and collect only the consent the design actually needs. Write instructions with worked examples and edge case guidance, because confused raters produce noisy labels that no downstream modelling can repair. Manage workload and pacing so fatigue does not quietly become a data quality variable, and pay fairly and on time where the arrangement is commercial. Check rater agreement as a health signal for the instructions themselves: persistent disagreement often means the rubric is ambiguous, not that raters are careless. Protect raters from harmful content with warnings, filters, and opt out routes, and route distressing material to smaller specialist pools. Keep quality checks transparent and proportionate, aimed at task design rather than surveillance. Respectful collection produces better labels, steadier participation, and an audit trail the organisation can defend.

## How it works in practice

Audit the vendor offer against the checklist before any purchase. First, demand the written terms: consent basis, pay calculation, working hours, and withdrawal mechanics for raters, plus the data handling terms for rated content. Second, walk the welfare provisions: content categories in the moderation queue, warnings, opt out paths, exposure limits, and support access. Third, inspect the quality system: rubric examples, double rating rates, inter rater agreement reporting, and adjudication ownership. Fourth, confirm privacy handling: redaction before rating, retention dates, and the deletion route for personal data. Fifth, write the audit result for the senior engineer with pass or fail per duty and the contract clauses needed to close gaps. A vendor who cannot document these basics is selling label noise and legal risk at registry prices. The audit is the participation this objective describes: informed human oversight of human data collection.

```text
Rater task packet checklist (plain text)
Terms: consent, pay, hours, withdrawal route
Content: categories, warnings, opt out path, exposure limits
Rubric: definitions, worked examples, escalation contact
Quality: double rating rate, agreement target, adjudication owner
Data: minimisation, redaction, retention date, deletion route
```

### Comparison

| Duty | Minimum practice | Failure it prevents |
| --- | --- | --- |
| Consent and purpose | Written terms, withdrawal path, purpose limits | Unlawful reuse and takedown crises |
| Privacy | Redaction before rating, retention schedule | Personal data spread across rater pools |
| Rater welfare | Warnings, opt outs, breaks, support access | Harm to workers and noisy labels |
| Fair compensation | Legal rates, paid training and qualification | Exploitation and reputational exposure |
| Quality system | Double rating, adjudication, feedback loops | Reward models trained on noise |

:::warning Common pitfalls
- Buying labels without terms: Cheap raters with no consent documentation import legal and ethical debt. Audit terms before price negotiations.
- Exposing raters without support: Distressing queues without warnings or opt outs harm people and corrupt labels. Welfare provisions are quality provisions.
- Unpaid qualification funnels: Unpaid tests filter for desperation and poison the rater pool. Pay qualification time and bias check the funnel.
- Privacy as an afterthought: Personal data in prompts reaches every rater who touches the task. Redact and minimise before rating starts.
- Agreement metrics ignored: No inter rater agreement measurement means no idea whether labels mean anything. Report agreement and adjudication rates.
:::

:::exam-lens Exam focus
- Describe the RLHF human loop: raters rank or score, preferences train reward models and policies.
- State consent duties: purpose, retention, withdrawal, and jurisdiction aware legal review before collection.
- Explain rater welfare and fair terms: warnings, opt outs, exposure limits, support, and lawful pay including training time.
- Name quality systems: rubric training, double rating, agreement metrics, adjudication, and feedback loops.
:::

### Rater program review: consent, exposure, and label quality

Before a vendor begins ranking support responses, ask for a written data flow: what raters see, what the project stores, who can access records, how long raw and derived data remain, and how an approved deletion request propagates. Confirm that participants receive a clear explanation of the task and intended use before they contribute. A generic contract clause is not evidence that a specific collection was informed or limited to its stated purpose. If the vendor cannot identify the collection source or prove that consent covers model training, stop that batch from entering the pipeline and escalate to the responsible privacy and procurement owners.

The queue includes examples from moderation work, so exposure is a welfare issue as well as a quality issue. Review whether raters receive accurate previews, can pause or skip disallowed material, have reasonable session limits, and know how to reach support. Cheap unit pricing may reflect unpaid training, excessive quotas, or no time for careful review. Compare the proposed workload with pilot completion times and disagreement rates. If workers finish unusually quickly while labels conflict, investigate task pressure and rubric ambiguity before calling it low performance. Payment terms, training time, and appeal routes belong in the vendor assessment.

For label quality, train raters on the same rubric and use calibration examples with documented rationales. Double-rate a sample and calculate agreement by category, not only as one aggregate. High agreement can still be wrong if the rubric encodes a mistaken rule, so adjudicate difficult examples against the project purpose. Low agreement may reveal unclear criteria, culturally narrow assumptions, or insufficient expertise. Update the rubric, retrain, and recheck a fresh sample before accepting the next batch. Keep original labels and adjudicated outcomes linked with access controls so later audits can reconstruct what changed.

Minimise the material shown to raters. Remove identifiers that do not affect the judgement, restrict access to the assigned project, and avoid copying full conversation histories when a bounded excerpt is sufficient. Record incidents and deletion requests through the agreed channel. A complete approval packet includes purpose and consent evidence, retention limits, security controls, training and welfare arrangements, quality results, escalation contacts, and an exit plan. If one element is missing, describe the gap precisely and hold the affected data or purchase decision until the accountable owner resolves it. This protects both the people providing feedback and the reliability of the alignment signal.

## Summary

- RLHF converts human judgement into model behaviour, so collection ethics shape model quality.
- Consent, purpose limitation, minimisation, and retention govern all human data.
- Rater welfare and fair pay are operational requirements, not decoration.
- Double rating, agreement metrics, and adjudication make labels measurable.
- Supervised participation means auditing vendors against written duties before purchase.
