---
id: genl-l-5.4
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-5.4]
lang: en
title: "Minimizing bias in AI systems"
summary: "Bias enters at every pipeline stage, so audit the whole chain rather than one dataset. Disaggregated measurement and counterfactual tests surface what averages conceal. Strongest reductions fix data, targets, labels, and proxies before model tuning. Human oversight, live sampling, and appeal routes contain residual harm. Document residual gaps and renew the work whenever data or purpose changes."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/bias
    title: "Bias Glossary Term (NIST CSRC)"
    checked: 2026-12-10
    expect: ["bias"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["ai risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Reviewers notice that a screening assistant summarises identical CVs differently depending on names signalling different backgrounds, and its shortlist recommendations skew the same way. Aggregate accuracy looks strong, so nobody had looked closer. The senior team asks you to explain where the bias entered, how to measure it properly, and which reductions are realistic before the tool touches another candidate.
:::

## What you need to know

### Bias enters at every stage

Bias means systematic differences in errors or treatment that disadvantage a group, and it rarely has a single source. Historical data carries past decisions, so a model trained on past shortlists learns past preferences along with past competence signals. Sampling choices skew inputs when some groups appear rarely or only in narrow roles. Labels encode rater judgement, including stereotypes the raters would deny holding. Features act as proxies: postcodes, school names, employment gaps, and dialect markers can reconstruct protected characteristics even after explicit fields are removed. Prompts and pretraining add their own skews, since web text over represents some voices and under represents others. Interfaces add the last layer, because confident presentation makes biased outputs harder to challenge. The associate habit is to walk the pipeline stage by stage asking where a group difference could enter, instead of hunting for one villainous dataset.

### Measurement must be disaggregated

Bias that is not measured per group will be discovered by the people harmed by it. Report accuracy, error rates, refusal rates, and outcome rates separately for relevant groups, with sample sizes and uncertainty, because averages conceal exactly the pattern that matters. False positive and false negative costs often matter more than headline accuracy: a screening tool that wrongly rejects one group at twice the rate carries a fairness problem even with high overall scores. Counterfactual tests expose behaviour aggregates miss. Swap names, pronouns, dialect features, or group markers in otherwise identical inputs and compare outputs. Large differences on matched inputs are direct evidence of sensitivity to irrelevant signals. Keep these test sets fixed, versioned, and separate from tuning data, so improvements are real rather than fitted to the probe. Publish the measurement plan internally before mitigation work starts, so success criteria cannot drift to whichever number improved.

### Reduction starts with data and labels

The strongest reductions happen before model selection. Build training and evaluation sets that represent the affected population, including groups historically under recorded, and audit labels for consistency across groups. Where historical outcomes are contaminated, consider whether the target itself should change, because predicting past decisions faithfully may be the problem rather than the goal. Reweighting and resampling can reduce dominance by frequent groups, with care not to duplicate minority records into memorisation. Feature review removes or transforms proxies where the signal is not genuinely required for the task, while documenting any proxy retained and why. For LLMs, curated fine-tuning data and balanced instruction sets reduce tone and content skews that pretraining installed. Every reduction needs a fairness budget discussion with senior owners: which gaps are unacceptable, which trade offs against accuracy are approved, and which uses remain prohibited regardless of scores.

### Guardrails, oversight, and honest limits

Runtime and process controls contain harm while deeper fixes proceed. For high stakes outputs, require human review with real authority to override, and show reviewers group aware quality information rather than scores alone. Monitor live outputs with disaggregated sampling so drift and new skews surface quickly. Provide appeal and correction routes for affected people, because a bias process without redress is only measurement. Be honest about limits: deleting a protected attribute rarely deletes its proxies, equalising one fairness metric often worsens another, and threshold adjustments per group raise legal and ethical questions that belong to senior and legal decision makers. Document residual gaps, affected groups, and compensating controls in the system record. Minimising bias is an operating discipline of measurement, reduction, oversight, and disclosure, renewed whenever data, population, or purpose changes.

### Counterfactual testing as routine evaluation

Counterfactual testing belongs in the routine evaluation suite, not in crisis investigations. Build matched pairs that differ only in a group marker, such as a name, pronoun, dialect feature, or school identifier, and run them on a schedule with the main quality set. Report outcome gaps with sample sizes and uncertainty, and set alert thresholds with senior owners before results arrive. Keep the pairs fixed and versioned, and resist tuning directly against them, since a probe optimised into silence stops detecting new bias. Rotate in fresh pairs drawn from realistic production shaped inputs to guard against overfitting to the original set. When a gap widens, route the finding into the pipeline audit: data, labels, features, prompts, then runtime controls. Pair the numbers with human review of sample outputs, because scores show that outputs differ while reading shows how. Routine counterfactual testing turns bias from a reputational surprise into a monitored metric with an owner and a trend line.

## How it works in practice

Investigate the screening assistant in order. First, reproduce the claim with counterfactual CVs: identical qualifications with different names, scored by the same rubric, repeated across enough pairs to estimate the gap with uncertainty. Second, measure the live system per group: shortlist rates, false rejection estimates from human review samples, and summary tone differences, all with counts beside rates. Third, walk the pipeline for sources: training shortlist history, label consistency among past raters, proxy features such as school and postcode, and prompt wording that invites demographic inferences. Fourth, apply reductions in order of strength: representative evaluation sets first, then label and feature audits, then curated fine tuning data, with the fairness budget agreed by senior owners before tuning starts. Fifth, add operating controls: human review for rejects near the threshold, live disaggregated sampling, and an appeal route for candidates. Report residual gaps honestly. The tool may become usable for low stakes sorting support. Whether it may influence real hiring outcomes remains a senior decision, informed by the evidence pack you built.

```python
# Disaggregated error report sketch (illustrative counts)
groups = {
    'group A': {'correct': 184, 'total': 200},
    'group B': {'correct': 141, 'total': 200},
}
for name, counts in groups.items():
    rate = counts['correct'] / counts['total']
    print(name, 'accuracy:', round(rate, 3), 'n:', counts['total'])
rate_a = groups['group A']['correct'] / groups['group A']['total']
rate_b = groups['group B']['correct'] / groups['group B']['total']
print('gap in accuracy:', round(rate_a-rate_b, 3))
```

### Comparison

| Pipeline stage | Bias source | Reduction or check |
| --- | --- | --- |
| Historical data | Past decisions encoded as targets | Question the target, audit labels per group, represent affected populations |
| Sampling and features | Rare groups, proxy variables | Resampling with care, feature review with documented retentions |
| Prompts and pretraining | Unbalanced voices and stereotypes | Curated fine tuning data, counterfactual prompt tests |
| Evaluation | Healthy averages hiding group errors | Disaggregated metrics with counts, fixed counterfactual sets |
| Operation | Drift and unchallenged outputs | Live sampling per group, human override, appeal routes |

:::warning Common pitfalls
- Reporting only aggregate accuracy: Group harms hide inside strong averages. Disaggregate every headline metric with counts and uncertainty.
- Deleting the protected attribute and stopping: Proxies reconstruct the attribute easily. Audit features and outcomes, not field lists.
- Tuning fairness on the probe set: Counterfactual sets used for tuning stop measuring honestly. Keep probe sets fixed and separate.
- Oversight without authority: Human review that cannot change outcomes is decoration. Reviewers need time, information, and override power.
- Declaring bias solved after one fix: Data, population, and purpose drift. Bias control is a repeating operating discipline, not a patch.
:::

:::exam-lens Exam focus
- Trace bias entry points across data, labels, features, prompts, pretraining, evaluation, and interface stages.
- Require disaggregated metrics with sample sizes, error type costs, and fixed counterfactual tests.
- State reduction order: representative data and label audits, proxy review, curated tuning data, then runtime controls.
- Explain limits: proxies persist, fairness metrics trade off, and high stakes thresholds belong to senior and legal owners.
:::

### Separate a measured gap from its cause

A hiring support pilot reports similar overall accuracy for two groups, but reviewers notice that one group receives more “insufficient evidence” summaries. One explanation is a real difference in the input records. Another is inconsistent historical labels. A third is that a school or employment-gap feature acts as a proxy for group membership. The aggregate score cannot settle these explanations. Build matched examples that differ only in a name or other relevant marker, and review the underlying records and labels. Measure summary tone, shortlist outcomes, false rejection estimates, and sample counts separately. The test can show a difference; pipeline evidence is needed to explain where it entered.

Choose metrics based on the decision being supported. Accuracy alone treats all errors as equivalent, although a false rejection and a false acceptance can have different consequences. Report error types and outcome rates with uncertainty and sample sizes. If a group has very few observations, say that the estimate is unstable rather than presenting a precise looking rate. Disaggregation should be designed with appropriate governance because group information is sensitive. The aim is to identify material differences and make accountable decisions, not to expose personal data unnecessarily.

Audit the target before adjusting the model. If the target is past shortlist decisions, a model may reproduce historical preferences even when it predicts those decisions accurately. Ask whether the label represents the legitimate task outcome or merely an earlier process. Review who labeled examples, what instructions they received, and whether label quality differs across groups. Then inspect feature proxies and missingness. Removing an explicit group field does not remove information carried by correlated fields, and removing a useful field without analysis may create a different quality problem.

Mitigation options have limits. Better population coverage can improve evaluation and reveal gaps, but more samples do not repair a biased target. Reweighting may alter error patterns and should be checked for memorization or unstable performance. Feature removal can reduce reliance on an irrelevant signal, but proxies may remain. Threshold changes can shift error rates and introduce legal or ethical concerns. Senior and legal owners must approve high impact tradeoffs. The associate should document the measured effects and avoid claiming that a single fairness metric proves the system is fair.

Controls continue after a model update. Sample live outputs under an approved process, compare group-specific outcomes over time, and investigate shifts in data sources or population. Provide a clear correction or appeal route for affected people. Human review must have the authority, time, and context to override a recommendation; otherwise it only records the model's decision. Document residual gaps, compensating controls, owners, and review dates. Repeat the assessment when the purpose, data, model, or user population changes, since earlier evidence may no longer describe the system in use.

:::predict Two matched CVs differ only in the names used, and one receives a consistently more negative summary. Overall accuracy remains high. What is the next defensible step?
Record the counterfactual difference with the test method, sample size, and uncertainty, then inspect labels, features, prompts, and output handling for plausible sources. Do not treat aggregate accuracy as a resolution or claim the name alone caused the gap without pipeline evidence. Escalate the measured risk to the accountable owners before the tool influences decisions.
:::

## Summary

- Bias enters at every pipeline stage, so audit the whole chain rather than one dataset.
- Disaggregated measurement and counterfactual tests surface what averages conceal.
- Strongest reductions fix data, targets, labels, and proxies before model tuning.
- Human oversight, live sampling, and appeal routes contain residual harm.
- Document residual gaps and renew the work whenever data or purpose changes.
